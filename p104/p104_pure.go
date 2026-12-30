package p104

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p94"
	"unsafe"
)

func Fn362(m *base.Module, l0 int32) int32 {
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
	aO = base.B2i32(C == 25599972)
	if C == 25599972 {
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
	Fn5019(m, P, 25599972)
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
	cg = Fn8556(m, aw, T, av)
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
	cy = Fn10772(m, c, F, be, U)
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
	cX = Fn8556(m, aC, Z, aB)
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
	df = Fn9884(m, 25224241, 3)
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
	dl = Fn10772(m, H, aa, bn, ab)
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
	dp = Fn10772(m, e, 43, bp, h)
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
	Fn5020(m, O, 25261108)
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
func Fn574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aZ, a0, a1, a2, a3, t, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, G, A, B, af, av, aw, w, O, H, e, be, bf, bg, bh, bi int32
	var bj, bk, f, bl, bm, ax, c, P, bn, bo, ay, bp, bq, az, x, br int32
	var y, bs, ag, bt, bu, aA, bv, Q, g, bw, aB, bx, by, aC, bz, aD int32
	var bA, R, i, bB, bC, bD, d, bE, I, bF, bG, aE, aF, S, ah, T int32
	var bH, J, aG, ai, aj, ak, bI, bJ, bK, aH, aI, bL, aJ, bM, C, aK int32
	var al, bN, bO, U, bP, aL, aM, bQ, D, v, am, K, bR, bS, bT, h int32
	var bU, bV, aN, aO, an, E, F, bW, V, ao, ap, bX, bY, bZ, aP, b0 int32
	var aQ, b1, L, b2, N, b3, b4, b5, b6, aR, b7, b8, b9, ca, cb, aS int32
	var cc, cd, W, aT, ce, cf, cg, ch, ci, cj, ck, aU, cl, cm, X, Y int32
	var cn, aV, co, cp, aW, cq, cr, cs, ct, cu, cv, cw, aX, cx, cy, cz int32
	var aY, cA, aq, cB, Z, aa, ab, ac, ad, cC, cD, cE, ar, as, ae, at int32
	var au, cF, cG, cH, j, k, l, n, o, p, q, r, s, cI, cJ, cK int32
	var cL, cM, cN, u, cO, cP, cQ int32
	z = 0
	aZ = m.G1
	if aZ == 2 {
		goto e
	}
	G = l0
	A = l1
	B = l2
	af = l3
	av = z
	aw = z
	w = z
	O = z
	H = z
	e = z
f:
	be = m.G1
	if be == 2 {
		goto g
	}
	f = z
h:
	bl = m.G1
	if bl == 0 {
		goto i
	}
	c = av
	P = aw
j:
	bn = m.G1
	if bn|P != 0 {
		goto k
	}
	x = B >> 1
l:
	br = m.G1
	if br != 0 {
		goto m
	}
	y = c + 24
n:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	Q = G
	g = O
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	R = Q
	i = H
v:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 3) != 0 {
		goto w
	}
	d = R
x:
	bE = m.G1
	if bE != 0 {
		goto y
	}
	I = d & 3
z:
	bF = m.G1
	if bF == 0 {
		goto A
	}
	S = I
	ah = x
	T = y
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	aj = ah
	ak = w
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	aH = aj
	aI = ak
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	D = S
	v = aH
	am = T
	K = aI
J:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
	h = am
L:
	bU = m.G1
	if bU == 0 {
		goto M
	}
	an = D
	E = K
	F = e
N:
	bW = m.G1
	if bW == 0 {
		goto O
	}
	ap = an
P:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 6) != 0 {
		goto Q
	}
R:
	bZ = m.G1
	if bZ == 0 {
		goto S
	}
	aP = ap
T:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
	N = aP
V:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	b5 = m.G1
	if b5 == 0 {
		goto Y
	}
Z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
	aq = v
ab:
	cB = m.G1
	if cB == 0 {
		goto ac
	}
	Z = N
	aa = aq
	ab = h
	ac = E
	ad = F
b:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 9) != 0 {
		goto ad
	}
ae:
	cE = m.G1
	if cE == 0 {
		goto af
	}
	ar = Z
	as = aa
	ae = ab
	at = ac
	au = ad
c:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 10) != 0 {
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
e:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 40
	a3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = a4
	A = bd
	B = a5
	af = a6
	av = a7
	aw = a8
	w = a9
	O = ba
	H = bb
	e = bc
	goto f
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = s
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = r
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 40
	m.StepsLeft = b
	return 0
g:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	f = bk
	goto h
i:
	bm = m.G0
	ax = bm - 32
	m.G0 = ax
	c = ax
	P = base.B2i32(B&1 == 0)
	goto j
k:
	bo = m.G1
	ay = 0
	if base.B2i32(bo == ay)|base.B2i32(f == ay) != 0 {
		goto aj
	}
	az = B
ak:
	x = az
	goto l
aj:
	m.StepsLeft = b - 1
	bp = Fn7346(m, B)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = G
		k = A
		l = B
		n = P
		o = w
		p = O
		q = H
		r = e
		s = 0
		goto a
	}
	az = bp
	goto ak
m:
	y = P
	goto n
o:
	ag = 1
	m.StepsLeft = b - 1
	Fn575(m, y, G, 0, ag)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == ag {
		j = G
		k = A
		l = x
		n = y
		o = w
		p = O
		q = H
		r = e
		s = ag
		goto a
	}
	goto p
q:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bv
	Q = c + 24
	g = aA
	goto r
s:
	aB = 1
	m.StepsLeft = b - 1
	Fn575(m, Q, A, 0, aB)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == aB {
		j = Q
		k = A
		l = x
		n = y
		o = w
		p = g
		q = H
		r = e
		s = 2
		goto a
	}
	goto t
u:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz
	aD = 9
	bA = base.I32_div_u_s(x*aD+8, aD)
	R = bA
	i = aC
	goto v
w:
	m.StepsLeft = b - 1
	bC = Fn576(m, R)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = R
		k = A
		l = x
		n = y
		o = w
		p = g
		q = i
		r = e
		s = 3
		goto a
	}
	d = bC
	goto x
y:
	I = A
	goto z
A:
	if I != 0 {
		Z = I
		aa = x
		ab = y
		ac = w
		ad = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG&31 != 12 {
		Z = I
		aa = x
		ab = y
		ac = w
		ad = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = aE & -2
	S = aE
	ah = aF
	T = aF
	goto B
C:
	J = ah
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = base.B2i32(J == 25611680)
	if J == 25611680 {
		aH = J
		aI = aG
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if ai != 0 {
		J = ai
		goto al
	}
	aj = ai
	ak = aG
	goto D
E:
	m.StepsLeft = b - 1
	Fn5019(m, T, 25611680)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		j = d
		k = S
		l = aj
		n = T
		o = ak
		p = g
		q = i
		r = e
		s = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aJ = d + 20
	if S&1 == 0 {
		goto am
	}
	C = aJ
an:
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+12)) = uint16(aK)
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	U = bN + bO - aK
	bP = base.B2i32(uint32(U) < uint32(al))
	if uint32(U) < uint32(al) {
		goto ao
	}
	aL = U
ap:
	aM = 9
	bQ = base.I32_div_u_s(aL*aM+8, aM)
	D = bQ
	v = C
	am = U
	K = bP
	goto J
am:
	bM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	C = bM
	goto an
ao:
	aL = al
	goto ap
K:
	m.StepsLeft = b - 1
	bS = Fn576(m, D)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		j = d
		k = D
		l = v
		n = am
		o = K
		p = g
		q = i
		r = e
		s = 5
		goto a
	}
	h = bS
	goto L
M:
	if h&3 != 0 {
		ar = D
		as = v
		ae = h
		at = K
		au = e
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if bV&31 != 12 {
		ar = D
		as = v
		ae = h
		at = K
		au = e
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = aN & -2
	an = aO
	E = aO
	F = aN
	goto N
O:
	V = an
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 25611680 {
		aP = V
		goto T
	}
	ao = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if ao != 0 {
		V = ao
		goto aq
	}
	ap = ao
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5019(m, E, 25611680)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		j = d
		k = ap
		l = v
		n = h
		o = E
		p = g
		q = i
		r = F
		s = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aQ = h + 20
	if F&1 == 0 {
		goto ar
	}
	L = aQ
as:
	b2 = 1
	*(*uint16)(unsafe.Add(a, uint32(L)+12)) = uint16(b2)
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	N = L
	goto V
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	L = b1
	goto as
W:
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32, int32, int32))(m, v, N, g, i)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		j = d
		k = N
		l = v
		n = h
		o = E
		p = g
		q = i
		r = F
		s = 7
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 8
	goto Z
aa:
	aR = 0
	b7 = m.G1
	if b7 == 2 {
		goto at
	}
	W = h
	aT = aR
au:
	ce = m.G1
	if ce == 2 {
		goto av
	}
	aU = aR
aw:
	cl = m.G1
	if cl == 0 {
		goto ax
	}
	Y = aT
ay:
	cn = m.G1
	aV = 0
	if base.B2i32(cn == aV)|base.B2i32(aU == aV) != 0 {
		goto az
	}
	aW = W
aA:
	cq = m.G1
	if cq == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cA = m.G1
	if cA == 1 {
		j = d
		k = N
		l = v
		n = h
		o = E
		p = g
		q = i
		r = F
		s = 8
		goto a
	}
	aq = aY
	goto ab
at:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(aS)))
	cd = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	W = cc
	aT = cd
	goto au
aC:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = W
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = Y
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	aY = 0
	goto d
av:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aU = ck
	goto aw
ax:
	cm = m.G0
	X = cm - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	Y = X
	goto ay
az:
	m.StepsLeft = b - 1
	co = Fn3909(m, 2, Y)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aC
	}
	aW = co
	goto aA
aB:
	m.G0 = Y + 16
	aY = aW
	goto d
ac:
	m.G0 = c + 32
	m.StepsLeft = b
	return aq
ad:
	m.StepsLeft = b - 1
	Fn5020(m, d, 25241678)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		j = d
		k = Z
		l = aa
		n = ab
		o = ac
		p = g
		q = i
		r = ad
		s = 9
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn5020(m, ae, 25241678)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		j = d
		k = ar
		l = as
		n = ae
		o = at
		p = g
		q = i
		r = au
		s = 10
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn621(m *base.Module, l0 int32) int32 {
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
	Fn575(m, H, o, as, at)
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
	Fn673(m, p)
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
	bD = Fn622(m, o)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bM = Fn9884(m, 25245383, 4)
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
	*(*int32)(unsafe.Add(a, _consts[4])) = Y
	goto ay
A:
	l = w
	goto B
C:
	aG = 0
	m.StepsLeft = b - 1
	bR = Fn10772(m, q, J, aG, aG)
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
	bW = Fn10772(m, A, 42, aH, L)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[5]))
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
	b3 = Fn9884(m, 25348505, 2)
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
	*(*int32)(unsafe.Add(a, _consts[5])) = Z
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
	b8 = Fn10772(m, 21, D, aN, c)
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
	ct = Fn8586(m, ad, O, ac, aS)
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
	cI = *(*int32)(unsafe.Add(a, _consts[6]))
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
	cL = Fn9884(m, 25348505, 2)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = ah
	goto aQ
ah:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r<<(uint(aX)%32) | aX
	P = c + 32
	goto ai
aj:
	aY = 1
	m.StepsLeft = b - 1
	cQ = Fn10772(m, 21, F, aY, P)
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
	cU = Fn10772(m, n, 42, aZ, Q)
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
	df = Fn8586(m, am, R, al, a4)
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
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, a7, a8, a9, ba, bb, k, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var y, C, g, ac, aE, aF, l, D, aG, bl, bm, bn, bo, bp, bq, br int32
	var h, bs, bt, aH, aI, d, K, E, bu, G, bv, L, aJ, ad, N, ae int32
	var bw, aK, bx, by, aL, af, z, f, bz, O, bA, ag, bB, bC, ah, bD int32
	var bE, aM, bF, P, e, bG, bH, bI, i, bJ, bK, aN, aO, ai, n, Q int32
	var bL, R, aj, ak, bM, bN, bO, aP, bP, aQ, bQ, F, bR, aR, H, c int32
	var j, bS, bT, aS, al, bU, bV, aT, am, bW, bX, bY, aU, an, ao, aV int32
	var I, S, aW, aX, ap, aq, ar, bZ, b0, b1, aY, A, o, p, b2, aZ int32
	var b3, T, b4, b5, b6, J, b7, a0, b8, b9, ca, a1, as, cb, U, V int32
	var W, X, Y, Z, cc, a2, cd, ce, cf, cg, ch, at, ci, cj, ck, aa int32
	var au, av, cl, cm, cn, co, cp, cq, cr, aw, cs, a3, ct, cu, ax, cv int32
	var a4, cw, cx, a5, a6, cy, cz, cA, cB, cC, cD, ay, cE, cF, cG, cH int32
	var cI, ab, az, aA, aB, aC, aD, cJ, cK, cL, q, r, s, t, u, v int32
	var w, cM, cN, cO, cP, cQ, cR, x, cS, cT, cU int32
	var cV int64
	B = 0
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	y = l0
	C = l1
	g = l2
	ac = l3
	aE = B
	aF = B
	l = B
	D = B
	aG = B
j:
	bl = m.G1
	if bl == 2 {
		goto k
	}
	h = B
l:
	bs = m.G1
	if bs == 0 {
		goto m
	}
	d = aE
	K = aF
	E = aG
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	G = K
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	N = C
	ae = G
r:
	bw = m.G1
	aK = 0
	if base.B2i32(bw == aK)|base.B2i32(h == aK) != 0 {
		goto s
	}
	aL = E
t:
	af = N
	z = ae
	f = aL
c:
	bz = m.G1
	if bz != 0 {
		goto u
	}
	O = d + 24
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	P = O
	e = D
z:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	i = P
B:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	ai = g
	n = z
	Q = l
D:
	bL = m.G1
	if bL == 0 {
		goto E
	}
	ak = ai
F:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	bO = m.G1
	if bO == 0 {
		goto I
	}
	aP = ak
J:
	bP = m.G1
	if bP == 0 {
		goto K
	}
	H = i
	c = aP
	j = Q
L:
	bS = m.G1
	if bS == 0 {
		goto M
	}
	ap = H
	aq = n
	ar = j
N:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
	aY = ap
P:
	A = aY
	o = aq
	p = ar
b:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
	T = A
R:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	J = c
T:
	b7 = m.G1
	if y != 0 {
		goto U
	}
	a0 = 1
V:
	if a0 != 0 {
		goto W
	}
	as = J
X:
	cb = m.G1
	if cb == 0 {
		goto Y
	}
	U = T
	V = as
	W = o
	X = p
	Y = e
	Z = f
d:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 7) != 0 {
		goto Z
	}
aa:
	cI = m.G1
	if cI == 0 {
		goto ab
	}
	ab = U
	az = V
	aA = W
	aB = X
	aC = Y
	aD = Z
e:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 8) != 0 {
		goto ac
	}
ad:
	cL = m.G1
	if cL == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 36
	bb = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = bc
	C = bk
	g = bd
	ac = be
	aE = bf
	aF = bg
	l = bh
	D = bi
	aG = bj
	goto j
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = w
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = v
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 36
	m.StepsLeft = b
	return 0
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	h = br
	goto l
m:
	bt = m.G0
	aH = bt - 32
	m.G0 = aH
	aI = 0
	d = aH
	K = base.B2i32(y < aI)
	E = aI
	goto n
o:
	if K != 0 {
		U = C
		V = g
		W = K
		X = l
		Y = D
		Z = E
		goto d
	}
	G = base.B2i32(y == 0)
	goto p
q:
	if G != 0 {
		af = C
		z = G
		f = E
		goto c
	}
	if y != 1 {
		U = C
		V = g
		W = G
		X = l
		Y = D
		Z = E
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	aJ = 0
	ad = base.B2i32(L&1 == aJ)
	if ad != aJ {
		N = L
		ae = ad
		goto r
	}
	af = L
	z = ad
	f = L >> 1
	goto c
s:
	m.StepsLeft = b - 1
	bx = Fn7346(m, N)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		q = N
		r = g
		s = ae
		t = l
		u = D
		v = E
		w = 0
		goto a
	}
	aL = bx
	goto t
u:
	O = af
	goto v
w:
	ag = 1
	m.StepsLeft = b - 1
	Fn575(m, O, g, 0, ag)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == ag {
		q = O
		r = g
		s = z
		t = l
		u = D
		v = f
		w = ag
		goto a
	}
	goto x
y:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	bD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aM = 9
	bF = base.I32_div_u_s(bE*aM+17, aM)
	P = bF
	e = ah
	goto z
A:
	m.StepsLeft = b - 1
	bH = Fn576(m, P)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		q = P
		r = g
		s = z
		t = l
		u = e
		v = f
		w = 2
		goto a
	}
	i = bH
	goto B
C:
	if i&3 != 0 {
		ab = i
		az = g
		aA = z
		aB = l
		aC = e
		aD = f
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if bK&31 != 12 {
		ab = i
		az = g
		aA = z
		aB = l
		aC = e
		aD = f
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aO = aN & -2
	ai = aO
	n = aO
	Q = aN
	goto D
E:
	R = ai
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 25611680 {
		aP = R
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(R)+52))
	if aj != 0 {
		R = aj
		goto af
	}
	ak = aj
	goto F
G:
	m.StepsLeft = b - 1
	Fn5019(m, n, 25611680)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		q = i
		r = ak
		s = n
		t = Q
		u = e
		v = f
		w = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aQ = i + 20
	if Q&1 == 0 {
		goto ag
	}
	F = aQ
ah:
	bR = 1
	*(*uint16)(unsafe.Add(a, uint32(F)+12)) = uint16(bR)
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	H = aR
	c = F
	j = base.I32_extend16_s(aR)
	goto L
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	F = bQ
	goto ah
M:
	switch H {
	case 0:
		goto ai
	case 1:
		goto f
	case 2:
		goto aj
	case 3:
		goto g
	default:
	}
	switch H - 65533 {
	case 0:
		goto g
	default:
	case 2:
		goto f
	}
aj:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bY
	if 0 < j {
		goto ak
	}
	aU = -2
al:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aU)
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = base.B2i32(uint32(an) < uint32(ao))
	if uint32(an) < uint32(ao) {
		goto am
	}
	I = ao
an:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	S = I << 2
	if S != 0 {
		goto ao
	}
ap:
	aX = base.B2i32(uint32(I*9) < 2)
	if uint32(I*9) < 2 {
		A = aX
		o = aV
		p = S
		goto b
	}
	ap = aX
	aq = aV
	ar = S
	goto N
f:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	aT = 0
	am = base.B2i32(j <= aT)
	if am == aT {
		goto aq
	}
	bX = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bX)
	A = am
	o = n
	p = j
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	aS = 0
	al = base.B2i32(j <= aS)
	if al == aS {
		goto ar
	}
	bV = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bV)
	A = al
	o = n
	p = j
	goto b
ai:
	bT = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bT)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	A = H
	o = n
	p = j
	goto b
ar:
	bU = 3
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bU)
	A = al
	o = n
	p = j
	goto b
aq:
	bW = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bW)
	A = am
	o = n
	p = j
	goto b
ak:
	aU = 2
	goto al
am:
	I = an
	goto an
ao:
	aW = 16
	base.MemoryCopy(m, c+aW, e+aW, S)
	goto ap
O:
	m.StepsLeft = b - 1
	b0 = Fn674(m, c, ac, f)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		q = ap
		r = c
		s = aq
		t = ar
		u = e
		v = f
		w = 4
		goto a
	}
	aY = b0
	goto P
Q:
	aZ = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cV = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = cV
	T = b3
	goto R
S:
	m.StepsLeft = b - 1
	b5 = Fn666(m, d)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		q = T
		r = c
		s = o
		t = p
		u = e
		v = f
		w = 5
		goto a
	}
	J = b5
	goto T
U:
	a0 = b7
	goto V
W:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 6) != 0 {
		goto as
	}
	a1 = J
at:
	as = a1
	goto X
as:
	m.StepsLeft = b - 1
	b9 = Fn620(m, J)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		q = T
		r = J
		s = o
		t = p
		u = e
		v = f
		w = 6
		goto a
	}
	a1 = b9
	goto at
Y:
	m.G0 = d + 32
	m.StepsLeft = b
	return as
Z:
	a2 = 0
	cd = m.G1
	if cd == 2 {
		goto au
	}
	aa = y
	au = a2
	av = 1
av:
	cl = m.G1
	if cl == 2 {
		goto aw
	}
	aw = a2
ax:
	cs = m.G1
	a3 = 0
	if base.B2i32(cs == a3)|base.B2i32(aw == a3) != 0 {
		goto ay
	}
	ax = aa
az:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(aw == 1) != 0 {
		goto aA
	}
aB:
	cx = m.G1
	if cx == 0 {
		goto aC
	}
aD:
	cH = m.G1
	if cH == 1 {
		q = U
		r = V
		s = W
		t = X
		u = Y
		v = Z
		w = 7
		goto a
	}
	goto aa
au:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(at)))
	cj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(at)+8))
	aa = ci
	au = cj
	av = ck
	goto av
h:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = a6
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = av
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	goto aD
aw:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aw = cr
	goto ax
ay:
	m.StepsLeft = b - 1
	ct = Fn10738(m, aa, au, av)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		a5 = aa
		a6 = 0
		goto h
	}
	ax = ct
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5150(m, ax)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cw = m.G1
	if cw == a4 {
		a5 = ax
		a6 = a4
		goto h
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn5020(m, ab, 25241678)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		q = ab
		r = az
		s = aA
		t = aB
		u = aC
		v = aD
		w = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1229(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a3, a4, a5, a6, a7, r, a8, a9, ba, bb, bc, bd, c, an, ao int32
	var H, I, ap, be, bf, bg, bh, bi, bj, bk, i, bl, bm, aq, bn, ar int32
	var J, x, d, bo, y, bp, as, bq, br, f, bs, at, bt, bu, s, z int32
	var K, bv, au, L, bw, bx, av, by, ab, bz, bA, aw, N, ac, ax, bB int32
	var ay, az, aA, aB, aC, aD, O, P, bC, bD, aE, Q, A, bE, B, bF int32
	var bG, bH, g, bI, aF, bJ, bK, t, C, R, bL, aG, S, bM, bN, bO int32
	var ad, bP, bQ, aH, T, ae, aI, bR, aJ, aK, aL, aM, aN, aO, U, V int32
	var bS, bT, aP, W, D, bU, E, bV, bW, bX, h, bY, aQ, bZ, b0, u int32
	var F, X, b1, aR, Y, b2, b3, b4, af, b5, b6, aS, Z, ag, aT, b7 int32
	var aU, aV, aW, aX, ah, ai, b8, b9, aY, e, aa, ca, cb, cc, cd, ce int32
	var aZ, cf, cg, v, G, aj, ch, a0, ak, ci, cj, ck, al, cl, cm, a1 int32
	var am, a2, cn, co, j, k, l, n, o, p, cp, cq, cr, cs, ct, cu int32
	var w, cv, cw, cx int32
	q = 0
	a3 = m.G1
	if a3 == 2 {
		goto c
	}
	c = l0
	an = q
	ao = q
	H = q
	I = q
	ap = q
d:
	be = m.G1
	if be == 2 {
		goto e
	}
	i = q
f:
	bl = m.G1
	if bl == 0 {
		goto g
	}
	J = an
	x = ao
	d = ap
h:
	bo = m.G1
	if bo == 0 {
		goto i
	}
	y = J
j:
	bp = m.G1
	as = 0
	if base.B2i32(bp == as)|base.B2i32(i == as) != 0 {
		goto k
	}
l:
	br = m.G1
	if br == 0 {
		aC = y
		aD = x
		O = H
		P = I
		goto m
	}
	f = y
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	s = x
	z = H
	K = I
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	L = K
r:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	ab = z
t:
	bz = m.G1
	if bz == 0 {
		goto u
	}
	aw = s
v:
	N = aw
	ac = ab
	ax = L
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	aA = f
	aB = ax
y:
	aC = aA
	aD = N
	O = ac
	P = aB
m:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	Q = aC
	A = aD
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	B = Q
C:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
E:
	bH = m.G1
	if bH == 0 {
		aN = B
		aO = A
		U = O
		V = P
		goto F
	}
	g = B
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	t = A
	C = O
	R = P
I:
	bL = m.G1
	if bL == 0 {
		goto J
	}
	S = R
K:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	ad = C
M:
	bP = m.G1
	if bP == 0 {
		goto N
	}
	aH = t
O:
	T = aH
	ae = ad
	aI = S
P:
	bR = m.G1
	if bR == 0 {
		goto Q
	}
	aL = g
	aM = aI
R:
	aN = aL
	aO = T
	U = ae
	V = aM
F:
	bS = m.G1
	if bS == 0 {
		goto S
	}
	W = aN
	D = aO
T:
	bU = m.G1
	if bU == 0 {
		goto U
	}
	E = W
V:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 4) != 0 {
		goto W
	}
X:
	bX = m.G1
	if bX == 0 {
		aW = E
		aX = D
		ah = U
		ai = V
		goto Y
	}
	h = E
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	u = D
	F = U
	X = V
ab:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	Y = X
ad:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
	af = F
af:
	b5 = m.G1
	if b5 == 0 {
		goto ag
	}
	aS = u
ah:
	Z = aS
	ag = af
	aT = Y
ai:
	b7 = m.G1
	if b7 == 0 {
		goto aj
	}
	aV = h
ak:
	aW = aV
	aX = Z
	ah = ag
	ai = aT
Y:
	b8 = m.G1
	if b8 == 0 {
		goto al
	}
	e = aW
	aa = aX
am:
	ca = m.G1
	if ca == 0 {
		goto an
	}
ao:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 6) != 0 {
		goto ap
	}
aq:
	cd = m.G1
	if cd == 0 {
		goto b
	}
ar:
	ce = m.G1
	if ce == 0 {
		goto as
	}
	v = c
	G = aa
	aj = ah
at:
	ch = m.G1
	if ch == 0 {
		goto au
	}
	ak = aj
av:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 7) != 0 {
		goto aw
	}
	al = G
ax:
	cl = m.G1
	if cl == 0 {
		goto ay
	}
	a1 = v
