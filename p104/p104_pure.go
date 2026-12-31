package p104

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p94"
	"unsafe"
)

func Fn400(m *base.Module, l0 int32) int32 {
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
	aO = base.B2i32(C == 25603396)
	if C == 25603396 {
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
	Fn5123(m, P, 25603396)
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
	cg = Fn8668(m, aw, T, av)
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
	cy = Fn10885(m, c, F, be, U)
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
	cX = Fn8668(m, aC, Z, aB)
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
	df = Fn9997(m, 25224606, 3)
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
	dl = Fn10885(m, H, aa, bn, ab)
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
	dp = Fn10885(m, e, 43, bp, h)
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
	Fn5124(m, O, 25261644)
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
func Fn623(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c1, c2, c3, c4, c5, t, c6, c7, c8, c9, da, db, dc, dd, r int32
	var bz, B, bA, C, s, aT, D, de, df, dg, dh, di, dj, dk, d, dl int32
	var bB, bC, aU, e, dm, bD, E, dn, do, dp, dq, dr, J, ds, dt, du int32
	var dv, dw, bE, bF, bG, aV, aj, dx, dy, dz, dA, dB, dC, dD, ak, dE int32
	var dF, bH, dG, dH, K, al, am, dI, bI, dJ, bJ, dK, dL, aW, dM, an int32
	var dN, bK, ao, dO, dP, bL, dQ, L, dR, bM, bN, aX, aY, dS, dT, dU int32
	var bO, dV, bP, dW, aZ, a0, a1, a2, dX, dY, dZ, d0, d1, d2, N, d3 int32
	var d4, d5, bQ, d6, c, d7, F, d8, d9, bR, bS, a3, O, G, ea, P int32
	var bT, a4, a5, a6, eb, bU, ec, ed, bV, bW, ee, ap, ef, bX, a7, Q int32
	var aq, f, eg, a8, eh, ei, ej, ek, el, R, em, en, eo, ep, S, q int32
	var bY, bZ, eq, er, es, et, eu, ev, ew, ar, ex, ey, b0, ez, as, H int32
	var eA, b1, b2, eB, eC, at, eD, eE, T, eF, eG, b3, eH, au, eI, b4 int32
	var b5, b6, eJ, eK, b7, b8, eL, a9, eM, eN, ba, bb, bc, eO, eP, eQ int32
	var eR, eS, eT, U, eU, eV, eW, eX, eY, b9, av, bd, eZ, ca, aw, cb int32
	var V, cc, e0, ax, ay, e1, e2, e3, e4, e5, W, z, u, e6, be, e7 int32
	var e8, e9, fa, fb, az, fc, fd, fe, ff, aA, bf, cd, ce, fg, fh, fi int32
	var fj, fk, fl, fm, cf, fn, fo, fp, bg, bh, fq, cg, fr, fs, ch, ft int32
	var fu, fv, fw, fx, fy, fz, aB, fA, fB, fC, ci, fD, y, fE, bi, fF int32
	var fG, fH, fI, fJ, aC, fK, fL, fM, fN, aD, bj, cj, ck, fO, fP, fQ int32
	var fR, fS, fT, fU, cl, fV, fW, fX, bk, bl, fY, cm, fZ, f0, cn, f1 int32
	var f2, f3, f4, f5, f6, f7, aE, f8, f9, ga, co, gb, aF, gc, cp, gd int32
	var ge, gf, gg, gh, cq, gi, gj, aG, cr, gk, gl, gm, gn, gp, gq, gr int32
	var cs, gs, gt, aH, aI, gu, ct, gv, gw, cu, gx, gy, gz, gA, gB, gC int32
	var gD, cv, gE, gF, gG, cw, gH, A, gI, gJ, gK, bm, gL, gM, X, cx int32
	var gN, gO, gP, cy, bn, gQ, gR, cz, cA, bo, Y, I, gS, Z, cB, bp int32
	var bq, br, gT, gU, gV, cC, aa, gW, gX, cD, bs, ab, ac, gY, gZ, g0 int32
	var g1, g2, g3, cE, g4, g5, aJ, aK, g6, g7, g8, g9, ha, hb, hc, cF int32
	var hd, he, hf, cG, hg, hh, hi, hj, hk, hl, hm, cH, hn, ho, hp, hq int32
	var hr, bt, cI, cJ, cK, cL, cM, hs, ad, ae, af, ag, ah, ht, hu, hv int32
	var aL, aM, aN, aO, aP, hw, cN, hx, hy, hz, hA, hB, hC, hD, cO, hE int32
	var hF, hG, hH, hI, hJ, hK, cP, hL, hM, bu, hN, cQ, cR, hO, hP, hQ int32
	var hR, hS, hT, hU, cS, hV, hW, hX, hY, hZ, h0, h1, cT, cU, cV, cW int32
	var cX, h2, h3, h4, g, h, i, j, k, l, n, h5, h6, h7, h8, h9 int32
	var ia, v, ib, ic, id int32
	var ie, w, ig, bv, ih, ii, aQ, ij, bw, bx, by, p, ik, il, aR, cY int64
	var cZ, ai, aS, c0, o int64
	x = 0
	c1 = m.G1
	if c1 == 2 {
		goto l
	}
	r = l0
	bz = x
	B = x
	bA = x
	C = x
	s = x
	w = 0
	aT = x
	D = x
m:
	de = m.G1
	if de == 2 {
		goto n
	}
	d = x
o:
	dl = m.G1
	if dl == 0 {
		goto p
	}
	aU = bz
	e = bA
q:
	dm = m.G1
	bD = 0
	if base.B2i32(dm == bD)|base.B2i32(d == bD) != 0 {
		goto r
	}
	c = aT
s:
	d7 = m.G1
	if d7 != 0 {
		goto t
	}
	F = base.B2i32(r == 0)
u:
	d8 = m.G1
	if d8 == 0 {
		goto v
	}
	a3 = F
	O = B
	G = C
w:
	ea = m.G1
	if ea == 0 {
		goto x
	}
	a5 = a3
	a6 = D
y:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
A:
	ed = m.G1
	if ed == 0 {
		goto B
	}
	bV = a5
	bW = a6
C:
	ee = m.G1
	if ee == 0 {
		goto D
	}
	Q = bV
	aq = O
	f = bW
E:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
G:
	eY = m.G1
	if eY == 0 {
		goto H
	}
	av = aq
	bd = G
	by = w
I:
	eZ = m.G1
	if av != 0 {
		goto J
	}
	ca = 1
K:
	if ca != 0 {
		goto L
	}
	cJ = Q
	cK = av
	cL = bd
	cM = s
	cZ = by
M:
	hs = m.G1
	if hs == 0 {
		goto N
	}
	ad = cJ
	ae = cK
	af = cL
	ag = cM
	ai = cZ
	ah = f
c:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(d == 11) != 0 {
		goto O
	}
P:
	hv = m.G1
	if hv == 0 {
		goto Q
	}
	aL = ad
	aM = ae
	aN = af
	aO = ag
	aS = ai
	aP = ah
g:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(d == 12) != 0 {
		goto R
	}
S:
	h1 = m.G1
	if h1 == 0 {
		goto T
	}
	cT = aL
	cU = aM
	cV = aN
	cW = aO
	c0 = aS
	cX = aP
U:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(d == 13) != 0 {
		goto V
	}
W:
	h4 = m.G1
	if h4 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 40
	c5 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	da = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ie = *(*int64)(unsafe.Add(a, uint32(t)+24))
	db = *(*int32)(unsafe.Add(a, uint32(t)+32))
	dc = *(*int32)(unsafe.Add(a, uint32(t)+36))
	dd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = c6
	bz = dd
	B = c7
	bA = c8
	C = c9
	s = da
	w = ie
	aT = db
	D = dc
	goto m
a:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = n
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = l
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 40
	m.StepsLeft = b
	return 0
n:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	d = dk
	goto o
p:
	bB = m.G0
	bC = bB - 32
	m.G0 = bC
	aU = bB
	e = bC
	goto q
r:
	E = 0
	dn = m.G1
	if dn == 2 {
		goto Y
	}
	bE = E
	bF = E
	bG = E
	aV = E
	aj = E
Z:
	dx = m.G1
	if dx == 2 {
		goto aa
	}
	ak = E
ab:
	dE = m.G1
	if dE == 0 {
		goto ac
	}
	K = bE
	al = bF
	am = bG
ad:
	dI = m.G1
	if al != 0 {
		goto ae
	}
	bI = 1
af:
	if bI != 0 {
		goto ag
	}
	an = K
ah:
	dN = m.G1
	if dN == 0 {
		goto ai
	}
	ao = al
aj:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ak == 1) != 0 {
		goto ak
	}
	L = an
al:
	dR = m.G1
	if dR == 0 {
		goto am
	}
	aX = ao
	aY = aj
an:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(ak == 2) != 0 {
		goto ao
	}
	bO = aV
ap:
	dV = m.G1
	if dV == 0 {
		goto aq
	}
ar:
	bP = L
as:
	dW = m.G1
	if dW == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d6 = m.G1
	if d6 == 1 {
		g = aU
		h = B
		i = C
		j = s
		o = w
		k = aT
		l = D
		n = 0
		goto a
	}
	c = bQ
	goto s
Y:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 20
	dr = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(J)))
	dt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	du = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bE = ds
	bF = dw
	bG = dt
	aV = dv
	aj = du
	goto Z
d:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = a2
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aZ
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aV
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 20
	bQ = 0
	goto h
aa:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ak = dD
	goto ab
ac:
	dF = m.G0
	bH = dF - 16
	m.G0 = bH
	dG = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	dH = Fn5802(m, 24)
	a = m.M
	b = m.StepsLeft
	K = dG
	al = base.B2i32(dH == 0)
	am = bH
	goto ad
ae:
	bI = dI
	goto af
ag:
	dJ = m.G1
	bJ = 0
	if base.B2i32(dJ == bJ)|base.B2i32(ak == bJ) != 0 {
		goto au
	}
	aW = K
av:
	dM = m.G1
	if dM == 0 {
		bP = aW
		goto as
	}
	an = aW
	goto ah
au:
	m.StepsLeft = b - 1
	dK = Fn5649(m, K, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		aZ = K
		a0 = al
		a1 = aj
		a2 = 0
		goto d
	}
	aW = dK
	goto av
ai:
	m.StepsLeft = b - 1
	bK = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bK
	ao = bK
	goto aj
ak:
	m.StepsLeft = b - 1
	dP = Fn5648(m, ao, an, 7, 24)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dQ = m.G1
	if dQ == bL {
		aZ = an
		a0 = ao
		a1 = aj
		a2 = bL
		goto d
	}
	L = dP
	goto al
am:
	bM = L + 20
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = L + 12
	*(*int64)(unsafe.Add(a, uint32(bN))) = 0
	aX = bM
	aY = bN
	goto an
ao:
	m.StepsLeft = b - 1
	dT = Fn5746(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		aZ = L
		a0 = aX
		a1 = aY
		a2 = 2
		goto d
	}
	bO = dT
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO
	goto ar
at:
	m.G0 = am + 16
	bQ = bP
	goto h
t:
	F = aU
	goto u
v:
	if F != 0 {
		ad = F
		ae = B
		af = C
		ag = s
		ai = w
		ah = D
		goto c
	}
	if r&3 != 0 {
		ad = F
		ae = B
		af = C
		ag = s
		ai = w
		ah = D
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if d9&31 != 12 {
		ad = F
		ae = B
		af = C
		ag = s
		ai = w
		ah = D
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bS = bR & -2
	a3 = bS
	O = bS
	G = bR
	goto w
x:
	P = a3
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = base.B2i32(P == 25615092)
	if P == 25615092 {
		bV = P
		bW = bT
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+52))
	if a4 != 0 {
		P = a4
		goto aw
	}
	a5 = a4
	a6 = bT
	goto y
z:
	m.StepsLeft = b - 1
	Fn5123(m, O, 25615092)
	a = m.M
	b = m.StepsLeft
	bU = 1
	ec = m.G1
	if ec == bU {
		g = a5
		h = O
		i = G
		j = s
		o = w
		k = c
		l = a6
		n = bU
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ap = r + 20
	if G&1 != 0 {
		goto ax
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ap)))
	bX = ef
ay:
	a7 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if a7 == 0 {
		aL = a7
		aM = O
		aN = G
		aO = s
		aS = w
		aP = ap
		goto g
	}
	Q = a7
	aq = e + 16
	f = ap
	goto E
ax:
	bX = ap
	goto ay
F:
	a8 = 0
	eh = m.G1
	if eh == 2 {
		goto az
	}
	S = aq
	q = Q
	bY = a8
	bZ = a8
	bv = 0
aA:
	eq = m.G1
	if eq == 2 {
		goto aB
	}
	ar = a8
aC:
	ex = m.G1
	if ex == 0 {
		goto aD
	}
	as = bY
	H = bZ
aE:
	eA = m.G1
	b1 = 0
	if base.B2i32(eA == b1)|base.B2i32(ar == b1) != 0 {
		goto aF
	}
	aQ = bv
aG:
	eC = m.G1
	if eC != 0 {
		goto aH
	}
	at = base.B2i32(aQ < 0)
aI:
	eD = m.G1
	if eD == 0 {
		goto aJ
	}
	T = at
aK:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(ar == 1) != 0 {
		goto aL
	}
	au = H
aM:
	eI = m.G1
	b4 = 0
	if base.B2i32(eI == b4)&base.B2i32(b4 <= au) != 0 {
		b7 = T
		b8 = au
		goto aN
	}
	b5 = T
	b6 = au
aO:
	eJ = m.G1
	if eJ == 0 {
		goto aP
	}
	b7 = b5
	b8 = b6
aN:
	eL = m.G1
	if eL == 0 {
		goto aQ
	}
aR:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ar == 2) != 0 {
		goto aS
	}
b:
	eX = m.G1
	if eX == 1 {
		g = Q
		h = aq
		i = G
		j = s
		o = w
		k = c
		l = f
		n = 2
		goto a
	}
	goto G
az:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 24
	el = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(R)))
	en = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ig = *(*int64)(unsafe.Add(a, uint32(R)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = em
	q = ep
	bY = en
	bZ = eo
	bv = ig
	goto aA
e:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = bc
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(U))) = S
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bb
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = bw
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 24
	goto b
aB:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ar = ew
	goto aC
aD:
	if q != 0 {
		b0 = q + 44
		base.MemoryFill(m, b0, int32(0), int32(1024))
		ez = *(*int32)(unsafe.Add(a, uint32(q)+4))
		as = ez
		H = b0
		goto aE
	}
	m.StepsLeft = b - 1
	ey = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ey))) = 28
	ih = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(S))) = ih
	goto b
aF:
	b2 = 0
	m.StepsLeft = b - 1
	ii = Fn12487(m, as, 0, b2)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		ba = as
		bb = H
		bw = bv
		bc = b2
		goto e
	}
	aQ = ii
	goto aG
aH:
	at = as
	goto aI
aJ:
	if at != 0 {
		b5 = at
		b6 = H
		goto aO
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	T = eE
	goto aK
aL:
	m.StepsLeft = b - 1
	eG = Fn12490(m, T, H, 1024)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	eH = m.G1
	if eH == b3 {
		ba = T
		bb = H
		bw = aQ
		bc = b3
		goto e
	}
	au = eG
	goto aM
aP:
	ij = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(S))) = ij
	eK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eK | 2
	goto b
aQ:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a9
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn261(m, S, q)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		ba = b7
		bb = b8
		bw = aQ
		bc = 2
		goto e
	}
	goto b
H:
	bx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bx
	b9 = base.I32_wrap_i64(bx)
	av = base.B2i32(b9 == 0)
	bd = b9
	by = bx
	goto I
J:
	ca = eZ
	goto K
L:
	aw = Q
	cb = av
	V = bd
	cc = s
	p = by
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = m.G1
	if e0 == 0 {
		goto aU
	}
	ax = cb
	ay = cc
aV:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 3) != 0 {
		goto aW
	}
aX:
	e3 = m.G1
	if e3 == 0 {
		goto aY
	}
	W = aw
	z = ax
	u = ay
aZ:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 4) != 0 {
		goto a0
	}
	y = V
a1:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 5) != 0 {
		goto a2
	}
	aF = W
a3:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(d == 6) != 0 {
		goto a4
	}
	A = aF
a5:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(d == 7) != 0 {
		goto a6
	}
	bm = z
a7:
	gL = m.G1
	gM = m.G1
	if gM != 0 {
		goto a8
	}
	X = base.B2i32(bm&-3 == 0)
a9:
	if X != 0 {
		goto ba
	}
	cx = 1
bb:
	if cx != 0 {
		goto bc
	}
	bn = A
bd:
	gQ = m.G1
	if gQ == 0 {
		goto be
	}
	bo = bn
	Y = X
	I = y
bf:
	gS = m.G1
	if gS == 0 {
		goto bg
	}
	bq = bo
	br = u
bh:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(d == 9) != 0 {
		goto bi
	}
bj:
	gV = m.G1
	if gV == 0 {
		goto bk
	}
	cC = bq
	aa = br
bl:
	gW = m.G1
	if gW == 0 {
		goto bm
	}
	ab = cC
	ac = Y
bn:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 10) != 0 {
		goto bo
	}
bp:
	hr = m.G1
	if hr == 0 {
		goto bq
	}
	cI = I
	cY = p
br:
	cJ = ab
	cK = ac
	cL = cI
	cM = aa
	cZ = cY
	goto M
aU:
	ik = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ik
	ax = e + 16
	ay = e + 8
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn256(m, ax, aw, ay)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		g = aw
		h = ax
		i = V
		j = ay
		o = p
		k = c
		l = f
		n = 3
		goto a
	}
	goto aX
aY:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = e5
	z = e4
	u = base.I32_wrap_i64(int64(uint64(p) >> 32))
	goto aZ
a0:
	be = 0
	e7 = m.G1
	if e7 == 2 {
		goto bs
	}
	aA = V
	bf = u
	cd = be
	ce = be
bt:
	fg = m.G1
	if fg == 2 {
		goto bu
	}
	cf = be
bv:
	fn = m.G1
	if fn == 0 {
		goto bw
	}
	bg = cd
	bh = ce
bx:
	fq = m.G1
	cg = 0
	if base.B2i32(fq == cg)|base.B2i32(cf == cg) != 0 {
		goto by
	}
	ch = aA
bz:
	ft = m.G1
	if ft == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fD = m.G1
	if fD == 1 {
		g = W
		h = z
		i = V
		j = u
		o = p
		k = c
		l = f
		n = 4
		goto a
	}
	y = ci
	goto a1
bs:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(az)))
	fd = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = fc
	bf = fd
	cd = ff
	ce = fe
	goto bt
bB:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bg
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	ci = 0
	goto i
bu:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cf = fm
	goto bv
bw:
	fo = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	fp = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	bg = fo
	bh = fp
	goto bx
by:
	m.StepsLeft = b - 1
	fr = Fn9524(m, bg, aA, bf, bh)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bB
	}
	ch = fr
	goto bz
bA:
	ci = ch
	goto i
a2:
	bi = 0
	fF = m.G1
	if fF == 2 {
		goto bC
	}
	aD = z
	bj = W
	cj = bi
	ck = bi
bD:
	fO = m.G1
	if fO == 2 {
		goto bE
	}
	cl = bi
bF:
	fV = m.G1
	if fV == 0 {
		goto bG
	}
	bk = cj
	bl = ck
bH:
	fY = m.G1
	cm = 0
	if base.B2i32(fY == cm)|base.B2i32(cl == cm) != 0 {
		goto bI
	}
	cn = aD
bJ:
	f1 = m.G1
	if f1 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gb = m.G1
	if gb == 1 {
		g = W
		h = z
		i = y
		j = u
		o = p
		k = c
		l = f
		n = 5
		goto a
	}
	aF = co
	goto a3
bC:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(aC)))
	fL = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = fK
	bj = fL
	cj = fN
	ck = fM
	goto bD
bL:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bk
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	co = 0
	goto j
bE:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	cl = fU
	goto bF
bG:
	fW = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	fX = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	bk = fW
	bl = fX
	goto bH
bI:
	m.StepsLeft = b - 1
	fZ = Fn9524(m, bk, aD, bj, bl)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bL
	}
	cn = fZ
	goto bJ
bK:
	co = cn
	goto j
a4:
	cp = 0
	gd = m.G1
	if gd == 2 {
		goto bM
	}
	aG = aF
	cr = cp
bN:
	gk = m.G1
	if gk == 2 {
		goto bO
	}
	cs = cp
bP:
	gs = m.G1
	if gs == 0 {
		goto bQ
	}
	aI = cr
bR:
	gu = m.G1
	ct = 0
	if base.B2i32(gu == ct)|base.B2i32(cs == ct) != 0 {
		goto bS
	}
	cu = aG
bT:
	gx = m.G1
	if gx == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gH = m.G1
	if gH == 1 {
		g = aF
		h = z
		i = y
		j = u
		o = p
		k = c
		l = f
		n = 6
		goto a
	}
	A = cw
	goto a5
bM:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 8
	gh = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(cq)))
	gj = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	aG = gi
	cr = gj
	goto bN
bV:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aG
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = aI
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	cw = 0
	goto k
bO:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cs = gr
	goto bP
bQ:
	gt = m.G0
	aH = gt - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH))) = y
	aI = aH
	goto bR
bS:
	m.StepsLeft = b - 1
	gv = Fn4013(m, 2, aI)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bV
	}
	cu = gv
	goto bT
bU:
	m.G0 = aI + 16
	cw = cu
	goto k
a6:
	m.StepsLeft = b - 1
	gJ = Fn11084(m, A)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		g = A
		h = z
		i = y
		j = u
		o = p
		k = c
		l = f
		n = 7
		goto a
	}
	bm = gJ
	goto a7
a8:
	X = bm
	goto a9
ba:
	cx = gL
	goto bb
bc:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(d == 8) != 0 {
		goto bW
	}
	cy = A
bX:
	bn = cy
	goto bd
bW:
	m.StepsLeft = b - 1
	gO = Fn4031(m, c, A)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		g = A
		h = X
		i = y
		j = u
		o = p
		k = c
		l = f
		n = 8
		goto a
	}
	cy = gO
	goto bX
be:
	gR = *(*int32)(unsafe.Add(a, uint32(r)))
	if gR&31 != 12 {
		cT = bn
		cU = X
		cV = y
		cW = u
		c0 = p
		cX = f
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cA = cz & -2
	bo = cA
	Y = cA
	I = cz
	goto bf
bg:
	Z = bo
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = base.B2i32(Z == 25615092)
	if Z == 25615092 {
		cC = Z
		aa = cB
		goto bl
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if bp != 0 {
		Z = bp
		goto bY
	}
	bq = bp
	br = cB
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5123(m, Y, 25615092)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		g = bq
		h = Y
		i = I
		j = br
		o = p
		k = c
		l = f
		n = 9
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if I&1 != 0 {
		goto bZ
	}
	gX = *(*int32)(unsafe.Add(a, uint32(f)))
	cD = gX
b0:
	bs = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if bs == 0 {
		aL = bs
		aM = Y
		aN = I
		aO = aa
		aS = p
		aP = f
		goto g
	}
	ab = bs
	ac = e + 16
	goto bn
bZ:
	cD = f
	goto b0
bo:
	gZ = m.G1
	if gZ == 2 {
		goto b1
	}
	aJ = ac
	aK = ab
b2:
	g6 = m.G1
	if g6 == 2 {
		goto b3
	}
	cF = 0
b4:
	hd = m.G1
	if hd|aK == 0 {
		goto b5
	}
	hf = m.G1
	cG = 0
	if base.B2i32(hf == cG)|base.B2i32(cF == cG) != 0 {
		goto b6
	}
f:
	hq = m.G1
	if hq == 1 {
		g = ab
		h = ac
		i = I
		j = aa
		o = p
		k = c
		l = f
		n = 10
		goto a
	}
	goto bp
b1:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 8
	g3 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(cE)))
	g5 = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	aJ = g4
	aK = g5
	goto b2
b7:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = 0
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aJ
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = aK
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 8
	goto f
b3:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	cF = hc
	goto b4
b5:
	m.StepsLeft = b - 1
	he = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(he))) = 28
	il = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = il
	goto f
b6:
	m.StepsLeft = b - 1
	Fn261(m, aJ, aK)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		goto b7
	}
	goto f
bq:
	aR = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aR
	bt = base.I32_wrap_i64(aR)
	if bt != 0 {
		aw = ab
		cb = ac
		V = bt
		cc = aa
		p = aR
		goto aT
	}
	cI = bt
	cY = aR
	goto br
N:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
O:
	m.StepsLeft = b - 1
	Fn5124(m, r, 25238146)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		g = ad
		h = ae
		i = af
		j = ag
		o = ai
		k = c
		l = ah
		n = 11
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cN = 0
	hx = m.G1
	if hx == 2 {
		goto b8
	}
	cO = cN
b9:
	hE = m.G1
	if hE == 2 {
		goto ca
	}
	cP = cN
cb:
	hL = m.G1
	if hL == 0 {
		goto cc
	}
	bu = cO
cd:
	hN = m.G1
	cQ = 0
	if base.B2i32(hN == cQ)|base.B2i32(cP == cQ) != 0 {
		goto ce
	}
cf:
	hP = m.G1
	if hP == 0 {
		goto cg
	}
ch:
	h0 = m.G1
	if h0 == 1 {
		g = aL
		h = aM
		i = aN
		j = aO
		o = aS
		k = c
		l = aP
		n = 12
		goto a
	}
	goto S
b8:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	cO = hD
	goto b9
ci:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = cR
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	cS = 4
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + cS
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = bu
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + cS
	goto ch
ca:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	cP = hK
	goto cb
cc:
	hM = *(*int32)(unsafe.Add(a, _consts[7]))
	bu = hM
	goto cd
ce:
	cR = 0
	m.StepsLeft = b - 1
	Fn5083(m, bu, 25270122, cR)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		goto ci
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn5124(m, r, 25238146)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		g = cT
		h = cU
		i = cV
		j = cW
		o = c0
		k = c
		l = cX
		n = 13
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bx = Fn7454(m, N)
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
	Fn650(m, O, g, 0, ag)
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
	bH = Fn651(m, P)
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
	if R == 25615168 {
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
	Fn5123(m, n, 25615168)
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
	b0 = Fn749(m, c, ac, f)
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
	b5 = Fn741(m, d)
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
	b9 = Fn695(m, J)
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
	ct = Fn10851(m, aa, au, av)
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
	Fn5257(m, ax)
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
	Fn5124(m, ab, 25242190)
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
func Fn1310(m *base.Module, l0 int32) {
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
	Fn7989(m, c, 25355223, y)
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
	bx = Fn5845(m, z, L, 4, s)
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
	Fn7989(m, c, 25355223, B)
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
	bN = Fn5845(m, C, S, 4, t)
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
	Fn7989(m, c, 25355223, E)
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
	b3 = Fn5845(m, F, Y, 4, u)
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
	Fn7989(m, c, 25355223, d)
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
	cj = Fn5845(m, G, ak, 4, v)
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
func Fn1461(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bg, b, A, ap, bh, B, aq, ar, bi, g, s, h, C, S, D, t int32
	var bj, T, as, U, bk, bl, i, bm, bn, bo, bp, bq, br, bs, bt, j int32
	var E, V, W, at, bu, bv, bw, au, av, aw, bx, ax, by, ay, az, aA int32
	var bz, X, bA, bB, aB, aC, aD, aE, bC, bD, bE, aF, u, bF, bG, bH int32
	var bI, bJ, aG, bK, aH, bL, F, bM, aI, aJ, aK, bN, aL, aM, bO, G int32
	var aN, Y, aO, bP, Z, aP, aa, aQ, ab, bQ, bR, z, bS, bT, aR, bU int32
	var bV, ac, bW, bX, ad, aS, bY, aT, bZ, k, v, l, H, ae, I, w int32
	var b0, af, aU, ag, b1, b2, n, b3, b4, b5, b6, b7, b8, b9, ca, o int32
	var J, ah, ai, aV, cb, cc, cd, aW, aX, aY, ce, aZ, cf, d, cg, ch int32
	var K, ci, L, a0, cj, a1, a2, N, a3, O, ck, cl, e, a4, cm, p int32
	var x, P, aj, Q, y, cn, ak, a5, al, co, cp, q, cq, cr, cs, ct int32
	var cu, cv, cw, cx, r, R, am, an, a6, cy, cz, cA, a7, a8, a9, cB int32
	var ba, cC, f, cD, ao int32
	var bb, bc, cE, cF, cG, cH, cI, bd, cJ, be, cK, cL, cM, cN, cO, cP int64
	var bf, cQ, cR, cS, cT, cU, cV int64
	bg = m.G0
	b = bg - 80
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ap = A - 24
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bh != 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if bL != 0 {
		K = 0
		goto b
	}
	F = l0 + 112
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if bM == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	cJ = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aK <= aL {
		K = 1
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if aM == bO {
		goto l
	}
	ad = aM
	aS = aL
m:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ad + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = aK
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	cK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cK
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aT == bZ {
		goto n
	}
	d = aT
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	cg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cg
	cL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = cO
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	K = base.B2i32(ch == 0)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = K
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = ci + L
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = a0 + L
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cj - L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = l0 + 112
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if 0 <= base.I32_extend8_s(N) {
		O = L
		goto c
	}
	if N&224 == 192 {
		O = 2
		goto c
	}
	if N&240 == 224 {
		O = 3
		goto c
	}
	if N&248 == 240 {
		goto p
	}
	a3 = 0
q:
	O = a3
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = O + a2
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	cQ = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cl = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cl
	cR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cR
	e = l0 + 148
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if a4 == cm {
		goto r
	}
	f = a4
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 40
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
	cS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = cV
	cD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cD
	ao = 1
d:
	m.G0 = b + 80
	m.StepsLeft = c
	return ao
a:
	ao = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
j:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	B = A - 12
	bc = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bc
	aq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ar == bi {
		goto u
	}
	ay = ar
v:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aA = 40
	bz = base.I32_div_s(ay-az, aA)
	X = A - 16
	bA = *(*int32)(unsafe.Add(a, uint32(X)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aB = bA - bB
	aC = (bz - aB) * aA
	if aC != 0 {
		goto w
	}
x:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	aF = 40
	u = bC + (bD-bE)*aF
	cE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = cH
	bF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(u))) = 16
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bG + aF
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	bI = *(*int32)(unsafe.Add(a, uint32(A-4)))
	cI = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	aG = 8
	m.StepsLeft = c - 1
	bK = Fn1470(m, l0, bI, bH, aG, b+aG)
	a = m.M
	c = m.StepsLeft
	if bK == 0 {
		goto a
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = aH
	K = aH
	goto b
u:
	g = l0 + 136
	s = l0 + 144
	h = l0 + 148
	C = l0 + 140
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != bj {
		j = S
		E = t
		V = D
		goto f
	}
	if S != D {
		j = S
		E = t
		V = D
		goto f
	}
	T = 1
	as = (D - t) << (uint(T) % 32)
	if uint32(as) <= uint32(T) {
		goto y
	}
	U = as
z:
	if t != 0 {
		goto A
	}
	m.StepsLeft = c - 1
	bl = Fn12741(m, U)
	a = m.M
	c = m.StepsLeft
	i = bl
B:
	if i == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i + (bm - bn)
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + (bo - bp)
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i + (bq-br)<<1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	j = bs
	E = i
	V = bt
f:
	if j == V {
		goto D
	}
E:
	ax = 1
F:
	if ax == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = by
	goto v
y:
	U = T
	goto z
A:
	m.StepsLeft = c - 1
	bk = Fn12747(m, t, U)
	a = m.M
	c = m.StepsLeft
	i = bk
	goto B
C:
	ax = 0
	goto F
D:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if j == W {
		goto G
	}
	at = j - W
	if at != 0 {
		goto H
	}
I:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	au = bv
	av = bu
	aw = bw
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = aw - au + av
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	goto E
G:
	au = j
	av = E
	aw = j
	goto J
H:
	base.MemoryCopy(m, E, W, at)
	goto I
w:
	aD = 40
	aE = az + aB*aD
	base.MemoryCopy(m, aE+aD, aE, aC)
	goto x
k:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25173910
	bd = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bd
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aJ
	ao = aI
	goto d
l:
	G = l0 + 160
	aN = l0 + 168
	Y = l0 + 164
	aO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	aP = bP - Z
	if 1073741822 < aP {
		ac = aO
		goto g
	}
	aa = 1
	aQ = aP << (uint(aa) % 32)
	if uint32(aQ) <= uint32(aa) {
		goto K
	}
	ab = aQ
L:
	if Z != 0 {
		goto M
	}
	m.StepsLeft = c - 1
	bR = Fn12741(m, ab)
	a = m.M
	c = m.StepsLeft
	z = bR
N:
	if z == 0 {
		ac = aO
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aN)))
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = z + (bS - bT)
	aR = 1
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z + (bU-bV)<<(uint(aR)%32)
	*(*int32)(unsafe.Add(a, uint32(G))) = z
	ac = aR
g:
	if ac == 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ad = bX
	aS = bW
	goto m
K:
	ab = aa
	goto L
M:
	m.StepsLeft = c - 1
	bQ = Fn12747(m, Z, ab)
	a = m.M
	c = m.StepsLeft
	z = bQ
	goto N
n:
	k = l0 + 136
	v = l0 + 144
	l = l0 + 148
	H = l0 + 140
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != b0 {
		o = ae
		J = w
		ah = I
		goto h
	}
	if ae != I {
		o = ae
		J = w
		ah = I
		goto h
	}
	af = 1
	aU = (I - w) << (uint(af) % 32)
	if uint32(aU) <= uint32(af) {
		goto O
	}
	ag = aU
P:
	if w != 0 {
		goto Q
	}
	m.StepsLeft = c - 1
	b2 = Fn12741(m, ag)
	a = m.M
	c = m.StepsLeft
	n = b2
R:
	if n == 0 {
		goto S
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n + (b3 - b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + (b5 - b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(H))) = n + (b7-b8)<<1
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	o = b9
	J = n
	ah = ca
h:
	if o == ah {
		goto T
	}
U:
	aZ = 1
V:
	if aZ == 0 {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	d = cf
	goto o
O:
	ag = af
	goto P
Q:
	m.StepsLeft = c - 1
	b1 = Fn12747(m, w, ag)
	a = m.M
	c = m.StepsLeft
	n = b1
	goto R
S:
	aZ = 0
	goto V
T:
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if o == ai {
		goto W
	}
	aV = o - ai
	if aV != 0 {
		goto X
	}
Y:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = cc
	aX = cb
	aY = cd
Z:
	*(*int32)(unsafe.Add(a, uint32(l))) = aY - aW + aX
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ce
	goto U
W:
	aW = o
	aX = J
	aY = o
	goto Z
X:
	base.MemoryCopy(m, J, ai, aV)
	goto Y
p:
	a3 = 4
	goto q
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
r:
	p = l0 + 136
	x = l0 + 144
	P = l0 + 140
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != cn {
		r = aj
		R = y
		am = Q
		goto i
	}
	if aj != Q {
		r = aj
		R = y
		am = Q
		goto i
	}
	ak = 1
	a5 = (Q - y) << (uint(ak) % 32)
	if uint32(a5) <= uint32(ak) {
		goto ab
	}
	al = a5
ac:
	if y != 0 {
		goto ad
	}
	m.StepsLeft = c - 1
	cp = Fn12741(m, al)
	a = m.M
	c = m.StepsLeft
	q = cp
ae:
	if q == 0 {
		goto af
	}
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(x))) = q + (cq - cr)
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + (cs - ct)
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(P))) = q + (cu-cv)<<1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	cw = *(*int32)(unsafe.Add(a, uint32(P)))
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	r = cw
	R = q
	am = cx
i:
	if r == am {
		goto ag
	}
ah:
	ba = 1
ai:
	if ba == 0 {
		goto aa
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	f = cC
	goto s
ab:
	al = ak
	goto ac
ad:
	m.StepsLeft = c - 1
	co = Fn12747(m, y, al)
	a = m.M
	c = m.StepsLeft
	q = co
	goto ae
af:
	ba = 0
	goto ai
ag:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if r == an {
		goto aj
	}
	a6 = r - an
	if a6 != 0 {
		goto ak
	}
al:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = cz
	a8 = cy
	a9 = cA
am:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 - a7 + a8
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	goto ah
aj:
	a7 = r
	a8 = R
	a9 = r
	goto am
ak:
	base.MemoryCopy(m, R, an, a6)
	goto al
}
func Fn1484(m *base.Module, l0 int32, l1 int32) int32 {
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
				a4 = 25742640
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
		a8 = 25742640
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
func Fn1783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var V, aO, aP, aQ, aR, aS, g, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, c, A, W, i, l, B, C, X, am, an, a3, a4, a5, a6, a7 int32
	var a8, a9, n, ba, x, Y, bb, bc, j, ao, ap, aq, ar, bd, as, at int32
	var au, D, av, Z, aa, be, k, E, y, F, G, H, ab, bf, aw, ax int32
	var bg, bh, b, bi, ay, ac, ad, ae, bj, bk, bl, I, J, o, bm, bn int32
	var az, bo, af, bp, bq, br, bs, K, L, N, bt, aA, bu, bv, ag, bw int32
	var bx, by, bz, O, P, z, bA, bB, bC, ah, bD, aB, bE, bF, Q, R int32
	var S, bG, aC, bH, bI, p, bJ, aD, bK, ai, T, bL, bM, bN, aE, aj int32
	var bO, bP, bQ, aF, bR, ak, aG, bS, bT, aH, aI, e, bU, aJ, bV, al int32
	var aK, bW, aL, bX, U, bY, bZ, b0, b1, aM, f, b2, q, r, s, t int32
	var u, v, w, b3, b4, b5, b6, b7, b8, h, b9, ca, cb int32
	var aN int64
	V = 0
	aO = m.G1
	if aO == 2 {
		goto d
	}
	c = l0
	A = l1
	W = l2
	i = l3
	l = l4
	B = l5
	C = l6
	X = l7
	am = V
	an = V
e:
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	n = V
g:
	ba = m.G1
	if ba == 0 {
		goto h
	}
	x = am
	Y = an
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	k = A
	E = W
	y = i
	F = C
	G = X
	H = x
	ab = Y
k:
	bf = m.G1
	aw = 0
	if base.B2i32(bf == aw)|base.B2i32(n == aw) != 0 {
		goto l
	}
	b = F
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	I = E
	J = y
	o = H
o:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	af = I
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	K = af
	L = J
	N = G
s:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
	ag = K
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	O = ag
	P = L
	z = N
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 3) != 0 {
		goto x
	}
	ah = o
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	Q = O
	R = P
	S = ah
A:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(n == 4) != 0 {
		goto B
	}
	p = S
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	ai = Q
	T = R
E:
	bL = m.G1
	if bL == 0 {
		goto F
	}
	aj = k
G:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(n == 5) != 0 {
		goto H
	}
	aF = c
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
	ak = aF
	aG = aj
K:
	bS = m.G1
	if bS == 0 {
		goto L
	}
	aM = p
M:
	f = aM
a:
	b2 = m.G1
	if b2 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 40
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aT
	A = a2
	W = aU
	i = aV
	l = aW
	B = aX
	C = aY
	X = aZ
	am = a0
	an = a1
	goto e
b:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = w
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ab
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 40
	m.StepsLeft = d
	return 0
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	n = a9
	goto g
h:
	x = -6
	Y = base.B2i32(C == 0)
	goto i
j:
	if Y != 0 {
		f = x
		goto a
	}
	if X != 56 {
		f = x
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bc != 49 {
		f = x
		goto a
	}
	j = -2
	if c == 0 {
		f = j
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ap == ao {
		goto O
	}
	ar = ap
P:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bd == 0 {
		goto Q
	}
R:
	if i < 0 {
		goto S
	}
	if uint32(i) < 16 {
		goto T
	}
	at = 2
	au = i - 16
U:
	D = au
	av = at
	Z = 1
V:
	if 4 < uint32(B) {
		f = j
		goto a
	}
	if A == -1 {
		goto W
	}
	aa = A
X:
	if 9 < uint32(aa) {
		f = j
		goto a
	}
	if W != 8 {
		f = j
		goto a
	}
	if uint32(l-10) < 4294967287 {
		f = j
		goto a
	}
	if uint32(D-16) < 4294967288 {
		f = j
		goto a
	}
	if Z&base.B2i32(D == 8) != 0 {
		f = j
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	k = aa
	E = be
	y = D
	F = ar
	G = Z
	H = -4
	ab = av
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aq = 1120
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	ar = aq
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1121
	goto R
S:
	if uint32(i) < 4294967281 {
		f = j
		goto a
	}
	as = 0
	at = as
	au = as - i
	goto U
T:
	D = i
	av = 1
	Z = 0
	goto V
W:
	aa = 6
	goto X
l:
	ax = 1
	m.StepsLeft = d - 1
	bg = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, E, ax, 5828)
	a = m.M
	d = m.StepsLeft
	bh = m.G1
	if bh == ax {
		q = k
		r = E
		s = y
		t = F
		u = G
		v = H
		w = 0
		goto b
	}
	b = bg
	goto m
n:
	if b == 0 {
		f = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l + 7
	ay = int32(128) << (uint(l) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	if y == 8 {
		goto Y
	}
	ac = y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay - ad
	ae = ad << (uint(ac) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	bj = base.I32_div_u_s((l+9)&255, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae - ad
	bk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	I = bl
	J = bk
	o = ae
	goto o
Y:
	ac = 9
	goto Z
p:
	m.StepsLeft = d - 1
	bn = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, I, o, 2)
	a = m.M
	d = m.StepsLeft
	az = 1
	bo = m.G1
	if bo == az {
		q = k
		r = I
		s = J
		t = b
		u = G
		v = o
		w = az
		goto b
	}
	af = bn
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	K = bs
	L = bq
	N = br
	goto s
t:
	aA = 2
	m.StepsLeft = d - 1
	bu = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, L, aA)
	a = m.M
	d = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		q = k
		r = K
		s = L
		t = b
		u = N
		v = o
		w = aA
		goto b
	}
	ag = bu
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	O = bz
	P = bx
	z = by
	goto w
x:
	m.StepsLeft = d - 1
	bB = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, O, P, 2)
	a = m.M
	d = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		q = k
		r = O
		s = P
		t = b
		u = z
		v = o
		w = 3
		goto b
	}
	ah = bB
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	aB = int32(64) << (uint(l) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aB
	bE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Q = bF
	R = bE
	S = aB
	goto A
B:
	aC = 4
	m.StepsLeft = d - 1
	bH = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, Q, S, aC)
	a = m.M
	d = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		q = k
		r = Q
		s = R
		t = b
		u = z
		v = S
		w = aC
		goto b
	}
	p = bH
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD << 2
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = base.B2i32(bK == 0)
	T = aD
	goto E
F:
	if ai != 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bN == 0 {
		goto c
	}
	if p != 0 {
		ak = c
		aG = k
		goto K
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	aE = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	aj = aE
	goto G
H:
	m.StepsLeft = d - 1
	bP = Fn1784(m, c)
	a = m.M
	d = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		q = aj
		r = ai
		s = T
		t = b
		u = z
		v = p
		w = 5
		goto b
	}
	aF = bP
	goto I
J:
	m.StepsLeft = d
	return -4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	bT = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = T + p
	aH = 3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = T*aH - aH
	m.StepsLeft = d - 1
	aI = Fn1786(m, ak)
	a = m.M
	d = m.StepsLeft
	if aI == 0 {
		goto aa
	}
ab:
	aM = aI
	goto M
aa:
	e = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bU << (uint(aJ) % 32)
	bV = *(*int32)(unsafe.Add(a, uint32(e)+76))
	al = bV<<(uint(aJ)%32) - 2
	aK = *(*int32)(unsafe.Add(a, uint32(e)+68))
	bW = 0
	*(*uint16)(unsafe.Add(a, uint32(al+aK))) = uint16(bW)
	if al != 0 {
		goto ac
	}
ad:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = aL
	aN = 8589934592
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = aN
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aL
	bX = *(*int32)(unsafe.Add(a, uint32(e)+132))
	U = bX * 12
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[15]))))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = bY
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[16]))))
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = bZ
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[17]))))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = b0
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[18]))))
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = b1
	goto ab
