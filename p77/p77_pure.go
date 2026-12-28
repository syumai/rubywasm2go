package p77

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p67"
	"unsafe"
)

func Fn257(m *base.Module, l0 int32) int32 {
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
	aO = base.B2i32(C == 17163796)
	if C == 17163796 {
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
	Fn2371(m, P, 17163796)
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
	cg = Fn5224(m, aw, T, av)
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
	cy = Fn6978(m, c, F, be, U)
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
	cX = Fn5224(m, aC, Z, aB)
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
	df = Fn6292(m, 16824192, 3)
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
	dl = Fn6978(m, H, aa, bn, ab)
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
	dp = Fn6978(m, e, 43, bp, h)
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
	Fn2372(m, O, 16855314)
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
func Fn290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bh, bi, bj, bk, bl, t, bm, bn, bo, bp, bq, br, n, o, q int32
	var aC, aD, ai, bs, bt, bu, bv, bw, bx, by, f, bz, bA, aE, J, u int32
	var bB, aF, aG, bC, aH, bD, aI, aj, aJ, bE, bF, aK, ak, e, bG, bH int32
	var al, aL, bI, aM, bJ, bK, aN, bL, D, bM, aO, am, bN, bO, bP, bQ int32
	var bR, v, bS, bT, bU, bV, bW, bX, K, an, ao, ap, aq, aP, bY, bZ int32
	var b0, b1, b2, b3, b4, aQ, b5, b6, ar, b7, aR, b8, b9, aS, ca, cb int32
	var cc, cd, ce, cf, cg, w, ch, ci, cj, aT, ck, as, cl, d, c, cm int32
	var aU, at, cn, aV, aW, aX, co, L, N, cp, cq, cr, cs, ct, cu, O int32
	var cv, cw, cx, cy, P, au, av, aw, cz, cA, cB, cC, cD, cE, cF, cG int32
	var aY, aZ, cH, cI, a0, cJ, cK, cL, cM, cN, cO, cP, Q, cQ, cR, cS int32
	var a1, a2, cT, R, cU, cV, S, cW, cX, cY, a3, a4, E, cZ, c0, r int32
	var a5, c1, c2, c3, T, c4, c5, c6, U, c7, c8, a6, x, ax, c9, da int32
	var db, V, dc, dd, de, p, df, dg, dh, W, di, dj, dk, X, dl, a7 int32
	var ay, dm, Y, y, dn, a8, az, do, dp, dq, Z, dr, ds, dt, aa, du int32
	var dv, a9, z, aA, dw, dx, dy, ab, dz, dA, dB, s, dC, dD, dE, ac int32
	var dF, dG, dH, ad, dI, ba, bb, F, G, A, H, dJ, I, ae, af, ag int32
	var ah, dK, bc, dL, dM, bd, be, aB, bf, bg, dN, dO, dP, dQ, g, h int32
	var i, j, k, l, dR, dS, dT, dU, dV, dW, B, dX, dY, dZ int32
	_ = dO
	C = 0
	bh = m.G1
	if bh == 2 {
		goto h
	}
	n = l0
	o = l1
	q = l2
	aC = C
	aD = C
	ai = C
i:
	bs = m.G1
	if bs == 2 {
		goto j
	}
	f = C
k:
	bz = m.G1
	if bz == 0 {
		goto l
	}
	J = aC
	u = aD
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	aK = C
	ak = J
	e = ai
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	D = ak
q:
	bM = m.G1
	aO = 0
	if base.B2i32(bM == aO)|base.B2i32(f == aO) != 0 {
		goto r
	}
	as = q
s:
	cl = m.G1
	if cl == 0 {
		F = n
		G = o
		A = as
		H = D
		goto b
	}
	d = as
	c = D
t:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	at = n
v:
	cn = m.G1
	if cn == 0 {
		goto w
	}
	L = at
	N = o
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	R = L
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	S = N
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	a3 = R
D:
	a4 = S
	E = a3
E:
	cZ = m.G1
	c0 = m.G1
	if c0 != 0 {
		goto F
	}
	r = base.B2i32(0 <= E)
G:
	if r != 0 {
		goto H
	}
	a5 = 1
I:
	if a5 != 0 {
		goto J
	}
	Y = E
	y = r
K:
	dn = m.G1
	if dn == 0 {
		goto L
	}
	az = Y
M:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 9) != 0 {
		goto N
	}
	Z = az
O:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 10) != 0 {
		goto P
	}
	aa = Z
Q:
	du = m.G1
	if du == 0 {
		goto R
	}
	a9 = aa
S:
	z = a9
	aA = y
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 11) != 0 {
		goto U
	}
	ab = aA
V:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 12) != 0 {
		goto W
	}
	s = z
X:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 13) != 0 {
		goto Y
	}
	ac = ab
Z:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 14) != 0 {
		goto aa
	}
	ad = ac
ab:
	dI = m.G1
	if dI == 0 {
		goto ac
	}
	bb = ad
ad:
	F = s
	G = bb
	A = d
	H = c
b:
	dJ = m.G1
	if dJ == 0 {
		goto ae
	}
	I = F
	ae = G
	af = A
	ag = H
	ah = e
c:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 15) != 0 {
		goto af
	}
ag:
	dM = m.G1
	if dM == 0 {
		goto ah
	}
	bd = I
	be = ae
	aB = af
	bf = ag
	bg = ah
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 16) != 0 {
		goto ai
	}
e:
	dQ = m.G1
	if dQ == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	br = *(*int32)(unsafe.Add(a, uint32(t)+20))
	n = bm
	o = bn
	q = bo
	aC = bp
	aD = br
	ai = bq
	goto i
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = l
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = u
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 24
	m.StepsLeft = b
	return 0
j:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	f = by
	goto k
l:
	bA = m.G0
	aE = bA - 16
	m.G0 = aE
	J = base.B2i32(n <= 0)
	u = aE
	goto m
n:
	if J != 0 {
		I = n
		ae = o
		af = q
		ag = J
		ah = ai
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = 3
	if n != 1 {
		goto aj
	}
	aH = aG
ak:
	bD = m.G0
	aI = 16
	aj = bD - aI
	m.G0 = aj
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aJ
	bE = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	bF = Fn6941(m, bE)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + aI
	aK = base.B2i32(bF != 0)
	ak = aF
	e = aH
	goto o
aj:
	if n != 2 {
		I = n
		ae = o
		af = q
		ag = aF
		ah = aG
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = bC
	goto ak
p:
	if aK != 0 {
		d = q
		c = ak
		goto t
	}
	bH = m.G0
	al = bH - 16
	m.G0 = al
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aL
	bI = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	aM = Fn6958(m, bI)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto al
	}
	aN = 0
am:
	m.G0 = al + 16
	m.StepsLeft = b - 1
	bL = Fn6298(m, aN)
	a = m.M
	b = m.StepsLeft
	D = bL
	goto q
al:
	bJ = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+32)))
	aN = bK
	goto am
r:
	am = 0
	bN = m.G1
	if bN == 2 {
		goto an
	}
	K = q
	an = D
	ao = n
	ap = o
	aq = am
	aP = am
ao:
	bY = m.G1
	if bY == 2 {
		goto ap
	}
	aQ = am
aq:
	b5 = m.G1
	if b5 == 0 {
		goto ar
	}
	ar = aP
as:
	b7 = m.G1
	aR = 0
	if base.B2i32(b7 == aR)|base.B2i32(aQ == aR) != 0 {
		goto at
	}
	aS = K
au:
	ca = m.G1
	if ca == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ck = m.G1
	if ck == 1 {
		g = n
		h = o
		i = q
		j = D
		k = e
		l = 0
		goto a
	}
	as = aT
	goto s
an:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+20))
	K = bS
	an = bT
	ao = bU
	ap = bV
	aq = bW
	aP = bX
	goto ao
aw:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ar
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	aT = 0
	goto f
ap:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aQ = b4
	goto aq
ar:
	m.StepsLeft = b - 1
	b6 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	ar = b6
	goto as
at:
	m.StepsLeft = b - 1
	b8 = Fn2194(m, K, an, ao, ap, aq, ar)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aw
	}
	aS = b8
	goto au
av:
	aT = aS
	goto f
u:
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aU
	at = base.B2i32(e&aU == 0)
	goto v
w:
	if at != 0 {
		co = *(*int32)(unsafe.Add(a, _consts[5]))
		L = co
		N = u + 12
		goto x
	}
	aV = e >> 1
	aW = 0
	aX = base.B2i32(aW < aV)
	a4 = aX
	E = aX - base.B2i32(aV < aW)
	goto E
y:
	cq = m.G1
	if cq == 2 {
		goto ax
	}
	P = e
	au = L
	av = 1
	aw = N
ay:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto az
	}
	aY = 0
aA:
	if base.B2i32(cz == 0)|base.B2i32(aY == 0) != 0 {
		goto aB
	}
	a0 = P
aC:
	cJ = m.G1
	if cJ == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a2 = 1
	cT = m.G1
	if cT == a2 {
		g = L
		h = N
		i = d
		j = c
		k = e
		l = a2
		goto a
	}
	R = a1
	goto z
ax:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	cw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cv
	au = cw
	av = cx
	aw = cy
	goto ay
aE:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aw
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	a1 = 0
	goto g
az:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aY = cG
	goto aA
aB:
	aZ = 1
	m.StepsLeft = b - 1
	cH = Fn7002(m, P, au, av, aw, aZ)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aZ {
		goto aE
	}
	a0 = cH
	goto aC
aD:
	a1 = a0
	goto g
A:
	cV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	S = cV
	goto B
C:
	m.StepsLeft = b - 1
	cX = Fn1615(m, R, e, S)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = R
		h = S
		i = d
		j = c
		k = e
		l = 2
		goto a
	}
	a3 = cX
	goto D
F:
	r = a4
	goto G
H:
	a5 = cZ
	goto I
J:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 3) != 0 {
		goto aF
	}
	T = E
aG:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 4) != 0 {
		goto aH
	}
	U = T
aI:
	c7 = m.G1
	if c7 == 0 {
		goto aJ
	}
	a6 = U
aK:
	x = a6
	ax = r
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 5) != 0 {
		goto aM
	}
	V = ax
aN:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 6) != 0 {
		goto aO
	}
	p = x
aP:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 7) != 0 {
		goto aQ
	}
	W = V
aR:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 8) != 0 {
		goto aS
	}
	X = W
aT:
	dl = m.G1
	if dl == 0 {
		goto aU
	}
	ay = X
aV:
	dm = m.G1
	if dm == 0 {
		F = p
		G = ay
		A = d
		H = c
		goto b
	}
	Y = p
	y = ay
	goto K
aF:
	m.StepsLeft = b - 1
	c2 = Fn293(m, d, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = E
		h = r
		i = d
		j = c
		k = e
		l = 3
		goto a
	}
	T = c2
	goto aG
aH:
	m.StepsLeft = b - 1
	c5 = Fn1615(m, T, d, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = T
		h = r
		i = d
		j = c
		k = e
		l = 4
		goto a
	}
	U = c5
	goto aI
aJ:
	c8 = base.B2i32(U < 0)
	if U < 0 {
		F = c8
		G = r
		A = d
		H = c
		goto b
	}
	a6 = d
	goto aK
aM:
	m.StepsLeft = b - 1
	da = Fn7129(m, x)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = x
		h = ax
		i = d
		j = c
		k = e
		l = 5
		goto a
	}
	V = da
	goto aN
aO:
	m.StepsLeft = b - 1
	dd = Fn279(m, x, e)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = x
		h = V
		i = d
		j = c
		k = e
		l = 6
		goto a
	}
	p = dd
	goto aP
aQ:
	m.StepsLeft = b - 1
	dg = Fn293(m, p, c)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		g = p
		h = V
		i = d
		j = c
		k = e
		l = 7
		goto a
	}
	W = dg
	goto aR
aS:
	m.StepsLeft = b - 1
	dj = Fn1615(m, W, p, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		g = p
		h = W
		i = d
		j = c
		k = e
		l = 8
		goto a
	}
	X = dj
	goto aT
aU:
	a7 = base.B2i32(0 <= X)
	if 0 <= X {
		x = p
		ax = a7
		goto aL
	}
	ay = a7
	goto aV
L:
	a8 = base.B2i32(Y == 0)
	if Y == 0 {
		bd = a8
		be = y
		aB = d
		bf = c
		bg = e
		goto d
	}
	az = a8
	goto M
N:
	m.StepsLeft = b - 1
	dp = Fn293(m, d, c)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		g = az
		h = y
		i = d
		j = c
		k = e
		l = 9
		goto a
	}
	Z = dp
	goto O
P:
	m.StepsLeft = b - 1
	ds = Fn1615(m, Z, d, c)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = Z
		h = y
		i = d
		j = c
		k = e
		l = 10
		goto a
	}
	aa = ds
	goto Q
R:
	dv = base.B2i32(0 < aa)
	if 0 < aa {
		F = dv
		G = y
		A = d
		H = c
		goto b
	}
	a9 = d
	goto S
U:
	m.StepsLeft = b - 1
	dx = Fn7129(m, z)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		g = z
		h = aA
		i = d
		j = c
		k = e
		l = 11
		goto a
	}
	ab = dx
	goto V
W:
	m.StepsLeft = b - 1
	dA = Fn279(m, z, e)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = z
		h = ab
		i = d
		j = c
		k = e
		l = 12
		goto a
	}
	s = dA
	goto X
Y:
	m.StepsLeft = b - 1
	dD = Fn293(m, s, c)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		g = s
		h = ab
		i = d
		j = c
		k = e
		l = 13
		goto a
	}
	ac = dD
	goto Z
aa:
	m.StepsLeft = b - 1
	dG = Fn1615(m, ac, s, c)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		g = s
		h = ac
		i = d
		j = c
		k = e
		l = 14
		goto a
	}
	ad = dG
	goto ab
ac:
	ba = base.B2i32(ad <= 0)
	if ad <= 0 {
		z = s
		aA = ba
		goto T
	}
	bb = ba
	goto ad
ae:
	m.G0 = u + 16
	m.StepsLeft = b
	return A
af:
	bc = 1
	m.StepsLeft = b - 1
	Fn6954(m, I, bc, 2)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bc {
		g = I
		h = ae
		i = af
		j = ag
		k = ah
		l = 15
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	dO = Fn7129(m, aB)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		g = bd
		h = be
		i = aB
		j = bf
		k = bg
		l = 16
		goto a
	}
	goto e
	goto e
}
func Fn469(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a9, ba, bb, bc, bd, t, be, bf, bg, bh, bi, bj, o, ao, ap int32
	var S, aq, G, bk, bl, bm, bn, bo, bp, bq, d, br, bs, T, H, c int32
	var v, bt, ar, as, at, bu, bv, au, av, p, U, bw, aw, bx, by, bz int32
	var I, bA, ax, ay, az, aA, aB, V, aC, bB, W, X, w, e, bC, bD int32
	var bE, x, bF, bG, bH, aD, aE, bI, bJ, y, z, q, bK, aF, bL, bM int32
	var bN, Y, bO, J, bP, l, bQ, aG, bR, bS, A, bT, K, bU, L, bV int32
	var aH, bW, bX, aI, aJ, n, bY, B, bZ, b0, C, b1, aK, b2, b3, b4 int32
	var Z, b5, D, b6, aL, aM, aa, b7, aN, b8, b9, N, ca, aO, cb, cc int32
	var cd, ce, cf, ab, cg, ch, ci, O, ac, aP, cj, ck, cl, cm, cn, co int32
	var cp, aQ, cq, cr, ad, cs, aR, aS, ct, cu, aT, cv, cw, cx, cy, cz int32
	var cA, cB, ae, cC, cD, cE, aU, cF, af, cG, ag, aV, r, cH, cI, E int32
	var cJ, aW, cK, cL, cM, ah, cN, F, cO, aX, P, cP, aY, cQ, cR, ai int32
	var cS, Q, cT, aZ, cU, cV, aj, cW, a0, cX, cY, cZ, c0, c1, ak, c2 int32
	var c3, c4, R, al, a1, c5, c6, c7, c8, c9, da, db, a2, dc, dd, am int32
	var de, a3, a4, df, dg, a5, dh, di, dj, dk, dl, dm, dn, an, do, dp int32
	var dq, a6, dr, a7, a8, ds, f, g, h, i, j, k, dt, du, dv, dw int32
	var dx, dy, u, dz, dA, dB int32
	s = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	o = l0
	ao = s
	ap = s
	S = s
	aq = s
	G = s
f:
	bk = m.G1
	if bk == 2 {
		goto g
	}
	d = s
h:
	br = m.G1
	if br == 0 {
		goto i
	}
	H = ao
	c = ap
	v = aq
j:
	bt = m.G1
	ar = 0
	if base.B2i32(bt == ar)|base.B2i32(d == ar) != 0 {
		goto k
	}
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	p = H
	U = S
n:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	W = p
	X = U
	w = v
	e = G
r:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	x = W
t:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	y = o
	z = x
	q = X
v:
	bK = m.G1
	if z != 0 {
		goto w
	}
	aF = 1
x:
	if aF != 0 {
		goto y
	}
	J = z
z:
	bP = m.G1
	if bP != 0 {
		goto A
	}
	l = w - y
B:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
	A = J
D:
	bT = m.G1
	if bT != 0 {
		goto E
	}
	K = base.B2i32(0 < e)
F:
	bU = m.G1
	if bU == 0 {
		goto G
	}
	L = K
H:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 5) != 0 {
		goto I
	}
	aI = A
J:
	aJ = L
	n = aI
K:
	bY = m.G1
	if bY != 0 {
		goto L
	}
	B = base.B2i32(0 <= l)
M:
	bZ = m.G1
	if bZ == 0 {
		goto N
	}
	C = q
O:
	b1 = m.G1
	if C != 0 {
		goto P
	}
	aK = 1
Q:
	if aK != 0 {
		goto R
	}
	D = C
S:
	b6 = m.G1
	if b6 == 0 {
		goto T
	}
	aa = B
U:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
	N = aa
W:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 8) != 0 {
		goto X
	}
	af = l
Y:
	cG = m.G1
	if cG == 0 {
		a8 = af
		goto Z
	}
	ag = N
	aV = D
	r = af
aa:
	cH = m.G1
	if cH == 0 {
		goto ab
	}
	E = aV
ac:
	cJ = m.G1
	if E != 0 {
		goto ad
	}
	aW = 1
ae:
	if aW != 0 {
		goto af
	}
	F = E
ag:
	cO = m.G1
	if cO == 0 {
		goto ah
	}
	P = ag
ai:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(d == 10) != 0 {
		goto aj
	}
	ai = P
ak:
	cS = m.G1
	if cS == 0 {
		goto al
	}
	Q = ai
am:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 11) != 0 {
		goto an
	}
	aj = Q
ao:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 12) != 0 {
		goto ap
	}
	a7 = r
aq:
	a8 = a7
Z:
	ds = m.G1
	if ds == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o = be
	ao = bj
	ap = bf
	S = bg
	aq = bh
	G = bi
	goto f
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = k
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = j
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
	m.StepsLeft = b
	return 0
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	d = bq
	goto h
i:
	bs = m.G0
	T = bs - 80
	m.G0 = T
	H = T + 72
	c = T
	v = 0
	goto j
k:
	as = 0
	at = 1
	m.StepsLeft = b - 1
	Fn514(m, H, o, as, at)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == at {
		f = o
		g = H
		h = S
		i = v
		j = G
		k = as
		goto a
	}
	goto l
m:
	au = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = av
	p = au
	U = av
	goto n
o:
	m.StepsLeft = b - 1
	Fn521(m, p)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bx = m.G1
	if bx == aw {
		f = o
		g = p
		h = U
		i = v
		j = G
		k = aw
		goto a
	}
	goto p
q:
	bz = int32(*(*int16)(unsafe.Add(a, uint32(p)+12)))
	I = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if I == 0 {
		V = v
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = bA * 9
	if 99999999 < uint32(I) {
		V = ax
		goto b
	}
	ay = 100000000
	az = ax
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = az - 1
	aB = base.I32_div_u_s(ay, int32(10))
	if uint32(I) < uint32(aB) {
		ay = aB
		az = aA
		goto as
	}
	V = aA
b:
	aC = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	bB = *(*int32)(unsafe.Add(a, uint32(aC)))
	W = bB
	X = I
	w = V
	e = bz
	goto r
s:
	m.StepsLeft = b - 1
	bD = Fn470(m, o)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		f = o
		g = W
		h = X
		i = w
		j = e
		k = 2
		goto a
	}
	x = bD
	goto t
u:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if bG&32 != 0 {
		goto at
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aD = bH
au:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	y = bI
	z = bJ
	q = aE
	goto v
at:
	aD = x + 12
	goto au
w:
	aF = bK
	goto x
y:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 3) != 0 {
		goto av
	}
	Y = z
aw:
	bO = m.G1
	if bO == 0 {
		goto ax
	}
ay:
	J = Y
	goto z
av:
	m.StepsLeft = b - 1
	bM = Fn6292(m, 16841346, 4)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		f = y
		g = z
		h = q
		i = w
		j = e
		k = 3
		goto a
	}
	Y = bM
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[6])) = Y
	goto ay
A:
	l = w
	goto B
C:
	aG = 0
	m.StepsLeft = b - 1
	bR = Fn6978(m, q, J, aG, aG)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = y
		g = J
		h = q
		i = l
		j = e
		k = 4
		goto a
	}
	A = bR
	goto D
E:
	K = y
	goto F
G:
	if K != 0 {
		aJ = K
		n = A
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = -1
	L = c + 48
	goto H
I:
	aH = 1
	m.StepsLeft = b - 1
	bW = Fn6978(m, A, 42, aH, L)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aH {
		f = L
		g = A
		h = q
		i = l
		j = e
		k = 5
		goto a
	}
	aI = bW
	goto J
L:
	B = aJ
	goto M
N:
	if B != 0 {
		ag = B
		aV = q
		r = l
		goto aa
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[7]))
	C = b0
	goto O
P:
	aK = b1
	goto Q
R:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 6) != 0 {
		goto az
	}
	Z = C
aA:
	b5 = m.G1
	if b5 == 0 {
		goto aB
	}
aC:
	D = Z
	goto S
az:
	m.StepsLeft = b - 1
	b3 = Fn6292(m, 16928996, 2)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		f = B
		g = n
		h = C
		i = l
		j = e
		k = 6
		goto a
	}
	Z = b3
	goto aA
aB:
	*(*int32)(unsafe.Add(a, _consts[7])) = Z
	goto aC
T:
	aL = 1
	aM = aL - l<<(uint(aL)%32)
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	aa = aM
	goto U
V:
	aN = 1
	m.StepsLeft = b - 1
	b8 = Fn6978(m, 21, D, aN, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aN {
		f = aa
		g = n
		h = D
		i = l
		j = e
		k = 7
		goto a
	}
	N = b8
	goto W
X:
	aO = 0
	cb = m.G1
	if cb == 2 {
		goto aD
	}
	O = n
	ac = N
	aP = aO
aE:
	cj = m.G1
	if cj == 2 {
		goto aF
	}
	aQ = aO
aG:
	cq = m.G1
	if cq == 0 {
		goto aH
	}
	ad = aP
aI:
	cs = m.G1
	aR = 0
	if base.B2i32(cs == aR)|base.B2i32(aQ == aR) != 0 {
		goto aJ
	}
	aT = O
aK:
	cv = m.G1
	if cv == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cF = m.G1
	if cF == 1 {
		f = N
		g = n
		h = D
		i = l
		j = e
		k = 8
		goto a
	}
	af = aU
	goto Y
aD:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	O = cg
	ac = ch
	aP = ci
	goto aE
aM:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = O
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	aU = 0
	goto c
aF:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aQ = cp
	goto aG
aH:
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = cr
	goto aI
aJ:
	aS = 1
	m.StepsLeft = b - 1
	ct = Fn5247(m, ad, O, ac, aS)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aS {
		goto aM
	}
	aT = ct
	goto aK
aL:
	aU = aT
	goto c
ab:
	cI = *(*int32)(unsafe.Add(a, _consts[8]))
	E = cI
	goto ac
ad:
	aW = cJ
	goto ae
af:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 9) != 0 {
		goto aN
	}
	ah = E
aO:
	cN = m.G1
	if cN == 0 {
		goto aP
	}
aQ:
	F = ah
	goto ag
aN:
	m.StepsLeft = b - 1
	cL = Fn6292(m, 16928996, 2)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		f = ag
		g = n
		h = E
		i = r
		j = e
		k = 9
		goto a
	}
	ah = cL
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[8])) = ah
	goto aQ
ah:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r<<(uint(aX)%32) | aX
	P = c + 32
	goto ai
aj:
	aY = 1
	m.StepsLeft = b - 1
	cQ = Fn6978(m, 21, F, aY, P)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == aY {
		f = P
		g = n
		h = F
		i = r
		j = e
		k = 10
		goto a
	}
	ai = cQ
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	Q = c + 16
	goto am
an:
	aZ = 1
	m.StepsLeft = b - 1
	cU = Fn6978(m, n, 42, aZ, Q)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aZ {
		f = Q
		g = n
		h = F
		i = r
		j = e
		k = 11
		goto a
	}
	aj = cU
	goto ao
ap:
	a0 = 0
	cX = m.G1
	if cX == 2 {
		goto aR
	}
	R = aj
	al = 3
	a1 = a0
aS:
	c5 = m.G1
	if c5 == 2 {
		goto aT
	}
	a2 = a0
aU:
	dc = m.G1
	if dc == 0 {
		goto aV
	}
	am = a1
aW:
	de = m.G1
	a3 = 0
	if base.B2i32(de == a3)|base.B2i32(a2 == a3) != 0 {
		goto aX
	}
	a5 = R
aY:
	dh = m.G1
	if dh == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dr = m.G1
	if dr == 1 {
		f = aj
		g = n
		h = F
		i = r
		j = e
		k = 12
		goto a
	}
	a7 = a6
	goto aq
aR:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	R = c2
	al = c3
	a1 = c4
	goto aS
a0:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(an))) = R
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	a6 = 0
	goto d
aT:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a2 = db
	goto aU
aV:
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	am = dd
	goto aW
aX:
	a4 = 1
	m.StepsLeft = b - 1
	df = Fn5247(m, am, R, al, a4)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == a4 {
		goto a0
	}
	a5 = df
	goto aY
aZ:
	a6 = a5
	goto d
ar:
	m.G0 = c + 80
	m.StepsLeft = b
	return a8
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b0 = Fn4254(m, Y)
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
	Fn514(m, Z, h, 0, aA)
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
	cs = *(*int32)(unsafe.Add(a, _consts[9]))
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
	cu = Fn2825(m, ab, B, 17175504)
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
	if ac == 17175504 {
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
	Fn2371(m, Q, 17175504)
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
	Fn6784(m, f)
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
	Fn2372(m, f, 16837940)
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
	if am == 17175504 {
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
	Fn2371(m, o, 17175504)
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
	de = Fn522(m, c, aw, g)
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
	dj = Fn511(m, d)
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
	dn = Fn468(m, V)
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
	Fn6954(m, z, 0, bz)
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
	Fn2372(m, av, 16837940)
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
func Fn727(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cn, co, cp, cq, cr, A, cs, ct, cu, cv, cw, cx, d, e, a7 int32
	var a8, L, N, cy, cz, cA, cB, cC, cD, cE, h, cF, cG, aw, ac, l int32
	var cH, a9, ba, cI, bb, bc, ax, ad, ae, cJ, af, ay, az, cK, bd, cL int32
	var cM, be, cN, bf, cO, bg, f, x, n, cP, cQ, cR, B, cS, bh, cT int32
	var cU, cV, cW, cX, aA, cY, cZ, c0, C, aB, aC, c1, c2, c3, c4, c5 int32
	var c6, c7, aD, c8, c9, da, bi, bj, aE, bk, bl, aF, db, bm, dc, dd int32
	var aG, de, df, aH, dg, dh, bn, di, bo, dj, bp, bq, dk, dl, dm, dn int32
	var do, dp, aI, dq, dr, ds, br, bs, dt, O, du, dv, ag, dw, ah, dx int32
	var dy, dz, dA, dB, aJ, dC, dD, dE, P, bt, bu, dF, dG, dH, dI, dJ int32
	var dK, dL, Q, dM, dN, bv, bw, y, bx, R, dO, dP, dQ, by, dR, dS int32
	var aK, dT, ai, dU, S, dV, dW, bz, dX, aj, dY, bA, dZ, ak, d0, d1 int32
	var d2, aL, d3, aM, d4, d5, d6, al, am, an, d7, d8, d9, ea, eb, ec int32
	var aN, ed, ee, ef, bB, eg, bC, aO, z, c, eh, g, ei, ej, ek, el int32
	var em, en, eo, ep, aP, eq, er, bD, bE, es, ao, et, ap, eu, bF, aq int32
	var ev, aQ, D, bG, bH, bI, bJ, aR, bK, bL, bM, aS, bN, bO, ew, T int32
	var aT, aU, i, bP, j, ex, bQ, ey, aV, bR, bS, o, bT, p, U, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, ez, b3, b4, E, F, k, aW, eA int32
	var aX, ar, aY, eB, b5, b6, eC, eD, eE, eF, eG, eH, eI, b7, eJ, eK int32
	var eL, eM, eN, eO, eP, b8, eQ, eR, G, aZ, eS, b9, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, ca, e1, e2, e3, e4, e5, e6, e7, e8, cb, e9, fa int32
	var fb, fc, fd, fe, ff, cc, fg, fh, fi, fj, fk, fl, fm, cd, fn, fo int32
	var H, a0, fp, ce, fq, fr, fs, ft, fu, fv, fw, fx, cf, fy, fz, fA int32
	var fB, fC, cg, fD, fE, ch, fF, fG, fH, fI, fJ, ci, fK, as, fL, at int32
	var fM, fN, fO, au, fP, V, W, X, Y, fQ, fR, fS, I, Z, aa, ab int32
	var fT, fU, fV, a1, a2, a3, a4, fW, fX, av, fY, fZ, f0, cj, ck, a5 int32
	var cl, cm, f1, f2, f3, a6, f4, f5, f6, q, r, s, t, u, v, f7 int32
	var f8, f9, ga, gb, gc, J, gd, ge, gf int32
	var K int64
	_, _, _, _ = ex, ey, eT, fq
	w = 0
	cn = m.G1
	if cn == 2 {
		goto u
	}
	d = l0
	e = l1
	a7 = w
	a8 = w
	L = w
	N = w
v:
	cy = m.G1
	if cy == 2 {
		goto w
	}
	h = w
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	ac = a7
	l = a8
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	ax = ac
	ad = L
	ae = N
B:
	cJ = m.G1
	if cJ == 0 {
		goto C
	}
	az = ax
D:
	cK = m.G1
	bd = 0
	if base.B2i32(cK == bd)|base.B2i32(h == bd) != 0 {
		goto E
	}
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
	be = az
H:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	f = be
	x = ad
	n = ae
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	B = x
L:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 1) != 0 {
		goto M
	}
	O = e
N:
	du = m.G1
	if du == 0 {
		goto O
	}
	ag = O
P:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
	bC = n
R:
	aO = ag
	z = B
	c = bC
j:
	eh = m.G1
	if eh != 0 {
		goto S
	}
	g = l + 4
T:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	as = g
V:
	fL = m.G1
	if fL == 0 {
		goto W
	}
	at = as
X:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(h == 4) != 0 {
		goto Y
	}
	au = at
Z:
	fP = m.G1
	if fP == 0 {
		goto aa
	}
	V = au
	W = f
	X = z
	Y = c
g:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
ac:
	fS = m.G1
	if fS == 0 {
		goto ad
	}
	I = V
	Z = W
	aa = X
	ab = Y
h:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(h == 6) != 0 {
		goto ae
	}
af:
	fV = m.G1
	if fV == 0 {
		goto ag
	}
	a1 = I
	a2 = Z
	a3 = aa
	a4 = ab
ah:
	fW = m.G1
	if fW == 0 {
		goto ai
	}
	av = d
aj:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 7) != 0 {
		goto ak
	}
al:
	f0 = m.G1
	if f0 == 0 {
		goto am
	}
	cj = av
	ck = a1
	a5 = a2
	cl = a3
	cm = a4
an:
	f1 = m.G1
	if f1 == 0 {
		goto ao
	}
	a6 = cj
ap:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(h == 8) != 0 {
		goto aq
	}
ar:
	f6 = m.G1
	if f6 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 24
	cr = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	ct = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = cs
	e = cx
	a7 = ct
	a8 = cu
	L = cv
	N = cw
	goto v
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = v
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = u
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 24
	m.StepsLeft = b
	return 0
w:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	h = cE
	goto x
y:
	cG = m.G0
	aw = cG + -64
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+60)) = e
	ac = base.B2i32(d == 0)
	l = aw
	goto z
A:
	if ac != 0 {
		V = e
		W = ac
		X = L
		Y = N
		goto g
	}
	a9 = d & 3
	if a9 != 0 {
		V = e
		W = a9
		X = L
		Y = N
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	cI = base.B2i32(ba&31 != 12)
	if ba&31 != 12 {
		V = e
		W = cI
		X = L
		Y = N
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = bb & -2
	ax = bc
	ad = bc
	ae = bb
	goto B
C:
	af = ax
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 17181016 {
		be = af
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(af)+52))
	if ay != 0 {
		af = ay
		goto at
	}
	az = ay
	goto D
E:
	m.StepsLeft = b - 1
	Fn2371(m, ad, 17181016)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		q = d
		r = e
		s = az
		t = ad
		u = ae
		v = 0
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bf = d + 20
	if ae&1 == 0 {
		goto au
	}
	bg = bf
av:
	f = bg
	x = base.B2i32(e == 2)
	n = 0
	goto J
au:
	cO = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = cO
	goto av
K:
	if x != 0 {
		aO = e
		z = x
		c = n
		goto j
	}
	if e == 0 {
		I = e
		Z = f
		aa = x
		ab = n
		goto h
	}
	if e&3 != 0 {
		I = e
		Z = f
		aa = x
		ab = n
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if cQ&31 != 5 {
		I = e
		Z = f
		aa = x
		ab = n
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, _consts[10]))
	B = cR
	goto L
M:
	bh = 0
	cT = m.G1
	if cT == 2 {
		goto aw
	}
	C = e
	aB = B
	aC = bh
ax:
	c1 = m.G1
	if c1 == 2 {
		goto ay
	}
	aD = bh
az:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto aA
	}
	da = *(*int32)(unsafe.Add(a, uint32(C)))
	bi = 127
	bj = int32(uint32(da)>>22) & bi
	aE = bj
	bk = base.B2i32(bj != bi)
aB:
	if bk != 0 {
		goto aC
	}
	bl = 1
aD:
	aF = 0
	db = m.G1
	if base.B2i32(db == aF)|base.B2i32(aD == aF) != 0 {
		goto aE
	}
	bm = aF
aF:
	if bm != 0 {
		goto aG
	}
	aG = aE
aH:
	de = m.G1
	if de == 0 {
		goto aI
	}
	aH = aG
aJ:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(aD == 1) != 0 {
		goto aK
	}
	bo = C
aL:
	dj = m.G1
	if dj == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bs = 1
	dt = m.G1
	if dt == bs {
		q = d
		r = e
		s = f
		t = B
		u = n
		v = bs
		goto a
	}
	O = br
	goto N
aw:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aA)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	C = cY
	aB = c0
	aC = cZ
	goto ax
l:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bq
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = C
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bp
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	br = 0
	goto k
ay:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aD = c7
	goto az
aA:
	aE = aC
	bk = aC
	goto aB
aC:
	bl = c8
	goto aD
aE:
	bm = bl
	goto aF
aG:
	m.StepsLeft = b - 1
	dc = Fn1919(m, C)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bp = aE
		bq = 0
		goto l
	}
	aG = dc
	goto aH
aI:
	m.StepsLeft = b - 1
	df = Fn1926(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = df
	goto aJ
aK:
	m.StepsLeft = b - 1
	dh = Fn5910(m, C, aH, aB, 0, 2)
	a = m.M
	b = m.StepsLeft
	bn = 1
	di = m.G1
	if di == bn {
		bp = aH
		bq = bn
		goto l
	}
	bo = dh
	goto aL
aM:
	br = bo
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = O
	dv = base.B2i32(O == 2)
	if O == 2 {
		aO = dv
		z = B
		c = n
		goto j
	}
	ag = l + 60
	goto P
Q:
	ah = 0
	dx = m.G1
	if dx == 2 {
		goto aN
	}
	P = ag
	bt = ah
	bu = ah
aO:
	dF = m.G1
	if dF == 2 {
		goto aP
	}
	Q = ah
aQ:
	dM = m.G1
	if dM == 0 {
		goto aR
	}
	y = bt
	bx = ah
	R = bu
aS:
	dO = m.G1
	if dO == 0 {
		goto aT
	}
aU:
	dQ = m.G1
	by = 0
	if base.B2i32(dQ == by)|base.B2i32(Q == by) != 0 {
		goto aV
	}
	aK = y
aW:
	dT = m.G1
	if dT == 0 {
		goto aX
	}
aY:
	ai = aK
aZ:
	dU = m.G1
	if dU != 0 {
		goto a0
	}
	S = R + 12
a1:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(Q == 1) != 0 {
		goto a2
	}
	aj = ai
a3:
	dY = m.G1
	if dY == 0 {
		goto a4
	}
	ak = aj
a5:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(Q == 2) != 0 {
		goto a6
	}
a7:
	d2 = m.G1
	if d2 == 0 {
		goto a8
	}
	aL = ak
a9:
	d3 = m.G1
	if d3 == 0 {
		goto ba
	}
	aM = aL
bb:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(Q == 3) != 0 {
		goto bc
	}
bd:
	d6 = m.G1
	if d6 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eg = m.G1
	if eg == 1 {
		q = d
		r = ag
		s = f
		t = B
		u = n
		v = 2
		goto a
	}
	bC = bB
	goto R
aN:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dD = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	P = dC
	bt = dD
	bu = dE
	goto aO
d:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = an
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = al
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = R
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
	bB = 0
	goto m
aP:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	Q = dL
	goto aQ
aR:
	dN = m.G0
	bv = dN - 16
	m.G0 = bv
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	y = bw
	bx = base.B2i32(bw == 0)
	R = bv
	goto aS
aT:
	if bx != 0 {
		goto n
	}
	if y&3 != 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if dP&31 == 5 {
		ai = y
		goto aZ
	}
n:
	goto aU
aV:
	m.StepsLeft = b - 1
	dR = Fn4447(m, y, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		al = P
		am = y
		an = 0
		goto d
	}
	aK = dR
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(P))) = aK
	goto aY