az:
	am = a1
	a2 = al
aA:
	cn = m.G1
	if cn == 0 {
		goto aB
	}
b:
	co = m.G1
	if co == 0 {
		goto aC
	}
aD:
	m.StepsLeft = b
	return
c:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = a8
	an = bd
	ao = a9
	H = bc
	I = ba
	ap = bb
	goto d
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = p
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = d
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 24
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
	i = bk
	goto f
g:
	bm = m.G0
	aq = bm + -64
	m.G0 = aq
	bn = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ar = *(*int32)(unsafe.Add(a, uint32(bn)))
	J = ar
	x = base.B2i32(1 < uint32(ar))
	d = aq
	goto h
i:
	if x != 0 {
		f = J
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = J
	y = d + 48
	goto j
k:
	m.StepsLeft = b - 1
	Fn7881(m, c, 25354153, y)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = c
		k = y
		l = x
		n = H
		o = I
		p = 0
		goto a
	}
	goto l
o:
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	s = at
	z = bu
	K = base.B2i32(at != bt)
	goto p
q:
	if K != 0 {
		N = s
		ac = z
		ax = K
		goto w
	}
	au = s << 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au
	L = au
	goto r
s:
	m.StepsLeft = b - 1
	bx = Fn5738(m, z, L, 4, s)
	a = m.M
	b = m.StepsLeft
	av = 1
	by = m.G1
	if by == av {
		j = c
		k = f
		l = s
		n = z
		o = L
		p = av
		goto a
	}
	ab = bx
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = bA
	goto v
x:
	ay = N + 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	az = ac + N<<2
	*(*int32)(unsafe.Add(a, uint32(az))) = 42
	aA = az
	aB = ay
	goto y
z:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aE = *(*int32)(unsafe.Add(a, uint32(bD)))
	Q = aE
	A = base.B2i32(1 < uint32(aE))
	goto A
B:
	if A != 0 {
		g = Q
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q
	B = d + 32
	goto C
D:
	m.StepsLeft = b - 1
	Fn7881(m, c, 25354153, B)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		j = c
		k = B
		l = A
		n = O
		o = P
		p = 2
		goto a
	}
	goto E
H:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	t = aF
	C = bK
	R = base.B2i32(aF != bJ)
	goto I
J:
	if R != 0 {
		T = t
		ae = C
		aI = R
		goto P
	}
	aG = t << 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	S = aG
	goto K
L:
	m.StepsLeft = b - 1
	bN = Fn5738(m, C, S, 4, t)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = c
		k = g
		l = t
		n = C
		o = S
		p = 3
		goto a
	}
	ad = bN
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = bQ
	goto O
Q:
	aJ = T + 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aJ
	aK = ae + T<<2
	*(*int32)(unsafe.Add(a, uint32(aK))) = 134
	aL = aK
	aM = aJ
	goto R
S:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aP = *(*int32)(unsafe.Add(a, uint32(bT)))
	W = aP
	D = base.B2i32(1 < uint32(aP))
	goto T
U:
	if D != 0 {
		h = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	E = d + 16
	goto V
W:
	m.StepsLeft = b - 1
	Fn7881(m, c, 25354153, E)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		j = c
		k = E
		l = D
		n = U
		o = V
		p = 4
		goto a
	}
	goto X
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	u = aQ
	F = b0
	X = base.B2i32(aQ != bZ)
	goto ab
ac:
	if X != 0 {
		Z = u
		ag = F
		aT = X
		goto ai
	}
	aR = u << 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aR
	Y = aR
	goto ad
ae:
	m.StepsLeft = b - 1
	b3 = Fn5738(m, F, Y, 4, u)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		j = c
		k = h
		l = u
		n = F
		o = Y
		p = 5
		goto a
	}
	af = b3
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = b6
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z + 1
	aU = ag + Z<<2
	*(*int32)(unsafe.Add(a, uint32(aU))) = 38
	aV = aU
	goto ak
al:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aY = *(*int32)(unsafe.Add(a, uint32(b9)))
	e = aY
	aa = base.B2i32(1 < uint32(aY))
	goto am
an:
	if aa != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn7881(m, c, 25354153, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = c
		k = e
		l = aa
		n = ah
		o = ai
		p = 6
		goto a
	}
	goto aq
as:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	v = aZ
	G = cg
	aj = base.B2i32(aZ != cf)
	goto at
au:
	if aj != 0 {
		am = v
		a2 = G
		goto aA
	}
	a0 = v << 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a0
	ak = a0
	goto av
aw:
	m.StepsLeft = b - 1
	cj = Fn5738(m, G, ak, 4, v)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		j = v
		k = e
		l = G
		n = ak
		o = ai
		p = 7
		goto a
	}
	al = cj
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = cm
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am + 1
	*(*int32)(unsafe.Add(a, uint32(a2+am<<2))) = 129
	goto b
aC:
	m.G0 = d - -64
	goto aD
}
func Fn1293(m *base.Module, l0 int32) int32 {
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
	bU = Fn5639(m, 60, aR)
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
	ch = Fn5738(m, V, an, ao, aT)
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
	cB = Fn1278(m, b)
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
	c6 = Fn5738(m, ad, aw, ax, bf)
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
	bp = 25403579
aK:
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	bq = aB
	goto ac
aJ:
	bp = 25209146
	goto aK
ad:
	aC = 0
	ds = m.G1
	if ds == 2 {
		goto aL
	}
	af = b
	ag = 25200527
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
	dM = Fn9304(m, ag, E)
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
	dP = Fn1287(m, af)
	a = m.M
	c = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, _consts[7]))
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
	dT = Fn9884(m, 25212951, 13)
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
	*(*int32)(unsafe.Add(a, _consts[7])) = aF
	goto a7
aZ:
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	goto a0
a1:
	bv = 1
	m.StepsLeft = c - 1
	dY = Fn10772(m, aj, aG, bv, F)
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
	Fn1238(m, af)
	a = m.M
	c = m.StepsLeft
	m.G0 = F + 16
	goto j
ae:
	m.G0 = p + 16
	m.StepsLeft = c
	return e | (j | u<<8&65280)
}
func Fn1398(m *base.Module, l0 int32, l1 int32) int32 {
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
					cb = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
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
				a4 = 25739120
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
			ch = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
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
		a8 = 25739120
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
func Fn1729(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if aG == C {
		goto b
	}
	j = C
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	D = aI + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if f == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))))
	o = N << 2
	O = l1 + o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1030)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1028)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	r = int32(int64(aO) | int64(P<<(uint(q)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(r)
	if 16-p < q {
		goto e
	}
	g = r
	b = p + q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))) = b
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
	ah = int32(uint32(ag)>>7) + 27702304
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	v = ai << 2
	aj = l2 + v
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	x = int32(int64(af) | int64(ak<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(x)
	if 16-w < h {
		goto k
	}
	y = x
	c = h + w
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))) = c
	if uint32(ai) < 4 {
		ax = c
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	z = ag - aZ
	A = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	if 16-A < c {
		goto n
	}
	a4 = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(a4)
	e = c + A
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))) = e
	ax = e
m:
	ay = j + 3
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if uint32(ay) < uint32(a5) {
		j = ay
		goto c
	}
	i = ax
o:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	aA = int32(int64(a6) | int64(az<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(aA)
	if 16-B < i {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))) = i + B
	m.StepsLeft = d
	return
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	i = aH
	goto o
d:
	E = l1 + k<<2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	G = int32(int64(aJ) | int64(F<<(uint(n)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(G)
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
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(J+aL))) = uint8(aM)
	K = 16
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	aN = int32(uint32(F) >> (uint(K-L) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(aN)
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(S+aQ))) = uint8(aR)
	T = 16
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	V = int32(uint32(P) >> (uint(T-U) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(V)
	g = V
	b = p + U - T
	goto f
g:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	s = k - aS
	t = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if 16-t < b {
		goto q
	}
	ad = int32(int64(g) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(ad)
	ae = ad
	u = b + t
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))) = u
	h = u
	af = ae
	goto h
q:
	W = int32(int64(g) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + Y
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(X+aT))) = uint8(W)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z + Y
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+aU))) = uint8(aV)
	aa = 16
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	ac = int32(uint32(s&65535) >> (uint(aa-ab) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(ac)
	ae = ac
	u = ab + t - aa
	goto r
i:
	ah = f + 27702047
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
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(an+aX))) = uint8(aY)
	ao = 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	aq = int32(uint32(ak) >> (uint(ao-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(aq)
	y = aq
	c = ap + w - ao
	goto l
n:
	ar = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + at
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(as+a0))) = uint8(ar)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + at
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(au+a1))) = uint8(a2)
	av = 16
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	a3 = int32(uint32(z&65535) >> (uint(av-aw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(a3)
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
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(aD+a8))) = uint8(a9)
	aE = 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	ba = int32(uint32(az) >> (uint(aE-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[12]))) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))) = aF + B - aE
	m.StepsLeft = d
	return
}
func Fn1931(m *base.Module, l0 int32) int32 {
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
	ds = Fn1899(m, c, bO, n)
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
	Fn1893(m, aQ)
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
	et = Fn9450(m, b8)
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
	eB = Fn4137(m, z)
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
	eH = Fn10772(m, aq, ap, cd, K)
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
	e2 = Fn1898(m, c, H, L)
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
	e8 = Fn1908(m, c, H, at)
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
	fm = Fn1899(m, c, 0, d)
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
	Fn1893(m, bf)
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
	gp = Fn9450(m, cK)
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
	gx = Fn4137(m, C)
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
	gD = Fn10772(m, aJ, aI, cP, P)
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
	gW = Fn1898(m, c, H, d)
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
	g2 = Fn1908(m, c, H, d)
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
func Fn2280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bP = *(*int32)(unsafe.Add(a, _consts[19]))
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
	b5 = Fn2285(m, e)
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
	cc = Fn2286(m, e)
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
	cg = Fn2287(m, e)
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
	Fn2247(m, am)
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
func Fn2612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bs, bt, bu, bv, bw, d, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, c, u, A, aL, aM, aa, aN, ab, aO, ac, k int32
	var ad, ae, af, bL, bM, bN, bO, bP, bQ, bR, B, bS, bT, aP, aQ, aR int32
	var bU, ag, j, g, C, bV, ah, bW, ai, aS, aT, D, aj, ak, bX, aU int32
	var bY, bZ, al, b0, am, b1, aV, aW, E, l, F, b2, G, an, ao, H int32
	var b3, ap, aX, aq, aY, b4, I, J, v, K, L, N, O, b5, P, aZ int32
	var a0, b6, ar, h, n, Q, b7, b8, R, b9, a1, a2, a3, S, as, w int32
	var ca, cb, a4, cc, x, cd, T, a5, ce, a6, a7, a8, at, y, U, cf int32
	var a9, z, au, i, cg, ch, ci, cj, ba, ck, cl, cm, cn, V, av, W int32
	var bb, bc, bd, be, bf, o, p, q, r, s, t, co, bg, aw, cp, ax int32
	var bh, bi, bj, bk, bl, ay, cq, bm, bn, X, bo, cr, cs, ct, Y, bp int32
	var bq, cu, br, Z, cv, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, cw, cx, cy, cz, cA, cB, e, cC, cD, cE int32
	f = 0
	bs = m.G1
	if bs == 2 {
		goto f
	}
	c = l0
	u = l1
	A = l2
	aL = f
	aM = f
	aa = f
	aN = f
	ab = f
	aO = f
	ac = f
	k = f
	ad = f
	ae = f
	af = f
g:
	bL = m.G1
	if bL == 2 {
		goto h
	}
	B = f
i:
	bS = m.G1
	if bS == 0 {
		goto j
	}
	ag = aL
	j = aM
	g = aN
	C = aO
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	D = ag
	aj = aa
	ak = ab
m:
	bX = m.G1
	aU = 0
	if base.B2i32(bX == aU)|base.B2i32(B == aU) != 0 {
		goto n
	}
	al = D
o:
	b0 = m.G1
	if b0 == 0 {
		goto p
	}
	aV = aj
	aW = ak
q:
	E = al
	l = aV
	F = aW
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	I = E
	J = j
	v = C
	K = ac
	L = ad
	N = ae
	O = af
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	ar = I
	h = J
	n = l
	Q = F
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	S = ar
	as = Q
	w = k
x:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(B == 1) != 0 {
		goto y
	}
	x = S
z:
	cd = m.G1
	if cd == 0 {
		goto A
	}
	a6 = x
	a7 = as
	a8 = w
B:
	at = a6
	y = a7
	U = a8
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	bc = c
	bd = at
	be = h
	bf = n
E:
	o = bc
	p = bd
	q = be
	r = bf
	s = y
	t = U
a:
	co = m.G1
	if co == 0 {
		goto F
	}
	bn = o
	X = p
	bo = q
G:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(B == 2) != 0 {
		goto H
	}
I:
	ct = m.G1
	if ct == 0 {
		Z = X
		goto b
	}
	Y = X
J:
	bp = 1
	if uint32(Y) <= uint32(bp) {
		goto K
	}
	bq = Y
L:
	cu = m.G1
	if cu != 0 {
		goto M
	}
	br = bq
N:
	Z = br
b:
	cv = m.G1
	if cv == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 56
	bw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bx
	u = bK
	A = by
	aL = bz
	aM = bA
	aa = bB
	aN = bC
	ab = bD
	aO = bE
	ac = bF
	k = bG
	ad = bH
	ae = bI
	af = bJ
	goto g
c:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aK
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aJ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 56
	m.StepsLeft = b
	return 0
h:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	B = bR
	goto i
j:
	bT = m.G0
	aP = bT - 48
	m.G0 = aP
	aQ = u + 33
	aR = int32(uint32(aQ) >> 12)
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ag = base.B2i32(bU <= aR)
	j = aR
	g = aP
	C = aQ
	goto k
l:
	if ag == 0 {
		goto P
	}
	aS = aa
	aT = ab
Q:
	D = g + 28
	aj = aS
	ak = aT
	goto m
P:
	ah = j << 2
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+bW)))
	if ai != 0 {
		E = 0
		l = ai
		F = ah
		goto r
	}
	aS = ai
	aT = ah
	goto Q
n:
	m.StepsLeft = b - 1
	bY = Fn2604(m, c, j, D)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		az = c
		aA = D
		aB = j
		aC = aj
		aD = ak
		aE = C
		aF = ac
		aG = k
		aH = ad
		aI = ae
		aJ = af
		aK = 0
		goto c
	}
	al = bY
	goto o
p:
	am = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b1 = base.B2i32(am == 0)
	if am == 0 {
		Y = al
		goto J
	}
	aV = am
	aW = b1
	goto q
s:
	if j != 0 {
		goto R
	}
	G = 0
S:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = G
	if E != 0 {
		Z = E
		goto b
	}
	if j != 0 {
		goto T
	}
	an = 136
U:
	ao = l + an
	H = u - G
	b3 = base.B2i32(H != 1)
	if H != 1 {
		aq = b3
		goto d
	}
	ap = 32768 - an
	aX = base.B2i32(ap == 0)
	if ap == 0 {
		aq = aX
		goto d
	}
	base.MemoryFill(m, ao, int32(0), ap)
	aq = aX
d:
	aY = H - 1
	b4 = *(*int32)(unsafe.Add(a, uint32(ao+aY<<2)))
	I = base.B2i32(b4 == 0)
	J = aq
	v = l + 16384
	K = ao
	L = G
	N = H
	O = aY
	goto t
R:
	G = C&-4096 - 34
	goto S
T:
	an = 0
	goto U
u:
	if I != 0 {
		o = c
		p = I
		q = J
		r = l
		s = F
		t = k
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if P == 0 {
		o = c
		p = P
		q = J
		r = l
		s = F
		t = k
		goto a
	}
	aZ = P + 33
	a0 = int32(uint32(aZ) >> 12)
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = P
	h = a0
	n = aZ
	Q = base.B2i32(b6 <= a0)
	goto v
w:
	if Q != 0 {
		a2 = Q
		a3 = k
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = *(*int32)(unsafe.Add(a, uint32(b8+h<<2)))
	b9 = base.B2i32(R == 0)
	if R == 0 {
		a2 = R
		a3 = b9
		goto e
	}
	if h != 0 {
		goto V
	}
	a1 = 136
W:
	at = ar
	y = R
	U = a1
	goto C
e:
	S = g + 40
	as = a2
	w = a3
	goto x
V:
	a1 = 0
	goto W
y:
	m.StepsLeft = b - 1
	cb = Fn2604(m, c, h, S)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cc = m.G1
	if cc == a4 {
		az = c
		aA = S
		aB = h
		aC = n
		aD = as
		aE = v
		aF = K
		aG = w
		aH = L
		aI = N
		aJ = O
		aK = a4
		goto c
	}
	x = cb
	goto z
A:
	T = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if T == 0 {
		o = c
		p = x
		q = h
		r = n
		s = T
		t = w
		goto a
	}
	if x != 0 {
		o = c
		p = x
		q = h
		r = n
		s = T
		t = w
		goto a
	}
	if h != 0 {
		goto X
	}
	a5 = 136
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a6 = ce
	a7 = T
	a8 = a5
	goto B
X:
	a5 = 0
	goto Y
D:
	if h != 0 {
		goto Z
	}
	a9 = 0
aa:
	z = at - a9
	au = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = au + y
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[20]))))
	if z < cg {
		goto ac
	}
ad:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))))
	if z < ci {
		goto ae
	}
af:
	ba = i + 16388
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))))
	if z < ck {
		goto ag
	}
ah:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[23]))))
	if z < cm {
		goto ai
	}
aj:
	V = au + 8
	if V != 16384 {
		au = V
		goto ab
	}
	av = U + z<<2
	W = 16384 - av
	if W == 0 {
		o = W
		p = av
		q = V
		r = ba
		s = y
		t = U
		goto a
	}
	bb = av + y
	base.MemoryFill(m, bb, int32(0), W)
	bc = W
	bd = bb
	be = V
	bf = ba
	goto E
Z:
	a9 = n&-4096 - 34
	goto aa
ac:
	ch = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[20]))) = uint16(ch)
	goto ad
ae:
	cj = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))) = uint16(cj)
	goto af
ag:
	cl = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = uint16(cl)
	goto ah
ai:
	cn = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[23]))) = uint16(cn)
	goto aj
F:
	bg = A * 383 & 8191
	aw = v + bg<<1
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if cp != 0 {
		goto ak
	}
	bm = aw
al:
	*(*int32)(unsafe.Add(a, uint32(K+O&4095<<2))) = A
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(N)
	Z = 0
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 69602
	*(*int32)(unsafe.Add(a, uint32(g))) = 25227700
	bn = ax
	X = 11
	bo = bi
	goto G
ak:
	ax = bg
	bh = L + (u ^ -1)
	bi = aw
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = bh + 1
	if bj == 0 {
		goto am
	}
	bk = 1
	bl = (ax + bk) & 8191
	ay = v + bl<<(uint(bk)%32)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if cq != 0 {
		ax = bl
		bh = bj
		bi = ay
		goto an
	}
	bm = ay
	goto al
H:
	m.StepsLeft = b - 1
	Fn2179(m, 11, 25302729, g)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		az = bn
		aA = X
		aB = bo
		aC = r
		aD = s
		aE = v
		aF = K
		aG = t
		aH = L
		aI = N
		aJ = O
		aK = 2
		goto c
	}
	goto I
K:
	bq = bp
	goto L
M:
	br = Y
	goto N
O:
	m.G0 = g + 48
	m.StepsLeft = b
	return Z
}
func Fn2908(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bx, by, bz, bA, bB, h, bC, bD, bE, bF, bG, bH, bI, bJ, e int32
	var B, aB, aC, aD, ae, aE, aF, bK, bL, bM, bN, bO, bP, bQ, j, bR int32
	var af, bS, ag, bT, bU, aG, bV, w, ah, L, d, C, n, bW, aH, bX int32
	var bY, c, bZ, aI, ai, b0, N, O, P, aJ, aK, b1, aL, aM, aN, b2 int32
	var aj, b3, b4, Q, f, o, b5, b6, aO, b7, k, b8, b9, ca, cb, cc int32
	var aP, D, cd, aQ, aR, aS, ak, ce, aT, aU, cf, R, E, F, cg, ch int32
	var ci, S, cj, T, aV, ck, cl, aW, cm, aX, aY, g, cn, U, co, V int32
	var cp, aZ, W, cq, al, x, a0, a1, a2, a3, am, a4, a5, a6, an, a7 int32
	var a8, cr, G, ao, y, X, cs, Y, ct, Z, cu, aa, cv, ap, z, a9 int32
	var ba, bb, bc, aq, bd, be, bf, ar, bg, bh, cw, H, bi, bj, as, bk int32
	var bl, at, au, bm, bn, bo, av, A, I, J, K, cx, ab, cy, cz, cA int32
	var cB, cC, cD, bp, bq, aw, cE, cF, cG, ax, cH, cI, ac, cJ, cK, ad int32
	var cL, cM, cN, ay, cO, cP, cQ, cR, cS, br, bs, bt, bu, cT, cU, az int32
	var cV, cW, p, q, r, s, t, u, v, cX, cY, cZ, c0, c1, c2, i int32
	var c3, c4, c5, bv int32
	var c6, bw, aA int64
	_, _ = cP, cR
	l = 0
	bx = m.G1
	if bx == 2 {
		goto i
	}
	e = l0
	B = l1
	aB = l
	aC = l
	aD = l
	ae = l
	aE = l
	aF = l
	bw = 0
j:
	bK = m.G1
	if bK == 2 {
		goto k
	}
	j = l
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	w = B
	ah = aB
	L = aC
	d = aD
	C = aE
	n = aF
	aA = bw
n:
	bW = m.G1
	aH = 0
	if base.B2i32(bW == aH)|base.B2i32(j == aH) != 0 {
		goto o
	}
	c = ah
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	Q = w
	f = L
	o = ae
r:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	k = Q
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	aP = k
x:
	D = aP
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	aR = e
A:
	aS = aR
	ak = D
B:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	R = aS
	E = o
	F = n
D:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	ci = m.G1
	if ci == 0 {
		goto G
	}
	bm = R
	bn = ak
	bo = f
H:
	av = bm
	A = bn
	I = bo
	J = E
	K = F
g:
	cx = m.G1
	if cx != 0 {
		goto I
	}
	ab = base.B2i32(d == 0)
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	aw = ab
L:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	ax = aw
h:
	cH = m.G1
	if cH == 0 {
		goto P
	}
	ac = ax
Q:
	cJ = m.G1
	if cJ == 0 {
		goto R
	}
	ad = ac
S:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 5) != 0 {
		goto T
	}
	ay = A
U:
	cO = m.G1
	if cO == 0 {
		goto V
	}
	bs = ad
W:
	bt = bs
	bu = ay
X:
	cT = m.G1
	if cT == 0 {
		goto Y
	}
	az = bt
Z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(j == 6) != 0 {
		goto aa
	}
a:
	m.StepsLeft = b
	return
i:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 40
	bB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c6 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bC
	B = bJ
	aB = bD
	aC = bE
	aD = bF
	ae = bG
	aE = bH
	aF = bI
	bw = c6
	goto j
b:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = v
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aA
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 40
	m.StepsLeft = b
	return
k:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	j = bQ
	goto l
m:
	af = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if af == 0 {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	if 1 < uint32(bS) {
		goto a
	}
	if B == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	bT = base.B2i32(ag == 0)
	if ag == 0 {
		goto a
	}
	bU = int32(*(*int16)(unsafe.Add(a, uint32(af)+34)))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	w = aG
	ah = bT
	L = ag
	d = bV
	C = af
	n = bU
	aA = base.I64_extend_i32_u(aG) + 1
	goto n
o:
	m.StepsLeft = b - 1
	bX = Fn2210(m, d, aA)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		p = e
		q = w
		r = ah
		s = L
		t = ae
		u = n
		v = 0
		goto b
	}
	c = bX
	goto p
q:
	if c == 0 {
		goto a
	}
	if w != 0 {
		goto ab
	}
ac:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(w+c))) = uint8(aI)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(ai)+uint32(_consts[24]))))
	if b0 < aI {
		goto ad
	}
ae:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+80)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+201)))
	Q = aj
	f = b4
	o = b3
	goto r
ab:
	base.MemoryCopy(m, c, L, w)
	goto ac
ad:
	if ai == 91 {
		goto af
	}
	N = ai
ag:
	O = 1
	P = c
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(O+c))))
	if N == aJ {
		goto ai
	}
	aL = O
	aM = aJ
aj:
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aM)
	aN = 1
	O = aL + aN
	P = P + aN
	goto ah
af:
	N = 93
	goto ag
ak:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(b2)
	goto ae
ai:
	aK = O + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aK))))
	if b1 != N {
		goto ak
	}
	aL = aK
	aM = N
	goto aj
s:
	m.StepsLeft = b - 1
	b6 = Fn2507(m, Q, o, c, f)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b7 = m.G1
	if b7 == aO {
		p = e
		q = Q
		r = c
		s = f
		t = o
		u = n
		v = aO
		goto b
	}
	k = b6
	goto t
u:
	if f != 0 {
		D = k
		goto y
	}
	if k != 0 {
		goto al
	}
am:
	goto v
al:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if b9 != 0 {
		aS = e
		ak = k
		goto B
	}
	goto am
w:
	m.StepsLeft = b - 1
	cb = Fn2889(m, e, o, k, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = e
		q = k
		r = c
		s = f
		t = o
		u = n
		v = 2
		goto b
	}
	aP = cb
	goto x
z:
	aQ = base.B2i32(D == 0)
	if D == 0 {
		av = aQ
		A = D
		I = f
		J = o
		K = n
		goto g
	}
	aR = aQ
	goto A
C:
	aT = n - 1
	aU = aT * 12
	cf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	R = aU + cf
	E = aT
	F = aU
	goto D
E:
	m.StepsLeft = b - 1
	Fn3031(m, d, R, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		p = R
		q = ak
		r = c
		s = f
		t = E
		u = F
		v = 3
		goto b
	}
	goto F
G:
	S = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cj = base.B2i32(S == 0)
	if S == 0 {
		av = cj
		A = S
		I = f
		J = E
		K = F
		goto g
	}
	T = S
	aV = f
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(ck))))
	aW = base.B2i32(E != cl)
	if aW == 0 {
		goto ao
	}
	bl = aW
	at = aV