ac:
	base.MemoryFill(m, aK, int32(0), al)
	goto ad
N:
	m.StepsLeft = d
	return f
}
func Fn1913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bU, bV, bW, bX, bY, s, bZ, b0, b1, b2, b3, b4, b5, g, d int32
	var aS, aT, H, ah, A, b6, b7, b8, b9, ca, cb, cc, h, cd, ce, aU int32
	var ai, b, cf, aV, cg, I, J, ch, aW, aX, ci, cj, ck, cl, cm, cn int32
	var co, r, cp, cq, cr, cs, ct, cu, cv, aY, cw, aZ, cx, cy, cz, a0 int32
	var cA, cB, a1, a2, cC, cD, cE, cF, cG, cH, a3, cI, cJ, cK, cL, cM int32
	var a4, cN, B, cO, aj, cP, cQ, cR, K, C, D, cS, cT, a5, cU, ak int32
	var cV, L, a6, a7, a8, a9, ba, bb, bc, bd, al, e, f, i, t, cW int32
	var cX, N, cY, am, cZ, c0, c1, c2, c3, be, c4, c5, O, bf, c6, c7 int32
	var c8, c9, da, db, dc, bg, dd, bh, u, bi, de, df, dg, bj, dh, di int32
	var an, dj, bk, dk, dl, dm, dn, do, dp, dq, bl, dr, ds, dt, bm, du int32
	var ao, dv, dw, ap, dx, dy, dz, dA, dB, bn, dC, dD, bo, aq, dE, dF int32
	var dG, dH, dI, dJ, dK, bp, dL, dM, ar, dN, bq, dO, dP, P, dQ, br int32
	var dR, dS, as, at, dT, dU, dV, dW, dX, dY, bs, dZ, d0, d1, bt, d2 int32
	var au, d3, bu, av, d4, aw, d5, d6, d7, d8, d9, bv, ea, eb, bw, bx int32
	var ec, ed, ee, ef, eg, eh, ei, by, ej, ek, Q, el, ax, bz, em, en int32
	var ay, az, R, eo, bA, ep, eq, aA, er, bB, es, et, bC, S, eu, ev int32
	var ew, ex, ey, ez, eA, bD, eB, eC, eD, aB, eE, aC, eF, aD, bE, T int32
	var E, v, eG, bF, eH, eI, U, eJ, eK, eL, bG, V, W, eM, aE, eN int32
	var eO, eP, eQ, eR, x, eS, eT, eU, eV, eW, eX, aF, aG, aH, X, bH int32
	var bI, eY, eZ, e0, e1, e2, e3, e4, bJ, e5, e6, aI, bK, aJ, aK, e7 int32
	var bL, e8, e9, bM, fa, fb, fc, fd, fe, ff, fg, y, fh, fi, fj, bN int32
	var fk, aL, fl, F, bO, fm, Y, fn, fo, fp, fq, Z, fr, fs, ft, aa int32
	var ab, G, ac, ad, ae, fu, bP, fv, fw, fx, fy, fz, aM, fA, fB, fC int32
	var af, aN, aO, fD, fE, fF, fG, fH, fI, fJ, aP, fK, bQ, fL, fM, aQ int32
	var fN, bR, fO, fP, bS, bT, fQ, fR, fS, fT, fU, fV, aR, fW, fX, fY int32
	var fZ, f0, j, k, l, n, o, p, q, f1, f2, f3, f4, f5, f6, w int32
	var f7, f8, f9 int32
	var ag int64
	z = 0
	bU = m.G1
	if bU == 2 {
		goto l
	}
	g = l0
	d = l1
	aS = l2
	aT = z
	H = z
	ah = z
	A = z
m:
	b6 = m.G1
	if b6 == 2 {
		goto n
	}
	h = z
o:
	cd = m.G1
	if cd == 0 {
		goto p
	}
	ai = aS
	b = aT
q:
	cf = m.G1
	if cf == 0 {
		goto r
	}
	I = ai
	J = ah
s:
	ch = m.G1
	aW = 0
	if base.B2i32(ch == aW)|base.B2i32(h == aW) != 0 {
		goto t
	}
	B = H
u:
	cO = m.G1
	if cO != 0 {
		goto v
	}
	aj = base.B2i32(B != 2)
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	K = aj
	C = J
	D = A
y:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	ak = B
A:
	cV = m.G1
	if cV != 0 {
		goto B
	}
	L = g - 1
	if L == 0 {
		aa = L
		ab = d
		G = K
		ac = ak
		ad = C
		ae = D
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a6 == 10 {
		goto C
	}
	a7 = a6
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a8 == 10 {
		goto E
	}
	a9 = a8
F:
	ba = L
	bb = a9
	bc = a7
	bd = L
G:
	al = ba
	e = bb
	f = bc
	i = D
	t = bd
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	N = al
J:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	ao = N
L:
	dv = m.G1
	if dv == 0 {
		goto M
	}
N:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	au = ao
P:
	d3 = m.G1
	if d3 == 0 {
		goto Q
	}
	av = au
R:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	aC = av
T:
	eF = m.G1
	if eF == 0 {
		goto U
	}
	T = aC
	E = d
	v = t
V:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	U = T
X:
	eJ = m.G1
	if eJ == 0 {
		goto Y
	}
	V = U
	W = E
Z:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	aL = V
ab:
	fl = m.G1
	if fl == 0 {
		goto ac
	}
	F = aL
	bO = W
ad:
	fm = m.G1
	if fm != 0 {
		goto ae
	}
	Y = b + 24
af:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 7) != 0 {
		goto ag
	}
ah:
	fp = m.G1
	if fp == 0 {
		goto ai
	}
	Z = Y
aj:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(h == 8) != 0 {
		goto ak
	}
al:
	ft = m.G1
	if ft == 0 {
		goto am
	}
	aa = F
	ab = Z
	G = v
	ac = e
	ad = f
	ae = i
b:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(h == 9) != 0 {
		goto an
	}
ao:
	f0 = m.G1
	if f0 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 28
	bY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = bZ
	d = b5
	aS = b0
	aT = b1
	H = b2
	ah = b3
	A = b4
	goto m
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = q
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 28
	m.StepsLeft = c
	return 0
n:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	h = cc
	goto o
p:
	ce = m.G0
	aU = ce - 176
	m.G0 = aU
	ai = base.B2i32(0 < g)
	b = aU
	goto q
r:
	if ai != 0 {
		aV = 2
		cg = *(*int32)(unsafe.Add(a, uint32(g<<(uint(aV)%32)+d-4)))
		I = cg
		J = aV
		goto s
	}
	aa = g
	ab = d
	G = g
	ac = H
	ad = ah
	ae = A
	goto b
t:
	aX = 0
	ci = m.G1
	if ci == 2 {
		goto aq
	}
	r = I
ar:
	cp = m.G1
	if cp == 2 {
		goto as
	}
	aY = aX
at:
	cw = m.G1
	if cw != 0 {
		goto au
	}
	aZ = base.B2i32(r == 0)
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
ax:
	cz = m.G1
	a0 = 0
	if base.B2i32(cz == a0)|base.B2i32(aY == a0) != 0 {
		goto ay
	}
	a1 = r
az:
	a2 = a1
aA:
	cC = m.G1
	if cC == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cN = m.G1
	if cN == 1 {
		j = g
		k = d
		l = I
		n = H
		o = J
		p = A
		q = 0
		goto a
	}
	B = a4
	goto u
aq:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	r = co
	goto ar
aC:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + a3
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = r
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + a3
	a4 = 0
	goto e
as:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aY = cv
	goto at
au:
	aZ = aX
	goto av
aw:
	if aZ != 0 {
		goto f
	}
	if r&3 != 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if cy&31 == 8 {
		a2 = r
		goto aA
	}
f:
	goto ax
ay:
	m.StepsLeft = c - 1
	cA = Fn7672(m, r, 8, 25247742, 3409)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aC
	}
	a1 = cA
	goto az
aB:
	a4 = a2
	goto e
v:
	aj = I
	goto w
x:
	if aj != 0 {
		cQ = *(*int32)(unsafe.Add(a, _consts[19]))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ
		cR = *(*int32)(unsafe.Add(a, _consts[20]))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
		K = 0
		C = b + 24
		D = b + 12
		goto y
	}
	al = g
	e = 2
	f = J
	i = A
	t = g
	goto H
z:
	m.StepsLeft = c - 1
	cT = Fn4499(m, B, C, 0, 2, D)
	a = m.M
	c = m.StepsLeft
	a5 = 1
	cU = m.G1
	if cU == a5 {
		j = g
		k = d
		l = K
		n = B
		o = C
		p = D
		q = a5
		goto a
	}
	ak = cT
	goto A
B:
	ba = g
	bb = ak
	bc = C
	bd = K
	goto G
C:
	a7 = 2
	goto D
E:
	a9 = 2
	goto F
I:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cX
	if t != 1 {
		aa = al
		ab = d
		G = t
		ac = e
		ad = f
		ae = i
		goto b
	}
	N = b + 20
	goto J
K:
	am = 0
	cZ = m.G1
	if cZ == 2 {
		goto aD
	}
	O = N
	bf = am
aE:
	c6 = m.G1
	if c6 == 2 {
		goto aF
	}
	bg = am
aG:
	dd = m.G1
	if dd == 0 {
		goto aH
	}
	u = bf
	bi = am
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
aK:
	dg = m.G1
	bj = 0
	if base.B2i32(dg == bj)|base.B2i32(bg == bj) != 0 {
		goto aL
	}
	an = u
aM:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
aO:
	bk = an
aP:
	dk = m.G1
	if dk == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		j = N
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 2
		goto a
	}
	ao = bm
	goto L
aD:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	c5 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	O = c4
	bf = c5
	goto aE
aR:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = O
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = u
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bm = 0
	goto g
aF:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bg = dc
	goto aG
aH:
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	u = bh
	bi = base.B2i32(bh == 0)
	goto aI
aJ:
	if bi != 0 {
		goto h
	}
	if u&3 != 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(u)))
	if df&31 == 5 {
		bk = u
		goto aP
	}
h:
	goto aK
aL:
	m.StepsLeft = c - 1
	dh = Fn7669(m, u, 5, 25250815, 3377)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aR
	}
	an = dh
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(O))) = an
	goto aO
aQ:
	bm = bk
	goto g
M:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 2
	goto N
O:
	ap = 0
	dx = m.G1
	if dx == 2 {
		goto aS
	}
	bo = ap
	aq = ap
aT:
	dE = m.G1
	if dE == 2 {
		goto aU
	}
	bp = ap
aV:
	dL = m.G1
	if dL == 0 {
		goto aW
	}
	ar = bo
aX:
	dN = m.G1
	bq = 0
	if base.B2i32(dN == bq)|base.B2i32(bp == bq) != 0 {
		goto aY
	}
	P = aq
aZ:
	dQ = m.G1
	if dQ == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d2 = m.G1
	if d2 == 1 {
		j = ao
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 3
		goto a
	}
	au = bt
	goto P
aS:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bn)))
	dD = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = dC
	aq = dD
	goto aT
a1:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ar
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aq
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 8
	bt = 0
	goto i
aU:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bp = dK
	goto aV
aW:
	dM = *(*int32)(unsafe.Add(a, _consts[21]))
	ar = dM
	goto aX
aY:
	m.StepsLeft = c - 1
	dO = Fn5659(m, ar, 24, 27869888)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto a1
	}
	P = dO
	goto aZ
a0:
	br = P + 20
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if dR&1 == 0 {
		goto a2
	}
	as = br
a3:
	at = as + 16
	*(*int32)(unsafe.Add(a, uint32(as+20))) = at
	*(*int32)(unsafe.Add(a, uint32(at))) = at
	bt = P
	goto i
a2:
	dS = *(*int32)(unsafe.Add(a, uint32(br)))
	as = dS
	goto a3
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1216
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1217
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 27709944
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1227
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	av = bu
	goto R
S:
	aw = 0
	d5 = m.G1
	if d5 == 2 {
		goto a4
	}
	bw = aw
	bx = aw
a5:
	ec = m.G1
	if ec == 2 {
		goto a6
	}
	by = aw
a7:
	ej = m.G1
	if ej == 0 {
		goto a8
	}
	Q = bx
a9:
	el = m.G1
	if el == 0 {
		goto ba
	}
	az = bw
	R = Q
bb:
	eo = m.G1
	bA = 0
	if base.B2i32(eo == bA)|base.B2i32(by == bA) != 0 {
		goto bc
	}
	aA = az
bd:
	er = m.G1
	if er == 0 {
		goto be
	}
	bC = R
bf:
	S = bC
c:
	eu = m.G1
	if eu == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eE = m.G1
	if eE == 1 {
		j = av
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 4
		goto a
	}
	aC = aB
	goto T
a4:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bv)))
	eb = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = eb
	bx = ea
	goto a5
bh:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = R
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = az
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	aB = 0
	goto d
a6:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	by = ei
	goto a7
a8:
	ek = *(*int32)(unsafe.Add(a, _consts[22]))
	Q = ek
	goto a9
ba:
	if Q != 0 {
		S = Q
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[23]))
	if !(0 <= ax) {
		az = ax
		R = 0
		goto bb
	}
	bz = ax & 16777215
	em = *(*int32)(unsafe.Add(a, _consts[24]))
	if bz < em {
		goto bi
	}
	ay = 0
bj:
	*(*int32)(unsafe.Add(a, _consts[22])) = ay
	aB = ay
	goto d
bi:
	en = *(*int32)(unsafe.Add(a, uint32(bz<<4)+uint32(_consts[25])))
	ay = en
	goto bj
bc:
	m.StepsLeft = c - 1
	ep = Fn4662(m)
	a = m.M
	c = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto bh
	}
	aA = ep
	goto bd
be:
	if aA < 0 {
		S = R
		goto c
	}
	bB = aA & 16777215
	es = *(*int32)(unsafe.Add(a, _consts[24]))
	if es <= bB {
		S = 0
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(bB<<4)+uint32(_consts[25])))
	bC = et
	goto bf
bg:
	aB = S
	goto d
U:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if e == 2 {
		goto bk
	}
	aD = e >> 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	if f != 2 {
		goto bm
	}
	bE = 0
bn:
	T = aD
	E = b + 44
	v = bE
	goto V
bk:
	aD = -1
	goto bl
bm:
	bE = f >> 1
	goto bn
W:
	bF = 8
	m.StepsLeft = c - 1
	eH = Fn1783(m, E, T, bF, -15, bF, v, 25340672, 56)
	a = m.M
	c = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = T
		k = E
		l = v
		n = e
		o = f
		p = i
		q = 5
		goto a
	}
	U = eH
	goto X
Y:
	if U != 0 {
		F = U
		bO = E
		goto ad
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eL | 1
	bG = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	V = b + 12
	W = bG
	goto Z
aa:
	aE = 0
	eN = m.G1
	if eN == 2 {
		goto bo
	}
	aF = 1228
	aG = V
	aH = 1229
	X = W
	bH = aE
	bI = aE
bp:
	eY = m.G1
	if eY == 2 {
		goto bq
	}
	bJ = aE
br:
	e5 = m.G1
	if e5 == 0 {
		goto bs
	}
	aJ = bH
	aK = bI
bt:
	e7 = m.G1
	bL = 0
	if base.B2i32(e7 == bL)|base.B2i32(bJ == bL) != 0 {
		goto bu
	}
	bM = X
bv:
	fa = m.G1
	if fa == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fk = m.G1
	if fk == 1 {
		j = V
		k = W
		l = v
		n = e
		o = f
		p = i
		q = 6
		goto a
	}
	aL = bN
	goto ab
bo:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 24
	eR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	eT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aF = eS
	aG = eT
	aH = eU
	X = eV
	bH = eX
	bI = eW
	goto bp
bx:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aJ
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 24
	bN = 0
	goto j
bq:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bJ = e4
	goto br
bs:
	e6 = m.G0
	aI = e6 - 16
	m.G0 = aI
	m.StepsLeft = c - 1
	bK = Fn11144(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bK
	aJ = bK
	aK = aI
	goto bt
bu:
	m.StepsLeft = c - 1
	e8 = Fn5300(m, aJ, aF, aG, aH, X)
	a = m.M
	c = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto bx
	}
	bM = e8
	goto bv
bw:
	m.G0 = aK + 16
	bN = bM
	goto j
ac:
	m.G0 = b + 176
	m.StepsLeft = c
	return aL
ae:
	Y = bO
	goto af
ag:
	m.StepsLeft = c - 1
	Fn1951(m, Y)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		j = F
		k = Y
		l = v
		n = e
		o = f
		p = i
		q = 7
		goto a
	}
	goto ah
ai:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = fq
	goto aj
ak:
	m.StepsLeft = c - 1
	Fn1916(m, F, Z)
	a = m.M
	c = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		j = F
		k = Z
		l = v
		n = e
		o = f
		p = i
		q = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bP = 1
	fv = m.G1
	if fv == 2 {
		goto by
	}
	af = G
	aN = bP
	aO = bP
bz:
	fD = m.G1
	if fD == 2 {
		goto bA
	}
	aP = 0
bB:
	fK = m.G1
	bQ = 0
	if base.B2i32(fK == bQ)|base.B2i32(aP == bQ) != 0 {
		goto bC
	}
	aQ = af
bD:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aP == 1) != 0 {
		goto bE
	}
bF:
	fP = m.G1
	if fP == 0 {
		goto bG
	}
bH:
	fZ = m.G1
	if fZ == 1 {
		j = aa
		k = ab
		l = G
		n = ac
		o = ad
		p = ae
		q = 9
		goto a
	}
	goto ao
by:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(aM)))
	fB = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	af = fA
	aN = fB
	aO = fC
	goto bz
k:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = bT
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bS
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aO
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	goto bH
bA:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	aP = fJ
	goto bB
bC:
	m.StepsLeft = c - 1
	fL = Fn10851(m, af, aN, aO)
	a = m.M
	c = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		bS = af
		bT = 0
		goto k
	}
	aQ = fL
	goto bD
bE:
	m.StepsLeft = c - 1
	Fn5257(m, aQ)
	a = m.M
	c = m.StepsLeft
	bR = 1
	fO = m.G1
	if fO == bR {
		bS = aQ
		bT = bR
		goto k
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aK&63)+uint32(_consts[26]))))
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
	bF = Fn2477(m, r, s, ag)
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
	bK = Fn2474(m, J, K)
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
	Fn2352(m, x)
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
	b1 = Fn2474(m, c, y)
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
	Fn2420(m, q)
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
	ci = Fn2474(m, c, P)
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
	cn = Fn2351(m, z, E, B, 0, -1)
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
	Fn2355(m, Q, t)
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
	Fn2355(m, d, 7)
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
	c9 = Fn2475(m, ac, ad, af, aj, -1, ae)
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
	de = Fn2474(m, aC, aF)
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
func Fn2705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bY = Fn2697(m, c, j, D)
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
	cb = Fn2697(m, c, h, S)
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
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))))
	if z < cg {
		goto ac
	}
ad:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))))
	if z < ci {
		goto ae
	}
af:
	ba = i + 16388
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))))
	if z < ck {
		goto ag
	}
ah:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))))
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
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = uint16(ch)
	goto ad
ae:
	cj = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = uint16(cj)
	goto af
ag:
	cl = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))) = uint16(cl)
	goto ah
ai:
	cn = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = uint16(cn)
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
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25338040
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 69602
	*(*int32)(unsafe.Add(a, uint32(g))) = 25228170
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
	Fn2269(m, 11, 25303602, g)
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
func Fn2810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, b2, b3, b4, b5, b6, c, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, E, f, a4, aD, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, p, q, r, s, t, co, cp, cq, cr, cs, ct, cu int32
	var u, cv, cw, bd, be, aE, bf, v, cx, bg, bh, F, bi, aF, k, i int32
	var w, aG, bj, cy, cz, bk, bl, G, g, j, cA, bm, cB, cC, cD, H int32
	var h, l, cE, bn, cF, cG, I, cH, bo, x, J, cI, y, cJ, cK, bp int32
	var cL, K, cM, cN, bq, L, aH, cO, cP, cQ, cR, N, cS, br, aI, O int32
	var aJ, aK, aL, cT, bs, aM, bt, bu, cU, z, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, A, bE, P, bF, Q, bG, bH, R, S, T, U, V, W int32
	var cV, cW, bI, bJ, bK, cX, bL, cY, cZ, bM, aN, bN, bO, c0, X, n int32
	var Y, Z, o, c1, B, bP, bQ, c2, c3, c4, c5, c6, aa, aO, ab, ac int32
	var ad, ae, af, ag, c7, c8, c9, ah, da, db, bR, bS, bT, aP, ai, aQ int32
	var aR, aS, aT, aU, aV, aW, dc, dd, aX, bU, aY, aZ, de, bV, a0, df int32
	var dg, dh, bW, aj, di, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, dj, dk, dl, dm, dn, do, d, dp, dq, dr int32
	var bX, ds, dt, bY, bZ, C, az, du, aA, dv, b0, D, b1, a1, a2, a3 int64
	var aB, aC int64
	e = 0
	bX = 0
	b2 = m.G1
	if b2 == 2 {
		goto e
	}
	E = l0
	f = l1
	a4 = e
	aD = e
	a5 = e
	a6 = e
	a7 = e
	a8 = e
	a9 = e
	ba = e
	bb = e
	bc = e
	bY = bX
	bZ = bX
	p = e
	q = e
	r = e
	s = e
	t = e
f:
	co = m.G1
	if co == 2 {
		goto g
	}
	u = e
h:
	cv = m.G1
	if cv == 0 {
		goto i
	}
	aE = a5
	bf = a7
	v = bc
j:
	cx = m.G1
	if cx == 0 {
		goto k
	}
	bg = a8
l:
	bh = a4
	F = aD
	bi = aE
	aF = a6
	k = bf
	i = bg
	w = a9
	aG = ba
	bj = bb
	C = bY
	az = bZ
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy == 0 {
		goto n
	}
	G = bh
	g = bi
	j = bj
o:
	cA = m.G1
	if cA == 0 {
		goto p
	}
	H = G
	h = aF
	l = aG
q:
	cE = m.G1
	bn = 0
	if base.B2i32(cE == bn)|base.B2i32(u == bn) != 0 {
		goto r
	}
	I = F
s:
	cH = m.G1
	if cH == 0 {
		goto t
	}
	x = H
	J = I
	aA = az
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	y = w
w:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(u == 1) != 0 {
		goto x
	}
	K = J
y:
	cM = m.G1
	if cM != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = 0
	if K != 0 {
		aj = K
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	bq = cN
	b0 = 0
A:
	L = bq
	aH = y
	D = b0
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	a1 = aA
D:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(u == 2) != 0 {
		goto E
	}
	N = L
F:
	cS = m.G1
	if N != 0 {
		goto G
	}
	br = 1
H:
	if br == 0 {
		aj = N
		goto b
	}
	aI = x
	O = N
	aJ = h
	aK = aH
	aL = l
	a2 = D
	a3 = a1
I:
	cT = m.G1
	if cT == 0 {
		goto J
	}
	bt = k
	bu = i
K:
	cU = m.G1
	if cU == 0 {
		goto L
	}
	by = O
	bz = aJ
	bA = bt
	bB = bu
	bC = j
M:
	bD = aI
	A = by
	bE = g
	P = bz
	bF = bA
	Q = bB
	bG = aK
	bH = aL
	R = bC
	S = p
	T = q
	U = r
	V = s
	W = t
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto O
	}
	X = bD
	n = bE
	Y = bF
	Z = bG
	o = bH
P:
	c1 = m.G1
	if c1 == 0 {
		goto Q
	}
	aa = X
	aO = Z
	ab = o
	ac = S
	ad = T
	ae = U
	af = V
	ag = W
R:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(u == 3) != 0 {
		goto S
	}
	ah = aa
T:
	da = m.G1
	if da == 0 {
		goto U
	}
	bS = ah
	bT = n
V:
	aP = bS
	ai = bT
	aQ = aO
	aR = ab
	aS = ac
	aT = ad
	aU = ae
	aV = af
	aW = ag
c:
	dc = m.G1
	if dc == 0 {
		goto W
	}
	bV = A
X:
	a0 = bV
d:
	df = m.G1
	if df == 0 {
		goto Y
	}
	bW = a0
Z:
	aj = bW
b:
	di = m.G1
	if di == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 84
	b6 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ds = *(*int64)(unsafe.Add(a, uint32(c)+48))
	dt = *(*int64)(unsafe.Add(a, uint32(c)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = b7
	f = cn
	a4 = b9
	aD = ca
	a5 = b8
	a6 = cb
	a7 = cc
	a8 = cd
	a9 = ce
	ba = cf
	bb = cg
	bc = ch
	bY = dt
	bZ = ds
	p = ci
	q = cj
	r = ck
	s = cl
	t = cm
	goto f
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ay
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aC
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ax
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 84
	m.StepsLeft = b
	return 0
g:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	u = cu
	goto h
i:
	cw = m.G0
	bd = cw - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = base.B2i32(be <= 0)
	bf = be
	v = bd
	goto j
k:
	if aE != 0 {
		a0 = aD
		goto d
	}
	bg = 0
	goto l
n:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = i + cz
	bl = *(*int32)(unsafe.Add(a, uint32(bk+48)))
	G = base.B2i32(bl == 0)
	g = bl
	j = bk
	goto o
p:
	if G != 0 {
		aI = G
		O = F
		aJ = aF
		aK = w
		aL = aG
		a2 = C
		a3 = az
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	cB = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = cD
	h = bm
	l = cC
	goto q
r:
	m.StepsLeft = b - 1
	cF = Fn2810(m, h, H)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		ak = H
		al = F
		am = g
		an = h
		ao = k
		ap = i
		aq = w
		ar = l
		as = j
		aB = C
		aC = az
		at = p
		au = q
		av = r
		aw = s
		ax = t
		ay = 0
		goto a
	}
	I = cF
	goto s
t:
	if I != 0 {
		aj = I
		goto b
	}
	du = int64(*(*int32)(unsafe.Add(a, uint32(g)+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+64))
	x = base.B2i32(bo == 0)
	J = bo
	aA = du
	goto u
v:
	if x != 0 {
		y = h - -64
		goto w
	}
	dv = *(*int64)(unsafe.Add(a, uint32(h)+72))
	L = J
	aH = w
	D = dv
	goto B
x:
	m.StepsLeft = b - 1
	cK = Fn2886(m, l, y)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cL = m.G1
	if cL == bp {
		ak = x
		al = J
		am = g
		an = h
		ao = k
		ap = i
		aq = y
		ar = l
		as = j
		aB = C
		aC = aA
		at = p
		au = q
		av = r
		aw = s
		ax = t
		ay = bp
		goto a
	}
	K = cK
	goto y
z:
	bq = K
	b0 = C
	goto A
C:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = L
	b1 = D + aA
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = b1
	a1 = b1
	goto D
E:
	m.StepsLeft = b - 1
	cQ = Fn2888(m, j)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ak = x
		al = L
		am = g
		an = h
		ao = k
		ap = i
		aq = aH
		ar = l
		as = j
		aB = D
		aC = a1
		at = p
		au = q
		av = r
		aw = s
		ax = t
		ay = 2
		goto a
	}
	N = cQ
	goto F
G:
	br = cS
	goto H
J:
	bs = i + 56
	aM = k - 1
	if aM != 0 {
		bh = aI
		F = O
		bi = g
		aF = aJ
		k = aM
		i = bs
		w = aK
		aG = aL
		bj = j
		C = a2
		az = a3
		goto m
	}
	bt = aM
	bu = bs
	goto K
L:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z < 2 {
		a0 = O
		goto d
	}
	bv = 2
	bw = 4
	bx = z << 3
	by = z<<1 - bv
	bz = z
	bA = bx
	bB = z<<(uint(bv)%32) - bw
	bC = bx - bw
	goto M
O:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	bI = base.I32_div_s(cW, int32(2))
	if bI < P {
		goto ab
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bL = R + cX
	cY = *(*int32)(unsafe.Add(a, uint32(bL)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bL-4)))
	bM = cY
	aN = cZ
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = bN + aN*56
	c0 = *(*int32)(unsafe.Add(a, uint32(bO)+24))
	X = base.B2i32(c0 == 0)
	n = bM
	Y = aN
	Z = bN
	o = bO
	goto P
ab:
	bJ = 1
	bK = A - bI<<(uint(bJ)%32)
	bM = bK + bJ
	aN = bK
	goto ac
Q:
	if X != 0 {
		aP = X
		ai = n
		aQ = Z
		aR = o
		aS = S
		aT = T
		aU = U
		aV = V
		aW = W
		goto c
	}
	B = Z + n*56
	bP = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if bP != 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
		c2 = *(*int32)(unsafe.Add(a, uint32(o)+32))
		c3 = *(*int32)(unsafe.Add(a, uint32(o)+20))
		c4 = *(*int32)(unsafe.Add(a, uint32(B)+20))
		c5 = *(*int32)(unsafe.Add(a, uint32(B)+32))
		c6 = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
		aa = c6
		aO = B
		ab = c4
		ac = bQ
		ad = c5
		ae = v + 12
		af = c2
		ag = c3
		goto R
	}
	aP = bP
	ai = Y
	aQ = B
	aR = o
	aS = S
	aT = T
	aU = U
	aV = V
	aW = W
	goto c
S:
	m.StepsLeft = b - 1
	c8 = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ac, ae, af, ag, ad, ab)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		ak = aa
		al = A
		am = n
		an = P
		ao = Y
		ap = Q
		aq = aO
		ar = ab
		as = R
		aB = a2
		aC = a3
		at = ac
		au = ad
		av = ae
		aw = af
		ax = ag
		ay = 3
		goto a
	}
	ah = c8
	goto T
U:
	db = base.B2i32(ah <= 0)
	if ah <= 0 {
		goto ad
	}
	bR = n
ae:
	bS = db
	bT = bR
	goto V
ad:
	bR = Y
	goto ae
W:
	dd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(Q+dd))) = ai
	aX = 2
	bU = A - aX
	aY = 1
	aZ = P - aY
	de = base.B2i32(uint32(aX) < uint32(aZ+aY))
	if uint32(aX) < uint32(aZ+aY) {
		bD = aP
		A = bU
		bE = ai
		P = aZ
		bF = de
		Q = Q - 4
		bG = aQ
		bH = aR
		R = R - 8
		S = aS
		T = aT
		U = aU
		V = aV
		W = aW
		goto N
	}
	bV = bU
	goto X
Y:
	dg = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+23)))
	bW = dh
	goto Z