a0:
	S = P
	goto a1
a2:
	m.StepsLeft = b - 1
	dW = Fn5968(m, ai, S)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dX = m.G1
	if dX == bz {
		al = S
		am = ai
		an = bz
		goto d
	}
	aj = dW
	goto a3
a4:
	if aj != 0 {
		aL = aj
		goto a9
	}
	bA = *(*int32)(unsafe.Add(a, _consts[11]))
	dZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if dZ != 0 {
		aM = bA
		goto bb
	}
	ak = bA
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn2345(m, ak, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		al = S
		am = ak
		an = 2
		goto d
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.G0 = R + 16
	bB = aL
	goto m
bc:
	m.StepsLeft = b - 1
	Fn2345(m, aM, 16821241, 0)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		al = S
		am = aM
		an = 3
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	g = aO
	goto T
U:
	ej = m.G1
	if ej == 2 {
		goto bf
	}
	aP = w
bg:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto bh
	}
	bD = g
bi:
	bE = 0
	if eq|base.B2i32(bD == bE) == bE {
		goto bj
	}
	eB = m.G1
	b5 = 0
	if base.B2i32(eB == b5)|base.B2i32(aP == b5) != 0 {
		goto bk
	}
bl:
	e7 = m.G1
	if e7 == 0 {
		goto bm
	}
bn:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aP == 1) != 0 {
		goto bo
	}
bp:
	fE = m.G1
	if fE == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fK = m.G1
	if fK == 1 {
		q = d
		r = g
		s = f
		t = z
		u = c
		v = 3
		goto a
	}
	as = ci
	goto V
p:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ch
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	ci = 0
	goto o
bf:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aP = ep
	goto bg
bh:
	bD = 1
	goto bi
bj:
	if c == 0 {
		goto bn
	}
	if c&3 == 0 {
		D = c
		goto e
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if es == 0 {
		goto br
	}
	ao = c + 1
	if ao&3 == 0 {
		D = ao
		goto e
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if et == 0 {
		T = ao
		goto f
	}
	ap = c + 2
	if ap&3 == 0 {
		D = ap
		goto e
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if eu == 0 {
		T = ap
		goto f
	}
	bF = 3
	aq = c + bF
	if aq&bF == 0 {
		D = aq
		goto e
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ev == 0 {
		T = aq
		goto f
	}
	aQ = c + 4
	if aQ&3 != 0 {
		T = aQ
		goto f
	}
	D = aQ
e:
	bG = D - 5
	bH = D - 4
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 4
	bJ = bG + bI
	aR = bH + bI
	bK = *(*int32)(unsafe.Add(a, uint32(aR)))
	bL = -2139062144
	if (16843008-bK|bK)&bL == bL {
		bG = bJ
		bH = aR
		goto bs
	}
	bM = bJ
	aS = aR
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 1
	bO = bM + bN
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if ew != 0 {
		bM = bO
		aS = aS + bN
		goto bt
	}
	T = bO
f:
	aT = T - c
bu:
	if aT != 0 {
		goto bv
	}
bw:
	k = 1
b:
	aW = k
q:
	if aW == 0 {
		aY = w
		goto r
	}
	m.StepsLeft = b - 1
	eA = Fn8202(m, c)
	a = m.M
	b = m.StepsLeft
	aX = eA + 1
	m.StepsLeft = b - 1
	ar = Fn8209(m, aX)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto s
	}
	if aX == 0 {
		goto s
	}
	base.MemoryCopy(m, ar, c, aX)
s:
	if ar == 0 {
		aY = w
		goto r
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = 5
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ar
	aY = 1
r:
	ci = aY
	goto o
br:
	aT = 0
	goto bu
bv:
	aU = c + aT
	i = c
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if bP < 0 {
		goto by
	}
	bU = i + 1
	if uint32(bU) <= uint32(aU) {
		F = bU
		goto c
	}
	aW = 0
	goto q
c:
	if uint32(F) < uint32(aU) {
		i = F
		goto bx
	}
	goto bw
bz:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bV&192 != 128 {
		k = p
		goto b
	}
	bW = bT << 6
	if o == 2 {
		E = bW
		goto i
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if bX&192 != 128 {
		k = p
		goto b
	}
	bY = (bV&63 | bW) << 6
	if o == 3 {
		E = bY
		goto i
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if bZ&192 != 128 {
		k = p
		goto b
	}
	b0 = (bX&63 | bY) << 6
	if o == 4 {
		E = b0
		goto i
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if b1&192 != 128 {
		k = p
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if b2&192 != 128 {
		k = p
		goto b
	}
	ez = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	if -65 < ez {
		k = p
		goto b
	}
	b3 = 63
	b4 = 6
	E = (b2&b3 | (b1<<(uint(b4)%32)&4032 | (bZ&b3|b0)<<12)) << (uint(b4) % 32)
i:
	if o != 2 {
		goto t
	}
	if uint32(E) <= 127 {
		goto t
	}
	F = U
	goto c
by:
	j = bP & 255
	if j&224 != 192 {
		goto bA
	}
	o = 2
	bT = j & 31
bB:
	p = 0
	U = i + o
	if uint32(aU) < uint32(U) {
		k = p
		goto b
	}
	if 2 <= uint32(o) {
		goto bz
	}
	F = U
	goto c
bA:
	ex = base.B2i32(j&248 == 240)
	if j&248 == 240 {
		goto bC
	}
	bQ = 0
bD:
	ey = base.B2i32(j&240 == 224)
	if j&240 == 224 {
		goto bE
	}
	aV = bQ
bF:
	if j&240 == 224 {
		goto bG
	}
	if j&248 == 240 {
		goto bH
	}
	bR = 0
bI:
	bS = bR
bJ:
	if aV != 0 {
		o = aV
		bT = bS
		goto bB
	}
	aW = 0
	goto q
bC:
	bQ = 4
	goto bD
bE:
	aV = 3
	goto bF
bG:
	bS = j & 15
	goto bJ
bH:
	bR = j & 7
	goto bI
t:
	if o != 3 {
		goto bK
	}
	if !(uint32(E) <= 2047) {
		F = U
		goto c
	}
bK:
	if o != 4 {
		k = p
		goto b
	}
	if uint32(E) < 65536 {
		k = p
		goto b
	}
	F = U
	goto c
bk:
	b6 = 0
	eC = m.G1
	if eC == 2 {
		goto bL
	}
	b7 = b6
bM:
	eJ = m.G1
	if eJ == 2 {
		goto bN
	}
	b8 = b6
bO:
	eQ = m.G1
	if eQ == 0 {
		goto bP
	}
	aZ = b7
bQ:
	eS = m.G1
	b9 = 0
	if base.B2i32(eS == b9)|base.B2i32(b8 == b9) != 0 {
		goto bR
	}
bS:
	eV = m.G1
	if eV == 0 {
		goto bT
	}
bU:
	e6 = m.G1
	if e6 == 1 {
		ch = 0
		goto p
	}
	goto bl
bL:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	b7 = eI
	goto bM
bV:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + ca
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aZ
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + ca
	goto bU
bN:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	b8 = eP
	goto bO
bP:
	eR = m.G0
	G = eR - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 802
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 16849495
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 16886452
	*(*int32)(unsafe.Add(a, uint32(G))) = 16787752
	aZ = G
	goto bQ
bR:
	m.StepsLeft = b - 1
	eT = Fn8169(m, 18622928, 16974679, aZ)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bV
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	cb = 0
	e9 = m.G1
	if e9 == 2 {
		goto bW
	}
	cc = cb
bX:
	fg = m.G1
	if fg == 2 {
		goto bY
	}
	cd = cb
bZ:
	fn = m.G1
	if fn == 0 {
		goto b0
	}
	a0 = cc
b1:
	fp = m.G1
	ce = 0
	if base.B2i32(fp == ce)|base.B2i32(cd == ce) != 0 {
		goto b2
	}
b3:
	fs = m.G1
	if fs == 0 {
		goto b4
	}
b5:
	cg = 1
	fD = m.G1
	if fD == cg {
		ch = cg
		goto p
	}
	goto bp
bW:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	cc = ff
	goto bX
b6:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + cf
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = a0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + cf
	goto b5
bY:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cd = fm
	goto bZ
b0:
	fo = m.G0
	H = fo - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 803
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 16849495
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 16886452
	*(*int32)(unsafe.Add(a, uint32(H))) = 16815761
	a0 = H
	goto b1
b2:
	m.StepsLeft = b - 1
	fq = Fn8169(m, 18622928, 16974679, a0)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto b6
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if as == 0 {
		a1 = as
		a2 = f
		a3 = z
		a4 = c
		goto ah
	}
	at = l + 4
	goto X
Y:
	m.StepsLeft = b - 1
	fN = Fn581(m, f, at)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		q = d
		r = at
		s = f
		t = z
		u = c
		v = 4
		goto a
	}
	au = fN
	goto Z
aa:
	if au == 0 {
		cj = d
		ck = au
		a5 = f
		cl = z
		cm = c
		goto an
	}
	m.G0 = l - -64
	m.StepsLeft = b
	return d
ab:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16816245)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		q = d
		r = V
		s = W
		t = X
		u = Y
		v = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn2348(m, I, 5)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		q = d
		r = I
		s = Z
		t = aa
		u = ab
		v = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fX = *(*int32)(unsafe.Add(a, _consts[12]))
	av = fX
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16787534, 0)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		q = av
		r = a1
		s = a2
		t = a3
		u = a4
		v = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	f2 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = f2
	f3 = *(*int32)(unsafe.Add(a, _consts[12]))
	a6 = f3
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2345(m, a6, 16810140, l)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		q = a6
		r = ck
		s = a5
		t = cl
		u = cm
		v = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn991(m *base.Module, l0 int32, l1 int32) int32 {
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
					cb = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[13])))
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
				a4 = 17276336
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
			ch = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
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
		a8 = 17276336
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
func Fn1248(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if aG == C {
		goto b
	}
	j = C
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	D = aI + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if f == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[19]))))
	o = N << 2
	O = l1 + o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1030)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1028)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	r = int32(int64(aO) | int64(P<<(uint(q)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(r)
	if 16-p < q {
		goto e
	}
	g = r
	b = p + q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = b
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
	ah = int32(uint32(ag)>>7) + 17884704
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	v = ai << 2
	aj = l2 + v
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	x = int32(int64(af) | int64(ak<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(x)
	if 16-w < h {
		goto k
	}
	y = x
	c = h + w
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = c
	if uint32(ai) < 4 {
		ax = c
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	z = ag - aZ
	A = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	if 16-A < c {
		goto n
	}
	a4 = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(a4)
	e = c + A
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = e
	ax = e
m:
	ay = j + 3
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if uint32(ay) < uint32(a5) {
		j = ay
		goto c
	}
	i = ax
o:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	aA = int32(int64(a6) | int64(az<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(aA)
	if 16-B < i {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = i + B
	m.StepsLeft = d
	return
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	i = aH
	goto o
d:
	E = l1 + k<<2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	G = int32(int64(aJ) | int64(F<<(uint(n)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(G)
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
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(J+aL))) = uint8(aM)
	K = 16
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	aN = int32(uint32(F) >> (uint(K-L) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(aN)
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(S+aQ))) = uint8(aR)
	T = 16
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	V = int32(uint32(P) >> (uint(T-U) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(V)
	g = V
	b = p + U - T
	goto f
g:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	s = k - aS
	t = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	if 16-t < b {
		goto q
	}
	ad = int32(int64(g) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(ad)
	ae = ad
	u = b + t
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = u
	h = u
	af = ae
	goto h
q:
	W = int32(int64(g) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + Y
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(X+aT))) = uint8(W)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z + Y
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+aU))) = uint8(aV)
	aa = 16
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	ac = int32(uint32(s&65535) >> (uint(aa-ab) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(ac)
	ae = ac
	u = ab + t - aa
	goto r
i:
	ah = f + 17884447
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
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(an+aX))) = uint8(aY)
	ao = 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	aq = int32(uint32(ak) >> (uint(ao-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(aq)
	y = aq
	c = ap + w - ao
	goto l
n:
	ar = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + at
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(as+a0))) = uint8(ar)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + at
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(au+a1))) = uint8(a2)
	av = 16
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	a3 = int32(uint32(z&65535) >> (uint(av-aw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(a3)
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
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(aD+a8))) = uint8(a9)
	aE = 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	ba = int32(uint32(az) >> (uint(aE-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = aF + B - aE
	m.StepsLeft = d
	return
}
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, do, dp, dq, dr, ds, K, dt, du, dv, dw, dx, dy, z, F, ar int32
	var bz, bA, bB, dz, dA, dB, dC, dD, dE, dF, j, dG, bC, bD, aT, U int32
	var V, dH, bE, as, dI, dJ, dK, dL, dM, aU, dN, dO, dP, u, W, bF int32
	var dQ, dR, dS, dT, dU, dV, dW, X, dX, L, dY, dZ, bG, bH, bI, N int32
	var O, d0, aV, bJ, d1, bK, d2, d3, d4, bL, d5, Y, bM, Z, aa, d6 int32
	var bN, d7, d8, bO, aW, aX, d9, ea, at, eb, ec, ed, bP, bQ, bR, ee int32
	var ef, aY, eg, eh, ei, au, av, aw, ax, ej, ek, el, em, en, eo, aZ int32
	var ep, eq, er, bS, es, c, et, ay, eu, ev, a0, a1, bT, bU, ab, l int32
	var g, a2, ew, ex, ey, bV, ez, bW, h, eA, eB, ac, eC, eD, bX, bY int32
	var eE, bZ, eF, az, eG, eH, eI, eJ, eK, a3, eL, eM, eN, aA, a4, b0 int32
	var eO, eP, eQ, eR, eS, eT, eU, b1, eV, eW, a5, eX, b2, b3, eY, eZ int32
	var b4, e0, e1, e2, e3, e4, e5, e6, a6, e7, e8, e9, b5, fa, a7, fb int32
	var a8, ad, fc, fd, fe, b6, ff, ae, aB, aC, aD, fg, b7, fh, fi, b8 int32
	var a9, ba, aE, fj, fk, aF, fl, fm, fn, af, ag, P, ah, fo, fp, fq int32
	var bb, Q, k, A, fr, fs, b9, bc, ca, cb, cc, ft, bd, cd, ce, cf int32
	var cg, be, fu, fv, fw, bf, ch, aG, fx, aH, fy, fz, aI, ai, fA, ci int32
	var fB, fC, fD, fE, aj, cj, fF, fG, fH, ck, cl, fI, fJ, aJ, fK, fL int32
	var fM, bg, bh, fN, fO, fP, ak, fQ, aK, bi, cm, fR, fS, fT, cn, n int32
	var G, x, aL, fU, fV, bj, co, cp, cq, fW, bk, fX, bl, cr, cs, fY int32
	var fZ, bm, ct, cu, cv, f0, f1, cw, R, H, S, bn, cx, cy, I, cz int32
	var cA, cB, cC, cD, f2, aM, al, i, f3, am, f4, an, f5, ao, ap, f6 int32
	var cE, f7, aN, f8, f9, ga, gb, cF, gc, aO, gd, ge, gf, gg, cG, gh int32
	var aP, gi, gj, gk, gl, cH, gm, aQ, gn, gp, gq, gr, cI, cJ, cK, cL int32
	var J, cM, cN, cO, cP, gs, gt, gu, gv, gw, cQ, d, e, f, gx, cR int32
	var gy, cS, gz, cT, gA, cU, gB, cV, gC, cW, gD, cX, gE, cY, gF, cZ int32
	var gG, c0, gH, c1, gI, c2, gJ, c3, gK, c4, gL, c5, gM, c6, gN, c7 int32
	var gO, c8, gP, c9, gQ, bo, bp, aR, bq, v, da, gR, B, y, gS, w int32
	var db, gT, gU, dc, gV, gW, dd, gX, gY, de, gZ, g0, df, g1, g2, dg int32
	var g3, g4, dh, di, g5, g6, dj, dk, br, aS, C, D, g7, g8, bs, g9 int32
	var dl, ha, bt, hb, hc, bu, hd, he, bv, hf, hg, bw, hh, hi, bx, hj int32
	var hk, E, dm, dn, by, hl, o, p, q, r, s, t, hm, hn, ho, hp int32
	var hq, hr, T, hs, ht, hu int32
	aq = 0
	do = m.G1
	if do == 2 {
		goto p
	}
	z = l0
	F = l1
	ar = l2
	bz = aq
	bA = aq
	bB = aq
q:
	dz = m.G1
	if dz == 2 {
		goto r
	}
	j = aq
s:
	dG = m.G1
	if dG == 0 {
		goto t
	}
	aT = bz
	U = bA
	V = bB
u:
	dH = m.G1
	bE = 0
	if base.B2i32(dH == bE)|base.B2i32(j == bE) != 0 {
		goto v
	}
	c = ar
w:
	et = m.G1
	if et != 0 {
		goto x
	}
	ay = base.B2i32(z <= 0)
y:
	eu = m.G1
	if eu == 0 {
		goto z
	}
	ab = z
	l = F
	g = ay
	a2 = U
A:
	ew = m.G1
	if ew|l == 0 {
		h = ab >> 1
		goto B
	}
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	bW = a2
D:
	h = bW
B:
	eA = m.G1
	if eA == 0 {
		goto E
	}
	ac = ab
F:
	eC = m.G1
	if eC == 0 {
		goto G
	}
H:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(j == 2) != 0 {
		goto I
	}
	a7 = g
J:
	fb = m.G1
	if fb == 0 {
		by = a7
		goto g
	}
	a8 = ac
	ad = a7
K:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
	b6 = a8
M:
	ff = m.G1
	if ff == 0 {
		by = ad
		goto g
	}
	ae = b6
	aB = l
	aC = ad
	aD = h
h:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
O:
	fi = m.G1
	if fi == 0 {
		goto P
	}
	b8 = ae
	a9 = aB
	ba = aC
	aE = aD
Q:
	fj = m.G1
	if fj == 0 {
		goto R
	}
	aF = b8
S:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(j == 5) != 0 {
		goto T
	}
U:
	fn = m.G1
	if fn == 0 {
		goto V
	}
	af = aF
	ag = a9
	P = ba
	ah = aE
e:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
X:
	fq = m.G1
	if fq == 0 {
		goto Y
	}
	bb = af
	Q = ag
	k = P
	A = ah
i:
	fr = m.G1
	fs = m.G1
	if fs != 0 {
		goto Z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = b9
	ca = b9 & 4
aa:
	if ca != 0 {
		goto ab
	}
	cb = 1
ac:
	if cb != 0 {
		goto ad
	}
	aG = bc
ae:
	fx = m.G1
	if fx == 0 {
		goto af
	}
	aI = aG
	ai = Q
ag:
	fA = m.G1
	if aI != 0 {
		goto ah
	}
	ci = 1
ai:
	if ci != 0 {
		goto aj
	}
ak:
	fD = m.G1
	fE = m.G1
	if fE != 0 {
		goto al
	}
	aj = base.B2i32(k == 2)
am:
	if aj != 0 {
		goto an
	}
	cj = 1
ao:
	if cj != 0 {
		goto ap
	}
	cl = aj
aq:
	fI = m.G1
	if fI == 0 {
		goto ar
	}
	aJ = cl
as:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(j == 10) != 0 {
		goto at
	}
au:
	fM = m.G1
	if fM == 0 {
		goto av
	}
	bg = aJ
	bh = ai
j:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(j == 11) != 0 {
		goto aw
	}
	ak = k
ax:
	fQ = m.G1
	if fQ == 0 {
		goto ay
	}
az:
	by = ak
g:
	hl = m.G1
	if hl == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 24
	ds = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(K)))
	du = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	z = dt
	F = dy
	ar = du
	bz = dv
	bA = dw
	bB = dx
	goto q
a:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = t
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(T))) = o
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = V
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 24
	m.StepsLeft = b
	return 0
r:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	j = dF
	goto s
t:
	bC = m.G0
	bD = bC - 16
	m.G0 = bD
	aT = bC
	U = 1
	V = bD
	goto u
v:
	as = 0
	dI = m.G1
	if dI == 2 {
		goto aB
	}
	u = ar
	W = as
	bF = as
aC:
	dQ = m.G1
	if dQ == 2 {
		goto aD
	}
	X = as
aE:
	dX = m.G1
	if dX != 0 {
		goto aF
	}
	L = base.B2i32(u == 0)
aG:
	dY = m.G1
	if dY == 0 {
		goto aH
	}
	bI = as
	N = W
	O = L
aI:
	d0 = m.G1
	if d0 == 0 {
		goto aJ
	}
aK:
	d1 = m.G1
	bK = 0
	if base.B2i32(d1 == bK)|base.B2i32(X == bK) != 0 {
		goto aL
	}
aM:
	d3 = m.G1
	if d3 == 0 {
		goto aN
	}
aO:
	d4 = m.G1
	if d4 == 0 {
		goto aP
	}
	Z = N
	aa = O
f:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(X == 1) != 0 {
		goto aQ
	}
aR:
	d8 = m.G1
	if d8 == 0 {
		goto aS
	}
	bO = u
	aW = Z
	aX = aa
aT:
	d9 = m.G1
	if d9 == 0 {
		goto aU
	}
	at = bO
aV:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(X == 2) != 0 {
		goto aW
	}
aX:
	ed = m.G1
	if ed == 0 {
		goto aY
	}
	bP = at
	bQ = aW
	bR = aX
aZ:
	ee = m.G1
	if ee == 0 {
		goto a0
	}
	aY = bP
a1:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(X == 3) != 0 {
		goto a2
	}
a3:
	ei = m.G1
	if ei == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	es = m.G1
	if es == 1 {
		o = z
		p = F
		q = ar
		r = aT
		s = U
		t = 0
		goto a
	}
	c = bS
	goto w
aB:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aU)))
	dO = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	u = dN
	W = dP
	bF = dO
	goto aC
c:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ax
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = au
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = av
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bS = 0
	goto k
aD:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	X = dW
	goto aE
aF:
	L = bF
	goto aG
aH:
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
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if dZ&31 != 12 {
		Z = W
		aa = L
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bH = bG & -2
	bI = bH
	N = bG
	O = bH
	goto aI
aJ:
	aV = bI
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == 17887312 {
		goto aO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	if bJ != 0 {
		aV = bJ
		goto a5
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2371(m, O, 17887312)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		au = u
		av = N
		aw = O
		ax = 0
		goto c
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bL = u + 20
	if N&1 == 0 {
		goto a6
	}
	Y = bL
a7:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bM&1 == 0 {
		bO = Y
		aW = N
		aX = O
		goto aT
	}
	if bM&64 != 0 {
		bP = Y
		bQ = N
		bR = O
		goto aZ
	}
	bS = Y
	goto k
a6:
	d5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	Y = d5
	goto a7
aQ:
	m.StepsLeft = b - 1
	Fn2372(m, u, 16861593)
	a = m.M
	b = m.StepsLeft
	bN = 1
	d7 = m.G1
	if d7 == bN {
		au = u
		av = Z
		aw = aa
		ax = bN
		goto c
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ea = *(*int32)(unsafe.Add(a, _consts[24]))
	at = ea
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16834585, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		au = at
		av = aW
		aw = aX
		ax = 2
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	ef = *(*int32)(unsafe.Add(a, _consts[25]))
	aY = ef
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2345(m, aY, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		au = aY
		av = bQ
		aw = bR
		ax = 3
		goto c
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ay = aT
	goto y
z:
	if ay != 0 {
		ae = z
		aB = F
		aC = ay
		aD = U
		goto h
	}
	if z != 1 {
		goto a8
	}
	a0 = 2
	a1 = U
a9:
	bT = base.B2i32(a1 == 0)
	if a1 == 0 {
		ae = z
		aB = F
		aC = a0
		aD = bT
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = bU
	l = base.B2i32(bU&1 == 0)
	g = a0
	a2 = bT
	goto A
a8:
	ev = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a0 = ev
	a1 = base.B2i32(z == 2)
	goto a9
C:
	m.StepsLeft = b - 1
	ey = Fn4254(m, ab)
	a = m.M
	b = m.StepsLeft
	bV = 1
	ez = m.G1
	if ez == bV {
		o = ab
		p = l
		q = c
		r = g
		s = a2
		t = bV
		goto a
	}
	bW = ey
	goto D
E:
	eB = base.B2i32(h < 0)
	if h < 0 {
		b8 = eB
		a9 = l
		ba = g
		aE = h
		goto Q
	}
	ac = base.B2i32(g == 2)
	goto F
G:
	if ac == 0 {
		goto ba
	}
	if h != 0 {
		bb = ac
		Q = l
		k = g
		A = h
		goto i
	}
	goto H
ba:
	eD = base.B2i32(g == 0)
	if g == 0 {
		af = eD
		ag = l
		P = g
		ah = h
		goto e
	}
	bX = g & 3
	if bX != 0 {
		af = bX
		ag = l
		P = g
		ah = h
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	eE = base.B2i32(bY&31 != 5)
	if bY&31 != 5 {
		af = eE
		ag = l
		P = g
		ah = h
		goto e
	}
	bZ = base.B2i32(h == 0)
	if h == 0 {
		a8 = bZ
		ad = g
		goto K
	}
	bb = bZ
	Q = l
	k = g
	A = h
	goto i
I:
	az = 0
	eG = m.G1
	if eG == 2 {
		goto bb
	}
	aA = az
	a4 = az
	b0 = az
bc:
	eO = m.G1
	if eO == 2 {
		goto bd
	}
	b1 = az
be:
	eV = m.G1
	if eV == 0 {
		goto bf
	}
	a5 = b0
bg:
	eX = m.G1
	b2 = 0
	if base.B2i32(eX == b2)|base.B2i32(b1 == b2) != 0 {
		goto bh
	}
	b4 = aA
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fa = m.G1
	if fa == 1 {
		o = ac
		p = l
		q = c
		r = g
		s = h
		t = 2
		goto a
	}
	a7 = b5
	goto J
bb:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 12
	eK = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(a3)))
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	aA = eL
	a4 = eM
	b0 = eN
	goto bc
bk:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = b3
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aA
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	b5 = 0
	goto l
bd:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	b1 = eU
	goto be
bf:
	eW = *(*int32)(unsafe.Add(a, _consts[26]))
	a5 = eW
	goto bg
bh:
	b3 = 0
	m.StepsLeft = b - 1
	eY = Fn5906(m, a5, aA, a4, b3)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bk
	}
	b4 = eY
	goto bi
bj:
	b5 = b4
	goto l
L:
	m.StepsLeft = b - 1
	fd = Fn5882(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		o = a8
		p = l
		q = c
		r = ad
		s = h
		t = 3
		goto a
	}
	b6 = fd
	goto M
N:
	b7 = 1
	m.StepsLeft = b - 1
	Fn6954(m, ae, b7, 2)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == b7 {
		o = ae
		p = aB
		q = c
		r = aC
		s = aD
		t = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(V))) = aE
	fk = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = fk
	goto S
T:
	m.StepsLeft = b - 1
	Fn2345(m, aF, 16832279, V)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		o = aF
		p = a9
		q = c
		r = ba
		s = aE
		t = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn2348(m, P, 5)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		o = af
		p = ag
		q = c
		r = P
		s = ah
		t = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bc = bb
	ca = Q
	goto aa
ab:
	cb = fr
	goto ac
ad:
	cc = bc
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	be = cc
bn:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(j == 7) != 0 {
		goto bo
	}
bp:
	fw = m.G1
	if fw == 0 {
		goto bq
	}
	ch = be
br:
	aG = ch
	goto ae
bm:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bd != 2 {
		goto bs
	}
	cg = bd
bt:
	be = cg
	goto bn
bs:
	cd = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = base.B2i32(cd != ce)
	if cd != ce {
		bg = cf
		bh = Q
		goto j
	}
	cg = cf
	goto bt
bo:
	m.StepsLeft = b - 1
	Fn1361(m, c, k)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		o = be
		p = Q
		q = c
		r = k
		s = A
		t = 7
		goto a
	}
	goto bp
bq:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&4 == 0 {
		cc = bf
		goto bl
	}
	ch = bf
	goto br
af:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH != 2 {
		goto bu
	}
bv:
	aI = aG & 512
	ai = aH
	goto ag
bu:
	fy = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fy != fz {
		bg = aG
		bh = aH
		goto j
	}
	goto bv
ah:
	ci = fA
	goto ai
aj:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(j == 8) != 0 {
		goto bw
	}
bx:
	goto ak
bw:
	m.StepsLeft = b - 1
	Fn1371(m, c, k)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		o = aI
		p = ai
		q = c
		r = k
		s = A
		t = 8
		goto a
	}
	goto bx
al:
	aj = aI
	goto am
an:
	cj = fD
	goto ao
ap:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(j == 9) != 0 {
		goto by
	}
	ck = aj
bz:
	cl = ck
	goto aq
by:
	m.StepsLeft = b - 1
	fG = Fn5882(m, k, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		o = aj
		p = ai
		q = c
		r = k
		s = A
		t = 9
		goto a
	}
	ck = fG
	goto bz
ar:
	fJ = *(*int32)(unsafe.Add(a, _consts[27]))
	aJ = fJ
	goto as
at:
	m.StepsLeft = b - 1
	Fn2345(m, aJ, 16881461, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		o = aJ
		p = ai
		q = c
		r = k
		s = A
		t = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	fO = Fn1373(m, c, A, k)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		o = bg
		p = bh
		q = c
		r = k
		s = A
		t = 11
		goto a
	}
	ak = fO
	goto ax
ay:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if bi <= aK {
		goto bA
	}
	cm = ak + 16
	fR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if fS&32 != 0 {
		goto bB
	}
	cn = cm
bC:
	n = cn + aK
	G = bi - aK
	x = 0
	if n == x {
		goto bD
	}
	aL = fR ^ -1
	if 23 <= uint32(G) {
		goto bE
	}
	bo = aL
	bp = n
	aR = G
bF:
	if 8 <= uint32(aR) {
		goto bG
	}
	aS = bo
	C = bp
	D = aR
bH:
	if D == 0 {
		E = aS
		goto b
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	g8 = *(*int32)(unsafe.Add(a, uint32((g7^aS)&255<<2)+uint32(_consts[28])))
	bs = g8 ^ int32(uint32(aS)>>8)
	if D == 1 {
		E = bs
		goto b
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	dl = 2
	ha = *(*int32)(unsafe.Add(a, uint32((g9^bs)&255<<(uint(dl)%32))+uint32(_consts[28])))
	bt = ha ^ int32(uint32(bs)>>8)
	if D == dl {
		E = bt
		goto b
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	hc = *(*int32)(unsafe.Add(a, uint32((hb^bt)&255<<2)+uint32(_consts[28])))
	bu = hc ^ int32(uint32(bt)>>8)
	if D == 3 {
		E = bu
		goto b
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	he = *(*int32)(unsafe.Add(a, uint32((hd^bu)&255<<2)+uint32(_consts[28])))
	bv = he ^ int32(uint32(bu)>>8)
	if D == 4 {
		E = bv
		goto b
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	hg = *(*int32)(unsafe.Add(a, uint32((hf^bv)&255<<2)+uint32(_consts[28])))
	bw = hg ^ int32(uint32(bv)>>8)
	if D == 5 {
		E = bw
		goto b
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	hi = *(*int32)(unsafe.Add(a, uint32((hh^bw)&255<<2)+uint32(_consts[28])))
	bx = hi ^ int32(uint32(bw)>>8)
	if D == 6 {
		E = bx
		goto b
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	hk = *(*int32)(unsafe.Add(a, uint32((hj^bx)&255<<2)+uint32(_consts[28])))
	E = hk ^ int32(uint32(bx)>>8)
b:
	dm = E ^ -1
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dm
	dn = 0
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dn
	goto az
bA:
	dn = aK - bi
	goto bJ
bB:
	fT = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = fT
	goto bC
bD:
	dm = 0
	goto bI
bE:
	if n&3 == 0 {
		R = aL
		H = n
		S = G
		goto d
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	fV = *(*int32)(unsafe.Add(a, uint32((fU^aL)&255<<2)+uint32(_consts[28])))
	bj = fV ^ int32(uint32(aL)>>8)
	co = 1
	cp = n + co
	cq = G - co
	if cq == 0 {
		goto m
	}
	if cp&3 == 0 {
		goto m
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	bk = 2
	fX = *(*int32)(unsafe.Add(a, uint32((fW^bj)&255<<(uint(bk)%32))+uint32(_consts[28])))
	bl = fX ^ int32(uint32(bj)>>8)
	cr = n + bk
	cs = G - bk
	if cs == 0 {
		goto n
	}
	if cr&3 == 0 {
		goto n
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	fZ = *(*int32)(unsafe.Add(a, uint32((fY^bl)&255<<2)+uint32(_consts[28])))
	bm = fZ ^ int32(uint32(bl)>>8)
	ct = 3
	cu = n + ct
	cv = G - ct
	if cv == 0 {
		goto o
	}
	if cu&3 == 0 {
		goto o
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	f1 = *(*int32)(unsafe.Add(a, uint32((f0^bm)&255<<2)+uint32(_consts[28])))
	cw = 4
	R = f1 ^ int32(uint32(bm)>>8)
	H = n + cw
	S = G - cw
d:
	bn = base.I32_div_u_s(S, int32(20))
	cx = bn - 1
	if cx == 0 {
		goto bK
	}
	cy = R
	I = H
	cz = x
	cA = x
	cB = x
	cC = x
	cD = cx
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(I)))
	aM = f2 ^ cy
	al = 22
	i = 1020
	f3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(al)%32))&i)+uint32(_consts[29])))
	am = 14
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(am)%32))&i)+uint32(_consts[30])))
	an = 6
	f5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(an)%32))&i)+uint32(_consts[31])))
	ao = 255
	ap = 2
	f6 = *(*int32)(unsafe.Add(a, uint32(aM&ao<<(uint(ap)%32))+uint32(_consts[32])))
	cE = f3 ^ (f4 ^ (f5 ^ f6))
	f7 = *(*int32)(unsafe.Add(a, uint32(I+16)))
	aN = f7 ^ cC
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(al)%32))&i)+uint32(_consts[29])))
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(am)%32))&i)+uint32(_consts[30])))
	ga = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(an)%32))&i)+uint32(_consts[31])))
	gb = *(*int32)(unsafe.Add(a, uint32(aN&ao<<(uint(ap)%32))+uint32(_consts[32])))
	cF = f8 ^ (f9 ^ (ga ^ gb))
	gc = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aO = gc ^ cB
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(al)%32))&i)+uint32(_consts[29])))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(am)%32))&i)+uint32(_consts[30])))
	gf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(an)%32))&i)+uint32(_consts[31])))
	gg = *(*int32)(unsafe.Add(a, uint32(aO&ao<<(uint(ap)%32))+uint32(_consts[32])))
	cG = gd ^ (ge ^ (gf ^ gg))
	gh = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aP = gh ^ cz
	gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(al)%32))&i)+uint32(_consts[29])))
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(am)%32))&i)+uint32(_consts[30])))
	gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(an)%32))&i)+uint32(_consts[31])))
	gl = *(*int32)(unsafe.Add(a, uint32(aP&ao<<(uint(ap)%32))+uint32(_consts[32])))
	cH = gi ^ (gj ^ (gk ^ gl))
	gm = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aQ = gm ^ cA
	gn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(al)%32))&i)+uint32(_consts[29])))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(am)%32))&i)+uint32(_consts[30])))
	gq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(an)%32))&i)+uint32(_consts[31])))
	gr = *(*int32)(unsafe.Add(a, uint32(aQ&ao<<(uint(ap)%32))+uint32(_consts[32])))
	cI = gn ^ (gp ^ (gq ^ gr))
	cJ = cD - 1
	if cJ != 0 {
		cy = cE
		I = I + 20
		cz = cH
		cA = cI
		cB = cG
		cC = cF
		cD = cJ
		goto bL
	}
	cK = 20
	cL = cE
	J = H + bn*cK - cK
	cM = cH
	cN = cI
	cO = cG
	cP = cF