ap:
	au = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if au != 0 {
		T = au
		aV = at
		goto an
	}
	bm = bl
	bn = au
	bo = at
	goto H
ao:
	cm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aX = F + cm
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+10)))
	if aY&512 != 0 {
		goto aq
	}
	as = 0
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(T)+32))
	*(*int32)(unsafe.Add(a, uint32(bk))) = as
	bl = bk
	at = as
	goto ap
aq:
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	if g&3 == 0 {
		x = g
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cn == 0 {
		goto as
	}
	U = g + 1
	if U&3 == 0 {
		x = U
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if co == 0 {
		G = U
		goto d
	}
	V = g + 2
	if V&3 == 0 {
		x = V
		goto c
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cp == 0 {
		G = V
		goto d
	}
	aZ = 3
	W = g + aZ
	if W&aZ == 0 {
		x = W
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cq == 0 {
		G = W
		goto d
	}
	al = g + 4
	if al&3 != 0 {
		G = al
		goto d
	}
	x = al
c:
	a0 = x - 5
	a1 = x - 4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 4
	a3 = a0 + a2
	am = a1 + a2
	a4 = *(*int32)(unsafe.Add(a, uint32(am)))
	a5 = -2139062144
	if (16843008-a4|a4)&a5 == a5 {
		a0 = a3
		a1 = am
		goto at
	}
	a6 = a3
	an = am
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 1
	a8 = a6 + a7
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cr != 0 {
		a6 = a8
		an = an + a7
		goto au
	}
	G = a8
d:
	ao = G - g
av:
	y = g + ao
	if aY&4 != 0 {
		goto aw
	}
	bj = y
ax:
	as = bj + 1
	goto ar
as:
	ao = 0
	goto av
aw:
	X = y + 1
	if X&3 == 0 {
		z = X
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cs == 0 {
		goto ay
	}
	Y = y + 2
	if Y&3 == 0 {
		z = Y
		goto e
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ct == 0 {
		H = Y
		goto f
	}
	bv = 3
	Z = y + bv
	if Z&bv == 0 {
		z = Z
		goto e
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cu == 0 {
		H = Z
		goto f
	}
	aa = y + 4
	if aa&3 == 0 {
		z = aa
		goto e
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cv == 0 {
		H = aa
		goto f
	}
	ap = y + 5
	if ap&3 != 0 {
		H = ap
		goto f
	}
	z = ap
e:
	a9 = z - 5
	ba = z - 4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 4
	bc = a9 + bb
	aq = ba + bb
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	be = -2139062144
	if (16843008-bd|bd)&be == be {
		a9 = bc
		ba = aq
		goto az
	}
	bf = bc
	ar = aq
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	bh = bf + bg
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cw != 0 {
		bf = bh
		ar = ar + bg
		goto aA
	}
	H = bh
f:
	bi = H - X
aB:
	bj = ao + (bi + g) + 1
	goto ax
ay:
	bi = 0
	goto aB
I:
	ab = av
	goto J
K:
	if ab != 0 {
		ax = ab
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(cz) <= uint32(c) {
		goto aC
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(cA) <= uint32(c) {
		goto aD
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(cC)) {
		cD = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = cD
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		m.StepsLeft = b
		return
	}
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+552))
	bq = base.B2i32(bp == 0)
	if bp == 0 {
		ax = bq
		goto h
	}
	aw = bq
	goto L
aD:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return
M:
	m.StepsLeft = b - 1
	Fn2185(m, d, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		p = aw
		q = A
		r = c
		s = I
		t = J
		u = K
		v = 4
		goto b
	}
	goto N
O:
	m.StepsLeft = b
	return
P:
	cI = *(*int32)(unsafe.Add(a, _consts[25]))
	ac = base.B2i32(cI == 0)
	goto Q
R:
	if ac != 0 {
		bt = ac
		bu = A
		goto X
	}
	cK = *(*int32)(unsafe.Add(a, _consts[26]))
	ad = cK
	goto S
T:
	m.StepsLeft = b - 1
	cM = m.T0[ad].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		p = ad
		q = A
		r = c
		s = I
		t = J
		u = K
		v = 5
		goto b
	}
	ay = cM
	goto U
V:
	cP = 28479688
	cQ = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = cQ - ay
	cR = 28479724
	cS = *(*int32)(unsafe.Add(a, _consts[28]))
	br = cS - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = br
	bs = br
	goto W
Y:
	cU = *(*int32)(unsafe.Add(a, _consts[29]))
	az = cU
	goto Z
aa:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		p = az
		q = bu
		r = c
		s = I
		t = J
		u = K
		v = 6
		goto b
	}
	goto a
	goto a
}
func Fn3080(m *base.Module, l0 int32, l1 int32) {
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
	Fn2185(m, b, e)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[25]))
	t = base.B2i32(aJ == 0)
	goto u
v:
	if t != 0 {
		Z = t
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, _consts[26]))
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
	aQ = 28479688
	aR = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = aR - H
	aS = 28479724
	aT = *(*int32)(unsafe.Add(a, _consts[28]))
	X = aT - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = X
	Y = X
	goto A
C:
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn2185(m, b, d)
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
	ba = *(*int32)(unsafe.Add(a, _consts[25]))
	y = base.B2i32(ba == 0)
	goto P
Q:
	if y != 0 {
		af = y
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bh = 28479688
	bi = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bi - J
	bj = 28479724
	bk = *(*int32)(unsafe.Add(a, _consts[28]))
	ad = bk - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = ad
	ae = ad
	goto V
X:
	bm = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn2185(m, b, f)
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
	bB = *(*int32)(unsafe.Add(a, _consts[25]))
	C = base.B2i32(bB == 0)
	goto ai
aj:
	if C != 0 {
		ai = C
		goto ap
	}
	bD = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bI = 28479688
	bJ = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bJ - L
	bK = 28479724
	bL = *(*int32)(unsafe.Add(a, _consts[28]))
	ag = bL - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = ag
	ah = ag
	goto ao
aq:
	bN = *(*int32)(unsafe.Add(a, _consts[29]))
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
func Fn3126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = 28480084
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
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[30]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[30]))))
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
	af = 28480084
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
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[30]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[30]))))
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
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[30]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[30]))))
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
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[30]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[30]))))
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
func Fn3128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ck = Fn3013(m, k, F, aE, aE)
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
	cp = Fn2210(m, aa, 56)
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
	cB = Fn2210(m, k, E)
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
	cF = Fn2194(m, E)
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
	cQ = Fn2210(m, k, Z)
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
	cV = Fn2916(m, g, Y, c, l, Y, Y, Y, 131072, Y)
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
	c0 = Fn2912(m, g, O, au)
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
	Fn2775(m, k, O, bO)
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
func Fn3200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bY = Fn2210(m, d, aD)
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
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(al)+uint32(_consts[24]))))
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
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY&255)+uint32(_consts[30]))))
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
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[30]))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[30]))))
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
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[30]))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[30]))))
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
	cm = Fn2991(m, i, 26, I, J, H)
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
	Fn2254(m, X, 25205339, E)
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
	Fn2185(m, d, c)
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
	cD = *(*int32)(unsafe.Add(a, _consts[25]))
	ae = base.B2i32(cD == 0)
	goto K
L:
	if ae != 0 {
		bt = ae
		bu = K
		goto R
	}
	cF = *(*int32)(unsafe.Add(a, _consts[26]))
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
	cK = 28479688
	cL = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = cL - aB
	cM = 28479724
	cN = *(*int32)(unsafe.Add(a, _consts[28]))
	br = cN - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = br
	bs = br
	goto Q
S:
	cP = *(*int32)(unsafe.Add(a, _consts[29]))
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
func Fn3209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bT = Fn2425(m, c, 72, s, i, aO)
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[24]))))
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
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[24]))))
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
	b4 = Fn12622(m, g, 25335948)
	a = m.M
	b = m.StepsLeft
	aX = b4 & 1073741823
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+aX))))
	m.StepsLeft = b - 1
	b6 = Fn2403(m, g, aS, aX+base.B2i32(b5 != 0), 1)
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
	K = 25171744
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
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[30]))))
	N = b9
	A = a3
g:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[30]))))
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
	aq = 25403579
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
	a1 = 25171745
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
	A = 25171745
	goto g
ag:
	aq = 25348379
	goto ah
B:
	m.StepsLeft = b - 1
	Fn2254(m, n, 25307569, f)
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
	cf = Fn2519(m, j, f+24)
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
	cj = Fn2425(m, c, 154, B, i, C)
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
	cs = Fn2425(m, c, 73, U, i, V)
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
func Fn3229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = Fn3226(m, h, H, e, i)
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
	bN = Fn3229(m, h, c, J, i)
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
	bS = Fn3229(m, h, c, L, i)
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
	b0 = Fn3239(m, h, c, P, i, 0)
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
	ca = Fn2485(m, B, T, U, C, 0)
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
	ct = Fn3226(m, h, af, e, i)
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
func Fn3309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ck, cl, cm, cn, co, d, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, k, B, C, D, ab, J, bc, bd, be, Q, aE, R, cB int32
	var cC, cD, cE, cF, cG, cH, l, cI, cJ, bf, bg, ac, aF, e, cK, cL int32
	var ad, cM, bh, cN, cO, bi, cP, bj, bk, E, aG, cQ, aH, cR, bl, cS int32
	var bm, bn, cT, ae, h, i, cU, af, cV, cW, bo, cX, bp, cY, bq, cZ int32
	var br, aI, c0, aJ, c1, c2, c3, c4, c5, ag, c6, c7, c8, c9, S, F int32
	var bs, aK, da, db, dc, dd, de, df, dg, ah, dh, di, ai, dj, T, dk int32
	var aj, bt, bu, dl, aL, bv, aM, U, ak, dm, bw, dn, do, V, dp, W int32
	var bx, by, dq, X, dr, al, bz, bA, ds, aN, bB, aO, am, aP, dt, du int32
	var bC, dv, an, dw, bD, G, K, H, dx, dy, dz, bE, aQ, dA, aR, aS int32
	var aT, aU, dB, dC, dD, dE, dF, dG, ao, dH, dI, dJ, bF, dK, ap, dL int32
	var dM, aV, bG, dN, bH, aW, bI, I, aq, Y, ar, n, dO, dP, g, dQ int32
	var bJ, dR, dS, dT, dU, dV, bK, dW, L, dX, dY, dZ, d0, d1, d2, d3 int32
	var aX, d4, d5, bL, bM, d6, bN, d7, d8, aY, d9, aZ, ea, eb, bO, ec int32
	var bP, ed, bQ, bR, ee, ef, eg, eh, ei, ej, bS, ek, el, em, a0, en int32
	var c, eo, ep, as, eq, er, bT, es, et, bU, N, eu, ev, at, Z, ew int32
	var ex, bV, ey, ez, bW, eA, bX, j, eB, au, eC, av, eD, bY, aw, eE int32
	var a1, O, bZ, b0, b1, b2, a2, b3, b4, b5, a3, b6, b7, eF, aa, b8 int32
	var ax, eG, b9, eH, eI, P, eJ, eK, ca, eL, eM, eN, eO, eP, ay, eQ int32
	var eR, eS, eT, az, aA, q, o, eU, eV, eW, eX, eY, eZ, e0, a4, e1 int32
	var aB, e2, cb, a5, e3, cc, e4, e5, e6, a6, e7, cd, e8, e9, p, fa int32
	var fb, fc, fd, a7, fe, ff, ce, cf, cg, fg, fh, fi, fj, fk, fl, aC int32
	var fm, fn, fo, fp, fq, ch, fr, ci, fs, ft, fu, a8, a9, cj, fv, fw int32
	var fx, fy, ba, bb, fz, fA, r, s, t, u, v, w, x, y, z, fB int32
	var fC, fD, fE, fF, fG, f, fH, fI, fJ int32
	var fK, aD, fL int64
	_ = fw
	A = 0
	ck = m.G1
	if ck == 2 {
		goto m
	}
	k = l0
	B = l1
	C = l2
	D = l3
	ab = l4
	J = l5
	bc = A
	bd = A
	be = A
	Q = A
	aE = A
	R = A
n:
	cB = m.G1
	if cB == 2 {
		goto o
	}
	l = A
p:
	cI = m.G1
	if cI == 0 {
		goto q
	}
	ac = bc
	aF = bd
	e = be
r:
	cK = m.G1
	if cK == 0 {
		goto s
	}
	ad = aF
t:
	cM = m.G1
	bh = 0
	if base.B2i32(cM == bh)|base.B2i32(l == bh) != 0 {
		goto u
	}
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	bj = C
	bk = ad
x:
	E = bj
	aG = bk
y:
	cQ = m.G1
	if cQ != 0 {
		goto z
	}
	aH = aG&255 - 45
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	ae = ac
	h = aH
	i = aE
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	af = ae
E:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 1) != 0 {
		goto F
	}
	bp = af
G:
	cY = m.G1
	if cY == 0 {
		goto H
	}
	br = bp
I:
	aI = br
J:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(l == 2) != 0 {
		goto K
	}
	ap = E
L:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	I = B
	aq = ap
	Y = aI
	ar = Q
	n = R
N:
	dO = m.G1
	if dO == 0 {
		goto O
	}
	g = D
P:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	c = aq
R:
	eo = m.G1
	if eo == 0 {
		goto S
	}
	as = ar
T:
	eq = m.G1
	if eq|h != 0 {
		goto U
	}
	N = 0
V:
	eu = m.G1
	if eu == 0 {
		goto W
	}
	at = Y
	Z = as
X:
	ew = m.G1
	if ew == 0 {
		goto Y
	}
	ax = at
Z:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(l == 5) != 0 {
		goto aa
	}
	P = ax
ab:
	eJ = m.G1
	if eJ == 0 {
		goto ac
	}
ad:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(l == 6) != 0 {
		goto ae
	}
af:
	fq = m.G1
	if fq == 0 {
		ci = P
		goto ag
	}
	ch = P
ah:
	fr = m.G1
	if fr == 0 {
		goto ai
	}
aj:
	ci = ch
ag:
	fs = m.G1
	if fs == 0 {
		goto ak
	}
	a9 = I
	cj = N
al:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(l == 7) != 0 {
		goto am
	}
an:
	fy = m.G1
	if fy == 0 {
		goto a
	}
	ba = c
	bb = g
ao:
	fz = m.G1
	if fz == 0 {
		goto ap
	}
a:
	fA = m.G1
	if fA == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b
	return
m:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 48
	co = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = cp
	B = cA
	C = cq
	D = cr
	ab = cs
	J = ct
	bc = cu
	bd = cv
	be = cw
	Q = cx
	aE = cy
	R = cz
	goto n
b:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = z
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = y
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 48
	m.StepsLeft = b
	return
o:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	l = cH
	goto p
q:
	cJ = m.G0
	bf = cJ - 32
	m.G0 = bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = base.B2i32(bg != 44)
	aF = bg
	e = bf
	goto r
s:
	if ac != 0 {
		E = C
		aG = aF
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ad = cL
	goto t
u:
	m.StepsLeft = b - 1
	Fn3309(m, k, B, ad, D, ab, J)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		r = B
		s = C
		t = D
		u = ac
		v = ad
		w = Q
		x = aE
		y = R
		z = 0
		goto b
	}
	goto v
w:
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	bj = bi
	bk = cP
	goto x
z:
	aH = aG
	goto A
B:
	switch aH {
	case 0, 9:
	default:
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if cS != 168 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1387
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1388
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bn
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(cT)
	ae = base.B2i32(bm == bn)
	h = bm
	i = bl
	goto C
D:
	if ae != 0 {
		aI = ae
		goto J
	}
	af = e + 4
	goto E
F:
	m.StepsLeft = b - 1
	cW = Fn2409(m, af, h)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cX = m.G1
	if cX == bo {
		r = B
		s = E
		t = D
		u = af
		v = h
		w = Q
		x = i
		y = R
		z = bo
		goto b
	}
	bp = cW
	goto G
H:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	cZ = base.B2i32(bq == 0)
	if bq == 0 {
		goto a
	}
	br = cZ
	goto I
K:
	aJ = 0
	c1 = m.G1
	if c1 == 2 {
		goto as
	}
	S = k
	F = E
	bs = aJ
	aK = aJ
at:
	da = m.G1
	if da == 2 {
		goto au
	}
	ah = aJ
av:
	dh = m.G1
	if dh == 0 {
		goto aw
	}
	ai = bs
ax:
	dj = m.G1
	if dj == 0 {
		goto ay
	}
	aM = F
	U = ai
	ak = aK
az:
	dm = m.G1
	bw = 0
	if base.B2i32(dm == bw)|base.B2i32(ah == bw) != 0 {
		goto aA
	}
	V = aM
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
	W = V
	bx = U
	by = ak
aD:
	dq = m.G1
	if dq == 0 {
		goto aE
	}
	aO = W
	am = bx
	aP = by
aF:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ah == 1) != 0 {
		goto aG
	}
	an = aO
aH:
	dw = m.G1
	if an != 0 {
		goto aI
	}
	bD = 1
aJ:
	if bD == 0 {
		aQ = an
		goto i
	}
	G = an
	K = am
	H = aP
d:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ah == 2) != 0 {
		goto aK
	}
	bE = G
aL:
	aQ = bE
i:
	dA = m.G1
	if dA == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dK = m.G1
	if dK == 1 {
		r = B
		s = E
		t = D
		u = aI
		v = h
		w = Q
		x = i
		y = R
		z = 2
		goto b
	}
	ap = bF
	goto L
as:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 16
	c5 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	S = c6
	F = c9
	bs = c7
	aK = c8
	goto at
g:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aU
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = S
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aT
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 16
	bF = 0
	goto j
au:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	ah = dg
	goto av
aw:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	ai = base.B2i32(di&4 == 0)
	goto ax
ay:
	if ai != 0 {
		W = F
		bx = ai
		by = aK
		goto aD
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	if dk&2 != 0 {
		goto aN
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bt = 0
	bu = base.B2i32(aj == bt)
	if bu == bt {
		goto aO
	}
	bv = bu
aP:
	aM = bv
	U = T
	ak = aj
	goto az
aN:
	G = F
	K = T
	H = T
	goto d
aO:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+5)))
	aL = dl & 2
	if aL != 0 {
		G = aL
		K = T
		H = aj
		goto d
	}
	bv = aL
	goto aP
aA:
	m.StepsLeft = b - 1
	dn = Fn2457(m, S, U)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		aR = aM
		aS = U
		aT = ak
		aU = 0
		goto g
	}
	V = dn
	goto aB
aC:
	if V == 0 {
		G = V
		K = U
		H = ak
		goto d
	}
	aQ = V
	goto i
aE:
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(X)+5)))
	if dr&2 != 0 {
		goto aQ
	}
	al = *(*int32)(unsafe.Add(a, uint32(W)+16))
	bz = 0
	bA = base.B2i32(al == bz)
	if bA == bz {
		goto aR
	}
	bB = bA
aS:
	aO = bB
	am = X
	aP = al
	goto aF
aQ:
	G = W
	K = X
	H = X
	goto d
aR:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(al)+5)))
	aN = ds & 2
	if aN != 0 {
		G = aN
		K = X
		H = al
		goto d
	}
	bB = aN
	goto aS
aG:
	m.StepsLeft = b - 1
	du = Fn2457(m, S, am)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dv = m.G1
	if dv == bC {
		aR = aO
		aS = am
		aT = aP
		aU = bC
		goto g
	}
	an = du
	goto aH
aI:
	bD = dw
	goto aJ
aK:
	m.StepsLeft = b - 1
	dy = Fn2457(m, S, H)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		aR = G
		aS = K
		aT = H
		aU = 2
		goto g
	}
	bE = dy
	goto aL
aM:
	bF = aQ
	goto j
M:
	if ap != 0 {
		goto aT
	}
aU:
	aV = int32(*(*int16)(unsafe.Add(a, uint32(i)+32)))
	if aV < 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = dN + aV&65535*12
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+5)))
	if uint32(aW) < 66 {
		goto a
	}
	m.StepsLeft = b - 1
	bI = Fn3122(m, h)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(bI != 0)&base.B2i32(bI&255 != aW) != 0 {
		goto a
	}
	I = aW
	aq = aV
	Y = bG
	ar = base.B2i32(J == 0)
	n = bH
	goto N
aT:
	dM = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if dM != 1390 {
		goto a
	}
	goto aU
O:
	if ar != 0 {
		ba = aq
		bb = D
		goto ao
	}
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	g = dP
	goto P
Q:
	bJ = 0
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	L = g
	aD = 24
aW:
	dX = m.G1
	if dX == 2 {
		goto aX
	}
	aX = bJ
aY:
	d4 = m.G1
	d5 = m.G1
	if d5 != 0 {
		goto aZ
	}
	bL = base.B2i32(L == 0)
a0:
	if bL != 0 {
		goto a1
	}
	bM = 1
a2:
	if bM != 0 {
		goto a3
	}
	aZ = L
a4:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aX == 1) != 0 {
		goto a5
	}
	bP = aZ
a6:
	ed = m.G1
	if ed == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	en = m.G1
	if en == 1 {
		r = I
		s = aq
		t = g
		u = Y
		v = h
		w = ar
		x = i
		y = n
		z = 3
		goto b
	}
	c = a0
	goto R
aV:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bK)))
	fK = *(*int64)(unsafe.Add(a, uint32(bK)+4))
	L = dW
	aD = fK
	goto aW
k:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bR
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bQ
	*(*int64)(unsafe.Add(a, uint32(bS)+4)) = aD
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	a0 = 0
	goto h
aX:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aX = d3
	goto aY
aZ:
	bL = bJ
	goto a0
a1:
	bM = d4
	goto a2
a3:
	d6 = m.G1
	bN = 0
	if base.B2i32(d6 == bN)|base.B2i32(aX == bN) != 0 {
		goto a8
	}
	aY = L
a9:
	d9 = m.G1
	if d9 == 0 {
		goto ba
	}
	aZ = aY
	goto a4
a8:
	m.StepsLeft = b - 1
	d7 = Fn2210(m, L, aD)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bQ = L
		bR = 0
		goto k
	}
	aY = d7
	goto a9
ba:
	a0 = aY
	goto h
a5:
	m.StepsLeft = b - 1
	eb = Fn2194(m, aD)
	a = m.M
	b = m.StepsLeft
	bO = 1
	ec = m.G1
	if ec == bO {
		bQ = aZ
		bR = bO
		goto k
	}
	bP = eb
	goto a6
a7:
	a0 = bP
	goto h
S:
	if c == 0 {
		goto a
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	as = ep
	goto T
U:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(l == 4) != 0 {
		goto bb
	}
	bU = h
bc:
	N = bU
	goto V
bb:
	bT = 0
	m.StepsLeft = b - 1
	es = Fn3013(m, g, h, bT, bT)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		r = I
		s = c
		t = g
		u = Y
		v = h
		w = as
		x = i
		y = n
		z = 4
		goto b
	}
	bU = es
	goto bc
W:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+30)))
	at = base.B2i32(ev&1 == 0)
	Z = as & 72
	goto X