aa:
	m.G0 = v + 16
	m.StepsLeft = b
	return aj
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, bT, bU, bV, bW, bX, y, bY, bZ, b0, b1, b2, c, s, f, aM int32
	var X, b3, b4, b5, b6, b7, b8, b9, e, ca, K, cb, aN, cc, aO, am int32
	var cd, ce, cf, cg, ch, an, ci, cj, ck, z, ao, ap, cl, cm, cn, co int32
	var cp, cq, cr, cs, aP, aQ, ct, cu, aR, cv, cw, cx, cy, cz, cA, cB int32
	var cC, aq, cD, cE, cF, cG, cH, cI, aS, cJ, aT, cK, aU, aV, aW, ar int32
	var cL, cM, Y, cN, aX, cO, cP, q, L, cQ, aY, cR, aZ, cS, cT, cU int32
	var cV, N, cW, cX, O, cY, a0, cZ, c0, d, c1, r, c2, c3, c4, c5 int32
	var a1, as, Z, c6, c7, c8, aa, c9, a2, da, a3, a4, ab, t, db, a5 int32
	var at, P, ac, dc, a6, dd, de, ad, Q, ae, df, a7, dg, dh, di, dj int32
	var dk, a8, dl, dm, A, au, dn, do, dp, dq, dr, ds, dt, av, du, dv int32
	var a9, dw, R, ba, bb, dx, bc, dy, dz, dA, dB, dC, aw, dD, bd, dE int32
	var g, ax, dF, dG, dH, dI, be, dJ, bf, ay, dK, bg, dL, dM, bh, bi int32
	var S, dN, bj, bk, bl, bm, dO, dP, dQ, dR, dS, dT, bn, dU, dV, dW int32
	var dX, dY, dZ, d0, bo, B, u, C, d1, af, d2, d3, T, d4, bp, d5 int32
	var d6, d7, d8, d9, bq, ea, eb, D, az, ec, ed, ee, ef, eg, eh, ei int32
	var aA, ej, ek, br, el, U, bs, bt, em, bu, en, eo, ep, eq, er, aB int32
	var es, bv, et, h, aC, eu, ev, ew, ex, bw, ey, bx, aD, ez, by, eA int32
	var eB, bz, bA, V, eC, bB, bC, bD, bE, eD, eE, eF, eG, eH, eI, bF int32
	var eJ, eK, eL, eM, eN, bG, eO, bH, aE, eP, ag, aF, eQ, bI, eR, eS int32
	var bJ, E, v, F, w, eT, eU, aG, eV, eW, aH, eX, ah, W, eY, eZ int32
	var ai, e0, e1, e2, aI, e3, e4, e5, e6, e7, bK, bL, bM, e8, e9, aJ int32
	var fa, fb, fc, fd, i, j, k, l, n, fe, ff, fg, fh, fi, fj, G int32
	var fk, fl, fm int32
	var fn, bN, bO, fo, H, bP, fp, bQ, o, fq, bR, aj, fr, bS, x, fs int64
	var ak, I, J, aK, aL, p int64
	_, _ = e4, e6
	al = 0
	bT = m.G1
	if bT == 2 {
		goto j
	}
	c = l0
	s = l1
	f = l2
	aM = al
	bN = 0
	X = al
k:
	b3 = m.G1
	if b3 == 2 {
		goto l
	}
	e = al
m:
	ca = m.G1
	if ca == 0 {
		goto n
	}
	K = aM
	H = bN
o:
	cb = m.G1
	if K != 0 {
		goto p
	}
	aN = 1
q:
	if aN != 0 {
		goto r
	}
s:
	cI = m.G1
	if cI == 0 {
		goto t
	}
	aU = K
	aV = X
u:
	aW = aU
	ar = aV
v:
	cL = m.G1
	if cL == 0 {
		goto w
	}
	Y = aW
x:
	cN = m.G1
	if cN == 0 {
		goto y
	}
	q = Y
	o = H
	L = ar
z:
	cQ = m.G1
	if L != 0 {
		goto A
	}
	aY = 1
B:
	if aY != 0 {
		goto C
	}
D:
	cU = m.G1
	if cU == 0 {
		goto E
	}
	N = L
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	O = s
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
J:
	c0 = m.G1
	if c0 == 0 {
		E = O
		v = f
		F = q
		J = o
		w = N
		goto d
	}
	d = O
K:
	c1 = m.G1
	if c1 != 0 {
		goto L
	}
	r = base.B2i32(d == 0)
M:
	c2 = m.G1
	if c2 == 0 {
		goto N
	}
	Z = q
	aj = o
O:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	aa = d
Q:
	c9 = m.G1
	if c9 == 0 {
		goto R
	}
	a3 = aa
	a4 = Z
	bS = aj
S:
	ab = a3
	t = a4
	x = bS
e:
	db = m.G1
	if db == 0 {
		goto T
	}
	P = ab
	ac = f
U:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
W:
	de = m.G1
	if de == 0 {
		E = P
		v = ac
		F = t
		J = x
		w = r
		goto d
	}
	ad = P
	Q = ac
	ae = t
	ak = x
X:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	d0 = m.G1
	if d0 == 0 {
		goto ac
	}
	bo = ad
	B = Q
	u = ae
	I = ak
	C = r
ad:
	d1 = m.G1
	if d1 != 0 {
		goto ae
	}
	af = base.B2i32(u&1 == 0)
af:
	d2 = m.G1
	if d2 == 0 {
		goto ag
	}
	T = af
ah:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
aj:
	eN = m.G1
	if eN == 0 {
		E = T
		v = B
		F = u
		J = I
		w = C
		goto d
	}
	bG = T
ak:
	eO = m.G1
	if eO == 0 {
		goto al
	}
	ag = bG
	aF = u
am:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	bJ = ag
ao:
	E = bJ
	v = B
	F = aF
	J = I
	w = C
d:
	eT = m.G1
	if eT == 0 {
		goto ap
	}
	aG = E
aq:
	eV = m.G1
	if eV == 0 {
		goto ar
	}
	ah = aG
	W = F
	aL = J
as:
	eY = m.G1
	if eY == 0 {
		goto at
	}
	ai = ah
au:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
	aI = ai
aw:
	e3 = m.G1
	if e3 == 0 {
		goto ax
	}
	bL = aI
ay:
	bM = bL
az:
	e8 = m.G1
	if e8 == 0 {
		goto aA
	}
	aJ = bM
aB:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 10) != 0 {
		goto aC
	}
f:
	fc = m.G1
	if fc == 0 {
		goto aD
	}
aE:
	m.StepsLeft = b
	return
j:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 28
	bX = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fn = *(*int64)(unsafe.Add(a, uint32(y)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bY
	s = b2
	f = bZ
	aM = b0
	bN = fn
	X = b1
	goto k
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = n
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = l
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 28
	m.StepsLeft = b
	return
l:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e = b9
	goto m
n:
	bO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	fo = *(*int64)(unsafe.Add(a, uint32(c)+8))
	K = base.B2i32(uint64(bO) < uint64(fo))
	H = bO
	goto o
p:
	aN = cb
	goto q
r:
	cc = m.G1
	aO = 0
	if base.B2i32(cc == aO)|base.B2i32(e == aO) != 0 {
		goto aF
	}
aG:
	cH = m.G1
	if cH == 0 {
		aW = K
		ar = X
		goto v
	}
	goto s
aF:
	am = 0
	cd = m.G1
	if cd == 2 {
		goto aH
	}
	z = c
	ao = am
	ap = am
aI:
	cl = m.G1
	cm = m.G1
	if cm == 2 {
		goto aJ
	}
	aP = am
aK:
	if base.B2i32(cl == 0)|base.B2i32(aP == 0) != 0 {
		goto aL
	}
	aR = ap
aM:
	cv = m.G1
	if cv|aR == 0 {
		goto aN
	}
g:
	cG = m.G1
	if cG == 1 {
		i = s
		j = f
		k = K
		p = H
		l = X
		n = 0
		goto a
	}
	goto aG
aH:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(an)))
	cj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(an)+8))
	z = ci
	ao = cj
	ap = ck
	goto aI
aO:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = z
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	goto g
aJ:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aP = cs
	goto aK
aL:
	aQ = 1
	m.StepsLeft = b - 1
	ct = Fn2967(m, z, aQ)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aQ {
		goto aO
	}
	aR = ct
	goto aM
aN:
	bP = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bP + 1
	cw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*uint8)(unsafe.Add(a, uint32(cw+base.I32_wrap_i64(bP)))) = uint8(ao)
	goto g
t:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H + 1
	aS = base.I32_wrap_i64(H)
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = aS + cJ
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cK)
	aU = aT
	aV = aS
	goto u
w:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	Y = cM
	goto x
y:
	if Y != 0 {
		bo = s
		B = f
		u = Y
		I = H
		C = ar
		goto ad
	}
	fp = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bQ = fp - 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bQ
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+8)))
	q = aX
	o = bQ
	L = base.B2i32(cP&16 == 0)
	goto z
A:
	aY = cQ
	goto B
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 1) != 0 {
		goto aP
	}
aQ:
	cT = m.G1
	if cT == 0 {
		E = s
		v = f
		F = q
		J = o
		w = L
		goto d
	}
	goto D
aP:
	m.StepsLeft = b - 1
	Fn2977(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cS = m.G1
	if cS == aZ {
		i = s
		j = f
		k = q
		p = o
		l = L
		n = aZ
		goto a
	}
	goto aQ
E:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	N = base.B2i32(cV == 0)
	goto F
G:
	if N != 0 {
		d = s
		goto K
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = cX
	goto H
I:
	a0 = 1
	m.StepsLeft = b - 1
	Fn2445(m, q, O, o, -1, a0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == a0 {
		i = O
		j = f
		k = q
		p = o
		l = N
		n = 2
		goto a
	}
	goto J
L:
	r = N
	goto M
N:
	if r != 0 {
		ab = d
		t = q
		x = o
		goto e
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if c3 != 0 {
		ab = d
		t = q
		x = o
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c4 == 0 {
		ab = d
		t = q
		x = o
		goto e
	}
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(c5)
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(o)
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	as = a1 - 8
	fq = *(*int64)(unsafe.Add(a, uint32(as)))
	bR = fq + 1
	*(*int64)(unsafe.Add(a, uint32(as))) = bR
	Z = as
	aj = bR
	goto O
P:
	m.StepsLeft = b - 1
	c7 = Fn2978(m, f, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = d
		j = f
		k = Z
		p = aj
		l = r
		n = 3
		goto a
	}
	aa = c7
	goto Q
R:
	a2 = base.B2i32(aa == 7)
	if aa == 7 {
		ad = a2
		Q = f
		ae = Z
		ak = aj
		goto X
	}
	fr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = a2
	a4 = da
	bS = fr
	goto S
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = a5 - 8
	fs = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(at))) = fs + 1
	P = a5
	ac = at
	goto U
V:
	a6 = 1
	m.StepsLeft = b - 1
	Fn2445(m, t, P, x, 1445, a6)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == a6 {
		i = P
		j = ac
		k = t
		p = x
		l = r
		n = 4
		goto a
	}
	goto W
Y:
	a7 = 0
	dg = m.G1
	if dg == 2 {
		goto aR
	}
	A = Q
	au = a7
aS:
	dn = m.G1
	if dn == 2 {
		goto aT
	}
	av = a7
aU:
	du = m.G1
	dv = m.G1
	if dv != 0 {
		goto aV
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+17)))
	R = a9
	ba = base.B2i32(dw&144 == 0)
aW:
	if ba != 0 {
		goto aX
	}
	bb = 1
aY:
	if bb != 0 {
		goto aZ
	}
a0:
	dB = m.G1
	if dB == 0 {
		goto a1
	}
a2:
	aw = R
a3:
	dD = m.G1
	if dD == 0 {
		goto a4
	}
	g = A
	ax = aw
a5:
	dF = m.G1
	if dF == 0 {
		goto a6
	}
	ay = ax
a7:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(av == 1) != 0 {
		goto a8
	}
a9:
	dM = m.G1
	if dM == 0 {
		goto ba
	}
b:
	dX = m.G1
	if dX == 1 {
		i = ad
		j = Q
		k = ae
		p = ak
		l = r
		n = 5
		goto a
	}
	goto Z
aR:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(a8)))
	dm = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	A = dl
	au = dm
	goto aS
h:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bm
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bk
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bl
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	goto b
aT:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	av = dt
	goto aU
aV:
	R = au
	ba = au
	goto aW
aX:
	bb = du
	goto aY
aZ:
	dx = m.G1
	bc = 0
	if base.B2i32(dx == bc)|base.B2i32(av == bc) != 0 {
		goto bb
	}
bc:
	dz = m.G1
	if dz == 0 {
		goto bd
	}
	goto a0
bb:
	m.StepsLeft = b - 1
	Fn2352(m, R)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bk = A
		bl = R
		bm = 0
		goto h
	}
	goto bc
bd:
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	aw = dA
	goto a3
a1:
	dC = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+16)) = uint16(dC)
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 7
	bd = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+83)))
	g = bd
	ax = dE
	goto a5
a6:
	if ax != 0 {
		goto b
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if dG != 0 {
		goto b
	}
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < dI {
		goto be
	}
bf:
	be = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(be)
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+328))
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = dJ + 1
	bf = *(*int32)(unsafe.Add(a, uint32(g)+288))
	if bf == be {
		goto b
	}
	ay = bf
	goto a7
be:
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = 1
	goto bf
a8:
	m.StepsLeft = b - 1
	Fn2347(m, ay, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dL = m.G1
	if dL == bg {
		bk = g
		bl = ay
		bm = bg
		goto h
	}
	goto a9
ba:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+288))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 7
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+164))
	if bi == 0 {
		goto b
	}
	S = bi
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 7
	dN = *(*int32)(unsafe.Add(a, uint32(S)+40))
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = dN + 1
	bj = *(*int32)(unsafe.Add(a, uint32(S)+164))
	if bj != 0 {
		S = bj
		goto bg
	}
	goto b
aa:
	m.StepsLeft = b - 1
	Fn2948(m, c)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		i = ad
		j = Q
		k = ae
		p = ak
		l = r
		n = 6
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b
	return
ae:
	af = bo
	goto af
ag:
	if af != 0 {
		bG = af
		goto ak
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	T = d3
	goto ah
ai:
	bp = 0
	d5 = m.G1
	if d5 == 2 {
		goto bh
	}
	D = T
	az = bp
bi:
	ec = m.G1
	if ec == 2 {
		goto bj
	}
	aA = bp
bk:
	ej = m.G1
	ek = m.G1
	if ek != 0 {
		goto bl
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(br)+17)))
	U = br
	bs = base.B2i32(el&144 == 0)
bm:
	if bs != 0 {
		goto bn
	}
	bt = 1
bo:
	if bt != 0 {
		goto bp
	}
bq:
	eq = m.G1
	if eq == 0 {
		goto br
	}
bs:
	aB = U
bt:
	es = m.G1
	if es == 0 {
		goto bu
	}
	h = D
	aC = aB
bv:
	eu = m.G1
	if eu == 0 {
		goto bw
	}
	aD = aC
bx:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(aA == 1) != 0 {
		goto by
	}
bz:
	eB = m.G1
	if eB == 0 {
		goto bA
	}
c:
	eM = m.G1
	if eM == 1 {
		i = T
		j = B
		k = u
		p = I
		l = C
		n = 7
		goto a
	}
	goto aj
bh:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bq)))
	eb = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	D = ea
	az = eb
	goto bi
i:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bE
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bC
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 8
	goto c
bj:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aA = ei
	goto bk
bl:
	U = az
	bs = az
	goto bm
bn:
	bt = ej
	goto bo
bp:
	em = m.G1
	bu = 0
	if base.B2i32(em == bu)|base.B2i32(aA == bu) != 0 {
		goto bB
	}
bC:
	eo = m.G1
	if eo == 0 {
		goto bD
	}
	goto bq
bB:
	m.StepsLeft = b - 1
	Fn2352(m, U)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bC = D
		bD = U
		bE = 0
		goto i
	}
	goto bC
bD:
	ep = *(*int32)(unsafe.Add(a, uint32(D)))
	aB = ep
	goto bt
br:
	er = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+16)) = uint16(er)
	goto bs
bu:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 7
	bv = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+83)))
	h = bv
	aC = et
	goto bv
bw:
	if aC != 0 {
		goto c
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	if ev != 0 {
		goto c
	}
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if 0 < ex {
		goto bE
	}
bF:
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(bw)
	ey = *(*int32)(unsafe.Add(a, uint32(h)+328))
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = ey + 1
	bx = *(*int32)(unsafe.Add(a, uint32(h)+288))
	if bx == bw {
		goto c
	}
	aD = bx
	goto bx
bE:
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = 1
	goto bF
by:
	m.StepsLeft = b - 1
	Fn2347(m, aD, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	by = 1
	eA = m.G1
	if eA == by {
		bC = h
		bD = aD
		bE = by
		goto i
	}
	goto bz
bA:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = 7
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+164))
	if bA == 0 {
		goto c
	}
	V = bA
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 7
	eC = *(*int32)(unsafe.Add(a, uint32(V)+40))
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = eC + 1
	bB = *(*int32)(unsafe.Add(a, uint32(V)+164))
	if bB != 0 {
		V = bB
		goto bG
	}
	goto c
al:
	bH = u & 12
	if bH != 0 {
		E = bH
		v = B
		F = u
		J = I
		w = C
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = 1
	eP = *(*int32)(unsafe.Add(a, uint32(aE)))
	ag = eP
	aF = aE
	goto am
an:
	bI = 1
	m.StepsLeft = b - 1
	eR = Fn2351(m, ag, 25314519, -1, bI, -1)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bI {
		i = ag
		j = B
		k = aF
		p = I
		l = C
		n = 8
		goto a
	}
	bJ = eR
	goto ao
ap:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aG = eU
	goto aq
ar:
	if aG != 0 {
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = eW - 8
	aK = *(*int64)(unsafe.Add(a, uint32(aH)))
	if !(2 <= uint64(aK)) {
		eX = *(*int32)(unsafe.Add(a, _consts[31]))
		ah = base.B2i32(eX == 0)
		W = aH
		aL = aK
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(aH))) = aK - 1
	goto f
at:
	if ah != 0 {
		bM = ah
		goto az
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[32]))
	ai = eZ
	goto au
av:
	m.StepsLeft = b - 1
	e1 = m.T0[ai].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		i = ai
		j = v
		k = W
		p = aL
		l = w
		n = 9
		goto a
	}
	aI = e1
	goto aw
ax:
	e4 = 28484856
	e5 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = e5 - aI
	e6 = 28484892
	e7 = *(*int32)(unsafe.Add(a, _consts[34]))
	bK = e7 - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = bK
	bL = bK
	goto ay
aA:
	e9 = *(*int32)(unsafe.Add(a, _consts[35]))
	aJ = e9
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		i = aJ
		j = v
		k = W
		p = aL
		l = w
		n = 10
		goto a
	}
	goto f
aD:
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 26
	goto aE
}
func Fn3001(m *base.Module, l0 int32, l1 int32) {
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
	bX = Fn2303(m, d, aA)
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
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(ai)+uint32(_consts[36]))))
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
	b6 = Fn2600(m, Q, o, c, f)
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
	cb = Fn2982(m, e, o, k, c)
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
	Fn3124(m, d, R, c)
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
	Fn2275(m, d, c)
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
	cI = *(*int32)(unsafe.Add(a, _consts[31]))
	ac = base.B2i32(cI == 0)
	goto Q
R:
	if ac != 0 {
		bt = ac
		bu = A
		goto X
	}
	cK = *(*int32)(unsafe.Add(a, _consts[32]))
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
	cP = 28484856
	cQ = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = cQ - ay
	cR = 28484892
	cS = *(*int32)(unsafe.Add(a, _consts[34]))
	br = cS - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = br
	bs = br
	goto W
Y:
	cU = *(*int32)(unsafe.Add(a, _consts[35]))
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
func Fn3027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2347(m, c, 25197622, f)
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
	cD = Fn3244(m, c, d, u, ak)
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
	c0 = Fn2303(m, am, 72)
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
	Fn2276(m, am, P)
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
	dK = Fn2304(m, n, e, a8)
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
	Fn2524(m, n, e)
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
	Fn2276(m, n, R)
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
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 1485
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1486
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	aE = f + 20
	goto ak
al:
	m.StepsLeft = b - 1
	ei = Fn2502(m, aE, d)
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
	Fn2276(m, aF, d)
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
	Fn2277(m, ab, t)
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
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	r = ac + 27710928
	s = 25302976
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
	n = 25302970
	goto b
Q:
	r = W + 27710928
	s = 25302970
	goto d
R:
	i = h
	n = 25302971
	goto b
S:
	r = X + 27710928
	s = 25302971
	goto d
T:
	i = h
	n = 25302972
	goto b
U:
	r = Y + 27710928
	s = 25302972
	goto d
V:
	i = h
	n = 25302973
	goto b
W:
	r = Z + 27710928
	s = 25302973
	goto d
X:
	i = h
	n = 25302974
	goto b
Y:
	r = aa + 27710928
	s = 25302974
	goto d
Z:
	i = h
	n = 25302975
	goto b
aa:
	r = ab + 27710928
	s = 25302975
	goto d
ab:
	i = h
	n = 25302976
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
	bx = Fn3093(m, d, c, l)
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
	Fn2347(m, A, 25206387, D)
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
	Fn2347(m, A, 25404709, 0)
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
func Fn3173(m *base.Module, l0 int32, l1 int32) {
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
	Fn2275(m, b, e)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[31]))
	t = base.B2i32(aJ == 0)
	goto u
v:
	if t != 0 {
		Z = t
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, _consts[32]))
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
	aQ = 28484856
	aR = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = aR - H
	aS = 28484892
	aT = *(*int32)(unsafe.Add(a, _consts[34]))
	X = aT - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = X
	Y = X
	goto A
C:
	aV = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn2275(m, b, d)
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
	ba = *(*int32)(unsafe.Add(a, _consts[31]))
	y = base.B2i32(ba == 0)
	goto P
Q:
	if y != 0 {
		af = y
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, _consts[32]))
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
	bh = 28484856
	bi = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = bi - J
	bj = 28484892
	bk = *(*int32)(unsafe.Add(a, _consts[34]))
	ad = bk - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = ad
	ae = ad
	goto V
X:
	bm = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn2275(m, b, f)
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
	bB = *(*int32)(unsafe.Add(a, _consts[31]))
	C = base.B2i32(bB == 0)
	goto ai
aj:
	if C != 0 {
		ai = C
		goto ap
	}
	bD = *(*int32)(unsafe.Add(a, _consts[32]))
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
	bI = 28484856
	bJ = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = bJ - L
	bK = 28484892
	bL = *(*int32)(unsafe.Add(a, _consts[34]))
	ag = bL - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = ag
	ah = ag
	goto ao
aq:
	bN = *(*int32)(unsafe.Add(a, _consts[35]))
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
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	C = cg
	D = cf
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
	ck = Fn2503(m, c)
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
	cw = Fn3477(m, c, f, K, y)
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
	cH = Fn3081(m, p, 49, L, ad, S, F, -4)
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
	Fn3479(m, c, f, K, L)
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
func Fn3322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = Fn3319(m, h, H, e, i)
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
	bN = Fn3322(m, h, c, J, i)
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
	bS = Fn3322(m, h, c, L, i)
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
	b0 = Fn3332(m, h, c, P, i, 0)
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
	ca = Fn2578(m, B, T, U, C, 0)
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
	ct = Fn3319(m, h, af, e, i)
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
func Fn3402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn3402(m, k, B, ad, D, ab, J)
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
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1458
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1459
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
	cW = Fn2502(m, af, h)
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
	dn = Fn2550(m, S, U)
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
	du = Fn2550(m, S, am)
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
	dy = Fn2550(m, S, H)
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
	bI = Fn3215(m, h)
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
	if dM != 1461 {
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
	d7 = Fn2303(m, L, aD)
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
	eb = Fn2287(m, aD)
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
	es = Fn3106(m, g, h, bT, bT)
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
	ey = Fn12728(m, bV)
	a = m.M
	b = m.StepsLeft
	j = ey + bV + 1
	goto bg
be:
	eA = *(*int32)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[39])))
	bX = eA
	goto bf
bh:
	b8 = 0
	goto bk
aa:
	b9 = 1
	m.StepsLeft = b - 1
	eH = Fn3031(m, g, 36, ax, b9)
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
	Fn2276(m, az, q)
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
	Fn2276(m, az, o)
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
	fw = Fn3135(m, k, 1538, a9)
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
func Fn3633(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cl = Fn2935(m, Y, d)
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
	cq = Fn2949(m, d, 0, cp, 1)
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
	cv = Fn2296(m, E, aq)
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
	cS = Fn2296(m, ab, ac)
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
	da = Fn2936(m, d, 0)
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
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[40]))))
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
	Fn2938(m, d)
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
	Fn2938(m, d)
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
	Fn2352(m, R)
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
	Fn2347(m, aE, 25167726, 0)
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
	Fn2938(m, d)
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
	Fn2352(m, O)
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
func Fn3760(m *base.Module, l0 int32, l1 int32) int32 {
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
	aF = 0
	C = v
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
	u = Z
	s = c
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
	aF = b6
	C = aV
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
	ba = Fn3744(m, f)
	a = m.M
	d = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = w
		k = f
		o = h
		l = C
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
	u = h
	s = T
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
	Fn3732(m, c)
	a = m.M
	d = m.StepsLeft
	ao = 1
	bj = m.G1
	if bj == ao {
		j = E
		k = f
		o = h
		l = c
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
	bp = Fn2525(m, x)
	a = m.M
	d = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		j = x
		k = f
		o = h
		l = c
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
		u = h
		s = c
		goto b
	}
	at = V
	goto F
H:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aw = 25300594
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
	bx = Fn3700(m, y, 0, 25333933, G)
	a = m.M
	d = m.StepsLeft
	by = m.G1
	if by == 1 {
		j = G
		k = y
		o = P
		l = c
		n = 3
		goto a
	}
	H = bx
	goto K
L:
	if H != 0 {
		g = H
		r = y
		u = P
		s = c
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ax = 25171519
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
	bC = Fn3700(m, z, 0, 25333933, I)
	a = m.M
	d = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = I
		k = z
		o = Q
		l = c
		n = 4
		goto a
	}
	J = bC
	goto O
P:
	if J != 0 {
		g = J
		r = z
		u = Q
		s = c
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ay = 25252527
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
	bH = Fn3700(m, L, 0, 25333933, K)
	a = m.M
	d = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = K
		k = L
		o = B
		l = c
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
		u = B
		s = c
		goto b
	}
	if A != 0 {
		g = A
		r = aA
		u = B
		s = c
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aB = 25254115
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
	bM = Fn3700(m, O, 0, 25333933, N)
	a = m.M
	d = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		j = N
		k = O
		o = Z
		l = c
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
	aD = 25178724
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
	bU = Fn3700(m, X, 0, 25333933, b)
	a = m.M
	d = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = g
		k = X
		o = aL
		l = s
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
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int32)(unsafe.Add(a, _consts[41]))
	z = aL
	goto j
k:
	ab = aM
	goto l
m:
	m.StepsLeft = b - 1
	aO = Fn2281(m)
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
	aT = *(*int32)(unsafe.Add(a, _consts[31]))
	F = base.B2i32(aT == 0)
	goto q
r:
	if F != 0 {
		ag = F
		J = y
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, _consts[43]))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(a0) <= 35 {
		goto ac
	}
ad:
	am = *(*int64)(unsafe.Add(a, _consts[45]))
	if am <= 0 {
		goto c
	}
	an = base.I64_extend_i32_s(A)
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[33])))
	if am-an <= ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
c:
	a1 = *(*int32)(unsafe.Add(a, _consts[42]))
	H = a1
	goto w
ac:
	*(*int32)(unsafe.Add(a, _consts[44])) = 36
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	ap = *(*int64)(unsafe.Add(a, _consts[47]))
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
		a6 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	bb = 28484856
	bc = *(*int32)(unsafe.Add(a, _consts[33]))
	W = bc + V
	*(*int32)(unsafe.Add(a, _consts[33])) = W
	bd = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(bd) < uint32(W) {
		goto af
	}
ag:
	be = 28484892
	bf = *(*int32)(unsafe.Add(a, _consts[34]))
	w = bf + 1
	*(*int32)(unsafe.Add(a, _consts[34])) = w
	ae = *(*int32)(unsafe.Add(a, _consts[49]))
	af = base.B2i32(uint32(w) <= uint32(ae))
	if uint32(w) <= uint32(ae) {
		c = v
		N = w
		O = af
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = w
	c = v
	N = w
	O = af
	goto b
af:
	*(*int32)(unsafe.Add(a, _consts[48])) = W
	goto ag
F:
	bh = *(*int32)(unsafe.Add(a, _consts[42]))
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
		bu = *(*int32)(unsafe.Add(a, _consts[31]))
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
	bw = *(*int32)(unsafe.Add(a, _consts[32]))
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
	bB = 28484856
	bC = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = bC - Y
	bD = 28484892
	bE = *(*int32)(unsafe.Add(a, _consts[34]))
	ai = bE - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = ai
	aj = ai
	goto V
X:
	bG = *(*int32)(unsafe.Add(a, _consts[35]))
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
func Fn4147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dS, dT, dU, dV, dW, f, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d, aA, b6, br, bs, C, t, y, b7, u, d7, d8, d9, ea, eb int32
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
	var ai, B, dc, aY, dd, F, gF, de, bT, Q, gG, df, gH, gI, dg, dh int32
	var di, dj, G, dk, dl, dm, dn, aj, v, do, R, dp, gJ, dq, bU, S int32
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
	t = s
	y = s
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
	dd = t
	F = bL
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
	dn = Q
	aj = F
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
	be = al
	bf = aj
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
	t = d3
	y = d2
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
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = n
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
	eg = Fn7669(m, aA, 7, 25170098, 3361)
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
		n = t
		o = y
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
	em = *(*int32)(unsafe.Add(a, _consts[4]))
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
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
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
		n = t
		o = y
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
	m.StepsLeft = b - 1
	cj = Fn11144(m)
	a = m.M
	b = m.StepsLeft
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
	eN = Fn5646(m, ad, J, aE, cm, aF, bx)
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
	Fn5647(m, z)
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
	cF = *(*int32)(unsafe.Add(a, _consts[51]))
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
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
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
		n = t
		o = y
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
	fx = Fn5646(m, aN, aK, aL, cK, aM, bF)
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
	Fn5647(m, A)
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
	fS = Fn5746(m, 0, 4)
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
		n = t
		o = y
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
	Fn4179(m, D, d)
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
		n = t
		o = y
		p = u
		q = 4
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4179(m, D, c)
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
		n = t
		o = y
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
		n = t
		o = bL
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
	gi = *(*int32)(unsafe.Add(a, _consts[52]))
	aX = gi
	goto bu
bv:
	m.StepsLeft = b - 1
	gk = Fn5659(m, aX, 24, 27866556)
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
	gr = Fn9473(m, bR, 27866628, bO)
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
		be = dg
		bf = F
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
	dn = di
	aj = c + 20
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
	be = Q
	bf = F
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
		n = bW
		o = aj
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
	g3 = Fn9238(m, aZ)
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
		n = al
		o = aj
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
	if a3 == 27866556 {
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
	Fn5123(m, V, 27866556)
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
	hM = Fn9483(m, a4, T)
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
	Fn5653(m, w, T)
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
	Fn5124(m, w, 25185337)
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
	if bi == 27866556 {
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
	Fn5123(m, Z, 27866556)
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
	iB = Fn9483(m, bj, X)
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
	Fn5653(m, x, X)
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
	Fn5124(m, x, 25185337)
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
	dd = be
	F = bf
	goto ai
aE:
	m.G0 = aB + 16
	m.StepsLeft = b
	return b5
}
func Fn4155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bu, bv, bw, bx, by, x, bz, bA, bB, bC, bD, bE, bF, F, A int32
	var c, aY, aZ, d, e, bG, bH, bI, bJ, bK, bL, bM, i, bN, a0, S int32
	var f, bO, bP, G, bQ, a1, aw, ax, T, ay, u, bR, a2, az, bS, a3 int32
	var bT, bU, aA, U, bV, V, bW, bX, bY, a4, bZ, a5, W, b0, g, b1 int32
	var a6, aB, B, b2, a7, b3, b4, b5, a8, j, b6, a9, ba, b7, H, bb int32
	var b8, b9, bc, X, Y, I, Z, ca, cb, cc, aC, cd, s, v, y, t int32
	var ce, aa, cf, cg, ch, J, ci, cj, ab, aD, aE, aF, ck, bd, cl, cm int32
	var cn, co, cp, aG, cq, cr, cs, ac, aH, aI, ct, cu, cv, cw, cx, cy int32
	var cz, aJ, cA, be, cB, cC, aK, cD, bf, cE, cF, bg, bh, cG, cH, cI int32
	var cJ, cK, cL, aL, cM, cN, cO, cP, cQ, K, L, N, O, cR, cS, cT int32
	var C, aM, D, ad, cU, bi, bj, aN, aO, ae, aP, cV, cW, cX, aQ, cY int32
	var h, bk, bl, af, cZ, bm, ag, w, c0, P, c1, aR, ah, aS, c2, aT int32
	var aU, aV, bn, c3, ai, Q, aj, ak, al, c4, c5, c6, aW, c7, am, an int32
	var ao, ap, aq, c8, c9, da, ar, as, at, au, av, db, dc, dd, aX, de int32
	var R, bo, bp, bq, br, bs, df, dg, dh, bt, di, dj, k, l, n, o int32
	var p, q, r, dk, dl, dm, dn, do, dp, z, dq, dr, ds int32
	_ = c9
	E = 0
	bu = m.G1
	if bu == 2 {
		goto i
	}
	F = l0
	A = l1
	c = l2
	aY = E
	aZ = E
	d = E
	e = E
j:
	bG = m.G1
	if bG == 2 {
		goto k
	}
	i = E
l:
	bN = m.G1
	if bN == 0 {
		goto m
	}
	S = aY
	f = aZ
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	T = F
	ay = A
	u = S
p:
	bR = m.G1
	if T != 0 {
		goto q
	}
	a2 = 1
r:
	az = 0
	bS = m.G1
	if base.B2i32(bS == az)|base.B2i32(i == az) != 0 {
		goto s
	}
	a3 = az
t:
	if a3 != 0 {
		goto u
	}
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	aA = T
	U = ay
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	V = aA
z:
	bW = m.G1
	if bW|V != 0 {
		goto A
	}
	W = u >> 1
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	g = W
d:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
	aB = U
	B = u
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	X = g
	Y = aB
	I = B
	Z = f
G:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	aC = X
I:
	cd = m.G1
	if cd == 0 {
		C = aC
		aM = Y
		D = I
		ad = Z
		goto e
	}
	s = aC
	v = Y
	y = I
	t = Z
b:
	ce = m.G1
	if ce != 0 {
		goto J
	}
	aa = 0
K:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	J = s
M:
	ci = m.G1
	if ci == 0 {
		goto N
	}
	ab = J
	aD = v
	aE = aa
	aF = t
O:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
Q:
	cQ = m.G1
	if cQ == 0 {
		goto R
	}
	K = ab
	L = aD
	N = aE
	O = aF
c:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
T:
	cT = m.G1
	if cT == 0 {
		goto U
	}
	C = K
	aM = L
	D = N
	ad = O
e:
	cU = m.G1
	if cU == 0 {
		goto V
	}
	bj = aM
W:
	aN = C
	aO = bj
	ae = D
	aP = ad
X:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
	aQ = aN
Z:
	cY = m.G1
	if cY == 0 {
		goto aa
	}
	h = aQ
	bk = aO
	bl = ae
	af = aP
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	ag = bk
	w = bl
ad:
	c0 = m.G1
	if c0 == 0 {
		goto ae
	}
	P = ag
af:
	c1 = m.G1
	if c1 == 0 {
		goto ag
	}
	ah = P
	aS = af
ah:
	c2 = m.G1
	if c2 == 0 {
		goto ai
	}
	ai = ah
	Q = w
	aj = aS
	ak = d
	al = e
aj:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(i == 7) != 0 {
		goto ak
	}
	aW = aj
al:
	c7 = m.G1
	if c7 == 0 {
		goto am
	}
an:
	am = ai
	an = Q
	ao = aW
	ap = ak
	aq = al
f:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
ap:
	ar = am
	as = an
	at = ao
	au = ap
	av = aq
g:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(i == 9) != 0 {
		goto aq
	}
	aX = h
ar:
	de = m.G1
	if de == 0 {
		goto as
	}
	R = aX
	bo = ar
	bp = as
	bq = at
	br = au
	bs = av
at:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(i == 10) != 0 {
		goto au
	}
	bt = c
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	F = bz
	A = bF
	c = bA
	aY = bB
	aZ = bC
	d = bD
	e = bE
	goto j
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = r
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 28
	m.StepsLeft = b
	return 0
k:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	i = bM
	goto l
m:
	a0 = 2
	S = a0
	f = base.B2i32(uint32(a0) <= uint32(F))
	goto n
o:
	if f != 0 {
		ab = F
		aD = A
		aE = S
		aF = f
		goto O
	}
	if F != 0 {
		goto ax
	}
	G = S
ay:
	bQ = base.B2i32(c == 0)
	if c == 0 {
		K = bQ
		L = A
		N = G
		O = f
		goto c
	}
	a1 = c & 3
	if a1 != 0 {
		K = a1
		L = A
		N = G
		O = f
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = aw & 2048
	if ax != 0 {
		K = aw
		L = ax
		N = G
		O = f
		goto c
	}
	T = base.B2i32(aw&16415 != 16389)
	ay = ax
	u = G
	goto p
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	G = bP
	goto ay
q:
	a2 = bR
	goto r
s:
	a3 = a2
	goto t
u:
	m.StepsLeft = b - 1
	Fn9568(m, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		k = T
		l = ay
		n = u
		o = f
		p = d
		q = e
		r = 0
		goto a
	}
	goto v
w:
	aA = -1
	U = base.B2i32(u == 2)
	goto x
y:
	if U != 0 {
		g = aA
		goto d
	}
	V = base.B2i32(u&1 == 0)
	goto z
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(i == 1) != 0 {
		goto az
	}
	a5 = V
aA:
	W = a5
	goto B
az:
	m.StepsLeft = b - 1
	bY = Fn7454(m, u)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	bZ = m.G1
	if bZ == a4 {
		k = V
		l = U
		n = u
		o = f
		p = d
		q = e
		r = a4
		goto a
	}
	a5 = bY
	goto aA
C:
	if W != 0 {
		g = W
		goto d
	}
	m.StepsLeft = b
	return 2
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = a6 & 8192
	B = a6
	goto E
F:
	if aB == 0 {
		goto aB
	}
	b5 = base.B2i32(B&4161536 != 32768)
	if B&4161536 != 32768 {
		s = g
		v = b5
		y = B
		t = f
		goto b
	}
	a8 = c + 12
aC:
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	b6 = base.B2i32(j == 0)
	if j == 0 {
		s = g
		v = b6
		y = j
		t = f
		goto b
	}
	a9 = j & 3
	if a9 != 0 {
		s = g
		v = a9
		y = j
		t = f
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	b7 = base.B2i32(ba&31 != 7)
	if ba&31 != 7 {
		s = g
		v = b7
		y = j
		t = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b8 = base.B2i32(H != bb)
	if H != bb {
		s = g
		v = b8
		y = j
		t = H
		goto b
	}
	b9 = base.B2i32(g == 1)
	if g == 1 {
		aN = g
		aO = b9
		ae = j
		aP = H
		goto X
	}
	bc = base.B2i32(1 < g)
	X = g - bc
	Y = bc
	I = j
	Z = H
	goto G
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b3 = base.B2i32(a7 != 1)
	if a7 != 1 {
		s = g
		v = b3
		y = B
		t = f
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a8 = b4
	goto aC
H:
	m.StepsLeft = b - 1
	cb = Fn4193(m, I, X)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		k = X
		l = Y
		n = I
		o = Z
		p = d
		q = e
		r = 2
		goto a
	}
	aC = cb
	goto I
J:
	aa = y
	goto K
L:
	m.StepsLeft = b - 1
	cg = Fn4193(m, c, s)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		k = s
		l = v
		n = aa
		o = t
		p = d
		q = e
		r = 3
		goto a
	}
	J = cg
	goto M
N:
	cj = base.B2i32(J != c)
	if J != c {
		C = J
		aM = cj
		D = aa
		ad = t
		goto e
	}
	m.StepsLeft = b
	return 2
P:
	bd = 0
	cl = m.G1
	if cl == 2 {
		goto aD
	}
	ac = ab
	aH = bd
	aI = 1
aE:
	ct = m.G1
	if ct == 2 {
		goto aF
	}
	aJ = bd
aG:
	cA = m.G1
	be = 0
	if base.B2i32(cA == be)|base.B2i32(aJ == be) != 0 {
		goto aH
	}
	aK = ac
aI:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(aJ == 1) != 0 {
		goto aJ
	}
aK:
	cF = m.G1
	if cF == 0 {
		goto aL
	}
aM:
	cP = m.G1
	if cP == 1 {
		k = ab
		l = aD
		n = aE
		o = aF
		p = d
		q = e
		r = 4
		goto a
	}
	goto Q
aD:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aG)))
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ac = cq
	aH = cr
	aI = cs
	goto aE
h:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bh
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bg
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aI
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	goto aM
aF:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aJ = cz
	goto aG
aH:
	m.StepsLeft = b - 1
	cB = Fn10851(m, ac, aH, aI)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		bg = ac
		bh = 0
		goto h
	}
	aK = cB
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5257(m, aK)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cE = m.G1
	if cE == bf {
		bg = aK
		bh = bf
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn5227(m, c)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		k = K
		l = L
		n = N
		o = O
		p = d
		q = e
		r = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bi = base.B2i32(C != D)
	if C != D {
		h = C
		bk = bi
		bl = D
		af = ad
		goto ab
	}
	bj = bi
	goto W
Y:
	m.StepsLeft = b - 1
	cW = Fn4080(m, c, ae)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		k = aN
		l = aO
		n = ae
		o = aP
		p = d
		q = e
		r = 6
		goto a
	}
	aQ = cW
	goto Z
