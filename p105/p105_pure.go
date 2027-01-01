package p105

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p95"
	"math"
	"unsafe"
)

func Fn410(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, br, bs, bt, bu, bv, t, bw, bx, by, bz, bA, bB, d, aJ, z int32
	var A, aK, B, bC, bD, bE, bF, bG, bH, bI, g, bJ, bK, aL, u, h int32
	var bL, bM, aM, aN, P, ah, Q, bN, C, aO, ai, aj, ak, bO, aP, bP int32
	var bQ, aQ, al, bR, aR, aS, bS, am, aT, f, R, an, D, bT, bU, bV int32
	var ao, aU, aV, E, aW, aX, ap, aY, aq, v, ar, aZ, a0, bW, c, S int32
	var as, at, i, bX, a1, bY, bZ, b0, b1, b2, au, b3, b4, b5, T, av int32
	var a2, b6, b7, b8, b9, ca, cb, cc, a3, cd, ce, aw, cf, a4, cg, ch int32
	var a5, ci, cj, ck, cl, cm, cn, co, ax, cp, cq, cr, a6, a7, cs, e int32
	var ct, ay, cu, cv, az, a8, j, a9, ba, bb, bc, bd, cw, U, V, F int32
	var cx, be, cy, cz, W, cA, bf, X, w, k, cB, Y, cC, cD, G, cE int32
	var bg, cF, cG, cH, cI, cJ, aA, cK, cL, cM, Z, aB, bh, cN, cO, cP int32
	var cQ, cR, cS, cT, bi, cU, cV, aC, cW, bj, cX, cY, bk, cZ, c0, c1 int32
	var c2, c3, c4, c5, aD, c6, c7, c8, bl, c9, aE, da, H, aF, db, dc int32
	var I, dd, bm, de, df, dg, aG, dh, aa, di, dj, ab, dk, bn, dl, dm int32
	var bo, ac, aH, aI, dn, do, bp, dp, dq, bq, J, K, x, L, N, dr int32
	var O, ad, ae, af, ag, ds, dt, du, l, n, o, p, q, r, dv, dw int32
	var dx, dy, dz, dA, y, dB, dC, dD int32
	s = 0
	br = m.G1
	if br == 2 {
		goto h
	}
	d = l0
	aJ = s
	z = s
	A = s
	aK = s
	B = s
i:
	bC = m.G1
	if bC == 2 {
		goto j
	}
	g = s
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	u = aJ
	h = aK
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	P = u
	ah = z
	Q = A
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	aj = ah
	ak = B
q:
	bO = m.G1
	aP = 0
	if base.B2i32(bO == aP)|base.B2i32(g == aP) != 0 {
		goto r
	}
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	aQ = aj
	al = ak
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	f = d
	R = P
	an = aQ
	D = Q
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	c = f
	S = R
	as = an
	at = D
	i = al
y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	e = as
A:
	ct = m.G1
	if ct != 0 {
		goto B
	}
	ay = base.B2i32(c == 0)
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	U = ay
	V = at
	F = i
E:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	W = U
G:
	cA = m.G1
	if W != 0 {
		goto H
	}
	bf = 1
I:
	if bf == 0 {
		J = c
		K = W
		x = e
		L = V
		N = F
		goto b
	}
	X = W
	w = V
	k = F
c:
	cB = m.G1
	if cB != 0 {
		goto J
	}
	Y = base.B2i32(c&1 == 0)
K:
	cC = m.G1
	if cC == 0 {
		goto L
	}
	G = Y
M:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
	aE = c
O:
	da = m.G1
	if da == 0 {
		ac = aE
		aH = G
		aI = w
		goto P
	}
	H = aE
	aF = G
Q:
	db = m.G1
	if db == 0 {
		goto R
	}
	I = w
S:
	dd = m.G1
	if I != 0 {
		goto T
	}
	bm = 1
U:
	if bm != 0 {
		goto V
	}
	aa = I
W:
	di = m.G1
	if di == 0 {
		goto X
	}
	ab = aF
Y:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	bo = H
aa:
	ac = bo
	aH = ab
	aI = aa
P:
	dn = m.G1
	if dn == 0 {
		goto ab
	}
ac:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
	bq = e
ae:
	J = ac
	K = aH
	x = bq
	L = aI
	N = k
b:
	dr = m.G1
	if dr == 0 {
		goto af
	}
	O = J
	ad = K
	ae = x
	af = L
	ag = N
d:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	du = m.G1
	if du == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	by = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bw
	aJ = bB
	z = bA
	A = bx
	aK = by
	B = bz
	goto i
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = r
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 24
	m.StepsLeft = b
	return 0
j:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	g = bI
	goto k
l:
	bK = m.G0
	aL = bK - 48
	m.G0 = aL
	u = base.B2i32(d == 0)
	h = aL
	goto m
n:
	if u != 0 {
		O = d
		ad = u
		ae = z
		af = A
		ag = B
		goto d
	}
	if d&3 != 0 {
		O = d
		ad = u
		ae = z
		af = A
		ag = B
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM&31 != 12 {
		O = d
		ad = u
		ae = z
		af = A
		ag = B
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = aM & -2
	P = aN
	ah = aN
	Q = aM
	goto o
p:
	C = ah
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = base.B2i32(C == 25603588)
	if C == 25603588 {
		aQ = C
		al = aO
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if ai != 0 {
		C = ai
		goto aj
	}
	aj = ai
	ak = aO
	goto q
r:
	m.StepsLeft = b - 1
	Fn5139(m, P, 25603588)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		l = d
		n = P
		o = aj
		p = Q
		q = ak
		r = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aR = d + 20
	aS = 1
	if Q&aS == 0 {
		goto ak
	}
	am = aR
al:
	aT = *(*int32)(unsafe.Add(a, uint32(am)))
	f = am
	R = base.B2i32(aT&128 == 0)
	an = aS
	D = aT
	goto w
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(aR)))
	am = bS
	goto al
x:
	if R != 0 {
		J = f
		K = R
		x = an
		L = D
		N = al
		goto b
	}
	if D&2 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D | 2
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = 63
	aV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	E = ao&aU - aV + int32(uint32(ao)>>12)&31*3600 + int32(uint32(ao)>>6)&aU*60
	aW = 86400
	if 86399 < uint32(E) {
		goto an
	}
	aX = E
ao:
	if E < 0 {
		goto ap
	}
	ap = aX
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ap
	aY = ap
	aq = aV
ar:
	v = aY + aq
	if 86399 < uint32(v) {
		goto as
	}
	ar = v
at:
	if v < 0 {
		goto au
	}
	aZ = ar
av:
	a0 = 1
	bW = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c = bW
	S = aZ<<(uint(a0)%32) | a0
	as = v
	at = aq
	i = ar
	goto y
am:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aY = bV
	aq = bU
	goto ar
an:
	aX = E - aW
	goto ao
ap:
	ap = E + aW
	goto aq
as:
	ar = v + 2147397248
	goto at
au:
	aZ = v + 86400
	goto av
z:
	a1 = 0
	bY = m.G1
	if bY == 2 {
		goto aw
	}
	T = S
	av = 172801
	a2 = a1
ax:
	b6 = m.G1
	if b6 == 2 {
		goto ay
	}
	a3 = a1
az:
	cd = m.G1
	if cd == 0 {
		goto aA
	}
	aw = a2
aB:
	cf = m.G1
	a4 = 0
	if base.B2i32(cf == a4)|base.B2i32(a3 == a4) != 0 {
		goto aC
	}
	a5 = T
aD:
	ci = m.G1
	if ci == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = 1
	cs = m.G1
	if cs == a7 {
		l = c
		n = S
		o = as
		p = at
		q = i
		r = a7
		goto a
	}
	e = a6
	goto A
aw:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	b4 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	T = b3
	av = b4
	a2 = b5
	goto ax
aF:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = T
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	a6 = 0
	goto e
ay:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	a3 = cc
	goto az
aA:
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = ce
	goto aB
aC:
	m.StepsLeft = b - 1
	cg = Fn8698(m, aw, T, av)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aF
	}
	a5 = cg
	goto aD
aE:
	a6 = a5
	goto e
B:
	ay = S
	goto C
D:
	if ay != 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	j = cv & 31
aG:
	a9 = j - 10
	switch a9 {
	case 0:
		X = a9
		w = j
		k = i
		goto c
	default:
		bd = j
	case 5:
		goto aH
	case 11:
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	U = h + 32
	V = bd
	F = cw
	goto E
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bc = base.B2i32(bb != 1)
	if bb != 1 {
		X = bc
		w = j
		k = i
		goto c
	}
	J = c
	K = bc
	x = e
	L = j
	N = i
	goto b
aI:
	ba = base.B2i32(2 <= uint32(c))
	if 2 <= uint32(c) {
		X = ba
		w = j
		k = i
		goto c
	}
	J = c
	K = ba
	x = e
	L = j
	N = i
	goto b
f:
	az = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(az)%32)&43 != 0 {
		goto aK
	}
	a8 = 0
aL:
	if a8 != 0 {
		bd = az
		goto aJ
	}
	j = c&1 | 20
	goto aG
aK:
	a8 = base.B2i32(uint32(az) <= 5)
	goto aL
F:
	be = 1
	m.StepsLeft = b - 1
	cy = Fn10915(m, c, F, be, U)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == be {
		l = c
		n = U
		o = e
		p = V
		q = F
		r = 2
		goto a
	}
	W = cy
	goto G
H:
	bf = cA
	goto I
J:
	Y = X
	goto K
L:
	if Y != 0 {
		H = c
		aF = Y
		goto Q
	}
	cD = *(*int32)(unsafe.Add(a, _consts[2]))
	G = cD
	goto M
N:
	bg = 0
	cF = m.G1
	if cF == 2 {
		goto aM
	}
	Z = c
	aB = G
	bh = bg
aN:
	cN = m.G1
	if cN == 2 {
		goto aO
	}
	bi = bg
aP:
	cU = m.G1
	if cU == 0 {
		goto aQ
	}
	aC = bh
aR:
	cW = m.G1
	bj = 0
	if base.B2i32(cW == bj)|base.B2i32(bi == bj) != 0 {
		goto aS
	}
	bk = Z
aT:
	cZ = m.G1
	if cZ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c9 = m.G1
	if c9 == 1 {
		l = c
		n = G
		o = e
		p = w
		q = k
		r = 3
		goto a
	}
	aE = bl
	goto O
aM:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aA)))
	cL = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	Z = cK
	aB = cL
	bh = cM
	goto aN
aV:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = Z
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	bl = 0
	goto g
aO:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bi = cT
	goto aP
aQ:
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = cV
	goto aR
aS:
	m.StepsLeft = b - 1
	cX = Fn8698(m, aC, Z, aB)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aV
	}
	bk = cX
	goto aT
aU:
	bl = bk
	goto g
R:
	dc = *(*int32)(unsafe.Add(a, _consts[3]))
	I = dc
	goto S
T:
	bm = dd
	goto U
V:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 4) != 0 {
		goto aW
	}
	aG = I
aX:
	dh = m.G1
	if dh == 0 {
		goto aY
	}
aZ:
	aa = aG
	goto W
aW:
	m.StepsLeft = b - 1
	df = Fn10027(m, 25224801, 3)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		l = H
		n = aF
		o = e
		p = I
		q = k
		r = 4
		goto a
	}
	aG = df
	goto aX
aY:
	*(*int32)(unsafe.Add(a, _consts[3])) = aG
	goto aZ
X:
	dj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dj
	ab = h + 16
	goto Y
Z:
	bn = 1
	m.StepsLeft = b - 1
	dl = Fn10915(m, H, aa, bn, ab)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bn {
		l = H
		n = ab
		o = e
		p = aa
		q = k
		r = 5
		goto a
	}
	bo = dl
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	goto ac
ad:
	bp = 1
	m.StepsLeft = b - 1
	dp = Fn10915(m, e, 43, bp, h)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == bp {
		l = ac
		n = aH
		o = e
		p = aI
		q = k
		r = 6
		goto a
	}
	bq = dp
	goto ae
af:
	m.G0 = h + 48
	m.StepsLeft = b
	return x
ag:
	m.StepsLeft = b - 1
	Fn5140(m, O, 25261850)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		l = O
		n = ad
		o = ae
		p = af
		q = ag
		r = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bs, bt, bu, bv, bw, t, bx, by, bz, bA, bB, bC, n, o, q int32
	var aJ, aK, aj, bD, bE, bF, bG, bH, bI, bJ, f, bK, bL, aL, J, u int32
	var bM, aM, aN, bN, aO, bO, aP, ak, aQ, bP, bQ, aR, al, e, bR, bS int32
	var am, aS, bT, aT, bU, bV, aU, bW, D, bX, aV, an, bY, bZ, b0, b1 int32
	var b2, v, b3, b4, b5, b6, b7, b8, K, ao, ap, aq, ar, aW, b9, ca int32
	var cb, cc, cd, ce, cf, aX, cg, ch, as, ci, aY, cj, ck, aZ, cl, cm int32
	var cn, co, cp, cq, cr, w, cs, ct, cu, a0, cv, at, cw, d, c, cx int32
	var a1, au, cy, a2, a3, a4, cz, L, N, cA, cB, cC, cD, cE, cF, O int32
	var cG, cH, cI, cJ, P, av, aw, ax, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var a5, a6, cS, cT, a7, cU, cV, cW, cX, cY, cZ, c0, Q, c1, c2, c3 int32
	var a8, a9, c4, R, c5, c6, S, c7, c8, c9, ba, bb, E, da, db, r int32
	var bc, dc, dd, de, T, df, dg, dh, U, di, dj, bd, x, ay, dk, dl int32
	var dm, V, dn, do, dp, p, dq, dr, ds, W, dt, du, dv, X, dw, be int32
	var az, dx, Y, y, dy, bf, aA, dz, dA, dB, Z, dC, dD, dE, aa, dF int32
	var dG, bg, z, aB, dH, dI, dJ, ab, dK, dL, dM, s, dN, dO, dP, ac int32
	var dQ, dR, dS, ad, dT, bh, bi, F, G, A, H, dU, I, ae, af, ag int32
	var ah, dV, bj, dW, dX, dY, dZ, d0, aC, d1, d2, d3, ai, aD, aE, d4 int32
	var d5, d6, d7, d8, d9, ea, aF, eb, bk, ec, ed, aG, ee, bl, ef, eg int32
	var bm, bn, eh, ei, ej, ek, el, em, aH, en, eo, ep, eq, er, bo, bp int32
	var aI, bq, br, es, et, eu, ev, g, h, i, j, k, l, ew, ex, ey int32
	var ez, eA, eB, B, eC, eD, eE int32
	_ = et
	C = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	n = l0
	o = l1
	q = l2
	aJ = C
	aK = C
	aj = C
j:
	bD = m.G1
	if bD == 2 {
		goto k
	}
	f = C
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	J = aJ
	u = aK
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	aR = C
	al = J
	e = aj
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
	D = al
r:
	bX = m.G1
	aV = 0
	if base.B2i32(bX == aV)|base.B2i32(f == aV) != 0 {
		goto s
	}
	at = q
t:
	cw = m.G1
	if cw == 0 {
		F = n
		G = o
		A = at
		H = D
		goto b
	}
	d = at
	c = D
u:
	cx = m.G1
	if cx == 0 {
		goto v
	}
	au = n
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
	L = au
	N = o
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	R = L
A:
	c5 = m.G1
	if c5 == 0 {
		goto B
	}
	S = N
C:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	ba = R
E:
	bb = S
	E = ba
F:
	da = m.G1
	db = m.G1
	if db != 0 {
		goto G
	}
	r = base.B2i32(0 <= E)
H:
	if r != 0 {
		goto I
	}
	bc = 1
J:
	if bc != 0 {
		goto K
	}
	Y = E
	y = r
L:
	dy = m.G1
	if dy == 0 {
		goto M
	}
	aA = Y
N:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 9) != 0 {
		goto O
	}
	Z = aA
P:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 10) != 0 {
		goto Q
	}
	aa = Z
R:
	dF = m.G1
	if dF == 0 {
		goto S
	}
	bg = aa
T:
	z = bg
	aB = y
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 11) != 0 {
		goto V
	}
	ab = aB
W:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 12) != 0 {
		goto X
	}
	s = z
Y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 13) != 0 {
		goto Z
	}
	ac = ab
aa:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 14) != 0 {
		goto ab
	}
	ad = ac
ac:
	dT = m.G1
	if dT == 0 {
		goto ad
	}
	bi = ad
ae:
	F = s
	G = bi
	A = d
	H = c
b:
	dU = m.G1
	if dU == 0 {
		goto af
	}
	I = F
	ae = G
	af = A
	ag = H
	ah = e
c:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 15) != 0 {
		goto ag
	}
ah:
	er = m.G1
	if er == 0 {
		goto ai
	}
	bo = I
	bp = ae
	aI = af
	bq = ag
	br = ah
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 16) != 0 {
		goto aj
	}
e:
	ev = m.G1
	if ev == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	n = bx
	o = by
	q = bz
	aJ = bA
	aK = bC
	aj = bB
	goto j
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = l
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = u
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 24
	m.StepsLeft = b
	return 0
k:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	f = bJ
	goto l
m:
	bL = m.G0
	aL = bL - 16
	m.G0 = aL
	J = base.B2i32(n <= 0)
	u = aL
	goto n
o:
	if J != 0 {
		I = n
		ae = o
		af = q
		ag = J
		ah = aj
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = 3
	if n != 1 {
		goto ak
	}
	aO = aN
al:
	bO = m.G0
	aP = 16
	ak = bO - aP
	m.G0 = ak
	m.StepsLeft = b - 1
	aQ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aQ
	bP = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	bQ = Fn10862(m, bP)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + aP
	aR = base.B2i32(bQ != 0)
	al = aM
	e = aO
	goto p
ak:
	if n != 2 {
		I = n
		ae = o
		af = q
		ag = aM
		ah = aN
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aO = bN
	goto al
q:
	if aR != 0 {
		d = q
		c = al
		goto u
	}
	bS = m.G0
	am = bS - 16
	m.G0 = am
	m.StepsLeft = b - 1
	aS = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aS
	bT = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn10886(m, bT)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto am
	}
	aU = 0
an:
	m.G0 = am + 16
	m.StepsLeft = b - 1
	bW = Fn10035(m, aU)
	a = m.M
	b = m.StepsLeft
	D = bW
	goto r
am:
	bU = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+32)))
	aU = bV
	goto an
s:
	an = 0
	bY = m.G1
	if bY == 2 {
		goto ao
	}
	K = q
	ao = D
	ap = n
	aq = o
	ar = an
	aW = an
ap:
	b9 = m.G1
	if b9 == 2 {
		goto aq
	}
	aX = an
ar:
	cg = m.G1
	if cg == 0 {
		goto as
	}
	as = aW
at:
	ci = m.G1
	aY = 0
	if base.B2i32(ci == aY)|base.B2i32(aX == aY) != 0 {
		goto au
	}
	aZ = K
av:
	cl = m.G1
	if cl == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		g = n
		h = o
		i = q
		j = D
		k = e
		l = 0
		goto a
	}
	at = a0
	goto t
ao:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 24
	b2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	K = b3
	ao = b4
	ap = b5
	aq = b6
	ar = b7
	aW = b8
	goto ap
ax:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = as
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	a0 = 0
	goto f
aq:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aX = cf
	goto ar
as:
	m.StepsLeft = b - 1
	ch = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	as = ch
	goto at
au:
	m.StepsLeft = b - 1
	cj = Fn4933(m, K, ao, ap, aq, ar, as)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ax
	}
	aZ = cj
	goto av
aw:
	a0 = aZ
	goto f
v:
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a1
	au = base.B2i32(e&a1 == 0)
	goto w
x:
	if au != 0 {
		cz = *(*int32)(unsafe.Add(a, _consts[4]))
		L = cz
		N = u + 12
		goto y
	}
	a2 = e >> 1
	a3 = 0
	a4 = base.B2i32(a3 < a2)
	bb = a4
	E = a4 - base.B2i32(a2 < a3)
	goto F
z:
	cB = m.G1
	if cB == 2 {
		goto ay
	}
	P = e
	av = L
	aw = 1
	ax = N
az:
	cK = m.G1
	cL = m.G1
	if cL == 2 {
		goto aA
	}
	a5 = 0
aB:
	if base.B2i32(cK == 0)|base.B2i32(a5 == 0) != 0 {
		goto aC
	}
	a7 = P
aD:
	cU = m.G1
	if cU == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = 1
	c4 = m.G1
	if c4 == a9 {
		g = L
		h = N
		i = d
		j = c
		k = e
		l = a9
		goto a
	}
	R = a8
	goto A
ay:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	cH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cG
	av = cH
	aw = cI
	ax = cJ
	goto az
aF:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a8 = 0
	goto g
aA:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a5 = cR
	goto aB
aC:
	a6 = 1
	m.StepsLeft = b - 1
	cS = Fn10948(m, P, av, aw, ax, a6)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == a6 {
		goto aF
	}
	a7 = cS
	goto aD
aE:
	a8 = a7
	goto g
B:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	S = c6
	goto C
D:
	m.StepsLeft = b - 1
	c8 = Fn4251(m, R, e, S)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		g = R
		h = S
		i = d
		j = c
		k = e
		l = 2
		goto a
	}
	ba = c8
	goto E
G:
	r = bb
	goto H
I:
	bc = da
	goto J
K:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 3) != 0 {
		goto aG
	}
	T = E
aH:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 4) != 0 {
		goto aI
	}
	U = T
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	bd = U
aL:
	x = bd
	ay = r
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 5) != 0 {
		goto aN
	}
	V = ay
aO:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 6) != 0 {
		goto aP
	}
	p = x
aQ:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 7) != 0 {
		goto aR
	}
	W = V
aS:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 8) != 0 {
		goto aT
	}
	X = W
aU:
	dw = m.G1
	if dw == 0 {
		goto aV
	}
	az = X
aW:
	dx = m.G1
	if dx == 0 {
		F = p
		G = az
		A = d
		H = c
		goto b
	}
	Y = p
	y = az
	goto L
aG:
	m.StepsLeft = b - 1
	dd = Fn446(m, d, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = E
		h = r
		i = d
		j = c
		k = e
		l = 3
		goto a
	}
	T = dd
	goto aH
aI:
	m.StepsLeft = b - 1
	dg = Fn4251(m, T, d, c)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		g = T
		h = r
		i = d
		j = c
		k = e
		l = 4
		goto a
	}
	U = dg
	goto aJ
aK:
	dj = base.B2i32(U < 0)
	if U < 0 {
		F = dj
		G = r
		A = d
		H = c
		goto b
	}
	bd = d
	goto aL
aN:
	m.StepsLeft = b - 1
	dl = Fn11114(m, x)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = x
		h = ay
		i = d
		j = c
		k = e
		l = 5
		goto a
	}
	V = dl
	goto aO
aP:
	m.StepsLeft = b - 1
	do = Fn432(m, x, e)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = x
		h = V
		i = d
		j = c
		k = e
		l = 6
		goto a
	}
	p = do
	goto aQ
aR:
	m.StepsLeft = b - 1
	dr = Fn446(m, p, c)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		g = p
		h = V
		i = d
		j = c
		k = e
		l = 7
		goto a
	}
	W = dr
	goto aS
aT:
	m.StepsLeft = b - 1
	du = Fn4251(m, W, p, c)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = p
		h = W
		i = d
		j = c
		k = e
		l = 8
		goto a
	}
	X = du
	goto aU
aV:
	be = base.B2i32(0 <= X)
	if 0 <= X {
		x = p
		ay = be
		goto aM
	}
	az = be
	goto aW
M:
	bf = base.B2i32(Y == 0)
	if Y == 0 {
		bo = bf
		bp = y
		aI = d
		bq = c
		br = e
		goto d
	}
	aA = bf
	goto N
O:
	m.StepsLeft = b - 1
	dA = Fn446(m, d, c)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = aA
		h = y
		i = d
		j = c
		k = e
		l = 9
		goto a
	}
	Z = dA
	goto P
Q:
	m.StepsLeft = b - 1
	dD = Fn4251(m, Z, d, c)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		g = Z
		h = y
		i = d
		j = c
		k = e
		l = 10
		goto a
	}
	aa = dD
	goto R
S:
	dG = base.B2i32(0 < aa)
	if 0 < aa {
		F = dG
		G = y
		A = d
		H = c
		goto b
	}
	bg = d
	goto T
V:
	m.StepsLeft = b - 1
	dI = Fn11114(m, z)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		g = z
		h = aB
		i = d
		j = c
		k = e
		l = 11
		goto a
	}
	ab = dI
	goto W
X:
	m.StepsLeft = b - 1
	dL = Fn432(m, z, e)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = z
		h = ab
		i = d
		j = c
		k = e
		l = 12
		goto a
	}
	s = dL
	goto Y
Z:
	m.StepsLeft = b - 1
	dO = Fn446(m, s, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		g = s
		h = ab
		i = d
		j = c
		k = e
		l = 13
		goto a
	}
	ac = dO
	goto aa
ab:
	m.StepsLeft = b - 1
	dR = Fn4251(m, ac, s, c)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		g = s
		h = ac
		i = d
		j = c
		k = e
		l = 14
		goto a
	}
	ad = dR
	goto ac
ad:
	bh = base.B2i32(ad <= 0)
	if ad <= 0 {
		z = s
		aB = bh
		goto U
	}
	bi = bh
	goto ae
af:
	m.G0 = u + 16
	m.StepsLeft = b
	return A
ag:
	bj = 2
	dW = m.G1
	if dW == bj {
		goto aX
	}
	ai = I
	aD = 1
	aE = bj
aY:
	d4 = m.G1
	if d4 == 2 {
		goto aZ
	}
	aF = 0
a0:
	eb = m.G1
	bk = 0
	if base.B2i32(eb == bk)|base.B2i32(aF == bk) != 0 {
		goto a1
	}
	aG = ai
a2:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aF == 1) != 0 {
		goto a3
	}
a4:
	eg = m.G1
	if eg == 0 {
		goto a5
	}
a6:
	eq = m.G1
	if eq == 1 {
		g = I
		h = ae
		i = af
		j = ag
		k = ah
		l = 15
		goto a
	}
	goto ah
aX:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ai = d1
	aD = d2
	aE = d3
	goto aY
h:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bn
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	goto a6
aZ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aF = ea
	goto a0
a1:
	m.StepsLeft = b - 1
	ec = Fn10881(m, ai, aD, aE)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bm = ai
		bn = 0
		goto h
	}
	aG = ec
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5273(m, aG)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ef = m.G1
	if ef == bl {
		bm = aG
		bn = bl
		goto h
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	et = Fn11114(m, aI)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = bo
		h = bp
		i = aI
		j = bq
		k = br
		l = 16
		goto a
	}
	goto e
	goto e
}
func Fn528(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, a9, ba, bb, bc, bd, h, be, bf, bg, bh, bi, bj, bk, J, b int32
	var ao, ap, w, aq, X, bl, bm, bn, bo, bp, bq, br, g, bs, bt, ar int32
	var as, K, x, d, bu, L, bv, bw, at, bx, y, t, e, by, au, bz int32
	var bA, Y, av, bB, f, aw, bC, ax, ay, az, aA, bD, bE, Z, aa, bF int32
	var aB, aC, aD, aE, bG, bH, ab, aF, aG, aH, aI, aJ, aK, bI, aL, aM int32
	var aN, aO, aP, aQ, ac, i, bJ, bK, ad, z, bL, N, bM, ae, bN, bO int32
	var aR, bP, bQ, aS, aT, A, B, bR, O, bS, bT, aU, bU, bV, aV, bW int32
	var bX, aW, aX, C, r, bY, P, bZ, af, ag, b0, b1, b2, b3, aY, Q int32
	var ah, b4, ai, aj, R, ak, b5, b6, b7, b8, aZ, al, D, u, b9, S int32
	var ca, a0, cb, cc, a1, cd, ce, a2, a3, T, E, cf, U, cg, V, ch int32
	var a4, ci, cj, a5, ck, cl, a6, a7, F, v, cm, am, cn, co, cp, cq int32
	var cr, a8, an, cs, ct, cu, cv, j, k, l, n, o, cw, cx, cy, cz int32
	var cA, cB, p, cC, cD, cE int32
	var cF, G, cG, W, H, I, q float64
	s = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	J = l0
	b = l1
	ao = s
	ap = s
	w = s
	aq = s
	X = s
	G = float64(0)
f:
	bl = m.G1
	if bl == 2 {
		goto g
	}
	g = s
h:
	bs = m.G1
	if bs == 0 {
		goto i
	}
	K = ao
	x = ap
	d = aq
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	L = K
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	y = L
	t = x
	e = X
n:
	by = m.G1
	au = 0
	if base.B2i32(by == au)|base.B2i32(g == au) != 0 {
		goto o
	}
	W = G
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	aM = y
	aN = w
	aO = e
r:
	aP = aM
	aQ = t
	ac = aN
	i = aO
	H = W
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	ad = aP
	z = aQ
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	N = ad
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	aR = z
y:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	aT = N
A:
	A = aT
	B = aR
B:
	bR = m.G1
	if bR != 0 {
		goto C
	}
	O = base.B2i32(A < 213447717)
D:
	bS = m.G1
	if bS == 0 {
		goto E
	}
F:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	aV = B
H:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	aX = A
J:
	C = aX
	r = aV
K:
	bY = m.G1
	if bY == 0 {
		goto L
	}
	P = O
M:
	bZ = m.G1
	if bZ == 0 {
		goto N
	}
	ag = P
O:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
Q:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
	aY = C
S:
	Q = aY
	ah = ag
c:
	b4 = m.G1
	if b4 == 0 {
		goto T
	}
	ai = Q
	aj = r
	R = ah
	ak = i
	I = H
U:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
W:
	b7 = m.G1
	if b7 == 0 {
		goto X
	}
	al = ai
	D = aj
	u = ak
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	S = al
aa:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
	a1 = D
ac:
	cd = m.G1
	if cd == 0 {
		goto ad
	}
	a3 = S
ae:
	T = a3
	E = a1
af:
	cf = m.G1
	if cf != 0 {
		goto ag
	}
	U = base.B2i32(T < 213447717)
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	V = T
aj:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	a5 = E
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	a7 = V
an:
	F = a7
	v = a5
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	am = U
aq:
	cn = m.G1
	if cn == 0 {
		goto ar
	}
as:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 7) != 0 {
		goto at
	}
au:
	cq = m.G1
	if cq == 0 {
		goto av
	}
	a8 = F
aw:
	an = a8
d:
	cs = m.G1
	if base.B2i32(cs == 0)&base.B2i32(an == u) != 0 {
		goto b
	}
ax:
	ct = m.G1
	if ct == 0 {
		goto ay
	}
b:
	cv = m.G1
	if cv == 0 {
		goto az
	}
aA:
	m.StepsLeft = c
	return
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
	bd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cF = *(*float64)(unsafe.Add(a, uint32(h)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = be
	b = bk
	ao = bf
	ap = bg
	w = bh
	aq = bi
	X = bj
	G = cF
	goto f
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = o
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(p)+28)) = q
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 36
	m.StepsLeft = c
	return
g:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	g = br
	goto h
i:
	bt = m.G0
	ar = bt + -64
	m.G0 = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	K = as & 128
	x = as
	d = ar
	goto j
k:
	if K != 0 {
		ai = K
		aj = x
		R = w
		ak = X
		I = G
		goto U
	}
	L = base.B2i32(x&1 == 0)
	goto l
m:
	if L != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(b)+20))
		bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
		y = bx
		t = int32(uint32(at)>>17) & 31
		e = int32(uint32(at)>>22) & 15
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = L
	aQ = x
	ac = w
	i = bw
	H = G
	goto s
o:
	m.StepsLeft = c - 1
	cG = Fn517(m, b)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = y
		k = t
		l = w
		n = e
		q = G
		o = 0
		goto a
	}
	W = cG
	goto p
q:
	Y = d + 60
	av = d + 56
	bB = base.B2i32(e < 3)
	f = y - bB
	if base.F64_eq(W, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aB
	}
	if e < 3 {
		goto aC
	}
	aa = e
aD:
	bF = base.I32_div_s(aa*979-2919, int32(32))
	aB = f * 1461
	aC = 2
	if f < 0 {
		goto aE
	}
	aD = int32(uint32(aB) >> (uint(aC) % 32))
aF:
	if f < 0 {
		goto aG
	}
	bH = base.I32_div_u_s(f, int32(100))
	ab = bH
aH:
	aF = t + bF + aD - ab + ab>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(aF), W) != 0 {
		goto aI
	}
	aI = aF
	aJ = 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(av))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y))) = aI
aK:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = bI | 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = aL
	aN = Y
	aO = aK
	goto r
aB:
	if e < 3 {
		goto aL
	}
	aw = e
aM:
	bC = base.I32_div_s(aw*979-2919, int32(32))
	ax = f * 1461
	ay = 2
	if f < 0 {
		goto aN
	}
	az = int32(uint32(ax) >> (uint(ay) % 32))
aO:
	if f < 0 {
		goto aP
	}
	bE = base.I32_div_u_s(f, int32(100))
	Z = bE
aQ:
	*(*int32)(unsafe.Add(a, uint32(Y))) = t + bC + az - Z + Z>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	goto aK
aL:
	aw = e + 12
	goto aM
aN:
	az = ax >> (uint(ay) % 32)
	goto aO
aP:
	aA = -1
	bD = base.I32_div_u_s(f^aA, int32(100))
	Z = bD ^ aA
	goto aQ
aC:
	aa = e + 12
	goto aD
aE:
	aD = aB >> (uint(aC) % 32)
	goto aF
aG:
	aE = -1
	bG = base.I32_div_u_s(f^aE, int32(100))
	ab = bG ^ aE
	goto aH
aI:
	aG = 0
	if e < 3 {
		goto aR
	}
	aH = aG
aS:
	aI = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(y+aH+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aa+1), float64(30.6001)))), base.F64_convert_i32_s(t)), float64(-1524)))
	aJ = aG
	goto aJ
aR:
	aH = -1
	goto aS
t:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = base.B2i32(i < 0)
	z = bK
	goto u
v:
	if ad != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
		N = d + 16
		goto w
	}
	A = i
	B = z
	goto B
x:
	ae = 1
	m.StepsLeft = c - 1
	bN = Fn10915(m, z, 45, ae, N)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == ae {
		j = N
		k = z
		l = ac
		n = i
		q = H
		o = ae
		goto a
	}
	aR = bN
	goto y
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = bQ + 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aT = aS
	goto A
C:
	O = ac
	goto D
E:
	if O != 0 {
		C = A
		r = B
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto F
G:
	aU = 1
	m.StepsLeft = c - 1
	bU = Fn10915(m, B, 43, aU, d)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == aU {
		j = A
		k = B
		l = O
		n = i
		q = H
		o = 2
		goto a
	}
	aV = bU
	goto H
I:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = bX - 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = aW
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	P = base.B2i32(r == 0)
	goto M
N:
	if P != 0 {
		Q = C
		ah = P
		goto c
	}
	af = r & 3
	if af != 0 {
		Q = C
		ah = af
		goto c
	}
	ag = af
	goto O
P:
	m.StepsLeft = c - 1
	Fn5669(m, J, r)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		j = C
		k = r
		l = ag
		n = i
		q = H
		o = 3
		goto a
	}
	goto Q
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = b3
	goto S
T:
	if Q != i {
		goto ax
	}
	goto b
V:
	m.StepsLeft = c - 1
	Fn523(m, b)
	a = m.M
	c = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		j = ai
		k = aj
		l = R
		n = ak
		q = I
		o = 4
		goto a
	}
	goto W
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = base.B2i32(aZ < 0)
	D = b8
	u = aZ
	goto Y
Z:
	if al != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = 3
		S = d + 48
		goto aa
	}
	T = u
	E = D
	goto af
ab:
	a0 = 1
	m.StepsLeft = c - 1
	cb = Fn10915(m, D, 45, a0, S)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == a0 {
		j = S
		k = D
		l = R
		n = u
		q = I
		o = 5
		goto a
	}
	a1 = cb
	goto ac
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = ce + 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = a2
	goto ae
ag:
	U = R
	goto ah
ai:
	if U != 0 {
		F = T
		v = E
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	V = d + 32
	goto aj
ak:
	a4 = 1
	m.StepsLeft = c - 1
	ci = Fn10915(m, E, 43, a4, V)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == a4 {
		j = V
		k = E
		l = U
		n = u
		q = I
		o = 6
		goto a
	}
	a5 = ci
	goto al
am:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = cl - 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = a6
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	am = base.B2i32(v == 0)
	goto aq
ar:
	if am != 0 {
		an = F
		goto d
	}
	if v&3 != 0 {
		an = F
		goto d
	}
	goto as
at:
	m.StepsLeft = c - 1
	Fn5669(m, J, v)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		j = F
		k = v
		l = am
		n = u
		q = I
		o = 7
		goto a
	}
	goto au
av:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = cr
	goto aw
ay:
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cu & -5
	goto b
az:
	m.G0 = d - -64
	goto aA
}
func Fn777(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, dw, dx, dy, dz, dA, g, dB, dC, dD, dE, c, b8, b9, G, dF int32
	var dG, dH, dI, dJ, dK, dL, h, dM, dN, ca, a8, cb, dO, dP, dQ, ao int32
	var ap, dR, cc, cd, dS, dT, dU, dV, dW, a9, dX, dY, dZ, aq, ar, ce int32
	var d0, d1, d2, d3, d4, d5, d6, cf, d7, d8, cg, S, d9, ch, ea, eb int32
	var ba, ec, ed, ee, ef, ci, eg, eh, cj, bb, ei, ej, ek, el, em, en int32
	var bc, eo, ep, eq, ck, er, as, es, at, et, eu, cl, bd, cm, ev, ew int32
	var ex, au, T, ey, be, ez, eA, eB, eC, eD, U, eE, eF, eG, eH, eI int32
	var e, V, n, cn, J, eJ, eK, eL, eM, eN, eO, eP, W, eQ, X, eR int32
	var eS, bf, bg, eT, co, eU, eV, K, eW, cp, eX, o, Y, eY, eZ, e0 int32
	var cq, e1, e2, cr, e3, bh, e4, e5, av, e6, e7, e8, cs, ct, e9, Z int32
	var aw, ax, fa, fb, fc, ay, az, aA, aB, fd, fe, ff, fg, fh, fi, aa int32
	var fj, fk, fl, aC, cu, fm, bi, fn, L, cv, fo, aD, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, aE, fy, fz, fA, fB, fC, fD, fE, fF, cw, cx int32
	var fG, fH, cy, fI, fJ, fK, fL, fM, fN, cz, fO, fP, fQ, fR, fS, cA int32
	var fT, cB, bj, fU, cC, cD, fV, cE, p, bk, fW, fX, cF, bl, i, fY int32
	var fZ, f0, cG, bm, f1, aF, ab, f2, f3, f4, f5, bn, f6, aG, cH, bo int32
	var f7, cI, f8, cJ, bp, cK, f9, ga, gb, aH, aI, gc, cL, gd, ge, gf int32
	var gg, gh, bq, gi, gj, gk, aJ, aK, cM, gl, gm, gn, gp, gq, gr, gs int32
	var cN, gt, gu, cO, ac, gv, cP, gw, gx, br, gy, gz, gA, gB, cQ, gC int32
	var gD, cR, bs, gE, gF, gG, gH, gI, gJ, bt, gK, gL, gM, cS, gN, ad int32
	var gO, gP, gQ, cT, bu, cU, gR, gS, gT, aL, aM, gU, bv, gV, gW, gX int32
	var gY, gZ, ae, g0, g1, g2, g3, g4, f, af, q, cV, N, g5, g6, g7 int32
	var g8, g9, ha, hb, ag, hc, ah, hd, he, bw, bx, hf, cW, hg, hh, O int32
	var hi, cX, hj, r, ai, hk, hl, hm, cY, hn, ho, cZ, hp, by, hq, hr int32
	var aN, hs, ht, hu, c0, c1, hv, aj, aO, aP, hw, hx, hy, aQ, aR, aS int32
	var aT, hz, hA, hB, hC, hD, hE, ak, hF, hG, hH, aU, hI, bz, hJ, bA int32
	var c2, hK, c3, c4, bB, bC, bD, hL, aV, bE, bF, hM, bG, hN, hO, hP int32
	var hQ, hR, bH, hS, hT, hU, aW, c5, c6, hV, hW, hX, hY, hZ, h0, h1 int32
	var aX, h2, h3, bI, s, aY, h4, c7, h5, h6, P, h7, h8, aZ, h9, ia int32
	var a0, a1, ib, c8, ic, id, al, Q, ie, ig, a2, ih, ii, ij, bJ, bK int32
	var ik, bL, bM, bN, bO, il, im, in, io, ip, iq, bP, ir, is, it, c9 int32
	var iu, da, db, a3, bQ, iv, a4, a5, iw, dc, dd, de, bR, df, ix, iy int32
	var iz, dg, bS, iA, t, u, v, w, iB, iC, iD, iE, iF, iG, j, iH int32
	var iI, iJ int32
	var a6, iK, iL, iM, iN, iO, d, H, x, am, I, dh, k, iP, bT, y int64
	var bU, di, bV, z, l, a7, bW, dj, A, bX, iQ, R, dk, dl, dm, dn int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, do, dp, dq, dr, iR, ds, dt, du int64
	var b6, b7, dv, B, C, D, E, F int64
	_, _ = eZ, hl
	an = 0
	a6 = 0
	dw = m.G1
	if dw == 2 {
		goto s
	}
	c = l0
	d = l1
	b8 = an
	b9 = an
	G = an
	H = a6
	x = a6
	am = a6
	I = a6
t:
	dF = m.G1
	if dF == 2 {
		goto u
	}
	h = an
v:
	dM = m.G1
	if dM == 0 {
		goto w
	}
	ao = b8
	ap = b9
x:
	dR = m.G1
	cc = 0
	if base.B2i32(dR == cc)|base.B2i32(h == cc) != 0 {
		goto y
	}
	as = ao
z:
	es = m.G1
	if es != 0 {
		goto A
	}
	at = base.B2i32(as != 2)
B:
	et = m.G1
	if et == 0 {
		goto C
	}
	au = as
	T = at
D:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	bi = au
F:
	fn = m.G1
	if fn == 0 {
		cC = bi
		cD = T
		k = 0
		goto G
	}
	L = bi
	cv = T
H:
	fo = m.G1
	if fo != 0 {
		goto I
	}
	aD = base.B2i32(L&1 == 0)
J:
	fp = m.G1
	if aD|fp != 0 {
		goto K
	}
	bj = L >> 1
L:
	fU = m.G1
	if fU != 0 {
		goto M
	}
	dh = base.I64_extend_i32_u(bj)
N:
	cC = bj
	cD = aD
	k = dh
G:
	fV = m.G1
	if fV == 0 {
		goto O
	}
	p = cC
	bk = cD
P:
	fW = m.G1
	if fW == 0 {
		goto Q
	}
	bl = p
	i = bk
	bT = H
R:
	fY = m.G1
	if fY == 0 {
		goto S
	}
	aF = bl
	ab = G
	z = bT
	l = x
	a7 = I
T:
	f2 = m.G1
	if f2 == 0 {
		goto U
	}
V:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
	bn = ab
X:
	f6 = m.G1
	if f6 == 0 {
		goto Y
	}
	cH = bn
	dj = a7
Z:
	bo = cH
	A = dj
i:
	f7 = m.G1
	if f7 == 0 {
		goto aa
	}
	R = d
	aH = aF
	aI = bo
ab:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(h == 4) != 0 {
		goto ac
	}
	ad = aH
ad:
	gO = m.G1
	if gO == 0 {
		goto ae
	}
	aL = ad
	aM = aI
af:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
	bz = aL
ah:
	hJ = m.G1
	if hJ == 0 {
		do = R
		db = bz
		a3 = i
		dp = z
		dq = l
		dr = A
		bQ = 3
		goto ai
	}
	dk = R
	bA = bz
	c2 = aM
	dl = z
	dm = l
	dn = A
aj:
	hK = m.G1
	if hK == 0 {
		goto ak
	}
	bY = dk
	bB = bA
	bC = i
	bD = c2
	bZ = dl
	b0 = dm
	b1 = dn
j:
	hL = m.G1
	if hL == 0 {
		goto al
	}
	b2 = bY
	aV = bB
	bE = bC
	bF = bD
	b3 = bZ
	b4 = b0
	b5 = b1
am:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(h == 6) != 0 {
		goto an
	}
	da = bF
ao:
	do = b2
	db = aV
	a3 = bE
	dp = b3
	dq = b4
	dr = b5
	bQ = da
ai:
	iv = m.G1
	if iv == 0 {
		goto ap
	}
	b7 = do
	bR = db
	df = a3
	dv = dp
aq:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(h == 7) != 0 {
		goto ar
	}
	dg = bR
as:
	bS = dg
k:
	iA = m.G1
	if iA == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 56
	dA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	dC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	iK = *(*int64)(unsafe.Add(a, uint32(g)+24))
	iL = *(*int64)(unsafe.Add(a, uint32(g)+32))
	iM = *(*int64)(unsafe.Add(a, uint32(g)+40))
	iN = *(*int64)(unsafe.Add(a, uint32(g)+48))
	iO = *(*int64)(unsafe.Add(a, uint32(g)+4))
	c = dB
	d = iO
	b8 = dC
	b9 = dD
	G = dE
	H = iK
	x = iL
	am = iM
	I = iN
	goto t
a:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = w
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = F
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 56
	m.StepsLeft = b
	return 0
u:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	h = dL
	goto v
w:
	dN = m.G0
	ca = 16
	a8 = dN - ca
	m.G0 = a8
	m.StepsLeft = b - 1
	cb = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cb
	dO = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+8)))
	m.G0 = a8 + ca
	dQ = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = dP
	ap = dQ
	goto x
y:
	cd = 0
	dS = m.G1
	if dS == 2 {
		goto au
	}
	aq = ao
	ar = ap
	ce = cd
av:
	d0 = m.G1
	if d0 == 2 {
		goto aw
	}
	cf = cd
ax:
	d7 = m.G1
	if d7 == 0 {
		goto ay
	}
	S = ce
az:
	d9 = m.G1
	ch = 0
	if base.B2i32(d9 == ch)|base.B2i32(cf == ch) != 0 {
		goto aA
	}
	ba = aq
aB:
	ec = m.G1
	if ec == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	er = m.G1
	if er == 1 {
		B = d
		t = ao
		u = ap
		v = G
		C = H
		D = x
		E = am
		F = I
		w = 0
		goto a
	}
	as = ck
	goto z
au:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(a9)))
	dY = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	aq = dX
	ar = dY
	ce = dZ
	goto av
aD:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aq
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = S
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 12
	ck = 0
	goto l
aw:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	cf = d6
	goto ax
ay:
	d8 = m.G0
	cg = d8 - 16
	m.G0 = cg
	S = cg
	goto az
aA:
	m.StepsLeft = b - 1
	ea = Fn5144(m, aq, 27882368)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aD
	}
	ba = ea
	goto aB
aC:
	if ar == 3249 {
		goto aE
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ba+24)))
	ci = *(*int32)(unsafe.Add(a, uint32(ef+48)))
	if ci == 0 {
		bb = 2
		goto m
	}
	m.StepsLeft = b - 1
	eg = Fn10069(m, ci, ar, S+12)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if eg != 0 {
		goto aF
	}
	cj = 2
aG:
	bb = cj
m:
	m.G0 = S + 16
	ck = bb
	goto l
aE:
	ed = *(*int32)(unsafe.Add(a, uint32(ba+24)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+52)))
	bb = ee
	goto m
aF:
	cj = eh
	goto aG
A:
	at = ap
	goto B
C:
	if at != 0 {
		L = as
		cv = at
		goto H
	}
	eu = m.G0
	cl = 16
	bd = eu - cl
	m.G0 = bd
	m.StepsLeft = b - 1
	cm = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cm
	ev = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+8)))
	m.G0 = bd + cl
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	au = ew
	T = ex
	goto D
E:
	be = 0
	ez = m.G1
	if ez == 2 {
		goto aH
	}
	e = au
	V = T
	n = 1
	cn = be
	J = be
aI:
	eJ = m.G1
	if eJ == 2 {
		goto aJ
	}
	W = be
aK:
	eQ = m.G1
	if eQ != 0 {
		goto aL
	}
	X = base.B2i32(e == 0)
aM:
	eR = m.G1
	if eR == 0 {
		goto aN
	}
	bg = X
aO:
	eT = m.G1
	co = 0
	if base.B2i32(eT == co)|base.B2i32(W == co) != 0 {
		goto aP
	}
	K = bg
aQ:
	eW = m.G1
	if eW == 0 {
		goto aR
	}
	o = e
	Y = J
aS:
	eY = m.G1
	if eY|Y == 0 {
		goto aT
	}
	e0 = m.G1
	if o != 0 {
		goto aU
	}
	cq = 1
aV:
	if cq != 0 {
		goto aW
	}
	av = o
aX:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(W == 2) != 0 {
		goto aY
	}
	cs = av
aZ:
	ct = cs
a0:
	e9 = m.G1
	if e9 == 0 {
		goto a1
	}
	Z = ct
	aw = K
	ax = Y
f:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(W == 3) != 0 {
		goto a2
	}
a3:
	fc = m.G1
	if fc == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cu = 1
	fm = m.G1
	if fm == cu {
		B = d
		t = au
		u = T
		v = G
		C = H
		D = x
		E = am
		F = I
		w = cu
		goto a
	}
	bi = aC
	goto F
aH:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 20
	eD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(U)))
	eF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e = eE
	V = eI
	n = eF
	cn = eG
	J = eH
	goto aI
c:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = aB
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = aA
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 20
	aC = 0
	goto b
aJ:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	W = eP
	goto aK
aL:
	X = cn
	goto aM
aN:
	if X != 0 {
		Z = e
		aw = X
		ax = J
		goto f
	}
	if e&3 != 0 {
		Z = e
		aw = X
		ax = J
		goto f
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bf = eS & 8
	if bf != 0 {
		Z = e
		aw = bf
		ax = J
		goto f
	}
	bg = bf
	goto aO
aP:
	m.StepsLeft = b - 1
	eU = Fn5144(m, e, 27882368)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		ay = e
		az = bg
		aA = J
		aB = 0
		goto c
	}
	K = eU
	goto aQ
aR:
	cp = *(*int32)(unsafe.Add(a, uint32(K+24)))
	if V != 3249 {
		eX = *(*int32)(unsafe.Add(a, uint32(cp+48)))
		o = eX
		Y = base.B2i32(n != 2)
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cp+52))) = n
	aC = n
	goto b
aT:
	if o == 0 {
		ct = o
		goto a0
	}
	m.StepsLeft = b - 1
	eZ = Fn10072(m, o, V)
	a = m.M
	b = m.StepsLeft
	aC = n
	goto b
aU:
	cq = e0
	goto aV
aW:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(W == 1) != 0 {
		goto a5
	}
	bh = o
a6:
	e4 = m.G1
	if e4 == 0 {
		goto a7
	}
a8:
	av = bh
	goto aX
a5:
	m.StepsLeft = b - 1
	e2 = Fn10064(m, 0)
	a = m.M
	b = m.StepsLeft
	cr = 1
	e3 = m.G1
	if e3 == cr {
		ay = o
		az = K
		aA = Y
		aB = cr
		goto c
	}
	bh = e2
	goto a6
a7:
	e5 = *(*int32)(unsafe.Add(a, uint32(K+24)))
	*(*int32)(unsafe.Add(a, uint32(e5+48))) = bh
	goto a8
aY:
	m.StepsLeft = b - 1
	e7 = Fn10070(m, av, V, n)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		ay = av
		az = K
		aA = Y
		aB = 2
		goto c
	}
	cs = e7
	goto aZ
a1:
	aC = n
	goto b
a2:
	m.StepsLeft = b - 1
	Fn5242(m, Z, 25196699, 0)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		ay = Z
		az = aw
		aA = ax
		aB = 3
		goto c
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aD = cv
	goto J
K:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(h == 2) != 0 {
		goto a9
	}
	cB = L
ba:
	bj = cB
	goto L
a9:
	fr = m.G1
	if fr == 2 {
		goto bb
	}
	aE = L
bc:
	fy = m.G1
	fz = m.G1
	if fz == 2 {
		goto bd
	}
	cw = 0
be:
	if base.B2i32(fy == 0)|base.B2i32(cw == 0) != 0 {
		goto bf
	}
	cy = aE
bg:
	fI = m.G1
	if fI == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fT = m.G1
	if fT == 1 {
		B = d
		t = L
		u = aD
		v = G
		C = H
		D = x
		E = am
		F = I
		w = 2
		goto a
	}
	cB = cA
	goto ba
bb:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	aE = fx
	goto bc
bi:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = cx
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cz = 4
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + cz
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = aE
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + cz
	cA = 0
	goto n
bd:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cw = fF
	goto be
bf:
	cx = 0
	m.StepsLeft = b - 1
	fG = Fn7510(m, aE, cx)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto bi
	}
	cy = fG
	goto bg
bh:
	cA = cy
	goto n
M:
	dh = am
	goto N
O:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	p = cE
	bk = base.B2i32(3 < uint32(cE))
	goto P
Q:
	if bk == 0 {
		goto bj
	}
bk:
	cF = p - 65533
	switch cF {
	case 0, 2:
		bY = d
		bB = p
		bC = cF
		bD = G
		bZ = H
		b0 = x
		b1 = I
		goto j
	default:
	}
	iP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bl = base.I32_extend16_s(p)
	i = c + 28
	bT = iP
	goto R
bj:
	fX = base.B2i32(p != 2)
	if p != 2 {
		bY = d
		bB = p
		bC = fX
		bD = G
		bZ = H
		b0 = x
		b1 = I
		goto j
	}
	goto bk
S:
	y = bT
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = base.B2i32(y == 0)
	if y == 0 {
		dk = d
		bA = bl
		c2 = fZ
		dl = y
		dm = x
		dn = y
		goto aj
	}
	bU = y - 1
	f0 = *(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(bU)<<2)))
	if f0 == 0 {
		y = bU
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	cG = c + 24
	di = 1
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = di - 1
	bm = cG + 4
	f1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if f1 == 0 {
		cG = bm
		di = bV
		goto bm
	}
	aF = bm
	ab = base.B2i32(bV == 0)
	z = bU
	l = bV
	a7 = y
	goto T
U:
	if ab != 0 {
		bo = ab
		A = a7
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z + l + 1
	goto V
W:
	m.StepsLeft = b - 1
	f4 = Fn666(m, c, l)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		B = d
		t = aF
		u = i
		v = ab
		C = z
		D = l
		E = k
		F = a7
		w = 3
		goto a
	}
	bn = f4
	goto X
Y:
	if bn == 0 {
		goto bn
	}
	bW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aG = base.I32_wrap_i64(bW) << 2
	if aG == 0 {
		bo = aG
		A = bW
		goto i
	}
	base.MemoryCopy(m, i, aF, aG)
	cH = aG
	dj = bW
	goto Z
bn:
	m.StepsLeft = b
	return -1
aa:
	cI = 0
	if k == 0 {
		bS = cI
		goto k
	}
	if d == 0 {
		goto bo
	}
	bX = d + 1
bp:
	iQ = base.I64_div_u_s(k+8, int64(9))
	if uint64(bX) < uint64(iQ) {
		bS = cI
		goto k
	}
	f8 = m.G0
	cJ = 16
	bp = f8 - cJ
	m.G0 = bp
	m.StepsLeft = b - 1
	cK = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cK
	f9 = *(*int32)(unsafe.Add(a, uint32(cK+28)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9+8)))
	m.G0 = bp + cJ
	gb = *(*int32)(unsafe.Add(a, _consts[6]))
	R = bX
	aH = ga
	aI = gb
	goto ab
bo:
	bX = A
	goto bp
ac:
	cL = 0
	gd = m.G1
	if gd == 2 {
		goto bq
	}
	aJ = aH
	aK = aI
	cM = cL
br:
	gl = m.G1
	if gl == 2 {
		goto bs
	}
	cN = cL
bt:
	gt = m.G1
	if gt == 0 {
		goto bu
	}
	ac = cM
bv:
	gv = m.G1
	cP = 0
	if base.B2i32(gv == cP)|base.B2i32(cN == cP) != 0 {
		goto bw
	}
	br = aJ
bx:
	gy = m.G1
	if gy == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gN = m.G1
	if gN == 1 {
		B = R
		t = aH
		u = i
		v = aI
		C = z
		D = l
		E = k
		F = A
		w = 4
		goto a
	}
	ad = cS
	goto ad
bq:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 12
	gh = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(bq)))
	gj = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	aJ = gi
	aK = gj
	cM = gk
	goto br
bz:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = 0
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aJ
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = ac
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 12
	cS = 0
	goto o
bs:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cN = gs
	goto bt
bu:
	gu = m.G0
	cO = gu - 16
	m.G0 = cO
	ac = cO
	goto bv
bw:
	m.StepsLeft = b - 1
	gw = Fn5144(m, aJ, 27882368)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bz
	}
	br = gw
	goto bx
by:
	if aK == 3249 {
		goto bA
	}
	gB = *(*int32)(unsafe.Add(a, uint32(br+24)))
	cQ = *(*int32)(unsafe.Add(a, uint32(gB+48)))
	if cQ == 0 {
		bs = 2
		goto p
	}
	m.StepsLeft = b - 1
	gC = Fn10069(m, cQ, aK, ac+12)
	a = m.M
	b = m.StepsLeft
	gD = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if gC != 0 {
		goto bB
	}
	cR = 2
bC:
	bs = cR
p:
	m.G0 = ac + 16
	cS = bs
	goto o
bA:
	gz = *(*int32)(unsafe.Add(a, uint32(br+24)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+52)))
	bs = gA
	goto p
bB:
	cR = gD
	goto bC
ae:
	gP = base.B2i32(ad != 2)
	if ad != 2 {
		b2 = R
		aV = ad
		bE = i
		bF = gP
		b3 = z
		b4 = l
		b5 = A
		goto am
	}
	gQ = m.G0
	cT = 16
	bu = gQ - cT
	m.G0 = bu
	m.StepsLeft = b - 1
	cU = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cU
	gR = *(*int32)(unsafe.Add(a, uint32(cU+28)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+8)))
	m.G0 = bu + cT
	gT = *(*int32)(unsafe.Add(a, _consts[6]))
	aL = gS
	aM = gT
	goto af
ag:
	bv = 0
	gV = m.G1
	if gV == 2 {
		goto bD
	}
	f = aL
	af = aM
	q = 7
	cV = bv
	N = bv
bE:
	g5 = m.G1
	if g5 == 2 {
		goto bF
	}
	ag = bv
bG:
	hc = m.G1
	if hc != 0 {
		goto bH
	}
	ah = base.B2i32(f == 0)
bI:
	hd = m.G1
	if hd == 0 {
		goto bJ
	}
	bx = ah
bK:
	hf = m.G1
	cW = 0
	if base.B2i32(hf == cW)|base.B2i32(ag == cW) != 0 {
		goto bL
	}
	O = bx
bM:
	hi = m.G1
	if hi == 0 {
		goto bN
	}
	r = f
	ai = N
bO:
	hk = m.G1
	if hk|ai == 0 {
		goto bP
	}
	hm = m.G1
	if r != 0 {
		goto bQ
	}
	cY = 1
bR:
	if cY != 0 {
		goto bS
	}
	aN = r
bT:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(ag == 2) != 0 {
		goto bU
	}
	c0 = aN
bV:
	c1 = c0
bW:
	hv = m.G1
	if hv == 0 {
		goto bX
	}
	aj = c1
	aO = O
	aP = ai
g:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(ag == 3) != 0 {
		goto bY
	}
bZ:
	hy = m.G1
	if hy == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hI = m.G1
	if hI == 1 {
		B = R
		t = aL
		u = i
		v = aM
		C = z
		D = l
		E = k
		F = A
		w = 5
		goto a
	}
	bz = aU
	goto ah
bD:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 20
	gZ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	g1 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f = g0
	af = g4
	q = g1
	cV = g2
	N = g3
	goto bE
e:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = aT
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = aS
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 20
	aU = 0
	goto d
bF:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	ag = hb
	goto bG
bH:
	ah = cV
	goto bI
bJ:
	if ah != 0 {
		aj = f
		aO = ah
		aP = N
		goto g
	}
	if f&3 != 0 {
		aj = f
		aO = ah
		aP = N
		goto g
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bw = he & 8
	if bw != 0 {
		aj = f
		aO = bw
		aP = N
		goto g
	}
	bx = bw
	goto bK
bL:
	m.StepsLeft = b - 1
	hg = Fn5144(m, f, 27882368)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		aQ = f
		aR = bx
		aS = N
		aT = 0
		goto e
	}
	O = hg
	goto bM
bN:
	cX = *(*int32)(unsafe.Add(a, uint32(O+24)))
	if af != 3249 {
		hj = *(*int32)(unsafe.Add(a, uint32(cX+48)))
		r = hj
		ai = base.B2i32(q != 2)
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cX+52))) = q
	aU = q
	goto d
bP:
	if r == 0 {
		c1 = r
		goto bW
	}
	m.StepsLeft = b - 1
	hl = Fn10072(m, r, af)
	a = m.M
	b = m.StepsLeft
	aU = q
	goto d
bQ:
	cY = hm
	goto bR
bS:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(ag == 1) != 0 {
		goto b1
	}
	by = r
b2:
	hq = m.G1
	if hq == 0 {
		goto b3
	}
b4:
	aN = by
	goto bT
b1:
	m.StepsLeft = b - 1
	ho = Fn10064(m, 0)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	hp = m.G1
	if hp == cZ {
		aQ = r
		aR = O
		aS = ai
		aT = cZ
		goto e
	}
	by = ho
	goto b2
b3:
	hr = *(*int32)(unsafe.Add(a, uint32(O+24)))
	*(*int32)(unsafe.Add(a, uint32(hr+48))) = by
	goto b4
bU:
	m.StepsLeft = b - 1
	ht = Fn10070(m, aN, af, q)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		aQ = aN
		aR = O
		aS = ai
		aT = 2
		goto e
	}
	c0 = ht
	goto bV
bX:
	aU = q
	goto d
bY:
	m.StepsLeft = b - 1
	Fn5242(m, aj, 25196699, 0)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		aQ = aj
		aR = aO
		aS = aP
		aT = 3
		goto e
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c3
	if bA <= c3 {
		goto b5
	}
	c4 = 1
b6:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(c4)
	m.StepsLeft = b
	return -1
b5:
	c4 = -1
	goto b6
al:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b
	return -1
an:
	bG = 0
	hN = m.G1
	if hN == 2 {
		goto b7
	}
	aW = aV
	c5 = bG
	c6 = bG
b8:
	hV = m.G1
	if hV == 2 {
		goto b9
	}
	aX = bG
ca:
	h2 = m.G1
	if h2 == 0 {
		goto cb
	}
	s = c5
	aY = c6
cc:
	h4 = m.G1
	c7 = 0
	if base.B2i32(h4 == c7)|base.B2i32(aX == c7) != 0 {
		goto cd
	}
	P = aW
ce:
	h7 = m.G1
	if h7 == 0 {
		goto cf
	}
	aZ = aY
cg:
	h9 = m.G1
	if h9 == 0 {
		goto ch
	}
	a0 = P
	a1 = s
ci:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(aX == 1) != 0 {
		goto cj
	}
ck:
	id = m.G1
	if id == 0 {
		goto cl
	}
	al = a0
	Q = a1
cm:
	ie = m.G1
	if ie == 0 {
		goto cn
	}
	a2 = al
co:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(aX == 2) != 0 {
		goto cp
	}
cq:
	ij = m.G1
	if ij == 0 {
		goto cr
	}
	bJ = a2
	bK = Q
q:
	ik = m.G1
	if ik == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iu = m.G1
	if iu == 1 {
		B = b2
		t = aV
		u = bE
		v = bF
		C = b3
		D = b4
		E = k
		F = b5
		w = 6
		goto a
	}
	da = c9
	goto ao
b7:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 12
	hR = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(bH)))
	hT = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aW = hS
	c5 = hU
	c6 = hT
	goto b8
h:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = bO
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bL
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bN
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 12
	c9 = 0
	goto r
b9:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	aX = h1
	goto ca
cb:
	h3 = m.G0
	bI = h3 - 32
	m.G0 = bI
	s = bI
	aY = bI + 28
	goto cc
cd:
	m.StepsLeft = b - 1
	h5 = Fn7510(m, aW, aY)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		bL = aW
		bM = s
		bN = aY
		bO = 0
		goto h
	}
	P = h5
	goto ce
cf:
	h8 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	aZ = base.B2i32(h8 == 0)
	goto cg
ch:
	if aZ != 0 {
		al = P
		Q = s
		goto cm
	}
	if 4294934527 < uint32(P) {
		bJ = P
		bK = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = P
	ia = *(*int32)(unsafe.Add(a, _consts[7]))
	a0 = ia
	a1 = s + 16
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn5099(m, a0, 25368259, a1)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	ic = m.G1
	if ic == c8 {
		bL = a0
		bM = a1
		bN = aZ
		bO = c8
		goto h
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	if uint32(al) < 65536 {
		bJ = al
		bK = Q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al
	ig = *(*int32)(unsafe.Add(a, _consts[7]))
	a2 = ig
	goto co
cp:
	m.StepsLeft = b - 1
	Fn5099(m, a2, 25368312, Q)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		bL = a2
		bM = Q
		bN = aZ
		bO = 2
		goto h
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.G0 = bK + 32
	c9 = bJ & 65535
	goto r
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 == 0 {
		goto ct
	}
	iR = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ds = k + iR*-9
	if 10 <= uint32(a4) {
		goto cu
	}
	dd = a4
	de = a3
	b6 = ds
cv:
	b7 = b6 + 8
	bR = dd
	df = de
	dv = b6
	goto aq
ct:
	m.StepsLeft = b
	return 0
cu:
	a5 = a4
	dt = ds
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = dt - 1
	iw = base.B2i32(99 < uint32(a5))
	dc = base.I32_div_u_s(a5, int32(10))
	if 99 < uint32(a5) {
		a5 = dc
		dt = du
		goto cw
	}
	dd = dc
	de = iw
	b6 = du
	goto cv
ar:
	m.StepsLeft = b - 1
	iy = Fn759(m, c, bQ, b7)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		B = b7
		t = bR
		u = df
		v = bQ
		C = dv
		D = dq
		E = k
		F = dr
		w = 7
		goto a
	}
	dg = iy
	goto as
at:
	m.StepsLeft = b
	return bS
}
func Fn1384(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, bw, bx, by, bz, bA, l, bB, bC, bD, bE, bF, bG, bH, bI, b int32
	var aL, aM, Q, R, S, aN, T, bJ, bK, bL, bM, bN, bO, bP, r, bQ int32
	var aO, aP, bR, v, ak, p, bS, bT, aQ, aR, bU, bV, al, bW, U, bX int32
	var bY, w, bZ, b0, b1, b2, b3, b4, b5, am, b6, b7, b8, V, an, ao int32
	var b9, ca, cb, cc, cd, ce, cf, cg, aS, aT, ch, ci, aU, cj, ck, cl int32
	var cm, cn, co, cp, ap, cq, cr, cs, aV, aW, ct, aq, cu, aX, cv, ar int32
	var aY, aZ, a0, h, s, i, f, e, j, cw, a1, cx, W, x, cy, cz int32
	var a2, a3, a4, as, at, cA, cB, cC, X, cD, cE, a5, a6, d, cF, g int32
	var au, cG, cH, a7, n, t, cI, cJ, y, a8, cK, a9, cL, Y, ba, bb int32
	var q, Z, cM, aa, bc, cN, bd, cO, ab, ac, z, cP, cQ, cR, cS, cT int32
	var cU, av, cV, cW, cX, ad, aw, ax, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var be, bf, c6, c7, bg, c8, c9, da, db, dc, dd, de, ay, df, dg, dh int32
	var bh, di, ae, dj, bi, bj, bk, dk, dl, bl, bm, bn, A, B, u, C int32
	var dm, bo, az, aA, dn, do, dp, aB, dq, bp, bq, dr, aC, ds, dt, du int32
	var dv, dw, D, dx, dy, dz, dA, dB, af, ag, E, br, aD, dC, dD, dE int32
	var dF, dG, dH, dI, ah, dJ, dK, aE, F, dL, bs, dM, dN, ai, dO, dP int32
	var dQ, G, aj, dR, bt, dS, dT, bu, dU, aF, dV, aG, dW, dX, bv, dY int32
	var dZ, d0, aH, aI, aJ, aK, d1, d2, d3, d4, d5, d6, H, d7, d8, d9 int32
	var ea, eb, I, J, K, L, N, O, P, ec, ed, ee, ef, eg, eh, o int32
	var ei, ej, ek int32
	_ = dY
	k = 0
	bw = m.G1
	if bw == 2 {
		goto k
	}
	b = l0
	aL = k
	aM = k
	Q = k
	R = k
	S = k
	aN = k
	T = k
l:
	bJ = m.G1
	if bJ == 2 {
		goto m
	}
	r = k
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	v = aL
	ak = aM
	p = aN
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
r:
	bT = m.G1
	aQ = 0
	if base.B2i32(bT == aQ)|base.B2i32(r == aQ) != 0 {
		goto s
	}
	al = v
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
v:
	U = al
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	w = ak
y:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(r == 1) != 0 {
		goto B
	}
	aq = w
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
E:
	aX = aq
F:
	cv = m.G1
	if cv == 0 {
		goto G
	}
	aY = aX
	aZ = S
	a0 = T
H:
	h = U
	s = aY
	i = Q
	f = R
	e = aZ
	j = a0
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cw = m.G1
	if cw == 0 {
		goto I
	}
	W = h
	x = i
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	at = W
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(r == 2) != 0 {
		goto M
	}
	X = at
N:
	cD = m.G1
	if cD == 0 {
		goto O
	}
	a5 = x
P:
	a6 = X
	d = a5
Q:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	ab = a6
	ac = d
	z = f
S:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(r == 3) != 0 {
		goto T
	}
	ae = ab
U:
	dj = m.G1
	if dj == 0 {
		goto V
	}
	bi = ae
	bj = ac
	bk = z
W:
	dk = m.G1
	if dk == 0 {
		goto X
	}
	bm = bi
	bn = bj
Y:
	A = bm
	B = s
	u = bn
	C = bk
c:
	dm = m.G1
	if dm == 0 {
		goto Z
	}
	az = A
	aA = B
aa:
	dn = m.G1
	if dn == 0 {
		goto ab
	}
	bq = az
ac:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(r == 4) != 0 {
		goto ad
	}
e:
	eb = m.G1
	if eb == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 32
	bA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = bB
	aL = bI
	aM = bC
	Q = bD
	R = bE
	S = bF
	aN = bG
	T = bH
	goto l
b:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = P
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = O
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 32
	m.StepsLeft = c
	return 0
m:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	r = bP
	goto n
o:
	aO = m.G0
	aP = aO - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	v = bR
	ak = aO
	p = aP
	goto p
q:
	if v != 0 {
		U = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 60
	goto r
s:
	aR = 1
	m.StepsLeft = c - 1
	bU = Fn5762(m, 60, aR)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == aR {
		I = v
		J = ak
		K = Q
		L = R
		N = S
		O = T
		P = 0
		goto b
	}
	al = bU
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	goto v
x:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = base.B2i32(bY < 4097)
	goto y
z:
	if w != 0 {
		aX = w
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 60
	goto A
B:
	b1 = m.G1
	if b1 == 2 {
		goto af
	}
	V = U
	an = 60
	ao = 1
ag:
	b9 = m.G1
	ca = m.G1
	if ca == 2 {
		goto ah
	}
	aS = 0
ai:
	if base.B2i32(b9 == 0)|base.B2i32(aS == 0) != 0 {
		goto aj
	}
	aU = V
ak:
	cj = m.G1
	if cj == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aW = 1
	ct = m.G1
	if ct == aW {
		I = U
		J = w
		K = Q
		L = R
		N = S
		O = T
		P = aW
		goto b
	}
	aq = aV
	goto C
af:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 12
	b5 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	b7 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	V = b6
	an = b7
	ao = b8
	goto ag
am:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aT
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = V
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	aV = 0
	goto f
ah:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aS = cg
	goto ai
aj:
	aT = 0
	m.StepsLeft = c - 1
	ch = Fn5861(m, V, an, ao, aT)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto am
	}
	aU = ch
	goto ak
al:
	aV = aU
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto E
G:
	ar = 0
	aY = ar
	aZ = ar
	a0 = ar
	goto H
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = base.B2i32(uint32(cx) <= uint32(a1))
	x = a1
	goto J
K:
	if W != 0 {
		as = W
		goto g
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	a2 = cz & 64
	if a2 != 0 {
		as = a2
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a4 = base.B2i32(uint32(a3) < 2)
	if uint32(a3) < 2 {
		a6 = a4
		d = x
		goto Q
	}
	as = a4
g:
	at = as
	goto L
M:
	m.StepsLeft = c - 1
	cB = Fn1369(m, b)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		I = at
		J = s
		K = x
		L = f
		N = e
		O = j
		P = 2
		goto b
	}
	X = cB
	goto N
O:
	if X != 0 {
		bi = X
		bj = x
		bk = f
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5 = cE
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g == 13 {
		goto an
	}
	if 4294967269 < uint32(g&223-91) {
		goto ao
	}
	n = d + 1
h:
	t = n - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	cJ = cI & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(cJ)
	if uint32(j) < 32 {
		goto ap
	}
	y = 0
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cK = base.B2i32(uint32(t) <= uint32(a8))
	if uint32(t) <= uint32(a8) {
		A = t
		B = cK
		u = y
		C = n
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cL = base.B2i32(a9 != 10)
	if a9 != 10 {
		A = t
		B = cL
		u = y
		C = n
		goto c
	}
	Y = n - 2
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bb = base.B2i32(ba != 13)
	if ba != 13 {
		A = Y
		B = bb
		u = y
		C = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	A = Y
	B = bb
	u = y
	C = n
	goto c
ao:
	q = g - 101
	switch q {
	case 0, 14, 16:
		goto ar
	default:
	case 4:
		goto as
	case 8:
		goto at
	case 9:
		goto au
	case 10:
		goto av
	case 19:
		goto aw
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z + 1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint8)(unsafe.Add(a, uint32(Z+cM))) = uint8(g)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cN = base.B2i32(bc < aa)
	if bc < aa {
		h = aa
		i = Z
		f = cN
		goto a
	}
	bd = aa << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ab = bd
	ac = Z
	z = cO
	goto S
an:
	au = d + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(cG) <= uint32(au) {
		n = au
		goto h
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cH == 10 {
		goto ax
	}
	a7 = au
ay:
	n = a7
	goto h
ax:
	a7 = d + 2
	goto ay
ap:
	y = s
	goto aq
aw:
	h = g
	i = d
	f = q
	e = e | 2
	goto a
as:
	h = g
	i = d
	f = q
	e = e | 1
	goto a
ar:
	h = g
	s = g
	i = d
	f = q
	j = 16
	goto a
at:
	h = g
	i = d
	f = q
	e = e | 4
	goto a
av:
	h = g
	i = d
	f = q
	e = e | 65536
	goto a
au:
	h = g
	i = d
	f = q
	j = 32
	goto a
T:
	cQ = m.G1
	if cQ == 2 {
		goto az
	}
	ad = z
	aw = ab
	ax = 1
aA:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto aB
	}
	be = 0
aC:
	if base.B2i32(cY == 0)|base.B2i32(be == 0) != 0 {
		goto aD
	}
	bg = ad
aE:
	c8 = m.G1
	if c8 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	di = m.G1
	if di == 1 {
		I = ab
		J = s
		K = ac
		L = z
		N = e
		O = j
		P = 3
		goto b
	}
	ae = bh
	goto U
az:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(av)))
	cW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ad = cV
	aw = cW
	ax = cX
	goto aA
aG:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bf
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ad
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	bh = 0
	goto i
aB:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	be = c5
	goto aC
aD:
	bf = 0
	m.StepsLeft = c - 1
	c6 = Fn5861(m, ad, aw, ax, bf)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aG
	}
	bg = c6
	goto aE
aF:
	bh = bg
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	h = ae
	i = ac
	f = z
	goto a
X:
	dl = base.B2i32(uint32(j) < 32)
	if uint32(j) < 32 {
		goto aH
	}
	bl = 0
aI:
	bm = dl
	bn = bl
	goto Y
aH:
	bl = s
	goto aI
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	az = bo
	aA = base.B2i32(bo == 0)
	goto aa
ab:
	if aA != 0 {
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(do+az))) = uint8(dp)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aB
	if 1 < aB {
		goto aJ
	}
	bp = 25404899
aK:
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	bq = aB
	goto ac
aJ:
	bp = 25209643
	goto aK
ad:
	aC = 0
	ds = m.G1
	if ds == 2 {
		goto aL
	}
	af = b
	ag = 25200931
	E = p
	br = aC
	aD = aC
aM:
	dC = m.G1
	if dC == 2 {
		goto aN
	}
	ah = aC
aO:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
	F = br
aQ:
	dL = m.G1
	bs = 0
	if base.B2i32(dL == bs)|base.B2i32(ah == bs) != 0 {
		goto aR
	}
	ai = ag
aS:
	dO = m.G1
	if dO == 0 {
		goto aT
	}
	G = E
	aj = aD
aU:
	dR = m.G1
	if G != 0 {
		goto aV
	}
	bt = 1
aW:
	if bt != 0 {
		goto aX
	}
	aG = G
aY:
	dW = m.G1
	if dW == 0 {
		goto aZ
	}
a0:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ah == 2) != 0 {
		goto a1
	}
a2:
	d0 = m.G1
	if d0 == 0 {
		goto a3
	}
j:
	ea = m.G1
	if ea == 1 {
		I = bq
		J = aA
		K = u
		L = C
		N = e
		O = j
		P = 4
		goto b
	}
	goto e
aL:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 20
	dw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	af = dx
	ag = dB
	E = dy
	br = dz
	aD = dA
	goto aM
d:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aK
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aJ
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	goto j
aN:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	ah = dI
	goto aO
aP:
	dK = m.G0
	aE = dK - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = E
	F = aE
	goto aQ
aR:
	m.StepsLeft = c - 1
	dM = Fn9446(m, ag, E)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aH = ag
		aI = E
		aJ = aD
		aK = 0
		goto d
	}
	ai = dM
	goto aS
aT:
	m.StepsLeft = c - 1
	dP = Fn1378(m, af)
	a = m.M
	c = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, _consts[8]))
	G = dQ
	aj = dP
	goto aU
aV:
	bt = dR
	goto aW
aX:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(ah == 1) != 0 {
		goto a4
	}
	aF = G
a5:
	dV = m.G1
	if dV == 0 {
		goto a6
	}
a7:
	aG = aF
	goto aY
a4:
	m.StepsLeft = c - 1
	dT = Fn10027(m, 25213448, 13)
	a = m.M
	c = m.StepsLeft
	bu = 1
	dU = m.G1
	if dU == bu {
		aH = ai
		aI = G
		aJ = aj
		aK = bu
		goto d
	}
	aF = dT
	goto a5
a6:
	*(*int32)(unsafe.Add(a, _consts[8])) = aF
	goto a7
aZ:
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	goto a0
a1:
	bv = 1
	m.StepsLeft = c - 1
	dY = Fn10915(m, aj, aG, bv, F)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == bv {
		aH = ai
		aI = aG
		aJ = aj
		aK = 2
		goto d
	}
	goto a2
a3:
	m.StepsLeft = c - 1
	Fn1329(m, af)
	a = m.M
	c = m.StepsLeft
	m.G0 = F + 16
	goto j
ae:
	m.G0 = p + 16
	m.StepsLeft = c
	return e | (j | u<<8&65280)
}
func Fn1494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, X, Y, Z, aa, ab, ac, ad, ae, k, af, ba, bb, bc, bd, be int64
	var bf, bg, bh, ag, as, bi, at, I, au, bj, av, x, aw, J, ax, K int64
	var ay, y, az, l, bk, bl, bm, bn, bo, bp, bq, br, cb, bs, bt, bu int64
	var ah, aA, L, aB, bv, aC, z, aD, N, aE, A, aF, O, aG, bw, aH int64
	var cc, cd, aI, aJ, bx, ce, by, bz, bA, cf, cg, ai, aj, bB, bC, bD int64
	var bE, bF, bG, bH, bI, ak, aK, bJ, aL, P, aM, bK, aN, B, aO, Q int64
	var aP, R, aQ, C, aR, n, bL, bM, bN, bO, bP, bQ, bR, bS, ch, bT int64
	var bU, bV, al, aS, S, aT, bW, aU, D, aV, T, aW, E, aX, U, aY int64
	var bX, aZ, ci, cj, a0, a1, bY, ck, bZ, b0, b1, o, c, d, e, f int64
	var g, h, i, p, q, r, s, t, u, v int64
	var w, F, cl, b2, b3, b4, am, V, a2, b5, a3, a4, G, a5, an, ao int32
	var b6, b7, cm, ap, W, a6, b8, a7, a8, H, a9, aq, ar, b9, ca int32
	if l1 != 0 {
		j = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		X = 56
		Y = 65280
		Z = 40
		aa = 16711680
		ab = 24
		ac = 4278190080
		ad = 8
		ae = j<<(uint(X)%64) | j&Y<<(uint(Z)%64) | (j&aa<<(uint(ab)%64) | j&ac<<(uint(ad)%64)) | (int64(uint64(j)>>(uint(ad)%64))&ac | int64(uint64(j)>>(uint(ab)%64))&aa | (int64(uint64(j)>>(uint(Z)%64))&Y | int64(uint64(j)>>(uint(X)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ae
		k = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		af = k<<(uint(X)%64) | k&Y<<(uint(Z)%64) | (k&aa<<(uint(ab)%64) | k&ac<<(uint(ad)%64)) | (int64(uint64(k)>>(uint(ad)%64))&ac | int64(uint64(k)>>(uint(ab)%64))&aa | (int64(uint64(k)>>(uint(Z)%64))&Y | int64(uint64(k)>>(uint(X)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = af
		w = l0 + 80
		F = int32(uint32(base.I32_wrap_i64(j))>>3) & 127
		if F != 0 {
			cl = 128
			*(*uint8)(unsafe.Add(a, uint32(F+w))) = uint8(cl)
			b2 = F + 1
			if uint32(F) <= 111 {
				b3 = 111 - F
				if b3 == 0 {
					ai = af
					aj = ae
				} else {
					base.MemoryFill(m, w+b2, int32(0), b3)
					ai = af
					aj = ae
				}
			} else {
				if F == 127 {
				} else {
					b4 = F ^ 127
					if b4 == 0 {
					} else {
						base.MemoryFill(m, w+b2, int32(0), b4)
					}
				}
				am = l0 + 80
				ba = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				bb = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				bc = *(*int64)(unsafe.Add(a, uint32(l0)+40))
				bd = *(*int64)(unsafe.Add(a, uint32(l0)+48))
				be = *(*int64)(unsafe.Add(a, uint32(l0)+56))
				bf = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				bh = *(*int64)(unsafe.Add(a, uint32(l0)))
				as = bc
				a2 = 0
				at = be
				au = bg
				av = ba
				aw = bb
				ax = bd
				ay = bf
				az = bh
				ag = as
				V = a2
				bi = at
				I = au
				bj = av
				x = aw
				J = ax
				K = ay
				y = az
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					l = *(*int64)(unsafe.Add(a, uint32(w+V)))
					bk = 56
					bl = 65280
					bm = 40
					bn = 16711680
					bo = 24
					bp = 4278190080
					bq = 8
					br = l<<(uint(bk)%64) | l&bl<<(uint(bm)%64) | (l&bn<<(uint(bo)%64) | l&bp<<(uint(bq)%64)) | (int64(uint64(l)>>(uint(bq)%64))&bp | int64(uint64(l)>>(uint(bo)%64))&bn | (int64(uint64(l)>>(uint(bm)%64))&bl | int64(uint64(l)>>(uint(bk)%64))))
					*(*int64)(unsafe.Add(a, uint32(l0+V+80))) = br
					cb = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
					bs = cb + (bi + (base.I64_rotl(x, int64(50)) ^ base.I64_rotl(x, int64(46)) ^ base.I64_rotl(x, int64(23))) + (J ^ (J^ag)&x) + br)
					bt = bs + (base.I64_rotl(y, int64(36)) ^ base.I64_rotl(y, int64(30)) ^ base.I64_rotl(y, int64(25)) + (y&(I^K) ^ I&K))
					bu = bj + bs
					b5 = V + 8
					if b5 != 128 {
						as = x
						a2 = b5
						at = J
						au = y
						av = K
						aw = bu
						ax = ag
						ay = I
						az = bt
						ag = as
						V = a2
						bi = at
						I = au
						bj = av
						x = aw
						J = ax
						K = ay
						y = az
						continue
					}
					break
					break
				}
				a4 = 25742832
				aA = x
				a5 = 30
				aB = y
				aC = J
				aD = bu
				aE = ag
				aF = bt
				aG = I
				aH = K
				a3 = a4
				ah = aA
				G = a5
				L = aB
				bv = aC
				z = aD
				N = aE
				A = aF
				O = aG
				bw = aH
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					an = 15
					ao = 3
					b6 = am + (G-14)&an<<(uint(ao)%32)
					cc = *(*int64)(unsafe.Add(a, uint32(b6)))
					cd = *(*int64)(unsafe.Add(a, uint32(am+(G-5)&an<<(uint(ao)%32))))
					aI = *(*int64)(unsafe.Add(a, uint32(am+(G-13)&an<<(uint(ao)%32))))
					aJ = *(*int64)(unsafe.Add(a, uint32(am+G&an<<(uint(ao)%32))))
					bx = cc + (cd + (base.I64_rotl(aI, int64(63)) ^ base.I64_rotl(aI, int64(56)) ^ int64(uint64(aI)>>7)) + (base.I64_rotl(aJ, int64(45)) ^ base.I64_rotl(aJ, int64(3)) ^ int64(uint64(aJ)>>6)))
					*(*int64)(unsafe.Add(a, uint32(b6))) = bx
					ce = *(*int64)(unsafe.Add(a, uint32(a3)))
					by = ce + (bv + (base.I64_rotl(z, int64(50)) ^ base.I64_rotl(z, int64(46)) ^ base.I64_rotl(z, int64(23))) + (N ^ (N^ah)&z)) + bx
					bz = base.I64_rotl(A, int64(36)) ^ base.I64_rotl(A, int64(30)) ^ base.I64_rotl(A, int64(25)) + (A&(L^O) ^ L&O) + by
					bA = by + bw
					b7 = G + 1
					if b7 != 94 {
						a4 = a3 + 8
						aA = z
						a5 = b7
						aB = A
						aC = N
						aD = bA
						aE = ah
						aF = bz
						aG = L
						aH = O
						a3 = a4
						ah = aA
						G = a5
						L = aB
						bv = aC
						z = aD
						N = aE
						A = aF
						O = aG
						bw = aH
						continue
					}
					break
					break
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+56)) = N + be
				*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ah + bd
				*(*int64)(unsafe.Add(a, uint32(l0)+40)) = z + bc
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bA + bb
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O + ba
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L + bf
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A + bg
				*(*int64)(unsafe.Add(a, uint32(l0))) = bz + bh
				base.MemoryFill(m, w, int32(0), int32(112))
				cf = *(*int64)(unsafe.Add(a, uint32(l0)+64))
				cg = *(*int64)(unsafe.Add(a, uint32(l0)+72))
				ai = cg
				aj = cf
			}
		} else {
			base.MemoryFill(m, w, int32(0), int32(112))
			cm = 128
			*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cm)
			ai = af
			aj = ae
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+200)) = aj
		*(*int64)(unsafe.Add(a, uint32(l0)+192)) = ai
		ap = l0 + 80
		bB = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		bC = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		bD = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		bE = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		bF = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		bG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		bH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		bI = *(*int64)(unsafe.Add(a, uint32(l0)))
		aK = bD
		a6 = 0
		aL = bF
		aM = bH
		aN = bB
		aO = bC
		aP = bE
		aQ = bG
		aR = bI
		ak = aK
		W = a6
		bJ = aL
		P = aM
		bK = aN
		B = aO
		Q = aP
		R = aQ
		C = aR
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			n = *(*int64)(unsafe.Add(a, uint32(w+W)))
			bL = 56
			bM = 65280
			bN = 40
			bO = 16711680
			bP = 24
			bQ = 4278190080
			bR = 8
			bS = n<<(uint(bL)%64) | n&bM<<(uint(bN)%64) | (n&bO<<(uint(bP)%64) | n&bQ<<(uint(bR)%64)) | (int64(uint64(n)>>(uint(bR)%64))&bQ | int64(uint64(n)>>(uint(bP)%64))&bO | (int64(uint64(n)>>(uint(bN)%64))&bM | int64(uint64(n)>>(uint(bL)%64))))
			*(*int64)(unsafe.Add(a, uint32(l0+W+80))) = bS
			ch = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[9])))
			bT = ch + (bJ + (base.I64_rotl(B, int64(50)) ^ base.I64_rotl(B, int64(46)) ^ base.I64_rotl(B, int64(23))) + (Q ^ (Q^ak)&B) + bS)
			bU = bT + (base.I64_rotl(C, int64(36)) ^ base.I64_rotl(C, int64(30)) ^ base.I64_rotl(C, int64(25)) + (C&(P^R) ^ P&R))
			bV = bK + bT
			b8 = W + 8
			if b8 != 128 {
				aK = B
				a6 = b8
				aL = Q
				aM = C
				aN = R
				aO = bV
				aP = ak
				aQ = P
				aR = bU
				ak = aK
				W = a6
				bJ = aL
				P = aM
				bK = aN
				B = aO
				Q = aP
				R = aQ
				C = aR
				continue
			}
			break
			break
		}
		a8 = 25742832
		aS = B
		a9 = 30
		aT = C
		aU = Q
		aV = bV
		aW = ak
		aX = bU
		aY = P
		aZ = R
		a7 = a8
		al = aS
		H = a9
		S = aT
		bW = aU
		D = aV
		T = aW
		E = aX
		U = aY
		bX = aZ
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			aq = 15
			ar = 3
			b9 = ap + (H-14)&aq<<(uint(ar)%32)
			ci = *(*int64)(unsafe.Add(a, uint32(b9)))
			cj = *(*int64)(unsafe.Add(a, uint32(ap+(H-5)&aq<<(uint(ar)%32))))
			a0 = *(*int64)(unsafe.Add(a, uint32(ap+(H-13)&aq<<(uint(ar)%32))))
			a1 = *(*int64)(unsafe.Add(a, uint32(ap+H&aq<<(uint(ar)%32))))
			bY = ci + (cj + (base.I64_rotl(a0, int64(63)) ^ base.I64_rotl(a0, int64(56)) ^ int64(uint64(a0)>>7)) + (base.I64_rotl(a1, int64(45)) ^ base.I64_rotl(a1, int64(3)) ^ int64(uint64(a1)>>6)))
			*(*int64)(unsafe.Add(a, uint32(b9))) = bY
			ck = *(*int64)(unsafe.Add(a, uint32(a7)))
			bZ = ck + (bW + (base.I64_rotl(D, int64(50)) ^ base.I64_rotl(D, int64(46)) ^ base.I64_rotl(D, int64(23))) + (T ^ (T^al)&D)) + bY
			b0 = base.I64_rotl(E, int64(36)) ^ base.I64_rotl(E, int64(30)) ^ base.I64_rotl(E, int64(25)) + (E&(S^U) ^ S&U) + bZ
			b1 = bZ + bX
			ca = H + 1
			if ca != 94 {
				a8 = a7 + 8
				aS = D
				a9 = ca
				aT = E
				aU = T
				aV = b1
				aW = al
				aX = b0
				aY = S
				aZ = U
				a7 = a8
				al = aS
				H = a9
				S = aT
				bW = aU
				D = aV
				T = aW
				E = aX
				U = aY
				bX = aZ
				continue
			}
			break
			break
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = T + bF
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = al + bE
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = D + bD
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b1 + bC
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U + bB
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S + bG
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E + bH
		*(*int64)(unsafe.Add(a, uint32(l0))) = b0 + bI
		o = *(*int64)(unsafe.Add(a, uint32(l0)))
		c = 56
		d = 65280
		e = 40
		f = 16711680
		g = 24
		h = 4278190080
		i = 8
		*(*int64)(unsafe.Add(a, uint32(l1))) = o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))
		q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))
		r = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))
		s = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = s<<(uint(c)%64) | s&d<<(uint(e)%64) | (s&f<<(uint(g)%64) | s&h<<(uint(i)%64)) | (int64(uint64(s)>>(uint(i)%64))&h | int64(uint64(s)>>(uint(g)%64))&f | (int64(uint64(s)>>(uint(e)%64))&d | int64(uint64(s)>>(uint(c)%64))))
		t = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = t<<(uint(c)%64) | t&d<<(uint(e)%64) | (t&f<<(uint(g)%64) | t&h<<(uint(i)%64)) | (int64(uint64(t)>>(uint(i)%64))&h | int64(uint64(t)>>(uint(g)%64))&f | (int64(uint64(t)>>(uint(e)%64))&d | int64(uint64(t)>>(uint(c)%64))))
		u = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		*(*int64)(unsafe.Add(a, uint32(l1)+48)) = u<<(uint(c)%64) | u&d<<(uint(e)%64) | (u&f<<(uint(g)%64) | u&h<<(uint(i)%64)) | (int64(uint64(u)>>(uint(i)%64))&h | int64(uint64(u)>>(uint(g)%64))&f | (int64(uint64(u)>>(uint(e)%64))&d | int64(uint64(u)>>(uint(c)%64))))
		v = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		*(*int64)(unsafe.Add(a, uint32(l1)+56)) = v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))
	} else {
	}
	base.MemoryFill(m, l0, int32(0), int32(208))
	m.StepsLeft = b
	return 1
}
func Fn1833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var C, aG, aH, j, aI, D, k, f, E, l, aJ, F, n, G, H, I int32
	var aK, J, aL, aM, K, L, aN, N, o, O, p, aO, P, q, r, Q int32
	var R, aP, S, aQ, aR, T, U, V, g, b, aS, s, t, W, X, Y int32
	var aT, Z, aU, aV, aa, ab, ac, ad, ae, u, h, af, ag, ah, ai, v int32
	var aj, w, ak, x, al, am, aW, an, aX, aY, ao, ap, aq, y, c, aZ int32
	var z, A, ar, as, at, a0, au, a1, a2, av, aw, a3, a4, e, ax, ay int32
	var a5, i, B, a6, az, aA, aB, aC, a7, aD, a8, a9, aE, aF, ba int32
	C = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if aG == C {
		goto b
	}
	j = C
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	D = aI + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if f == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))))
	o = N << 2
	O = l1 + o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1030)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1028)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	r = int32(int64(aO) | int64(P<<(uint(q)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(r)
	if 16-p < q {
		goto e
	}
	g = r
	b = p + q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = b
	if 236 <= uint32((N-28)&255) {
		goto g
	}
	h = b
	af = g
h:
	ag = f - 1
	if uint32(f) < 257 {
		goto i
	}
	ah = int32(uint32(ag)>>7) + 27715024
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	v = ai << 2
	aj = l2 + v
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	x = int32(int64(af) | int64(ak<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(x)
	if 16-w < h {
		goto k
	}
	y = x
	c = h + w
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = c
	if uint32(ai) < 4 {
		ax = c
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	z = ag - aZ
	A = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	if 16-A < c {
		goto n
	}
	a4 = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(a4)
	e = c + A
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = e
	ax = e
m:
	ay = j + 3
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if uint32(ay) < uint32(a5) {
		j = ay
		goto c
	}
	i = ax
o:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	aA = int32(int64(a6) | int64(az<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(aA)
	if 16-B < i {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = i + B
	m.StepsLeft = d
	return
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	i = aH
	goto o
d:
	E = l1 + k<<2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	G = int32(int64(aJ) | int64(F<<(uint(n)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(G)
	if !(16-l < n) {
		e = l + n
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + I
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(H+aK))) = uint8(G)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J + I
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(J+aL))) = uint8(aM)
	K = 16
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	aN = int32(uint32(F) >> (uint(K-L) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(aN)
	e = l + L - K
	goto a
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q + R
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(Q+aP))) = uint8(r)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + R
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(S+aQ))) = uint8(aR)
	T = 16
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	V = int32(uint32(P) >> (uint(T-U) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(V)
	g = V
	b = p + U - T
	goto f
g:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	s = k - aS
	t = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	if 16-t < b {
		goto q
	}
	ad = int32(int64(g) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(ad)
	ae = ad
	u = b + t
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = u
	h = u
	af = ae
	goto h
q:
	W = int32(int64(g) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + Y
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(X+aT))) = uint8(W)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z + Y
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+aU))) = uint8(aV)
	aa = 16
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	ac = int32(uint32(s&65535) >> (uint(aa-ab) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(ac)
	ae = ac
	u = ab + t - aa
	goto r
i:
	ah = f + 27714767
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al + am
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(al+aW))) = uint8(x)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an + am
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(an+aX))) = uint8(aY)
	ao = 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	aq = int32(uint32(ak) >> (uint(ao-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(aq)
	y = aq
	c = ap + w - ao
	goto l
n:
	ar = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + at
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(as+a0))) = uint8(ar)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + at
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(au+a1))) = uint8(a2)
	av = 16
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	a3 = int32(uint32(z&65535) >> (uint(av-aw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(a3)
	e = aw + A - av
	goto a
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB + aC
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aB+a7))) = uint8(aA)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + aC
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(aD+a8))) = uint8(a9)
	aE = 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	ba = int32(uint32(az) >> (uint(aE-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = aF + B - aE
	m.StepsLeft = d
	return
}
func Fn1913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, dO, dP, dQ, dR, dS, K, dT, dU, dV, dW, dX, dY, z, F, as int32
	var bN, bO, bP, dZ, d0, d1, d2, d3, d4, d5, j, d6, bQ, bR, aW, U int32
	var V, d7, bS, at, d8, d9, ea, eb, ec, aX, ed, ee, ef, u, W, bT int32
	var eg, eh, ei, ej, ek, el, em, X, en, L, eo, ep, bU, bV, bW, N int32
	var O, eq, aY, bX, er, bY, es, et, eu, bZ, ev, Y, b0, Z, aa, ew int32
	var b1, ex, ey, b2, aZ, a0, ez, eA, au, eB, eC, eD, b3, b4, b5, eE int32
	var eF, a1, eG, eH, eI, av, aw, ax, ay, eJ, eK, eL, eM, eN, eO, a2 int32
	var eP, eQ, eR, b6, eS, c, eT, az, eU, eV, a3, a4, b7, b8, ab, l int32
	var g, a5, eW, eX, eY, b9, eZ, ca, h, e0, e1, ac, e2, e3, cb, cc int32
	var e4, cd, e5, aA, e6, e7, e8, e9, fa, a6, fb, fc, fd, aB, a7, ce int32
	var fe, ff, fg, fh, fi, fj, fk, cf, fl, fm, a8, fn, cg, ch, fo, fp int32
	var ci, fq, fr, fs, ft, fu, fv, fw, a9, fx, fy, fz, cj, fA, ba, fB int32
	var bb, ad, fC, fD, fE, ck, fF, ae, aC, aD, aE, fG, cl, fH, fI, fJ int32
	var fK, fL, bc, fM, fN, fO, aF, bd, be, fP, fQ, fR, fS, fT, fU, fV int32
	var bf, fW, cm, fX, fY, bg, fZ, cn, f0, f1, co, cp, f2, f3, f4, f5 int32
	var f6, f7, bh, f8, f9, ga, gb, gc, cq, bi, bj, aG, gd, ge, aH, gf int32
	var gg, gh, af, ag, P, ah, gi, cr, gj, gk, gl, gm, gn, bk, gp, gq int32
	var gr, ai, bl, cs, gs, gt, gu, gv, gw, gx, gy, bm, gz, gA, aI, ct int32
	var gB, cu, cv, gC, gD, gE, gF, bn, gG, cw, gH, gI, cx, cy, gJ, gK int32
	var gL, gM, gN, gO, bo, gP, gQ, gR, gS, gT, bp, Q, k, A, gU, gV int32
	var cz, bq, cA, cB, cC, gW, br, cD, cE, cF, cG, bs, gX, gY, gZ, bt int32
	var cH, aJ, g0, aK, g1, g2, aL, aj, g3, cI, g4, g5, g6, g7, ak, cJ int32
	var g8, g9, ha, cK, cL, hb, hc, aM, hd, he, hf, bu, bv, hg, hh, hi int32
	var al, hj, aN, bw, cM, hk, hl, hm, cN, n, G, x, aO, hn, ho, bx int32
	var cO, cP, cQ, hp, by, hq, bz, cR, cS, hr, hs, bA, cT, cU, cV, ht int32
	var hu, cW, R, H, S, bB, cX, cY, I, cZ, c0, c1, c2, c3, hv, aP int32
	var am, i, hw, an, hx, ao, hy, ap, aq, hz, c4, hA, aQ, hB, hC, hD int32
	var hE, c5, hF, aR, hG, hH, hI, hJ, c6, hK, aS, hL, hM, hN, hO, c7 int32
	var hP, aT, hQ, hR, hS, hT, c8, c9, da, db, J, dc, dd, de, df, hU int32
	var hV, hW, hX, hY, dg, d, e, f, hZ, dh, h0, di, h1, dj, h2, dk int32
	var h3, dl, h4, dm, h5, dn, h6, do, h7, dp, h8, dq, h9, dr, ia, ds int32
	var ib, dt, ic, du, id, dv, ie, dw, ig, dx, ih, dy, ii, dz, ij, bC int32
	var bD, aU, bE, v, dA, ik, B, y, il, w, dB, im, in, dC, io, ip int32
	var dD, iq, ir, dE, is, it, dF, iu, iv, dG, iw, ix, dH, dI, iy, iz int32
	var dJ, dK, bF, aV, C, D, iA, iB, bG, iC, dL, iD, bH, iE, iF, bI int32
	var iG, iH, bJ, iI, iJ, bK, iK, iL, bL, iM, iN, E, dM, dN, bM, iO int32
	var o, p, q, r, s, t, iP, iQ, iR, iS, iT, iU, T, iV, iW, iX int32
	ar = 0
	dO = m.G1
	if dO == 2 {
		goto r
	}
	z = l0
	F = l1
	as = l2
	bN = ar
	bO = ar
	bP = ar
s:
	dZ = m.G1
	if dZ == 2 {
		goto t
	}
	j = ar
u:
	d6 = m.G1
	if d6 == 0 {
		goto v
	}
	aW = bN
	U = bO
	V = bP
w:
	d7 = m.G1
	bS = 0
	if base.B2i32(d7 == bS)|base.B2i32(j == bS) != 0 {
		goto x
	}
	c = as
y:
	eT = m.G1
	if eT != 0 {
		goto z
	}
	az = base.B2i32(z <= 0)
A:
	eU = m.G1
	if eU == 0 {
		goto B
	}
	ab = z
	l = F
	g = az
	a5 = U
C:
	eW = m.G1
	if eW|l == 0 {
		h = ab >> 1
		goto D
	}
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	ca = a5
F:
	h = ca
D:
	e0 = m.G1
	if e0 == 0 {
		goto G
	}
	ac = ab
H:
	e2 = m.G1
	if e2 == 0 {
		goto I
	}
J:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(j == 2) != 0 {
		goto K
	}
	ba = g
L:
	fB = m.G1
	if fB == 0 {
		bM = ba
		goto g
	}
	bb = ac
	ad = ba
M:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
	ck = bb
O:
	fF = m.G1
	if fF == 0 {
		bM = ad
		goto g
	}
	ae = ck
	aC = l
	aD = ad
	aE = h
h:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
Q:
	gc = m.G1
	if gc == 0 {
		goto R
	}
	cq = ae
	bi = aC
	bj = aD
	aG = aE
S:
	gd = m.G1
	if gd == 0 {
		goto T
	}
	aH = cq
U:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
W:
	gh = m.G1
	if gh == 0 {
		goto X
	}
	af = aH
	ag = bi
	P = bj
	ah = aG
e:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
Z:
	gT = m.G1
	if gT == 0 {
		goto aa
	}
	bp = af
	Q = ag
	k = P
	A = ah
i:
	gU = m.G1
	gV = m.G1
	if gV != 0 {
		goto ab
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = cz
	cA = cz & 4
ac:
	if cA != 0 {
		goto ad
	}
	cB = 1
ae:
	if cB != 0 {
		goto af
	}
	aJ = bq
ag:
	g0 = m.G1
	if g0 == 0 {
		goto ah
	}
	aL = aJ
	aj = Q
ai:
	g3 = m.G1
	if aL != 0 {
		goto aj
	}
	cI = 1
ak:
	if cI != 0 {
		goto al
	}
am:
	g6 = m.G1
	g7 = m.G1
	if g7 != 0 {
		goto an
	}
	ak = base.B2i32(k == 2)
ao:
	if ak != 0 {
		goto ap
	}
	cJ = 1
aq:
	if cJ != 0 {
		goto ar
	}
	cL = ak
as:
	hb = m.G1
	if hb == 0 {
		goto at
	}
	aM = cL
au:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(j == 10) != 0 {
		goto av
	}
aw:
	hf = m.G1
	if hf == 0 {
		goto ax
	}
	bu = aM
	bv = aj
j:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(j == 11) != 0 {
		goto ay
	}
	al = k
az:
	hj = m.G1
	if hj == 0 {
		goto aA
	}
aB:
	bM = al
g:
	iO = m.G1
	if iO == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 24
	dS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	dU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	z = dT
	F = dY
	as = dU
	bN = dV
	bO = dW
	bP = dX
	goto s
a:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = t
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(T))) = o
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = V
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 24
	m.StepsLeft = b
	return 0
t:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	j = d5
	goto u
v:
	bQ = m.G0
	bR = bQ - 16
	m.G0 = bR
	aW = bQ
	U = 1
	V = bR
	goto w
x:
	at = 0
	d8 = m.G1
	if d8 == 2 {
		goto aD
	}
	u = as
	W = at
	bT = at
aE:
	eg = m.G1
	if eg == 2 {
		goto aF
	}
	X = at
aG:
	en = m.G1
	if en != 0 {
		goto aH
	}
	L = base.B2i32(u == 0)
aI:
	eo = m.G1
	if eo == 0 {
		goto aJ
	}
	bW = at
	N = W
	O = L
aK:
	eq = m.G1
	if eq == 0 {
		goto aL
	}
aM:
	er = m.G1
	bY = 0
	if base.B2i32(er == bY)|base.B2i32(X == bY) != 0 {
		goto aN
	}
aO:
	et = m.G1
	if et == 0 {
		goto aP
	}
aQ:
	eu = m.G1
	if eu == 0 {
		goto aR
	}
	Z = N
	aa = O
f:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(X == 1) != 0 {
		goto aS
	}
aT:
	ey = m.G1
	if ey == 0 {
		goto aU
	}
	b2 = u
	aZ = Z
	a0 = aa
aV:
	ez = m.G1
	if ez == 0 {
		goto aW
	}
	au = b2
aX:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(X == 2) != 0 {
		goto aY
	}
aZ:
	eD = m.G1
	if eD == 0 {
		goto a0
	}
	b3 = au
	b4 = aZ
	b5 = a0
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	a1 = b3
a3:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(X == 3) != 0 {
		goto a4
	}
a5:
	eI = m.G1
	if eI == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eS = m.G1
	if eS == 1 {
		o = z
		p = F
		q = as
		r = aW
		s = U
		t = 0
		goto a
	}
	c = b6
	goto y
aD:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aX)))
	ee = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	u = ed
	W = ef
	bT = ee
	goto aE
c:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = ay
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = av
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aw
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	b6 = 0
	goto k
aF:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	X = em
	goto aG
aH:
	L = bT
	goto aI
aJ:
	if L != 0 {
		Z = W
		aa = L
		goto f
	}
	if u&3 != 0 {
		Z = W
		aa = L
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if ep&31 != 12 {
		Z = W
		aa = L
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bV = bU & -2
	bW = bV
	N = bU
	O = bV
	goto aK
aL:
	aY = bW
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 27717632 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aY)+52))
	if bX != 0 {
		aY = bX
		goto a7
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5139(m, O, 27717632)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		av = u
		aw = N
		ax = O
		ay = 0
		goto c
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bZ = u + 20
	if N&1 == 0 {
		goto a8
	}
	Y = bZ
a9:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b0&1 == 0 {
		b2 = Y
		aZ = N
		a0 = O
		goto aV
	}
	if b0&64 != 0 {
		b3 = Y
		b4 = N
		b5 = O
		goto a1
	}
	b6 = Y
	goto k
a8:
	ev = *(*int32)(unsafe.Add(a, uint32(bZ)))
	Y = ev
	goto a9
aS:
	m.StepsLeft = b - 1
	Fn5140(m, u, 25269691)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	ex = m.G1
	if ex == b1 {
		av = u
		aw = Z
		ax = aa
		ay = b1
		goto c
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	eA = *(*int32)(unsafe.Add(a, _consts[20]))
	au = eA
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5099(m, au, 25238637, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		av = au
		aw = aZ
		ax = a0
		ay = 2
		goto c
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	eF = *(*int32)(unsafe.Add(a, _consts[21]))
	a1 = eF
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5099(m, a1, 25191881, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		av = a1
		aw = b4
		ax = b5
		ay = 3
		goto c
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	az = aW
	goto A
B:
	if az != 0 {
		ae = z
		aC = F
		aD = az
		aE = U
		goto h
	}
	if z != 1 {
		goto ba
	}
	a3 = 2
	a4 = U
bb:
	b7 = base.B2i32(a4 == 0)
	if a4 == 0 {
		ae = z
		aC = F
		aD = a3
		aE = b7
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = b8
	l = base.B2i32(b8&1 == 0)
	g = a3
	a5 = b7
	goto C
ba:
	eV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a3 = eV
	a4 = base.B2i32(z == 2)
	goto bb
E:
	m.StepsLeft = b - 1
	eY = Fn7484(m, ab)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eZ = m.G1
	if eZ == b9 {
		o = ab
		p = l
		q = c
		r = g
		s = a5
		t = b9
		goto a
	}
	ca = eY
	goto F
G:
	e1 = base.B2i32(h < 0)
	if h < 0 {
		cq = e1
		bi = l
		bj = g
		aG = h
		goto S
	}
	ac = base.B2i32(g == 2)
	goto H
I:
	if ac == 0 {
		goto bc
	}
	if h != 0 {
		bp = ac
		Q = l
		k = g
		A = h
		goto i
	}
	goto J
bc:
	e3 = base.B2i32(g == 0)
	if g == 0 {
		af = e3
		ag = l
		P = g
		ah = h
		goto e
	}
	cb = g & 3
	if cb != 0 {
		af = cb
		ag = l
		P = g
		ah = h
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	e4 = base.B2i32(cc&31 != 5)
	if cc&31 != 5 {
		af = e4
		ag = l
		P = g
		ah = h
		goto e
	}
	cd = base.B2i32(h == 0)
	if h == 0 {
		bb = cd
		ad = g
		goto M
	}
	bp = cd
	Q = l
	k = g
	A = h
	goto i
K:
	aA = 0
	e6 = m.G1
	if e6 == 2 {
		goto bd
	}
	aB = aA
	a7 = aA
	ce = aA
be:
	fe = m.G1
	if fe == 2 {
		goto bf
	}
	cf = aA
bg:
	fl = m.G1
	if fl == 0 {
		goto bh
	}
	a8 = ce
bi:
	fn = m.G1
	cg = 0
	if base.B2i32(fn == cg)|base.B2i32(cf == cg) != 0 {
		goto bj
	}
	ci = aB
bk:
	fq = m.G1
	if fq == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fA = m.G1
	if fA == 1 {
		o = ac
		p = l
		q = c
		r = g
		s = h
		t = 2
		goto a
	}
	ba = cj
	goto L
bd:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 12
	fa = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(a6)))
	fc = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	aB = fb
	a7 = fc
	ce = fd
	goto be
bm:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = ch
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aB
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	cj = 0
	goto l
bf:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	cf = fk
	goto bg
bh:
	fm = *(*int32)(unsafe.Add(a, _consts[22]))
	a8 = fm
	goto bi
bj:
	ch = 0
	m.StepsLeft = b - 1
	fo = Fn9585(m, a8, aB, a7, ch)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bm
	}
	ci = fo
	goto bk
bl:
	cj = ci
	goto l
N:
	m.StepsLeft = b - 1
	fD = Fn9557(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		o = bb
		p = l
		q = c
		r = ad
		s = h
		t = 3
		goto a
	}
	ck = fD
	goto O
P:
	cl = 2
	fH = m.G1
	if fH == cl {
		goto bn
	}
	aF = ae
	bd = 1
	be = cl
bo:
	fP = m.G1
	if fP == 2 {
		goto bp
	}
	bf = 0
bq:
	fW = m.G1
	cm = 0
	if base.B2i32(fW == cm)|base.B2i32(bf == cm) != 0 {
		goto br
	}
	bg = aF
bs:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(bf == 1) != 0 {
		goto bt
	}
bu:
	f1 = m.G1
	if f1 == 0 {
		goto bv
	}
bw:
	gb = m.G1
	if gb == 1 {
		o = ae
		p = aC
		q = c
		r = aD
		s = aE
		t = 4
		goto a
	}
	goto Q
bn:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	fN = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	aF = fM
	bd = fN
	be = fO
	goto bo
m:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = cp
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = co
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = be
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	goto bw
bp:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	bf = fV
	goto bq
br:
	m.StepsLeft = b - 1
	fX = Fn10881(m, aF, bd, be)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		co = aF
		cp = 0
		goto m
	}
	bg = fX
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5273(m, bg)
	a = m.M
	b = m.StepsLeft
	cn = 1
	f0 = m.G1
	if f0 == cn {
		co = bg
		cp = cn
		goto m
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(V))) = aG
	ge = *(*int32)(unsafe.Add(a, _consts[23]))
	aH = ge
	goto U
V:
	m.StepsLeft = b - 1
	Fn5099(m, aH, 25235944, V)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		o = aH
		p = bi
		q = c
		r = bj
		s = aG
		t = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cr = 0
	gj = m.G1
	if gj == 2 {
		goto bx
	}
	ai = P
	bl = 5
	cs = cr
by:
	gs = m.G1
	if gs == 2 {
		goto bz
	}
	bm = cr
bA:
	gz = m.G1
	gA = m.G1
	if gA != 0 {
		goto bB
	}
	aI = base.B2i32(ai != 10)
bC:
	if aI != 0 {
		goto bD
	}
	ct = 1
bE:
	if ct != 0 {
		goto bF
	}
bG:
	gE = m.G1
	if gE == 0 {
		goto bH
	}
	bn = aI
bI:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bm == 1) != 0 {
		goto bJ
	}
bK:
	gI = m.G1
	if gI == 0 {
		goto bL
	}
bM:
	gS = m.G1
	if gS == 1 {
		o = af
		p = ag
		q = c
		r = P
		s = ah
		t = 6
		goto a
	}
	goto Z
bx:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bk)))
	gq = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ai = gp
	bl = gq
	cs = gr
	goto by
n:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cy
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ai
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cx
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 12
	goto bM
bz:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bm = gy
	goto bA
bB:
	aI = cs
	goto bC
bD:
	ct = gz
	goto bE
bF:
	gB = m.G1
	cu = 0
	if base.B2i32(gB == cu)|base.B2i32(bm == cu) != 0 {
		goto bN
	}
bO:
	gD = m.G1
	if gD == 0 {
		goto bP
	}
	goto bG
bN:
	cv = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, cv)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cx = aI
		cy = cv
		goto n
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	gF = Fn5143(m, ai)
	a = m.M
	b = m.StepsLeft
	bn = gF
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5142(m, ai, bn, bl)
	a = m.M
	b = m.StepsLeft
	cw = 1
	gH = m.G1
	if gH == cw {
		cx = bn
		cy = cw
		goto n
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bq = bp
	cA = Q
	goto ac
ad:
	cB = gU
	goto ae
af:
	cC = bq
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = m.G1
	if gW == 0 {
		goto bR
	}
	bs = cC
bS:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(j == 7) != 0 {
		goto bT
	}
bU:
	gZ = m.G1
	if gZ == 0 {
		goto bV
	}
	cH = bs
bW:
	aJ = cH
	goto ag
bR:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if br != 2 {
		goto bX
	}
	cG = br
bY:
	bs = cG
	goto bS
bX:
	cD = *(*int32)(unsafe.Add(a, uint32(br)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = base.B2i32(cD != cE)
	if cD != cE {
		bu = cF
		bv = Q
		goto j
	}
	cG = cF
	goto bY
bT:
	m.StepsLeft = b - 1
	Fn1948(m, c, k)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		o = bs
		p = Q
		q = c
		r = k
		s = A
		t = 7
		goto a
	}
	goto bU
bV:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&4 == 0 {
		cC = bt
		goto bQ
	}
	cH = bt
	goto bW
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK != 2 {
		goto bZ
	}
b0:
	aL = aJ & 512
	aj = aK
	goto ai
bZ:
	g1 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g1 != g2 {
		bu = aJ
		bv = aK
		goto j
	}
	goto b0
aj:
	cI = g3
	goto ak
al:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(j == 8) != 0 {
		goto b1
	}
b2:
	goto am
b1:
	m.StepsLeft = b - 1
	Fn1958(m, c, k)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		o = aL
		p = aj
		q = c
		r = k
		s = A
		t = 8
		goto a
	}
	goto b2
an:
	ak = aL
	goto ao
ap:
	cJ = g6
	goto aq
ar:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(j == 9) != 0 {
		goto b3
	}
	cK = ak
b4:
	cL = cK
	goto as
b3:
	m.StepsLeft = b - 1
	g9 = Fn9557(m, k, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		o = ak
		p = aj
		q = c
		r = k
		s = A
		t = 9
		goto a
	}
	cK = g9
	goto b4
at:
	hc = *(*int32)(unsafe.Add(a, _consts[24]))
	aM = hc
	goto au
av:
	m.StepsLeft = b - 1
	Fn5099(m, aM, 25293222, 0)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		o = aM
		p = aj
		q = c
		r = k
		s = A
		t = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	hh = Fn1960(m, c, A, k)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		o = bu
		p = bv
		q = c
		r = k
		s = A
		t = 11
		goto a
	}
	al = hh
	goto az
aA:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bw = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if bw <= aN {
		goto b5
	}
	cM = al + 16
	hk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if hl&32 != 0 {
		goto b6
	}
	cN = cM
b7:
	n = cN + aN
	G = bw - aN
	x = 0
	if n == x {
		goto b8
	}
	aO = hk ^ -1
	if 23 <= uint32(G) {
		goto b9
	}
	bC = aO
	bD = n
	aU = G
ca:
	if 8 <= uint32(aU) {
		goto cb
	}
	aV = bC
	C = bD
	D = aU
cc:
	if D == 0 {
		E = aV
		goto b
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	iB = *(*int32)(unsafe.Add(a, uint32((iA^aV)&255<<2)+uint32(_consts[25])))
	bG = iB ^ int32(uint32(aV)>>8)
	if D == 1 {
		E = bG
		goto b
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	dL = 2
	iD = *(*int32)(unsafe.Add(a, uint32((iC^bG)&255<<(uint(dL)%32))+uint32(_consts[25])))
	bH = iD ^ int32(uint32(bG)>>8)
	if D == dL {
		E = bH
		goto b
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	iF = *(*int32)(unsafe.Add(a, uint32((iE^bH)&255<<2)+uint32(_consts[25])))
	bI = iF ^ int32(uint32(bH)>>8)
	if D == 3 {
		E = bI
		goto b
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	iH = *(*int32)(unsafe.Add(a, uint32((iG^bI)&255<<2)+uint32(_consts[25])))
	bJ = iH ^ int32(uint32(bI)>>8)
	if D == 4 {
		E = bJ
		goto b
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	iJ = *(*int32)(unsafe.Add(a, uint32((iI^bJ)&255<<2)+uint32(_consts[25])))
	bK = iJ ^ int32(uint32(bJ)>>8)
	if D == 5 {
		E = bK
		goto b
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	iL = *(*int32)(unsafe.Add(a, uint32((iK^bK)&255<<2)+uint32(_consts[25])))
	bL = iL ^ int32(uint32(bK)>>8)
	if D == 6 {
		E = bL
		goto b
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	iN = *(*int32)(unsafe.Add(a, uint32((iM^bL)&255<<2)+uint32(_consts[25])))
	E = iN ^ int32(uint32(bL)>>8)
b:
	dM = E ^ -1
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dM
	dN = 0
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dN
	goto aB
b5:
	dN = aN - bw
	goto ce
b6:
	hm = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = hm
	goto b7
b8:
	dM = 0
	goto cd
b9:
	if n&3 == 0 {
		R = aO
		H = n
		S = G
		goto d
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ho = *(*int32)(unsafe.Add(a, uint32((hn^aO)&255<<2)+uint32(_consts[25])))
	bx = ho ^ int32(uint32(aO)>>8)
	cO = 1
	cP = n + cO
	cQ = G - cO
	if cQ == 0 {
		goto o
	}
	if cP&3 == 0 {
		goto o
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	by = 2
	hq = *(*int32)(unsafe.Add(a, uint32((hp^bx)&255<<(uint(by)%32))+uint32(_consts[25])))
	bz = hq ^ int32(uint32(bx)>>8)
	cR = n + by
	cS = G - by
	if cS == 0 {
		goto p
	}
	if cR&3 == 0 {
		goto p
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	hs = *(*int32)(unsafe.Add(a, uint32((hr^bz)&255<<2)+uint32(_consts[25])))
	bA = hs ^ int32(uint32(bz)>>8)
	cT = 3
	cU = n + cT
	cV = G - cT
	if cV == 0 {
		goto q
	}
	if cU&3 == 0 {
		goto q
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	hu = *(*int32)(unsafe.Add(a, uint32((ht^bA)&255<<2)+uint32(_consts[25])))
	cW = 4
	R = hu ^ int32(uint32(bA)>>8)
	H = n + cW
	S = G - cW
d:
	bB = base.I32_div_u_s(S, int32(20))
	cX = bB - 1
	if cX == 0 {
		goto cf
	}
	cY = R
	I = H
	cZ = x
	c0 = x
	c1 = x
	c2 = x
	c3 = cX
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(I)))
	aP = hv ^ cY
	am = 22
	i = 1020
	hw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(am)%32))&i)+uint32(_consts[26])))
	an = 14
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(an)%32))&i)+uint32(_consts[27])))
	ao = 6
	hy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(ao)%32))&i)+uint32(_consts[28])))
	ap = 255
	aq = 2
	hz = *(*int32)(unsafe.Add(a, uint32(aP&ap<<(uint(aq)%32))+uint32(_consts[29])))
	c4 = hw ^ (hx ^ (hy ^ hz))
	hA = *(*int32)(unsafe.Add(a, uint32(I+16)))
	aQ = hA ^ c2
	hB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(am)%32))&i)+uint32(_consts[26])))
	hC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(an)%32))&i)+uint32(_consts[27])))
	hD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(ao)%32))&i)+uint32(_consts[28])))
	hE = *(*int32)(unsafe.Add(a, uint32(aQ&ap<<(uint(aq)%32))+uint32(_consts[29])))
	c5 = hB ^ (hC ^ (hD ^ hE))
	hF = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aR = hF ^ c1
	hG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(am)%32))&i)+uint32(_consts[26])))
	hH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(an)%32))&i)+uint32(_consts[27])))
	hI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(ao)%32))&i)+uint32(_consts[28])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aR&ap<<(uint(aq)%32))+uint32(_consts[29])))
	c6 = hG ^ (hH ^ (hI ^ hJ))
	hK = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aS = hK ^ cZ
	hL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(am)%32))&i)+uint32(_consts[26])))
	hM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(an)%32))&i)+uint32(_consts[27])))
	hN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(ao)%32))&i)+uint32(_consts[28])))
	hO = *(*int32)(unsafe.Add(a, uint32(aS&ap<<(uint(aq)%32))+uint32(_consts[29])))
	c7 = hL ^ (hM ^ (hN ^ hO))
	hP = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aT = hP ^ c0
	hQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(am)%32))&i)+uint32(_consts[26])))
	hR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(an)%32))&i)+uint32(_consts[27])))
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(ao)%32))&i)+uint32(_consts[28])))
	hT = *(*int32)(unsafe.Add(a, uint32(aT&ap<<(uint(aq)%32))+uint32(_consts[29])))
	c8 = hQ ^ (hR ^ (hS ^ hT))
	c9 = c3 - 1
	if c9 != 0 {
		cY = c4
		I = I + 20
		cZ = c7
		c0 = c8
		c1 = c6
		c2 = c5
		c3 = c9
		goto cg
	}
	da = 20
	db = c4
	J = H + bB*da - da
	dc = c7
	dd = c8
	de = c6
	df = c5
ch:
	hU = *(*int32)(unsafe.Add(a, uint32(J)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(J)))
	dg = hY ^ db
	d = 8
	e = 255
	f = 2
	hZ = *(*int32)(unsafe.Add(a, uint32(dg&e<<(uint(f)%32))+uint32(_consts[25])))
	dh = int32(uint32(dg)>>(uint(d)%32)) ^ hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(dh&e<<(uint(f)%32))+uint32(_consts[25])))
	di = int32(uint32(dh)>>(uint(d)%32)) ^ h0
	h1 = *(*int32)(unsafe.Add(a, uint32(di&e<<(uint(f)%32))+uint32(_consts[25])))
	dj = int32(uint32(di)>>(uint(d)%32)) ^ h1
	h2 = *(*int32)(unsafe.Add(a, uint32(dj&e<<(uint(f)%32))+uint32(_consts[25])))
	dk = hX ^ (h2 ^ dd) ^ int32(uint32(dj)>>(uint(d)%32))
	h3 = *(*int32)(unsafe.Add(a, uint32(dk&e<<(uint(f)%32))+uint32(_consts[25])))
	dl = int32(uint32(dk)>>(uint(d)%32)) ^ h3
	h4 = *(*int32)(unsafe.Add(a, uint32(dl&e<<(uint(f)%32))+uint32(_consts[25])))
	dm = int32(uint32(dl)>>(uint(d)%32)) ^ h4
	h5 = *(*int32)(unsafe.Add(a, uint32(dm&e<<(uint(f)%32))+uint32(_consts[25])))
	dn = int32(uint32(dm)>>(uint(d)%32)) ^ h5
	h6 = *(*int32)(unsafe.Add(a, uint32(dn&e<<(uint(f)%32))+uint32(_consts[25])))
	do = hW ^ (h6 ^ dc) ^ int32(uint32(dn)>>(uint(d)%32))
	h7 = *(*int32)(unsafe.Add(a, uint32(do&e<<(uint(f)%32))+uint32(_consts[25])))
	dp = int32(uint32(do)>>(uint(d)%32)) ^ h7
	h8 = *(*int32)(unsafe.Add(a, uint32(dp&e<<(uint(f)%32))+uint32(_consts[25])))
	dq = int32(uint32(dp)>>(uint(d)%32)) ^ h8
	h9 = *(*int32)(unsafe.Add(a, uint32(dq&e<<(uint(f)%32))+uint32(_consts[25])))
	dr = int32(uint32(dq)>>(uint(d)%32)) ^ h9
	ia = *(*int32)(unsafe.Add(a, uint32(dr&e<<(uint(f)%32))+uint32(_consts[25])))
	ds = hV ^ (ia ^ de) ^ int32(uint32(dr)>>(uint(d)%32))
	ib = *(*int32)(unsafe.Add(a, uint32(ds&e<<(uint(f)%32))+uint32(_consts[25])))
	dt = int32(uint32(ds)>>(uint(d)%32)) ^ ib
	ic = *(*int32)(unsafe.Add(a, uint32(dt&e<<(uint(f)%32))+uint32(_consts[25])))
	du = int32(uint32(dt)>>(uint(d)%32)) ^ ic
	id = *(*int32)(unsafe.Add(a, uint32(du&e<<(uint(f)%32))+uint32(_consts[25])))
	dv = int32(uint32(du)>>(uint(d)%32)) ^ id
	ie = *(*int32)(unsafe.Add(a, uint32(dv&e<<(uint(f)%32))+uint32(_consts[25])))
	dw = hU ^ (ie ^ df) ^ int32(uint32(dv)>>(uint(d)%32))
	ig = *(*int32)(unsafe.Add(a, uint32(dw&e<<(uint(f)%32))+uint32(_consts[25])))
	dx = int32(uint32(dw)>>(uint(d)%32)) ^ ig
	ih = *(*int32)(unsafe.Add(a, uint32(dx&e<<(uint(f)%32))+uint32(_consts[25])))
	dy = int32(uint32(dx)>>(uint(d)%32)) ^ ih
	ii = *(*int32)(unsafe.Add(a, uint32(dy&e<<(uint(f)%32))+uint32(_consts[25])))
	dz = int32(uint32(dy)>>(uint(d)%32)) ^ ii
	ij = *(*int32)(unsafe.Add(a, uint32(dz&e<<(uint(f)%32))+uint32(_consts[25])))
	bC = int32(uint32(dz)>>(uint(d)%32)) ^ ij
	bD = J + 20
	aU = S + bB*-20
	goto ca
o:
	R = bx
	H = cP
	S = cQ
	goto d
p:
	R = bz
	H = cR
	S = cS
	goto d
q:
	R = bA
	H = cU
	S = cV
	goto d
cf:
	db = R
	J = H
	dc = x
	dd = x
	de = x
	df = x
	goto ch
cb:
	bE = bC
	v = bD
	dA = aU
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	B = 255
	y = 2
	il = *(*int32)(unsafe.Add(a, uint32((ik^bE)&B<<(uint(y)%32))+uint32(_consts[25])))
	w = 8
	dB = il ^ int32(uint32(bE)>>(uint(w)%32))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	in = *(*int32)(unsafe.Add(a, uint32((im^dB)&B<<(uint(y)%32))+uint32(_consts[25])))
	dC = int32(uint32(dB)>>(uint(w)%32)) ^ in
	io = int32(*(*uint8)(unsafe.Add(a, uint32(v+y))))
	ip = *(*int32)(unsafe.Add(a, uint32((io^dC)&B<<(uint(y)%32))+uint32(_consts[25])))
	dD = int32(uint32(dC)>>(uint(w)%32)) ^ ip
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	ir = *(*int32)(unsafe.Add(a, uint32((iq^dD)&B<<(uint(y)%32))+uint32(_consts[25])))
	dE = int32(uint32(dD)>>(uint(w)%32)) ^ ir
	is = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	it = *(*int32)(unsafe.Add(a, uint32((is^dE)&B<<(uint(y)%32))+uint32(_consts[25])))
	dF = int32(uint32(dE)>>(uint(w)%32)) ^ it
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	iv = *(*int32)(unsafe.Add(a, uint32((iu^dF)&B<<(uint(y)%32))+uint32(_consts[25])))
	dG = int32(uint32(dF)>>(uint(w)%32)) ^ iv
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	ix = *(*int32)(unsafe.Add(a, uint32((iw^dG)&B<<(uint(y)%32))+uint32(_consts[25])))
	dH = int32(uint32(dG)>>(uint(w)%32)) ^ ix
	dI = 7
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(v+dI))))
	iz = *(*int32)(unsafe.Add(a, uint32((iy^dH)&B<<(uint(y)%32))+uint32(_consts[25])))
	dJ = int32(uint32(dH)>>(uint(w)%32)) ^ iz
	dK = v + w
	bF = dA - w
	if uint32(dI) < uint32(bF) {
		bE = dJ
		v = dK
		dA = bF
		goto ci
	}
	aV = dJ
	C = dK
	D = bF
	goto cc
aC:
	m.G0 = V + 16
	m.StepsLeft = b
	return bM
}
func Fn2036(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cX, cY, cZ, c0, c1, q, c2, c3, c4, c5, c6, c7, c8, c9, F int32
	var bB, bC, bD, bE, bF, bG, bH, da, db, dc, dd, de, df, dg, g, dh int32
	var di, dj, bI, dk, bJ, c, G, H, ad, Q, R, S, T, dl, dm, n int32
	var dn, do, bK, bL, r, x, ae, dp, s, dq, bM, dr, bN, bO, ds, dt int32
	var aO, du, I, dv, U, bP, aP, af, dw, bQ, dx, dy, dz, dA, dB, bR int32
	var dC, dD, e, bS, dE, dF, dG, dH, dI, dJ, dK, bT, dL, dM, bU, aQ int32
	var dN, bV, dO, dP, ag, aR, aS, bW, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var bX, dY, dZ, d0, aT, bY, d1, aU, d2, bZ, ah, ai, aj, d3, b0, d4 int32
	var ak, d5, J, d6, d7, d8, d9, ea, y, eb, ec, ed, ee, ef, eg, eh int32
	var t, z, b1, b2, b3, aV, aW, ei, ej, ek, el, em, en, eo, al, ep int32
	var eq, b4, b5, am, K, an, er, b6, es, b7, b8, et, eu, aX, ev, ao int32
	var ew, ex, ey, ap, aq, ar, ez, b9, eA, eB, ca, eC, cb, eD, eE, cc int32
	var aY, as, eF, aZ, eG, cd, eH, eI, ce, eJ, eK, eL, cf, a0, a1, a2 int32
	var a3, a4, a5, eM, eN, eO, eP, eQ, eR, A, eS, eT, eU, cg, eV, a6 int32
	var eW, ch, L, ci, V, eX, cj, eY, eZ, W, X, e0, ck, e1, e2, e3 int32
	var a7, e4, at, e5, cl, e6, a8, e7, e8, e9, cm, au, N, av, aw, fa int32
	var fb, cn, a9, ax, ay, az, fc, fd, co, cp, d, cq, ba, fe, ff, fg int32
	var fh, u, o, fi, aA, fj, Y, fk, cr, fl, fm, fn, bb, fo, bc, fp int32
	var Z, fq, bd, be, aB, fr, cs, fs, ft, fu, fv, fw, ct, fx, fy, f int32
	var cu, fz, fA, fB, fC, fD, fE, fF, cv, fG, fH, cw, bf, fI, cx, fJ int32
	var fK, aC, bg, bh, cy, fL, fM, fN, fO, fP, fQ, fR, fS, cz, fT, fU int32
	var fV, bi, fW, cA, fX, cB, bj, aD, fY, cC, fZ, bk, f0, O, f1, f2 int32
	var f3, f4, f5, B, f6, f7, f8, f9, ga, gb, gc, v, C, cD, cE, cF int32
	var bl, bm, gd, ge, gf, gg, gh, gi, gj, aE, gk, gl, cG, cH, aF, P int32
	var aG, gm, cI, gn, cJ, cK, gp, gq, bn, gr, aH, gs, gt, gu, aI, aJ int32
	var aK, gv, cL, gw, gx, cM, gy, cN, gz, gA, cO, bo, aL, gB, bp, gC int32
	var cP, gD, gE, cQ, gF, gG, gH, cR, bq, br, bs, bt, bu, bv, gI, gJ int32
	var gK, gL, gM, gN, D, gO, gP, gQ, cS, gR, bw, gS, bx, aM, aa, gT int32
	var gU, ab, cT, gV, gW, gX, by, gY, cU, gZ, cV, g0, bz, g1, g2, g3 int32
	var cW, ac, aN, g4, E, bA, g5, g6, g7, g8, h, i, j, k, l, g9 int32
	var ha, hb, hc, hd, he, w, hf, hg, hh int32
	p = 0
	cX = m.G1
	if cX == 2 {
		goto n
	}
	F = l0
	bB = p
	bC = p
	bD = p
	bE = p
	bF = p
	bG = p
	bH = p
o:
	da = m.G1
	if da == 2 {
		goto p
	}
	g = p
q:
	dh = m.G1
	if dh == 0 {
		goto r
	}
	bJ = bB
	c = bC
	G = bF
	H = bG
	ad = bH
s:
	Q = F
	R = bJ
	S = bD
	T = bE
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = m.G1
	if dl == 0 {
		goto t
	}
	n = R
u:
	dn = m.G1
	if dn == 0 {
		goto v
	}
	r = Q
	x = S
	ae = T
w:
	dp = m.G1
	if dp == 0 {
		goto x
	}
	s = ae
y:
	dq = m.G1
	if s != 0 {
		goto z
	}
	bM = 1
A:
	if bM != 0 {
		goto B
	}
	I = n
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	aP = r
	af = x
E:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	aU = aP
G:
	d2 = m.G1
	if d2 == 0 {
		a9 = aU
		ax = I
		ay = af
		az = s
		goto j
	}
	bZ = aU
	ah = I
	ai = af
	aj = s
H:
	d3 = m.G1
	if d3 == 0 {
		goto I
	}
	ak = bZ
J:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	a6 = ah
L:
	eW = m.G1
	if eW == 0 {
		au = ak
		N = a6
		av = ai
		aw = aj
		goto c
	}
	ch = ak
	L = a6
	ci = ai
	V = aj
M:
	eX = m.G1
	if eX == 0 {
		goto N
	}
	W = ch
	X = ci
O:
	e0 = m.G1
	if W != 0 {
		goto P
	}
	ck = 1
Q:
	if ck != 0 {
		goto R
	}
	at = L
S:
	e5 = m.G1
	if e5 == 0 {
		goto T
	}
	a8 = W
U:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	cm = at
W:
	au = a8
	N = cm
	av = X
	aw = V
c:
	fa = m.G1
	if fa == 0 {
		goto X
	}
	cn = au
Y:
	a9 = cn
	ax = N
	ay = av
	az = aw
j:
	fc = m.G1
	if fc == 0 {
		goto Z
	}
	cp = a9
	d = ax
	cq = ay
	ba = az
aa:
	fe = m.G1
	if fe == 0 {
		goto ab
	}
	u = cp
	o = cq
ac:
	fi = m.G1
	if fi == 0 {
		goto ad
	}
	aA = ba
ae:
	fj = m.G1
	if fj == 0 {
		goto af
	}
	Y = aA
ag:
	fk = m.G1
	if Y != 0 {
		goto ah
	}
	cr = 1
ai:
	if cr != 0 {
		goto aj
	}
	bc = u
ak:
	fp = m.G1
	if fp == 0 {
		goto al
	}
	bd = bc
	be = o
	aB = Y
am:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 6) != 0 {
		goto an
	}
	cA = bd
ao:
	fX = m.G1
	if fX == 0 {
		goto ap
	}
	cB = cA
	bj = be
	aD = aB
aq:
	fY = m.G1
	if fY == 0 {
		goto ar
	}
	bk = cB
as:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(g == 7) != 0 {
		goto at
	}
	bw = bk
au:
	gS = m.G1
	if gS == 0 {
		ac = bw
		aN = aD
		goto d
	}
	bx = bw
	aM = bj
	aa = aD
av:
	gT = m.G1
	gU = m.G1
	if gU != 0 {
		goto aw
	}
	ab = base.B2i32(bx == aM)
ax:
	if ab != 0 {
		goto ay
	}
	cT = 1
az:
	if cT != 0 {
		goto aA
	}
	cU = ab
aB:
	gZ = m.G1
	if gZ == 0 {
		goto aC
	}
	bz = cU
aD:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 9) != 0 {
		goto aE
	}
	cW = bz
aF:
	ac = cW
	aN = aa
d:
	g4 = m.G1
	if g4|ac == 0 {
		goto b
	}
	E = ac
	bA = aN
k:
	g5 = m.G1
	if g5 == 0 {
		goto aG
	}
b:
	g8 = m.G1
	if g8 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 32
	c1 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	F = c2
	bB = c9
	bC = c3
	bD = c4
	bE = c5
	bF = c6
	bG = c7
	bH = c8
	goto o
a:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = l
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = ad
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 32
	m.StepsLeft = b
	return 0
p:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	g = dg
	goto q
r:
	di = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(F)))
	bI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bJ = dk
	c = dj
	G = di
	H = bI
	ad = base.B2i32(bI != 2)
	goto s
t:
	if R != 0 {
		cp = Q
		d = R
		cq = S
		ba = T
		goto aa
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	n = dm
	goto u
v:
	if ad != 0 {
		ch = Q
		L = n
		ci = S
		V = T
		goto M
	}
	if n == 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(do)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	r = bK
	x = bL
	ae = base.B2i32(bK == bL)
	goto w
x:
	if ae != 0 {
		bZ = r
		ah = n
		ai = x
		aj = ae
		goto H
	}
	s = base.B2i32(uint32(n) <= uint32(r-x))
	goto y
z:
	bM = dq
	goto A
B:
	dr = m.G1
	bN = 0
	if base.B2i32(dr == bN)|base.B2i32(g == bN) != 0 {
		goto aI
	}
	aO = n
aJ:
	du = m.G1
	if du == 0 {
		au = r
		N = aO
		av = x
		aw = s
		goto c
	}
	I = aO
	goto C
aI:
	bO = 0
	m.StepsLeft = b - 1
	ds = Fn2004(m, c, bO, n)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		h = r
		i = n
		j = x
		k = s
		l = bO
		goto a
	}
	aO = ds
	goto aJ
D:
	U = I + x
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	bP = base.B2i32(uint32(U) < uint32(r))
	if uint32(U) < uint32(r) {
		a9 = bP
		ax = I
		ay = U
		az = s
		goto j
	}
	aP = bP
	af = U
	goto E
F:
	bQ = 0
	dx = m.G1
	if dx == 2 {
		goto aK
	}
	e = c
	bS = bQ
aL:
	dE = m.G1
	if dE == 2 {
		goto aM
	}
	bT = bQ
aN:
	dL = m.G1
	if dL == 0 {
		goto aO
	}
	aQ = bS
aP:
	dN = m.G1
	bV = 0
	if base.B2i32(dN == bV)|base.B2i32(bT == bV) != 0 {
		goto aQ
	}
aR:
	dP = m.G1
	if dP == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = 1
	d1 = m.G1
	if d1 == bY {
		h = aP
		i = I
		j = af
		k = s
		l = bY
		goto a
	}
	aU = aT
	goto G
aK:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bR)))
	dD = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	e = dC
	bS = dD
	goto aL
aT:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = e
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = aQ
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	aT = 0
	goto e
aM:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bT = dK
	goto aN
aO:
	dM = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if dM == bU+8 {
		goto aU
	}
aV:
	aQ = bU
	goto aP
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	goto aV
aQ:
	m.StepsLeft = b - 1
	Fn1998(m, aQ)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aT
	}
	goto aR
aS:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aR = base.B2i32(ag != e+8)
	if aR != 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(ag)+12))
		dQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
		*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dQ
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = ag
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = bW
		dR = *(*int32)(unsafe.Add(a, uint32(bW)))
		*(*int32)(unsafe.Add(a, uint32(e))) = dR
		aT = aR
		goto e
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aS
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = aR
	goto e
I:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d4 = base.B2i32(b0 == 2)
	if b0 == 2 {
		goto b
	}
	ak = d4
	goto J
K:
	J = 0
	d6 = m.G1
	if d6 == 2 {
		goto aW
	}
	t = c
	z = ah
	b1 = J
	b2 = J
	b3 = J
	aV = J
	aW = J
aX:
	ei = m.G1
	if ei == 2 {
		goto aY
	}
	al = J
aZ:
	ep = m.G1
	if ep == 0 {
		goto a0
	}
	am = b1
	K = b2
	an = b3
a1:
	er = m.G1
	if an != 0 {
		goto a2
	}
	b6 = 1
a3:
	if b6 != 0 {
		goto a4
	}
	ao = am
a5:
	ew = m.G1
	if ew == 0 {
		goto a6
	}
	ap = an
	aq = aV
	ar = aW
a7:
	ez = m.G1
	if ez|ar == 0 {
		goto a8
	}
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(al == 1) != 0 {
		goto a9
	}
	cb = z
ba:
	eD = m.G1
	if eD == 0 {
		goto bb
	}
	cc = ao
bc:
	aY = cb
	as = cc
bd:
	eF = m.G1
	if eF == 0 {
		goto be
	}
	aZ = aY
bf:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(al == 2) != 0 {
		goto bg
	}
	ce = as
bh:
	eJ = m.G1
	if eJ == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eV = m.G1
	if eV == 1 {
		h = ak
		i = ah
		j = ai
		k = aj
		l = 2
		goto a
	}
	a6 = cg
	goto L
aW:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 28
	ea = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(y)))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(y)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	t = eb
	z = eh
	b1 = ec
	b2 = ed
	b3 = ee
	aV = ef
	aW = eg
	goto aX
f:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = a5
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = a4
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 28
	cg = 0
	goto l
aY:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	al = eo
	goto aZ
a0:
	eq = m.G0
	b4 = eq - 16
	m.G0 = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	am = b5
	K = b4
	an = base.B2i32(b5 != 2)
	goto a1
a2:
	b6 = er
	goto a3
a4:
	es = m.G1
	b7 = 0
	if base.B2i32(es == b7)|base.B2i32(al == b7) != 0 {
		goto bj
	}
	aX = am
bk:
	ev = m.G1
	if ev == 0 {
		goto bl
	}
bm:
	ao = aX
	goto a5
bj:
	b8 = 0
	m.StepsLeft = b - 1
	et = Fn9592(m, b8)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		a0 = z
		a1 = am
		a2 = an
		a3 = aV
		a4 = aW
		a5 = b8
		goto f
	}
	aX = et
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = aX
	goto bm
a6:
	ex = *(*int32)(unsafe.Add(a, uint32(t)+52))
	ey = *(*int32)(unsafe.Add(a, uint32(t)+64))
	ap = ey
	aq = ex
	ar = base.B2i32(1073741823 < uint32(z))
	goto a7
a8:
	b9 = 1
	aY = z<<(uint(b9)%32) | b9
	as = ao
	goto bd
a9:
	m.StepsLeft = b - 1
	eB = Fn4256(m, z)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eC = m.G1
	if eC == ca {
		a0 = z
		a1 = ao
		a2 = ap
		a3 = aq
		a4 = ar
		a5 = ca
		goto f
	}
	cb = eB
	goto ba
bb:
	eE = *(*int32)(unsafe.Add(a, uint32(t)+56))
	cc = eE
	goto bc
be:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(K))) = aY
	aZ = 0
	goto bf
bg:
	cd = 2
	m.StepsLeft = b - 1
	eH = Fn10915(m, aq, ap, cd, K)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		a0 = aZ
		a1 = as
		a2 = ap
		a3 = aq
		a4 = ar
		a5 = cd
		goto f
	}
	ce = eH
	goto bh
bi:
	if ce != 2 {
		goto bn
	}
	cf = aZ
bo:
	m.G0 = K + 16
	cg = cf
	goto l
bn:
	eK = *(*int32)(unsafe.Add(a, uint32(t)+56))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	cf = eL
	goto bo
N:
	if L == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	W = base.B2i32(cj == eZ)
	X = cj
	goto O
P:
	ck = e0
	goto Q
R:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 3) != 0 {
		goto bp
	}
	a7 = L
bq:
	e4 = m.G1
	if e4 == 0 {
		au = W
		N = a7
		av = X
		aw = V
		goto c
	}
	at = a7
	goto S
bp:
	m.StepsLeft = b - 1
	e2 = Fn2003(m, c, H, L)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		h = W
		i = L
		j = X
		k = V
		l = 3
		goto a
	}
	a7 = e2
	goto bq
T:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e6 = base.B2i32(cl == 2)
	if cl == 2 {
		goto b
	}
	a8 = e6
	goto U
V:
	m.StepsLeft = b - 1
	e8 = Fn2013(m, c, H, at)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		h = a8
		i = at
		j = X
		k = V
		l = 4
		goto a
	}
	cm = e8
	goto W
X:
	fb = base.B2i32(N == 0)
	if N == 0 {
		goto b
	}
	cn = fb
	goto Y
Z:
	fd = *(*int32)(unsafe.Add(a, uint32(G)))
	co = ax + fd
	*(*int32)(unsafe.Add(a, uint32(G))) = co
	Q = co
	R = 0
	S = ay
	T = az
	goto i
ab:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	u = fh
	o = fg
	goto ac
ad:
	if ad != 0 {
		bx = u
		aM = o
		aa = ba
		goto av
	}
	aA = base.B2i32(u == o)
	goto ae
af:
	if aA != 0 {
		cB = u
		bj = o
		aD = aA
		goto aq
	}
	Y = base.B2i32(uint32(d) <= uint32(o-u))
	goto ag
ah:
	cr = fk
	goto ai
aj:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 5) != 0 {
		goto br
	}
	bb = u
bs:
	fo = m.G1
	if fo == 0 {
		ac = bb
		aN = Y
		goto d
	}
	bc = bb
	goto ak
br:
	m.StepsLeft = b - 1
	fm = Fn2004(m, c, 0, d)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		h = u
		i = d
		j = o
		k = Y
		l = 5
		goto a
	}
	bb = fm
	goto bs
al:
	Z = bc + d
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	fq = base.B2i32(uint32(Z) < uint32(o))
	if uint32(Z) < uint32(o) {
		E = d
		bA = Z
		goto k
	}
	bd = d
	be = fq
	aB = Z
	goto am
an:
	cs = 0
	fs = m.G1
	if fs == 2 {
		goto bt
	}
	f = c
	cu = cs
bu:
	fz = m.G1
	if fz == 2 {
		goto bv
	}
	cv = cs
bw:
	fG = m.G1
	if fG == 0 {
		goto bx
	}
	bf = cu
by:
	fI = m.G1
	cx = 0
	if base.B2i32(fI == cx)|base.B2i32(cv == cx) != 0 {
		goto bz
	}
bA:
	fK = m.G1
	if fK == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fW = m.G1
	if fW == 1 {
		h = bd
		i = d
		j = be
		k = aB
		l = 6
		goto a
	}
	cA = bi
	goto ao
bt:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 8
	fw = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(ct)))
	fy = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	f = fx
	cu = fy
	goto bu
bC:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = f
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = bf
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	bi = 0
	goto g
bv:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cv = fF
	goto bw
bx:
	fH = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if fH == cw+8 {
		goto bD
	}
bE:
	bf = cw
	goto by
bD:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	goto bE
bz:
	m.StepsLeft = b - 1
	Fn1998(m, bf)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bC
	}
	goto bA
bB:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bg = base.B2i32(aC != f+8)
	if bg != 0 {
		cy = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		fL = *(*int32)(unsafe.Add(a, uint32(f)+36))
		*(*int32)(unsafe.Add(a, uint32(aC)+12)) = fL
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = aC
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = cy
		fM = *(*int32)(unsafe.Add(a, uint32(cy)))
		*(*int32)(unsafe.Add(a, uint32(f))) = fM
		bi = bg
		goto g
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bh
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	bi = bg
	goto g
ap:
	E = d
	bA = aB
	goto k
ar:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fZ = base.B2i32(cC == 2)
	if cC == 2 {
		goto b
	}
	bk = fZ
	goto as
at:
	O = 0
	f1 = m.G1
	if f1 == 2 {
		goto bF
	}
	v = c
	C = d
	cD = O
	cE = O
	cF = O
	bl = O
	bm = O
bG:
	gd = m.G1
	if gd == 2 {
		goto bH
	}
	aE = O
bI:
	gk = m.G1
	if gk == 0 {
		goto bJ
	}
	aF = cD
	P = cE
	aG = cF
bK:
	gm = m.G1
	if aG != 0 {
		goto bL
	}
	cI = 1
bM:
	if cI != 0 {
		goto bN
	}
	aH = aF
bO:
	gs = m.G1
	if gs == 0 {
		goto bP
	}
	aI = aG
	aJ = bl
	aK = bm
bQ:
	gv = m.G1
	if gv|aK == 0 {
		goto bR
	}
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(aE == 1) != 0 {
		goto bS
	}
	cN = C
bT:
	gz = m.G1
	if gz == 0 {
		goto bU
	}
	cO = aH
bV:
	bo = cN
	aL = cO
bW:
	gB = m.G1
	if gB == 0 {
		goto bX
	}
	bp = bo
bY:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(aE == 2) != 0 {
		goto bZ
	}
	cQ = aL
b0:
	gF = m.G1
	if gF == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gR = m.G1
	if gR == 1 {
		h = bk
		i = d
		j = bj
		k = aD
		l = 7
		goto a
	}
	bw = cS
	goto au
bF:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 28
	f5 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(B)))
	f7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	v = f6
	C = gc
	cD = f7
	cE = f8
	cF = f9
	bl = ga
	bm = gb
	goto bG
h:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = bv
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = v
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bu
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 28
	cS = 0
	goto m
bH:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	aE = gj
	goto bI
bJ:
	gl = m.G0
	cG = gl - 16
	m.G0 = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+56))
	aF = cH
	P = cG
	aG = base.B2i32(cH != 2)
	goto bK
bL:
	cI = gm
	goto bM
bN:
	gn = m.G1
	cJ = 0
	if base.B2i32(gn == cJ)|base.B2i32(aE == cJ) != 0 {
		goto b2
	}
	bn = aF
b3:
	gr = m.G1
	if gr == 0 {
		goto b4
	}
b5:
	aH = bn
	goto bO
b2:
	cK = 0
	m.StepsLeft = b - 1
	gp = Fn9592(m, cK)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		bq = C
		br = aF
		bs = aG
		bt = bl
		bu = bm
		bv = cK
		goto h
	}
	bn = gp
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = bn
	goto b5
bP:
	gt = *(*int32)(unsafe.Add(a, uint32(v)+52))
	gu = *(*int32)(unsafe.Add(a, uint32(v)+64))
	aI = gu
	aJ = gt
	aK = base.B2i32(1073741823 < uint32(C))
	goto bQ
bR:
	cL = 1
	bo = C<<(uint(cL)%32) | cL
	aL = aH
	goto bW
bS:
	m.StepsLeft = b - 1
	gx = Fn4256(m, C)
	a = m.M
	b = m.StepsLeft
	cM = 1
	gy = m.G1
	if gy == cM {
		bq = C
		br = aH
		bs = aI
		bt = aJ
		bu = aK
		bv = cM
		goto h
	}
	cN = gx
	goto bT
bU:
	gA = *(*int32)(unsafe.Add(a, uint32(v)+56))
	cO = gA
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(P))) = bo
	bp = 0
	goto bY
bZ:
	cP = 2
	m.StepsLeft = b - 1
	gD = Fn10915(m, aJ, aI, cP, P)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		bq = bp
		br = aL
		bs = aI
		bt = aJ
		bu = aK
		bv = cP
		goto h
	}
	cQ = gD
	goto b0
b1:
	if cQ != 2 {
		goto b6
	}
	cR = bp
b7:
	m.G0 = P + 16
	cS = cR
	goto m
b6:
	gG = *(*int32)(unsafe.Add(a, uint32(v)+56))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	cR = gH
	goto b7
aw:
	ab = bx
	goto ax
ay:
	cT = gT
	goto az
aA:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(g == 8) != 0 {
		goto b8
	}
	by = ab
b9:
	gY = m.G1
	if gY == 0 {
		ac = by
		aN = aa
		goto d
	}
	cU = by
	goto aB
b8:
	m.StepsLeft = b - 1
	gW = Fn2003(m, c, H, d)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		h = ab
		i = d
		j = aM
		k = aa
		l = 8
		goto a
	}
	by = gW
	goto b9
aC:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g0 = base.B2i32(cV == 2)
	if cV == 2 {
		goto b
	}
	bz = g0
	goto aD
aE:
	m.StepsLeft = b - 1
	g2 = Fn2013(m, c, H, d)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		h = bz
		i = d
		j = aM
		k = aa
		l = 9
		goto a
	}
	cW = g2
	goto aF
aG:
	g6 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g6 + E
	g7 = base.B2i32(uint32(E) < uint32(d))
	if uint32(E) < uint32(d) {
		Q = E
		R = d - E
		S = g7
		T = bA
		goto i
	}
	goto b
aH:
	m.StepsLeft = b
	return 2
}
func Fn2098(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bA, bB, bC, bD, bE, v, bF, bG, bH, bI, bJ, bK, c, d, ay int32
	var az, C, aA, bL, bM, bN, bO, bP, bQ, bR, g, bS, bT, aB, bU, bV int32
	var r, D, q, bW, aC, bX, aD, bY, bZ, Q, b0, b1, b2, b3, b4, E int32
	var b5, b6, b7, b8, b9, h, s, aE, aF, aG, ca, cb, cc, cd, ce, cf int32
	var cg, ae, ch, ci, af, aH, cj, F, j, R, ck, aI, cl, aJ, cm, cn int32
	var co, cp, cq, cr, aK, aL, cs, ag, ct, cu, aM, cv, cw, aN, ah, G int32
	var cx, aO, cy, cz, cA, aP, cB, cC, cD, cE, cF, cG, H, cH, cI, cJ int32
	var aQ, cK, cL, cM, cN, aR, aS, cO, S, T, aT, aU, cP, cQ, cR, aV int32
	var aW, e, U, ai, cS, aX, cT, cU, cV, cW, cX, aY, V, aj, cY, aZ int32
	var cZ, a0, c0, c1, a1, c2, c3, a2, ak, I, c4, a3, c5, c6, J, t int32
	var al, c7, u, c8, c9, a4, a5, da, W, X, db, a6, dc, dd, de, df int32
	var dg, a7, dh, di, Y, a8, dj, dk, dl, dm, dn, do, dp, a9, dq, dr int32
	var ba, K, ds, dt, am, bb, du, an, bc, ao, dv, bd, dw, dx, ap, dy int32
	var dz, dA, dB, dC, dD, dE, be, dF, dG, dH, bf, dI, Z, dJ, aa, bg int32
	var dK, dL, dM, dN, dO, w, dP, dQ, dR, dS, dT, dU, L, aq, ab, ar int32
	var bh, bi, dV, dW, dX, dY, dZ, d0, d1, as, d2, d3, x, ac, ad, at int32
	var d4, bj, bk, d5, d6, au, d7, d8, av, d9, ea, bl, eb, bm, ec, bn int32
	var bo, bp, ed, ee, ef, eg, eh, ei, y, ej, ek, el, bq, em, aw, en int32
	var eo, br, f, z, N, ep, eq, er, bs, es, i, O, et, bt, eu, ev int32
	var ew, ex, ey, ez, eA, bu, bv, eB, bw, eC, eD, bx, eE, eF, by, ax int32
	var P, eG, bz, eH, eI, eJ, k, l, n, o, p, eK, eL, eM, eN, eO int32
	var eP, A, eQ, eR, eS int32
	B = 0
	bA = m.G1
	if bA == 2 {
		goto n
	}
	c = l0
	d = l1
	ay = B
	az = B
	C = B
	aA = B
o:
	bL = m.G1
	if bL == 2 {
		goto p
	}
	g = B
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	r = ay
	D = az
	q = aA
s:
	bW = m.G1
	if D != 0 {
		goto t
	}
	aC = 1
u:
	if aC != 0 {
		goto v
	}
w:
	cM = m.G1
	cN = m.G1
	if cN != 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = int32(uint32(aR)>>22) & 127
	cO = *(*int32)(unsafe.Add(a, _consts[30]))
	S = aS
	T = aR
	aT = base.B2i32(aS != cO)
y:
	if aT != 0 {
		goto z
	}
	aU = 1
A:
	if aU != 0 {
		goto B
	}
	J = r
	t = S
	al = T
C:
	c7 = m.G1
	if c7 != 0 {
		goto D
	}
	u = base.B2i32(al&3145728 == 1048576)
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	W = J
	X = t
G:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 5) != 0 {
		goto H
	}
	Z = W
I:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 6) != 0 {
		goto J
	}
	aw = d
K:
	en = m.G1
	if en == 0 {
		goto L
	}
	br = Z
M:
	f = aw
	z = br
	N = X
c:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 7) != 0 {
		goto N
	}
O:
	er = m.G1
	if er == 0 {
		goto P
	}
	i = z
	O = N
Q:
	et = m.G1
	if O != 0 {
		goto R
	}
	bt = 1
S:
	if bt != 0 {
		goto T
	}
U:
	ex = m.G1
	ey = m.G1
	if ey != 0 {
		goto V
	}
	if i == 0 {
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = base.B2i32(uint32(i) <= uint32(ez-eA))
W:
	if bu != 0 {
		goto X
	}
	bv = 1
Y:
	if bv != 0 {
		goto Z
	}
aa:
	eD = m.G1
	if eD == 0 {
		goto ab
	}
b:
	eJ = m.G1
	if eJ == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
n:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bF
	d = bK
	ay = bG
	az = bH
	C = bI
	aA = bJ
	goto o
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = p
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 24
	m.StepsLeft = b
	return
p:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	g = bR
	goto q
r:
	bT = m.G0
	aB = bT - 16
	m.G0 = aB
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = bV
	D = base.B2i32(bU != 1)
	q = aB
	goto s
t:
	aC = bW
	goto u
v:
	bX = m.G1
	aD = 0
	if base.B2i32(bX == aD)|base.B2i32(g == aD) != 0 {
		goto ae
	}
af:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto ag
	}
ah:
	cL = m.G1
	if cL == 0 {
		goto b
	}
	goto w
ae:
	m.StepsLeft = b - 1
	Fn2101(m, c, r)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		k = d
		l = r
		n = D
		o = C
		p = 0
		goto a
	}
	goto af
ag:
	Q = 0
	b0 = m.G1
	if b0 == 2 {
		goto ai
	}
	h = c
	s = d
	aE = Q
	aF = Q
	aG = Q
aj:
	ca = m.G1
	if ca == 2 {
		goto ak
	}
	ae = Q
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	F = aE
	j = aF
	R = aG
an:
	ck = m.G1
	if R != 0 {
		goto ao
	}
	aI = 1
ap:
	if aI != 0 {
		goto aq
	}
ar:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto as
	}
	if j == 0 {
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = base.B2i32(uint32(j) <= uint32(cq-cr))
at:
	if aK != 0 {
		goto au
	}
	aL = 1
av:
	if aL != 0 {
		goto aw
	}
ax:
	cu = m.G1
	if cu == 0 {
		goto ay
	}
d:
	cA = m.G1
	if cA == 0 {
		goto az
	}
e:
	aQ = 1
	cK = m.G1
	if cK == aQ {
		k = d
		l = r
		n = D
		o = C
		p = aQ
		goto a
	}
	goto ah
ai:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h = b5
	s = b6
	aE = b9
	aF = b7
	aG = b8
	goto aj
f:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aP
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = F
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	goto e
ak:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ae = cg
	goto al
am:
	ci = m.G0
	af = ci - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+68))
	F = af
	j = aH
	R = base.B2i32(uint32(aH) <= uint32(cj))
	goto an
ao:
	aI = ck
	goto ap
aq:
	cl = m.G1
	aJ = 0
	if base.B2i32(cl == aJ)|base.B2i32(ae == aJ) != 0 {
		goto aA
	}
aB:
	cn = m.G1
	if cn == 0 {
		goto d
	}
	goto ar
aA:
	m.StepsLeft = b - 1
	Fn2008(m, h, s)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aP = 0
		goto f
	}
	goto aB
as:
	aK = R
	goto at
au:
	aL = co
	goto av
aw:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ae == 1) != 0 {
		goto aC
	}
aD:
	goto ax
aC:
	ag = 1
	m.StepsLeft = b - 1
	Fn2010(m, h, 0, j, ag)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == ag {
		aP = ag
		goto f
	}
	goto aD
ay:
	aM = s + 16
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cv&32 != 0 {
		goto aE
	}
	aN = aM
aF:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(ah) < uint32(j) {
		goto aG
	}
	G = j
aH:
	if G != 0 {
		goto aI
	}
aJ:
	if uint32(j) <= uint32(ah) {
		goto g
	}
	aO = j - G
	if aO == 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryFill(m, cy+G, int32(0), aO)
g:
	cz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j + cz
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 12
	goto d
aE:
	cw = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cw
	goto aF
aG:
	G = ah
	goto aH
aI:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, cx, aN, G)
	goto aJ
az:
	m.G0 = F + 16
	goto e
x:
	S = D
	T = C
	aT = C
	goto y
z:
	aU = cM
	goto A
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 2) != 0 {
		goto aK
	}
aL:
	cR = m.G1
	if cR == 0 {
		goto aM
	}
	e = r
	U = S
	ai = T
aN:
	cS = m.G1
	if U != 0 {
		goto aO
	}
	aX = 1
aP:
	if aX != 0 {
		goto aQ
	}
aR:
	cW = m.G1
	if cW == 0 {
		goto aS
	}
	V = U
	aj = ai
aT:
	cY = m.G1
	if V != 0 {
		goto aU
	}
	aZ = 1
aV:
	if aZ != 0 {
		goto aW
	}
aX:
	c1 = m.G1
	if c1 == 0 {
		goto aY
	}
	J = e
	t = V
	al = aj
	goto C
aK:
	m.StepsLeft = b - 1
	Fn2100(m, c, r)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		k = d
		l = r
		n = S
		o = T
		p = 2
		goto a
	}
	goto aL
aM:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = aW
	U = base.B2i32(uint32(aW) <= uint32(aV))
	ai = aV
	goto aN
aO:
	aX = cS
	goto aP
aQ:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 3) != 0 {
		goto aZ
	}
a0:
	cV = m.G1
	if cV == 0 {
		goto b
	}
	goto aR
aZ:
	m.StepsLeft = b - 1
	Fn2008(m, c, d)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = d
		l = e
		n = U
		o = ai
		p = 3
		goto a
	}
	goto a0
aS:
	if e == 0 {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = base.B2i32(uint32(e) <= uint32(cX-aY))
	aj = aY
	goto aT
aU:
	aZ = cY
	goto aV
aW:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto a1
	}
a2:
	goto aX
a1:
	a0 = 1
	m.StepsLeft = b - 1
	Fn2010(m, c, 0, e, a0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == a0 {
		k = d
		l = e
		n = V
		o = aj
		p = 4
		goto a
	}
	goto a2
aY:
	a1 = d + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c2&32 != 0 {
		goto a3
	}
	a2 = a1
a4:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ak) < uint32(e) {
		goto a5
	}
	I = e
a6:
	if I != 0 {
		goto a7
	}
a8:
	if uint32(e) <= uint32(ak) {
		goto h
	}
	a3 = e - I
	if a3 == 0 {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, c5+I, int32(0), a3)
h:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + c6
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	goto b
a3:
	c3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = c3
	goto a4
a5:
	I = ak
	goto a6
a7:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, c4, a2, I)
	goto a8
D:
	u = al
	goto E
F:
	if u != 0 {
		f = d
		z = J
		N = t
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[31]))
	if c9 == t {
		f = d
		z = J
		N = t
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[32]))
	a5 = base.B2i32(a4 == t)
	if a4 == t {
		f = d
		z = J
		N = a5
		goto c
	}
	da = *(*int32)(unsafe.Add(a, _consts[33]))
	W = da
	X = a5
	goto G
H:
	a6 = 0
	dc = m.G1
	if dc == 2 {
		goto a9
	}
	Y = W
	a8 = a6
ba:
	dj = m.G1
	if dj == 2 {
		goto bb
	}
	a9 = a6
bc:
	dq = m.G1
	if dq == 0 {
		goto bd
	}
	K = a8
be:
	ds = m.G1
	if ds == 0 {
		goto bf
	}
	ao = Y
bg:
	dv = m.G1
	bd = 0
	if base.B2i32(dv == bd)|base.B2i32(a9 == bd) != 0 {
		goto bh
	}
bi:
	dx = m.G1
	if dx == 0 {
		goto bj
	}
	ap = ao
i:
	dy = m.G1
	if dy == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dI = m.G1
	if dI == 1 {
		k = d
		l = W
		n = X
		o = u
		p = 5
		goto a
	}
	Z = bf
	goto I
a9:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	di = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Y = dh
	a8 = di
	goto ba
bl:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ao
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = K
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	bf = 0
	goto j
bb:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a9 = dp
	goto bc
bd:
	dr = m.G0
	ba = dr - 16
	m.G0 = ba
	K = ba
	goto be
bf:
	if Y == 0 {
		goto bm
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y+68)))
	am = dt & 16777215
	bb = base.B2i32(255 < uint32(am))
	if bb == 0 {
		goto bn
	}
	bc = bb
bo:
	*(*int32)(unsafe.Add(a, uint32(K))) = am
	ao = bc
	goto bg
bm:
	ap = 2
	goto i
bn:
	du = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	an = Fn4056(m, du, am)
	a = m.M
	b = m.StepsLeft
	if an != 2 {
		ap = an
		goto i
	}
	bc = an
	goto bo
bh:
	m.StepsLeft = b - 1
	Fn5129(m, 25184161, K)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto bl
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.G0 = K + 16
	bf = ap
	goto j
J:
	aa = 0
	bg = 2
	dK = m.G1
	if dK == bg {
		goto bp
	}
	L = d
	aq = Z
	ab = aa
	ar = bg
	bh = aa
	bi = aa
bq:
	dV = m.G1
	if dV == 2 {
		goto br
	}
	as = aa
bs:
	d2 = m.G1
	if d2 == 0 {
		goto bt
	}
	ac = aq
	ad = bh
	at = bi
bu:
	d4 = m.G1
	bj = 0
	if base.B2i32(d4 == bj)|base.B2i32(as == bj) != 0 {
		goto bv
	}
	au = ac
bw:
	d7 = m.G1
	if d7 == 0 {
		goto bx
	}
	av = ab
by:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(as == 1) != 0 {
		goto bz
	}
	bm = L
bA:
	ec = m.G1
	if ec == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	em = m.G1
	if em == 1 {
		k = d
		l = Z
		n = X
		o = u
		p = 6
		goto a
	}
	aw = bq
	goto K
bp:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 24
	dO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	L = dP
	aq = dU
	ab = dQ
	ar = dR
	bh = dS
	bi = dT
	goto bq
l:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bp
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = at
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	bq = 0
	goto k
br:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	as = d1
	goto bs
bt:
	d3 = m.G0
	x = d3 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = L
	ac = x + 12
	ad = x
	at = x + 8
	goto bu
bv:
	bk = 1
	m.StepsLeft = b - 1
	d5 = Fn10563(m, bk, ac, at, ab, ar)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bk {
		bn = ac
		bo = ab
		bp = 0
		goto l
	}
	au = d5
	goto bw
bx:
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	av = d8
	goto by
bz:
	m.StepsLeft = b - 1
	ea = Fn10564(m, av, L, au)
	a = m.M
	b = m.StepsLeft
	bl = 1
	eb = m.G1
	if eb == bl {
		bn = au
		bo = av
		bp = bl
		goto l
	}
	bm = ea
	goto bA
bB:
	m.G0 = ad + 16
	bq = bm
	goto k
L:
	eo = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	br = eo
	goto M
N:
	m.StepsLeft = b - 1
	Fn2101(m, c, z)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		k = f
		l = z
		n = N
		o = u
		p = 7
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	es = *(*int32)(unsafe.Add(a, uint32(c)+68))
	i = bs
	O = base.B2i32(uint32(bs) <= uint32(es))
	goto Q
R:
	bt = et
	goto S
T:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 8) != 0 {
		goto bC
	}
bD:
	ew = m.G1
	if ew == 0 {
		goto b
	}
	goto U
bC:
	m.StepsLeft = b - 1
	Fn2008(m, c, f)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		k = f
		l = i
		n = O
		o = u
		p = 8
		goto a
	}
	goto bD
V:
	bu = O
	goto W
X:
	bv = ex
	goto Y
Z:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 9) != 0 {
		goto bE
	}
bF:
	goto aa
bE:
	bw = 1
	m.StepsLeft = b - 1
	Fn2010(m, c, 0, i, bw)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bw {
		k = f
		l = i
		n = O
		o = u
		p = 9
		goto a
	}
	goto bF
ab:
	bx = f + 16
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eE&32 != 0 {
		goto bG
	}
	by = bx
bH:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ax) < uint32(i) {
		goto bI
	}
	P = i
bJ:
	if P != 0 {
		goto bK
	}
bL:
	if uint32(i) <= uint32(ax) {
		goto m
	}
	bz = i - P
	if bz == 0 {
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, eH+P, int32(0), bz)
m:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + eI
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	goto b
bG:
	eF = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = eF
	goto bH
bI:
	P = ax
	goto bJ
bK:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, eG, by, P)
	goto bL
ac:
	m.G0 = q + 16
	goto ad
}
func Fn2388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bj, bk, bl, bm, bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, p, X, Y, Z, as, at, au, av, aw, ax, ay, bz, bA, bB int32
	var bC, bD, bE, bF, q, bG, bH, az, bI, bJ, aA, aa, r, h, bK, bL int32
	var ab, u, bM, aB, bN, aC, aD, aE, ac, I, J, K, aF, aG, aH, bO int32
	var aI, aJ, bP, bQ, bR, bS, bT, ad, ae, L, bU, bV, v, N, w, bW int32
	var aK, aL, bX, bY, O, bZ, af, b0, b1, e, P, f, b2, aM, aN, b3 int32
	var aO, aP, ag, b4, b5, aQ, b6, ah, b7, ai, b8, aR, b9, aS, x, y int32
	var ca, aT, cb, cc, cd, aj, ce, ak, cf, cg, ch, aU, z, Q, ci, cj int32
	var aV, al, aW, aX, ck, cl, R, S, cm, aY, cn, aZ, co, cp, a0, a1 int32
	var a2, a3, a4, a5, s, i, t, cq, l, cr, cs, a6, a7, A, ct, cu int32
	var am, an, cv, cw, n, T, cx, cy, ao, cz, B, C, D, E, cA, cB int32
	var cC, cD, cE, cF, d, cG, cH, cI int32
	var F, cJ, cK, cL, cM, cN, a8, a9, ba, bb, bc, ap, bd, be, bf, G int64
	var aq, U, o, bg, bh, g, cO, V, bi, j, W, ar, H int64
	k = 0
	F = 0
	bj = m.G1
	if bj == 2 {
		goto g
	}
	p = l0
	X = l1
	Y = l2
	Z = l3
	as = k
	at = k
	au = k
	av = k
	a8 = F
	aw = k
	a9 = F
	ax = k
	ay = k
	ba = F
	bb = F
	bc = F
h:
	bz = m.G1
	if bz == 2 {
		goto i
	}
	q = k
j:
	bG = m.G1
	if bG == 0 {
		goto k
	}
	aa = as
	r = at
	h = av
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	aC = X
	aD = aa
	aE = au
	bf = a8
	ac = aw
	G = a9
	I = ax
	J = ay
	aq = ba
	U = bc
n:
	K = aC
	aF = aD
	aG = r
	aH = aE
	o = bf
	bg = bb
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto p
	}
	ad = aF
	ae = aG
	L = aH
	g = bg
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	v = ad
	N = ae
	w = L
s:
	bW = m.G1
	aK = 0
	if base.B2i32(bW == aK)|base.B2i32(q == aK) != 0 {
		goto t
	}
	O = N
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	e = v
	P = O
	f = w
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	ag = P
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
	ah = ag
A:
	b7 = m.G1
	if b7 == 0 {
		z = ah
		Q = f
		goto d
	}
	ai = ah
e:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	x = ai
	y = f
C:
	ca = m.G1
	if x != 0 {
		goto D
	}
	aT = 1
E:
	if aT != 0 {
		goto F
	}
	ak = x
G:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(q == 3) != 0 {
		goto H
	}
	aU = ak
I:
	z = aU
	Q = y
d:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	aV = e
K:
	al = aV
	aW = z
	aX = Q
L:
	ck = m.G1
	if ck == 0 {
		goto M
	}
	a3 = al
	a4 = aW
	a5 = aX
	bi = g
N:
	s = a3
	i = a4
	t = a5
	j = bi
a:
	cq = m.G1
	if cq == 0 {
		goto O
	}
	am = s
	an = t
P:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(q == 4) != 0 {
		goto Q
	}
R:
	n = i
	T = an
	W = j
c:
	cx = m.G1
	if cx == 0 {
		goto S
	}
T:
	ao = n
f:
	cz = m.G1
	if cz == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 84
	bn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cK = *(*int64)(unsafe.Add(a, uint32(c)+44))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cL = *(*int64)(unsafe.Add(a, uint32(c)+60))
	cM = *(*int64)(unsafe.Add(a, uint32(c)+68))
	cN = *(*int64)(unsafe.Add(a, uint32(c)+76))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = bo
	X = by
	Y = bp
	Z = bq
	as = br
	at = bs
	au = bt
	av = bu
	a8 = cJ
	aw = bv
	a9 = cK
	ax = bw
	ay = bx
	ba = cL
	bb = cM
	bc = cN
	goto h
b:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = E
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = U
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 84
	m.StepsLeft = b
	return 0
i:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	q = bF
	goto j
k:
	bH = m.G0
	az = bH - 16
	m.G0 = az
	bI = *(*int32)(unsafe.Add(a, uint32(p)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)+36))
	aa = base.B2i32(0 < aA)
	r = aA
	h = az
	goto l
m:
	if aa == 0 {
		goto V
	}
	bL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ab)+36))
	bM = base.B2i32(r < u)
	if r < u {
		goto W
	}
	aB = u
X:
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	ap = base.I64_extend_i32_s(r)
	bd = ap * base.I64_extend_i32_u(X)
	be = bd - ap
	aC = base.I32_wrap_i64(be)
	aD = ab
	aE = bM
	bf = be
	ac = u
	G = base.I64_extend_i32_s(u)
	I = aB
	J = bN
	aq = ap
	U = bd
	goto n
V:
	ao = 0
	goto f
W:
	aB = r
	goto X
p:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aI
	bh = base.I64_div_s(o, G)
	aJ = base.I32_wrap_i64(bh)
	bP = *(*int32)(unsafe.Add(a, _consts[35]))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+36))
	bT = base.I32_div_u_s(bP, bS)
	ad = aJ
	ae = aI
	L = base.B2i32(aJ == bT)
	g = bh
	goto q
r:
	if L != 0 {
		n = ae
		T = L
		W = g
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(J)+220))
	v = ad + 1
	N = h + 12
	w = bV
	goto s
t:
	aL = 0
	m.StepsLeft = b - 1
	bX = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, v, N, aL)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		B = v
		C = N
		D = w
		H = g
		E = aL
		goto b
	}
	O = bX
	goto u
v:
	if O != 0 {
		s = v
		i = O
		t = w
		j = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+28)))
	e = af
	P = base.B2i32(b1&4 == 0)
	f = b0
	goto w
x:
	if P != 0 {
		ai = P
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b3 = base.B2i32(uint32(aM) < uint32(aN))
	if uint32(aM) < uint32(aN) {
		ai = b3
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aP = base.B2i32(aO == 0)
	if aO == 0 {
		al = e
		aW = aP
		aX = f
		goto L
	}
	ag = aP
	goto y
z:
	m.StepsLeft = b - 1
	b5 = Fn2393(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b6 = m.G1
	if b6 == aQ {
		B = e
		C = ag
		D = f
		H = g
		E = aQ
		goto b
	}
	ah = b5
	goto A
B:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if aR != 0 {
		s = e
		i = aR
		t = f
		j = g
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+156))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+168))
	x = base.B2i32(uint32(b9) <= uint32(aS))
	y = aS
	goto C
D:
	aT = ca
	goto E
F:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(q == 2) != 0 {
		goto Y
	}
	aj = x
Z:
	ce = m.G1
	if ce == 0 {
		z = aj
		Q = y
		goto d
	}
	ak = aj
	goto G
Y:
	m.StepsLeft = b - 1
	cc = Fn2394(m, e)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		B = e
		C = x
		D = y
		H = g
		E = 2
		goto b
	}
	aj = cc
	goto Z
H:
	m.StepsLeft = b - 1
	cg = Fn2395(m, e)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		B = e
		C = ak
		D = y
		H = g
		E = 3
		goto b
	}
	aU = cg
	goto I
J:
	if z != 0 {
		s = e
		i = z
		t = Q
		j = g
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = cj
	goto K
M:
	cO = base.I64_rem_s(o, aq)
	cl = *(*int32)(unsafe.Add(a, uint32(al)+4))
	V = G * g
	R = cl - base.I32_wrap_i64(V) + K
	if I != 0 {
		goto aa
	}
ab:
	S = 0
	cm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(S)
	if Z != 0 {
		s = R
		i = S
		t = aY
		j = V
		goto a
	}
	cn = base.B2i32(o != 0)
	if o != 0 {
		s = R
		i = S
		t = cn
		j = V
		goto a
	}
	aZ = R + 28
	co = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cp)+48))
	a1 = 16711935
	a2 = base.I32_rotr(a0&a1, int32(8)) | base.I32_rotr(a0, int32(24))&a1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a2
	a3 = a2
	a4 = S
	a5 = aZ
	bi = V
	goto N
aa:
	base.MemoryCopy(m, R, base.I32_wrap_i64(cO)+Y, I)
	goto ab
O:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cr = base.B2i32(l == 0)
	if l == 0 {
		n = i
		T = cr
		W = j
		goto c
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	a6 = 0
	a7 = base.B2i32(cs&32 == a6)
	if a7 != a6 {
		am = l
		an = a7
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(A)+144))
	*(*int32)(unsafe.Add(a, uint32(A)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(A)+128))
	*(*int32)(unsafe.Add(a, uint32(A)+128)) = cu - 1
	n = i
	T = A
	W = j
	goto c
Q:
	m.StepsLeft = b - 1
	Fn2355(m, am)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		B = am
		C = i
		D = an
		H = j
		E = 4
		goto b
	}
	goto R
S:
	if n != 0 {
		ao = n
		goto f
	}
	ar = o + G
	cy = base.B2i32(ar < U)
	if ar < U {
		K = K + ac
		aF = cy
		aG = n
		aH = T
		o = ar
		bg = W
		goto o
	}
	goto T
U:
	m.G0 = h + 16
	m.StepsLeft = b
	return ao
}
func Fn2792(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, a9, ba, bb, bc, bd, e, be, bf, bg, bh, bi, bj, bk, bl, b int32
	var d, ad, at, N, O, au, i, bm, bn, bo, bp, bq, br, bs, f, bt int32
	var bu, av, bv, y, r, bw, bx, z, by, bz, P, bA, aw, bB, bC, Q int32
	var R, bD, ax, ay, bE, bF, S, bG, bH, az, A, aA, bI, aB, bJ, aC int32
	var ae, af, bK, bL, aD, bM, T, B, s, t, bN, bO, aE, bP, u, bQ int32
	var aF, aG, ag, bR, bS, bT, aH, v, ah, bU, aI, ai, C, D, aj, bV int32
	var aJ, ak, w, bW, bX, bY, U, bZ, aK, b0, b1, V, E, b2, b3, b4 int32
	var W, b5, b6, aL, aM, aN, b7, b8, aO, X, b9, ca, cb, cc, F, G int32
	var H, I, cd, ce, cf, J, cg, aP, ch, Y, ci, aQ, aR, K, Z, aa int32
	var cj, ck, L, cl, cm, ab, cn, aS, co, cp, aT, aU, cq, aV, aW, cr int32
	var aX, al, am, cs, aY, aZ, a0, a1, a2, ct, a3, an, a4, a5, ac, a6 int32
	var cu, a7, a8, ao, ap, aq, cv, cw, ar, cx, cy, as, cz, cA, cB, cC int32
	var cD, cE, cF, x, cG, j, k, l, n, o, p, q, cH, cI, cJ, cK int32
	var cL, cM, g, cN, cO, cP int32
	_ = cA
	h = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	b = l0
	d = l1
	ad = h
	at = h
	N = h
	O = h
	au = h
	i = h
j:
	bm = m.G1
	if bm == 2 {
		goto k
	}
	f = h
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	y = at
	r = au
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	z = ad
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	P = y
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	Q = z
	R = P
t:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(f == ax) != 0 {
		goto u
	}
	S = Q
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
	az = S
x:
	A = az
	aA = R
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	aC = aA
A:
	ae = A
	af = aC
d:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	T = ae
	B = af
	s = N
	t = O
C:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	u = T
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	ag = B
G:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aH = u
I:
	v = aH
	ah = ag
e:
	bU = m.G1
	if bU == 0 {
		goto J
	}
	ai = v
	C = ah
	D = s
	aj = t
f:
	bV = m.G1
	if bV == 0 {
		goto K
	}
	ak = ai
	w = aj
L:
	bW = m.G1
	if bW == 0 {
		goto M
	}
	U = ak
N:
	bZ = m.G1
	if bZ == 0 {
		goto O
	}
	V = U
	E = C
P:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	W = V
R:
	b5 = m.G1
	if b5 == 0 {
		goto S
	}
	aL = E
T:
	aM = W
	aN = aL
U:
	b7 = m.G1
	if b7 == 0 {
		goto V
	}
W:
	aO = aM
	X = aN
X:
	b9 = m.G1
	if b9 == 0 {
		goto Y
	}
	F = aO
	G = D
	H = w
	I = i
Z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	J = X
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
	Y = d
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
	K = Y
	Z = F
	aa = G
af:
	cj = m.G1
	if cj == 0 {
		goto ag
	}
	L = aa
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	ab = K
aj:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 5) != 0 {
		goto ak
	}
	aT = ab
al:
	aU = aT
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	aX = aU
ao:
	al = aX
	am = L
g:
	cs = m.G1
	if cs == 0 {
		goto ap
	}
	aZ = al
aq:
	a0 = aZ
	a1 = Z
	a2 = am
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	a3 = a0
	an = a1
	a4 = J
	a5 = a2
	ac = H
	a6 = I
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	ao = a3
	ap = a4
	aq = a5
av:
	cv = m.G1
	if cv == 0 {
		goto aw
	}
	ar = aq
ax:
	cx = m.G1
	if cx == 0 {
		goto ay
	}
	as = ao
az:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 6) != 0 {
		goto aA
	}
h:
	cC = m.G1
	if cC == 0 {
		goto aB
	}
c:
	cE = m.G1
	if cE == 0 {
		goto aC
	}
aD:
	x = an
b:
	cG = m.G1
	if cG == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = be
	d = bl
	ad = bf
	at = bg
	N = bh
	O = bi
	au = bj
	i = bk
	goto j
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = q
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = p
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 32
	m.StepsLeft = c
	return 0
k:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	f = bs
	goto l
m:
	bu = m.G0
	av = bu - 16
	m.G0 = av
	bv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	y = bv
	r = av
	goto n
o:
	if y != 0 {
		ai = ad
		C = y
		D = N
		aj = O
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	z = bx
	goto p
q:
	switch z {
	case 0, 5:
	default:
		ae = z
		af = y
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	P = bz
	goto r
s:
	if P != 0 {
		A = z
		aA = P
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	Q = aw
	R = bC
	goto t
u:
	ay = 1
	m.StepsLeft = c - 1
	bE = m.T0[R].(func(*base.Module, int32, int32) int32)(m, Q, ay)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == ay {
		j = d
		k = Q
		l = R
		n = N
		o = O
		p = i
		q = 0
		goto a
	}
	S = bE
	goto v
w:
	if S != 0 {
		x = S
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	az = bH
	goto x
z:
	aB = base.B2i32(A&255 == 5)
	if A&255 == 5 {
		ae = A
		af = aB
		goto d
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bJ)
	aC = aB
	goto A
B:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	T = aD
	B = bM
	s = r + 12
	t = bL
	goto C
D:
	m.StepsLeft = c - 1
	bO = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, t, 0, s)
	a = m.M
	c = m.StepsLeft
	aE = 1
	bP = m.G1
	if bP == aE {
		j = d
		k = T
		l = B
		n = s
		o = t
		p = i
		q = aE
		goto a
	}
	u = bO
	goto E
F:
	if u != 0 {
		v = u
		ah = B
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = base.B2i32(aF == 0)
	if aF == 0 {
		v = u
		ah = aG
		goto e
	}
	ag = aG
	goto G
H:
	m.StepsLeft = c - 1
	bS = Fn2692(m, b)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		j = d
		k = u
		l = ag
		n = s
		o = t
		p = i
		q = 2
		goto a
	}
	aH = bS
	goto I
J:
	if v != 0 {
		x = v
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aI != 0 {
		ai = v
		C = aI
		D = s
		aj = t
		goto f
	}
	x = 0
	goto b
K:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ak = base.B2i32(uint32(aJ) < 4)
	w = aJ
	goto L
M:
	if ak == 0 {
		goto aF
	}
aG:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	U = bY
	goto N
aF:
	bX = base.B2i32(w != 5)
	if w != 5 {
		aO = bX
		X = C
		goto X
	}
	goto aG
O:
	if U != 0 {
		aM = U
		aN = C
		goto U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+28))
	V = aK
	E = b1
	goto P
Q:
	m.StepsLeft = c - 1
	b3 = m.T0[E].(func(*base.Module, int32, int32) int32)(m, V, 4)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		j = d
		k = V
		l = E
		n = D
		o = w
		p = i
		q = 3
		goto a
	}
	W = b3
	goto R
S:
	if W != 0 {
		a3 = d
		an = W
		a4 = E
		a5 = D
		ac = w
		a6 = i
		goto at
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aL = b6
	goto T
V:
	b8 = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(b8)
	goto W
Y:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+224))
	F = 0
	G = cc
	H = cb
	I = ca
	goto Z
aa:
	m.StepsLeft = c - 1
	ce = Fn2768(m, X, d, I, H, G)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = d
		k = F
		l = X
		n = G
		o = H
		p = I
		q = 4
		goto a
	}
	J = ce
	goto ab
ac:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aP
	if J == aP {
		x = F
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Y = ch
	goto ad
ae:
	if Y != 0 {
		a0 = Y
		a1 = F
		a2 = G
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	K = aR
	Z = aQ
	aa = base.B2i32(aR == 0)
	goto af
ag:
	if aa != 0 {
		al = K
		am = aa
		goto g
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	L = ck
	goto ah
ai:
	if L != 0 {
		aU = K
		goto am
	}
	cm = *(*int32)(unsafe.Add(a, uint32(K)+32))
	ab = cm
	goto aj
ak:
	aS = 1
	m.StepsLeft = c - 1
	co = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, Z, aS)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == aS {
		j = ab
		k = Z
		l = J
		n = L
		o = H
		p = I
		q = 5
		goto a
	}
	aT = co
	goto al
an:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	aW = base.B2i32(aV == 5)
	if aV == 5 {
		al = aW
		am = L
		goto g
	}
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(cr)
	aX = aW
	goto ao
ap:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aY)
	aZ = aY
	goto aq
as:
	x = J
	goto b
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ao = a8
	ap = a7
	aq = base.B2i32(a8 == 0)
	goto av
aw:
	if aq != 0 {
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ar = cw
	goto ax
ay:
	if ar != 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	as = cy
	goto az
aA:
	m.StepsLeft = c - 1
	cA = m.T0[as].(func(*base.Module, int32, int32) int32)(m, ap, ac)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = as
		k = an
		l = ap
		n = ar
		o = ac
		p = a6
		q = 6
		goto a
	}
	goto h
aB:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if cD == 5 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(ac)
	goto c
aC:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(cF)
	goto aD
aE:
	m.G0 = r + 16
	m.StepsLeft = c
	return x
}
func Fn3072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aQ, aR, aS, aT, aU, h, aV, aW, aX, aY, aZ, a0, a1, k, d int32
	var e, E, ao, F, f, a2, a3, a4, a5, a6, a7, a8, i, a9, ba, A int32
	var ap, bb, aq, bc, bd, W, be, G, bf, bg, H, bh, bi, I, bj, bk int32
	var ar, bl, w, bm, bn, bo, bp, J, bq, br, bs, g, bt, bu, bv, K int32
	var bw, bx, by, X, bz, bA, bB, Y, bC, bD, bE, x, as, at, au, Z int32
	var bF, bG, L, bH, bI, bJ, av, aa, N, bK, aw, O, P, bL, bM, Q int32
	var ax, bN, ay, bO, bP, y, R, c, S, bQ, bR, az, aA, aB, ab, ac int32
	var ad, bS, bT, aC, ae, aD, af, aE, aF, aG, bU, aH, aI, B, ag, bV int32
	var bW, bX, l, bY, aJ, aK, ah, aL, bZ, b0, aM, aN, n, o, p, q int32
	var r, s, b1, b2, b3, b4, b5, b6, j, b7, b8, b9 int32
	var ca, z, ai, aj, t, ak, T, u, al, am, U, V, C, aO, aP, an int64
	var v int64
	_, _ = bA, bD
	D = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	k = l0
	d = l1
	e = l2
	E = l3
	ao = D
	F = D
	z = 0
	f = D
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	i = D
i:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto j
	}
	A = base.B2i32(k == 0)
k:
	if A != 0 {
		goto l
	}
	ap = 1
m:
	if ap != 0 {
		goto n
	}
	G = F
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	H = A
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	I = H
s:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	w = I
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	J = G
	u = z
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	g = J
y:
	bt = m.G1
	if bt == 0 {
		goto z
	}
	K = w
A:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	X = K
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	au = X
	Z = g
	al = u
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	L = au
G:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	av = Z
I:
	aa = L
	N = av
	am = al
J:
	bK = m.G1
	if N != 0 {
		goto K
	}
	aw = 1
L:
	if aw == 0 {
		y = e
		R = aa
		c = N
		V = am
		S = f
		goto b
	}
	O = aa
	P = N
	U = am
d:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto M
	}
	Q = base.B2i32(d == 0)
N:
	if Q != 0 {
		goto O
	}
	ax = 1
P:
	if ax != 0 {
		goto Q
	}
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	y = Q
	R = O
	c = P
	V = U
	S = f
b:
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
	aH = d
	aI = y
	B = R
	an = V
	ag = S
U:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
	l = k
W:
	bY = m.G1
	if bY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 36
	aU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ca = *(*int64)(unsafe.Add(a, uint32(h)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = aV
	d = a1
	e = aW
	E = aX
	ao = aY
	F = aZ
	z = ca
	f = a0
	goto g
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = s
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 36
	m.StepsLeft = b
	return 0
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i = a8
	goto i
j:
	A = ao
	goto k
l:
	ap = a9
	goto m
n:
	bb = m.G1
	aq = 0
	if base.B2i32(bb == aq)|base.B2i32(i == aq) != 0 {
		goto Y
	}
	W = F
Z:
	be = m.G1
	if be == 0 {
		aa = A
		N = W
		am = z
		goto J
	}
	G = W
	goto o
Y:
	m.StepsLeft = b - 1
	bc = Fn2318(m, k, 44)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		n = d
		o = e
		p = A
		q = F
		v = z
		r = f
		s = 0
		goto a
	}
	W = bc
	goto Z
p:
	bg = *(*int32)(unsafe.Add(a, _consts[37]))
	H = base.B2i32(bg == 0)
	goto q
r:
	if H != 0 {
		au = H
		Z = G
		al = z
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, _consts[38]))
	I = bi
	goto s
t:
	m.StepsLeft = b - 1
	bk = m.T0[I].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bl = m.G1
	if bl == ar {
		n = d
		o = e
		p = I
		q = G
		v = z
		r = f
		s = ar
		goto a
	}
	w = bk
	goto u
v:
	bn = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(bn) <= 43 {
		goto aa
	}
ab:
	ai = *(*int64)(unsafe.Add(a, _consts[40]))
	if ai <= 0 {
		T = ai
		goto c
	}
	aj = base.I64_extend_i32_s(w)
	t = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	if ai-aj <= t {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	T = t
c:
	bp = *(*int32)(unsafe.Add(a, _consts[43]))
	J = bp
	u = T
	goto w
aa:
	*(*int32)(unsafe.Add(a, _consts[39])) = 44
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	ak = *(*int64)(unsafe.Add(a, _consts[44]))
	if ak == 0 {
		T = t
		goto c
	}
	bo = base.B2i32(t < ak-aj)
	if t < ak-aj {
		T = t
		goto c
	}
	O = w
	P = bo
	U = t
	goto d
x:
	m.StepsLeft = b - 1
	br = m.T0[J].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		n = d
		o = e
		p = w
		q = J
		v = u
		r = f
		s = 2
		goto a
	}
	g = br
	goto y
z:
	bu = base.B2i32(g == 0)
	if g == 0 {
		O = bu
		P = g
		U = u
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, _consts[45]))
	K = bv
	goto A
B:
	m.StepsLeft = b - 1
	bx = m.T0[K].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		n = d
		o = e
		p = K
		q = g
		v = u
		r = f
		s = 3
		goto a
	}
	X = bx
	goto C
D:
	bA = 28492568
	bB = *(*int32)(unsafe.Add(a, _consts[41]))
	Y = bB + X
	*(*int32)(unsafe.Add(a, _consts[41])) = Y
	bC = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(bC) < uint32(Y) {
		goto ad
	}
ae:
	bD = 28492604
	bE = *(*int32)(unsafe.Add(a, _consts[47]))
	x = bE + 1
	*(*int32)(unsafe.Add(a, _consts[47])) = x
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	at = base.B2i32(uint32(x) <= uint32(as))
	if uint32(x) <= uint32(as) {
		y = e
		R = x
		c = g
		V = u
		S = at
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = x
	y = e
	R = x
	c = g
	V = u
	S = at
	goto b
ad:
	*(*int32)(unsafe.Add(a, _consts[46])) = Y
	goto ae
F:
	bG = *(*int32)(unsafe.Add(a, _consts[43]))
	L = bG
	goto G
H:
	m.StepsLeft = b - 1
	bI = m.T0[L].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		n = d
		o = e
		p = L
		q = Z
		v = al
		r = f
		s = 4
		goto a
	}
	av = bI
	goto I
K:
	aw = bK
	goto L
M:
	Q = e
	goto N
O:
	ax = bL
	goto P
Q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(i == 5) != 0 {
		goto af
	}
ag:
	goto R
af:
	ay = 1
	m.StepsLeft = b - 1
	Fn2883(m, k, d, ay)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == ay {
		n = d
		o = Q
		p = O
		q = P
		v = U
		r = f
		s = 5
		goto a
	}
	goto ag
S:
	m.StepsLeft = b
	return 0
T:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	bR = 2955
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bR)
	az = 1
	aA = E - y + az
	aB = y - az
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	ac = aA - ab
	ad = aB + ab
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[36]))))
	if bT&ab != 0 {
		aA = ac
		aB = ad
		goto ah
	}
	aC = 1
	ae = E - aC
	aD = ac + aC
	aO = base.I64_extend_i32_s(ac) + 2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aO - 1
	af = 1
	aE = aD - af
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aG = ae - af
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[36]))))
	if bU&af != 0 {
		ae = aG
		aD = aE
		aO = aP
		goto ai
	}
	aH = aG
	aI = aF
	B = aE
	an = aP
	ag = ad
	goto U
V:
	m.StepsLeft = b - 1
	bW = Fn2318(m, k, an)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		n = aH
		o = aI
		p = B
		q = c
		v = an
		r = ag
		s = 6
		goto a
	}
	l = bW
	goto W
X:
	if l == 0 {
		goto e
	}
	if B != 0 {
		goto aj
	}
ak:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l+B))) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aK == aJ {
		goto e
	}
	ah = l
	aL = aK
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL&255)+uint32(_consts[36]))))
	if bZ&1 != 0 {
		goto am
	}
an:
	aM = ah + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if aN != 0 {
		ah = aM
		aL = aN
		goto al
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	m.StepsLeft = b
	return c
aj:
	base.MemoryCopy(m, l, ag, B)
	goto ak
am:
	b0 = 32
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(b0)
	goto an
}
func Fn3234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, a0, a1, j, r, W, X, Y, s, Z, aa, t, ab, a2, a3, ac int32
	var ad, ae, af, ag, ah, ai, k, a4, a5, u, v, w, aj, a6, a7, ak int32
	var al, x, a8, a9, am, g, y, e, an, z, ao, ap, ba, bb, aq, A int32
	var ar, as, B, C, D, E, at, bc, bd, au, av, c, d, aw, F, G int32
	var l, H, ax, ay, I, az, aA, aB, J, aC, be, bf, aD, aE, aF, aG int32
	var aH, aI, aJ, n, bg, bh, K, L, N, aK, bi, bj, aL, aM, O, aN int32
	var f, P, o, aO, aP, Q, aQ, h, bk, bl, bm, aR, bn, R, S, T int32
	var aS, bo, bp, aT, bq, aU, aV, br, bs, aW, p, q, aX, U, V, aY int32
	var aZ int64
	i = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int64)(unsafe.Add(a, uint32(a0)+32))
	if aZ&16384 == 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if a1 != 0 {
		goto b
	}
	if l2 == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if am == 0 {
		goto p
	}
	g = am
	y = i
	e = 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if an <= 0 {
		c = y
		d = e
		goto a
	}
	z = g + 36
	ao = an
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(l2+ap<<2)))
	if 0 <= ba {
		goto g
	}
	if l3 != 0 {
		goto s
	}
t:
	aq = ao - 1
	if aq != 0 {
		z = z + 8
		ao = aq
		goto r
	}
	c = y
	d = e
a:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aw != 0 {
		g = aw
		y = c
		e = d
		goto q
	}
	F = c
	G = d
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ax != 0 {
		goto v
	}
	J = i
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if aC != 0 {
		goto x
	}
	aE = l + 60
	aF = l - -64
y:
	aG = 28492964
	aH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aH == 0 {
		O = aG
		goto c
	}
	aI = aF
	aJ = aH
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if J != bg {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	K = bh
	L = H
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if N == aK {
		goto B
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[49]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[49]))))
	if bi != bj {
		goto h
	}
C:
	aL = 1
	K = K + aL
	L = L + aL
	goto A
i:
	m.StepsLeft = b
	return aY
b:
	aY = 0
	goto i
d:
	if U != 0 {
		aY = V
		goto i
	}
	goto b
o:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if W == 0 {
		goto D
	}
	X = W
	Y = 0
	s = r + 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = (Y + X&223) * -1640531535
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aa != 0 {
		X = aa
		Y = Z
		s = s + 1
		goto E
	}
	t = Z
F:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ab != 0 {
		goto G
	}
	ad = j + 60
	ae = j - -64
H:
	af = 28492964
	ag = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ag == 0 {
		x = af
		goto e
	}
	ah = ae
	ai = ag
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if t != a4 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = a5
	v = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == aj {
		goto K
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[49]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[49]))))
	if a6 != a7 {
		goto j
	}
L:
	ak = 1
	u = u + ak
	v = v + ak
	goto J
D:
	t = 0
	goto F
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+56))
	a3 = base.I32_rem_u_s(t, a2)
	ac = ab + a3<<3
	ad = ac
	ae = ac + 4
	goto H
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if a8 != 0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	U = base.B2i32(a9 != 0)
	V = 1
	goto d
N:
	x = af
	goto e
j:
	al = ai - 1
	if al != 0 {
		ah = k
		ai = al
		goto I
	}
	goto N
K:
	if w != 0 {
		goto L
	}
	x = k
	goto e
M:
	m.StepsLeft = b
	return 1
p:
	F = i
	G = 1
	goto u
O:
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar == 0 {
		goto P
	}
	B = 1
	if A == 0 {
		c = B
		d = e
		goto a
	}
	C = A
	D = ar
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if E == at {
		goto R
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[49]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[49]))))
	if bc != bd {
		c = B
		d = e
		goto a
	}
S:
	au = 1
	C = C + au
	D = D + au
	goto Q
g:
	goto O
s:
	bb = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if ap == bb {
		goto g
	}
	goto t
k:
	c = av
	d = 2
	goto a
P:
	as = 1
	if A == 0 {
		av = as
		goto k
	}
	c = as
	d = e
	goto a
R:
	if E != 0 {
		goto S
	}
	av = B
	goto k
v:
	ay = ax
	I = H + 1
	az = i
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = (az + ay&223) * -1640531535
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aB != 0 {
		ay = aB
		I = I + 1
		az = aA
		goto T
	}
	J = aA
	goto w
x:
	be = *(*int32)(unsafe.Add(a, uint32(l)+56))
	bf = base.I32_rem_u_s(J, be)
	aD = aC + bf<<3
	aE = aD
	aF = aD + 4
	goto y
c:
	aN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aN == 0 {
		U = F
		V = G
		goto d
	}
	f = aN
	P = F
	o = G
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aO <= 0 {
		p = P
		q = o
		goto l
	}
	aP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	Q = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < aP {
		goto W
	}
X:
	aV = Q + 1
	if aV != aO {
		Q = aV
		goto V
	}
	p = P
	q = o
l:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aX != 0 {
		f = aX
		P = p
		o = q
		goto U
	}
	U = p
	V = q
	goto d
Y:
	O = aG
	goto c
h:
	aM = aJ - 1
	if aM != 0 {
		aI = n
		aJ = aM
		goto z
	}
	goto Y
B:
	if N != 0 {
		goto C
	}
	O = n
	goto c
Z:
	if aZ&34359738368 != 0 {
		goto m
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if br == 0 {
		goto m
	}
	m.StepsLeft = b
	return 2
n:
	goto Z
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+Q<<3)+40))
	h = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2+h<<2)))
	if bk < 0 {
		goto ab
	}
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = bm + h*12
	if aQ != 0 {
		goto ad
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+10)))
	if bq&1 != 0 {
		goto n
	}
f:
	aU = h + 1
	if aU != aP {
		h = aU
		goto aa
	}
	goto X
ab:
	if l3 == 0 {
		goto f
	}
	bl = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if h != bl {
		goto f
	}
	goto ac
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(aR)))
	R = bn
	S = aQ
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T == aS {
		goto af
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[49]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[49]))))
	if bo != bp {
		goto f
	}
ag:
	aT = 1
	R = R + aT
	S = S + aT
	goto ae
af:
	if T != 0 {
		goto ag
	}
	goto n
m:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if bs == l1 {
		goto ah
	}
	aW = o
ai:
	p = 1
	q = aW
	goto l
ah:
	aW = 2
	goto ai
}
func Fn3236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bQ, bR, bS, bT, bU, d, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, g, B, F, ax, ay, aW, aX, aY, aZ, az, R, G int32
	var S, b8, b9, ca, cb, cc, cd, ce, j, cf, cg, a0, a1, aA, ch, aB int32
	var a2, a3, a4, a5, a6, a7, a8, aC, T, k, n, o, aD, ci, cj, a9 int32
	var aE, ck, cl, ba, cm, cn, bb, l, aa, co, cp, bc, cq, c, cr, ab int32
	var cs, bd, be, ac, bf, ad, C, U, e, H, ct, cu, ae, cv, af, cw int32
	var bg, ag, cx, aF, I, bh, bi, bj, bk, aG, bl, bm, bn, aH, bo, bp int32
	var cy, V, bq, br, W, D, cz, bs, cA, cB, cC, aI, cD, aJ, cE, cF int32
	var cG, bt, J, cH, bu, bv, aK, ah, ai, cI, bw, bx, aj, aL, h, cJ int32
	var cK, ak, cL, al, cM, by, am, cN, aM, K, bz, bA, bB, bC, aN, bD int32
	var bE, bF, aO, bG, bH, cO, X, aP, bI, aQ, L, cP, cQ, cR, N, cS int32
	var bJ, aR, an, aS, cT, bK, bL, aT, ao, ap, aq, ar, as, at, cU, Y int32
	var cV, cW, O, cX, cY, au, cZ, c0, c1, aU, c2, c3, bM, bN, c4, bO int32
	var c5, c6, p, q, r, s, t, u, v, w, x, y, z, c7, c8, c9 int32
	var da, db, dc, f, dd, de, df int32
	var dg, P, Q, E, av, Z, aV, aw, bP, A int64
	i = 0
	bQ = m.G1
	if bQ == 2 {
		goto h
	}
	g = l0
	B = l1
	F = l2
	ax = l3
	ay = i
	aW = i
	aX = i
	aY = i
	aZ = i
	P = 0
	az = i
	R = i
	G = i
	S = i
i:
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	j = i
k:
	cf = m.G1
	if cf == 0 {
		goto l
	}
	aC = ay
	T = aW
	k = aX
	n = aY
	o = aZ
	aD = az
m:
	ci = m.G1
	if ci|F == 0 {
		goto n
	}
	cj = m.G1
	a9 = 0
	if base.B2i32(cj == a9)|base.B2i32(j == a9) != 0 {
		goto o
	}
	ba = aD
p:
	cm = m.G1
	if cm != 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = cn
r:
	l = ba
	aa = bb
s:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	c = aa
u:
	cr = m.G1
	if cr != 0 {
		goto v
	}
	ab = base.B2i32(c == 0)
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	ad = B
	C = ab
	U = T
	e = R
	H = S
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	W = ad
	E = P
	D = G
A:
	cz = m.G1
	if W != 0 {
		goto B
	}
	bs = 1
C:
	if bs != 0 {
		goto D
	}
	aJ = W
E:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	bt = aJ
G:
	J = bt
H:
	cH = m.G1
	if cH == 0 {
		goto I
	}
	bv = U
J:
	aK = J
	ah = bv
	av = E
	ai = D
f:
	cI = m.G1
	if cI == 0 {
		goto K
	}
	aj = aK
	aL = ah
	h = n
L:
	cJ = m.G1
	if cJ == 0 {
		goto M
	}
	aQ = aj
	L = aL
	Z = av
N:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(j == 4) != 0 {
		goto O
	}
	N = aQ
P:
	cS = m.G1
	if cS == 0 {
		goto Q
	}
	bJ = C
R:
	aR = N
	an = bJ
	aS = L
	aV = Z
g:
	cT = m.G1
	if cT == 0 {
		goto S
	}
	bL = aR
T:
	aT = bL
	ao = an
	ap = aS
	aq = h
	aw = aV
	ar = e
	as = ai
	at = H
U:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
	O = c
W:
	cX = m.G1
	if cX == 0 {
		goto X
	}
	au = aT
Y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 6) != 0 {
		goto Z
	}
	aU = g
aa:
	c2 = m.G1
	c3 = m.G1
	if c3 != 0 {
		goto ab
	}
	bM = base.B2i32(O == 0)
ac:
	if bM != 0 {
		goto ad
	}
	bN = 1
ae:
	if bN != 0 {
		goto af
	}
ag:
	c6 = m.G1
	if c6 == 0 {
		goto ah
	}
ai:
	m.StepsLeft = b
	return
h:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 60
	bU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dg = *(*int64)(unsafe.Add(a, uint32(d)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bV
	B = b7
	F = bW
	ax = bX
	ay = bY
	aW = bZ
	aX = b0
	aY = b1
	aZ = b2
	P = dg
	az = b3
	R = b4
	G = b5
	S = b6
	goto i
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = z
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = y
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 60
	m.StepsLeft = b
	return
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	j = ce
	goto k
l:
	cg = m.G0
	a0 = cg - 32
	m.G0 = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if aA == 0 {
		goto aj
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	aB = ch + 12
	a2 = -1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = a2 + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	a5 = aB + 16
	if aA != a4 {
		aB = a5
		a2 = a3
		goto ak
	}
	a6 = a5
	a7 = a3
	a8 = a4
al:
	aC = a6
	T = aA
	k = a1
	n = a7
	o = a0
	aD = a8
	goto m
aj:
	a6 = ay
	a7 = -32768
	a8 = az
	goto al
n:
	l = 0
	aa = k
	goto s
o:
	aE = 0
	m.StepsLeft = b - 1
	ck = Fn3121(m, k, F, aE, aE)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		p = g
		q = B
		r = F
		s = aC
		t = T
		u = n
		A = P
		v = aD
		w = R
		x = G
		y = S
		z = aE
		goto a
	}
	ba = ck
	goto p
q:
	bb = aC
	goto r
t:
	m.StepsLeft = b - 1
	cp = Fn2318(m, aa, 56)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cq = m.G1
	if cq == bc {
		p = g
		q = B
		r = F
		s = aa
		t = T
		u = n
		A = P
		v = l
		w = R
		x = G
		y = S
		z = bc
		goto a
	}
	c = cp
	goto u
v:
	ab = F
	goto w
x:
	if ab != 0 {
		aT = B
		ao = ab
		ap = T
		aq = n
		aw = P
		ar = R
		as = G
		at = S
		goto U
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c+48))) = Q
	bd = c + 24
	*(*int64)(unsafe.Add(a, uint32(bd))) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c+40))) = Q
	*(*int64)(unsafe.Add(a, uint32(c+32))) = Q
	*(*int64)(unsafe.Add(a, uint32(c+16))) = Q
	be = c + 8
	*(*int64)(unsafe.Add(a, uint32(be))) = Q
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c+52))) = ac
	*(*int32)(unsafe.Add(a, uint32(bd))) = -1
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = base.B2i32(bf == ac)
	C = ac
	U = ac
	e = bf
	H = be
	goto y
z:
	if ad != 0 {
		aK = ad
		ah = U
		av = P
		ai = G
		goto f
	}
	if e&3 == 0 {
		I = e
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cu == 0 {
		goto am
	}
	ae = e + 1
	if ae&3 == 0 {
		I = ae
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cv == 0 {
		V = ae
		goto c
	}
	af = e + 2
	if af&3 == 0 {
		I = af
		goto b
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cw == 0 {
		V = af
		goto c
	}
	bg = 3
	ag = e + bg
	if ag&bg == 0 {
		I = ag
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cx == 0 {
		V = ag
		goto c
	}
	aF = e + 4
	if aF&3 != 0 {
		V = aF
		goto c
	}
	I = aF
b:
	bh = I - 5
	bi = I - 4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 4
	bk = bh + bj
	aG = bi + bj
	bl = *(*int32)(unsafe.Add(a, uint32(aG)))
	bm = -2139062144
	if (16843008-bl|bl)&bm == bm {
		bh = bk
		bi = aG
		goto an
	}
	bn = bk
	aH = aG
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 1
	bp = bn + bo
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cy != 0 {
		bn = bp
		aH = aH + bo
		goto ao
	}
	V = bp
c:
	bq = V - e
ap:
	br = bq + 1
	W = base.B2i32(k == 0)
	E = base.I64_extend_i32_u(br)
	D = br
	goto A
am:
	bq = 0
	goto ap
B:
	bs = cz
	goto C
D:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(j == 2) != 0 {
		goto aq
	}
	aI = W
ar:
	cD = m.G1
	if cD == 0 {
		J = aI
		goto H
	}
	aJ = aI
	goto E
aq:
	m.StepsLeft = b - 1
	cB = Fn2318(m, k, E)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		p = g
		q = W
		r = C
		s = c
		t = U
		u = n
		A = E
		v = l
		w = e
		x = D
		y = H
		z = 2
		goto a
	}
	aI = cB
	goto ar
F:
	m.StepsLeft = b - 1
	cF = Fn2302(m, E)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = g
		q = aJ
		r = C
		s = c
		t = U
		u = n
		A = E
		v = l
		w = e
		x = D
		y = H
		z = 3
		goto a
	}
	bt = cF
	goto G
I:
	bu = 0
	if J == bu {
		aK = J
		ah = bu
		av = E
		ai = D
		goto f
	}
	if D != 0 {
		goto as
	}
at:
	bv = J
	goto J
as:
	base.MemoryCopy(m, J, e, D)
	goto at
K:
	*(*int32)(unsafe.Add(a, uint32(H))) = ah
	bw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+n<<4)))
	aj = base.B2i32(bx == 0)
	aL = bw
	h = bx
	goto L
M:
	if aj != 0 {
		aR = aj
		an = C
		aS = aL
		aV = av
		goto g
	}
	if h&3 == 0 {
		K = h
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cK == 0 {
		goto au
	}
	ak = h + 1
	if ak&3 == 0 {
		K = ak
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cL == 0 {
		X = ak
		goto e
	}
	al = h + 2
	if al&3 == 0 {
		K = al
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cM == 0 {
		X = al
		goto e
	}
	by = 3
	am = h + by
	if am&by == 0 {
		K = am
		goto d
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cN == 0 {
		X = am
		goto e
	}
	aM = h + 4
	if aM&3 != 0 {
		X = aM
		goto e
	}
	K = aM
d:
	bz = K - 5
	bA = K - 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 4
	bC = bz + bB
	aN = bA + bB
	bD = *(*int32)(unsafe.Add(a, uint32(aN)))
	bE = -2139062144
	if (16843008-bD|bD)&bE == bE {
		bz = bC
		bA = aN
		goto av
	}
	bF = bC
	aO = aN
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 1
	bH = bF + bG
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cO != 0 {
		bF = bH
		aO = aO + bG
		goto aw
	}
	X = bH
e:
	aP = X - h
ax:
	bI = aP + 1
	aQ = aP
	L = bI
	Z = base.I64_extend_i32_u(bI)
	goto N
au:
	aP = 0
	goto ax
O:
	m.StepsLeft = b - 1
	cQ = Fn2318(m, k, Z)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		p = g
		q = aQ
		r = C
		s = c
		t = L
		u = h
		A = Z
		v = l
		w = e
		x = ai
		y = H
		z = 4
		goto a
	}
	N = cQ
	goto P
Q:
	if N == 0 {
		aR = N
		an = C
		aS = L
		aV = Z
		goto g
	}
	if L != 0 {
		goto ay
	}
az:
	bJ = N
	goto R
ay:
	base.MemoryCopy(m, N, h, L)
	goto az
S:
	bK = c + 52
	*(*int32)(unsafe.Add(a, uint32(bK))) = an
	bL = bK
	goto T
V:
	Y = 0
	m.StepsLeft = b - 1
	cV = Fn3024(m, g, Y, c, l, Y, Y, Y, 131072, Y)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		p = g
		q = aT
		r = ao
		s = c
		t = ap
		u = aq
		A = aw
		v = l
		w = ar
		x = as
		y = at
		z = 5
		goto a
	}
	O = cV
	goto W
X:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ax
	cY = 10
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = bP
	au = o + 4
	goto Y
Z:
	m.StepsLeft = b - 1
	c0 = Fn3020(m, g, O, au)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		p = g
		q = au
		r = ao
		s = O
		t = ap
		u = aq
		A = aw
		v = l
		w = ar
		x = as
		y = at
		z = 6
		goto a
	}
	aU = c0
	goto aa
ab:
	bM = aU
	goto ac
ad:
	bN = c2
	goto ae
af:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(j == 7) != 0 {
		goto aA
	}
aB:
	goto ag
aA:
	bO = 1
	m.StepsLeft = b - 1
	Fn2883(m, k, O, bO)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == bO {
		p = aU
		q = au
		r = ao
		s = O
		t = ap
		u = aq
		A = aw
		v = l
		w = ar
		x = as
		y = at
		z = 7
		goto a
	}
	goto aB
ah:
	m.G0 = o + 32
	goto ai
}
func Fn3256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bd, be, bf, bg, bh, c, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, v, L, ad, au, w, N, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, bx, by, bz, bA, bB, bC, bD, x, bE, bF, aE int32
	var bG, bH, aF, bI, ae, y, f, z, O, bJ, P, bK, aG, af, aH, aI int32
	var aJ, n, A, k, i, aK, o, e, j, h, bL, ag, bM, bN, aL, bO int32
	var bP, Q, B, bQ, aM, aN, aO, bR, bS, l, bT, bU, bV, ah, aP, bW int32
	var R, C, p, bX, aQ, bY, bZ, aR, b0, ai, b1, S, b2, aS, q, aT int32
	var aU, aV, aj, b3, b4, b5, T, b6, b7, b8, aW, aX, b9, ak, D, r int32
	var ca, E, cb, cc, cd, al, ce, cf, aY, aZ, am, U, an, cg, a0, ch int32
	var a1, ci, a2, cj, a3, a4, V, ao, W, ck, a5, ap, cl, cm, s, F int32
	var t, u, cn, a6, co, cp, cq, cr, cs, a7, a8, a9, ba, aq, ar, as int32
	var at, ct, bb, G, H, I, J, K, cu, bc, cv, X, Y, Z, aa, ab int32
	var ac, cw, cx, cy, cz, cA, cB, d, cC, cD, cE int32
	g = 0
	bd = m.G1
	if bd == 2 {
		goto h
	}
	v = l0
	L = l1
	ad = l2
	au = l3
	w = l4
	N = l5
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
	aB = g
	aC = g
	aD = g
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	x = g
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	ae = L
	y = ay
	f = az
	z = aB
	O = aC
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	aH = ae
	aI = av
	aJ = aA
	n = O
o:
	A = aH
	k = au
	i = aI
	aK = aw
	o = ax
	e = y
	j = aJ
	h = aD
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL != 0 {
		goto q
	}
	ag = base.B2i32(w == 0)
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	Q = ag
	B = o
t:
	bQ = m.G1
	aM = 0
	if base.B2i32(bQ == aM)|base.B2i32(x == aM) != 0 {
		goto u
	}
	l = j
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	R = i
	C = Q
	p = B
x:
	bX = m.G1
	if C != 0 {
		goto y
	}
	aQ = 1
z:
	if aQ != 0 {
		goto A
	}
	S = R
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	aT = S
	aU = C
D:
	aV = aT
	aj = aU
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	T = aV
G:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	ak = T
	D = aj
	r = p
I:
	ca = m.G1
	if ca == 0 {
		goto J
	}
	E = ak
K:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(x == 2) != 0 {
		goto L
	}
M:
	cd = m.G1
	if cd == 0 {
		am = E
		U = D
		an = r
		goto d
	}
	al = E
N:
	ce = m.G1
	if ce == 0 {
		goto O
	}
	aZ = al
P:
	am = aZ
	U = D
	an = r
d:
	cg = m.G1
	if cg == 0 {
		goto Q
	}
	V = am
	ao = U
	W = an
R:
	ck = m.G1
	if ck == 0 {
		goto S
	}
	s = V
	F = ao
	t = W
	u = h
T:
	cn = m.G1
	if F != 0 {
		goto U
	}
	a6 = 1
V:
	if a6 != 0 {
		goto W
	}
X:
	cr = m.G1
	if cr == 0 {
		goto Y
	}
	a9 = s
	ba = F
Z:
	aq = a9
	ar = ba
	as = t
	at = u
e:
	ct = m.G1
	if ct != 0 {
		goto aa
	}
	bb = e
ab:
	G = bb
	H = ar
	I = as
	J = l
	K = at
a:
	cu = m.G1
	if cu == 0 {
		goto ac
	}
c:
	cv = m.G1
	if cv == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 60
	bh = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	br = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = bi
	L = bw
	ad = bj
	au = bk
	w = bl
	N = bm
	av = bn
	aw = bo
	ax = bp
	ay = bq
	az = br
	aA = bs
	aB = bt
	aC = bu
	aD = bv
	goto i
b:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ac
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ab
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 60
	m.StepsLeft = b
	return
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	x = bD
	goto k
l:
	bF = m.G0
	aE = bF - 16
	m.G0 = aE
	bG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aF = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+28)))
	ae = base.B2i32(bI&128 == aF)
	y = bG
	f = bH
	z = aE
	O = aF
	goto m
n:
	if ae != 0 {
		af = O
		goto f
	}
	if y == 0 {
		goto c
	}
	P = y
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(P)+55)))
	if bK&3 == 2 {
		goto ag
	}
	aG = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aG != 0 {
		P = aG
		goto af
	}
	af = O
f:
	if y == 0 {
		goto c
	}
	aH = w
	aI = 0
	aJ = -1
	n = af
	goto o
ag:
	af = P
	goto f
q:
	ag = aK
	goto r
s:
	if ag == 0 {
		goto ah
	}
	bO = base.B2i32(e == n)
	if e == n {
		G = i
		H = bO
		I = o
		J = j
		K = h
		goto a
	}
ai:
	bP = base.B2i32(k == N)
	if k == N {
		G = i
		H = bP
		I = o
		J = j
		K = h
		goto a
	}
	Q = z + 12
	B = 0
	goto t
ah:
	bN = base.B2i32(e == n)
	if e == n {
		G = i
		H = bN
		I = o
		J = j
		K = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if aL != 0 {
		goto ai
	}
	G = i
	H = aL
	I = o
	J = j
	K = h
	goto a
u:
	aN = 0
	aO = 1
	m.StepsLeft = b - 1
	bR = Fn3288(m, v, e, ad, aN, aO, Q, i, j)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aO {
		X = i
		Y = Q
		Z = B
		aa = j
		ab = h
		ac = aN
		goto b
	}
	l = bR
	goto v
w:
	if w == 0 {
		ah = B
		goto g
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+55)))
	if bU&2048 == 0 {
		ah = B
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	ah = bV
g:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+108))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+112))
	R = aP
	C = base.B2i32(aP < bW)
	p = ah
	goto x
y:
	aQ = bX
	goto z
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(x == 1) != 0 {
		goto aj
	}
	ai = R
ak:
	b1 = m.G1
	if b1 == 0 {
		aV = ai
		aj = C
		goto E
	}
	S = ai
	goto B
aj:
	m.StepsLeft = b - 1
	bZ = Fn2533(m, f, 142, k, l, p)
	a = m.M
	b = m.StepsLeft
	aR = 1
	b0 = m.G1
	if b0 == aR {
		X = R
		Y = C
		Z = p
		aa = l
		ab = h
		ac = aR
		goto b
	}
	ai = bZ
	goto ak
C:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = S + 1
	aS = *(*int32)(unsafe.Add(a, uint32(f)+104))
	q = aS + S*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q))) = 142
	aT = q
	aU = aS
	goto D
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+83)))
	T = b5
	goto G
H:
	if T != 0 {
		am = T
		U = aj
		an = p
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aW = b7 + b8*20
	aX = aW - 19
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ak = aX
	D = base.B2i32(b9 == 0)
	r = aW
	goto I
J:
	if D != 0 {
		al = ak
		goto N
	}
	E = r - 20
	goto K
L:
	m.StepsLeft = b - 1
	Fn2521(m, f, E, e, -6)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		X = E
		Y = D
		Z = r
		aa = l
		ab = h
		ac = 2
		goto b
	}
	goto M
O:
	cf = 250
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cf)
	aY = r - 4
	*(*int32)(unsafe.Add(a, uint32(aY))) = e
	aZ = aY
	goto P
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < a0 {
		goto al
	}
	a3 = U
am:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	V = base.B2i32(a4 == 0)
	ao = a3
	W = a4
	goto R
al:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+104))
	a1 = ch + a0*20 - 18
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(e)+55)))
	if ci&8 != 0 {
		goto an
	}
	a2 = 52
ao:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(e+a2))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(cj)
	a3 = a1
	goto am
an:
	a2 = 50
	goto ao
S:
	if V != 0 {
		aq = V
		ar = ao
		as = W
		at = h
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	cm = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	s = W ^ -1
	F = base.B2i32(0 <= cl+cm)
	t = ap
	u = a5
	goto T
U:
	a6 = cn
	goto V
W:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(x == 3) != 0 {
		goto ap
	}
aq:
	cq = m.G1
	if cq == 0 {
		aq = s
		ar = F
		as = t
		at = u
		goto e
	}
	goto X
ap:
	m.StepsLeft = b - 1
	Fn3286(m, t, u, s)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		X = s
		Y = F
		Z = t
		aa = l
		ab = u
		ac = 3
		goto b
	}
	goto aq
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(t)+72))
	a7 = cs + s<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+108))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	a9 = a8
	ba = a7
	goto Z
aa:
	bb = aq
	goto ab
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bc != 0 {
		A = A + 4
		k = k + 1
		i = G
		aK = H
		o = I
		e = bc
		j = J
		h = K
		goto p
	}
	goto c
ad:
	m.G0 = z + 16
	goto ae
}
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bw, bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, i, e, D, ag, aE, aF, aG, aH, aI, aJ, bL, bM, bN, bO, bP int32
	var bQ, bR, l, bS, bT, aK, ah, p, E, q, bU, ai, bV, aL, bW, r int32
	var aj, N, d, bX, aM, bY, bZ, c, b0, aN, aO, ak, al, b1, aP, F int32
	var O, G, aQ, aR, b2, aS, aT, aU, b3, aV, aW, P, aX, aY, aZ, am int32
	var b4, a0, a1, Q, b5, a2, a3, a4, a5, b6, b7, an, ao, ap, a6, b8 int32
	var b9, a7, a8, a9, ba, R, bb, ca, cb, aq, ar, as, bc, cc, cd, bd int32
	var be, S, T, at, au, g, ce, bf, bg, av, bh, bi, cf, U, V, aw int32
	var cg, bj, ch, ci, cj, ck, H, I, J, W, cl, cm, bk, cn, ax, co int32
	var X, Y, Z, aa, ay, cp, cq, cr, cs, bl, bm, bn, bo, ab, s, t int32
	var u, j, ct, cu, cv, cw, cx, cy, bp, bq, az, cz, cA, cB, aA, ac int32
	var K, ad, L, cC, cD, ae, cE, cF, af, cG, cH, cI, aB, cJ, cK, cL int32
	var cM, cN, br, bs, bt, bu, cO, cP, aC, cQ, cR, n, o, cS, v, w int32
	var x, y, z, A, B, C, cT, cU, cV, cW, cX, cY, h, cZ, c0, c1 int32
	var c2, bv, aD int64
	_, _ = cK, cM
	k = 0
	bw = m.G1
	if bw == 2 {
		goto i
	}
	i = l0
	e = l1
	D = l2
	ag = l3
	aE = k
	aF = k
	aG = k
	aH = k
	aI = k
	aJ = k
	bv = 0
j:
	bL = m.G1
	if bL == 2 {
		goto k
	}
	l = k
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	ah = aE
	p = aH
	E = aI
	q = aJ
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	r = D
	aj = ah
	N = aF
	d = aG
	aD = bv
p:
	bX = m.G1
	aM = 0
	if base.B2i32(bX == aM)|base.B2i32(l == aM) != 0 {
		goto q
	}
	c = aj
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	T = r
	at = N
	au = p
	g = q
t:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	H = e
	I = T
	J = at
	W = au
v:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	ax = i
x:
	co = m.G1
	if co == 0 {
		ab = ax
		s = H
		t = I
		u = J
		j = W
		goto c
	}
	X = ax
	Y = H
	Z = I
	aa = J
	ay = W
y:
	cp = m.G1
	if cp == 0 {
		goto z
	}
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	bn = X
	bo = ay
E:
	ab = bn
	s = Y
	t = Z
	u = aa
	j = bo
c:
	ct = m.G1
	if ct == 0 {
		goto F
	}
	az = ab
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	cB = m.G1
	if cB == 0 {
		n = j
		o = g
		goto a
	}
	aA = az
	ac = s
	K = t
	ad = u
	L = j
e:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	ae = aA
K:
	cE = m.G1
	if cE == 0 {
		goto L
	}
	af = ae
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
	aB = K
O:
	cJ = m.G1
	if cJ == 0 {
		goto P
	}
	bs = af
Q:
	bt = bs
	bu = aB
R:
	cO = m.G1
	if cO == 0 {
		goto S
	}
	aC = bt
T:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(l == 5) != 0 {
		goto U
	}
V:
	n = L
	o = g
a:
	cS = m.G1
	if cS == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 48
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	c2 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = bB
	e = bK
	D = bC
	ag = bD
	aE = bE
	aF = bF
	aG = bG
	aH = bH
	aI = bI
	aJ = bJ
	bv = c2
	goto j
b:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = C
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aD
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 48
	m.StepsLeft = b
	return 0
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	l = bR
	goto l
m:
	bT = m.G0
	aK = bT - 16
	m.G0 = aK
	ah = base.B2i32(D == 0)
	p = 7
	E = aK
	q = -1
	goto n
o:
	if ah != 0 {
		n = p
		o = q
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	bV = base.B2i32(ai == 0)
	if ai == 0 {
		n = p
		o = q
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aL
	aj = bV
	N = ai
	d = bW
	aD = base.I64_extend_i32_u(aL) + 1
	goto p
q:
	m.StepsLeft = b - 1
	bY = Fn2318(m, d, aD)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		v = i
		w = e
		x = r
		y = aj
		z = N
		A = p
		B = q
		C = 0
		goto b
	}
	c = bY
	goto r
s:
	if c == 0 {
		n = p
		o = q
		goto a
	}
	aN = 0
	aO = base.B2i32(r == aN)
	if aO == aN {
		goto X
	}
Y:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(r+c))) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(al)+uint32(_consts[36]))))
	aP = base.B2i32(ak <= b1)
	if aP == ak {
		goto Z
	}
	aV = aP
	aW = aO
aa:
	P = 0
	if c == P {
		Q = P
		goto f
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aX == 0 {
		Q = P
		goto f
	}
	aY = aX
	aZ = P
	am = c + 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY&255)+uint32(_consts[49]))))
	a0 = b4 + aZ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a1 != 0 {
		aY = a1
		aZ = a0
		am = am + 1
		goto ab
	}
	Q = a0
f:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+34)))
	a2 = Q & 255
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+Q&15)+64)))
	a5 = a3 + a4*12
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+7)))
	if a2 != b6 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	an = b7
	ao = c
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ap == a6 {
		goto ad
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[49]))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[49]))))
	if b8 != b9 {
		goto g
	}
ae:
	a7 = 1
	an = an + a7
	ao = ao + a7
	goto ac
X:
	base.MemoryCopy(m, c, N, r)
	goto Y
Z:
	if al == 91 {
		goto af
	}
	F = al
ag:
	O = 1
	G = c
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+c))))
	if aQ == F {
		goto ai
	}
	aS = O
	aT = aQ
aj:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aT)
	aU = 1
	O = aS + aU
	G = G + aU
	goto ah
af:
	F = 93
	goto ag
ak:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(b3)
	aV = G
	aW = F
	goto aa
ai:
	aR = O + 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aR))))
	if F != b2 {
		goto ak
	}
	aS = aR
	aT = F
	goto aj
al:
	T = base.B2i32(S < 0)
	at = aV
	au = aW
	g = S
	goto t
d:
	goto al
g:
	a8 = 1
	a9 = base.I32_extend16_s(b5)
	if a9 <= a8 {
		goto am
	}
	ba = a9
an:
	R = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = a3 + R*12
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+7)))
	if ca != a2 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(bb)))
	aq = cb
	ar = c
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as == bc {
		goto aq
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[49]))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[49]))))
	if cc != cd {
		goto h
	}
ar:
	bd = 1
	aq = aq + bd
	ar = ar + bd
	goto ap
ad:
	if ap != 0 {
		goto ae
	}
	S = a4
	goto d
am:
	ba = a8
	goto an
as:
	S = -1
	goto d
h:
	be = R + 1
	if be != ba {
		R = be
		goto ao
	}
	goto as
aq:
	if as != 0 {
		goto ar
	}
	S = R
	goto d
u:
	if T != 0 {
		X = i
		Y = e
		Z = T
		aa = at
		ay = au
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if bg == 0 {
		goto at
	}
	av = bf + 12
	bh = -1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = bh + 1
	cf = *(*int32)(unsafe.Add(a, uint32(av)))
	if bg != cf {
		av = av + 16
		bh = bi
		goto au
	}
	U = bi
av:
	V = 0
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+388))
	if cg == V {
		ab = i
		s = e
		t = aw
		u = U
		j = V
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+201)))
	if bj != 0 {
		ab = i
		s = e
		t = bj
		u = U
		j = V
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(bf+U<<4)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+g*12)))
	H = ck
	I = ch
	J = ci
	W = V
	goto v
at:
	U = -32768
	goto av
w:
	m.StepsLeft = b - 1
	cm = Fn3099(m, i, 26, I, J, H)
	a = m.M
	b = m.StepsLeft
	bk = 1
	cn = m.G1
	if cn == bk {
		v = i
		w = H
		x = I
		y = c
		z = J
		A = W
		B = g
		C = bk
		goto b
	}
	ax = cm
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	goto A
B:
	m.StepsLeft = b - 1
	Fn2362(m, X, 25205836, E)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		v = X
		w = Y
		x = Z
		y = c
		z = aa
		A = ay
		B = g
		C = 2
		goto b
	}
	goto C
D:
	bl = 1
	bm = base.B2i32(d == 0)
	if d == 0 {
		aA = bm
		ac = Y
		K = Z
		ad = aa
		L = bl
		goto e
	}
	bn = bm
	bo = bl
	goto E
F:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(cu) <= uint32(c) {
		goto aw
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(cv) <= uint32(c) {
		goto ax
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(cx)) {
		cy = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = cy
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		n = j
		o = g
		goto a
	}
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+552))
	bq = base.B2i32(bp == 0)
	if bp == 0 {
		aA = bq
		ac = s
		K = t
		ad = u
		L = j
		goto e
	}
	az = bq
	goto G
ax:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	n = j
	o = g
	goto a
H:
	m.StepsLeft = b - 1
	Fn2290(m, d, c)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		v = az
		w = s
		x = t
		y = c
		z = u
		A = j
		B = g
		C = 3
		goto b
	}
	goto I
J:
	cD = *(*int32)(unsafe.Add(a, _consts[37]))
	ae = base.B2i32(cD == 0)
	goto K
L:
	if ae != 0 {
		bt = ae
		bu = K
		goto R
	}
	cF = *(*int32)(unsafe.Add(a, _consts[45]))
	af = cF
	goto M
N:
	m.StepsLeft = b - 1
	cH = m.T0[af].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		v = af
		w = ac
		x = K
		y = c
		z = ad
		A = L
		B = g
		C = 4
		goto b
	}
	aB = cH
	goto O
P:
	cK = 28492568
	cL = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cL - aB
	cM = 28492604
	cN = *(*int32)(unsafe.Add(a, _consts[47]))
	br = cN - 1
	*(*int32)(unsafe.Add(a, _consts[47])) = br
	bs = br
	goto Q
S:
	cP = *(*int32)(unsafe.Add(a, _consts[50]))
	aC = cP
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		v = aC
		w = ac
		x = bu
		y = c
		z = ad
		A = L
		B = g
		C = 5
		goto b
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(ag))) = o
	m.G0 = E + 16
	m.StepsLeft = b
	return n
}
func Fn3317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bp, bq, br, bs, bt, d, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, H, o, I, i, aF, aG, aH, ah, ai, p, bE, bF, bG, bH, bI int32
	var bJ, bK, q, bL, bM, aI, bN, bO, c, J, f, bP, aJ, aK, aL, bQ int32
	var r, s, t, bR, aM, bS, aN, aO, bT, bU, aP, bV, aQ, bW, bX, u int32
	var aR, n, l, h, bY, g, aS, bZ, b0, aj, aT, v, ak, b1, al, am int32
	var an, ao, aU, b2, aV, aW, b3, b4, aX, b5, b6, aY, ap, w, x, j int32
	var b7, aZ, a0, y, K, z, b8, L, a1, a2, a3, b9, N, A, ca, a4 int32
	var a5, a6, a7, aq, ar, as, at, cb, a8, cc, cd, a9, ba, au, ce, cf int32
	var bb, cg, O, B, C, P, ch, bc, ci, cj, ck, bd, cl, Q, cm, cn int32
	var D, av, aw, R, S, ax, ay, co, be, cp, T, U, V, az, cq, bf int32
	var cr, cs, ct, bg, cu, aA, cv, cw, E, cx, W, X, Y, Z, aa, ab int32
	var ac, ad, cy, cz, cA, cB, cC, cD, e, cE, cF, cG int32
	var cH, F, bh, bi, bj, bk, ae, aB, aC, bl, aD, bm, aE, G, bn, af int64
	var bo, ag int64
	_ = cf
	k = 0
	bp = m.G1
	if bp == 2 {
		goto h
	}
	H = l0
	o = l1
	I = l2
	i = l3
	aF = k
	aG = k
	F = 0
	aH = k
	ah = k
	ai = k
	p = k
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	q = k
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	c = aF
	J = aG
	f = aH
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	r = H
	s = o
	t = I
o:
	bR = m.G1
	if r != 0 {
		goto p
	}
	aM = 1
q:
	if aM != 0 {
		goto r
	}
	aQ = r
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	n = aQ
	l = s
	h = t
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	w = J
	x = ah
	j = ai
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	y = w
	aC = F
	K = x
	z = p
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	ar = l
	as = y
	at = K
A:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
C:
	cd = m.G1
	if cd == 0 {
		goto a
	}
	a9 = ar
	ba = as
	au = at
D:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	O = n
	B = a9
	C = h
	P = ba
	aE = aC
F:
	ch = m.G1
	if P != 0 {
		goto G
	}
	bc = 1
H:
	if bc != 0 {
		goto I
	}
	Q = O
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	av = Q
	aw = B
	R = C
	S = P
	G = aE
	ax = au
	ay = z
c:
	co = m.G1
	if co == 0 {
		goto L
	}
	T = av
	U = aw
	V = R
	az = S
	bo = G
M:
	cq = m.G1
	if az != 0 {
		goto N
	}
	bf = 1
O:
	if bf != 0 {
		goto P
	}
	aA = T
Q:
	cv = m.G1
	if cv == 0 {
		goto R
	}
a:
	cx = m.G1
	if cx == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 48
	bt = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cH = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = bu
	o = bD
	I = bv
	i = bw
	aF = bx
	aG = by
	F = cH
	aH = bz
	ah = bA
	ai = bB
	p = bC
	goto i
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ad
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ac
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 48
	m.StepsLeft = b
	return
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	q = bK
	goto k
l:
	bM = m.G0
	aI = bM - 32
	m.G0 = aI
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	bO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c = bO
	J = base.B2i32(bN&8 == 0)
	f = aI
	goto m
n:
	if J != 0 {
		n = H
		l = o
		h = I
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if I != 0 {
		goto U
	}
	aK = aJ
V:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	r = base.B2i32(aL < bQ)
	s = aK
	t = aL
	goto o
U:
	aK = 0 - aJ
	goto V
p:
	aM = bR
	goto q
r:
	bS = m.G1
	aN = 0
	if base.B2i32(bS == aN)|base.B2i32(q == aN) != 0 {
		goto W
	}
	aP = r
X:
	bV = m.G1
	if bV == 0 {
		goto a
	}
	aQ = aP
	goto s
W:
	aO = 0
	m.StepsLeft = b - 1
	bT = Fn2533(m, c, 72, s, i, aO)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		W = r
		X = s
		Y = t
		Z = J
		ag = F
		aa = ah
		ab = ai
		ac = p
		ad = aO
		goto b
	}
	aP = bT
	goto X
t:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = t + 1
	bX = *(*int32)(unsafe.Add(a, uint32(c)+104))
	u = bX + t*20
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u))) = 72
	goto a
v:
	g = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = f + 16
	bh = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bZ != 48 {
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if b0|32 != 120 {
		goto d
	}
	aj = 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = 1
	v = aj + aT
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g+aj+aT))))
	if ak == 48 {
		aj = v
		goto Y
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[36]))))
	if b1&8 == 0 {
		goto Z
	}
	al = ak
	am = v
	bi = bh
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	bj = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(al<<(uint(an)%32)))>>7)&9+al)&15) | bi<<4
	ao = am + an
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+am+an))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[36]))))
	if b2&8 != 0 {
		al = aU
		am = ao
		bi = bj
		goto aa
	}
	aV = ao
	bk = bj
	aW = g + ao
ab:
	*(*int64)(unsafe.Add(a, uint32(aS))) = bk
	if 16 < aV-v {
		aY = 2
		goto e
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ap = base.B2i32(b3 != 0)
ac:
	w = ap
	x = base.B2i32(ap == 2)
	j = g
	goto w
e:
	ap = aY
	goto ac
d:
	m.StepsLeft = b - 1
	b4 = Fn12762(m, g, 25337136)
	a = m.M
	b = m.StepsLeft
	aX = b4 & 1073741823
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+aX))))
	m.StepsLeft = b - 1
	b6 = Fn2511(m, g, aS, aX+base.B2i32(b5 != 0), 1)
	a = m.M
	b = m.StepsLeft
	aY = b6
	goto e
Z:
	aV = v
	bk = bh
	aW = g + v
	goto ab
x:
	if x != 0 {
		aB = F
		goto f
	}
	aZ = 0
	if base.B2i32(h != aZ)|base.B2i32(w != 3) == aZ {
		aB = F
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if h == 0 {
		av = n
		aw = l
		R = h
		S = w
		G = ae
		ax = x
		ay = p
		goto c
	}
	if ae != int64(-9223372036854775807-1) {
		av = n
		aw = l
		R = h
		S = w
		G = ae
		ax = x
		ay = p
		goto c
	}
	aB = ae
f:
	if j == 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = a0
	aC = aB
	K = 25171873
	z = base.B2i32(a0 == 0)
	goto y
z:
	if z != 0 {
		N = y
		A = K
		goto g
	}
	if y == 48 {
		goto ad
	}
	a2 = y
	a3 = K
ae:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[49]))))
	N = b9
	A = a3
g:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[49]))))
	a5 = base.B2i32(a4 != N)
	if a4 != N {
		a9 = l
		ba = a5
		au = A
		goto D
	}
	a6 = a5
	a7 = A
af:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	if h != 0 {
		goto ag
	}
	aq = 25404899
ah:
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	ar = aq
	as = a6
	at = a7
	goto A
ad:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if L == 0 {
		goto ai
	}
	a1 = 25171874
	if L&223 == 88 {
		a6 = L
		a7 = a1
		goto af
	}
	a2 = L
	a3 = a1
	goto ae
ai:
	N = 0
	A = 25171874
	goto g
ag:
	aq = 25349639
	goto ah
B:
	m.StepsLeft = b - 1
	Fn2362(m, n, 25308597, f)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cc = m.G1
	if cc == a8 {
		W = n
		X = ar
		Y = h
		Z = as
		ag = aC
		aa = at
		ab = j
		ac = z
		ad = a8
		goto b
	}
	goto C
E:
	m.StepsLeft = b - 1
	cf = Fn2627(m, j, f+24)
	a = m.M
	b = m.StepsLeft
	bl = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if h != 0 {
		goto aj
	}
	aD = bl
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bm = int64(uint64(aD) >> 32)
	O = bb
	B = base.I32_wrap_i64(aD)
	C = base.I32_wrap_i64(bm)
	P = base.B2i32(bb < cg)
	aE = bm
	goto F
aj:
	aD = bl ^ int64(-9223372036854775807-1)
	goto ak
G:
	bc = ch
	goto H
I:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(q == 2) != 0 {
		goto al
	}
	bd = O
am:
	cl = m.G1
	if cl == 0 {
		goto a
	}
	Q = bd
	goto J
al:
	m.StepsLeft = b - 1
	cj = Fn2533(m, c, 154, B, i, C)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		W = O
		X = B
		Y = C
		Z = P
		ag = aE
		aa = au
		ab = j
		ac = z
		ad = 2
		goto b
	}
	bd = cj
	goto am
K:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Q + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	D = cn + Q*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D))) = 154
	goto a
L:
	if S == 3 {
		goto an
	}
	bn = 0 - G
ao:
	if R != 0 {
		goto ap
	}
	af = G
aq:
	be = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+112))
	T = be
	U = base.I32_wrap_i64(af)
	V = base.I32_wrap_i64(int64(uint64(af) >> 32))
	az = base.B2i32(be < cp)
	bo = af
	goto M
an:
	bn = int64(-9223372036854775807 - 1)
	goto ao
ap:
	af = bn
	goto aq
N:
	bf = cq
	goto O
P:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(q == 3) != 0 {
		goto ar
	}
	bg = T
as:
	cu = m.G1
	if cu == 0 {
		goto a
	}
	aA = bg
	goto Q
ar:
	m.StepsLeft = b - 1
	cs = Fn2533(m, c, 73, U, i, V)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		W = T
		X = U
		Y = V
		Z = az
		ag = bo
		aa = ax
		ab = j
		ac = ay
		ad = 3
		goto b
	}
	bg = cs
	goto as
R:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aA + 1
	cw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	E = cw + aA*20
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E))) = 73
	goto a
S:
	m.G0 = f + 32
	goto T
}
func Fn3703(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bP, bQ, bR, bS, bT, v, bU, bV, bW, bX, bY, bZ, b0, C, aK int32
	var k, aL, aM, P, aN, b1, b2, b3, b4, b5, b6, b7, j, b8, aO, aP int32
	var aQ, w, Q, R, b9, aR, aS, ca, Z, aT, aa, ab, ac, ad, cb, aU int32
	var aV, cc, cd, aW, ce, cf, aX, d, ae, af, e, cg, aY, z, ag, ch int32
	var ci, cj, aZ, a0, a1, a2, ah, ai, aj, ck, cl, cm, cn, co, cp, a3 int32
	var cq, cr, S, T, cs, ct, cu, cv, cw, cx, cy, cz, a4, cA, cB, a5 int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, a6, cK, cL, cM, ak, a7, cN, a8 int32
	var H, I, c, cO, a9, ba, bb, x, U, al, cP, cQ, cR, bc, am, an int32
	var ao, cS, bd, cT, cU, be, cV, cW, bf, f, ap, h, cX, bg, aq, A int32
	var cY, cZ, c0, bh, bi, bj, bk, ar, as, at, c1, c2, c3, c4, c5, c6 int32
	var bl, c7, c8, V, W, c9, da, db, dc, dd, de, df, dg, bm, dh, di int32
	var bn, dj, dk, dl, dm, dn, do, dp, dq, bo, dr, ds, dt, au, du, bp int32
	var J, D, g, dv, av, dw, aw, ax, dx, bq, dy, dz, br, dA, dB, dC int32
	var dD, K, B, dE, bs, dF, dG, dH, X, dI, bt, ay, dJ, dK, dL, dM int32
	var Y, dN, bu, az, dO, bv, dP, dQ, dR, dS, dT, bw, dU, dV, E, aA int32
	var dW, dX, dY, dZ, d0, d1, d2, aB, d3, d4, bx, d5, L, by, bz, d6 int32
	var bA, d7, d8, d9, ea, eb, aC, ec, bB, ed, i, aD, ee, ef, eg, eh int32
	var bC, ei, bD, aE, ej, bE, ek, el, bF, bG, N, em, bH, bI, bJ, bK int32
	var en, eo, ep, eq, er, es, bL, et, eu, ev, ew, ex, F, ey, aF, aG int32
	var bM, aH, bN, bO, ez, eA, l, n, o, p, q, r, s, eB, eC, eD int32
	var eE, eF, eG, y, eH, eI, eJ int32
	var eK, t, O, aI, aJ, eL, eM, u int64
	G = 0
	bP = m.G1
	if bP == 2 {
		goto m
	}
	C = l0
	aK = l1
	k = l2
	aL = G
	aM = G
	P = G
	aN = G
	t = 0
n:
	b1 = m.G1
	if b1 == 2 {
		goto o
	}
	j = G
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
	w = aK
	Q = aL
	R = aM
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	ab = Q
	ac = R
	ad = aN
t:
	cb = m.G1
	aU = 0
	if base.B2i32(cb == aU)|base.B2i32(j == aU) != 0 {
		goto u
	}
	aW = ad
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	aX = w
x:
	d = aX
	ae = ab
	af = ac
	e = aW
g:
	cg = m.G1
	if cg == 0 {
		goto y
	}
	z = ae
	ag = af
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	ai = z
	aj = ag
B:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	a8 = aj
D:
	H = d
	I = ai
	c = a8
c:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	x = H
	U = I
	al = P
F:
	cP = m.G1
	if cP == 0 {
		goto G
	}
	an = U
	ao = al
H:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 2) != 0 {
		goto I
	}
	be = ao
J:
	cV = m.G1
	if cV == 0 {
		goto K
	}
	bf = x
L:
	f = bf
	ap = an
	h = be
h:
	cX = m.G1
	if cX == 0 {
		goto M
	}
	aq = k
	A = ap
N:
	cY = m.G1
	if cY == 0 {
		goto O
	}
	as = aq
	at = A
P:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(j == 3) != 0 {
		goto Q
	}
	bp = as
R:
	J = f
	D = at
	g = bp
d:
	dv = m.G1
	if dv != 0 {
		goto S
	}
	av = base.B2i32(e == 0)
T:
	dw = m.G1
	if av|dw == 0 {
		goto U
	}
	ax = av
V:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(j == 4) != 0 {
		goto W
	}
X:
	dz = m.G1
	if dz == 0 {
		goto Y
	}
	br = ax
Z:
	dA = m.G1
	if dA == 0 {
		goto aa
	}
	K = br
	B = D
ab:
	dE = m.G1
	if K != 0 {
		goto ac
	}
	bs = 1
ad:
	if bs != 0 {
		goto ae
	}
	ay = K
af:
	dJ = m.G1
	if dJ == 0 {
		goto ag
	}
	O = t
ah:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(j == 6) != 0 {
		goto ai
	}
	Y = ay
aj:
	dN = m.G1
	if Y != 0 {
		goto ak
	}
	bu = 1
al:
	if bu == 0 {
		F = Y
		aJ = O
		goto am
	}
	az = Y
	aI = O
an:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 7) != 0 {
		goto ao
	}
ap:
	ex = m.G1
	if ex == 0 {
		goto aq
	}
	F = az
	aJ = aI
am:
	ey = m.G1
	if ey == 0 {
		goto ar
	}
	aH = g
	bN = B
	bO = e
as:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(j == 8) != 0 {
		goto at
	}
i:
	m.StepsLeft = b
	return
m:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 36
	bT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	eK = *(*int64)(unsafe.Add(a, uint32(v)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	C = bU
	aK = b0
	k = bV
	aL = bW
	aM = bX
	P = bY
	aN = bZ
	t = eK
	goto n
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = s
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(y))) = C
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(y)+28)) = u
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 36
	m.StepsLeft = b
	return
o:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	j = b7
	goto p
q:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+16)))
	aQ = 514
	w = aO
	Q = aP
	R = base.B2i32(aP&aQ != aQ)
	goto r
s:
	if R != 0 {
		Z = R
		goto j
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	aS = base.B2i32(aR != 1)
	if aR != 1 {
		Z = aS
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = w
	ae = Q
	af = aS
	e = ca
	goto g
j:
	aT = 0
	aa = Q & 1
	if aa != 0 {
		d = w
		ae = aa
		af = Z
		e = aT
		goto g
	}
	ab = aa
	ac = Z
	ad = aT
	goto t
u:
	aV = 1
	m.StepsLeft = b - 1
	cc = Fn2311(m, w, aV)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aV {
		l = w
		n = k
		o = ab
		p = ac
		q = P
		r = ad
		u = t
		s = 0
		goto a
	}
	aW = cc
	goto v
w:
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = cf
	goto x
y:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	z = aY
	ag = base.B2i32(aY&2 == 0)
	goto z
A:
	if ag != 0 {
		goto au
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if ci == 1 {
		cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
		H = d
		I = z
		c = cj
		goto c
	}
au:
	if z&16 != 0 {
		goto av
	}
	a2 = 0
	ah = z & 1
	if ah != 0 {
		H = d
		I = ah
		c = a2
		goto c
	}
	ai = ah
	aj = a2
	goto B
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = base.B2i32(z&1024 == 0)
	if z&1024 == 0 {
		H = d
		I = a0
		c = aZ
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	H = a1
	I = a0
	c = aZ + a1
	goto c
C:
	cl = m.G1
	if cl == 2 {
		goto aw
	}
	S = d
	T = 1
ax:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto ay
	}
	a4 = 0
az:
	if base.B2i32(cs == 0)|base.B2i32(a4 == 0) != 0 {
		goto aA
	}
	a5 = T
aB:
	cC = m.G1
	if cC == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = 1
	cN = m.G1
	if cN == a7 {
		l = d
		n = k
		o = ai
		p = aj
		q = P
		r = e
		u = t
		s = a7
		goto a
	}
	a8 = ak
	goto D
aw:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(a3)))
	cr = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	S = cq
	T = cr
	goto ax
aD:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = S
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = T
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	ak = 0
	goto e
ay:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	a4 = cz
	goto az
aA:
	m.StepsLeft = b - 1
	cA = Fn2311(m, S, T)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aD
	}
	a5 = cA
	goto aB
aC:
	if a5 != 0 {
		cD = *(*int32)(unsafe.Add(a, uint32(S)+12))
		ak = cD
		goto e
	}
	ak = 0
	goto e
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+16)))
	bb = 514
	x = a9
	U = ba
	al = base.B2i32(ba&bb != bb)
	goto F
G:
	if al != 0 {
		goto aE
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if cQ == 1 {
		cR = *(*int32)(unsafe.Add(a, uint32(x)+8))
		f = x
		ap = U
		h = cR
		goto h
	}
aE:
	bc = 0
	am = U & 1
	if am != 0 {
		f = x
		ap = am
		h = bc
		goto h
	}
	an = am
	ao = bc
	goto H
I:
	bd = 1
	m.StepsLeft = b - 1
	cT = Fn2311(m, x, bd)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == bd {
		l = x
		n = k
		o = an
		p = c
		q = ao
		r = e
		u = t
		s = 2
		goto a
	}
	be = cT
	goto J
K:
	cW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = cW
	goto L
M:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	aq = base.B2i32(bg&2 == 0)
	A = bg
	goto N
O:
	if aq != 0 {
		goto aF
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if cZ == 1 {
		c0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
		J = f
		D = A
		g = c0
		goto d
	}
aF:
	if A&16 != 0 {
		goto aG
	}
	bk = 0
	ar = A & 1
	if ar != 0 {
		J = f
		D = ar
		g = bk
		goto d
	}
	as = bk
	at = ar
	goto P
aG:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = base.B2i32(A&1024 == 0)
	if A&1024 == 0 {
		J = f
		D = bi
		g = bh
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	J = bj
	D = bi
	g = bh + bj
	goto d
Q:
	c2 = m.G1
	if c2 == 2 {
		goto aH
	}
	V = f
	W = 1
aI:
	c9 = m.G1
	da = m.G1
	if da == 2 {
		goto aJ
	}
	bm = 0
aK:
	if base.B2i32(c9 == 0)|base.B2i32(bm == 0) != 0 {
		goto aL
	}
	bn = W
aM:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	du = m.G1
	if du == 1 {
		l = f
		n = as
		o = at
		p = c
		q = h
		r = e
		u = t
		s = 3
		goto a
	}
	bp = au
	goto R
aH:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 8
	c6 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	V = c7
	W = c8
	goto aI
aO:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = V
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = W
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	au = 0
	goto f
aJ:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bm = dg
	goto aK
aL:
	m.StepsLeft = b - 1
	dh = Fn2311(m, V, W)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aO
	}
	bn = dh
	goto aM
aN:
	if bn != 0 {
		dk = *(*int32)(unsafe.Add(a, uint32(V)+12))
		au = dk
		goto f
	}
	au = 0
	goto f
S:
	av = J
	goto T
U:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw != 0 {
		br = aw
		goto Z
	}
	ax = aw
	goto V
W:
	bq = 1
	m.StepsLeft = b - 1
	Fn2451(m, C, h, g, bq, -1)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == bq {
		l = ax
		n = g
		o = D
		p = c
		q = h
		r = e
		u = t
		s = 4
		goto a
	}
	goto X
Y:
	m.StepsLeft = b
	return
aa:
	dB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	dD = *(*int32)(unsafe.Add(a, _consts[51]))
	K = dD
	B = dC
	goto ab
ac:
	bs = dE
	goto ad
ae:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(j == 5) != 0 {
		goto aP
	}
	X = K
aQ:
	dI = m.G1
	if X != 0 {
		goto aR
	}
	bt = 1
aS:
	if bt == 0 {
		az = X
		aI = t
		goto an
	}
	ay = X
	goto af
aP:
	m.StepsLeft = b - 1
	dG = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		l = K
		n = g
		o = B
		p = c
		q = h
		r = e
		u = t
		s = 5
		goto a
	}
	X = dG
	goto aQ
aR:
	bt = dI
	goto aS
ag:
	O = base.I64_extend_i32_s(c) + base.I64_extend_i32_s(g) + 17
	goto ah
ai:
	m.StepsLeft = b - 1
	dL = Fn2302(m, O)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		l = ay
		n = g
		o = B
		p = c
		q = h
		r = e
		u = O
		s = 6
		goto a
	}
	Y = dL
	goto aj
ak:
	bu = dN
	goto al
ao:
	bv = 0
	dP = m.G1
	if dP == 2 {
		goto aT
	}
	E = C
	aA = bv
aU:
	dW = m.G1
	if dW == 2 {
		goto aV
	}
	aB = bv
aW:
	d3 = m.G1
	d4 = m.G1
	if d4 != 0 {
		goto aX
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+17)))
	L = bx
	by = base.B2i32(d5&144 == 0)
aY:
	if by != 0 {
		goto aZ
	}
	bz = 1
a0:
	if bz != 0 {
		goto a1
	}
a2:
	ea = m.G1
	if ea == 0 {
		goto a3
	}
a4:
	aC = L
a5:
	ec = m.G1
	if ec == 0 {
		goto a6
	}
	i = E
	aD = aC
a7:
	ee = m.G1
	if ee == 0 {
		goto a8
	}
	aE = aD
a9:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aB == 1) != 0 {
		goto ba
	}
bb:
	el = m.G1
	if el == 0 {
		goto bc
	}
b:
	ew = m.G1
	if ew == 1 {
		l = az
		n = g
		o = B
		p = c
		q = h
		r = e
		u = aI
		s = 7
		goto a
	}
	goto ap
aT:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bw)))
	dV = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	E = dU
	aA = dV
	goto aU
k:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bK
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bI
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	goto b
aV:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aB = d2
	goto aW
aX:
	L = aA
	by = aA
	goto aY
aZ:
	bz = d3
	goto a0
a1:
	d6 = m.G1
	bA = 0
	if base.B2i32(d6 == bA)|base.B2i32(aB == bA) != 0 {
		goto bd
	}
be:
	d8 = m.G1
	if d8 == 0 {
		goto bf
	}
	goto a2
bd:
	m.StepsLeft = b - 1
	Fn2367(m, L)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bI = E
		bJ = L
		bK = 0
		goto k
	}
	goto be
bf:
	d9 = *(*int32)(unsafe.Add(a, uint32(E)))
	aC = d9
	goto a5
a3:
	eb = 1
	*(*uint16)(unsafe.Add(a, uint32(L)+16)) = uint16(eb)
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 7
	bB = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+83)))
	i = bB
	aD = ed
	goto a7
a8:
	if aD != 0 {
		goto b
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if ef != 0 {
		goto b
	}
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < eh {
		goto bg
	}
bh:
	bC = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(bC)
	ei = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = ei + 1
	bD = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if bD == bC {
		goto b
	}
	aE = bD
	goto a9
bg:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto bh
ba:
	m.StepsLeft = b - 1
	Fn2362(m, aE, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	ek = m.G1
	if ek == bE {
		bI = i
		bJ = aE
		bK = bE
		goto k
	}
	goto bb
bc:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = 7
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+164))
	if bG == 0 {
		goto b
	}
	N = bG
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 7
	em = *(*int32)(unsafe.Add(a, uint32(N)+40))
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = em + 1
	bH = *(*int32)(unsafe.Add(a, uint32(N)+164))
	if bH != 0 {
		N = bH
		goto bi
	}
	goto b
aq:
	m.StepsLeft = b
	return
ar:
	eL = *(*int64)(unsafe.Add(a, uint32(B)+64))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(B)+56))
	*(*int64)(unsafe.Add(a, uint32(F))) = eM
	aF = F + 16
	if c != 0 {
		goto bj
	}
bk:
	aG = aF + c
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bM)
	if h == bM {
		goto l
	}
	if g == 0 {
		goto l
	}
	base.MemoryCopy(m, aG+1, h, g)
l:
	aH = base.I32_wrap_i64(aJ)
	bN = aF
	bO = aG
	goto as
bj:
	base.MemoryCopy(m, aF, e, c)
	goto bk
at:
	m.StepsLeft = b - 1
	Fn2451(m, C, F, aH, 0, 1448)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		l = F
		n = aH
		o = bN
		p = c
		q = h
		r = bO
		u = aJ
		s = 8
		goto a
	}
	goto i
	goto i
}
func Fn4090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bh, bi, bj, bk, bl, f, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, d, C, x, ao, D, aC, T, U, aD, V, ap, aE int32
	var W, bz, bA, bB, bC, bD, bE, bF, i, bG, bH, aF, bI, X, j, Y int32
	var bJ, aG, bK, bL, c, bM, Z, bN, g, aH, aI, aJ, E, e, bO, aK int32
	var aL, aq, w, y, bP, aa, bQ, bR, aM, bS, ab, bT, bU, bV, ar, bW int32
	var ac, bX, F, G, bY, aN, bZ, b0, as, b1, ad, b2, at, b3, au, av int32
	var z, ae, af, H, b4, A, aw, b5, b6, b7, ag, b8, b9, ca, aO, cb int32
	var ah, aP, aQ, aR, cc, aS, aT, aU, aV, aW, B, aX, ax, v, cd, ce int32
	var I, aY, cf, J, aZ, ai, aj, ak, cg, ch, ci, ay, cj, az, a0, K int32
	var L, ck, a1, N, O, cl, cm, cn, co, a2, P, cp, cq, cr, al, cs int32
	var ct, cu, am, Q, R, S, cv, an, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, cw, bc, bd, be, aA, bf, bg, cx, cy, aB, cz, cA, cB, k, l int32
	var n, o, p, q, r, s, t, cC, cD, cE, cF, cG, cH, h, cI, cJ int32
	var cK int32
	_ = ct
	u = 0
	bh = m.G1
	if bh == 2 {
		goto c
	}
	d = l0
	C = l1
	x = l2
	ao = l3
	D = l4
	aC = u
	T = u
	U = u
	aD = u
	V = u
	ap = u
	aE = u
	W = u
d:
	bz = m.G1
	if bz == 2 {
		goto e
	}
	i = u
f:
	bG = m.G1
	if bG == 0 {
		goto g
	}
	X = aC
	j = aD
	Y = aE
h:
	bJ = m.G1
	aG = 0
	if base.B2i32(bJ == aG)|base.B2i32(i == aG) != 0 {
		goto i
	}
	c = ap
j:
	bM = m.G1
	if bM != 0 {
		goto k
	}
	Z = base.B2i32(x <= 0)
l:
	bN = m.G1
	if bN == 0 {
		goto m
	}
	g = W
n:
	aH = Z
	aI = T
	aJ = U
	E = V
	e = Y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto p
	}
	aq = aH
	w = aI
	y = aJ
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	aa = aq
s:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	ab = aa
u:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	ar = ab
w:
	bW = m.G1
	if bW == 0 {
		am = ar
		Q = w
		R = y
		S = E
		goto b
	}
	ac = ar
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	F = y
	G = E
z:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	as = w
B:
	b1 = m.G1
	if b1 != 0 {
		goto C
	}
	ad = base.B2i32(as == 0)
D:
	b2 = m.G1
	if b2 == 0 {
		goto E
	}
	z = ac
	ae = ad
	af = F
	H = G
F:
	b4 = m.G1
	if b4|af == 0 {
		goto G
	}
	A = ae
	aw = af
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
	ag = aw
J:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
	aO = ag
L:
	cb = m.G1
	if cb == 0 {
		goto M
	}
	aQ = A
	aR = aO
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	aU = aQ
	aV = aR
	aW = H
P:
	B = z
	aX = aU
	ax = aV
	v = aW
Q:
	cd = m.G1
	if cd == 0 {
		goto R
	}
	ai = B
	aj = aX
	ak = ax
S:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 6) != 0 {
		goto T
	}
	ay = ai
U:
	cj = m.G1
	if cj == 0 {
		am = ay
		Q = aj
		R = ak
		S = v
		goto b
	}
	az = ay
	a0 = aj
	K = ak
	L = v
V:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	N = az
	O = a0
X:
	cl = m.G1
	if cl|N == 0 {
		P = O >> 1
		goto Y
	}
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 7) != 0 {
		goto Z
	}
	a2 = O
aa:
	P = a2
Y:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 8) != 0 {
		goto ab
	}
	al = N
ac:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 9) != 0 {
		goto ad
	}
ae:
	am = al
	Q = P
	R = K
	S = L
b:
	cv = m.G1
	if cv == 0 {
		goto af
	}
	a4 = am
	a5 = e
ag:
	a6 = a4
	a7 = Q
	a8 = R
	a9 = S
	ba = a5
	bb = g
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	bc = a6
	bd = a7
	be = a8
	aA = a9
	bf = ba
	bg = bb
aj:
	cx = m.G1
	if cx == 0 {
		goto ak
	}
	aB = d
al:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 10) != 0 {
		goto am
	}
an:
	cB = m.G1
	if cB == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 52
	bl = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	br = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+48))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bm
	C = by
	x = bn
	ao = bo
	D = bp
	aC = bq
	T = br
	U = bs
	aD = bt
	V = bu
	ap = bv
	aE = bw
	W = bx
	goto d
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = t
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = s
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 52
	m.StepsLeft = b
	return 0
e:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	i = bF
	goto f
g:
	bH = m.G0
	aF = bH - 16
	m.G0 = aF
	bI = *(*int32)(unsafe.Add(a, _consts[52]))
	X = bI
	j = aF
	Y = 0
	goto h
i:
	m.StepsLeft = b - 1
	bK = Fn4026(m, X, x)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		k = d
		l = X
		n = T
		o = U
		p = V
		q = ap
		r = Y
		s = W
		t = 0
		goto a
	}
	c = bK
	goto j
k:
	Z = X
	goto l
m:
	if Z != 0 {
		a6 = Z
		a7 = T
		a8 = U
		a9 = V
		ba = Y
		bb = W
		goto ah
	}
	g = c + 12
	goto n
p:
	aK = e<<2 + ao
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aq = aK
	w = aL
	y = base.B2i32(aL&1 == 0)
	goto q
r:
	if y != 0 {
		ac = aq
		goto x
	}
	aa = w >> 1
	goto s
t:
	m.StepsLeft = b - 1
	bR = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bS = m.G1
	if bS == aM {
		k = d
		l = aa
		n = w
		o = y
		p = E
		q = c
		r = e
		s = g
		t = aM
		goto a
	}
	ab = bR
	goto u
v:
	m.StepsLeft = b - 1
	bU = Fn4046(m, c, ab)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		k = d
		l = ab
		n = w
		o = y
		p = E
		q = c
		r = e
		s = g
		t = 2
		goto a
	}
	ar = bU
	goto w
y:
	F = j + 8
	G = j + 12
	goto z
A:
	aN = 1
	m.StepsLeft = b - 1
	bZ = Fn8637(m, w, G, F, C, aN)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == aN {
		k = d
		l = ac
		n = w
		o = F
		p = G
		q = c
		r = e
		s = g
		t = 3
		goto a
	}
	as = bZ
	goto B
C:
	ad = as
	goto D
E:
	if ad != 0 {
		az = ac
		a0 = ad
		K = F
		L = G
		goto V
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = at + b3
	if C < au {
		goto ap
	}
	av = au
aq:
	z = av
	ae = at
	af = base.B2i32(at < av)
	H = au
	goto F
ap:
	av = C
	goto aq
G:
	B = ae
	aX = ae
	ax = af
	v = H
	goto Q
I:
	m.StepsLeft = b - 1
	b6 = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = d
		l = z
		n = A
		o = aw
		p = H
		q = c
		r = e
		s = g
		t = 4
		goto a
	}
	ag = b6
	goto J
K:
	m.StepsLeft = b - 1
	b9 = Fn4046(m, c, ag)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		k = d
		l = z
		n = A
		o = ag
		p = H
		q = c
		r = e
		s = g
		t = 5
		goto a
	}
	aO = b9
	goto L
M:
	ah = A + 1
	aP = base.B2i32(ah != z)
	if ah != z {
		A = ah
		aw = aP
		goto H
	}
	aQ = ah
	aR = aP
	goto N
O:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = aS
	aV = aT
	aW = aS + aT
	goto P
R:
	ce = base.B2i32(v <= B)
	if v <= B {
		am = B
		Q = ce
		R = ax
		S = v
		goto b
	}
	I = v - B
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&8192 != 0 {
		goto ar
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	J = cf
as:
	aZ = base.B2i32(536870911-J < I)
	if 536870911-J < I {
		bc = J
		bd = I
		be = aZ
		aA = v
		bf = e
		bg = g
		goto aj
	}
	ai = J + I
	aj = I
	ak = aZ
	goto S
ar:
	J = int32(uint32(aY)>>15) & 127
	goto as
T:
	m.StepsLeft = b - 1
	ch = Fn4066(m, c, ai)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		k = d
		l = ai
		n = aj
		o = ak
		p = v
		q = c
		r = e
		s = g
		t = 6
		goto a
	}
	ay = ch
	goto U
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(az)))
	N = base.B2i32(a1&1 == 0)
	O = a1
	goto X
Z:
	m.StepsLeft = b - 1
	cn = Fn7484(m, O)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		k = d
		l = N
		n = O
		o = K
		p = L
		q = c
		r = e
		s = g
		t = 7
		goto a
	}
	a2 = cn
	goto aa
ab:
	m.StepsLeft = b - 1
	cq = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = d
		l = N
		n = P
		o = K
		p = L
		q = c
		r = e
		s = g
		t = 8
		goto a
	}
	al = cq
	goto ac
ad:
	m.StepsLeft = b - 1
	ct = Fn4046(m, c, al)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		k = d
		l = al
		n = P
		o = K
		p = L
		q = c
		r = e
		s = g
		t = 9
		goto a
	}
	goto ae
af:
	an = e + 1
	a3 = base.B2i32(an != x)
	if an != x {
		aH = a3
		aI = Q
		aJ = R
		E = S
		e = an
		goto o
	}
	a4 = a3
	a5 = an
	goto ag
ai:
	m.G0 = j + 16
	m.StepsLeft = b
	return c
ak:
	*(*int32)(unsafe.Add(a, uint32(j))) = aA - 1
	cy = *(*int32)(unsafe.Add(a, _consts[53]))
	aB = cy
	goto al
am:
	m.StepsLeft = b - 1
	Fn5099(m, aB, 25253059, j)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = aB
		l = bc
		n = bd
		o = be
		p = aA
		q = c
		r = bf
		s = bg
		t = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4166(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cC, cD, cE, cF, cG, i, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var d, bq, br, X, D, E, H, Y, F, cQ, cR, cS, cT, cU, cV, cW int32
	var e, cX, bs, aZ, a0, cY, aq, cZ, ar, c0, bt, c1, as, x, c2, bu int32
	var c3, c4, f, c5, c6, bv, c7, bw, bx, a1, at, c8, by, c9, da, bz int32
	var c, au, I, Z, db, a2, dc, dd, de, df, dg, a3, dh, di, dj, a4 int32
	var bA, a5, dk, dl, dm, dn, do, dp, dq, a6, dr, ds, av, dt, bB, du int32
	var dv, aa, dw, bC, dx, dy, bD, a7, dz, dA, bE, dB, dC, bF, bG, bH int32
	var dD, dE, dF, dG, dH, dI, a8, dJ, dK, dL, bI, dM, J, dN, dO, bJ int32
	var a9, bK, dP, dQ, aw, g, dR, bL, dS, bM, dT, ax, ay, ba, y, dU int32
	var dV, dW, z, dX, bN, K, bO, A, G, bP, dY, bQ, bb, bR, bS, bT int32
	var dZ, bU, d0, bV, B, bc, d1, d2, d3, az, d4, aA, d5, d6, d7, d8 int32
	var d9, ab, ea, eb, ec, ed, ee, j, L, ac, bW, ad, ef, eg, eh, ei int32
	var ej, ek, el, ae, em, N, en, eo, bX, bY, bd, O, P, ep, aB, be int32
	var bf, eq, bZ, er, es, b0, et, b1, eu, b2, aC, ev, ew, b3, ex, af int32
	var ey, ez, eA, eB, aD, aE, aF, eC, eD, eE, aG, aH, aI, aJ, eF, eG int32
	var eH, eI, eJ, eK, ag, eL, eM, eN, b4, eO, bg, eP, eQ, ah, b5, eR int32
	var eS, eT, b6, bh, eU, b7, b8, b9, ca, cb, cc, bi, eV, cd, ce, cf int32
	var cg, Q, ch, C, ai, ci, R, eW, cj, bj, S, eX, ck, eY, eZ, cl int32
	var cm, cn, bk, bl, e0, e1, e2, e3, e4, e5, e6, e7, aK, e8, e9, fa int32
	var fb, fc, fd, fe, ff, co, fg, fh, cp, fi, fj, fk, fl, fm, fn, cq int32
	var fo, fp, fq, fr, fs, cr, ft, bm, fu, aL, aM, aj, fv, fw, aN, fx int32
	var aO, fy, fz, fA, fB, fC, ak, fD, fE, fF, fG, fH, k, T, al, cs int32
	var am, fI, fJ, fK, fL, fM, fN, fO, an, fP, U, fQ, fR, ct, cu, bn int32
	var V, W, fS, aP, bo, bp, fT, cv, fU, fV, cw, fW, cx, fX, cy, aQ int32
	var fY, fZ, cz, f0, ao, f1, f2, f3, f4, aR, aS, aT, f5, f6, f7, aU int32
	var aV, aW, aX, f8, f9, ga, gb, gc, gd, ap, ge, gf, gg, cA, gh, cB int32
	var gi, aY, gj, l, n, o, p, q, r, s, t, u, v, gk, gl, gm int32
	var gn, gp, gq, w, gr, gs, gt int32
	_ = dA
	h = 0
	cC = m.G1
	if cC == 2 {
		goto q
	}
	d = l0
	bq = h
	br = h
	X = h
	D = h
	E = h
	H = h
	Y = h
	F = h
r:
	cQ = m.G1
	if cQ == 2 {
		goto s
	}
	e = h
t:
	cX = m.G1
	if cX == 0 {
		goto u
	}
	aZ = bq
	a0 = br
v:
	cY = m.G1
	if cY == 0 {
		goto w
	}
	as = aZ
	x = a0
x:
	c2 = m.G1
	bu = 0
	if base.B2i32(c2 == bu)|base.B2i32(e == bu) != 0 {
		goto y
	}
	f = X
z:
	c5 = m.G1
	if c5 == 0 {
		goto A
	}
	a1 = d
	at = as
B:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
D:
	da = m.G1
	if da == 0 {
		goto E
	}
	c = a1
	au = at
	I = x
	Z = f
i:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	J = au
G:
	dN = m.G1
	if dN == 0 {
		goto H
	}
	aw = J
	g = Y
I:
	dR = m.G1
	if dR == 0 {
		goto J
	}
	ax = aw
	ay = I
	ba = Z
	y = H
K:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	z = E
M:
	dX = m.G1
	if dX == 0 {
		goto N
	}
	bN = ay
	K = F
O:
	bO = ax
	A = bN
	G = ba
	bP = D
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = m.G1
	if dY == 0 {
		goto Q
	}
	B = bO
	bc = bP
R:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	az = bc
T:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	bg = az
V:
	eP = m.G1
	eQ = m.G1
	if eQ != 0 {
		goto W
	}
	ah = base.B2i32(bg == 0)
X:
	if ah != 0 {
		goto Y
	}
	b5 = 1
Z:
	if b5 != 0 {
		goto aa
	}
	bh = B
ab:
	eU = m.G1
	if eU == 0 {
		goto ac
	}
	b7 = bh
	b8 = A
	b9 = G
	ca = ah
	cb = z
	cc = y
	bi = K
ad:
	eV = m.G1
	if eV == 0 {
		goto ae
	}
	ce = b8
	cf = b9
	cg = cb
	Q = cc
af:
	ch = b7
	C = ce
	ai = cf
	ci = ca
	R = cg
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if eW == 0 {
		goto ah
	}
	bj = ch
	S = ci
ai:
	eX = m.G1
	if eX == 0 {
		goto aj
	}
	bk = bj
	bl = S
ak:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
	bm = R
am:
	fu = m.G1
	if fu == 0 {
		aY = bm
		goto f
	}
	aL = bk
	aM = bl
	aj = bm
j:
	fv = m.G1
	if fv == 0 {
		goto an
	}
	aN = aL
ao:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	cB = aN
aq:
	gi = m.G1
	if gi == 0 {
		goto ar
	}
	aY = aj
f:
	gj = m.G1
	if gj == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 36
	cG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = cH
	bq = cP
	br = cI
	X = cJ
	D = cK
	E = cM
	H = cL
	Y = cN
	F = cO
	goto r
a:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = v
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = u
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 36
	m.StepsLeft = b
	return 0
s:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	e = cW
	goto t
u:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = bs & 8192
	a0 = bs
	goto v
w:
	if aZ == 0 {
		goto at
	}
	ar = int32(uint32(a0)>>15) & 127
	c0 = base.B2i32(1 < uint32(ar))
	if 1 < uint32(ar) {
		c = d
		au = c0
		I = ar
		Z = X
		goto i
	}
	bt = ar
au:
	c1 = *(*int32)(unsafe.Add(a, _consts[52]))
	as = c1
	x = bt
	goto x
at:
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cZ = base.B2i32(aq < 2)
	if aq < 2 {
		bt = aq
		goto au
	}
	c = d
	au = cZ
	I = aq
	Z = X
	goto i
y:
	m.StepsLeft = b - 1
	c3 = Fn4026(m, as, x)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		l = d
		n = as
		o = x
		p = X
		q = D
		r = E
		s = H
		t = Y
		u = F
		v = 0
		goto a
	}
	f = c3
	goto z
A:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c6&32 != 0 {
		goto av
	}
	bv = d + 20
	c7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	bx = c7
aw:
	a1 = bw
	at = bx
	goto B
av:
	bw = d
	bx = d + 12
	goto aw
C:
	m.StepsLeft = b - 1
	Fn4030(m, f, 0, x, at, f)
	a = m.M
	b = m.StepsLeft
	by = 1
	c9 = m.G1
	if c9 == by {
		l = a1
		n = at
		o = x
		p = f
		q = D
		r = E
		s = H
		t = Y
		u = F
		v = by
		goto a
	}
	goto D
E:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if bz&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = x
		m.StepsLeft = b
		return f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bz&-4161537 | x<<15
	m.StepsLeft = b
	return f
F:
	a2 = 0
	dc = m.G1
	if dc == 2 {
		goto ax
	}
	a4 = I
	bA = a2
	a5 = a2
ay:
	dk = m.G1
	if dk == 2 {
		goto az
	}
	a6 = a2
aA:
	dr = m.G1
	if dr == 0 {
		goto aB
	}
	av = bA
aC:
	dt = m.G1
	bB = 0
	if base.B2i32(dt == bB)|base.B2i32(a6 == bB) != 0 {
		goto aD
	}
	aa = av
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
	a7 = a5
aG:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(a6 == 1) != 0 {
		goto aH
	}
aI:
	dC = m.G1
	if dC == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dM = m.G1
	if dM == 1 {
		l = c
		n = au
		o = I
		p = Z
		q = D
		r = E
		s = H
		t = Y
		u = F
		v = 2
		goto a
	}
	J = bI
	goto G
ax:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a3)))
	di = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = dh
	bA = dj
	a5 = di
	goto ay
l:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bH
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a4
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = bG
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 12
	bI = 0
	goto k
az:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a6 = dq
	goto aA
aB:
	ds = *(*int32)(unsafe.Add(a, _consts[54]))
	av = ds
	goto aC
aD:
	m.StepsLeft = b - 1
	du = Fn5675(m, av, 24, 27874220)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		bF = av
		bG = a5
		bH = 0
		goto l
	}
	aa = du
	goto aE
aF:
	bC = aa + 20
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if dx&1 != 0 {
		goto aK
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dy
aL:
	a7 = bD
	goto aG
aK:
	bD = bC
	goto aL
aH:
	m.StepsLeft = b - 1
	dA = Fn9503(m, a7, 27874292, a4)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dB = m.G1
	if dB == bE {
		bF = aa
		bG = a7
		bH = bE
		goto l
	}
	goto aI
aJ:
	bI = aa
	goto k
H:
	if J == 0 {
		goto m
	}
	if J&3 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 0
m:
	dO = m.G0
	bJ = 16
	a9 = dO - bJ
	m.G0 = a9
	m.StepsLeft = b - 1
	bK = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = bK
	dP = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	dQ = Fn10862(m, dP)
	a = m.M
	b = m.StepsLeft
	m.G0 = a9 + bJ
	aw = base.B2i32(base.B2i32(dQ != 0) == 0)
	g = J
	goto I
J:
	if aw != 0 {
		b7 = aw
		b8 = I
		b9 = Z
		ca = D
		cb = E
		cc = H
		bi = F
		goto ad
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL&8192 != 0 {
		goto aM
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bM = dS
aN:
	dT = *(*int32)(unsafe.Add(a, _consts[52]))
	ax = dT
	ay = bM
	ba = 0
	y = c + 12
	goto K
aM:
	bM = int32(uint32(bL)>>15) & 127
	goto aN
L:
	m.StepsLeft = b - 1
	dV = Fn4026(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		l = c
		n = ax
		o = ay
		p = ba
		q = D
		r = E
		s = y
		t = g
		u = F
		v = 3
		goto a
	}
	z = dV
	goto M
N:
	bN = 0
	K = c + 20
	goto O
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = bQ & 8192
	if bb == 0 {
		goto aO
	}
	bS = int32(uint32(bQ)>>15) & 127
	if uint32(bS) <= uint32(A) {
		aY = z
		goto f
	}
	bT = bS
aP:
	if bT != 0 {
		goto aQ
	}
	bV = 2
aR:
	B = bV
	bc = bb
	goto R
aO:
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if A < bR {
		bT = bR
		goto aP
	}
	aY = z
	goto f
aQ:
	if bb != 0 {
		goto aS
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(K)))
	bU = dZ
aT:
	d0 = *(*int32)(unsafe.Add(a, uint32(bU+G)))
	bV = d0
	goto aR
aS:
	bU = y
	goto aT
S:
	m.StepsLeft = b - 1
	d2 = Fn11114(m, B)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		l = c
		n = B
		o = A
		p = G
		q = bc
		r = z
		s = y
		t = g
		u = K
		v = 4
		goto a
	}
	az = d2
	goto T
U:
	aA = 0
	d5 = m.G1
	if d5 == 2 {
		goto aU
	}
	j = g
	L = az
	ac = aA
	bW = aA
	ad = aA
aV:
	ef = m.G1
	if ef == 2 {
		goto aW
	}
	ae = aA
aX:
	em = m.G1
	if em != 0 {
		goto aY
	}
	N = base.B2i32(j == 0)
aZ:
	en = m.G1
	if en == 0 {
		goto a0
	}
	bd = ac
	O = N
	P = ad
a1:
	ep = m.G1
	if ep == 0 {
		goto a2
	}
	bf = bd
a3:
	eq = m.G1
	bZ = 0
	if base.B2i32(eq == bZ)|base.B2i32(ae == bZ) != 0 {
		goto a4
	}
a5:
	es = m.G1
	if es == 0 {
		goto a6
	}
	b0 = bf
a7:
	et = m.G1
	if et == 0 {
		goto a8
	}
	aC = b0
a9:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(ae == 1) != 0 {
		goto ba
	}
	af = aC
bb:
	ey = m.G1
	if ey == 0 {
		goto bc
	}
bd:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(ae == 2) != 0 {
		goto be
	}
b:
	eB = m.G1
	if eB == 0 {
		goto bf
	}
	aD = af
	aE = O
	aF = P
g:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(ae == 3) != 0 {
		goto bg
	}
bh:
	eE = m.G1
	if eE == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eO = m.G1
	if eO == 1 {
		l = c
		n = B
		o = A
		p = G
		q = az
		r = z
		s = y
		t = g
		u = K
		v = 5
		goto a
	}
	bg = b4
	goto V
aU:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	eb = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	j = ea
	L = ee
	ac = eb
	bW = ec
	ad = ed
	goto aV
c:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = aJ
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aI
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 20
	b4 = 0
	goto n
aW:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	ae = el
	goto aX
aY:
	N = bW
	goto aZ
a0:
	if N != 0 {
		aD = ac
		aE = N
		aF = ad
		goto g
	}
	if j&3 != 0 {
		aD = ac
		aE = N
		aF = ad
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if eo&31 != 12 {
		aD = ac
		aE = N
		aF = ad
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bY = bX & -2
	bd = bY
	O = bY
	P = bX
	goto a1
a2:
	aB = bd
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 27874220 {
		b0 = aB
		goto a7
	}
	be = *(*int32)(unsafe.Add(a, uint32(aB+52)))
	if be != 0 {
		aB = be
		goto bj
	}
	bf = be
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5139(m, O, 27874220)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		aG = bf
		aH = O
		aI = P
		aJ = 0
		goto c
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	b1 = j + 20
	if P&1 != 0 {
		goto bk
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = eu
bl:
	aC = b2
	goto a9
bk:
	b2 = b1
	goto bl
ba:
	m.StepsLeft = b - 1
	ew = Fn9513(m, aC, L)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	ex = m.G1
	if ex == b3 {
		aG = aC
		aH = O
		aI = P
		aJ = b3
		goto c
	}
	af = ew
	goto bb
bc:
	if af != 0 {
		goto b
	}
	if L == 0 {
		goto b
	}
	if L&3 != 0 {
		goto b
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5669(m, j, L)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		aG = af
		aH = O
		aI = P
		aJ = 2
		goto c
	}
	goto b
bf:
	b4 = base.B2i32(af == 0)
	goto n
bg:
	m.StepsLeft = b - 1
	Fn5140(m, j, 25185429)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		aG = aD
		aH = aE
		aI = aF
		aJ = 3
		goto c
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ah = bg
	goto X
Y:
	b5 = eP
	goto Z
aa:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 6) != 0 {
		goto bm
	}
	b6 = B
bn:
	bh = b6
	goto ab
bm:
	m.StepsLeft = b - 1
	eS = Fn4046(m, z, B)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		l = c
		n = B
		o = A
		p = G
		q = ah
		r = z
		s = y
		t = g
		u = K
		v = 6
		goto a
	}
	b6 = eS
	goto bn
ac:
	bO = bh
	A = A + 1
	G = G + 4
	bP = ah
	goto P
ae:
	cd = 0
	ce = cd
	cf = cd
	cg = c + 20
	Q = c + 12
	goto af
ah:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = cj & 8192
	S = cj
	goto ai
aj:
	if bj == 0 {
		goto bo
	}
	cl = base.B2i32(uint32(C) < uint32(int32(uint32(S)>>15)&127))
	if uint32(C) < uint32(int32(uint32(S)>>15)&127) {
		aL = Q
		aM = cl
		aj = R
		goto j
	}
	cm = Q
	cn = cl
bp:
	bk = cm
	bl = cn
	goto ak
bo:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	eY = base.B2i32(ck <= C)
	if ck <= C {
		cm = eY
		cn = S
		goto bp
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(R)))
	aL = eZ
	aM = S
	aj = R
	goto j
al:
	e1 = m.G1
	if e1 == 2 {
		goto bq
	}
	aK = g
br:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto bs
	}
	co = 0
bt:
	if base.B2i32(e8 == 0)|base.B2i32(co == 0) != 0 {
		goto bu
	}
	cp = aK
bv:
	fi = m.G1
	if fi == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ft = m.G1
	if ft == 1 {
		l = c
		n = bk
		o = C
		p = ai
		q = bl
		r = R
		s = Q
		t = g
		u = bi
		v = 7
		goto a
	}
	bm = cr
	goto am
bq:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aK = e7
	goto br
bx:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	cq = 4
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + cq
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = aK
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + cq
	cr = 0
	goto o
bs:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	co = ff
	goto bt
bu:
	m.StepsLeft = b - 1
	fg = Fn9268(m, aK)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bx
	}
	cp = fg
	goto bv
bw:
	cr = cp
	goto o
an:
	fw = *(*int32)(unsafe.Add(a, uint32(aL+ai)))
	aN = fw
	goto ao
ap:
	aO = 0
	fy = m.G1
	if fy == 2 {
		goto by
	}
	k = g
	T = aN
	al = aO
	cs = aO
	am = aO
bz:
	fI = m.G1
	if fI == 2 {
		goto bA
	}
	an = aO
bB:
	fP = m.G1
	if fP != 0 {
		goto bC
	}
	U = base.B2i32(k == 0)
bD:
	fQ = m.G1
	if fQ == 0 {
		goto bE
	}
	bn = al
	V = U
	W = am
bF:
	fS = m.G1
	if fS == 0 {
		goto bG
	}
	bp = bn
bH:
	fT = m.G1
	cv = 0
	if base.B2i32(fT == cv)|base.B2i32(an == cv) != 0 {
		goto bI
	}
bJ:
	fV = m.G1
	if fV == 0 {
		goto bK
	}
	cw = bp
bL:
	fW = m.G1
	if fW == 0 {
		goto bM
	}
	aQ = cw
bN:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(an == 1) != 0 {
		goto bO
	}
	ao = aQ
bP:
	f1 = m.G1
	if f1 == 0 {
		goto bQ
	}
bR:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(an == 2) != 0 {
		goto bS
	}
d:
	f4 = m.G1
	if f4 == 0 {
		goto bT
	}
	aR = ao
	aS = V
	aT = W
h:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(an == 3) != 0 {
		goto bU
	}
bV:
	f7 = m.G1
	if f7 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gh = m.G1
	if gh == 1 {
		l = c
		n = aN
		o = C
		p = ai
		q = aM
		r = aj
		s = Q
		t = g
		u = bi
		v = 8
		goto a
	}
	cB = cA
	goto aq
by:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 20
	fC = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(ak)))
	fE = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	k = fD
	T = fH
	al = fE
	cs = fF
	am = fG
	goto bz
e:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = aX
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = k
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aW
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 20
	cA = 0
	goto p
bA:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	an = fO
	goto bB
bC:
	U = cs
	goto bD
bE:
	if U != 0 {
		aR = al
		aS = U
		aT = am
		goto h
	}
	if k&3 != 0 {
		aR = al
		aS = U
		aT = am
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(k)))
	if fR&31 != 12 {
		aR = al
		aS = U
		aT = am
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k+16)))
	cu = ct & -2
	bn = cu
	V = cu
	W = ct
	goto bF
bG:
	aP = bn
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 27874220 {
		cw = aP
		goto bL
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aP+52)))
	if bo != 0 {
		aP = bo
		goto bX
	}
	bp = bo
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5139(m, V, 27874220)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		aU = bp
		aV = V
		aW = W
		aX = 0
		goto e
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	cx = k + 20
	if W&1 != 0 {
		goto bY
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = fX
bZ:
	aQ = cy
	goto bN
bY:
	cy = cx
	goto bZ
bO:
	m.StepsLeft = b - 1
	fZ = Fn9513(m, aQ, T)
	a = m.M
	b = m.StepsLeft
	cz = 1
	f0 = m.G1
	if f0 == cz {
		aU = aQ
		aV = V
		aW = W
		aX = cz
		goto e
	}
	ao = fZ
	goto bP
bQ:
	if ao != 0 {
		goto d
	}
	if T == 0 {
		goto d
	}
	if T&3 != 0 {
		goto d
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5669(m, k, T)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		aU = ao
		aV = V
		aW = W
		aX = 2
		goto e
	}
	goto d
bT:
	cA = base.B2i32(ao == 0)
	goto p
bU:
	m.StepsLeft = b - 1
	Fn5140(m, k, 25185429)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		aU = aR
		aV = aS
		aW = aT
		aX = 3
		goto e
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ch = cB
	C = C + 1
	ai = ai + 4
	ci = aM
	R = aj
	goto ag
as:
	m.StepsLeft = b
	return aY
}
func Fn4309(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bs, bt, bu, bv, bw, j, bx, by, bz, bA, bB, bC, t, P, Q int32
	var R, S, T, bD, bE, bF, bG, bH, bI, bJ, u, bK, av, v, bL, bM int32
	var bN, bO, bP, w, bQ, bR, bS, bT, d, aw, ax, ay, bU, bV, bW, bX int32
	var bY, bZ, b0, U, b1, V, b2, az, aA, p, b3, x, y, g, b4, aB int32
	var b5, b6, k, b7, b8, b9, W, ca, cb, X, aC, aD, aE, cc, aF, cd int32
	var ce, aG, aH, aI, aJ, cf, cg, ch, ci, cj, ck, z, cl, cm, cn, aK int32
	var co, c, cp, A, aL, cq, cr, aM, Y, B, C, l, D, n, cs, aN int32
	var ct, Z, q, cu, aa, aO, ab, cv, aP, E, ac, ad, cw, aQ, cx, cy int32
	var ae, cz, cA, af, aR, aS, aT, aU, aV, aW, ag, ah, ai, F, cB, aX int32
	var e, aY, h, aj, cC, aZ, a0, f, a1, r, G, cD, H, ak, a2, cE int32
	var a3, cF, a4, cG, al, a5, I, a6, cH, a7, J, a8, cI, a9, ba, bb int32
	var bc, s, K, cJ, L, am, bd, cK, be, cL, bf, cM, an, bg, bh, N int32
	var bi, cN, bj, bk, bl, bm, bn, bo, bp, O, cO, cP, cQ, cR, bq, br int32
	var cS, ao, ap, aq, ar, as, at, au, cT, cU, cV, cW, cX, cY, o, cZ int32
	var c0, c1 int32
	i = 0
	bs = m.G1
	if bs == 2 {
		goto h
	}
	t = l0
	P = i
	Q = i
	R = i
	S = i
	T = i
i:
	bD = m.G1
	if bD == 2 {
		goto j
	}
	u = i
k:
	bK = m.G1
	av = 0
	if base.B2i32(bK == av)|base.B2i32(u == av) != 0 {
		goto l
	}
	c = Q
m:
	cp = m.G1
	if cp == 0 {
		goto n
	}
	B = t
	C = P
	l = R
	D = S
	n = T
o:
	cs = m.G1
	if B != 0 {
		goto p
	}
	aN = 1
q:
	if aN != 0 {
		goto r
	}
	aX = B
	e = C
	aY = l
	h = D
	aj = n
s:
	cC = m.G1
	if cC != 0 {
		goto t
	}
	aZ = e & 3
	a0 = e << 2
	f = h + a0
	a1 = 0
	if 4 <= uint32(e) {
		goto u
	}
	a5 = a1
v:
	I = h + (a0 - a5<<2) - 4
	a6 = aZ
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cH ^ -1
	a7 = a6 - 1
	if a7 != 0 {
		I = I - 4
		a6 = a7
		goto w
	}
x:
	J = h
	a8 = e
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = cI + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto z
	}
	ba = a8 - 1
	if ba != 0 {
		J = J + 4
		a8 = ba
		goto y
	}
	br = -1
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = bx
	P = bC
	Q = by
	R = bz
	S = bB
	T = bA
	goto i
b:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = au
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = at
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 24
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
	u = bJ
	goto k
l:
	v = 0
	bL = m.G1
	if bL == 2 {
		goto C
	}
	d = t
	aw = v
	ax = v
	ay = v
D:
	bU = m.G1
	if bU == 2 {
		goto E
	}
	U = v
F:
	b1 = m.G1
	if b1 == 0 {
		goto G
	}
	x = aw
	y = ax
	g = ay
H:
	b4 = m.G1
	aB = 0
	if base.B2i32(b4 == aB)|base.B2i32(U == aB) != 0 {
		goto I
	}
	k = y
J:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
	aD = d
	aE = x
L:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(U == 1) != 0 {
		goto M
	}
N:
	ce = m.G1
	if ce == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	co = m.G1
	if co == 1 {
		ao = t
		ap = P
		aq = Q
		ar = R
		as = S
		at = T
		au = 0
		goto b
	}
	c = aK
	goto m
C:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bQ
	aw = bT
	ax = bS
	ay = bR
	goto D
d:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aJ
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	aK = 0
	goto c
E:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	U = b0
	goto F
G:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V&16384 == 0 {
		goto P
	}
	az = int32(uint32(V)>>15) & 511
Q:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	p = d + 4
a:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	x = b3
	y = int32(uint32(V)>>13) & 1
	g = az
	goto H
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	az = b2
	goto Q
e:
	switch d {
	case 0:
		p = 28518452
		goto a
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if d&1 != 0 {
		goto T
	}
	aA = 28520028
U:
	p = aA
	goto a
S:
	p = 28518448
	goto a
R:
	p = 28518444
	goto a
T:
	aA = 28518380
	goto U
I:
	m.StepsLeft = b - 1
	b5 = Fn4236(m, x, g, y)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		aG = d
		aH = x
		aI = y
		aJ = 0
		goto d
	}
	k = b5
	goto J
K:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if b8&64 != 0 {
		goto V
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	W = b9
W:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ca&64 != 0 {
		goto X
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+16)))
	X = cb
Y:
	if uint32(g) < 1073741824 {
		goto Z
	}
	aD = X
	aE = W
	goto L
V:
	W = k + 12
	goto W
X:
	X = d + 12
	goto Y
Z:
	if g == 0 {
		goto f
	}
	aC = g << 2
	if aC == 0 {
		goto f
	}
	base.MemoryCopy(m, W, X, aC)
f:
	aK = k
	goto c
M:
	m.StepsLeft = b - 1
	Fn5773(m, 4, g)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cd = m.G1
	if cd == aF {
		aG = aD
		aH = aE
		aI = k
		aJ = aF
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = m.G1
	if cO == 0 {
		goto aa
	}
ab:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(u == 2) != 0 {
		goto ac
	}
	bq = O
ad:
	br = bq
	goto A
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = A & 16384
	if aL == 0 {
		goto ae
	}
	aM = c + 12
	Y = int32(uint32(A)>>15) & 511
af:
	if Y == 0 {
		goto ag
	}
	B = base.B2i32(A&8192 == 0)
	C = Y
	l = aL
	D = aM
	n = A
	goto o
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aM = cq
	Y = cr
	goto af
ag:
	m.StepsLeft = b
	return -1
p:
	aN = cs
	goto q
r:
	ct = m.G1
	if ct == 0 {
		goto ah
	}
	E = B
	ac = C
	ad = D
ai:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(u == 1) != 0 {
		goto aj
	}
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
	aT = E
	aU = l
	aV = n
am:
	aW = aT
	ag = ac
	ah = aU
	ai = ad
	F = aV
an:
	cB = m.G1
	if cB == 0 {
		bm = ag
		bn = ah
		bo = ai
		bp = F
		O = F & -8193
		goto g
	}
	aX = aW
	e = ag
	aY = ah
	h = ai
	aj = F
	goto s
ah:
	Z = C
	q = D
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = cu + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		aW = aa
		ag = Z
		ah = l
		ai = q
		F = n
		goto an
	}
	aO = q + 4
	ab = Z - 1
	if ab != 0 {
		Z = ab
		q = aO
		goto ao
	}
	if l == 0 {
		goto ap
	}
	aP = int32(uint32(n)>>15) & 511
aq:
	E = aP + 1
	ac = ab
	ad = aO
	goto ai
ap:
	cv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aP = cv
	goto aq
aj:
	m.StepsLeft = b - 1
	Fn4247(m, c, E)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cx = m.G1
	if cx == aQ {
		ao = E
		ap = ac
		aq = c
		ar = l
		as = ad
		at = n
		au = aQ
		goto b
	}
	goto ak
al:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&16384 == 0 {
		goto ar
	}
	af = c + 12
	aR = int32(uint32(ae)>>15) & 511
as:
	aS = aR<<2 + af - 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = 1
	aT = aS
	aU = af
	aV = ae
	goto am
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = cz
	aR = cA
	goto as
t:
	bk = aY
	bl = aX
at:
	bm = e
	bn = bk
	bo = h
	bp = aj
	O = bl
	goto g
u:
	r = a1
	G = f - 4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	H = -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD ^ H
	ak = 2
	a2 = f + (r^1073741822)<<(uint(ak)%32)
	cE = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cE ^ H
	a3 = f + (r^1073741821)<<(uint(ak)%32)
	cF = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cF ^ H
	a4 = f + (r^1073741820)<<(uint(ak)%32)
	cG = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cG ^ H
	al = r + 4
	if e&-4 != al {
		r = al
		G = G - 16
		goto au
	}
	if aZ == 0 {
		goto x
	}
	a5 = al
	goto v
z:
	bb = e & 3
	bc = 0
	if 4 <= uint32(e) {
		goto av
	}
	bg = bc
aw:
	bh = 2
	N = h + (e<<(uint(bh)%32) - bg<<(uint(bh)%32)) - 4
	bi = bb
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cN ^ -1
	bj = bi - 1
	if bj != 0 {
		N = N - 4
		bi = bj
		goto ax
	}
ay:
	bk = f
	bl = aj | 8192
	goto at
av:
	s = bc
	K = h + e<<2 - 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	L = -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cJ ^ L
	am = 2
	bd = f + (s^1073741822)<<(uint(am)%32)
	cK = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cK ^ L
	be = f + (s^1073741821)<<(uint(am)%32)
	cL = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cL ^ L
	bf = f + (s^1073741820)<<(uint(am)%32)
	cM = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cM ^ L
	an = s + 4
	if e&-4 != an {
		s = an
		K = K - 16
		goto az
	}
	if bb == 0 {
		goto ay
	}
	bg = an
	goto aw
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	goto ab
ac:
	m.StepsLeft = b - 1
	cQ = Fn4255(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ao = O
		ap = bm
		aq = c
		ar = bn
		as = bo
		at = bp
		au = 2
		goto b
	}
	bq = cQ
	goto ad
B:
	m.StepsLeft = b
	return br
}
func Fn4346(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a7, a8, a9, ba, bb, f, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var k, W, X, ar, Y, as, Z, aa, ab, bl, bm, bn, bo, bp, bq, br int32
	var y, bs, at, au, ac, c, bt, av, bu, bv, g, bw, aw, ax, bx, by int32
	var ad, ay, u, ae, p, af, bz, az, ag, aA, bA, aB, aC, aD, ah, E int32
	var aE, aF, q, bB, bC, aG, bD, ai, aH, aj, bE, F, G, H, r, l int32
	var z, aI, aJ, bF, bG, aK, bH, h, bI, aL, aM, bJ, bK, ak, aN, I int32
	var aO, n, aP, bL, al, J, bM, am, i, v, bN, A, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, B, s, w, x, d, o, bO, K, bP, an, aZ int32
	var bQ, L, C, bR, ao, bS, bT, t, bU, a0, bV, a1, a2, ap, a3, bW int32
	var aq, bX, bY, bZ, a4, D, b0, N, O, P, Q, R, S, T, U, V int32
	var b1, b2, b3, b4, b5, b6, j, b7, b8, b9 int32
	var a5, a6 int64
	e = 0
	a7 = m.G1
	if a7 == 2 {
		goto e
	}
	k = l0
	W = e
	X = e
	ar = e
	Y = e
	as = e
	Z = e
	aa = e
	ab = e
f:
	bl = m.G1
	if bl == 2 {
		goto g
	}
	y = e
h:
	bs = m.G1
	if bs == 0 {
		goto i
	}
	ac = ar
	c = as
j:
	bt = m.G1
	av = 0
	if base.B2i32(bt == av)|base.B2i32(y == av) != 0 {
		goto k
	}
	g = W
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	aD = g
	ah = X
	E = ac
	aE = Y
	aF = Z
	q = aa
n:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto o
	}
	if E == 0 {
		goto p
	}
	aG = 1
	bD = *(*int32)(unsafe.Add(a, uint32(ah-4)))
	ai = base.I32_clz(bD)
	aH = int32(uint32(ai) >> 3)
	aj = 0 - aH
	if q == aj {
		D = aG
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	F = aG
	G = ai
	H = aj
	r = aj - q
	l = ai & 7
	z = aH
	aI = bE & 32
q:
	if aI != 0 {
		goto r
	}
	aJ = 1
s:
	if aJ == 0 {
		B = k
		s = F
		w = G
		x = H
		d = r
		o = l
		goto b
	}
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(y == 1) != 0 {
		goto t
	}
	h = F
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	aT = k
	aU = h
	aV = G
	aW = H
	aX = r
	aY = l
w:
	B = aT
	s = aU
	w = aV
	x = aW
	d = aX
	o = aY
b:
	bO = m.G1
	if bO != 0 {
		goto x
	}
	K = base.B2i32(536870911 < uint32(d))
y:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	L = K
	C = w
A:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(y == 2) != 0 {
		goto B
	}
	t = s
C:
	bU = m.G1
	if bU == 0 {
		goto D
	}
	a2 = L
	ap = t
	a3 = C
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	aq = a2
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(y == 3) != 0 {
		goto H
	}
	a4 = ap
I:
	D = a4
a:
	b0 = m.G1
	if b0 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 36
	bb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = bc
	W = bk
	X = bd
	ar = be
	Y = bf
	as = bg
	Z = bh
	aa = bi
	ab = bj
	goto f
c:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = V
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = U
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 36
	m.StepsLeft = b
	return 0
g:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	y = br
	goto h
i:
	at = m.G0
	au = at - 16
	m.G0 = au
	ac = at
	c = au
	goto j
k:
	m.StepsLeft = b - 1
	bu = Fn7704(m, k)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		N = k
		O = W
		P = X
		Q = ac
		R = Y
		S = Z
		T = aa
		U = ab
		V = 0
		goto c
	}
	g = bu
	goto l
m:
	if g&1 != 0 {
		goto K
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if ax&16384 == 0 {
		goto L
	}
	ad = g + 12
	ay = int32(uint32(ax)>>15) & 511
M:
	u = ad
	ae = ay<<2 + ad
N:
	p = ae
	af = u - ae
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(uint32(p) <= uint32(u))
	if uint32(p) <= uint32(u) {
		aB = p
		aC = bz
		goto P
	}
	az = 4
	ag = p - az
	aA = *(*int32)(unsafe.Add(a, uint32(ag)))
	bA = base.B2i32(aA == 0)
	if aA == 0 {
		p = ag
		af = af + az
		goto O
	}
	aB = ag
	aC = bA
P:
	aD = aB
	ah = p
	E = base.B2i32(p != u)
	aE = u
	aF = aC
	q = af
	goto n
K:
	aw = g >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g>>1 ^ aw - aw
	u = c + 8
	ae = c + 12
	goto N
L:
	bx = *(*int32)(unsafe.Add(a, uint32(g+16)))
	by = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ad = bx
	ay = by
	goto M
o:
	F = aD
	G = ah
	H = E
	r = aE
	l = aF
	z = ab
	aI = E
	goto q
p:
	D = 1
	goto a
r:
	aJ = bB
	goto s
t:
	m.StepsLeft = b - 1
	bG = Fn7704(m, k)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bH = m.G1
	if bH == aK {
		N = k
		O = F
		P = G
		Q = H
		R = r
		S = l
		T = q
		U = z
		V = aK
		goto c
	}
	h = bG
	goto u
v:
	if h&1 != 0 {
		goto Q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM&16384 == 0 {
		goto R
	}
	ak = h + 12
	aN = int32(uint32(aM)>>15) & 511
S:
	I = ak
	aO = aN<<2 + ak
T:
	n = aO - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n+4) <= uint32(I) {
		i = I
		v = n
		goto d
	}
	aP = n - 4
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if bL == 0 {
		n = aP
		goto U
	}
	al = aP + 8
	J = I
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if bM != 0 {
		i = J
		v = al
		goto d
	}
	am = J + 4
	if uint32(am) < uint32(al) {
		J = am
		goto V
	}
	i = am
	v = al
d:
	bN = base.B2i32(n != i)
	if n != i {
		B = bN
		s = n
		w = i
		x = v
		d = r
		o = l
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = (A - 1) & A
	if aQ != 0 {
		B = aQ
		s = A
		w = i
		x = v
		d = r
		o = l
		goto b
	}
	aR = base.B2i32(l == 7)
	if aR == 0 {
		goto W
	}
	aS = q ^ -1
	aT = aS
	aU = A
	aV = i
	aW = v
	aX = aS - z
	aY = 0
	goto w
Q:
	aL = h >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h>>1 ^ aL - aL
	I = c + 8
	aO = c + 12
	goto T
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bK = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ak = bJ
	aN = bK
	goto S
W:
	B = aR
	s = A
	w = i
	x = v
	d = r
	o = l + 1
	goto b
x:
	K = B
	goto y
z:
	if K != 0 {
		a2 = K
		ap = s
		a3 = w
		goto E
	}
	an = d<<3 - o
	if !(uint32(an) <= 1073741823) {
		bQ = *(*int32)(unsafe.Add(a, _consts[55]))
		L = bQ
		C = an
		goto A
	}
	aZ = 1
	D = an<<(uint(aZ)%32) | aZ
	goto a
B:
	ao = 1
	m.StepsLeft = b - 1
	bS = Fn4236(m, L, ao, ao)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == ao {
		N = L
		O = s
		P = C
		Q = x
		R = d
		S = o
		T = q
		U = z
		V = 2
		goto c
	}
	t = bS
	goto C
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a0&16384 != 0 {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = C
	a1 = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = a1
	D = t
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(t))) = a0&-16744449 | 32768
	a1 = C
	goto Y
F:
	a5 = base.I64_extend_i32_u(d) << 3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a5
	a6 = a5&4294967288 - base.I64_extend_i32_u(o)
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(a6)
	if 4294967296 <= uint64(a6) {
		goto Z
	}
aa:
	aq = c + 8
	goto G
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32(d)>>29) - 1
	goto aa
H:
	m.StepsLeft = b - 1
	bY = Fn4262(m, aq, 2, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		N = aq
		O = ap
		P = a3
		Q = x
		R = d
		S = o
		T = q
		U = z
		V = 3
		goto c
	}
	a4 = bY
	goto I
J:
	m.G0 = c + 16
	m.StepsLeft = b
	return D
}
func Fn4368(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, eE, eF, eG, eH, eI, W, eJ, eK, eL, eM, X, aZ, a0, a1, eN int32
	var eO, eP, eQ, eR, eS, eT, e, eU, cp, a2, eV, eW, eX, eY, eZ, D int32
	var e0, e1, e2, e3, e4, a3, a4, Y, cq, cr, e5, e6, e7, e8, e9, fa int32
	var fb, cs, fc, fd, a5, ct, fe, ff, fg, a6, a7, fh, cu, fi, fj, cv int32
	var fk, fl, fm, fn, fo, fp, fq, E, fr, fs, ft, cw, fu, d, fv, cx int32
	var fw, fx, Z, fy, c, aa, s, fz, fA, cy, fB, r, fC, fD, cz, fE int32
	var fF, fG, fH, fI, ab, fJ, fK, fL, fM, ac, F, a8, a9, fN, fO, fP int32
	var fQ, fR, fS, fT, ad, fU, cA, cB, fV, fW, ae, fX, fY, cC, fZ, ba int32
	var f0, cD, f1, bb, bc, bd, f2, f3, f4, f5, f6, f7, af, f8, f9, ga int32
	var gb, gc, gd, ag, ge, gf, gg, gh, gi, gj, gk, gl, ah, gm, gn, gp int32
	var gq, gr, gs, gt, gu, cE, cF, gv, gw, cG, gx, gy, gz, gA, gB, gC int32
	var cH, gD, gE, gF, gG, gH, cI, gI, ai, gJ, gK, gL, gM, gN, gO, be int32
	var gP, gQ, gR, bf, aj, G, gS, gT, gU, gV, gW, gX, gY, ak, gZ, cJ int32
	var g0, g1, al, g2, g3, cK, g4, bg, g5, g6, bh, bi, bj, g7, g8, g9 int32
	var ha, hb, hc, bk, hd, he, hf, hg, hh, hi, am, an, hj, bl, hk, hl int32
	var hm, hn, ho, bm, hp, hq, hr, o, cL, cM, hs, ht, hu, hv, hw, hx int32
	var hy, bn, hz, cN, hA, cO, hB, ao, t, hC, cP, hD, hE, k, hF, hG int32
	var hH, cQ, bo, hI, cR, hJ, hK, cS, cT, cU, cV, hL, hM, hN, hO, hP int32
	var hQ, bp, hR, hS, hT, bq, hU, br, hV, hW, ap, H, hX, bs, hY, hZ int32
	var h0, h1, h2, bt, h3, h4, h5, p, cW, cX, h6, h7, h8, h9, ia, ib int32
	var ic, bu, id, cY, ie, cZ, ig, aq, u, ih, c0, ii, ij, l, ik, il int32
	var im, c1, bv, in, c2, io, ip, c3, c4, c5, c6, iq, ir, is, it, iu int32
	var iv, bw, iw, ix, iy, bx, iz, ar, iA, iB, v, iC, iD, iE, iF, iG int32
	var I, iH, iI, iJ, iK, iL, c7, c8, c9, by, as, iM, iN, iO, iP, iQ int32
	var iR, iS, at, iT, iU, da, iV, iW, J, au, av, iX, db, iY, dc, iZ int32
	var i0, bz, i1, aw, i2, dd, ax, i3, i4, de, i5, K, i6, df, dg, bA int32
	var bB, i7, i8, i9, dh, ja, di, jb, bC, bD, bE, bF, jc, jd, je, jf int32
	var jg, jh, L, ji, jj, jk, dj, jl, bG, jm, jn, ay, az, jo, bH, jp int32
	var jq, jr, js, jt, bI, ju, jv, jw, q, dk, dl, jx, jy, jz, jA, jB int32
	var jC, jD, bJ, jE, dm, jF, dn, jG, aA, w, jH, do, jI, jJ, n, jK int32
	var jL, jM, dp, bK, jN, dq, jO, jP, dr, ds, dt, du, jQ, jR, jS, jT int32
	var jU, jV, bL, jW, jX, jY, bM, jZ, aB, j0, N, j1, x, j2, j3, j4 int32
	var j5, j6, O, j7, j8, j9, ka, kb, dv, dw, dx, bN, aC, kc, kd, ke int32
	var kf, kg, kh, ki, aD, kj, kk, dy, kl, km, P, aE, aF, kn, dz, ko int32
	var dA, kp, kq, bO, kr, aG, ks, dB, aH, kt, ku, dC, kv, Q, kw, dD int32
	var dE, bP, bQ, kx, ky, kz, dF, kA, dG, kB, bR, bS, bT, bU, kC, kD int32
	var kE, kF, kG, kH, R, kI, kJ, kK, dH, kL, aI, kM, kN, bV, kO, kP int32
	var kQ, kR, kS, dI, kT, kU, bW, bX, kV, kW, kX, kY, kZ, k0, k1, bY int32
	var k2, dJ, k3, k4, bZ, k5, k6, dK, k7, y, k8, dL, dM, k9, la, lb int32
	var lc, ld, le, dN, lf, lg, lh, dO, li, b0, lj, lk, aJ, aK, ll, b1 int32
	var lm, ln, lo, lp, lq, dP, lr, ls, z, dQ, lt, lu, lv, lw, lx, ly int32
	var lz, b2, lA, dR, aL, dS, lB, aM, lC, dT, lD, lE, b3, lF, S, dU int32
	var lG, lH, b4, lI, lJ, dV, lK, dW, lL, dX, dY, dZ, lM, lN, lO, lP int32
	var lQ, lR, d0, lS, lT, lU, b5, lV, b6, lW, lX, aN, aO, lY, b7, lZ int32
	var l1, l2, l3, l4, d1, l5, l6, A, d2, l7, l8, l9, ma, mb, mc, md int32
	var b8, me, d3, aP, d4, mf, aQ, mg, d5, mh, mi, b9, mj, T, d6, mk int32
	var ml, ca, mm, mn, d7, mo, d8, mp, d9, ea, eb, mq, mr, ms, mt, mu int32
	var mv, ec, mw, mx, my, cb, mz, aR, mA, aS, mB, cc, mC, mD, mE, mF int32
	var mG, ed, mH, mI, cd, ce, mJ, mK, mL, mM, mN, mO, mP, cf, mQ, ee int32
	var mR, mS, cg, mT, mU, ef, mV, B, mW, eg, eh, mX, mY, mZ, m0, m1 int32
	var m2, ei, m3, m4, m5, ej, m6, aT, m7, aU, m8, ek, m9, na, nb, nc int32
	var nd, ne, nf, el, ng, nh, ni, nj, nk, nl, nm, em, nn, no, aV, np int32
	var en, nq, nr, ch, ns, nt, nu, nv, nw, nx, eo, ny, nz, nA, nB, nC int32
	var ep, nD, aW, nE, U, nF, eq, nG, nH, nI, nJ, nK, nL, nM, er, nN int32
	var nO, nP, nQ, nR, nS, nT, es, nU, nV, aX, nW, et, nX, nY, ci, nZ int32
	var n0, n1, n2, n3, n4, eu, n5, n6, n7, n8, n9, ev, oa, cj, ob, oc int32
	var ck, od, oe, of, og, oh, ew, oi, oj, cl, cm, ok, ol, om, on, oo int32
	var op, oq, cn, or, ex, os, ot, co, ou, ov, ey, ow, C, ox, ez, eA int32
	var oy, oz, oA, oB, oC, oD, eB, oE, oF, oG, eC, oH, eD, oI, oJ, f int32
	var g, h, i, j, oK, oL, oM, oN, oO, oP, aY, oQ, oR, oS int32
	V = 0
	eE = m.G1
	if eE == 2 {
		goto D
	}
	X = l0
	aZ = V
	a0 = V
	a1 = V
E:
	eN = m.G1
	if eN == 2 {
		goto F
	}
	e = V
G:
	eU = m.G1
	cp = 0
	if base.B2i32(eU == cp)|base.B2i32(e == cp) != 0 {
		goto H
	}
	d = a1
I:
	fv = m.G1
	if fv == 0 {
		goto J
	}
	c = X
	aa = aZ
	s = a0
K:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
	r = aa
M:
	fC = m.G1
	if fC == 0 {
		goto N
	}
O:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
Q:
	gc = m.G1
	if gc == 0 {
		goto R
	}
	ag = s
S:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
	ai = ag
U:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
W:
	hh = m.G1
	if hh == 0 {
		goto X
	}
	am = r
	an = ai
Y:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	br = am
aa:
	hV = m.G1
	if hV == 0 {
		goto ab
	}
	ap = br
	H = an
ac:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 6) != 0 {
		goto ad
	}
	ar = ap
ae:
	iA = m.G1
	if iA == 0 {
		goto af
	}
ag:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
	bG = H
ai:
	jm = m.G1
	if jm == 0 {
		goto aj
	}
	ay = ar
	az = bG
ak:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
	aB = ay
am:
	j0 = m.G1
	if j0 == 0 {
		goto an
	}
	N = az
ao:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
	aI = aB
aq:
	kM = m.G1
	if kM == 0 {
		goto ar
	}
as:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
	b0 = N
au:
	lj = m.G1
	if lj == 0 {
		goto av
	}
	aJ = aI
	aK = b0
aw:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(e == 11) != 0 {
		goto ax
	}
	b6 = aJ
ay:
	lW = m.G1
	if lW == 0 {
		goto az
	}
	aN = b6
	aO = aK
aA:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(e == 12) != 0 {
		goto aB
	}
	aR = aN
aC:
	mA = m.G1
	if mA == 0 {
		goto aD
	}
	aS = aO
aE:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(e == 13) != 0 {
		goto aF
	}
	aT = aR
aG:
	m7 = m.G1
	if m7 == 0 {
		goto aH
	}
	aU = aS
aI:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(e == 14) != 0 {
		goto aJ
	}
	aW = aT
aK:
	nE = m.G1
	if nE == 0 {
		goto aL
	}
	U = aU
aM:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(e == 15) != 0 {
		goto aN
	}
	cj = aW
aO:
	ob = m.G1
	if ob == 0 {
		goto aP
	}
aQ:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(e == 16) != 0 {
		goto aR
	}
	eD = U
aS:
	oI = m.G1
	if oI == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 16
	eI = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(W)))
	eK = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = eJ
	aZ = eM
	a0 = eK
	a1 = eL
	goto E
a:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = j
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + 4
	oP = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = f
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = i
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 16
	m.StepsLeft = b
	return 0
F:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	e = eT
	goto G
H:
	a2 = 0
	eV = m.G1
	if eV == 2 {
		goto aU
	}
	a3 = X
	a4 = 76
	Y = 27758636
	cq = a2
	cr = a2
aV:
	e5 = m.G1
	if e5 == 2 {
		goto aW
	}
	cs = a2
aX:
	fc = m.G1
	if fc == 0 {
		goto aY
	}
	a6 = cq
	a7 = cr
aZ:
	fh = m.G1
	cu = 0
	if base.B2i32(fh == cu)|base.B2i32(cs == cu) != 0 {
		goto a0
	}
	cv = Y
a1:
	fk = m.G1
	if fk == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fu = m.G1
	if fu == 1 {
		f = X
		g = aZ
		h = a0
		i = a1
		j = 0
		goto a
	}
	d = cw
	goto I
aU:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 20
	eZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(D)))
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	a3 = e0
	a4 = e1
	Y = e2
	cq = e4
	cr = e3
	goto aV
a3:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = a6
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 20
	cw = 0
	goto k
aW:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cs = fb
	goto aX
aY:
	fd = m.G0
	a5 = fd - 16
	m.G0 = a5
	m.StepsLeft = b - 1
	ct = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ct
	fe = *(*int32)(unsafe.Add(a, uint32(ct+28)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+12)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+328)))
	a6 = fg
	a7 = a5
	goto aZ
a0:
	m.StepsLeft = b - 1
	fi = Fn5676(m, a6, a3, a4, Y)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto a3
	}
	cv = fi
	goto a1
a2:
	m.G0 = a7 + 16
	cw = cv
	goto k
J:
	cx = d + 20
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if fw&1 == 0 {
		goto a4
	}
	Z = cx
a5:
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	fy = *(*int32)(unsafe.Add(a, _consts[56]))
	c = Z
	aa = fy
	s = Z + 8
	goto K
a4:
	fx = *(*int32)(unsafe.Add(a, uint32(cx)))
	Z = fx
	goto a5
L:
	m.StepsLeft = b - 1
	fA = Fn7668(m, aa)
	a = m.M
	b = m.StepsLeft
	cy = 1
	fB = m.G1
	if fB == cy {
		f = c
		g = aa
		h = s
		i = d
		j = cy
		goto a
	}
	r = fA
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	goto O
P:
	cz = 0
	fE = m.G1
	if fE == 2 {
		goto a6
	}
	ac = r
	F = 25200457
	a8 = 2097
	a9 = cz
a7:
	fN = m.G1
	if fN == 2 {
		goto a8
	}
	ad = cz
a9:
	fU = m.G1
	cA = 0
	if base.B2i32(fU == cA)|base.B2i32(ad == cA) != 0 {
		goto ba
	}
	ae = ac
bb:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(ad == 1) != 0 {
		goto bc
	}
	ba = F
bd:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(ad == 2) != 0 {
		goto be
	}
l:
	gb = m.G1
	if gb == 1 {
		f = c
		g = r
		h = s
		i = d
		j = 2
		goto a
	}
	goto Q
a6:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 16
	fI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	fK = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = fJ
	F = fK
	a8 = fL
	a9 = fM
	goto a7
b:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = bd
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bb
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = a9
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	goto l
a8:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	ad = fT
	goto a9
ba:
	cB = 0
	m.StepsLeft = b - 1
	fV = Fn4464(m, ac, cB, 10)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		bb = ac
		bc = F
		bd = cB
		goto b
	}
	ae = fV
	goto bb
bc:
	m.StepsLeft = b - 1
	fY = Fn10028(m, F)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fZ = m.G1
	if fZ == cC {
		bb = ae
		bc = F
		bd = cC
		goto b
	}
	ba = fY
	goto bd
be:
	cD = 1
	m.StepsLeft = b - 1
	Fn10995(m, ae, ba, a8, a9, cD)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == cD {
		bb = ae
		bc = ba
		bd = 2
		goto b
	}
	goto l
R:
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = gd
	goto S
T:
	gf = m.G1
	if gf == 2 {
		goto bf
	}
	ah = ag
bg:
	gm = m.G1
	gn = m.G1
	if gn == 2 {
		goto bh
	}
	cE = 0
bi:
	if base.B2i32(gm == 0)|base.B2i32(cE == 0) != 0 {
		goto bj
	}
	cG = ah
bk:
	gx = m.G1
	if gx == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gI = m.G1
	if gI == 1 {
		f = c
		g = r
		h = ag
		i = d
		j = 3
		goto a
	}
	ai = cI
	goto U
bf:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	ah = gl
	goto bg
bm:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cH = 4
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + cH
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = ah
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + cH
	cI = 0
	goto m
bh:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cE = gu
	goto bi
bj:
	cF = 1
	m.StepsLeft = b - 1
	gv = Fn4464(m, ah, cF, 10)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == cF {
		goto bm
	}
	cG = gv
	goto bk
bl:
	cI = cG
	goto m
V:
	gK = m.G1
	if gK == 2 {
		goto bn
	}
	bf = ai
	aj = 25186426
	G = 25200457
bo:
	gS = m.G1
	if gS == 2 {
		goto bp
	}
	ak = 0
bq:
	gZ = m.G1
	cJ = 0
	if base.B2i32(gZ == cJ)|base.B2i32(ak == cJ) != 0 {
		goto br
	}
	al = aj
bs:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(ak == 1) != 0 {
		goto bt
	}
	bg = G
bu:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(ak == 2) != 0 {
		goto bv
	}
n:
	hg = m.G1
	if hg == 1 {
		f = c
		g = r
		h = ai
		i = d
		j = 4
		goto a
	}
	goto W
bn:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 12
	gO = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(be)))
	gQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bf = gP
	aj = gQ
	G = gR
	goto bo
c:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = bj
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bf
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bi
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	goto n
bp:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	ak = gY
	goto bq
br:
	m.StepsLeft = b - 1
	g0 = Fn10028(m, aj)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		bh = aj
		bi = G
		bj = 0
		goto c
	}
	al = g0
	goto bs
bt:
	m.StepsLeft = b - 1
	g3 = Fn10028(m, G)
	a = m.M
	b = m.StepsLeft
	cK = 1
	g4 = m.G1
	if g4 == cK {
		bh = al
		bi = G
		bj = cK
		goto c
	}
	bg = g3
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn11058(m, bf, al, bg)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		bh = al
		bi = bg
		bj = 2
		goto c
	}
	goto n
X:
	hi = *(*int32)(unsafe.Add(a, _consts[57]))
	am = hi
	an = c + 12
	goto Y
Z:
	bl = 0
	hk = m.G1
	if hk == 2 {
		goto bw
	}
	o = am
	cL = bl
	cM = bl
bx:
	hs = m.G1
	if hs == 2 {
		goto by
	}
	bn = bl
bz:
	hz = m.G1
	if hz == 0 {
		goto bA
	}
	ao = cL
	t = cM
bB:
	hC = m.G1
	cP = 0
	if base.B2i32(hC == cP)|base.B2i32(bn == cP) != 0 {
		goto bC
	}
	k = ao
bD:
	hF = m.G1
	if hF == 0 {
		goto bE
	}
	bo = o
bF:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(bn == 1) != 0 {
		goto bG
	}
bH:
	hK = m.G1
	if hK == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hU = m.G1
	if hU == 1 {
		f = c
		g = am
		h = an
		i = d
		j = 5
		goto a
	}
	br = bq
	goto aa
bw:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bm)))
	hq = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	o = hp
	cL = hr
	cM = hq
	goto bx
o:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = cV
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cT
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = t
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	bq = 0
	goto d
by:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bn = hy
	goto bz
bA:
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	if cN&8192 != 0 {
		goto bJ
	}
	hA = *(*int32)(unsafe.Add(a, uint32(o+12)))
	cO = hA
bK:
	hB = *(*int32)(unsafe.Add(a, _consts[52]))
	ao = hB
	t = cO
	goto bB
bJ:
	cO = int32(uint32(cN)>>15) & 127
	goto bK
bC:
	m.StepsLeft = b - 1
	hD = Fn4026(m, ao, t)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		cT = o
		cU = ao
		cV = 0
		goto o
	}
	k = hD
	goto bD
bE:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if hG&32 != 0 {
		goto bL
	}
	hH = *(*int32)(unsafe.Add(a, uint32(o+20)))
	cQ = hH
bM:
	bo = cQ
	goto bF
bL:
	cQ = o + 12
	goto bM
bG:
	m.StepsLeft = b - 1
	Fn4030(m, k, 0, t, bo, k)
	a = m.M
	b = m.StepsLeft
	cR = 1
	hJ = m.G1
	if hJ == cR {
		cT = bo
		cU = k
		cV = cR
		goto o
	}
	goto bH
bI:
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	if cS&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(k+12))) = t
		bq = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cS&-4161537 | t<<15
	bq = k
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(an))) = br
	hW = *(*int32)(unsafe.Add(a, _consts[58]))
	ap = hW
	H = c + 24
	goto ac
ad:
	bs = 0
	hY = m.G1
	if hY == 2 {
		goto bN
	}
	p = ap
	cW = bs
	cX = bs
bO:
	h6 = m.G1
	if h6 == 2 {
		goto bP
	}
	bu = bs
bQ:
	id = m.G1
	if id == 0 {
		goto bR
	}
	aq = cW
	u = cX
bS:
	ih = m.G1
	c0 = 0
	if base.B2i32(ih == c0)|base.B2i32(bu == c0) != 0 {
		goto bT
	}
	l = aq
bU:
	ik = m.G1
	if ik == 0 {
		goto bV
	}
	bv = p
bW:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bu == 1) != 0 {
		goto bX
	}
bY:
	ip = m.G1
	if ip == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	iz = m.G1
	if iz == 1 {
		f = c
		g = ap
		h = H
		i = d
		j = 6
		goto a
	}
	ar = bx
	goto ae
bN:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	h4 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	p = h3
	cW = h5
	cX = h4
	goto bO
p:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = c6
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c4
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = u
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 12
	bx = 0
	goto e
bP:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	bu = ic
	goto bQ
bR:
	cY = *(*int32)(unsafe.Add(a, uint32(p)))
	if cY&8192 != 0 {
		goto b0
	}
	ie = *(*int32)(unsafe.Add(a, uint32(p+12)))
	cZ = ie
b1:
	ig = *(*int32)(unsafe.Add(a, _consts[52]))
	aq = ig
	u = cZ
	goto bS
b0:
	cZ = int32(uint32(cY)>>15) & 127
	goto b1
bT:
	m.StepsLeft = b - 1
	ii = Fn4026(m, aq, u)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		c4 = p
		c5 = aq
		c6 = 0
		goto p
	}
	l = ii
	goto bU
bV:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if il&32 != 0 {
		goto b2
	}
	im = *(*int32)(unsafe.Add(a, uint32(p+20)))
	c1 = im
b3:
	bv = c1
	goto bW
b2:
	c1 = p + 12
	goto b3
bX:
	m.StepsLeft = b - 1
	Fn4030(m, l, 0, u, bv, l)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	io = m.G1
	if io == c2 {
		c4 = bv
		c5 = l
		c6 = c2
		goto p
	}
	goto bY
bZ:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c3&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l+12))) = u
		bx = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c3&-4161537 | u<<15
	bx = l
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(H))) = ar
	goto ag
ah:
	v = 0
	iC = m.G1
	if iC == 2 {
		goto b4
	}
	c7 = v
	c8 = v
	c9 = v
	by = v
	as = v
b5:
	iM = m.G1
	if iM == 2 {
		goto b6
	}
	at = v
b7:
	iT = m.G1
	if iT == 0 {
		goto b8
	}
	J = c7
	au = c8
	av = c9
b9:
	iX = m.G1
	if au != 0 {
		goto ca
	}
	db = 1
cb:
	if db != 0 {
		goto cc
	}
	aw = J
cd:
	i2 = m.G1
	if i2 == 0 {
		goto ce
	}
	ax = au
cf:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(at == 1) != 0 {
		goto cg
	}
	K = aw
ch:
	i6 = m.G1
	if i6 == 0 {
		goto ci
	}
	bA = ax
	bB = as
cj:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(at == 2) != 0 {
		goto ck
	}
	dh = by
cl:
	ja = m.G1
	if ja == 0 {
		goto cm
	}
cn:
	di = K
co:
	jb = m.G1
	if jb == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jl = m.G1
	if jl == 1 {
		f = c
		g = ar
		h = H
		i = d
		j = 7
		goto a
	}
	bG = dj
	goto ai
b4:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 20
	iG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(I)))
	iI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c7 = iH
	c8 = iL
	c9 = iI
	by = iK
	as = iJ
	goto b5
f:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = bF
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bC
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = by
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 20
	dj = 0
	goto q
b6:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	at = iS
	goto b7
b8:
	iU = m.G0
	da = iU - 16
	m.G0 = da
	iV = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	iW = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	J = iV
	au = base.B2i32(iW == 0)
	av = da
	goto b9
ca:
	db = iX
	goto cb
cc:
	iY = m.G1
	dc = 0
	if base.B2i32(iY == dc)|base.B2i32(at == dc) != 0 {
		goto cq
	}
	bz = J
cr:
	i1 = m.G1
	if i1 == 0 {
		di = bz
		goto co
	}
	aw = bz
	goto cd
cq:
	m.StepsLeft = b - 1
	iZ = Fn5665(m, J, 8199, 24)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		bC = J
		bD = au
		bE = as
		bF = 0
		goto f
	}
	bz = iZ
	goto cr
ce:
	m.StepsLeft = b - 1
	dd = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dd
	ax = dd
	goto cf
cg:
	m.StepsLeft = b - 1
	i4 = Fn5664(m, ax, aw, 7, 24)
	a = m.M
	b = m.StepsLeft
	de = 1
	i5 = m.G1
	if i5 == de {
		bC = aw
		bD = ax
		bE = as
		bF = de
		goto f
	}
	K = i4
	goto ch
ci:
	df = K + 20
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = K + 12
	*(*int64)(unsafe.Add(a, uint32(dg))) = 0
	bA = df
	bB = dg
	goto cj
ck:
	m.StepsLeft = b - 1
	i8 = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		bC = K
		bD = bA
		bE = bB
		bF = 2
		goto f
	}
	dh = i8
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	*(*int32)(unsafe.Add(a, uint32(bA))) = dh
	goto cn
cp:
	m.G0 = av + 16
	dj = di
	goto q
aj:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bG
	jn = *(*int32)(unsafe.Add(a, _consts[59]))
	ay = jn
	az = c + 32
	goto ak
al:
	bH = 0
	jp = m.G1
	if jp == 2 {
		goto cs
	}
	q = ay
	dk = bH
	dl = bH
ct:
	jx = m.G1
	if jx == 2 {
		goto cu
	}
	bJ = bH
cv:
	jE = m.G1
	if jE == 0 {
		goto cw
	}
	aA = dk
	w = dl
cx:
	jH = m.G1
	do = 0
	if base.B2i32(jH == do)|base.B2i32(bJ == do) != 0 {
		goto cy
	}
	n = aA
cz:
	jK = m.G1
	if jK == 0 {
		goto cA
	}
	bK = q
cB:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(bJ == 1) != 0 {
		goto cC
	}
cD:
	jP = m.G1
	if jP == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jZ = m.G1
	if jZ == 1 {
		f = c
		g = ay
		h = az
		i = d
		j = 8
		goto a
	}
	aB = bM
	goto am
cs:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 12
	jt = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(bI)))
	jv = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	q = ju
	dk = jw
	dl = jv
	goto ct
r:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = du
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ds
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = w
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 12
	bM = 0
	goto g
cu:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	bJ = jD
	goto cv
cw:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if dm&8192 != 0 {
		goto cF
	}
	jF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	dn = jF
cG:
	jG = *(*int32)(unsafe.Add(a, _consts[52]))
	aA = jG
	w = dn
	goto cx
cF:
	dn = int32(uint32(dm)>>15) & 127
	goto cG
cy:
	m.StepsLeft = b - 1
	jI = Fn4026(m, aA, w)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		ds = q
		dt = aA
		du = 0
		goto r
	}
	n = jI
	goto cz
cA:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if jL&32 != 0 {
		goto cH
	}
	jM = *(*int32)(unsafe.Add(a, uint32(q+20)))
	dp = jM
cI:
	bK = dp
	goto cB
cH:
	dp = q + 12
	goto cI
cC:
	m.StepsLeft = b - 1
	Fn4030(m, n, 0, w, bK, n)
	a = m.M
	b = m.StepsLeft
	dq = 1
	jO = m.G1
	if jO == dq {
		ds = bK
		dt = n
		du = dq
		goto r
	}
	goto cD
cE:
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	if dr&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(n+12))) = w
		bM = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dr&-4161537 | w<<15
	bM = n
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
	N = c + 36
	goto ao
ap:
	x = 0
	j2 = m.G1
	if j2 == 2 {
		goto cJ
	}
	dv = x
	dw = x
	dx = x
	bN = x
	aC = x
cK:
	kc = m.G1
	if kc == 2 {
		goto cL
	}
	aD = x
cM:
	kj = m.G1
	if kj == 0 {
		goto cN
	}
	P = dv
	aE = dw
	aF = dx
cO:
	kn = m.G1
	if aE != 0 {
		goto cP
	}
	dz = 1
cQ:
	if dz != 0 {
		goto cR
	}
	aG = P
cS:
	ks = m.G1
	if ks == 0 {
		goto cT
	}
	aH = aE
cU:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(aD == 1) != 0 {
		goto cV
	}
	Q = aG
cW:
	kw = m.G1
	if kw == 0 {
		goto cX
	}
	bP = aH
	bQ = aC
cY:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(aD == 2) != 0 {
		goto cZ
	}
	dF = bN
c0:
	kA = m.G1
	if kA == 0 {
		goto c1
	}
c2:
	dG = Q
c3:
	kB = m.G1
	if kB == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kL = m.G1
	if kL == 1 {
		f = c
		g = aB
		h = N
		i = d
		j = 9
		goto a
	}
	aI = dH
	goto aq
cJ:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 20
	j6 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(O)))
	j8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	j9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(O)+16))
	kb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dv = j7
	dw = kb
	dx = j8
	bN = ka
	aC = j9
	goto cK
h:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = bU
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bN
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 20
	dH = 0
	goto s
cL:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	aD = ki
	goto cM
cN:
	kk = m.G0
	dy = kk - 16
	m.G0 = dy
	kl = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	km = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	P = kl
	aE = base.B2i32(km == 0)
	aF = dy
	goto cO
cP:
	dz = kn
	goto cQ
cR:
	ko = m.G1
	dA = 0
	if base.B2i32(ko == dA)|base.B2i32(aD == dA) != 0 {
		goto c5
	}
	bO = P
c6:
	kr = m.G1
	if kr == 0 {
		dG = bO
		goto c3
	}
	aG = bO
	goto cS
c5:
	m.StepsLeft = b - 1
	kp = Fn5665(m, P, 8199, 24)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		bR = P
		bS = aE
		bT = aC
		bU = 0
		goto h
	}
	bO = kp
	goto c6
cT:
	m.StepsLeft = b - 1
	dB = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = dB
	aH = dB
	goto cU
cV:
	m.StepsLeft = b - 1
	ku = Fn5664(m, aH, aG, 7, 24)
	a = m.M
	b = m.StepsLeft
	dC = 1
	kv = m.G1
	if kv == dC {
		bR = aG
		bS = aH
		bT = aC
		bU = dC
		goto h
	}
	Q = ku
	goto cW
cX:
	dD = Q + 20
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = Q + 12
	*(*int64)(unsafe.Add(a, uint32(dE))) = 0
	bP = dD
	bQ = dE
	goto cY
cZ:
	m.StepsLeft = b - 1
	ky = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		bR = Q
		bS = bP
		bT = bQ
		bU = 2
		goto h
	}
	dF = ky
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = dF
	goto c2
c4:
	m.G0 = aF + 16
	dH = dG
	goto s
ar:
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	goto as
at:
	bV = 0
	kO = m.G1
	if kO == 2 {
		goto c7
	}
	bW = bV
	bX = bV
c8:
	kV = m.G1
	if kV == 2 {
		goto c9
	}
	bY = bV
da:
	k2 = m.G1
	dJ = 0
	if base.B2i32(k2 == dJ)|base.B2i32(bY == dJ) != 0 {
		goto db
	}
	bZ = bX
dc:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(bY == 1) != 0 {
		goto dd
	}
	y = bW
de:
	k8 = m.G1
	if k8 == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	li = m.G1
	if li == 1 {
		f = c
		g = aI
		h = N
		i = d
		j = 10
		goto a
	}
	b0 = dO
	goto au
c7:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 8
	kS = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(dI)))
	kU = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	bW = kT
	bX = kU
	goto c8
u:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = dM
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bW
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = dL
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 8
	dO = 0
	goto t
c9:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	bY = k1
	goto da
db:
	m.StepsLeft = b - 1
	k3 = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		dL = bX
		dM = 0
		goto u
	}
	bZ = k3
	goto dc
dd:
	m.StepsLeft = b - 1
	k6 = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	dK = 1
	k7 = m.G1
	if k7 == dK {
		dL = bZ
		dM = dK
		goto u
	}
	y = k6
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bZ
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 27875776
	*(*int64)(unsafe.Add(a, uint32(y))) = 770
	dO = y
	goto t
av:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+48))) = b0
	lk = *(*int32)(unsafe.Add(a, _consts[60]))
	aJ = lk
	aK = c + 40
	goto aw
ax:
	b1 = 0
	lm = m.G1
	if lm == 2 {
		goto dg
	}
	z = aJ
	dQ = b1
dh:
	lt = m.G1
	if lt == 2 {
		goto di
	}
	b2 = b1
dj:
	lA = m.G1
	if lA == 0 {
		goto dk
	}
	aL = dQ
	dS = b1
dl:
	lB = m.G1
	if lB == 0 {
		goto dm
	}
	aM = aL
dn:
	lC = m.G1
	dT = 0
	if base.B2i32(lC == dT)|base.B2i32(b2 == dT) != 0 {
		goto do
	}
	b3 = z
dp:
	lF = m.G1
	if lF == 0 {
		goto dq
	}
	S = b3
	dU = aM
dr:
	lG = m.G1
	if lG == 0 {
		goto ds
	}
	b4 = dU
dt:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(b2 == 1) != 0 {
		goto du
	}
	dW = S
dv:
	lL = m.G1
	if lL == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lV = m.G1
	if lV == 1 {
		f = c
		g = aJ
		h = aK
		i = d
		j = 11
		goto a
	}
	b6 = b5
	goto ay
dg:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 8
	lq = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(dP)))
	ls = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	z = lr
	dQ = ls
	goto dh
v:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = dZ
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = dX
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = dY
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 8
	b5 = 0
	goto i
di:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	b2 = lz
	goto dj
dk:
	dR = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = dR
	dS = dR & 32768
	goto dl
dm:
	if dS != 0 {
		S = z
		dU = aL
		goto dr
	}
	aM = int32(uint32(aL)>>16) & 15
	goto dn
do:
	m.StepsLeft = b - 1
	lD = Fn6033(m, z, aM)
	a = m.M
	b = m.StepsLeft
	lE = m.G1
	if lE == 1 {
		dX = z
		dY = aM
		dZ = 0
		goto v
	}
	b3 = lD
	goto dp
dq:
	b5 = b3
	goto i
ds:
	lH = *(*int32)(unsafe.Add(a, uint32(S+28)))
	b4 = lH
	goto dt
du:
	m.StepsLeft = b - 1
	lJ = Fn6033(m, S, b4)
	a = m.M
	b = m.StepsLeft
	dV = 1
	lK = m.G1
	if lK == dV {
		dX = S
		dY = b4
		dZ = dV
		goto v
	}
	dW = lJ
	goto dv
dw:
	b5 = dW
	goto i
az:
	*(*int32)(unsafe.Add(a, uint32(aK))) = b6
	lX = *(*int32)(unsafe.Add(a, _consts[61]))
	aN = lX
	aO = c + 44
	goto aA
aB:
	b7 = 0
	lZ = m.G1
	if lZ == 2 {
		goto dx
	}
	A = aN
	d2 = b7
dy:
	l7 = m.G1
	if l7 == 2 {
		goto dz
	}
	b8 = b7
dA:
	me = m.G1
	if me == 0 {
		goto dB
	}
	aP = d2
	d4 = b7
dC:
	mf = m.G1
	if mf == 0 {
		goto dD
	}
	aQ = aP
dE:
	mg = m.G1
	d5 = 0
	if base.B2i32(mg == d5)|base.B2i32(b8 == d5) != 0 {
		goto dF
	}
	b9 = A
dG:
	mj = m.G1
	if mj == 0 {
		goto dH
	}
	T = b9
	d6 = aQ
dI:
	mk = m.G1
	if mk == 0 {
		goto dJ
	}
	ca = d6
dK:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(b8 == 1) != 0 {
		goto dL
	}
	d8 = T
dM:
	mp = m.G1
	if mp == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	mz = m.G1
	if mz == 1 {
		f = c
		g = aN
		h = aO
		i = d
		j = 12
		goto a
	}
	aR = cb
	goto aC
dx:
	l1 = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3 - 8
	l4 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(d1)))
	l6 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	A = l5
	d2 = l6
	goto dy
w:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = eb
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = d9
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = ea
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 8
	cb = 0
	goto j
dz:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	b8 = md
	goto dA
dB:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	aP = d3
	d4 = d3 & 32768
	goto dC
dD:
	if d4 != 0 {
		T = A
		d6 = aP
		goto dI
	}
	aQ = int32(uint32(aP)>>16) & 15
	goto dE
dF:
	m.StepsLeft = b - 1
	mh = Fn6033(m, A, aQ)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		d9 = A
		ea = aQ
		eb = 0
		goto w
	}
	b9 = mh
	goto dG
dH:
	cb = b9
	goto j
dJ:
	ml = *(*int32)(unsafe.Add(a, uint32(T+28)))
	ca = ml
	goto dK
dL:
	m.StepsLeft = b - 1
	mn = Fn6033(m, T, ca)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	mo = m.G1
	if mo == d7 {
		d9 = T
		ea = ca
		eb = d7
		goto w
	}
	d8 = mn
	goto dM
dN:
	cb = d8
	goto j
aD:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aR
	aS = c + 52
	goto aE
aF:
	cc = 0
	mC = m.G1
	if mC == 2 {
		goto dO
	}
	cd = cc
	ce = cc
dP:
	mJ = m.G1
	if mJ == 2 {
		goto dQ
	}
	cf = cc
dR:
	mQ = m.G1
	ee = 0
	if base.B2i32(mQ == ee)|base.B2i32(cf == ee) != 0 {
		goto dS
	}
	cg = ce
dT:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(cf == 1) != 0 {
		goto dU
	}
	B = cd
dV:
	mW = m.G1
	if mW == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m6 = m.G1
	if m6 == 1 {
		f = c
		g = aR
		h = aS
		i = d
		j = 13
		goto a
	}
	aT = ej
	goto aG
dO:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 8
	mG = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(ed)))
	mI = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	cd = mH
	ce = mI
	goto dP
y:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = eh
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = cd
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = eg
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 8
	ej = 0
	goto x
dQ:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	cf = mP
	goto dR
dS:
	m.StepsLeft = b - 1
	mR = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		eg = ce
		eh = 0
		goto y
	}
	cg = mR
	goto dT
dU:
	m.StepsLeft = b - 1
	mU = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	ef = 1
	mV = m.G1
	if mV == ef {
		eg = cg
		eh = ef
		goto y
	}
	B = mU
	goto dV
dW:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = cg
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 27875784
	*(*int64)(unsafe.Add(a, uint32(B))) = 770
	ej = B
	goto x
aH:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	aU = c + 60
	goto aI
aJ:
	ek = 0
	m9 = m.G1
	if m9 == 2 {
		goto dX
	}
	el = ek
dY:
	ng = m.G1
	if ng == 2 {
		goto dZ
	}
	em = ek
d0:
	nn = m.G1
	if nn == 0 {
		goto d1
	}
	aV = el
d2:
	np = m.G1
	en = 0
	if base.B2i32(np == en)|base.B2i32(em == en) != 0 {
		goto d3
	}
	ch = aV
d4:
	ns = m.G1
	if ns == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nD = m.G1
	if nD == 1 {
		f = c
		g = aT
		h = aU
		i = d
		j = 14
		goto a
	}
	aW = ep
	goto aK
dX:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 4
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	el = nf
	goto dY
d6:
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = 0
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	eo = 4
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + eo
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = aV
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + eo
	ep = 0
	goto z
dZ:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	em = nm
	goto d0
d1:
	no = *(*int32)(unsafe.Add(a, _consts[62]))
	aV = no
	goto d2
d3:
	m.StepsLeft = b - 1
	nq = Fn5665(m, aV, 8, 40)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		goto d6
	}
	ch = nq
	goto d4
d5:
	*(*int64)(unsafe.Add(a, uint32(ch+12))) = 2
	ep = ch
	goto z
aL:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW
	U = c - -64
	goto aM
aN:
	eq = 0
	nG = m.G1
	if nG == 2 {
		goto d7
	}
	er = eq
d8:
	nN = m.G1
	if nN == 2 {
		goto d9
	}
	es = eq
ea:
	nU = m.G1
	if nU == 0 {
		goto eb
	}
	aX = er
ec:
	nW = m.G1
	et = 0
	if base.B2i32(nW == et)|base.B2i32(es == et) != 0 {
		goto ed
	}
	ci = aX
ee:
	nZ = m.G1
	if nZ == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	oa = m.G1
	if oa == 1 {
		f = c
		g = aW
		h = U
		i = d
		j = 15
		goto a
	}
	cj = ev
	goto aO
d7:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	er = nM
	goto d8
eg:
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = 0
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	eu = 4
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + eu
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = aX
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + eu
	ev = 0
	goto A
d9:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	es = nT
	goto ea
eb:
	nV = *(*int32)(unsafe.Add(a, _consts[62]))
	aX = nV
	goto ec
ed:
	m.StepsLeft = b - 1
	nX = Fn5665(m, aX, 8, 40)
	a = m.M
	b = m.StepsLeft
	nY = m.G1
	if nY == 1 {
		goto eg
	}
	ci = nX
	goto ee
ef:
	*(*int64)(unsafe.Add(a, uint32(ci+12))) = 2
	ev = ci
	goto A
aP:
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	goto aQ
aR:
	ck = 0
	od = m.G1
	if od == 2 {
		goto eh
	}
	cl = ck
	cm = ck
ei:
	ok = m.G1
	if ok == 2 {
		goto ej
	}
	cn = ck
ek:
	or = m.G1
	ex = 0
	if base.B2i32(or == ex)|base.B2i32(cn == ex) != 0 {
		goto el
	}
	co = cm
em:
	ou = m.G1
	if base.B2i32(ou == 0)|base.B2i32(cn == 1) != 0 {
		goto en
	}
	C = cl
eo:
	ox = m.G1
	if ox == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	oH = m.G1
	if oH == 1 {
		f = c
		g = cj
		h = U
		i = d
		j = 16
		goto a
	}
	eD = eC
	goto aS
eh:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 8
	oh = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, uint32(ew)))
	oj = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	cl = oi
	cm = oj
	goto ei
C:
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = eA
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 4
	oD = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = cl
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = ez
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG + 8
	eC = 0
	goto B
ej:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 4
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	cn = oq
	goto ek
el:
	m.StepsLeft = b - 1
	os = Fn5838(m, 48)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		ez = cm
		eA = 0
		goto C
	}
	co = os
	goto em
en:
	m.StepsLeft = b - 1
	ov = Fn5838(m, 24)
	a = m.M
	b = m.StepsLeft
	ey = 1
	ow = m.G1
	if ow == ey {
		ez = co
		eA = ey
		goto C
	}
	C = ov
	goto eo
ep:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = co
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 27875776
	*(*int64)(unsafe.Add(a, uint32(C))) = 770
	eC = C
	goto B
aT:
	oJ = 257
	*(*uint16)(unsafe.Add(a, uint32(c+73))) = uint16(oJ)
	*(*int32)(unsafe.Add(a, uint32(c+68))) = eD
	m.StepsLeft = b
	return d
}
func Fn4421(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cR, cS, cT, cU, cV, e, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, x, n, bd, aG, y, aH, be, o, k, bf, aI, aJ, c8 int32
	var c9, da, db, dc, dd, de, p, df, dg, bg, dh, aa, z, A, di, ab int32
	var dj, bh, B, dk, dl, dm, dn, do, ac, dp, dq, dr, ds, ad, bi, bj int32
	var bk, dt, du, dv, dw, dx, dy, dz, bl, dA, dB, aK, bm, bn, bo, bp int32
	var bq, dC, ae, dD, br, af, bs, ag, dE, bt, dF, bu, bv, bw, bx, by int32
	var dG, aL, aM, dH, bz, aN, dI, dJ, dK, dL, dM, dN, dO, dP, ah, dQ int32
	var dR, dS, dT, bA, dU, aO, ai, dV, bB, bC, aj, c, q, r, dW, bD int32
	var bE, dX, bF, dY, dZ, ak, al, bG, am, aP, s, bH, bI, d0, an, bJ int32
	var d1, d2, d3, aQ, ao, bK, bL, bM, aR, bN, bO, d4, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, aS, bZ, b0, b1, b2, b3, b4, ap, aT, C int32
	var D, E, aU, d5, aq, d6, d7, d8, d9, ea, ar, eb, ec, ed, ee, t int32
	var b5, b6, b7, ef, eg, eh, ei, ej, ek, el, u, em, b8, b9, en, F int32
	var G, l, eo, ca, ep, cb, cc, eq, er, i, es, cd, aV, ce, cf, cg int32
	var aW, aX, et, ch, eu, ev, v, aY, aZ, ew, ex, ey, h, ez, ci, eA int32
	var cj, as, at, eB, eC, eD, ck, eE, eF, cl, eG, H, I, J, K, L int32
	var eH, eI, eJ, eK, eL, eM, au, eN, eO, eP, a0, cm, eQ, d, eR, cn int32
	var eS, eT, co, av, N, eU, a1, cp, cq, cr, cs, aw, ct, ax, O, cu int32
	var eV, cv, w, ay, eW, cw, cx, a2, a3, eX, eY, az, eZ, cy, aA, cz int32
	var cA, cB, cC, cD, a4, aB, aC, aD, aE, e0, aF, e1, a5, a6, e2, e3 int32
	var a7, e4, cE, cF, P, cG, a8, cH, cI, cJ, e5, cK, e6, e7, a9, cL int32
	var ba, bb, cM, cN, e8, cO, e9, fa, fb, fc, j, fd, cP, fe, ff, bc int32
	var fg, cQ, fh, Q, R, S, T, U, V, W, X, Y, Z, fi, fj, fk int32
	var fl, fm, fn, f, fo, fp, fq int32
	g = 0
	cR = m.G1
	if cR == 2 {
		goto l
	}
	x = l0
	n = l1
	bd = g
	aG = g
	y = g
	aH = g
	be = g
	o = g
	k = g
	bf = g
	aI = g
	aJ = g
m:
	c8 = m.G1
	if c8 == 2 {
		goto n
	}
	p = g
o:
	df = m.G1
	if df == 0 {
		goto p
	}
	aa = bd
	z = be
	A = bf
q:
	di = m.G1
	if di == 0 {
		goto r
	}
	ab = aa
s:
	dj = m.G1
	bh = 0
	if base.B2i32(dj == bh)|base.B2i32(p == bh) != 0 {
		goto t
	}
u:
	bA = ab
v:
	dU = m.G1
	if dU == 0 {
		goto w
	}
	bC = bA
	aj = aG
	c = aH
	q = aI
	r = aJ
x:
	dW = m.G1
	if dW == 0 {
		goto y
	}
	ap = bC
	aT = aj
	C = y
	D = z
	E = o
	aU = k
z:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(p == 1) != 0 {
		goto A
	}
	d = aT
B:
	eR = m.G1
	if eR == 0 {
		goto C
	}
	av = ap
	N = aU
D:
	eU = m.G1
	if eU == 0 {
		goto E
	}
	cr = av
	cs = C
	aw = c
F:
	ct = cr
	ax = cs
	O = D
	cu = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = m.G1
	if eV == 0 {
		goto H
	}
	w = ct
	ay = cu
I:
	eW = m.G1
	if eW == 0 {
		goto J
	}
	a3 = ay
K:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(p == 2) != 0 {
		goto L
	}
M:
	az = a3
d:
	eZ = m.G1
	if eZ == 0 {
		goto N
	}
	cB = w
	cC = ax
	cD = O
O:
	a4 = cB
	aB = cC
	aC = aw
	aD = cD
	aE = az
e:
	e0 = m.G1
	if e0 == 0 {
		goto P
	}
	aF = a4
Q:
	e1 = m.G1
	if e1 == 0 {
		goto R
	}
	a6 = aF
S:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
U:
	a7 = a6
f:
	e4 = m.G1
	if e4 != 0 {
		goto V
	}
	cE = d
W:
	cF = a7
	P = d
	cG = aB
	a8 = cE
	cH = aD
	cI = aE
	cJ = N
X:
	e5 = m.G1
	if e5 == 0 {
		goto Y
	}
	bb = cF
	cM = cG
	cN = cH
Z:
	e8 = m.G1
	if bb != 0 {
		goto aa
	}
	cO = 1
ab:
	if cO != 0 {
		goto ac
	}
ad:
	fb = m.G1
	if fb == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
l:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 48
	cV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = cW
	n = c7
	bd = cX
	aG = cY
	y = cZ
	aH = c0
	be = c1
	o = c2
	k = c3
	bf = c4
	aI = c5
	aJ = c6
	goto m
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = Z
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Y
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 48
	m.StepsLeft = b
	return
n:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	p = de
	goto o
p:
	dg = m.G0
	bg = dg - 16
	m.G0 = bg
	dh = *(*int32)(unsafe.Add(a, _consts[63]))
	aa = dh
	z = 0
	A = bg
	goto q
r:
	if aa != 0 {
		bA = aa
		goto v
	}
	ab = A + 12
	goto s
t:
	B = 0
	dk = m.G1
	if dk == 2 {
		goto ag
	}
	ad = ab
	bi = B
	bj = B
	bk = B
ah:
	dt = m.G1
	if dt == 2 {
		goto ai
	}
	bl = B
aj:
	dA = m.G1
	if dA == 0 {
		goto ak
	}
	br = B
	af = bi
	bs = bj
	ag = bk
al:
	dE = m.G1
	if dE == 0 {
		goto am
	}
	aM = bs
an:
	dH = m.G1
	bz = 0
	if base.B2i32(dH == bz)|base.B2i32(bl == bz) != 0 {
		goto ao
	}
g:
	dJ = m.G1
	if dJ == 0 {
		goto ap
	}
h:
	dT = m.G1
	if dT == 1 {
		Q = ab
		R = aG
		S = y
		T = aH
		U = z
		V = o
		W = k
		X = aI
		Y = aJ
		Z = 0
		goto a
	}
	goto u
ag:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(ac)))
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = dp
	bi = ds
	bj = dq
	bk = dr
	goto ah
aq:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = aN
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 16
	goto h
ai:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bl = dz
	goto aj
ak:
	dB = m.G0
	aK = dB - 16
	m.G0 = aK
	bm = *(*int32)(unsafe.Add(a, _consts[64]))
	bn = *(*int32)(unsafe.Add(a, _consts[63]))
	if bn != 0 {
		ae = bn
		goto i
	}
	m.StepsLeft = b - 1
	bo = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bo
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	if bq == bp {
		ae = bp
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	ae = dC
i:
	dD = *(*int32)(unsafe.Add(a, uint32(bm+44)))
	br = base.B2i32(ae != dD)
	af = aK
	bs = ae
	ag = bm
	goto al
am:
	if br == 0 {
		goto ar
	}
	bv = *(*int32)(unsafe.Add(a, _consts[63]))
	if bv != 0 {
		aL = bv
		goto j
	}
	m.StepsLeft = b - 1
	bw = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bw
	bx = 0
	by = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	if by == bx {
		aL = bx
		goto j
	}
	dG = *(*int32)(unsafe.Add(a, uint32(by+12)))
	aL = dG
j:
	aM = aL
	goto an
ar:
	bt = ag + 48
	dF = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dF + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu
	goto g
ao:
	aN = 0
	m.StepsLeft = b - 1
	Fn11518(m, aM, ag, aN, aN, ad)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aq
	}
	goto g
ap:
	m.G0 = af + 16
	goto h
w:
	aO = 0
	ai = *(*int32)(unsafe.Add(a, uint32(x+56)))
	dV = base.B2i32(ai == 6)
	if ai == 6 {
		goto as
	}
	bB = ai
at:
	bC = dV
	aj = ai
	c = bB
	q = base.B2i32(n&3 != aO)
	r = base.B2i32(n == aO)
	goto x
as:
	bB = aO
	goto at
y:
	if c != 0 {
		goto au
	}
	bZ = aj
	b0 = y
	b1 = z
	b2 = o
	b3 = k
	b4 = 2
av:
	ap = b4
	aT = bZ
	C = b0
	D = b1
	E = b2
	aU = b3
	goto z
au:
	bD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dX = base.B2i32(bD != bE)
	if bD != bE {
		cF = dX
		P = aj
		cG = y
		a8 = c
		cH = z
		cI = o
		cJ = k
		goto X
	}
	bF = c + 12
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if dY&4 != 0 {
		goto aw
	}
	ak = bF
ax:
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto ay
	}
	bV = o
	bW = k
	bX = 0
az:
	bY = c + 8
	aS = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = bY
	b0 = aS
	b1 = ak
	b2 = bV
	b3 = bW
	b4 = aS << (uint(base.B2i32(uint32(aS) <= uint32(bX))) % 32)
	goto av
aw:
	dZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	ak = dZ
	goto ax
ay:
	bG = al & 3
	am = 0
	if 4 <= uint32(al) {
		goto aA
	}
	bK = am
	bL = am
	bM = k
aB:
	aR = ak + bL<<2
	bN = bG
	bO = bK
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	bP = base.B2i32(d4 != 0)
	bQ = bP + bO
	bR = bN - 1
	if bR != 0 {
		aR = aR + 4
		bN = bR
		bO = bQ
		goto aC
	}
	bS = bQ
	bT = bP
	bU = bM
aD:
	bV = bT
	bW = bU
	bX = bS << 1
	goto az
aA:
	aP = al & -4
	s = ak
	bH = am
	bI = am
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	an = 0
	bJ = 4
	d1 = *(*int32)(unsafe.Add(a, uint32(s+bJ)))
	d2 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	d3 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aQ = base.B2i32(d0 != an) + bH + base.B2i32(d1 != an) + base.B2i32(d2 != an) + base.B2i32(d3 != an)
	ao = bI + bJ
	if aP != ao {
		s = s + 16
		bH = aQ
		bI = ao
		goto aE
	}
	if bG == 0 {
		bS = aQ
		bT = ao
		bU = aP
		goto aD
	}
	bK = aQ
	bL = ao
	bM = aP
	goto aB
A:
	aq = 0
	d6 = m.G1
	if d6 == 2 {
		goto aF
	}
	t = ap
	b5 = aq
	b6 = aq
	b7 = aq
aG:
	ef = m.G1
	if ef == 2 {
		goto aH
	}
	u = aq
aI:
	em = m.G1
	if em == 0 {
		goto aJ
	}
	F = b5
	G = b6
	l = b7
aK:
	eo = m.G1
	if G != 0 {
		goto aL
	}
	ca = 1
aM:
	if ca != 0 {
		goto aN
	}
	v = t
	aY = F
	aZ = G
aO:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(u == 2) != 0 {
		goto aP
	}
	h = aY
aQ:
	ez = m.G1
	if ez == 0 {
		goto aR
	}
	as = aZ
	at = l
aS:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(u == 3) != 0 {
		goto aT
	}
aU:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(u == 4) != 0 {
		goto aV
	}
	cl = as
aW:
	eG = m.G1
	if eG == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cm = 1
	eQ = m.G1
	if eQ == cm {
		Q = ap
		R = aT
		S = C
		T = c
		U = D
		V = E
		W = aU
		X = q
		Y = r
		Z = cm
		goto a
	}
	d = a0
	goto B
aF:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ar)))
	ec = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	t = eb
	b5 = ee
	b6 = ec
	b7 = ed
	goto aG
b:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = L
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(au))) = H
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = K
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	a0 = 0
	goto c
aH:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	u = el
	goto aI
aJ:
	b8 = t << 2
	b9 = b8 + 12
	m.StepsLeft = b - 1
	en = Fn5818(m, b9)
	a = m.M
	b = m.StepsLeft
	F = b9
	G = base.B2i32(en == 0)
	l = b8
	goto aK
aL:
	ca = eo
	goto aM
aN:
	ep = m.G1
	cb = 0
	if base.B2i32(ep == cb)|base.B2i32(u == cb) != 0 {
		goto aY
	}
	i = F
aZ:
	es = m.G1
	if es == 0 {
		goto a0
	}
	aW = t
	aX = G
a1:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(u == 1) != 0 {
		goto a2
	}
a3:
	ev = m.G1
	if ev == 0 {
		goto a4
	}
	v = aW
	aY = i
	aZ = aX
	goto aO
aY:
	cc = 0
	m.StepsLeft = b - 1
	eq = Fn5665(m, cc, 57626, F)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		H = t
		I = F
		J = G
		K = l
		L = cc
		goto b
	}
	i = eq
	goto aZ
a0:
	cd = i + 8
	*(*int32)(unsafe.Add(a, uint32(cd))) = t
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aV
	ce = base.B2i32(l == aV)
	if ce == aV {
		goto a5
	}
	cg = ce
a6:
	aW = cg
	aX = cd
	goto a1
a5:
	cf = i + 12
	base.MemoryFill(m, cf, int32(0), l)
	cg = cf
	goto a6
a2:
	m.StepsLeft = b - 1
	Fn5680(m, i)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eu = m.G1
	if eu == ch {
		H = aW
		I = i
		J = aX
		K = l
		L = ch
		goto b
	}
	goto a3
a4:
	a0 = i
	goto c
aP:
	m.StepsLeft = b - 1
	ex = Fn5665(m, 0, 57626, 16)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		H = v
		I = aY
		J = aZ
		K = l
		L = 2
		goto b
	}
	h = ex
	goto aQ
aR:
	*(*int64)(unsafe.Add(a, uint32(h+4))) = 0
	ci = h + 12
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(h)))
	cj = eA | 262144
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	as = cj
	at = ci
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5680(m, h)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		H = v
		I = h
		J = as
		K = at
		L = 3
		goto b
	}
	goto aU
aV:
	ck = 4
	m.StepsLeft = b - 1
	eE = Fn5677(m, v, ck)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		H = v
		I = h
		J = as
		K = at
		L = ck
		goto b
	}
	cl = eE
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = v
	*(*int32)(unsafe.Add(a, uint32(at))) = cl
	a0 = h
	goto c
C:
	cn = d + 12
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if eS&4 != 0 {
		goto a7
	}
	co = cn
a8:
	av = base.B2i32(c == 0)
	N = co
	goto D
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = eT
	goto a8
E:
	if av != 0 {
		a4 = av
		aB = C
		aC = c
		aD = D
		aE = E
		goto e
	}
	a1 = c + 4
	cp = *(*int32)(unsafe.Add(a, uint32(a1)))
	cq = base.B2i32(cp == 0)
	if cp == 0 {
		a4 = cq
		aB = C
		aC = a1
		aD = D
		aE = E
		goto e
	}
	cr = cq
	cs = 0
	aw = a1
	goto F
H:
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	w = cv
	ay = base.B2i32(cv == 0)
	goto I
J:
	if ay != 0 {
		az = ay
		goto d
	}
	cw = d + 4
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx + 1
	*(*int32)(unsafe.Add(a, uint32(N+cx<<2))) = w
	a2 = w & 3
	if a2 != 0 {
		az = a2
		goto d
	}
	a3 = a2
	goto K
L:
	m.StepsLeft = b - 1
	Fn5669(m, d, w)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		Q = w
		R = d
		S = ax
		T = aw
		U = O
		V = a3
		W = N
		X = q
		Y = r
		Z = 2
		goto a
	}
	goto M
N:
	cy = O + 4
	aA = ax + 1
	cz = *(*int32)(unsafe.Add(a, uint32(aw)))
	cA = base.B2i32(uint32(aA) < uint32(cz))
	if uint32(aA) < uint32(cz) {
		ct = cA
		ax = aA
		O = cy
		cu = az
		goto G
	}
	cB = cA
	cC = aA
	cD = cy
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(x+56))) = d
	aF = base.B2i32(d == 0)
	goto Q
R:
	if aF != 0 {
		a7 = aF
		goto f
	}
	a5 = d & 3
	if a5 != 0 {
		a7 = a5
		goto f
	}
	a6 = a5
	goto S
T:
	m.StepsLeft = b - 1
	Fn5669(m, x, d)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		Q = a6
		R = d
		S = aB
		T = aC
		U = aD
		V = aE
		W = N
		X = q
		Y = r
		Z = 3
		goto a
	}
	goto U
V:
	cE = aC
	goto W
Y:
	cK = P + 12
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	if e6&4 != 0 {
		goto a9
	}
	a9 = cK
ba:
	cL = a8 + 4
	ba = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ba + 1
	*(*int32)(unsafe.Add(a, uint32(a9+ba<<2))) = n
	bb = q | r
	cM = ba
	cN = a9
	goto Z
a9:
	e7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	a9 = e7
	goto ba
aa:
	cO = e8
	goto ab
ac:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(p == 4) != 0 {
		goto bb
	}
bc:
	goto ad
bb:
	m.StepsLeft = b - 1
	Fn5669(m, P, n)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		Q = bb
		R = P
		S = cM
		T = a8
		U = cN
		V = cI
		W = cJ
		X = q
		Y = r
		Z = 4
		goto a
	}
	goto bc
ae:
	fc = *(*int32)(unsafe.Add(a, _consts[63]))
	if fc == 0 {
		goto bd
	}
be:
	m.G0 = A + 16
	goto af
bd:
	j = *(*int32)(unsafe.Add(a, _consts[64]))
	fd = *(*int32)(unsafe.Add(a, uint32(j+184)))
	cP = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if fd != cP {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j+188)))
	ff = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if fe != ff {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10133(m, j, cP)
	a = m.M
	b = m.StepsLeft
k:
	bc = j + 48
	fg = *(*int32)(unsafe.Add(a, uint32(bc)))
	cQ = fg - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cQ
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cQ
	fh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fh == 0 {
		goto bf
	}
bg:
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto bg
}
func Fn4535(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aU, aV, aW, aX, aY, L, aZ, a0, a1, a2, f, ap, x, aq, a3 int32
	var a4, a5, a6, a7, a8, a9, g, ba, ar, y, bb, bc, N, q, bd, as int32
	var at, be, bf, bg, bh, bi, au, bj, bk, d, av, bl, bm, bn, bo, bp int32
	var bq, br, r, bs, z, bt, aw, ax, ac, bu, ay, bv, bw, ad, bx, h int32
	var az, by, bz, j, bA, bB, bC, aA, bD, ae, bE, O, bF, bG, bH, af int32
	var bI, P, bJ, bK, bL, ag, bM, s, Q, bN, aB, bO, bP, aC, bQ, A int32
	var B, C, bR, bS, bT, bU, bV, bW, aD, bX, bY, bZ, t, b0, c, b1 int32
	var b2, R, b3, aE, b4, b5, b6, b7, b8, aF, b9, ca, e, aG, cb, cc int32
	var cd, ce, cf, cg, ch, u, ci, D, cj, aH, aI, ah, ck, aJ, cl, cm int32
	var ai, cn, i, aK, co, cp, k, cq, cr, cs, aL, ct, aj, cu, S, cv int32
	var cw, cx, ak, cy, T, cz, cA, cB, al, cC, v, U, cD, aM, cE, cF int32
	var aN, cG, E, F, G, cH, cI, cJ, cK, cL, cM, aO, cN, cO, cP, w int32
	var aP, cQ, H, cR, aQ, cS, cT, cU, am, cV, I, cW, cX, V, aR, cY int32
	var cZ, c0, an, c1, J, c2, c3, W, c4, aS, c5, c6, c7, ao, c8, X int32
	var c9, da, db, Y, Z, dc, dd, de, aa, df, dg, dh, aT, di, l, n int32
	var o, p, dj, dk, dl, dm, dn, do, ab, dp, dq, dr int32
	K = 0
	aU = m.G1
	if aU == 2 {
		goto j
	}
	f = l0
	ap = K
	x = K
	aq = K
k:
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	g = K
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	N = ap
	q = aq
o:
	bd = m.G1
	as = 0
	if base.B2i32(bd == as)|base.B2i32(g == as) != 0 {
		goto p
	}
	c = N
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	R = f
s:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	H = R
u:
	cR = m.G1
	if c != 0 {
		goto v
	}
	aQ = 1
w:
	if aQ != 0 {
		goto x
	}
	I = H
y:
	cW = m.G1
	cX = m.G1
	if cX != 0 {
		goto z
	}
	V = base.B2i32(c&3 == 0)
A:
	if V != 0 {
		goto B
	}
	aR = 1
C:
	if aR != 0 {
		goto D
	}
	J = I
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	W = V
G:
	c4 = m.G1
	if W != 0 {
		goto H
	}
	aS = 1
I:
	if aS != 0 {
		goto J
	}
	X = J
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	Y = c
	Z = W
M:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	aa = X
O:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 6) != 0 {
		goto P
	}
	aT = aa
Q:
	di = m.G1
	if di == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f = aZ
	ap = a2
	x = a0
	aq = a1
	goto k
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = p
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	m.StepsLeft = b
	return 0
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	g = a9
	goto m
n:
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	y = f + 4
f:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	bc = *(*int32)(unsafe.Add(a, uint32(f+12)))
	N = bc
	q = bb
	goto o
i:
	switch f {
	case 0:
		y = 28518452
		goto f
	default:
	case 2:
		goto S
	case 6:
		goto T
	}
	if f&1 != 0 {
		goto U
	}
	ar = 28520028
V:
	y = ar
	goto f
T:
	y = 28518448
	goto f
S:
	y = 28518444
	goto f
U:
	ar = 28518380
	goto V
p:
	at = 0
	be = m.G1
	if be == 2 {
		goto W
	}
	d = N
	av = at
X:
	bl = m.G1
	if bl == 2 {
		goto Y
	}
	r = at
Z:
	bs = m.G1
	if bs != 0 {
		goto aa
	}
	z = d & 1
ab:
	bt = m.G1
	if z|bt == 0 {
		goto ac
	}
	ac = z
ad:
	bu = m.G1
	ay = 0
	if base.B2i32(bu == ay)|base.B2i32(r == ay) != 0 {
		goto ae
	}
	ad = d
af:
	bx = m.G1
	if bx == 0 {
		goto ag
	}
	h = ad
	az = ac
ah:
	by = m.G1
	if by == 0 {
		goto ai
	}
	j = az
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
al:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(r == 1) != 0 {
		goto am
	}
	ae = h
an:
	bE = m.G1
	if bE == 0 {
		goto ao
	}
	O = ae
ap:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(r == 2) != 0 {
		goto aq
	}
	af = O
ar:
	bI = m.G1
	if bI == 0 {
		goto as
	}
	P = af
at:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(r == 3) != 0 {
		goto au
	}
	ag = P
av:
	bM = m.G1
	if bM == 0 {
		goto aw
	}
	s = ag
	Q = j
g:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(r == 4) != 0 {
		goto ax
	}
	aC = s
ay:
	bQ = m.G1
	if bQ == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b0 = m.G1
	if b0 == 1 {
		l = f
		n = N
		o = x
		p = 0
		goto a
	}
	c = t
	goto q
W:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(au)))
	bk = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d = bj
	av = bk
	goto X
d:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = C
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = A
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = B
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	t = 0
	goto b
Y:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	r = br
	goto Z
aa:
	z = av
	goto ab
ac:
	if d == 0 {
		s = d
		Q = z
		goto g
	}
	if d&2 != 0 {
		s = d
		Q = z
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = base.B2i32(aw&31 != 10)
	if aw&31 != 10 {
		h = d
		az = ax
		goto ah
	}
	ac = ax
	goto ad
ae:
	m.StepsLeft = b - 1
	bv = Fn7521(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		A = d
		B = ac
		C = 0
		goto d
	}
	ad = bv
	goto af
ag:
	t = ad
	goto b
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	j = bz&31 - 4
	goto aj
ak:
	switch j {
	case 0:
	default:
		s = h
		Q = j
		goto g
	case 10:
		P = h
		goto at
	case 11:
		O = h
		goto ap
	}
	goto al
am:
	m.StepsLeft = b - 1
	bC = Fn7470(m, h)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bD = m.G1
	if bD == aA {
		A = h
		B = j
		C = aA
		goto d
	}
	ae = bC
	goto an
ao:
	t = ae
	goto b
aq:
	m.StepsLeft = b - 1
	bG = Fn8697(m, O)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		A = O
		B = j
		C = 2
		goto d
	}
	af = bG
	goto ar
as:
	t = af
	goto b
au:
	m.StepsLeft = b - 1
	bK = Fn4535(m, P)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		A = P
		B = j
		C = 3
		goto d
	}
	ag = bK
	goto av
aw:
	t = ag
	goto b
ax:
	aB = 0
	m.StepsLeft = b - 1
	bO = Fn10915(m, s, 133, aB, aB)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		A = s
		B = Q
		C = 4
		goto d
	}
	aC = bO
	goto ay
az:
	t = aC
	goto b
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	R = b2
	goto s
t:
	aE = 0
	b4 = m.G1
	if b4 == 2 {
		goto aA
	}
	e = R
	aG = aE
aB:
	cb = m.G1
	if cb == 2 {
		goto aC
	}
	u = aE
aD:
	ci = m.G1
	if ci != 0 {
		goto aE
	}
	D = e & 1
aF:
	cj = m.G1
	if D|cj == 0 {
		goto aG
	}
	ah = D
aH:
	ck = m.G1
	aJ = 0
	if base.B2i32(ck == aJ)|base.B2i32(u == aJ) != 0 {
		goto aI
	}
	ai = e
aJ:
	cn = m.G1
	if cn == 0 {
		goto aK
	}
	i = ai
	aK = ah
aL:
	co = m.G1
	if co == 0 {
		goto aM
	}
	k = aK
aN:
	cq = m.G1
	if cq == 0 {
		goto aO
	}
aP:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(u == 1) != 0 {
		goto aQ
	}
	aj = i
aR:
	cu = m.G1
	if cu == 0 {
		goto aS
	}
	S = aj
aT:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(u == 2) != 0 {
		goto aU
	}
	ak = S
aV:
	cy = m.G1
	if cy == 0 {
		goto aW
	}
	T = ak
aX:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(u == 3) != 0 {
		goto aY
	}
	al = T
aZ:
	cC = m.G1
	if cC == 0 {
		goto a0
	}
	v = al
	U = k
h:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(u == 4) != 0 {
		goto a1
	}
	aN = v
a2:
	cG = m.G1
	if cG == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = 1
	cQ = m.G1
	if cQ == aP {
		l = R
		n = c
		o = x
		p = aP
		goto a
	}
	H = w
	goto u
aA:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	e = b9
	aG = ca
	goto aB
e:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = G
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = E
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = F
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	w = 0
	goto c
aC:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	u = ch
	goto aD
aE:
	D = aG
	goto aF
aG:
	if e == 0 {
		v = e
		U = D
		goto h
	}
	if e&2 != 0 {
		v = e
		U = D
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = base.B2i32(aH&31 != 10)
	if aH&31 != 10 {
		i = e
		aK = aI
		goto aL
	}
	ah = aI
	goto aH
aI:
	m.StepsLeft = b - 1
	cl = Fn7521(m, e)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		E = e
		F = ah
		G = 0
		goto e
	}
	ai = cl
	goto aJ
aK:
	w = ai
	goto c
aM:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	k = cp&31 - 4
	goto aN
aO:
	switch k {
	case 0:
	default:
		v = i
		U = k
		goto h
	case 10:
		T = i
		goto aX
	case 11:
		S = i
		goto aT
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	cs = Fn7470(m, i)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ct = m.G1
	if ct == aL {
		E = i
		F = k
		G = aL
		goto e
	}
	aj = cs
	goto aR
aS:
	w = aj
	goto c
aU:
	m.StepsLeft = b - 1
	cw = Fn8697(m, S)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		E = S
		F = k
		G = 2
		goto e
	}
	ak = cw
	goto aV
aW:
	w = ak
	goto c
aY:
	m.StepsLeft = b - 1
	cA = Fn4535(m, T)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		E = T
		F = k
		G = 3
		goto e
	}
	al = cA
	goto aZ
a0:
	w = al
	goto c
a1:
	aM = 0
	m.StepsLeft = b - 1
	cE = Fn10915(m, v, 133, aM, aM)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		E = v
		F = U
		G = 4
		goto e
	}
	aN = cE
	goto a2
a3:
	w = aN
	goto c
v:
	aQ = cR
	goto w
x:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 2) != 0 {
		goto a4
	}
	am = H
a5:
	cV = m.G1
	if cV == 0 {
		goto a6
	}
	I = am
	goto y
a4:
	m.StepsLeft = b - 1
	cT = Fn4531(m, q, c, H)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		l = H
		n = c
		o = x
		p = 2
		goto a
	}
	am = cT
	goto a5
a6:
	m.StepsLeft = b
	return am
z:
	V = x
	goto A
B:
	aR = cW
	goto C
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 3) != 0 {
		goto a7
	}
	an = I
a8:
	c1 = m.G1
	if c1 == 0 {
		goto a9
	}
	J = an
	goto E
a7:
	m.StepsLeft = b - 1
	cZ = Fn4531(m, q, c, I)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		l = I
		n = c
		o = V
		p = 3
		goto a
	}
	an = cZ
	goto a8
a9:
	m.StepsLeft = b
	return an
F:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	W = base.B2i32(c3&31 == 14)
	goto G
H:
	aS = c4
	goto I
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 4) != 0 {
		goto ba
	}
	ao = J
bb:
	c8 = m.G1
	if c8 == 0 {
		goto bc
	}
	X = ao
	goto K
ba:
	m.StepsLeft = b - 1
	c6 = Fn4531(m, q, c, J)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		l = J
		n = c
		o = W
		p = 4
		goto a
	}
	ao = c6
	goto bb
bc:
	m.StepsLeft = b
	return ao
L:
	da = *(*int32)(unsafe.Add(a, uint32(c+12)))
	db = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = db
	Z = da
	goto M
N:
	m.StepsLeft = b - 1
	dd = Fn4537(m, Y, X)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		l = X
		n = Y
		o = Z
		p = 5
		goto a
	}
	aa = dd
	goto O
P:
	m.StepsLeft = b - 1
	dg = Fn4531(m, q, Z, aa)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		l = aa
		n = Y
		o = Z
		p = 6
		goto a
	}
	aT = dg
	goto Q
R:
	m.StepsLeft = b
	return aT
}
func Fn4536(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aU, aV, aW, aX, aY, aa, aZ, a0, c, ab, a1, a2, a3, a4, a5 int32
	var a6, a7, h, a8, j, a9, ac, ad, D, ba, ae, af, bb, bc, bd, be int32
	var bf, ag, bg, bh, k, ah, bi, bj, bk, bl, bm, bn, bo, E, bp, q int32
	var bq, ai, aj, ak, al, am, F, r, br, an, bs, bt, G, bu, s, ao int32
	var bv, bw, ap, bx, aq, by, ar, as, at, bz, bA, bB, bC, bD, bE, au int32
	var bF, bG, bH, t, bI, H, bJ, e, av, bK, bL, g, bM, bN, I, bO int32
	var bP, bQ, bR, bS, u, bT, bU, bV, J, aw, ax, bW, bX, bY, bZ, b0 int32
	var b1, b2, K, b3, b4, L, ay, b5, v, w, N, b6, az, b7, b8, f int32
	var b9, O, ca, cb, cc, aA, cd, ce, aB, aC, aD, cf, cg, ch, ci, cj int32
	var ck, x, cl, cm, cn, aE, aF, co, P, cp, y, cq, Q, cr, cs, ct int32
	var cu, cv, R, cw, cx, cy, d, aG, aH, cz, cA, cB, cC, cD, cE, cF int32
	var S, cG, aI, l, cH, cI, T, z, cJ, aJ, cK, cL, U, cM, cN, A int32
	var cO, cP, aK, cQ, aL, cR, aM, aN, aO, cS, cT, cU, cV, cW, cX, V int32
	var cY, cZ, c0, aP, c1, W, c2, B, c3, c4, c5, X, c6, i, C, c7 int32
	var aQ, c8, c9, aR, da, n, o, p, db, dc, dd, de, df, dg, aS, dh int32
	var di, dj int32
	var dk, aT, dl, Y float64
	Z = 0
	aU = m.G1
	if aU == 2 {
		goto l
	}
	c = l0
	ab = Z
m:
	a1 = m.G1
	if a1 == 2 {
		goto n
	}
	h = Z
o:
	a8 = m.G1
	if a8 != 0 {
		goto p
	}
	j = c & 1
q:
	a9 = m.G1
	if j|a9 == 0 {
		goto r
	}
	D = j
s:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(h == ae) != 0 {
		goto t
	}
	H = c
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	e = H
	av = D
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	g = av
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
A:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	P = e
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	y = P
E:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	W = y
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
	B = W
I:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	X = B
K:
	c6 = m.G1
	if c6 == 0 {
		goto L
	}
	i = X
	C = g
e:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	aR = i
N:
	da = m.G1
	if da == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c = aZ
	ab = a0
	goto m
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = p
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = o
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	m.StepsLeft = b
	return 0
n:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	h = a7
	goto o
p:
	j = ab
	goto q
r:
	if c == 0 {
		i = c
		C = j
		goto e
	}
	if c&2 != 0 {
		i = c
		C = j
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(ac&31 != 10)
	if ac&31 != 10 {
		e = c
		av = ad
		goto w
	}
	D = ad
	goto s
t:
	af = 0
	bb = m.G1
	if bb == 2 {
		goto P
	}
	k = c
	ah = af
Q:
	bi = m.G1
	if bi == 2 {
		goto R
	}
	E = af
S:
	bp = m.G1
	if bp != 0 {
		goto T
	}
	q = base.B2i32(k&1 == 0)
U:
	bq = m.G1
	if bq == 0 {
		goto V
	}
	F = k
	r = q
W:
	br = m.G1
	an = 0
	if base.B2i32(br == an)|base.B2i32(E == an) != 0 {
		goto X
	}
	G = F
Y:
	bu = m.G1
	if bu == 0 {
		goto Z
	}
	s = G
	ao = r
aa:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(E == 1) != 0 {
		goto ab
	}
	aq = s
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bI = m.G1
	if bI == 1 {
		n = c
		o = D
		p = 0
		goto a
	}
	H = t
	goto u
P:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	k = bg
	ah = bh
	goto Q
f:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = at
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	t = 0
	goto b
R:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	E = bo
	goto S
T:
	q = ah
	goto U
V:
	if q != 0 {
		s = k
		ao = q
		goto aa
	}
	ai = 0
	aj = k >> 1
	ak = ai - aj
	al = base.B2i32(aj == -1073741824)
	if al != ai {
		F = al
		r = ak
		goto W
	}
	am = 1
	t = ak<<(uint(am)%32) | am
	goto b
X:
	m.StepsLeft = b - 1
	bs = Fn4257(m, r)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ar = F
		as = r
		at = 0
		goto f
	}
	G = bs
	goto Y
Z:
	t = G
	goto b
ab:
	m.StepsLeft = b - 1
	bw = Fn4308(m, s)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bx = m.G1
	if bx == ap {
		ar = s
		as = ao
		at = ap
		goto f
	}
	aq = bw
	goto ac
ad:
	t = aq
	goto b
v:
	m.StepsLeft = b
	return H
x:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	g = bL&31 - 4
	goto y
z:
	switch g {
	case 0:
	default:
		i = e
		C = g
		goto e
	case 10:
		B = e
		goto I
	case 11:
		y = e
		goto E
	}
	goto A
B:
	I = 0
	bO = m.G1
	if bO == 2 {
		goto ae
	}
	J = e
	aw = I
	ax = I
	aT = float64(0)
af:
	bW = m.G1
	if bW == 2 {
		goto ag
	}
	K = I
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	v = J
	w = aw
	N = ax
	Y = aT
aj:
	b6 = m.G1
	az = 0
	if base.B2i32(b6 == az)|base.B2i32(K == az) != 0 {
		goto ak
	}
	f = v
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	O = w
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
ap:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(K == 1) != 0 {
		goto aq
	}
c:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = 1
	co = m.G1
	if co == aF {
		n = e
		o = g
		p = aF
		goto a
	}
	P = aE
	goto C
ae:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	dk = *(*float64)(unsafe.Add(a, uint32(u)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	J = bT
	aw = bU
	ax = bV
	aT = dk
	goto af
h:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aD
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(x)+12)) = Y
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	aE = 0
	goto g
ag:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	K = b2
	goto ah
ai:
	b4 = m.G0
	L = b4 - 16
	m.G0 = L
	dl = *(*float64)(unsafe.Add(a, uint32(J+12)))
	m.StepsLeft = b - 1
	ay = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ay
	b5 = *(*int32)(unsafe.Add(a, _consts[65]))
	v = ay
	w = b5
	N = L
	Y = dl
	goto aj
ak:
	m.StepsLeft = b - 1
	b7 = Fn5664(m, v, w, 4, 20)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aB = v
		aC = w
		aD = 0
		goto h
	}
	f = b7
	goto al
am:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = base.F64_neg(Y)
	O = base.B2i32(f == 0)
	goto an
ao:
	if O != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cb&8 != 0 {
		goto c
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn10641(m, f)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cd = m.G1
	if cd == aA {
		aB = f
		aC = O
		aD = aA
		goto h
	}
	goto c
ar:
	m.G0 = N + 16
	aE = f
	goto g
D:
	m.StepsLeft = b
	return P
F:
	Q = 0
	cr = m.G1
	if cr == 2 {
		goto as
	}
	d = y
	aG = Q
	aH = Q
at:
	cz = m.G1
	if cz == 2 {
		goto au
	}
	S = Q
av:
	cG = m.G1
	if cG == 0 {
		goto aw
	}
	T = aG
	z = aH
ax:
	cJ = m.G1
	aJ = 0
	if base.B2i32(cJ == aJ)|base.B2i32(S == aJ) != 0 {
		goto ay
	}
	U = z
az:
	cM = m.G1
	if cM == 0 {
		goto aA
	}
	A = d
aB:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(S == 1) != 0 {
		goto aC
	}
	aL = A
aD:
	cR = m.G1
	if cR == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c1 = m.G1
	if c1 == 1 {
		n = y
		o = g
		p = 2
		goto a
	}
	W = aP
	goto G
as:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	cx = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d = cw
	aG = cy
	aH = cx
	goto at
j:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aO
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aN
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	aP = 0
	goto i
au:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	S = cF
	goto av
aw:
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	l = d + 4
d:
	cH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	T = cI
	z = cH
	goto ax
k:
	switch d {
	case 0:
		l = 28518452
		goto d
	default:
	case 2:
		goto aF
	case 6:
		goto aG
	}
	if d&1 != 0 {
		goto aH
	}
	aI = 28520028
aI:
	l = aI
	goto d
aG:
	l = 28518448
	goto d
aF:
	l = 28518444
	goto d
aH:
	aI = 28518380
	goto aI
ay:
	m.StepsLeft = b - 1
	cK = Fn7521(m, z)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aM = d
		aN = z
		aO = 0
		goto j
	}
	U = cK
	goto az
aA:
	cN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	A = cN
	goto aB
aC:
	m.StepsLeft = b - 1
	cP = Fn8698(m, T, U, A)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cQ = m.G1
	if cQ == aK {
		aM = A
		aN = U
		aO = aK
		goto j
	}
	aL = cP
	goto aD
aE:
	aP = aL
	goto i
H:
	m.StepsLeft = b
	return W
J:
	m.StepsLeft = b - 1
	c4 = Fn4535(m, B)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		n = B
		o = g
		p = 3
		goto a
	}
	X = c4
	goto K
L:
	m.StepsLeft = b
	return X
M:
	aQ = 0
	m.StepsLeft = b - 1
	c8 = Fn10915(m, i, 133, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		n = i
		o = C
		p = 4
		goto a
	}
	aR = c8
	goto N
O:
	m.StepsLeft = b
	return aR
}
func Fn4638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bR, bS, bT, bU, bV, s, bW, bX, bY, bZ, b0, b1, b2, e, c int32
	var ao, aR, aS, H, ap, b3, b4, b5, b6, b7, b8, b9, g, ca, cb, aT int32
	var cc, I, d, cd, J, ce, aU, B, cf, cg, ch, ci, cj, K, ck, cl int32
	var cm, cn, L, aV, aW, aX, co, cp, cq, cr, cs, ct, cu, aY, cv, cw int32
	var aq, aZ, a0, a1, a2, a3, cx, N, cy, a4, O, a5, P, cz, a6, cA int32
	var a7, a8, a9, ba, bb, cB, ar, as, cC, bc, at, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, Q, cL, cM, cN, cO, bd, cP, be, bf, R, au, x, cQ int32
	var S, bg, T, U, av, cR, cS, bh, cT, aw, cU, cV, bi, bj, ax, y int32
	var V, cW, bk, W, cX, X, cY, Y, Z, cZ, c0, c1, ay, c2, bl, bm int32
	var bn, bo, az, aA, h, c3, C, z, c4, c5, c6, aa, c7, ab, c8, bp int32
	var ac, c9, aB, A, bq, br, bs, bt, aC, bu, bv, bw, aD, bx, by, da int32
	var D, aE, db, aF, aG, bz, E, aH, ad, ae, dc, dd, de, t, df, bA int32
	var bB, bC, bD, bE, aI, aJ, dg, af, bF, dh, bG, di, bH, bI, aK, ag int32
	var aL, dj, dk, dl, bJ, F, f, u, q, dm, dn, r, do, bK, dp, dq int32
	var aM, dr, bL, ds, G, dt, du, ah, dv, dw, dx, aN, dy, dz, ai, aj int32
	var dA, dB, dC, ak, bM, dD, bN, al, am, dE, aO, dF, dG, bO, aP, an int32
	var dH, dI, dJ, bP, bQ, dK, dL, aQ, dM, dN, dO, i, j, k, l, n int32
	var o, p, dP, dQ, dR, dS, dT, dU, v, dV, dW, dX int32
	w = 0
	bR = m.G1
	if bR == 2 {
		goto l
	}
	e = l0
	c = l1
	ao = w
	aR = w
	aS = w
	H = w
	ap = w
m:
	b3 = m.G1
	if b3 == 2 {
		goto n
	}
	g = w
o:
	ca = m.G1
	if ca == 0 {
		goto p
	}
	I = aR
	d = aS
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	J = I
s:
	ce = m.G1
	aU = 0
	if base.B2i32(ce == aU)|base.B2i32(g == aU) != 0 {
		goto t
	}
u:
	bd = J
v:
	cP = m.G1
	if cP == 0 {
		goto w
	}
	R = ao
	au = bd
	x = ap
x:
	cQ = m.G1
	if cQ == 0 {
		goto y
	}
	T = R
	U = au
	av = H
z:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	aw = T
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	bj = U
D:
	ax = aw
	y = bj
	V = av
e:
	cW = m.G1
	if cW == 0 {
		goto E
	}
	W = ax
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	Y = W
	Z = V
H:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	ay = Y
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	bn = Z
	bo = x
L:
	az = ay
	aA = bn
	h = bo
f:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	C = az
	z = aA
N:
	c4 = m.G1
	if c4 == 0 {
		goto O
	}
	aH = C
	ad = y
	ae = z
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	t = ad
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	bB = c
	bC = aH
T:
	bD = bB
	bE = bC
	aI = t
	aJ = ae
U:
	dg = m.G1
	if dg == 0 {
		goto V
	}
	aK = bD
	ag = bE
	aL = aI
W:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
	bJ = ag
Y:
	F = aK
	f = bJ
	u = aL
	q = aJ
b:
	dm = m.G1
	if dm == 0 {
		goto Z
	}
	G = F
aa:
	dt = m.G1
	if dt == 0 {
		goto ab
	}
	ah = e
ac:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
ae:
	dx = m.G1
	if dx == 0 {
		goto af
	}
	aN = ah
ag:
	dy = m.G1
	if dy == 0 {
		goto ah
	}
	ai = aN
	aj = G
ai:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
ak:
	dC = m.G1
	if dC == 0 {
		goto al
	}
	ak = ai
	bM = aj
am:
	dD = m.G1
	if dD == 0 {
		goto an
	}
	al = bM
	am = u
ao:
	dE = m.G1
	if dE == 0 {
		goto ap
	}
	aP = al
	an = am
aq:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 7) != 0 {
		goto ar
	}
as:
	dJ = m.G1
	if dJ == 0 {
		goto at
	}
	bP = aP
	bQ = an
au:
	dK = m.G1
	if dK == 0 {
		goto av
	}
	aQ = ak
aw:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 8) != 0 {
		goto ax
	}
ay:
	dO = m.G1
	if dO == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 28
	bV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = bW
	c = b2
	ao = bX
	aR = bY
	aS = bZ
	H = b0
	ap = b1
	goto m
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = p
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 28
	m.StepsLeft = b
	return 0
n:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	g = b9
	goto o
p:
	cb = m.G0
	aT = cb - 32
	m.G0 = aT
	cc = *(*int32)(unsafe.Add(a, _consts[63]))
	I = cc
	d = aT
	goto q
r:
	if I != 0 {
		bd = I
		goto v
	}
	J = d + 24
	goto s
t:
	B = 0
	cf = m.G1
	if cf == 2 {
		goto aA
	}
	L = J
	aV = B
	aW = B
	aX = B
aB:
	co = m.G1
	if co == 2 {
		goto aC
	}
	aY = B
aD:
	cv = m.G1
	if cv == 0 {
		goto aE
	}
	a4 = B
	O = aV
	a5 = aW
	P = aX
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
	as = a5
aH:
	cC = m.G1
	bc = 0
	if base.B2i32(cC == bc)|base.B2i32(aY == bc) != 0 {
		goto aI
	}
g:
	cE = m.G1
	if cE == 0 {
		goto aJ
	}
h:
	cO = m.G1
	if cO == 1 {
		i = e
		j = c
		k = ao
		l = J
		n = H
		o = ap
		p = 0
		goto a
	}
	goto u
aA:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	cl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = ck
	aV = cn
	aW = cl
	aX = cm
	goto aB
aK:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = at
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	goto h
aC:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aY = cu
	goto aD
aE:
	cw = m.G0
	aq = cw - 16
	m.G0 = aq
	aZ = *(*int32)(unsafe.Add(a, _consts[64]))
	a0 = *(*int32)(unsafe.Add(a, _consts[63]))
	if a0 != 0 {
		N = a0
		goto i
	}
	m.StepsLeft = b - 1
	a1 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if a3 == a2 {
		N = a2
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	N = cx
i:
	cy = *(*int32)(unsafe.Add(a, uint32(aZ+44)))
	a4 = base.B2i32(N != cy)
	O = aq
	a5 = N
	P = aZ
	goto aF
aG:
	if a4 == 0 {
		goto aL
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[63]))
	if a8 != 0 {
		ar = a8
		goto j
	}
	m.StepsLeft = b - 1
	a9 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a9
	ba = 0
	bb = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	if bb == ba {
		ar = ba
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	ar = cB
j:
	as = ar
	goto aH
aL:
	a6 = P + 48
	cA = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = cA + 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	goto g
aI:
	at = 0
	m.StepsLeft = b - 1
	Fn11518(m, as, P, at, at, L)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aK
	}
	goto g
aJ:
	m.G0 = O + 16
	goto h
w:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = be
	bf = -1
	R = base.B2i32(c == be)
	au = bf
	x = bf
	goto x
y:
	if R != 0 {
		ax = R
		y = au
		V = H
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[68]))
	bg = base.B2i32(S == 0)
	if S == 0 {
		ax = S
		y = -1
		V = bg
		goto e
	}
	T = S
	U = d + 28
	av = bg
	goto z
A:
	m.StepsLeft = b - 1
	cS = Fn9464(m, T, c, U)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cT = m.G1
	if cT == bh {
		i = e
		j = c
		k = T
		l = U
		n = av
		o = x
		p = bh
		goto a
	}
	aw = cS
	goto B
C:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aw != 0 {
		goto aM
	}
	bi = -1
aN:
	bj = bi
	goto D
aM:
	bi = cV
	goto aN
E:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bk
	W = base.B2i32(e == bk)
	goto F
G:
	if W != 0 {
		az = W
		aA = V
		h = x
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[68]))
	cY = base.B2i32(X == 0)
	if X == 0 {
		az = X
		aA = cY
		h = x
		goto f
	}
	Y = X
	Z = d + 28
	goto H
I:
	m.StepsLeft = b - 1
	c0 = Fn9464(m, Y, e, Z)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = e
		j = c
		k = Y
		l = y
		n = Z
		o = x
		p = 2
		goto a
	}
	ay = c0
	goto J
K:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ay != 0 {
		goto aO
	}
	bm = -1
aP:
	bn = bl
	bo = bm
	goto L
aO:
	bm = bl
	goto aP
M:
	C = -1
	z = base.B2i32(0 <= y)
	goto N
O:
	if z != 0 {
		bD = c
		bE = C
		aI = y
		aJ = z
		goto U
	}
	c5 = base.B2i32(c == 0)
	if c == 0 {
		F = c
		f = C
		u = c5
		q = z
		goto b
	}
	if c&3 == 0 {
		A = c
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c6 == 0 {
		goto aQ
	}
	aa = c + 1
	if aa&3 == 0 {
		A = aa
		goto c
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if c7 == 0 {
		D = aa
		goto d
	}
	ab = c + 2
	if ab&3 == 0 {
		A = ab
		goto c
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c8 == 0 {
		D = ab
		goto d
	}
	bp = 3
	ac = c + bp
	if ac&bp == 0 {
		A = ac
		goto c
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c9 == 0 {
		D = ac
		goto d
	}
	aB = c + 4
	if aB&3 != 0 {
		D = aB
		goto d
	}
	A = aB
c:
	bq = A - 5
	br = A - 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 4
	bt = bq + bs
	aC = br + bs
	bu = *(*int32)(unsafe.Add(a, uint32(aC)))
	bv = -2139062144
	if (16843008-bu|bu)&bv == bv {
		bq = bt
		br = aC
		goto aR
	}
	bw = bt
	aD = aC
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	by = bw + bx
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if da != 0 {
		bw = by
		aD = aD + bx
		goto aS
	}
	D = by
d:
	aE = D - c
aT:
	db = base.B2i32(63 < uint32(aE))
	if 63 < uint32(aE) {
		F = c
		f = C
		u = db
		q = z
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[66]))
	aG = aF + 1
	bz = base.B2i32(256 < aG)
	if 256 < aG {
		goto aU
	}
	E = aG
aV:
	if E < 0 {
		F = c
		f = E
		u = aF
		q = bz
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = E
	aH = E
	ad = aF
	ae = bz
	goto P
aQ:
	aE = 0
	goto aT
aU:
	E = -2
	goto aV
Q:
	m.StepsLeft = b - 1
	dd = Fn4632(m, 28506828, ad, c, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		i = e
		j = c
		k = aH
		l = ad
		n = ae
		o = h
		p = 3
		goto a
	}
	t = dd
	goto R
S:
	bA = base.B2i32(t < 0)
	if t < 0 {
		F = bA
		f = t
		u = t
		q = ae
		goto b
	}
	bB = bA
	bC = t
	goto T
V:
	af = aI & 16777215
	bF = *(*int32)(unsafe.Add(a, _consts[66]))
	dh = base.B2i32(bF <= af)
	if bF <= af {
		goto aW
	}
	bG = af << 4
	di = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[67])))
	bH = bG + 28506836
	bI = di
aX:
	aK = bH
	ag = bI
	aL = af
	goto W
aW:
	bH = dh
	bI = 0
	goto aX
X:
	m.StepsLeft = b - 1
	dk = Fn4639(m, 28506828, e, ag, h)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = e
		j = aK
		k = ag
		l = aL
		n = aJ
		o = h
		p = 4
		goto a
	}
	bJ = dk
	goto Y
Z:
	dn = *(*int32)(unsafe.Add(a, _consts[63]))
	if dn == 0 {
		goto aY
	}
aZ:
	G = f + 3
	goto aa
aY:
	r = *(*int32)(unsafe.Add(a, _consts[64]))
	do = *(*int32)(unsafe.Add(a, uint32(r+184)))
	bK = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if do != bK {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(r+188)))
	dq = *(*int32)(unsafe.Add(a, uint32(r+48)))
	if dp != dq {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10133(m, r, bK)
	a = m.M
	b = m.StepsLeft
k:
	aM = r + 48
	dr = *(*int32)(unsafe.Add(a, uint32(aM)))
	bL = dr - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bL
	*(*int32)(unsafe.Add(a, uint32(d+24))) = bL
	ds = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ds == 0 {
		goto a0
	}
a1:
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(r+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, r+40)
	a = m.M
	b = m.StepsLeft
	goto a1
ab:
	switch G {
	case 0:
		aN = e
		goto ag
	case 1:
	default:
		ak = e
		bM = G
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 256
	du = *(*int32)(unsafe.Add(a, _consts[69]))
	ah = du
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5099(m, ah, 25361125, d)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = ah
		j = G
		k = f
		l = u
		n = q
		o = h
		p = 5
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aN
	dz = *(*int32)(unsafe.Add(a, _consts[23]))
	ai = d + 16
	aj = dz
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25290240, ai)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		i = ai
		j = aj
		k = f
		l = u
		n = q
		o = h
		p = 6
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bN = 0
	al = base.B2i32(f < bN)
	am = bN
	goto ao
ap:
	if al != 0 {
		bP = al
		bQ = am
		goto au
	}
	aO = f & 16777215
	dF = *(*int32)(unsafe.Add(a, _consts[66]))
	if aO < dF {
		goto a2
	}
	bO = am
a3:
	aP = aO
	an = bO
	goto aq
a2:
	dG = *(*int32)(unsafe.Add(a, uint32(aO<<4)+uint32(_consts[67])))
	bO = dG
	goto a3
ar:
	m.StepsLeft = b - 1
	Fn4633(m, ak, an)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = ak
		j = aP
		k = f
		l = an
		n = q
		o = h
		p = 7
		goto a
	}
	goto as
at:
	m.G0 = d + 32
	m.StepsLeft = b
	return f
av:
	dL = *(*int32)(unsafe.Add(a, _consts[23]))
	aQ = dL
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5099(m, aQ, 25252296, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = aQ
		j = bP
		k = f
		l = bQ
		n = q
		o = h
		p = 8
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bG, bH, bI, bJ, bK, A, bL, bM, bN, bO, bP, d, i, j, a2 int32
	var a3, bQ, bR, bS, bT, bU, bV, bW, n, bX, a4, c, al, bY, B, bZ int32
	var b0, a5, J, b1, a6, b2, C, b3, u, b4, b5, a7, b6, b7, am, K int32
	var b8, a8, b9, ca, an, cb, k, a9, cc, cd, ba, bb, ce, cf, ao, L int32
	var cg, ap, ch, ci, cj, ck, cl, N, cm, cn, co, cp, D, O, aq, ar int32
	var cq, cr, cs, ct, cu, cv, cw, P, cx, bc, cy, cz, v, cA, Q, cB int32
	var bd, be, as, cC, cD, bf, cE, at, cF, au, cG, cH, cI, av, aw, ax int32
	var ay, cJ, cK, cL, cM, cN, cO, R, cP, cQ, cR, az, bg, cS, aA, cT int32
	var e, f, cU, cV, cW, cX, cY, cZ, S, c0, c1, c2, c3, T, aB, aC int32
	var aD, c4, c5, c6, c7, c8, c9, da, db, bh, bi, dc, dd, bj, de, df int32
	var dg, dh, di, dj, dk, U, dl, dm, dn, bk, do, V, dp, dq, W, dr int32
	var ds, dt, bl, x, E, du, bm, bn, X, y, dv, aE, dw, dx, bo, aF int32
	var Y, z, dy, bp, dz, F, dA, p, bq, dB, l, dC, br, dD, dE, aG int32
	var Z, aH, dF, dG, dH, aI, dI, bs, bt, dJ, o, dK, bu, bv, dL, dM int32
	var aJ, aa, aK, dN, aL, dO, dP, dQ, dR, dS, ab, dT, dU, dV, dW, G int32
	var ac, aM, aN, dX, dY, dZ, d0, d1, d2, d3, ad, d4, bw, d5, d6, w int32
	var d7, ae, d8, bx, by, aO, d9, ea, bz, eb, aP, ec, aQ, ed, ee, ef int32
	var aR, aS, aT, aU, eg, eh, ei, ej, ek, el, af, em, en, eo, aV, ep int32
	var aW, eq, h, g, er, H, es, et, eu, ev, ew, ex, ag, ey, ez, eA int32
	var eB, ah, aX, aY, aZ, eC, eD, eE, eF, eG, eH, eI, eJ, bA, bB, eK int32
	var eL, bC, eM, eN, eO, eP, eQ, eR, eS, ai, eT, eU, eV, bD, eW, a0 int32
	var eX, eY, aj, eZ, e0, e1, bE, a1, e2, bF, e3, q, r, s, t, e4 int32
	var e5, e6, e7, e8, e9, I, fa, fb, fc int32
	ak = 0
	bG = m.G1
	if bG == 2 {
		goto q
	}
	d = l0
	i = l1
	j = l2
	a2 = ak
	a3 = ak
r:
	bQ = m.G1
	if bQ == 2 {
		goto s
	}
	n = ak
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
	c = a2
	al = a3
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	B = al
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	J = B
z:
	b1 = m.G1
	if b1 == 0 {
		goto A
	}
	C = J
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	K = C
D:
	b8 = m.G1
	a8 = 0
	if base.B2i32(b8 == a8)|base.B2i32(n == a8) != 0 {
		goto E
	}
	an = c
F:
	cb = m.G1
	if cb == 0 {
		x = an
		E = K
		goto d
	}
	k = an
	a9 = K
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
	L = a9
I:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(n == 1) != 0 {
		goto J
	}
	aA = k
K:
	cT = m.G1
	if cT == 0 {
		x = aA
		E = L
		goto d
	}
	e = aA
	f = L
a:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(n == 2) != 0 {
		goto L
	}
	V = e
M:
	dp = m.G1
	if dp == 0 {
		goto N
	}
	W = f
O:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
	bl = V
Q:
	x = bl
	E = W
d:
	du = m.G1
	if du == 0 {
		goto R
	}
	bn = x
S:
	X = bn
	y = E
k:
	dv = m.G1
	if dv == 0 {
		goto T
	}
	Y = d
	z = X
U:
	dy = m.G1
	if dy == 0 {
		goto V
	}
	F = Y
W:
	dA = m.G1
	if dA == 0 {
		goto X
	}
	Z = F
	aH = z
Y:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
	aI = Z
aa:
	dI = m.G1
	if dI == 0 {
		a1 = aI
		goto l
	}
	bs = aI
	bt = aH
ab:
	dJ = m.G1
	if dJ == 0 {
		goto ac
	}
	aa = bs
	aK = bt
ad:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(n == 5) != 0 {
		goto ae
	}
	aW = aa
af:
	eq = m.G1
	if eq == 0 {
		a1 = aW
		goto l
	}
	h = aW
	g = aK
b:
	er = m.G1
	if er != 0 {
		goto ag
	}
	H = j + 4
ah:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(n == 6) != 0 {
		goto ai
	}
	a0 = g
aj:
	eX = m.G1
	if eX == 0 {
		goto ak
	}
	aj = H
al:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(n == 7) != 0 {
		goto am
	}
	bE = aj
an:
	a1 = bE
l:
	e2 = m.G1
	bF = 0
	if base.B2i32(e2 == bF)&base.B2i32(a1 <= bF) != 0 {
		goto e
	}
m:
	e3 = m.G1
	if e3 == 0 {
		goto ao
	}
e:
	m.StepsLeft = b
	return
q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = bL
	i = bP
	j = bM
	a2 = bN
	a3 = bO
	goto r
c:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = t
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = s
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 20
	m.StepsLeft = b
	return
s:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	n = bW
	goto t
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	c = a4
	al = base.B2i32(a4 != 10)
	goto v
w:
	if al != 0 {
		B = base.B2i32(d&c&1 == 0)
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	goto m
y:
	if B != 0 {
		goto n
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if b0&1 != 0 {
		goto n
	}
	if c < d {
		X = c
		y = B
		goto k
	}
	if d < c {
		goto ap
	}
	a5 = 0
aq:
	x = a5
	E = B
	goto d
n:
	J = base.B2i32(d == 0)
	goto z
ap:
	a5 = -1
	goto aq
A:
	if J != 0 {
		e = c
		f = J
		goto a
	}
	a6 = d & 3
	if a6 != 0 {
		e = c
		f = a6
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	C = b2&31 - 4
	goto B
C:
	switch C {
	case 0:
		k = c
		a9 = C
		goto G
	case 1:
	default:
		e = c
		f = C
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b4 = *(*int32)(unsafe.Add(a, _consts[22]))
	if u != b4 {
		e = c
		f = u
		goto a
	}
	if c == 0 {
		e = c
		f = u
		goto a
	}
	if c&3 != 0 {
		e = c
		f = u
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5&31 != 5 {
		e = c
		f = u
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b6 = base.B2i32(a7 != u)
	if a7 != u {
		e = c
		f = b6
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	am = b7 & 4
	if am != 0 {
		e = c
		f = am
		goto a
	}
	K = am
	goto D
E:
	m.StepsLeft = b - 1
	b9 = Fn9698(m, d, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		q = d
		r = c
		s = K
		t = 0
		goto c
	}
	an = b9
	goto F
H:
	cd = base.B2i32(k == 0)
	if k == 0 {
		e = k
		f = cd
		goto a
	}
	ba = k & 3
	if ba != 0 {
		e = k
		f = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	ce = base.B2i32(bb&31 != 4)
	if bb&31 != 4 {
		e = k
		f = ce
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	ao = cf & 2
	if ao != 0 {
		e = k
		f = ao
		goto a
	}
	L = ao
	goto I
J:
	ap = 0
	ch = m.G1
	if ch == 2 {
		goto ar
	}
	D = d
	O = k
	aq = ap
	ar = ap
as:
	cq = m.G1
	if cq == 2 {
		goto at
	}
	P = ap
au:
	cx = m.G1
	bc = 0
	if base.B2i32(cx == bc)|base.B2i32(P == bc) != 0 {
		goto av
	}
	v = aq
aw:
	cA = m.G1
	if cA != 0 {
		goto ax
	}
	Q = base.B2i32(v == 2)
ay:
	cB = m.G1
	if cB == 0 {
		goto az
	}
	as = D
aA:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(P == 1) != 0 {
		goto aB
	}
	at = as
aC:
	cF = m.G1
	if cF == 0 {
		goto aD
	}
	au = at
aE:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(P == 2) != 0 {
		goto aF
	}
aG:
	cI = m.G1
	if cI == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bg = 1
	cS = m.G1
	if cS == bg {
		q = d
		r = k
		s = L
		t = bg
		goto c
	}
	aA = az
	goto K
ar:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	cn = *(*int32)(unsafe.Add(a, uint32(N)+8))
	co = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(N)+4))
	D = cm
	O = cp
	aq = cn
	ar = co
	goto as
g:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = ay
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(R))) = av
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ax
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	az = 0
	goto f
at:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	P = cw
	goto au
av:
	m.StepsLeft = b - 1
	cy = Fn7483(m, D, O)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		av = D
		aw = aq
		ax = ar
		ay = 0
		goto g
	}
	v = cy
	goto aw
ax:
	Q = ar
	goto ay
az:
	if Q != 0 {
		au = D
		goto aE
	}
	bd = 0
	be = base.B2i32(v&1 == bd)
	if be != bd {
		as = be
		goto aA
	}
	az = v >> 1
	goto f
aB:
	m.StepsLeft = b - 1
	cD = Fn7484(m, v)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cE = m.G1
	if cE == bf {
		av = as
		aw = v
		ax = Q
		ay = bf
		goto g
	}
	at = cD
	goto aC
aD:
	az = at
	goto f
aF:
	m.StepsLeft = b - 1
	Fn4518(m, au, O, 25240472)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		av = au
		aw = v
		ax = Q
		ay = 2
		goto g
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cV = m.G1
	if cV == 2 {
		goto aI
	}
	T = d
	aB = 135
	aC = 1
	aD = j
aJ:
	c4 = m.G1
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	bh = 0
aL:
	if base.B2i32(c4 == 0)|base.B2i32(bh == 0) != 0 {
		goto aM
	}
	bj = T
aN:
	de = m.G1
	if de == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	do = m.G1
	if do == 1 {
		q = d
		r = e
		s = f
		t = 2
		goto c
	}
	V = bk
	goto M
aI:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(S)))
	c1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = c0
	aB = c1
	aC = c2
	aD = c3
	goto aJ
aP:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aD
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bk = 0
	goto o
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bh = db
	goto aL
aM:
	bi = 1
	m.StepsLeft = b - 1
	dc = Fn10948(m, T, aB, aC, aD, bi)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == bi {
		goto aP
	}
	bj = dc
	goto aN
aO:
	bk = bj
	goto o
N:
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	W = dq
	goto O
P:
	m.StepsLeft = b - 1
	ds = Fn4251(m, V, d, W)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		q = d
		r = V
		s = W
		t = 3
		goto c
	}
	bl = ds
	goto Q
R:
	bm = base.B2i32(0 <= x)
	if 0 <= x {
		X = bm
		y = E
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	bn = bm
	goto S
T:
	if i&1 == 0 {
		aF = X
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dw = base.B2i32(aE&1 == 0)
	if aE&1 == 0 {
		aF = dw
		goto h
	}
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	bo = dx & 1
	if bo != 0 {
		aF = bo
		goto h
	}
	if aE < i {
		goto m
	}
	goto e
h:
	Y = base.B2i32(i == 0)
	z = aF
	goto U
V:
	if Y != 0 {
		h = Y
		g = z
		goto b
	}
	bp = i & 3
	if bp != 0 {
		h = bp
		g = z
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	F = dz&31 - 4
	goto W
X:
	switch F {
	case 0:
		bs = F
		bt = z
		goto ab
	case 1:
	default:
		h = F
		g = z
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bq = *(*int32)(unsafe.Add(a, _consts[22]))
	dB = base.B2i32(p != bq)
	if p != bq {
		h = dB
		g = p
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if l == 0 {
		h = l
		g = p
		goto b
	}
	if l&3 != 0 {
		h = l
		g = p
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l)))
	if dC&31 != 5 {
		h = l
		g = p
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+4)))
	dD = base.B2i32(p != br)
	if p != br {
		h = l
		g = dD
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	aG = dE & 4
	if aG != 0 {
		h = l
		g = aG
		goto b
	}
	Z = l
	aH = aG
	goto Y
Z:
	m.StepsLeft = b - 1
	dG = Fn9698(m, i, Z)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		q = Z
		r = aH
		s = y
		t = 4
		goto c
	}
	aI = dG
	goto aa
ac:
	o = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dK = base.B2i32(o == 0)
	if o == 0 {
		h = o
		g = dK
		goto b
	}
	bu = o & 3
	if bu != 0 {
		h = o
		g = bu
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	dL = base.B2i32(bv&31 != 4)
	if bv&31 != 4 {
		h = o
		g = dL
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	aJ = dM & 2
	if aJ != 0 {
		h = o
		g = aJ
		goto b
	}
	aa = o
	aK = aJ
	goto ad
ae:
	aL = 0
	dO = m.G1
	if dO == 2 {
		goto aQ
	}
	G = i
	ac = aa
	aM = aL
	aN = aL
aR:
	dX = m.G1
	if dX == 2 {
		goto aS
	}
	ad = aL
aT:
	d4 = m.G1
	bw = 0
	if base.B2i32(d4 == bw)|base.B2i32(ad == bw) != 0 {
		goto aU
	}
	w = aM
aV:
	d7 = m.G1
	if d7 != 0 {
		goto aW
	}
	ae = base.B2i32(w == 2)
aX:
	d8 = m.G1
	if d8 == 0 {
		goto aY
	}
	aO = G
aZ:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(ad == 1) != 0 {
		goto a0
	}
	aP = aO
a1:
	ec = m.G1
	if ec == 0 {
		goto a2
	}
	aQ = aP
a3:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(ad == 2) != 0 {
		goto a4
	}
a5:
	ef = m.G1
	if ef == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ep = m.G1
	if ep == 1 {
		q = aa
		r = aK
		s = y
		t = 5
		goto c
	}
	aW = aV
	goto af
aQ:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 16
	dS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	dU = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	G = dT
	ac = dW
	aM = dU
	aN = dV
	goto aR
j:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = aU
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aR
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aT
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	aV = 0
	goto i
aS:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ad = d3
	goto aT
aU:
	m.StepsLeft = b - 1
	d5 = Fn7483(m, G, ac)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		aR = G
		aS = aM
		aT = aN
		aU = 0
		goto j
	}
	w = d5
	goto aV
aW:
	ae = aN
	goto aX
aY:
	if ae != 0 {
		aQ = G
		goto a3
	}
	bx = 0
	by = base.B2i32(w&1 == bx)
	if by != bx {
		aO = by
		goto aZ
	}
	aV = w >> 1
	goto i
a0:
	m.StepsLeft = b - 1
	ea = Fn7484(m, w)
	a = m.M
	b = m.StepsLeft
	bz = 1
	eb = m.G1
	if eb == bz {
		aR = aO
		aS = w
		aT = ae
		aU = bz
		goto j
	}
	aP = ea
	goto a1
a2:
	aV = aP
	goto i
a4:
	m.StepsLeft = b - 1
	Fn4518(m, aQ, ac, 25240472)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aR = aQ
		aS = w
		aT = ae
		aU = 2
		goto j
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	H = h
	goto ah
ai:
	et = m.G1
	if et == 2 {
		goto a7
	}
	ah = i
	aX = 135
	aY = 1
	aZ = H
a8:
	eC = m.G1
	eD = m.G1
	if eD == 2 {
		goto a9
	}
	bA = 0
ba:
	if base.B2i32(eC == 0)|base.B2i32(bA == 0) != 0 {
		goto bb
	}
	bC = ah
bc:
	eM = m.G1
	if eM == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eW = m.G1
	if eW == 1 {
		q = H
		r = g
		s = y
		t = 6
		goto c
	}
	a0 = bD
	goto aj
a7:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(ag)))
	ez = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = ey
	aX = ez
	aY = eA
	aZ = eB
	goto a8
be:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aZ
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	bD = 0
	goto p
a9:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bA = eJ
	goto ba
bb:
	bB = 1
	m.StepsLeft = b - 1
	eK = Fn10948(m, ah, aX, aY, aZ, bB)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == bB {
		goto be
	}
	bC = eK
	goto bc
bd:
	bD = bC
	goto p
ak:
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	aj = eY
	goto al
am:
	m.StepsLeft = b - 1
	e0 = Fn4251(m, a0, i, aj)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		q = aj
		r = a0
		s = y
		t = 7
		goto c
	}
	bE = e0
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = i
	goto e
}
func Fn4831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cP, cQ, cR, cS, cT, d, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, bu, L, A, v, aI, N, bv, bw, bx, by, O, P, c6 int32
	var c7, c8, c9, da, db, dc, f, dd, de, aJ, df, ad, bz, bA, bB, dg int32
	var aK, B, aL, Q, R, C, ae, dh, bC, bD, di, dj, dk, dl, dm, bE int32
	var dn, do, af, bF, dp, dq, dr, ds, dt, du, dv, bG, dw, dx, aM, dy int32
	var bH, dz, dA, bI, dB, dC, dD, dE, dF, dG, dH, bJ, dI, dJ, dK, bK int32
	var dL, c, dM, ag, dN, dO, dP, aN, dQ, dR, dS, dT, dU, ah, dV, dW int32
	var dX, dY, w, ai, bL, aO, dZ, d0, d1, d2, d3, d4, d5, aP, d6, d7 int32
	var aj, d8, bM, d9, ea, g, eb, aQ, ec, ed, bN, ee, ef, bO, eg, bP int32
	var bQ, bR, eh, ei, ej, ek, el, em, ak, en, eo, ep, aR, bS, eq, bT int32
	var S, er, aS, es, et, eu, bU, bV, x, y, z, h, T, bW, bX, ev int32
	var bY, aT, D, ew, bZ, ex, ey, b0, b1, b2, al, E, F, ez, b3, b4 int32
	var eA, aU, U, G, i, eB, b5, eC, H, eD, eE, eF, eG, eH, am, eI int32
	var eJ, eK, eL, aV, b6, b7, b8, eM, eN, eO, eP, eQ, eR, eS, aW, eT int32
	var eU, b9, an, aX, eV, ca, cb, cc, I, J, cd, aY, ao, ce, eW, cf int32
	var eX, aZ, cg, ap, V, a0, a1, W, X, a2, a3, eY, ch, ci, eZ, e0 int32
	var aq, cj, e1, a4, e2, ar, as, e3, e4, ck, e5, cl, cm, cn, e6, e7 int32
	var e8, e9, fa, fb, at, fc, fd, fe, co, ff, a5, fg, cp, fh, au, fi int32
	var fj, a6, fk, av, aw, fl, fm, fn, a7, fo, a8, ax, fp, j, fq, fr int32
	var fs, ft, fu, Y, fv, fw, fx, fy, fz, a9, ba, cq, cr, cs, fA, fB int32
	var fC, fD, fE, fF, fG, bb, fH, fI, ct, bc, bd, fJ, cu, cv, cw, cx int32
	var K, be, bf, bg, cy, fK, cz, fL, bh, cA, ay, bi, bj, Z, bk, fM int32
	var cB, cC, fN, fO, az, fP, aa, fQ, cD, fR, cE, fS, cF, cG, fT, fU int32
	var fV, fW, fX, fY, ab, fZ, f0, f1, cH, f2, bl, f3, bm, bn, bo, f4 int32
	var f5, f6, cI, aA, aB, aC, f7, aD, aE, ac, aF, bp, f8, aG, cJ, cK int32
	var cL, bq, f9, cM, cN, ga, br, bs, aH, bt, gb, gc, gd, cO, ge, l int32
	var n, o, p, q, r, s, t, u, gf, gg, gh, gi, gj, gk, e, gl int32
	var gm, gn int32
	k = 0
	cP = m.G1
	if cP == 2 {
		goto p
	}
	bu = l0
	L = l1
	A = l2
	v = l3
	aI = l4
	N = k
	bv = k
	bw = k
	bx = k
	by = k
	O = k
	P = k
q:
	c6 = m.G1
	if c6 == 2 {
		goto r
	}
	f = k
s:
	dd = m.G1
	if dd == 0 {
		goto t
	}
	B = bu
	aL = L
	Q = bv
	R = bw
	C = bx
	ae = by
u:
	dh = m.G1
	bC = 0
	if base.B2i32(dh == bC)|base.B2i32(f == bC) != 0 {
		goto v
	}
	c = aI
w:
	dM = m.G1
	if dM != 0 {
		goto x
	}
	ag = 2
y:
	dN = m.G1
	if dN == 0 {
		goto z
	}
A:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	bT = ag
C:
	S = bT
g:
	er = m.G1
	if er != 0 {
		goto D
	}
	aS = 0
E:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	eu = m.G1
	if eu == 0 {
		goto H
	}
	bU = B
	bV = S
	x = O
	y = P
I:
	z = bU
	h = bV
	T = aS
	bW = v
	bX = N
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = m.G1
	if ev == 0 {
		goto K
	}
	aT = bW
	D = bX
L:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	al = z
	E = aT
	F = D
N:
	ez = m.G1
	if ez == 0 {
		goto O
	}
	U = al
	G = h
	i = T
P:
	eB = m.G1
	if U != 0 {
		goto Q
	}
	b5 = 1
R:
	if b5 != 0 {
		goto S
	}
	cp = U
T:
	fh = m.G1
	if fh != 0 {
		goto U
	}
	au = base.B2i32(G != 1)
V:
	fi = m.G1
	if fi == 0 {
		goto W
	}
	av = au
	aw = G
X:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	a7 = av
Z:
	fo = m.G1
	if fo == 0 {
		aA = a7
		aB = aw
		aC = i
		goto d
	}
	a8 = a7
	ax = aw
aa:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	bl = a8
ac:
	f3 = m.G1
	if f3 == 0 {
		aA = bl
		aB = ax
		aC = i
		goto d
	}
	bm = bl
	bn = ax
	bo = i
ad:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
	cI = bm
af:
	aA = cI
	aB = bn
	aC = bo
d:
	f7 = m.G1
	if f7 == 0 {
		goto ag
	}
	aD = aA
	aE = aB
	ac = aC
	aF = E
	bp = F
h:
	f8 = m.G1
	if f8 == 0 {
		goto ah
	}
	aH = aF
	bt = bp
ai:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	cO = aH
ak:
	ge = m.G1
	if ge == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 48
	cT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = cU
	L = c5
	A = cV
	v = cW
	aI = cX
	N = cY
	bv = cZ
	bw = c0
	bx = c1
	by = c2
	O = c3
	P = c4
	goto q
a:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = u
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = t
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 48
	m.StepsLeft = b
	return 0
r:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	f = dc
	goto s
t:
	de = m.G0
	aJ = de - 16
	m.G0 = aJ
	df = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(L+8)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ad
	bz = L + 12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA + 1
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bB&8192 != 0 {
		goto am
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	aK = dg
an:
	B = aK + 1
	aL = aK
	Q = aJ
	R = ad
	C = bA
	ae = df
	goto u
am:
	aK = int32(uint32(bB)>>15) & 127
	goto an
v:
	bD = 0
	di = m.G1
	if di == 2 {
		goto ao
	}
	af = B
	bF = bD
ap:
	dp = m.G1
	if dp == 2 {
		goto aq
	}
	bG = bD
ar:
	dw = m.G1
	if dw == 0 {
		goto as
	}
	aM = bF
at:
	dy = m.G1
	bH = 0
	if base.B2i32(dy == bH)|base.B2i32(bG == bH) != 0 {
		goto au
	}
	bI = af
av:
	dB = m.G1
	if dB == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dL = m.G1
	if dL == 1 {
		l = B
		n = aL
		o = A
		p = v
		q = aI
		r = N
		s = O
		t = P
		u = 0
		goto a
	}
	c = bK
	goto w
ao:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(bE)))
	do = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	af = dn
	bF = do
	goto ap
ax:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = af
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aM
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
	bK = 0
	goto i
aq:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bG = dv
	goto ar
as:
	dx = *(*int32)(unsafe.Add(a, _consts[52]))
	aM = dx
	goto at
au:
	m.StepsLeft = b - 1
	dz = Fn4026(m, aM, af)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto ax
	}
	bI = dz
	goto av
aw:
	bK = bI
	goto i
x:
	ag = aL
	goto y
z:
	switch A {
	case 0:
		S = ag
		goto g
	case 1:
		goto ay
	default:
	}
	goto A
ay:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	S = dO
	goto g
B:
	aN = 0
	dQ = m.G1
	if dQ == 2 {
		goto az
	}
	w = A
	ai = v
	bL = aN
	aO = aN
aA:
	dZ = m.G1
	if dZ == 2 {
		goto aB
	}
	aP = aN
aC:
	d6 = m.G1
	if d6 == 0 {
		goto aD
	}
	aj = bL
aE:
	d8 = m.G1
	bM = 0
	if base.B2i32(d8 == bM)|base.B2i32(aP == bM) != 0 {
		goto aF
	}
	g = aj
aG:
	eb = m.G1
	if eb != 0 {
		goto aH
	}
	aQ = base.B2i32(w <= 0)
aI:
	ec = m.G1
	if ec == 0 {
		goto aJ
	}
aK:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aP == 1) != 0 {
		goto aL
	}
aM:
	ef = m.G1
	if ef == 0 {
		goto aN
	}
e:
	eg = m.G1
	if eg == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bS = 1
	eq = m.G1
	if eq == bS {
		l = B
		n = ag
		o = A
		p = v
		q = c
		r = N
		s = O
		t = P
		u = bS
		goto a
	}
	bT = aR
	goto C
az:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ah)))
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	w = dV
	ai = dY
	bL = dW
	aO = dX
	goto aA
j:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bR
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bQ
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	aR = 0
	goto f
aB:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aP = d5
	goto aC
aD:
	d7 = *(*int32)(unsafe.Add(a, _consts[52]))
	aj = d7
	goto aE
aF:
	m.StepsLeft = b - 1
	d9 = Fn4026(m, aj, w)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bP = aj
		bQ = aO
		bR = 0
		goto j
	}
	g = d9
	goto aG
aH:
	aQ = aO
	goto aI
aJ:
	if aQ != 0 {
		goto e
	}
	if ai == 0 {
		goto e
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4030(m, g, 0, w, ai, g)
	a = m.M
	b = m.StepsLeft
	bN = 1
	ee = m.G1
	if ee == bN {
		bP = g
		bQ = aQ
		bR = bN
		goto j
	}
	goto aM
aN:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if bO&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bO&-4161537 | w<<15
	aR = g
	goto f
aO:
	aR = g
	goto f
D:
	aS = A
	goto E
F:
	m.StepsLeft = b - 1
	Fn4043(m, c, 0, S)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		l = B
		n = S
		o = aS
		p = v
		q = c
		r = N
		s = O
		t = P
		u = 2
		goto a
	}
	goto G
H:
	bU = R + 12
	bV = 0
	x = R + 20
	y = C << 2
	goto I
K:
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	aT = bY & 8192
	D = bY
	goto L
M:
	if aT == 0 {
		goto aP
	}
	b0 = base.B2i32(uint32(h) < uint32(int32(uint32(D)>>15)&127))
	if uint32(h) < uint32(int32(uint32(D)>>15)&127) {
		aD = z
		aE = h
		ac = T
		aF = z
		bp = b0
		goto h
	}
	b1 = z
	b2 = b0
aQ:
	al = base.B2i32(ae != 2)
	E = b1
	F = b2
	goto N
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	ex = base.B2i32(bZ <= h)
	if bZ <= h {
		b1 = ex
		b2 = D
		goto aQ
	}
	ey = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = z
	aE = h
	ac = T
	aF = ey
	bp = D
	goto h
O:
	if al != 0 {
		bm = al
		bn = h
		bo = T
		goto ad
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = b3 & 8192
	if b4 != 0 {
		goto aR
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aU = eA
aS:
	U = base.B2i32(aU < 2)
	G = aU
	i = b4
	goto P
aR:
	aU = int32(uint32(b3)>>15) & 127
	goto aS
Q:
	b5 = eB
	goto R
S:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 3) != 0 {
		goto aT
	}
	a5 = U
aU:
	fg = m.G1
	if fg == 0 {
		aA = a5
		aB = G
		aC = i
		goto d
	}
	cp = a5
	goto T
aT:
	H = 0
	eD = m.G1
	if eD == 2 {
		goto aV
	}
	aV = c
	b6 = H
	b7 = H
	b8 = H
aW:
	eM = m.G1
	if eM == 2 {
		goto aX
	}
	aW = H
aY:
	eT = m.G1
	if eT == 0 {
		goto aZ
	}
	I = aV
	J = b6
	cd = H
	aY = b7
	ao = b8
	ce = H
a0:
	eW = m.G1
	if eW == 0 {
		goto a1
	}
	a2 = I
	a3 = J
a2:
	eY = m.G1
	ch = 0
	if base.B2i32(eY == ch)|base.B2i32(aW == ch) != 0 {
		goto a3
	}
a4:
	e0 = m.G1
	if e0 == 0 {
		goto a5
	}
	aq = a2
	cj = a3
a6:
	e1 = m.G1
	if e1 != 0 {
		goto a7
	}
	a4 = ao + 12
a8:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aW == 1) != 0 {
		goto a9
	}
	ck = aq
ba:
	e5 = m.G1
	if e5 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ff = m.G1
	if ff == 1 {
		l = U
		n = G
		o = i
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 3
		goto a
	}
	a5 = co
	goto aU
aV:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(am)))
	eJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	aV = eI
	b6 = eJ
	b7 = eL
	b8 = eK
	goto aW
l:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = cn
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cl
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aY
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 16
	co = 0
	goto k
aX:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	aW = eS
	goto aY
aZ:
	eU = m.G0
	b9 = 16
	an = eU - b9
	m.G0 = an
	aX = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aV
	eV = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(eV+b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = cb & 2147418113
	I = ca
	J = cc
	cd = base.B2i32(cc == 858980353)
	aY = aX
	ao = an
	ce = cb
	goto a0
a1:
	if cd != 0 {
		W = I
		X = J
		goto b
	}
	if J == 1145307137 {
		W = I
		X = J
		goto b
	}
	if ce&2 == 0 {
		goto bc
	}
	ap = I
	V = J
bd:
	if V == 858980353 {
		W = ap
		X = V
		goto b
	}
	a0 = base.B2i32(V == 1145307137)
	if V == 1145307137 {
		W = ap
		X = a0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	if a1 != 0 {
		aq = a1
		cj = a0
		goto a6
	}
	W = a1
	X = a0
b:
	a2 = W
	a3 = X
	goto a2
bc:
	cf = I
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cf-4)))
	aZ = eX & -4
	cg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cg&2 == 0 {
		cf = aZ
		goto be
	}
	ap = aZ
	V = cg & 2147418113
	goto bd
a3:
	ci = 0
	m.StepsLeft = b - 1
	Fn10902(m, 25235692, 2, ci)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		cl = a2
		cm = a3
		cn = ci
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	a4 = cj
	goto a8
a9:
	ar = 1
	as = 0
	m.StepsLeft = b - 1
	e3 = Fn11113(m, aY, aq, ar, a4, as, as, as, as, ar)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == ar {
		cl = aq
		cm = a4
		cn = ar
		goto l
	}
	ck = e3
	goto ba
bb:
	m.G0 = ao + 16
	co = ck
	goto k
U:
	au = cp
	goto V
W:
	if au != 0 {
		a8 = au
		ax = G
		goto aa
	}
	if i != 0 {
		goto bf
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a6 = fj
bg:
	fk = *(*int32)(unsafe.Add(a, uint32(a6)))
	av = fk
	aw = a6
	goto X
bf:
	a6 = c + 12
	goto bg
Y:
	m.StepsLeft = b - 1
	fm = Fn11114(m, av)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		l = av
		n = aw
		o = i
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 4
		goto a
	}
	a7 = fm
	goto Z
ab:
	j = 0
	fq = m.G1
	if fq == 2 {
		goto bh
	}
	a9 = j
	ba = j
	cq = j
	cr = j
	cs = j
bi:
	fA = m.G1
	if fA == 2 {
		goto bj
	}
	bb = j
bk:
	fH = m.G1
	if fH == 0 {
		goto bl
	}
	cx = j
	K = cq
	be = cr
	bf = j
	bg = cs
	cy = j
bm:
	fK = m.G1
	if fK == 0 {
		goto bn
	}
	bk = K
bo:
	fM = m.G1
	cB = 0
	if base.B2i32(fM == cB)|base.B2i32(bb == cB) != 0 {
		goto bp
	}
bq:
	fO = m.G1
	if fO == 0 {
		goto br
	}
	az = bk
bs:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(bb == 1) != 0 {
		goto bt
	}
	cE = az
bu:
	fS = m.G1
	if fS == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f2 = m.G1
	if f2 == 1 {
		l = a8
		n = ax
		o = i
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 5
		goto a
	}
	bl = cH
	goto ac
bh:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 20
	fu = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(Y)))
	fw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	a9 = fv
	ba = fw
	cq = fx
	cr = fz
	cs = fy
	goto bi
n:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = cG
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = be
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 20
	cH = 0
	goto m
bj:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bb = fG
	goto bk
bl:
	fI = m.G0
	ct = 16
	bc = fI - ct
	m.G0 = bc
	bd = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = bd
	fJ = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(fJ+ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = cv & 2147418113
	cx = base.B2i32(cw == 858980353)
	K = cu
	be = bd
	bf = cw
	bg = bc
	cy = cv
	goto bm
bn:
	if cx != 0 {
		Z = K
		goto c
	}
	if bf == 1145307137 {
		Z = K
		goto c
	}
	if cy&2 == 0 {
		goto bw
	}
	ay = K
	bi = bf
bx:
	if bi == 858980353 {
		Z = ay
		goto c
	}
	if bi == 1145307137 {
		Z = ay
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	if bj != 0 {
		az = bj
		goto bs
	}
	Z = bj
c:
	bk = Z
	goto bo
bw:
	cz = K
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cz-4)))
	bh = fL & -4
	cA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cA&2 == 0 {
		cz = bh
		goto by
	}
	ay = bh
	bi = cA & 2147418113
	goto bx
bp:
	cC = 0
	m.StepsLeft = b - 1
	Fn10902(m, 25235692, 2, cC)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		cF = bk
		cG = cC
		goto n
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	aa = 0
	m.StepsLeft = b - 1
	fQ = Fn11113(m, be, az, a9, ba, aa, aa, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	cD = 1
	fR = m.G1
	if fR == cD {
		cF = az
		cG = cD
		goto n
	}
	cE = fQ
	goto bu
bv:
	m.G0 = bg + 16
	cH = cE
	goto m
ae:
	m.StepsLeft = b - 1
	f5 = Fn4046(m, ae, c)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		l = bm
		n = bn
		o = bo
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 6
		goto a
	}
	cI = f5
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Q + 12
	m.G0 = Q + 16
	m.StepsLeft = b
	return 2
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(ac+aF)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cJ&8192 == 0 {
		goto bz
	}
	bq = base.B2i32(C < int32(uint32(cJ)>>15)&127)
	if bq == 0 {
		br = bq
		bs = 2
		goto o
	}
	cM = bq
	cN = aG + 12
bA:
	ga = *(*int32)(unsafe.Add(a, uint32(cN+y)))
	br = cM
	bs = ga
o:
	aH = bs
	bt = br
	goto ai
bB:
	f9 = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	cM = cL
	cN = f9
	goto bA
bz:
	cK = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	cL = base.B2i32(C < cK)
	if C < cK {
		goto bB
	}
	br = cL
	bs = 2
	goto o
aj:
	m.StepsLeft = b - 1
	gc = Fn4046(m, c, aH)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		l = aD
		n = aE
		o = ac
		p = aH
		q = c
		r = bt
		s = x
		t = y
		u = 7
		goto a
	}
	cO = gc
	goto ak
al:
	z = aD
	h = aE + 1
	T = ac + 4
	bW = cO
	bX = bt
	goto J
}
func Fn5075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bC, bD, bE, bF, bG, f, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, h, B, O, P, aP, Q, R, S, x, F, G, v, bT int32
	var bU, bV, bW, bX, bY, bZ, i, b0, H, b1, b2, aQ, aR, aS, aT, C int32
	var ax, D, b3, T, b4, aU, ay, az, aA, b5, aV, b6, b7, aW, U, b8 int32
	var aX, b9, aY, ca, aZ, I, Z, aa, c, cb, a0, aB, aC, cc, cd, a1 int32
	var ce, a2, aD, e, cf, a3, a4, a5, cg, a6, ab, ac, ch, a7, ci, cj int32
	var ck, cl, cm, a8, cn, co, ad, a9, cp, cq, cr, cs, ct, cu, cv, ba int32
	var cw, cx, aE, cy, bb, cz, cA, bc, cB, cC, cD, cE, cF, cG, cH, bd int32
	var cI, cJ, cK, be, cL, d, cM, cN, ae, cO, cP, cQ, bf, cR, bg, bh int32
	var bi, bj, y, z, A, bk, w, bl, cS, bm, af, ag, cT, bn, bo, cU int32
	var bp, bq, br, ah, J, K, cV, aF, aG, cW, cX, aH, cY, ai, L, cZ int32
	var bs, aj, c0, c1, c2, ak, c3, aI, c4, c5, c6, c7, c8, aJ, c9, da int32
	var db, V, bt, bu, dc, dd, de, df, dg, dh, di, bv, dj, bw, dk, al int32
	var am, dl, bx, aK, dm, dn, E, do, aL, by, dp, bz, bA, dq, dr, ds int32
	var dt, du, dv, aM, dw, dx, dy, bB, dz, an, dA, dB, dC, W, X, aN int32
	var N, dD, dE, dF, ao, dG, dH, dI, aO, dJ, Y, ap, aq, ar, as, at int32
	var au, av, aw, dK, dL, dM, j, k, l, n, o, p, q, r, s, t int32
	var dN, dO, dP, dQ, dR, dS, g, dT, dU, dV int32
	u = 0
	bC = m.G1
	if bC == 2 {
		goto h
	}
	h = l0
	B = l1
	O = l2
	P = l3
	aP = u
	Q = u
	R = u
	S = u
	x = u
	F = u
	G = u
	v = u
i:
	bT = m.G1
	if bT == 2 {
		goto j
	}
	i = u
k:
	b0 = m.G1
	if b0 != 0 {
		goto l
	}
	H = base.B2i32(h == 0)
m:
	b1 = m.G1
	if b1 == 0 {
		goto n
	}
	aT = H
	C = Q
	ax = R
	D = S
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	az = aT
	aA = ax
q:
	b5 = m.G1
	aV = 0
	if base.B2i32(b5 == aV)|base.B2i32(i == aV) != 0 {
		goto r
	}
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	aW = az
	U = aA
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	I = h
	Z = aW
	aa = F
	c = G
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	aC = Z
y:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	a2 = aa
A:
	aD = aC
	e = a2
c:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	ab = I
	ac = aD
C:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
	d = x
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	ae = ab
G:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
	bf = ae
I:
	cR = m.G1
	if cR == 0 {
		goto J
	}
	bh = bf
	bi = ac
	bj = U
	y = v
K:
	z = bh
	A = bi
	bk = C
	w = bj
	bl = D
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = m.G1
	if cS == 0 {
		goto M
	}
	af = bk
	ag = bl
N:
	cT = m.G1
	if cT == 0 {
		goto O
	}
	ah = z
	J = af
	K = ag
P:
	cV = m.G1
	if cV == 0 {
		goto Q
	}
	aG = ah
R:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
T:
	aH = aG
d:
	cY = m.G1
	if cY == 0 {
		goto U
	}
	ai = aH
	L = A
V:
	cZ = m.G1
	if cZ == 0 {
		goto W
	}
	aj = ai
X:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 5) != 0 {
		goto Y
	}
Z:
	c2 = m.G1
	if c2 == 0 {
		goto aa
	}
	ak = aj
ab:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(i == 6) != 0 {
		goto ac
	}
	an = ak
ad:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(i == 7) != 0 {
		goto ae
	}
af:
	dC = m.G1
	if dC == 0 {
		goto ag
	}
	W = an
	X = L
	aN = J
	N = K
e:
	dD = m.G1
	if dD == 0 {
		goto ah
	}
	ao = aN
ai:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(i == 8) != 0 {
		goto aj
	}
	aO = ao
ak:
	dJ = m.G1
	if dJ == 0 {
		goto al
	}
	Y = W
	ap = X
	aq = aO
	ar = w
	as = N
	at = d
	au = e
	av = c
	aw = y
b:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(i == 9) != 0 {
		goto am
	}
an:
	dM = m.G1
	if dM == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 48
	bG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = bH
	B = bS
	O = bI
	P = bJ
	aP = bK
	Q = bL
	R = bM
	S = bN
	x = bO
	F = bQ
	G = bP
	v = bR
	goto i
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = t
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = s
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 48
	m.StepsLeft = b
	return 0
j:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	i = bZ
	goto k
l:
	H = aP
	goto m
n:
	if H != 0 {
		Y = h
		ap = H
		aq = Q
		ar = R
		as = S
		at = x
		au = F
		av = G
		aw = v
		goto b
	}
	if h&3 != 0 {
		Y = h
		ap = H
		aq = Q
		ar = R
		as = S
		at = x
		au = F
		av = G
		aw = v
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b2&31 != 12 {
		Y = h
		ap = H
		aq = Q
		ar = R
		as = S
		at = x
		au = F
		av = G
		aw = v
		goto b
	}
	aQ = h + 16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = aR & -2
	aT = aQ
	C = aS
	ax = aS
	D = aR
	goto o
p:
	T = ax
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = base.B2i32(T == 27759368)
	if T == 27759368 {
		aW = b4
		U = T
		goto u
	}
	aU = T + 52
	ay = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ay != 0 {
		T = ay
		goto ap
	}
	az = aU
	aA = ay
	goto q
r:
	m.StepsLeft = b - 1
	Fn5139(m, C, 27759368)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		j = h
		k = az
		l = C
		n = aA
		o = D
		p = x
		q = F
		r = G
		s = v
		t = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aX = h + 20
	if D&1 != 0 {
		goto aq
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = b9
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	m.StepsLeft = b - 1
	aZ = Fn4056(m, O, P)
	a = m.M
	b = m.StepsLeft
	I = aZ
	Z = base.B2i32(aZ == 2)
	aa = 0
	c = ca
	goto w
aq:
	aY = aX
	goto ar
x:
	if Z != 0 {
		aD = Z
		e = aa
		goto c
	}
	a0 = 0
	aB = base.B2i32(I&1 == a0)
	if aB != a0 {
		aC = aB
		goto y
	}
	aD = aB
	e = I >> 1
	goto c
z:
	m.StepsLeft = b - 1
	cd = Fn7484(m, I)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	ce = m.G1
	if ce == a1 {
		j = I
		k = aC
		l = C
		n = U
		o = D
		p = x
		q = aa
		r = c
		s = v
		t = a1
		goto a
	}
	a2 = cd
	goto A
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = 0
	a5 = base.B2i32(a3&8192 == a4)
	if a5 == a4 {
		goto as
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a6 = cg
at:
	ab = a6 + 1
	ac = a5
	goto C
as:
	a6 = int32(uint32(a3)>>15) & 127
	goto at
D:
	a7 = 0
	ci = m.G1
	if ci == 2 {
		goto au
	}
	ad = ab
	a9 = a7
av:
	cp = m.G1
	if cp == 2 {
		goto aw
	}
	ba = a7
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	aE = a9
az:
	cy = m.G1
	bb = 0
	if base.B2i32(cy == bb)|base.B2i32(ba == bb) != 0 {
		goto aA
	}
	bc = ad
aB:
	cB = m.G1
	if cB == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		j = ab
		k = ac
		l = C
		n = U
		o = D
		p = x
		q = e
		r = c
		s = v
		t = 2
		goto a
	}
	d = be
	goto E
au:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(a8)))
	co = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ad = cn
	a9 = co
	goto av
aD:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ad
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = aE
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	be = 0
	goto f
aw:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ba = cv
	goto ax
ay:
	cx = *(*int32)(unsafe.Add(a, _consts[52]))
	aE = cx
	goto az
aA:
	m.StepsLeft = b - 1
	cz = Fn4026(m, aE, ad)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aD
	}
	bc = cz
	goto aB
aC:
	be = bc
	goto f
F:
	cN = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ae = cN
	goto G
H:
	m.StepsLeft = b - 1
	cP = Fn4046(m, d, ae)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		j = ae
		k = ac
		l = C
		n = U
		o = D
		p = d
		q = e
		r = c
		s = v
		t = 3
		goto a
	}
	bf = cP
	goto I
J:
	bg = 0
	bh = bg
	bi = c + 12
	bj = bg
	y = c + 20
	goto K
M:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	af = bm
	ag = bm & 8192
	goto N
O:
	if ag == 0 {
		goto aE
	}
	bp = base.B2i32(uint32(z) < uint32(int32(uint32(af)>>15)&127))
	if uint32(z) < uint32(int32(uint32(af)>>15)&127) {
		W = z
		X = A
		aN = bp
		N = A
		goto e
	}
	bq = bp
	br = A
aF:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = d
	ah = base.B2i32(d == 0)
	J = bq
	K = br
	goto P
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	bo = base.B2i32(bn <= z)
	if bn <= z {
		bq = bo
		br = ag
		goto aF
	}
	cU = *(*int32)(unsafe.Add(a, uint32(y)))
	W = z
	X = A
	aN = bo
	N = cU
	goto e
Q:
	if ah != 0 {
		aH = ah
		goto d
	}
	aF = d & 3
	if aF != 0 {
		aH = aF
		goto d
	}
	aG = aF
	goto R
S:
	m.StepsLeft = b - 1
	Fn5669(m, B, d)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = aG
		k = A
		l = J
		n = w
		o = K
		p = d
		q = e
		r = c
		s = y
		t = 4
		goto a
	}
	goto T
U:
	ai = e + 1
	L = base.B2i32(e+1073741825 < 0)
	goto V
W:
	if L != 0 {
		ak = ai
		goto ab
	}
	bs = 1
	aj = ai<<(uint(bs)%32) | bs
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4043(m, O, P, aj)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		j = aj
		k = L
		l = J
		n = w
		o = K
		p = d
		q = e
		r = c
		s = y
		t = 5
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return B
ac:
	aI = 0
	c4 = m.G1
	if c4 == 2 {
		goto aG
	}
	V = ak
	bt = aI
	bu = aI
aH:
	dc = m.G1
	if dc == 2 {
		goto aI
	}
	bv = aI
aJ:
	dj = m.G1
	if dj == 0 {
		goto aK
	}
	al = bt
	am = bu
aL:
	dl = m.G1
	bx = 0
	if base.B2i32(dl == bx)|base.B2i32(bv == bx) != 0 {
		goto aM
	}
	E = al
aN:
	do = m.G1
	if do == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dz = m.G1
	if dz == 1 {
		j = ak
		k = L
		l = J
		n = w
		o = K
		p = d
		q = e
		r = c
		s = y
		t = 6
		goto a
	}
	an = bB
	goto ad
aG:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	da = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	db = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	V = c9
	bt = da
	bu = db
	goto aH
aP:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = V
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = am
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	bB = 0
	goto g
aI:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bv = di
	goto aJ
aK:
	bw = V >> 31
	dk = *(*int32)(unsafe.Add(a, _consts[55]))
	al = dk
	am = bw ^ V - bw
	goto aL
aM:
	aK = 1
	m.StepsLeft = b - 1
	dm = Fn4236(m, al, aK, aK)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == aK {
		goto aP
	}
	E = dm
	goto aN
aO:
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if aL&16384 != 0 {
		goto aQ
	}
	dp = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = am
	bz = aL
	bA = 1
aR:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = bA
	if V < 0 {
		goto aS
	}
aT:
	bB = E
	goto g
aQ:
	by = aL&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	bz = by
	bA = am
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(E))) = bz & -8193
	goto aT
ae:
	m.StepsLeft = b - 1
	Fn4043(m, O, P, an)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = an
		k = L
		l = J
		n = w
		o = K
		p = d
		q = e
		r = c
		s = y
		t = 7
		goto a
	}
	goto af
ag:
	m.StepsLeft = b
	return B
ah:
	dE = *(*int32)(unsafe.Add(a, uint32(w+N)))
	m.StepsLeft = b - 1
	dF = Fn4056(m, dE, e)
	a = m.M
	b = m.StepsLeft
	ao = dF
	goto ai
aj:
	m.StepsLeft = b - 1
	dH = Fn4046(m, d, ao)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		j = W
		k = X
		l = ao
		n = w
		o = N
		p = d
		q = e
		r = c
		s = y
		t = 8
		goto a
	}
	aO = dH
	goto ak
al:
	z = W + 1
	A = X
	bk = aO
	w = w + 4
	bl = N
	goto L
am:
	m.StepsLeft = b - 1
	Fn5140(m, Y, 25167007)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		j = Y
		k = ap
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = aw
		t = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cJ, cK, cL, cM, cN, l, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var f, r, ar, as, bo, bp, H, z, v, cX, cY, cZ, c0, c1, c2, c3 int32
	var e, c4, c5, w, bq, br, c6, at, c, c7, bs, I, c8, c9, da, db int32
	var dc, J, dd, de, df, dg, d, bt, au, A, dh, di, dj, dk, dl, dm int32
	var dn, K, do, L, dp, dq, bu, N, O, dr, bv, ds, dt, n, du, P int32
	var dv, dw, bw, Q, R, dx, dy, bx, dz, by, dA, dB, bz, bA, bB, bC int32
	var bD, dC, bE, bF, bG, bH, dD, dE, av, dF, dG, dH, aw, ax, ay, az int32
	var aA, dI, dJ, dK, dL, dM, dN, S, dO, dP, dQ, bI, dR, T, dS, dT int32
	var U, dU, dV, dW, dX, dY, aB, dZ, d0, d1, bJ, aC, aD, d2, V, d3 int32
	var d4, d5, d6, d7, d8, d9, aE, ea, bK, eb, ec, aF, ed, bL, aG, aH int32
	var ee, ef, eg, eh, ei, W, ej, ek, bM, el, bN, bO, em, bP, bQ, bR int32
	var bS, en, eo, ep, eq, er, es, aI, et, eu, ev, bT, bU, ew, aJ, ex int32
	var aK, ey, aL, B, ez, eA, eB, C, eC, eD, bV, eE, X, Y, eF, eG int32
	var eH, bW, eI, aM, eJ, Z, bX, eK, bY, aN, bZ, eL, b0, b1, eM, b2 int32
	var aO, aa, aP, s, t, eN, eO, eP, q, eQ, eR, b3, eS, eT, eU, eV int32
	var eW, b4, eX, eY, ab, b5, eZ, e0, aQ, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, b6, e9, fa, b7, fb, fc, fd, fe, ff, fg, fh, b8, fi, fj, fk int32
	var b9, fl, aR, fm, ac, fn, fo, ad, fp, D, fq, fr, fs, ft, fu, ae int32
	var fv, fw, fx, fy, E, ca, cb, cc, fz, fA, fB, fC, fD, fE, fF, cd int32
	var fG, fH, ce, cf, cg, ch, fI, ci, cj, ck, fJ, fK, fL, aS, cl, aT int32
	var aU, aV, cm, cn, aW, fM, co, fN, fO, fP, fQ, fR, fS, fT, fU, af int32
	var fV, fW, fX, cp, fY, aX, fZ, cq, f0, cr, cs, ct, aY, aZ, f1, f2 int32
	var f3, a0, f4, cu, a1, f5, f6, ag, f7, f8, ah, f9, a2, ga, gb, gc int32
	var gd, ge, ai, gf, gg, gh, gi, x, aj, cv, cw, gj, gk, gl, gm, gn int32
	var gp, gq, ak, gr, gs, a3, gt, F, y, al, gu, cx, gv, cy, a4, gw int32
	var gx, a5, gy, cz, gz, am, gA, an, gB, gC, cA, o, gD, a6, a7, gE int32
	var gF, cB, cC, gG, a8, a9, gH, gI, gJ, cD, ba, gK, bb, bc, bd, be int32
	var gL, gM, gN, gO, gP, gQ, ao, gR, gS, gT, cE, gU, bf, gV, cF, gW int32
	var gX, bg, gY, gZ, g0, g1, g2, g3, bh, bi, bj, bk, g4, g5, g6, g7 int32
	var g8, ap, g9, bl, ha, cG, bm, bn, cH, hb, G, hc, hd, aq, he, cI int32
	var hf, hg, hh, hi, g, h, i, j, k, hj, hk, hl, hm, hn, ho, p int32
	var hp, hq, hr int32
	u = 0
	cJ = m.G1
	if cJ == 2 {
		goto q
	}
	f = l0
	r = l1
	ar = l2
	as = l3
	bo = u
	bp = u
	H = u
	z = u
	v = u
r:
	cX = m.G1
	if cX == 2 {
		goto s
	}
	e = u
t:
	c4 = m.G1
	if c4 == 0 {
		goto u
	}
	at = bo
	c = bp
v:
	c7 = m.G1
	bs = 0
	if base.B2i32(c7 == bs)|base.B2i32(e == bs) != 0 {
		goto w
	}
	T = at
x:
	dS = m.G1
	if dS == 0 {
		goto y
	}
z:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	aJ = T
B:
	ex = m.G1
	if ex == 0 {
		goto C
	}
	aL = aJ
	B = H
D:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	C = aL
F:
	eC = m.G1
	if eC == 0 {
		goto G
	}
	X = C
	Y = z
H:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	bW = X
J:
	eI = m.G1
	if eI != 0 {
		goto K
	}
	aM = base.B2i32(r == 2)
L:
	eJ = m.G1
	if eJ == 0 {
		goto M
	}
	aa = aM
	aP = B
	s = Y
	t = v
N:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	q = aP
P:
	eQ = m.G1
	if eQ == 0 {
		goto Q
	}
R:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	aR = aa
T:
	fm = m.G1
	if fm != 0 {
		goto U
	}
	ac = base.B2i32(aR == 0)
V:
	fn = m.G1
	if fn == 0 {
		goto W
	}
	ad = ac
X:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	aX = ad
Z:
	fZ = m.G1
	if fZ == 0 {
		cu = aX
		a1 = q
		goto aa
	}
	cq = aX
ab:
	f0 = m.G1
	if f0 == 0 {
		goto ac
	}
	aY = cq
	aZ = q
ad:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
	a0 = aY
af:
	f4 = m.G1
	if f4 == 0 {
		goto ag
	}
ah:
	cu = a0
	a1 = aZ
aa:
	f5 = m.G1
	if f5 == 0 {
		goto ai
	}
	ag = cu
aj:
	f7 = m.G1
	if f7 == 0 {
		goto ak
	}
	ah = ag
al:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
	bf = ah
an:
	gV = m.G1
	if gV == 0 {
		goto ao
	}
ap:
	cF = bf
aq:
	gW = m.G1
	if gW == 0 {
		goto ar
	}
	bg = cF
as:
	gY = m.G1
	if gY == 0 {
		goto at
	}
	bh = bg
	bi = a1
	bj = s
	bk = t
au:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
g:
	g6 = m.G1
	if g6 == 0 {
		goto aw
	}
h:
	hi = m.G1
	if hi == 0 {
		goto ax
	}
ay:
	m.StepsLeft = b
	return
q:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 36
	cN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = cO
	r = cW
	ar = cP
	as = cQ
	bo = cR
	bp = cS
	H = cT
	z = cU
	v = cV
	goto r
a:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = k
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = j
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 36
	m.StepsLeft = b
	return
s:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	e = c3
	goto t
u:
	c5 = m.G0
	w = c5 + -64
	m.G0 = w
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	*(*uint8)(unsafe.Add(a, uint32(w)+63)) = uint8(bq)
	br = 10
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = br
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+55)) = uint8(c6)
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = br
	at = bq
	c = w
	goto v
w:
	I = 0
	c8 = m.G1
	if c8 == 2 {
		goto az
	}
	d = 1
	bt = I
	au = I
	A = I
aA:
	dh = m.G1
	if dh == 2 {
		goto aB
	}
	K = I
aC:
	do = m.G1
	if do != 0 {
		goto aD
	}
	L = base.B2i32(d < 0)
aE:
	dp = m.G1
	if dp == 0 {
		goto aF
	}
	N = L
	O = au
aG:
	dr = m.G1
	bv = 0
	if base.B2i32(dr == bv)|base.B2i32(K == bv) != 0 {
		goto aH
	}
	n = N
aI:
	du = m.G1
	if du == 0 {
		goto aJ
	}
	P = O
aK:
	dv = m.G1
	if dv == 0 {
		goto aL
	}
	Q = P
	R = A
aM:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(K == 1) != 0 {
		goto aN
	}
	by = d
aO:
	dA = m.G1
	if dA == 0 {
		goto aP
	}
	bA = by
aQ:
	bB = bA
	bC = Q
	bD = R
aR:
	dC = m.G1
	if dC == 0 {
		goto aS
	}
	bE = bB
	bF = n
	bG = bC
	bH = bD
aT:
	dD = m.G1
	if dD == 0 {
		goto aU
	}
	av = bE
aV:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(K == 2) != 0 {
		goto aW
	}
aX:
	dH = m.G1
	if dH == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dR = m.G1
	if dR == 1 {
		g = at
		h = H
		i = z
		j = v
		k = 0
		goto a
	}
	T = bI
	goto x
az:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(J)))
	de = *(*int32)(unsafe.Add(a, uint32(J)+8))
	df = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = dd
	bt = dg
	au = de
	A = df
	goto aA
c:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = aA
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aw
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = az
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bI = 0
	goto i
aB:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	K = dn
	goto aC
aD:
	L = bt
	goto aE
aF:
	if L != 0 {
		bE = d
		bF = L
		bG = au
		bH = A
		goto aT
	}
	dq = *(*int32)(unsafe.Add(a, _consts[62]))
	if 4 < uint32(d) {
		goto j
	}
	if uint32(d) <= 2 {
		goto j
	}
	bu = d<<3 + 20
aZ:
	N = dq
	O = bu
	goto aG
j:
	bu = 40
	goto aZ
aH:
	m.StepsLeft = b - 1
	ds = Fn5665(m, N, 8, O)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aw = d
		ax = N
		ay = O
		az = A
		aA = 0
		goto c
	}
	n = ds
	goto aI
aJ:
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 2
	P = base.B2i32(uint32(d) < 5)
	goto aK
aL:
	if P != 0 {
		bB = d
		bC = P
		bD = A
		goto aR
	}
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if dw&16777216 != 0 {
		goto a0
	}
	bw = 27761744
a1:
	Q = n + 16
	R = bw
	goto aM
a0:
	bw = 27761632
	goto a1
aN:
	m.StepsLeft = b - 1
	dy = Fn9448(m, Q, R, d)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dz = m.G1
	if dz == bx {
		aw = d
		ax = n
		ay = Q
		az = R
		aA = bx
		goto c
	}
	by = dy
	goto aO
aP:
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	bz = dB | 32768
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	bA = bz
	goto aQ
aS:
	bI = n
	goto i
aU:
	dE = *(*int32)(unsafe.Add(a, _consts[23]))
	av = dE
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5099(m, av, 25357537, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		aw = av
		ax = bF
		ay = bG
		az = bH
		aA = 2
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	goto z
A:
	U = 0
	dU = m.G1
	if dU == 2 {
		goto a2
	}
	bJ = U
	aC = U
	aD = U
a3:
	d2 = m.G1
	if d2 != 0 {
		goto a4
	}
	V = 0
a5:
	d3 = m.G1
	if d3 == 2 {
		goto a6
	}
	aE = U
a7:
	ea = m.G1
	bK = 0
	if base.B2i32(ea == bK)|base.B2i32(aE == bK) != 0 {
		goto a8
	}
	aF = aC
a9:
	ed = m.G1
	if ed == 0 {
		goto ba
	}
	aG = aF
	aH = aD
bb:
	ee = m.G1
	if ee == 0 {
		goto bc
	}
	W = V
bd:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aE == 1) != 0 {
		goto be
	}
	bN = W
bf:
	bO = bN
bg:
	em = m.G1
	if em == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bU = 1
	ew = m.G1
	if ew == bU {
		g = T
		h = H
		i = z
		j = v
		k = bU
		goto a
	}
	aJ = bT
	goto B
a2:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bJ = dZ
	aC = d1
	aD = d0
	goto a3
l:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bS
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bP
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bR
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bT = 0
	goto k
a4:
	V = bJ
	goto a5
a6:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	aE = d9
	goto a7
a8:
	m.StepsLeft = b - 1
	eb = Fn8427(m)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bP = V
		bQ = aC
		bR = aD
		bS = 0
		goto l
	}
	aF = eb
	goto a9
ba:
	bL = *(*int32)(unsafe.Add(a, _consts[72]))
	aG = base.B2i32(aF == bL)
	aH = bL
	goto bb
bc:
	if aG == 0 {
		goto bi
	}
bj:
	eh = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	ei = Fn12703(m, eh)
	a = m.M
	b = m.StepsLeft
	W = ei
	goto bd
bi:
	ef = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+8)))
	if 0 <= eg {
		bO = V
		goto bg
	}
	goto bj
be:
	m.StepsLeft = b - 1
	ek = Fn12585(m, W)
	a = m.M
	b = m.StepsLeft
	bM = 1
	el = m.G1
	if el == bM {
		bP = W
		bQ = aG
		bR = aH
		bS = bM
		goto l
	}
	bN = ek
	goto bf
bh:
	bT = bO
	goto k
C:
	if aJ != 0 {
		goto bk
	}
	aK = 0
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	ey = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aL = aK
	B = ey
	goto D
bk:
	aK = 6
	goto bl
E:
	m.StepsLeft = b - 1
	eA = Fn10027(m, 25183962, 9)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = aL
		h = B
		i = z
		j = v
		k = 2
		goto a
	}
	C = eA
	goto F
G:
	if C&1 != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	eD = Fn10035(m, C)
	a = m.M
	b = m.StepsLeft
	bV = eD
bn:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = bV
	Y = eE
	goto H
bm:
	bV = C<<8 | 14
	goto bn
I:
	m.StepsLeft = b - 1
	eG = Fn6067(m, B, X, Y)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		g = X
		h = B
		i = Y
		j = v
		k = 3
		goto a
	}
	bW = eG
	goto J
K:
	aM = bW
	goto L
M:
	if aM != 0 {
		goto h
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(f+84))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	bX = 12
	eK = *(*int32)(unsafe.Add(a, uint32(f+bX)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eK
	bY = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(bY+16)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	eL = *(*int32)(unsafe.Add(a, uint32(bY+bX)))
	b0 = base.B2i32(bZ != eL)
	if b0 == Z {
		goto bo
	}
	b2 = b0
	aO = Z
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	aa = b2
	aP = aO
	s = aN
	t = bZ
	goto N
bo:
	b1 = aN + 48
	eM = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = b1
	aO = eM
	goto bp
O:
	m.StepsLeft = b - 1
	eO = Fn5838(m, 98328)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		g = aa
		h = aP
		i = s
		j = t
		k = 4
		goto a
	}
	q = eO
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	goto R
S:
	b3 = 0
	eS = m.G1
	if eS == 2 {
		goto bq
	}
	ab = q
	b5 = b3
br:
	eZ = m.G0
	e0 = m.G1
	if e0 != 0 {
		goto bs
	}
	aQ = eZ
bt:
	e1 = m.G1
	e2 = m.G1
	if e2 == 2 {
		goto bu
	}
	b6 = b3
bv:
	if base.B2i32(e1 == 0)|base.B2i32(b6 == 0) != 0 {
		goto bw
	}
	b7 = ab
bx:
	fb = m.G1
	if fb == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fl = m.G1
	if fl == 1 {
		g = aa
		h = q
		i = s
		j = t
		k = 5
		goto a
	}
	aR = b9
	goto T
bz:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ab
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = aQ
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 8
	b9 = 0
	goto m
bq:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 8
	eW = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(b4)))
	eY = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ab = eX
	b5 = eY
	goto br
bs:
	aQ = b5
	goto bt
bu:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	b6 = e8
	goto bv
bw:
	m.StepsLeft = b - 1
	e9 = Fn12435(m, ab)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		goto bz
	}
	b7 = e9
	goto bx
by:
	m.G0 = aQ
	b9 = b7
	goto m
U:
	ac = aR
	goto V
W:
	if ac != 0 {
		cq = ac
		goto ab
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ad = fo
	goto X
Y:
	D = 0
	fq = m.G1
	if fq == 2 {
		goto bA
	}
	E = ad
	ca = D
	cb = D
	cc = D
bB:
	fz = m.G1
	if fz == 2 {
		goto bC
	}
	cd = D
bD:
	fG = m.G1
	fH = m.G1
	if fH != 0 {
		goto bE
	}
	ce = 12
	cf = *(*int32)(unsafe.Add(a, uint32(E+ce)))
	cg = 16
	ch = cf + cg
	fI = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(E+28)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+cg)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ck+44)))
	fK = *(*int32)(unsafe.Add(a, uint32(cj+ce)))
	if fJ == fK {
		goto bF
	}
	aS = ci
bG:
	cl = *(*int32)(unsafe.Add(a, uint32(cf+20)))
	aT = fI
	aU = cl
	aV = aS
	cm = base.B2i32(aS == cl)
bH:
	if cm != 0 {
		goto bI
	}
	cn = 1
bJ:
	aW = 0
	fM = m.G1
	if base.B2i32(fM == aW)|base.B2i32(cd == aW) != 0 {
		goto bK
	}
	co = aW
bL:
	if co != 0 {
		goto bM
	}
bN:
	fO = m.G1
	if fO == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fY = m.G1
	if fY == 1 {
		g = ad
		h = q
		i = s
		j = t
		k = 6
		goto a
	}
	aX = cp
	goto Z
bA:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 16
	fu = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(ae)))
	fw = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	E = fv
	ca = fy
	cb = fw
	cc = fx
	goto bB
bP:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aT
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 16
	cp = 0
	goto n
bC:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cd = fF
	goto bD
bE:
	aT = ca
	aU = cb
	aV = cc
	cm = D
	goto bH
bF:
	fL = *(*int32)(unsafe.Add(a, uint32(ck+48)))
	aS = fL
	goto bG
bI:
	cn = fG
	goto bJ
bK:
	co = cn
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn11525(m, E, aU, aV)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bP
	}
	goto bN
bO:
	cp = aT
	goto n
ac:
	cr = 12
	cs = f + cr
	ct = c + cr
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	aY = cs
	aZ = ct
	goto ad
ae:
	m.StepsLeft = b - 1
	f2 = Fn5150(m, r)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		g = aY
		h = aZ
		i = s
		j = t
		k = 7
		goto a
	}
	a0 = f2
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a0
	goto ah
ai:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ag = base.B2i32(f6 != 10)
	goto aj
ak:
	if ag != 0 {
		cF = ag
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ah = f8
	goto al
am:
	a2 = 0
	ga = m.G1
	if ga == 2 {
		goto bQ
	}
	x = r
	aj = ah
	cv = a2
	cw = a2
bR:
	gj = m.G1
	if gj == 2 {
		goto bS
	}
	ak = a2
bT:
	gr = m.G1
	if gr == 0 {
		goto bU
	}
	F = aj
	y = cv
	al = cw
bV:
	gu = m.G1
	if F != 0 {
		goto bW
	}
	cx = 1
bX:
	if cx != 0 {
		goto bY
	}
	cz = F
bZ:
	gz = m.G1
	if gz != 0 {
		goto b0
	}
	am = al + 12
b1:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(ak == 1) != 0 {
		goto b2
	}
	cA = am
b3:
	o = cA
b4:
	gD = m.G1
	if gD == 0 {
		goto b5
	}
	a6 = x
	a7 = y
b6:
	gE = m.G1
	if gE == 0 {
		goto b7
	}
	a9 = a6
b8:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(ak == 2) != 0 {
		goto b9
	}
	cD = a9
ca:
	ba = cD
o:
	gK = m.G1
	if gK == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gU = m.G1
	if gU == 1 {
		g = ah
		h = a1
		i = s
		j = t
		k = 8
		goto a
	}
	bf = cE
	goto an
bQ:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 16
	ge = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(ai)))
	gg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	x = gf
	aj = gi
	cv = gg
	cw = gh
	goto bR
d:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = be
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bb
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = al
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 16
	cE = 0
	goto p
bS:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	ak = gq
	goto bT
bU:
	gs = m.G0
	a3 = gs - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = aj
	gt = *(*int32)(unsafe.Add(a, _consts[75]))
	F = base.B2i32(aj != 2)
	y = gt
	al = a3
	goto bV
bW:
	cx = gu
	goto bX
bY:
	gv = m.G1
	cy = 0
	if base.B2i32(gv == cy)|base.B2i32(ak == cy) != 0 {
		goto cc
	}
	a5 = F
cd:
	gy = m.G1
	if gy == 0 {
		o = a5
		goto b4
	}
	cz = a5
	goto bZ
cc:
	a4 = 0
	m.StepsLeft = b - 1
	gw = Fn11095(m, x, y, a4, a4)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		bb = x
		bc = F
		bd = y
		be = a4
		goto d
	}
	a5 = gw
	goto cd
b0:
	am = cz
	goto b1
b2:
	an = 1
	m.StepsLeft = b - 1
	gB = Fn11092(m, x, y, an, am, an)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == an {
		bb = x
		bc = am
		bd = y
		be = an
		goto d
	}
	cA = gB
	goto b3
b5:
	a6 = 2
	a7 = base.B2i32(o == 10)
	goto b6
b7:
	if a7 != 0 {
		ba = a6
		goto o
	}
	gF = base.B2i32(o == 0)
	if o == 0 {
		a8 = gF
		goto e
	}
	cB = o & 3
	if cB != 0 {
		a8 = cB
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	gG = base.B2i32(cC&31 != 5)
	if cC&31 != 5 {
		a8 = gG
		goto e
	}
	ba = o
	goto o
e:
	a9 = a8
	goto b8
b9:
	m.StepsLeft = b - 1
	gI = Fn9666(m, o)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		bb = a9
		bc = o
		bd = a7
		be = 2
		goto d
	}
	cD = gI
	goto ca
cb:
	m.G0 = al + 16
	cE = ba
	goto p
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bf
	goto ap
ar:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	bg = gX
	goto as
at:
	if bg != 0 {
		goto g
	}
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(gZ)
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bh = g3
	bi = g0
	bj = g1
	bk = g2
	goto au
av:
	m.StepsLeft = b - 1
	Fn5264(m, r, bh, bi, ar, bj, bk, 0, as)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		g = bh
		h = bi
		i = bj
		j = bk
		k = 9
		goto a
	}
	goto g
aw:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(g7+12))) = g8
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g9 = m.G0
	bl = g9 - 16
	m.G0 = bl
	if ap == 0 {
		goto f
	}
	ha = *(*int32)(unsafe.Add(a, _consts[64]))
	if ha != 0 {
		goto ce
	}
	m.StepsLeft = b - 1
	Fn12770(m, ap)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = bl + 16
	*(*int32)(unsafe.Add(a, uint32(f+76))) = r
	cI = f + 84
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	hh = hf | hg
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(hh)
	goto h
ce:
	cG = *(*int32)(unsafe.Add(a, _consts[63]))
	if cG == 0 {
		goto cf
	}
	G = cG
cg:
	if G == 0 {
		aq = G
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, _consts[76]))
	if hc != 0 {
		aq = G
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(G+328)))
	m.StepsLeft = b - 1
	Fn5763(m, hd, ap)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	he = Fn5645(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, he, ap)
	a = m.M
	b = m.StepsLeft
	goto f
cf:
	m.StepsLeft = b - 1
	bm = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = bm
	bn = 0
	if bm == bn {
		aq = bn
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	if cH == 0 {
		aq = bn
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	G = hb
	goto cg
ax:
	m.G0 = c - -64
	goto ay
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, dV, dW, dX, dY, dZ, e, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, j, bm, bX, bY, bZ, bn, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, ei, ej, ek, el, em int32
	var en, eo, cc, ep, eq, bo, er, aD, es, aE, et, cd, aF, eu, bp, H int32
	var ce, cf, cg, ch, bq, ci, cj, ck, br, cl, cm, ev, ac, cn, co, cp int32
	var cq, cr, cs, ct, cu, c, cv, bs, bt, ad, cw, cx, h, cy, t, d int32
	var aG, q, r, aH, bu, bv, u, s, ew, cz, l, aI, ex, aJ, ey, ez int32
	var cA, aK, eA, aL, eB, aM, eC, cB, aN, eD, bw, I, cC, cD, cE, cF int32
	var bx, cG, cH, cI, by, cJ, cK, eE, ae, cL, bz, af, ag, eF, bA, cM int32
	var cN, ah, eG, cO, bB, cP, v, cQ, z, w, A, g, cR, cS, ai, aO int32
	var eH, cT, cU, x, bC, eI, cV, cW, cX, B, J, eJ, K, bD, bE, cY int32
	var bF, aj, aP, eK, cZ, eL, eM, bG, eN, aQ, c0, c1, c2, bH, C, aR int32
	var eO, ak, c3, c4, c5, L, D, E, eP, n, F, al, c6, c7, c8, aS int32
	var am, c9, da, an, db, dc, aT, dd, ao, de, df, ap, dg, bI, aU, aq int32
	var dh, di, ar, dj, dk, dl, o, k, p, y, eQ, aV, aW, bJ, bK, dm int32
	var bL, dn, do, bM, as, at, au, N, O, P, aX, aY, dp, dq, bN, dr int32
	var ds, dt, av, aZ, eR, du, dv, eS, bO, bP, eT, eU, dw, eV, Q, eW int32
	var dx, bQ, eX, R, bR, S, aw, ax, ay, az, aA, aB, aC, eY, dy, bS int32
	var eZ, e0, e1, dz, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, e2, dA int32
	var e3, dB, dC, bT, dD, dE, dF, dG, dH, dI, dJ, dK, e4, dL, dM, bU int32
	var dN, ba, bV, dO, dP, dQ, dR, e5, dS, dT, dU, T, U, V, W, X int32
	var G, Y, Z, aa, ab, e6, e7, e8, bW, e9, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, fa, fb, fc, fd, fe, ff, f, fg, fh, fi int32
	i = 0
	dV = m.G1
	if dV == 2 {
		goto s
	}
	j = l0
	bm = l1
	bX = l2
	bY = l3
	bZ = l4
	bn = l5
	b0 = i
	b1 = i
	b2 = i
	b3 = i
	b4 = i
	b5 = i
	b6 = i
	b7 = i
	b8 = i
	b9 = i
	ca = i
	cb = i
t:
	ei = m.G1
	if ei == 2 {
		goto u
	}
	cc = i
v:
	ep = m.G1
	if ep == 0 {
		goto w
	}
	cp = b1
	cq = b3
	cr = b4
	cs = b5
	ct = b8
	cu = b9
x:
	c = j
	cv = bm
	bs = bX
	bt = bY
	ad = bZ
	cw = bn
	cx = b0
	h = cp
	cy = b2
	t = cq
	d = cr
	aG = cs
	q = b6
	r = b7
	aH = cc
	bu = ct
	bv = cu
	u = ca
	s = cb
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = m.G1
	if ew == 0 {
		goto z
	}
	l = cx
	aI = cy
A:
	ex = m.G1
	if ex == 0 {
		goto B
	}
	aJ = aI
C:
	ey = m.G1
	if ey == 0 {
		goto D
	}
	cP = l
	v = aJ
	cQ = t
	z = q
	w = r
	A = u
	g = s
E:
	cR = c
	cS = cP
	ai = h
	aO = cQ
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = m.G1
	if eH == 0 {
		goto G
	}
	x = cR
	bC = ai
H:
	eI = m.G1
	if eI == 0 {
		goto I
	}
	cV = bC
	cW = aO
J:
	cX = cS
	B = cV
	J = cW
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = m.G1
	if eJ == 0 {
		goto L
	}
	bF = cX
	aj = B
	aP = J
M:
	eK = m.G1
	cZ = 0
	if base.B2i32(eK == cZ)|base.B2i32(aH == cZ) != 0 {
		goto N
	}
	bG = bF
O:
	eN = m.G1
	if eN == 0 {
		goto P
	}
	c1 = bG
	c2 = aj
Q:
	bH = c1
	C = c2
	aR = aP
m:
	eO = m.G1
	if eO == 0 {
		goto R
	}
	c4 = bH
	c5 = aR
S:
	L = c4
	D = C
	E = c5
i:
	eP = m.G1
	if eP == 0 {
		goto T
	}
	bO = x
	bP = L
U:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aH == 1) != 0 {
		goto V
	}
	Q = bP
W:
	eW = m.G1
	if eW == 0 {
		goto X
	}
	bQ = bO
Y:
	eX = m.G1
	if eX == 0 {
		goto Z
	}
	R = bQ
	bR = Q
	S = D
	aw = v
	ax = E
	ay = d
	az = z
	aA = w
	aB = A
	aC = g
n:
	eY = m.G1
	if eY == 0 {
		goto aa
	}
	bS = bR
ab:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(aH == 2) != 0 {
		goto ac
	}
	dz = bS
ad:
	a0 = R
	a1 = dz
	a2 = S
	a3 = aw
	a4 = ax
	a5 = ay
	a6 = az
	a7 = aA
	a8 = aB
	a9 = aC
j:
	e2 = m.G1
	if e2 == 0 {
		goto ae
	}
	dB = a0
af:
	dC = dB
	bT = a1
	dD = a2
	dE = a3
	dF = a4
	dG = a5
	dH = a6
	dI = a7
	dJ = a8
	dK = a9
ag:
	e4 = m.G1
	if e4 == 0 {
		goto ah
	}
	dL = dC
	dM = bT
	bU = dD
	dN = dE
	ba = dF
	bV = dG
	dO = dH
	dP = dI
	dQ = dJ
	dR = dK
ai:
	e5 = m.G1
	if e5 == 0 {
		goto aj
	}
	dT = bU
	dU = ba
ak:
	T = dL
	U = dM
	V = dT
	W = dN
	X = dU
	G = bV
	Y = dO
	Z = dP
	aa = dQ
	ab = dR
c:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(aH == 3) != 0 {
		goto al
	}
	bW = U
am:
	e9 = m.G1
	if e9 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 72
	dZ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+64))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+68))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = d0
	bm = eh
	bX = d1
	bY = d2
	bZ = d3
	bn = d4
	b0 = d5
	b1 = d6
	b2 = d7
	b3 = d8
	b4 = d9
	b5 = ea
	b6 = eb
	b7 = ec
	b8 = ed
	b9 = ee
	ca = ef
	cb = eg
	goto t
d:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bl
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cw
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bh
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bk
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 72
	m.StepsLeft = b
	return 0
u:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	cc = eo
	goto v
w:
	eq = m.G0
	bo = eq - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bn
	if j&3 == 0 {
		H = j
		goto e
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if er == 0 {
		goto ao
	}
	aD = j + 1
	if aD&3 == 0 {
		H = aD
		goto e
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if es == 0 {
		ac = aD
		goto f
	}
	aE = j + 2
	if aE&3 == 0 {
		H = aE
		goto e
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if et == 0 {
		ac = aE
		goto f
	}
	cd = 3
	aF = j + cd
	if aF&cd == 0 {
		H = aF
		goto e
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eu == 0 {
		ac = aF
		goto f
	}
	bp = j + 4
	if bp&3 != 0 {
		ac = bp
		goto f
	}
	H = bp
e:
	ce = H - 5
	cf = H - 4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = 4
	ch = ce + cg
	bq = cf + cg
	ci = *(*int32)(unsafe.Add(a, uint32(bq)))
	cj = -2139062144
	if (16843008-ci|ci)&cj == cj {
		ce = ch
		cf = bq
		goto ap
	}
	ck = ch
	br = bq
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = 1
	cm = ck + cl
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if ev != 0 {
		ck = cm
		br = br + cl
		goto aq
	}
	ac = cm
f:
	cn = ac - j
ar:
	co = 0
	cp = co
	cq = co
	cr = j
	cs = bo
	ct = bm & 1
	cu = cn + j
	goto x
ao:
	cn = 0
	goto ar
z:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	l = cz
	aI = base.B2i32(cz == 123)
	goto A
B:
	if aI != 0 {
		dL = c
		dM = l
		bU = h
		dN = aI
		ba = t
		bV = d
		dO = q
		dP = r
		dQ = u
		dR = s
		goto ai
	}
	aJ = base.B2i32(l == 0)
	goto C
D:
	if aJ != 0 {
		R = c
		bR = l
		S = h
		aw = aJ
		ax = t
		ay = d
		az = q
		aA = r
		aB = u
		aC = s
		goto n
	}
	ez = base.B2i32(l != 125)
	if l != 125 {
		ag = ez
		goto o
	}
	cA = base.B2i32(h == 0)
	if h == 0 {
		ag = cA
		goto o
	}
	aK = t - 1
	if aK != 0 {
		T = c
		U = l
		V = h
		W = cA
		X = aK
		G = d
		Y = q
		Z = r
		aa = u
		ab = s
		goto c
	}
	if c&3 == 0 {
		I = c
		goto g
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eA == 0 {
		goto as
	}
	aL = c + 1
	if aL&3 == 0 {
		I = aL
		goto g
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if eB == 0 {
		ae = aL
		goto h
	}
	aM = c + 2
	if aM&3 == 0 {
		I = aM
		goto g
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eC == 0 {
		ae = aM
		goto h
	}
	cB = 3
	aN = c + cB
	if aN&cB == 0 {
		I = aN
		goto g
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if eD == 0 {
		ae = aN
		goto h
	}
	bw = c + 4
	if bw&3 != 0 {
		ae = bw
		goto h
	}
	I = bw
g:
	cC = I - 5
	cD = I - 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = 4
	cF = cC + cE
	bx = cD + cE
	cG = *(*int32)(unsafe.Add(a, uint32(bx)))
	cH = -2139062144
	if (16843008-cG|cG)&cH == cH {
		cC = cF
		cD = bx
		goto at
	}
	cI = cF
	by = bx
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = 1
	cK = cI + cJ
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if eE != 0 {
		cI = cK
		by = by + cJ
		goto au
	}
	ae = cK
h:
	cL = ae - c
av:
	bz = cL + 1
	m.StepsLeft = b - 1
	af = Fn12768(m, bz)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		dC = c
		bT = -1
		dD = h
		dE = af
		dF = aK
		dG = d
		dH = q
		dI = r
		dJ = bz
		dK = s
		goto ag
	}
	ah = h - c
	eG = base.B2i32(c == h)
	if c == h {
		bB = eG
		goto p
	}
	cO = base.B2i32(ah == 0)
	if ah == 0 {
		bB = cO
		goto p
	}
	base.MemoryCopy(m, af, c, ah)
	bB = cO
p:
	cP = bB
	v = af
	cQ = aK
	z = ah
	w = af + ah
	A = bz
	g = d + 1
	goto E
o:
	if bu != 0 {
		T = c
		U = l
		V = h
		W = ag
		X = t
		G = d
		Y = q
		Z = r
		aa = u
		ab = s
		goto c
	}
	eF = base.B2i32(l != 92)
	if l != 92 {
		T = c
		U = eF
		V = h
		W = ag
		X = t
		G = d
		Y = q
		Z = r
		aa = u
		ab = s
		goto c
	}
	bA = d + 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	cN = base.B2i32(cM == 0)
	if cM == 0 {
		R = c
		bR = cN
		S = h
		aw = ag
		ax = t
		ay = bA
		az = q
		aA = r
		aB = u
		aC = s
		goto n
	}
	T = c
	U = cN
	V = h
	W = ag
	X = t
	G = bA
	Y = q
	Z = r
	aa = u
	ab = s
	goto c
as:
	cL = 0
	goto av
G:
	cT = base.B2i32(uint32(ai) < uint32(d))
	if cT != 0 {
		cU = ai + 1
		x = cU
		bC = base.B2i32(uint32(cU) < uint32(d))
		goto H
	}
	m.StepsLeft = b - 1
	Fn12771(m, v)
	a = m.M
	b = m.StepsLeft
	a0 = cT
	a1 = 0
	a2 = ai
	a3 = v
	a4 = aO
	a5 = d
	a6 = z
	a7 = w
	a8 = A
	a9 = g
	goto j
I:
	if bC != 0 {
		cV = x
		cW = 0
		goto J
	}
	L = 0
	D = x
	E = aO
	goto i
L:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(J == 0)&base.B2i32(K == 44) != 0 {
		bH = K
		C = B
		aR = J
		goto m
	}
	if bu != 0 {
		bE = B
		goto q
	}
	if K != 92 {
		bE = B
		goto q
	}
	bD = B + 1
	if d == bD {
		bH = K
		C = bD
		aR = J
		goto m
	}
	bE = bD
q:
	cY = base.B2i32(K == 125)
	bF = cY
	aj = bE
	aP = base.B2i32(K == 123) + J - cY
	goto M
N:
	m.StepsLeft = b - 1
	eL = Fn4667(m, aj, bv, ad)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bb = x
		bc = bF
		bd = aj
		be = v
		bf = aP
		bg = d
		bh = z
		bi = w
		bj = A
		bk = g
		bl = 0
		goto d
	}
	bG = eL
	goto O
P:
	aQ = bG + aj
	c0 = base.B2i32(uint32(aQ) < uint32(d))
	if uint32(aQ) < uint32(d) {
		cX = c0
		B = aQ
		J = aP
		goto K
	}
	c1 = c0
	c2 = aQ
	goto Q
R:
	if x == C {
		goto aw
	}
	ak = C - x
	c3 = base.B2i32(ak == 0)
	if ak == 0 {
		L = ak
		D = C
		E = c3
		goto i
	}
	base.MemoryCopy(m, w, x, ak)
	c4 = ak
	c5 = c3
	goto S
aw:
	L = 0
	D = C
	E = aR
	goto i
T:
	n = L + w
	F = A - (L + z)
	if F == 0 {
		goto ax
	}
	al = F - 1
	if (n^g)&3 != 0 {
		goto ay
	}
	c6 = 0
	if g&3 == c6 {
		goto r
	}
	if al == 0 {
		goto r
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(c7)
	if c7 == 0 {
		goto az
	}
	c8 = 1
	aS = n + c8
	am = F - 2
	c9 = 0
	da = base.B2i32(am != c9)
	an = g + c8
	if an&3 == c9 {
		o = aS
		k = an
		p = am
		y = da
		goto a
	}
	if am == 0 {
		o = aS
		k = an
		p = am
		y = da
		goto a
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(db)
	if db == 0 {
		N = aS
		O = an
		P = am
		goto b
	}
	dc = 2
	aT = n + dc
	dd = 3
	ao = F - dd
	de = 0
	df = base.B2i32(ao != de)
	ap = g + dc
	if ap&dd == de {
		o = aT
		k = ap
		p = ao
		y = df
		goto a
	}
	if ao == 0 {
		o = aT
		k = ap
		p = ao
		y = df
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(dg)
	if dg == 0 {
		N = aT
		O = ap
		P = ao
		goto b
	}
	bI = 3
	aU = n + bI
	aq = F - 4
	dh = 0
	di = base.B2i32(aq != dh)
	ar = g + bI
	if ar&bI == dh {
		o = aU
		k = ar
		p = aq
		y = di
		goto a
	}
	if aq == 0 {
		o = aU
		k = ar
		p = aq
		y = di
		goto a
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(dj)
	if dj == 0 {
		N = aU
		O = ar
		P = aq
		goto b
	}
	dk = 4
	dl = F - 5
	o = n + dk
	k = g + dk
	p = dl
	y = base.B2i32(dl != 0)
a:
	if y == 0 {
		av = o
		aZ = k
		goto k
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if eQ == 0 {
		as = o
		at = k
		au = p
		goto l
	}
	if uint32(p) < 4 {
		as = o
		at = k
		au = p
		goto l
	}
	aV = o
	aW = k
	bJ = p
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aW)))
	dm = -2139062144
	if (16843008-bK|bK)&dm != dm {
		N = aV
		O = aW
		P = bJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bK
	bL = 4
	dn = aV + bL
	do = aW + bL
	bM = bJ - bL
	if 3 < uint32(bM) {
		aV = dn
		aW = do
		bJ = bM
		goto aA
	}
	as = dn
	at = do
	au = bM
l:
	if au == 0 {
		av = as
		aZ = at
		goto k
	}
	N = as
	O = at
	P = au
b:
	aX = N
	aY = O
	dp = P
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(dq)
	if dq == 0 {
		av = aX
		aZ = aY
		goto k
	}
	bN = 1
	dr = aX + bN
	ds = aY + bN
	dt = dp - bN
	if dt != 0 {
		aX = dr
		aY = ds
		dp = dt
		goto aB
	}
	av = dr
	aZ = ds
k:
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(eR)
	du = av
	dv = aZ
aC:
	m.StepsLeft = b - 1
	eS = Fn12754(m, dv)
	a = m.M
	b = m.StepsLeft
	bO = eS + (du - n)
	bP = F
	goto U
ax:
	du = n
	dv = g
	goto aC
ay:
	as = n
	at = g
	au = al
	goto l
r:
	o = n
	k = g
	p = al
	y = base.B2i32(al != c6)
	goto a
az:
	N = n
	O = g
	P = al
	goto b
V:
	m.StepsLeft = b - 1
	eU = Fn5374(m, v, cv, bs, bt, ad, cw)
	a = m.M
	b = m.StepsLeft
	dw = 1
	eV = m.G1
	if eV == dw {
		bb = bO
		bc = bP
		bd = D
		be = v
		bf = E
		bg = d
		bh = z
		bi = w
		bj = A
		bk = g
		bl = dw
		goto d
	}
	Q = eU
	goto W
X:
	dx = base.B2i32(Q == 0)
	if Q == 0 {
		cR = dx
		cS = Q
		ai = D
		aO = E
		goto F
	}
	bQ = dx
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12771(m, v)
	a = m.M
	b = m.StepsLeft
	a0 = bQ
	a1 = Q
	a2 = D
	a3 = v
	a4 = E
	a5 = d
	a6 = z
	a7 = w
	a8 = A
	a9 = g
	goto j
aa:
	dy = 0
	if S != 0 {
		a0 = R
		a1 = dy
		a2 = S
		a3 = aw
		a4 = ax
		a5 = ay
		a6 = az
		a7 = aA
		a8 = aB
		a9 = aC
		goto j
	}
	bS = dy
	goto ab
ac:
	m.StepsLeft = b - 1
	e0 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, R, bt, ad)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		bb = R
		bc = bS
		bd = S
		be = aw
		bf = ax
		bg = ay
		bh = az
		bi = aA
		bj = aB
		bk = aC
		bl = 2
		goto d
	}
	dz = e0
	goto ad
ae:
	dA = aG + 12
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = dA
	e3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = e3
	goto af
ah:
	m.G0 = aG + 16
	m.StepsLeft = b
	return bT
aj:
	if ba != 0 {
		goto aD
	}
	dS = bV
aE:
	dT = dS
	dU = ba + 1
	goto ak
aD:
	dS = bU
	goto aE
al:
	m.StepsLeft = b - 1
	e7 = Fn4667(m, G, bv, ad)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		bb = T
		bc = U
		bd = V
		be = W
		bf = X
		bg = G
		bh = Y
		bi = Z
		bj = aa
		bk = ab
		bl = 3
		goto d
	}
	bW = e7
	goto am
an:
	c = T
	cx = bW
	h = V
	cy = W
	t = X
	d = bW + G
	q = Y
	r = Z
	u = aa
	s = ab
	goto y
}
func Fn5429(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c3, c4, c5, c6, c7, e, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, w, X, Y, bK, Z, bL, bM, bN, bO, bP, bQ, dj, dk, dl int32
	var dm, dn, do, dp, i, dq, dr, bR, ds, dt, aa, ab, bS, du, ac, dv int32
	var bT, aI, aJ, j, l, n, g, o, ad, ae, dw, bU, bV, dx, dy, dz int32
	var dA, dB, aK, dC, dD, dE, L, N, aL, dF, dG, dH, dI, dJ, dK, dL int32
	var aM, dM, dN, bW, dO, dP, bX, dQ, dR, aN, dS, af, dT, dU, bY, dV int32
	var bZ, dW, b0, b1, dX, dY, dZ, d0, d1, d2, aO, d3, d4, d5, aP, d6 int32
	var aQ, d7, d8, O, d9, b2, ea, b3, eb, ec, ed, ee, ef, ag, eg, eh int32
	var ei, ej, aR, aS, x, ah, ek, el, em, en, eo, ep, eq, er, b4, es int32
	var et, aT, eu, aU, ev, ew, ex, ey, ez, eA, ai, eB, eC, eD, b5, b6 int32
	var eE, aV, eF, eG, eH, aW, eI, b7, eJ, b8, y, aj, ak, aX, eK, al int32
	var eL, eM, eN, eO, eP, D, eQ, eR, eS, eT, eU, eV, aY, z, am, b9 int32
	var ca, cb, eW, eX, eY, eZ, e0, e1, e2, cc, e3, e4, aZ, a0, a1, e5 int32
	var cd, a2, p, ce, an, e6, e7, a3, e8, ao, e9, cf, a4, fa, ap, fb int32
	var fc, fd, cg, fe, ch, a5, aq, ff, fg, a6, fh, fi, fj, fk, fl, fm int32
	var fn, E, fo, fp, fq, ci, fr, c, fs, ft, fu, F, fv, cj, fw, fx int32
	var fy, fz, fA, a7, fB, fC, fD, P, Q, a8, fE, fF, fG, fH, fI, fJ int32
	var fK, a9, fL, fM, ck, fN, fO, cl, fP, fQ, ba, fR, ar, fS, fT, cm int32
	var fU, cn, fV, co, cp, fW, fX, fY, fZ, f0, f1, bb, f2, f3, f4, bc int32
	var f5, bd, f6, as, f7, f8, R, f9, cq, ga, cr, gb, gc, gd, ge, gf int32
	var at, gg, gh, gi, gj, be, bf, A, au, gk, gl, gm, gn, gp, gq, gr int32
	var gs, cs, gt, gu, bg, gv, bh, gw, gx, gy, gz, gA, gB, av, gC, gD int32
	var gE, ct, gF, bi, gG, cu, gH, gI, cv, bj, gJ, cw, gK, bk, gL, cx int32
	var gM, cy, cz, G, bl, bm, bn, bo, gN, gO, cA, aw, cB, cC, cD, ax int32
	var bp, gP, bq, gQ, gR, gS, gT, gU, S, gV, gW, gX, gY, gZ, ay, H int32
	var az, cE, cF, g0, g1, g2, g3, g4, g5, g6, cG, g7, g8, br, bs, g9 int32
	var bt, B, cH, ha, hb, bu, hc, aA, hd, he, hf, cI, hg, aB, hh, cJ int32
	var bv, hi, hj, hk, hl, hm, hn, ho, T, hp, hq, hr, cK, hs, h, ht int32
	var hu, cL, hv, cM, aC, aD, I, U, hw, cN, hx, hy, hz, hA, hB, bw int32
	var hC, hD, hE, V, W, bx, hF, hG, hH, hI, hJ, hK, hL, by, hM, hN int32
	var cO, hO, hP, cP, hQ, hR, bz, hS, aE, hT, hU, cQ, hV, cR, hW, cS int32
	var cT, hX, hY, hZ, h0, h1, h2, bA, h3, h4, h5, bB, h6, bC, h7, J int32
	var h8, h9, cU, bD, ia, cV, ib, ic, id, ie, ig, aF, ih, ii, ij, ik int32
	var bE, bF, C, aG, il, im, in, io, ip, iq, ir, is, cW, it, iu, bG int32
	var iv, bH, iw, ix, iy, iz, iA, iB, aH, iC, iD, iE, cX, iF, bI, iG int32
	var cY, cZ, c0, c1, c2, bJ, K, iH, k, iI, q, r, s, t, u, v int32
	var iJ, iK, iL, iM, iN, iO, f, iP, iQ, iR int32
	var iS, iT, iU, iV, iW, iX, iY, iZ, i0 int64
	d = 0
	c3 = m.G1
	if c3 == 2 {
		goto x
	}
	w = l0
	X = d
	Y = d
	bK = d
	Z = d
	bL = d
	bM = d
	bN = d
	bO = d
	bP = d
	bQ = d
y:
	dj = m.G1
	if dj == 2 {
		goto z
	}
	i = d
A:
	dq = m.G1
	if dq == 0 {
		goto B
	}
	aJ = w
	j = bK
	l = bL
	n = bM
	g = bN
	o = bO
	ad = bP
	ae = bQ
C:
	dw = m.G1
	bU = 0
	if base.B2i32(dw == bU)|base.B2i32(i == bU) != 0 {
		goto D
	}
	aQ = aJ
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	O = aQ
G:
	d9 = m.G1
	if O != 0 {
		goto H
	}
	b2 = 1
I:
	if b2 == 0 {
		aW = O
		goto i
	}
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	aV = O
K:
	eF = m.G1
	if eF == 0 {
		goto L
	}
	aW = aV
i:
	eI = m.G1
	if eI == 0 {
		goto M
	}
	b8 = aW
	y = Y
N:
	aj = b8
	ak = X
	aX = Z
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(i == 2) != 0 {
		goto P
	}
	c = aj
Q:
	fs = m.G1
	if fs == 0 {
		goto R
	}
	F = aX
S:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(i == 3) != 0 {
		goto T
	}
	bd = ak
U:
	f6 = m.G1
	if f6 != 0 {
		goto V
	}
	as = base.B2i32(bd == 0)
W:
	f7 = m.G1
	if f7 == 0 {
		goto X
	}
	R = as
Y:
	f9 = m.G1
	if R != 0 {
		goto Z
	}
	cq = 1
aa:
	if cq != 0 {
		goto ab
	}
	bj = R
ac:
	gJ = m.G1
	if gJ == 0 {
		goto ad
	}
	bk = bj
j:
	gL = m.G1
	if gL == 0 {
		goto ae
	}
	cy = y
	cz = F
af:
	G = c
	bl = bk
	bm = cy
	bn = cz
	bo = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = m.G1
	if gN == 0 {
		goto ag
	}
	ax = G
	bp = bm
ah:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(i == 5) != 0 {
		goto ai
	}
	h = ax
aj:
	ht = m.G1
	if ht == 0 {
		goto ak
	}
	aC = bl
	aD = bp
	I = bn
	U = bo
al:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(i == 6) != 0 {
		goto am
	}
	bC = aC
an:
	h7 = m.G1
	if h7 != 0 {
		goto ao
	}
	J = base.B2i32(bC == 0)
ap:
	h8 = m.G1
	if h8 == 0 {
		goto aq
	}
	bD = aD
ar:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
	bI = bD
at:
	iG = m.G1
	if iG == 0 {
		goto au
	}
	c1 = J
	c2 = bI
av:
	bJ = c1
	K = c2
l:
	iH = m.G1
	if iH == 0 {
		goto aw
	}
ax:
	k = K
a:
	iI = m.G1
	if iI == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 44
	c7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = *(*int32)(unsafe.Add(a, uint32(e)+12))
	db = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	de = *(*int32)(unsafe.Add(a, uint32(e)+28))
	df = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+40))
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = c8
	X = di
	Y = c9
	bK = da
	Z = db
	bL = dc
	bM = dd
	bN = de
	bO = df
	bP = dg
	bQ = dh
	goto y
b:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = v
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ae
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 44
	m.StepsLeft = b
	return 0
z:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	i = dp
	goto A
B:
	dr = m.G0
	bR = dr - 144
	m.G0 = bR
	ds = *(*int32)(unsafe.Add(a, uint32(w+16)))
	dt = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bS = w + 8
	du = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(ab) <= uint32(aa) {
		aI = aa
		goto m
	}
	ac = aa
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dv != 47 {
		aI = ac
		goto m
	}
	bT = ac + 1
	if bT != ab {
		ac = bT
		goto az
	}
	aI = ab
m:
	aJ = bS
	j = bR
	l = ds
	n = aa
	g = ab
	o = aI
	ad = dt
	ae = du
	goto C
D:
	bV = 0
	dx = m.G1
	if dx == 2 {
		goto aA
	}
	L = l
	N = n
	aL = ad
aB:
	dF = m.G1
	if dF == 2 {
		goto aC
	}
	aM = bV
aD:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto aE
	}
	bW = base.B2i32(L == -2)
aF:
	if dM|bW == 0 {
		goto aG
	}
aH:
	dP = m.G1
	bX = 0
	if base.B2i32(dP == bX)|base.B2i32(aM == bX) != 0 {
		goto aI
	}
	aN = L
aJ:
	dS = m.G1
	if dS == 0 {
		goto aK
	}
	af = aN
aL:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aM == 1) != 0 {
		goto aM
	}
	bZ = af
aN:
	dW = m.G1
	if dW == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d6 = m.G1
	if d6 == 1 {
		q = aJ
		r = X
		s = Y
		t = Z
		u = o
		v = 0
		goto b
	}
	aQ = aP
	goto E
aA:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aK)))
	dD = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	L = dC
	N = dD
	aL = dE
	goto aB
n:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = b1
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b0
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aL
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	aP = 0
	goto f
aC:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	aM = dL
	goto aD
aE:
	bW = bV
	goto aF
aG:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if dO != 47 {
		af = L
		goto aL
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	dQ = Fn12595(m, N, aL)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		b0 = L
		b1 = 0
		goto n
	}
	aN = dQ
	goto aJ
aK:
	aP = aN
	goto f
aM:
	m.StepsLeft = b - 1
	dU = Fn12563(m, af, N)
	a = m.M
	b = m.StepsLeft
	bY = 1
	dV = m.G1
	if dV == bY {
		b0 = af
		b1 = bY
		goto n
	}
	bZ = dU
	goto aN
aO:
	aP = bZ
	goto f
F:
	if aQ != 0 {
		d8 = *(*int32)(unsafe.Add(a, _consts[77]))
		O = base.B2i32(d8 != 20)
		goto G
	}
	k = 0
	goto a
H:
	b2 = d9
	goto I
J:
	b3 = 0
	eb = m.G1
	if eb == 2 {
		goto aP
	}
	aR = l
	aS = n
	x = j
	ah = b3
aQ:
	ek = m.G1
	el = m.G1
	if el == 2 {
		goto aR
	}
	b4 = b3
aS:
	if base.B2i32(ek == 0)|base.B2i32(b4 == 0) != 0 {
		goto aT
	}
	aT = ah
aU:
	eu = m.G1
	if eu == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b6 = 1
	eE = m.G1
	if eE == b6 {
		q = O
		r = X
		s = Y
		t = Z
		u = o
		v = b6
		goto b
	}
	aV = b5
	goto K
aP:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 16
	ef = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	eh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aR = eg
	aS = eh
	x = ei
	ah = ej
	goto aQ
aW:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ah
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	b5 = 0
	goto o
aR:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	b4 = er
	goto aS
aT:
	m.StepsLeft = b - 1
	es = Fn12574(m, aR, aS, x, ah)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto aW
	}
	aT = es
	goto aU
aV:
	if aT != 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[78]))
	if aU == 0 {
		goto c
	}
	iS = *(*int64)(unsafe.Add(a, uint32(x)))
	if iS != 1 {
		goto c
	}
	iT = *(*int64)(unsafe.Add(a, uint32(x)+8))
	iU = *(*int64)(unsafe.Add(a, _consts[79]))
	if uint64(iT) <= uint64(iU) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aU
c:
	b5 = aT
	goto o
L:
	if aV == 0 {
		goto aX
	}
aY:
	eH = 28757620
	*(*int32)(unsafe.Add(a, _consts[77])) = 20
	aW = eH
	goto i
aZ:
	k = 0
	goto a
aX:
	eG = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if eG&61440 == 16384 {
		goto aZ
	}
	goto aY
M:
	b7 = -1
	eJ = *(*int32)(unsafe.Add(a, _consts[77]))
	if eJ != 44 {
		k = b7
		goto a
	}
	b8 = g
	y = b7
	goto N
P:
	al = 0
	eL = m.G1
	if eL == 2 {
		goto a0
	}
	aY = o
	z = aj
	am = ae
	b9 = al
	ca = al
	cb = al
a1:
	eW = m.G1
	if eW == 2 {
		goto a2
	}
	cc = al
a3:
	e3 = m.G1
	if e3 == 0 {
		goto a4
	}
	aZ = b9
	a0 = ca
	a1 = cb
a5:
	e5 = m.G1
	if e5 == 0 {
		goto a6
	}
	cd = a0
	a2 = a1
a7:
	p = aY
	ce = aZ
	an = cd
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = m.G1
	if e6 == 0 {
		goto a9
	}
	a3 = ce
ba:
	e8 = m.G1
	if e8 == 0 {
		goto bb
	}
	a4 = a3
bc:
	fa = m.G1
	ap = 0
	fb = m.G1
	if base.B2i32(a2&base.B2i32(fa == ap) == ap)&(base.B2i32(fb == ap)|base.B2i32(cc == ap)) != 0 {
		goto bd
	}
	cg = a4
be:
	fe = m.G1
	if fe != 0 {
		goto bf
	}
	ch = cg + p
bg:
	a5 = an
	aq = ch
bh:
	ff = m.G1
	if ff == 0 {
		goto bi
	}
bj:
	a6 = a5
p:
	fh = m.G1
	if fh == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fr = m.G1
	if fr == 1 {
		q = aj
		r = ak
		s = y
		t = aX
		u = o
		v = 2
		goto b
	}
	c = ci
	goto Q
a0:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 24
	eP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(D)))
	eR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(D)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aY = eQ
	z = eV
	am = eR
	b9 = eS
	ca = eT
	cb = eU
	goto a1
bl:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = a2
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	ci = 0
	goto q
a2:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cc = e2
	goto a3
a4:
	m.StepsLeft = b - 1
	e4 = Fn4619(m, am)
	a = m.M
	b = m.StepsLeft
	aZ = e4
	a0 = 0
	a1 = base.B2i32(uint32(z) <= uint32(aY))
	goto a5
a6:
	if a1 != 0 {
		a6 = a0
		goto p
	}
	cd = 0
	a2 = base.B2i32(uint32(aZ) < 3)
	goto a7
a9:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	a3 = base.B2i32(e7 != 47)
	goto ba
bb:
	if a3 != 0 {
		a4 = 1
		goto bc
	}
	ao = p + 1
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(ao) {
		a6 = an
		goto p
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cf = ao + 1
	if e9 == 47 {
		ao = cf
		goto bm
	}
	a5 = p
	aq = cf - 1
	goto bh
bd:
	m.StepsLeft = b - 1
	fc = Fn4667(m, p, z, am)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto bl
	}
	cg = fc
	goto be
bf:
	ch = p
	goto bg
bi:
	fg = base.B2i32(uint32(aq) < uint32(z))
	if uint32(aq) < uint32(z) {
		p = aq
		ce = fg
		an = a5
		goto a8
	}
	goto bj
bk:
	ci = a6
	goto q
R:
	if c == 0 {
		k = y
		goto a
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fu)
	F = ft
	goto S
T:
	cj = 0
	fw = m.G1
	if fw == 2 {
		goto bn
	}
	P = l
	Q = n
	a8 = 511
bo:
	fE = m.G1
	if fE == 2 {
		goto bp
	}
	a9 = cj
bq:
	fL = m.G1
	fM = m.G1
	if fM != 0 {
		goto br
	}
	ck = base.B2i32(P == -2)
bs:
	if fL|ck == 0 {
		goto bt
	}
bu:
	fO = m.G1
	cl = 0
	if base.B2i32(fO == cl)|base.B2i32(a9 == cl) != 0 {
		goto bv
	}
	ba = P
bw:
	fR = m.G1
	if fR == 0 {
		goto bx
	}
	ar = ba
by:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(a9 == 1) != 0 {
		goto bz
	}
	cn = ar
bA:
	fV = m.G1
	if fV == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f5 = m.G1
	if f5 == 1 {
		q = c
		r = ak
		s = y
		t = F
		u = o
		v = 3
		goto b
	}
	bd = bc
	goto U
bn:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 12
	fA = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(a7)))
	fC = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	P = fB
	Q = fC
	a8 = fD
	goto bo
r:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = cp
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = co
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a8
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 12
	bc = 0
	goto g
bp:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	a9 = fK
	goto bq
br:
	ck = cj
	goto bs
bt:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if fN != 47 {
		ar = P
		goto by
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	fP = Fn12595(m, Q, a8)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		co = P
		cp = 0
		goto r
	}
	ba = fP
	goto bw
bx:
	bc = ba
	goto g
bz:
	m.StepsLeft = b - 1
	fT = Fn12563(m, ar, Q)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fU = m.G1
	if fU == cm {
		co = ar
		cp = cm
		goto r
	}
	cn = fT
	goto bA
bB:
	bc = cn
	goto g
V:
	as = bd
	goto W
X:
	if as != 0 {
		bk = as
		goto j
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[77]))
	R = base.B2i32(f8 != 20)
	goto Y
Z:
	cq = f9
	goto aa
ab:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(i == 4) != 0 {
		goto bC
	}
	bi = R
bD:
	gG = m.G1
	if gG == 0 {
		goto bE
	}
	cv = bi
bF:
	bj = cv
	goto ac
bC:
	cr = 0
	gb = m.G1
	if gb == 2 {
		goto bG
	}
	be = l
	bf = n
	A = j
	au = cr
bH:
	gk = m.G1
	gl = m.G1
	if gl == 2 {
		goto bI
	}
	cs = cr
bJ:
	if base.B2i32(gk == 0)|base.B2i32(cs == 0) != 0 {
		goto bK
	}
	bg = au
bL:
	gv = m.G1
	if gv == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gF = m.G1
	if gF == 1 {
		q = c
		r = R
		s = y
		t = F
		u = o
		v = 4
		goto b
	}
	bi = ct
	goto bD
bG:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(at)))
	gh = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(at)+12))
	be = gg
	bf = gh
	A = gi
	au = gj
	goto bH
bN:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(av))) = be
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = au
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 16
	ct = 0
	goto s
bI:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cs = gs
	goto bJ
bK:
	m.StepsLeft = b - 1
	gt = Fn12574(m, be, bf, A, au)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bN
	}
	bg = gt
	goto bL
bM:
	if bg != 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, _consts[78]))
	if bh == 0 {
		goto d
	}
	iV = *(*int64)(unsafe.Add(a, uint32(A)))
	if iV != 1 {
		goto d
	}
	iW = *(*int64)(unsafe.Add(a, uint32(A)+8))
	iX = *(*int64)(unsafe.Add(a, _consts[79]))
	if uint64(iW) <= uint64(iX) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = bh
d:
	ct = bg
	goto s
bE:
	if bi == 0 {
		goto bO
	}
bP:
	gI = 28757620
	*(*int32)(unsafe.Add(a, _consts[77])) = 20
	cv = gI
	goto bF
bO:
	cu = *(*int32)(unsafe.Add(a, uint32(j)+24))
	gH = base.B2i32(cu&61440 == 16384)
	if cu&61440 == 16384 {
		bk = gH
		goto j
	}
	goto bP
ad:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	cw = *(*int32)(unsafe.Add(a, _consts[77]))
	gK = base.B2i32(cw == 44)
	if cw == 44 {
		aj = c
		ak = bj
		aX = gK
		goto O
	}
	k = y
	goto a
ae:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	cx = 0
	gM = base.B2i32(uint32(g) <= uint32(c))
	if uint32(g) <= uint32(c) {
		k = cx
		goto a
	}
	cy = cx
	cz = gM
	goto af
ag:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	cA = base.B2i32(gO != 47)
	if cA == 0 {
		goto bQ
	}
	cC = G
	cD = cA
bR:
	ax = cC
	bp = cD
	goto ah
bQ:
	aw = G + 1
	cB = base.B2i32(uint32(aw) < uint32(g))
	if uint32(aw) < uint32(g) {
		G = aw
		bm = cB
		goto k
	}
	cC = aw
	cD = cB
	goto bR
ai:
	bq = 0
	gQ = m.G1
	if gQ == 2 {
		goto bS
	}
	ay = ax
	H = g
	az = ae
	cE = bq
	cF = bq
bT:
	g0 = m.G1
	if g0 == 2 {
		goto bU
	}
	cG = bq
bV:
	g7 = m.G1
	if g7 == 0 {
		goto bW
	}
	br = cE
	bs = cF
bX:
	g9 = m.G1
	if g9 == 0 {
		goto bY
	}
	bt = bs
bZ:
	B = ay
	cH = br
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = m.G1
	if ha == 0 {
		goto b1
	}
	bu = cH
b2:
	hc = m.G1
	aA = 0
	hd = m.G1
	if base.B2i32(bt&base.B2i32(hc == aA) == aA)&(base.B2i32(hd == aA)|base.B2i32(cG == aA)) != 0 {
		goto b3
	}
	cI = bu
b4:
	hg = m.G1
	if hg == 0 {
		goto b5
	}
	cJ = B
b6:
	bv = cJ
t:
	hi = m.G1
	if hi == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hs = m.G1
	if hs == 1 {
		q = ax
		r = bl
		s = bp
		t = bn
		u = bo
		v = 5
		goto b
	}
	h = cK
	goto aj
bS:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 20
	gU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(S)))
	gW = *(*int32)(unsafe.Add(a, uint32(S)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(S)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ay = gV
	H = gZ
	az = gW
	cE = gX
	cF = gY
	goto bT
b8:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(T))) = B
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bt
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 20
	cK = 0
	goto u
bU:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	cG = g6
	goto bV
bW:
	m.StepsLeft = b - 1
	g8 = Fn4619(m, az)
	a = m.M
	b = m.StepsLeft
	br = g8
	bs = base.B2i32(uint32(H) <= uint32(ay))
	goto bX
bY:
	if bs != 0 {
		bv = ay
		goto t
	}
	bt = base.B2i32(uint32(br) < 3)
	goto bZ
b1:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if hb == 47 {
		bv = B
		goto t
	}
	bu = 1
	goto b2
b3:
	m.StepsLeft = b - 1
	he = Fn4667(m, B, H, az)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		goto b8
	}
	cI = he
	goto b4
b5:
	aB = B + cI
	hh = base.B2i32(uint32(aB) < uint32(H))
	if uint32(aB) < uint32(H) {
		B = aB
		cH = hh
		goto b0
	}
	cJ = aB
	goto b6
b7:
	cK = bv
	goto u
ak:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cL)
	hv = base.B2i32(uint32(h) < uint32(g))
	if uint32(h) < uint32(g) {
		goto b9
	}
	cM = ad
ca:
	aC = cM
	aD = cL
	I = hu
	U = hv
	goto al
b9:
	cM = 511
	goto ca
am:
	cN = 0
	hx = m.G1
	if hx == 2 {
		goto cb
	}
	V = l
	W = n
	bx = aC
cc:
	hF = m.G1
	if hF == 2 {
		goto cd
	}
	by = cN
ce:
	hM = m.G1
	hN = m.G1
	if hN != 0 {
		goto cf
	}
	cO = base.B2i32(V == -2)
cg:
	if hM|cO == 0 {
		goto ch
	}
ci:
	hP = m.G1
	cP = 0
	if base.B2i32(hP == cP)|base.B2i32(by == cP) != 0 {
		goto cj
	}
	bz = V
ck:
	hS = m.G1
	if hS == 0 {
		goto cl
	}
	aE = bz
cm:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(by == 1) != 0 {
		goto cn
	}
	cR = aE
co:
	hW = m.G1
	if hW == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h6 = m.G1
	if h6 == 1 {
		q = h
		r = aC
		s = aD
		t = I
		u = U
		v = 6
		goto b
	}
	bC = bB
	goto an
cb:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 12
	hB = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(bw)))
	hD = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	V = hC
	W = hD
	bx = hE
	goto cc
v:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = cT
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cS
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = bx
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 12
	bB = 0
	goto h
cd:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	by = hL
	goto ce
cf:
	cO = cN
	goto cg
ch:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if hO != 47 {
		aE = V
		goto cm
	}
	goto ci
cj:
	m.StepsLeft = b - 1
	hQ = Fn12595(m, W, bx)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		cS = V
		cT = 0
		goto v
	}
	bz = hQ
	goto ck
cl:
	bB = bz
	goto h
cn:
	m.StepsLeft = b - 1
	hU = Fn12563(m, aE, W)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	hV = m.G1
	if hV == cQ {
		cS = aE
		cT = cQ
		goto v
	}
	cR = hU
	goto co
cp:
	bB = cR
	goto h
ao:
	J = bC
	goto ap
aq:
	if J != 0 {
		bJ = J
		K = aD
		goto l
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[77]))
	cU = base.B2i32(h9 == 20)
	if cU != 0 {
		bD = cU
		goto ar
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(I)
	k = -1
	goto a
as:
	cV = 0
	ib = m.G1
	if ib == 2 {
		goto cq
	}
	bE = l
	bF = n
	C = j
	aG = cV
cr:
	il = m.G1
	im = m.G1
	if im == 2 {
		goto cs
	}
	cW = cV
ct:
	if base.B2i32(il == 0)|base.B2i32(cW == 0) != 0 {
		goto cu
	}
	bG = aG
cv:
	iv = m.G1
	if iv == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iF = m.G1
	if iF == 1 {
		q = h
		r = J
		s = bD
		t = I
		u = U
		v = 7
		goto b
	}
	bI = cX
	goto at
cq:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 16
	ig = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(aF)))
	ii = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	bE = ih
	bF = ii
	C = ij
	aG = ik
	goto cr
cx:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bE
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aG
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 16
	cX = 0
	goto w
cs:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	cW = is
	goto ct
cu:
	m.StepsLeft = b - 1
	it = Fn12574(m, bE, bF, C, aG)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		goto cx
	}
	bG = it
	goto cv
cw:
	if bG != 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, _consts[78]))
	if bH == 0 {
		goto e
	}
	iY = *(*int64)(unsafe.Add(a, uint32(C)))
	if iY != 1 {
		goto e
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(C)+8))
	i0 = *(*int64)(unsafe.Add(a, _consts[79]))
	if uint64(iZ) <= uint64(i0) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = bH
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bH
e:
	cX = bG
	goto w
au:
	if bI == 0 {
		goto cy
	}
	c0 = J
cz:
	*(*int32)(unsafe.Add(a, _consts[77])) = 20
	c1 = c0
	c2 = -1
	goto av
cy:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cZ = base.B2i32(cY&61440 == 16384)
	if cY&61440 == 16384 {
		bJ = cZ
		K = 0
		goto l
	}
	c0 = cZ
	goto cz
aw:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(I)
	if K != 0 {
		k = K
		goto a
	}
	if U != 0 {
		G = h
		bl = bJ
		bm = K
		bn = I
		bo = U
		goto k
	}
	goto ax
ay:
	m.G0 = j + 144
	m.StepsLeft = b
	return k
}
func Fn5837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, b0, b1, b2, b3, b4, i, b5, b6, b7, b8, b9, ca, cb, d, u int32
	var v, j, aQ, aR, aS, cc, cd, ce, cf, cg, ch, ci, e, cj, ck, ai int32
	var aj, aT, ak, aU, cl, K, aV, cm, z, cn, co, aW, cp, cq, cr, cs int32
	var aX, ct, aY, cu, aZ, a0, cv, c, L, w, cw, A, cx, a1, N, al int32
	var O, cy, P, Q, am, a2, a3, a4, R, an, ao, ap, cz, x, aq, a5 int32
	var a6, a7, ar, cA, cB, a8, a9, cC, ba, as, S, y, at, k, T, cD int32
	var bb, cE, cF, f, cG, cH, bc, cI, cJ, cK, cL, cM, bd, cN, cO, U int32
	var be, cP, cQ, au, cR, cS, cT, cU, cV, cW, cX, cY, bf, cZ, c0, bg int32
	var c1, c2, c3, c4, c5, c6, c7, bh, c8, c9, da, bi, bj, db, g, dc int32
	var B, dd, de, C, df, D, dg, dh, di, dj, dk, V, dl, dm, dn, do int32
	var E, bk, bl, bm, dp, dq, dr, ds, dt, du, dv, bn, dw, dx, bo, bp int32
	var bq, br, dy, bs, bt, bu, dz, dA, dB, av, bv, aw, ax, ay, bw, bx int32
	var az, dC, by, dD, dE, dF, dG, dH, dI, dJ, dK, W, dL, dM, dN, bz int32
	var dO, aA, dP, dQ, X, bA, dR, bB, bC, bD, bE, aB, aC, aD, dS, dT int32
	var dU, dV, dW, bF, bG, aE, F, h, G, H, dX, dY, aF, dZ, bH, aG int32
	var aH, bI, d0, I, d1, d2, Y, d3, d4, d5, d6, Z, d7, d8, d9, ea int32
	var eb, ec, ed, ee, aI, ef, eg, eh, ei, ej, ek, el, bJ, em, bK, en int32
	var aJ, eo, bL, bM, ep, eq, er, es, et, eu, ev, bN, ew, ex, ey, ez int32
	var eA, eB, eC, aa, aK, aL, aM, aN, aO, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, ab, ac, ad, ae, af, ag, eL, bO, bP, bQ, bR, bS, bT, eM, bU int32
	var eN, eO, eP, eQ, eR, bV, eS, eT, aP, ah, eU, eV, eW, eX, eY, eZ int32
	var e0, bW, e1, e2, bX, e3, bY, e4, e5, e6, e7, e8, e9, fa, fb, bZ int32
	var fc, fd, fe, ff, fg, l, n, o, p, q, r, s, fh, fi, fj, fk int32
	var fl, fm, t, fn, fo, fp int32
	J = 0
	b0 = m.G1
	if b0 == 2 {
		goto i
	}
	d = l0
	u = l1
	v = l2
	j = l3
	aQ = J
	aR = J
	aS = J
j:
	cc = m.G1
	if cc == 2 {
		goto k
	}
	e = J
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	c = aQ
	L = aR
	w = aS
n:
	cw = m.G1
	if cw == 0 {
		goto o
	}
	A = L
p:
	cx = m.G1
	if cx == 0 {
		goto q
	}
	R = u
	an = v
	ao = A
	ap = w
r:
	cz = m.G1
	if cz == 0 {
		goto s
	}
	S = R
	y = an
	at = j
	k = ao
	T = ap
t:
	cD = m.G1
	bb = 0
	if base.B2i32(cD == bb)|base.B2i32(e == bb) != 0 {
		goto u
	}
	f = at
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
x:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	g = S
z:
	dc = m.G1
	if dc != 0 {
		goto A
	}
	B = base.B2i32(g == 0)
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	C = d
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	aA = B
F:
	dP = m.G1
	if dP == 0 {
		goto G
	}
	X = C
	bA = aA
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	aB = y
	aC = f
	aD = bA
J:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	dU = m.G1
	if dU == 0 {
		goto M
	}
	bF = aB
	bG = aC
N:
	aE = X
	F = bF
	h = bG
	G = k
	H = aD
O:
	dX = m.G1
	if dX == 0 {
		goto P
	}
	Z = aE
Q:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
S:
	eC = m.G1
	if eC == 0 {
		goto T
	}
	aa = Z
	aK = g
	aL = F
	aM = h
	aN = G
	aO = H
U:
	eD = m.G1
	if eD == 0 {
		goto V
	}
W:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	eI = m.G1
	if eI == 0 {
		goto Z
	}
aa:
	ab = aa
	ac = aK
	ad = aL
	ae = aM
	af = aN
	ag = aO
c:
	eL = m.G1
	if eL == 0 {
		goto ab
	}
	bO = ab
	bP = ac
	bQ = ad
	bR = ae
	bS = af
	bT = ag
ac:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 6) != 0 {
		goto ad
	}
ae:
	fg = m.G1
	if fg == 0 {
		goto af
	}
	m.StepsLeft = b
	return
i:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 28
	b4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = b5
	u = cb
	v = b6
	j = b7
	aQ = b8
	aR = b9
	aS = ca
	goto j
a:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = s
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 28
	m.StepsLeft = b
	return
k:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	e = ci
	goto l
m:
	ck = m.G0
	ai = ck + -64
	m.G0 = ai
	aj = 0
	aT = *(*int32)(unsafe.Add(a, _consts[63]))
	if aT == aj {
		goto ag
	}
	K = aT
ah:
	if K != 0 {
		goto ai
	}
aj:
	z = K
f:
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if cn == 1 {
		goto ak
	}
al:
	if z == 0 {
		goto am
	}
	aX = z + 328
an:
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = ct
ao:
	aZ = z
	a0 = aY
ap:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a0+16))))
	c = ai
	L = cv & 64
	w = aZ
	goto n
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(K+328)))
	aZ = cm
	a0 = cu
	goto ap
ag:
	ak = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ak
	if ak == 0 {
		z = aj
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if aU == 0 {
		z = aj
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	K = cl
	goto ah
ai:
	aV = *(*int32)(unsafe.Add(a, _consts[76]))
	cm = base.B2i32(aV == 0)
	if aV == 0 {
		goto aq
	}
	goto aj
ak:
	co = *(*int32)(unsafe.Add(a, _consts[64]))
	aW = co + 616
	cp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cp != 0 {
		aX = aW
		goto an
	}
	goto al
am:
	cq = *(*int32)(unsafe.Add(a, _consts[64]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+32)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+328)))
	aY = cs
	goto ao
o:
	if L != 0 {
		bO = d
		bP = u
		bQ = v
		bR = j
		bS = L
		bT = w
		goto ac
	}
	A = base.B2i32(d == 0)
	goto p
q:
	if A != 0 {
		ab = d
		ac = u
		ad = v
		ae = j
		af = A
		ag = w
		goto c
	}
	if d&3 != 0 {
		ab = d
		ac = u
		ad = v
		ae = j
		af = A
		ag = w
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[63]))
	if a1 != 0 {
		P = a1
		Q = w
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	al = 0
	if N == al {
		P = al
		Q = N
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if O == 0 {
		P = al
		Q = O
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(O+12)))
	P = cy
	Q = O
d:
	am = P + 156
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = am
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a2
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	a4 = c + 40
	*(*int32)(unsafe.Add(a, uint32(am))) = a4
	R = base.B2i32(j == a3)
	an = a4
	ao = a2
	ap = Q
	goto r
s:
	if R != 0 {
		aa = d
		aK = R
		aL = an
		aM = j
		aN = ao
		aO = ap
		goto U
	}
	x = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(x+a5)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(x+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(ar+44)))
	cB = *(*int32)(unsafe.Add(a, uint32(a7+a5)))
	a8 = base.B2i32(cA != cB)
	if a8 == aq {
		goto ar
	}
	ba = a8
	as = aq
as:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	S = ba
	y = a6
	at = as
	k = x
	T = ar
	goto t
ar:
	a9 = ar + 48
	cC = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = a9
	as = cC
	goto as
u:
	m.StepsLeft = b - 1
	cE = Fn5838(m, 98328)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = d
		n = S
		o = y
		p = at
		q = k
		r = T
		s = 0
		goto a
	}
	f = cE
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	goto x
y:
	bc = 0
	cI = m.G1
	if cI == 2 {
		goto at
	}
	U = f
	be = bc
au:
	cP = m.G0
	cQ = m.G1
	if cQ != 0 {
		goto av
	}
	au = cP
aw:
	cR = m.G1
	cS = m.G1
	if cS == 2 {
		goto ax
	}
	bf = bc
ay:
	if base.B2i32(cR == 0)|base.B2i32(bf == 0) != 0 {
		goto az
	}
	bg = U
aA:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = 1
	db = m.G1
	if db == bj {
		l = d
		n = S
		o = y
		p = f
		q = k
		r = T
		s = bj
		goto a
	}
	g = bi
	goto z
aC:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = U
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = au
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	bi = 0
	goto g
at:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bd)))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	U = cN
	be = cO
	goto au
av:
	au = be
	goto aw
ax:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	bf = cY
	goto ay
az:
	m.StepsLeft = b - 1
	cZ = Fn12435(m, U)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aC
	}
	bg = cZ
	goto aA
aB:
	m.G0 = au
	bi = bg
	goto g
A:
	B = T
	goto B
C:
	if B != 0 {
		X = d
		bA = B
		goto H
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+32))
	C = de
	goto D
E:
	D = 0
	dg = m.G1
	if dg == 2 {
		goto aD
	}
	E = C
	bk = D
	bl = D
	bm = D
aE:
	dp = m.G1
	if dp == 2 {
		goto aF
	}
	bn = D
aG:
	dw = m.G1
	dx = m.G1
	if dx != 0 {
		goto aH
	}
	bo = 12
	bp = *(*int32)(unsafe.Add(a, uint32(E+bo)))
	bq = 16
	br = bp + bq
	dy = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(E+28)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+bq)))
	dz = *(*int32)(unsafe.Add(a, uint32(bu+44)))
	dA = *(*int32)(unsafe.Add(a, uint32(bt+bo)))
	if dz == dA {
		goto aI
	}
	av = bs
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(bp+20)))
	aw = dy
	ax = bv
	ay = av
	bw = base.B2i32(av == bv)
aK:
	if bw != 0 {
		goto aL
	}
	bx = 1
aM:
	az = 0
	dC = m.G1
	if base.B2i32(dC == az)|base.B2i32(bn == az) != 0 {
		goto aN
	}
	by = az
aO:
	if by != 0 {
		goto aP
	}
aQ:
	dE = m.G1
	if dE == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dO = m.G1
	if dO == 1 {
		l = C
		n = g
		o = y
		p = f
		q = k
		r = B
		s = 2
		goto a
	}
	aA = bz
	goto F
aD:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(V)))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	do = *(*int32)(unsafe.Add(a, uint32(V)+12))
	E = dl
	bk = do
	bl = dm
	bm = dn
	goto aE
aS:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(W))) = E
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aw
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	bz = 0
	goto h
aF:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bn = dv
	goto aG
aH:
	aw = bk
	ax = bl
	ay = bm
	bw = D
	goto aK
aI:
	dB = *(*int32)(unsafe.Add(a, uint32(bu+48)))
	av = dB
	goto aJ
aL:
	bx = dw
	goto aM
aN:
	by = bx
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn11525(m, E, ax, ay)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aS
	}
	goto aQ
aR:
	bz = aw
	goto h
G:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = C
	F = y
	h = f
	G = dQ
	H = aA
	goto O
I:
	bB = c + 8
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bB
	bC = *(*int32)(unsafe.Add(a, _consts[63]))
	if bC != 0 {
		goto aT
	}
	bD = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bD
	bE = bD
aU:
	aB = bE
	aC = bB
	aD = 0
	goto J
aT:
	bE = bC
	goto aU
K:
	m.StepsLeft = b - 1
	Fn5840(m, X)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		l = X
		n = g
		o = aB
		p = aC
		q = k
		r = aD
		s = 3
		goto a
	}
	goto L
M:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bF = dW
	bG = dV
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = F
	dY = m.G0
	aF = dY - 16
	m.G0 = aF
	if h == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[64]))
	if dZ != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn12770(m, h)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aF + 16
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	if g == 0 {
		ab = aE
		ac = g
		ad = F
		ae = h
		af = G
		ag = H
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = d6
	goto Q
aV:
	bH = *(*int32)(unsafe.Add(a, _consts[63]))
	if bH == 0 {
		goto aW
	}
	I = bH
aX:
	if I == 0 {
		Y = I
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[76]))
	if d1 != 0 {
		Y = I
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn5763(m, d2, h)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	d3 = Fn5645(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, d3, h)
	a = m.M
	b = m.StepsLeft
	goto e
aW:
	m.StepsLeft = b - 1
	aG = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	aH = 0
	if aG == aH {
		Y = aH
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if bI == 0 {
		Y = aH
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	I = d0
	goto aX
R:
	d8 = m.G1
	if d8 == 2 {
		goto aY
	}
	aI = Z
aZ:
	ef = m.G1
	if ef == 2 {
		goto a0
	}
	bJ = 0
a1:
	em = m.G1
	if em == 0 {
		goto a2
	}
	aJ = aI
a3:
	eo = m.G1
	bL = 0
	if base.B2i32(eo == bL)|base.B2i32(bJ == bL) != 0 {
		goto a4
	}
a5:
	eq = m.G1
	if eq == 0 {
		goto a6
	}
a7:
	eB = m.G1
	if eB == 1 {
		l = Z
		n = g
		o = F
		p = h
		q = G
		r = H
		s = 4
		goto a
	}
	goto S
aY:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aI = ee
	goto aZ
a8:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + bN
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = aJ
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bN
	goto a7
a0:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bJ = el
	goto a1
a2:
	bK = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	*(*int32)(unsafe.Add(a, uint32(bK+16))) = H
	en = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	aJ = en
	goto a3
a4:
	bM = 1
	m.StepsLeft = b - 1
	Fn12436(m, aJ, bM)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == bM {
		goto a8
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eE = *(*int32)(unsafe.Add(a, _consts[63]))
	if eE == 0 {
		goto a9
	}
ba:
	goto W
a9:
	eF = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eF
	goto ba
X:
	m.StepsLeft = b - 1
	Fn5840(m, aa)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		l = aa
		n = aK
		o = aL
		p = aM
		q = aN
		r = aO
		s = 5
		goto a
	}
	goto Y
Z:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	goto aa
ab:
	m.G0 = c - -64
	m.StepsLeft = b
	return
ad:
	bU = 0
	eN = m.G1
	if eN == 2 {
		goto bb
	}
	aP = 25328502
	ah = bU
bc:
	eU = m.G1
	if eU == 2 {
		goto bd
	}
	bW = bU
be:
	e1 = m.G1
	if e1 == 0 {
		goto bf
	}
bg:
	e3 = m.G1
	bY = 0
	if base.B2i32(e3 == bY)|base.B2i32(bW == bY) != 0 {
		goto bh
	}
bi:
	e5 = m.G1
	if e5 == 0 {
		goto bj
	}
bk:
	ff = m.G1
	if ff == 1 {
		l = bO
		n = bP
		o = bQ
		p = bR
		q = bS
		r = bT
		s = 6
		goto a
	}
	goto ae
bb:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bV)))
	eT = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	aP = eS
	ah = eT
	goto bc
bl:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aP
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = ah
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	goto bk
bd:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bW = e0
	goto be
bf:
	e2 = m.G0
	bX = e2 - 16
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = ah
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5127(m, aP, ah)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bl
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cl, cm, cn, co, cp, g, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, C, U, V, bz, bA, W, bB, X, Y, bC, Z int32
	var aa, ab, ay, cE, cF, cG, cH, cI, cJ, cK, x, cL, cM, bD, bE, bF int32
	var y, o, D, ac, cN, a2, bG, bH, l, bI, j, k, e, bJ, bK, h int32
	var a3, a4, a5, n, bL, cO, bM, bN, az, p, c, cP, cQ, cR, bO, cS int32
	var cT, aA, aB, d, ad, cU, bP, cV, cW, ae, cX, a6, bQ, a7, bR, E int32
	var z, af, cY, cZ, bS, c0, bT, bU, a8, aC, c1, A, ag, q, B, c2 int32
	var bV, c3, c4, bW, c5, bX, ah, c6, bY, bZ, c7, aD, a9, c8, c9, da int32
	var ba, b0, ai, bb, bc, db, b1, dc, dd, bd, b2, be, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, r, s, F, t, u, v, w, de, cb, aE, cc, bf int32
	var bg, bh, df, aj, bi, aF, cd, aG, aH, aI, aJ, aK, aL, aM, aN, dg int32
	var ak, dh, di, dj, dk, dl, dm, bj, dn, do, dp, aO, bk, bl, dq, dr int32
	var ds, dt, du, dv, dw, dx, ce, cf, cg, dy, dz, ch, dA, dB, dC, dD int32
	var dE, dF, dG, bm, dH, dI, dJ, ci, dK, aP, dL, cj, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, dM, ck, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, dN, dO, aQ, dP, dQ, dR, aR, ax, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, dS, dT, by, dU, dV, dW, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, dX, dY, dZ, d0, d1, d2 int32
	var i, d3, d4, d5 int32
	f = 0
	cl = m.G1
	if cl == 2 {
		goto f
	}
	C = l0
	U = f
	V = f
	bz = f
	bA = f
	W = f
	bB = f
	X = f
	Y = f
	bC = f
	Z = f
	aa = f
	ab = f
	ay = f
g:
	cE = m.G1
	if cE == 2 {
		goto h
	}
	x = f
i:
	cL = m.G1
	if cL == 0 {
		goto j
	}
	y = bz
	o = bA
	D = bB
	ac = bC
k:
	cN = m.G1
	if cN == 0 {
		goto l
	}
	bH = y
	l = D
	bI = Z
	j = ab
	k = ay
m:
	e = C
	bJ = U
	bK = V
	h = bH
	a3 = W
	a4 = X
	a5 = Y
	n = bI
	bL = aa
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = m.G1
	if cO == 0 {
		goto o
	}
	az = bJ
	p = bK
	c = bL
p:
	cP = m.G1
	if cP == 0 {
		goto q
	}
	aA = az
	aB = a3
	d = a4
	ad = a5
r:
	cU = m.G1
	bP = 0
	if base.B2i32(cU == bP)|base.B2i32(x == bP) != 0 {
		goto s
	}
	ae = aA
t:
	cX = m.G1
	if cX == 0 {
		goto u
	}
	E = ae
	z = aB
	af = ad
v:
	cY = m.G1
	if cY == 0 {
		goto w
	}
	A = E
	ag = p
	q = z
	B = af
x:
	c2 = m.G1
	if q != 0 {
		goto y
	}
	bV = 1
z:
	if bV != 0 {
		goto A
	}
	ah = ag
B:
	c6 = m.G1
	if c6 == 0 {
		goto C
	}
	aD = e
	a9 = ah
D:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(x == 2) != 0 {
		goto E
	}
F:
	da = m.G1
	if da == 0 {
		goto G
	}
	ba = aD
	b0 = A
	ai = a9
	bb = q
	bc = B
H:
	db = m.G1
	if db == 0 {
		goto I
	}
	b7 = b0
	b8 = ai
	b9 = d
	ca = c
J:
	r = ba
	s = b7
	F = b8
	t = bb
	u = b9
	v = bc
	w = ca
b:
	de = m.G1
	if de == 0 {
		goto K
	}
	bf = F
	bg = h
	bh = n
L:
	df = m.G1
	if df == 0 {
		al = r
		am = s
		an = bf
		ao = bg
		ap = t
		aq = l
		ar = u
		as = v
		at = bh
		au = w
		av = j
		aw = k
		goto c
	}
	aj = r
	bi = s
	aF = bf
	cd = bg
	aG = t
	aH = l
	aI = u
	aJ = v
	aK = bh
	aL = w
	aM = j
	aN = k
M:
	dg = m.G1
	if dg != 0 {
		goto N
	}
	ak = o + 16
O:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(x == 3) != 0 {
		goto P
	}
	aP = bi
Q:
	dL = m.G1
	if aP != 0 {
		goto R
	}
	cj = 1
S:
	if cj == 0 {
		aR = aj
		ax = aP
		aS = aF
		aT = ak
		aU = aG
		aV = aH
		aW = aI
		aX = aJ
		aY = aK
		aZ = aL
		a0 = aM
		a1 = aN
		goto d
	}
	al = aj
	am = aP
	an = aF
	ao = ak
	ap = aG
	aq = aH
	ar = aI
	as = aJ
	at = aK
	au = aL
	av = aM
	aw = aN
c:
	dM = m.G1
	if dM == 0 {
		goto T
	}
	ck = al
	bn = am
	bo = an
	bp = ao
	bq = ap
	br = aq
	bs = ar
	bt = as
	bu = at
	bv = au
	bw = av
	bx = aw
U:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	aQ = ck
W:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(x == 4) != 0 {
		goto X
	}
Y:
	dR = m.G1
	if dR == 0 {
		goto Z
	}
	aR = aQ
	ax = bn
	aS = bo
	aT = bp
	aU = bq
	aV = br
	aW = bs
	aX = bt
	aY = bu
	aZ = bv
	a0 = bw
	a1 = bx
d:
	dS = m.G1
	if dS == 0 {
		goto aa
	}
	by = aR
ab:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(x == 5) != 0 {
		goto ac
	}
ad:
	dW = m.G1
	if dW == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 56
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+48))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+52))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = cq
	U = cD
	V = cs
	bz = cr
	bA = ct
	W = cu
	bB = cv
	X = cw
	Y = cx
	bC = cy
	Z = cz
	aa = cA
	ab = cB
	ay = cC
	goto g
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = T
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = S
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 56
	m.StepsLeft = b
	return 0
h:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	x = cK
	goto i
j:
	cM = m.G0
	bD = cM - 16
	m.G0 = bD
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	y = bF
	o = bE
	D = bF & 32768
	ac = bD
	goto k
l:
	if D != 0 {
		aj = C
		bi = U
		aF = V
		cd = y
		aG = W
		aH = D
		aI = X
		aJ = Y
		aK = Z
		aL = aa
		aM = ab
		aN = ay
		goto M
	}
	if y&983040 == 0 {
		al = C
		am = U
		an = V
		ao = y
		ap = W
		aq = D
		ar = X
		as = Y
		at = Z
		au = aa
		av = ab
		aw = ay
		goto c
	}
	a2 = int32(uint32(y)>>20) & 15
	if a2 == 0 {
		al = C
		am = U
		an = V
		ao = y
		ap = W
		aq = D
		ar = X
		as = Y
		at = Z
		au = aa
		av = ab
		aw = a2
		goto c
	}
	bG = o + 20
	bH = bG
	l = bG
	bI = 0
	j = o + 16
	k = a2
	goto m
o:
	bM = n + j
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	az = base.B2i32(bN == 0)
	p = bM
	c = bN
	goto p
q:
	if az != 0 {
		r = e
		s = az
		F = p
		t = a3
		u = a4
		v = a5
		w = c
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	cR = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bO = 4
	cS = *(*int32)(unsafe.Add(a, uint32(e+bO)))
	cT = *(*int32)(unsafe.Add(a, uint32(h+bO)))
	aA = cT
	aB = cR
	d = cQ
	ad = cS
	goto r
s:
	m.StepsLeft = b - 1
	cV = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, aA, aB)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		G = e
		H = aA
		I = p
		J = h
		K = aB
		L = l
		N = d
		O = ad
		P = n
		Q = c
		R = j
		S = k
		T = 0
		goto a
	}
	ae = cV
	goto t
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a6&32768 != 0 {
		ck = e
		bn = ae
		bo = p
		bp = h
		bq = a6
		br = l
		bs = d
		bt = ad
		bu = n
		bv = c
		bw = j
		bx = k
		goto U
	}
	bQ = 1
	if ae == bQ {
		goto af
	}
	a7 = 3
ag:
	if ae == 2 {
		goto ah
	}
	bR = a7
ai:
	E = bR - 1
	z = a6
	af = a7
	goto v
af:
	a7 = bQ
	goto ag
ah:
	bR = 2
	goto ai
w:
	switch E - 1 {
	case 0:
		ba = e
		b0 = E
		ai = p
		bb = z
		bc = af
		goto H
	case 1:
	default:
		al = e
		am = E
		an = p
		ao = h
		ap = z
		aq = l
		ar = d
		as = af
		at = n
		au = c
		av = j
		aw = k
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cZ == 10 {
		r = e
		s = E
		F = p
		t = z
		u = d
		v = af
		w = c
		goto b
	}
	bS = 2
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	bT = c0 ^ c*16843009
	bU = 2139062143
	a8 = bT&bU + bU
	aC = int32(uint32(base.I32_ctz((bT|a8^-1)&-2139062144)) >> 3)
	if uint32(int32(uint32(z)>>20)&15) <= uint32(aC) {
		aR = e
		ax = bS
		aS = aC
		aT = h
		aU = z
		aV = l
		aW = d
		aX = a8
		aY = n
		aZ = c
		a0 = j
		a1 = k
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l+aC<<3)))
	A = bS
	ag = aC
	q = base.B2i32(d == c1)
	B = a8
	goto x
y:
	bV = c2
	goto z
A:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(x == 1) != 0 {
		goto aj
	}
	bX = ag
ak:
	ah = bX
	goto B
aj:
	m.StepsLeft = b - 1
	c4 = Fn6024(m, o, c, d, ag)
	a = m.M
	b = m.StepsLeft
	bW = 1
	c5 = m.G1
	if c5 == bW {
		G = e
		H = A
		I = ag
		J = h
		K = q
		L = l
		N = d
		O = B
		P = n
		Q = c
		R = j
		S = k
		T = bW
		goto a
	}
	bX = c4
	goto ak
C:
	switch ah - 4 {
	case 0:
		aR = e
		ax = A
		aS = ah
		aT = h
		aU = q
		aV = l
		aW = d
		aX = B
		aY = n
		aZ = c
		a0 = j
		a1 = k
		goto d
	case 1:
	default:
		r = e
		s = A
		F = ah
		t = q
		u = d
		v = B
		w = c
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bZ = base.B2i32(bY&128 == 0)
	if bY&128 == 0 {
		r = e
		s = A
		F = bZ
		t = q
		u = d
		v = B
		w = c
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[81]))
	aD = c7
	a9 = bZ
	goto D
E:
	m.StepsLeft = b - 1
	Fn5099(m, aD, 25232072, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		G = aD
		H = A
		I = a9
		J = h
		K = q
		L = l
		N = d
		O = B
		P = n
		Q = c
		R = j
		S = k
		T = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	dc = base.B2i32(b1 == 0)
	if b1 == 0 {
		r = ba
		s = dc
		F = ai
		t = bb
		u = d
		v = bc
		w = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 10
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(dd)
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	b2 = 16
	be = int32(uint32(bd)>>(uint(b2)%32))&15 - 1
	b3 = bd & -983041
	b4 = be<<(uint(b2)%32) | b3
	b5 = bd & -16711681
	if be != 0 {
		goto al
	}
	b6 = b5
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	b7 = b5
	b8 = be
	b9 = b3
	ca = b4
	goto J
al:
	b6 = b4
	goto am
K:
	cb = h + 8
	aE = n + 1
	cc = base.B2i32(k != aE)
	if k != aE {
		e = r
		bJ = s
		bK = cc
		h = cb
		a3 = t
		a4 = u
		a5 = v
		n = aE
		bL = w
		goto n
	}
	bf = cc
	bg = cb
	bh = aE
	goto L
N:
	ak = cd
	goto O
P:
	di = m.G1
	if di == 2 {
		goto an
	}
	aO = ak
	bk = 2941
	bl = aj
ao:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto ap
	}
	ce = 0
aq:
	if base.B2i32(dq == 0)|base.B2i32(ce == 0) != 0 {
		goto ar
	}
	ch = aO
as:
	dA = m.G1
	if dA == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dK = m.G1
	if dK == 1 {
		G = aj
		H = bi
		I = aF
		J = ak
		K = aG
		L = aH
		N = aI
		O = aJ
		P = aK
		Q = aL
		R = aM
		S = aN
		T = 3
		goto a
	}
	aP = ci
	goto Q
an:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(bj)))
	do = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	aO = dn
	bk = do
	bl = dp
	goto ao
au:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = cf
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aO
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bl
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 12
	ci = 0
	goto e
ap:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	ce = dx
	goto aq
ar:
	cf = 0
	cg = 1
	m.StepsLeft = b - 1
	dy = Fn9484(m, aO, bk, cf, bl, cg)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == cg {
		goto au
	}
	ch = dy
	goto as
at:
	ci = ch
	goto e
R:
	cj = dL
	goto S
T:
	m.G0 = ac + 16
	m.StepsLeft = b
	return 2
V:
	dO = *(*int32)(unsafe.Add(a, _consts[81]))
	aQ = dO
	goto W
X:
	m.StepsLeft = b - 1
	Fn5099(m, aQ, 25232072, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		G = aQ
		H = bn
		I = bo
		J = bp
		K = bq
		L = br
		N = bs
		O = bt
		P = bu
		Q = bv
		R = bw
		S = bx
		T = 4
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax
	dT = *(*int32)(unsafe.Add(a, _consts[81]))
	by = dT
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5099(m, by, 25232032, ac)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		G = by
		H = ax
		I = aS
		J = aT
		K = aU
		L = aV
		N = aW
		O = aX
		P = aY
		Q = aZ
		R = a0
		S = a1
		T = 5
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, b0, b1, b2, b3, b4, g, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, ax, j, w, c, ay, az, ab, aY, aZ, d, e, cg, ch, ci int32
	var cj, ck, cl, cm, h, cn, a0, ac, ad, K, z, co, a1, aA, cp, cq int32
	var cr, cs, ct, a2, cu, cv, ae, a3, cw, cx, cy, cz, cA, cB, cC, a4 int32
	var cD, a5, B, a6, cE, cF, cG, a7, cH, cI, aB, cJ, a8, cK, cL, cM int32
	var cN, cO, cP, cQ, a9, cR, cS, cT, ba, cU, aC, cV, aD, cW, cX, cY int32
	var cZ, c0, bb, c1, c2, aE, aF, c3, c4, c5, c6, c7, c8, c9, aG, da int32
	var bc, db, dc, aH, dd, de, bd, df, af, dg, be, dh, di, bf, bg, bh int32
	var dj, dk, dl, dm, dn, do, bi, dp, dq, dr, bj, bk, ds, ag, dt, E int32
	var du, dv, dw, dx, dy, L, dz, dA, dB, dC, dD, x, aI, aJ, N, bl int32
	var dE, dF, dG, dH, dI, dJ, dK, aK, dL, F, dM, dN, bm, bn, bo, ah int32
	var ai, dO, aL, bp, dP, bq, dQ, dR, dS, br, dT, bs, dU, dV, aj, ak int32
	var dW, bt, dX, dY, bu, bv, bw, dZ, d0, d1, d2, d3, d4, O, d5, d6 int32
	var d7, bx, d8, al, d9, ea, k, eb, ec, ed, am, ee, ef, eg, an, eh int32
	var ei, ej, ek, C, el, ao, em, y, en, by, bz, eo, bA, bB, ap, aM int32
	var aq, A, ep, P, bC, aN, aO, aP, eq, er, es, bD, G, et, bE, eu int32
	var bF, ev, bG, l, f, D, ew, ex, bH, bI, aQ, Q, R, ey, ar, aR int32
	var aS, ez, eA, eB, aT, eC, bJ, eD, bK, S, eE, eF, bL, bM, bN, n int32
	var aU, aV, aW, aX, eG, eH, T, eI, bO, H, U, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, eJ, I, V, W, X, Y, Z, eK, eL, eM int32
	var as, aa, at, au, av, aw, eN, eO, eP, o, p, q, r, s, t, u int32
	var v, eQ, eR, eS, eT, eU, eV, i, eW, eX, eY int32
	var eZ, e0 int64
	_ = dV
	J = 0
	b0 = m.G1
	if b0 == 2 {
		goto m
	}
	ax = l0
	j = l1
	w = l2
	c = l3
	ay = l4
	az = l5
	ab = l6
	aY = J
	aZ = J
	d = J
	e = J
n:
	cg = m.G1
	if cg == 2 {
		goto o
	}
	h = J
p:
	cn = m.G1
	if cn == 0 {
		goto q
	}
	ad = ax
	K = aY
	z = aZ
r:
	co = m.G1
	a1 = 0
	if base.B2i32(co == a1)|base.B2i32(h == a1) != 0 {
		goto s
	}
	aC = ad
t:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	ag = aC
v:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	al = ag
x:
	d9 = m.G1
	if d9 == 0 {
		goto y
	}
	k = K
z:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	am = al
B:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 4) != 0 {
		goto C
	}
	an = am
D:
	eh = m.G1
	if eh == 0 {
		goto E
	}
F:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(h == 5) != 0 {
		goto G
	}
	C = w
H:
	el = m.G1
	if el != 0 {
		goto I
	}
	ao = base.B2i32(C == 0)
J:
	em = m.G1
	if em == 0 {
		goto K
	}
	ap = ao
	aM = j
	aq = k
	A = d
L:
	ep = m.G1
	if ep == 0 {
		goto M
	}
	aO = aM
	aP = e
N:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(h == 6) != 0 {
		goto O
	}
P:
	es = m.G1
	if es == 0 {
		goto Q
	}
	bD = aO
	G = aP
R:
	et = m.G1
	if et == 0 {
		goto S
	}
	l = ap
	f = bD
	D = aq
T:
	ew = m.G1
	if ew == 0 {
		goto U
	}
	aQ = D
	Q = A
	R = G
V:
	ey = m.G1
	if ey == 0 {
		goto W
	}
	aS = aQ
X:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 7) != 0 {
		goto Y
	}
Z:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
	aT = aS
ab:
	eC = m.G1
	if eC == 0 {
		goto ac
	}
	bM = l
	bN = f
ad:
	n = bM
	aU = bN
	aV = aT
	aW = Q
	aX = R
f:
	eG = m.G1
	if eG == 0 {
		goto ae
	}
	bR = n
	bS = aU
	bT = c
af:
	bU = bR
	bV = bS
	bW = bT
	bX = aV
	bY = aW
	bZ = aX
ag:
	eJ = m.G1
	if eJ == 0 {
		goto ah
	}
	I = bU
	V = bV
	W = bW
	X = bX
	Y = bY
	Z = bZ
c:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(h == 8) != 0 {
		goto ai
	}
aj:
	eM = m.G1
	if eM == 0 {
		goto ak
	}
	as = I
	aa = V
	at = W
	au = X
	av = Y
	aw = Z
d:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(h == 9) != 0 {
		goto al
	}
am:
	eP = m.G1
	if eP == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 44
	b4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = b5
	j = cf
	w = b6
	c = b7
	ay = b8
	az = b9
	ab = ca
	aY = cb
	aZ = cc
	d = cd
	e = ce
	goto n
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = v
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = u
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 44
	m.StepsLeft = b
	return 0
o:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	h = cm
	goto p
q:
	a0 = m.G0
	ac = a0 - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ax
	ad = ac + 12
	K = a0
	z = ac
	goto r
s:
	aA = 0
	cp = m.G1
	if cp == 2 {
		goto ao
	}
	ae = ad
	a3 = aA
ap:
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	a4 = aA
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	B = a3
	a6 = aA
at:
	cE = m.G1
	if cE == 0 {
		goto au
	}
av:
	cG = m.G1
	a7 = 0
	if base.B2i32(cG == a7)|base.B2i32(a4 == a7) != 0 {
		goto aw
	}
	aB = B
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
az:
	a8 = aB
aA:
	cK = m.G1
	if cK == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cU = m.G1
	if cU == 1 {
		o = ad
		p = j
		q = w
		r = c
		s = K
		t = d
		u = e
		v = 0
		goto a
	}
	aC = ba
	goto t
ao:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	cv = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ae = cu
	a3 = cv
	goto ap
aC:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ae
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = B
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	ba = 0
	goto g
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a4 = cC
	goto ar
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = a5
	a6 = base.B2i32(a5 == 0)
	goto at
au:
	if a6 != 0 {
		goto h
	}
	if B&3 != 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if cF&31 == 5 {
		a8 = B
		goto aA
	}
h:
	goto av
aw:
	m.StepsLeft = b - 1
	cH = Fn7699(m, B, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aC
	}
	aB = cH
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB
	goto az
aB:
	ba = a8
	goto g
u:
	aD = 0
	cW = m.G1
	if cW == 2 {
		goto aD
	}
	aE = aD
	aF = aD
aE:
	c3 = m.G1
	if c3 == 2 {
		goto aF
	}
	aG = aD
aG:
	da = m.G1
	bc = 0
	if base.B2i32(da == bc)|base.B2i32(aG == bc) != 0 {
		goto aH
	}
	aH = aF
aI:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(aG == 1) != 0 {
		goto aJ
	}
	af = aE
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = 1
	ds = m.G1
	if ds == bk {
		o = aC
		p = j
		q = w
		r = c
		s = K
		t = d
		u = e
		v = bk
		goto a
	}
	ag = bj
	goto v
aD:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	aE = c1
	aF = c2
	goto aE
j:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bh
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aE
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bg
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	bj = 0
	goto i
aF:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aG = c9
	goto aG
aH:
	m.StepsLeft = b - 1
	db = Fn8052(m)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bg = aF
		bh = 0
		goto j
	}
	aH = db
	goto aI
aJ:
	m.StepsLeft = b - 1
	de = Fn5675(m, 0, 16, 27873964)
	a = m.M
	b = m.StepsLeft
	bd = 1
	df = m.G1
	if df == bd {
		bg = aH
		bh = bd
		goto j
	}
	af = de
	goto aK
aL:
	be = af + 20
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if dh&1 != 0 {
		goto aM
	}
	di = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = di
aN:
	*(*int32)(unsafe.Add(a, uint32(bf))) = aH
	bj = af
	goto i
aM:
	bf = be
	goto aN
w:
	E = 0
	du = m.G1
	if du == 2 {
		goto aO
	}
	x = ag
	aI = E
	aJ = E
	N = E
	bl = E
aP:
	dE = m.G1
	if dE == 2 {
		goto aQ
	}
	aK = E
aR:
	dL = m.G1
	if dL != 0 {
		goto aS
	}
	F = base.B2i32(x == 0)
aT:
	dM = m.G1
	if dM == 0 {
		goto aU
	}
	bo = E
	ah = N
	ai = F
aV:
	dO = m.G1
	if dO == 0 {
		goto aW
	}
aX:
	dP = m.G1
	bq = 0
	if base.B2i32(dP == bq)|base.B2i32(aK == bq) != 0 {
		goto aY
	}
aZ:
	dR = m.G1
	if dR == 0 {
		goto a0
	}
a1:
	dS = m.G1
	if dS == 0 {
		goto a2
	}
	aj = ah
	ak = ai
e:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aK == 1) != 0 {
		goto a3
	}
a4:
	dY = m.G1
	if dY == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d8 = m.G1
	if d8 == 1 {
		o = ag
		p = j
		q = w
		r = c
		s = K
		t = d
		u = e
		v = 2
		goto a
	}
	al = bx
	goto x
aO:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(L)))
	dA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(L)+16))
	x = dz
	aI = dA
	aJ = dB
	N = dD
	bl = dC
	goto aP
l:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bw
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bu
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	bx = 0
	goto k
aQ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aK = dK
	goto aR
aS:
	F = bl
	goto aT
aU:
	if F != 0 {
		aj = N
		ak = F
		goto e
	}
	if x&3 != 0 {
		aj = N
		ak = F
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(x)))
	if dN&31 != 12 {
		aj = N
		ak = F
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bn = bm & -2
	bo = bn
	ah = bm
	ai = bn
	goto aV
aW:
	aL = bo
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 27873964 {
		goto a1
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aL+52)))
	if bp != 0 {
		aL = bp
		goto a6
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5139(m, ai, 27873964)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bu = ah
		bv = ai
		bw = 0
		goto l
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	br = x + 20
	if ah&1 != 0 {
		goto a7
	}
	dT = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dT
a8:
	dU = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.StepsLeft = b - 1
	dV = Fn8053(m, dU, aI, aJ)
	a = m.M
	b = m.StepsLeft
	bx = x
	goto k
a7:
	bs = br
	goto a8
a3:
	m.StepsLeft = b - 1
	Fn5140(m, x, 25217600)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dX = m.G1
	if dX == bt {
		bu = aj
		bv = ak
		bw = bt
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ea = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = ea
	goto z
A:
	m.StepsLeft = b - 1
	ec = Fn9182(m, al, j, k, w)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		o = al
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 3
		goto a
	}
	am = ec
	goto B
C:
	m.StepsLeft = b - 1
	ef = Fn6274(m, am)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		o = am
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 4
		goto a
	}
	an = ef
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(z))) = 8589934594
	goto F
G:
	m.StepsLeft = b - 1
	ej = Fn6275(m, an, 2, c, z)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		o = an
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 5
		goto a
	}
	C = ej
	goto H
I:
	ao = an
	goto J
K:
	if ao != 0 {
		bU = ao
		bV = j
		bW = c
		bX = k
		bY = d
		bZ = e
		goto ag
	}
	y = *(*int32)(unsafe.Add(a, uint32(z)))
	en = base.B2i32(y == 0)
	if y == 0 {
		I = y
		V = en
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	by = y & 3
	if by != 0 {
		I = y
		V = by
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	eo = base.B2i32(bz&31 != 12)
	if bz&31 != 12 {
		I = y
		V = eo
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bB = bA & -2
	ap = y
	aM = bB
	aq = bA
	A = bB
	goto L
M:
	P = aM
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = base.B2i32(P == 27761820)
	if P == 27761820 {
		bD = P
		G = bC
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if aN != 0 {
		P = aN
		goto a9
	}
	aO = aN
	aP = bC
	goto N
O:
	m.StepsLeft = b - 1
	Fn5139(m, A, 27761820)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		o = ap
		p = aO
		q = C
		r = c
		s = aq
		t = A
		u = aP
		v = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bE = ap + 20
	if aq&1 != 0 {
		goto ba
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = eu
bb:
	ev = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = ev
	f = bG
	D = base.B2i32(bG == 2)
	goto T
ba:
	bF = bE
	goto bb
U:
	if D != 0 {
		n = l
		aU = f
		aV = D
		aW = A
		aX = G
		goto f
	}
	if f == 0 {
		as = l
		aa = f
		at = c
		au = D
		av = A
		aw = G
		goto d
	}
	if f&3 != 0 {
		as = l
		aa = f
		at = c
		au = D
		av = A
		aw = G
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if ex&31 != 12 {
		as = l
		aa = f
		at = c
		au = D
		av = A
		aw = G
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bI = bH & -2
	aQ = bI
	Q = bH
	R = bI
	goto V
W:
	ar = aQ
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 27761820 {
		aT = ar
		goto ab
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ar+52)))
	if aR != 0 {
		ar = aR
		goto bc
	}
	aS = aR
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5139(m, R, 27761820)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		o = l
		p = f
		q = C
		r = c
		s = aS
		t = Q
		u = R
		v = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bJ = f + 20
	if Q&1 != 0 {
		goto bd
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = eD
be:
	S = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if eE&32512 != 2816 {
		n = l
		aU = S
		aV = aT
		aW = Q
		aX = R
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if eF == l {
		goto bf
	}
	bL = l
bg:
	bM = bL
	bN = S
	goto ad
bd:
	bK = bJ
	goto be
bf:
	bL = S
	goto bg
ae:
	if ay == 0 {
		H = n
		U = c
		goto b
	}
	if c != az {
		H = n
		U = c
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	if eH&32512 != 2816 {
		H = n
		U = c
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if T == 0 {
		H = n
		U = T
		goto b
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if eI&127 != 0 {
		goto bh
	}
	bO = T
bi:
	H = bO
	U = T
b:
	bP = H + 12
	eZ = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = eZ
	bQ = H + 4
	e0 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = e0
	bR = bQ
	bS = bP
	bT = U
	goto af
bh:
	bO = n
	goto bi
ah:
	m.G0 = z + 16
	m.StepsLeft = b
	return C
ai:
	m.StepsLeft = b - 1
	Fn5140(m, I, 25275702)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		o = I
		p = V
		q = C
		r = W
		s = X
		t = Y
		u = Z
		v = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn5140(m, aa, 25275702)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		o = as
		p = aa
		q = C
		r = at
		s = au
		t = av
		u = aw
		v = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cj, ck, cl, cm, cn, u, co, cp, cq, cr, cs, ct, bi, av, aw int32
	var q, f, e, cu, cv, cw, cx, cy, cz, cA, g, cB, cC, P, c, Q int32
	var cD, bj, ax, cE, cF, cG, cH, cI, bk, cJ, cK, R, bl, cL, cM, cN int32
	var cO, cP, cQ, cR, bm, cS, bn, r, bo, cT, cU, cV, bp, cW, cX, ay int32
	var cY, bq, cZ, c0, c1, c2, c3, c4, c5, br, c6, c7, c8, bs, c9, bt int32
	var da, db, bu, az, bv, dc, aA, dd, S, T, de, bw, df, dg, U, bx int32
	var dh, by, V, W, di, bz, X, dj, dk, dl, dm, dn, v, do, dp, dq int32
	var dr, ds, dt, C, aB, aC, aD, aE, aF, du, dv, dw, dx, dy, dz, dA int32
	var Y, dB, bA, bB, dC, dD, s, dE, bC, dF, dG, bD, Z, dH, bE, dI int32
	var dJ, dK, dL, aG, dM, dN, dO, dP, aH, aI, aJ, aK, dQ, dR, dS, dT int32
	var dU, dV, w, dW, dX, dY, bF, bG, dZ, aa, d0, bH, d1, d2, d, d3 int32
	var t, d4, bI, d5, ab, d6, d7, d8, d9, ea, aL, eb, ec, ed, ac, aM int32
	var bJ, ee, ef, eg, eh, ei, ej, ek, bK, el, em, aN, en, bL, bM, eo int32
	var ep, bN, eq, er, es, et, eu, ev, ew, aO, ex, ey, ez, bO, eA, aP int32
	var eB, ad, eC, aQ, aR, ae, af, eD, bP, eE, eF, eG, D, bQ, bR, p int32
	var aS, eH, eI, eJ, ag, eK, eL, eM, E, eN, eO, eP, F, eQ, G, eR int32
	var ah, eS, eT, bS, aT, bT, eU, eV, ai, aj, ak, eW, H, eX, eY, eZ int32
	var e0, e1, x, e2, e3, e4, e5, e6, e7, al, am, an, bU, aU, bV, e8 int32
	var e9, fa, fb, fc, fd, fe, aV, ff, fg, bW, bX, ao, fh, bY, fi, fj int32
	var I, fk, fl, bZ, b0, fm, fn, b1, fo, ap, fp, fq, fr, fs, ft, b2 int32
	var fu, fv, b3, b4, fw, fx, fy, fz, fA, fB, y, fC, fD, fE, fF, fG int32
	var aq, ar, as, fH, fI, fJ, b5, fK, b6, b7, b8, aW, b9, ca, fL, aX int32
	var aY, aZ, a0, a1, fM, fN, at, fO, fP, fQ, J, z, K, L, N, O int32
	var fR, fS, fT, cb, a2, a3, a4, a5, a6, fU, fV, au, fW, fX, fY, a7 int32
	var a8, a9, ba, bb, bc, fZ, bd, f0, f1, f2, f3, f4, cc, f5, f6, cd int32
	var ce, f7, f8, f9, ga, gb, gc, gd, cf, ge, gf, be, cg, bf, bg, gg int32
	var ch, gh, gi, gj, gk, gl, gm, gn, gp, ci, gq, gr, gs, gt, gu, gv int32
	var bh, gw, gx, gy, h, i, j, k, l, n, o, gz, gA, gB, gC, gD int32
	var gE, A, gF, gG, gH int32
	B = 0
	cj = m.G1
	if cj == 2 {
		goto n
	}
	bi = l0
	av = l1
	aw = B
	q = B
	f = B
	e = B
o:
	cu = m.G1
	if cu == 2 {
		goto p
	}
	g = B
q:
	cB = m.G1
	if cB == 0 {
		goto r
	}
	c = bi
	Q = av
s:
	cD = m.G1
	bj = 0
	if base.B2i32(cD == bj)|base.B2i32(g == bj) != 0 {
		goto t
	}
	bt = Q
u:
	da = m.G1
	if da == 0 {
		goto v
	}
	S = bt
	T = aw
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	V = S
	W = T
y:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	aa = V
A:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	d = aa
C:
	d3 = m.G1
	if d3 == 0 {
		goto D
	}
	t = W
E:
	d4 = m.G1
	if t != 0 {
		goto F
	}
	bI = 1
G:
	if bI != 0 {
		goto H
	}
	ad = q
I:
	eC = m.G1
	if eC == 0 {
		goto J
	}
	ae = t
	af = ad
K:
	eD = m.G1
	if ae != 0 {
		goto L
	}
	bP = 1
M:
	if bP != 0 {
		goto N
	}
O:
	eG = m.G1
	if eG == 0 {
		goto P
	}
	p = ae
	aS = af
Q:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	ag = aS
S:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
	E = ag
U:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 7) != 0 {
		goto V
	}
	F = d
W:
	eQ = m.G1
	if eQ != 0 {
		goto X
	}
	G = base.B2i32(F == 0)
Y:
	eR = m.G1
	if eR == 0 {
		goto Z
	}
	ai = F
	aj = G
	ak = e
aa:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 8) != 0 {
		goto ab
	}
ac:
	fG = m.G1
	if fG == 0 {
		goto ad
	}
ae:
	aq = ai
	ar = aj
	as = ak
e:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 9) != 0 {
		goto af
	}
ag:
	fJ = m.G1
	if fJ == 0 {
		goto ah
	}
	b6 = aq
ai:
	b7 = b6
	b8 = p
	aW = E
	b9 = ar
	ca = as
aj:
	fL = m.G1
	if fL == 0 {
		goto ak
	}
	aX = b7
	aY = b8
	aZ = aW
	a0 = b9
	a1 = ca
al:
	fM = m.G1
	if fM == 0 {
		goto am
	}
	at = c
an:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 10) != 0 {
		goto ao
	}
ap:
	fQ = m.G1
	if fQ == 0 {
		goto aq
	}
	J = at
	z = aX
	K = aY
	L = aZ
	N = a0
	O = a1
b:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(g == 11) != 0 {
		goto ar
	}
as:
	fT = m.G1
	if fT == 0 {
		goto at
	}
	cb = J
	a2 = z
	a3 = K
	a4 = L
	a5 = N
	a6 = O
au:
	fU = m.G1
	if fU == 0 {
		goto av
	}
	au = cb
aw:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(g == 12) != 0 {
		goto ax
	}
ay:
	fY = m.G1
	if fY == 0 {
		goto az
	}
	a7 = au
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
aA:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(g == 13) != 0 {
		goto aB
	}
aC:
	gu = m.G1
	if gu == 0 {
		goto aD
	}
	bh = a7
aE:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(g == 14) != 0 {
		goto aF
	}
aG:
	gy = m.G1
	if gy == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 24
	cn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = co
	av = ct
	aw = cp
	q = cq
	f = cr
	e = cs
	goto o
a:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = o
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 24
	m.StepsLeft = b
	return 0
p:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	g = cA
	goto q
r:
	cC = m.G0
	P = cC - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = av
	c = P
	Q = P + 8
	goto s
t:
	ax = 0
	cE = m.G1
	if cE == 2 {
		goto aI
	}
	R = Q
	bl = ax
aJ:
	cL = m.G1
	if cL == 2 {
		goto aK
	}
	bm = ax
aL:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
	r = bl
	bo = ax
aN:
	cT = m.G1
	if cT == 0 {
		goto aO
	}
aP:
	cV = m.G1
	bp = 0
	if base.B2i32(cV == bp)|base.B2i32(bm == bp) != 0 {
		goto aQ
	}
	ay = r
aR:
	cY = m.G1
	if cY == 0 {
		goto aS
	}
aT:
	bq = ay
aU:
	cZ = m.G1
	if cZ == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c9 = m.G1
	if c9 == 1 {
		h = c
		i = Q
		j = aw
		k = q
		l = f
		n = e
		o = 0
		goto a
	}
	bt = bs
	goto u
aI:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	cK = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	R = cJ
	bl = cK
	goto aJ
aW:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(br))) = R
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = r
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	bs = 0
	goto f
aK:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	bm = cR
	goto aL
aM:
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	r = bn
	bo = base.B2i32(bn == 0)
	goto aN
aO:
	if bo != 0 {
		goto g
	}
	if r&3 != 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	if cU&31 == 5 {
		bq = r
		goto aU
	}
g:
	goto aP
aQ:
	m.StepsLeft = b - 1
	cW = Fn7699(m, r, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aW
	}
	ay = cW
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(R))) = ay
	goto aT
aV:
	bs = bq
	goto f
v:
	db = m.G0
	bu = 16
	az = db - bu
	m.G0 = az
	m.StepsLeft = b - 1
	bv = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bv
	dc = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	*(*int32)(unsafe.Add(a, uint32(dc+144))) = 2
	m.G0 = az + bu
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	dd = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	S = aA
	T = base.B2i32(dd != 1)
	goto w
x:
	if T == 0 {
		goto aX
	}
	by = T
aY:
	V = c + 12
	W = by
	goto y
aX:
	bw = S + 16
	df = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if df&32 != 0 {
		goto aZ
	}
	U = bw
a0:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	dh = base.B2i32(bx == 45)
	if bx == 45 {
		aX = dh
		aY = U
		aZ = q
		a0 = f
		a1 = e
		goto al
	}
	by = U
	goto aY
aZ:
	dg = *(*int32)(unsafe.Add(a, uint32(bw)))
	U = dg
	goto a0
z:
	bz = 1
	X = 0
	dj = m.G1
	if dj == 2 {
		goto a1
	}
	C = bz
	aB = V
	aC = bz
	aD = X
	aE = X
	aF = X
a2:
	du = m.G1
	if du == 2 {
		goto a3
	}
	Y = X
a4:
	dB = m.G1
	bA = 0
	if base.B2i32(dB == bA)|base.B2i32(Y == bA) != 0 {
		goto a5
	}
	s = aF
a6:
	dE = m.G1
	if dE == 0 {
		goto a7
	}
	Z = aE
a8:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(Y == 1) != 0 {
		goto a9
	}
ba:
	dJ = m.G1
	if dJ == 0 {
		goto bb
	}
	aG = C
bc:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(Y == 2) != 0 {
		goto bd
	}
be:
	dO = m.G1
	if dO == 0 {
		goto bf
	}
h:
	dP = m.G1
	if dP == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bG = 1
	dZ = m.G1
	if dZ == bG {
		h = c
		i = V
		j = W
		k = q
		l = f
		n = e
		o = bG
		goto a
	}
	aa = bF
	goto A
a1:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 24
	dn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	C = do
	aB = dt
	aC = dp
	aD = dq
	aE = dr
	aF = ds
	goto a2
c:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aK
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aJ
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 24
	bF = 0
	goto i
a3:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	Y = dA
	goto a4
a5:
	bB = 0
	m.StepsLeft = b - 1
	dC = Fn5675(m, bB, 96, 27867932)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aH = C
		aI = aE
		aJ = aF
		aK = bB
		goto c
	}
	s = dC
	goto a6
a7:
	bC = s + 20
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if dF&1 != 0 {
		goto bh
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dG
bi:
	Z = bD
	goto a8
bh:
	bD = bC
	goto bi
a9:
	m.StepsLeft = b - 1
	Fn8284(m, C, aB, aC, s)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dI = m.G1
	if dI == bE {
		aH = C
		aI = Z
		aJ = s
		aK = bE
		goto c
	}
	goto ba
bb:
	if aD != 0 {
		goto h
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(Z+33))))
	if dK&32 == 0 {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, _consts[23]))
	aG = dL
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5099(m, aG, 25286908, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aH = aG
		aI = Z
		aJ = s
		aK = 2
		goto c
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	bF = s
	goto i
B:
	bH = 1
	m.StepsLeft = b - 1
	d1 = Fn6404(m, aa, 25221458, bH, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bH {
		h = c
		i = aa
		j = W
		k = q
		l = f
		n = e
		o = 2
		goto a
	}
	d = d1
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	t = base.B2i32(d != 2)
	goto E
F:
	bI = d4
	goto G
H:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 3) != 0 {
		goto bj
	}
	aP = q
bk:
	eB = m.G1
	if eB == 0 {
		b7 = d
		b8 = t
		aW = aP
		b9 = f
		ca = e
		goto aj
	}
	ad = aP
	goto I
bj:
	ab = 0
	d6 = m.G1
	if d6 == 2 {
		goto bl
	}
	ac = ab
	aM = ab
	bJ = ab
bm:
	ee = m.G1
	if ee == 2 {
		goto bn
	}
	bK = ab
bo:
	el = m.G1
	if el == 0 {
		goto bp
	}
	aN = bJ
bq:
	en = m.G1
	bL = 0
	if base.B2i32(en == bL)|base.B2i32(bK == bL) != 0 {
		goto br
	}
	bN = ac
bs:
	eq = m.G1
	if eq == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eA = m.G1
	if eA == 1 {
		h = c
		i = d
		j = t
		k = q
		l = f
		n = e
		o = 3
		goto a
	}
	aP = bO
	goto bk
bl:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 12
	ea = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(aL)))
	ec = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ac = eb
	aM = ec
	bJ = ed
	goto bm
bu:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bM
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ac
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 12
	bO = 0
	goto j
bn:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bK = ek
	goto bo
bp:
	em = *(*int32)(unsafe.Add(a, _consts[22]))
	aN = em
	goto bq
br:
	bM = 0
	m.StepsLeft = b - 1
	eo = Fn9585(m, aN, ac, aM, bM)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bu
	}
	bN = eo
	goto bs
bt:
	bO = bN
	goto j
J:
	if d == 0 {
		J = c
		z = d
		K = t
		L = ad
		N = f
		O = e
		goto b
	}
	if d&3 != 0 {
		J = c
		z = d
		K = t
		L = ad
		N = f
		O = e
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = aQ & 2048
	if aR != 0 {
		J = c
		z = d
		K = aQ
		L = aR
		N = f
		O = e
		goto b
	}
	ae = base.B2i32(aQ&16415 != 16389)
	af = aR
	goto K
L:
	bP = eD
	goto M
N:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(g == 4) != 0 {
		goto bv
	}
bw:
	goto O
bv:
	m.StepsLeft = b - 1
	Fn9598(m, d)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		h = c
		i = d
		j = ae
		k = af
		l = f
		n = e
		o = 4
		goto a
	}
	goto bw
P:
	D = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if D == 0 {
		cb = c
		a2 = d
		a3 = D
		a4 = af
		a5 = f
		a6 = e
		goto au
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bR = base.B2i32(bQ < 0)
	if bQ < 0 {
		a7 = c
		a8 = d
		a9 = D
		ba = bR
		bb = f
		bc = e
		goto aA
	}
	p = D
	aS = bR
	goto Q
R:
	m.StepsLeft = b - 1
	eI = Fn6583(m, p)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		h = c
		i = d
		j = p
		k = aS
		l = f
		n = e
		o = 5
		goto a
	}
	ag = eI
	goto S
T:
	m.StepsLeft = b - 1
	eL = Fn6368(m, p, ag, 2)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		h = c
		i = d
		j = p
		k = ag
		l = f
		n = e
		o = 6
		goto a
	}
	E = eL
	goto U
V:
	m.StepsLeft = b - 1
	eO = Fn6385(m, d)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		h = c
		i = d
		j = p
		k = E
		l = f
		n = e
		o = 7
		goto a
	}
	F = eO
	goto W
X:
	G = f
	goto Y
Z:
	if G != 0 {
		aq = F
		ar = G
		as = e
		goto e
	}
	ah = F + 16
	eS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eS == 0 {
		aq = ah
		ar = G
		as = e
		goto e
	}
	eT = m.G0
	bS = 16
	aT = eT - bS
	m.G0 = aT
	m.StepsLeft = b - 1
	bT = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bT
	eU = *(*int32)(unsafe.Add(a, uint32(bT+28)))
	*(*int32)(unsafe.Add(a, uint32(eU+144))) = 2
	m.G0 = aT + bS
	eV = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = ah
	aj = eV
	ak = c + 12
	goto aa
ab:
	H = 0
	eX = m.G1
	if eX == 2 {
		goto bx
	}
	al = aj
	am = ak
	an = H
	bU = H
	aU = H
	bV = H
by:
	e8 = m.G1
	if e8 == 2 {
		goto bz
	}
	aV = H
bA:
	ff = m.G1
	if ff == 0 {
		goto bB
	}
	bX = bU
	ao = bV
bC:
	fh = m.G1
	bY = 0
	if base.B2i32(fh == bY)|base.B2i32(aV == bY) != 0 {
		goto bD
	}
	I = an
bE:
	fk = m.G1
	fl = m.G1
	if fl != 0 {
		goto bF
	}
	bZ = base.B2i32(I == 2)
bG:
	if bZ != 0 {
		goto bH
	}
	b0 = 1
bI:
	if b0 == 0 {
		goto d
	}
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aV == 1) != 0 {
		goto bJ
	}
	ap = aU
bK:
	fp = m.G1
	if fp == 0 {
		goto bL
	}
d:
	fv = m.G1
	if fv == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fF = m.G1
	if fF == 1 {
		h = c
		i = ai
		j = p
		k = E
		l = aj
		n = ak
		o = 8
		goto a
	}
	goto ac
bx:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 24
	e1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	al = e2
	am = e7
	an = e3
	bU = e4
	aU = e6
	bV = e5
	goto by
l:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = b4
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aU
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	goto k
bz:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	aV = fe
	goto bA
bB:
	fg = m.G0
	bW = fg - 16
	m.G0 = bW
	bX = 0
	ao = bW
	goto bC
bD:
	m.StepsLeft = b - 1
	fi = Fn8268(m, al, an)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		b3 = an
		b4 = 0
		goto l
	}
	I = fi
	goto bE
bF:
	bZ = al
	goto bG
bH:
	b0 = fk
	goto bI
bJ:
	m.StepsLeft = b - 1
	fn = Fn5144(m, I, 27867868)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	fo = m.G1
	if fo == b1 {
		b3 = I
		b4 = b1
		goto l
	}
	ap = fn
	goto bK
bL:
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if am != 0 {
		goto bN
	}
bO:
	if fq == -1 {
		goto bP
	}
	m.StepsLeft = b - 1
	b2 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = b2
	fu = *(*int32)(unsafe.Add(a, uint32(b2+28)))
	*(*int32)(unsafe.Add(a, uint32(fu+144))) = I
	goto d
bN:
	fr = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	*(*int32)(unsafe.Add(a, uint32(am))) = fr
	goto bO
bP:
	fs = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	m.StepsLeft = b - 1
	ft = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ft))) = fs
	goto d
bM:
	m.G0 = ao + 16
	goto k
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6380(m, p)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = c
		i = aq
		j = p
		k = E
		l = ar
		n = as
		o = 9
		goto a
	}
	goto ag
ah:
	b5 = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	fK = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = fK
	goto ai
ak:
	m.G0 = c + 16
	m.StepsLeft = b
	return aW
am:
	fN = *(*int32)(unsafe.Add(a, _consts[82]))
	at = fN
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5099(m, at, 25267188, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		h = at
		i = aX
		j = aY
		k = aZ
		l = a0
		n = a1
		o = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn5243(m, z)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		h = J
		i = z
		j = K
		k = L
		l = N
		n = O
		o = 11
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	fV = *(*int32)(unsafe.Add(a, _consts[83]))
	au = fV
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5099(m, au, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		h = au
		i = a2
		j = a3
		k = a4
		l = a5
		n = a6
		o = 12
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bd = 0
	f0 = m.G1
	if f0 == 2 {
		goto bQ
	}
	cd = bd
	ce = bd
bR:
	f7 = m.G1
	if f7 == 2 {
		goto bS
	}
	cf = bd
bT:
	ge = m.G1
	if ge == 0 {
		goto bU
	}
	bf = cd
	bg = ce
bV:
	gg = m.G1
	ch = 0
	if base.B2i32(gg == ch)|base.B2i32(cf == ch) != 0 {
		goto bW
	}
bX:
	gi = m.G1
	if gi == 0 {
		goto bY
	}
m:
	gt = m.G1
	if gt == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = 13
		goto a
	}
	goto aC
bQ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = f6
	ce = f5
	goto bR
bZ:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bg
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = bf
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	goto m
bS:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cf = gd
	goto bT
bU:
	gf = m.G0
	be = gf - 16
	m.G0 = be
	m.StepsLeft = b - 1
	cg = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cg
	bf = cg
	bg = be
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn10226(m, bf)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bZ
	}
	goto bX
bY:
	m.G0 = bg + 16
	goto m
aD:
	gv = *(*int32)(unsafe.Add(a, _consts[83]))
	bh = gv
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5099(m, bh, 27762368, 0)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		h = bh
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = 14
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cf, cg, ch, ci, cj, t, ck, cl, cm, cn, co, cp, cq, cr, u int32
	var e, r, a9, ba, G, P, ax, cs, ct, cu, cv, cw, cx, cy, f, cz int32
	var cA, bb, ae, c, cB, cC, cD, bc, ay, bd, cE, cF, Q, af, cG, cH int32
	var be, az, cI, cJ, cK, cL, cM, bf, cN, cO, H, bg, cP, cQ, cR, cS int32
	var cT, cU, cV, aA, cW, bh, ag, bi, cX, ah, cY, bj, cZ, c0, aB, c1 int32
	var R, bk, c2, c3, aC, c4, c5, bl, c6, bm, c7, bn, bo, bp, c8, c9 int32
	var da, db, dc, dd, bq, de, df, dg, aD, dh, ai, di, br, d, s, dj int32
	var bs, aj, aE, dk, ak, S, dl, aF, aG, T, U, dm, bt, dn, do, dp int32
	var dq, dr, ds, dt, v, du, dv, dw, dx, dy, dz, dA, bu, dB, bv, dC int32
	var dD, dE, bw, dF, dG, bx, by, dH, dI, dJ, dK, dL, dM, bz, dN, dO int32
	var dP, dQ, dR, bA, bB, dS, al, dT, bC, dU, I, V, W, X, Y, dV int32
	var dW, dX, dY, dZ, d0, aH, d1, d2, d3, am, aI, aJ, d4, d5, d6, d7 int32
	var d8, d9, ea, aK, eb, bD, ec, ed, aL, ee, bE, ef, eg, bF, bG, eh int32
	var ei, ej, ek, el, em, aM, en, eo, ep, eq, er, J, bH, aN, an, Z int32
	var es, aO, ao, bI, et, ap, aP, aQ, eu, aR, ev, ew, ex, ey, ez, bJ int32
	var eA, eB, aq, bK, eC, eD, eE, eF, eG, eH, eI, bL, eJ, bM, B, bN int32
	var eK, eL, eM, bO, eN, eO, aS, eP, bP, eQ, eR, eS, eT, eU, eV, eW int32
	var bQ, eX, eY, eZ, bR, e0, bS, e1, e2, bT, C, aT, g, w, D, e3 int32
	var bU, bV, aU, e4, e5, e6, aV, e7, ar, aa, as, at, au, e8, bW, K int32
	var ab, x, y, h, e9, E, fa, fb, fc, bX, bY, aW, z, aX, fd, aY int32
	var L, fe, ff, ac, fg, bZ, fh, fi, fj, aZ, fk, b0, fl, av, fm, fn int32
	var fo, b1, fp, b2, b3, b4, b5, a0, a1, fq, ad, fr, fs, ft, a2, fu int32
	var fv, fw, fx, fy, N, fz, fA, fB, fC, fD, fE, a3, a4, a5, aw, b6 int32
	var b7, fF, fG, fH, fI, fJ, fK, fL, b8, fM, fN, a6, b9, a7, a8, fO int32
	var ca, fP, fQ, cb, fR, fS, fT, fU, fV, fW, fX, O, fY, fZ, f0, cc int32
	var f1, cd, ce, f2, i, j, k, l, n, o, p, q, f3, f4, f5, f6 int32
	var f7, f8, A, f9, ga, gb int32
	F = 0
	cf = m.G1
	if cf == 2 {
		goto o
	}
	u = l0
	e = l1
	r = l2
	a9 = F
	ba = F
	G = F
	P = F
	ax = F
p:
	cs = m.G1
	if cs == 2 {
		goto q
	}
	f = F
r:
	cz = m.G1
	if cz == 0 {
		goto s
	}
	ae = a9
	c = ba
t:
	cB = m.G1
	if cB == 0 {
		goto u
	}
	Q = ae
	af = ax
v:
	cG = m.G1
	if cG|Q == 0 {
		goto w
	}
	cH = m.G1
	be = 0
	if base.B2i32(cH == be)|base.B2i32(f == be) != 0 {
		goto x
	}
	ai = af
y:
	di = m.G1
	if di == 0 {
		goto z
	}
	d = u
	s = ai
f:
	dj = m.G1
	if dj == 0 {
		goto A
	}
	aG = Q
	T = G
	U = P
B:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	al = aG
D:
	dT = m.G1
	if dT == 0 {
		goto E
	}
	I = d
	V = al
	W = T
	X = U
	Y = s
b:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	er = m.G1
	if er == 0 {
		goto H
	}
	J = I
	bH = V
	aN = W
	an = X
	Z = Y
I:
	es = m.G1
	if es == 0 {
		goto J
	}
	ap = bH
	aP = aN
	aQ = an
K:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	bS = ap
M:
	e1 = m.G1
	if e1 == 0 {
		goto N
	}
	bT = aQ
O:
	C = J
	aT = bS
	g = aP
	w = bT
	D = Z
g:
	e3 = m.G1
	if e3 == 0 {
		goto P
	}
	aU = aT
Q:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	aV = aU
S:
	e7 = m.G1
	if e7 == 0 {
		K = C
		ab = aV
		x = g
		y = w
		h = D
		goto c
	}
	ar = C
	aa = aV
	as = g
	at = w
	au = D
d:
	e8 = m.G1
	if e8 == 0 {
		goto T
	}
	bW = aa
U:
	K = ar
	ab = bW
	x = as
	y = at
	h = au
c:
	e9 = m.G1
	if e9 == 0 {
		goto V
	}
	E = ab
W:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	fc = m.G1
	if fc == 0 {
		goto Z
	}
	aW = K
	z = e
	aX = r
aa:
	fd = m.G1
	if fd == 0 {
		goto ab
	}
	aY = aW
	L = aX
ac:
	fe = m.G1
	if fe == 0 {
		goto ad
	}
	ac = aY
ae:
	fg = m.G1
	if ac != 0 {
		goto af
	}
	bZ = 1
ag:
	if bZ != 0 {
		goto ah
	}
	b0 = ac
ai:
	fl = m.G1
	if fl != 0 {
		goto aj
	}
	av = c + 28
ak:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
	b1 = av
am:
	fp = m.G1
	if fp == 0 {
		goto an
	}
	b4 = b1
	b5 = L
ao:
	a0 = b4
	a1 = b5
ap:
	fq = m.G1
	if fq == 0 {
		goto aq
	}
	ad = a0
ar:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
at:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
	cd = ad
av:
	ce = cd
aw:
	f2 = m.G1
	if f2 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 32
	cj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	cl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(t)+16))
	co = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = ck
	e = cr
	r = cl
	a9 = cm
	ba = cn
	G = co
	P = cp
	ax = cq
	goto p
a:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = q
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = p
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 32
	m.StepsLeft = b
	return 0
q:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	f = cy
	goto r
s:
	cA = m.G0
	bb = cA - 32
	m.G0 = bb
	ae = base.B2i32(u <= 0)
	c = bb
	goto t
u:
	if ae != 0 {
		I = u
		V = ae
		W = G
		X = P
		Y = ax
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u<<2+e-4)))
	cD = m.G0
	bc = 16
	ay = cD - bc
	m.G0 = ay
	m.StepsLeft = b - 1
	bd = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bd
	cE = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	cF = Fn10861(m, cE)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + bc
	Q = cF
	af = cC
	goto v
w:
	d = u
	s = 2
	goto f
x:
	az = 0
	cI = m.G1
	if cI == 2 {
		goto ay
	}
	H = af
	bg = az
az:
	cP = m.G1
	if cP == 2 {
		goto aA
	}
	aA = az
aB:
	cW = m.G1
	if cW == 0 {
		goto aC
	}
	ag = bg
	bi = az
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	ah = ag
aF:
	cY = m.G1
	bj = 0
	if base.B2i32(cY == bj)|base.B2i32(aA == bj) != 0 {
		goto aG
	}
	aB = H
aH:
	c1 = m.G1
	if c1 == 0 {
		goto aI
	}
	R = aB
	bk = ah
aJ:
	c2 = m.G1
	if c2 == 0 {
		goto aK
	}
	aC = bk
aL:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(aA == 1) != 0 {
		goto aM
	}
	bm = R
aN:
	c7 = m.G1
	if c7 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dh = m.G1
	if dh == 1 {
		i = u
		j = e
		k = r
		l = Q
		n = G
		o = P
		p = af
		q = 0
		goto a
	}
	ai = aD
	goto y
ay:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bf)))
	cO = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	H = cN
	bg = cO
	goto az
h:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bp
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	aD = 0
	goto e
aA:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aA = cV
	goto aB
aC:
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	ag = bh
	bi = bh & 32768
	goto aD
aE:
	if bi != 0 {
		R = H
		bk = ag
		goto aJ
	}
	ah = int32(uint32(ag)>>16) & 15
	goto aF
aG:
	m.StepsLeft = b - 1
	cZ = Fn6033(m, H, ah)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		bn = H
		bo = ah
		bp = 0
		goto h
	}
	aB = cZ
	goto aH
aI:
	aD = aB
	goto e
aK:
	c3 = *(*int32)(unsafe.Add(a, uint32(R+28)))
	aC = c3
	goto aL
aM:
	m.StepsLeft = b - 1
	c5 = Fn6033(m, R, aC)
	a = m.M
	b = m.StepsLeft
	bl = 1
	c6 = m.G1
	if c6 == bl {
		bn = R
		bo = aC
		bp = bl
		goto h
	}
	bm = c5
	goto aN
aO:
	aD = bm
	goto e
z:
	br = u - 1
	if br != 0 {
		d = br
		s = ai
		goto f
	}
	I = 0
	V = Q
	W = G
	X = P
	Y = ai
	goto b
A:
	bs = 1
	if uint32(bs) < uint32(d) {
		goto aP
	}
	aj = bs
aQ:
	aE = base.B2i32(uint32(aj) < uint32(d))
	dk = base.B2i32(aj+aE != d)
	if aj+aE != d {
		I = d
		V = dk
		W = G
		X = aE
		Y = s
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	S = 2
	dl = base.B2i32(d != S)
	if d != S {
		J = d
		bH = S
		aN = dl
		an = ak
		Z = s
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aF == 2 {
		ar = d
		aa = S
		as = aF
		at = ak
		au = s
		goto d
	}
	aG = S
	T = aF
	U = ak
	goto B
aP:
	aj = 2
	goto aQ
C:
	bt = 0
	dn = m.G1
	if dn == 2 {
		goto aR
	}
	v = T
aS:
	du = m.G1
	if du == 2 {
		goto aT
	}
	bu = bt
aU:
	dB = m.G1
	if dB != 0 {
		goto aV
	}
	bv = base.B2i32(v == 0)
aW:
	dC = m.G1
	if dC == 0 {
		goto aX
	}
aY:
	dE = m.G1
	bw = 0
	if base.B2i32(dE == bw)|base.B2i32(bu == bw) != 0 {
		goto aZ
	}
	bx = v
a0:
	by = bx
a1:
	dH = m.G1
	if dH == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = 1
	dS = m.G1
	if dS == bB {
		i = d
		j = e
		k = r
		l = aG
		n = T
		o = U
		p = s
		q = bB
		goto a
	}
	al = bA
	goto D
aR:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	v = dt
	goto aS
a3:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bz
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = v
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bz
	bA = 0
	goto i
aT:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bu = dA
	goto aU
aV:
	bv = bt
	goto aW
aX:
	if bv != 0 {
		goto j
	}
	if v&3 != 0 {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	if dD&31 == 5 {
		by = v
		goto a1
	}
j:
	goto aY
aZ:
	m.StepsLeft = b - 1
	dF = Fn7702(m, v, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto a3
	}
	bx = dF
	goto a0
a2:
	bA = by
	goto i
E:
	if al != 2 {
		ar = d
		aa = al
		as = T
		at = U
		au = s
		goto d
	}
	bC = e + 4
	dU = *(*int32)(unsafe.Add(a, uint32(bC)))
	C = d
	aT = bC
	g = dU
	w = U
	D = s
	goto g
F:
	dW = m.G1
	if dW == 2 {
		goto a4
	}
	am = I
	aI = 1
	aJ = 3
a5:
	d4 = m.G1
	if d4 == 2 {
		goto a6
	}
	aK = 0
a7:
	eb = m.G1
	bD = 0
	if base.B2i32(eb == bD)|base.B2i32(aK == bD) != 0 {
		goto a8
	}
	aL = am
a9:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aK == 1) != 0 {
		goto ba
	}
bb:
	eg = m.G1
	if eg == 0 {
		goto bc
	}
bd:
	eq = m.G1
	if eq == 1 {
		i = I
		j = e
		k = r
		l = V
		n = W
		o = X
		p = Y
		q = 2
		goto a
	}
	goto G
a4:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	am = d1
	aI = d2
	aJ = d3
	goto a5
k:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bG
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bF
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aJ
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	goto bd
a6:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aK = ea
	goto a7
a8:
	m.StepsLeft = b - 1
	ec = Fn10881(m, am, aI, aJ)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bF = am
		bG = 0
		goto k
	}
	aL = ec
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5273(m, aL)
	a = m.M
	b = m.StepsLeft
	bE = 1
	ef = m.G1
	if ef == bE {
		bF = aL
		bG = bE
		goto k
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if uint32(J) < 3 {
		ar = J
		aa = an
		as = aN
		at = an
		au = Z
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	ao = 2
	bI = *(*int32)(unsafe.Add(a, uint32(e+8)))
	et = base.B2i32(aO == ao)
	if aO == ao {
		C = J
		aT = et
		g = bI
		w = ao
		D = Z
		goto g
	}
	ap = c + 16
	aP = bI
	aQ = ao
	goto K
L:
	aR = 0
	ev = m.G1
	if ev == 2 {
		goto be
	}
	aq = ap
	bK = aR
bf:
	eC = m.G1
	if eC == 2 {
		goto bg
	}
	bL = aR
bh:
	eJ = m.G1
	if eJ == 0 {
		goto bi
	}
	B = bK
	bN = aR
bj:
	eK = m.G1
	if eK == 0 {
		goto bk
	}
bl:
	eM = m.G1
	bO = 0
	if base.B2i32(eM == bO)|base.B2i32(bL == bO) != 0 {
		goto bm
	}
	aS = B
bn:
	eP = m.G1
	if eP == 0 {
		goto bo
	}
bp:
	bP = aS
bq:
	eQ = m.G1
	if eQ == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e0 = m.G1
	if e0 == 1 {
		i = J
		j = e
		k = r
		l = ap
		n = aP
		o = aQ
		p = Z
		q = 3
		goto a
	}
	bS = bR
	goto M
be:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 8
	ez = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eB = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	aq = eA
	bK = eB
	goto bf
bs:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aq
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = B
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 8
	bR = 0
	goto l
bg:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bL = eI
	goto bh
bi:
	bM = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = bM
	bN = base.B2i32(bM == 0)
	goto bj
bk:
	if bN != 0 {
		goto m
	}
	if B&3 != 0 {
		goto m
	}
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if eL&31 == 5 {
		bP = B
		goto bq
	}
m:
	goto bl
bm:
	m.StepsLeft = b - 1
	eN = Fn7699(m, B, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bs
	}
	aS = eN
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS
	goto bp
br:
	bR = bP
	goto l
N:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = e2
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	if g == 2 {
		K = C
		ab = -1
		x = g
		y = w
		h = D
		goto c
	}
	bU = 0
	bV = base.B2i32(g&1 == bU)
	if bV != bU {
		aU = bV
		goto Q
	}
	K = C
	ab = g >> 1
	x = g
	y = w
	h = D
	goto c
R:
	m.StepsLeft = b - 1
	e5 = Fn7484(m, g)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		i = C
		j = e
		k = r
		l = aU
		n = g
		o = w
		p = D
		q = 4
		goto a
	}
	aV = e5
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	bW = -1
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	E = c + 16
	goto W
X:
	m.StepsLeft = b - 1
	Fn6586(m, r, K, e, h, E)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		i = K
		j = e
		k = r
		l = E
		n = x
		o = y
		p = h
		q = 5
		goto a
	}
	goto Y
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bY = 2
	aW = bY
	z = bX
	aX = base.B2i32(bX == bY)
	goto aa
ab:
	if aX != 0 {
		ce = aW
		goto aw
	}
	aY = 0
	L = base.B2i32(h == 2)
	goto ac
ad:
	if L != 0 {
		a0 = aY
		a1 = L
		goto ap
	}
	ff = *(*int32)(unsafe.Add(a, _consts[85]))
	ac = ff
	goto ae
af:
	bZ = fg
	goto ag
ah:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 6) != 0 {
		goto bt
	}
	aZ = ac
bu:
	fk = m.G1
	if fk == 0 {
		goto bv
	}
bw:
	b0 = aZ
	goto ai
bt:
	m.StepsLeft = b - 1
	fi = Fn10027(m, 25223070, 5)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = ac
		j = z
		k = L
		l = E
		n = x
		o = y
		p = h
		q = 6
		goto a
	}
	aZ = fi
	goto bu
bv:
	*(*int32)(unsafe.Add(a, _consts[85])) = aZ
	goto bw
aj:
	av = b0
	goto ak
al:
	m.StepsLeft = b - 1
	fn = Fn4514(m, h, 28515136, 0, -2, av)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		i = av
		j = z
		k = L
		l = E
		n = x
		o = y
		p = h
		q = 7
		goto a
	}
	b1 = fn
	goto am
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b3 = base.B2i32(b2 != 10)
	b4 = b3 & base.B2i32(b2&-3 != 0)
	b5 = b3
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(a0)
	ad = c + 4
	goto ar
as:
	m.StepsLeft = b - 1
	Fn6587(m, ad, z)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		i = ad
		j = z
		k = a1
		l = E
		n = x
		o = y
		p = h
		q = 8
		goto a
	}
	goto at
au:
	a2 = 0
	fu = m.G1
	if fu == 2 {
		goto bx
	}
	a3 = 3315
	a4 = c
	a5 = 3314
	aw = z
	b6 = a2
	b7 = a2
by:
	fF = m.G1
	if fF == 2 {
		goto bz
	}
	b8 = a2
bA:
	fM = m.G1
	if fM == 0 {
		goto bB
	}
	a7 = b6
	a8 = b7
bC:
	fO = m.G1
	ca = 0
	if base.B2i32(fO == ca)|base.B2i32(b8 == ca) != 0 {
		goto bD
	}
	cb = aw
bE:
	fR = m.G1
	if fR == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f1 = m.G1
	if f1 == 1 {
		i = ad
		j = z
		k = a1
		l = E
		n = x
		o = y
		p = h
		q = 9
		goto a
	}
	cd = cc
	goto av
bx:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 24
	fy = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(N)))
	fA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(N)+20))
	a3 = fz
	a4 = fA
	a5 = fB
	aw = fC
	b6 = fE
	b7 = fD
	goto by
bG:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = a7
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	cc = 0
	goto n
bz:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	b8 = fL
	goto bA
bB:
	fN = m.G0
	a6 = fN - 16
	m.G0 = a6
	m.StepsLeft = b - 1
	b9 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = b9
	a7 = b9
	a8 = a6
	goto bC
bD:
	m.StepsLeft = b - 1
	fP = Fn5316(m, a7, a3, a4, a5, aw)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bG
	}
	cb = fP
	goto bE
bF:
	m.G0 = a8 + 16
	cc = cb
	goto n
ax:
	m.G0 = c + 32
	m.StepsLeft = b
	return ce
}
func Fn6749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bv, bw, bx, by, bz, u, bA, bB, bC, bD, bE, bF, bG, y, E int32
	var F, aK, aL, H, I, bH, bI, bJ, bK, bL, bM, bN, j, bO, bP, aM int32
	var c, J, bQ, g, bR, aN, bS, bT, i, bU, bV, bW, K, G, d, f int32
	var bX, bY, aO, bZ, z, b0, L, b1, v, A, b2, b3, b4, N, b5, aP int32
	var aQ, b6, aR, O, ae, af, P, B, aS, aT, ag, ah, aU, aV, ai, aW int32
	var aX, aY, aj, ak, Q, w, e, b7, aZ, b8, a0, b9, a1, ca, a2, cb int32
	var a3, cc, a4, cd, k, h, a5, a6, al, am, R, an, ce, a7, cf, cg int32
	var ch, ci, cj, a8, ck, cl, S, a9, cm, cn, co, cp, cq, cr, cs, ba int32
	var ct, cu, T, cv, bb, ao, cw, cx, C, cy, bc, cz, bd, cA, cB, cC int32
	var cD, cE, cF, be, cG, cH, cI, bf, cJ, bg, ap, aq, ar, U, cK, V int32
	var as, at, au, av, aw, cL, bh, bi, cM, cN, cO, cP, cQ, ax, cR, cS int32
	var cT, W, ay, az, cU, cV, cW, cX, cY, cZ, c0, aA, c1, bj, c2, c3 int32
	var aB, c4, bk, c5, c6, bl, bm, c7, c8, c9, da, db, dc, aC, dd, de int32
	var df, dg, dh, bn, aD, aE, aF, aG, aH, di, dj, X, dk, dl, dm, aI int32
	var Y, Z, aa, ab, ac, dn, do, ad, dp, dq, dr, bo, bp, bq, br, bs int32
	var bt, bu, ds, dt, aJ, du, dv, dw, l, n, o, p, q, r, s, t int32
	var dx, dy, dz, dA, dB, dC, x, dD, dE, dF int32
	var dG, dH, dI, dJ, dK int64
	D = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	y = l0
	E = l1
	F = l2
	aK = D
	aL = D
	H = D
	I = D
i:
	bH = m.G1
	if bH == 2 {
		goto j
	}
	j = D
k:
	bO = m.G1
	if bO == 0 {
		goto l
	}
	c = aK
	J = aL
m:
	bQ = m.G1
	if bQ == 0 {
		goto n
	}
	g = J
o:
	bR = m.G1
	aN = 0
	if base.B2i32(bR == aN)|base.B2i32(j == aN) != 0 {
		goto p
	}
	i = y
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	K = E
	G = F
	d = H
	f = I
s:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	z = K
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	v = z
	A = G
w:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	N = i
y:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	aQ = N
A:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	al = aQ
	am = v
	R = A
	an = g
C:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
	bg = al
E:
	ap = am
	aq = R
	ar = an
	U = bg
c:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	V = U
	as = ap
	at = aq
	au = ar
	av = d
	aw = f
G:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	bn = V
	aD = as
	aE = at
	aF = au
	aG = av
	aH = aw
K:
	di = m.G1
	if di == 0 {
		goto L
	}
	X = bn
M:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	dm = m.G1
	if dm == 0 {
		goto P
	}
	aI = X
	Y = aD
	Z = aE
	aa = aF
	ab = aG
	ac = aH
d:
	dn = m.G1
	if dn == 0 {
		goto Q
	}
	ad = aI
R:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(j == 6) != 0 {
		goto S
	}
T:
	dr = m.G1
	if dr == 0 {
		goto U
	}
	bo = ad
	bp = Y
	bq = Z
	br = c
	bs = aa
	bt = ab
	bu = ac
V:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	aJ = bo
X:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 7) != 0 {
		goto Y
	}
Z:
	dw = m.G1
	if dw == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 28
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y = bA
	E = bG
	F = bB
	aK = bC
	aL = bD
	H = bE
	I = bF
	goto i
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = t
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = s
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 28
	m.StepsLeft = b
	return 0
j:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	j = bN
	goto k
l:
	bP = m.G0
	aM = bP - 16
	m.G0 = aM
	c = aM
	J = base.B2i32(3 <= uint32(y))
	goto m
n:
	if J != 0 {
		V = y
		as = E
		at = F
		au = J
		av = H
		aw = I
		goto G
	}
	g = c + 4
	goto o
p:
	m.StepsLeft = b - 1
	bS = Fn6754(m, F, y, E, g, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		l = y
		n = E
		o = F
		p = c
		q = g
		r = H
		s = I
		t = 0
		goto a
	}
	i = bS
	goto q
r:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = c + 12
	G = c + 8
	d = bV
	f = bW
	goto s
t:
	m.StepsLeft = b - 1
	bY = Fn6674(m, i, K, G)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bZ = m.G1
	if bZ == aO {
		l = i
		n = K
		o = G
		p = c
		q = g
		r = d
		s = f
		t = aO
		goto a
	}
	z = bY
	goto u
v:
	if z == 0 {
		bn = i
		aD = z
		aE = G
		aF = g
		aG = d
		aH = f
		goto K
	}
	L = d + f
	if uint32(L) < uint32(f) {
		aI = i
		Y = z
		Z = L
		aa = g
		ab = d
		ac = f
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(b1) < uint32(L) {
		aI = i
		Y = z
		Z = L
		aa = g
		ab = d
		ac = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	v = c + 12
	A = c + 8
	goto w
x:
	m.StepsLeft = b - 1
	b3 = Fn6674(m, i, v, A)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		l = i
		n = v
		o = A
		p = c
		q = g
		r = d
		s = f
		t = 2
		goto a
	}
	N = b3
	goto y
z:
	aP = base.B2i32(N == 0)
	if N == 0 {
		bo = aP
		bp = v
		bq = A
		br = c
		bs = g
		bt = d
		bu = f
		goto V
	}
	aQ = aP
	goto A
B:
	if d == 0 {
		ap = v
		aq = A
		ar = g
		U = 1
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aR + f
	ae = int32(uint32(d) >> 3)
	if ae == 0 {
		goto ab
	}
	af = ae & 3
	P = 0
	if 32 <= uint32(d) {
		goto ac
	}
	aU = P
	aV = P
ad:
	ai = aR + (f + aV<<3)
	aW = af
	aX = aU
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int64)(unsafe.Add(a, uint32(ai)))
	aY = base.I32_wrap_i64(base.I64_popcnt(dK)) + aX
	aj = aW - 1
	if aj != 0 {
		ai = ai + 8
		aW = aj
		aX = aY
		goto ae
	}
	ak = aj
	Q = aY
e:
	w = d & 7
	if w == 0 {
		k = ak
		h = Q
		goto b
	}
	e = O + d&-8
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aZ = base.I32_popcnt(b7) + Q
	if w == 1 {
		k = e
		h = aZ
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	a0 = base.I32_popcnt(b8) + aZ
	if w == 2 {
		k = e
		h = a0
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	a1 = base.I32_popcnt(b9) + a0
	if w == 3 {
		k = e
		h = a1
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	a2 = base.I32_popcnt(ca) + a1
	if w == 4 {
		k = e
		h = a2
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	a3 = base.I32_popcnt(cb) + a2
	if w == 5 {
		k = e
		h = a3
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	a4 = base.I32_popcnt(cc) + a3
	if w == 6 {
		k = e
		h = a4
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	k = e
	h = a4 + base.I32_popcnt(cd)
b:
	a5 = 1
	a6 = base.B2i32(1073741823 < uint32(h))
	if a6 == 0 {
		ap = k
		aq = h
		ar = O
		U = h<<(uint(a5)%32) | a5
		goto c
	}
	al = a6
	am = k
	R = h
	an = O
	goto C
ab:
	ak = v
	Q = 0
	goto e
ac:
	B = O
	aS = P
	aT = P
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int64)(unsafe.Add(a, uint32(B+24)))
	dH = *(*int64)(unsafe.Add(a, uint32(B+16)))
	dI = *(*int64)(unsafe.Add(a, uint32(B+8)))
	dJ = *(*int64)(unsafe.Add(a, uint32(B)))
	ag = base.I32_wrap_i64(base.I64_popcnt(dG)) + (base.I32_wrap_i64(base.I64_popcnt(dH)) + (base.I32_wrap_i64(base.I64_popcnt(dI)) + (base.I32_wrap_i64(base.I64_popcnt(dJ)) + aS)))
	ah = aT + 4
	if ae&536870908 != ah {
		B = B + 32
		aS = ag
		aT = ah
		goto af
	}
	if af == 0 {
		ak = af
		Q = ag
		goto e
	}
	aU = ag
	aV = ah
	goto ad
D:
	a7 = 0
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	S = R
	a9 = a7
ah:
	cm = m.G1
	if cm == 2 {
		goto ai
	}
	ba = a7
aj:
	ct = m.G1
	if ct == 0 {
		goto ak
	}
	T = a9
al:
	cv = m.G1
	bb = 0
	if base.B2i32(cv == bb)|base.B2i32(ba == bb) != 0 {
		goto am
	}
	C = T
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cJ = m.G1
	if cJ == 1 {
		l = al
		n = am
		o = R
		p = c
		q = an
		r = d
		s = f
		t = 3
		goto a
	}
	bg = bf
	goto E
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(a8)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	S = ck
	a9 = cl
	goto ah
ap:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(be))) = S
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = T
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	bf = 0
	goto f
ai:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ba = cs
	goto aj
ak:
	cu = *(*int32)(unsafe.Add(a, _consts[55]))
	T = cu
	goto al
am:
	ao = 1
	m.StepsLeft = b - 1
	cw = Fn4236(m, T, ao, ao)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == ao {
		goto ap
	}
	C = cw
	goto an
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if bc&16384 != 0 {
		goto aq
	}
	cz = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = S
	bd = 1
ar:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = bd
	bf = C
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(C))) = bc&-16744449 | 32768
	bd = S
	goto ar
F:
	m.G0 = c + 16
	m.StepsLeft = b
	return U
H:
	bh = 0
	bi = 2
	cM = m.G1
	if cM == bi {
		goto as
	}
	W = V
	ay = bh
	az = bi
at:
	cU = m.G1
	if cU == 2 {
		goto au
	}
	aA = bh
av:
	c1 = m.G1
	bj = 0
	if base.B2i32(c1 == bj)|base.B2i32(aA == bj) != 0 {
		goto aw
	}
	aB = W
ax:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(aA == 1) != 0 {
		goto ay
	}
az:
	c6 = m.G1
	if c6 == 0 {
		goto aA
	}
aB:
	dg = m.G1
	if dg == 1 {
		l = V
		n = as
		o = at
		p = c
		q = au
		r = av
		s = aw
		t = 4
		goto a
	}
	goto I
as:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	cS = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	W = cR
	ay = cS
	az = cT
	goto at
g:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bm
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = az
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto aB
au:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aA = c0
	goto av
aw:
	m.StepsLeft = b - 1
	c2 = Fn10881(m, W, ay, az)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bl = W
		bm = 0
		goto g
	}
	aB = c2
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5273(m, aB)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c5 = m.G1
	if c5 == bk {
		bl = aB
		bm = bk
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dj = *(*int32)(unsafe.Add(a, _consts[86]))
	X = dj
	goto M
N:
	m.StepsLeft = b - 1
	Fn5099(m, X, 25377597, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		l = X
		n = aD
		o = aE
		p = c
		q = aF
		r = aG
		s = aH
		t = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	do = *(*int32)(unsafe.Add(a, _consts[23]))
	ad = do
	goto R
S:
	m.StepsLeft = b - 1
	Fn5099(m, ad, 25376680, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		l = ad
		n = Y
		o = Z
		p = c
		q = aa
		r = ab
		s = ac
		t = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dt = *(*int32)(unsafe.Add(a, _consts[86]))
	aJ = dt
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5099(m, aJ, 25377597, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		l = aJ
		n = bp
		o = bq
		p = br
		q = bs
		r = bt
		s = bu
		t = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7063(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bz, bA, bB, bC, bD, j, bE, bF, bG, bH, bI, bJ, bK, bL, f int32
	var e, aH, af, ag, aI, B, K, bM, bN, bO, bP, bQ, bR, bS, g, bT int32
	var aJ, aK, ah, c, bU, aL, bV, bW, y, bX, aM, L, E, bY, aN, bZ int32
	var N, b0, b1, b2, b3, b4, O, b5, b6, b7, b8, h, aO, aP, ai, b9 int32
	var ca, cb, cc, cd, ce, cf, aj, cg, ch, aQ, aR, P, ak, ci, aS, al int32
	var cj, aT, ck, cl, am, cm, aU, cn, co, cp, cq, aV, Q, an, ao, cr int32
	var cs, aW, ct, ap, cu, cv, aX, aY, aZ, a0, cw, cx, cy, cz, cA, cB int32
	var R, cC, cD, cE, a1, a2, cF, a3, cG, cH, a4, aq, C, cI, a5, cJ int32
	var a6, cK, d, F, k, cL, a7, a8, cM, cN, ar, cO, S, cP, T, cQ int32
	var cR, cS, cT, cU, U, cV, cW, cX, cY, V, as, at, au, cZ, c0, c1 int32
	var c2, c3, c4, c5, av, c6, c7, W, c8, a9, ba, c9, da, G, db, dc int32
	var dd, de, aw, ax, ay, df, dg, bb, dh, bc, di, bd, be, bf, bg, bh int32
	var dj, dk, dl, dm, dn, do, X, dp, dq, dr, bi, ds, z, dt, du, bj int32
	var dv, az, A, dw, dx, dy, aA, dz, aB, dA, bk, dB, Y, dC, dD, dE int32
	var bl, aC, bm, dF, bn, aD, bo, bp, dG, dH, i, bq, br, bs, H, l int32
	var aE, dI, bt, dJ, dK, Z, aa, ab, D, I, dL, dM, dN, bu, dO, bv int32
	var bw, bx, J, n, aF, dP, dQ, dR, ac, ad, ae, dS, dT, dU, by, dV int32
	var dW, dX, aG, dY, dZ, d0, d1, o, p, q, r, s, t, u, v, d2 int32
	var d3, d4, d5, d6, d7, w, d8, d9, ea int32
	_ = dZ
	x = 0
	bz = m.G1
	if bz == 2 {
		goto i
	}
	f = l0
	e = l1
	aH = x
	af = x
	ag = x
	aI = x
	B = x
	K = x
j:
	bM = m.G1
	if bM == 2 {
		goto k
	}
	g = x
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	ah = aH
	c = aI
n:
	bU = m.G1
	aL = 0
	if base.B2i32(bU == aL)|base.B2i32(g == aL) != 0 {
		goto o
	}
	y = ah
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	L = af
	E = ag
r:
	bY = m.G1
	if E != 0 {
		goto s
	}
	aN = 1
t:
	if aN != 0 {
		goto u
	}
	aq = L
	C = E
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	d = e
	F = aq
	k = K
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	S = y
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	z = F
B:
	dt = m.G1
	if dt == 0 {
		goto C
	}
	az = S
	A = B
D:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	aA = az
F:
	dz = m.G1
	if dz != 0 {
		goto G
	}
	aB = base.B2i32(aA == 0)
H:
	dA = m.G1
	if dA == 0 {
		goto I
	}
	Y = aB
J:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	bl = z
L:
	aC = Y
	bm = bl
M:
	dF = m.G1
	if dF != 0 {
		goto N
	}
	bn = aC + 12
O:
	aD = bn
	bo = bm
	bp = A
P:
	dG = m.G1
	if dG == 0 {
		goto Q
	}
	Z = f
	aa = aD
	ab = bo
	D = C
	I = bp
R:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
	bu = Z
T:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	ac = bu
	ad = aa
	ae = ab
V:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	by = ac
X:
	dV = m.G1
	if dV == 0 {
		goto Y
	}
	aG = by
Z:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
ab:
	d1 = m.G1
	if d1 == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
i:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = bE
	e = bL
	aH = bF
	af = bG
	ag = bI
	aI = bH
	B = bJ
	K = bK
	goto j
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = v
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 32
	m.StepsLeft = b
	return
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	g = bS
	goto l
m:
	aJ = m.G0
	aK = aJ - 16
	m.G0 = aK
	ah = aJ
	c = aK
	goto n
o:
	m.StepsLeft = b - 1
	bV = Fn4623(m, e)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = f
		p = e
		q = ah
		r = af
		s = ag
		t = B
		u = K
		v = 0
		goto a
	}
	y = bV
	goto p
q:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	L = aM
	E = aM & 3145728
	goto r
s:
	aN = bY
	goto t
u:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto ae
	}
	a3 = E
af:
	cG = m.G1
	if cG != 0 {
		goto ag
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = cH
ah:
	aq = a4
	C = a3
	goto v
ae:
	N = 0
	b0 = m.G1
	if b0 == 2 {
		goto ai
	}
	h = e
	aO = N
	aP = N
	ai = N
aj:
	b9 = m.G1
	if b9 == 2 {
		goto ak
	}
	aj = N
al:
	cg = m.G1
	if cg == 0 {
		goto am
	}
	P = aO
	ak = aP
an:
	ci = m.G1
	if P != 0 {
		goto ao
	}
	aS = 1
ap:
	al = 0
	cj = m.G1
	if base.B2i32(cj == al)|base.B2i32(aj == al) != 0 {
		goto aq
	}
	aT = al
ar:
	if aT != 0 {
		goto as
	}
	am = ak
at:
	cm = m.G1
	if cm == 0 {
		goto au
	}
	Q = P
	an = am
	ao = ai
av:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(aj == 1) != 0 {
		goto aw
	}
	ap = Q
ax:
	cu = m.G1
	if cu == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = 1
	cF = m.G1
	if cF == a2 {
		o = f
		p = e
		q = y
		r = L
		s = E
		t = B
		u = K
		v = a2
		goto a
	}
	a3 = a1
	goto af
ai:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	b6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h = b5
	aO = b8
	aP = b6
	ai = b7
	goto aj
e:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aZ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	a1 = 0
	goto d
ak:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aj = cf
	goto al
am:
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = 127
	aR = int32(uint32(ch)>>22) & aQ
	P = base.B2i32(aR != aQ)
	ak = aR
	goto an
ao:
	aS = ci
	goto ap
aq:
	aT = aS
	goto ar
as:
	m.StepsLeft = b - 1
	ck = Fn4623(m, h)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aX = P
		aY = ak
		aZ = ai
		a0 = 0
		goto e
	}
	am = ck
	goto at
au:
	aU = h + 16
	m.StepsLeft = b - 1
	cn = Fn4630(m, am)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cp&32 != 0 {
		goto az
	}
	aV = aU
aA:
	Q = aV
	an = cn
	ao = co
	goto av
az:
	cq = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cq
	goto aA
aw:
	m.StepsLeft = b - 1
	cs = Fn9573(m, Q, ao, an)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ct = m.G1
	if ct == aW {
		aX = Q
		aY = an
		aZ = ao
		a0 = aW
		goto e
	}
	ap = cs
	goto ax
ay:
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cv&-3145729 | ap
	a1 = ap
	goto d
ag:
	a4 = L
	goto ah
w:
	a5 = e + 16
	if aq&8192 != 0 {
		goto aB
	}
	a6 = a5
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	d = cK
	F = base.B2i32(y < 13)
	k = a6
	goto x
aB:
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cJ
	goto aC
y:
	if F != 0 {
		aD = y
		bo = F
		bp = B
		goto P
	}
	a7 = 0
	if y < a7 {
		ar = a7
		goto f
	}
	a8 = y & 16777215
	cM = *(*int32)(unsafe.Add(a, _consts[66]))
	if cM <= a8 {
		ar = 0
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a8<<4)+uint32(_consts[67])))
	ar = cN
f:
	cO = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	S = cO
	goto z
A:
	T = 0
	cQ = m.G1
	if cQ == 2 {
		goto aD
	}
	V = S
	as = T
	at = T
	au = T
aE:
	cZ = m.G1
	if cZ == 2 {
		goto aF
	}
	av = T
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	W = V
aI:
	c8 = m.G1
	a9 = 0
	if base.B2i32(c8 == a9)|base.B2i32(av == a9) != 0 {
		goto aJ
	}
aK:
	da = m.G1
	if da == 0 {
		goto aL
	}
	G = W
aM:
	db = m.G1
	if db == 0 {
		goto aN
	}
	aw = as
	ax = at
	ay = au
aO:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(av == 1) != 0 {
		goto aP
	}
	bc = G
aQ:
	di = m.G1
	if di == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		o = f
		p = d
		q = S
		r = F
		s = C
		t = B
		u = k
		v = 2
		goto a
	}
	z = bi
	goto B
aD:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	cW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = cV
	as = cY
	at = cW
	au = cX
	goto aE
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bh
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bd
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = be
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	bi = 0
	goto g
aF:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	av = c5
	goto aG
aH:
	if V != 0 {
		G = V
		goto aM
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[23]))
	W = c7
	goto aI
aJ:
	ba = 0
	m.StepsLeft = b - 1
	Fn5099(m, W, 25235615, ba)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		bd = W
		be = as
		bf = at
		bg = au
		bh = ba
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	dc = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	dd = Fn12754(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	de = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	aw = dd
	ax = de
	ay = dc
	goto aO
aP:
	m.StepsLeft = b - 1
	dg = Fn9554(m, ay, G, aw, ax)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dh = m.G1
	if dh == bb {
		bd = G
		be = aw
		bf = ax
		bg = ay
		bh = bb
		goto h
	}
	bc = dg
	goto aQ
aR:
	bi = bc
	goto g
C:
	du = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bj = du + 4
	dv = *(*int32)(unsafe.Add(a, uint32(bj)))
	az = bj
	A = dv
	goto D
E:
	m.StepsLeft = b - 1
	dx = Fn9464(m, A, z, c)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		o = f
		p = d
		q = az
		r = z
		s = C
		t = A
		u = k
		v = 3
		goto a
	}
	aA = dx
	goto F
G:
	aB = aA
	goto H
I:
	if aB == 0 {
		goto aS
	}
aT:
	dB = *(*int32)(unsafe.Add(a, uint32(A+12)))
	Y = dB
	goto J
aS:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= bk {
		aC = bk
		bm = z
		goto M
	}
	goto aT
K:
	m.StepsLeft = b - 1
	dD = Fn9467(m, A, z, Y)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		o = f
		p = d
		q = Y
		r = z
		s = C
		t = A
		u = k
		v = 4
		goto a
	}
	bl = dD
	goto L
N:
	bn = aC
	goto O
Q:
	dH = base.I32_div_s(C, int32(1048576))
	i = dH | aD<<2
	if uint32(i) < 128 {
		goto aU
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(i)
	bq = int32(uint32(i) >> 8)
	if uint32(i) < 16384 {
		H = bq
		l = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(bq)
	br = int32(uint32(i) >> 16)
	if uint32(i) < 2097152 {
		H = br
		l = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(br)
	bs = int32(uint32(i) >> 24)
	if uint32(i) < 268435456 {
		H = bs
		l = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bs)
	H = 0
	l = 4
b:
	aE = 1
	dI = (H<<(uint(aE)%32) | aE) << (uint(l) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-l+10))) = uint8(dI)
	bt = f + 12
	dJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	Z = dK
	aa = l + aE
	ab = 0
	D = bt
	I = c + (l ^ -1) + 11
	goto R
aU:
	H = i
	l = 0
	goto b
S:
	m.StepsLeft = b - 1
	dM = Fn9599(m, Z, I, aa)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		o = Z
		p = d
		q = aa
		r = ab
		s = D
		t = I
		u = k
		v = 5
		goto a
	}
	bu = dM
	goto T
U:
	if uint32(d) < 128 {
		J = d
		n = ab
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	bv = int32(uint32(d) >> 8)
	if uint32(d) < 16384 {
		goto aV
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(bv)
	bw = int32(uint32(d) >> 16)
	if uint32(d) < 2097152 {
		goto aW
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(bw)
	bx = int32(uint32(d) >> 24)
	if uint32(d) < 268435456 {
		goto aX
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bx)
	J = 0
	n = 4
c:
	aF = 1
	dP = (J<<(uint(aF)%32) | aF) << (uint(n) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-n+15))) = uint8(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ac = dR
	ad = c + (n ^ -1) + 16
	ae = n + aF
	goto V
aV:
	J = bv
	n = 1
	goto c
aW:
	J = bw
	n = 2
	goto c
aX:
	J = bx
	n = 3
	goto c
W:
	m.StepsLeft = b - 1
	dT = Fn9599(m, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = ac
		p = d
		q = ad
		r = ae
		s = D
		t = I
		u = k
		v = 6
		goto a
	}
	by = dT
	goto X
Y:
	dW = *(*int32)(unsafe.Add(a, uint32(D)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aG = dX
	goto Z
aa:
	m.StepsLeft = b - 1
	dZ = Fn9599(m, aG, k, d)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		o = aG
		p = d
		q = ad
		r = ae
		s = D
		t = I
		u = k
		v = 7
		goto a
	}
	goto ab
ac:
	m.G0 = c + 16
	goto ad
}
func Fn7677(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cc, cd, ce, cf, cg, d, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, s, g, a4, a5, a6, a7, a8, a9, ba, bb, cr, cs, ct, cu, cv int32
	var cw, cx, o, cy, cz, bc, h, aI, cA, Z, c, N, bd, aJ, aa, p int32
	var O, cB, cC, aK, cD, aL, be, bf, aM, t, cE, bg, aN, cF, cG, cH int32
	var cI, cJ, bh, cK, cL, bi, bj, cM, cN, cO, cP, cQ, cR, cS, bk, cT int32
	var cU, bl, cV, ab, ac, cW, cX, bm, ad, cY, bn, cZ, c0, bo, aO, c1 int32
	var c2, c3, c4, c5, c6, c7, bp, c8, c9, da, bq, db, k, dc, dd, de int32
	var br, df, ae, u, dg, af, dh, di, ag, P, Q, dj, dk, bs, dl, ah int32
	var dm, bt, dn, bu, bv, ai, v, aj, ak, do, bw, bx, by, bz, aP, w int32
	var aQ, i, al, dp, dq, dr, am, x, q, ds, aR, bA, bB, aS, y, dt int32
	var aT, du, dv, dw, dx, dy, bC, dz, dA, bD, bE, dB, dC, dD, dE, dF int32
	var dG, dH, bF, dI, dJ, bG, dK, an, ao, dL, dM, bH, ap, dN, bI, dO int32
	var dP, bJ, aU, dQ, dR, dS, dT, dU, dV, dW, bK, dX, dY, dZ, bL, d0 int32
	var l, d1, d2, bM, d3, bN, d4, aq, z, d5, ar, d6, d7, as, R, S int32
	var d8, d9, ea, at, eb, bO, ec, bP, bQ, au, A, av, aw, bR, ed, bS int32
	var r, T, U, j, B, ee, ef, eg, aV, eh, aW, bT, bU, aX, C, ei int32
	var aY, ej, ek, el, em, en, bV, eo, ep, bW, bX, eq, er, es, et, eu int32
	var ev, ew, bY, ex, ey, bZ, ez, ax, ay, eA, eB, b0, az, eC, b1, eD int32
	var eE, b2, aZ, eF, eG, eH, eI, eJ, eK, eL, b3, eM, eN, eO, b4, eP int32
	var n, eQ, eR, eS, b5, eT, aA, D, eU, aB, eV, eW, aC, V, W, eX int32
	var eY, eZ, aD, e0, b6, e1, b7, b8, aE, X, aF, aG, b9, e2, ca, a0 int32
	var a1, a2, a3, aH, e3, E, e4, cb, Y, e5, F, G, H, I, J, K int32
	var L, e6, e7, e8, e9, fa, fb, e, fc, fd, fe int32
	f = 0
	cc = m.G1
	if cc == 2 {
		goto r
	}
	s = l0
	g = l1
	a4 = f
	a5 = f
	a6 = f
	a7 = f
	a8 = f
	a9 = f
	ba = f
	bb = f
s:
	cr = m.G1
	if cr == 2 {
		goto t
	}
	o = f
u:
	cy = m.G1
	if cy == 0 {
		goto v
	}
	h = a8
	aI = a9
w:
	cA = m.G1
	if cA == 0 {
		goto x
	}
	Z = aI
y:
	c = s
	N = a4
	bd = a5
	aJ = a6
	aa = a7
	p = ba
	O = bb
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto A
	}
	aK = bd
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	aM = aK
	t = aJ
D:
	cE = m.G1
	bg = 0
	if base.B2i32(cE == bg)|base.B2i32(o == bg) != 0 {
		goto E
	}
	k = aa
F:
	dc = m.G1
	if dc == 0 {
		goto G
	}
	ae = N
	u = aM
H:
	dg = m.G1
	if dg == 0 {
		goto I
	}
	ag = ae
	P = t
	Q = p
J:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(o == 1) != 0 {
		goto K
	}
	ah = ag
L:
	dm = m.G1
	if dm == 0 {
		goto M
	}
	bu = ah
	bv = u
N:
	ai = bu
	v = bv
	aj = P
	ak = Q
c:
	do = m.G1
	if do != 0 {
		goto O
	}
	bw = c + 16
	if v != 0 {
		goto P
	}
	bx = bw
Q:
	by = bw
	bz = bx
R:
	aP = by
	w = aj
	aQ = k
	i = ak
	al = bz
g:
	dp = m.G1
	if dp == 0 {
		goto S
	}
	am = aP
	x = al
	q = aQ
T:
	ds = m.G1
	if ds == 0 {
		goto U
	}
	aS = am
	y = O
V:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(o == 2) != 0 {
		goto W
	}
	l = w
X:
	d1 = m.G1
	if d1 == 0 {
		goto Y
	}
	aq = aS
	z = x
Z:
	d5 = m.G1
	if d5 == 0 {
		goto aa
	}
	as = aq
	R = i
	S = y
ab:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(o == 3) != 0 {
		goto ac
	}
	at = as
ad:
	eb = m.G1
	if eb == 0 {
		goto ae
	}
	bP = at
	bQ = z
af:
	au = bP
	A = bQ
	av = R
	aw = S
d:
	if A != 0 {
		goto ag
	}
	bR = Z
ah:
	ed = m.G1
	if ed != 0 {
		goto ai
	}
	bS = bR
aj:
	r = au
	T = bS
	U = l
	j = av
	B = aw
e:
	ee = m.G1
	if ee == 0 {
		goto ak
	}
	aV = T
al:
	eh = m.G1
	if eh == 0 {
		goto am
	}
	aX = aV
	C = U
an:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(o == 4) != 0 {
		goto ao
	}
	n = q
ap:
	eQ = m.G1
	if eQ == 0 {
		goto aq
	}
	aA = r
	D = aX
ar:
	eU = m.G1
	if eU == 0 {
		goto as
	}
	aC = aA
	V = C
	W = j
at:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(o == 5) != 0 {
		goto au
	}
	aD = aC
av:
	e0 = m.G1
	if e0 == 0 {
		goto aw
	}
	b7 = aD
	b8 = D
ax:
	aE = b7
	X = b8
	aF = V
	aG = W
f:
	if X != 0 {
		goto ay
	}
	b9 = c + 16
az:
	e2 = m.G1
	if e2 != 0 {
		goto aA
	}
	ca = b9
aB:
	a0 = aE
	a1 = aF
	a2 = n
	a3 = aG
	aH = ca
h:
	e3 = m.G1
	if e3 == 0 {
		goto aC
	}
	cb = aH
aD:
	Y = cb
b:
	e5 = m.G1
	if e5 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 40
	cg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	co = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = ch
	g = cq
	a4 = cj
	a5 = ci
	a6 = ck
	a7 = cl
	a8 = cn
	a9 = co
	ba = cm
	bb = cp
	goto s
a:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = L
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = K
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 40
	m.StepsLeft = b
	return 0
t:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	o = cx
	goto u
v:
	cz = m.G0
	bc = cz - 16
	m.G0 = bc
	h = bc
	aI = base.B2i32(s == 0)
	goto w
x:
	if aI != 0 {
		Y = s
		goto b
	}
	if s == g {
		Y = s
		goto b
	}
	Z = g + 16
	goto y
A:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aK = base.B2i32(cC&1 == 0)
	goto B
C:
	if aK == 0 {
		goto aF
	}
	bf = aJ
aG:
	aP = N
	w = bf
	aQ = aa
	i = p
	al = c + 16
	goto g
aH:
	aM = be
	t = aL
	goto D
aF:
	aL = c + 96
	be = *(*int32)(unsafe.Add(a, uint32(aL)))
	if be != 0 {
		goto aH
	}
	bf = aL
	goto aG
E:
	aN = 0
	cF = m.G1
	if cF == 2 {
		goto aI
	}
	bi = aN
	bj = aN
aJ:
	cM = m.G1
	if cM == 2 {
		goto aK
	}
	bk = aN
aL:
	cT = m.G1
	if cT == 0 {
		goto aM
	}
	ab = bi
	ac = bj
aN:
	cW = m.G1
	if cW == 0 {
		goto aO
	}
	ad = ab
aP:
	cY = m.G1
	bn = 0
	if base.B2i32(cY == bn)|base.B2i32(bk == bn) != 0 {
		goto aQ
	}
	bo = ad
aR:
	aO = bo
i:
	c1 = m.G1
	if c1 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	db = m.G1
	if db == 1 {
		F = N
		G = aM
		H = t
		I = aa
		J = p
		K = O
		L = 0
		goto a
	}
	k = bq
	goto F
aI:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(bh)))
	cL = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = cK
	bj = cL
	goto aJ
aT:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ad
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ac
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	bq = 0
	goto j
aK:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bk = cS
	goto aL
aM:
	cU = m.G0
	bl = cU - 16
	m.G0 = bl
	cV = *(*int32)(unsafe.Add(a, _consts[87]))
	ab = cV
	ac = bl
	goto aN
aO:
	if ab == 0 {
		goto aU
	}
	cX = *(*int32)(unsafe.Add(a, _consts[88]))
	if cX == 0 {
		aO = ab
		goto i
	}
	m.StepsLeft = b - 1
	bm = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bm
	ad = bm
	goto aP
aU:
	aO = 28502544
	goto i
aQ:
	m.StepsLeft = b - 1
	cZ = Fn11228(m, ad)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aT
	}
	bo = cZ
	goto aR
aS:
	m.G0 = ac + 16
	bq = aO
	goto j
G:
	if k == 0 {
		goto k
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(k+72))))
	if dd != 0 {
		goto k
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if de == 0 {
		aP = N
		w = t
		aQ = k
		i = p
		al = c + 16
		goto g
	}
k:
	br = 0
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ae = base.B2i32(df&1 == br)
	u = br
	goto H
I:
	if ae != 0 {
		ai = ae
		v = u
		aj = t
		ak = p
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	dh = base.B2i32(af == 0)
	if af == 0 {
		ai = dh
		v = u
		aj = af
		ak = p
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = h + 4
	P = af
	Q = di
	goto J
K:
	m.StepsLeft = b - 1
	dk = Fn9464(m, P, Q, ag)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dl = m.G1
	if dl == bs {
		F = ag
		G = u
		H = P
		I = k
		J = Q
		K = O
		L = bs
		goto a
	}
	ah = dk
	goto L
M:
	bt = base.B2i32(ah == 0)
	if ah == 0 {
		ai = bt
		v = u
		aj = P
		ak = Q
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bu = bt
	bv = dn
	goto N
O:
	by = ai
	bz = v
	goto R
P:
	bx = v
	goto Q
S:
	dq = *(*int32)(unsafe.Add(a, uint32(al+16)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	am = base.B2i32(dr&1 == 0)
	x = Z
	q = dq
	goto T
U:
	if am != 0 {
		r = am
		T = x
		U = w
		j = i
		B = O
		goto e
	}
	aR = g + 96
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	bB = base.B2i32(bA == 0)
	if bA == 0 {
		r = bB
		T = x
		U = w
		j = i
		B = aR
		goto e
	}
	aS = bB
	y = aR
	goto V
W:
	aT = 0
	du = m.G1
	if du == 2 {
		goto aV
	}
	bD = aT
	bE = aT
aW:
	dB = m.G1
	if dB == 2 {
		goto aX
	}
	bF = aT
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	an = bD
	ao = bE
a0:
	dL = m.G1
	if dL == 0 {
		goto a1
	}
	ap = an
a2:
	dN = m.G1
	bI = 0
	if base.B2i32(dN == bI)|base.B2i32(bF == bI) != 0 {
		goto a3
	}
	bJ = ap
a4:
	aU = bJ
l:
	dQ = m.G1
	if dQ == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d0 = m.G1
	if d0 == 1 {
		F = aS
		G = x
		H = w
		I = q
		J = i
		K = y
		L = 2
		goto a
	}
	l = bL
	goto X
aV:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bC)))
	dA = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = dz
	bE = dA
	goto aW
a6:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ap
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ao
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	bL = 0
	goto m
aX:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bF = dH
	goto aY
aZ:
	dJ = m.G0
	bG = dJ - 16
	m.G0 = bG
	dK = *(*int32)(unsafe.Add(a, _consts[87]))
	an = dK
	ao = bG
	goto a0
a1:
	if an == 0 {
		goto a7
	}
	dM = *(*int32)(unsafe.Add(a, _consts[88]))
	if dM == 0 {
		aU = an
		goto l
	}
	m.StepsLeft = b - 1
	bH = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bH
	ap = bH
	goto a2
a7:
	aU = 28502544
	goto l
a3:
	m.StepsLeft = b - 1
	dO = Fn11228(m, ap)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto a6
	}
	bJ = dO
	goto a4
a5:
	m.G0 = ao + 16
	bL = aU
	goto m
Y:
	if l == 0 {
		goto n
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if d2 != 0 {
		goto n
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	d3 = base.B2i32(bM != 1)
	if bM != 1 {
		r = d3
		T = x
		U = l
		j = i
		B = y
		goto e
	}
n:
	bN = 0
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aq = base.B2i32(d4&1 == bN)
	z = bN
	goto Z
aa:
	if aq != 0 {
		au = aq
		A = z
		av = i
		aw = y
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	d6 = base.B2i32(ar == 0)
	if ar == 0 {
		au = d6
		A = z
		av = i
		aw = ar
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	as = h + 8
	R = d7
	S = ar
	goto ab
ac:
	m.StepsLeft = b - 1
	d9 = Fn9464(m, S, R, as)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		F = as
		G = z
		H = l
		I = q
		J = R
		K = S
		L = 3
		goto a
	}
	at = d9
	goto ad
ae:
	bO = base.B2i32(at == 0)
	if at == 0 {
		au = bO
		A = z
		av = R
		aw = S
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bP = bO
	bQ = ec
	goto af
ag:
	bR = A
	goto ah
ai:
	bS = A
	goto aj
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if q == ef {
		Y = c
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aV = base.B2i32(eg&1 == 0)
	goto al
am:
	if aV == 0 {
		goto a8
	}
	bU = U
a9:
	a0 = r
	a1 = bU
	a2 = q
	a3 = j
	aH = c + 16
	goto h
ba:
	aX = bT
	C = aW
	goto an
a8:
	aW = c + 96
	bT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bT != 0 {
		goto ba
	}
	bU = aW
	goto a9
ao:
	aY = 0
	ej = m.G1
	if ej == 2 {
		goto bb
	}
	bW = aY
	bX = aY
bc:
	eq = m.G1
	if eq == 2 {
		goto bd
	}
	bY = aY
be:
	ex = m.G1
	if ex == 0 {
		goto bf
	}
	ax = bW
	ay = bX
bg:
	eA = m.G1
	if eA == 0 {
		goto bh
	}
	az = ax
bi:
	eC = m.G1
	b1 = 0
	if base.B2i32(eC == b1)|base.B2i32(bY == b1) != 0 {
		goto bj
	}
	b2 = az
bk:
	aZ = b2
o:
	eF = m.G1
	if eF == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eP = m.G1
	if eP == 1 {
		F = r
		G = aX
		H = C
		I = q
		J = j
		K = B
		L = 4
		goto a
	}
	n = b4
	goto ap
bb:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bV)))
	ep = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	bW = eo
	bX = ep
	goto bc
bm:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = az
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = ay
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	b4 = 0
	goto p
bd:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bY = ew
	goto be
bf:
	ey = m.G0
	bZ = ey - 16
	m.G0 = bZ
	ez = *(*int32)(unsafe.Add(a, _consts[87]))
	ax = ez
	ay = bZ
	goto bg
bh:
	if ax == 0 {
		goto bn
	}
	eB = *(*int32)(unsafe.Add(a, _consts[88]))
	if eB == 0 {
		aZ = ax
		goto o
	}
	m.StepsLeft = b - 1
	b0 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = b0
	az = b0
	goto bi
bn:
	aZ = 28502544
	goto o
bj:
	m.StepsLeft = b - 1
	eD = Fn11228(m, az)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bm
	}
	b2 = eD
	goto bk
bl:
	m.G0 = ay + 16
	b4 = aZ
	goto p
aq:
	if n == 0 {
		goto q
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(n+72))))
	if eR != 0 {
		goto q
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(n+73))))
	if eS == 0 {
		a0 = r
		a1 = C
		a2 = n
		a3 = j
		aH = c + 16
		goto h
	}
q:
	b5 = 0
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aA = base.B2i32(eT&1 == b5)
	D = b5
	goto ar
as:
	if aA != 0 {
		aE = aA
		X = D
		aF = C
		aG = j
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	eV = base.B2i32(aB == 0)
	if aB == 0 {
		aE = eV
		X = D
		aF = aB
		aG = j
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = h + 12
	V = aB
	W = eW
	goto at
au:
	m.StepsLeft = b - 1
	eY = Fn9464(m, V, W, aC)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		F = aC
		G = D
		H = V
		I = n
		J = W
		K = B
		L = 5
		goto a
	}
	aD = eY
	goto av
aw:
	b6 = base.B2i32(aD == 0)
	if aD == 0 {
		aE = b6
		X = D
		aF = V
		aG = W
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b7 = b6
	b8 = e1
	goto ax
ay:
	b9 = X
	goto az
aA:
	ca = c
	goto aB
aC:
	E = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if E == 0 {
		Y = E
		goto b
	}
	e4 = base.B2i32(E != g)
	if E != g {
		c = E
		N = a0
		bd = e4
		aJ = a1
		aa = a2
		p = a3
		O = B
		goto z
	}
	cb = E
	goto aD
aE:
	m.G0 = h + 16
	m.StepsLeft = b
	return Y
}
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cb, cc, cd, ce, cf, g, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, l, n, e, be, bf, az, Y, Z, A, B, cq, cr, cs, ct, cu int32
	var cv, cw, h, cx, cy, bg, aa, o, cz, cA, cB, bh, aA, bi, cC, cD int32
	var ab, c, cE, cF, ac, cG, bj, bk, cH, cI, bl, K, d, cJ, L, cK int32
	var bm, bn, aB, ad, ae, f, i, j, cL, af, aC, aD, cM, bo, cN, cO int32
	var bp, cP, bq, cQ, aE, br, N, cR, bs, cS, cT, ag, ah, ai, H, cU int32
	var bt, cV, cW, cX, cY, cZ, aF, c0, c1, c2, aG, aj, bu, c3, ak, c4 int32
	var c5, c6, c7, c8, c9, da, db, bv, bw, dc, dd, al, de, bx, df, by int32
	var aH, dg, dh, di, dj, dk, dl, aI, dm, dn, do, bz, dp, C, dq, dr int32
	var am, ds, bA, dt, du, bB, aJ, bC, dv, dw, O, an, dx, dy, dz, dA int32
	var dB, dC, D, dD, dE, dF, dG, dH, dI, dJ, ao, aK, aL, aM, aN, aO int32
	var aP, dK, dL, dM, dN, dO, dP, dQ, dR, bD, dS, dT, bE, dU, dV, dW int32
	var dX, dY, dZ, d0, E, d1, d2, d3, bF, d4, aQ, d5, bG, ap, d6, aq int32
	var P, I, d7, d8, d9, ar, ea, bH, aR, bI, eb, bJ, bK, ec, ed, as int32
	var at, au, ee, ef, eg, eh, ei, ej, F, ek, el, em, en, eo, ep, eq int32
	var av, aS, aT, aU, aV, aW, aX, er, es, et, eu, ev, ew, ex, ey, bL int32
	var ez, eA, bM, eB, eC, eD, eE, eF, eG, eH, G, eI, eJ, eK, bN, eL int32
	var bO, bP, bQ, aY, bR, eM, aw, aZ, a0, a1, a2, a3, a4, a5, a6, eN int32
	var eO, eP, eQ, eR, eS, a7, eT, eU, eV, ax, a8, a9, eW, eX, eY, eZ int32
	var e0, e1, e2, ba, e3, bS, e4, e5, bb, e6, bT, e7, e8, bU, bV, e9 int32
	var fa, fb, fc, fd, fe, bc, ff, fg, fh, fi, fj, Q, R, J, S, T int32
	var U, V, W, X, fk, fl, fm, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var fn, b5, fo, fp, fq, fr, fs, b6, ft, fu, bd, ay, fv, fw, fx, fy int32
	var fz, fA, fB, b7, fC, fD, b8, fE, b9, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, ca, fN, fO, fP, fQ, fR, p, q, r, s, t, u, v, w, x int32
	var y, fS, fT, fU, fV, fW, fX, k, fY, fZ, f0 int32
	z = 0
	cb = m.G1
	if cb == 2 {
		goto j
	}
	l = l0
	n = l1
	e = l2
	be = z
	bf = z
	az = z
	Y = z
	Z = z
	A = z
	B = z
k:
	cq = m.G1
	if cq == 2 {
		goto l
	}
	h = z
m:
	cx = m.G1
	if cx == 0 {
		goto n
	}
	aa = be
	o = bf
o:
	cz = m.G1
	if cz == 0 {
		goto p
	}
	ab = aa
	c = az
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	ac = ab
s:
	cG = m.G1
	bj = 0
	if base.B2i32(cG == bj)|base.B2i32(h == bj) != 0 {
		goto t
	}
	bl = Y
u:
	K = ac
	d = bl
v:
	cJ = m.G1
	if cJ == 0 {
		goto w
	}
	aB = l
	ad = n
	ae = K
	f = Z
	i = A
	j = B
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	aD = aB
z:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	bp = aD
D:
	cP = m.G1
	if cP == 0 {
		goto E
	}
	ag = bp
	ah = ad
	ai = e
	H = ae
F:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	C = ah
H:
	dq = m.G1
	if dq == 0 {
		goto I
	}
	am = ag
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	O = am
	an = ai
L:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	aQ = an
N:
	d5 = m.G1
	if d5 == 0 {
		bP = O
		bQ = C
		aY = aQ
		bR = H
		goto O
	}
	bG = O
	ap = aQ
P:
	d6 = m.G1
	if d6 == 0 {
		goto Q
	}
	aq = bG
	P = C
	I = H
R:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
T:
	d9 = m.G1
	if d9 == 0 {
		goto U
	}
	as = aq
	at = P
	au = ap
V:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	bO = au
X:
	bP = as
	bQ = at
	aY = bO
	bR = I
O:
	eM = m.G1
	if eM == 0 {
		goto Y
	}
	aw = bP
	aZ = bQ
	a0 = aY
	a1 = bR
	a2 = c
	a3 = d
	a4 = f
	a5 = i
	a6 = j
Z:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	fj = m.G1
	if fj == 0 {
		goto ac
	}
	Q = aw
	R = aZ
	J = a0
	S = a1
	T = a2
	U = a3
	V = a4
	W = a5
	X = a6
c:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
ae:
	fm = m.G1
	if fm == 0 {
		goto af
	}
	bW = Q
	bX = R
	bY = J
	bZ = S
	b0 = T
	b1 = U
	b2 = V
	b3 = W
	b4 = X
ag:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 8) != 0 {
		goto ah
	}
ai:
	fR = m.G1
	if fR == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 40
	cf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+32))
	co = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = cg
	n = cp
	e = ch
	be = ci
	bf = cj
	az = ck
	Y = cl
	Z = cm
	A = cn
	B = co
	goto k
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = y
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = x
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 40
	m.StepsLeft = b
	return 0
l:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	h = cw
	goto m
n:
	cy = m.G0
	bg = cy - 16
	m.G0 = bg
	aa = base.B2i32(l <= 0)
	o = bg
	goto o
p:
	if aa != 0 {
		aw = l
		aZ = n
		a0 = e
		a1 = aa
		a2 = az
		a3 = Y
		a4 = Z
		a5 = A
		a6 = B
		goto Z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	cB = m.G0
	bh = 16
	aA = cB - bh
	m.G0 = aA
	m.StepsLeft = b - 1
	bi = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bi
	cC = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	m.StepsLeft = b - 1
	cD = Fn10862(m, cC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + bh
	ab = base.B2i32(cD != 0)
	c = cA
	goto q
r:
	if ab == 0 {
		K = ab
		d = 2
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, _consts[89]))
	ac = cF
	goto s
t:
	bk = 0
	m.StepsLeft = b - 1
	cH = Fn8130(m, ac, bk)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		p = l
		q = n
		r = e
		s = ac
		t = c
		u = Y
		v = Z
		w = A
		x = B
		y = bk
		goto a
	}
	bl = cH
	goto u
w:
	L = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = L
	if e == 0 {
		Q = l
		R = n
		J = e
		S = K
		T = c
		U = d
		V = L
		W = A
		X = B
		goto c
	}
	if e&3 != 0 {
		Q = l
		R = n
		J = e
		S = K
		T = c
		U = d
		V = L
		W = A
		X = B
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if cK&31 != 12 {
		Q = l
		R = n
		J = e
		S = K
		T = c
		U = d
		V = L
		W = A
		X = B
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bn = bm & -2
	aB = bn
	ad = bm
	ae = bn
	f = L
	i = n + 4
	j = l - 1
	goto x
y:
	af = aB
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 27867664 {
		bp = af
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if aC != 0 {
		af = aC
		goto ak
	}
	aD = aC
	goto z
A:
	m.StepsLeft = b - 1
	Fn5139(m, ae, 27867664)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cN = m.G1
	if cN == bo {
		p = aD
		q = ad
		r = e
		s = ae
		t = c
		u = d
		v = f
		w = i
		x = j
		y = bo
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bq = e + 20
	if ad&1 == 0 {
		goto al
	}
	aE = bq
am:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	N = c + 4
b:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	bs = aE + 16
	cS = *(*int32)(unsafe.Add(a, uint32(bs)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+12)))
	ag = bs
	ah = cR
	ai = aE
	H = cT
	goto F
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	aE = cQ
	goto am
d:
	switch c {
	case 0:
		N = 28518452
		goto b
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if c&1 != 0 {
		goto ap
	}
	br = 28520028
aq:
	N = br
	goto b
ao:
	N = 28518448
	goto b
an:
	N = 28518444
	goto b
ap:
	br = 28518380
	goto aq
G:
	bt = 0
	cV = m.G1
	if cV == 2 {
		goto ar
	}
	aG = ah
	aj = H
	bu = bt
as:
	c3 = m.G1
	if c3 != 0 {
		goto at
	}
	ak = 0
au:
	c4 = m.G1
	c5 = m.G1
	if c5 == 2 {
		goto av
	}
	bv = bt
aw:
	if base.B2i32(c4 == 0)|base.B2i32(bv == 0) != 0 {
		goto ax
	}
	al = aj
ay:
	de = m.G1
	if de == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dp = m.G1
	if dp == 1 {
		p = ag
		q = ah
		r = ai
		s = H
		t = c
		u = d
		v = f
		w = i
		x = j
		y = 2
		goto a
	}
	C = bz
	goto H
aA:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = bw
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ak
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	bz = 0
	goto e
ar:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aG = c0
	aj = c1
	bu = c2
	goto as
at:
	ak = bu
	goto au
av:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bv = db
	goto aw
ax:
	bw = 0
	m.StepsLeft = b - 1
	dc = Fn10906(m, aG, aj, bw)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto aA
	}
	al = dc
	goto ay
az:
	if al == 0 {
		aH = ak
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if bx == 0 {
		aH = ak
		goto f
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if df&15 != 7 {
		goto aB
	}
	by = 0
aC:
	aH = by
f:
	bz = aH
	goto e
aB:
	by = al
	goto aC
I:
	dr = *(*int32)(unsafe.Add(a, uint32(ag)))
	am = base.B2i32(C != dr)
	goto J
K:
	if am != 0 {
		bG = am
		ap = ai
		goto P
	}
	if d != 2 {
		goto aD
	}
	bA = 0
aE:
	*(*int32)(unsafe.Add(a, uint32(f+80))) = bA
	dt = *(*int32)(unsafe.Add(a, uint32(C+12)))
	du = m.G0
	bB = 16
	aJ = du - bB
	m.G0 = aJ
	m.StepsLeft = b - 1
	bC = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bC
	dv = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	dw = Fn10861(m, dv)
	a = m.M
	b = m.StepsLeft
	m.G0 = aJ + bB
	O = dt
	an = base.B2i32(dw != 0)
	goto L
aD:
	bA = d
	goto aE
M:
	dy = m.G1
	if dy == 2 {
		goto aF
	}
	ao = f
	aK = c
	aL = O
	aM = j
	aN = i
	aO = C
	aP = an
aG:
	dK = m.G1
	dL = m.G1
	if dL == 2 {
		goto aH
	}
	bD = 0
aI:
	if base.B2i32(dK == 0)|base.B2i32(bD == 0) != 0 {
		goto aJ
	}
	bE = ao
aK:
	dU = m.G1
	if dU == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d4 = m.G1
	if d4 == 1 {
		p = O
		q = C
		r = an
		s = H
		t = c
		u = d
		v = f
		w = i
		x = j
		y = 3
		goto a
	}
	aQ = bF
	goto N
aF:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 28
	dC = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	dE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ao = dD
	aK = dE
	aL = dF
	aM = dG
	aN = dH
	aO = dI
	aP = dJ
	goto aG
aM:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = aP
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 28
	bF = 0
	goto g
aH:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bD = dR
	goto aI
aJ:
	m.StepsLeft = b - 1
	dS = Fn10939(m, ao, aK, aL, aM, aN, aO, aP)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aM
	}
	bE = dS
	goto aK
aL:
	bF = bE
	goto g
Q:
	aq = o + 12
	P = o + 8
	I = o + 4
	goto R
S:
	m.StepsLeft = b - 1
	Fn8239(m, ap, c, aq, P, I, o, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		p = aq
		q = P
		r = ap
		s = I
		t = c
		u = d
		v = f
		w = i
		x = j
		y = 4
		goto a
	}
	goto T
U:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	ea = m.G0
	bH = 16
	aR = ea - bH
	m.G0 = aR
	m.StepsLeft = b - 1
	bI = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bI
	eb = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	m.StepsLeft = b - 1
	bJ = Fn10861(m, eb)
	a = m.M
	b = m.StepsLeft
	m.G0 = aR + bH
	if d != 2 {
		goto aN
	}
	bK = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(f+80))) = bK
	ec = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if ec == 0 {
		bW = bJ
		bX = P
		bY = ar
		bZ = I
		b0 = c
		b1 = d
		b2 = f
		b3 = i
		b4 = j
		goto ag
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	as = base.B2i32(bJ != 0)
	at = ed
	au = ar
	goto V
aN:
	bK = d
	goto aO
W:
	ef = m.G1
	if ef == 2 {
		goto aP
	}
	av = f
	aS = c
	aT = at
	aU = j
	aV = i
	aW = au
	aX = as
aQ:
	er = m.G1
	es = m.G1
	if es == 2 {
		goto aR
	}
	bL = 0
aS:
	if base.B2i32(er == 0)|base.B2i32(bL == 0) != 0 {
		goto aT
	}
	bM = av
aU:
	eB = m.G1
	if eB == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eL = m.G1
	if eL == 1 {
		p = as
		q = at
		r = au
		s = I
		t = c
		u = d
		v = f
		w = i
		x = j
		y = 5
		goto a
	}
	bO = bN
	goto X
aP:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 28
	ej = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	el = *(*int32)(unsafe.Add(a, uint32(F)+4))
	em = *(*int32)(unsafe.Add(a, uint32(F)+8))
	en = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(F)+24))
	av = ek
	aS = el
	aT = em
	aU = en
	aV = eo
	aW = ep
	aX = eq
	goto aQ
aW:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(G))) = av
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = aX
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 28
	bN = 0
	goto h
aR:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bL = ey
	goto aS
aT:
	m.StepsLeft = b - 1
	ez = Fn10939(m, av, aS, aT, aU, aV, aW, aX)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto aW
	}
	bM = ez
	goto aU
aV:
	bN = bM
	goto h
Y:
	m.G0 = o + 16
	m.StepsLeft = b
	return aY
aa:
	eO = m.G1
	if eO == 2 {
		goto aX
	}
	ax = aw
	a8 = 1
	a9 = -1
aY:
	eW = m.G1
	if eW == 2 {
		goto aZ
	}
	ba = 0
a0:
	e3 = m.G1
	bS = 0
	if base.B2i32(e3 == bS)|base.B2i32(ba == bS) != 0 {
		goto a1
	}
	bb = ax
a2:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(ba == 1) != 0 {
		goto a3
	}
a4:
	e8 = m.G1
	if e8 == 0 {
		goto a5
	}
a6:
	fi = m.G1
	if fi == 1 {
		p = aw
		q = aZ
		r = a0
		s = a1
		t = a2
		u = a3
		v = a4
		w = a5
		x = a6
		y = 6
		goto a
	}
	goto ab
aX:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	eU = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ax = eT
	a8 = eU
	a9 = eV
	goto aY
i:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bV
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bU
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = a9
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 12
	goto a6
aZ:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ba = e2
	goto a0
a1:
	m.StepsLeft = b - 1
	e4 = Fn10881(m, ax, a8, a9)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		bU = ax
		bV = 0
		goto i
	}
	bb = e4
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5273(m, bb)
	a = m.M
	b = m.StepsLeft
	bT = 1
	e7 = m.G1
	if e7 == bT {
		bU = bb
		bV = bT
		goto i
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn5140(m, J, 25282722)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		p = Q
		q = R
		r = J
		s = S
		t = T
		u = U
		v = V
		w = W
		x = X
		y = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	b5 = 0
	fo = m.G1
	if fo == 2 {
		goto a7
	}
	bd = 25346769
	ay = b5
a8:
	fv = m.G1
	if fv == 2 {
		goto a9
	}
	b7 = b5
ba:
	fC = m.G1
	if fC == 0 {
		goto bb
	}
bc:
	fE = m.G1
	b9 = 0
	if base.B2i32(fE == b9)|base.B2i32(b7 == b9) != 0 {
		goto bd
	}
be:
	fG = m.G1
	if fG == 0 {
		goto bf
	}
bg:
	fQ = m.G1
	if fQ == 1 {
		p = bW
		q = bX
		r = bY
		s = bZ
		t = b0
		u = b1
		v = b2
		w = b3
		x = b4
		y = 8
		goto a
	}
	goto ai
a7:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(b6)))
	fu = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	bd = ft
	ay = fu
	goto a8
bh:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = bd
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ay
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 8
	goto bg
a9:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	b7 = fB
	goto ba
bb:
	fD = m.G0
	b8 = fD - 16
	m.G0 = b8
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = ay
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5127(m, bd, ay)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bh
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8381(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bG, bH, bI, bJ, bK, t, bL, bM, bN, bO, bP, bQ, bR, d, s int32
	var aK, F, G, aL, ak, bS, bT, bU, bV, bW, bX, bY, e, bZ, aM, H int32
	var x, b0, aN, al, b1, aO, am, b2, b3, b4, b5, b6, an, b7, b8, b9 int32
	var I, aP, aQ, ca, cb, cc, cd, ce, cf, cg, aR, ch, ci, aS, ao, r int32
	var cj, ap, aT, aq, aU, aV, ck, y, aW, cl, ar, as, cm, cn, at, aX int32
	var aY, co, aZ, a0, cp, au, cq, a1, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, av, cA, cB, cC, cD, cE, a2, cF, J, K, cG, a3, a4, L, a5 int32
	var N, a6, z, cH, cI, cJ, O, cK, a7, cL, cM, a8, P, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, cN, bi, bj, cO, bk, g, bl, bm, bn, bo int32
	var f, h, cP, cQ, bp, cR, p, c, cS, cT, Q, cU, cV, cW, aw, cX int32
	var cY, R, cZ, c0, c1, ax, c2, c3, S, c4, c5, c6, ay, c7, c8, T int32
	var c9, da, db, az, dc, dd, U, de, df, dg, aA, dh, di, V, dj, dk int32
	var dl, W, dm, dn, do, X, A, dp, aB, dq, dr, ds, dt, du, B, dv int32
	var dw, dx, dy, dz, Y, bq, Z, br, bs, dA, dB, dC, dD, dE, dF, dG int32
	var aC, dH, dI, bt, C, aD, bu, bv, dJ, bw, aa, ab, dK, ac, dL, dM int32
	var dN, bx, ad, ae, dO, by, dP, bz, dQ, dR, bA, bB, bC, bD, dS, dT int32
	var dU, dV, dW, dX, D, dY, dZ, d0, d1, d2, aE, af, d3, d4, ag, d5 int32
	var d6, d7, aF, ah, d8, d9, ai, ea, eb, ec, E, bE, ed, ee, w, ef int32
	var eg, eh, ei, aj, ej, ek, el, aG, aH, em, en, aI, eo, ep, q, eq int32
	var aJ, bF, er, i, j, k, l, n, o, es, et, eu, ev, ew, ex, u int32
	var ey, ez, eA int32
	_ = cr
	v = 0
	bG = m.G1
	if bG == 2 {
		goto i
	}
	d = l0
	s = l1
	aK = v
	F = v
	G = v
	aL = v
	ak = v
j:
	bS = m.G1
	if bS == 2 {
		goto k
	}
	e = v
l:
	bZ = m.G1
	if bZ == 0 {
		goto m
	}
	H = aK
	x = aL
n:
	b0 = m.G1
	if H != 0 {
		goto o
	}
	aN = 1
p:
	al = 0
	b1 = m.G1
	if base.B2i32(b1 == al)|base.B2i32(e == al) != 0 {
		goto q
	}
	aO = al
r:
	if aO != 0 {
		goto s
	}
t:
	cE = m.G1
	if cE == 0 {
		goto u
	}
	J = H
	K = ak
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
	a4 = J
	L = F
	a5 = x
x:
	N = a4
	a6 = G
	z = a5
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto z
	}
	O = a6
A:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	cM = m.G1
	if cM == 0 {
		goto D
	}
	bb = N
	bc = O
	bd = z
E:
	be = bb
	bf = L
	bg = bc
	bh = bd
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	bk = be
	g = bf
	bl = bh
	bm = K
H:
	bn = bk
	bo = bg
	f = bl
	h = bm
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto J
	}
	p = bn
	c = bo
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	Q = p
M:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
O:
	cW = m.G1
	if cW == 0 {
		q = c
		goto b
	}
	aw = Q
P:
	cX = m.G1
	if cX == 0 {
		goto Q
	}
	R = aw
R:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	c1 = m.G1
	if c1 == 0 {
		q = c
		goto b
	}
	ax = R
U:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
	S = ax
W:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	c6 = m.G1
	if c6 == 0 {
		q = c
		goto b
	}
	ay = S
Z:
	c7 = m.G1
	if c7 == 0 {
		goto aa
	}
	T = ay
ab:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
ad:
	db = m.G1
	if db == 0 {
		q = c
		goto b
	}
	az = T
ae:
	dc = m.G1
	if dc == 0 {
		goto af
	}
	U = az
ag:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
ai:
	dg = m.G1
	if dg == 0 {
		q = c
		goto b
	}
	aA = U
aj:
	dh = m.G1
	if dh == 0 {
		goto ak
	}
	V = aA
al:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
an:
	dl = m.G1
	if dl == 0 {
		q = c
		goto b
	}
	W = V
ao:
	dm = m.G1
	if dm == 0 {
		goto ap
	}
	X = W
	A = c
aq:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
as:
	d2 = m.G1
	if d2 == 0 {
		q = A
		goto b
	}
	aE = X
	af = A
at:
	d3 = m.G1
	if d3 == 0 {
		goto au
	}
	ag = aE
av:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 9) != 0 {
		goto aw
	}
ax:
	d7 = m.G1
	if d7 == 0 {
		q = af
		goto b
	}
	aF = ag
	ah = af
ay:
	d8 = m.G1
	if d8 == 0 {
		goto az
	}
	ai = aF
aA:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
aC:
	ec = m.G1
	if ec == 0 {
		q = ah
		goto b
	}
	E = ai
	bE = ah
aD:
	ed = m.G1
	if ed == 0 {
		goto aE
	}
	w = bE
aF:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 11) != 0 {
		goto aG
	}
aH:
	eh = m.G1
	if eh == 0 {
		goto aI
	}
	aj = E
aJ:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 12) != 0 {
		goto aK
	}
aL:
	el = m.G1
	if el == 0 {
		q = w
		goto b
	}
	aG = aj
	aH = w
aM:
	em = m.G1
	if em == 0 {
		goto aN
	}
	aI = aG
aO:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 13) != 0 {
		goto aP
	}
aQ:
	q = aH
b:
	eq = m.G1
	if eq == 0 {
		goto aR
	}
c:
	m.StepsLeft = b
	return
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 28
	bK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+24))
	d = bL
	s = bM
	aK = bN
	F = bR
	G = bO
	aL = bP
	ak = bQ
	goto j
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = o
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 28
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
	e = bY
	goto l
m:
	if s == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s+32)))
	H = base.B2i32(aM == 0)
	x = aM
	goto n
o:
	aN = b0
	goto p
q:
	aO = aN
	goto r
s:
	am = 0
	b2 = m.G1
	if b2 == 2 {
		goto aS
	}
	I = x
	aP = am
	aQ = am
aT:
	ca = m.G1
	if ca == 2 {
		goto aU
	}
	aR = am
aV:
	ch = m.G1
	if ch == 0 {
		goto aW
	}
	ao = aP
	r = aQ
aX:
	cj = m.G1
	if cj == 0 {
		goto aY
	}
	au = ao
aZ:
	cq = m.G1
	a1 = 0
	if base.B2i32(cq == a1)|base.B2i32(aR == a1) != 0 {
		goto a0
	}
e:
	ct = m.G1
	if ct == 0 {
		goto a1
	}
f:
	cD = m.G1
	if cD == 1 {
		i = H
		j = F
		k = G
		l = x
		n = ak
		o = 0
		goto a
	}
	goto t
aS:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	b8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	I = b7
	aP = b9
	aQ = b8
	goto aT
a2:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	goto f
aU:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aR = cg
	goto aV
aW:
	ci = m.G0
	aS = ci - 16
	m.G0 = aS
	ao = base.B2i32(I == 0)
	r = aS
	goto aX
aY:
	if ao != 0 {
		goto e
	}
	ap = 0
	aT = *(*int32)(unsafe.Add(a, _consts[63]))
	if aT == ap {
		goto a3
	}
	y = aT
a4:
	aW = y + 156
	if y != 0 {
		goto a5
	}
a6:
	ar = y
	as = aW
g:
	m.StepsLeft = b - 1
	cm = Fn5645(m, ar)
	a = m.M
	b = m.StepsLeft
	at = as
	aX = cm
a7:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	aY = *(*int32)(unsafe.Add(a, uint32(at)))
	if aY != 0 {
		goto a8
	}
	aZ = 0
a9:
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+13)) = uint16(a0)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(a0)
	cp = aZ & 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(cp)
	au = r + 4
	goto aZ
ba:
	cn = *(*int32)(unsafe.Add(a, uint32(y+328)))
	at = aW
	aX = cn
	goto a7
a3:
	m.StepsLeft = b - 1
	aq = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	aU = 156
	if aq == 0 {
		ar = ap
		as = aU
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if aV == 0 {
		ar = ap
		as = aU
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	y = ck
	goto a4
a5:
	cl = *(*int32)(unsafe.Add(a, _consts[76]))
	if cl == 0 {
		goto ba
	}
	goto a6
a8:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aY+8))))
	aZ = co
	goto a9
a0:
	m.StepsLeft = b - 1
	cr = Fn9485(m, I, 2845, au)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto a2
	}
	goto e
a1:
	m.G0 = r + 16
	goto f
u:
	a2 = s + 20
	cF = *(*int32)(unsafe.Add(a, uint32(a2)))
	J = base.B2i32(cF == 0)
	K = a2
	goto v
w:
	if J != 0 {
		be = J
		bf = F
		bg = G
		bh = x
		goto F
	}
	a3 = 0
	a4 = a3
	L = s + 16
	a5 = a3
	goto x
z:
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	cJ = *(*int32)(unsafe.Add(a, uint32(z+cI)))
	O = cJ
	goto A
B:
	m.StepsLeft = b - 1
	Fn5734(m, d, O)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cL = m.G1
	if cL == a7 {
		i = N
		j = L
		k = O
		l = z
		n = K
		o = a7
		goto a
	}
	goto C
D:
	a8 = z + 4
	P = N + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	ba = base.B2i32(uint32(P) < uint32(a9))
	if uint32(P) < uint32(a9) {
		N = P
		a6 = ba
		z = a8
		goto y
	}
	bb = P
	bc = ba
	bd = a8
	goto E
G:
	bi = s + 8
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	cO = base.B2i32(bj == 0)
	if bj == 0 {
		goto c
	}
	bk = cO
	g = bi
	bl = 24
	bm = 0
	goto H
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bp = f + cQ
	cR = *(*int32)(unsafe.Add(a, uint32(bp-24)))
	p = bp
	c = cR
	goto K
L:
	switch c {
	case 0:
	case 1:
		W = p
		goto ao
	case 2:
		aA = p
		goto aj
	case 3:
		aE = p
		af = c
		goto at
	case 4:
		aF = p
		ah = c
		goto ay
	case 5:
		aw = p
		goto P
	case 6:
		ax = p
		goto U
	case 7:
		ay = p
		goto Z
	case 8:
		az = p
		goto ae
	case 9:
		E = p
		bE = c
		goto aD
	case 10:
		aG = p
		aH = c
		goto aM
	default:
		q = c
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = cT
	goto M
N:
	m.StepsLeft = b - 1
	Fn5734(m, d, Q)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = Q
		j = g
		k = c
		l = f
		n = h
		o = 2
		goto a
	}
	goto O
Q:
	cY = *(*int32)(unsafe.Add(a, uint32(aw)))
	R = cY
	goto R
S:
	m.StepsLeft = b - 1
	Fn5734(m, d, R)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = R
		j = g
		k = c
		l = f
		n = h
		o = 3
		goto a
	}
	goto T
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	S = c3
	goto W
X:
	m.StepsLeft = b - 1
	Fn5734(m, d, S)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = S
		j = g
		k = c
		l = f
		n = h
		o = 4
		goto a
	}
	goto Y
aa:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	T = c8
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5734(m, d, T)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = T
		j = g
		k = c
		l = f
		n = h
		o = 5
		goto a
	}
	goto ad
af:
	dd = *(*int32)(unsafe.Add(a, uint32(az+4)))
	U = dd
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5734(m, d, U)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		i = U
		j = g
		k = c
		l = f
		n = h
		o = 6
		goto a
	}
	goto ai
ak:
	di = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	V = di
	goto al
am:
	m.StepsLeft = b - 1
	Fn5734(m, d, V)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		i = V
		j = g
		k = c
		l = f
		n = h
		o = 7
		goto a
	}
	goto an
ap:
	dn = *(*int32)(unsafe.Add(a, uint32(W)))
	do = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = do
	A = dn
	goto aq
ar:
	aB = 0
	dq = m.G1
	if dq == 2 {
		goto bb
	}
	Y = d
	bq = A
	Z = X
	br = aB
	bs = aB
bc:
	dA = m.G1
	if dA == 2 {
		goto bd
	}
	aC = aB
be:
	dH = m.G1
	if dH == 0 {
		goto bf
	}
	bt = bs
bg:
	C = bq
	aD = Z
	bu = br
	bv = bt
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto bi
	}
	aa = bu
	ab = bv
bj:
	dK = m.G1
	ac = 0
	dL = m.G1
	if base.B2i32(aa&base.B2i32(dK == ac) == ac)&(base.B2i32(dL == ac)|base.B2i32(aC == ac)) != 0 {
		goto bk
	}
bl:
	dN = m.G1
	if dN == 0 {
		goto bm
	}
	ad = aa
	ae = ab
bn:
	dO = m.G1
	by = 0
	if ad&base.B2i32(dO == by) == by {
		goto bo
	}
bp:
	dR = m.G1
	if dR == 0 {
		goto bq
	}
d:
	d1 = m.G1
	if d1 == 1 {
		i = X
		j = g
		k = A
		l = f
		n = h
		o = 8
		goto a
	}
	goto as
bb:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(B)))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Y = dv
	bq = dw
	Z = dx
	br = dz
	bs = dy
	goto bc
h:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bD
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bB
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	goto d
bd:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aC = dG
	goto be
bf:
	dI = base.B2i32(Z <= 0)
	if Z <= 0 {
		goto d
	}
	bt = dI
	goto bg
bi:
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = base.B2i32(bw == 0)
	ab = bw
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5734(m, Y, ab)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bB = aa
		bC = ab
		bD = 0
		goto h
	}
	goto bl
bm:
	bx = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ad = base.B2i32(bx == 0)
	ae = bx
	goto bn
bo:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aC == 1) != 0 {
		goto br
	}
bs:
	goto bp
br:
	m.StepsLeft = b - 1
	Fn5734(m, Y, ae)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dQ = m.G1
	if dQ == bz {
		bB = ad
		bC = ae
		bD = bz
		goto h
	}
	goto bs
bq:
	bA = aD - 1
	if bA != 0 {
		C = C + 12
		aD = bA
		bu = ad
		bv = ae
		goto bh
	}
	goto d
au:
	d4 = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	ag = d4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5734(m, d, ag)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = ag
		j = g
		k = af
		l = f
		n = h
		o = 9
		goto a
	}
	goto ax
az:
	d9 = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	ai = d9
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5734(m, d, ai)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		i = ai
		j = g
		k = ah
		l = f
		n = h
		o = 10
		goto a
	}
	goto aC
aE:
	ee = *(*int32)(unsafe.Add(a, uint32(E)))
	w = ee
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5734(m, d, w)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		i = E
		j = g
		k = w
		l = f
		n = h
		o = 11
		goto a
	}
	goto aH
aI:
	ei = *(*int32)(unsafe.Add(a, uint32(E+16)))
	aj = ei
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5734(m, d, aj)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		i = aj
		j = g
		k = w
		l = f
		n = h
		o = 12
		goto a
	}
	goto aL
aN:
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = en
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5734(m, d, aI)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		i = aI
		j = g
		k = aH
		l = f
		n = h
		o = 13
		goto a
	}
	goto aQ
aR:
	aJ = h + 1
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	er = base.B2i32(uint32(aJ) < uint32(bF))
	if uint32(aJ) < uint32(bF) {
		bn = er
		bo = q
		f = f + 56
		h = aJ
		goto I
	}
	goto c
	goto c
}
func Fn8549(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bw, bx, by, bz, bA, e, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, d, i, aD, aE, ah, ai, aF, aG, aH, aj, ak, bM, bN, bO int32
	var bP, bQ, bR, bS, z, bT, bU, al, aI, bV, bW, bX, am, aJ, an, I int32
	var f, l, aK, bY, p, c, aL, aM, aN, ao, bZ, aO, aP, J, ap, b0 int32
	var b1, b2, K, q, A, L, b3, aQ, b4, b5, aR, b6, n, b7, aS, aT int32
	var aU, aq, aV, N, O, aW, aX, aY, aZ, a0, ar, as, at, j, B, C int32
	var b8, b9, ca, cb, P, D, E, cc, cd, a1, ce, au, cf, Q, cg, av int32
	var aw, ch, ci, cj, R, F, r, ck, cl, S, cm, cn, o, co, ax, cp int32
	var cq, cr, a2, cs, ct, cu, k, s, a3, a4, T, U, G, ay, H, a5 int32
	var a6, V, W, az, a7, a8, a9, ba, bb, t, u, v, w, x, y, cv int32
	var aA, bc, bd, cw, cx, be, cy, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, cz, aB, bp, bq, br, bs, aC, bt, bu, bv, cA, cB, cC, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, cD, cE, cF, cG, cH, cI, g, cJ int32
	var cK, cL int32
	h = 0
	bw = m.G1
	if bw == 2 {
		goto d
	}
	d = l0
	i = l1
	aD = h
	aE = h
	ah = h
	ai = h
	aF = h
	aG = h
	aH = h
	aj = h
	ak = h
e:
	bM = m.G1
	if bM == 2 {
		goto f
	}
	z = h
g:
	bT = m.G1
	if bT == 0 {
		goto h
	}
	an = aD
	I = aE
	f = aF
	l = aG
	aK = aH
i:
	bY = m.G1
	if bY == 0 {
		goto j
	}
	p = ak
k:
	c = an
	aL = I
	aM = ah
	aN = ai
	ao = aj
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto m
	}
	K = aL
	q = aM
	A = aN
	L = ao
n:
	b3 = m.G1
	aQ = 0
	if base.B2i32(b3 == aQ)|base.B2i32(z == aQ) != 0 {
		goto o
	}
	aR = K
p:
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	aX = c
	aY = aR
	aZ = A
	a0 = L
r:
	ar = aX
	as = aY
	at = q
	j = aZ
	B = a0
	C = p
c:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	P = ar
	D = as
	E = at
t:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(z == 1) != 0 {
		goto u
	}
	au = P
v:
	cf = m.G1
	if cf != 0 {
		goto w
	}
	Q = base.B2i32(au == 0)
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
	R = Q
	F = D
	r = E
z:
	ck = m.G1
	if ck == 0 {
		goto A
	}
	S = i
B:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(z == 2) != 0 {
		goto C
	}
D:
	o = S
E:
	co = m.G1
	if co == 0 {
		goto F
	}
	a7 = R
	a8 = F
	a9 = r
	ba = j
	bb = f
G:
	t = o
	u = a7
	v = a8
	w = a9
	x = ba
	y = bb
a:
	cv = m.G1
	if cv == 0 {
		goto H
	}
	bg = d
	bh = u
I:
	bi = bg
	bj = t
	bk = bh
	bl = v
	bm = w
	bn = x
	bo = y
J:
	cz = m.G1
	if cz == 0 {
		goto K
	}
	aB = bi
	bp = bj
	bq = bk
	br = bl
	bs = bm
	aC = bn
	bt = bo
	bu = B
	bv = C
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(z == 3) != 0 {
		goto M
	}
N:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	m.StepsLeft = b
	return
d:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 44
	bA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bB
	i = bL
	aD = bC
	aE = bD
	ah = bE
	ai = bF
	aF = bG
	aG = bH
	aH = bI
	aj = bJ
	ak = bK
	goto e
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = ag
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = af
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 44
	m.StepsLeft = b
	return
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	z = bS
	goto g
h:
	bU = m.G0
	al = bU - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	aI = *(*int32)(unsafe.Add(a, _consts[71]))
	if aI != 0 {
		goto P
	}
Q:
	am = *(*int32)(unsafe.Add(a, uint32(d+68)))
	aJ = *(*int32)(unsafe.Add(a, uint32(am)))
	an = aJ
	I = base.B2i32(aJ == am)
	f = am
	l = al
	aK = d - -64
	goto i
P:
	bV = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(bW+320))) = uint8(bX)
	goto Q
j:
	if I != 0 {
		ar = an
		as = I
		at = ah
		j = ai
		B = aj
		C = ak
		goto c
	}
	p = d + 84
	goto k
m:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = 4
	J = c + aP
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(aO+aP))) = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO
	b0 = base.B2i32(c == 12)
	if c == 12 {
		ar = c
		as = b0
		at = J
		j = ap
		B = ao
		C = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	b1 = *(*int32)(unsafe.Add(a, uint32(c-8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	K = b2
	q = J
	A = b1
	L = l + 12
	goto n
o:
	m.StepsLeft = b - 1
	b4 = Fn9464(m, K, A, L)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		X = d
		Y = i
		Z = c
		aa = K
		ab = q
		ac = A
		ad = f
		ae = L
		af = p
		ag = 0
		goto b
	}
	aR = b4
	goto p
q:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	aS = base.B2i32(b7 != 1)
	if aS == 0 {
		goto R
	}
	aq = aS
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	aV = n + 4
	N = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	*(*int32)(unsafe.Add(a, uint32(aV))) = c
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = base.B2i32(f != O)
	if f != O {
		c = O
		aL = aW
		aM = q
		aN = N
		ao = aq
		goto l
	}
	aX = O
	aY = aW
	aZ = N
	a0 = aq
	goto r
R:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = base.B2i32(aT == n)
	if aT == n {
		aB = d
		bp = i
		bq = c
		br = n
		bs = q
		aC = A
		bt = f
		bu = aU
		bv = p
		goto L
	}
	aq = aU
	goto S
s:
	b9 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+84)))
	P = cb
	D = b9
	E = l + 8
	goto t
u:
	m.StepsLeft = b - 1
	cd = Fn9464(m, P, D, E)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	ce = m.G1
	if ce == a1 {
		X = d
		Y = i
		Z = P
		aa = D
		ab = E
		ac = j
		ad = f
		ae = B
		af = C
		ag = a1
		goto b
	}
	au = cd
	goto v
w:
	Q = au
	goto x
y:
	if Q != 0 {
		t = i
		u = Q
		v = D
		w = E
		x = j
		y = f
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aw = av + 8
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(av)))
	R = base.B2i32(cj != av)
	F = aw
	r = ch
	goto z
A:
	if R != 0 {
		o = i
		goto E
	}
	cl = *(*int32)(unsafe.Add(a, uint32(i+4)))
	S = cl
	goto B
C:
	m.StepsLeft = b - 1
	Fn8567(m, d, S)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		X = d
		Y = S
		Z = R
		aa = F
		ab = r
		ac = j
		ad = f
		ae = B
		af = C
		ag = 2
		goto b
	}
	goto D
F:
	ax = *(*int32)(unsafe.Add(a, _consts[71]))
	if ax != 0 {
		goto T
	}
U:
	if r&1 != 0 {
		bi = d
		bj = o
		bk = ax
		bl = F
		bm = r
		bn = j
		bo = f
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[71]))
	if a2 != 0 {
		goto V
	}
W:
	k = d + 72
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s == k {
		t = o
		u = s
		v = F
		w = r
		x = j
		y = k
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = 4
	T = *(*int32)(unsafe.Add(a, uint32(s+a4)))
	*(*int32)(unsafe.Add(a, uint32(a3+a4))) = T
	*(*int32)(unsafe.Add(a, uint32(T))) = a3
	U = s - 8
	if U == 0 {
		t = o
		u = s
		v = U
		w = T
		x = j
		y = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 3
	G = d + 72
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if k == ay {
		t = o
		u = ay
		v = U
		w = T
		x = G
		y = k
		goto a
	}
	H = ay
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = 4
	V = *(*int32)(unsafe.Add(a, uint32(H+a6)))
	*(*int32)(unsafe.Add(a, uint32(a5+a6))) = V
	*(*int32)(unsafe.Add(a, uint32(V))) = a5
	W = H - 8
	if W == 0 {
		t = o
		u = H
		v = W
		w = V
		x = G
		y = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 3
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if k != az {
		H = az
		goto X
	}
	a7 = az
	a8 = W
	a9 = V
	ba = G
	bb = k
	goto G
T:
	cp = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(cq+320))) = uint8(cr)
	goto U
V:
	cs = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(ct+320))) = uint8(cu)
	goto W
H:
	aA = *(*int32)(unsafe.Add(a, _consts[71]))
	bc = 0
	bd = base.B2i32(aA == bc)
	if bd == bc {
		goto Y
	}
	bf = bd
Z:
	bg = bf
	bh = aA
	goto I
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+12)))
	be = cx + 320
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cy)
	bf = be
	goto Z
K:
	m.G0 = l + 16
	m.StepsLeft = b
	return
M:
	m.StepsLeft = b - 1
	Fn8567(m, aB, aC)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		X = aB
		Y = bp
		Z = bq
		aa = br
		ab = bs
		ac = aC
		ad = bt
		ae = bu
		af = bv
		ag = 3
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bK, bL, bM, bN, bO, u, bP, bQ, bR, bS, bT, bU, e, d, aX int32
	var N, aY, ar, bV, bW, bX, bY, bZ, b0, b1, f, b2, b3, aZ, b4, D int32
	var c, b5, O, b6, a0, b7, b8, as, b9, E, F, ca, cb, cc, G, at int32
	var au, P, cd, a1, a2, Q, a3, a4, av, R, aw, ce, ax, cf, cg, ch int32
	var ci, cj, S, ck, cl, cm, cn, v, T, a5, a6, co, cp, cq, cr, cs int32
	var ct, cu, H, cv, cw, a7, cx, U, s, cy, a8, cz, a9, cA, cB, ba int32
	var cC, cD, bb, V, cE, cF, bc, cG, W, cH, cI, cJ, cK, z, cL, cM int32
	var cN, cO, X, Y, cP, cQ, cR, cS, cT, cU, Z, cV, cW, cX, bd, be int32
	var cY, bf, I, J, K, cZ, ay, az, aA, c0, c1, c2, bg, bh, q, aB int32
	var c3, c4, w, L, c5, c6, c7, c8, c9, da, aa, db, dc, dd, de, ab int32
	var aC, aD, aE, df, dg, dh, di, dj, dk, dl, dm, bi, bj, dn, do, bk int32
	var dp, dq, dr, ds, dt, du, dv, ac, dw, dx, dy, bl, dz, ad, dA, dB int32
	var dC, g, bm, dD, ae, dE, dF, dG, dH, dI, dJ, dK, dL, dM, af, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, bn, bo, dV, dW, bp, dX, dY, dZ, d0 int32
	var d1, d2, bq, d3, d4, d5, d6, d7, br, d8, bs, t, d9, ea, eb, A int32
	var ec, bt, ed, ag, aF, ee, ef, eg, bu, B, bv, ah, aG, eh, bw, bx int32
	var by, aH, bz, bA, ai, aj, bB, ei, ej, ak, ek, el, em, aI, en, aJ int32
	var bC, al, aK, aL, aM, aN, eo, bD, bE, am, aO, aP, ep, eq, er, an int32
	var ao, es, et, eu, aQ, bF, bG, bH, ap, bI, ev, ew, aR, aS, ex, ey int32
	var ez, h, i, j, k, l, n, o, eA, eB, eC, eD, eE, eF, x, eG int32
	var eH, eI int32
	var eJ, y, aT, aq, r, aU, aV, aW, bJ, p int64
	C = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	e = l0
	d = l1
	aX = C
	N = C
	aY = C
	ar = C
	y = 0
k:
	bV = m.G1
	if bV == 2 {
		goto l
	}
	f = C
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	D = aX
	c = aY
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	O = ar
q:
	b6 = m.G1
	a0 = 0
	if base.B2i32(b6 == a0)|base.B2i32(f == a0) != 0 {
		goto r
	}
	as = N
s:
	b9 = m.G1
	if b9 == 0 {
		I = D
		J = as
		K = O
		goto e
	}
	E = as
	F = O
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	av = D
	R = E
	aw = F
v:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	bf = R
x:
	I = av
	J = bf
	K = aw
e:
	cZ = m.G1
	if cZ == 0 {
		goto y
	}
	ay = I
	az = J
	aA = K
	aq = y
z:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	bg = az
B:
	bh = ay
	q = aA
	r = aq
	aB = bg
C:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
	w = bh
	L = aB
E:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	ad = e
G:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	g = L
I:
	bm = 1
	dD = m.G1
	if dD != 0 {
		goto J
	}
	ae = base.B2i32(g&bm == 0)
K:
	dE = m.G1
	if ae|dE == 0 {
		t = g >> (uint(bm) % 32)
		goto L
	}
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
	bs = ae
N:
	t = bs
L:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
	A = w
P:
	ec = m.G1
	if ec == 0 {
		goto Q
	}
	ag = t
	aF = d
R:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
T:
	eg = m.G1
	if eg == 0 {
		goto U
	}
	bu = ag
	B = aF
	bv = A
	ah = g
	aG = q
	aU = r
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
	bA = bu
	ai = bv
	aj = aG
X:
	bB = bA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = m.G1
	if ei == 0 {
		goto Z
	}
	ak = bB
aa:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	aI = ak
ac:
	en = m.G1
	if en == 0 {
		goto ad
	}
	bC = aI
ae:
	al = bC
	aK = B
	aL = ai
	aM = ah
	aN = aj
	aV = aU
f:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	bD = al
	bE = aK
	am = aL
	aO = aM
	aP = aN
	aW = aV
ag:
	ep = m.G1
	if ep == 0 {
		goto ah
	}
	an = bD
	ao = bE
ai:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 9) != 0 {
		goto aj
	}
ak:
	eu = m.G1
	if eu == 0 {
		goto al
	}
	aQ = an
	bF = ao
	bG = am
	bH = aO
	ap = c
	bI = aP
	bJ = aW
am:
	ev = m.G1
	if ev == 0 {
		goto an
	}
	aR = aQ
	aS = bF
ao:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
aq:
	ez = m.G1
	if ez == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+20))
	eJ = *(*int64)(unsafe.Add(a, uint32(u)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bP
	d = bU
	aX = bQ
	N = bR
	aY = bS
	ar = bT
	y = eJ
	goto k
a:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = o
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = p
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 32
	m.StepsLeft = b
	return 0
l:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	f = b1
	goto m
n:
	b3 = m.G0
	aZ = b3 - 48
	m.G0 = aZ
	b4 = *(*int32)(unsafe.Add(a, _consts[90]))
	D = base.B2i32(b4 != e)
	c = aZ
	goto o
p:
	if D != 0 {
		E = N
		F = ar
		goto t
	}
	O = 27869140
	goto q
r:
	m.StepsLeft = b - 1
	b7 = Fn8582(m)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		h = e
		i = d
		j = D
		k = N
		l = c
		n = O
		p = y
		o = 0
		goto a
	}
	as = b7
	goto s
u:
	if e == 0 {
		P = E
		goto d
	}
	if e&3 != 0 {
		P = E
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if cb&31 != 12 {
		P = E
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	G = cc & -2
	at = G
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 27869076 {
		goto at
	}
	au = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if au != 0 {
		at = au
		goto as
	}
	P = au
d:
	aT = base.I64_extend_i32_u(d) + 1
	cd = base.B2i32(1073741822 < uint32(d))
	if 1073741822 < uint32(d) {
		ay = cd
		az = P
		aA = F
		aq = aT
		goto z
	}
	a1 = 1
	a2 = base.I32_wrap_i64(aT) << (uint(a1) % 32)
	bh = a2
	q = F
	r = aT
	aB = a2 | a1
	goto C
at:
	Q = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if Q == 0 {
		bD = e
		bE = d
		am = G
		aO = Q
		aP = F
		aW = y
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G+56)))
	a4 = base.B2i32(G != 27869176)
	if G != 27869176 {
		I = a4
		J = Q
		K = a3
		goto e
	}
	av = a4
	R = Q
	aw = a3
	goto v
w:
	ax = 0
	cf = m.G1
	if cf == 2 {
		goto au
	}
	v = R
	T = e
	a5 = ax
	a6 = ax
av:
	co = m.G1
	if co == 2 {
		goto aw
	}
	H = ax
ax:
	cv = m.G1
	if cv == 0 {
		goto ay
	}
	U = a5
	s = a6
az:
	cy = m.G1
	if U != 0 {
		goto aA
	}
	a8 = 1
aB:
	if a8 == 0 {
		goto b
	}
	cz = m.G1
	a9 = 0
	if base.B2i32(cz == a9)|base.B2i32(H == a9) != 0 {
		goto aC
	}
	ba = U
aD:
	cC = m.G1
	if cC == 0 {
		goto aE
	}
	V = ba
aF:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(H == 1) != 0 {
		goto aG
	}
	W = V
aH:
	cH = m.G1
	if cH == 0 {
		goto aI
	}
aJ:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(H == 2) != 0 {
		goto aK
	}
	z = W
aL:
	cL = m.G1
	if cL == 0 {
		goto aM
	}
aN:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(H == 3) != 0 {
		goto aO
	}
b:
	cO = m.G1
	if cO == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = 1
	cY = m.G1
	if cY == be {
		h = e
		i = d
		j = av
		k = R
		l = c
		n = aw
		p = y
		o = be
		goto a
	}
	bf = bd
	goto x
au:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	cl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	v = ck
	T = cn
	a5 = cl
	a6 = cm
	goto av
c:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = Y
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = s
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	bd = 0
	goto g
aw:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	H = cu
	goto ax
ay:
	cw = m.G0
	a7 = cw - 32
	m.G0 = a7
	cx = *(*int32)(unsafe.Add(a, uint32(v+2500)))
	U = cx
	s = a7
	goto az
aA:
	a8 = cy
	goto aB
aC:
	m.StepsLeft = b - 1
	cA = Fn8584(m, s, 16, v)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		X = U
		Y = 0
		goto c
	}
	ba = cA
	goto aD
aE:
	cD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(cD) <= 1 {
		goto aQ
	}
	bb = 4
aR:
	V = bb
	goto aF
aQ:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	bb = 5
	goto aR
aG:
	m.StepsLeft = b - 1
	cF = Fn4262(m, s, V, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cG = m.G1
	if cG == bc {
		X = V
		Y = bc
		goto c
	}
	W = cF
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn12735(m, s, 16)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	cJ = Fn8585(m, 27869140, v, W)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		X = W
		Y = 2
		goto c
	}
	z = cJ
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(v))) = z
	if T == 0 {
		goto b
	}
	if z == 0 {
		goto b
	}
	if z&3 != 0 {
		goto b
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5669(m, T, z)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		X = z
		Y = 3
		goto c
	}
	goto b
aP:
	m.G0 = s + 32
	bd = v
	goto g
y:
	if d != 0 {
		bu = e
		B = d
		bv = I
		ah = J
		aG = K
		aU = y
		goto V
	}
	al = 0
	aK = d
	aL = I
	aM = J
	aN = K
	aV = y
	goto f
A:
	m.StepsLeft = b - 1
	c1 = Fn4279(m, aq)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		h = e
		i = d
		j = ay
		k = az
		l = c
		n = aA
		p = aq
		o = 2
		goto a
	}
	bg = c1
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aB
	c4 = *(*int32)(unsafe.Add(a, _consts[91]))
	w = c + 44
	L = c4
	goto E
F:
	c6 = m.G1
	if c6 == 2 {
		goto aS
	}
	ab = e
	aC = L
	aD = 1
	aE = w
aT:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aU
	}
	bi = 0
aV:
	if base.B2i32(df == 0)|base.B2i32(bi == 0) != 0 {
		goto aW
	}
	bk = ab
aX:
	dp = m.G1
	if dp == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dz = m.G1
	if dz == 1 {
		h = e
		i = d
		j = w
		k = L
		l = c
		n = q
		p = r
		o = 3
		goto a
	}
	ad = bl
	goto G
aS:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aa)))
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = db
	aC = dc
	aD = dd
	aE = de
	goto aT
aZ:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bj
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aE
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	bl = 0
	goto h
aU:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bi = dm
	goto aV
aW:
	bj = 0
	m.StepsLeft = b - 1
	dn = Fn10948(m, ab, aC, aD, aE, bj)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aZ
	}
	bk = dn
	goto aX
aY:
	bl = bk
	goto h
H:
	m.StepsLeft = b - 1
	dB = Fn7704(m, ad)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		h = ad
		i = d
		j = w
		k = L
		l = c
		n = q
		p = r
		o = 4
		goto a
	}
	g = dB
	goto I
J:
	ae = ad
	goto K
M:
	dG = m.G1
	if dG == 2 {
		goto a0
	}
	af = g
a1:
	dN = m.G1
	dO = m.G1
	if dO == 2 {
		goto a2
	}
	bn = 0
a3:
	if base.B2i32(dN == 0)|base.B2i32(bn == 0) != 0 {
		goto a4
	}
	bp = af
a5:
	dX = m.G1
	if dX == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		h = ae
		i = d
		j = w
		k = g
		l = c
		n = q
		p = r
		o = 5
		goto a
	}
	bs = br
	goto N
a0:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	af = dM
	goto a1
a7:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bo
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + bq
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = af
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bq
	br = 0
	goto i
a2:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bn = dU
	goto a3
a4:
	bo = 0
	m.StepsLeft = b - 1
	dV = Fn7510(m, af, bo)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a7
	}
	bp = dV
	goto a5
a6:
	br = bp
	goto i
O:
	m.StepsLeft = b - 1
	ea = Fn7461(m, g)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		h = t
		i = d
		j = w
		k = g
		l = c
		n = q
		p = r
		o = 6
		goto a
	}
	A = ea
	goto P
Q:
	if A != 0 {
		aQ = t
		bF = d
		bG = A
		bH = g
		ap = c
		bI = q
		bJ = r
		goto am
	}
	bt = base.B2i32(uint32(t) <= uint32(d))
	if uint32(t) <= uint32(d) {
		al = t
		aK = bt
		aL = A
		aM = g
		aN = q
		aV = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	ed = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = ed
	aF = bt
	goto R
S:
	m.StepsLeft = b - 1
	Fn5099(m, ag, 25284996, c)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		h = ag
		i = aF
		j = A
		k = g
		l = c
		n = q
		p = r
		o = 7
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bw = B | int32(uint32(B)>>1)
	bx = bw | int32(uint32(bw)>>2)
	by = bx | int32(uint32(bx)>>4)
	aH = by | int32(uint32(by)>>8)
	bz = 16
	bA = aH
	ai = aH | int32(uint32(aH)>>(uint(bz)%32))
	aj = aG + bz
	goto X
Z:
	ej = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = ej
	goto aa
ab:
	m.StepsLeft = b - 1
	el = m.T0[ak].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		h = ak
		i = B
		j = ai
		k = ah
		l = c
		n = aj
		p = aU
		o = 8
		goto a
	}
	aI = el
	goto ac
ad:
	aJ = aI & ai
	if uint32(B) < uint32(aJ) {
		bB = aJ
		goto Y
	}
	bC = aJ
	goto ae
af:
	m.G0 = c + 48
	m.StepsLeft = b
	return al
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eq
	er = *(*int32)(unsafe.Add(a, _consts[23]))
	an = c + 32
	ao = er
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5099(m, ao, 25205912, an)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		h = an
		i = ao
		j = am
		k = aO
		l = c
		n = aP
		p = aW
		o = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aQ
	ew = *(*int32)(unsafe.Add(a, _consts[7]))
	aR = ap + 16
	aS = ew
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5099(m, aS, 25284899, aR)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		h = aR
		i = aS
		j = bG
		k = bH
		l = ap
		n = bI
		p = bJ
		o = 10
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bs, bt, bu, bv, bw, w, bx, by, bz, bA, bB, bC, bD, e, d int32
	var c, av, aV, aW, Z, bE, bF, bG, bH, bI, bJ, bK, g, bL, bM, aX int32
	var bN, s, q, bO, aa, bP, aY, bQ, bR, aw, bS, K, A, bT, bU, bV int32
	var L, ax, ay, ab, bW, bX, B, N, O, bY, aZ, bZ, az, b0, b1, b2 int32
	var b3, b4, ac, b5, b6, b7, b8, x, ad, a0, a1, b9, ca, cb, cc, cd int32
	var ce, cf, P, cg, ch, a2, ci, ae, t, cj, a3, ck, a4, cl, cm, a5 int32
	var cn, co, a6, af, cp, cq, a7, cr, ag, cs, ct, cu, cv, C, cw, cx int32
	var cy, cz, ah, ai, cA, cB, cC, cD, cE, cF, aj, cG, cH, cI, a8, a9 int32
	var cJ, ba, bb, cK, bc, bd, h, be, f, cL, Q, aA, u, cM, bf, cN int32
	var cO, cP, bg, cQ, cR, cS, r, cT, cU, bh, R, cV, cW, ak, cX, cY int32
	var cZ, al, c0, c1, c2, v, c3, c4, aB, bi, aC, am, c5, c6, S, T int32
	var c7, bj, aD, an, aE, c8, c9, da, ao, ap, db, dc, dd, bk, aF, aq int32
	var ar, aG, de, bl, df, as, aH, dg, dh, di, at, aI, aJ, aK, aL, aM int32
	var dj, bm, dk, dl, dm, dn, do, aN, dp, dq, dr, au, aO, aP, ds, dt int32
	var du, dv, dw, dx, dy, aQ, dz, bn, dA, dB, aR, dC, bo, dD, dE, bp int32
	var bq, dF, dG, dH, dI, dJ, dK, aS, dL, dM, dN, dO, dP, U, V, D int32
	var W, X, Y, dQ, dR, dS, E, F, y, G, H, I, dT, br, dU, dV int32
	var dW, aT, aU, dX, dY, dZ, i, j, k, l, n, o, p, d0, d1, d2 int32
	var d3, d4, d5, z, d6, d7, d8 int32
	J = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	e = l0
	d = l1
	c = l2
	av = J
	aV = J
	aW = J
	Z = J
j:
	bE = m.G1
	if bE == 2 {
		goto k
	}
	g = J
l:
	bL = m.G1
	if bL == 0 {
		goto m
	}
	s = aV
	q = aW
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	aa = av
p:
	bP = m.G1
	aY = 0
	if base.B2i32(bP == aY)|base.B2i32(g == aY) != 0 {
		goto q
	}
	aw = Z
r:
	bS = m.G1
	if bS == 0 {
		h = aa
		be = s
		f = aw
		goto s
	}
	K = aa
	A = aw
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	B = K
	N = s
	O = A
v:
	bY = m.G1
	if N != 0 {
		goto w
	}
	aZ = 1
x:
	if aZ != 0 {
		goto y
	}
	bb = N
z:
	cK = m.G1
	if cK == 0 {
		goto A
	}
	bd = bb
B:
	h = B
	be = bd
	f = O
s:
	cL = m.G1
	if cL == 0 {
		goto C
	}
	u = be
D:
	cM = m.G1
	if u != 0 {
		goto E
	}
	bf = 1
F:
	if bf != 0 {
		goto G
	}
H:
	cP = m.G1
	if e != 0 {
		goto I
	}
	bg = 1
J:
	if bg != 0 {
		goto K
	}
	R = h
L:
	cV = m.G1
	if cV == 0 {
		goto M
	}
	ak = e
N:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	al = ak
P:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	v = R
R:
	c3 = m.G1
	if c3 == 0 {
		goto S
	}
	bi = al
T:
	aC = bi
	am = v
U:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	S = aC
	T = am
d:
	c7 = m.G1
	if c7 == 0 {
		goto X
	}
	bj = S
	aD = T
	an = u
	aE = f
Y:
	c8 = m.G1
	if c8 == 0 {
		goto Z
	}
	ao = bj
	ap = d
aa:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
ac:
	dd = m.G1
	if dd == 0 {
		goto ad
	}
	bk = ao
	aF = ap
	aq = aD
	ar = an
	aG = aE
ae:
	de = m.G1
	if de == 0 {
		goto af
	}
	as = bk
	aH = c
ag:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
ai:
	di = m.G1
	if di == 0 {
		goto aj
	}
	at = as
	aI = aF
	aJ = aH
	aK = aq
	aL = ar
	aM = aG
ak:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
am:
	dP = m.G1
	if dP == 0 {
		goto an
	}
	U = at
	V = aI
	D = aJ
	W = aK
	X = aL
	Y = aM
f:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 10) != 0 {
		goto ao
	}
ap:
	dS = m.G1
	if dS == 0 {
		goto aq
	}
	E = U
	F = V
	y = D
	G = W
	H = X
	I = Y
b:
	dT = m.G1
	if dT == 0 {
		goto ar
	}
	aT = E
	aU = F
as:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 11) != 0 {
		goto at
	}
au:
	dZ = m.G1
	if dZ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 28
	bw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = bx
	d = bD
	c = by
	av = bz
	aV = bA
	aW = bB
	Z = bC
	goto j
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = p
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 28
	m.StepsLeft = b
	return 0
k:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g = bK
	goto l
m:
	bM = m.G0
	aX = bM - 48
	m.G0 = aX
	bN = *(*int32)(unsafe.Add(a, _consts[90]))
	s = base.B2i32(bN != c)
	q = aX
	goto n
o:
	if s != 0 {
		K = av
		A = Z
		goto t
	}
	aa = 27869140
	goto p
q:
	m.StepsLeft = b - 1
	bQ = Fn8582(m)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = e
		j = d
		k = c
		l = aa
		n = s
		o = Z
		p = 0
		goto a
	}
	aw = bQ
	goto r
u:
	if c == 0 {
		E = e
		F = d
		y = c
		G = K
		H = s
		I = A
		goto b
	}
	if c&3 != 0 {
		E = e
		F = d
		y = c
		G = K
		H = s
		I = A
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&31 != 12 {
		E = e
		F = d
		y = c
		G = K
		H = s
		I = A
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = bV & -2
	ax = L
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 27869076 {
		goto ax
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax+52)))
	if ay != 0 {
		ax = ay
		goto aw
	}
	E = e
	F = d
	y = c
	G = ay
	H = L
	I = A
	goto b
ax:
	ab = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bW = base.B2i32(ab == 0)
	if ab == 0 {
		bj = e
		aD = bW
		an = L
		aE = ab
		goto Y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L+56)))
	B = bX
	N = base.B2i32(L != 27869176)
	O = ab
	goto v
w:
	aZ = bY
	goto x
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto ay
	}
	ba = N
az:
	bb = ba
	goto z
ay:
	az = 0
	b0 = m.G1
	if b0 == 2 {
		goto aA
	}
	x = O
	ad = c
	a0 = az
	a1 = az
aB:
	b9 = m.G1
	if b9 == 2 {
		goto aC
	}
	P = az
aD:
	cg = m.G1
	if cg == 0 {
		goto aE
	}
	ae = a0
	t = a1
aF:
	cj = m.G1
	if ae != 0 {
		goto aG
	}
	a3 = 1
aH:
	if a3 == 0 {
		goto c
	}
	ck = m.G1
	a4 = 0
	if base.B2i32(ck == a4)|base.B2i32(P == a4) != 0 {
		goto aI
	}
	a5 = ae
aJ:
	cn = m.G1
	if cn == 0 {
		goto aK
	}
	af = a5
aL:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(P == 1) != 0 {
		goto aM
	}
	ag = af
aN:
	cs = m.G1
	if cs == 0 {
		goto aO
	}
aP:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(P == 2) != 0 {
		goto aQ
	}
	C = ag
aR:
	cw = m.G1
	if cw == 0 {
		goto aS
	}
aT:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(P == 3) != 0 {
		goto aU
	}
c:
	cz = m.G1
	if cz == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = 1
	cJ = m.G1
	if cJ == a9 {
		i = e
		j = d
		k = c
		l = B
		n = N
		o = O
		p = a9
		goto a
	}
	ba = a8
	goto az
aA:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	x = b5
	ad = b8
	a0 = b6
	a1 = b7
	goto aB
e:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ai
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = x
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = t
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a8 = 0
	goto g
aC:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	P = cf
	goto aD
aE:
	ch = m.G0
	a2 = ch - 32
	m.G0 = a2
	ci = *(*int32)(unsafe.Add(a, uint32(x+2500)))
	ae = ci
	t = a2
	goto aF
aG:
	a3 = cj
	goto aH
aI:
	m.StepsLeft = b - 1
	cl = Fn8584(m, t, 16, x)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		ah = ae
		ai = 0
		goto e
	}
	a5 = cl
	goto aJ
aK:
	co = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(co) <= 1 {
		goto aW
	}
	a6 = 4
aX:
	af = a6
	goto aL
aW:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	a6 = 5
	goto aX
aM:
	m.StepsLeft = b - 1
	cq = Fn4262(m, t, af, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cr = m.G1
	if cr == a7 {
		ah = af
		ai = a7
		goto e
	}
	ag = cq
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn12735(m, t, 16)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	cu = Fn8585(m, 27869140, x, ag)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		ah = ag
		ai = 2
		goto e
	}
	C = cu
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(x))) = C
	if ad == 0 {
		goto c
	}
	if C == 0 {
		goto c
	}
	if C&3 != 0 {
		goto c
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5669(m, ad, C)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		ah = C
		ai = 3
		goto e
	}
	goto c
aV:
	m.G0 = t + 32
	a8 = x
	goto g
A:
	bc = base.B2i32(B == 0)
	if B == 0 {
		E = e
		F = d
		y = c
		G = B
		H = bc
		I = O
		goto b
	}
	bd = bc
	goto B
C:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if Q != 1 {
		bk = e
		aF = d
		aq = h
		ar = Q
		aG = f
		goto ae
	}
	if 2 <= uint32(e) {
		at = e
		aI = d
		aJ = c
		aK = h
		aL = Q
		aM = f
		goto ak
	}
	if c == 0 {
		U = e
		V = d
		D = c
		W = h
		X = Q
		Y = f
		goto f
	}
	if c&3 != 0 {
		U = e
		V = d
		D = c
		W = h
		X = Q
		Y = f
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&2048 != 0 {
		U = e
		V = d
		D = c
		W = h
		X = aA
		Y = f
		goto f
	}
	u = base.B2i32(aA&16415 != 16389)
	goto D
E:
	bf = cM
	goto F
G:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 2) != 0 {
		goto aY
	}
aZ:
	goto H
aY:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = e
		j = d
		k = c
		l = h
		n = u
		o = f
		p = 2
		goto a
	}
	goto aZ
I:
	bg = cP
	goto J
K:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 3) != 0 {
		goto a0
	}
	r = h
a1:
	cT = m.G1
	if cT == 0 {
		goto a2
	}
	R = r
	goto L
a0:
	m.StepsLeft = b - 1
	cR = Fn8620(m, h, f)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		i = e
		j = d
		k = c
		l = h
		n = u
		o = f
		p = 3
		goto a
	}
	r = cR
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	cU = base.B2i32(r == 0)
	if r == 0 {
		S = cU
		T = r
		goto d
	}
	bh = base.B2i32(r&3 == 0)
	if r&3 == 0 {
		aC = bh
		am = r
		goto U
	}
	S = bh
	T = r
	goto d
M:
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = cW
	goto N
O:
	m.StepsLeft = b - 1
	cY = Fn7704(m, ak)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		i = ak
		j = d
		k = c
		l = R
		n = u
		o = f
		p = 4
		goto a
	}
	al = cY
	goto P
Q:
	m.StepsLeft = b - 1
	c1 = Fn8585(m, R, f, al)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = al
		j = d
		k = c
		l = R
		n = u
		o = f
		p = 5
		goto a
	}
	v = c1
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	c4 = base.B2i32(v == 0)
	if v == 0 {
		S = c4
		T = v
		goto d
	}
	aB = v & 3
	if aB != 0 {
		S = aB
		T = v
		goto d
	}
	bi = aB
	goto T
V:
	m.StepsLeft = b - 1
	Fn5669(m, c, am)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = aC
		j = d
		k = c
		l = am
		n = u
		o = f
		p = 6
		goto a
	}
	goto W
X:
	m.G0 = q + 48
	m.StepsLeft = b
	return c
Z:
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = c9
	da = *(*int32)(unsafe.Add(a, _consts[23]))
	ao = q + 32
	ap = da
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5099(m, ap, 25205912, ao)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = ao
		j = ap
		k = c
		l = aD
		n = an
		o = aE
		p = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aq+5))))
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bl
	df = *(*int32)(unsafe.Add(a, _consts[92]))
	as = df
	aH = bl
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5099(m, as, 25295445, q)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = as
		j = aF
		k = aH
		l = aq
		n = ar
		o = aG
		p = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bm = 0
	dk = m.G1
	if dk == 2 {
		goto a3
	}
	au = at
	aO = bm
	aP = 1
a4:
	ds = m.G1
	if ds == 2 {
		goto a5
	}
	aQ = bm
a6:
	dz = m.G1
	bn = 0
	if base.B2i32(dz == bn)|base.B2i32(aQ == bn) != 0 {
		goto a7
	}
	aR = au
a8:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aQ == 1) != 0 {
		goto a9
	}
ba:
	dE = m.G1
	if dE == 0 {
		goto bb
	}
bc:
	dO = m.G1
	if dO == 1 {
		i = at
		j = aI
		k = aJ
		l = aK
		n = aL
		o = aM
		p = 9
		goto a
	}
	goto am
a3:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aN)))
	dq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	au = dp
	aO = dq
	aP = dr
	goto a4
h:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bq
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bp
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	goto bc
a5:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aQ = dy
	goto a6
a7:
	m.StepsLeft = b - 1
	dA = Fn10881(m, au, aO, aP)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bp = au
		bq = 0
		goto h
	}
	aR = dA
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5273(m, aR)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dD = m.G1
	if dD == bo {
		bp = aR
		bq = bo
		goto h
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn5243(m, D)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		i = U
		j = V
		k = D
		l = W
		n = X
		o = Y
		p = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	br = 16
	dU = *(*int32)(unsafe.Add(a, uint32(y+br)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU&-2)))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = dV
	dW = *(*int32)(unsafe.Add(a, _consts[92]))
	aT = q + br
	aU = dW
	goto as
at:
	m.StepsLeft = b - 1
	Fn5099(m, aU, 25207699, aT)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		i = aT
		j = aU
		k = y
		l = G
		n = H
		o = I
		p = 11
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9148(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d7, d8, d9, ea, eb, x, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var e, c, cs, ct, cu, cv, h, i, j, el, em, en, eo, ep, eq, er int32
	var f, es, et, cw, cx, cy, cz, G, d, v, g, eu, cA, ev, cB, bA int32
	var ew, ex, ey, ez, eA, ag, eB, eC, eD, eE, eF, A, aO, aP, cC, bB int32
	var eG, eH, eI, eJ, eK, eL, eM, Q, eN, eO, H, eP, cD, eQ, eR, R int32
	var eS, cE, eT, eU, eV, eW, aQ, eX, eY, eZ, bC, e0, cF, e1, ah, ai int32
	var aj, ak, e2, e3, e4, e5, e6, e7, al, e8, e9, fa, fb, fc, bD, fd int32
	var fe, ff, fg, fh, am, fi, fj, fk, fl, fm, B, aR, aS, cG, bE, fn int32
	var fo, fp, fq, fr, fs, ft, S, fu, fv, I, fw, cH, fx, fy, T, fz int32
	var cI, fA, fB, fC, fD, aT, fE, fF, fG, bF, fH, cJ, fI, an, ao, ap int32
	var aq, fJ, fK, fL, fM, fN, fO, ar, fP, fQ, fR, cK, fS, fT, aU, fU int32
	var fV, fW, fX, fY, as, fZ, f0, f1, f2, f3, C, aV, aW, cL, bG, f4 int32
	var f5, f6, f7, f8, f9, ga, U, gb, gc, J, gd, cM, ge, gf, V, gg int32
	var cN, gh, gi, gj, gk, aX, gl, gm, gn, bH, gp, cO, gq, at, au, av int32
	var aw, gr, gs, gt, gu, gv, gw, ax, gx, gy, gz, gA, gB, bI, gC, gD int32
	var gE, gF, gG, ay, gH, gI, gJ, gK, gL, D, aY, aZ, cP, bJ, gM, gN int32
	var gO, gP, gQ, gR, gS, W, gT, gU, K, gV, cQ, gW, gX, X, gY, cR int32
	var gZ, g0, g1, g2, a0, g3, g4, g5, bK, g6, cS, g7, az, aA, aB, aC int32
	var g8, g9, ha, hb, hc, hd, aD, he, hf, hg, hh, hi, hj, cT, bL, hk int32
	var cU, a1, hl, aE, hm, hn, ho, hp, hq, Y, hr, hs, ht, hu, hv, hw int32
	var a2, a3, a4, cV, bM, bN, hx, hy, hz, hA, hB, hC, hD, a5, hE, hF int32
	var bO, L, hG, cW, hH, hI, aF, hJ, a6, hK, bP, hL, hM, bQ, hN, hO int32
	var hP, cX, cY, hQ, hR, hS, hT, a7, cZ, c0, c1, bR, bS, bT, hU, hV int32
	var hW, hX, hY, hZ, Z, h0, h1, h2, h3, h4, h5, c2, E, h6, aG, h7 int32
	var h8, h9, ia, ib, aa, ic, id, ie, ig, ih, ii, a8, a9, ba, c3, bU int32
	var bV, ij, ik, il, im, in, io, ip, bb, iq, ir, bW, N, is, c4, it int32
	var iu, aH, iv, bc, iw, bX, ix, iy, bY, iz, iA, iB, c5, c6, iC, iD int32
	var iE, iF, bd, c7, c8, c9, bZ, b0, b1, iG, iH, iI, iJ, iK, iL, ab int32
	var iM, iN, iO, iP, iQ, iR, da, O, iS, aI, iT, iU, iV, iW, iX, ac int32
	var iY, iZ, i0, i1, i2, i3, be, bf, bg, db, b2, b3, i4, i5, i6, i7 int32
	var i8, i9, ja, bh, jb, jc, b4, P, jd, dc, je, jf, aJ, jg, bi, jh int32
	var b5, ji, jj, b6, jk, jl, jm, dd, de, jn, jo, jp, jq, bj, df, dg int32
	var dh, b7, b8, b9, jr, js, jt, ju, jv, jw, ad, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, jH, jI, bk, jJ, jK, jL, jM, jN, jO, jP, ca int32
	var jQ, di, jR, jS, bl, jT, jU, dj, jV, dk, jW, jX, dl, dm, jY, jZ int32
	var j0, j1, j2, dn, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke int32
	var kf, kg, bm, kh, ki, kj, kk, kl, km, kn, cb, ko, do, kp, kq, bn int32
	var kr, ks, dp, kt, dq, ku, kv, dr, ds, kw, kx, ky, kz, kA, dt, kB int32
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, bo, kP, kQ int32
	var kR, kS, kT, kU, kV, cc, kW, du, kX, kY, bp, kZ, k0, dv, k1, dw int32
	var k2, k3, dx, dy, k4, k5, k6, k7, k8, dz, k9, la, lb, lc, ld, le int32
	var lf, dA, cd, aK, aL, ae, lg, dB, lh, ce, li, lj, lk, ll, lm, dC int32
	var ln, lo, k, dD, lp, lq, lr, ls, lt, lu, lv, cf, lw, dE, dF, dG int32
	var cg, lx, ly, lz, ch, lA, dH, lB, lC, bq, lD, lE, dI, lF, dJ, br int32
	var lG, dK, dL, lH, lI, lJ, lK, lL, lM, dM, lN, lO, lP, dN, lQ, dO int32
	var lR, lS, w, lT, lU, lV, lW, lX, lY, lZ, l2, dP, l3, l4, af, dQ int32
	var l5, aM, dR, bs, dS, dT, dU, l6, l7, F, bt, l8, l9, dV, ma, ci int32
	var cj, mb, ck, dW, mc, dX, dY, md, me, mf, mg, mh, mi, mj, mk, dZ int32
	var ml, cl, mm, d0, mn, aN, cm, cn, mo, d1, co, d2, d3, mp, bu, bv int32
	var bw, bx, by, bz, mq, mr, ms, mt, d4, mu, mv, d5, cp, cq, mw, d6 int32
	var cr, mx, my, mz, l, n, o, p, q, r, s, t, u, mA, mB, mC int32
	var mD, mE, mF, y, mG, mH, mI int32
	z = 0
	d7 = m.G1
	if d7 == 2 {
		goto D
	}
	e = l0
	c = l1
	cs = z
	ct = z
	cu = z
	cv = z
	h = z
	i = z
	j = z
E:
	el = m.G1
	if el == 2 {
		goto F
	}
	f = z
G:
	es = m.G1
	if es == 0 {
		goto H
	}
	G = cs
	d = ct
	v = cu
	g = cv
I:
	eu = m.G1
	if g != 0 {
		goto J
	}
	cA = 1
K:
	if cA != 0 {
		goto L
	}
	bL = G
M:
	hk = m.G1
	if hk == 0 {
		goto N
	}
	a1 = bL
O:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	h4 = m.G1
	if h4 == 0 {
		goto R
	}
	E = a1
S:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	iQ = m.G1
	if iQ == 0 {
		goto V
	}
	O = v
W:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
ac:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(f == 9) != 0 {
		goto ad
	}
ae:
	lf = m.G1
	if lf == 0 {
		goto af
	}
	aK = e
	aL = E
	ae = O
ag:
	lg = m.G1
	if aL != 0 {
		goto ah
	}
	dB = 1
ai:
	if dB != 0 {
		goto aj
	}
	dZ = aK
ak:
	ml = m.G1
	if ml == 0 {
		goto al
	}
	aN = dZ
	cm = aL
	cn = g
am:
	mo = m.G1
	if mo == 0 {
		goto an
	}
	bu = cm
	bv = ae
	bw = cn
	bx = h
	by = i
	bz = j
ao:
	mq = m.G1
	if mq == 0 {
		goto ap
	}
aq:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(f == 12) != 0 {
		goto ar
	}
	d4 = c
as:
	mu = m.G1
	if mu == 0 {
		goto at
	}
	d5 = bu
au:
	cp = d4
	cq = d5
av:
	mw = m.G1
	if mw == 0 {
		goto aw
	}
	cr = aN
ax:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(f == 13) != 0 {
		goto ay
	}
l:
	mz = m.G1
	if mz == 0 {
		goto az
	}
aA:
	m.StepsLeft = b
	return
D:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 36
	eb = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(x)))
	ed = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(x)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ej = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ek = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = ec
	c = ek
	cs = ed
	ct = ee
	cu = ef
	cv = eg
	h = eh
	i = ei
	j = ej
	goto E
a:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = u
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = t
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 36
	m.StepsLeft = b
	return
F:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	f = er
	goto G
H:
	et = m.G0
	cw = et + -64
	m.G0 = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if -1 <= cx {
		goto aB
	}
aC:
	cy = e + 68
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	G = cz
	d = cw
	v = cy
	g = base.B2i32(cz&32 == 0)
	goto I
aB:
	*(*int32)(unsafe.Add(a, _consts[93])) = cx
	goto aC
J:
	cA = eu
	goto K
L:
	ev = m.G1
	cB = 0
	if base.B2i32(ev == cB)|base.B2i32(f == cB) != 0 {
		goto aD
	}
aE:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 1) != 0 {
		goto aF
	}
aG:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(f == 2) != 0 {
		goto aH
	}
aI:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(f == 3) != 0 {
		goto aJ
	}
aK:
	hi = m.G1
	if hi != 0 {
		goto aL
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	cT = hj
aM:
	bL = cT
	goto M
aD:
	bA = 0
	ew = m.G1
	if ew == 2 {
		goto aN
	}
	A = 25300084
	aO = 4342
	aP = -1
	cC = bA
	bB = bA
aO:
	eG = m.G1
	if eG == 2 {
		goto aP
	}
	Q = bA
aQ:
	eN = m.G1
	if eN == 0 {
		goto aR
	}
	H = cC
aS:
	eP = m.G1
	cD = 0
	if base.B2i32(eP == cD)|base.B2i32(Q == cD) != 0 {
		goto aT
	}
	R = bB
aU:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(Q == 1) != 0 {
		goto aV
	}
aW:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(Q == 2) != 0 {
		goto aX
	}
	aQ = H
aY:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(Q == 3) != 0 {
		goto aZ
	}
	bC = A
a0:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(Q == 4) != 0 {
		goto a1
	}
m:
	fb = m.G1
	if fb == 1 {
		l = e
		n = c
		o = G
		p = v
		q = g
		r = h
		s = i
		t = j
		u = 0
		goto a
	}
	goto aE
aN:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 20
	eA = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(ag)))
	eC = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	A = eB
	aO = eF
	aP = eC
	cC = eD
	bB = eE
	goto aO
b:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = ak
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ah
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = aj
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 20
	goto m
aP:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	Q = eM
	goto aQ
aR:
	eO = *(*int32)(unsafe.Add(a, _consts[94]))
	H = eO
	goto aS
aT:
	m.StepsLeft = b - 1
	eQ = Fn10028(m, A)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		ah = A
		ai = H
		aj = bB
		ak = 0
		goto b
	}
	R = eQ
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn10995(m, H, R, aO, aP, 2)
	a = m.M
	b = m.StepsLeft
	cE = 1
	eT = m.G1
	if eT == cE {
		ah = A
		ai = H
		aj = R
		ak = cE
		goto b
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	eV = Fn4464(m, H, 0, 10)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		ah = A
		ai = H
		aj = R
		ak = 2
		goto b
	}
	aQ = eV
	goto aY
aZ:
	m.StepsLeft = b - 1
	eY = Fn10028(m, A)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		ah = A
		ai = aQ
		aj = R
		ak = 3
		goto b
	}
	bC = eY
	goto a0
a1:
	cF = 1
	m.StepsLeft = b - 1
	Fn10995(m, aQ, bC, aO, aP, cF)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == cF {
		ah = bC
		ai = aQ
		aj = R
		ak = 4
		goto b
	}
	goto m
aF:
	bD = 0
	fd = m.G1
	if fd == 2 {
		goto a2
	}
	B = 25300083
	aR = 4343
	aS = -1
	cG = bD
	bE = bD
a3:
	fn = m.G1
	if fn == 2 {
		goto a4
	}
	S = bD
a5:
	fu = m.G1
	if fu == 0 {
		goto a6
	}
	I = cG
a7:
	fw = m.G1
	cH = 0
	if base.B2i32(fw == cH)|base.B2i32(S == cH) != 0 {
		goto a8
	}
	T = bE
a9:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(S == 1) != 0 {
		goto ba
	}
bb:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(S == 2) != 0 {
		goto bc
	}
	aT = I
bd:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(S == 3) != 0 {
		goto be
	}
	bF = B
bf:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(S == 4) != 0 {
		goto bg
	}
n:
	cK = 1
	fS = m.G1
	if fS == cK {
		l = e
		n = c
		o = G
		p = v
		q = g
		r = h
		s = i
		t = j
		u = cK
		goto a
	}
	goto aG
a2:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 20
	fh = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(am)))
	fj = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(am)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(am)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(am)+4))
	B = fi
	aR = fm
	aS = fj
	cG = fk
	bE = fl
	goto a3
c:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = aq
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = ap
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 20
	goto n
a4:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	S = ft
	goto a5
a6:
	fv = *(*int32)(unsafe.Add(a, _consts[94]))
	I = fv
	goto a7
a8:
	m.StepsLeft = b - 1
	fx = Fn10028(m, B)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		an = B
		ao = I
		ap = bE
		aq = 0
		goto c
	}
	T = fx
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn10995(m, I, T, aR, aS, 2)
	a = m.M
	b = m.StepsLeft
	cI = 1
	fA = m.G1
	if fA == cI {
		an = B
		ao = I
		ap = T
		aq = cI
		goto c
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	fC = Fn4464(m, I, 0, 10)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		an = B
		ao = I
		ap = T
		aq = 2
		goto c
	}
	aT = fC
	goto bd
be:
	m.StepsLeft = b - 1
	fF = Fn10028(m, B)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		an = B
		ao = aT
		ap = T
		aq = 3
		goto c
	}
	bF = fF
	goto bf
bg:
	cJ = 1
	m.StepsLeft = b - 1
	Fn10995(m, aT, bF, aR, aS, cJ)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == cJ {
		an = bF
		ao = aT
		ap = T
		aq = 4
		goto c
	}
	goto n
aH:
	aU = 0
	fU = m.G1
	if fU == 2 {
		goto bh
	}
	C = 25222709
	aV = 4344
	aW = aU
	cL = aU
	bG = aU
bi:
	f4 = m.G1
	if f4 == 2 {
		goto bj
	}
	U = aU
bk:
	gb = m.G1
	if gb == 0 {
		goto bl
	}
	J = cL
bm:
	gd = m.G1
	cM = 0
	if base.B2i32(gd == cM)|base.B2i32(U == cM) != 0 {
		goto bn
	}
	V = bG
bo:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(U == 1) != 0 {
		goto bp
	}
bq:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(U == 2) != 0 {
		goto br
	}
	aX = J
bs:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(U == 3) != 0 {
		goto bt
	}
	bH = C
bu:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(U == 4) != 0 {
		goto bv
	}
o:
	gA = m.G1
	if gA == 1 {
		l = e
		n = c
		o = G
		p = v
		q = g
		r = h
		s = i
		t = j
		u = 2
		goto a
	}
	goto aI
bh:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(as)))
	f0 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	C = fZ
	aV = f3
	aW = f0
	cL = f1
	bG = f2
	goto bi
d:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = aw
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = av
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 20
	goto o
bj:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	U = ga
	goto bk
bl:
	gc = *(*int32)(unsafe.Add(a, _consts[94]))
	J = gc
	goto bm
bn:
	m.StepsLeft = b - 1
	ge = Fn10028(m, C)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		at = C
		au = J
		av = bG
		aw = 0
		goto d
	}
	V = ge
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn10995(m, J, V, aV, aW, 2)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gh = m.G1
	if gh == cN {
		at = C
		au = J
		av = V
		aw = cN
		goto d
	}
	goto bq
br:
	m.StepsLeft = b - 1
	gj = Fn4464(m, J, 0, 10)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		at = C
		au = J
		av = V
		aw = 2
		goto d
	}
	aX = gj
	goto bs
bt:
	m.StepsLeft = b - 1
	gm = Fn10028(m, C)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		at = C
		au = aX
		av = V
		aw = 3
		goto d
	}
	bH = gm
	goto bu
bv:
	cO = 1
	m.StepsLeft = b - 1
	Fn10995(m, aX, bH, aV, aW, cO)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == cO {
		at = bH
		au = aX
		av = V
		aw = 4
		goto d
	}
	goto o
aJ:
	bI = 0
	gC = m.G1
	if gC == 2 {
		goto bw
	}
	D = 25223070
	aY = 4345
	aZ = -1
	cP = bI
	bJ = bI
bx:
	gM = m.G1
	if gM == 2 {
		goto by
	}
	W = bI
bz:
	gT = m.G1
	if gT == 0 {
		goto bA
	}
	K = cP
bB:
	gV = m.G1
	cQ = 0
	if base.B2i32(gV == cQ)|base.B2i32(W == cQ) != 0 {
		goto bC
	}
	X = bJ
bD:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(W == 1) != 0 {
		goto bE
	}
bF:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(W == 2) != 0 {
		goto bG
	}
	a0 = K
bH:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(W == 3) != 0 {
		goto bI
	}
	bK = D
bJ:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(W == 4) != 0 {
		goto bK
	}
p:
	hh = m.G1
	if hh == 1 {
		l = e
		n = c
		o = G
		p = v
		q = g
		r = h
		s = i
		t = j
		u = 3
		goto a
	}
	goto aK
bw:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 20
	gG = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(ay)))
	gI = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	D = gH
	aY = gL
	aZ = gI
	cP = gJ
	bJ = gK
	goto bx
e:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = aC
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = aB
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 20
	goto p
by:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	W = gS
	goto bz
bA:
	gU = *(*int32)(unsafe.Add(a, _consts[94]))
	K = gU
	goto bB
bC:
	m.StepsLeft = b - 1
	gW = Fn10028(m, D)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		az = D
		aA = K
		aB = bJ
		aC = 0
		goto e
	}
	X = gW
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn10995(m, K, X, aY, aZ, 2)
	a = m.M
	b = m.StepsLeft
	cR = 1
	gZ = m.G1
	if gZ == cR {
		az = D
		aA = K
		aB = X
		aC = cR
		goto e
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	g1 = Fn4464(m, K, 0, 10)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		az = D
		aA = K
		aB = X
		aC = 2
		goto e
	}
	a0 = g1
	goto bH
bI:
	m.StepsLeft = b - 1
	g4 = Fn10028(m, D)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		az = D
		aA = a0
		aB = X
		aC = 3
		goto e
	}
	bK = g4
	goto bJ
bK:
	cS = 1
	m.StepsLeft = b - 1
	Fn10995(m, a0, bK, aY, aZ, cS)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == cS {
		az = bK
		aA = a0
		aB = X
		aC = 4
		goto e
	}
	goto p
aL:
	cT = G
	goto aM
N:
	if bL&64 != 0 {
		goto bL
	}
	cU = 4347
bM:
	a1 = cU
	goto O
bL:
	cU = 4346
	goto bM
P:
	aE = 0
	hm = m.G1
	if hm == 2 {
		goto bN
	}
	a2 = 25224263
	a3 = a1
	a4 = aE
	cV = aE
	bM = aE
	bN = aE
bO:
	hx = m.G1
	if hx == 2 {
		goto bP
	}
	a5 = aE
bQ:
	hE = m.G1
	if hE == 0 {
		goto bR
	}
	L = cV
bS:
	hG = m.G1
	cW = 0
	if base.B2i32(hG == cW)|base.B2i32(a5 == cW) != 0 {
		goto bT
	}
	aF = bM
bU:
	hJ = m.G1
	if hJ != 0 {
		goto bV
	}
	a6 = L + 15
bW:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(a5 == 1) != 0 {
		goto bX
	}
	bQ = a6
bY:
	hN = m.G1
	hO = m.G1
	if hO != 0 {
		goto bZ
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(L)+15)))
	cX = base.B2i32(hP != 1)
b0:
	if cX != 0 {
		goto b1
	}
	cY = 1
b2:
	if cY != 0 {
		goto b3
	}
b4:
	hT = m.G1
	if hT == 0 {
		goto b5
	}
q:
	h3 = m.G1
	if h3 == 1 {
		l = e
		n = c
		o = a1
		p = v
		q = g
		r = h
		s = i
		t = j
		u = 4
		goto a
	}
	goto Q
bN:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 24
	hq = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(Y)))
	hs = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a2 = hr
	a3 = hw
	a4 = hs
	cV = ht
	bM = hu
	bN = hv
	goto bO
f:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = bT
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bR
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = bN
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 24
	goto q
bP:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	a5 = hD
	goto bQ
bR:
	hF = m.G0
	bO = hF - 16
	m.G0 = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = 2
	L = bO
	goto bS
bT:
	m.StepsLeft = b - 1
	hH = Fn10680(m, a2)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		bR = a2
		bS = bM
		bT = 0
		goto f
	}
	aF = hH
	goto bU
bV:
	a6 = a2
	goto bW
bX:
	bP = 1
	m.StepsLeft = b - 1
	hL = Fn10665(m, aF, bP, a6)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == bP {
		bR = a6
		bS = aF
		bT = bP
		goto f
	}
	bQ = hL
	goto bY
bZ:
	cX = bN
	goto b0
b1:
	cY = hN
	goto b2
b3:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(a5 == 2) != 0 {
		goto b6
	}
b7:
	hS = m.G1
	if hS == 0 {
		goto b8
	}
	goto b4
b6:
	m.StepsLeft = b - 1
	Fn10659(m, aF)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		bR = bQ
		bS = aF
		bT = 2
		goto f
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	a7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(a7+20))) = 4985
	if a4 != 0 {
		goto b9
	}
	cZ = 3303
ca:
	*(*int32)(unsafe.Add(a, uint32(a7+16))) = cZ
	if a3 != 0 {
		goto cb
	}
	c0 = 4978
cc:
	*(*int32)(unsafe.Add(a, uint32(a7+12))) = c0
	c1 = 8
	*(*int32)(unsafe.Add(a, uint32(a7+c1))) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = L + c1
	m.G0 = L + 16
	goto q
b9:
	cZ = a4
	goto ca
cb:
	c0 = a3
	goto cc
R:
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if h5&128 != 0 {
		goto cd
	}
	c2 = 4347
ce:
	E = c2
	goto S
cd:
	c2 = 4346
	goto ce
T:
	aG = 0
	h7 = m.G1
	if h7 == 2 {
		goto cf
	}
	a8 = 25242651
	a9 = E
	ba = aG
	c3 = aG
	bU = aG
	bV = aG
cg:
	ij = m.G1
	if ij == 2 {
		goto ch
	}
	bb = aG
ci:
	iq = m.G1
	if iq == 0 {
		goto cj
	}
	N = c3
ck:
	is = m.G1
	c4 = 0
	if base.B2i32(is == c4)|base.B2i32(bb == c4) != 0 {
		goto cl
	}
	aH = bU
cm:
	iv = m.G1
	if iv != 0 {
		goto cn
	}
	bc = N + 15
co:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(bb == 1) != 0 {
		goto cp
	}
	bY = bc
cq:
	iz = m.G1
	iA = m.G1
	if iA != 0 {
		goto cr
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+15)))
	c5 = base.B2i32(iB != 1)
cs:
	if c5 != 0 {
		goto ct
	}
	c6 = 1
cu:
	if c6 != 0 {
		goto cv
	}
cw:
	iF = m.G1
	if iF == 0 {
		goto cx
	}
r:
	iP = m.G1
	if iP == 1 {
		l = e
		n = c
		o = E
		p = v
		q = g
		r = h
		s = i
		t = j
		u = 5
		goto a
	}
	goto U
cf:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 24
	ib = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(aa)))
	id = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	ii = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a8 = ic
	a9 = ii
	ba = id
	c3 = ie
	bU = ig
	bV = ih
	goto cg
g:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = b1
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = bV
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 24
	goto r
ch:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	bb = ip
	goto ci
cj:
	ir = m.G0
	bW = ir - 16
	m.G0 = bW
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = 2
	N = bW
	goto ck
cl:
	m.StepsLeft = b - 1
	it = Fn10680(m, a8)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		bZ = a8
		b0 = bU
		b1 = 0
		goto g
	}
	aH = it
	goto cm
cn:
	bc = a8
	goto co
cp:
	bX = 1
	m.StepsLeft = b - 1
	ix = Fn10665(m, aH, bX, bc)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == bX {
		bZ = bc
		b0 = aH
		b1 = bX
		goto g
	}
	bY = ix
	goto cq
cr:
	c5 = bV
	goto cs
ct:
	c6 = iz
	goto cu
cv:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(bb == 2) != 0 {
		goto cy
	}
cz:
	iE = m.G1
	if iE == 0 {
		goto cA
	}
	goto cw
cy:
	m.StepsLeft = b - 1
	Fn10659(m, aH)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		bZ = bY
		b0 = aH
		b1 = 2
		goto g
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	bd = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bd+20))) = 4985
	if ba != 0 {
		goto cB
	}
	c7 = 3303
cC:
	*(*int32)(unsafe.Add(a, uint32(bd+16))) = c7
	if a9 != 0 {
		goto cD
	}
	c8 = 4978
cE:
	*(*int32)(unsafe.Add(a, uint32(bd+12))) = c8
	c9 = 8
	*(*int32)(unsafe.Add(a, uint32(bd+c9))) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = N + c9
	m.G0 = N + 16
	goto r
cB:
	c7 = ba
	goto cC
cD:
	c8 = a9
	goto cE
V:
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if iR&256 != 0 {
		goto cF
	}
	da = 4347
cG:
	O = da
	goto W
cF:
	da = 4346
	goto cG
X:
	aI = 0
	iT = m.G1
	if iT == 2 {
		goto cH
	}
	be = 25301497
	bf = O
	bg = aI
	db = aI
	b2 = aI
	b3 = aI
cI:
	i4 = m.G1
	if i4 == 2 {
		goto cJ
	}
	bh = aI
cK:
	jb = m.G1
	if jb == 0 {
		goto cL
	}
	P = db
cM:
	jd = m.G1
	dc = 0
	if base.B2i32(jd == dc)|base.B2i32(bh == dc) != 0 {
		goto cN
	}
	aJ = b2
cO:
	jg = m.G1
	if jg != 0 {
		goto cP
	}
	bi = P + 15
cQ:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(bh == 1) != 0 {
		goto cR
	}
	b6 = bi
cS:
	jk = m.G1
	jl = m.G1
	if jl != 0 {
		goto cT
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+15)))
	dd = base.B2i32(jm != 1)
cU:
	if dd != 0 {
		goto cV
	}
	de = 1
cW:
	if de != 0 {
		goto cX
	}
cY:
	jq = m.G1
	if jq == 0 {
		goto cZ
	}
s:
	jA = m.G1
	if jA == 1 {
		l = e
		n = c
		o = E
		p = O
		q = g
		r = h
		s = i
		t = j
		u = 6
		goto a
	}
	goto Y
cH:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 24
	iX = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(ac)))
	iZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	i2 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	i3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	be = iY
	bf = i3
	bg = iZ
	db = i0
	b2 = i1
	b3 = i2
	goto cI
h:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = b9
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b7
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = b8
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = b3
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 24
	goto s
cJ:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	bh = ja
	goto cK
cL:
	jc = m.G0
	b4 = jc - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = 2
	P = b4
	goto cM
cN:
	m.StepsLeft = b - 1
	je = Fn10680(m, be)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		b7 = be
		b8 = b2
		b9 = 0
		goto h
	}
	aJ = je
	goto cO
cP:
	bi = be
	goto cQ
cR:
	b5 = 1
	m.StepsLeft = b - 1
	ji = Fn10665(m, aJ, b5, bi)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == b5 {
		b7 = bi
		b8 = aJ
		b9 = b5
		goto h
	}
	b6 = ji
	goto cS
cT:
	dd = b3
	goto cU
cV:
	de = jk
	goto cW
cX:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(bh == 2) != 0 {
		goto c0
	}
c1:
	jp = m.G1
	if jp == 0 {
		goto c2
	}
	goto cY
c0:
	m.StepsLeft = b - 1
	Fn10659(m, aJ)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		b7 = b6
		b8 = aJ
		b9 = 2
		goto h
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	bj = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(bj+20))) = 4985
	if bg != 0 {
		goto c3
	}
	df = 3303
c4:
	*(*int32)(unsafe.Add(a, uint32(bj+16))) = df
	if bf != 0 {
		goto c5
	}
	dg = 4978
c6:
	*(*int32)(unsafe.Add(a, uint32(bj+12))) = dg
	dh = 8
	*(*int32)(unsafe.Add(a, uint32(bj+dh))) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = P + dh
	m.G0 = P + 16
	goto s
c3:
	df = bg
	goto c4
c5:
	dg = bf
	goto c6
Z:
	jC = m.G1
	if jC == 2 {
		goto c7
	}
	bk = 25224263
c8:
	jJ = m.G1
	if jJ == 2 {
		goto c9
	}
	ca = 0
da:
	jQ = m.G1
	di = 0
	if base.B2i32(jQ == di)|base.B2i32(ca == di) != 0 {
		goto db
	}
	bl = bk
dc:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(ca == 1) != 0 {
		goto dd
	}
	dk = bl
de:
	jW = m.G1
	if jW == 0 {
		goto df
	}
t:
	j8 = m.G1
	if j8 == 1 {
		l = e
		n = c
		o = E
		p = O
		q = g
		r = h
		s = i
		t = j
		u = 7
		goto a
	}
	goto aa
c7:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	bk = jI
	goto c8
u:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = dm
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	dn = 4
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + dn
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = dl
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + dn
	goto t
c9:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	ca = jP
	goto da
db:
	m.StepsLeft = b - 1
	jR = Fn10028(m, bk)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		dl = bk
		dm = 0
		goto u
	}
	bl = jR
	goto dc
dd:
	m.StepsLeft = b - 1
	jU = Fn10658(m, bl)
	a = m.M
	b = m.StepsLeft
	dj = 1
	jV = m.G1
	if jV == dj {
		dl = bl
		dm = dj
		goto u
	}
	dk = jU
	goto de
df:
	jX = 1
	*(*uint8)(unsafe.Add(a, uint32(dk+8))) = uint8(jX)
	goto t
ab:
	ka = m.G1
	if ka == 2 {
		goto dg
	}
	bm = 25242651
dh:
	kh = m.G1
	if kh == 2 {
		goto di
	}
	cb = 0
dj:
	ko = m.G1
	do = 0
	if base.B2i32(ko == do)|base.B2i32(cb == do) != 0 {
		goto dk
	}
	bn = bm
dl:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(cb == 1) != 0 {
		goto dm
	}
	dq = bn
dn:
	ku = m.G1
	if ku == 0 {
		goto do
	}
v:
	kG = m.G1
	if kG == 1 {
		l = e
		n = c
		o = E
		p = O
		q = g
		r = h
		s = i
		t = j
		u = 8
		goto a
	}
	goto ac
dg:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	bm = kg
	goto dh
w:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = ds
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	dt = 4
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + dt
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = dr
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + dt
	goto v
di:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 4
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	cb = kn
	goto dj
dk:
	m.StepsLeft = b - 1
	kp = Fn10028(m, bm)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		dr = bm
		ds = 0
		goto w
	}
	bn = kp
	goto dl
dm:
	m.StepsLeft = b - 1
	ks = Fn10658(m, bn)
	a = m.M
	b = m.StepsLeft
	dp = 1
	kt = m.G1
	if kt == dp {
		dr = bn
		ds = dp
		goto w
	}
	dq = ks
	goto dn
do:
	kv = 1
	*(*uint8)(unsafe.Add(a, uint32(dq+8))) = uint8(kv)
	goto v
ad:
	kI = m.G1
	if kI == 2 {
		goto dp
	}
	bo = 25301497
dq:
	kP = m.G1
	if kP == 2 {
		goto dr
	}
	cc = 0
ds:
	kW = m.G1
	du = 0
	if base.B2i32(kW == du)|base.B2i32(cc == du) != 0 {
		goto dt
	}
	bp = bo
du:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(cc == 1) != 0 {
		goto dv
	}
	dw = bp
dw:
	k2 = m.G1
	if k2 == 0 {
		goto dx
	}
x:
	le = m.G1
	if le == 1 {
		l = e
		n = c
		o = E
		p = O
		q = g
		r = h
		s = i
		t = j
		u = 9
		goto a
	}
	goto ae
dp:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	bo = kO
	goto dq
y:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = dy
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	dz = 4
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + dz
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = dx
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + dz
	goto x
dr:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	cc = kV
	goto ds
dt:
	m.StepsLeft = b - 1
	kX = Fn10028(m, bo)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		dx = bo
		dy = 0
		goto y
	}
	bp = kX
	goto du
dv:
	m.StepsLeft = b - 1
	k0 = Fn10658(m, bp)
	a = m.M
	b = m.StepsLeft
	dv = 1
	k1 = m.G1
	if k1 == dv {
		dx = bp
		dy = dv
		goto y
	}
	dw = k0
	goto dw
dx:
	k3 = 1
	*(*uint8)(unsafe.Add(a, uint32(dw+8))) = uint8(k3)
	goto x
af:
	dA = e + 8
	cd = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, _consts[95])) = cd
	aK = cd
	aL = base.B2i32(cd == 0)
	ae = dA
	goto ag
ah:
	dB = lg
	goto ai
aj:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(f == 10) != 0 {
		goto dy
	}
	dO = aK
dz:
	lR = m.G1
	if lR == 0 {
		goto dA
	}
	w = dO
dB:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(f == 11) != 0 {
		goto dC
	}
dD:
	dZ = w
	goto ak
dy:
	ce = 0
	li = m.G1
	if li == 2 {
		goto dE
	}
	k = aK
	dD = ce
dF:
	lp = m.G1
	if lp == 2 {
		goto dG
	}
	cf = ce
dH:
	lw = m.G1
	if lw == 0 {
		goto dI
	}
	dG = ce
	cg = dD
dJ:
	lx = m.G1
	if lx == 0 {
		goto dK
	}
	ch = cg
dL:
	lA = m.G1
	dH = 0
	if base.B2i32(lA == dH)|base.B2i32(cf == dH) != 0 {
		goto dM
	}
	bq = k
dN:
	lD = m.G1
	if base.B2i32(lD == 0)|base.B2i32(cf == 1) != 0 {
		goto dO
	}
	dJ = bq
dP:
	br = dJ
i:
	lG = m.G1
	if lG == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lQ = m.G1
	if lQ == 1 {
		l = aK
		n = c
		o = aL
		p = ae
		q = g
		r = h
		s = i
		t = j
		u = 10
		goto a
	}
	dO = dN
	goto dz
dE:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 8
	lm = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(lm)))
	ln = *(*int32)(unsafe.Add(a, uint32(dC)))
	lo = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	k = ln
	dD = lo
	goto dF
A:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = dL
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dK
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = ch
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 8
	dN = 0
	goto z
dG:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 4
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	cf = lv
	goto dH
dI:
	dE = k & 3
	if k == 0 {
		goto j
	}
	if dE != 0 {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if dF&16415 != 16389 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dF & -16411
j:
	dG = base.B2i32(k == 0)
	cg = dE
	goto dJ
dK:
	if dG != 0 {
		br = k
		goto i
	}
	if cg != 0 {
		br = k
		goto i
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ly&8 != 0 {
		br = k
		goto i
	}
	lz = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ch = lz
	goto dL
dM:
	m.StepsLeft = b - 1
	lB = Fn9557(m, k, ch)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		dK = k
		dL = 0
		goto A
	}
	bq = lB
	goto dN
dO:
	m.StepsLeft = b - 1
	lE = Fn7679(m, bq)
	a = m.M
	b = m.StepsLeft
	dI = 1
	lF = m.G1
	if lF == dI {
		dK = bq
		dL = dI
		goto A
	}
	dJ = lE
	goto dP
dQ:
	dN = br
	goto z
dA:
	lS = *(*int32)(unsafe.Add(a, uint32(ae)))
	w = lS
	goto dB
dC:
	lU = m.G1
	if lU == 2 {
		goto dR
	}
	dP = 0
dS:
	l3 = m.G1
	if l3 == 0 {
		goto dT
	}
dU:
	mc = m.G1
	dX = 0
	if base.B2i32(mc == dX)|base.B2i32(dP == dX) != 0 {
		goto dV
	}
dW:
	me = m.G1
	if me == 0 {
		goto dX
	}
B:
	mk = m.G1
	if mk == 1 {
		l = w
		n = c
		o = aL
		p = ae
		q = g
		r = h
		s = i
		t = j
		u = 11
		goto a
	}
	goto dD
dY:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = dY
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	goto B
dR:
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX - 4
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	dP = l2
	goto dS
dT:
	l4 = m.G0
	af = l4 - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = w
	if w == 0 {
		goto k
	}
	if w&3 != 0 {
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if dQ&30 != 2 {
		goto C
	}
	if dQ&4096 != 0 {
		goto k
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(w)))
	aM = l5
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = aM | 4096
	if dR == aM {
		goto C
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if aM == bs {
		goto d0
	}
	dS = bs
d1:
	*(*int32)(unsafe.Add(a, uint32(w))) = dS
	if aM != bs {
		aM = bs
		goto dZ
	}
C:
	dT = *(*int32)(unsafe.Add(a, _consts[63]))
	if dT == 0 {
		goto d2
	}
	F = dT
d3:
	bt = *(*int32)(unsafe.Add(a, uint32(F+132)))
	l8 = *(*int32)(unsafe.Add(a, uint32(F+136)))
	if bt != l8 {
		goto d4
	}
	dV = F + 128
	ma = *(*int32)(unsafe.Add(a, uint32(dV)))
	if bt != 0 {
		goto d5
	}
	ci = 64
d6:
	m.StepsLeft = b - 1
	cj = Fn12773(m, ma, ci<<2)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(F+136))) = ci
	*(*int32)(unsafe.Add(a, uint32(dV))) = cj
	mb = *(*int32)(unsafe.Add(a, uint32(F+132)))
	ck = mb
	dW = cj
d7:
	*(*int32)(unsafe.Add(a, uint32(F+132))) = ck + 1
	*(*int32)(unsafe.Add(a, uint32(dW+ck<<2))) = w
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = af + 8
k:
	m.G0 = af + 16
	goto B
d0:
	dS = dR
	goto d1
d2:
	dU = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dU
	l6 = *(*int32)(unsafe.Add(a, uint32(dU+28)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6+12)))
	F = l7
	goto d3
d4:
	l9 = *(*int32)(unsafe.Add(a, uint32(F+128)))
	ck = bt
	dW = l9
	goto d7
d5:
	ci = bt << 1
	goto d6
dV:
	dY = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25167500, dY)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		goto dY
	}
	goto dW
dX:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cl = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cl
	mm = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	d0 = *(*int32)(unsafe.Add(a, uint32(mm+12)))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(d0+22))))
	aN = cl
	cm = d0
	cn = base.B2i32(mn&16 == 0)
	goto am
an:
	if cn != 0 {
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d1 != 0 {
		goto d8
	}
	co = 2
d9:
	d2 = aN + 8
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	mp = *(*int32)(unsafe.Add(a, uint32(d3+12)))
	bu = d3
	bv = co
	bw = d2
	bx = mp
	by = cm + 16
	bz = base.B2i32(co == 2)
	goto ao
d8:
	co = d1
	goto d9
ap:
	if bz != 0 {
		cp = c
		cq = bu
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	goto aq
ar:
	m.StepsLeft = b - 1
	ms = Fn4028(m, 2, d)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		l = aN
		n = c
		o = bu
		p = bv
		q = bw
		r = bx
		s = by
		t = bz
		u = 12
		goto a
	}
	d4 = ms
	goto as
at:
	mv = *(*int32)(unsafe.Add(a, uint32(bw)))
	d5 = mv
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cp
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d6
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = d6
	cr = d + 20
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn11539(m, cr, by, 0)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		l = cr
		n = cp
		o = cq
		p = bv
		q = bw
		r = bx
		s = by
		t = bz
		u = 13
		goto a
	}
	goto l
az:
	m.G0 = d - -64
	goto aA
}
func Fn9830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, b9, ca, cb, cc, cd, e, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, u, aH, c, ba, bb, bc, bd, be, aI, aJ, aK, aL, cq int32
	var cr, cs, ct, cu, cv, cw, g, cx, cy, bf, aM, bg, cz, bh, aN, aO int32
	var d, aa, y, cA, aP, bi, A, bj, B, bk, aQ, aR, aS, aT, cB, aU int32
	var C, ab, cC, bl, bm, bn, aV, aW, cD, bo, cE, cF, aX, cG, F, aY int32
	var cH, D, v, w, x, cI, cJ, bp, cK, G, cL, cM, cN, bq, ac, br int32
	var bs, bt, bu, cO, bv, cP, aZ, bw, bx, by, ad, P, ae, H, I, cQ int32
	var bz, cR, cS, cT, bA, af, cU, bB, bC, cV, cW, a0, cX, cY, Q, ag int32
	var R, S, cZ, c0, c1, a1, c2, bD, bE, J, a2, ah, bF, ai, aj, ak int32
	var al, c3, bG, bH, bI, T, am, an, ao, c4, bJ, c5, c6, c7, bK, U int32
	var c8, bL, bM, c9, da, a3, ap, db, aq, dc, dd, de, df, dg, K, dh int32
	var di, dj, dk, dl, dm, ar, E, z, a4, bN, bO, dn, do, dp, dq, dr int32
	var ds, dt, a5, du, dv, bP, bQ, L, bR, V, dw, dx, bS, dy, dz, a6 int32
	var dA, bT, bU, N, dB, as, dC, dD, bV, dE, at, dF, dG, au, dH, a7 int32
	var dI, bW, dJ, av, bX, dK, bY, bZ, W, dL, b0, a8, dM, b1, b2, b3 int32
	var dN, dO, dP, dQ, dR, dS, O, dT, dU, dV, b4, dW, b5, b6, X, Y int32
	var aw, ax, ay, az, aA, aB, aC, dX, aD, dY, dZ, aE, d0, d1, d2, a9 int32
	var d3, b7, Z, d4, aF, d5, d6, d7, aG, d8, d9, b8, ea, i, j, k int32
	var l, n, o, p, q, r, s, t, eb, ec, ed, ee, ef, eg, f, eh int32
	var ei, ej int32
	h = 0
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	u = l0
	aH = l1
	c = l2
	ba = h
	bb = h
	bc = h
	bd = h
	be = h
	aI = h
	aJ = h
	aK = h
	aL = h
k:
	cq = m.G1
	if cq == 2 {
		goto l
	}
	g = h
m:
	cx = m.G1
	if cx == 0 {
		goto n
	}
	aN = ba
	aO = bb
	d = bc
	aa = bd
	y = be
o:
	cA = m.G1
	if cA == 0 {
		goto p
	}
	bi = aO
q:
	A = aH
	bj = aN
	B = bi
	bk = aa
	aQ = aI
	aR = aJ
	aS = aK
	aT = aL
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto s
	}
	C = bj
	ab = bk
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	aW = ab
v:
	cD = m.G1
	bo = 0
	if base.B2i32(cD == bo)|base.B2i32(g == bo) != 0 {
		goto w
	}
	aX = C
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
z:
	F = aX
	aY = aW
A:
	cH = m.G1
	if cH == 0 {
		goto B
	}
	D = aQ
	v = aR
	w = aS
	x = aT
C:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	G = aY
E:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	bs = A
	bt = F
	bu = B
I:
	cO = m.G1
	if cO == 0 {
		goto J
	}
	ad = u
	P = bs
	ae = bt
	H = bu
	I = y
K:
	cQ = m.G1
	if ad != 0 {
		goto L
	}
	bz = 1
M:
	if bz != 0 {
		goto N
	}
	af = ae
O:
	cU = m.G1
	if cU == 0 {
		goto P
	}
	Q = ad
	ag = af
	R = G
	S = D
Q:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	a1 = ag
S:
	c2 = m.G1
	if c2 == 0 {
		b6 = Q
		X = P
		Y = a1
		aw = H
		ax = R
		ay = I
		az = S
		aA = v
		aB = w
		aC = x
		goto T
	}
	bD = Q
	bE = P
	J = a1
	a2 = H
	ah = R
	bF = I
	ai = S
	aj = v
	ak = w
	al = x
U:
	c3 = m.G1
	if c3 == 0 {
		goto V
	}
	T = bD
	am = bE
	an = a2
	ao = bF
W:
	c4 = m.G1
	if ao != 0 {
		goto X
	}
	bJ = 1
Y:
	if bJ != 0 {
		goto Z
	}
	U = an
aa:
	c8 = m.G1
	if c8 == 0 {
		goto ab
	}
	ap = ao
ac:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
	b5 = J
ae:
	b6 = T
	X = am
	Y = b5
	aw = U
	ax = ah
	ay = ap
	az = ai
	aA = aj
	aB = ak
	aC = al
T:
	dX = m.G1
	if dX != 0 {
		goto af
	}
	aD = base.B2i32(0 < Y)
ag:
	dY = m.G1
	if dY == 0 {
		goto ah
	}
	aE = aD
ai:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
	a9 = Y
ak:
	d3 = m.G1
	if d3 == 0 {
		b8 = a9
		goto al
	}
	b7 = aE
	Z = a9
am:
	d4 = m.G1
	if d4 != 0 {
		goto an
	}
	aF = X - Z
ao:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 8) != 0 {
		goto ap
	}
	aG = Z
aq:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
as:
	b8 = aG
al:
	ea = m.G1
	if ea == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 48
	cd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	co = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = ce
	aH = cp
	c = cf
	ba = cg
	bb = ci
	bc = ch
	bd = cj
	be = ck
	aI = cl
	aJ = cm
	aK = cn
	aL = co
	goto k
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = t
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = s
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 48
	m.StepsLeft = b
	return 0
l:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	g = cw
	goto m
n:
	cy = m.G0
	bf = cy - 288
	m.G0 = bf
	aM = c + 16
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg&8192 != 0 {
		goto au
	}
	bh = aM
av:
	aN = bh
	aO = bg
	d = bf
	aa = base.B2i32(u <= 0)
	y = aM
	goto o
au:
	cz = *(*int32)(unsafe.Add(a, uint32(aM)))
	bh = cz
	goto av
p:
	if aa != 0 {
		bD = u
		bE = aH
		J = aN
		a2 = aO
		ah = aa
		bF = y
		ai = aI
		aj = aJ
		ak = aK
		al = aL
		goto U
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	bi = aP
	goto q
s:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aU
	C = aU
	ab = base.B2i32(aU == 0)
	goto t
u:
	if ab != 0 {
		aV = ab
		goto c
	}
	bl = C & 3
	if bl != 0 {
		aV = bl
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = base.B2i32(bm&31 == 5)
	if bm&31 == 5 {
		F = C
		aY = bn
		goto A
	}
	aV = bn
c:
	aW = aV
	goto v
w:
	m.StepsLeft = b - 1
	cE = Fn7699(m, C, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		i = u
		j = A
		k = C
		l = B
		n = aW
		o = y
		p = aQ
		q = aR
		r = aS
		s = aT
		t = 0
		goto a
	}
	aX = cE
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aX
	goto z
B:
	D = d + 8
	v = d + 16
	w = base.B2i32(B == 0)
	x = d + 12
	goto C
D:
	m.StepsLeft = b - 1
	cJ = Fn4661(m, c, F)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cK = m.G1
	if cK == bp {
		i = u
		j = A
		k = F
		l = B
		n = aY
		o = y
		p = D
		q = v
		r = w
		s = x
		t = bp
		goto a
	}
	G = cJ
	goto E
F:
	m.StepsLeft = b - 1
	Fn9912(m, F, v, w, x, D, G)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = u
		j = A
		k = F
		l = B
		n = G
		o = y
		p = D
		q = v
		r = w
		s = x
		t = 2
		goto a
	}
	goto G
H:
	bq = A + 4
	ac = B + 1
	br = base.B2i32(ac != u)
	if ac != u {
		A = bq
		bj = br
		B = ac
		bk = G
		aQ = D
		aR = v
		aS = w
		aT = x
		goto r
	}
	bs = bq
	bt = br
	bu = ac
	goto I
J:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&8192 != 0 {
		goto aw
	}
	aZ = y
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bx = 127
	by = int32(uint32(bv)>>22) & bx
	ad = base.B2i32(by != bx)
	P = bw
	ae = by
	H = aZ + bw
	I = aZ
	goto K
aw:
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = cP
	goto ax
L:
	bz = cQ
	goto M
N:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 3) != 0 {
		goto ay
	}
	bA = ae
az:
	af = bA
	goto O
ay:
	m.StepsLeft = b - 1
	cS = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		i = ad
		j = P
		k = ae
		l = H
		n = G
		o = I
		p = D
		q = v
		r = w
		s = x
		t = 3
		goto a
	}
	bA = cS
	goto az
P:
	bB = 0
	if af < bB {
		a0 = bB
		goto d
	}
	bC = af & 16777215
	cV = *(*int32)(unsafe.Add(a, _consts[66]))
	if cV <= bC {
		a0 = 0
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bC<<4)+uint32(_consts[67])))
	a0 = cW
d:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = cY
	ag = cX
	R = d + 16
	S = a0
	goto Q
R:
	m.StepsLeft = b - 1
	c0 = Fn9913(m, I, H, S, R, ag, Q)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = Q
		j = P
		k = ag
		l = H
		n = R
		o = I
		p = S
		q = v
		r = w
		s = x
		t = 4
		goto a
	}
	a1 = c0
	goto S
V:
	bG = 127
	bH = int32(uint32(a2)>>22) & bG
	bI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	T = J + bI
	am = bI
	an = bH
	ao = base.B2i32(bH != bG)
	goto W
X:
	bJ = c4
	goto Y
Z:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 5) != 0 {
		goto aA
	}
	bK = an
aB:
	U = bK
	goto aa
aA:
	m.StepsLeft = b - 1
	c6 = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = T
		j = am
		k = J
		l = an
		n = ah
		o = ao
		p = ai
		q = aj
		r = ak
		s = al
		t = 5
		goto a
	}
	bK = c6
	goto aB
ab:
	bL = 0
	if U < bL {
		a3 = bL
		goto e
	}
	bM = U & 16777215
	c9 = *(*int32)(unsafe.Add(a, _consts[66]))
	if c9 <= bM {
		a3 = 0
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(bM<<4)+uint32(_consts[67])))
	a3 = da
e:
	ap = a3
	goto ac
ad:
	aq = 0
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	ar = c
	E = J
	z = T
	a4 = ap
	bN = aq
	bO = aq
aD:
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	a5 = aq
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
	L = bN
	bR = aq
	V = bO
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
aJ:
	dx = m.G1
	bS = 0
	if base.B2i32(dx == bS)|base.B2i32(a5 == bS) != 0 {
		goto aK
	}
	a6 = ar
aL:
	dA = m.G1
	if dA == 0 {
		goto aM
	}
	bT = L
aN:
	bU = a6
	N = bT
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB != 0 {
		goto aP
	}
	as = V + 12
aQ:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(a5 == 1) != 0 {
		goto aR
	}
	at = as
aS:
	dF = m.G1
	if dF == 0 {
		goto aT
	}
	a7 = N
aU:
	dI = m.G1
	if dI == 0 {
		W = a7
		goto b
	}
	bW = a7
aV:
	dJ = m.G1
	if dJ == 0 {
		goto aW
	}
	bZ = bW
aX:
	W = bZ
b:
	dL = m.G1
	if dL != 0 {
		goto aY
	}
	b0 = W - E
aZ:
	a8 = b0
f:
	dM = m.G1
	if dM == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dW = m.G1
	if dW == 1 {
		i = T
		j = am
		k = J
		l = U
		n = ah
		o = ap
		p = ai
		q = aj
		r = ak
		s = al
		t = 6
		goto a
	}
	b5 = b4
	goto ae
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 24
	dg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(K)))
	di = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ar = dh
	E = di
	z = dj
	a4 = dk
	bN = dl
	bO = dm
	goto aD
h:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = b3
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = V
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 24
	b4 = 0
	goto g
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a5 = dt
	goto aF
aG:
	dv = m.G0
	bP = dv - 16
	m.G0 = bP
	bQ = 0
	L = bQ
	bR = base.B2i32(E == bQ)
	V = bP
	goto aH
aI:
	if bR != 0 {
		a8 = L
		goto f
	}
	if uint32(z) <= uint32(E) {
		a8 = L
		goto f
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	dy = Fn9645(m, ar)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		b1 = ar
		b2 = L
		b3 = 0
		goto h
	}
	a6 = dy
	goto aL
aM:
	if a6 != 0 {
		bW = L
		goto aV
	}
	bT = E
	goto aN
aP:
	as = bU
	goto aQ
aR:
	m.StepsLeft = b - 1
	dD = Fn4670(m, N, z, as, a4)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dE = m.G1
	if dE == bV {
		b1 = as
		b2 = N
		b3 = bV
		goto h
	}
	at = dD
	goto aS
aT:
	if uint32(at-9) < 5 {
		goto i
	}
	if at == 0 {
		goto i
	}
	if at != 32 {
		W = N
		goto b
	}
i:
	dG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	au = N + dG
	dH = base.B2i32(uint32(au) < uint32(z))
	if uint32(au) < uint32(z) {
		bU = dH
		N = au
		goto aO
	}
	a7 = au
	goto aU
aW:
	av = E
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bX != 0 {
		goto a2
	}
a3:
	bY = av + 1
	if bY != z {
		av = bY
		goto a1
	}
	bZ = z
	goto aX
a2:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[96]))))
	if dK == 0 {
		W = av
		goto b
	}
	goto a3
aY:
	b0 = W
	goto aZ
a0:
	m.G0 = V + 16
	b4 = a8
	goto g
af:
	aD = b6
	goto ag
ah:
	if aD != 0 {
		b7 = aD
		Z = Y
		goto am
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[22]))
	aE = dZ
	goto ai
aj:
	m.StepsLeft = b - 1
	d1 = Fn9591(m, aE, c)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		i = aE
		j = X
		k = Y
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		t = 7
		goto a
	}
	a9 = d1
	goto ak
an:
	aF = b7
	goto ao
ap:
	m.StepsLeft = b - 1
	d6 = Fn9672(m, c, Z, aF)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		i = aF
		j = X
		k = Z
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		t = 8
		goto a
	}
	aG = d6
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn9652(m, aG, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		i = aF
		j = X
		k = aG
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		t = 9
		goto a
	}
	goto as
at:
	m.G0 = d + 288
	m.StepsLeft = b
	return b8
}
func Fn9831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bv, bw, bx, by, bz, e, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, i, P, c, aW, aX, as, aY, at, Q, R, S, T, bM int32
	var bN, bO, bP, bQ, bR, bS, g, bT, bU, aZ, bV, a0, a1, au, d, U int32
	var bW, a2, av, bX, a3, bY, bZ, V, b0, a4, a5, b1, b2, aw, ax, b3 int32
	var b4, a6, ay, W, v, az, b5, aA, a7, y, a8, a9, z, aB, aC, aD int32
	var aE, b6, aF, A, X, b7, ba, bb, bc, aG, aH, b8, b9, bd, ca, aI int32
	var cb, D, aJ, cc, B, C, w, x, cd, ce, cf, E, cg, ch, ci, be int32
	var Y, bf, aK, bg, F, cj, ck, bh, bi, Z, aa, cl, bj, cm, cn, co int32
	var bk, ab, cp, bl, bm, cq, cr, aL, cs, ct, aM, bn, cu, cv, G, ac int32
	var ad, H, I, J, K, cw, cx, cy, aN, cz, bo, bp, L, aO, aP, ae int32
	var aQ, aR, aS, aT, cA, bq, af, aU, cB, cC, cD, br, bs, N, O, ag int32
	var ah, ai, aj, ak, al, am, cE, an, cF, cG, ao, cH, cI, cJ, aV, cK int32
	var bt, ap, cL, aq, cM, cN, cO, ar, cP, cQ, bu, cR, j, k, l, n int32
	var o, p, q, r, s, t, u, cS, cT, cU, cV, cW, cX, f, cY, cZ int32
	var c0 int32
	h = 0
	bv = m.G1
	if bv == 2 {
		goto e
	}
	i = l0
	P = l1
	c = l2
	aW = h
	aX = h
	as = h
	aY = h
	at = h
	Q = h
	R = h
	S = h
	T = h
f:
	bM = m.G1
	if bM == 2 {
		goto g
	}
	g = h
h:
	bT = m.G1
	if bT == 0 {
		goto i
	}
	au = aW
	d = aX
	U = aY
j:
	bW = m.G1
	if U != 0 {
		goto k
	}
	a2 = 1
l:
	av = 0
	bX = m.G1
	if base.B2i32(bX == av)|base.B2i32(g == av) != 0 {
		goto m
	}
	a3 = av
n:
	if a3 != 0 {
		goto o
	}
	V = au
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	ay = V
	W = as
	v = U
	az = at
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	a7 = az
t:
	y = P
	a8 = ay
	a9 = W
	z = a7
	aB = Q
	aC = R
	aD = S
	aE = T
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	A = a8
	X = a9
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	aH = X
y:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	aI = A
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
C:
	D = aI
	aJ = aH
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	B = aB
	C = aC
	w = aD
	x = aE
F:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	E = aJ
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	aK = y
	bg = D
	F = z
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	Z = i
	aa = bg
N:
	cl = m.G1
	if Z != 0 {
		goto O
	}
	bj = 1
P:
	if bj != 0 {
		goto Q
	}
	ab = aa
R:
	cp = m.G1
	if cp == 0 {
		goto S
	}
	G = Z
	ac = aK
	ad = ab
	H = E
	I = v
	J = B
	K = C
T:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
	aN = ad
V:
	cz = m.G1
	if cz == 0 {
		bs = G
		N = ac
		O = aN
		ag = H
		ah = I
		ai = F
		aj = J
		ak = K
		al = w
		am = x
		goto W
	}
	bo = G
	bp = ac
	L = aN
	aO = H
	aP = I
	ae = F
	aQ = J
	aR = K
	aS = w
	aT = x
X:
	cA = m.G1
	if cA == 0 {
		goto Y
	}
	af = bo
	aU = bp
Z:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	br = L
ab:
	bs = af
	N = aU
	O = br
	ag = aO
	ah = aP
	ai = ae
	aj = aQ
	ak = aR
	al = aS
	am = aT
W:
	cE = m.G1
	if cE != 0 {
		goto ac
	}
	an = base.B2i32(0 < O)
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	ao = an
af:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	aV = O
ah:
	cK = m.G1
	if cK == 0 {
		bu = aV
		goto ai
	}
	bt = ao
	ap = aV
aj:
	cL = m.G1
	if cL != 0 {
		goto ak
	}
	aq = N - ap
al:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 8) != 0 {
		goto am
	}
	ar = ap
an:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
ap:
	bu = ar
ai:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 48
	bz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = bA
	P = bL
	c = bB
	aW = bC
	aX = bD
	as = bE
	aY = bF
	at = bG
	Q = bH
	R = bI
	S = bJ
	T = bK
	goto f
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = u
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 48
	m.StepsLeft = b
	return 0
g:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	g = bS
	goto h
i:
	bU = m.G0
	aZ = bU - 288
	m.G0 = aZ
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = 127
	a1 = int32(uint32(bV)>>22) & a0
	au = a1
	d = aZ
	U = base.B2i32(a1 != a0)
	goto j
k:
	a2 = bW
	goto l
m:
	a3 = a2
	goto n
o:
	m.StepsLeft = b - 1
	bY = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		j = i
		k = P
		l = au
		n = as
		o = U
		p = at
		q = Q
		r = R
		s = S
		t = T
		u = 0
		goto a
	}
	V = bY
	goto p
q:
	a4 = 0
	if V < a4 {
		aw = a4
		goto b
	}
	a5 = V & 16777215
	b1 = *(*int32)(unsafe.Add(a, _consts[66]))
	if b1 <= a5 {
		aw = 0
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a5<<4)+uint32(_consts[67])))
	aw = b2
b:
	ax = c + 16
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b3&32 != 0 {
		goto ar
	}
	a6 = ax
as:
	ay = a6
	W = base.B2i32(i <= 0)
	v = ax
	az = aw
	goto r
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	a6 = b4
	goto as
s:
	if W != 0 {
		bo = i
		bp = P
		L = ay
		aO = W
		aP = v
		ae = az
		aQ = Q
		aR = R
		aS = S
		aT = T
		goto X
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	a7 = aA
	goto t
v:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aF
	A = aF
	X = base.B2i32(aF == 0)
	goto w
x:
	if X != 0 {
		aG = X
		goto c
	}
	ba = A & 3
	if ba != 0 {
		aG = ba
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = base.B2i32(bb&31 == 5)
	if bb&31 == 5 {
		D = A
		aJ = bc
		goto D
	}
	aG = bc
c:
	aH = aG
	goto y
z:
	m.StepsLeft = b - 1
	b9 = Fn7699(m, A, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ca = m.G1
	if ca == bd {
		j = i
		k = y
		l = A
		n = aH
		o = v
		p = z
		q = aB
		r = aC
		s = aD
		t = aE
		u = bd
		goto a
	}
	aI = b9
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aI
	goto C
E:
	B = d + 12
	C = d + 8
	w = d + 16
	x = base.B2i32(z == 0)
	goto F
G:
	m.StepsLeft = b - 1
	ce = Fn4661(m, c, D)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = i
		k = y
		l = D
		n = aJ
		o = v
		p = z
		q = B
		r = C
		s = w
		t = x
		u = 2
		goto a
	}
	E = ce
	goto H
I:
	m.StepsLeft = b - 1
	Fn9912(m, D, w, x, B, C, E)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		j = i
		k = y
		l = D
		n = E
		o = v
		p = z
		q = B
		r = C
		s = w
		t = x
		u = 3
		goto a
	}
	goto J
K:
	be = y + 4
	Y = z + 1
	bf = base.B2i32(Y != i)
	if Y != i {
		y = be
		a8 = bf
		a9 = E
		z = Y
		aB = B
		aC = C
		aD = w
		aE = x
		goto u
	}
	aK = be
	bg = bf
	F = Y
	goto L
M:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = 127
	bi = int32(uint32(ck)>>22) & bh
	Z = base.B2i32(bi != bh)
	aa = bi
	goto N
O:
	bj = cl
	goto P
Q:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 4) != 0 {
		goto at
	}
	bk = aa
au:
	ab = bk
	goto R
at:
	m.StepsLeft = b - 1
	cn = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = Z
		k = aK
		l = aa
		n = E
		o = v
		p = F
		q = B
		r = C
		s = w
		t = x
		u = 4
		goto a
	}
	bk = cn
	goto au
S:
	bl = 0
	if ab < bl {
		aL = bl
		goto d
	}
	bm = ab & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[66]))
	if cq <= bm {
		aL = 0
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bm<<4)+uint32(_consts[67])))
	aL = cr
d:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cs&32 != 0 {
		goto av
	}
	aM = v
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = cv
	ac = bn
	ad = aL
	H = cu
	I = aM
	J = aM + bn
	K = d + 16
	goto T
av:
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	aM = ct
	goto aw
U:
	m.StepsLeft = b - 1
	cx = Fn9914(m, c, I, J, ad, K, H, G)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		j = G
		k = ac
		l = ad
		n = H
		o = I
		p = F
		q = J
		r = K
		s = w
		t = x
		u = 5
		goto a
	}
	aN = cx
	goto V
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = L + bq
	aU = bq
	goto Z
aa:
	m.StepsLeft = b - 1
	cC = Fn9916(m, c, L, af, ae)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		j = af
		k = aU
		l = L
		n = aO
		o = aP
		p = ae
		q = aQ
		r = aR
		s = aS
		t = aT
		u = 6
		goto a
	}
	br = cC
	goto ab
ac:
	an = bs
	goto ad
ae:
	if an != 0 {
		bt = an
		ap = O
		goto aj
	}
	cG = *(*int32)(unsafe.Add(a, _consts[22]))
	ao = cG
	goto af
ag:
	m.StepsLeft = b - 1
	cI = Fn9591(m, ao, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = ao
		k = N
		l = O
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = al
		t = am
		u = 7
		goto a
	}
	aV = cI
	goto ah
ak:
	aq = bt
	goto al
am:
	m.StepsLeft = b - 1
	cN = Fn9672(m, c, 0, aq)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = aq
		k = N
		l = ap
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = al
		t = am
		u = 8
		goto a
	}
	ar = cN
	goto an
ao:
	m.StepsLeft = b - 1
	Fn9652(m, ar, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		j = aq
		k = N
		l = ar
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = al
		t = am
		u = 9
		goto a
	}
	goto ap
aq:
	m.G0 = d + 288
	m.StepsLeft = b
	return bu
}
func Fn9947(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bg, bh, bi, bj, bk, h, bl, bm, bn, bo, bp, bq, br, bs, d int32
	var p, aI, aJ, ae, x, y, aK, bt, bu, bv, bw, bx, by, bz, z, bA int32
	var bB, aL, aM, A, K, bC, aN, af, bD, aO, ag, bE, L, ah, f, bF int32
	var l, aP, bG, bH, aQ, ai, bI, aR, N, bJ, O, bK, aS, q, bL, aT int32
	var bM, bN, B, bO, aj, aU, aV, bP, ak, aW, P, al, e, c, i, am int32
	var bQ, bR, C, bS, aX, bT, an, aY, Q, R, bU, aZ, bV, a0, ao, bW int32
	var j, a1, bX, bY, ap, a2, bZ, aq, a3, a4, D, ar, as, n, b0, a5 int32
	var b1, b2, at, b3, b4, au, a6, r, a7, av, aw, a8, a9, ba, ax, S int32
	var bb, ay, az, b5, b6, bc, b7, aA, aB, T, b8, bd, b9, ca, U, E int32
	var F, G, H, I, cb, cc, V, cd, ce, cf, s, t, o, u, v, w int32
	var cg, J, aC, aD, aE, aF, W, ch, ci, be, cj, bf, aG, aH, ck, cl int32
	var cm, X, Y, Z, aa, ab, ac, ad, cn, co, cp, cq, cr, cs, k, ct int32
	var cu, cv int32
	g = 0
	bg = m.G1
	if bg == 2 {
		goto h
	}
	d = l0
	p = l1
	aI = g
	aJ = g
	ae = g
	x = g
	y = g
	aK = g
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	z = g
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	L = aI
	ah = aJ
	f = aK
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	P = L
	al = ah
	e = ae
	c = x
	i = y
	am = g
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	D = d
	ar = P
	as = al
	n = i
q:
	b0 = m.G1
	a5 = 0
	if base.B2i32(b0 == a5)|base.B2i32(z == a5) != 0 {
		goto r
	}
	at = as
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	S = D
	bb = ar
	ay = at
	az = n
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	aB = S
	T = bb
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(z == 1) != 0 {
		goto x
	}
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	U = aB
	E = T
	F = ay
	G = e
	H = c
	I = az
d:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	V = U
B:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(z == 2) != 0 {
		goto C
	}
D:
	cf = m.G1
	if cf == 0 {
		goto E
	}
	s = V
	t = E
	o = F
	u = G
	v = H
	w = I
a:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	J = s
	aC = t
	aD = o
	aE = u
	aF = v
	W = w
e:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	aG = J
	aH = aC
H:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(z == 3) != 0 {
		goto I
	}
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 32
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	br = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bl
	p = bs
	aI = bm
	aJ = bn
	ae = bo
	x = bp
	y = bq
	aK = br
	goto i
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ad
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = f
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 32
	m.StepsLeft = b
	return 0
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	z = bz
	goto k
l:
	bB = m.G0
	aL = bB - 32
	m.G0 = aL
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	A = d + 4
c:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K == 0 {
		goto L
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if bC&8220 != 0 {
		goto M
	}
	aO = K
N:
	ag = aO
O:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ag+94))))
	L = ag
	ah = bE & 32
	f = aL
	goto m
f:
	switch d {
	case 0:
		A = 28518452
		goto c
	default:
	case 2:
		goto P
	case 6:
		goto Q
	}
	if d&1 != 0 {
		goto R
	}
	aM = 28520028
S:
	A = aM
	goto c
Q:
	A = 28518448
	goto c
P:
	A = 28518444
	goto c
R:
	aM = 28518380
	goto S
L:
	ag = 0
	goto O
M:
	aN = K
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if bD&8220 != 0 {
		aN = af
		goto T
	}
	aO = af
	goto N
n:
	if ah == 0 {
		goto U
	}
	O = L
V:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if bK&1 != 0 {
		goto W
	}
	aS = 96
X:
	q = *(*int32)(unsafe.Add(a, uint32(O+aS)))
	bL = base.B2i32(q == 2)
	if q == 2 {
		U = d
		E = O
		F = bL
		G = q
		H = x
		I = y
		goto d
	}
	aT = q + 20
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if bM&1 == 0 {
		goto Y
	}
	B = aT
Z:
	bO = base.B2i32(B == 0)
	if B == 0 {
		U = d
		E = B
		F = bO
		G = q
		H = x
		I = y
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	aV = aU & 8192
	if aV != 0 {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	ak = bP
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	P = aW & 1040384
	al = base.B2i32(10 < ak)
	e = aj
	c = ak
	i = aV
	am = aW
	goto o
U:
	l = L
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = base.B2i32(aP&8223 != 8194)
	if aP&8223 != 8194 {
		U = d
		E = l
		F = bG
		G = ae
		H = x
		I = y
		goto d
	}
	if l == 0 {
		goto ad
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bH&8220 != 0 {
		goto ae
	}
	aR = l
af:
	N = aR
ag:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(N+94))))
	if bJ&32 == 0 {
		l = N
		goto ac
	}
	O = N
	goto V
ad:
	N = 0
	goto ag
ae:
	aQ = l
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aQ+20)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bI&8220 != 0 {
		aQ = ai
		goto ah
	}
	aR = ai
	goto af
W:
	aS = 104
	goto X
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	B = bN
	goto Z
aa:
	ak = int32(uint32(aU)>>15) & 127
	goto ab
p:
	if al == 0 {
		goto ai
	}
	if P != 0 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	j = bW
ak:
	a1 = c - 1
	if i == 0 {
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+a1<<2+12)))
	aq = bZ >> 1
	a3 = base.B2i32(aq != j)
	if aq != j {
		J = d
		aC = j
		aD = a3
		aE = e
		aF = c
		W = aq
		goto e
	}
	a4 = a3
am:
	D = c - 3
	ar = j
	as = a4
	n = e + 12
	goto q
ai:
	if P != 0 {
		goto an
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	C = bR
ao:
	bS = base.B2i32(c != C)
	if c != C {
		S = d
		bb = C
		ay = bS
		az = i
		goto u
	}
	aX = -1
	bT = base.B2i32(c <= 0)
	if c <= 0 {
		s = bT
		t = C
		o = aX
		u = e
		v = c
		w = i
		goto a
	}
	an = e + 12
	aY = 0
	Q = aY
	R = aY
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto aq
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aZ = bU
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(aZ+R)))
	if p == bV {
		goto as
	}
	a0 = R + 4
	ao = Q + 1
	if c != ao {
		Q = ao
		R = a0
		goto ap
	}
	s = ao
	t = a0
	o = aX
	u = an
	v = c
	w = i
	goto a
an:
	C = int32(uint32(am)>>13) & 127
	goto ao
aq:
	aZ = an
	goto ar
as:
	s = Q
	t = R
	o = Q
	u = an
	v = c
	w = i
	goto a
aj:
	j = int32(uint32(am)>>13) & 127
	goto ak
al:
	bX = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+a1<<2)))
	ap = bY >> 1
	a2 = base.B2i32(ap == j)
	if ap == j {
		a4 = a2
		goto am
	}
	J = d
	aC = j
	aD = a2
	aE = e
	aF = c
	W = ap
	goto e
r:
	m.StepsLeft = b - 1
	b1 = Fn10017(m, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		X = D
		Y = ar
		Z = as
		aa = e
		ab = c
		ac = n
		ad = 0
		goto b
	}
	at = b1
	goto s
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	au = b4 & 8192
	a6 = int32(uint32(at) >> 3)
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = D & a6
	if au == 0 {
		goto au
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n+r<<2)))
	if aw != p {
		ax = aw
		goto g
	}
	a8 = n
	a9 = aw
av:
	ba = *(*int32)(unsafe.Add(a, uint32(a8+r<<2+4)))
	s = ba
	t = r
	o = ba >> 1
	u = a9
	v = au
	w = n
	goto a
g:
	if ax&-3 != 0 {
		goto aw
	}
	s = D
	t = r
	o = -1
	u = ax
	v = au
	w = n
	goto a
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	av = *(*int32)(unsafe.Add(a, uint32(a7+r<<2)))
	if av == p {
		a8 = a7
		a9 = av
		goto av
	}
	ax = av
	goto g
aw:
	a6 = r*5 + 2
	goto at
v:
	b6 = *(*int32)(unsafe.Add(a, _consts[92]))
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if bc&1040384 != 0 {
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	aA = b7
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	aB = aA
	T = b6
	goto w
ax:
	aA = int32(uint32(bc)>>13) & 127
	goto ay
x:
	m.StepsLeft = b - 1
	Fn5099(m, T, 25356026, f)
	a = m.M
	b = m.StepsLeft
	bd = 1
	b9 = m.G1
	if b9 == bd {
		X = aB
		Y = T
		Z = ay
		aa = e
		ab = c
		ac = az
		ad = bd
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cc = *(*int32)(unsafe.Add(a, _consts[92]))
	V = cc
	goto B
C:
	m.StepsLeft = b - 1
	Fn5099(m, V, 25186096, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		X = V
		Y = E
		Z = F
		aa = G
		ab = H
		ac = I
		ad = 2
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = f + 32
	m.StepsLeft = b
	return o
G:
	ci = *(*int32)(unsafe.Add(a, _consts[92]))
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if be&1040384 != 0 {
		goto az
	}
	cj = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bf = cj
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	aG = f + 16
	aH = ci
	goto H
az:
	bf = int32(uint32(be)>>13) & 127
	goto aA
I:
	m.StepsLeft = b - 1
	Fn5099(m, aH, 25356071, aG)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		X = aG
		Y = aH
		Z = aD
		aa = aE
		ab = aF
		ac = W
		ad = 3
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10071(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bo, bp, bq, br, bs, f, bt, bu, bv, bw, bx, by, bz, c, e int32
	var p, ah, ai, u, q, bA, bB, bC, bD, bE, bF, bG, aj, bH, i, ak int32
	var al, am, an, ao, v, ap, w, aq, ar, as, x, y, z, bI, at, au int32
	var av, aw, A, B, j, ax, bJ, C, ay, az, D, aA, aB, aC, aD, aE int32
	var E, aF, aG, aH, aI, aJ, F, G, k, bK, aK, aL, bL, bM, r, bN int32
	var aM, h, H, aN, aO, I, aP, J, K, L, aQ, aR, aS, bO, N, aT int32
	var aU, O, P, aV, aW, aX, Q, R, aY, S, T, aZ, a0, a1, U, V int32
	var a2, a3, a4, bP, W, bQ, a5, X, Y, a6, bR, l, bS, bT, s, bU int32
	var bV, a7, n, bW, a8, t, o, Z, a9, ba, aa, bb, bc, bd, ab, be int32
	var bf, ac, bg, bh, ad, ae, bi, bX, af, bj, bk, ag, bY, bl, bZ, bm int32
	var b0, bn, b1, b2, b3, b4, b5, b6, g, b7, b8, b9 int32
	d = 0
	bo = m.G1
	if bo == 2 {
		goto e
	}
	c = l0
	e = l1
	p = l2
	ah = d
	ai = d
	u = d
	q = d
f:
	bA = m.G1
	if bA == 2 {
		goto g
	}
	aj = d
h:
	bH = m.G1
	if bH == 0 {
		goto i
	}
	A = d
	B = ah
	j = ai
	ax = q
j:
	bJ = m.G1
	if bJ == 0 {
		goto k
	}
	G = B
	k = ax
l:
	bK = m.G1
	aK = 0
	if base.B2i32(bK == aK)|base.B2i32(aj == aK) != 0 {
		goto m
	}
	r = u
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	a7 = j
p:
	n = a7
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
e:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	by = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c = bt
	e = bu
	p = bv
	ah = bw
	ai = bx
	u = bz
	q = by
	goto f
t:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 28
	m.StepsLeft = b
	return
g:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aj = bG
	goto h
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i <= 0 {
		au = q
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+12)))
	al = 2
	am = ak + i<<(uint(al)%32)
	an = 1
	ao = i - an
	v = ao & e
	ap = *(*int32)(unsafe.Add(a, uint32(am+v<<(uint(al)%32))))
	if e != int32(uint32(ap)>>(uint(an)%32)) {
		goto u
	}
	at = v
v:
	*(*int32)(unsafe.Add(a, uint32(ak+at<<2))) = p
	m.StepsLeft = b
	return
c:
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = av>>1 + av
	A = aw
	B = base.B2i32(aw < i)
	j = i
	ax = au
	goto j
u:
	w = 1
	aq = v
	ar = ap
	as = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar&1 == 0 {
		au = as
		goto c
	}
	x = 1
	y = (w + aq) & ao
	z = *(*int32)(unsafe.Add(a, uint32(am+y<<2)))
	bI = base.B2i32(int32(uint32(z)>>(uint(x)%32)) != e)
	if int32(uint32(z)>>(uint(x)%32)) != e {
		w = w + x
		aq = y
		ar = z
		as = bI
		goto w
	}
	at = y
	goto v
k:
	if B != 0 {
		n = j
		goto q
	}
	C = 4
	ay = *(*int32)(unsafe.Add(a, uint32(c+C)))
	az = ay + ay>>1
	D = 2
	aA = az>>(uint(D)%32) | az>>3
	aB = aA | aA>>(uint(D)%32)
	aC = aB | aB>>(uint(C)%32)
	aD = aC | aC>>8
	aE = (aD|aD>>16)<<(uint(D)%32) + C
	if aE < j {
		goto x
	}
	F = aE
y:
	G = F << 3
	k = F
	goto l
x:
	E = 2
	aF = A>>(uint(E)%32) | A>>3
	aG = aF>>(uint(E)%32) | aF
	aH = 4
	aI = aG>>(uint(aH)%32) | aG
	aJ = aI>>8 | aI
	F = (aJ>>16|aJ)<<(uint(E)%32) + aH
	goto y
m:
	aL = 1
	m.StepsLeft = b - 1
	bL = Fn5677(m, aL, G)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == aL {
		goto t
	}
	r = bL
	goto n
o:
	aM = c + 12
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 0 {
		goto z
	}
	aN = k - 1
	aO = 2
	I = r + k<<(uint(aO)%32)
	aP = 0
	J = aP
	K = aP
	L = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = K << 2
	aR = *(*int32)(unsafe.Add(a, uint32(h+H<<(uint(aO)%32)+aQ)))
	aS = int32(uint32(aR) >> 1)
	if aS != 0 {
		goto B
	}
	U = J
	V = L
C:
	a2 = K + 1
	if H != a2 {
		J = U
		K = a2
		L = V
		goto A
	}
	a3 = U
	a4 = V
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(aM))) = r
	*(*int32)(unsafe.Add(a, uint32(c+8))) = a4
	*(*int32)(unsafe.Add(a, uint32(c+4))) = a3
	bP = m.G0
	W = bP - 16
	m.G0 = W
	if h == 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[64]))
	if bQ != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn12770(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = W + 16
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = bV
	goto p
z:
	a3 = 0
	a4 = d
	goto D
B:
	bO = *(*int32)(unsafe.Add(a, uint32(aQ+h)))
	N = aS & aN
	aT = 2
	aU = I + N<<(uint(aT)%32)
	O = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(aT) <= uint32(O) {
		goto F
	}
	T = O
	aZ = N
G:
	a0 = aZ << 2
	*(*int32)(unsafe.Add(a, uint32(r+a0))) = bO
	*(*int32)(unsafe.Add(a, uint32(a0+I))) = aR&-2 | T
	a1 = 1
	U = J + a1
	V = L + (T ^ a1)
	goto C
F:
	P = 1
	aV = O
	aW = N
	aX = aU
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aV | Q
	R = (P + aW) & aN
	aY = I + R<<2
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(Q) < uint32(S) {
		P = P + Q
		aV = S
		aW = R
		aX = aY
		goto H
	}
	T = S
	aZ = R
	goto G
E:
	a5 = *(*int32)(unsafe.Add(a, _consts[63]))
	if a5 == 0 {
		goto I
	}
	l = a5
J:
	if l == 0 {
		s = l
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[76]))
	if bS != 0 {
		s = l
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l+328)))
	m.StepsLeft = b - 1
	Fn5763(m, bT, h)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	bU = Fn5645(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, bU, h)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	m.StepsLeft = b - 1
	X = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	Y = 0
	if X == Y {
		s = Y
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if a6 == 0 {
		s = Y
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	l = bR
	goto J
r:
	a8 = n - 1
	t = a8 & e
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o == 0 {
		ad = t
		ae = n
		goto d
	}
	Z = 2
	a9 = o + n<<(uint(Z)%32) + t<<(uint(Z)%32)
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(ba) < uint32(Z) {
		ad = t
		ae = n
		goto d
	}
	aa = 1
	bb = t
	bc = a9
	bd = ba
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd | ab
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = 2
	ac = (aa + bb) & a8
	bg = o + be<<(uint(bf)%32) + ac<<(uint(bf)%32)
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(ab) < uint32(bh) {
		aa = aa + ab
		bb = ac
		bc = bg
		bd = bh
		goto K
	}
	ad = ac
	ae = be
d:
	bi = c + 4
	bX = *(*int32)(unsafe.Add(a, uint32(bi)))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bX + af
	bj = 2
	bk = ad << (uint(bj) % 32)
	ag = bk + (o + ae<<(uint(bj)%32))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bY&af == 0 {
		goto L
	}
	bn = af
M:
	*(*int32)(unsafe.Add(a, uint32(bk+o))) = p
	*(*int32)(unsafe.Add(a, uint32(ag))) = bn | e<<1
	goto s
L:
	bl = c + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bZ + bm
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	bn = b0 & bm
	goto M
}
func Fn10720(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, ab, ac, ad, ae, af, h, ag, ah, ai, aj, ak, al, b, c, f int32
	var t, E, F, am, an, ao, ap, aq, ar, as, g, at, G, H, p, u int32
	var au, I, av, J, aw, ax, ay, az, v, e, aA, i, aB, K, w, aC int32
	var L, aD, aE, N, aF, O, x, aG, aH, aI, P, aJ, Q, y, aK, aL int32
	var aM, q, aN, aO, aP, aQ, R, S, aR, aS, aT, z, T, aU, aV, aW int32
	var U, V, W, aX, X, A, Y, aY, B, r, C, Z, aZ, D, s, aa int32
	var a0, a1, j, k, l, a2, a3, a4, a5, a6, a7, n, a8, a9, ba int32
	o = 0
	ab = m.G1
	if ab == 2 {
		goto j
	}
	b = l0
	c = l1
	f = l2
	t = o
	E = o
	F = o
k:
	am = m.G1
	if am == 2 {
		goto l
	}
	g = o
m:
	at = m.G1
	if at == 0 {
		goto n
	}
	p = E
	u = F
o:
	au = m.G1
	if c != 0 {
		goto p
	}
	I = 1
q:
	if I != 0 {
		goto r
	}
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	v = t
	e = u
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	i = v
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	w = i
y:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	aE = m.G1
	if aE == 0 {
		goto a
	}
	N = w
B:
	aF = m.G1
	if aF == 0 {
		goto C
	}
	x = N
D:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
F:
	aI = m.G1
	if aI == 0 {
		goto a
	}
	P = x
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
	y = P
I:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
K:
	aM = m.G1
	if aM == 0 {
		goto a
	}
	q = y
L:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	aP = m.G1
	aQ = m.G1
	if aQ != 0 {
		goto O
	}
	R = c & 3
P:
	if R != 0 {
		goto Q
	}
	S = 1
R:
	if S != 0 {
		goto S
	}
T:
	aT = m.G1
	if aT == 0 {
		goto U
	}
a:
	aV = m.G1
	if aV == 0 {
		goto V
	}
d:
	aW = m.G1
	if aW == 0 {
		goto W
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto X
	}
Y:
	m.StepsLeft = d
	return
j:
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
	b = ag
	c = ah
	f = ai
	t = aj
	E = al
	F = ak
	goto k
c:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = p
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 24
	m.StepsLeft = d
	return
l:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = as
	goto m
n:
	G = m.G0
	H = G - 16
	m.G0 = H
	p = H
	u = G
	goto o
p:
	I = au
	goto q
r:
	av = m.G1
	J = 0
	if base.B2i32(av == J)|base.B2i32(g == J) != 0 {
		goto Z
	}
aa:
	ax = m.G1
	if ax == 0 {
		goto ab
	}
	goto s
Z:
	m.StepsLeft = d - 1
	Fn10712(m, b)
	a = m.M
	d = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		j = t
		k = u
		l = 0
		goto c
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
	goto b
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	v = base.B2i32(c == f)
	e = az & 31
	goto u
v:
	if v != 0 {
		goto d
	}
	i = e - 1
	goto w
x:
	switch i {
	case 0:
	default:
		q = i
		goto L
	case 8:
		P = i
		goto G
	case 11:
		N = i
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	K = c & 3
	if K != 0 {
		goto a
	}
	w = K
	goto y
z:
	m.StepsLeft = d - 1
	Fn5669(m, b, c)
	a = m.M
	d = m.StepsLeft
	L = 1
	aD = m.G1
	if aD == L {
		j = w
		k = e
		l = L
		goto c
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	O = c & 3
	if O != 0 {
		goto a
	}
	x = O
	goto D
E:
	m.StepsLeft = d - 1
	Fn5669(m, b, c)
	a = m.M
	d = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		j = x
		k = e
		l = 2
		goto c
	}
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	Q = c & 3
	if Q != 0 {
		goto a
	}
	y = Q
	goto I
J:
	m.StepsLeft = d - 1
	Fn5669(m, b, c)
	a = m.M
	d = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = y
		k = e
		l = 3
		goto c
	}
	goto K
M:
	m.StepsLeft = d - 1
	Fn10716(m, b, c)
	a = m.M
	d = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		j = q
		k = e
		l = 4
		goto c
	}
	goto N
O:
	R = q
	goto P
Q:
	S = aP
	goto R
S:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
ad:
	goto T
ac:
	m.StepsLeft = d - 1
	Fn5669(m, b, c)
	a = m.M
	d = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		j = q
		k = e
		l = 5
		goto c
	}
	goto ad
U:
	z = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	T = z + 96
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	if aU == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(z+92))) = b
	goto a
V:
	if f == 0 {
		goto d
	}
	if b == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
	goto d
W:
	if e == 1 {
		goto ae
	}
	if c&3 != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&31 != 26 {
		goto f
	}
	if C&127002 == 53274 {
		goto f
	}
	if C&131072 != 0 {
		goto af
	}
	Z = 1610612736
ag:
	D = Z
ah:
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&31 != 26 {
		goto e
	}
	if s&127002 == 53274 {
		goto e
	}
	if D&268435456 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s & -131078
	goto b
ae:
	U = 0
	V = base.B2i32(b == U) | base.B2i32(b&3 != U)
	if V != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W&31 != 26 {
		goto g
	}
	if W&127002 == 53274 {
		goto g
	}
	X = 1073741824
aj:
	if c&3 != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&31 != 26 {
		goto h
	}
	if A&127002 == 53274 {
		goto h
	}
	if A&131072 != 0 {
		goto ak
	}
	Y = 1610612736
al:
	B = Y
am:
	if V != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r&31 != 26 {
		goto i
	}
	if r&127002 == 53274 {
		goto i
	}
	if B&268435456 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r & -131078
	goto b
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b+8)))
	X = aX&66584576 | 1073741824
	goto aj
h:
	aY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	B = aY
	goto am
ak:
	Y = 1879048193
	goto al
i:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = X | B&-1677197313
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = r | 131072
	goto b
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = aZ
	goto ah
af:
	Z = 1879048193
	goto ag
e:
	aa = b + 8
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = D&-1677197313 | a0&1677197312
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = s | 131072
	goto b
X:
	m.G0 = p + 16
	goto Y
}
func Fn11061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cA, cB, cC, cD, cE, l, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var d, f, al, c, h, bw, bx, by, aW, cO, cP, cQ, cR, cS, cT, cU int32
	var i, cV, cW, aX, A, g, am, cX, bz, cY, cZ, e, c0, an, c1, F int32
	var c2, c3, c4, aY, ao, j, c5, c6, aZ, c7, c8, c9, da, db, a0, dc int32
	var dd, de, a1, bA, bB, df, dg, dh, di, dj, dk, dl, bC, dm, dn, a2 int32
	var do, ap, a3, aq, dp, bD, dq, dr, a4, ds, dt, bE, du, dv, dw, dx int32
	var dy, dz, a5, dA, dB, dC, bF, bG, dD, G, dE, bH, bI, bJ, dF, dG int32
	var ar, dH, a6, a7, a8, dI, dJ, dK, dL, dM, dN, dO, dP, as, dQ, dR int32
	var dS, dT, dU, dV, dW, bK, dX, dY, at, dZ, bL, d0, d1, bM, d2, d3 int32
	var d4, d5, d6, d7, bN, d8, d9, ea, eb, ec, a9, ed, k, ee, ef, H int32
	var eg, bO, eh, ei, ej, ek, el, bP, em, en, ba, bb, eo, ep, eq, er int32
	var es, et, eu, bc, ev, ew, I, ex, bQ, ey, ez, bd, eA, bR, eB, eC int32
	var bS, eD, bT, bU, eE, bV, bW, eF, eG, eH, eI, eJ, eK, bX, eL, eM int32
	var eN, bY, eO, be, eP, eQ, bf, bZ, J, au, av, eR, aw, eS, eT, eU int32
	var eV, eW, K, eX, eY, eZ, e0, e1, e2, B, U, ax, b0, b1, bg, e3 int32
	var e4, e5, e6, e7, e8, e9, V, fa, fb, b2, fc, fd, bh, L, fe, ff int32
	var ay, fg, b3, fh, fi, W, fj, fk, X, fl, fm, b4, fn, az, fo, fp int32
	var fq, bi, fr, fs, ft, aA, aB, aC, aD, aE, fu, fv, fw, fx, fy, fz int32
	var N, fA, fB, fC, fD, fE, fF, fG, bj, aF, fH, bk, aG, fI, b5, aH int32
	var b6, b7, fJ, fK, b8, Y, Z, aa, bl, fL, fM, fN, fO, b9, aI, fP int32
	var bm, fQ, aJ, fR, fS, fT, fU, fV, O, fW, fX, fY, fZ, f0, f1, x int32
	var ab, ac, ad, y, ca, f2, f3, f4, f5, f6, f7, f8, ae, f9, ga, cb int32
	var gb, gc, z, cc, gd, ge, cd, ce, gf, gg, P, gh, gi, aK, Q, gj int32
	var gk, cf, gl, af, gm, aL, cg, ch, ci, gn, bn, bo, bp, aM, gp, gq int32
	var cj, ck, cl, cm, cn, gr, bq, co, cp, cq, cr, gs, gt, br, gu, gv int32
	var gw, aN, aO, aP, aQ, aR, aS, gx, gy, gz, gA, gB, gC, R, gD, gE int32
	var gF, gG, n, C, D, E, gH, bs, gI, aT, aU, aV, gJ, gK, gL, bt int32
	var gM, cs, ct, cu, ag, ah, ai, aj, S, ak, gN, cv, cw, cx, cy, bu int32
	var cz, gO, gP, bv, gQ, gR, gS, o, p, q, r, s, t, u, v, gT int32
	var gU, gV, gW, gX, gY, w, gZ, g0, g1 int32
	_ = eQ
	T = 0
	cA = m.G1
	if cA == 2 {
		goto n
	}
	d = l0
	f = l1
	al = l2
	c = l3
	h = l4
	bw = T
	bx = T
	by = T
	aW = T
o:
	cO = m.G1
	if cO == 2 {
		goto p
	}
	i = T
q:
	cV = m.G1
	if cV == 0 {
		goto r
	}
	A = bw
	g = bx
	am = by
s:
	cX = m.G1
	bz = 0
	if base.B2i32(cX == bz)|base.B2i32(i == bz) != 0 {
		goto t
	}
	e = am
u:
	c0 = m.G1
	if c0 != 0 {
		goto v
	}
	an = base.B2i32(e == 0)
w:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	ao = A
	j = an
y:
	c5 = m.G1
	if c5|h == 0 {
		goto z
	}
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	G = ao
B:
	dE = m.G1
	if dE == 0 {
		goto C
	}
	a7 = h
	a8 = G
D:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	k = a8
F:
	ee = m.G1
	if ee == 0 {
		goto G
	}
	H = a7
H:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
	be = c
J:
	eP = m.G1
	if eP == 0 {
		goto K
	}
	J = f
	au = be
	av = H
L:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	fE = m.G1
	if fE == 0 {
		goto O
	}
	Y = J
	Z = au
	aa = av
	bl = k
P:
	fL = m.G1
	if fL|Z == 0 {
		aI = Y >> 1
		goto Q
	}
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
	b9 = bl
S:
	aI = b9
Q:
	fP = m.G1
	if fP != 0 {
		goto T
	}
	bm = 1
U:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
W:
	n = bm
	C = Z
	D = aa
	E = aI
b:
	gH = m.G1
	if gH == 0 {
		goto X
	}
	aT = C
	aU = D
	aV = E
Y:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(i == 7) != 0 {
		goto Z
	}
	bt = n
aa:
	gM = m.G1
	if gM == 0 {
		goto ab
	}
	ct = d
	cu = aV
ac:
	ag = ct
	ah = bt
	ai = aT
	aj = aU
	S = cu
	ak = j
c:
	gN = m.G1
	if gN == 0 {
		goto ad
	}
	cv = ag
	cw = ah
	cx = ai
	cy = aj
	bu = S
	cz = ak
ae:
	gO = m.G1
	if gO == 0 {
		goto af
	}
	bv = cv
ag:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(i == 8) != 0 {
		goto ah
	}
ai:
	gS = m.G1
	if gS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 36
	cE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = cF
	f = cN
	al = cG
	c = cH
	h = cI
	bw = cJ
	bx = cK
	by = cL
	aW = cM
	goto o
a:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = v
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = u
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 36
	m.StepsLeft = b
	return 0
p:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	i = cU
	goto q
r:
	cW = m.G0
	aX = cW - 48
	m.G0 = aX
	A = -1
	g = aX
	am = aX + 40
	goto s
t:
	m.StepsLeft = b - 1
	cY = Fn10906(m, f, 157, am)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		o = d
		p = f
		q = c
		r = h
		s = A
		t = am
		u = aW
		v = 0
		goto a
	}
	e = cY
	goto u
v:
	an = aW
	goto w
x:
	if an != 0 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = an
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if F == 0 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = F
		goto c
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if c2&15 == 7 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = F
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if c3&16 != 0 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = F
		goto c
	}
	if c&1 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	c4 = Fn10035(m, c)
	a = m.M
	b = m.StepsLeft
	aY = c4
al:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 6
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aY
	ao = aY
	j = F
	goto y
ak:
	aY = c<<8 | 14
	goto al
z:
	n = 1
	C = c
	D = h
	E = ao
	goto b
A:
	aZ = 0
	c7 = m.G1
	if c7 == 2 {
		goto am
	}
	a1 = e
	bA = aZ
	bB = aZ
an:
	df = m.G1
	if df == 2 {
		goto ao
	}
	bC = aZ
ap:
	dm = m.G1
	if dm == 0 {
		goto aq
	}
	ap = a1
	a3 = bA
	aq = bB
ar:
	dp = m.G1
	bD = 0
	if base.B2i32(dp == bD)|base.B2i32(bC == bD) != 0 {
		goto as
	}
	a4 = ap
at:
	ds = m.G1
	if ds == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bG = 1
	dD = m.G1
	if dD == bG {
		o = d
		p = f
		q = c
		r = h
		s = ao
		t = e
		u = j
		v = bG
		goto a
	}
	G = bF
	goto B
am:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 12
	db = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(a0)))
	dd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	de = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = dc
	bA = de
	bB = dd
	goto an
av:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ap
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a3
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	bF = 0
	goto h
ao:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bC = dl
	goto ap
aq:
	dn = m.G0
	a2 = dn - 16
	m.G0 = a2
	do = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	ap = do
	a3 = a2 + 12
	aq = a2
	goto ar
as:
	m.StepsLeft = b - 1
	dq = Fn8140(m, ap, a3)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto av
	}
	a4 = dq
	goto at
au:
	dt = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	m.G0 = aq + 16
	if a4 != dt {
		goto aw
	}
	bE = 0
ax:
	bF = bE ^ a4
	goto h
aw:
	bE = -1
	goto ax
C:
	if 3 <= G {
		cv = d
		cw = f
		cx = c
		cy = h
		bu = G
		cz = j
		goto ae
	}
	bH = base.B2i32(G == 1)
	if bH == 0 {
		goto ay
	}
	bI = *(*int32)(unsafe.Add(a, _consts[63]))
	if bI == 0 {
		goto az
	}
	ar = bI
aA:
	dH = *(*int32)(unsafe.Add(a, uint32(ar+312)))
	a6 = base.B2i32(dH != 2)
	if a6 == 0 {
		goto aB
	}
	a7 = a6
	a8 = ar
	goto D
ay:
	n = 2
	C = c
	D = bH
	E = G
	goto b
az:
	bJ = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bJ
	dF = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	ar = dG
	goto aA
aB:
	n = 1
	C = c
	D = a6
	E = ar
	goto b
E:
	dJ = m.G1
	if dJ == 2 {
		goto aC
	}
	as = e
aD:
	dQ = m.G1
	if dQ == 2 {
		goto aE
	}
	bK = 0
aF:
	dX = m.G1
	if dX == 0 {
		goto aG
	}
	at = as
aH:
	dZ = m.G1
	bL = 0
	if base.B2i32(dZ == bL)|base.B2i32(bK == bL) != 0 {
		goto aI
	}
	bM = at
aJ:
	d2 = m.G1
	if d2 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ed = m.G1
	if ed == 1 {
		o = d
		p = f
		q = c
		r = a7
		s = a8
		t = e
		u = j
		v = 2
		goto a
	}
	k = a9
	goto F
aC:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	as = dP
	goto aD
aL:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bN
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = at
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bN
	a9 = 0
	goto f
aE:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bK = dW
	goto aF
aG:
	if as != 0 {
		dY = *(*int32)(unsafe.Add(a, uint32(as+8)))
		at = dY
		goto aH
	}
	a9 = 2
	goto f
aI:
	m.StepsLeft = b - 1
	d0 = Fn8175(m, at)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aL
	}
	bM = d0
	goto aJ
aK:
	a9 = bM
	goto f
G:
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	H = ef
	goto H
I:
	bO = 0
	eh = m.G1
	if eh == 2 {
		goto aM
	}
	ba = c
	bb = bO
aN:
	eo = m.G1
	if eo == 2 {
		goto aO
	}
	bc = bO
aP:
	ev = m.G1
	if ev == 0 {
		goto aQ
	}
	I = ba
aR:
	ex = m.G1
	bQ = 0
	if base.B2i32(ex == bQ)|base.B2i32(bc == bQ) != 0 {
		goto aS
	}
	bd = bb
aT:
	eA = m.G1
	if bd != 0 {
		goto aU
	}
	bR = 1
aV:
	if bR != 0 {
		goto aW
	}
	bU = I
aX:
	eE = m.G1
	if eE == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eO = m.G1
	if eO == 1 {
		o = d
		p = f
		q = c
		r = H
		s = k
		t = e
		u = j
		v = 3
		goto a
	}
	be = bY
	goto J
aM:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 8
	el = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(bP)))
	en = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ba = em
	bb = en
	goto aN
j:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bW
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = I
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	bY = 0
	goto i
aO:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bc = eu
	goto aP
aQ:
	m.StepsLeft = b - 1
	ew = Fn10014(m, ba)
	a = m.M
	b = m.StepsLeft
	I = ew
	goto aR
aS:
	m.StepsLeft = b - 1
	ey = Fn9736(m, I)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bV = bb
		bW = 0
		goto j
	}
	bd = ey
	goto aT
aU:
	bR = eA
	goto aV
aW:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(bc == 1) != 0 {
		goto aZ
	}
	bT = I
a0:
	bU = bT
	goto aX
aZ:
	m.StepsLeft = b - 1
	eC = Fn9721(m, I)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eD = m.G1
	if eD == bS {
		bV = bd
		bW = bS
		goto j
	}
	bT = eC
	goto a0
aY:
	bY = bU
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = be
	eQ = base.B2i32(H&8223 == 8194)
	if H&8223 == 8194 {
		goto a1
	}
	bf = 35
a2:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bf
	if H&8223 == 8194 {
		goto a3
	}
	bZ = f
a4:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bZ
	J = 1
	au = g + 16
	av = bf
	goto L
a1:
	bf = 46
	goto a2
a3:
	bZ = al
	goto a4
M:
	aw = 0
	eS = m.G1
	if eS == 2 {
		goto a5
	}
	B = 1
	U = 25216551
	ax = au
	b0 = aw
	b1 = aw
	bg = aw
a6:
	e3 = m.G1
	if e3 == 2 {
		goto a7
	}
	V = aw
a8:
	fa = m.G1
	if fa == 0 {
		goto a9
	}
	bh = b0
	L = b1
ba:
	fe = m.G1
	if fe == 0 {
		goto bb
	}
	ay = bh
bc:
	fg = m.G1
	b3 = 0
	if base.B2i32(fg == b3)|base.B2i32(V == b3) != 0 {
		goto bd
	}
	W = ay
be:
	fj = m.G1
	if fj == 0 {
		goto bf
	}
	X = bg
bg:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(V == 1) != 0 {
		goto bh
	}
	az = U
bi:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(V == 2) != 0 {
		goto bj
	}
	bi = B
bk:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(V == 3) != 0 {
		goto bl
	}
g:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
k:
	fD = m.G1
	if fD == 1 {
		o = d
		p = J
		q = au
		r = av
		s = k
		t = e
		u = j
		v = 4
		goto a
	}
	goto N
a5:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 24
	eW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	eY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	B = eX
	U = e2
	ax = eY
	b0 = eZ
	b1 = e0
	bg = e1
	goto a6
d:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = aE
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aA
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aD
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 24
	goto k
a7:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	V = e9
	goto a8
a9:
	fb = m.G0
	b2 = fb - 16
	m.G0 = b2
	m.StepsLeft = b - 1
	fc = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bh = base.B2i32(fd == 2)
	L = b2
	goto ba
bb:
	if bh != 0 {
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, _consts[97]))
	if int32(uint32(ff)>>(uint(B)%32))&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ax
	ay = L + 12
	goto bc
bd:
	m.StepsLeft = b - 1
	fh = Fn11179(m, ay)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		aA = B
		aB = U
		aC = ay
		aD = bg
		aE = 0
		goto d
	}
	W = fh
	goto be
bf:
	fk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	X = fk
	goto bg
bh:
	m.StepsLeft = b - 1
	fm = Fn5107(m, 0, W, X, U, ax)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fn = m.G1
	if fn == b4 {
		aA = B
		aB = U
		aC = W
		aD = X
		aE = b4
		goto d
	}
	az = fm
	goto bi
bj:
	m.StepsLeft = b - 1
	fp = Fn5113(m, B)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		aA = B
		aB = az
		aC = W
		aD = X
		aE = 2
		goto d
	}
	bi = fp
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5112(m, az, bi)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		aA = bi
		aB = az
		aC = W
		aD = X
		aE = 3
		goto d
	}
	goto g
bm:
	m.G0 = L + 16
	goto k
O:
	fF = base.B2i32(k == 2)
	if k == 2 {
		n = J
		C = fF
		D = av
		E = k
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if fG&32 == 0 {
		goto bn
	}
	bk = k + 12
	aG = *(*int32)(unsafe.Add(a, uint32(bk)))
	fI = base.B2i32(aG == 2)
	if aG == 2 {
		n = J
		C = bk
		D = fI
		E = aG
		goto b
	}
	b5 = bk
	aH = aG
bo:
	b6 = aH + 16
	b7 = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if fJ&32 != 0 {
		goto bp
	}
	b8 = b6
bq:
	Y = b7
	Z = base.B2i32(b7&1 == 0)
	aa = b8
	bl = aH
	goto P
bn:
	bj = *(*int32)(unsafe.Add(a, uint32(k+20)))
	aF = *(*int32)(unsafe.Add(a, uint32(bj)))
	fH = base.B2i32(aF != 2)
	if aF != 2 {
		b5 = bj
		aH = aF
		goto bo
	}
	n = J
	C = bj
	D = fH
	E = aF
	goto b
bp:
	fK = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = fK
	goto bq
R:
	m.StepsLeft = b - 1
	fN = Fn7484(m, Y)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		o = d
		p = Y
		q = Z
		r = aa
		s = bl
		t = e
		u = j
		v = 5
		goto a
	}
	b9 = fN
	goto S
T:
	bm = Y
	goto U
V:
	aJ = 0
	fR = m.G1
	if fR == 2 {
		goto br
	}
	x = 1
	ab = aa
	ac = aI
	ad = 25265274
	y = aJ
	ca = aJ
bs:
	f2 = m.G1
	if f2 == 2 {
		goto bt
	}
	ae = aJ
bu:
	f9 = m.G1
	if f9 == 0 {
		goto bv
	}
	z = ca
	cc = aJ
bw:
	gd = m.G1
	if gd == 0 {
		goto bx
	}
by:
	ge = m.G1
	cd = 0
	if base.B2i32(ge == cd)|base.B2i32(ae == cd) != 0 {
		goto bz
	}
	P = ad
bA:
	gh = m.G1
	if gh == 0 {
		goto bB
	}
	aK = ab
	Q = ac
bC:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(ae == 1) != 0 {
		goto bD
	}
	af = aK
bE:
	gm = m.G1
	if gm == 0 {
		goto bF
	}
	bp = x
	aM = y
bG:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(ae == 2) != 0 {
		goto bH
	}
bI:
	cj = bp
	ck = af
	cl = Q
	cm = P
	cn = aM
bJ:
	gr = m.G1
	if gr == 0 {
		goto bK
	}
	bq = cj
	co = ck
	cp = cl
	cq = cm
	cr = cn
bL:
	gs = m.G1
	if gs == 0 {
		goto bM
	}
	br = bq
bN:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(ae == 3) != 0 {
		goto bO
	}
bP:
	gw = m.G1
	if gw == 0 {
		goto bQ
	}
l:
	gG = m.G1
	if gG == 1 {
		o = d
		p = bm
		q = Z
		r = aa
		s = aI
		t = e
		u = j
		v = 6
		goto a
	}
	goto W
br:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 24
	fV = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(O)))
	fX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	x = fW
	ab = fX
	ac = fY
	ad = fZ
	y = f0
	ca = f1
	goto bs
e:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = aS
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = z
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 24
	goto l
bt:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	ae = f8
	goto bu
bv:
	ga = m.G0
	cb = ga - 16
	m.G0 = cb
	m.StepsLeft = b - 1
	gb = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	z = cb
	cc = base.B2i32(gc == 2)
	goto bw
bx:
	if cc != 0 {
		cj = x
		ck = ab
		cl = ac
		cm = ad
		cn = y
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	goto by
bz:
	ce = 0
	m.StepsLeft = b - 1
	gf = Fn5107(m, ce, ab, ac, ad, y)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		aN = x
		aO = ab
		aP = ac
		aQ = ad
		aR = y
		aS = ce
		goto e
	}
	P = gf
	goto bA
bB:
	gi = *(*int32)(unsafe.Add(a, _consts[98]))
	aK = gi
	Q = z + 12
	goto bC
bD:
	m.StepsLeft = b - 1
	gk = Fn9464(m, aK, x, Q)
	a = m.M
	b = m.StepsLeft
	cf = 1
	gl = m.G1
	if gl == cf {
		aN = x
		aO = aK
		aP = Q
		aQ = P
		aR = y
		aS = cf
		goto e
	}
	af = gk
	goto bE
bF:
	if af == 0 {
		bq = x
		co = af
		cp = Q
		cq = P
		cr = y
		goto bL
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aL == 0 {
		bn = x
		bo = 2
		goto m
	}
	cg = 0
	ch = base.B2i32(aL&1 == cg)
	if ch == cg {
		goto bR
	}
	m.StepsLeft = b - 1
	gn = Fn10035(m, aL)
	a = m.M
	b = m.StepsLeft
	bn = ch
	bo = gn
m:
	bp = bn
	aM = bo
	goto bG
bR:
	ci = aL << 8
	bn = ci
	bo = ci | 14
	goto m
bH:
	m.StepsLeft = b - 1
	Fn5112(m, P, aM)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		aN = bp
		aO = af
		aP = Q
		aQ = P
		aR = aM
		aS = 2
		goto e
	}
	goto bI
bK:
	m.G0 = z + 16
	goto l
bM:
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	gt = *(*int32)(unsafe.Add(a, _consts[23]))
	br = gt
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5099(m, br, 25297009, z)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		aN = br
		aO = co
		aP = cp
		aQ = cq
		aR = cr
		aS = 3
		goto e
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bs = d + 80
	gI = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	aT = gI
	aU = g + 32
	aV = bs
	goto Y
Z:
	m.StepsLeft = b - 1
	gK = Fn10939(m, d, al, 157, n, aU, e, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		o = d
		p = n
		q = aT
		r = aU
		s = aV
		t = e
		u = j
		v = 7
		goto a
	}
	bt = gK
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aT
	cs = bt & -3
	ct = cs
	cu = base.B2i32(cs != 0)
	goto ac
ad:
	m.G0 = g + 48
	m.StepsLeft = b
	return S
af:
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	gP = *(*int32)(unsafe.Add(a, _consts[23]))
	bv = gP
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5099(m, bv, 25360822, g)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		o = bv
		p = cw
		q = cx
		r = cy
		s = bu
		t = e
		u = cz
		v = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11193(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bx, by, bz, bA, bB, u, bC, bD, bE, bF, bG, bH, bI, h, i int32
	var aW, ap, aX, aY, t, bJ, bK, bL, bM, bN, bO, bP, f, bQ, bR, aZ int32
	var bS, a0, Q, v, aq, bT, R, bU, a1, C, D, bV, a2, ar, as, bW int32
	var bX, g, S, y, d, bY, bZ, b0, at, T, b1, a3, a4, b2, b3, z int32
	var b4, b5, U, b6, b7, b8, b9, ca, cb, cc, cd, V, ce, cf, cg, ch int32
	var ci, cj, ck, cl, a5, cm, cn, a6, co, cp, cq, cr, cs, ct, a7, cu int32
	var cv, cw, cx, cy, a8, a9, cz, c, cA, ba, cB, cC, au, av, E, e int32
	var s, cD, cE, cF, cG, bb, bc, bd, F, W, cH, aw, ax, cI, cJ, ay int32
	var cK, az, G, X, cL, aA, aB, cM, cN, Y, cO, aC, Z, H, cP, aD int32
	var aE, cQ, cR, aF, cS, cT, be, aG, I, J, K, cU, cV, cW, cX, cY int32
	var cZ, bf, aa, c0, bg, c1, c2, ab, aH, c3, ac, c4, c5, c6, c7, c8 int32
	var aI, c9, da, db, L, bh, bi, dc, dd, de, df, dg, dh, di, aJ, dj int32
	var dk, dl, ad, aK, dm, ae, dn, do, dp, A, B, N, bj, dq, dr, ds int32
	var bk, O, bl, dt, af, du, bm, dv, dw, aL, dx, bn, aM, dy, dz, bo int32
	var dA, bp, P, dB, dC, bq, aN, dD, dE, br, ag, dF, bs, bt, bu, dG int32
	var dH, dI, dJ, dK, dL, aO, dM, dN, dO, bv, dP, aP, dQ, bw, aQ, aR int32
	var aS, aT, aU, dR, dS, ah, dT, dU, dV, ai, aj, ak, al, am, an, ao int32
	var dW, dX, aV, dY, dZ, d0, j, k, l, n, o, p, q, r, d1, d2 int32
	var d3, d4, d5, d6, w, d7, d8, d9 int32
	x = 0
	bx = m.G1
	if bx == 2 {
		goto m
	}
	h = l0
	i = l1
	aW = x
	ap = x
	aX = x
	aY = x
	t = x
n:
	bJ = m.G1
	if bJ == 2 {
		goto o
	}
	f = x
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	Q = aW
	v = aX
	aq = aY
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	g = Q
	S = ap
	y = v
	d = aq
t:
	bY = m.G1
	if bY|y == 0 {
		goto u
	}
	T = i
v:
	b1 = m.G1
	a3 = 0
	if base.B2i32(b1 == a3)|base.B2i32(f == a3) != 0 {
		goto w
	}
	z = S
x:
	b4 = m.G1
	if b4 == 0 {
		goto y
	}
	U = h
z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	c = T
B:
	cA = m.G1
	if cA == 0 {
		goto C
	}
	E = U
	e = y
	s = t
D:
	cD = m.G1
	if cD == 0 {
		goto E
	}
F:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
b:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	F = E
	W = z
I:
	cH = m.G1
	if cH == 0 {
		goto J
	}
	ax = W
K:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	ay = ax
e:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	G = F
	X = ay
O:
	cL = m.G1
	if cL == 0 {
		goto P
	}
	aB = X
Q:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
S:
	Y = aB
f:
	cO = m.G1
	if cO == 0 {
		goto T
	}
	Z = G
	H = g
U:
	cP = m.G1
	if cP == 0 {
		goto V
	}
	aE = Z
W:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	aF = aE
g:
	cS = m.G1
	if cS == 0 {
		goto Z
	}
	I = aF
	J = H
	K = Y
aa:
	cU = m.G1
	if cU == 0 {
		goto ab
	}
ac:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
ae:
	cX = m.G1
	if cX == 0 {
		goto af
	}
	bf = I
ag:
	aa = bf
h:
	c0 = m.G1
	if c0 == 0 {
		goto ah
	}
	ab = aa
	aH = J
ai:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	aP = aH
ak:
	dQ = m.G1
	if dQ == 0 {
		goto al
	}
	bw = ab
	aQ = c
	aR = aP
	aS = K
	aT = e
	aU = s
am:
	dR = m.G1
	if dR == 0 {
		goto an
	}
	ah = bw
ao:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
aq:
	dV = m.G1
	if dV == 0 {
		goto ar
	}
	ai = ah
	aj = aQ
	ak = aR
	al = aS
	am = aT
	an = d
	ao = aU
c:
	dW = m.G1
	if dW == 0 {
		goto as
	}
	aV = ai
at:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	d0 = m.G1
	if d0 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 28
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = bC
	i = bI
	aW = bD
	ap = bF
	aX = bE
	aY = bG
	t = bH
	goto n
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = r
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 28
	m.StepsLeft = b
	return 0
o:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	f = bP
	goto p
q:
	bR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aZ = bR << 2
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = aZ + bS
	Q = base.B2i32(uint32(a0) <= uint32(i))
	v = a0
	aq = aZ
	goto r
s:
	if Q != 0 {
		ai = h
		aj = i
		ak = Q
		al = ap
		am = v
		an = aq
		ao = t
		goto c
	}
	R = i
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if bU != 0 {
		C = R
		goto ay
	}
	a1 = R + 28
	if uint32(a1) < uint32(v) {
		R = a1
		goto ax
	}
	C = 0
ay:
	D = i
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D+16)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	ar = base.B2i32(a2&128 == 0)
	if a2&128 == 0 {
		goto aA
	}
	as = D + 28
	if uint32(as) < uint32(v) {
		D = as
		goto az
	}
	ai = h
	aj = i
	ak = C
	al = ar
	am = v
	an = as
	ao = t
	goto c
aA:
	if C == 0 {
		ai = h
		aj = i
		ak = C
		al = ar
		am = v
		an = D
		ao = t
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	g = C
	S = ar
	y = base.B2i32(bX&128 == 0)
	d = D
	goto t
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(i+44)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	at = b0 & 128
	if at != 0 {
		bw = h
		aQ = at
		aR = g
		aS = S
		aT = y
		aU = t
		goto am
	}
	T = at
	goto v
w:
	a4 = 0
	m.StepsLeft = b - 1
	b2 = Fn11133(m, h, g, a4)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		j = h
		k = T
		l = g
		n = S
		o = y
		p = d
		q = t
		r = a4
		goto a
	}
	z = b2
	goto x
y:
	b5 = *(*int32)(unsafe.Add(a, _consts[99]))
	U = b5
	goto z
A:
	b7 = m.G1
	if b7 == 2 {
		goto aB
	}
	V = U
aC:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto aD
	}
	a5 = 0
aE:
	if base.B2i32(ce == 0)|base.B2i32(a5 == 0) != 0 {
		goto aF
	}
	a6 = V
aG:
	co = m.G1
	if co == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = 1
	cz = m.G1
	if cz == a9 {
		j = U
		k = T
		l = g
		n = z
		o = y
		p = d
		q = t
		r = a9
		goto a
	}
	c = a8
	goto B
aB:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	V = cd
	goto aC
aI:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + a7
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = V
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + a7
	a8 = 0
	goto i
aD:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	a5 = cl
	goto aE
aF:
	m.StepsLeft = b - 1
	cm = Fn5675(m, V, 28, 27867600)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto aI
	}
	a6 = cm
	goto aG
aH:
	a8 = a6
	goto i
C:
	ba = c + 20
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if cB&1 == 0 {
		goto aJ
	}
	au = ba
aK:
	av = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int32)(unsafe.Add(a, uint32(au+12))) = av
	E = av
	e = au
	s = base.B2i32(av == 0)
	goto D
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(ba)))
	au = cC
	goto aK
E:
	if s != 0 {
		goto b
	}
	if E&3 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn5669(m, c, E)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = E
		k = c
		l = g
		n = z
		o = e
		p = d
		q = s
		r = 2
		goto a
	}
	goto b
H:
	bb = 8
	bc = *(*int32)(unsafe.Add(a, uint32(z+bb)))
	*(*int32)(unsafe.Add(a, uint32(e+bb))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	F = bd
	W = base.B2i32(bd == 0)
	goto I
J:
	if W != 0 {
		ay = W
		goto e
	}
	aw = F & 3
	if aw != 0 {
		ay = aw
		goto e
	}
	ax = aw
	goto K
L:
	m.StepsLeft = b - 1
	Fn5669(m, c, F)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = F
		k = c
		l = g
		n = ax
		o = e
		p = d
		q = s
		r = 3
		goto a
	}
	goto M
N:
	az = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = az
	G = az
	X = base.B2i32(az == 0)
	goto O
P:
	if X != 0 {
		Y = X
		goto f
	}
	aA = G & 3
	if aA != 0 {
		Y = aA
		goto f
	}
	aB = aA
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5669(m, c, G)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		j = G
		k = c
		l = g
		n = aB
		o = e
		p = d
		q = s
		r = 4
		goto a
	}
	goto S
T:
	aC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aC
	Z = base.B2i32(aC == 0)
	H = aC
	goto U
V:
	if Z != 0 {
		aF = Z
		goto g
	}
	aD = H & 3
	if aD != 0 {
		aF = aD
		goto g
	}
	aE = aD
	goto W
X:
	m.StepsLeft = b - 1
	Fn5669(m, c, H)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		j = aE
		k = c
		l = H
		n = Y
		o = e
		p = d
		q = s
		r = 5
		goto a
	}
	goto Y
Z:
	cT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	be = *(*int32)(unsafe.Add(a, uint32(cT+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(be+28)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aG
	I = be
	J = aG
	K = base.B2i32(aG == 0)
	goto aa
ab:
	if K != 0 {
		aa = I
		goto h
	}
	if J&3 != 0 {
		aa = I
		goto h
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5669(m, c, J)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		j = I
		k = c
		l = J
		n = K
		o = e
		p = d
		q = s
		r = 6
		goto a
	}
	goto ae
af:
	cY = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+4)))
	bf = cZ
	goto ag
ah:
	bg = e + 24
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+84))))
	c2 = int32(uint32(c1)>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(c2)
	ab = e + 20
	aH = bg
	goto ai
aj:
	ac = 0
	c4 = m.G1
	if c4 == 2 {
		goto aL
	}
	L = d
	bh = ac
	bi = ac
aM:
	dc = m.G1
	if dc == 2 {
		goto aN
	}
	aJ = ac
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	ad = bh
	aK = bi
aQ:
	dm = m.G1
	if dm == 0 {
		goto aR
	}
	A = L
	B = ad
	N = aK
	bj = ac
aS:
	dq = m.G1
	if dq == 0 {
		goto aT
	}
	O = B
	bl = bj
aU:
	dt = m.G1
	if dt == 0 {
		goto aV
	}
	af = A
aW:
	du = m.G1
	bm = 0
	if base.B2i32(du == bm)|base.B2i32(aJ == bm) != 0 {
		goto aX
	}
	aL = O
aY:
	dx = m.G1
	if dx == 0 {
		P = aL
		goto j
	}
	bn = af
	aM = aL
aZ:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aJ == 1) != 0 {
		goto a0
	}
	bp = aM
a1:
	P = bp
j:
	dB = m.G1
	if dB == 0 {
		goto a2
	}
	bq = P
a3:
	aN = bq
a4:
	dD = m.G1
	if dD == 0 {
		goto a5
	}
	br = aN
a6:
	ag = br
d:
	dF = m.G1
	if dF == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dP = m.G1
	if dP == 1 {
		j = ab
		k = c
		l = aH
		n = K
		o = e
		p = d
		q = s
		r = 7
		goto a
	}
	aP = bv
	goto ak
aL:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	da = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	db = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	L = c9
	bh = da
	bi = db
	goto aM
l:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bu
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bs
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = N
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	bv = 0
	goto k
aN:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aJ = di
	goto aO
aP:
	dk = *(*int32)(unsafe.Add(a, uint32(L+16)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	ad = 0
	aK = dl & 128
	goto aQ
aR:
	if aK != 0 {
		ag = ad
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(L+8)))
	dn = base.B2i32(ae == 0)
	if ae == 0 {
		ag = ad
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	A = dp
	B = do
	N = ae
	bj = dn
	goto aS
aT:
	if A != 0 {
		bk = *(*int32)(unsafe.Add(a, uint32(B)))
		O = bk
		bl = base.B2i32(bk == A)
		goto aU
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(B+84))))
	if dr&31 == 0 {
		aN = B
		goto a4
	}
	ds = *(*int32)(unsafe.Add(a, uint32(B+36)))
	P = ds
	goto j
aV:
	if bl != 0 {
		bn = A
		aM = O
		goto aZ
	}
	af = (A - O) >> 2
	goto aW
aX:
	m.StepsLeft = b - 1
	dv = Fn7201(m, N, af)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bs = af
		bt = O
		bu = 0
		goto l
	}
	aL = dv
	goto aY
a0:
	m.StepsLeft = b - 1
	dz = Fn7199(m, N, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dA = m.G1
	if dA == bo {
		bs = bn
		bt = aM
		bu = bo
		goto l
	}
	bp = dz
	goto a1
a2:
	if P != 0 {
		ag = P
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bq = dC
	goto a3
a5:
	dE = *(*int32)(unsafe.Add(a, uint32(aN+36)))
	br = dE
	goto a6
a7:
	bv = ag
	goto k
al:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP
	m.StepsLeft = b
	return c
an:
	dS = *(*int32)(unsafe.Add(a, _consts[81]))
	ah = dS
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5099(m, ah, 25217924, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = ah
		k = aQ
		l = aR
		n = aS
		o = aT
		p = d
		q = aU
		r = 8
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	dX = *(*int32)(unsafe.Add(a, _consts[81]))
	aV = dX
	goto at
au:
	m.StepsLeft = b - 1
	Fn5099(m, aV, 25345616, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		j = aV
		k = aj
		l = ak
		n = al
		o = am
		p = an
		q = ao
		r = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ca, cb, cc, cd, ce, c, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, l, d, f, s, a7, a8, t, u, v, w, x, cq, cr, cs int32
	var ct, cu, cv, cw, n, cx, cy, R, am, cz, cA, cB, S, T, cC, a9 int32
	var an, U, cD, ba, bb, y, bc, o, V, ao, W, ap, cE, cF, p, cG int32
	var bd, cH, cI, i, cJ, aq, cK, be, z, ar, bf, X, Y, bg, as, bh int32
	var cL, A, bi, bj, at, au, cM, bk, bl, bm, bn, Z, bo, bp, bq, br int32
	var bs, bt, cN, g, q, bu, aa, ab, ac, ad, cO, cP, bv, bw, bx, av int32
	var aw, ax, ay, az, aA, ae, cQ, by, cR, aB, aC, aD, aE, aF, aG, r int32
	var cS, cT, cU, bz, bA, cV, bB, bC, bD, bE, aH, aI, aJ, aK, B, C int32
	var bF, cW, bG, D, aL, E, af, cX, F, cY, bH, cZ, c0, c1, ag, c2 int32
	var bI, bJ, bK, ah, c3, aM, aN, aO, bL, bM, bN, aP, aQ, aR, ai, c4 int32
	var aS, bO, aT, aj, c5, aU, aV, bP, bQ, G, bR, bS, bT, c6, bU, c7 int32
	var bV, ak, aW, aX, aY, c8, aZ, al, a0, a1, a2, a3, a4, c9, bW, bX int32
	var bY, bZ, b0, b1, b2, da, b3, db, dc, dd, de, df, dg, dh, b4, di int32
	var dj, dk, dl, dm, dn, do, b5, dp, dq, a5, dr, b6, b7, ds, dt, du int32
	var dv, dw, dx, dy, dz, b8, dA, dB, dC, dD, dE, dF, dG, H, I, J int32
	var K, L, N, O, P, dH, dI, dJ, dK, dL, dM, e, dN, dO, dP int32
	var dQ, j, dR, k, dS, a6, b9, Q int64
	_ = ds
	h = 0
	ca = m.G1
	if ca == 2 {
		goto d
	}
	l = l0
	d = l1
	f = l2
	s = l3
	a7 = h
	a8 = h
	t = h
	u = h
	v = h
	j = 0
	w = h
	x = h
e:
	cq = m.G1
	if cq == 2 {
		goto f
	}
	n = h
g:
	cx = m.G1
	if cx == 0 {
		goto h
	}
	R = a7
	am = a8
i:
	cz = m.G1
	if cz == 0 {
		goto j
	}
	S = R
	T = am
k:
	cC = m.G1
	if cC == 0 {
		goto l
	}
	an = S
	U = T
m:
	cD = m.G1
	if cD == 0 {
		goto n
	}
	ba = U
	bb = v
	y = w
o:
	bc = an
	o = ba
	V = t
	ao = u
	W = bb
	ap = x
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto q
	}
	p = bc
r:
	cG = m.G1
	bd = 0
	if base.B2i32(cG == bd)|base.B2i32(n == bd) != 0 {
		goto s
	}
	i = ao
t:
	cJ = m.G1
	if cJ == 0 {
		goto u
	}
	as = V
	bh = ap
v:
	cL = m.G1
	if cL == 0 {
		goto w
	}
	A = p
	bi = o
	bj = as
	at = W
	au = bh
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	bm = bi
	bn = bj
z:
	Z = A
	bo = bm
	bp = bn
	bq = i
	br = at
	bs = y
	bt = au
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	g = Z
	q = bo
	bu = bp
	aa = bq
	ab = br
	ac = bs
	ad = bt
C:
	cO = m.G1
	if cO != 0 {
		goto D
	}
	cP = base.B2i32(uint32(q) < uint32(int32(uint32(g)>>1)))
	if uint32(q) < uint32(int32(uint32(g)>>1)) {
		aB = g
		aC = q
		aD = cP
		aE = aa
		aF = ab
		aG = ac
		r = ad
		goto E
	}
	bv = base.B2i32(g < 0)
	if g < 0 {
		bW = g
		bX = q
		bY = bv
		bZ = aa
		b0 = ab
		b9 = j
		b1 = ac
		b2 = ad
		goto F
	}
	bw = bv
	bx = g << 1
G:
	av = g
	aw = bw
	ax = aa
	ay = ab
	az = ac
	aA = ad
	ae = bx
H:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(n == 1) != 0 {
		goto I
	}
J:
	aB = av
	aC = ae
	aD = aw
	aE = ax
	aF = ay
	aG = az
	r = aA
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(n == 2) != 0 {
		goto K
	}
	k = j
L:
	cU = m.G1
	if cU != 0 {
		goto M
	}
	bz = d + 16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	cV = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bB = cV - 1
	bC = bB & base.I32_wrap_i64(k)
	bD = bA + bC<<4
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aH = bC
	aI = bD
	aJ = bE
	aK = bA
	B = bB
	C = bz
	bF = base.B2i32(bE == 0)
N:
	cW = m.G1
	bG = 0
	if bF&base.B2i32(cW == bG) == bG {
		goto O
	}
	aP = aH
	aQ = aI
	aR = aJ
	ai = aK
P:
	c4 = m.G1
	if c4 == 0 {
		goto Q
	}
	aS = aP
	bO = aQ
	aT = aR
	aj = ai
R:
	c5 = m.G1
	if c5 == 0 {
		goto S
	}
	bP = aS
	bQ = bO
T:
	G = bP
	bR = bQ
	bS = aT
	bT = aj
U:
	c6 = m.G1
	if c6 == 0 {
		goto V
	}
	ak = G
	aW = bR
	aX = bS
	aY = bT
W:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
Y:
	aZ = ak
	al = aW
	a0 = aX
	a1 = aY
	a2 = B
	a6 = k
	a3 = C
	a4 = r
b:
	c9 = m.G1
	if c9 == 0 {
		goto Z
	}
	bW = aZ
	bX = al
	bY = a0
	bZ = a1
	b0 = a2
	b9 = a6
	b1 = a3
	b2 = a4
F:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(n == 4) != 0 {
		goto aa
	}
ab:
	dG = m.G1
	if dG == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 52
	ce = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	co = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = cf
	d = cp
	f = cg
	s = ch
	a7 = cj
	a8 = ci
	t = ck
	u = cl
	v = cm
	j = dQ
	w = cn
	x = co
	goto e
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = P
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = Q
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 52
	m.StepsLeft = b
	return 0
f:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	n = cw
	goto g
h:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	R = cy - 52
	am = 0
	goto i
j:
	switch R {
	case 0, 3, 17, 31, 56, 72, 74, 85, 86, 87, 90, 92, 93:
	default:
		aZ = R
		al = am
		a0 = t
		a1 = u
		a2 = v
		a6 = j
		a3 = w
		a4 = x
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	cB = *(*int32)(unsafe.Add(a, uint32(d+24)))
	S = cB
	T = cA
	goto k
l:
	if S != 0 {
		g = S
		q = T
		bu = t
		aa = u
		ab = v
		ac = w
		ad = x
		goto C
	}
	a9 = 0
	an = a9
	U = base.B2i32(T == a9)
	goto m
n:
	if U != 0 {
		Z = an
		bo = U
		bp = t
		bq = u
		br = v
		bs = w
		bt = x
		goto A
	}
	ba = d
	bb = 0
	y = d + 20
	goto o
q:
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	p = cF
	goto r
s:
	m.StepsLeft = b - 1
	cH = Fn12311(m, l, p, f)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		H = p
		I = o
		J = V
		K = ao
		L = W
		Q = j
		N = y
		O = ap
		P = 0
		goto a
	}
	i = cH
	goto t
u:
	if i != 0 {
		goto ad
	}
	aq = V
ae:
	cK = base.B2i32(s == 0)
	if s == 0 {
		z = aq
		ar = cK
		goto c
	}
	be = base.B2i32(i == 0)
	if i == 0 {
		z = aq
		ar = be
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	z = p
	ar = be
c:
	if i == 0 {
		goto af
	}
	as = z
	bh = ar
	goto v
ad:
	aq = p
	goto ae
af:
	bf = o + 4
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = W + 1
	bg = base.B2i32(uint32(X) <= uint32(Y))
	if uint32(X) <= uint32(Y) {
		A = X
		bi = bf
		bj = z
		at = Y
		au = bg
		goto x
	}
	bc = X
	o = bf
	V = z
	ao = i
	W = Y
	ap = bg
	goto p
w:
	m.StepsLeft = b
	return as
y:
	bk = 16
	bl = base.B2i32(3 < uint32(A))
	if 3 < uint32(A) {
		av = A
		aw = bl
		ax = i
		ay = at
		az = y
		aA = au
		ae = bk
		goto H
	}
	bm = bk
	bn = bl
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(d+Z<<2))) = f
	m.StepsLeft = b
	return 0
D:
	bw = bu
	bx = q
	goto G
I:
	m.StepsLeft = b - 1
	Fn12312(m, l, d, ae)
	a = m.M
	b = m.StepsLeft
	by = 1
	cR = m.G1
	if cR == by {
		H = av
		I = ae
		J = aw
		K = ax
		L = ay
		Q = j
		N = az
		O = aA
		P = by
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	dR = Fn12313(m, l, f)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		H = aB
		I = aC
		J = aD
		K = aE
		L = aF
		Q = j
		N = aG
		O = r
		P = 2
		goto a
	}
	k = dR
	goto L
M:
	aH = aB
	aI = aC
	aJ = aD
	aK = aE
	B = aF
	C = aG
	bF = r
	goto N
O:
	D = aH
	aL = aI
	E = aJ
	af = aK
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = m.G1
	if cX == 0 {
		goto ah
	}
	F = aL
ai:
	cY = m.G1
	if F != 0 {
		goto aj
	}
	bH = 1
ak:
	if bH != 0 {
		goto al
	}
	bK = F
	ah = af
am:
	c3 = m.G1
	if c3 == 0 {
		goto an
	}
	bL = D
	bM = bK
	bN = E
ao:
	aP = bL
	aQ = bM
	aR = bN
	ai = ah
	goto P
ah:
	dS = *(*int64)(unsafe.Add(a, uint32(aL+8)))
	F = base.B2i32(dS != k)
	goto ai
aj:
	bH = cY
	goto ak
al:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(n == 3) != 0 {
		goto ap
	}
	ag = F
aq:
	c2 = m.G1
	if c2 == 0 {
		goto ar
	}
	bJ = af
as:
	bK = ag
	ah = bJ
	goto am
ap:
	m.StepsLeft = b - 1
	c0 = Fn12311(m, l, E, f)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		H = D
		I = F
		J = E
		K = af
		L = B
		Q = k
		N = C
		O = r
		P = 3
		goto a
	}
	ag = c0
	goto aq
ar:
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	if ag != 0 {
		aS = D
		bO = ag
		aT = E
		aj = bI
		goto R
	}
	bJ = bI
	goto as
an:
	aM = B & (D + 1)
	aN = ah + aM<<4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != 0 {
		D = aM
		aL = aN
		E = aO
		af = ah
		goto ag
	}
	bL = aM
	bM = aN
	bN = aO
	goto ao
Q:
	G = ai + aP<<4
	bR = aQ
	bS = aR
	bT = ai
	goto U
S:
	aU = aj + aS<<4
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV != 0 {
		ak = aU
		aW = aV
		aX = aT
		aY = aj
		goto W
	}
	bP = aU
	bQ = aV
	goto T
V:
	bU = d + 20
	c7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = c7 + 1
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bV
	m.StepsLeft = b
	return bV
X:
	if s == 0 {
		aZ = ak
		al = aW
		a0 = aX
		a1 = aY
		a2 = B
		a6 = k
		a3 = C
		a4 = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f
	goto Y
Z:
	m.StepsLeft = b
	return al
aa:
	b3 = 0
	db = m.G1
	if db == 2 {
		goto at
	}
	b4 = b3
au:
	di = m.G1
	if di == 2 {
		goto av
	}
	b5 = b3
aw:
	dp = m.G1
	if dp == 0 {
		goto ax
	}
	a5 = b4
ay:
	dr = m.G1
	b6 = 0
	if base.B2i32(dr == b6)|base.B2i32(b5 == b6) != 0 {
		goto az
	}
aA:
	du = m.G1
	if du == 0 {
		goto aB
	}
aC:
	dF = m.G1
	if dF == 1 {
		H = bW
		I = bX
		J = bY
		K = bZ
		L = b0
		Q = b9
		N = b1
		O = b2
		P = 4
		goto a
	}
	goto ab
at:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	b4 = dh
	goto au
aD:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	b8 = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + b8
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = a5
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + b8
	goto aC
av:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	b5 = do
	goto aw
ax:
	dq = *(*int32)(unsafe.Add(a, _consts[73]))
	a5 = dq
	goto ay
az:
	b7 = 1
	m.StepsLeft = b - 1
	ds = Fn12712(m, 25394043, 33, b7, a5)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == b7 {
		goto aD
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dQ, dR, dS, dT, dU, u, dV, dW, dX, dY, dZ, d0, d1, d2, X int32
	var H, e, p, b3, b4, b5, b6, d3, d4, d5, d6, d7, d8, d9, c, ea int32
	var eb, I, B, aP, ec, aQ, ed, C, x, ee, b7, aR, ef, eg, eh, ei int32
	var ej, b8, ek, el, aS, aT, em, en, eo, ep, eq, er, es, aU, et, b9 int32
	var eu, ev, J, ew, ex, ey, ca, ez, cb, eA, cc, cd, eB, eC, eD, eE int32
	var eF, eG, ce, eH, eI, eJ, cf, eK, K, eL, eM, Y, Z, eN, cg, eO int32
	var eP, eQ, eR, eS, aa, eT, eU, eV, eW, aV, ab, ac, ch, eX, eY, eZ int32
	var e0, e1, e2, e3, aW, e4, e5, ci, L, e6, cj, e7, e8, aX, e9, aY int32
	var fa, aZ, fb, fc, ck, fd, cl, cm, fe, ff, fg, fh, fi, fj, ad, fk int32
	var fl, fm, cn, co, fn, a0, fo, y, r, a1, fp, fq, fr, f, fs, ft int32
	var N, cp, fu, a2, fv, fw, fx, fy, fz, cq, fA, fB, a3, cr, fC, a4 int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, cs, fL, fM, a5, fN, ct, fO, fP int32
	var a6, fQ, fR, fS, fT, fU, fV, cu, fW, fX, fY, cv, fZ, a7, f0, a8 int32
	var f1, f2, f3, ae, f4, cw, f5, f6, f7, f8, f9, cx, ga, gb, af, cy int32
	var gc, a9, gd, ge, gf, gg, gh, gi, gj, gk, cz, gl, gm, ba, gn, cA int32
	var cB, cC, gp, gq, cD, gr, gs, gt, gu, gv, gw, cE, gx, gy, gz, cF int32
	var gA, cG, cH, ag, gB, gC, gD, ah, q, gE, cI, gF, gG, gH, gI, gJ int32
	var ai, gK, gL, gM, gN, aj, bb, bc, cJ, gO, gP, gQ, gR, gS, gT, gU int32
	var cK, gV, gW, bd, gX, cL, gY, gZ, cM, g0, g1, g2, g3, g4, g5, g6 int32
	var ak, g7, g8, g9, cN, ha, v, hb, hc, hd, z, d, he, hf, al, hg int32
	var cO, hh, hi, hj, hk, hl, be, hm, hn, ho, bf, bg, cP, hp, hq, hr int32
	var hs, ht, hu, hv, bh, hw, hx, O, hy, am, an, hz, cQ, hA, hB, cR int32
	var hC, ao, hD, bi, hE, hF, cS, hG, cT, cU, hH, hI, hJ, hK, hL, hM int32
	var bj, hN, hO, hP, cV, hQ, A, hR, hS, cW, hT, hU, ap, P, D, hV int32
	var cX, hW, hX, hY, hZ, h0, aq, h1, h2, h3, h4, ar, bk, bl, cY, h5 int32
	var h6, h7, h8, h9, ia, ib, cZ, ic, id, bm, ie, c0, ig, ih, c1, ii int32
	var ij, ik, il, im, in, io, as, ip, iq, ir, c2, is, Q, it, iu, iv int32
	var at, iw, ix, iy, iz, iA, iB, bn, iC, iD, iE, au, bo, av, iF, iG int32
	var iH, iI, iJ, iK, iL, bp, iM, c3, iN, iO, iP, c4, iQ, iR, c5, iS int32
	var iT, iU, iV, iW, iX, bq, iY, iZ, i0, c6, i1, c7, i2, aw, c8, br int32
	var bs, i3, i4, ax, i5, c9, i6, i7, i8, i9, ja, bt, jb, jc, jd, bu int32
	var bv, da, je, jf, jg, jh, ji, jj, jk, bw, jl, jm, R, jn, ay, az int32
	var jo, db, jp, jq, dc, jr, aA, js, bx, jt, ju, dd, jv, de, df, jw int32
	var jx, jy, jz, jA, jB, by, jC, jD, jE, dg, jF, bz, jG, S, dh, T int32
	var bA, jH, jI, E, jJ, di, jK, jL, jM, jN, jO, bB, jP, jQ, jR, bC int32
	var bD, dj, jS, jT, jU, jV, jW, jX, jY, bE, jZ, j0, U, j1, aB, aC int32
	var j2, dk, j3, j4, dl, j5, aD, j6, bF, j7, j8, dm, j9, dn, do, ka int32
	var kb, kc, kd, ke, kf, bG, kg, kh, ki, dp, kj, F, kk, kl, km, aE int32
	var kn, dq, ko, kp, kq, kr, ks, bH, kt, ku, kv, aF, bI, aG, kw, kx int32
	var ky, kz, kA, kB, kC, bJ, kD, dr, kE, kF, kG, ds, kH, kI, dt, kJ int32
	var kK, kL, kM, kN, kO, bK, kP, kQ, kR, du, kS, dv, kT, aH, dw, bL int32
	var bM, kU, kV, aI, kW, dx, kX, kY, kZ, k0, k1, bN, k2, k3, k4, bO int32
	var bP, dy, k5, k6, k7, k8, k9, la, lb, bQ, lc, ld, V, le, aJ, aK int32
	var lf, dz, lg, lh, dA, li, aL, lj, bR, lk, ll, dB, lm, dC, dD, ln int32
	var lo, lp, lq, lr, ls, bS, lt, lu, lv, dE, lw, bT, lx, bU, dF, dG int32
	var bV, ly, lz, bW, lA, dH, lB, lC, lD, lE, lF, bX, lG, lH, lI, bY int32
	var bZ, dI, lJ, lK, lL, lM, lN, lO, lP, b0, lQ, lR, W, lS, aM, aN int32
	var lT, dJ, lU, lV, dK, lW, aO, lX, b1, lY, lZ, dL, l4, dM, dN, l5 int32
	var l6, l7, l8, l9, ma, b2, mb, mc, md, dO, me, dP, s, t, mf, g int32
	var h, i, j, k, l, n, o, mg, mh, mi, mj, mk, ml, w, mm, mn int32
	var mo int32
	_, _ = iP, kG
	G = 0
	dQ = m.G1
	if dQ == 2 {
		goto z
	}
	X = l0
	H = l1
	e = l2
	p = l3
	b3 = G
	b4 = G
	b5 = G
	b6 = G
A:
	d3 = m.G1
	if d3 == 2 {
		goto B
	}
	c = G
C:
	ea = m.G1
	if ea == 0 {
		goto D
	}
	I = b3
	B = b4
	aP = b5
E:
	ec = m.G1
	if ec == 0 {
		goto F
	}
	C = aP
	x = b6
G:
	ee = m.G1
	b7 = 0
	if base.B2i32(ee == b7)|base.B2i32(c == b7) != 0 {
		goto H
	}
	K = I
I:
	eL = m.G1
	if eL == 0 {
		goto J
	}
	Y = H
	Z = B
K:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
	a0 = K
M:
	fo = m.G1
	if fo == 0 {
		s = a0
		t = Z
		goto b
	}
	y = Y
	r = a0
	a1 = Z
N:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(c == 2) != 0 {
		goto O
	}
	f = C
P:
	fs = m.G1
	ft = m.G1
	if ft != 0 {
		goto Q
	}
	N = base.B2i32(f != 2)
R:
	if N != 0 {
		goto S
	}
	cp = 1
T:
	if cp != 0 {
		goto U
	}
	a8 = N
V:
	f1 = m.G1
	if f1 == 0 {
		goto W
	}
	ae = y
X:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 4) != 0 {
		goto Y
	}
	cG = a8
Z:
	cH = ae
	ag = cG
aa:
	gB = m.G1
	if gB == 0 {
		goto ab
	}
	ah = cH
	q = x
ac:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(c == 5) != 0 {
		goto ad
	}
	v = ah
ae:
	hb = m.G1
	if hb == 0 {
		goto af
	}
	z = r
	d = ag
ag:
	he = m.G1
	if he == 0 {
		goto ah
	}
	al = z
ai:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(c == 6) != 0 {
		goto aj
	}
	A = al
ak:
	hR = m.G1
	if hR == 0 {
		goto al
	}
	ap = v
	P = e
	D = p
am:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(c == 7) != 0 {
		goto an
	}
	Q = ap
ao:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(c == 8) != 0 {
		goto ap
	}
	at = P
aq:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(c == 9) != 0 {
		goto ar
	}
	c7 = Q
as:
	i2 = m.G1
	if i2 == 0 {
		s = A
		t = d
		goto b
	}
	aw = c7
	c8 = at
	br = D
	bs = A
at:
	i3 = m.G1
	if i3 == 0 {
		goto au
	}
	ax = c8
av:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(c == 10) != 0 {
		goto aw
	}
	bz = bs
ax:
	jG = m.G1
	if jG == 0 {
		s = bz
		t = d
		goto b
	}
	S = aw
	dh = ax
	T = br
	bA = bz
ay:
	jH = m.G1
	if jH == 0 {
		goto az
	}
	E = dh
aA:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(c == 11) != 0 {
		goto aB
	}
	F = bA
aC:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(c == 12) != 0 {
		goto aD
	}
	aE = S
aE:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(c == 13) != 0 {
		goto aF
	}
	dv = aE
aG:
	kT = m.G1
	if kT == 0 {
		s = F
		t = d
		goto b
	}
	aH = dv
	dw = E
	bL = T
	bM = F
aH:
	kU = m.G1
	if kU == 0 {
		goto aI
	}
	aI = dw
aJ:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(c == 14) != 0 {
		goto aK
	}
	bT = bM
aL:
	lx = m.G1
	if lx == 0 {
		s = bT
		t = d
		goto b
	}
	bU = aH
	dF = aI
	dG = bL
	bV = bT
aM:
	ly = m.G1
	if ly == 0 {
		goto aN
	}
	bW = dF
aO:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(c == 15) != 0 {
		goto aP
	}
	dP = bV
aQ:
	s = dP
	t = d
b:
	mf = m.G1
	if mf == 0 {
		goto aR
	}
aS:
	m.StepsLeft = b
	return
z:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 32
	dU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	dW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	X = dV
	H = d2
	e = dW
	p = dX
	b3 = dY
	b4 = dZ
	b5 = d0
	b6 = d1
	goto A
a:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = o
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 32
	m.StepsLeft = b
	return
B:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	c = d9
	goto C
D:
	eb = *(*int32)(unsafe.Add(a, uint32(H+276)))
	I = 2
	B = 0
	aP = base.B2i32(eb == 0)
	goto E
F:
	if aP != 0 {
		s = I
		t = B
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+46))))
	ed = base.B2i32(aQ == 0)
	if aQ == 0 {
		s = I
		t = B
		goto b
	}
	C = aQ
	x = ed
	goto G
H:
	aR = 0
	ef = m.G1
	if ef == 2 {
		goto aT
	}
	aS = aR
	aT = aR
aU:
	em = m.G1
	if em == 2 {
		goto aV
	}
	aU = aR
aW:
	et = m.G1
	b9 = 0
	if base.B2i32(et == b9)|base.B2i32(aU == b9) != 0 {
		goto aX
	}
	J = aS
aY:
	ew = m.G1
	if ew == 0 {
		goto aZ
	}
a0:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aU == 1) != 0 {
		goto a1
	}
	cb = aT
a2:
	eA = m.G1
	if eA == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eK = m.G1
	if eK == 1 {
		g = H
		h = e
		i = p
		j = I
		k = B
		l = C
		n = x
		o = 0
		goto a
	}
	K = cf
	goto I
aT:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(b8)))
	el = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aS = ek
	aT = el
	goto aU
d:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cd
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cc
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aT
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 8
	cf = 0
	goto c
aV:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	aU = es
	goto aW
aX:
	m.StepsLeft = b - 1
	eu = Fn5838(m, 12)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		cc = aS
		cd = 0
		goto d
	}
	J = eu
	goto aY
aZ:
	*(*int64)(unsafe.Add(a, uint32(J))) = 4398046511104
	goto a0
a1:
	m.StepsLeft = b - 1
	ey = Fn5838(m, 1024)
	a = m.M
	b = m.StepsLeft
	ca = 1
	ez = m.G1
	if ez == ca {
		cc = J
		cd = ca
		goto d
	}
	cb = ey
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cb
	cf = J
	goto c
J:
	if K != 0 {
		y = H
		r = K
		a1 = B
		goto N
	}
	eM = *(*int32)(unsafe.Add(a, _consts[100]))
	Y = eM
	Z = 1
	goto K
L:
	cg = 0
	eO = m.G1
	if eO == 2 {
		goto a4
	}
	aV = Y
	ab = 25167870
	ac = 25
	ch = cg
a5:
	eX = m.G1
	if eX == 2 {
		goto a6
	}
	aW = cg
a7:
	e4 = m.G1
	if e4 == 0 {
		goto a8
	}
	L = ch
a9:
	e6 = m.G1
	cj = 0
	if base.B2i32(e6 == cj)|base.B2i32(aW == cj) != 0 {
		goto ba
	}
	aX = ab
bb:
	e9 = m.G1
	if e9 == 0 {
		goto bc
	}
	aY = aX
bd:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aW == 1) != 0 {
		goto be
	}
	ck = ac
bf:
	fd = m.G1
	if fd == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	co = 1
	fn = m.G1
	if fn == co {
		g = Y
		h = e
		i = p
		j = K
		k = Z
		l = C
		n = x
		o = co
		goto a
	}
	a0 = cn
	goto M
a4:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aa)))
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aV = eT
	ab = eW
	ac = eU
	ch = eV
	goto a5
f:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cm
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = L
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	cn = 0
	goto e
a6:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aW = e3
	goto a7
a8:
	e5 = m.G0
	ci = e5 - 16
	m.G0 = ci
	L = ci
	goto a9
ba:
	m.StepsLeft = b - 1
	e7 = Fn9576(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		cl = ab
		cm = 0
		goto f
	}
	aX = e7
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aX
	aY = L + 12
	goto bd
be:
	aZ = 1
	m.StepsLeft = b - 1
	fb = Fn7690(m, aZ, aY, aV)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == aZ {
		cl = aY
		cm = aZ
		goto f
	}
	ck = fb
	goto bf
bg:
	m.G0 = L + 16
	cn = ck
	goto e
O:
	m.StepsLeft = b - 1
	fq = Fn11733(m, y, r, C)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		g = y
		h = e
		i = p
		j = r
		k = a1
		l = C
		n = x
		o = 2
		goto a
	}
	f = fq
	goto P
Q:
	N = a1
	goto R
S:
	cp = fs
	goto T
U:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(c == 3) != 0 {
		goto bh
	}
	a7 = N
bi:
	f0 = m.G1
	if f0 == 0 {
		cH = y
		ag = a7
		goto aa
	}
	a8 = a7
	goto V
bh:
	a2 = 0
	fv = m.G1
	if fv == 2 {
		goto bj
	}
	a3 = a2
	cr = a2
bk:
	fC = m.G1
	if fC != 0 {
		goto bl
	}
	a4 = 0
bm:
	fD = m.G1
	fE = m.G1
	if fE == 2 {
		goto bn
	}
	cs = a2
bo:
	if base.B2i32(fD == 0)|base.B2i32(cs == 0) != 0 {
		goto bp
	}
	a5 = a3
bq:
	fN = m.G1
	if fN == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fZ = m.G1
	if fZ == 1 {
		g = y
		h = e
		i = p
		j = r
		k = N
		l = f
		n = x
		o = 3
		goto a
	}
	a7 = cv
	goto bi
bj:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 8
	fz = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cq)))
	fB = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	a3 = fB
	cr = fA
	goto bk
bs:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = a4
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = a3
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 8
	cv = 0
	goto g
bl:
	a4 = cr
	goto bm
bn:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cs = fK
	goto bo
bp:
	m.StepsLeft = b - 1
	fL = Fn4678(m)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bs
	}
	a5 = fL
	goto bq
br:
	if a5 < 0 {
		a6 = a4
		goto h
	}
	ct = a5 & 16777215
	fO = *(*int32)(unsafe.Add(a, _consts[66]))
	if fO <= ct {
		a6 = 0
		goto h
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ct<<4)+uint32(_consts[67])))
	a6 = fP
h:
	cv = a6
	goto g
W:
	f2 = *(*int32)(unsafe.Add(a, uint32(y+336)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	ae = f3
	goto X
Y:
	cw = 0
	f5 = m.G1
	if f5 == 2 {
		goto bt
	}
	af = ae
	cy = cw
bu:
	gc = m.G1
	if gc != 0 {
		goto bv
	}
	a9 = 0
bw:
	gd = m.G1
	ge = m.G1
	if ge == 2 {
		goto bx
	}
	cz = cw
by:
	if base.B2i32(gd == 0)|base.B2i32(cz == 0) != 0 {
		goto bz
	}
	ba = af
bA:
	gn = m.G1
	if gn == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gA = m.G1
	if gA == 1 {
		g = ae
		h = e
		i = p
		j = r
		k = a8
		l = f
		n = x
		o = 4
		goto a
	}
	cG = cF
	goto Z
bC:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = af
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = a9
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 8
	cF = 0
	goto i
bt:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 8
	f9 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(cx)))
	gb = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	af = ga
	cy = gb
	goto bu
bv:
	a9 = cy
	goto bw
bx:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cz = gk
	goto by
bz:
	m.StepsLeft = b - 1
	gl = Fn4624(m, af)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bC
	}
	ba = gl
	goto bA
bB:
	cA = 0
	if cA < ba {
		goto bD
	}
	cB = cA
bE:
	cC = cB & 16777215
	gp = *(*int32)(unsafe.Add(a, _consts[66]))
	if cC < gp {
		goto bF
	}
	cD = a9
bG:
	cF = cD
	goto i
bD:
	cB = ba
	goto bE
bF:
	gq = *(*int32)(unsafe.Add(a, uint32(cC<<4)+uint32(_consts[67])))
	cD = gq
	goto bG
ab:
	gC = *(*int32)(unsafe.Add(a, uint32(r+8)))
	gD = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = gC
	q = gD
	goto ac
ad:
	cI = 0
	gF = m.G1
	if gF == 2 {
		goto bH
	}
	aj = ah
	bb = q
	bc = ag
	cJ = cI
bI:
	gO = m.G1
	if gO == 2 {
		goto bJ
	}
	cK = cI
bK:
	gV = m.G1
	if gV == 0 {
		goto bL
	}
	bd = cJ
bM:
	gX = m.G1
	cL = 0
	if base.B2i32(gX == cL)|base.B2i32(cK == cL) != 0 {
		goto bN
	}
	cM = aj
bO:
	g0 = m.G1
	if g0 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ha = m.G1
	if ha == 1 {
		g = ah
		h = e
		i = p
		j = r
		k = ag
		l = f
		n = q
		o = 5
		goto a
	}
	v = cN
	goto ae
bH:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 16
	gJ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(ai)))
	gL = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = gK
	bb = gL
	bc = gM
	cJ = gN
	goto bI
bQ:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bd
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 16
	cN = 0
	goto j
bJ:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cK = gU
	goto bK
bL:
	gW = *(*int32)(unsafe.Add(a, _consts[22]))
	bd = gW
	goto bM
bN:
	m.StepsLeft = b - 1
	gY = Fn9554(m, bd, aj, bb, bc)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto bQ
	}
	cM = gY
	goto bO
bP:
	cN = cM
	goto j
af:
	hc = *(*int32)(unsafe.Add(a, uint32(r+8)))
	hd = *(*int32)(unsafe.Add(a, uint32(r+4)))
	m.StepsLeft = b - 1
	Fn5863(m, hc, hd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, r, 12)
	a = m.M
	b = m.StepsLeft
	z = 2
	d = 1
	goto ag
ah:
	switch f {
	case 0:
	case 1:
		aw = v
		c8 = e
		br = p
		bs = z
		goto at
	case 2:
		S = v
		dh = e
		T = p
		bA = z
		goto ay
	case 3:
		aH = v
		dw = e
		bL = p
		bM = z
		goto aH
	case 4:
		bU = v
		dF = e
		dG = p
		bV = z
		goto aM
	default:
		s = z
		t = d
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, _consts[101]))
	al = hf
	goto ai
aj:
	cO = 0
	hh = m.G1
	if hh == 2 {
		goto bR
	}
	bf = al
	bg = v
	cP = cO
bS:
	hp = m.G1
	if hp == 2 {
		goto bT
	}
	bh = cO
bU:
	hw = m.G1
	if hw == 0 {
		goto bV
	}
	am = bg
	an = cP
bW:
	hz = m.G1
	cQ = 0
	if base.B2i32(hz == cQ)|base.B2i32(bh == cQ) != 0 {
		goto bX
	}
	cR = am
bY:
	hC = m.G1
	if hC != 0 {
		goto bZ
	}
	ao = an + 8
b0:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(bh == 1) != 0 {
		goto b1
	}
	cS = ao
b2:
	hG = m.G1
	if hG == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hQ = m.G1
	if hQ == 1 {
		g = v
		h = e
		i = p
		j = al
		k = d
		l = f
		n = q
		o = 6
		goto a
	}
	A = cV
	goto ak
bR:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 12
	hl = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(be)))
	hn = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bf = hm
	bg = ho
	cP = hn
	goto bS
l:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = cU
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = an
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 12
	cV = 0
	goto k
bT:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	bh = hv
	goto bU
bV:
	hx = m.G0
	O = hx - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bg
	m.StepsLeft = b - 1
	hy = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = hy
	am = O + 8
	an = O
	goto bW
bX:
	m.StepsLeft = b - 1
	hA = Fn9649(m, am)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		cT = am
		cU = 0
		goto l
	}
	cR = hA
	goto bY
bZ:
	ao = cR
	goto b0
b1:
	bi = 1
	m.StepsLeft = b - 1
	hE = Fn7690(m, bi, ao, bf)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == bi {
		cT = ao
		cU = bi
		goto l
	}
	cS = hE
	goto b2
b3:
	m.G0 = an + 16
	cV = cS
	goto k
al:
	if p == 0 {
		goto b4
	}
	cW = p
b5:
	hT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	hU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ap = hT
	P = hU
	D = cW
	goto am
b4:
	hS = *(*int32)(unsafe.Add(a, _consts[33]))
	cW = hS
	goto b5
an:
	cX = 0
	hW = m.G1
	if hW == 2 {
		goto b6
	}
	ar = ap
	bk = P
	bl = D
	cY = cX
b7:
	h5 = m.G1
	if h5 == 2 {
		goto b8
	}
	cZ = cX
b9:
	ic = m.G1
	if ic == 0 {
		goto ca
	}
	bm = cY
cb:
	ie = m.G1
	c0 = 0
	if base.B2i32(ie == c0)|base.B2i32(cZ == c0) != 0 {
		goto cc
	}
	c1 = ar
cd:
	ii = m.G1
	if ii == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	is = m.G1
	if is == 1 {
		g = ap
		h = P
		i = D
		j = A
		k = d
		l = f
		n = q
		o = 7
		goto a
	}
	Q = c2
	goto ao
b6:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 16
	h0 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	h2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = h1
	bk = h2
	bl = h3
	cY = h4
	goto b7
cf:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bm
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 16
	c2 = 0
	goto m
b8:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	cZ = ib
	goto b9
ca:
	id = *(*int32)(unsafe.Add(a, _consts[22]))
	bm = id
	goto cb
cc:
	m.StepsLeft = b - 1
	ig = Fn9554(m, bm, ar, bk, bl)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		goto cf
	}
	c1 = ig
	goto cd
ce:
	c2 = c1
	goto m
ap:
	m.StepsLeft = b - 1
	iu = Fn10027(m, 25246974, 5)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		g = Q
		h = P
		i = D
		j = A
		k = d
		l = f
		n = q
		o = 8
		goto a
	}
	at = iu
	goto aq
ar:
	ix = m.G1
	if ix == 2 {
		goto cg
	}
	au = A
	bo = at
	av = Q
ch:
	iF = m.G1
	if iF == 2 {
		goto ci
	}
	bp = 0
cj:
	iM = m.G1
	c3 = 0
	if base.B2i32(iM == c3)|base.B2i32(bp == c3) != 0 {
		goto ck
	}
cl:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(bp == 1) != 0 {
		goto cm
	}
cn:
	iR = m.G1
	if iR == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i1 = m.G1
	if i1 == 1 {
		g = Q
		h = at
		i = D
		j = A
		k = d
		l = f
		n = q
		o = 9
		goto a
	}
	c7 = c6
	goto as
cg:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 12
	iB = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(bn)))
	iD = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	au = iC
	bo = iD
	av = iE
	goto ch
o:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = c5
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = au
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = av
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 12
	c6 = 0
	goto n
ci:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	bp = iL
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn10739(m, au)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		c5 = 0
		goto o
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	iP = Fn10743(m, au, bo, av)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	iQ = m.G1
	if iQ == c4 {
		c5 = c4
		goto o
	}
	goto cn
co:
	c6 = av
	goto n
au:
	i4 = *(*int32)(unsafe.Add(a, _consts[23]))
	ax = i4
	goto av
aw:
	c9 = 0
	i6 = m.G1
	if i6 == 2 {
		goto cp
	}
	bu = ax
	bv = aw
	da = c9
cq:
	je = m.G1
	if je == 2 {
		goto cr
	}
	bw = c9
cs:
	jl = m.G1
	if jl == 0 {
		goto ct
	}
	ay = bv
	az = da
cu:
	jo = m.G1
	db = 0
	if base.B2i32(jo == db)|base.B2i32(bw == db) != 0 {
		goto cv
	}
	dc = ay
cw:
	jr = m.G1
	if jr != 0 {
		goto cx
	}
	aA = az + 8
cy:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(bw == 1) != 0 {
		goto cz
	}
	dd = aA
cA:
	jv = m.G1
	if jv == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jF = m.G1
	if jF == 1 {
		g = aw
		h = ax
		i = br
		j = bs
		k = d
		l = f
		n = q
		o = 10
		goto a
	}
	bz = dg
	goto ax
cp:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 12
	ja = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(bt)))
	jc = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = jb
	bv = jd
	da = jc
	goto cq
q:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = df
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	jB = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bu
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = az
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 12
	dg = 0
	goto p
cr:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	bw = jk
	goto cs
ct:
	jm = m.G0
	R = jm - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bv
	m.StepsLeft = b - 1
	jn = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = jn
	ay = R + 8
	az = R
	goto cu
cv:
	m.StepsLeft = b - 1
	jp = Fn9649(m, ay)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		de = ay
		df = 0
		goto q
	}
	dc = jp
	goto cw
cx:
	aA = dc
	goto cy
cz:
	bx = 1
	m.StepsLeft = b - 1
	jt = Fn7690(m, bx, aA, bu)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == bx {
		de = aA
		df = bx
		goto q
	}
	dd = jt
	goto cA
cB:
	m.G0 = az + 16
	dg = dd
	goto p
az:
	jI = *(*int32)(unsafe.Add(a, _consts[102]))
	E = jI
	goto aA
aB:
	di = 0
	jK = m.G1
	if jK == 2 {
		goto cC
	}
	bC = E
	bD = S
	dj = di
cD:
	jS = m.G1
	if jS == 2 {
		goto cE
	}
	bE = di
cF:
	jZ = m.G1
	if jZ == 0 {
		goto cG
	}
	aB = bD
	aC = dj
cH:
	j2 = m.G1
	dk = 0
	if base.B2i32(j2 == dk)|base.B2i32(bE == dk) != 0 {
		goto cI
	}
	dl = aB
cJ:
	j5 = m.G1
	if j5 != 0 {
		goto cK
	}
	aD = aC + 8
cL:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(bE == 1) != 0 {
		goto cM
	}
	dm = aD
cN:
	j9 = m.G1
	if j9 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kj = m.G1
	if kj == 1 {
		g = S
		h = E
		i = T
		j = bA
		k = d
		l = f
		n = q
		o = 11
		goto a
	}
	F = dp
	goto aC
cC:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 12
	jO = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(bB)))
	jQ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = jP
	bD = jR
	dj = jQ
	goto cD
s:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = do
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bC
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aC
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 12
	dp = 0
	goto r
cE:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	bE = jY
	goto cF
cG:
	j0 = m.G0
	U = j0 - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bD
	m.StepsLeft = b - 1
	j1 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = j1
	aB = U + 8
	aC = U
	goto cH
cI:
	m.StepsLeft = b - 1
	j3 = Fn9649(m, aB)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		dn = aB
		do = 0
		goto s
	}
	dl = j3
	goto cJ
cK:
	aD = dl
	goto cL
cM:
	bF = 1
	m.StepsLeft = b - 1
	j7 = Fn7690(m, bF, aD, bC)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == bF {
		dn = aD
		do = bF
		goto s
	}
	dm = j7
	goto cN
cO:
	m.G0 = aC + 16
	dp = dm
	goto r
aD:
	m.StepsLeft = b - 1
	kl = Fn10027(m, 25246974, 5)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		g = S
		h = E
		i = T
		j = F
		k = d
		l = f
		n = q
		o = 12
		goto a
	}
	aE = kl
	goto aE
aF:
	dq = 2
	ko = m.G1
	if ko == dq {
		goto cP
	}
	aF = F
	bI = aE
	aG = dq
cQ:
	kw = m.G1
	if kw == 2 {
		goto cR
	}
	bJ = 0
cS:
	kD = m.G1
	dr = 0
	if base.B2i32(kD == dr)|base.B2i32(bJ == dr) != 0 {
		goto cT
	}
cU:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(bJ == 1) != 0 {
		goto cV
	}
cW:
	kI = m.G1
	if kI == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kS = m.G1
	if kS == 1 {
		g = aE
		h = E
		i = T
		j = F
		k = d
		l = f
		n = q
		o = 13
		goto a
	}
	dv = du
	goto aG
cP:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 12
	ks = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(bH)))
	ku = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	aF = kt
	bI = ku
	aG = kv
	goto cQ
u:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = dt
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aF
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aG
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 12
	du = 0
	goto t
cR:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	bJ = kC
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn10739(m, aF)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		dt = 0
		goto u
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	kG = Fn10743(m, aF, bI, aG)
	a = m.M
	b = m.StepsLeft
	ds = 1
	kH = m.G1
	if kH == ds {
		dt = ds
		goto u
	}
	goto cW
cX:
	du = aG
	goto t
aI:
	kV = *(*int32)(unsafe.Add(a, _consts[103]))
	aI = kV
	goto aJ
aK:
	dx = 0
	kX = m.G1
	if kX == 2 {
		goto cY
	}
	bO = aI
	bP = aH
	dy = dx
cZ:
	k5 = m.G1
	if k5 == 2 {
		goto c0
	}
	bQ = dx
c1:
	lc = m.G1
	if lc == 0 {
		goto c2
	}
	aJ = bP
	aK = dy
c3:
	lf = m.G1
	dz = 0
	if base.B2i32(lf == dz)|base.B2i32(bQ == dz) != 0 {
		goto c4
	}
	dA = aJ
c5:
	li = m.G1
	if li != 0 {
		goto c6
	}
	aL = aK + 8
c7:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(bQ == 1) != 0 {
		goto c8
	}
	dB = aL
c9:
	lm = m.G1
	if lm == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lw = m.G1
	if lw == 1 {
		g = aH
		h = aI
		i = bL
		j = bM
		k = d
		l = f
		n = q
		o = 14
		goto a
	}
	bT = dE
	goto aL
cY:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 12
	k1 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(k1)))
	k2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	k3 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = k2
	bP = k4
	dy = k3
	goto cZ
w:
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = dD
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 4
	ls = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aK
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 12
	dE = 0
	goto v
c0:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 4
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	bQ = lb
	goto c1
c2:
	ld = m.G0
	V = ld - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bP
	m.StepsLeft = b - 1
	le = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = le
	aJ = V + 8
	aK = V
	goto c3
c4:
	m.StepsLeft = b - 1
	lg = Fn9649(m, aJ)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		dC = aJ
		dD = 0
		goto w
	}
	dA = lg
	goto c5
c6:
	aL = dA
	goto c7
c8:
	bR = 1
	m.StepsLeft = b - 1
	lk = Fn7690(m, bR, aL, bO)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == bR {
		dC = aL
		dD = bR
		goto w
	}
	dB = lk
	goto c9
da:
	m.G0 = aK + 16
	dE = dB
	goto v
aN:
	lz = *(*int32)(unsafe.Add(a, _consts[104]))
	bW = lz
	goto aO
aP:
	dH = 0
	lB = m.G1
	if lB == 2 {
		goto db
	}
	bY = bW
	bZ = bU
	dI = dH
dc:
	lJ = m.G1
	if lJ == 2 {
		goto dd
	}
	b0 = dH
de:
	lQ = m.G1
	if lQ == 0 {
		goto df
	}
	aM = bZ
	aN = dI
dg:
	lT = m.G1
	dJ = 0
	if base.B2i32(lT == dJ)|base.B2i32(b0 == dJ) != 0 {
		goto dh
	}
	dK = aM
di:
	lW = m.G1
	if lW != 0 {
		goto dj
	}
	aO = aN + 8
dk:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(b0 == 1) != 0 {
		goto dl
	}
	dL = aO
dm:
	l4 = m.G1
	if l4 == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	me = m.G1
	if me == 1 {
		g = bU
		h = bW
		i = dG
		j = bV
		k = d
		l = f
		n = q
		o = 15
		goto a
	}
	dP = dO
	goto aQ
db:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 12
	lF = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(bX)))
	lH = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = lG
	bZ = lI
	dI = lH
	goto dc
y:
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = dN
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 4
	ma = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = aN
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 12
	dO = 0
	goto x
dd:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 4
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	b0 = lP
	goto de
df:
	lR = m.G0
	W = lR - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bZ
	m.StepsLeft = b - 1
	lS = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = lS
	aM = W + 8
	aN = W
	goto dg
dh:
	m.StepsLeft = b - 1
	lU = Fn9649(m, aM)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		dM = aM
		dN = 0
		goto y
	}
	dK = lU
	goto di
dj:
	aO = dK
	goto dk
dl:
	b1 = 1
	m.StepsLeft = b - 1
	lY = Fn7690(m, b1, aO, bY)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == b1 {
		dM = aO
		dN = b1
		goto y
	}
	dL = lY
	goto dm
dn:
	m.G0 = aN + 16
	dO = dL
	goto x
aR:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	goto aS
}
func Fn12607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12604(m)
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
	H = *(*int32)(unsafe.Add(a, _consts[105]))
	if H != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[77])) = 44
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
	ah = 25349524
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	m.StepsLeft = b
	return g
p:
	aC = *(*int32)(unsafe.Add(a, _consts[106]))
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
func Fn12649(m *base.Module, l0 float64, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var ai, c, r, d, s, j, t, u, v, b int32
	var f int64
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L float64
	var N, O, P, Q, R, S, T, U, g, i, V, k, W, h, X, l float64
	var Y, n, Z, aa, o, p, q, ab, ac, ad, ae, af, ag, aj, ah, ak float64
	var al float64
	ai = m.G0
	c = ai - 48
	m.G0 = c
	f = base.I64_reinterpret_f64(l0)
	r = base.I32_wrap_i64(int64(uint64(f) >> 32))
	d = r & 2147483647
	if uint32(d) <= 1074752122 {
		goto d
	}
	if uint32(d) <= 1075594811 {
		goto e
	}
	if 1094263290 < uint32(d) {
		goto f
	}
b:
	g = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	i = base.F64_add(l0, base.F64_mul(g, float64(-1.5707963267341256)))
	V = base.F64_mul(g, float64(6.077100506506192e-11))
	k = base.F64_sub(i, V)
	*(*float64)(unsafe.Add(a, uint32(l1))) = k
	s = int32(uint32(d) >> 20)
	if s-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>52))&2047 < 17 {
		o = k
		p = i
		q = V
		goto c
	}
	W = base.F64_mul(g, float64(6.077100506303966e-11))
	h = base.F64_sub(i, W)
	X = base.F64_sub(base.F64_mul(g, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(i, h), W))
	l = base.F64_sub(h, X)
	*(*float64)(unsafe.Add(a, uint32(l1))) = l
	if s-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l))>>52))&2047 < 50 {
		goto g
	}
	Y = base.F64_mul(g, float64(2.0222662487111665e-21))
	n = base.F64_sub(h, Y)
	Z = base.F64_sub(base.F64_mul(g, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(h, n), Y))
	aa = base.F64_sub(n, Z)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aa
	o = aa
	p = n
	q = Z
c:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(p, o), q)
	b = base.I32_trunc_sat_f64_s(g)
a:
	m.G0 = c + 48
	m.StepsLeft = e
	return b
f:
	if 2146435072 <= uint32(d) {
		goto h
	}
	ac = base.F64_reinterpret_i64(f&4503599627370495 | 4710765210229538816)
	ad = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(ac))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = ad
	ae = float64(1.6777216e+07)
	af = base.F64_mul(base.F64_sub(ac, ad), ae)
	ag = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(af))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_mul(base.F64_sub(af, ag), ae)
	j = c + 32
	t = 4
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	u = t - 1
	aj = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_eq(aj, float64(0)) != 0 {
		j = j - 8
		t = u
		goto i
	}
	m.StepsLeft = e - 1
	v = Fn12648(m, c+16, c, int32(uint32(d)>>20)-1046, u, 1)
	a = m.M
	e = m.StepsLeft
	ah = *(*float64)(unsafe.Add(a, uint32(c)))
	if f < 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ah
	al = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = al
	b = v
	goto a
d:
	if r&1048575 == 598523 {
		goto b
	}
	if uint32(d) <= 1073928572 {
		goto k
	}
	if 0 <= f {
		goto l
	}
	F = base.F64_add(l0, float64(3.1415926534682512))
	G = float64(1.2154201013012384e-10)
	H = base.F64_add(F, G)
	*(*float64)(unsafe.Add(a, uint32(l1))) = H
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(F, H), G)
	b = -2
	goto a
k:
	if !(0 <= f) {
		z = base.F64_add(l0, float64(1.5707963267341256))
		A = float64(6.077100506506192e-11)
		B = base.F64_add(z, A)
		*(*float64)(unsafe.Add(a, uint32(l1))) = B
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(z, B), A)
		b = -1
		goto a
	}
	w = base.F64_add(l0, float64(-1.5707963267341256))
	x = float64(-6.077100506506192e-11)
	y = base.F64_add(w, x)
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(w, y), x)
	b = 1
	goto a
l:
	C = base.F64_add(l0, float64(-3.1415926534682512))
	D = float64(-1.2154201013012384e-10)
	E = base.F64_add(C, D)
	*(*float64)(unsafe.Add(a, uint32(l1))) = E
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(C, E), D)
	b = 2
	goto a
e:
	if uint32(d) <= 1075183036 {
		goto m
	}
	if d == 1075388923 {
		goto b
	}
	if 0 <= f {
		goto n
	}
	S = base.F64_add(l0, float64(6.2831853069365025))
	T = float64(2.430840202602477e-10)
	U = base.F64_add(S, T)
	*(*float64)(unsafe.Add(a, uint32(l1))) = U
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(S, U), T)
	b = -4
	goto a
m:
	if d == 1074977148 {
		goto b
	}
	if !(0 <= f) {
		L = base.F64_add(l0, float64(4.712388980202377))
		N = float64(1.8231301519518578e-10)
		O = base.F64_add(L, N)
		*(*float64)(unsafe.Add(a, uint32(l1))) = O
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(L, O), N)
		b = -3
		goto a
	}
	I = base.F64_add(l0, float64(-4.712388980202377))
	J = float64(-1.8231301519518578e-10)
	K = base.F64_add(I, J)
	*(*float64)(unsafe.Add(a, uint32(l1))) = K
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(I, K), J)
	b = 3
	goto a
n:
	P = base.F64_add(l0, float64(-6.2831853069365025))
	Q = float64(-2.430840202602477e-10)
	R = base.F64_add(P, Q)
	*(*float64)(unsafe.Add(a, uint32(l1))) = R
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(P, R), Q)
	b = 4
	goto a
g:
	o = l
	p = h
	q = X
	goto c
h:
	ab = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = ab
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = ab
	b = 0
	goto a
j:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ah)
	ak = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(ak)
	b = 0 - v
	goto a
}