Y:
	if at != 0 {
		ch = at
		goto ah
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
	if ex&4 != 0 {
		goto bd
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	bW = int32(uint32(ez) >> 4)
	if bW != 0 {
		goto be
	}
	bX = 0
bf:
	j = bX
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	if j&3 == 0 {
		O = j
		goto e
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eB == 0 {
		goto bh
	}
	au = j + 1
	if au&3 == 0 {
		O = au
		goto e
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if eC == 0 {
		aa = au
		goto f
	}
	av = j + 2
	if av&3 == 0 {
		O = av
		goto e
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if eD == 0 {
		aa = av
		goto f
	}
	bY = 3
	aw = j + bY
	if aw&bY == 0 {
		O = aw
		goto e
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if eE == 0 {
		aa = aw
		goto f
	}
	a1 = j + 4
	if a1&3 != 0 {
		aa = a1
		goto f
	}
	O = a1
e:
	bZ = O - 5
	b0 = O - 4
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 4
	b2 = bZ + b1
	a2 = b0 + b1
	b3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	b4 = -2139062144
	if (16843008-b3|b3)&b4 == b4 {
		bZ = b2
		b0 = a2
		goto bi
	}
	b5 = b2
	a3 = a2
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = 1
	b7 = b5 + b6
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if eF != 0 {
		b5 = b7
		a3 = a3 + b6
		goto bj
	}
	aa = b7
f:
	b8 = aa - j
bk:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b8
	ax = e + 4
	goto Z
bd:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	ey = Fn12614(m, bV)
	a = m.M
	b = m.StepsLeft
	j = ey + bV + 1
	goto bg
be:
	eA = *(*int32)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[31])))
	bX = eA
	goto bf
bh:
	b8 = 0
	goto bk
aa:
	b9 = 1
	m.StepsLeft = b - 1
	eH = Fn2938(m, g, 36, ax, b9)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == b9 {
		r = I
		s = c
		t = g
		u = ax
		v = N
		w = Z
		x = i
		y = n
		z = 5
		goto b
	}
	P = eH
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto ad
ae:
	ca = 0
	eL = m.G1
	if eL == 2 {
		goto bl
	}
	az = g
	aA = P
	q = N
	o = ca
bm:
	eU = m.G1
	if eU == 2 {
		goto bn
	}
	a4 = ca
bo:
	e1 = m.G1
	if e1 == 0 {
		goto bp
	}
	aB = aA
bq:
	e2 = m.G1
	if aB != 0 {
		goto br
	}
	cb = 1
bs:
	a5 = 0
	e3 = m.G1
	if base.B2i32(e3 == a5)|base.B2i32(a4 == a5) != 0 {
		goto bt
	}
	cc = a5
bu:
	if cc != 0 {
		goto bv
	}
bw:
	e5 = m.G1
	if e5 == 0 {
		goto bx
	}
	a6 = aB
by:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(a4 == 1) != 0 {
		goto bz
	}
bA:
	e9 = m.G1
	if e9 == 0 {
		goto c
	}
	p = a6
bB:
	fa = m.G1
	if fa == 0 {
		goto bC
	}
c:
	fp = m.G1
	if fp == 1 {
		r = I
		s = c
		t = g
		u = P
		v = N
		w = Z
		x = i
		y = n
		z = 6
		goto b
	}
	goto af
bl:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	eR = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = eQ
	aA = eR
	q = eS
	o = eT
	goto bm
l:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = cg
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = o
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	goto c
bn:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	a4 = e0
	goto bo
bp:
	if aA != 0 {
		p = aA
		goto bB
	}
	aB = base.B2i32(q == 0)
	goto bq
br:
	cb = e2
	goto bs
bt:
	cc = cb
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn2186(m, az, q)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		cf = aB
		cg = 0
		goto l
	}
	goto bw
bx:
	e6 = base.B2i32(o == 0)
	if o == 0 {
		goto c
	}
	a6 = e6
	goto by
bz:
	m.StepsLeft = b - 1
	Fn2186(m, az, o)
	a = m.M
	b = m.StepsLeft
	cd = 1
	e8 = m.G1
	if e8 == cd {
		cf = a6
		cg = cd
		goto l
	}
	goto bA
bC:
	if o != 0 {
		goto bD
	}
	a7 = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = a7
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	fe = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fe | ff&4194824
	ce = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ce < a7 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ce + 1
	goto c
bD:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = o
	fb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fb | fc&4194824
	fd = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a7 = fd + 1
	goto bE
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(I)
	ft = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ft
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(base.B2i32(Z != 0))
	fu = int32(*(*int16)(unsafe.Add(a, uint32(i)+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fu
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+84))
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	if a8 != 0 {
		goto a
	}
	a9 = k + 84
	cj = a8
	goto al
am:
	m.StepsLeft = b - 1
	fw = Fn3042(m, k, 1467, a9)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		r = a9
		s = c
		t = g
		u = ci
		v = cj
		w = Z
		x = i
		y = n
		z = 7
		goto b
	}
	goto an
ap:
	if 62 < uint32(ba) {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = fL & base.I64_rotl(int64(-2), base.I64_extend_i32_u(ba))
	goto a
aq:
	m.G0 = e + 32
	goto ar
}
func Fn3540(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cl = Fn2842(m, Y, d)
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
	cq = Fn2856(m, d, 0, cp, 1)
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
	cv = Fn2203(m, E, aq)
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
	cS = Fn2203(m, ab, ac)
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
	da = Fn2843(m, d, 0)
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
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[32]))))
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
	Fn2845(m, d)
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
	Fn2845(m, d)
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
	Fn2259(m, R)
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
	Fn2254(m, aE, 25167726, 0)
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
	Fn2845(m, d)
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
	Fn2259(m, O)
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
func Fn3595(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cc = Fn2203(m, w, aV)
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
	cA = Fn2203(m, S, T)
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
	cT = Fn2203(m, x, bd)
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
	dh = Fn2203(m, V, W)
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
	Fn2343(m, C, h, g, bq, -1)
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
	dD = *(*int32)(unsafe.Add(a, _consts[33]))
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
	dG = Fn2190(m)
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
	dL = Fn2194(m, O)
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
	Fn2259(m, L)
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
	Fn2254(m, aE, 25167726, 0)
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
	Fn2343(m, C, F, aH, 0, 1373)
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
func Fn3971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, _consts[34]))
	X = bI
	j = aF
	Y = 0
	goto h
i:
	m.StepsLeft = b - 1
	bK = Fn3907(m, X, x)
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
	bU = Fn3927(m, c, ab)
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
	bZ = Fn8495(m, w, G, F, C, aN)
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
	b9 = Fn3927(m, c, ag)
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
	ch = Fn3947(m, c, ai)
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
	cn = Fn7346(m, O)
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
	ct = Fn3927(m, c, al)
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
	cy = *(*int32)(unsafe.Add(a, _consts[35]))
	aB = cy
	goto al
am:
	m.StepsLeft = b - 1
	Fn4979(m, aB, 25252322, j)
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
func Fn4047(m *base.Module, l0 int32) int32 {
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
	c1 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	c3 = Fn3907(m, as, x)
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
	Fn3911(m, f, 0, x, at, f)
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
	ds = *(*int32)(unsafe.Add(a, _consts[36]))
	av = ds
	goto aC
aD:
	m.StepsLeft = b - 1
	du = Fn5552(m, av, 24, 27861500)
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
	dA = Fn9361(m, a7, 27861572, a4)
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
	bK = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = bK
	dP = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	dQ = Fn10719(m, dP)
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
	dT = *(*int32)(unsafe.Add(a, _consts[34]))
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
	dV = Fn3907(m, ax, ay)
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
	d2 = Fn10971(m, B)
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
	if aB == 27861500 {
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
	Fn5019(m, O, 27861500)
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
	ew = Fn9371(m, aC, L)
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
	Fn5546(m, j, L)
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
	Fn5020(m, j, 25185173)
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
	eS = Fn3927(m, z, B)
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
	fg = Fn9126(m, aK)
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
	if aP == 27861500 {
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
	Fn5019(m, V, 27861500)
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
	fZ = Fn9371(m, aQ, T)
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
	Fn5546(m, k, T)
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
	Fn5020(m, k, 25185173)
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
func Fn4190(m *base.Module, l0 int32) int32 {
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
		p = 28505444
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
	aA = 28506972
U:
	p = aA
	goto a
S:
	p = 28505440
	goto a
R:
	p = 28505436
	goto a
T:
	aA = 28505372
	goto U
I:
	m.StepsLeft = b - 1
	b5 = Fn4117(m, x, g, y)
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
	Fn5650(m, 4, g)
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
	Fn4128(m, c, E)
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
	cQ = Fn4136(m, c)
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
func Fn4227(m *base.Module, l0 int32) int32 {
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
	bu = Fn7566(m, k)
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
	bG = Fn7566(m, k)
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
		bQ = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bS = Fn4117(m, L, ao, ao)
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
	bY = Fn4143(m, aq, 2, 4, 0, 66)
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
func Fn4249(m *base.Module, l0 int32) int32 {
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
	Y = 27745916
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
	ct = Fn11031(m)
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
	fi = Fn5553(m, a6, a3, a4, Y)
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
	fy = *(*int32)(unsafe.Add(a, _consts[38]))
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
	fA = Fn7530(m, aa)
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
	F = 25200053
	a8 = 2012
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
	fV = Fn4345(m, ac, cB, 10)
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
	fY = Fn9885(m, F)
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
	Fn10852(m, ae, ba, a8, a9, cD)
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
	gv = Fn4345(m, ah, cF, 10)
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
	aj = 25186170
	G = 25200053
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
	g0 = Fn9885(m, aj)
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
	g3 = Fn9885(m, G)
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
	Fn10915(m, bf, al, bg)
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
	hi = *(*int32)(unsafe.Add(a, _consts[39]))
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
	hB = *(*int32)(unsafe.Add(a, _consts[34]))
	ao = hB
	t = cO
	goto bB
bJ:
	cO = int32(uint32(cN)>>15) & 127
	goto bK
bC:
	m.StepsLeft = b - 1
	hD = Fn3907(m, ao, t)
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
	Fn3911(m, k, 0, t, bo, k)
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
	hW = *(*int32)(unsafe.Add(a, _consts[40]))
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
	ig = *(*int32)(unsafe.Add(a, _consts[34]))
	aq = ig
	u = cZ
	goto bS
b0:
	cZ = int32(uint32(cY)>>15) & 127
	goto b1
bT:
	m.StepsLeft = b - 1
	ii = Fn3907(m, aq, u)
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
	Fn3911(m, l, 0, u, bv, l)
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
	iV = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	iW = Fn5695(m, 24)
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
	iZ = Fn5542(m, J, 8199, 24)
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
	dd = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dd
	ax = dd
	goto cf
cg:
	m.StepsLeft = b - 1
	i4 = Fn5541(m, ax, aw, 7, 24)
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
	i8 = Fn5639(m, 0, 4)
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
	jn = *(*int32)(unsafe.Add(a, _consts[41]))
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
	jG = *(*int32)(unsafe.Add(a, _consts[34]))
	aA = jG
	w = dn
	goto cx
cF:
	dn = int32(uint32(dm)>>15) & 127
	goto cG
cy:
	m.StepsLeft = b - 1
	jI = Fn3907(m, aA, w)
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
	Fn3911(m, n, 0, w, bK, n)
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
	kl = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	km = Fn5695(m, 24)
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
	kp = Fn5542(m, P, 8199, 24)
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
	dB = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = dB
	aH = dB
	goto cU
cV:
	m.StepsLeft = b - 1
	ku = Fn5541(m, aH, aG, 7, 24)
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
	ky = Fn5639(m, 0, 4)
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
	k3 = Fn5715(m, 48)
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
	k6 = Fn5715(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 27863056
	*(*int64)(unsafe.Add(a, uint32(y))) = 770
	dO = y
	goto t
av:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+48))) = b0
	lk = *(*int32)(unsafe.Add(a, _consts[42]))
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
	lD = Fn5896(m, z, aM)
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
	lJ = Fn5896(m, S, b4)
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
	lX = *(*int32)(unsafe.Add(a, _consts[43]))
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
	mh = Fn5896(m, A, aQ)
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
	mn = Fn5896(m, T, ca)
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
	mR = Fn5715(m, 48)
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
	mU = Fn5715(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 27863064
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
	no = *(*int32)(unsafe.Add(a, _consts[44]))
	aV = no
	goto d2
d3:
	m.StepsLeft = b - 1
	nq = Fn5542(m, aV, 8, 40)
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
	nV = *(*int32)(unsafe.Add(a, _consts[44]))
	aX = nV
	goto ec
ed:
	m.StepsLeft = b - 1
	nX = Fn5542(m, aX, 8, 40)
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
	os = Fn5715(m, 48)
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
	ov = Fn5715(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 27863056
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
func Fn4302(m *base.Module, l0 int32, l1 int32) {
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
	dh = *(*int32)(unsafe.Add(a, _consts[45]))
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
	bm = *(*int32)(unsafe.Add(a, _consts[46]))
	bn = *(*int32)(unsafe.Add(a, _consts[45]))
	if bn != 0 {
		ae = bn
		goto i
	}
	m.StepsLeft = b - 1
	bo = Fn11031(m)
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
	bv = *(*int32)(unsafe.Add(a, _consts[45]))
	if bv != 0 {
		aL = bv
		goto j
	}
	m.StepsLeft = b - 1
	bw = Fn11031(m)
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
	Fn11375(m, aM, ag, aN, aN, ad)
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
	en = Fn5695(m, b9)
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
	eq = Fn5542(m, cc, 57626, F)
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
	Fn5557(m, i)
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
	ex = Fn5542(m, 0, 57626, 16)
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
	Fn5557(m, h)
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
	eE = Fn5554(m, v, ck)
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
	Fn5546(m, d, w)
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
	Fn5546(m, x, d)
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
	Fn5546(m, P, n)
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
	fc = *(*int32)(unsafe.Add(a, _consts[45]))
	if fc == 0 {
		goto bd
	}
be:
	m.G0 = A + 16
	goto af
bd:
	j = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn9990(m, j, cP)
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
	Fn9972(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto bg
}
func Fn4543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[47]))
	a6 = base.B2i32(a5 <= C)
	if a5 <= C {
		af = C
		ag = a6
		c = 0
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[48])))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[49]))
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
	b9 = Fn9884(m, 25251755, 8)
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
	*(*int32)(unsafe.Add(a, _consts[49])) = aa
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
	cs = Fn10580(m, J, ab, 2)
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
	cI = Fn7346(m, g)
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
	bb = 25360257
	bc = *(*int32)(unsafe.Add(a, _consts[50]))
	bd = base.B2i32(bc == d)
	if bd == 0 {
		goto ax
	}
	ai = bb
ay:
	cX = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn4979(m, P, 25203536, Q)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[52]))
	bf = base.B2i32(c != c3)
	if bf != 0 {
		an = bf
		goto S
	}
	G = k
	goto b
T:
	m.StepsLeft = b - 1
	c5 = Fn9433(m, w)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[52]))
	if base.B2i32(k != c8)&base.B2i32(E != 1048576) == 0 {
		goto aC
	}
	bg = 25360257
	bh = *(*int32)(unsafe.Add(a, _consts[50]))
	if k != bh {
		goto aD
	}
	ap = bg
aE:
	db = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn4979(m, R, 25203536, f)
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
	dD = Fn4504(m, h)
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
	dG = Fn4511(m, aF)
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
	dL = Fn9431(m, W, aH, aG)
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
func Fn4657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, c1, c2, c3, c4, c5, s, c6, c7, c8, c9, da, db, dc, bx, d int32
	var e, h, by, bz, bA, dd, de, df, dg, dh, di, dj, g, dk, dl, bB int32
	var bC, dm, F, i, G, S, dn, do, bD, az, dp, dq, dr, ds, dt, T int32
	var du, dv, dw, dx, t, U, bE, aA, dy, dz, dA, dB, dC, dD, dE, aB int32
	var dF, dG, V, dH, bF, dI, dJ, j, dK, aC, dL, dM, bG, dN, dO, bH int32
	var dP, bI, bJ, bK, dQ, dR, dS, dT, dU, dV, W, dW, dX, dY, aD, dZ int32
	var x, d0, bL, X, d1, y, d2, d3, d4, d5, d6, Y, d7, d8, d9, ea int32
	var aE, bM, bN, bO, eb, ec, ed, ee, ef, eg, eh, aF, ei, ej, bP, Z int32
	var aG, ek, bQ, bR, bS, z, A, bT, aH, aa, bU, el, bV, em, aI, bW int32
	var ab, H, aJ, aK, I, J, aL, aM, en, bX, bY, eo, ep, ac, bZ, eq int32
	var aN, er, ad, ae, es, et, b0, eu, b1, b2, b3, ev, ew, ex, ey, ez int32
	var eA, af, eB, eC, eD, b4, b5, eE, aO, eF, ag, aP, b6, eG, eH, K int32
	var eI, eJ, eK, aQ, eL, ah, ai, aj, eM, k, eN, eO, eP, eQ, eR, L int32
	var eS, eT, eU, eV, eW, aR, aS, b7, b8, b9, eX, eY, eZ, e0, e1, e2 int32
	var e3, aT, e4, e5, ca, aU, aV, e6, cb, cc, cd, ce, B, aW, aX, aY int32
	var cf, e7, cg, e8, aZ, ch, ak, a0, a1, N, a2, e9, ci, cj, fa, fb int32
	var al, fc, O, fd, ck, fe, cl, ff, cm, cn, fg, fh, fi, fj, fk, fl int32
	var P, fm, fn, fo, co, fp, cp, a3, c, f, fq, fr, am, fs, u, cq int32
	var cr, ft, a4, fu, cs, ct, a5, cu, fv, cv, an, a6, fw, cw, a7, fx int32
	var fy, fz, cx, ao, ap, fA, a8, a9, fB, fC, ba, fD, cy, cz, Q, fE int32
	var fF, cA, aq, ar, as, fG, bb, bc, fH, fI, bd, fJ, cB, be, fK, bf int32
	var at, au, bg, fL, fM, av, fN, R, fO, fP, fQ, fR, fS, C, fT, fU int32
	var fV, fW, fX, fY, v, aw, cC, cD, bh, bi, fZ, f0, f1, f2, f3, f4 int32
	var f5, bj, f6, cE, cF, bk, D, f7, cG, f8, f9, l, ga, bl, cH, gb int32
	var cI, bm, bn, bo, gc, cJ, gd, cK, ge, gf, cL, cM, bp, bq, br, bs int32
	var gg, cN, gh, gi, gj, cO, cP, cQ, cR, cS, gk, gl, gm, gn, gp, gq int32
	var E, gr, gs, gt, cT, gu, cU, gv, gw, cV, gx, cW, bt, bu, bv, gy int32
	var gz, ax, gA, gB, gC, cX, cY, cZ, c0, gD, gE, bw, gF, gG, gH, n int32
	var o, p, q, r, gI, gJ, gK, gL, gM, gN, w, gO, gP, gQ int32
	ay = 0
	c1 = m.G1
	if c1 == 2 {
		goto t
	}
	bx = l0
	d = l1
	e = l2
	h = l3
	by = l4
	bz = ay
	bA = ay
u:
	dd = m.G1
	if dd == 2 {
		goto v
	}
	g = ay
w:
	dk = m.G1
	if dk == 0 {
		goto x
	}
	F = bx
	i = by
	G = bz
	S = bA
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
	X = F
E:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	aO = e
G:
	eF = m.G1
	if eF == 0 {
		a3 = X
		c = aO
		f = x
		goto g
	}
	ag = X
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
		a3 = ag
		c = aQ
		f = K
		goto g
	}
	ah = ag
	ai = aQ
	aj = K
h:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	cp = ai
N:
	a3 = ah
	c = cp
	f = aj
g:
	fq = m.G1
	if fq == 0 {
		goto O
	}
	am = a3
P:
	fs = m.G1
	if fs == 0 {
		goto Q
	}
	ao = am
	ap = h
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	a9 = ao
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
	aq = ba
	ar = c
	as = ap
X:
	fG = m.G1
	if fG == 0 {
		goto Y
	}
	bc = aq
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
	at = bd
	au = ar
	bg = f
ad:
	fL = m.G1
	if fL == 0 {
		goto ae
	}
	av = at
af:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	cU = av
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
	bt = au
	bu = as
	bv = bg
am:
	gy = m.G1
	if gy == 0 {
		goto an
	}
	ax = cW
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
	cX = ax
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
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = S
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
	S = dm
	goto y
z:
	switch e {
	case 0:
		ah = F
		ai = e
		aj = G
		goto h
	case 1:
		ag = F
		aP = e
		b6 = G
		goto H
	default:
	}
	goto A
B:
	az = 0
	dp = m.G1
	if dp == 2 {
		goto ay
	}
	t = e
	U = h
	bE = az
	aA = az
az:
	dy = m.G1
	if dy == 2 {
		goto aA
	}
	aB = az
aB:
	dF = m.G1
	if dF == 0 {
		goto aC
	}
	V = bE
aD:
	dH = m.G1
	bF = 0
	if base.B2i32(dH == bF)|base.B2i32(aB == bF) != 0 {
		goto aE
	}
	j = V
aF:
	dK = m.G1
	if dK != 0 {
		goto aG
	}
	aC = base.B2i32(t <= 0)
aH:
	dL = m.G1
	if dL == 0 {
		goto aI
	}
aJ:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aB == 1) != 0 {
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
	x = aD
	goto C
ay:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	dv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(T)+4))
	t = du
	U = dx
	bE = dv
	aA = dw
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
	W = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bJ
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	aD = 0
	goto e
aA:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aB = dE
	goto aB
aC:
	dG = *(*int32)(unsafe.Add(a, _consts[34]))
	V = dG
	goto aD
aE:
	m.StepsLeft = b - 1
	dI = Fn3907(m, V, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bI = V
		bJ = aA
		bK = 0
		goto k
	}
	j = dI
	goto aF
aG:
	aC = aA
	goto aH
aI:
	if aC != 0 {
		goto d
	}
	if U == 0 {
		goto d
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3911(m, j, 0, t, U, j)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dN = m.G1
	if dN == bG {
		bI = j
		bJ = aC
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
	aD = j
	goto e
aN:
	aD = j
	goto e
D:
	bL = base.B2i32(e < 2)
	if e < 2 {
		ah = bL
		ai = e
		aj = x
		goto h
	}
	X = bL
	goto E
F:
	y = 0
	d2 = m.G1
	if d2 == 2 {
		goto aO
	}
	aE = x
	bM = y
	bN = y
	bO = y
aP:
	eb = m.G1
	if eb == 2 {
		goto aQ
	}
	aF = y
aR:
	ei = m.G1
	if ei == 0 {
		goto aS
	}
	z = aE
	A = bM
	bT = y
	aH = bN
	aa = bO
	bU = y
aT:
	el = m.G1
	if el == 0 {
		goto aU
	}
	aL = z
	aM = A
aV:
	en = m.G1
	bX = 0
	if base.B2i32(en == bX)|base.B2i32(aF == bX) != 0 {
		goto aW
	}
aX:
	ep = m.G1
	if ep == 0 {
		goto aY
	}
	ac = aL
	bZ = aM
aZ:
	eq = m.G1
	if eq != 0 {
		goto a0
	}
	aN = aa + 12
a1:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aF == 1) != 0 {
		goto a2
	}
	b0 = ac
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
		n = X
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
	Y = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aE = d7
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
	af = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b1
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aH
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
	aF = eh
	goto aR
aS:
	ej = m.G0
	bP = 16
	Z = ej - bP
	m.G0 = Z
	aG = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aE
	ek = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ek+bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = bR & 2147418113
	z = bQ
	A = bS
	bT = base.B2i32(bS == 858980353)
	aH = aG
	aa = Z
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
	ab = z
	H = A
a6:
	if H == 858980353 {
		I = ab
		J = H
		goto b
	}
	aJ = base.B2i32(H == 1145307137)
	if H == 1145307137 {
		I = ab
		J = aJ
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	if aK != 0 {
		ac = aK
		bZ = aJ
		goto aZ
	}
	I = aK
	J = aJ
b:
	aL = I
	aM = J
	goto aV
a5:
	bV = z
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(bV-4)))
	aI = em & -4
	bW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bW&2 == 0 {
		bV = aI
		goto a7
	}
	ab = aI
	H = bW & 2147418113
	goto a6
aW:
	bY = 0
	m.StepsLeft = b - 1
	Fn10759(m, 25235016, 2, bY)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		b1 = aL
		b2 = aM
		b3 = bY
		goto m
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aN = bZ
	goto a1
a2:
	ad = 1
	ae = 0
	m.StepsLeft = b - 1
	es = Fn10970(m, aH, ac, ad, aN, ae, ae, ae, ae, ad)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == ad {
		b1 = ac
		b2 = aN
		b3 = ad
		goto m
	}
	b0 = es
	goto a3
a4:
	m.G0 = aa + 16
	b4 = b0
	goto l
I:
	eH = *(*int32)(unsafe.Add(a, uint32(h)))
	K = eH
	goto J
K:
	m.StepsLeft = b - 1
	eJ = Fn10971(m, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		n = ag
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
	al = a2
bj:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aT == 1) != 0 {
		goto bk
	}
	cl = al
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
		n = ah
		o = ai
		p = h
		q = aj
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
	P = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aR
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aW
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
	aV = *(*int32)(unsafe.Add(a, _consts[53]))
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
	ak = B
	a0 = aX
bo:
	if a0 == 858980353 {
		N = ak
		goto c
	}
	if a0 == 1145307137 {
		N = ak
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ak-4)))
	if a1 != 0 {
		al = a1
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
	ak = aZ
	a0 = ch & 2147418113
	goto bo
bg:
	cj = 0
	m.StepsLeft = b - 1
	Fn10759(m, 25235016, 2, cj)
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
	O = 0
	m.StepsLeft = b - 1
	fd = Fn10970(m, aW, al, aR, aS, O, O, O, O, O)
	a = m.M
	b = m.StepsLeft
	ck = 1
	fe = m.G1
	if fe == ck {
		cm = al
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
	fr = *(*int32)(unsafe.Add(a, uint32(S+4)))
	am = fr
	goto P
Q:
	if am != 0 {
		cW = am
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
	ao = base.B2i32(c == 0)
	ap = u
	goto R
bq:
	a4 = int32(uint32(cq)>>15) & 127
	goto br
bs:
	ct = c & 1
	if ct != 0 {
		an = 4
		goto f
	}
	a5 = 0
	if c == a5 {
		an = a5
		goto f
	}
	if c&2 != 0 {
		an = a5
		goto f
	}
	cu = 4
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if fv&31 == cu {
		goto bw
	}
	cv = 0
bx:
	an = cv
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
	fx = cs & (a7 | (an | ct))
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
	if ao != 0 {
		ba = ao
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
	Fn5546(m, ap, c)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		n = a9
		o = c
		p = ap
		q = f
		r = 4
		goto a
	}
	goto V
W:
	cy = 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d+cy))))
	Q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if fE&32 != 0 {
		goto bA
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	cA = fF
bB:
	*(*int32)(unsafe.Add(a, uint32(cA+cz<<3+4))) = f
	aq = base.B2i32(f == 0)
	ar = Q
	as = cz
	goto X
bA:
	cA = Q + 12
	goto bB
Y:
	if aq != 0 {
		bd = aq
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
	Fn5546(m, ar, f)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		n = bc
		o = ar
		p = as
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
	at = base.B2i32(bf&255 != 16)
	au = be
	bg = bf
	goto ad
ae:
	if at != 0 {
		cV = at
		goto ak
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	av = fM
	goto af
ag:
	R = 0
	fO = m.G1
	if fO == 2 {
		goto bC
	}
	v = S
	aw = av
	cC = R
	cD = R
	bh = R
	bi = R
bD:
	fZ = m.G1
	if fZ == 2 {
		goto bE
	}
	bj = R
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
	l = aw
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
		n = av
		o = au
		p = as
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
	aw = fY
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
	f8 = Fn7561(m, aw, 7, 25170061, 3361)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		cO = aw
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
	Fn3980(m, v, bq, 0, bs, br, bp)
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
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(gw)
	goto aj
al:
	m.G0 = i + 16
	m.StepsLeft = b
	return 2
an:
	gz = *(*int32)(unsafe.Add(a, _consts[54]))
	ax = gz
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4979(m, ax, 25289434, 0)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		n = ax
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
	gE = *(*int32)(unsafe.Add(a, _consts[54]))
	bw = gE
	goto au
av:
	m.StepsLeft = b - 1
	Fn4979(m, bw, 25289434, 0)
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
func Fn4698(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	b4 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	b9 = Fn9555(m, d, c)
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
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	cy = Fn7345(m, D, O)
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
	cD = Fn7346(m, v)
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
	Fn4399(m, au, O, 25239754)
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
	dc = Fn10805(m, T, aB, aC, aD, bi)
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
	ds = Fn4132(m, V, d, W)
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
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	bq = *(*int32)(unsafe.Add(a, _consts[56]))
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
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	dG = Fn9555(m, i, Z)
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
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	d5 = Fn7345(m, G, ac)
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
	ea = Fn7346(m, w)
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
	Fn4399(m, aQ, ac, 25239754)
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
	eK = Fn10805(m, ah, aX, aY, aZ, bB)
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
	e0 = Fn4132(m, a0, i, aj)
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
func Fn4955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b4 = base.B2i32(T == 27746648)
	if T == 27746648 {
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
	Fn5019(m, C, 27746648)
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
	aZ = Fn3937(m, O, P)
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
	cd = Fn7346(m, I)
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
	cx = *(*int32)(unsafe.Add(a, _consts[34]))
	aE = cx
	goto az
aA:
	m.StepsLeft = b - 1
	cz = Fn3907(m, aE, ad)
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
	cP = Fn3927(m, d, ae)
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
	Fn5546(m, B, d)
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
	Fn3924(m, O, P, aj)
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
	dk = *(*int32)(unsafe.Add(a, _consts[37]))
	al = dk
	am = bw ^ V - bw
	goto aL
aM:
	aK = 1
	m.StepsLeft = b - 1
	dm = Fn4117(m, al, aK, aK)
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
	Fn3924(m, O, P, an)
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
	dF = Fn3937(m, dE, e)
	a = m.M
	b = m.StepsLeft
	ao = dF
	goto ai
aj:
	m.StepsLeft = b - 1
	dH = Fn3927(m, d, ao)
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
	Fn5020(m, Y, 25166915)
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
func Fn5146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	dq = *(*int32)(unsafe.Add(a, _consts[44]))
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
	ds = Fn5542(m, N, 8, O)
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
	bw = 27749024
a1:
	Q = n + 16
	R = bw
	goto aM
a0:
	bw = 27748912
	goto a1
aN:
	m.StepsLeft = b - 1
	dy = Fn9306(m, Q, R, d)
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
	dE = *(*int32)(unsafe.Add(a, _consts[57]))
	av = dE
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4979(m, av, 25356262, 0)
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
	eb = Fn8285(m)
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
	bL = *(*int32)(unsafe.Add(a, _consts[58]))
	aG = base.B2i32(aF == bL)
	aH = bL
	goto bb
bc:
	if aG == 0 {
		goto bi
	}
bj:
	eh = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	ei = Fn12566(m, eh)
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
	ek = Fn12448(m, W)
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
	eA = Fn9884(m, 25183723, 9)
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
	eD = Fn9892(m, C)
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
	eG = Fn5930(m, B, X, Y)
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
	eO = Fn5715(m, 98328)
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
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60]))) = 0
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
	e9 = Fn12298(m, ab)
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
	Fn11382(m, E, aU, aV)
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
	f2 = Fn5030(m, r)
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
	gt = *(*int32)(unsafe.Add(a, _consts[61]))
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
	gw = Fn10952(m, x, y, a4, a4)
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
	gB = Fn10949(m, x, y, an, am, an)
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
	gI = Fn9523(m, o)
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
	Fn5141(m, r, bh, bi, ar, bj, bk, 0, as)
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
	ha = *(*int32)(unsafe.Add(a, _consts[46]))
	if ha != 0 {
		goto ce
	}
	m.StepsLeft = b - 1
	Fn12630(m, ap)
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
	cG = *(*int32)(unsafe.Add(a, _consts[45]))
	if cG == 0 {
		goto cf
	}
	G = cG
cg:
	if G == 0 {
		aq = G
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, _consts[62]))
	if hc != 0 {
		aq = G
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(G+328)))
	m.StepsLeft = b - 1
	Fn5640(m, hd, ap)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	he = Fn5522(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, he, ap)
	a = m.M
	b = m.StepsLeft
	goto f