bM:
	gs = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(J)))
	cQ = gw ^ cL
	d = 8
	e = 255
	f = 2
	gx = *(*int32)(unsafe.Add(a, uint32(cQ&e<<(uint(f)%32))+uint32(_consts[28])))
	cR = int32(uint32(cQ)>>(uint(d)%32)) ^ gx
	gy = *(*int32)(unsafe.Add(a, uint32(cR&e<<(uint(f)%32))+uint32(_consts[28])))
	cS = int32(uint32(cR)>>(uint(d)%32)) ^ gy
	gz = *(*int32)(unsafe.Add(a, uint32(cS&e<<(uint(f)%32))+uint32(_consts[28])))
	cT = int32(uint32(cS)>>(uint(d)%32)) ^ gz
	gA = *(*int32)(unsafe.Add(a, uint32(cT&e<<(uint(f)%32))+uint32(_consts[28])))
	cU = gv ^ (gA ^ cN) ^ int32(uint32(cT)>>(uint(d)%32))
	gB = *(*int32)(unsafe.Add(a, uint32(cU&e<<(uint(f)%32))+uint32(_consts[28])))
	cV = int32(uint32(cU)>>(uint(d)%32)) ^ gB
	gC = *(*int32)(unsafe.Add(a, uint32(cV&e<<(uint(f)%32))+uint32(_consts[28])))
	cW = int32(uint32(cV)>>(uint(d)%32)) ^ gC
	gD = *(*int32)(unsafe.Add(a, uint32(cW&e<<(uint(f)%32))+uint32(_consts[28])))
	cX = int32(uint32(cW)>>(uint(d)%32)) ^ gD
	gE = *(*int32)(unsafe.Add(a, uint32(cX&e<<(uint(f)%32))+uint32(_consts[28])))
	cY = gu ^ (gE ^ cM) ^ int32(uint32(cX)>>(uint(d)%32))
	gF = *(*int32)(unsafe.Add(a, uint32(cY&e<<(uint(f)%32))+uint32(_consts[28])))
	cZ = int32(uint32(cY)>>(uint(d)%32)) ^ gF
	gG = *(*int32)(unsafe.Add(a, uint32(cZ&e<<(uint(f)%32))+uint32(_consts[28])))
	c0 = int32(uint32(cZ)>>(uint(d)%32)) ^ gG
	gH = *(*int32)(unsafe.Add(a, uint32(c0&e<<(uint(f)%32))+uint32(_consts[28])))
	c1 = int32(uint32(c0)>>(uint(d)%32)) ^ gH
	gI = *(*int32)(unsafe.Add(a, uint32(c1&e<<(uint(f)%32))+uint32(_consts[28])))
	c2 = gt ^ (gI ^ cO) ^ int32(uint32(c1)>>(uint(d)%32))
	gJ = *(*int32)(unsafe.Add(a, uint32(c2&e<<(uint(f)%32))+uint32(_consts[28])))
	c3 = int32(uint32(c2)>>(uint(d)%32)) ^ gJ
	gK = *(*int32)(unsafe.Add(a, uint32(c3&e<<(uint(f)%32))+uint32(_consts[28])))
	c4 = int32(uint32(c3)>>(uint(d)%32)) ^ gK
	gL = *(*int32)(unsafe.Add(a, uint32(c4&e<<(uint(f)%32))+uint32(_consts[28])))
	c5 = int32(uint32(c4)>>(uint(d)%32)) ^ gL
	gM = *(*int32)(unsafe.Add(a, uint32(c5&e<<(uint(f)%32))+uint32(_consts[28])))
	c6 = gs ^ (gM ^ cP) ^ int32(uint32(c5)>>(uint(d)%32))
	gN = *(*int32)(unsafe.Add(a, uint32(c6&e<<(uint(f)%32))+uint32(_consts[28])))
	c7 = int32(uint32(c6)>>(uint(d)%32)) ^ gN
	gO = *(*int32)(unsafe.Add(a, uint32(c7&e<<(uint(f)%32))+uint32(_consts[28])))
	c8 = int32(uint32(c7)>>(uint(d)%32)) ^ gO
	gP = *(*int32)(unsafe.Add(a, uint32(c8&e<<(uint(f)%32))+uint32(_consts[28])))
	c9 = int32(uint32(c8)>>(uint(d)%32)) ^ gP
	gQ = *(*int32)(unsafe.Add(a, uint32(c9&e<<(uint(f)%32))+uint32(_consts[28])))
	bo = int32(uint32(c9)>>(uint(d)%32)) ^ gQ
	bp = J + 20
	aR = S + bn*-20
	goto bF
m:
	R = bj
	H = cp
	S = cq
	goto d
n:
	R = bl
	H = cr
	S = cs
	goto d
o:
	R = bm
	H = cu
	S = cv
	goto d
bK:
	cL = R
	J = H
	cM = x
	cN = x
	cO = x
	cP = x
	goto bM
bG:
	bq = bo
	v = bp
	da = aR
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	B = 255
	y = 2
	gS = *(*int32)(unsafe.Add(a, uint32((gR^bq)&B<<(uint(y)%32))+uint32(_consts[28])))
	w = 8
	db = gS ^ int32(uint32(bq)>>(uint(w)%32))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	gU = *(*int32)(unsafe.Add(a, uint32((gT^db)&B<<(uint(y)%32))+uint32(_consts[28])))
	dc = int32(uint32(db)>>(uint(w)%32)) ^ gU
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(v+y))))
	gW = *(*int32)(unsafe.Add(a, uint32((gV^dc)&B<<(uint(y)%32))+uint32(_consts[28])))
	dd = int32(uint32(dc)>>(uint(w)%32)) ^ gW
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	gY = *(*int32)(unsafe.Add(a, uint32((gX^dd)&B<<(uint(y)%32))+uint32(_consts[28])))
	de = int32(uint32(dd)>>(uint(w)%32)) ^ gY
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	g0 = *(*int32)(unsafe.Add(a, uint32((gZ^de)&B<<(uint(y)%32))+uint32(_consts[28])))
	df = int32(uint32(de)>>(uint(w)%32)) ^ g0
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	g2 = *(*int32)(unsafe.Add(a, uint32((g1^df)&B<<(uint(y)%32))+uint32(_consts[28])))
	dg = int32(uint32(df)>>(uint(w)%32)) ^ g2
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	g4 = *(*int32)(unsafe.Add(a, uint32((g3^dg)&B<<(uint(y)%32))+uint32(_consts[28])))
	dh = int32(uint32(dg)>>(uint(w)%32)) ^ g4
	di = 7
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(v+di))))
	g6 = *(*int32)(unsafe.Add(a, uint32((g5^dh)&B<<(uint(y)%32))+uint32(_consts[28])))
	dj = int32(uint32(dh)>>(uint(w)%32)) ^ g6
	dk = v + w
	br = da - w
	if uint32(di) < uint32(br) {
		bq = dj
		v = dk
		da = br
		goto bN
	}
	aS = dj
	C = dk
	D = br
	goto bH
aA:
	m.G0 = V + 16
	m.StepsLeft = b
	return by
}
func Fn1340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	co = Fn4449(m, r, 8, 16843072, 3409)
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
		cE = *(*int32)(unsafe.Add(a, _consts[33]))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = cE
		cF = *(*int32)(unsafe.Add(a, _consts[34]))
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
	cH = Fn1828(m, B, C, 2, D)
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
	c5 = Fn4447(m, u, 5, 16845851, 3377)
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
	dA = *(*int32)(unsafe.Add(a, _consts[35]))
	aq = dA
	goto aW
aX:
	m.StepsLeft = c - 1
	dC = Fn2825(m, aq, 24, 18007488)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 908
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 909
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 17887288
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
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 919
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
	d8 = *(*int32)(unsafe.Add(a, _consts[36]))
	Q = d8
	goto a8
a9:
	if Q != 0 {
		S = Q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, _consts[37]))
	if !(0 <= aw) {
		ay = aw
		R = 0
		goto ba
	}
	bt = aw & 16777215
	ea = *(*int32)(unsafe.Add(a, _consts[38]))
	if bt < ea {
		goto bh
	}
	ax = 0
bi:
	*(*int32)(unsafe.Add(a, _consts[36])) = ax
	aA = ax
	goto d
bh:
	eb = *(*int32)(unsafe.Add(a, uint32(bt<<4)+uint32(_consts[39])))
	ax = eb
	goto bi
bb:
	m.StepsLeft = c - 1
	ed = Fn1965(m)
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
	eg = *(*int32)(unsafe.Add(a, _consts[38]))
	if eg <= bv {
		S = 0
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bv<<4)+uint32(_consts[39])))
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
	ev = Fn1224(m, E, T, -15, 8, v, 16921337, 56)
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
	aE = 920
	aF = V
	aG = 921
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
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bD
	aI = bD
	aJ = aH
	goto bs
bt:
	m.StepsLeft = c - 1
	eW = Fn2501(m, aI, aE, aF, aG, X)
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
	Fn1378(m, Y)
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
	Fn1343(m, F, Z)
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
	Fn6954(m, G, aL, aL)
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
func Fn1545(m *base.Module, l0 int32) int32 {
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
	c1 = *(*int32)(unsafe.Add(a, _consts[40]))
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
	c3 = Fn1414(m, as, x)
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
	Fn1418(m, f, 0, x, at, f)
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
	ds = *(*int32)(unsafe.Add(a, _consts[41]))
	av = ds
	goto aC
aD:
	m.StepsLeft = b - 1
	du = Fn2825(m, av, 24, 18004156)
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
	dA = Fn5846(m, a7, 18004228, a4)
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
	bK = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = bK
	dP = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	dQ = Fn6941(m, dP)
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
	dT = *(*int32)(unsafe.Add(a, _consts[40]))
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
	dV = Fn1414(m, ax, ay)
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
	d2 = Fn7129(m, B)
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
	if aB == 18004156 {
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
	Fn2371(m, O, 18004156)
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
	ew = Fn5854(m, aC, L)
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
	Fn2819(m, j, L)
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
	Fn2372(m, j, 16793575)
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
	eS = Fn1428(m, z, B)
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
	fg = Fn5657(m, aK)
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
	if aP == 18004156 {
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
	Fn2371(m, V, 18004156)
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
	fZ = Fn5854(m, aQ, T)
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
	Fn2819(m, k, T)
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
	Fn2372(m, k, 16793575)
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
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5918(m, c)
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
	bN = Fn4254(m, u)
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
	H = *(*int32)(unsafe.Add(a, _consts[40]))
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
	b0 = Fn1580(m, I, X)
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
	b5 = Fn1580(m, c, s)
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
	Fn6954(m, ab, 0, a6)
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
	Fn2455(m, c)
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
	ch = Fn1476(m, c, ad)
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
	cq = Fn2965(m, aj, Q, 4, ai)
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
	cu = Fn4430(m, h)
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
	cx = Fn1476(m, c, h)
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
	cB = Fn1476(m, c, R)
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
func Fn1692(m *base.Module, l0 int32) int32 {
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
	bu = Fn4451(m, k)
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
	bG = Fn4451(m, k)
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
		bQ = *(*int32)(unsafe.Add(a, _consts[42]))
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
	bS = Fn1604(m, L, ao, ao)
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
	bY = Fn1626(m, aq, 2, 4, 0, 66)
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
func Fn1708(m *base.Module, l0 int32) int32 {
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
	Y = 17888572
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
	ct = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ct
	fe = *(*int32)(unsafe.Add(a, uint32(ct+28)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+12)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+328)))
	a6 = fg
	a7 = a5
	goto aZ
a0:
	m.StepsLeft = b - 1
	fi = Fn2826(m, a6, a3, a4, Y)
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
	fy = *(*int32)(unsafe.Add(a, _consts[43]))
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
	fA = Fn4421(m, aa)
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
	F = 16805068
	a8 = 1098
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
	fV = Fn1784(m, ac, cB, 10)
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
	fY = Fn6293(m, F)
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
	Fn7035(m, ae, ba, a8, a9, cD)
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
	gv = Fn1784(m, ah, cF, 10)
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
	aj = 16794479
	G = 16805068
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
	g0 = Fn6293(m, aj)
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
	g3 = Fn6293(m, G)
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
	Fn7082(m, bf, al, bg)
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
	hi = *(*int32)(unsafe.Add(a, _consts[44]))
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
	hB = *(*int32)(unsafe.Add(a, _consts[40]))
	ao = hB
	t = cO
	goto bB
bJ:
	cO = int32(uint32(cN)>>15) & 127
	goto bK
bC:
	m.StepsLeft = b - 1
	hD = Fn1414(m, ao, t)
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
	Fn1418(m, k, 0, t, bo, k)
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
	hW = *(*int32)(unsafe.Add(a, _consts[45]))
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
	ig = *(*int32)(unsafe.Add(a, _consts[40]))
	aq = ig
	u = cZ
	goto bS
b0:
	cZ = int32(uint32(cY)>>15) & 127
	goto b1
bT:
	m.StepsLeft = b - 1
	ii = Fn1414(m, aq, u)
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
	Fn1418(m, l, 0, u, bv, l)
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
	iI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(I)+16))
	c7 = iH
	c8 = iI
	c9 = iJ
	by = iL
	as = iK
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
	iV = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	iW = Fn2931(m, 24)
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
	iZ = Fn2815(m, J, 8199, 24)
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
	dd = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dd
	ax = dd
	goto cf
cg:
	m.StepsLeft = b - 1
	i4 = Fn2814(m, ax, aw, 7, 24)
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
	i8 = Fn2889(m, 0, 4)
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
	jn = *(*int32)(unsafe.Add(a, _consts[46]))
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
	jG = *(*int32)(unsafe.Add(a, _consts[40]))
	aA = jG
	w = dn
	goto cx
cF:
	dn = int32(uint32(dm)>>15) & 127
	goto cG
cy:
	m.StepsLeft = b - 1
	jI = Fn1414(m, aA, w)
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
	Fn1418(m, n, 0, w, bK, n)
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
	j8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(O)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dv = j7
	dw = j8
	dx = j9
	bN = kb
	aC = ka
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
	kl = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	km = Fn2931(m, 24)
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
	kp = Fn2815(m, P, 8199, 24)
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
	dB = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = dB
	aH = dB
	goto cU
cV:
	m.StepsLeft = b - 1
	ku = Fn2814(m, aH, aG, 7, 24)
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
	ky = Fn2889(m, 0, 4)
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
	k3 = Fn2944(m, 48)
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
	k6 = Fn2944(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 18005712
	*(*int64)(unsafe.Add(a, uint32(y))) = 770
	dO = y
	goto t
av:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+48))) = b0
	lk = *(*int32)(unsafe.Add(a, _consts[47]))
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
	lD = Fn3097(m, z, aM)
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
	lJ = Fn3097(m, S, b4)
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
	lX = *(*int32)(unsafe.Add(a, _consts[48]))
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
	mh = Fn3097(m, A, aQ)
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
	mn = Fn3097(m, T, ca)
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
	mR = Fn2944(m, 48)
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
	mU = Fn2944(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 18005720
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
	no = *(*int32)(unsafe.Add(a, _consts[49]))
	aV = no
	goto d2
d3:
	m.StepsLeft = b - 1
	nq = Fn2815(m, aV, 8, 40)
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
	nV = *(*int32)(unsafe.Add(a, _consts[49]))
	aX = nV
	goto ec
ed:
	m.StepsLeft = b - 1
	nX = Fn2815(m, aX, 8, 40)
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
	os = Fn2944(m, 48)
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
	ov = Fn2944(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 18005712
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
func Fn1919(m *base.Module, l0 int32) int32 {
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
	bF = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(bF) <= uint32(H) {
		ac = x
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[51]))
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
	bO = *(*int32)(unsafe.Add(a, _consts[52]))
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
	bR = Fn6292(m, 16847122, 8)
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
	*(*int32)(unsafe.Add(a, _consts[52])) = af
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
	ca = Fn6838(m, K, ag, 2)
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
	cq = Fn4254(m, n)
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
	cu = *(*int32)(unsafe.Add(a, _consts[53]))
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
	cx = Fn6292(m, 16846469, 17)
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
	*(*int32)(unsafe.Add(a, _consts[53])) = ak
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
	cS = Fn7002(m, O, am, an, ao, a0)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[54]))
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
	da = Fn6292(m, 16846451, 17)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = ap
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
	dv = Fn7002(m, T, ar, as, at, a5)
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
	if a9&-2 != 17888848 {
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
	dM = *(*int32)(unsafe.Add(a, _consts[38]))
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
	dP = *(*int32)(unsafe.Add(a, uint32(dO&16777215<<4)+uint32(_consts[55])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[39])))
	bb = dN
	goto a7
aa:
	m.StepsLeft = b - 1
	dR = Fn1918(m, V)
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
	if be&-2 != 17888848 {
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
	dX = *(*int32)(unsafe.Add(a, _consts[38]))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ&16777215<<4)+uint32(_consts[55])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[39])))
	bg = dY
	goto bd
ag:
	m.StepsLeft = b - 1
	d2 = Fn1918(m, aA)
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
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[38]))
	a6 = base.B2i32(a5 <= C)
	if a5 <= C {
		af = C
		ag = a6
		c = 0
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[39])))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[52]))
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
	b9 = Fn6292(m, 16847122, 8)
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
	*(*int32)(unsafe.Add(a, _consts[52])) = aa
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
	cs = Fn6838(m, J, ab, 2)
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
	cI = Fn4254(m, g)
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
	bb = 16939730
	bc = *(*int32)(unsafe.Add(a, _consts[56]))
	bd = base.B2i32(bc == d)
	if bd == 0 {
		goto ax
	}
	ai = bb
ay:
	cX = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn2345(m, P, 16807212, Q)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[58]))
	bf = base.B2i32(c != c3)
	if bf != 0 {
		an = bf
		goto S
	}
	G = k
	goto b
T:
	m.StepsLeft = b - 1
	c5 = Fn5896(m, w)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[58]))
	if base.B2i32(k != c8)&base.B2i32(E != 1048576) == 0 {
		goto aC
	}
	bg = 16939730
	bh = *(*int32)(unsafe.Add(a, _consts[56]))
	if k != bh {
		goto aD
	}
	ap = bg
aE:
	db = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn2345(m, R, 16807212, f)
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
	dD = Fn1919(m, h)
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
	dG = Fn1926(m, aF)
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
	dL = Fn5894(m, W, aH, aG)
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
func Fn2058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	dG = *(*int32)(unsafe.Add(a, _consts[40]))
	U = dG
	goto aD
aE:
	m.StepsLeft = b - 1
	dI = Fn1414(m, U, t)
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
	Fn1418(m, j, 0, t, T, j)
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
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn6967(m, 16832027, 2, bY)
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
	es = Fn7128(m, aG, ab, ac, aM, aN, aN, aN, ac)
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
	eJ = Fn7129(m, K)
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
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn6967(m, 16832027, 2, cj)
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
	fd = Fn7128(m, aW, aj, aR, aS, ak, ak, ak, ak)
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
	Fn2819(m, ao, c)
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
	Fn2819(m, aq, f)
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
	f8 = Fn4447(m, av, 7, 16780924, 3361)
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
	Fn1480(m, v, bq, 0, bs, br, bp)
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
	gz = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = gz
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16879517, 0)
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
	gE = *(*int32)(unsafe.Add(a, _consts[12]))
	bw = gE
	goto au
av:
	m.StepsLeft = b - 1
	Fn2345(m, bw, 16879517, 0)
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
func Fn2081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, aq, ar, as, at, f, au, av, aw, ax, ay, P, k, g, h, Q int32
	var az, aA, aB, aC, aD, aE, aF, l, aG, aH, R, d, n, aI, aJ, aK int32
	var S, x, aL, aM, aN, aO, aP, o, aQ, aR, aS, aT, e, p, T, y int32
	var aU, aV, aW, aX, aY, aZ, a0, z, a1, a2, q, a3, U, a4, a5, c int32
	var a6, A, a7, a8, V, a9, ba, W, bb, X, Y, Z, bc, bd, be, bf int32
	var bg, bh, r, bi, bj, bk, B, bl, aa, i, bm, bn, s, t, bo, bp int32
	var bq, br, bs, bt, u, bu, bv, bw, bx, v, C, D, E, by, bz, bA int32
	var bB, bC, bD, bE, bF, ab, ac, bG, bH, ad, bI, bJ, bK, bL, bM, bN int32
	var bO, w, bP, bQ, bR, ae, af, bS, F, bT, G, bU, ag, H, bV, ah int32
	var bW, bX, bY, bZ, b0, b1, b2, ai, b3, b4, b5, b6, b7, b8, b9, aj int32
	var ca, cb, ak, al, I, cc, am, cd, ce, cf, cg, ch, ci, cj, an, ck int32
	var cl, cm, cn, co, cp, cq, ao, cr, J, K, L, N, O, cs, ct, cu int32
	var cv, cw, cx, j, cy, cz, cA int32
	ap = m.G1
	if ap == 2 {
		goto g
	}
	P = l0
	k = l1
	g = l2
	h = l3
	Q = l4
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	l = 0
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	d = P
	n = Q
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
n:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(l == S) != 0 {
		goto o
	}
	aa = n
p:
	i = aa
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	s = g
	t = h
r:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	F = s
t:
	bT = m.G1
	if bT != 0 {
		goto u
	}
	G = F & -3
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	H = d
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	ao = H
B:
	cr = m.G1
	if cr == 0 {
		goto C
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
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = au
	k = av
	g = aw
	h = ax
	Q = ay
	goto h
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = O
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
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
	R = aH - 16
	m.G0 = R
	d = R
	n = 2
	goto l
m:
	switch g {
	case 0:
		i = n
		goto d
	case 1:
		goto D
	default:
	}
	goto n
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	i = aJ
	goto d
o:
	x = 0
	aL = m.G1
	if aL == 2 {
		goto E
	}
	e = g
	p = h
	T = x
	y = x
F:
	aU = m.G1
	if aU == 2 {
		goto G
	}
	z = x
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	q = T
J:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(z == U) != 0 {
		goto K
	}
	c = q
L:
	a6 = m.G1
	if a6 != 0 {
		goto M
	}
	A = base.B2i32(e <= 0)
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
P:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(z == 1) != 0 {
		goto Q
	}
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
b:
	bb = m.G1
	if bb == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		J = d
		K = g
		L = h
		N = n
		O = 0
		goto a
	}
	aa = B
	goto p
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aQ
	p = aT
	T = aR
	y = aS
	goto F
e:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	B = 0
	goto c
G:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	z = a0
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[40]))
	q = a2
	goto J
K:
	m.StepsLeft = b - 1
	a4 = Fn1414(m, q, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		X = q
		Y = y
		Z = 0
		goto e
	}
	c = a4
	goto L
M:
	A = y
	goto N
O:
	if A != 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1418(m, c, 0, e, p, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	a9 = m.G1
	if a9 == V {
		X = c
		Y = A
		Z = V
		goto e
	}
	goto R
S:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W&-4161537 | e<<15
	B = c
	goto c
T:
	B = c
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	s = bn
	t = d + 12
	goto r
s:
	bp = m.G1
	if bp == 2 {
		goto U
	}
	v = s
	C = 141
	D = 1
	E = t
V:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto W
	}
	ab = 0
X:
	if base.B2i32(by == 0)|base.B2i32(ab == 0) != 0 {
		goto Y
	}
	ad = v
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = 1
	bS = m.G1
	if bS == af {
		J = d
		K = s
		L = t
		N = i
		O = af
		goto a
	}
	F = ae
	goto t
U:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bu
	C = bv
	D = bw
	E = bx
	goto V
ab:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = E
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	ae = 0
	goto f
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ab = bF
	goto X
Y:
	ac = 1
	m.StepsLeft = b - 1
	bG = Fn7002(m, v, C, D, E, ac)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == ac {
		goto ab
	}
	ad = bG
	goto Z
aa:
	ae = ad
	goto f
u:
	G = F
	goto v
w:
	if G != 0 {
		ao = d
		goto B
	}
	ag = k + 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	H = ag
	goto x
y:
	ah = 0
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	ai = ah
ad:
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	aj = ah
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	I = ai
ah:
	cc = m.G1
	am = 0
	if base.B2i32(cc == am)|base.B2i32(aj == am) != 0 {
		goto ai
	}
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
al:
	cp = m.G1
	if cp == 1 {
		J = H
		K = G
		L = t
		N = i
		O = 2
		goto a
	}
	goto z
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ai = b2
	goto ad
am:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + an
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = I
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + an
	goto al
ae:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aj = b9
	goto af
ag:
	cb = m.G0
	ak = cb - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	I = al
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn7207(m, I, 2)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = ao + 16
	m.StepsLeft = b
	return 2
}
func Fn2099(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b4 = *(*int32)(unsafe.Add(a, _consts[26]))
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
	b9 = Fn5994(m, d, c)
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
	cy = Fn4253(m, D, O)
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
	cD = Fn4254(m, v)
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
	Fn1830(m, au, O, 16836136)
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
	dc = Fn7002(m, T, aB, aC, aD, bi)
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
	ds = Fn1615(m, V, d, W)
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
	bq = *(*int32)(unsafe.Add(a, _consts[26]))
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
	dG = Fn5994(m, i, Z)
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
	d5 = Fn4253(m, G, ac)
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
	ea = Fn4254(m, w)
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
	Fn1830(m, aQ, ac, 16836136)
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
	eK = Fn7002(m, ah, aX, aY, aZ, bB)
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
	e0 = Fn1615(m, a0, i, aj)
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
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	dC = Fn2800(m, aQ)
	a = m.M
	b = m.StepsLeft
	bY = dC
aB:
	m.StepsLeft = b - 1
	Fn2895(m, bY, h)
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
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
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
	d0 = *(*int32)(unsafe.Add(a, _consts[40]))
	ae = d0
	goto aL
aM:
	m.StepsLeft = b - 1
	d2 = Fn1414(m, ae, E)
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
	Fn1418(m, o, 0, E, ad, o)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn6967(m, 16832027, 2, cn)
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
	eM = Fn7128(m, a0, al, am, a6, a7, a7, a7, am)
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
	e3 = Fn7129(m, T)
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
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn6967(m, 16832027, 2, cI)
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
	fx = Fn7128(m, bg, at, bb, bc, au, au, au, au)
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
	cT = *(*int32)(unsafe.Add(a, _consts[26]))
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
	f0 = Fn5994(m, d, c)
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
	gq = Fn4253(m, Z, aB)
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
	gv = Fn4254(m, F)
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
	Fn1830(m, by, aB, 16836136)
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
	g5 = Fn7002(m, aH, bF, bG, bH, c4)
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
	hl = Fn1615(m, aJ, d, aK)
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
	Fn2103(m, bN, bM, bO, bP, G)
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
func Fn2187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = U
	aR = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	aS = Fn6940(m, aR)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + u
	V = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	o = aV
	goto l
m:
	Z = 0
	m.StepsLeft = b - 1
	Fn2345(m, o, 16949934, Z)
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
	q = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bN = Fn7121(m, r, G, H, I, J, O, Q)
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
func Fn2325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bQ, bR, bS, bT, bU, f, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, h, D, x, y, aW, Q, R, S, z, H, I, v, b7 int32
	var b8, b9, ca, cb, cc, cd, i, ce, J, cf, cg, aX, aY, aZ, a0, E int32
	var aC, F, ch, T, ci, a1, aD, aE, aF, cj, a2, ck, cl, a3, U, cm int32
	var a4, cn, a5, co, a6, cp, cq, a7, aa, aG, a8, a9, cr, V, K, ab int32
	var ac, d, cs, ba, aH, aI, ct, cu, bb, cv, bc, aJ, c, cw, bd, be int32
	var bf, cx, bg, ad, ae, cy, bh, cz, cA, cB, cC, cD, bi, cE, cF, af int32
	var bj, cG, cH, cI, cJ, cK, cL, cM, bk, cN, cO, aK, cP, bl, cQ, cR int32
	var bm, cS, cT, cU, cV, cW, cX, cY, bn, cZ, c0, c1, bo, c2, e, c3 int32
	var c4, ag, c5, c6, c7, bp, c8, bq, br, bs, bt, A, B, C, bu, w int32
	var bv, c9, bw, ah, ai, da, bx, by, db, bz, bA, bB, aj, L, N, dc int32
	var aL, aM, dd, de, aN, df, ak, O, dg, bC, al, dh, di, dj, am, dk int32
	var aO, dl, dm, dn, do, dp, aP, dq, dr, ds, W, bD, bE, dt, du, dv int32
	var dw, dx, dy, dz, bF, dA, bG, dB, an, ao, dC, bH, aQ, dD, dE, G int32
	var dF, aR, bI, dG, bJ, bK, dH, dI, dJ, dK, dL, dM, aS, dN, dO, dP int32
	var bL, dQ, ap, dR, dS, dT, X, Y, aT, P, dU, aq, bM, dV, dW, bN int32
	var ar, aU, bO, bP, dX, as, at, dY, dZ, d0, aV, d1, Z, au, av, aw int32
	var ax, ay, az, aA, aB, d2, d3, d4, j, k, l, n, o, p, q, r int32
	var s, t, d5, d6, d7, d8, d9, ea, g, eb, ec, ed int32
	u = 0
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	h = l0
	D = l1
	x = l2
	y = l3
	aW = u
	Q = u
	R = u
	S = u
	z = u
	H = u
	I = u
	v = u
k:
	b7 = m.G1
	if b7 == 2 {
		goto l
	}
	i = u
m:
	ce = m.G1
	if ce != 0 {
		goto n
	}
	J = base.B2i32(h == 0)
o:
	cf = m.G1
	if cf == 0 {
		goto p
	}
	a0 = J
	E = Q
	aC = R
	F = S
q:
	ch = m.G1
	if ch == 0 {
		goto r
	}
	aE = a0
	aF = aC
s:
	cj = m.G1
	a2 = 0
	if base.B2i32(cj == a2)|base.B2i32(i == a2) != 0 {
		goto t
	}
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	a3 = aE
	U = aF
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	K = h
	ab = a3
	ac = H
	d = I
y:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	aI = ab
A:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	bc = ac
C:
	aJ = aI
	c = bc
e:
	cw = m.G1
	if cw == 0 {
		goto D
	}
	ad = K
	ae = aJ
E:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	e = z
G:
	c3 = m.G1
	if c3 == 0 {
		goto H
	}
	ag = ad
I:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	bp = ag
K:
	c8 = m.G1
	if c8 == 0 {
		goto L
	}
	br = bp
	bs = ae
	bt = U
	A = v
M:
	B = br
	C = bs
	bu = E
	w = bt
	bv = F
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = m.G1
	if c9 == 0 {
		goto O
	}
	ah = bu
	ai = bv
P:
	da = m.G1
	if da == 0 {
		goto Q
	}
	aj = B
	L = ah
	N = ai
R:
	dc = m.G1
	if dc == 0 {
		goto S
	}
	aM = aj
T:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 4) != 0 {
		goto U
	}
V:
	aN = aM
f:
	df = m.G1
	if df == 0 {
		goto W
	}
	ak = aN
	O = C
X:
	dg = m.G1
	if dg == 0 {
		goto Y
	}
	al = ak
Z:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(i == 5) != 0 {
		goto aa
	}
ab:
	dj = m.G1
	if dj == 0 {
		goto ac
	}
	am = al
ad:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(i == 6) != 0 {
		goto ae
	}
	ap = am
af:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 7) != 0 {
		goto ag
	}
ah:
	dT = m.G1
	if dT == 0 {
		goto ai
	}
	X = ap
	Y = O
	aT = L
	P = N
g:
	dU = m.G1
	if dU == 0 {
		goto aj
	}
	at = aT
ak:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 8) != 0 {
		goto al
	}
	aV = at
am:
	d1 = m.G1
	if d1 == 0 {
		goto an
	}
	Z = X
	au = Y
	av = aV
	aw = w
	ax = P
	ay = e
	az = c
	aA = d
	aB = A
b:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 9) != 0 {
		goto ao
	}
ap:
	d4 = m.G1
	if d4 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 48
	bU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = bV
	D = b6
	x = bW
	y = bX
	aW = bY
	Q = bZ
	R = b0
	S = b1
	z = b2
	H = b4
	I = b3
	v = b5
	goto k
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = t
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = s
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 48
	m.StepsLeft = b
	return 0
l:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	i = cd
	goto m
n:
	J = aW
	goto o
p:
	if J != 0 {
		Z = h
		au = J
		av = Q
		aw = R
		ax = S
		ay = z
		az = H
		aA = I
		aB = v
		goto b
	}
	if h&3 != 0 {
		Z = h
		au = J
		av = Q
		aw = R
		ax = S
		ay = z
		az = H
		aA = I
		aB = v
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if cg&31 != 12 {
		Z = h
		au = J
		av = Q
		aw = R
		ax = S
		ay = z
		az = H
		aA = I
		aB = v
		goto b
	}
	aX = h + 16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = aY & -2
	a0 = aX
	E = aZ
	aC = aZ
	F = aY
	goto q
r:
	T = aC
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = base.B2i32(T == 17889304)
	if T == 17889304 {
		a3 = ci
		U = T
		goto w
	}
	a1 = T + 52
	aD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if aD != 0 {
		T = aD
		goto ar
	}
	aE = a1
	aF = aD
	goto s
t:
	m.StepsLeft = b - 1
	Fn2371(m, E, 17889304)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		j = h
		k = aE
		l = E
		n = aF
		o = F
		p = z
		q = H
		r = I
		s = v
		t = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a4 = h + 20
	if F&1 != 0 {
		goto as
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cn
at:
	co = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a6&8192 != 0 {
		goto au
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x+20)))
	cq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	a7 = cp
	aa = cq
av:
	aG = 2
	if aa == 0 {
		V = aG
		goto c
	}
	if y < 0 {
		goto aw
	}
	if aa <= y {
		V = aG
		goto c
	}
	a9 = y
ax:
	cr = *(*int32)(unsafe.Add(a, uint32(a7+a9<<2)))
	V = cr
c:
	K = V
	ab = base.B2i32(V == 2)
	ac = 0
	d = co
	goto y
as:
	a5 = a4
	goto at
au:
	a7 = x + 12
	aa = int32(uint32(a6)>>15) & 127
	goto av
aw:
	a8 = aa + y
	if 0 <= a8 {
		a9 = a8
		goto ax
	}
	V = aG
	goto c
z:
	if ab != 0 {
		aJ = ab
		c = ac
		goto e
	}
	ba = 0
	aH = base.B2i32(K&1 == ba)
	if aH != ba {
		aI = aH
		goto A
	}
	aJ = aH
	c = K >> 1
	goto e
B:
	m.StepsLeft = b - 1
	cu = Fn4254(m, K)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cv = m.G1
	if cv == bb {
		j = K
		k = aI
		l = E
		n = U
		o = F
		p = z
		q = ac
		r = d
		s = v
		t = bb
		goto a
	}
	bc = cu
	goto C
D:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	be = 0
	bf = base.B2i32(bd&8192 == be)
	if bf == be {
		goto ay
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bg = cx
az:
	ad = bg + 1
	ae = bf
	goto E
ay:
	bg = int32(uint32(bd)>>15) & 127
	goto az
F:
	bh = 0
	cz = m.G1
	if cz == 2 {
		goto aA
	}
	af = ad
	bj = bh
aB:
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	bk = bh
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	aK = bj
aF:
	cP = m.G1
	bl = 0
	if base.B2i32(cP == bl)|base.B2i32(bk == bl) != 0 {
		goto aG
	}
	bm = af
aH:
	cS = m.G1
	if cS == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c2 = m.G1
	if c2 == 1 {
		j = ad
		k = ae
		l = E
		n = U
		o = F
		p = z
		q = c
		r = d
		s = v
		t = 2
		goto a
	}
	e = bo
	goto G
aA:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(bi)))
	cF = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	af = cE
	bj = cF
	goto aB
aJ:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = af
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aK
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	bo = 0
	goto h
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	bk = cM
	goto aD
aE:
	cO = *(*int32)(unsafe.Add(a, _consts[40]))
	aK = cO
	goto aF
aG:
	m.StepsLeft = b - 1
	cQ = Fn1414(m, aK, af)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aJ
	}
	bm = cQ
	goto aH
aI:
	bo = bm
	goto h
H:
	c4 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ag = c4
	goto I
J:
	m.StepsLeft = b - 1
	c6 = Fn1428(m, e, ag)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		j = ag
		k = ae
		l = E
		n = U
		o = F
		p = e
		q = c
		r = d
		s = v
		t = 3
		goto a
	}
	bp = c6
	goto K
L:
	bq = 0
	br = bq
	bs = d + 12
	bt = bq
	A = d + 20
	goto M
O:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = bw
	ai = bw & 8192
	goto P
Q:
	if ai == 0 {
		goto aK
	}
	bz = base.B2i32(uint32(B) < uint32(int32(uint32(ah)>>15)&127))
	if uint32(B) < uint32(int32(uint32(ah)>>15)&127) {
		X = B
		Y = C
		aT = bz
		P = C
		goto g
	}
	bA = bz
	bB = C
aL:
	*(*int32)(unsafe.Add(a, uint32(D+8))) = e
	aj = base.B2i32(e == 0)
	L = bA
	N = bB
	goto R
aK:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	by = base.B2i32(bx <= B)
	if bx <= B {
		bA = by
		bB = ai
		goto aL
	}
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	X = B
	Y = C
	aT = by
	P = db
	goto g
S:
	if aj != 0 {
		aN = aj
		goto f
	}
	aL = e & 3
	if aL != 0 {
		aN = aL
		goto f
	}
	aM = aL
	goto T
U:
	m.StepsLeft = b - 1
	Fn2819(m, D, e)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = aM
		k = C
		l = L
		n = w
		o = N
		p = e
		q = c
		r = d
		s = A
		t = 4
		goto a
	}
	goto V
W:
	ak = c + 1
	O = base.B2i32(c+1073741825 < 0)
	goto X
Y:
	if O != 0 {
		am = ak
		goto ad
	}
	bC = 1
	al = ak<<(uint(bC)%32) | bC
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1426(m, x, y, al)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		j = al
		k = O
		l = L
		n = w
		o = N
		p = e
		q = c
		r = d
		s = A
		t = 5
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b
	return D
ae:
	aO = 0
	dl = m.G1
	if dl == 2 {
		goto aM
	}
	W = am
	bD = aO
	bE = aO