aa:
	m.StepsLeft = b
	return aQ
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = bm & 8192
	w = bm
	goto ad
ae:
	if ag != 0 {
		R = h
		bo = ag
		bp = w
		bq = af
		br = d
		bs = e
		goto at
	}
	P = base.B2i32(h == 0)
	goto af
ag:
	if P != 0 {
		ar = P
		as = w
		at = af
		au = d
		av = e
		goto g
	}
	aR = h & 3
	if aR|w&2048 != 0 {
		ar = P
		as = w
		at = aR
		au = d
		av = e
		goto g
	}
	ah = w & 16781312
	aS = aR
	goto ah
ai:
	if ah != 0 {
		am = ah
		an = w
		ao = aS
		ap = d
		aq = e
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aU = h + 16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV <= aT {
		am = aU
		an = aT
		ao = aV
		ap = d
		aq = e
		goto f
	}
	bn = h + 20
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	ai = aU
	Q = aT
	aj = aV
	ak = c3
	al = bn
	goto aj
ak:
	m.StepsLeft = b - 1
	c5 = Fn5845(m, ak, Q, 4, aj)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		k = h
		l = ai
		n = Q
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	aW = c5
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(ai))) = Q
	*(*int32)(unsafe.Add(a, uint32(al))) = aW
	goto an
ao:
	m.StepsLeft = b - 1
	c9 = Fn7649(m, h)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		k = h
		l = am
		n = an
		o = ao
		p = ap
		q = aq
		r = 8
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	dc = Fn4080(m, c, h)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		k = h
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = 9
		goto a
	}
	aX = dc
	goto ar
as:
	m.StepsLeft = b
	return aX
au:
	m.StepsLeft = b - 1
	dg = Fn4080(m, c, R)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		k = R
		l = bo
		n = bp
		o = bq
		p = br
		q = bs
		r = 10
		goto a
	}
	bt = dg
	goto av
aw:
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = dj & -4161537
	m.StepsLeft = b
	return bt
}
func Fn4608(m *base.Module, l0 int32) int32 {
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
	bF = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(bF) <= uint32(H) {
		ac = x
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[54]))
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
	if bK&1 == 0 {
		goto ap
	}
	aJ = aI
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
	bL = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bL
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
	bO = *(*int32)(unsafe.Add(a, _consts[55]))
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
	bR = Fn9997(m, 25252286, 8)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = af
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
	ca = Fn10693(m, K, ag, 2)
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
	cq = Fn7454(m, n)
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
	cu = *(*int32)(unsafe.Add(a, _consts[56]))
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
	cx = Fn9997(m, 25251617, 17)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = ak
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
	cS = Fn10918(m, O, am, an, ao, a0)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[57]))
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
	da = Fn9997(m, 25251599, 17)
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
	*(*int32)(unsafe.Add(a, _consts[57])) = ap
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
	dv = Fn10918(m, T, ar, as, at, a5)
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
	if a9&-2 != 27751248 {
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
	dM = *(*int32)(unsafe.Add(a, _consts[24]))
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
	dP = *(*int32)(unsafe.Add(a, uint32(dO&16777215<<4)+uint32(_consts[58])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[25])))
	bb = dN
	goto a7
aa:
	m.StepsLeft = b - 1
	dR = Fn4607(m, V)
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
	if be&-2 != 27751248 {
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
	dX = *(*int32)(unsafe.Add(a, _consts[24]))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ&16777215<<4)+uint32(_consts[58])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[25])))
	bg = dY
	goto bd
ag:
	m.StepsLeft = b - 1
	d2 = Fn4607(m, aA)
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
func Fn4647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, _consts[24]))
	a6 = base.B2i32(a5 <= C)
	if a5 <= C {
		af = C
		ag = a6
		c = 0
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[25])))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[55]))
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
	b9 = Fn9997(m, 25252286, 8)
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
	*(*int32)(unsafe.Add(a, _consts[55])) = aa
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
	cs = Fn10693(m, J, ab, 2)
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
	cI = Fn7454(m, g)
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
	bb = 25361342
	bc = *(*int32)(unsafe.Add(a, _consts[59]))
	bd = base.B2i32(bc == d)
	if bd == 0 {
		goto ax
	}
	ai = bb
ay:
	cX = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn5083(m, P, 25203871, Q)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[61]))
	bf = base.B2i32(c != c3)
	if bf != 0 {
		an = bf
		goto S
	}
	G = k
	goto b
T:
	m.StepsLeft = b - 1
	c5 = Fn9545(m, w)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[61]))
	if base.B2i32(k != c8)&base.B2i32(E != 1048576) == 0 {
		goto aC
	}
	bg = 25361342
	bh = *(*int32)(unsafe.Add(a, _consts[59]))
	if k != bh {
		goto aD
	}
	ap = bg
aE:
	db = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn5083(m, R, 25203871, f)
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
	dD = Fn4608(m, h)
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
	dG = Fn4615(m, aF)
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
	dL = Fn9543(m, W, aH, aG)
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
func Fn4761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	dG = *(*int32)(unsafe.Add(a, _consts[4]))
	V = dG
	goto aD
aE:
	m.StepsLeft = b - 1
	dI = Fn4011(m, V, t)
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
	Fn4015(m, j, 0, t, U, j)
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
	aG = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn10872(m, 25235486, 2, bY)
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
	es = Fn11083(m, aH, ac, ad, aN, ae, ae, ae, ae, ad)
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
	eJ = Fn11084(m, K)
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
	aV = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn10872(m, 25235486, 2, cj)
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
	fd = Fn11083(m, aW, al, aR, aS, O, O, O, O, O)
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
	Fn5653(m, ap, c)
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
	Fn5653(m, ar, f)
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
	f8 = Fn7669(m, aw, 7, 25170098, 3361)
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
	Fn4084(m, v, bq, 0, bs, br, bp)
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
	gz = *(*int32)(unsafe.Add(a, _consts[62]))
	ax = gz
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5083(m, ax, 25290144, 0)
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
	gE = *(*int32)(unsafe.Add(a, _consts[62]))
	bw = gE
	goto au
av:
	m.StepsLeft = b - 1
	Fn5083(m, bw, 25290144, 0)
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
func Fn4805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, dd, de, df, dg, dh, y, di, dj, dk, dl, dm, dn, do, dp, bQ int32
	var h, l, z, i, bR, bS, bT, dq, dr, ds, dt, du, dv, dw, n, dx int32
	var dy, bU, bV, aO, dz, aP, bW, aQ, bX, dA, ac, dB, aR, dC, dD, bY int32
	var dE, aS, dF, bZ, dG, b0, b1, O, P, A, G, dH, dI, b2, aT, dJ int32
	var dK, dL, dM, dN, ad, dO, dP, dQ, dR, E, ae, b3, aU, dS, dT, dU int32
	var dV, dW, dX, dY, aV, dZ, d0, af, d1, b4, d2, d3, o, d4, aW, d5 int32
	var d6, b5, d7, d8, b6, d9, b7, b8, b9, ea, eb, ec, ed, ee, ef, ag int32
	var eg, eh, ei, aX, ej, H, ek, ca, ah, el, I, em, en, eo, ep, eq int32
	var ai, er, es, et, eu, aY, cb, cc, cd, ev, ew, ex, ey, ez, eA, eB int32
	var aZ, eC, eD, ce, aj, a0, eE, cf, cg, ch, J, K, ci, a1, ak, cj int32
	var eF, ck, eG, a2, cl, al, Q, a3, a4, R, S, a5, a6, eH, cm, cn int32
	var eI, eJ, am, co, eK, a7, eL, an, ao, eM, eN, cp, eO, cq, cr, cs int32
	var eP, eQ, eR, eS, eT, eU, ap, eV, eW, eX, ct, cu, eY, a8, eZ, aq int32
	var a9, cv, e0, e1, T, e2, e3, e4, ba, e5, ar, as, at, e6, p, e7 int32
	var e8, e9, fa, fb, U, fc, fd, fe, ff, fg, bb, bc, cw, cx, cy, fh int32
	var fi, fj, fk, fl, fm, fn, bd, fo, fp, cz, be, bf, fq, cA, cB, cC int32
	var cD, L, bg, bh, bi, cE, fr, cF, fs, bj, cG, au, bk, bl, V, bm int32
	var ft, cH, cI, fu, fv, av, fw, W, fx, cJ, fy, cK, fz, cL, cM, fA int32
	var fB, fC, fD, fE, fF, X, fG, fH, fI, cN, fJ, cO, bn, c, k, fK int32
	var cP, cQ, bo, d, aw, fL, fM, bp, q, fN, fO, fP, fQ, cR, ax, fR int32
	var cS, fS, Y, fT, B, cT, fU, fV, cU, cV, fW, Z, fX, fY, bq, ay int32
	var az, fZ, f0, f1, br, f2, cW, j, C, f3, f4, cX, cY, f5, f6, bs int32
	var aA, f7, bt, f8, f9, ga, gb, gc, aB, gd, ge, gf, gg, aa, aC, bu int32
	var bv, gh, gi, gj, gk, gl, gm, gn, aD, gp, cZ, gq, gr, F, gs, aE int32
	var gt, c0, c1, bw, gu, gv, c2, gw, bx, gx, by, gy, gz, gA, bz, bA int32
	var bB, bC, gB, gC, gD, gE, gF, gG, aF, gH, gI, gJ, bD, gK, bE, gL int32
	var g, f, e, gM, aG, gN, gO, gP, gQ, gR, gS, aH, gT, gU, gV, gW int32
	var aI, bF, bG, bH, gX, gY, gZ, g0, g1, g2, g3, g4, c3, c4, g5, g6 int32
	var c5, g7, g8, g9, ha, hb, hc, hd, aJ, he, hf, hg, c6, hh, aK, hi int32
	var hj, aL, hk, hl, hm, c7, aM, N, aN, hn, bI, c8, c9, bJ, bK, bL int32
	var ho, da, db, dc, bM, bN, bO, bP, hp, hq, hr, r, s, t, u, v int32
	var w, x, hs, ht, hu, hv, hw, hx, D, hy, hz, hA int32
	ab = 0
	dd = m.G1
	if dd == 2 {
		goto w
	}
	bQ = l0
	h = l1
	l = l2
	z = l3
	i = l4
	bR = ab
	bS = ab
	bT = ab
x:
	dq = m.G1
	if dq == 2 {
		goto y
	}
	n = ab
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
	ah = O
H:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(n == 1) != 0 {
		goto I
	}
	a8 = h
J:
	eZ = m.G1
	if eZ == 0 {
		bn = ah
		c = a8
		k = H
		goto k
	}
	aq = ah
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
		bn = aq
		c = ba
		k = T
		goto k
	}
	ar = aq
	as = ba
	at = T
l:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
	cO = as
Q:
	bn = ar
	c = cO
	k = at
k:
	fK = m.G1
	if fK == 0 {
		goto R
	}
	bo = bn
	d = l
	aw = z
S:
	fL = m.G1
	if fL == 0 {
		goto T
	}
	bp = bo
	q = aw
U:
	fN = m.G1
	if fN == 0 {
		goto V
	}
	ax = bp
W:
	fR = m.G1
	if fR == 0 {
		goto X
	}
	Y = ax
Y:
	fT = m.G1
	if fT == 0 {
		goto Z
	}
	ay = Y
	az = i
aa:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(n == 4) != 0 {
		goto ab
	}
	br = c
ac:
	f2 = m.G1
	if f2 == 0 {
		aM = ay
		N = br
		aN = az
		goto e
	}
	cW = ay
	j = br
	C = az
ad:
	f3 = m.G1
	if f3 == 0 {
		goto ae
	}
	aA = cW
af:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(n == 5) != 0 {
		goto ag
	}
	bE = j
ah:
	gL = m.G1
	if gL == 0 {
		aM = aA
		N = bE
		aN = C
		goto e
	}
	g = aA
	f = bE
	e = C
a:
	gM = m.G1
	if gM != 0 {
		goto ai
	}
	aG = A + 12
aj:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(n == 6) != 0 {
		goto ak
	}
	aK = aG
al:
	hi = m.G1
	if hi == 0 {
		goto am
	}
	aL = f
an:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(n == 7) != 0 {
		goto ao
	}
	c7 = aL
ap:
	aM = aK
	N = c7
	aN = e
e:
	hn = m.G1
	if hn == 0 {
		goto aq
	}
	bJ = aM
	bK = N
	bL = aN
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
	aO = 0
	dz = m.G0
	aP = dz - 16
	m.G0 = aP
	bW = *(*int32)(unsafe.Add(a, _consts[63]))
	if bW == aO {
		goto ax
	}
	ac = bW
ay:
	if ac != 0 {
		goto az
	}
aA:
	aR = ac
o:
	m.StepsLeft = b - 1
	dC = Fn5629(m, aR)
	a = m.M
	b = m.StepsLeft
	bY = dC
aB:
	m.StepsLeft = b - 1
	Fn5754(m, bY, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + 16
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = dE
aC:
	dF = base.B2i32(aS&8192 == 0)
	if aS&8192 == 0 {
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
	aS = bV
	goto aC
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	bY = dD
	goto aB
ax:
	m.StepsLeft = b - 1
	aQ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	if aQ == 0 {
		aR = aO
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if bX == 0 {
		aR = aO
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	ac = dA
	goto ay
az:
	dB = *(*int32)(unsafe.Add(a, _consts[64]))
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
		ar = O
		as = h
		at = P
		goto l
	case 1:
		aq = O
		a9 = h
		cv = P
		goto K
	default:
	}
	goto D
E:
	aT = 0
	dJ = m.G1
	if dJ == 2 {
		goto aG
	}
	E = l
	ae = z
	b3 = aT
	aU = aT
aH:
	dS = m.G1
	if dS == 2 {
		goto aI
	}
	aV = aT
aJ:
	dZ = m.G1
	if dZ == 0 {
		goto aK
	}
	af = b3
aL:
	d1 = m.G1
	b4 = 0
	if base.B2i32(d1 == b4)|base.B2i32(aV == b4) != 0 {
		goto aM
	}
	o = af
aN:
	d4 = m.G1
	if d4 != 0 {
		goto aO
	}
	aW = base.B2i32(E <= 0)
aP:
	d5 = m.G1
	if d5 == 0 {
		goto aQ
	}
aR:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aV == 1) != 0 {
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
	H = aX
	goto F
aG:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 16
	dN = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(ad)))
	dP = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	E = dO
	ae = dR
	b3 = dP
	aU = dQ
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
	ag = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = E
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b8
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	aX = 0
	goto g
aI:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aV = dY
	goto aJ
aK:
	d0 = *(*int32)(unsafe.Add(a, _consts[4]))
	af = d0
	goto aL
aM:
	m.StepsLeft = b - 1
	d2 = Fn4011(m, af, E)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		b7 = af
		b8 = aU
		b9 = 0
		goto p
	}
	o = d2
	goto aN
aO:
	aW = aU
	goto aP
aQ:
	if aW != 0 {
		goto f
	}
	if ae == 0 {
		goto f
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4015(m, o, 0, E, ae, o)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	d7 = m.G1
	if d7 == b5 {
		b7 = o
		b8 = aW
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
	aX = o
	goto g
aV:
	aX = o
	goto g
G:
	ca = base.B2i32(l < 2)
	if l < 2 {
		ar = ca
		as = h
		at = H
		goto l
	}
	ah = ca
	goto H
I:
	I = 0
	em = m.G1
	if em == 2 {
		goto aW
	}
	aY = H
	cb = I
	cc = I
	cd = I
aX:
	ev = m.G1
	if ev == 2 {
		goto aY
	}
	aZ = I
aZ:
	eC = m.G1
	if eC == 0 {
		goto a0
	}
	J = aY
	K = cb
	ci = I
	a1 = cc
	ak = cd
	cj = I
a1:
	eF = m.G1
	if eF == 0 {
		goto a2
	}
	a5 = J
	a6 = K
a3:
	eH = m.G1
	cm = 0
	if base.B2i32(eH == cm)|base.B2i32(aZ == cm) != 0 {
		goto a4
	}
a5:
	eJ = m.G1
	if eJ == 0 {
		goto a6
	}
	am = a5
	co = a6
a7:
	eK = m.G1
	if eK != 0 {
		goto a8
	}
	a7 = ak + 12
a9:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aZ == 1) != 0 {
		goto ba
	}
	cp = am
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
		r = ah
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
	ai = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ai)))
	es = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	et = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aY = er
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
	ap = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cq
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a1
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
	aZ = eB
	goto aZ
a0:
	eD = m.G0
	ce = 16
	aj = eD - ce
	m.G0 = aj
	a0 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aY
	eE = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(eE+ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = cg & 2147418113
	J = cf
	K = ch
	ci = base.B2i32(ch == 858980353)
	a1 = a0
	ak = aj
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
	al = J
	Q = K
be:
	if Q == 858980353 {
		R = al
		S = Q
		goto c
	}
	a3 = base.B2i32(Q == 1145307137)
	if Q == 1145307137 {
		R = al
		S = a3
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(al-4)))
	if a4 != 0 {
		am = a4
		co = a3
		goto a7
	}
	R = a4
	S = a3
c:
	a5 = R
	a6 = S
	goto a3
bd:
	ck = J
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ck-4)))
	a2 = eG & -4
	cl = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cl&2 == 0 {
		ck = a2
		goto bf
	}
	al = a2
	Q = cl & 2147418113
	goto be
a4:
	cn = 0
	m.StepsLeft = b - 1
	Fn10872(m, 25235486, 2, cn)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		cq = a5
		cr = a6
		cs = cn
		goto r
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	a7 = co
	goto a9
ba:
	an = 1
	ao = 0
	m.StepsLeft = b - 1
	eM = Fn11083(m, a1, am, an, a7, ao, ao, ao, ao, an)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == an {
		cq = am
		cr = a7
		cs = an
		goto r
	}
	cp = eM
	goto bb
bc:
	m.G0 = ak + 16
	ct = cp
	goto q
L:
	e1 = *(*int32)(unsafe.Add(a, uint32(z)))
	T = e1
	goto M
N:
	m.StepsLeft = b - 1
	e3 = Fn11084(m, T)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		r = aq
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
	av = bm
br:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(bd == 1) != 0 {
		goto bs
	}
	cK = av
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
		r = ar
		s = as
		t = l
		u = z
		v = i
		w = at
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
	X = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bg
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
	bf = *(*int32)(unsafe.Add(a, _consts[51]))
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
	au = L
	bk = bh
bw:
	if bk == 858980353 {
		V = au
		goto d
	}
	if bk == 1145307137 {
		V = au
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(au-4)))
	if bl != 0 {
		av = bl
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
	au = bj
	bk = cG & 2147418113
	goto bw
bo:
	cI = 0
	m.StepsLeft = b - 1
	Fn10872(m, 25235486, 2, cI)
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
	W = 0
	m.StepsLeft = b - 1
	fx = Fn11083(m, bg, av, bb, bc, W, W, W, W, W)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	fy = m.G1
	if fy == cJ {
		cL = av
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
	aw = cP
	goto S
T:
	if bo != 0 {
		*(*int32)(unsafe.Add(a, uint32(aw))) = 10
		fM = *(*int32)(unsafe.Add(a, uint32(G+20)))
		bp = base.B2i32(d&1 == 0)
		q = fM
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G+20))) = k
	*(*int32)(unsafe.Add(a, uint32(aw))) = c
	goto n
V:
	if bp != 0 {
		goto h
	}
	if c&1 == 0 {
		goto h
	}
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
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
	aM = fQ
	N = cR
	aN = i
	goto e
h:
	ax = base.B2i32(d == 0)
	goto W
by:
	cR = -1
	goto bz
X:
	if ax != 0 {
		g = ax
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
	Y = fS&31 - 4
	goto Y
Z:
	switch Y {
	case 0:
		cW = Y
		j = c
		C = i
		goto ad
	case 1:
	default:
		g = Y
		f = c
		e = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cT = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fX = base.B2i32(Z != B)
	if Z != B {
		g = fX
		f = c
		e = Z
		goto a
	}
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	bq = fY & 4
	if bq != 0 {
		g = bq
		f = c
		e = Z
		goto a
	}
	ay = bq
	az = Z
	goto aa
ab:
	m.StepsLeft = b - 1
	f0 = Fn9668(m, d, c)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		r = ay
		s = c
		t = d
		u = q
		v = az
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
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	bs = f6 & 2
	if bs != 0 {
		g = bs
		f = j
		e = C
		goto a
	}
	aA = bs
	goto af
ag:
	bt = 0
	f8 = m.G1
	if f8 == 2 {
		goto bA
	}
	aa = d
	aC = j
	bu = bt
	bv = bt
bB:
	gh = m.G1
	if gh == 2 {
		goto bC
	}
	aD = bt
bD:
	gp = m.G1
	cZ = 0
	if base.B2i32(gp == cZ)|base.B2i32(aD == cZ) != 0 {
		goto bE
	}
	F = bu
bF:
	gs = m.G1
	if gs != 0 {
		goto bG
	}
	aE = base.B2i32(F == 2)
bH:
	gt = m.G1
	if gt == 0 {
		goto bI
	}
	bw = aa
bJ:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(aD == 1) != 0 {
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
	if base.B2i32(gy == 0)|base.B2i32(aD == 2) != 0 {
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
		r = aA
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
	aB = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(aB)))
	ge = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aa = gd
	aC = gg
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
	aF = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bz
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bB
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
	aD = gn
	goto bD
bE:
	m.StepsLeft = b - 1
	gq = Fn7453(m, aa, aC)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		bz = aa
		bA = bu
		bB = bv
		bC = 0
		goto j
	}
	F = gq
	goto bF
bG:
	aE = bv
	goto bH
bI:
	if aE != 0 {
		by = aa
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
	gv = Fn7454(m, F)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	gw = m.G1
	if gw == c2 {
		bz = bw
		bA = F
		bB = aE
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
	Fn4503(m, by, aC, 25240266)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		bz = by
		bA = F
		bB = aE
		bC = 2
		goto j
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aG = g
	goto aj
ak:
	gO = m.G1
	if gO == 2 {
		goto bR
	}
	aI = d
	bF = 135
	bG = 1
	bH = aG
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
	c5 = aI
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
		r = aG
		s = f
		t = d
		u = q
		v = e
		w = k
		x = 6
		goto b
	}
	aK = c6
	goto al
bR:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 16
	gS = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(aH)))
	gU = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = gT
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
	aJ = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bH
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
	g5 = Fn10918(m, aI, bF, bG, bH, c4)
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
	aL = hj
	goto an
ao:
	m.StepsLeft = b - 1
	hl = Fn4236(m, aK, d, aL)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		r = aK
		s = aL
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
	Fn4806(m, bN, bM, bO, bP, G)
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
func Fn5250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d1 = *(*int32)(unsafe.Add(a, _consts[66]))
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
	aT = 25400664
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
	eo = Fn9562(m, 120)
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
	Fn9413(m, D, aZ, aT, al)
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
	eO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	l = eN
	a0 = eQ
	cu = eR
	a1 = eO
	a2 = eP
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
	e2 = Fn8397(m)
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
	cw = *(*int32)(unsafe.Add(a, _consts[67]))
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
	fb = *(*int32)(unsafe.Add(a, _consts[68]))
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
	fd = Fn12686(m, aq, a5, V, ap)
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
	fh = *(*int32)(unsafe.Add(a, _consts[69]))
	a9 = fh
	ba = A + 12
	goto be
bf:
	cB = 1
	m.StepsLeft = b - 1
	fj = Fn11004(m, a8, a9, cB, ba)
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
	fy = Fn9663(m, J, E)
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
	as = 25404708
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
	fX = *(*int32)(unsafe.Add(a, _consts[6]))
	bj = fX
	goto bu
bv:
	cU = 0
	m.StepsLeft = b - 1
	fZ = Fn9555(m, bj, as, bi, cU)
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
	bm = 25384634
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
	gz = Fn9408(m, bl, bm, X)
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
	bq = 25404251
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
	g7 = Fn9408(m, bp, bq, Y)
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
	hs = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	q = hr
	bt = hu
	db = hv
	bu = hs
	bv = ht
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
	hG = Fn8397(m)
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
	dd = *(*int32)(unsafe.Add(a, _consts[67]))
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
	hP = *(*int32)(unsafe.Add(a, _consts[68]))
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
	hR = Fn12686(m, aC, by, ac, aB)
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
	hV = *(*int32)(unsafe.Add(a, _consts[69]))
	bC = hV
	bD = B + 12
	goto cc
cd:
	di = 1
	m.StepsLeft = b - 1
	hX = Fn11004(m, bB, bC, di, bD)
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
	ic = Fn9663(m, J, Z)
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
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	af = Fn12742(m, bz)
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
	Fn12745(m, v)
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
	eL = Fn4651(m, aj, bv, ad)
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
	eS = Fn12728(m, dv)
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
	eU = Fn5358(m, v, cv, bs, bt, ad, cw)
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
	Fn12745(m, v)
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
	e7 = Fn4651(m, G, bv, ad)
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
func Fn5378(m *base.Module, l0 int32) int32 {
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
	Fn9568(m, c)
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
	F = 27753232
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
	Fn5123(m, ac, F)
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
	Fn5124(m, v, az)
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
	bH = Fn11144(m)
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
	Fn5653(m, c, h)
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
	bM = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn5083(m, ai, 25385866, ah)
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
	Fn5227(m, H)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[70]))
	aO = d1
	goto a9
ba:
	bR = 0
	m.StepsLeft = b - 1
	Fn5083(m, aO, 25167197, bR)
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
	ej = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(ej) <= uint32(R) {
		aV = al
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn5083(m, ak, 25386014, an)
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
	bZ = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bZ
	ew = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	m.StepsLeft = b - 1
	b0 = Fn10856(m, ew)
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
	b3 = Fn11144(m)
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
	Fn5653(m, s, e)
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
		e1 = *(*int32)(unsafe.Add(a, _consts[71]))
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
	e3 = Fn4221(m, aq, a5, a5)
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
	fj = *(*int32)(unsafe.Add(a, _consts[70]))
	as = fj
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5083(m, as, 25262395, d)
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
	fo = *(*int32)(unsafe.Add(a, _consts[70]))
	at = d + 16
	au = fo
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5083(m, au, 25385898, at)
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
	ft = *(*int32)(unsafe.Add(a, _consts[72]))
	bf = ft
	goto aB
aC:
	fv = m.G1
	if fv == 2 {
		goto bF
	}
	av = bf
	bg = 25214877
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
	fK = Fn5209(m, av, bg)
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
	Fn5257(m, bi)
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
func Fn5413(m *base.Module, l0 int32) int32 {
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
	d8 = Fn12569(m, J, aU)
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
	ec = Fn12537(m, ai, J)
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
		eq = *(*int32)(unsafe.Add(a, _consts[72]))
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
	eN = Fn12577(m, N, ak, al)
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
	eR = Fn12540(m, am, N, ak, al)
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
	e6 = 28749812
	*(*int32)(unsafe.Add(a, _consts[72])) = 20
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
	e8 = *(*int32)(unsafe.Add(a, _consts[72]))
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
	ft = Fn4604(m, ar)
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
	fB = Fn4651(m, p, y, ar)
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
	ge = Fn12569(m, P, bh)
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
	gi = Fn12537(m, aw, P)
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
	gy = *(*int32)(unsafe.Add(a, _consts[72]))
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
	gV = Fn12577(m, S, az, aA)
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
	gZ = Fn12540(m, aB, S, az, aA)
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
	he = 28749812
	*(*int32)(unsafe.Add(a, _consts[72])) = 20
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
	cL = *(*int32)(unsafe.Add(a, _consts[72]))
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
	hE = Fn4604(m, aG)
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
	hK = Fn4651(m, z, E, aG)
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
	in = Fn12569(m, X, bG)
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
	ir = Fn12537(m, aL, X)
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
	iG = *(*int32)(unsafe.Add(a, _consts[72]))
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
	i2 = Fn12577(m, Z, aN, aO)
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
	i6 = Fn12540(m, aP, Z, aN, aO)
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
	*(*int32)(unsafe.Add(a, _consts[72])) = 20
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
func Fn5739(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, U, V, W, X, Y, k, Z, aa, ab, d, A, B, ac, ad, ae int32
	var af, ag, ah, ai, C, aj, ak, D, l, b, al, am, n, E, o, F int32
	var G, an, e, H, ao, g, p, ap, aq, I, ar, as, at, au, J, av int32
	var K, aw, q, L, N, ax, O, r, ay, az, s, aA, P, Q, aB, aC int32
	var aD, aE, aF, h, aG, aH, aI, aJ, t, u, v, R, aK, aL, aM, aN int32
	var aO, aP, aQ, S, aR, aS, f, w, x, aT, T, y, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, i, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, z, be, bf, bg int32
	_ = aU
	j = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	d = l0
	A = j
	B = j
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	C = j
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	l = A
	b = B
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	s = l
k:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(C == P) != 0 {
		goto l
	}
a:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = Z
	A = ab
	B = aa
	goto e
o:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = s
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 12
	m.StepsLeft = c
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	C = ai
	goto g
h:
	ak = m.G0
	D = ak - 16
	m.G0 = D
	l = base.B2i32(d == 0)
	b = D
	goto i
j:
	if l != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if am == 0 {
		goto a
	}
	n = 0
	E = *(*int32)(unsafe.Add(a, _consts[63]))
	if E == n {
		goto p
	}
	e = E
q:
	H = e + 156
	if e != 0 {
		goto r
	}
s:
	g = e
	p = H
b:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if ap == 1 {
		goto t
	}
u:
	if g == 0 {
		goto v
	}
	J = g + 328
w:
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	K = av
x:
	q = p
	L = K
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if N != 0 {
		goto z
	}
	O = 0
A:
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	ay = O & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if az == r {
		goto a
	}
	s = b + 4
	goto k
B:
	aw = *(*int32)(unsafe.Add(a, uint32(e+328)))
	q = H
	L = aw
	goto y
p:
	o = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	F = 156
	if o == 0 {
		g = n
		p = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if G == 0 {
		g = n
		p = F
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(G+12)))
	e = an
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, _consts[64]))
	if ao == 0 {
		goto B
	}
	goto s
t:
	aq = *(*int32)(unsafe.Add(a, _consts[74]))
	I = aq + 616
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar != 0 {
		J = I
		goto w
	}
	goto u
v:
	as = *(*int32)(unsafe.Add(a, _consts[74]))
	at = *(*int32)(unsafe.Add(a, uint32(as+32)))
	au = *(*int32)(unsafe.Add(a, uint32(at+328)))
	K = au
	goto x
z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N+8))))
	O = ax
	goto A
l:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto C
	}
	t = d
	u = 2844
	v = s
	R = Q
D:
	aK = m.G1
	if aK == 2 {
		goto E
	}
	S = Q
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
	w = u
	x = R
H:
	aT = m.G1
	T = 0
	if base.B2i32(aT == T)|base.B2i32(S == T) != 0 {
		goto I
	}
J:
	aW = m.G1
	if aW == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		goto o
	}
	goto a
C:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = aG
	u = aH
	v = aI
	R = aJ
	goto D
L:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = y
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	goto c
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	S = aQ
	goto F
G:
	aS = m.G0
	f = aS - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	w = f + 8
	x = f
	goto H
I:
	y = 0
	m.StepsLeft = c - 1
	aU = Fn9454(m, t, 4467, y, w, y)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto L
	}
	goto J
K:
	m.G0 = x + 16
	goto c
m:
	m.G0 = b + 16
	goto n
}
func Fn5947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	at = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	Fn10045(m, r, 2895, 2896, c)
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
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	Fn10044(m, B, 2897, c)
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
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	br = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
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
func Fn5992(m *base.Module, l0 int32) int32 {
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
	c4 = Fn5994(m, o, c, d, ag)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[62]))
	aD = c7
	a9 = bZ
	goto D
E:
	m.StepsLeft = b - 1
	Fn5083(m, aD, 25231866, 0)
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
	bk = 2926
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
	dy = Fn9454(m, aO, bk, cf, bl, cg)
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
	dO = *(*int32)(unsafe.Add(a, _consts[62]))
	aQ = dO
	goto W