cf:
	m.StepsLeft = b - 1
	bm = Fn11031(m)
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
func Fn5251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	af = Fn12628(m, bz)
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
	Fn12631(m, v)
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
	eL = Fn4547(m, aj, bv, ad)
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
	eS = Fn12614(m, dv)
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
	eU = Fn5251(m, v, cv, bs, bt, ad, cw)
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
	Fn12631(m, v)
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
	e7 = Fn4547(m, G, bv, ad)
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
func Fn5271(m *base.Module, l0 int32) int32 {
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
	cx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = cw
	bj = cC
	A = cB
	W = cy
	bk = cx
	u = cz
	r = cA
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
	Fn9456(m, c)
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
	F = 27748176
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
	Fn5019(m, ac, F)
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
	Fn5020(m, v, az)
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
	m.StepsLeft = b - 1
	bH = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	Fn5546(m, c, h)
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
	bM = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn4979(m, ai, 25384781, ah)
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
	Fn5120(m, H)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[63]))
	aO = d1
	goto a9
ba:
	bR = 0
	m.StepsLeft = b - 1
	Fn4979(m, aO, 25167197, bR)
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
	ej = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(ej) <= uint32(R) {
		aV = al
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[65]))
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
	if eo&1 == 0 {
		goto bj
	}
	bW = bV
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
	ep = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = ep
	goto bk
bl:
	aW = 0
	goto bm
X:
	m.StepsLeft = b - 1
	Fn4979(m, ak, 25384929, an)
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
	m.StepsLeft = b - 1
	bZ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bZ
	ew = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	m.StepsLeft = b - 1
	b0 = Fn10743(m, ew)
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
	m.StepsLeft = b - 1
	b3 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	Fn5546(m, s, e)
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
		e1 = *(*int32)(unsafe.Add(a, _consts[37]))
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
	e3 = Fn4117(m, aq, a5, a5)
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
	fj = *(*int32)(unsafe.Add(a, _consts[63]))
	as = fj
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4979(m, as, 25261859, d)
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
	fo = *(*int32)(unsafe.Add(a, _consts[63]))
	at = d + 16
	au = fo
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4979(m, au, 25384813, at)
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
	ft = *(*int32)(unsafe.Add(a, _consts[66]))
	bf = ft
	goto aB
aC:
	fv = m.G1
	if fv == 2 {
		goto bF
	}
	av = bf
	bg = 25214533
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
	fK = Fn5105(m, av, bg)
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
	Fn5150(m, bi)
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
func Fn5306(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, dl, dm, dn, do, dp, e, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, w, aa, ab, bT, ac, bU, bV, bW, bX, bY, bZ, dB, dC, dD int32
	var dE, dF, dG, dH, i, dI, dJ, b0, dK, dL, ad, ae, b1, dM, af, dN int32
	var b2, aR, aS, j, l, n, g, o, ag, ah, dO, b3, b4, dP, dQ, dR int32
	var dS, dT, aT, dU, dV, dW, I, J, aU, dX, dY, dZ, d0, d1, d2, d3 int32
	var aV, d4, d5, b5, d6, d7, b6, d8, d9, aW, ea, ai, eb, ec, b7, ed int32
	var b8, ee, b9, ca, ef, eg, eh, ei, ej, ek, aX, el, em, en, aY, eo int32
	var aZ, ep, eq, K, er, cb, es, a0, et, eu, ev, ew, ex, aj, ey, ez int32
	var eA, eB, L, N, ak, al, eC, eD, eE, eF, eG, eH, eI, a1, eJ, eK int32
	var cc, eL, eM, cd, eN, eO, a2, eP, am, eQ, eR, ce, eS, cf, eT, cg int32
	var ch, eU, eV, eW, eX, eY, eZ, an, e0, e1, e2, a3, ci, e3, a4, e4 int32
	var e5, e6, a5, e7, cj, e8, ck, x, ao, ap, a6, e9, aq, fa, fb, fc int32
	var fd, fe, A, ff, fg, fh, fi, fj, fk, a7, y, ar, cl, cm, cn, fl int32
	var fm, fn, fo, fp, fq, fr, co, fs, ft, a8, a9, ba, fu, cp, bb, p int32
	var cq, as, fv, fw, bc, fx, at, fy, cr, bd, fz, au, fA, fB, fC, cs int32
	var fD, ct, be, av, fE, fF, bf, fG, fH, fI, fJ, fK, fL, fM, B, fN int32
	var fO, fP, cu, fQ, c, fR, fS, fT, C, fU, cv, fV, fW, fX, fY, fZ int32
	var bg, f0, f1, f2, O, P, bh, f3, f4, f5, f6, f7, f8, f9, bi, ga int32
	var gb, cw, gc, gd, cx, ge, gf, bj, gg, aw, gh, gi, cy, gj, cz, gk int32
	var cA, cB, gl, gm, gn, gp, gq, gr, bk, gs, gt, gu, bl, gv, bm, gw int32
	var ax, gx, gy, Q, gz, cC, gA, bn, gB, gC, gD, gE, gF, ay, gG, gH int32
	var gI, gJ, R, S, az, aA, gK, gL, gM, gN, gO, gP, gQ, bo, gR, gS int32
	var cD, gT, gU, cE, gV, gW, bp, gX, aB, gY, gZ, cF, g0, cG, g1, cH int32
	var cI, g2, g3, g4, g5, g6, g7, aC, g8, g9, ha, bq, hb, br, hc, cJ int32
	var hd, he, cK, bs, hf, cL, hg, bt, hh, cM, hi, cN, cO, D, bu, bv int32
	var bw, bx, hj, hk, cP, aD, cQ, cR, cS, aE, by, hl, bz, hm, hn, ho int32
	var hp, hq, T, hr, hs, ht, hu, hv, aF, E, aG, cT, cU, hw, hx, hy int32
	var hz, hA, hB, hC, cV, hD, hE, bA, bB, hF, bC, z, cW, hG, hH, bD int32
	var hI, aH, hJ, hK, hL, cX, hM, aI, hN, cY, bE, hO, hP, hQ, hR, hS int32
	var hT, hU, U, hV, hW, hX, cZ, hY, h, hZ, h0, c0, h1, c1, aJ, aK int32
	var F, V, h2, c2, h3, h4, h5, h6, h7, bF, h8, h9, ia, W, X, bG int32
	var ib, ic, id, ie, ig, ih, ii, bH, ij, ik, c3, il, im, c4, in, io int32
	var bI, ip, aL, iq, ir, c5, is, c6, it, c7, c8, iu, iv, iw, ix, iy int32
	var iz, bJ, iA, iB, iC, bK, iD, bL, iE, G, iF, iG, c9, bM, iH, bN int32
	var iI, iJ, iK, iL, iM, aM, iN, iO, iP, iQ, Y, Z, aN, aO, iR, iS int32
	var iT, iU, iV, iW, iX, bO, iY, iZ, da, i0, i1, db, i2, i3, bP, i4 int32
	var aP, i5, i6, dc, i7, dd, i8, de, df, i9, ja, jb, jc, jd, je, aQ int32
	var jf, jg, jh, bQ, ji, bR, jj, dg, dh, di, dj, dk, bS, H, jk, k int32
	var jl, q, r, s, t, u, v, jm, jn, jo, jp, jq, jr, f, js, jt int32
	var ju int32
	d = 0
	dl = m.G1
	if dl == 2 {
		goto x
	}
	w = l0
	aa = d
	ab = d
	bT = d
	ac = d
	bU = d
	bV = d
	bW = d
	bX = d
	bY = d
	bZ = d
y:
	dB = m.G1
	if dB == 2 {
		goto z
	}
	i = d
A:
	dI = m.G1
	if dI == 0 {
		goto B
	}
	aS = w
	j = bT
	l = bU
	n = bV
	g = bW
	o = bX
	ag = bY
	ah = bZ
C:
	dO = m.G1
	b3 = 0
	if base.B2i32(dO == b3)|base.B2i32(i == b3) != 0 {
		goto D
	}
	aZ = aS
E:
	ep = m.G1
	if ep == 0 {
		goto F
	}
	K = aZ
G:
	er = m.G1
	if K != 0 {
		goto H
	}
	cb = 1
I:
	if cb == 0 {
		a5 = K
		goto i
	}
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	a4 = K
K:
	e4 = m.G1
	if e4 == 0 {
		goto L
	}
	a5 = a4
i:
	e7 = m.G1
	if e7 == 0 {
		goto M
	}
	ck = a5
	x = ab
N:
	ao = ck
	ap = aa
	a6 = ac
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(i == 2) != 0 {
		goto P
	}
	c = ao
Q:
	fR = m.G1
	if fR == 0 {
		goto R
	}
	C = a6
S:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(i == 3) != 0 {
		goto T
	}
	bm = ap
U:
	gw = m.G1
	if gw != 0 {
		goto V
	}
	ax = base.B2i32(bm == 0)
W:
	gx = m.G1
	if gx == 0 {
		goto X
	}
	Q = ax
Y:
	gz = m.G1
	if Q != 0 {
		goto Z
	}
	cC = 1
aa:
	if cC != 0 {
		goto ab
	}
	bs = Q
ac:
	hf = m.G1
	if hf == 0 {
		goto ad
	}
	bt = bs
j:
	hh = m.G1
	if hh == 0 {
		goto ae
	}
	cN = x
	cO = C
af:
	D = c
	bu = bt
	bv = cN
	bw = cO
	bx = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = m.G1
	if hj == 0 {
		goto ag
	}
	aE = D
	by = bv
ah:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(i == 5) != 0 {
		goto ai
	}
	h = aE
aj:
	hZ = m.G1
	if hZ == 0 {
		goto ak
	}
	aJ = bu
	aK = by
	F = bw
	V = bx
al:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(i == 6) != 0 {
		goto am
	}
	bL = aJ
an:
	iE = m.G1
	if iE != 0 {
		goto ao
	}
	G = base.B2i32(bL == 0)
ap:
	iF = m.G1
	if iF == 0 {
		goto aq
	}
	bM = aK
ar:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
	bR = bM
at:
	jj = m.G1
	if jj == 0 {
		goto au
	}
	dj = G
	dk = bR
av:
	bS = dj
	H = dk
l:
	jk = m.G1
	if jk == 0 {
		goto aw
	}
ax:
	k = H
a:
	jl = m.G1
	if jl == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 44
	dp = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	du = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = dq
	aa = dA
	ab = dr
	bT = ds
	ac = dt
	bU = du
	bV = dv
	bW = dw
	bX = dx
	bY = dy
	bZ = dz
	goto y
b:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = v
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ah
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 44
	m.StepsLeft = b
	return 0
z:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	i = dH
	goto A
B:
	dJ = m.G0
	b0 = dJ - 144
	m.G0 = b0
	dK = *(*int32)(unsafe.Add(a, uint32(w+16)))
	dL = *(*int32)(unsafe.Add(a, uint32(w+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	ae = *(*int32)(unsafe.Add(a, uint32(w+4)))
	b1 = w + 8
	dM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if uint32(ae) <= uint32(ad) {
		aR = ad
		goto m
	}
	af = ad
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dN != 47 {
		aR = af
		goto m
	}
	b2 = af + 1
	if b2 != ae {
		af = b2
		goto az
	}
	aR = ae
m:
	aS = b1
	j = b0
	l = dK
	n = ad
	g = ae
	o = aR
	ag = dL
	ah = dM
	goto C
D:
	b4 = 0
	dP = m.G1
	if dP == 2 {
		goto aA
	}
	I = l
	J = n
	aU = ag
aB:
	dX = m.G1
	if dX == 2 {
		goto aC
	}
	aV = b4
aD:
	d4 = m.G1
	d5 = m.G1
	if d5 != 0 {
		goto aE
	}
	b5 = base.B2i32(I == -2)
aF:
	if d4|b5 == 0 {
		goto aG
	}
aH:
	d7 = m.G1
	b6 = 0
	if base.B2i32(d7 == b6)|base.B2i32(aV == b6) != 0 {
		goto aI
	}
	aW = I
aJ:
	ea = m.G1
	if ea == 0 {
		goto aK
	}
	ai = aW
aL:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aV == 1) != 0 {
		goto aM
	}
	b8 = ai
aN:
	ee = m.G1
	if ee == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eo = m.G1
	if eo == 1 {
		q = aS
		r = aa
		s = ab
		t = ac
		u = o
		v = 0
		goto b
	}
	aZ = aY
	goto E
aA:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(aT)))
	dV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	I = dU
	J = dV
	aU = dW
	goto aB
n:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ca
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = b9
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aU
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	aY = 0
	goto c
aC:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aV = d3
	goto aD
aE:
	b5 = b4
	goto aF
aG:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if d6 != 47 {
		ai = I
		goto aL
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	d8 = Fn12458(m, J, aU)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		b9 = I
		ca = 0
		goto n
	}
	aW = d8
	goto aJ
aK:
	aY = aW
	goto c
aM:
	m.StepsLeft = b - 1
	ec = Fn12426(m, ai, J)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	ed = m.G1
	if ed == b7 {
		b9 = ai
		ca = b7
		goto n
	}
	b8 = ec
	goto aN
aO:
	aY = b8
	goto c
F:
	if aZ != 0 {
		eq = *(*int32)(unsafe.Add(a, _consts[66]))
		K = base.B2i32(eq != 20)
		goto G
	}
	k = 0
	goto a
H:
	cb = er
	goto I
J:
	a0 = 0
	et = m.G1
	if et == 2 {
		goto aP
	}
	L = l
	N = n
	ak = j
	al = a0
aQ:
	eC = m.G1
	if eC == 2 {
		goto aR
	}
	a1 = a0
aS:
	eJ = m.G1
	eK = m.G1
	if eK != 0 {
		goto aT
	}
	cc = base.B2i32(L == -2)
aU:
	if eJ|cc == 0 {
		goto aV
	}
aW:
	eM = m.G1
	cd = 0
	if base.B2i32(eM == cd)|base.B2i32(a1 == cd) != 0 {
		goto aX
	}
	a2 = L
aY:
	eP = m.G1
	if eP == 0 {
		goto aZ
	}
	am = a2
a0:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(a1 == 1) != 0 {
		goto a1
	}
	cf = am
a2:
	eT = m.G1
	if eT == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ci = 1
	e3 = m.G1
	if e3 == ci {
		q = K
		r = aa
		s = ab
		t = ac
		u = o
		v = ci
		goto b
	}
	a4 = a3
	goto K
aP:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aj)))
	ez = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	L = ey
	N = ez
	ak = eA
	al = eB
	goto aQ
o:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ch
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(an))) = cg
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 16
	a3 = 0
	goto d
aR:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	a1 = eI
	goto aS
aT:
	cc = a0
	goto aU
aV:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if eL != 47 {
		am = L
		goto a0
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	eN = Fn12466(m, N, ak, al)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		cg = L
		ch = 0
		goto o
	}
	a2 = eN
	goto aY
aZ:
	a3 = a2
	goto d
a1:
	m.StepsLeft = b - 1
	eR = Fn12429(m, am, N, ak, al)
	a = m.M
	b = m.StepsLeft
	ce = 1
	eS = m.G1
	if eS == ce {
		cg = am
		ch = ce
		goto o
	}
	cf = eR
	goto a2
a3:
	a3 = cf
	goto d
L:
	if a4 == 0 {
		goto a4
	}
a5:
	e6 = 28744564
	*(*int32)(unsafe.Add(a, _consts[66])) = 20
	a5 = e6
	goto i
a6:
	k = 0
	goto a
a4:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if e5&61440 == 16384 {
		goto a6
	}
	goto a5
M:
	cj = -1
	e8 = *(*int32)(unsafe.Add(a, _consts[66]))
	if e8 != 44 {
		k = cj
		goto a
	}
	ck = g
	x = cj
	goto N
P:
	aq = 0
	fa = m.G1
	if fa == 2 {
		goto a7
	}
	a7 = o
	y = ao
	ar = ah
	cl = aq
	cm = aq
	cn = aq
a8:
	fl = m.G1
	if fl == 2 {
		goto a9
	}
	co = aq
ba:
	fs = m.G1
	if fs == 0 {
		goto bb
	}
	a8 = cl
	a9 = cm
	ba = cn
bc:
	fu = m.G1
	if fu == 0 {
		goto bd
	}
	cp = a9
	bb = ba
be:
	p = a7
	cq = a8
	as = cp
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = m.G1
	if fv == 0 {
		goto bg
	}
	bc = cq
bh:
	fx = m.G1
	if fx == 0 {
		goto bi
	}
	bd = bc
bj:
	fz = m.G1
	au = 0
	fA = m.G1
	if base.B2i32(bb&base.B2i32(fz == au) == au)&(base.B2i32(fA == au)|base.B2i32(co == au)) != 0 {
		goto bk
	}
	cs = bd
bl:
	fD = m.G1
	if fD != 0 {
		goto bm
	}
	ct = cs + p
bn:
	be = as
	av = ct
bo:
	fE = m.G1
	if fE == 0 {
		goto bp
	}
bq:
	bf = be
p:
	fG = m.G1
	if fG == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fQ = m.G1
	if fQ == 1 {
		q = ao
		r = ap
		s = x
		t = a6
		u = o
		v = 2
		goto b
	}
	c = cu
	goto Q
a7:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 24
	fe = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(A)))
	fg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(A)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a7 = ff
	y = fk
	ar = fg
	cl = fh
	cm = fi
	cn = fj
	goto a8
bs:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bb
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 24
	cu = 0
	goto q
a9:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	co = fr
	goto ba
bb:
	m.StepsLeft = b - 1
	ft = Fn4500(m, ar)
	a = m.M
	b = m.StepsLeft
	a8 = ft
	a9 = 0
	ba = base.B2i32(uint32(y) <= uint32(a7))
	goto bc
bd:
	if ba != 0 {
		bf = a9
		goto p
	}
	cp = 0
	bb = base.B2i32(uint32(a8) < 3)
	goto be
bg:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bc = base.B2i32(fw != 47)
	goto bh
bi:
	if bc != 0 {
		bd = 1
		goto bj
	}
	at = p + 1
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) <= uint32(at) {
		bf = as
		goto p
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cr = at + 1
	if fy == 47 {
		at = cr
		goto bt
	}
	be = p
	av = cr - 1
	goto bo
bk:
	m.StepsLeft = b - 1
	fB = Fn4547(m, p, y, ar)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		goto bs
	}
	cs = fB
	goto bl
bm:
	ct = p
	goto bn
bp:
	fF = base.B2i32(uint32(av) < uint32(y))
	if uint32(av) < uint32(y) {
		p = av
		cq = fF
		as = be
		goto bf
	}
	goto bq
br:
	cu = bf
	goto q
R:
	if c == 0 {
		k = x
		goto a
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fT)
	C = fS
	goto S
T:
	cv = 0
	fV = m.G1
	if fV == 2 {
		goto bu
	}
	O = l
	P = n
	bh = 511
bv:
	f3 = m.G1
	if f3 == 2 {
		goto bw
	}
	bi = cv
bx:
	ga = m.G1
	gb = m.G1
	if gb != 0 {
		goto by
	}
	cw = base.B2i32(O == -2)
bz:
	if ga|cw == 0 {
		goto bA
	}
bB:
	gd = m.G1
	cx = 0
	if base.B2i32(gd == cx)|base.B2i32(bi == cx) != 0 {
		goto bC
	}
	bj = O
bD:
	gg = m.G1
	if gg == 0 {
		goto bE
	}
	aw = bj
bF:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bi == 1) != 0 {
		goto bG
	}
	cz = aw
bH:
	gk = m.G1
	if gk == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gv = m.G1
	if gv == 1 {
		q = c
		r = ap
		s = x
		t = C
		u = o
		v = 3
		goto b
	}
	bm = bl
	goto U
bu:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 12
	fZ = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	f1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	O = f0
	P = f1
	bh = f2
	goto bv
r:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = cB
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cA
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bh
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	bl = 0
	goto e
bw:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bi = f9
	goto bx
by:
	cw = cv
	goto bz
bA:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if gc != 47 {
		aw = O
		goto bF
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	ge = Fn12458(m, P, bh)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cA = O
		cB = 0
		goto r
	}
	bj = ge
	goto bD
bE:
	bl = bj
	goto e
bG:
	m.StepsLeft = b - 1
	gi = Fn12426(m, aw, P)
	a = m.M
	b = m.StepsLeft
	cy = 1
	gj = m.G1
	if gj == cy {
		cA = aw
		cB = cy
		goto r
	}
	cz = gi
	goto bH
bI:
	bl = cz
	goto e
V:
	ax = bm
	goto W
X:
	if ax != 0 {
		bt = ax
		goto j
	}
	gy = *(*int32)(unsafe.Add(a, _consts[66]))
	Q = base.B2i32(gy != 20)
	goto Y
Z:
	cC = gz
	goto aa
ab:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(i == 4) != 0 {
		goto bJ
	}
	br = Q
bK:
	hc = m.G1
	if hc == 0 {
		goto bL
	}
	cK = br
bM:
	bs = cK
	goto ac
bJ:
	bn = 0
	gB = m.G1
	if gB == 2 {
		goto bN
	}
	R = l
	S = n
	az = j
	aA = bn
bO:
	gK = m.G1
	if gK == 2 {
		goto bP
	}
	bo = bn
bQ:
	gR = m.G1
	gS = m.G1
	if gS != 0 {
		goto bR
	}
	cD = base.B2i32(R == -2)
bS:
	if gR|cD == 0 {
		goto bT
	}
bU:
	gU = m.G1
	cE = 0
	if base.B2i32(gU == cE)|base.B2i32(bo == cE) != 0 {
		goto bV
	}
	bp = R
bW:
	gX = m.G1
	if gX == 0 {
		goto bX
	}
	aB = bp
bY:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(bo == 1) != 0 {
		goto bZ
	}
	cG = aB
b0:
	g1 = m.G1
	if g1 == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	hb = m.G1
	if hb == 1 {
		q = c
		r = Q
		s = x
		t = C
		u = o
		v = 4
		goto b
	}
	br = bq
	goto bK
bN:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(ay)))
	gH = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	R = gG
	S = gH
	az = gI
	aA = gJ
	goto bO
s:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = cI
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cH
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aA
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 16
	bq = 0
	goto f
bP:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	bo = gQ
	goto bQ
bR:
	cD = bn
	goto bS
bT:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if gT != 47 {
		aB = R
		goto bY
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	gV = Fn12466(m, S, az, aA)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		cH = R
		cI = 0
		goto s
	}
	bp = gV
	goto bW
bX:
	bq = bp
	goto f
bZ:
	m.StepsLeft = b - 1
	gZ = Fn12429(m, aB, S, az, aA)
	a = m.M
	b = m.StepsLeft
	cF = 1
	g0 = m.G1
	if g0 == cF {
		cH = aB
		cI = cF
		goto s
	}
	cG = gZ
	goto b0
b1:
	bq = cG
	goto f
bL:
	if br == 0 {
		goto b2
	}