aN:
	dt = m.G1
	if dt == 2 {
		goto aO
	}
	bF = aO
aP:
	dA = m.G1
	if dA == 0 {
		goto aQ
	}
	an = bD
	ao = bE
aR:
	dC = m.G1
	bH = 0
	if base.B2i32(dC == bH)|base.B2i32(bF == bH) != 0 {
		goto aS
	}
	G = an
aT:
	dF = m.G1
	if dF == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dQ = m.G1
	if dQ == 1 {
		j = am
		k = O
		l = L
		n = w
		o = N
		p = e
		q = c
		r = d
		s = A
		t = 6
		goto a
	}
	ap = bL
	goto af
aM:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aP)))
	dr = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	W = dq
	bD = dr
	bE = ds
	goto aN
aV:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = W
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = ao
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	bL = 0
	goto i
aO:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bF = dz
	goto aP
aQ:
	bG = W >> 31
	dB = *(*int32)(unsafe.Add(a, _consts[42]))
	an = dB
	ao = bG ^ W - bG
	goto aR
aS:
	aQ = 1
	m.StepsLeft = b - 1
	dD = Fn1604(m, an, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == aQ {
		goto aV
	}
	G = dD
	goto aT
aU:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if aR&16384 != 0 {
		goto aW
	}
	dG = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = ao
	bJ = aR
	bK = 1
aX:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = bK
	if W < 0 {
		goto aY
	}
aZ:
	bL = G
	goto i
aW:
	bI = aR&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	bJ = bI
	bK = ao
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ & -8193
	goto aZ
ag:
	m.StepsLeft = b - 1
	Fn1426(m, x, y, ap)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		j = ap
		k = O
		l = L
		n = w
		o = N
		p = e
		q = c
		r = d
		s = A
		t = 7
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b
	return D
aj:
	aq = *(*int32)(unsafe.Add(a, uint32(w+P)))
	bM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bM&8192 != 0 {
		goto a0
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	dW = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	bN = dV
	ar = dW
a1:
	aU = 2
	if ar == 0 {
		as = aU
		goto d
	}
	if c < 0 {
		goto a2
	}
	if ar <= c {
		as = aU
		goto d
	}
	bP = c
a3:
	dX = *(*int32)(unsafe.Add(a, uint32(bN+bP<<2)))
	as = dX
d:
	at = as
	goto ak
a0:
	bN = aq + 12
	ar = int32(uint32(bM)>>15) & 127
	goto a1
a2:
	bO = ar + c
	if 0 <= bO {
		bP = bO
		goto a3
	}
	as = aU
	goto d
al:
	m.StepsLeft = b - 1
	dZ = Fn1428(m, e, at)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = X
		k = Y
		l = at
		n = w
		o = P
		p = e
		q = c
		r = d
		s = A
		t = 8
		goto a
	}
	aV = dZ
	goto am
an:
	B = X + 1
	C = Y
	bu = aV
	w = w + 4
	bv = P
	goto N
ao:
	m.StepsLeft = b - 1
	Fn2372(m, Z, 16778228)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		j = Z
		k = au
		l = av
		n = aw
		o = ax
		p = ay
		q = az
		r = aA
		s = aB
		t = 9
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aT = 16972638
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
	eo = Fn5912(m, 120)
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
	Fn5799(m, D, aZ, aT, al)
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
	e2 = Fn5002(m)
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
	fd = Fn8174(m, aq, a5, V, ap)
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
	fj = Fn7065(m, a8, a9, cB, ba)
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
	fy = Fn5990(m, J, E)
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
	as = 16976655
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
	fX = *(*int32)(unsafe.Add(a, _consts[26]))
	bj = fX
	goto bu
bv:
	cU = 0
	m.StepsLeft = b - 1
	fZ = Fn5906(m, bj, as, bi, cU)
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
	bm = 16956693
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
	gz = Fn5794(m, bl, bm, X)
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
	bq = 16976198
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
	g7 = Fn5794(m, bp, bq, Y)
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
	hG = Fn5002(m)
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
	hR = Fn8174(m, aC, by, ac, aB)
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
	hX = Fn7065(m, bB, bC, di, bD)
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
	ic = Fn5990(m, J, Z)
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
func Fn2471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cK, cL, cM, cN, cO, n, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var g, s, ar, as, bp, bq, H, A, w, cY, cZ, c0, c1, c2, c3, c4 int32
	var f, c5, c6, x, br, bs, c7, at, c, c8, bt, I, c9, da, db, dc int32
	var dd, J, de, df, dg, dh, e, bu, au, B, di, dj, dk, dl, dm, dn int32
	var do, K, dp, L, dq, dr, bv, N, O, ds, bw, dt, du, o, dv, P int32
	var dw, dx, bx, Q, R, dy, dz, by, dA, bz, dB, dC, bA, bB, bC, bD int32
	var bE, dD, bF, bG, bH, bI, dE, dF, av, dG, dH, dI, aw, ax, ay, az int32
	var aA, dJ, dK, dL, dM, dN, dO, S, dP, dQ, dR, bJ, dS, T, dT, dU int32
	var U, dV, dW, dX, dY, dZ, aB, d0, d1, d2, bK, aC, aD, d3, V, d4 int32
	var d5, d6, d7, d8, d9, ea, aE, eb, bL, ec, ed, aF, ee, bM, aG, aH int32
	var ef, eg, eh, ei, ej, W, ek, el, bN, em, bO, bP, en, bQ, bR, bS int32
	var bT, eo, ep, eq, er, es, et, aI, eu, ev, ew, bU, bV, ex, aJ, ey int32
	var aK, ez, aL, C, eA, eB, eC, D, eD, eE, bW, eF, X, Y, eG, eH int32
	var eI, bX, eJ, aM, eK, Z, bY, eL, bZ, aN, b0, eM, b1, b2, eN, b3 int32
	var aO, aa, aP, t, u, eO, eP, eQ, r, eR, eS, eT, eU, eV, eW, eX int32
	var b4, eY, eZ, d, b5, e0, e1, aQ, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var b6, fa, b7, fb, aR, fc, b8, fd, fe, ff, fg, fh, fi, fj, b9, fk int32
	var fl, fm, ca, fn, aS, fo, ab, fp, fq, ac, fr, E, fs, ft, fu, fv int32
	var fw, ad, fx, fy, fz, fA, ae, cb, cc, cd, fB, fC, fD, fE, fF, fG int32
	var fH, ce, fI, fJ, cf, cg, ch, ci, fK, cj, ck, cl, fL, fM, fN, aT int32
	var cm, aU, aV, aW, cn, co, aX, fO, cp, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, af, fX, fY, fZ, cq, f0, aY, f1, cr, f2, cs, ct, cu, aZ, a0 int32
	var f3, f4, f5, a1, f6, cv, a2, f7, f8, ag, f9, ga, ah, gb, a3, gc int32
	var gd, ge, gf, gg, ai, gh, gi, gj, gk, y, aj, cw, cx, gl, gm, gn int32
	var gp, gq, gr, gs, ak, gt, gu, a4, gv, F, z, al, gw, cy, gx, cz int32
	var a5, gy, gz, a6, gA, cA, gB, am, gC, an, gD, gE, cB, p, gF, a7 int32
	var a8, gG, gH, cC, cD, gI, a9, ba, gJ, gK, gL, cE, bb, gM, bc, bd int32
	var be, bf, gN, gO, gP, gQ, gR, gS, ao, gT, gU, gV, cF, gW, bg, gX int32
	var cG, gY, gZ, bh, g0, g1, g2, g3, g4, g5, bi, bj, bk, bl, g6, g7 int32
	var g8, g9, ha, ap, hb, bm, hc, cH, bn, bo, cI, hd, G, he, hf, aq int32
	var hg, cJ, hh, hi, hj, hk, h, i, j, k, l, hl, hm, hn, ho, hp int32
	var hq, q, hr, hs, ht int32
	v = 0
	cK = m.G1
	if cK == 2 {
		goto r
	}
	g = l0
	s = l1
	ar = l2
	as = l3
	bp = v
	bq = v
	H = v
	A = v
	w = v
s:
	cY = m.G1
	if cY == 2 {
		goto t
	}
	f = v
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	at = bp
	c = bq
w:
	c8 = m.G1
	bt = 0
	if base.B2i32(c8 == bt)|base.B2i32(f == bt) != 0 {
		goto x
	}
	T = at
y:
	dT = m.G1
	if dT == 0 {
		goto z
	}
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	aJ = T
C:
	ey = m.G1
	if ey == 0 {
		goto D
	}
	aL = aJ
	C = H
E:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	D = aL
G:
	eD = m.G1
	if eD == 0 {
		goto H
	}
	X = D
	Y = A
I:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	bX = X
K:
	eJ = m.G1
	if eJ != 0 {
		goto L
	}
	aM = base.B2i32(s == 2)
M:
	eK = m.G1
	if eK == 0 {
		goto N
	}
	aa = aM
	aP = C
	t = Y
	u = w
O:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
	r = aP
Q:
	eR = m.G1
	if eR == 0 {
		goto R
	}
S:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
	aS = aa
U:
	fo = m.G1
	if fo != 0 {
		goto V
	}
	ab = base.B2i32(aS == 0)
W:
	fp = m.G1
	if fp == 0 {
		goto X
	}
	ac = ab
Y:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
	aY = ac
aa:
	f1 = m.G1
	if f1 == 0 {
		cv = aY
		a2 = r
		goto ab
	}
	cr = aY
ac:
	f2 = m.G1
	if f2 == 0 {
		goto ad
	}
	aZ = cr
	a0 = r
ae:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	a1 = aZ
ag:
	f6 = m.G1
	if f6 == 0 {
		goto ah
	}
ai:
	cv = a1
	a2 = a0
ab:
	f7 = m.G1
	if f7 == 0 {
		goto aj
	}
	ag = cv
ak:
	f9 = m.G1
	if f9 == 0 {
		goto al
	}
	ah = ag
am:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
	bg = ah
ao:
	gX = m.G1
	if gX == 0 {
		goto ap
	}
aq:
	cG = bg
ar:
	gY = m.G1
	if gY == 0 {
		goto as
	}
	bh = cG
at:
	g0 = m.G1
	if g0 == 0 {
		goto au
	}
	bi = bh
	bj = a2
	bk = t
	bl = u
av:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
h:
	g8 = m.G1
	if g8 == 0 {
		goto ax
	}
i:
	hk = m.G1
	if hk == 0 {
		goto ay
	}
az:
	m.StepsLeft = b
	return
r:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 36
	cO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(n)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = cP
	s = cX
	ar = cQ
	as = cR
	bp = cS
	bq = cT
	H = cU
	A = cV
	w = cW
	goto s
a:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = l
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = k
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 36
	m.StepsLeft = b
	return
t:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto u
v:
	c6 = m.G0
	x = c6 + -64
	m.G0 = x
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	*(*uint8)(unsafe.Add(a, uint32(x)+63)) = uint8(br)
	bs = 10
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = bs
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+55)) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = bs
	at = br
	c = x
	goto w
x:
	I = 0
	c9 = m.G1
	if c9 == 2 {
		goto aA
	}
	e = 1
	bu = I
	au = I
	B = I
aB:
	di = m.G1
	if di == 2 {
		goto aC
	}
	K = I
aD:
	dp = m.G1
	if dp != 0 {
		goto aE
	}
	L = base.B2i32(e < 0)
aF:
	dq = m.G1
	if dq == 0 {
		goto aG
	}
	N = L
	O = au
aH:
	ds = m.G1
	bw = 0
	if base.B2i32(ds == bw)|base.B2i32(K == bw) != 0 {
		goto aI
	}
	o = N
aJ:
	dv = m.G1
	if dv == 0 {
		goto aK
	}
	P = O
aL:
	dw = m.G1
	if dw == 0 {
		goto aM
	}
	Q = P
	R = B
aN:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(K == 1) != 0 {
		goto aO
	}
	bz = e
aP:
	dB = m.G1
	if dB == 0 {
		goto aQ
	}
	bB = bz
aR:
	bC = bB
	bD = Q
	bE = R
aS:
	dD = m.G1
	if dD == 0 {
		goto aT
	}
	bF = bC
	bG = o
	bH = bD
	bI = bE
aU:
	dE = m.G1
	if dE == 0 {
		goto aV
	}
	av = bF
aW:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(K == 2) != 0 {
		goto aX
	}
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dS = m.G1
	if dS == 1 {
		h = at
		i = H
		j = A
		k = w
		l = 0
		goto a
	}
	T = bJ
	goto y
aA:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	df = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e = de
	bu = dh
	au = df
	B = dg
	goto aB
c:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aA
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aw
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = az
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	bJ = 0
	goto j
aC:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	K = do
	goto aD
aE:
	L = bu
	goto aF
aG:
	if L != 0 {
		bF = e
		bG = L
		bH = au
		bI = B
		goto aU
	}
	dr = *(*int32)(unsafe.Add(a, _consts[49]))
	if 4 < uint32(e) {
		goto k
	}
	if uint32(e) <= 2 {
		goto k
	}
	bv = e<<3 + 20
a0:
	N = dr
	O = bv
	goto aH
k:
	bv = 40
	goto a0
aI:
	m.StepsLeft = b - 1
	dt = Fn2815(m, N, 8, O)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aw = e
		ax = N
		ay = O
		az = B
		aA = 0
		goto c
	}
	o = dt
	goto aJ
aK:
	*(*int64)(unsafe.Add(a, uint32(o+12))) = 2
	P = base.B2i32(uint32(e) < 5)
	goto aL
aM:
	if P != 0 {
		bC = e
		bD = P
		bE = B
		goto aS
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	if dx&16777216 != 0 {
		goto a1
	}
	bx = 17891680
a2:
	Q = o + 16
	R = bx
	goto aN
a1:
	bx = 17891568
	goto a2
aO:
	m.StepsLeft = b - 1
	dz = Fn5804(m, Q, R, e)
	a = m.M
	b = m.StepsLeft
	by = 1
	dA = m.G1
	if dA == by {
		aw = e
		ax = o
		ay = Q
		az = R
		aA = by
		goto c
	}
	bz = dz
	goto aP
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = dC | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	bB = bA
	goto aR
aT:
	bJ = o
	goto j
aV:
	dF = *(*int32)(unsafe.Add(a, _consts[11]))
	av = dF
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16936201, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		aw = av
		ax = bG
		ay = bH
		az = bI
		aA = 2
		goto c
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	goto A
B:
	U = 0
	dV = m.G1
	if dV == 2 {
		goto a3
	}
	bK = U
	aC = U
	aD = U
a4:
	d3 = m.G1
	if d3 != 0 {
		goto a5
	}
	V = 0
a6:
	d4 = m.G1
	if d4 == 2 {
		goto a7
	}
	aE = U
a8:
	eb = m.G1
	bL = 0
	if base.B2i32(eb == bL)|base.B2i32(aE == bL) != 0 {
		goto a9
	}
	aF = aC
ba:
	ee = m.G1
	if ee == 0 {
		goto bb
	}
	aG = aF
	aH = aD
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
	W = V
be:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(aE == 1) != 0 {
		goto bf
	}
	bO = W
bg:
	bP = bO
bh:
	en = m.G1
	if en == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bV = 1
	ex = m.G1
	if ex == bV {
		h = T
		i = H
		j = A
		k = w
		l = bV
		goto a
	}
	aJ = bU
	goto C
a3:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bK = d0
	aC = d2
	aD = d1
	goto a4
m:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bT
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bS
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 12
	bU = 0
	goto l
a5:
	V = bK
	goto a6
a7:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aE = ea
	goto a8
a9:
	m.StepsLeft = b - 1
	ec = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bQ = V
		bR = aC
		bS = aD
		bT = 0
		goto m
	}
	aF = ec
	goto ba
bb:
	bM = *(*int32)(unsafe.Add(a, _consts[64]))
	aG = base.B2i32(aF == bM)
	aH = bM
	goto bc
bd:
	if aG == 0 {
		goto bj
	}
bk:
	ei = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	ej = Fn8166(m, ei)
	a = m.M
	b = m.StepsLeft
	W = ej
	goto be
bj:
	eg = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+8)))
	if 0 <= eh {
		bP = V
		goto bh
	}
	goto bk
bf:
	m.StepsLeft = b - 1
	el = Fn8082(m, W)
	a = m.M
	b = m.StepsLeft
	bN = 1
	em = m.G1
	if em == bN {
		bQ = W
		bR = aG
		bS = aH
		bT = bN
		goto m
	}
	bO = el
	goto bg
bi:
	bU = bP
	goto l
D:
	if aJ != 0 {
		goto bl
	}
	aK = 0
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	ez = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aL = aK
	C = ez
	goto E
bl:
	aK = 6
	goto bm
F:
	m.StepsLeft = b - 1
	eB = Fn6292(m, 16792331, 9)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		h = aL
		i = C
		j = A
		k = w
		l = 2
		goto a
	}
	D = eB
	goto G
H:
	if D&1 != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	eE = Fn6298(m, D)
	a = m.M
	b = m.StepsLeft
	bW = eE
bo:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = bW
	Y = eF
	goto I
bn:
	bW = D<<8 | 14
	goto bo
J:
	m.StepsLeft = b - 1
	eH = Fn3127(m, C, X, Y)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		h = X
		i = C
		j = Y
		k = w
		l = 3
		goto a
	}
	bX = eH
	goto K
L:
	aM = bX
	goto M
N:
	if aM != 0 {
		goto i
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(g+84))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	bY = 12
	eL = *(*int32)(unsafe.Add(a, uint32(g+bY)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eL
	bZ = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(bZ+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	eM = *(*int32)(unsafe.Add(a, uint32(bZ+bY)))
	b1 = base.B2i32(b0 != eM)
	if b1 == Z {
		goto bp
	}
	b3 = b1
	aO = Z
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	aa = b3
	aP = aO
	t = aN
	u = b0
	goto O
bp:
	b2 = aN + 48
	eN = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = b2
	aO = eN
	goto bq
P:
	m.StepsLeft = b - 1
	eP = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		h = aa
		i = aP
		j = t
		k = u
		l = 4
		goto a
	}
	r = eP
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	goto S
T:
	eT = m.G1
	if eT == 2 {
		goto br
	}
	d = r
	b5 = 0
bs:
	e0 = m.G0
	e1 = m.G1
	if e1 != 0 {
		goto bt
	}
	aQ = e0
bu:
	e2 = m.G1
	e3 = m.G1
	if e3 == 2 {
		goto bv
	}
	b6 = 0
bw:
	if base.B2i32(e2 == 0)|base.B2i32(b6 == 0) != 0 {
		goto bx
	}
	b8 = d
by:
	fd = m.G1
	if fd == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fn = m.G1
	if fn == 1 {
		h = aa
		i = r
		j = t
		k = u
		l = 5
		goto a
	}
	aS = ca
	goto U
bA:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = d
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aQ
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	ca = 0
	goto n
br:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 8
	eX = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(b4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	d = eY
	b5 = eZ
	goto bs
bt:
	aQ = b5
	goto bu
bv:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	b6 = e9
	goto bw
bx:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	switch fa {
	case 0:
		goto bB
	case 1:
		goto bC
	default:
	case 3:
		goto bD
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fc = m.G1
	if fc == 1 {
		goto bA
	}
	b8 = aR
	goto by
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[71])) = d
	m.StepsLeft = b - 1
	Fn8223(m, d)
	a = m.M
	b = m.StepsLeft
	aR = -1
	goto d
bD:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = 2
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	aR = fb
	goto d
bC:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = 2
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = b7
	aR = b7
	goto d
bz:
	m.G0 = aQ
	ca = b8
	goto n
V:
	ab = aS
	goto W
X:
	if ab != 0 {
		cr = ab
		goto ac
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ac = fq
	goto Y
Z:
	E = 0
	fs = m.G1
	if fs == 2 {
		goto bE
	}
	ae = ac
	cb = E
	cc = E
	cd = E
bF:
	fB = m.G1
	if fB == 2 {
		goto bG
	}
	ce = E
bH:
	fI = m.G1
	fJ = m.G1
	if fJ != 0 {
		goto bI
	}
	cf = 12
	cg = *(*int32)(unsafe.Add(a, uint32(ae+cf)))
	ch = 16
	ci = cg + ch
	fK = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+ch)))
	fL = *(*int32)(unsafe.Add(a, uint32(cl+44)))
	fM = *(*int32)(unsafe.Add(a, uint32(ck+cf)))
	if fL == fM {
		goto bJ
	}
	aT = cj
bK:
	cm = *(*int32)(unsafe.Add(a, uint32(cg+20)))
	aU = fK
	aV = cm
	aW = aT
	cn = base.B2i32(aT == cm)
bL:
	if cn != 0 {
		goto bM
	}
	co = 1
bN:
	aX = 0
	fO = m.G1
	if base.B2i32(fO == aX)|base.B2i32(ce == aX) != 0 {
		goto bO
	}
	cp = aX
bP:
	if cp != 0 {
		goto bQ
	}
bR:
	fQ = m.G1
	if fQ == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f0 = m.G1
	if f0 == 1 {
		h = ac
		i = r
		j = t
		k = u
		l = 6
		goto a
	}
	aY = cq
	goto aa
bE:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 16
	fw = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	fy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = fx
	cb = fA
	cc = fy
	cd = fz
	goto bF
bT:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aU
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	cq = 0
	goto o
bG:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	ce = fH
	goto bH
bI:
	aU = cb
	aV = cc
	aW = cd
	cn = E
	goto bL
bJ:
	fN = *(*int32)(unsafe.Add(a, uint32(cl+48)))
	aT = fN
	goto bK
bM:
	co = fI
	goto bN
bO:
	cp = co
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn7443(m, aV, aW)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bT
	}
	goto bR
bS:
	cq = aU
	goto o
ad:
	cs = 12
	ct = g + cs
	cu = c + cs
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	aZ = ct
	a0 = cu
	goto ae
af:
	m.StepsLeft = b - 1
	f4 = Fn2378(m, s)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		h = aZ
		i = a0
		j = t
		k = u
		l = 7
		goto a
	}
	a1 = f4
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a1
	goto ai
aj:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ag = base.B2i32(f8 != 10)
	goto ak
al:
	if ag != 0 {
		cG = ag
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	ga = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ah = ga
	goto am
an:
	a3 = 0
	gc = m.G1
	if gc == 2 {
		goto bU
	}
	y = s
	aj = ah
	cw = a3
	cx = a3
bV:
	gl = m.G1
	if gl == 2 {
		goto bW
	}
	ak = a3
bX:
	gt = m.G1
	if gt == 0 {
		goto bY
	}
	F = aj
	z = cw
	al = cx
bZ:
	gw = m.G1
	if F != 0 {
		goto b0
	}
	cy = 1
b1:
	if cy != 0 {
		goto b2
	}
	cA = F
b3:
	gB = m.G1
	if gB != 0 {
		goto b4
	}
	am = al + 12
b5:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(ak == 1) != 0 {
		goto b6
	}
	cB = am
b7:
	p = cB
b8:
	gF = m.G1
	if gF == 0 {
		goto b9
	}
	a7 = y
	a8 = z
ca:
	gG = m.G1
	if gG == 0 {
		goto cb
	}
	ba = a7
cc:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(ak == 2) != 0 {
		goto cd
	}
	cE = ba
ce:
	bb = cE
p:
	gM = m.G1
	if gM == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gW = m.G1
	if gW == 1 {
		h = ah
		i = a2
		j = t
		k = u
		l = 8
		goto a
	}
	bg = cF
	goto ao
bU:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 16
	gg = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(ai)))
	gi = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = gh
	aj = gk
	cw = gi
	cx = gj
	goto bV
e:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = bf
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = al
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 16
	cF = 0
	goto q
bW:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	ak = gs
	goto bX
bY:
	gu = m.G0
	a4 = gu - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = aj
	gv = *(*int32)(unsafe.Add(a, _consts[72]))
	F = base.B2i32(aj != 2)
	z = gv
	al = a4
	goto bZ
b0:
	cy = gw
	goto b1
b2:
	gx = m.G1
	cz = 0
	if base.B2i32(gx == cz)|base.B2i32(ak == cz) != 0 {
		goto cg
	}
	a6 = F
ch:
	gA = m.G1
	if gA == 0 {
		p = a6
		goto b8
	}
	cA = a6
	goto b3
cg:
	a5 = 0
	m.StepsLeft = b - 1
	gy = Fn7115(m, y, z, a5, a5)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		bc = y
		bd = F
		be = z
		bf = a5
		goto e
	}
	a6 = gy
	goto ch
b4:
	am = cA
	goto b5
b6:
	an = 1
	m.StepsLeft = b - 1
	gD = Fn7112(m, y, z, an, am, an)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == an {
		bc = y
		bd = am
		be = z
		bf = an
		goto e
	}
	cB = gD
	goto b7
b9:
	a7 = 2
	a8 = base.B2i32(p == 10)
	goto ca
cb:
	if a8 != 0 {
		bb = a7
		goto p
	}
	gH = base.B2i32(p == 0)
	if p == 0 {
		a9 = gH
		goto f
	}
	cC = p & 3
	if cC != 0 {
		a9 = cC
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	gI = base.B2i32(cD&31 != 5)
	if cD&31 != 5 {
		a9 = gI
		goto f
	}
	bb = p
	goto p
f:
	ba = a9
	goto cc
cd:
	m.StepsLeft = b - 1
	gK = Fn5972(m, p)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		bc = ba
		bd = p
		be = a8
		bf = 2
		goto e
	}
	cE = gK
	goto ce
cf:
	m.G0 = al + 16
	cF = bb
	goto q
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bg
	goto aq
as:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	bh = gZ
	goto at
au:
	if bh != 0 {
		goto h
	}
	g1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(g1)
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bi = g5
	bj = g2
	bk = g3
	bl = g4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2466(m, s, bi, bj, ar, bk, bl, 0, as)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		h = bi
		i = bj
		j = bk
		k = bl
		l = 9
		goto a
	}
	goto h
ax:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(g9+12))) = ha
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hb = m.G0
	bm = hb - 16
	m.G0 = bm
	if ap == 0 {
		goto g
	}
	hc = *(*int32)(unsafe.Add(a, _consts[73]))
	if hc != 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn8210(m, ap)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = bm + 16
	*(*int32)(unsafe.Add(a, uint32(g+76))) = s
	cJ = g + 84
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	hj = hh | hi
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(hj)
	goto i
ci:
	cH = *(*int32)(unsafe.Add(a, _consts[60]))
	if cH == 0 {
		goto cj
	}
	G = cH
ck:
	if G == 0 {
		aq = G
		goto b
	}
	he = *(*int32)(unsafe.Add(a, _consts[61]))
	if he != 0 {
		aq = G
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(G+328)))
	m.StepsLeft = b - 1
	Fn2890(m, hf, ap)
	a = m.M
	b = m.StepsLeft
	goto g
b:
	m.StepsLeft = b - 1
	hg = Fn2800(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, hg, ap)
	a = m.M
	b = m.StepsLeft
	goto g
cj:
	bn = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = bn
	bo = 0
	if bn == bo {
		aq = bo
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	if cI == 0 {
		aq = bo
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	G = hd
	goto ck
ay:
	m.G0 = c - -64
	goto az
}
func Fn2551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var aG, q, aH, r, bu, bv, s, u, ew, cz, l, aI, ex, aJ, ey, ez int32
	var cA, aK, eA, aL, eB, aM, eC, cB, aN, eD, bw, I, cC, cD, cE, cF int32
	var bx, cG, cH, cI, by, cJ, cK, eE, ae, cL, bz, af, ag, eF, bA, cM int32
	var cN, ah, eG, cO, bB, cP, v, cQ, z, w, g, A, cR, cS, ai, aO int32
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
	aH = cc
	r = b7
	bu = ct
	bv = cu
	s = ca
	u = cb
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
	g = s
	A = u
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
	aB = g
	aC = A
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
	ca = eg
	cb = ef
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
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bj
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
		dQ = s
		dR = u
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
		aB = s
		aC = u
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
		aa = s
		ab = u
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
	af = Fn8209(m, bz)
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
		dJ = s
		dK = bz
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
	g = d + 1
	A = bz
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
		aa = s
		ab = u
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
		aa = s
		ab = u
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
		aB = s
		aC = u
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
	aa = s
	ab = u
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
	Fn8210(m, v)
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
	a8 = g
	a9 = A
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
	eL = Fn1959(m, aj, bv, ad)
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
		bj = g
		bk = A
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
	eS = Fn8202(m, dv)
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
	eU = Fn2551(m, v, cv, bs, bt, ad, cw)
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
		bj = g
		bk = A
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
	Fn8210(m, v)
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
	a8 = g
	a9 = A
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
	e7 = Fn1959(m, G, bv, ad)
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
	s = aa
	u = ab
	goto y
}
func Fn2570(m *base.Module, l0 int32) int32 {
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
	Fn5918(m, c)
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
	F = 17890832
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
	Fn2371(m, ac, F)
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
	Fn2372(m, v, az)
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
	bH = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn2819(m, c, h)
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
	bM = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn2345(m, ai, 16957885, ah)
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
	Fn2455(m, H)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[74]))
	aO = d1
	goto a9
ba:
	bR = 0
	m.StepsLeft = b - 1
	Fn2345(m, aO, 16778464, bR)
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
	ej = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(ej) <= uint32(R) {
		aV = al
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn2345(m, ak, 16958033, an)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bZ
	ew = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	m.StepsLeft = b - 1
	b0 = Fn6958(m, ew)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn2819(m, s, e)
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
		e1 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	e3 = Fn1604(m, aq, a5, a5)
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
	fj = *(*int32)(unsafe.Add(a, _consts[74]))
	as = fj
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2345(m, as, 16855784, d)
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
	fo = *(*int32)(unsafe.Add(a, _consts[74]))
	at = d + 16
	au = fo
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16957917, at)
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
	ft = *(*int32)(unsafe.Add(a, _consts[75]))
	bf = ft
	goto aB
aC:
	fv = m.G1
	if fv == 2 {
		goto bF
	}
	av = bf
	bg = 16815867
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
	fK = Fn2444(m, av, bg)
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
	Fn2474(m, bi)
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
func Fn2604(m *base.Module, l0 int32) int32 {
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
	dj = Fn8090(m, J, az)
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
	dn = Fn8069(m, ac, J)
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
		dB = *(*int32)(unsafe.Add(a, _consts[75]))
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
	dE = Fn8076(m, l, n, j, 0)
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
	dI = 18818292
	*(*int32)(unsafe.Add(a, _consts[75])) = 20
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
	dK = *(*int32)(unsafe.Add(a, _consts[75]))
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
	d5 = Fn1915(m, ag)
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
	ed = Fn1959(m, p, y, ag)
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
	eQ = Fn8090(m, N, aS)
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
	eU = Fn8069(m, al, N)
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
	e9 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	fc = Fn8076(m, l, n, j, 0)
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
	fg = 18818292
	*(*int32)(unsafe.Add(a, _consts[75])) = 20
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
	b2 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	fG = Fn1915(m, aq)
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
	fM = Fn1959(m, z, E, aq)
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
	gp = Fn8090(m, T, bd)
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
	gt = Fn8069(m, av, T)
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
	gI = *(*int32)(unsafe.Add(a, _consts[75]))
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
	gK = Fn8076(m, l, n, j, 0)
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
	*(*int32)(unsafe.Add(a, _consts[75])) = 20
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
func Fn2854(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cv, cw, cx, cy, cz, j, cA, cB, cC, cD, cE, c, a5, a6, a7 int32
	var H, cF, cG, cH, cI, cJ, cK, cL, g, cM, cN, a8, at, e, cO, au int32
	var I, a9, av, cP, J, aw, ax, ba, ay, az, aA, aB, aC, K, aD, aE int32
	var cQ, bb, y, cR, cS, cT, cU, cV, z, cW, cX, cY, cZ, c0, k, bc int32
	var bd, be, bf, c1, c2, c3, c4, c5, c6, c7, bg, c8, c9, bh, bi, bj int32
	var da, bk, db, bl, aF, A, L, dc, dd, aG, aH, de, bm, bn, df, dg int32
	var N, dh, bo, bp, di, bq, dj, dk, dl, br, bs, dm, dn, do, dp, dq int32
	var dr, ds, B, dt, du, dv, bt, dw, l, dx, bu, dy, O, P, dz, Q int32
	var dA, C, dB, dC, dD, dE, dF, R, dG, dH, dI, dJ, S, bv, bw, bx int32
	var dK, dL, dM, dN, dO, dP, dQ, by, dR, dS, aI, bz, bA, bB, bC, bD int32
	var dT, T, dU, bE, U, bF, V, dV, bG, dW, bH, bI, bJ, bK, bL, dX int32
	var aJ, aK, dY, bM, dZ, d0, d1, d2, d3, d4, d5, d6, W, d7, d8, d9 int32
	var bN, ea, eb, ec, bO, bP, X, ed, ee, Y, bQ, ef, eg, eh, ei, bR int32
	var D, ej, bS, bT, Z, ek, el, aL, em, bU, en, bV, aM, eo, ep, eq int32
	var er, es, et, aa, eu, ev, ew, ex, h, ab, ac, ad, ey, ez, eA, eB int32
	var eC, eD, eE, ae, eF, eG, bW, eH, eI, bX, eJ, eK, aN, eL, aO, eM int32
	var bY, eN, eO, af, eP, eQ, eR, bZ, eS, aP, aQ, eT, eU, eV, eW, eX int32
	var eY, ag, eZ, e0, e1, aR, e2, b0, e3, n, f, ah, ai, e4, aj, ak int32
	var e5, b1, e6, al, e7, e8, e9, fa, fb, b2, fc, fd, am, b3, fe, ff int32
	var fg, fh, fi, fj, fk, b4, fl, fm, b5, b6, fn, b7, b8, b9, fo, aS int32
	var fp, aT, fq, ca, cb, fr, fs, cc, ft, fu, fv, fw, fx, fy, fz, cd int32
	var fA, fB, fC, ce, fD, cf, aU, fE, aV, fF, fG, fH, fI, fJ, an, fK int32
	var fL, fM, fN, ao, o, aW, cg, fO, fP, fQ, fR, fS, fT, fU, ap, fV int32
	var fW, ch, p, fX, ci, fY, fZ, E, f0, aX, f1, cj, f2, ck, F, aq int32
	var aY, f3, f4, cl, f5, ar, f6, aZ, f7, f8, f9, cm, ga, gb, cn, a0 int32
	var gc, gd, ge, gf, co, cp, gg, a1, a2, a3, a4, gh, gi, gj, gk, gl int32
	var gm, as, gn, gp, gq, cq, gr, cr, cs, gs, q, r, s, t, u, gt int32
	var gu, gv, gw, gx, gy, v, gz, gA, gB int32
	var gC, i, gD, ct, cu, w, G, x int64
	_ = ee
	d = 0
	cv = m.G1
	if cv == 2 {
		goto o
	}
	c = l0
	a5 = d
	a6 = d
	a7 = d
	H = d
	i = 0
p:
	cF = m.G1
	if cF == 2 {
		goto q
	}
	g = d
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	at = a5
	e = a7
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	K = at
	aD = a6
	aE = H
v:
	cQ = m.G1
	bb = 0
	if base.B2i32(cQ == bb)|base.B2i32(g == bb) != 0 {
		goto w
	}
	l = aE
x:
	dx = m.G1
	if dx == 0 {
		goto y
	}
	O = K
	P = aD
z:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	Q = O
B:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	eb = m.G1
	if eb == 0 {
		goto E
	}
	bO = P
F:
	bP = Q
	X = bO
G:
	ed = m.G1
	if ed == 0 {
		goto H
	}
	Y = bP
	w = i
I:
	bQ = 1
	ef = m.G1
	if ef|Y == 0 {
		D = base.I32_wrap_i64(w)<<(uint(bQ)%32) | bQ
		goto J
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	bR = Y
L:
	D = bR
J:
	ej = m.G1
	if ej == 0 {
		goto M
	}
	aM = X
N:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	b0 = c
P:
	e3 = m.G1
	if e3 == 0 {
		cs = D
		goto Q
	}
	n = b0
	f = D
	ah = aM
	ai = l
	G = w
b:
	e4 = m.G1
	if e4 == 0 {
		goto R
	}
	aj = ah
	ak = ai
S:
	e5 = m.G1
	if ak != 0 {
		goto T
	}
	b1 = 1
U:
	if b1 != 0 {
		goto V
	}
	aU = aj
W:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
	cr = f
Y:
	cs = cr
Q:
	gs = m.G1
	if gs == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 28
	cz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	gC = *(*int64)(unsafe.Add(a, uint32(j)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = cA
	a5 = cE
	a6 = cB
	a7 = cC
	H = cD
	i = gC
	goto p
a:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = u
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = x
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 28
	m.StepsLeft = b
	return 0
q:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	g = cL
	goto r
s:
	cN = m.G0
	a8 = cN - 16
	m.G0 = a8
	at = base.B2i32(c == 0)
	e = a8
	goto t
u:
	if at != 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(au&31 == 26)&base.B2i32(au&127002 != 53274) == 0 {
		goto aa
	}
	J = au & 131072
	if J != 0 {
		goto ab
	}
	aw = 1610612736
ac:
	ax = aw & 268435456
	if ax != 0 {
		n = c
		f = aw
		ah = J
		ai = ax
		G = i
		goto b
	}
	if J != 0 {
		goto ad
	}
	ba = 1610612736
ae:
	aA = ba
	aB = J
	aC = ax
g:
	K = aA
	aD = aB
	aE = aC
	goto v
f:
	ay = *(*int32)(unsafe.Add(a, uint32(c+8)))
	az = ay & 268435456
	if az != 0 {
		n = c
		f = ay
		ah = az
		ai = H
		G = i
		goto b
	}
	aA = ay
	aB = az
	aC = H
	goto g
aa:
	I = c + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	av = a9 & 268435456
	if av != 0 {
		n = c
		f = a9
		ah = I
		ai = av
		G = i
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	aA = cP
	aB = I
	aC = av
	goto g
ab:
	aw = 1879048193
	goto ac
ad:
	ba = 1879048193
	goto ae
w:
	y = 0
	cR = m.G1
	if cR == 2 {
		goto af
	}
	k = K
	bc = y
	bd = y
	be = y
	bf = y
ag:
	c1 = m.G1
	if c1 == 2 {
		goto ah
	}
	bg = y
ai:
	c8 = m.G1
	if c8 == 0 {
		goto aj
	}
	bl = bc
	aF = bd
	A = be
	L = bf
ak:
	dc = m.G1
	if dc == 0 {
		goto al
	}
	aG = bl
	aH = aF
am:
	de = m.G1
	bm = 0
	if base.B2i32(de == bm)|base.B2i32(bg == bm) != 0 {
		goto an
	}
	N = A
ao:
	dh = m.G1
	if N != 0 {
		goto ap
	}
	bo = 1
aq:
	if bo == 0 {
		bq = N
		goto ar
	}
	bp = N
as:
	di = m.G1
	if di == 0 {
		bs = k&1811415040 | 335544321
		goto at
	}
	bq = bp
ar:
	dj = m.G1
	if dj != 0 {
		goto au
	}
	dk = *(*int32)(unsafe.Add(a, _consts[76]))
	dl = base.I32_div_s(bq-dk, int32(20))
	br = dl | k&1878523904 | 268435456
av:
	bs = br
at:
	dm = m.G1
	if dm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dw = m.G1
	if dw == 1 {
		q = c
		r = K
		s = aD
		t = aE
		x = i
		u = 0
		goto a
	}
	l = bt
	goto x
af:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	cX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	k = cW
	bc = c0
	bd = cX
	be = cY
	bf = cZ
	goto ag
ax:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aG
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	bt = 0
	goto h
ah:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bg = c7
	goto ai
aj:
	c9 = m.G0
	bh = 16
	bi = c9 - bh
	m.G0 = bi
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	da = *(*int32)(unsafe.Add(a, _consts[76]))
	bk = da + k&524287*20
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bk+bh))))
	bl = bj
	aF = base.B2i32(uint32(bj) <= uint32(db))
	A = bk
	L = bi
	goto ak
al:
	if aF != 0 {
		bp = A
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, _consts[78]))
	aG = L + 15
	aH = dd
	goto am
an:
	bn = 1
	m.StepsLeft = b - 1
	df = Fn5755(m, A, aH, 2, aG, bn)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bn {
		goto ax
	}
	N = df
	goto ao
ap:
	bo = dh
	goto aq
au:
	br = k
	goto av
aw:
	m.G0 = L + 16
	bt = bs
	goto h
y:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bu
	dy = *(*int32)(unsafe.Add(a, _consts[60]))
	O = dy
	P = bu
	goto z
A:
	if O != 0 {
		bP = O
		X = P
		goto G
	}
	Q = e + 8
	goto B
C:
	C = 0
	dB = m.G1
	if dB == 2 {
		goto ay
	}
	S = Q
	bv = C
	bw = C
	bx = C
az:
	dK = m.G1
	if dK == 2 {
		goto aA
	}
	by = C
aB:
	dR = m.G1
	if dR == 0 {
		goto aC
	}
	bE = C
	U = bv
	bF = bw
	V = bx
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	aK = bF
aF:
	dY = m.G1
	bM = 0
	if base.B2i32(dY == bM)|base.B2i32(by == bM) != 0 {
		goto aG
	}
i:
	d0 = m.G1
	if d0 == 0 {
		goto aH
	}
j:
	bN = 1
	ea = m.G1
	if ea == bN {
		q = c
		r = Q
		s = P
		t = l
		x = i
		u = bN
		goto a
	}
	goto D
ay:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 16
	dF = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	dH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dG
	bv = dJ
	bw = dH
	bx = dI
	goto az
aI:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	goto j
aA:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	by = dQ
	goto aB
aC:
	dS = m.G0
	aI = dS - 16
	m.G0 = aI
	bz = *(*int32)(unsafe.Add(a, _consts[73]))
	bA = *(*int32)(unsafe.Add(a, _consts[60]))
	if bA != 0 {
		T = bA
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bB
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if bD == bC {
		T = bC
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	T = dT
k:
	dU = *(*int32)(unsafe.Add(a, uint32(bz+44)))
	bE = base.B2i32(T != dU)
	U = aI
	bF = T
	V = bz
	goto aD
aE:
	if bE == 0 {
		goto aJ
	}
	bI = *(*int32)(unsafe.Add(a, _consts[60]))
	if bI != 0 {
		aJ = bI
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bJ
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	if bL == bK {
		aJ = bK
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	aJ = dX
l:
	aK = aJ
	goto aF
aJ:
	bG = V + 48
	dW = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = dW + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	goto i
aG:
	m.StepsLeft = b - 1
	Fn7437(m, aK, V, S)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto aI
	}
	goto i
aH:
	m.G0 = U + 16
	goto j
E:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = ec
	goto F
H:
	ee = 18620152
	gD = *(*int64)(unsafe.Add(a, _consts[79]))
	ct = gD + 1
	*(*int64)(unsafe.Add(a, _consts[79])) = ct
	cu = ct << 2
	Y = base.B2i32(1073741823 < uint64(cu))
	w = cu
	goto I
K:
	m.StepsLeft = b - 1
	eh = Fn1640(m, w)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		q = c
		r = Y
		s = X
		t = l
		x = w
		u = 2
		goto a
	}
	bR = eh
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	bS = *(*int32)(unsafe.Add(a, _consts[60]))
	if bS == 0 {
		goto aK
	}
	bV = bS
aL:
	aM = bV
	goto N
aK:
	bT = e + 12
	Z = *(*int32)(unsafe.Add(a, _consts[73]))
	ek = *(*int32)(unsafe.Add(a, uint32(Z+184)))
	el = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	if ek == el {
	}
	aL = Z + 48
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	bU = em - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bU
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	en = *(*int32)(unsafe.Add(a, uint32(aL)))
	if en == 0 {
		goto aM
	}
aN:
	bV = bT
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(Z+44))) = 0
	goto aN
O:
	ep = m.G1
	if ep == 2 {
		goto aO
	}
	h = c
	ab = D
	ac = l
	ad = d
aP:
	ey = m.G1
	if ey == 2 {
		goto aQ
	}
	ae = d
aR:
	eF = m.G1
	if eF == 0 {
		goto aS
	}
	bW = d
aT:
	eH = m.G1
	if eH == 0 {
		goto aU
	}
aV:
	eI = m.G1
	bX = 0
	if base.B2i32(eI == bX)|base.B2i32(ae == bX) != 0 {
		goto aW
	}
	aN = h
aX:
	eL = m.G1
	if eL == 0 {
		aR = aN
		goto c
	}
	aO = aN
aY:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ae == 1) != 0 {
		goto aZ
	}