X:
	m.StepsLeft = b - 1
	Fn5083(m, aQ, 25231866, 0)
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
	dT = *(*int32)(unsafe.Add(a, _consts[62]))
	by = dT
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5083(m, by, 25231826, ac)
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
func Fn6004(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bK, bL, bM, bN, bO, g, bP, bQ, bR, bS, bT, bU, bV, bW, b int32
	var d, aR, aS, aT, aU, aj, C, bX, bY, bZ, b0, b1, b2, b3, h, b4 int32
	var b5, aV, b6, ak, b7, b8, b9, ca, al, aW, cb, am, aX, cc, cd, aY int32
	var aZ, a0, a1, an, ce, a2, cf, cg, ao, ch, a3, x, N, y, D, ci int32
	var ap, a4, a5, O, E, a6, aq, a7, a8, P, ar, as, F, Q, at, au int32
	var cj, ck, G, a9, cl, cm, av, aw, ax, ay, ba, cn, bb, co, cp, bc int32
	var bd, be, cq, R, az, cr, aA, cs, bf, S, T, i, ct, bg, cu, cv int32
	var bh, cw, cx, bi, bj, bk, bl, n, e, bm, aB, z, aC, cy, cz, U int32
	var cA, cB, bn, cC, V, W, j, cD, bo, cE, cF, bp, H, X, cG, aD int32
	var aE, cH, cI, aF, cJ, A, cK, aG, Y, aH, cL, cM, I, J, K, cN int32
	var bq, br, bs, aI, bt, bu, bv, cO, Z, aJ, aa, ab, L, ac, ad, cP int32
	var ae, cQ, cR, cS, bw, cT, aK, cU, bx, af, ag, cV, aL, cW, cX, cY int32
	var cZ, c0, ah, c1, c2, c3, c4, f, o, by, bz, c5, c6, c7, c8, c9 int32
	var da, db, bA, dc, aM, dd, aN, aO, B, de, bB, df, dg, aP, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, ai, dq, dr, ds, dt, bC, bD, bE, bF int32
	var bG, bH, bI, du, dv, dw, p, q, r, s, t, u, v, w, dx, dy int32
	var dz, dA, dB, dC, k, dD, dE, dF, bJ int32
	var dG, dH, dI, aQ, dJ, dK int64
	l = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	b = l0
	d = l1
	aR = l
	aS = l
	aT = l
	aU = l
	aj = l
	C = l
k:
	bX = m.G1
	if bX == 2 {
		goto l
	}
	h = l
m:
	b4 = m.G1
	if b4 == 0 {
		goto n
	}
	x = aR
	N = aS
	y = aT
	D = aU
o:
	ci = m.G1
	if ci == 0 {
		goto p
	}
	S = x
	T = N
	i = aj
q:
	ct = m.G1
	bg = 0
	if base.B2i32(ct == bg)|base.B2i32(h == bg) != 0 {
		goto r
	}
	bh = S
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	bj = d
	bk = bh
	bl = D
u:
	n = bj
	e = bk
	bm = T
	aB = y
	z = bl
	aC = C
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cy = m.G1
	if cy == 0 {
		goto w
	}
	U = bm
x:
	cA = m.G1
	if cA == 0 {
		goto y
	}
	V = U
	W = aB
	j = aC
z:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
B:
	cF = m.G1
	if cF == 0 {
		goto C
	}
	H = V
	X = W
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	aE = X
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
H:
	aF = aE
f:
	cJ = m.G1
	if cJ == 0 {
		goto I
	}
	Y = H
	aH = aF
J:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	I = Y
	J = aH
	K = j
c:
	cN = m.G1
	if cN == 0 {
		goto M
	}
	bt = n
	bu = e
	bv = z
N:
	cO = m.G1
	if cO == 0 {
		goto d
	}
	Z = bt
	aJ = bu
	aa = I
	ab = J
	L = bv
	ac = i
	ad = K
O:
	cP = m.G1
	if cP == 0 {
		goto P
	}
	ae = Z
Q:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	bw = ae
S:
	cT = m.G1
	if cT == 0 {
		goto T
	}
	aK = bw
U:
	cU = m.G1
	if cU == 0 {
		goto V
	}
	af = aK
	ag = aJ
W:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	bC = af
	bD = ag
	bE = aa
	bF = ab
	bG = L
	bH = ac
	bI = ad
Z:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
d:
	dw = m.G1
	if dw == 0 {
		goto ab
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
	g = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = bP
	d = bW
	aR = bQ
	aS = bR
	aT = bS
	aU = bT
	aj = bU
	C = bV
	goto k
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = w
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 32
	m.StepsLeft = c
	return 0
l:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	h = b3
	goto m
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = b5 & 16777216
	if aV != 0 {
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ca & -16777217
ad:
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al&31 != 26 {
		goto b
	}
	if al&127002 == 53274 {
		goto b
	}
	if al&131072 != 0 {
		goto ae
	}
	aW = 1610612736
af:
	am = aW
ag:
	aX = 66584576
	if am&aX != aX {
		goto ah
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc+16))))
	aY = cd
ai:
	aZ = aY - 20
	a0 = 39
	if uint32(aZ) < uint32(a0) {
		goto aj
	}
	a1 = a0
ak:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an&32768 == 0 {
		goto al
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a2 = ce
am:
	if uint32(int32(uint32(a1)>>3)) < uint32(a2) {
		goto an
	}
	ao = an
ao:
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = 32768
	x = ao
	N = ao & a3
	y = aV
	D = ch & a3
	goto o
ac:
	b6 = m.G0
	ak = b6 - 16
	m.G0 = ak
	b7 = *(*int32)(unsafe.Add(a, _consts[63]))
	if b7 == 0 {
		goto ap
	}
aq:
	m.G0 = ak + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b9 | 16777216
	goto ad
ap:
	m.StepsLeft = c - 1
	b8 = Fn11144(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b8
	goto aq
b:
	cb = *(*int32)(unsafe.Add(a, uint32(b+8)))
	am = cb
	goto ag
ae:
	aW = 1879048193
	goto af
ah:
	aY = int32(uint32(am)>>17)&508 + 12
	goto ai
aj:
	a1 = aZ
	goto ak
al:
	a2 = int32(uint32(an)>>16) & 15
	goto am
an:
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf | 32768
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = cg
	goto ao
p:
	if N != 0 {
		Z = d
		aJ = x
		aa = N
		ab = y
		L = D
		ac = aj
		ad = C
		goto O
	}
	ap = b + 16
	if D == 0 {
		goto ar
	}
	if y != 0 {
		goto as
	}
	bf = 27754080
at:
	S = int32(uint32(x)>>16) & 15
	T = bf
	i = ap
	goto q
ar:
	a4 = 15
	a5 = int32(uint32(x)>>20) & a4
	O = int32(uint32(x)>>16) & a4
	if a5 != O {
		goto au
	}
	be = d + 16
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cq
	if O == 0 {
		az = a5
		goto g
	}
	R = O << 3
	if R == 0 {
		az = R
		goto g
	}
	bJ = 20
	base.MemoryCopy(m, b+bJ, d+bJ, R)
	az = R
g:
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = cr&-15728641 | O<<20
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cs&983040 | aA&-983041
	bC = d
	bD = aA
	bE = az
	bF = y
	bG = be
	bH = ap
	bI = C
	goto Z
au:
	E = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = int32(uint32(a6) >> 20)
	a7 = aq & 15
	if a7 == E {
		goto e
	}
	a8 = 16
	P = d + a8
	ar = b + 20
	as = b + a8
	if a7 != 1 {
		goto av
	}
	ax = E
	ay = E
aw:
	ba = ay + P
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cn == 0 {
		goto e
	}
	bb = 3
	dI = *(*int64)(unsafe.Add(a, uint32(d+20+ay<<(uint(bb)%32))))
	*(*int64)(unsafe.Add(a, uint32(ar+ax<<(uint(bb)%32)))) = dI
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(ax+as))) = uint8(co)
e:
	cp = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = 16
	bd = int32(uint32(a6)>>(uint(bc)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b))) = cp&-16711681 | bd<<20 | bd<<(uint(bc)%32)
	m.StepsLeft = c
	return b
av:
	F = E
	Q = 0
	at = E
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = at + P
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cj != 0 {
		goto ay
	}
	G = F
az:
	a9 = au + 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cl != 0 {
		goto aA
	}
	av = G
aB:
	aw = at + 2
	if aq&14 != aw {
		F = av
		Q = Q + 16
		at = aw
		goto ax
	}
	if aq&1 == 0 {
		goto e
	}
	ax = av
	ay = aw
	goto aw
ay:
	dG = *(*int64)(unsafe.Add(a, uint32(Q+P+4)))
	*(*int64)(unsafe.Add(a, uint32(ar+F<<3))) = dG
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(F+as))) = uint8(ck)
	G = F + 1
	goto az
aA:
	dH = *(*int64)(unsafe.Add(a, uint32(Q+P+12)))
	*(*int64)(unsafe.Add(a, uint32(ar+G<<3))) = dH
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	*(*uint8)(unsafe.Add(a, uint32(G+as))) = uint8(cm)
	av = G + 1
	goto aB
as:
	bf = 27753968
	goto at
r:
	m.StepsLeft = c - 1
	cu = Fn9418(m, i, T, S)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		p = d
		q = S
		r = T
		s = y
		t = D
		u = i
		v = C
		w = 0
		goto a
	}
	bh = cu
	goto s
t:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = int32(uint32(cx)>>20) & 15
	if bi == 0 {
		goto d
	}
	bj = d + 16
	bk = d + 24
	bl = bi
	goto u
w:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = base.B2i32(cz == 0)
	goto x
y:
	if U != 0 {
		I = U
		J = aB
		K = aC
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = e - 4
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	V = bn
	W = cC
	j = cB
	goto z
A:
	m.StepsLeft = c - 1
	Fn9443(m, i, W, j)
	a = m.M
	c = m.StepsLeft
	bo = 1
	cE = m.G1
	if cE == bo {
		p = n
		q = e
		r = V
		s = W
		t = z
		u = i
		v = j
		w = bo
		goto a
	}
	goto B
C:
	bp = *(*int32)(unsafe.Add(a, uint32(V)))
	H = bp
	X = base.B2i32(bp == 0)
	goto D
E:
	if X != 0 {
		aF = X
		goto f
	}
	aD = H & 3
	if aD != 0 {
		aF = aD
		goto f
	}
	aE = aD
	goto F
G:
	m.StepsLeft = c - 1
	Fn5653(m, b, H)
	a = m.M
	c = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		p = n
		q = e
		r = H
		s = aE
		t = z
		u = i
		v = j
		w = 2
		goto a
	}
	goto H
I:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = base.B2i32(A == 0)
	if A == 0 {
		I = A
		J = cK
		K = j
		goto c
	}
	aG = A & 3
	if aG != 0 {
		I = A
		J = aG
		K = j
		goto c
	}
	Y = A
	aH = aG
	goto J
K:
	m.StepsLeft = c - 1
	Fn5653(m, b, Y)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = n
		q = e
		r = Y
		s = aH
		t = z
		u = i
		v = j
		w = 3
		goto a
	}
	goto L
M:
	bq = 1
	br = n + bq
	bs = e + 8
	aI = z - bq
	if aI != 0 {
		n = br
		e = bs
		bm = I
		aB = J
		z = aI
		aC = K
		goto v
	}
	bt = br
	bu = bs
	bv = aI
	goto N
P:
	if L != 0 {
		aK = Z
		goto U
	}
	ae = Z + 16
	goto Q
R:
	m.StepsLeft = c - 1
	cR = Fn9452(m, ae, 2927, b)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		p = ae
		q = aJ
		r = aa
		s = ab
		t = L
		u = ac
		v = ad
		w = 4
		goto a
	}
	bw = cR
	goto S
T:
	m.StepsLeft = c
	return b
V:
	bx = 16
	af = aK + bx
	ag = b + bx
	goto W
X:
	aL = 0
	cW = m.G1
	if cW == 2 {
		goto aC
	}
	f = ag
	o = af
	by = aL
	bz = aL
aD:
	c5 = m.G1
	if c5 == 2 {
		goto aE
	}
	bA = aL
aF:
	dc = m.G1
	if dc == 0 {
		goto aG
	}
	aO = by
	B = bz
aH:
	de = m.G1
	bB = 0
	if base.B2i32(de == bB)|base.B2i32(bA == bB) != 0 {
		goto aI
	}
	aP = aO
aJ:
	dh = m.G1
	if dh == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dt = m.G1
	if dt == 1 {
		p = af
		q = ag
		r = aa
		s = ab
		t = L
		u = ac
		v = ad
		w = 5
		goto a
	}
	goto Y
aC:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 16
	c0 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	f = c1
	o = c2
	by = c4
	bz = c3
	goto aD
aL:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aO
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	goto h
aE:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bA = db
	goto aF
aG:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 5 <= uint32(aM) {
		goto aM
	}
	aN = 0
aN:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(f))) = aQ
	aO = aN
	B = int32(int64(aN) + int64(int32(12)<<(uint(aM)%32)))
	goto aH
aM:
	dd = *(*int32)(unsafe.Add(a, uint32(aM<<3)+uint32(_consts[76])))
	aN = dd << 2
	goto aN
aI:
	m.StepsLeft = c - 1
	df = Fn5822(m, B)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aL
	}
	aP = df
	goto aJ
aK:
	di = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = di
	dJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(f))) = dK
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aP
	if B == 0 {
		goto i
	}
	if B == 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o+20)))
	base.MemoryCopy(m, aP, dj, B)
i:
	goto h
aa:
	m.StepsLeft = c - 1
	Fn5755(m, b)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		p = bC
		q = bD
		r = bE
		s = bF
		t = bG
		u = bH
		v = bI
		w = 6
		goto a
	}
	goto d
ab:
	m.StepsLeft = c
	return b
}
func Fn6101(m *base.Module, l0 int32) int32 {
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
	Fn9568(m, d)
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
	ci = Fn4013(m, 2, R)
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
	Fn5991(m, o, 3062, c)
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
	cB = Fn6028(m, o, U, w)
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
	cY = Fn4013(m, 2, X)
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
	dg = Fn9450(m, aa, c, B)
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
	dD = Fn4013(m, 2, ae)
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
	Fn5991(m, p, 3062, c)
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
	dV = Fn6028(m, p, af, E)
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
	ei = Fn4013(m, 2, ak)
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
	Fn5227(m, F)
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
func Fn6374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cb, cc, cd, ce, cf, s, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var d, u, c, G, bb, H, bc, az, B, cp, cq, cr, cs, ct, cu, cv int32
	var e, cw, cx, bd, V, f, cy, W, X, cz, be, bf, cA, cB, aA, cC int32
	var aB, Y, cD, Z, cE, cF, cG, cH, cI, aC, cJ, cK, cL, v, I, bg int32
	var cM, cN, cO, cP, cQ, cR, cS, aD, cT, C, cU, cV, bh, bi, bj, aa int32
	var ab, cW, aE, bk, cX, bl, cY, cZ, c0, bm, c1, bn, ac, ad, c2, bo int32
	var c3, c4, bp, bq, br, c5, c6, c7, c8, c9, da, aF, db, dc, dd, bs int32
	var bt, de, g, df, ae, dg, J, bu, af, ag, ah, dh, ai, di, dj, dk int32
	var dl, dm, aG, dn, do, dp, K, bv, bw, dq, dr, ds, dt, du, dv, dw int32
	var L, dx, dy, bx, by, w, bz, N, dz, dA, dB, bA, dC, dD, aH, dE int32
	var aj, dF, O, dG, dH, bB, dI, ak, dJ, bC, dK, al, dL, dM, dN, aI int32
	var dO, aJ, dP, dQ, dR, am, an, ao, dS, dT, dU, dV, dW, dX, aK, dY int32
	var dZ, d0, bD, d1, bE, d2, bF, bG, bH, d3, bI, bJ, aL, aM, P, d4 int32
	var Q, R, d5, d6, d7, ap, d8, aN, d9, ea, eb, ec, ed, aO, ee, ef int32
	var eg, D, bK, bL, eh, ei, ej, ek, el, em, en, aq, eo, ep, aP, ar int32
	var S, eq, bM, er, es, as, et, eu, ev, bN, bO, ew, bP, ex, ey, ez int32
	var aQ, eA, eB, eC, eD, aR, aS, aT, eE, eF, eG, eH, eI, eJ, aU, eK int32
	var eL, eM, eN, eO, at, eP, bQ, eQ, eR, bR, x, bS, E, y, eS, eT int32
	var T, h, eU, bT, eV, eW, eX, eY, eZ, e0, e1, e2, aV, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, bU, fb, fc, fd, fe, ff, fg, fh, bV, fi, fj int32
	var fk, fl, fm, fn, fo, au, fp, aW, fq, fr, bW, bX, fs, av, ft, bY int32
	var bZ, fu, b0, aw, ax, F, fv, fw, fx, z, fy, b1, aX, fz, fA, fB int32
	var i, fC, aY, fD, b2, aZ, a0, a1, a2, fE, fF, fG, U, fH, fI, fJ int32
	var b3, a3, b4, b5, b6, fK, fL, a4, fM, fN, fO, fP, fQ, fR, a5, fS int32
	var fT, fU, ay, a6, a7, fV, fW, fX, fY, fZ, f0, f1, a8, f2, b7, f3 int32
	var f4, a9, f5, b8, f6, f7, b9, ca, f8, f9, ga, gb, gc, gd, ba, ge int32
	var gf, gg, gh, gi, j, k, l, n, o, p, q, r, gj, gk, gl, gm int32
	var gn, gp, t, gq, gr, gs int32
	var gt, gu int64
	_, _ = fb, fI
	A = 0
	cb = m.G1
	if cb == 2 {
		goto n
	}
	d = l0
	u = l1
	c = l2
	G = l3
	bb = A
	H = A
	bc = A
	az = A
	B = A
o:
	cp = m.G1
	if cp == 2 {
		goto p
	}
	e = A
q:
	cw = m.G1
	if cw == 0 {
		goto r
	}
	V = bb
	f = bc
s:
	cy = m.G1
	if cy == 0 {
		goto t
	}
	W = V
	X = az
u:
	cz = m.G1
	be = 0
	if base.B2i32(cz == be)|base.B2i32(e == be) != 0 {
		goto v
	}
	aA = W
w:
	cC = m.G1
	if cC == 0 {
		x = aA
		bS = H
		E = X
		y = B
		goto x
	}
	aB = aA
	Y = X
y:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	g = H
A:
	df = m.G1
	if df != 0 {
		goto B
	}
	ae = base.B2i32(g == 0)
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	af = ae
	ag = Y
	ah = B
E:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	bE = af
G:
	d2 = m.G1
	if d2 == 0 {
		aL = ag
		aM = ah
		P = g
		goto e
	}
	bF = bE
	bG = ag
	bH = ah
H:
	d3 = m.G1
	if d3 != 0 {
		goto I
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = bI
	bJ = bI
J:
	aL = bG
	aM = bH
	P = bJ
e:
	d4 = m.G1
	if d4 == 0 {
		goto K
	}
	Q = aL
	R = aM
L:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	ap = P
N:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	eO = m.G1
	if eO != 0 {
		goto Q
	}
	at = f + 8
R:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	bR = g
T:
	x = ap
	bS = bR
	E = Q
	y = at
x:
	eS = m.G1
	if eS == 0 {
		goto U
	}
	T = u
	h = bS
V:
	eU = m.G1
	if E != 0 {
		goto W
	}
	bT = 1
X:
	if bT != 0 {
		goto Y
	}
	bX = d
Z:
	fs = m.G1
	if fs != 0 {
		goto aa
	}
	av = base.B2i32(h == 0)
ab:
	ft = m.G1
	if ft == 0 {
		goto ac
	}
	aw = av
	ax = T
	F = E
ad:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(e == 8) != 0 {
		goto ae
	}
	z = ax
af:
	fy = m.G1
	if fy == 0 {
		goto ag
	}
	aX = aw
ah:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 9) != 0 {
		goto ai
	}
	i = aX
aj:
	fC = m.G1
	if fC == 0 {
		goto ak
	}
	a1 = c
	a2 = h
al:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 10) != 0 {
		goto am
	}
	U = a2
an:
	fH = m.G1
	if fH == 0 {
		goto ao
	}
	b3 = i
	a3 = z
	b4 = a1
	b5 = U
	b6 = F
ap:
	fK = m.G1
	if fK == 0 {
		goto aq
	}
	a4 = b3
ar:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 11) != 0 {
		goto as
	}
at:
	gi = m.G1
	if gi == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 36
	cf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(s)+32))
	co = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cg
	u = co
	c = ch
	G = ci
	bb = cj
	H = ck
	bc = cl
	az = cm
	B = cn
	goto o
a:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = r
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = q
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 36
	m.StepsLeft = b
	return 0
p:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	e = cv
	goto q
r:
	cx = m.G0
	bd = cx - 112
	m.G0 = bd
	V = base.B2i32(d != 2)
	f = bd
	goto s
t:
	if V != 0 {
		aB = V
		Y = az
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	W = f + 104
	X = 1
	goto u
v:
	bf = 0
	m.StepsLeft = b - 1
	cA = Fn8278(m, bf, W)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = d
		k = u
		l = c
		n = W
		o = H
		p = X
		q = B
		r = bf
		goto a
	}
	aA = cA
	goto w
z:
	Z = 0
	cE = m.G1
	if cE == 2 {
		goto av
	}
	v = d
	I = Z
	bg = Z
aw:
	cM = m.G1
	if cM == 2 {
		goto ax
	}
	aD = Z
ay:
	cT = m.G1
	if cT != 0 {
		goto az
	}
	C = base.B2i32(v == 0)
aA:
	cU = m.G1
	if cU == 0 {
		goto aB
	}
	bj = Z
	aa = I
	ab = C
aC:
	cW = m.G1
	if cW == 0 {
		goto aD
	}
aE:
	cX = m.G1
	bl = 0
	if base.B2i32(cX == bl)|base.B2i32(aD == bl) != 0 {
		goto aF
	}
aG:
	cZ = m.G1
	if cZ == 0 {
		goto aH
	}
aI:
	c0 = m.G1
	if c0 == 0 {
		goto aJ
	}
	ac = aa
	ad = ab
c:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(aD == 1) != 0 {
		goto aK
	}
aL:
	c4 = m.G1
	if c4 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = 1
	de = m.G1
	if de == bt {
		j = d
		k = u
		l = c
		n = aB
		o = H
		p = Y
		q = B
		r = bt
		goto a
	}
	g = bs
	goto A
av:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	cK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	v = cJ
	I = cL
	bg = cK
	goto aw
g:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = br
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = v
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bp
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	bs = 0
	goto f
ax:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aD = cS
	goto ay
az:
	C = bg
	goto aA
aB:
	if C != 0 {
		ac = I
		ad = C
		goto c
	}
	if v&3 != 0 {
		ac = I
		ad = C
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if cV&31 != 12 {
		ac = I
		ad = C
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bi = bh & -2
	bj = bi
	aa = bh
	ab = bi
	goto aC
aD:
	aE = bj
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 27860268 {
		goto aI
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aE+52)))
	if bk != 0 {
		aE = bk
		goto aN
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5123(m, ab, 27860268)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		bp = aa
		bq = ab
		br = 0
		goto g
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bm = v + 20
	if aa&1 != 0 {
		goto aO
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = c1
aP:
	bs = bn
	goto f
aO:
	bn = bm
	goto aP
aK:
	m.StepsLeft = b - 1
	Fn5124(m, v, 25248761)
	a = m.M
	b = m.StepsLeft
	bo = 1
	c3 = m.G1
	if c3 == bo {
		bp = ac
		bq = ad
		br = bo
		goto g
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ae = aB
	goto C
D:
	if ae != 0 {
		bF = ae
		bG = Y
		bH = B
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = J
	bu = base.B2i32(J == 0)
	if J == 0 {
		aL = J
		aM = bu
		P = g
		goto e
	}
	af = f + 104
	ag = J
	ah = bu
	goto E
F:
	ai = 0
	di = m.G1
	if di == 2 {
		goto aQ
	}
	K = af
	bv = ai
	bw = ai
aR:
	dq = m.G1
	if dq == 2 {
		goto aS
	}
	L = ai
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	w = bv
	bz = ai
	N = bw
aV:
	dz = m.G1
	if dz == 0 {
		goto aW
	}
aX:
	dB = m.G1
	bA = 0
	if base.B2i32(dB == bA)|base.B2i32(L == bA) != 0 {
		goto aY
	}
	aH = w
aZ:
	dE = m.G1
	if dE == 0 {
		goto a0
	}
a1:
	aj = aH
a2:
	dF = m.G1
	if dF != 0 {
		goto a3
	}
	O = N + 12
a4:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(L == 1) != 0 {
		goto a5
	}
	ak = aj
a6:
	dJ = m.G1
	if dJ == 0 {
		goto a7
	}
	al = ak
a8:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(L == 2) != 0 {
		goto a9
	}
ba:
	dN = m.G1
	if dN == 0 {
		goto bb
	}
	aI = al
bc:
	dO = m.G1
	if dO == 0 {
		goto bd
	}
	aJ = aI
be:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(L == 3) != 0 {
		goto bf
	}
bg:
	dR = m.G1
	if dR == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d1 = m.G1
	if d1 == 1 {
		j = d
		k = u
		l = c
		n = af
		o = g
		p = ag
		q = ah
		r = 2
		goto a
	}
	bE = bD
	goto G
aQ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aG)))
	do = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	K = dn
	bv = do
	bw = dp
	goto aR
b:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ao
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = am
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = N
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	bD = 0
	goto h
aS:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	L = dw
	goto aT
aU:
	dy = m.G0
	bx = dy - 16
	m.G0 = bx
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	w = by
	bz = base.B2i32(by == 0)
	N = bx
	goto aV
aW:
	if bz != 0 {
		goto i
	}
	if w&3 != 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if dA&31 == 5 {
		aj = w
		goto a2
	}
i:
	goto aX
aY:
	m.StepsLeft = b - 1
	dC = Fn7669(m, w, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		am = K
		an = w
		ao = 0
		goto b
	}
	aH = dC
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(K))) = aH
	goto a1
a3:
	O = K
	goto a4
a5:
	m.StepsLeft = b - 1
	dH = Fn9629(m, aj, O)
	a = m.M
	b = m.StepsLeft
	bB = 1
	dI = m.G1
	if dI == bB {
		am = O
		an = aj
		ao = bB
		goto b
	}
	ak = dH
	goto a6
a7:
	if ak != 0 {
		aI = ak
		goto bc
	}
	bC = *(*int32)(unsafe.Add(a, _consts[77]))
	dK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if dK != 0 {
		aJ = bC
		goto be
	}
	al = bC
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5083(m, al, 25258182, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		am = O
		an = al
		ao = 2
		goto b
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.G0 = N + 16
	bD = aI
	goto h
bf:
	m.StepsLeft = b - 1
	Fn5083(m, aJ, 25221152, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		am = O
		an = aJ
		ao = 3
		goto b
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bJ = bF
	goto J
K:
	Q = base.B2i32(g == 0)
	R = f + 104
	goto L
M:
	m.StepsLeft = b - 1
	d6 = Fn8278(m, P, R)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		j = d
		k = u
		l = c
		n = P
		o = g
		p = Q
		q = R
		r = 3
		goto a
	}
	ap = d6
	goto N
O:
	aN = 0
	d9 = m.G1
	if d9 == 2 {
		goto bi
	}
	D = d
	bK = aN
	bL = aN
bj:
	eh = m.G1
	if eh == 2 {
		goto bk
	}
	aq = aN
bl:
	eo = m.G1
	if eo == 0 {
		goto bm
	}
	ar = bK
	S = bL
bn:
	eq = m.G1
	bM = 0
	if base.B2i32(eq == bM)|base.B2i32(aq == bM) != 0 {
		goto bo
	}
	as = ar
bp:
	et = m.G1
	eu = m.G1
	if eu != 0 {
		goto bq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bN = base.B2i32(ev == 0)
br:
	if bN != 0 {
		goto bs
	}
	bO = 1
bt:
	if bO != 0 {
		goto bu
	}
bv:
	eD = m.G1
	if eD == 0 {
		goto bw
	}
j:
	eN = m.G1
	if eN == 1 {
		j = d
		k = u
		l = c
		n = ap
		o = g
		p = Q
		q = R
		r = 4
		goto a
	}
	goto P
bi:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	ef = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	D = ee
	bK = eg
	bL = ef
	goto bj
d:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aT
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aS
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 12
	goto j
bk:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	aq = en
	goto bl
bm:
	ep = m.G0
	aP = ep - 16
	m.G0 = aP
	ar = aP + 12
	S = aP
	goto bn
bo:
	m.StepsLeft = b - 1
	er = Fn5299(m, 3944, D, ar)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		aR = D
		aS = ar
		aT = 0
		goto d
	}
	as = er
	goto bp
bq:
	bN = as
	goto br
bs:
	bO = et
	goto bt
bu:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aq == 1) != 0 {
		goto bx
	}
by:
	ey = m.G1
	if ey == 0 {
		goto bz
	}
	aQ = D
bA:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aq == 2) != 0 {
		goto bB
	}
bC:
	eC = m.G1
	if eC == 0 {
		goto bD
	}
	goto bv
bx:
	m.StepsLeft = b - 1
	Fn8261(m, D)
	a = m.M
	b = m.StepsLeft
	bP = 1
	ex = m.G1
	if ex == bP {
		aR = D
		aS = as
		aT = bP
		goto d
	}
	goto by
bz:
	ez = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aQ = ez
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5291(m, aQ)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		aR = aQ
		aS = as
		aT = 2
		goto d
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.G0 = S + 16
	goto j
Q:
	at = R
	goto R
S:
	bQ = 0
	m.StepsLeft = b - 1
	eQ = Fn8269(m, g, at, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		j = d
		k = u
		l = c
		n = ap
		o = g
		p = Q
		q = at
		r = 5
		goto a
	}
	bR = eQ
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[72])) = 58
	eT = *(*int32)(unsafe.Add(a, _consts[72]))
	T = eT
	h = 0
	goto V
W:
	bT = eU
	goto X
Y:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 6) != 0 {
		goto bE
	}
bF:
	fo = m.G1
	if fo != 0 {
		goto bG
	}
	au = f + 8
bH:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(e == 7) != 0 {
		goto bI
	}
	bW = au
bJ:
	bX = bW
	goto Z
bE:
	eW = m.G1
	if eW == 2 {
		goto bK
	}
	aV = d
bL:
	e3 = m.G1
	e4 = m.G1
	if e4 == 2 {
		goto bM
	}
	bU = 0
bN:
	if base.B2i32(e3 == 0)|base.B2i32(bU == 0) != 0 {
		goto bO
	}
k:
	fn = m.G1
	if fn == 1 {
		j = d
		k = T
		l = c
		n = x
		o = h
		p = E
		q = y
		r = 6
		goto a
	}
	goto bF
bK:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aV = e2
	goto bL
bP:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 0
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + bV
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aV
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + bV
	goto k
bM:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	bU = fa
	goto bN
bO:
	m.StepsLeft = b - 1
	fb = Fn8265(m, aV)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bP
	}
	goto k
bG:
	au = d
	goto bH
bI:
	aW = 0
	m.StepsLeft = b - 1
	fq = Fn8269(m, au, aW, aW, aW)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		j = au
		k = T
		l = c
		n = x
		o = h
		p = E
		q = y
		r = 7
		goto a
	}
	bW = fq
	goto bJ
aa:
	av = bX
	goto ab
ac:
	if av != 0 {
		b3 = av
		a3 = T
		b4 = c
		b5 = h
		b6 = E
		goto ap
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if bY < 0 {
		goto bQ
	}
	bZ = bY
bR:
	fu = *(*int32)(unsafe.Add(a, _consts[78]))
	b0 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = b0
	aw = fu
	ax = b0
	F = bZ
	goto ad
bQ:
	*(*int32)(unsafe.Add(a, _consts[72])) = 8
	bZ = -1
	goto bR
ae:
	m.StepsLeft = b - 1
	fw = Fn5645(m, ax, aw, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		j = aw
		k = ax
		l = c
		n = x
		o = h
		p = F
		q = y
		r = 8
		goto a
	}
	z = fw
	goto af
ag:
	b1 = z + 12
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	aX = b1
	goto ah
ai:
	m.StepsLeft = b - 1
	fA = Fn6375(m, z)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		j = aX
		k = z
		l = c
		n = x
		o = h
		p = F
		q = y
		r = 9
		goto a
	}
	i = fA
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c | 40
	*(*int32)(unsafe.Add(a, uint32(i+4))) = h
	*(*int32)(unsafe.Add(a, uint32(i+8))) = F
	if G != 0 {
		goto bS
	}
	if c&4096 == 0 {
		aZ = c
		a0 = h
		goto l
	}
	aY = i + 76
	fD = *(*int32)(unsafe.Add(a, uint32(aY)))
	b2 = fD | 256
	*(*int32)(unsafe.Add(a, uint32(aY))) = b2
	aZ = b2
	a0 = aY
l:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = 3135
	*(*int32)(unsafe.Add(a, uint32(i+16))) = 0
	a1 = aZ
	a2 = a0
	goto al
bS:
	gt = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(i+76))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(i+68))) = gu
	aZ = c
	a0 = h
	goto l
am:
	m.StepsLeft = b - 1
	fF = Fn5822(m, 8)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		j = i
		k = z
		l = a1
		n = x
		o = a2
		p = F
		q = y
		r = 10
		goto a
	}
	U = fF
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(U))) = i
	fI = 28507360
	fJ = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = fJ
	m.G0 = f + 112
	m.StepsLeft = b
	return z
aq:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+104))
	a4 = fL
	goto ar
as:
	fN = m.G1
	if fN == 2 {
		goto bT
	}
	ay = 25236487
	a6 = a3
	a7 = a4
bU:
	fV = m.G1
	if fV == 2 {
		goto bV
	}
	a8 = 0
bW:
	f2 = m.G1
	b7 = 0
	if base.B2i32(f2 == b7)|base.B2i32(a8 == b7) != 0 {
		goto bX
	}
	a9 = ay
bY:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(a8 == 1) != 0 {
		goto bZ
	}
b0:
	f7 = m.G1
	if f7 == 0 {
		goto b1
	}
b2:
	gh = m.G1
	if gh == 1 {
		j = a4
		k = a3
		l = b4
		n = x
		o = b5
		p = b6
		q = y
		r = 11
		goto a
	}
	goto at
bT:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 12
	fR = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(a5)))
	fT = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ay = fS
	a6 = fT
	a7 = fU
	goto bU
m:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ca
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = b9
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a7
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	goto b2
bV:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	a8 = f1
	goto bW