b3:
	he = 28744564
	*(*int32)(unsafe.Add(a, _consts[66])) = 20
	cK = he
	goto bM
b2:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	hd = base.B2i32(cJ&61440 == 16384)
	if cJ&61440 == 16384 {
		bt = hd
		goto j
	}
	goto b3
ad:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	cL = *(*int32)(unsafe.Add(a, _consts[66]))
	hg = base.B2i32(cL == 44)
	if cL == 44 {
		ao = c
		ap = bs
		a6 = hg
		goto O
	}
	k = x
	goto a
ae:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	cM = 0
	hi = base.B2i32(uint32(g) <= uint32(c))
	if uint32(g) <= uint32(c) {
		k = cM
		goto a
	}
	cN = cM
	cO = hi
	goto af
ag:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cP = base.B2i32(hk != 47)
	if cP == 0 {
		goto b4
	}
	cR = D
	cS = cP
b5:
	aE = cR
	by = cS
	goto ah
b4:
	aD = D + 1
	cQ = base.B2i32(uint32(aD) < uint32(g))
	if uint32(aD) < uint32(g) {
		D = aD
		bv = cQ
		goto k
	}
	cR = aD
	cS = cQ
	goto b5
ai:
	bz = 0
	hm = m.G1
	if hm == 2 {
		goto b6
	}
	aF = aE
	E = g
	aG = ah
	cT = bz
	cU = bz
b7:
	hw = m.G1
	if hw == 2 {
		goto b8
	}
	cV = bz
b9:
	hD = m.G1
	if hD == 0 {
		goto ca
	}
	bA = cT
	bB = cU
cb:
	hF = m.G1
	if hF == 0 {
		goto cc
	}
	bC = bB
cd:
	z = aF
	cW = bA
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = m.G1
	if hG == 0 {
		goto cf
	}
	bD = cW
cg:
	hI = m.G1
	aH = 0
	hJ = m.G1
	if base.B2i32(bC&base.B2i32(hI == aH) == aH)&(base.B2i32(hJ == aH)|base.B2i32(cV == aH)) != 0 {
		goto ch
	}
	cX = bD
ci:
	hM = m.G1
	if hM == 0 {
		goto cj
	}
	cY = z
ck:
	bE = cY
t:
	hO = m.G1
	if hO == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hY = m.G1
	if hY == 1 {
		q = aE
		r = bu
		s = by
		t = bw
		u = bx
		v = 5
		goto b
	}
	h = cZ
	goto aj
b6:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 20
	hq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(T)))
	hs = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(T)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aF = hr
	E = hv
	aG = hs
	cT = ht
	cU = hu
	goto b7
cm:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bC
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 20
	cZ = 0
	goto u
b8:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	cV = hC
	goto b9
ca:
	m.StepsLeft = b - 1
	hE = Fn4500(m, aG)
	a = m.M
	b = m.StepsLeft
	bA = hE
	bB = base.B2i32(uint32(E) <= uint32(aF))
	goto cb
cc:
	if bB != 0 {
		bE = aF
		goto t
	}
	bC = base.B2i32(uint32(bA) < 3)
	goto cd
cf:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if hH == 47 {
		bE = z
		goto t
	}
	bD = 1
	goto cg
ch:
	m.StepsLeft = b - 1
	hK = Fn4547(m, z, E, aG)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto cm
	}
	cX = hK
	goto ci
cj:
	aI = z + cX
	hN = base.B2i32(uint32(aI) < uint32(E))
	if uint32(aI) < uint32(E) {
		z = aI
		cW = hN
		goto ce
	}
	cY = aI
	goto ck
cl:
	cZ = bE
	goto u
ak:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c0)
	h1 = base.B2i32(uint32(h) < uint32(g))
	if uint32(h) < uint32(g) {
		goto cn
	}
	c1 = ag
co:
	aJ = c1
	aK = c0
	F = h0
	V = h1
	goto al
cn:
	c1 = 511
	goto co
am:
	c2 = 0
	h3 = m.G1
	if h3 == 2 {
		goto cp
	}
	W = l
	X = n
	bG = aJ
cq:
	ib = m.G1
	if ib == 2 {
		goto cr
	}
	bH = c2
cs:
	ij = m.G1
	ik = m.G1
	if ik != 0 {
		goto ct
	}
	c3 = base.B2i32(W == -2)
cu:
	if ij|c3 == 0 {
		goto cv
	}
cw:
	im = m.G1
	c4 = 0
	if base.B2i32(im == c4)|base.B2i32(bH == c4) != 0 {
		goto cx
	}
	bI = W
cy:
	ip = m.G1
	if ip == 0 {
		goto cz
	}
	aL = bI
cA:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(bH == 1) != 0 {
		goto cB
	}
	c6 = aL
cC:
	it = m.G1
	if it == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iD = m.G1
	if iD == 1 {
		q = h
		r = aJ
		s = aK
		t = F
		u = V
		v = 6
		goto b
	}
	bL = bK
	goto an
cp:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 12
	h7 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	h9 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	W = h8
	X = h9
	bG = ia
	goto cq
v:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = c8
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c7
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bG
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 12
	bK = 0
	goto g
cr:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	bH = ii
	goto cs
ct:
	c3 = c2
	goto cu
cv:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if il != 47 {
		aL = W
		goto cA
	}
	goto cw
cx:
	m.StepsLeft = b - 1
	in = Fn12458(m, X, bG)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		c7 = W
		c8 = 0
		goto v
	}
	bI = in
	goto cy
cz:
	bK = bI
	goto g
cB:
	m.StepsLeft = b - 1
	ir = Fn12426(m, aL, X)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	is = m.G1
	if is == c5 {
		c7 = aL
		c8 = c5
		goto v
	}
	c6 = ir
	goto cC
cD:
	bK = c6
	goto g
ao:
	G = bL
	goto ap
aq:
	if G != 0 {
		bS = G
		H = aK
		goto l
	}
	iG = *(*int32)(unsafe.Add(a, _consts[66]))
	c9 = base.B2i32(iG == 20)
	if c9 != 0 {
		bM = c9
		goto ar
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	k = -1
	goto a
as:
	bN = 0
	iI = m.G1
	if iI == 2 {
		goto cE
	}
	Y = l
	Z = n
	aN = j
	aO = bN
cF:
	iR = m.G1
	if iR == 2 {
		goto cG
	}
	bO = bN
cH:
	iY = m.G1
	iZ = m.G1
	if iZ != 0 {
		goto cI
	}
	da = base.B2i32(Y == -2)
cJ:
	if iY|da == 0 {
		goto cK
	}
cL:
	i1 = m.G1
	db = 0
	if base.B2i32(i1 == db)|base.B2i32(bO == db) != 0 {
		goto cM
	}
	bP = Y
cN:
	i4 = m.G1
	if i4 == 0 {
		goto cO
	}
	aP = bP
cP:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(bO == 1) != 0 {
		goto cQ
	}
	dd = aP
cR:
	i8 = m.G1
	if i8 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ji = m.G1
	if ji == 1 {
		q = h
		r = G
		s = bM
		t = F
		u = V
		v = 7
		goto b
	}
	bR = bQ
	goto at
cE:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(aM)))
	iO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Y = iN
	Z = iO
	aN = iP
	aO = iQ
	goto cF
w:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = df
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = de
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aO
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 16
	bQ = 0
	goto h
cG:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	bO = iX
	goto cH
cI:
	da = bN
	goto cJ
cK:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if i0 != 47 {
		aP = Y
		goto cP
	}
	goto cL
cM:
	m.StepsLeft = b - 1
	i2 = Fn12466(m, Z, aN, aO)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		de = Y
		df = 0
		goto w
	}
	bP = i2
	goto cN
cO:
	bQ = bP
	goto h
cQ:
	m.StepsLeft = b - 1
	i6 = Fn12429(m, aP, Z, aN, aO)
	a = m.M
	b = m.StepsLeft
	dc = 1
	i7 = m.G1
	if i7 == dc {
		de = aP
		df = dc
		goto w
	}
	dd = i6
	goto cR
cS:
	bQ = dd
	goto h
au:
	if bR == 0 {
		goto cT
	}
	di = G
cU:
	*(*int32)(unsafe.Add(a, _consts[66])) = 20
	dj = di
	dk = -1
	goto av
cT:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dh = base.B2i32(dg&61440 == 16384)
	if dg&61440 == 16384 {
		bS = dh
		H = 0
		goto l
	}
	di = dh
	goto cU
aw:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	if H != 0 {
		k = H
		goto a
	}
	if V != 0 {
		D = h
		bu = bS
		bv = H
		bw = F
		bx = V
		goto k
	}
	goto ax
ay:
	m.G0 = j + 144
	m.StepsLeft = b
	return k
}
func Fn5840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	at = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	Fn9932(m, r, 2814, 2815, c)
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
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	Fn9931(m, B, 2816, c)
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
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	br = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
func Fn5885(m *base.Module, l0 int32) int32 {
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
	c4 = Fn5887(m, o, c, d, ag)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[54]))
	aD = c7
	a9 = bZ
	goto D
E:
	m.StepsLeft = b - 1
	Fn4979(m, aD, 25231396, 0)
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
	bk = 2845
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
	dy = Fn9342(m, aO, bk, cf, bl, cg)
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
	dO = *(*int32)(unsafe.Add(a, _consts[54]))
	aQ = dO
	goto W
X:
	m.StepsLeft = b - 1
	Fn4979(m, aQ, 25231396, 0)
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
	dT = *(*int32)(unsafe.Add(a, _consts[54]))
	by = dT
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4979(m, by, 25231356, ac)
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
func Fn5994(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bt, bu, bv, bw, bx, H, by, bz, bA, bB, d, aA, r, aB, bC int32
	var bD, bE, bF, bG, bH, bI, e, bJ, bK, aC, s, c, bL, I, J, K int32
	var bM, aD, bN, aE, bO, bP, bQ, aF, k, bR, L, bS, N, bT, ao, aG int32
	var O, t, aH, bU, aI, aJ, aK, bV, bW, bX, ap, aL, aM, aN, aO, bY int32
	var bZ, u, v, aq, b0, aP, b1, b2, b3, b4, b5, aQ, b6, b7, P, aR int32
	var b8, b9, ca, cb, cc, cd, ce, aS, cf, cg, Q, R, ch, aT, ci, cj int32
	var aU, ck, cl, cm, cn, co, cp, cq, aV, cr, cs, ct, aW, aX, cu, ar int32
	var cv, o, as, at, cw, cx, cy, aY, S, T, cz, U, w, cA, cB, cC int32
	var aZ, cD, cE, cF, x, y, cG, a0, cH, cI, cJ, cK, cL, a1, cM, cN int32
	var V, a2, cO, cP, cQ, cR, cS, cT, cU, a3, cV, cW, W, X, cX, a4 int32
	var cY, cZ, a5, c0, c1, c2, c3, c4, c5, c6, a6, c7, c8, c9, a7, da int32
	var au, db, z, a8, a9, dc, av, ba, A, Y, q, dd, Z, de, aa, B int32
	var df, dg, dh, ab, di, dj, dk, C, D, dl, bb, dm, dn, do, dp, dq int32
	var bc, dr, ds, ac, bd, dt, du, dv, dw, dx, dy, dz, be, dA, dB, ad int32
	var ae, dC, bf, dD, dE, bg, dF, dG, dH, dI, dJ, dK, dL, bh, dM, dN int32
	var dO, bi, dP, aw, dQ, p, ax, ay, dR, dS, dT, az, af, E, dU, dV int32
	var dW, bj, dX, dY, dZ, ag, ah, d0, bk, d1, d2, d3, d4, d5, bl, d6 int32
	var d7, ai, bm, d8, d9, ea, eb, ec, ed, ee, bn, ef, eg, aj, ak, eh int32
	var bo, ei, ej, bp, ek, el, em, en, eo, ep, eq, bq, er, es, et, br int32
	var eu, bs, l, n, f, ev, F, al, am, ew, ex, ey, g, h, i, j int32
	var ez, eA, eB, eC, eD, eE, an, eF, eG, eH int32
	G = 0
	bt = m.G1
	if bt == 2 {
		goto i
	}
	d = l0
	aA = G
	r = G
	aB = G
j:
	bC = m.G1
	if bC == 2 {
		goto k
	}
	e = G
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	s = aA
	c = aB
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	J = s
	K = r
p:
	bM = m.G1
	if K != 0 {
		goto q
	}
	aD = 1
r:
	if aD != 0 {
		goto s
	}
	k = J
t:
	bR = m.G1
	if bR != 0 {
		goto u
	}
	L = k & 32768
v:
	bS = m.G1
	if bS == 0 {
		goto w
	}
	N = L
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	u = d
	v = k
	aq = N
z:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	ar = aq
B:
	cv = m.G1
	if cv == 0 {
		l = u
		n = v
		f = ar
		goto b
	}
	o = u
	as = v
	at = ar
C:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	S = as
	T = at
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	U = S
	w = T
I:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	aZ = o
K:
	cD = m.G1
	if cD == 0 {
		goto L
	}
	x = aZ
	y = U
M:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	au = w
O:
	db = m.G1
	if db == 0 {
		l = x
		n = y
		f = au
		goto b
	}
	z = x
	a8 = y
	a9 = au
P:
	dc = m.G1
	if dc == 0 {
		goto Q
	}
	A = z
	Y = a8
	q = a9
d:
	dd = m.G1
	if dd == 0 {
		goto R
	}
	Z = Y
S:
	de = m.G1
	if de == 0 {
		goto T
	}
	aa = A
	B = Z
U:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	ab = aa
W:
	di = m.G1
	if di == 0 {
		goto X
	}
	C = ab
	D = B
Y:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	aw = q
aa:
	dQ = m.G1
	if dQ == 0 {
		l = C
		n = D
		f = aw
		goto b
	}
	p = C
	ax = D
	ay = aw
ab:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	dT = m.G1
	if dT == 0 {
		goto ae
	}
	af = ax
	E = ay
af:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
	bj = p
ah:
	dX = m.G1
	if dX == 0 {
		goto ai
	}
	ag = bj
	ah = af
aj:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
	bs = E
al:
	l = ag
	n = ah
	f = bs
b:
	ev = m.G1
	if ev == 0 {
		goto am
	}
	F = l
	al = n
	am = f
c:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 10) != 0 {
		goto an
	}
ao:
	ey = m.G1
	if ey == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	bz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d = by
	aA = bB
	r = bA
	aB = bz
	goto j
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = j
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(an))) = g
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = i
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 16
	m.StepsLeft = b
	return 0
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	e = bI
	goto l
m:
	bK = m.G0
	aC = bK - 16
	m.G0 = aC
	s = base.B2i32(d == 0)
	c = aC
	goto n
o:
	if s != 0 {
		F = d
		al = s
		am = r
		goto c
	}
	if d&3 != 0 {
		F = d
		al = s
		am = r
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I&2048 != 0 {
		F = d
		al = I
		am = r
		goto c
	}
	J = I
	K = base.B2i32(I&16415 != 16389)
	goto p
q:
	aD = bM
	goto r
s:
	bN = m.G1
	aE = 0
	if base.B2i32(bN == aE)|base.B2i32(e == aE) != 0 {
		goto aq
	}
ar:
	bP = m.G1
	if bP != 0 {
		goto as
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = bQ
at:
	k = aF
	goto t
aq:
	m.StepsLeft = b - 1
	Fn9456(m, d)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = d
		h = J
		i = K
		j = 0
		goto a
	}
	goto ar
as:
	aF = J
	goto at
u:
	L = K
	goto v
w:
	if L != 0 {
		A = d
		Y = k
		q = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 10
	N = base.B2i32(33554431 < uint32(k))
	goto x
y:
	if N != 0 {
		o = d
		as = k
		at = N
		goto C
	}
	ao = 2
	if k&983040 == 0 {
		l = d
		n = k
		f = ao
		goto b
	}
	aG = int32(uint32(k)>>20) & 15
	if aG == 0 {
		l = d
		n = k
		f = ao
		goto b
	}
	O = d + 16
	t = d + 20
	aH = aG
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bU != 0 {
		goto av
	}
	aI = 1
	aJ = O + aI
	aK = aH - aI
	if aK != 0 {
		O = aJ
		t = t + 8
		aH = aK
		goto au
	}
	l = d
	n = aJ
	f = ao
	goto b
av:
	bV = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	*(*int32)(unsafe.Add(a, uint32(t))) = 10
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bX)
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = 16
	aM = int32(uint32(ap)>>(uint(aL)%32))&15 - 1
	aN = aM<<(uint(aL)%32) | ap&-983041
	if aM != 0 {
		goto aw
	}
	aO = ap & -16711681
ax:
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	u = bZ
	v = bY
	aq = aN
	goto z
aw:
	aO = aN
	goto ax
A:
	aP = 0
	b1 = m.G1
	if b1 == 2 {
		goto ay
	}
	P = v
	aR = aP
az:
	b8 = m.G1
	if b8 == 2 {
		goto aA
	}
	aS = aP
aB:
	cf = m.G1
	if cf == 0 {
		goto aC
	}
	R = aR
aD:
	ch = m.G1
	aT = 0
	if base.B2i32(ch == aT)|base.B2i32(aS == aT) != 0 {
		goto aE
	}
	aU = P
aF:
	ck = m.G1
	if ck == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = 1
	cu = m.G1
	if cu == aX {
		g = u
		h = v
		i = aq
		j = aX
		goto a
	}
	ar = aW
	goto B
ay:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	P = b6
	aR = b7
	goto az
aH:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = P
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = R
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aW = 0
	goto e
aA:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aS = ce
	goto aB
aC:
	cg = m.G0
	Q = cg - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	R = Q
	goto aD
aE:
	m.StepsLeft = b - 1
	ci = Fn3909(m, 2, R)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aH
	}
	aU = ci
	goto aF
aG:
	m.G0 = R + 16
	aW = aU
	goto e
D:
	m.StepsLeft = b - 1
	Fn5884(m, o, 2981, c)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		g = o
		h = as
		i = at
		j = 2
		goto a
	}
	goto E
F:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	S = aY
	T = base.B2i32(aY == 10)
	goto G
H:
	if T != 0 {
		z = o
		a8 = S
		a9 = T
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	U = c + 12
	w = c + 8
	goto I
J:
	m.StepsLeft = b - 1
	cB = Fn5921(m, o, U, w)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		g = o
		h = U
		i = w
		j = 3
		goto a
	}
	aZ = cB
	goto K
L:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	x = cF
	y = cE
	goto M
N:
	a0 = 0
	cH = m.G1
	if cH == 2 {
		goto aI
	}
	V = y
	a2 = a0
aJ:
	cO = m.G1
	if cO == 2 {
		goto aK
	}
	a3 = a0
aL:
	cV = m.G1
	if cV == 0 {
		goto aM
	}
	X = a2
aN:
	cX = m.G1
	a4 = 0
	if base.B2i32(cX == a4)|base.B2i32(a3 == a4) != 0 {
		goto aO
	}
	a5 = V
aP:
	c0 = m.G1
	if c0 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	da = m.G1
	if da == 1 {
		g = x
		h = y
		i = w
		j = 4
		goto a
	}
	au = a7
	goto O
aI:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(a1)))
	cN = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	V = cM
	a2 = cN
	goto aJ
aR:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = V
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = X
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	a7 = 0
	goto f
aK:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a3 = cU
	goto aL
aM:
	cW = m.G0
	W = cW - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = x
	X = W
	goto aN
aO:
	m.StepsLeft = b - 1
	cY = Fn3909(m, 2, X)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aR
	}
	a5 = cY
	goto aP
aQ:
	m.G0 = X + 16
	a7 = a5
	goto f
Q:
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = av & 32768
	if ba != 0 {
		A = z
		Y = av
		q = ba
		goto d
	}
	l = z
	n = av
	f = 2
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = 10
	Z = base.B2i32(33554431 < uint32(Y))
	goto S
T:
	if Z != 0 {
		p = A
		ax = Z
		ay = q
		goto ab
	}
	aa = A + 16
	B = c + 4
	goto U
V:
	m.StepsLeft = b - 1
	dg = Fn9338(m, aa, c, B)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		g = aa
		h = B
		i = q
		j = 5
		goto a
	}
	ab = dg
	goto W
X:
	if ab != 0 {
		dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
		dk = *(*int32)(unsafe.Add(a, uint32(c)))
		C = dk
		D = dj
		goto Y
	}
	l = ab
	n = B
	f = 2
	goto b
Z:
	bb = 0
	dm = m.G1
	if dm == 2 {
		goto aS
	}
	ac = D
	bd = bb
aT:
	dt = m.G1
	if dt == 2 {
		goto aU
	}
	be = bb
aV:
	dA = m.G1
	if dA == 0 {
		goto aW
	}
	ae = bd
aX:
	dC = m.G1
	bf = 0
	if base.B2i32(dC == bf)|base.B2i32(be == bf) != 0 {
		goto aY
	}
	bg = ac
aZ:
	dF = m.G1
	if dF == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dP = m.G1
	if dP == 1 {
		g = C
		h = D
		i = q
		j = 6
		goto a
	}
	aw = bi
	goto aa
aS:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bc)))
	ds = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ac = dr
	bd = ds
	goto aT
a1:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ac
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ae
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	bi = 0
	goto g
aU:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	be = dz
	goto aV
aW:
	dB = m.G0
	ad = dB - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = C
	ae = ad
	goto aX
aY:
	m.StepsLeft = b - 1
	dD = Fn3909(m, 2, ae)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a1
	}
	bg = dD
	goto aZ
a0:
	m.G0 = ae + 16
	bi = bg
	goto g
ac:
	m.StepsLeft = b - 1
	Fn5884(m, p, 2981, c)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		g = p
		h = ax
		i = ay
		j = 7
		goto a
	}
	goto ad
ae:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 10 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
		af = c + 12
		E = c + 8
		goto af
	}
	l = p
	n = az
	f = 2
	goto b
ag:
	m.StepsLeft = b - 1
	dV = Fn5921(m, p, af, E)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		g = p
		h = af
		i = E
		j = 8
		goto a
	}
	bj = dV
	goto ah
ai:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = dZ
	ah = dY
	goto aj
ak:
	bk = 0
	d1 = m.G1
	if d1 == 2 {
		goto a2
	}
	ai = ah
	bm = bk
a3:
	d8 = m.G1
	if d8 == 2 {
		goto a4
	}
	bn = bk
a5:
	ef = m.G1
	if ef == 0 {
		goto a6
	}
	ak = bm
a7:
	eh = m.G1
	bo = 0
	if base.B2i32(eh == bo)|base.B2i32(bn == bo) != 0 {
		goto a8
	}
	bp = ai
a9:
	ek = m.G1
	if ek == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eu = m.G1
	if eu == 1 {
		g = ag
		h = ah
		i = E
		j = 9
		goto a
	}
	bs = br
	goto al
a2:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ai = d6
	bm = d7
	goto a3
bb:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ai
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = ak
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	br = 0
	goto h
a4:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bn = ee
	goto a5
a6:
	eg = m.G0
	aj = eg - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	ak = aj
	goto a7
a8:
	m.StepsLeft = b - 1
	ei = Fn3909(m, 2, ak)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto bb
	}
	bp = ei
	goto a9
ba:
	m.G0 = ak + 16
	br = bp
	goto h
am:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
an:
	m.StepsLeft = b - 1
	Fn5120(m, F)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = F
		h = al
		i = am
		j = 10
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cH = Fn7561(m, B, 5, 25250284, 3377)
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
	db = Fn7914(m)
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
	de = Fn5552(m, 0, 16, 27861244)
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
	if aL == 27861244 {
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
	Fn5019(m, ai, 27861244)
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
	dV = Fn7915(m, dU, aI, aJ)
	a = m.M
	b = m.StepsLeft
	bx = x
	goto k
a7:
	bs = br
	goto a8
a3:
	m.StepsLeft = b - 1
	Fn5020(m, x, 25217089)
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
	ec = Fn9040(m, al, j, k, w)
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
	ef = Fn6137(m, am)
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
	ej = Fn6138(m, an, 2, c, z)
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
	bC = base.B2i32(P == 27749100)
	if P == 27749100 {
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
	Fn5019(m, A, 27749100)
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
	if ar == 27749100 {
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
	Fn5019(m, R, 27749100)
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
	Fn5020(m, I, 25274883)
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
	Fn5020(m, aa, 25274883)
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
func Fn6313(m *base.Module, l0 int32, l1 int32) int32 {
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
	cW = Fn7561(m, r, 5, 25250284, 3377)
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
	bv = Fn11031(m)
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
	dC = Fn5552(m, bB, 96, 27855212)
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
	Fn8144(m, C, aB, aC, s)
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
	dL = *(*int32)(unsafe.Add(a, _consts[57]))
	aG = dL
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4979(m, aG, 25285985, 0)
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
	d1 = Fn6266(m, aa, 25220931, bH, 0)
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
	em = *(*int32)(unsafe.Add(a, _consts[56]))
	aN = em
	goto bq
br:
	bM = 0
	m.StepsLeft = b - 1
	eo = Fn9443(m, aN, ac, aM, bM)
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
	Fn9456(m, d)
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
	eI = Fn6445(m, p)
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
	eL = Fn6230(m, p, ag, 2)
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
	eO = Fn6247(m, d)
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
	bT = Fn11031(m)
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
	fi = Fn8128(m, al, an)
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
	fn = Fn5024(m, I, 27855148)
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
	b2 = Fn11031(m)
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
	ft = Fn5242(m)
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
	Fn6242(m, p)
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
	fN = *(*int32)(unsafe.Add(a, _consts[68]))
	at = fN
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4979(m, at, 25266430, 0)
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
	Fn5120(m, z)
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
	fV = *(*int32)(unsafe.Add(a, _consts[63]))
	au = fV
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4979(m, au, 25238017, 0)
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
	cg = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cg
	bf = cg
	bg = be
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn10083(m, bf)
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
	gv = *(*int32)(unsafe.Add(a, _consts[63]))
	bh = gv
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4979(m, bh, 27749648, 0)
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
func Fn6322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bd = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bd
	cE = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	m.StepsLeft = b - 1
	cF = Fn10718(m, cE)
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
	cZ = Fn5896(m, H, ah)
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
	c5 = Fn5896(m, R, aC)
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
	ak = *(*int32)(unsafe.Add(a, _consts[69]))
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
	dF = Fn7564(m, v, 5, 25250284, 3377)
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
	ec = Fn10738(m, am, aI, aJ)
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
	Fn5150(m, aL)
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
	eN = Fn7561(m, B, 5, 25250284, 3377)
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
	e5 = Fn7346(m, g)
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
	Fn6448(m, r, K, e, h, E)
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
	ff = *(*int32)(unsafe.Add(a, _consts[70]))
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
	fi = Fn9884(m, 25222534, 5)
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
	*(*int32)(unsafe.Add(a, _consts[70])) = aZ
	goto bw
aj:
	av = b0
	goto ak
al:
	m.StepsLeft = b - 1
	fn = Fn4395(m, h, 28502128, 0, -2, av)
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
	Fn6449(m, ad, z)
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
	a3 = 3219
	a4 = c
	a5 = 3218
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
	b9 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = b9
	a7 = b9
	a8 = a6
	goto bC
bD:
	m.StepsLeft = b - 1
	fP = Fn5193(m, a7, a3, a4, a5, aw)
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
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn6720(m, l, i, z, aH, d)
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
	bB = *(*int32)(unsafe.Add(a, _consts[71]))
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
	bE = Fn9884(m, 25348230, 2)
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
	*(*int32)(unsafe.Add(a, _consts[71])) = ae
	goto ah
u:
	aK = 0
	aL = base.B2i32(G&1 == aK)
	if aL == aK {
		goto ai
	}
	m.StepsLeft = b - 1
	bI = Fn9892(m, G)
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
	bK = Fn6675(m, l, e, g, 39, aO, E)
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
	bO = Fn6739(m, l, e, g, 140, aR, aS, aT, aS)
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
	bT = Fn6672(m, l, e, g, 9, aV, aV)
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
	Fn6720(m, l, al, z, A, d)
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
func Fn7539(m *base.Module, l0 int32, l1 int32) int32 {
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
	cV = *(*int32)(unsafe.Add(a, _consts[72]))
	ab = cV
	ac = bl
	goto aN
aO:
	if ab == 0 {
		goto aU
	}
	cX = *(*int32)(unsafe.Add(a, _consts[73]))
	if cX == 0 {
		aO = ab
		goto i
	}
	m.StepsLeft = b - 1
	bm = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bm
	ad = bm
	goto aP
aU:
	aO = 28489568
	goto i
aQ:
	m.StepsLeft = b - 1
	cZ = Fn11085(m, ad)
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
	dk = Fn9322(m, P, Q, ag)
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
	dK = *(*int32)(unsafe.Add(a, _consts[72]))
	an = dK
	ao = bG
	goto a0
a1:
	if an == 0 {
		goto a7
	}
	dM = *(*int32)(unsafe.Add(a, _consts[73]))
	if dM == 0 {
		aU = an
		goto l
	}
	m.StepsLeft = b - 1
	bH = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bH
	ap = bH
	goto a2
a7:
	aU = 28489568
	goto l
a3:
	m.StepsLeft = b - 1
	dO = Fn11085(m, ap)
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
	d9 = Fn9322(m, S, R, as)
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
	ez = *(*int32)(unsafe.Add(a, _consts[72]))
	ax = ez
	ay = bZ
	goto bg
bh:
	if ax == 0 {
		goto bn
	}
	eB = *(*int32)(unsafe.Add(a, _consts[73]))
	if eB == 0 {
		aZ = ax
		goto o
	}
	m.StepsLeft = b - 1
	b0 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = b0
	az = b0
	goto bi
bn:
	aZ = 28489568
	goto o
bj:
	m.StepsLeft = b - 1
	eD = Fn11085(m, az)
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
	eY = Fn9322(m, V, W, aC)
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
func Fn8089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bi = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bi
	cC = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	m.StepsLeft = b - 1
	cD = Fn10719(m, cC)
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
	cF = *(*int32)(unsafe.Add(a, _consts[74]))
	ac = cF
	goto s
t:
	bk = 0
	m.StepsLeft = b - 1
	cH = Fn7992(m, ac, bk)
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
	L = *(*int32)(unsafe.Add(a, _consts[53]))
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
	if af == 27854944 {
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
	Fn5019(m, ae, 27854944)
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
		N = 28505444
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
	br = 28506972
aq:
	N = br
	goto b
ao:
	N = 28505440
	goto b
an:
	N = 28505436
	goto b
ap:
	br = 28505372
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
	dc = Fn10763(m, aG, aj, bw)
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
	bC = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bC
	dv = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	dw = Fn10718(m, dv)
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
	dS = Fn10796(m, ao, aK, aL, aM, aN, aO, aP)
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
	Fn8101(m, ap, c, aq, P, I, o, 0)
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
	bI = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bI
	eb = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	m.StepsLeft = b - 1
	bJ = Fn10718(m, eb)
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
	ez = Fn10796(m, av, aS, aT, aU, aV, aW, aX)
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
	e4 = Fn10738(m, ax, a8, a9)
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
	Fn5150(m, bb)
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
	Fn5020(m, J, 25281876)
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
	bd = 25345509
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
	Fn5007(m, bd, ay)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bh
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5010(m)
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
func Fn8407(m *base.Module, l0 int32, l1 int32) {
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
	aI = *(*int32)(unsafe.Add(a, _consts[53]))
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
	b4 = Fn9322(m, K, A, L)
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
	cd = Fn9322(m, P, D, E)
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
	Fn8425(m, d, S)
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
	ax = *(*int32)(unsafe.Add(a, _consts[53]))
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
	a2 = *(*int32)(unsafe.Add(a, _consts[53]))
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
	aA = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn8425(m, aB, aC)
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
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bN = *(*int32)(unsafe.Add(a, _consts[75]))
	s = base.B2i32(bN != c)
	q = aX
	goto n
o:
	if s != 0 {
		K = av
		A = Z
		goto t
	}
	aa = 27856420
	goto p
q:
	m.StepsLeft = b - 1
	bQ = Fn8440(m)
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
	if ax == 27856356 {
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
	N = base.B2i32(L != 27856456)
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
	cl = Fn8442(m, t, 16, x)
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
	cq = Fn4143(m, t, af, 4, 0, 66)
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
	Fn12595(m, t, 16)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	m.StepsLeft = b - 1
	cu = Fn8443(m, 27856420, x, ag)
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
	Fn5546(m, ad, C)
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
	Fn9456(m, c)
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
	cR = Fn8478(m, h, f)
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
	cY = Fn7566(m, ak)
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
	c1 = Fn8443(m, R, f, al)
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
	Fn5546(m, c, am)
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
	da = *(*int32)(unsafe.Add(a, _consts[57]))
	ao = q + 32
	ap = da
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4979(m, ap, 25205415, ao)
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
	df = *(*int32)(unsafe.Add(a, _consts[76]))
	as = df
	aH = bl
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4979(m, as, 25294465, q)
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
	dA = Fn10738(m, au, aO, aP)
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
	Fn5150(m, aR)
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
	Fn5120(m, D)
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
	dW = *(*int32)(unsafe.Add(a, _consts[76]))
	aT = q + br
	aU = dW
	goto as
at:
	m.StepsLeft = b - 1
	Fn4979(m, aU, 25207202, aT)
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
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ca = Fn8495(m, h, ae, f, d, g)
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
	cg = Fn7346(m, h)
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
	cG = Fn9529(m, ai, aF, aj)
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
	Fn9509(m, ak, ai)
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
	cZ = Fn7346(m, ab)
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
	dq = Fn9529(m, aq, aT, ar)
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
	Fn9509(m, as, aq)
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
	dG = Fn3927(m, l, o)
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
	dN = Fn8784(m, at, av, aw, au)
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
	dR = *(*int32)(unsafe.Add(a, _consts[76]))
	ax = dR
	goto V
W:
	m.StepsLeft = b - 1
	Fn4979(m, ax, 25299745, 0)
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
	dW = *(*int32)(unsafe.Add(a, _consts[76]))
	a6 = dW
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4979(m, a6, 25299745, 0)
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
func Fn9006(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[77])) = cx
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
	A = 25299104
	aO = 4245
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
	eO = *(*int32)(unsafe.Add(a, _consts[78]))
	H = eO
	goto aS
aT:
	m.StepsLeft = b - 1
	eQ = Fn9885(m, A)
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
	Fn10852(m, H, R, aO, aP, 2)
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
	eV = Fn4345(m, H, 0, 10)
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
	eY = Fn9885(m, A)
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
	Fn10852(m, aQ, bC, aO, aP, cF)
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
	B = 25299103
	aR = 4246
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
	fv = *(*int32)(unsafe.Add(a, _consts[78]))
	I = fv
	goto a7
a8:
	m.StepsLeft = b - 1
	fx = Fn9885(m, B)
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
	Fn10852(m, I, T, aR, aS, 2)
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
	fC = Fn4345(m, I, 0, 10)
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
	fF = Fn9885(m, B)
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
	Fn10852(m, aT, bF, aR, aS, cJ)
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
	C = 25222173
	aV = 4247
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
	gc = *(*int32)(unsafe.Add(a, _consts[78]))
	J = gc
	goto bm
bn:
	m.StepsLeft = b - 1
	ge = Fn9885(m, C)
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
	Fn10852(m, J, V, aV, aW, 2)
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
	gj = Fn4345(m, J, 0, 10)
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
	gm = Fn9885(m, C)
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
	Fn10852(m, aX, bH, aV, aW, cO)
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
	D = 25222534
	aY = 4248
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
	gU = *(*int32)(unsafe.Add(a, _consts[78]))
	K = gU
	goto bB
bC:
	m.StepsLeft = b - 1
	gW = Fn9885(m, D)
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
	Fn10852(m, K, X, aY, aZ, 2)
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
	g1 = Fn4345(m, K, 0, 10)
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
	g4 = Fn9885(m, D)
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
	Fn10852(m, a0, bK, aY, aZ, cS)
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
	cU = 4250
bM:
	a1 = cU
	goto O
bL:
	cU = 4249
	goto bM
P:
	aE = 0
	hm = m.G1
	if hm == 2 {
		goto bN
	}
	a2 = 25223703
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
	hH = Fn10537(m, a2)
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
	hL = Fn10522(m, aF, bP, a6)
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
	Fn10516(m, aF)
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
	*(*int32)(unsafe.Add(a, uint32(a7+20))) = 4888
	if a4 != 0 {
		goto b9
	}
	cZ = 3207
ca:
	*(*int32)(unsafe.Add(a, uint32(a7+16))) = cZ
	if a3 != 0 {
		goto cb
	}
	c0 = 4881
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
	c2 = 4250
ce:
	E = c2
	goto S
cd:
	c2 = 4249
	goto ce
T:
	aG = 0
	h7 = m.G1
	if h7 == 2 {
		goto cf
	}
	a8 = 25241933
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
	it = Fn10537(m, a8)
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
	ix = Fn10522(m, aH, bX, bc)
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
	Fn10516(m, aH)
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
	*(*int32)(unsafe.Add(a, uint32(bd+20))) = 4888
	if ba != 0 {
		goto cB
	}
	c7 = 3207
cC:
	*(*int32)(unsafe.Add(a, uint32(bd+16))) = c7
	if a9 != 0 {
		goto cD
	}
	c8 = 4881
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
	da = 4250
cG:
	O = da
	goto W
cF:
	da = 4249
	goto cG
X:
	aI = 0
	iT = m.G1
	if iT == 2 {
		goto cH
	}
	be = 25300511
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
	je = Fn10537(m, be)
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
	ji = Fn10522(m, aJ, b5, bi)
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
	Fn10516(m, aJ)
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
	*(*int32)(unsafe.Add(a, uint32(bj+20))) = 4888
	if bg != 0 {
		goto c3
	}
	df = 3207
c4:
	*(*int32)(unsafe.Add(a, uint32(bj+16))) = df
	if bf != 0 {
		goto c5
	}
	dg = 4881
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
	bk = 25223703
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
	jR = Fn9885(m, bk)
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
	jU = Fn10515(m, bl)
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
	bm = 25241933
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
	kp = Fn9885(m, bm)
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
	ks = Fn10515(m, bn)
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
	bo = 25300511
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
	kX = Fn9885(m, bo)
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
	k0 = Fn10515(m, bp)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = cd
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
	lB = Fn9415(m, k, ch)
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
	lE = Fn7541(m, bq)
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
	dT = *(*int32)(unsafe.Add(a, _consts[45]))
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
	cj = Fn12633(m, ma, ci<<2)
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
	dU = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn5009(m, 25167408, dY)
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
	cl = *(*int32)(unsafe.Add(a, _consts[53]))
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
	ms = Fn3909(m, 2, d)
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
	Fn11396(m, cr, by, 0)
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
func Fn9318(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 5 <= uint32(c) {
		f = *(*int32)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[80])))
		d = f << 2
	} else {
		d = 0
	}
	m.StepsLeft = a - 1
	Fn5740(m, e, int32(int64(d)+int64(int32(12)<<(uint(c)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9928(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bL = Fn5554(m, aL, G)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if bQ != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn12630(m, h)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a5 == 0 {
		goto I
	}
	l = a5
J:
	if l == 0 {
		s = l
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[62]))
	if bS != 0 {
		s = l
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l+328)))
	m.StepsLeft = b - 1
	Fn5640(m, bT, h)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	bU = Fn5522(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, bU, h)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	m.StepsLeft = b - 1
	X = Fn11031(m)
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
func Fn10127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, b8, b9, ca, cb, cc, d, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var i, g, o, p, e, aU, aV, aW, aX, cm, cn, co, cp, cq, cr, cs int32
	var q, ct, cu, P, aY, aZ, a0, a1, a2, a3, a4, cv, a5, c, ak, h int32
	var u, cw, cx, cy, al, a6, cz, cA, am, cB, a7, an, cC, a8, a9, cD int32
	var cE, v, cF, cG, cH, cI, cJ, Q, R, cK, S, cL, cM, cN, cO, cP int32
	var T, cQ, cR, cS, cT, U, ba, bb, ao, cU, cV, cW, cX, cY, cZ, c0 int32
	var ap, c1, c2, bc, c3, V, I, c4, bd, aq, c5, c6, ar, c7, as, c8 int32
	var c9, at, da, au, db, dc, dd, be, bf, bg, de, df, dg, dh, di, dj int32
	var W, dk, dl, dm, bh, dn, r, s, do, dp, dq, bi, dr, X, ds, bj int32
	var dt, bk, du, bl, dv, dw, bm, dx, dy, J, dz, av, dA, dB, dC, dD int32
	var dE, bn, dF, dG, bo, bp, dH, dI, dJ, dK, dL, dM, dN, aw, dO, dP int32
	var ax, Y, j, dQ, bq, dR, dS, ay, dT, az, dU, aA, dV, br, dW, dX int32
	var bs, bt, dY, dZ, d0, d1, d2, d3, bu, d4, d5, d6, d7, d8, d9, aB int32
	var ea, eb, ec, bv, bw, ed, Z, t, ee, aa, aC, bx, by, bz, aD, ab int32
	var bA, ef, aE, eg, eh, ei, ej, ek, w, el, em, en, eo, ep, eq, aF int32
	var aG, aH, ac, bB, bC, er, es, et, eu, ev, ew, ex, bD, ey, ez, aI int32
	var bE, aJ, aK, eA, bF, eB, eC, bG, eD, eE, eF, eG, eH, eI, eJ, x int32
	var eK, eL, eM, bH, eN, bI, aL, eO, y, z, A, B, C, D, eP, eQ int32
	var eR, eS, eT, eU, f, eV, eW, eX int32
	var aM, eY, eZ, e0, l, n, k, aN, aO, ad, bJ, K, bK, aP, bL, bM int64
	var bN, bO, ae, bP, L, bQ, aQ, bR, bS, bT, bU, e1, e2, N, af, e3 int64
	var bV, e4, bW, e5, bX, bY, bZ, b0, b1, O, aR, b2, b3, aS, b4, e6 int64
	var b5, b6, b7, ag, aT, ah, ai, aj, E, F, G int64
	_ = db
	H = 0
	aM = 0
	b8 = m.G1
	if b8 == 2 {
		goto o
	}
	i = l0
	g = l1
	o = l2
	p = l3
	e = l4
	aU = H
	aV = H
	aW = H
	l = aM
	n = aM
	aX = H
	k = aM
p:
	cm = m.G1
	if cm == 2 {
		goto q
	}
	q = H
r:
	ct = m.G1
	if ct == 0 {
		goto s
	}
	c = aU
	ak = aV
	h = aW
	u = aX
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	an = ak
v:
	cC = m.G1
	a8 = 0
	if base.B2i32(cC == a8)|base.B2i32(q == a8) != 0 {
		goto w
	}
	v = an
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	R = h
z:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 1) != 0 {
		goto A
	}
B:
	r = v
	s = R
b:
	do = m.G1
	if do == 0 {
		goto C
	}
D:
	dp = m.G1
	if dp == 0 {
		goto E
	}
F:
	dq = m.G1
	if dq == 0 {
		goto G
	}
	X = i
H:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(q == 2) != 0 {
		goto I
	}
J:
	bk = 0
	du = m.G1
	if du == bk {
		aL = bk
		goto d
	}
	bl = X
K:
	dv = m.G1
	if dv == 0 {
		goto L
	}
	J = bl
	N = l
	af = n
M:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(q == 3) != 0 {
		goto N
	}
	O = k
O:
	d8 = m.G1
	if d8 == 0 {
		goto P
	}
	aB = g
	ag = N
	aT = af
Q:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(q == 4) != 0 {
		goto R
	}
	bv = J
S:
	bw = 0
	ed = m.G1
	if ed == bw {
		aL = bw
		goto d
	}
	Z = bv
	t = aB
	ah = ag
	ai = aT
	aj = O
c:
	ee = m.G1
	if ee == 0 {
		goto T
	}
	aD = Z
	ab = t
	bA = e
U:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(q == 5) != 0 {
		goto V
	}
	bI = ab
W:
	aL = bI
d:
	eO = m.G1
	if eO == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 60
	cc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eY = *(*int64)(unsafe.Add(a, uint32(d)+32))
	eZ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+48))
	e0 = *(*int64)(unsafe.Add(a, uint32(d)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = cd
	g = cl
	o = ce
	p = cf
	e = cg
	aU = ch
	aV = ci
	aW = cj
	l = eY
	n = eZ
	aX = ck
	k = e0
	goto p
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = D
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = G
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 60
	m.StepsLeft = b
	return 0
q:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	q = cs
	goto r
s:
	cu = m.G0
	P = cu - 12368
	m.G0 = P
	aY = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = aY
	aZ = 28
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+aZ)))
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+24)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+aZ)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+180)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4&8192 != 0 {
		goto Y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	a5 = cv
Z:
	c = P
	ak = a5
	h = a1
	u = a2
	goto t
Y:
	a5 = int32(uint32(a4)>>15) & 127
	goto Z
u:
	if ak == 0 {
		goto aa
	}
	a6 = u + 160
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	cA = cz & 127
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(cA)
	am = h + 16
	cB = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = cB | 2
	a7 = am
ab:
	an = a7
	goto v
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cy = *(*int32)(unsafe.Add(a, uint32(h+20)))
	al = cx & (cy ^ -1)
	if al != 0 {
		a7 = al
		goto ab
	}
	r = al
	s = h
	goto b
w:
	a9 = 1
	m.StepsLeft = b - 1
	cD = Fn9968(m, u, a9)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == a9 {
		y = i
		z = g
		A = e
		B = an
		C = h
		E = l
		F = n
		G = k
		D = 0
		goto a
	}
	v = cD
	goto x
y:
	if v == 0 {
		goto ac
	}
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(u+248)))
	if cI == 0 {
		goto ae
	}
	Q = 2
af:
	if Q == 2 {
		r = v
		s = Q
		goto b
	}
	R = Q
	goto z
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cH = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if cG&(cH^-1)&10 == 0 {
		r = v
		s = h
		goto b
	}
	goto ad
ae:
	cJ = *(*int32)(unsafe.Add(a, uint32(u+244)))
	Q = cJ
	goto af
A:
	S = 0
	cL = m.G1
	if cL == 2 {
		goto ag
	}
	U = R
	ba = S
	bb = S
	ao = S
ah:
	cU = m.G1
	if cU == 2 {
		goto ai
	}
	ap = S
aj:
	c1 = m.G1
	if c1 == 0 {
		goto ak
	}
	V = ba
	I = bb
al:
	c4 = m.G1
	bd = 0
	if base.B2i32(c4 == bd)|base.B2i32(ap == bd) != 0 {
		goto am
	}
	ar = V
an:
	c7 = m.G1
	if c7 != 0 {
		goto ao
	}
	as = base.B2i32(ar != 10)
ap:
	c8 = m.G1
	if c8 == 0 {
		goto aq
	}
	at = ar
ar:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ap == 1) != 0 {
		goto as
	}
e:
	dd = m.G1
	if dd == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = 1
	dn = m.G1
	if dn == bh {
		y = i
		z = g
		A = e
		B = v
		C = R
		E = l
		F = n
		G = k
		D = bh
		goto a
	}
	goto B
ag:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(T)))
	cR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = cQ
	ba = cT
	bb = cR
	ao = cS
	goto ah
g:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bg
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(W))) = U
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bf
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	goto f
ai:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ap = c0
	goto aj
ak:
	c2 = m.G0
	bc = c2 - 16
	m.G0 = bc
	c3 = *(*int32)(unsafe.Add(a, _consts[82]))
	V = c3
	I = bc
	goto al
am:
	aq = 0
	m.StepsLeft = b - 1
	c5 = Fn10952(m, U, V, aq, aq)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		be = V
		bf = ao
		bg = aq
		goto g
	}
	ar = c5
	goto an
ao:
	as = ao
	goto ap
aq:
	if as != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	c9 = *(*int32)(unsafe.Add(a, _consts[83]))
	at = c9
	goto ar
as:
	au = 1
	m.StepsLeft = b - 1
	db = Fn10772(m, U, at, au, I)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == au {
		be = at
		bf = as
		bg = au
		goto g
	}
	goto e
at:
	m.G0 = I + 16
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	goto D
E:
	if g != 0 {
		Z = i
		t = g
		ah = l
		ai = n
		aj = k
		goto c
	}
	if o != 0 {
		Z = i
		t = g
		ah = l
		ai = n
		aj = k
		goto c
	}
	if p != 0 {
		Z = i
		t = g
		ah = l
		ai = n
		aj = k
		goto c
	}
	goto F
G:
	if e != 0 {
		bl = i
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = bi
	dr = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	X = dr
	goto H
I:
	bj = 2
	m.StepsLeft = b - 1
	Fn10080(m, X, bj)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		y = X
		z = g
		A = e
		B = r
		C = s
		E = l
		F = n
		G = k
		D = bj
		goto a
	}
	goto J
L:
	aN = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(e)))
	dw = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = dw
	ad = 0
	bJ = 1000000000
	K = 32
	bK = int64(uint64(aO) >> (uint(K) % 64))
	aP = 4294967295
	bL = aO & aP
	bM = bJ * bL
	bN = int64(uint64(bM)>>(uint(K)%64)) + bJ*bK
	bO = bL*ad + bN&aP
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aO*ad + ad + ad*bK + int64(uint64(bN)>>(uint(K)%64)) + int64(uint64(bO)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bM&aP | bO<<(uint(K)%64)
	bm = c + 16
	ae = 0
	bP = 1000
	L = 32
	bQ = int64(uint64(aN) >> (uint(L) % 64))
	aQ = 4294967295
	bR = aN & aQ
	bS = bP * bR
	bT = int64(uint64(bS)>>(uint(L)%64)) + bP*bQ
	bU = bR*ae + bT&aQ
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = aN*ae + ae + ae*bQ + int64(uint64(bT)>>(uint(L)%64)) + int64(uint64(bU)>>(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(bm))) = bS&aQ | bU<<(uint(L)%64)
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	e2 = *(*int64)(unsafe.Add(a, uint32(c)))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+28)))
	J = dy
	N = e2
	af = e1
	goto M
N:
	av = 0
	dA = m.G1
	if dA == 2 {
		goto au
	}
	bo = av
	bp = av
av:
	dH = m.G1
	if dH == 2 {
		goto aw
	}
	aw = av
ax:
	dO = m.G1
	if dO == 0 {
		goto ay
	}
	Y = bo
	j = bp
az:
	dQ = m.G1
	bq = 0
	if base.B2i32(dQ == bq)|base.B2i32(aw == bq) != 0 {
		goto aA
	}
	ay = Y
aB:
	dT = m.G1
	if dT != 0 {
		goto aC
	}
	az = base.B2i32(ay == 0)
aD:
	dU = m.G1
	if dU == 0 {
		goto aE
	}
	aA = az
aF:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aw == 1) != 0 {
		goto aG
	}
h:
	dX = m.G1
	if dX == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d7 = m.G1
	if d7 == 1 {
		y = J
		z = g
		A = e
		B = r
		C = s
		E = N
		F = af
		G = k
		D = 3
		goto a
	}
	O = b1
	goto O
au:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(bn)))
	dG = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = dG
	bp = dF
	goto av
j:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bt
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = j
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	b1 = 0
	goto i
aw:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aw = dN
	goto ax
ay:
	dP = m.G0
	ax = dP - 32
	m.G0 = ax
	Y = ax + 16
	j = ax
	goto az
aA:
	m.StepsLeft = b - 1
	dR = Fn12369(m, 28445120, Y)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bs = Y
		bt = 0
		goto j
	}
	ay = dR
	goto aB
aC:
	az = ay
	goto aD
aE:
	if az != 0 {
		goto h
	}
	aA = j + 16
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn10254(m, aA)
	a = m.M
	b = m.StepsLeft
	br = 1
	dW = m.G1
	if dW == br {
		bs = aA
		bt = br
		goto j
	}
	goto h
aH:
	e3 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	bV = 0
	m.StepsLeft = b - 1
	Fn12652(m, j, e3, bV, 1000000000, bV)
	a = m.M
	b = m.StepsLeft
	e4 = int64(*(*int32)(unsafe.Add(a, uint32(j)+24)))
	bW = *(*int64)(unsafe.Add(a, uint32(j)))
	e5 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	m.G0 = j + 32
	bX = e4 + bW
	bY = -1
	if uint64(bX) < uint64(bW) {
		goto aI
	}
	bZ = bX