a0:
	eO = m.G1
	if eO == 0 {
		goto a1
	}
	af = aO
a2:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ae == 2) != 0 {
		goto a3
	}
	bZ = af
a4:
	eS = m.G1
	if eS == 0 {
		aR = bZ
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e2 = m.G1
	if e2 == 1 {
		q = c
		r = D
		s = aM
		t = l
		x = w
		u = 3
		goto a
	}
	b0 = aR
	goto P
aO:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 16
	et = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(aa)))
	ev = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	h = eu
	ab = ex
	ac = ev
	ad = ew
	goto aP
d:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = aQ
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ab
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	aR = 0
	goto c
aQ:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	ae = eE
	goto aR
aS:
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = eG&31 - 1
	goto aT
aU:
	switch bW {
	case 0:
	case 1, 2:
		aO = h
		goto aY
	default:
		af = h
		goto a2
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	eJ = Fn6852(m, h, ac, ad, ab)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		aP = h
		aQ = 0
		goto d
	}
	aN = eJ
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn2365(m, 16864225, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eN = m.G1
	if eN == bY {
		aP = aO
		aQ = bY
		goto d
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	eQ = Fn6856(m, af, ac, ad, ab)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		aP = af
		aQ = 2
		goto d
	}
	bZ = eQ
	goto a4
R:
	aj = 335544321
	ak = f & 67108864
	goto S
T:
	b1 = e5
	goto U
V:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(g == 4) != 0 {
		goto a5
	}
	cf = aj
a6:
	aU = cf
	goto W
a5:
	al = 0
	e7 = m.G1
	if e7 == 2 {
		goto a7
	}
	am = f
	b3 = al
a8:
	fe = m.G1
	if fe == 2 {
		goto a9
	}
	b4 = al
ba:
	fl = m.G1
	if fl == 0 {
		goto bb
	}
	b5 = al
	b6 = al
bc:
	fn = m.G1
	if fn == 0 {
		goto bd
	}
	aT = b3
be:
	fq = m.G1
	ca = 0
	if base.B2i32(fq == ca)|base.B2i32(b4 == ca) != 0 {
		goto bf
	}
bg:
	fs = m.G1
	if fs == 0 {
		goto bh
	}
	cc = aT
bi:
	ft = m.G1
	if ft == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G1
	if fD == 1 {
		q = n
		r = f
		s = aj
		t = ak
		x = G
		u = 4
		goto a
	}
	cf = ce
	goto a6
a7:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 8
	fb = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(b2)))
	fd = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	am = fc
	b3 = fd
	goto a8
bk:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cb
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = am
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = aT
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	ce = 0
	goto m
a9:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	b4 = fk
	goto ba
bb:
	fm = *(*int32)(unsafe.Add(a, _consts[76]))
	b5 = am
	b6 = fm
	goto bc
bd:
	b7 = b5
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = b7 & 524287
	b9 = b6 + b8*20
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b9+18))))
	if fo == 2 {
		cc = b8
		goto bi
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	fp = base.B2i32(aS != 524287)
	if aS != 524287 {
		b7 = aS
		goto bl
	}
	aT = fp
	goto be
bf:
	cb = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16866156, cb)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bk
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	ce = cc | am&1878523904 | 268435456
	goto m
X:
	aV = 0
	fF = m.G1
	if fF == 2 {
		goto bm
	}
	ao = n
	o = aU
	aW = aV
	cg = aV
bn:
	fO = m.G1
	if fO == 2 {
		goto bo
	}
	ap = aV
bp:
	fV = m.G1
	if fV == 0 {
		goto bq
	}
	p = cg
br:
	fX = m.G1
	ci = 0
	if base.B2i32(fX == ci)|base.B2i32(ap == ci) != 0 {
		goto bs
	}
	E = ao
bt:
	f0 = m.G1
	if f0 != 0 {
		goto bu
	}
	aX = base.B2i32(o&67108864 == 0)
bv:
	f1 = m.G1
	if f1 == 0 {
		goto bw
	}
	F = E
	aq = o
	aY = aX
bx:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(ap == 1) != 0 {
		goto by
	}
	ar = aq
bz:
	f6 = m.G1
	if f6 != 0 {
		goto bA
	}
	aZ = p + 12
bB:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(ap == 2) != 0 {
		goto bC
	}
	cm = F
bD:
	ga = m.G1
	if ga == 0 {
		goto bE
	}
	cn = cm
	a0 = ar
bF:
	gc = m.G1
	if gc != 0 {
		goto bG
	}
	gd = *(*int32)(unsafe.Add(a, _consts[76]))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+a0&524287*20+16))))
	gf = *(*int32)(unsafe.Add(a, uint32((ge-1)&255<<2+cn+12)))
	co = gf
bH:
	cp = co
bI:
	gg = m.G1
	if gg == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gr = m.G1
	if gr == 1 {
		q = n
		r = f
		s = aU
		t = ak
		x = G
		u = 5
		goto a
	}
	cr = cq
	goto Y
bm:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	fL = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = fK
	o = fN
	aW = fL
	cg = fM
	goto bn
e:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = a4
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(as))) = a1
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = p
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	cq = 0
	goto n
bo:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ap = fU
	goto bp
bq:
	fW = m.G0
	ch = fW - 16
	m.G0 = ch
	p = ch
	goto br
bs:
	m.StepsLeft = b - 1
	fY = Fn6831(m, ao)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		a1 = ao
		a2 = o
		a3 = aW
		a4 = 0
		goto e
	}
	E = fY
	goto bt
bu:
	aX = aW
	goto bv
bw:
	if aX != 0 {
		cn = E
		a0 = o
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 10
	cj = *(*int32)(unsafe.Add(a, _consts[76]))
	f2 = *(*int32)(unsafe.Add(a, uint32(cj+o&524287*20+4)))
	if E != 0 {
		goto bK
	}
	ck = 0
bL:
	F = ck
	aq = f2
	aY = cj
	goto bx
bK:
	ck = E + 12
	goto bL
by:
	m.StepsLeft = b - 1
	f4 = Fn6289(m, aq)
	a = m.M
	b = m.StepsLeft
	cl = 1
	f5 = m.G1
	if f5 == cl {
		a1 = F
		a2 = aq
		a3 = aY
		a4 = cl
		goto e
	}
	ar = f4
	goto bz
bA:
	aZ = aY
	goto bB
bC:
	m.StepsLeft = b - 1
	f8 = Fn5818(m, F, ar, aZ)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		a1 = F
		a2 = ar
		a3 = aZ
		a4 = 2
		goto e
	}
	cm = f8
	goto bD
bE:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cp = gb
	goto bI
bG:
	co = a0
	goto bH
bJ:
	m.G0 = p + 16
	cq = cp
	goto n
Z:
	m.G0 = e + 16
	m.StepsLeft = b
	return cs
}
func Fn2943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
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
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cg = *(*int32)(unsafe.Add(a, _consts[73]))
	aV = cg + 616
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ch != 0 {
		aW = aV
		goto ao
	}
	goto am
an:
	ci = *(*int32)(unsafe.Add(a, _consts[73]))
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
	N = *(*int32)(unsafe.Add(a, _consts[4]))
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
	y = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cw = Fn2944(m, 24600)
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
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67]))) = 0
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
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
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
	Fn8100(m, 16946646, 16886370, 108, 16837513)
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
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[71])) = d
	m.StepsLeft = b - 1
	Fn8223(m, d)
	a = m.M
	b = m.StepsLeft
	au = -1
	goto e
aG:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = 2
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	au = cS
	goto e
aF:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = 2
	be = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = be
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
	Fn7443(m, ax, ay)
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
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn2945(m, X)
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
	dS = *(*int32)(unsafe.Add(a, _consts[73]))
	if dS != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn8210(m, i)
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
	Fn2890(m, dV, i)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	dW = Fn2800(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dW, i)
	a = m.M
	b = m.StepsLeft
	goto f
a0:
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn8012(m, aJ)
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
	ey = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	goto be
Y:
	m.StepsLeft = b - 1
	Fn2945(m, aa)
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
	Fn2365(m, 16911007, 0)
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
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[81]))
	if n == 0 {
		A = f
		B = k
		goto e
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = as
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
	bm = 18649044
	ak = *(*int32)(unsafe.Add(a, _consts[81]))
	g = ak + d
	*(*int32)(unsafe.Add(a, _consts[81])) = g
	bn = base.B2i32(4294950912 < uint32(g+-8192))
	if 4294950912 < uint32(g+-8192) {
		o = bn
		p = ak
		q = f
		r = k
		goto c
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = al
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
	bx = *(*int32)(unsafe.Add(a, _consts[82]))
	if base.B2i32(bx != 0) == 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if by&8 != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[73]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+608)))
	if bA != 0 {
		goto a
	}
	ab = 0
	aT = *(*int32)(unsafe.Add(a, _consts[82]))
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
	Fn2849(m, c)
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
	bI = *(*int32)(unsafe.Add(a, _consts[73]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+608)))
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bK&8 != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[82]))
	if base.B2i32(bL != 0) == 0 {
		goto a
	}
	af = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[82]))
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
	bP = Fn6458(m, 1871, G)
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
	Fn2849(m, t)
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
	Fn2910(m, t, 512)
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
func Fn3049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	at = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	Fn6333(m, r, c)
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
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	Fn6332(m, B, 1902, c)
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
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	br = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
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
func Fn3316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bN, bO, bP, bQ, bR, g, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, aw, j, w, c, ax, ay, ab, aS, aT, d, e, b3, b4, b5 int32
	var b6, b7, b8, b9, h, ca, aU, ac, ad, K, z, cb, aV, az, cc, cd int32
	var ce, cf, cg, aW, ch, ci, ae, aX, cj, ck, cl, cm, cn, co, cp, aY int32
	var cq, aZ, B, a0, cr, cs, ct, a1, cu, cv, aA, cw, a2, cx, cy, cz int32
	var cA, cB, cC, cD, a3, cE, cF, cG, a4, cH, aB, cI, cJ, a5, cK, af int32
	var cL, E, cM, cN, cO, cP, cQ, L, cR, cS, cT, cU, cV, x, aC, aD int32
	var N, a6, cW, cX, cY, cZ, c0, c1, c2, aE, c3, F, c4, c5, a7, a8 int32
	var a9, ag, ah, c6, aF, ba, c7, bb, c8, c9, da, bc, db, bd, be, bf int32
	var ai, aj, dc, bg, dd, de, bh, bi, bj, df, dg, dh, di, dj, dk, O int32
	var dl, dm, dn, bk, do, ak, dp, dq, k, dr, ds, dt, al, du, dv, dw int32
	var am, dx, dy, dz, dA, C, dB, an, dC, y, dD, bl, bm, dE, bn, bo int32
	var ao, aG, ap, A, dF, P, bp, aH, aI, aJ, dG, dH, dI, bq, G, dJ int32
	var br, dK, bs, dL, bt, l, f, D, dM, dN, bu, bv, aK, Q, R, dO int32
	var aq, aL, aM, dP, dQ, dR, aN, dS, bw, dT, bx, S, dU, dV, by, bz int32
	var bA, n, aO, aP, aQ, aR, dW, dX, T, dY, bB, H, U, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, dZ, I, V, W, X, Y, Z, d0 int32
	var d1, d2, ar, aa, as, at, au, av, d3, d4, d5, o, p, q, r, s int32
	var t, u, v, d6, d7, d8, d9, ea, eb, i, ec, ed, ee int32
	var ef, eg int64
	J = 0
	bN = m.G1
	if bN == 2 {
		goto k
	}
	aw = l0
	j = l1
	w = l2
	c = l3
	ax = l4
	ay = l5
	ab = l6
	aS = J
	aT = J
	d = J
	e = J
l:
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	h = J
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	ad = aw
	K = aS
	z = aT
p:
	cb = m.G1
	aV = 0
	if base.B2i32(cb == aV)|base.B2i32(h == aV) != 0 {
		goto q
	}
	aB = ad
r:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	af = aB
t:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	ak = af
v:
	dp = m.G1
	if dp == 0 {
		goto w
	}
	k = K
x:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
	al = ak
z:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 4) != 0 {
		goto A
	}
	am = al
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
D:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 5) != 0 {
		goto E
	}
	C = w
F:
	dB = m.G1
	if dB != 0 {
		goto G
	}
	an = base.B2i32(C == 0)
H:
	dC = m.G1
	if dC == 0 {
		goto I
	}
	ao = an
	aG = j
	ap = k
	A = d
J:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	aI = aG
	aJ = e
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 6) != 0 {
		goto M
	}
N:
	dI = m.G1
	if dI == 0 {
		goto O
	}
	bq = aI
	G = aJ
P:
	dJ = m.G1
	if dJ == 0 {
		goto Q
	}
	l = ao
	f = bq
	D = ap
R:
	dM = m.G1
	if dM == 0 {
		goto S
	}
	aK = D
	Q = A
	R = G
T:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	aM = aK
V:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 7) != 0 {
		goto W
	}
X:
	dR = m.G1
	if dR == 0 {
		goto Y
	}
	aN = aM
Z:
	dS = m.G1
	if dS == 0 {
		goto aa
	}
	bz = l
	bA = f
ab:
	n = bz
	aO = bA
	aP = aN
	aQ = Q
	aR = R
f:
	dW = m.G1
	if dW == 0 {
		goto ac
	}
	bE = n
	bF = aO
	bG = c
ad:
	bH = bE
	bI = bF
	bJ = bG
	bK = aP
	bL = aQ
	bM = aR
ae:
	dZ = m.G1
	if dZ == 0 {
		goto af
	}
	I = bH
	V = bI
	W = bJ
	X = bK
	Y = bL
	Z = bM
c:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 8) != 0 {
		goto ag
	}
ah:
	d2 = m.G1
	if d2 == 0 {
		goto ai
	}
	ar = I
	aa = V
	as = W
	at = X
	au = Y
	av = Z
d:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 9) != 0 {
		goto aj
	}
ak:
	d5 = m.G1
	if d5 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 44
	bR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = bS
	j = b2
	w = bT
	c = bU
	ax = bV
	ay = bW
	ab = bX
	aS = bY
	aT = bZ
	d = b0
	e = b1
	goto l
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = v
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = u
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 44
	m.StepsLeft = b
	return 0
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	h = b9
	goto n
o:
	aU = m.G0
	ac = aU - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aw
	ad = ac + 12
	K = aU
	z = ac
	goto p
q:
	az = 0
	cc = m.G1
	if cc == 2 {
		goto am
	}
	ae = ad
	aX = az
an:
	cj = m.G1
	if cj == 2 {
		goto ao
	}
	aY = az
ap:
	cq = m.G1
	if cq == 0 {
		goto aq
	}
	B = aX
	a0 = az
ar:
	cr = m.G1
	if cr == 0 {
		goto as
	}
at:
	ct = m.G1
	a1 = 0
	if base.B2i32(ct == a1)|base.B2i32(aY == a1) != 0 {
		goto au
	}
	aA = B
av:
	cw = m.G1
	if cw == 0 {
		goto aw
	}
ax:
	a2 = aA
ay:
	cx = m.G1
	if cx == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G1
	if cH == 1 {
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
	aB = a4
	goto r
am:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	ci = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ae = ch
	aX = ci
	goto an
aA:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ae
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = B
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	a4 = 0
	goto g
ao:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aY = cp
	goto ap
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = aZ
	a0 = base.B2i32(aZ == 0)
	goto ar
as:
	if a0 != 0 {
		goto h
	}
	if B&3 != 0 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(B)))
	if cs&31 == 5 {
		a2 = B
		goto ay
	}
h:
	goto at
au:
	m.StepsLeft = b - 1
	cu = Fn4447(m, B, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aA
	}
	aA = cu
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA
	goto ax
az:
	a4 = a2
	goto g
s:
	m.StepsLeft = b - 1
	cJ = Fn5588(m)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cK = m.G1
	if cK == a5 {
		o = aB
		p = j
		q = w
		r = c
		s = K
		t = d
		u = e
		v = a5
		goto a
	}
	af = cJ
	goto t
u:
	E = 0
	cM = m.G1
	if cM == 2 {
		goto aB
	}
	x = af
	aC = E
	aD = E
	N = E
	a6 = E
aC:
	cW = m.G1
	if cW == 2 {
		goto aD
	}
	aE = E
aE:
	c3 = m.G1
	if c3 != 0 {
		goto aF
	}
	F = base.B2i32(x == 0)
aG:
	c4 = m.G1
	if c4 == 0 {
		goto aH
	}
	a9 = E
	ag = N
	ah = F
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
aK:
	c7 = m.G1
	bb = 0
	if base.B2i32(c7 == bb)|base.B2i32(aE == bb) != 0 {
		goto aL
	}
aM:
	c9 = m.G1
	if c9 == 0 {
		goto aN
	}
aO:
	da = m.G1
	if da == 0 {
		goto aP
	}
	ai = ag
	aj = ah
e:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(aE == 1) != 0 {
		goto aQ
	}
aR:
	de = m.G1
	if de == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	do = m.G1
	if do == 1 {
		o = af
		p = j
		q = w
		r = c
		s = K
		t = d
		u = e
		v = 2
		goto a
	}
	ak = bk
	goto v
aB:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(L)))
	cS = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(L)+16))
	x = cR
	aC = cS
	aD = cT
	N = cV
	a6 = cU
	goto aC
j:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bj
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bh
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	bk = 0
	goto i
aD:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aE = c2
	goto aE
aF:
	F = a6
	goto aG
aH:
	if F != 0 {
		ai = N
		aj = F
		goto e
	}
	if x&3 != 0 {
		ai = N
		aj = F
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c5&31 != 12 {
		ai = N
		aj = F
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	a8 = a7 & -2
	a9 = a8
	ag = a7
	ah = a8
	goto aI
aJ:
	aF = a9
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 18003900 {
		goto aO
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aF+52)))
	if ba != 0 {
		aF = ba
		goto aT
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2371(m, ah, 18003900)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		bh = ag
		bi = ah
		bj = 0
		goto j
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bc = x + 20
	if ag&1 != 0 {
		goto aU
	}
	db = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = db
aV:
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be+236))) = aC
	if aD != 0 {
		goto aW
	}
	bf = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(be+260))) = bf
	bk = x
	goto i
aU:
	bd = bc
	goto aV
aW:
	bf = 0
	goto aX
aQ:
	m.StepsLeft = b - 1
	Fn2372(m, x, 16818208)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dd = m.G1
	if dd == bg {
		bh = ai
		bi = aj
		bj = bg
		goto j
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = dq
	goto x
y:
	m.StepsLeft = b - 1
	ds = Fn5599(m, ak, j, k, w)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		o = ak
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 3
		goto a
	}
	al = ds
	goto z
A:
	m.StepsLeft = b - 1
	dv = Fn3317(m, al)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = al
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 4
		goto a
	}
	am = dv
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(z))) = 8589934594
	goto D
E:
	m.StepsLeft = b - 1
	dz = Fn3318(m, am, 2, c, z)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		o = am
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 5
		goto a
	}
	C = dz
	goto F
G:
	an = am
	goto H
I:
	if an != 0 {
		bH = an
		bI = j
		bJ = c
		bK = k
		bL = d
		bM = e
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(z)))
	dD = base.B2i32(y == 0)
	if y == 0 {
		I = y
		V = dD
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	bl = y & 3
	if bl != 0 {
		I = y
		V = bl
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	dE = base.B2i32(bm&31 != 12)
	if bm&31 != 12 {
		I = y
		V = dE
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bo = bn & -2
	ao = y
	aG = bo
	ap = bn
	A = bo
	goto J
K:
	P = aG
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(P == 17891756)
	if P == 17891756 {
		bq = P
		G = bp
		goto P
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if aH != 0 {
		P = aH
		goto aY
	}
	aI = aH
	aJ = bp
	goto L
M:
	m.StepsLeft = b - 1
	Fn2371(m, A, 17891756)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		o = ao
		p = aI
		q = C
		r = c
		s = ap
		t = A
		u = aJ
		v = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	br = ao + 20
	if ap&1 != 0 {
		goto aZ
	}
	dK = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dK
a0:
	dL = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = dL
	f = bt
	D = base.B2i32(bt == 2)
	goto R
aZ:
	bs = br
	goto a0
S:
	if D != 0 {
		n = l
		aO = f
		aP = D
		aQ = A
		aR = G
		goto f
	}
	if f == 0 {
		ar = l
		aa = f
		as = c
		at = D
		au = A
		av = G
		goto d
	}
	if f&3 != 0 {
		ar = l
		aa = f
		as = c
		at = D
		au = A
		av = G
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if dN&31 != 12 {
		ar = l
		aa = f
		as = c
		at = D
		au = A
		av = G
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bv = bu & -2
	aK = bv
	Q = bu
	R = bv
	goto T
U:
	aq = aK
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 17891756 {
		aN = aq
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aq+52)))
	if aL != 0 {
		aq = aL
		goto a1
	}
	aM = aL
	goto V
W:
	m.StepsLeft = b - 1
	Fn2371(m, R, 17891756)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		o = l
		p = f
		q = C
		r = c
		s = aM
		t = Q
		u = R
		v = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bw = f + 20
	if Q&1 != 0 {
		goto a2
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = dT
a3:
	S = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	dU = *(*int32)(unsafe.Add(a, uint32(S)))
	if dU&32512 != 2816 {
		n = l
		aO = S
		aP = aN
		aQ = Q
		aR = R
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if dV == l {
		goto a4
	}
	by = l
a5:
	bz = by
	bA = S
	goto ab
a2:
	bx = bw
	goto a3
a4:
	by = S
	goto a5
ac:
	if ax == 0 {
		H = n
		U = c
		goto b
	}
	if c != ay {
		H = n
		U = c
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(n)))
	if dX&32512 != 2816 {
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
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if dY&127 != 0 {
		goto a6
	}
	bB = T
a7:
	H = bB
	U = T
b:
	bC = H + 12
	ef = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = ef
	bD = H + 4
	eg = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = eg
	bE = bD
	bF = bC
	bG = U
	goto ad
a6:
	bB = n
	goto a7
af:
	m.G0 = z + 16
	m.StepsLeft = b
	return C
ag:
	m.StepsLeft = b - 1
	Fn2372(m, I, 16866328)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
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
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn2372(m, aa, 16866328)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		o = ar
		p = aa
		q = C
		r = as
		s = at
		t = au
		u = av
		v = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3421(m *base.Module, l0 int32, l1 int32) int32 {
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
	cc = *(*int32)(unsafe.Add(a, _consts[84]))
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
	cf = Fn6292(m, 16842056, 7)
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
	*(*int32)(unsafe.Add(a, _consts[84])) = ai
	goto ad
O:
	aQ = 0
	m.StepsLeft = b - 1
	cj = Fn7116(m, d, q, aQ, aQ, d)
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
	cn = Fn5960(m, C)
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
	cs = Fn2635(m, D)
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
	cG = *(*int32)(unsafe.Add(a, _consts[85]))
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	H = cG
	I = aY
	goto u
v:
	m.StepsLeft = b - 1
	cI = Fn2811(m, I, H, 11, 1610612736, 0, 16)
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
	c9 = Fn3415(m, s)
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
	a6 = Fn8196(m, s, a5)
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
	de = *(*int32)(unsafe.Add(a, _consts[58]))
	P = c + 16
	u = de
	v = O + 1
	w = c + 28
	x = c + 12
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3417(m, v, u, x, P, w)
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
	dl = *(*int32)(unsafe.Add(a, _consts[56]))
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
	dC = *(*int32)(unsafe.Add(a, _consts[36]))
	S = dC
	goto aP
aQ:
	if S != 0 {
		U = S
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[37]))
	if !(0 <= av) {
		ax = av
		T = 0
		goto aR
	}
	bf = av & 16777215
	dE = *(*int32)(unsafe.Add(a, _consts[38]))
	if bf < dE {
		goto aY
	}
	aw = 0
aZ:
	*(*int32)(unsafe.Add(a, _consts[36])) = aw
	az = aw
	goto e
aY:
	dF = *(*int32)(unsafe.Add(a, uint32(bf<<4)+uint32(_consts[39])))
	aw = dF
	goto aZ
aS:
	m.StepsLeft = b - 1
	dH = Fn1965(m)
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
	dK = *(*int32)(unsafe.Add(a, _consts[38]))
	if dK <= bh {
		U = 0
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bh<<4)+uint32(_consts[39])))
	bi = dL
	goto aV
aW:
	az = U
	goto e
aA:
	dY = *(*int32)(unsafe.Add(a, _consts[56]))
	if f == dY {
		goto a0
	}
	aA = *(*int32)(unsafe.Add(a, _consts[86]))
	if aA != 0 {
		aC = aA
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, _consts[87]))
	if bl < 0 {
		aC = aA
		goto i
	}
	bm = bl & 16777215
	dZ = *(*int32)(unsafe.Add(a, _consts[38]))
	if bm < dZ {
		goto a1
	}
	aB = 0
a2:
	*(*int32)(unsafe.Add(a, _consts[86])) = aB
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
	d0 = *(*int32)(unsafe.Add(a, uint32(bm<<4)+uint32(_consts[39])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(e&3<<(uint(bv)%32))+uint32(_consts[88])))
	aE = c + 12
	aF = d2 | (bw&16384 | (e<<5&4096 | (bw&32768 | int32(uint32(e)>>6)&1)))
	goto aE
a8:
	bu = int32(uint32(e)>>4) & 256
	goto a9
aF:
	m.StepsLeft = b - 1
	d4 = Fn3422(m, ao, ap, aF, e, aE, 438)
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
func Fn3471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, b5, b6, b7, b8, b9, t, ca, cb, cc, cd, ce, cf, cg, ch, u int32
	var e, r, a2, a3, G, P, aw, ci, cj, ck, cl, cm, cn, co, f, cp int32
	var cq, a4, ae, c, cr, cs, ct, a5, ax, a6, cu, cv, Q, af, cw, cx int32
	var a7, ay, cy, cz, cA, cB, cC, a8, cD, cE, H, a9, cF, cG, cH, cI int32
	var cJ, cK, cL, az, cM, ba, ag, bb, cN, ah, cO, bc, cP, cQ, aA, cR int32
	var R, bd, cS, cT, aB, cU, cV, be, cW, bf, cX, bg, bh, bi, cY, cZ int32
	var c0, c1, c2, c3, bj, c4, c5, c6, aC, c7, ai, c8, bk, d, s, c9 int32
	var bl, aj, aD, da, ak, S, db, aE, aF, T, U, dc, bm, dd, de, df int32
	var dg, dh, di, dj, v, dk, dl, dm, dn, do, dp, dq, bn, dr, bo, ds int32
	var dt, du, bp, dv, dw, bq, br, dx, dy, dz, dA, dB, dC, bs, dD, dE int32
	var dF, dG, dH, bt, bu, dI, al, dJ, bv, dK, I, V, W, X, Y, dL int32
	var bw, dM, dN, J, bx, aG, am, Z, dO, aH, an, by, dP, ao, aI, aJ int32
	var dQ, aK, dR, dS, dT, dU, dV, bz, dW, dX, ap, bA, dY, dZ, d0, d1 int32
	var d2, d3, d4, bB, d5, bC, B, bD, d6, d7, d8, bE, d9, ea, aL, eb int32
	var bF, ec, ed, ee, ef, eg, eh, ei, bG, ej, ek, el, bH, em, bI, en int32
	var eo, bJ, C, aM, g, w, D, ep, bK, bL, aN, eq, er, es, aO, et int32
	var aq, aa, ar, as, at, eu, bM, K, ab, x, y, h, ev, E, ew, ex int32
	var ey, bN, bO, aP, z, aQ, ez, aR, L, eA, eB, ac, eC, bP, eD, eE int32
	var eF, aS, eG, bQ, eH, au, eI, eJ, eK, bR, eL, bS, bT, bU, bV, aT int32
	var aU, eM, ad, eN, eO, eP, aV, eQ, eR, eS, eT, eU, N, eV, eW, eX int32
	var eY, eZ, e0, aW, aX, aY, av, bW, bX, e1, e2, e3, e4, e5, e6, e7 int32
	var bY, e8, e9, aZ, bZ, a0, a1, fa, b0, fb, fc, b1, fd, fe, ff, fg int32
	var fh, fi, fj, O, fk, fl, fm, b2, fn, b3, b4, fo, i, j, k, l int32
	var n, o, p, q, fp, fq, fr, fs, ft, fu, A, fv, fw, fx int32
	F = 0
	b5 = m.G1
	if b5 == 2 {
		goto n
	}
	u = l0
	e = l1
	r = l2
	a2 = F
	a3 = F
	G = F
	P = F
	aw = F
o:
	ci = m.G1
	if ci == 2 {
		goto p
	}
	f = F
q:
	cp = m.G1
	if cp == 0 {
		goto r
	}
	ae = a2
	c = a3
s:
	cr = m.G1
	if cr == 0 {
		goto t
	}
	Q = ae
	af = aw
u:
	cw = m.G1
	if cw|Q == 0 {
		goto v
	}
	cx = m.G1
	a7 = 0
	if base.B2i32(cx == a7)|base.B2i32(f == a7) != 0 {
		goto w
	}
	ai = af
x:
	c8 = m.G1
	if c8 == 0 {
		goto y
	}
	d = u
	s = ai
f:
	c9 = m.G1
	if c9 == 0 {
		goto z
	}
	aF = Q
	T = G
	U = P
A:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	al = aF
C:
	dJ = m.G1
	if dJ == 0 {
		goto D
	}
	I = d
	V = al
	W = T
	X = U
	Y = s
b:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	dN = m.G1
	if dN == 0 {
		goto G
	}
	J = I
	bx = V
	aG = W
	am = X
	Z = Y
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	ao = bx
	aI = aG
	aJ = am
J:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	bI = ao
L:
	en = m.G1
	if en == 0 {
		goto M
	}
	bJ = aJ
N:
	C = J
	aM = bI
	g = aI
	w = bJ
	D = Z
g:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	aN = aM
P:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	aO = aN
R:
	et = m.G1
	if et == 0 {
		K = C
		ab = aO
		x = g
		y = w
		h = D
		goto c
	}
	aq = C
	aa = aO
	ar = g
	as = w
	at = D
d:
	eu = m.G1
	if eu == 0 {
		goto S
	}
	bM = aa
T:
	K = aq
	ab = bM
	x = ar
	y = as
	h = at
c:
	ev = m.G1
	if ev == 0 {
		goto U
	}
	E = ab
V:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	ey = m.G1
	if ey == 0 {
		goto Y
	}
	aP = K
	z = e
	aQ = r
Z:
	ez = m.G1
	if ez == 0 {
		goto aa
	}
	aR = aP
	L = aQ
ab:
	eA = m.G1
	if eA == 0 {
		goto ac
	}
	ac = aR
ad:
	eC = m.G1
	if ac != 0 {
		goto ae
	}
	bP = 1
af:
	if bP != 0 {
		goto ag
	}
	bQ = ac
ah:
	eH = m.G1
	if eH != 0 {
		goto ai
	}
	au = c + 28
aj:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	bR = au
al:
	eL = m.G1
	if eL == 0 {
		goto am
	}
	bU = bR
	bV = L
an:
	aT = bU
	aU = bV
ao:
	eM = m.G1
	if eM == 0 {
		goto ap
	}
	ad = aT
aq:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
as:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
	b3 = ad
au:
	b4 = b3
av:
	fo = m.G1
	if fo == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 32
	b9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = ca
	e = ch
	r = cb
	a2 = cc
	a3 = cd
	G = ce
	P = cf
	aw = cg
	goto o
a:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = q
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = p
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 32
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
	f = co
	goto q
r:
	cq = m.G0
	a4 = cq - 32
	m.G0 = a4
	ae = base.B2i32(u <= 0)
	c = a4
	goto s
t:
	if ae != 0 {
		I = u
		V = ae
		W = G
		X = P
		Y = aw
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u<<2+e-4)))
	ct = m.G0
	a5 = 16
	ax = ct - a5
	m.G0 = ax
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a6
	cu = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	m.StepsLeft = b - 1
	cv = Fn6940(m, cu)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + a5
	Q = cv
	af = cs
	goto u
v:
	d = u
	s = 2
	goto f
w:
	ay = 0
	cy = m.G1
	if cy == 2 {
		goto ax
	}
	H = af
	a9 = ay
ay:
	cF = m.G1
	if cF == 2 {
		goto az
	}
	az = ay
aA:
	cM = m.G1
	if cM == 0 {
		goto aB
	}
	ag = a9
	bb = ay
aC:
	cN = m.G1
	if cN == 0 {
		goto aD
	}
	ah = ag
aE:
	cO = m.G1
	bc = 0
	if base.B2i32(cO == bc)|base.B2i32(az == bc) != 0 {
		goto aF
	}
	aA = H
aG:
	cR = m.G1
	if cR == 0 {
		goto aH
	}
	R = aA
	bd = ah
aI:
	cS = m.G1
	if cS == 0 {
		goto aJ
	}
	aB = bd
aK:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(az == 1) != 0 {
		goto aL
	}
	bf = R
aM:
	cX = m.G1
	if cX == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c7 = m.G1
	if c7 == 1 {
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
	ai = aC
	goto x
ax:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(a8)))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	H = cD
	a9 = cE
	goto ay
h:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bi
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 8
	aC = 0
	goto e
az:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	az = cL
	goto aA
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	ag = ba
	bb = ba & 32768
	goto aC
aD:
	if bb != 0 {
		R = H
		bd = ag
		goto aI
	}
	ah = int32(uint32(ag)>>16) & 15
	goto aE
aF:
	m.StepsLeft = b - 1
	cP = Fn3097(m, H, ah)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		bg = H
		bh = ah
		bi = 0
		goto h
	}
	aA = cP
	goto aG
aH:
	aC = aA
	goto e
aJ:
	cT = *(*int32)(unsafe.Add(a, uint32(R+28)))
	aB = cT
	goto aK
aL:
	m.StepsLeft = b - 1
	cV = Fn3097(m, R, aB)
	a = m.M
	b = m.StepsLeft
	be = 1
	cW = m.G1
	if cW == be {
		bg = R
		bh = aB
		bi = be
		goto h
	}
	bf = cV
	goto aM
aN:
	aC = bf
	goto e
y:
	bk = u - 1
	if bk != 0 {
		d = bk
		s = ai
		goto f
	}
	I = 0
	V = Q
	W = G
	X = P
	Y = ai
	goto b
z:
	bl = 1
	if uint32(bl) < uint32(d) {
		goto aO
	}
	aj = bl
aP:
	aD = base.B2i32(uint32(aj) < uint32(d))
	da = base.B2i32(aj+aD != d)
	if aj+aD != d {
		I = d
		V = da
		W = G
		X = aD
		Y = s
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	S = 2
	db = base.B2i32(d != S)
	if d != S {
		J = d
		bx = S
		aG = db
		am = ak
		Z = s
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aE == 2 {
		aq = d
		aa = S
		ar = aE
		as = ak
		at = s
		goto d
	}
	aF = S
	T = aE
	U = ak
	goto A
aO:
	aj = 2
	goto aP
B:
	bm = 0
	dd = m.G1
	if dd == 2 {
		goto aQ
	}
	v = T
aR:
	dk = m.G1
	if dk == 2 {
		goto aS
	}
	bn = bm
aT:
	dr = m.G1
	if dr != 0 {
		goto aU
	}
	bo = base.B2i32(v == 0)
aV:
	ds = m.G1
	if ds == 0 {
		goto aW
	}
aX:
	du = m.G1
	bp = 0
	if base.B2i32(du == bp)|base.B2i32(bn == bp) != 0 {
		goto aY
	}
	bq = v
aZ:
	br = bq
a0:
	dx = m.G1
	if dx == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bu = 1
	dI = m.G1
	if dI == bu {
		i = d
		j = e
		k = r
		l = aF
		n = T
		o = U
		p = s
		q = bu
		goto a
	}
	al = bt
	goto C
aQ:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	v = dj
	goto aR
a2:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + bs
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = v
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bs
	bt = 0
	goto i
aS:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bn = dq
	goto aT
aU:
	bo = bm
	goto aV
aW:
	if bo != 0 {
		goto j
	}
	if v&3 != 0 {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(v)))
	if dt&31 == 5 {
		br = v
		goto a0
	}
j:
	goto aX
aY:
	m.StepsLeft = b - 1
	dv = Fn4449(m, v, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto a2
	}
	bq = dv
	goto aZ
a1:
	bt = br
	goto i
D:
	if al != 2 {
		aq = d
		aa = al
		ar = T
		as = U
		at = s
		goto d
	}
	bv = e + 4
	dK = *(*int32)(unsafe.Add(a, uint32(bv)))
	C = d
	aM = bv
	g = dK
	w = U
	D = s
	goto g
E:
	bw = 1
	m.StepsLeft = b - 1
	Fn6954(m, I, bw, 3)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bw {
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
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if uint32(J) < 3 {
		aq = J
		aa = am
		ar = aG
		as = am
		at = Z
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	an = 2
	by = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dP = base.B2i32(aH == an)
	if aH == an {
		C = J
		aM = dP
		g = by
		w = an
		D = Z
		goto g
	}
	ao = c + 16
	aI = by
	aJ = an
	goto J
K:
	aK = 0
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	ap = ao
	bA = aK
a4:
	dY = m.G1
	if dY == 2 {
		goto a5
	}
	bB = aK
a6:
	d5 = m.G1
	if d5 == 0 {
		goto a7
	}
	B = bA
	bD = aK
a8:
	d6 = m.G1
	if d6 == 0 {
		goto a9
	}
ba:
	d8 = m.G1
	bE = 0
	if base.B2i32(d8 == bE)|base.B2i32(bB == bE) != 0 {
		goto bb
	}
	aL = B
bc:
	eb = m.G1
	if eb == 0 {
		goto bd
	}
be:
	bF = aL
bf:
	ec = m.G1
	if ec == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	em = m.G1
	if em == 1 {
		i = J
		j = e
		k = r
		l = ao
		n = aI
		o = aJ
		p = Z
		q = 3
		goto a
	}
	bI = bH
	goto L
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bz)))
	dX = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ap = dW
	bA = dX
	goto a4
bh:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ap
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = B
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	bH = 0
	goto k
a5:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bB = d4
	goto a6
a7:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	B = bC
	bD = base.B2i32(bC == 0)
	goto a8
a9:
	if bD != 0 {
		goto l
	}
	if B&3 != 0 {
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if d7&31 == 5 {
		bF = B
		goto bf
	}
l:
	goto ba
bb:
	m.StepsLeft = b - 1
	d9 = Fn4447(m, B, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto bh
	}
	aL = d9
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aL
	goto be
bg:
	bH = bF
	goto k
M:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = eo
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	if g == 2 {
		K = C
		ab = -1
		x = g
		y = w
		h = D
		goto c
	}
	bK = 0
	bL = base.B2i32(g&1 == bK)
	if bL != bK {
		aN = bL
		goto P
	}
	K = C
	ab = g >> 1
	x = g
	y = w
	h = D
	goto c
Q:
	m.StepsLeft = b - 1
	er = Fn4254(m, g)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		i = C
		j = e
		k = r
		l = aN
		n = g
		o = w
		p = D
		q = 4
		goto a
	}
	aO = er
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	bM = -1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	E = c + 16
	goto V
W:
	m.StepsLeft = b - 1
	Fn3595(m, r, K, e, h, E)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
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
	goto X
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bO = 2
	aP = bO
	z = bN
	aQ = base.B2i32(bN == bO)
	goto Z
aa:
	if aQ != 0 {
		b4 = aP
		goto av
	}
	aR = 0
	L = base.B2i32(h == 2)
	goto ab
ac:
	if L != 0 {
		aT = aR
		aU = L
		goto ao
	}
	eB = *(*int32)(unsafe.Add(a, _consts[90]))
	ac = eB
	goto ad
ae:
	bP = eC
	goto af
ag:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 6) != 0 {
		goto bi
	}
	aS = ac
bj:
	eG = m.G1
	if eG == 0 {
		goto bk
	}
bl:
	bQ = aS
	goto ah
bi:
	m.StepsLeft = b - 1
	eE = Fn6292(m, 16822804, 5)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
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
	aS = eE
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[90])) = aS
	goto bl
ai:
	au = bQ
	goto aj
ak:
	m.StepsLeft = b - 1
	eJ = Fn1828(m, h, 18649632, -2, au)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		i = au
		j = z
		k = L
		l = E
		n = x
		o = y
		p = h
		q = 7
		goto a
	}
	bR = eJ
	goto al
am:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = base.B2i32(bS != 10)
	bU = bT & base.B2i32(bS&-3 != 0)
	bV = bT
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aT)
	ad = c + 4
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3596(m, ad, z)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		i = ad
		j = z
		k = aU
		l = E
		n = x
		o = y
		p = h
		q = 8
		goto a
	}
	goto as
at:
	aV = 0
	eQ = m.G1
	if eQ == 2 {
		goto bm
	}
	aW = 2305
	aX = c
	aY = 2304
	av = z
	bW = aV
	bX = aV
bn:
	e1 = m.G1
	if e1 == 2 {
		goto bo
	}
	bY = aV
bp:
	e8 = m.G1
	if e8 == 0 {
		goto bq
	}
	a0 = bW
	a1 = bX
br:
	fa = m.G1
	b0 = 0
	if base.B2i32(fa == b0)|base.B2i32(bY == b0) != 0 {
		goto bs
	}
	b1 = av
bt:
	fd = m.G1
	if fd == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fn = m.G1
	if fn == 1 {
		i = ad
		j = z
		k = aU
		l = E
		n = x
		o = y
		p = h
		q = 9
		goto a
	}
	b3 = b2
	goto au
bm:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 24
	eU = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(N)))
	eW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aW = eV
	aX = eW
	aY = eX
	av = eY
	bW = e0
	bX = eZ
	goto bn
bv:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = a0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 24
	b2 = 0
	goto m
bo:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bY = e7
	goto bp
bq:
	e9 = m.G0
	aZ = e9 - 16
	m.G0 = aZ
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bZ
	a0 = bZ
	a1 = aZ
	goto br
bs:
	m.StepsLeft = b - 1
	fb = Fn2501(m, a0, aW, aX, aY, av)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bv
	}
	b1 = fb
	goto bt
bu:
	m.G0 = a1 + 16
	b2 = b1
	goto m
aw:
	m.G0 = c + 32
	m.StepsLeft = b
	return b4
}
func Fn3490(m *base.Module, l0 int32, l1 int32) int32 {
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
	dm = Fn6978(m, q, 3473, aF, aF)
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
	ds = Fn4425(m, q)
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
	Fn5918(m, H)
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
	Fn3374(m, o, bW)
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
	eb = *(*int32)(unsafe.Add(a, _consts[74]))
	Z = eb
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16834645, 0)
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
	Fn6441(m)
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
	ei = *(*int32)(unsafe.Add(a, _consts[74]))
	aa = ei
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn2345(m, aa, 17892304, 0)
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
	en = *(*int32)(unsafe.Add(a, _consts[74]))
	aQ = en
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn2345(m, aQ, 16844360, 0)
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
	P = 16898362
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
	eZ = Fn7081(m)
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
	e3 = Fn7181(m, ad)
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
	e8 = Fn2352(m, 0, ae, af, P, D)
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
	fb = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aT
	fc = *(*int32)(unsafe.Add(a, _consts[92]))
	aU = fb
	aV = fc
	aW = t + 12
	goto b2
b3:
	b6 = 1
	m.StepsLeft = b - 1
	fe = Fn7065(m, aU, aV, b6, aW)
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
	ft = Fn5933(m, c, ag, 256, ah, u)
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
	fy = Fn3610(m, n, ai, v)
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
	Fn5932(m, a2, a3)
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
	gm = *(*int32)(unsafe.Add(a, _consts[42]))
	al = gm
	am = ci ^ R - ci
	goto ci
cj:
	a6 = 1
	m.StepsLeft = b - 1
	gp = Fn1604(m, al, a6, a6)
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
	gF = *(*int32)(unsafe.Add(a, _consts[74]))
	an = gF
	goto at
au:
	m.StepsLeft = b - 1
	Fn2345(m, an, 16834645, 0)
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
	Fn2455(m, E)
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
	gN = *(*int32)(unsafe.Add(a, _consts[74]))
	ao = gN
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16834645, 0)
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
	cw = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cw
	bl = cw
	bm = bk
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn6440(m, bl)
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
	hm = *(*int32)(unsafe.Add(a, _consts[74]))
	at = hm
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2345(m, at, 17892304, 0)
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
	hr = *(*int32)(unsafe.Add(a, _consts[75]))
	hs = *(*int32)(unsafe.Add(a, uint32(bn+24)))
	bo = hs
	bp = hr
	goto aP
aQ:
	hu = m.G1
	if hu == 2 {
		goto cB
	}
	au = 16852187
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
	hK = Fn2451(m, au, br, bs)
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
	Fn2474(m, bu)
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
func Fn3661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bE = Fn4449(m, f, 5, 16845851, 3377)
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
	bV = Fn4254(m, c)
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
	cl = Fn4447(m, o, 5, 16845851, 3377)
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
	cB = Fn4254(m, n)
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
	Fn3596(m, K, x)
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
	cJ = Fn3393(m, L, p, D, x)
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
	v = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn7006(m, ad, ac, aQ, Y)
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
	dL = *(*int32)(unsafe.Add(a, _consts[27]))
	af = dL
	goto a5
a6:
	aX = 0
	m.StepsLeft = b - 1
	Fn2345(m, af, 16881461, aX)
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
func Fn3814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	bn = Fn6285(m, o)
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
	br = Fn2461(m, 0, S, an)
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
	bv = Fn3770(m, g, l, p, 11, aE, T)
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
	bz = Fn3767(m, g, l, p, 14, aH, aH)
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
	bD = Fn3770(m, g, l, p, 7, aJ, V)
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
	bH = Fn3770(m, g, l, p, 37, aL, d)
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
func Fn3959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn3797(m, l, i, z, aH, d)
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
	bB = *(*int32)(unsafe.Add(a, _consts[93]))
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
	bE = Fn6292(m, 16928760, 2)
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
	*(*int32)(unsafe.Add(a, _consts[93])) = ae
	goto ah
u:
	aK = 0
	aL = base.B2i32(G&1 == aK)
	if aL == aK {
		goto ai
	}
	m.StepsLeft = b - 1
	bI = Fn6298(m, G)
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
	bK = Fn3770(m, l, e, g, 39, aO, E)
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
	bO = Fn3808(m, l, e, g, 140, aR, aS, aT, aS)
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
	bT = Fn3767(m, l, e, g, 9, aV, aV)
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
	Fn3797(m, l, al, z, A, d)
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
func Fn4324(m *base.Module, l0 int32, l1 int32) int32 {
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
	b0 = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[94])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[94])))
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
	cI = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = cI
	ae = I
	goto at
au:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16929902, ae)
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
		da = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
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
		dc = *(*int32)(unsafe.Add(a, _consts[26]))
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
	dh = Fn5993(m, e, c)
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
	dr = *(*int32)(unsafe.Add(a, _consts[96]))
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
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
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
	dN = Fn6977(m, L, r, 140, N)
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
	if dS != 2718 {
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
	dU = Fn6978(m, r, 140, at, A)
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
func Fn4429(m *base.Module, l0 int32, l1 int32) int32 {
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
	cV = *(*int32)(unsafe.Add(a, _consts[97]))
	ab = cV
	ac = bl
	goto aN
aO:
	if ab == 0 {
		goto aU
	}
	cX = *(*int32)(unsafe.Add(a, _consts[98]))
	if cX == 0 {
		aO = ab
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bm
	ad = bm
	goto aP
aU:
	aO = 18637072
	goto i
aQ:
	m.StepsLeft = b - 1
	cZ = Fn7216(m, ad)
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
	dk = Fn5818(m, P, Q, ag)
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
	dK = *(*int32)(unsafe.Add(a, _consts[97]))
	an = dK
	ao = bG
	goto a0
a1:
	if an == 0 {
		goto a7
	}
	dM = *(*int32)(unsafe.Add(a, _consts[98]))
	if dM == 0 {
		aU = an
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bH
	ap = bH
	goto a2
a7:
	aU = 18637072
	goto l
a3:
	m.StepsLeft = b - 1
	dO = Fn7216(m, ap)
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
	d9 = Fn5818(m, S, R, as)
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
	ez = *(*int32)(unsafe.Add(a, _consts[97]))
	ax = ez
	ay = bZ
	goto bg
bh:
	if ax == 0 {
		goto bn
	}
	eB = *(*int32)(unsafe.Add(a, _consts[98]))
	if eB == 0 {
		aZ = ax
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = b0
	az = b0
	goto bi
bn:
	aZ = 18637072
	goto o
bj:
	m.StepsLeft = b - 1
	eD = Fn7216(m, az)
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
	eY = Fn5818(m, V, W, aC)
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
func Fn4852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bT, bU, bV, bW, bX, g, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, l, n, e, a5, a6, ax, Y, Z, A, B, b8, b9, ca, cb, cc int32
	var cd, ce, h, cf, cg, a7, aa, o, ch, ci, cj, a8, ay, a9, ck, cl int32
	var ab, c, cm, cn, ac, co, ba, bb, cp, cq, bc, K, d, cr, L, cs int32
	var bd, be, az, ad, ae, f, i, j, ct, af, aA, aB, cu, bf, cv, cw int32
	var bg, cx, bh, cy, aC, bi, N, cz, bj, cA, cB, ag, ah, ai, H, cC int32
	var bk, cD, cE, cF, cG, cH, aD, cI, cJ, cK, aE, aj, bl, cL, ak, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, bm, bn, cU, cV, al, cW, bo, cX, bp int32
	var aF, cY, cZ, c0, c1, c2, c3, aG, c4, c5, c6, bq, c7, C, c8, c9 int32
	var am, da, br, db, dc, bs, aH, bt, dd, de, O, an, df, dg, dh, di int32
	var dj, dk, D, dl, dm, dn, do, dp, dq, dr, ao, aI, aJ, aK, aL, aM int32
	var aN, ds, dt, du, dv, dw, dx, dy, dz, bu, dA, dB, bv, dC, dD, dE int32
	var dF, dG, dH, dI, E, dJ, dK, dL, bw, dM, aO, dN, bx, ap, dO, aq int32
	var P, I, dP, dQ, dR, ar, dS, by, aP, bz, dT, bA, bB, dU, dV, as int32
	var at, au, dW, dX, dY, dZ, d0, d1, F, d2, d3, d4, d5, d6, d7, d8 int32
	var av, aQ, aR, aS, aT, aU, aV, d9, ea, eb, ec, ed, ee, ef, eg, bC int32
	var eh, ei, bD, ej, ek, el, em, en, eo, ep, G, eq, er, es, bE, et int32
	var bF, bG, bH, aW, bI, eu, aw, aX, aY, aZ, a0, a1, a2, a3, a4, ev int32
	var bJ, ew, ex, Q, R, J, S, T, U, V, W, X, ey, ez, eA, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, eB, eC, eD, p, q, r, s, t int32
	var u, v, w, x, y, eE, eF, eG, eH, eI, eJ, k, eK, eL, eM int32
	z = 0
	bT = m.G1
	if bT == 2 {
		goto i
	}
	l = l0
	n = l1
	e = l2
	a5 = z
	a6 = z
	ax = z
	Y = z
	Z = z
	A = z
	B = z
j:
	b8 = m.G1
	if b8 == 2 {
		goto k
	}
	h = z
l:
	cf = m.G1
	if cf == 0 {
		goto m
	}
	aa = a5
	o = a6
n:
	ch = m.G1
	if ch == 0 {
		goto o
	}
	ab = aa
	c = ax
p:
	cm = m.G1
	if cm == 0 {
		goto q
	}
	ac = ab
r:
	co = m.G1
	ba = 0
	if base.B2i32(co == ba)|base.B2i32(h == ba) != 0 {
		goto s
	}
	bc = Y
t:
	K = ac
	d = bc
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	az = l
	ad = n
	ae = K
	f = Z
	i = A
	j = B
w:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	aB = az
y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	bg = aB
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	ag = bg
	ah = ad
	ai = e
	H = ae
E:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	C = ah
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	am = ag
I:
	da = m.G1
	if da == 0 {
		goto J
	}
	O = am
	an = ai
K:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	aO = an
M:
	dN = m.G1
	if dN == 0 {
		bG = O
		bH = C
		aW = aO
		bI = H
		goto N
	}
	bx = O
	ap = aO
O:
	dO = m.G1
	if dO == 0 {
		goto P
	}
	aq = bx
	P = C
	I = H
Q:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
S:
	dR = m.G1
	if dR == 0 {
		goto T
	}
	as = aq
	at = P
	au = ap
U:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	bF = au
W:
	bG = as
	bH = at
	aW = bF
	bI = I
N:
	eu = m.G1
	if eu == 0 {
		goto X
	}
	aw = bG
	aX = bH
	aY = aW
	aZ = bI
	a0 = c
	a1 = d
	a2 = f
	a3 = i
	a4 = j
Y:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
aa:
	ex = m.G1
	if ex == 0 {
		goto ab
	}
	Q = aw
	R = aX
	J = aY
	S = aZ
	T = a0
	U = a1
	V = a2
	W = a3
	X = a4
c:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 7) != 0 {
		goto ac
	}
ad:
	eA = m.G1
	if eA == 0 {
		goto ae
	}
	bK = Q
	bL = R
	bM = J
	bN = S
	bO = T
	bP = U
	bQ = V
	bR = W
	bS = X
af:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(h == 8) != 0 {
		goto ag
	}
ah:
	eD = m.G1
	if eD == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 40
	bX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = bY
	n = b7
	e = bZ
	a5 = b0
	a6 = b1
	ax = b2
	Y = b3
	Z = b4
	A = b5
	B = b6
	goto j
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = y
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eJ)))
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
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 40
	m.StepsLeft = b
	return 0
k:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	h = ce
	goto l
m:
	cg = m.G0
	a7 = cg - 16
	m.G0 = a7
	aa = base.B2i32(l <= 0)
	o = a7
	goto n
o:
	if aa != 0 {
		aw = l
		aX = n
		aY = e
		aZ = aa
		a0 = ax
		a1 = Y
		a2 = Z
		a3 = A
		a4 = B
		goto Y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	cj = m.G0
	a8 = 16
	ay = cj - a8
	m.G0 = ay
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = a9
	ck = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	m.StepsLeft = b - 1
	cl = Fn6941(m, ck)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + a8
	ab = base.B2i32(cl != 0)
	c = ci
	goto p
q:
	if ab == 0 {
		K = ab
		d = 2
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, _consts[99]))
	ac = cn
	goto r
s:
	bb = 0
	m.StepsLeft = b - 1
	cp = Fn4769(m, ac, bb)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		p = l
		q = n
		r = e
		s = ac
		t = c
		u = Y
		v = Z
		w = A
		x = B
		y = bb
		goto a
	}
	bc = cp
	goto t
v:
	L = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if cs&31 != 12 {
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
	bd = *(*int32)(unsafe.Add(a, uint32(e+16)))
	be = bd & -2
	az = be
	ad = bd
	ae = be
	f = L
	i = n + 4
	j = l - 1
	goto w
x:
	af = az
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 17997600 {
		bg = af
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if aA != 0 {
		af = aA
		goto aj
	}
	aB = aA
	goto y
z:
	m.StepsLeft = b - 1
	Fn2371(m, ae, 17997600)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cv = m.G1
	if cv == bf {
		p = aB
		q = ad
		r = e
		s = ae
		t = c
		u = d
		v = f
		w = i
		x = j
		y = bf
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bh = e + 20
	if ad&1 == 0 {
		goto ak
	}
	aC = bh
al:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	N = c + 4
b:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	bj = aC + 16
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+12)))
	ag = bj
	ah = cz
	ai = aC
	H = cB
	goto E
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(bh)))
	aC = cy
	goto al
d:
	switch c {
	case 0:
		N = 18652948
		goto b
	default:
	case 2:
		goto am
	case 6:
		goto an
	}
	if c&1 != 0 {
		goto ao
	}
	bi = 18654428
ap:
	N = bi
	goto b
an:
	N = 18652944
	goto b
am:
	N = 18652940
	goto b
ao:
	bi = 18652876
	goto ap
F:
	bk = 0
	cD = m.G1
	if cD == 2 {
		goto aq
	}
	aE = ah
	aj = H
	bl = bk
ar:
	cL = m.G1
	if cL != 0 {
		goto as
	}
	ak = 0
at:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto au
	}
	bm = bk
av:
	if base.B2i32(cM == 0)|base.B2i32(bm == 0) != 0 {
		goto aw
	}
	al = aj
ax:
	cW = m.G1
	if cW == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c7 = m.G1
	if c7 == 1 {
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
	C = bq
	goto G
az:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bn
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ak
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	bq = 0
	goto e
aq:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 12
	cH = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(aD)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = cI
	aj = cJ
	bl = cK
	goto ar
as:
	ak = bl
	goto at
au:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bm = cT
	goto av
aw:
	bn = 0
	m.StepsLeft = b - 1
	cU = Fn6971(m, aE, aj, bn)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto az
	}
	al = cU
	goto ax
ay:
	if al == 0 {
		aF = ak
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if bo == 0 {
		aF = ak
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cX&15 != 7 {
		goto aA
	}
	bp = 0
aB:
	aF = bp
f:
	bq = aF
	goto e
aA:
	bp = al
	goto aB
H:
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	am = base.B2i32(C != c9)
	goto I
J:
	if am != 0 {
		bx = am
		ap = ai
		goto O
	}
	if d != 2 {
		goto aC
	}
	br = 0
aD:
	*(*int32)(unsafe.Add(a, uint32(f+80))) = br
	db = *(*int32)(unsafe.Add(a, uint32(C+12)))
	dc = m.G0
	bs = 16
	aH = dc - bs
	m.G0 = aH
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bt
	dd = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	m.StepsLeft = b - 1
	de = Fn6940(m, dd)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bs
	O = db
	an = base.B2i32(de != 0)
	goto K
aC:
	br = d
	goto aD
L:
	dg = m.G1
	if dg == 2 {
		goto aE
	}
	ao = f
	aI = c
	aJ = O
	aK = j
	aL = i
	aM = C
	aN = an
aF:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aG
	}
	bu = 0
aH:
	if base.B2i32(ds == 0)|base.B2i32(bu == 0) != 0 {
		goto aI
	}
	bv = ao
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dM = m.G1
	if dM == 1 {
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
	aO = bw
	goto M
aE:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 28
	dk = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(D)))
	dm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	do = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ao = dl
	aI = dm
	aJ = dn
	aK = do
	aL = dp
	aM = dq
	aN = dr
	goto aF
aL:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = aN
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 28
	bw = 0
	goto g
aG:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bu = dz
	goto aH
aI:
	m.StepsLeft = b - 1
	dA = Fn6996(m, ao, aI, aJ, aK, aL, aM, aN)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aL
	}
	bv = dA
	goto aJ
aK:
	bw = bv
	goto g
P:
	aq = o + 12
	P = o + 8
	I = o + 4
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4864(m, ap, c, aq, P, I, o, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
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
	goto S
T:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	dS = m.G0
	by = 16
	aP = dS - by
	m.G0 = aP
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bz
	dT = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	bA = Fn6940(m, dT)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + by
	if d != 2 {
		goto aM
	}
	bB = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(f+80))) = bB
	dU = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if dU == 0 {
		bK = bA
		bL = P
		bM = ar
		bN = I
		bO = c
		bP = d
		bQ = f
		bR = i
		bS = j
		goto af
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	as = base.B2i32(bA != 0)
	at = dV
	au = ar
	goto U
aM:
	bB = d
	goto aN
V:
	dX = m.G1
	if dX == 2 {
		goto aO
	}
	av = f
	aQ = c
	aR = at
	aS = j
	aT = i
	aU = au
	aV = as
aP:
	d9 = m.G1
	ea = m.G1
	if ea == 2 {
		goto aQ
	}
	bC = 0
aR:
	if base.B2i32(d9 == 0)|base.B2i32(bC == 0) != 0 {
		goto aS
	}
	bD = av
aT:
	ej = m.G1
	if ej == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	et = m.G1
	if et == 1 {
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
	bF = bE
	goto W
aO:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 28
	d1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(F)))
	d3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	av = d2
	aQ = d3
	aR = d4
	aS = d5
	aT = d6
	aU = d7
	aV = d8
	goto aP
aV:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(G))) = av
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = aV
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 28
	bE = 0
	goto h
aQ:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bC = eg
	goto aR
aS:
	m.StepsLeft = b - 1
	eh = Fn6996(m, av, aQ, aR, aS, aT, aU, aV)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aV
	}
	bD = eh
	goto aT
aU:
	bE = bD
	goto h
X:
	m.G0 = o + 16
	m.StepsLeft = b
	return aW
Z:
	bJ = 1
	m.StepsLeft = b - 1
	Fn6954(m, aw, bJ, -1)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == bJ {
		p = aw
		q = aX
		r = aY
		s = aZ
		t = a0
		u = a1
		v = a2
		w = a3
		x = a4
		y = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn2372(m, J, 16872902)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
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
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn2365(m, 16926046, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		p = bK
		q = bL
		r = bM
		s = bN
		t = bO
		u = bP
		v = bQ
		w = bR
		x = bS
		y = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	be = Fn4451(m, K)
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
	bh = Fn4451(m, w)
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
	bk = *(*int32)(unsafe.Add(a, _consts[100]))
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
	bn = Fn6292(m, 16783044, 3)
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
	*(*int32)(unsafe.Add(a, _consts[100])) = ac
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
	bs = Fn6978(m, E, 43, at, O)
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
	bw = Fn6978(m, y, 45, aw, P)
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
	bA = Fn6978(m, s, 43, az, Q)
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
	bE = Fn6978(m, R, r, aA, S)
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
	bI = Fn6978(m, h, 135, aB, T)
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
	bL = Fn1615(m, U, h, d)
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
	bQ = Fn7129(m, d)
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
	bV = *(*int32)(unsafe.Add(a, _consts[101]))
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
	bX = Fn4428(m, g, W)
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
	b1 = Fn6978(m, g, 135, aF, Y)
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
	b4 = Fn1615(m, Z, g, aG)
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
	ca = *(*int32)(unsafe.Add(a, _consts[102]))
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
		J = 18652948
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
	aM = 18654428
aN:
	J = aM
	goto b
aL:
	J = 18652944
	goto b
aK:
	J = 18652940
	goto b
aM:
	aM = 18652876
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
	Fn2345(m, ab, 16935172, c)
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
func Fn5404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ca = Fn5173(m, h, ae, f, d, g)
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
	cg = Fn4254(m, h)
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
	cG = Fn5976(m, ai, aF, aj)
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
	Fn5962(m, ak, ai)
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
	cZ = Fn4254(m, ab)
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
	dq = Fn5976(m, aq, aT, ar)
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
	Fn5962(m, as, aq)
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
	dG = Fn1428(m, l, o)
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
	dN = Fn5405(m, at, av, aw, au)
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
	dR = *(*int32)(unsafe.Add(a, _consts[102]))
	ax = dR
	goto V
W:
	m.StepsLeft = b - 1
	Fn2345(m, ax, 16887532, 0)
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
	dW = *(*int32)(unsafe.Add(a, _consts[102]))
	a6 = dW
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, a6, 16887532, 0)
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
func Fn6128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5885(m, f)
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
	d6 = Fn1919(m, f)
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
	d9 = Fn1926(m, a5)
	a = m.M
	b = m.StepsLeft
	b3 = d9 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = b3
	b5 = ea
	goto aN
aP:
	m.StepsLeft = b - 1
	Fn5875(m, f, ao, 0, a7)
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
	eu = Fn1919(m, c)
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
	ex = *(*int32)(unsafe.Add(a, _consts[38]))
	if ex <= ce {
		bd = 0
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[39])))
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
	eF = Fn4447(m, G, 5, 16845851, 3377)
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
	eK = Fn1953(m, c, L)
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
	Fn6198(m, L, n, l, z, A, H)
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
	Fn5885(m, g)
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
	fg = Fn1919(m, g)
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
	fj = Fn1926(m, bw)
	a = m.M
	b = m.StepsLeft
	cy = fj + 12
	fk = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = cy
	cA = fk
	goto bj
bl:
	m.StepsLeft = b - 1
	Fn5875(m, g, aD, 0, by)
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
	fE = Fn1919(m, c)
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
	fH = *(*int32)(unsafe.Add(a, _consts[38]))
	if fH <= cI {
		bE = 0
		goto l
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cI<<4)+uint32(_consts[39])))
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
	fO = Fn6199(m, ac, aM, ad, aN, aL, aJ)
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
	gf = Fn5956(m, aR)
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
	gk = Fn1962(m, P, C, aS, bI)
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
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[103]))))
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
func Fn6129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5885(m, f)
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
	dv = Fn1919(m, f)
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
	dy = Fn1926(m, aO)
	a = m.M
	b = m.StepsLeft
	bI = dy + 12
	dz = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = bI
	bK = dz
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn5875(m, f, ag, 0, aQ)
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
	dT = Fn1919(m, c)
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
	dW = *(*int32)(unsafe.Add(a, _consts[38]))
	if dW <= bT {
		aW = 0
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bT<<4)+uint32(_consts[39])))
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
	d4 = Fn4447(m, F, 5, 16845851, 3377)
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
	d9 = Fn1953(m, c, J)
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
	Fn6198(m, J, n, l, z, A, G)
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
	Fn5885(m, g)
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
	eF = Fn1919(m, g)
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
	eI = Fn1926(m, bf)
	a = m.M
	b = m.StepsLeft
	cd = eI + 12
	eJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = cd
	cf = eJ
	goto be
bg:
	m.StepsLeft = b - 1
	Fn5875(m, g, av, 0, bh)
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
	e3 = Fn1919(m, c)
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
	e6 = *(*int32)(unsafe.Add(a, _consts[38]))
	if e6 <= cn {
		bn = 0
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cn<<4)+uint32(_consts[39])))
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
	fd = Fn6200(m, c, W, aE, X, aF, aC, aB)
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
	fi = Fn6202(m, c, Y, aH, aG)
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
func Fn6475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cg = Fn6366(m, t, a1)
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
	cG = *(*int32)(unsafe.Add(a, _consts[105]))
	U = cG
	H = a4
	goto ai
aj:
	ao = 0
	m.StepsLeft = c - 1
	cI = Fn7115(m, T, U, ao, ao)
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
	cM = *(*int32)(unsafe.Add(a, _consts[106]))
	ar = cM
	goto ao