bX:
	m.StepsLeft = b - 1
	f3 = Fn5219(m, ay, a6, a7)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		b9 = ay
		ca = 0
		goto m
	}
	a9 = f3
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5257(m, a9)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	f6 = m.G1
	if f6 == b8 {
		b9 = a9
		ca = b8
		goto m
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6449(m *base.Module, l0 int32, l1 int32) int32 {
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
	dm = Fn10885(m, q, 3473, aF, aF)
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
	ds = Fn7642(m, q)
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
	Fn9568(m, H)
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
	Fn6314(m, o, bW)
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
	eb = *(*int32)(unsafe.Add(a, _consts[70]))
	Z = eb
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5083(m, Z, 25238491, 0)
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
	Fn10197(m)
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
	ei = *(*int32)(unsafe.Add(a, _consts[70]))
	aa = ei
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5083(m, aa, 27754704, 0)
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
	en = *(*int32)(unsafe.Add(a, _consts[70]))
	aQ = en
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5083(m, aQ, 25249255, 0)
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
	P = 25313978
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
	eZ = Fn11027(m)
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
	e3 = Fn11149(m, ad)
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
	e8 = Fn5091(m, 0, ae, af, P, D)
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
	fb = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aT
	fc = *(*int32)(unsafe.Add(a, _consts[81]))
	aU = fb
	aV = fc
	aW = t + 12
	goto b2
b3:
	b6 = 1
	m.StepsLeft = b - 1
	fe = Fn11004(m, aU, aV, b6, aW)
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
	ft = Fn9585(m, c, ag, 256, ah, u)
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
	fy = Fn6571(m, n, ai, v)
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
	Fn9584(m, a2, a3)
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
	gm = *(*int32)(unsafe.Add(a, _consts[71]))
	al = gm
	am = ci ^ R - ci
	goto ci
cj:
	a6 = 1
	m.StepsLeft = b - 1
	gp = Fn4221(m, al, a6, a6)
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
	gF = *(*int32)(unsafe.Add(a, _consts[70]))
	an = gF
	goto at
au:
	m.StepsLeft = b - 1
	Fn5083(m, an, 25238491, 0)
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
	Fn5227(m, E)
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
	gN = *(*int32)(unsafe.Add(a, _consts[70]))
	ao = gN
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5083(m, ao, 25238491, 0)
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
	m.StepsLeft = b - 1
	cw = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cw
	bl = cw
	bm = bk
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn10196(m, bl)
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
	hm = *(*int32)(unsafe.Add(a, _consts[70]))
	at = hm
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5083(m, at, 27754704, 0)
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
	hr = *(*int32)(unsafe.Add(a, _consts[72]))
	hs = *(*int32)(unsafe.Add(a, uint32(bn+24)))
	bo = hs
	bp = hr
	goto aP
aQ:
	hu = m.G1
	if hu == 2 {
		goto cB
	}
	au = 25258371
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
	hK = Fn5219(m, au, br, bs)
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
	Fn5257(m, bu)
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
func Fn6481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, cv, cw, cx, cy, cz, E, cA, cB, cC, cD, v, w, d, bo, cE int32
	var cF, cG, cH, cI, cJ, cK, e, cL, U, cM, cN, o, bp, cO, bq, p int32
	var cP, cQ, cR, br, bs, bt, aA, V, cS, bu, cT, cU, bv, y, c, cV int32
	var W, cW, bw, cX, bx, cY, by, cZ, c0, bz, X, bA, Y, F, c1, bB int32
	var c2, c3, c4, n, c5, bC, c6, G, bD, bE, Z, r, z, c7, bF, bG int32
	var aB, c8, H, c9, da, db, dc, dd, I, de, df, dg, dh, di, J, A int32
	var bH, bI, aC, dj, dk, dl, dm, dn, do, dp, aa, dq, dr, bJ, ds, dt int32
	var aD, s, du, ab, dv, bK, dw, dx, ac, dy, dz, ad, dA, dB, bL, dC int32
	var aE, dD, dE, dF, aF, aG, aH, dG, bM, dH, dI, dJ, aI, aJ, aK, aL int32
	var aM, dK, dL, dM, dN, dO, dP, K, dQ, dR, dS, dT, aN, dU, dV, B int32
	var dW, aO, dX, dY, dZ, d0, d1, L, d2, d3, d4, d5, aP, aQ, bN, bO int32
	var d6, d7, d8, d9, ea, eb, ec, bP, ed, ee, aR, ae, aS, af, ef, bQ int32
	var eg, eh, ag, ei, bR, ej, ek, el, em, en, eo, N, ep, eq, er, es int32
	var et, bS, bT, bU, aT, eu, bV, ev, ew, ex, ey, ez, aU, eA, bW, eB int32
	var eC, eD, eE, eF, eG, eH, bX, eI, bY, eJ, ah, eK, bZ, b0, eL, eM int32
	var q, eN, b1, b2, b3, eO, b4, eP, eQ, eR, eS, eT, eU, eV, aV, eW int32
	var eX, eY, aW, eZ, aX, e0, O, ai, aj, ak, e1, b5, e2, e3, e4, e5 int32
	var e6, aY, e7, e8, e9, al, aZ, a0, fa, fb, fc, fd, fe, ff, fg, a1 int32
	var fh, b6, fi, fj, a2, fk, b7, fl, fm, b8, b9, fn, fo, fp, fq, fr int32
	var fs, a3, ft, fu, fv, fw, fx, P, Q, C, R, fy, fz, fA, ca, a4 int32
	var a5, a6, fB, fC, am, fD, fE, fF, a7, an, ao, ap, fG, a8, fH, fI int32
	var fJ, fK, fL, cb, fM, fN, cc, cd, fO, fP, fQ, fR, fS, fT, fU, ce int32
	var fV, fW, a9, cf, ba, bb, fX, cg, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var ch, f6, f7, f8, f9, ga, gb, aq, gc, gd, ge, bc, ar, as, at, gf int32
	var gg, au, gh, gi, gj, ci, cj, bd, ck, gk, gl, gm, be, bf, gn, gp int32
	var gq, gr, gs, gt, bg, gu, gv, gw, av, bh, bi, gx, gy, gz, gA, gB int32
	var gC, gD, bj, gE, cl, gF, gG, bk, gH, cm, gI, gJ, cn, co, gK, gL int32
	var gM, gN, gO, gP, bl, gQ, gR, gS, gT, gU, f, g, h, i, j, gV int32
	var gW, gX, gY, gZ, g0, S, g1, g2, g3 int32
	var g4, D, g5, cp, k, g6, bm, g7, cq, cr, t, g8, g9, x, cs, ct int64
	var u, aw, T, bn, ax, ay, cu, l int64
	_ = dH
	az = 0
	cv = m.G1
	if cv == 2 {
		goto o
	}
	v = l0
	w = l1
	d = l2
	bo = az
	D = 0
p:
	cE = m.G1
	if cE == 2 {
		goto q
	}
	e = az
r:
	cL = m.G1
	if cL != 0 {
		goto s
	}
	U = base.B2i32(v <= 0)
t:
	cM = m.G1
	if cM == 0 {
		goto u
	}
	o = U
	bp = az
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	aA = v
	V = w
x:
	cS = m.G1
	bu = 0
	if base.B2i32(cS == bu)|base.B2i32(e == bu) != 0 {
		goto y
	}
	bv = aA
z:
	y = V
	c = bv
b:
	cV = m.G1
	if cV != 0 {
		goto A
	}
	W = base.B2i32(o&1 == 0)
B:
	cW = m.G1
	if W|cW == 0 {
		goto C
	}
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	cp = D
E:
	by = W
	k = cp
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	Y = by
	F = o
H:
	c1 = m.G1
	if Y != 0 {
		goto I
	}
	bB = 1
J:
	if bB != 0 {
		goto K
	}
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	Z = Y
	r = d
	z = F
N:
	c7 = m.G1
	if c7 == 0 {
		goto O
	}
	aB = Z
P:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
R:
	aN = aB
f:
	dU = m.G1
	if dU == 0 {
		goto S
	}
	B = aN
T:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
	t = k
V:
	et = m.G1
	if et == 0 {
		goto W
	}
	aT = c
X:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
	aX = aT
Z:
	e0 = m.G1
	if e0 == 0 {
		goto aa
	}
	O = aX
	ai = B
	aj = r
	ak = z
	aw = t
g:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	fx = m.G1
	if fx == 0 {
		goto ad
	}
	P = O
	Q = ai
	C = aj
	R = ak
	T = aw
c:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	fA = m.G1
	if fA == 0 {
		goto ag
	}
	ca = P
	a4 = Q
	a5 = C
	a6 = R
	bn = T
ah:
	fB = m.G1
	if fB == 0 {
		goto ai
	}
	am = ca
aj:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
al:
	fF = m.G1
	if fF == 0 {
		goto am
	}
	a7 = am
	an = a4
	ao = a5
	ap = a6
	ax = bn
an:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
ap:
	ga = m.G1
	if ga == 0 {
		goto aq
	}
	aq = a7
ar:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	ge = m.G1
	if ge == 0 {
		goto au
	}
	bc = aq
	ar = an
	as = ao
	at = ap
	ay = ax
h:
	gf = m.G1
	if gf == 0 {
		goto av
	}
	au = bc
aw:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(e == 11) != 0 {
		goto ax
	}
ay:
	gj = m.G1
	if gj == 0 {
		goto az
	}
	ci = au
	cj = ar
	bd = as
	ck = at
	cu = ay
aA:
	gk = m.G1
	if gk == 0 {
		goto aB
	}
	be = ci
	bf = cj
aC:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 12) != 0 {
		goto aD
	}
aE:
	gU = m.G1
	if gU == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 24
	cz = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	g4 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	v = cA
	w = cD
	d = cB
	bo = cC
	D = g4
	goto p
a:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = j
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = l
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 24
	m.StepsLeft = b
	return 0
q:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	e = cK
	goto r
s:
	U = bo
	goto t
u:
	if U != 0 {
		O = v
		ai = w
		aj = d
		ak = U
		aw = D
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w)))
	o = cN
	bp = base.B2i32(v != 1)
	goto v
w:
	bq = 0
	if bp == bq {
		y = w
		c = bq
		goto b
	}
	if v != 2 {
		O = v
		ai = w
		aj = d
		ak = o
		aw = D
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cP = *(*int32)(unsafe.Add(a, _consts[82]))
	if p == cP {
		y = p
		c = 0
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[83]))
	if cQ == p {
		y = p
		c = 1
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, _consts[84]))
	if cR == p {
		y = p
		c = 2
		goto b
	}
	br = 1
	bs = 0
	bt = base.B2i32(p&br == bs)
	if bt == bs {
		y = p
		c = p >> (uint(br) % 32)
		goto b
	}
	aA = bt
	V = p
	goto x
y:
	m.StepsLeft = b - 1
	cT = Fn7454(m, V)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		f = aA
		g = V
		h = d
		i = o
		l = D
		j = 0
		goto a
	}
	bv = cT
	goto z
A:
	W = y
	goto B
C:
	bw = o >> 1
	by = bw
	k = base.I64_extend_i32_s(bw)
	goto F
D:
	m.StepsLeft = b - 1
	g5 = Fn7482(m, o)
	a = m.M
	b = m.StepsLeft
	bx = 1
	cY = m.G1
	if cY == bx {
		f = c
		g = W
		h = d
		i = o
		l = D
		j = bx
		goto a
	}
	cp = g5
	goto E
G:
	c0 = base.B2i32(d == 0)
	if d == 0 {
		P = c
		Q = c0
		C = d
		R = o
		T = k
		goto c
	}
	bz = d & 3
	if bz != 0 {
		P = c
		Q = bz
		C = d
		R = o
		T = k
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = X & 2048
	if bA != 0 {
		P = c
		Q = bA
		C = d
		R = X
		T = k
		goto c
	}
	Y = base.B2i32(X&16415 != 16389)
	F = X
	goto H
I:
	bB = c1
	goto J
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 2) != 0 {
		goto aG
	}
aH:
	goto L
aG:
	m.StepsLeft = b - 1
	Fn9568(m, d)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		f = c
		g = Y
		h = d
		i = F
		l = k
		j = 2
		goto a
	}
	goto aH
M:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c5 = base.B2i32(n == 0)
	if n == 0 {
		ca = c
		a4 = c5
		a5 = n
		a6 = F
		bn = k
		goto ah
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n+8)))
	c6 = base.B2i32(bC < 0)
	if bC < 0 {
		a7 = c
		an = c6
		ao = n
		ap = F
		ax = k
		goto an
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if G&1 != 0 {
		goto aI
	}
aJ:
	Z = base.B2i32(G&2 == 0)
	r = n
	z = G
	goto N
aI:
	bD = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if bD != 0 {
		bc = c
		ar = bD
		as = n
		at = G
		ay = k
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n+96)))
	if bE != 0 {
		bc = c
		ar = bE
		as = n
		at = G
		ay = k
		goto h
	}
	goto aJ
O:
	if Z != 0 {
		aN = Z
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r+40)))
	bG = base.B2i32(bF == 0)
	if bF == 0 {
		aN = bG
		goto f
	}
	aB = bG
	goto P
Q:
	H = 0
	c9 = m.G1
	if c9 == 2 {
		goto aK
	}
	J = 25313954
	A = H
	bH = H
	bI = H
	aC = H
aL:
	dj = m.G1
	if dj == 2 {
		goto aM
	}
	aa = H
aN:
	dq = m.G1
	if dq == 0 {
		goto aO
	}
	aD = bH
	s = bI
aP:
	du = m.G1
	if du == 0 {
		goto aQ
	}
	ab = aD
aR:
	dv = m.G1
	bK = 0
	if base.B2i32(dv == bK)|base.B2i32(aa == bK) != 0 {
		goto aS
	}
	ac = ab
aT:
	dy = m.G1
	if dy == 0 {
		goto aU
	}
	ad = aC
aV:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(aa == 1) != 0 {
		goto aW
	}
	aE = A
aX:
	dD = m.G1
	if dD == 0 {
		goto aY
	}
	aF = J
	aG = aE
	aH = ac
aZ:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(aa == 2) != 0 {
		goto a0
	}
i:
	dJ = m.G1
	if dJ == 0 {
		goto a1
	}
j:
	dT = m.G1
	if dT == 1 {
		f = c
		g = aB
		h = r
		i = z
		l = k
		j = 3
		goto a
	}
	goto R
aK:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 20
	dd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	df = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(I)+16))
	di = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = de
	A = di
	bH = df
	bI = dg
	aC = dh
	goto aL
d:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = aM
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aL
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 20
	goto j
aM:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aa = dp
	goto aN
aO:
	dr = m.G0
	bJ = dr - 16
	m.G0 = bJ
	m.StepsLeft = b - 1
	ds = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aD = base.B2i32(dt == 2)
	s = bJ
	goto aP
aQ:
	if aD != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	ab = s + 8
	goto aR
aS:
	m.StepsLeft = b - 1
	dw = Fn11149(m, ab)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aI = J
		aJ = A
		aK = ab
		aL = aC
		aM = 0
		goto d
	}
	ac = dw
	goto aT
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ad = dz
	goto aV
aW:
	m.StepsLeft = b - 1
	dB = Fn5091(m, 0, ac, ad, J, A)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dC = m.G1
	if dC == bL {
		aI = J
		aJ = A
		aK = ac
		aL = ad
		aM = bL
		goto d
	}
	aE = dB
	goto aX
aY:
	dE = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aE
	dF = *(*int32)(unsafe.Add(a, _consts[81]))
	aF = dE
	aG = dF
	aH = s + 12
	goto aZ
a0:
	bM = 1
	m.StepsLeft = b - 1
	dH = Fn11004(m, aF, aG, bM, aH)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bM {
		aI = aF
		aJ = aG
		aK = aH
		aL = ad
		aM = 2
		goto d
	}
	goto i
a1:
	m.G0 = s + 16
	goto j
S:
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(r+8)))
	B = dV
	goto T
U:
	aO = 0
	dX = m.G1
	if dX == 2 {
		goto a2
	}
	aP = B
	bm = k
	aQ = c
	bN = aO
	bO = aO
a3:
	d6 = m.G1
	if d6 == 2 {
		goto a4
	}
	bP = aO
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	ae = aQ
	aS = bN
	af = bO
a7:
	ef = m.G1
	bQ = 0
	if base.B2i32(ef == bQ)|base.B2i32(bP == bQ) != 0 {
		goto a8
	}
	ag = ae
a9:
	ei = m.G1
	if ei == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	es = m.G1
	if es == 1 {
		f = c
		g = B
		h = r
		i = z
		l = k
		j = 4
		goto a
	}
	t = cr
	goto V
a2:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(L)))
	g6 = *(*int64)(unsafe.Add(a, uint32(L)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aP = d2
	bm = g6
	aQ = d3
	bN = d5
	bO = d4
	goto a3
bb:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aS
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 24
	cr = 0
	goto k
a4:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bP = ec
	goto a5
a6:
	ee = m.G0
	aR = ee - 16
	m.G0 = aR
	ae = aQ & 255
	aS = aR + 8
	af = aR
	goto a7
a8:
	m.StepsLeft = b - 1
	eg = Fn12515(m, aP, bm, ae, aS)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto bb
	}
	ag = eg
	goto a9
ba:
	if ag != 0 {
		goto bc
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	cq = g7
bd:
	m.G0 = af + 16
	cr = cq
	goto k
bc:
	if ag == 76 {
		goto be
	}
	bR = ag
bf:
	*(*int32)(unsafe.Add(a, _consts[72])) = bR
	cq = -1
	goto bd
be:
	bR = 70
	goto bf
W:
	if t < 0 {
		goto bg
	}
bh:
	bT = base.B2i32(2147483647 < uint64(t+1073741824))
	if bT == 0 {
		goto bi
	}
	aT = bT
	goto X
bg:
	bS = *(*int32)(unsafe.Add(a, _consts[72]))
	if bS != 0 {
		ci = bS
		cj = B
		bd = r
		ck = z
		cu = t
		goto aA
	}
	goto bh
bi:
	bU = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(t)<<(uint(bU)%32) | bU
Y:
	bV = 0
	ev = m.G1
	if ev == 2 {
		goto bj
	}
	x = t
	bW = bV
	cs = 0
bk:
	eB = m.G1
	if eB == 2 {
		goto bl
	}
	bX = bV
bm:
	eI = m.G1
	if eI == 0 {
		goto bn
	}
	ah = bW
	u = cs
bo:
	eK = m.G1
	bZ = 0
	if base.B2i32(eK == bZ)|base.B2i32(bX == bZ) != 0 {
		goto bp
	}
	q = ah
bq:
	eN = m.G1
	if eN == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eZ = m.G1
	if eZ == 1 {
		f = aT
		g = B
		h = r
		i = z
		l = t
		j = 5
		goto a
	}
	aX = aW
	goto Z
bj:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 20
	ez = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ez)))
	g8 = *(*int64)(unsafe.Add(a, uint32(aU)))
	g9 = *(*int64)(unsafe.Add(a, uint32(aU)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	x = g8
	bW = eA
	cs = g9
	goto bk
bs:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = x
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(aV)+12)) = u
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	aW = 0
	goto e
bl:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bX = eH
	goto bm
bn:
	if !(uint64(x+1073741824) <= 2147483647) {
		ct = x >> 63
		eJ = *(*int32)(unsafe.Add(a, _consts[71]))
		ah = eJ
		u = ct ^ x - ct
		goto bo
	}
	bY = 1
	aW = base.I32_wrap_i64(x)<<(uint(bY)%32) | bY
	goto e
bp:
	b0 = 1
	m.StepsLeft = b - 1
	eL = Fn4221(m, ah, 2, b0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == b0 {
		goto bs
	}
	q = eL
	goto bq
br:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b1&16384 != 0 {
		goto bt
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(eO))) = u
	if 4294967296 <= uint64(u) {
		goto bu
	}
	b4 = base.B2i32(base.I32_wrap_i64(u) != 0)
bv:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = b4
bw:
	if x < 0 {
		goto bx
	}
by:
	aW = q
	goto e
bt:
	*(*int64)(unsafe.Add(a, uint32(q+12))) = u
	if base.I32_wrap_i64(u) != 0 {
		goto bz
	}
	b2 = 0
bA:
	if 4294967296 <= uint64(u) {
		goto bB
	}
	b3 = b2
bC:
	*(*int32)(unsafe.Add(a, uint32(q))) = b1&-16744449 | b3
	goto bw
bz:
	b2 = 32768
	goto bA
bB:
	b3 = 65536
	goto bC
bu:
	b4 = 2
	goto bv
bx:
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = eP & -8193
	goto by
aa:
	m.StepsLeft = b
	return aX
ab:
	b5 = 2
	e2 = m.G1
	if e2 == b5 {
		goto bD
	}
	al = O
	aZ = 1
	a0 = b5
bE:
	fa = m.G1
	if fa == 2 {
		goto bF
	}
	a1 = 0
bG:
	fh = m.G1
	b6 = 0
	if base.B2i32(fh == b6)|base.B2i32(a1 == b6) != 0 {
		goto bH
	}
	a2 = al
bI:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(a1 == 1) != 0 {
		goto bJ
	}
bK:
	fm = m.G1
	if fm == 0 {
		goto bL
	}
bM:
	fw = m.G1
	if fw == 1 {
		f = O
		g = ai
		h = aj
		i = ak
		l = aw
		j = 6
		goto a
	}
	goto ac
bD:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 12
	e6 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	al = e7
	aZ = e8
	a0 = e9
	goto bE
l:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = b9
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = b8
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 12
	goto bM
bF:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	a1 = fg
	goto bG
bH:
	m.StepsLeft = b - 1
	fi = Fn10851(m, al, aZ, a0)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		b8 = al
		b9 = 0
		goto l
	}
	a2 = fi
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5257(m, a2)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	fl = m.G1
	if fl == b7 {
		b8 = a2
		b9 = b7
		goto l
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn5227(m, C)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		f = P
		g = Q
		h = C
		i = R
		l = T
		j = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fC = *(*int32)(unsafe.Add(a, _consts[70]))
	am = fC
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5083(m, am, 25238491, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		f = am
		g = a4
		h = a5
		i = a6
		l = bn
		j = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	a8 = 0
	fH = m.G1
	if fH == 2 {
		goto bN
	}
	cc = a8
	cd = a8
bO:
	fO = m.G1
	if fO == 2 {
		goto bP
	}
	ce = a8
bQ:
	fV = m.G1
	if fV == 0 {
		goto bR
	}
	ba = cc
	bb = cd
bS:
	fX = m.G1
	cg = 0
	if base.B2i32(fX == cg)|base.B2i32(ce == cg) != 0 {
		goto bT
	}
bU:
	fZ = m.G1
	if fZ == 0 {
		goto bV
	}
m:
	f9 = m.G1
	if f9 == 1 {
		f = a7
		g = an
		h = ao
		i = ap
		l = ax
		j = 9
		goto a
	}
	goto ap
bN:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 8
	fL = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(cb)))
	fN = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = fN
	cd = fM
	goto bO
bW:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = bb
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = ba
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	goto m
bP:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ce = fU
	goto bQ
bR:
	fW = m.G0
	a9 = fW - 16
	m.G0 = a9
	m.StepsLeft = b - 1
	cf = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cf
	ba = cf
	bb = a9
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn10196(m, ba)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto bW
	}
	goto bU
bV:
	m.G0 = bb + 16
	goto m
aq:
	gb = *(*int32)(unsafe.Add(a, _consts[70]))
	aq = gb
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5083(m, aq, 27754704, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		f = aq
		g = an
		h = ao
		i = ap
		l = ax
		j = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	gg = *(*int32)(unsafe.Add(a, _consts[70]))
	au = gg
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5083(m, au, 25313954, 0)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		f = au
		g = ar
		h = as
		i = at
		l = ay
		j = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	gl = *(*int32)(unsafe.Add(a, _consts[72]))
	gm = *(*int32)(unsafe.Add(a, uint32(bd+24)))
	be = gl
	bf = gm
	goto aC
aD:
	gp = m.G1
	if gp == 2 {
		goto bX
	}
	av = 25242873
	bh = be
	bi = bf
bY:
	gx = m.G1
	if gx == 2 {
		goto bZ
	}
	bj = 0
b0:
	gE = m.G1
	cl = 0
	if base.B2i32(gE == cl)|base.B2i32(bj == cl) != 0 {
		goto b1
	}
	bk = av
b2:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(bj == 1) != 0 {
		goto b3
	}
b4:
	gJ = m.G1
	if gJ == 0 {
		goto b5
	}
b6:
	gT = m.G1
	if gT == 1 {
		f = be
		g = bf
		h = bd
		i = ck
		l = cu
		j = 12
		goto a
	}
	goto aE
bX:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 12
	gt = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(bg)))
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	av = gu
	bh = gv
	bi = gw
	goto bY
n:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = co
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cn
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bi
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	goto b6
bZ:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	bj = gD
	goto b0
b1:
	m.StepsLeft = b - 1
	gF = Fn5219(m, av, bh, bi)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		cn = av
		co = 0
		goto n
	}
	bk = gF
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5257(m, bk)
	a = m.M
	b = m.StepsLeft
	cm = 1
	gI = m.G1
	if gI == cm {
		cn = bk
		co = cm
		goto n
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bU, bV, bW, bX, bY, o, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var y, u, U, d, aX, C, aY, D, r, b8, b9, ca, cb, cc, cd, ce int32
	var e, cf, cg, aZ, V, t, ch, a0, at, ci, a1, au, cj, ck, cl, cm int32
	var cn, E, co, cp, cq, cr, cs, av, aw, W, a2, a3, ct, cu, cv, cw int32
	var cx, cy, cz, a4, cA, cB, ax, a5, cC, cD, cE, ay, az, cF, a6, cG int32
	var cH, a7, cI, cJ, cK, cL, cM, cN, cO, F, cP, cQ, cR, a8, cS, c int32
	var cT, aA, cU, cV, X, a9, ba, z, s, A, cW, cX, bb, cY, p, cZ int32
	var c0, bc, bd, aB, G, Y, c1, Z, aC, aD, c2, c3, c4, be, c5, c6 int32
	var aa, aE, ab, aF, bf, bg, bh, bi, bj, H, ac, v, ad, ae, c7, c8 int32
	var c9, I, da, bk, db, bl, aG, af, ag, ah, ai, aj, dc, dd, J, de int32
	var bm, df, dg, dh, di, dj, bn, dk, bo, dl, dm, dn, do, dp, dq, dr int32
	var bp, ds, bq, br, aH, dt, bs, du, dv, bt, dw, dx, dy, dz, dA, dB int32
	var dC, bu, dD, dE, dF, aI, dG, ak, dH, dI, dJ, dK, bv, aJ, al, am int32
	var an, ao, ap, dL, dM, K, dN, bw, dO, dP, dQ, dR, dS, bx, dT, by int32
	var dU, dV, dW, dX, dY, dZ, d0, bz, d1, bA, bB, aK, d2, bC, d3, d4 int32
	var bD, d5, d6, d7, d8, d9, ea, eb, bE, ec, ed, ee, aL, ef, aM, eg int32
	var eh, aq, ei, ej, ek, B, L, N, O, P, Q, R, el, em, en, bF int32
	var aN, aO, aP, aQ, aR, aS, eo, ep, ar, eq, er, es, bG, bH, bI, bJ int32
	var bK, bL, bM, et, eu, aT, ev, ew, ex, ey, ez, eA, bN, eB, eC, as int32
	var aU, eD, eE, eF, eG, eH, eI, eJ, aV, eK, bO, eL, eM, aW, eN, bP int32
	var eO, eP, bQ, bR, eQ, eR, eS, eT, eU, eV, bS, eW, eX, eY, eZ, e0 int32
	var f, g, h, i, j, k, l, n, e1, e2, e3, e4, e5, e6, q, e7 int32
	var e8, e9 int32
	var fa, w, fb, bT, fc, S, fd, T int64
	x = 0
	bU = m.G1
	if bU == 2 {
		goto g
	}
	y = l0
	u = l1
	U = l2
	w = l3
	d = l4
	aX = x
	C = x
	aY = x
	D = x
	r = x
h:
	b8 = m.G1
	if b8 == 2 {
		goto i
	}
	e = x
j:
	cf = m.G1
	if cf == 0 {
		goto k
	}
	V = aX
	t = aY
l:
	ch = m.G1
	if ch == 0 {
		goto m
	}
	at = V
n:
	ci = m.G1
	a1 = 0
	if base.B2i32(ci == a1)|base.B2i32(e == a1) != 0 {
		goto o
	}
	c = y
p:
	cT = m.G1
	if cT == 0 {
		goto q
	}
	z = at
	s = C
	A = D
r:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	p = u
t:
	cZ = m.G1
	if cZ == 0 {
		goto u
	}
	aB = z
	G = A
	Y = r
v:
	c1 = m.G1
	if c1 == 0 {
		goto w
	}
	aD = aB
x:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	c4 = m.G1
	if c4 == 0 {
		goto A
	}
	be = aD
B:
	c5 = m.G1
	if c5 == 0 {
		goto C
	}
	H = d
	ac = be
	v = s
	ad = G
	ae = Y
D:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	I = ac
F:
	da = m.G1
	if da == 0 {
		goto G
	}
	bl = c
	aG = p
	af = H
	ag = I
	ah = v
	ai = ad
	aj = ae
H:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	J = bl
J:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	ak = aG
L:
	dH = m.G1
	if dH == 0 {
		goto M
	}
N:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	dK = m.G1
	if dK == 0 {
		goto Q
	}
	bv = J
	aJ = ak
	al = af
	am = ag
	an = ah
	ao = ai
	ap = aj
R:
	dL = m.G1
	if dL == 0 {
		goto S
	}
	K = bv
T:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	aM = aJ
V:
	eg = m.G1
	if eg == 0 {
		goto W
	}
	aq = aM
X:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	ek = m.G1
	if ek == 0 {
		goto aa
	}
	B = K
	L = aq
	N = al
	O = am
	P = an
	Q = ao
	R = ap
b:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	en = m.G1
	if en == 0 {
		goto ad
	}
	bF = B
	aN = L
	aO = N
	aP = O
	aQ = P
	aR = Q
	aS = R
ae:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	ar = bF
ag:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 9) != 0 {
		goto ah
	}
ai:
	es = m.G1
	if es == 0 {
		goto aj
	}
	bG = ar
	bH = aN
	bI = aO
	bJ = aP
	bK = aQ
	bL = aR
	bM = aS
ak:
	et = m.G1
	if et == 0 {
		goto al
	}
	aT = bG
am:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 10) != 0 {
		goto an
	}
ao:
	e0 = m.G1
	if e0 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 44
	bY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fa = *(*int64)(unsafe.Add(a, uint32(o)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	y = bZ
	u = b7
	U = b0
	w = fa
	d = b1
	aX = b2
	C = b3
	aY = b4
	D = b5
	r = b6
	goto h
a:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = n
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = l
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 44
	m.StepsLeft = b
	return 0
i:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	e = ce
	goto j
k:
	cg = m.G0
	aZ = cg - 32
	m.G0 = aZ
	V = base.B2i32(w < 0)
	t = aZ
	goto l
m:
	if V != 0 {
		bl = y
		aG = u
		af = d
		ag = V
		ah = C
		ai = D
		aj = r
		goto H
	}
	fb = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	bT = base.I64_rem_u_s(w, fb)
	a0 = base.B2i32(bT != 0)
	if bT != 0 {
		bv = y
		aJ = u
		al = d
		am = a0
		an = C
		ao = D
		ap = r
		goto R
	}
	at = a0
	goto n
o:
	au = 0
	cj = m.G1
	if cj == 2 {
		goto aq
	}
	av = y
	aw = 20
	W = 27754928
	a2 = au
	a3 = au
ar:
	ct = m.G1
	if ct == 2 {
		goto as
	}
	a4 = au
at:
	cA = m.G1
	if cA == 0 {
		goto au
	}
	ay = a2
	az = a3
av:
	cF = m.G1
	a6 = 0
	if base.B2i32(cF == a6)|base.B2i32(a4 == a6) != 0 {
		goto aw
	}
	a7 = W
ax:
	cI = m.G1
	if cI == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		f = y
		g = u
		h = d
		i = at
		j = C
		k = D
		l = r
		n = 0
		goto a
	}
	c = a8
	goto p
aq:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 20
	cn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	cp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(E)+16))
	av = co
	aw = cp
	W = cq
	a2 = cs
	a3 = cr
	goto ar
az:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = av
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ay
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	a8 = 0
	goto e
as:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	a4 = cz
	goto at
au:
	cB = m.G0
	ax = cB - 16
	m.G0 = ax
	m.StepsLeft = b - 1
	a5 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a5
	cC = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+328)))
	ay = cE
	az = ax
	goto av
aw:
	m.StepsLeft = b - 1
	cG = Fn5660(m, ay, av, aw, W)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto az
	}
	a7 = cG
	goto ax
ay:
	m.G0 = az + 16
	a8 = a7
	goto e
q:
	aA = c + 20
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if cU&1 == 0 {
		goto aA
	}
	X = aA
aB:
	*(*int64)(unsafe.Add(a, uint32(X))) = 0
	a9 = X + 16
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = X + 8
	*(*int64)(unsafe.Add(a, uint32(ba))) = 8589934592
	z = ba
	s = aA
	A = a9
	goto r
aA:
	cV = *(*int32)(unsafe.Add(a, uint32(aA)))
	X = cV
	goto aB
s:
	m.StepsLeft = b - 1
	cX = Fn6331(m, u)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cY = m.G1
	if cY == bb {
		f = c
		g = u
		h = d
		i = z
		j = s
		k = A
		l = r
		n = bb
		goto a
	}
	p = cX
	goto t
u:
	if c == 0 {
		B = c
		L = p
		N = d
		O = z
		P = s
		Q = A
		R = r
		goto b
	}
	if c&3 != 0 {
		B = c
		L = p
		N = d
		O = z
		P = s
		Q = A
		R = r
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c0&31 != 12 {
		B = c
		L = p
		N = d
		O = z
		P = s
		Q = A
		R = r
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bd = bc & -2
	aB = bd
	G = bd
	Y = bc
	goto v
w:
	Z = aB
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 27754928 {
		be = Z
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aC != 0 {
		Z = aC
		goto aC
	}
	aD = aC
	goto x
y:
	m.StepsLeft = b - 1
	Fn5123(m, G, 27754928)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		f = c
		g = p
		h = d
		i = aD
		j = s
		k = G
		l = Y
		n = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if Y&1 == 0 {
		goto aD
	}
	aa = s
aE:
	aE = aa + 8
	ab = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ab&512 != 0 {
		bF = c
		aN = p
		aO = d
		aP = aE
		aQ = aa
		aR = G
		aS = ab
		goto ae
	}
	aF = d & 128
	bf = 64
	bg = d & bf
	if bg != 0 {
		goto aF
	}
	bh = 9
aG:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF | bh | ab
	if aF != 0 {
		goto aH
	}
	bi = 3
aI:
	if bg != 0 {
		goto aJ
	}
	bj = 1
aK:
	H = bj
	ac = bi
	v = aa
	ad = aF
	ae = ab
	goto D
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = c6
	goto aE
aF:
	bh = bf
	goto aG
aH:
	bi = 1
	goto aI
aJ:
	bj = 2
	goto aK
E:
	m.StepsLeft = b - 1
	c8 = Fn12430(m, 0, U, ac, H, p, w)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		f = c
		g = p
		h = H
		i = ac
		j = v
		k = ad
		l = ae
		n = 3
		goto a
	}
	I = c8
	goto F
G:
	if I == -1 {
		bG = c
		bH = p
		bI = H
		bJ = I
		bK = v
		bL = ad
		bM = ae
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v+4))) = U
	bk = v + 8
	db = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = db | 260
	m.G0 = t + 32
	m.StepsLeft = b
	return c
I:
	dd = *(*int32)(unsafe.Add(a, _consts[77]))
	J = dd
	goto J
K:
	bm = 0
	df = m.G1
	if df == 2 {
		goto aL
	}
	S = w
	bo = bm
aM:
	dl = m.G1
	if dl == 2 {
		goto aN
	}
	bp = bm
aO:
	ds = m.G1
	if ds == 0 {
		goto aP
	}
	aH = bo
aQ:
	dt = m.G1
	bs = 0
	if base.B2i32(dt == bs)|base.B2i32(bp == bs) != 0 {
		goto aR
	}
	bt = aH
aS:
	dw = m.G1
	if dw == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dG = m.G1
	if dG == 1 {
		f = J
		g = aG
		h = af
		i = ag
		j = ah
		k = ai
		l = aj
		n = 4
		goto a
	}
	ak = aI
	goto L
aL:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dj)))
	fc = *(*int64)(unsafe.Add(a, uint32(bn)))
	dk = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	S = fc
	bo = dk
	goto aM
aU:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = S
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = aH
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	aI = 0
	goto c
aN:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bp = dr
	goto aO
aP:
	bq = base.B2i32(2147483647 < uint64(S+1073741824))
	if bq != 0 {
		aH = bq
		goto aQ
	}
	br = 1
	aI = base.I32_wrap_i64(S)<<(uint(br)%32) | br
	goto c
aR:
	m.StepsLeft = b - 1
	du = Fn4265(m, S)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aU
	}
	bt = du
	goto aS
aT:
	aI = bt
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	goto N
O:
	m.StepsLeft = b - 1
	Fn5083(m, J, 25376799, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		f = J
		g = ak
		h = af
		i = ag
		j = ah
		k = ai
		l = aj
		n = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dM = *(*int32)(unsafe.Add(a, _consts[77]))
	K = dM
	goto T
U:
	bw = 0
	dO = m.G1
	if dO == 2 {
		goto aV
	}
	T = w
	by = bw
aW:
	dU = m.G1
	if dU == 2 {
		goto aX
	}
	bz = bw
aY:
	d1 = m.G1
	if d1 == 0 {
		goto aZ
	}
	aK = by
a0:
	d2 = m.G1
	bC = 0
	if base.B2i32(d2 == bC)|base.B2i32(bz == bC) != 0 {
		goto a1
	}
	bD = aK
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ef = m.G1
	if ef == 1 {
		f = K
		g = aJ
		h = al
		i = am
		j = an
		k = ao
		l = ap
		n = 6
		goto a
	}
	aM = aL
	goto V
aV:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 12
	dS = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dS)))
	fd = *(*int64)(unsafe.Add(a, uint32(bx)))
	dT = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	T = fd
	by = dT
	goto aW
a4:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = T
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = aK
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	aL = 0
	goto d
aX:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bz = d0
	goto aY
aZ:
	bA = base.B2i32(2147483647 < uint64(T+1073741824))
	if bA != 0 {
		aK = bA
		goto a0
	}
	bB = 1
	aL = base.I32_wrap_i64(T)<<(uint(bB)%32) | bB
	goto d
a1:
	m.StepsLeft = b - 1
	d3 = Fn4265(m, T)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto a4
	}
	bD = d3
	goto a2
a3:
	aL = bD
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aM
	eh = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = eh
	aq = t + 16
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5083(m, K, 25377702, aq)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = K
		g = aq
		h = al
		i = am
		j = an
		k = ao
		l = ap
		n = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5124(m, B, 25219068)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		f = B
		g = L
		h = N
		i = O
		j = P
		k = Q
		l = R
		n = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ep = *(*int32)(unsafe.Add(a, _consts[86]))
	ar = ep
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5083(m, ar, 25376155, 0)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		f = ar
		g = aN
		h = aO
		i = aP
		j = aQ
		k = aR
		l = aS
		n = 9
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	eu = *(*int32)(unsafe.Add(a, _consts[72]))
	aT = eu
	goto am
an:
	ew = m.G1
	if ew == 2 {
		goto a5
	}
	as = aT
	aU = 25223560
a6:
	eD = m.G1
	if eD == 2 {
		goto a7
	}
	aV = 0
a8:
	eK = m.G1
	bO = 0
	if base.B2i32(eK == bO)|base.B2i32(aV == bO) != 0 {
		goto a9
	}
	aW = as
ba:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aV == 1) != 0 {
		goto bb
	}
bc:
	eP = m.G1
	if eP == 0 {
		goto bd
	}
be:
	eZ = m.G1
	if eZ == 1 {
		f = aT
		g = bH
		h = bI
		i = bJ
		j = bK
		k = bL
		l = bM
		n = 10
		goto a
	}
	goto ao
a5:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(bN)))
	eC = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	as = eB
	aU = eC
	goto a6
f:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bR
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aU
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	goto be
a7:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aV = eJ
	goto a8