aJ:
	if e5 != 0 {
		goto aK
	}
	b0 = bZ
aL:
	b1 = b0
	goto i
aI:
	bZ = bY
	goto aJ
aK:
	b0 = bY
	goto aL
P:
	aR = N + af
	if uint64(aR) < uint64(N) {
		goto aM
	}
	b2 = aR
aN:
	b3 = O + b2
	aS = -1
	if uint64(b3) < uint64(O) {
		goto aO
	}
	b4 = b3
aP:
	e6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if e6 != 0 {
		goto aQ
	}
	b5 = b4
aR:
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	d9 = base.B2i32(b6 != 0)
	if b6 != 0 {
		goto aS
	}
	b7 = b5
aT:
	aB = d9
	ag = b7
	aT = aR
	goto Q
aM:
	b2 = -1
	goto aN
aO:
	b4 = aS
	goto aP
aQ:
	b5 = aS
	goto aR
aS:
	b7 = aS
	goto aT
R:
	m.StepsLeft = b - 1
	eb = Fn10082(m, J, ag, 2)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		y = J
		z = aB
		A = e
		B = r
		C = s
		E = ag
		F = aT
		G = O
		D = 4
		goto a
	}
	bv = eb
	goto S
T:
	if t == 0 {
		aC = e
		goto k
	}
	aa = c + 60
	if aa == t {
		aC = aa
		goto k
	}
	base.MemoryCopy(m, aa, t, int32(4100))
	aC = aa
k:
	if o == 0 {
		goto l
	}
	bx = c + 4160
	if o == bx {
		goto l
	}
	base.MemoryCopy(m, bx, o, int32(4100))
l:
	if p == 0 {
		goto m
	}
	by = c + 8260
	if p == by {
		goto m
	}
	base.MemoryCopy(m, by, p, int32(4100))
m:
	bz = c + 40
	aD = bz
	ab = bz
	bA = aC
	goto U
V:
	aE = 0
	eg = m.G1
	if eg == 2 {
		goto aU
	}
	aF = 4650
	aG = aD
	aH = 4651
	ac = ab
	bB = aE
	bC = aE
aV:
	er = m.G1
	if er == 2 {
		goto aW
	}
	bD = aE
aX:
	ey = m.G1
	if ey == 0 {
		goto aY
	}
	aJ = bB
	aK = bC
aZ:
	eA = m.G1
	bF = 0
	if base.B2i32(eA == bF)|base.B2i32(bD == bF) != 0 {
		goto a0
	}
	bG = ac
a1:
	eD = m.G1
	if eD == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eN = m.G1
	if eN == 1 {
		y = aD
		z = ab
		A = bA
		B = r
		C = s
		E = ah
		F = ai
		G = aj
		D = 5
		goto a
	}
	bI = bH
	goto W
aU:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 24
	ek = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(w)))
	em = *(*int32)(unsafe.Add(a, uint32(w)+4))
	en = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aF = el
	aG = em
	aH = en
	ac = eo
	bB = eq
	bC = ep
	goto aV
a3:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aJ
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 24
	bH = 0
	goto n
aW:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bD = ex
	goto aX
aY:
	ez = m.G0
	aI = ez - 16
	m.G0 = aI
	m.StepsLeft = b - 1
	bE = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bE
	aJ = bE
	aK = aI
	goto aZ
a0:
	m.StepsLeft = b - 1
	eB = Fn5193(m, aJ, aF, aG, aH, ac)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto a3
	}
	bG = eB
	goto a1
a2:
	m.G0 = aK + 16
	bH = bG
	goto n
X:
	m.G0 = c + 12368
	m.StepsLeft = b
	return aL
}
func Fn10278(m *base.Module, l0 int32) int32 {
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
	if ad == 27866096 {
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
	Fn5019(m, L, 27866096)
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
	Fn5020(m, u, 25266916)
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
	cp = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	cq = Fn7518(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	az = cp
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4979(m, az, 25385879, J)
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
	Fn9456(m, d)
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
	cN = Fn10267(m, t, af)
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
	Fn10372(m, ah, e, bk)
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
	Fn5546(m, d, R)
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
	Fn5546(m, d, S)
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
	Fn5546(m, d, T)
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
	Fn5546(m, d, U)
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
	Fn5546(m, d, f)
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
	Fn5546(m, d, e)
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
	Fn5120(m, d)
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
	dm = *(*int32)(unsafe.Add(a, _consts[57]))
	aT = dm
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4979(m, aT, 25213191, 0)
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
func Fn10577(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn10569(m, b)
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
	Fn5546(m, b, c)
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
	Fn5546(m, b, c)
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
	Fn5546(m, b, c)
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
	Fn10573(m, b, c)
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
	Fn5546(m, b, c)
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
	z = *(*int32)(unsafe.Add(a, _consts[53]))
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
func Fn11050(m *base.Module, l0 int32, l1 int32) int32 {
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
	b2 = Fn10990(m, h, g, a4)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[85]))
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
	cm = Fn5552(m, V, 28, 27854880)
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
	Fn5546(m, c, E)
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
	Fn5546(m, c, F)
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
	Fn5546(m, c, G)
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
	Fn5546(m, c, H)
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
	Fn5546(m, c, J)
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
	dv = Fn7063(m, N, af)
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
	dz = Fn7061(m, N, 0)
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
	dS = *(*int32)(unsafe.Add(a, _consts[54]))
	ah = dS
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4979(m, ah, 25217413, 0)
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
	dX = *(*int32)(unsafe.Add(a, _consts[54]))
	aV = dX
	goto at
au:
	m.StepsLeft = b - 1
	Fn4979(m, aV, 25344356, 0)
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
func Fn12004(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bK, bL, bM, bN, bO, x, bP, bQ, bR, bS, bT, bU, bV, bW, d int32
	var e, aX, aY, f, g, h, i, bX, bY, bZ, b0, b1, b2, b3, j, b4 int32
	var b5, aZ, A, c, b6, aI, O, b7, b8, b9, ca, D, P, Q, E, F int32
	var cb, a0, a1, cc, cd, ce, cf, cg, a2, ch, ci, R, S, cj, ck, cl int32
	var cm, cn, co, cp, a3, cq, cr, a4, a5, cs, a6, ct, cu, cv, a7, cw int32
	var a8, cx, cy, cz, cA, cB, cC, a9, cD, cE, cF, cG, cH, T, U, V int32
	var W, cI, ba, cJ, cK, k, B, aJ, aK, aL, aM, cL, cM, cN, cO, cP int32
	var G, X, Y, Z, H, cQ, bb, cR, cS, cT, cU, cV, bc, cW, cX, aa int32
	var ab, cY, cZ, c0, c1, c2, c3, c4, bd, c5, c6, be, bf, c7, bg, c8 int32
	var c9, da, bh, db, bi, dc, dd, de, df, dg, dh, bj, di, dj, dk, dl int32
	var dm, ac, ad, ae, af, ag, dn, do, dp, n, bk, bl, bm, bn, bo, bp int32
	var dq, dr, ds, dt, bq, du, I, ah, ai, aj, ak, J, dv, br, dw, dx int32
	var dy, dz, dA, bs, dB, dC, al, am, dD, dE, dF, dG, dH, dI, dJ, bt int32
	var dK, dL, bu, bv, dM, bw, dN, dO, dP, bx, dQ, by, dR, dS, dT, dU int32
	var dV, dW, bz, dX, dY, dZ, d0, d1, d2, d3, an, ao, ap, aq, ar, as int32
	var d4, d5, d6, l, C, aN, aO, aP, aQ, aR, d7, d8, d9, ea, eb, K int32
	var at, au, av, L, ec, bA, ed, ee, ef, eg, eh, bB, ei, ej, aw, ax int32
	var ek, el, em, en, eo, ep, eq, bC, er, es, bD, bE, et, bF, eu, ev int32
	var ew, bG, ex, bH, ey, ez, eA, eB, eC, eD, bI, eE, eF, eG, eH, eI int32
	var ay, az, aA, aB, aC, eJ, eK, eL, o, N, aD, aE, aF, aG, aH, eM int32
	var aS, eN, eO, aT, bJ, aU, aV, aW, eP, eQ, eR, p, q, r, s, t int32
	var u, v, w, eS, eT, eU, eV, eW, eX, y, eY, eZ, e0 int32
	var e1, e2, e3, e4 int64
	z = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	d = l0
	e = l1
	aX = z
	aY = z
	f = z
	g = z
	h = z
	i = z
k:
	bX = m.G1
	if bX == 2 {
		goto l
	}
	j = z
m:
	b4 = m.G1
	if b4 == 0 {
		goto n
	}
	A = aX
	c = aY
o:
	b6 = m.G1
	if b6 == 0 {
		goto p
	}
	D = e
	P = A
	Q = f
	E = g
	F = h
q:
	cb = m.G1
	a0 = 0
	if base.B2i32(cb == a0)|base.B2i32(j == a0) != 0 {
		goto r
	}
s:
	cH = m.G1
	if cH == 0 {
		goto t
	}
	T = d
	U = D
	V = P
	W = Q
u:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	cK = m.G1
	if cK == 0 {
		goto b
	}
	k = T
	B = U
	aJ = V
	aK = W
	aL = E
	aM = F
d:
	cL = m.G1
	if cL == 0 {
		goto x
	}
	G = aJ
	X = aK
	Y = aL
	Z = aM
	H = i
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	ac = k
	ad = G
	ae = X
	af = Y
	ag = Z
C:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	dp = m.G1
	if dp == 0 {
		goto b
	}
	n = ac
	bk = B
	bl = ad
	bm = ae
	bn = af
	bo = ag
	bp = H
F:
	dq = m.G1
	if dq == 0 {
		goto G
	}
	I = bk
	ah = bl
	ai = bm
	aj = bn
	ak = bo
	J = bp
H:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
J:
	d1 = m.G1
	if d1 == 0 {
		goto K
	}
	an = n
	ao = I
	ap = ah
	aq = ai
	ar = aj
	as = ak
L:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
N:
	d6 = m.G1
	if d6 == 0 {
		goto b
	}
	l = an
	C = ao
	aN = ap
	aO = aq
	aP = ar
	aQ = as
	aR = J
e:
	d7 = m.G1
	if d7 == 0 {
		goto O
	}
	K = aN
	at = aO
	au = aP
	av = aQ
	L = aR
P:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 6) != 0 {
		goto Q
	}
R:
	eI = m.G1
	if eI == 0 {
		goto S
	}
	ay = l
	az = K
	aA = at
	aB = au
	aC = av
T:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(j == 7) != 0 {
		goto U
	}
V:
	eL = m.G1
	if eL == 0 {
		goto b
	}
	o = ay
	N = C
	aD = az
	aE = aA
	aF = aB
	aG = aC
	aH = L
c:
	eM = m.G1
	if eM == 0 {
		goto W
	}
	aT = o
	bJ = aD
	aU = aE
	aV = aF
	aW = aG
X:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(j == 8) != 0 {
		goto Y
	}
b:
	eR = m.G1
	if eR == 0 {
		goto Z
	}
aa:
	m.StepsLeft = b
	return
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+28))
	d = bP
	e = bQ
	aX = bR
	aY = bS
	f = bT
	g = bU
	h = bV
	i = bW
	goto k
a:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = w
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = v
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 32
	m.StepsLeft = b
	return
l:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	j = b3
	goto m
n:
	b5 = m.G0
	aZ = b5 - 48
	m.G0 = aZ
	A = e - 90
	c = aZ
	goto o
p:
	switch A {
	case 0:
		l = d
		C = e
		aN = A
		aO = f
		aP = g
		aQ = h
		aR = i
		goto e
	case 1, 2, 3, 4, 5, 6:
		o = d
		N = e
		aD = A
		aE = f
		aF = g
		aG = h
		aH = i
		goto c
	case 7:
		k = d
		B = e
		aJ = A
		aK = f
		aL = g
		aM = h
		goto d
	default:
	}
	aI = e - 132
	switch aI {
	case 0:
		goto ab
	case 1, 2:
		o = d
		N = e
		aD = aI
		aE = f
		aF = g
		aG = h
		aH = i
		goto c
	case 3:
		k = d
		B = e
		aJ = aI
		aK = f
		aL = g
		aM = h
		goto d
	default:
	}
	O = e - 281
	switch O {
	case 0:
		l = d
		C = e
		aN = O
		aO = f
		aP = g
		aQ = h
		aR = i
		goto e
	case 1:
		n = d
		bk = e
		bl = O
		bm = f
		bn = g
		bo = h
		bp = i
		goto F
	default:
		o = d
		N = e
		aD = O
		aE = f
		aF = g
		aG = h
		aH = i
		goto c
	}
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d+192)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d+184)))
	ca = *(*int32)(unsafe.Add(a, uint32(d+188)))
	D = ca
	P = b7
	Q = c + 40
	E = b8
	F = b9
	goto q
r:
	a1 = 0
	cc = m.G1
	if cc == 2 {
		goto ac
	}
	R = Q
	S = F
ad:
	cj = m.G1
	if cj == 2 {
		goto ae
	}
	a3 = a1
af:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto ag
	}
	a4 = base.B2i32(4294967125 < uint32(S-171))
ah:
	if a4 != 0 {
		goto ai
	}
	a5 = 1
aj:
	if a5 != 0 {
		goto ak
	}
al:
	cv = m.G1
	if cv == 0 {
		goto am
	}
f:
	cG = m.G1
	if cG == 1 {
		p = d
		q = D
		r = P
		s = Q
		t = E
		u = F
		v = i
		w = 0
		goto a
	}
	goto s
ac:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(a2)))
	ci = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	R = ch
	S = ci
	goto ad
an:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = R
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = S
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	goto f
ae:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	a3 = cp
	goto af
ag:
	a4 = a1
	goto ah
ai:
	a5 = cq
	goto aj
ak:
	cs = m.G1
	a6 = 0
	if base.B2i32(cs == a6)|base.B2i32(a3 == a6) != 0 {
		goto ao
	}
ap:
	cu = m.G1
	if cu == 0 {
		goto aq
	}
	goto al
ao:
	m.StepsLeft = b - 1
	Fn12479(m, 25372750, 25298290, 723, 25249020)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto an
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	a7 = S << 1
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+uint32(_consts[86]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+uint32(_consts[87]))))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cw - a8
	*(*int32)(unsafe.Add(a, uint32(R))) = a8 + 27887792
	goto f
t:
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = e1
	T = d + 276
	U = E - D
	V = D - P
	W = d + 4
	goto u
v:
	m.StepsLeft = b - 1
	Fn11575(m, W, T, V, U, 132, c)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cJ = m.G1
	if cJ == ba {
		p = T
		q = U
		r = V
		s = W
		t = E
		u = F
		v = i
		w = ba
		goto a
	}
	goto w
x:
	cM = *(*int32)(unsafe.Add(a, uint32(k+172)))
	cN = *(*int32)(unsafe.Add(a, uint32(k+204)))
	cO = *(*int32)(unsafe.Add(a, uint32(k+196)))
	cP = *(*int32)(unsafe.Add(a, uint32(k+200)))
	G = cP
	X = cN
	Y = cM
	Z = c + 40
	H = cO
	goto y
z:
	bb = 0
	cR = m.G1
	if cR == 2 {
		goto ar
	}
	aa = Z
	ab = H
as:
	cY = m.G1
	if cY == 2 {
		goto at
	}
	bd = bb
au:
	c5 = m.G1
	c6 = m.G1
	if c6 != 0 {
		goto av
	}
	be = base.B2i32(4294967125 < uint32(ab-171))
aw:
	if be != 0 {
		goto ax
	}
	bf = 1
ay:
	if bf != 0 {
		goto az
	}
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
g:
	dl = m.G1
	if dl == 1 {
		p = k
		q = B
		r = G
		s = X
		t = Y
		u = Z
		v = H
		w = 2
		goto a
	}
	goto A
ar:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(bc)))
	cX = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	aa = cW
	ab = cX
	goto as
aC:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aa
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ab
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	goto g
at:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bd = c4
	goto au
av:
	be = bb
	goto aw
ax:
	bf = c5
	goto ay
az:
	c7 = m.G1
	bg = 0
	if base.B2i32(c7 == bg)|base.B2i32(bd == bg) != 0 {
		goto aD
	}
aE:
	c9 = m.G1
	if c9 == 0 {
		goto aF
	}
	goto aA
aD:
	m.StepsLeft = b - 1
	Fn12479(m, 25372750, 25298290, 723, 25249020)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aC
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bh = ab << 1
	db = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+uint32(_consts[86]))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+uint32(_consts[87]))))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = db - bi
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi + 27887792
	goto g
B:
	e2 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e2
	ac = k + 276
	ad = X - G
	ae = c + 8
	af = G - Y
	ag = k + 4
	goto C
D:
	m.StepsLeft = b - 1
	Fn11575(m, ag, ac, af, ad, B, ae)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		p = ac
		q = B
		r = ad
		s = ae
		t = af
		u = ag
		v = H
		w = 3
		goto a
	}
	goto E
G:
	dr = *(*int32)(unsafe.Add(a, uint32(n+172)))
	ds = *(*int32)(unsafe.Add(a, uint32(n+192)))
	dt = *(*int32)(unsafe.Add(a, uint32(n+196)))
	bq = n + 188
	du = *(*int32)(unsafe.Add(a, uint32(bq)))
	I = du
	ah = dr
	ai = bq
	aj = ds
	ak = c + 32
	J = dt
	goto H
I:
	br = 0
	dw = m.G1
	if dw == 2 {
		goto aG
	}
	al = ak
	am = J
aH:
	dD = m.G1
	if dD == 2 {
		goto aI
	}
	bt = br
aJ:
	dK = m.G1
	dL = m.G1
	if dL != 0 {
		goto aK
	}
	bu = base.B2i32(4294967125 < uint32(am-171))
aL:
	if bu != 0 {
		goto aM
	}
	bv = 1
aN:
	if bv != 0 {
		goto aO
	}
aP:
	dP = m.G1
	if dP == 0 {
		goto aQ
	}
h:
	d0 = m.G1
	if d0 == 1 {
		p = n
		q = I
		r = ah
		s = ai
		t = aj
		u = ak
		v = J
		w = 4
		goto a
	}
	goto J
aG:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bs)))
	dC = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	al = dB
	am = dC
	goto aH
aR:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = al
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = am
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	goto h
aI:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bt = dJ
	goto aJ
aK:
	bu = br
	goto aL
aM:
	bv = dK
	goto aN
aO:
	dM = m.G1
	bw = 0
	if base.B2i32(dM == bw)|base.B2i32(bt == bw) != 0 {
		goto aS
	}
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	goto aP
aS:
	m.StepsLeft = b - 1
	Fn12479(m, 25372750, 25298290, 723, 25249020)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aR
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	bx = am << 1
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+uint32(_consts[86]))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+uint32(_consts[87]))))
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dQ - by
	*(*int32)(unsafe.Add(a, uint32(al))) = by + 27887792
	goto h
K:
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	e3 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e3
	an = n + 276
	ao = aj - I
	ap = I - ah
	aq = d3
	ar = c + 16
	as = n + 4
	goto L
M:
	m.StepsLeft = b - 1
	Fn11576(m, as, an, ap, ao, 282, ar, aq)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		p = an
		q = ao
		r = ap
		s = aq
		t = ar
		u = as
		v = J
		w = 5
		goto a
	}
	goto N
O:
	d8 = *(*int32)(unsafe.Add(a, uint32(l+172)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l+204)))
	ea = *(*int32)(unsafe.Add(a, uint32(l+196)))
	eb = *(*int32)(unsafe.Add(a, uint32(l+200)))
	K = eb
	at = d9
	au = d8
	av = c + 40
	L = ea
	goto P
Q:
	bA = 0
	ed = m.G1
	if ed == 2 {
		goto aV
	}
	aw = av
	ax = L
aW:
	ek = m.G1
	if ek == 2 {
		goto aX
	}
	bC = bA
aY:
	er = m.G1
	es = m.G1
	if es != 0 {
		goto aZ
	}
	bD = base.B2i32(4294967125 < uint32(ax-171))
a0:
	if bD != 0 {
		goto a1
	}
	bE = 1
a2:
	if bE != 0 {
		goto a3
	}
a4:
	ew = m.G1
	if ew == 0 {
		goto a5
	}
i:
	eH = m.G1
	if eH == 1 {
		p = l
		q = C
		r = K
		s = at
		t = au
		u = av
		v = L
		w = 6
		goto a
	}
	goto R
aV:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 8
	eh = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bB)))
	ej = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	aw = ei
	ax = ej
	goto aW
a6:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aw
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ax
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	goto i
aX:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bC = eq
	goto aY
aZ:
	bD = bA
	goto a0
a1:
	bE = er
	goto a2
a3:
	et = m.G1
	bF = 0
	if base.B2i32(et == bF)|base.B2i32(bC == bF) != 0 {
		goto a7
	}
a8:
	ev = m.G1
	if ev == 0 {
		goto a9
	}
	goto a4
a7:
	m.StepsLeft = b - 1
	Fn12479(m, 25372750, 25298290, 723, 25249020)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto a6
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	bG = ax << 1
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(bG)+uint32(_consts[86]))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bG)+uint32(_consts[87]))))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ex - bH
	*(*int32)(unsafe.Add(a, uint32(aw))) = bH + 27887792
	goto i
S:
	e4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e4
	ay = l + 276
	az = at - K
	aA = c + 24
	aB = K - au
	aC = l + 4
	goto T
U:
	m.StepsLeft = b - 1
	Fn11575(m, aC, ay, aB, az, C, aA)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		p = ay
		q = C
		r = az
		s = aA
		t = aB
		u = aC
		v = L
		w = 7
		goto a
	}
	goto V
W:
	aS = *(*int32)(unsafe.Add(a, uint32(o+188)))
	eN = *(*int32)(unsafe.Add(a, uint32(o+172)))
	eO = *(*int32)(unsafe.Add(a, uint32(o+192)))
	aT = eO - aS
	bJ = aS
	aU = o + 4
	aV = o + 276
	aW = aS - eN
	goto X
Y:
	m.StepsLeft = b - 1
	Fn11569(m, aU, aV, aW, aT, N)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		p = aT
		q = N
		r = bJ
		s = aU
		t = aV
		u = aW
		v = aH
		w = 8
		goto a
	}
	goto b
Z:
	m.G0 = c + 48
	goto aa
}
func Fn12167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cH = Fn12168(m, l, p, f)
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
	Fn12169(m, l, d, ae)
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
	dR = Fn12170(m, l, f)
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
	c0 = Fn12168(m, l, E, f)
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
	dq = *(*int32)(unsafe.Add(a, _consts[59]))
	a5 = dq
	goto ay
az:
	b7 = 1
	m.StepsLeft = b - 1
	ds = Fn12575(m, 25392768, 33, b7, a5)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == b7 {
		goto aD
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn12422(m)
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
func Fn12220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	eu = Fn5715(m, 12)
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
	ey = Fn5715(m, 1024)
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
	eM = *(*int32)(unsafe.Add(a, _consts[88]))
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
	ab = 25167778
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
	e7 = Fn9434(m, ab, ac)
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
	fb = Fn7552(m, aZ, aY, aV)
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
	fq = Fn11590(m, y, r, C)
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
	fL = Fn4558(m)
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
	fO = *(*int32)(unsafe.Add(a, _consts[47]))
	if fO <= ct {
		a6 = 0
		goto h
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ct<<4)+uint32(_consts[48])))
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
	gl = Fn4505(m, af)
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
	gp = *(*int32)(unsafe.Add(a, _consts[47]))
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
	gq = *(*int32)(unsafe.Add(a, uint32(cC<<4)+uint32(_consts[48])))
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
	gW = *(*int32)(unsafe.Add(a, _consts[56]))
	bd = gW
	goto bM
bN:
	m.StepsLeft = b - 1
	gY = Fn9412(m, bd, aj, bb, bc)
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
	Fn5740(m, hc, hd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, r, 12)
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
	hf = *(*int32)(unsafe.Add(a, _consts[89]))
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
	hy = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = hy
	am = O + 8
	an = O
	goto bW
bX:
	m.StepsLeft = b - 1
	hA = Fn9506(m, am)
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
	hE = Fn7552(m, bi, ao, bf)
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
	hS = *(*int32)(unsafe.Add(a, _consts[90]))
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
	id = *(*int32)(unsafe.Add(a, _consts[56]))
	bm = id
	goto cb
cc:
	m.StepsLeft = b - 1
	ig = Fn9412(m, bm, ar, bk, bl)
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
	iu = Fn9884(m, 25246237, 5)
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
	Fn10596(m, au)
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
	iP = Fn10600(m, au, bo, av)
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
	i4 = *(*int32)(unsafe.Add(a, _consts[57]))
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
	jn = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = jn
	ay = R + 8
	az = R
	goto cu
cv:
	m.StepsLeft = b - 1
	jp = Fn9506(m, ay)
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
	jt = Fn7552(m, bx, aA, bu)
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
	jI = *(*int32)(unsafe.Add(a, _consts[91]))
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
	j1 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = j1
	aB = U + 8
	aC = U
	goto cH
cI:
	m.StepsLeft = b - 1
	j3 = Fn9506(m, aB)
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
	j7 = Fn7552(m, bF, aD, bC)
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
	kl = Fn9884(m, 25246237, 5)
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
	Fn10596(m, aF)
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
	kG = Fn10600(m, aF, bI, aG)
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
	kV = *(*int32)(unsafe.Add(a, _consts[92]))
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
	le = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = le
	aJ = V + 8
	aK = V
	goto c3
c4:
	m.StepsLeft = b - 1
	lg = Fn9506(m, aJ)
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
	lk = Fn7552(m, bR, aL, bO)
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
	lz = *(*int32)(unsafe.Add(a, _consts[51]))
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
	lS = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = lS
	aM = W + 8
	aN = W
	goto dg
dh:
	m.StepsLeft = b - 1
	lU = Fn9506(m, aM)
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
	lY = Fn7552(m, b1, aO, bY)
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
func Fn12512(m *base.Module, l0 float64, l1 int32) int32 {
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
	v = Fn12511(m, c+16, c, int32(uint32(d)>>20)-1046, u, 1)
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