ap:
	as = 1
	m.StepsLeft = c - 1
	cO = Fn6978(m, T, ar, as, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = e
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
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = ba
	c4 = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	W = c4
	goto E
F:
	bb = 2
	m.StepsLeft = c - 1
	Fn6437(m, W, bb)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = c9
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
	da = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	db = *(*int32)(unsafe.Add(a, uint32(da+28)))
	I = db
	L = d8
	ad = d7
	goto J
K:
	m.StepsLeft = c - 1
	d9 = Fn6406(m)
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
	dh = Fn6439(m, I, ae, 2)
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
	ax = 3735
	ay = av
	az = 3736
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
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bo
	aB = bo
	aC = aA
	goto aE
aF:
	m.StepsLeft = c - 1
	dH = Fn2501(m, aB, ax, ay, az, aa)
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
func Fn6583(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bF, bG, bH, bI, bJ, am, bK, bL, bM, T, d, aM, bN, bO, bP int32
	var bQ, bR, bS, bT, U, bU, bV, aN, aO, C, bW, bX, bY, an, aP, bZ int32
	var aQ, aR, b0, b1, b2, D, b3, b4, b5, b6, b7, E, b8, b9, ca, cb int32
	var cc, e, F, G, aS, aT, cd, ce, cf, cg, ch, ci, cj, V, ck, cl int32
	var aU, s, H, cm, cn, aV, aW, ao, I, J, co, W, ap, aq, cp, aX int32
	var cq, cr, aY, cs, aZ, ct, X, cu, K, L, N, cv, a0, cw, cx, a1 int32
	var a2, a3, cy, cz, cA, ar, cB, cC, cD, as, at, au, av, cE, cF, cG int32
	var cH, cI, cJ, O, cK, cL, cM, a4, a5, cN, aw, cO, ax, cP, cQ, cR int32
	var cS, cT, cU, i, cV, cW, cX, cY, cZ, c0, t, a6, a7, f, Y, Z int32
	var c1, c2, c3, c4, c5, c6, c7, n, c8, a8, ay, aa, c, c9, a9, da int32
	var db, ab, dc, ac, P, o, p, dd, ba, de, df, ad, dg, bb, bc, az int32
	var dh, bd, di, dj, dk, dl, dm, aA, dn, be, do, dp, dq, dr, ds, dt int32
	var du, bf, dv, bg, dw, ae, dx, bh, bi, dy, dz, g, dA, bj, bk, bl int32
	var dB, bm, dC, dD, dE, dF, dG, dH, dI, aB, dJ, dK, dL, aC, dM, aD int32
	var dN, bn, dO, bo, j, dP, af, dQ, ag, dR, dS, ah, dT, bp, dU, dV int32
	var dW, dX, bq, aE, dY, br, bs, bt, bu, dZ, d0, aF, d1, d2, d3, u int32
	var v, w, x, y, z, d4, d5, d6, d7, d8, d9, k, ea, eb, ec, ed int32
	var ee, aG, aH, ef, eg, eh, ei, ej, ek, aI, el, em, en int32
	var bv, eo, ep, eq, bw, Q, bx, ai, aJ, by, aK, er, bz, q, aj, ak int64
	var R, es, et, r, bA, bB, l, aL, S, eu, bC, al, bD, bE, A, B int64
	h = 0
	bv = 0
	bF = m.G1
	if bF == 2 {
		goto k
	}
	T = l0
	d = l1
	aM = h
l:
	bN = m.G1
	if bN == 2 {
		goto m
	}
	U = h
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	aO = h
	C = aM
p:
	bW = m.G1
	if bW == 0 {
		goto q
	}
r:
	bZ = m.G1
	aQ = 0
	if base.B2i32(bZ == aQ)|base.B2i32(U == aQ) != 0 {
		goto s
	}
t:
	b1 = m.G1
	if b1 == 0 {
		goto g
	}
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(U == 1) != 0 {
		goto v
	}
	aw = d
w:
	cO = m.G1
	if cO == 0 {
		goto x
	}
	ax = aw
y:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(U == 2) != 0 {
		goto z
	}
g:
	ee = m.G1
	if ee == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
k:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(am)))
	bL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	T = bK
	d = bL
	aM = bM
	goto l
b:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aH
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = T
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = C
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	m.StepsLeft = b
	return
m:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	U = bT
	goto n
o:
	bV = m.G0
	aN = bV - 16
	m.G0 = aN
	aO = base.B2i32(d == 0)
	C = aN
	goto p
q:
	if aO != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if bX&31 != 12 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	an = bY & -2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 18008752 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(an+52)))
	if aP != 0 {
		an = aP
		goto C
	}
c:
	goto r
s:
	aR = 0
	m.StepsLeft = b - 1
	Fn6581(m, T, d, aR)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aG = d
		aH = aR
		goto b
	}
	goto t
v:
	D = 0
	b3 = m.G1
	if b3 == 2 {
		goto D
	}
	e = d
	F = D
	G = D
	aS = D
	aT = D
E:
	cd = m.G1
	if cd == 2 {
		goto F
	}
	V = D
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
	s = aS
	H = aT
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	ao = F
	I = G
	J = s
K:
	co = m.G1
	if co == 0 {
		goto L
	}
	aq = ao
M:
	cp = m.G1
	aX = 0
	if base.B2i32(cp == aX)|base.B2i32(V == aX) != 0 {
		goto N
	}
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	aY = aq
Q:
	cs = m.G1
	if cs == 0 {
		goto R
	}
	K = aY
	L = I
	N = J
d:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(V == 1) != 0 {
		goto S
	}
T:
	cx = m.G1
	if cx == 0 {
		goto U
	}
	a1 = K
	a2 = L
	a3 = N
V:
	cy = m.G1
	if cy == 0 {
		goto W
	}
	ar = a1
X:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(V == 2) != 0 {
		goto Y
	}
Z:
	cD = m.G1
	if cD == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = 1
	cN = m.G1
	if cN == a5 {
		aG = d
		aH = a5
		goto b
	}
	aw = a4
	goto w
D:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e = b8
	F = b9
	G = cc
	aS = ca
	aT = cb
	goto E
e:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = av
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = at
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	a4 = 0
	goto h
F:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	V = cj
	goto G
H:
	cl = m.G0
	aU = cl - 16
	m.G0 = aU
	s = base.B2i32(e == 0)
	H = aU
	goto I
J:
	if s != 0 {
		K = F
		L = G
		N = s
		goto d
	}
	if e&3 != 0 {
		K = F
		L = G
		N = s
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn&31 != 12 {
		K = F
		L = G
		N = s
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aW = aV & -2
	ao = aW
	I = aV
	J = aW
	goto K
L:
	W = ao
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 18008752 {
		aY = W
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ap != 0 {
		W = ap
		goto ab
	}
	aq = ap
	goto M
N:
	m.StepsLeft = b - 1
	Fn2371(m, J, 18008752)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		as = aq
		at = I
		au = J
		av = 0
		goto e
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aZ = e + 20
	if I&1 == 0 {
		goto ac
	}
	X = aZ
ad:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(X+28))))
	if cu&14336 == 6144 {
		a1 = X
		a2 = I
		a3 = J
		goto V
	}
	m.G0 = H + 16
	a4 = X
	goto h
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = ct
	goto ad
S:
	m.StepsLeft = b - 1
	Fn2372(m, e, 16859712)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cw = m.G1
	if cw == a0 {
		as = K
		at = L
		au = N
		av = a0
		goto e
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cz = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	cA = Fn4410(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H))) = cA
	ar = cz
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2345(m, ar, 16958983, H)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		as = ar
		at = a2
		au = a3
		av = 2
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eo = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = eo
	ax = C + 8
	goto y
z:
	cQ = m.G1
	if cQ == 2 {
		goto ae
	}
	t = ax
	a6 = h
	a7 = h
	f = T
	Y = h
	Z = h
	bw = bv
	Q = bv
af:
	c1 = m.G1
	if c1 == 2 {
		goto ag
	}
	n = h
ah:
	c8 = m.G1
	if c8 == 0 {
		goto ai
	}
	aa = a6
	c = a7
	ai = bw
aj:
	c9 = m.G1
	a9 = 0
	if base.B2i32(c9 == a9)|base.B2i32(n == a9) != 0 {
		goto ak
	}
	ab = aa
al:
	dc = m.G1
	if dc == 0 {
		goto am
	}
	ac = t
	P = ab
	o = Y
	p = Z
	aK = ai
an:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(n == 1) != 0 {
		goto ao
	}
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
	ad = ac
	q = aK
	aj = Q
ar:
	dg = m.G1
	if dg == 0 {
		goto as
	}
	az = ad
	R = aj
at:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(n == 2) != 0 {
		goto au
	}
	aD = az
av:
	dN = m.G1
	if dN == 0 {
		j = aD
		S = R
		goto i
	}
	bn = aD
	aL = R
aw:
	dO = m.G1
	if dO != 0 {
		goto ax
	}
	bo = base.I32_wrap_i64(aL)
ay:
	j = bo
	S = aL
i:
	dP = m.G1
	if dP != 0 {
		goto az
	}
	af = base.B2i32(q&1 == 0)
aA:
	dQ = m.G1
	if dQ == 0 {
		goto aB
	}
	ag = af
aC:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(n == 3) != 0 {
		goto aD
	}
	bC = q
aE:
	ah = ag
	al = bC
aF:
	dT = m.G1
	if dT != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = al
	bp = base.B2i32(j&1 == 0)
aH:
	dU = m.G1
	if bp|dU != 0 {
		goto aI
	}
	aE = j >> 1
aJ:
	dY = m.G1
	if dY == 0 {
		goto aK
	}
	br = aE
	bs = ah
	bt = o
	bu = p
	bD = al
	bE = S
aL:
	dZ = m.G1
	if dZ == 0 {
		goto aM
	}
	aF = f
aN:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(n == 5) != 0 {
		goto aO
	}
aP:
	d3 = m.G1
	if d3 == 0 {
		goto aQ
	}
j:
	ed = m.G1
	if ed == 1 {
		aG = ax
		aH = 2
		goto b
	}
	goto g
ae:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 40
	cU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ep = *(*int64)(unsafe.Add(a, uint32(i)+16))
	eq = *(*int64)(unsafe.Add(a, uint32(i)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = c0
	a6 = cX
	a7 = cW
	f = cV
	Y = cY
	Z = cZ
	bw = ep
	Q = eq
	goto af
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = z
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = y
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 40
	goto j
ag:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	n = c7
	goto ah
ai:
	a8 = m.G0
	ay = a8 + -64
	m.G0 = ay
	bx = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = bx
	aa = a8 + -40
	c = ay
	ai = bx
	goto aj
ak:
	m.StepsLeft = b - 1
	da = Fn6582(m, aa)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = t
		v = aa
		w = f
		x = Y
		y = Z
		A = ai
		B = Q
		z = 0
		goto a
	}
	ab = da
	goto al
am:
	if ab != 0 {
		br = t
		bs = ab
		bt = Y
		bu = Z
		bD = ai
		bE = Q
		goto aL
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aJ
	by = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = by
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = by
	ac = c + 16
	P = c + 8
	o = c + 56
	p = c + 48
	aK = aJ
	goto an
ao:
	m.StepsLeft = b - 1
	Fn6576(m, ac, P, o, p)
	a = m.M
	b = m.StepsLeft
	ba = 1
	de = m.G1
	if de == ba {
		u = ac
		v = P
		w = f
		x = o
		y = p
		A = aK
		B = Q
		z = ba
		goto a
	}
	goto ap
aq:
	er = *(*int64)(unsafe.Add(a, uint32(c)+56))
	bz = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ad = base.B2i32(bz&1 == 0)
	q = er
	aj = bz
	goto ar
as:
	if ad != 0 {
		bn = ad
		aL = aj
		goto aw
	}
	ak = aj >> 1
	bb = base.B2i32(2147483647 < uint64(ak+1073741824))
	if bb != 0 {
		az = bb
		R = ak
		goto at
	}
	bc = 1
	j = base.I32_wrap_i64(ak)<<(uint(bc)%32) | bc
	S = ak
	goto i
au:
	bd = 0
	di = m.G1
	if di == 2 {
		goto aR
	}
	r = R
	be = bd
	bA = 0
aS:
	do = m.G1
	if do == 2 {
		goto aT
	}
	bf = bd
aU:
	dv = m.G1
	if dv == 0 {
		goto aV
	}
	ae = be
	l = bA
aW:
	dx = m.G1
	bh = 0
	if base.B2i32(dx == bh)|base.B2i32(bf == bh) != 0 {
		goto aX
	}
	g = ae
aY:
	dA = m.G1
	if dA == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dM = m.G1
	if dM == 1 {
		u = az
		v = P
		w = f
		x = o
		y = p
		A = q
		B = R
		z = 2
		goto a
	}
	aD = aC
	goto av
aR:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 20
	dm = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dm)))
	es = *(*int64)(unsafe.Add(a, uint32(aA)))
	et = *(*int64)(unsafe.Add(a, uint32(aA)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	r = es
	be = dn
	bA = et
	goto aS
a0:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = r
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(aB)+12)) = l
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	aC = 0
	goto f
aT:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bf = du
	goto aU
aV:
	if !(uint64(r+1073741824) <= 2147483647) {
		bB = r >> 63
		dw = *(*int32)(unsafe.Add(a, _consts[42]))
		ae = dw
		l = bB ^ r - bB
		goto aW
	}
	bg = 1
	aC = base.I32_wrap_i64(r)<<(uint(bg)%32) | bg
	goto f
aX:
	bi = 1
	m.StepsLeft = b - 1
	dy = Fn1604(m, ae, 2, bi)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == bi {
		goto a0
	}
	g = dy
	goto aY
aZ:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if bj&16384 != 0 {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(dB))) = l
	if 4294967296 <= uint64(l) {
		goto a2
	}
	bm = base.B2i32(base.I32_wrap_i64(l) != 0)
a3:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bm
a4:
	if r < 0 {
		goto a5
	}
a6:
	aC = g
	goto f
a1:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = l
	if base.I32_wrap_i64(l) != 0 {
		goto a7
	}
	bk = 0
a8:
	if 4294967296 <= uint64(l) {
		goto a9
	}
	bl = bk
ba:
	*(*int32)(unsafe.Add(a, uint32(g))) = bj&-16744449 | bl
	goto a4
a7:
	bk = 32768
	goto a8
a9:
	bl = 65536
	goto ba
a2:
	bm = 2
	goto a3
a5:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dC & -8193
	goto a6
ax:
	bo = bn
	goto ay
az:
	af = P
	goto aA
aB:
	if af == 0 {
		ah = af
		al = q >> 1
		goto aF
	}
	ag = base.I32_wrap_i64(q)
	goto aC
aD:
	m.StepsLeft = b - 1
	eu = Fn4281(m, ag)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		u = j
		v = ag
		w = f
		x = o
		y = p
		A = q
		B = S
		z = 3
		goto a
	}
	bC = eu
	goto aE
aG:
	bp = ah
	goto aH
aI:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(n == 4) != 0 {
		goto bb
	}
	bq = j
bc:
	aE = bq
	goto aJ
bb:
	m.StepsLeft = b - 1
	dW = Fn4254(m, j)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		u = j
		v = ah
		w = f
		x = o
		y = p
		A = al
		B = S
		z = 4
		goto a
	}
	bq = dW
	goto bc
aK:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aE
	m.G0 = c - -64
	goto j
aM:
	d0 = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = d0
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2345(m, aF, 16865248, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		u = br
		v = bs
		w = aF
		x = bt
		y = bu
		A = bD
		B = bE
		z = 5
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = C + 16
	goto B
}
func Fn6585(m *base.Module, l0 int32) int32 {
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
	if ad == 18008752 {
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
	Fn2371(m, L, 18008752)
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
	Fn2372(m, u, 16859712)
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
	cp = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	cq = Fn4410(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	az = cp
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2345(m, az, 16958983, J)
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
	Fn5918(m, d)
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
	cN = Fn6575(m, t, af)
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
	Fn6672(m, ah, e, bk)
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
	Fn2819(m, d, R)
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
	Fn2819(m, d, S)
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
	Fn2819(m, d, T)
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
	Fn2819(m, d, U)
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
	Fn2819(m, d, f)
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
	Fn2819(m, d, e)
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
	Fn2455(m, d)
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
	dm = *(*int32)(unsafe.Add(a, _consts[11]))
	aT = dm
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2345(m, aT, 16814628, 0)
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
func Fn6836(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn6833(m, b)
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
	Fn2819(m, b, c)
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
	Fn2819(m, b, c)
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
	Fn2819(m, b, c)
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
	Fn6834(m, b, c)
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
	Fn2819(m, b, c)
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
	z = *(*int32)(unsafe.Add(a, _consts[4]))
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
func Fn7270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	bB = Fn6366(m, t, ag)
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
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aP
	Q = aP
	goto N
O:
	aR = 1
	m.StepsLeft = b - 1
	Fn6950(m, Q, aR)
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
func Fn7693(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16869629
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16886502
	*(*int32)(unsafe.Add(a, uint32(f))) = 16922807
	J = f
	goto P
Q:
	m.StepsLeft = b - 1
	bS = Fn8169(m, 18622928, 16974679, J)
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
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16869629
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16886502
	*(*int32)(unsafe.Add(a, uint32(g))) = 16921418
	K = g
	goto aa
ab:
	m.StepsLeft = b - 1
	cp = Fn8169(m, 18622928, 16974679, K)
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
func Fn7724(m *base.Module, l0 int32, l1 int32) {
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
	g = 16863798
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
	Fn8100(m, 16848877, 16886418, 310, 16791026)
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
	b = 16914324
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
	b = 16917665
	d = 2
	f = e
	goto a
s:
	b = 16791306
	d = A
	f = e
	goto a
u:
	b = 16913416
	d = 8
	f = e
	goto a
w:
	b = 16856317
	d = 5
	f = e
	goto a
y:
	b = 16837394
	d = 9
	f = e
	goto a
A:
	b = 16836156
	d = 3
	f = e
	goto a
C:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	aq = b6 & 4
	if aq != 0 {
		goto ak
	}
	ar = 16927972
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
	ar = 16927971
	goto al
am:
	as = 3
	goto an
E:
	b = 16848193
	d = 4
	f = e
	goto a
G:
	b = 16850792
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
	Fn7582(m, F, E, H, G, 330, j)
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
func Fn7725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bV, bW, bX, bY, bZ, c, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, f, w, J, aW, aX, aY, aZ, a0 int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, ch, ci, cj, ck, cl, cm, cn int32
	var x, co, cp, a1, a2, cq, cr, a3, cs, K, L, j, n, N, ct, a4 int32
	var O, cu, cv, cw, cx, cy, P, cz, cA, cB, cC, o, Q, p, R, cD int32
	var cE, cF, cG, cH, cI, cJ, aI, cK, a5, a6, g, y, cL, cM, aJ, a7 int32
	var a8, S, cN, a9, cO, cP, ba, T, cQ, U, aK, cR, bb, bc, cS, bd int32
	var cT, cU, be, bf, bg, cV, cW, cX, cY, cZ, c0, V, c1, c2, c3, c4 int32
	var c5, c6, c7, aL, c8, aM, z, c9, bh, bi, A, B, C, q, D, E int32
	var F, k, r, bj, bk, l, h, da, db, bl, dc, W, i, dd, de, df int32
	var dg, dh, di, dj, dk, aN, dl, dm, bm, dn, do, bn, dp, dq, bo, bp int32
	var dr, ds, dt, du, dv, dw, dx, bq, dy, dz, dA, dB, dC, dD, dE, br int32
	var dF, dG, s, aO, dH, bs, dI, dJ, dK, dL, dM, dN, dO, dP, bt, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, bu, dY, dZ, d0, d1, d2, d3, d4, bv int32
	var d5, d6, d7, d8, d9, ea, eb, bw, ec, ed, t, aP, ee, bx, ef, eg int32
	var eh, ei, ej, ek, el, em, by, en, eo, ep, eq, er, bz, es, et, bA int32
	var eu, ev, ew, ex, ey, bB, ez, eA, aQ, eB, eC, bC, X, eD, eE, Y int32
	var aR, Z, aa, eF, ab, aS, bD, eG, ac, eH, bE, eI, eJ, eK, eL, eM int32
	var bF, eN, eO, ad, G, eP, eQ, eR, eS, eT, eU, eV, bG, eW, eX, bH int32
	var eY, eZ, bI, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, bJ, fa, fb int32
	var fc, bK, fd, ae, fe, af, ff, H, bL, fg, fh, fi, bM, ag, I, bN int32
	var aT, bO, fj, bP, ah, bQ, bR, bS, ai, aj, fk, fl, u, v, fm, aU int32
	var aV, fn, fo, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, fp, fq, fr, fs, ft, fu, d, fv, fw, fx int32
	var fy, bT, bU, fz int64
	_, _, _ = dI, ef, eF
	e = 0
	bV = m.G1
	if bV == 2 {
		goto l
	}
	f = l0
	w = l1
	J = l2
	aW = e
	aX = e
	aY = e
	aZ = e
	a0 = e
	az = e
	aA = e
	aB = e
	aC = e
	aD = e
	aE = e
	aF = e
	aG = e
	aH = e
m:
	ch = m.G1
	if ch == 2 {
		goto n
	}
	x = e
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	K = aW
	L = aX
	j = aY
	n = aZ
	N = a0
q:
	ct = m.G1
	a4 = 0
	if base.B2i32(ct == a4)|base.B2i32(x == a4) != 0 {
		goto r
	}
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	aM = J
	z = N
u:
	c9 = m.G1
	if c9 == 0 {
		goto v
	}
	bh = f
	bi = aM
	A = aA
	B = aB
	C = aC
	q = aD
	D = aE
	E = aF
	F = aG
w:
	k = bh
	r = bi
	bj = K
	bk = L
	l = az
	h = aH
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da == 0 {
		goto y
	}
	W = bj
	i = bk
z:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(x == 1) != 0 {
		goto A
	}
B:
	eA = m.G1
	if eA != 0 {
		goto C
	}
	aQ = base.B2i32(z == 0)
D:
	eB = m.G1
	if eB == 0 {
		goto E
	}
	ac = aQ
F:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(x == 2) != 0 {
		goto G
	}
	ae = ac
H:
	fe = m.G1
	if fe == 0 {
		goto I
	}
	bR = ae
	bS = i
	ai = l
	aj = h
J:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(x == 3) != 0 {
		goto K
	}
L:
	u = ai
	v = aj
a:
	fm = m.G1
	if fm == 0 {
		goto M
	}
c:
	fo = m.G1
	if fo == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
l:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 68
	bZ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = b0
	w = cg
	J = b1
	aW = b2
	aX = b3
	aY = b4
	aZ = b5
	a0 = b6
	az = b7
	aA = b8
	aB = b9
	aC = ca
	aD = cb
	aE = cc
	aF = cd
	aG = ce
	aH = cf
	goto m
b:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = ay
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ax
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 68
	m.StepsLeft = b
	return
n:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	x = cn
	goto o
p:
	cp = m.G0
	a1 = cp - 16
	m.G0 = a1
	a2 = f + 296
	cq = *(*int32)(unsafe.Add(a, uint32(a2)))
	cr = *(*int32)(unsafe.Add(a, uint32(f+288)))
	a3 = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	K = cs
	L = a2
	j = a1
	n = a3
	N = cq - a3
	goto q
r:
	O = 0
	cu = m.G1
	if cu == 2 {
		goto P
	}
	o = K
	Q = w
	p = N
	R = O
Q:
	cD = m.G1
	if cD == 2 {
		goto R
	}
	aI = O
S:
	cK = m.G1
	if cK == 0 {
		goto T
	}
	a6 = O
	g = R
	y = O
U:
	cL = m.G1
	if cL == 0 {
		goto V
	}
W:
	cN = m.G1
	a9 = 0
	if base.B2i32(cN == a9)|base.B2i32(aI == a9) != 0 {
		goto X
	}
	ba = o
Y:
	T = ba
Z:
	cQ = m.G1
	if cQ == 0 {
		goto aa
	}
ab:
	U = T
	aK = g
d:
	cR = m.G1
	if cR == 0 {
		goto ac
	}
	bb = U
	bc = aK
ad:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(aI == 1) != 0 {
		goto ae
	}
af:
	cU = m.G1
	if cU == 0 {
		goto ag
	}
e:
	c4 = m.G1
	if c4 == 1 {
		ak = f
		al = J
		am = K
		an = L
		ao = N
		ap = az
		aq = aA
		ar = aB
		as = aC
		at = aD
		au = aE
		av = aF
		aw = aG
		ax = aH
		ay = 0
		goto b
	}
	goto s
P:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	cA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = cz
	Q = cA
	p = cB
	R = cC
	goto Q
f:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bg
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(V))) = be
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bf
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	goto e
R:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aI = cJ
	goto S
T:
	if p == 0 {
		goto ah
	}
	if 1073741824 <= uint32(p) {
		bb = o
		bc = R
		goto ad
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	a6 = base.B2i32(a5 == 0)
	g = p << 2
	y = a5
	goto U
ah:
	U = 0
	aK = R
	goto d
V:
	if a6 != 0 {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y+8)))
	a7 = cM - aJ
	a8 = y + aJ
	S = (-12 - a8) & 3
	if uint32(a7) < uint32(S) {
		goto g
	}
	if !(uint32(a7-S) < uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(y+8))) = g + aJ + S
		T = S + (a8 + 12)
		goto Z
	}
g:
	goto W
X:
	m.StepsLeft = b - 1
	cO = Fn7533(m, o, g, 4)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		be = o
		bf = g
		bg = 0
		goto f
	}
	ba = cO
	goto Y
aa:
	if g == 0 {
		U = T
		aK = g
		goto d
	}
	base.MemoryFill(m, T, int32(0), g)
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = U
	goto e
ae:
	m.StepsLeft = b - 1
	Fn7532(m)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cT = m.G1
	if cT == bd {
		be = bb
		bf = bc
		bg = bd
		goto f
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if J == 0 {
		aL = 1
		goto h
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+478))))
	if c6 != 0 {
		aL = 0
		goto h
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+476))))
	aL = base.B2i32(c7&2 == 0)
h:
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	aM = base.B2i32(uint32(c8) <= uint32(n))
	z = aL
	goto u
v:
	if aM != 0 {
		goto c
	}
	bh = 0
	bi = n * 24
	A = f + 264
	B = f + 4
	C = f + 364
	q = f + 380
	D = f + 292
	E = f + 452
	F = f + 296
	goto w
y:
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	bl = db + r
	dc = *(*int32)(unsafe.Add(a, uint32(bl)))
	W = dc
	i = bl
	goto z
A:
	de = m.G1
	if de == 2 {
		goto ai
	}
	aN = 0
aj:
	dl = m.G1
	if dl != 0 {
		goto ak
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = base.B2i32(uint32(dm) <= uint32(k))
al:
	dn = m.G1
	if bm|dn == 0 {
		goto am
	}
	dq = m.G1
	bo = 0
	if base.B2i32(dq == bo)|base.B2i32(aN == bo) != 0 {
		goto an
	}
ao:
	dW = m.G1
	if dW == 0 {
		goto ap
	}
aq:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aN == 1) != 0 {
		goto ar
	}
as:
	et = m.G1
	if et == 0 {
		goto at
	}
i:
	bB = 1
	ez = m.G1
	if ez == bB {
		ak = k
		al = r
		am = W
		an = i
		ao = z
		ap = l
		aq = A
		ar = B
		as = C
		at = q
		au = D
		av = E
		aw = F
		ax = h
		ay = bB
		goto b
	}
	goto B
j:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bA
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	goto i
ai:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aN = dk
	goto aj
ak:
	bm = 0
	goto al
am:
	do = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bn = do + k<<2
	dp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dp != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = W
	goto i
an:
	bp = 0
	dr = m.G1
	if dr == 2 {
		goto au
	}
	bq = bp
av:
	dy = m.G1
	if dy == 2 {
		goto aw
	}
	br = bp
ax:
	dF = m.G1
	if dF == 0 {
		goto ay
	}
	aO = bq
az:
	dH = m.G1
	bs = 0
	if base.B2i32(dH == bs)|base.B2i32(br == bs) != 0 {
		goto aA
	}
aB:
	dK = m.G1
	if dK == 0 {
		goto aC
	}
aD:
	dV = m.G1
	if dV == 1 {
		bA = 0
		goto j
	}
	goto ao
au:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bq = dx
	goto av
aE:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + bt
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + bt
	goto aD
aw:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	br = dE
	goto ax
ay:
	dG = m.G0
	s = dG - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 53
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16786257
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 16886418
	*(*int32)(unsafe.Add(a, uint32(s))) = 16848858
	aO = s
	goto az
aA:
	m.StepsLeft = b - 1
	dI = Fn8169(m, 18622928, 16974679, aO)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bu = 0
	dY = m.G1
	if dY == 2 {
		goto aF
	}
	bv = bu
aG:
	d5 = m.G1
	if d5 == 2 {
		goto aH
	}
	bw = bu
aI:
	ec = m.G1
	if ec == 0 {
		goto aJ
	}
	aP = bv
aK:
	ee = m.G1
	bx = 0
	if base.B2i32(ee == bx)|base.B2i32(bw == bx) != 0 {
		goto aL
	}
aM:
	eh = m.G1
	if eh == 0 {
		goto aN
	}
aO:
	bz = 1
	es = m.G1
	if es == bz {
		bA = bz
		goto j
	}
	goto as
aF:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bv = d4
	goto aG
aP:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + by
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aP
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + by
	goto aO
aH:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bw = eb
	goto aI
aJ:
	ed = m.G0
	t = ed - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 54
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16786257
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16886418
	*(*int32)(unsafe.Add(a, uint32(t))) = 16922785
	aP = t
	goto aK
aL:
	m.StepsLeft = b - 1
	ef = Fn8169(m, 18622928, 16974679, aP)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aQ = W
	goto D
E:
	if aQ != 0 {
		u = l
		v = h
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if eC != 0 {
		u = l
		v = h
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if bC < 0 {
		goto aQ
	}
aR:
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = eG
	goto F
aQ:
	X = *(*int32)(unsafe.Add(a, uint32(i+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(q)))
	eE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	Y = 0
	aR = eD - 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(uint32(aR-Y)>>1) + Y
	aa = *(*int32)(unsafe.Add(a, uint32(eE+Z<<2)))
	if aa == X {
		bD = Z
		goto aT
	}
	eF = base.B2i32(uint32(aa) < uint32(X))
	if uint32(aa) < uint32(X) {
		goto aU
	}
	ab = Y
aV:
	if uint32(aa) < uint32(X) {
		goto aW
	}
	aS = Z - 1
aX:
	if uint32(ab) <= uint32(aS) {
		Y = ab
		aR = aS
		goto aS
	}
	bD = ab - 1
aT:
	if bC+bD < 0 {
		u = l
		v = h
		goto a
	}
	goto aR
aU:
	ab = Z + 1
	goto aV
aW:
	aS = aR
	goto aX
G:
	bE = 0
	eI = m.G1
	if eI == 2 {
		goto aY
	}
	ad = C
	G = ac
aZ:
	eP = m.G1
	if eP == 2 {
		goto a0
	}
	bG = bE
a1:
	eW = m.G1
	eX = m.G1
	if eX != 0 {
		goto a2
	}
	bH = base.B2i32(G == 0)
a3:
	if eW|bH == 0 {
		goto a4
	}
a5:
	eZ = m.G1
	bI = 0
	if base.B2i32(eZ == bI)|base.B2i32(bG == bI) != 0 {
		goto a6
	}
a7:
	e1 = m.G1
	if e1 == 0 {
		goto a8
	}
a9:
	e2 = m.G1
	if e2 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fd = m.G1
	if fd == 1 {
		ak = k
		al = r
		am = ac
		an = i
		ao = z
		ap = l
		aq = A
		ar = B
		as = C
		at = q
		au = D
		av = E
		aw = F
		ax = h
		ay = 2
		goto b
	}
	ae = bK
	goto H
aY:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(bF)))
	eO = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ad = eN
	G = eO
	goto aZ
bb:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ad
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = G
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 8
	bK = 0
	goto k
a0:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bG = eV
	goto a1
a2:
	bH = bE
	goto a3
a4:
	eY = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if uint32(G) <= uint32(eY) {
		goto a9
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn8100(m, 16848877, 16886418, 310, 16791026)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bb
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	e3 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	bK = e3 + G<<3 - 8
	goto k
I:
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	ff = base.B2i32(af == 0)
	if af == 0 {
		u = ff
		v = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(ae)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	fg = base.B2i32(bL == 95)
	if bL == 95 {
		u = fg
		v = h
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(i+8)))
	fi = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bM = 0
	ag = H
	I = af
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) < 8 {
		goto bd
	}
	bN = 8
	fy = *(*int64)(unsafe.Add(a, uint32(ag)))
	bT = fy ^ base.I64_extend_i32_u(bM)*72340172838076673
	bU = -9187201950435737472
	if (72340172838076672-bT|bT)&bU == bU {
		ag = ag + bN
		I = I - bN
		goto bc
	}
be:
	aT = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = aT + ag
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if fj == bM {
		ah = bO
		goto bg
	}
	bP = aT + 1
	if I != bP {
		aT = bP
		goto bf
	}
bh:
	ah = 0
bg:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	if ah != 0 {
		goto bi
	}
	bQ = af
bj:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bQ
	fz = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = fz
	bR = H
	bS = ah
	ai = fh
	aj = fi
	goto J
bd:
	if I == 0 {
		goto bh
	}
	goto be
bi:
	bQ = ah - H
	goto bj
K:
	m.StepsLeft = b - 1
	Fn7582(m, B, A, aj, ai, 329, j)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		ak = k
		al = r
		am = bR
		an = bS
		ao = z
		ap = ai
		aq = A
		ar = B
		as = C
		at = q
		au = D
		av = E
		aw = F
		ax = aj
		ay = 3
		goto b
	}
	goto L
M:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	aV = k + 1
	fn = base.B2i32(uint32(n+aV) < uint32(aU))
	if uint32(n+aV) < uint32(aU) {
		k = aV
		r = r + 24
		bj = aU
		bk = fn
		l = u
		h = v
		goto x
	}
	goto c
N:
	m.G0 = j + 16
	goto O
}
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bU = Fn7533(m, A, 32, 4)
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
	cb = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[108])))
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
	Fn7700(m, D, G, E, s, F)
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
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16853622
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(t))) = 16897154
	aj = t
	goto aa
ab:
	m.StepsLeft = d - 1
	cz = Fn8169(m, 18622928, 16974679, aj)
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
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16853622
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(u))) = 16946753
	as = u
	goto al
am:
	m.StepsLeft = d - 1
	c6 = Fn8169(m, 18622928, 16974679, as)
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
func Fn7816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, aM, aN, aO, aP, aQ, g, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var j, l, k, s, H, I, ac, ad, ae, a0, a1, a2, a3, a4, a5, a6 int32
	var t, a7, a8, af, ag, b, o, p, a9, ba, ah, bb, ai, u, aj, ak int32
	var bc, bd, be, al, bf, bg, v, w, x, y, z, bh, am, bi, bj, bk int32
	var bl, bm, e, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, A, an, J int32
	var K, L, N, O, P, Q, R, bx, by, bz, bA, bB, bC, bD, ao, bE int32
	var ap, n, aq, bF, bG, S, ar, as, B, bH, at, bI, bJ, au, c, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, f, bS, bT, bU, av, bV, T, bW, C int32
	var D, E, F, G, bX, aw, bY, bZ, b0, b1, b2, b3, b4, ax, b5, b6 int32
	var b7, b8, b9, ca, cb, ay, cc, cd, q, U, ce, az, cf, cg, ch, ci int32
	var cj, ck, cl, cm, aA, cn, co, cp, cq, cr, aB, cs, ct, aC, aD, aE int32
	var aF, aG, cu, aH, cv, cw, cx, cy, cz, cA, cB, aI, cC, cD, cE, cF int32
	var cG, cH, cI, aJ, cJ, cK, r, V, cL, aK, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, aL, cU, cV, cW, cX, cY, cZ, c0, W, X, Y, Z, aa, ab int32
	var c1, c2, c3, c4, c5, c6, h, c7, c8, c9 int32
	var da, db, dc, dd, de, df int64
	_, _ = cf, cM
	i = 0
	aM = m.G1
	if aM == 2 {
		goto e
	}
	j = l0
	l = l1
	k = l2
	s = l3
	H = l4
	I = l5
	ac = i
	ad = i
	ae = i
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	t = i
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	b = ac
	o = ad
	p = ae
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	v = j
	w = l
	x = k
	y = o
	z = p
l:
	bh = m.G1
	am = 0
	if base.B2i32(bh == am)|base.B2i32(t == am) != 0 {
		goto m
	}
	T = x
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	C = v
	D = w
	E = T
	F = y
	G = z
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	aC = C
	aD = D
	aE = E
	aF = F
	aG = G
s:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 2) != 0 {
		goto t
	}
u:
	c0 = m.G1
	if c0 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 36
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = aR
	l = aZ
	k = aS
	s = aT
	H = aU
	I = aV
	ac = aW
	ad = aX
	ae = aY
	goto f
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ab
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aa
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 36
	m.StepsLeft = d
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	t = a6
	goto h
i:
	a8 = m.G0
	af = a8 - 48
	m.G0 = af
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	b = af
	o = ag - 89
	p = ag
	goto j
k:
	switch o {
	case 0, 8:
		goto w
	case 1, 2, 3, 4, 5, 6, 7:
		C = j
		D = l
		E = k
		F = o
		G = p
		goto b
	default:
	}
	if p != 19 {
		C = j
		D = l
		E = k
		F = o
		G = p
		goto b
	}
w:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if ba != 22 {
		aC = j
		aD = l
		aE = k
		aF = o
		aG = p
		goto s
	}
	ah = j + 28
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bb + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	u = 8
	aj = l + u
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	bc = *(*int32)(unsafe.Add(a, uint32(s+12)))
	bd = *(*int32)(unsafe.Add(a, uint32(s+u)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc + (bd - ak)
	be = *(*int32)(unsafe.Add(a, uint32(k+u)))
	al = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be - al
	bf = *(*int32)(unsafe.Add(a, uint32(j+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al - bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(aj)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	v = b + 24
	w = b + 16
	x = bg
	y = b + u
	z = ai
	goto l
m:
	bi = m.G1
	if bi == 2 {
		goto x
	}
	A = x
	an = i
	J = z
	K = v
	L = w
	N = y
	O = s
	P = H
	Q = I
	R = i
y:
	bx = m.G1
	if bx == 2 {
		goto z
	}
	ao = i
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	n = an
	aq = i
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
E:
	bH = m.G1
	at = 0
	if base.B2i32(bH == at)|base.B2i32(ao == at) != 0 {
		goto F
	}
	au = n
G:
	c = au
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bV = m.G1
	if bV == 1 {
		W = v
		X = w
		Y = x
		Z = y
		aa = z
		ab = 0
		goto a
	}
	T = av
	goto n
x:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = bn
	an = bv
	J = bw
	K = bp
	L = bq
	N = br
	O = bs
	P = bt
	Q = bu
	R = bo
	goto y
J:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 40
	av = 0
	goto c
z:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ao = bD
	goto A
B:
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	n = ap
	aq = base.B2i32(ap == 0)
	goto C
D:
	if aq != 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n+4)))
	S = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ar = bG - S
	as = n + S
	B = (-12 - as) & 3
	if uint32(ar) < uint32(B) {
		goto d
	}
	if !(uint32(ar-B) < 44) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = B + S + 44
		c = B + (as + 12)
		goto H
	}
d:
	goto E
F:
	m.StepsLeft = d - 1
	bI = Fn7533(m, A, 44, 4)
	a = m.M
	d = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto J
	}
	au = bI
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(R)
	bL = 94
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bL)
	dd = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = df
	av = c
	goto c