a9:
	m.StepsLeft = b - 1
	eL = Fn5209(m, as, aU)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bQ = as
		bR = 0
		goto f
	}
	aW = eL
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5257(m, aW)
	a = m.M
	b = m.StepsLeft
	bP = 1
	eO = m.G1
	if eO == bP {
		bQ = aW
		bR = bP
		goto f
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn6828(m, l, i, z, aH, d)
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
	bB = *(*int32)(unsafe.Add(a, _consts[87]))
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
	bE = Fn9997(m, 25349300, 2)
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
	*(*int32)(unsafe.Add(a, _consts[87])) = ae
	goto ah
u:
	aK = 0
	aL = base.B2i32(G&1 == aK)
	if aL == aK {
		goto ai
	}
	m.StepsLeft = b - 1
	bI = Fn10005(m, G)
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
	bK = Fn6783(m, l, e, g, 39, aO, E)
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
	bO = Fn6847(m, l, e, g, 140, aR, aS, aT, aS)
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
	bT = Fn6780(m, l, e, g, 9, aV, aV)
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
	Fn6828(m, l, al, z, A, d)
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
func Fn7647(m *base.Module, l0 int32, l1 int32) int32 {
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
	cV = *(*int32)(unsafe.Add(a, _consts[88]))
	ab = cV
	ac = bl
	goto aN
aO:
	if ab == 0 {
		goto aU
	}
	cX = *(*int32)(unsafe.Add(a, _consts[89]))
	if cX == 0 {
		aO = ab
		goto i
	}
	m.StepsLeft = b - 1
	bm = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bm
	ad = bm
	goto aP
aU:
	aO = 28494832
	goto i
aQ:
	m.StepsLeft = b - 1
	cZ = Fn11198(m, ad)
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
	dk = Fn9434(m, P, Q, ag)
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
	dK = *(*int32)(unsafe.Add(a, _consts[88]))
	an = dK
	ao = bG
	goto a0
a1:
	if an == 0 {
		goto a7
	}
	dM = *(*int32)(unsafe.Add(a, _consts[89]))
	if dM == 0 {
		aU = an
		goto l
	}
	m.StepsLeft = b - 1
	bH = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bH
	ap = bH
	goto a2
a7:
	aU = 28494832
	goto l
a3:
	m.StepsLeft = b - 1
	dO = Fn11198(m, ap)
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
	d9 = Fn9434(m, S, R, as)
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
	ez = *(*int32)(unsafe.Add(a, _consts[88]))
	ax = ez
	ay = bZ
	goto bg
bh:
	if ax == 0 {
		goto bn
	}
	eB = *(*int32)(unsafe.Add(a, _consts[89]))
	if eB == 0 {
		aZ = ax
		goto o
	}
	m.StepsLeft = b - 1
	b0 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = b0
	az = b0
	goto bi
bn:
	aZ = 28494832
	goto o
bj:
	m.StepsLeft = b - 1
	eD = Fn11198(m, az)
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
	eY = Fn9434(m, V, W, aC)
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
func Fn8655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	be = Fn7674(m, K)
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
	bh = Fn7674(m, w)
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
	bk = *(*int32)(unsafe.Add(a, _consts[90]))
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
	bn = Fn9997(m, 25172624, 3)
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
	*(*int32)(unsafe.Add(a, _consts[90])) = ac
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
	bs = Fn10885(m, E, 43, at, O)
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
	bw = Fn10885(m, y, 45, aw, P)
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
	bA = Fn10885(m, s, 43, az, Q)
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
	bE = Fn10885(m, R, r, aA, S)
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
	bI = Fn10885(m, h, 135, aB, T)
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
	bL = Fn4236(m, U, h, d)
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
	bQ = Fn11084(m, d)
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
	bV = *(*int32)(unsafe.Add(a, _consts[91]))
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
	bX = Fn7645(m, g, W)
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
	b1 = Fn10885(m, g, 135, aF, Y)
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
	b4 = Fn4236(m, Z, g, aG)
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
	ca = *(*int32)(unsafe.Add(a, _consts[92]))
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
		J = 28510708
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
	aM = 28512220
aN:
	J = aM
	goto b
aL:
	J = 28510704
	goto b
aK:
	J = 28510700
	goto b
aM:
	aM = 28510636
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
	Fn5083(m, ab, 25356318, c)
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
func Fn8748(m *base.Module, l0 int32, l1 int32) int32 {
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
	cj = *(*int32)(unsafe.Add(a, _consts[93]))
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
	cA = Fn10693(m, H, ar, 2)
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
	cO = *(*int32)(unsafe.Add(a, _consts[94]))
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
	c5 = Fn10693(m, J, as, 2)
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
	dm = *(*int32)(unsafe.Add(a, _consts[91]))
	L = dm
	goto L
M:
	m.StepsLeft = b - 1
	do = Fn7645(m, d, L)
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
	dw = *(*int32)(unsafe.Add(a, _consts[91]))
	P = dw
	goto V
W:
	m.StepsLeft = b - 1
	dy = Fn7645(m, c, P)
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
	dK = *(*int32)(unsafe.Add(a, _consts[91]))
	U = dK
	goto ah
ai:
	m.StepsLeft = b - 1
	dM = Fn7645(m, d, U)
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
	dP = *(*int32)(unsafe.Add(a, _consts[92]))
	X = dP
	goto al
am:
	m.StepsLeft = b - 1
	Fn5083(m, X, 25218499, 0)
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
	dU = *(*int32)(unsafe.Add(a, _consts[91]))
	aa = dU
	goto aq
ar:
	m.StepsLeft = b - 1
	dW = Fn7645(m, c, aa)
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
	dZ = *(*int32)(unsafe.Add(a, _consts[92]))
	ad = dZ
	goto au
av:
	m.StepsLeft = b - 1
	Fn5083(m, ad, 25218499, 0)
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
	ej = *(*int32)(unsafe.Add(a, _consts[95]))
	aG = ej
	goto bl
bm:
	bs = 0
	m.StepsLeft = b - 1
	Fn5083(m, aG, 25342413, bs)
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
	eR = Fn4242(m, ai)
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
	eV = Fn4293(m, aj)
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
	fq = Fn4242(m, am)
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
	fu = Fn4293(m, an)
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
	Fn5653(m, g, r)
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
	Fn5653(m, g, p)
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
	Fn10611(m, g)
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
func Fn8895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ca = Fn8607(m, h, ae, f, d, g)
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
	cg = Fn7454(m, h)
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
	cG = Fn9642(m, ai, aF, aj)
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
	Fn9622(m, ak, ai)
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
	cZ = Fn7454(m, ab)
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
	dq = Fn9642(m, aq, aT, ar)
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
	Fn9622(m, as, aq)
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
	dG = Fn4031(m, l, o)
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
	dN = Fn8896(m, at, av, aw, au)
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
	dR = *(*int32)(unsafe.Add(a, _consts[92]))
	ax = dR
	goto V
W:
	m.StepsLeft = b - 1
	Fn5083(m, ax, 25300618, 0)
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
	dW = *(*int32)(unsafe.Add(a, _consts[92]))
	a6 = dW
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5083(m, a6, 25300618, 0)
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
func Fn9118(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[96])) = cx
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
	A = 25299971
	aO = 4327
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
	eO = *(*int32)(unsafe.Add(a, _consts[97]))
	H = eO
	goto aS
aT:
	m.StepsLeft = b - 1
	eQ = Fn9998(m, A)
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
	Fn10965(m, H, R, aO, aP, 2)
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
	eV = Fn4449(m, H, 0, 10)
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
	eY = Fn9998(m, A)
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
	Fn10965(m, aQ, bC, aO, aP, cF)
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
	B = 25299970
	aR = 4328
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
	fv = *(*int32)(unsafe.Add(a, _consts[97]))
	I = fv
	goto a7
a8:
	m.StepsLeft = b - 1
	fx = Fn9998(m, B)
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
	Fn10965(m, I, T, aR, aS, 2)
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
	fC = Fn4449(m, I, 0, 10)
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
	fF = Fn9998(m, B)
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
	Fn10965(m, aT, bF, aR, aS, cJ)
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
	C = 25222538
	aV = 4329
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
	gc = *(*int32)(unsafe.Add(a, _consts[97]))
	J = gc
	goto bm
bn:
	m.StepsLeft = b - 1
	ge = Fn9998(m, C)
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
	Fn10965(m, J, V, aV, aW, 2)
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
	gj = Fn4449(m, J, 0, 10)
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
	gm = Fn9998(m, C)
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
	Fn10965(m, aX, bH, aV, aW, cO)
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
	D = 25222899
	aY = 4330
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
	gU = *(*int32)(unsafe.Add(a, _consts[97]))
	K = gU
	goto bB
bC:
	m.StepsLeft = b - 1
	gW = Fn9998(m, D)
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
	Fn10965(m, K, X, aY, aZ, 2)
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
	g1 = Fn4449(m, K, 0, 10)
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
	g4 = Fn9998(m, D)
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
	Fn10965(m, a0, bK, aY, aZ, cS)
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
	cU = 4332
bM:
	a1 = cU
	goto O
bL:
	cU = 4331
	goto bM
P:
	aE = 0
	hm = m.G1
	if hm == 2 {
		goto bN
	}
	a2 = 25224068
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
	hH = Fn10650(m, a2)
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
	hL = Fn10635(m, aF, bP, a6)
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
	Fn10629(m, aF)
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
	*(*int32)(unsafe.Add(a, uint32(a7+20))) = 4970
	if a4 != 0 {
		goto b9
	}
	cZ = 3288
ca:
	*(*int32)(unsafe.Add(a, uint32(a7+16))) = cZ
	if a3 != 0 {
		goto cb
	}
	c0 = 4963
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
	c2 = 4332
ce:
	E = c2
	goto S
cd:
	c2 = 4331
	goto ce
T:
	aG = 0
	h7 = m.G1
	if h7 == 2 {
		goto cf
	}
	a8 = 25242445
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
	it = Fn10650(m, a8)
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
	ix = Fn10635(m, aH, bX, bc)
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
	Fn10629(m, aH)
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
	*(*int32)(unsafe.Add(a, uint32(bd+20))) = 4970
	if ba != 0 {
		goto cB
	}
	c7 = 3288
cC:
	*(*int32)(unsafe.Add(a, uint32(bd+16))) = c7
	if a9 != 0 {
		goto cD
	}
	c8 = 4963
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
	da = 4332
cG:
	O = da
	goto W
cF:
	da = 4331
	goto cG
X:
	aI = 0
	iT = m.G1
	if iT == 2 {
		goto cH
	}
	be = 25301384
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
	je = Fn10650(m, be)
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
	ji = Fn10635(m, aJ, b5, bi)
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
	Fn10629(m, aJ)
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
	*(*int32)(unsafe.Add(a, uint32(bj+20))) = 4970
	if bg != 0 {
		goto c3
	}
	df = 3288
c4:
	*(*int32)(unsafe.Add(a, uint32(bj+16))) = df
	if bf != 0 {
		goto c5
	}
	dg = 4963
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
	bk = 25224068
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
	jR = Fn9998(m, bk)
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
	jU = Fn10628(m, bl)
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
	bm = 25242445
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
	kp = Fn9998(m, bm)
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
	ks = Fn10628(m, bn)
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
	bo = 25301384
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
	kX = Fn9998(m, bo)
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
	k0 = Fn10628(m, bp)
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
	*(*int32)(unsafe.Add(a, _consts[98])) = cd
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
	lB = Fn9527(m, k, ch)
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
	lE = Fn7649(m, bq)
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
	cj = Fn12747(m, ma, ci<<2)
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
	dU = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn5113(m, 25167408, dY)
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
	cl = *(*int32)(unsafe.Add(a, _consts[51]))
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
	ms = Fn4013(m, 2, d)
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
	Fn11509(m, cr, by, 0)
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
func Fn9810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aL = dc
	aM = dd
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
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aU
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
	Fn9530(m, f)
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
	af = dr
	ag = base.B2i32(uint32(y&532676608) < 12582912)
	goto aA
aB:
	if ag != 0 {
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
	dv = Fn4608(m, f)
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
	dy = Fn4615(m, aO)
	a = m.M
	b = m.StepsLeft
	bI = dy + 12
	dz = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = bI
	bK = dz
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn9514(m, f, af, 0, aQ)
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
	dT = Fn4608(m, c)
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
	dW = *(*int32)(unsafe.Add(a, _consts[24]))
	if dW <= bT {
		aW = 0
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bT<<4)+uint32(_consts[25])))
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
	d4 = Fn7669(m, F, 5, 25250815, 3377)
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
	d9 = Fn4645(m, c, J)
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
	Fn9882(m, J, n, l, z, A, G)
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
	bc = em
	bd = en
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
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bl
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
	Fn9530(m, g)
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
	au = eB
	av = base.B2i32(uint32(B&532676608) < 12582912)
	goto a6
a7:
	if av != 0 {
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
	eF = Fn4608(m, g)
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
	eI = Fn4615(m, bf)
	a = m.M
	b = m.StepsLeft
	cd = eI + 12
	eJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = cd
	cf = eJ
	goto be
bg:
	m.StepsLeft = b - 1
	Fn9514(m, g, au, 0, bh)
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
	e3 = Fn4608(m, c)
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
	e6 = *(*int32)(unsafe.Add(a, _consts[24]))
	if e6 <= cn {
		bn = 0
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cn<<4)+uint32(_consts[25])))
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
	fd = Fn9884(m, c, W, aE, X, aF, aC, aB)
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
	fi = Fn9886(m, c, Y, aH, aG)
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
func Fn10240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aY = *(*int32)(unsafe.Add(a, _consts[51]))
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
	cD = Fn10081(m, u, a9)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[100]))
	V = c3
	I = bc
	goto al
am:
	aq = 0
	m.StepsLeft = b - 1
	c5 = Fn11065(m, U, V, aq, aq)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[101]))
	at = c9
	goto ar
as:
	au = 1
	m.StepsLeft = b - 1
	db = Fn10885(m, U, at, au, I)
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
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = e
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
	bi = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = bi
	dr = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	X = dr
	goto H
I:
	bj = 2
	m.StepsLeft = b - 1
	Fn10193(m, X, bj)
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
	dw = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = dw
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
	dx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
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
	dR = Fn12480(m, 28450176, Y)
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
	Fn10367(m, aA)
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
	Fn12766(m, j, e3, bV, 1000000000, bV)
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
	eb = Fn10195(m, J, ag, 2)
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
	aF = 4732
	aG = aD
	aH = 4733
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
	bE = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bE
	aJ = bE
	aK = aI
	goto aZ
a0:
	m.StepsLeft = b - 1
	eB = Fn5300(m, aJ, aF, aG, aH, ac)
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
func Fn10391(m *base.Module, l0 int32) int32 {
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
	if ad == 27871152 {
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
	Fn5123(m, L, 27871152)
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
	Fn5124(m, u, 25267468)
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
	cp = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	cq = Fn7626(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	az = cp
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5083(m, az, 25386964, J)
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
	Fn9568(m, d)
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
	cN = Fn10380(m, t, af)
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
	Fn10485(m, ah, e, bk)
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
	Fn5653(m, d, R)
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
	Fn5653(m, d, S)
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
	Fn5653(m, d, T)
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
	Fn5653(m, d, U)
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
	Fn5653(m, d, f)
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
	Fn5653(m, d, e)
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
	Fn5227(m, d)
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
	dm = *(*int32)(unsafe.Add(a, _consts[77]))
	aT = dm
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5083(m, aT, 25213526, 0)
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
func Fn10558(m *base.Module, l0 int32) int32 {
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
	ba = base.B2i32(I == 27873328)
	if I == 27873328 {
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
	Fn5123(m, B, 27873328)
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
	db = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = db
	goto aG
aH:
	m.StepsLeft = b - 1
	dd = Fn4011(m, aD, Z)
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
	dz = *(*int32)(unsafe.Add(a, _consts[103]))
	r = s
	o = dz
	goto b
aP:
	dy = *(*int32)(unsafe.Add(a, _consts[104]))
	r = s
	o = dy
	goto b
aO:
	dx = *(*int32)(unsafe.Add(a, _consts[105]))
	r = s
	o = dx
	goto b
aN:
	dw = *(*int32)(unsafe.Add(a, _consts[106]))
	r = s
	o = dw
	goto b
aM:
	dv = *(*int32)(unsafe.Add(a, _consts[107]))
	r = s
	o = dv
	goto b
aR:
	du = *(*int32)(unsafe.Add(a, _consts[108]))
	r = s
	o = du
	goto b
aL:
	dt = *(*int32)(unsafe.Add(a, _consts[109]))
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
	dR = *(*int32)(unsafe.Add(a, _consts[71]))
	aa = dR
	ab = bw ^ K - bw
	goto aY
aZ:
	aH = 1
	m.StepsLeft = b - 1
	dT = Fn4221(m, aa, aH, aH)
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
	Fn4028(m, c, 0, o)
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
	Fn4028(m, c, bD, 2)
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
	ev = *(*int32)(unsafe.Add(a, _consts[77]))
	af = ev
	goto bg
bh:
	bH = 0
	m.StepsLeft = b - 1
	Fn5083(m, af, 25235409, bH)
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
	eA = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	eB = Fn12728(m, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eC = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aO = eB
	aP = eC
	aQ = eA
	goto bm
bn:
	m.StepsLeft = b - 1
	eE = Fn9524(m, aQ, O, aO, aP)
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
	Fn4028(m, c, bQ, ah)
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
	fd = *(*int32)(unsafe.Add(a, _consts[77]))
	al = fd
	goto bz
bA:
	bV = 0
	m.StepsLeft = b - 1
	Fn5083(m, al, 25235409, bV)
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
	fi = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	fj = Fn12728(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fk = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aV = fj
	aW = fk
	aX = fi
	goto bF
bG:
	m.StepsLeft = b - 1
	fm = Fn9524(m, aX, R, aV, aW)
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
	Fn4028(m, c, 2, an)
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
	fW = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	fX = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	a0 = fW
	a1 = fX
	goto bO
bP:
	m.StepsLeft = b - 1
	fZ = Fn9524(m, a0, aq, aZ, a1)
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
	Fn4028(m, c, 3, as)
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
	gB = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	gC = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	a4 = gB
	a5 = gC
	goto bY
bZ:
	m.StepsLeft = b - 1
	gE = Fn9524(m, a4, av, a3, a5)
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
	Fn4028(m, c, 4, ax)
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
	Fn5124(m, D, 25172602)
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
	gY = *(*int32)(unsafe.Add(a, _consts[92]))
	a6 = gY
	goto au
av:
	m.StepsLeft = b - 1
	Fn5083(m, a6, 25215444, 0)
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
func Fn11067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, br, bs, bt, bu, bv, e, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, c, d, x, y, G, H, h, aH, aI, aJ, aK, aL int32
	var af, bJ, bK, bL, bM, bN, bO, bP, k, bQ, bR, ag, ah, aM, aN, I int32
	var bS, ai, i, C, J, l, aj, bT, aO, aP, bU, bV, j, bW, aQ, bX int32
	var aR, bY, bZ, b0, aS, K, R, aT, S, ak, b1, b2, b3, f, b4, T int32
	var b5, al, b6, U, am, b7, aU, an, b8, b9, ca, cb, cc, V, cd, ce int32
	var cf, cg, W, D, aV, aW, ch, ci, cj, ck, cl, cm, cn, ao, co, cp int32
	var X, cq, Y, Z, cr, aX, cs, ct, z, cu, cv, cw, cx, ap, aq, cy int32
	var cz, aY, cA, aZ, ar, cB, a0, a1, a2, a3, cC, cD, cE, cF, cG, cH int32
	var aa, cI, cJ, cK, a4, cL, L, cM, N, cN, a5, v, cO, cP, cQ, O int32
	var cR, P, cS, cT, cU, A, as, E, cV, cW, a6, a7, at, au, a8, a9 int32
	var ba, Q, bb, ab, cX, bc, cY, cZ, c0, c1, bd, av, ac, aw, ax, c2 int32
	var ay, az, aA, aB, c3, c4, c5, be, bf, bg, bh, c6, aC, c7, bi, bj int32
	var bk, c8, aD, c9, da, db, dc, dd, bl, de, df, B, F, dg, dh, di int32
	var dj, dk, dl, dm, ad, dn, do, bm, dp, ae, dq, bn, dr, ds, aE, dt int32
	var bo, du, dv, bp, dw, dx, dy, dz, dA, dB, dC, dD, aF, aG, dE, dF int32
	var dG, dH, dI, dJ, bq, dK, dL, dM, dN, dO, n, o, p, q, r, s int32
	var t, u, dP, dQ, dR, dS, dT, dU, g, dV, dW, dX int32
	w = 0
	br = m.G1
	if br == 2 {
		goto l
	}
	c = l0
	d = l1
	x = l2
	y = l3
	G = l4
	H = l5
	h = l6
	aH = w
	aI = w
	aJ = w
	aK = w
	aL = w
	af = w
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	k = w
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	i = aH
	C = aI
	J = aJ
	l = aK
	aj = aL
q:
	bT = m.G1
	aO = 0
	if base.B2i32(bT == aO)|base.B2i32(k == aO) != 0 {
		goto r
	}
	j = af
s:
	bW = m.G1
	if j != 0 {
		goto t
	}
	aQ = 1
u:
	if aQ != 0 {
		goto v
	}
w:
	b0 = m.G1
	if b0 == 0 {
		goto x
	}
	S = C
	ak = J
y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	f = S
A:
	b4 = m.G1
	if b4 != 0 {
		goto B
	}
	T = base.B2i32(f == 0)
C:
	b5 = m.G1
	if b5 == 0 {
		goto D
	}
	am = T
E:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	L = am
G:
	cM = m.G1
	if cM == 0 {
		goto H
	}
	a5 = L
I:
	v = a5
b:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
	O = i
K:
	cR = m.G1
	if cR != 0 {
		goto L
	}
	P = base.B2i32(O != 10)
M:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 5) != 0 {
		goto N
	}
O:
	cU = m.G1
	if cU == 0 {
		av = P
		ac = O
		aw = f
		ax = v
		goto f
	}
	A = P
	as = O
	E = v
g:
	cV = m.G1
	if cV == 0 {
		goto P
	}
	ab = as
Q:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(k == 6) != 0 {
		goto R
	}
S:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 7) != 0 {
		goto T
	}
	bd = ab
U:
	av = A
	ac = bd
	aw = f
	ax = E
f:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
	ay = av
	az = ac
	aA = aw
	aB = ax
W:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 8) != 0 {
		goto X
	}
Y:
	c5 = m.G1
	if c5 == 0 {
		goto Z
	}
	be = ay
	bf = az
	bg = aA
	bh = aB
aa:
	c6 = m.G1
	if c6 == 0 {
		goto ab
	}
	bj = c
	bk = d
ac:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(k == 9) != 0 {
		goto ad
	}
ae:
	dO = m.G1
	if dO == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 52
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bw
	d = bI
	x = bx
	y = by
	G = bz
	H = bA
	h = bB
	aH = bC
	aI = bD
	aJ = bE
	aK = bF
	aL = bG
	af = bH
	goto m
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = u
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = t
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 52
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
	k = bP
	goto o
p:
	bR = m.G0
	ag = bR - 16
	m.G0 = ag
	ah = 0
	aM = base.B2i32(c == ah) | base.B2i32(c&3 != ah)
	if aM == ah {
		goto ag
	}
	switch c {
	case 0:
		I = 28510708
		goto c
	default:
	case 2:
		goto ah
	case 6:
		goto ai
	}
	if c&1 != 0 {
		goto aj
	}
	aN = 28512220
ak:
	I = aN
c:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ai
	i = bS
	C = aM
	J = ai
	l = ai
	aj = ag
	goto q
ag:
	I = c + 4
	goto c
ai:
	I = 28510704
	goto c
ah:
	I = 28510700
	goto c
aj:
	aN = 28510636
	goto ak
r:
	aP = 1
	m.StepsLeft = b - 1
	bU = Fn11031(m, l, i, c, d, aP)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == aP {
		n = c
		o = d
		p = h
		q = i
		r = C
		s = J
		t = af
		u = 0
		goto a
	}
	j = bU
	goto s
t:
	aQ = bW
	goto u
v:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 1) != 0 {
		goto al
	}
am:
	bZ = m.G1
	if bZ == 0 {
		goto an
	}
	goto w
al:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, c, d, x, y, H)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bY = m.G1
	if bY == aR {
		n = c
		o = d
		p = h
		q = i
		r = C
		s = J
		t = j
		u = aR
		goto a
	}
	goto am
an:
	av = h
	ac = 10
	aw = C
	ax = J
	goto f
x:
	if C == 0 {
		goto ao
	}
	switch c {
	case 0:
		K = 28510708
		goto d
	default:
	case 2:
		goto ap
	case 6:
		goto aq
	}
	if c&1 != 0 {
		goto ar
	}
	aS = 28512220
as:
	K = aS
d:
	R = *(*int32)(unsafe.Add(a, uint32(K)))
	aT = base.B2i32(R == 0)
	if R == 0 {
		ay = h
		az = i
		aA = R
		aB = aT
		goto W
	}
	S = R
	ak = aT
	goto y
ao:
	K = c + 4
	goto d
aq:
	K = 28510704
	goto d
ap:
	K = 28510700
	goto d
ar:
	aS = 28510636
	goto as
z:
	m.StepsLeft = b - 1
	b2 = Fn10876(m, S, d, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		n = c
		o = d
		p = h
		q = i
		r = S
		s = ak
		t = j
		u = 2
		goto a
	}
	f = b2
	goto A
B:
	T = ak
	goto C
D:
	if T != 0 {
		v = T
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if al == 0 {
		v = al
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	U = b6&15 - 7
	switch U {
	case 0:
		v = U
		goto b
	default:
		A = h
		as = i
		E = U
		goto g
	case 4:
	}
	am = U
	goto E
F:
	aU = 2
	an = 0
	b8 = m.G1
	if b8 == aU {
		goto at
	}
	W = aU
	D = f
	aV = an
	aW = an
au:
	ch = m.G1
	if ch == 2 {
		goto av
	}
	ao = an
aw:
	co = m.G1
	if co == 0 {
		goto ax
	}
	Y = aV
	Z = aW
ay:
	cr = m.G1
	aX = 0
	if base.B2i32(cr == aX)|base.B2i32(ao == aX) != 0 {
		goto az
	}
	z = W
aA:
	cu = m.G1
	if cu == 0 {
		goto aB
	}
	ap = D
	aq = Z
aC:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(ao == 1) != 0 {
		goto aD
	}
	aZ = z
aE:
	ar = aZ
h:
	cB = m.G1
	if cB == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cL = m.G1
	if cL == 1 {
		n = c
		o = d
		p = h
		q = i
		r = f
		s = am
		t = j
		u = 3
		goto a
	}
	L = a4
	goto G
at:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	ce = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = cd
	D = cg
	aV = ce
	aW = cf
	goto au
j:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = a3
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = a0
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a2
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	a4 = 0
	goto i
av:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ao = cn
	goto aw
ax:
	cp = m.G0
	X = cp - 16
	m.G0 = X
	cq = *(*int32)(unsafe.Add(a, uint32(D+4)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cq
	Y = X
	Z = X + 12
	goto ay
az:
	m.StepsLeft = b - 1
	cs = Fn11009(m, W, D, Z)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		a0 = W
		a1 = D
		a2 = Z
		a3 = 0
		goto j
	}
	z = cs
	goto aA
aB:
	if z == 0 {
		goto aG
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cv != 0 {
		ar = z
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ap = cx
	aq = cw
	goto aC
aG:
	ar = 0
	goto h
aD:
	m.StepsLeft = b - 1
	cz = Fn10889(m, z, ap, aq)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cA = m.G1
	if cA == aY {
		a0 = z
		a1 = ap
		a2 = aq
		a3 = aY
		goto j
	}
	aZ = cz
	goto aE
aF:
	m.G0 = Y + 16
	a4 = ar
	goto i
H:
	if L == 0 {
		v = L
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if N == 0 {
		v = N
		goto b
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cN&15 != 7 {
		A = h
		as = i
		E = N
		goto g
	}
	a5 = N
	goto I
J:
	m.StepsLeft = b - 1
	cP = Fn11063(m, l, i, c, d, x, y, j, 10, h)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		n = c
		o = d
		p = h
		q = i
		r = f
		s = v
		t = j
		u = 4
		goto a
	}
	O = cP
	goto K
L:
	P = h
	goto M
N:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, P, c, d, x, y, H)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		n = c
		o = d
		p = P
		q = O
		r = f
		s = v
		t = j
		u = 5
		goto a
	}
	goto O
P:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l+84))))
	a6 = cW & 2
	if a6 == 0 {
		goto aH
	}
	bb = a6
aI:
	ab = bb
	goto Q
aH:
	a7 = l + 104
	m.StepsLeft = b - 1
	Fn10201(m, a7)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(a7)))
	au = *(*int32)(unsafe.Add(a, uint32(l+100)))
	if uint32(at) < uint32(au) {
		goto aJ
	}
	a8 = (at-au)>>2 + 1
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(l+108)))
	ba = int32(uint32(a9) >> 2)
	if ba == 0 {
		goto aL
	}
	if uint32(a9) < 8196 {
		goto aM
	}
	Q = base.B2i32(uint32(ba-2048) < uint32(a8))
k:
	if Q != 0 {
		be = A
		bf = Q
		bg = f
		bh = E
		goto aa
	}
	bb = Q
	goto aI
aJ:
	a8 = (au - at) >> 2
	goto aK
aL:
	Q = 0
	goto k
aM:
	Q = 1
	goto k
R:
	bc = 1
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, bc, c, d, x, y, H)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bc {
		n = c
		o = d
		p = A
		q = ab
		r = f
		s = E
		t = j
		u = 6
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	c0 = Fn10909(m, l, c, d, x, y, f, A)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		n = c
		o = d
		p = A
		q = ab
		r = f
		s = E
		t = j
		u = 7
		goto a
	}
	bd = c0
	goto U
V:
	m.G0 = aj + 16
	m.StepsLeft = b
	return ac
X:
	m.StepsLeft = b - 1
	Fn11064(m, c, d)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		n = c
		o = d
		p = ay
		q = az
		r = aA
		s = aB
		t = j
		u = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aC = l + 84
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bi = c7 | 2
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bi)
	bj = aC
	bk = bi
	goto ac
ad:
	aD = 0
	c9 = m.G1
	if c9 == 2 {
		goto aN
	}
	B = l
	F = aD
aO:
	dg = m.G1
	if dg == 2 {
		goto aP
	}
	ad = aD
aQ:
	dn = m.G1
	if dn == 0 {
		goto aR
	}
	bm = aD
aS:
	dp = m.G1
	if dp == 0 {
		goto aT
	}
	ae = F
aU:
	dq = m.G1
	bn = 0
	if base.B2i32(dq == bn)|base.B2i32(ad == bn) != 0 {
		goto aV
	}
aW:
	ds = m.G1
	if ds == 0 {
		goto aX
	}
	aE = ae
aY:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ad == 1) != 0 {
		goto aZ
	}
a0:
	dv = m.G1
	if dv == 0 {
		goto a1
	}
	bp = aE
a2:
	dw = m.G1
	if dw == 0 {
		goto a3
	}
a4:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(ad == 2) != 0 {
		goto a5
	}
a6:
	dD = m.G1
	if dD == 0 {
		goto a7
	}
a8:
	dN = m.G1
	if dN == 1 {
		n = bj
		o = bk
		p = be
		q = bf
		r = bg
		s = bh
		t = j
		u = 9
		goto a
	}
	goto ae
aN:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(bl)))
	df = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	B = de
	F = df
	goto aO
e:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aG
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = B
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aF
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	goto a8
aP:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	ad = dm
	goto aQ
aR:
	m.StepsLeft = b - 1
	do = Fn5632(m)
	a = m.M
	b = m.StepsLeft
	bm = do
	goto aS
aT:
	if bm != 0 {
		aE = F
		goto aY
	}
	if 2 <= uint32(F) {
		bp = F
		goto a2
	}
	ae = F ^ 1
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn10843(m, B, ae)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aF = ae
		aG = 0
		goto e
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	Fn5113(m, 25329724, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	du = m.G1
	if du == bo {
		aF = aE
		aG = bo
		goto e
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	dx = 2
	*(*uint8)(unsafe.Add(a, uint32(B+84))) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(B+28)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+16)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+216)))
	*(*int32)(unsafe.Add(a, uint32(B+76))) = dA
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn10844(m, B, 6)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		aF = bp
		aG = 2
		goto e
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11163(m *base.Module, l0 int32, l1 int32) int32 {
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
	b2 = Fn11103(m, h, g, a4)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[110]))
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
	cm = Fn5659(m, V, 28, 27859936)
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
	Fn5653(m, c, E)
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
	Fn5653(m, c, F)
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
	Fn5653(m, c, G)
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
	Fn5653(m, c, H)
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
	Fn5653(m, c, J)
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
	dv = Fn7171(m, N, af)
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
	dz = Fn7169(m, N, 0)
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
	dS = *(*int32)(unsafe.Add(a, _consts[62]))
	ah = dS
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5083(m, ah, 25217762, 0)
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
	dX = *(*int32)(unsafe.Add(a, _consts[62]))
	aV = dX
	goto at
au:
	m.StepsLeft = b - 1
	Fn5083(m, aV, 25345426, 0)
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
func Fn11276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	bB = Fn10081(m, t, ag)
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
	aP = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aP
	Q = aP
	goto N
