package p103

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p93"
	"unsafe"
)

func Fn263(m *base.Module, l0 int32) int32 {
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
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	by = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = bw
	aJ = bx
	z = bB
	A = by
	aK = bz
	B = bA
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
	aO = base.B2i32(C == 17201076)
	if C == 17201076 {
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
	Fn4019(m, P, 17201076)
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
	cg = Fn6870(m, aw, T, av)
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
	cy = Fn8625(m, c, F, be, U)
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
	cX = Fn6870(m, aC, Z, aB)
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
	df = Fn7939(m, 16835376, 3)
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
	dl = Fn8625(m, H, aa, bn, ab)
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
	dp = Fn8625(m, e, 43, bp, h)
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
	Fn4020(m, O, 16871513)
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
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bA, bB, bC, bD, bE, l, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var z, E, h, aw, aY, n, aZ, F, a0, bO, bP, bQ, bR, bS, bT, bU int32
	var i, bV, bW, a1, a2, d, W, G, bX, L, bY, X, a3, ax, Y, ay int32
	var bZ, a4, b0, b1, a5, az, A, g, b2, Z, b3, aA, b4, b5, aB, b6 int32
	var b7, a6, b8, aa, e, b9, N, ca, cb, cc, cd, ce, O, cf, cg, ch int32
	var ci, cj, H, a7, aC, a8, I, ck, cl, cm, cn, co, cp, cq, P, cr int32
	var cs, a9, ba, ab, B, ct, bb, cu, cv, f, cw, J, cx, cy, bc, bd int32
	var aD, Q, R, cz, ac, aE, aF, cA, be, cB, cC, bf, cD, cE, aG, cF int32
	var bg, cG, aH, bh, bi, cH, cI, cJ, ad, ae, af, cK, cL, cM, ag, ah int32
	var ai, aj, ak, cN, cO, cP, cQ, cR, cS, S, cT, cU, cV, bj, cW, j int32
	var cX, cY, bk, bl, aI, al, o, cZ, am, aJ, aK, c0, c1, c2, bm, c3 int32
	var bn, c4, K, c5, bo, T, c, k, c6, c7, bp, aL, c8, c9, bq, aM int32
	var da, db, dc, br, aN, aO, bs, U, an, bt, bu, aP, aQ, aR, dd, de int32
	var df, bv, C, p, q, dg, bw, dh, ao, di, dj, dk, V, dl, bx, dm int32
	var dn, do, by, aS, dp, ap, aq, ar, as, at, au, dq, bz, dr, ds, av int32
	var aT, aU, aV, aW, aX, dt, du, dv, r, s, t, u, v, w, x, dw int32
	var dx, dy, dz, dA, dB, y, dC, dD, dE int32
	var dF int64
	D = 0
	bA = m.G1
	if bA == 2 {
		goto k
	}
	z = l0
	E = l1
	h = l2
	aw = l3
	aY = D
	n = D
	aZ = D
	F = D
	a0 = D
l:
	bO = m.G1
	if bO == 2 {
		goto m
	}
	i = D
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	d = aY
	W = aZ
	G = a0
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	L = W
r:
	bY = m.G1
	if bY == 0 {
		goto s
	}
	Y = E
	ay = L
t:
	bZ = m.G1
	a4 = 0
	if base.B2i32(bZ == a4)|base.B2i32(i == a4) != 0 {
		goto u
	}
	a5 = G
v:
	az = Y
	A = ay
	g = a5
e:
	b2 = m.G1
	if b2 != 0 {
		goto w
	}
	Z = d + 24
x:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	aa = Z
	e = F
B:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	j = aa
D:
	cX = m.G1
	if cX == 0 {
		goto E
	}
	aI = h
	al = n
	o = A
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	aK = aI
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	bm = aK
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	T = j
	c = bm
	k = al
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	aP = T
	aQ = k
	aR = o
P:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
	bv = aP
R:
	C = bv
	p = aQ
	q = aR
b:
	dg = m.G1
	if dg == 0 {
		goto S
	}
	ao = C
T:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	V = c
V:
	dl = m.G1
	if z != 0 {
		goto W
	}
	bx = 1
X:
	if bx != 0 {
		goto Y
	}
	aS = V
Z:
	dp = m.G1
	if dp == 0 {
		goto aa
	}
	ap = ao
	aq = aS
	ar = p
	as = q
	at = e
	au = g
f:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
ac:
	ds = m.G1
	if ds == 0 {
		goto ad
	}
	av = ap
	aT = aq
	aU = ar
	aV = as
	aW = at
	aX = au
g:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 8) != 0 {
		goto ae
	}
af:
	dv = m.G1
	if dv == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 36
	bE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = bF
	E = bN
	h = bG
	aw = bH
	aY = bI
	n = bK
	aZ = bJ
	F = bL
	a0 = bM
	goto l
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = x
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = w
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 36
	m.StepsLeft = b
	return 0
m:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	i = bU
	goto n
o:
	bW = m.G0
	a1 = bW - 32
	m.G0 = a1
	a2 = 0
	d = a1
	W = base.B2i32(z < a2)
	G = a2
	goto p
q:
	if W != 0 {
		ap = E
		aq = h
		ar = n
		as = W
		at = F
		au = G
		goto f
	}
	L = base.B2i32(z == 0)
	goto r
s:
	if L != 0 {
		az = E
		A = L
		g = G
		goto e
	}
	if z != 1 {
		ap = E
		aq = h
		ar = n
		as = L
		at = F
		au = G
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	a3 = 0
	ax = base.B2i32(X&1 == a3)
	if ax != a3 {
		Y = X
		ay = ax
		goto t
	}
	az = X
	A = ax
	g = X >> 1
	goto e
u:
	m.StepsLeft = b - 1
	b0 = Fn5901(m, Y)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		r = Y
		s = h
		t = n
		u = ay
		v = F
		w = G
		x = 0
		goto a
	}
	a5 = b0
	goto v
w:
	Z = az
	goto x
y:
	aA = 1
	m.StepsLeft = b - 1
	Fn520(m, Z, h, 0, aA)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aA {
		r = Z
		s = h
		t = n
		u = A
		v = F
		w = g
		x = aA
		goto a
	}
	goto z
A:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	a6 = 9
	b8 = base.I32_div_u_s(b7*a6+17, a6)
	aa = b8
	e = aB
	goto B
C:
	N = 0
	ca = m.G1
	if ca == 2 {
		goto ah
	}
	H = aa
	a7 = N
	aC = N
	a8 = N
	I = N
ai:
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	P = N
ak:
	cr = m.G1
	if cr == 0 {
		goto al
	}
	ab = a7
	B = a8
am:
	ct = m.G1
	bb = 0
	if base.B2i32(ct == bb)|base.B2i32(P == bb) != 0 {
		goto an
	}
	f = aC
ao:
	cw = m.G1
	if cw != 0 {
		goto ap
	}
	J = base.B2i32(f == 0)
aq:
	cx = m.G1
	if cx == 0 {
		goto ar
	}
	aD = J
	Q = B
	R = I
as:
	cz = m.G1
	if cz == 0 {
		goto at
	}
	aF = aD
au:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(P == 1) != 0 {
		goto av
	}
aw:
	cC = m.G1
	if cC == 0 {
		goto ax
	}
	bf = aF
ay:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto az
	}
	aG = f + 20
	if R&1 != 0 {
		goto aA
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aG)))
	bg = cF
aB:
	*(*int32)(unsafe.Add(a, uint32(bg))) = H
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aH = aG
	bh = cG & 8
aC:
	if bh != 0 {
		goto aD
	}
	bi = 1
aE:
	if bi != 0 {
		goto aF
	}
aG:
	cJ = m.G1
	if cJ == 0 {
		goto aH
	}
	ad = aH
	ae = Q
	af = R
d:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(P == 3) != 0 {
		goto aI
	}
aJ:
	cM = m.G1
	if cM == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cW = m.G1
	if cW == 1 {
		r = aa
		s = h
		t = n
		u = A
		v = e
		w = g
		x = 2
		goto a
	}
	j = bj
	goto D
ah:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 20
	ce = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(O)))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	H = cf
	a7 = cg
	aC = cj
	a8 = ch
	I = ci
	goto ai
c:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ak
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(S))) = H
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aj
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	bj = 0
	goto h
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	P = cq
	goto ak
al:
	cs = *(*int32)(unsafe.Add(a, _consts[4]))
	a9 = 1
	if uint32(H) <= uint32(a9) {
		goto aL
	}
	ba = H
aM:
	ab = cs
	B = ba<<2 + 16
	goto am
aL:
	ba = a9
	goto aM
an:
	m.StepsLeft = b - 1
	cu = Fn4473(m, ab, B, 17212784)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		ag = ab
		ah = aC
		ai = B
		aj = I
		ak = 0
		goto c
	}
	f = cu
	goto ao
ap:
	J = ab
	goto aq
ar:
	if J != 0 {
		ad = J
		ae = B
		af = I
		goto d
	}
	if f&3 != 0 {
		ad = J
		ae = B
		af = I
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy&31 != 12 {
		ad = J
		ae = B
		af = I
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = bc & -2
	aD = bd
	Q = bd
	R = bc
	goto as
at:
	ac = aD
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 17212784 {
		bf = ac
		goto ay
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	if aE != 0 {
		ac = aE
		goto aN
	}
	aF = aE
	goto au
av:
	m.StepsLeft = b - 1
	Fn4019(m, Q, 17212784)
	a = m.M
	b = m.StepsLeft
	be = 1
	cB = m.G1
	if cB == be {
		ag = aF
		ah = f
		ai = Q
		aj = R
		ak = be
		goto c
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	aH = bf
	bh = H
	goto aC
aA:
	bg = aG
	goto aB
aD:
	bi = cD
	goto aE
aF:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(P == 2) != 0 {
		goto aO
	}
aP:
	goto aG
aO:
	m.StepsLeft = b - 1
	Fn8431(m, f)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		ag = aH
		ah = f
		ai = Q
		aj = R
		ak = 2
		goto c
	}
	goto aP
aH:
	bj = f
	goto h
aI:
	m.StepsLeft = b - 1
	Fn4020(m, f, 16852159)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ag = ad
		ah = f
		ai = ae
		aj = af
		ak = 3
		goto c
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if j&3 != 0 {
		av = j
		aT = h
		aU = n
		aV = A
		aW = e
		aX = g
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if cY&31 != 12 {
		av = j
		aT = h
		aU = n
		aV = A
		aW = e
		aX = g
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bl = bk & -2
	aI = bl
	al = bk
	o = bl
	goto F
G:
	am = aI
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 17212784 {
		bm = am
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(am)+52))
	if aJ != 0 {
		am = aJ
		goto aQ
	}
	aK = aJ
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, o, 17212784)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		r = j
		s = aK
		t = al
		u = o
		v = e
		w = g
		x = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bn = j + 20
	if al&1 == 0 {
		goto aR
	}
	K = bn
aS:
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(K)+12)) = uint16(c5)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	T = bo
	c = K
	k = base.I32_extend16_s(bo)
	goto N
aR:
	c4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	K = c4
	goto aS
O:
	switch T {
	case 0:
		goto aT
	case 1:
		goto i
	case 2:
		goto aU
	case 3:
		goto j
	default:
	}
	switch T - 65533 {
	case 0:
		goto j
	default:
	case 2:
		goto i
	}
aU:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	if 0 < k {
		goto aV
	}
	br = -2
aW:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(br)
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = base.B2i32(uint32(aN) < uint32(aO))
	if uint32(aN) < uint32(aO) {
		goto aX
	}
	U = aO
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	an = U << 2
	if an != 0 {
		goto aZ
	}
a0:
	bu = base.B2i32(uint32(U*9) < 2)
	if uint32(U*9) < 2 {
		C = bu
		p = an
		q = bs
		goto b
	}
	aP = bu
	aQ = an
	aR = bs
	goto P
i:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	bq = 0
	aM = base.B2i32(k <= bq)
	if aM == bq {
		goto a1
	}
	db = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(db)
	C = aM
	p = k
	q = o
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	bp = 0
	aL = base.B2i32(k <= bp)
	if aL == bp {
		goto a2
	}
	c9 = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(c9)
	C = aL
	p = k
	q = o
	goto b
aT:
	c7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(c7)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	C = T
	p = k
	q = o
	goto b
a2:
	c8 = 3
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(c8)
	C = aL
	p = k
	q = o
	goto b
a1:
	da = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(da)
	C = aM
	p = k
	q = o
	goto b
aV:
	br = 2
	goto aW
aX:
	U = aN
	goto aY
aZ:
	bt = 16
	base.MemoryCopy(m, c+bt, e+bt, an)
	goto a0
Q:
	m.StepsLeft = b - 1
	de = Fn528(m, c, aw, g)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		r = aP
		s = c
		t = aQ
		u = aR
		v = e
		w = g
		x = 4
		goto a
	}
	bv = de
	goto R
S:
	bw = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bw
	dh = *(*int32)(unsafe.Add(a, uint32(bw)))
	dF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = dF
	ao = dh
	goto T
U:
	m.StepsLeft = b - 1
	dj = Fn517(m, d)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		r = ao
		s = c
		t = p
		u = q
		v = e
		w = g
		x = 5
		goto a
	}
	V = dj
	goto V
W:
	bx = dl
	goto X
Y:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 6) != 0 {
		goto a3
	}
	by = V
a4:
	aS = by
	goto Z
a3:
	m.StepsLeft = b - 1
	dn = Fn474(m, V)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		r = ao
		s = V
		t = p
		u = q
		v = e
		w = g
		x = 6
		goto a
	}
	by = dn
	goto a4
aa:
	m.G0 = d + 32
	m.StepsLeft = b
	return aS
ab:
	bz = 1
	m.StepsLeft = b - 1
	Fn8601(m, z, 0, bz)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == bz {
		r = ap
		s = aq
		t = ar
		u = as
		v = at
		w = au
		x = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn4020(m, av, 16852159)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		r = av
		s = aT
		t = aU
		u = aV
		v = aW
		w = aX
		x = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn889(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, ba, bb, bc, bd, be, f, bf, bg, bh, bi, bj, bk, bl, bm, b int32
	var n, aC, aD, aE, aF, o, g, bn, bo, bp, bq, br, bs, bt, v, bu int32
	var bv, aG, Z, p, bw, aH, aa, B, ab, bx, aI, w, by, bz, C, ac int32
	var t, ad, aJ, bA, D, ae, bB, af, bC, bD, aK, E, aL, e, bE, aM int32
	var bF, aN, aO, F, bG, G, bH, bI, ag, bJ, bK, bL, ah, ai, aj, ak int32
	var bM, H, h, al, x, u, am, bN, aP, aQ, bO, bP, bQ, bR, bS, I int32
	var bT, bU, bV, bW, J, an, ao, aR, bX, bY, bZ, b0, b1, b2, b3, aS int32
	var b4, b5, ap, b6, aT, b7, b8, aU, b9, ca, cb, cc, cd, ce, cf, K int32
	var cg, ch, ci, aV, cj, aq, ck, cl, cm, L, y, z, cn, ar, co, cp int32
	var aW, cq, cr, cs, aX, aY, q, r, s, c, i, j, ct, aZ, a0, cu int32
	var cv, cw, a1, cx, cy, a2, as, at, au, cz, A, N, O, av, cA, a3 int32
	var cB, cC, cD, cE, cF, P, cG, cH, cI, cJ, Q, aw, ax, a4, cK, cL int32
	var cM, cN, cO, cP, cQ, a5, cR, cS, ay, cT, a6, cU, cV, a7, cW, cX int32
	var cY, cZ, c0, c1, c2, R, c3, c4, c5, a8, c6, az, c7, c8, c9, aA int32
	var aB, da, a9, db, dc, dd, de, df, dg, S, T, U, V, W, X, Y int32
	var dh, di, dj, dk, dl, dm, k, dn, do, dp int32
	_ = db
	l = 0
	ba = m.G1
	if ba == 2 {
		goto h
	}
	b = l0
	n = l1
	aC = l
	aD = l
	aE = l
	aF = l
	o = l
	g = l
i:
	bn = m.G1
	if bn == 2 {
		goto j
	}
	v = l
k:
	bu = m.G1
	if bu == 0 {
		goto l
	}
	Z = aC
	p = aF
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	aa = Z
	B = aD
	ab = aE
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	H = n
	h = aa
	al = B
	x = ab
	u = o
	am = g
q:
	bN = m.G1
	aP = 0
	if base.B2i32(bN == aP)|base.B2i32(v == aP) != 0 {
		goto r
	}
	aq = H
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	L = aq
	y = al
	z = am
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	aW = L
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aY = aW
y:
	q = aY
	r = h
	s = y
	c = x
	i = u
	j = z
a:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	A = q
	N = r
	O = s
	av = c
A:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(v == 2) != 0 {
		goto B
	}
	az = av
C:
	c7 = m.G1
	if c7 == 0 {
		goto D
	}
	aA = N
	aB = az
E:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(v == 3) != 0 {
		goto F
	}
G:
	dd = m.G1
	if dd == 0 {
		goto H
	}
b:
	dg = m.G1
	if dg == 0 {
		goto I
	}
J:
	m.StepsLeft = d
	return
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 32
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bf
	n = bm
	aC = bg
	aD = bh
	aE = bi
	aF = bj
	o = bk
	g = bl
	goto i
c:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = Y
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = X
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 32
	m.StepsLeft = d
	return
j:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	v = bt
	goto k
l:
	bv = m.G0
	aG = bv - 32
	m.G0 = aG
	Z = base.B2i32(n == 0)
	p = aG
	goto m
n:
	if Z != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = aH
	B = base.B2i32(aH&32512 == 20224)
	ab = 0
	goto o
p:
	if B != 0 {
		goto K
	}
	C = n
	ac = aa
	t = ab
L:
	ad = int32(uint32(ac)>>8)&127 - 76
	switch ad {
	case 0:
		goto M
	case 1:
		goto N
	default:
		D = C
		ae = ac
	}
O:
	bB = base.B2i32(ae&32512 != 11008)
	if ae&32512 != 11008 {
		q = D
		r = bB
		s = ad
		c = t
		i = o
		j = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)+32))
	bC = base.B2i32(af == 0)
	if af == 0 {
		goto P
	}
	bD = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aK = bD
Q:
	E = bC
	aL = aK + 24
R:
	e = *(*int32)(unsafe.Add(a, uint32(aL)))
	bE = base.B2i32(e == 0)
	if e == 0 {
		q = e
		r = bE
		s = E
		c = t
		i = o
		j = g
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = base.B2i32(aM&32512 != 11520)
	if aM&32512 != 11520 {
		q = e
		r = bF
		s = E
		c = t
		i = o
		j = g
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aN != 0 {
		q = e
		r = aN
		s = E
		c = t
		i = o
		j = g
		goto a
	}
	aO = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F != bG {
		goto S
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = base.B2i32(G != F)
	if G != F {
		ah = aO
		ai = bH
		aj = 0
		ak = G
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag + bL
	ah = bK
	ai = ag
	aj = bI
	ak = G
d:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	H = bM
	h = ah
	al = ai
	x = t
	u = aj
	am = ak
	goto q
K:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+28))
	w = *(*int32)(unsafe.Add(a, uint32(n)+24))
	by = base.B2i32(w == 0)
	if w == 0 {
		q = w
		r = by
		s = B
		c = aI
		i = o
		j = g
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	C = w
	ac = bz
	t = aI
	goto L
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = aJ
	ae = bA
	goto O
N:
	E = ad
	aL = C + 28
	goto R
P:
	aK = D
	goto Q
S:
	ah = aO
	ai = F
	aj = 0
	ak = g
	goto d
r:
	aQ = 0
	bO = m.G1
	if bO == 2 {
		goto T
	}
	J = 16791280
	an = 37
	ao = H
	aR = aQ
U:
	bX = m.G1
	if bX == 2 {
		goto V
	}
	aS = aQ
W:
	b4 = m.G1
	if b4 == 0 {
		goto X
	}
	ap = aR
Y:
	b6 = m.G1
	aT = 0
	if base.B2i32(b6 == aT)|base.B2i32(aS == aT) != 0 {
		goto Z
	}
	aU = J
aa:
	b9 = m.G1
	if b9 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		S = H
		T = h
		U = al
		V = x
		W = u
		X = am
		Y = 0
		goto c
	}
	aq = aV
	goto s
T:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	bU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = bT
	an = bU
	ao = bV
	aR = bW
	goto U
ac:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ap
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	aV = 0
	goto e
V:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aS = b3
	goto W
X:
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = b5
	goto Y
Z:
	m.StepsLeft = d - 1
	b7 = Fn7527(m, ap, J, an, ao)
	a = m.M
	d = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ac
	}
	aU = b7
	goto aa
ab:
	aV = aU
	goto e
t:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aq
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	L = cm
	y = cl
	z = p + 16
	goto u
v:
	ar = 1
	m.StepsLeft = d - 1
	co = Fn8625(m, y, L, ar, z)
	a = m.M
	d = m.StepsLeft
	cp = m.G1
	if cp == ar {
		S = L
		T = h
		U = y
		V = x
		W = u
		X = z
		Y = ar
		goto c
	}
	aW = co
	goto w
x:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	cs = cr | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(cs)
	aX = base.B2i32(h == 0)
	if h == 0 {
		q = aX
		r = h
		s = y
		c = x
		i = u
		j = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	aY = aX
	goto y
z:
	if c == 0 {
		goto b
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a0 != cu {
		goto ad
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cv != a0 {
		as = aZ
		at = 0
		au = c
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1 + cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2 + a1
	as = cy
	at = cw
	au = a2
f:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	A = as
	N = cz
	O = at
	av = au
	goto A
ad:
	as = aZ
	at = 0
	au = c
	goto f
B:
	a3 = 0
	cB = m.G1
	if cB == 2 {
		goto ae
	}
	Q = 16791244
	aw = 35
	ax = N
	a4 = a3
af:
	cK = m.G1
	if cK == 2 {
		goto ag
	}
	a5 = a3
ah:
	cR = m.G1
	if cR == 0 {
		goto ai
	}
	ay = a4
aj:
	cT = m.G1
	a6 = 0
	if base.B2i32(cT == a6)|base.B2i32(a5 == a6) != 0 {
		goto ak
	}
	a7 = Q
al:
	cW = m.G1
	if cW == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c6 = m.G1
	if c6 == 1 {
		S = A
		T = N
		U = O
		V = av
		W = i
		X = j
		Y = 2
		goto c
	}
	az = a8
	goto C
ae:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	cH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = cG
	aw = cH
	ax = cI
	a4 = cJ
	goto af
an:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ay
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	a8 = 0
	goto g
ag:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a5 = cQ
	goto ah
ai:
	cS = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = cS
	goto aj
ak:
	m.StepsLeft = d - 1
	cU = Fn7527(m, ay, Q, aw, ax)
	a = m.M
	d = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto an
	}
	a7 = cU
	goto al
am:
	a8 = a7
	goto g
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	c9 = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = c8
	aB = c9
	goto E
F:
	a9 = 1
	m.StepsLeft = d - 1
	db = Fn8625(m, aA, aB, a9, p)
	a = m.M
	d = m.StepsLeft
	dc = m.G1
	if dc == a9 {
		S = A
		T = aA
		U = O
		V = aB
		W = i
		X = j
		Y = 3
		goto c
	}
	goto G
H:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	df = de | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(df)
	if A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	goto b
I:
	m.G0 = p + 32
	goto J
}
func Fn997(m *base.Module, l0 int32, l1 int32) int32 {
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
				at = be
				au = bg
				av = ba
				aw = bb
				ax = bd
				ay = bf
				az = bh
				a2 = 0
				ag = as
				bi = at
				I = au
				bj = av
				x = aw
				J = ax
				K = ay
				y = az
				V = a2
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
					cb = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
					bs = cb + (br + (bi + (base.I64_rotl(x, int64(50)) ^ base.I64_rotl(x, int64(46)) ^ base.I64_rotl(x, int64(23))) + (J ^ (J^ag)&x)))
					bt = bs + (base.I64_rotl(y, int64(36)) ^ base.I64_rotl(y, int64(30)) ^ base.I64_rotl(y, int64(25)) + (y&(I^K) ^ I&K))
					bu = bj + bs
					b5 = V + 8
					if b5 != 128 {
						as = x
						at = J
						au = y
						av = K
						aw = bu
						ax = ag
						ay = I
						az = bt
						a2 = b5
						ag = as
						bi = at
						I = au
						bj = av
						x = aw
						J = ax
						K = ay
						y = az
						V = a2
						continue
					}
					break
					break
				}
				a4 = 17313616
				aA = x
				aB = y
				aC = J
				aD = bu
				aE = ag
				aF = bt
				aG = I
				aH = K
				a5 = 30
				a3 = a4
				ah = aA
				L = aB
				bv = aC
				z = aD
				N = aE
				A = aF
				O = aG
				bw = aH
				G = a5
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
					by = bx + (ce + (bv + (base.I64_rotl(z, int64(50)) ^ base.I64_rotl(z, int64(46)) ^ base.I64_rotl(z, int64(23))) + (N ^ (N^ah)&z)))
					bz = base.I64_rotl(A, int64(36)) ^ base.I64_rotl(A, int64(30)) ^ base.I64_rotl(A, int64(25)) + (A&(L^O) ^ L&O) + by
					bA = by + bw
					b7 = G + 1
					if b7 != 94 {
						a4 = a3 + 8
						aA = z
						aB = A
						aC = N
						aD = bA
						aE = ah
						aF = bz
						aG = L
						aH = O
						a5 = b7
						a3 = a4
						ah = aA
						L = aB
						bv = aC
						z = aD
						N = aE
						A = aF
						O = aG
						bw = aH
						G = a5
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
		aL = bF
		aM = bH
		aN = bB
		aO = bC
		aP = bE
		aQ = bG
		aR = bI
		a6 = 0
		ak = aK
		bJ = aL
		P = aM
		bK = aN
		B = aO
		Q = aP
		R = aQ
		C = aR
		W = a6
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
			ch = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
			bT = ch + (bS + (bJ + (base.I64_rotl(B, int64(50)) ^ base.I64_rotl(B, int64(46)) ^ base.I64_rotl(B, int64(23))) + (Q ^ (Q^ak)&B)))
			bU = bT + (base.I64_rotl(C, int64(36)) ^ base.I64_rotl(C, int64(30)) ^ base.I64_rotl(C, int64(25)) + (C&(P^R) ^ P&R))
			bV = bK + bT
			b8 = W + 8
			if b8 != 128 {
				aK = B
				aL = Q
				aM = C
				aN = R
				aO = bV
				aP = ak
				aQ = P
				aR = bU
				a6 = b8
				ak = aK
				bJ = aL
				P = aM
				bK = aN
				B = aO
				Q = aP
				R = aQ
				C = aR
				W = a6
				continue
			}
			break
			break
		}
		a8 = 17313616
		aS = B
		aT = C
		aU = Q
		aV = bV
		aW = ak
		aX = bU
		aY = P
		aZ = R
		a9 = 30
		a7 = a8
		al = aS
		S = aT
		bW = aU
		D = aV
		T = aW
		E = aX
		U = aY
		bX = aZ
		H = a9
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
			bZ = bY + (ck + (bW + (base.I64_rotl(D, int64(50)) ^ base.I64_rotl(D, int64(46)) ^ base.I64_rotl(D, int64(23))) + (T ^ (T^al)&D)))
			b0 = base.I64_rotl(E, int64(36)) ^ base.I64_rotl(E, int64(30)) ^ base.I64_rotl(E, int64(25)) + (E&(S^U) ^ S&U) + bZ
			b1 = bZ + bX
			ca = H + 1
			if ca != 94 {
				a8 = a7 + 8
				aS = D
				aT = E
				aU = T
				aV = b1
				aW = al
				aX = b0
				aY = S
				aZ = U
				a9 = ca
				a7 = a8
				al = aS
				S = aT
				bW = aU
				D = aV
				T = aW
				E = aX
				U = aY
				bX = aZ
				H = a9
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
func Fn1231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var T, aG, aH, aI, aJ, aK, f, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, c, z, h, k, A, B, U, V, ai, aj, aV, aW, aX, aY, aZ int32
	var a0, a1, l, a2, w, W, a3, a4, i, ak, al, am, an, a5, ao, ap int32
	var aq, C, ar, X, Y, a6, j, x, D, E, F, G, Z, a7, as, at int32
	var a8, a9, b, ba, au, aa, ab, ac, bb, bc, bd, H, I, n, be, bf int32
	var av, bg, ad, bh, bi, bj, bk, J, K, L, bl, aw, bm, bn, ae, bo int32
	var bp, bq, br, N, y, O, bs, bt, bu, af, bv, ax, bw, bx, P, Q int32
	var R, by, ay, bz, bA, o, bB, az, bC, S, ag, bD, bE, bF, aA, ah int32
	var bG, bH, bI, aB, bJ, aC, aD, bK, bL, aE, bM, aF, e, bN, p, q int32
	var r, s, t, u, v, bO, bP, bQ, bR, bS, bT, g, bU, bV, bW int32
	T = 0
	aG = m.G1
	if aG == 2 {
		goto d
	}
	c = l0
	z = l1
	h = l2
	k = l3
	A = l4
	B = l5
	U = l6
	V = 8
	ai = T
	aj = T
e:
	aV = m.G1
	if aV == 2 {
		goto f
	}
	l = T
g:
	a2 = m.G1
	if a2 == 0 {
		goto h
	}
	w = ai
	W = aj
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	j = z
	x = h
	D = B
	E = U
	F = V
	G = w
	Z = W
k:
	a7 = m.G1
	as = 0
	if base.B2i32(a7 == as)|base.B2i32(l == as) != 0 {
		goto l
	}
	b = D
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	H = x
	I = F
	n = G
o:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	ad = I
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	J = H
	K = E
	L = ad
s:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 2) != 0 {
		goto t
	}
	ae = L
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	N = J
	y = K
	O = ae
w:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(l == 3) != 0 {
		goto x
	}
	af = n
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	P = N
	Q = O
	R = af
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 4) != 0 {
		goto B
	}
	o = R
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	S = P
	ag = Q
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	ah = j
G:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 5) != 0 {
		goto H
	}
	aB = c
I:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	aC = aB
	aD = ah
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aF = o
M:
	e = aF
a:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 40
	aK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aL
	z = aU
	h = aN
	k = aO
	A = aP
	B = aQ
	U = aR
	V = aM
	ai = aS
	aj = aT
	goto e
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = v
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = Z
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 40
	m.StepsLeft = d
	return 0
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l = a1
	goto g
h:
	w = -6
	W = base.B2i32(B == 0)
	goto i
j:
	if W != 0 {
		e = w
		goto a
	}
	if U != 56 {
		e = w
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a4 != 49 {
		e = w
		goto a
	}
	i = -2
	if c == 0 {
		e = i
		goto a
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if al == ak {
		goto O
	}
	an = al
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a5 == 0 {
		goto Q
	}
R:
	if h < 0 {
		goto S
	}
	if uint32(h) < 16 {
		goto T
	}
	ap = 2
	aq = h - 16
U:
	C = aq
	ar = ap
	X = 1
V:
	if 4 < uint32(A) {
		e = i
		goto a
	}
	if z == -1 {
		goto W
	}
	Y = z
X:
	if 9 < uint32(Y) {
		e = i
		goto a
	}
	if V != 8 {
		e = i
		goto a
	}
	if uint32(k-10) < 4294967287 {
		e = i
		goto a
	}
	if uint32(C-16) < 4294967288 {
		e = i
		goto a
	}
	if X&base.B2i32(C == 8) != 0 {
		e = i
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j = Y
	x = C
	D = an
	E = X
	F = a6
	G = -4
	Z = ar
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	am = 823
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	an = am
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 824
	goto R
S:
	if uint32(h) < 4294967281 {
		e = i
		goto a
	}
	ao = 0
	ap = ao
	aq = ao - h
	goto U
T:
	C = h
	ar = 1
	X = 0
	goto V
W:
	Y = 6
	goto X
l:
	at = 1
	m.StepsLeft = d - 1
	a8 = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, F, at, 5828)
	a = m.M
	d = m.StepsLeft
	a9 = m.G1
	if a9 == at {
		p = j
		q = x
		r = D
		s = E
		t = F
		u = G
		v = 0
		goto b
	}
	b = a8
	goto m
n:
	if b == 0 {
		e = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k + 7
	au = int32(128) << (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	if x == 8 {
		goto Y
	}
	aa = x
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au - ab
	ac = ab << (uint(aa) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	bb = base.I32_div_u_s((k+9)&255, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac - ab
	bc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = bd
	I = bc
	n = ac
	goto o
Y:
	aa = 9
	goto Z
p:
	m.StepsLeft = d - 1
	bf = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, I, n, 2)
	a = m.M
	d = m.StepsLeft
	av = 1
	bg = m.G1
	if bg == av {
		p = j
		q = H
		r = b
		s = E
		t = I
		u = n
		v = av
		goto b
	}
	ad = bf
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	bi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = bk
	K = bi
	L = bj
	goto s
t:
	aw = 2
	m.StepsLeft = d - 1
	bm = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, L, J, aw)
	a = m.M
	d = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		p = j
		q = J
		r = b
		s = K
		t = L
		u = n
		v = aw
		goto b
	}
	ae = bm
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	bp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = br
	y = bp
	O = bq
	goto w
x:
	m.StepsLeft = d - 1
	bt = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, O, N, 2)
	a = m.M
	d = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		p = j
		q = N
		r = b
		s = y
		t = O
		u = n
		v = 3
		goto b
	}
	af = bt
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	ax = int32(64) << (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ax
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = bx
	Q = bw
	R = ax
	goto A
B:
	ay = 4
	m.StepsLeft = d - 1
	bz = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, Q, R, ay)
	a = m.M
	d = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		p = j
		q = P
		r = b
		s = y
		t = Q
		u = R
		v = ay
		goto b
	}
	o = bz
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az << 2
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = az
	ag = base.B2i32(bC == 0)
	goto E
F:
	if ag != 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bE == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bF == 0 {
		goto c
	}
	if o != 0 {
		aC = c
		aD = j
		goto K
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	ah = aA
	goto G
H:
	m.StepsLeft = d - 1
	bH = Fn1232(m, c)
	a = m.M
	d = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		p = ah
		q = S
		r = b
		s = y
		t = ag
		u = o
		v = 5
		goto b
	}
	aB = bH
	goto I
J:
	m.StepsLeft = d
	return -4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	bL = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = S + o
	aE = 3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S*aE - aE
	m.StepsLeft = d - 1
	bM = Fn1233(m, aC)
	a = m.M
	d = m.StepsLeft
	aF = bM
	goto M
N:
	m.StepsLeft = d
	return e
}
func Fn1329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bM, bN, bO, bP, bQ, t, bR, bS, bT, bU, bV, bW, bX, bY, f int32
	var g, r, A, B, aX, aY, C, bZ, b0, b1, b2, b3, b4, b5, e, b6 int32
	var b7, aZ, w, s, b8, b9, a0, a1, ax, D, E, ca, F, a2, ay, az int32
	var aA, cb, a3, cc, cd, a4, aB, ce, a5, cf, aC, cg, ch, a6, aD, a7 int32
	var ci, cj, c, S, G, h, ck, a8, cl, aE, cm, cn, co, cp, cq, a9 int32
	var cr, cs, x, ba, ct, cu, cv, cw, cx, cy, cz, aF, cA, bb, T, bc int32
	var cB, U, cC, bd, cD, cE, aG, cF, H, be, cG, cH, aH, cI, cJ, bf int32
	var cK, bg, cL, bh, bi, bj, cM, cN, cO, cP, cQ, cR, bk, cS, cT, cU int32
	var aI, bl, cV, V, cW, bm, y, d, cX, bn, cY, q, W, z, cZ, c0 int32
	var c1, X, c2, c3, bo, aJ, c4, c5, c6, Y, c7, Z, aa, c8, c9, da int32
	var bp, bq, ab, db, dc, ac, dd, ad, de, df, dg, dh, di, dj, br, dk int32
	var dl, ae, aK, dm, dn, do, dp, dq, dr, ds, dt, bs, bt, du, dv, bu int32
	var dw, dx, dy, dz, dA, dB, dC, bv, dD, dE, dF, bw, dG, I, dH, dI int32
	var dJ, dK, dL, dM, af, ag, ah, dN, dO, dP, aL, dQ, bx, by, bz, ai int32
	var aj, ak, dR, dS, J, dT, aM, dU, dV, dW, dX, dY, al, dZ, d0, d1 int32
	var d2, aN, am, bA, bB, d3, d4, d5, d6, d7, d8, d9, bC, ea, eb, aO int32
	var bD, aP, aQ, ec, bE, bF, ed, ee, bG, ef, eg, eh, ei, ej, ek, el int32
	var an, em, en, eo, bH, ep, aR, eq, ao, er, bI, aS, es, et, eu, bJ int32
	var bK, ev, K, L, N, O, P, Q, ew, ex, ey, bL, ap, aq, aT, aU int32
	var aV, ez, eA, ar, eB, eC, eD, R, as, at, au, av, aw, eE, aW, eF int32
	var eG, i, j, k, l, n, o, p, eH, eI, eJ, eK, eL, eM, u, eN int32
	var eO, eP int32
	v = 0
	bM = m.G1
	if bM == 2 {
		goto i
	}
	f = l0
	g = l1
	r = l2
	A = v
	B = v
	aX = v
	aY = v
	C = v
j:
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	e = v
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	w = aX
	s = aY
n:
	b8 = m.G1
	if b8 == 0 {
		goto o
	}
	ax = A
	D = B
	E = w
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	az = ax
	aA = C
r:
	cb = m.G1
	a3 = 0
	if base.B2i32(cb == a3)|base.B2i32(e == a3) != 0 {
		goto s
	}
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	a4 = az
	aB = aA
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	c = a4
	S = D
	G = E
	h = aB
x:
	ck = m.G1
	if h != 0 {
		goto y
	}
	a8 = 1
z:
	if a8 == 0 {
		y = f
		d = S
		goto e
	}
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	V = S
B:
	cW = m.G1
	if cW == 0 {
		goto C
	}
	y = f
	d = V
e:
	cX = m.G1
	if cX == 0 {
		goto D
	}
	q = y
	W = g
	z = G
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	X = W
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
	aJ = X
I:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	c6 = m.G1
	if c6 == 0 {
		goto L
	}
	Y = aJ
M:
	c7 = m.G1
	if c7 == 0 {
		goto N
	}
	Z = Y
	aa = z
O:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	bp = Z
Q:
	bq = bp
	ab = aa
R:
	db = m.G1
	if db == 0 {
		goto S
	}
	ac = bq
T:
	dd = m.G1
	if dd == 0 {
		goto U
	}
	ad = ac
V:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	I = d
X:
	dH = m.G1
	if dH == 0 {
		goto Y
	}
	af = ad
	ag = ab
	ah = h
Z:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	aL = af
ab:
	dQ = m.G1
	if dQ == 0 {
		goto ac
	}
	by = aL
ad:
	bz = by
	ai = I
	aj = ag
	ak = ah
ae:
	dR = m.G1
	if dR == 0 {
		goto af
	}
	J = bz
ag:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
	aR = q
ai:
	eq = m.G1
	if eq != 0 {
		goto aj
	}
	ao = base.B2i32(aR == 0)
ak:
	er = m.G1
	if er == 0 {
		goto al
	}
	aS = ao
am:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	bJ = aS
ao:
	bK = bJ
ap:
	ev = m.G1
	if ev == 0 {
		goto aq
	}
	K = bK
	L = J
	N = c
	O = ai
	P = aj
	Q = ak
b:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 9) != 0 {
		goto ar
	}
as:
	ey = m.G1
	if ey == 0 {
		goto at
	}
	bL = K
	ap = L
	aq = N
	aT = O
	aU = P
	aV = Q
au:
	ez = m.G1
	if ez == 0 {
		goto av
	}
	ar = bL
aw:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
ay:
	eD = m.G1
	if eD == 0 {
		goto az
	}
	R = ar
	as = ap
	at = aq
	au = aT
	av = aU
	aw = aV
c:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
aB:
	eG = m.G1
	if eG == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 32
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = bR
	g = bY
	r = bS
	A = bT
	B = bV
	aX = bU
	aY = bW
	C = bX
	goto j
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = p
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = o
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 32
	m.StepsLeft = b
	return 0
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	e = b5
	goto l
m:
	b7 = m.G0
	aZ = b7 - 16
	m.G0 = aZ
	w = base.B2i32(r == 0)
	s = aZ
	goto n
o:
	if w != 0 {
		K = f
		L = g
		N = A
		O = B
		P = w
		Q = C
		goto b
	}
	if r&3 != 0 {
		K = f
		L = g
		N = A
		O = B
		P = w
		Q = C
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b9&31 != 12 {
		K = f
		L = g
		N = A
		O = B
		P = w
		Q = C
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a1 = a0 & -2
	ax = a1
	D = a0
	E = a1
	goto p
q:
	F = ax
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = base.B2i32(F == 17924592)
	if F == 17924592 {
		a4 = F
		aB = a2
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ay != 0 {
		F = ay
		goto aD
	}
	az = ay
	aA = a2
	goto r
s:
	m.StepsLeft = b - 1
	Fn4019(m, E, 17924592)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		i = f
		j = g
		k = az
		l = D
		n = E
		o = aA
		p = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a5 = r + 20
	if D&1 == 0 {
		goto aE
	}
	aC = a5
aF:
	if f <= 0 {
		R = f
		as = g
		at = aC
		au = D
		av = E
		aw = aB
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f<<2+g-4)))
	ch = m.G0
	a6 = 16
	aD = ch - a6
	m.G0 = aD
	a7 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = a7
	ci = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	cj = Fn8587(m, ci)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + a6
	c = aC
	S = 2
	G = cg
	h = base.B2i32(cj == 0)
	goto x
aE:
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	aC = cf
	goto aF
y:
	a8 = ck
	goto z
A:
	aE = 0
	cm = m.G1
	if cm == 2 {
		goto aG
	}
	x = G
	ba = aE
aH:
	ct = m.G1
	if ct == 2 {
		goto aI
	}
	aF = aE
aJ:
	cA = m.G1
	if cA == 0 {
		goto aK
	}
	T = ba
	bc = aE
aL:
	cB = m.G1
	if cB == 0 {
		goto aM
	}
	U = T
aN:
	cC = m.G1
	bd = 0
	if base.B2i32(cC == bd)|base.B2i32(aF == bd) != 0 {
		goto aO
	}
	aG = x
aP:
	cF = m.G1
	if cF == 0 {
		goto aQ
	}
	H = aG
	be = U
aR:
	cG = m.G1
	if cG == 0 {
		goto aS
	}
	aH = be
aT:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(aF == 1) != 0 {
		goto aU
	}
	bg = H
aV:
	cL = m.G1
	if cL == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bl = 1
	cV = m.G1
	if cV == bl {
		i = f
		j = g
		k = c
		l = S
		n = G
		o = h
		p = bl
		goto a
	}
	V = aI
	goto B
aG:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(a9)))
	cs = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	x = cr
	ba = cs
	goto aH
f:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bj
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	aI = 0
	goto d
aI:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aF = cz
	goto aJ
aK:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	T = bb
	bc = bb & 32768
	goto aL
aM:
	if bc != 0 {
		H = x
		be = T
		goto aR
	}
	U = int32(uint32(T)>>16) & 15
	goto aN
aO:
	m.StepsLeft = b - 1
	cD = Fn4745(m, x, U)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		bh = x
		bi = U
		bj = 0
		goto f
	}
	aG = cD
	goto aP
aQ:
	aI = aG
	goto d
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(H+28)))
	aH = cH
	goto aT
aU:
	m.StepsLeft = b - 1
	cJ = Fn4745(m, H, aH)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cK = m.G1
	if cK == bf {
		bh = H
		bi = aH
		bj = bf
		goto f
	}
	bg = cJ
	goto aV
aW:
	aI = bg
	goto d
C:
	bm = f - 1
	if bm != 0 {
		y = bm
		d = V
		goto e
	}
	R = 0
	as = g
	at = c
	au = V
	av = G
	aw = h
	goto c
D:
	bn = base.B2i32(y != 1)
	if y != 1 {
		R = y
		as = g
		at = c
		au = d
		av = bn
		aw = h
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	q = cY
	W = c + 20
	z = bn
	goto E
F:
	m.StepsLeft = b - 1
	c0 = Fn1243(m, W, -15)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = q
		j = W
		k = c
		l = d
		n = z
		o = h
		p = 2
		goto a
	}
	X = c0
	goto G
H:
	if X != 0 {
		bL = q
		ap = X
		aq = c
		aT = d
		aU = z
		aV = h
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = c3 | 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	aJ = bo
	goto I
J:
	m.StepsLeft = b - 1
	Fn1377(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = q
		j = aJ
		k = c
		l = d
		n = z
		o = h
		p = 3
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	Y = base.B2i32(d == 2)
	goto M
N:
	if Y != 0 {
		bq = Y
		ab = z
		goto R
	}
	Z = c + 136
	aa = c + 132
	goto O
P:
	m.StepsLeft = b - 1
	c9 = Fn5064(m, d, aa, Z, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = q
		j = Z
		k = c
		l = d
		n = aa
		o = h
		p = 4
		goto a
	}
	bp = c9
	goto Q
S:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ac = base.B2i32(dc == 0)
	goto T
U:
	if ac != 0 {
		bz = ac
		ai = d
		aj = ab
		ak = h
		goto ae
	}
	ad = s + 12
	goto V
W:
	df = m.G1
	if df == 2 {
		goto aX
	}
	ae = d
	aK = ad
aY:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aZ
	}
	bs = 0
a0:
	if base.B2i32(dm == 0)|base.B2i32(bs == 0) != 0 {
		goto a1
	}
	bu = ae
a2:
	dw = m.G1
	if dw == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G1
	if dG == 1 {
		i = q
		j = ad
		k = c
		l = d
		n = ab
		o = h
		p = 5
		goto a
	}
	I = bw
	goto X
aX:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(br)))
	dl = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ae = dk
	aK = dl
	goto aY
a4:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bt
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aK
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	bw = 0
	goto g
aZ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bs = dt
	goto a0
a1:
	bt = 0
	m.StepsLeft = b - 1
	du = Fn8358(m, ae, aK, bt)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto a4
	}
	bu = du
	goto a2
a3:
	bw = bu
	goto g
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = I
	dI = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	af = dM
	ag = dL
	ah = dJ
	goto Z
aa:
	m.StepsLeft = b - 1
	dO = Fn8360(m, ah, ag, I, af)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = q
		j = af
		k = c
		l = I
		n = ag
		o = ah
		p = 6
		goto a
	}
	aL = dO
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aL
	bx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bx
	by = bx
	goto ad
af:
	dS = *(*int32)(unsafe.Add(a, _consts[14]))
	J = dS
	goto ag
ah:
	aM = 0
	dU = m.G1
	if dU == 2 {
		goto a5
	}
	aN = q
	am = J
	bA = aM
	bB = aM
a6:
	d3 = m.G1
	if d3 == 2 {
		goto a7
	}
	bC = aM
a8:
	ea = m.G1
	if ea == 0 {
		goto a9
	}
	aP = bA
	aQ = bB
ba:
	ec = m.G1
	bE = 0
	if base.B2i32(ec == bE)|base.B2i32(bC == bE) != 0 {
		goto bb
	}
	bG = am
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ep = m.G1
	if ep == 1 {
		i = q
		j = J
		k = c
		l = ai
		n = aj
		o = ak
		p = 7
		goto a
	}
	aR = bH
	goto ai
a5:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(al)))
	d0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aN = dZ
	am = d0
	bA = d2
	bB = d1
	goto a6
be:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bF
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aN
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aP
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	bH = 0
	goto h
a7:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bC = d9
	goto a8
a9:
	eb = m.G0
	aO = eb - 16
	m.G0 = aO
	bD = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bD
	aP = bD
	aQ = aO
	goto ba
bb:
	bF = 0
	m.StepsLeft = b - 1
	ed = Fn8635(m, aP, aN, am, bF)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto be
	}
	bG = ed
	goto bc
bd:
	m.G0 = aQ + 16
	bH = bG
	goto h
aj:
	ao = aR
	goto ak
al:
	if ao != 0 {
		bK = ao
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	bI = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	aS = bI
	goto am
an:
	m.StepsLeft = b - 1
	et = Fn4146(m, 928, r, 0, 2, s)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = aS
		j = J
		k = c
		l = ai
		n = aj
		o = ak
		p = 8
		goto a
	}
	bJ = et
	goto ao
aq:
	m.G0 = s + 16
	m.StepsLeft = b
	return r
ar:
	m.StepsLeft = b - 1
	Fn4020(m, r, 16879315)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		i = K
		j = L
		k = N
		l = O
		n = P
		o = Q
		p = 9
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	eA = *(*int32)(unsafe.Add(a, uint32(aq)+44))
	ar = eA
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1350(m, ap, ar)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		i = ar
		j = ap
		k = aq
		l = aT
		n = aU
		o = aV
		p = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aW = 1
	m.StepsLeft = b - 1
	Fn8601(m, R, aW, aW)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == aW {
		i = R
		j = as
		k = at
		l = au
		n = av
		o = aw
		p = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bI, bJ, bK, bL, bM, s, bN, bO, bP, bQ, bR, bS, bT, g, d int32
	var aM, aN, H, ag, A, bU, bV, bW, bX, bY, bZ, b0, h, b1, b2, aO int32
	var ah, b, b3, aP, b4, I, J, b5, aQ, aR, b6, b7, b8, b9, ca, cb int32
	var cc, r, cd, ce, cf, cg, ch, ci, cj, aS, ck, aT, cl, cm, cn, aU int32
	var co, cp, aV, aW, cq, cr, cs, ct, cu, cv, aX, cw, cx, cy, cz, cA int32
	var aY, cB, B, cC, ai, cD, cE, cF, K, C, D, cG, cH, aZ, cI, aj int32
	var cJ, L, a0, a1, a2, a3, a4, a5, a6, a7, ak, e, f, i, t, cK int32
	var cL, N, cM, al, cN, cO, cP, cQ, cR, a8, cS, cT, O, a9, cU, cV int32
	var cW, cX, cY, cZ, c0, ba, c1, bb, u, bc, c2, c3, c4, bd, c5, c6 int32
	var am, c7, be, c8, c9, da, db, dc, dd, de, bf, df, dg, dh, bg, di int32
	var an, dj, dk, ao, dl, dm, dn, do, dp, bh, dq, dr, bi, ap, ds, dt int32
	var du, dv, dw, dx, dy, bj, dz, dA, aq, dB, bk, dC, dD, P, dE, bl int32
	var dF, dG, ar, as, dH, dI, dJ, dK, dL, dM, bm, dN, dO, dP, bn, dQ int32
	var at, dR, bo, au, dS, av, dT, dU, dV, dW, dX, bp, dY, dZ, bq, br int32
	var d0, d1, d2, d3, d4, d5, d6, bs, d7, d8, Q, d9, aw, bt, ea, eb int32
	var ax, ay, R, ec, bu, ed, ee, az, ef, bv, eg, eh, bw, S, ei, ej int32
	var ek, el, em, en, eo, bx, ep, eq, er, aA, es, aB, et, aC, by, T int32
	var E, v, eu, ev, ew, U, ex, ey, ez, bz, V, W, eA, aD, eB, eC int32
	var eD, eE, eF, x, eG, eH, eI, eJ, eK, eL, aE, aF, aG, X, bA, bB int32
	var eM, eN, eO, eP, eQ, eR, eS, bC, eT, eU, aH, bD, aI, aJ, eV, bE int32
	var eW, eX, bF, eY, eZ, e0, e1, e2, e3, e4, y, e5, e6, e7, bG, e8 int32
	var aK, e9, F, bH, fa, Y, fb, fc, fd, fe, Z, ff, fg, fh, aa, ab int32
	var G, ac, ad, ae, fi, aL, fj, fk, j, k, l, n, o, p, q, fl int32
	var fm, fn, fo, fp, fq, w, fr, fs, ft int32
	var af int64
	z = 0
	bI = m.G1
	if bI == 2 {
		goto k
	}
	g = l0
	d = l1
	aM = l2
	aN = z
	H = z
	ag = z
	A = z
l:
	bU = m.G1
	if bU == 2 {
		goto m
	}
	h = z
n:
	b1 = m.G1
	if b1 == 0 {
		goto o
	}
	ah = aM
	b = aN
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	I = ah
	J = ag
r:
	b5 = m.G1
	aQ = 0
	if base.B2i32(b5 == aQ)|base.B2i32(h == aQ) != 0 {
		goto s
	}
	B = H
t:
	cC = m.G1
	if cC != 0 {
		goto u
	}
	ai = base.B2i32(B != 2)
v:
	cD = m.G1
	if cD == 0 {
		goto w
	}
	K = ai
	C = J
	D = A
x:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	aj = B
z:
	cJ = m.G1
	if cJ != 0 {
		goto A
	}
	L = g - 1
	if L == 0 {
		aa = L
		ab = d
		G = K
		ac = aj
		ad = C
		ae = D
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a0 == 10 {
		goto B
	}
	a1 = a0
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a2 == 10 {
		goto D
	}
	a3 = a2
E:
	a4 = L
	a5 = a3
	a6 = a1
	a7 = L
F:
	ak = a4
	e = a5
	f = a6
	i = D
	t = a7
G:
	cK = m.G1
	if cK == 0 {
		goto H
	}
	N = ak
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
	an = N
K:
	dj = m.G1
	if dj == 0 {
		goto L
	}
M:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
	at = an
O:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	au = at
Q:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	aB = au
S:
	et = m.G1
	if et == 0 {
		goto T
	}
	T = aB
	E = d
	v = t
U:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	U = T
W:
	ex = m.G1
	if ex == 0 {
		goto X
	}
	V = U
	W = E
Y:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
	aK = V
aa:
	e9 = m.G1
	if e9 == 0 {
		goto ab
	}
	F = aK
	bH = W
ac:
	fa = m.G1
	if fa != 0 {
		goto ad
	}
	Y = b + 24
ae:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
ag:
	fd = m.G1
	if fd == 0 {
		goto ah
	}
	Z = Y
ai:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(h == 8) != 0 {
		goto aj
	}
ak:
	fh = m.G1
	if fh == 0 {
		goto al
	}
	aa = F
	ab = Z
	G = v
	ac = e
	ad = f
	ae = i
b:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 9) != 0 {
		goto am
	}
an:
	fk = m.G1
	if fk == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 28
	bM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = bN
	d = bT
	aM = bO
	aN = bP
	H = bQ
	ag = bR
	A = bS
	goto l
a:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = q
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 28
	m.StepsLeft = c
	return 0
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	h = b0
	goto n
o:
	b2 = m.G0
	aO = b2 - 176
	m.G0 = aO
	ah = base.B2i32(0 < g)
	b = aO
	goto p
q:
	if ah != 0 {
		aP = 2
		b4 = *(*int32)(unsafe.Add(a, uint32(g<<(uint(aP)%32)+d-4)))
		I = b4
		J = aP
		goto r
	}
	aa = g
	ab = d
	G = g
	ac = H
	ad = ag
	ae = A
	goto b
s:
	aR = 0
	b6 = m.G1
	if b6 == 2 {
		goto ap
	}
	r = I
aq:
	cd = m.G1
	if cd == 2 {
		goto ar
	}
	aS = aR
as:
	ck = m.G1
	if ck != 0 {
		goto at
	}
	aT = base.B2i32(r == 0)
au:
	cl = m.G1
	if cl == 0 {
		goto av
	}
aw:
	cn = m.G1
	aU = 0
	if base.B2i32(cn == aU)|base.B2i32(aS == aU) != 0 {
		goto ax
	}
	aV = r
ay:
	aW = aV
az:
	cq = m.G1
	if cq == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cB = m.G1
	if cB == 1 {
		j = g
		k = d
		l = I
		n = H
		o = J
		p = A
		q = 0
		goto a
	}
	B = aY
	goto t
ap:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	r = cc
	goto aq
aB:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aX
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = r
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + aX
	aY = 0
	goto e
ar:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aS = cj
	goto as
at:
	aT = aR
	goto au
av:
	if aT != 0 {
		goto f
	}
	if r&3 != 0 {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 == 8 {
		aW = r
		goto az
	}
f:
	goto aw
ax:
	m.StepsLeft = c - 1
	co = Fn6096(m, r, 8, 16857692, 3409)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aB
	}
	aV = co
	goto ay
aA:
	aY = aW
	goto e
u:
	ai = I
	goto v
w:
	if ai != 0 {
		cE = *(*int32)(unsafe.Add(a, _consts[16]))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = cE
		cF = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = cF
		K = 0
		C = b + 24
		D = b + 12
		goto x
	}
	ak = g
	e = 2
	f = J
	i = A
	t = g
	goto G
y:
	m.StepsLeft = c - 1
	cH = Fn3477(m, B, C, 2, D)
	a = m.M
	c = m.StepsLeft
	aZ = 1
	cI = m.G1
	if cI == aZ {
		j = g
		k = d
		l = K
		n = B
		o = C
		p = D
		q = aZ
		goto a
	}
	aj = cH
	goto z
A:
	a4 = g
	a5 = aj
	a6 = C
	a7 = K
	goto F
B:
	a1 = 2
	goto C
D:
	a3 = 2
	goto E
H:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL
	if t != 1 {
		aa = ak
		ab = d
		G = t
		ac = e
		ad = f
		ae = i
		goto b
	}
	N = b + 20
	goto I
J:
	al = 0
	cN = m.G1
	if cN == 2 {
		goto aC
	}
	O = N
	a9 = al
aD:
	cU = m.G1
	if cU == 2 {
		goto aE
	}
	ba = al
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aG
	}
	u = a9
	bc = al
aH:
	c2 = m.G1
	if c2 == 0 {
		goto aI
	}
aJ:
	c4 = m.G1
	bd = 0
	if base.B2i32(c4 == bd)|base.B2i32(ba == bd) != 0 {
		goto aK
	}
	am = u
aL:
	c7 = m.G1
	if c7 == 0 {
		goto aM
	}
aN:
	be = am
aO:
	c8 = m.G1
	if c8 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	di = m.G1
	if di == 1 {
		j = N
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 2
		goto a
	}
	an = bg
	goto K
aC:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(a8)))
	cT = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	O = cS
	a9 = cT
	goto aD
aQ:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = O
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = u
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	bg = 0
	goto g
aE:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ba = c0
	goto aF
aG:
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	u = bb
	bc = base.B2i32(bb == 0)
	goto aH
aI:
	if bc != 0 {
		goto h
	}
	if u&3 != 0 {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c3&31 == 5 {
		be = u
		goto aO
	}
h:
	goto aJ
aK:
	m.StepsLeft = c - 1
	c5 = Fn6094(m, u, 5, 16860765, 3377)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aQ
	}
	am = c5
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(O))) = am
	goto aN
aP:
	bg = be
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 2
	goto M
N:
	ao = 0
	dl = m.G1
	if dl == 2 {
		goto aR
	}
	bi = ao
	ap = ao
aS:
	ds = m.G1
	if ds == 2 {
		goto aT
	}
	bj = ao
aU:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
	aq = bi
aW:
	dB = m.G1
	bk = 0
	if base.B2i32(dB == bk)|base.B2i32(bj == bk) != 0 {
		goto aX
	}
	P = ap
aY:
	dE = m.G1
	if dE == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dQ = m.G1
	if dQ == 1 {
		j = an
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 3
		goto a
	}
	at = bn
	goto O
aR:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(bh)))
	dr = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = dq
	ap = dr
	goto aS
a0:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aq
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ap
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bn = 0
	goto i
aT:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bj = dy
	goto aU
aV:
	dA = *(*int32)(unsafe.Add(a, _consts[18]))
	aq = dA
	goto aW
aX:
	m.StepsLeft = c - 1
	dC = Fn4473(m, aq, 24, 18084512)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto a0
	}
	P = dC
	goto aY
aZ:
	bl = P + 20
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if dF&1 == 0 {
		goto a1
	}
	ar = bl
a2:
	as = ar + 16
	*(*int32)(unsafe.Add(a, uint32(ar+20))) = as
	*(*int32)(unsafe.Add(a, uint32(as))) = as
	bn = P
	goto i
a1:
	dG = *(*int32)(unsafe.Add(a, uint32(bl)))
	ar = dG
	goto a2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 919
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 17924568
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 930
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	au = bo
	goto Q
R:
	av = 0
	dT = m.G1
	if dT == 2 {
		goto a3
	}
	bq = av
	br = av
a4:
	d0 = m.G1
	if d0 == 2 {
		goto a5
	}
	bs = av
a6:
	d7 = m.G1
	if d7 == 0 {
		goto a7
	}
	Q = br
a8:
	d9 = m.G1
	if d9 == 0 {
		goto a9
	}
	ay = bq
	R = Q
ba:
	ec = m.G1
	bu = 0
	if base.B2i32(ec == bu)|base.B2i32(bs == bu) != 0 {
		goto bb
	}
	az = ay
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
	bw = R
be:
	S = bw
c:
	ei = m.G1
	if ei == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	es = m.G1
	if es == 1 {
		j = au
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 4
		goto a
	}
	aB = aA
	goto S
a3:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 8
	dX = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(bp)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	bq = dZ
	br = dY
	goto a4
bg:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = R
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = ay
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	aA = 0
	goto d
a5:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bs = d6
	goto a6
a7:
	d8 = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = d8
	goto a8
a9:
	if Q != 0 {
		S = Q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, _consts[20]))
	if !(0 <= aw) {
		ay = aw
		R = 0
		goto ba
	}
	bt = aw & 16777215
	ea = *(*int32)(unsafe.Add(a, _consts[21]))
	if bt < ea {
		goto bh
	}
	ax = 0
bi:
	*(*int32)(unsafe.Add(a, _consts[19])) = ax
	aA = ax
	goto d
bh:
	eb = *(*int32)(unsafe.Add(a, uint32(bt<<4)+uint32(_consts[22])))
	ax = eb
	goto bi
bb:
	m.StepsLeft = c - 1
	ed = Fn3614(m)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bg
	}
	az = ed
	goto bc
bd:
	if az < 0 {
		S = R
		goto c
	}
	bv = az & 16777215
	eg = *(*int32)(unsafe.Add(a, _consts[21]))
	if eg <= bv {
		S = 0
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bv<<4)+uint32(_consts[22])))
	bw = eh
	goto be
bf:
	aA = S
	goto d
T:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if e == 2 {
		goto bj
	}
	aC = e >> 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	if f != 2 {
		goto bl
	}
	by = 0
bm:
	T = aC
	E = b + 44
	v = by
	goto U
bj:
	aC = -1
	goto bk
bl:
	by = f >> 1
	goto bm
V:
	m.StepsLeft = c - 1
	ev = Fn1231(m, E, T, -15, 8, v, 16949932, 56)
	a = m.M
	c = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		j = T
		k = E
		l = v
		n = e
		o = f
		p = i
		q = 5
		goto a
	}
	U = ev
	goto W
X:
	if U != 0 {
		F = U
		bH = E
		goto ac
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ez | 1
	bz = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	V = b + 12
	W = bz
	goto Y
Z:
	aD = 0
	eB = m.G1
	if eB == 2 {
		goto bn
	}
	aE = 931
	aF = V
	aG = 932
	X = W
	bA = aD
	bB = aD
bo:
	eM = m.G1
	if eM == 2 {
		goto bp
	}
	bC = aD
bq:
	eT = m.G1
	if eT == 0 {
		goto br
	}
	aI = bA
	aJ = bB
bs:
	eV = m.G1
	bE = 0
	if base.B2i32(eV == bE)|base.B2i32(bC == bE) != 0 {
		goto bt
	}
	bF = X
bu:
	eY = m.G1
	if eY == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e8 = m.G1
	if e8 == 1 {
		j = V
		k = W
		l = v
		n = e
		o = f
		p = i
		q = 6
		goto a
	}
	aK = bG
	goto aa
bn:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 24
	eF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(x)))
	eH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aE = eG
	aF = eH
	aG = eI
	X = eJ
	bA = eL
	bB = eK
	goto bo
bw:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aI
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 24
	bG = 0
	goto j
bp:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bC = eS
	goto bq
br:
	eU = m.G0
	aH = eU - 16
	m.G0 = aH
	bD = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bD
	aI = bD
	aJ = aH
	goto bs
bt:
	m.StepsLeft = c - 1
	eW = Fn4149(m, aI, aE, aF, aG, X)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto bw
	}
	bF = eW
	goto bu
bv:
	m.G0 = aJ + 16
	bG = bF
	goto j
ab:
	m.G0 = b + 176
	m.StepsLeft = c
	return aK
ad:
	Y = bH
	goto ae
af:
	m.StepsLeft = c - 1
	Fn1385(m, Y)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		j = F
		k = Y
		l = v
		n = e
		o = f
		p = i
		q = 7
		goto a
	}
	goto ag
ah:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = fe
	goto ai
aj:
	m.StepsLeft = c - 1
	Fn1350(m, F, Z)
	a = m.M
	c = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		j = F
		k = Z
		l = v
		n = e
		o = f
		p = i
		q = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aL = 1
	m.StepsLeft = c - 1
	Fn8601(m, G, aL, aL)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == aL {
		j = aa
		k = ab
		l = G
		n = ac
		o = ad
		p = ae
		q = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1762(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aQ, aR, aS, aT, aU, j, aV, aW, aX, aY, aZ, a0, a1, b, Q int32
	var ad, R, S, ae, T, a2, a3, a4, a5, a6, a7, a8, k, a9, af, ba int32
	var D, U, bb, ag, ah, ai, l, aj, ak, n, g, bc, al, am, bd, E int32
	var V, e, be, an, d, F, bf, bg, bh, ao, bi, ap, bj, z, bk, aq int32
	var bl, ar, bm, bn, bo, bp, G, bq, br, H, bs, bt, as, bu, W, bv int32
	var bw, bx, by, bz, at, au, av, bA, bB, I, bC, bD, X, bE, aw, Y int32
	var bF, ax, Z, ay, az, aA, A, q, h, bG, aB, J, aC, aD, aE, aF int32
	var aG, bH, bI, aH, aI, aJ, K, B, aK, L, bJ, o, r, bK, aa, f int32
	var C, bL, bM, bN, bO, bP, bQ, N, bR, aL, bS, bT, bU, bV, bW, O int32
	var bX, bY, P, bZ, b0, b1, ab, b2, b3, b4, b5, b6, aM, aN, aO, aP int32
	var b7, b8, ac, b9, ca, cb, s, t, u, v, w, x, y, cc, cd, ce int32
	var cf, cg, ch, p, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq int64
	_, _, _, _ = bw, by, b3, b5
	i = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	b = l0
	Q = i
	ad = i
	R = i
	S = i
	ae = i
	T = i
f:
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	k = i
h:
	a9 = m.G1
	if a9 == 0 {
		goto i
	}
	D = ad
	U = ae
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	ag = D
	ah = T
l:
	ai = Q
	l = ag
	aj = R
	ak = S
	n = U
	g = ah
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bc = m.G1
	if bc == 0 {
		goto n
	}
	E = ai
	V = aj
	e = ak
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	d = E
	F = V
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	z = F
s:
	bk = m.G1
	if z != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	G = z
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	H = G
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	W = H
C:
	bv = m.G1
	if bv == 0 {
		goto D
	}
	au = W
E:
	av = au
F:
	bA = m.G1
	if bA == 0 {
		goto G
	}
	I = av
H:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 2) != 0 {
		goto I
	}
J:
	X = I
K:
	bE = m.G1
	if bE == 0 {
		goto L
	}
	aw = d
	Y = X
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	az = aw
	aA = g
O:
	A = az
	q = Y
	h = aA
b:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	aE = A
	aF = l
	aG = n
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	aH = aF
S:
	aI = aE
	aJ = aH
	K = q
	B = e
	aK = aG
	L = h
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	aa = aI
	f = aJ
	C = aK
V:
	bL = m.G1
	if bL == 0 {
		goto W
	}
	N = aa
X:
	bR = m.G1
	if N != 0 {
		goto Y
	}
	aL = 1
Z:
	if aL != 0 {
		goto aa
	}
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	O = N
ad:
	bX = m.G1
	if bX == 0 {
		goto ae
	}
	P = O
af:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 4) != 0 {
		goto ag
	}
	ab = B
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	aN = P
aj:
	aO = aN
	aP = ab
ak:
	b7 = m.G1
	if b7 == 0 {
		goto al
	}
	ac = aO
am:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 5) != 0 {
		goto an
	}
c:
	cb = m.G1
	if cb == 0 {
		goto ao
	}
d:
	m.StepsLeft = c
	return
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = aV
	Q = aW
	ad = aX
	R = a1
	S = aZ
	ae = aY
	T = a0
	goto f
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = y
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = x
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 28
	m.StepsLeft = c
	return
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	k = a8
	goto h
i:
	af = 2
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = base.B2i32(af < ba)
	U = af
	goto j
k:
	if D != 0 {
		ag = 36
		ah = 2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	aI = Q
	aJ = D
	K = R
	B = S
	aK = U
	L = T
	goto T
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = l + al
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	E = bd
	V = al
	e = am - 4
	goto o
p:
	if E != 0 {
		aw = E
		Y = V
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	d = an
	F = base.B2i32(an == 0)
	goto q
r:
	if F != 0 {
		X = F
		goto K
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(bg) <= uint32(d) {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bh) <= uint32(d) {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(bi)) {
		ap = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		A = d
		q = ap
		h = g
		goto b
	}
ap:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+552))
	z = base.B2i32(bj == 0)
	goto s
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = ao
	h = g
	goto b
t:
	aq = bk
	goto u
v:
	bl = m.G1
	ar = 0
	if base.B2i32(bl == ar)|base.B2i32(k == ar) != 0 {
		goto ar
	}
as:
	bn = m.G1
	if bn == 0 {
		goto at
	}
	goto w
ar:
	m.StepsLeft = c - 1
	Fn1663(m, b, d)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		s = d
		t = l
		u = z
		v = e
		w = n
		x = g
		y = 0
		goto a
	}
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = z
	h = g
	goto b
x:
	bp = *(*int32)(unsafe.Add(a, _consts[23]))
	G = base.B2i32(bp == 0)
	goto y
z:
	if G != 0 {
		av = G
		goto F
	}
	br = *(*int32)(unsafe.Add(a, _consts[24]))
	H = br
	goto A
B:
	m.StepsLeft = c - 1
	bt = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	as = 1
	bu = m.G1
	if bu == as {
		s = d
		t = l
		u = H
		v = e
		w = n
		x = g
		y = as
		goto a
	}
	W = bt
	goto C
D:
	bw = 18699368
	bx = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bx - W
	by = 18699404
	bz = *(*int32)(unsafe.Add(a, _consts[26]))
	at = bz - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = at
	au = at
	goto E
G:
	bB = *(*int32)(unsafe.Add(a, _consts[27]))
	I = bB
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[I].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		s = d
		t = l
		u = I
		v = e
		w = n
		x = g
		y = 2
		goto a
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = d
	q = X
	h = g
	goto b
N:
	ax = base.B2i32(n <= g)
	if ax == 0 {
		goto au
	}
	ay = ax
av:
	az = ay
	aA = g + 1
	goto O
au:
	Z = Y + g<<4
	cl = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = cm
	ay = Z
	goto av
P:
	aB = l + 16
	J = n + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = base.B2i32(J < aC)
	if J < aC {
		ai = aD
		l = aB
		aj = q
		ak = e
		n = J
		g = h
		goto m
	}
	aE = aD
	aF = aB
	aG = J
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	bI = base.B2i32(2 < h)
	if 2 < h {
		goto d
	}
	aH = bI
	goto S
U:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = b + 484
	if o == r {
		goto d
	}
	cn = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(r))) = cq
	bK = *(*int32)(unsafe.Add(a, uint32(b)+380))
	aa = base.B2i32(uint32(bK) <= uint32(o))
	f = o
	C = r
	goto V
W:
	if aa != 0 {
		goto aw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bM) <= uint32(f) {
		goto ax
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bO)) {
		bP = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = bP
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		goto c
	}
aw:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	N = base.B2i32(bQ == 0)
	goto X
ax:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	goto c
Y:
	aL = bR
	goto Z
aa:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(k == 3) != 0 {
		goto ay
	}
az:
	bU = m.G1
	if bU == 0 {
		goto c
	}
	goto ab
ay:
	m.StepsLeft = c - 1
	Fn1663(m, b, f)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		s = N
		t = f
		u = K
		v = B
		w = C
		x = L
		y = 3
		goto a
	}
	goto az
ac:
	bW = *(*int32)(unsafe.Add(a, _consts[23]))
	O = base.B2i32(bW == 0)
	goto ad
ae:
	if O != 0 {
		aO = O
		aP = B
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, _consts[24]))
	P = bY
	goto af
ag:
	m.StepsLeft = c - 1
	b0 = m.T0[P].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		s = P
		t = f
		u = K
		v = B
		w = C
		x = L
		y = 4
		goto a
	}
	ab = b0
	goto ah
ai:
	b3 = 18699368
	b4 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = b4 - ab
	b5 = 18699404
	b6 = *(*int32)(unsafe.Add(a, _consts[26]))
	aM = b6 - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = aM
	aN = aM
	goto aj
al:
	b8 = *(*int32)(unsafe.Add(a, _consts[27]))
	ac = b8
	goto am
an:
	m.StepsLeft = c - 1
	m.T0[ac].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		s = ac
		t = f
		u = K
		v = aP
		w = C
		x = L
		y = 5
		goto a
	}
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	goto d
}
func Fn1828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, r, s, f, aI int32
	var aJ, bu, bv, bw, bx, by, bz, bA, e, bB, aK, bC, w, p, bD, bE int32
	var aL, bF, bG, al, bH, J, bI, aM, aN, K, S, bJ, bK, aO, bL, L int32
	var bM, bN, aP, bO, x, T, bP, aQ, bQ, bR, bS, bT, bU, bV, bW, c int32
	var U, N, am, bX, V, bY, bZ, y, D, b0, b1, b2, W, b3, b4, aR int32
	var b5, q, an, b6, aS, aT, ao, b7, b8, aU, b9, aV, aW, ca, cb, cc int32
	var cd, ce, ap, O, aX, aq, cf, cg, P, E, ch, ci, cj, X, ck, aY int32
	var cl, ar, F, z, cm, cn, co, t, cp, as, cq, Q, cr, cs, ct, cu int32
	var Y, cv, at, cw, cx, cy, cz, cA, aZ, cB, cC, d, Z, cD, cE, cF int32
	var cG, cH, cI, cJ, a0, cK, cL, aa, a1, cM, cN, a2, ab, cO, a3, cP int32
	var au, av, aw, cQ, a4, cR, cS, a5, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var a6, c1, c2, c3, ax, c4, ay, c5, ac, ad, R, a7, a8, c6, c7, az int32
	var a9, ba, ae, af, aA, c8, c9, da, aB, db, aC, aD, aE, bb, bc, dc int32
	var aF, dd, de, df, bd, G, dg, g, h, i, j, k, l, dh, di, dj int32
	var dk, dl, dm, A, dn, do, dp int32
	var dq, H, dr, ag, aG, be, bf, ah, ai, ds, B, bg, dt, aj, bh, n int64
	var du, I, dv, bi, C, u, aH, bj, o float64
	ak = 0
	bk = m.G1
	if bk == 2 {
		goto f
	}
	r = l0
	s = l1
	f = l2
	aI = ak
	aJ = ak
	H = 0
	I = float64(0)
g:
	bu = m.G1
	if bu == 2 {
		goto h
	}
	e = ak
i:
	bB = m.G1
	if bB == 0 {
		goto j
	}
	w = aI
	p = aJ
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	ag = H
m:
	bE = m.G1
	aL = 0
	if base.B2i32(bE == aL)|base.B2i32(e == aL) != 0 {
		goto n
	}
	al = r
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	J = al
	aG = ag
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	K = s
	S = w
	ah = aG
	C = I
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	L = f
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	x = J
	T = K
w:
	bP = m.G1
	if T != 0 {
		goto x
	}
	aQ = 1
y:
	if aQ != 0 {
		goto z
	}
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
d:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	c = x
	U = T
	N = L
	am = S
	ai = ah
	u = C
D:
	bX = m.G1
	if bX != 0 {
		goto E
	}
	V = base.B2i32(am&1024 == 0)
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	y = U
	D = V
H:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	W = N
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	q = W
	an = p
L:
	b6 = m.G1
	if b6|an == 0 {
		goto M
	}
	ao = an
N:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	aU = ao
Q:
	b9 = m.G1
	if b9 == 0 {
		goto R
	}
	ap = y
	O = q
	aX = D
	aq = aU
S:
	cf = m.G1
	if cf == 0 {
		goto T
	}
	P = ap
	E = aX
	B = ai
U:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	X = O
W:
	ck = m.G1
	if ck == 0 {
		goto X
	}
	ar = P
	F = X
	z = aq
Y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	t = ar
aa:
	cp = m.G1
	if cp == 0 {
		goto ab
	}
	Q = E
ac:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	Y = c
ag:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
	ay = Y
ai:
	c5 = m.G1
	if c5 == 0 {
		goto aj
	}
	ac = ay
	ad = t
	R = F
	a7 = Q
	a8 = z
	bg = B
	aH = u
ak:
	c6 = m.G1
	if c6 == 0 {
		goto al
	}
	ae = R
	af = a7
	aA = a8
	aj = bg
am:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
	aB = ac
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	aC = aB
	aD = ad
	aE = ae
	bb = af
	bc = aA
	bh = aj
	bj = aH
aq:
	dc = m.G1
	if dc != 0 {
		goto ar
	}
	aF = aD - 1
as:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
	bd = aE
au:
	G = bd
b:
	dg = m.G1
	if dg == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 36
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dq = *(*int64)(unsafe.Add(a, uint32(v)+20))
	du = *(*float64)(unsafe.Add(a, uint32(v)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	r = bp
	s = bt
	f = bq
	aI = br
	aJ = bs
	H = dq
	I = du
	goto g
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(A)+20)) = n
	*(*float64)(unsafe.Add(a, uint32(A)+28)) = o
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 36
	m.StepsLeft = b
	return 0
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	e = bA
	goto i
j:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aK&63)+uint32(_consts[28]))))
	w = aK
	p = bC - 1
	goto k
l:
	switch p {
	case 0:
	case 1:
		J = r
		aG = H
		goto q
	case 2:
		ac = r
		ad = s
		R = f
		a7 = w
		a8 = p
		bg = H
		aH = I
		goto ak
	case 3:
		c = r
		U = s
		N = f
		am = w
		ai = H
		u = I
		goto D
	default:
		aC = r
		aD = s
		aE = f
		bb = w
		bc = p
		bh = H
		bj = I
		goto aq
	}
	dr = *(*int64)(unsafe.Add(a, uint32(f)))
	ag = dr
	goto m
n:
	m.StepsLeft = b - 1
	bF = Fn1827(m, r, s, ag)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		g = r
		h = s
		i = f
		j = w
		k = p
		n = ag
		o = I
		l = 0
		goto a
	}
	al = bF
	goto o
p:
	m.StepsLeft = b
	return al
r:
	aM = 0
	aN = base.B2i32(w&8 == aM)
	if aN == aM {
		goto aw
	}
	be = *(*int64)(unsafe.Add(a, uint32(f)))
	bf = be
	bi = base.F64_convert_i64_s(be)
ax:
	K = s - 1
	S = aN
	ah = bf
	C = bi
	goto s
aw:
	dv = *(*float64)(unsafe.Add(a, uint32(f)))
	bf = aG
	bi = dv
	goto ax
t:
	m.StepsLeft = b - 1
	bK = Fn1825(m, J, K)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bL = m.G1
	if bL == aO {
		g = J
		h = K
		i = f
		j = S
		k = p
		n = ah
		o = C
		l = aO
		goto a
	}
	L = bK
	goto u
v:
	if L != 0 {
		G = L
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)+100))
	aP = bN + K*40
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+17)))
	x = aP
	T = base.B2i32(bO&144 == 0)
	goto w
x:
	aQ = bP
	goto y
z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 2) != 0 {
		goto ay
	}
az:
	bS = m.G1
	if bS == 0 {
		goto d
	}
	goto A
ay:
	m.StepsLeft = b - 1
	Fn1730(m, x)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = x
		h = T
		i = L
		j = S
		k = p
		n = ah
		o = C
		l = 2
		goto a
	}
	goto az
B:
	bU = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bU)
	goto d
C:
	if base.F64_ne(C, C) != 0 {
		G = 0
		goto b
	}
	bW = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bW)
	*(*float64)(unsafe.Add(a, uint32(x))) = C
	m.StepsLeft = b
	return 0
E:
	V = am
	goto F
G:
	if V != 0 {
		ap = U
		O = N
		aX = V
		aq = p
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	y = U - 1
	D = bZ
	goto H
I:
	m.StepsLeft = b - 1
	b1 = Fn1825(m, c, y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = c
		h = y
		i = N
		j = D
		k = p
		n = ai
		o = u
		l = 3
		goto a
	}
	W = b1
	goto J
K:
	if W != 0 {
		G = W
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aR = b4 + y*40
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+17)))
	q = aR
	an = b5 & 144
	goto L
M:
	aS = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aT = base.B2i32(aS == 0)
	if aS == 0 {
		aU = aT
		goto Q
	}
	ao = aT
	goto N
O:
	m.StepsLeft = b - 1
	Fn1789(m, q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = c
		h = y
		i = q
		j = D
		k = ao
		n = ai
		o = u
		l = 4
		goto a
	}
	goto P
R:
	aV = 0
	if aV < D {
		goto aA
	}
	aW = aV
aB:
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(ca)
	cb = 1040
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+80)))
	*(*uint8)(unsafe.Add(a, uint32(cc+y*40)+18)) = uint8(ce)
	m.StepsLeft = b
	return 0
aA:
	aW = D
	goto aB
T:
	ds = int64(*(*int32)(unsafe.Add(a, uint32(O)+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = ap - 1
	E = cg
	B = ds
	goto U
V:
	m.StepsLeft = b - 1
	ci = Fn1825(m, c, P)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		g = c
		h = P
		i = O
		j = E
		k = aq
		n = B
		o = u
		l = 5
		goto a
	}
	X = ci
	goto W
X:
	if X != 0 {
		G = X
		goto b
	}
	if E != 0 {
		aY = P * 40
		cl = *(*int32)(unsafe.Add(a, uint32(c)+100))
		ar = aY
		F = 0
		z = aY + cl
		goto Y
	}
	m.StepsLeft = b
	return 0
Z:
	m.StepsLeft = b - 1
	cn = Fn1729(m, z, E, B, 0, -1)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = c
		h = ar
		i = F
		j = E
		k = z
		n = B
		o = u
		l = 6
		goto a
	}
	t = cn
	goto aa
ab:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(as)+80)))
	*(*uint8)(unsafe.Add(a, uint32(z)+18)) = uint8(cq)
	if t == 0 {
		G = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = t
	Q = as
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1732(m, Q, t)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		g = c
		h = t
		i = F
		j = Q
		k = z
		n = B
		o = u
		l = 7
		goto a
	}
	goto ae
af:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = cu
	goto ag
ah:
	at = 0
	cw = m.G1
	if cw == 2 {
		goto aC
	}
	d = Y
	Z = t
aD:
	cD = m.G1
	if cD == 2 {
		goto aE
	}
	a0 = at
aF:
	cK = m.G1
	if cK == 0 {
		goto aG
	}
	aa = at
	a1 = at
aH:
	cM = m.G1
	if cM == 0 {
		goto aI
	}
	aw = Z
aJ:
	cQ = m.G1
	a4 = 0
	if base.B2i32(cQ == a4)|base.B2i32(a0 == a4) != 0 {
		goto aK
	}
aL:
	cS = m.G1
	if cS == 0 {
		goto aM
	}
	a5 = aw
aN:
	cT = m.G1
	if cT == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c4 = m.G1
	if c4 == 1 {
		g = Y
		h = t
		i = F
		j = Q
		k = z
		n = B
		o = u
		l = 8
		goto a
	}
	ay = ax
	goto ai
aC:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	d = cB
	Z = cC
	goto aD
aP:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = d
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aw
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	ax = 0
	goto c
aE:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a0 = cJ
	goto aF
aG:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	aa = cL
	a1 = base.B2i32(Z == 3082)
	goto aH
aI:
	if a1|aa&255 == 0 {
		a5 = Z
		goto aN
	}
	cN = base.B2i32(aa&255 == 0)
	if aa&255 == 0 {
		av = cN
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if a2 != 0 {
		av = a2
		goto e
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = ab
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(ab)
	cO = *(*int32)(unsafe.Add(a, uint32(d)+328))
	a3 = cO - 1
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = a3
	if a3 == ab {
		goto aQ
	}
	au = ab
aR:
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(au)
	av = au
e:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 7
	aw = av
	goto aJ
aQ:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	au = cP
	goto aR
aK:
	m.StepsLeft = b - 1
	Fn1732(m, d, 7)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aP
	}
	goto aL
aM:
	ax = 7
	goto c
aO:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ax = a5 & cU
	goto c
aj:
	m.StepsLeft = b
	return ay
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dt = int64(*(*int32)(unsafe.Add(a, uint32(R)+12)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R)+18)))
	a9 = az | 128
	if uint32(az) < 2 {
		goto aS
	}
	ba = a9
aT:
	ae = ba
	af = c7
	aA = a9
	aj = dt
	goto am
aS:
	ba = az
	goto aT
an:
	m.StepsLeft = b - 1
	c9 = Fn1826(m, ac, ad, af, aj, -1, ae)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = ac
		h = ad
		i = ae
		j = af
		k = aA
		n = aj
		o = aH
		l = 9
		goto a
	}
	aB = c9
	goto ao
ap:
	m.StepsLeft = b
	return aB
ar:
	aF = aD
	goto as
at:
	m.StepsLeft = b - 1
	de = Fn1825(m, aC, aF)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = aC
		h = aF
		i = aE
		j = bb
		k = bc
		n = bh
		o = bj
		l = 10
		goto a
	}
	bd = de
	goto au
av:
	m.StepsLeft = b
	return G
}
func Fn1894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aV, aW, aX, aY, aZ, d, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, g, c, h, ah, K, k, p, l, B int32
	var C, n, as, at, S, D, E, bg, bh, bi, bj, bk, bl, bm, o, bn int32
	var bo, au, T, q, bp, av, aw, ai, U, bq, br, ax, V, ay, bs, W int32
	var bt, X, bu, az, Y, bv, aj, F, aA, aB, aC, aD, ak, aE, aF, aG int32
	var al, aH, aI, bw, L, am, aJ, G, H, Z, an, ao, bx, aK, by, bz int32
	var aa, aL, aM, bA, aN, I, N, i, bB, ab, bC, bD, aO, bE, ac, bF int32
	var ad, bG, bH, bI, O, bJ, aP, bK, aQ, ae, j, bL, J, bM, bN, bO int32
	var r, bP, P, bQ, bR, bS, bT, af, bU, ag, bV, bW, bX, aR, bY, ap int32
	var aq, bZ, ar, Q, b0, R, b1, aS, b2, b3, f, b4, b5, b6, b7, b8 int32
	var aT, b9, aU, s, ca, t, u, v, w, x, y, z, cb, cc, cd, ce int32
	var cf, cg, e, ch, ci, cj int32
	A = 0
	aV = m.G1
	if aV == 2 {
		goto i
	}
	g = l0
	c = l1
	h = l2
	ah = l3
	K = l4
	k = l5
	p = l6
	l = l7
	B = l8
	C = l9
	n = l10
	as = A
	at = A
	S = A
	D = A
	E = A
j:
	bg = m.G1
	if bg == 2 {
		goto k
	}
	o = A
l:
	bn = m.G1
	if bn == 0 {
		goto m
	}
	T = as
	q = at
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	Z = ah
	an = T
	ao = S
p:
	bx = m.G1
	aK = 0
	if base.B2i32(bx == aK)|base.B2i32(o == aK) != 0 {
		goto q
	}
r:
	bz = m.G1
	if bz == 0 {
		s = Z
		goto b
	}
	aa = Z
	aL = an
	aM = ao
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
	I = aa
	N = aL
	i = aM
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	ab = I
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	ac = ab
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	ad = ac
A:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	O = ad
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	aP = O
E:
	bK = m.G1
	if bK != 0 {
		goto F
	}
	aQ = 1
G:
	ae = aP
	j = aQ
f:
	bL = m.G1
	if bL != 0 {
		goto H
	}
	J = 0
I:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	r = D
K:
	bP = m.G1
	if bP != 0 {
		goto L
	}
	P = base.B2i32(r == 0)
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	af = J
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	ag = af
Q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(o == 4) != 0 {
		goto R
	}
S:
	bX = m.G1
	if bX == 0 {
		s = ag
		goto b
	}
	aR = ag
T:
	bY = m.G1
	if bY == 0 {
		goto U
	}
	Q = aR
g:
	b0 = m.G1
	if b0|(k|l) == 0 {
		s = Q
		goto b
	}
	R = Q
h:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(o == 5) != 0 {
		goto V
	}
	f = c
W:
	b4 = m.G1
	if b4|f == 0 {
		goto X
	}
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 6) != 0 {
		goto Y
	}
Z:
	b7 = m.G1
	if b7 == 0 {
		goto aa
	}
	aU = R
ab:
	s = aU
b:
	ca = m.G1
	if ca == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + -64
	aZ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+56))
	be = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = a0
	c = bf
	h = a1
	ah = a2
	K = a3
	k = a4
	p = a5
	l = a6
	B = a7
	C = a8
	n = a9
	as = ba
	at = bb
	S = bc
	D = bd
	E = be
	goto j
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = z
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = y
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - -64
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
	au = bo - 16
	m.G0 = au
	T = base.B2i32(c == 0)
	q = au
	goto n
o:
	if T != 0 {
		G = T
		H = S
		goto c
	}
	av = base.B2i32(k == 0)
	if l != 0 {
		goto ad
	}
	aw = 1
ae:
	if aw == 0 {
		G = av
		H = S
		goto c
	}
	ai = 0
	U = base.B2i32(l == ai)
	bq = base.B2i32(U == base.B2i32(p != ai))
	if U == base.B2i32(p != ai) {
		G = bq
		H = U
		goto c
	}
	br = base.B2i32(uint32(h-1001) < 4294966294)
	if uint32(h-1001) < 4294966294 {
		G = br
		H = U
		goto c
	}
	ax = 0
	V = base.B2i32(C == ax)
	ay = V ^ base.B2i32(B == ax)
	if ay != 0 {
		G = ay
		H = V
		goto c
	}
	if c&3 == 0 {
		F = c
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bs == 0 {
		goto af
	}
	W = c + 1
	if W&3 == 0 {
		F = W
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bt == 0 {
		L = W
		goto e
	}
	X = c + 2
	if X&3 == 0 {
		F = X
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bu == 0 {
		L = X
		goto e
	}
	az = 3
	Y = c + az
	if Y&az == 0 {
		F = Y
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bv == 0 {
		L = Y
		goto e
	}
	aj = c + 4
	if aj&3 != 0 {
		L = aj
		goto e
	}
	F = aj
d:
	aA = F - 5
	aB = F - 4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 4
	aD = aA + aC
	ak = aB + aC
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	aF = -2139062144
	if (16843008-aE|aE)&aF == aF {
		aA = aD
		aB = ak
		goto ag
	}
	aG = aD
	al = ak
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 1
	aI = aG + aH
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bw != 0 {
		aG = aI
		al = al + aH
		goto ah
	}
	L = aI
e:
	am = L - c
ai:
	aJ = base.B2i32(am&1073741568 == 0)
	if am&1073741568 == 0 {
		aa = ah
		aL = aJ
		aM = V
		goto s
	}
	G = aJ
	H = V
c:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 194604
	*(*int32)(unsafe.Add(a, uint32(q))) = 16871545
	Z = 21
	an = G
	ao = H
	goto p
ad:
	aw = av
	goto ae
af:
	am = 0
	goto ai
q:
	m.StepsLeft = b - 1
	Fn1658(m, 21, 16913046, q)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		t = c
		u = Z
		v = an
		w = ao
		x = D
		y = E
		z = 0
		goto a
	}
	goto r
t:
	aN = aa & 7
	I = aN - 1
	N = aN
	i = aa & 54003712
	goto u
v:
	switch I {
	case 0, 1, 2:
		ae = I
		j = N
		goto f
	case 3:
		goto aj
	case 4:
	default:
		aP = I
		goto E
	}
	ab = i | 1
	goto w
aj:
	ae = I
	j = 2
	goto f
x:
	m.StepsLeft = b - 1
	bD = Fn1894(m, g, c, h, ab, K, k, p, l, B, C, n)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bE = m.G1
	if bE == aO {
		t = c
		u = ab
		v = N
		w = i
		x = D
		y = E
		z = aO
		goto a
	}
	ac = bD
	goto y
z:
	if ac != 0 {
		s = ac
		goto b
	}
	ad = i | 2
	goto A
B:
	m.StepsLeft = b - 1
	bH = Fn1894(m, g, c, h, ad, K, k, p, l, B, C, n)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		t = c
		u = ad
		v = N
		w = i
		x = D
		y = E
		z = 2
		goto a
	}
	O = bH
	goto C
D:
	if O != 0 {
		s = O
		goto b
	}
	ae = O
	j = 3
	goto f
F:
	aQ = N
	goto G
H:
	J = ae
	goto I
J:
	m.StepsLeft = b - 1
	bN = Fn1896(m, g, c, h, j, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		t = c
		u = J
		v = j
		w = i
		x = D
		y = E
		z = 3
		goto a
	}
	r = bN
	goto K
L:
	P = E
	goto M
N:
	if P != 0 {
		Q = J
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bR&3 != j {
		Q = J
		goto g
	}
	bS = int32(*(*int16)(unsafe.Add(a, uint32(r))))
	if bS != h {
		Q = J
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+208))
	af = base.B2i32(bT == 0)
	goto O
P:
	if af != 0 {
		aR = af
		goto T
	}
	ag = 5
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1737(m, g, 5, 16801112, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		t = c
		u = ag
		v = j
		w = i
		x = r
		y = P
		z = 4
		goto a
	}
	goto S
U:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ap == 0 {
		R = ap
		goto h
	}
	aq = ap
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aq)+152)) = uint8(bZ)
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if ar != 0 {
		aq = ar
		goto ak
	}
	R = ar
	goto h
V:
	aS = 1
	m.StepsLeft = b - 1
	b2 = Fn1896(m, g, c, h, j, aS)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == aS {
		t = c
		u = R
		v = j
		w = i
		x = r
		y = P
		z = 5
		goto a
	}
	f = b2
	goto W
X:
	s = 7
	goto b
Y:
	m.StepsLeft = b - 1
	Fn1785(m, g, f)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		t = f
		u = R
		v = j
		w = i
		x = r
		y = P
		z = 6
		goto a
	}
	goto Z
aa:
	if n != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(h)
	if k != 0 {
		goto an
	}
	aT = p
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aT
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i | b9&3 ^ 2097152
	aU = 0
	goto ab
al:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b8 + 1
	goto am
an:
	aT = k
	goto ao
ac:
	m.G0 = q + 16
	m.StepsLeft = b
	return s
}
func Fn2258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bY, bZ, b0, b1, b2, g, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, c, j, t, d, a9, Y, N, Z, ba, bb, bc, ce, cf, cg int32
	var ch, ci, cj, ck, q, cl, cm, bd, cn, be, co, aa, f, ab, aH, cp int32
	var cq, cr, bf, ac, k, O, cs, ct, bg, ad, cu, bh, cv, cw, H, bi int32
	var ae, af, ag, cx, bj, cy, cz, aI, ah, ai, cA, aj, cB, bk, bl, I int32
	var r, ak, aJ, u, cC, cD, bm, cE, i, cF, cG, J, bn, cH, cI, al int32
	var cJ, bo, cK, cL, cM, cN, cO, aK, cP, cQ, cR, am, P, aL, cS, cT int32
	var cU, cV, cW, cX, cY, aM, cZ, bp, c0, c1, l, c2, c3, bq, c4, c5 int32
	var c6, c7, br, bs, c8, c9, da, db, dc, dd, aN, de, df, dg, aO, dh int32
	var aP, di, v, dj, bt, dk, dl, an, dm, aQ, dn, do, dp, dq, dr, Q int32
	var ds, dt, du, dv, n, e, R, bu, dw, dx, dy, dz, dA, dB, dC, ao int32
	var dD, bv, dE, s, bw, dF, dG, dH, dI, dJ, bx, dK, dL, K, dM, by int32
	var dN, bz, dO, dP, dQ, ap, bA, dR, dS, dT, aR, aS, dU, bB, S, dV int32
	var bC, aT, aU, aV, aW, dW, dX, dY, dZ, d0, d1, T, d2, d3, d4, aX int32
	var d5, bD, aq, ar, d6, as, at, d7, au, bE, av, bF, d8, bG, d9, bH int32
	var bI, aw, aY, aZ, ea, bJ, ax, ay, bK, bL, bM, bN, bO, o, bP, w int32
	var L, U, eb, bQ, bR, ec, bS, a0, az, a1, aA, aB, aC, ed, bT, bU int32
	var x, V, y, z, W, ee, bV, aD, X, ef, eg, aE, eh, ei, ej, ek int32
	var a2, el, em, aF, en, eo, a3, aG, a4, a5, a6, a7, ep, eq, er, A int32
	var B, C, D, E, F, G, es, et, eu, ev, ew, ex, h, ey, ez, eA int32
	var eB, bW, a8, bX int64
	_ = ei
	p = 0
	bY = m.G1
	if bY == 2 {
		goto n
	}
	c = l0
	j = l1
	t = l2
	d = l3
	a9 = p
	Y = p
	N = p
	Z = p
	ba = p
	bb = p
	bc = p
o:
	ce = m.G1
	if ce == 2 {
		goto p
	}
	q = p
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	aa = a9
	f = ba
	ab = bb
	aH = bc
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	ac = aa
	k = Y
	O = Z
u:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	ae = ac
	af = N
	ag = O
w:
	cx = m.G1
	bj = 0
	if base.B2i32(cx == bj)|base.B2i32(q == bj) != 0 {
		goto x
	}
y:
	cz = m.G1
	if cz == 0 {
		x = j
		V = ae
		y = k
		z = af
		W = ag
		goto b
	}
	aI = ae
	ah = af
	ai = ag
g:
	cA = m.G1
	if cA != 0 {
		goto z
	}
	aj = base.B2i32(k <= 0)
A:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	bk = aj
	bl = ai
C:
	I = j
	r = bk
	ak = k
	aJ = ah
	u = bl
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
	i = ak
F:
	cF = m.G1
	cG = m.G1
	if cG != 0 {
		goto G
	}
	J = base.B2i32(i == 0)
H:
	if J != 0 {
		goto I
	}
	bn = 1
J:
	if bn == 0 {
		aw = I
		aY = i
		aZ = J
		goto h
	}
	cH = m.G1
	if cH == 0 {
		goto K
	}
	al = I
L:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(q == 2) != 0 {
		goto M
	}
	aP = al
N:
	di = m.G1
	if di == 0 {
		aq = aP
		ar = J
		goto O
	}
	v = aP
P:
	dj = m.G1
	if dj == 0 {
		goto Q
	}
	an = J
R:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(q == 3) != 0 {
		goto S
	}
	bD = v
T:
	aq = bD
	ar = an
O:
	d6 = m.G1
	if d6 == 0 {
		goto U
	}
	as = aq
	at = ar
V:
	d7 = m.G1
	if d7 == 0 {
		goto W
	}
	bE = at
X:
	av = as
	bF = bE
Y:
	d8 = m.G1
	if d8 == 0 {
		goto Z
	}
	bI = i
aa:
	aw = av
	aY = bI
	aZ = bF
h:
	ea = m.G1
	if ea == 0 {
		goto ab
	}
	bL = r
	bM = aY
	bN = aZ
	bO = u
ac:
	o = aw
	bP = bL
	w = bM
	L = bN
	U = bO
ad:
	eb = m.G1
	if eb == 0 {
		goto ae
	}
	az = o
	a1 = bP
	aA = w
	aB = L
	aC = U
i:
	ed = m.G1
	if ed == 0 {
		goto af
	}
	bU = a1
ag:
	x = az
	V = bU
	y = aA
	z = aB
	W = aC
b:
	ee = m.G1
	if ee == 0 {
		goto ah
	}
	aD = V
	X = W
ai:
	ef = m.G1
	if ef == 0 {
		goto aj
	}
	aE = aD
ak:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(q == 4) != 0 {
		goto al
	}
am:
	ek = m.G1
	if ek == 0 {
		goto an
	}
ao:
	a2 = aE
ap:
	el = m.G1
	if el == 0 {
		goto aq
	}
	aF = c
ar:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(q == 5) != 0 {
		goto as
	}
at:
	a3 = aF
	aG = x
	a4 = a2
	a5 = y
	a6 = z
	a7 = X
j:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(q == 6) != 0 {
		goto au
	}
av:
	er = m.G1
	if er == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 44
	b2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = b3
	j = cd
	t = b4
	d = b5
	a9 = b6
	Y = b7
	N = b8
	Z = b9
	ba = ca
	bb = cb
	bc = cc
	goto o
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = G
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aH
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 44
	m.StepsLeft = b
	return 0
p:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	q = ck
	goto q
r:
	cm = m.G0
	bd = cm - 48
	m.G0 = bd
	if j != 0 {
		goto ax
	}
	be = 0
ay:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = base.B2i32(t == 0)
	f = bd
	ab = co
	aH = be
	goto s
ax:
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	be = cn
	goto ay
t:
	if aa != 0 {
		az = j
		a1 = aa
		aA = Y
		aB = N
		aC = Z
		goto i
	}
	cq = base.B2i32(d == 0)
	if d == 0 {
		az = j
		a1 = cq
		aA = Y
		aB = N
		aC = Z
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(bf == 139)
	k = cr
	O = bf
	goto u
v:
	if ac != 0 {
		aI = ac
		ah = N
		ai = O
		goto g
	}
	if O == 176 {
		goto az
	}
	bg = O
aA:
	ad = bg & 255
	if ad != 177 {
		goto aB
	}
	bh = d
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	H = cw
aD:
	bi = base.B2i32(k == H)
	if k == H {
		aI = bi
		ah = ad
		ai = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	ae = bi
	af = ad
	ag = H
	goto w
az:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bg = ct
	goto aA
aB:
	if ad != 139 {
		H = 1
		goto aD
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bh = cu
	goto aC
x:
	m.StepsLeft = b - 1
	Fn1725(m, c, 16808541, f)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		A = c
		B = j
		C = ae
		D = k
		E = af
		F = ag
		G = 0
		goto a
	}
	goto y
z:
	aj = aI
	goto A
B:
	if aj != 0 {
		o = j
		bP = aj
		w = k
		L = ah
		U = ai
		goto ad
	}
	bk = t + 4
	bl = 0
	goto C
E:
	m.StepsLeft = b - 1
	cD = Fn2418(m, c, d, u, ak)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cE = m.G1
	if cE == bm {
		A = c
		B = I
		C = r
		D = ak
		E = aJ
		F = u
		G = bm
		goto a
	}
	i = cD
	goto F
G:
	J = aJ
	goto H
I:
	bn = cF
	goto J
K:
	if I != 0 {
		v = I
		goto P
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	al = cI
	goto L
M:
	bo = 0
	cK = m.G1
	if cK == 2 {
		goto aE
	}
	am = al
	P = i
	aL = bo
aF:
	cS = m.G1
	if cS == 2 {
		goto aG
	}
	aM = bo
aH:
	cZ = m.G1
	bp = 0
	if base.B2i32(cZ == bp)|base.B2i32(aM == bp) != 0 {
		goto aI
	}
	l = aL
aJ:
	c2 = m.G1
	if c2 == 0 {
		goto aK
	}
aL:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(aM == 1) != 0 {
		goto aM
	}
aN:
	c5 = m.G1
	if c5 == 0 {
		goto aO
	}
aP:
	c6 = m.G1
	if c6 == 0 {
		goto aQ
	}
k:
	c7 = m.G1
	if c7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dh = m.G1
	if dh == 1 {
		A = c
		B = al
		C = r
		D = i
		E = J
		F = u
		G = 2
		goto a
	}
	aP = aO
	goto N
aE:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aK)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	am = cP
	P = cR
	aL = cQ
	goto aF
l:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bs
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = am
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = br
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	aO = 0
	goto c
aG:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aM = cY
	goto aH
aI:
	m.StepsLeft = b - 1
	c0 = Fn1684(m, am, 72)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		br = aL
		bs = 0
		goto l
	}
	l = c0
	goto aJ
aK:
	if l != 0 {
		goto aP
	}
	if P == 0 {
		goto k
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1664(m, am, P)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c4 = m.G1
	if c4 == bq {
		br = l
		bs = bq
		goto l
	}
	goto aN
aO:
	aO = l
	goto c
aQ:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	goto k
aR:
	aO = l
	goto c
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	dk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bt < dk {
		as = v
		at = bt
		goto V
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	an = dl
	goto R
S:
	aQ = 0
	dn = m.G1
	if dn == 2 {
		goto aS
	}
	n = an
	e = v
	R = i
	bu = aQ
	bW = 0
aT:
	dw = m.G1
	if dw == 2 {
		goto aU
	}
	ao = aQ
aV:
	dD = m.G1
	if dD == 0 {
		goto aW
	}
	s = bu
	bw = aQ
aX:
	dF = m.G1
	if dF == 0 {
		goto aY
	}
	a8 = bW
aZ:
	dJ = m.G1
	bx = 0
	if base.B2i32(dJ == bx)|base.B2i32(ao == bx) != 0 {
		goto a0
	}
	K = s
a1:
	dM = m.G1
	if K != 0 {
		goto a2
	}
	by = 1
a3:
	if by == 0 {
		S = K
		goto a4
	}
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ao == 1) != 0 {
		goto a5
	}
a6:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto a7
	}
	ap = base.B2i32(R == 0)
a8:
	if ap != 0 {
		goto a9
	}
	bA = 1
ba:
	if bA != 0 {
		goto bb
	}
bc:
	dT = m.G1
	if dT == 0 {
		goto bd
	}
	aR = ap
	aS = K
m:
	dU = m.G1
	if dU != 0 {
		goto be
	}
	bB = aR
bf:
	S = bB
a4:
	dV = m.G1
	if dV == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d5 = m.G1
	if d5 == 1 {
		A = c
		B = v
		C = r
		D = i
		E = an
		F = u
		G = 3
		goto a
	}
	bD = aX
	goto T
aS:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 24
	dr = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(Q)))
	dt = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	du = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eB = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	n = ds
	e = dv
	R = dt
	bu = du
	bW = eB
	goto aT
e:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aW
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = n
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = a8
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	aX = 0
	goto d
aU:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ao = dC
	goto aV
aW:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bv << 1
	dE = *(*int32)(unsafe.Add(a, uint32(n)+380))
	s = bv<<5 | 8
	bw = base.B2i32(uint32(dE) <= uint32(e))
	goto aX
aY:
	if bw != 0 {
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(n)+372))
	if uint32(dG) <= uint32(e) {
		goto bh
	}
	dH = *(*int32)(unsafe.Add(a, uint32(n)+376))
	if uint32(e) < uint32(dH) {
		goto f
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(n)+334)))
	if uint32(s) <= uint32(dI) {
		aR = e
		aS = s
		goto m
	}
f:
	a8 = base.I64_extend_i32_u(s)
	goto aZ
bh:
	if 129 <= uint32(s) {
		goto f
	}
	aR = e
	aS = s
	goto m
a0:
	m.StepsLeft = b - 1
	dK = Fn1685(m, n, e, a8)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		aU = e
		aV = s
		aW = 0
		goto e
	}
	K = dK
	goto a1
a2:
	by = dM
	goto a3
a5:
	m.StepsLeft = b - 1
	Fn1864(m, n, e)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dO = m.G1
	if dO == bz {
		aU = e
		aV = K
		aW = bz
		goto e
	}
	goto a6
a7:
	ap = e
	goto a8
a9:
	bA = dP
	goto ba
bb:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(ao == 2) != 0 {
		goto bi
	}
bj:
	goto bc
bi:
	m.StepsLeft = b - 1
	Fn1664(m, n, R)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		aU = ap
		aV = K
		aW = 2
		goto e
	}
	goto bj
bd:
	aX = 0
	goto d
be:
	bB = aS
	goto bf
bg:
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bC + 1
	aT = S + bC<<4
	*(*int32)(unsafe.Add(a, uint32(aT+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aT+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = R
	aX = S
	goto d
U:
	if aq != 0 {
		av = aq
		bF = ar
		goto Y
	}
	aw = 0
	aY = i
	aZ = ar
	goto h
W:
	*(*int32)(unsafe.Add(a, uint32(as))) = at + 1
	au = at<<4 + as
	*(*int32)(unsafe.Add(a, uint32(au+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(au+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(au+8))) = i
	bE = au
	goto X
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(av)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(d9<<(uint(bH)%32)+av-bH))) = bG
	bI = bG
	goto aa
ab:
	bJ = r + 4
	ax = u + 1
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = base.B2i32(ax < ay)
	if ax < ay {
		I = aw
		r = bJ
		ak = ay
		aJ = bK
		u = ax
		goto D
	}
	bL = bJ
	bM = ay
	bN = bK
	bO = ax
	goto ac
ae:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+83)))
	if bQ != 0 {
		x = o
		V = bQ
		y = w
		z = L
		W = U
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ec = base.B2i32(bR != 139)
	if bR != 139 {
		x = o
		V = ec
		y = w
		z = L
		W = U
		goto b
	}
	bS = base.B2i32(o == 0)
	if o == 0 {
		x = o
		V = bS
		y = w
		z = L
		W = U
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o+aH<<4+8)))
	*(*int32)(unsafe.Add(a, uint32(a0)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = d
	a3 = c
	aG = o
	a4 = bS
	a5 = w
	a6 = L
	a7 = a0
	goto j
af:
	bT = base.B2i32(d == 0)
	if d == 0 {
		a3 = c
		aG = az
		a4 = bT
		a5 = aA
		a6 = aB
		a7 = aC
		goto j
	}
	bU = bT
	goto ag
ah:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+242)))
	aD = base.B2i32(uint32(bV) < 2)
	X = bV
	goto ai
aj:
	if aD != 0 {
		a2 = aD
		goto ap
	}
	eg = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+242)) = uint8(eg)
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bX
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bX
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 1188
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1189
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	aE = f + 20
	goto ak
al:
	m.StepsLeft = b - 1
	ei = Fn1844(m, aE, d)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		A = c
		B = x
		C = aE
		D = y
		E = z
		F = X
		G = 4
		goto a
	}
	goto am
an:
	*(*uint8)(unsafe.Add(a, uint32(c)+242)) = uint8(X)
	goto ao
aq:
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = em
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1664(m, aF, d)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		A = aF
		B = x
		C = a2
		D = y
		E = z
		F = X
		G = 5
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn1665(m, ab, t)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		A = a3
		B = aG
		C = a4
		D = a5
		E = a6
		F = a7
		G = 6
		goto a
	}
	goto av
aw:
	m.G0 = f + 48
	m.StepsLeft = b
	return aG
}
func Fn2287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aB, aC, aD, aE, aF, o, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var c, d, u, v, w, x, e, ak, G, aP, aQ, aR, aS, aT, aU, aV int32
	var g, aW, y, aX, al, z, q, aY, am, aZ, an, a0, a1, Y, a2, ao int32
	var a3, a4, H, a5, a6, I, a7, a8, ap, a9, t, ba, bb, bc, A, bd int32
	var be, bf, r, bg, bh, J, bi, bj, bk, Z, bl, bm, bn, aa, bo, bp int32
	var bq, B, br, aq, ab, bs, bt, K, bu, bv, bw, ar, L, ac, bx, f int32
	var ad, by, as, at, ae, bz, bA, au, av, af, ag, N, O, bB, bC, bD int32
	var P, bE, bF, bG, bH, ah, bI, C, Q, R, S, T, bJ, bK, s, U int32
	var D, E, F, bL, V, bM, bN, W, bO, bP, aw, bQ, ai, bR, bS, aj int32
	var bT, bU, bV, h, i, j, k, l, n, bW, bX, bY, bZ, b0, b1, p int32
	var b2, b3, b4 int32
	var ax, ay, az, aA int64
	_, _ = bm, bp
	X = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	c = l0
	d = l1
	u = l2
	v = l3
	w = l4
	x = l5
	e = l6
	ak = X
	G = X
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	g = X
j:
	aW = m.G1
	if aW != 0 {
		goto k
	}
	y = base.B2i32(u != 86)
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	z = y
	q = G
n:
	aY = m.G1
	if q != 0 {
		goto o
	}
	am = 1
p:
	if am != 0 {
		goto q
	}
	ao = z
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	H = ao
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	I = H
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	t = I
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	A = q
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	r = t
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	J = A
D:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	Z = J
F:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	aq = r
	ab = Z
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	K = aq
J:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	ar = K
L:
	L = ar
	ac = ab
M:
	bx = m.G1
	if bx|L == 0 {
		s = c
		U = d
		D = e
		E = L
		F = ac
		goto b
	}
	f = L
	ad = ac
d:
	by = m.G1
	if by == 0 {
		goto N
	}
	ag = d
	N = e
	O = ad
O:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
	P = ag
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
S:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
	ah = c
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	C = ah
	Q = P
	R = N
	S = f
	T = O
e:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 7) != 0 {
		goto W
	}
X:
	s = C
	U = Q
	D = R
	E = S
	F = T
b:
	bL = m.G1
	if bL != 0 {
		goto Y
	}
	V = base.B2i32(x == 0)
Z:
	bM = m.G1
	if bM == 0 {
		goto aa
	}
	W = V
ab:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 8) != 0 {
		goto ac
	}
ad:
	aw = W
ae:
	bQ = m.G1
	if bQ != 0 {
		goto af
	}
	ai = base.B2i32(v == 0)
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
	aj = s
ai:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 9) != 0 {
		goto aj
	}
f:
	bV = m.G1
	if bV == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 36
	aF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aG
	d = aO
	u = aH
	v = aI
	w = aJ
	x = aK
	e = aL
	ak = aM
	G = aN
	goto h
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = n
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = l
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 36
	m.StepsLeft = b
	return 0
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	g = aV
	goto j
k:
	y = ak
	goto l
m:
	if base.B2i32(y == 0)&base.B2i32(w == 89) != 0 {
		C = c
		Q = d
		R = e
		S = y
		T = G
		goto e
	}
	if u != 87 {
		goto al
	}
	switch w - 86 {
	case 0, 3:
		C = c
		Q = d
		R = e
		S = y
		T = G
		goto e
	default:
	}
al:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	z = al
	q = base.B2i32(al == 0)
	goto n
o:
	am = aY
	goto p
q:
	aZ = m.G1
	an = 0
	if base.B2i32(aZ == an)|base.B2i32(g == an) != 0 {
		goto am
	}
	Y = z
an:
	a2 = m.G1
	if a2 == 0 {
		L = Y
		ac = q
		goto M
	}
	ao = Y
	goto r
am:
	m.StepsLeft = b - 1
	a0 = Fn1684(m, z, 100)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = c
		i = d
		j = e
		k = z
		l = q
		n = 0
		goto a
	}
	Y = a0
	goto an
s:
	a4 = *(*int32)(unsafe.Add(a, _consts[23]))
	H = base.B2i32(a4 == 0)
	goto t
u:
	if H != 0 {
		aq = H
		ab = q
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[29]))
	I = a6
	goto v
w:
	m.StepsLeft = b - 1
	a8 = m.T0[I].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	ap = 1
	a9 = m.G1
	if a9 == ap {
		h = c
		i = d
		j = e
		k = I
		l = q
		n = ap
		goto a
	}
	t = a8
	goto x
y:
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(bb) <= 99 {
		goto ao
	}
ap:
	ax = *(*int64)(unsafe.Add(a, _consts[31]))
	if ax <= 0 {
		goto c
	}
	ay = base.I64_extend_i32_s(t)
	az = int64(*(*uint32)(unsafe.Add(a, _consts[25])))
	if ax-ay <= az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
c:
	bc = *(*int32)(unsafe.Add(a, _consts[33]))
	A = bc
	goto z
ao:
	*(*int32)(unsafe.Add(a, _consts[30])) = 100
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	aA = *(*int64)(unsafe.Add(a, _consts[34]))
	if aA == 0 {
		goto c
	}
	if az < aA-ay {
		goto c
	}
	s = c
	U = d
	D = e
	E = t
	F = q
	goto b
A:
	m.StepsLeft = b - 1
	be = m.T0[A].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = c
		i = d
		j = e
		k = t
		l = A
		n = 2
		goto a
	}
	r = be
	goto B
C:
	if r == 0 {
		s = c
		U = d
		D = e
		E = r
		F = A
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, _consts[24]))
	J = bh
	goto D
E:
	m.StepsLeft = b - 1
	bj = m.T0[J].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = c
		i = d
		j = e
		k = r
		l = J
		n = 3
		goto a
	}
	Z = bj
	goto F
G:
	bm = 18699368
	bn = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = bn + Z
	*(*int32)(unsafe.Add(a, _consts[25])) = aa
	bo = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(bo) < uint32(aa) {
		goto ar
	}
as:
	bp = 18699404
	bq = *(*int32)(unsafe.Add(a, _consts[26]))
	B = bq + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = B
	br = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(B) <= uint32(br) {
		f = r
		ad = B
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = B
	f = r
	ad = B
	goto d
ar:
	*(*int32)(unsafe.Add(a, _consts[35])) = aa
	goto as
I:
	bt = *(*int32)(unsafe.Add(a, _consts[33]))
	K = bt
	goto J
K:
	m.StepsLeft = b - 1
	bv = m.T0[K].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		h = c
		i = d
		j = e
		k = K
		l = ab
		n = 4
		goto a
	}
	ar = bv
	goto L
N:
	as = 0
	at = base.B2i32(d == as)
	base.MemoryFill(m, f, as, int32(100))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(u)
	if d != 0 {
		goto at
	}
	ae = 90
au:
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ae)
	if e == 0 {
		goto av
	}
	av = ae
	af = e
aw:
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(af)
	ag = av
	N = af
	O = at
	goto O
at:
	ae = d
	goto au
av:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+120)))
	au = bA << 30 >> 31
	av = au
	af = au & 67
	goto aw
P:
	m.StepsLeft = b - 1
	bC = Fn2457(m, c, x)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = c
		i = ag
		j = N
		k = f
		l = O
		n = 5
		goto a
	}
	P = bC
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	goto S
T:
	m.StepsLeft = b - 1
	bG = Fn2457(m, c, v)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = c
		i = P
		j = N
		k = f
		l = O
		n = 6
		goto a
	}
	ah = bG
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ah
	m.StepsLeft = b
	return f
W:
	m.StepsLeft = b - 1
	Fn1725(m, C, 16842513, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		h = C
		i = Q
		j = R
		k = S
		l = T
		n = 7
		goto a
	}
	goto X
Y:
	V = U
	goto Z
aa:
	if V != 0 {
		aw = V
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	W = bN
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1664(m, W, x)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = s
		i = W
		j = D
		k = E
		l = F
		n = 8
		goto a
	}
	goto ad
af:
	ai = aw
	goto ag
ah:
	if ai != 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = bS
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1664(m, aj, v)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = aj
		i = ai
		j = D
		k = E
		l = F
		n = 9
		goto a
	}
	goto f
ak:
	m.StepsLeft = b
	return 0
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aU, aV, aW, aX, aY, f, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var A, c, q, k, l, av, K, aw, ax, a8, a9, ba, bb, bc, bd, be int32
	var L, bf, bg, ay, az, S, d, T, D, bh, U, bi, bj, bk, aA, g int32
	var bl, B, C, E, F, G, aB, bm, bn, aC, bo, V, bp, h, W, X int32
	var Y, Z, aa, ab, aD, ac, r, s, bq, i, n, br, ad, aE, bs, bt int32
	var bu, aF, aG, aH, bv, aI, ae, af, bw, aJ, bx, by, ag, bz, N, O int32
	var bA, bB, aK, bC, bD, ah, o, P, Q, p, bE, ai, H, I, R, J int32
	var aj, aL, ak, al, am, aM, bF, bG, aN, aO, aP, an, bH, bI, aQ, t int32
	var u, v, w, x, y, bJ, bK, bL, aR, e, bM, ao, ap, aq, ar, as int32
	var at, au, bN, bO, bP, bQ, bR, bS, j, bT, bU, bV int32
	var aS, aT int64
	z = 0
	aU = m.G1
	if aU == 2 {
		goto k
	}
	A = l0
	c = l1
	q = l2
	k = l3
	l = l4
	av = z
	K = z
	aw = z
	ax = z
l:
	a8 = m.G1
	if a8 == 2 {
		goto m
	}
	L = z
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	S = z
	d = av
	T = aw
	D = ax
	aT = 0
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	aA = S
	g = T
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	V = q
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	ae = V
	af = k
v:
	bw = m.G1
	aJ = 0
	if base.B2i32(bw == aJ)|base.B2i32(L == aJ) != 0 {
		goto w
	}
	ag = ae
x:
	bz = m.G1
	if bz|ag == 0 {
		e = g
		goto a
	}
	N = ag
	O = af
g:
	bA = m.G1
	if bA == 0 {
		goto y
	}
z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(L == 1) != 0 {
		goto A
	}
B:
	bD = m.G1
	if bD == 0 {
		goto h
	}
	ah = N
	o = O
	P = l
	Q = d
	p = K
i:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	t = c
	u = ah
	v = o
	w = P
	x = Q
	y = p
c:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(L == 2) != 0 {
		goto D
	}
h:
	bL = m.G1
	if bL != 0 {
		goto E
	}
	aR = 1
F:
	e = aR
a:
	bM = m.G1
	if bM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 36
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	A = aZ
	c = a0
	q = a1
	k = a2
	l = a3
	av = a4
	K = a7
	aw = a5
	ax = a6
	goto l
e:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = au
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = at
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 36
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
	L = be
	goto n
o:
	bg = m.G0
	ay = bg - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	aS = *(*int64)(unsafe.Add(a, uint32(az)+32))
	S = base.B2i32(aS&268435457 == 1)
	d = az
	T = 0
	D = ay
	aT = aS
	goto p
q:
	if S != 0 {
		e = T
		goto a
	}
	U = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+202)))
	if bi&6 != 0 {
		e = U
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if bj == 0 {
		e = U
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+201)))
	aA = base.B2i32(bk == 0)
	g = U
	goto r
s:
	if aA != 0 {
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
		V = bo
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+204))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if q == 0 {
		goto H
	}
	if C == 0 {
		t = c
		u = q
		v = k
		w = l
		x = C
		y = B
		goto c
	}
	E = q
	F = C
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if G == aB {
		goto J
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[38]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[38]))))
	if bm != bn {
		t = c
		u = E
		v = k
		w = G
		x = F
		y = B
		goto c
	}
K:
	aC = 1
	E = E + aC
	F = F + aC
	goto I
H:
	if C == 0 {
		ah = q
		o = k
		P = l
		Q = C
		p = B
		goto i
	}
	t = c
	u = q
	v = k
	w = l
	x = C
	y = B
	goto c
J:
	if G != 0 {
		goto K
	}
	ah = E
	o = k
	P = G
	Q = F
	p = B
	goto i
u:
	if V == 0 {
		goto L
	}
	aE = k
M:
	if aT&268435456 == 0 {
		e = g
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+428))
	if bs != 0 {
		e = g
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if bt != 0 {
		e = g
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+408))
	aF = 0
	aG = base.B2i32(bu <= aF)
	if aG == aF {
		goto N
	}
	aI = aG
O:
	ae = aI
	af = aE
	goto v
L:
	h = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W == h {
		goto P
	}
	if W&223 != 83 {
		goto Q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if X == 0 {
		goto R
	}
	if X&223 != 81 {
		goto S
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Y == 0 {
		goto T
	}
	if Y&223 != 76 {
		goto U
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if Z == 0 {
		goto V
	}
	if Z&223 != 73 {
		goto W
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa == 0 {
		goto X
	}
	if aa&223 != 84 {
		goto Y
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ab == 0 {
		goto Z
	}
	aD = base.B2i32(ab&223 == 69)
	if aD == 0 {
		goto aa
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ac == 0 {
		goto ab
	}
	if ac == 95 {
		N = h
		O = aD
		goto g
	}
	r = ac + 17925552
	s = 16912420
d:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	i = bq
	n = s
b:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[38]))))
	if ad == i {
		N = i
		O = ad
		goto g
	}
	aE = ad
	goto M
P:
	i = h
	n = 16912414
	goto b
Q:
	r = W + 17925552
	s = 16912414
	goto d
R:
	i = h
	n = 16912415
	goto b
S:
	r = X + 17925552
	s = 16912415
	goto d
T:
	i = h
	n = 16912416
	goto b
U:
	r = Y + 17925552
	s = 16912416
	goto d
V:
	i = h
	n = 16912417
	goto b
W:
	r = Z + 17925552
	s = 16912417
	goto d
X:
	i = h
	n = 16912418
	goto b
Y:
	r = aa + 17925552
	s = 16912418
	goto d
Z:
	i = h
	n = 16912419
	goto b
aa:
	r = ab + 17925552
	s = 16912419
	goto d
ab:
	i = h
	n = 16912420
	goto b
N:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+432))
	bv = base.B2i32(aH == 0)
	if aH == 0 {
		e = g
		goto a
	}
	aI = bv
	goto O
w:
	m.StepsLeft = b - 1
	bx = Fn2300(m, d, c, l)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		ao = c
		ap = ae
		aq = af
		ar = l
		as = d
		at = K
		au = 0
		goto e
	}
	ag = bx
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	goto z
A:
	m.StepsLeft = b - 1
	Fn1725(m, A, 16817244, D)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bC = m.G1
	if bC == aK {
		ao = c
		ap = N
		aq = O
		ar = l
		as = d
		at = K
		au = aK
		goto e
	}
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ai == 0 {
		t = c
		u = ai
		v = o
		w = P
		x = Q
		y = p
		goto c
	}
	H = c
	I = ai
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if R == J {
		goto ad
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[38]))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[38]))))
	if bH != bI {
		t = H
		u = I
		v = o
		w = R
		x = J
		y = p
		goto c
	}
ae:
	aQ = 1
	H = H + aQ
	I = I + aQ
	goto ac
ad:
	if J != 0 {
		goto ae
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if o == 0 {
		goto af
	}
	if aj == 0 {
		goto ag
	}
	ak = o
	al = aj
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == aM {
		goto ai
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[38]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[38]))))
	aN = bF - bG
	if aN != 0 {
		aP = aN
		goto j
	}
aj:
	aO = 1
	ak = ak + aO
	al = al + aO
	goto ah
f:
	if an != 0 {
		t = H
		u = I
		v = o
		w = R
		x = J
		y = p
		goto c
	}
	e = g
	goto a
j:
	an = aP
	goto f
af:
	if aj != 0 {
		goto ak
	}
	aL = 0
al:
	aP = aL
	goto j
ak:
	aL = -1
	goto al
ag:
	an = 1
	goto f
ai:
	if am != 0 {
		goto aj
	}
	an = 0
	goto f
D:
	m.StepsLeft = b - 1
	Fn1725(m, A, 17013876, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		ao = t
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = 2
		goto e
	}
	goto h
E:
	aR = g
	goto F
G:
	m.G0 = D + 16
	m.StepsLeft = b
	return e
}
func Fn2362(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, aj, ak, al, am, an, p, ao, ap, aq, ar, b, f, O, P, as int32
	var at, au, av, aw, ax, ay, g, az, Q, q, e, aA, r, aB, aC, aD int32
	var R, aE, S, T, U, s, aF, V, aG, aH, G, aI, aJ, t, aK, aL int32
	var u, aM, aN, W, aO, H, aP, aQ, aR, aS, aT, X, Y, Z, aU, aV int32
	var v, aW, aX, o, aY, aa, w, d, aZ, l, a0, a1, a2, a3, a4, a5 int32
	var ab, ac, x, a6, a7, a8, I, a9, ba, y, bb, bc, z, bd, be, bf int32
	var J, bg, bh, bi, bj, bk, ad, ae, af, bl, bm, A, bn, bo, K, bp int32
	var n, bq, br, bs, bt, bu, bv, bw, bx, by, bz, B, bA, bB, C, bC int32
	var bD, D, bE, bF, bG, L, bH, bI, bJ, bK, bL, ag, ah, ai, bM, bN int32
	var N, bO, bP, h, i, j, k, bQ, bR, bS, bT, bU, bV, E, bW, bX int32
	var bY int32
	_, _, _, _, _, _ = aQ, aS, bh, bj, bI, bK
	F = 0
	aj = m.G1
	if aj == 2 {
		goto h
	}
	b = l0
	f = l1
	O = F
	P = F
i:
	as = m.G1
	if as == 2 {
		goto j
	}
	g = F
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	q = O
	e = P
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	r = q
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	s = r
q:
	aF = m.G1
	V = 0
	if base.B2i32(aF == V)|base.B2i32(g == V) != 0 {
		goto r
	}
s:
	aH = m.G1
	if aH == 0 {
		o = s
		goto b
	}
	G = s
d:
	aI = m.G1
	if aI == 0 {
		goto t
	}
	t = G
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	u = t
w:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	H = u
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	Y = H
A:
	Z = Y
B:
	aU = m.G1
	if aU == 0 {
		goto C
	}
	v = Z
D:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
F:
	o = v
b:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	w = o
	d = e
H:
	aZ = m.G1
	if aZ == 0 {
		goto I
	}
	l = w
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
	x = l
L:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	a8 = m.G1
	if a8 == 0 {
		n = x
		goto c
	}
	I = x
e:
	a9 = m.G1
	if a9 == 0 {
		goto O
	}
	y = I
P:
	bb = m.G1
	if bb == 0 {
		goto Q
	}
	z = y
R:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	J = z
T:
	bg = m.G1
	if bg == 0 {
		goto U
	}
	ae = J
V:
	af = ae
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
	A = af
Y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
aa:
	K = A
ab:
	bp = m.G1
	if bp|b == 0 {
		B = K
		goto f
	}
	n = K
c:
	bq = m.G1
	if bq == 0 {
		goto ac
	}
ad:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 6) != 0 {
		goto ae
	}
af:
	bz = m.G1
	if bz == 0 {
		goto ag
	}
	B = n
f:
	bA = m.G1
	if bA == 0 {
		goto ah
	}
	C = b
ai:
	bC = m.G1
	if bC == 0 {
		goto aj
	}
	D = C
ak:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
	L = D
am:
	bH = m.G1
	if bH == 0 {
		goto an
	}
	ah = L
ao:
	ai = ah
ap:
	bM = m.G1
	if bM == 0 {
		goto aq
	}
	N = ai
ar:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 8) != 0 {
		goto as
	}
g:
	m.StepsLeft = c
	return
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = ao
	f = ar
	O = ap
	P = aq
	goto i
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = k
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	m.StepsLeft = c
	return
j:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = ay
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	q = base.B2i32(Q == 0)
	e = Q
	goto m
n:
	if q != 0 {
		o = q
		goto b
	}
	r = base.B2i32(b == 0)
	goto o
p:
	if r != 0 {
		G = r
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aC) <= uint32(e) {
		goto at
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aD) <= uint32(e) {
		goto au
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(aE)) {
		S = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = S
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		o = S
		goto b
	}
at:
	T = *(*int32)(unsafe.Add(a, uint32(b)+552))
	U = base.B2i32(T == 0)
	if T == 0 {
		G = U
		goto d
	}
	s = U
	goto q
au:
	R = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	o = R
	goto b
r:
	m.StepsLeft = c - 1
	Fn1663(m, b, e)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		h = b
		i = s
		j = e
		k = 0
		goto a
	}
	goto s
t:
	aJ = *(*int32)(unsafe.Add(a, _consts[23]))
	t = base.B2i32(aJ == 0)
	goto u
v:
	if t != 0 {
		Z = t
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, _consts[24]))
	u = aL
	goto w
x:
	m.StepsLeft = c - 1
	aN = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	W = 1
	aO = m.G1
	if aO == W {
		h = b
		i = u
		j = e
		k = W
		goto a
	}
	H = aN
	goto y
z:
	aQ = 18699368
	aR = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = aR - H
	aS = 18699404
	aT = *(*int32)(unsafe.Add(a, _consts[26]))
	X = aT - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = X
	Y = X
	goto A
C:
	aV = *(*int32)(unsafe.Add(a, _consts[27]))
	v = aV
	goto D
E:
	m.StepsLeft = c - 1
	m.T0[v].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		h = b
		i = v
		j = e
		k = 2
		goto a
	}
	goto F
G:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+36))
	w = base.B2i32(aa == 0)
	d = aa
	goto H
I:
	if w != 0 {
		K = w
		goto ab
	}
	l = base.B2i32(b == 0)
	goto J
K:
	if l != 0 {
		I = l
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(a1) <= uint32(d) {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(a2) <= uint32(d) {
		goto aw
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(a4)) {
		a5 = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = a5
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		n = l
		goto c
	}
av:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ac = base.B2i32(ab == 0)
	if ab == 0 {
		I = ac
		goto e
	}
	x = ac
	goto L
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	n = l
	goto c
M:
	m.StepsLeft = c - 1
	Fn1663(m, b, d)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		h = b
		i = x
		j = d
		k = 3
		goto a
	}
	goto N
O:
	ba = *(*int32)(unsafe.Add(a, _consts[23]))
	y = base.B2i32(ba == 0)
	goto P
Q:
	if y != 0 {
		af = y
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, _consts[24]))
	z = bc
	goto R
S:
	m.StepsLeft = c - 1
	be = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = b
		i = z
		j = d
		k = 4
		goto a
	}
	J = be
	goto T
U:
	bh = 18699368
	bi = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bi - J
	bj = 18699404
	bk = *(*int32)(unsafe.Add(a, _consts[26]))
	ad = bk - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = ad
	ae = ad
	goto V
X:
	bm = *(*int32)(unsafe.Add(a, _consts[27]))
	A = bm
	goto Y
Z:
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		h = b
		i = A
		j = d
		k = 5
		goto a
	}
	goto aa
ac:
	br = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(br) <= uint32(f) {
		goto ax
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bs) <= uint32(f) {
		goto ay
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bu)) {
		bv = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = bv
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		m.StepsLeft = c
		return
	}
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if bw == 0 {
		B = n
		goto f
	}
	goto ad
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	m.StepsLeft = c
	return
ae:
	m.StepsLeft = c - 1
	Fn1663(m, b, f)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		h = b
		i = n
		j = d
		k = 6
		goto a
	}
	goto af
ag:
	m.StepsLeft = c
	return
ah:
	bB = *(*int32)(unsafe.Add(a, _consts[23]))
	C = base.B2i32(bB == 0)
	goto ai
aj:
	if C != 0 {
		ai = C
		goto ap
	}
	bD = *(*int32)(unsafe.Add(a, _consts[24]))
	D = bD
	goto ak
al:
	m.StepsLeft = c - 1
	bF = m.T0[D].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = D
		i = B
		j = d
		k = 7
		goto a
	}
	L = bF
	goto am
an:
	bI = 18699368
	bJ = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bJ - L
	bK = 18699404
	bL = *(*int32)(unsafe.Add(a, _consts[26]))
	ag = bL - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = ag
	ah = ag
	goto ao
aq:
	bN = *(*int32)(unsafe.Add(a, _consts[27]))
	N = bN
	goto ar
as:
	m.StepsLeft = c - 1
	m.T0[N].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = N
		i = B
		j = d
		k = 8
		goto a
	}
	goto g
	goto g
}
func Fn2413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bC, bD, bE, bF, bG, d, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, c, H, I, x, J, K, L, y, ad, aK int32
	var aL, aM, aN, aO, aP, bW, bX, bY, bZ, b0, b1, b2, z, b3, b4, aQ int32
	var ae, f, aR, aS, l, n, o, b5, aT, af, q, b6, aU, aV, b7, aW int32
	var b8, t, N, b9, aX, ag, aY, aZ, a0, a1, ah, ai, ca, aj, A, ak int32
	var O, al, a2, cb, a3, a4, am, an, ao, ap, aq, cc, ar, as, at, au int32
	var cd, u, av, aw, B, s, ce, cf, cg, C, D, ch, ci, a5, a6, ax int32
	var cj, a7, ck, cl, a8, cm, cn, a9, ba, P, p, co, bb, bc, ay, az int32
	var cp, v, bd, cq, be, cr, cs, aA, bf, ct, bg, bh, Q, cu, bi, bj int32
	var aB, aC, bk, aD, aE, aF, cv, cw, bl, cx, bm, cy, bn, bo, bp, E int32
	var aG, aH, cz, bq, br, bs, R, bt, bu, cA, cB, cC, cD, bv, cE, bw int32
	var cF, S, F, w, cG, cH, cI, bx, cJ, G, cK, by, cL, bz, bA, T int32
	var U, V, W, cM, aI, aJ, cN, cO, g, h, i, j, k, cP, bB, X int32
	var Y, Z, aa, ab, ac, cQ, cR, cS, cT, cU, cV, e, cW, cX, cY int32
	r = 0
	bC = m.G1
	if bC == 2 {
		goto f
	}
	c = l0
	H = l1
	I = l2
	x = l3
	J = l4
	K = l5
	L = l6
	y = l7
	ad = l8
	aK = r
	aL = r
	aM = r
	aN = r
	aO = r
	aP = r
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	z = r
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	aQ = aK
	ae = aP
k:
	f = H
	aR = aQ
	aS = aL
	l = aM
	n = aN
	o = aO
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = m.G1
	if b5 == 0 {
		goto m
	}
	af = aR
	q = aS
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	u = af
	av = q
	aw = l
	B = n
	s = o
p:
	ce = m.G1
	if ce == 0 {
		goto q
	}
	C = av
	D = aw
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	ax = u
t:
	cj = m.G1
	a7 = 0
	if base.B2i32(cj == a7)|base.B2i32(z == a7) != 0 {
		goto u
	}
	a8 = D
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	a9 = C
x:
	ba = ax
	P = a9
	p = a8
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	ay = ba
	az = P
A:
	cp = m.G1
	if cp|ay == 0 {
		goto B
	}
	aE = ay
	aF = az
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(z == 1) != 0 {
		goto D
	}
	bm = aF
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	bo = aE
G:
	bp = bo
	E = bm
	aG = B
	aH = s
H:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	br = bp
J:
	bs = br
	R = E
	bt = aG
	bu = aH
K:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	S = bs
	F = bt
	w = bu
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(z == 2) != 0 {
		goto N
	}
	bx = S
O:
	cJ = m.G1
	if cJ == 0 {
		goto P
	}
	bA = bx
	T = R
	U = p
	V = F
	W = w
Q:
	cM = m.G1
	if cM == 0 {
		goto R
	}
	aJ = bA
S:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(z == 3) != 0 {
		goto T
	}
U:
	g = aJ
	h = T
	i = U
	j = V
	k = W
a:
	cP = m.G1
	if cP == 0 {
		goto V
	}
c:
	m.StepsLeft = b
	return
f:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 60
	bG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bH
	H = bV
	I = bI
	x = bJ
	J = bK
	K = bL
	L = bM
	y = bN
	ad = bO
	aK = bP
	aL = bQ
	aM = bS
	aN = bR
	aO = bT
	aP = bU
	goto g
b:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ac
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ae
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 60
	m.StepsLeft = b
	return
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	z = b2
	goto i
j:
	b4 = base.B2i32(H == 0)
	if H == 0 {
		goto c
	}
	aQ = b4
	ae = base.B2i32(I != 130)
	goto k
m:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	af = base.B2i32(aT == I)
	q = aT
	goto n
o:
	if af == 0 {
		goto W
	}
X:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	b8 = base.B2i32(aW != J)
	if aW != J {
		g = b8
		h = q
		i = l
		j = n
		k = o
		goto a
	}
	if x == 0 {
		ar = q
		as = l
		at = n
		au = o
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if t == 0 {
		ar = t
		as = l
		at = n
		au = o
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	b9 = base.B2i32(N <= 0)
	if N <= 0 {
		g = b9
		h = t
		i = l
		j = n
		k = o
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	ag = 0
	aY = t
	aZ = l
	a0 = n
	a1 = o
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < aX {
		goto Z
	}
	am = aY
	an = aZ
	ao = a0
	ap = a1
aa:
	aq = ag + 1
	cc = base.B2i32(N != aq)
	if N != aq {
		ag = aq
		aY = am
		aZ = an
		a0 = ao
		a1 = ap
		goto Y
	}
	g = cc
	h = am
	i = an
	j = ao
	k = ap
	goto a
W:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	aV = base.B2i32(aU == 0)
	if aU == 0 {
		g = aV
		h = q
		i = l
		j = n
		k = o
		goto a
	}
	if ae != 0 {
		g = aV
		h = q
		i = l
		j = n
		k = o
		goto a
	}
	b7 = base.B2i32(q != 128)
	if q != 128 {
		g = b7
		h = q
		i = l
		j = n
		k = o
		goto a
	}
	goto X
d:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	u = cd
	av = ar
	aw = as
	B = at
	s = au
	goto p
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<4+x)+12))
	ai = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t+4+ai<<2)))
	aj = ah
	A = ca
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ak == O {
		goto ad
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[38]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[38]))))
	cb = base.B2i32(al != a2)
	if al != a2 {
		goto ae
	}
af:
	a3 = 1
	aj = aj + a3
	A = A + a3
	goto ac
ag:
	am = A
	an = al
	ao = ah
	ap = cb
	goto aa
ae:
	a4 = ai + 1
	if aX != a4 {
		ai = a4
		goto ab
	}
	goto ag
ad:
	if O != 0 {
		goto af
	}
	ar = A
	as = O
	at = ah
	au = ak
	goto d
q:
	if u != 0 {
		bA = u
		T = av
		U = aw
		V = B
		W = s
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+112))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = cf
	D = cg
	goto r
s:
	if D != 0 {
		ba = u
		P = C
		p = D
		goto y
	}
	if C == 0 {
		goto ah
	}
	a6 = u
ai:
	ax = a6
	goto t
ah:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	a5 = ci | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(a5)
	a6 = a5
	goto ai
u:
	m.StepsLeft = b - 1
	ck = Fn1845(m, c)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		X = ax
		Y = C
		Z = D
		aa = B
		ab = s
		ac = 0
		goto b
	}
	a8 = ck
	goto v
w:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+112))
	a9 = cn
	goto x
z:
	if P != 0 {
		goto aj
	}
	bb = c
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+120))
	ay = base.B2i32(bc == 0)
	az = bc
	goto A
aj:
	bb = P
	goto ak
B:
	v = az
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	cq = base.B2i32(bd != f)
	if bd != f {
		bk = cq
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cr = base.B2i32(be != y)
	if be != y {
		bk = cr
		goto e
	}
	cs = base.B2i32(c == 0)
	if c == 0 {
		bs = c
		R = v
		bt = cs
		bu = s
		goto K
	}
	aA = c
	bf = s
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aA)+128))
	bg = base.B2i32(ct != f)
	if bg == 0 {
		goto an
	}
	bj = bg
	aB = bf
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+164))
	if aC != 0 {
		aA = aC
		bf = aB
		goto am
	}
	bp = aC
	E = v
	aG = bj
	aH = aB
	goto H
ap:
	aE = bk
	aF = aD
	goto C
e:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aD != 0 {
		v = aD
		goto al
	}
	goto ap
an:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bh != 0 {
		goto aq
	}
	Q = c
ar:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+27)))
	bi = cu | 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+27)) = uint16(bi)
	bj = bi
	aB = Q
	goto ao
aq:
	Q = bh
	goto ar
D:
	m.StepsLeft = b - 1
	cw = Fn2589(m, c, f, K, y)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cx = m.G1
	if cx == bl {
		X = aE
		Y = aF
		Z = p
		aa = B
		ab = s
		ac = bl
		goto b
	}
	bm = cw
	goto E
F:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bn)+68)) = -1
	bo = bn
	goto G
I:
	bq = base.B2i32(E == 0)
	if E == 0 {
		g = bq
		h = E
		i = p
		j = aG
		k = aH
		goto a
	}
	br = bq
	goto J
L:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if cB != 0 {
		goto as
	}
	bv = 1
at:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bw = cE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bw
	cF = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = bw
	F = cF
	w = base.B2i32(bv == 0)
	goto M
as:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+33)))
	bv = cD & 32
	goto at
N:
	m.StepsLeft = b - 1
	cH = Fn2289(m, p, 49, L, ad, S, F, -4)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		X = S
		Y = R
		Z = p
		aa = F
		ab = w
		ac = 2
		goto b
	}
	bx = cH
	goto O
P:
	G = *(*int32)(unsafe.Add(a, uint32(p)+108))
	cK = base.B2i32(G <= 0)
	if G <= 0 {
		g = cK
		h = G
		i = p
		j = F
		k = w
		goto a
	}
	by = G * 20
	cL = *(*int32)(unsafe.Add(a, uint32(p)+104))
	bz = by + cL - 18
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(w)
	g = bz
	h = G
	i = p
	j = by
	k = w
	goto a
R:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aI != 0 {
		g = aI
		h = T
		i = U
		j = V
		k = W
		goto a
	}
	aJ = aI
	goto S
T:
	m.StepsLeft = b - 1
	Fn2591(m, c, f, K, L)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		X = aJ
		Y = T
		Z = U
		aa = V
		ab = W
		ac = 3
		goto b
	}
	goto U
V:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bB != 0 {
		f = bB
		aR = g
		aS = h
		l = i
		n = j
		o = k
		goto l
	}
	goto c
	goto c
}
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bj, bk, bl, bm, bn, d, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var h, H, e, i, ah, ai, aj, ak, al, bx, by, bz, bA, bB, bC, bD int32
	var j, bE, aH, bF, bG, am, bH, bI, I, aI, c, aJ, aK, n, o, p int32
	var bJ, aL, an, q, bK, bL, J, bM, bN, aM, bO, K, bP, bQ, L, bR int32
	var bS, bT, N, bU, bV, aN, ao, bW, O, bX, bY, P, bZ, b0, b1, Q int32
	var b2, aO, aP, b3, b4, R, S, b5, aQ, b6, aR, b7, aS, b8, k, T int32
	var U, B, C, b9, ca, cb, D, cc, aT, cd, aU, ce, aV, ap, aq, ar int32
	var as, cf, aW, cg, at, V, au, r, W, ch, aX, X, ci, E, Y, cj int32
	var Z, aY, F, aZ, a0, ck, a1, cl, a2, av, aw, ax, ay, az, aa, cm int32
	var a3, a4, s, aA, a5, cn, co, aB, a6, t, a7, cp, a8, aC, a9, ba int32
	var bb, bc, bd, be, bf, ab, bg, cq, ac, ad, ae, cr, af, aD, aE, aF int32
	var aG, cs, ct, cu, ag, cv, bh, G, cw, bi, f, cx, u, v, w, x int32
	var y, z, A, cy, cz, cA, cB, cC, cD, g, cE, cF, cG int32
	l = 0
	bj = m.G1
	if bj == 2 {
		goto i
	}
	h = l0
	H = l1
	e = l2
	i = l3
	ah = l
	ai = l
	aj = l
	ak = l
	al = l
j:
	bx = m.G1
	if bx == 2 {
		goto k
	}
	j = l
l:
	bE = m.G1
	aH = 0
	if base.B2i32(bE == aH)|base.B2i32(j == aH) != 0 {
		goto m
	}
	am = ah
n:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto o
	}
	I = base.B2i32(am == 0)
p:
	if I != 0 {
		goto q
	}
	aI = 1
r:
	if aI == 0 {
		G = I
		goto c
	}
	c = H
	aJ = I
	aK = ai
	n = aj
	o = ak
	p = al
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	an = aJ
	q = aK
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	J = an
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	K = J
y:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	L = K
A:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	N = L
C:
	bU = m.G1
	if bU == 0 {
		goto D
	}
	aN = N
E:
	ao = aN
F:
	bW = m.G1
	if bW != 0 {
		goto G
	}
	O = base.B2i32(ao&255 != 52)
H:
	bX = m.G1
	if bX == 0 {
		goto I
	}
	P = O
J:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
	Q = P
L:
	b2 = m.G1
	if Q != 0 {
		goto M
	}
	aO = 1
N:
	if aO == 0 {
		G = Q
		goto c
	}
	aP = Q
O:
	b3 = m.G1
	if b3 == 0 {
		goto P
	}
	R = aP
	S = q
Q:
	b5 = m.G1
	if b5 == 0 {
		goto R
	}
	k = R
	T = S
	U = n
	B = o
	C = p
S:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
	D = T
U:
	cc = m.G1
	if cc == 0 {
		goto V
	}
	aV = k
	ap = D
	aq = U
	ar = B
	as = C
W:
	cf = m.G1
	if cf == 0 {
		goto X
	}
	at = aV
	V = ap
	au = aq
	r = ar
	W = as
e:
	ch = m.G1
	if ch == 0 {
		goto Y
	}
	af = c
	aD = at
	aE = V
	aF = au
	aG = r
Z:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
	ag = aD
ab:
	cv = m.G1
	if ag != 0 {
		goto ac
	}
	bh = 1
ad:
	if bh == 0 {
		c = af
		aJ = ag
		aK = aE
		n = aF
		o = aG
		p = W
		goto s
	}
	G = ag
c:
	cw = m.G1
	if cw != 0 {
		goto ae
	}
	bi = 1
af:
	f = bi
a:
	cx = m.G1
	if cx == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 36
	bn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bo
	H = bw
	e = bp
	i = bq
	ah = br
	ai = bs
	aj = bt
	ak = bu
	al = bv
	goto j
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = A
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = z
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 36
	m.StepsLeft = b
	return 0
k:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	j = bD
	goto l
m:
	m.StepsLeft = b - 1
	bF = Fn2472(m, h, H, e, i)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		u = H
		v = ah
		w = ai
		x = aj
		y = ak
		z = al
		A = 0
		goto b
	}
	am = bF
	goto n
o:
	I = am
	goto p
q:
	aI = bH
	goto r
t:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	an = aL
	q = base.B2i32(aL != 43)
	goto u
v:
	if q != 0 {
		ao = an
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = bL
	goto w
x:
	m.StepsLeft = b - 1
	bN = Fn2475(m, h, c, J, i)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bO = m.G1
	if bO == aM {
		u = c
		v = J
		w = q
		x = n
		y = o
		z = p
		A = aM
		goto b
	}
	K = bN
	goto y
z:
	if K != 0 {
		G = K
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = bQ
	goto A
B:
	m.StepsLeft = b - 1
	bS = Fn2475(m, h, c, L, i)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		u = c
		v = L
		w = q
		x = n
		y = o
		z = p
		A = 2
		goto b
	}
	N = bS
	goto C
D:
	if N != 0 {
		G = N
		goto c
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aN = bV
	goto E
G:
	O = ao
	goto H
I:
	if O != 0 {
		aP = O
		goto O
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = bY
	goto J
K:
	m.StepsLeft = b - 1
	b0 = Fn2482(m, h, c, P, i, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		u = c
		v = P
		w = q
		x = n
		y = o
		z = p
		A = 3
		goto b
	}
	Q = b0
	goto L
M:
	aO = b2
	goto N
P:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = 0
	S = b4 - 158
	goto Q
R:
	switch S {
	case 0:
		aV = R
		ap = S
		aq = n
		ar = o
		as = p
		goto W
	default:
		f = R
		goto a
	case 14:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if b6|32 != 105 {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aR == 0 {
		goto ai
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+80)))
	k = 0
	T = aQ
	U = b7
	B = aS
	C = b8
	goto S
ah:
	m.StepsLeft = b
	return 0
ai:
	m.StepsLeft = b
	return 0
T:
	m.StepsLeft = b - 1
	ca = Fn1896(m, B, T, U, C, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		u = c
		v = k
		w = T
		x = U
		y = B
		z = C
		A = 4
		goto b
	}
	D = ca
	goto U
V:
	if D == 0 {
		f = k
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+6)))
	cd = base.B2i32(aT&64 == 0)
	if aT&64 == 0 {
		f = k
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ce = base.B2i32(aU != 5)
	if aU != 5 {
		f = k
		goto a
	}
	at = k
	V = ce
	au = cd
	r = B
	W = C
	goto e
X:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = base.B2i32(aW == 0)
	if aW == 0 {
		at = cg
		V = ap
		au = aq
		r = ar
		W = as
		goto e
	}
	m.StepsLeft = b
	return 0
Y:
	aX = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(X)))
	switch ci - 2 {
	case 0:
		ac = aX
		ad = V
		ae = r
	case 1:
		goto aj
	default:
		f = aX
		goto a
	}
d:
	cr = *(*int32)(unsafe.Add(a, uint32(X)+8))
	af = cr
	aD = ac
	aE = ad
	aF = X
	aG = ae
	goto Z
aj:
	E = *(*int32)(unsafe.Add(a, uint32(X)+40))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cj = base.B2i32(Y == 122)
	if Y == 122 {
		ac = Y
		ad = cj
		ae = r
		goto d
	}
	if Y == 171 {
		goto ak
	}
	a4 = r
al:
	s = E
	aA = 1
	a5 = a4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if cn&8 != 0 {
		be = s
		bf = a5
		goto f
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aB = co - 173
	switch aB {
	case 0:
		goto an
	case 1:
		ba = s
		bb = aB
		goto g
	default:
		f = 0
		goto a
	}
ak:
	Z = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aY = base.B2i32(Z&532480 == 0)
	if Z&532480 == 0 {
		ay = E
		az = Z
		aa = aY
		goto h
	}
	F = E
	aZ = Z
	a0 = aY
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ&524288 != 0 {
		goto ap
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	cl = base.B2i32(a1 != 114)
	if a1 != 114 {
		ay = F
		az = cl
		aa = a0
		goto h
	}
	a2 = F + 12
aq:
	av = *(*int32)(unsafe.Add(a, uint32(a2)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ax = aw & 532480
	if ax != 0 {
		F = av
		aZ = aw
		a0 = ax
		goto ao
	}
	ay = av
	az = aw
	aa = ax
h:
	cm = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+4)))
	if a3 != 0 {
		ac = a3
		ad = az
		ae = aa
		goto d
	}
	a4 = aa
	goto al
ap:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+20))
	a2 = ck + 8
	goto aq
f:
	ab = 0
	bg = base.B2i32(aA != ab)
	cq = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if bg&base.B2i32(cq != ab) != 0 {
		f = ab
		goto a
	}
	ac = ab
	ad = bg
	ae = bf
	goto d
ar:
	f = bc
	goto a
g:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if bd != 0 {
		s = bd
		aA = bc - aA
		a5 = bb
		goto am
	}
	goto ar
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if a6 == 0 {
		goto as
	}
	t = a6
	a7 = aB
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if cp&8 != 0 {
		be = t
		bf = a7
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aC = base.B2i32(a8 == 173)
	if aC == 0 {
		goto au
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a9 != 0 {
		t = a9
		a7 = aC
		goto at
	}
	m.StepsLeft = b
	return 0
as:
	m.StepsLeft = b
	return 0
au:
	if a8 == 174 {
		ba = t
		bb = aC
		goto g
	}
	m.StepsLeft = b
	return 0
aa:
	m.StepsLeft = b - 1
	ct = Fn2472(m, h, af, e, i)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		u = af
		v = aD
		w = aE
		x = aF
		y = aG
		z = W
		A = 5
		goto b
	}
	ag = ct
	goto ab
ac:
	bh = cv
	goto ad
ae:
	bi = G
	goto af
ag:
	m.StepsLeft = b
	return f
}
func Fn2736(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, b6, b7, D, aM, s int32
	var aN, W, X, b8, b9, ca, cb, cc, cd, ce, j, cf, cg, g, ch, ci int32
	var cj, Y, d, ck, aO, cl, cm, am, cn, Z, co, cp, cq, an, aP, aQ int32
	var ao, E, aa, cr, aR, cs, ct, aS, ap, cu, aq, cv, cw, aT, aU, k int32
	var cx, aV, aW, w, ar, h, cy, cz, cA, aX, cB, aY, aZ, as, at, au int32
	var cC, cD, cE, cF, cG, cH, a0, cI, cJ, ab, ac, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, a1, cS, cT, a2, cU, cV, cW, cX, cY, cZ, c0, c1, a3 int32
	var c2, c3, c4, av, c5, a4, c6, c7, a5, F, x, e, c8, c9, da, db int32
	var y, dc, a6, a7, aw, a8, ad, G, dd, ax, c, f, a9, de, df, ae int32
	var ba, bb, dg, dh, di, dj, dk, dl, bc, bd, be, dm, dn, do, dp, P int32
	var ay, af, dq, bf, bg, bh, z, dr, bi, bj, ds, bk, ag, ah, ai, A int32
	var H, Q, dt, du, dv, dw, bl, dx, az, dy, dz, dA, bm, dB, dC, dD int32
	var dE, dF, bn, dG, dH, I, aA, dI, dJ, dK, dL, dM, dN, dO, aB, dP int32
	var dQ, bo, dR, R, bp, bq, dS, br, dT, dU, dV, dW, dX, aC, dY, bs int32
	var dZ, i, aD, d0, d1, d2, d3, bt, d4, bu, aE, d5, bv, d6, d7, bw int32
	var bx, S, d8, by, bz, bA, bB, d9, ea, eb, ec, ed, ee, bC, ef, eg int32
	var eh, ei, ej, aF, ek, el, aj, aG, aH, bD, bE, aI, bF, bG, bH, bI int32
	var bJ, J, K, L, N, em, en, eo, ep, bK, eq, T, bL, bM, er, bN int32
	var es, et, eu, ev, ew, bO, ex, O, ey, ez, eA, eB, eC, eD, eE, bP int32
	var eF, eG, eH, bQ, bR, aJ, eI, bS, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, bT, eS, eT, eU, eV, eW, eX, eY, eZ, l, n, o, p, q, e0 int32
	var e1, e2, e3, e4, e5, B, e6, e7, e8 int32
	var e9, t, C, ak, al, U, aK, bU, bV, bW, u, fa, aL, r int64
	V = 0
	bX = m.G1
	if bX == 2 {
		goto n
	}
	D = l0
	aM = l1
	s = l2
	aN = V
	W = V
	X = V
	t = 0
o:
	b8 = m.G1
	if b8 == 2 {
		goto p
	}
	j = V
q:
	cf = m.G1
	if cf == 0 {
		goto r
	}
	Y = aM
	d = aN
s:
	ck = m.G1
	aO = 0
	if base.B2i32(ck == aO)|base.B2i32(j == aO) != 0 {
		goto t
	}
	am = Y
u:
	cn = m.G1
	if cn != 0 {
		goto v
	}
	Z = base.B2i32(am == 0)
w:
	co = m.G1
	if co == 0 {
		goto x
	}
	ao = Z
	E = W
	aa = X
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	ap = ao
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(j == 1) != 0 {
		goto B
	}
	aT = aa
C:
	aU = ap
	k = aT
D:
	cx = m.G1
	if cx == 0 {
		goto E
	}
	w = aU
	ar = s
	h = E
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	at = w
	au = ar
H:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 2) != 0 {
		goto I
	}
	a4 = au
J:
	c6 = m.G1
	if c6 == 0 {
		goto K
	}
	a5 = k
L:
	F = at
	x = a4
	e = a5
f:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
N:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(j == 3) != 0 {
		goto O
	}
	y = x
P:
	dc = m.G1
	if dc == 0 {
		goto Q
	}
	A = F
	H = y
	Q = h
	U = t
R:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
T:
	dv = m.G1
	if dv != 0 {
		goto U
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	bl = dw
V:
	dx = m.G1
	if bl|dx == 0 {
		goto W
	}
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(j == 5) != 0 {
		goto X
	}
Y:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(j == 6) != 0 {
		goto Z
	}
aa:
	ej = m.G1
	if ej == 0 {
		goto d
	}
	aF = Q
ab:
	ek = m.G1
	if ek == 0 {
		goto ac
	}
	bH = H
	bI = aF
	bJ = e
	bW = U
ad:
	J = A
	K = bH
	L = bI
	N = bJ
	u = bW
g:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(j == 7) != 0 {
		goto ae
	}
af:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto ag
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+17)))
	T = bK
	bL = base.B2i32(eq&144 == 0)
ah:
	if bL != 0 {
		goto ai
	}
	bM = 1
aj:
	if bM != 0 {
		goto ak
	}
al:
	eX = m.G1
	if eX == 0 {
		goto am
	}
d:
	eZ = m.G1
	if eZ == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
n:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 32
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	e9 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	D = b2
	aM = b7
	s = b3
	aN = b4
	W = b5
	X = b6
	t = e9
	goto o
b:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = q
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = r
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 32
	m.StepsLeft = b
	return
p:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	j = ce
	goto q
r:
	cg = m.G0
	g = cg + -64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(g))) = C
	ch = *(*int32)(unsafe.Add(a, uint32(D)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = cj
	d = g
	goto s
t:
	m.StepsLeft = b - 1
	cl = Fn2182(m, Y, d)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		l = Y
		n = s
		o = W
		p = X
		r = t
		q = 0
		goto b
	}
	am = cl
	goto u
v:
	Z = am
	goto w
x:
	if Z == 0 {
		goto ap
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if an == 0 {
		goto d
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(an)+16)))
	aQ = 514
	ao = base.B2i32(aP&aQ != aQ)
	E = an
	aa = aP
	goto y
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cq = Fn2195(m, d, 0, cp, 1)
	a = m.M
	b = m.StepsLeft
	J = Z
	K = s
	L = W
	N = X
	u = base.I64_extend_i32_u(cq)
	goto g
z:
	if ao != 0 {
		goto aq
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+18)))
	cs = base.B2i32(aR != 1)
	if aR == 1 {
		ct = *(*int32)(unsafe.Add(a, uint32(E)+8))
		aU = cs
		k = ct
		goto D
	}
aq:
	aS = aa & 1
	if aS != 0 {
		goto d
	}
	ap = aS
	goto A
B:
	aq = 1
	m.StepsLeft = b - 1
	cv = Fn1677(m, E, aq)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == aq {
		l = ap
		n = s
		o = E
		p = aa
		r = t
		q = aq
		goto b
	}
	aT = cv
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	if k == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+16)))
	w = aW
	ar = base.B2i32(aW&2 == 0)
	h = aV
	goto F
G:
	if ar != 0 {
		goto ar
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if cz == 1 {
		cA = *(*int32)(unsafe.Add(a, uint32(h)+12))
		F = w
		x = cA
		e = k
		goto f
	}
ar:
	if w&16 != 0 {
		goto as
	}
	aZ = 0
	as = w & 1
	if as != 0 {
		F = as
		x = aZ
		e = k
		goto f
	}
	at = as
	au = aZ
	goto H
as:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cB = base.B2i32(w&1024 == 0)
	if w&1024 == 0 {
		F = cB
		x = aX
		e = k
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	F = aY
	x = aX + aY
	e = k
	goto f
I:
	cD = m.G1
	if cD == 2 {
		goto at
	}
	ab = h
	ac = 1
au:
	cK = m.G1
	cL = m.G1
	if cL == 2 {
		goto av
	}
	a1 = 0
aw:
	if base.B2i32(cK == 0)|base.B2i32(a1 == 0) != 0 {
		goto ax
	}
	a2 = ac
ay:
	cU = m.G1
	if cU == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c5 = m.G1
	if c5 == 1 {
		l = at
		n = au
		o = h
		p = k
		r = t
		q = 2
		goto b
	}
	a4 = av
	goto J
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a0)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ab = cI
	ac = cJ
	goto au
aA:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ab
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ac
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	av = 0
	goto h
av:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a1 = cR
	goto aw
ax:
	m.StepsLeft = b - 1
	cS = Fn1677(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto aA
	}
	a2 = cS
	goto ay
az:
	if a2 != 0 {
		cV = *(*int32)(unsafe.Add(a, uint32(ab)+12))
		av = cV
		goto h
	}
	av = 0
	goto h
K:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = c7
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	goto N
O:
	m.StepsLeft = b - 1
	da = Fn2183(m, d, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		l = F
		n = x
		o = h
		p = e
		r = t
		q = 3
		goto b
	}
	y = da
	goto P
Q:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	if a6 != 0 {
		ag = a6
		ah = y
		ai = h
		al = t
		goto i
	}
	a7 = base.B2i32(y <= 0)
	if y <= 0 {
		ag = a7
		ah = y
		ai = h
		al = t
		goto i
	}
	aw = y - 1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 1
	ad = aw + a8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aw+e+a8))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[39]))))
	if dd != 0 {
		aw = ad
		goto aB
	}
	ak = 0
	if G == 0 {
		J = a7
		K = ad
		L = G
		N = e
		u = ak
		goto g
	}
	ax = ad + e
	c = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = ax + c
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch a9 - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto aC
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto aD
	default:
	}
	switch a9 - 194 {
	case 0:
		goto aE
	default:
	case 31:
		goto aF
	case 32:
		goto aG
	case 33:
		goto aH
	case 45:
		goto aI
	}
a:
	z = c + ad
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	bi = 0
	bj = base.B2i32(dr == bi)
	if bj == bi {
		goto aJ
	}
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+37)) = uint8(ds)
	bk = base.B2i32(0 < z)
	if 0 < z {
		J = bk
		K = z
		L = G
		N = e
		u = ak
		goto g
	}
	ag = bk
	ah = z
	ai = G
	al = ak
i:
	A = ag
	H = ah
	Q = ai
	U = al
	goto R
aK:
	P = c + 2
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = ax + P
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if af != 226 {
		goto aM
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ay+1))))
	if dq != 128 {
		goto j
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ay+2))))
	if bf&254 == 168 {
		goto aN
	}
j:
	P = P + 1
	goto aL
aE:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if dp != 160 {
		goto a
	}
	c = c + 2
	goto c
aF:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if dn != 154 {
		goto a
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if do != 128 {
		goto a
	}
	c = c + 3
	goto c
aG:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	switch dl - 128 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
		goto a
	}
aH:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if dj != 128 {
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if dk != 128 {
		goto a
	}
	c = c + 3
	goto c
aI:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if dh != 187 {
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if di != 191 {
		goto a
	}
	c = c + 3
	goto c
aD:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	switch de - 42 {
	case 0:
		goto aQ
	default:
		goto a
	case 5:
		goto aK
	}
aC:
	c = c + 1
	goto c
aQ:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if df == 0 {
		goto a
	}
	ae = c + 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = ax + ae
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba-1))))
	if bb != 47 {
		goto aS
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ba-2))))
	if dg == 42 {
		c = ae
		goto c
	}
aT:
	ae = ae + 1
	goto aR
aS:
	if bb == 0 {
		goto a
	}
	goto aT
aP:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if dm != 159 {
		goto a
	}
	c = c + 3
	goto c
aO:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if 0 <= base.I32_extend8_s(bc) {
		goto a
	}
	bd = bc & 255
	if 139 <= uint32(bd) {
		goto aU
	}
aV:
	c = c + 3
	goto c
aU:
	be = bd - 168
	if 7 < uint32(be) {
		goto a
	}
	if int32(1)<<(uint(be)%32)&131 == 0 {
		goto a
	}
	goto aV
k:
	c = bg + base.B2i32(bh != 0)
	goto c
aN:
	bg = P + 2
	bh = bf
	goto k
aM:
	if 13 < uint32(af) {
		goto j
	}
	if int32(1)<<(uint(af)%32)&9217 == 0 {
		goto j
	}
	bg = P
	bh = af
	goto k
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	ag = bj
	ah = z
	ai = G
	al = ak
	goto i
S:
	m.StepsLeft = b - 1
	Fn2185(m, d)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		l = A
		n = H
		o = Q
		p = e
		r = U
		q = 4
		goto b
	}
	goto T
U:
	bl = A
	goto V
W:
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if az != 0 {
		aF = az
		goto ab
	}
	J = A
	K = H
	L = az
	N = e
	u = 1
	goto g
X:
	m.StepsLeft = b - 1
	Fn2185(m, d)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		l = A
		n = H
		o = Q
		p = e
		r = U
		q = 5
		goto b
	}
	goto Y
Z:
	bm = 0
	dB = m.G1
	if dB == 2 {
		goto aW
	}
	I = D
	aA = bm
aX:
	dI = m.G1
	if dI == 2 {
		goto aY
	}
	aB = bm
aZ:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto a0
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+17)))
	R = bo
	bp = base.B2i32(dR&144 == 0)
a1:
	if bp != 0 {
		goto a2
	}
	bq = 1
a3:
	if bq != 0 {
		goto a4
	}
a5:
	dW = m.G1
	if dW == 0 {
		goto a6
	}
a7:
	aC = R
a8:
	dY = m.G1
	if dY == 0 {
		goto a9
	}
	i = I
	aD = aC
ba:
	d0 = m.G1
	if d0 == 0 {
		goto bb
	}
	aE = aD
bc:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aB == 1) != 0 {
		goto bd
	}
be:
	d7 = m.G1
	if d7 == 0 {
		goto bf
	}
e:
	ei = m.G1
	if ei == 1 {
		l = A
		n = H
		o = Q
		p = e
		r = U
		q = 6
		goto b
	}
	goto aa
aW:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 8
	dF = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bn)))
	dH = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	I = dG
	aA = dH
	goto aX
l:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bB
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bz
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bA
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 8
	goto e
aY:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aB = dO
	goto aZ
a0:
	R = aA
	bp = aA
	goto a1
a2:
	bq = dP
	goto a3
a4:
	dS = m.G1
	br = 0
	if base.B2i32(dS == br)|base.B2i32(aB == br) != 0 {
		goto bg
	}
bh:
	dU = m.G1
	if dU == 0 {
		goto bi
	}
	goto a5
bg:
	m.StepsLeft = b - 1
	Fn1730(m, R)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bz = I
		bA = R
		bB = 0
		goto l
	}
	goto bh
bi:
	dV = *(*int32)(unsafe.Add(a, uint32(I)))
	aC = dV
	goto a8
a6:
	dX = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(dX)
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 7
	bs = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+83)))
	i = bs
	aD = dZ
	goto ba
bb:
	if aD != 0 {
		goto e
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if d1 != 0 {
		goto e
	}
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < d3 {
		goto bj
	}
bk:
	bt = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(bt)
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = d4 + 1
	bu = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if bu == bt {
		goto e
	}
	aE = bu
	goto bc
bj:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto bk
bd:
	m.StepsLeft = b - 1
	Fn1725(m, aE, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bv = 1
	d6 = m.G1
	if d6 == bv {
		bz = i
		bA = aE
		bB = bv
		goto l
	}
	goto be
bf:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = 7
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+164))
	if bx == 0 {
		goto e
	}
	S = bx
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 7
	d8 = *(*int32)(unsafe.Add(a, uint32(S)+40))
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = d8 + 1
	by = *(*int32)(unsafe.Add(a, uint32(S)+164))
	if by != 0 {
		S = by
		goto bl
	}
	goto e
ac:
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = el
	aG = aF
	aK = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if aH != 0 {
		goto bn
	}
	bF = aj
	bG = aG
	bV = aK
bo:
	bH = bF
	bI = bG
	bJ = aH
	bW = bV + 1
	goto ad
bn:
	bD = 1
	bE = aj + bD
	bU = base.I64_extend_i32_u(base.B2i32(-65 < aH)) + aK
	aI = aG - bD
	if aI != 0 {
		aj = bE
		aG = aI
		aK = bU
		goto bm
	}
	bF = bE
	bG = aI
	bV = bU
	goto bo
ae:
	m.StepsLeft = b - 1
	Fn2185(m, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		l = J
		n = K
		o = L
		p = N
		r = u
		q = 7
		goto b
	}
	goto af
ag:
	T = K
	bL = D
	goto ah
ai:
	bM = eo
	goto aj
ak:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(j == 8) != 0 {
		goto bp
	}
bq:
	eW = m.G1
	if eW == 0 {
		goto d
	}
	goto al
bp:
	bN = 0
	es = m.G1
	if es == 2 {
		goto br
	}
	O = T
	aL = u
bs:
	ey = m.G1
	if ey == 2 {
		goto bt
	}
	bP = bN
bu:
	eF = m.G1
	eG = m.G1
	if eG != 0 {
		goto bv
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(O)+17)))
	bQ = base.B2i32(eH&144 == 0)
bw:
	if bQ != 0 {
		goto bx
	}
	bR = 1
by:
	aJ = 0
	eI = m.G1
	if base.B2i32(eI == aJ)|base.B2i32(bP == aJ) != 0 {
		goto bz
	}
	bS = aJ
bA:
	if bS != 0 {
		goto bB
	}
bC:
	eK = m.G1
	if eK == 0 {
		goto bD
	}
m:
	eV = m.G1
	if eV == 1 {
		l = J
		n = T
		o = L
		p = N
		r = u
		q = 8
		goto b
	}
	goto bq
br:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 12
	ew = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(bO)))
	fa = *(*int64)(unsafe.Add(a, uint32(bO)+4))
	O = ex
	aL = fa
	goto bs
bE:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = O
	*(*int64)(unsafe.Add(a, uint32(bT)+4)) = aL
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	goto m
bt:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bP = eE
	goto bu
bv:
	bQ = bN
	goto bw
bx:
	bR = eF
	goto by
bz:
	bS = bR
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn1730(m, O)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bE
	}
	goto bC
bD:
	eL = 4
	*(*uint16)(unsafe.Add(a, uint32(O)+16)) = uint16(eL)
	*(*int64)(unsafe.Add(a, uint32(O))) = aL
	goto m
am:
	eY = 4
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(eY)
	*(*int64)(unsafe.Add(a, uint32(T))) = u
	goto d
an:
	m.G0 = d - -64
	goto ao
}
func Fn2857(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, aM, aN, aO, aP, aQ, p, aR, aS, aT, aU, aV, aW, R, q, aa int32
	var ab, ac, C, aX, aY, aZ, a0, a1, a2, a3, i, a4, a5, ad, S, ae int32
	var a6, a7, e, w, b, f, a8, af, a9, ag, ba, bb, D, bc, ah, T int32
	var bd, ai, aj, ak, al, be, am, bf, E, c, bg, bh, an, bi, ao, bj int32
	var bk, bl, x, bm, bn, bo, bp, bq, U, br, ap, aq, ar, F, bs, as int32
	var bt, V, at, au, av, bu, bv, aw, G, y, bw, bx, by, H, bz, bA int32
	var ax, I, z, bB, bC, bD, J, bE, bF, ay, K, L, bG, bH, bI, A int32
	var bJ, az, aA, bK, aB, N, O, bL, bM, bN, aC, g, r, s, bO, bP int32
	var W, bQ, bR, bS, aD, X, bT, bU, bV, aE, Y, bW, j, k, l, n int32
	var bX, bY, bZ, b0, b1, b2, t, b3, b4, b5 int32
	var b6, aF, b7, h, aG, P, aH, Q, aI, B, aJ, Z, u, aK, aL, o int64
	v = 0
	aM = m.G1
	if aM == 2 {
		goto d
	}
	R = l0
	q = l1
	aa = v
	ab = v
	ac = v
	C = v
	aF = 0
e:
	aX = m.G1
	if aX == 2 {
		goto f
	}
	i = v
g:
	a4 = m.G1
	if a4 == 0 {
		goto h
	}
	e = R
	w = aa
	b = ab
	f = ac
	h = aF
i:
	a8 = m.G1
	if w != 0 {
		goto j
	}
	af = 1
k:
	if af != 0 {
		goto l
	}
	ak = w
	al = C
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	E = ak
	c = al
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	x = E
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	U = x
y:
	br = m.G1
	if br != 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ap != 0 {
		goto A
	}
	aq = U
B:
	ar = aq
C:
	F = ar
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	at = f
F:
	au = F
	av = at
G:
	bu = m.G1
	if bu == 0 {
		goto H
	}
	G = au
	y = av
	P = h
I:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	H = G
K:
	bz = m.G1
	if bz == 0 {
		goto L
	}
	I = H
	z = y
	Q = P
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	J = I
O:
	bE = m.G1
	if bE == 0 {
		goto P
	}
	K = J
	L = z
	B = Q
Q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
	A = K
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	N = A
	O = L
	Z = B
U:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
	aC = N
W:
	g = aC
	r = O
	s = c
	u = Z
b:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	W = r
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	X = W
	aL = u
aa:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
	aE = g
ac:
	Y = aE
c:
	bW = m.G1
	if bW == 0 {
		goto ad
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
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b6 = *(*int64)(unsafe.Add(a, uint32(p)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = aR
	q = aW
	aa = aS
	ab = aT
	ac = aU
	C = aV
	aF = b6
	goto e
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = n
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = l
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 32
	m.StepsLeft = d
	return 0
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	i = a3
	goto g
h:
	a5 = m.G0
	ad = a5 - 160
	m.G0 = ad
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b7 = *(*int64)(unsafe.Add(a, uint32(a6)+40))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	e = ae
	w = base.B2i32(a7 == 0)
	b = ad
	f = S
	h = b7
	goto i
j:
	af = a8
	goto k
l:
	a9 = m.G1
	ag = 0
	if base.B2i32(a9 == ag)|base.B2i32(i == ag) != 0 {
		goto ae
	}
	D = w
af:
	bc = m.G1
	if bc == 0 {
		goto ag
	}
	aj = C
ah:
	ak = D
	al = aj
	goto m
ae:
	m.StepsLeft = d - 1
	ba = Fn2842(m, f)
	a = m.M
	d = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = w
		k = f
		l = C
		o = h
		n = 0
		goto a
	}
	D = ba
	goto af
ag:
	ah = 0
	T = base.B2i32(D == ah)
	if T != ah {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
		aj = T
		goto ah
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = h
	g = D
	r = ai
	s = T
	u = h
	goto b
n:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(am)+52))
	E = base.B2i32(bf == 0)
	c = am
	goto o
p:
	if E != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(an)+40)) = h
	au = an
	av = f
	goto G
r:
	m.StepsLeft = d - 1
	Fn2830(m, c)
	a = m.M
	d = m.StepsLeft
	ao = 1
	bj = m.G1
	if bj == ao {
		j = E
		k = f
		l = c
		o = h
		n = ao
		goto a
	}
	goto s
t:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	x = bl
	goto u
v:
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = bn
	goto D
x:
	m.StepsLeft = d - 1
	bp = Fn1865(m, x)
	a = m.M
	d = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = x
		k = f
		l = c
		o = h
		n = 2
		goto a
	}
	U = bp
	goto y
z:
	ar = U
	goto C
A:
	aq = ap
	goto B
E:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(V)+40)) = h
	if F != 0 {
		g = F
		r = V
		s = c
		u = h
		goto b
	}
	at = V
	goto F
H:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aw = 16910038
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	G = b + 128
	y = bv
	P = aG
	goto I
J:
	m.StepsLeft = d - 1
	bx = Fn2800(m, y, 0, 16943193, G)
	a = m.M
	d = m.StepsLeft
	by = m.G1
	if by == 1 {
		j = G
		k = y
		l = c
		o = P
		n = 3
		goto a
	}
	H = bx
	goto K
L:
	if H != 0 {
		g = H
		r = y
		s = c
		u = P
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ax = 16782821
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	I = b + 96
	z = bA
	Q = aH
	goto M
N:
	m.StepsLeft = d - 1
	bC = Fn2800(m, z, 0, 16943193, I)
	a = m.M
	d = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = I
		k = z
		l = c
		o = Q
		n = 4
		goto a
	}
	J = bC
	goto O
P:
	if J != 0 {
		g = J
		r = z
		s = c
		u = Q
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ay = 16862401
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	K = b - -64
	L = bF
	B = aI
	goto Q
R:
	m.StepsLeft = d - 1
	bH = Fn2800(m, L, 0, 16943193, K)
	a = m.M
	d = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = K
		k = L
		l = c
		o = B
		n = 5
		goto a
	}
	A = bH
	goto S
T:
	az = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aA = base.B2i32(az == 0)
	if az == 0 {
		g = A
		r = aA
		s = c
		u = B
		goto b
	}
	if A != 0 {
		g = A
		r = aA
		s = c
		u = B
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aB = 16863984
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	N = b + 32
	O = bK
	Z = aJ
	goto U
V:
	m.StepsLeft = d - 1
	bM = Fn2800(m, O, 0, 16943193, N)
	a = m.M
	d = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		j = N
		k = O
		l = c
		o = Z
		n = 6
		goto a
	}
	aC = bM
	goto W
X:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	W = base.B2i32(bP == 0)
	goto Y
Z:
	if W == 0 {
		goto ai
	}
aj:
	if g != 0 {
		Y = g
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aD = 16790003
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	X = bS
	aL = aK
	goto aa
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bR == 0 {
		Y = g
		goto c
	}
	goto aj
ab:
	m.StepsLeft = d - 1
	bU = Fn2800(m, X, 0, 16943193, b)
	a = m.M
	d = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = g
		k = X
		l = s
		o = aL
		n = 7
		goto a
	}
	aE = bU
	goto ac
ad:
	m.G0 = b + 160
	m.StepsLeft = d
	return Y
}
func Fn2864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aq, ar, as, at, au, h, av, aw, ax, ay, az, aA, aB, aC, d int32
	var f, e, i, aa, y, j, u, aD, aE, aF, aG, aH, aI, aJ, g, aK int32
	var aL, z, aM, ab, aN, ac, aO, aP, E, aQ, aR, U, aS, aT, F, aU int32
	var aV, G, aW, aX, ad, aY, A, aZ, a0, a1, H, a2, a3, a4, v, a5 int32
	var a6, I, a7, a8, a9, V, ba, bb, bc, W, bd, be, bf, w, ae, af int32
	var ag, J, bg, bh, K, bi, bj, bk, L, bl, c, N, O, bm, bn, X int32
	var bo, ah, bp, P, Q, B, C, bq, br, bs, D, bt, bu, R, bv, bw int32
	var S, bx, by, bz, Y, bA, bB, bC, bD, bE, ai, aj, ak, al, bF, bG int32
	var Z, bH, bI, bJ, k, l, n, o, p, q, r, s, bK, bL, bM, bN int32
	var bO, bP, t, bQ, bR, bS int32
	var am, an, ao, ap, T, bT, bU, bV int64
	_, _, _, _ = bb, be, bB, bD
	x = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	d = l0
	f = l1
	e = l2
	i = l3
	aa = x
	y = x
	j = x
	u = x
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	g = x
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	z = aa
j:
	aM = m.G1
	if z != 0 {
		goto k
	}
	ab = 1
l:
	if ab == 0 {
		U = z
		goto d
	}
	aN = m.G1
	ac = 0
	if base.B2i32(aN == ac)|base.B2i32(g == ac) != 0 {
		goto m
	}
	E = z
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	U = E
d:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	F = U
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	G = F
s:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	A = G
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	H = y
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	v = A
y:
	a5 = m.G1
	if a5 == 0 {
		goto z
	}
	I = H
A:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	V = I
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	ag = v
	J = V
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	K = ag
G:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
	L = K
I:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	c = L
	N = J
	O = j
b:
	bm = m.G1
	if bm == 0 {
		goto K
	}
	P = d
	Q = N
	B = O
	C = u
L:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
	D = P
N:
	bt = m.G1
	if bt == 0 {
		goto O
	}
	R = f
P:
	bv = m.G1
	if bv == 0 {
		goto Q
	}
	S = R
R:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
	Y = e
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	aj = S
V:
	ak = aj
	al = Y
W:
	bF = m.G1
	if bF == 0 {
		goto X
	}
	Z = ak
Y:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 7) != 0 {
		goto Z
	}
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 32
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	az = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = av
	f = aC
	e = aw
	i = ax
	aa = ay
	y = az
	j = aA
	u = aB
	goto f
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = s
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = r
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 32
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
	g = aJ
	goto h
i:
	aL = *(*int32)(unsafe.Add(a, _consts[40]))
	z = aL
	goto j
k:
	ab = aM
	goto l
m:
	m.StepsLeft = b - 1
	aO = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		k = d
		l = f
		n = e
		o = z
		p = y
		q = j
		r = u
		s = 0
		goto a
	}
	E = aO
	goto n
o:
	aR = base.B2i32(E == 0)
	if E == 0 {
		U = aR
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return 7
p:
	aT = *(*int32)(unsafe.Add(a, _consts[23]))
	F = base.B2i32(aT == 0)
	goto q
r:
	if F != 0 {
		ag = F
		J = y
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
	G = aV
	goto s
t:
	m.StepsLeft = b - 1
	aX = m.T0[G].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aY = m.G1
	if aY == ad {
		k = d
		l = f
		n = e
		o = G
		p = y
		q = j
		r = u
		s = ad
		goto a
	}
	A = aX
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(a0) <= 35 {
		goto ac
	}
ad:
	am = *(*int64)(unsafe.Add(a, _consts[31]))
	if am <= 0 {
		goto c
	}
	an = base.I64_extend_i32_s(A)
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[25])))
	if am-an <= ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
c:
	a1 = *(*int32)(unsafe.Add(a, _consts[33]))
	H = a1
	goto w
ac:
	*(*int32)(unsafe.Add(a, _consts[30])) = 36
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	ap = *(*int64)(unsafe.Add(a, _consts[34]))
	if ap == 0 {
		goto c
	}
	if ao < ap-an {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return 7
x:
	m.StepsLeft = b - 1
	a3 = m.T0[H].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		k = d
		l = f
		n = e
		o = A
		p = H
		q = j
		r = u
		s = 2
		goto a
	}
	v = a3
	goto y
z:
	if v != 0 {
		a6 = *(*int32)(unsafe.Add(a, _consts[24]))
		I = a6
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return 7
B:
	m.StepsLeft = b - 1
	a8 = m.T0[I].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		k = d
		l = f
		n = e
		o = v
		p = I
		q = j
		r = u
		s = 3
		goto a
	}
	V = a8
	goto C
D:
	bb = 18699368
	bc = *(*int32)(unsafe.Add(a, _consts[25]))
	W = bc + V
	*(*int32)(unsafe.Add(a, _consts[25])) = W
	bd = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(bd) < uint32(W) {
		goto af
	}
ag:
	be = 18699404
	bf = *(*int32)(unsafe.Add(a, _consts[26]))
	w = bf + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = w
	ae = *(*int32)(unsafe.Add(a, _consts[36]))
	af = base.B2i32(uint32(w) <= uint32(ae))
	if uint32(w) <= uint32(ae) {
		c = v
		N = w
		O = af
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = w
	c = v
	N = w
	O = af
	goto b
af:
	*(*int32)(unsafe.Add(a, _consts[35])) = W
	goto ag
F:
	bh = *(*int32)(unsafe.Add(a, _consts[33]))
	K = bh
	goto G
H:
	m.StepsLeft = b - 1
	bj = m.T0[K].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		k = d
		l = f
		n = e
		o = K
		p = J
		q = j
		r = u
		s = 4
		goto a
	}
	L = bj
	goto I
J:
	if L != 0 {
		c = L
		N = J
		O = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return 7
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	bT = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bV
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != 0 {
		goto ah
	}
	ah = 12
ai:
	bp = *(*int32)(unsafe.Add(a, uint32(ah+d)))
	P = bp
	Q = X
	B = bo
	C = c + 32
	goto L
ah:
	ah = 28
	goto ai
M:
	m.StepsLeft = b - 1
	br = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, f, e, C)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = P
		l = f
		n = e
		o = c
		p = Q
		q = B
		r = C
		s = 5
		goto a
	}
	D = br
	goto N
O:
	if D != 0 {
		bu = *(*int32)(unsafe.Add(a, _consts[23]))
		R = base.B2i32(bu == 0)
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	m.StepsLeft = b
	return 0
Q:
	if R != 0 {
		ak = R
		al = e
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, _consts[24]))
	S = bw
	goto R
S:
	m.StepsLeft = b - 1
	by = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		k = D
		l = S
		n = e
		o = c
		p = Q
		q = B
		r = C
		s = 6
		goto a
	}
	Y = by
	goto T
U:
	bB = 18699368
	bC = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = bC - Y
	bD = 18699404
	bE = *(*int32)(unsafe.Add(a, _consts[26]))
	ai = bE - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = ai
	aj = ai
	goto V
X:
	bG = *(*int32)(unsafe.Add(a, _consts[27]))
	Z = bG
	goto Y
Z:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		k = D
		l = Z
		n = al
		o = c
		p = Q
		q = B
		r = C
		s = 7
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return D
}
func Fn2947(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, br, bs, bt, bu, bv, e, bw, bx, by, bz, bA, bB, bC, bD, c int32
	var n, ar, as, at, D, au, av, bE, bF, bG, bH, bI, bJ, bK, E, bL int32
	var bM, aw, bN, ax, ay, F, G, w, o, x, bO, az, bP, bQ, bR, p int32
	var H, y, bS, aA, aB, I, J, aC, bT, bU, aD, bV, bW, z, r, bX int32
	var aE, bY, aF, bZ, b0, K, b1, aG, S, b2, b3, aH, b4, s, b5, aI int32
	var aJ, aK, T, b6, aL, aM, aN, aO, aP, b7, U, V, aQ, t, k, q int32
	var u, W, v, aR, L, aS, aT, A, b8, aU, N, d, X, b9, Y, ca int32
	var cb, cc, aV, aW, Z, f, aX, aY, aZ, h, aa, a0, a1, a2, ab, a3 int32
	var B, a4, O, a5, ac, a6, a7, ad, P, a8, a9, ba, bb, bc, bd, cd int32
	var be, i, ce, bf, cf, Q, ae, af, cg, ag, bg, bh, bi, ch, ci, ah int32
	var ai, cj, ck, cl, cm, aj, ak, al, am, an, cn, co, cp, cq, cr, cs int32
	var g, ct, cu, cv int32
	var bj, cw, cx, bk, bl, cy, bm, bn, cz, C, ao, R, l, bo, bp, cA int64
	var cB, ap, bq, cC, aq int64
	j = 0
	bj = 0
	br = m.G1
	if br == 2 {
		goto g
	}
	c = l0
	n = l1
	ar = j
	as = j
	at = j
	D = j
	au = j
	av = j
	bk = bj
	bl = bj
h:
	bE = m.G1
	if bE == 2 {
		goto i
	}
	E = j
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	F = ar
	G = as
	w = at
	o = au
	x = av
	C = bk
	ao = bl
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	p = n
	H = F
	y = G
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	I = H
	J = D
	aC = j
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	z = I
	r = J
	l = C
r:
	bX = m.G1
	if z != 0 {
		goto s
	}
	aE = 1
t:
	if aE != 0 {
		goto u
	}
	S = z
v:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(E == 1) != 0 {
		goto w
	}
	s = r
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
	aJ = S
z:
	aK = aJ
	T = s
	bo = l
A:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	aM = p
C:
	aN = aM
	aO = aK
	aP = T
	bp = bo
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	Q = aN
	ae = aO
	af = aP
	ap = bp
e:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	ag = Q
	bg = ae
	bh = y
	bi = af
	bq = ap
G:
	ch = m.G1
	if ch == 0 {
		goto H
	}
	ah = bg
	ai = bh
I:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(E == 2) != 0 {
		goto J
	}
K:
	cl = m.G1
	if cl == 0 {
		goto L
	}
b:
	cm = m.G1
	if cm == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 48
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cw = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cx = *(*int64)(unsafe.Add(a, uint32(e)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bw
	n = bD
	ar = bx
	as = by
	at = bz
	D = bA
	au = bB
	av = bC
	bk = cw
	bl = cx
	goto h
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = an
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ao
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 48
	m.StepsLeft = b
	return
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	E = bK
	goto j
k:
	bM = m.G0
	aw = bM - 16
	m.G0 = aw
	cy = *(*int64)(unsafe.Add(a, uint32(n)+88))
	*(*int64)(unsafe.Add(a, uint32(c))) = cy
	bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = *(*int64)(unsafe.Add(a, uint32(n)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+96))
	bn = bm + base.I64_extend_i32_s(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cz = int64(*(*int32)(unsafe.Add(a, uint32(ay)+8)))
	F = base.B2i32(cz < bn)
	G = ay
	w = ax
	o = bN
	x = aw
	C = bn
	ao = bm
	goto l
m:
	if F != 0 {
		ag = n
		bg = F
		bh = G
		bi = D
		bq = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(az)+44))
	if bP != 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	p = az
	H = base.B2i32(bQ < 2)
	y = bR
	goto n
o:
	if H != 0 {
		aN = p
		aO = H
		aP = D
		bp = C
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aB = w + 8
	I = base.B2i32(uint32(aA) < uint32(aB))
	J = aA
	aC = aB
	goto p
q:
	if I == 0 {
		goto O
	}
	if J != 0 {
		goto P
	}
	aD = 64
Q:
	R = base.I64_extend_i32_s(aD)
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(R) < uint64(base.I64_extend_i32_u(aC)) {
		R = R << 1
		goto R
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bW = *(*int32)(unsafe.Add(a, _consts[40]))
	z = bW
	r = bV
	l = R
	goto r
O:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = I
	T = bU
	bo = C
	goto A
P:
	aD = J
	goto Q
s:
	aE = bX
	goto t
u:
	bY = m.G1
	aF = 0
	if base.B2i32(bY == aF)|base.B2i32(E == aF) != 0 {
		goto S
	}
	K = z
T:
	b1 = m.G1
	if K != 0 {
		goto U
	}
	aG = 1
V:
	if aG == 0 {
		Q = p
		ae = K
		af = r
		ap = l
		goto e
	}
	S = K
	goto v
S:
	m.StepsLeft = b - 1
	bZ = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aj = p
		ak = z
		al = y
		am = r
		aq = l
		an = 0
		goto d
	}
	K = bZ
	goto T
U:
	aG = b1
	goto V
w:
	m.StepsLeft = b - 1
	b3 = Fn1672(m, r, l)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b4 = m.G1
	if b4 == aH {
		aj = p
		ak = S
		al = y
		am = r
		aq = l
		an = aH
		goto d
	}
	s = b3
	goto x
y:
	aI = base.B2i32(s == 0)
	if s == 0 {
		Q = p
		ae = aI
		af = s
		ap = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(l)
	aJ = aI
	goto z
B:
	aL = w + T
	*(*int64)(unsafe.Add(a, uint32(aL))) = 0
	aM = aL
	goto C
E:
	U = y + base.I32_wrap_i64(ao)
	V = w + U
	aQ = 0
	t = aQ
	k = U
	q = U
	u = aQ
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = o + 4 + u<<2
	v = u
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if t <= aR {
		goto X
	}
	bf = v + 1
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf != cf {
		W = W + 4
		v = bf
		goto W
	}
	cB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cB
	goto b
X:
	if uint32(V) <= uint32(q) {
		d = q
		X = 0
		goto f
	}
	L = q
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aT = base.B2i32(aS == 1)
	if aS == 1 {
		d = L
		X = aT
		goto f
	}
	A = L
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) <= uint32(A) {
		goto aa
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	aU = A + 1
	if b8 < 0 {
		A = aU
		goto Z
	}
	N = aU
ab:
	if uint32(N) < uint32(V) {
		L = N
		goto Y
	}
	d = N
	X = aT
f:
	if t == aR {
		goto ac
	}
ad:
	if X == 0 {
		goto ae
	}
	aV = d + 2
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	Z = aW & 255
	if 0 <= aW {
		t = Z
		k = d
		q = aV
		u = v
		goto c
	}
	f = d + 1
	aX = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	aY = aX & 255
	if 0 <= aX {
		goto af
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if 0 <= aZ {
		goto ag
	}
	h = x + 8
	aa = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= aa {
		goto ah
	}
	a0 = 255
	a1 = aa & a0
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	ab = a2 & a0
	if 0 <= a2 {
		goto ai
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	B = (a3&127 | a1<<14) & 2080895
	if 0 <= a3 {
		goto aj
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	O = (ab<<14 | a4&127) & 2080895
	if 0 <= a4 {
		goto ak
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ac = a5 | B<<14
	a6 = base.I32_extend8_s(a5)
	if 0 <= a6 {
		goto al
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	ad = a7&255 | O<<14
	P = O | B<<7
	if 0 <= a7 {
		goto am
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	a9 = a8&255 | ac<<14
	if 0 <= a8 {
		goto an
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	bc = bb&255 | ad<<14
	bd = a9 & 2080895
	if 0 <= bb {
		goto ao
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	be = 15
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(bc<<8&532709120|(cd|bd<<(uint(be)%32))) | base.I64_extend_i32_u(int32(uint32(a6)>>3)&be|P<<4)<<32
	i = 9
a:
	ce = *(*int32)(unsafe.Add(a, uint32(x)+8))
	t = ce & 2147483647
	k = d
	q = f + i
	u = v
	goto c
aa:
	N = A
	goto ab
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b9 == 1 {
		goto ap
	}
	Y = d - k
	if Y != 0 {
		goto aq
	}
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cc + Y
	goto ad
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d - k
	goto b
aq:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	base.MemoryCopy(m, ca+cb, k, Y)
	goto ar
ae:
	cA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cA
	goto b
af:
	t = aY | Z<<7&16256
	k = d
	q = d + 3
	u = v
	goto c
ag:
	t = aZ | (aY<<7&16256 | Z<<14&2080768)
	k = d
	q = d + 4
	u = v
	goto c
ah:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aa) & 255
	i = 1
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(a1<<7&16256 | ab)
	i = 2
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(B | ab<<7&16256)
	i = 3
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(O | B<<7)
	i = 4
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(ac|O<<7) | base.I64_extend_i32_u(int32(uint32(B)>>18))<<32
	i = 5
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(ad|ac<<7&266354560) | base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
	i = 6
	goto a
an:
	ba = 7
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(a9&-266354561|ad<<(uint(ba)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(P)>>11))<<32
	i = ba
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(bc&-266354561|bd<<7) | base.I64_extend_i32_u(int32(uint32(P)>>4))<<32
	i = 8
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = 7
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = c + 32
	ai = ci
	goto I
J:
	m.StepsLeft = b - 1
	Fn2958(m, ai, ag, o, ah)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		aj = ag
		ak = ah
		al = ai
		am = bi
		aq = bq
		an = 2
		goto d
	}
	goto K
L:
	cC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cC
	goto b
M:
	m.G0 = x + 16
	goto N
}
func Fn3025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, cV, cW, cX, cY, cZ, h, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c, v, bA, aM, w, bB, aN, bC, bD, c9, da, db, dc, dd, de, df int32
	var i, dg, dh, aO, bE, di, bF, aP, ap, C, aQ, dj, bG, dk, dl, bH int32
	var bI, bJ, aq, aR, bK, bL, aS, bM, aT, dm, bN, bO, bP, bQ, ar, aU int32
	var D, E, k, d, dn, as, at, do, ae, dp, dq, dr, ds, dt, F, du int32
	var dv, dw, dx, dy, dz, e, G, bR, bS, bT, aV, dA, dB, dC, dD, dE int32
	var dF, dG, aW, dH, aX, bU, bV, H, aY, au, dI, dJ, dK, bW, aZ, a0 int32
	var a1, dL, bX, bY, dM, dN, bZ, dO, dP, b0, I, J, a2, dQ, dR, dS int32
	var a3, av, dT, b1, dU, dV, a4, dW, dX, b2, a5, dY, b3, b4, b5, b6 int32
	var dZ, d0, d1, d2, d3, d4, K, d5, d6, d7, af, b7, d8, a6, d9, a7 int32
	var a8, ea, b8, aw, eb, ag, ec, ed, ee, ef, eg, L, eh, ei, ej, ek int32
	var el, em, f, N, b9, ca, cb, a9, en, eo, ep, eq, er, es, et, ba int32
	var eu, bb, cc, cd, O, bc, ax, ev, ew, ex, ce, bd, be, bf, ey, cf int32
	var cg, ez, eA, ch, eB, eC, ci, P, Q, bg, eD, eE, eF, bh, ay, eG int32
	var cj, eH, eI, bi, eJ, eK, ck, bj, eL, cl, cm, cn, co, eM, eN, eO int32
	var eP, eQ, eR, R, eS, eT, eU, ah, eV, cp, cq, x, eW, cr, cs, S int32
	var bk, y, eX, ai, eY, eZ, e0, e1, e2, T, e3, e4, e5, e6, e7, e8 int32
	var g, U, ct, cu, cv, bl, e9, fa, fb, fc, fd, fe, ff, bm, fg, bn int32
	var cw, cx, V, bo, az, fh, fi, fj, cy, bp, bq, br, fk, cz, cA, fl int32
	var fm, cB, fn, fo, cC, W, X, bs, fp, fq, fr, bt, aA, fs, cD, ft int32
	var fu, bu, fv, fw, cE, bv, fx, cF, cG, cH, cI, fy, fz, fA, fB, fC int32
	var fD, Y, fE, fF, fG, aj, fH, z, fI, fJ, ak, fK, cJ, fL, fM, fN int32
	var aB, fO, fP, aC, fQ, fR, fS, fT, Z, fU, fV, aD, bw, cK, cL, aa int32
	var A, aE, aF, aG, fW, fX, fY, fZ, ab, al, am, f0, f1, f2, aH, f3 int32
	var bx, f4, an, f5, cM, f6, f7, f8, aI, f9, by, ga, gb, gc, gd, cN int32
	var ge, cO, gf, aJ, gg, gh, gi, cP, u, gj, l, n, o, p, q, r int32
	var s, gk, gl, gm, gn, gp, gq, j, gr, gs, gt int32
	var gu, aK, gv, cQ, cR, gw, cS, cT, gx, bz, cU, B, gy, aL, ao, ac int64
	var t int64
	ad = 0
	cV = m.G1
	if cV == 2 {
		goto r
	}
	c = l0
	v = l1
	bA = l2
	aM = l3
	w = l4
	bB = ad
	aN = ad
	bC = ad
	bD = ad
	aK = 0
s:
	c9 = m.G1
	if c9 == 2 {
		goto t
	}
	i = ad
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	aP = bA
	ap = bB
	C = bC
	aQ = bD
w:
	dj = m.G1
	bG = 0
	if base.B2i32(dj == bG)|base.B2i32(i == bG) != 0 {
		goto x
	}
y:
	dl = m.G1
	if dl == 0 {
		goto z
	}
	ar = v
	aU = aP
	D = aM
	E = w
	k = ap
	d = aN
	B = aK
A:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	as = ar
	at = aU
C:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	a6 = at
E:
	d9 = m.G1
	if d9 == 0 {
		aa = as
		A = a6
		aE = D
		aF = E
		aG = k
		ac = B
		goto f
	}
	a7 = as
	a8 = a6
F:
	ea = m.G1
	if ea == 0 {
		goto G
	}
	aw = a7
H:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	cp = a8
J:
	cq = aw
	x = cp
K:
	eW = m.G1
	if eW == 0 {
		goto L
	}
	S = cq
	bk = D
	y = E
M:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	z = k
O:
	fI = m.G1
	if fI == 0 {
		goto P
	}
	ak = bk
	aL = B
Q:
	fK = m.G1
	if ak != 0 {
		goto R
	}
	cJ = 1
S:
	if cJ == 0 {
		aC = ak
		goto g
	}
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
	aB = ak
U:
	fO = m.G1
	if fO == 0 {
		goto V
	}
	aC = aB
g:
	fQ = m.G1
	if fQ != 0 {
		goto W
	}
	ao = aL + 1
X:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(i == 5) != 0 {
		goto Y
	}
	Z = aC
Z:
	fU = m.G1
	if fU == 0 {
		goto aa
	}
	cK = y
	cL = z
ab:
	aa = S
	A = x
	aE = Z
	aF = cK
	aG = cL
	ac = ao
f:
	fW = m.G1
	if fW == 0 {
		goto ac
	}
	ab = aE
	al = aF
	am = aG
ad:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
	aH = aa
af:
	f3 = m.G1
	if f3 == 0 {
		goto ag
	}
	an = aH
ah:
	f5 = m.G1
	if an != 0 {
		goto ai
	}
	cM = 1
aj:
	if cM != 0 {
		goto ak
	}
	cN = an
al:
	ge = m.G1
	if ge == 0 {
		goto am
	}
	aJ = cN
h:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
	cP = aJ
ao:
	u = cP
b:
	gj = m.G1
	if gj == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 44
	cZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gu = *(*int64)(unsafe.Add(a, uint32(h)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = c0
	v = c8
	bA = c1
	aM = c2
	w = c3
	bB = c4
	aN = c5
	bC = c6
	bD = c7
	aK = gu
	goto s
a:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = s
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aQ
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 44
	m.StepsLeft = b
	return 0
t:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	i = df
	goto u
v:
	dh = m.G0
	aO = dh - 16
	m.G0 = aO
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	di = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bF
	aP = bE
	ap = bF
	C = aO
	aQ = di
	goto w
x:
	m.StepsLeft = b - 1
	Fn3024(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		l = v
		n = aP
		o = aM
		p = w
		q = ap
		r = aN
		t = aK
		s = 0
		goto a
	}
	goto y
z:
	bH = 0
	if v&256 != 0 {
		goto aq
	}
	aq = bH
	aR = bH
	cR = aK
ar:
	if v&512 != 0 {
		goto as
	}
	aS = aq
	bM = ap
	cT = cR
at:
	if v&1024 != 0 {
		goto au
	}
	bO = aS
	bP = w
	bQ = 0
	cU = cT
av:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v & 255
	ar = base.B2i32(aR == 0)
	aU = bO
	D = aR
	E = bP
	k = bM
	d = bQ
	B = cU
	goto A
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	gv = int64(*(*uint16)(unsafe.Add(a, uint32(bI)+16)))
	cQ = int64(1) << (uint(gv) % 64) & 1125899907104772
	if cQ == 0 {
		goto aw
	}
	bJ = bI
ax:
	aq = 1
	aR = bJ
	cR = cQ
	goto ar
aw:
	bJ = 0
	goto ax
as:
	bK = *(*int32)(unsafe.Add(a, uint32(aq<<2+w)))
	gw = int64(*(*uint16)(unsafe.Add(a, uint32(bK)+16)))
	cS = int64(1) << (uint(gw) % 64) & 1125899907104772
	if cS == 0 {
		goto ay
	}
	bL = bK
az:
	aS = aq + 1
	bM = bL
	cT = cS
	goto at
ay:
	bL = 0
	goto az
au:
	aT = *(*int32)(unsafe.Add(a, uint32(w+aS<<2)))
	gx = int64(*(*uint16)(unsafe.Add(a, uint32(aT)+16)))
	bz = int64(1) << (uint(gx) % 64) & 1125899907104772
	dm = base.B2i32(bz == 0)
	if bz == 0 {
		goto aA
	}
	bN = aT
aB:
	bO = aT
	bP = dm
	bQ = bN
	cU = bz
	goto av
aA:
	bN = 0
	goto aB
B:
	if ar != 0 {
		a7 = ar
		a8 = aU
		goto F
	}
	as = 128
	at = C + 12
	goto C
D:
	ae = 0
	dp = m.G1
	if dp == 2 {
		goto aC
	}
	e = D
	G = at
	bR = ae
	bS = ae
	bT = ae
	aV = ae
aD:
	dA = m.G1
	if dA == 2 {
		goto aE
	}
	aW = ae
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
	H = bR
	aY = bS
	au = bT
aH:
	dI = m.G1
	if dI == 0 {
		goto aI
	}
	a0 = aY
	a1 = aV
aJ:
	dL = m.G1
	bX = 0
	if base.B2i32(dL == bX)|base.B2i32(aW == bX) != 0 {
		goto aK
	}
	bZ = a0
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
	b0 = H
aN:
	I = b0
	J = bZ
	a2 = a1
i:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	a3 = I
	av = a2
aP:
	dT = m.G1
	if dT == 0 {
		goto aQ
	}
aR:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aW == 1) != 0 {
		goto aS
	}
	b2 = au
aT:
	a5 = b2
j:
	dY = m.G1
	if dY == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b7 = 1
	d8 = m.G1
	if d8 == b7 {
		l = as
		n = at
		o = D
		p = E
		q = k
		r = d
		t = B
		s = b7
		goto a
	}
	a6 = af
	goto E
aC:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 24
	dt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e = du
	G = dz
	bR = dv
	bS = dw
	bT = dx
	aV = dy
	goto aD
k:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = b6
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = b5
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 24
	af = 0
	goto c
aE:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aW = dG
	goto aF
aG:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(aX))%64)&1125899907104772 != 0 {
		bV = 514
		H = aX
		aY = base.B2i32(aX&bV != bV)
		au = 0
		goto aH
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	af = bU
	goto c
aI:
	if aY != 0 {
		goto aV
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if dJ == 1 {
		dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
		I = H
		J = dK
		a2 = aV
		goto i
	}
aV:
	bW = 0
	aZ = H & 1
	if aZ != 0 {
		I = H
		J = bW
		a2 = aZ
		goto i
	}
	a0 = bW
	a1 = aZ
	goto aJ
aK:
	bY = 1
	m.StepsLeft = b - 1
	dM = Fn1677(m, e, bY)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bY {
		b3 = H
		b4 = a0
		b5 = a1
		b6 = 0
		goto k
	}
	bZ = dM
	goto aL
aM:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	b0 = dP
	goto aN
aO:
	if I&2 == 0 {
		goto aW
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if dR == 1 {
		dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(G))) = dS
		af = J
		goto c
	}
aW:
	a3 = base.B2i32(I&16 == 0)
	av = I
	goto aP
aQ:
	if a3 == 0 {
		goto aX
	}
	if av&1 != 0 {
		a5 = au
		goto j
	}
	goto aR
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if av&1024 == 0 {
		a5 = b1
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b1 + dU
	af = J
	goto c
aS:
	a4 = 1
	m.StepsLeft = b - 1
	dW = Fn1794(m, e, a4)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == a4 {
		b3 = a3
		b4 = J
		b5 = av
		b6 = a4
		goto k
	}
	b2 = dW
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	af = J
	goto c
G:
	b8 = 0
	if k == b8 {
		cq = a7
		x = b8
		goto K
	}
	aw = C + 12
	goto H
I:
	ag = 0
	ec = m.G1
	if ec == 2 {
		goto aY
	}
	f = k
	N = aw
	b9 = ag
	ca = ag
	cb = ag
	a9 = ag
aZ:
	en = m.G1
	if en == 2 {
		goto a0
	}
	ba = ag
a1:
	eu = m.G1
	if eu == 0 {
		goto a2
	}
	O = b9
	bc = ca
	ax = cb
a3:
	ev = m.G1
	if ev == 0 {
		goto a4
	}
	be = bc
	bf = a9
a5:
	ey = m.G1
	cf = 0
	if base.B2i32(ey == cf)|base.B2i32(ba == cf) != 0 {
		goto a6
	}
	ch = be
a7:
	eB = m.G1
	if eB == 0 {
		goto a8
	}
	ci = O
a9:
	P = ci
	Q = ch
	bg = bf
l:
	eD = m.G1
	if eD == 0 {
		goto ba
	}
	bh = P
	ay = bg
bb:
	eG = m.G1
	if eG == 0 {
		goto bc
	}
bd:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(ba == 1) != 0 {
		goto be
	}
	ck = ax
bf:
	bj = ck
m:
	eL = m.G1
	if eL == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eV = m.G1
	if eV == 1 {
		l = aw
		n = a8
		o = D
		p = E
		q = k
		r = d
		t = B
		s = 2
		goto a
	}
	cp = ah
	goto J
aY:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 24
	eg = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	ei = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(L)+16))
	el = *(*int32)(unsafe.Add(a, uint32(L)+20))
	em = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f = eh
	N = em
	b9 = ei
	ca = ej
	cb = ek
	a9 = el
	goto aZ
n:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = co
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cn
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 24
	ah = 0
	goto d
a0:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	ba = et
	goto a1
a2:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(bb))%64)&1125899907104772 != 0 {
		cd = 514
		O = bb
		bc = base.B2i32(bb&cd != cd)
		ax = 0
		goto a3
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	ah = cc
	goto d
a4:
	if bc != 0 {
		goto bh
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if ew == 1 {
		ex = *(*int32)(unsafe.Add(a, uint32(f)+8))
		P = O
		Q = ex
		bg = a9
		goto l
	}
bh:
	ce = 0
	bd = O & 1
	if bd != 0 {
		P = O
		Q = ce
		bg = bd
		goto l
	}
	be = ce
	bf = bd
	goto a5
a6:
	cg = 1
	m.StepsLeft = b - 1
	ez = Fn1677(m, f, cg)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == cg {
		cl = O
		cm = be
		cn = bf
		co = 0
		goto n
	}
	ch = ez
	goto a7
a8:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	ci = eC
	goto a9
ba:
	if P&2 == 0 {
		goto bi
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if eE == 1 {
		eF = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(N))) = eF
		ah = Q
		goto d
	}
bi:
	bh = base.B2i32(P&16 == 0)
	ay = P
	goto bb
bc:
	if bh == 0 {
		goto bj
	}
	if ay&1 != 0 {
		bj = ax
		goto m
	}
	goto bd
bj:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ay&1024 == 0 {
		bj = cj
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(N))) = cj + eH
	ah = Q
	goto d
be:
	bi = 1
	m.StepsLeft = b - 1
	eJ = Fn1794(m, f, bi)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bi {
		cl = bh
		cm = Q
		cn = ay
		co = bi
		goto n
	}
	ck = eJ
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	ah = Q
	goto d
L:
	cr = 8
	cs = base.B2i32(d == 0)
	if d == 0 {
		aa = cr
		A = x
		aE = cs
		aF = E
		aG = k
		ac = B
		goto f
	}
	S = cr
	bk = cs
	y = c + 24
	goto M
N:
	ai = 0
	eY = m.G1
	if eY == 2 {
		goto bk
	}
	g = d
	U = y
	ct = ai
	cu = ai
	cv = ai
	bl = ai
bl:
	e9 = m.G1
	if e9 == 2 {
		goto bm
	}
	bm = ai
bn:
	fg = m.G1
	if fg == 0 {
		goto bo
	}
	V = ct
	bo = cu
	az = cv
bp:
	fh = m.G1
	if fh == 0 {
		goto bq
	}
	bq = bo
	br = bl
br:
	fk = m.G1
	cz = 0
	if base.B2i32(fk == cz)|base.B2i32(bm == cz) != 0 {
		goto bs
	}
	cB = bq
bt:
	fn = m.G1
	if fn == 0 {
		goto bu
	}
	cC = V
bv:
	W = cC
	X = cB
	bs = br
o:
	fp = m.G1
	if fp == 0 {
		goto bw
	}
	bt = W
	aA = bs
bx:
	fs = m.G1
	if fs == 0 {
		goto by
	}
bz:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(bm == 1) != 0 {
		goto bA
	}
	cE = az
bB:
	bv = cE
p:
	fx = m.G1
	if fx == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fH = m.G1
	if fH == 1 {
		l = S
		n = x
		o = bk
		p = y
		q = k
		r = d
		t = B
		s = 3
		goto a
	}
	z = aj
	goto O
bk:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 24
	e2 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(T)))
	e4 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g = e3
	U = e8
	ct = e4
	cu = e5
	cv = e6
	bl = e7
	goto bl
q:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = cI
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = g
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = cH
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 24
	aj = 0
	goto e
bm:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bm = ff
	goto bn
bo:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(bn))%64)&1125899907104772 != 0 {
		cx = 514
		V = bn
		bo = base.B2i32(bn&cx != cx)
		az = 0
		goto bp
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = cw
	aj = cw
	goto e
bq:
	if bo != 0 {
		goto bD
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if fi == 1 {
		fj = *(*int32)(unsafe.Add(a, uint32(g)+8))
		W = V
		X = fj
		bs = bl
		goto o
	}
bD:
	cy = 0
	bp = V & 1
	if bp != 0 {
		W = V
		X = cy
		bs = bp
		goto o
	}
	bq = cy
	br = bp
	goto br
bs:
	cA = 1
	m.StepsLeft = b - 1
	fl = Fn1677(m, g, cA)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == cA {
		cF = V
		cG = bq
		cH = br
		cI = 0
		goto q
	}
	cB = fl
	goto bt
bu:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	cC = fo
	goto bv
bw:
	if W&2 == 0 {
		goto bE
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if fq == 1 {
		fr = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(U))) = fr
		aj = X
		goto e
	}
bE:
	bt = base.B2i32(W&16 == 0)
	aA = W
	goto bx
by:
	if bt == 0 {
		goto bF
	}
	if aA&1 != 0 {
		bv = az
		goto p
	}
	goto bz
bF:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA&1024 == 0 {
		bv = cD
		goto p
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cD + ft
	aj = X
	goto e
bA:
	bu = 1
	m.StepsLeft = b - 1
	fv = Fn1794(m, g, bu)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bu {
		cF = bt
		cG = X
		cH = aA
		cI = bu
		goto q
	}
	cE = fv
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	aj = X
	goto e
P:
	gy = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	fJ = *(*int32)(unsafe.Add(a, _consts[40]))
	ak = fJ
	aL = gy
	goto Q
R:
	cJ = fK
	goto S
T:
	m.StepsLeft = b - 1
	fM = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		l = S
		n = x
		o = ak
		p = y
		q = z
		r = d
		t = aL
		s = 4
		goto a
	}
	aB = fM
	goto U
V:
	fP = base.B2i32(aB == 0)
	if aB == 0 {
		aC = fP
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	u = 7
	goto b
W:
	ao = aL
	goto X
Y:
	m.StepsLeft = b - 1
	fS = Fn1669(m, ao)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		l = S
		n = x
		o = aC
		p = y
		q = z
		r = d
		t = ao
		s = 5
		goto a
	}
	Z = fS
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	if Z == 0 {
		goto bG
	}
	fV = *(*int32)(unsafe.Add(a, uint32(y)))
	aD = fV + 1
	if aD == 0 {
		aa = S
		A = x
		aE = Z
		aF = aD
		aG = z
		ac = ao
		goto f
	}
	if z != 0 {
		goto bH
	}
	bw = 17013876
bI:
	base.MemoryCopy(m, Z, bw, aD)
	cK = aD
	cL = bw
	goto ab
bG:
	u = 7
	goto b
bH:
	bw = z
	goto bI
ac:
	fX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	ab = fZ
	al = fX
	am = c + 16
	goto ad
ae:
	m.StepsLeft = b - 1
	f1 = Fn2916(m, ab, A, al, aa, 0, am)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		l = aa
		n = A
		o = ab
		p = al
		q = am
		r = d
		t = ac
		s = 6
		goto a
	}
	aH = f1
	goto af
ag:
	if aH != 0 {
		u = aH
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	f4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = f4 + 1
	an = base.B2i32(aQ != 2)
	goto ah
ai:
	cM = f5
	goto aj
ak:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(i == 7) != 0 {
		goto bJ
	}
	aI = an
bK:
	f9 = m.G1
	if f9 == 0 {
		goto bL
	}
	cN = aI
	goto al
bJ:
	m.StepsLeft = b - 1
	f7 = Fn3027(m, c)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		l = an
		n = A
		o = ab
		p = al
		q = am
		r = d
		t = ac
		s = 7
		goto a
	}
	aI = f7
	goto bK
bL:
	if aI != 0 {
		u = aI
		goto b
	}
	by = 0
	ga = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ga != 0 {
		u = by
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+68))
	if gd == 1 {
		u = by
		goto b
	}
	aJ = by
	goto h
am:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gf = base.B2i32(cO == 0)
	if cO == 0 {
		aJ = gf
		goto h
	}
	u = 0
	goto b
an:
	m.StepsLeft = b - 1
	gh = Fn3028(m, c)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		l = aJ
		n = A
		o = ab
		p = al
		q = am
		r = d
		t = ac
		s = 8
		goto a
	}
	cP = gh
	goto ao
ap:
	m.G0 = C + 16
	m.StepsLeft = b
	return u
}
func Fn3190(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dS, dT, dU, dV, dW, f, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d, aA, b6, br, bs, C, y, t, b7, u, d7, d8, d9, ea, eb int32
	var ec, ed, e, ee, b8, b9, bt, aB, ef, ca, eg, eh, c, ei, cb, ej int32
	var cc, cd, ek, bu, ce, bv, aC, H, el, em, ab, ac, en, cf, eo, aD int32
	var ep, eq, er, es, et, I, eu, ev, ew, ex, ey, ez, J, aE, aF, cg int32
	var ch, ci, eA, eB, eC, eD, eE, eF, eG, bw, eH, eI, aG, cj, ck, eJ int32
	var eK, eL, aH, ad, bx, eM, cl, cm, eN, eO, z, eP, eQ, cn, K, by int32
	var aI, bz, eR, co, cp, cq, cr, eS, cs, ct, cu, cv, cw, eT, cx, eU int32
	var eV, cy, cz, cA, cB, cC, eW, eX, eY, eZ, e0, e1, L, e2, e3, e4 int32
	var cD, cE, e5, bA, e6, aJ, e7, cF, ae, e8, bB, e9, fa, fb, fc, fd int32
	var N, fe, ff, fg, fh, fi, fj, bC, aK, aL, aM, cG, cH, fk, fl, fm int32
	var fn, fo, fp, fq, bD, fr, fs, bE, cI, ft, fu, fv, aN, aO, bF, fw int32
	var cJ, cK, fx, fy, A, fz, fA, cL, aP, aQ, bG, fB, cM, cN, cO, fC int32
	var cP, cQ, cR, cS, fD, cT, fE, fF, cU, cV, cW, cX, fG, fH, fI, fJ int32
	var fK, fL, O, fM, fN, fO, cY, fP, af, fQ, cZ, c0, aR, aS, fR, fS int32
	var fT, bH, fU, D, aT, aU, aV, fV, fW, fX, fY, fZ, aW, bI, c1, bJ int32
	var f0, bK, bL, f1, bM, f2, f3, f4, f5, f6, bN, f7, f8, f9, bO, c2 int32
	var bP, ga, gb, gc, gd, ge, gf, gg, bQ, gh, gi, aX, gj, c3, gk, gl int32
	var ag, gm, c4, gn, gp, c5, bR, gq, gr, c6, gs, gt, c7, c8, c9, gu int32
	var gv, gw, gx, gy, gz, bS, gA, gB, gC, da, gD, P, gE, db, E, ah int32
	var ai, B, dc, aY, F, dd, gF, de, bT, Q, gG, df, gH, gI, dg, dh int32
	var di, dj, G, dk, dl, dm, aj, dn, v, do, R, dp, gJ, dq, bU, S int32
	var gK, dr, gL, gM, ds, dt, du, bV, bW, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, aZ, gV, gW, gX, gY, gZ, g0, g1, g2, dv, g3, g4, dw, g5, g6 int32
	var g7, g8, g9, ha, dx, hb, hc, hd, he, hf, dy, hg, bX, hh, ak, a0 int32
	var al, hi, hj, a1, hk, a2, hl, hm, hn, ho, hp, am, hq, hr, hs, ht int32
	var hu, w, T, an, dz, ao, hv, hw, hx, hy, hz, hA, hB, ap, hC, U int32
	var hD, hE, dA, dB, bY, V, W, hF, a3, bZ, b0, hG, dC, hH, hI, dD int32
	var hJ, dE, hK, dF, a4, hL, hM, dG, hN, aq, hO, hP, hQ, hR, a5, a6 int32
	var a7, hS, hT, hU, a8, a9, ba, bb, hV, hW, hX, hY, hZ, h0, ar, h1 int32
	var h2, h3, dH, h4, b1, h5, bc, as, bd, at, be, bf, h6, h7, bg, h8 int32
	var bh, h9, ia, ib, ic, id, au, ie, ig, ih, ii, ij, x, X, av, dI int32
	var aw, ik, il, im, in, io, ip, iq, ax, ir, Y, is, it, dJ, dK, b2 int32
	var Z, aa, iu, bi, b3, b4, iv, dL, iw, ix, dM, iy, dN, iz, dO, bj int32
	var iA, iB, dP, iC, ay, iD, iE, iF, iG, bk, bl, bm, iH, iI, iJ, bn int32
	var bo, bp, bq, iK, iL, iM, iN, iO, iP, az, iQ, iR, iS, dQ, iT, dR int32
	var iU, b5, iV, g, h, i, j, k, l, n, o, p, q, iW, iX, iY int32
	var iZ, i0, i1, r, i2, i3, i4 int32
	_ = gr
	s = 0
	dS = m.G1
	if dS == 2 {
		goto w
	}
	d = l0
	aA = l1
	b6 = s
	br = s
	bs = s
	C = s
	y = s
	t = s
	b7 = s
	u = s
x:
	d7 = m.G1
	if d7 == 2 {
		goto y
	}
	e = s
z:
	ee = m.G1
	if ee == 0 {
		goto A
	}
	bt = b6
	aB = b7
B:
	ef = m.G1
	ca = 0
	if base.B2i32(ef == ca)|base.B2i32(e == ca) != 0 {
		goto C
	}
	c = bs
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	bv = aA
	aC = bt
	H = br
F:
	el = m.G1
	if el == 0 {
		goto G
	}
	ab = bv
	ac = aC
H:
	en = m.G1
	if ac != 0 {
		goto I
	}
	cf = 1
J:
	if cf != 0 {
		goto K
	}
	aJ = ab
L:
	e7 = m.G1
	if e7 == 0 {
		goto M
	}
	ae = ac
N:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 2) != 0 {
		goto O
	}
	af = aJ
P:
	fQ = m.G1
	if fQ == 0 {
		goto Q
	}
	aR = H
	aS = C
R:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bH = ae
T:
	fU = m.G1
	if fU == 0 {
		goto U
	}
V:
	D = af
	aT = bH
	aU = aR
	aV = aS
W:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
aa:
	fZ = m.G1
	if fZ == 0 {
		b5 = D
		goto j
	}
	aW = D
	bI = aT
	c1 = aU
	bJ = aV
ab:
	f0 = m.G1
	if f0 == 0 {
		goto ac
	}
	bK = c1
	bL = y
ad:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	P = aW
af:
	gE = m.G1
	if gE == 0 {
		goto ag
	}
	db = P
	E = bJ
	ah = u
ah:
	ai = d
	B = db
	dc = bI
	aY = bK
	F = bL
	dd = t
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = m.G1
	if gF == 0 {
		goto aj
	}
	bT = dc
	Q = dd
ak:
	gG = m.G1
	if gG == 0 {
		goto al
	}
	G = ai
	dk = B
	dl = bT
	dm = aY
	aj = F
	dn = Q
am:
	v = dk
	do = dl
	R = dm
	dp = dn
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = m.G1
	if gJ == 0 {
		goto ao
	}
	bU = do
	S = dp
ap:
	gK = m.G1
	if gK == 0 {
		goto aq
	}
	bV = bU
	bW = S
ar:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	bX = v
at:
	hh = m.G1
	if hh == 0 {
		b5 = bX
		goto j
	}
	ak = bX
	a0 = bV
	al = bW
k:
	hi = m.G1
	if hi == 0 {
		goto au
	}
	a1 = a0
av:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
	b1 = a1
ax:
	h5 = m.G1
	if h5 == 0 {
		goto ay
	}
	bc = G
	as = ak
	bd = b1
	at = R
	be = aj
	bf = al
l:
	h6 = m.G1
	if h6 == 0 {
		goto az
	}
	bg = bd
aA:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
	dR = bg
aC:
	iU = m.G1
	if iU == 0 {
		goto aD
	}
	b5 = as
j:
	iV = m.G1
	if iV == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 40
	dW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = dX
	aA = d6
	b6 = dY
	br = dZ
	bs = d0
	C = d1
	y = d2
	t = d3
	b7 = d4
	u = d5
	goto x
a:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = q
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = p
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 40
	m.StepsLeft = b
	return 0
y:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	e = ed
	goto z
A:
	b8 = m.G0
	b9 = b8 - 16
	m.G0 = b9
	bt = b8
	aB = b9
	goto B
C:
	m.StepsLeft = b - 1
	eg = Fn6094(m, aA, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = d
		h = aA
		i = bt
		j = br
		k = bs
		l = C
		n = y
		o = t
		p = u
		q = 0
		goto a
	}
	c = eg
	goto D
E:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb&8192 != 0 {
		goto aF
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cc = ej
aG:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if cd&8192 != 0 {
		goto aH
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bu = ek
aI:
	ce = cc + bu
	bv = ce
	aC = base.B2i32(16 < ce)
	H = bu
	goto F
aF:
	cc = int32(uint32(cb)>>15) & 127
	goto aG
aH:
	bu = int32(uint32(cd)>>15) & 127
	goto aI
G:
	if aC != 0 {
		aW = bv
		bI = aC
		c1 = H
		bJ = C
		goto ab
	}
	em = *(*int32)(unsafe.Add(a, _consts[41]))
	ab = em
	ac = 0
	goto H
I:
	cf = en
	goto J
K:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 1) != 0 {
		goto aJ
	}
	bA = ab
aK:
	e6 = m.G1
	if e6 == 0 {
		D = bA
		aT = ac
		aU = H
		aV = C
		goto W
	}
	aJ = bA
	goto L
aJ:
	aD = 0
	ep = m.G1
	if ep == 2 {
		goto aL
	}
	J = ab
	aE = 8199
	aF = 24
	cg = aD
	ch = aD
	ci = aD
aM:
	eA = m.G1
	if eA == 2 {
		goto aN
	}
	bw = aD
aO:
	eH = m.G1
	if eH == 0 {
		goto aP
	}
	aH = cg
	ad = ch
	bx = ci
aQ:
	eM = m.G1
	cl = 0
	if base.B2i32(eM == cl)|base.B2i32(bw == cl) != 0 {
		goto aR
	}
	z = aF
aS:
	eP = m.G1
	eQ = m.G1
	if eQ != 0 {
		goto aT
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if z&3 != 0 {
		by = J
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K&31 != 26 {
		by = K
		goto f
	}
	if K&127002 == 53274 {
		by = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K & -131078
	cp = K
	cq = cn
	cr = ad
aU:
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	cs = cp
	ct = cq
	cu = cr
	cv = base.B2i32(eS&64 == 0)
aV:
	if cv != 0 {
		goto aW
	}
	cw = 1
aX:
	if cw != 0 {
		goto aY
	}
aZ:
	eV = m.G1
	if eV == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cE = 1
	e5 = m.G1
	if e5 == cE {
		g = d
		h = ab
		i = ac
		j = H
		k = c
		l = C
		n = y
		o = t
		p = u
		q = cE
		goto a
	}
	bA = cD
	goto aK
aL:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 24
	et = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	ev = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = eu
	aE = ez
	aF = ev
	cg = ew
	ch = ex
	ci = ey
	goto aM
n:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cC
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bx
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 24
	cD = 0
	goto m
aN:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bw = eG
	goto aO
aP:
	eI = m.G0
	aG = eI - 16
	m.G0 = aG
	cj = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cj
	ck = 12
	eJ = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+ck)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+328)))
	aH = aG
	ad = eL
	bx = aG + ck
	goto aQ
aR:
	cm = 1
	m.StepsLeft = b - 1
	eN = Fn4460(m, ad, J, aE, cm, aF, bx)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cm {
		cy = J
		cz = aE
		cA = aF
		cB = ad
		cC = 0
		goto n
	}
	z = eN
	goto aS
aT:
	cs = J
	ct = aE
	cu = ad
	cv = J
	goto aV
f:
	aI = int32(uint32(cn-12) >> 2)
	bz = 127
	eR = base.B2i32(uint32(aI) < uint32(bz))
	if uint32(aI) < uint32(bz) {
		goto a1
	}
	co = bz
a2:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = co<<19 | 1610612736
	cp = by
	cq = aI
	cr = eR
	goto aU
a1:
	co = aI
	goto a2
aW:
	cw = eP
	goto aX
aY:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(bw == 1) != 0 {
		goto a3
	}
a4:
	goto aZ
a3:
	m.StepsLeft = b - 1
	Fn4461(m, z)
	a = m.M
	b = m.StepsLeft
	cx = 1
	eU = m.G1
	if eU == cx {
		cy = cs
		cz = ct
		cA = z
		cB = cu
		cC = cx
		goto n
	}
	goto a4
a0:
	m.G0 = aH + 16
	cD = z
	goto m
M:
	cF = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cF
	ae = cF
	goto N
O:
	bB = 0
	e9 = m.G1
	if e9 == 2 {
		goto a5
	}
	bC = ae
	aK = aJ
	aL = 7
	aM = 24
	cG = bB
	cH = bB
a6:
	fk = m.G1
	if fk == 2 {
		goto a7
	}
	bD = bB
a8:
	fr = m.G1
	if fr == 0 {
		goto a9
	}
	aN = bC
	aO = cG
	bF = cH
ba:
	fw = m.G1
	cJ = 0
	if base.B2i32(fw == cJ)|base.B2i32(bD == cJ) != 0 {
		goto bb
	}
	A = aN
bc:
	fz = m.G1
	fA = m.G1
	if fA != 0 {
		goto bd
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if A&3 != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if aP&31 != 26 {
		goto g
	}
	if aP&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP & -131078
	cN = aP
	cO = cL
be:
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	cP = cN
	cQ = cO
	cR = base.B2i32(fC&64 == 0)
bf:
	if cR != 0 {
		goto bg
	}
	cS = 1
bh:
	if cS != 0 {
		goto bi
	}
bj:
	fF = m.G1
	if fF == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fP = m.G1
	if fP == 1 {
		g = d
		h = aJ
		i = ae
		j = H
		k = c
		l = C
		n = y
		o = t
		p = u
		q = 2
		goto a
	}
	af = cY
	goto P
a5:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 24
	fd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(N)))
	ff = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bC = fe
	aK = fj
	aL = ff
	aM = fg
	cG = fh
	cH = fi
	goto a6
p:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cX
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bF
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 24
	cY = 0
	goto o
a7:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bD = fq
	goto a8
a9:
	fs = m.G0
	bE = fs - 16
	m.G0 = bE
	cI = 12
	ft = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+cI)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+328)))
	aN = fv
	aO = bE
	bF = bE + cI
	goto ba
bb:
	cK = 1
	m.StepsLeft = b - 1
	fx = Fn4460(m, aN, aK, aL, cK, aM, bF)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == cK {
		cU = aN
		cV = aL
		cW = aM
		cX = 0
		goto p
	}
	A = fx
	goto bc
bd:
	cP = aL
	cQ = aM
	cR = aK
	goto bf
g:
	aQ = int32(uint32(cL-12) >> 2)
	bG = 127
	fB = base.B2i32(uint32(aQ) < uint32(bG))
	if uint32(aQ) < uint32(bG) {
		goto bl
	}
	cM = bG
bm:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = cM<<19 | 1610612736
	cN = fB
	cO = aQ
	goto be
bl:
	cM = aQ
	goto bm
bg:
	cS = fz
	goto bh
bi:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(bD == 1) != 0 {
		goto bn
	}
bo:
	goto bj
bn:
	m.StepsLeft = b - 1
	Fn4461(m, A)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fE = m.G1
	if fE == cT {
		cU = A
		cV = cP
		cW = cQ
		cX = cT
		goto p
	}
	goto bo
bk:
	m.G0 = aO + 16
	cY = A
	goto o
Q:
	cZ = af + 20
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = af + 12
	*(*int64)(unsafe.Add(a, uint32(c0))) = 0
	aR = cZ
	aS = c0
	goto R
S:
	m.StepsLeft = b - 1
	fS = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		g = d
		h = af
		i = ae
		j = aR
		k = c
		l = aS
		n = y
		o = t
		p = u
		q = 3
		goto a
	}
	bH = fS
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = bH
	goto V
X:
	m.StepsLeft = b - 1
	Fn3221(m, D, d)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		g = d
		h = D
		i = aT
		j = aU
		k = c
		l = aV
		n = y
		o = t
		p = u
		q = 4
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3221(m, D, c)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = d
		h = D
		i = aT
		j = aU
		k = c
		l = aV
		n = y
		o = t
		p = u
		q = 5
		goto a
	}
	goto aa
ac:
	bK = 0
	bL = d + 12
	goto ad
ae:
	bM = 0
	f2 = m.G1
	if f2 == 2 {
		goto bp
	}
	bO = aW
	c2 = bM
	bP = bM
bq:
	ga = m.G1
	if ga == 2 {
		goto br
	}
	bQ = bM
bs:
	gh = m.G1
	if gh == 0 {
		goto bt
	}
	aX = c2
bu:
	gj = m.G1
	c3 = 0
	if base.B2i32(gj == c3)|base.B2i32(bQ == c3) != 0 {
		goto bv
	}
	ag = aX
bw:
	gm = m.G1
	if gm == 0 {
		goto bx
	}
	bR = bP
by:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bQ == 1) != 0 {
		goto bz
	}
bA:
	gt = m.G1
	if gt == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gD = m.G1
	if gD == 1 {
		g = d
		h = aW
		i = bI
		j = bK
		k = c
		l = bJ
		n = bL
		o = t
		p = u
		q = 6
		goto a
	}
	P = da
	goto af
bp:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 12
	f6 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = f7
	c2 = f9
	bP = f8
	goto bq
r:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = c9
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = c8
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	da = 0
	goto q
br:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	bQ = gg
	goto bs
bt:
	gi = *(*int32)(unsafe.Add(a, _consts[43]))
	aX = gi
	goto bu
bv:
	m.StepsLeft = b - 1
	gk = Fn4473(m, aX, 24, 18081180)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		c7 = aX
		c8 = bP
		c9 = 0
		goto r
	}
	ag = gk
	goto bw
bx:
	c4 = ag + 20
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if gn&1 != 0 {
		goto bC
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = gp
bD:
	bR = c5
	goto by
bC:
	c5 = c4
	goto bD
bz:
	m.StepsLeft = b - 1
	gr = Fn7492(m, bR, 18081252, bO)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	gs = m.G1
	if gs == c6 {
		c7 = ag
		c8 = bR
		c9 = c6
		goto r
	}
	goto bA
bB:
	da = ag
	goto q
ag:
	if P == 0 {
		goto s
	}
	if P&3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 0
s:
	db = 0
	E = P
	ah = d + 20
	goto ah
aj:
	de = *(*int32)(unsafe.Add(a, uint32(ai)))
	bT = de & 8192
	Q = de
	goto ak
al:
	if bT == 0 {
		goto bE
	}
	dg = base.B2i32(uint32(B) < uint32(int32(uint32(Q)>>15)&127))
	if uint32(B) < uint32(int32(uint32(Q)>>15)&127) {
		bc = ai
		as = B
		bd = F
		at = aY
		be = F
		bf = dg
		goto l
	}
	dh = F
	di = dg
bF:
	dj = 0
	G = c + 12
	dk = dj
	dl = dh
	dm = dj
	aj = c + 20
	dn = di
	goto am
bE:
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	gH = base.B2i32(df <= B)
	if df <= B {
		dh = gH
		di = Q
		goto bF
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ah)))
	bc = ai
	as = B
	bd = gI
	at = aY
	be = F
	bf = Q
	goto l
ao:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = dq & 8192
	S = dq
	goto ap
aq:
	if bU == 0 {
		goto bG
	}
	ds = base.B2i32(uint32(v) < uint32(int32(uint32(S)>>15)&127))
	if uint32(v) < uint32(int32(uint32(S)>>15)&127) {
		ak = v
		a0 = G
		al = ds
		goto k
	}
	dt = G
	du = ds
bH:
	bV = dt
	bW = du
	goto ar
bG:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	gL = base.B2i32(dr <= v)
	if dr <= v {
		dt = gL
		du = S
		goto bH
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = v
	a0 = gM
	al = S
	goto k
as:
	gO = m.G1
	if gO == 2 {
		goto bI
	}
	aZ = E
bJ:
	gV = m.G1
	gW = m.G1
	if gW == 2 {
		goto bK
	}
	dv = 0
bL:
	if base.B2i32(gV == 0)|base.B2i32(dv == 0) != 0 {
		goto bM
	}
	dw = aZ
bN:
	g5 = m.G1
	if g5 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hg = m.G1
	if hg == 1 {
		g = G
		h = v
		i = bV
		j = R
		k = c
		l = E
		n = aj
		o = bW
		p = ah
		q = 7
		goto a
	}
	bX = dy
	goto at
bI:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aZ = gU
	goto bJ
bP:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + dx
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = aZ
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + dx
	dy = 0
	goto t
bK:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	dv = g2
	goto bL
bM:
	m.StepsLeft = b - 1
	g3 = Fn7303(m, aZ)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bP
	}
	dw = g3
	goto bN
bO:
	dy = dw
	goto t
au:
	hj = *(*int32)(unsafe.Add(a, uint32(a0+R)))
	a1 = hj
	goto av
aw:
	a2 = 0
	hl = m.G1
	if hl == 2 {
		goto bQ
	}
	w = E
	T = a1
	an = a2
	dz = a2
	ao = a2
bR:
	hv = m.G1
	if hv == 2 {
		goto bS
	}
	ap = a2
bT:
	hC = m.G1
	if hC != 0 {
		goto bU
	}
	U = base.B2i32(w == 0)
bV:
	hD = m.G1
	if hD == 0 {
		goto bW
	}
	bY = an
	V = U
	W = ao
bX:
	hF = m.G1
	if hF == 0 {
		goto bY
	}
	b0 = bY
bZ:
	hG = m.G1
	dC = 0
	if base.B2i32(hG == dC)|base.B2i32(ap == dC) != 0 {
		goto b0
	}
b1:
	hI = m.G1
	if hI == 0 {
		goto b2
	}
	dD = b0
b3:
	hJ = m.G1
	if hJ == 0 {
		goto b4
	}
	a4 = dD
b5:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(ap == 1) != 0 {
		goto b6
	}
	aq = a4
b7:
	hO = m.G1
	if hO == 0 {
		goto b8
	}
b9:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(ap == 2) != 0 {
		goto ca
	}
b:
	hR = m.G1
	if hR == 0 {
		goto cb
	}
	a5 = aq
	a6 = V
	a7 = W
h:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(ap == 3) != 0 {
		goto cc
	}
cd:
	hU = m.G1
	if hU == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h4 = m.G1
	if h4 == 1 {
		g = G
		h = ak
		i = a1
		j = R
		k = c
		l = E
		n = aj
		o = al
		p = ah
		q = 8
		goto a
	}
	b1 = dH
	goto ax
bQ:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 20
	hp = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(am)))
	hr = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(am)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	w = hq
	T = hu
	an = hr
	dz = hs
	ao = ht
	goto bR
c:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = bb
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = w
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = ba
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 20
	dH = 0
	goto u
bS:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	ap = hB
	goto bT
bU:
	U = dz
	goto bV
bW:
	if U != 0 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	if w&3 != 0 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	hE = *(*int32)(unsafe.Add(a, uint32(w)))
	if hE&31 != 12 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w+16)))
	dB = dA & -2
	bY = dB
	V = dB
	W = dA
	goto bX
bY:
	a3 = bY
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 18081180 {
		dD = a3
		goto b3
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a3+52)))
	if bZ != 0 {
		a3 = bZ
		goto cf
	}
	b0 = bZ
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4019(m, V, 18081180)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		a8 = b0
		a9 = V
		ba = W
		bb = 0
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	dE = w + 20
	if W&1 != 0 {
		goto cg
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = hK
ch:
	a4 = dF
	goto b5
cg:
	dF = dE
	goto ch
b6:
	m.StepsLeft = b - 1
	hM = Fn7500(m, a4, T)
	a = m.M
	b = m.StepsLeft
	dG = 1
	hN = m.G1
	if hN == dG {
		a8 = a4
		a9 = V
		ba = W
		bb = dG
		goto c
	}
	aq = hM
	goto b7
b8:
	if aq != 0 {
		goto b
	}
	if T == 0 {
		goto b
	}
	if T&3 != 0 {
		goto b
	}
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4467(m, w, T)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		a8 = aq
		a9 = V
		ba = W
		bb = 2
		goto c
	}
	goto b
cb:
	dH = base.B2i32(aq == 0)
	goto u
cc:
	m.StepsLeft = b - 1
	Fn4020(m, w, 16796388)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		a8 = a5
		a9 = a6
		ba = a7
		bb = 3
		goto c
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	v = ak + 1
	do = b1
	R = R + 4
	dp = al
	goto an
az:
	h7 = *(*int32)(unsafe.Add(a, uint32(bd+at)))
	bg = h7
	goto aA
aB:
	bh = 0
	h9 = m.G1
	if h9 == 2 {
		goto ci
	}
	x = E
	X = bg
	av = bh
	dI = bh
	aw = bh
cj:
	ik = m.G1
	if ik == 2 {
		goto ck
	}
	ax = bh
cl:
	ir = m.G1
	if ir != 0 {
		goto cm
	}
	Y = base.B2i32(x == 0)
cn:
	is = m.G1
	if is == 0 {
		goto co
	}
	b2 = av
	Z = Y
	aa = aw
cp:
	iu = m.G1
	if iu == 0 {
		goto cq
	}
	b4 = b2
cr:
	iv = m.G1
	dL = 0
	if base.B2i32(iv == dL)|base.B2i32(ax == dL) != 0 {
		goto cs
	}
ct:
	ix = m.G1
	if ix == 0 {
		goto cu
	}
	dM = b4
cv:
	iy = m.G1
	if iy == 0 {
		goto cw
	}
	bj = dM
cx:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(ax == 1) != 0 {
		goto cy
	}
	ay = bj
cz:
	iD = m.G1
	if iD == 0 {
		goto cA
	}
cB:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(ax == 2) != 0 {
		goto cC
	}
d:
	iG = m.G1
	if iG == 0 {
		goto cD
	}
	bk = ay
	bl = Z
	bm = aa
i:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(ax == 3) != 0 {
		goto cE
	}
cF:
	iJ = m.G1
	if iJ == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iT = m.G1
	if iT == 1 {
		g = bc
		h = as
		i = bg
		j = at
		k = c
		l = E
		n = be
		o = bf
		p = ah
		q = 9
		goto a
	}
	dR = dQ
	goto aC
ci:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 20
	id = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(au)))
	ig = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(au)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(au)+4))
	x = ie
	X = ij
	av = ig
	dI = ih
	aw = ii
	goto cj
e:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = bq
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(az))) = x
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = bp
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 20
	dQ = 0
	goto v
ck:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ax = iq
	goto cl
cm:
	Y = dI
	goto cn
co:
	if Y != 0 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	if x&3 != 0 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	it = *(*int32)(unsafe.Add(a, uint32(x)))
	if it&31 != 12 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dK = dJ & -2
	b2 = dK
	Z = dK
	aa = dJ
	goto cp
cq:
	bi = b2
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 18081180 {
		dM = bi
		goto cv
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(bi+52)))
	if b3 != 0 {
		bi = b3
		goto cH
	}
	b4 = b3
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4019(m, Z, 18081180)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		bn = b4
		bo = Z
		bp = aa
		bq = 0
		goto e
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	dN = x + 20
	if aa&1 != 0 {
		goto cI
	}
	iz = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = iz
cJ:
	bj = dO
	goto cx
cI:
	dO = dN
	goto cJ
cy:
	m.StepsLeft = b - 1
	iB = Fn7500(m, bj, X)
	a = m.M
	b = m.StepsLeft
	dP = 1
	iC = m.G1
	if iC == dP {
		bn = bj
		bo = Z
		bp = aa
		bq = dP
		goto e
	}
	ay = iB
	goto cz
cA:
	if ay != 0 {
		goto d
	}
	if X == 0 {
		goto d
	}
	if X&3 != 0 {
		goto d
	}
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn4467(m, x, X)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		bn = ay
		bo = Z
		bp = aa
		bq = 2
		goto e
	}
	goto d
cD:
	dQ = base.B2i32(ay == 0)
	goto v
cE:
	m.StepsLeft = b - 1
	Fn4020(m, x, 16796388)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		bn = bk
		bo = bl
		bp = bm
		bq = 3
		goto e
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ai = bc
	B = as + 1
	dc = dR
	aY = at + 4
	F = be
	dd = bf
	goto ai
aE:
	m.G0 = aB + 16
	m.StepsLeft = b
	return b5
}
func Fn3198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bj, bk, bl, bm, bn, x, bo, bp, bq, br, bs, bt, bu, F, A int32
	var c, aR, aS, d, e, bv, bw, bx, by, bz, bA, bB, i, bC, aT, S int32
	var f, bD, bE, G, bF, aU, av, aw, T, ax, u, bG, aV, ay, bH, aW int32
	var bI, bJ, az, U, bK, V, bL, bM, bN, aX, bO, aY, W, bP, g, bQ int32
	var aZ, aA, B, bR, a0, bS, bT, bU, a1, j, bV, a2, a3, bW, H, a4 int32
	var bX, bY, a5, X, Y, I, Z, bZ, b0, b1, aB, b2, s, v, y, t int32
	var b3, aa, b4, b5, b6, J, b7, b8, ab, aC, aD, aE, b9, a6, ca, cb int32
	var K, L, N, O, cc, cd, ce, C, aF, D, ac, cf, a7, a8, aG, aH int32
	var ad, aI, cg, ch, ci, aJ, cj, h, a9, ba, ae, ck, bb, af, w, cl int32
	var P, cm, aK, ag, aL, cn, aM, aN, aO, bc, co, ah, Q, ai, aj, ak int32
	var cp, cq, cr, aP, cs, al, am, an, ao, ap, ct, cu, cv, aq, ar, as int32
	var at, au, cw, cx, cy, aQ, cz, R, bd, be, bf, bg, bh, cA, cB, cC int32
	var bi, cD, cE, k, l, n, o, p, q, r, cF, cG, cH, cI, cJ, cK int32
	var z, cL, cM, cN int32
	_ = cu
	E = 0
	bj = m.G1
	if bj == 2 {
		goto h
	}
	F = l0
	A = l1
	c = l2
	aR = E
	aS = E
	d = E
	e = E
i:
	bv = m.G1
	if bv == 2 {
		goto j
	}
	i = E
k:
	bC = m.G1
	if bC == 0 {
		goto l
	}
	S = aR
	f = aS
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	T = F
	ax = A
	u = S
o:
	bG = m.G1
	if T != 0 {
		goto p
	}
	aV = 1
q:
	ay = 0
	bH = m.G1
	if base.B2i32(bH == ay)|base.B2i32(i == ay) != 0 {
		goto r
	}
	aW = ay
s:
	if aW != 0 {
		goto t
	}
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	az = T
	U = ax
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	V = az
y:
	bL = m.G1
	if bL|V != 0 {
		goto z
	}
	W = u >> 1
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	g = W
d:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	aA = U
	B = u
D:
	bR = m.G1
	if bR == 0 {
		goto E
	}
	X = g
	Y = aA
	I = B
	Z = f
F:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	aB = X
H:
	b2 = m.G1
	if b2 == 0 {
		C = aB
		aF = Y
		D = I
		ac = Z
		goto e
	}
	s = aB
	v = Y
	y = I
	t = Z
b:
	b3 = m.G1
	if b3 != 0 {
		goto I
	}
	aa = 0
J:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	J = s
L:
	b7 = m.G1
	if b7 == 0 {
		goto M
	}
	ab = J
	aC = v
	aD = aa
	aE = t
N:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
P:
	cb = m.G1
	if cb == 0 {
		goto Q
	}
	K = ab
	L = aC
	N = aD
	O = aE
c:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
S:
	ce = m.G1
	if ce == 0 {
		goto T
	}
	C = K
	aF = L
	D = N
	ac = O
e:
	cf = m.G1
	if cf == 0 {
		goto U
	}
	a8 = aF
V:
	aG = C
	aH = a8
	ad = D
	aI = ac
W:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 6) != 0 {
		goto X
	}
	aJ = aG
Y:
	cj = m.G1
	if cj == 0 {
		goto Z
	}
	h = aJ
	a9 = aH
	ba = ad
	ae = aI
aa:
	ck = m.G1
	if ck == 0 {
		goto ab
	}
	af = a9
	w = ba
ac:
	cl = m.G1
	if cl == 0 {
		goto ad
	}
	P = af
ae:
	cm = m.G1
	if cm == 0 {
		goto af
	}
	ag = P
	aL = ae
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	ah = ag
	Q = w
	ai = aL
	aj = d
	ak = e
ai:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 7) != 0 {
		goto aj
	}
	aP = ai
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
am:
	al = ah
	am = Q
	an = aP
	ao = aj
	ap = ak
f:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
ao:
	aq = al
	ar = am
	as = an
	at = ao
	au = ap
g:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 9) != 0 {
		goto ap
	}
	aQ = h
aq:
	cz = m.G1
	if cz == 0 {
		goto ar
	}
	R = aQ
	bd = aq
	be = ar
	bf = as
	bg = at
	bh = au
as:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(i == 10) != 0 {
		goto at
	}
	bi = c
au:
	cD = m.G1
	if cD == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	br = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	F = bo
	A = bu
	c = bp
	aR = bq
	aS = br
	d = bs
	e = bt
	goto i
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = r
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 28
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
	i = bB
	goto k
l:
	aT = 2
	S = aT
	f = base.B2i32(uint32(aT) <= uint32(F))
	goto m
n:
	if f != 0 {
		ab = F
		aC = A
		aD = S
		aE = f
		goto N
	}
	if F != 0 {
		goto aw
	}
	G = S
ax:
	bF = base.B2i32(c == 0)
	if c == 0 {
		K = bF
		L = A
		N = G
		O = f
		goto c
	}
	aU = c & 3
	if aU != 0 {
		K = aU
		L = A
		N = G
		O = f
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = av & 2048
	if aw != 0 {
		K = av
		L = aw
		N = G
		O = f
		goto c
	}
	T = base.B2i32(av&16415 != 16389)
	ax = aw
	u = G
	goto o
aw:
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	G = bE
	goto ax
p:
	aV = bG
	goto q
r:
	aW = aV
	goto s
t:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		k = T
		l = ax
		n = u
		o = f
		p = d
		q = e
		r = 0
		goto a
	}
	goto u
v:
	az = -1
	U = base.B2i32(u == 2)
	goto w
x:
	if U != 0 {
		g = az
		goto d
	}
	V = base.B2i32(u&1 == 0)
	goto y
z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 1) != 0 {
		goto ay
	}
	aY = V
az:
	W = aY
	goto A
ay:
	m.StepsLeft = b - 1
	bN = Fn5901(m, u)
	a = m.M
	b = m.StepsLeft
	aX = 1
	bO = m.G1
	if bO == aX {
		k = V
		l = U
		n = u
		o = f
		p = d
		q = e
		r = aX
		goto a
	}
	aY = bN
	goto az
B:
	if W != 0 {
		g = W
		goto d
	}
	m.StepsLeft = b
	return 2
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = aZ & 8192
	B = aZ
	goto D
E:
	if aA == 0 {
		goto aA
	}
	bU = base.B2i32(B&4161536 != 32768)
	if B&4161536 != 32768 {
		s = g
		v = bU
		y = B
		t = f
		goto b
	}
	a1 = c + 12
aB:
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	bV = base.B2i32(j == 0)
	if j == 0 {
		s = g
		v = bV
		y = j
		t = f
		goto b
	}
	a2 = j & 3
	if a2 != 0 {
		s = g
		v = a2
		y = j
		t = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = base.B2i32(a3&31 != 7)
	if a3&31 != 7 {
		s = g
		v = bW
		y = j
		t = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[41]))
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bX = base.B2i32(H != a4)
	if H != a4 {
		s = g
		v = bX
		y = j
		t = H
		goto b
	}
	bY = base.B2i32(g == 1)
	if g == 1 {
		aG = g
		aH = bY
		ad = j
		aI = H
		goto W
	}
	a5 = base.B2i32(1 < g)
	X = g - a5
	Y = a5
	I = j
	Z = H
	goto F
aA:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bS = base.B2i32(a0 != 1)
	if a0 != 1 {
		s = g
		v = bS
		y = B
		t = f
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a1 = bT
	goto aB
G:
	m.StepsLeft = b - 1
	b0 = Fn3229(m, I, X)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		k = X
		l = Y
		n = I
		o = Z
		p = d
		q = e
		r = 2
		goto a
	}
	aB = b0
	goto H
I:
	aa = y
	goto J
K:
	m.StepsLeft = b - 1
	b5 = Fn3229(m, c, s)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		k = s
		l = v
		n = aa
		o = t
		p = d
		q = e
		r = 3
		goto a
	}
	J = b5
	goto L
M:
	b8 = base.B2i32(J != c)
	if J != c {
		C = J
		aF = b8
		D = aa
		ac = t
		goto e
	}
	m.StepsLeft = b
	return 2
O:
	a6 = 1
	m.StepsLeft = b - 1
	Fn8601(m, ab, 0, a6)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == a6 {
		k = ab
		l = aC
		n = aD
		o = aE
		p = d
		q = e
		r = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		k = K
		l = L
		n = N
		o = O
		p = d
		q = e
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	a7 = base.B2i32(C != D)
	if C != D {
		h = C
		a9 = a7
		ba = D
		ae = ac
		goto aa
	}
	a8 = a7
	goto V
X:
	m.StepsLeft = b - 1
	ch = Fn3125(m, c, ad)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		k = aG
		l = aH
		n = ad
		o = aI
		p = d
		q = e
		r = 6
		goto a
	}
	aJ = ch
	goto Y
Z:
	m.StepsLeft = b
	return aJ
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	af = bb & 8192
	w = bb
	goto ac
ad:
	if af != 0 {
		R = h
		bd = af
		be = w
		bf = ae
		bg = d
		bh = e
		goto as
	}
	P = base.B2i32(h == 0)
	goto ae
af:
	if P != 0 {
		aq = P
		ar = w
		as = ae
		at = d
		au = e
		goto g
	}
	aK = h & 3
	if aK|w&2048 != 0 {
		aq = P
		ar = w
		as = aK
		at = d
		au = e
		goto g
	}
	ag = w & 16781312
	aL = aK
	goto ag
ah:
	if ag != 0 {
		al = ag
		am = w
		an = aL
		ao = d
		ap = e
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aN = h + 16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO <= aM {
		al = aN
		am = aM
		an = aO
		ao = d
		ap = e
		goto f
	}
	bc = h + 20
	co = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = aN
	Q = aM
	ai = aO
	aj = co
	ak = bc
	goto ai
aj:
	m.StepsLeft = b - 1
	cq = Fn4613(m, aj, Q, 4, ai)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = h
		l = ah
		n = Q
		o = ai
		p = aj
		q = ak
		r = 7
		goto a
	}
	aP = cq
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(ah))) = Q
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP
	goto am
an:
	m.StepsLeft = b - 1
	cu = Fn6077(m, h)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		k = h
		l = al
		n = am
		o = an
		p = ao
		q = ap
		r = 8
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	cx = Fn3125(m, c, h)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		k = h
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = 9
		goto a
	}
	aQ = cx
	goto aq
ar:
	m.StepsLeft = b
	return aQ
at:
	m.StepsLeft = b - 1
	cB = Fn3125(m, c, R)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		k = R
		l = bd
		n = be
		o = bf
		p = bg
		q = bh
		r = 10
		goto a
	}
	bi = cB
	goto au
av:
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cE & -4161537
	m.StepsLeft = b
	return bi
}
func Fn3568(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bk, bl, bm, bn, bo, G, bp, bq, br, bs, d, aC, aD, aE, bt int32
	var bu, bv, bw, bx, by, bz, f, bA, X, bB, x, bC, Y, bD, bE, aF int32
	var H, bF, Z, aG, bG, bH, aa, aH, bI, bJ, ab, aI, bK, bL, aJ, I int32
	var bM, ac, ad, ae, aK, p, y, z, g, bN, aL, aM, bO, A, B, bP int32
	var aN, bQ, aO, bR, bS, af, bT, J, bU, bV, bW, bX, bY, bZ, aP, b0 int32
	var b1, K, ag, b2, b3, b4, b5, b6, b7, b8, b9, aQ, ca, cb, aR, cc int32
	var cd, ce, cf, cg, ch, ci, aS, cj, ck, cl, aT, aU, cm, n, cn, co int32
	var aV, aW, ah, ai, cp, cq, cr, aj, cs, o, aX, e, ct, cu, C, cv int32
	var aY, cw, cx, cy, ak, cz, L, cA, al, cB, cC, cD, cE, cF, N, cG int32
	var cH, cI, cJ, O, am, an, ao, cK, cL, cM, cN, cO, cP, cQ, cR, aZ int32
	var a0, cS, cT, a1, cU, cV, cW, cX, cY, cZ, c0, P, c1, c2, c3, a2 int32
	var c4, Q, c5, D, c6, c7, E, c8, a3, c9, da, db, ap, dc, R, dd int32
	var aq, de, df, dg, dh, di, S, dj, dk, dl, dm, T, ar, as, at, dn int32
	var do, dp, dq, dr, ds, dt, du, a4, a5, dv, dw, a6, dx, dy, dz, dA int32
	var dB, dC, dD, U, dE, dF, dG, a7, dH, a8, q, dI, dJ, a9, ba, dK int32
	var r, au, dL, s, dM, dN, bb, dO, dP, V, av, aw, ax, dQ, dR, dS int32
	var ay, dT, t, bc, u, bd, dU, be, bf, dV, v, az, dW, w, dX, dY int32
	var bg, dZ, d0, aA, bh, aB, bi, d1, d2, d3, bj, c, d4, h, i, j int32
	var k, l, d5, d6, d7, d8, d9, ea, W, eb, ec, ed int32
	F = 0
	bk = m.G1
	if bk == 2 {
		goto j
	}
	d = l0
	aC = F
	aD = F
	aE = F
k:
	bt = m.G1
	if bt == 2 {
		goto l
	}
	f = F
m:
	bA = m.G1
	if bA != 0 {
		goto n
	}
	X = base.B2i32(d == 0)
o:
	bB = m.G1
	if bB == 0 {
		goto p
	}
	p = d
	y = aC
	z = X
	g = aE
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	A = y
	B = z
s:
	bP = m.G1
	if A != 0 {
		goto t
	}
	aN = 1
u:
	if aN != 0 {
		goto v
	}
	J = A
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	n = p
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	ah = J
	ai = B
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aj = n
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	o = aj
	aX = ah
	e = ai
E:
	ct = m.G1
	if ct == 0 {
		goto F
	}
	C = aX
G:
	cv = m.G1
	if C != 0 {
		goto H
	}
	aY = 1
I:
	if aY != 0 {
		goto J
	}
	L = C
K:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	Q = L
M:
	c5 = m.G1
	if c5 != 0 {
		goto N
	}
	D = base.B2i32(Q != 2)
O:
	c6 = m.G1
	if c6 == 0 {
		goto P
	}
	E = Q
Q:
	c8 = m.G1
	if E != 0 {
		goto R
	}
	a3 = 1
S:
	if a3 != 0 {
		goto T
	}
	R = E
U:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	a8 = R
W:
	q = a8
X:
	dI = m.G1
	if dI == 0 {
		goto Y
	}
	V = o
	av = q
	aw = e
	ax = D
Z:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
	ay = V
ab:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	t = ay
	bc = av
	u = aw
	bd = ax
ad:
	dU = m.G1
	if dU == 0 {
		goto ae
	}
	aA = t
	bh = bc
	aB = u
	bi = bd
af:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
	bj = aB
ah:
	c = bj
a:
	d4 = m.G1
	if d4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	br = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = bp
	aC = bs
	aD = bq
	aE = br
	goto k
b:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = l
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = k
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	m.StepsLeft = b
	return 0
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto m
n:
	X = aD
	goto o
p:
	if X|d&3 != 0 {
		goto aj
	}
	ae = d
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = ae
	y = aK
	z = -1
	g = aK&31 - 5
	goto q
aj:
	if d&255 != 14 {
		c = -1
		goto a
	}
	x = 0
	bC = m.G0
	Y = bC - 16
	if d == x {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD&31 != 20 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ad = bE
d:
	ae = ad
	goto ak
c:
	if 44799 < uint32(d) {
		goto al
	}
	aF = 8
am:
	H = int32(uint32(d) >> (uint(aF) % 32))
	if H == 0 {
		ac = x
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(bF) <= uint32(H) {
		ac = x
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	aG = Z + 20
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if bG&1 == 0 {
		goto an
	}
	aa = aG
ao:
	aH = int32(uint32(H) >> 9)
	bI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(bI) <= uint32(aH) {
		I = x
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(bJ+aH<<2)))
	if ab == 0 {
		I = x
		goto f
	}
	aI = ab + 20
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if bK&1 != 0 {
		goto ap
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bL
aq:
	I = aJ + H&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = Y + 12
	if I == 0 {
		goto ar
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ac = bM
e:
	ad = ac
	goto d
al:
	aF = 12
	goto am
an:
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aa = bH
	goto ao
ap:
	aJ = aI
	goto aq
ar:
	ad = 0
	goto d
r:
	switch g {
	case 0, 1, 15:
	default:
		c = z
		goto a
	case 6:
		o = p
		aX = y
		e = z
		goto E
	case 7:
		t = p
		bc = y
		u = z
		bd = g
		goto ad
	}
	aL = 127
	aM = int32(uint32(y)>>22) & aL
	if aM != aL {
		c = aM
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[46]))
	A = bO
	B = 0
	goto s
t:
	aN = bP
	goto u
v:
	bQ = m.G1
	aO = 0
	if base.B2i32(bQ == aO)|base.B2i32(f == aO) != 0 {
		goto as
	}
	af = A
at:
	bT = m.G1
	if bT == 0 {
		goto au
	}
av:
	J = af
	goto w
as:
	m.StepsLeft = b - 1
	bR = Fn7939(m, 16862160, 8)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = p
		i = A
		j = B
		k = g
		l = 0
		goto b
	}
	af = bR
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[46])) = af
	goto av
x:
	bV = m.G1
	if bV == 2 {
		goto aw
	}
	K = p
	ag = J
ax:
	b2 = m.G1
	b3 = m.G1
	if b3 == 2 {
		goto ay
	}
	aQ = 0
az:
	if base.B2i32(b2 == 0)|base.B2i32(aQ == 0) != 0 {
		goto aA
	}
	aR = K
aB:
	cc = m.G1
	if cc == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = 1
	cm = m.G1
	if cm == aU {
		h = p
		i = J
		j = B
		k = g
		l = aU
		goto b
	}
	n = aT
	goto y
aw:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	K = b0
	ag = b1
	goto ax
aD:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ag
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aT = 0
	goto g
ay:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aQ = b9
	goto az
aA:
	m.StepsLeft = b - 1
	ca = Fn8485(m, K, ag, 2)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto aD
	}
	aR = ca
	goto aB
aC:
	aT = aR
	goto g
z:
	co = base.B2i32(n == 2)
	if n == 2 {
		c = B
		goto a
	}
	aV = 0
	aW = base.B2i32(n&1 == aV)
	if aW != aV {
		ah = co
		ai = aW
		goto A
	}
	m.StepsLeft = b
	return n >> 1
B:
	m.StepsLeft = b - 1
	cq = Fn5901(m, n)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		h = n
		i = ah
		j = ai
		k = g
		l = 2
		goto b
	}
	aj = cq
	goto C
D:
	m.StepsLeft = b
	return aj
F:
	cu = *(*int32)(unsafe.Add(a, _consts[47]))
	C = cu
	goto G
H:
	aY = cv
	goto I
J:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 3) != 0 {
		goto aE
	}
	ak = C
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
aH:
	L = ak
	goto K
aE:
	m.StepsLeft = b - 1
	cx = Fn7939(m, 16861491, 17)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = o
		i = C
		j = e
		k = g
		l = 3
		goto b
	}
	ak = cx
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[47])) = ak
	goto aH
L:
	al = 0
	cB = m.G1
	if cB == 2 {
		goto aI
	}
	O = o
	am = L
	an = al
	ao = al
aJ:
	cK = m.G1
	cL = m.G1
	if cL == 2 {
		goto aK
	}
	aZ = al
aL:
	if base.B2i32(cK == 0)|base.B2i32(aZ == 0) != 0 {
		goto aM
	}
	a1 = O
aN:
	cU = m.G1
	if cU == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c4 = m.G1
	if c4 == 1 {
		h = o
		i = L
		j = e
		k = g
		l = 4
		goto b
	}
	Q = a2
	goto M
aI:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	cH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cG
	am = cH
	an = cI
	ao = cJ
	goto aJ
aP:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ao
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a2 = 0
	goto h
aK:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aZ = cR
	goto aL
aM:
	a0 = 1
	m.StepsLeft = b - 1
	cS = Fn8649(m, O, am, an, ao, a0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == a0 {
		goto aP
	}
	a1 = cS
	goto aN
aO:
	a2 = a1
	goto h
N:
	D = g
	goto O
P:
	if D != 0 {
		q = Q
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[48]))
	E = c7
	goto Q
R:
	a3 = c8
	goto S
T:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	ap = E
aR:
	dc = m.G1
	if dc == 0 {
		goto aS
	}
aT:
	R = ap
	goto U
aQ:
	m.StepsLeft = b - 1
	da = Fn7939(m, 16861473, 17)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		h = o
		i = E
		j = e
		k = D
		l = 5
		goto b
	}
	ap = da
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[48])) = ap
	goto aT
V:
	aq = 0
	de = m.G1
	if de == 2 {
		goto aU
	}
	T = o
	ar = R
	as = aq
	at = aq
aV:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aW
	}
	a4 = aq
aX:
	if base.B2i32(dn == 0)|base.B2i32(a4 == 0) != 0 {
		goto aY
	}
	a6 = T
aZ:
	dx = m.G1
	if dx == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		h = o
		i = R
		j = e
		k = D
		l = 6
		goto b
	}
	a8 = a7
	goto W
aU:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	dk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = dj
	ar = dk
	as = dl
	at = dm
	goto aV
a1:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = at
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	a7 = 0
	goto i
aW:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	a4 = du
	goto aX
aY:
	a5 = 1
	m.StepsLeft = b - 1
	dv = Fn8649(m, T, ar, as, at, a5)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == a5 {
		goto a1
	}
	a6 = dv
	goto aZ
a0:
	a7 = a6
	goto i
Y:
	if q == 0 {
		c = e
		goto a
	}
	if q&3 != 0 {
		c = e
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if dJ&31 != 12 {
		c = e
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if a9&-2 != 17965872 {
		c = e
		goto a
	}
	ba = q + 20
	if a9&1 == 0 {
		goto a2
	}
	r = ba
a3:
	au = 0
	if r != 0 {
		goto a4
	}
	s = au
a5:
	dM = *(*int32)(unsafe.Add(a, _consts[21]))
	if s < dM {
		goto a6
	}
	bb = au
a7:
	if bb != r {
		c = e
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r+68)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO&16777215<<4)+uint32(_consts[49])))
	if dP != 0 {
		c = s
		goto a
	}
	V = r
	av = s
	aw = s
	ax = au
	goto Z
a2:
	dK = *(*int32)(unsafe.Add(a, uint32(ba)))
	r = dK
	goto a3
a4:
	dL = *(*int32)(unsafe.Add(a, uint32(r+68)))
	s = dL & 16777215
	goto a5
a6:
	dN = *(*int32)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[22])))
	bb = dN
	goto a7
aa:
	m.StepsLeft = b - 1
	dR = Fn3567(m, V)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		h = V
		i = av
		j = aw
		k = ax
		l = 7
		goto b
	}
	ay = dR
	goto ab
ac:
	m.StepsLeft = b
	return ay
ae:
	be = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if be&-2 != 17965872 {
		c = u
		goto a
	}
	if t == 0 {
		c = u
		goto a
	}
	if t&3 != 0 {
		c = u
		goto a
	}
	bf = t + 20
	if be&1 == 0 {
		goto a8
	}
	v = bf
a9:
	az = 0
	if v != 0 {
		goto ba
	}
	w = az
bb:
	dX = *(*int32)(unsafe.Add(a, _consts[21]))
	if w < dX {
		goto bc
	}
	bg = az
bd:
	if bg != v {
		c = u
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(v+68)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ&16777215<<4)+uint32(_consts[49])))
	if d0 != 0 {
		c = w
		goto a
	}
	aA = v
	bh = w
	aB = w
	bi = az
	goto af
a8:
	dV = *(*int32)(unsafe.Add(a, uint32(bf)))
	v = dV
	goto a9
ba:
	dW = *(*int32)(unsafe.Add(a, uint32(v+68)))
	w = dW & 16777215
	goto bb
bc:
	dY = *(*int32)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[22])))
	bg = dY
	goto bd
ag:
	m.StepsLeft = b - 1
	d2 = Fn3567(m, aA)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = aA
		i = bh
		j = aB
		k = bi
		l = 8
		goto b
	}
	bj = d2
	goto ah
ai:
	m.StepsLeft = b
	return c
}
func Fn3577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cA, cB, cC, cD, cE, t, cF, cG, cH, cI, cJ, cK, cL, cM, B int32
	var u, K, f, be, bf, bg, bh, cN, cO, cP, cQ, cR, cS, cT, e, cU int32
	var cV, bi, bj, bk, bl, ao, n, L, C, cW, bm, ap, cX, cY, cZ, c0 int32
	var c1, aq, c2, c3, c4, R, ar, bn, c5, c6, c7, c8, c9, da, db, bo int32
	var dc, dd, D, de, bp, df, dg, as, dh, di, dj, dk, dl, dm, dn, at int32
	var do, dp, dq, bq, dr, v, ds, dt, au, du, dv, g, dw, br, dx, S int32
	var w, dy, dz, dA, T, dB, bs, A, U, dC, bt, bu, av, dD, aw, dE int32
	var dF, dG, dH, dI, ax, dJ, dK, dL, x, bv, bw, dM, dN, dO, dP, dQ int32
	var dR, dS, ay, dT, bx, dU, by, dV, V, E, dW, bz, dX, dY, r, dZ int32
	var d0, d1, bA, az, d2, bB, d3, d4, bC, bD, bE, bF, d5, d6, d7, d8 int32
	var d9, ea, aA, eb, ec, ed, aB, ee, d, ef, eg, W, eh, X, ei, ej int32
	var ek, el, em, N, en, eo, ep, eq, er, aC, aD, O, bG, bH, es, et int32
	var eu, ev, ew, ex, ey, aE, ez, eA, aF, bI, eB, aG, bJ, Y, eC, eD int32
	var Z, eE, bK, bL, eF, eG, aH, eH, eI, eJ, eK, aI, eL, eM, bM, eN int32
	var bN, eO, bO, bP, bQ, eP, eQ, eR, eS, eT, eU, P, eV, eW, eX, bR int32
	var eY, c, eZ, e0, e1, aa, o, e2, aJ, e3, e4, e5, e6, e7, aK, e8 int32
	var e9, fa, ab, bS, bT, fb, fc, fd, fe, ff, fg, fh, aL, fi, fj, p int32
	var aM, fk, fl, ac, F, aN, fm, bU, fn, fo, aO, fp, ad, aP, fq, fr int32
	var bV, fs, bW, ft, bX, bY, bZ, fu, fv, fw, fx, fy, fz, aQ, fA, fB int32
	var fC, b0, fD, ae, fE, fF, fG, fH, fI, fJ, aR, fK, fL, fM, af, aS int32
	var ag, fN, fO, fP, fQ, fR, fS, fT, aT, fU, b1, fV, fW, fX, b2, fY int32
	var fZ, b3, f0, f1, f2, f3, f4, f5, aU, f6, f7, f8, b4, f9, b5, ga int32
	var y, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, aV, gn, gp int32
	var gq, gr, gs, gt, gu, gv, b6, gw, gx, gy, gz, gA, gB, gC, b7, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, G, gM, gN, gO, gP, gQ, H, gR int32
	var gS, gT, gU, gV, gW, s, b8, b9, ah, aW, ai, gX, gY, gZ, g0, g1 int32
	var g2, g3, aX, g4, aY, g5, ca, cb, aj, aZ, g6, a0, a1, a2, cc, g7 int32
	var Q, ak, al, am, an, g8, cd, g9, ha, a3, hb, a4, a5, a6, a7, a8 int32
	var hc, hd, ce, he, hf, cf, cg, ch, ci, cj, ck, hg, hh, hi, hj, hk int32
	var hl, I, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, a9, hy int32
	var hz, hA, hB, hC, hD, hE, hF, cl, hG, hH, hI, hJ, hK, hL, hM, cm int32
	var hN, hO, hP, hQ, hR, hS, hT, ba, bb, bc, bd, hU, hV, hW, cn, q int32
	var hX, hY, co, hZ, h0, cp, cq, cr, cs, h1, h2, h3, h, i, j, k int32
	var l, h4, h5, h6, h7, h8, h9, z, ia, ib, ic int32
	var ct, cu, cv, cw, cx, cy, cz int64
	_, _ = fX, hd
	J = 0
	cA = m.G1
	if cA == 2 {
		goto u
	}
	B = l0
	u = l1
	K = l2
	f = l3
	be = J
	bf = J
	bg = J
	bh = J
v:
	cN = m.G1
	if cN == 2 {
		goto w
	}
	e = J
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	ao = be
	n = bf
	L = bg
	C = bh
z:
	cW = m.G1
	bm = 0
	if base.B2i32(cW == bm)|base.B2i32(e == bm) != 0 {
		goto A
	}
	v = ao
B:
	ds = m.G1
	if ds == 0 {
		goto C
	}
D:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	g = K
F:
	dw = m.G1
	if dw == 0 {
		goto G
	}
	S = B
	w = L
H:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	T = S
J:
	dB = m.G1
	if dB == 0 {
		goto K
	}
	A = T
	U = v
L:
	dC = m.G1
	if dC == 0 {
		goto M
	}
	av = U
N:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
	d = av
P:
	ef = m.G1
	if ef == 0 {
		goto Q
	}
	W = A
R:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	c = W
T:
	eZ = m.G1
	if eZ == 0 {
		goto U
	}
	aa = g
	o = w
V:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	ae = aa
X:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	b5 = ae
Z:
	ga = m.G1
	if ga != 0 {
		goto aa
	}
	y = base.B2i32(c == 0)
ab:
	gb = m.G1
	if gb == 0 {
		goto ac
	}
ad:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
b:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 9) != 0 {
		goto ah
	}
ai:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 10) != 0 {
		goto aj
	}
ak:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(e == 11) != 0 {
		goto al
	}
am:
	hT = m.G1
	if hT == 0 {
		goto an
	}
ao:
	ba = c
	bb = y
	bc = d
	bd = o
e:
	hU = m.G1
	if hU == 0 {
		goto ap
	}
	cp = ba
	cq = bb
	cr = bc
	cs = bd
aq:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(e == 12) != 0 {
		goto ar
	}
as:
	h3 = m.G1
	if h3 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 32
	cE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B = cF
	u = cM
	K = cG
	f = cH
	be = cI
	bf = cJ
	bg = cK
	bh = cL
	goto v
a:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = l
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = C
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 32
	m.StepsLeft = b
	return 0
w:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	e = cT
	goto x
y:
	cV = m.G0
	bi = cV + -64
	m.G0 = bi
	bj = 4
	bk = u << (uint(bj) % 32)
	bl = bk + B
	ao = bk
	n = bi
	L = bl + bj
	C = bl
	goto z
A:
	ap = 0
	cX = m.G1
	if cX == 2 {
		goto au
	}
	R = K
	ar = ap
	bn = ap
av:
	c5 = m.G1
	if c5 == 2 {
		goto aw
	}
	bo = ap
ax:
	dc = m.G1
	if dc == 0 {
		goto ay
	}
	D = bn
az:
	de = m.G1
	bp = 0
	if base.B2i32(de == bp)|base.B2i32(bo == bp) != 0 {
		goto aA
	}
	as = ar
aB:
	dh = m.G1
	if dh == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dr = m.G1
	if dr == 1 {
		h = B
		i = K
		j = ao
		k = L
		l = 0
		goto a
	}
	v = bq
	goto B
au:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	R = c2
	ar = c4
	bn = c3
	goto av
aD:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(at))) = R
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ar
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	bq = 0
	goto f
aw:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bo = db
	goto ax
ay:
	m.StepsLeft = b - 1
	dd = Fn9840(m, R)
	a = m.M
	b = m.StepsLeft
	D = dd + 1
	goto az
aA:
	m.StepsLeft = b - 1
	df = Fn4592(m, D)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aD
	}
	as = df
	goto aB
aC:
	if D == 0 {
		goto g
	}
	if D == 0 {
		goto g
	}
	base.MemoryCopy(m, as, R, D)
g:
	bq = as
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	goto D
E:
	au = 1
	m.StepsLeft = b - 1
	du = Fn4475(m, au, 76)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == au {
		h = B
		i = K
		j = v
		k = L
		l = au
		goto a
	}
	g = du
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	br = C + 8
	*(*int32)(unsafe.Add(a, uint32(br))) = g
	dx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	S = dx
	w = br
	goto H
I:
	m.StepsLeft = b - 1
	dz = Fn7467(m, S, v, u)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		h = S
		i = g
		j = v
		k = w
		l = 2
		goto a
	}
	T = dz
	goto J
K:
	if T != 0 {
		cp = T
		cq = g
		cr = v
		cs = w
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, _consts[51]))
	A = bs
	U = base.B2i32(bs == 0)
	goto L
M:
	if U != 0 {
		ba = A
		bb = g
		bc = U
		bd = w
		goto e
	}
	m.StepsLeft = b - 1
	bt = Fn3087(m, A, u)
	a = m.M
	b = m.StepsLeft
	bu = base.B2i32(bt != 2)
	if bt != 2 {
		ba = A
		bb = g
		bc = bu
		bd = w
		goto e
	}
	av = bu
	goto N
O:
	aw = 0
	dE = m.G1
	if dE == 2 {
		goto aE
	}
	x = A
	bv = aw
	bw = aw
aF:
	dM = m.G1
	if dM == 2 {
		goto aG
	}
	ay = aw
aH:
	dT = m.G1
	if dT == 0 {
		goto aI
	}
	V = bv
	E = bw
aJ:
	dW = m.G1
	bz = 0
	if base.B2i32(dW == bz)|base.B2i32(ay == bz) != 0 {
		goto aK
	}
	r = V
aL:
	dZ = m.G1
	if dZ == 0 {
		goto aM
	}
	az = x
aN:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(ay == 1) != 0 {
		goto aO
	}
aP:
	d4 = m.G1
	if d4 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ee = m.G1
	if ee == 1 {
		h = A
		i = g
		j = av
		k = w
		l = 3
		goto a
	}
	d = aB
	goto P
aE:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	dK = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	x = dJ
	bv = dL
	bw = dK
	goto aF
h:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bF
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bD
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = E
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 12
	aB = 0
	goto d
aG:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ay = dS
	goto aH
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if bx&8192 != 0 {
		goto aR
	}
	dU = *(*int32)(unsafe.Add(a, uint32(x+12)))
	by = dU
aS:
	dV = *(*int32)(unsafe.Add(a, _consts[41]))
	V = dV
	E = by
	goto aJ
aR:
	by = int32(uint32(bx)>>15) & 127
	goto aS
aK:
	m.StepsLeft = b - 1
	dX = Fn3063(m, V, E)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bD = x
		bE = V
		bF = 0
		goto h
	}
	r = dX
	goto aL
aM:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if d0&32 != 0 {
		goto aT
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bA = d1
aU:
	az = bA
	goto aN
aT:
	bA = x + 12
	goto aU
aO:
	m.StepsLeft = b - 1
	Fn3067(m, r, 0, E, az, r)
	a = m.M
	b = m.StepsLeft
	bB = 1
	d3 = m.G1
	if d3 == bB {
		bD = az
		bE = r
		bF = bB
		goto h
	}
	goto aP
aQ:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if bC&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(r+12))) = E
		aB = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bC&-4161537 | E<<15
	aB = r
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	eg = *(*int32)(unsafe.Add(a, _consts[52]))
	W = eg
	goto R
S:
	X = 0
	ei = m.G1
	if ei == 2 {
		goto aV
	}
	aC = W
	aD = g
	O = 17965872
	bG = X
	bH = X
aW:
	es = m.G1
	if es == 2 {
		goto aX
	}
	aE = X
aY:
	ez = m.G1
	if ez == 0 {
		goto aZ
	}
	aG = bG
	bJ = X
	Y = bH
a0:
	eC = m.G1
	if eC == 0 {
		goto a1
	}
	Z = aC
a2:
	eE = m.G1
	bK = 0
	if base.B2i32(eE == bK)|base.B2i32(aE == bK) != 0 {
		goto a3
	}
a4:
	eG = m.G1
	if eG == 0 {
		goto a5
	}
	aH = Z
a6:
	eH = m.G1
	if eH == 0 {
		goto a7
	}
	aI = Y
a8:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aE == 1) != 0 {
		goto a9
	}
	bN = O
ba:
	eO = m.G1
	if eO == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eY = m.G1
	if eY == 1 {
		h = W
		i = g
		j = d
		k = w
		l = 4
		goto a
	}
	c = bR
	goto T
aV:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 20
	em = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	eo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	er = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aC = en
	aD = eo
	O = ep
	bG = er
	bH = eq
	goto aW
j:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bQ
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aG
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 20
	bR = 0
	goto i
aX:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aE = ey
	goto aY
aZ:
	eA = m.G0
	aF = eA - 16
	m.G0 = aF
	bI = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bI
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(O+60))))
	aG = aF
	bJ = base.B2i32(eB&2 == 0)
	Y = bI
	goto a0
a1:
	if bJ != 0 {
		aH = aC
		goto a6
	}
	eD = *(*int32)(unsafe.Add(a, _consts[53]))
	Z = eD
	goto a2
a3:
	bL = 0
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16910086, bL)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bO = Z
		bP = Y
		bQ = bL
		goto j
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	eI = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+12)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+328)))
	aI = eK
	goto a8
a9:
	m.StepsLeft = b - 1
	eM = Fn4471(m, aI, aH, 0, aD, O, 24)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eN = m.G1
	if eN == bM {
		bO = aH
		bP = aI
		bQ = bM
		goto j
	}
	bN = eM
	goto ba
bb:
	m.G0 = aG + 16
	bR = bN
	goto i
U:
	e0 = *(*int32)(unsafe.Add(a, _consts[54]))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = e1
	o = e0
	goto V
W:
	aJ = 0
	e3 = m.G1
	if e3 == 2 {
		goto bc
	}
	ab = aa
	bS = aJ
	bT = aJ
bd:
	fb = m.G1
	if fb == 2 {
		goto be
	}
	aL = aJ
bf:
	fi = m.G1
	if fi == 0 {
		goto bg
	}
	ac = ab
	F = bS
	aN = bT
bh:
	fm = m.G1
	bU = 0
	if base.B2i32(fm == bU)|base.B2i32(aL == bU) != 0 {
		goto bi
	}
	aO = ac
bj:
	fp = m.G1
	if fp == 0 {
		goto bk
	}
	ad = aO
	aP = aN
bl:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aL == 1) != 0 {
		goto bm
	}
	bW = ad
bn:
	ft = m.G1
	if ft == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fD = m.G1
	if fD == 1 {
		h = c
		i = aa
		j = d
		k = o
		l = 5
		goto a
	}
	ae = b0
	goto X
bc:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 12
	e7 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ab = e8
	bS = fa
	bT = e9
	goto bd
l:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = bZ
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bX
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bY
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	b0 = 0
	goto k
be:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	aL = fh
	goto bf
bg:
	fj = m.G0
	p = fj - 32
	m.G0 = p
	m.StepsLeft = b - 1
	aM = Fn9840(m, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aM
	fk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fk
	fl = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+30)) = uint16(fl)
	ac = p + 4
	F = p
	aN = aM
	goto bh
bi:
	m.StepsLeft = b - 1
	fn = Fn7529(m, ac)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		bX = ac
		bY = aN
		bZ = 0
		goto l
	}
	aO = fn
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = aO
	ad = F + 4
	aP = F + 30
	goto bl
bm:
	m.StepsLeft = b - 1
	fr = Fn7513(m, 18726576, ad, aP)
	a = m.M
	b = m.StepsLeft
	bV = 1
	fs = m.G1
	if fs == bV {
		bX = ad
		bY = aP
		bZ = bV
		goto l
	}
	bW = fr
	goto bn
bo:
	m.G0 = F + 32
	b0 = bW
	goto k
Y:
	fF = m.G1
	if fF == 2 {
		goto bp
	}
	af = c
	aS = o
	ag = ae
bq:
	fN = m.G1
	if fN == 2 {
		goto br
	}
	aT = 0
bs:
	fU = m.G1
	b1 = 0
	if base.B2i32(fU == b1)|base.B2i32(aT == b1) != 0 {
		goto bt
	}
bu:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(aT == 1) != 0 {
		goto bv
	}
bw:
	fZ = m.G1
	if fZ == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f9 = m.G1
	if f9 == 1 {
		h = c
		i = ae
		j = d
		k = o
		l = 6
		goto a
	}
	b5 = b4
	goto Z
bp:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 12
	fJ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(aR)))
	fL = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	af = fK
	aS = fL
	ag = fM
	goto bq
n:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = b3
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = af
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ag
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 12
	b4 = 0
	goto m
br:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	aT = fT
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn8498(m, af)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		b3 = 0
		goto n
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	fX = Fn8501(m, af, aS, ag)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fY = m.G1
	if fY == b2 {
		b3 = b2
		goto n
	}
	goto bw
bx:
	b4 = ag
	goto m
aa:
	y = b5
	goto ab
ac:
	if y != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gc&8 != 0 {
		goto b
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 7
		goto a
	}
	goto b
af:
	gg = m.G1
	if gg == 2 {
		goto by
	}
	aV = c
bz:
	gn = m.G1
	gp = m.G1
	if gp == 2 {
		goto bA
	}
	b6 = 0
bB:
	if base.B2i32(gn == 0)|base.B2i32(b6 == 0) != 0 {
		goto bC
	}
bD:
	gx = m.G1
	if gx == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gI = m.G1
	if gI == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 8
		goto a
	}
	goto ag
by:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	aV = gm
	goto bz
bE:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	b7 = 4
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + b7
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = aV
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + b7
	goto o
bA:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	b6 = gv
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn6630(m, aV)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bE
	}
	goto bD
ah:
	m.StepsLeft = b - 1
	Fn3075(m, d, u, c)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 9
		goto a
	}
	goto ai
aj:
	G = 0
	gM = m.G1
	if gM == 2 {
		goto bF
	}
	s = d
	b8 = G
	b9 = G
	ah = G
	aW = G
	ai = G
bG:
	gX = m.G1
	if gX == 2 {
		goto bH
	}
	aX = G
bI:
	g4 = m.G1
	if g4 != 0 {
		goto bJ
	}
	aY = base.B2i32(s == 0)
bK:
	g5 = m.G1
	if g5 == 0 {
		goto bL
	}
	aj = aY
	aZ = b9
bM:
	g6 = m.G1
	if g6 == 0 {
		goto bN
	}
	Q = aj
	ak = aZ
	al = ah
	am = aW
	an = ai
bO:
	g8 = m.G1
	cd = 0
	if base.B2i32(g8 == cd)|base.B2i32(aX == cd) != 0 {
		goto bP
	}
	a3 = ak
bQ:
	hb = m.G1
	if hb == 0 {
		goto bR
	}
bS:
	a4 = Q
	a5 = a3
	a6 = al
	a7 = am
	a8 = an
p:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(aX == 1) != 0 {
		goto bT
	}
c:
	hf = m.G1
	if hf == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hp = m.G1
	if hp == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 10
		goto a
	}
	goto ak
bF:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 24
	gQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(H)))
	gS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(H)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(H)+8))
	s = gR
	b8 = gS
	b9 = gW
	ah = gT
	aW = gU
	ai = gV
	goto bG
r:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = ck
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cj
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 24
	goto q
bH:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	aX = g3
	goto bI
bJ:
	aY = b8
	goto bK
bL:
	if aY != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	cb = ca & 2048
	if cb != 0 {
		goto c
	}
	aj = ca & 16789504
	aZ = cb
	goto bM
bN:
	if aj != 0 {
		a4 = aj
		a5 = aZ
		a6 = ah
		a7 = aW
		a8 = ai
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	a1 = s + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 <= a0 {
		a4 = a0
		a5 = a2
		a6 = ah
		a7 = a1
		a8 = ai
		goto p
	}
	cc = s + 20
	g7 = *(*int32)(unsafe.Add(a, uint32(cc)))
	Q = a0
	ak = a2
	al = g7
	am = a1
	an = cc
	goto bO
bP:
	m.StepsLeft = b - 1
	g9 = Fn4613(m, al, Q, 4, ak)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		cf = Q
		cg = ak
		ch = al
		ci = am
		cj = an
		ck = 0
		goto r
	}
	a3 = g9
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(am))) = Q
	*(*int32)(unsafe.Add(a, uint32(an))) = a3
	goto bS
bT:
	m.StepsLeft = b - 1
	hd = Fn6077(m, s)
	a = m.M
	b = m.StepsLeft
	ce = 1
	he = m.G1
	if he == ce {
		cf = a4
		cg = a5
		ch = a6
		ci = a7
		cj = a8
		ck = ce
		goto r
	}
	goto c
al:
	hr = m.G1
	if hr == 2 {
		goto bU
	}
	a9 = d
bV:
	hy = m.G1
	hz = m.G1
	if hz == 2 {
		goto bW
	}
	cl = 0
bX:
	if base.B2i32(hy == 0)|base.B2i32(cl == 0) != 0 {
		goto bY
	}
bZ:
	hH = m.G1
	if hH == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hS = m.G1
	if hS == 1 {
		h = c
		i = y
		j = d
		k = o
		l = 11
		goto a
	}
	goto am
bU:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	a9 = hx
	goto bV
b0:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	cm = 4
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + cm
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = a9
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + cm
	goto s
bW:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	cl = hF
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn6630(m, a9)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		goto b0
	}
	goto bZ
an:
	*(*int32)(unsafe.Add(a, _consts[51])) = d
	goto ao
ap:
	if f == 0 {
		goto t
	}
	hV = *(*int32)(unsafe.Add(a, uint32(C)))
	if hV != 0 {
		goto t
	}
	hW = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ct = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(f)+16))
	cv = *(*int64)(unsafe.Add(a, uint32(f)+24))
	cw = *(*int64)(unsafe.Add(a, uint32(f)+32))
	cx = *(*int64)(unsafe.Add(a, uint32(f)+40))
	cy = *(*int64)(unsafe.Add(a, uint32(f)+48))
	cz = *(*int64)(unsafe.Add(a, uint32(f)+56))
	cn = 8
	q = *(*int32)(unsafe.Add(a, uint32(C+cn)))
	hX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(q))) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(q+56))) = cz
	*(*int64)(unsafe.Add(a, uint32(q+48))) = cy
	*(*int64)(unsafe.Add(a, uint32(q+40))) = cx
	*(*int64)(unsafe.Add(a, uint32(q+32))) = cw
	*(*int64)(unsafe.Add(a, uint32(q+24))) = cv
	*(*int64)(unsafe.Add(a, uint32(q+16))) = cu
	co = q + cn
	*(*int64)(unsafe.Add(a, uint32(co))) = ct
	*(*int64)(unsafe.Add(a, uint32(n))) = ct
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cv
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cw
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cx
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cy
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = cz
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = hW
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(q - -64))) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h0
t:
	m.G0 = n - -64
	m.StepsLeft = b
	return u
ar:
	m.StepsLeft = b - 1
	Fn4013(m, 16890204, 0)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		h = cp
		i = cq
		j = cr
		k = cs
		l = 12
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bH, bI, bJ, bK, bL, l, bM, bN, bO, bP, bQ, bR, bS, d, i int32
	var e, aM, aN, y, aO, bT, bU, bV, bW, bX, bY, bZ, j, b0, b1, aP int32
	var b2, Y, f, b3, b4, aQ, aR, H, Z, b5, b6, z, A, b7, aS, b8 int32
	var aT, b9, ca, aa, cb, I, cc, cd, ce, cf, cg, ch, aU, ci, cj, J int32
	var ab, ck, cl, cm, cn, co, cp, cq, cr, aV, cs, ct, aW, cu, cv, cw int32
	var cx, cy, cz, cA, aX, cB, cC, cD, aY, aZ, cE, g, cF, a0, K, ac int32
	var cG, cH, cI, cJ, a1, B, cK, L, a2, a3, a4, ad, N, ae, cL, C int32
	var a5, a6, cM, a7, a8, a9, af, ag, c, cN, cO, v, O, cP, cQ, cR int32
	var ah, cS, cT, cU, ba, cV, bb, bc, bd, cW, ai, cX, cY, aj, P, Q int32
	var ak, al, am, cZ, c0, c1, k, D, w, E, be, c2, c3, bf, an, c4 int32
	var c5, c6, F, c7, c8, c9, ao, bg, bh, da, ap, db, bi, bj, dc, bk int32
	var aq, R, ar, as, at, dd, de, df, S, au, av, bl, bm, bn, dg, dh int32
	var aw, bo, bp, ax, ay, az, aA, bq, br, di, T, dj, dk, dl, dm, dn int32
	var U, do, dp, dq, dr, h, bs, bt, aB, ds, dt, du, dv, dw, dx, dy int32
	var aC, dz, dA, bu, bv, V, aD, dB, bw, aE, dC, bx, dD, dE, aF, dF int32
	var by, dG, dH, dI, dJ, bz, W, aG, aH, dK, dL, bA, dM, aI, dN, dO int32
	var bB, bC, bD, bE, dP, dQ, dR, dS, dT, dU, X, dV, dW, dX, bF, dY int32
	var bG, aJ, aK, aL, dZ, G, d0, n, o, p, q, r, s, t, d1, d2 int32
	var d3, d4, d5, d6, u, d7, d8, d9 int32
	x = 0
	bH = m.G1
	if bH == 2 {
		goto j
	}
	d = l0
	i = l1
	e = l2
	aM = x
	aN = x
	y = x
	aO = x
k:
	bT = m.G1
	if bT == 2 {
		goto l
	}
	j = x
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	Y = aM
	f = aO
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	H = Y
	Z = aN
q:
	b5 = m.G1
	if b5 == 0 {
		goto r
	}
	z = H
	A = Z
s:
	b7 = m.G1
	if z != 0 {
		goto t
	}
	aS = 1
u:
	if aS != 0 {
		goto v
	}
	I = z
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	g = I
y:
	cF = m.G1
	if cF == 0 {
		goto z
	}
	K = A
	ac = y
A:
	cG = m.G1
	if cG|K != 0 {
		goto B
	}
	B = g >> 1
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	a3 = g
	a4 = ac
E:
	ad = a3
	N = B
	ae = a4
d:
	cL = m.G1
	if cL != 0 {
		goto F
	}
	C = N & 16777215
	a5 = *(*int32)(unsafe.Add(a, _consts[21]))
	a6 = base.B2i32(a5 <= C)
	if a5 <= C {
		af = C
		ag = a6
		c = 0
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[22])))
	a7 = C
	a8 = a6
	a9 = cM
G:
	af = a7
	ag = a8
	c = a9
e:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	v = af
	O = ag
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	ah = O
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	P = d
	Q = i
	ak = e
	al = v
	am = ah
M:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
O:
	c1 = m.G1
	if c1 == 0 {
		goto P
	}
	k = P
	D = Q
	w = ak
	E = al
	be = am
Q:
	c2 = m.G1
	if c2 == 0 {
		goto R
	}
	an = be
S:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
	F = an
U:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	R = k
	ar = D
	as = w
	at = E
W:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(j == 5) != 0 {
		goto X
	}
Y:
	df = m.G1
	if df == 0 {
		goto Z
	}
	S = R
	au = ar
	av = as
	bl = c
	bm = at
	bn = F
aa:
	dg = m.G1
	if dg == 0 {
		goto ab
	}
	bo = S
	bp = bl
ac:
	ax = bo
	ay = au
	az = av
	aA = bp
	bq = bm
	br = bn
ad:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(j == 6) != 0 {
		goto ae
	}
	bG = ax
af:
	aJ = bG
	aK = ay
	aL = aA
f:
	dZ = m.G1
	if dZ == 0 {
		goto ag
	}
ah:
	G = aL
b:
	d0 = m.G1
	if d0 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 28
	bL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = bM
	i = bS
	e = bN
	aM = bO
	aN = bP
	y = bQ
	aO = bR
	goto k
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = t
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = f
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 28
	m.StepsLeft = b
	return 0
l:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	j = bZ
	goto m
n:
	b1 = m.G0
	aP = b1 - 32
	m.G0 = aP
	b2 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Y = b2
	f = aP
	goto o
p:
	if Y != 0 {
		b4 = *(*int32)(unsafe.Add(a, uint32(e)))
		aQ = 127
		aR = int32(uint32(b4)>>22) & aQ
		H = base.B2i32(aR != aQ)
		Z = aR
		goto q
	}
	G = d
	goto b
r:
	if H != 0 {
		ad = H
		N = Z
		ae = y
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[46]))
	z = b6
	A = 0
	goto s
t:
	aS = b7
	goto u
v:
	b8 = m.G1
	aT = 0
	if base.B2i32(b8 == aT)|base.B2i32(j == aT) != 0 {
		goto aj
	}
	aa = z
ak:
	cb = m.G1
	if cb == 0 {
		goto al
	}
am:
	I = aa
	goto w
aj:
	m.StepsLeft = b - 1
	b9 = Fn7939(m, 16862160, 8)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		n = d
		o = i
		p = e
		q = z
		r = A
		s = y
		t = 0
		goto a
	}
	aa = b9
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[46])) = aa
	goto am
x:
	cd = m.G1
	if cd == 2 {
		goto an
	}
	J = e
	ab = I
ao:
	ck = m.G1
	cl = m.G1
	if cl == 2 {
		goto ap
	}
	aV = 0
aq:
	if base.B2i32(ck == 0)|base.B2i32(aV == 0) != 0 {
		goto ar
	}
	aW = J
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = 1
	cE = m.G1
	if cE == aZ {
		n = d
		o = i
		p = e
		q = I
		r = A
		s = y
		t = aZ
		goto a
	}
	g = aY
	goto y
an:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	cj = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	J = ci
	ab = cj
	goto ao
au:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = J
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ab
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aY = 0
	goto g
ap:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aV = cr
	goto aq
ar:
	m.StepsLeft = b - 1
	cs = Fn8485(m, J, ab, 2)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto au
	}
	aW = cs
	goto as
at:
	aY = aW
	goto g
z:
	a0 = base.B2i32(g == 2)
	if g == 2 {
		ad = g
		N = A
		ae = a0
		goto d
	}
	K = base.B2i32(g&1 == 0)
	ac = a0
	goto A
B:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 2) != 0 {
		goto av
	}
	a1 = K
aw:
	B = a1
	goto C
av:
	m.StepsLeft = b - 1
	cI = Fn5901(m, g)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		n = d
		o = i
		p = e
		q = g
		r = K
		s = ac
		t = 2
		goto a
	}
	a1 = cI
	goto aw
D:
	L = 0
	a2 = base.B2i32(B < L)
	if B < L {
		af = B
		ag = a2
		c = L
		goto e
	}
	a3 = L
	a4 = a2
	goto E
F:
	a7 = N
	a8 = ae
	a9 = ad
	goto G
H:
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	v = cO
	O = base.B2i32(d != c)
	goto I
J:
	if O != 0 {
		cR = *(*int32)(unsafe.Add(a, uint32(d+12)))
		ah = base.B2i32(cR != 1)
		goto K
	}
	cQ = base.B2i32(v == 1048576)
	if v == 1048576 {
		S = d
		au = i
		av = e
		bl = cQ
		bm = v
		bn = O
		goto aa
	}
	G = d
	goto b
L:
	if ah != 0 {
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if cT&1 != 0 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if cU != 1 {
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	cV = base.B2i32(ba&1 == 0)
	if ba&1 == 0 {
		k = d
		D = i
		w = e
		E = v
		be = cV
		goto Q
	}
c:
	bb = 16970554
	bc = *(*int32)(unsafe.Add(a, _consts[55]))
	bd = base.B2i32(bc == d)
	if bd == 0 {
		goto ax
	}
	ai = bb
ay:
	cX = *(*int32)(unsafe.Add(a, _consts[56]))
	if bc != c {
		goto az
	}
	aj = bb
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	P = cX
	Q = f + 16
	ak = aj
	al = ai
	am = bd
	goto M
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ai = cW
	goto ay
az:
	cY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aj = cY
	goto aA
N:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16814728, Q)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		n = P
		o = Q
		p = ak
		q = c
		r = al
		s = am
		t = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c3 = *(*int32)(unsafe.Add(a, _consts[57]))
	bf = base.B2i32(c != c3)
	if bf != 0 {
		an = bf
		goto S
	}
	G = k
	goto b
T:
	m.StepsLeft = b - 1
	c5 = Fn7542(m, w)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		n = k
		o = D
		p = w
		q = c
		r = E
		s = an
		t = 4
		goto a
	}
	F = c5
	goto U
V:
	if F != 0 {
		goto aB
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[57]))
	if base.B2i32(k != c8)&base.B2i32(E != 1048576) == 0 {
		goto aC
	}
	bg = 16970554
	bh = *(*int32)(unsafe.Add(a, _consts[55]))
	if k != bh {
		goto aD
	}
	ap = bg
aE:
	db = *(*int32)(unsafe.Add(a, _consts[56]))
	bi = base.B2i32(bh == c)
	if bi == 0 {
		goto aF
	}
	bk = bi
	aq = bg
aG:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	R = db
	ar = bk
	as = aq
	at = ap
	goto W
aB:
	G = k
	goto b
aC:
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ao = c9 & 3145728
	if ao == 0 {
		ax = ao
		ay = D
		az = w
		aA = c
		bq = E
		br = F
		goto ad
	}
	aJ = ao
	aK = D
	aL = c
	goto f
aD:
	da = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ap = da
	goto aE
aF:
	bj = c + 4
	dc = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = bj
	aq = dc
	goto aG
X:
	m.StepsLeft = b - 1
	Fn3993(m, R, 16814728, f)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		n = R
		o = ar
		p = as
		q = c
		r = at
		s = F
		t = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dh = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = dh & 3145728
	if aw != 0 {
		aJ = aw
		aK = au
		aL = S
		goto f
	}
	bo = aw
	bp = S
	goto ac
ae:
	T = 0
	dj = m.G1
	if dj == 2 {
		goto aH
	}
	h = az
	bs = T
	bt = T
	aB = T
aI:
	ds = m.G1
	if ds == 2 {
		goto aJ
	}
	aC = T
aK:
	dz = m.G1
	if dz == 0 {
		goto aL
	}
	V = bs
	aD = bt
aM:
	dB = m.G1
	if V != 0 {
		goto aN
	}
	bw = 1
aO:
	aE = 0
	dC = m.G1
	if base.B2i32(dC == aE)|base.B2i32(aC == aE) != 0 {
		goto aP
	}
	bx = aE
aQ:
	if bx != 0 {
		goto aR
	}
	aF = aD
aS:
	dF = m.G1
	if dF == 0 {
		goto aT
	}
	W = V
	aG = aF
	aH = aB
aU:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(aC == 1) != 0 {
		goto aV
	}
	aI = W
aW:
	dN = m.G1
	if dN == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dY = m.G1
	if dY == 1 {
		n = ax
		o = ay
		p = az
		q = aA
		r = bq
		s = br
		t = 6
		goto a
	}
	bG = bF
	goto af
aH:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(U)))
	dp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	h = do
	bs = dr
	bt = dp
	aB = dq
	goto aI
i:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bE
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(X))) = h
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bD
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bF = 0
	goto h
aJ:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aC = dy
	goto aK
aL:
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = 127
	bv = int32(uint32(dA)>>22) & bu
	V = base.B2i32(bv != bu)
	aD = bv
	goto aM
aN:
	bw = dB
	goto aO
aP:
	bx = bw
	goto aQ
aR:
	m.StepsLeft = b - 1
	dD = Fn3568(m, h)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bB = V
		bC = aD
		bD = aB
		bE = 0
		goto i
	}
	aF = dD
	goto aS
aT:
	by = h + 16
	m.StepsLeft = b - 1
	dG = Fn3575(m, aF)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dI&32 != 0 {
		goto aY
	}
	bz = by
aZ:
	W = bz
	aG = dG
	aH = dH
	goto aU
aY:
	dJ = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = dJ
	goto aZ
aV:
	m.StepsLeft = b - 1
	dL = Fn7540(m, W, aH, aG)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dM = m.G1
	if dM == bA {
		bB = W
		bC = aG
		bD = aH
		bE = bA
		goto i
	}
	aI = dL
	goto aW
aX:
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dO&-3145729 | aI
	bF = aI
	goto h
ag:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	goto ah
ai:
	m.G0 = f + 32
	m.StepsLeft = b
	return G
}
func Fn3707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, c1, c2, c3, c4, c5, s, c6, c7, c8, c9, da, db, dc, bx, d int32
	var e, h, by, bz, bA, dd, de, df, dg, dh, di, dj, g, dk, dl, bB int32
	var bC, dm, F, i, G, R, dn, do, bD, ay, dp, dq, dr, ds, dt, S int32
	var du, dv, dw, dx, t, T, bE, az, dy, dz, dA, dB, dC, dD, dE, aA int32
	var dF, dG, U, dH, bF, dI, dJ, j, dK, aB, dL, dM, bG, dN, dO, bH int32
	var dP, bI, bJ, bK, dQ, dR, dS, dT, dU, dV, V, dW, dX, dY, aC, dZ int32
	var x, d0, bL, W, d1, y, d2, d3, d4, d5, d6, X, d7, d8, d9, ea int32
	var aD, bM, bN, bO, eb, ec, ed, ee, ef, eg, eh, aE, ei, ej, bP, Y int32
	var aF, ek, bQ, bR, bS, z, A, bT, aG, Z, bU, el, bV, em, aH, bW int32
	var aa, H, aI, aJ, I, J, aK, aL, en, bX, bY, eo, ep, ab, bZ, eq int32
	var aM, er, ac, aN, es, et, b0, eu, b1, b2, b3, ev, ew, ex, ey, ez int32
	var eA, ad, eB, eC, eD, b4, b5, eE, aO, eF, ae, aP, b6, eG, eH, K int32
	var eI, eJ, eK, aQ, eL, af, ag, ah, eM, k, eN, eO, eP, eQ, eR, L int32
	var eS, eT, eU, eV, eW, aR, aS, b7, b8, b9, eX, eY, eZ, e0, e1, e2 int32
	var e3, aT, e4, e5, ca, aU, aV, e6, cb, cc, cd, ce, B, aW, aX, aY int32
	var cf, e7, cg, e8, aZ, ch, ai, a0, a1, N, a2, e9, ci, cj, fa, fb int32
	var aj, fc, ak, fd, ck, fe, cl, ff, cm, cn, fg, fh, fi, fj, fk, fl int32
	var O, fm, fn, fo, co, fp, cp, a3, c, f, fq, fr, al, fs, u, cq int32
	var cr, ft, a4, fu, cs, ct, a5, cu, fv, cv, am, a6, fw, cw, a7, fx int32
	var fy, fz, cx, an, ao, fA, a8, a9, fB, fC, ba, fD, cy, cz, P, fE int32
	var fF, cA, ap, aq, ar, fG, bb, bc, fH, fI, bd, fJ, cB, be, fK, bf int32
	var as, at, bg, fL, fM, au, fN, Q, fO, fP, fQ, fR, fS, C, fT, fU int32
	var fV, fW, fX, fY, v, av, cC, cD, bh, bi, fZ, f0, f1, f2, f3, f4 int32
	var f5, bj, f6, cE, cF, bk, D, f7, cG, f8, f9, l, ga, bl, cH, gb int32
	var cI, bm, bn, bo, gc, cJ, gd, cK, ge, gf, cL, cM, bp, bq, br, bs int32
	var gg, cN, gh, gi, gj, cO, cP, cQ, cR, cS, gk, gl, gm, gn, gp, gq int32
	var E, gr, gs, gt, cT, gu, cU, gv, gw, cV, gx, cW, bt, bu, bv, gy int32
	var gz, aw, gA, gB, gC, cX, cY, cZ, c0, gD, gE, bw, gF, gG, gH, n int32
	var o, p, q, r, gI, gJ, gK, gL, gM, gN, w, gO, gP, gQ int32
	ax = 0
	c1 = m.G1
	if c1 == 2 {
		goto t
	}
	bx = l0
	d = l1
	e = l2
	h = l3
	by = l4
	bz = ax
	bA = ax
u:
	dd = m.G1
	if dd == 2 {
		goto v
	}
	g = ax
w:
	dk = m.G1
	if dk == 0 {
		goto x
	}
	F = bx
	i = by
	G = bz
	R = bA
y:
	dn = m.G1
	if dn == 0 {
		goto z
	}
A:
	do = m.G1
	bD = 0
	if base.B2i32(do == bD)|base.B2i32(g == bD) != 0 {
		goto B
	}
	x = G
C:
	d0 = m.G1
	if d0 == 0 {
		goto D
	}
	W = F
E:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	aO = e
G:
	eF = m.G1
	if eF == 0 {
		a3 = W
		c = aO
		f = x
		goto g
	}
	ae = W
	aP = aO
	b6 = x
H:
	eG = m.G1
	if eG == 0 {
		goto I
	}
	K = b6
J:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aQ = aP
L:
	eL = m.G1
	if eL == 0 {
		a3 = ae
		c = aQ
		f = K
		goto g
	}
	af = ae
	ag = aQ
	ah = K
h:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	cp = ag
N:
	a3 = af
	c = cp
	f = ah
g:
	fq = m.G1
	if fq == 0 {
		goto O
	}
	al = a3
P:
	fs = m.G1
	if fs == 0 {
		goto Q
	}
	an = al
	ao = h
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	a9 = an
T:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
V:
	ba = a9
i:
	fD = m.G1
	if fD == 0 {
		goto W
	}
	ap = ba
	aq = c
	ar = ao
X:
	fG = m.G1
	if fG == 0 {
		goto Y
	}
	bc = ap
Z:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
ab:
	bd = bc
j:
	fJ = m.G1
	if fJ == 0 {
		goto ac
	}
	as = bd
	at = aq
	bg = f
ad:
	fL = m.G1
	if fL == 0 {
		goto ae
	}
	au = as
af:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	cU = au
ah:
	gv = m.G1
	if gv == 0 {
		goto ai
	}
aj:
	cV = cU
ak:
	gx = m.G1
	if gx == 0 {
		goto al
	}
	cW = cV
	bt = at
	bu = ar
	bv = bg
am:
	gy = m.G1
	if gy == 0 {
		goto an
	}
	aw = cW
ao:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
aq:
	gC = m.G1
	if gC == 0 {
		goto ar
	}
	cX = aw
	cY = bt
	cZ = bu
	c0 = bv
as:
	gD = m.G1
	if gD == 0 {
		goto at
	}
	bw = cX
au:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(g == 8) != 0 {
		goto av
	}
aw:
	gH = m.G1
	if gH == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 28
	c5 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	da = *(*int32)(unsafe.Add(a, uint32(s)+20))
	db = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bx = c6
	d = dc
	e = c7
	h = c8
	by = c9
	bz = da
	bA = db
	goto u
a:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = r
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = R
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 28
	m.StepsLeft = b
	return 0
v:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	g = dj
	goto w
x:
	dl = m.G0
	bB = dl - 16
	m.G0 = bB
	bC = d + 4
	dm = *(*int32)(unsafe.Add(a, uint32(bC)))
	F = bC
	i = bB
	G = 2
	R = dm
	goto y
z:
	switch e {
	case 0:
		af = F
		ag = e
		ah = G
		goto h
	case 1:
		ae = F
		aP = e
		b6 = G
		goto H
	default:
	}
	goto A
B:
	ay = 0
	dp = m.G1
	if dp == 2 {
		goto ay
	}
	t = e
	T = h
	bE = ay
	az = ay
az:
	dy = m.G1
	if dy == 2 {
		goto aA
	}
	aA = ay
aB:
	dF = m.G1
	if dF == 0 {
		goto aC
	}
	U = bE
aD:
	dH = m.G1
	bF = 0
	if base.B2i32(dH == bF)|base.B2i32(aA == bF) != 0 {
		goto aE
	}
	j = U
aF:
	dK = m.G1
	if dK != 0 {
		goto aG
	}
	aB = base.B2i32(t <= 0)
aH:
	dL = m.G1
	if dL == 0 {
		goto aI
	}
aJ:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aA == 1) != 0 {
		goto aK
	}
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
d:
	dP = m.G1
	if dP == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dZ = m.G1
	if dZ == 1 {
		n = F
		o = e
		p = h
		q = G
		r = 0
		goto a
	}
	x = aC
	goto C
ay:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	dv = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	t = du
	T = dx
	bE = dv
	az = dw
	goto az
k:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bK
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bJ
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	aC = 0
	goto e
aA:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aA = dE
	goto aB
aC:
	dG = *(*int32)(unsafe.Add(a, _consts[41]))
	U = dG
	goto aD
aE:
	m.StepsLeft = b - 1
	dI = Fn3063(m, U, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bI = U
		bJ = az
		bK = 0
		goto k
	}
	j = dI
	goto aF
aG:
	aB = az
	goto aH
aI:
	if aB != 0 {
		goto d
	}
	if T == 0 {
		goto d
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3067(m, j, 0, t, T, j)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dN = m.G1
	if dN == bG {
		bI = j
		bJ = aB
		bK = bG
		goto k
	}
	goto aL
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if bH&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j+12))) = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bH&-4161537 | t<<15
	aC = j
	goto e
aN:
	aC = j
	goto e
D:
	bL = base.B2i32(e < 2)
	if e < 2 {
		af = bL
		ag = e
		ah = x
		goto h
	}
	W = bL
	goto E
F:
	y = 0
	d2 = m.G1
	if d2 == 2 {
		goto aO
	}
	aD = x
	bM = y
	bN = y
	bO = y
aP:
	eb = m.G1
	if eb == 2 {
		goto aQ
	}
	aE = y
aR:
	ei = m.G1
	if ei == 0 {
		goto aS
	}
	z = aD
	A = bM
	bT = y
	aG = bN
	Z = bO
	bU = y
aT:
	el = m.G1
	if el == 0 {
		goto aU
	}
	aK = z
	aL = A
aV:
	en = m.G1
	bX = 0
	if base.B2i32(en == bX)|base.B2i32(aE == bX) != 0 {
		goto aW
	}
aX:
	ep = m.G1
	if ep == 0 {
		goto aY
	}
	ab = aK
	bZ = aL
aZ:
	eq = m.G1
	if eq != 0 {
		goto a0
	}
	aM = Z + 12
a1:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aE == 1) != 0 {
		goto a2
	}
	b0 = ab
a3:
	eu = m.G1
	if eu == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b5 = 1
	eE = m.G1
	if eE == b5 {
		n = W
		o = e
		p = h
		q = x
		r = b5
		goto a
	}
	aO = b4
	goto G
aO:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 16
	d6 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(X)))
	d8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aD = d7
	bM = d8
	bN = ea
	bO = d9
	goto aP
m:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = b3
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b1
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aG
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	b4 = 0
	goto l
aQ:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	aE = eh
	goto aR
aS:
	ej = m.G0
	bP = 16
	Y = ej - bP
	m.G0 = Y
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aD
	ek = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ek+bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = bR & 2147418113
	z = bQ
	A = bS
	bT = base.B2i32(bS == 858980353)
	aG = aF
	Z = Y
	bU = bR
	goto aT
aU:
	if bT != 0 {
		I = z
		J = A
		goto b
	}
	if A == 1145307137 {
		I = z
		J = A
		goto b
	}
	if bU&2 == 0 {
		goto a5
	}
	aa = z
	H = A
a6:
	if H == 858980353 {
		I = aa
		J = H
		goto b
	}
	aI = base.B2i32(H == 1145307137)
	if H == 1145307137 {
		I = aa
		J = aI
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	if aJ != 0 {
		ab = aJ
		bZ = aI
		goto aZ
	}
	I = aJ
	J = aI
b:
	aK = I
	aL = J
	goto aV
a5:
	bV = z
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(bV-4)))
	aH = em & -4
	bW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bW&2 == 0 {
		bV = aH
		goto a7
	}
	aa = aH
	H = bW & 2147418113
	goto a6
aW:
	bY = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, bY)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		b1 = aK
		b2 = aL
		b3 = bY
		goto m
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aM = bZ
	goto a1
a2:
	ac = 1
	aN = 0
	m.StepsLeft = b - 1
	es = Fn8776(m, aG, ab, ac, aM, aN, aN, aN, ac)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == ac {
		b1 = ab
		b2 = aM
		b3 = ac
		goto m
	}
	b0 = es
	goto a3
a4:
	m.G0 = Z + 16
	b4 = b0
	goto l
I:
	eH = *(*int32)(unsafe.Add(a, uint32(h)))
	K = eH
	goto J
K:
	m.StepsLeft = b - 1
	eJ = Fn8777(m, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		n = ae
		o = aP
		p = h
		q = K
		r = 2
		goto a
	}
	aQ = eJ
	goto L
M:
	k = 0
	eN = m.G1
	if eN == 2 {
		goto a8
	}
	aR = k
	aS = k
	b7 = k
	b8 = k
	b9 = k
a9:
	eX = m.G1
	if eX == 2 {
		goto ba
	}
	aT = k
bb:
	e4 = m.G1
	if e4 == 0 {
		goto bc
	}
	ce = k
	B = b7
	aW = b8
	aX = k
	aY = b9
	cf = k
bd:
	e7 = m.G1
	if e7 == 0 {
		goto be
	}
	a2 = B
bf:
	e9 = m.G1
	ci = 0
	if base.B2i32(e9 == ci)|base.B2i32(aT == ci) != 0 {
		goto bg
	}
bh:
	fb = m.G1
	if fb == 0 {
		goto bi
	}
	aj = a2
bj:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aT == 1) != 0 {
		goto bk
	}
	cl = aj
bl:
	ff = m.G1
	if ff == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fp = m.G1
	if fp == 1 {
		n = af
		o = ag
		p = h
		q = ah
		r = 3
		goto a
	}
	cp = co
	goto N
a8:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 20
	eR = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(L)))
	eT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aR = eS
	aS = eT
	b7 = eU
	b8 = eW
	b9 = eV
	goto a9
o:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = cn
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aR
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aW
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	co = 0
	goto n
ba:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aT = e3
	goto bb
bc:
	e5 = m.G0
	ca = 16
	aU = e5 - ca
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	e6 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(e6+ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = cc & 2147418113
	ce = base.B2i32(cd == 858980353)
	B = cb
	aW = aV
	aX = cd
	aY = aU
	cf = cc
	goto bd
be:
	if ce != 0 {
		N = B
		goto c
	}
	if aX == 1145307137 {
		N = B
		goto c
	}
	if cf&2 == 0 {
		goto bn
	}
	ai = B
	a0 = aX
bo:
	if a0 == 858980353 {
		N = ai
		goto c
	}
	if a0 == 1145307137 {
		N = ai
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	if a1 != 0 {
		aj = a1
		goto bj
	}
	N = a1
c:
	a2 = N
	goto bf
bn:
	cg = B
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cg-4)))
	aZ = e8 & -4
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ch&2 == 0 {
		cg = aZ
		goto bp
	}
	ai = aZ
	a0 = ch & 2147418113
	goto bo
bg:
	cj = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, cj)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		cm = a2
		cn = cj
		goto o
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ak = 0
	m.StepsLeft = b - 1
	fd = Fn8776(m, aW, aj, aR, aS, ak, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	ck = 1
	fe = m.G1
	if fe == ck {
		cm = aj
		cn = ck
		goto o
	}
	cl = fd
	goto bl
bm:
	m.G0 = aY + 16
	co = cl
	goto n
O:
	fr = *(*int32)(unsafe.Add(a, uint32(R+4)))
	al = fr
	goto P
Q:
	if al != 0 {
		cW = al
		bt = c
		bu = h
		bv = f
		goto am
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	cr = cq & 8192
	if cr != 0 {
		goto bq
	}
	ft = *(*int32)(unsafe.Add(a, uint32(u+12)))
	a4 = ft
br:
	fu = base.B2i32(a4 != 32)
	if a4 != 32 {
		cX = fu
		cY = c
		cZ = u
		c0 = f
		goto as
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	if cs != 0 {
		goto bs
	}
bt:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	if cr != 0 {
		goto bu
	}
	fz = *(*int32)(unsafe.Add(a, uint32(u+20)))
	cx = fz
bv:
	*(*int32)(unsafe.Add(a, uint32(cx+fy<<3))) = c
	an = base.B2i32(c == 0)
	ao = u
	goto R
bq:
	a4 = int32(uint32(cq)>>15) & 127
	goto br
bs:
	ct = c & 1
	if ct != 0 {
		am = 4
		goto f
	}
	a5 = 0
	if c == a5 {
		am = a5
		goto f
	}
	if c&2 != 0 {
		am = a5
		goto f
	}
	cu = 4
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if fv&31 == cu {
		goto bw
	}
	cv = 0
bx:
	am = cv
f:
	a6 = 0
	if c == a6 {
		a7 = a6
		goto p
	}
	if c&3 != 0 {
		a7 = a6
		goto p
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	if fw&31 == 4 {
		goto by
	}
	cw = 0
bz:
	a7 = cw
p:
	fx = cs & (a7 | (am | ct))
	*(*uint8)(unsafe.Add(a, uint32(d+13))) = uint8(fx)
	goto bt
bw:
	cv = cu
	goto bx
by:
	cw = 2
	goto bz
bu:
	cx = u + 12
	goto bv
S:
	if an != 0 {
		ba = an
		goto i
	}
	a8 = c & 3
	if a8 != 0 {
		ba = a8
		goto i
	}
	a9 = a8
	goto T
U:
	m.StepsLeft = b - 1
	Fn4467(m, ao, c)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		n = a9
		o = c
		p = ao
		q = f
		r = 4
		goto a
	}
	goto V
W:
	cy = 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d+cy))))
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if fE&32 != 0 {
		goto bA
	}
	fF = *(*int32)(unsafe.Add(a, uint32(P+20)))
	cA = fF
bB:
	*(*int32)(unsafe.Add(a, uint32(cA+cz<<3+4))) = f
	ap = base.B2i32(f == 0)
	aq = P
	ar = cz
	goto X
bA:
	cA = P + 12
	goto bB
Y:
	if ap != 0 {
		bd = ap
		goto j
	}
	bb = f & 3
	if bb != 0 {
		bd = bb
		goto j
	}
	bc = bb
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4467(m, aq, f)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		n = bc
		o = aq
		p = ar
		q = f
		r = 5
		goto a
	}
	goto ab
ac:
	cB = 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + cB
	be = d + cB
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	bf = fK + 1
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bf)
	as = base.B2i32(bf&255 != 16)
	at = be
	bg = bf
	goto ad
ae:
	if as != 0 {
		cV = as
		goto ak
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	au = fM
	goto af
ag:
	Q = 0
	fO = m.G1
	if fO == 2 {
		goto bC
	}
	v = R
	av = au
	cC = Q
	cD = Q
	bh = Q
	bi = Q
bD:
	fZ = m.G1
	if fZ == 2 {
		goto bE
	}
	bj = Q
bF:
	f6 = m.G1
	if f6 == 0 {
		goto bG
	}
	bk = cC
	D = cD
bH:
	f7 = m.G1
	cG = 0
	if base.B2i32(f7 == cG)|base.B2i32(bj == cG) != 0 {
		goto bI
	}
	l = av
bJ:
	ga = m.G1
	if ga == 0 {
		goto bK
	}
	bm = bk
	bn = bh
	bo = bi
bL:
	gc = m.G1
	if gc == 0 {
		goto bM
	}
	bp = l
	bq = bm
	br = bn
	bs = bo
bN:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(bj == 1) != 0 {
		goto bO
	}
bP:
	gi = m.G1
	if gi == 0 {
		goto bQ
	}
q:
	gj = m.G1
	if gj == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gu = m.G1
	if gu == 1 {
		n = au
		o = at
		p = ar
		q = bg
		r = 6
		goto a
	}
	cU = cT
	goto ah
bC:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 24
	fS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(C)))
	fU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = fT
	av = fY
	cC = fU
	cD = fV
	bh = fW
	bi = fX
	goto bD
s:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cS
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = v
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = cR
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 24
	cT = 0
	goto r
bE:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bj = f5
	goto bF
bG:
	cE = m.G0
	cF = cE - 16
	m.G0 = cF
	bk = cE
	D = cF
	goto bH
bI:
	m.StepsLeft = b - 1
	f8 = Fn6094(m, av, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		cO = av
		cP = bk
		cQ = bh
		cR = bi
		cS = 0
		goto s
	}
	l = f8
	goto bJ
bK:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	cH = bl & 8192
	if cH != 0 {
		goto bS
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cI = gb
bT:
	bm = base.B2i32(cI <= 0)
	bn = bl
	bo = cH
	goto bL
bS:
	cI = int32(uint32(bl)>>15) & 127
	goto bT
bM:
	if bm != 0 {
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if cJ&8192 != 0 {
		goto bU
	}
	gd = *(*int32)(unsafe.Add(a, uint32(v+12)))
	cK = gd
bV:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	if bo != 0 {
		goto bW
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l+20)))
	gf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cL = ge
	cM = gf
bX:
	bp = base.B2i32(v == l)
	bq = cK
	br = cM
	bs = cL
	goto bN
bU:
	cK = int32(uint32(cJ)>>15) & 127
	goto bV
bW:
	cL = l + 12
	cM = int32(uint32(bn)>>15) & 127
	goto bX
bO:
	m.StepsLeft = b - 1
	Fn3129(m, v, bq, 0, bs, br, bp)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gh = m.G1
	if gh == cN {
		cO = bp
		cP = bq
		cQ = br
		cR = bs
		cS = cN
		goto s
	}
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = D + 12
	goto q
bR:
	m.G0 = D + 16
	cT = v
	goto r
ai:
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(gw)
	goto aj
al:
	m.G0 = i + 16
	m.StepsLeft = b
	return 2
an:
	gz = *(*int32)(unsafe.Add(a, _consts[58]))
	aw = gz
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3993(m, aw, 16899787, 0)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		n = aw
		o = bt
		p = bu
		q = bv
		r = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	gE = *(*int32)(unsafe.Add(a, _consts[58]))
	bw = gE
	goto au
av:
	m.StepsLeft = b - 1
	Fn3993(m, bw, 16899787, 0)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		n = bw
		o = cY
		p = cZ
		q = c0
		r = 8
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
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
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	b9 = Fn7640(m, d, c)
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
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	cy = Fn5900(m, D, O)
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
	cD = Fn5901(m, v)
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
	Fn3479(m, au, O, 16850235)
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
	dc = Fn8649(m, T, aB, aC, aD, bi)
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
	ds = Fn3263(m, V, d, W)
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
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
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
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	dG = Fn7640(m, i, Z)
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
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	d5 = Fn5900(m, G, ac)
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
	ea = Fn5901(m, w)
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
	Fn3479(m, aQ, ac, 16850235)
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
	eK = Fn8649(m, ah, aX, aY, aZ, bB)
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
	e0 = Fn3263(m, a0, i, aj)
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
func Fn3751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, dd, de, df, dg, dh, y, di, dj, dk, dl, dm, dn, do, dp, bQ int32
	var h, l, z, i, bR, bS, bT, dq, dr, ds, dt, du, dv, dw, n, dx int32
	var dy, bU, bV, aN, dz, aO, bW, aP, bX, dA, ab, dB, aQ, dC, dD, bY int32
	var dE, aR, dF, bZ, dG, b0, b1, O, P, A, G, dH, dI, b2, aS, dJ int32
	var dK, dL, dM, dN, ac, dO, dP, dQ, dR, E, ad, b3, aT, dS, dT, dU int32
	var dV, dW, dX, dY, aU, dZ, d0, ae, d1, b4, d2, d3, o, d4, aV, d5 int32
	var d6, b5, d7, d8, b6, d9, b7, b8, b9, ea, eb, ec, ed, ee, ef, af int32
	var eg, eh, ei, aW, ej, H, ek, ca, ag, el, I, em, en, eo, ep, eq int32
	var ah, er, es, et, eu, aX, cb, cc, cd, ev, ew, ex, ey, ez, eA, eB int32
	var aY, eC, eD, ce, ai, aZ, eE, cf, cg, ch, J, K, ci, a0, aj, cj int32
	var eF, ck, eG, a1, cl, ak, Q, a2, a3, R, S, a4, a5, eH, cm, cn int32
	var eI, eJ, al, co, eK, a6, eL, am, a7, eM, eN, cp, eO, cq, cr, cs int32
	var eP, eQ, eR, eS, eT, eU, an, eV, eW, eX, ct, cu, eY, a8, eZ, ao int32
	var a9, cv, e0, e1, T, e2, e3, e4, ba, e5, ap, aq, ar, e6, p, e7 int32
	var e8, e9, fa, fb, U, fc, fd, fe, ff, fg, bb, bc, cw, cx, cy, fh int32
	var fi, fj, fk, fl, fm, fn, bd, fo, fp, cz, be, bf, fq, cA, cB, cC int32
	var cD, L, bg, bh, bi, cE, fr, cF, fs, bj, cG, as, bk, bl, V, bm int32
	var ft, cH, cI, fu, fv, at, fw, au, fx, cJ, fy, cK, fz, cL, cM, fA int32
	var fB, fC, fD, fE, fF, W, fG, fH, fI, cN, fJ, cO, bn, c, k, fK int32
	var cP, cQ, bo, d, av, fL, fM, bp, q, fN, fO, fP, fQ, cR, aw, fR int32
	var cS, fS, X, fT, B, cT, fU, fV, cU, cV, fW, Y, fX, fY, bq, ax int32
	var ay, fZ, f0, f1, br, f2, cW, j, C, f3, f4, cX, cY, f5, f6, bs int32
	var az, f7, bt, f8, f9, ga, gb, gc, aA, gd, ge, gf, gg, Z, aB, bu int32
	var bv, gh, gi, gj, gk, gl, gm, gn, aC, gp, cZ, gq, gr, F, gs, aD int32
	var gt, c0, c1, bw, gu, gv, c2, gw, bx, gx, by, gy, gz, gA, bz, bA int32
	var bB, bC, gB, gC, gD, gE, gF, gG, aE, gH, gI, gJ, bD, gK, bE, gL int32
	var g, f, e, gM, aF, gN, gO, gP, gQ, gR, gS, aG, gT, gU, gV, gW int32
	var aH, bF, bG, bH, gX, gY, gZ, g0, g1, g2, g3, g4, c3, c4, g5, g6 int32
	var c5, g7, g8, g9, ha, hb, hc, hd, aI, he, hf, hg, c6, hh, aJ, hi int32
	var hj, aK, hk, hl, hm, c7, aL, N, aM, hn, bI, c8, c9, bJ, bK, bL int32
	var ho, da, db, dc, bM, bN, bO, bP, hp, hq, hr, r, s, t, u, v int32
	var w, x, hs, ht, hu, hv, hw, hx, D, hy, hz, hA int32
	aa = 0
	dd = m.G1
	if dd == 2 {
		goto w
	}
	bQ = l0
	h = l1
	l = l2
	z = l3
	i = l4
	bR = aa
	bS = aa
	bT = aa
x:
	dq = m.G1
	if dq == 2 {
		goto y
	}
	n = aa
z:
	dx = m.G1
	if dx == 0 {
		goto A
	}
	O = bQ
	P = bR
	A = bS
	G = bT
B:
	dH = m.G1
	if dH == 0 {
		goto C
	}
D:
	dI = m.G1
	b2 = 0
	if base.B2i32(dI == b2)|base.B2i32(n == b2) != 0 {
		goto E
	}
	H = P
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	ag = O
H:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(n == 1) != 0 {
		goto I
	}
	a8 = h
J:
	eZ = m.G1
	if eZ == 0 {
		bn = ag
		c = a8
		k = H
		goto k
	}
	ao = ag
	a9 = a8
	cv = H
K:
	e0 = m.G1
	if e0 == 0 {
		goto L
	}
	T = cv
M:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(n == 2) != 0 {
		goto N
	}
	ba = a9
O:
	e5 = m.G1
	if e5 == 0 {
		bn = ao
		c = ba
		k = T
		goto k
	}
	ap = ao
	aq = ba
	ar = T
l:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
	cO = aq
Q:
	bn = ap
	c = cO
	k = ar
k:
	fK = m.G1
	if fK == 0 {
		goto R
	}
	bo = bn
	d = l
	av = z
S:
	fL = m.G1
	if fL == 0 {
		goto T
	}
	bp = bo
	q = av
U:
	fN = m.G1
	if fN == 0 {
		goto V
	}
	aw = bp
W:
	fR = m.G1
	if fR == 0 {
		goto X
	}
	X = aw
Y:
	fT = m.G1
	if fT == 0 {
		goto Z
	}
	ax = X
	ay = i
aa:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(n == 4) != 0 {
		goto ab
	}
	br = c
ac:
	f2 = m.G1
	if f2 == 0 {
		aL = ax
		N = br
		aM = ay
		goto e
	}
	cW = ax
	j = br
	C = ay
ad:
	f3 = m.G1
	if f3 == 0 {
		goto ae
	}
	az = cW
af:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(n == 5) != 0 {
		goto ag
	}
	bE = j
ah:
	gL = m.G1
	if gL == 0 {
		aL = az
		N = bE
		aM = C
		goto e
	}
	g = az
	f = bE
	e = C
a:
	gM = m.G1
	if gM != 0 {
		goto ai
	}
	aF = A + 12
aj:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(n == 6) != 0 {
		goto ak
	}
	aJ = aF
al:
	hi = m.G1
	if hi == 0 {
		goto am
	}
	aK = f
an:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(n == 7) != 0 {
		goto ao
	}
	c7 = aK
ap:
	aL = aJ
	N = c7
	aM = e
e:
	hn = m.G1
	if hn == 0 {
		goto aq
	}
	bJ = aL
	bK = N
	bL = aM
m:
	ho = m.G1
	if ho == 0 {
		goto ar
	}
	da = bJ
	db = q
	dc = bL
as:
	bM = da
	bN = bK
	bO = db
	bP = dc
at:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(n == 8) != 0 {
		goto au
	}
n:
	hr = m.G1
	if hr == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 32
	dh = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	dj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(y)+24))
	do = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bQ = di
	h = dp
	l = dj
	z = dk
	i = dl
	bR = dm
	bS = dn
	bT = do
	goto x
b:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = x
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = G
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 32
	m.StepsLeft = b
	return 0
y:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	n = dw
	goto z
A:
	dy = m.G0
	bU = dy - 16
	m.G0 = bU
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if bV&2048 != 0 {
		goto aw
	}
	aN = 0
	dz = m.G0
	aO = dz - 16
	m.G0 = aO
	bW = *(*int32)(unsafe.Add(a, _consts[60]))
	if bW == aN {
		goto ax
	}
	ab = bW
ay:
	if ab != 0 {
		goto az
	}
aA:
	aQ = ab
o:
	m.StepsLeft = b - 1
	dC = Fn4448(m, aQ)
	a = m.M
	b = m.StepsLeft
	bY = dC
aB:
	m.StepsLeft = b - 1
	Fn4543(m, bY, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = aO + 16
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = dE
aC:
	dF = base.B2i32(aR&8192 == 0)
	if aR&8192 == 0 {
		goto aD
	}
	b0 = dF
	b1 = h + 12
aE:
	O = b0
	P = 2
	A = bU
	G = b1
	goto B
aw:
	aR = bV
	goto aC
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(ab+328)))
	bY = dD
	goto aB
ax:
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aP
	if aP == 0 {
		aQ = aN
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if bX == 0 {
		aQ = aN
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	ab = dA
	goto ay
az:
	dB = *(*int32)(unsafe.Add(a, _consts[61]))
	if dB == 0 {
		goto aF
	}
	goto aA
aD:
	bZ = h + 20
	dG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = bZ
	b1 = dG
	goto aE
C:
	switch l {
	case 0:
		ap = O
		aq = h
		ar = P
		goto l
	case 1:
		ao = O
		a9 = h
		cv = P
		goto K
	default:
	}
	goto D
E:
	aS = 0
	dJ = m.G1
	if dJ == 2 {
		goto aG
	}
	E = l
	ad = z
	b3 = aS
	aT = aS
aH:
	dS = m.G1
	if dS == 2 {
		goto aI
	}
	aU = aS
aJ:
	dZ = m.G1
	if dZ == 0 {
		goto aK
	}
	ae = b3
aL:
	d1 = m.G1
	b4 = 0
	if base.B2i32(d1 == b4)|base.B2i32(aU == b4) != 0 {
		goto aM
	}
	o = ae
aN:
	d4 = m.G1
	if d4 != 0 {
		goto aO
	}
	aV = base.B2i32(E <= 0)
aP:
	d5 = m.G1
	if d5 == 0 {
		goto aQ
	}
aR:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aU == 1) != 0 {
		goto aS
	}
aT:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
f:
	d9 = m.G1
	if d9 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ej = m.G1
	if ej == 1 {
		r = O
		s = h
		t = l
		u = z
		v = i
		w = P
		x = 0
		goto b
	}
	H = aW
	goto F
aG:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 16
	dN = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(ac)))
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	E = dO
	ad = dR
	b3 = dP
	aT = dQ
	goto aH
p:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = b9
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b8
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	aW = 0
	goto g
aI:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aU = dY
	goto aJ
aK:
	d0 = *(*int32)(unsafe.Add(a, _consts[41]))
	ae = d0
	goto aL
aM:
	m.StepsLeft = b - 1
	d2 = Fn3063(m, ae, E)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		b7 = ae
		b8 = aT
		b9 = 0
		goto p
	}
	o = d2
	goto aN
aO:
	aV = aT
	goto aP
aQ:
	if aV != 0 {
		goto f
	}
	if ad == 0 {
		goto f
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3067(m, o, 0, E, ad, o)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	d7 = m.G1
	if d7 == b5 {
		b7 = o
		b8 = aV
		b9 = b5
		goto p
	}
	goto aT
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b6&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(o+12))) = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b6&-4161537 | E<<15
	aW = o
	goto g
aV:
	aW = o
	goto g
G:
	ca = base.B2i32(l < 2)
	if l < 2 {
		ap = ca
		aq = h
		ar = H
		goto l
	}
	ag = ca
	goto H
I:
	I = 0
	em = m.G1
	if em == 2 {
		goto aW
	}
	aX = H
	cb = I
	cc = I
	cd = I
aX:
	ev = m.G1
	if ev == 2 {
		goto aY
	}
	aY = I
aZ:
	eC = m.G1
	if eC == 0 {
		goto a0
	}
	J = aX
	K = cb
	ci = I
	a0 = cc
	aj = cd
	cj = I
a1:
	eF = m.G1
	if eF == 0 {
		goto a2
	}
	a4 = J
	a5 = K
a3:
	eH = m.G1
	cm = 0
	if base.B2i32(eH == cm)|base.B2i32(aY == cm) != 0 {
		goto a4
	}
a5:
	eJ = m.G1
	if eJ == 0 {
		goto a6
	}
	al = a4
	co = a5
a7:
	eK = m.G1
	if eK != 0 {
		goto a8
	}
	a6 = aj + 12
a9:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aY == 1) != 0 {
		goto ba
	}
	cp = al
bb:
	eO = m.G1
	if eO == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cu = 1
	eY = m.G1
	if eY == cu {
		r = ag
		s = h
		t = l
		u = z
		v = i
		w = H
		x = cu
		goto b
	}
	a8 = ct
	goto J
aW:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 16
	eq = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ah)))
	es = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	et = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aX = er
	cb = es
	cc = eu
	cd = et
	goto aX
r:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = cs
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 16
	ct = 0
	goto q
aY:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aY = eB
	goto aZ
a0:
	eD = m.G0
	ce = 16
	ai = eD - ce
	m.G0 = ai
	aZ = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aX
	eE = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(eE+ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = cg & 2147418113
	J = cf
	K = ch
	ci = base.B2i32(ch == 858980353)
	a0 = aZ
	aj = ai
	cj = cg
	goto a1
a2:
	if ci != 0 {
		R = J
		S = K
		goto c
	}
	if K == 1145307137 {
		R = J
		S = K
		goto c
	}
	if cj&2 == 0 {
		goto bd
	}
	ak = J
	Q = K
be:
	if Q == 858980353 {
		R = ak
		S = Q
		goto c
	}
	a2 = base.B2i32(Q == 1145307137)
	if Q == 1145307137 {
		R = ak
		S = a2
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ak-4)))
	if a3 != 0 {
		al = a3
		co = a2
		goto a7
	}
	R = a3
	S = a2
c:
	a4 = R
	a5 = S
	goto a3
bd:
	ck = J
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ck-4)))
	a1 = eG & -4
	cl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cl&2 == 0 {
		ck = a1
		goto bf
	}
	ak = a1
	Q = cl & 2147418113
	goto be
a4:
	cn = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, cn)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		cq = a4
		cr = a5
		cs = cn
		goto r
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	a6 = co
	goto a9
ba:
	am = 1
	a7 = 0
	m.StepsLeft = b - 1
	eM = Fn8776(m, a0, al, am, a6, a7, a7, a7, am)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == am {
		cq = al
		cr = a6
		cs = am
		goto r
	}
	cp = eM
	goto bb
bc:
	m.G0 = aj + 16
	ct = cp
	goto q
L:
	e1 = *(*int32)(unsafe.Add(a, uint32(z)))
	T = e1
	goto M
N:
	m.StepsLeft = b - 1
	e3 = Fn8777(m, T)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		r = ao
		s = a9
		t = l
		u = z
		v = i
		w = T
		x = 2
		goto b
	}
	ba = e3
	goto O
P:
	p = 0
	e7 = m.G1
	if e7 == 2 {
		goto bg
	}
	bb = p
	bc = p
	cw = p
	cx = p
	cy = p
bh:
	fh = m.G1
	if fh == 2 {
		goto bi
	}
	bd = p
bj:
	fo = m.G1
	if fo == 0 {
		goto bk
	}
	cD = p
	L = cw
	bg = cx
	bh = p
	bi = cy
	cE = p
bl:
	fr = m.G1
	if fr == 0 {
		goto bm
	}
	bm = L
bn:
	ft = m.G1
	cH = 0
	if base.B2i32(ft == cH)|base.B2i32(bd == cH) != 0 {
		goto bo
	}
bp:
	fv = m.G1
	if fv == 0 {
		goto bq
	}
	at = bm
br:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(bd == 1) != 0 {
		goto bs
	}
	cK = at
bt:
	fz = m.G1
	if fz == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fJ = m.G1
	if fJ == 1 {
		r = ap
		s = aq
		t = l
		u = z
		v = i
		w = ar
		x = 3
		goto b
	}
	cO = cN
	goto Q
bg:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 20
	fb = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(U)))
	fd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bb = fc
	bc = fd
	cw = fe
	cx = fg
	cy = ff
	goto bh
t:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cM
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bg
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 20
	cN = 0
	goto s
bi:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bd = fn
	goto bj
bk:
	fp = m.G0
	cz = 16
	be = fp - cz
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = bf
	fq = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(fq+cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = cB & 2147418113
	cD = base.B2i32(cC == 858980353)
	L = cA
	bg = bf
	bh = cC
	bi = be
	cE = cB
	goto bl
bm:
	if cD != 0 {
		V = L
		goto d
	}
	if bh == 1145307137 {
		V = L
		goto d
	}
	if cE&2 == 0 {
		goto bv
	}
	as = L
	bk = bh
bw:
	if bk == 858980353 {
		V = as
		goto d
	}
	if bk == 1145307137 {
		V = as
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(as-4)))
	if bl != 0 {
		at = bl
		goto br
	}
	V = bl
d:
	bm = V
	goto bn
bv:
	cF = L
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cF-4)))
	bj = fs & -4
	cG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cG&2 == 0 {
		cF = bj
		goto bx
	}
	as = bj
	bk = cG & 2147418113
	goto bw
bo:
	cI = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, cI)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		cL = bm
		cM = cI
		goto t
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	au = 0
	m.StepsLeft = b - 1
	fx = Fn8776(m, bg, at, bb, bc, au, au, au, au)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	fy = m.G1
	if fy == cJ {
		cL = at
		cM = cJ
		goto t
	}
	cK = fx
	goto bt
bu:
	m.G0 = bi + 16
	cN = cK
	goto s
R:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	cP = G + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bo = base.B2i32(cQ != 10)
	d = cQ
	av = cP
	goto S
T:
	if bo != 0 {
		*(*int32)(unsafe.Add(a, uint32(av))) = 10
		fM = *(*int32)(unsafe.Add(a, uint32(G+20)))
		bp = base.B2i32(d&1 == 0)
		q = fM
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G+20))) = k
	*(*int32)(unsafe.Add(a, uint32(av))) = c
	goto n
V:
	if bp != 0 {
		goto h
	}
	if c&1 == 0 {
		goto h
	}
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if fO&1 != 0 {
		goto h
	}
	fP = base.B2i32(c < d)
	if c < d {
		bJ = fP
		bK = c
		bL = i
		goto m
	}
	fQ = base.B2i32(d < c)
	if d < c {
		goto by
	}
	cR = 0
bz:
	aL = fQ
	N = cR
	aM = i
	goto e
h:
	aw = base.B2i32(d == 0)
	goto W
by:
	cR = -1
	goto bz
X:
	if aw != 0 {
		g = aw
		f = c
		e = i
		goto a
	}
	cS = d & 3
	if cS != 0 {
		g = cS
		f = c
		e = i
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)))
	X = fS&31 - 4
	goto Y
Z:
	switch X {
	case 0:
		cW = X
		j = c
		C = i
		goto ad
	case 1:
	default:
		g = X
		f = c
		e = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cT = *(*int32)(unsafe.Add(a, _consts[5]))
	fU = base.B2i32(B != cT)
	if B != cT {
		g = B
		f = c
		e = fU
		goto a
	}
	fV = base.B2i32(c == 0)
	if c == 0 {
		g = B
		f = c
		e = fV
		goto a
	}
	cU = c & 3
	if cU != 0 {
		g = B
		f = c
		e = cU
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	fW = base.B2i32(cV&31 != 5)
	if cV&31 != 5 {
		g = B
		f = c
		e = fW
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fX = base.B2i32(Y != B)
	if Y != B {
		g = fX
		f = c
		e = Y
		goto a
	}
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	bq = fY & 4
	if bq != 0 {
		g = bq
		f = c
		e = Y
		goto a
	}
	ax = bq
	ay = Y
	goto aa
ab:
	m.StepsLeft = b - 1
	f0 = Fn7640(m, d, c)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		r = ax
		s = c
		t = d
		u = q
		v = ay
		w = k
		x = 4
		goto b
	}
	br = f0
	goto ac
ae:
	f4 = base.B2i32(j == 0)
	if j == 0 {
		g = f4
		f = j
		e = C
		goto a
	}
	cX = j & 3
	if cX != 0 {
		g = cX
		f = j
		e = C
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	f5 = base.B2i32(cY&31 != 4)
	if cY&31 != 4 {
		g = f5
		f = j
		e = C
		goto a
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	bs = f6 & 2
	if bs != 0 {
		g = bs
		f = j
		e = C
		goto a
	}
	az = bs
	goto af
ag:
	bt = 0
	f8 = m.G1
	if f8 == 2 {
		goto bA
	}
	Z = d
	aB = j
	bu = bt
	bv = bt
bB:
	gh = m.G1
	if gh == 2 {
		goto bC
	}
	aC = bt
bD:
	gp = m.G1
	cZ = 0
	if base.B2i32(gp == cZ)|base.B2i32(aC == cZ) != 0 {
		goto bE
	}
	F = bu
bF:
	gs = m.G1
	if gs != 0 {
		goto bG
	}
	aD = base.B2i32(F == 2)
bH:
	gt = m.G1
	if gt == 0 {
		goto bI
	}
	bw = Z
bJ:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(aC == 1) != 0 {
		goto bK
	}
	bx = bw
bL:
	gx = m.G1
	if gx == 0 {
		goto bM
	}
	by = bx
bN:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(aC == 2) != 0 {
		goto bO
	}
bP:
	gA = m.G1
	if gA == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gK = m.G1
	if gK == 1 {
		r = az
		s = j
		t = d
		u = q
		v = C
		w = k
		x = 5
		goto b
	}
	bE = bD
	goto ah
bA:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 16
	gc = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(aA)))
	ge = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Z = gd
	aB = gg
	bu = ge
	bv = gf
	goto bB
j:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = bC
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bB
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 16
	bD = 0
	goto i
bC:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	aC = gn
	goto bD
bE:
	m.StepsLeft = b - 1
	gq = Fn5900(m, Z, aB)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		bz = Z
		bA = bu
		bB = bv
		bC = 0
		goto j
	}
	F = gq
	goto bF
bG:
	aD = bv
	goto bH
bI:
	if aD != 0 {
		by = Z
		goto bN
	}
	c0 = 0
	c1 = base.B2i32(F&1 == c0)
	if c1 != c0 {
		bw = c1
		goto bJ
	}
	bD = F >> 1
	goto i
bK:
	m.StepsLeft = b - 1
	gv = Fn5901(m, F)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	gw = m.G1
	if gw == c2 {
		bz = bw
		bA = F
		bB = aD
		bC = c2
		goto j
	}
	bx = gv
	goto bL
bM:
	bD = bx
	goto i
bO:
	m.StepsLeft = b - 1
	Fn3479(m, by, aB, 16850235)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		bz = by
		bA = F
		bB = aD
		bC = 2
		goto j
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aF = g
	goto aj
ak:
	gO = m.G1
	if gO == 2 {
		goto bR
	}
	aH = d
	bF = 135
	bG = 1
	bH = aF
bS:
	gX = m.G1
	gY = m.G1
	if gY == 2 {
		goto bT
	}
	c3 = 0
bU:
	if base.B2i32(gX == 0)|base.B2i32(c3 == 0) != 0 {
		goto bV
	}
	c5 = aH
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hh = m.G1
	if hh == 1 {
		r = aF
		s = f
		t = d
		u = q
		v = e
		w = k
		x = 6
		goto b
	}
	aJ = c6
	goto al
bR:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 16
	gS = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(aG)))
	gU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = gT
	bF = gU
	bG = gV
	bH = gW
	goto bS
bY:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bH
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 16
	c6 = 0
	goto u
bT:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	c3 = g4
	goto bU
bV:
	c4 = 1
	m.StepsLeft = b - 1
	g5 = Fn8649(m, aH, bF, bG, bH, c4)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == c4 {
		goto bY
	}
	c5 = g5
	goto bW
bX:
	c6 = c5
	goto u
am:
	hj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aK = hj
	goto an
ao:
	m.StepsLeft = b - 1
	hl = Fn3263(m, aJ, d, aK)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		r = aJ
		s = aK
		t = d
		u = q
		v = e
		w = k
		x = 7
		goto b
	}
	c7 = hl
	goto ap
aq:
	if N == 0 {
		c8 = d
		c9 = q
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if N < 0 {
		c8 = bI
		c9 = k
		goto v
	}
	bJ = bI
	bK = bI
	bL = k
	goto m
v:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d
	bM = c8
	bN = d
	bO = q
	bP = c9
	goto at
ar:
	da = d
	db = k
	dc = q
	goto as
au:
	m.StepsLeft = b - 1
	Fn3752(m, bN, bM, bO, bP, G)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		r = bM
		s = bN
		t = d
		u = bO
		v = bP
		w = k
		x = 8
		goto b
	}
	goto n
av:
	m.G0 = A + 16
	m.StepsLeft = b
	return 2
}
func Fn3836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ax, ay, az, aA, aB, f, aC, aD, aE, aF, aG, s, n, R, S int32
	var T, aH, aI, aJ, aK, aL, aM, aN, t, aO, aP, u, v, aQ, w, U int32
	var aR, aS, V, aT, W, x, X, y, z, aU, aV, o, aW, Y, Z, aX int32
	var aY, A, aZ, a0, a1, a2, a3, a4, g, a5, a6, a7, a8, a9, p, aa int32
	var B, C, D, ba, bb, bc, bd, be, bf, bg, ab, bh, bi, E, bj, ac int32
	var bk, bl, bm, bn, bo, d, bp, bq, br, bs, bt, bu, bv, bw, ad, ae int32
	var af, F, G, H, I, J, bx, by, bz, bA, bB, bC, bD, ag, bE, bF int32
	var ah, h, q, bG, i, ai, K, aj, bH, L, ak, al, N, bI, j, bJ int32
	var am, an, bK, bL, r, O, P, Q, bM, ao, bN, bO, ap, bP, bQ, bR int32
	var bS, bT, bU, bV, e, bW, bX, bY, aq, bZ, ar, b0, b1, b2, b3, b4 int32
	var b5, b6, k, b7, b8, b9, as, at, ca, au, cb, av, aw, cc, cd, ce int32
	var cf, cg, ch, l, ci, cj, ck int32
	c = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	s = l0
	n = l1
	R = l2
	S = c
	T = c
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	t = c
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	x = R
	X = c
	y = S
	z = T
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	o = s
l:
	aW = m.G1
	Y = 0
	if base.B2i32(aW == Y)|base.B2i32(t == Y) != 0 {
		goto m
	}
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	A = o
p:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(t == 1) != 0 {
		goto q
	}
	au = n
r:
	cb = m.G1
	if cb == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = aC
	n = aD
	R = aE
	S = aG
	T = aF
	goto f
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aw
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = y
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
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
	t = aN
	goto h
i:
	aP = m.G0
	u = 16
	v = aP - u
	m.G0 = v
	aQ = m.G0
	w = aQ - u
	m.G0 = w
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = U
	aR = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	aS = Fn8587(m, aR)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + u
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = V
	aT = *(*int32)(unsafe.Add(a, uint32(V+28)))
	W = *(*int32)(unsafe.Add(a, uint32(aT+244)))
	x = v
	X = base.B2i32(W != 2)
	y = W
	z = aS
	goto j
k:
	if X != 0 {
		A = s
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, _consts[58]))
	o = aV
	goto l
m:
	Z = 0
	m.StepsLeft = b - 1
	Fn3993(m, o, 16986297, Z)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		av = o
		aw = Z
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a0 = m.G1
	if a0 == 2 {
		goto t
	}
	p = y
	aa = c
	B = A
	C = n
	D = z
u:
	ba = m.G1
	if ba == 2 {
		goto v
	}
	ab = 0
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	E = aa
y:
	bj = m.G1
	ac = 0
	if base.B2i32(bj == ac)|base.B2i32(ab == ac) != 0 {
		goto z
	}
	ar = p
A:
	b0 = m.G1
	if b0 == 0 {
		as = ar
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 1
	ca = m.G1
	if ca == at {
		av = A
		aw = at
		goto b
	}
	au = as
	goto r
t:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = a5
	aa = a9
	B = a6
	C = a7
	D = a8
	goto u
B:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	as = 0
	goto c
v:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ab = bg
	goto w
x:
	bi = *(*int32)(unsafe.Add(a, _consts[62]))
	E = bi
	goto y
z:
	bk = m.G1
	if bk == 2 {
		goto C
	}
	ad = 0
	ae = c
	af = c
	F = D
	G = p
	H = E
	I = B
	J = C
D:
	bx = m.G1
	if bx == 2 {
		goto E
	}
	ag = c
F:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	r = ad
	O = ae
	P = af
	Q = F
H:
	bM = m.G1
	ao = 0
	if base.B2i32(bM == ao)|base.B2i32(ag == ao) != 0 {
		goto I
	}
	ap = r
J:
	bP = m.G1
	if bP == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bZ = m.G1
	if bZ == 1 {
		goto B
	}
	ar = aq
	goto A
C:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 32
	bo = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = bu
	ae = bw
	af = bv
	F = bt
	G = bp
	H = bq
	I = br
	J = bs
	goto D
L:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 32
	aq = 0
	goto d
E:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ag = bD
	goto F
G:
	bF = m.G0
	ah = 16
	h = bF - ah
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	bG = *(*int32)(unsafe.Add(a, uint32(q+8)))
	i = *(*int32)(unsafe.Add(a, uint32(bG+ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	K = ai & 2147418113
	if K == 858980353 {
		j = 0
		goto a
	}
	if K == 1145307137 {
		j = 0
		goto a
	}
	if ai&2 == 0 {
		goto M
	}
	al = i
	N = K
N:
	if N == 858980353 {
		j = 0
		goto a
	}
	if N == 1145307137 {
		j = 0
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(al-4)))
	j = bI
a:
	*(*int32)(unsafe.Add(a, uint32(q+80))) = j
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ | 2048
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	if F != 0 {
		goto O
	}
	am = 0
P:
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(an+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	r = an
	O = am
	P = h
	Q = bL
	goto H
M:
	aj = i
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aj-4)))
	L = bH & -4
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if ak&2 == 0 {
		aj = L
		goto Q
	}
	al = L
	N = ak & 2147418113
	goto N
O:
	am = 3
	goto P
I:
	m.StepsLeft = b - 1
	bN = Fn8768(m, r, G, H, I, J, O, Q)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto L
	}
	ap = bN
	goto J
K:
	m.G0 = P + 16
	aq = ap
	goto d
s:
	m.G0 = x + 16
	m.StepsLeft = b
	return au
}
func Fn4116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ds, dt, du, dv, dw, c, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, aE, k, J, ah, K, bP, bQ, bR int32
	var aF, bS, bT, bU, bV, bW, bX, bY, bZ, dO, dP, dQ, dR, dS, dT, dU int32
	var h, dV, dW, b0, g, aG, dX, b1, dY, f, dZ, aH, b2, d0, b3, b4 int32
	var aI, aJ, b5, b6, b7, b8, aK, d1, b9, ca, cb, aL, aM, aN, cc, cd int32
	var ce, y, cf, L, aO, ai, aP, aQ, aR, aS, cg, N, O, P, Q, d2 int32
	var aj, d3, z, d4, ch, ak, d5, d6, d7, d8, d9, R, ea, eb, ec, ed int32
	var ee, aT, al, ci, aU, cj, ef, eg, eh, ei, ej, ek, el, aV, em, ck int32
	var aW, aX, aY, en, cl, eo, ep, D, eq, cm, er, es, cn, aZ, et, co int32
	var eu, ev, cp, cq, cr, ew, ex, ey, ez, eA, eB, S, eC, eD, eE, cs int32
	var eF, E, eG, ct, eH, T, eI, eJ, eK, eL, eM, U, eN, eO, eP, eQ int32
	var eR, l, a0, cu, a1, a2, eS, eT, eU, eV, eW, eX, eY, am, eZ, e0 int32
	var a3, A, e1, cv, e2, e3, an, e4, cw, a4, ao, e5, e6, cx, e7, cy int32
	var e8, e9, fa, cz, fb, ap, aq, V, fc, a5, fd, fe, a6, ff, a7, a8 int32
	var cA, fg, fh, a9, ba, fi, cB, fj, fk, fl, bb, bc, bd, be, bf, fm int32
	var fn, fo, fp, fq, fr, W, fs, ft, fu, cC, fv, fw, fx, fy, fz, cD int32
	var cE, fA, fB, cF, cG, cH, i, fC, cI, cJ, fD, cK, fE, cL, cM, n int32
	var ar, o, F, fF, cN, cO, cP, bg, fG, cQ, fH, fI, fJ, fK, fL, bh int32
	var fM, fN, fO, as, bi, cR, fP, fQ, fR, fS, fT, fU, fV, cS, fW, fX int32
	var bj, fY, cT, cU, fZ, f0, cV, f1, f2, f3, f4, f5, f6, f7, bk, f8 int32
	var f9, ga, cW, gb, j, gc, p, gd, at, ge, cX, gf, gg, gh, gi, gj int32
	var au, gk, gl, gm, gn, bl, bm, X, cY, gp, gq, gr, gs, gt, gu, gv int32
	var cZ, gw, gx, bn, bo, gy, c0, gz, gA, c1, gB, gC, gD, gE, gF, gG int32
	var gH, av, gI, gJ, gK, c2, gL, c3, G, gM, gN, c4, gO, gP, gQ, gR int32
	var gS, aw, gT, gU, gV, gW, bp, bq, Y, c5, gX, gY, gZ, g0, g1, g2 int32
	var g3, c6, g4, g5, br, bs, g6, c7, g7, g8, c8, g9, ha, hb, hc, hd int32
	var he, hf, ax, hg, hh, hi, c9, hj, Z, hk, da, hl, aa, hm, hn, ho int32
	var hp, hq, ab, hr, hs, ht, hu, hv, q, bt, db, bu, bv, hw, hx, hy int32
	var hz, hA, hB, hC, ay, hD, hE, bw, B, hF, dc, hG, hH, az, hI, dd int32
	var bx, aA, hJ, hK, de, hL, df, hM, hN, hO, dg, hP, aB, aC, ac, hQ int32
	var by, hR, hS, bz, hT, bA, bB, dh, hU, hV, bC, bD, hW, di, hX, hY int32
	var hZ, bE, bF, bG, bH, bI, h0, h1, h2, h3, h4, h5, ad, h6, h7, h8 int32
	var h9, ia, ib, ic, id, ae, af, ag, ie, bJ, ig, ih, r, s, t, u int32
	var v, w, ii, ij, ik, il, im, in, d, io, ip, iq int32
	var x, dj, dk, H, bK, bL, dl, dm, dn, bM, bN, I, do, dp, aD float64
	var C, dq, dr, bO int64
	_, _, _ = fj, hX, ic
	e = 0
	ds = m.G1
	if ds == 2 {
		goto r
	}
	aE = l0
	k = l1
	J = l2
	ah = l3
	K = l4
	bP = e
	bQ = e
	bR = e
	aF = e
	bS = e
	bT = e
	bU = e
	bV = e
	bW = e
	bX = e
	bY = e
	bZ = e
s:
	dO = m.G1
	if dO == 2 {
		goto t
	}
	h = e
u:
	dV = m.G1
	if dV == 0 {
		goto v
	}
	g = bR
	aG = bS
w:
	dX = m.G1
	if dX == 0 {
		goto x
	}
	cc = aE
	cd = K
	ce = bP
	y = bQ
	cf = aF
	L = aG
	aO = bT
	ai = bV
	aP = bW
	aQ = bX
	aR = bY
	aS = bZ
y:
	cg = cc
	N = cd
	O = ce
	P = cf
	Q = bU
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 != 0 {
		goto A
	}
	aj = base.B2i32(N != aP)
B:
	d3 = m.G1
	if d3 == 0 {
		goto C
	}
	z = aj
D:
	d4 = m.G1
	ch = 0
	if base.B2i32(d4 == ch)|base.B2i32(h == ch) != 0 {
		goto E
	}
	E = N
F:
	eG = m.G1
	ct = 0
	if ai&base.B2i32(eG == ct) == ct {
		goto G
	}
H:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	cD = z
J:
	cE = cD
K:
	fA = m.G1
	if fA == 0 {
		goto L
	}
	cF = cE
	cG = E
M:
	cH = cF
	i = cG
N:
	fC = m.G1
	if fC == 0 {
		goto O
	}
	n = cH
	ar = O
	o = P
	F = Q
P:
	fF = m.G1
	if fF == 0 {
		goto Q
	}
	bg = ar
R:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
	j = bg
T:
	gc = m.G1
	if gc != 0 {
		goto U
	}
	p = base.B2i32(ah == 0)
V:
	gd = m.G1
	if gd == 0 {
		goto W
	}
	at = o
X:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(h == 4) != 0 {
		goto Y
	}
	c3 = at
Z:
	G = c3
aa:
	gM = m.G1
	if gM == 0 {
		goto ab
	}
ac:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(h == 5) != 0 {
		goto ad
	}
	Z = n
ae:
	hk = m.G1
	da = 0
	if ai&base.B2i32(hk == da) == da {
		goto af
	}
ag:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
ai:
	ae = j
	af = G
	ag = p
b:
	ie = m.G1
	if ie == 0 {
		goto aj
	}
c:
	ih = m.G1
	if ih == 0 {
		goto ak
	}
al:
	m.StepsLeft = b
	return
r:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 68
	dw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = dx
	k = dN
	J = dy
	ah = dz
	K = dA
	bP = dB
	bQ = dC
	bR = dD
	aF = dE
	bS = dF
	bT = dG
	bU = dH
	bV = dI
	bW = dJ
	bX = dK
	bY = dL
	bZ = dM
	goto s
a:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = w
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aS
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 68
	m.StepsLeft = b
	return
t:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	h = dU
	goto u
v:
	dW = m.G0
	b0 = dW - 48
	m.G0 = b0
	g = b0
	aG = base.B2i32(k == 2)
	goto w
x:
	if aG != 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b1&8192 != 0 {
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(k+12)))
	f = dY
an:
	dZ = base.B2i32(f < 2)
	if dZ == 0 {
		goto ao
	}
	b7 = aF
	b8 = -2147483648
ap:
	if f < 2 {
		goto c
	}
	aK = K + 1
	d1 = *(*int32)(unsafe.Add(a, _consts[63]))
	b9 = base.B2i32(d1 == aE) & base.B2i32(18 < f)
	if b9 != 0 {
		goto aq
	}
	ca = -1
ar:
	cb = base.B2i32(K+2 < f) & base.B2i32(0 <= K)
	if cb != 0 {
		goto as
	}
	aL = ca
at:
	if b9 != 0 {
		goto au
	}
	aM = 0
av:
	if cb != 0 {
		goto aw
	}
	aN = aM
ax:
	cc = aM
	cd = 1
	ce = aK
	y = f
	cf = b7
	L = aL + aN
	aO = b8
	ai = base.B2i32(J != 2)
	aP = aL
	aQ = aN
	aR = k + 12
	aS = k + 20
	goto y
am:
	f = int32(uint32(b1)>>15) & 127
	goto an
ao:
	aH = f - 1
	b2 = 1000000000
	d0 = base.I32_div_u_s(aH, b2)
	if uint32(b2) < uint32(f) {
		goto ay
	}
	b3 = aH
az:
	x = base.F64_convert_i32_u(b3)
	C = base.I64_reinterpret_f64(x)
	if C <= 4503599627370495 {
		goto aA
	}
	if 9218868437227405311 < uint64(C) {
		dp = x
		goto j
	}
	b4 = -1023
	dq = int64(uint64(C) >> 32)
	if dq != 1072693248 {
		goto aB
	}
	if base.I32_wrap_i64(C) != 0 {
		bO = C
		aI = b4
		aJ = 1072693248
		goto d
	}
	aD = float64(0)
e:
	if uint32(f) < 1000000000 {
		goto aC
	}
	b6 = 10
aD:
	b7 = aH
	b8 = base.I32_trunc_sat_f64_s(aD) + b6
	goto ap
ay:
	b3 = d0
	goto az
j:
	aD = dp
	goto e
d:
	b5 = aJ + 614242
	dj = base.F64_convert_i32_s(int32(uint32(b5)>>20) + aI)
	dk = base.F64_mul(dj, float64(0.30102999566361177))
	H = base.F64_add(base.F64_reinterpret_i64(bO&4294967295|base.I64_extend_i32_u(b5&1048575+1072079006)<<32), float64(-1))
	bK = base.F64_mul(H, base.F64_mul(H, float64(0.5)))
	bL = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(H, bK)) & -4294967296)
	dl = float64(0.4342944818781689)
	dm = base.F64_mul(bL, dl)
	dn = base.F64_add(dk, dm)
	bM = base.F64_div(H, base.F64_add(H, float64(2)))
	bN = base.F64_mul(bM, bM)
	I = base.F64_mul(bN, bN)
	do = base.F64_add(base.F64_mul(bM, base.F64_add(bK, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(bN, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(H, bL), bK))
	dp = base.F64_add(dn, base.F64_add(base.F64_add(dm, base.F64_sub(dk, dn)), base.F64_add(base.F64_mul(do, dl), base.F64_add(base.F64_mul(dj, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(do, bL), float64(2.5082946711645275e-11))))))
	goto j
aE:
	dr = base.I64_reinterpret_f64(base.F64_mul(x, float64(1.8014398509481984e+16)))
	bO = dr
	aI = -1077
	aJ = base.I32_wrap_i64(int64(uint64(dr) >> 32))
	goto d
aA:
	if base.F64_eq(x, float64(0)) != 0 {
		goto aF
	}
	if 0 <= C {
		goto aE
	}
	aD = base.F64_div(base.F64_sub(x, x), float64(0))
	goto e
aF:
	aD = base.F64_div(float64(-1), base.F64_mul(x, x))
	goto e
aB:
	bO = C
	aI = b4
	aJ = base.I32_wrap_i64(dq)
	goto d
aC:
	b6 = 1
	goto aD
aq:
	ca = 9
	goto ar
as:
	aL = aK
	goto at
au:
	aM = f - 13
	goto av
aw:
	aN = f - aK
	goto ax
A:
	aj = cg
	goto B
C:
	if aj != 0 {
		cH = aj
		i = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aQ
	z = g + 32
	goto D
E:
	ak = 0
	d5 = m.G1
	if d5 == 2 {
		goto aG
	}
	aT = 17009831
	al = z
	ci = ak
	aU = ak
	cj = ak
aH:
	ef = m.G1
	if ef == 2 {
		goto aI
	}
	aV = ak
aJ:
	em = m.G1
	if em == 0 {
		goto aK
	}
	aX = ci
	aY = cj
aL:
	en = m.G1
	cl = 0
	if base.B2i32(en == cl)|base.B2i32(aV == cl) != 0 {
		goto aM
	}
	D = aX
aN:
	eq = m.G1
	if eq == 0 {
		goto aO
	}
	aZ = aU
aP:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aV == 1) != 0 {
		goto aQ
	}
aR:
	ev = m.G1
	if ev == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eF = m.G1
	if eF == 1 {
		r = z
		s = N
		t = O
		u = P
		v = Q
		w = 0
		goto a
	}
	E = cs
	goto F
aG:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(R)))
	eb = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aT = ea
	al = ee
	ci = eb
	aU = ec
	cj = ed
	goto aH
l:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cr
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aT
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aY
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 20
	cs = 0
	goto k
aI:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aV = el
	goto aJ
aK:
	ck = m.G0
	aW = ck - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = al
	aX = ck
	aY = aW
	goto aL
aM:
	m.StepsLeft = b - 1
	eo = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		cp = aX
		cq = aU
		cr = 0
		goto l
	}
	D = eo
	goto aN
aO:
	cm = D + 16
	er = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if er&32 != 0 {
		goto aT
	}
	cn = cm
aU:
	aZ = cn
	goto aP
aT:
	es = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = es
	goto aU
aQ:
	m.StepsLeft = b - 1
	Fn7445(m, D, aZ, aT, al)
	a = m.M
	b = m.StepsLeft
	co = 1
	eu = m.G1
	if eu == co {
		cp = D
		cq = aZ
		cr = co
		goto l
	}
	goto aR
aS:
	m.G0 = aY + 16
	cs = D
	goto k
G:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 1) != 0 {
		goto aV
	}
aW:
	fw = m.G1
	if fw == 0 {
		cE = z
		goto K
	}
	goto H
aV:
	T = 0
	eI = m.G1
	if eI == 2 {
		goto aX
	}
	l = E
	a0 = T
	cu = T
	a1 = T
	a2 = T
aY:
	eS = m.G1
	if eS == 2 {
		goto aZ
	}
	am = T
a0:
	eZ = m.G1
	if eZ == 0 {
		goto a1
	}
	A = cu
a2:
	e1 = m.G1
	cv = 0
	if base.B2i32(e1 == cv)|base.B2i32(am == cv) != 0 {
		goto a3
	}
	an = a0
a4:
	e4 = m.G1
	if e4 == 0 {
		goto a5
	}
	a4 = a1
	ao = a2
a6:
	e5 = m.G1
	if e5 == 0 {
		goto a7
	}
	ap = l
	aq = an
	V = a4
a8:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(am == 1) != 0 {
		goto a9
	}
	a6 = ap
ba:
	ff = m.G1
	if ff == 0 {
		goto bb
	}
	a7 = a6
	a8 = aq
	cA = V
bc:
	fg = m.G1
	if fg == 0 {
		goto bd
	}
	a9 = a7
	ba = cA
be:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(am == 2) != 0 {
		goto bf
	}
f:
	fl = m.G1
	if fl == 0 {
		goto bg
	}
m:
	cC = 1
	fv = m.G1
	if fv == cC {
		r = z
		s = E
		t = O
		u = P
		v = Q
		w = cC
		goto a
	}
	goto aW
aX:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 20
	eM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(U)))
	eO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	l = eN
	a0 = eR
	cu = eO
	a1 = eP
	a2 = eQ
	goto aY
g:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = bf
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = be
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	goto m
aZ:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	am = eY
	goto a0
a1:
	e0 = m.G0
	a3 = e0 - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = l
	A = a3
	goto a2
a3:
	m.StepsLeft = b - 1
	e2 = Fn6648(m)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bb = l
		bc = a0
		bd = a1
		be = a2
		bf = 0
		goto g
	}
	an = e2
	goto a4
a5:
	cw = *(*int32)(unsafe.Add(a, _consts[64]))
	a4 = cw
	ao = base.B2i32(an == cw)
	goto a6
a7:
	if ao == 0 {
		goto bh
	}
bi:
	cy = l + 16
	e8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if e9&32 != 0 {
		goto bj
	}
	cz = cy
bk:
	fb = *(*int32)(unsafe.Add(a, _consts[65]))
	ap = fb
	aq = cz
	V = e8
	goto a8
bh:
	e6 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(e6+8)))
	e7 = base.B2i32(0 <= cx)
	if 0 <= cx {
		a7 = l
		a8 = an
		cA = e7
		goto bc
	}
	goto bi
bj:
	fa = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = fa
	goto bk
a9:
	a5 = 1
	m.StepsLeft = b - 1
	fd = Fn9814(m, aq, a5, V, ap)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == a5 {
		bb = ap
		bc = aq
		bd = V
		be = ao
		bf = a5
		goto g
	}
	a6 = fd
	goto ba
bb:
	if uint32(V) <= uint32(a6) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = A + 8
	goto f
bd:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a7
	fh = *(*int32)(unsafe.Add(a, _consts[66]))
	a9 = fh
	ba = A + 12
	goto be
bf:
	cB = 1
	m.StepsLeft = b - 1
	fj = Fn8712(m, a8, a9, cB, ba)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == cB {
		bb = a9
		bc = a8
		bd = ba
		be = ao
		bf = 2
		goto g
	}
	goto f
bg:
	m.G0 = A + 16
	goto m
I:
	m.StepsLeft = b - 1
	fy = Fn7636(m, J, E)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		r = z
		s = E
		t = O
		u = P
		v = Q
		w = 2
		goto a
	}
	cD = fy
	goto J
L:
	fB = base.B2i32(y <= L)
	if y <= L {
		goto c
	}
	cF = fB
	cG = L
	goto M
O:
	cI = y - i
	if ah != 0 {
		goto bl
	}
	cJ = i
bm:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cK = fD & 32
	if cK != 0 {
		goto bn
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aS)))
	cL = fE
bo:
	cM = *(*int32)(unsafe.Add(a, uint32(cL+cJ<<2)))
	n = cM
	ar = base.B2i32(cM == 0)
	o = cI
	F = cK
	goto P
bl:
	cJ = cI
	goto bm
bn:
	cL = aR
	goto bo
Q:
	if ar != 0 {
		ae = ar
		af = o
		ag = F
		goto b
	}
	cN = n & 3
	if cN != 0 {
		ae = cN
		af = o
		ag = F
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	cP = base.B2i32(cO&31 != 5)
	if cO&31 != 5 {
		ae = cP
		af = o
		ag = F
		goto b
	}
	bg = cP
	goto R
S:
	cQ = 0
	fH = m.G1
	if fH == 2 {
		goto bp
	}
	as = 17013875
	bi = 1
	cR = cQ
bq:
	fP = m.G1
	if fP == 2 {
		goto br
	}
	cS = cQ
bs:
	fW = m.G1
	if fW == 0 {
		goto bt
	}
	bj = cR
bu:
	fY = m.G1
	cT = 0
	if base.B2i32(fY == cT)|base.B2i32(cS == cT) != 0 {
		goto bv
	}
	cV = as
bw:
	f1 = m.G1
	if f1 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gb = m.G1
	if gb == 1 {
		r = n
		s = i
		t = bg
		u = o
		v = F
		w = 3
		goto a
	}
	j = cW
	goto T
bp:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bh)))
	fN = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	as = fM
	bi = fN
	cR = fO
	goto bq
by:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = cU
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = as
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bj
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	cW = 0
	goto n
br:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cS = fV
	goto bs
bt:
	fX = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = fX
	goto bu
bv:
	cU = 0
	m.StepsLeft = b - 1
	fZ = Fn7552(m, bj, as, bi, cU)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto by
	}
	cV = fZ
	goto bw
bx:
	cW = cV
	goto n
U:
	p = F
	goto V
W:
	if p != 0 {
		G = o
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aO
	at = g + 16
	goto X
Y:
	cX = 0
	gf = m.G1
	if gf == 2 {
		goto bz
	}
	bl = j
	bm = 16993846
	X = at
	cY = cX
bA:
	gp = m.G1
	if gp == 2 {
		goto bB
	}
	cZ = cX
bC:
	gw = m.G1
	if gw == 0 {
		goto bD
	}
	bo = cY
bE:
	gy = m.G1
	c0 = 0
	if base.B2i32(gy == c0)|base.B2i32(cZ == c0) != 0 {
		goto bF
	}
	c1 = X
bG:
	gB = m.G1
	if gB == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gL = m.G1
	if gL == 1 {
		r = n
		s = i
		t = j
		u = at
		v = p
		w = 4
		goto a
	}
	c3 = c2
	goto Z
bz:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 16
	gj = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(au)))
	gl = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bl = gk
	bm = gl
	X = gm
	cY = gn
	goto bA
bI:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bl
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bo
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	c2 = 0
	goto o
bB:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cZ = gv
	goto bC
bD:
	gx = m.G0
	bn = gx - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = X
	bo = bn
	goto bE
bF:
	m.StepsLeft = b - 1
	gz = Fn7440(m, bl, bm, X)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bI
	}
	c1 = gz
	goto bG
bH:
	m.G0 = bo + 16
	c2 = c1
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	goto ac
ad:
	c4 = 0
	gO = m.G1
	if gO == 2 {
		goto bJ
	}
	bp = j
	bq = 17013418
	Y = g
	c5 = c4
bK:
	gX = m.G1
	if gX == 2 {
		goto bL
	}
	c6 = c4
bM:
	g4 = m.G1
	if g4 == 0 {
		goto bN
	}
	bs = c5
bO:
	g6 = m.G1
	c7 = 0
	if base.B2i32(g6 == c7)|base.B2i32(c6 == c7) != 0 {
		goto bP
	}
	c8 = Y
bQ:
	g9 = m.G1
	if g9 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hj = m.G1
	if hj == 1 {
		r = n
		s = i
		t = j
		u = G
		v = p
		w = 5
		goto a
	}
	Z = c9
	goto ae
bJ:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 16
	gS = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(aw)))
	gU = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bp = gT
	bq = gU
	Y = gV
	c5 = gW
	goto bK
bS:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = 0
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bp
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bs
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 16
	c9 = 0
	goto p
bL:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	c6 = g3
	goto bM
bN:
	g5 = m.G0
	br = g5 - 16
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = Y
	bs = br
	goto bO
bP:
	m.StepsLeft = b - 1
	g7 = Fn7440(m, bp, bq, Y)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bS
	}
	c8 = g7
	goto bQ
bR:
	m.G0 = bs + 16
	c9 = c8
	goto p
af:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 6) != 0 {
		goto bT
	}
bU:
	ia = m.G1
	if ia == 0 {
		ae = j
		af = G
		ag = p
		goto b
	}
	goto ag
bT:
	aa = 0
	hm = m.G1
	if hm == 2 {
		goto bV
	}
	q = Z
	bt = aa
	db = aa
	bu = aa
	bv = aa
bW:
	hw = m.G1
	if hw == 2 {
		goto bX
	}
	ay = aa
bY:
	hD = m.G1
	if hD == 0 {
		goto bZ
	}
	B = db
b0:
	hF = m.G1
	dc = 0
	if base.B2i32(hF == dc)|base.B2i32(ay == dc) != 0 {
		goto b1
	}
	az = bt
b2:
	hI = m.G1
	if hI == 0 {
		goto b3
	}
	bx = bu
	aA = bv
b4:
	hJ = m.G1
	if hJ == 0 {
		goto b5
	}
	aB = q
	aC = az
	ac = bx
b6:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(ay == 1) != 0 {
		goto b7
	}
	bz = aB
b8:
	hT = m.G1
	if hT == 0 {
		goto b9
	}
	bA = bz
	bB = aC
	dh = ac
ca:
	hU = m.G1
	if hU == 0 {
		goto cb
	}
	bC = bA
	bD = dh
cc:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(ay == 2) != 0 {
		goto cd
	}
h:
	hZ = m.G1
	if hZ == 0 {
		goto ce
	}
q:
	h9 = m.G1
	if h9 == 1 {
		r = Z
		s = i
		t = j
		u = G
		v = p
		w = 6
		goto a
	}
	goto bU
bV:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 20
	hq = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(ab)))
	hs = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	q = hr
	bt = hv
	db = hs
	bu = ht
	bv = hu
	goto bW
i:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = bI
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bH
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 20
	goto q
bX:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	ay = hC
	goto bY
bZ:
	hE = m.G0
	bw = hE - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = q
	B = bw
	goto b0
b1:
	m.StepsLeft = b - 1
	hG = Fn6648(m)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		bE = q
		bF = bt
		bG = bu
		bH = bv
		bI = 0
		goto i
	}
	az = hG
	goto b2
b3:
	dd = *(*int32)(unsafe.Add(a, _consts[64]))
	bx = dd
	aA = base.B2i32(az == dd)
	goto b4
b5:
	if aA == 0 {
		goto cf
	}
cg:
	df = q + 16
	hM = *(*int32)(unsafe.Add(a, uint32(q+12)))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if hN&32 != 0 {
		goto ch
	}
	dg = df
ci:
	hP = *(*int32)(unsafe.Add(a, _consts[65]))
	aB = hP
	aC = dg
	ac = hM
	goto b6
cf:
	hK = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	de = *(*int32)(unsafe.Add(a, uint32(hK+8)))
	hL = base.B2i32(0 <= de)
	if 0 <= de {
		bA = q
		bB = az
		dh = hL
		goto ca
	}
	goto cg
ch:
	hO = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = hO
	goto ci
b7:
	by = 1
	m.StepsLeft = b - 1
	hR = Fn9814(m, aC, by, ac, aB)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == by {
		bE = aB
		bF = aC
		bG = ac
		bH = aA
		bI = by
		goto i
	}
	bz = hR
	goto b8
b9:
	if uint32(ac) <= uint32(bz) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = B + 8
	goto h
cb:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bA
	hV = *(*int32)(unsafe.Add(a, _consts[66]))
	bC = hV
	bD = B + 12
	goto cc
cd:
	di = 1
	m.StepsLeft = b - 1
	hX = Fn8712(m, bB, bC, di, bD)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == di {
		bE = bC
		bF = bB
		bG = bD
		bH = aA
		bI = 2
		goto i
	}
	goto h
ce:
	m.G0 = B + 16
	goto q
ah:
	m.StepsLeft = b - 1
	ic = Fn7636(m, J, Z)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		r = Z
		s = i
		t = j
		u = G
		v = p
		w = 7
		goto a
	}
	goto ai
aj:
	bJ = i + 1
	ig = base.B2i32(bJ < y)
	if bJ < y {
		cg = ig
		N = bJ
		O = ae
		P = af
		Q = ag
		goto z
	}
	goto c
ak:
	m.G0 = g + 48
	goto al
}
func Fn4218(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cr, cs, ct, cu, cv, z, cw, cx, cy, cz, cA, cB, cC, c, bj int32
	var A, W, bk, u, r, cD, cE, cF, cG, cH, cI, cJ, f, cK, cL, bl int32
	var X, d, cM, bm, Y, bn, I, J, cN, bo, aw, cO, bp, cP, cQ, Z int32
	var cR, cS, cT, cU, cV, aa, cW, cX, cY, cZ, v, F, K, bq, c0, c1 int32
	var c2, c3, c4, c5, c6, ax, c7, G, c8, c9, br, bs, bt, ab, ac, da int32
	var ay, bu, db, bv, dc, dd, de, bw, df, bx, ad, ae, dg, dh, az, di int32
	var by, dj, dk, bz, bA, bB, bC, dl, dm, dn, do, dp, dq, af, dr, ds int32
	var dt, bD, bE, du, q, dv, bF, dw, dx, bG, aA, bH, dy, bI, aB, aC int32
	var bJ, aD, g, h, dz, dA, aE, ag, dB, dC, dD, bK, dE, aF, bL, aG int32
	var bM, ah, aH, aI, ai, dF, dG, dH, H, L, N, O, P, dI, dJ, dK int32
	var aJ, aK, aL, aM, aN, dL, bN, dM, dN, dO, dP, dQ, dR, dS, bO, dT int32
	var dU, dV, dW, dX, dY, dZ, bP, d0, d1, aO, d2, bQ, bR, d3, d4, d5 int32
	var d6, d7, d8, d9, bS, ea, eb, ec, ed, ee, ef, eg, aP, aQ, Q, aj int32
	var ak, eh, al, ei, aR, R, ej, aS, bT, ek, el, aT, bU, em, en, aU int32
	var bV, eo, ep, bW, am, eq, aV, aW, an, aX, er, es, et, s, S, w int32
	var e, T, eu, bX, bY, ev, aY, bZ, ew, b0, ex, ey, b1, ez, eA, eB int32
	var b2, aZ, b3, eC, b4, b5, U, eD, b6, ao, B, t, x, eE, eF, ap int32
	var eG, a0, a1, eH, eI, V, eJ, b7, a2, eK, a3, eL, eM, eN, eO, eP int32
	var a4, eQ, eR, eS, C, b8, b9, eT, eU, eV, eW, eX, eY, eZ, ca, e0 int32
	var cb, cc, e1, aq, ar, e2, cd, a5, e3, e4, D, e5, a6, ce, e6, cf int32
	var cg, e7, e8, e9, fa, fb, fc, a7, fd, fe, ff, a8, fg, a9, fh, ba int32
	var bb, bc, fi, fj, as, fk, fl, fm, bd, ch, be, fn, fo, at, au, fp int32
	var fq, fr, ci, cj, ck, fs, ft, bf, fu, fv, fw, fx, fy, fz, cl, fA int32
	var fB, av, bg, fC, fD, fE, fF, fG, fH, fI, bh, fJ, cm, fK, fL, bi int32
	var fM, cn, fN, fO, co, cp, fP, fQ, fR, fS, fT, fU, cq, fV, fW, fX int32
	var fY, fZ, i, j, k, l, n, o, p, f0, f1, f2, f3, f4, f5, E int32
	var f6, f7, f8 int32
	y = 0
	cr = m.G1
	if cr == 2 {
		goto l
	}
	c = l0
	bj = y
	A = y
	W = y
	bk = y
	u = y
	r = y
m:
	cD = m.G1
	if cD == 2 {
		goto n
	}
	f = y
o:
	cK = m.G1
	if cK == 0 {
		goto p
	}
	X = bj
	d = bk
q:
	cM = m.G1
	if cM == 0 {
		goto r
	}
	I = X
	J = W
s:
	cN = m.G1
	if I != 0 {
		goto t
	}
	bo = 1
u:
	aw = 0
	cO = m.G1
	if base.B2i32(cO == aw)|base.B2i32(f == aw) != 0 {
		goto v
	}
	bp = aw
w:
	if bp != 0 {
		goto x
	}
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	q = A
A:
	dv = m.G1
	if dv == 0 {
		goto B
	}
	aD = I
	g = J
	h = u
C:
	dz = m.G1
	if dz == 0 {
		goto D
	}
	ag = aD
E:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	dD = m.G1
	if dD == 0 {
		s = c
		S = ag
		w = q
		e = g
		T = h
		goto b
	}
	bK = ag
H:
	dE = m.G1
	if dE == 0 {
		goto I
	}
	ah = c
	aH = bK
	aI = q
	ai = h
J:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	dH = m.G1
	if dH == 0 {
		goto M
	}
	H = ah
	L = aH
	N = aI
	O = g
	P = ai
c:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
O:
	dK = m.G1
	if dK == 0 {
		goto P
	}
	aJ = H
	aK = L
	aL = N
	aM = O
	aN = P
Q:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	eg = m.G1
	if eg == 0 {
		goto T
	}
	aP = aJ
	aQ = aK
	Q = aL
	aj = aM
	ak = aN
U:
	eh = m.G1
	if eh == 0 {
		goto V
	}
	an = aP
	aX = Q
W:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	et = m.G1
	if et == 0 {
		goto Z
	}
	s = an
	S = aQ
	w = aX
	e = aj
	T = ak
b:
	eu = m.G1
	if eu == 0 {
		goto aa
	}
	ao = S
	B = w
	t = T
	x = r
ab:
	eE = m.G1
	if eE == 0 {
		goto ac
	}
	ap = ao
ad:
	eG = m.G1
	if eG == 0 {
		goto ae
	}
	a1 = ap
af:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
ah:
	V = a1
f:
	eJ = m.G1
	if eJ == 0 {
		goto ai
	}
	a2 = s
aj:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	a9 = e
al:
	fh = m.G1
	if fh == 0 {
		goto am
	}
	ba = a2
	bb = V
	bc = a9
an:
	fi = m.G1
	if fi == 0 {
		goto ao
	}
	as = ba
ap:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
ar:
	fm = m.G1
	if fm == 0 {
		goto as
	}
	bd = as
	ch = bb
	be = bc
at:
	fn = m.G1
	if fn == 0 {
		goto au
	}
	at = bd
	au = ch
av:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	fr = m.G1
	if fr == 0 {
		goto ay
	}
	ci = at
	cj = au
	ck = be
az:
	fs = m.G1
	if fs == 0 {
		goto aA
	}
	bf = ci
aB:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	fZ = m.G1
	if fZ == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 28
	cv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = cw
	bj = cx
	A = cC
	W = cz
	bk = cy
	u = cA
	r = cB
	goto m
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = p
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 28
	m.StepsLeft = b
	return 0
n:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	f = cJ
	goto o
p:
	cL = m.G0
	bl = cL + -64
	m.G0 = bl
	X = base.B2i32(c == 0)
	d = bl
	goto q
r:
	if X != 0 {
		H = c
		L = X
		N = A
		O = W
		P = u
		goto c
	}
	bm = c & 3
	if bm != 0 {
		H = c
		L = bm
		N = A
		O = W
		P = u
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = Y & 2048
	if bn != 0 {
		H = c
		L = bn
		N = A
		O = Y
		P = u
		goto c
	}
	I = base.B2i32(Y&16415 != 16389)
	J = Y
	goto s
t:
	bo = cN
	goto u
v:
	bp = bo
	goto w
x:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = c
		j = I
		k = A
		l = J
		n = u
		o = r
		p = 0
		goto a
	}
	goto y
z:
	Z = 0
	cR = m.G1
	if cR == 2 {
		goto aF
	}
	v = c
	F = 17967856
	K = Z
	bq = Z
aG:
	c0 = m.G1
	if c0 == 2 {
		goto aH
	}
	ax = Z
aI:
	c7 = m.G1
	if c7 != 0 {
		goto aJ
	}
	G = base.B2i32(v == 0)
aK:
	c8 = m.G1
	if c8 == 0 {
		goto aL
	}
	bt = Z
	ab = K
	ac = G
aM:
	da = m.G1
	if da == 0 {
		goto aN
	}
aO:
	db = m.G1
	bv = 0
	if base.B2i32(db == bv)|base.B2i32(ax == bv) != 0 {
		goto aP
	}
aQ:
	dd = m.G1
	if dd == 0 {
		goto aR
	}
aS:
	de = m.G1
	if de == 0 {
		goto aT
	}
	ad = ab
	ae = ac
d:
	dg = m.G1
	if dg == 0 {
		goto aU
	}
	az = F
aV:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(ax == 1) != 0 {
		goto aW
	}
aX:
	dk = m.G1
	if dk == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bE = 1
	du = m.G1
	if du == bE {
		i = c
		j = I
		k = A
		l = J
		n = u
		o = r
		p = bE
		goto a
	}
	q = bD
	goto A
aF:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	cX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = cW
	F = cX
	K = cZ
	bq = cY
	goto aG
h:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bC
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(af))) = v
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bA
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	bD = 0
	goto g
aH:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ax = c6
	goto aI
aJ:
	G = bq
	goto aK
aL:
	if G != 0 {
		ad = K
		ae = G
		goto d
	}
	if v&3 != 0 {
		ad = K
		ae = G
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c9&31 != 12 {
		ad = K
		ae = G
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bs = br & -2
	bt = bs
	ab = br
	ac = bs
	goto aM
aN:
	ay = bt
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ay {
		goto aS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ay+52)))
	if bu != 0 {
		ay = bu
		goto aZ
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4019(m, ac, F)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bz = F
		bA = ab
		bB = ac
		bC = 0
		goto h
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bw = v + 20
	if ab&1 != 0 {
		goto a0
	}
	df = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = df
a1:
	bD = bx
	goto g
a0:
	bx = bw
	goto a1
aU:
	dh = *(*int32)(unsafe.Add(a, uint32(F)))
	az = dh
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4020(m, v, az)
	a = m.M
	b = m.StepsLeft
	by = 1
	dj = m.G1
	if dj == by {
		bz = az
		bA = ad
		bB = ae
		bC = by
		goto h
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	dw = base.B2i32(bF == 0)
	if bF == 0 {
		aJ = c
		aK = dw
		aL = q
		aM = J
		aN = u
		goto Q
	}
	dx = m.G0
	bG = 16
	aA = dx - bG
	m.G0 = aA
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bH
	dy = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	bI = *(*int32)(unsafe.Add(a, uint32(dy+8)))
	m.G0 = aA + bG
	aB = q + 8
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != 0 {
		goto a2
	}
	bJ = bI
a3:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ
	aD = aB
	g = aC
	h = bI
	goto C
a2:
	bJ = aC
	goto a3
D:
	if g != 0 {
		bK = aD
		goto H
	}
	dA = base.B2i32(h == 0)
	if h == 0 {
		s = c
		S = dA
		w = q
		e = g
		T = h
		goto b
	}
	aE = h & 3
	if aE != 0 {
		s = c
		S = aE
		w = q
		e = g
		T = h
		goto b
	}
	ag = aE
	goto E
F:
	m.StepsLeft = b - 1
	Fn4467(m, c, h)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = c
		j = ag
		k = q
		l = g
		n = h
		o = r
		p = 2
		goto a
	}
	goto G
I:
	aF = base.B2i32(g == h)
	if g == h {
		s = c
		S = aF
		w = q
		e = g
		T = h
		goto b
	}
	bL = q + 16
	aG = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = *(*int32)(unsafe.Add(a, _consts[15]))
	if aG != 0 {
		aP = c
		aQ = aF
		Q = aG
		aj = g
		ak = bM
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	ah = d + 32
	aH = aF
	aI = aG
	ai = bM
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, ai, 16995078, ah)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		i = ah
		j = aH
		k = aI
		l = g
		n = ai
		o = r
		p = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4103(m, H)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		i = H
		j = L
		k = N
		l = O
		n = P
		o = r
		p = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bN = 0
	dM = m.G1
	if dM == 2 {
		goto a4
	}
	bO = bN
a5:
	dT = m.G1
	if dT == 2 {
		goto a6
	}
	bP = bN
a7:
	d0 = m.G1
	if d0 == 0 {
		goto a8
	}
	aO = bO
a9:
	d2 = m.G1
	bQ = 0
	if base.B2i32(d2 == bQ)|base.B2i32(bP == bQ) != 0 {
		goto ba
	}
bb:
	d4 = m.G1
	if d4 == 0 {
		goto bc
	}
bd:
	ef = m.G1
	if ef == 1 {
		i = aJ
		j = aK
		k = aL
		l = aM
		n = aN
		o = r
		p = 5
		goto a
	}
	goto S
a4:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bO = dS
	goto a5
be:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bR
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + bS
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aO
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + bS
	goto bd
a6:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bP = dZ
	goto a7
a8:
	d1 = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = d1
	goto a9
ba:
	bR = 0
	m.StepsLeft = b - 1
	Fn3993(m, aO, 16778589, bR)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto be
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	al = 0
	ei = m.G0
	aR = ei - 16
	if 174 < uint32(Q) {
		goto bf
	}
	R = Q
bg:
	if R == 0 {
		aV = al
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(ej) <= uint32(R) {
		aV = al
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aS
	bT = aS + 20
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if ek&1 == 0 {
		goto bh
	}
	aT = bT
bi:
	bU = int32(uint32(R) >> 9)
	em = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(em) <= uint32(bU) {
		am = al
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(en+bU<<2)))
	if aU == 0 {
		am = al
		goto j
	}
	bV = aU + 20
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aU+16))))
	if eo&1 != 0 {
		goto bj
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = ep
bk:
	am = bW + R&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aR + 12
	if am == 0 {
		goto bl
	}
	eq = *(*int32)(unsafe.Add(a, uint32(am+4)))
	aV = eq
i:
	aW = aV
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aP
	an = d + 48
	aX = aW
	goto W
bf:
	R = int32(uint32(Q) >> 4)
	goto bg
bh:
	el = *(*int32)(unsafe.Add(a, uint32(bT)))
	aT = el
	goto bi
bj:
	bW = bV
	goto bk
bl:
	aW = 0
	goto bm
X:
	m.StepsLeft = b - 1
	Fn3993(m, ak, 16995226, an)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		i = an
		j = aQ
		k = aX
		l = aj
		n = ak
		o = r
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bX = 16
	bY = w + bX
	ev = m.G0
	aY = ev - bX
	m.G0 = aY
	bZ = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bZ
	ew = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	m.StepsLeft = b - 1
	b0 = Fn8605(m, ew)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto bn
	}
	b1 = 0
bo:
	m.G0 = aY + 16
	*(*int32)(unsafe.Add(a, uint32(bY))) = b1
	ez = *(*int32)(unsafe.Add(a, uint32(w)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	eB = m.G0
	b2 = 16
	aZ = eB - b2
	m.G0 = aZ
	b3 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = b3
	eC = *(*int32)(unsafe.Add(a, uint32(b3+28)))
	b4 = *(*int32)(unsafe.Add(a, uint32(eC+8)))
	m.G0 = aZ + b2
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	b5 = w + 8
	U = *(*int32)(unsafe.Add(a, uint32(b5)))
	eD = base.B2i32(b4 == U)
	if b4 == U {
		goto bp
	}
	b6 = U
bq:
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	ao = base.B2i32(U == 0)
	B = U
	t = eA
	x = eD
	goto ab
bn:
	ex = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+32)))
	b1 = ey
	goto bo
bp:
	b6 = e
	goto bq
ac:
	if ao != 0 {
		ba = s
		bb = ao
		bc = e
		goto an
	}
	eF = base.B2i32(x == 0)
	if x == 0 {
		bd = s
		ch = eF
		be = e
		goto at
	}
	ap = base.B2i32(e == 0)
	goto ad
ae:
	if ap != 0 {
		V = ap
		goto f
	}
	a0 = e & 3
	if a0 != 0 {
		V = a0
		goto f
	}
	a1 = a0
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4467(m, s, e)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		i = s
		j = a1
		k = B
		l = e
		n = t
		o = x
		p = 7
		goto a
	}
	goto ah
ai:
	b7 = base.B2i32(t < 0)
	if t < 0 {
		ci = b7
		cj = V
		ck = e
		goto az
	}
	a2 = b7
	goto aj
ak:
	a3 = 0
	eL = m.G1
	if eL == 2 {
		goto br
	}
	C = t
	b8 = a3
	b9 = a3
bs:
	eT = m.G1
	if eT == 2 {
		goto bt
	}
	ca = a3
bu:
	e0 = m.G1
	if e0 == 0 {
		goto bv
	}
	aq = b8
	ar = b9
bw:
	e2 = m.G1
	cd = 0
	if base.B2i32(e2 == cd)|base.B2i32(ca == cd) != 0 {
		goto bx
	}
	D = aq
by:
	e5 = m.G1
	if e5 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fg = m.G1
	if fg == 1 {
		i = a2
		j = V
		k = B
		l = e
		n = t
		o = x
		p = 8
		goto a
	}
	a9 = a8
	goto al
br:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 12
	eP = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	eR = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	C = eQ
	b8 = eR
	b9 = eS
	goto bs
bA:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = C
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = ar
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	a8 = 0
	goto e
bt:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	ca = eZ
	goto bu
bv:
	if !(0 <= C+1073741824) {
		cc = C >> 31
		e1 = *(*int32)(unsafe.Add(a, _consts[67]))
		aq = e1
		ar = cc ^ C - cc
		goto bw
	}
	cb = 1
	a8 = C<<(uint(cb)%32) | cb
	goto e
bx:
	a5 = 1
	m.StepsLeft = b - 1
	e3 = Fn3252(m, aq, a5, a5)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == a5 {
		goto bA
	}
	D = e3
	goto by
bz:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a6&16384 != 0 {
		goto bB
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = ar
	cf = a6
	cg = 1
bC:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = cg
	if C < 0 {
		goto bD
	}
bE:
	a8 = D
	goto e
bB:
	ce = a6&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	cf = ce
	cg = ar
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(D))) = cf & -8193
	goto bE
am:
	m.G0 = d - -64
	m.StepsLeft = b
	return a9
ao:
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	fj = *(*int32)(unsafe.Add(a, _consts[15]))
	as = fj
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3993(m, as, 16872264, d)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		i = as
		j = bb
		k = B
		l = bc
		n = t
		o = x
		p = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	fo = *(*int32)(unsafe.Add(a, _consts[15]))
	at = d + 16
	au = fo
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16995110, at)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		i = at
		j = au
		k = B
		l = be
		n = t
		o = x
		p = 10
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	ft = *(*int32)(unsafe.Add(a, _consts[68]))
	bf = ft
	goto aB
aC:
	fv = m.G1
	if fv == 2 {
		goto bF
	}
	av = bf
	bg = 16825725
bG:
	fC = m.G1
	if fC == 2 {
		goto bH
	}
	bh = 0
bI:
	fJ = m.G1
	cm = 0
	if base.B2i32(fJ == cm)|base.B2i32(bh == cm) != 0 {
		goto bJ
	}
	bi = av
bK:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(bh == 1) != 0 {
		goto bL
	}
bM:
	fO = m.G1
	if fO == 0 {
		goto bN
	}
bO:
	fY = m.G1
	if fY == 1 {
		i = bf
		j = cj
		k = B
		l = ck
		n = t
		o = x
		p = 11
		goto a
	}
	goto aD
bF:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 8
	fz = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cl)))
	fB = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	av = fA
	bg = fB
	goto bG
k:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cp
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = co
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = bg
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 8
	goto bO
bH:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	bh = fI
	goto bI
bJ:
	m.StepsLeft = b - 1
	fK = Fn4092(m, av, bg)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		co = av
		cp = 0
		goto k
	}
	bi = fK
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4122(m, bi)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fN = m.G1
	if fN == cn {
		co = bi
		cp = cn
		goto k
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4252(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cw, cx, cy, cz, cA, e, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, w, U, V, bm, W, bn, bo, bp, bq, br, bs, cM, cN, cO int32
	var cP, cQ, cR, cS, i, cT, cU, bt, cV, cW, X, Y, bu, cX, Z, cY int32
	var bv, aw, ax, j, l, n, g, o, aa, ab, cZ, bw, bx, c0, c1, c2 int32
	var c3, c4, ay, c5, c6, c7, I, J, az, c8, c9, da, db, dc, dd, de int32
	var aA, df, dg, by, dh, di, bz, dj, dk, aB, dl, ac, dm, dn, bA, do int32
	var bB, dp, bC, bD, dq, dr, ds, dt, du, dv, aC, dw, dx, dy, aD, dz int32
	var aE, dA, dB, K, dC, bE, dD, dE, bF, dF, aF, dG, dH, dI, aG, dJ int32
	var bG, dK, bH, x, ad, ae, aH, dL, af, dM, dN, dO, dP, dQ, A, dR int32
	var dS, dT, dU, dV, dW, aI, y, ag, bI, bJ, bK, dX, dY, dZ, d0, d1 int32
	var d2, d3, bL, d4, d5, aJ, aK, aL, d6, bM, aM, p, bN, ah, d7, d8 int32
	var aN, d9, ai, ea, bO, aO, eb, aj, ec, ed, ee, bP, ef, bQ, aP, ak int32
	var eg, eh, aQ, ei, ej, ek, el, em, en, eo, B, ep, eq, er, bR, es int32
	var c, et, eu, ev, C, ew, bS, ex, ey, ez, eA, eB, aR, eC, eD, eE int32
	var L, N, aS, eF, eG, eH, eI, eJ, eK, eL, aT, eM, eN, bT, eO, eP int32
	var bU, eQ, eR, aU, eS, al, eT, eU, bV, eV, bW, eW, bX, bY, eX, eY int32
	var eZ, e0, e1, e2, aV, e3, e4, e5, aW, e6, aX, e7, am, e8, e9, O int32
	var fa, bZ, fb, fc, fd, aY, fe, b0, ff, fg, b1, aZ, fh, b2, fi, a0 int32
	var fj, b3, fk, b4, b5, D, a1, a2, a3, a4, fl, fm, b6, an, b7, b8 int32
	var b9, ao, a5, fn, a6, fo, fp, fq, fr, fs, P, ft, fu, fv, fw, fx int32
	var ap, E, aq, ca, cb, fy, fz, fA, fB, fC, fD, fE, cc, fF, fG, a7 int32
	var a8, fH, a9, z, cd, fI, fJ, ba, fK, ar, fL, fM, fN, ce, fO, as int32
	var fP, cf, bb, fQ, fR, fS, fT, fU, fV, fW, Q, fX, fY, fZ, cg, f0 int32
	var h, f1, f2, ch, f3, ci, at, au, F, R, f4, cj, f5, f6, f7, f8 int32
	var f9, bc, ga, gb, gc, S, T, bd, gd, ge, gf, gg, gh, gi, gj, be int32
	var gk, gl, ck, gm, gn, cl, gp, gq, bf, gr, av, gs, gt, cm, gu, cn int32
	var gv, co, cp, gw, gx, gy, gz, gA, gB, bg, gC, gD, gE, bh, gF, bi int32
	var gG, G, gH, gI, cq, bj, gJ, gK, gL, bk, gM, cr, cs, ct, cu, cv int32
	var bl, H, gN, k, gO, q, r, s, t, u, v, gP, gQ, gR, gS, gT int32
	var gU, f, gV, gW, gX int32
	d = 0
	cw = m.G1
	if cw == 2 {
		goto r
	}
	w = l0
	U = d
	V = d
	bm = d
	W = d
	bn = d
	bo = d
	bp = d
	bq = d
	br = d
	bs = d
s:
	cM = m.G1
	if cM == 2 {
		goto t
	}
	i = d
u:
	cT = m.G1
	if cT == 0 {
		goto v
	}
	ax = w
	j = bm
	l = bn
	n = bo
	g = bp
	o = bq
	aa = br
	ab = bs
w:
	cZ = m.G1
	bw = 0
	if base.B2i32(cZ == bw)|base.B2i32(i == bw) != 0 {
		goto x
	}
	aE = ax
y:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	K = aE
A:
	dC = m.G1
	if K != 0 {
		goto B
	}
	bE = 1
C:
	if bE == 0 {
		aG = K
		goto f
	}
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	aF = K
E:
	dG = m.G1
	if dG == 0 {
		goto F
	}
	aG = aF
f:
	dJ = m.G1
	if dJ == 0 {
		goto G
	}
	bH = aG
	x = V
H:
	ad = bH
	ae = U
	aH = W
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	c = ad
K:
	et = m.G1
	if et == 0 {
		goto L
	}
	C = aH
M:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	aX = ae
O:
	e7 = m.G1
	if e7 != 0 {
		goto P
	}
	am = base.B2i32(aX == 0)
Q:
	e8 = m.G1
	if e8 == 0 {
		goto R
	}
	O = am
S:
	fa = m.G1
	if O != 0 {
		goto T
	}
	bZ = 1
U:
	if bZ != 0 {
		goto V
	}
	aZ = O
W:
	fh = m.G1
	if fh == 0 {
		goto X
	}
	a0 = aZ
g:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	b4 = x
	b5 = C
Z:
	D = c
	a1 = a0
	a2 = b4
	a3 = b5
	a4 = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl == 0 {
		goto aa
	}
	ao = D
	a5 = a2
ab:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(i == 5) != 0 {
		goto ac
	}
	h = ao
ad:
	f1 = m.G1
	if f1 == 0 {
		goto ae
	}
	at = a1
	au = a5
	F = a3
	R = a4
af:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	bi = at
ah:
	gG = m.G1
	if gG != 0 {
		goto ai
	}
	G = base.B2i32(bi == 0)
aj:
	gH = m.G1
	if gH == 0 {
		goto ak
	}
	bj = au
al:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(i == 7) != 0 {
		goto am
	}
	bk = bj
an:
	gM = m.G1
	if gM == 0 {
		goto ao
	}
	cu = G
	cv = bk
ap:
	bl = cu
	H = cv
i:
	gN = m.G1
	if gN == 0 {
		goto aq
	}
ar:
	k = H
a:
	gO = m.G1
	if gO == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 44
	cA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = cB
	U = cL
	V = cC
	bm = cD
	W = cE
	bn = cF
	bo = cG
	bp = cH
	bq = cI
	br = cJ
	bs = cK
	goto s
b:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = v
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ab
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 44
	m.StepsLeft = b
	return 0
t:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	i = cS
	goto u
v:
	cU = m.G0
	bt = cU - 144
	m.G0 = bt
	cV = *(*int32)(unsafe.Add(a, uint32(w+16)))
	cW = *(*int32)(unsafe.Add(a, uint32(w+12)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bu = w + 8
	cX = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(Y) <= uint32(X) {
		aw = X
		goto j
	}
	Z = X
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cY != 47 {
		aw = Z
		goto j
	}
	bv = Z + 1
	if bv != Y {
		Z = bv
		goto at
	}
	aw = Y
j:
	ax = bu
	j = bt
	l = cV
	n = X
	g = Y
	o = aw
	aa = cW
	ab = cX
	goto w
x:
	bx = 0
	c0 = m.G1
	if c0 == 2 {
		goto au
	}
	I = l
	J = n
	az = aa
av:
	c8 = m.G1
	if c8 == 2 {
		goto aw
	}
	aA = bx
ax:
	df = m.G1
	dg = m.G1
	if dg != 0 {
		goto ay
	}
	by = base.B2i32(I == -2)
az:
	if df|by == 0 {
		goto aA
	}
aB:
	di = m.G1
	bz = 0
	if base.B2i32(di == bz)|base.B2i32(aA == bz) != 0 {
		goto aC
	}
	aB = I
aD:
	dl = m.G1
	if dl == 0 {
		goto aE
	}
	ac = aB
aF:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(aA == 1) != 0 {
		goto aG
	}
	bB = ac
aH:
	dp = m.G1
	if dp == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dz = m.G1
	if dz == 1 {
		q = ax
		r = U
		s = V
		t = W
		u = o
		v = 0
		goto b
	}
	aE = aD
	goto y
au:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	I = c5
	J = c6
	az = c7
	goto av
k:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bD
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bC
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = az
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	aD = 0
	goto c
aw:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aA = de
	goto ax
ay:
	by = bx
	goto az
aA:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dh != 47 {
		ac = I
		goto aF
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	dj = Fn9743(m, J, az)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bC = I
		bD = 0
		goto k
	}
	aB = dj
	goto aD
aE:
	aD = aB
	goto c
aG:
	m.StepsLeft = b - 1
	dn = Fn9720(m, ac, J)
	a = m.M
	b = m.StepsLeft
	bA = 1
	do = m.G1
	if do == bA {
		bC = ac
		bD = bA
		goto k
	}
	bB = dn
	goto aH
aI:
	aD = bB
	goto c
z:
	if aE != 0 {
		dB = *(*int32)(unsafe.Add(a, _consts[68]))
		K = base.B2i32(dB != 20)
		goto A
	}
	k = 0
	goto a
B:
	bE = dC
	goto C
D:
	m.StepsLeft = b - 1
	dE = Fn9727(m, l, n, j, 0)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dF = m.G1
	if dF == bF {
		q = K
		r = U
		s = V
		t = W
		u = o
		v = bF
		goto b
	}
	aF = dE
	goto E
F:
	if aF == 0 {
		goto aJ
	}
aK:
	dI = 18890484
	*(*int32)(unsafe.Add(a, _consts[68])) = 20
	aG = dI
	goto f
aL:
	k = 0
	goto a
aJ:
	dH = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if dH&61440 == 16384 {
		goto aL
	}
	goto aK
G:
	bG = -1
	dK = *(*int32)(unsafe.Add(a, _consts[68]))
	if dK != 44 {
		k = bG
		goto a
	}
	bH = g
	x = bG
	goto H
J:
	af = 0
	dM = m.G1
	if dM == 2 {
		goto aM
	}
	aI = o
	y = ad
	ag = ab
	bI = af
	bJ = af
	bK = af
aN:
	dX = m.G1
	if dX == 2 {
		goto aO
	}
	bL = af
aP:
	d4 = m.G1
	if d4 == 0 {
		goto aQ
	}
	aJ = bI
	aK = bJ
	aL = bK
aR:
	d6 = m.G1
	if d6 == 0 {
		goto aS
	}
	bM = aK
	aM = aL
aT:
	p = aI
	bN = aJ
	ah = bM
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 == 0 {
		goto aV
	}
	aN = bN
aW:
	d9 = m.G1
	if d9 == 0 {
		goto aX
	}
	aO = aN
aY:
	eb = m.G1
	aj = 0
	ec = m.G1
	if base.B2i32(aM&base.B2i32(eb == aj) == aj)&(base.B2i32(ec == aj)|base.B2i32(bL == aj)) != 0 {
		goto aZ
	}
	bP = aO
a0:
	ef = m.G1
	if ef != 0 {
		goto a1
	}
	bQ = bP + p
a2:
	aP = ah
	ak = bQ
a3:
	eg = m.G1
	if eg == 0 {
		goto a4
	}
a5:
	aQ = aP
l:
	ei = m.G1
	if ei == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	es = m.G1
	if es == 1 {
		q = ad
		r = ae
		s = x
		t = aH
		u = o
		v = 2
		goto b
	}
	c = bR
	goto K
aM:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 24
	dQ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aI = dR
	y = dW
	ag = dS
	bI = dT
	bJ = dU
	bK = dV
	goto aN
a7:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aM
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 24
	bR = 0
	goto m
aO:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bL = d3
	goto aP
aQ:
	m.StepsLeft = b - 1
	d5 = Fn3564(m, ag)
	a = m.M
	b = m.StepsLeft
	aJ = d5
	aK = 0
	aL = base.B2i32(uint32(y) <= uint32(aI))
	goto aR
aS:
	if aL != 0 {
		aQ = aK
		goto l
	}
	bM = 0
	aM = base.B2i32(uint32(aJ) < 3)
	goto aT
aV:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aN = base.B2i32(d8 != 47)
	goto aW
aX:
	if aN != 0 {
		aO = 1
		goto aY
	}
	ai = p + 1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) <= uint32(ai) {
		aQ = ah
		goto l
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bO = ai + 1
	if ea == 47 {
		ai = bO
		goto a8
	}
	aP = p
	ak = bO - 1
	goto a3
aZ:
	m.StepsLeft = b - 1
	ed = Fn3608(m, p, y, ag)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto a7
	}
	bP = ed
	goto a0
a1:
	bQ = p
	goto a2
a4:
	eh = base.B2i32(uint32(ak) < uint32(y))
	if uint32(ak) < uint32(y) {
		p = ak
		bN = eh
		ah = aP
		goto aU
	}
	goto a5
a6:
	bR = aQ
	goto m
L:
	if c == 0 {
		k = x
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ev)
	C = eu
	goto M
N:
	bS = 0
	ex = m.G1
	if ex == 2 {
		goto a9
	}
	L = l
	N = n
	aS = 511
ba:
	eF = m.G1
	if eF == 2 {
		goto bb
	}
	aT = bS
bc:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto bd
	}
	bT = base.B2i32(L == -2)
be:
	if eM|bT == 0 {
		goto bf
	}
bg:
	eP = m.G1
	bU = 0
	if base.B2i32(eP == bU)|base.B2i32(aT == bU) != 0 {
		goto bh
	}
	aU = L
bi:
	eS = m.G1
	if eS == 0 {
		goto bj
	}
	al = aU
bk:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aT == 1) != 0 {
		goto bl
	}
	bW = al
bm:
	eW = m.G1
	if eW == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e6 = m.G1
	if e6 == 1 {
		q = c
		r = ae
		s = x
		t = C
		u = o
		v = 3
		goto b
	}
	aX = aW
	goto O
a9:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aR)))
	eD = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	L = eC
	N = eD
	aS = eE
	goto ba
n:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bY
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bX
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aS
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	aW = 0
	goto d
bb:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aT = eL
	goto bc
bd:
	bT = bS
	goto be
bf:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if eO != 47 {
		al = L
		goto bk
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	eQ = Fn9743(m, N, aS)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		bX = L
		bY = 0
		goto n
	}
	aU = eQ
	goto bi
bj:
	aW = aU
	goto d
bl:
	m.StepsLeft = b - 1
	eU = Fn9720(m, al, N)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eV = m.G1
	if eV == bV {
		bX = al
		bY = bV
		goto n
	}
	bW = eU
	goto bm
bn:
	aW = bW
	goto d
P:
	am = aX
	goto Q
R:
	if am != 0 {
		a0 = am
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[68]))
	O = base.B2i32(e9 != 20)
	goto S
T:
	bZ = fa
	goto U
V:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(i == 4) != 0 {
		goto bo
	}
	aY = O
bp:
	fe = m.G1
	if fe == 0 {
		goto bq
	}
	b1 = aY
br:
	aZ = b1
	goto W
bo:
	m.StepsLeft = b - 1
	fc = Fn9727(m, l, n, j, 0)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		q = c
		r = O
		s = x
		t = C
		u = o
		v = 4
		goto b
	}
	aY = fc
	goto bp
bq:
	if aY == 0 {
		goto bs
	}
bt:
	fg = 18890484
	*(*int32)(unsafe.Add(a, _consts[68])) = 20
	b1 = fg
	goto br
bs:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ff = base.B2i32(b0&61440 == 16384)
	if b0&61440 == 16384 {
		a0 = ff
		goto g
	}
	goto bt
X:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	b2 = *(*int32)(unsafe.Add(a, _consts[68]))
	fi = base.B2i32(b2 == 44)
	if b2 == 44 {
		ad = c
		ae = aZ
		aH = fi
		goto I
	}
	k = x
	goto a
Y:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	b3 = 0
	fk = base.B2i32(uint32(g) <= uint32(c))
	if uint32(g) <= uint32(c) {
		k = b3
		goto a
	}
	b4 = b3
	b5 = fk
	goto Z
aa:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	b6 = base.B2i32(fm != 47)
	if b6 == 0 {
		goto bu
	}
	b8 = D
	b9 = b6
bv:
	ao = b8
	a5 = b9
	goto ab
bu:
	an = D + 1
	b7 = base.B2i32(uint32(an) < uint32(g))
	if uint32(an) < uint32(g) {
		D = an
		a2 = b7
		goto h
	}
	b8 = an
	b9 = b7
	goto bv
ac:
	a6 = 0
	fo = m.G1
	if fo == 2 {
		goto bw
	}
	ap = ao
	E = g
	aq = ab
	ca = a6
	cb = a6
bx:
	fy = m.G1
	if fy == 2 {
		goto by
	}
	cc = a6
bz:
	fF = m.G1
	if fF == 0 {
		goto bA
	}
	a7 = ca
	a8 = cb
bB:
	fH = m.G1
	if fH == 0 {
		goto bC
	}
	a9 = a8
bD:
	z = ap
	cd = a7
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = m.G1
	if fI == 0 {
		goto bF
	}
	ba = cd
bG:
	fK = m.G1
	ar = 0
	fL = m.G1
	if base.B2i32(a9&base.B2i32(fK == ar) == ar)&(base.B2i32(fL == ar)|base.B2i32(cc == ar)) != 0 {
		goto bH
	}
	ce = ba
bI:
	fO = m.G1
	if fO == 0 {
		goto bJ
	}
	cf = z
bK:
	bb = cf
o:
	fQ = m.G1
	if fQ == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	f0 = m.G1
	if f0 == 1 {
		q = ao
		r = a1
		s = a5
		t = a3
		u = a4
		v = 5
		goto b
	}
	h = cg
	goto ad
bw:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 20
	fs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(P)))
	fu = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ap = ft
	E = fx
	aq = fu
	ca = fv
	cb = fw
	goto bx
bM:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = z
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a9
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 20
	cg = 0
	goto p
by:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	cc = fE
	goto bz
bA:
	m.StepsLeft = b - 1
	fG = Fn3564(m, aq)
	a = m.M
	b = m.StepsLeft
	a7 = fG
	a8 = base.B2i32(uint32(E) <= uint32(ap))
	goto bB
bC:
	if a8 != 0 {
		bb = ap
		goto o
	}
	a9 = base.B2i32(uint32(a7) < 3)
	goto bD
bF:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if fJ == 47 {
		bb = z
		goto o
	}
	ba = 1
	goto bG
bH:
	m.StepsLeft = b - 1
	fM = Fn3608(m, z, E, aq)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bM
	}
	ce = fM
	goto bI
bJ:
	as = z + ce
	fP = base.B2i32(uint32(as) < uint32(E))
	if uint32(as) < uint32(E) {
		z = as
		cd = fP
		goto bE
	}
	cf = as
	goto bK
bL:
	cg = bb
	goto p
ae:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ch)
	f3 = base.B2i32(uint32(h) < uint32(g))
	if uint32(h) < uint32(g) {
		goto bN
	}
	ci = aa
bO:
	at = ci
	au = ch
	F = f2
	R = f3
	goto af
bN:
	ci = 511
	goto bO
ag:
	cj = 0
	f5 = m.G1
	if f5 == 2 {
		goto bP
	}
	S = l
	T = n
	bd = at
bQ:
	gd = m.G1
	if gd == 2 {
		goto bR
	}
	be = cj
bS:
	gk = m.G1
	gl = m.G1
	if gl != 0 {
		goto bT
	}
	ck = base.B2i32(S == -2)
bU:
	if gk|ck == 0 {
		goto bV
	}
bW:
	gn = m.G1
	cl = 0
	if base.B2i32(gn == cl)|base.B2i32(be == cl) != 0 {
		goto bX
	}
	bf = S
bY:
	gr = m.G1
	if gr == 0 {
		goto bZ
	}
	av = bf
b0:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(be == 1) != 0 {
		goto b1
	}
	cn = av
b2:
	gv = m.G1
	if gv == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gF = m.G1
	if gF == 1 {
		q = h
		r = at
		s = au
		t = F
		u = R
		v = 6
		goto b
	}
	bi = bh
	goto ah
bP:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(bc)))
	gb = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	S = ga
	T = gb
	bd = gc
	goto bQ
q:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = cp
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = co
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bd
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 12
	bh = 0
	goto e
bR:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	be = gj
	goto bS
bT:
	ck = cj
	goto bU
bV:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if gm != 47 {
		av = S
		goto b0
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	gp = Fn9743(m, T, bd)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		co = S
		cp = 0
		goto q
	}
	bf = gp
	goto bY
bZ:
	bh = bf
	goto e
b1:
	m.StepsLeft = b - 1
	gt = Fn9720(m, av, T)
	a = m.M
	b = m.StepsLeft
	cm = 1
	gu = m.G1
	if gu == cm {
		co = av
		cp = cm
		goto q
	}
	cn = gt
	goto b2
b3:
	bh = cn
	goto e
ai:
	G = bi
	goto aj
ak:
	if G != 0 {
		bl = G
		H = au
		goto i
	}
	gI = *(*int32)(unsafe.Add(a, _consts[68]))
	cq = base.B2i32(gI == 20)
	if cq != 0 {
		bj = cq
		goto al
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	k = -1
	goto a
am:
	m.StepsLeft = b - 1
	gK = Fn9727(m, l, n, j, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		q = h
		r = G
		s = bj
		t = F
		u = R
		v = 7
		goto b
	}
	bk = gK
	goto an
ao:
	if bk == 0 {
		goto b4
	}
	ct = G
b5:
	*(*int32)(unsafe.Add(a, _consts[68])) = 20
	cu = ct
	cv = -1
	goto ap
b4:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cs = base.B2i32(cr&61440 == 16384)
	if cr&61440 == 16384 {
		bl = cs
		H = 0
		goto i
	}
	ct = cs
	goto b5
aq:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	if H != 0 {
		k = H
		goto a
	}
	if R != 0 {
		D = h
		a1 = bl
		a2 = H
		a3 = F
		a4 = R
		goto h
	}
	goto ar
as:
	m.G0 = j + 144
	m.StepsLeft = b
	return k
}
func Fn4591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bS, bT, bU, bV, bW, j, bX, bY, bZ, b0, b1, b2, b3, e, v int32
	var w, k, aP, aQ, aR, b4, b5, b6, b7, b8, b9, ca, f, cb, cc, ah int32
	var ai, aS, aj, aT, cd, K, aU, ce, A, cf, cg, aV, ch, ci, cj, ck int32
	var aW, cl, aX, cm, aY, aZ, cn, c, L, x, co, B, cp, a0, N, ak int32
	var O, cq, P, Q, al, a1, a2, a3, R, am, an, ao, cr, y, ap, a4 int32
	var a5, a6, aq, cs, ct, a7, a8, cu, a9, ar, S, z, as, l, T, cv int32
	var ba, cw, cx, g, cy, cz, cA, cB, cC, cD, cE, bb, cF, cG, d, bc int32
	var cH, cI, at, cJ, cK, cL, cM, cN, cO, cP, cQ, bd, cR, be, cS, au int32
	var cT, bf, cU, cV, cW, cX, cY, cZ, c0, bg, c1, c2, c3, bh, bi, c4 int32
	var h, c5, C, c6, c7, D, c8, E, c9, da, db, dc, dd, U, de, df int32
	var dg, dh, V, bj, bk, bl, di, dj, dk, dl, dm, dn, do, bm, dp, dq int32
	var bn, bo, bp, bq, dr, br, bs, bt, ds, dt, du, av, bu, aw, ax, ay int32
	var bv, bw, az, dv, bx, dw, dx, dy, dz, dA, dB, dC, dD, W, dE, dF int32
	var dG, by, dH, aA, dI, dJ, X, bz, dK, bA, bB, bC, bD, aB, aC, aD int32
	var dL, dM, dN, dO, dP, bE, bF, aE, F, i, G, H, dQ, dR, aF, dS int32
	var bG, aG, aH, bH, dT, I, dU, dV, Y, dW, dX, dY, dZ, Z, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, aI, d8, d9, ea, eb, ec, ed, ee, bI, ef int32
	var bJ, eg, aJ, eh, bK, ei, ej, ek, el, em, en, eo, bL, ep, eq, er int32
	var es, et, eu, ev, aa, aK, aL, aM, aN, aO, ew, ex, ey, ez, eA, eB int32
	var eC, eD, ab, ac, ad, ae, af, ag, eE, bM, bN, bO, bP, bQ, bR, eF int32
	var eG, eH, n, o, p, q, r, s, t, eI, eJ, eK, eL, eM, eN, u int32
	var eO, eP, eQ int32
	J = 0
	bS = m.G1
	if bS == 2 {
		goto j
	}
	e = l0
	v = l1
	w = l2
	k = l3
	aP = J
	aQ = J
	aR = J
k:
	b4 = m.G1
	if b4 == 2 {
		goto l
	}
	f = J
m:
	cb = m.G1
	if cb == 0 {
		goto n
	}
	c = aP
	L = aQ
	x = aR
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	B = L
q:
	cp = m.G1
	if cp == 0 {
		goto r
	}
	R = v
	am = w
	an = B
	ao = x
s:
	cr = m.G1
	if cr == 0 {
		goto t
	}
	S = R
	z = am
	as = k
	l = an
	T = ao
u:
	cv = m.G1
	ba = 0
	if base.B2i32(cv == ba)|base.B2i32(f == ba) != 0 {
		goto v
	}
	g = as
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
y:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	h = S
A:
	c5 = m.G1
	if c5 != 0 {
		goto B
	}
	C = base.B2i32(h == 0)
C:
	c6 = m.G1
	if c6 == 0 {
		goto D
	}
	D = e
E:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	aA = C
G:
	dI = m.G1
	if dI == 0 {
		goto H
	}
	X = D
	bz = aA
I:
	dK = m.G1
	if dK == 0 {
		goto J
	}
	aB = z
	aC = g
	aD = bz
K:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	dN = m.G1
	if dN == 0 {
		goto N
	}
	bE = aB
	bF = aC
O:
	aE = X
	F = bE
	i = bF
	G = l
	H = aD
P:
	dQ = m.G1
	if dQ == 0 {
		goto Q
	}
	Z = aE
R:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	ev = m.G1
	if ev == 0 {
		goto U
	}
	aa = Z
	aK = h
	aL = F
	aM = i
	aN = G
	aO = H
V:
	ew = m.G1
	if ew == 0 {
		goto W
	}
X:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
ab:
	ab = aa
	ac = aK
	ad = aL
	ae = aM
	af = aN
	ag = aO
c:
	eE = m.G1
	if eE == 0 {
		goto ac
	}
	bM = ab
	bN = ac
	bO = ad
	bP = ae
	bQ = af
	bR = ag
ad:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	eH = m.G1
	if eH == 0 {
		goto ag
	}
	m.StepsLeft = b
	return
j:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bX
	v = b3
	w = bY
	k = bZ
	aP = b0
	aQ = b1
	aR = b2
	goto k
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = t
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 28
	m.StepsLeft = b
	return
l:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	f = ca
	goto m
n:
	cc = m.G0
	ah = cc + -64
	m.G0 = ah
	ai = 0
	aS = *(*int32)(unsafe.Add(a, _consts[60]))
	if aS == ai {
		goto ah
	}
	K = aS
ai:
	if K != 0 {
		goto aj
	}
ak:
	A = K
g:
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if cf == 1 {
		goto al
	}
am:
	if A == 0 {
		goto an
	}
	aW = A + 328
ao:
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cl
ap:
	aY = A
	aZ = aX
aq:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+16))))
	c = ah
	L = cn & 64
	x = aY
	goto o
ar:
	cm = *(*int32)(unsafe.Add(a, uint32(K+328)))
	aY = ce
	aZ = cm
	goto aq
ah:
	aj = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aj
	if aj == 0 {
		A = ai
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if aT == 0 {
		A = ai
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	K = cd
	goto ai
aj:
	aU = *(*int32)(unsafe.Add(a, _consts[61]))
	ce = base.B2i32(aU == 0)
	if aU == 0 {
		goto ar
	}
	goto ak
al:
	cg = *(*int32)(unsafe.Add(a, _consts[70]))
	aV = cg + 616
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ch != 0 {
		aW = aV
		goto ao
	}
	goto am
an:
	ci = *(*int32)(unsafe.Add(a, _consts[70]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+32)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+328)))
	aX = ck
	goto ap
p:
	if L != 0 {
		bM = e
		bN = v
		bO = w
		bP = k
		bQ = L
		bR = x
		goto ad
	}
	B = base.B2i32(e == 0)
	goto q
r:
	if B != 0 {
		ab = e
		ac = v
		ad = w
		ae = k
		af = B
		ag = x
		goto c
	}
	if e&3 != 0 {
		ab = e
		ac = v
		ad = w
		ae = k
		af = B
		ag = x
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a0 != 0 {
		P = a0
		Q = x
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ak = 0
	if N == ak {
		P = ak
		Q = N
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if O == 0 {
		P = ak
		Q = O
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O+12)))
	P = cq
	Q = O
d:
	al = P + 156
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	a3 = c + 40
	*(*int32)(unsafe.Add(a, uint32(al))) = a3
	R = base.B2i32(k == a2)
	am = a3
	an = a1
	ao = Q
	goto s
t:
	if R != 0 {
		aa = e
		aK = R
		aL = am
		aM = k
		aN = an
		aO = ao
		goto V
	}
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	a4 = 12
	a5 = *(*int32)(unsafe.Add(a, uint32(y+a4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aq = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	cs = *(*int32)(unsafe.Add(a, uint32(aq+44)))
	ct = *(*int32)(unsafe.Add(a, uint32(a6+a4)))
	a7 = base.B2i32(cs != ct)
	if a7 == ap {
		goto as
	}
	a9 = a7
	ar = ap
at:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	S = a9
	z = a5
	as = ar
	l = y
	T = aq
	goto u
as:
	a8 = aq + 48
	cu = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = a8
	ar = cu
	goto at
v:
	m.StepsLeft = b - 1
	cw = Fn4592(m, 24600)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		n = e
		o = S
		p = z
		q = as
		r = l
		s = T
		t = 0
		goto a
	}
	g = cw
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	goto y
z:
	cA = m.G1
	if cA == 2 {
		goto au
	}
	d = g
	bc = 0
av:
	cH = m.G0
	cI = m.G1
	if cI != 0 {
		goto aw
	}
	at = cH
ax:
	cJ = m.G1
	cK = m.G1
	if cK == 2 {
		goto ay
	}
	bd = 0
az:
	if base.B2i32(cJ == 0)|base.B2i32(bd == 0) != 0 {
		goto aA
	}
	bf = d
aB:
	cU = m.G1
	if cU == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = 1
	c4 = m.G1
	if c4 == bi {
		n = e
		o = S
		p = z
		q = g
		r = l
		s = T
		t = bi
		goto a
	}
	h = bh
	goto A
aD:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = d
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	bh = 0
	goto h
au:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(bb)))
	cG = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	d = cF
	bc = cG
	goto av
aw:
	at = bc
	goto ax
ay:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bd = cQ
	goto az
aA:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	switch cR {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	case 3:
		goto aG
	}
	m.StepsLeft = b - 1
	Fn9753(m, 16982940, 16908789, 108, 16851700)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cT = m.G1
	if cT == 1 {
		goto aD
	}
	bf = au
	goto aB
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[75])) = d
	m.StepsLeft = b - 1
	Fn9862(m, d)
	a = m.M
	b = m.StepsLeft
	au = -1
	goto e
aG:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = 2
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	au = cS
	goto e
aF:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = 2
	be = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = be
	au = be
	goto e
aC:
	m.G0 = at
	bh = bf
	goto h
B:
	C = T
	goto C
D:
	if C != 0 {
		X = e
		bz = C
		goto I
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = c7
	goto E
F:
	E = 0
	c9 = m.G1
	if c9 == 2 {
		goto aH
	}
	V = D
	bj = E
	bk = E
	bl = E
aI:
	di = m.G1
	if di == 2 {
		goto aJ
	}
	bm = E
aK:
	dp = m.G1
	dq = m.G1
	if dq != 0 {
		goto aL
	}
	bn = 12
	bo = *(*int32)(unsafe.Add(a, uint32(V+bn)))
	bp = 16
	bq = bo + bp
	dr = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+bp)))
	ds = *(*int32)(unsafe.Add(a, uint32(bt+44)))
	dt = *(*int32)(unsafe.Add(a, uint32(bs+bn)))
	if ds == dt {
		goto aM
	}
	av = br
aN:
	bu = *(*int32)(unsafe.Add(a, uint32(bo+20)))
	aw = dr
	ax = bu
	ay = av
	bv = base.B2i32(av == bu)
aO:
	if bv != 0 {
		goto aP
	}
	bw = 1
aQ:
	az = 0
	dv = m.G1
	if base.B2i32(dv == az)|base.B2i32(bm == az) != 0 {
		goto aR
	}
	bx = az
aS:
	if bx != 0 {
		goto aT
	}
aU:
	dx = m.G1
	if dx == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		n = D
		o = h
		p = z
		q = g
		r = l
		s = C
		t = 2
		goto a
	}
	aA = by
	goto G
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(U)))
	df = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = de
	bj = dh
	bk = df
	bl = dg
	goto aI
aW:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aw
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	by = 0
	goto i
aJ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bm = do
	goto aK
aL:
	aw = bj
	ax = bk
	ay = bl
	bv = E
	goto aO
aM:
	du = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	av = du
	goto aN
aP:
	bw = dp
	goto aQ
aR:
	bx = bw
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn9092(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aW
	}
	goto aU
aV:
	by = aw
	goto i
H:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = D
	F = z
	i = g
	G = dJ
	H = aA
	goto P
J:
	bA = c + 8
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bA
	bB = *(*int32)(unsafe.Add(a, _consts[60]))
	if bB != 0 {
		goto aX
	}
	bC = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bC
	bD = bC
aY:
	aB = bD
	aC = bA
	aD = 0
	goto K
aX:
	bD = bB
	goto aY
L:
	m.StepsLeft = b - 1
	Fn4593(m, X)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		n = X
		o = h
		p = aB
		q = aC
		r = l
		s = aD
		t = 3
		goto a
	}
	goto M
N:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bE = dP
	bF = dO
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = F
	dR = m.G0
	aF = dR - 16
	m.G0 = aF
	if i == 0 {
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, _consts[70]))
	if dS != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn9849(m, i)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = aF + 16
	dX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	if h == 0 {
		ab = aE
		ac = h
		ad = F
		ae = i
		af = G
		ag = H
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = dZ
	goto R
aZ:
	bG = *(*int32)(unsafe.Add(a, _consts[60]))
	if bG == 0 {
		goto a0
	}
	I = bG
a1:
	if I == 0 {
		Y = I
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, _consts[61]))
	if dU != 0 {
		Y = I
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn4538(m, dV, i)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	dW = Fn4448(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, dW, i)
	a = m.M
	b = m.StepsLeft
	goto f
a0:
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	aH = 0
	if aG == aH {
		Y = aH
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if bH == 0 {
		Y = aH
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	I = dT
	goto a1
S:
	d1 = m.G1
	if d1 == 2 {
		goto a2
	}
	aI = Z
a3:
	d8 = m.G1
	if d8 == 2 {
		goto a4
	}
	bI = 0
a5:
	ef = m.G1
	if ef == 0 {
		goto a6
	}
	aJ = aI
a7:
	eh = m.G1
	bK = 0
	if base.B2i32(eh == bK)|base.B2i32(bI == bK) != 0 {
		goto a8
	}
a9:
	ej = m.G1
	if ej == 0 {
		goto ba
	}
bb:
	eu = m.G1
	if eu == 1 {
		n = Z
		o = h
		p = F
		q = i
		r = G
		s = H
		t = 4
		goto a
	}
	goto T
a2:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aI = d7
	goto a3
bc:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bL
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = aJ
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bL
	goto bb
a4:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bI = ee
	goto a5
a6:
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	*(*int32)(unsafe.Add(a, uint32(bJ+16))) = H
	eg = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	aJ = eg
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn9661(m, aJ)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ex = *(*int32)(unsafe.Add(a, _consts[60]))
	if ex == 0 {
		goto bd
	}
be:
	goto X
bd:
	ey = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	goto be
Y:
	m.StepsLeft = b - 1
	Fn4593(m, aa)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		n = aa
		o = aK
		p = aL
		q = aM
		r = aN
		s = aO
		t = 5
		goto a
	}
	goto Z
aa:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	goto ab
ac:
	m.G0 = c - -64
	m.StepsLeft = b
	return
ae:
	m.StepsLeft = b - 1
	Fn4013(m, 16937669, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		n = bM
		o = bN
		p = bO
		q = bP
		r = bQ
		s = bR
		t = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, c, d, ah int32
	var f, k, ai, bd, be, bf, bg, bh, bi, bj, l, bk, bl, aj, bm, ak int32
	var g, bn, al, K, u, am, an, L, ao, N, v, ap, aq, w, O, ar int32
	var bo, n, as, bp, at, au, P, x, av, aw, Q, ax, R, y, ay, az int32
	var z, aA, A, B, S, aB, aC, bq, T, br, aD, bs, U, C, aE, aF int32
	var V, aG, W, D, aH, aI, E, X, aJ, bt, o, p, q, r, aK, aL int32
	var aM, aN, h, bu, aO, aP, aQ, bv, aR, Y, Z, aa, aS, bw, bx, by int32
	var bz, bA, ab, aT, bB, ac, F, bC, aU, aV, ad, bD, aW, bE, bF, aX int32
	var aY, bG, ae, bH, bI, bJ, bK, bL, af, aZ, bM, ag, s, bN, G, bO int32
	var bP, a0, bQ, a1, bR, t, bS, bT, bU, bV, bW, H, I, J, bX, bY int32
	var bZ, b0, b1, b2, i, b3, b4, b5 int32
	_ = bm
	j = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	d = l1
	ah = j
	f = j
	k = j
	ai = j
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	l = j
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	aK = d
	aL = ah
	aM = f
	aN = k
	h = ai
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	aR = aK
	Y = aL
	Z = aM
	aa = aN
o:
	aS = aR
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto q
	}
	F = aS
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	ad = F
t:
	bD = m.G1
	aW = 0
	if base.B2i32(bD == aW)|base.B2i32(l == aW) != 0 {
		goto u
	}
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	ae = ad
d:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	s = ae
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	G = c
A:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	a1 = G
C:
	bR = m.G1
	if bR == 0 {
		goto a
	}
	t = a1
D:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
F:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
a:
	bW = m.G1
	if bW == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a7
	d = bc
	ah = a8
	f = a9
	k = ba
	ai = bb
	goto i
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = J
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	m.StepsLeft = b
	return
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	l = bj
	goto k
l:
	bl = m.G0
	aj = bl - 16
	m.G0 = aj
	if uint32(d) <= 8191 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, _consts[76]))
	if n == 0 {
		A = f
		B = k
		goto e
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = as
	if as < n {
		goto K
	}
	P = 0 - n
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	av = x - P
	if uint32(x) < uint32(av) {
		goto M
	}
	aw = av
N:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == Q {
		goto O
	}
	ax = Q
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if x != Q {
		goto L
	}
	R = c + 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(R)))
	ay = y - P
	if uint32(ay) <= uint32(y) {
		goto R
	}
	az = 0
S:
	z = *(*int32)(unsafe.Add(a, uint32(R)))
	if y == z {
		goto T
	}
	aA = z
U:
	*(*int32)(unsafe.Add(a, uint32(R))) = aA
	if y != z {
		goto Q
	}
	A = z
	B = P
e:
	if d == 0 {
		goto V
	}
	S = d
	aB = A
	aC = B
W:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S + bq
	T = c + 4
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	aD = S + br
	*(*int32)(unsafe.Add(a, uint32(T))) = aD
	o = aD
	p = T
	q = aB
	r = aC
c:
	aK = o
	aL = p
	aM = q
	aN = r
	h = aj
	goto m
V:
	bs = base.B2i32(d == 0)
	if d == 0 {
		o = d
		p = bs
		q = A
		r = B
		goto c
	}
	U = 0 - d
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = C - U
	if uint32(C) < uint32(aE) {
		goto Y
	}
	aF = aE
Z:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == V {
		goto aa
	}
	aG = V
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if C != V {
		goto X
	}
	W = c + 4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(W)))
	aH = D - U
	if uint32(aH) <= uint32(D) {
		goto ad
	}
	aI = 0
ae:
	E = *(*int32)(unsafe.Add(a, uint32(W)))
	X = base.B2i32(E == D)
	if E == D {
		goto af
	}
	aJ = E
ag:
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	bt = base.B2i32(X == 0)
	if X == 0 {
		goto ac
	}
	o = bt
	p = X
	q = U
	r = E
	goto c
J:
	bm = 18721220
	ak = *(*int32)(unsafe.Add(a, _consts[76]))
	g = ak + d
	*(*int32)(unsafe.Add(a, _consts[76])) = g
	bn = base.B2i32(4294950912 < uint32(g+-8192))
	if 4294950912 < uint32(g+-8192) {
		o = bn
		p = ak
		q = f
		r = k
		goto c
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = al
	if al < g {
		S = g
		aB = f
		aC = k
		goto W
	}
	K = 0 - g
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	am = u - K
	if uint32(u) < uint32(am) {
		goto ai
	}
	an = am
aj:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == L {
		goto ak
	}
	ao = L
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if u != L {
		goto ah
	}
	N = c + 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	ap = v - K
	if uint32(ap) <= uint32(v) {
		goto an
	}
	aq = 0
ao:
	w = *(*int32)(unsafe.Add(a, uint32(N)))
	O = base.B2i32(w == v)
	if w == v {
		goto ap
	}
	ar = w
aq:
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	bo = base.B2i32(O == 0)
	if O == 0 {
		goto am
	}
	o = bo
	p = O
	q = K
	r = w
	goto c
ai:
	an = 0
	goto aj
ak:
	ao = an
	goto al
an:
	aq = ap
	goto ao
ap:
	ar = aq
	goto aq
K:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + bp
	at = c + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + n
	A = f
	B = au
	goto e
M:
	aw = 0
	goto N
O:
	ax = aw
	goto P
R:
	az = ay
	goto S
T:
	aA = az
	goto U
Y:
	aF = 0
	goto Z
aa:
	aG = aF
	goto ab
ad:
	aI = aH
	goto ae
af:
	aJ = aI
	goto ag
n:
	if l2 == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = c + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	bv = base.B2i32(uint32(aO) <= uint32(aQ))
	if uint32(aO) <= uint32(aQ) {
		goto a
	}
	aR = bv
	Y = aP
	Z = c + 16
	aa = c + 1340
	goto o
q:
	bx = *(*int32)(unsafe.Add(a, _consts[77]))
	if base.B2i32(bx != 0) == 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if by&8 != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[70]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+608)))
	if bA != 0 {
		goto a
	}
	ab = 0
	aT = *(*int32)(unsafe.Add(a, _consts[77]))
	if aT == ab {
		ac = ab
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aT+168)))
	if bB != 0 {
		ac = ab
		goto f
	}
	ac = 1
f:
	F = base.B2i32(ac == 0)
	goto r
s:
	if F != 0 {
		ae = F
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	aV = base.B2i32(aU == 0)
	if aU == 0 {
		ae = aV
		goto d
	}
	ad = aV
	goto t
u:
	m.StepsLeft = b - 1
	Fn4497(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		H = c
		I = ad
		J = 0
		goto b
	}
	goto v
w:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	bG = base.B2i32(uint32(aY) < uint32(aX))
	if uint32(aY) < uint32(aX) {
		aS = bG
		goto p
	}
	goto a
x:
	bI = *(*int32)(unsafe.Add(a, _consts[70]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+608)))
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bK&8 != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[77]))
	if base.B2i32(bL != 0) == 0 {
		goto a
	}
	af = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[77]))
	if aZ == af {
		ag = af
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aZ+168)))
	if bM != 0 {
		ag = af
		goto g
	}
	ag = 1
g:
	s = ag
	goto y
z:
	if s != 0 {
		t = c
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	G = h + 8
	goto A
B:
	m.StepsLeft = b - 1
	bP = Fn8105(m, 2559, G)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bQ = m.G1
	if bQ == a0 {
		H = G
		I = s
		J = a0
		goto b
	}
	a1 = bP
	goto C
E:
	m.StepsLeft = b - 1
	Fn4497(m, t)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		H = t
		I = s
		J = 2
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn4558(m, t, 512)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		H = t
		I = s
		J = 3
		goto b
	}
	goto a
H:
	m.G0 = h + 16
	goto I
}
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ab, ac, ad, ae, af, p, ag, ah, ai, aj, b, C, D, v, ak, al int32
	var am, an, ao, ap, aq, w, ar, E, x, f, as, at, au, av, aw, ax int32
	var F, G, c, q, r, ay, H, y, az, I, aA, aB, g, aC, aD, aE int32
	var aF, aG, aH, J, e, aI, aJ, aK, aL, aM, aN, z, s, aO, A, K int32
	var aP, L, B, aQ, N, aR, aS, h, aT, aU, aV, aW, aX, aY, O, i int32
	var aZ, a0, a1, a2, a3, a4, P, a5, a6, Q, a7, a8, t, R, j, a9 int32
	var ba, bb, bc, bd, S, T, k, be, bf, bg, bh, bi, bj, U, l, bk int32
	var bl, bm, bn, bo, bp, V, n, bq, br, bs, bt, bu, bv, W, o, bw int32
	var bx, by, bz, bA, bB, X, Y, Z, aa, bC, bD, bE, bF, bG, bH, u int32
	var bI, bJ, bK int32
	ab = m.G1
	if ab == 2 {
		goto x
	}
	b = l0
	C = l1
	D = l2
	v = l3
y:
	ak = m.G1
	if ak == 2 {
		goto z
	}
	w = 0
A:
	ar = m.G1
	if ar == 0 {
		goto B
	}
	c = C
	q = D
	r = v
C:
	ay = m.G1
	if q != 0 {
		goto D
	}
	H = 1
E:
	y = 0
	az = m.G1
	if base.B2i32(az == y)|base.B2i32(w == y) != 0 {
		goto F
	}
	I = y
G:
	if I != 0 {
		goto H
	}
I:
	aB = m.G1
	if aB == 0 {
		goto J
	}
	A = q
	K = r
K:
	aP = m.G1
	if aP == 0 {
		goto L
	}
	B = K
M:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto N
	}
a:
	aS = m.G1
	if aS == 0 {
		goto O
	}
P:
	m.StepsLeft = d
	return
x:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b = ag
	C = ah
	D = ai
	v = aj
	goto y
l:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aa
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Z
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	m.StepsLeft = d
	return
z:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	w = aq
	goto A
B:
	E = 4
	x = *(*int32)(unsafe.Add(a, uint32(v+E)))
	f = *(*int32)(unsafe.Add(a, uint32(b+E)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as&31 != 30 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if at == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	av = *(*int32)(unsafe.Add(a, uint32(au+36)))
	if av == x {
		goto m
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if aw&128 == 0 {
		F = f
		goto Q
	}
m:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	F = ax
Q:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = F
b:
	G = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c = x
	q = base.B2i32(G == 0)
	r = G
	goto C
D:
	H = ay
	goto E
F:
	I = H
	goto G
H:
	m.StepsLeft = d - 1
	Fn7980(m, r, c)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		Y = q
		Z = r
		aa = 0
		goto l
	}
	goto I
J:
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC&31 != 30 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aD == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+36)))
	if aF == c {
		goto n
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aG&128 == 0 {
		J = g
		goto R
	}
n:
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	J = aH
R:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = J
c:
	e = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if e == 0 {
		s = e
		goto d
	}
	if e&3 != 0 {
		s = e
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI&31 != 30 {
		s = e
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aJ == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+36)))
	if aL == c {
		goto o
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aM&128 == 0 {
		z = e
		goto S
	}
o:
	aN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	z = aN
S:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = z
	s = z
d:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b+78))))
	A = aO & 2
	K = s
	goto K
L:
	if A != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if L == 0 {
		goto a
	}
	B = L
	goto M
N:
	m.StepsLeft = d - 1
	Fn7979(m, B, 2590, c)
	a = m.M
	d = m.StepsLeft
	N = 1
	aR = m.G1
	if aR == N {
		Y = A
		Z = B
		aa = N
		goto l
	}
	goto a
O:
	h = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if h == 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT&31 != 30 {
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aU == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+36)))
	if aW == c {
		goto p
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aX&128 == 0 {
		O = h
		goto T
	}
p:
	aY = *(*int32)(unsafe.Add(a, uint32(h+8)))
	O = aY
T:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = O
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if i == 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aZ&31 != 30 {
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if a0 == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+36)))
	if a2 == c {
		goto q
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if a3&128 == 0 {
		P = i
		goto U
	}
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	P = a4
U:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = P
f:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+77))))
	if a5 == 1 {
		goto V
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if k == 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be&31 != 30 {
		goto g
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if bf == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+36)))
	if bh == c {
		goto s
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bi&128 == 0 {
		U = k
		goto W
	}
s:
	bj = *(*int32)(unsafe.Add(a, uint32(k+8)))
	U = bj
W:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = U
g:
	l = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if l == 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk&31 != 30 {
		goto h
	}
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if bl == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+36)))
	if bn == c {
		goto t
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bo&128 == 0 {
		V = l
		goto X
	}
t:
	bp = *(*int32)(unsafe.Add(a, uint32(l+8)))
	V = bp
X:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = V
h:
	n = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if n == 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if bq&31 != 30 {
		goto i
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if br == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n&-65536)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+36)))
	if bt == c {
		goto u
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bu&128 == 0 {
		W = n
		goto Y
	}
u:
	bv = *(*int32)(unsafe.Add(a, uint32(n+8)))
	W = bv
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
i:
	o = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if o == 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw&31 != 30 {
		goto j
	}
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if bx == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(o&-65536)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+36)))
	if bz == c {
		goto v
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bA&128 == 0 {
		X = o
		goto Z
	}
v:
	bB = *(*int32)(unsafe.Add(a, uint32(o+8)))
	X = bB
Z:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = X
j:
	goto P
V:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+72))))
	Q = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	t = a7
	R = a6 + Q
aa:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if j == 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9&31 != 30 {
		goto k
	}
	if a8&Q == 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+36)))
	if bb == c {
		goto w
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bc&128 == 0 {
		S = j
		goto ab
	}
w:
	bd = *(*int32)(unsafe.Add(a, uint32(j+8)))
	S = bd
ab:
	*(*int32)(unsafe.Add(a, uint32(t))) = S
k:
	T = R - 1
	if T != 0 {
		t = t + 4
		R = T
		goto aa
	}
	goto r
	goto r
}
func Fn5069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bA, bB, bC, bD, bE, z, bF, bG, bH, bI, n, ad, aJ, ae, bJ int32
	var bK, bL, bM, bN, bO, bP, A, bQ, bR, af, j, bS, aK, ag, bT, bU int32
	var bV, bW, bX, ah, bY, bZ, b0, d, aL, aM, b1, b2, b3, b4, b5, b6 int32
	var b7, o, b8, b9, aN, B, k, ca, cb, cc, p, cd, aO, ce, aP, cf int32
	var cg, ai, ch, q, ci, aQ, cj, aR, ck, aj, cl, C, cm, cn, co, aS int32
	var cp, cq, aT, D, aU, cr, cs, ct, aV, cu, E, F, G, cv, cw, cx int32
	var cy, cz, cA, ak, cB, cC, cD, aW, cE, al, cF, aX, cG, aY, H, I int32
	var cH, cI, aZ, cJ, r, cK, cL, am, cM, cN, cO, cP, cQ, cR, h, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, an, a0, s, a1, J, ao, ap, K, c0 int32
	var c1, c2, c3, c4, c5, c6, t, c7, a2, a3, aq, c, c8, a4, c9, da int32
	var L, db, a5, a6, dc, ar, N, O, dd, de, P, u, v, w, x, df int32
	var a7, dg, dh, di, y, as, a8, a9, at, dj, ba, Q, R, dk, dl, dm int32
	var au, dn, do, dp, dq, dr, bb, ds, dt, bc, bd, du, dv, dw, dx, dy int32
	var dz, dA, be, dB, dC, S, dD, av, bf, dE, dF, aw, ax, T, dG, bg int32
	var dH, dI, ay, dJ, bh, dK, dL, bi, U, dM, dN, dO, dP, dQ, dR, dS int32
	var bj, dT, dU, dV, az, dW, bk, f, dX, dY, aA, bl, bm, dZ, d0, aB int32
	var aC, l, bn, bo, V, aD, bp, e, bq, br, bs, bt, d1, bu, bv, bw int32
	var d2, aE, aF, d3, d4, d5, bx, d6, W, X, Y, Z, aa, ab, d7, d8 int32
	var d9, ea, eb, ec, i, ed, ee, ef, by, eg, bz, eh, aG, aH, aI, ei int32
	var ej, ek, el, em, en, ac, eo, ep, eq int32
	g = 0
	bA = m.G1
	if bA == 2 {
		goto l
	}
	n = l0
	ad = l1
	aJ = g
	ae = g
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	A = g
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	j = aJ
q:
	bS = m.G1
	aK = 0
	if base.B2i32(bS == aK)|base.B2i32(A == aK) != 0 {
		goto r
	}
	al = n
s:
	cF = m.G1
	if cF == 0 {
		goto t
	}
	H = al
	I = ae
u:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(A == 1) != 0 {
		goto v
	}
	r = H
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	am = I
y:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(A == 2) != 0 {
		goto z
	}
	bz = r
A:
	eh = m.G1
	if eh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = bF
	ad = bI
	aJ = bG
	ae = bH
	goto m
c:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aI
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aH
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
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
	A = bP
	goto o
p:
	bR = m.G0
	af = bR - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = n
	j = af
	goto q
r:
	ag = 0
	bT = m.G1
	if bT == 2 {
		goto C
	}
	d = n
	aL = ag
	aM = ag
D:
	b1 = m.G1
	if b1 == 2 {
		goto E
	}
	o = ag
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	B = aL
	k = aM
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	p = B
J:
	cd = m.G1
	if p != 0 {
		goto K
	}
	aO = 1
L:
	if aO != 0 {
		goto M
	}
	q = p
N:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(o == 1) != 0 {
		goto O
	}
	aj = d
P:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	C = aj
R:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(o == 2) != 0 {
		goto S
	}
	aS = C
T:
	cp = m.G1
	if cp == 0 {
		goto U
	}
	aT = aS
V:
	D = aT
	aU = q
W:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(o == 3) != 0 {
		goto X
	}
	aV = D
Y:
	cu = m.G1
	if cu == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cE = m.G1
	if cE == 1 {
		aG = n
		aH = ae
		aI = 0
		goto c
	}
	al = aW
	goto s
C:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d = bY
	aL = b0
	aM = bZ
	goto D
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = G
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = E
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = k
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	aW = 0
	goto f
E:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	o = b7
	goto F
G:
	b9 = m.G0
	aN = b9 - 16
	m.G0 = aN
	B = base.B2i32(d == 0)
	k = aN
	goto H
I:
	if B != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb&31 == 5 {
		D = d
		aU = B
		goto W
	}
g:
	cc = *(*int32)(unsafe.Add(a, _consts[79]))
	p = cc
	goto J
K:
	aO = cd
	goto L
M:
	ce = m.G1
	aP = 0
	if base.B2i32(ce == aP)|base.B2i32(o == aP) != 0 {
		goto aa
	}
	ai = p
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
ad:
	q = ai
	goto N
aa:
	m.StepsLeft = b - 1
	cf = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		E = d
		F = p
		G = 0
		goto a
	}
	ai = cf
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[79])) = ai
	goto ad
O:
	aQ = 0
	m.StepsLeft = b - 1
	cj = Fn8763(m, d, q, aQ, aQ, d)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ck = m.G1
	if ck == aR {
		E = d
		F = q
		G = aR
		goto a
	}
	aj = cj
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	C = k + 12
	goto R
S:
	m.StepsLeft = b - 1
	cn = Fn7606(m, C)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		E = C
		F = q
		G = 2
		goto a
	}
	aS = cn
	goto T
U:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aT = cq
	goto V
X:
	m.StepsLeft = b - 1
	cs = Fn4283(m, D)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		E = D
		F = aU
		G = 3
		goto a
	}
	aV = cs
	goto Y
Z:
	m.G0 = k + 16
	aW = aV
	goto f
t:
	aX = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aX))) = al
	cG = *(*int32)(unsafe.Add(a, _consts[80]))
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	H = cG
	I = aY
	goto u
v:
	m.StepsLeft = b - 1
	cI = Fn4459(m, I, H, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cJ = m.G1
	if cJ == aZ {
		aG = H
		aH = I
		aI = aZ
		goto c
	}
	r = cI
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = cL
	goto y
z:
	cN = m.G1
	if cN == 2 {
		goto ae
	}
	an = 0
	a0 = g
	s = ad
	a1 = g
	J = g
	ao = r
	ap = am
	K = g
af:
	c0 = m.G1
	if c0 == 2 {
		goto ag
	}
	t = g
ah:
	c7 = m.G1
	if c7 == 0 {
		goto ai
	}
	aq = a0
	c = a1
aj:
	c8 = m.G1
	a4 = 0
	if base.B2i32(c8 == a4)|base.B2i32(t == a4) != 0 {
		goto ak
	}
	L = an
al:
	db = m.G1
	if db == 0 {
		goto am
	}
	N = aq
	O = s
an:
	dd = m.G1
	if dd == 0 {
		goto ao
	}
	P = L
	u = N
	v = O
	w = J
	x = K
ap:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(t == 1) != 0 {
		goto aq
	}
ar:
	dh = m.G1
	if dh == 0 {
		goto as
	}
	y = P
	as = u
	a8 = v
	a9 = w
	at = x
at:
	dj = m.G1
	if dj == 0 {
		goto au
	}
	Q = a8
	R = a9
av:
	dk = m.G1
	if dk|Q == 0 {
		goto aw
	}
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(t == 2) != 0 {
		goto ax
	}
	bk = as
ay:
	f = bk
az:
	dX = m.G1
	if dX == 0 {
		goto aA
	}
	bp = Q
aB:
	e = y
	bq = f
	br = bp
	bs = R
	bt = at
aC:
	d1 = m.G1
	if d1 == 0 {
		goto aD
	}
	aE = bq
	aF = br
aE:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(t == 3) != 0 {
		goto aF
	}
	bx = e
aG:
	d6 = m.G1
	if d6 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eg = m.G1
	if eg == 1 {
		aG = r
		aH = am
		aI = 2
		goto c
	}
	bz = by
	goto A
ae:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 32
	cR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = cZ
	a0 = cU
	s = cT
	a1 = cV
	J = cW
	ao = cS
	ap = cY
	K = cX
	goto af
b:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ab
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aa
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 32
	by = 0
	goto h
ag:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	t = c6
	goto ah
ai:
	a2 = m.G0
	a3 = a2 - 32
	m.G0 = a3
	aq = a2
	c = a3
	goto aj
ak:
	m.StepsLeft = b - 1
	c9 = Fn5063(m, s)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		W = an
		X = aq
		Y = s
		Z = J
		aa = K
		ab = 0
		goto b
	}
	L = c9
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	a5 = 58
	m.StepsLeft = b - 1
	a6 = Fn9834(m, s, a5)
	a = m.M
	b = m.StepsLeft
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if dc == a5 {
		goto aI
	}
	ar = 0
aJ:
	N = base.B2i32(ar == 0)
	O = ar
	goto an
aI:
	ar = a6
	goto aJ
ao:
	if N != 0 {
		y = L
		as = N
		a8 = O
		a9 = J
		at = K
		goto at
	}
	de = *(*int32)(unsafe.Add(a, _consts[57]))
	P = c + 16
	u = de
	v = O + 1
	w = c + 28
	x = c + 12
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5065(m, v, u, x, P, w)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dg = m.G1
	if dg == a7 {
		W = P
		X = u
		Y = v
		Z = w
		aa = x
		ab = a7
		goto b
	}
	goto ar
as:
	di = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = di
	bq = u
	br = v
	bs = w
	bt = x
	goto aC
au:
	ba = y & 4
	Q = base.B2i32(ba == 0)
	R = ba
	goto av
aw:
	dl = *(*int32)(unsafe.Add(a, _consts[55]))
	f = dl
	goto az
ax:
	au = 0
	dn = m.G1
	if dn == 2 {
		goto aK
	}
	bc = au
	bd = au
aL:
	du = m.G1
	if du == 2 {
		goto aM
	}
	be = au
aN:
	dB = m.G1
	if dB == 0 {
		goto aO
	}
	S = bd
aP:
	dD = m.G1
	if dD == 0 {
		goto aQ
	}
	ax = bc
	T = S
aR:
	dG = m.G1
	bg = 0
	if base.B2i32(dG == bg)|base.B2i32(be == bg) != 0 {
		goto aS
	}
	ay = ax
aT:
	dJ = m.G1
	if dJ == 0 {
		goto aU
	}
	bi = T
aV:
	U = bi
d:
	dM = m.G1
	if dM == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dW = m.G1
	if dW == 1 {
		W = y
		X = as
		Y = Q
		Z = R
		aa = at
		ab = 2
		goto b
	}
	bk = az
	goto ay
aK:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bb)))
	dt = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = dt
	bd = ds
	goto aL
aX:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = T
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ax
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	az = 0
	goto e
aM:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	be = dA
	goto aN
aO:
	dC = *(*int32)(unsafe.Add(a, _consts[19]))
	S = dC
	goto aP
aQ:
	if S != 0 {
		U = S
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[20]))
	if !(0 <= av) {
		ax = av
		T = 0
		goto aR
	}
	bf = av & 16777215
	dE = *(*int32)(unsafe.Add(a, _consts[21]))
	if bf < dE {
		goto aY
	}
	aw = 0
aZ:
	*(*int32)(unsafe.Add(a, _consts[19])) = aw
	az = aw
	goto e
aY:
	dF = *(*int32)(unsafe.Add(a, uint32(bf<<4)+uint32(_consts[22])))
	aw = dF
	goto aZ
aS:
	m.StepsLeft = b - 1
	dH = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aX
	}
	ay = dH
	goto aT
aU:
	if ay < 0 {
		U = T
		goto d
	}
	bh = ay & 16777215
	dK = *(*int32)(unsafe.Add(a, _consts[21]))
	if dK <= bh {
		U = 0
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bh<<4)+uint32(_consts[22])))
	bi = dL
	goto aV
aW:
	az = U
	goto e
aA:
	dY = *(*int32)(unsafe.Add(a, _consts[55]))
	if f == dY {
		goto a0
	}
	aA = *(*int32)(unsafe.Add(a, _consts[81]))
	if aA != 0 {
		aC = aA
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, _consts[82]))
	if bl < 0 {
		aC = aA
		goto i
	}
	bm = bl & 16777215
	dZ = *(*int32)(unsafe.Add(a, _consts[21]))
	if bm < dZ {
		goto a1
	}
	aB = 0
a2:
	*(*int32)(unsafe.Add(a, _consts[81])) = aB
	aC = aB
i:
	l = aC
a3:
	switch l {
	case 0, 2:
		goto j
	default:
	}
	if y&1048576 != 0 {
		V = l
		aD = f
		goto k
	}
	if f == l {
		goto j
	}
	V = l
	aD = f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	bp = V
	goto aB
j:
	if f == l {
		goto a4
	}
	bn = 0
a5:
	if R != 0 {
		goto a6
	}
	bo = bn
a7:
	V = bo
	aD = 0
	goto k
a0:
	l = 0
	goto a3
a1:
	d0 = *(*int32)(unsafe.Add(a, uint32(bm<<4)+uint32(_consts[22])))
	aB = d0
	goto a2
a4:
	bn = f
	goto a5
a6:
	bo = f
	goto a7
aD:
	if e&5 == 1 {
		goto a8
	}
	bu = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu
	bv = 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	bw = e << 4
	d2 = *(*int32)(unsafe.Add(a, uint32(e&3<<(uint(bv)%32))+uint32(_consts[83])))
	aE = c + 12
	aF = d2 | (bw&16384 | (e<<5&4096 | (bw&32768 | int32(uint32(e)>>6)&1)))
	goto aE
a8:
	bu = int32(uint32(e)>>4) & 256
	goto a9
aF:
	m.StepsLeft = b - 1
	d4 = Fn5070(m, ao, ap, aF, e, aE, 438)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		W = e
		X = aE
		Y = aF
		Z = bs
		aa = bt
		ab = 3
		goto b
	}
	bx = d4
	goto aG
aH:
	m.G0 = c + 32
	by = bx
	goto h
B:
	m.G0 = j + 16
	m.StepsLeft = b
	return bz
}
func Fn5137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cH, cI, cJ, cK, cL, z, cM, cN, cO, cP, cQ, cR, A, p, bw int32
	var bx, av, k, cS, cT, cU, cV, cW, cX, cY, d, cZ, c0, aw, W, l int32
	var c1, by, bz, bA, ax, ay, c2, bB, az, c3, c4, c5, c6, c7, aA, c8 int32
	var c9, da, q, bC, aB, db, dc, dd, de, df, dg, dh, aC, di, dj, bD int32
	var bE, dk, aD, aE, dl, bF, aF, dm, dn, w, do, aG, dp, dq, dr, ds int32
	var bG, dt, bH, bI, du, bJ, bK, bL, dv, dw, dx, dy, dz, dA, aH, dB int32
	var dC, dD, aI, dE, aJ, dF, c, bM, dG, bN, X, B, dH, Y, s, aK int32
	var aL, H, I, x, dI, bO, dJ, bP, dK, dL, J, bQ, bR, n, aM, dM int32
	var bS, dN, dO, dP, dQ, dR, dS, dT, o, dU, dV, dW, dX, dY, dZ, d0 int32
	var C, d1, aN, d2, d3, d4, d5, d6, bT, bU, aO, d7, bV, bW, d8, d9 int32
	var ea, eb, Z, ec, bX, ed, ee, aP, ef, eg, eh, ei, aa, ej, ek, el int32
	var bY, em, en, aQ, eo, ep, eq, K, L, er, es, et, eu, ev, bZ, ew int32
	var ex, ey, ez, eA, eB, eC, eD, ab, eE, b0, eF, N, eG, eH, eI, eJ int32
	var eK, O, eL, eM, eN, eO, eP, P, D, b1, b2, aR, eQ, eR, eS, eT int32
	var eU, eV, eW, ac, eX, eY, b3, eZ, e0, aS, t, e1, ad, e2, b4, e3 int32
	var e4, ae, e5, e6, af, e7, e8, b5, e9, aT, fa, fb, fc, aU, aV, aW int32
	var fd, b6, fe, ff, fg, aX, aY, aZ, a0, a1, fh, fi, fj, fk, fl, fm int32
	var Q, fn, fo, fp, fq, fr, ag, ah, u, fs, ft, fu, ai, fv, fw, v int32
	var fx, fy, fz, r, fA, fB, b7, aj, b8, b9, fC, fD, fE, fF, fG, fH int32
	var ca, fI, fJ, a2, a3, fK, fL, fM, fN, fO, fP, fQ, fR, cb, fS, fT int32
	var fU, fV, fW, fX, fY, cc, fZ, f0, f1, f2, f3, ak, f4, cd, ce, f5 int32
	var a4, f6, f7, f8, f9, ga, a5, gb, gc, gd, R, cf, cg, ge, gf, gg int32
	var gh, gi, gj, gk, ch, gl, ci, gm, al, am, gn, cj, a6, gp, gq, y int32
	var gr, a7, ck, gs, cl, cm, gt, gu, gv, gw, gx, gy, a8, gz, gA, gB int32
	var cn, gC, co, cp, a9, gD, cq, ba, bb, bc, bd, gE, gF, an, gG, gH int32
	var gI, E, S, T, U, V, gJ, gK, gL, cr, be, bf, bg, bh, gM, gN int32
	var ao, gO, gP, gQ, bi, ap, aq, ar, as, gR, bj, gS, gT, gU, gV, gW int32
	var cs, gX, gY, ct, cu, gZ, g0, g1, g2, g3, g4, g5, cv, g6, g7, bk int32
	var cw, bl, bm, g8, cx, g9, ha, hb, hc, hd, he, hf, hg, cy, hh, hi int32
	var hj, hk, hl, hm, at, hn, ho, hp, bn, cz, cA, cB, cC, hq, hr, hs int32
	var bo, bp, ht, hu, hv, hw, hx, hy, bq, hz, hA, hB, au, br, bs, hC int32
	var hD, hE, hF, hG, hH, hI, bt, hJ, cD, hK, hL, bu, hM, cE, hN, hO int32
	var cF, cG, hP, hQ, hR, hS, hT, hU, bv, hV, hW, hX, hY, hZ, e, f int32
	var g, h, i, j, h0, h1, h2, h3, h4, h5, F, h6, h7, h8 int32
	_ = fe
	G = 0
	cH = m.G1
	if cH == 2 {
		goto q
	}
	A = l0
	p = l1
	bw = G
	bx = G
	av = G
	k = G
r:
	cS = m.G1
	if cS == 2 {
		goto s
	}
	d = G
t:
	cZ = m.G1
	if cZ == 0 {
		goto u
	}
	W = bw
	l = bx
v:
	c1 = m.G1
	if c1 == 0 {
		goto w
	}
	ay = W
x:
	c2 = m.G1
	bB = 0
	if base.B2i32(c2 == bB)|base.B2i32(d == bB) != 0 {
		goto y
	}
	aJ = p
z:
	dF = m.G1
	if dF == 0 {
		goto A
	}
B:
	c = aJ
	bM = ay
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	X = bM
	B = av
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	H = A
	I = X
	x = B
G:
	dI = m.G1
	if I != 0 {
		goto H
	}
	bO = 1
I:
	if bO != 0 {
		goto J
	}
K:
	dL = m.G1
	if dL == 0 {
		goto L
	}
	n = H
	aM = I
M:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
O:
	eC = m.G1
	if eC == 0 {
		goto P
	}
	ab = aM
Q:
	eE = m.G1
	if ab != 0 {
		goto R
	}
	b0 = 1
S:
	if b0 != 0 {
		goto T
	}
U:
	fr = m.G1
	if fr == 0 {
		goto V
	}
	ag = ab
	ah = x
	u = k
W:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 4) != 0 {
		goto X
	}
	ai = ag
Y:
	fv = m.G1
	if fv == 0 {
		goto Z
	}
	v = ah
aa:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 5) != 0 {
		goto ab
	}
	r = ai
ac:
	fA = m.G1
	fB = m.G1
	if fB != 0 {
		goto ad
	}
	if r < 0 {
		bn = n
		cz = c
		cA = r
		cB = v
		cC = u
		goto ae
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+280))
	aj = b7
	b8 = base.B2i32(b7 == 0)
af:
	if b8 != 0 {
		goto ag
	}
	b9 = 1
ah:
	if b9 != 0 {
		goto ai
	}
aj:
	f3 = m.G1
	if f3 == 0 {
		goto ak
	}
	ak = aj
al:
	f4 = m.G1
	if f4|ak == 0 {
		goto am
	}
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 7) != 0 {
		goto an
	}
	co = c
ao:
	cp = ak
	a9 = co
ap:
	gD = m.G1
	if gD == 0 {
		goto aq
	}
	cq = cp
	ba = a9
	bb = r
	bc = v
	bd = u
ar:
	gE = m.G1
	if gE == 0 {
		goto as
	}
	an = cq
at:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
av:
	gI = m.G1
	if gI == 0 {
		goto aw
	}
	E = an
	S = ba
	T = bb
	U = bc
	V = bd
c:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(d == 9) != 0 {
		goto ax
	}
ay:
	gL = m.G1
	if gL == 0 {
		goto az
	}
	cr = E
	be = S
	bf = T
	bg = U
	bh = V
aA:
	gM = m.G1
	if gM == 0 {
		goto aB
	}
	ao = cr
aC:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
aE:
	gQ = m.G1
	if gQ == 0 {
		goto aF
	}
	bi = ao
	ap = be
	aq = bf
	ar = bg
	as = bh
aG:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 11) != 0 {
		goto aH
	}
aI:
	hl = m.G1
	if hl == 0 {
		goto aJ
	}
	at = bi
aK:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 12) != 0 {
		goto aL
	}
aM:
	hp = m.G1
	if hp == 0 {
		goto aN
	}
	bn = at
	cz = ap
	cA = aq
	cB = ar
	cC = as
ae:
	hq = m.G1
	if hq == 0 {
		goto aO
	}
	bo = bn
	bp = cz
aP:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(d == 13) != 0 {
		goto aQ
	}
aR:
	hZ = m.G1
	if hZ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	cN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cM
	p = cR
	bw = cN
	bx = cO
	av = cP
	k = cQ
	goto r
a:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = j
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = i
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 24
	m.StepsLeft = b
	return 0
s:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	d = cY
	goto t
u:
	c0 = m.G0
	aw = c0 - 288
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+284)) = p
	W = base.B2i32(p == 0)
	l = aw
	goto v
w:
	if W != 0 {
		ax = W
		goto g
	}
	by = p & 3
	if by != 0 {
		ax = by
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = base.B2i32(bz&31 == 5)
	if bz&31 == 5 {
		c = p
		bM = bA
		goto C
	}
	ax = bA
g:
	ay = ax
	goto x
y:
	az = 0
	c3 = m.G1
	if c3 == 2 {
		goto aT
	}
	q = p
	bC = az
	aB = az
aU:
	db = m.G1
	if db == 2 {
		goto aV
	}
	aC = az
aW:
	di = m.G1
	if di == 0 {
		goto aX
	}
	aE = bC
aY:
	dl = m.G1
	bF = 0
	if base.B2i32(dl == bF)|base.B2i32(aC == bF) != 0 {
		goto aZ
	}
	w = aE
a0:
	do = m.G1
	if do != 0 {
		goto a1
	}
	aG = base.B2i32(w == 0)
a2:
	dp = m.G1
	if dp == 0 {
		goto a3
	}
a4:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aC == 1) != 0 {
		goto a5
	}
	bH = w
a6:
	bI = bH
a7:
	du = m.G1
	if du == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dE = m.G1
	if dE == 1 {
		e = A
		f = p
		g = ay
		h = av
		i = k
		j = 0
		goto a
	}
	aJ = aI
	goto z
aT:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	q = c8
	bC = da
	aB = c9
	goto aU
h:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bL
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = q
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bK
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	aI = 0
	goto d
aV:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aC = dh
	goto aW
aX:
	dj = base.B2i32(q == 0)
	if q == 0 {
		aD = dj
		goto e
	}
	bD = q & 3
	if bD != 0 {
		aD = bD
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	dk = base.B2i32(bE&31 != 5)
	if bE&31 != 5 {
		aD = dk
		goto e
	}
	aI = q
	goto d
e:
	aE = aD
	goto aY
aZ:
	aF = 0
	m.StepsLeft = b - 1
	dm = Fn8625(m, q, 3473, aF, aF)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		bJ = aE
		bK = aB
		bL = aF
		goto h
	}
	w = dm
	goto a0
a1:
	aG = aB
	goto a2
a3:
	if aG != 0 {
		goto i
	}
	if w&3 != 0 {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	if dq&31 == 5 {
		bI = w
		goto a7
	}
i:
	goto a4
a5:
	m.StepsLeft = b - 1
	ds = Fn6072(m, q)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dt = m.G1
	if dt == bG {
		bJ = w
		bK = aG
		bL = bG
		goto h
	}
	bH = ds
	goto a6
a8:
	aI = bI
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(l)+284)) = aJ
	goto B
D:
	bN = *(*int32)(unsafe.Add(a, uint32(A+12)))
	X = bN
	B = base.B2i32(bN == 0)
	goto E
F:
	if B != 0 {
		cq = A
		ba = c
		bb = X
		bc = B
		bd = k
		goto ar
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X - -64)))
	if Y != 0 {
		goto a9
	}
	s = A
ba:
	if s == 0 {
		E = s
		S = c
		T = Y
		U = B
		V = k
		goto c
	}
	if s&3 != 0 {
		E = s
		S = c
		T = Y
		U = B
		V = k
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	aL = aK & 2048
	if aL != 0 {
		E = s
		S = c
		T = aK
		U = aL
		V = k
		goto c
	}
	H = s
	I = base.B2i32(aK&16415 != 16389)
	x = aL
	goto G
a9:
	s = Y
	goto ba
H:
	bO = dI
	goto I
J:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 1) != 0 {
		goto bb
	}
bc:
	goto K
bb:
	m.StepsLeft = b - 1
	Fn7564(m, H)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dK = m.G1
	if dK == bP {
		e = H
		f = c
		g = I
		h = x
		i = k
		j = bP
		goto a
	}
	goto bc
L:
	J = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if J == 0 {
		cr = J
		be = c
		bf = I
		bg = x
		bh = k
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bR = base.B2i32(bQ < 0)
	if bQ < 0 {
		bi = J
		ap = c
		aq = bR
		ar = x
		as = k
		goto aG
	}
	n = J
	aM = bR
	goto M
N:
	bS = 0
	dN = m.G1
	if dN == 2 {
		goto bd
	}
	o = n
be:
	dU = m.G1
	if dU == 2 {
		goto bf
	}
	C = bS
bg:
	d1 = m.G1
	if d1 != 0 {
		goto bh
	}
	aN = base.B2i32(o == 0)
bi:
	d2 = m.G1
	d3 = m.G1
	if d3 != 0 {
		goto bj
	}
	if aN != 0 {
		goto bk
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if d4 < 0 {
		aP = o
		goto bl
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	if d5&2 == 0 {
		bY = o
		goto bm
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(o+56)))
	bT = base.B2i32(d6 == 0)
bn:
	if bT != 0 {
		goto bo
	}
	bU = 1
bp:
	aO = 0
	d7 = m.G1
	if base.B2i32(d7 == aO)|base.B2i32(C == aO) != 0 {
		goto bq
	}
	bV = aO
br:
	if bV != 0 {
		goto bs
	}
bt:
	d9 = m.G1
	if d9 == 0 {
		goto j
	}
bk:
	ea = m.G1
	if ea == 0 {
		goto bu
	}
	Z = o
bv:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(C == 1) != 0 {
		goto bw
	}
bx:
	ee = m.G1
	if ee == 0 {
		goto by
	}
	aP = Z
bl:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(C == 2) != 0 {
		goto bz
	}
bA:
	eh = m.G1
	if eh == 0 {
		goto bB
	}
	aa = aP
bC:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(C == 3) != 0 {
		goto bD
	}
bE:
	el = m.G1
	if el == 0 {
		goto bF
	}
	bY = aa
bm:
	em = m.G1
	if em == 0 {
		goto bG
	}
	aQ = bY
bH:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(C == 4) != 0 {
		goto bI
	}
bJ:
	eq = m.G1
	if eq == 0 {
		goto bK
	}
j:
	eB = m.G1
	if eB == 1 {
		e = n
		f = c
		g = aM
		h = x
		i = k
		j = 2
		goto a
	}
	goto O
bd:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	o = dT
	goto be
b:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = L
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + bZ
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = K
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bZ
	goto j
bf:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	C = d0
	goto bg
bh:
	aN = bS
	goto bi
bj:
	bT = aN
	goto bn
bo:
	bU = d2
	goto bp
bq:
	bV = bU
	goto br
bs:
	bW = 1
	m.StepsLeft = b - 1
	Fn5022(m, o, bW)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bW {
		K = o
		L = 0
		goto b
	}
	goto bt
bu:
	eb = *(*int32)(unsafe.Add(a, _consts[15]))
	Z = eb
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bX = 1
	ed = m.G1
	if ed == bX {
		K = Z
		L = bX
		goto b
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	m.StepsLeft = b - 1
	Fn8088(m)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		K = aP
		L = 2
		goto b
	}
	goto bA
bB:
	ei = *(*int32)(unsafe.Add(a, _consts[15]))
	aa = ei
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		K = aa
		L = 3
		goto b
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	en = *(*int32)(unsafe.Add(a, _consts[15]))
	aQ = en
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3993(m, aQ, 16859205, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		K = aQ
		L = 4
		goto b
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eD = *(*int32)(unsafe.Add(a, uint32(n+40)))
	ab = base.B2i32(eD == 0)
	goto Q
R:
	b0 = eE
	goto S
T:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 3) != 0 {
		goto bL
	}
bM:
	goto U
bL:
	N = 0
	eG = m.G1
	if eG == 2 {
		goto bN
	}
	P = 16923364
	D = N
	b1 = N
	b2 = N
	aR = N
bO:
	eQ = m.G1
	if eQ == 2 {
		goto bP
	}
	ac = N
bQ:
	eX = m.G1
	if eX == 0 {
		goto bR
	}
	aS = b1
	t = b2
bS:
	e1 = m.G1
	if e1 == 0 {
		goto bT
	}
	ad = aS
bU:
	e2 = m.G1
	b4 = 0
	if base.B2i32(e2 == b4)|base.B2i32(ac == b4) != 0 {
		goto bV
	}
	ae = ad
bW:
	e5 = m.G1
	if e5 == 0 {
		goto bX
	}
	af = aR
bY:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(ac == 1) != 0 {
		goto bZ
	}
	aT = D
b0:
	fa = m.G1
	if fa == 0 {
		goto b1
	}
	aU = P
	aV = aT
	aW = ae
b2:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(ac == 2) != 0 {
		goto b3
	}
k:
	fg = m.G1
	if fg == 0 {
		goto b4
	}
l:
	fq = m.G1
	if fq == 1 {
		e = n
		f = c
		g = ab
		h = x
		i = k
		j = 3
		goto a
	}
	goto bM
bN:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(O)))
	eM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = eL
	D = eP
	b1 = eM
	b2 = eN
	aR = eO
	goto bO
f:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = a1
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 20
	goto l
bP:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	ac = eW
	goto bQ
bR:
	eY = m.G0
	b3 = eY - 16
	m.G0 = b3
	m.StepsLeft = b - 1
	eZ = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aS = base.B2i32(e0 == 2)
	t = b3
	goto bS
bT:
	if aS != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = D
	ad = t + 8
	goto bU
bV:
	m.StepsLeft = b - 1
	e3 = Fn8830(m, ad)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		aX = P
		aY = D
		aZ = ad
		a0 = aR
		a1 = 0
		goto f
	}
	ae = e3
	goto bW
bX:
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	af = e6
	goto bY
bZ:
	m.StepsLeft = b - 1
	e8 = Fn4000(m, 0, ae, af, P, D)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	e9 = m.G1
	if e9 == b5 {
		aX = P
		aY = D
		aZ = ae
		a0 = af
		a1 = b5
		goto f
	}
	aT = e8
	goto b0
b1:
	fb = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aT
	fc = *(*int32)(unsafe.Add(a, _consts[85]))
	aU = fb
	aV = fc
	aW = t + 12
	goto b2
b3:
	b6 = 1
	m.StepsLeft = b - 1
	fe = Fn8712(m, aU, aV, b6, aW)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == b6 {
		aX = aU
		aY = aV
		aZ = aW
		a0 = af
		a1 = 2
		goto f
	}
	goto k
b4:
	m.G0 = t + 16
	goto l
V:
	ag = l + 16
	ah = l + 276
	u = l + 280
	goto W
X:
	m.StepsLeft = b - 1
	ft = Fn7579(m, c, ag, 256, ah, u)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		e = n
		f = c
		g = ag
		h = ah
		i = u
		j = 4
		goto a
	}
	ai = ft
	goto Y
Z:
	fw = *(*int32)(unsafe.Add(a, uint32(l)+276))
	v = fw
	goto aa
ab:
	m.StepsLeft = b - 1
	fy = Fn5257(m, n, ai, v)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		e = n
		f = c
		g = ai
		h = v
		i = u
		j = 5
		goto a
	}
	r = fy
	goto ac
ad:
	aj = n
	b8 = v
	goto af
ag:
	b9 = fA
	goto ah
ai:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 6) != 0 {
		goto b5
	}
b6:
	goto aj
b5:
	fD = m.G1
	if fD == 2 {
		goto b7
	}
	a2 = c
	a3 = aj
b8:
	fK = m.G1
	fL = m.G1
	if fL == 2 {
		goto b9
	}
	cb = 0
ca:
	if base.B2i32(fK == 0)|base.B2i32(cb == 0) != 0 {
		goto cb
	}
m:
	f2 = m.G1
	if f2 == 1 {
		e = aj
		f = c
		g = r
		h = v
		i = u
		j = 6
		goto a
	}
	goto b6
b7:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 8
	fH = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(ca)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	a2 = fI
	a3 = fJ
	goto b8
cc:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = a2
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = a3
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	goto m
b9:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	cb = fR
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn7578(m, a2, a3)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto cc
	}
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l + 284
	ak = base.B2i32(1073741823 < uint32(r))
	goto al
am:
	cd = 1
	ce = r << (uint(cd) % 32)
	cp = ce
	a9 = ce | cd
	goto ap
an:
	a4 = 0
	f6 = m.G1
	if f6 == 2 {
		goto cd
	}
	R = r
	cf = a4
	cg = a4
ce:
	ge = m.G1
	if ge == 2 {
		goto cf
	}
	ch = a4
cg:
	gl = m.G1
	if gl == 0 {
		goto ch
	}
	al = cf
	am = cg
ci:
	gn = m.G1
	cj = 0
	if base.B2i32(gn == cj)|base.B2i32(ch == cj) != 0 {
		goto cj
	}
	y = al
ck:
	gr = m.G1
	if gr == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gC = m.G1
	if gC == 1 {
		e = ak
		f = c
		g = r
		h = v
		i = u
		j = 7
		goto a
	}
	co = cn
	goto ao
cd:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 12
	ga = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	gc = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	R = gb
	cf = gc
	cg = gd
	goto ce
cm:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = R
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = am
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 12
	cn = 0
	goto n
cf:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	ch = gk
	goto cg
ch:
	ci = R >> 31
	gm = *(*int32)(unsafe.Add(a, _consts[67]))
	al = gm
	am = ci ^ R - ci
	goto ci
cj:
	a6 = 1
	m.StepsLeft = b - 1
	gp = Fn3252(m, al, a6, a6)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == a6 {
		goto cm
	}
	y = gp
	goto ck
cl:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a7&16384 != 0 {
		goto cn
	}
	gs = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = am
	cl = a7
	cm = 1
co:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = cm
	if R < 0 {
		goto cp
	}
cq:
	cn = y
	goto n
cn:
	ck = a7&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = ck
	cl = ck
	cm = am
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(y))) = cl & -8193
	goto cq
aq:
	m.G0 = l + 288
	m.StepsLeft = b
	return a9
as:
	gF = *(*int32)(unsafe.Add(a, _consts[15]))
	an = gF
	goto at
au:
	m.StepsLeft = b - 1
	Fn3993(m, an, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		e = an
		f = ba
		g = bb
		h = bc
		i = bd
		j = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn4103(m, E)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		e = E
		f = S
		g = T
		h = U
		i = V
		j = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	gN = *(*int32)(unsafe.Add(a, _consts[15]))
	ao = gN
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		e = ao
		f = be
		g = bf
		h = bg
		i = bh
		j = 10
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bj = 0
	gS = m.G1
	if gS == 2 {
		goto cr
	}
	ct = bj
	cu = bj
cs:
	gZ = m.G1
	if gZ == 2 {
		goto ct
	}
	cv = bj
cu:
	g6 = m.G1
	if g6 == 0 {
		goto cv
	}
	bl = ct
	bm = cu
cw:
	g8 = m.G1
	cx = 0
	if base.B2i32(g8 == cx)|base.B2i32(cv == cx) != 0 {
		goto cx
	}
cy:
	ha = m.G1
	if ha == 0 {
		goto cz
	}
o:
	hk = m.G1
	if hk == 1 {
		e = bi
		f = ap
		g = aq
		h = ar
		i = as
		j = 11
		goto a
	}
	goto aI
cr:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 8
	gW = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(cs)))
	gY = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = gY
	cu = gX
	goto cs
cA:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = bm
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bl
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 8
	goto o
ct:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cv = g5
	goto cu
cv:
	g7 = m.G0
	bk = g7 - 16
	m.G0 = bk
	cw = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cw
	bl = cw
	bm = bk
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn8087(m, bl)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto cA
	}
	goto cy
cz:
	m.G0 = bm + 16
	goto o
aJ:
	hm = *(*int32)(unsafe.Add(a, _consts[15]))
	at = hm
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3993(m, at, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		e = at
		f = ap
		g = aq
		h = ar
		i = as
		j = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	hr = *(*int32)(unsafe.Add(a, _consts[68]))
	hs = *(*int32)(unsafe.Add(a, uint32(bn+24)))
	bo = hs
	bp = hr
	goto aP
aQ:
	hu = m.G1
	if hu == 2 {
		goto cB
	}
	au = 16868240
	br = bp
	bs = bo
cC:
	hC = m.G1
	if hC == 2 {
		goto cD
	}
	bt = 0
cE:
	hJ = m.G1
	cD = 0
	if base.B2i32(hJ == cD)|base.B2i32(bt == cD) != 0 {
		goto cF
	}
	bu = au
cG:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(bt == 1) != 0 {
		goto cH
	}
cI:
	hO = m.G1
	if hO == 0 {
		goto cJ
	}
cK:
	hY = m.G1
	if hY == 1 {
		e = bo
		f = bp
		g = cA
		h = cB
		i = cC
		j = 13
		goto a
	}
	goto aR
cB:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 12
	hy = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(bq)))
	hA = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	au = hz
	br = hA
	bs = hB
	goto cC
p:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = cG
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cF
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bs
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 12
	goto cK
cD:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	bt = hI
	goto cE
cF:
	m.StepsLeft = b - 1
	hK = Fn4099(m, au, br, bs)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		cF = au
		cG = 0
		goto p
	}
	bu = hK
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn4122(m, bu)
	a = m.M
	b = m.StepsLeft
	cE = 1
	hN = m.G1
	if hN == cE {
		cF = bu
		cG = cE
		goto p
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, b2, b3, b4, b5, b6, E, b7, b8, b9, ca, v, w, d, a6, cb int32
	var cc, cd, ce, cf, cg, ch, e, ci, S, cj, ck, o, a7, cl, a8, p int32
	var cm, cn, co, a9, ba, bb, au, T, cp, bc, cq, cr, bd, y, c, cs int32
	var U, ct, be, cu, bf, cv, bg, cw, cx, bh, V, bi, W, F, cy, bj int32
	var cz, cA, cB, n, cC, bk, cD, G, bl, bm, X, r, z, cE, bn, bo int32
	var av, cF, H, cG, cH, cI, cJ, cK, I, cL, cM, cN, cO, cP, J, A int32
	var bp, bq, aw, cQ, cR, cS, cT, cU, cV, cW, Y, cX, cY, br, cZ, c0 int32
	var ax, s, c1, Z, c2, bs, c3, c4, aa, c5, c6, ab, c7, c8, bt, c9 int32
	var ay, da, db, dc, az, aA, aB, dd, bu, de, df, dg, aC, aD, aE, aF int32
	var aG, dh, di, dj, dk, dl, dm, K, dn, do, dp, dq, aH, dr, ds, B int32
	var dt, du, dv, bv, bw, bx, aI, dw, by, dx, dy, dz, dA, dB, aJ, dC int32
	var bz, dD, dE, dF, dG, dH, dI, dJ, bA, dK, bB, dL, ac, dM, bC, bD int32
	var dN, dO, q, dP, bE, bF, bG, dQ, bH, dR, dS, dT, dU, dV, dW, dX int32
	var aK, dY, dZ, d0, aL, d1, aM, d2, L, ad, ae, af, d3, bI, d4, d5 int32
	var N, O, C, P, d6, d7, d8, bJ, aN, aO, aP, d9, ea, ag, eb, ec int32
	var ed, aQ, ah, ai, aj, ee, aR, ef, eg, eh, ei, ej, bK, ek, el, bL int32
	var bM, em, en, eo, ep, eq, er, es, bN, et, eu, aS, bO, aT, aU, ev int32
	var bP, ew, ex, ey, ez, eA, eB, eC, eD, bQ, eE, eF, eG, eH, eI, eJ int32
	var ak, eK, eL, eM, aV, al, am, an, eN, eO, ao, eP, eQ, eR, bR, bS int32
	var aW, bT, eS, eT, eU, aX, aY, eV, eW, eX, eY, eZ, e0, aZ, e1, e2 int32
	var e3, ap, a0, a1, e4, e5, e6, e7, e8, e9, fa, a2, fb, bU, fc, fd int32
	var a3, fe, bV, ff, fg, bW, bX, fh, fi, fj, fk, fl, fm, a4, fn, fo int32
	var fp, fq, fr, f, g, h, i, j, fs, ft, fu, fv, fw, fx, Q, fy int32
	var fz, fA int32
	var fB, D, fC, bY, k, fD, t, fE, fF, x, bZ, b0, u, aq, R, a5 int64
	var ar, as, b1, l int64
	_ = de
	at = 0
	b2 = m.G1
	if b2 == 2 {
		goto m
	}
	v = l0
	w = l1
	d = l2
	a6 = at
	D = 0
n:
	cb = m.G1
	if cb == 2 {
		goto o
	}
	e = at
p:
	ci = m.G1
	if ci != 0 {
		goto q
	}
	S = base.B2i32(v <= 0)
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	o = S
	a7 = at
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	au = v
	T = w
v:
	cp = m.G1
	bc = 0
	if base.B2i32(cp == bc)|base.B2i32(e == bc) != 0 {
		goto w
	}
	bd = au
x:
	y = T
	c = bd
b:
	cs = m.G1
	if cs != 0 {
		goto y
	}
	U = base.B2i32(o&1 == 0)
z:
	ct = m.G1
	if U|ct == 0 {
		goto A
	}
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	bY = D
C:
	bg = U
	k = bY
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	W = bg
	F = o
F:
	cy = m.G1
	if W != 0 {
		goto G
	}
	bj = 1
H:
	if bj != 0 {
		goto I
	}
J:
	cB = m.G1
	if cB == 0 {
		goto K
	}
	X = W
	r = d
	z = F
L:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	av = X
N:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	aH = av
f:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	B = aH
R:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	t = k
T:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	aI = c
V:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	aM = aI
X:
	d2 = m.G1
	if d2 == 0 {
		goto Y
	}
	L = aM
	ad = B
	ae = r
	af = z
	aq = t
g:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
aa:
	d5 = m.G1
	if d5 == 0 {
		goto ab
	}
	N = L
	O = ad
	C = ae
	P = af
	R = aq
c:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	d8 = m.G1
	if d8 == 0 {
		goto ae
	}
	bJ = N
	aN = O
	aO = C
	aP = P
	a5 = R
af:
	d9 = m.G1
	if d9 == 0 {
		goto ag
	}
	ag = bJ
ah:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	ed = m.G1
	if ed == 0 {
		goto ak
	}
	aQ = ag
	ah = aN
	ai = aO
	aj = aP
	ar = a5
al:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 9) != 0 {
		goto am
	}
an:
	eI = m.G1
	if eI == 0 {
		goto ao
	}
	ak = aQ
ap:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(e == 10) != 0 {
		goto aq
	}
ar:
	eM = m.G1
	if eM == 0 {
		goto as
	}
	aV = ak
	al = ah
	am = ai
	an = aj
	as = ar
h:
	eN = m.G1
	if eN == 0 {
		goto at
	}
	ao = aV
au:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 11) != 0 {
		goto av
	}
aw:
	eR = m.G1
	if eR == 0 {
		goto ax
	}
	bR = ao
	bS = al
	aW = am
	bT = an
	b1 = as
ay:
	eS = m.G1
	if eS == 0 {
		goto az
	}
	aX = bR
	aY = bS
aA:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 12) != 0 {
		goto aB
	}
aC:
	fr = m.G1
	if fr == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fB = *(*int64)(unsafe.Add(a, uint32(E)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(E)+4))
	v = b7
	w = ca
	d = b8
	a6 = b9
	D = fB
	goto n
a:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = j
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = l
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 24
	m.StepsLeft = b
	return 0
o:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	e = ch
	goto p
q:
	S = a6
	goto r
s:
	if S != 0 {
		L = v
		ad = w
		ae = d
		af = S
		aq = D
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	o = ck
	a7 = base.B2i32(v != 1)
	goto t
u:
	a8 = 0
	if a7 == a8 {
		y = w
		c = a8
		goto b
	}
	if v != 2 {
		L = v
		ad = w
		ae = d
		af = o
		aq = D
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cm = *(*int32)(unsafe.Add(a, _consts[86]))
	if p == cm {
		y = p
		c = 0
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[87]))
	if cn == p {
		y = p
		c = 1
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[88]))
	if co == p {
		y = p
		c = 2
		goto b
	}
	a9 = 1
	ba = 0
	bb = base.B2i32(p&a9 == ba)
	if bb == ba {
		y = p
		c = p >> (uint(a9) % 32)
		goto b
	}
	au = bb
	T = p
	goto v
w:
	m.StepsLeft = b - 1
	cq = Fn5901(m, T)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		f = au
		g = T
		h = d
		i = o
		l = D
		j = 0
		goto a
	}
	bd = cq
	goto x
y:
	U = y
	goto z
A:
	be = o >> 1
	bg = be
	k = base.I64_extend_i32_s(be)
	goto D
B:
	m.StepsLeft = b - 1
	fC = Fn5928(m, o)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cv = m.G1
	if cv == bf {
		f = c
		g = U
		h = d
		i = o
		l = D
		j = bf
		goto a
	}
	bY = fC
	goto C
E:
	cx = base.B2i32(d == 0)
	if d == 0 {
		N = c
		O = cx
		C = d
		P = o
		R = k
		goto c
	}
	bh = d & 3
	if bh != 0 {
		N = c
		O = bh
		C = d
		P = o
		R = k
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = V & 2048
	if bi != 0 {
		N = c
		O = bi
		C = d
		P = V
		R = k
		goto c
	}
	W = base.B2i32(V&16415 != 16389)
	F = V
	goto F
G:
	bj = cy
	goto H
I:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 2) != 0 {
		goto aE
	}
aF:
	goto J
aE:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		f = c
		g = W
		h = d
		i = F
		l = k
		j = 2
		goto a
	}
	goto aF
K:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cC = base.B2i32(n == 0)
	if n == 0 {
		bJ = c
		aN = cC
		aO = n
		aP = F
		a5 = k
		goto af
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cD = base.B2i32(bk < 0)
	if bk < 0 {
		aQ = c
		ah = cD
		ai = n
		aj = F
		ar = k
		goto al
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if G&1 != 0 {
		goto aG
	}
aH:
	X = base.B2i32(G&2 == 0)
	r = n
	z = G
	goto L
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if bl != 0 {
		aV = c
		al = bl
		am = n
		an = G
		as = k
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n+96)))
	if bm != 0 {
		aV = c
		al = bm
		am = n
		an = G
		as = k
		goto h
	}
	goto aH
M:
	if X != 0 {
		aH = X
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r+40)))
	bo = base.B2i32(bn == 0)
	if bn == 0 {
		aH = bo
		goto f
	}
	av = bo
	goto N
O:
	H = 0
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	J = 16923340
	A = H
	bp = H
	bq = H
	aw = H
aJ:
	cQ = m.G1
	if cQ == 2 {
		goto aK
	}
	Y = H
aL:
	cX = m.G1
	if cX == 0 {
		goto aM
	}
	ax = bp
	s = bq
aN:
	c1 = m.G1
	if c1 == 0 {
		goto aO
	}
	Z = ax
aP:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(Y == bs) != 0 {
		goto aQ
	}
	aa = Z
aR:
	c5 = m.G1
	if c5 == 0 {
		goto aS
	}
	ab = aw
aT:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(Y == 1) != 0 {
		goto aU
	}
	ay = A
aV:
	da = m.G1
	if da == 0 {
		goto aW
	}
	az = J
	aA = ay
	aB = aa
aX:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(Y == 2) != 0 {
		goto aY
	}
i:
	dg = m.G1
	if dg == 0 {
		goto aZ
	}
j:
	dq = m.G1
	if dq == 1 {
		f = c
		g = av
		h = r
		i = z
		l = k
		j = 3
		goto a
	}
	goto P
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	cM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = cL
	A = cP
	bp = cM
	bq = cN
	aw = cO
	goto aJ
d:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aF
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	goto j
aK:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	Y = cW
	goto aL
aM:
	cY = m.G0
	br = cY - 16
	m.G0 = br
	m.StepsLeft = b - 1
	cZ = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ax = base.B2i32(c0 == 2)
	s = br
	goto aN
aO:
	if ax != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	Z = s + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	c3 = Fn8830(m, Z)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aC = J
		aD = A
		aE = Z
		aF = aw
		aG = 0
		goto d
	}
	aa = c3
	goto aR
aS:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ab = c6
	goto aT
aU:
	m.StepsLeft = b - 1
	c8 = Fn4000(m, 0, aa, ab, J, A)
	a = m.M
	b = m.StepsLeft
	bt = 1
	c9 = m.G1
	if c9 == bt {
		aC = J
		aD = A
		aE = aa
		aF = ab
		aG = bt
		goto d
	}
	ay = c8
	goto aV
aW:
	db = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ay
	dc = *(*int32)(unsafe.Add(a, _consts[85]))
	az = db
	aA = dc
	aB = s + 12
	goto aX
aY:
	bu = 1
	m.StepsLeft = b - 1
	de = Fn8712(m, az, aA, bu, aB)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == bu {
		aC = az
		aD = aA
		aE = aB
		aF = ab
		aG = 2
		goto d
	}
	goto i
aZ:
	m.G0 = s + 16
	goto j
Q:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(r+8)))
	B = ds
	goto R
S:
	m.StepsLeft = b - 1
	fD = Fn9701(m, B, k, c)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		f = c
		g = B
		h = r
		i = z
		l = k
		j = 4
		goto a
	}
	t = fD
	goto T
U:
	if t < 0 {
		goto a0
	}
a1:
	bw = base.B2i32(2147483647 < uint64(t+1073741824))
	if bw == 0 {
		goto a2
	}
	aI = bw
	goto V
a0:
	bv = *(*int32)(unsafe.Add(a, _consts[68]))
	if bv != 0 {
		bR = bv
		bS = B
		aW = r
		bT = z
		b1 = t
		goto ay
	}
	goto a1
a2:
	bx = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(t)<<(uint(bx)%32) | bx
W:
	by = 0
	dx = m.G1
	if dx == 2 {
		goto a3
	}
	x = t
	bz = by
	bZ = 0
a4:
	dD = m.G1
	if dD == 2 {
		goto a5
	}
	bA = by
a6:
	dK = m.G1
	if dK == 0 {
		goto a7
	}
	ac = bz
	u = bZ
a8:
	dM = m.G1
	bC = 0
	if base.B2i32(dM == bC)|base.B2i32(bA == bC) != 0 {
		goto a9
	}
	q = ac
ba:
	dP = m.G1
	if dP == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d1 = m.G1
	if d1 == 1 {
		f = aI
		g = B
		h = r
		i = z
		l = t
		j = 5
		goto a
	}
	aM = aL
	goto X
a3:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	fE = *(*int64)(unsafe.Add(a, uint32(aJ)))
	fF = *(*int64)(unsafe.Add(a, uint32(aJ)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	x = fE
	bz = dC
	bZ = fF
	goto a4
bc:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = x
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(aK)+12)) = u
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	aL = 0
	goto e
a5:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bA = dJ
	goto a6
a7:
	if !(uint64(x+1073741824) <= 2147483647) {
		b0 = x >> 63
		dL = *(*int32)(unsafe.Add(a, _consts[67]))
		ac = dL
		u = b0 ^ x - b0
		goto a8
	}
	bB = 1
	aL = base.I32_wrap_i64(x)<<(uint(bB)%32) | bB
	goto e
a9:
	bD = 1
	m.StepsLeft = b - 1
	dN = Fn3252(m, ac, 2, bD)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bD {
		goto bc
	}
	q = dN
	goto ba
bb:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if bE&16384 != 0 {
		goto bd
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = u
	if 4294967296 <= uint64(u) {
		goto be
	}
	bH = base.B2i32(base.I32_wrap_i64(u) != 0)
bf:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bH
bg:
	if x < 0 {
		goto bh
	}
bi:
	aL = q
	goto e
bd:
	*(*int64)(unsafe.Add(a, uint32(q+12))) = u
	if base.I32_wrap_i64(u) != 0 {
		goto bj
	}
	bF = 0
bk:
	if 4294967296 <= uint64(u) {
		goto bl
	}
	bG = bF
bm:
	*(*int32)(unsafe.Add(a, uint32(q))) = bE&-16744449 | bG
	goto bg
bj:
	bF = 32768
	goto bk
bl:
	bG = 65536
	goto bm
be:
	bH = 2
	goto bf
bh:
	dR = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dR & -8193
	goto bi
Y:
	m.StepsLeft = b
	return aM
Z:
	bI = 1
	m.StepsLeft = b - 1
	Fn8601(m, L, bI, 2)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bI {
		f = L
		g = ad
		h = ae
		i = af
		l = aq
		j = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn4103(m, C)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		f = N
		g = O
		h = C
		i = P
		l = R
		j = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ea = *(*int32)(unsafe.Add(a, _consts[15]))
	ag = ea
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		f = ag
		g = aN
		h = aO
		i = aP
		l = a5
		j = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aR = 0
	ef = m.G1
	if ef == 2 {
		goto bn
	}
	bL = aR
	bM = aR
bo:
	em = m.G1
	if em == 2 {
		goto bp
	}
	bN = aR
bq:
	et = m.G1
	if et == 0 {
		goto br
	}
	aT = bL
	aU = bM
bs:
	ev = m.G1
	bP = 0
	if base.B2i32(ev == bP)|base.B2i32(bN == bP) != 0 {
		goto bt
	}
bu:
	ex = m.G1
	if ex == 0 {
		goto bv
	}
k:
	eH = m.G1
	if eH == 1 {
		f = aQ
		g = ah
		h = ai
		i = aj
		l = ar
		j = 9
		goto a
	}
	goto an
bn:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(bK)))
	el = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bL = el
	bM = ek
	goto bo
bw:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aU
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aT
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	goto k
bp:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bN = es
	goto bq
br:
	eu = m.G0
	aS = eu - 16
	m.G0 = aS
	bO = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bO
	aT = bO
	aU = aS
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn8087(m, aT)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bw
	}
	goto bu
bv:
	m.G0 = aU + 16
	goto k
ao:
	eJ = *(*int32)(unsafe.Add(a, _consts[15]))
	ak = eJ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3993(m, ak, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = ak
		g = ah
		h = ai
		i = aj
		l = ar
		j = 10
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	eO = *(*int32)(unsafe.Add(a, _consts[15]))
	ao = eO
	goto au
av:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16923340, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = ao
		g = al
		h = am
		i = an
		l = as
		j = 11
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	eT = *(*int32)(unsafe.Add(a, uint32(aW+24)))
	eU = *(*int32)(unsafe.Add(a, _consts[68]))
	aX = eU
	aY = eT
	goto aA
aB:
	eW = m.G1
	if eW == 2 {
		goto bx
	}
	ap = 16852842
	a0 = aX
	a1 = aY
by:
	e4 = m.G1
	if e4 == 2 {
		goto bz
	}
	a2 = 0
bA:
	fb = m.G1
	bU = 0
	if base.B2i32(fb == bU)|base.B2i32(a2 == bU) != 0 {
		goto bB
	}
	a3 = ap
bC:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(a2 == 1) != 0 {
		goto bD
	}
bE:
	fg = m.G1
	if fg == 0 {
		goto bF
	}
bG:
	fq = m.G1
	if fq == 1 {
		f = aX
		g = aY
		h = aW
		i = bT
		l = b1
		j = 12
		goto a
	}
	goto aC
bx:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 12
	e0 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ap = e1
	a0 = e2
	a1 = e3
	goto by
l:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = bX
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bW
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a1
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 12
	goto bG
bz:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	a2 = fa
	goto bA
bB:
	m.StepsLeft = b - 1
	fc = Fn4099(m, ap, a0, a1)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bW = ap
		bX = 0
		goto l
	}
	a3 = fc
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn4122(m, a3)
	a = m.M
	b = m.StepsLeft
	bV = 1
	ff = m.G1
	if ff == bV {
		bW = a3
		bX = bV
		goto l
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aZ, a0, a1, a2, a3, s, a4, a5, a6, a7, a8, a9, ag, x, c int32
	var E, e, ah, ba, bb, bc, bd, be, bf, bg, d, bh, bi, R, ai, l int32
	var S, y, bj, z, aj, bk, bl, ak, al, bm, bn, bo, bp, bq, br, bs int32
	var f, bt, bu, bv, bw, bx, by, bz, am, bA, an, bB, bC, bD, ao, bE int32
	var bF, ap, aq, bG, bH, bI, bJ, bK, bL, ar, bM, bN, bO, bP, bQ, as int32
	var bR, A, bS, F, bT, bU, bV, at, bW, au, av, bX, bY, aw, G, B int32
	var bZ, n, C, b0, H, b1, I, b2, T, b3, b4, b5, b6, b7, ax, b8 int32
	var b9, J, ay, ca, cb, cc, cd, ce, cf, cg, az, ch, aA, o, aB, ci int32
	var cj, ck, aC, cl, cm, U, cn, aD, co, cp, cq, cr, cs, ct, cu, aE int32
	var cv, cw, cx, aF, cy, aG, aH, cz, aI, V, W, cA, cB, cC, aJ, X int32
	var p, t, cD, K, cE, cF, cG, cH, L, D, cI, cJ, cK, u, cL, cM int32
	var cN, cO, cP, cQ, N, cR, cS, cT, cU, Y, Z, aK, aL, cV, cW, cX int32
	var cY, cZ, c0, c1, aM, c2, c3, O, v, c4, q, c5, c6, c7, c8, c9 int32
	var da, aN, db, dc, aa, dd, aO, de, ab, df, P, ac, ad, ae, dg, aP int32
	var aQ, dh, di, dj, dk, dl, dm, dn, do, Q, dp, dq, dr, ds, dt, du int32
	var aR, aS, dv, aT, dw, dx, dy, dz, dA, dB, dC, aU, dD, dE, dF, dG int32
	var dH, dI, dJ, aV, dK, dL, af, dM, aW, aX, dN, dO, dP, dQ, dR, dS int32
	var dT, aY, dU, dV, dW, dX, dY, dZ, d0, d1, g, h, i, j, k, d2 int32
	var d3, d4, d5, d6, d7, w, d8, d9, ea int32
	r = 0
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	ag = l0
	x = l1
	c = l2
	E = l3
	e = l4
	ah = r
k:
	ba = m.G1
	if ba == 2 {
		goto l
	}
	d = r
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	l = ag
	S = r
	y = ah
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	z = E
	aj = S
q:
	bk = m.G1
	if aj&base.B2i32(bk == 0) != 0 {
		G = z
		B = y
		goto c
	}
	bl = m.G1
	ak = 0
	if base.B2i32(bl == ak)|base.B2i32(d == ak) != 0 {
		goto r
	}
	A = y
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	F = z
u:
	bT = m.G1
	if bT|F != 0 {
		goto v
	}
	av = c >> 1
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	aw = A
y:
	G = av
	B = aw
c:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
	n = G
	C = B
A:
	b0 = m.G1
	if b0 != 0 {
		goto B
	}
	H = base.B2i32(c == 2)
C:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
	I = H
E:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	aG = I
G:
	aH = aG
H:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	W = aH
J:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	aJ = n
L:
	X = W
	p = aJ
	t = C
d:
	cD = m.G1
	if cD != 0 {
		goto M
	}
	K = l + 12
N:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
P:
	cG = m.G1
	if cG == 0 {
		goto Q
	}
	L = K
	D = e
R:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
	u = L
T:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
V:
	dt = m.G1
	du = m.G1
	if du != 0 {
		goto W
	}
	aR = base.B2i32(u != 2)
X:
	if aR != 0 {
		goto Y
	}
	aS = 1
Z:
	if aS != 0 {
		goto aa
	}
ab:
	d1 = m.G1
	if d1 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ag = a4
	x = a5
	c = a6
	E = a7
	e = a8
	ah = a9
	goto k
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = k
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 24
	m.StepsLeft = b
	return 0
l:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	d = bg
	goto m
n:
	bi = m.G0
	R = bi - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = c
	ai = 2
	l = R
	S = base.B2i32(E != ai)
	y = ai
	goto o
p:
	if S != 0 {
		n = E
		C = y
		goto A
	}
	z = -1
	aj = base.B2i32(c == 2)
	goto q
r:
	al = 0
	bm = m.G1
	if bm == 2 {
		goto ad
	}
	f = c
ae:
	bt = m.G1
	if bt == 2 {
		goto af
	}
	am = al
ag:
	bA = m.G1
	if bA != 0 {
		goto ah
	}
	an = base.B2i32(f == 0)
ai:
	bB = m.G1
	if bB == 0 {
		goto aj
	}
ak:
	bD = m.G1
	ao = 0
	if base.B2i32(bD == ao)|base.B2i32(am == ao) != 0 {
		goto al
	}
	ap = f
am:
	aq = ap
an:
	bG = m.G1
	if bG == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		g = c
		h = z
		i = e
		j = y
		k = 0
		goto a
	}
	A = as
	goto s
ad:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	f = bs
	goto ae
ap:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ar
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = f
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ar
	as = 0
	goto e
af:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	am = bz
	goto ag
ah:
	an = al
	goto ai
aj:
	if an != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if bC&31 == 5 {
		aq = f
		goto an
	}
f:
	goto ak
al:
	m.StepsLeft = b - 1
	bE = Fn6096(m, f, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto ap
	}
	ap = bE
	goto am
ao:
	as = aq
	goto e
t:
	if A != 2 {
		G = z
		B = A
		goto c
	}
	F = base.B2i32(c&1 == 0)
	goto u
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 1) != 0 {
		goto aq
	}
	au = F
ar:
	av = au
	goto w
aq:
	m.StepsLeft = b - 1
	bV = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	at = 1
	bW = m.G1
	if bW == at {
		g = c
		h = F
		i = e
		j = A
		k = at
		goto a
	}
	au = bV
	goto ar
x:
	bY = *(*int32)(unsafe.Add(a, _consts[89]))
	aw = bY
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	X = c
	p = G
	t = B
	goto d
B:
	H = c
	goto C
D:
	if H != 0 {
		aH = H
		goto H
	}
	I = l + 12
	goto E
F:
	T = 0
	b3 = m.G1
	if b3 == 2 {
		goto as
	}
	J = I
	ay = T
at:
	ca = m.G1
	if ca == 2 {
		goto au
	}
	az = T
av:
	ch = m.G1
	if ch == 0 {
		goto aw
	}
	o = ay
	aB = T
ax:
	ci = m.G1
	if ci == 0 {
		goto ay
	}
az:
	ck = m.G1
	aC = 0
	if base.B2i32(ck == aC)|base.B2i32(az == aC) != 0 {
		goto aA
	}
	U = o
aB:
	cn = m.G1
	if cn == 0 {
		goto aC
	}
aD:
	aD = U
aE:
	co = m.G1
	if co == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		g = I
		h = n
		i = e
		j = C
		k = 2
		goto a
	}
	aG = aF
	goto G
as:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	J = b8
	ay = b9
	goto at
aG:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = J
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = o
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	aF = 0
	goto g
au:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	az = cg
	goto av
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aA
	aB = base.B2i32(aA == 0)
	goto ax
ay:
	if aB != 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	if cj&31 == 5 {
		aD = o
		goto aE
	}
h:
	goto az
aA:
	m.StepsLeft = b - 1
	cl = Fn6094(m, o, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aG
	}
	U = cl
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(J))) = U
	goto aD
aF:
	aF = aD
	goto g
I:
	aI = 0
	V = base.B2i32(n&1 == aI)
	if V != aI {
		W = V
		goto J
	}
	X = V
	p = n >> 1
	t = C
	goto d
K:
	m.StepsLeft = b - 1
	cB = Fn5901(m, n)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		g = W
		h = n
		i = e
		j = C
		k = 3
		goto a
	}
	aJ = cB
	goto L
M:
	K = X
	goto N
O:
	m.StepsLeft = b - 1
	Fn5243(m, K, x)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		g = K
		h = p
		i = e
		j = t
		k = 4
		goto a
	}
	goto P
Q:
	cH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	L = cH
	D = base.B2i32(e&-3 != 0)
	goto R
S:
	m.StepsLeft = b - 1
	cJ = Fn5041(m, L, p, D, x)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		g = L
		h = p
		i = D
		j = t
		k = 5
		goto a
	}
	u = cJ
	goto T
U:
	cM = m.G1
	if cM == 2 {
		goto aH
	}
	Y = u
	Z = 1
	aK = r
	aL = r
aI:
	cV = m.G1
	if cV == 2 {
		goto aJ
	}
	aM = r
aK:
	c2 = m.G1
	if c2 == 0 {
		goto aL
	}
	ac = Z
	ad = aK
	ae = aL
aM:
	dg = m.G1
	aP = 0
	if base.B2i32(dg == aP)|base.B2i32(aM == aP) != 0 {
		goto aN
	}
aO:
	di = m.G1
	if di == 0 {
		goto aP
	}
i:
	ds = m.G1
	if ds == 1 {
		g = u
		h = p
		i = D
		j = t
		k = 6
		goto a
	}
	goto V
aH:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	cS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Y = cR
	Z = cS
	aK = cU
	aL = cT
	goto aI
aQ:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aQ
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = Y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ad
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	goto i
aJ:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aM = c1
	goto aK
aL:
	c3 = m.G0
	O = c3 - 16
	m.G0 = O
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = v
	c4 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = v
	q = c4 + Z*28
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c5 != 0 {
		goto aS
	}
aT:
	c7 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8&2147418113 == 1717960705 {
		goto aU
	}
	aN = q + 28
	db = *(*int32)(unsafe.Add(a, uint32(v)))
	dc = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(aN) < uint32(db+dc<<2) {
		q = aN
		goto aR
	}
	P = 0
b:
	ac = P
	ad = v
	ae = O
	goto aM
aV:
	aa = *(*int32)(unsafe.Add(a, uint32(q+16)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dd&2 != 0 {
		P = aa
		goto b
	}
	aO = aa
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(aO-4)))
	ab = de & -4
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if df&2 == 0 {
		aO = ab
		goto aW
	}
	P = ab
	goto b
aS:
	c6 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if c6 != 0 {
		goto aV
	}
	goto aT
aU:
	c9 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	P = da
	goto b
aN:
	aQ = 0
	m.StepsLeft = b - 1
	Fn8653(m, ad, ac, aQ, Y)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aQ
	}
	goto aO
aP:
	m.G0 = ae + 16
	goto i
W:
	aR = x
	goto X
Y:
	aS = dt
	goto Z
aa:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 7) != 0 {
		goto aX
	}
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
	goto ab
aX:
	aT = 0
	dw = m.G1
	if dw == 2 {
		goto a0
	}
	aU = aT
a1:
	dD = m.G1
	if dD == 2 {
		goto a2
	}
	aV = aT
a3:
	dK = m.G1
	if dK == 0 {
		goto a4
	}
	af = aU
a5:
	dM = m.G1
	aW = 0
	if base.B2i32(dM == aW)|base.B2i32(aV == aW) != 0 {
		goto a6
	}
a7:
	dO = m.G1
	if dO == 0 {
		goto a8
	}
a9:
	dZ = m.G1
	if dZ == 1 {
		g = u
		h = p
		i = D
		j = t
		k = 7
		goto a
	}
	goto aY
a0:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aU = dC
	goto a1
ba:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aX
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + aY
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = af
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + aY
	goto a9
a2:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aV = dJ
	goto a3
a4:
	dL = *(*int32)(unsafe.Add(a, _consts[90]))
	af = dL
	goto a5
a6:
	aX = 0
	m.StepsLeft = b - 1
	Fn3993(m, af, 16902570, aX)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto ba
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.G0 = l + 16
	m.StepsLeft = b
	return u
}
func Fn5461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY, aZ, g int32
	var o, X, p, h, aq, ar, as, a0, a1, a2, a3, a4, a5, a6, j, a7 int32
	var a8, H, k, c, I, Y, e, at, a9, Z, J, ba, au, z, aa, q int32
	var ab, av, ac, ad, bb, aw, ae, af, K, bc, L, ax, bd, ag, N, be int32
	var ay, O, ah, P, Q, bf, R, ai, az, bg, aA, aB, A, B, C, bh int32
	var l, aC, aj, r, d, bi, ak, bj, bk, al, bl, D, bm, aD, bn, bo int32
	var am, bp, S, bq, an, br, bs, ao, bt, T, bu, aE, bv, bw, E, bx int32
	var aF, aG, s, U, by, aH, bz, bA, t, bB, ap, aI, V, n, bC, aJ int32
	var bD, bE, F, bF, aK, bG, aL, bH, bI, W, bJ, aM, bK, u, v, w int32
	var x, y, bL, bM, bN, bO, bP, bQ, i, bR, bS, bT int32
	_ = bf
	G = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	g = l0
	o = l1
	X = l2
	p = l3
	h = l4
	aq = G
	ar = G
	as = G
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	j = G
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	l = X
	aC = l5
	aj = aq
	r = ar
	d = as
k:
	bi = m.G1
	if bi == 0 {
		goto l
	}
	D = aj
m:
	bm = m.G1
	aD = 0
	if base.B2i32(bm == aD)|base.B2i32(j == aD) != 0 {
		goto n
	}
	am = o
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	S = am
q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	ao = S
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	T = ao
u:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	E = D
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	s = T
	U = E
d:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	t = r
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	V = h
	n = U
B:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(j == 4) != 0 {
		goto C
	}
	F = t
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
F:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 5) != 0 {
		goto G
	}
	W = l
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
e:
	bK = m.G1
	if bK == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = aS
	o = aT
	X = aU
	p = aV
	h = aW
	aq = aX
	ar = aY
	as = aZ
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = y
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = d
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 32
	m.StepsLeft = b
	return
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	j = a6
	goto i
j:
	a8 = m.G0
	H = a8 - 48
	m.G0 = H
	k = *(*int32)(unsafe.Add(a, uint32(l5 - -64)))
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	I = *(*int32)(unsafe.Add(a, uint32(l5+60)))
	Y = *(*int32)(unsafe.Add(a, uint32(I+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l5+112)))
	at = Y + e<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(a9) <= uint32(c) {
		goto L
	}
	aw = e - 8
	if uint32(e) < uint32(aw) {
		goto M
	}
	ae = aw
N:
	af = at - 4
	K = e
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = base.B2i32(uint32(K) <= uint32(ae))
	if uint32(K) <= uint32(ae) {
		ag = bc
		goto c
	}
	L = K - 1
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	bd = base.B2i32(uint32(c) < uint32(ax))
	if uint32(c) < uint32(ax) {
		af = af - 4
		K = L
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = L
	A = L + k
	B = L
	C = bd
b:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	l = A
	aC = base.B2i32(bh&16 == 0)
	aj = B
	r = C
	d = H
	goto k
c:
	N = H + 40
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = *(*int32)(unsafe.Add(a, uint32(I+8)))
	O = 0
	ah = be - 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(uint32(ah-O)>>1) + O
	Q = *(*int32)(unsafe.Add(a, uint32(ay+P<<2)))
	if c == Q {
		goto Q
	}
	bf = base.B2i32(uint32(Q) < uint32(c))
	if uint32(Q) < uint32(c) {
		goto R
	}
	R = O
S:
	if uint32(Q) < uint32(c) {
		goto T
	}
	ai = P - 1
U:
	if uint32(R) <= uint32(ai) {
		O = R
		ah = ai
		goto P
	}
	az = R - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = az + k
	bg = *(*int32)(unsafe.Add(a, uint32(ay+az<<2)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c - bg
V:
	aA = *(*int32)(unsafe.Add(a, uint32(H)+40))
	aB = aA - k
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = aB
	A = aA
	B = aB
	C = ag
	goto b
L:
	Z = e + 1
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(Z) < uint32(J) {
		goto W
	}
X:
	A = e + k
	B = e
	C = J
	goto b
Y:
	au = e + 9
	if uint32(au) < uint32(J) {
		goto Z
	}
	z = J
aa:
	if uint32(z) <= uint32(Z) {
		ag = z
		goto c
	}
	aa = Y + e<<2 + 4
	q = e
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(c) < uint32(ab) {
		goto ac
	}
	av = base.B2i32(ab != c)
	if av == 0 {
		goto ad
	}
	ad = q + 1
	bb = base.B2i32(z-1 != ad)
	if z-1 != ad {
		aa = aa + 4
		q = ad
		goto ab
	}
	ag = bb
	goto c
W:
	ba = *(*int32)(unsafe.Add(a, uint32(Y+Z<<2)))
	if uint32(ba) <= uint32(c) {
		goto Y
	}
	goto X
Z:
	z = au
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = q
	A = q + k
	B = q
	C = ab
	goto b
ad:
	ac = q + 1
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = ac
	A = ac + k
	B = ac
	C = av
	goto b
M:
	ae = 0
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = k + P
	goto V
R:
	R = P + 1
	goto S
T:
	ai = ah
	goto U
l:
	if aC != 0 {
		s = o
		U = aj
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(ak+100)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if bk&1 == 0 {
		s = o
		U = ak
		goto d
	}
	al = ak + 84
	bl = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bl + 1
	D = al
	goto m
n:
	m.StepsLeft = b - 1
	bn = Fn7932(m, o)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		u = o
		v = h
		w = D
		x = r
		y = 0
		goto a
	}
	am = bn
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = am
	S = d + 40
	goto q
r:
	an = 1
	m.StepsLeft = b - 1
	br = Fn4109(m, 0, S, an)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == an {
		u = S
		v = h
		w = D
		x = r
		y = an
		goto a
	}
	ao = br
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ao
	T = d + 32
	goto u
v:
	aE = 1
	m.StepsLeft = b - 1
	bv = Fn5417(m, g, l, p, 11, aE, T)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == aE {
		u = T
		v = h
		w = D
		x = r
		y = 2
		goto a
	}
	E = bv
	goto w
x:
	aF = h + 12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aG
	*(*int32)(unsafe.Add(a, uint32(aF))) = E
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = E
	goto e
y:
	aH = 0
	m.StepsLeft = b - 1
	bz = Fn5414(m, g, l, p, 14, aH, aH)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		u = s
		v = h
		w = U
		x = r
		y = 3
		goto a
	}
	t = bz
	goto z
A:
	ap = h + 12
	aI = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(ap))) = t
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	V = d + 16
	n = ap
	goto B
C:
	aJ = 1
	m.StepsLeft = b - 1
	bD = Fn5417(m, g, l, p, 7, aJ, V)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == aJ {
		u = s
		v = V
		w = n
		x = t
		y = 4
		goto a
	}
	F = bD
	goto D
E:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto F
G:
	aL = 1
	m.StepsLeft = b - 1
	bH = Fn5417(m, g, l, p, 37, aL, d)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == aL {
		u = s
		v = V
		w = n
		x = F
		y = 5
		goto a
	}
	W = bH
	goto H
I:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = W
	goto e
J:
	m.G0 = d + 48
	goto K
}
func Fn5606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a1, a2, a3, a4, a5, f, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, l, i, z, A, d, am, an, ao, ap, aq, bg, bh, bi, bj, bk int32
	var bl, bm, n, bn, bo, I, o, ar, c, J, K, j, as, bp, S, T int32
	var bq, at, U, B, V, W, au, av, aw, ax, ay, X, Y, Z, az, br int32
	var aA, L, bs, aB, N, aa, O, P, bt, Q, ab, aC, bu, aD, aE, C int32
	var D, bv, R, e, ac, q, E, bw, aF, bx, ad, g, by, aG, aH, bz int32
	var bA, bB, F, bC, aI, bD, bE, aJ, bF, ae, bG, G, bH, aK, aL, aM int32
	var bI, aN, af, ag, ah, bJ, aO, bK, bL, r, bM, ai, aP, aQ, aj, k int32
	var bN, aR, aS, aT, bO, bP, s, bQ, aU, bR, ak, bS, aV, bT, bU, H int32
	var bV, aW, al, aX, aY, aZ, a0, bW, bX, bY, t, u, v, w, x, y int32
	var bZ, b0, b1, b2, b3, b4, h, b5, b6, b7 int32
	_ = bt
	p = 0
	a1 = m.G1
	if a1 == 2 {
		goto e
	}
	l = l0
	i = l1
	z = l2
	A = l3
	d = l4
	am = p
	an = p
	ao = p
	ap = p
	aq = p
f:
	bg = m.G1
	if bg == 2 {
		goto g
	}
	n = p
h:
	bn = m.G1
	if bn == 0 {
		goto i
	}
	R = am
	e = an
	ac = ao
	q = ap
	E = aq
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	ad = R
	g = ac
l:
	by = m.G1
	aG = 0
	if base.B2i32(by == aG)|base.B2i32(n == aG) != 0 {
		goto m
	}
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	F = ad
p:
	bC = m.G1
	if F != 0 {
		goto q
	}
	aI = 1
r:
	if aI != 0 {
		goto s
	}
	G = F
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	ag = i
	ah = G
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	r = q
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	aj = ag
	k = ah
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
	s = r
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	ak = aj
D:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(n == 4) != 0 {
		goto E
	}
	H = e
F:
	bV = m.G1
	if bV == 0 {
		goto G
	}
	al = ak
	aX = k
	aY = H
	aZ = g
	a0 = s
H:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(n == 5) != 0 {
		goto I
	}
c:
	bY = m.G1
	if bY == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
e:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 40
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	be = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = a6
	i = bf
	z = a7
	A = a8
	d = a9
	am = ba
	an = bb
	ao = bc
	ap = bd
	aq = be
	goto f
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = y
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = E
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 40
	m.StepsLeft = b
	return
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	n = bm
	goto h
i:
	bo = m.G0
	I = bo - 16
	m.G0 = I
	o = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	ar = 8
	c = *(*int32)(unsafe.Add(a, uint32(i+ar)))
	J = *(*int32)(unsafe.Add(a, uint32(d+60)))
	K = *(*int32)(unsafe.Add(a, uint32(J+ar)))
	j = *(*int32)(unsafe.Add(a, uint32(d+112)))
	as = K + j<<2
	bp = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(bp) <= uint32(c) {
		goto L
	}
	ax = j - 8
	if uint32(j) < uint32(ax) {
		goto M
	}
	ay = ax
N:
	X = j
	Y = as - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) <= uint32(ay) {
		goto d
	}
	Z = X - 1
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	br = base.B2i32(uint32(c) < uint32(az))
	if uint32(c) < uint32(az) {
		X = Z
		Y = Y - 4
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d+112))) = Z
	C = Z + o
	D = br
b:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	R = base.B2i32(bv != 83)
	e = C
	ac = D
	q = c
	E = I
	goto j
d:
	aA = 8
	L = I + aA
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	aB = *(*int32)(unsafe.Add(a, uint32(J+aA)))
	N = 0
	aa = bs - 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(uint32(aa-N)>>1) + N
	P = *(*int32)(unsafe.Add(a, uint32(aB+O<<2)))
	if c == P {
		goto Q
	}
	bt = base.B2i32(uint32(P) < uint32(c))
	if uint32(P) < uint32(c) {
		goto R
	}
	Q = N
S:
	if uint32(P) < uint32(c) {
		goto T
	}
	ab = O - 1
U:
	if uint32(Q) <= uint32(ab) {
		N = Q
		aa = ab
		goto P
	}
	aC = Q - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aC + o
	bu = *(*int32)(unsafe.Add(a, uint32(aB+aC<<2)))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c - bu
V:
	aD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aE = aD - o
	*(*int32)(unsafe.Add(a, uint32(d+112))) = aE
	C = aD
	D = aE
	goto b
L:
	S = j + 1
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(S) < uint32(T) {
		goto W
	}
X:
	C = j + o
	D = K
	goto b
Y:
	at = j + 9
	if uint32(at) < uint32(T) {
		goto Z
	}
	U = T
aa:
	if uint32(U) <= uint32(S) {
		goto d
	}
	B = j
	V = K + j<<2 + 4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(c) < uint32(W) {
		goto ac
	}
	au = base.B2i32(W != c)
	if au == 0 {
		goto ad
	}
	aw = B + 1
	if U-1 != aw {
		B = aw
		V = V + 4
		goto ab
	}
	goto d
W:
	bq = *(*int32)(unsafe.Add(a, uint32(S<<2+K)))
	if uint32(bq) <= uint32(c) {
		goto Y
	}
	goto X
Z:
	U = at
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = B
	C = B + o
	D = W
	goto b
ad:
	av = B + 1
	*(*int32)(unsafe.Add(a, uint32(d+112))) = av
	C = av + o
	D = au
	goto b
M:
	ay = 0
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = o + O
	goto V
R:
	Q = O + 1
	goto S
T:
	ab = aa
	goto U
k:
	if R != 0 {
		al = i
		aX = R
		aY = e
		aZ = ac
		a0 = q
		goto H
	}
	aF = i + 4
	bx = *(*int32)(unsafe.Add(a, uint32(aF)))
	ad = aF
	g = bx
	goto l
m:
	aH = 0
	m.StepsLeft = b - 1
	Fn5444(m, l, i, z, aH, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		t = i
		u = ad
		v = e
		w = g
		x = q
		y = aH
		goto a
	}
	goto n
o:
	bB = *(*int32)(unsafe.Add(a, _consts[91]))
	F = bB
	goto p
q:
	aI = bC
	goto r
s:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 1) != 0 {
		goto ae
	}
	ae = F
af:
	bG = m.G1
	if bG == 0 {
		goto ag
	}
ah:
	G = ae
	goto t
ae:
	m.StepsLeft = b - 1
	bE = Fn7939(m, 16958527, 2)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bF = m.G1
	if bF == aJ {
		t = i
		u = F
		v = e
		w = g
		x = q
		y = aJ
		goto a
	}
	ae = bE
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[91])) = ae
	goto ah
u:
	aK = 0
	aL = base.B2i32(G&1 == aK)
	if aL == aK {
		goto ai
	}
	m.StepsLeft = b - 1
	bI = Fn7945(m, G)
	a = m.M
	b = m.StepsLeft
	aN = aL
	af = bI
aj:
	*(*int32)(unsafe.Add(a, uint32(E))) = af
	ag = aN
	ah = af
	goto v
ai:
	aM = G << 8
	aN = aM
	af = aM | 14
	goto aj
w:
	aO = 1
	m.StepsLeft = b - 1
	bK = Fn5417(m, l, e, g, 39, aO, E)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aO {
		t = ag
		u = ah
		v = e
		w = g
		x = q
		y = 2
		goto a
	}
	r = bK
	goto x
y:
	ai = z + 12
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(r+8))) = aP
	*(*int32)(unsafe.Add(a, uint32(ai))) = r
	aQ = aP + 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = r
	aj = aQ
	k = ai
	goto z
A:
	aR = 3
	aS = 0
	aT = 1
	m.StepsLeft = b - 1
	bO = Fn5455(m, l, e, g, 140, aR, aS, aT, aS)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aT {
		t = aj
		u = k
		v = e
		w = g
		x = r
		y = aR
		goto a
	}
	s = bO
	goto B
C:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = aU
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = s
	bR = base.B2i32(A == 0)
	if A == 0 {
		goto c
	}
	ak = bR
	goto D
E:
	aV = 0
	m.StepsLeft = b - 1
	bT = Fn5414(m, l, e, g, 9, aV, aV)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		t = ak
		u = k
		v = e
		w = g
		x = s
		y = 4
		goto a
	}
	H = bT
	goto F
G:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = H
	goto c
I:
	m.StepsLeft = b - 1
	Fn5444(m, l, al, z, A, d)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		t = al
		u = aX
		v = aY
		w = aZ
		x = a0
		y = 5
		goto a
	}
	goto c
J:
	m.G0 = E + 16
	goto K
}
func Fn5971(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bF, bG, bH, bI, bJ, j, bK, bL, bM, bN, bO, bP, bQ, d, c int32
	var aA, aB, aC, aD, aE, bR, bS, bT, bU, bV, bW, bX, D, bY, E, aF int32
	var aG, bZ, aH, Q, b0, R, S, aI, b1, aJ, T, b2, F, aK, s, G int32
	var U, g, H, b3, aL, b4, aM, aN, V, b5, aO, b6, b7, b8, b9, ca int32
	var cb, cc, aP, cd, ce, cf, cg, ch, ci, cj, aQ, ck, n, t, W, aR int32
	var cl, aS, aT, cm, aU, cn, aV, X, co, aW, aX, aY, Y, Z, aZ, cp int32
	var cq, a0, aa, a1, a2, a3, o, ab, cr, a4, a5, cs, ct, cu, cv, cw int32
	var a6, cx, cy, ac, a7, cz, cA, cB, cC, cD, cE, cF, a8, cG, cH, I int32
	var cI, ad, ae, cJ, a9, cK, cL, cM, cN, cO, cP, cQ, cR, ba, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, bb, c2, c3, c4, c5, c6, bc, c7 int32
	var af, c8, e, ag, c9, da, u, db, bd, be, dc, p, v, h, dd, de int32
	var bf, ah, bg, df, ai, w, dg, dh, bh, di, aj, dj, bi, dk, dl, ak int32
	var bj, dm, dn, al, am, an, bk, do, dp, bl, ao, bm, bn, bo, bp, ap int32
	var dq, dr, x, y, q, ds, J, dt, du, dv, dw, dx, z, dy, dz, dA int32
	var dB, dC, r, K, bq, br, bs, dD, dE, dF, dG, dH, dI, dJ, aq, dK int32
	var dL, k, bt, A, L, N, dM, bu, dN, dO, B, dP, ar, dQ, as, O int32
	var dR, dS, bv, P, bw, dT, at, dU, dV, au, dW, bx, by, bz, dX, bA int32
	var bB, bC, dY, dZ, d0, d1, d2, d3, C, d4, d5, d6, bD, d7, bE, i int32
	var d8, av, aw, ax, ay, az, d9, ea, eb, ec, ed, ee, l, ef, eg, eh int32
	f = 0
	bF = m.G1
	if bF == 2 {
		goto l
	}
	d = l0
	c = l1
	aA = f
	aB = f
	aC = f
	aD = f
	aE = f
m:
	bR = m.G1
	if bR == 2 {
		goto n
	}
	D = f
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	aK = f
	s = aA
	G = aB
	U = aC
	g = aD
	H = aE
q:
	b3 = m.G1
	if G != 0 {
		goto r
	}
	aL = 1
s:
	if aL == 0 {
		i = g
		goto a
	}
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	V = G
u:
	b5 = m.G1
	aO = 0
	if base.B2i32(b5 == aO)|base.B2i32(D == aO) != 0 {
		goto v
	}
	af = d
w:
	c8 = m.G1
	if c8 == 0 {
		goto x
	}
	e = af
	ag = V
f:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	u = ag
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	p = s
	v = u
	h = g
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	ai = p
	w = v
D:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(D == 1) != 0 {
		goto E
	}
	aj = ai
F:
	dj = m.G1
	if dj == 0 {
		goto G
	}
	bp = aj
	ap = w
H:
	dq = m.G1
	if dq == 0 {
		goto I
	}
J:
	x = bp
	y = ap
	q = h
c:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(D == 2) != 0 {
		goto K
	}
	bE = q
L:
	i = bE
a:
	d8 = m.G1
	if d8 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 28
	bJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	d = bK
	c = bL
	aA = bM
	aB = bN
	aC = bQ
	aD = bO
	aE = bP
	goto m
e:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = az
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = U
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 28
	m.StepsLeft = b
	return 0
n:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	D = bX
	goto o
p:
	E = 0
	aF = d & 3
	aG = base.B2i32(d == E) | base.B2i32(aF != E)
	if aG == E {
		goto N
	}
	aH = 1
	Q = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(Q) <= 5)&(int32(base.Ui32(int32(43))>>(uint(Q)%32))&aH) == 0 {
		R = d&aH | 20
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[92])))
	R = b0
g:
	S = 0
	aI = base.B2i32(c == S) | base.B2i32(c&3 != S)
	if aI == S {
		goto O
	}
	aJ = 1
	T = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(T) <= 5)&(int32(base.Ui32(int32(43))>>(uint(T)%32))&aJ) == 0 {
		F = c&aJ | 20
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[92])))
	F = b2
h:
	aK = aG
	s = F
	G = base.B2i32(R != F)
	U = aF
	g = E
	H = aI
	goto q
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	R = bZ & 31
	goto g
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	F = b1 & 31
	goto h
r:
	aL = b3
	goto s
t:
	if aK != 0 {
		e = d
		ag = G
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = base.B2i32(aM&31 != 10)
	if aM&31 != 10 {
		e = d
		ag = aN
		goto f
	}
	V = aN
	goto u
v:
	b6 = m.G1
	if b6 == 2 {
		goto P
	}
	aP = f
Q:
	cd = m.G1
	if cd == 2 {
		goto R
	}
	aQ = f
S:
	ck = m.G1
	if ck == 0 {
		goto T
	}
	ab = aP
U:
	cr = m.G1
	a4 = 0
	if base.B2i32(cr == a4)|base.B2i32(aQ == a4) != 0 {
		goto V
	}
W:
	cW = m.G1
	if cW == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c7 = m.G1
	if c7 == 1 {
		av = d
		aw = s
		ax = V
		ay = g
		az = 0
		goto e
	}
	af = bc
	goto w
P:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aP = cc
	goto Q
Y:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + bb
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ab
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + bb
	bc = 0
	goto i
R:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aQ = cj
	goto S
T:
	n = 0
	if c == n {
		o = n
		goto b
	}
	if c&3 != 0 {
		o = n
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&31 != 10 {
		o = n
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if (t^W)&8192 != 0 {
		o = n
		goto b
	}
	aR = W & 16384
	if aR == 0 {
		goto Z
	}
	aS = int32(uint32(W)>>15) & 511
aa:
	aT = t & 16384
	if aT == 0 {
		goto ab
	}
	aU = int32(uint32(t)>>15) & 511
ac:
	if aS != aU {
		o = n
		goto b
	}
	if aR != 0 {
		goto ad
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aV = cn
ae:
	if aT != 0 {
		goto af
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 1073741824 <= uint32(X) {
		goto ag
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = X
	aX = co
ah:
	aY = aW << 2
	if aY != 0 {
		goto ai
	}
aj:
	a2 = 0
ak:
	if a2 != 0 {
		goto al
	}
	a3 = 6
am:
	o = a3
b:
	bc = o
	goto i
ag:
	ab = X
	goto U
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aS = cl
	goto aa
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aU = cm
	goto ac
ad:
	aV = d + 12
	goto ae
af:
	aW = int32(uint32(t)>>15) & 511
	aX = c + 12
	goto ah
ai:
	Y = aV
	Z = aX
	aZ = aY
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	a0 = cp - cq
	if a0 != 0 {
		a2 = a0
		goto ak
	}
	aa = 1
	a1 = aZ - aa
	if a1 != 0 {
		Y = Y + aa
		Z = Z + aa
		aZ = a1
		goto an
	}
	goto aj
al:
	a3 = 0
	goto am
V:
	a5 = 0
	cs = m.G1
	if cs == 2 {
		goto ao
	}
	ac = 4
	a7 = a5
ap:
	cz = m.G1
	if cz == 2 {
		goto aq
	}
	a8 = a5
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	ad = ac
	ae = a7
at:
	cJ = m.G1
	a9 = 0
	if base.B2i32(cJ == a9)|base.B2i32(a8 == a9) != 0 {
		goto au
	}
av:
	cL = m.G1
	if cL == 0 {
		goto aw
	}
ax:
	cV = m.G1
	if cV == 1 {
		goto Y
	}
	goto W
ao:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	cy = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ac = cx
	a7 = cy
	goto ap
ay:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ad
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ae
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto ax
aq:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a8 = cF
	goto ar
as:
	cH = m.G0
	I = cH - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I))) = ac
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ab
	cI = *(*int32)(unsafe.Add(a, _consts[93]))
	ad = cI
	ae = I
	goto at
au:
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16959708, ae)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto ay
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return af
y:
	if e != c {
		da = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
		u = da & 32
		goto z
	}
	m.StepsLeft = b
	return 6
A:
	if u != 0 {
		x = s
		y = u
		q = g
		goto c
	}
	if e == 0 {
		i = g
		goto a
	}
	if U == 0 {
		be = *(*int32)(unsafe.Add(a, uint32(e+4)))
		dc = *(*int32)(unsafe.Add(a, _consts[5]))
		p = base.B2i32(be != dc)
		v = be
		h = 0
		goto B
	}
	bd = 0
	if H|base.B2i32(e&1 == bd) == bd {
		x = s
		y = u
		q = g
		goto c
	}
	i = g
	goto a
C:
	if p != 0 {
		bp = p
		ap = v
		goto H
	}
	if H != 0 {
		x = p
		y = v
		q = h
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if de&31 != 5 {
		x = p
		y = v
		q = h
		goto c
	}
	bf = 12
	ah = *(*int32)(unsafe.Add(a, uint32(e+bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(c+bf)))
	df = base.B2i32(ah != bg)
	if ah != bg {
		i = h
		goto a
	}
	ai = df
	w = ah
	goto D
E:
	m.StepsLeft = b - 1
	dh = Fn7639(m, e, c)
	a = m.M
	b = m.StepsLeft
	bh = 1
	di = m.G1
	if di == bh {
		av = e
		aw = ai
		ax = w
		ay = h
		az = bh
		goto e
	}
	aj = dh
	goto F
G:
	if aj == 0 {
		i = h
		goto a
	}
	bi = e + 16
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dk&32 != 0 {
		goto az
	}
	ak = bi
aA:
	bj = c + 16
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dm&32 != 0 {
		goto aB
	}
	al = bj
aC:
	if al == ak {
		i = 6
		goto a
	}
	if w != 0 {
		goto aD
	}
aE:
	bn = 0
aF:
	if bn != 0 {
		goto aG
	}
	bo = 6
aH:
	m.StepsLeft = b
	return bo
az:
	dl = *(*int32)(unsafe.Add(a, uint32(bi)))
	ak = dl
	goto aA
aB:
	dn = *(*int32)(unsafe.Add(a, uint32(bj)))
	al = dn
	goto aC
aD:
	am = ak
	an = al
	bk = w
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bl = do - dp
	if bl != 0 {
		bn = bl
		goto aF
	}
	ao = 1
	bm = bk - ao
	if bm != 0 {
		am = am + ao
		an = an + ao
		bk = bm
		goto aI
	}
	goto aE
aG:
	bo = 0
	goto aH
I:
	dr = *(*int32)(unsafe.Add(a, _consts[95]))
	if dr == ap {
		i = h
		goto a
	}
	goto J
K:
	J = 0
	dt = m.G1
	if dt == 2 {
		goto aJ
	}
	r = e
	K = c
	bq = J
	br = J
	bs = J
aK:
	dD = m.G1
	if dD == 2 {
		goto aL
	}
	aq = J
aM:
	dK = m.G1
	if dK == 0 {
		goto aN
	}
	A = bq
	L = br
	N = bs
aO:
	dM = m.G1
	bu = 0
	if base.B2i32(dM == bu)|base.B2i32(aq == bu) != 0 {
		goto aP
	}
	B = L
aQ:
	dP = m.G1
	if dP != 0 {
		goto aR
	}
	ar = base.B2i32(B == 0)
aS:
	dQ = m.G1
	if dQ == 0 {
		goto aT
	}
	bw = B
aU:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aq == 1) != 0 {
		goto aV
	}
	au = r
aW:
	dW = m.G1
	if dW != 0 {
		goto aX
	}
	if au&-3 != 0 {
		goto aY
	}
	bx = 0
aZ:
	by = bx
a0:
	bz = by
a1:
	dX = m.G1
	if dX == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d7 = m.G1
	if d7 == 1 {
		av = e
		aw = x
		ax = y
		ay = q
		az = 2
		goto e
	}
	bE = bD
	goto L
aJ:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	r = dy
	K = dC
	bq = dz
	br = dA
	bs = dB
	goto aK
k:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bC
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bB
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	bD = 0
	goto j
aL:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aq = dJ
	goto aM
aN:
	dL = m.G0
	k = dL - 32
	m.G0 = k
	bt = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bt
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 303130
	A = k
	L = bt
	N = k + 8
	goto aO
aP:
	m.StepsLeft = b - 1
	dN = Fn8624(m, L, r, 140, N)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bA = L
		bB = N
		bC = 0
		goto k
	}
	B = dN
	goto aQ
aR:
	ar = N
	goto aS
aT:
	if ar != 0 {
		P = B
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if as == 0 {
		P = as
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(as+8)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dR&15 != 1 {
		P = O
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if dS != 3406 {
		P = O
		goto d
	}
	if r == K {
		goto a3
	}
	bv = 0
a4:
	bz = bv
	goto a1
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = K
	bw = P
	goto aU
a3:
	bv = 6
	goto a4
aV:
	at = 1
	m.StepsLeft = b - 1
	dU = Fn8625(m, r, 140, at, A)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == at {
		bA = bw
		bB = ar
		bC = at
		goto k
	}
	au = dU
	goto aW
aX:
	by = au
	goto a0
aY:
	bx = 6
	goto aZ
a2:
	m.G0 = A + 32
	bD = bz
	goto j
M:
	m.StepsLeft = b
	return i
}
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aS, aT, aU, aV, aW, t, aX, aY, aZ, a0, a1, a2, a3, a4, K int32
	var w, u, x, am, L, an, N, a5, a6, a7, a8, a9, ba, bb, f, bc int32
	var ao, ap, c, D, bd, aq, be, bf, y, bg, bh, ar, bi, E, bj, bk int32
	var F, bl, as, bm, bn, bo, ac, bp, r, bq, O, br, at, bs, bt, au int32
	var av, ad, bu, P, ae, bv, aw, bw, bx, ax, h, ay, af, z, s, e int32
	var by, Q, bz, az, bA, bB, R, bC, S, bD, aA, bE, bF, d, bG, T int32
	var bH, aB, bI, bJ, U, bK, bL, bM, V, bN, bO, ag, bP, bQ, bR, g int32
	var bS, ah, bT, bU, aC, aD, aE, bV, W, bW, bX, bY, X, bZ, Y, b0 int32
	var aF, b1, b2, Z, b3, aG, b4, b5, G, b6, b7, aH, aI, H, I, A int32
	var b8, aJ, aK, B, aL, ai, b9, ca, aM, J, aa, cb, aN, aj, cc, aO int32
	var aP, ab, cd, ce, cf, ak, al, cg, aQ, aR, ch, i, j, k, l, n int32
	var o, p, q, ci, cj, ck, cl, cm, cn, v, co, cp, cq int32
	C = 0
	aS = m.G1
	if aS == 2 {
		goto f
	}
	K = l0
	w = l1
	u = l2
	x = C
	am = C
	L = C
	an = C
	N = C
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	f = C
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	c = am
	D = an
k:
	bd = m.G1
	aq = 0
	if base.B2i32(bd == aq)|base.B2i32(f == aq) != 0 {
		goto l
	}
	y = K
m:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	E = L
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	F = N
q:
	bl = m.G1
	if F != 0 {
		goto r
	}
	as = 1
s:
	if as != 0 {
		goto t
	}
	r = F
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	O = w
w:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
	au = E
y:
	av = O
	ad = au
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	P = av
	ae = D
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
	ax = y
D:
	h = ax
	ay = P
	af = u
	z = x
	s = ad
	e = ae
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if by == 0 {
		goto F
	}
	Q = ay
G:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	R = Q
I:
	bC = m.G1
	if bC == 0 {
		goto J
	}
	S = af
K:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	d = R
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	T = S
O:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 7) != 0 {
		goto P
	}
	U = T
Q:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 8) != 0 {
		goto R
	}
	V = U
S:
	bN = m.G1
	if bN == 0 {
		goto T
	}
	ag = V
U:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 9) != 0 {
		goto V
	}
	g = ag
W:
	bS = m.G1
	if bS != 0 {
		goto X
	}
	ah = base.B2i32(g&1 == 0)
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	W = ah
aa:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 10) != 0 {
		goto ab
	}
	X = W
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	Y = X
ae:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 11) != 0 {
		goto af
	}
	Z = Y
ag:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 12) != 0 {
		goto ah
	}
	G = g
ai:
	b6 = m.G1
	if b6 != 0 {
		goto aj
	}
	b7 = base.B2i32(G == 0)
	if G == 0 {
		ak = d
		al = e
		goto d
	}
	aH = b7
	aI = int32(uint32(G) >> 31)
ak:
	H = aH
	I = e
	A = aI
c:
	b8 = m.G1
	if b8 == 0 {
		goto al
	}
	B = A
	aL = H
	ai = I
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	ab = d
ao:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 13) != 0 {
		goto ap
	}
aq:
	cf = m.G1
	if cf == 0 {
		goto ar
	}
	ak = ab
	al = ai
d:
	cg = m.G1
	if cg != 0 {
		goto as
	}
	aQ = ak
at:
	aR = aQ
au:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 32
	aW = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	K = aX
	w = a4
	u = aY
	x = aZ
	am = a0
	L = a2
	an = a1
	N = a3
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = q
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	m.StepsLeft = b
	return 0
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = bb
	goto i
j:
	ao = m.G0
	ap = ao - 112
	m.G0 = ap
	c = ap
	D = ao
	goto k
l:
	m.StepsLeft = b - 1
	be = Fn6098(m, K)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		i = K
		j = w
		k = u
		l = x
		n = L
		o = D
		p = N
		q = 0
		goto a
	}
	y = be
	goto m
n:
	m.StepsLeft = b - 1
	bh = Fn6098(m, w)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bi = m.G1
	if bi == ar {
		i = y
		j = w
		k = u
		l = x
		n = L
		o = D
		p = N
		q = ar
		goto a
	}
	E = bh
	goto o
p:
	bk = *(*int32)(unsafe.Add(a, _consts[96]))
	F = bk
	goto q
r:
	as = bl
	goto s
t:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	ac = F
ax:
	bp = m.G1
	if bp == 0 {
		goto ay
	}
az:
	r = ac
	goto u
aw:
	m.StepsLeft = b - 1
	bn = Fn7939(m, 16783926, 3)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		i = y
		j = w
		k = u
		l = x
		n = E
		o = D
		p = F
		q = 2
		goto a
	}
	ac = bn
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[96])) = ac
	goto az
v:
	if u != 0 {
		av = w
		ad = E
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 3
	O = c + 96
	goto w
x:
	at = 1
	m.StepsLeft = b - 1
	bs = Fn8625(m, E, 43, at, O)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == at {
		i = y
		j = O
		k = u
		l = x
		n = E
		o = D
		p = r
		q = 3
		goto a
	}
	au = bs
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 3
	P = c + 80
	ae = 2
	goto B
C:
	aw = 1
	m.StepsLeft = b - 1
	bw = Fn8625(m, y, 45, aw, P)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == aw {
		i = y
		j = P
		k = u
		l = x
		n = ad
		o = ae
		p = r
		q = 4
		goto a
	}
	ax = bw
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	Q = c - -64
	goto G
H:
	az = 1
	m.StepsLeft = b - 1
	bA = Fn8625(m, s, 43, az, Q)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == az {
		i = h
		j = Q
		k = af
		l = z
		n = s
		o = e
		p = r
		q = 5
		goto a
	}
	R = bA
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 5
	S = c + 48
	goto K
L:
	aA = 1
	m.StepsLeft = b - 1
	bE = Fn8625(m, R, r, aA, S)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == aA {
		i = h
		j = R
		k = S
		l = z
		n = s
		o = e
		p = r
		q = 6
		goto a
	}
	d = bE
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	T = c + 32
	goto O
P:
	aB = 1
	m.StepsLeft = b - 1
	bI = Fn8625(m, h, 135, aB, T)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aB {
		i = h
		j = d
		k = T
		l = z
		n = s
		o = e
		p = r
		q = 7
		goto a
	}
	U = bI
	goto Q
R:
	m.StepsLeft = b - 1
	bL = Fn3263(m, U, h, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		i = h
		j = d
		k = U
		l = z
		n = s
		o = e
		p = r
		q = 8
		goto a
	}
	V = bL
	goto S
T:
	bO = base.B2i32(0 <= V)
	if 0 <= V {
		aR = e
		goto au
	}
	ag = bO
	goto U
V:
	m.StepsLeft = b - 1
	bQ = Fn8777(m, d)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = h
		j = d
		k = ag
		l = z
		n = s
		o = e
		p = r
		q = 9
		goto a
	}
	g = bQ
	goto W
X:
	ah = z
	goto Y
Z:
	if ah == 0 {
		goto aA
	}
	aC = base.B2i32(g != 6)
	if aC == 0 {
		goto aB
	}
	aD = 0
	aE = base.B2i32(4 <= uint32(g))
	if aE == aD {
		H = aE
		I = e
		A = aD
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, _consts[97]))
	W = bV
	goto aa
aA:
	bU = base.B2i32(g == 1)
	if g == 1 {
		ak = d
		al = e
		goto d
	}
	H = bU
	I = e
	A = int32(uint32(g) >> 31)
	goto c
aB:
	H = aC
	I = d
	A = 1
	goto c
ab:
	m.StepsLeft = b - 1
	bX = Fn6075(m, g, W)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = h
		j = d
		k = g
		l = W
		n = s
		o = e
		p = r
		q = 10
		goto a
	}
	X = bX
	goto ac
ad:
	if X == 0 {
		B = g
		aL = X
		ai = e
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	Y = c + 16
	goto ae
af:
	aF = 1
	m.StepsLeft = b - 1
	b1 = Fn8625(m, g, 135, aF, Y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aF {
		i = h
		j = d
		k = g
		l = Y
		n = s
		o = e
		p = r
		q = 11
		goto a
	}
	Z = b1
	goto ag
ah:
	aG = 1
	m.StepsLeft = b - 1
	b4 = Fn3263(m, Z, g, aG)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == aG {
		i = h
		j = d
		k = g
		l = Z
		n = s
		o = e
		p = r
		q = 12
		goto a
	}
	G = b4
	goto ai
aj:
	aH = Z
	aI = G
	goto ak
al:
	if A != 0 {
		goto aC
	}
	aJ = d
aD:
	if A != 0 {
		goto aE
	}
	aK = s
aF:
	h = aJ
	ay = d
	af = A
	z = H
	s = aK
	e = I
	goto E
aC:
	aJ = h
	goto aD
aE:
	aK = d
	goto aF
an:
	ca = *(*int32)(unsafe.Add(a, _consts[53]))
	if B == 0 {
		goto e
	}
	if B&3 != 0 {
		goto e
	}
	J = B + 4
b:
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if aa == 0 {
		goto aG
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if cb&8220 != 0 {
		goto aH
	}
	aO = aa
aI:
	aP = aO
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	ab = ca
	goto ao
e:
	switch B {
	case 0:
		J = 18725124
		goto b
	default:
	case 2:
		goto aK
	case 6:
		goto aL
	}
	if B&1 != 0 {
		goto aM
	}
	aM = 18726620
aN:
	J = aM
	goto b
aL:
	J = 18725120
	goto b
aK:
	J = 18725116
	goto b
aM:
	aM = 18725052
	goto aN
aG:
	aP = 0
	goto aJ
aH:
	aN = aa
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if cc&8220 != 0 {
		aN = aj
		goto aO
	}
	aO = aj
	goto aI
ap:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16965530, c)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = h
		j = ab
		k = B
		l = aL
		n = s
		o = ai
		p = r
		q = 13
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aQ = al
	goto at
av:
	m.G0 = c + 112
	m.StepsLeft = b
	return aR
}
func Fn6929(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, b1, b2, b3, b4, b5, u, b6, b7, b8, b9, ca, e, s, aq, aQ int32
	var o, cb, cc, cd, ce, cf, cg, ch, f, ci, cj, G, ck, aR, cl, cm int32
	var cn, co, cp, aS, cq, cr, H, ar, cs, ct, cu, cv, cw, cx, cy, cz int32
	var aT, cA, cB, aU, cC, cD, cE, cF, cG, cH, cI, aV, cJ, cK, cL, aW int32
	var cM, d, cN, cO, I, cP, cQ, cR, cS, cT, cU, aX, cV, cW, J, as int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, aY, c5, c6, aZ, c7, c8, c9, da int32
	var db, dc, dd, a0, de, df, dg, a1, a2, dh, c, di, K, dj, dk, a3 int32
	var a4, dl, dm, L, dn, do, dp, N, dq, dr, a5, a6, a7, at, ds, O int32
	var dt, du, a8, a9, au, q, dv, dw, P, dx, dy, dz, Q, dA, dB, av int32
	var ba, aw, dC, ax, bb, v, dD, dE, bc, bd, R, dF, ay, az, be, dG int32
	var aA, bf, bg, dH, bh, bi, bj, aB, aC, bk, dI, bl, w, t, S, T int32
	var dJ, dK, U, dL, dM, dN, bm, aD, V, W, dO, dP, X, dQ, dR, dS int32
	var aE, Y, Z, dT, dU, aa, dV, dW, dX, bn, aF, ab, ac, dY, dZ, ad int32
	var d0, d1, d2, ae, af, ag, d3, bo, d4, d5, d6, d7, d8, d9, ea, bp int32
	var eb, ec, ed, ee, ef, eg, eh, bq, ei, ej, aG, ek, br, bs, el, em int32
	var en, eo, ep, eq, er, bt, es, et, eu, ev, ew, ex, ey, x, y, z int32
	var ez, bu, eA, eB, eC, eD, eE, bv, eF, eG, A, bw, eH, eI, eJ, eK int32
	var eL, eM, eN, aH, eO, ah, eP, bx, by, bz, bA, bB, aI, ai, eQ, bC int32
	var eR, eS, aJ, eT, aj, bD, eU, eV, bE, eW, bF, eX, bG, bH, bI, eY int32
	var eZ, e0, e1, e2, e3, bJ, e4, e5, e6, ak, e7, aK, e8, bK, e9, fa int32
	var fb, fc, fd, bL, fe, ff, B, bM, fg, fh, fi, fj, fk, fl, fm, aL int32
	var fn, al, fo, bN, bO, bP, bQ, bR, aM, am, fp, bS, fq, fr, aN, fs int32
	var an, bT, ft, fu, bU, fv, bV, fw, bW, bX, bY, fx, fy, fz, fA, fB int32
	var fC, bZ, fD, fE, fF, ao, fG, b0, g, p, aO, r, C, fH, D, fI int32
	var fJ, fK, fL, ap, fM, fN, fO, fP, aP, fQ, fR, fS, fT, fU, h, i int32
	var j, k, l, n, fV, fW, fX, fY, fZ, f0, E, f1, f2, f3 int32
	F = 0
	b1 = m.G1
	if b1 == 2 {
		goto w
	}
	e = l0
	s = l1
	aq = F
	aQ = F
	o = F
x:
	cb = m.G1
	if cb == 2 {
		goto y
	}
	f = F
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	G = aQ
B:
	ck = m.G1
	aR = 0
	if base.B2i32(ck == aR)|base.B2i32(f == aR) != 0 {
		goto C
	}
	d = G
D:
	cN = m.G1
	if cN == 0 {
		goto E
	}
	I = aq
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	c = s
H:
	di = m.G1
	if di != 0 {
		goto I
	}
	K = d & 1
J:
	dj = m.G1
	if dj == 0 {
		goto K
	}
	L = K
L:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	N = L
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	a7 = N
P:
	at = a7
i:
	ds = m.G1
	if ds != 0 {
		goto Q
	}
	O = c & 1
R:
	dt = m.G1
	if dt == 0 {
		goto S
	}
	au = O
	q = o
T:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	P = au
V:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 3) != 0 {
		goto W
	}
	Q = P
X:
	dA = m.G1
	if dA == 0 {
		goto Y
	}
	ba = Q
Z:
	aw = ba
aa:
	dC = m.G1
	if dC == 0 {
		goto ab
	}
	bb = aw
	v = q
ac:
	dD = m.G1
	if dD == 0 {
		goto ad
	}
	bd = bb
	R = v
ae:
	dF = m.G1
	if dF == 0 {
		goto af
	}
	S = bd
	T = R
j:
	dJ = m.G1
	if dJ == 0 {
		goto ag
	}
	U = e
ah:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 4) != 0 {
		goto ai
	}
	bm = U
aj:
	aD = bm
	V = S
	W = T
k:
	dO = m.G1
	if dO == 0 {
		goto ak
	}
	X = aD
al:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 5) != 0 {
		goto am
	}
an:
	dS = m.G1
	if dS == 0 {
		goto ao
	}
	aE = X
	Y = V
	Z = W
l:
	dT = m.G1
	if dT == 0 {
		goto ap
	}
	aa = aE
aq:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 6) != 0 {
		goto ar
	}
	bn = aa
as:
	aF = bn
	ab = Y
	ac = Z
m:
	dY = m.G1
	if dY == 0 {
		goto at
	}
	ad = aF
au:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 7) != 0 {
		goto av
	}
aw:
	d2 = m.G1
	if d2 == 0 {
		goto ax
	}
	ae = ad
	af = ab
	ag = ac
n:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
az:
	ey = m.G1
	if ey == 0 {
		goto aA
	}
	x = ae
	y = af
	z = ag
o:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
	aK = d
aC:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(f == 10) != 0 {
		goto aD
	}
	b0 = c
aE:
	g = x
	p = b0
	aO = y
	r = aK
	C = z
p:
	fH = m.G1
	if fH == 0 {
		goto aF
	}
	D = aO
aG:
	fI = m.G1
	if fI == 0 {
		goto aH
	}
aI:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
f:
	fL = m.G1
	if fL == 0 {
		goto aK
	}
	ap = r
aL:
	fM = m.G1
	if fM == 0 {
		goto aM
	}
aN:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 12) != 0 {
		goto aO
	}
g:
	fP = m.G1
	if fP != 0 {
		goto aP
	}
	aP = base.B2i32(g == 0)
aQ:
	fQ = m.G1
	if fQ == 0 {
		goto aR
	}
aS:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 13) != 0 {
		goto aT
	}
c:
	fU = m.G1
	if fU == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = b6
	s = ca
	aq = b7
	aQ = b8
	o = b9
	goto x
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = n
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	m.StepsLeft = b
	return 0
y:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	f = ch
	goto z
A:
	cj = *(*int32)(unsafe.Add(a, _consts[98]))
	G = cj
	goto B
C:
	cl = m.G1
	if cl == 2 {
		goto aV
	}
	H = s
	ar = G
aW:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto aX
	}
	aT = 0
aY:
	if base.B2i32(cs == 0)|base.B2i32(aT == 0) != 0 {
		goto aZ
	}
	aU = H
a0:
	cC = m.G1
	if cC == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cM = m.G1
	if cM == 1 {
		h = e
		i = s
		j = aq
		k = G
		l = o
		n = 0
		goto a
	}
	d = aW
	goto D
aV:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	cr = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	H = cq
	ar = cr
	goto aW
a2:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = H
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ar
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aW = 0
	goto q
aX:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aT = cz
	goto aY
aZ:
	m.StepsLeft = b - 1
	cA = Fn8485(m, H, ar, 2)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto a2
	}
	aU = cA
	goto a0
a1:
	aW = aU
	goto q
E:
	cO = *(*int32)(unsafe.Add(a, _consts[99]))
	I = cO
	goto F
G:
	cQ = m.G1
	if cQ == 2 {
		goto a3
	}
	J = s
	as = I
a4:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto a5
	}
	aY = 0
a6:
	if base.B2i32(cX == 0)|base.B2i32(aY == 0) != 0 {
		goto a7
	}
	aZ = J
a8:
	c7 = m.G1
	if c7 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a2 = 1
	dh = m.G1
	if dh == a2 {
		h = e
		i = s
		j = I
		k = d
		l = o
		n = a2
		goto a
	}
	c = a1
	goto H
a3:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aX)))
	cW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	J = cV
	as = cW
	goto a4
ba:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = J
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = as
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	a1 = 0
	goto r
a5:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aY = c4
	goto a6
a7:
	m.StepsLeft = b - 1
	c5 = Fn8485(m, J, as, 2)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto ba
	}
	aZ = c5
	goto a8
a9:
	a1 = aZ
	goto r
I:
	K = I
	goto J
K:
	if K != 0 {
		at = K
		goto i
	}
	dk = base.B2i32(d == 0)
	if d == 0 {
		S = dk
		T = o
		goto j
	}
	a3 = d & 2
	if a3 != 0 {
		S = a3
		T = o
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = base.B2i32(a4&31 == 10)
	if a4&31 == 10 {
		at = dl
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, _consts[97]))
	L = dm
	goto L
M:
	m.StepsLeft = b - 1
	do = Fn6075(m, d, L)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		h = e
		i = c
		j = L
		k = d
		l = o
		n = 2
		goto a
	}
	N = do
	goto N
O:
	dr = base.B2i32(N == 0)
	if N == 0 {
		aD = e
		V = dr
		W = o
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = base.B2i32(a5&31 != 10)
	if a5&31 != 10 {
		aD = e
		V = a6
		W = o
		goto k
	}
	a7 = a6
	goto P
Q:
	O = at
	goto R
S:
	if O != 0 {
		bb = O
		v = o
		goto ac
	}
	du = base.B2i32(c == 0)
	if c == 0 {
		aE = e
		Y = du
		Z = o
		goto l
	}
	a8 = c & 2
	if a8 != 0 {
		aE = e
		Y = a8
		Z = o
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = a9
	q = base.B2i32(a9&31 == 10)
	goto T
U:
	if q != 0 {
		aw = au
		goto aa
	}
	dw = *(*int32)(unsafe.Add(a, _consts[97]))
	P = dw
	goto V
W:
	m.StepsLeft = b - 1
	dy = Fn6075(m, c, P)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = c
		j = P
		k = d
		l = q
		n = 3
		goto a
	}
	Q = dy
	goto X
Y:
	dB = base.B2i32(Q == 0)
	if Q == 0 {
		aF = e
		ab = dB
		ac = q
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 10 {
		aF = e
		ab = av
		ac = q
		goto m
	}
	ba = av
	goto Z
ab:
	ax = aw & 8192
	if ax != 0 {
		bd = ax
		R = q
		goto ae
	}
	x = e
	y = ax
	z = q
	goto o
ad:
	dE = base.B2i32(c < 0)
	if c < 0 {
		x = e
		y = dE
		z = v
		goto o
	}
	bc = base.B2i32(c != 1)
	if c != 1 {
		g = e
		p = c
		aO = bc
		r = d
		C = v
		goto p
	}
	ae = e
	af = bc
	ag = v
	goto n
af:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&16384 == 0 {
		goto bb
	}
	aA = 1
	bf = ay & 16744448
	if bf == 0 {
		w = aA
		goto b
	}
	bg = c + 12
	dH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dH == 0 {
		goto bc
	}
	t = 0
h:
	if t != 0 {
		ae = e
		af = t
		ag = R
		goto n
	}
	g = e
	p = c
	aO = t
	r = d
	C = R
	goto p
b:
	t = w
	goto h
s:
	w = 1
	goto b
t:
	aC = aB<<2 + bj - 4
	bk = aB
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dI != 0 {
		goto be
	}
	bl = bk - 1
	if bl != 0 {
		aC = aC - 4
		bk = bl
		goto bd
	}
	goto s
bc:
	if bf == 32768 {
		w = aA
		goto b
	}
	bi = int32(uint32(ay)>>15) & 511
	if bi == 0 {
		w = aA
		goto b
	}
	bj = bg
	aB = bi
	goto t
bf:
	bh = 1
	if az != bh {
		bj = be
		aB = az
		goto t
	}
	w = bh
	goto b
bb:
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if az == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(be)))
	if dG == 0 {
		goto bf
	}
	t = 0
	goto h
be:
	t = 0
	goto h
ag:
	dK = *(*int32)(unsafe.Add(a, _consts[97]))
	U = dK
	goto ah
ai:
	m.StepsLeft = b - 1
	dM = Fn6075(m, d, U)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		h = U
		i = c
		j = S
		k = d
		l = T
		n = 4
		goto a
	}
	bm = dM
	goto aj
ak:
	dP = *(*int32)(unsafe.Add(a, _consts[53]))
	X = dP
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16829342, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		h = X
		i = c
		j = V
		k = d
		l = W
		n = 5
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dU = *(*int32)(unsafe.Add(a, _consts[97]))
	aa = dU
	goto aq
ar:
	m.StepsLeft = b - 1
	dW = Fn6075(m, c, aa)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		h = aa
		i = c
		j = Y
		k = d
		l = Z
		n = 6
		goto a
	}
	bn = dW
	goto as
at:
	dZ = *(*int32)(unsafe.Add(a, _consts[53]))
	ad = dZ
	goto au
av:
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16829342, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = ad
		i = c
		j = ab
		k = d
		l = ac
		n = 7
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bo = 0
	d4 = m.G1
	if d4 == 2 {
		goto bg
	}
	bp = bo
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bq = bo
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	aG = bp
bl:
	ek = m.G1
	br = 0
	if base.B2i32(ek == br)|base.B2i32(bq == br) != 0 {
		goto bm
	}
bn:
	em = m.G1
	if em == 0 {
		goto bo
	}
bp:
	ex = m.G1
	if ex == 1 {
		h = ae
		i = c
		j = af
		k = d
		l = ag
		n = 8
		goto a
	}
	goto az
bg:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bp = ea
	goto bh
bq:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bs
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + bt
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aG
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + bt
	goto bp
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bq = eh
	goto bj
bk:
	ej = *(*int32)(unsafe.Add(a, _consts[100]))
	aG = ej
	goto bl
bm:
	bs = 0
	m.StepsLeft = b - 1
	Fn3993(m, aG, 16951680, bs)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bq
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bu = 0
	eA = m.G1
	if eA == 2 {
		goto br
	}
	A = d
	bw = bu
bs:
	eH = m.G1
	if eH == 2 {
		goto bt
	}
	aH = bu
bu:
	eO = m.G1
	if eO != 0 {
		goto bv
	}
	ah = base.B2i32(A&1 == 0)
bw:
	eP = m.G1
	if eP == 0 {
		goto bx
	}
	aI = A
	ai = ah
by:
	eQ = m.G1
	bC = 0
	if base.B2i32(eQ == bC)|base.B2i32(aH == bC) != 0 {
		goto bz
	}
	aJ = aI
bA:
	eT = m.G1
	if eT == 0 {
		goto bB
	}
	aj = aJ
	bD = ai
bC:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aH == 1) != 0 {
		goto bD
	}
	bF = aj
bE:
	eX = m.G1
	if eX == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e7 = m.G1
	if e7 == 1 {
		h = x
		i = c
		j = y
		k = d
		l = z
		n = 9
		goto a
	}
	aK = ak
	goto aC
br:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 8
	eE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bv)))
	eG = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	A = eF
	bw = eG
	goto bs
u:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bI
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	ak = 0
	goto d
bt:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aH = eN
	goto bu
bv:
	ah = bw
	goto bw
bx:
	if ah != 0 {
		aj = A
		bD = ah
		goto bC
	}
	bx = 0
	by = A >> 1
	bz = bx - by
	bA = base.B2i32(by == -1073741824)
	if bA != bx {
		aI = bA
		ai = bz
		goto by
	}
	bB = 1
	ak = bz<<(uint(bB)%32) | bB
	goto d
bz:
	m.StepsLeft = b - 1
	eR = Fn3269(m, ai)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bG = aI
		bH = ai
		bI = 0
		goto u
	}
	aJ = eR
	goto bA
bB:
	ak = aJ
	goto d
bD:
	m.StepsLeft = b - 1
	eV = Fn3308(m, aj)
	a = m.M
	b = m.StepsLeft
	bE = 1
	eW = m.G1
	if eW == bE {
		bG = aj
		bH = bD
		bI = bE
		goto u
	}
	bF = eV
	goto bE
bF:
	ak = bF
	goto d
aD:
	bK = 0
	e9 = m.G1
	if e9 == 2 {
		goto bG
	}
	B = c
	bM = bK
bH:
	fg = m.G1
	if fg == 2 {
		goto bI
	}
	aL = bK
bJ:
	fn = m.G1
	if fn != 0 {
		goto bK
	}
	al = base.B2i32(B&1 == 0)
bL:
	fo = m.G1
	if fo == 0 {
		goto bM
	}
	aM = B
	am = al
bN:
	fp = m.G1
	bS = 0
	if base.B2i32(fp == bS)|base.B2i32(aL == bS) != 0 {
		goto bO
	}
	aN = aM
bP:
	fs = m.G1
	if fs == 0 {
		goto bQ
	}
	an = aN
	bT = am
bR:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aL == 1) != 0 {
		goto bS
	}
	bV = an
bT:
	fw = m.G1
	if fw == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fG = m.G1
	if fG == 1 {
		h = x
		i = c
		j = y
		k = aK
		l = z
		n = 10
		goto a
	}
	b0 = ao
	goto aE
bG:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 8
	fd = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bL)))
	ff = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	B = fe
	bM = ff
	goto bH
v:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bY
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bW
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 8
	ao = 0
	goto e
bI:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aL = fm
	goto bJ
bK:
	al = bM
	goto bL
bM:
	if al != 0 {
		an = B
		bT = al
		goto bR
	}
	bN = 0
	bO = B >> 1
	bP = bN - bO
	bQ = base.B2i32(bO == -1073741824)
	if bQ != bN {
		aM = bQ
		am = bP
		goto bN
	}
	bR = 1
	ao = bP<<(uint(bR)%32) | bR
	goto e
bO:
	m.StepsLeft = b - 1
	fq = Fn3269(m, am)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		bW = aM
		bX = am
		bY = 0
		goto v
	}
	aN = fq
	goto bP
bQ:
	ao = aN
	goto e
bS:
	m.StepsLeft = b - 1
	fu = Fn3308(m, an)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fv = m.G1
	if fv == bU {
		bW = an
		bX = bT
		bY = bU
		goto v
	}
	bV = fu
	goto bT
bU:
	ao = bV
	goto e
aF:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = r
	D = base.B2i32(r == 0)
	goto aG
aH:
	if D != 0 {
		goto f
	}
	if r&3 != 0 {
		goto f
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4467(m, g, r)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = g
		i = p
		j = D
		k = r
		l = C
		n = 11
		goto a
	}
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = p
	ap = base.B2i32(p == 0)
	goto aL
aM:
	if ap != 0 {
		goto g
	}
	if p&3 != 0 {
		goto g
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4467(m, g, p)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = g
		i = p
		j = D
		k = ap
		l = C
		n = 12
		goto a
	}
	goto g
aP:
	aP = p
	goto aQ
aR:
	if aP != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fR&8 != 0 {
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn8431(m, g)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = g
		i = aP
		j = D
		k = ap
		l = C
		n = 13
		goto a
	}
	goto c
aU:
	m.StepsLeft = b
	return g
}
func Fn7050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bM, bN, bO, bP, bQ, D, bR, bS, bT, bU, bV, bW, bX, bY, c int32
	var h, J, a7, a8, a9, ba, bb, bZ, b0, b1, b2, b3, b4, b5, i, b6 int32
	var b7, ad, b8, ae, g, f, V, d, b9, bc, ca, cb, W, cc, X, cd int32
	var R, ce, cf, cg, bd, ch, be, k, ci, K, cj, L, ay, S, ck, af int32
	var az, bf, cl, aA, bg, cm, bh, aB, bi, aC, cn, co, Y, Z, ag, aD int32
	var aa, ah, cp, cq, cr, cs, ct, cu, aE, cv, cw, cx, ai, aF, aj, cy int32
	var cz, cA, cB, cC, cD, cE, aG, cF, bj, cG, cH, ak, cI, bk, cJ, cK int32
	var bl, bm, cL, cM, cN, cO, cP, cQ, aH, cR, cS, cT, bn, cU, aI, cV int32
	var e, ab, l, aJ, aK, N, cW, al, cX, cY, cZ, c0, bo, n, c1, bp int32
	var T, ac, c2, c3, E, aL, U, c4, bq, am, aM, br, c5, aN, c6, aO int32
	var bs, bt, bu, c7, c8, an, ao, aP, aQ, ap, aR, c9, da, db, dc, dd int32
	var de, aS, df, dg, dh, aq, aT, ar, di, dj, dk, dl, dm, dn, do, aU int32
	var dp, bv, dq, dr, as, ds, bw, dt, du, bx, by, dv, dw, dx, dy, dz int32
	var dA, aV, dB, dC, dD, bz, dE, bA, O, o, P, F, G, H, dF, dG int32
	var dH, aW, dI, at, bB, au, bC, aX, aY, aZ, dJ, dK, dL, av, aw, dM int32
	var dN, dO, bD, p, q, r, j, s, t, u, dP, bE, a0, a1, a2, a3 int32
	var a4, a5, dQ, dR, ax, dS, dT, dU, bF, bG, bH, bI, bJ, bK, bL, dV int32
	var dW, a6, dX, dY, dZ, v, w, x, y, z, A, B, C, d0, d1, d2 int32
	var d3, d4, d5, I, d6, d7, d8 int32
	Q = 0
	bM = m.G1
	if bM == 2 {
		goto h
	}
	c = l0
	h = l1
	J = l2
	a7 = Q
	a8 = Q
	a9 = Q
	ba = Q
	bb = Q
i:
	bZ = m.G1
	if bZ == 2 {
		goto j
	}
	i = Q
k:
	b6 = m.G1
	if b6 == 0 {
		goto l
	}
	ae = a7
	g = a8
	f = a9
	V = ba
	d = bb
m:
	b9 = m.G1
	bc = 0
	if base.B2i32(b9 == bc)|base.B2i32(i == bc) != 0 {
		goto n
	}
	W = ae
o:
	cc = m.G1
	if cc == 0 {
		goto p
	}
	X = W
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	R = J
s:
	ce = m.G1
	if ce|R != 0 {
		goto t
	}
	k = h >> 1
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	Y = c
	Z = k
	ag = R
	aD = X
	aa = g
	ah = f
w:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	aI = aD
y:
	cV = m.G1
	if cV == 0 {
		p = Y
		q = Z
		r = ag
		j = aI
		s = aa
		t = ah
		u = d
		goto b
	}
	e = Y
	ab = Z
	l = ag
	aJ = aI
	aK = aa
	N = ah
z:
	cW = m.G1
	if cW != 0 {
		goto A
	}
	al = base.B2i32(aJ == 0)
B:
	cX = m.G1
	if al|cX != 0 {
		goto C
	}
	n = ab >> 1
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	T = ab
	ac = aK
F:
	c2 = m.G1
	if c2 == 0 {
		goto G
	}
	an = e
	ao = T
	aP = n
	aQ = ac
	ap = N
	aR = d
H:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
	bA = ao
J:
	O = an
	o = bA
	P = aP
	F = aQ
	G = ap
	H = aR
c:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
	aW = O
L:
	dI = m.G1
	if dI == 0 {
		goto M
	}
	at = aW
	bB = o
	au = l
	bC = P
	aX = F
	aY = G
	aZ = H
N:
	dJ = m.G1
	if dJ == 0 {
		goto O
	}
	av = bB
	aw = bC
P:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(i == 6) != 0 {
		goto Q
	}
	bD = aw
R:
	p = at
	q = av
	r = au
	j = bD
	s = aX
	t = aY
	u = aZ
b:
	dP = m.G1
	if dP == 0 {
		goto S
	}
	bE = p
	a0 = q
	a1 = r
	a2 = j
	a3 = s
	a4 = t
	a5 = u
T:
	dQ = m.G1
	if dQ == 0 {
		goto U
	}
	ax = bE
V:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(i == 7) != 0 {
		goto W
	}
X:
	dU = m.G1
	if dU == 0 {
		goto Y
	}
	bF = ax
	bG = a0
	bH = a1
	bI = a2
	bJ = a3
	bK = a4
	bL = a5
Z:
	dV = m.G1
	if dV == 0 {
		goto aa
	}
	a6 = bF
ab:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(i == 8) != 0 {
		goto ac
	}
ad:
	dZ = m.G1
	if dZ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 32
	bQ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	bS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(D)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = bR
	h = bY
	J = bS
	a7 = bT
	a8 = bU
	a9 = bV
	ba = bW
	bb = bX
	goto i
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = C
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = B
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 32
	m.StepsLeft = b
	return 0
j:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	i = b5
	goto k
l:
	b7 = m.G0
	ad = b7 - 16
	m.G0 = ad
	b8 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ae = ad + 12
	g = base.B2i32(J != 2)
	f = ad + 8
	V = ad
	d = b8
	goto m
n:
	m.StepsLeft = b - 1
	ca = Fn6819(m, h, ae, f, d, g)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		v = c
		w = h
		x = J
		y = ae
		z = g
		A = f
		B = d
		C = 0
		goto a
	}
	W = ca
	goto o
p:
	switch W {
	case 0:
	default:
		at = c
		bB = h
		au = J
		bC = W
		aX = g
		aY = f
		aZ = d
		goto N
	case 2:
		p = c
		q = h
		r = J
		j = W
		s = g
		t = f
		u = d
		goto b
	}
	X = h & 1
	goto q
r:
	if g != 0 {
		e = c
		ab = h
		l = J
		aJ = X
		aK = g
		N = f
		goto z
	}
	R = base.B2i32(X == 0)
	goto s
t:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 1) != 0 {
		goto af
	}
	be = h
ag:
	k = be
	goto u
af:
	m.StepsLeft = b - 1
	cg = Fn5901(m, h)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ch = m.G1
	if ch == bd {
		v = c
		w = h
		x = R
		y = X
		z = g
		A = f
		B = d
		C = bd
		goto a
	}
	be = cg
	goto ag
v:
	K = 2
	if c == K {
		p = c
		q = k
		r = R
		j = K
		s = g
		t = f
		u = d
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if cj == 0 {
		bE = c
		a0 = k
		a1 = R
		a2 = K
		a3 = g
		a4 = f
		a5 = d
		goto T
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if L <= k {
		p = c
		q = k
		r = L
		j = K
		s = g
		t = f
		u = d
		goto b
	}
	if k < 0 {
		goto ah
	}
	S = k
ai:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ck&32 == 0 {
		goto aj
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aA = *(*int32)(unsafe.Add(a, uint32(cl+S<<2)))
	if aA == -1 {
		p = c
		q = S
		r = L
		j = K
		s = aA
		t = f
		u = d
		goto b
	}
	bg = c + 48
	cm = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = bg
	aB = aA
	bi = f
	aC = cm
ak:
	cn = *(*int32)(unsafe.Add(a, uint32(aC+S<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Y = co
	Z = cn - aB
	ag = bh
	aD = aC
	aa = aB
	ah = bi
	goto w
ah:
	ay = k + L
	if ay <= 0 {
		p = c
		q = ay
		r = L
		j = K
		s = g
		t = f
		u = d
		goto b
	}
	S = ay
	goto ai
aj:
	af = c + 36
	az = *(*int32)(unsafe.Add(a, uint32(af+S<<2)))
	if az == -1 {
		p = c
		q = S
		r = L
		j = K
		s = az
		t = af
		u = d
		goto b
	}
	bf = L << 2
	bh = bf
	aB = az
	bi = af
	aC = af + bf
	goto ak
x:
	cq = m.G1
	if cq == 2 {
		goto al
	}
	ai = Y
	aF = aa
	aj = Z
am:
	cy = m.G1
	if cy == 2 {
		goto an
	}
	aG = 0
ao:
	cF = m.G1
	bj = 0
	if base.B2i32(cF == bj)|base.B2i32(aG == bj) != 0 {
		goto ap
	}
	ak = aj
aq:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(aG == 1) != 0 {
		goto ar
	}
as:
	cK = m.G1
	if cK == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cU = m.G1
	if cU == 1 {
		v = Y
		w = Z
		x = ag
		y = aD
		z = aa
		A = ah
		B = d
		C = 2
		goto a
	}
	aI = bn
	goto y
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aE)))
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ai = cv
	aF = cw
	aj = cx
	goto am
e:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = bm
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = ai
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bl
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	bn = 0
	goto d
an:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aG = cE
	goto ao
ap:
	m.StepsLeft = b - 1
	cG = Fn7622(m, ai, aF, aj)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		bl = aj
		bm = 0
		goto e
	}
	ak = cG
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn7608(m, ak, ai)
	a = m.M
	b = m.StepsLeft
	bk = 1
	cJ = m.G1
	if cJ == bk {
		bl = ak
		bm = bk
		goto e
	}
	goto as
at:
	bn = ak
	goto d
A:
	al = aJ
	goto B
C:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 3) != 0 {
		goto au
	}
	bo = al
av:
	n = bo
	goto D
au:
	m.StepsLeft = b - 1
	cZ = Fn5901(m, ab)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		v = e
		w = ab
		x = l
		y = al
		z = aK
		A = N
		B = d
		C = 3
		goto a
	}
	bo = cZ
	goto av
E:
	bp = 2
	T = bp
	ac = base.B2i32(e == bp)
	goto F
G:
	if ac != 0 {
		O = e
		o = T
		P = n
		F = ac
		G = N
		H = d
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c3 == 0 {
		bF = e
		bG = T
		bH = l
		bI = n
		bJ = ac
		bK = N
		bL = d
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if E <= n {
		O = e
		o = T
		P = n
		F = E
		G = N
		H = d
		goto c
	}
	if n < 0 {
		goto aw
	}
	U = n
ax:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if c4&32 == 0 {
		goto ay
	}
	br = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aN = *(*int32)(unsafe.Add(a, uint32(c5+U<<(uint(br)%32))))
	if aN == -1 {
		O = e
		o = br
		P = U
		F = E
		G = aN
		H = d
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e+48)))
	aO = aN
	bs = d
	bt = c6
az:
	bu = U << 2
	c7 = *(*int32)(unsafe.Add(a, uint32(bt+bu)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	an = c8
	ao = c7 - aO
	aP = bu
	aQ = E
	ap = aO
	aR = bs
	goto H
aw:
	aL = n + E
	if aL <= 0 {
		O = e
		o = T
		P = aL
		F = E
		G = N
		H = d
		goto c
	}
	U = aL
	goto ax
ay:
	bq = 2
	am = e + 36
	aM = *(*int32)(unsafe.Add(a, uint32(am+U<<(uint(bq)%32))))
	if aM == -1 {
		O = e
		o = bq
		P = U
		F = E
		G = aM
		H = am
		goto c
	}
	aO = aM
	bs = am
	bt = am + E<<2
	goto az
I:
	da = m.G1
	if da == 2 {
		goto aA
	}
	aq = an
	aT = ap
	ar = ao
aB:
	di = m.G1
	if di == 2 {
		goto aC
	}
	aU = 0
aD:
	dp = m.G1
	bv = 0
	if base.B2i32(dp == bv)|base.B2i32(aU == bv) != 0 {
		goto aE
	}
	as = ar
aF:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(aU == 1) != 0 {
		goto aG
	}
aH:
	du = m.G1
	if du == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dE = m.G1
	if dE == 1 {
		v = an
		w = ao
		x = l
		y = aP
		z = aQ
		A = ap
		B = aR
		C = 4
		goto a
	}
	bA = bz
	goto J
aA:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aS)))
	dg = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aq = df
	aT = dg
	ar = dh
	goto aB
g:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = by
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aq
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bx
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bz = 0
	goto f
aC:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aU = do
	goto aD
aE:
	m.StepsLeft = b - 1
	dq = Fn7622(m, aq, aT, ar)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bx = ar
		by = 0
		goto g
	}
	as = dq
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn7608(m, as, aq)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dt = m.G1
	if dt == bw {
		bx = as
		by = bw
		goto g
	}
	goto aH
aI:
	bz = as
	goto f
K:
	m.StepsLeft = b - 1
	dG = Fn3077(m, l, o)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		v = O
		w = o
		x = l
		y = P
		z = F
		A = G
		B = H
		C = 5
		goto a
	}
	aW = dG
	goto L
M:
	p = aW
	q = o
	r = l
	j = l
	s = F
	t = G
	u = H
	goto b
O:
	dK = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(V)+12))
	av = dL
	aw = dK
	goto P
Q:
	m.StepsLeft = b - 1
	dN = Fn7051(m, at, av, aw, au)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		v = at
		w = av
		x = au
		y = aw
		z = aX
		A = aY
		B = aZ
		C = 6
		goto a
	}
	bD = dN
	goto R
S:
	m.G0 = V + 16
	m.StepsLeft = b
	return j
U:
	dR = *(*int32)(unsafe.Add(a, _consts[53]))
	ax = dR
	goto V
W:
	m.StepsLeft = b - 1
	Fn3993(m, ax, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		v = ax
		w = a0
		x = a1
		y = a2
		z = a3
		A = a4
		B = a5
		C = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dW = *(*int32)(unsafe.Add(a, _consts[53]))
	a6 = dW
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, a6, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		v = a6
		w = bG
		x = bH
		y = bI
		z = bJ
		A = bK
		B = bL
		C = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, dg, dh, di, dj, dk, e, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, K, R, c, a0, bO, bP, ah, ai, S, T, U, V, dx int32
	var dy, dz, dA, dB, dC, dD, j, dE, bQ, bR, a1, d, dF, bS, W, dG int32
	var dH, dI, dJ, dK, X, dL, dM, dN, dO, dP, f, bT, bU, a2, a3, dQ int32
	var dR, dS, dT, dU, dV, dW, aj, dX, bV, ak, al, dY, bW, dZ, bX, d0 int32
	var d1, y, d2, am, a4, an, ao, d3, bY, bZ, ap, aq, d4, b0, d5, d6 int32
	var b1, d7, b2, a5, d8, d9, b3, ea, b4, b5, a6, a7, eb, ec, ed, ee int32
	var b6, D, ef, b7, a8, a9, ba, bb, bc, eg, eh, ei, ej, ek, el, Y int32
	var em, en, eo, ep, eq, er, b8, b9, ar, as, es, ca, et, eu, cb, ev int32
	var cc, at, ew, cd, ce, ex, ey, bd, be, ez, eA, cf, bf, k, au, bg int32
	var eB, bh, cg, E, ch, ci, F, bi, bj, bk, bl, eC, bm, G, av, eD int32
	var cj, ck, cl, bn, bo, eE, eF, eG, bp, eH, L, bq, eI, z, A, l int32
	var n, eJ, eK, eL, H, eM, eN, eO, cm, aw, cn, br, bs, ax, eP, Z int32
	var eQ, eR, eS, eT, eU, aa, eV, eW, eX, eY, eZ, g, co, cp, bt, bu int32
	var e0, e1, e2, e3, e4, e5, e6, ay, e7, cq, az, aA, e8, cr, e9, cs int32
	var fa, fb, B, fc, aB, bv, aC, aD, fd, ct, cu, aE, aF, fe, cv, ff int32
	var fg, cw, fh, cx, bw, fi, fj, cy, fk, cz, cA, bx, by, fl, fm, fn int32
	var fo, cB, I, fp, cC, bz, bA, bB, bC, bD, fq, fr, fs, ft, fu, fv int32
	var ab, fw, fx, fy, fz, fA, fB, cD, cE, aG, aH, fC, cF, fD, fE, fF int32
	var cG, aI, fG, cH, cI, fH, fI, bE, fJ, fK, bF, cJ, fL, fM, aJ, ac int32
	var aK, aL, ad, aM, aN, fN, fO, fP, bG, fQ, cK, ae, cL, cM, aO, cN int32
	var cO, cP, cQ, fR, cR, aP, bH, fS, aQ, fT, fU, fV, fW, fX, N, fY int32
	var fZ, f0, f1, f2, f3, aR, J, C, bI, cS, cT, f4, f5, f6, f7, f8 int32
	var f9, ga, bJ, gb, gc, cU, cV, O, cW, af, gd, ge, cX, gf, gg, bK int32
	var gh, cY, cZ, P, gi, aS, gj, gk, c0, gl, aT, gm, gn, aU, gp, bL int32
	var gq, c1, gr, aV, c2, gs, c3, c4, ag, gt, c5, bM, gu, c6, c7, c8 int32
	var gv, gw, gx, gy, gz, gA, Q, gB, gC, gD, c9, gE, da, aW, aX, db int32
	var dc, gF, aY, dd, bN, de, gG, df, aZ, o, p, q, r, s, t, u int32
	var v, w, x, gH, gI, gJ, gK, gL, gM, h, gN, gO, gP int32
	i = 0
	dg = m.G1
	if dg == 2 {
		goto r
	}
	K = l0
	R = l1
	c = l2
	a0 = i
	bO = i
	bP = i
	ah = i
	ai = i
	S = i
	T = i
	U = i
	V = i
s:
	dx = m.G1
	if dx == 2 {
		goto t
	}
	j = i
u:
	dE = m.G1
	if dE == 0 {
		goto v
	}
	a1 = bO
	d = bP
w:
	dF = m.G1
	bS = 0
	if base.B2i32(dF == bS)|base.B2i32(j == bS) != 0 {
		goto x
	}
y:
	eq = m.G1
	if eq == 0 {
		goto z
	}
	ar = a0
	as = a1
A:
	es = m.G1
	if as != 0 {
		goto B
	}
	ca = 1
C:
	if ca != 0 {
		goto D
	}
	at = ar
E:
	ew = m.G1
	if ew == 0 {
		goto F
	}
	bf = at
	k = as
	au = ah
	bg = ai
G:
	eB = m.G1
	if eB == 0 {
		goto H
	}
	cg = bg
I:
	E = R
	ch = bf
	ci = au
	F = cg
	bi = S
	bj = T
	bk = U
	bl = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC == 0 {
		goto K
	}
	G = ch
	av = ci
L:
	eD = m.G1
	if eD == 0 {
		goto M
	}
	bo = av
N:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(j == 2) != 0 {
		goto O
	}
	bp = G
P:
	eH = m.G1
	if eH == 0 {
		goto Q
	}
R:
	L = bp
	bq = bo
S:
	eI = m.G1
	if eI == 0 {
		goto T
	}
	z = bi
	A = bj
	l = bk
	n = bl
U:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(j == 3) != 0 {
		goto V
	}
	H = bq
W:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
Y:
	eO = m.G1
	if eO == 0 {
		goto Z
	}
	br = E
	bs = L
	ax = F
aa:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(j == 5) != 0 {
		goto ab
	}
ac:
	fA = m.G1
	if fA == 0 {
		goto ad
	}
	aG = br
	aH = bs
ae:
	fC = m.G1
	if aG != 0 {
		goto af
	}
	cF = 1
ag:
	if cF != 0 {
		goto ah
	}
	aI = aH
ai:
	fG = m.G1
	if fG == 0 {
		goto aj
	}
	aJ = aG
	ac = aI
	aK = k
	aL = H
	ad = ax
	aM = z
	aN = A
ak:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(j == 7) != 0 {
		goto al
	}
	bG = aJ
am:
	fQ = m.G1
	if fQ == 0 {
		aW = bG
		aX = ac
		db = aK
		dc = ad
		goto an
	}
	cK = bG
	ae = ac
	cL = aK
	cM = aL
	aO = ad
	cN = aM
	cO = aN
	cP = l
	cQ = n
ao:
	fR = m.G1
	if fR == 0 {
		goto ap
	}
	aP = cK
	bH = cL
aq:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(j == 8) != 0 {
		goto ar
	}
	da = aP
as:
	aW = da
	aX = ae
	db = bH
	dc = aO
an:
	gF = m.G1
	if gF == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 48
	dk = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	do = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+36))
	du = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = dl
	R = dw
	c = dm
	a0 = dn
	bO = do
	bP = dp
	ah = dq
	ai = dr
	S = ds
	T = dt
	U = du
	V = dv
	goto s
a:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = x
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = w
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 48
	m.StepsLeft = b
	return 0
t:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	j = dD
	goto u
v:
	bQ = m.G0
	bR = bQ - 288
	m.G0 = bR
	a1 = bQ
	d = bR
	goto w
x:
	W = 0
	dG = m.G1
	if dG == 2 {
		goto au
	}
	f = c
	bT = W
	bU = W
	a2 = W
	a3 = W
av:
	dQ = m.G1
	if dQ == 2 {
		goto aw
	}
	aj = W
ax:
	dX = m.G1
	if dX == 0 {
		goto ay
	}
	ak = bT
	al = bU
az:
	dY = m.G1
	if al != 0 {
		goto aA
	}
	bW = 1
aB:
	if bW == 0 {
		D = ak
		goto b
	}
	dZ = m.G1
	bX = 0
	if base.B2i32(dZ == bX)|base.B2i32(aj == bX) != 0 {
		goto aC
	}
aD:
	d1 = m.G1
	if d1 == 0 {
		goto aE
	}
	am = ak
	a4 = al
	an = a2
	ao = a3
aF:
	d3 = m.G1
	if d3 == 0 {
		goto aG
	}
	ap = am
	aq = a4
aH:
	d4 = m.G1
	if aq != 0 {
		goto aI
	}
	b0 = 1
aJ:
	if b0 != 0 {
		goto aK
	}
	a5 = ap
aL:
	d8 = m.G1
	if d8 == 0 {
		goto aM
	}
	b4 = a5
	b5 = aq
aN:
	a6 = b4
	a7 = b5
aO:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aj == 2) != 0 {
		goto aP
	}
aQ:
	ed = m.G1
	if ed == 0 {
		goto aR
	}
	b6 = a6
aS:
	D = b6
b:
	ef = m.G1
	b7 = 3145728
	if base.B2i32(ef == 0)&base.B2i32(D&b7 == b7) != 0 {
		goto aT
	}
h:
	ep = m.G1
	if ep == 1 {
		o = R
		p = a0
		q = a1
		r = ah
		s = ai
		t = S
		u = T
		v = U
		w = V
		x = 0
		goto a
	}
	goto y
au:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	dM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f = dL
	bT = dP
	bU = dM
	a2 = dO
	a3 = dN
	goto av
d:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bc
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = ba
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	goto h
aw:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aj = dW
	goto ax
ay:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = bV
	al = base.B2i32(bV&1074288640 == 0)
	goto az
aA:
	bW = dY
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn7531(m, f)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		a8 = ak
		a9 = al
		ba = a2
		bb = a3
		bc = 0
		goto d
	}
	goto aD
aE:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&8192 == 0 {
		D = y
		goto b
	}
	if f == 0 {
		D = y
		goto b
	}
	if f&3 != 0 {
		D = y
		goto b
	}
	if y&1073745920 == 0 {
		D = y
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	am = y
	a4 = 1
	an = base.B2i32(uint32(y&532676608) < 12582912)
	ao = d2
	goto aF
aG:
	if an != 0 {
		a6 = am
		a7 = a4
		goto aO
	}
	bY = 127
	bZ = int32(uint32(am)>>22) & bY
	ap = bZ
	aq = base.B2i32(bZ != bY)
	goto aH
aI:
	b0 = d4
	goto aJ
aK:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aj == 1) != 0 {
		goto aU
	}
	b2 = ap
aV:
	a5 = b2
	goto aL
aU:
	m.StepsLeft = b - 1
	d6 = Fn3568(m, f)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	d7 = m.G1
	if d7 == b1 {
		a8 = ap
		a9 = aq
		ba = an
		bb = ao
		bc = b1
		goto d
	}
	b2 = d6
	goto aV
aM:
	m.StepsLeft = b - 1
	d9 = Fn3575(m, a5)
	a = m.M
	b = m.StepsLeft
	b3 = d9 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = b3
	b5 = ea
	goto aN
aP:
	m.StepsLeft = b - 1
	Fn7521(m, f, ao, 0, a7)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		a8 = a6
		a9 = a7
		ba = an
		bb = ao
		bc = 2
		goto d
	}
	goto aQ
aR:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	b6 = ee
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(f))) = D & -3145729
	goto h
z:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = 127
	b9 = int32(uint32(er)>>22) & b8
	ar = b9
	as = base.B2i32(b9 != b8)
	goto A
B:
	ca = es
	goto C
D:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(j == 1) != 0 {
		goto aW
	}
	cc = ar
aX:
	at = cc
	goto E
aW:
	m.StepsLeft = b - 1
	eu = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	cb = 1
	ev = m.G1
	if ev == cb {
		o = R
		p = ar
		q = as
		r = ah
		s = ai
		t = S
		u = T
		v = U
		w = V
		x = cb
		goto a
	}
	cc = eu
	goto aX
F:
	cd = 0
	if at < cd {
		bd = cd
		goto i
	}
	ce = at & 16777215
	ex = *(*int32)(unsafe.Add(a, _consts[21]))
	if ex <= ce {
		bd = 0
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[22])))
	bd = ey
i:
	be = c + 16
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ez&32 != 0 {
		goto aY
	}
	cf = be
aZ:
	bf = cf
	k = be
	au = base.B2i32(K <= 0)
	bg = bd
	goto G
aY:
	eA = *(*int32)(unsafe.Add(a, uint32(be)))
	cf = eA
	goto aZ
H:
	if au != 0 {
		cK = R
		ae = bf
		cL = k
		cM = au
		aO = bg
		cN = S
		cO = T
		cP = U
		cQ = V
		goto ao
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh
	cg = bh
	goto I
K:
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bm
	G = bm
	av = base.B2i32(bm == 0)
	goto L
M:
	if av != 0 {
		bn = av
		goto j
	}
	cj = G & 3
	if cj != 0 {
		bn = cj
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	cl = base.B2i32(ck&31 == 5)
	if ck&31 == 5 {
		L = G
		bq = cl
		goto S
	}
	bn = cl
j:
	bo = bn
	goto N
O:
	m.StepsLeft = b - 1
	eF = Fn6094(m, G, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		o = E
		p = G
		q = k
		r = bo
		s = F
		t = bi
		u = bj
		v = bk
		w = bl
		x = 2
		goto a
	}
	bp = eF
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bp
	goto R
T:
	z = d + 12
	A = d + 8
	l = base.B2i32(F == 0)
	n = d + 16
	goto U
V:
	m.StepsLeft = b - 1
	eK = Fn3602(m, c, L)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		o = E
		p = L
		q = k
		r = bq
		s = F
		t = z
		u = A
		v = l
		w = n
		x = 3
		goto a
	}
	H = eK
	goto W
X:
	m.StepsLeft = b - 1
	Fn7844(m, L, n, l, z, A, H)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		o = E
		p = L
		q = k
		r = H
		s = F
		t = z
		u = A
		v = l
		w = n
		x = 4
		goto a
	}
	goto Y
Z:
	cm = E + 4
	aw = F + 1
	cn = base.B2i32(aw != K)
	if aw != K {
		E = cm
		ch = cn
		ci = H
		F = aw
		bi = z
		bj = A
		bk = l
		bl = n
		goto J
	}
	br = cm
	bs = cn
	ax = aw
	goto aa
ab:
	Z = 0
	eQ = m.G1
	if eQ == 2 {
		goto a0
	}
	g = c
	co = Z
	cp = Z
	bt = Z
	bu = Z
a1:
	e0 = m.G1
	if e0 == 2 {
		goto a2
	}
	ay = Z
a3:
	e7 = m.G1
	if e7 == 0 {
		goto a4
	}
	az = co
	aA = cp
a5:
	e8 = m.G1
	if aA != 0 {
		goto a6
	}
	cr = 1
a7:
	if cr == 0 {
		I = az
		goto c
	}
	e9 = m.G1
	cs = 0
	if base.B2i32(e9 == cs)|base.B2i32(ay == cs) != 0 {
		goto a8
	}
a9:
	fb = m.G1
	if fb == 0 {
		goto ba
	}
	aB = az
	bv = aA
	aC = bt
	aD = bu
bb:
	fd = m.G1
	if fd == 0 {
		goto bc
	}
	aE = aB
	aF = bv
bd:
	fe = m.G1
	if aF != 0 {
		goto be
	}
	cv = 1
bf:
	if cv != 0 {
		goto bg
	}
	bw = aE
bh:
	fi = m.G1
	if fi == 0 {
		goto bi
	}
	cz = bw
	cA = aF
bj:
	bx = cz
	by = cA
bk:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(ay == 2) != 0 {
		goto bl
	}
bm:
	fn = m.G1
	if fn == 0 {
		goto bn
	}
	cB = bx
bo:
	I = cB
c:
	fp = m.G1
	cC = 3145728
	if base.B2i32(fp == 0)&base.B2i32(I&cC == cC) != 0 {
		goto bp
	}
k:
	fz = m.G1
	if fz == 1 {
		o = br
		p = bs
		q = k
		r = H
		s = ax
		t = z
		u = A
		v = l
		w = n
		x = 5
		goto a
	}
	goto ac
a0:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)))
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	g = eV
	co = eZ
	cp = eW
	bt = eY
	bu = eX
	goto a1
e:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bD
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bB
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 20
	goto k
a2:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	ay = e6
	goto a3
a4:
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	az = cq
	aA = base.B2i32(cq&1074288640 == 0)
	goto a5
a6:
	cr = e8
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn7531(m, g)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		bz = az
		bA = aA
		bB = bt
		bC = bu
		bD = 0
		goto e
	}
	goto a9
ba:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B&8192 == 0 {
		I = B
		goto c
	}
	if g == 0 {
		I = B
		goto c
	}
	if g&3 != 0 {
		I = B
		goto c
	}
	if B&1073745920 == 0 {
		I = B
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aB = B
	bv = 1
	aC = base.B2i32(uint32(B&532676608) < 12582912)
	aD = fc
	goto bb
bc:
	if aC != 0 {
		bx = aB
		by = bv
		goto bk
	}
	ct = 127
	cu = int32(uint32(aB)>>22) & ct
	aE = cu
	aF = base.B2i32(cu != ct)
	goto bd
be:
	cv = fe
	goto bf
bg:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(ay == 1) != 0 {
		goto bq
	}
	cx = aE
br:
	bw = cx
	goto bh
bq:
	m.StepsLeft = b - 1
	fg = Fn3568(m, g)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fh = m.G1
	if fh == cw {
		bz = aE
		bA = aF
		bB = aC
		bC = aD
		bD = cw
		goto e
	}
	cx = fg
	goto br
bi:
	m.StepsLeft = b - 1
	fj = Fn3575(m, bw)
	a = m.M
	b = m.StepsLeft
	cy = fj + 12
	fk = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = cy
	cA = fk
	goto bj
bl:
	m.StepsLeft = b - 1
	Fn7521(m, g, aD, 0, by)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bz = bx
		bA = by
		bB = aC
		bC = aD
		bD = 2
		goto e
	}
	goto bm
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	cB = fo
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(g))) = I & -3145729
	goto k
ad:
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = 127
	cE = int32(uint32(fB)>>22) & cD
	aG = base.B2i32(cE != cD)
	aH = cE
	goto ae
af:
	cF = fC
	goto ag
ah:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(j == 6) != 0 {
		goto bs
	}
	cG = aH
bt:
	aI = cG
	goto ai
bs:
	m.StepsLeft = b - 1
	fE = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		o = aG
		p = aH
		q = k
		r = H
		s = ax
		t = z
		u = A
		v = l
		w = n
		x = 6
		goto a
	}
	cG = fE
	goto bt
aj:
	cH = 0
	if aI < cH {
		bE = cH
		goto l
	}
	cI = aI & 16777215
	fH = *(*int32)(unsafe.Add(a, _consts[21]))
	if fH <= cI {
		bE = 0
		goto l
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cI<<4)+uint32(_consts[22])))
	bE = fI
l:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fJ&32 != 0 {
		goto bu
	}
	bF = k
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = fM
	ac = bF
	aK = cJ
	aL = fL
	ad = bE
	aM = bF + cJ
	aN = d + 16
	goto ak
bu:
	fK = *(*int32)(unsafe.Add(a, uint32(k)))
	bF = fK
	goto bv
al:
	m.StepsLeft = b - 1
	fO = Fn7845(m, ac, aM, ad, aN, aL, aJ)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		o = aJ
		p = ac
		q = aK
		r = aL
		s = ad
		t = aM
		u = aN
		v = l
		w = n
		x = 7
		goto a
	}
	bG = fO
	goto am
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aP = cR + ae
	bH = cR
	goto aq
ar:
	aQ = 0
	fT = m.G1
	if fT == 2 {
		goto bw
	}
	aR = c
	J = ae
	C = aP
	bI = aO
	cS = aQ
	cT = aQ
bx:
	f4 = m.G1
	if f4 == 2 {
		goto by
	}
	bJ = aQ
bz:
	gb = m.G1
	if gb == 0 {
		goto bA
	}
	O = cS
	cW = aQ
	af = cT
bB:
	gd = m.G1
	if gd == 0 {
		goto bC
	}
bD:
	ge = m.G1
	cX = 0
	if base.B2i32(ge == cX)|base.B2i32(bJ == cX) != 0 {
		goto bE
	}
	bK = aR
bF:
	gh = m.G1
	if gh == 0 {
		goto bG
	}
	cY = O
bH:
	cZ = bK
	P = cY
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = m.G1
	if gi != 0 {
		goto bJ
	}
	aS = af + 12
bK:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bJ == 1) != 0 {
		goto bL
	}
	aT = aS
bM:
	gm = m.G1
	if gm == 0 {
		goto bN
	}
	bL = P
bO:
	gq = m.G1
	if gq == 0 {
		ag = bL
		goto f
	}
	c1 = bL
bP:
	gr = m.G1
	if gr == 0 {
		goto bQ
	}
	c4 = c1
bR:
	ag = c4
f:
	gt = m.G1
	if gt != 0 {
		goto bS
	}
	c5 = ag - J
bT:
	bM = c5
m:
	gu = m.G1
	if gu == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gE = m.G1
	if gE == 1 {
		o = aP
		p = ae
		q = bH
		r = cM
		s = aO
		t = cN
		u = cO
		v = cP
		w = cQ
		x = 8
		goto a
	}
	da = c9
	goto as
bw:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 24
	fX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	fZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aR = fY
	J = fZ
	C = f0
	bI = f1
	cS = f2
	cT = f3
	goto bx
o:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = c8
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c6
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = af
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 24
	c9 = 0
	goto n
by:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bJ = ga
	goto bz
bA:
	gc = m.G0
	cU = gc - 16
	m.G0 = cU
	cV = 0
	O = cV
	cW = base.B2i32(J == cV)
	af = cU
	goto bB
bC:
	if cW != 0 {
		bM = O
		goto m
	}
	if uint32(C) <= uint32(J) {
		bM = O
		goto m
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	gf = Fn7602(m, aR)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		c6 = aR
		c7 = O
		c8 = 0
		goto o
	}
	bK = gf
	goto bF
bG:
	if bK != 0 {
		c1 = O
		goto bP
	}
	cY = J
	goto bH
bJ:
	aS = cZ
	goto bK
bL:
	m.StepsLeft = b - 1
	gk = Fn3611(m, P, C, aS, bI)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gl = m.G1
	if gl == c0 {
		c6 = aS
		c7 = P
		c8 = c0
		goto o
	}
	aT = gk
	goto bM
bN:
	if uint32(aT-9) < 5 {
		goto p
	}
	if aT == 0 {
		goto p
	}
	if aT != 32 {
		ag = P
		goto f
	}
p:
	gn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aU = P + gn
	gp = base.B2i32(uint32(aU) < uint32(C))
	if uint32(aU) < uint32(C) {
		cZ = gp
		P = aU
		goto bI
	}
	bL = aU
	goto bO
bQ:
	aV = J
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if c2 != 0 {
		goto bW
	}
bX:
	c3 = aV + 1
	if c3 != C {
		aV = c3
		goto bV
	}
	c4 = C
	goto bR
bW:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[101]))))
	if gs == 0 {
		ag = aV
		goto f
	}
	goto bX
bS:
	c5 = ag
	goto bT
bU:
	m.G0 = af + 16
	c9 = bM
	goto n
at:
	if aW <= 0 {
		goto bY
	}
	aY = db - aW
	if aY != 0 {
		goto bZ
	}
b0:
	dd = 12
	*(*int32)(unsafe.Add(a, uint32(c+dd))) = aY
	bN = *(*int32)(unsafe.Add(a, uint32(dc+dd)))
	de = aX + aY
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(gG)
	if bN < 2 {
		goto q
	}
	if bN == 0 {
		goto q
	}
	base.MemoryFill(m, de, int32(0), bN)
q:
	if K <= 0 {
		aZ = c
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if df&3145728 == 1048576 {
		aZ = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = df & -3145729
	aZ = c
g:
	m.G0 = d + 288
	m.StepsLeft = b
	return aZ
bY:
	aZ = 2
	goto g
bZ:
	base.MemoryCopy(m, aX, aW+aX, aY)
	goto b0
}
func Fn7775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, cF, cG, cH, cI, cJ, e, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, I, K, c, aJ, bt, Z, bu, aa, L, N, O, P, cW int32
	var cX, cY, cZ, c0, c1, c2, j, c3, bv, bw, d, aK, c4, bx, Q, c5 int32
	var c6, c7, c8, c9, R, da, db, dc, dd, de, f, by, bz, aL, aM, df int32
	var dg, dh, di, dj, dk, dl, ab, dm, bA, ac, ad, dn, bB, do, bC, dp int32
	var dq, y, dr, ae, aN, af, ag, ds, bD, bE, ah, ai, dt, bF, du, dv int32
	var bG, dw, bH, aO, dx, dy, bI, dz, bJ, bK, aP, aQ, dA, dB, dC, dD int32
	var bL, C, dE, bM, aR, aS, aT, aU, aV, dF, dG, dH, dI, dJ, dK, S int32
	var dL, dM, dN, dO, dP, dQ, bN, bO, aj, ak, dR, bP, dS, dT, bQ, dU int32
	var bR, al, dV, bS, bT, dW, dX, aW, aX, dY, dZ, bU, aY, am, k, aZ int32
	var d0, a0, bV, D, bW, bX, E, a1, a2, a3, a4, d1, a5, F, an, d2 int32
	var bY, bZ, b0, a6, a7, d3, d4, d5, a8, d6, J, a9, d7, z, A, l int32
	var n, d8, d9, ea, G, eb, ec, ed, b1, ao, b2, ba, bb, ap, ee, T int32
	var ef, eg, eh, ei, ej, U, ek, el, em, en, eo, g, b3, b4, bc, bd int32
	var ep, eq, er, es, et, eu, ev, aq, ew, b5, ar, as, ex, b6, ey, b7 int32
	var ez, eA, B, eB, at, be, au, av, eC, b8, b9, aw, ax, eD, ca, eE int32
	var eF, cb, eG, cc, bf, eH, eI, cd, eJ, ce, cf, bg, bh, eK, eL, eM int32
	var eN, cg, H, eO, ch, bi, bj, bk, bl, bm, eP, eQ, eR, eS, eT, eU int32
	var V, eV, eW, eX, eY, eZ, e0, ci, cj, ay, az, e1, ck, e2, e3, e4 int32
	var cl, aA, e5, cm, cn, e6, e7, bn, e8, e9, bo, co, fa, fb, aB, W int32
	var aC, aD, X, aE, aF, fc, fd, fe, bp, ff, cp, Y, cq, cr, aG, cs int32
	var ct, cu, cv, fg, cw, aH, bq, fh, fi, fj, cx, br, cy, cz, cA, fk int32
	var cB, cC, bs, cD, fl, cE, aI, o, p, q, r, s, t, u, v, w int32
	var x, fm, fn, fo, fp, fq, fr, h, fs, ft, fu int32
	i = 0
	cF = m.G1
	if cF == 2 {
		goto m
	}
	I = l0
	K = l1
	c = l2
	aJ = i
	bt = i
	Z = i
	bu = i
	aa = i
	L = i
	N = i
	O = i
	P = i
n:
	cW = m.G1
	if cW == 2 {
		goto o
	}
	j = i
p:
	c3 = m.G1
	if c3 == 0 {
		goto q
	}
	d = bt
	aK = bu
r:
	c4 = m.G1
	bx = 0
	if base.B2i32(c4 == bx)|base.B2i32(j == bx) != 0 {
		goto s
	}
t:
	dP = m.G1
	if dP == 0 {
		goto u
	}
	aj = aJ
	ak = aK
v:
	dR = m.G1
	if ak != 0 {
		goto w
	}
	bP = 1
x:
	if bP != 0 {
		goto y
	}
	al = aj
z:
	dV = m.G1
	if dV == 0 {
		goto A
	}
	aY = al
	am = Z
	k = ak
	aZ = aa
B:
	d0 = m.G1
	if d0 == 0 {
		goto C
	}
	bV = aZ
D:
	D = K
	bW = aY
	bX = am
	E = bV
	a1 = L
	a2 = N
	a3 = O
	a4 = P
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	if d1 == 0 {
		goto F
	}
	F = bW
	an = bX
G:
	d2 = m.G1
	if d2 == 0 {
		goto H
	}
	a7 = an
I:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	a8 = F
K:
	d6 = m.G1
	if d6 == 0 {
		goto L
	}
M:
	J = a8
	a9 = a7
N:
	d7 = m.G1
	if d7 == 0 {
		goto O
	}
	z = a1
	A = a2
	l = a3
	n = a4
P:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 3) != 0 {
		goto Q
	}
	G = a9
R:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
T:
	ed = m.G1
	if ed == 0 {
		goto U
	}
	ba = D
	bb = J
	ap = E
V:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	eZ = m.G1
	if eZ == 0 {
		goto Y
	}
	ay = ba
	az = bb
Z:
	e1 = m.G1
	if ay != 0 {
		goto aa
	}
	ck = 1
ab:
	if ck != 0 {
		goto ac
	}
	aA = az
ad:
	e5 = m.G1
	if e5 == 0 {
		goto ae
	}
	aB = ay
	W = aA
	aC = G
	aD = k
	X = ap
	aE = z
	aF = A
af:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
	bp = aB
ah:
	ff = m.G1
	if ff == 0 {
		br = bp
		cy = W
		cz = aD
		cA = X
		goto ai
	}
	cp = bp
	Y = W
	cq = aC
	cr = aD
	aG = X
	cs = aE
	ct = aF
	cu = l
	cv = n
aj:
	fg = m.G1
	if fg == 0 {
		goto ak
	}
	aH = cp
	bq = cr
al:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(j == 8) != 0 {
		goto am
	}
	cx = aH
an:
	br = cx
	cy = Y
	cz = bq
	cA = aG
ai:
	fk = m.G1
	if fk == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 48
	cJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = cK
	K = cV
	c = cL
	aJ = cM
	bt = cN
	Z = cP
	bu = cO
	aa = cQ
	L = cR
	N = cS
	O = cT
	P = cU
	goto n
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = x
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = w
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 48
	m.StepsLeft = b
	return 0
o:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	j = c2
	goto p
q:
	bv = m.G0
	bw = bv - 288
	m.G0 = bw
	d = bw
	aK = bv
	goto r
s:
	Q = 0
	c5 = m.G1
	if c5 == 2 {
		goto ap
	}
	f = c
	by = Q
	bz = Q
	aL = Q
	aM = Q
aq:
	df = m.G1
	if df == 2 {
		goto ar
	}
	ab = Q
as:
	dm = m.G1
	if dm == 0 {
		goto at
	}
	ac = by
	ad = bz
au:
	dn = m.G1
	if ad != 0 {
		goto av
	}
	bB = 1
aw:
	if bB == 0 {
		C = ac
		goto b
	}
	do = m.G1
	bC = 0
	if base.B2i32(do == bC)|base.B2i32(ab == bC) != 0 {
		goto ax
	}
ay:
	dq = m.G1
	if dq == 0 {
		goto az
	}
	ae = ac
	aN = ad
	af = aL
	ag = aM
aA:
	ds = m.G1
	if ds == 0 {
		goto aB
	}
	ah = ae
	ai = aN
aC:
	dt = m.G1
	if ai != 0 {
		goto aD
	}
	bF = 1
aE:
	if bF != 0 {
		goto aF
	}
	aO = ah
aG:
	dx = m.G1
	if dx == 0 {
		goto aH
	}
	bJ = aO
	bK = ai
aI:
	aP = bJ
	aQ = bK
aJ:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ab == 2) != 0 {
		goto aK
	}
aL:
	dC = m.G1
	if dC == 0 {
		goto aM
	}
	bL = aP
aN:
	C = bL
b:
	dE = m.G1
	bM = 3145728
	if base.B2i32(dE == 0)&base.B2i32(C&bM == bM) != 0 {
		goto aO
	}
g:
	dO = m.G1
	if dO == 1 {
		o = K
		p = aJ
		q = Z
		r = aK
		s = aa
		t = L
		u = N
		v = O
		w = P
		x = 0
		goto a
	}
	goto t
ap:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	db = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(R)+16))
	de = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = da
	by = de
	bz = db
	aL = dd
	aM = dc
	goto aq
d:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aV
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aT
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	goto g
ar:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ab = dl
	goto as
at:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bA
	ad = base.B2i32(bA&1074288640 == 0)
	goto au
av:
	bB = dn
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn7531(m, f)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		aR = ac
		aS = ad
		aT = aL
		aU = aM
		aV = 0
		goto d
	}
	goto ay
az:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&8192 == 0 {
		C = y
		goto b
	}
	if f == 0 {
		C = y
		goto b
	}
	if f&3 != 0 {
		C = y
		goto b
	}
	if y&1073745920 == 0 {
		C = y
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ae = y
	aN = 1
	af = base.B2i32(uint32(y&532676608) < 12582912)
	ag = dr
	goto aA
aB:
	if af != 0 {
		aP = ae
		aQ = aN
		goto aJ
	}
	bD = 127
	bE = int32(uint32(ae)>>22) & bD
	ah = bE
	ai = base.B2i32(bE != bD)
	goto aC
aD:
	bF = dt
	goto aE
aF:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ab == 1) != 0 {
		goto aP
	}
	bH = ah
aQ:
	aO = bH
	goto aG
aP:
	m.StepsLeft = b - 1
	dv = Fn3568(m, f)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dw = m.G1
	if dw == bG {
		aR = ah
		aS = ai
		aT = af
		aU = ag
		aV = bG
		goto d
	}
	bH = dv
	goto aQ
aH:
	m.StepsLeft = b - 1
	dy = Fn3575(m, aO)
	a = m.M
	b = m.StepsLeft
	bI = dy + 12
	dz = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = bI
	bK = dz
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn7521(m, f, ag, 0, aQ)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		aR = aP
		aS = aQ
		aT = af
		aU = ag
		aV = 2
		goto d
	}
	goto aL
aM:
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = dD
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(f))) = C & -3145729
	goto g
u:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = 127
	bO = int32(uint32(dQ)>>22) & bN
	aj = bO
	ak = base.B2i32(bO != bN)
	goto v
w:
	bP = dR
	goto x
y:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(j == 1) != 0 {
		goto aR
	}
	bR = aj
aS:
	al = bR
	goto z
aR:
	m.StepsLeft = b - 1
	dT = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	dU = m.G1
	if dU == bQ {
		o = K
		p = aj
		q = Z
		r = ak
		s = aa
		t = L
		u = N
		v = O
		w = P
		x = bQ
		goto a
	}
	bR = dT
	goto aS
A:
	bS = 0
	if al < bS {
		aW = bS
		goto h
	}
	bT = al & 16777215
	dW = *(*int32)(unsafe.Add(a, _consts[21]))
	if dW <= bT {
		aW = 0
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bT<<4)+uint32(_consts[22])))
	aW = dX
h:
	aX = c + 16
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dY&32 != 0 {
		goto aT
	}
	bU = aX
aU:
	aY = bU
	am = base.B2i32(I <= 0)
	k = aX
	aZ = aW
	goto B
aT:
	dZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	bU = dZ
	goto aU
C:
	if am != 0 {
		cp = K
		Y = aY
		cq = am
		cr = k
		aG = aZ
		cs = L
		ct = N
		cu = O
		cv = P
		goto aj
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a0
	bV = a0
	goto D
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a5
	F = a5
	an = base.B2i32(a5 == 0)
	goto G
H:
	if an != 0 {
		a6 = an
		goto i
	}
	bY = F & 3
	if bY != 0 {
		a6 = bY
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	b0 = base.B2i32(bZ&31 == 5)
	if bZ&31 == 5 {
		J = F
		a9 = b0
		goto N
	}
	a6 = b0
i:
	a7 = a6
	goto I
J:
	m.StepsLeft = b - 1
	d4 = Fn6094(m, F, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		o = D
		p = F
		q = a7
		r = k
		s = E
		t = a1
		u = a2
		v = a3
		w = a4
		x = 2
		goto a
	}
	a8 = d4
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a8
	goto M
O:
	z = d + 12
	A = d + 8
	l = base.B2i32(E == 0)
	n = d + 16
	goto P
Q:
	m.StepsLeft = b - 1
	d9 = Fn3602(m, c, J)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		o = D
		p = J
		q = a9
		r = k
		s = E
		t = z
		u = A
		v = l
		w = n
		x = 3
		goto a
	}
	G = d9
	goto R
S:
	m.StepsLeft = b - 1
	Fn7844(m, J, n, l, z, A, G)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		o = D
		p = J
		q = G
		r = k
		s = E
		t = z
		u = A
		v = l
		w = n
		x = 4
		goto a
	}
	goto T
U:
	b1 = D + 4
	ao = E + 1
	b2 = base.B2i32(ao != I)
	if ao != I {
		D = b1
		bW = b2
		bX = G
		E = ao
		a1 = z
		a2 = A
		a3 = l
		a4 = n
		goto E
	}
	ba = b1
	bb = b2
	ap = ao
	goto V
W:
	T = 0
	ef = m.G1
	if ef == 2 {
		goto aV
	}
	g = c
	b3 = T
	b4 = T
	bc = T
	bd = T
aW:
	ep = m.G1
	if ep == 2 {
		goto aX
	}
	aq = T
aY:
	ew = m.G1
	if ew == 0 {
		goto aZ
	}
	ar = b3
	as = b4
a0:
	ex = m.G1
	if as != 0 {
		goto a1
	}
	b6 = 1
a2:
	if b6 == 0 {
		H = ar
		goto c
	}
	ey = m.G1
	b7 = 0
	if base.B2i32(ey == b7)|base.B2i32(aq == b7) != 0 {
		goto a3
	}
a4:
	eA = m.G1
	if eA == 0 {
		goto a5
	}
	at = ar
	be = as
	au = bc
	av = bd
a6:
	eC = m.G1
	if eC == 0 {
		goto a7
	}
	aw = at
	ax = be
a8:
	eD = m.G1
	if ax != 0 {
		goto a9
	}
	ca = 1
ba:
	if ca != 0 {
		goto bb
	}
	bf = aw
bc:
	eH = m.G1
	if eH == 0 {
		goto bd
	}
	ce = bf
	cf = ax
be:
	bg = ce
	bh = cf
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aq == 2) != 0 {
		goto bg
	}
bh:
	eM = m.G1
	if eM == 0 {
		goto bi
	}
	cg = bg
bj:
	H = cg
c:
	eO = m.G1
	ch = 3145728
	if base.B2i32(eO == 0)&base.B2i32(H&ch == ch) != 0 {
		goto bk
	}
j:
	eY = m.G1
	if eY == 1 {
		o = ba
		p = bb
		q = G
		r = k
		s = ap
		t = z
		u = A
		v = l
		w = n
		x = 5
		goto a
	}
	goto X
aV:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	el = *(*int32)(unsafe.Add(a, uint32(U)+8))
	em = *(*int32)(unsafe.Add(a, uint32(U)+12))
	en = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = ek
	b3 = eo
	b4 = el
	bc = en
	bd = em
	goto aW
e:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bm
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bk
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 20
	goto j
aX:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	aq = ev
	goto aY
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = b5
	as = base.B2i32(b5&1074288640 == 0)
	goto a0
a1:
	b6 = ex
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn7531(m, g)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bi = ar
		bj = as
		bk = bc
		bl = bd
		bm = 0
		goto e
	}
	goto a4
a5:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B&8192 == 0 {
		H = B
		goto c
	}
	if g == 0 {
		H = B
		goto c
	}
	if g&3 != 0 {
		H = B
		goto c
	}
	if B&1073745920 == 0 {
		H = B
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	at = B
	be = 1
	au = base.B2i32(uint32(B&532676608) < 12582912)
	av = eB
	goto a6
a7:
	if au != 0 {
		bg = at
		bh = be
		goto bf
	}
	b8 = 127
	b9 = int32(uint32(at)>>22) & b8
	aw = b9
	ax = base.B2i32(b9 != b8)
	goto a8
a9:
	ca = eD
	goto ba
bb:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aq == 1) != 0 {
		goto bl
	}
	cc = aw
bm:
	bf = cc
	goto bc
bl:
	m.StepsLeft = b - 1
	eF = Fn3568(m, g)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eG = m.G1
	if eG == cb {
		bi = aw
		bj = ax
		bk = au
		bl = av
		bm = cb
		goto e
	}
	cc = eF
	goto bm
bd:
	m.StepsLeft = b - 1
	eI = Fn3575(m, bf)
	a = m.M
	b = m.StepsLeft
	cd = eI + 12
	eJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = cd
	cf = eJ
	goto be
bg:
	m.StepsLeft = b - 1
	Fn7521(m, g, av, 0, bh)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		bi = bg
		bj = bh
		bk = au
		bl = av
		bm = 2
		goto e
	}
	goto bh
bi:
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	cg = eN
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(g))) = H & -3145729
	goto j
Y:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = 127
	cj = int32(uint32(e0)>>22) & ci
	ay = base.B2i32(cj != ci)
	az = cj
	goto Z
aa:
	ck = e1
	goto ab
ac:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(j == 6) != 0 {
		goto bn
	}
	cl = az
bo:
	aA = cl
	goto ad
bn:
	m.StepsLeft = b - 1
	e3 = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		o = ay
		p = az
		q = G
		r = k
		s = ap
		t = z
		u = A
		v = l
		w = n
		x = 6
		goto a
	}
	cl = e3
	goto bo
ae:
	cm = 0
	if aA < cm {
		bn = cm
		goto k
	}
	cn = aA & 16777215
	e6 = *(*int32)(unsafe.Add(a, _consts[21]))
	if e6 <= cn {
		bn = 0
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cn<<4)+uint32(_consts[22])))
	bn = e7
k:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if e8&32 != 0 {
		goto bp
	}
	bo = k
bq:
	co = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = fb
	W = bo
	aC = fa
	aD = co
	X = bn
	aE = bo + co
	aF = d + 16
	goto af
bp:
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	bo = e9
	goto bq
ag:
	m.StepsLeft = b - 1
	fd = Fn7846(m, c, W, aE, X, aF, aC, aB)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		o = aB
		p = W
		q = aC
		r = aD
		s = X
		t = aE
		u = aF
		v = l
		w = n
		x = 7
		goto a
	}
	bp = fd
	goto ah
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aH = cw + Y
	bq = cw
	goto al
am:
	m.StepsLeft = b - 1
	fi = Fn7848(m, c, Y, aH, aG)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		o = aH
		p = Y
		q = cq
		r = bq
		s = aG
		t = cs
		u = ct
		v = cu
		w = cv
		x = 8
		goto a
	}
	cx = fi
	goto an
ao:
	if br <= 0 {
		goto br
	}
	cB = 12
	cC = cz - br
	*(*int32)(unsafe.Add(a, uint32(c+cB))) = cC
	bs = *(*int32)(unsafe.Add(a, uint32(cA+cB)))
	cD = cy + cC
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(fl)
	if bs < 2 {
		goto l
	}
	if bs == 0 {
		goto l
	}
	base.MemoryFill(m, cD, int32(0), bs)
l:
	if I <= 0 {
		aI = c
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE&3145728 == 1048576 {
		aI = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE & -3145729
	aI = c
f:
	m.G0 = d + 288
	m.StepsLeft = b
	return aI
br:
	aI = 2
	goto f
}
func Fn8122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, bL, bM, bN, bO, bP, d, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var i, g, n, o, e, aM, aN, aO, aP, bZ, b0, b1, b2, b3, b4, b5 int32
	var p, b6, b7, O, aQ, aR, aS, aT, aU, aV, aW, b8, aX, b, ai, h int32
	var t, b9, ca, cb, aj, aY, cc, cd, ak, ce, aZ, al, cf, a0, a1, cg int32
	var ch, u, ci, cj, ck, cl, cm, P, Q, cn, R, co, cp, cq, cr, cs int32
	var S, ct, cu, cv, cw, T, a2, a3, am, cx, cy, cz, cA, cB, cC, cD int32
	var an, cE, cF, a4, cG, U, H, cH, a5, ao, cI, cJ, ap, cK, aq, cL int32
	var cM, ar, cN, as, cO, cP, cQ, a6, a7, a8, cR, cS, cT, cU, cV, cW int32
	var V, cX, cY, cZ, a9, c0, q, r, c1, c2, c3, ba, c4, W, c5, bb int32
	var c6, bc, c7, bd, c8, c9, be, da, db, I, dc, dd, de, df, at, dg int32
	var dh, di, bf, bg, dj, X, s, dk, Y, au, bh, bi, bj, av, Z, bk int32
	var dl, aw, dm, dn, do, dp, dq, v, dr, ds, dt, du, dv, dw, ax, ay int32
	var az, aa, bl, bm, dx, dy, dz, dA, dB, dC, dD, bn, dE, dF, aA, bo int32
	var aB, aC, dG, bp, dH, dI, bq, dJ, dK, dL, dM, dN, dO, dP, w, dQ int32
	var dR, dS, br, dT, bs, aD, dU, x, y, z, A, B, C, dV, dW, dX int32
	var dY, dZ, d0, f, d1, d2, d3 int32
	var aE, d4, d5, d6, k, l, j, aF, aG, ab, bt, J, bu, aH, bv, bw int64
	var bx, by, ac, bz, K, bA, aI, bB, bC, bD, bE, d7, d8, L, ad, d9 int64
	var N, aJ, bF, bG, aK, bH, ea, bI, bJ, bK, ae, aL, af, ag, ah, D int64
	var E, F int64
	_ = cO
	G = 0
	aE = 0
	bL = m.G1
	if bL == 2 {
		goto l
	}
	i = l0
	g = l1
	n = l2
	o = l3
	e = l4
	aM = G
	aN = G
	aO = G
	aP = G
	k = aE
	l = aE
	j = aE
m:
	bZ = m.G1
	if bZ == 2 {
		goto n
	}
	p = G
o:
	b6 = m.G1
	if b6 == 0 {
		goto p
	}
	b = aM
	ai = aN
	h = aO
	t = aP
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	al = ai
s:
	cf = m.G1
	a0 = 0
	if base.B2i32(cf == a0)|base.B2i32(p == a0) != 0 {
		goto t
	}
	u = al
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	Q = h
w:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
y:
	q = u
	r = Q
b:
	c1 = m.G1
	if c1 == 0 {
		goto z
	}
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
C:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
	W = i
E:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(p == 2) != 0 {
		goto F
	}
G:
	bc = 0
	c7 = m.G1
	if c7 == bc {
		aD = bc
		goto d
	}
	bd = W
H:
	c8 = m.G1
	if c8 == 0 {
		goto I
	}
	I = bd
	L = k
	ad = l
J:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(p == 3) != 0 {
		goto K
	}
	N = j
L:
	de = m.G1
	if de == 0 {
		goto M
	}
	at = g
	ae = L
	aL = ad
N:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 4) != 0 {
		goto O
	}
	bf = I
P:
	bg = 0
	dj = m.G1
	if dj == bg {
		aD = bg
		goto d
	}
	X = bf
	s = at
	af = ae
	ag = aL
	ah = N
c:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	av = X
	Z = s
	bk = e
R:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(p == 5) != 0 {
		goto S
	}
	bs = Z
T:
	aD = bs
d:
	dU = m.G1
	if dU == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 60
	bP = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	d5 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d6 = *(*int64)(unsafe.Add(a, uint32(d)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = bQ
	g = bY
	n = bR
	o = bS
	e = bT
	aM = bU
	aN = bV
	aO = bW
	aP = bX
	k = d4
	l = d5
	j = d6
	goto m
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = C
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = F
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 60
	m.StepsLeft = c
	return 0
n:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	p = b5
	goto o
p:
	b7 = m.G0
	O = b7 - 12368
	m.G0 = O
	aQ = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = aQ
	aR = 28
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR)))
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS+24)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+aR)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+180)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW&8192 != 0 {
		goto V
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	aX = b8
W:
	b = O
	ai = aX
	h = aT
	t = aU
	goto q
V:
	aX = int32(uint32(aW)>>15) & 127
	goto W
r:
	if ai == 0 {
		goto X
	}
	aY = t + 160
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	cd = cc & 127
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(cd)
	ak = h + 16
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce | 2
	aZ = ak
Y:
	al = aZ
	goto s
X:
	ca = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cb = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aj = ca & (cb ^ -1)
	if aj != 0 {
		aZ = aj
		goto Y
	}
	q = aj
	r = h
	goto b
t:
	a1 = 1
	m.StepsLeft = c - 1
	cg = Fn8013(m, t, a1)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == a1 {
		x = i
		y = g
		z = e
		A = al
		B = h
		D = k
		E = l
		F = j
		C = 0
		goto a
	}
	u = cg
	goto u
v:
	if u == 0 {
		goto Z
	}
aa:
	cl = *(*int32)(unsafe.Add(a, uint32(t+248)))
	if cl != 0 {
		goto ab
	}
	cm = *(*int32)(unsafe.Add(a, uint32(t+244)))
	P = cm
ac:
	if P == 2 {
		q = u
		r = P
		goto b
	}
	Q = P
	goto w
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if cj&(ck^-1)&10 == 0 {
		q = u
		r = h
		goto b
	}
	goto aa
ab:
	P = 2
	goto ac
x:
	R = 0
	co = m.G1
	if co == 2 {
		goto ad
	}
	T = Q
	a2 = R
	a3 = R
	am = R
ae:
	cx = m.G1
	if cx == 2 {
		goto af
	}
	an = R
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	U = a2
	H = a3
ai:
	cH = m.G1
	a5 = 0
	if base.B2i32(cH == a5)|base.B2i32(an == a5) != 0 {
		goto aj
	}
	ap = U
ak:
	cK = m.G1
	if cK != 0 {
		goto al
	}
	aq = base.B2i32(ap != 10)
am:
	cL = m.G1
	if cL == 0 {
		goto an
	}
	ar = ap
ao:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(an == 1) != 0 {
		goto ap
	}
e:
	cQ = m.G1
	if cQ == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = 1
	c0 = m.G1
	if c0 == a9 {
		x = i
		y = g
		z = e
		A = u
		B = Q
		D = k
		E = l
		F = j
		C = a9
		goto a
	}
	goto y
ad:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	cu = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = ct
	a2 = cw
	a3 = cu
	am = cv
	goto ae
g:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a8
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a7
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	goto f
af:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	an = cD
	goto ag
ah:
	cF = m.G0
	a4 = cF - 16
	m.G0 = a4
	cG = *(*int32)(unsafe.Add(a, _consts[103]))
	U = cG
	H = a4
	goto ai
aj:
	ao = 0
	m.StepsLeft = c - 1
	cI = Fn8762(m, T, U, ao, ao)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		a6 = U
		a7 = am
		a8 = ao
		goto g
	}
	ap = cI
	goto ak
al:
	aq = am
	goto am
an:
	if aq != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	cM = *(*int32)(unsafe.Add(a, _consts[104]))
	ar = cM
	goto ao
ap:
	as = 1
	m.StepsLeft = c - 1
	cO = Fn8625(m, T, ar, as, H)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == as {
		a6 = ar
		a7 = aq
		a8 = as
		goto g
	}
	goto e
aq:
	m.G0 = H + 16
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	goto A
B:
	if g != 0 {
		X = i
		s = g
		af = k
		ag = l
		ah = j
		goto c
	}
	if n != 0 {
		X = i
		s = g
		af = k
		ag = l
		ah = j
		goto c
	}
	if o != 0 {
		X = i
		s = g
		af = k
		ag = l
		ah = j
		goto c
	}
	goto C
D:
	if e != 0 {
		bd = i
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = ba
	c4 = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	W = c4
	goto E
F:
	bb = 2
	m.StepsLeft = c - 1
	Fn8084(m, W, bb)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		x = W
		y = g
		z = e
		A = q
		B = r
		D = k
		E = l
		F = j
		C = bb
		goto a
	}
	goto G
I:
	aF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	c9 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = c9
	ab = 0
	bt = 1000000000
	J = 32
	bu = int64(uint64(aG) >> (uint(J) % 64))
	aH = 4294967295
	bv = aG & aH
	bw = bt * bv
	bx = int64(uint64(bw)>>(uint(J)%64)) + bt*bu
	by = bv*ab + bx&aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG*ab + ab + ab*bu + int64(uint64(bx)>>(uint(J)%64)) + int64(uint64(by)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw&aH | by<<(uint(J)%64)
	be = b + 16
	ac = 0
	bz = 1000
	K = 32
	bA = int64(uint64(aF) >> (uint(K) % 64))
	aI = 4294967295
	bB = aF & aI
	bC = bz * bB
	bD = int64(uint64(bC)>>(uint(K)%64)) + bz*bA
	bE = bB*ac + bD&aI
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = aF*ac + ac + ac*bA + int64(uint64(bD)>>(uint(K)%64)) + int64(uint64(bE)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(be))) = bC&aI | bE<<(uint(K)%64)
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)))
	da = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	db = *(*int32)(unsafe.Add(a, uint32(da+28)))
	I = db
	L = d8
	ad = d7
	goto J
K:
	m.StepsLeft = c - 1
	d9 = Fn8053(m)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		x = I
		y = g
		z = e
		A = q
		B = r
		D = L
		E = ad
		F = j
		C = 3
		goto a
	}
	N = d9
	goto L
M:
	aJ = L + ad
	if uint64(aJ) < uint64(L) {
		goto ar
	}
	bF = aJ
as:
	bG = N + bF
	aK = -1
	if uint64(bG) < uint64(N) {
		goto at
	}
	bH = bG
au:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if ea != 0 {
		goto av
	}
	bI = bH
aw:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	df = base.B2i32(bJ != 0)
	if bJ != 0 {
		goto ax
	}
	bK = bI
ay:
	at = df
	ae = bK
	aL = aJ
	goto N
ar:
	bF = -1
	goto as
at:
	bH = aK
	goto au
av:
	bI = aK
	goto aw
ax:
	bK = aK
	goto ay
O:
	m.StepsLeft = c - 1
	dh = Fn8086(m, I, ae, 2)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		x = I
		y = at
		z = e
		A = q
		B = r
		D = ae
		E = aL
		F = N
		C = 4
		goto a
	}
	bf = dh
	goto P
Q:
	if s == 0 {
		au = e
		goto h
	}
	Y = b + 60
	if Y == s {
		au = Y
		goto h
	}
	base.MemoryCopy(m, Y, s, int32(4100))
	au = Y
h:
	if n == 0 {
		goto i
	}
	bh = b + 4160
	if n == bh {
		goto i
	}
	base.MemoryCopy(m, bh, n, int32(4100))
i:
	if o == 0 {
		goto j
	}
	bi = b + 8260
	if o == bi {
		goto j
	}
	base.MemoryCopy(m, bi, o, int32(4100))
j:
	bj = b + 40
	av = bj
	Z = bj
	bk = au
	goto R
S:
	aw = 0
	dm = m.G1
	if dm == 2 {
		goto az
	}
	ax = 4423
	ay = av
	az = 4424
	aa = Z
	bl = aw
	bm = aw
aA:
	dx = m.G1
	if dx == 2 {
		goto aB
	}
	bn = aw
aC:
	dE = m.G1
	if dE == 0 {
		goto aD
	}
	aB = bl
	aC = bm
aE:
	dG = m.G1
	bp = 0
	if base.B2i32(dG == bp)|base.B2i32(bn == bp) != 0 {
		goto aF
	}
	bq = aa
aG:
	dJ = m.G1
	if dJ == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dT = m.G1
	if dT == 1 {
		x = av
		y = Z
		z = bk
		A = q
		B = r
		D = af
		E = ag
		F = ah
		C = 5
		goto a
	}
	bs = br
	goto T
az:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 24
	dq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(v)))
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	du = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ax = dr
	ay = ds
	az = dt
	aa = du
	bl = dw
	bm = dv
	goto aA
aI:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aB
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 24
	br = 0
	goto k
aB:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bn = dD
	goto aC
aD:
	dF = m.G0
	aA = dF - 16
	m.G0 = aA
	bo = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bo
	aB = bo
	aC = aA
	goto aE
aF:
	m.StepsLeft = c - 1
	dH = Fn4149(m, aB, ax, ay, az, aa)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aI
	}
	bq = dH
	goto aG
aH:
	m.G0 = aC + 16
	br = bq
	goto k
U:
	m.G0 = b + 12368
	m.StepsLeft = c
	return aD
}
func Fn8232(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bx, by, bz, bA, bB, w, bC, bD, bE, bF, bG, bH, bI, bJ, d int32
	var at, aU, r, au, A, aV, g, bK, bL, bM, bN, bO, bP, bQ, h, bR int32
	var aW, aX, av, t, bS, aY, F, bT, bU, bV, bW, bX, G, bY, bZ, b0 int32
	var b1, b2, u, H, I, aZ, a0, b3, b4, b5, b6, b7, b8, b9, ac, ca int32
	var cb, a1, B, J, cc, cd, a2, a3, aw, K, L, ce, ad, ax, ay, cf int32
	var a4, cg, ch, a5, ci, a6, cj, ae, ck, N, O, P, cl, a7, cm, cn int32
	var a8, a9, ba, co, cp, cq, az, cr, cs, ct, aA, aB, aC, aD, cu, cv int32
	var cw, cx, cy, cz, Q, cA, cB, cC, bb, cD, c, cE, bc, C, s, cF int32
	var bd, D, be, aE, aF, cG, bf, cH, cI, bg, cJ, bh, bi, aG, E, aH int32
	var cK, cL, bj, af, e, cM, cN, cO, ag, cP, cQ, ah, f, cR, bk, cS int32
	var cT, bl, R, ai, cU, aI, aJ, cV, cW, aK, cX, bm, S, aj, cY, aL int32
	var aM, cZ, c0, aN, c1, bn, T, ak, c2, aO, aP, c3, c4, aQ, c5, bo int32
	var bp, U, x, y, c6, c7, c8, c9, al, da, db, dc, dd, V, de, am int32
	var aR, aS, df, dg, an, ao, ap, aq, ar, as, dh, W, X, Y, Z, aa int32
	var ab, di, dj, dk, bq, br, bs, bt, bu, bv, dl, dm, aT, dn, do, dp int32
	var i, j, k, l, n, o, p, q, dq, dr, ds, dt, du, dv, z, dw int32
	var dx, dy int32
	var dz, dA, dB, bw int64
	v = 0
	bx = m.G1
	if bx == 2 {
		goto m
	}
	d = l0
	at = v
	aU = v
	r = v
	au = v
	A = v
	aV = v
	g = v
n:
	bK = m.G1
	if bK == 2 {
		goto o
	}
	h = v
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
	av = aU
	t = aV
r:
	bS = m.G1
	aY = 0
	if base.B2i32(bS == aY)|base.B2i32(h == aY) != 0 {
		goto s
	}
	c = av
t:
	cE = m.G1
	if cE == 0 {
		goto u
	}
	C = at
	s = au
v:
	cF = m.G1
	if cF == 0 {
		goto w
	}
	aE = C
	aF = A
x:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	bh = aE
	bi = s
B:
	aG = bh
	E = bi
	aH = aF
h:
	cK = m.G1
	if cK == 0 {
		goto C
	}
	af = aG
	e = aH
D:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	ag = af
F:
	cP = m.G1
	if cP == 0 {
		goto G
	}
	ah = ag
	f = E
H:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	cT = m.G1
	if cT == 0 {
		goto K
	}
	R = ah
	ai = r
L:
	cU = m.G1
	if cU == 0 {
		goto M
	}
	aJ = ai
N:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	aK = aJ
i:
	cX = m.G1
	if cX == 0 {
		goto Q
	}
	S = R
	aj = aK
R:
	cY = m.G1
	if cY == 0 {
		goto S
	}
	aM = aj
T:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
V:
	aN = aM
j:
	c1 = m.G1
	if c1 == 0 {
		goto W
	}
	T = S
	ak = aN
X:
	c2 = m.G1
	if c2 == 0 {
		goto Y
	}
	aP = ak
Z:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	aQ = aP
k:
	c5 = m.G1
	if c5 == 0 {
		goto ac
	}
	U = T
	x = aQ
	y = g
ad:
	c6 = m.G1
	if c6 == 0 {
		goto ae
	}
af:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 7) != 0 {
		goto ag
	}
b:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	al = U
ai:
	da = m.G1
	if da == 0 {
		goto aj
	}
ak:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 8) != 0 {
		goto al
	}
c:
	dd = m.G1
	if dd == 0 {
		goto am
	}
	aR = al
	aS = c
an:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 9) != 0 {
		goto ao
	}
ap:
	an = aR
	ao = aS
	ap = x
	aq = f
	ar = e
	as = y
d:
	dh = m.G1
	if dh == 0 {
		goto aq
	}
	W = an
	X = ao
	Y = ap
	Z = aq
	aa = ar
	ab = as
e:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 10) != 0 {
		goto ar
	}
as:
	dk = m.G1
	if dk == 0 {
		goto at
	}
	bq = W
	br = X
	bs = Y
	bt = Z
	bu = aa
	bv = ab
au:
	dl = m.G1
	if dl == 0 {
		goto av
	}
	aT = d
aw:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 11) != 0 {
		goto ax
	}
ay:
	dp = m.G1
	if dp == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 32
	bB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	bD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bC
	at = bJ
	aU = bD
	r = bE
	au = bF
	A = bG
	aV = bH
	g = bI
	goto n
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = q
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = p
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 32
	m.StepsLeft = b
	return 0
o:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	h = bQ
	goto p
q:
	aW = m.G0
	aX = aW - 32
	m.G0 = aX
	av = aW
	t = aX
	goto r
s:
	F = 0
	bT = m.G1
	if bT == 2 {
		goto aA
	}
	u = d
	H = F
	I = F
	aZ = F
	a0 = F
aB:
	b3 = m.G1
	if b3 == 2 {
		goto aC
	}
	ac = F
aD:
	ca = m.G1
	if ca == 0 {
		goto aE
	}
	B = aZ
	J = a0
aF:
	cc = m.G1
	if cc == 0 {
		goto aG
	}
	aw = H
	K = I
	L = B
aH:
	ce = m.G1
	if ce == 0 {
		goto aI
	}
	ay = aw
aJ:
	cf = m.G1
	a4 = 0
	if base.B2i32(cf == a4)|base.B2i32(ac == a4) != 0 {
		goto aK
	}
aL:
	ch = m.G1
	if ch == 0 {
		goto aM
	}
	a5 = ay
aN:
	ci = m.G1
	if ci == 0 {
		goto aO
	}
	N = a5
	O = K
	P = L
f:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ac == 1) != 0 {
		goto aP
	}
aQ:
	cn = m.G1
	if cn == 0 {
		goto aR
	}
	a8 = N
	a9 = O
	ba = P
aS:
	co = m.G1
	if co == 0 {
		goto aT
	}
	az = a8
aU:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(ac == 2) != 0 {
		goto aV
	}
aW:
	ct = m.G1
	if ct == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cD = m.G1
	if cD == 1 {
		i = d
		j = at
		k = av
		l = r
		n = au
		o = A
		p = g
		q = 0
		goto a
	}
	c = bb
	goto t
aA:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	u = bY
	H = bZ
	I = b2
	aZ = b0
	a0 = b1
	goto aB
g:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aD
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aB
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	bb = 0
	goto l
aC:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ac = b9
	goto aD
aE:
	cb = m.G0
	a1 = cb - 16
	m.G0 = a1
	B = base.B2i32(u == 0)
	J = a1
	goto aF
aG:
	if B != 0 {
		N = H
		O = I
		P = B
		goto f
	}
	if u&3 != 0 {
		N = H
		O = I
		P = B
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if cd&31 != 12 {
		N = H
		O = I
		P = B
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u+16)))
	a3 = a2 & -2
	aw = a3
	K = a2
	L = a3
	goto aH
aI:
	ad = aw
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 18085776 {
		a5 = ad
		goto aN
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if ax != 0 {
		ad = ax
		goto aY
	}
	ay = ax
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4019(m, L, 18085776)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aA = ay
		aB = K
		aC = L
		aD = 0
		goto g
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	a6 = u + 20
	if K&1 == 0 {
		goto aZ
	}
	ae = a6
a0:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(ae+28))))
	if ck&14336 == 6144 {
		a8 = ae
		a9 = K
		ba = L
		goto aS
	}
	m.G0 = J + 16
	bb = ae
	goto l
aZ:
	cj = *(*int32)(unsafe.Add(a, uint32(a6)))
	ae = cj
	goto a0
aP:
	m.StepsLeft = b - 1
	Fn4020(m, u, 16877298)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cm = m.G1
	if cm == a7 {
		aA = N
		aB = O
		aC = P
		aD = a7
		goto g
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	cp = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	cq = Fn6057(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	az = cp
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3993(m, az, 16996176, J)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aA = az
		aB = a9
		aC = ba
		aD = 2
		goto g
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+28))))
	C = base.B2i32(bc&14336 != 4096)
	s = bc
	goto v
w:
	if C == 0 {
		goto a1
	}
	if d == 0 {
		W = C
		X = c
		Y = r
		Z = s
		aa = A
		ab = g
		goto e
	}
	if d&3 != 0 {
		W = C
		X = c
		Y = r
		Z = s
		aa = A
		ab = g
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&2048 != 0 {
		W = C
		X = c
		Y = r
		Z = s
		aa = D
		ab = g
		goto e
	}
	be = base.B2i32(D&16415 != 16389)
	if D&16415 != 16389 {
		aG = be
		E = s
		aH = D
		goto h
	}
	aE = be
	aF = D
	goto x
a1:
	bd = base.B2i32(s&16384 == 0)
	if s&16384 == 0 {
		aG = bd
		E = s
		aH = A
		goto h
	}
	an = bd
	ao = c
	ap = r
	aq = s
	ar = A
	as = g
	goto d
y:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cH = m.G1
	if cH == bf {
		i = d
		j = aE
		k = c
		l = r
		n = s
		o = aF
		p = g
		q = bf
		goto a
	}
	goto z
A:
	bg = c + 28
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	bh = bg
	bi = cJ
	goto B
C:
	if E&14336 == 4096 {
		goto a2
	}
	bj = 1
a3:
	dz = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dz
	af = t + 8
	e = bj
	goto D
a2:
	cL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bj = cL
	goto a3
E:
	m.StepsLeft = b - 1
	cN = Fn8222(m, t, af)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = d
		j = af
		k = c
		l = r
		n = E
		o = e
		p = g
		q = 2
		goto a
	}
	ag = cN
	goto F
G:
	if ag == 0 {
		bq = ag
		br = c
		bs = r
		bt = E
		bu = e
		bv = g
		goto au
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ah = t + 8
	f = cQ
	goto H
I:
	bk = 1
	m.StepsLeft = b - 1
	Fn8319(m, ah, e, bk)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == bk {
		i = d
		j = ah
		k = c
		l = r
		n = f
		o = e
		p = g
		q = 3
		goto a
	}
	goto J
K:
	dA = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = dB
	bw = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(c+8))) = bw
	bl = base.I32_wrap_i64(bw)
	R = bl
	ai = base.B2i32(bl == 0)
	goto L
M:
	if ai != 0 {
		aK = ai
		goto i
	}
	aI = R & 3
	if aI != 0 {
		aK = aI
		goto i
	}
	aJ = aI
	goto N
O:
	m.StepsLeft = b - 1
	Fn4467(m, d, R)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		i = d
		j = R
		k = c
		l = aJ
		n = f
		o = e
		p = g
		q = 4
		goto a
	}
	goto P
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	S = bm
	aj = base.B2i32(bm == 0)
	goto R
S:
	if aj != 0 {
		aN = aj
		goto j
	}
	aL = S & 3
	if aL != 0 {
		aN = aL
		goto j
	}
	aM = aL
	goto T
U:
	m.StepsLeft = b - 1
	Fn4467(m, d, S)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = d
		j = S
		k = c
		l = aM
		n = f
		o = e
		p = g
		q = 5
		goto a
	}
	goto V
W:
	bn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = bn
	ak = base.B2i32(bn == 0)
	goto X
Y:
	if ak != 0 {
		aQ = ak
		goto k
	}
	aO = T & 3
	if aO != 0 {
		aQ = aO
		goto k
	}
	aP = aO
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4467(m, d, T)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = d
		j = T
		k = c
		l = aP
		n = f
		o = e
		p = g
		q = 6
		goto a
	}
	goto ab
ac:
	bo = c + 20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	U = bp
	x = bo
	y = base.B2i32(bp == 0)
	goto ad
ae:
	if y != 0 {
		goto b
	}
	if U&3 != 0 {
		goto b
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4467(m, d, U)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = d
		j = U
		k = c
		l = x
		n = f
		o = e
		p = y
		q = 7
		goto a
	}
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	al = base.B2i32(f == 0)
	goto ai
aj:
	if al != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4467(m, d, f)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = d
		j = al
		k = c
		l = x
		n = f
		o = e
		p = y
		q = 8
		goto a
	}
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	V = c + 28
	de = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	am = de&34815 | 20480
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(am)
	if e == 0 {
		an = am
		ao = V
		ap = x
		aq = f
		ar = e
		as = y
		goto d
	}
	if e&3 != 0 {
		an = am
		ao = V
		ap = x
		aq = f
		ar = e
		as = y
		goto d
	}
	aR = am
	aS = V
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4467(m, d, e)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = d
		j = aR
		k = aS
		l = x
		n = f
		o = e
		p = y
		q = 9
		goto a
	}
	goto ap
aq:
	m.G0 = t + 32
	m.StepsLeft = b
	return d
ar:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		i = d
		j = W
		k = X
		l = Y
		n = Z
		o = aa
		p = ab
		q = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dm = *(*int32)(unsafe.Add(a, _consts[93]))
	aT = dm
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3993(m, aT, 16824383, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		i = aT
		j = bq
		k = br
		l = bs
		n = bt
		o = bu
		p = bv
		q = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8385(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cu, cv, cw, cx, cy, z, cz, cA, cB, cC, cD, cE, p, F, a7 int32
	var G, H, e, cF, cG, cH, cI, cJ, cK, cL, f, cM, A, cN, cO, a8 int32
	var a9, B, ay, C, cP, I, ba, az, aA, aB, cQ, bb, cR, cS, bc, q int32
	var cT, bd, cU, J, be, d, aC, cV, bf, cW, cX, cY, cZ, c0, bg, c1 int32
	var c2, Z, bh, c3, c4, c5, c6, c7, c8, c9, bi, da, db, aD, dc, bj int32
	var dd, de, bk, df, dg, dh, di, dj, dk, dl, bl, dm, dn, do, bm, bn int32
	var dp, c, dq, bo, dr, s, t, ds, dt, du, dv, dw, dx, dy, dz, bp int32
	var bq, br, bs, aE, dA, aF, dB, dC, dD, dE, dF, aG, dG, dH, dI, K int32
	var bt, bu, dJ, dK, dL, dM, dN, dO, dP, bv, dQ, bw, dR, aa, ab, dS int32
	var bx, aH, dT, dU, u, dV, aI, by, dW, bz, bA, dX, dY, dZ, d0, d1 int32
	var d2, aJ, d3, d4, d5, bB, d6, bC, r, o, d7, d8, d9, bD, ea, eb int32
	var bE, L, N, ec, bF, ed, ac, ee, ef, eg, eh, ei, ad, ej, ek, el int32
	var em, ae, aK, aL, aM, en, eo, ep, eq, er, es, et, aN, eu, ev, af int32
	var ew, bG, bH, ex, ey, O, ez, eA, eB, eC, aO, aP, aQ, eD, eE, bI int32
	var eF, bJ, eG, bK, bL, bM, bN, bO, eH, eI, eJ, eK, eL, eM, ag, eN int32
	var eO, eP, bP, eQ, ah, eR, bQ, eS, bR, eT, bS, P, Q, eU, bT, eV int32
	var ai, eW, eX, eY, eZ, e0, aj, e1, e2, e3, e4, ak, aR, aS, aT, e5 int32
	var e6, e7, e8, e9, fa, fb, aU, fc, fd, al, fe, bU, bV, ff, fg, R int32
	var fh, fi, fj, fk, aV, aW, aX, fl, fm, bW, fn, bX, fo, bY, bZ, b0 int32
	var b1, b2, fp, fq, fr, fs, ft, fu, am, fv, fw, fx, b3, fy, an, fz int32
	var fA, b4, fB, b5, b6, S, v, ao, fC, b7, fD, w, x, fE, aY, fF int32
	var fG, fH, fI, fJ, ap, fK, fL, fM, fN, aq, aZ, b8, b9, fO, fP, fQ int32
	var fR, fS, fT, fU, ca, fV, fW, fX, a0, a1, fY, cb, fZ, f0, cc, f1 int32
	var f2, f3, f4, f5, f6, f7, ar, f8, f9, ga, cd, gb, as, gc, gd, ge int32
	var gf, gg, gh, at, T, gi, a2, gj, gk, gl, gm, gn, au, gp, gq, gr int32
	var gs, av, a3, ce, cf, gt, gu, gv, gw, gx, gy, gz, cg, gA, gB, gC int32
	var a4, a5, gD, ch, gE, gF, ci, gG, gH, gI, gJ, gK, gL, gM, aw, gN int32
	var gO, gP, cj, gQ, ax, gR, gS, ck, cl, cm, cn, gT, D, U, V, W int32
	var X, Y, gU, gV, gW, co, cp, cq, cr, cs, ct, gX, gY, a6, gZ, g0 int32
	var g1, g, h, i, j, k, l, n, g2, g3, g4, g5, g6, g7, E, g8 int32
	var g9, ha int32
	y = 0
	cu = m.G1
	if cu == 2 {
		goto l
	}
	p = l0
	F = y
	a7 = y
	G = y
	H = y
	e = y
m:
	cF = m.G1
	if cF == 2 {
		goto n
	}
	f = y
o:
	cM = m.G1
	if cM != 0 {
		goto p
	}
	A = base.B2i32(p == 0)
q:
	cN = m.G1
	if cN == 0 {
		goto r
	}
	B = F
	ay = A
	C = G
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	aA = ay
	aB = H
u:
	cQ = m.G1
	bb = 0
	if base.B2i32(cQ == bb)|base.B2i32(f == bb) != 0 {
		goto v
	}
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	bc = aA
	q = aB
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	d = p
	aC = bc
A:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	c = aC
C:
	dq = m.G1
	if dq == 0 {
		goto D
	}
	s = B
	t = C
E:
	ds = m.G1
	if ds == 0 {
		goto F
	}
	aE = s
G:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	bC = t
I:
	r = aE
	o = bC
b:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	L = r
	N = o
O:
	ec = m.G1
	if L != 0 {
		goto P
	}
	bF = 1
Q:
	if bF != 0 {
		goto R
	}
	bR = L
S:
	eT = m.G1
	if eT == 0 {
		goto T
	}
	P = bR
	Q = N
U:
	eU = m.G1
	if P != 0 {
		goto V
	}
	bT = 1
W:
	if bT != 0 {
		goto X
	}
	b4 = P
Y:
	fB = m.G1
	if fB == 0 {
		goto Z
	}
	S = b4
	v = Q
	ao = q
aa:
	fC = m.G1
	if fC == 0 {
		goto ab
	}
	w = ao
	x = e
ac:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 9) != 0 {
		goto ad
	}
	as = S
ae:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 10) != 0 {
		goto af
	}
ag:
	ge = m.G1
	if ge == 0 {
		goto ah
	}
	at = d
	T = as
ai:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 11) != 0 {
		goto aj
	}
	ax = at
ak:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 12) != 0 {
		goto al
	}
am:
	ck = ax
	cl = T
	cm = w
	cn = x
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	D = ck
	U = cl
	V = c
	W = v
	X = cm
	Y = cn
c:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 13) != 0 {
		goto ap
	}
aq:
	gW = m.G1
	if gW == 0 {
		goto ar
	}
	co = D
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
as:
	gX = m.G1
	if gX == 0 {
		goto at
	}
	a6 = co
au:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(f == 14) != 0 {
		goto av
	}
aw:
	g1 = m.G1
	if g1 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	p = cz
	F = cE
	a7 = cB
	G = cA
	H = cC
	e = cD
	goto m
a:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = n
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 24
	m.StepsLeft = b
	return 0
n:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	f = cL
	goto o
p:
	A = a7
	goto q
r:
	if A != 0 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	if p&3 != 0 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if cO&31 != 12 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	a9 = a8 & -2
	B = a9
	ay = a9
	C = a8
	goto s
t:
	I = ay
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = base.B2i32(I == 18087952)
	if I == 18087952 {
		bc = I
		q = ba
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if az != 0 {
		I = az
		goto ay
	}
	aA = az
	aB = ba
	goto u
v:
	m.StepsLeft = b - 1
	Fn4019(m, B, 18087952)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = p
		h = B
		i = aA
		j = C
		k = aB
		l = e
		n = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bd = p + 20
	if C&1 == 0 {
		goto az
	}
	J = bd
aA:
	be = base.B2i32(J == 0)
	if J == 0 {
		co = J
		cp = B
		cq = be
		cr = C
		cs = q
		ct = e
		goto as
	}
	d = J
	aC = be
	goto A
az:
	cU = *(*int32)(unsafe.Add(a, uint32(bd)))
	J = cU
	goto aA
B:
	bf = 0
	cW = m.G1
	if cW == 2 {
		goto aB
	}
	Z = 5
	bh = bf
aC:
	c3 = m.G1
	if c3 == 2 {
		goto aD
	}
	bi = bf
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	aD = bh
aG:
	dc = m.G1
	bj = 0
	if base.B2i32(dc == bj)|base.B2i32(bi == bj) != 0 {
		goto aH
	}
	bk = Z
aI:
	df = m.G1
	if df == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bn = 1
	dp = m.G1
	if dp == bn {
		g = d
		h = B
		i = aC
		j = C
		k = q
		l = e
		n = bn
		goto a
	}
	c = bm
	goto C
aB:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Z = c1
	bh = c2
	goto aC
aK:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aD
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	bm = 0
	goto d
aD:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bi = c9
	goto aE
aF:
	db = *(*int32)(unsafe.Add(a, _consts[41]))
	aD = db
	goto aG
aH:
	m.StepsLeft = b - 1
	dd = Fn3063(m, aD, Z)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aK
	}
	bk = dd
	goto aI
aJ:
	bm = bk
	goto d
D:
	bo = d + 72
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	s = bo
	t = dr
	goto E
F:
	switch t {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	case 6:
		goto aR
	default:
	}
	bp = 0
	bq = base.B2i32(t+1073741824 < bp)
	if bq == bp {
		goto aS
	}
	aE = bq
	goto G
aQ:
	dz = *(*int32)(unsafe.Add(a, _consts[106]))
	r = s
	o = dz
	goto b
aP:
	dy = *(*int32)(unsafe.Add(a, _consts[107]))
	r = s
	o = dy
	goto b
aO:
	dx = *(*int32)(unsafe.Add(a, _consts[108]))
	r = s
	o = dx
	goto b
aN:
	dw = *(*int32)(unsafe.Add(a, _consts[109]))
	r = s
	o = dw
	goto b
aM:
	dv = *(*int32)(unsafe.Add(a, _consts[110]))
	r = s
	o = dv
	goto b
aR:
	du = *(*int32)(unsafe.Add(a, _consts[111]))
	r = s
	o = du
	goto b
aL:
	dt = *(*int32)(unsafe.Add(a, _consts[112]))
	r = s
	o = dt
	goto b
aS:
	br = 1
	bs = t << (uint(br) % 32)
	r = bs
	o = bs | br
	goto b
H:
	aF = 0
	dB = m.G1
	if dB == 2 {
		goto aT
	}
	K = t
	bt = aF
	bu = aF
aU:
	dJ = m.G1
	if dJ == 2 {
		goto aV
	}
	bv = aF
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	aa = bt
	ab = bu
aY:
	dS = m.G1
	bx = 0
	if base.B2i32(dS == bx)|base.B2i32(bv == bx) != 0 {
		goto aZ
	}
	u = aa
a0:
	dV = m.G1
	if dV == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d6 = m.G1
	if d6 == 1 {
		g = d
		h = aE
		i = c
		j = t
		k = q
		l = e
		n = 2
		goto a
	}
	bC = bB
	goto I
aT:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(aG)))
	dH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	K = dG
	bt = dH
	bu = dI
	goto aU
a2:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = ab
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	bB = 0
	goto e
aV:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bv = dP
	goto aW
aX:
	bw = K >> 31
	dR = *(*int32)(unsafe.Add(a, _consts[67]))
	aa = dR
	ab = bw ^ K - bw
	goto aY
aZ:
	aH = 1
	m.StepsLeft = b - 1
	dT = Fn3252(m, aa, aH, aH)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == aH {
		goto a2
	}
	u = dT
	goto a0
a1:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI&16384 != 0 {
		goto a3
	}
	dW = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = ab
	bz = aI
	bA = 1
a4:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bA
	if K < 0 {
		goto a5
	}
a6:
	bB = u
	goto e
a3:
	by = aI&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	bz = by
	bA = ab
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(u))) = bz & -8193
	goto a6
J:
	m.StepsLeft = b - 1
	Fn3075(m, c, 0, o)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		g = d
		h = r
		i = c
		j = o
		k = q
		l = e
		n = 3
		goto a
	}
	goto K
L:
	bD = 4
	m.StepsLeft = b - 1
	Fn3075(m, c, bD, 2)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = d
		h = r
		i = c
		j = o
		k = q
		l = e
		n = bD
		goto a
	}
	goto M
N:
	bE = *(*int32)(unsafe.Add(a, uint32(d+80)))
	L = base.B2i32(bE == 0)
	N = bE
	goto O
P:
	bF = ec
	goto Q
R:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 5) != 0 {
		goto a7
	}
	ah = L
a8:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 6) != 0 {
		goto a9
	}
ba:
	bR = ah
	goto S
a7:
	ac = 0
	ee = m.G1
	if ee == 2 {
		goto bb
	}
	ae = N
	aK = ac
	aL = ac
	aM = ac
bc:
	en = m.G1
	if en == 2 {
		goto bd
	}
	aN = ac
be:
	eu = m.G1
	if eu == 0 {
		goto bf
	}
	af = ae
bg:
	ew = m.G1
	bG = 0
	if base.B2i32(ew == bG)|base.B2i32(aN == bG) != 0 {
		goto bh
	}
bi:
	ey = m.G1
	if ey == 0 {
		goto bj
	}
	O = af
bk:
	ez = m.G1
	if ez == 0 {
		goto bl
	}
	aO = aK
	aP = aL
	aQ = aM
bm:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aN == 1) != 0 {
		goto bn
	}
	bJ = O
bo:
	eG = m.G1
	if eG == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eQ = m.G1
	if eQ == 1 {
		g = d
		h = L
		i = c
		j = N
		k = q
		l = e
		n = 5
		goto a
	}
	ah = bP
	goto a8
bb:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ej
	aK = em
	aL = ek
	aM = el
	goto bc
g:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bO
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bK
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bL
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bP = 0
	goto f
bd:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aN = et
	goto be
bf:
	if ae != 0 {
		O = ae
		goto bk
	}
	ev = *(*int32)(unsafe.Add(a, _consts[93]))
	af = ev
	goto bg
bh:
	bH = 0
	m.StepsLeft = b - 1
	Fn3993(m, af, 16845420, bH)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bK = af
		bL = aK
		bM = aL
		bN = aM
		bO = bH
		goto g
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	eA = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	eB = Fn9840(m, O)
	a = m.M
	b = m.StepsLeft
	eC = *(*int32)(unsafe.Add(a, _consts[55]))
	aO = eB
	aP = eC
	aQ = eA
	goto bm
bn:
	m.StepsLeft = b - 1
	eE = Fn7527(m, aQ, O, aO, aP)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eF = m.G1
	if eF == bI {
		bK = O
		bL = aO
		bM = aP
		bN = aQ
		bO = bI
		goto g
	}
	bJ = eE
	goto bo
bp:
	bP = bJ
	goto f
a9:
	bQ = 1
	m.StepsLeft = b - 1
	Fn3075(m, c, bQ, ah)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bQ {
		g = d
		h = ah
		i = c
		j = N
		k = q
		l = e
		n = 6
		goto a
	}
	goto ba
T:
	bS = *(*int32)(unsafe.Add(a, uint32(d+84)))
	P = base.B2i32(bS == 0)
	Q = bS
	goto U
V:
	bT = eU
	goto W
X:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 7) != 0 {
		goto bq
	}
	an = P
br:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 8) != 0 {
		goto bs
	}
bt:
	b4 = an
	goto Y
bq:
	ai = 0
	eW = m.G1
	if eW == 2 {
		goto bu
	}
	ak = Q
	aR = ai
	aS = ai
	aT = ai
bv:
	e5 = m.G1
	if e5 == 2 {
		goto bw
	}
	aU = ai
bx:
	fc = m.G1
	if fc == 0 {
		goto by
	}
	al = ak
bz:
	fe = m.G1
	bU = 0
	if base.B2i32(fe == bU)|base.B2i32(aU == bU) != 0 {
		goto bA
	}
bB:
	fg = m.G1
	if fg == 0 {
		goto bC
	}
	R = al
bD:
	fh = m.G1
	if fh == 0 {
		goto bE
	}
	aV = aR
	aW = aS
	aX = aT
bF:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(aU == 1) != 0 {
		goto bG
	}
	bX = R
bH:
	fo = m.G1
	if fo == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fy = m.G1
	if fy == 1 {
		g = d
		h = P
		i = c
		j = Q
		k = q
		l = e
		n = 7
		goto a
	}
	an = b3
	goto br
bu:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = e1
	aR = e4
	aS = e2
	aT = e3
	goto bv
i:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = b2
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bY
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bZ
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	b3 = 0
	goto h
bw:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	aU = fb
	goto bx
by:
	if ak != 0 {
		R = ak
		goto bD
	}
	fd = *(*int32)(unsafe.Add(a, _consts[93]))
	al = fd
	goto bz
bA:
	bV = 0
	m.StepsLeft = b - 1
	Fn3993(m, al, 16845420, bV)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bY = al
		bZ = aR
		b0 = aS
		b1 = aT
		b2 = bV
		goto i
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	fi = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	fj = Fn9840(m, R)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, _consts[55]))
	aV = fj
	aW = fk
	aX = fi
	goto bF
bG:
	m.StepsLeft = b - 1
	fm = Fn7527(m, aX, R, aV, aW)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fn = m.G1
	if fn == bW {
		bY = R
		bZ = aV
		b0 = aW
		b1 = aX
		b2 = bW
		goto i
	}
	bX = fm
	goto bH
bI:
	b3 = bX
	goto h
bs:
	m.StepsLeft = b - 1
	Fn3075(m, c, 2, an)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		g = d
		h = an
		i = c
		j = Q
		k = q
		l = e
		n = 8
		goto a
	}
	goto bt
Z:
	b5 = d + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	S = b6
	v = b5
	ao = base.B2i32(b6 == 0)
	goto aa
ab:
	if ao != 0 {
		ck = d
		cl = S
		cm = ao
		cn = e
		goto an
	}
	b7 = d + 92
	fD = *(*int32)(unsafe.Add(a, uint32(b7)))
	w = b7
	x = fD
	goto ac
ad:
	aY = 0
	fF = m.G1
	if fF == 2 {
		goto bJ
	}
	aq = S
	aZ = x
	b8 = aY
	b9 = aY
bK:
	fO = m.G1
	if fO == 2 {
		goto bL
	}
	ca = aY
bM:
	fV = m.G1
	if fV == 0 {
		goto bN
	}
	a0 = b8
	a1 = b9
bO:
	fY = m.G1
	cb = 0
	if base.B2i32(fY == cb)|base.B2i32(ca == cb) != 0 {
		goto bP
	}
	cc = aq
bQ:
	f1 = m.G1
	if f1 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gb = m.G1
	if gb == 1 {
		g = d
		h = S
		i = c
		j = v
		k = w
		l = x
		n = 9
		goto a
	}
	as = cd
	goto ae
bJ:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(ap)))
	fL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = fK
	aZ = fL
	b8 = fN
	b9 = fM
	goto bK
bS:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	cd = 0
	goto j
bL:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ca = fU
	goto bM
bN:
	fW = *(*int32)(unsafe.Add(a, _consts[55]))
	fX = *(*int32)(unsafe.Add(a, _consts[5]))
	a0 = fX
	a1 = fW
	goto bO
bP:
	m.StepsLeft = b - 1
	fZ = Fn7527(m, a0, aq, aZ, a1)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bS
	}
	cc = fZ
	goto bQ
bR:
	cd = cc
	goto j
af:
	m.StepsLeft = b - 1
	Fn3075(m, c, 3, as)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		g = d
		h = as
		i = c
		j = v
		k = w
		l = x
		n = 10
		goto a
	}
	goto ag
ah:
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	gg = *(*int32)(unsafe.Add(a, uint32(w)))
	gh = *(*int32)(unsafe.Add(a, uint32(d+96)))
	at = gh
	T = gf + gg
	goto ai
aj:
	a2 = 0
	gj = m.G1
	if gj == 2 {
		goto bT
	}
	av = T
	a3 = at
	ce = a2
	cf = a2
bU:
	gt = m.G1
	if gt == 2 {
		goto bV
	}
	cg = a2
bW:
	gA = m.G1
	if gA == 0 {
		goto bX
	}
	a4 = ce
	a5 = cf
bY:
	gD = m.G1
	ch = 0
	if base.B2i32(gD == ch)|base.B2i32(cg == ch) != 0 {
		goto bZ
	}
	ci = av
b0:
	gG = m.G1
	if gG == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gQ = m.G1
	if gQ == 1 {
		g = at
		h = T
		i = c
		j = v
		k = w
		l = x
		n = 11
		goto a
	}
	ax = cj
	goto ak
bT:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(au)))
	gq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = gp
	a3 = gq
	ce = gs
	cf = gr
	goto bU
b2:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a4
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 16
	cj = 0
	goto k
bV:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cg = gz
	goto bW
bX:
	gB = *(*int32)(unsafe.Add(a, _consts[55]))
	gC = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = gC
	a5 = gB
	goto bY
bZ:
	m.StepsLeft = b - 1
	gE = Fn7527(m, a4, av, a3, a5)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b2
	}
	ci = gE
	goto b0
b1:
	cj = ci
	goto k
al:
	m.StepsLeft = b - 1
	Fn3075(m, c, 4, ax)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		g = ax
		h = T
		i = c
		j = v
		k = w
		l = x
		n = 12
		goto a
	}
	goto am
ao:
	m.StepsLeft = b
	return c
ap:
	m.StepsLeft = b - 1
	Fn4020(m, D, 16783904)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		g = D
		h = U
		i = V
		j = W
		k = X
		l = Y
		n = 13
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	gY = *(*int32)(unsafe.Add(a, _consts[53]))
	a6 = gY
	goto au
av:
	m.StepsLeft = b - 1
	Fn3993(m, a6, 16826287, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		g = a6
		h = cp
		i = cq
		j = cr
		k = cs
		l = ct
		n = 14
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8483(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn8480(m, b)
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
	Fn4467(m, b, c)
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
	Fn4467(m, b, c)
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
	Fn4467(m, b, c)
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
	Fn8481(m, b, c)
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
	Fn4467(m, b, c)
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
	z = *(*int32)(unsafe.Add(a, _consts[13]))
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
func Fn8919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aW, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, i, c, g, A, h, n, R, S, T, U, V, W int32
	var X, be, bf, bg, bh, bi, bj, bk, B, bl, C, bm, Y, bn, bo, bp int32
	var bq, o, Z, aa, br, bs, D, bt, ab, bu, ac, ad, bv, ae, bw, bx int32
	var p, q, r, s, E, F, G, by, bz, t, bA, af, ag, bB, bC, ah int32
	var bD, H, ai, u, aj, v, ak, w, x, bE, I, bF, al, bG, am, bH int32
	var an, J, ao, ap, aq, ar, K, L, as, bI, at, au, av, aw, bJ, y int32
	var ax, k, ay, l, bK, bL, bM, az, aA, j, aB, aC, N, aD, O, aE int32
	var aF, aG, P, aH, aI, aJ, aK, bN, aL, bO, bP, bQ, bR, bS, bT, bU int32
	var aM, bV, bW, bX, bY, bZ, b0, b1, aN, b2, b3, aO, aP, Q, b4, aQ int32
	var aR, b5, b6, b7, b8, b9, ca, cb, aS, cc, cd, ce, cf, cg, aT, ch int32
	var ci, aU, aV, cj, ck, cl, cm, cn, co, e, cp, cq, cr int32
	var z int64
	_ = bB
	f = 0
	aW = m.G1
	if aW == 2 {
		goto c
	}
	i = l0
	c = l1
	g = l2
	A = l3
	h = l4
	n = l5
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	X = f
d:
	be = m.G1
	if be == 2 {
		goto e
	}
	B = f
f:
	bl = m.G1
	if bl == 0 {
		goto g
	}
	p = R
	q = S
	r = T
	s = U
	E = V
	F = W
	G = X
h:
	by = m.G1
	if by == 0 {
		goto i
	}
	t = p
j:
	bA = m.G1
	af = 0
	if base.B2i32(bA == af)|base.B2i32(B == af) != 0 {
		goto k
	}
l:
	ah = t
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	aK = ah
o:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(B == 1) != 0 {
		goto p
	}
q:
	ci = m.G1
	if ci == 0 {
		goto r
	}
	m.StepsLeft = b
	return
c:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 52
	a0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = a1
	c = bd
	g = a2
	A = a3
	h = a4
	n = a5
	R = a6
	S = a7
	T = a8
	U = a9
	V = ba
	W = bb
	X = bc
	goto d
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aV
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = G
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 52
	m.StepsLeft = b
	return
e:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	B = bk
	goto f
g:
	C = 16
	bm = *(*int32)(unsafe.Add(a, uint32(g+C)))
	Y = 4
	bn = *(*int32)(unsafe.Add(a, uint32(c+Y)))
	bo = *(*int32)(unsafe.Add(a, uint32(c+C)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(g+Y)))
	o = 8
	Z = *(*int32)(unsafe.Add(a, uint32(bq+o)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+o)))
	br = *(*int32)(unsafe.Add(a, uint32(aa+C)))
	bs = *(*int32)(unsafe.Add(a, uint32(aa+o)))
	D = g + o
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = bt & -4
	if ab == c+12 {
		goto s
	}
t:
	bw = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(i+20)))
	p = base.B2i32(bw&(bx^-1) == 0)
	q = bm
	r = bn
	s = br
	E = bp
	F = Z
	G = bs
	goto h
s:
	bu = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bu
	ac = 1
	ad = 3
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if bv&ad == ac {
		goto u
	}
	ae = ad
v:
	*(*int32)(unsafe.Add(a, uint32(D))) = c + 40 | ae
	goto t
u:
	ae = ac
	goto v
i:
	if p != 0 {
		ah = p
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i+28)))
	t = bz
	goto j
k:
	ag = 0
	m.StepsLeft = b - 1
	bB = Fn8013(m, t, ag)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aU = t
		aV = ag
		goto a
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c + 28
	H = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ai = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ai
	u = H + 4
	if h != 0 {
		goto w
	}
	y = u
	ax = ai
x:
	k = n - h
	ay = 2
	l = y + k<<(uint(ay)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if uint32(l+bK<<(uint(ay)%32)+28) < uint32(c) {
		goto y
	}
	aK = k
	goto o
w:
	aj = h & 3
	if 4 <= uint32(h) {
		goto z
	}
	ap = u
	aq = f
A:
	ar = 2
	K = ap
	L = r + (aq<<(uint(ar)%32) - q<<(uint(ar)%32))
	as = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	at = 4
	au = K + at
	av = as - 1
	if av != 0 {
		K = au
		L = L + at
		as = av
		goto B
	}
	aw = au
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	y = aw
	ax = bJ
	goto x
z:
	v = 0
	ak = f
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = u + v
	x = v + (r - q<<2)
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	I = 4
	bF = *(*int32)(unsafe.Add(a, uint32(x+I)))
	*(*int32)(unsafe.Add(a, uint32(w+I))) = bF
	al = 8
	bG = *(*int32)(unsafe.Add(a, uint32(x+al)))
	*(*int32)(unsafe.Add(a, uint32(w+al))) = bG
	am = 12
	bH = *(*int32)(unsafe.Add(a, uint32(x+am)))
	*(*int32)(unsafe.Add(a, uint32(w+am))) = bH
	an = v + 16
	J = ak + I
	if h&-4 != J {
		v = an
		ak = J
		goto D
	}
	ao = u + an
	if aj == 0 {
		aw = ao
		goto C
	}
	ap = ao
	aq = J
	goto A
y:
	bL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if k <= 0 {
		goto b
	}
	az = k & 7
	aA = 0
	if uint32(h-n) <= 4294967288 {
		goto E
	}
	aD = aA
F:
	O = y + aD<<2
	aE = az
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	aF = aE - 1
	if aF != 0 {
		O = O + 4
		aE = aF
		goto G
	}
b:
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(l+aG))) = bL
	P = 8
	aH = l + P
	aI = 32
	*(*int32)(unsafe.Add(a, uint32(aH))) = E&aI | 286326787
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aH
	*(*int32)(unsafe.Add(a, uint32(c+P))) = G
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(c+aG))) = l + aJ
	*(*int32)(unsafe.Add(a, uint32(c+aI))) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = A<<2 + bM
	*(*int32)(unsafe.Add(a, uint32(i+P))) = c
	*(*int32)(unsafe.Add(a, uint32(c+aJ))) = ax
	m.StepsLeft = b
	return
E:
	j = y
	aB = aA
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 8589934594
	*(*int64)(unsafe.Add(a, uint32(j))) = z
	*(*int64)(unsafe.Add(a, uint32(j+24))) = z
	*(*int64)(unsafe.Add(a, uint32(j+16))) = z
	aC = 8
	*(*int64)(unsafe.Add(a, uint32(j+aC))) = z
	N = aB + aC
	if k&2147483640 != N {
		j = j + 32
		aB = N
		goto H
	}
	if az == 0 {
		goto b
	}
	aD = N
	goto F
p:
	aL = 0
	bO = m.G1
	if bO == 2 {
		goto I
	}
	aM = aL
J:
	bV = m.G1
	if bV == 2 {
		goto K
	}
	aN = aL
L:
	b2 = m.G1
	if b2 == 0 {
		goto M
	}
	Q = aM
N:
	b4 = m.G1
	aQ = 0
	if base.B2i32(b4 == aQ)|base.B2i32(aN == aQ) != 0 {
		goto O
	}
P:
	b6 = m.G1
	if b6 == 0 {
		goto Q
	}
R:
	aT = 1
	ch = m.G1
	if ch == aT {
		aU = aK
		aV = aT
		goto a
	}
	goto q
I:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aM = bU
	goto J
S:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aS
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = Q
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aS
	goto R
K:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aN = b1
	goto L
M:
	b3 = m.G0
	aO = b3 - 16
	m.G0 = aO
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aP
	Q = aP
	goto N
O:
	aR = 1
	m.StepsLeft = b - 1
	Fn8597(m, Q, aR)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == aR {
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
}
func Fn9342(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bi, bj, bk, bl, bm, s, bn, bo, bp, A, V, i, bq, br, bs int32
	var bt, bu, bv, bw, B, bx, W, c, X, by, t, d, u, Y, C, Z int32
	var e, aa, ab, ac, ad, ae, af, v, D, E, j, k, ag, w, l, ah int32
	var ai, aj, F, ak, al, am, an, ao, x, G, ap, aq, ar, H, as, at int32
	var au, bz, av, I, bA, aw, ax, bB, bC, bD, bE, bF, bG, bH, ay, bI int32
	var bJ, bK, bL, bM, bN, bO, az, bP, bQ, f, J, bR, aA, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, aB, b0, b1, b2, b3, b4, b5, b6, n, b7, aC int32
	var b8, b9, ca, cb, cc, cd, ce, aD, cf, cg, ch, ci, cj, ck, cl, aE int32
	var cm, cn, g, K, co, aF, cp, cq, cr, cs, ct, cu, cv, cw, aG, cx int32
	var cy, cz, cA, cB, aH, cC, cD, L, cE, aI, N, cF, aJ, cG, aK, aL int32
	var cH, cI, cJ, cK, cL, cM, y, cN, cO, cP int32
	var cQ, o, cR, O, z, cS, cT, aM, aN, P, p, cU, aO, aP, h, aQ int64
	var aR, aS, aT, cV, cW, aU, aV, aW, cX, aX, cY, aY, aZ, a0, Q, R int64
	var a1, a2, cZ, c0, a3, a4, a5, a6, c1, a7, a8, c2, c3, a9, c4, ba int64
	var c5, bb, S, bc, c6, c7, bd, be, bf, bg, T, q, U, bh int64
	_, _ = bS, cp
	r = 0
	bi = m.G1
	if bi == 2 {
		goto e
	}
	A = l2
	o = 0
	V = r
	i = r
f:
	bq = m.G1
	if bq == 2 {
		goto g
	}
	B = r
h:
	bx = m.G1
	if bx == 0 {
		goto i
	}
	c = V
	X = r
j:
	by = m.G1
	if by == 0 {
		goto k
	}
	T = o
	I = i
l:
	bA = m.G1
	aw = 0
	if base.B2i32(bA == aw)|base.B2i32(B == aw) != 0 {
		goto m
	}
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	q = T
	n = I
a:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(B == 1) != 0 {
		goto p
	}
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
	U = q
	L = n
b:
	cE = m.G1
	if cE == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A = bn
	o = cQ
	V = bp
	i = bo
	goto f
c:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aL
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = bh
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	m.StepsLeft = b
	return 0
g:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	B = bw
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = W
	X = base.B2i32(uint32(W) < 2)
	goto j
k:
	if X != 0 {
		q = o
		n = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(t) < uint32(c) {
		q = o
		n = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = c - 1
	Y = *(*int32)(unsafe.Add(a, uint32(d+u<<2)))
	if 0 <= Y {
		q = o
		n = i
		goto a
	}
	C = 2
	Z = c - C
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(d+Z<<(uint(C)%32)))))
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e+t<<(uint(C)%32)))) = aa
	ab = t - c + 1
	if ab == aa {
		goto t
	}
	O = base.I64_extend_i32_u(Y)
	ac = 2
	ad = c << (uint(ac) % 32)
	ae = c & 1
	af = 0 - c&-2
	z = 0
	v = e + (t<<(uint(ac)%32) - ad)
	D = ab
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 2
	j = e + D<<(uint(E)%32) - 4
	k = ad + j
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(j+u<<(uint(E)%32)))))
	aM = cS<<32 | cT
	aN = base.I64_div_u_s(aM, O)
	P = aM - O*aN
	p = aN
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(p) <= 4294967295 {
		goto w
	}
x:
	aO = p - 1
	aP = P + O
	if uint64(aP) < 4294967296 {
		P = aP
		p = aO
		goto v
	}
	h = aO
y:
	if u == 0 {
		goto z
	}
	aR = 0
	ag = 0
	w = d
	aS = aR
	aT = aR
	l = v
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	aU = aT + h*cW
	aV = 4294967295
	aW = aS + cV - aU&aV
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aW)
	ah = 4
	ai = l + ah
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	aX = 63
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(w+ah))))
	aY = 32
	aZ = h*cY + int64(uint64(aU)>>(uint(aY)%64))
	a0 = cX + aW>>(uint(aX)%64) - aZ&aV
	*(*uint32)(unsafe.Add(a, uint32(ai))) = uint32(a0)
	Q = a0 >> (uint(aX) % 64)
	R = int64(uint64(aZ) >> (uint(aY) % 64))
	aj = 8
	F = ag - 2
	if af != F {
		ag = F
		w = w + aj
		aS = Q
		aT = R
		l = l + aj
		goto A
	}
	if ae == 0 {
		a5 = Q
		a6 = R
		goto B
	}
	a1 = Q
	a2 = R
	ak = 0 - F
C:
	al = ak << 2
	am = j + al
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(al+d))))
	a3 = a2 + h*c0
	a4 = cZ + a1 - a3&4294967295
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(a4)
	a5 = a4 >> 63
	a6 = int64(uint64(a3) >> 32)
B:
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	a7 = c1 + (a5 - a6)
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(a7)
	if a7 < 0 {
		goto D
	}
	bf = h
E:
	if uint64(z) < 4294967296 {
		goto F
	}
	T = z
	I = e
	goto l
t:
	U = 0
	L = e
	goto b
w:
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(j+Z<<(uint(E)%32)))))
	if uint64(p*cR) <= uint64(cU|P<<32) {
		h = p
		goto y
	}
	goto x
z:
	aQ = 0
	a1 = aQ
	a2 = aQ
	ak = 0
	goto C
D:
	if u == 0 {
		goto G
	}
	an = 0
	ao = an
	a8 = 0
	x = an
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = x + v
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	ap = x + d
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(ap))))
	a9 = a8 + c2 + c3
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(a9)
	aq = 4
	ar = G + aq
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	ba = 32
	c5 = int64(*(*uint32)(unsafe.Add(a, uint32(ap+aq))))
	bb = c4 + int64(uint64(a9)>>(uint(ba)%64)) + c5
	*(*uint32)(unsafe.Add(a, uint32(ar))) = uint32(bb)
	S = int64(uint64(bb) >> (uint(ba) % 64))
	H = ao - 2
	if af != H {
		ao = H
		a8 = S
		x = x + 8
		goto H
	}
	if ae == 0 {
		be = S
		goto I
	}
	bc = S
	as = 0 - H
J:
	at = as << 2
	au = j + at
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(at+d))))
	bd = c6 + bc + c7
	*(*uint32)(unsafe.Add(a, uint32(au))) = uint32(bd)
	be = int64(uint64(bd) >> 32)
I:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bz + base.I32_wrap_i64(be)
	bf = h - 1
	goto E
G:
	bc = 0
	as = 0
	goto J
F:
	bg = bf | z<<32
	av = D - 1
	if av == 0 {
		U = bg
		L = e
		goto b
	}
	z = bg
	v = v - 4
	D = av
	goto u
m:
	ax = 0
	bB = m.G1
	if bB == 2 {
		goto K
	}
	ay = ax
L:
	bI = m.G1
	if bI == 2 {
		goto M
	}
	az = ax
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	J = ay
P:
	bR = m.G1
	aA = 0
	if base.B2i32(bR == aA)|base.B2i32(az == aA) != 0 {
		goto Q
	}
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
T:
	b5 = m.G1
	if b5 == 1 {
		bh = T
		aK = I
		aL = 0
		goto c
	}
	goto n
K:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ay = bH
	goto L
U:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + aB
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = J
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + aB
	goto T
M:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	az = bO
	goto N
O:
	bQ = m.G0
	f = bQ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 162
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16888649
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16908921
	*(*int32)(unsafe.Add(a, uint32(f))) = 16952503
	J = f
	goto P
Q:
	m.StepsLeft = b - 1
	bS = Fn9809(m, 18694048, 17011899, J)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aC = 0
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	aD = aC
W:
	cf = m.G1
	if cf == 2 {
		goto X
	}
	aE = aC
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	K = aD
aa:
	co = m.G1
	aF = 0
	if base.B2i32(co == aF)|base.B2i32(aE == aF) != 0 {
		goto ab
	}
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
ae:
	aH = 1
	cC = m.G1
	if cC == aH {
		bh = q
		aK = n
		aL = aH
		goto c
	}
	goto q
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aD = ce
	goto W
af:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aG
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = K
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aG
	goto ae
X:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aE = cl
	goto Y
Z:
	cn = m.G0
	g = cn - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 114
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16888649
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16908921
	*(*int32)(unsafe.Add(a, uint32(g))) = 16950252
	K = g
	goto aa
ab:
	m.StepsLeft = b - 1
	cp = Fn9809(m, 18694048, 17011899, K)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aI = c
	N = L
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	if cF == 0 {
		goto ah
	}
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cG)
d:
	m.StepsLeft = b
	return U
ah:
	aJ = aI - 1
	if aJ != 0 {
		aI = aJ
		N = N + 4
		goto ag
	}
	goto d
	goto d
}
func Fn9373(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aT, aU, aV, aW, aX, k, aY, aZ, a0, a1, a2, a3, a4, o, i int32
	var I, J, K, L, x, a5, a6, a7, a8, a9, ba, bb, y, bc, bd, N int32
	var O, be, g, h, j, e, bf, bg, bh, bi, t, u, bj, P, Q, bk int32
	var bl, bm, bn, bo, R, bp, bq, v, r, br, bs, bt, bu, bv, bw, bx int32
	var S, by, bz, T, bA, bB, U, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, V, bM, bN, bO, W, bP, p, bQ, bR, X, bS, Y, q, bT, Z int32
	var bU, z, bV, aa, bW, ab, ac, bX, bY, ad, ae, bZ, af, A, b0, ag int32
	var ah, b1, ai, aj, b2, ak, al, b3, am, an, b4, ao, ap, b5, b6, aq int32
	var ar, as, at, au, b7, av, aw, b8, B, ax, b9, ay, ca, az, aA, aB int32
	var aC, cb, aD, b, d, f, cc, cd, ce, aE, w, s, aF, C, aG, cf int32
	var aH, D, aI, E, F, G, H, cg, aJ, ch, ci, aK, aL, aM, aN, aO int32
	var aP, aQ, cj, ck, cl, cm, cn, co, l, cp, cq, cr int32
	var cs, aR, aS, ct int64
	n = 0
	aT = m.G1
	if aT == 2 {
		goto e
	}
	o = l0
	i = l1
	I = n
	J = n
	K = n
	L = n
	x = n
f:
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	y = n
h:
	bc = m.G1
	if bc == 0 {
		goto i
	}
	g = I
	h = J
	j = K
	e = L
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	t = g
	u = h
l:
	bj = m.G1
	P = 0
	if base.B2i32(bj == P)|base.B2i32(y == P) != 0 {
		goto m
	}
	p = t
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	ad = p
	ae = u
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	af = ad
	A = ae
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	ag = af
	ah = A
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	ai = ag
	aj = ah
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	ak = ai
	al = aj
x:
	b3 = m.G1
	if b3 == 0 {
		goto y
	}
	am = ak
	an = al
z:
	b4 = m.G1
	if b4 == 0 {
		goto A
	}
	ao = am
	ap = an
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	at = ao
	au = ap
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	av = at
	aw = au
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	B = av
	ax = aw
H:
	b9 = m.G1
	if b9 == 0 {
		goto I
	}
	az = ax
J:
	aA = B
	aB = az
	aC = e
K:
	cb = m.G1
	if cb != 0 {
		goto L
	}
	aD = 2
M:
	b = aA
	d = aD
	f = aC
a:
	cc = m.G1
	if cc == 0 {
		goto N
	}
	E = o
	F = i
	G = f
	H = x
O:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(y == 1) != 0 {
		goto P
	}
b:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
R:
	m.StepsLeft = c
	return
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 28
	aX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = aY
	i = a4
	I = aZ
	J = a0
	K = a1
	L = a2
	x = a3
	goto f
c:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aQ
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aP
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 28
	m.StepsLeft = c
	return
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	y = bb
	goto h
i:
	bd = m.G0
	N = bd - 16
	m.G0 = N
	O = 10
	be = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	g = 16882299
	h = O
	j = N
	e = be - O
	goto j
k:
	switch e {
	case 0, 20, 53, 70, 79, 87, 102:
		b = g
		d = h
		f = e
		goto a
	default:
		goto b
	case 9:
	case 27:
		ad = g
		ae = h
		goto p
	case 32:
		af = g
		A = h
		goto r
	case 36:
		ag = g
		ah = h
		goto t
	case 42:
		ai = g
		aj = h
		goto v
	case 45, 59, 73, 75, 76, 114, 116, 127, 128, 129, 132, 134:
		ak = g
		al = h
		goto x
	case 98:
		am = g
		an = h
		goto z
	case 113:
		ao = g
		ap = h
		goto B
	case 124:
		at = g
		au = h
		goto D
	case 135:
		av = g
		aw = h
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if bg != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i+36)))
	if bh == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+28)))
	t = o + 364
	u = bi
	goto l
m:
	Q = 0
	bk = m.G1
	if bk == 2 {
		goto S
	}
	v = t
	r = u
T:
	br = m.G1
	if br == 2 {
		goto U
	}
	S = Q
V:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto W
	}
	T = base.B2i32(r == 0)
X:
	if by|T == 0 {
		goto Y
	}
Z:
	bB = m.G1
	U = 0
	if base.B2i32(bB == U)|base.B2i32(S == U) != 0 {
		goto aa
	}
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
ad:
	bE = m.G1
	if bE == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = m.G1
	if bP == 1 {
		aK = o
		aL = i
		aM = t
		aN = u
		aO = e
		aP = x
		aQ = 0
		goto c
	}
	p = W
	goto n
S:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	bq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	v = bp
	r = bq
	goto T
af:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	W = 0
	goto d
U:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto V
W:
	T = Q
	goto X
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if uint32(r) <= uint32(bA) {
		goto ad
	}
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn9753(m, 16864301, 16908837, 310, 16793404)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto af
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(v+4)))
	W = bF + r<<3 - 8
	goto d
o:
	bR = *(*int32)(unsafe.Add(a, uint32(p+4)))
	switch bR - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
	default:
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bX != 15676 {
		goto b
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(ac+1))))
	if bY != 15933 {
		goto b
	}
	b = 16941592
	d = 3
	f = e
	goto a
ah:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	Z = bT - 42
	switch Z {
	case 0:
		B = q
		ax = Z
		goto H
	default:
		goto b
	case 19:
		goto ai
	case 22:
		goto aj
	}
ag:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = bS - 37
	switch Y {
	case 0, 1, 5, 6, 8, 10, 23, 25, 57, 87:
		b = X
		d = 1
		f = Y
		goto a
	default:
		goto b
	}
aj:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ab = bW - 43
	switch ab {
	case 0, 2:
		b = q
		d = 2
		f = ab
		goto a
	default:
		goto b
	}
ai:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	z = bU - 33
	bV = base.B2i32(29 < uint32(z))
	if 29 < uint32(z) {
		goto b
	}
	aa = int32(1) << (uint(z) % 32) & 939524097
	if aa != 0 {
		aA = q
		aB = aa
		aC = bV
		goto K
	}
	goto b
q:
	b = 16945407
	d = 2
	f = e
	goto a
s:
	b = 16793729
	d = A
	f = e
	goto a
u:
	b = 16940416
	d = 8
	f = e
	goto a
w:
	b = 16872869
	d = 5
	f = e
	goto a
y:
	b = 16851541
	d = 9
	f = e
	goto a
A:
	b = 16850255
	d = 3
	f = e
	goto a
C:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	aq = b6 & 4
	if aq != 0 {
		goto ak
	}
	ar = 16957739
al:
	if aq != 0 {
		goto am
	}
	as = 2
an:
	b = ar
	d = as
	f = e
	goto a
ak:
	ar = 16957738
	goto al
am:
	as = 3
	goto an
E:
	b = 16863457
	d = 4
	f = e
	goto a
G:
	b = 16866700
	d = 4
	f = e
	goto a
I:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ca = base.B2i32(ay != 42)
	if ay != 42 {
		goto b
	}
	az = ca
	goto J
L:
	aD = aB
	goto M
N:
	cd = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aE = 0
	w = b
	s = d
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(s) < 8 {
		goto ap
	}
	aF = 8
	cs = *(*int64)(unsafe.Add(a, uint32(w)))
	aR = cs ^ base.I64_extend_i32_u(aE)*72340172838076673
	aS = -9187201950435737472
	if (72340172838076672-aR|aR)&aS == aS {
		w = w + aF
		s = s - aF
		goto ao
	}
aq:
	C = 0
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = C + w
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cf == aE {
		D = aG
		goto as
	}
	aH = C + 1
	if s != aH {
		C = aH
		goto ar
	}
at:
	D = 0
as:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	if D != 0 {
		goto au
	}
	aI = d
av:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aI
	ct = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ct
	E = o + 264
	F = o + 4
	G = cd
	H = ce
	goto O
ap:
	if s == 0 {
		goto at
	}
	goto aq
au:
	aI = D - b
	goto av
P:
	m.StepsLeft = c - 1
	Fn9231(m, F, E, H, G, 330, j)
	a = m.M
	c = m.StepsLeft
	aJ = 1
	ch = m.G1
	if ch == aJ {
		aK = E
		aL = F
		aM = b
		aN = d
		aO = G
		aP = H
		aQ = aJ
		goto c
	}
	goto b
Q:
	m.G0 = j + 16
	goto R
}
func Fn9432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, a4, a5, a6, a7, a8, h, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var b, i, e, au, av, S, T, U, V, bi, bj, bk, bl, bm, bn, bo int32
	var v, bp, bq, aw, br, w, c, bs, ax, bt, ay, bu, az, aA, bv, bw int32
	var x, y, z, l, n, bx, aB, by, bz, bA, bB, bC, p, bD, bE, bF int32
	var bG, bH, bI, A, aC, B, W, X, Y, bJ, bK, bL, bM, bN, bO, bP int32
	var aD, bQ, aE, o, aF, bR, bS, Z, aG, aH, C, bT, aI, bU, bV, aJ int32
	var k, bW, bX, bY, bZ, b0, b1, b2, b3, q, b4, b5, b6, aK, b7, g int32
	var b8, aL, b9, r, s, ca, aM, aN, aO, aa, cb, cc, cd, D, E, F int32
	var G, ce, aP, cf, aQ, aR, aS, aT, cg, ab, ac, ad, ae, af, ag, ah int32
	var ai, ch, aU, ci, cj, ck, cl, cm, cn, co, aV, cp, cq, cr, cs, ct int32
	var cu, cv, aW, cw, cx, t, aj, cy, aX, cz, cA, cB, cC, cD, cE, cF int32
	var cG, aY, cH, cI, cJ, cK, cL, cM, cN, ak, al, am, an, ao, ap, aq int32
	var ar, cO, aZ, cP, cQ, cR, cS, cT, cU, cV, a0, cW, cX, cY, cZ, c0 int32
	var c1, c2, a1, c3, c4, u, as, c5, a2, c6, c7, c8, c9, da, db, dc int32
	var dd, a3, de, df, dg, dh, di, dj, dk, H, I, J, K, L, N, O int32
	var P, Q, dl, dm, dn, do, dp, dq, j, dr, ds, dt int32
	var R, du, dv, dw, dx, at int64
	_, _ = cz, c6
	f = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	b = l0
	i = l1
	e = l2
	au = f
	av = f
	S = f
	T = f
	U = f
	V = f
f:
	bi = m.G1
	if bi == 2 {
		goto g
	}
	v = f
h:
	bp = m.G1
	if bp == 0 {
		goto i
	}
	w = au
	c = av
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	x = w
	y = S
	z = T
	l = U
	n = V
l:
	bx = m.G1
	aB = 0
	if base.B2i32(bx == aB)|base.B2i32(v == aB) != 0 {
		goto m
	}
	g = x
n:
	b8 = m.G1
	if b8 == 0 {
		goto o
	}
	r = y
	s = z
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	D = b
	E = i
	F = e
	G = r
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
t:
	aQ = D
	aR = E
	aS = F
	aT = G
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	ab = aQ
	ac = aR
	ad = aS
	ae = g
	af = aT
	ag = s
	ah = l
	ai = n
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(v == 2) != 0 {
		goto x
	}
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	ak = ab
	al = ac
	am = ad
	an = ae
	ao = af
	ap = ag
	aq = ah
	ar = ai
b:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(v == 3) != 0 {
		goto A
	}
B:
	dk = m.G1
	if dk == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 36
	a8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	be = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = a9
	i = bh
	e = ba
	au = bb
	av = bc
	S = bd
	T = be
	U = bf
	V = bg
	goto f
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = Q
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = P
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 36
	m.StepsLeft = d
	return 0
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	v = bo
	goto h
i:
	bq = m.G0
	aw = bq - 48
	m.G0 = aw
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	w = base.B2i32(br != 72)
	c = aw
	goto j
k:
	if w != 0 {
		ab = b
		ac = i
		ad = e
		ae = w
		af = S
		ag = T
		ah = U
		ai = V
		goto w
	}
	ax = b + 28
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bt + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	bu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	az = e + 4
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bu - aA
	bv = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aA - bv
	R = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	du = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = du
	x = ay
	y = bw
	z = az
	l = i | 2
	n = c + 16
	goto l
m:
	by = m.G1
	if by == 2 {
		goto D
	}
	A = y
	aC = f
	B = c
	W = x
	X = l
	Y = n
E:
	bJ = m.G1
	if bJ == 2 {
		goto F
	}
	aD = f
G:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	o = aC
	aF = f
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
K:
	bT = m.G1
	aI = 0
	if base.B2i32(bT == aI)|base.B2i32(aD == aI) != 0 {
		goto L
	}
	aJ = o
M:
	k = aJ
N:
	bW = m.G1
	if bW == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b7 = m.G1
	if b7 == 1 {
		H = b
		I = i
		J = e
		K = x
		L = y
		N = z
		O = l
		P = n
		Q = 0
		goto a
	}
	g = aK
	goto n
D:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 24
	bC = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	A = bD
	aC = bG
	B = bI
	W = bH
	X = bE
	Y = bF
	goto E
P:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	aK = 0
	goto c
F:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aD = bP
	goto G
H:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	o = aE
	aF = base.B2i32(aE == 0)
	goto I
J:
	if aF != 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aG = bS - Z
	aH = o + Z
	C = (-12 - aH) & 3
	if uint32(aG) < uint32(C) {
		goto d
	}
	if !(uint32(aG-C) < 32) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = C + Z + 32
		k = C + (aH + 12)
		goto N
	}
d:
	goto K
L:
	m.StepsLeft = d - 1
	bU = Fn9182(m, A, 32, 4)
	a = m.M
	d = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto P
	}
	aJ = bU
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(X)
	bX = 83
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bX)
	dv = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dx
	aK = k
	goto c
o:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b+408)))
	r = base.B2i32(aL != b9)
	s = aL
	goto p
q:
	if r == 0 {
		goto Q
	}
	if base.I32_popcnt(i) != 1 {
		ak = b
		al = i
		am = e
		an = g
		ao = r
		ap = s
		aq = l
		ar = n
		goto b
	}
	aa = base.I32_ctz(i) - 2
	if 4 <= uint32(aa) {
		ak = b
		al = aa
		am = e
		an = g
		ao = r
		ap = s
		aq = l
		ar = n
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[113])))
	cc = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	D = cd
	E = cb
	F = cc
	G = g + 16
	goto r
Q:
	at = *(*int64)(unsafe.Add(a, uint32(b+400)))
	*(*int64)(unsafe.Add(a, uint32(g+24))) = at
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = aM
	if uint64(at) < 4294967296 {
		goto R
	}
	aN = 2
S:
	if at == 0 {
		goto T
	}
	aO = aN
U:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aO
	aQ = b
	aR = i
	aS = e
	aT = r
	goto u
R:
	aN = 1
	goto S
T:
	aO = aM
	goto U
s:
	m.StepsLeft = d - 1
	Fn9349(m, D, G, E, s, F)
	a = m.M
	d = m.StepsLeft
	aP = 1
	cf = m.G1
	if cf == aP {
		H = D
		I = E
		J = F
		K = g
		L = G
		N = s
		O = l
		P = n
		Q = aP
		goto a
	}
	goto t
v:
	m.G0 = c + 48
	m.StepsLeft = d
	return g
x:
	aU = 0
	ci = m.G1
	if ci == 2 {
		goto V
	}
	aV = aU
W:
	cp = m.G1
	if cp == 2 {
		goto X
	}
	aW = aU
Y:
	cw = m.G1
	if cw == 0 {
		goto Z
	}
	aj = aV
aa:
	cy = m.G1
	aX = 0
	if base.B2i32(cy == aX)|base.B2i32(aW == aX) != 0 {
		goto ab
	}
ac:
	cB = m.G1
	if cB == 0 {
		goto ad
	}
ae:
	cM = m.G1
	if cM == 1 {
		H = ab
		I = ac
		J = ad
		K = ae
		L = af
		N = ag
		O = ah
		P = ai
		Q = 2
		goto a
	}
	goto y
V:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aV = co
	goto W
af:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aY
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aj
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aY
	goto ae
X:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aW = cv
	goto Y
Z:
	cx = m.G0
	t = cx - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 4773
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16869778
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(t))) = 16921560
	aj = t
	goto aa
ab:
	m.StepsLeft = d - 1
	cz = Fn9809(m, 18694048, 17011899, aj)
	a = m.M
	d = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aZ = 0
	cP = m.G1
	if cP == 2 {
		goto ag
	}
	a0 = aZ
ah:
	cW = m.G1
	if cW == 2 {
		goto ai
	}
	a1 = aZ
aj:
	c3 = m.G1
	if c3 == 0 {
		goto ak
	}
	as = a0
al:
	c5 = m.G1
	a2 = 0
	if base.B2i32(c5 == a2)|base.B2i32(a1 == a2) != 0 {
		goto am
	}
an:
	c8 = m.G1
	if c8 == 0 {
		goto ao
	}
ap:
	dj = m.G1
	if dj == 1 {
		H = ak
		I = al
		J = am
		K = an
		L = ao
		N = ap
		O = aq
		P = ar
		Q = 3
		goto a
	}
	goto B
ag:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a0 = cV
	goto ah
aq:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + a3
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = as
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + a3
	goto ap
ai:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a1 = c2
	goto aj
ak:
	c4 = m.G0
	u = c4 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 4793
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16869778
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(u))) = 16983047
	as = u
	goto al
am:
	m.StepsLeft = d - 1
	c6 = Fn9809(m, 18694048, 17011899, as)
	a = m.M
	d = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bi, bj, bk, bl, bm, g, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, e, c, G, H, ab, I, aO, aP, aQ, C, bx, by, bz, bA, bB int32
	var bC, bD, h, bE, bF, aR, aS, bG, d, J, K, bH, aT, bI, aU, bJ int32
	var bK, bL, bM, bN, f, ac, i, bO, ad, aV, aW, aX, L, aY, bP, aZ int32
	var aw, a0, bQ, ax, bR, N, O, ae, P, Q, bS, a1, bT, bU, R, ay int32
	var az, a2, S, bV, T, af, D, bW, bX, bY, bZ, E, b0, a3, b1, b2 int32
	var y, b3, b4, b5, b6, ag, ah, ai, aj, b7, b8, ak, al, k, U, V int32
	var b9, a4, ca, a5, cb, aA, cc, a6, cd, ce, aB, a7, am, an, ao, aC int32
	var cf, ap, cg, ch, ci, cj, ck, z, cl, cm, cn, co, cp, cq, cr, aq int32
	var aD, aE, aF, aG, a8, aH, cs, ct, cu, cv, cw, cx, cy, a9, cz, ba int32
	var A, bb, cA, cB, aI, bc, bd, ar, cC, be, cD, cE, bf, w, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, B, cN, cO, cP, bg, cQ, aJ, cR, x, W int32
	var X, Y, Z, as, at, au, cS, cT, cU, cV, av, cW, bh, cX, cY, aa int32
	var cZ, c0, c1, aK, aL, aM, aN, c2, c3, c4, l, n, o, p, q, r int32
	var s, t, u, v, c5, c6, c7, c8, c9, da, j, db, dc, dd int32
	var de, df, dg, dh int64
	F = 0
	bi = m.G1
	if bi == 2 {
		goto g
	}
	e = l0
	c = l1
	G = l2
	H = l3
	ab = l4
	I = l5
	aO = F
	aP = F
	aQ = F
	C = F
h:
	bx = m.G1
	if bx == 2 {
		goto i
	}
	h = F
j:
	bE = m.G1
	if bE == 0 {
		goto k
	}
	d = aO
	J = aP
	K = aQ
l:
	bH = m.G1
	if K != 0 {
		goto m
	}
	aT = 1
n:
	if aT != 0 {
		goto o
	}
	x = c
	W = G
	X = H
	Y = ab
	Z = I
	as = J
	at = K
	au = C
p:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 6) != 0 {
		goto q
	}
r:
	cU = m.G1
	if cU == 0 {
		goto s
	}
	av = e
t:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 7) != 0 {
		goto u
	}
	aa = Z
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	aK = av
	aL = x
	aM = W
	aN = X
x:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 8) != 0 {
		goto y
	}
b:
	c4 = m.G1
	if c4 == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	br = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bn
	c = bw
	G = bo
	H = bp
	ab = bq
	I = br
	aO = bs
	aP = bt
	aQ = bu
	C = bv
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = v
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = u
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 40
	m.StepsLeft = b
	return
i:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	h = bD
	goto j
k:
	bF = m.G0
	aR = bF - 32
	m.G0 = aR
	aS = c + 196
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	d = aR
	J = aS
	K = base.B2i32(bG != 165)
	goto l
m:
	aT = bH
	goto n
o:
	bI = m.G1
	aU = 0
	if base.B2i32(bI == aU)|base.B2i32(h == aU) != 0 {
		goto B
	}
C:
	bK = m.G1
	if bK == 0 {
		goto D
	}
	f = ab
	ac = J
	i = K
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	N = G
	O = H
	ae = I
	P = ac
	Q = C
G:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
I:
	bU = m.G1
	if bU == 0 {
		goto J
	}
	R = N
	ay = O
	az = ae
	a2 = P
	S = Q
K:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	T = ay
	af = az
	D = a2
M:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
O:
	bY = m.G1
	if bY == 0 {
		goto P
	}
	E = af
Q:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	y = T
S:
	b3 = m.G1
	if b3 == 0 {
		goto T
	}
	ag = R
	ah = y
	ai = D
	aj = S
U:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
W:
	ak = ag
	al = ah
	k = E
	U = ai
	V = aj
c:
	b9 = m.G1
	if b9 == 0 {
		goto X
	}
	am = c
	an = ak
	ao = al
	aC = f
Y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	aJ = k
aa:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	x = am
	W = an
	X = ao
	Y = aC
	Z = aJ
	as = U
	at = i
	au = V
	goto p
B:
	m.StepsLeft = b - 1
	Fn9371(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		l = e
		n = c
		o = G
		p = H
		q = ab
		r = I
		s = J
		t = K
		u = C
		v = 0
		goto a
	}
	goto C
D:
	bL = *(*int32)(unsafe.Add(a, uint32(c+192)))
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	bN = *(*int32)(unsafe.Add(a, uint32(c+188)))
	f = bN
	ac = base.B2i32(bM != 3)
	i = bL
	goto E
F:
	if ac != 0 {
		R = G
		ay = H
		az = I
		a2 = ac
		S = C
		goto K
	}
	ad = 0
	aV = c + 288
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = aV
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 19
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	if L == 0 {
		ax = aX
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(L+30))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L+28))))
	if bP&1 == 0 {
		goto ae
	}
	aZ = 1
	if aY&aZ == 0 {
		ad = aZ
		aV = L
		goto ac
	}
	aw = 0
	a0 = 8
	bQ = base.B2i32(ad&1 == aw)
	if ad&1 == aw {
		ak = a0
		al = bQ
		k = aw
		U = ad
		V = C
		goto c
	}
	ax = a0
d:
	bR = *(*int32)(unsafe.Add(a, uint32(c+172)))
	N = ax
	O = c + 4
	ae = c + 276
	P = f - bR
	Q = i - f
	goto G
ae:
	if aY&1 == 0 {
		aW = L
		goto ad
	}
	ax = aX
	goto d
H:
	m.StepsLeft = b - 1
	Fn9227(m, O, ae, P, Q, N)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	bT = m.G1
	if bT == a1 {
		l = e
		n = c
		o = N
		p = O
		q = f
		r = ae
		s = P
		t = i
		u = Q
		v = a1
		goto a
	}
	goto I
J:
	ak = N
	al = O
	k = 0
	U = P
	V = Q
	goto c
L:
	T = ay & 4
	af = (az + 1) & 65535
	D = d + 24
	goto M
N:
	m.StepsLeft = b - 1
	Fn9406(m, D, c, R, T, 101, af)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		l = e
		n = c
		o = R
		p = T
		q = f
		r = af
		s = D
		t = i
		u = S
		v = 2
		goto a
	}
	goto O
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = bZ
	goto Q
R:
	a3 = 1
	m.StepsLeft = b - 1
	b1 = Fn9462(m, c, E, a3)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == a3 {
		l = e
		n = c
		o = R
		p = T
		q = f
		r = E
		s = D
		t = i
		u = S
		v = 3
		goto a
	}
	y = b1
	goto S
T:
	b4 = base.B2i32(y == 0)
	if y == 0 {
		ak = b4
		al = y
		k = E
		U = D
		V = S
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ag = c + 4
	ah = b6
	ai = c + 276
	aj = b5
	goto U
V:
	m.StepsLeft = b - 1
	Fn9227(m, ag, ai, aj, ah, 295)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		l = e
		n = c
		o = ag
		p = ah
		q = f
		r = E
		s = ai
		t = i
		u = aj
		v = 4
		goto a
	}
	goto W
X:
	a4 = c + 28
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = ca + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	cb = *(*int32)(unsafe.Add(a, uint32(c+172)))
	aA = f - cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto af
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aB = i - f
	a7 = cd + (ce - aA)
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	de = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = df
	am = cc
	an = a5
	ao = d + 8
	aC = aB
	goto Y
af:
	a6 = i - f
	aB = a6
	a7 = a6
	goto ag
Z:
	ap = 0
	cg = m.G1
	if cg == 2 {
		goto ah
	}
	aq = am
	aD = an
	aE = ao
	aF = d
	aG = k
	a8 = ap
	aH = ap
ai:
	cs = m.G1
	if cs == 2 {
		goto aj
	}
	a9 = ap
ak:
	cz = m.G1
	if cz == 0 {
		goto al
	}
	A = a8
	bb = ap
am:
	cA = m.G1
	if cA == 0 {
		goto an
	}
ao:
	cC = m.G1
	be = 0
	if base.B2i32(cC == be)|base.B2i32(a9 == be) != 0 {
		goto ap
	}
	bf = A
aq:
	w = bf
ar:
	cF = m.G1
	if cF == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cQ = m.G1
	if cQ == 1 {
		l = e
		n = am
		o = an
		p = ao
		q = aC
		r = k
		s = U
		t = i
		u = V
		v = 5
		goto a
	}
	aJ = bg
	goto aa
ah:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 28
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	co = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(z)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = cl
	aD = cr
	aE = cn
	aF = co
	aG = cp
	a8 = cq
	aH = cm
	goto ai
at:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aq
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = A
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 28
	bg = 0
	goto e
aj:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a9 = cy
	goto ak
al:
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	A = ba
	bb = base.B2i32(ba == 0)
	goto am
an:
	if bb != 0 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(A+8)))
	bc = cB - aI
	bd = A + aI
	ar = (-12 - bd) & 3
	if uint32(bc) < uint32(ar) {
		goto f
	}
	if !(uint32(bc-ar) < 28) {
		*(*int32)(unsafe.Add(a, uint32(A+8))) = ar + aI + 28
		w = ar + (bd + 12)
		goto ar
	}
f:
	goto ao
ap:
	m.StepsLeft = b - 1
	cD = Fn9182(m, aq, 28, 4)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto at
	}
	bf = cD
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aD
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(aH)
	cG = 140
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(cG)
	dg = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dh
	bg = w
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	goto b
q:
	m.StepsLeft = b - 1
	Fn9406(m, e, x, W, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		l = e
		n = x
		o = W
		p = X
		q = Y
		r = Z
		s = as
		t = at
		u = au
		v = 6
		goto a
	}
	goto r
s:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	av = cV
	goto t
u:
	bh = 1
	m.StepsLeft = b - 1
	cX = Fn9462(m, x, av, bh)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bh {
		l = av
		n = x
		o = W
		p = X
		q = Y
		r = Z
		s = as
		t = at
		u = au
		v = 7
		goto a
	}
	aa = cX
	goto v
w:
	if aa == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	aK = x + 4
	aL = x + 276
	aM = c0
	aN = c1
	goto x
y:
	m.StepsLeft = b - 1
	Fn9227(m, aK, aL, aM, aN, 295)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = aK
		n = aL
		o = aM
		p = aN
		q = Y
		r = aa
		s = as
		t = at
		u = au
		v = 8
		goto a
	}
	goto b
z:
	m.G0 = d + 32
	goto A
}