o:
	m.G0 = b + 48
	m.StepsLeft = d
	return T
p:
	aw = 0
	bY = m.G1
	if bY == 2 {
		goto K
	}
	ax = aw
L:
	b5 = m.G1
	if b5 == 2 {
		goto M
	}
	ay = aw
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	U = ax
P:
	ce = m.G1
	az = 0
	if base.B2i32(ce == az)|base.B2i32(ay == az) != 0 {
		goto Q
	}
R:
	ch = m.G1
	if ch == 0 {
		goto S
	}
T:
	aB = 1
	cs = m.G1
	if cs == aB {
		W = C
		X = D
		Y = E
		Z = F
		aa = G
		ab = aB
		goto a
	}
	goto q
K:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ax = b4
	goto L
U:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aA
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = U
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aA
	goto T
M:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ay = cb
	goto N
O:
	cd = m.G0
	q = cd - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 5423
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16854394
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(q))) = 16941158
	U = q
	goto P
Q:
	m.StepsLeft = d - 1
	cf = Fn8169(m, 18622928, 16974679, U)
	a = m.M
	d = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aH = 0
	cv = m.G1
	if cv == 2 {
		goto V
	}
	aI = aH
W:
	cC = m.G1
	if cC == 2 {
		goto X
	}
	aJ = aH
Y:
	cJ = m.G1
	if cJ == 0 {
		goto Z
	}
	V = aI
aa:
	cL = m.G1
	aK = 0
	if base.B2i32(cL == aK)|base.B2i32(aJ == aK) != 0 {
		goto ab
	}
ac:
	cO = m.G1
	if cO == 0 {
		goto ad
	}
ae:
	cZ = m.G1
	if cZ == 1 {
		W = aC
		X = aD
		Y = aE
		Z = aF
		aa = aG
		ab = 2
		goto a
	}
	goto u
V:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aI = cB
	goto W
af:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aL
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = V
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + aL
	goto ae
X:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aJ = cI
	goto Y
Z:
	cK = m.G0
	r = cK - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 5424
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16854394
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(r))) = 16900831
	V = r
	goto aa
ab:
	m.StepsLeft = d - 1
	cM = Fn8169(m, 18622928, 16974679, V)
	a = m.M
	d = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, aM, aN, aO, aP, aQ, g, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var j, l, k, s, H, I, ac, ad, ae, a0, a1, a2, a3, a4, a5, a6 int32
	var t, a7, a8, af, ag, b, o, p, a9, ba, ah, bb, ai, u, aj, ak int32
	var bc, bd, be, al, bf, bg, v, w, x, y, z, bh, am, bi, bj, bk int32
	var bl, bm, e, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, A, an, J int32
	var K, L, N, O, P, Q, R, bx, by, bz, bA, bB, bC, bD, ao, bE int32
	var ap, n, aq, bF, bG, S, ar, as, B, bH, at, bI, bJ, au, c, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, f, bS, bT, bU, av, bV, T, bW, C int32
	var D, E, F, G, bX, aw, bY, bZ, b0, b1, b2, b3, b4, ax, b5, b6 int32
	var b7, b8, b9, ca, cb, ay, cc, cd, q, U, ce, az, cf, cg, ch, ci int32
	var cj, ck, cl, cm, aA, cn, co, cp, cq, cr, aB, cs, ct, aC, aD, aE int32
	var aF, aG, cu, aH, cv, cw, cx, cy, cz, cA, cB, aI, cC, cD, cE, cF int32
	var cG, cH, cI, aJ, cJ, cK, r, V, cL, aK, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, aL, cU, cV, cW, cX, cY, cZ, c0, W, X, Y, Z, aa, ab int32
	var c1, c2, c3, c4, c5, c6, h, c7, c8, c9 int32
	var da, db, dc, dd, de, df int64
	_, _ = cf, cM
	i = 0
	aM = m.G1
	if aM == 2 {
		goto e
	}
	j = l0
	l = l1
	k = l2
	s = l3
	H = l4
	I = l5
	ac = i
	ad = i
	ae = i
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	t = i
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	b = ac
	o = ad
	p = ae
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	v = j
	w = l
	x = k
	y = o
	z = p
l:
	bh = m.G1
	am = 0
	if base.B2i32(bh == am)|base.B2i32(t == am) != 0 {
		goto m
	}
	T = x
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	C = v
	D = w
	E = T
	F = y
	G = z
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	aC = C
	aD = D
	aE = E
	aF = F
	aG = G
s:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 2) != 0 {
		goto t
	}
u:
	c0 = m.G1
	if c0 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 36
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = aR
	l = aZ
	k = aS
	s = aT
	H = aU
	I = aV
	ac = aW
	ad = aX
	ae = aY
	goto f
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ab
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aa
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 36
	m.StepsLeft = d
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	t = a6
	goto h
i:
	a8 = m.G0
	af = a8 - 48
	m.G0 = af
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	b = af
	o = ag - 89
	p = ag
	goto j
k:
	switch o {
	case 0, 8:
		goto w
	case 1, 2, 3, 4, 5, 6, 7:
		C = j
		D = l
		E = k
		F = o
		G = p
		goto b
	default:
	}
	if p != 19 {
		C = j
		D = l
		E = k
		F = o
		G = p
		goto b
	}
w:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if ba != 141 {
		aC = j
		aD = l
		aE = k
		aF = o
		aG = p
		goto s
	}
	ah = j + 28
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bb + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	u = 8
	aj = l + u
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	bc = *(*int32)(unsafe.Add(a, uint32(s+12)))
	bd = *(*int32)(unsafe.Add(a, uint32(s+u)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc + (bd - ak)
	be = *(*int32)(unsafe.Add(a, uint32(k+u)))
	al = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be - al
	bf = *(*int32)(unsafe.Add(a, uint32(j+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al - bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(aj)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	v = b + 24
	w = b + 16
	x = bg
	y = b + u
	z = ai
	goto l
m:
	bi = m.G1
	if bi == 2 {
		goto x
	}
	A = x
	an = i
	J = z
	K = v
	L = w
	N = y
	O = s
	P = H
	Q = I
	R = i
y:
	bx = m.G1
	if bx == 2 {
		goto z
	}
	ao = i
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	n = an
	aq = i
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
E:
	bH = m.G1
	at = 0
	if base.B2i32(bH == at)|base.B2i32(ao == at) != 0 {
		goto F
	}
	au = n
G:
	c = au
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bV = m.G1
	if bV == 1 {
		W = v
		X = w
		Y = x
		Z = y
		aa = z
		ab = 0
		goto a
	}
	T = av
	goto n
x:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = bn
	an = bv
	J = bw
	K = bp
	L = bq
	N = br
	O = bs
	P = bt
	Q = bu
	R = bo
	goto y
J:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 40
	av = 0
	goto c
z:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ao = bD
	goto A
B:
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	n = ap
	aq = base.B2i32(ap == 0)
	goto C
D:
	if aq != 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n+4)))
	S = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ar = bG - S
	as = n + S
	B = (-12 - as) & 3
	if uint32(ar) < uint32(B) {
		goto d
	}
	if !(uint32(ar-B) < 44) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = B + S + 44
		c = B + (as + 12)
		goto H
	}
d:
	goto E
F:
	m.StepsLeft = d - 1
	bI = Fn7533(m, A, 44, 4)
	a = m.M
	d = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto J
	}
	au = bI
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(R)
	bL = 96
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bL)
	dd = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = df
	av = c
	goto c
o:
	m.G0 = b + 48
	m.StepsLeft = d
	return T
p:
	aw = 0
	bY = m.G1
	if bY == 2 {
		goto K
	}
	ax = aw
L:
	b5 = m.G1
	if b5 == 2 {
		goto M
	}
	ay = aw
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	U = ax
P:
	ce = m.G1
	az = 0
	if base.B2i32(ce == az)|base.B2i32(ay == az) != 0 {
		goto Q
	}
R:
	ch = m.G1
	if ch == 0 {
		goto S
	}
T:
	aB = 1
	cs = m.G1
	if cs == aB {
		W = C
		X = D
		Y = E
		Z = F
		aa = G
		ab = aB
		goto a
	}
	goto q
K:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ax = b4
	goto L
U:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aA
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = U
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aA
	goto T
M:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ay = cb
	goto N
O:
	cd = m.G0
	q = cd - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 5463
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16854099
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(q))) = 16941158
	U = q
	goto P
Q:
	m.StepsLeft = d - 1
	cf = Fn8169(m, 18622928, 16974679, U)
	a = m.M
	d = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aH = 0
	cv = m.G1
	if cv == 2 {
		goto V
	}
	aI = aH
W:
	cC = m.G1
	if cC == 2 {
		goto X
	}
	aJ = aH
Y:
	cJ = m.G1
	if cJ == 0 {
		goto Z
	}
	V = aI
aa:
	cL = m.G1
	aK = 0
	if base.B2i32(cL == aK)|base.B2i32(aJ == aK) != 0 {
		goto ab
	}
ac:
	cO = m.G1
	if cO == 0 {
		goto ad
	}
ae:
	cZ = m.G1
	if cZ == 1 {
		W = aC
		X = aD
		Y = aE
		Z = aF
		aa = aG
		ab = 2
		goto a
	}
	goto u
V:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aI = cB
	goto W
af:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aL
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = V
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + aL
	goto ae
X:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aJ = cI
	goto Y
Z:
	cK = m.G0
	r = cK - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 5464
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16854099
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(r))) = 16900788
	V = r
	goto aa
ab:
	m.StepsLeft = d - 1
	cM = Fn8169(m, 18622928, 16974679, V)
	a = m.M
	d = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn7722(m, c)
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
	Fn7578(m, O, ae, P, Q, N)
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
	Fn7757(m, D, c, R, T, 101, af)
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
	b1 = Fn7813(m, c, E, a3)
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
	Fn7578(m, ag, ai, aj, ah, 295)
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
	cD = Fn7533(m, aq, 28, 4)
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
	Fn7757(m, e, x, W, X, Y, Z)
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
	cX = Fn7813(m, x, av, bh)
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
	Fn7578(m, aK, aL, aM, aN, 295)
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
func Fn7973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var ak, g7, g8, g9, cN, ha, v, hb, hc, z, d, hd, he, al, hf, cO int32
	var hg, hh, hi, hj, hk, be, hl, hm, hn, bf, bg, cP, ho, hp, hq, hr int32
	var hs, ht, hu, bh, hv, hw, O, hx, am, an, hy, cQ, hz, hA, cR, hB int32
	var ao, hC, bi, hD, hE, cS, hF, cT, cU, hG, hH, hI, hJ, hK, hL, bj int32
	var hM, hN, hO, cV, hP, A, hQ, hR, cW, hS, hT, ap, P, D, hU, cX int32
	var hV, hW, hX, hY, hZ, aq, h0, h1, h2, h3, ar, bk, bl, cY, h4, h5 int32
	var h6, h7, h8, h9, ia, cZ, ib, ic, bm, id, c0, ie, ig, c1, ih, ii int32
	var ij, ik, il, im, in, as, io, ip, iq, c2, ir, Q, is, it, iu, at int32
	var iv, iw, ix, iy, iz, iA, bn, iB, iC, iD, au, bo, av, iE, iF, iG int32
	var iH, iI, iJ, iK, bp, iL, c3, iM, iN, iO, c4, iP, iQ, c5, iR, iS int32
	var iT, iU, iV, iW, bq, iX, iY, iZ, c6, i0, c7, i1, aw, c8, br, bs int32
	var i2, i3, ax, i4, c9, i5, i6, i7, i8, i9, bt, ja, jb, jc, bu, bv int32
	var da, jd, je, jf, jg, jh, ji, jj, bw, jk, jl, R, jm, ay, az, jn int32
	var db, jo, jp, dc, jq, aA, jr, bx, js, jt, dd, ju, de, df, jv, jw int32
	var jx, jy, jz, jA, by, jB, jC, jD, dg, jE, bz, jF, S, dh, T, bA int32
	var jG, jH, E, jI, di, jJ, jK, jL, jM, jN, bB, jO, jP, jQ, bC, bD int32
	var dj, jR, jS, jT, jU, jV, jW, jX, bE, jY, jZ, U, j0, aB, aC, j1 int32
	var dk, j2, j3, dl, j4, aD, j5, bF, j6, j7, dm, j8, dn, do, j9, ka int32
	var kb, kc, kd, ke, bG, kf, kg, kh, dp, ki, F, kj, kk, kl, aE, km int32
	var dq, kn, ko, kp, kq, kr, bH, ks, kt, ku, aF, bI, aG, kv, kw, kx int32
	var ky, kz, kA, kB, bJ, kC, dr, kD, kE, kF, ds, kG, kH, dt, kI, kJ int32
	var kK, kL, kM, kN, bK, kO, kP, kQ, du, kR, dv, kS, aH, dw, bL, bM int32
	var kT, kU, aI, kV, dx, kW, kX, kY, kZ, k0, bN, k1, k2, k3, bO, bP int32
	var dy, k4, k5, k6, k7, k8, k9, la, bQ, lb, lc, V, ld, aJ, aK, le int32
	var dz, lf, lg, dA, lh, aL, li, bR, lj, lk, dB, ll, dC, dD, lm, ln int32
	var lo, lp, lq, lr, bS, ls, lt, lu, dE, lv, bT, lw, bU, dF, dG, bV int32
	var lx, ly, bW, lz, dH, lA, lB, lC, lD, lE, bX, lF, lG, lH, bY, bZ int32
	var dI, lI, lJ, lK, lL, lM, lN, lO, b0, lP, lQ, W, lR, aM, aN, lS int32
	var dJ, lT, lU, dK, lV, aO, lW, b1, lX, lY, dL, lZ, dM, dN, l4, l5 int32
	var l6, l7, l8, l9, b2, ma, mb, mc, dO, md, dP, s, t, me, g, h int32
	var i, j, k, l, n, o, mf, mg, mh, mi, mj, mk, w, ml, mm, mn int32
	_, _ = iO, kF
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
	hd = m.G1
	if hd == 0 {
		goto ah
	}
	al = z
ai:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(c == 6) != 0 {
		goto aj
	}
	A = al
ak:
	hQ = m.G1
	if hQ == 0 {
		goto al
	}
	ap = v
	P = e
	D = p
am:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(c == 7) != 0 {
		goto an
	}
	Q = ap
ao:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(c == 8) != 0 {
		goto ap
	}
	at = P
aq:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(c == 9) != 0 {
		goto ar
	}
	c7 = Q
as:
	i1 = m.G1
	if i1 == 0 {
		s = A
		t = d
		goto b
	}
	aw = c7
	c8 = at
	br = D
	bs = A
at:
	i2 = m.G1
	if i2 == 0 {
		goto au
	}
	ax = c8
av:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(c == 10) != 0 {
		goto aw
	}
	bz = bs
ax:
	jF = m.G1
	if jF == 0 {
		s = bz
		t = d
		goto b
	}
	S = aw
	dh = ax
	T = br
	bA = bz
ay:
	jG = m.G1
	if jG == 0 {
		goto az
	}
	E = dh
aA:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(c == 11) != 0 {
		goto aB
	}
	F = bA
aC:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(c == 12) != 0 {
		goto aD
	}
	aE = S
aE:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(c == 13) != 0 {
		goto aF
	}
	dv = aE
aG:
	kS = m.G1
	if kS == 0 {
		s = F
		t = d
		goto b
	}
	aH = dv
	dw = E
	bL = T
	bM = F
aH:
	kT = m.G1
	if kT == 0 {
		goto aI
	}
	aI = dw
aJ:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(c == 14) != 0 {
		goto aK
	}
	bT = bM
aL:
	lw = m.G1
	if lw == 0 {
		s = bT
		t = d
		goto b
	}
	bU = aH
	dF = aI
	dG = bL
	bV = bT
aM:
	lx = m.G1
	if lx == 0 {
		goto aN
	}
	bW = dF
aO:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(c == 15) != 0 {
		goto aP
	}
	dP = bV
aQ:
	s = dP
	t = d
b:
	me = m.G1
	if me == 0 {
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
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = o
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 32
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
	eu = Fn2944(m, 12)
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
	ey = Fn2944(m, 1024)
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
	eM = *(*int32)(unsafe.Add(a, _consts[109]))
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
	ab = 16778922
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
	e7 = Fn5897(m, ab, ac)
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
	fb = Fn4440(m, aZ, aY, aV)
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
	fq = Fn7593(m, y, r, C)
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
	fL = Fn1965(m)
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
	fO = *(*int32)(unsafe.Add(a, _consts[38]))
	if fO <= ct {
		a6 = 0
		goto h
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ct<<4)+uint32(_consts[39])))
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
	gl = Fn1920(m, af)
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
	gp = *(*int32)(unsafe.Add(a, _consts[38]))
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
	gq = *(*int32)(unsafe.Add(a, uint32(cC<<4)+uint32(_consts[39])))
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
	gW = *(*int32)(unsafe.Add(a, _consts[26]))
	bd = gW
	goto bM
bN:
	m.StepsLeft = b - 1
	gY = Fn5881(m, bd, aj, bb, bc)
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
	m.StepsLeft = b - 1
	Fn2967(m, hc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, r)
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
	he = *(*int32)(unsafe.Add(a, _consts[110]))
	al = he
	goto ai
aj:
	cO = 0
	hg = m.G1
	if hg == 2 {
		goto bR
	}
	bf = al
	bg = v
	cP = cO
bS:
	ho = m.G1
	if ho == 2 {
		goto bT
	}
	bh = cO
bU:
	hv = m.G1
	if hv == 0 {
		goto bV
	}
	am = bg
	an = cP
bW:
	hy = m.G1
	cQ = 0
	if base.B2i32(hy == cQ)|base.B2i32(bh == cQ) != 0 {
		goto bX
	}
	cR = am
bY:
	hB = m.G1
	if hB != 0 {
		goto bZ
	}
	ao = an + 8
b0:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(bh == 1) != 0 {
		goto b1
	}
	cS = ao
b2:
	hF = m.G1
	if hF == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hP = m.G1
	if hP == 1 {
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
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 12
	hk = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(be)))
	hm = *(*int32)(unsafe.Add(a, uint32(be)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bf = hl
	bg = hn
	cP = hm
	goto bS
l:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = cU
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = an
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 12
	cV = 0
	goto k
bT:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	bh = hu
	goto bU
bV:
	hw = m.G0
	O = hw - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bg
	hx = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = hx
	am = O + 8
	an = O
	goto bW
bX:
	m.StepsLeft = b - 1
	hz = Fn5960(m, am)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		cT = am
		cU = 0
		goto l
	}
	cR = hz
	goto bY
bZ:
	ao = cR
	goto b0
b1:
	bi = 1
	m.StepsLeft = b - 1
	hD = Fn4440(m, bi, ao, bf)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == bi {
		cT = ao
		cU = bi
		goto l
	}
	cS = hD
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
	hS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	hT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ap = hS
	P = hT
	D = cW
	goto am
b4:
	hR = *(*int32)(unsafe.Add(a, _consts[10]))
	cW = hR
	goto b5
an:
	cX = 0
	hV = m.G1
	if hV == 2 {
		goto b6
	}
	ar = ap
	bk = P
	bl = D
	cY = cX
b7:
	h4 = m.G1
	if h4 == 2 {
		goto b8
	}
	cZ = cX
b9:
	ib = m.G1
	if ib == 0 {
		goto ca
	}
	bm = cY
cb:
	id = m.G1
	c0 = 0
	if base.B2i32(id == c0)|base.B2i32(cZ == c0) != 0 {
		goto cc
	}
	c1 = ar
cd:
	ih = m.G1
	if ih == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ir = m.G1
	if ir == 1 {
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
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 16
	hZ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = h0
	bk = h1
	bl = h2
	cY = h3
	goto b7
cf:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = 0
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bm
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 16
	c2 = 0
	goto m
b8:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	cZ = ia
	goto b9
ca:
	ic = *(*int32)(unsafe.Add(a, _consts[26]))
	bm = ic
	goto cb
cc:
	m.StepsLeft = b - 1
	ie = Fn5881(m, bm, ar, bk, bl)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cf
	}
	c1 = ie
	goto cd
ce:
	c2 = c1
	goto m
ap:
	m.StepsLeft = b - 1
	it = Fn6292(m, 16842143, 5)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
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
	at = it
	goto aq
ar:
	iw = m.G1
	if iw == 2 {
		goto cg
	}
	au = A
	bo = at
	av = Q
ch:
	iE = m.G1
	if iE == 2 {
		goto ci
	}
	bp = 0
cj:
	iL = m.G1
	c3 = 0
	if base.B2i32(iL == c3)|base.B2i32(bp == c3) != 0 {
		goto ck
	}
cl:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(bp == 1) != 0 {
		goto cm
	}
cn:
	iQ = m.G1
	if iQ == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i0 = m.G1
	if i0 == 1 {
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
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 12
	iA = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(bn)))
	iC = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	au = iB
	bo = iC
	av = iD
	goto ch
o:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = c5
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = au
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = av
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 12
	c6 = 0
	goto n
ci:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	bp = iK
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn6851(m, au)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		c5 = 0
		goto o
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	iO = Fn6854(m, au, bo, av)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	iP = m.G1
	if iP == c4 {
		c5 = c4
		goto o
	}
	goto cn
co:
	c6 = av
	goto n
au:
	i3 = *(*int32)(unsafe.Add(a, _consts[11]))
	ax = i3
	goto av
aw:
	c9 = 0
	i5 = m.G1
	if i5 == 2 {
		goto cp
	}
	bu = ax
	bv = aw
	da = c9
cq:
	jd = m.G1
	if jd == 2 {
		goto cr
	}
	bw = c9
cs:
	jk = m.G1
	if jk == 0 {
		goto ct
	}
	ay = bv
	az = da
cu:
	jn = m.G1
	db = 0
	if base.B2i32(jn == db)|base.B2i32(bw == db) != 0 {
		goto cv
	}
	dc = ay
cw:
	jq = m.G1
	if jq != 0 {
		goto cx
	}
	aA = az + 8
cy:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(bw == 1) != 0 {
		goto cz
	}
	dd = aA
cA:
	ju = m.G1
	if ju == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jE = m.G1
	if jE == 1 {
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
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 12
	i9 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(bt)))
	jb = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = ja
	bv = jc
	da = jb
	goto cq
q:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = df
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bu
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = az
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 12
	dg = 0
	goto p
cr:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	bw = jj
	goto cs
ct:
	jl = m.G0
	R = jl - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bv
	jm = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = jm
	ay = R + 8
	az = R
	goto cu
cv:
	m.StepsLeft = b - 1
	jo = Fn5960(m, ay)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		de = ay
		df = 0
		goto q
	}
	dc = jo
	goto cw
cx:
	aA = dc
	goto cy
cz:
	bx = 1
	m.StepsLeft = b - 1
	js = Fn4440(m, bx, aA, bu)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == bx {
		de = aA
		df = bx
		goto q
	}
	dd = js
	goto cA
cB:
	m.G0 = az + 16
	dg = dd
	goto p
az:
	jH = *(*int32)(unsafe.Add(a, _consts[111]))
	E = jH
	goto aA
aB:
	di = 0
	jJ = m.G1
	if jJ == 2 {
		goto cC
	}
	bC = E
	bD = S
	dj = di
cD:
	jR = m.G1
	if jR == 2 {
		goto cE
	}
	bE = di
cF:
	jY = m.G1
	if jY == 0 {
		goto cG
	}
	aB = bD
	aC = dj
cH:
	j1 = m.G1
	dk = 0
	if base.B2i32(j1 == dk)|base.B2i32(bE == dk) != 0 {
		goto cI
	}
	dl = aB
cJ:
	j4 = m.G1
	if j4 != 0 {
		goto cK
	}
	aD = aC + 8
cL:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(bE == 1) != 0 {
		goto cM
	}
	dm = aD
cN:
	j8 = m.G1
	if j8 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ki = m.G1
	if ki == 1 {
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
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 12
	jN = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(bB)))
	jP = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = jO
	bD = jQ
	dj = jP
	goto cD
s:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = do
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bC
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aC
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 12
	dp = 0
	goto r
cE:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	bE = jX
	goto cF
cG:
	jZ = m.G0
	U = jZ - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bD
	j0 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = j0
	aB = U + 8
	aC = U
	goto cH
cI:
	m.StepsLeft = b - 1
	j2 = Fn5960(m, aB)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		dn = aB
		do = 0
		goto s
	}
	dl = j2
	goto cJ
cK:
	aD = dl
	goto cL
cM:
	bF = 1
	m.StepsLeft = b - 1
	j6 = Fn4440(m, bF, aD, bC)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == bF {
		dn = aD
		do = bF
		goto s
	}
	dm = j6
	goto cN
cO:
	m.G0 = aC + 16
	dp = dm
	goto r
aD:
	m.StepsLeft = b - 1
	kk = Fn6292(m, 16842143, 5)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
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
	aE = kk
	goto aE
aF:
	dq = 2
	kn = m.G1
	if kn == dq {
		goto cP
	}
	aF = F
	bI = aE
	aG = dq
cQ:
	kv = m.G1
	if kv == 2 {
		goto cR
	}
	bJ = 0
cS:
	kC = m.G1
	dr = 0
	if base.B2i32(kC == dr)|base.B2i32(bJ == dr) != 0 {
		goto cT
	}
cU:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(bJ == 1) != 0 {
		goto cV
	}
cW:
	kH = m.G1
	if kH == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kR = m.G1
	if kR == 1 {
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
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 12
	kr = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(bH)))
	kt = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	aF = ks
	bI = kt
	aG = ku
	goto cQ
u:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = dt
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aF
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aG
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 12
	du = 0
	goto t
cR:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	bJ = kB
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn6851(m, aF)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		dt = 0
		goto u
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	kF = Fn6854(m, aF, bI, aG)
	a = m.M
	b = m.StepsLeft
	ds = 1
	kG = m.G1
	if kG == ds {
		dt = ds
		goto u
	}
	goto cW
cX:
	du = aG
	goto t
aI:
	kU = *(*int32)(unsafe.Add(a, _consts[63]))
	aI = kU
	goto aJ
aK:
	dx = 0
	kW = m.G1
	if kW == 2 {
		goto cY
	}
	bO = aI
	bP = aH
	dy = dx
cZ:
	k4 = m.G1
	if k4 == 2 {
		goto c0
	}
	bQ = dx
c1:
	lb = m.G1
	if lb == 0 {
		goto c2
	}
	aJ = bP
	aK = dy
c3:
	le = m.G1
	dz = 0
	if base.B2i32(le == dz)|base.B2i32(bQ == dz) != 0 {
		goto c4
	}
	dA = aJ
c5:
	lh = m.G1
	if lh != 0 {
		goto c6
	}
	aL = aK + 8
c7:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(bQ == 1) != 0 {
		goto c8
	}
	dB = aL
c9:
	ll = m.G1
	if ll == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lv = m.G1
	if lv == 1 {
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
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 12
	k0 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	k2 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = k1
	bP = k3
	dy = k2
	goto cZ
w:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = dD
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aK
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 12
	dE = 0
	goto v
c0:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	bQ = la
	goto c1
c2:
	lc = m.G0
	V = lc - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bP
	ld = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ld
	aJ = V + 8
	aK = V
	goto c3
c4:
	m.StepsLeft = b - 1
	lf = Fn5960(m, aJ)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		dC = aJ
		dD = 0
		goto w
	}
	dA = lf
	goto c5
c6:
	aL = dA
	goto c7
c8:
	bR = 1
	m.StepsLeft = b - 1
	lj = Fn4440(m, bR, aL, bO)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == bR {
		dC = aL
		dD = bR
		goto w
	}
	dB = lj
	goto c9
da:
	m.G0 = aK + 16
	dE = dB
	goto v
aN:
	ly = *(*int32)(unsafe.Add(a, _consts[57]))
	bW = ly
	goto aO
aP:
	dH = 0
	lA = m.G1
	if lA == 2 {
		goto db
	}
	bY = bW
	bZ = bU
	dI = dH
dc:
	lI = m.G1
	if lI == 2 {
		goto dd
	}
	b0 = dH
de:
	lP = m.G1
	if lP == 0 {
		goto df
	}
	aM = bZ
	aN = dI
dg:
	lS = m.G1
	dJ = 0
	if base.B2i32(lS == dJ)|base.B2i32(b0 == dJ) != 0 {
		goto dh
	}
	dK = aM
di:
	lV = m.G1
	if lV != 0 {
		goto dj
	}
	aO = aN + 8
dk:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(b0 == 1) != 0 {
		goto dl
	}
	dL = aO
dm:
	lZ = m.G1
	if lZ == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	md = m.G1
	if md == 1 {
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
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 12
	lE = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(lE)))
	lF = *(*int32)(unsafe.Add(a, uint32(bX)))
	lG = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = lF
	bZ = lH
	dI = lG
	goto dc
y:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = dN
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = aN
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 12
	dO = 0
	goto x
dd:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	b0 = lO
	goto de
df:
	lQ = m.G0
	W = lQ - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bZ
	lR = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = lR
	aM = W + 8
	aN = W
	goto dg
dh:
	m.StepsLeft = b - 1
	lT = Fn5960(m, aM)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		dM = aM
		dN = 0
		goto y
	}
	dK = lT
	goto di
dj:
	aO = dK
	goto dk
dl:
	b1 = 1
	m.StepsLeft = b - 1
	lX = Fn4440(m, b1, aO, bY)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == b1 {
		dM = aO
		dN = b1
		goto y
	}
	dL = lX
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
func Fn8094(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ax, ay, az, aA, aB, n, aC, aD, aE, aF, U, V, W, X, aG int32
	var aH, aI, aJ, aK, aL, aM, j, aN, aO, Y, aP, D, e, aQ, aR, Z int32
	var aa, ab, E, ac, f, aS, o, aT, ad, aU, aV, aW, aX, aY, ae, aZ int32
	var a0, p, F, a1, a2, a3, a4, a5, a6, a7, a8, af, a9, ba, ag, bb int32
	var bc, bd, be, bf, bg, bh, ah, bi, bj, bk, ai, bl, k, bm, aj, G int32
	var bn, bo, H, q, bp, I, J, r, d, bq, br, bs, bt, bu, bv, K int32
	var bw, bx, by, s, L, N, bz, bA, bB, bC, bD, bE, bF, bG, ak, bH int32
	var bI, al, bJ, bK, bL, bM, bN, bO, bP, O, bQ, bR, bS, am, an, bT int32
	var t, bU, bV, bW, g, bX, ao, ap, u, aq, ar, v, h, bY, as, c int32
	var bZ, at, b0, P, w, b1, au, l, av, Q, R, b2, x, y, b3, b4 int32
	var b5, S, T, b6, b7, b8, b9, z, A, B, ca, cb, cc, cd, ce, cf int32
	var C, cg, ch, ci int32
	var aw int64
	i = 0
	ax = m.G1
	if ax == 2 {
		goto k
	}
	U = i
	V = i
	W = i
	X = i
l:
	aG = m.G1
	if aG == 2 {
		goto m
	}
	j = i
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	D = V
	e = X
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	aa = D
	ab = W
r:
	E = U
	ac = aa
	f = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = m.G1
	if aS != 0 {
		goto t
	}
	o = e + 8
u:
	aT = m.G1
	ad = 0
	if base.B2i32(aT == ad)|base.B2i32(j == ad) != 0 {
		goto v
	}
	k = o
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	H = E
	q = k
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	r = H
	d = q
A:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 1) != 0 {
		goto B
	}
	t = r
C:
	bU = m.G1
	if bU == 0 {
		goto D
	}
	av = t
E:
	Q = av
	R = d
F:
	b2 = m.G1
	if b2 == 0 {
		goto G
	}
	x = Q
	y = R
e:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
I:
	b5 = m.G1
	if b5 == 0 {
		goto J
	}
	S = x
	T = y
f:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
L:
	b8 = m.G1
	if b8 == 0 {
		goto M
	}
b:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = aF
	V = aC
	W = aE
	X = aD
	goto l
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = B
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = e
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	m.StepsLeft = b
	return
m:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	j = aM
	goto n
o:
	aO = m.G0
	Y = aO - 16
	m.G0 = Y
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	D = aP & 1
	e = Y
	goto p
q:
	if D != 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	Z = aR & 1
	if Z != 0 {
		goto b
	}
	aa = Z
	ab = 3
	goto r
t:
	o = ac
	goto u
v:
	aU = m.G1
	if aU == 2 {
		goto P
	}
	p = f
	F = o
Q:
	a1 = m.G1
	a2 = m.G1
	if a2 == 2 {
		goto R
	}
	af = 0
S:
	if base.B2i32(a1 == 0)|base.B2i32(af == 0) != 0 {
		goto T
	}
	ag = p
U:
	bb = m.G1
	if bb == 0 {
		ai = ag & 65535
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = m.G1
	if bl == 1 {
		z = E
		A = o
		B = 0
		goto a
	}
	k = ai
	goto w
P:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	p = aZ
	F = a0
	goto Q
V:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = F
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	ai = 0
	goto g
R:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	af = a8
	goto S
T:
	m.StepsLeft = b - 1
	a9 = m.Wasi_snapshot_preview1.Fd_prestat_get(m, p, F)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto V
	}
	ag = a9
	goto U
x:
	aj = 0
	G = base.B2i32(k == aj)
	if G != aj {
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
		H = G
		q = bo
		goto y
	}
	if k != 8 {
		x = G
		y = k
		goto e
	}
	bn = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(bn)
	goto b
z:
	if q != 0 {
		Q = H
		R = q
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	J = Fn8209(m, I+1)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		S = I
		T = J
		goto f
	}
	r = I
	d = J
	goto A
B:
	br = m.G1
	if br == 2 {
		goto W
	}
	s = f
	L = r
	N = d
X:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto Y
	}
	ak = 0
Z:
	if base.B2i32(bz == 0)|base.B2i32(ak == 0) != 0 {
		goto aa
	}
	al = s
ab:
	bJ = m.G1
	if bJ == 0 {
		am = al & 65535
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = 1
	bT = m.G1
	if bT == an {
		z = r
		A = d
		B = an
		goto a
	}
	t = am
	goto C
W:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	bx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	by = *(*int32)(unsafe.Add(a, uint32(K)+8))
	s = bw
	L = by
	N = bx
	goto X
ac:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	am = 0
	goto h
Y:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ak = bG
	goto Z
aa:
	m.StepsLeft = b - 1
	bH = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, s, N, L)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ac
	}
	al = bH
	goto ab
D:
	if t != 0 {
		x = t
		y = d
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(bV+d))) = uint8(bW)
	g = *(*int32)(unsafe.Add(a, _consts[113]))
	bX = *(*int32)(unsafe.Add(a, _consts[114]))
	if g == bX {
		goto ad
	}
ae:
	c = d
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bZ - 46 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
ah:
	m.StepsLeft = b - 1
	b0 = Fn8202(m, c)
	a = m.M
	b = m.StepsLeft
	P = b0 + 1
	m.StepsLeft = b - 1
	w = Fn8209(m, P)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto i
	}
	if P == 0 {
		goto i
	}
	base.MemoryCopy(m, w, c, P)
i:
	if w == 0 {
		l = -1
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = g + 1
	b1 = *(*int32)(unsafe.Add(a, _consts[115]))
	au = b1 + g<<3
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(au))) = w
	l = 0
j:
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		S = l
		T = d
		goto f
	}
	av = l
	goto E
ad:
	ao = *(*int32)(unsafe.Add(a, _consts[115]))
	ap = 8
	if g != 0 {
		goto ai
	}
	u = 4
aj:
	aw = base.I64_extend_i32_u(ap) * base.I64_extend_i32_u(u)
	aq = base.I32_wrap_i64(aw)
	if uint32(ap|u) < 65536 {
		v = aq
		goto ak
	}
	if base.I32_wrap_i64(int64(uint64(aw)>>32)) != 0 {
		goto al
	}
	ar = aq
am:
	v = ar
ak:
	m.StepsLeft = b - 1
	h = Fn8209(m, v)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if bY&3 == 0 {
		goto d
	}
	if v == 0 {
		goto d
	}
	base.MemoryFill(m, h, int32(0), v)
d:
	if h == 0 {
		l = -1
		goto j
	}
	as = g << 3
	if as != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[114])) = u
	*(*int32)(unsafe.Add(a, _consts[115])) = h
	m.StepsLeft = b - 1
	Fn8210(m, ao)
	a = m.M
	b = m.StepsLeft
	goto ae
ai:
	u = g << 1
	goto aj
al:
	ar = -1
	goto am
an:
	base.MemoryCopy(m, h, ao, as)
	goto ao
af:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if at == 0 {
		c = c + 1
		goto c
	}
	if at != 47 {
		goto ah
	}
	c = c + 2
	goto c
ag:
	c = c + 1
	goto c
G:
	E = Q
	ac = R
	f = f + 1
	goto s
H:
	m.StepsLeft = b - 1
	Fn8039(m, 71)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		z = x
		A = y
		B = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn8039(m, 70)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		z = S
		A = T
		B = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = e + 16
	goto O
}