O:
	aR = 1
	m.StepsLeft = b - 1
	Fn10843(m, Q, aR)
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
func Fn12117(m *base.Module, l0 int32, l1 int32) {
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
	Fn12590(m, 25373835, 25299046, 723, 25249551)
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
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+uint32(_consts[111]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+uint32(_consts[112]))))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cw - a8
	*(*int32)(unsafe.Add(a, uint32(R))) = a8 + 27892848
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
	Fn11688(m, W, T, V, U, 132, c)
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
	Fn12590(m, 25373835, 25299046, 723, 25249551)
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
	db = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+uint32(_consts[111]))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+uint32(_consts[112]))))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = db - bi
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi + 27892848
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
	Fn11688(m, ag, ac, af, ad, B, ae)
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
	Fn12590(m, 25373835, 25299046, 723, 25249551)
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
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+uint32(_consts[111]))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+uint32(_consts[112]))))
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dQ - by
	*(*int32)(unsafe.Add(a, uint32(al))) = by + 27892848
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
	Fn11689(m, as, an, ap, ao, 282, ar, aq)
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
	Fn12590(m, 25373835, 25299046, 723, 25249551)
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
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(bG)+uint32(_consts[111]))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bG)+uint32(_consts[112]))))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ex - bH
	*(*int32)(unsafe.Add(a, uint32(aw))) = bH + 27892848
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
	Fn11688(m, aC, ay, aB, az, C, aA)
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
	Fn11682(m, aU, aV, aW, aT, N)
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
func Fn12201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	var aD, aE, aF, aG, aH, a8, cs, ct, cu, cv, cw, cx, cy, a9, cz, ba int32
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
	Fn11987(m, c)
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
	Fn11682(m, O, ae, P, Q, N)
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
	Fn12027(m, D, c, R, T, 101, af)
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
	b1 = Fn12129(m, c, E, a3)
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
	Fn11682(m, ag, ai, aj, ah, 295)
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
	aE = ap
	aF = ao
	aG = d
	aH = k
	a8 = ap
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
	aE = cm
	aF = cn
	aG = co
	aH = cp
	a8 = cq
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
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aH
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
	cD = Fn11616(m, aq, 28, 4)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto at
	}
	bf = cD
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aD
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(aE)
	cG = 140
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(cG)
	dg = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dh
	bg = w
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	goto b
q:
	m.StepsLeft = b - 1
	Fn12027(m, e, x, W, X, Y, Z)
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
	cX = Fn12129(m, x, av, bh)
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
	Fn11682(m, aK, aL, aM, aN, 295)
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
func Fn12418(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ev, ew, ex, ey, ez, y, eA, eB, eC, eD, eE, eF, eG, T, s int32
	var cx, cy, cz, U, ap, eH, eI, eJ, eK, eL, eM, eN, c, eO, eP, V int32
	var aq, d, ar, eQ, cA, eR, eS, w, eT, W, eU, eV, eW, as, e, eX int32
	var eY, eZ, t, at, au, e0, G, e1, e2, e3, e4, e5, H, e6, e7, e8 int32
	var e9, fa, fb, I, bl, cB, cC, av, aw, fc, fd, fe, ff, fg, fh, fi int32
	var ax, fj, fk, cD, cE, ay, X, fl, cF, fm, fn, az, fo, Y, fp, fq int32
	var cG, fr, aA, fs, cH, bm, bn, ft, fu, fv, fw, fx, cI, cJ, fy, fz int32
	var fA, bo, bp, bq, br, bs, fB, fC, fD, fE, fF, fG, J, fH, fI, fJ int32
	var cK, fK, fL, cL, Z, x, fM, fN, fO, aB, fP, cM, aC, z, aa, fQ int32
	var cN, K, fR, fS, fT, fU, fV, bt, fW, fX, fY, bu, aD, cO, fZ, f0 int32
	var f1, f2, f3, f4, f5, cP, f6, f7, p, bv, aE, f8, cQ, f9, ga, gb int32
	var gc, gd, cR, ge, gf, gg, gh, gi, gj, bw, gk, gl, gm, cS, gn, ab int32
	var gp, aF, gq, bx, gr, gs, gt, gu, gv, by, gw, gx, gy, f, cT, cU int32
	var gz, gA, gB, gC, gD, gE, gF, bz, gG, gH, gI, gJ, gK, gL, gM, cV int32
	var gN, cW, gO, cX, aG, aH, gP, gQ, aI, gR, cY, gS, cZ, gT, c0, bA int32
	var bB, gU, gV, bC, gW, c1, gX, c2, c3, c4, c5, gY, gZ, g0, g1, g2 int32
	var g3, bD, g4, g5, g6, g7, g8, aJ, c6, bE, aK, g9, bF, ha, hb, hc int32
	var hd, he, c7, hf, hg, ac, c8, hh, hi, hj, hk, hl, hm, hn, bG, ho int32
	var hp, c9, ad, da, hq, hr, db, hs, ht, hu, hv, bH, hw, dc, hx, hy int32
	var dd, de, hz, hA, hB, hC, hD, hE, df, hF, hG, hH, hI, hJ, dg, u int32
	var dh, ae, bI, hK, hL, hM, A, L, hN, bJ, hO, hP, hQ, hR, hS, di int32
	var hT, hU, bK, bL, hV, hW, hX, hY, hZ, h0, h1, bM, h2, dj, h3, h4 int32
	var bN, h5, h6, dk, h7, aL, h8, dl, h9, ia, dm, dn, do, ib, ic, id int32
	var ie, ig, ih, dp, ii, ij, ik, dq, il, af, im, in, io, v, ip, aM int32
	var iq, ir, is, it, iu, aN, iv, iw, ix, iy, q, dr, N, ds, iz, iA int32
	var iB, iC, iD, iE, iF, bO, iG, O, B, iH, iI, dt, du, bP, ag, ah int32
	var iJ, aO, bQ, bR, iK, dv, iL, iM, dw, iN, dx, bS, iO, dy, dz, bT int32
	var aP, bU, bV, iP, ai, aQ, aR, aS, iQ, dA, iR, iS, dB, dC, dD, dE int32
	var dF, iT, iU, iV, iW, iX, iY, aT, iZ, i0, i1, dG, i2, C, i3, P int32
	var i4, i5, i6, dH, bW, dI, i7, aU, i8, i9, ja, jb, jc, jd, je, jf int32
	var bX, jg, jh, ji, jj, jk, jl, jm, jn, dJ, jo, jp, jq, jr, js, jt int32
	var ju, dK, jv, jw, jx, jy, jz, jA, jB, Q, jC, aV, jD, jE, jF, jG int32
	var jH, aW, jI, jJ, jK, jL, r, dL, R, dM, jM, jN, jO, jP, jQ, jR int32
	var jS, bY, jT, S, D, jU, jV, dN, dO, bZ, aj, ak, jW, aX, b0, b1 int32
	var jX, dP, jY, jZ, dQ, j0, dR, b2, j1, dS, dT, b3, aY, b4, b5, j2 int32
	var al, aZ, a0, a1, j3, dU, j4, j5, dV, dW, dX, dY, dZ, j6, j7, j8 int32
	var j9, ka, kb, a2, kc, kd, ke, d0, kf, a3, kg, d1, a4, kh, d2, a5 int32
	var ki, kj, d3, kk, a6, d4, b6, b7, b8, b9, kl, d5, d6, a7, km, kn int32
	var ko, d7, kp, a8, ca, cb, cc, cd, ce, kq, kr, cf, ks, kt, ku, kv int32
	var kw, cg, kx, ky, kz, a9, ch, d8, kA, kB, kC, kD, kE, kF, kG, am int32
	var kH, kI, d9, kJ, ea, ci, kK, kL, an, kM, eb, ec, kN, kO, ed, kP int32
	var ba, ao, kQ, kR, kS, ee, kT, bb, kU, kV, bc, kW, kX, kY, cj, kZ int32
	var k0, k1, bd, be, bf, k2, k3, k4, k5, k6, k7, ck, k8, k9, la, lb int32
	var lc, ef, cl, cm, bg, cn, co, ld, bh, le, cp, lf, lg, lh, li, lj int32
	var cq, lk, ll, lm, g, eg, eh, ln, lo, lp, lq, lr, ls, lt, cr, lu int32
	var lv, lw, lx, ly, lz, lA, ei, lB, ej, lC, ek, bi, bj, lD, lE, bk int32
	var lF, el, lG, em, lH, en, cs, ct, lI, lJ, cu, lK, eo, lL, ep, eq int32
	var er, es, lM, lN, lO, lP, lQ, lR, cv, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l2, l3, l4, l5, cw, l6, l7, l8, l9, ma, mb, mc, md, et, me int32
	var mf, mg, mh, mi, mj, mk, eu, ml, mm, mn, mo, mp, mq, mr, h, i int32
	var j, k, l, n, o, ms, mt, mu, mv, mw, mx, E, my, mz, mA int32
	_ = f9
	F = 0
	ev = m.G1
	if ev == 2 {
		goto x
	}
	T = l0
	s = l1
	cx = F
	cy = F
	cz = F
	U = F
	ap = F
y:
	eH = m.G1
	if eH == 2 {
		goto z
	}
	c = F
A:
	eO = m.G1
	if eO == 0 {
		goto B
	}
	aq = cx
	d = cy
	ar = cz
C:
	eQ = m.G1
	cA = 0
	if base.B2i32(eQ == cA)|base.B2i32(c == cA) != 0 {
		goto D
	}
	w = ar
E:
	eT = m.G1
	if eT != 0 {
		goto F
	}
	W = base.B2i32(w == 2)
G:
	eU = m.G1
	if eU == 0 {
		goto H
	}
	as = T
	e = ap
I:
	eX = m.G1
	if eX == 0 {
		goto J
	}
	t = as
	at = W
	au = U
K:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
M:
	fL = m.G1
	if fL == 0 {
		goto N
	}
	Z = at
	x = au
O:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 2) != 0 {
		goto P
	}
	aB = w
Q:
	fP = m.G1
	if fP == 0 {
		goto R
	}
	aC = s
	z = Z
	aa = aB
S:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 3) != 0 {
		goto T
	}
	ab = t
U:
	gp = m.G1
	if gp == 0 {
		goto V
	}
	aF = aC
W:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 4) != 0 {
		goto X
	}
Y:
	g8 = m.G1
	if g8 == 0 {
		goto Z
	}
	bE = aF
	aK = aa
aa:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(c == 5) != 0 {
		goto ab
	}
ac:
	hJ = m.G1
	if hJ == 0 {
		goto ad
	}
	dg = ab
	u = bE
	dh = z
	ae = aK
	bI = x
ae:
	hK = m.G1
	if hK == 0 {
		goto af
	}
	A = dg
	L = dh
ag:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 6) != 0 {
		goto ah
	}
	af = bI
ai:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(c == 7) != 0 {
		goto aj
	}
	v = ae
ak:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
	C = L
am:
	i3 = m.G1
	if i3 != 0 {
		goto an
	}
	P = base.B2i32(C == 0)
ao:
	i4 = m.G1
	if i4 == 0 {
		goto ap
	}
	aU = A
aq:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(c == 9) != 0 {
		goto ar
	}
as:
	jB = m.G1
	if jB == 0 {
		goto at
	}
	Q = aU
au:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(c == 10) != 0 {
		goto av
	}
	a3 = C
aw:
	kg = m.G1
	if kg == 0 {
		goto ax
	}
	a4 = e
ay:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 11) != 0 {
		goto az
	}
	d3 = Q
aA:
	kk = m.G1
	if kk == 0 {
		goto aB
	}
aC:
	a6 = d3
	d4 = u
	b6 = a3
	b7 = v
	b8 = P
	b9 = a4
aD:
	kl = m.G1
	if kl == 0 {
		goto aE
	}
	a7 = d4
aF:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(c == 12) != 0 {
		goto aG
	}
	d7 = a6
aH:
	kp = m.G1
	if kp == 0 {
		goto aI
	}
	a8 = d7
	ca = a7
	cb = b6
	cc = b7
	cd = b8
	ce = b9
aJ:
	kq = m.G1
	if kq == 0 {
		goto aK
	}
aL:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(c == 13) != 0 {
		goto aM
	}
aN:
	lc = m.G1
	if lc == 0 {
		goto aO
	}
	ef = a8
	cl = ca
	cm = cb
	bg = cc
	cn = cd
	co = ce
aP:
	ld = m.G1
	if ld != 0 {
		goto aQ
	}
	bh = d + 8
aR:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(c == 14) != 0 {
		goto aS
	}
aT:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(c == 15) != 0 {
		goto aU
	}
aV:
	mr = m.G1
	if mr == 0 {
		goto aW
	}
	m.StepsLeft = b
	return
x:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 28
	ez = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(y)))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(y)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	T = eA
	s = eG
	cx = eB
	cy = eC
	cz = eD
	U = eE
	ap = eF
	goto y
a:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = o
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 28
	m.StepsLeft = b
	return
z:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	c = eN
	goto A
B:
	eP = m.G0
	V = eP - 176
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+172)) = 0
	aq = V + 168
	d = V
	ar = V + 172
	goto C
D:
	m.StepsLeft = b - 1
	eR = Fn12417(m, T, ar, aq)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		h = T
		i = s
		j = aq
		k = ar
		l = U
		n = ap
		o = 0
		goto a
	}
	w = eR
	goto E
F:
	W = aq
	goto G
H:
	if W != 0 {
		a8 = T
		ca = s
		cb = W
		cc = w
		cd = U
		ce = ap
		goto aJ
	}
	eV = *(*int32)(unsafe.Add(a, _consts[74]))
	eW = *(*int32)(unsafe.Add(a, _consts[113]))
	as = base.B2i32(eW != 1)
	e = eV
	goto I
J:
	if as != 0 {
		dg = as
		u = s
		dh = W
		ae = w
		bI = U
		goto ae
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+168))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+172))
	t = eZ
	at = eY
	au = d + 8
	goto K
L:
	G = 0
	e1 = m.G1
	if e1 == 2 {
		goto aX
	}
	I = au
	bl = G
	cB = G
	cC = G
	av = G
	aw = G
aY:
	fc = m.G1
	if fc == 2 {
		goto aZ
	}
	ax = G
a0:
	fj = m.G1
	if fj == 0 {
		goto a1
	}
	ay = cB
	X = cC
a2:
	fl = m.G1
	cF = 0
	if base.B2i32(fl == cF)|base.B2i32(ax == cF) != 0 {
		goto a3
	}
	az = bl
a4:
	fo = m.G1
	if fo == 0 {
		goto a5
	}
	Y = I
a6:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(ax == 1) != 0 {
		goto a7
	}
	aA = az
a8:
	fs = m.G1
	if fs == 0 {
		goto a9
	}
	bm = av
	bn = aw
ba:
	ft = m.G1
	if ft == 0 {
		goto bb
	}
bc:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(ax == 2) != 0 {
		goto bd
	}
be:
	fw = m.G1
	if fw == 0 {
		goto bf
	}
bg:
	fx = m.G1
	if fx != 0 {
		goto bh
	}
	cI = 1
bi:
	cJ = cI
bj:
	fy = m.G1
	if fy == 0 {
		goto bk
	}
h:
	fz = m.G1
	if fz == 0 {
		goto bl
	}
i:
	cK = 1
	fK = m.G1
	if fK == cK {
		h = t
		i = s
		j = at
		k = w
		l = au
		n = e
		o = cK
		goto a
	}
	goto M
aX:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 24
	e5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(H)))
	e7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(H)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = e6
	bl = fb
	cB = e7
	cC = e8
	av = e9
	aw = fa
	goto aY
c:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bs
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = br
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 24
	goto i
aZ:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	ax = fi
	goto a0
a1:
	fk = m.G0
	cD = fk - 16
	m.G0 = cD
	cE = 0
	base.MemoryFill(m, I, cE, int32(160))
	ay = cE
	X = cD
	goto a2
a3:
	m.StepsLeft = b - 1
	fm = Fn11617(m)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		bo = I
		bp = bl
		bq = av
		br = aw
		bs = 0
		goto c
	}
	az = fm
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	Y = I + 8
	goto a6
a7:
	m.StepsLeft = b - 1
	fq = Fn11874(m)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fr = m.G1
	if fr == cG {
		bo = Y
		bp = az
		bq = av
		br = aw
		bs = cG
		goto c
	}
	aA = fq
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA
	m.StepsLeft = b - 1
	cH = Fn7134(m)
	a = m.M
	b = m.StepsLeft
	bm = cH + 1
	bn = cH
	goto ba
bb:
	switch bm {
	case 0:
		goto h
	case 1:
		cJ = ay
		goto bj
	case 2:
		goto bg
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5113(m, 25294842, X)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bo = Y
		bp = aA
		bq = bm
		br = bn
		bs = 2
		goto c
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	cI = ay
	goto bi
bk:
	m.StepsLeft = b - 1
	Fn11882(m, aA, cJ)
	a = m.M
	b = m.StepsLeft
	goto h
bl:
	fA = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	Fn11881(m, fA, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + 16
	goto i
N:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(cL+16))) = at
	Z = d + 8
	x = cL
	goto O
P:
	m.StepsLeft = b - 1
	fN = Fn6902(m, Z, w, t, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = t
		i = s
		j = Z
		k = w
		l = x
		n = e
		o = 2
		goto a
	}
	aB = fN
	goto Q
R:
	if aB != 2 {
		ef = t
		cl = s
		cm = Z
		bg = aB
		cn = x
		co = e
		goto aP
	}
	cM = e + 624
	*(*int32)(unsafe.Add(a, uint32(cM))) = s
	aC = d + 40
	z = d + 4
	aa = cM
	goto S
T:
	cN = 2
	K = 0
	fR = m.G1
	if fR == cN {
		goto bm
	}
	bu = aC
	aD = z
	cO = K
bn:
	fZ = m.G1
	if fZ == 2 {
		goto bo
	}
	cP = K
bp:
	f6 = m.G1
	if f6 == 0 {
		goto bq
	}
	bv = bu
	aE = cO
br:
	f8 = m.G1
	cQ = 0
	if base.B2i32(f8 == cQ)|base.B2i32(cP == cQ) != 0 {
		goto bs
	}
bt:
	gb = m.G1
	if gb == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gn = m.G1
	if gn == 1 {
		h = t
		i = aC
		j = z
		k = aa
		l = x
		n = e
		o = 3
		goto a
	}
	ab = cS
	goto U
bm:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(bt)))
	fX = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = fW
	aD = fX
	cO = fY
	goto bn
bv:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bv
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = aE
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	cS = 0
	goto j
bo:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cP = f5
	goto bp
bq:
	f7 = m.G0
	p = f7 - 48
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = 28448456
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cN
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	bv = p + 8
	aE = p
	goto br
bs:
	m.StepsLeft = b - 1
	f9 = Fn5299(m, 3472, bv, aD)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto bv
	}
	goto bt
bu:
	gc = *(*int32)(unsafe.Add(a, uint32(aD)))
	gd = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	m.G0 = aE + 48
	if gc != 0 {
		goto bw
	}
	cR = gd
bx:
	cS = cR
	goto j
bw:
	cR = 0
	goto bx
V:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	aF = d + 8
	goto W
X:
	bx = 0
	gr = m.G1
	if gr == 2 {
		goto by
	}
	f = aF
	cT = bx
	cU = bx
bz:
	gz = m.G1
	if gz == 2 {
		goto bA
	}
	bz = bx
bB:
	gG = m.G1
	if gG == 0 {
		goto bC
	}
	aG = cT
	aH = cU
bD:
	gP = m.G1
	if gP == 0 {
		goto bE
	}
	aI = aH
bF:
	gR = m.G1
	cY = 0
	if base.B2i32(gR == cY)|base.B2i32(bz == cY) != 0 {
		goto bG
	}
bH:
	cZ = aI
bI:
	gT = m.G1
	if gT == 0 {
		goto bJ
	}
	bA = aG
	bB = cZ
bK:
	gU = m.G1
	if gU == 0 {
		goto bL
	}
	bC = f
bM:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(bz == 1) != 0 {
		goto bN
	}
d:
	g7 = m.G1
	if g7 == 1 {
		h = ab
		i = aF
		j = z
		k = aa
		l = x
		n = e
		o = 4
		goto a
	}
	goto Y
by:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(by)))
	gx = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(by)+8))
	f = gw
	cT = gy
	cU = gx
	goto bz
k:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = c5
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = c2
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = c3
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	goto d
bA:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	bz = gF
	goto bB
bC:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(f+152))))
	if gH != 1 {
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(f+116)))
	gJ = *(*int32)(unsafe.Add(a, uint32(f+72)))
	m.StepsLeft = b - 1
	gK = Fn11943(m, gJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, gI, gK<<2)
	a = m.M
	b = m.StepsLeft
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(f+128))))
	if gL != 1 {
		goto l
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f+120)))
	m.StepsLeft = b - 1
	Fn5750(m, gM)
	a = m.M
	b = m.StepsLeft
l:
	cV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cV != 0 {
		goto bO
	}
bP:
	gN = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn11619(m, gN)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if cW != 0 {
		goto bQ
	}
bR:
	gO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn11875(m, gO)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aG = cX
	aH = base.B2i32(cX == 0)
	goto bD
bO:
	m.StepsLeft = b - 1
	Fn11985(m, cV)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn12277(m, cW)
	a = m.M
	b = m.StepsLeft
	goto bR
bE:
	if aH != 0 {
		cZ = aH
		goto bI
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f+24)))
	aI = gQ
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn9584(m, aI, aG)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		c2 = f
		c3 = aG
		c4 = aI
		c5 = 0
		goto k
	}
	goto bH
bJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bA = c0
	bB = base.B2i32(c0 == 0)
	goto bK
bL:
	if bB != 0 {
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bC = gV
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn9584(m, bC, bA)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gX = m.G1
	if gX == c1 {
		c2 = bC
		c3 = bA
		c4 = bB
		c5 = c1
		goto k
	}
	goto d
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = base.B2i32(aJ == 0)
	if aJ == 0 {
		a6 = ab
		d4 = c6
		b6 = z
		b7 = aJ
		b8 = x
		b9 = e
		goto aD
	}
	bE = c6
	aK = aJ
	goto aa
ab:
	bF = 0
	ha = m.G1
	if ha == 2 {
		goto bS
	}
	ac = aK
	c8 = bF
bT:
	hh = m.G1
	if hh == 2 {
		goto bU
	}
	bG = bF
bV:
	ho = m.G1
	if ho == 0 {
		goto bW
	}
	ad = c8
	da = bF
bX:
	hq = m.G1
	if hq == 0 {
		goto bY
	}
bZ:
	hr = m.G1
	db = 0
	if base.B2i32(hr == db)|base.B2i32(bG == db) != 0 {
		goto b0
	}
b1:
	ht = m.G1
	if ht == 0 {
		goto b2
	}
b3:
	hu = m.G1
	if hu == 0 {
		goto b4
	}
	bH = ad
b5:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bG == 1) != 0 {
		goto b6
	}
b7:
	hy = m.G1
	if hy == 0 {
		goto b8
	}
b9:
	hI = m.G1
	if hI == 1 {
		h = ab
		i = bE
		j = z
		k = aK
		l = x
		n = e
		o = 5
		goto a
	}
	goto ac
bS:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 8
	he = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(c7)))
	hg = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	ac = hf
	c8 = hg
	goto bT
m:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = de
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(df))) = ac
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dd
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 8
	goto b9
bU:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	bG = hn
	goto bV
bW:
	hp = m.G0
	c9 = hp - 16
	m.G0 = c9
	ad = c9
	da = base.B2i32(4294967287 < uint32(ac-9))
	goto bX
bY:
	if da != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5113(m, 25295800, ad)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		dd = ad
		de = 0
		goto m
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.StepsLeft = b - 1
	hv = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	bH = hv
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5292(m, bH, ac)
	a = m.M
	b = m.StepsLeft
	dc = 1
	hx = m.G1
	if hx == dc {
		dd = bH
		de = dc
		goto m
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	hL = *(*int32)(unsafe.Add(a, uint32(d)+168))
	hM = *(*int32)(unsafe.Add(a, uint32(d)+172))
	A = hM
	L = hL
	goto ag
ah:
	bJ = 0
	hO = m.G1
	if hO == 2 {
		goto ca
	}
	bK = bJ
	bL = bJ
cb:
	hV = m.G1
	if hV == 2 {
		goto cc
	}
	bM = bJ
cd:
	h2 = m.G1
	dj = 0
	if base.B2i32(h2 == dj)|base.B2i32(bM == dj) != 0 {
		goto ce
	}
	bN = bL
cf:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(bM == 1) != 0 {
		goto cg
	}
	aL = bK
ch:
	h8 = m.G1
	if h8 == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	il = m.G1
	if il == 1 {
		h = A
		i = u
		j = L
		k = ae
		l = bI
		n = e
		o = 6
		goto a
	}
	af = dq
	goto ai
ca:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 8
	hS = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(di)))
	hU = *(*int32)(unsafe.Add(a, uint32(di)+4))
	bK = hT
	bL = hU
	goto cb
o:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = do
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = bK
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dn
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 8
	dq = 0
	goto n
cc:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	bM = h1
	goto cd
ce:
	m.StepsLeft = b - 1
	h3 = Fn8022(m)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		dn = bL
		do = 0
		goto o
	}
	bN = h3
	goto cf
cg:
	m.StepsLeft = b - 1
	h6 = Fn5659(m, 0, 16, 27866300)
	a = m.M
	b = m.StepsLeft
	dk = 1
	h7 = m.G1
	if h7 == dk {
		dn = bN
		do = dk
		goto o
	}
	aL = h6
	goto ch
ci:
	dl = aL + 20
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+16))))
	if h9&1 != 0 {
		goto cj
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = ia
ck:
	*(*int32)(unsafe.Add(a, uint32(dm))) = bN
	dq = aL
	goto n
cj:
	dm = dl
	goto ck
aj:
	m.StepsLeft = b - 1
	in = Fn9152(m, af, A, ae, L)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		h = A
		i = u
		j = L
		k = ae
		l = af
		n = e
		o = 7
		goto a
	}
	v = in
	goto ak
al:
	aM = 0
	iq = m.G1
	if iq == 2 {
		goto cl
	}
	q = v
	dr = aM
	N = aM
	ds = aM
cm:
	iz = m.G1
	if iz == 2 {
		goto cn
	}
	bO = aM
co:
	iG = m.G1
	if iG == 0 {
		goto cp
	}
	O = dr
	B = ds
cq:
	iH = m.G1
	if iH == 0 {
		goto cr
	}
	bP = O
	ag = N
	ah = B
cs:
	iJ = m.G1
	if iJ == 0 {
		goto ct
	}
	bR = bP
cu:
	iK = m.G1
	dv = 0
	if base.B2i32(iK == dv)|base.B2i32(bO == dv) != 0 {
		goto cv
	}
cw:
	iM = m.G1
	if iM == 0 {
		goto cx
	}
	dw = bR
cy:
	iN = m.G1
	if iN == 0 {
		goto cz
	}
	dy = q
	dz = dw
cA:
	bT = dy
	aP = dz
	bU = ag
	bV = ah
p:
	iP = m.G1
	if iP == 0 {
		goto cB
	}
	ai = bT
	aQ = aP
	aR = bU
	aS = bV
e:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(bO == 1) != 0 {
		goto cC
	}
cD:
	iS = m.G1
	if iS == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i2 = m.G1
	if i2 == 1 {
		h = A
		i = u
		j = L
		k = v
		l = af
		n = e
		o = 8
		goto a
	}
	C = dG
	goto am
cl:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 16
	iu = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(aN)))
	iw = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	q = iv
	dr = iw
	N = iy
	ds = ix
	goto cm
r:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = dF
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dB
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dD
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 16
	dG = 0
	goto q
cn:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	bO = iF
	goto co
cp:
	O = 0
	B = base.B2i32(q == 2)
	goto cq
cr:
	if B != 0 {
		bT = q
		aP = O
		bU = N
		bV = B
		goto p
	}
	if q == 0 {
		ai = q
		aQ = O
		aR = N
		aS = B
		goto e
	}
	if q&3 != 0 {
		ai = q
		aQ = O
		aR = N
		aS = B
		goto e
	}
	iI = *(*int32)(unsafe.Add(a, uint32(q)))
	if iI&31 != 12 {
		ai = q
		aQ = O
		aR = N
		aS = B
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(q+16)))
	du = dt & -2
	bP = du
	ag = dt
	ah = du
	goto cs
ct:
	aO = bP
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 27866364 {
		dw = aO
		goto cy
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aO+52)))
	if bQ != 0 {
		aO = bQ
		goto cF
	}
	bR = bQ
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5123(m, ah, 27866364)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		dB = q
		dC = bR
		dD = ag
		dE = ah
		dF = 0
		goto r
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	dx = q + 20
	bS = ag & 1
	if bS != 0 {
		bT = bS
		aP = dx
		bU = ag
		bV = ah
		goto p
	}
	iO = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = bS
	dz = iO
	goto cA
cB:
	dG = aP
	goto q
cC:
	m.StepsLeft = b - 1
	Fn5124(m, ai, 25306841)
	a = m.M
	b = m.StepsLeft
	dA = 1
	iR = m.G1
	if iR == dA {
		dB = ai
		dC = aQ
		dD = aR
		dE = aS
		dF = dA
		goto r
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	P = af
	goto ao
ap:
	if P == 0 {
		goto cG
	}
cH:
	i6 = m.G0
	dH = 16
	bW = i6 - dH
	m.G0 = bW
	m.StepsLeft = b - 1
	dI = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dI
	i7 = *(*int32)(unsafe.Add(a, uint32(dI+76)))
	m.G0 = bW + dH
	aU = i7
	goto aq
cG:
	i5 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if i5 != 0 {
		Q = A
		goto au
	}
	m.StepsLeft = b - 1
	Fn7419(m, C)
	a = m.M
	b = m.StepsLeft
	goto cH
ar:
	i9 = m.G1
	if i9 == 2 {
		goto cI
	}
	bX = aU
cJ:
	jg = m.G1
	jh = m.G1
	if jh == 2 {
		goto cK
	}
	dJ = 0
cL:
	if base.B2i32(jg == 0)|base.B2i32(dJ == 0) != 0 {
		goto cM
	}
cN:
	jp = m.G1
	if jp == 0 {
		goto cO
	}
cP:
	jA = m.G1
	if jA == 1 {
		h = aU
		i = u
		j = C
		k = v
		l = P
		n = e
		o = 9
		goto a
	}
	goto as
cI:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	bX = jf
	goto cJ
cQ:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = 0
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	dK = 4
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + dK
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = bX
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + dK
	goto cP
cK:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	dJ = jn
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn5281(m, bX, 6, 10)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		goto cQ
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aV = 0
	jD = m.G1
	if jD == 2 {
		goto cR
	}
	r = v
	dL = aV
	R = aV
	dM = aV
cS:
	jM = m.G1
	if jM == 2 {
		goto cT
	}
	bY = aV
cU:
	jT = m.G1
	if jT == 0 {
		goto cV
	}
	S = dL
	D = dM
cW:
	jU = m.G1
	if jU == 0 {
		goto cX
	}
	bZ = S
	aj = R
	ak = D
cY:
	jW = m.G1
	if jW == 0 {
		goto cZ
	}
	b1 = bZ
c0:
	jX = m.G1
	dP = 0
	if base.B2i32(jX == dP)|base.B2i32(bY == dP) != 0 {
		goto c1
	}
c2:
	jZ = m.G1
	if jZ == 0 {
		goto c3
	}
	dQ = b1
c4:
	j0 = m.G1
	if j0 == 0 {
		goto c5
	}
	dS = r
	dT = dQ
c6:
	b3 = dS
	aY = dT
	b4 = aj
	b5 = ak
s:
	j2 = m.G1
	if j2 == 0 {
		goto c7
	}
	al = b3
	aZ = aY
	a0 = b4
	a1 = b5
f:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(bY == 1) != 0 {
		goto c8
	}
c9:
	j5 = m.G1
	if j5 == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kf = m.G1
	if kf == 1 {
		h = Q
		i = u
		j = C
		k = v
		l = P
		n = e
		o = 10
		goto a
	}
	a3 = d0
	goto aw
cR:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 16
	jH = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(aW)))
	jJ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	r = jI
	dL = jJ
	R = jL
	dM = jK
	goto cS
u:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = dZ
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = dV
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dX
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 16
	d0 = 0
	goto t
cT:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	bY = jS
	goto cU
cV:
	S = 0
	D = base.B2i32(r == 2)
	goto cW
cX:
	if D != 0 {
		b3 = r
		aY = S
		b4 = R
		b5 = D
		goto s
	}
	if r == 0 {
		al = r
		aZ = S
		a0 = R
		a1 = D
		goto f
	}
	if r&3 != 0 {
		al = r
		aZ = S
		a0 = R
		a1 = D
		goto f
	}
	jV = *(*int32)(unsafe.Add(a, uint32(r)))
	if jV&31 != 12 {
		al = r
		aZ = S
		a0 = R
		a1 = D
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(r+16)))
	dO = dN & -2
	bZ = dO
	aj = dN
	ak = dO
	goto cY
cZ:
	aX = bZ
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == 27866364 {
		dQ = aX
		goto c4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if b0 != 0 {
		aX = b0
		goto db
	}
	b1 = b0
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn5123(m, ak, 27866364)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		dV = r
		dW = b1
		dX = aj
		dY = ak
		dZ = 0
		goto u
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	dR = r + 20
	b2 = aj & 1
	if b2 != 0 {
		b3 = b2
		aY = dR
		b4 = aj
		b5 = ak
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = b2
	dT = j1
	goto c6
c7:
	d0 = aY
	goto t
c8:
	m.StepsLeft = b - 1
	Fn5124(m, al, 25306841)
	a = m.M
	b = m.StepsLeft
	dU = 1
	j4 = m.G1
	if j4 == dU {
		dV = al
		dW = aZ
		dX = a0
		dY = a1
		dZ = dU
		goto u
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	d1 = e + 624
	*(*int32)(unsafe.Add(a, uint32(d1))) = u
	a4 = d1
	goto ay
az:
	d2 = 2
	a5 = 0
	m.StepsLeft = b - 1
	ki = Fn7136(m, v, Q, Q, d2, a5, a5, a5, a5, 28448456, d2)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		h = Q
		i = u
		j = a3
		k = v
		l = P
		n = a4
		o = 11
		goto a
	}
	d3 = ki
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	m.StepsLeft = b - 1
	Fn7419(m, a3)
	a = m.M
	b = m.StepsLeft
	goto aC
aE:
	d5 = *(*int32)(unsafe.Add(a, _consts[88]))
	if d5 != 0 {
		goto dc
	}
	d6 = 28494832
dd:
	a7 = d6
	goto aF
dc:
	d6 = d5
	goto dd
aG:
	m.StepsLeft = b - 1
	kn = Fn11193(m, a6, a7)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		h = a6
		i = a7
		j = b6
		k = b7
		l = b8
		n = b9
		o = 12
		goto a
	}
	d7 = kn
	goto aH
aI:
	m.G0 = d + 176
	m.StepsLeft = b
	return
aK:
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	goto aL
aM:
	cf = 0
	ks = m.G1
	if ks == 2 {
		goto de
	}
	a9 = 25261266
	ch = d
	d8 = cf
df:
	kA = m.G1
	if kA == 2 {
		goto dg
	}
	am = cf
dh:
	kH = m.G1
	if kH == 0 {
		goto di
	}
	ea = cf
	ci = d8
dj:
	kK = m.G1
	if kK == 0 {
		goto dk
	}
	an = ch
dl:
	kM = m.G1
	eb = 0
	if base.B2i32(kM == eb)|base.B2i32(am == eb) != 0 {
		goto dm
	}
	ed = a9
dn:
	kP = m.G1
	if kP == 0 {
		goto do
	}
	ba = ed
	ao = an
dp:
	kQ = m.G1
	if kQ == 0 {
		goto dq
	}
dr:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(am == 1) != 0 {
		goto ds
	}
	bb = ao
dt:
	kU = m.G1
	if kU == 0 {
		goto du
	}
	bc = ba
dv:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(am == 2) != 0 {
		goto dw
	}
	cj = bc
dx:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(am == 3) != 0 {
		goto dy
	}
dz:
	k1 = m.G1
	if k1 == 0 {
		goto dA
	}
dB:
	lb = m.G1
	if lb == 1 {
		h = a8
		i = ca
		j = cb
		k = cc
		l = cd
		n = ce
		o = 13
		goto a
	}
	goto aN
de:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 12
	kw = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(cg)))
	ky = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	a9 = kx
	ch = ky
	d8 = kz
	goto df
b:
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = bf
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 4
	k7 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = bd
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ci
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 12
	goto dB
dg:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	am = kG
	goto dh
di:
	kI = m.G0
	d9 = kI - 16
	m.G0 = d9
	m.StepsLeft = b - 1
	kJ = Fn10217(m)
	a = m.M
	b = m.StepsLeft
	ea = kJ
	ci = d9
	goto dj
dk:
	if ea != 0 {
		ba = a9
		ao = ch
		goto dp
	}
	kL = *(*int32)(unsafe.Add(a, _consts[68]))
	an = kL
	goto dl
dm:
	ec = 1
	m.StepsLeft = b - 1
	kN = Fn12686(m, 25399158, 34, ec, an)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == ec {
		bd = a9
		be = an
		bf = 0
		goto b
	}
	ed = kN
	goto dn
do:
	m.StepsLeft = b - 1
	Fn11483(m, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = ao
	goto dr
ds:
	m.StepsLeft = b - 1
	kS = Fn9416(m, ba, ao)
	a = m.M
	b = m.StepsLeft
	ee = 1
	kT = m.G1
	if kT == ee {
		bd = ba
		be = ao
		bf = ee
		goto b
	}
	bb = kS
	goto dt
du:
	kV = *(*int32)(unsafe.Add(a, _consts[114]))
	bc = kV
	goto dv
dw:
	m.StepsLeft = b - 1
	kX = Fn5087(m, bc, bb)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		bd = bc
		be = bb
		bf = 2
		goto b
	}
	cj = kX
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn5283(m, cj)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		bd = cj
		be = bb
		bf = 3
		goto b
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	bh = ef
	goto aR
aS:
	cp = 0
	lf = m.G1
	if lf == 2 {
		goto dC
	}
	g = bh
	eg = cp
	eh = cp
dD:
	ln = m.G1
	if ln == 2 {
		goto dE
	}
	cr = cp
dF:
	lu = m.G1
	if lu == 0 {
		goto dG
	}
	bi = eg
	bj = eh
dH:
	lD = m.G1
	if lD == 0 {
		goto dI
	}
	bk = bj
dJ:
	lF = m.G1
	el = 0
	if base.B2i32(lF == el)|base.B2i32(cr == el) != 0 {
		goto dK
	}
dL:
	em = bk
dM:
	lH = m.G1
	if lH == 0 {
		goto dN
	}
	cs = bi
	ct = em
dO:
	lI = m.G1
	if lI == 0 {
		goto dP
	}
	cu = g
dQ:
	lK = m.G1
	if base.B2i32(lK == 0)|base.B2i32(cr == 1) != 0 {
		goto dR
	}
g:
	lV = m.G1
	if lV == 1 {
		h = bh
		i = cl
		j = cm
		k = bg
		l = cn
		n = co
		o = 14
		goto a
	}
	goto aT
dC:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 12
	lj = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(cq)))
	ll = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	g = lk
	eg = lm
	eh = ll
	goto dD
v:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = es
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ep
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = eq
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 12
	goto g
dE:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	cr = lt
	goto dF
dG:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(g+152))))
	if lv != 1 {
		goto w
	}
	lw = *(*int32)(unsafe.Add(a, uint32(g+116)))
	lx = *(*int32)(unsafe.Add(a, uint32(g+72)))
	m.StepsLeft = b - 1
	ly = Fn11943(m, lx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, lw, ly<<2)
	a = m.M
	b = m.StepsLeft
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(g+128))))
	if lz != 1 {
		goto w
	}
	lA = *(*int32)(unsafe.Add(a, uint32(g+120)))
	m.StepsLeft = b - 1
	Fn5750(m, lA)
	a = m.M
	b = m.StepsLeft
w:
	ei = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ei != 0 {
		goto dS
	}
dT:
	lB = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn11619(m, lB)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ej != 0 {
		goto dU
	}
dV:
	lC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn11875(m, lC)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, uint32(g+28)))
	bi = ek
	bj = base.B2i32(ek == 0)
	goto dH
dS:
	m.StepsLeft = b - 1
	Fn11985(m, ei)
	a = m.M
	b = m.StepsLeft
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn12277(m, ej)
	a = m.M
	b = m.StepsLeft
	goto dV
dI:
	if bj != 0 {
		em = bj
		goto dM
	}
	lE = *(*int32)(unsafe.Add(a, uint32(g+24)))
	bk = lE
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn9584(m, bk, bi)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		ep = g
		eq = bi
		er = bk
		es = 0
		goto v
	}
	goto dL
dN:
	en = *(*int32)(unsafe.Add(a, uint32(g+20)))
	cs = en
	ct = base.B2i32(en == 0)
	goto dO
dP:
	if ct != 0 {
		goto g
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cu = lJ
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn9584(m, cu, cs)
	a = m.M
	b = m.StepsLeft
	eo = 1
	lL = m.G1
	if lL == eo {
		ep = cu
		eq = cs
		er = ct
		es = eo
		goto v
	}
	goto g
aU:
	lX = m.G1
	if lX == 2 {
		goto dW
	}
	cw = bg
dX:
	l6 = m.G1
	l7 = m.G1
	if l7 == 2 {
		goto dY
	}
	et = 0
dZ:
	if base.B2i32(l6 == 0)|base.B2i32(et == 0) != 0 {
		goto d0
	}
d1:
	mf = m.G1
	if mf == 0 {
		goto d2
	}
d3:
	mq = m.G1
	if mq == 1 {
		h = bh
		i = cl
		j = cm
		k = bg
		l = cn
		n = co
		o = 15
		goto a
	}
	goto aV
dW:
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	cw = l5
	goto dX
d4:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = 0
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	eu = 4
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + eu
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = cw
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + eu
	goto d3
dY:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	et = md
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn5281(m, cw, 6, 10)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		goto d4
	}
	goto d1
d2:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	base.Wasm_trap_unreachable()
	for {
	}
}
