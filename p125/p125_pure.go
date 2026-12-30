package p125

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p115"
	"unsafe"
)

func Fn59(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bw, bx, by, bz, bA, k, bB, bC, bD, bE, bF, bG, bH, aN, c int32
	var e, L, f, g, h, bI, bJ, bK, bL, bM, bN, bO, l, bP, N, bQ int32
	var aO, O, bR, P, p, bS, aP, bT, Q, aj, ak, bU, aQ, aR, bV, bW int32
	var bX, bY, bZ, al, b0, b1, b2, z, am, aS, b3, b4, b5, b6, b7, b8 int32
	var b9, an, ca, cb, R, aT, cc, aU, aV, cd, ce, cf, cg, ao, ch, aW int32
	var ci, cj, aX, aY, ck, cl, cm, cn, co, cp, ap, cq, cr, cs, ct, cu int32
	var aZ, cv, cw, S, aq, ar, as, cx, at, cy, cz, cA, cB, cC, au, cD int32
	var cE, cF, d, a0, A, cG, cH, cI, cJ, cK, cL, cM, B, cN, C, cO int32
	var T, U, V, cP, a1, cQ, a2, cR, cS, cT, a3, q, cU, cV, W, a4 int32
	var cW, a5, cX, cY, cZ, a6, c0, X, Y, c1, a7, c2, c3, c4, Z, aa int32
	var c5, c6, c7, ab, ac, ad, c8, c9, da, db, dc, dd, av, de, df, dg int32
	var ae, a8, dh, a9, di, ba, bb, j, bc, i, n, bd, dj, af, be, dk int32
	var dl, bf, bg, dm, dn, ag, D, do, dp, dq, aw, dr, ax, ay, az, aA int32
	var aB, ds, dt, du, bh, aC, ah, aD, aE, aF, aG, dv, E, F, G, H int32
	var I, J, dw, bi, dx, dy, dz, dA, dB, aH, dC, dD, dE, K, aI, bj int32
	var dF, dG, dH, dI, dJ, dK, dL, aJ, dM, dN, ai, bk, dO, bl, bm, dP int32
	var dQ, dR, dS, aK, dT, bn, dU, dV, bo, bp, dW, dX, dY, dZ, d0, d1 int32
	var aL, d2, d3, d4, d5, d6, bq, br, bs, bt, bu, bv, d7, d8, aM, d9 int32
	var ea, eb, r, s, t, u, v, w, x, ec, ed, ee, ef, eg, eh, o int32
	var ei, ej, ek int32
	y = 0
	bw = m.G1
	if bw == 2 {
		goto j
	}
	aN = l0
	c = l1
	e = l2
	L = y
	f = y
	g = y
	h = y
k:
	bI = m.G1
	if bI == 2 {
		goto l
	}
	l = y
m:
	bP = m.G1
	if bP != 0 {
		goto n
	}
	N = base.B2i32(e == 0)
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	P = N
	p = L
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	ak = P
s:
	bU = m.G1
	aQ = 0
	if base.B2i32(bU == aQ)|base.B2i32(l == aQ) != 0 {
		goto t
	}
u:
	cu = m.G1
	if cu == 0 {
		goto v
	}
	aZ = ak
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	ar = aZ
	as = p
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(l == 1) != 0 {
		goto z
	}
	a9 = ar
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	ba = as
	bb = f
	j = h
C:
	bc = a9
	i = ba
	n = bb
	bd = g
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto E
	}
	ag = bc
	D = bd
F:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	aw = ag
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	ax = aw
	ay = i
	az = n
	aA = D
	aB = j
J:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
	bh = c
L:
	aC = ax
	ah = bh
	aD = ay
	aE = az
	aF = aA
	aG = aB
f:
	dv = m.G1
	if dv == 0 {
		goto M
	}
	E = aC
	F = ah
	G = aD
	H = aE
	I = aF
	J = aG
d:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
O:
	d6 = m.G1
	if d6 == 0 {
		goto P
	}
	bq = E
	br = F
	bs = G
	bt = H
	bu = I
	bv = J
Q:
	d7 = m.G1
	if d7 == 0 {
		goto R
	}
	aM = bq
S:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
U:
	eb = m.G1
	if eb == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = bB
	c = bH
	e = bC
	L = bD
	f = bE
	g = bG
	h = bF
	goto k
a:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = x
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = v
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 28
	m.StepsLeft = b
	return 0
l:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	l = bO
	goto m
n:
	N = aN
	goto o
p:
	if N != 0 {
		E = N
		F = c
		G = L
		H = f
		I = g
		J = h
		goto d
	}
	aO = e & 3
	if aO != 0 {
		E = aO
		F = c
		G = L
		H = f
		I = g
		J = h
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = base.B2i32(O&31 != 7)
	if O&31 != 7 {
		E = bR
		F = c
		G = O
		H = f
		I = g
		J = h
		goto d
	}
	P = base.B2i32(c == 0)
	p = O
	goto q
r:
	if P != 0 {
		aj = P
		goto g
	}
	aP = c & 3
	if aP != 0 {
		aj = aP
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = bT&31 - 7
	switch Q {
	case 0:
		ax = Q
		ay = p
		az = f
		aA = g
		aB = h
		goto J
	case 1:
		aZ = Q
		goto w
	default:
		aj = Q
	}
g:
	ak = aj
	goto s
t:
	aR = 0
	bV = m.G1
	if bV == 2 {
		goto W
	}
	z = c
	am = 8
	aS = aR
X:
	b3 = m.G1
	if b3 == 2 {
		goto Y
	}
	an = aR
Z:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto aa
	}
	R = base.B2i32(z != 10)
ab:
	if R != 0 {
		goto ac
	}
	aT = 1
ad:
	if aT != 0 {
		goto ae
	}
af:
	cf = m.G1
	if cf == 0 {
		goto ag
	}
	ao = R
ah:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(an == 1) != 0 {
		goto ai
	}
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
al:
	ct = m.G1
	if ct == 1 {
		r = ak
		s = c
		t = p
		u = f
		v = g
		w = h
		x = 0
		goto a
	}
	goto u
W:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 12
	bZ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(al)))
	b1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	z = b0
	am = b1
	aS = b2
	goto X
h:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aY
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = z
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aX
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	goto al
Y:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	an = b9
	goto Z
aa:
	R = aS
	goto ab
ac:
	aT = ca
	goto ad
ae:
	cc = m.G1
	aU = 0
	if base.B2i32(cc == aU)|base.B2i32(an == aU) != 0 {
		goto am
	}
an:
	ce = m.G1
	if ce == 0 {
		goto ao
	}
	goto af
am:
	aV = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16891836, aV)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aX = R
		aY = aV
		goto h
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	cg = Fn5023(m, z)
	a = m.M
	b = m.StepsLeft
	ao = cg
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5022(m, z, ao, am)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ci = m.G1
	if ci == aW {
		aX = ao
		aY = aW
		goto h
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if p&8192 != 0 {
		goto ap
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = cw
aq:
	aq = S & 1
	if aq != 0 {
		bq = aq
		br = c
		bs = S
		bt = f
		bu = g
		bv = h
		goto Q
	}
	ar = aq
	as = S
	goto y
ap:
	S = int32(uint32(p) >> 15)
	goto aq
z:
	at = 0
	cy = m.G1
	if cy == 2 {
		goto ar
	}
	d = c
	a0 = at
	A = at
as:
	cG = m.G1
	if cG == 2 {
		goto at
	}
	B = at
au:
	cN = m.G1
	if cN != 0 {
		goto av
	}
	C = base.B2i32(d == 0)
aw:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
	U = C
	V = A
ay:
	cP = m.G1
	if V != 0 {
		goto az
	}
	a1 = 1
aA:
	if a1 != 0 {
		goto aB
	}
	q = U
aC:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto aD
	}
	W = base.B2i32(uint32(q) < 33554432)
aE:
	if W != 0 {
		goto aF
	}
	a4 = 1
aG:
	if a4 != 0 {
		goto aH
	}
aI:
	cZ = m.G1
	if cZ == 0 {
		goto aJ
	}
	X = q
	Y = W
aK:
	c1 = m.G1
	if Y != 0 {
		goto aL
	}
	a7 = 1
aM:
	if a7 != 0 {
		goto aN
	}
aO:
	c4 = m.G1
	if c4 == 0 {
		goto aP
	}
	Z = X
	aa = Y
e:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(B == 3) != 0 {
		goto aQ
	}
aR:
	c7 = m.G1
	if c7 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = 1
	dh = m.G1
	if dh == a8 {
		r = ar
		s = c
		t = as
		u = f
		v = g
		w = h
		x = a8
		goto a
	}
	a9 = ae
	goto A
ar:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(au)))
	cE = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(au)+8))
	d = cD
	a0 = cE
	A = cF
	goto as
c:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ad
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ac
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	ae = 0
	goto b
at:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	B = cM
	goto au
av:
	C = a0
	goto aw
ax:
	if C != 0 {
		Z = C
		aa = A
		goto e
	}
	if d&3 != 0 {
		Z = C
		aa = A
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T&2048 != 0 {
		Z = T
		aa = A
		goto e
	}
	U = T
	V = base.B2i32(T&16415 != 16389)
	goto ay
az:
	a1 = cP
	goto aA
aB:
	cQ = m.G1
	a2 = 0
	if base.B2i32(cQ == a2)|base.B2i32(B == a2) != 0 {
		goto aT
	}
aU:
	cS = m.G1
	if cS != 0 {
		goto aV
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = cT
aW:
	q = a3
	goto aC
aT:
	m.StepsLeft = b - 1
	Fn9456(m, d)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ab = U
		ac = V
		ad = 0
		goto c
	}
	goto aU
aV:
	a3 = U
	goto aW
aD:
	W = V
	goto aE
aF:
	a4 = cU
	goto aG
aH:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(B == 1) != 0 {
		goto aX
	}
aY:
	cY = m.G1
	if cY == 0 {
		goto aZ
	}
	goto aI
aX:
	m.StepsLeft = b - 1
	Fn5884(m, d, 2850, 0)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cX = m.G1
	if cX == a5 {
		ab = q
		ac = W
		ad = a5
		goto c
	}
	goto aY
aZ:
	ae = d
	goto b
aJ:
	if q&32768 != 0 {
		a6 = d + 16
		m.StepsLeft = b - 1
		Fn9317(m, a6)
		a = m.M
		b = m.StepsLeft
		c0 = *(*int32)(unsafe.Add(a, uint32(d)))
		X = a6
		Y = base.B2i32(c0&-33521664 != 32768)
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q & 16809983
	ae = d
	goto b
aL:
	a7 = c1
	goto aM
aN:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(B == 2) != 0 {
		goto a0
	}
a1:
	goto aO
a0:
	m.StepsLeft = b - 1
	Fn9360(m, X)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		ab = X
		ac = Y
		ad = 2
		goto c
	}
	goto a1
aP:
	ae = d
	goto b
aQ:
	m.StepsLeft = b - 1
	Fn5120(m, d)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		ab = Z
		ac = aa
		ad = 3
		goto c
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ba = 0
	bb = 4
	j = e + 12
	goto C
E:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af&8192 == 0 {
		goto a2
	}
	if uint32(int32(uint32(af)>>15)&127) <= uint32(i) {
		aC = j
		ah = c
		aD = i
		aE = n
		aF = af
		aG = j
		goto f
	}
	bf = j
a3:
	bg = bf + n
	dm = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	dn = *(*int32)(unsafe.Add(a, uint32(bg)))
	ag = dn
	D = dm
	goto F
a2:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	dk = base.B2i32(be <= i)
	if be <= i {
		aC = dk
		ah = c
		aD = i
		aE = n
		aF = af
		aG = j
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bf = dl
	goto a3
G:
	m.StepsLeft = b - 1
	dp = Fn5930(m, c, D, ag)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		r = ag
		s = c
		t = i
		u = n
		v = D
		w = j
		x = 2
		goto a
	}
	aw = dp
	goto H
I:
	bc = aw
	i = i + 2
	n = n + 8
	bd = D
	goto D
K:
	m.StepsLeft = b - 1
	dt = Fn3976(m, c, e)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		r = ax
		s = c
		t = ay
		u = az
		v = aA
		w = aB
		x = 3
		goto a
	}
	bh = dt
	goto L
M:
	m.StepsLeft = b
	return ah
N:
	bi = 0
	dx = m.G1
	if dx == 2 {
		goto a4
	}
	K = e
	aI = 7
	bj = bi
a5:
	dF = m.G1
	if dF == 2 {
		goto a6
	}
	aJ = bi
a7:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto a8
	}
	ai = base.B2i32(K != 10)
a9:
	if ai != 0 {
		goto ba
	}
	bk = 1
bb:
	if bk != 0 {
		goto bc
	}
bd:
	dR = m.G1
	if dR == 0 {
		goto be
	}
	aK = ai
bf:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aJ == 1) != 0 {
		goto bg
	}
bh:
	dV = m.G1
	if dV == 0 {
		goto bi
	}
bj:
	d5 = m.G1
	if d5 == 1 {
		r = E
		s = F
		t = G
		u = H
		v = I
		w = J
		x = 4
		goto a
	}
	goto O
a4:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aH)))
	dD = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	K = dC
	aI = dD
	bj = dE
	goto a5
i:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bp
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bo
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	goto bj
a6:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	aJ = dL
	goto a7
a8:
	ai = bj
	goto a9
ba:
	bk = dM
	goto bb
bc:
	dO = m.G1
	bl = 0
	if base.B2i32(dO == bl)|base.B2i32(aJ == bl) != 0 {
		goto bk
	}
bl:
	dQ = m.G1
	if dQ == 0 {
		goto bm
	}
	goto bd
bk:
	bm = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16891836, bm)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		bo = ai
		bp = bm
		goto i
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	dS = Fn5023(m, K)
	a = m.M
	b = m.StepsLeft
	aK = dS
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn5022(m, K, aK, aI)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dU = m.G1
	if dU == bn {
		bo = aK
		bp = bn
		goto i
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = d8
	goto S
T:
	m.StepsLeft = b - 1
	Fn4979(m, aM, 16800620, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		r = aM
		s = br
		t = bs
		u = bt
		v = bu
		w = bv
		x = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn133(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a1, a2, a3, a4, a5, c, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, i, v, ao, H, I, J, K, L, N, O, P, Q int32
	var R, bj, bk, bl, bm, bn, bo, bp, w, bq, br, x, bs, ap, aq, bt int32
	var bu, bv, bw, bx, ar, by, bz, y, as, bA, bB, bC, bD, bE, bF, bG int32
	var at, bH, bI, S, bJ, au, bK, bL, av, bM, bN, bO, bP, bQ, bR, bS int32
	var aw, bT, bU, bV, ax, bW, o, bX, ay, az, aA, T, p, bY, aB, aC int32
	var aD, q, z, A, aE, U, g, r, aF, aG, aH, bZ, b0, B, aI, aJ int32
	var aK, b1, b2, C, D, h, f, j, b3, b4, E, aL, aM, s, V, b5 int32
	var aN, b6, b7, b8, b9, ca, aO, cb, cc, F, aP, cd, ce, cf, cg, ch int32
	var ci, cj, aQ, ck, cl, G, cm, aR, W, cn, co, k, cp, aS, cq, aT int32
	var cr, cs, ct, cu, cv, cw, aU, cx, cy, cz, aV, aW, cA, X, cB, t int32
	var aX, cC, aY, Y, cD, cE, cF, cG, cH, aZ, a0, u, l, n, cI, cJ int32
	var cK, cL, Z, aa, cM, cN, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, cO, cP, cQ, cR, cS, cT, d, cU, cV, cW int32
	_ = cJ
	e = 0
	a1 = m.G1
	if a1 == 2 {
		goto f
	}
	i = l0
	v = l1
	ao = e
	H = e
	I = e
	J = e
	K = e
	L = e
	N = e
	O = e
	P = e
	Q = e
	R = e
g:
	bj = m.G1
	if bj == 2 {
		goto h
	}
	w = e
i:
	bq = m.G1
	if bq == 0 {
		goto j
	}
	x = ao
k:
	bs = m.G1
	ap = 0
	if base.B2i32(bs == ap)|base.B2i32(w == ap) != 0 {
		goto l
	}
	o = K
m:
	bX = m.G1
	if bX == 0 {
		goto n
	}
	aA = x
	T = H
	p = L
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	aC = T
	aD = I
	q = N
	z = Q
	A = R
q:
	aE = i
	U = aA
	g = aC
	r = aD
	aF = J
	aG = O
	aH = P
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	C = aE
	D = U
	h = aF
	f = aG
	j = aH
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	s = C
	V = D
v:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(w == 1) != 0 {
		goto w
	}
	X = V
x:
	cB = m.G1
	if cB == 0 {
		u = s
		l = X
		n = f
		goto a
	}
	t = s
	aX = X
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	aZ = aX
	a0 = f
A:
	u = t
	l = aZ
	n = a0
a:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
b:
	cN = m.G1
	if cN == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 52
	a5 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	be = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = a6
	v = bi
	ao = a7
	H = a8
	I = a9
	J = ba
	K = bb
	L = bc
	N = bd
	O = be
	P = bf
	Q = bg
	R = bh
	goto g
c:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = an
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = am
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 52
	m.StepsLeft = b
	return 0
h:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	w = bp
	goto i
j:
	br = *(*int32)(unsafe.Add(a, uint32(i)+288))
	x = br
	goto k
l:
	aq = 0
	bt = m.G1
	if bt == 2 {
		goto F
	}
	y = x
	as = aq
G:
	bA = m.G1
	if bA == 2 {
		goto H
	}
	at = aq
I:
	bH = m.G1
	if bH == 0 {
		goto J
	}
	S = as
K:
	bJ = m.G1
	au = 0
	if base.B2i32(bJ == au)|base.B2i32(at == au) != 0 {
		goto L
	}
	av = y
M:
	bM = m.G1
	if bM == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bW = m.G1
	if bW == 1 {
		ab = i
		ac = x
		ad = H
		ae = I
		af = J
		ag = K
		ah = L
		ai = N
		aj = O
		ak = P
		al = Q
		am = R
		an = 0
		goto c
	}
	o = ax
	goto m
F:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	bz = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	y = by
	as = bz
	goto G
O:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = y
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = S
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 8
	ax = 0
	goto d
H:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	at = bG
	goto I
J:
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	S = bI
	goto K
L:
	m.StepsLeft = b - 1
	bK = Fn3907(m, S, y)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto O
	}
	av = bK
	goto M
N:
	ax = av
	goto d
n:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+24))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aA = az
	T = base.B2i32(uint32(az) < 2)
	p = ay
	goto o
p:
	if T != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = 1
	aD = 40
	q = aB
	z = aB + 8
	A = base.B2i32(v == 10)
	goto q
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	B = r + b0
	aI = U - 1
	if aI != g {
		goto P
	}
	aJ = z
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(B-16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(B-24)))
	C = B
	D = base.B2i32(b2 != 1)
	h = aK - b1
	f = aI
	j = aK
	goto t
P:
	aJ = B
	goto Q
u:
	if D != 0 {
		t = C
		aX = D
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C-20)))
	E = h - base.B2i32(b4 == 1)
	aL = base.B2i32(1073741823 < uint32(E))
	if aL != 0 {
		s = E
		V = aL
		goto v
	}
	aM = 1
	u = E
	l = E<<(uint(aM)%32) | aM
	n = f
	goto a
w:
	aN = 0
	b6 = m.G1
	if b6 == 2 {
		goto R
	}
	F = s
	aP = aN
S:
	cd = m.G1
	if cd == 2 {
		goto T
	}
	aQ = aN
U:
	ck = m.G1
	if ck == 0 {
		goto V
	}
	G = aP
W:
	cm = m.G1
	aR = 0
	if base.B2i32(cm == aR)|base.B2i32(aQ == aR) != 0 {
		goto X
	}
	k = G
Y:
	cp = m.G1
	if cp == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = 1
	cA = m.G1
	if cA == aW {
		ab = s
		ac = V
		ad = g
		ae = r
		af = h
		ag = o
		ah = p
		ai = q
		aj = f
		ak = j
		al = z
		am = A
		an = aW
		goto c
	}
	X = aV
	goto x
R:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	cc = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	F = cb
	aP = cc
	goto S
aa:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = F
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = G
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	aV = 0
	goto e
T:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aQ = cj
	goto U
V:
	cl = *(*int32)(unsafe.Add(a, _consts[2]))
	G = cl
	goto W
X:
	W = 1
	m.StepsLeft = b - 1
	cn = Fn4117(m, G, W, W)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == W {
		goto aa
	}
	k = cn
	goto Y
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if aS&16384 != 0 {
		goto ab
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = F
	aT = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aT
	aV = k
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(k))) = aS&-16744449 | 32768
	aT = F
	goto ac
z:
	if A == 0 {
		goto ad
	}
	Y = f
ae:
	if h&1 != 0 {
		goto af
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t-20)))
	if cF != 2 {
		goto b
	}
	if uint32(h) < 2 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+j<<2-8)))
	aZ = cH
	a0 = Y
	goto A
ad:
	aY = base.B2i32(g == f)
	if g == f {
		u = t
		l = v
		n = aY
		goto a
	}
	Y = aY
	goto ae
af:
	cD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+j<<2-4)))
	u = t
	l = cE
	n = Y
	goto a
B:
	m.StepsLeft = b - 1
	cJ = Fn3927(m, o, l)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ab = u
		ac = l
		ad = g
		ae = r
		af = h
		ag = o
		ah = p
		ai = q
		aj = n
		ak = j
		al = z
		am = A
		an = 2
		goto c
	}
	goto C
D:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aa = g + 1
	cM = base.B2i32(uint32(aa) < uint32(Z))
	if uint32(aa) < uint32(Z) {
		aE = cM
		U = Z
		g = aa
		r = r + 16
		aF = h
		aG = n
		aH = j
		goto r
	}
	goto b
E:
	m.StepsLeft = b
	return o
}
func Fn522(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ag, ah, ai, aj, ak, j, al, am, an, ao, ap, f, C, D, N int32
	var v, aq, ar, as, at, au, av, aw, h, ax, ay, O, d, az, P, aA int32
	var aB, g, aC, E, aD, k, Q, w, aE, aF, R, S, F, x, G, aG int32
	var H, aH, aI, T, U, l, e, aJ, aK, I, aL, V, c, J, aM, aN int32
	var W, X, Y, Z, aO, aa, aP, aQ, y, z, aR, ab, aS, aT, K, aU int32
	var ac, A, n, aV, B, aW, ad, aX, aY, L, aZ, a0, ae, a1, a2, af int32
	var o, a3, p, q, r, s, t, a4, a5, a6, a7, a8, a9, u, ba, bb int32
	var bc int32
	i = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	f = l0
	C = i
	D = i
	N = i
	v = i
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	h = i
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	d = N
k:
	az = m.G1
	P = 0
	if base.B2i32(az == P)|base.B2i32(h == P) != 0 {
		goto l
	}
	g = D
m:
	aC = m.G1
	if aC != 0 {
		goto n
	}
	E = base.B2i32(g&1 == 0)
o:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	x = E
	G = v
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	T = g
s:
	U = x
	l = G
	e = T
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	I = U
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	c = f
	J = I
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	y = J
	z = l
z:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	K = y
B:
	aU = m.G1
	if K != 0 {
		goto C
	}
	ac = 1
D:
	if ac == 0 {
		o = e
		goto b
	}
	A = K
	n = z
c:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	B = A
F:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	L = c
H:
	aZ = m.G1
	if aZ == 0 {
		goto I
	}
J:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	af = e
L:
	o = af
b:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = al
	C = ap
	D = ao
	N = am
	v = an
	goto g
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = t
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	m.StepsLeft = b
	return 0
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	h = aw
	goto i
j:
	ay = m.G0
	O = ay + -64
	m.G0 = O
	d = O
	goto k
l:
	m.StepsLeft = b - 1
	aA = Fn521(m, f)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		p = f
		q = C
		r = D
		s = v
		t = 0
		goto a
	}
	g = aA
	goto m
n:
	E = C
	goto o
p:
	if E != 0 {
		F = v
		goto d
	}
	k = g >> 1
	Q = 0
	w = base.B2i32(Q <= k)
	if w == Q {
		goto N
	}
	aF = base.B2i32(1073740 < uint32(k))
	if 1073740 < uint32(k) {
		F = w
		goto d
	}
	R = aF
O:
	S = 1
	U = R
	l = w
	e = int32(uint32(g)>>(uint(S)%32))*2000 | S
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 2001
	x = d + 48
	G = F
	goto q
N:
	aE = base.B2i32(4293893555 < uint32(k))
	if 4293893555 < uint32(k) {
		R = aE
		goto O
	}
	F = w
	goto d
r:
	H = 1
	m.StepsLeft = b - 1
	aH = Fn10772(m, g, 42, H, x)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == H {
		p = f
		q = x
		r = g
		s = G
		t = H
		goto a
	}
	T = aH
	goto s
u:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	I = base.B2i32(aK&128 == 0)
	goto v
w:
	if I != 0 {
		o = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c = V
	J = base.B2i32(V == 0)
	goto x
y:
	if J != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = aN & 31
P:
	Z = Y - 10
	switch Z {
	case 0:
		A = Z
		n = l
		goto c
	default:
	case 5:
		goto Q
	case 11:
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	y = aQ
	z = d + 32
	goto z
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aP = base.B2i32(aa != 1)
	if aa != 1 {
		A = aP
		n = l
		goto c
	}
	o = e
	goto b
R:
	aO = base.B2i32(2 <= uint32(c))
	if 2 <= uint32(c) {
		A = aO
		n = l
		goto c
	}
	o = e
	goto b
e:
	W = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(W)%32)&43 != 0 {
		goto T
	}
	X = 0
U:
	if X != 0 {
		goto S
	}
	Y = c&1 | 20
	goto P
T:
	X = base.B2i32(uint32(W) <= 5)
	goto U
A:
	ab = 1
	m.StepsLeft = b - 1
	aS = Fn10772(m, c, y, ab, z)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == ab {
		p = c
		q = y
		r = e
		s = z
		t = 2
		goto a
	}
	K = aS
	goto B
C:
	ac = aU
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2000001
	B = d + 16
	goto F
G:
	ad = 1
	m.StepsLeft = b - 1
	aX = Fn10772(m, c, 47, ad, B)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == ad {
		p = c
		q = B
		r = e
		s = n
		t = 3
		goto a
	}
	L = aX
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	goto J
K:
	ae = 1
	m.StepsLeft = b - 1
	a1 = Fn10772(m, e, 43, ae, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == ae {
		p = L
		q = B
		r = e
		s = n
		t = 4
		goto a
	}
	af = a1
	goto L
M:
	m.G0 = d - -64
	m.StepsLeft = b
	return o
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var B, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var c, k, g, l, n, b, o, O, P, aK, aL, aM, aN, aO, aP, aQ int32
	var C, aR, aS, Q, aT, p, h, aU, D, R, S, T, q, aV, aW, aX int32
	var E, aY, aZ, a0, F, G, H, a1, r, s, I, i, a2, U, V, a3 int32
	var a4, a5, a6, a7, t, a8, a9, ba, bb, u, J, K, W, bc, bd, be int32
	var bf, bg, bh, bi, X, bj, bk, L, bl, Y, bm, bn, Z, bo, bp, bq int32
	var br, bs, bt, bu, v, bv, bw, bx, aa, by, w, bz, bA, bB, x, y int32
	var bC, N, bD, bE, ab, bF, bG, bH, ac, z, ad, ae, af, ag, bI, bJ int32
	var bK, ah, ai, aj, ak, al, j, A, am, an, bL, ao, bM, bN, bO, ap int32
	var aq, ar, bP, bQ, bR, as, at, au, av, bS, bT, bU, bV, bW, bX, e int32
	var bY, bZ, b0 int32
	var b1, b2 int64
	B = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	c = l0
	k = l1
	g = l2
	l = l3
	n = l4
	b = l5
	o = l6
	O = B
	P = B
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	C = B
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	p = O
	h = P
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	r = k
	s = l
	I = n
	i = o
l:
	a2 = m.G1
	U = 0
	if base.B2i32(a2 == U)|base.B2i32(C == U) != 0 {
		goto m
	}
	w = I
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	x = r
	y = g
p:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(C == 1) != 0 {
		goto q
	}
	ab = x
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	ac = c
	z = ab
	ad = y
	ae = s
	af = w
	ag = i
t:
	bI = m.G1
	if bI != 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(z)+28))
	ah = bJ
	ai = bK
v:
	aj = ac
	ak = ad
	al = ae
	j = af
	A = ag
	am = ah
	an = ai
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
a:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aB
	k = aJ
	g = aC
	l = aD
	n = aE
	b = aF
	o = aG
	O = aH
	P = aI
	goto f
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = av
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = h
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 36
	m.StepsLeft = f
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	C = aQ
	goto h
i:
	aS = m.G0
	Q = aS - 16
	m.G0 = Q
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	p = base.B2i32(aT&4 == 0)
	h = Q
	goto j
k:
	if p == 0 {
		goto z
	}
	D = l
A:
	R = 0
	if k != 0 {
		ac = R
		z = k
		ad = g
		ae = D
		af = n
		ag = o
		goto t
	}
	S = 0
	aj = R
	ak = g
	al = D
	j = n
	A = o
	am = S
	an = S
	goto w
B:
	T = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != aV {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != aW {
		F = 0
		G = q
		H = T
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E + a0
	F = aX
	G = E
	H = aZ
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	r = a1
	s = F
	I = G
	i = H
	goto l
z:
	if l != 0 {
		goto B
	}
	D = 42
	goto A
C:
	F = 0
	G = q
	H = T
	goto c
m:
	V = 0
	a3 = m.G1
	if a3 == 2 {
		goto D
	}
	u = 16790354
	J = 23
	K = r
	W = V
E:
	bc = m.G1
	if bc == 2 {
		goto F
	}
	X = V
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	L = W
I:
	bl = m.G1
	Y = 0
	if base.B2i32(bl == Y)|base.B2i32(X == Y) != 0 {
		goto J
	}
	Z = u
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = m.G1
	if by == 1 {
		as = r
		at = g
		au = I
		av = 0
		goto b
	}
	w = aa
	goto n
D:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = a8
	J = a9
	K = ba
	W = bb
	goto E
M:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	aa = 0
	goto d
F:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	X = bi
	goto G
H:
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	L = bk
	goto I
J:
	m.StepsLeft = f - 1
	bm = Fn9412(m, L, u, J, K)
	a = m.M
	f = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto M
	}
	Z = bm
	goto K
L:
	aa = Z
	goto d
o:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	x = bA
	y = bB
	goto p
q:
	N = 1
	m.StepsLeft = f - 1
	bD = Fn10772(m, x, y, N, h)
	a = m.M
	f = m.StepsLeft
	bE = m.G1
	if bE == N {
		as = x
		at = y
		au = w
		av = N
		goto b
	}
	ab = bD
	goto r
s:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	bH = bG | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(bH)
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	goto a
u:
	ah = p
	ai = z
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	if j == 0 {
		goto N
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ap = bN
	aq = bM
	ar = bO
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	b1 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = b2
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP&32767 | bQ<<15
	goto a
N:
	ao = 0
	ap = aj
	aq = ao
	ar = ao
	goto O
y:
	m.G0 = h + 16
	m.StepsLeft = f
	return b
}
func Fn1277(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, av, aw, ax, ay, az, G, aA, aB, b, H, aC, aD, aE, aF, aG int32
	var aH, aI, h, aJ, I, aK, i, J, aL, aM, aN, aO, K, aP, aQ, q int32
	var aR, aS, L, N, O, P, aT, r, aU, Q, aV, R, aW, S, g, aX int32
	var s, t, aY, aZ, a0, T, U, V, W, a1, u, a2, X, a3, a4, Y int32
	var Z, aa, ab, a5, v, a6, ac, a7, e, ad, a8, a9, ae, af, ag, ba int32
	var bb, bc, bd, be, j, f, bf, ah, w, bg, bh, ai, bi, bj, aj, ak int32
	var k, bk, x, bl, bm, bn, bo, bp, al, bq, br, y, l, bs, bt, bu int32
	var bv, bw, bx, by, n, bz, am, bA, bB, d, bC, bD, bE, an, bF, o int32
	var bG, ao, bH, ap, bI, bJ, z, bK, A, B, C, bL, bM, bN, bO, bP int32
	var bQ, aq, bR, bS, bT, ar, as, bU, D, bV, bW, bX, bY, bZ, at, E int32
	var F, b0, b1, b2, b3, b4, b5, au, b6, b7, b8 int32
	_ = bX
	p = 0
	av = m.G1
	if av == 2 {
		goto l
	}
	b = l0
	H = p
m:
	aC = m.G1
	if aC == 2 {
		goto n
	}
	h = p
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	i = H
	J = p
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
s:
	aO = m.G1
	K = 0
	if base.B2i32(aO == K)|base.B2i32(h == K) != 0 {
		goto t
	}
	q = i
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	S = q
w:
	g = S
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	ak = g
z:
	k = ak
e:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	D = k
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
D:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
F:
	bZ = m.G1
	if bZ == 0 {
		goto G
	}
H:
	m.StepsLeft = c
	return
l:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	aB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b = aA
	H = aB
	goto m
b:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = F
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = E
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 8
	m.StepsLeft = c
	return
n:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	h = aI
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = I
	J = base.B2i32(uint32(aK) <= uint32(I))
	goto q
r:
	if J != 0 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if aM&64 != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(aN) < 2 {
		g = i
		goto x
	}
f:
	goto s
t:
	m.StepsLeft = c - 1
	aP = Fn1278(m, b)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		E = i
		F = 0
		goto b
	}
	q = aP
	goto u
v:
	if q == 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
		S = aW
		goto w
	}
	aS = m.G0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	if L != 0 {
		r = L
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(aS-16)+12)) = N
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if P == O {
		r = O
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(P+12)))
	r = aT
g:
	aU = *(*int32)(unsafe.Add(a, uint32(r+312)))
	if aU&-3 != 0 {
		goto I
	}
	Q = 0
J:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	R = Q | aV&63487
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(R)
	k = R
	goto e
I:
	Q = 2048
	goto J
y:
	s = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t == 13 {
		goto K
	}
	a4 = m.G0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	if Y != 0 {
		v = Y
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(a4-16)+12)) = Z
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if ab == aa {
		v = aa
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	v = a5
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(v+312)))
	if a6&-3 != 0 {
		goto L
	}
	ac = 0
M:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	e = ac | a7&-2049
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(e)
	if t != 239 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag = af + 1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ba) <= uint32(ag) {
		f = e
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bb != 187 {
		f = e
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bc != 191 {
		f = e
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = be + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	k = j
	goto e
a:
	bf = f & 65471
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(bf)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(w) <= uint32(bg) {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bh != 10 {
		goto c
	}
	ai = ah - 2
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bi != 13 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	ak = aj
	goto z
K:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aY) <= uint32(s) {
		goto i
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aZ != 10 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g + 2
i:
	a0 = m.G0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if T != 0 {
		u = T
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(a0-16)+12)) = U
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if W == V {
		u = V
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W+12)))
	u = a1
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(u+312)))
	if a2&-3 != 0 {
		goto O
	}
	X = 0
P:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	f = X | a3&-2049
	goto a
O:
	X = 2048
	goto P
L:
	ac = 2048
	goto M
N:
	if t != 35 {
		f = e
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(a8) <= uint32(ad) {
		f = e
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a9 == 33 {
		goto Q
	}
	ae = e
R:
	f = ae
	goto a
Q:
	ae = e | 512
	goto R
A:
	x = 0
	bl = m.G1
	if bl == 2 {
		goto S
	}
	y = x
	l = x
T:
	bs = m.G1
	if bs == 2 {
		goto U
	}
	n = x
V:
	bz = m.G1
	am = 0
	if base.B2i32(bz == am)|base.B2i32(n == am) != 0 {
		goto W
	}
	d = y
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
Z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 1) != 0 {
		goto aa
	}
	o = l
ab:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
ad:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(n == 2) != 0 {
		goto ae
	}
	z = o
af:
	bK = m.G1
	if bK == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	as = 1
	bU = m.G1
	if bU == as {
		E = k
		F = as
		goto b
	}
	D = ar
	goto B
S:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	br = *(*int32)(unsafe.Add(a, uint32(al)+4))
	y = bq
	l = br
	goto T
d:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = C
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	ar = 0
	goto k
U:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	n = by
	goto V
W:
	m.StepsLeft = c - 1
	bA = Fn5715(m, 420)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		A = y
		B = l
		C = 0
		goto d
	}
	d = bA
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 1649267441664
	goto Z
aa:
	m.StepsLeft = c - 1
	bE = Fn5715(m, 64)
	a = m.M
	c = m.StepsLeft
	an = 1
	bF = m.G1
	if bF == an {
		A = d
		B = l
		C = an
		goto d
	}
	o = bE
	goto ab
ac:
	ao = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	goto ad
ae:
	ap = 1
	m.StepsLeft = c - 1
	bI = Fn5554(m, ap, 32)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == ap {
		A = d
		B = o
		C = 2
		goto d
	}
	z = bI
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	ar = z
	goto k
C:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	goto D
E:
	m.StepsLeft = c - 1
	bX = Fn1068(m, b)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		E = D
		F = 2
		goto b
	}
	goto F
G:
	at = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.StepsLeft = c - 1
	Fn7311(m, at)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5643(m, at)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = 0
	goto H
}
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var R, ao, S, b, ap, aq, ar, as, p, bg, bh, bi, bj, bk, bl, bm int32
	var q, bn, T, at, au, av, bo, aw, v, e, l, w, n, bp, ax, ay int32
	var x, r, bq, az, br, aA, bs, bt, aB, bu, bv, aC, y, g, bw, aD int32
	var bx, aE, by, bz, aF, bA, s, z, h, t, bB, aG, bC, bD, bE, bF int32
	var bG, aH, bH, bI, A, aI, bJ, U, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var aJ, bS, bT, V, bU, aK, bV, bW, W, bX, bY, bZ, b0, b1, b2, aL int32
	var b3, b4, b5, aM, aN, b6, B, b7, C, b8, b9, ca, D, cb, cc, cd int32
	var aO, aP, X, Y, o, Z, aa, ab, ce, u, cf, aQ, cg, aR, aS, ch int32
	var ci, cj, ac, ad, ae, E, af, aT, aU, F, ag, ah, aV, ai, ck, aW int32
	var cl, cm, cn, co, cp, i, cq, cr, cs, ct, cu, cv, cw, G, aj, ak int32
	var H, al, am, an, cx, cy, cz, cA, cB, cC, cD, cE, aX, cF, cG, aY int32
	var cH, cI, cJ, cK, cL, cM, cN, j, cO, cP, cQ, aZ, cR, a0, a1, cS int32
	var I, J, K, L, N, O, P, Q, cT, cU, cV, cW, cX, cY, f, cZ int32
	var c0, c1 int32
	k = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	R = l0
	ao = l1
	S = l2
	b = l3
	ap = k
	aq = k
	ar = k
	as = k
	p = k
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	q = k
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	v = ao
	e = ap
	l = aq
	w = ar
	n = as
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	x = v
	r = w
n:
	bq = m.G1
	if r != 0 {
		goto o
	}
	az = 1
p:
	if az != 0 {
		goto q
	}
	y = x
	g = l
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	s = y
	z = r
	h = n
	t = p
t:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
	B = g
v:
	b7 = m.G1
	if b7 != 0 {
		goto w
	}
	C = z + t
x:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
	D = e
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	aO = D
	aP = B
B:
	X = s
	Y = aO
	o = aP
	Z = C
	aa = h
	ab = t
b:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	F = X
	ag = b
	ah = Y
	aV = o
	ai = aa
D:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
	a0 = F
F:
	a1 = a0
G:
	cS = m.G1
	if cS == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 36
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	be = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = a7
	ao = bf
	S = a8
	b = a9
	ap = ba
	aq = bb
	ar = bc
	as = bd
	p = be
	goto h
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = Q
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = P
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 36
	m.StepsLeft = c
	return 0
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	q = bm
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = T + 16
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if av&8192 != 0 {
		goto I
	}
	aw = at
J:
	v = av
	e = aw
	l = T
	w = base.B2i32(au == 0)
	n = au
	goto l
I:
	bo = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = bo
	goto J
m:
	if w != 0 {
		X = v
		Y = e
		o = l
		Z = w
		aa = n
		ab = p
		goto b
	}
	ax = 127
	ay = int32(uint32(v)>>22) & ax
	x = ay
	r = base.B2i32(ay != ax)
	goto n
o:
	az = bq
	goto p
q:
	br = m.G1
	aA = 0
	if base.B2i32(br == aA)|base.B2i32(q == aA) != 0 {
		goto K
	}
	aB = x
L:
	bu = m.G1
	if bu != 0 {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = bv
N:
	y = aB
	g = aC
	goto r
K:
	m.StepsLeft = c - 1
	bs = Fn4504(m, l)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		I = x
		J = b
		K = e
		L = l
		N = r
		O = n
		P = p
		Q = 0
		goto a
	}
	aB = bs
	goto L
M:
	aC = l
	goto N
s:
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	bx = base.B2i32(aD == y)
	if aD == y {
		X = bx
		Y = e
		o = g
		Z = r
		aa = n
		ab = p
		goto b
	}
	aE = g + 16
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if by&32 != 0 {
		goto O
	}
	aF = aE
P:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = -1
	z = aF
	h = e + n
	t = bA
	goto t
O:
	bz = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bz
	goto P
u:
	aG = 0
	bC = m.G1
	if bC == 2 {
		goto Q
	}
	A = g
	aI = aG
R:
	bJ = m.G1
	if bJ != 0 {
		goto S
	}
	U = 0
T:
	bK = m.G1
	bL = m.G1
	if bL == 2 {
		goto U
	}
	aJ = aG
V:
	if base.B2i32(bK == 0)|base.B2i32(aJ == 0) != 0 {
		goto W
	}
	V = A
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = 1
	b6 = m.G1
	if b6 == aN {
		I = s
		J = b
		K = e
		L = g
		N = z
		O = h
		P = t
		Q = aN
		goto a
	}
	B = aM
	goto v
Z:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = A
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = U
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	aM = 0
	goto c
Q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 8
	bG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(aH)))
	bI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	A = bH
	aI = bI
	goto R
S:
	U = aI
	goto T
U:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aJ = bR
	goto V
W:
	m.StepsLeft = c - 1
	bS = Fn4504(m, A)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto Z
	}
	V = bS
	goto X
Y:
	if V < 0 {
		W = U
		goto d
	}
	aK = V & 16777215
	bV = *(*int32)(unsafe.Add(a, _consts[10]))
	if bV <= aK {
		W = 0
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[11])))
	W = bW
d:
	aM = W
	goto c
w:
	C = z
	goto x
y:
	m.StepsLeft = c - 1
	b9 = Fn8855(m, B, e, h, C)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		I = s
		J = b
		K = e
		L = B
		N = C
		O = h
		P = t
		Q = 2
		goto a
	}
	D = b9
	goto z
A:
	cc = base.B2i32(D != h)
	if D != h {
		a1 = s
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = cc
	aP = cd
	goto B
C:
	u = o + 16
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = cf & 8192
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cg == 1 {
		goto aa
	}
	if aQ == 0 {
		goto ab
	}
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = ci
	ad = cj
ac:
	ae = ad
	E = ac
	af = ad + ac
e:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = aT + E
	F = af
	ag = ae + E
	ah = aU
	aV = aT
	ai = aU
	goto D
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aQ == 0 {
		ae = aR
		E = u
		af = u
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = aR
	E = aS
	af = aS
	goto e
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = u
	ad = ch
	goto ac
E:
	aW = 0
	cl = m.G1
	if cl == 2 {
		goto ad
	}
	G = R
	aj = F
	ak = ai
	H = ag
	al = ah
	am = S
	an = aW
ae:
	cx = m.G1
	cy = m.G1
	if cy == 2 {
		goto af
	}
	aX = aW
ag:
	if base.B2i32(cx == 0)|base.B2i32(aX == 0) != 0 {
		goto ah
	}
	aY = G
ai:
	cH = m.G1
	if cH == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		I = F
		J = ag
		K = ah
		L = aV
		N = Z
		O = ai
		P = ab
		Q = 3
		goto a
	}
	a0 = aZ
	goto F
ad:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 28
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	G = cq
	aj = cr
	ak = cs
	H = ct
	al = cu
	am = cv
	an = cw
	goto ae
ak:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = an
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 28
	aZ = 0
	goto f
af:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aX = cE
	goto ag
ah:
	m.StepsLeft = c - 1
	cF = Fn8904(m, G, aj, ak, H, H, al, am, an)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ak
	}
	aY = cF
	goto ai
aj:
	aZ = aY
	goto f
H:
	m.StepsLeft = c
	return a1
}
func Fn1752(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aj, ak, al, am, an, y, ao, ap, aq, ar, c, q, V, r, as int32
	var at, au, av, aw, ax, ay, f, az, n, aA, aB, W, X, I, o, e int32
	var aC, z, J, K, aD, Y, aE, aF, Z, aG, aa, aH, g, A, aI, aJ int32
	var d, B, s, aK, aL, ab, aM, C, aN, ac, t, D, aO, aP, aQ, aR int32
	var aS, ad, aT, E, aU, ae, p, u, v, w, aV, aW, aX, af, L, N int32
	var O, aY, aZ, F, a0, a1, a2, ag, P, Q, R, a3, a4, G, a5, a6 int32
	var a7, S, T, ah, ai, a8, a9, U, ba, bb, bc, h, i, j, k, l int32
	var bd, be, bf, bg, bh, bi, H, bj, bk, bl int32
	x = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	c = l0
	q = x
	V = x
	r = x
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	f = x
g:
	az = m.G1
	if az != 0 {
		goto h
	}
	n = base.B2i32(c == 0)
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	I = q
	o = n
	e = r
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	K = I
m:
	aD = m.G1
	Y = 0
	if base.B2i32(aD == Y)|base.B2i32(f == Y) != 0 {
		goto n
	}
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	Z = K
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	d = c
	B = Z
	s = o
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = B
u:
	aN = m.G1
	if aN == 0 {
		goto v
	}
	t = C
	D = s
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
y:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	ad = d
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	E = ad
c:
	aU = m.G1
	if aU == 0 {
		goto C
	}
	p = E
	u = t
	v = D
	w = e
b:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	af = p
	L = u
	N = v
	O = w
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	F = af
I:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ag = F
	P = L
	Q = N
	R = O
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	G = ag
O:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
	S = G
	T = P
	ah = Q
	ai = R
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	U = S
U:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	bc = m.G1
	if bc == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = ao
	q = ar
	V = ap
	r = aq
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = l
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	m.StepsLeft = b
	return 0
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	f = ay
	goto g
h:
	n = V
	goto i
j:
	if n != 0 {
		p = c
		u = q
		v = n
		w = r
		goto b
	}
	if c&3 != 0 {
		p = c
		u = q
		v = n
		w = r
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		p = c
		u = q
		v = n
		w = r
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	I = X
	o = X
	e = W
	goto k
l:
	z = I
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 19316216 {
		Z = z
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if J != 0 {
		z = J
		goto Y
	}
	K = J
	goto m
n:
	m.StepsLeft = b - 1
	Fn5019(m, o, 19316216)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		h = c
		i = K
		j = o
		k = e
		l = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aa = c + 20
	if e&1 == 0 {
		goto Z
	}
	g = aa
aa:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A&1 == 0 {
		af = g
		L = A
		N = o
		O = e
		goto G
	}
	if A&64 != 0 {
		ag = g
		P = A
		Q = o
		R = e
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	d = g
	B = g + 20
	s = aJ
	goto s
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	g = aH
	goto aa
t:
	m.StepsLeft = b - 1
	aL = m.T0[s].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aM = m.G1
	if aM == ab {
		h = d
		i = B
		j = s
		k = e
		l = ab
		goto a
	}
	C = aL
	goto u
v:
	if C != 0 {
		S = d
		T = C
		ah = s
		ai = e
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 8589934593
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = ac
	D = base.B2i32(ac == 2)
	goto w
x:
	if D != 0 {
		E = d
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aP != 0 {
		E = d
		goto c
	}
	goto y
z:
	m.StepsLeft = b - 1
	aR = Fn9415(m, t, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		h = d
		i = t
		j = D
		k = e
		l = 2
		goto a
	}
	ad = aR
	goto A
B:
	m.StepsLeft = b
	return 2
C:
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ae
	m.StepsLeft = b
	return ae
D:
	m.StepsLeft = b - 1
	Fn5020(m, p, 16849292)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		h = p
		i = u
		j = v
		k = w
		l = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aZ = *(*int32)(unsafe.Add(a, _consts[12]))
	F = aZ
	goto I
J:
	m.StepsLeft = b - 1
	Fn4979(m, F, 16780975, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = F
		i = L
		j = N
		k = O
		l = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a4 = *(*int32)(unsafe.Add(a, _consts[13]))
	G = a4
	goto O
P:
	m.StepsLeft = b - 1
	Fn4979(m, G, 16802885, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		h = G
		i = P
		j = Q
		k = R
		l = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(S)+44))
	U = a9
	goto U
V:
	m.StepsLeft = b - 1
	Fn1826(m, T, U)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		h = U
		i = T
		j = ah
		k = ai
		l = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1753(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aQ, aR, aS, aT, aU, t, aV, aW, aX, aY, aZ, d, u, am, an int32
	var v, a0, a1, a2, a3, a4, a5, a6, f, a7, a8, ao, c, n, a9, ba int32
	var ap, aq, K, e, w, bb, E, L, N, bc, ar, bd, be, as, bf, at int32
	var bg, g, F, O, bh, au, P, av, bi, bj, bk, G, H, o, Q, x int32
	var bl, R, bm, bn, bo, bp, bq, p, br, bs, bt, bu, bv, bw, S, T int32
	var U, V, aw, ax, bx, by, bz, bA, bB, bC, bD, ay, bE, bF, W, az int32
	var X, Y, bG, aA, bH, bI, bJ, bK, bL, bM, bN, bO, bP, q, bQ, bR int32
	var bS, aB, bT, bU, Z, aa, bV, bW, bX, ab, bY, r, y, z, A, bZ int32
	var b0, b1, aC, ac, ad, ae, b2, b3, I, b4, b5, b6, aD, af, ag, ah int32
	var b7, b8, J, b9, ca, cb, aE, ai, aF, aG, cc, aj, cd, ce, cf, cg int32
	var ch, aH, ci, cj, B, aI, ck, cl, cm, cn, co, cp, cq, ak, cr, cs int32
	var aJ, C, aK, ct, cu, aL, cv, cw, cx, cy, al, cz, aM, cA, cB, aN int32
	var aO, cC, cD, cE, cF, cG, cH, aP, cI, cJ, cK, cL, cM, h, i, j int32
	var k, l, cN, cO, cP, cQ, cR, cS, D, cT, cU, cV int32
	_ = bH
	s = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	d = l0
	u = s
	am = s
	an = s
	v = s
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	f = s
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	c = am
	n = an
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	K = u
	e = n
	w = v
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	N = K
n:
	bc = m.G1
	ar = 0
	if base.B2i32(bc == ar)|base.B2i32(f == ar) != 0 {
		goto o
	}
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	as = N
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	o = d
	Q = as
	x = w
t:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	aa = Q
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	ab = o
z:
	bY = m.G1
	if bY == 0 {
		goto A
	}
	r = ab
	y = aa
	z = e
	A = x
b:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
	aC = r
	ac = y
	ad = z
	ae = A
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	I = aC
G:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	b6 = m.G1
	if b6 == 0 {
		goto J
	}
	aD = I
	af = ac
	ag = ad
	ah = ae
K:
	b7 = m.G1
	if b7 == 0 {
		goto L
	}
	J = aD
M:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
O:
	cb = m.G1
	if cb == 0 {
		goto P
	}
	aE = J
	ai = af
	aF = ag
	aG = ah
Q:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	cM = m.G1
	if cM == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = aV
	u = aW
	am = aZ
	an = aX
	v = aY
	goto f
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = l
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	m.StepsLeft = b
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto h
i:
	a8 = m.G0
	ao = a8 - 32
	m.G0 = ao
	c = ao
	n = base.B2i32(d == 0)
	goto j
k:
	if n != 0 {
		r = d
		y = u
		z = n
		A = v
		goto b
	}
	if d&3 != 0 {
		r = d
		y = u
		z = n
		A = v
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba&31 != 12 {
		r = d
		y = u
		z = n
		A = v
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = ap & -2
	K = aq
	e = aq
	w = ap
	goto l
m:
	E = K
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 19316216 {
		as = E
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if L != 0 {
		E = L
		goto U
	}
	N = L
	goto n
o:
	m.StepsLeft = b - 1
	Fn5019(m, e, 19316216)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		h = d
		i = N
		j = e
		k = w
		l = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	at = d + 20
	if w&1 == 0 {
		goto V
	}
	g = at
W:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F&1 == 0 {
		aC = g
		ac = F
		ad = e
		ae = w
		goto E
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17014971
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if F&16 == O {
		goto X
	}
	G = F
	H = O
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	if G&64 != 0 {
		aD = g
		af = G
		ag = e
		ah = H
		goto K
	}
	o = g
	Q = G
	x = H
	goto t
V:
	bg = *(*int32)(unsafe.Add(a, uint32(at)))
	g = bg
	goto W
X:
	bh = m.G0
	au = 16
	P = bh - au
	m.G0 = P
	m.StepsLeft = b - 1
	av = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = av
	bi = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bj = Fn10719(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = P + au
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	G = bk
	H = base.B2i32(base.B2i32(bj != 0) != 0)
	goto Y
u:
	R = 0
	bm = m.G1
	if bm == 2 {
		goto Z
	}
	S = 1143
	T = c
	U = 1144
	V = c
	aw = R
	ax = R
aa:
	bx = m.G1
	if bx == 2 {
		goto ab
	}
	ay = R
ac:
	bE = m.G1
	if bE == 0 {
		goto ad
	}
	X = aw
	Y = ax
ae:
	bG = m.G1
	aA = 0
	if base.B2i32(bG == aA)|base.B2i32(ay == aA) != 0 {
		goto af
	}
ag:
	bJ = m.G1
	if bJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = 1
	bT = m.G1
	if bT == aB {
		h = o
		i = Q
		j = e
		k = x
		l = aB
		goto a
	}
	goto v
Z:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	S = br
	T = bs
	U = bt
	V = bu
	aw = bw
	ax = bv
	goto aa
ai:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = X
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 24
	goto c
ab:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ay = bD
	goto ac
ad:
	bF = m.G0
	W = bF - 16
	m.G0 = W
	m.StepsLeft = b - 1
	az = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = az
	X = az
	Y = W
	goto ae
af:
	m.StepsLeft = b - 1
	bH = Fn5193(m, X, S, T, U, V)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ai
	}
	goto ag
ah:
	m.G0 = Y + 16
	goto c
w:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Z != 0 {
		aE = o
		ai = Z
		aF = e
		aG = x
		goto Q
	}
	aa = Z
	goto x
y:
	m.StepsLeft = b - 1
	bW = Fn1829(m, o)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		h = o
		i = aa
		j = e
		k = x
		l = 2
		goto a
	}
	ab = bW
	goto z
A:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
B:
	m.StepsLeft = b - 1
	Fn5020(m, r, 16849292)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		h = r
		i = y
		j = z
		k = A
		l = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b3 = *(*int32)(unsafe.Add(a, _consts[12]))
	I = b3
	goto G
H:
	m.StepsLeft = b - 1
	Fn4979(m, I, 16780975, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = I
		i = ac
		j = ad
		k = ae
		l = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b8 = *(*int32)(unsafe.Add(a, _consts[13]))
	J = b8
	goto M
N:
	m.StepsLeft = b - 1
	Fn4979(m, J, 16802885, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		h = J
		i = af
		j = ag
		k = ah
		l = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aj = 0
	cd = m.G1
	if cd == 2 {
		goto aj
	}
	B = ai
	aI = aj
ak:
	ck = m.G1
	if ck == 2 {
		goto al
	}
	ak = aj
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
	C = aI
	aK = aj
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
aq:
	cu = m.G1
	aL = 0
	if base.B2i32(cu == aL)|base.B2i32(ak == aL) != 0 {
		goto ar
	}
as:
	cw = m.G1
	if cw == 0 {
		goto at
	}
au:
	cx = m.G1
	if cx == 0 {
		goto av
	}
	al = C
aw:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ak == 1) != 0 {
		goto ax
	}
ay:
	cB = m.G1
	if cB == 0 {
		goto az
	}
aA:
	cL = m.G1
	if cL == 1 {
		h = aE
		i = ai
		j = aF
		k = aG
		l = 6
		goto a
	}
	goto S
aj:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aH)))
	cj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	B = ci
	aI = cj
	goto ak
d:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aO
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = B
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	goto aA
al:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ak = cq
	goto am
an:
	cs = m.G0
	aJ = cs - 16
	m.G0 = aJ
	C = aJ
	aK = base.B2i32(4294967287 < uint32(B-9))
	goto ao
ap:
	if aK != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5009(m, 16906436, C)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aN = C
		aO = 0
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	cy = Fn5160(m)
	a = m.M
	b = m.StepsLeft
	al = cy
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5185(m, al, B)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cA = m.G1
	if cA == aM {
		aN = al
		aO = aM
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aJ, aK, aL, aM, aN, u, aO, aP, aQ, aR, aS, c, A, h, ag int32
	var i, aT, aU, aV, aW, aX, aY, aZ, g, a0, a1, J, a2, ah, a3, a4 int32
	var O, a5, j, a6, a7, ai, aj, P, k, l, a8, K, Q, R, a9, ak int32
	var ba, bb, al, bc, am, S, an, e, bd, ao, be, bf, bg, bh, bi, T int32
	var bj, bk, d, ap, bl, bm, bn, bo, bp, bq, br, v, bs, U, bt, bu int32
	var aq, ar, V, bv, as, bw, bx, at, by, bz, w, bA, bB, au, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, av, bL, bM, aw, bN, B, C, bO, bP int32
	var bQ, bR, bS, bT, W, bU, bV, bW, bX, bY, bZ, b0, b1, ax, ay, b2 int32
	var az, b3, b4, aA, b5, b6, aB, aC, b7, X, Y, Z, b8, b9, L, ca int32
	var cb, cc, x, D, E, F, cd, ce, cf, aD, aE, aF, aG, cg, ch, aa int32
	var ci, cj, ck, n, o, p, q, r, cl, cm, cn, co, cp, cq, y, cr int32
	var cs, ct int32
	var cu, f, cv, s, cw, cx, ab, ac, cy, ad, ae, aH, cz, G, z, N float64
	var af, H, aI, t float64
	I = 0
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	c = l0
	A = l1
	h = I
	ag = I
	f = float64(0)
	i = I
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	g = I
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	J = ag
j:
	a2 = m.G1
	ah = 0
	if base.B2i32(a2 == ah)|base.B2i32(g == ah) != 0 {
		goto k
	}
	O = J
l:
	a5 = m.G1
	if a5 != 0 {
		goto m
	}
	j = base.B2i32(O == 0)
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	P = h
	k = j
	l = i
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	R = P
r:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	al = R
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	e = al
x:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	N = f
z:
	bY = m.G1
	bZ = m.G1
	if bZ != 0 {
		goto A
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = base.B2i32(4 < uint32(b0-b1))
B:
	if ax != 0 {
		goto C
	}
	ay = 1
D:
	if ay != 0 {
		goto E
	}
F:
	b4 = m.G1
	if b4 == 0 {
		goto G
	}
	X = e
	Y = k
	af = N
	Z = l
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	L = c
J:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	cc = m.G1
	if cc == 0 {
		goto M
	}
	x = L
	D = X
	E = Y
	H = af
	F = Z
d:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	cf = m.G1
	if cf == 0 {
		goto P
	}
	aD = x
	aE = D
	aF = E
	aI = H
	aG = F
Q:
	cg = m.G1
	if cg == 0 {
		goto R
	}
	aa = aD
S:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
U:
	ck = m.G1
	if ck == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cu = *(*float64)(unsafe.Add(a, uint32(u)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aO
	A = aS
	h = aP
	ag = aQ
	f = cu
	i = aR
	goto f
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = r
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = q
	*(*float64)(unsafe.Add(a, uint32(y)+20)) = t
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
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
	g = aZ
	goto h
i:
	a1 = *(*int32)(unsafe.Add(a, _consts[14]))
	J = a1
	goto j
k:
	m.StepsLeft = b - 1
	a3 = Fn7537(m, A, J)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		n = c
		o = h
		p = J
		t = f
		q = i
		r = 0
		goto a
	}
	O = a3
	goto l
m:
	j = O
	goto n
o:
	if j != 0 {
		X = h
		Y = j
		af = f
		Z = i
		goto H
	}
	if c == 0 {
		x = c
		D = h
		E = j
		H = f
		F = i
		goto d
	}
	if c&3 != 0 {
		x = c
		D = h
		E = j
		H = f
		F = i
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 != 12 {
		x = c
		D = h
		E = j
		H = f
		F = i
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = ai & -2
	P = aj
	k = aj
	l = ai
	goto p
q:
	K = P
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 19316564 {
		al = K
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if Q != 0 {
		K = Q
		goto W
	}
	R = Q
	goto r
s:
	m.StepsLeft = b - 1
	Fn5019(m, k, 19316564)
	a = m.M
	b = m.StepsLeft
	ak = 1
	ba = m.G1
	if ba == ak {
		n = c
		o = R
		p = k
		t = f
		q = l
		r = ak
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	am = c + 20
	if l&1 == 0 {
		goto X
	}
	an = am
Y:
	e = an
	goto x
X:
	S = *(*int32)(unsafe.Add(a, uint32(am)))
	if S == 0 {
		aD = c
		aE = S
		aF = k
		aI = f
		aG = l
		goto Q
	}
	an = S
	goto Y
y:
	ao = 0
	be = m.G1
	if be == 2 {
		goto Z
	}
	d = A
	ap = ao
	s = float64(0)
aa:
	bl = m.G1
	if bl == 2 {
		goto ab
	}
	v = ao
ac:
	bs = m.G1
	if bs != 0 {
		goto ad
	}
	U = base.B2i32(d == 0)
ae:
	bt = m.G1
	if bt == 0 {
		goto af
	}
	V = U
ag:
	bv = m.G1
	as = 0
	if base.B2i32(bv == as)|base.B2i32(v == as) != 0 {
		goto ah
	}
ai:
	bx = m.G1
	if bx == 0 {
		goto aj
	}
	at = V
ak:
	by = m.G1
	if by == 0 {
		goto al
	}
	w = at
am:
	bA = m.G1
	if bA == 0 {
		goto an
	}
ao:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(v == 1) != 0 {
		goto ap
	}
	ab = s
aq:
	bD = m.G1
	if bD == 0 {
		goto ar
	}
	ac = ab
as:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(v == 2) != 0 {
		goto at
	}
	ad = ac
au:
	bG = m.G1
	if bG == 0 {
		goto av
	}
	ae = ad
aw:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(v == 3) != 0 {
		goto ax
	}
ay:
	bJ = m.G1
	if bJ == 0 {
		goto az
	}
	aH = ae
aA:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(v == 4) != 0 {
		goto aB
	}
	aw = d
aC:
	bN = m.G1
	if bN == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G1
	if bX == 1 {
		n = c
		o = e
		p = k
		t = f
		q = l
		r = 2
		goto a
	}
	N = z
	goto z
Z:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	cv = *(*float64)(unsafe.Add(a, uint32(T)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d = bj
	ap = bk
	s = cv
	goto aa
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = C
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = B
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = G
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	z = float64(0)
	goto b
ab:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	v = br
	goto ac
ad:
	U = ap
	goto ae
af:
	if U == 0 {
		goto aE
	}
aF:
	aq = 0
	ar = base.B2i32(d&1 == aq)
	if ar == aq {
		goto aG
	}
	V = ar
	goto ag
aE:
	bu = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		at = bu
		goto ak
	}
	goto aF
aG:
	z = base.F64_convert_i32_s(d >> 1)
	goto b
ah:
	m.StepsLeft = b - 1
	Fn5041(m, d, 16799056)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		B = V
		G = s
		C = 0
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	w = bz&31 - 4
	goto am
an:
	switch w {
	case 0:
		goto aH
	case 1:
		ae = s
		goto aw
	default:
		aH = s
		goto aA
	case 6:
	case 11:
		ac = s
		goto as
	}
	goto ao
aH:
	cw = *(*float64)(unsafe.Add(a, uint32(d+12)))
	z = cw
	goto b
ap:
	m.StepsLeft = b - 1
	cx = Fn4176(m, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	bC = m.G1
	if bC == au {
		B = w
		G = s
		C = au
		goto c
	}
	ab = cx
	goto aq
ar:
	z = ab
	goto b
at:
	m.StepsLeft = b - 1
	cy = Fn7584(m, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		B = w
		G = ac
		C = 2
		goto c
	}
	ad = cy
	goto au
av:
	z = ad
	goto b
ax:
	m.StepsLeft = b - 1
	Fn5041(m, d, 16799056)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		B = w
		G = ae
		C = 3
		goto c
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	av = 4
	m.StepsLeft = b - 1
	bL = Fn7561(m, d, av, 16799056, 3505)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		B = w
		G = aH
		C = av
		goto c
	}
	aw = bL
	goto aC
aD:
	cz = *(*float64)(unsafe.Add(a, uint32(aw+12)))
	z = cz
	goto b
A:
	ax = A
	goto B
C:
	ay = bY
	goto D
E:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 3) != 0 {
		goto aI
	}
aJ:
	goto F
aI:
	az = 1
	m.StepsLeft = b - 1
	Fn1905(m, e, 0, 5, az)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == az {
		n = c
		o = e
		p = k
		t = N
		q = l
		r = 3
		goto a
	}
	goto aJ
G:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA + 1
	b5 = 202
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = base.I32_reinterpret_f32(base.F32_demote_f64(N))
	aC = 16711935
	*(*int32)(unsafe.Add(a, uint32(b6))) = base.I32_rotr(aB, int32(24))&aC | base.I32_rotr(aB&aC, int32(8))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b7 + 4
	m.StepsLeft = b
	return c
I:
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	L = b9
	goto J
K:
	m.StepsLeft = b - 1
	Fn4979(m, L, 16909264, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		n = L
		o = X
		p = Y
		t = af
		q = Z
		r = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn5020(m, x, 16829034)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = x
		o = D
		p = E
		t = H
		q = F
		r = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = ch
	goto S
T:
	m.StepsLeft = b - 1
	Fn4979(m, aa, 16798008, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		n = aa
		o = aE
		p = aF
		t = aI
		q = aG
		r = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2079(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, am, an, ao, ap, aq, D, ar, as, at, R, E, F, au, av, aw int32
	var ax, ay, az, aA, c, aB, aC, k, aD, S, aE, aF, j, aG, aH, d int32
	var aI, aJ, aK, aL, aM, aN, G, aO, aP, aQ, H, I, x, aR, aS, aT int32
	var aU, aV, aW, aX, J, aY, T, aZ, a0, y, a1, U, a2, a3, V, W int32
	var a4, a5, a6, a7, a8, a9, K, ba, bb, bc, X, Y, bd, l, be, bf int32
	var Z, bg, bh, bi, bj, bk, aa, bl, bm, e, z, bn, bo, bp, bq, br int32
	var bs, bt, A, bu, ab, bv, ac, ad, bw, n, ae, B, af, bx, ag, by int32
	var bz, bA, ah, bB, bC, bD, bE, L, bF, bG, bH, N, O, bI, bJ, bK int32
	var bL, bM, bN, ai, bO, bP, bQ, bR, bS, bT, o, bU, bV, bW, p, bX int32
	var aj, bY, bZ, b0, q, b1, b2, b3, r, b4, ak, b5, b6, b7, s, b8 int32
	var b9, ca, t, cb, cc, cd, ce, u, cf, al, cg, ch, v, ci, cj, ck int32
	var cl, C, cm, cn, co, P, cp, cq, f, g, h, i, cr, cs, ct, cu int32
	var cv, cw, Q, cx, cy, cz int32
	w = 0
	am = m.G1
	if am == 2 {
		goto h
	}
	R = w
	E = w
	F = w
i:
	au = m.G1
	if au == 2 {
		goto j
	}
	c = w
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	k = R
m:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(c == S) != 0 {
		goto n
	}
	j = E
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	d = F
q:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(c == 1) != 0 {
		goto r
	}
	l = k
s:
	be = m.G1
	if be == 0 {
		goto t
	}
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(c == 2) != 0 {
		goto v
	}
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	o = l
y:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(c == 3) != 0 {
		goto z
	}
	p = j
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(c == 4) != 0 {
		goto B
	}
C:
	bZ = m.G1
	if bZ == 0 {
		goto D
	}
	q = o
E:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(c == 5) != 0 {
		goto F
	}
	r = p
G:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(c == 6) != 0 {
		goto H
	}
I:
	b6 = m.G1
	if b6 == 0 {
		goto J
	}
	s = q
K:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(c == 7) != 0 {
		goto L
	}
	t = r
M:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(c == 8) != 0 {
		goto N
	}
O:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	u = s
Q:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(c == 9) != 0 {
		goto R
	}
	v = t
S:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(c == 10) != 0 {
		goto T
	}
U:
	ck = m.G1
	if ck == 0 {
		goto V
	}
	C = u
W:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(c == 11) != 0 {
		goto X
	}
	P = v
Y:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(c == 12) != 0 {
		goto Z
	}
d:
	m.StepsLeft = b
	return
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	as = *(*int32)(unsafe.Add(a, uint32(D)+8))
	at = *(*int32)(unsafe.Add(a, uint32(D)+4))
	R = ar
	E = at
	F = as
	goto i
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = i
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	m.StepsLeft = b
	return
j:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	c = aA
	goto k
l:
	aC = *(*int32)(unsafe.Add(a, _consts[15]))
	k = aC
	goto m
n:
	m.StepsLeft = b - 1
	aE = Fn9884(m, 16833103, 6)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		f = k
		g = E
		h = F
		i = 0
		goto a
	}
	j = aE
	goto o
p:
	aH = *(*int32)(unsafe.Add(a, _consts[16]))
	d = aH
	goto q
r:
	aJ = m.G1
	if aJ == 2 {
		goto aa
	}
	H = k
	I = j
	x = d
ab:
	aR = m.G1
	if aR == 2 {
		goto ac
	}
	J = 0
ad:
	aY = m.G1
	T = 0
	if base.B2i32(aY == T)|base.B2i32(J == T) != 0 {
		goto ae
	}
	y = x
af:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(J == 1) != 0 {
		goto ag
	}
ah:
	a3 = m.G1
	if a3 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = 1
	bd = m.G1
	if bd == Y {
		f = k
		g = j
		h = d
		i = Y
		goto a
	}
	l = X
	goto s
aa:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = aO
	I = aP
	x = aQ
	goto ab
f:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = V
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	X = 0
	goto e
ac:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	J = aX
	goto ad
ae:
	m.StepsLeft = b - 1
	aZ = Fn4334(m, H, I, x)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		V = x
		W = 0
		goto f
	}
	y = aZ
	goto af
ag:
	m.StepsLeft = b - 1
	Fn11009(m, y)
	a = m.M
	b = m.StepsLeft
	U = 1
	a2 = m.G1
	if a2 == U {
		V = y
		W = U
		goto f
	}
	goto ah
ai:
	X = y
	goto e
t:
	*(*int32)(unsafe.Add(a, _consts[17])) = l
	goto u
v:
	Z = 0
	bg = m.G1
	if bg == 2 {
		goto aj
	}
	e = l
	z = 1287
ak:
	bn = m.G1
	if bn == 2 {
		goto al
	}
	A = Z
am:
	bu = m.G1
	if bu != 0 {
		goto an
	}
	ab = base.B2i32(e == 0)
ao:
	bv = m.G1
	if bv == 0 {
		goto ap
	}
aq:
	bx = m.G1
	ag = 0
	if base.B2i32(bx == ag)|base.B2i32(A == ag) != 0 {
		goto ar
	}
as:
	bz = m.G1
	if bz == 0 {
		goto g
	}
b:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(A == 1) != 0 {
		goto at
	}
au:
	bC = m.G1
	if bC == 0 {
		goto av
	}
aw:
	bD = m.G1
	if bD == 0 {
		goto ax
	}
	L = e
ay:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(A == 2) != 0 {
		goto az
	}
aA:
	bH = m.G1
	if bH == 0 {
		goto aB
	}
g:
	bR = m.G1
	if bR == 1 {
		f = l
		g = j
		h = d
		i = 2
		goto a
	}
	goto w
aj:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e = bl
	z = bm
	goto ak
c:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = O
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = z
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 8
	goto g
al:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	A = bt
	goto am
an:
	ab = Z
	goto ao
ap:
	if ab != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac&31 != 2 {
		goto b
	}
	ad = 8194
	if ac&ad == ad {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e+68))) = z
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	n = bw
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = n | 131072
	if n != ae {
		goto aD
	}
aE:
	goto aq
aD:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == B {
		goto aF
	}
	af = B
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if B != n {
		n = B
		goto aC
	}
	goto aE
aF:
	af = ae
	goto aG
ar:
	m.StepsLeft = b - 1
	Fn4303(m, e, 4952, z)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		N = e
		O = 0
		goto c
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn4982(m, e, 2)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bB = m.G1
	if bB == ah {
		N = e
		O = ah
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bE = *(*int32)(unsafe.Add(a, _consts[18]))
	L = bE
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4979(m, L, 16804043, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		N = L
		O = 2
		goto c
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bT = *(*int32)(unsafe.Add(a, _consts[17]))
	o = bT
	goto y
z:
	m.StepsLeft = b - 1
	bV = Fn9884(m, 16866200, 10)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		f = o
		g = j
		h = d
		i = 3
		goto a
	}
	p = bV
	goto A
B:
	aj = 4
	m.StepsLeft = b - 1
	Fn4381(m, o, p, 1288, aj)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		f = o
		g = p
		h = d
		i = aj
		goto a
	}
	goto C
D:
	b0 = *(*int32)(unsafe.Add(a, _consts[17]))
	q = b0
	goto E
F:
	m.StepsLeft = b - 1
	b2 = Fn9884(m, 16834171, 4)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		f = q
		g = p
		h = d
		i = 5
		goto a
	}
	r = b2
	goto G
H:
	ak = 1
	m.StepsLeft = b - 1
	Fn4381(m, q, r, 1289, ak)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == ak {
		f = q
		g = r
		h = d
		i = 6
		goto a
	}
	goto I
J:
	b7 = *(*int32)(unsafe.Add(a, _consts[17]))
	s = b7
	goto K
L:
	m.StepsLeft = b - 1
	b9 = Fn9884(m, 16857919, 6)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		f = s
		g = r
		h = d
		i = 7
		goto a
	}
	t = b9
	goto M
N:
	m.StepsLeft = b - 1
	Fn4381(m, s, t, 1290, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		f = s
		g = t
		h = d
		i = 8
		goto a
	}
	goto O
P:
	ce = *(*int32)(unsafe.Add(a, _consts[17]))
	u = ce
	goto Q
R:
	al = 9
	m.StepsLeft = b - 1
	cg = Fn9884(m, 16862046, al)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = u
		g = t
		h = d
		i = al
		goto a
	}
	v = cg
	goto S
T:
	m.StepsLeft = b - 1
	Fn4381(m, u, v, 1291, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		f = u
		g = v
		h = d
		i = 10
		goto a
	}
	goto U
V:
	cl = *(*int32)(unsafe.Add(a, _consts[17]))
	C = cl
	goto W
X:
	m.StepsLeft = b - 1
	cn = Fn9884(m, 16788700, 9)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		f = C
		g = v
		h = d
		i = 11
		goto a
	}
	P = cn
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4381(m, C, P, 1292, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		f = C
		g = P
		h = d
		i = 12
		goto a
	}
	goto d
	goto d
}
func Fn2104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aV, aW, aX, aY, aZ, q, a0, a1, a2, a3, a4, a5, c, d, e int32
	var u, ah, v, a6, a7, a8, a9, ba, bb, bc, g, bd, r, be, bf, ai int32
	var aj, O, w, h, bg, D, P, Q, bh, ak, bi, bj, al, bk, am, bl int32
	var E, bm, f, s, bn, bo, an, bp, bq, br, bs, bt, R, bu, bv, bw int32
	var F, S, T, bx, by, bz, bA, bB, bC, bD, U, bE, ao, bF, bG, V int32
	var bH, ap, bI, bJ, aq, ar, bK, bL, bM, bN, bO, bP, W, bQ, bR, bS int32
	var as, bT, bU, bV, G, at, au, av, aw, H, bW, bX, ax, X, ay, bY int32
	var bZ, az, Y, b0, aA, b1, b2, b3, b4, b5, b6, b7, aB, b8, b9, ca int32
	var cb, cc, cd, ce, aC, cf, cg, I, ch, aD, aE, ci, cj, aF, ck, cl int32
	var cm, cn, co, cp, aG, cq, cr, cs, ct, cu, aH, cv, aI, i, aJ, cw int32
	var J, cx, cy, cz, cA, aK, aL, aM, K, cB, Z, aN, x, y, z, A int32
	var B, cC, cD, cE, aa, ab, ac, ad, ae, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, L, cN, cO, cP, cQ, cR, cS, cT, af, cU, aO, cV, cW, N, cX int32
	var cY, aP, cZ, aQ, c0, aR, aS, c1, c2, c3, c4, c5, aT, c6, c7, c8 int32
	var c9, da, aU, db, ag, dc, dd, de, j, k, l, n, o, p, df, dg int32
	var dh, di, dj, dk, t, dl, dm, dn int32
	C = 0
	aV = m.G1
	if aV == 2 {
		goto h
	}
	c = l0
	d = l1
	e = l2
	u = C
	ah = C
	v = C
i:
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	g = C
k:
	bd = m.G1
	if bd != 0 {
		goto l
	}
	r = base.B2i32(e == 0)
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	O = u
	w = r
	h = v
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	Q = O
q:
	bh = m.G1
	ak = 0
	if base.B2i32(bh == ak)|base.B2i32(g == ak) != 0 {
		goto r
	}
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	al = Q
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	f = al
	s = w
w:
	bn = m.G1
	if bn == 0 {
		goto x
	}
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
C:
	bV = m.G1
	if bV == 0 {
		goto D
	}
	au = c
	av = d
E:
	aw = au
	H = av
F:
	bW = m.G1
	if bW == 0 {
		goto G
	}
	Y = aw
H:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	aI = Y
J:
	i = aI
	aJ = H
K:
	cw = m.G1
	if cw == 0 {
		goto L
	}
	J = aJ
M:
	cx = m.G1
	if cx == 0 {
		goto N
	}
O:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
b:
	cA = m.G1
	if cA != 0 {
		goto Q
	}
	if i != 2 {
		goto R
	}
	aK = 0
S:
	aL = aK
T:
	aM = J
	K = aL
U:
	cB = m.G1
	if cB == 0 {
		goto V
	}
	x = K
	y = aM
	z = f
	A = s
	B = h
c:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
X:
	cE = m.G1
	if cE == 0 {
		goto Y
	}
	aa = x
	ab = y
	ac = z
	ad = A
	ae = B
Z:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	ag = aa
ab:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
ad:
	de = m.G1
	if de == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = a0
	d = a5
	e = a1
	u = a2
	ah = a3
	v = a4
	goto i
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = p
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 24
	m.StepsLeft = b
	return 0
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	g = bc
	goto k
l:
	r = ah
	goto m
n:
	if r != 0 {
		x = c
		y = d
		z = u
		A = r
		B = v
		goto c
	}
	if e&3 != 0 {
		x = c
		y = d
		z = u
		A = r
		B = v
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf&31 != 12 {
		x = c
		y = d
		z = u
		A = r
		B = v
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = ai & -2
	O = aj
	w = aj
	h = ai
	goto o
p:
	D = O
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 19316884 {
		al = D
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if P != 0 {
		D = P
		goto af
	}
	Q = P
	goto q
r:
	m.StepsLeft = b - 1
	Fn5019(m, w, 19316884)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = c
		k = d
		l = Q
		n = w
		o = h
		p = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = e + 20
	if h&1 == 0 {
		goto ag
	}
	E = am
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if bm == 0 {
		aa = c
		ab = d
		ac = E
		ad = w
		ae = h
		goto Z
	}
	f = E
	s = base.B2i32(c < 0)
	goto w
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	E = bl
	goto ah
x:
	if s != 0 {
		goto ai
	}
	switch c {
	case 0:
		aw = c
		H = d
		goto F
	case 1:
		goto C
	default:
	}
ai:
	goto y
z:
	an = 0
	bp = m.G1
	if bp == 2 {
		goto aj
	}
	F = c
	S = an
	T = 1
ak:
	bx = m.G1
	if bx == 2 {
		goto al
	}
	U = an
am:
	bE = m.G1
	ao = 0
	if base.B2i32(bE == ao)|base.B2i32(U == ao) != 0 {
		goto an
	}
	V = F
ao:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(U == 1) != 0 {
		goto ap
	}
aq:
	bJ = m.G1
	if bJ == 0 {
		goto ar
	}
as:
	as = 1
	bT = m.G1
	if bT == as {
		j = c
		k = d
		l = f
		n = s
		o = h
		p = as
		goto a
	}
	goto A
aj:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 12
	bt = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	bv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(R)+8))
	F = bu
	S = bv
	T = bw
	goto ak
d:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ar
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aq
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = T
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	goto as
al:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	U = bD
	goto am
an:
	m.StepsLeft = b - 1
	bF = Fn10738(m, F, S, T)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aq = F
		ar = 0
		goto d
	}
	V = bF
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5150(m, V)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bI = m.G1
	if bI == ap {
		aq = V
		ar = ap
		goto d
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	at = base.B2i32(G != 2)
	if G != 2 {
		i = G
		aJ = at
		goto K
	}
	au = G
	av = at
	goto E
G:
	bX = m.G0
	ax = 16
	X = bX - ax
	m.G0 = X
	m.StepsLeft = b - 1
	ay = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ay
	bY = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bZ = Fn10719(m, bY)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + ax
	az = base.B2i32(bZ != 0)
	if az != 0 {
		Y = az
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 2
	aM = H
	K = 0
	goto U
I:
	aA = 0
	b1 = m.G1
	if b1 == 2 {
		goto at
	}
	aB = aA
au:
	b8 = m.G1
	if b8 == 2 {
		goto av
	}
	aC = aA
aw:
	cf = m.G1
	if cf == 0 {
		goto ax
	}
	I = aB
ay:
	ch = m.G1
	aD = 0
	if base.B2i32(ch == aD)|base.B2i32(aC == aD) != 0 {
		goto az
	}
	aF = I
aA:
	ck = m.G1
	if ck == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cv = m.G1
	if cv == 1 {
		j = Y
		k = H
		l = f
		n = s
		o = h
		p = 2
		goto a
	}
	aI = aH
	goto J
at:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aB = b7
	goto au
aC:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aE
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aG
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = I
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aG
	aH = 0
	goto e
av:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aC = ce
	goto aw
ax:
	cg = *(*int32)(unsafe.Add(a, _consts[19]))
	I = cg
	goto ay
az:
	aE = 0
	m.StepsLeft = b - 1
	ci = Fn7992(m, I, aE)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aC
	}
	aF = ci
	goto aA
aB:
	aH = aF
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	J = base.B2i32(i == 0)
	goto M
N:
	if J != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn5546(m, e, i)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		j = i
		k = J
		l = f
		n = s
		o = h
		p = 3
		goto a
	}
	goto b
Q:
	aL = i
	goto T
R:
	aK = 1328
	goto S
V:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(Z)+236)) = K
	*(*int32)(unsafe.Add(a, uint32(Z)+240)) = f
	if K != 0 {
		goto aD
	}
	aN = 0
aE:
	*(*uint8)(unsafe.Add(a, uint32(Z)+90)) = uint8(aN)
	m.StepsLeft = b
	return e
aD:
	aN = 64
	goto aE
W:
	m.StepsLeft = b - 1
	Fn5020(m, e, 16874817)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		j = x
		k = y
		l = z
		n = A
		o = B
		p = 4
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cG = m.G1
	if cG == 2 {
		goto aF
	}
	L = 16840189
aG:
	cN = m.G1
	if cN == 2 {
		goto aH
	}
	af = 0
aI:
	cU = m.G1
	aO = 0
	if base.B2i32(cU == aO)|base.B2i32(af == aO) != 0 {
		goto aJ
	}
	N = L
aK:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(af == 1) != 0 {
		goto aL
	}
	aQ = N
aM:
	c0 = m.G1
	if c0 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	db = m.G1
	if db == 1 {
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		p = 5
		goto a
	}
	ag = aU
	goto ab
aF:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	L = cM
	goto aG
g:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aS
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aT
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aR
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aT
	aU = 0
	goto f
aH:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	af = cT
	goto aI
aJ:
	m.StepsLeft = b - 1
	cV = Fn9438(m, L)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aR = L
		aS = 0
		goto g
	}
	N = cV
	goto aK
aL:
	m.StepsLeft = b - 1
	cY = Fn10504(m, N)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cZ = m.G1
	if cZ == aP {
		aR = N
		aS = aP
		goto g
	}
	aQ = cY
	goto aM
aN:
	aU = aQ
	goto f
ac:
	m.StepsLeft = b - 1
	Fn4979(m, ag, 16874705, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		j = ag
		k = ab
		l = ac
		n = ad
		o = ae
		p = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, az, aA, aB, aC, aD, c, aE, aF, aG, aH, aI, aJ, aK, e, q int32
	var aa, ab, ac, ad, ae, aL, aM, aN, aO, aP, aQ, aR, l, aS, aT, af int32
	var ag, ah, ai, r, P, Q, f, n, aU, aj, aV, aW, s, t, u, aX int32
	var ak, aY, aZ, v, a0, a1, w, R, a2, al, a3, a4, x, y, a5, a6 int32
	var am, a7, S, a8, an, ao, a9, ba, ap, T, aq, bb, bc, o, z, A int32
	var B, bd, be, bf, ar, bg, as, bh, bi, U, V, bj, bk, bl, at, C int32
	var bm, au, av, bn, aw, j, bo, D, E, F, G, H, bp, bq, br, bs int32
	var bt, bu, d, bv, bw, bx int32
	var I, by, bz, bA, bB, W, ax, X, Y, bC, J, ay, p, K, g, h int64
	var k, bD, Z, L, N, O int64
	i = 0
	I = 0
	az = m.G1
	if az == 2 {
		goto c
	}
	e = l0
	q = l1
	aa = i
	ab = i
	ac = i
	ad = i
	W = I
	ae = i
	ax = I
	X = I
	Y = I
d:
	aL = m.G1
	if aL == 2 {
		goto e
	}
	l = i
f:
	aS = m.G1
	if aS == 0 {
		goto g
	}
	r = aa
	P = ab
	Q = ac
	f = ad
	n = ae
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	s = r
	t = P
	u = Q
	J = ax
j:
	aX = m.G1
	ak = 0
	if base.B2i32(aX == ak)|base.B2i32(l == ak) != 0 {
		goto k
	}
	v = s
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	w = v
	R = t
	g = W
	h = X
	k = Y
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	x = w
	y = R
p:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	S = x
r:
	a8 = m.G1
	if a8 == 0 {
		C = S
		goto s
	}
	an = S
	ao = y
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	o = an
	z = ao
	A = u
	B = n
v:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	ar = z
x:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	U = ar
	V = A
	Z = g
z:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
	at = o
B:
	C = at
s:
	bm = m.G1
	if C != 0 {
		goto C
	}
	au = 1
D:
	if au == 0 {
		j = C
		goto a
	}
	av = C
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	aw = av
G:
	j = aw
a:
	bo = m.G1
	if bo == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 60
	aD = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	by = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int64)(unsafe.Add(a, uint32(c)+36))
	bA = *(*int64)(unsafe.Add(a, uint32(c)+44))
	bB = *(*int64)(unsafe.Add(a, uint32(c)+52))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aE
	q = aK
	aa = aF
	ab = aG
	ac = aH
	ad = aI
	W = by
	ae = aJ
	ax = bz
	X = bA
	Y = bB
	goto d
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = H
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = O
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 60
	m.StepsLeft = b
	return 0
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	l = aR
	goto f
g:
	aT = m.G0
	af = aT - 16
	m.G0 = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = 0
	r = ai
	P = ah
	Q = base.B2i32(ah == ai)
	f = af
	n = ag
	goto h
i:
	if Q != 0 {
		j = r
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	aV = base.B2i32(252 < uint32((aj-4)&255))
	if 252 < uint32((aj-4)&255) {
		j = r
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(e)+168))
	aW = *(*int32)(unsafe.Add(a, uint32(P)+24))
	s = f + 8
	t = aW
	u = aV
	J = bC
	goto j
k:
	m.StepsLeft = b - 1
	aY = m.T0[t].(func(*base.Module, int32, int32) int32)(m, n, s)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		D = s
		E = t
		F = u
		L = W
		G = n
		N = X
		O = Y
		H = 0
		goto b
	}
	v = aY
	goto l
m:
	ay = base.I64_extend32_s(J)
	p = ay * base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(f))) = p
	if v != 0 {
		j = v
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	a1 = base.B2i32(K == p)
	if K == p {
		j = 0
		goto a
	}
	w = base.B2i32(K <= p)
	R = a1
	g = p
	h = ay
	k = K
	goto n
o:
	if w != 0 {
		an = w
		ao = R
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	x = al
	y = a4
	goto p
q:
	m.StepsLeft = b - 1
	a6 = m.T0[y].(func(*base.Module, int32, int64) int32)(m, x, g)
	a = m.M
	b = m.StepsLeft
	am = 1
	a7 = m.G1
	if a7 == am {
		D = x
		E = y
		F = u
		L = g
		G = n
		N = h
		O = k
		H = am
		goto b
	}
	S = a6
	goto r
u:
	ba = base.B2i32(g < h+k)
	if g < h+k {
		av = ba
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+224))
	T = base.I32_wrap_i64(J)
	if T != 0 {
		goto I
	}
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+40))
	o = ap
	z = aq
	A = bc
	B = T
	goto v
I:
	base.MemoryFill(m, ap, int32(0), T)
	goto J
w:
	m.StepsLeft = b - 1
	be = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, z, 5, f)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		D = o
		E = z
		F = A
		L = g
		G = B
		N = h
		O = k
		H = 2
		goto b
	}
	ar = be
	goto x
y:
	bD = *(*int64)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(e)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(as)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	U = as
	V = bi
	Z = bD - h
	goto z
A:
	m.StepsLeft = b - 1
	bk = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, U, o, B, Z)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		D = o
		E = U
		F = V
		L = Z
		G = B
		N = h
		O = k
		H = 3
		goto b
	}
	at = bk
	goto B
C:
	au = bm
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	aw = 0
	goto G
H:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
}
func Fn2352(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ae, af, ag, ah, ai, e, aj, ak, al, am, an, f, d, j, g int32
	var L, ao, ap, aq, ar, as, at, au, k, av, N, O, z, l, aw, n int32
	var ax, P, A, ay, Q, az, aA, aB, p, aC, B, aD, aE, R, aF, o int32
	var q, aG, r, aH, aI, aJ, S, T, C, D, c, aK, U, aL, E, V int32
	var aM, W, F, G, aN, aO, h, aP, aQ, H, aR, aS, aT, I, aU, X int32
	var aV, Y, aW, aX, aY, Z, aa, aZ, a0, ab, a1, a2, a3, a4, a5, a6 int32
	var s, t, u, v, w, a7, a8, a9, ba, bb, bc, i, bd, be, bf int32
	var bg, x, J, y, ac, ad int64
	K = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	f = l0
	d = l1
	x = l2
	j = l3
	g = l4
	L = K
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	k = K
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	y = x
	z = g
	l = L
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	n = z
k:
	ax = m.G1
	if n != 0 {
		goto l
	}
	P = 1
m:
	A = 0
	ay = m.G1
	if base.B2i32(ay == A)|base.B2i32(k == A) != 0 {
		goto n
	}
	Q = A
o:
	if Q != 0 {
		goto p
	}
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	p = f
s:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	R = p
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	o = R
	q = n
w:
	aG = m.G1
	if aG != 0 {
		goto x
	}
	r = base.I32_wrap_i64(y)
y:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	C = o
	D = d
	c = q
C:
	aK = m.G1
	if aK == 0 {
		goto D
	}
	E = C
	V = D
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
	F = E
	G = V
G:
	aN = m.G1
	if aN == 0 {
		goto H
	}
	h = F
I:
	aP = m.G1
	if aP == 0 {
		goto J
	}
	H = G
K:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	I = h
M:
	aU = m.G1
	if aU != 0 {
		goto N
	}
	ac = base.I64_extend_i32_s(I)
O:
	X = I
	ad = ac
P:
	aV = m.G1
	if aV == 0 {
		goto Q
	}
	Z = X
R:
	aa = Z
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
U:
	a0 = m.G1
	if a0 == 0 {
		goto V
	}
c:
	a4 = m.G1
	if a4 == 0 {
		goto W
	}
a:
	m.StepsLeft = b
	return
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 28
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aj
	d = an
	x = bg
	j = ak
	g = al
	L = am
	goto e
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = v
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 28
	m.StepsLeft = b
	return
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
	goto g
h:
	switch g - 1 {
	case 0, 15:
		J = x
		O = g
		goto X
	default:
	}
	if g == 4 {
		goto Y
	}
	N = g
Z:
	J = x & -2
	O = N
X:
	y = J
	z = O
	l = base.B2i32(uint64(J) < 2147483648)
	goto i
Y:
	N = 2
	goto Z
j:
	if l != 0 {
		o = f
		q = z
		goto w
	}
	n = base.B2i32(4294967293 < uint32(j-1))
	goto k
l:
	P = ax
	goto m
n:
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		s = f
		t = d
		u = n
		v = l
		w = 0
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 18
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aB
	goto s
t:
	B = 1
	m.StepsLeft = b - 1
	aD = Fn2258(m, p, 16863745, -1, B, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == B {
		s = p
		t = d
		u = n
		v = l
		w = B
		goto b
	}
	R = aD
	goto u
v:
	m.StepsLeft = b
	return
x:
	r = l
	goto y
z:
	m.StepsLeft = b - 1
	Fn2343(m, o, d, r, q, j)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		s = o
		t = d
		u = q
		v = r
		w = 2
		goto b
	}
	goto A
B:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S)+16)))
	C = T
	D = base.B2i32(T&25090 != 2)
	c = S
	goto C
D:
	if D != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	aL = base.B2i32(U != 1)
	if U != 1 {
		goto a
	}
	E = base.B2i32(C&4096 == 0)
	V = aL
	goto E
F:
	if E != 0 {
		goto U
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	F = W
	G = base.B2i32(W != 1373)
	goto G
H:
	if G != 0 {
		aa = F
		goto S
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = aO
	goto I
J:
	if h == 0 {
		X = h
		ad = 0
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[20]))
	H = aQ
	goto K
L:
	m.StepsLeft = b - 1
	aS = m.T0[H].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		s = h
		t = H
		u = c
		v = r
		w = 3
		goto b
	}
	I = aS
	goto M
N:
	ac = y
	goto O
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(uint64(base.I64_extend_i32_s(Y+1)) <= uint64(ad)) {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
		Z = aY
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+Y))) = uint8(aX)
	goto c
T:
	if aa == 1374 {
		goto c
	}
	goto a
V:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a1 <= ab {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+ab))) = uint8(a3)
	goto c
W:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	a6 = a5 | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(a6)
	goto a
}
func Fn2602(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aC, aD, aE, aF, aG, d, aH, aI, aJ, aK, aL, aM, aN, aO, e int32
	var aa, ab, ac, C, ad, h, i, aP, aQ, aR, aS, aT, aU, aV, r, aW int32
	var aX, D, ae, af, ag, j, s, c, k, aY, aZ, t, l, a0, ah, a1 int32
	var a2, n, a3, E, a4, ai, aj, ak, o, F, al, am, an, ao, ap, aq int32
	var ar, as, at, a5, a6, u, v, G, w, x, a7, a8, au, a9, H, ba int32
	var I, J, K, L, N, bb, bc, bd, av, be, bf, y, O, P, Q, bg int32
	var bh, bi, z, aw, bj, ax, p, bk, bl, ay, az, A, bm, R, S, T int32
	var U, V, W, bn, bo, bp, bq, br, bs, f, bt, bu, bv int32
	var bw, q, B, X, aA, Y, aB, bx, by, Z int64
	g = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	e = l0
	aa = g
	ab = g
	ac = g
	C = g
	q = 0
	ad = g
	h = g
	i = g
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	r = g
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	j = aa
	s = ab
	c = ac
	k = ad
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	t = s
	l = C
k:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(r == ah) != 0 {
		goto l
	}
	n = j
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	u = n
	v = t
	G = l
	B = q
	w = h
	x = i
o:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
	H = u
q:
	ba = m.G1
	if ba == 0 {
		p = H
		goto r
	}
	I = H
	J = v
	K = G
	X = B
	L = w
	N = x
c:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	y = I
	O = J
	P = K
	Y = X
	Q = L
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(r == 2) != 0 {
		goto u
	}
	z = y
v:
	if z != 522 {
		goto w
	}
	aw = 0
x:
	bj = m.G1
	if bj != 0 {
		goto y
	}
	ax = aw
z:
	p = ax
r:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	az = p
B:
	A = az
a:
	bm = m.G1
	if bm == 0 {
		goto C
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
	bw = *(*int64)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aH
	aa = aO
	ab = aI
	ac = aJ
	C = aK
	q = bw
	ad = aL
	h = aM
	i = aN
	goto e
b:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = W
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = V
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 40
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
	r = aV
	goto g
h:
	aX = m.G0
	D = aX - 16
	m.G0 = D
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+232))
	j = ag
	s = base.B2i32(ag == af)
	c = ae
	k = D
	goto i
j:
	if s != 0 {
		I = j
		J = s
		K = C
		X = q
		L = h
		N = i
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	t = k + 12
	l = aZ
	goto k
l:
	m.StepsLeft = b - 1
	a1 = Fn2603(m, j, l, t)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		R = j
		S = t
		T = l
		Z = q
		U = h
		V = i
		W = 0
		goto b
	}
	n = a1
	goto m
n:
	if n != 0 {
		A = n
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a4 = base.B2i32(E == 0)
	if E == 0 {
		I = n
		J = a4
		K = l
		X = q
		L = h
		N = i
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+232))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+66)))
	o = (ak | ak<<16) & 130560
	F = *(*int32)(unsafe.Add(a, uint32(c)+168))
	al = base.B2i32(F <= o)
	if al == 0 {
		goto D
	}
	ar = F
	as = al
E:
	at = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	u = a6
	v = ar
	G = as
	B = base.I64_extend_i32_u(E-1)*base.I64_extend_i32_u(o|24) + 56
	w = ai
	x = at
	goto o
D:
	am = F - o
	an = 0
	ao = base.B2i32(am == an)
	if ao == an {
		goto F
	}
	aq = ao
G:
	ar = o
	as = aq
	goto E
F:
	ap = o + ai
	base.MemoryFill(m, ap, int32(0), am)
	aq = ap
	goto G
p:
	m.StepsLeft = b - 1
	a8 = m.T0[u].(func(*base.Module, int32, int32, int32, int64) int32)(m, x, w, v, B)
	a = m.M
	b = m.StepsLeft
	au = 1
	a9 = m.G1
	if a9 == au {
		R = u
		S = v
		T = G
		Z = B
		U = w
		V = x
		W = au
		goto b
	}
	H = a8
	goto q
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int64)(unsafe.Add(a, uint32(c)+168))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	av = *(*int32)(unsafe.Add(a, uint32(c)+64))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	y = av
	O = bf
	P = base.I32_wrap_i64(aA)
	Y = aA * base.I64_extend_i32_u(bd-1)
	Q = bc
	goto t
u:
	m.StepsLeft = b - 1
	bh = m.T0[O].(func(*base.Module, int32, int32, int32, int64) int32)(m, y, Q, P, Y)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		R = y
		S = O
		T = P
		Z = Y
		U = Q
		V = N
		W = 2
		goto b
	}
	z = bh
	goto v
w:
	aw = z
	goto x
y:
	ax = z
	goto z
A:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bl != 1 {
		A = p
		goto a
	}
	if p == 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bx = *(*int64)(unsafe.Add(a, uint32(ay)+32))
		*(*int64)(unsafe.Add(a, uint32(c)+120)) = bx
		by = *(*int64)(unsafe.Add(a, uint32(ay)+24))
		*(*int64)(unsafe.Add(a, uint32(c)+112)) = by
		az = 0
		goto B
	}
	aB = -1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = aB
	A = p
	goto a
C:
	m.G0 = k + 16
	m.StepsLeft = b
	return A
}
func Fn2637(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, az, b int32
	var K, H, o, L, N, O, p, aA, aB, aC, aD, aE, aF, aG, k, aH int32
	var aI, P, aJ, aK, aL, l, d, q, r, aM, aN, Q, aO, aP, n, aQ int32
	var R, aR, S, s, t, aS, T, h, i, U, V, aT, aU, W, aV, aW int32
	var aX, aY, j, u, aZ, X, a0, a1, a2, v, a3, Y, Z, w, x, a4 int32
	var a5, aa, I, a6, y, ab, ac, ad, ae, af, ag, ah, a7, a8, z, a9 int32
	var ba, bb, ai, aj, J, A, bc, bd, ak, be, bf, al, am, bg, B, C int32
	var D, E, F, G, bh, bi, bj, bk, bl, bm, g, bn, bo, bp int32
	e = 0
	an = m.G1
	if an == 2 {
		goto b
	}
	b = l0
	K = e
	H = e
	o = e
	L = e
	N = e
	O = e
	p = e
c:
	aA = m.G1
	if aA == 2 {
		goto d
	}
	k = e
e:
	aH = m.G1
	if aH == 0 {
		goto f
	}
	l = K
	d = L
	q = N
	r = O
g:
	aM = m.G1
	if aM|l == 0 {
		goto h
	}
	aN = m.G1
	Q = 0
	if base.B2i32(aN == Q)|base.B2i32(k == Q) != 0 {
		goto i
	}
	n = l
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
l:
	R = n
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	s = R
	t = H
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	T = s
	h = p
q:
	i = T
	U = t
	V = o
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = m.G1
	if aT == 0 {
		goto s
	}
	j = U
	u = V
t:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	v = u
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	w = j
	x = v
z:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
B:
	aa = w
	I = x
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	ac = i
	ad = aa
E:
	ae = ac
	af = ad
	ag = I
	ah = h
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	z = ae
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	J = b
	A = z
J:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
L:
	ak = A
M:
	be = m.G1
	if be == 0 {
		goto N
	}
	al = ak
O:
	am = al
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 32
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+28))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = as
	K = az
	H = at
	o = au
	L = av
	N = aw
	O = ax
	p = ay
	goto c
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = G
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = F
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 32
	m.StepsLeft = c
	return 0
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	k = aG
	goto e
f:
	aI = m.G0
	P = aI - 16
	m.G0 = P
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = base.B2i32(aL == 0)
	d = P
	q = aJ
	r = aK
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	R = l
	goto m
i:
	m.StepsLeft = c - 1
	aO = Fn2640(m, b)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		B = b
		C = l
		D = H
		E = o
		F = p
		G = 0
		goto a
	}
	n = aO
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if n != 0 {
		am = n
		goto P
	}
	goto l
n:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	s = S
	t = base.B2i32(S == 0)
	goto o
p:
	if t != 0 {
		ae = s
		af = t
		ag = o
		ah = p
		goto F
	}
	T = 0
	h = s << 1
	goto q
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	W = aU + i
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	j = aW + aX&(aV<<8|aY)
	u = d + 12
	goto t
u:
	m.StepsLeft = c - 1
	Fn2641(m, b, b, j, u)
	a = m.M
	c = m.StepsLeft
	X = 1
	a0 = m.G1
	if a0 == X {
		B = b
		C = i
		D = j
		E = u
		F = h
		G = X
		goto a
	}
	goto v
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	v = a2
	goto x
y:
	if v != 0 {
		aa = j
		I = v
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = 16711935
	w = base.I32_rotr(Y&Z, int32(8)) | base.I32_rotr(Y, int32(24))&Z
	x = d + 12
	goto z
A:
	m.StepsLeft = c - 1
	Fn2638(m, r, w, 5, q, x)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		B = b
		C = i
		D = w
		E = x
		F = h
		G = 2
		goto a
	}
	goto B
D:
	y = i + 2
	ab = base.B2i32(h != y)
	if h != y {
		i = y
		U = ab
		V = I
		goto r
	}
	ac = y
	ad = ab
	goto E
G:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	z = a8
	goto H
I:
	if z != 0 {
		ak = z
		goto M
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(ba+bb)+8))
	aj = 16711935
	J = base.I32_rotr(ai&aj, int32(8)) | base.I32_rotr(ai, int32(24))&aj
	A = d + 12
	goto J
K:
	m.StepsLeft = c - 1
	Fn2638(m, r, J, 5, q, A)
	a = m.M
	c = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		B = J
		C = A
		D = af
		E = ag
		F = ah
		G = 3
		goto a
	}
	goto L
N:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = bf
	goto O
Q:
	m.G0 = d + 16
	m.StepsLeft = c
	return am
}
func Fn2649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aj, ak, al, am, an, e, ao, ap, aq, ar, as, at, au, av, d int32
	var E, l, F, L, N, O, P, aw, ax, ay, az, aA, aB, aC, n, aD int32
	var G, aE, Q, R, H, f, S, b, I, aF, T, aG, i, aH, aI, U int32
	var V, r, s, aJ, aK, t, aL, W, aM, g, aN, aO, u, aP, aQ, aR int32
	var X, aS, Y, Z, aa, v, aT, ab, aU, aV, J, aW, aX, w, aY, aZ int32
	var x, a0, a1, a2, K, a3, a4, ac, a5, a6, ad, ae, af, ag, y, a7 int32
	var a8, o, a9, ba, bb, z, A, bc, ah, j, p, q, bd, ai, B, C int32
	var D, be, bf, bg, bh, bi, bj, h, bk, bl, bm int32
	_, _ = a4, a5
	k = 0
	aj = m.G1
	if aj == 2 {
		goto g
	}
	d = l0
	E = l1
	l = l2
	F = l3
	L = k
	N = k
	O = k
	P = k
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	n = k
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	Q = L
	R = N
	H = P
l:
	f = E
	S = Q
	b = R
	I = O
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aF = m.G1
	if aF == 0 {
		goto n
	}
	r = S
	s = I
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	t = s
q:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(n == W) != 0 {
		goto r
	}
s:
	g = t
t:
	aN = m.G1
	if aN == 0 {
		goto u
	}
	u = r
v:
	aP = m.G1
	if aP == 0 {
		goto w
	}
	v = u
x:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
z:
	aV = m.G1
	if aV == 0 {
		j = f
		p = v
		q = g
		goto a
	}
	J = v
e:
	aW = m.G1
	if aW == 0 {
		goto A
	}
	w = J
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
	x = w
D:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
	K = x
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	ae = K
	af = g
H:
	ag = ae
	y = af
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
	o = ag
K:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
M:
	bb = m.G1
	if bb == 0 {
		j = f
		p = o
		q = y
		goto a
	}
	z = o
	A = y
c:
	bc = m.G1
	if bc != 0 {
		goto N
	}
	ah = b + 16
O:
	j = ah
	p = z
	q = A
a:
	bd = m.G1
	if bd == 0 {
		goto P
	}
d:
	m.StepsLeft = c
	return
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 32
	an = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+20))
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	au = *(*int32)(unsafe.Add(a, uint32(e)+28))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ao
	E = av
	l = ap
	F = aq
	L = ar
	N = as
	O = at
	P = au
	goto h
b:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = D
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = H
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 32
	m.StepsLeft = c
	return
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	n = aC
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	aE = base.B2i32(G == 0)
	if G == 0 {
		goto d
	}
	Q = aE
	R = G
	H = base.B2i32(l < 0)
	goto l
n:
	if H != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	aG = base.B2i32(T != l)
	if T != l {
		z = aG
		A = I
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = base.B2i32(i < 0)
	if i < 0 {
		z = i
		A = aH
		goto c
	}
	aI = base.B2i32(31 < uint32(i))
	if 31 < uint32(i) {
		goto f
	}
	U = int32(uint32(F)>>(uint(i)%32)) & 1
	if U != 0 {
		z = U
		A = aI
		goto c
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = V
	s = base.B2i32(V == 0)
	goto o
p:
	if s != 0 {
		g = s
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = aK
	goto q
r:
	m.StepsLeft = c - 1
	m.T0[r].(func(*base.Module, int32))(m, t)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		B = r
		C = t
		D = 0
		goto b
	}
	goto s
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	u = base.B2i32(d == 0)
	goto v
w:
	if u != 0 {
		J = u
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(aQ) <= uint32(b) {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(aR) <= uint32(b) {
		goto R
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(aS)) {
		Y = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = Y
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		j = f
		p = Y
		q = g
		goto a
	}
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+552))
	aa = base.B2i32(Z == 0)
	if Z == 0 {
		J = aa
		goto e
	}
	v = aa
	goto x
R:
	X = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	j = f
	p = X
	q = g
	goto a
y:
	m.StepsLeft = c - 1
	Fn2185(m, d, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aU = m.G1
	if aU == ab {
		B = v
		C = g
		D = ab
		goto b
	}
	goto z
A:
	aX = *(*int32)(unsafe.Add(a, _consts[21]))
	w = base.B2i32(aX == 0)
	goto B
C:
	if w != 0 {
		ag = w
		y = g
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[20]))
	x = aZ
	goto D
E:
	m.StepsLeft = c - 1
	a1 = m.T0[x].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		B = x
		C = g
		D = 2
		goto b
	}
	K = a1
	goto F
G:
	a4 = 20091080
	ac = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = ac - K
	a5 = 20091116
	a6 = *(*int32)(unsafe.Add(a, _consts[23]))
	ad = a6 - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = ad
	ae = ad
	af = ac
	goto H
J:
	a8 = *(*int32)(unsafe.Add(a, _consts[24]))
	o = a8
	goto K
L:
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		B = o
		C = y
		D = 3
		goto b
	}
	goto M
N:
	ah = f
	goto O
P:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if ai != 0 {
		f = j
		S = p
		b = ai
		I = q
		goto m
	}
	goto d
	goto d
}
func Fn2761(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD, h, c, d int32
	var V, W, J, aE, aF, aG, aH, aI, aJ, aK, l, aL, X, D, n, aM int32
	var aN, E, aO, F, aP, Y, G, aQ, K, o, Z, aa, ab, ac, L, ad int32
	var ae, af, N, ag, ah, aR, q, ai, aj, r, i, aS, ak, aT, al, aU int32
	var aV, O, aW, P, aX, aY, am, aZ, an, p, a0, ao, Q, f, s, a1 int32
	var ap, e, R, a2, t, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, H, bf, bg, I, bh, bi, bj, S, bk, bl, bm, bn, bo, aq, ar int32
	var as, bp, bq, T, br, bs, bt, u, v, w, x, y, z, bu, bv, bw int32
	var bx, by, bz, j, bA, bB, bC int32
	var bD, U, k, A, B int64
	_, _ = bl, bn
	C = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	h = l0
	c = l1
	d = l2
	V = C
	W = C
	J = C
	U = 0
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	l = C
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	D = V
	n = W
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	r = D
	i = J
	k = U
n:
	aS = m.G1
	if r != 0 {
		goto o
	}
	ak = 1
p:
	if ak != 0 {
		goto q
	}
	P = r
r:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	an = P
t:
	p = an
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	ao = n
w:
	Q = p
	f = ao
	s = i
	A = k
d:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	e = d
	R = Q
y:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	t = R
A:
	a3 = m.G1
	if a3 == 0 {
		goto B
	}
C:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
e:
	bd = m.G1
	if bd == 0 {
		goto G
	}
	H = c
H:
	bf = m.G1
	if bf == 0 {
		goto I
	}
	I = H
J:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
	S = I
L:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	ar = S
N:
	as = ar
O:
	bp = m.G1
	if bp == 0 {
		goto P
	}
	T = as
Q:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 4) != 0 {
		goto R
	}
f:
	bt = m.G1
	if bt == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 32
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bD = *(*int64)(unsafe.Add(a, uint32(g)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ay
	c = aD
	d = az
	V = aA
	W = aB
	J = aC
	U = bD
	goto h
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = z
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = y
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = B
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 32
	m.StepsLeft = b
	return
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	l = aK
	goto j
k:
	X = 0
	D = base.B2i32(d == X)
	n = X
	goto l
m:
	if D != 0 {
		Q = D
		f = n
		s = J
		A = U
		goto d
	}
	if d&3 == 0 {
		o = d
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aN == 0 {
		goto U
	}
	E = d + 1
	if E&3 == 0 {
		o = E
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aO == 0 {
		q = E
		goto c
	}
	F = d + 2
	if F&3 == 0 {
		o = F
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aP == 0 {
		q = F
		goto c
	}
	Y = 3
	G = d + Y
	if G&Y == 0 {
		o = G
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aQ == 0 {
		q = G
		goto c
	}
	K = d + 4
	if K&3 != 0 {
		q = K
		goto c
	}
	o = K
b:
	Z = o - 5
	aa = o - 4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 4
	ac = Z + ab
	L = aa + ab
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	ae = -2139062144
	if (16843008-ad|ad)&ae == ae {
		Z = ac
		aa = L
		goto V
	}
	af = ac
	N = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	ah = af + ag
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aR != 0 {
		af = ah
		N = N + ag
		goto W
	}
	q = ah
c:
	ai = q - d
X:
	aj = ai + 1
	r = base.B2i32(c == 0)
	i = aj
	k = base.I64_extend_i32_u(aj)
	goto n
U:
	ai = 0
	goto X
o:
	ak = aS
	goto p
q:
	aT = m.G1
	al = 0
	if base.B2i32(aT == al)|base.B2i32(l == al) != 0 {
		goto Y
	}
	O = r
Z:
	aW = m.G1
	if aW == 0 {
		p = O
		goto u
	}
	P = O
	goto r
Y:
	m.StepsLeft = b - 1
	aU = Fn2210(m, c, k)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		u = c
		v = d
		w = r
		x = n
		y = i
		B = k
		z = 0
		goto a
	}
	O = aU
	goto Z
s:
	m.StepsLeft = b - 1
	aY = Fn2194(m, k)
	a = m.M
	b = m.StepsLeft
	am = 1
	aZ = m.G1
	if aZ == am {
		u = c
		v = d
		w = P
		x = n
		y = i
		B = k
		z = am
		goto a
	}
	an = aY
	goto t
v:
	if p == 0 {
		Q = p
		f = n
		s = i
		A = k
		goto d
	}
	if i != 0 {
		goto aa
	}
ab:
	ao = p
	goto w
aa:
	base.MemoryCopy(m, p, d, i)
	goto ab
x:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	e = ap
	R = base.B2i32(ap == 0)
	goto y
z:
	if R != 0 {
		goto f
	}
	t = base.B2i32(c == 0)
	goto A
B:
	if t != 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(a4) <= uint32(e) {
		goto ac
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(a5) <= uint32(e) {
		goto ad
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(a7)) {
		a8 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = a8
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		m.StepsLeft = b
		return
	}
ac:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if a9 == 0 {
		goto e
	}
	goto C
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.StepsLeft = b
	return
D:
	m.StepsLeft = b - 1
	Fn2185(m, c, e)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		u = c
		v = e
		w = t
		x = f
		y = s
		B = A
		z = 2
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.StepsLeft = b
	return
G:
	be = *(*int32)(unsafe.Add(a, _consts[21]))
	H = base.B2i32(be == 0)
	goto H
I:
	if H != 0 {
		as = H
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, _consts[20]))
	I = bg
	goto J
K:
	m.StepsLeft = b - 1
	bi = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		u = I
		v = e
		w = t
		x = f
		y = s
		B = A
		z = 3
		goto a
	}
	S = bi
	goto L
M:
	bl = 20091080
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = bm - S
	bn = 20091116
	bo = *(*int32)(unsafe.Add(a, _consts[23]))
	aq = bo - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = aq
	ar = aq
	goto N
P:
	bq = *(*int32)(unsafe.Add(a, _consts[24]))
	T = bq
	goto Q
R:
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		u = T
		v = e
		w = t
		x = f
		y = s
		B = A
		z = 4
		goto a
	}
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	goto T
}
func Fn2828(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, R, S, T, U, V, l, W, X, Y, Z, x, y, D, g, aa int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, h, aj, E, ak, F, al, am int32
	var n, an, G, H, ao, ap, o, aq, ar, p, as, at, I, au, f, av int32
	var aw, ax, q, ay, az, aA, c, aB, aC, r, aD, aE, aF, z, aG, aH int32
	var aI, A, aJ, aK, aL, B, aM, J, K, aN, aO, s, aP, aQ, aR, t int32
	var aS, L, u, aT, d, aU, i, j, k, aV, aW, aX, aY, aZ, a0, v int32
	var a1, a2, a3 int32
	var N, O, P, Q, C int64
	_, _ = aH, aK
	w = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	x = l0
	y = l1
	D = w
	g = w
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	e = w
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	h = D
j:
	aj = m.G1
	if h != 0 {
		goto k
	}
	E = 1
l:
	if E != 0 {
		goto m
	}
	H = h
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	o = H
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	p = o
r:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	f = p
t:
	av = m.G1
	if av == 0 {
		goto u
	}
	q = g
v:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	c = f
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	r = q
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	z = r
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	J = c
	K = z
D:
	aN = m.G1
	if aN == 0 {
		goto E
	}
	s = J
F:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	t = s
H:
	aS = m.G1
	if t != 0 {
		goto I
	}
	L = 1
J:
	if L == 0 {
		d = t
		goto b
	}
	u = t
c:
	aT = m.G1
	if aT == 0 {
		goto K
	}
	d = u
b:
	aU = m.G1
	if aU == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	x = W
	y = Z
	D = X
	g = Y
	goto f
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = k
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	m.StepsLeft = b
	return 0
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	e = ag
	goto h
i:
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	h = ai
	goto j
k:
	E = aj
	goto l
m:
	ak = m.G1
	F = 0
	if base.B2i32(ak == F)|base.B2i32(e == F) != 0 {
		goto M
	}
	n = h
N:
	an = m.G1
	if n != 0 {
		goto O
	}
	G = 1
P:
	if G == 0 {
		u = n
		goto c
	}
	H = n
	goto n
M:
	m.StepsLeft = b - 1
	al = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		i = h
		j = g
		k = 0
		goto a
	}
	n = al
	goto N
O:
	G = an
	goto P
o:
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	o = base.B2i32(ap == 0)
	goto p
q:
	if o != 0 {
		J = o
		K = g
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, _consts[27]))
	p = ar
	goto r
s:
	m.StepsLeft = b - 1
	at = m.T0[p].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	I = 1
	au = m.G1
	if au == I {
		i = p
		j = g
		k = I
		goto a
	}
	f = at
	goto t
u:
	aw = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(aw) <= 23 {
		goto Q
	}
R:
	N = *(*int64)(unsafe.Add(a, _consts[29]))
	if N <= 0 {
		goto d
	}
	O = base.I64_extend_i32_s(f)
	P = int64(*(*uint32)(unsafe.Add(a, _consts[22])))
	if N-O <= P {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
d:
	ax = *(*int32)(unsafe.Add(a, _consts[26]))
	q = ax
	goto v
Q:
	*(*int32)(unsafe.Add(a, _consts[28])) = 24
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[30])) = 1
	Q = *(*int64)(unsafe.Add(a, _consts[31]))
	if Q == 0 {
		goto d
	}
	if P < Q-O {
		goto d
	}
	u = f
	goto c
w:
	m.StepsLeft = b - 1
	az = m.T0[q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		i = f
		j = q
		k = 2
		goto a
	}
	c = az
	goto x
y:
	if c == 0 {
		u = c
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, _consts[20]))
	r = aC
	goto z
A:
	m.StepsLeft = b - 1
	aE = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		i = c
		j = r
		k = 3
		goto a
	}
	z = aE
	goto B
C:
	aH = 20091080
	aI = *(*int32)(unsafe.Add(a, _consts[22]))
	A = aI + z
	*(*int32)(unsafe.Add(a, _consts[22])) = A
	aJ = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(aJ) < uint32(A) {
		goto T
	}
U:
	aK = 20091116
	aL = *(*int32)(unsafe.Add(a, _consts[23]))
	B = aL + 1
	*(*int32)(unsafe.Add(a, _consts[23])) = B
	aM = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(B) <= uint32(aM) {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = B
	d = c
	goto b
T:
	*(*int32)(unsafe.Add(a, _consts[32])) = A
	goto U
E:
	aO = *(*int32)(unsafe.Add(a, _consts[26]))
	s = aO
	goto F
G:
	m.StepsLeft = b - 1
	aQ = m.T0[s].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		i = s
		j = K
		k = 4
		goto a
	}
	t = aQ
	goto H
I:
	L = aS
	goto J
K:
	m.StepsLeft = b
	return 7
L:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	m.StepsLeft = b
	return 0
}
func Fn3117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, ae, af, ag, ah, ai, f, aj, ak, al, am, an, b, n, x, N int32
	var y, ao, ap, aq, ar, as, at, au, o, av, O, p, z, aw, q, ax int32
	var ay, az, aA, A, aB, B, aC, r, i, C, aD, P, Q, aE, aF, R int32
	var S, j, aG, T, s, U, g, aH, V, W, D, k, aI, aJ, X, aK int32
	var d, aL, aM, Y, t, aN, aO, aP, aQ, Z, aR, aa, E, u, aS, aT int32
	var aU, ab, ac, l, aV, ad, e, aW, F, G, H, I, J, aX, aY, aZ int32
	var a0, a1, a2, h, a3, a4, a5 int32
	var a6, K, v, L int64
	w = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	b = l0
	n = l1
	x = l2
	N = w
	y = w
	K = 0
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	o = w
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	p = x
	z = N
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	r = n
	i = p
	C = z
j:
	aD = m.G1
	P = 0
	if base.B2i32(aD == P)|base.B2i32(o == P) != 0 {
		goto k
	}
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	s = r
	U = i
	g = C
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	D = U
	k = y
	v = K
p:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	d = D
r:
	aL = m.G1
	if aL == 0 {
		goto s
	}
	E = s
	u = d
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
x:
	e = u
a:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 28
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aj
	n = an
	x = ak
	N = al
	y = am
	K = a6
	goto d
b:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = J
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = L
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	m.StepsLeft = c
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	o = au
	goto f
g:
	O = n + x
	p = base.B2i32(O < 65536)
	z = O
	goto h
i:
	if p != 0 {
		s = n
		U = p
		g = z
		goto n
	}
	q = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if ax != 0 {
		e = q
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if ay != 0 {
		e = q
		goto a
	}
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < aA {
		goto z
	}
A:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(A)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aB + 1
	B = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aC = base.B2i32(B == A)
	if B == A {
		e = q
		goto a
	}
	r = B
	i = q
	C = aC
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto A
k:
	Q = 0
	m.StepsLeft = c - 1
	Fn2254(m, r, 16779118, Q)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		F = r
		G = i
		H = C
		I = y
		L = K
		J = Q
		goto b
	}
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 7
	S = *(*int32)(unsafe.Add(a, uint32(R)+164))
	if S == 0 {
		e = i
		goto a
	}
	j = S
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 7
	aG = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aG + 1
	T = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if T != 0 {
		j = T
		goto B
	}
	e = i
	goto a
o:
	V = g * 5
	W = V + 20
	D = W
	k = V
	v = base.I64_extend_i32_u(W)
	goto p
q:
	m.StepsLeft = c - 1
	aJ = Fn2210(m, b, v)
	a = m.M
	c = m.StepsLeft
	X = 1
	aK = m.G1
	if aK == X {
		F = s
		G = D
		H = g
		I = k
		L = v
		J = X
		goto b
	}
	d = aJ
	goto r
s:
	if d != 0 {
		goto C
	}
	t = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if aN != 0 {
		e = t
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if aO != 0 {
		e = t
		goto a
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if 0 < aQ {
		goto D
	}
E:
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(Z)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aR + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if aa == Z {
		e = t
		goto a
	}
	E = aa
	u = t
	goto t
C:
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aM)
	Y = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y + g<<2
	if k == 0 {
		e = d
		goto a
	}
	base.MemoryFill(m, Y, int32(0), k)
	m.StepsLeft = c
	return d
D:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 1
	goto E
u:
	m.StepsLeft = c - 1
	Fn2254(m, E, 16779118, 0)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		F = E
		G = u
		H = g
		I = k
		L = v
		J = 2
		goto b
	}
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 7
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	if ac == 0 {
		e = u
		goto a
	}
	l = ac
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	aV = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = aV + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if ad != 0 {
		l = ad
		goto F
	}
	goto x
y:
	m.StepsLeft = c
	return e
}
func Fn3503(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bu, bv, bw, bx, by, d, bz, bA, bB, f, ay, az, bC, bD, bE int32
	var bF, bG, bH, bI, o, bJ, aA, bK, x, y, bL, aB, bM, aC, ac, bN int32
	var bO, bP, bQ, bR, z, bS, bT, bU, bV, A, g, aD, aE, bW, bX, bY int32
	var bZ, b0, b1, b2, ad, b3, b4, B, c, b5, b6, C, b7, aF, b8, aG int32
	var b9, ca, cb, cc, cd, aH, ae, ce, cf, p, cg, aI, ch, ci, aJ, cj int32
	var aK, ck, cl, aL, cm, aM, aN, af, cn, co, cp, cq, aO, aP, aQ, cr int32
	var cs, ct, cu, cv, cw, D, cx, cy, cz, E, cA, ag, cB, ah, cC, cD int32
	var aR, h, cE, ai, cF, q, cG, aS, cH, F, i, cI, aT, cJ, aU, cK int32
	var cL, cM, cN, cO, aV, cP, j, cQ, cR, cS, cT, cU, cV, cW, aW, cX int32
	var cY, cZ, aX, aY, aj, c0, aZ, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var a0, da, db, dc, a1, dd, de, df, dg, G, ak, dh, H, di, a2, dj int32
	var I, k, dk, a3, dl, a4, dm, dn, do, dp, dq, a5, dr, l, ds, dt int32
	var du, dv, dw, dx, dy, a6, dz, dA, dB, a7, a8, al, dC, a9, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, ba, dM, dN, dO, dP, dQ, dR, dS, J int32
	var bb, dT, dU, bc, dV, r, bd, be, dW, bf, dX, dY, dZ, d0, d1, bg int32
	var d2, n, d3, d4, d5, d6, d7, d8, d9, bh, ea, eb, ec, bi, bj, am int32
	var ed, bk, ee, ef, eg, eh, ei, ej, ek, el, em, bl, en, eo, ep, eq int32
	var er, es, et, K, L, N, O, eu, ev, ew, ex, ey, ez, e, eA, eB int32
	var eC int32
	var s, eD, eE, eF, eG, eH, an, ao, ap, P, Q, aq, bm, bn, ar, t int64
	var R, eI, u, eJ, as, at, bo, bp, bq, br, bs, bt, au, S, T, v int64
	var U, eK, w, eL, av, aw, eM, V, eN, ax, W, X, Y, Z, aa int64
	ab = 0
	s = 0
	bu = m.G1
	if bu == 2 {
		goto i
	}
	f = l0
	ay = ab
	an = s
	az = ab
	ao = s
	ap = s
	P = s
	Q = s
j:
	bC = m.G1
	if bC == 2 {
		goto k
	}
	o = ab
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	x = ay
	y = az
n:
	bL = m.G1
	if y != 0 {
		goto o
	}
	aB = 1
p:
	if aB != 0 {
		goto q
	}
	ah = x
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	aR = ah
t:
	h = aR
u:
	cE = m.G1
	if cE != 0 {
		goto v
	}
	ai = base.B2i32(h == 0)
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	ar = an
	q = ai
	t = ao
	R = ap
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	F = f
	i = h
	u = ar
A:
	cI = m.G1
	if F != 0 {
		goto B
	}
	aT = 1
C:
	if aT != 0 {
		goto D
	}
E:
	df = m.G1
	if df == 0 {
		goto F
	}
	G = F
	ak = i
	at = u
G:
	dh = m.G1
	if dh == 0 {
		goto H
	}
	H = ak
	au = at
	S = t
	T = R
	v = P
	U = Q
I:
	di = m.G1
	if di == 0 {
		goto J
	}
	I = G
	k = H
	w = au
K:
	dk = m.G1
	if I != 0 {
		goto L
	}
	a3 = 1
M:
	if a3 != 0 {
		goto N
	}
O:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	J = I
	bb = k
	aw = w
Q:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto R
	}
	eM = base.I64_div_s(v-T, U)
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+17)))
	r = bc
	V = eM + aw + 1
	bd = base.B2i32(dV&144 == 0)
S:
	if bd != 0 {
		goto T
	}
	be = 1
U:
	if be != 0 {
		goto V
	}
W:
	es = m.G1
	if es == 0 {
		goto X
	}
c:
	m.StepsLeft = b
	return
i:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 52
	by = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	eD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eE = *(*int64)(unsafe.Add(a, uint32(d)+20))
	eF = *(*int64)(unsafe.Add(a, uint32(d)+28))
	eG = *(*int64)(unsafe.Add(a, uint32(d)+36))
	eH = *(*int64)(unsafe.Add(a, uint32(d)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bz
	ay = bB
	an = eD
	az = bA
	ao = eE
	ap = eF
	P = eG
	Q = eH
	goto j
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = O
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = aa
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 52
	m.StepsLeft = b
	return
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	o = bI
	goto l
m:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(aA)+16)))
	x = aA
	y = base.B2i32(bK < 0)
	goto n
o:
	aB = bL
	goto p
q:
	bM = m.G1
	aC = 0
	if base.B2i32(bM == aC)|base.B2i32(o == aC) != 0 {
		goto Y
	}
	ag = x
Z:
	cB = m.G1
	if cB == 0 {
		h = ag
		goto u
	}
	ah = ag
	goto r
Y:
	ac = 0
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	A = f
	g = 24
	aD = ac
	aE = ac
ab:
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	ad = ac
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	B = aD
	c = aE
af:
	b5 = m.G1
	if b5 == 0 {
		goto ag
	}
	C = A
ah:
	b7 = m.G1
	if C != 0 {
		goto ai
	}
	aF = 1
aj:
	if aF != 0 {
		goto ak
	}
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
d:
	cd = m.G1
	if cd == 0 {
		goto an
	}
	ae = C
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
	p = B
aq:
	cg = m.G1
	if p != 0 {
		goto ar
	}
	aI = 1
as:
	if aI != 0 {
		goto at
	}
	aL = p
au:
	cm = m.G1
	if cm == 0 {
		goto av
	}
	aN = aL
aw:
	af = aN
ax:
	cn = m.G1
	if cn == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cA = m.G1
	if cA == 1 {
		K = f
		L = x
		W = an
		N = y
		X = ao
		Y = ap
		Z = P
		aa = Q
		O = 0
		goto a
	}
	ag = E
	goto Z
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bS
	g = bT
	aD = bV
	aE = bU
	goto ab
e:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aQ
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aP
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	E = 0
	goto b
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ad = b2
	goto ad
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(0 < g)
	c = b4
	goto af
ag:
	if B != 0 {
		ae = A
		goto ao
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	C = base.B2i32(b6&144 == 0)
	goto ah
ai:
	aF = b7
	goto aj
ak:
	b8 = m.G1
	aG = 0
	if base.B2i32(b8 == aG)|base.B2i32(ad == aG) != 0 {
		goto az
	}
aA:
	ca = m.G1
	if ca == 0 {
		goto d
	}
	goto al
az:
	m.StepsLeft = b - 1
	Fn2259(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aO = C
		aP = B
		aQ = 0
		goto e
	}
	goto aA
am:
	cc = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cc)
	goto d
an:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	E = aH
	goto b
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = base.B2i32(g <= cf)
	goto aq
ar:
	aI = cg
	goto as
at:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ad == 1) != 0 {
		goto aB
	}
	aK = p
aC:
	ck = m.G1
	if ck == 0 {
		goto aD
	}
	aL = aK
	goto au
aB:
	m.StepsLeft = b - 1
	ci = Fn2255(m, c, g, 0)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cj = m.G1
	if cj == aJ {
		aO = ae
		aP = p
		aQ = aJ
		goto e
	}
	aK = ci
	goto aC
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = cl
	goto ax
av:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	aN = aM
	goto aw
ay:
	co = 32768
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(co)
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = cp
	if af == 0 {
		goto aE
	}
	if g != 0 {
		goto aF
	}
aG:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = cq
	goto b
aE:
	E = 0
	goto b
aF:
	base.MemoryFill(m, af, int32(0), g)
	goto aG
s:
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aR = cD
	goto t
v:
	ai = y
	goto w
x:
	if ai != 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if aq <= 0 {
		goto c
	}
	bm = *(*int64)(unsafe.Add(a, uint32(h)))
	bn = base.I64_div_s(bm, aq)
	ar = aq
	q = base.I32_wrap_i64(bn)
	t = bn
	R = bm
	goto y
z:
	if q != 0 {
		G = f
		ak = h
		at = ar
		goto G
	}
	eI = *(*int64)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+17)))
	F = base.B2i32(cH&144 == 0)
	i = aS
	u = eI + 1
	goto A
B:
	aT = cI
	goto C
D:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(o == 1) != 0 {
		goto aH
	}
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	goto E
aH:
	aU = 0
	cK = m.G1
	if cK == 2 {
		goto aK
	}
	j = i
	as = u
aL:
	cQ = m.G1
	if cQ == 2 {
		goto aM
	}
	aW = aU
aN:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto aO
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	aX = base.B2i32(cZ&144 == 0)
aP:
	if aX != 0 {
		goto aQ
	}
	aY = 1
aR:
	aj = 0
	c0 = m.G1
	if base.B2i32(c0 == aj)|base.B2i32(aW == aj) != 0 {
		goto aS
	}
	aZ = aj
aT:
	if aZ != 0 {
		goto aU
	}
aV:
	c2 = m.G1
	if c2 == 0 {
		goto aW
	}
f:
	a1 = 1
	dd = m.G1
	if dd == a1 {
		K = F
		L = i
		W = u
		N = q
		X = t
		Y = R
		Z = P
		aa = Q
		O = a1
		goto a
	}
	goto aI
aK:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aV)))
	eJ = *(*int64)(unsafe.Add(a, uint32(aV)+4))
	j = cP
	as = eJ
	goto aL
aX:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = j
	*(*int64)(unsafe.Add(a, uint32(a0)+4)) = as
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto f
aM:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aW = cW
	goto aN
aO:
	aX = aU
	goto aP
aQ:
	aY = cX
	goto aR
aS:
	aZ = aY
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2259(m, j)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aX
	}
	goto aV
aW:
	c3 = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(j))) = as
	goto f
aJ:
	m.StepsLeft = b
	return
F:
	dg = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(dg)
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	m.StepsLeft = b
	return
H:
	bo = base.I64_extend32_s(t)
	bp = R - bo*at
	bq = 32
	br = (t<<(uint(bq)%64) + 4294967296) >> (uint(bq) % 64)
	bs = bp * br
	bt = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	H = base.B2i32(bs <= bt)
	au = bp
	S = br
	T = bs
	v = bt
	U = bo
	goto I
J:
	if H != 0 {
		J = G
		bb = H
		aw = au
		goto Q
	}
	eK = base.I64_div_s(v, S)
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+17)))
	I = base.B2i32(dj&144 == 0)
	k = a2
	w = eK + 1
	goto K
L:
	a3 = dk
	goto M
N:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(o == 2) != 0 {
		goto aY
	}
aZ:
	dQ = m.G1
	if dQ == 0 {
		goto a0
	}
	goto O
aY:
	a4 = 0
	dm = m.G1
	if dm == 2 {
		goto a1
	}
	l = k
	av = w
a2:
	ds = m.G1
	if ds == 2 {
		goto a3
	}
	a6 = a4
a4:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto a5
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	a7 = base.B2i32(dB&144 == 0)
a6:
	if a7 != 0 {
		goto a7
	}
	a8 = 1
a8:
	al = 0
	dC = m.G1
	if base.B2i32(dC == al)|base.B2i32(a6 == al) != 0 {
		goto a9
	}
	a9 = al
ba:
	if a9 != 0 {
		goto bb
	}
bc:
	dE = m.G1
	if dE == 0 {
		goto bd
	}
g:
	dP = m.G1
	if dP == 1 {
		K = I
		L = k
		W = w
		N = q
		X = S
		Y = T
		Z = v
		aa = U
		O = 2
		goto a
	}
	goto aZ
a1:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 12
	dq = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(a5)))
	eL = *(*int64)(unsafe.Add(a, uint32(a5)+4))
	l = dr
	av = eL
	goto a2
be:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = l
	*(*int64)(unsafe.Add(a, uint32(ba)+4)) = av
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto g
a3:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	a6 = dy
	goto a4
a5:
	a7 = a4
	goto a6
a7:
	a8 = dz
	goto a8
a9:
	a9 = a8
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn2259(m, l)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto be
	}
	goto bc
bd:
	dF = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(dF)
	*(*int64)(unsafe.Add(a, uint32(l))) = av
	goto g
a0:
	m.StepsLeft = b
	return
P:
	dS = 4
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(dS)
	*(*int64)(unsafe.Add(a, uint32(k))) = w
	m.StepsLeft = b
	return
R:
	r = bb
	V = aw
	bd = J
	goto S
T:
	be = dT
	goto U
V:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(o == 3) != 0 {
		goto bf
	}
bg:
	er = m.G1
	if er == 0 {
		goto bh
	}
	goto W
bf:
	bf = 0
	dX = m.G1
	if dX == 2 {
		goto bi
	}
	n = r
	ax = V
bj:
	d3 = m.G1
	if d3 == 2 {
		goto bk
	}
	bh = bf
bl:
	ea = m.G1
	eb = m.G1
	if eb != 0 {
		goto bm
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	bi = base.B2i32(ec&144 == 0)
bn:
	if bi != 0 {
		goto bo
	}
	bj = 1
bp:
	am = 0
	ed = m.G1
	if base.B2i32(ed == am)|base.B2i32(bh == am) != 0 {
		goto bq
	}
	bk = am
br:
	if bk != 0 {
		goto bs
	}
bt:
	ef = m.G1
	if ef == 0 {
		goto bu
	}
h:
	eq = m.G1
	if eq == 1 {
		K = J
		L = r
		W = V
		N = q
		X = S
		Y = T
		Z = v
		aa = U
		O = 3
		goto a
	}
	goto bg
bi:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 12
	d1 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	eN = *(*int64)(unsafe.Add(a, uint32(bg)+4))
	n = d2
	ax = eN
	goto bj
bv:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = n
	*(*int64)(unsafe.Add(a, uint32(bl)+4)) = ax
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	goto h
bk:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bh = d9
	goto bl
bm:
	bi = bf
	goto bn
bo:
	bj = ea
	goto bp
bq:
	bk = bj
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2259(m, n)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bv
	}
	goto bt
bu:
	eg = 4
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(eg)
	*(*int64)(unsafe.Add(a, uint32(n))) = ax
	goto h
bh:
	m.StepsLeft = b
	return
X:
	et = 4
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(et)
	*(*int64)(unsafe.Add(a, uint32(r))) = V
	goto c
}
func Fn3539(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, bi, e, V, u int32
	var aw, ax, ad, bj, bk, bl, bm, bn, bo, bp, l, bq, br, O, W, bs int32
	var ay, az, bt, bu, c, bv, ae, bw, P, n, bx, X, aA, aB, af, o int32
	var v, by, aC, bz, bA, ag, ah, bB, ai, bC, bD, aD, aj, f, bE, aE int32
	var bF, aF, Y, Q, Z, bG, aG, bH, bI, g, bJ, aH, ak, bK, bL, bM int32
	var aI, aJ, aK, p, R, d, i, bN, bO, bP, S, bQ, q, r, aL, aM int32
	var al, aN, bR, aa, am, aO, bS, bT, bU, ab, an, ao, aP, aQ, w, ac int32
	var aR, ap, aS, bV, aq, ar, bW, aT, bX, bY, as, aU, aV, aW, j, aX int32
	var bZ, T, s, b0, aY, b1, aZ, b2, b3, b4, b5, b6, a0, b7, x, b8 int32
	var b9, ca, cb, cc, cd, ce, a1, cf, cg, ch, a2, a3, at, ci, a4, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, a5, cs, ct, cu, cv, cw, cx, cy int32
	var y, z, A, B, C, cz, cA, D, E, F, G, H, I, J, cB, cC int32
	var cD, cE, cF, cG, t, cH, cI, cJ int32
	var cK, h, a6, a7, au, K, cL, av, L, N int64
	U = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	e = l0
	V = l1
	u = l2
	aw = U
	ax = U
	ad = U
	h = 0
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	l = U
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	O = aw
	W = ax
m:
	bs = m.G1
	ay = 0
	if base.B2i32(bs == ay)|base.B2i32(l == ay) != 0 {
		goto n
	}
	c = W
o:
	bv = m.G1
	if bv != 0 {
		goto p
	}
	ae = base.B2i32(c == 0)
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	P = V
	n = ae
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	af = P
	o = u
	v = O
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	ah = af
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aD = o
y:
	aj = ah
	f = aD
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	Y = aj
	Q = v
	Z = n
B:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	g = Y
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	ak = Z
F:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	aJ = Q
	aK = ak
J:
	p = g
	R = f
	d = aJ
	i = aK
d:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	T = e
	s = R
	K = h
L:
	b0 = m.G1
	if T != 0 {
		goto M
	}
	aY = 1
N:
	if aY != 0 {
		goto O
	}
P:
	cx = m.G1
	if cx == 0 {
		goto Q
	}
R:
	y = T
	z = p
	A = s
	B = d
	C = i
	L = K
c:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
e:
	m.StepsLeft = b
	return
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cK = *(*int64)(unsafe.Add(a, uint32(k)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = bd
	V = bi
	u = be
	aw = bf
	ax = bg
	ad = bh
	h = cK
	goto i
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = J
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = I
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = N
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 32
	m.StepsLeft = b
	return
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	l = bp
	goto k
l:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	O = 0
	W = br
	goto m
n:
	az = 0
	m.StepsLeft = b - 1
	bt = Fn3533(m, e, W, az)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		D = e
		E = V
		F = u
		G = O
		H = W
		I = ad
		N = h
		J = az
		goto b
	}
	c = bt
	goto o
p:
	ae = ad
	goto q
r:
	if ae != 0 {
		goto e
	}
	P = base.B2i32(V != 2)
	n = 1
	goto s
t:
	if P != 0 {
		p = P
		R = u
		d = O
		i = n
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if X == 0 {
		y = e
		z = P
		A = X
		B = O
		C = n
		L = h
		goto c
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(X)+16)))
	aB = 514
	af = base.B2i32(aA&aB != aB)
	o = X
	v = aA
	goto u
v:
	if af != 0 {
		goto T
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	bz = base.B2i32(aC != 1)
	if aC == 1 {
		bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
		aj = bz
		f = bA
		goto z
	}
T:
	ag = v & 1
	if ag != 0 {
		y = e
		z = ag
		A = o
		B = v
		C = n
		L = h
		goto c
	}
	ah = ag
	goto w
x:
	ai = 1
	m.StepsLeft = b - 1
	bC = Fn2203(m, o, ai)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == ai {
		D = e
		E = ah
		F = o
		G = v
		H = c
		I = n
		N = h
		J = ai
		goto b
	}
	aD = bC
	goto y
A:
	if f == 0 {
		y = e
		z = aj
		A = f
		B = v
		C = n
		L = h
		goto c
	}
	aE = 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bF != 36 {
		goto U
	}
	aF = f + aE
V:
	Y = aF
	Q = 0
	Z = aE
	goto B
U:
	aF = 16939208
	goto V
C:
	aG = 0
	m.StepsLeft = b - 1
	bH = Fn2846(m, c, aG, Y, aG)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		D = e
		E = Y
		F = f
		G = Q
		H = c
		I = Z
		N = h
		J = 2
		goto b
	}
	g = bH
	goto D
E:
	if uint32(g) < 4294967291 {
		goto W
	}
	aH = 0
	if g == -2 {
		p = g
		R = f
		d = Q
		i = aH
		goto d
	}
	ak = aH
	goto F
W:
	p = g
	R = f
	d = g
	i = Z
	goto d
G:
	m.StepsLeft = b - 1
	Fn2858(m, e, f, g)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		D = e
		E = g
		F = f
		G = Q
		H = c
		I = ak
		N = h
		J = 3
		goto b
	}
	goto H
I:
	aI = 0
	aJ = aI
	aK = aI
	goto J
K:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+bO))))
	if bP&15 == 11 {
		goto X
	}
	au = 0
Y:
	if i == 0 {
		y = e
		z = p
		A = R
		B = d
		C = i
		L = au
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+17)))
	T = base.B2i32(bZ&144 == 0)
	s = aX
	K = au
	goto L
X:
	S = 0
	bQ = m.G0
	q = bQ - 16
	m.G0 = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(r) <= uint32(d) {
		j = S
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+d))))
	al = int32(uint32(aM) >> 4)
	if 192 <= uint32(aM) {
		goto Z
	}
	aa = 1
	am = al
aa:
	aO = am & 255
	a6 = base.I64_extend_i32_u(aa) + (base.I64_extend_i32_u(d) + base.I64_extend_i32_u(am)&255)
	if uint64(a6) <= uint64(base.I64_extend_i32_u(r)) {
		ab = aa
		an = aO
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(a6) <= uint64(base.I64_extend_i32_u(r-bS)) {
		ab = aa
		an = aO
		goto f
	}
	j = S
a:
	m.G0 = q + 16
	au = base.I64_extend_i32_u(j)
	goto Y
f:
	if ab == 0 {
		j = S
		goto a
	}
	ao = d + ab
	aP = ao + an
	if uint32(aP) <= uint32(ao) {
		j = S
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ao
	ac = 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w+aQ))))
	ap = int32(uint32(aR) >> 4)
	if uint32(aR) < 192 {
		goto ac
	}
	if ap != 12 {
		goto ad
	}
	aS = w + 1
	if uint32(r) <= uint32(aS) {
		j = ac
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aQ))))
	aq = bV
	ar = 2
ae:
	a7 = base.I64_extend_i32_u(ar) + (base.I64_extend_i32_u(w) + base.I64_extend_i32_u(aq)&255)
	if uint64(base.I64_extend_i32_u(r)) < uint64(a7) {
		goto af
	}
ag:
	aT = aq & 255
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aT
	as = ar
	aU = aT
ah:
	aV = ac + 1
	if as != 0 {
		goto ai
	}
aj:
	j = aV - 1
	goto a
ak:
	m.StepsLeft = b - 1
	bT = Fn2848(m, c, d, q+12, al)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ab = bT
	an = bU
	goto f
Z:
	if al != 12 {
		goto ak
	}
	aN = d + 1
	if uint32(r) <= uint32(aN) {
		j = S
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aL))))
	aa = 2
	am = bR
	goto aa
ad:
	m.StepsLeft = b - 1
	bX = Fn2848(m, c, w, q+12, ap)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	as = bX
	aU = bY
	goto ah
ac:
	aq = ap
	ar = 1
	goto ae
af:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(base.I64_extend_i32_u(r-bW)) < uint64(a7) {
		j = ac
		goto a
	}
	goto ag
ai:
	aW = w + as + aU
	if uint32(aW) < uint32(aP) {
		w = aW
		ac = aV
		goto ab
	}
	goto aj
M:
	aY = b0
	goto N
O:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 4) != 0 {
		goto al
	}
am:
	cw = m.G1
	if cw == 0 {
		y = T
		z = p
		A = s
		B = d
		C = i
		L = K
		goto c
	}
	goto P
al:
	aZ = 0
	b2 = m.G1
	if b2 == 2 {
		goto an
	}
	x = s
	av = K
ao:
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	a1 = aZ
aq:
	cf = m.G1
	cg = m.G1
	if cg != 0 {
		goto ar
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	a2 = base.B2i32(ch&144 == 0)
as:
	if a2 != 0 {
		goto at
	}
	a3 = 1
au:
	at = 0
	ci = m.G1
	if base.B2i32(ci == at)|base.B2i32(a1 == at) != 0 {
		goto av
	}
	a4 = at
aw:
	if a4 != 0 {
		goto ax
	}
ay:
	ck = m.G1
	if ck == 0 {
		goto az
	}
g:
	cv = m.G1
	if cv == 1 {
		D = T
		E = p
		F = s
		G = d
		H = c
		I = i
		N = K
		J = 4
		goto b
	}
	goto am
an:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	cL = *(*int64)(unsafe.Add(a, uint32(a0)+4))
	x = b7
	av = cL
	goto ao
aA:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = x
	*(*int64)(unsafe.Add(a, uint32(a5)+4)) = av
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	goto g
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	a1 = ce
	goto aq
ar:
	a2 = aZ
	goto as
at:
	a3 = cf
	goto au
av:
	a4 = a3
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2259(m, x)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aA
	}
	goto ay
az:
	cl = 4
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(x))) = av
	goto g
Q:
	cy = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(cy)
	*(*int64)(unsafe.Add(a, uint32(s))) = K
	goto R
S:
	m.StepsLeft = b - 1
	Fn2887(m, c)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		D = y
		E = z
		F = A
		G = B
		H = c
		I = C
		N = L
		J = 5
		goto b
	}
	goto e
	goto e
}
func Fn3607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aB, aC, aD, aE, aF, l, aG, aH, aI, aJ, aK, aL, h, e, v int32
	var n, ac, ad, aM, aN, aO, aP, aQ, aR, aS, i, aT, aU, N, aV, c int32
	var w, aW, ae, aX, af, aY, aZ, z, a0, a1, O, a2, P, j, a3, ag int32
	var a4, a5, ah, A, k, a6, a7, Q, ai, a8, a9, aj, x, ba, R, bb int32
	var bc, bd, be, bf, B, bg, bh, bi, d, ak, al, bj, bk, bl, bm, bn int32
	var bo, bp, C, bq, am, y, D, br, an, bs, ao, bt, bu, S, bv, T int32
	var bw, bx, ap, by, aq, f, bz, bA, bB, ar, bC, bD, bE, bF, bG, as int32
	var at, bH, bI, bJ, U, V, bK, bL, bM, bN, bO, bP, E, bQ, bR, bS int32
	var W, bT, X, bU, F, G, bV, bW, au, Y, g, bX, bY, av, bZ, b0 int32
	var H, b1, b2, I, b3, b4, J, b5, b6, b7, Z, b8, b9, ca, cb, cc int32
	var aw, ax, ay, az, cd, ce, aa, cf, cg, ab, ch, o, p, q, r, s int32
	var t, ci, cj, ck, cl, cm, cn, u, co, cp, cq int32
	var cr, aA, cs, K int64
	_, _ = b9, cb
	L = 0
	aB = m.G1
	if aB == 2 {
		goto g
	}
	h = l0
	e = l1
	v = l2
	n = l3
	ac = L
	ad = L
h:
	aM = m.G1
	if aM == 2 {
		goto i
	}
	i = L
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	c = ac
	w = ad
l:
	aW = m.G1
	if w != 0 {
		goto m
	}
	ae = 1
n:
	if ae == 0 {
		O = w
		goto e
	}
	aX = m.G1
	af = 0
	if base.B2i32(aX == af)|base.B2i32(i == af) != 0 {
		goto o
	}
	z = w
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	O = z
e:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	j = O
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	A = v
	k = n
w:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	x = A
y:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	X = k
A:
	bU = m.G1
	if bU == 0 {
		Y = x
		g = X
		goto B
	}
	F = x
	G = X
b:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	au = G
D:
	Y = F
	g = au
B:
	bX = m.G1
	if bX|g == 0 {
		goto E
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	H = Y
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
	I = h
I:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	J = I
K:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
	Z = e
M:
	b8 = m.G1
	if b8 == 0 {
		goto N
	}
	ax = J
O:
	ay = ax
	az = Z
P:
	cd = m.G1
	if cd == 0 {
		goto Q
	}
	aa = ay
R:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
T:
	ab = H
f:
	ch = m.G1
	if ch == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = aG
	e = aL
	v = aH
	n = aI
	ac = aJ
	ad = aK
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
	u = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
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
	i = aS
	goto j
k:
	aU = m.G0
	N = aU - 112
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	aV = *(*int32)(unsafe.Add(a, _consts[25]))
	c = N
	w = aV
	goto l
m:
	ae = aW
	goto n
o:
	m.StepsLeft = b - 1
	aY = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = h
		p = e
		q = v
		r = n
		s = w
		t = 0
		goto a
	}
	z = aY
	goto p
q:
	a1 = base.B2i32(z == 0)
	if z == 0 {
		O = a1
		goto e
	}
	ab = 7
	goto f
r:
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	j = c + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn2199(m, j, v, n)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a4 = m.G1
	if a4 == ag {
		o = h
		p = e
		q = v
		r = n
		s = j
		t = ag
		goto a
	}
	goto u
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = base.B2i32(ah == 0)
	k = ah
	goto w
x:
	if A != 0 {
		F = A
		G = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k+a7))) = uint8(Q)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = base.B2i32(ai == Q)
	if ai == Q {
		F = a8
		G = k
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	aj = a9 & 4
	if aj != 0 {
		F = aj
		G = k
		goto b
	}
	x = c + 8
	goto y
z:
	R = 0
	bb = m.G1
	if bb == 2 {
		goto V
	}
	d = x
	ak = R
	al = R
	aA = 0
W:
	bj = m.G1
	if bj == 2 {
		goto X
	}
	C = R
Y:
	bq = m.G1
	if bq == 0 {
		goto Z
	}
	y = ak
	D = al
	K = aA
aa:
	br = m.G1
	if D != 0 {
		goto ab
	}
	an = 1
ac:
	if an != 0 {
		goto ad
	}
	T = y
ae:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(C == 1) != 0 {
		goto af
	}
	aq = T
ag:
	f = aq
ah:
	bz = m.G1
	bA = m.G1
	if bA != 0 {
		goto ai
	}
	if f != 0 {
		goto aj
	}
	bF = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = base.B2i32(bG == 0)
ak:
	if as != 0 {
		goto al
	}
	at = 1
am:
	if at != 0 {
		goto an
	}
ao:
	bJ = m.G1
	if bJ == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bT = m.G1
	if bT == 1 {
		o = h
		p = e
		q = x
		r = k
		s = j
		t = 2
		goto a
	}
	X = W
	goto A
V:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(B)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = bg
	ak = bi
	al = bh
	aA = cr
	goto W
d:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = V
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = K
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 20
	W = 0
	goto c
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	C = bp
	goto Y
Z:
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	y = am
	D = base.B2i32(am == 0)
	K = cs + 1
	goto aa
ab:
	an = br
	goto ac
ad:
	bs = m.G1
	ao = 0
	if base.B2i32(bs == ao)|base.B2i32(C == ao) != 0 {
		goto aq
	}
	S = y
ar:
	bv = m.G1
	if bv == 0 {
		f = S
		goto ah
	}
	T = S
	goto ae
aq:
	m.StepsLeft = b - 1
	bt = Fn2210(m, y, K)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		U = y
		V = 0
		goto d
	}
	S = bt
	goto ar
af:
	m.StepsLeft = b - 1
	bx = Fn2194(m, K)
	a = m.M
	b = m.StepsLeft
	ap = 1
	by = m.G1
	if by == ap {
		U = T
		V = ap
		goto d
	}
	aq = bx
	goto ag
ai:
	as = D
	goto ak
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = bB + 1
	if ar != 0 {
		goto as
	}
at:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bE = bD | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	W = f
	goto c
as:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, f, bC, ar)
	goto at
al:
	at = bz
	goto am
an:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(C == 2) != 0 {
		goto au
	}
av:
	goto ao
au:
	m.StepsLeft = b - 1
	Fn2206(m, d)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		U = f
		V = 2
		goto d
	}
	goto av
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	W = f
	goto c
C:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = bW
	goto D
E:
	ab = 7
	goto f
F:
	av = 0
	m.StepsLeft = b - 1
	bZ = Fn2245(m, h, g, av, av, e)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		o = h
		p = e
		q = Y
		r = g
		s = j
		t = 3
		goto a
	}
	H = bZ
	goto G
H:
	b2 = *(*int32)(unsafe.Add(a, _consts[21]))
	I = base.B2i32(b2 == 0)
	goto I
J:
	if I != 0 {
		ay = I
		az = e
		goto P
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[20]))
	J = b4
	goto K
L:
	m.StepsLeft = b - 1
	b6 = m.T0[J].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		o = J
		p = e
		q = H
		r = g
		s = j
		t = 4
		goto a
	}
	Z = b6
	goto M
N:
	b9 = 20091080
	ca = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = ca - Z
	cb = 20091116
	cc = *(*int32)(unsafe.Add(a, _consts[23]))
	aw = cc - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = aw
	ax = aw
	goto O
Q:
	ce = *(*int32)(unsafe.Add(a, _consts[24]))
	aa = ce
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		o = aa
		p = az
		q = H
		r = g
		s = j
		t = 5
		goto a
	}
	goto T
U:
	m.G0 = c + 112
	m.StepsLeft = b
	return ab
}
func Fn3672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, ai, aj, ak, al, am, g, an, ao, ap, aq, ar, as, at, au, k int32
	var e, t, T, f, J, U, K, av, aw, ax, ay, az, aA, aB, o, aC int32
	var aD, V, aE, aF, u, d, aG, W, X, aH, aI, h, aJ, aK, p, b int32
	var aL, q, aM, aN, aO, Y, aP, v, aQ, Z, l, aR, aa, ab, aS, j int32
	var n, w, x, y, aT, aU, aV, z, aW, L, A, N, r, aX, aY, ac int32
	var ad, ae, O, B, P, Q, aZ, af, ag, R, C, S, a0, a1, a2, a3 int32
	var a4, ah, a5, D, E, F, G, H, I, a6, a7, a8, a9, ba, bb, i int32
	var bc, bd, be int32
	_ = a2
	s = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	k = l0
	e = l1
	t = l2
	T = l3
	f = l4
	J = s
	U = s
	K = s
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	o = s
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	u = T
	d = U
k:
	aG = m.G1
	W = 0
	if base.B2i32(aG == W)|base.B2i32(o == W) != 0 {
		goto l
	}
	h = u
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	p = J
	b = K
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	q = p
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	v = h
u:
	aQ = m.G1
	if aQ == 0 {
		goto v
	}
	l = v
w:
	aR = m.G1
	if aR == 0 {
		goto x
	}
	w = e
	x = q
	y = b
y:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	z = w
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	L = z
	A = l
	N = x
	r = y
c:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	ad = L
	ae = A
D:
	O = ad
	B = ae
	P = N
	Q = r
d:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	R = O
	C = f
	S = Q
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
H:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
e:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 32
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+20))
	as = *(*int32)(unsafe.Add(a, uint32(g)+24))
	at = *(*int32)(unsafe.Add(a, uint32(g)+28))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = an
	e = au
	t = ao
	T = ap
	f = aq
	J = ar
	U = as
	K = at
	goto g
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = I
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = H
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 32
	m.StepsLeft = c
	return 0
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	o = aB
	goto i
j:
	aD = m.G0
	V = aD - 32
	m.G0 = V
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(aE)+164)) = f
	aF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	u = aF
	d = V
	goto k
l:
	X = 0
	m.StepsLeft = c - 1
	aH = Fn3638(m, u, X)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		D = e
		E = u
		F = f
		G = J
		H = K
		I = X
		goto b
	}
	h = aH
	goto m
n:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aK
	b = h & 255
	goto o
p:
	if p != 0 {
		L = e
		A = h
		N = p
		r = b
		goto c
	}
	if h == 0 {
		L = e
		A = h
		N = p
		r = b
		goto c
	}
	q = base.B2i32(b != 11)
	goto q
r:
	if q != 0 {
		l = h
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto s
t:
	m.StepsLeft = c - 1
	aO = Fn2215(m, 16812409, d)
	a = m.M
	c = m.StepsLeft
	Y = 1
	aP = m.G1
	if aP == Y {
		D = e
		E = h
		F = f
		G = q
		H = b
		I = Y
		goto b
	}
	v = aO
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto K
	}
	Z = 7
L:
	O = e
	B = Z
	P = q
	Q = b
	goto d
K:
	Z = 0
	goto L
x:
	switch l - 100 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	if l == 516 {
		j = 16928203
		n = b
		goto a
	}
	aa = 16824491
	if 28 < uint32(b) {
		j = aa
		n = b
		goto a
	}
	if int32(1)<<(uint(b)%32)&21037060 != 0 {
		j = aa
		n = b
		goto a
	}
	ab = b << 2
	aS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
	j = aS
	n = ab
a:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	w = d + 16
	x = j
	y = n
	goto y
N:
	j = 16882520
	n = b
	goto a
M:
	j = 16882498
	n = b
	goto a
z:
	m.StepsLeft = c - 1
	aU = Fn2215(m, 16816108, w)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		D = w
		E = l
		F = f
		G = x
		H = y
		I = 2
		goto b
	}
	z = aU
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	O = z
	B = l
	P = x
	Q = y
	goto d
C:
	aY = base.B2i32(r == 11)
	if r == 11 {
		goto O
	}
	ac = A
P:
	ad = aY
	ae = ac
	goto D
O:
	ac = 0
	goto P
E:
	af = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	R = base.B2i32(ag == 0)
	C = af
	S = ag
	goto F
G:
	if R != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = 0
	goto H
I:
	m.StepsLeft = c - 1
	a2 = Fn2432(m, S)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		D = R
		E = B
		F = C
		G = P
		H = S
		I = 3
		goto b
	}
	goto e
J:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = ah
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(a5)+164)) = ah
	m.G0 = d + 32
	m.StepsLeft = c
	return B
}
func Fn3697(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, am, an, ao, ap, aq, g, ar, as, at, au, av, d, e, S, T int32
	var U, aw, ax, ay, az, aA, aB, aC, k, aD, aE, aF, V, aG, I, u int32
	var l, W, aH, aI, n, c, aJ, X, aK, Y, aL, aM, v, aN, Z, J int32
	var aO, aP, aQ, aa, aR, w, aS, ab, ac, aT, K, f, aU, aV, ad, ae int32
	var x, o, aW, aX, af, L, N, p, h, q, aY, aZ, ag, ah, y, O int32
	var a0, a1, z, a2, a3, A, a4, a5, a6, P, a7, a8, a9, ba, bb, ai int32
	var aj, ak, bc, bd, Q, be, bf, al, bg, B, C, D, E, bh, bi, bj int32
	var bk, bl, bm, i, bn, bo, bp int32
	var bq, r, s, F, G, t, R, H int64
	_, _ = a8, ba
	j = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	d = l0
	e = l1
	S = j
	T = j
	U = j
	r = 0
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	k = j
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	I = S
	u = T
	l = U
	W = j
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	n = I
	c = u
j:
	aJ = m.G1
	if n != 0 {
		goto k
	}
	X = 1
l:
	if X != 0 {
		goto m
	}
	J = n
n:
	aO = m.G1
	if aO != 0 {
		goto o
	}
	s = base.I64_extend_i32_u(c)
p:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	w = J
r:
	aS = m.G1
	if w != 0 {
		goto s
	}
	ab = 1
t:
	if ab == 0 {
		f = w
		G = s
		goto u
	}
	ac = w
	F = s
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	f = ac
	G = F
u:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	p = d
	h = f
	q = c
	t = G
a:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	ag = p
z:
	ah = ag
	y = h
	O = q
	R = t
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	z = ah
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	A = z
E:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	P = A
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	aj = P
I:
	ak = aj
J:
	bc = m.G1
	if bc == 0 {
		goto K
	}
	Q = ak
L:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
N:
	al = y
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 28
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = *(*int64)(unsafe.Add(a, uint32(g)+20))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ar
	e = av
	S = at
	T = as
	U = au
	r = bq
	goto d
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = E
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 28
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
	k = aC
	goto f
g:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	aG = base.I32_div_s(V+3, int32(2))
	I = 0
	u = aG
	l = V
	W = aE
	goto h
i:
	if W != 0 {
		p = d
		h = I
		q = u
		t = r
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[25]))
	n = aI
	c = u << 3
	goto j
k:
	X = aJ
	goto l
m:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(k == Y) != 0 {
		goto Q
	}
	v = n
R:
	aN = m.G1
	if v != 0 {
		goto S
	}
	Z = 1
T:
	if Z == 0 {
		ac = v
		F = r
		goto v
	}
	J = v
	goto n
Q:
	m.StepsLeft = b - 1
	aL = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		B = d
		C = n
		D = c
		H = r
		E = 0
		goto b
	}
	v = aL
	goto R
S:
	Z = aN
	goto T
o:
	s = r
	goto p
q:
	m.StepsLeft = b - 1
	aQ = Fn2194(m, s)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aR = m.G1
	if aR == aa {
		B = d
		C = J
		D = c
		H = s
		E = aa
		goto b
	}
	w = aQ
	goto r
s:
	ab = aS
	goto t
w:
	K = 0
	if c == K {
		p = d
		h = K
		q = c
		t = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	p = d
	h = K
	q = c
	t = F
	goto a
x:
	if c != 0 {
		goto U
	}
V:
	aV = base.B2i32(l <= 0)
	if l <= 0 {
		p = aV
		h = f
		q = c
		t = G
		goto a
	}
	ad = 4
	ae = 0
	x = ae
	o = ae
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if o < aW {
		goto X
	}
Y:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(f+ad+af<<2))) = x
	L = o
Z:
	N = x + 1
	if l != N {
		x = N
		o = L
		goto W
	}
	ah = N
	y = f
	O = L
	R = G
	goto A
U:
	base.MemoryFill(m, f, int32(0), c)
	goto V
aa:
	L = o + 1
	goto Z
X:
	aX = *(*int32)(unsafe.Add(a, uint32(e+ad+o<<2)))
	if aX == x {
		goto aa
	}
	goto Y
y:
	aZ = base.B2i32(e == 0)
	if e == 0 {
		al = h
		goto O
	}
	ag = aZ
	goto z
B:
	a1 = *(*int32)(unsafe.Add(a, _consts[21]))
	z = base.B2i32(a1 == 0)
	goto C
D:
	if z != 0 {
		ak = z
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[20]))
	A = a3
	goto E
F:
	m.StepsLeft = b - 1
	a5 = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		B = A
		C = y
		D = O
		H = R
		E = 2
		goto b
	}
	P = a5
	goto G
H:
	a8 = 20091080
	a9 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = a9 - P
	ba = 20091116
	bb = *(*int32)(unsafe.Add(a, _consts[23]))
	ai = bb - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = ai
	aj = ai
	goto I
K:
	bd = *(*int32)(unsafe.Add(a, _consts[24]))
	Q = bd
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		B = Q
		C = y
		D = O
		H = R
		E = 3
		goto b
	}
	goto N
P:
	m.StepsLeft = b
	return al
}
func Fn3823(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aA, aB, aC, aD, aE, r, aF, aG, aH, aI, aJ, g, aa, h, ab int32
	var ac, aK, aL, aM, aN, aO, aP, aQ, i, aR, aS, O, aT, c, z, s int32
	var aU, ad, aV, ae, aW, aX, A, aY, af, t, aZ, P, B, a0, ag, a1 int32
	var a2, ah, k, j, a3, a4, ai, a5, a6, u, a7, Q, a8, a9, ba, bb int32
	var bc, C, bd, be, bf, d, aj, ak, bg, bh, bi, bj, bk, bl, bm, D int32
	var bn, al, v, E, bo, am, bp, an, bq, br, R, bs, S, bt, bu, ao int32
	var bv, ap, f, bw, bx, by, aq, bz, bA, bB, bC, bD, ar, as, bE, bF int32
	var bG, T, U, bH, bI, bJ, bK, bL, bM, F, bN, bO, bP, V, bQ, W int32
	var bR, G, H, bS, bT, at, w, e, x, bU, bV, I, bW, au, bX, bY int32
	var av, bZ, X, b0, b1, J, b2, b3, K, b4, b5, b6, Y, b7, b8, b9 int32
	var ca, cb, aw, ax, ay, cc, cd, Z, ce, cf, cg, l, n, o, p, q int32
	var ch, ci, cj, ck, cl, cm, y, cn, co, cp int32
	var cq, az, cr, L int64
	_, _ = b8, ca
	N = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = l0
	aa = l1
	h = l2
	ab = N
	ac = N
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	i = N
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	c = aa
	z = ab
	s = ac
l:
	aU = m.G1
	if s != 0 {
		goto m
	}
	ad = 1
n:
	if ad != 0 {
		goto o
	}
	t = s
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	B = z
r:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	k = h
	j = B
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	u = k
x:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	W = j
z:
	bR = m.G1
	if bR == 0 {
		w = u
		e = W
		x = t
		goto e
	}
	G = u
	H = W
b:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	at = H
B:
	w = G
	e = at
	x = t
e:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	I = g
D:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	av = I
F:
	bZ = m.G1
	if bZ != 0 {
		goto G
	}
	X = base.B2i32(e == 0)
H:
	b0 = m.G1
	if b0 == 0 {
		goto I
	}
	J = X
J:
	b2 = m.G1
	if b2 == 0 {
		goto K
	}
	K = J
L:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
	Y = K
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
	ax = Y
P:
	ay = ax
Q:
	cc = m.G1
	if cc == 0 {
		goto R
	}
	Z = ay
S:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
f:
	cg = m.G1
	if cg == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = aF
	aa = aJ
	h = aG
	ab = aH
	ac = aI
	goto h
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = q
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	m.StepsLeft = b
	return
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = aQ
	goto j
k:
	aS = m.G0
	O = aS - 112
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = h
	aT = *(*int32)(unsafe.Add(a, _consts[25]))
	c = O
	z = 0
	s = aT
	goto l
m:
	ad = aU
	goto n
o:
	aV = m.G1
	ae = 0
	if base.B2i32(aV == ae)|base.B2i32(i == ae) != 0 {
		goto W
	}
	A = s
X:
	aY = m.G1
	if A != 0 {
		goto Y
	}
	af = 1
Z:
	if af == 0 {
		w = h
		e = z
		x = A
		goto e
	}
	t = A
	goto p
W:
	m.StepsLeft = b - 1
	aW = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		l = g
		n = h
		o = z
		p = s
		q = 0
		goto a
	}
	A = aW
	goto X
Y:
	af = aY
	goto Z
q:
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	B = c + 8
	goto r
s:
	m.StepsLeft = b - 1
	Fn2199(m, B, 16894596, h)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a1 = m.G1
	if a1 == ag {
		l = g
		n = h
		o = B
		p = t
		q = ag
		goto a
	}
	goto t
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = base.B2i32(ah == 0)
	j = ah
	goto v
w:
	if k != 0 {
		G = k
		H = j
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(j+a4))) = uint8(ai)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a5 == ai {
		G = k
		H = j
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if a6&4 != 0 {
		G = k
		H = j
		goto b
	}
	u = c + 8
	goto x
y:
	Q = 0
	a8 = m.G1
	if a8 == 2 {
		goto aa
	}
	d = u
	aj = Q
	ak = Q
	az = 0
ab:
	bg = m.G1
	if bg == 2 {
		goto ac
	}
	D = Q
ad:
	bn = m.G1
	if bn == 0 {
		goto ae
	}
	v = aj
	E = ak
	L = az
af:
	bo = m.G1
	if E != 0 {
		goto ag
	}
	am = 1
ah:
	if am != 0 {
		goto ai
	}
	S = v
aj:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(D == 1) != 0 {
		goto ak
	}
	ap = S
al:
	f = ap
am:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto an
	}
	if f != 0 {
		goto ao
	}
	bC = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = base.B2i32(bD == 0)
ap:
	if ar != 0 {
		goto aq
	}
	as = 1
ar:
	if as != 0 {
		goto as
	}
at:
	bG = m.G1
	if bG == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G1
	if bQ == 1 {
		l = g
		n = u
		o = j
		p = t
		q = 2
		goto a
	}
	W = V
	goto z
aa:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	be = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(C)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = bd
	aj = bf
	ak = be
	az = cq
	goto ab
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = U
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = L
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	V = 0
	goto c
ac:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	D = bm
	goto ad
ae:
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	v = al
	E = base.B2i32(al == 0)
	L = cr + 1
	goto af
ag:
	am = bo
	goto ah
ai:
	bp = m.G1
	an = 0
	if base.B2i32(bp == an)|base.B2i32(D == an) != 0 {
		goto av
	}
	R = v
aw:
	bs = m.G1
	if bs == 0 {
		f = R
		goto am
	}
	S = R
	goto aj
av:
	m.StepsLeft = b - 1
	bq = Fn2210(m, v, L)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		T = v
		U = 0
		goto d
	}
	R = bq
	goto aw
ak:
	m.StepsLeft = b - 1
	bu = Fn2194(m, L)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bv = m.G1
	if bv == ao {
		T = S
		U = ao
		goto d
	}
	ap = bu
	goto al
an:
	ar = E
	goto ap
ao:
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = by + 1
	if aq != 0 {
		goto ax
	}
ay:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bB = bA | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	V = f
	goto c
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, f, bz, aq)
	goto ay
aq:
	as = bw
	goto ar
as:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(D == 2) != 0 {
		goto az
	}
aA:
	goto at
az:
	m.StepsLeft = b - 1
	Fn2206(m, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		T = f
		U = 2
		goto d
	}
	goto aA
au:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	V = f
	goto c
A:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = bT
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 1
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	I = bV
	goto D
E:
	au = 1
	m.StepsLeft = b - 1
	bX = Fn2258(m, I, e, -1, au, -1)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == au {
		l = I
		n = w
		o = e
		p = x
		q = 3
		goto a
	}
	av = bX
	goto F
G:
	X = av
	goto H
I:
	if X != 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[21]))
	J = base.B2i32(b1 == 0)
	goto J
K:
	if J != 0 {
		ay = J
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[20]))
	K = b3
	goto L
M:
	m.StepsLeft = b - 1
	b5 = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		l = K
		n = w
		o = e
		p = x
		q = 4
		goto a
	}
	Y = b5
	goto N
O:
	b8 = 20091080
	b9 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[22])) = b9 - Y
	ca = 20091116
	cb = *(*int32)(unsafe.Add(a, _consts[23]))
	aw = cb - 1
	*(*int32)(unsafe.Add(a, _consts[23])) = aw
	ax = aw
	goto P
R:
	cd = *(*int32)(unsafe.Add(a, _consts[24]))
	Z = cd
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		l = Z
		n = w
		o = e
		p = x
		q = 5
		goto a
	}
	goto f
U:
	m.G0 = c + 112
	goto V
}
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, F, G, H, j, I, J, k, h, l, n, d, K, L, o, b int32
	var N, c, p, O, q, e, P, f, g, Q, r, R, s, S, t, T int32
	var U, u, V, v, W, w, X, Y, x, Z, y, aa, z, ab, ac, A int32
	var ad, B, ae, C, af, ag, D, ah, ai, aj, ak, E int32
	if l3 < 16 {
		goto b
	}
	if l5 < 30 {
		goto b
	}
	if uint32(l1-32) < 4294967268 {
		goto d
	}
	i = 0
e:
	if i != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F != 36 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if G != 50 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	j = H - 97
	if 24 < uint32(j) {
		goto a
	}
	if int32(1)<<(uint(j)%32)&16777219 == 0 {
		goto a
	}
	I = 12836
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	k = 36
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(J)
	if l1 != 0 {
		goto f
	}
	h = 5
g:
	l = 10
	n = base.I32_div_u_s(h&255, l)
	d = 48
	K = n | d
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(K)
	L = h - n*l | d
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(L)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	b = 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(b)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(N)
	c = 4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o<<(uint(c)%32)&d|int32(uint32(p)>>(uint(c)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(O)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	e = 63
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q&e)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(P)
	f = 60
	g = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p<<(uint(b)%32)&f|int32(uint32(q)>>(uint(g)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(Q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(b)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(R)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r<<(uint(c)%32)&d|int32(uint32(s)>>(uint(c)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(S)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t&e)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s<<(uint(b)%32)&f|int32(uint32(t)>>(uint(g)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(U)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(b)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(V)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u<<(uint(c)%32)&d|int32(uint32(v)>>(uint(c)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+16)) = uint8(W)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w&e)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+18)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v<<(uint(b)%32)&f|int32(uint32(w)>>(uint(g)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+17)) = uint8(Y)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(b)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+19)) = uint8(Z)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x<<(uint(c)%32)&d|int32(uint32(y)>>(uint(c)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+20)) = uint8(aa)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z&e)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+22)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y<<(uint(b)%32)&f|int32(uint32(z)>>(uint(g)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+21)) = uint8(ac)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(b)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+23)) = uint8(ad)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A<<(uint(c)%32)&d|int32(uint32(B)>>(uint(c)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(ae)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C&e)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+26)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B<<(uint(b)%32)&f|int32(uint32(C)>>(uint(g)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+25)) = uint8(ag)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+15)))
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+29)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(b)%32)))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+27)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D<<(uint(c)%32)&d)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+28)) = uint8(aj)
	return l4
c:
	if l5 < 30 {
		goto h
	}
	E = 28
i:
	*(*int32)(unsafe.Add(a, _consts[35])) = E
	return 0
a:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ak)
	goto c
b:
	if l5 <= 0 {
		goto c
	}
	goto a
d:
	i = l1
	goto e
f:
	h = l1
	goto g
h:
	E = 68
	goto i
}
func Fn3890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, a5, a6, a7, a8, a9, f, ba, bb, bc, bd, be, bf, e, c, j int32
	var k, av, aw, bg, bh, bi, bj, bk, bl, bm, q, bn, bo, ax, r, d int32
	var bp, bq, ay, az, br, bs, bt, bu, bv, C, bw, bx, by, s, D, aA int32
	var bz, bA, bB, bC, bD, bE, bF, aB, bG, bH, E, bI, aC, aD, bJ, bK int32
	var aE, bL, bM, bN, bO, bP, bQ, bR, F, bS, bT, bU, aF, bV, G, bW int32
	var H, bX, I, bY, aG, bZ, b0, J, t, b1, K, l, b2, L, aH, b3 int32
	var b4, N, aI, b5, b6, O, aJ, b7, b8, aK, u, P, Q, aL, b9, ca int32
	var g, cb, aM, R, S, aN, n, v, cc, aO, T, cd, aP, U, V, w int32
	var W, X, ce, aQ, cf, cg, o, Y, Z, x, ch, ci, aR, aa, cj, ck int32
	var cl, ab, y, cm, ac, p, cn, ad, aS, co, cp, ae, aT, cq, cr, af int32
	var aU, cs, ct, aV, z, ag, ah, aW, cu, cv, h, cw, aX, ai, aj, aY int32
	var cx, aZ, ak, A, al, a0, cy, cz, cA, am, an, cB, cC, a1, cD, a2 int32
	var a3, cE, a4, ao, ap, cF, aq, ar, as, at, au, cG, cH, cI, cJ, cK int32
	var cL, i, cM, cN, cO int32
	B = 0
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	e = l0
	c = l1
	j = l2
	k = l3
	av = B
	aw = B
l:
	bg = m.G1
	if bg == 2 {
		goto m
	}
	q = B
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	r = av
	d = aw
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
r:
	bq = m.G1
	ay = 0
	if base.B2i32(bq == ay)|base.B2i32(q == ay) != 0 {
		goto s
	}
	G = j
t:
	bW = m.G1
	if bW == 0 {
		ao = G
		ap = k
		goto e
	}
	H = G
u:
	bX = m.G1
	if bX != 0 {
		goto v
	}
	I = base.B2i32(c == 0)
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	V = e
	w = H
	W = k
	X = I
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
A:
	cg = m.G1
	if cg == 0 {
		goto B
	}
	o = V
	Y = w
	Z = W
	x = X
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	aa = x
E:
	cj = m.G1
	if cj == 0 {
		goto F
	}
	ak = o
	A = Y
	al = Z
	a0 = aa
G:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(q == 2) != 0 {
		goto H
	}
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	am = A
	an = al
K:
	cB = m.G1
	if cB == 0 {
		goto L
	}
	a4 = am
M:
	ao = a4
	ap = an
e:
	cF = m.G1
	if cF == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = ba
	c = bf
	j = bb
	k = bc
	av = bd
	aw = be
	goto l
d:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = au
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	m.StepsLeft = b
	return
m:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	q = bm
	goto n
o:
	bo = m.G0
	ax = bo - 32
	m.G0 = ax
	r = base.B2i32(c != 2)
	d = ax
	goto p
q:
	if r != 0 {
		H = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto r
s:
	az = 0
	br = m.G1
	if br == 2 {
		goto P
	}
	s = 16982102
	D = 1
	aA = az
Q:
	bz = m.G1
	if bz == 2 {
		goto R
	}
	aB = az
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
	E = aA
U:
	bI = m.G1
	aC = 0
	if base.B2i32(bI == aC)|base.B2i32(aB == aC) != 0 {
		goto V
	}
	aE = s
W:
	bL = m.G1
	if bL == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = m.G1
	if bV == 1 {
		aq = e
		ar = j
		as = k
		at = r
		au = 0
		goto d
	}
	G = aF
	goto t
P:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	by = *(*int32)(unsafe.Add(a, uint32(C)+8))
	s = bw
	D = bx
	aA = by
	goto Q
Y:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aD
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	aF = 0
	goto f
R:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aB = bF
	goto S
T:
	bH = *(*int32)(unsafe.Add(a, _consts[4]))
	E = bH
	goto U
V:
	aD = 0
	m.StepsLeft = b - 1
	bJ = Fn9443(m, E, s, D, aD)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto Y
	}
	aE = bJ
	goto W
X:
	aF = aE
	goto f
v:
	I = r
	goto w
x:
	if I != 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 == 7 {
		o = e
		Y = H
		Z = k
		x = aG
		goto C
	}
g:
	bZ = *(*int32)(unsafe.Add(a, _consts[18]))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b0 == 0 {
		goto Z
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = 0
	b1 = m.G0
	K = b1 - 16
	if 174 < uint32(J) {
		goto aa
	}
	l = J
ab:
	if l == 0 {
		g = t
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(b2) <= uint32(l) {
		g = t
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	aH = L + 20
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if b3&1 == 0 {
		goto ac
	}
	N = aH
ad:
	aI = int32(uint32(l) >> 9)
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(b5) <= uint32(aI) {
		u = t
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = *(*int32)(unsafe.Add(a, uint32(b6+aI<<2)))
	if O == 0 {
		u = t
		goto h
	}
	aJ = O + 20
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if b7&1 == 0 {
		goto ae
	}
	aK = aJ
af:
	u = aK + l&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = K + 12
	P = 0
	if u == P {
		g = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if Q == 0 {
		g = P
		goto a
	}
	aL = Q + 16
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if b9&32 == 0 {
		g = aL
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	g = ca
a:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cb != 0 {
		goto ag
	}
	aM = 16901542
ah:
	R = g
	S = aM
ai:
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	n = c + 4
c:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v == 0 {
		goto aj
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if cc&8220 != 0 {
		goto ak
	}
	aP = v
al:
	U = aP
am:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	V = U
	w = bZ
	W = R
	X = S
	goto y
Z:
	R = 16847507
	S = 16901542
	goto ai
aa:
	l = int32(uint32(J) >> 4)
	goto ab
ac:
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	N = b4
	goto ad
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = b8
	goto af
ag:
	aM = 16903889
	goto ah
i:
	switch c {
	case 0:
		n = 20116836
		goto c
	default:
	case 2:
		goto an
	case 6:
		goto ao
	}
	if c&1 != 0 {
		goto ap
	}
	aN = 20118364
aq:
	n = aN
	goto c
ao:
	n = 20116832
	goto c
an:
	n = 20116828
	goto c
ap:
	aN = 20116764
	goto aq
aj:
	U = 0
	goto am
ak:
	aO = v
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(aO+20)))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if cd&8220 != 0 {
		aO = T
		goto ar
	}
	aP = T
	goto al
z:
	m.StepsLeft = b - 1
	Fn4979(m, w, 16971584, d)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cf = m.G1
	if cf == aQ {
		aq = V
		ar = w
		as = W
		at = X
		au = aQ
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if x&8192 != 0 {
		goto as
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = ci
at:
	aa = base.B2i32(aR == 2)
	goto E
as:
	aR = int32(uint32(x)>>15) & 127
	goto at
F:
	if aa != 0 {
		am = Y
		an = Z
		goto K
	}
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cl == 0 {
		goto au
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = 0
	cm = m.G0
	ac = cm - 16
	if 174 < uint32(ab) {
		goto av
	}
	p = ab
aw:
	if p == 0 {
		h = y
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(cn) <= uint32(p) {
		h = y
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ad
	aS = ad + 20
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if co&1 == 0 {
		goto ax
	}
	ae = aS
ay:
	aT = int32(uint32(p) >> 9)
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(cq) <= uint32(aT) {
		z = y
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = *(*int32)(unsafe.Add(a, uint32(cr+aT<<2)))
	if af == 0 {
		z = y
		goto j
	}
	aU = af + 20
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if cs&1 == 0 {
		goto az
	}
	aV = aU
aA:
	z = aV + p&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ac + 12
	ag = 0
	if z == ag {
		h = ag
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if ah == 0 {
		h = ag
		goto b
	}
	aW = ah + 16
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if cu&32 == 0 {
		h = aW
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aW)))
	h = cv
b:
	cw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cw != 0 {
		goto aB
	}
	aX = 16901542
aC:
	ai = h
	aj = aX
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&8192 != 0 {
		goto aE
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = cx
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	ak = d + 16
	A = ck
	al = ai
	a0 = aj
	goto G
au:
	ai = 16847507
	aj = 16901542
	goto aD
av:
	p = int32(uint32(ab) >> 4)
	goto aw
ax:
	cp = *(*int32)(unsafe.Add(a, uint32(aS)))
	ae = cp
	goto ay
az:
	ct = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = ct
	goto aA
aB:
	aX = 16903889
	goto aC
aE:
	aZ = int32(uint32(aY)>>15) & 127
	goto aF
H:
	m.StepsLeft = b - 1
	Fn4979(m, A, 16973026, ak)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aq = ak
		ar = A
		as = al
		at = a0
		au = 2
		goto d
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	cC = Fn3937(m, c, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am))) = cC
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&8192 != 0 {
		goto aG
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = cD
aH:
	a3 = 2
	if a2 < a3 {
		ao = a3
		ap = an
		goto e
	}
	m.StepsLeft = b - 1
	cE = Fn3937(m, c, 1)
	a = m.M
	b = m.StepsLeft
	a4 = cE
	goto M
aG:
	a2 = int32(uint32(a1)>>15) & 127
	goto aH
N:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	m.G0 = d + 32
	goto O
}
func Fn4013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aA, aB, aC, aD, aE, h, aF, aG, aH, aI, aJ, aK, d, e, c int32
	var ac, q, ad, aL, aM, aN, aO, aP, aQ, aR, g, aS, aT, ae, x, i int32
	var aU, aV, af, I, J, y, K, aW, ag, L, aX, ah, aY, aZ, ai, r int32
	var z, a0, a1, a2, aj, a3, ak, f, a4, A, a5, al, am, N, a6, a7 int32
	var an, a8, ao, O, B, C, D, E, F, P, a9, ap, ba, aq, ar, as int32
	var at, bb, G, Q, R, S, bc, bd, be, bf, bg, bh, T, bi, bj, bk int32
	var H, U, V, bl, bm, bn, bo, bp, bq, br, W, bs, au, bt, bu, X int32
	var bv, av, bw, bx, aw, ax, by, bz, bA, bB, bC, bD, Y, bE, bF, bG int32
	var bH, bI, s, t, u, v, bJ, bK, bL, ay, az, Z, aa, bM, bN, ab int32
	var bO, bP, bQ, j, k, l, n, o, bR, bS, bT, bU, bV, bW, p, bX int32
	var bY, bZ int32
	w = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	d = l0
	e = l1
	c = l2
	ac = w
	q = w
	ad = w
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	g = w
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	x = ac
	i = ad
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	y = x
	K = q
l:
	aW = m.G1
	if y != 0 {
		goto m
	}
	ag = 1
n:
	L = 0
	aX = m.G1
	if base.B2i32(aX == L)|base.B2i32(g == L) != 0 {
		goto o
	}
	ah = L
p:
	if ah != 0 {
		goto q
	}
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	r = y
	z = K
t:
	a0 = m.G1
	if a0|z == 0 {
		f = r >> 1
		goto u
	}
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	ak = r
w:
	f = ak
u:
	a4 = m.G1
	if a4 != 0 {
		goto x
	}
	A = base.B2i32(d == 1)
y:
	a5 = m.G1
	if a5 == 0 {
		goto z
	}
	D = d
	E = e
	F = f
	P = A
A:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	aq = D
	ar = E
	as = F
	at = P
D:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	G = aq
	Q = ar
	R = as
	S = at
F:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
	s = G
	t = Q
	u = R
	v = S
b:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	bL = m.G1
	if bL == 0 {
		goto L
	}
	ay = s
	az = t
	Z = u
	aa = v
M:
	bM = m.G1
	if bM == 0 {
		goto N
	}
	ab = ay
O:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	bQ = m.G1
	if bQ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aF
	e = aK
	c = aG
	ac = aH
	q = aI
	ad = aJ
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = o
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = i
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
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
	g = aR
	goto h
i:
	aT = m.G0
	ae = aT - 16
	m.G0 = ae
	x = base.B2i32(d <= 0)
	i = ae
	goto j
k:
	if x != 0 {
		G = d
		Q = e
		R = x
		S = q
		goto F
	}
	aV = base.B2i32(c == 0)
	if c == 0 {
		s = d
		t = e
		u = aV
		v = q
		goto b
	}
	af = c & 3
	if af != 0 {
		s = d
		t = e
		u = af
		v = q
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = I & 2048
	if J != 0 {
		s = d
		t = e
		u = I
		v = J
		goto b
	}
	y = base.B2i32(I&16415 != 16389)
	K = J
	goto l
m:
	ag = aW
	goto n
o:
	ah = ag
	goto p
q:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		j = d
		k = e
		l = y
		n = K
		o = 0
		goto a
	}
	goto r
s:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	r = ai
	z = base.B2i32(ai&1 == 0)
	goto t
v:
	m.StepsLeft = b - 1
	a2 = Fn7346(m, r)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a3 = m.G1
	if a3 == aj {
		j = d
		k = e
		l = r
		n = z
		o = aj
		goto a
	}
	ak = a2
	goto w
x:
	A = z
	goto y
z:
	if A != 0 {
		aq = d
		ar = e
		as = f
		at = A
		goto D
	}
	if f == -1 {
		goto S
	}
	a7 = base.B2i32(0 <= f)
	if 0 <= f {
		B = f
		C = a7
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&8192 != 0 {
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ao = a8
U:
	O = ao ^ -1
	if f < O {
		ay = d
		az = e
		Z = f
		aa = O
		goto M
	}
	B = f + 1
	C = O
c:
	D = d - 1
	E = e + 4
	F = B
	P = C
	goto A
S:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = 0
	N = base.B2i32(al&8192 == am)
	if N != am {
		a6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
		B = a6
		C = N
		goto c
	}
	B = int32(uint32(al)>>15) & 127
	C = N
	goto c
T:
	ao = int32(uint32(an)>>15) & 127
	goto U
B:
	ap = 0
	m.StepsLeft = b - 1
	Fn3980(m, c, F, ap, E, D, ap)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		j = D
		k = E
		l = F
		n = P
		o = 2
		goto a
	}
	goto C
E:
	m.G0 = i + 16
	m.StepsLeft = b
	return c
G:
	bd = m.G1
	if bd == 2 {
		goto V
	}
	H = G
	U = 1
	V = -1
W:
	bl = m.G1
	if bl == 2 {
		goto X
	}
	W = 0
Y:
	bs = m.G1
	au = 0
	if base.B2i32(bs == au)|base.B2i32(W == au) != 0 {
		goto Z
	}
	X = H
aa:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(W == 1) != 0 {
		goto ab
	}
ac:
	bx = m.G1
	if bx == 0 {
		goto ad
	}
ae:
	bH = m.G1
	if bH == 1 {
		j = G
		k = Q
		l = R
		n = S
		o = 3
		goto a
	}
	goto H
V:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	bj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(T)+8))
	H = bi
	U = bj
	V = bk
	goto W
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ax
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	goto ae
X:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	W = br
	goto Y
Z:
	m.StepsLeft = b - 1
	bt = Fn10738(m, H, U, V)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aw = H
		ax = 0
		goto d
	}
	X = bt
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5150(m, X)
	a = m.M
	b = m.StepsLeft
	av = 1
	bw = m.G1
	if bw == av {
		aw = X
		ax = av
		goto d
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		j = s
		k = t
		l = u
		n = v
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aa
	bN = *(*int32)(unsafe.Add(a, _consts[39]))
	ab = bN
	goto O
P:
	m.StepsLeft = b - 1
	Fn4979(m, ab, 16895664, i)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		j = ab
		k = az
		l = Z
		n = aa
		o = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4060(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aZ, a0, a1, a2, a3, j, a4, a5, a6, a7, a8, a9, ba, c, P int32
	var aj, Q, R, S, T, bb, bc, bd, be, bf, bg, bh, k, bi, bj, ak int32
	var U, al, bk, bl, E, bm, am, an, p, ao, ap, f, d, V, q, e int32
	var bn, aq, bo, bp, ar, bq, F, br, as, bs, bt, G, bu, at, g, bv int32
	var bw, H, au, bx, W, by, bz, bA, bB, bC, X, bD, bE, bF, C, av int32
	var aw, bG, bH, bI, bJ, bK, bL, bM, ax, bN, ay, bO, I, J, bP, az int32
	var Y, bQ, bR, l, bS, Z, aA, bT, aB, aC, bU, bV, bW, bX, bY, bZ int32
	var aa, b0, b1, b2, aD, aE, b3, aF, h, b4, n, b5, b6, b7, b8, aG int32
	var r, b9, ca, aH, aI, cb, cc, cd, ab, ce, aJ, cf, cg, K, ch, ci int32
	var cj, L, aK, aL, aM, aN, aO, aP, ck, cl, ac, aQ, cm, aR, cn, co int32
	var N, cp, aS, ad, cq, D, cr, cs, ct, cu, cv, s, cw, cx, cy, cz int32
	var cA, cB, O, ae, af, ag, ah, aT, cC, cD, cE, cF, cG, cH, cI, aU int32
	var cJ, cK, ai, cL, aV, cM, cN, aW, cO, cP, cQ, cR, cS, cT, cU, t int32
	var cV, cW, cX, aX, cY, aY, cZ, u, v, w, x, y, z, A, B, c0 int32
	var c1, c2, c3, c4, c5, o, c6, c7, c8 int32
	i = 0
	aZ = m.G1
	if aZ == 2 {
		goto e
	}
	c = l0
	P = i
	aj = i
	Q = i
	R = i
	S = i
	T = i
f:
	bb = m.G1
	if bb == 2 {
		goto g
	}
	k = i
h:
	bi = m.G1
	if bi == 0 {
		goto i
	}
	E = aj
j:
	bm = m.G1
	if bm == 0 {
		goto k
	}
	an = P
	p = E
	ao = R
	ap = S
	f = T
l:
	d = an
	V = Q
	q = ao
	e = ap
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = m.G1
	if bn == 0 {
		goto n
	}
	F = V
o:
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(k == as) != 0 {
		goto p
	}
	G = F
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	g = G
b:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto s
	}
	H = base.B2i32(0 <= d+1073741824)
t:
	if H != 0 {
		goto u
	}
	au = 1
v:
	if au != 0 {
		goto w
	}
	h = q
x:
	b4 = m.G1
	if b4 != 0 {
		goto y
	}
	n = base.B2i32(h&1 == 0)
z:
	b5 = m.G1
	if n|b5 != 0 {
		goto A
	}
	r = h >> 1
B:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto C
	}
	aH = base.B2i32(r < 0)
D:
	if aH != 0 {
		goto E
	}
	aI = 1
F:
	if aI != 0 {
		goto G
	}
	aJ = c
H:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	K = aJ
J:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	L = K
	aK = r
	aL = n
	aM = g
	aN = h
	aO = e
	aP = f
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
	ad = aK
P:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
	aY = L
R:
	cZ = m.G1
	if cZ == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 28
	a3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = a4
	P = ba
	aj = a5
	Q = a9
	R = a6
	S = a7
	T = a8
	goto f
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = B
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = A
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 28
	m.StepsLeft = b
	return 0
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	k = bh
	goto h
i:
	bj = m.G0
	ak = 16
	U = bj - ak
	m.G0 = U
	m.StepsLeft = b - 1
	al = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = al
	bk = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	bl = Fn10719(m, bk)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + ak
	E = base.B2i32(base.B2i32(bl != 0) == 0)
	goto j
k:
	if E != 0 {
		L = c
		aK = P
		aL = E
		aM = Q
		aN = R
		aO = S
		aP = T
		goto N
	}
	am = 0
	an = am
	p = c + 12
	ao = 1
	ap = am
	f = c + 20
	goto l
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&8192 == 0 {
		goto T
	}
	if uint32(int32(uint32(aq)>>15)&127) <= uint32(d) {
		g = p
		goto b
	}
	ar = p
U:
	bq = *(*int32)(unsafe.Add(a, uint32(ar+e)))
	F = bq
	goto o
T:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if bo <= d {
		g = V
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = bp
	goto U
p:
	m.StepsLeft = b - 1
	bs = Fn10971(m, F)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		u = c
		v = d
		w = p
		x = F
		y = q
		z = e
		A = f
		B = 0
		goto a
	}
	G = bs
	goto q
r:
	at = base.B2i32(G&-3 == 0)
	if G&-3 == 0 {
		g = at
		goto b
	}
	d = d + 1
	V = at
	q = q + 2
	e = e + 4
	goto m
s:
	H = p
	goto t
u:
	au = bv
	goto v
w:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 1) != 0 {
		goto V
	}
	aF = q
W:
	h = aF
	goto x
V:
	W = 0
	by = m.G1
	if by == 2 {
		goto X
	}
	C = d
	av = W
	aw = W
Y:
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	ax = W
aa:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
	I = av
	J = aw
ac:
	bP = m.G1
	az = 0
	if base.B2i32(bP == az)|base.B2i32(ax == az) != 0 {
		goto ad
	}
	l = I
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = 1
	b3 = m.G1
	if b3 == aE {
		u = c
		v = d
		w = H
		x = g
		y = q
		z = e
		A = f
		B = aE
		goto a
	}
	aF = aD
	goto W
X:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	bE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	C = bD
	av = bE
	aw = bF
	goto Y
ag:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = J
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aD = 0
	goto c
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ax = bM
	goto aa
ab:
	ay = C >> 31
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	I = bO
	J = ay ^ C - ay
	goto ac
ad:
	Y = 1
	m.StepsLeft = b - 1
	bQ = Fn4117(m, I, Y, Y)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == Y {
		goto ag
	}
	l = bQ
	goto ae
af:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z&16384 != 0 {
		goto ah
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = J
	aB = Z
	aC = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aC
	if C < 0 {
		goto aj
	}
ak:
	aD = l
	goto c
ah:
	aA = Z&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	aB = aA
	aC = J
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(l))) = aB & -8193
	goto ak
y:
	n = H
	goto z
A:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 2) != 0 {
		goto al
	}
	aG = d
am:
	r = aG
	goto B
al:
	m.StepsLeft = b - 1
	b7 = Fn7346(m, h)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		u = c
		v = d
		w = n
		x = g
		y = h
		z = e
		A = f
		B = 2
		goto a
	}
	aG = b7
	goto am
C:
	aH = n
	goto D
E:
	aI = b9
	goto F
G:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 3) != 0 {
		goto an
	}
	ab = c
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
	aJ = ab
	goto H
an:
	m.StepsLeft = b - 1
	cc = Fn3938(m, c, 0, r)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		u = c
		v = r
		w = n
		x = g
		y = h
		z = e
		A = f
		B = 3
		goto a
	}
	ab = cc
	goto ao
ap:
	m.StepsLeft = b
	return ab
I:
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	K = cg
	goto J
K:
	m.StepsLeft = b - 1
	Fn4979(m, K, 16865594, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		u = K
		v = r
		w = n
		x = g
		y = h
		z = e
		A = f
		B = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cl = m.G0
	ac = cl - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	aQ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aQ
	cm = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	aR = Fn10743(m, cm)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto aq
	}
	N = 0
ar:
	m.G0 = ac + 16
	if N&1 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	cp = Fn9892(m, N)
	a = m.M
	b = m.StepsLeft
	aS = cp
at:
	ad = aS
	goto P
aq:
	cn = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+32)))
	N = co
	goto ar
as:
	aS = N<<8 | 14
	goto at
Q:
	D = 0
	cr = m.G1
	if cr == 2 {
		goto au
	}
	O = L
	ae = ad
	af = D
	ag = D
	ah = D
	aT = D
av:
	cC = m.G1
	if cC == 2 {
		goto aw
	}
	aU = D
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
	ai = aT
az:
	cL = m.G1
	aV = 0
	if base.B2i32(cL == aV)|base.B2i32(aU == aV) != 0 {
		goto aA
	}
	aW = O
aB:
	cO = m.G1
	if cO == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cY = m.G1
	if cY == 1 {
		u = L
		v = ad
		w = aL
		x = aM
		y = aN
		z = aO
		A = aP
		B = 5
		goto a
	}
	aY = aX
	goto R
au:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+20))
	O = cw
	ae = cx
	af = cy
	ag = cz
	ah = cA
	aT = cB
	goto av
aD:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ai
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	aX = 0
	goto d
aw:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aU = cI
	goto ax
ay:
	m.StepsLeft = b - 1
	cK = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	ai = cK
	goto az
aA:
	m.StepsLeft = b - 1
	cM = Fn4813(m, O, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aD
	}
	aW = cM
	goto aB
aC:
	aX = aW
	goto d
S:
	m.StepsLeft = b
	return aY
}
func Fn4072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, aB, aC, aD, aE, aF, b, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, f, g, p, G, H, I, J, K, L, N, O, P int32
	var Q, aT, aU, aV, aW, aX, aY, aZ, R, a0, S, T, a1, w, a2, a3 int32
	var U, a4, x, V, W, X, Y, Z, aa, ab, q, r, y, s, h, i int32
	var t, ac, j, ad, ae, a5, af, ag, z, k, l, a6, n, a7, ah, a8 int32
	var a9, A, ba, ai, aj, bb, o, ak, B, al, am, bc, an, bd, be, ao int32
	var bf, ap, aq, ar, as, at, au, C, av, u, aw, ax, bg, D, ay, E int32
	var bh, az, v, bi, aA, F, bj, bk, bl, bm, bn, bo, bp, c, bq, br int32
	var bs int32
	d = 0
	aB = m.G1
	if aB == 2 {
		goto c
	}
	f = l0
	g = l1
	p = l2
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
	N = d
	O = d
	P = d
	Q = d
d:
	aT = m.G1
	if aT == 2 {
		goto e
	}
	R = d
f:
	a0 = m.G1
	if a0 == 0 {
		goto g
	}
	X = p
	Y = G
	Z = H
	aa = I
	ab = K
	q = O
	r = P
	y = Q
h:
	s = X
	h = Y
	i = Z
	t = aa
	ac = J
	j = ab
	ad = L
	ae = N
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	z = ac
	k = ad
	l = ae
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	n = s
m:
	a7 = m.G1
	ah = 0
	if base.B2i32(a7 == ah)|base.B2i32(R == ah) != 0 {
		goto n
	}
	A = h
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	aq = n
	ar = A
	as = t
	at = k
	au = l
q:
	C = aq
	av = ar
	u = as
	aw = at
	ax = au
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	az = C
t:
	v = az
a:
	bi = m.G1
	if bi != 0 {
		goto u
	}
	aA = 6
v:
	F = aA
b:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 52
	aF = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = aG
	g = aS
	p = aH
	G = aI
	H = aK
	I = aJ
	J = aL
	K = aM
	L = aO
	N = aP
	O = aN
	P = aQ
	Q = aR
	goto d
x:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = y
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 52
	m.StepsLeft = e
	return 0
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	R = aZ
	goto f
g:
	if p != 0 {
		v = p
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = S & 8192
	if T != 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	w = a1
z:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if a2&32 != 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	U = a3
B:
	if T != 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	x = a4
D:
	if x <= 0 {
		v = w
		goto a
	}
	V = 12
	W = 0
	X = w
	Y = U
	Z = W
	aa = x
	ab = W
	q = g + V
	r = f + V
	y = f + 20
	goto h
y:
	w = f + 12
	goto z
A:
	U = g + 12
	goto B
C:
	x = int32(uint32(S)>>15) & 127
	goto D
j:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	z = af
	k = ag
	l = base.B2i32(af == ag)
	goto k
l:
	if l != 0 {
		C = s
		av = h
		u = t
		aw = k
		ax = l
		goto r
	}
	n = 0
	goto m
n:
	m.StepsLeft = e - 1
	a8 = Fn3974(m, z, k)
	a = m.M
	e = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto x
	}
	A = a8
	goto o
p:
	if A == 0 {
		F = n
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = ai & 8192
	if aj != 0 {
		goto E
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	o = bb
F:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	B = ak & 8192
	al = 0
	am = base.B2i32(B == al)
	if am == al {
		goto G
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bc
H:
	if an != o {
		F = n
		goto b
	}
	bd = base.B2i32(o < j)
	if o < j {
		v = bd
		goto a
	}
	if aj == 0 {
		goto I
	}
	ao = r
J:
	if B != 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ap = bf
L:
	aq = ao + i
	ar = ap + i
	as = o
	at = B
	au = am
	goto q
E:
	o = int32(uint32(ai)>>15) & 127
	goto F
G:
	an = int32(uint32(ak)>>15) & 127
	goto H
I:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = be
	goto J
K:
	ap = q
	goto L
s:
	D = 4
	ay = C + D
	E = j + 1
	bh = base.B2i32(E < u)
	if E < u {
		s = ay
		h = av + D
		i = i + D
		t = u
		ac = bh
		j = E
		ad = aw
		ae = ax
		goto i
	}
	az = ay
	goto t
u:
	aA = v
	goto v
w:
	m.StepsLeft = e
	return F
}
func Fn4091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, be, bf, bg, bh, bi, h, bj, bk, bl, bm, bn, bo, v, d, ar int32
	var as, V, w, bp, bq, br, bs, bt, bu, bv, l, bw, at, bx, W, x int32
	var c, y, by, X, z, au, av, bz, aw, ax, ay, az, n, A, Y, Z int32
	var bA, bB, aA, bC, bD, aB, B, bE, aC, bF, aD, aE, e, C, i, o int32
	var bG, aa, bH, D, bI, aF, aG, bJ, ab, bK, bL, bM, bN, bO, ac, bP int32
	var bQ, bR, p, aH, aI, bS, bT, bU, bV, bW, bX, bY, aJ, bZ, aK, b0 int32
	var E, F, b1, aL, ad, b2, b3, f, b4, ae, aM, b5, aN, aO, b6, b7 int32
	var b8, b9, ca, cb, af, cc, cd, ce, aP, aQ, cf, aR, aS, ag, cg, ah int32
	var aT, aU, aV, aW, aX, j, aY, q, r, G, aZ, ch, ai, s, ci, H int32
	var cj, aj, ck, cl, cm, cn, co, ak, cp, cq, cr, t, a0, a1, cs, ct int32
	var cu, cv, cw, cx, cy, a2, cz, a3, cA, I, J, cB, a4, al, cC, cD int32
	var g, cE, am, a5, cF, a6, a7, cG, cH, cI, cJ, cK, cL, an, cM, cN int32
	var cO, a8, cP, a9, ao, cQ, K, ap, cR, cS, cT, L, cU, aq, cV, cW int32
	var ba, bb, bc, cX, bd, N, cY, O, P, Q, R, S, T, U, cZ, c0 int32
	var c1, c2, c3, c4, k, c5, c6, c7 int32
	u = 0
	be = m.G1
	if be == 2 {
		goto f
	}
	v = l0
	d = l1
	ar = l2
	as = u
	V = u
	w = u
g:
	bp = m.G1
	if bp == 2 {
		goto h
	}
	l = u
i:
	bw = m.G1
	if bw == 0 {
		goto j
	}
	x = v
	c = ar
	y = as
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	n = x
	A = d
	Y = y
	Z = V
m:
	bA = m.G1
	if bA|A == 0 {
		B = n >> 1
		goto n
	}
	bB = m.G1
	aA = 0
	if base.B2i32(bB == aA)|base.B2i32(l == aA) != 0 {
		goto o
	}
	aB = n
p:
	B = aB
n:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	aD = A
	aE = Y
r:
	e = B
	C = aD
	i = aE
	o = Z
b:
	bG = m.G1
	if bG != 0 {
		goto s
	}
	aa = base.B2i32(e <= 0)
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	D = aa
v:
	bI = m.G1
	if bI|D == 0 {
		goto w
	}
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aR = i
y:
	aS = D
	ag = aR
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	aU = e
	aV = aS
	aW = c
	aX = o
B:
	j = aU
	aY = aV
	q = aW
	r = ag
	G = aX
	aZ = w
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = m.G1
	if ch == 0 {
		goto D
	}
	ai = aY
	s = aZ
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	H = ai
G:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	a9 = H
I:
	ao = a9
J:
	cQ = m.G1
	if cQ == 0 {
		goto K
	}
	K = j
	ap = q
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
	L = r
N:
	cU = m.G1
	if cU == 0 {
		goto O
	}
P:
	cW = m.G1
	if cW == 0 {
		N = L
		goto c
	}
	ba = K
	bb = L
Q:
	if ba != 0 {
		goto R
	}
	bc = 3
S:
	cX = m.G1
	if cX != 0 {
		goto T
	}
	bd = bc
U:
	N = bd
c:
	cY = m.G1
	if cY == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = bj
	d = bo
	ar = bk
	as = bl
	V = bm
	w = bn
	goto g
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = U
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 24
	m.StepsLeft = b
	return 0
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	l = bv
	goto i
j:
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if at&8192 != 0 {
		goto W
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v+12)))
	W = bx
X:
	x = W
	c = W
	y = base.B2i32(d == 0)
	goto k
W:
	W = int32(uint32(at)>>15) & 127
	goto X
l:
	if y != 0 {
		e = x
		C = d
		i = y
		o = V
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	z = X & 8192
	if z == 0 {
		goto Y
	}
	aw = base.B2i32(X&4161536 == 0)
	if X&4161536 == 0 {
		e = c
		C = d
		i = aw
		o = z
		goto b
	}
	ax = aw
	ay = d + 12
Z:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	n = az
	A = base.B2i32(az&1 == 0)
	Y = ax
	Z = z
	goto m
Y:
	au = *(*int32)(unsafe.Add(a, uint32(d+12)))
	av = base.B2i32(au <= 0)
	if au <= 0 {
		e = x
		C = d
		i = av
		o = z
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ax = av
	ay = bz
	goto Z
o:
	m.StepsLeft = b - 1
	bC = Fn7346(m, n)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		O = n
		P = A
		Q = c
		R = Y
		S = Z
		T = w
		U = 0
		goto a
	}
	aB = bC
	goto p
q:
	aC = 1
	bF = base.B2i32(c < B)
	if c < B {
		N = aC
		goto c
	}
	aD = bF
	aE = aC
	goto r
s:
	aa = C
	goto t
u:
	if aa != 0 {
		ba = e
		bb = i
		goto Q
	}
	D = base.B2i32(c+1073741824 < 0)
	goto v
w:
	aF = 1
	aG = c << (uint(aF) % 32)
	aS = aG
	ag = aG | aF
	goto z
x:
	ab = 0
	bK = m.G1
	if bK == 2 {
		goto aa
	}
	p = c
	aH = ab
	aI = ab
ab:
	bS = m.G1
	if bS == 2 {
		goto ac
	}
	aJ = ab
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	E = aH
	F = aI
af:
	b1 = m.G1
	aL = 0
	if base.B2i32(b1 == aL)|base.B2i32(aJ == aL) != 0 {
		goto ag
	}
	f = E
ah:
	b4 = m.G1
	if b4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = 1
	cf = m.G1
	if cf == aQ {
		O = e
		P = D
		Q = c
		R = i
		S = o
		T = w
		U = aQ
		goto a
	}
	aR = aP
	goto y
aa:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	p = bP
	aH = bQ
	aI = bR
	goto ab
aj:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(af))) = p
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = F
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aP = 0
	goto d
ac:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aJ = bY
	goto ad
ae:
	aK = p >> 31
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	E = b0
	F = aK ^ p - aK
	goto af
ag:
	ad = 1
	m.StepsLeft = b - 1
	b2 = Fn4117(m, E, ad, ad)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == ad {
		goto aj
	}
	f = b2
	goto ah
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae&16384 != 0 {
		goto ak
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = F
	aN = ae
	aO = 1
al:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aO
	if p < 0 {
		goto am
	}
an:
	aP = f
	goto d
ak:
	aM = ae&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	aN = aM
	aO = F
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(f))) = aN & -8193
	goto an
A:
	if e == 1 {
		N = ag
		goto c
	}
	ah = 1
	aT = c << (uint(ah) % 32)
	aU = c + 1073741823
	aV = aT
	aW = aT - ah
	aX = e + ah
	goto B
D:
	ai = q
	s = base.B2i32(0 <= j)
	goto E
F:
	if s != 0 {
		ao = ai
		goto J
	}
	H = j - 1073741824
	goto G
H:
	aj = 0
	ck = m.G1
	if ck == 2 {
		goto ao
	}
	t = H
	a0 = aj
	a1 = aj
ap:
	cs = m.G1
	if cs == 2 {
		goto aq
	}
	a2 = aj
ar:
	cz = m.G1
	if cz == 0 {
		goto as
	}
	I = a0
	J = a1
at:
	cB = m.G1
	a4 = 0
	if base.B2i32(cB == a4)|base.B2i32(a2 == a4) != 0 {
		goto au
	}
	g = I
av:
	cE = m.G1
	if cE == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		O = j
		P = H
		Q = q
		R = r
		S = G
		T = s
		U = 2
		goto a
	}
	a9 = a8
	goto I
ao:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	t = cp
	a0 = cq
	a1 = cr
	goto ap
ax:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = J
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	a8 = 0
	goto e
aq:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a2 = cy
	goto ar
as:
	a3 = t >> 31
	cA = *(*int32)(unsafe.Add(a, _consts[2]))
	I = cA
	J = a3 ^ t - a3
	goto at
au:
	al = 1
	m.StepsLeft = b - 1
	cC = Fn4117(m, I, al, al)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == al {
		goto ax
	}
	g = cC
	goto av
aw:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am&16384 != 0 {
		goto ay
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = J
	a6 = am
	a7 = 1
az:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a7
	if t < 0 {
		goto aA
	}
aB:
	a8 = g
	goto e
ay:
	a5 = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	a6 = a5
	a7 = J
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 & -8193
	goto aB
K:
	K = j - 1
	ap = q - 2
	goto L
M:
	m.StepsLeft = b - 1
	cS = Fn7358(m, r, ao)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		O = K
		P = ao
		Q = ap
		R = r
		S = G
		T = s
		U = 3
		goto a
	}
	L = cS
	goto N
O:
	aq = G - 1
	cV = base.B2i32(2 < uint32(aq))
	if 2 < uint32(aq) {
		j = K
		aY = cV
		q = ap
		r = L
		G = aq
		aZ = s
		goto C
	}
	goto P
R:
	bc = 1
	goto S
T:
	bd = bb
	goto U
V:
	m.StepsLeft = b
	return N
}
func Fn4194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a9, ba, bb, bc, bd, i, be, bf, bg, bh, bi, bj, bk, j, c int32
	var q, an, ao, ap, aq, bl, bm, bn, bo, bp, bq, br, v, bs, ar, as int32
	var at, au, av, aw, w, r, s, J, bt, t, bu, ax, bv, ay, bw, bx int32
	var K, by, x, bz, bA, az, bB, L, bC, h, aA, bD, aB, bE, N, aC int32
	var aD, bF, y, bG, z, O, bH, bI, bJ, o, bK, aE, bL, bM, e, p int32
	var aF, bN, bO, A, P, aG, bP, bQ, B, Q, R, d, S, f, k, C int32
	var D, E, aH, T, U, V, aI, W, aJ, X, Y, Z, aK, aL, u, aM int32
	var aN, g, aa, aO, aP, ab, ac, bR, aQ, aR, ad, aS, ae, aT, af, F int32
	var G, bS, ag, bT, aU, bU, aV, bV, aW, aX, H, aY, ah, ai, aj, ak int32
	var bW, bX, bY, bZ, b0, b1, l, b2, b3, b4 int32
	var al, aZ, b5, b6, a0, b7, b8, a1, a2, am, a3, b9, ca, a4, I, a5 int64
	var cb, a6, a7, a8 int64
	n = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	j = l0
	c = l1
	q = l2
	an = n
	ao = n
	ap = n
	aq = n
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	v = n
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	aw = n
	w = an
	r = ao
	s = ap
	J = aq
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	t = q
n:
	bu = m.G1
	if t != 0 {
		goto o
	}
	ax = 1
p:
	if ax != 0 {
		goto q
	}
	x = j
r:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
	L = x
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	h = L
	aA = t
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	z = aA
	O = r
x:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(v == 2) != 0 {
		goto y
	}
	o = z
z:
	bK = m.G1
	if bK == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 28
	bd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = be
	c = bf
	q = bg
	an = bk
	ao = bh
	ap = bi
	aq = bj
	goto h
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ak
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 28
	m.StepsLeft = b
	return 0
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	v = br
	goto j
k:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = 13
	at = int32(uint32(ar)>>(uint(as)%32)) & 1
	au = base.B2i32(at == q)
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = base.B2i32(au == int32(uint32(av&8192)>>(uint(as)%32)))
	w = ar
	r = at
	s = av
	J = au
	goto l
m:
	if aw != 0 {
		h = j
		aA = q
		goto v
	}
	t = base.B2i32(q != r)
	goto n
o:
	ax = bu
	goto p
q:
	bv = m.G1
	ay = 0
	if base.B2i32(bv == ay)|base.B2i32(v == ay) != 0 {
		goto B
	}
	K = j
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	x = K
	goto r
B:
	m.StepsLeft = b - 1
	bw = Fn4195(m, c, j)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ah = j
		ai = t
		aj = r
		ak = 0
		goto b
	}
	K = bw
	goto C
D:
	m.StepsLeft = b
	return K
s:
	m.StepsLeft = b - 1
	bA = Fn4195(m, x, c)
	a = m.M
	b = m.StepsLeft
	az = 1
	bB = m.G1
	if bB == az {
		ah = x
		ai = t
		aj = r
		ak = az
		goto b
	}
	L = bA
	goto t
u:
	m.StepsLeft = b
	return L
w:
	aB = s & 16384
	if aB == 0 {
		goto E
	}
	N = int32(uint32(s)>>15) & 511
F:
	if w&16384 == 0 {
		goto G
	}
	aD = int32(uint32(w)>>15) & 511
	if uint32(N) <= uint32(aD) {
		y = aD
		goto c
	}
H:
	if aB == 0 {
		goto I
	}
	y = int32(uint32(s)>>15) & 511
c:
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	z = y + 1
	O = bG
	goto x
E:
	bE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	N = bE
	goto F
G:
	aC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(aC) < uint32(N) {
		goto H
	}
	y = aC
	goto c
I:
	bF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	y = bF
	goto c
y:
	m.StepsLeft = b - 1
	bI = Fn4117(m, O, z, J)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		ah = h
		ai = z
		aj = O
		ak = 2
		goto b
	}
	o = bI
	goto z
A:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if aE&16384 == 0 {
		goto J
	}
	e = o + 12
	p = int32(uint32(aE)>>15) & 511
K:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if aF&16384 == 0 {
		goto L
	}
	A = int32(uint32(aF)>>15) & 511
	P = h + 12
M:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&16384 == 0 {
		goto N
	}
	B = int32(uint32(aG)>>15) & 511
	Q = c + 12
O:
	R = 0
	if uint32(A) <= uint32(B) {
		goto P
	}
	d = A
	S = Q
	f = B
	k = P
Q:
	al = base.I64_extend_i32_u(R)
	if f == 0 {
		I = al
		goto e
	}
	if f != 1 {
		goto R
	}
	a3 = al
	aI = R
S:
	W = aI << 2
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(W+k))))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(S+W))))
	a4 = b9 + (a3 + ca)
	*(*uint32)(unsafe.Add(a, uint32(e+W))) = uint32(a4)
	I = int64(uint64(a4) >> 32)
e:
	if uint32(f) < uint32(d) {
		goto T
	}
	u = f
	a8 = I
U:
	if uint32(u) < uint32(p) {
		goto V
	}
a:
	m.StepsLeft = b
	return o
J:
	bL = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(o+12)))
	e = bL
	p = bM
	goto K
L:
	bN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(h+16)))
	A = bN
	P = bO
	goto M
N:
	bP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = bP
	Q = bQ
	goto O
P:
	d = B
	S = P
	f = A
	k = Q
	goto Q
R:
	C = S
	D = e
	E = k
	aZ = al
	aH = R
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	a0 = b5 + (aZ + b6)
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(a0)
	T = 4
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(E+T))))
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(C+T))))
	a1 = 32
	a2 = b7 + (b8 + int64(uint64(a0)>>(uint(a1)%64)))
	*(*uint32)(unsafe.Add(a, uint32(D+T))) = uint32(a2)
	am = int64(uint64(a2) >> (uint(a1) % 64))
	U = 8
	V = aH + 2
	if f&-2 != V {
		C = C + U
		D = D + U
		E = E + U
		aZ = am
		aH = V
		goto W
	}
	if f&1 == 0 {
		I = am
		goto e
	}
	a3 = am
	aI = V
	goto S
d:
	if base.B2i32(e == k)&base.B2i32(p == d) != 0 {
		goto a
	}
	if uint32(g) < uint32(d) {
		goto X
	}
	H = g
Y:
	if uint32(p) <= uint32(H) {
		goto a
	}
	aY = (p - H) << 2
	if aY == 0 {
		goto a
	}
	base.MemoryFill(m, e+H<<2, int32(0), aY)
	goto a
T:
	aJ = f << 2
	X = k + aJ
	Y = e + aJ
	Z = f
	a5 = I
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5 == 0 {
		g = Z
		goto d
	}
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	a6 = cb + 1
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(a6)
	aK = 4
	a7 = int64(uint64(a6) >> 32)
	aL = Z + 1
	if d != aL {
		X = X + aK
		Y = Y + aK
		Z = aL
		a5 = a7
		goto Z
	}
	u = d
	a8 = a7
	goto U
V:
	if a8 == 0 {
		g = u
		goto d
	}
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(e+u<<2))) = aM
	aN = u + aM
	if aN != p {
		g = aN
		goto d
	}
	goto a
X:
	aa = (d - g) & 3
	if aa != 0 {
		goto aa
	}
	ad = g
ab:
	if uint32(g-d) <= 4294967292 {
		goto ac
	}
f:
	H = d
	goto Y
aa:
	aO = g << 2
	aP = aa
	ab = k + aO
	ac = e + aO
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bR
	aQ = 4
	aR = aP - 1
	if aR != 0 {
		aP = aR
		ab = ab + aQ
		ac = ac + aQ
		goto ad
	}
	ad = aa + g
	goto ab
ac:
	aS = ad << 2
	ae = e
	aT = d - ad
	af = k
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = ae + aS
	G = aS + af
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	ag = 4
	bT = *(*int32)(unsafe.Add(a, uint32(G+ag)))
	*(*int32)(unsafe.Add(a, uint32(F+ag))) = bT
	aU = 8
	bU = *(*int32)(unsafe.Add(a, uint32(G+aU)))
	*(*int32)(unsafe.Add(a, uint32(F+aU))) = bU
	aV = 12
	bV = *(*int32)(unsafe.Add(a, uint32(G+aV)))
	*(*int32)(unsafe.Add(a, uint32(F+aV))) = bV
	aW = 16
	aX = aT - ag
	if aX != 0 {
		ae = ae + aW
		aT = aX
		af = af + aW
		goto ae
	}
	goto f
	goto f
}
func Fn4198(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, e, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var c, d, ad, ae, C, D, E, F, t, aW, aX, aY, aZ, a0, a1, a2 int32
	var u, a3, a4, G, v, j, a5, af, a6, ag, a7, a8, X, a9, ah, ba int32
	var H, bb, w, x, bc, y, Y, bd, I, Z, z, A, l, B, be, bf int32
	var ai, bg, n, bh, bi, bj, aj, bk, bl, ak, bm, bn, al, J, K, L int32
	var bo, am, bp, bq, br, bs, bt, o, bu, bv, bw, bx, by, bz, p, q int32
	var k, f, r, i, bA, bB, bC, bD, bE, bF, bG, N, bH, an, bI, bJ int32
	var ao, bK, bL, bM, bN, ap, bO, bP, bQ, aq, bR, aa, bS, bT, bU, bV int32
	var bW, bX, s, bY, bZ, b0, b1, b2, ar, b3, as, at, au, ab, av, aw int32
	var ax, ay, az, b4, aA, aB, aC, aD, aE, aF, aG, aH, b5, b6, ac, b7 int32
	var b8, b9, O, P, Q, R, S, T, U, V, W, ca, cb, cc, cd, ce int32
	var cf, g, cg, ch, ci int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	c = l0
	d = l1
	ad = h
	ae = h
	C = h
	D = h
	E = h
	F = h
	t = h
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	u = h
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	v = ad
	j = ae
j:
	a5 = m.G1
	if v != 0 {
		goto k
	}
	af = 1
l:
	if af != 0 {
		goto m
	}
	ah = v
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	I = ah
	Z = C
	z = D
	A = E
	l = F
	B = t
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(u == 1) != 0 {
		goto q
	}
	n = I
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	J = c
	K = d
	L = Z
t:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(u == 2) != 0 {
		goto u
	}
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	as = J
x:
	at = as
	au = K
	ab = n
	av = L
	aw = z
	ax = A
	ay = l
	az = B
y:
	b4 = m.G1
	if b4 == 0 {
		goto z
	}
	aA = at
	aB = au
	aC = ab
	aD = av
	aE = aw
	aF = ax
	aG = ay
	aH = az
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	ac = aA
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(u == 3) != 0 {
		goto D
	}
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 36
	aM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aN
	d = aV
	ad = aO
	ae = aP
	C = aQ
	D = aR
	E = aS
	F = aT
	t = aU
	goto f
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = W
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = V
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 36
	m.StepsLeft = b
	return 0
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	u = a2
	goto h
i:
	a4 = m.G0
	G = a4 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	v = base.B2i32(c != d)
	j = G
	goto j
k:
	af = a5
	goto l
m:
	a6 = m.G1
	ag = 0
	if base.B2i32(a6 == ag)|base.B2i32(u == ag) != 0 {
		goto G
	}
	X = v
H:
	a9 = m.G1
	if a9 == 0 {
		at = c
		au = d
		ab = X
		av = C
		aw = D
		ax = E
		ay = F
		az = t
		goto y
	}
	ah = X
	goto n
G:
	m.StepsLeft = b - 1
	a7 = Fn4199(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		O = c
		P = d
		Q = v
		R = C
		S = D
		T = E
		U = F
		V = t
		W = 0
		goto b
	}
	X = a7
	goto H
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&16384 == 0 {
		goto I
	}
	w = int32(uint32(H)>>15) & 511
J:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&16384 == 0 {
		goto K
	}
	y = int32(uint32(x)>>15) & 511
L:
	Y = w + y
	if base.B2i32(y < 0) != base.B2i32(Y < w) {
		aA = c
		aB = d
		aC = H
		aD = x
		aE = w
		aF = y
		aG = Y
		aH = t
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	I = int32(uint32(H^x^-1)>>13) & 1
	Z = x
	z = w
	A = y
	l = Y
	B = bd
	goto p
I:
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = bb
	goto J
K:
	bc = *(*int32)(unsafe.Add(a, uint32(d+12)))
	y = bc
	goto L
q:
	m.StepsLeft = b - 1
	bf = Fn4117(m, B, l, I)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bg = m.G1
	if bg == ai {
		O = c
		P = d
		Q = I
		R = Z
		S = z
		T = A
		U = l
		V = B
		W = ai
		goto b
	}
	n = bf
	goto r
s:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bi&64 != 0 {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aj = bj
N:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bk&64 != 0 {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ak = bl
P:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if bm&64 != 0 {
		goto Q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n+16)))
	al = bn
R:
	J = aj
	K = ak
	L = al
	goto t
M:
	aj = c + 12
	goto N
O:
	ak = d + 12
	goto P
Q:
	al = n + 12
	goto R
u:
	am = 0
	bp = m.G1
	if bp == 2 {
		goto S
	}
	p = L
	q = l
	k = J
	f = z
	r = K
	i = A
T:
	bA = m.G1
	if bA == 2 {
		goto U
	}
	N = am
V:
	bH = m.G1
	if bH != 0 {
		goto W
	}
	an = base.B2i32(uint32(i) < uint32(f))
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
Z:
	bJ = m.G1
	ao = 0
	if base.B2i32(bJ == ao)|base.B2i32(N == ao) != 0 {
		goto aa
	}
ab:
	bL = m.G1
	if bL == 0 {
		goto a
	}
ac:
	bM = m.G1
	if base.B2i32(bM == 0)&base.B2i32(69 < uint32(i)) != 0 {
		goto d
	}
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(N == 1) != 0 {
		goto ad
	}
ae:
	bP = m.G1
	if bP == 0 {
		goto a
	}
d:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(N == 2) != 0 {
		goto af
	}
a:
	b1 = m.G1
	if b1 == 1 {
		O = J
		P = K
		Q = n
		R = L
		S = z
		T = A
		U = l
		V = B
		W = 2
		goto b
	}
	goto v
S:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	by = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+20))
	p = bu
	q = bv
	k = bw
	f = bx
	r = by
	i = bz
	goto T
c:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aa
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = i
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	goto a
U:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	N = bG
	goto V
W:
	an = am
	goto X
Y:
	if an != 0 {
		goto ac
	}
	if 69 < uint32(f) {
		goto d
	}
	if k != r {
		goto ag
	}
	if f == i {
		m.StepsLeft = b - 1
		Fn4118(m, p, q, k, f)
		a = m.M
		b = m.StepsLeft
		goto a
	}
ag:
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4228(m, p, q, k, f, r, i)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aa = 0
		goto c
	}
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn4228(m, p, q, r, i, k, f)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bO = m.G1
	if bO == ap {
		aa = ap
		goto c
	}
	goto ae
af:
	aq = 0
	m.StepsLeft = b - 1
	Fn4119(m, p, q, k, f, r, i, aq, aq)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aa = 2
		goto c
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 12
	ar = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ar
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = b3
	goto x
z:
	m.G0 = j + 16
	m.StepsLeft = b
	return ab
B:
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = b6
	goto C
D:
	m.StepsLeft = b - 1
	Fn4979(m, ac, 16783381, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		O = ac
		P = aB
		Q = aC
		R = aD
		S = aE
		T = aF
		U = aG
		V = aH
		W = 3
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, j, c, g int32
	var k, J, K, am, an, ao, ap, aq, ar, as, l, at, au, z, o, h int32
	var av, L, aw, ax, N, ay, A, O, az, p, q, r, P, aA, Q, R int32
	var aB, S, T, B, C, D, aC, U, E, s, F, aD, aE, aF, t, n int32
	var aG, u, aH, aI, d, aJ, V, aK, aL, aM, aN, G, aO, W, X, aP int32
	var aQ, H, aR, Y, aS, aT, I, aU, e, aV, aW, Z, aa, aX, aY, v int32
	var w, x, aZ, a0, a1, a2, a3, a4, i, a5, a6, a7 int32
	y = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	j = l0
	c = l1
	g = l2
	k = l3
	J = y
	K = y
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	l = y
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	o = J
	h = K
j:
	av = m.G1
	L = 0
	if base.B2i32(av == L)|base.B2i32(l == L) != 0 {
		goto k
	}
l:
	ax = m.G1
	if ax == 0 {
		goto m
	}
	A = j
	O = o
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	s = A
	F = O
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	t = s
	n = F
r:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	d = t
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
v:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	G = d
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
z:
	W = G
	X = n
A:
	aP = m.G1
	if aP == 0 {
		goto B
	}
	H = W
C:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
	I = c
E:
	aU = m.G1
	if aU == 0 {
		aa = I
		goto F
	}
	e = I
a:
	aV = m.G1
	if aV == 0 {
		goto G
	}
	Z = e
H:
	aa = Z
F:
	aX = m.G1
	if aX == 0 {
		goto I
	}
c:
	aY = m.G1
	if aY == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ag
	c = al
	g = ah
	k = ai
	J = aj
	K = ak
	goto f
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = x
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	m.StepsLeft = b
	return
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	l = as
	goto h
i:
	au = m.G0
	z = au - 16
	m.G0 = z
	o = z + 12
	h = z
	goto j
k:
	m.StepsLeft = b - 1
	Fn4205(m, j, c, g, o)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		v = j
		w = o
		x = 0
		goto b
	}
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	A = base.B2i32((N^ay)&8192 == 0)
	O = N
	goto n
o:
	if A != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q&16384 == 0 {
		goto L
	}
	Q = q & 16744448
	if Q == 0 {
		e = c
		goto a
	}
	R = p + 12
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	if aB != 0 {
		E = q
		goto d
	}
	if Q == 32768 {
		e = c
		goto a
	}
	S = int32(uint32(q)>>15) & 511
	if S == 0 {
		e = c
		goto a
	}
	T = R
	B = S
M:
	C = B<<2 + T - 4
	D = B
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if aC != 0 {
		E = D
		goto d
	}
	U = D - 1
	if U != 0 {
		C = C - 4
		D = U
		goto N
	}
	e = c
	goto a
d:
	s = base.B2i32(g == 0)
	F = E
	goto p
L:
	r = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if r == 0 {
		e = c
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(p+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if aA != 0 {
		E = r
		goto d
	}
	if r != 1 {
		T = P
		B = r
		goto M
	}
	e = c
	goto a
q:
	if s != 0 {
		W = s
		X = F
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	t = aF
	n = aE
	goto r
s:
	u = 1
	m.StepsLeft = b - 1
	aH = Fn4117(m, t, u, u)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == u {
		v = t
		w = n
		x = u
		goto b
	}
	d = aH
	goto t
u:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V&16384 != 0 {
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 1
P:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 1
	goto v
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = V&-16744449 | 32768
	goto P
w:
	m.StepsLeft = b - 1
	aM = Fn4194(m, n, d, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		v = d
		w = n
		x = 2
		goto b
	}
	G = aM
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	goto z
B:
	if k == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = aQ
	goto C
D:
	Y = 1
	m.StepsLeft = b - 1
	aS = Fn4194(m, H, c, Y)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == Y {
		v = H
		w = X
		x = 3
		goto b
	}
	I = aS
	goto E
G:
	if k == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = aW
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	goto c
J:
	m.G0 = h + 16
	goto K
}
func Fn4314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aW, aX, aY, aZ, a0, z, a1, a2, a3, a4, c, e, ae, o, a5 int32
	var a6, a7, a8, a9, ba, bb, f, bc, q, bd, r, af, K, be, ag, ah int32
	var ai, L, A, s, bf, aj, ak, bg, bh, d, bi, t, bj, B, bk, bl int32
	var bm, bn, bo, N, bp, bq, br, g, O, P, bs, bt, bu, bv, bw, bx int32
	var by, Q, bz, al, bA, bB, h, bC, R, bD, S, am, an, ao, ap, aq int32
	var ar, as, at, C, au, bE, T, bF, bG, av, bH, bI, aw, ax, ay, az int32
	var bJ, bK, bL, bM, bN, bO, U, bP, bQ, bR, aA, aB, bS, u, bT, bU int32
	var aC, bV, bW, aD, bX, aE, bY, bZ, D, b0, b1, aF, b2, aG, p, E int32
	var b3, b4, F, b5, aH, b6, v, w, x, b7, aI, aJ, b8, b9, ca, cb int32
	var cc, V, cd, ce, cf, y, W, aK, cg, ch, ci, cj, ck, cl, cm, X int32
	var cn, co, G, aL, cp, aM, aN, cq, cr, cs, ct, Y, cu, aO, cv, cw int32
	var aP, aQ, cx, cy, cz, cA, cB, cC, Z, cD, cE, cF, cG, cH, aa, ab int32
	var ac, cI, cJ, H, cK, cL, cM, aR, aS, aT, aU, cN, cO, ad, cP, cQ int32
	var cR, i, j, k, l, n, cS, cT, cU, cV, cW, cX, I, cY, cZ, c0 int32
	var aV int64
	J = 0
	aW = m.G1
	if aW == 2 {
		goto h
	}
	c = l0
	e = l1
	ae = J
	o = J
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	f = J
k:
	bc = m.G1
	if bc != 0 {
		goto l
	}
	q = base.B2i32(c == 0)
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	L = e
	A = q
	s = o
o:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(f == aj) != 0 {
		goto p
	}
	d = A
q:
	bi = m.G1
	if bi != 0 {
		goto r
	}
	t = d + 32
s:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	u = s
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	aD = t
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	D = aD
A:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	E = D
C:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	F = E
b:
	b5 = m.G1
	if b5 == 0 {
		goto F
	}
	v = F
	w = d
	x = u
c:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	cH = m.G1
	if cH == 0 {
		goto I
	}
	aa = v
	ab = w
	ac = x
J:
	cI = m.G1
	if cI == 0 {
		goto K
	}
	H = c
L:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cM = m.G1
	if cM == 0 {
		goto O
	}
	aR = H
	aS = aa
	aT = ab
	aU = ac
P:
	cN = m.G1
	if cN == 0 {
		goto Q
	}
	ad = aR
R:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 6) != 0 {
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
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = a1
	e = a4
	ae = a2
	o = a3
	goto i
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = n
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	m.StepsLeft = b
	return 0
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = bb
	goto k
l:
	q = ae
	goto m
n:
	if q != 0 {
		v = e
		w = q
		x = o
		goto c
	}
	if c&3 != 0 {
		v = e
		w = q
		x = o
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 != 2 {
		v = e
		w = r
		x = o
		goto c
	}
	af = 8194
	if r&af == af {
		aa = e
		ab = r
		ac = o
		goto J
	}
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	if K == c {
		aR = c
		aS = e
		aT = r
		aU = K
		goto P
	}
	if e != 0 {
		goto V
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	ag = be & 32
	ah = ag
	ai = int32(uint32(ag) >> 5)
W:
	L = ah
	A = ai
	s = K
	goto o
V:
	ah = e
	ai = 1
	goto W
p:
	ak = 0
	m.StepsLeft = b - 1
	bg = Fn4311(m, 2, s, ak, A)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		i = c
		j = L
		k = A
		l = s
		n = ak
		goto a
	}
	d = bg
	goto q
r:
	t = L
	goto s
t:
	B = 0
	bk = m.G1
	if bk == 2 {
		goto X
	}
	g = B
	O = B
	P = B
Y:
	bs = m.G1
	if bs == 2 {
		goto Z
	}
	Q = B
aa:
	bz = m.G1
	al = 0
	if base.B2i32(bz == al)|base.B2i32(Q == al) != 0 {
		goto ab
	}
	h = P
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
	R = O
ae:
	bD = m.G1
	if bD == 0 {
		goto af
	}
	C = g
	au = R
ag:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(Q == 1) != 0 {
		goto ah
	}
	av = C
ai:
	bH = m.G1
	if bH == 0 {
		goto aj
	}
d:
	bI = m.G1
	if bI == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	bS = m.G1
	if bS == aB {
		i = c
		j = t
		k = d
		l = s
		n = aB
		goto a
	}
	u = aA
	goto u
X:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	br = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = bp
	O = br
	P = bq
	goto Y
f:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = az
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ay
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	aA = 0
	goto e
Z:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	Q = by
	goto aa
ab:
	m.StepsLeft = b - 1
	bA = Fn5715(m, 16)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aw = g
		ax = O
		ay = P
		az = 0
		goto f
	}
	h = bA
	goto ac
ad:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(h))) = aV
	R = base.B2i32(g <= 0)
	goto ae
af:
	if R != 0 {
		goto d
	}
	S = 2
	am = 3
	an = int32(uint32(g) >> (uint(am) % 32))
	ao = an | int32(uint32(int32(uint32(g)>>(uint(S)%32))|g|an)>>(uint(S)%32))
	ap = 4
	aq = ao | int32(uint32(ao)>>(uint(ap)%32))
	ar = aq | int32(uint32(aq)>>8)
	as = int32(uint32(ar) >> 16)
	at = (ar|as)<<(uint(S)%32) + ap
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	C = at << (uint(am) % 32)
	au = as
	goto ag
ah:
	T = 1
	m.StepsLeft = b - 1
	bF = Fn5554(m, T, C)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == T {
		aw = C
		ax = au
		ay = h
		az = T
		goto f
	}
	av = bF
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = av
	goto d
ak:
	aA = h
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	goto w
x:
	aC = 1
	m.StepsLeft = b - 1
	bV = Fn4309(m, d, c, aC)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == aC {
		i = c
		j = t
		k = d
		l = u
		n = 2
		goto a
	}
	aD = bV
	goto y
z:
	aE = 68
	bY = *(*int32)(unsafe.Add(a, uint32(c+aE)))
	*(*int32)(unsafe.Add(a, uint32(d+aE))) = bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	D = base.B2i32(bZ&32 == 0)
	goto A
B:
	if D != 0 {
		F = D
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1&65536 != 0 {
		goto al
	}
	aF = 96
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2&65536 != 0 {
		goto an
	}
	aG = 96
ao:
	p = *(*int32)(unsafe.Add(a, uint32(aG+c)))
	*(*int32)(unsafe.Add(a, uint32(d+aF))) = p
	if p == 0 {
		F = p
		goto b
	}
	if p&3 != 0 {
		F = p
		goto b
	}
	E = p
	goto C
al:
	aF = 104
	goto am
an:
	aG = 104
	goto ao
D:
	m.StepsLeft = b - 1
	Fn5546(m, d, E)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = c
		j = E
		k = d
		l = u
		n = 3
		goto a
	}
	goto E
F:
	aH = 90
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aH))))
	*(*uint8)(unsafe.Add(a, uint32(d+aH))) = uint8(b6)
	m.StepsLeft = b
	return d
G:
	aI = 2
	aJ = 0
	b8 = m.G1
	if b8 == aI {
		goto ap
	}
	y = c
	W = aI
	aK = aJ
aq:
	cg = m.G1
	if cg == 2 {
		goto ar
	}
	X = aJ
as:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto at
	}
	G = base.B2i32(y != 10)
au:
	if G != 0 {
		goto av
	}
	aL = 1
aw:
	if aL != 0 {
		goto ax
	}
ay:
	cs = m.G1
	if cs == 0 {
		goto az
	}
	Y = G
aA:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(X == 1) != 0 {
		goto aB
	}
aC:
	cw = m.G1
	if cw == 0 {
		goto aD
	}
aE:
	cG = m.G1
	if cG == 1 {
		i = c
		j = v
		k = w
		l = x
		n = 4
		goto a
	}
	goto H
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	ce = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(V)+8))
	y = cd
	W = ce
	aK = cf
	goto aq
g:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aQ
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = y
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aP
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	goto aE
ar:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	X = cm
	goto as
at:
	G = aK
	goto au
av:
	aL = cn
	goto aw
ax:
	cp = m.G1
	aM = 0
	if base.B2i32(cp == aM)|base.B2i32(X == aM) != 0 {
		goto aF
	}
aG:
	cr = m.G1
	if cr == 0 {
		goto aH
	}
	goto ay
aF:
	aN = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16891836, aN)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		aP = G
		aQ = aN
		goto g
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	ct = Fn5023(m, y)
	a = m.M
	b = m.StepsLeft
	Y = ct
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5022(m, y, Y, W)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cv = m.G1
	if cv == aO {
		aP = Y
		aQ = aO
		goto g
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cJ = *(*int32)(unsafe.Add(a, _consts[18]))
	H = cJ
	goto L
M:
	m.StepsLeft = b - 1
	Fn4979(m, H, 16803864, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		i = H
		j = aa
		k = ab
		l = ac
		n = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cO = *(*int32)(unsafe.Add(a, _consts[18]))
	ad = cO
	goto R
S:
	m.StepsLeft = b - 1
	Fn4979(m, ad, 16804207, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		i = ad
		j = aS
		k = aT
		l = aU
		n = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4331(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aT, aU, aV, aW, aX, l, aY, aZ, a0, a1, a2, a3, d, ad, I int32
	var ae, af, x, a4, a5, a6, a7, a8, a9, ba, f, bb, ag, bc, bd, y int32
	var g, z, be, ah, ai, bf, bg, c, bh, bi, aj, ak, J, e, bj, al int32
	var K, am, an, ao, L, N, A, bk, bl, bm, bn, bo, bp, bq, br, B int32
	var bs, bt, bu, bv, bw, bx, by, bz, ap, O, bA, bB, aq, bC, bD, bE int32
	var bF, bG, bH, ar, bI, bJ, bK, bL, bM, as, at, bN, C, bO, au, av int32
	var P, Q, bP, aw, ax, R, D, bQ, v, bR, E, bS, bT, bU, bV, bW int32
	var S, bX, bY, bZ, h, T, U, b0, b1, b2, b3, b4, b5, b6, V, b7 int32
	var ay, b8, b9, i, ca, W, cb, X, az, aA, aB, aC, aD, aE, aF, aG int32
	var F, aH, cc, Y, cd, ce, aI, cf, cg, aJ, aK, aL, aM, ch, ci, cj int32
	var ck, cl, cm, Z, cn, co, cp, aN, cq, w, cr, cs, aO, ct, cu, j int32
	var cv, cw, G, cx, cy, cz, cA, cB, aP, aa, cC, aQ, aR, ab, H, ac int32
	var cD, cE, cF, cG, n, o, p, q, r, s, t, cH, cI, cJ, cK, cL int32
	var cM, u, cN, cO, cP int32
	var cQ, aS int64
	k = 0
	aT = m.G1
	if aT == 2 {
		goto k
	}
	d = l0
	ad = k
	I = k
	ae = k
	af = k
	x = k
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	f = k
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	y = ad
	g = ae
	z = af
p:
	be = m.G1
	ah = 0
	if base.B2i32(be == ah)|base.B2i32(f == ah) != 0 {
		goto q
	}
	c = y
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	J = I
	e = z
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	N = J
	A = x
v:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	C = N
x:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	av = C
z:
	P = av
	Q = A
d:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	ax = P
B:
	R = ax
	D = Q
e:
	bQ = m.G1
	if bQ != 0 {
		goto C
	}
	v = c + 32
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	w = D
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
H:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	j = g
J:
	cv = m.G1
	if cv == 0 {
		goto K
	}
	G = v
L:
	cx = m.G1
	if cx == 0 {
		goto M
	}
N:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
b:
	cA = m.G1
	if cA == 0 {
		goto P
	}
	H = d
	ac = j
Q:
	cD = m.G1
	if cD == 0 {
		goto R
	}
S:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
c:
	cG = m.G1
	if cG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aY
	ad = a3
	I = aZ
	ae = a0
	af = a1
	x = a2
	goto l
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = t
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	bd = *(*int32)(unsafe.Add(a, _consts[40]))
	y = bd
	g = ag
	z = int32(uint32(bc&65536) >> 16)
	goto p
q:
	ai = 0
	m.StepsLeft = b - 1
	bf = Fn4311(m, 2, y, z, ai)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		n = d
		o = y
		p = I
		q = g
		r = z
		s = x
		t = ai
		goto a
	}
	c = bf
	goto r
s:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bi | 8192
f:
	aj = 0
	ak = base.B2i32(d&3 != aj)
	J = ak
	e = ak | base.B2i32(d == aj)
	goto t
u:
	if e != 0 {
		P = J
		Q = x
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	K = base.B2i32(al&31 != 3)
	if K == 0 {
		goto V
	}
	L = al & 256
	if L != 0 {
		P = L
		Q = K
		goto d
	}
	N = L
	A = K
	goto v
V:
	am = 80
	an = c + am
	ao = d + am
	cQ = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(an))) = cQ
	R = an
	D = ao
	goto e
w:
	bl = m.G1
	if bl == 2 {
		goto W
	}
	B = d
X:
	bs = m.G1
	bt = m.G1
	if bt == 2 {
		goto Y
	}
	ap = 0
Z:
	if base.B2i32(bs == 0)|base.B2i32(ap == 0) != 0 {
		goto aa
	}
	aq = B
ab:
	bC = m.G1
	if bC == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = 1
	bN = m.G1
	if bN == at {
		n = d
		o = c
		p = N
		q = g
		r = e
		s = A
		t = at
		goto a
	}
	C = as
	goto x
W:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	B = br
	goto X
ad:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = O
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ar
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = B
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + ar
	as = 0
	goto g
Y:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ap = bz
	goto Z
aa:
	O = 0
	m.StepsLeft = b - 1
	bA = Fn8300(m, B, 3943, O, O)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ad
	}
	aq = bA
	goto ab
ac:
	as = base.B2i32(aq == 0)
	goto g
y:
	au = base.B2i32(C == 0)
	if C == 0 {
		R = au
		D = A
		goto e
	}
	av = au
	goto z
A:
	aw = c + 80
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	ax = aw
	goto B
C:
	v = R
	goto D
E:
	E = 0
	bS = m.G1
	if bS == 2 {
		goto ae
	}
	h = E
	T = E
	U = E
af:
	b0 = m.G1
	if b0 == 2 {
		goto ag
	}
	V = E
ah:
	b7 = m.G1
	ay = 0
	if base.B2i32(b7 == ay)|base.B2i32(V == ay) != 0 {
		goto ai
	}
	i = U
aj:
	ca = m.G1
	if ca == 0 {
		goto ak
	}
	W = T
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
	F = h
	aH = W
an:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(V == 1) != 0 {
		goto ao
	}
	aI = F
ap:
	cf = m.G1
	if cf == 0 {
		goto aq
	}
h:
	cg = m.G1
	if cg == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cq = m.G1
	if cq == 1 {
		n = d
		o = c
		p = v
		q = g
		r = e
		s = D
		t = 2
		goto a
	}
	w = aN
	goto F
ae:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	bY = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	h = bX
	T = bZ
	U = bY
	goto af
j:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aM
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aL
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	aN = 0
	goto i
ag:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	V = b6
	goto ah
ai:
	m.StepsLeft = b - 1
	b8 = Fn5715(m, 16)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aJ = h
		aK = T
		aL = U
		aM = 0
		goto j
	}
	i = b8
	goto aj
ak:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(i))) = aS
	W = base.B2i32(h <= 0)
	goto al
am:
	if W != 0 {
		goto h
	}
	X = 2
	az = 3
	aA = int32(uint32(h) >> (uint(az) % 32))
	aB = aA | int32(uint32(int32(uint32(h)>>(uint(X)%32))|h|aA)>>(uint(X)%32))
	aC = 4
	aD = aB | int32(uint32(aB)>>(uint(aC)%32))
	aE = aD | int32(uint32(aD)>>8)
	aF = int32(uint32(aE) >> 16)
	aG = (aE|aF)<<(uint(X)%32) + aC
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	F = aG << (uint(az) % 32)
	aH = aF
	goto an
ao:
	Y = 1
	m.StepsLeft = b - 1
	cd = Fn5554(m, Y, F)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == Y {
		aJ = F
		aK = aH
		aL = i
		aM = Y
		goto j
	}
	aI = cd
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aI
	goto h
ar:
	aN = i
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto H
I:
	aO = 1
	m.StepsLeft = b - 1
	ct = Fn4309(m, c, g, aO)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aO {
		n = d
		o = c
		p = v
		q = g
		r = e
		s = w
		t = 3
		goto a
	}
	j = ct
	goto J
K:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	G = base.B2i32(cw&8223 != 8194)
	goto L
M:
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+68))) = d
	if e != 0 {
		goto b
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn5546(m, c, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = d
		o = c
		p = G
		q = j
		r = e
		s = w
		t = 4
		goto a
	}
	goto b
P:
	if j == 0 {
		goto as
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if cB&8220 != 0 {
		goto at
	}
	aQ = j
au:
	aR = aQ
av:
	ab = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ab
	H = ab
	ac = base.B2i32(ab == 0)
	goto Q
as:
	aR = 0
	goto av
at:
	aP = j
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aP+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if cC&8220 != 0 {
		aP = aa
		goto aw
	}
	aQ = aa
	goto au
R:
	if ac != 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn5546(m, c, H)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		n = H
		o = c
		p = G
		q = ac
		r = e
		s = w
		t = 5
		goto a
	}
	goto c
U:
	m.StepsLeft = b
	return c
}
func Fn4476(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bl, bm, bn, bo, bp, F, bq, br, bs, d, au, av, bt, bu, bv int32
	var bw, bx, by, bz, n, bA, bB, aw, ax, ay, c, W, r, bC, bD, X int32
	var bE, az, Y, bF, bG, aA, aB, bH, aC, aD, bI, bJ, bK, aE, G, bL int32
	var bM, bN, bO, bP, s, bQ, bR, bS, bT, bU, o, H, aF, aG, aH, bV int32
	var bW, bX, bY, bZ, b0, b1, Z, b2, b3, l, aI, t, I, J, b4, aJ int32
	var b5, b6, u, b7, aa, b8, ab, K, b9, ca, aK, L, aL, cb, ac, cc int32
	var cd, ad, ce, aM, aN, aO, cf, aP, aQ, aR, cg, ch, ci, cj, ck, cl int32
	var v, cm, cn, co, aS, cp, N, cq, aT, ae, cr, af, w, cs, aU, aV int32
	var O, ct, aW, P, f, cu, aX, aY, aZ, x, cv, a0, cw, cx, cy, cz int32
	var cA, ag, cB, cC, ah, ai, cD, cE, cF, cG, cH, cI, cJ, cK, a1, a2 int32
	var a3, cL, cM, cN, cO, cP, cQ, cR, cS, aj, cT, cU, cV, a4, cW, cX int32
	var Q, cY, cZ, c0, c1, c2, R, c3, c4, c5, a5, a6, a7, c6, c7, c8 int32
	var c9, da, db, dc, ak, dd, de, al, a8, df, S, T, am, dg, a9, dh int32
	var di, h, dj, an, dk, dl, dm, ba, dn, do, bb, bc, bd, dp, dq, dr int32
	var ds, dt, du, U, dv, dw, dx, be, dy, ao, dz, y, p, dA, bf, dB int32
	var dC, bg, bh, ap, dD, g, i, dE, dF, aq, dG, dH, dI, z, A, B int32
	var dJ, dK, dL, dM, dN, dO, V, dP, dQ, dR int32
	var dS, e, ar, j, dT, as, dU, bi, bj, C, dV, at, D, bk, k, E float64
	q = 0
	bl = m.G1
	if bl == 2 {
		goto p
	}
	d = l0
	au = q
	av = q
	e = float64(0)
q:
	bt = m.G1
	if bt == 2 {
		goto r
	}
	n = q
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
	c = au
	W = q
	r = av
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	X = W
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	az = q
	Y = X
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
A:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(n == aE) != 0 {
		goto B
	}
	N = c
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	ae = N
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	w = ae
g:
	cs = m.G1
	if cs == 0 {
		goto G
	}
	aV = w
H:
	O = aV
	j = e
e:
	ct = m.G1
	if ct == 0 {
		goto I
	}
	P = d
	f = O
J:
	cu = m.G1
	if cu == 0 {
		goto K
	}
	x = P
L:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(n == 1) != 0 {
		goto M
	}
	C = j
N:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
	ao = f
P:
	dz = m.G1
	if dz == 0 {
		bh = x
		ap = ao
		bk = C
		goto Q
	}
	y = x
	p = ao
	D = C
f:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(n == 3) != 0 {
		goto R
	}
	bg = p
S:
	bh = y
	ap = bg
	bk = D
Q:
	dD = m.G1
	if dD == 0 {
		goto T
	}
	g = bh
	i = ap
	k = bk
a:
	dE = m.G1
	if dE == 0 {
		goto U
	}
	aq = g
V:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(n == 4) != 0 {
		goto W
	}
X:
	dI = m.G1
	if dI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	br = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dS = *(*float64)(unsafe.Add(a, uint32(F)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d = bq
	au = bs
	av = br
	e = dS
	goto q
b:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = B
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(V)+12)) = E
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 20
	m.StepsLeft = b
	return 0
r:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	n = bz
	goto s
t:
	bB = m.G0
	aw = 16
	ax = bB - aw
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d+aw)))
	c = ay
	W = base.B2i32(ay == 0)
	r = ax
	goto u
v:
	if W != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&31 == 4 {
		g = d
		i = c
		k = e
		goto a
	}
h:
	X = c & 1
	goto w
x:
	if X != 0 {
		w = c
		goto g
	}
	az = base.B2i32(c == 0)
	Y = c & 2
	goto y
z:
	if az != 0 {
		goto i
	}
	if Y != 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bG&31 - 4 {
	case 0:
		ae = c
		goto E
	default:
	case 6:
		w = c
		goto g
	case 11:
		goto Z
	}
i:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if bH&32 != 0 {
		goto j
	}
	aC = 0
	if base.B2i32(Y == aC) == base.B2i32(c == aC) {
		g = d
		i = c
		k = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	if aD == bI {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[43]))
	if bJ == aD {
		g = d
		i = c
		k = e
		goto a
	}
j:
	goto A
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aB = base.B2i32(aA != 1)
	if aA != 1 {
		g = d
		i = aB
		k = e
		goto a
	}
	O = aB
	j = e
	goto e
B:
	G = 0
	bL = m.G1
	if bL == 2 {
		goto aa
	}
	o = c
	H = 1
	aF = G
	aG = G
	aH = G
ab:
	bV = m.G1
	if bV == 2 {
		goto ac
	}
	Z = G
ad:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	t = aF
	I = aG
	J = aH
af:
	b4 = m.G1
	aJ = 0
	if base.B2i32(b4 == aJ)|base.B2i32(Z == aJ) != 0 {
		goto ag
	}
	u = I
ah:
	b7 = m.G1
	if b7 != 0 {
		goto ai
	}
	aa = base.B2i32(u == 0)
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
	aL = u
al:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(Z == 1) != 0 {
		goto am
	}
	ad = o
an:
	ce = m.G1
	if ce != 0 {
		goto ao
	}
	if ad&-3 != 0 {
		goto ap
	}
	aM = 0
aq:
	aN = aM
ar:
	aO = aN
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cp = m.G1
	if cp == 1 {
		z = d
		A = c
		E = e
		B = 0
		goto b
	}
	N = aS
	goto C
aa:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = bQ
	H = bU
	aF = bR
	aG = bS
	aH = bT
	goto ab
l:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aR
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aQ
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	aS = 0
	goto k
ac:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	Z = b1
	goto ad
ae:
	b3 = m.G0
	l = b3 - 32
	m.G0 = l
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 303130
	t = l
	I = aI
	J = l + 8
	goto af
ag:
	m.StepsLeft = b - 1
	b5 = Fn10771(m, I, o, 140, J)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		aP = I
		aQ = J
		aR = 0
		goto l
	}
	u = b5
	goto ah
ai:
	aa = J
	goto aj
ak:
	if aa != 0 {
		L = u
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ab == 0 {
		L = ab
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if b9&15 != 1 {
		L = K
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if ca != 3633 {
		L = K
		goto c
	}
	if o == H {
		goto au
	}
	aK = 0
av:
	aO = aK
	goto as
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	aL = L
	goto al
au:
	aK = 6
	goto av
am:
	ac = 1
	m.StepsLeft = b - 1
	cc = Fn10772(m, o, 140, ac, t)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == ac {
		aP = aL
		aQ = aa
		aR = ac
		goto l
	}
	ad = cc
	goto an
ao:
	aN = ad
	goto ar
ap:
	aM = 6
	goto aq
at:
	m.G0 = t + 32
	aS = aO
	goto k
D:
	aT = base.B2i32(N == 0)
	if N == 0 {
		g = d
		i = aT
		k = e
		goto a
	}
	O = aT
	j = e
	goto e
F:
	ar = *(*float64)(unsafe.Add(a, uint32(ae+12)))
	af = base.F64_eq(ar, float64(0))
	if af != 0 {
		O = af
		j = ar
		goto e
	}
	g = d
	i = af
	k = ar
	goto a
G:
	aU = base.B2i32(w != 1)
	if w != 1 {
		g = d
		i = aU
		k = e
		goto a
	}
	aV = aU
	goto H
I:
	aW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	P = base.B2i32(aW == 0)
	f = aW
	goto J
K:
	if P != 0 {
		y = P
		p = f
		D = j
		goto f
	}
	aX = f & 3
	if aX != 0 {
		y = aX
		p = f
		D = j
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = base.B2i32(aY&31 != 5)
	if aY&31 != 5 {
		y = aZ
		p = f
		D = j
		goto f
	}
	x = aZ
	goto L
M:
	a0 = 0
	cw = m.G1
	if cw == 2 {
		goto aw
	}
	ah = f
	ai = a0
	as = float64(0)
ax:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto ay
	}
	a1 = a0
az:
	if base.B2i32(cD == 0)|base.B2i32(a1 == 0) != 0 {
		goto aA
	}
	bi = as
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a4 = 1
	cW = m.G1
	if cW == a4 {
		z = x
		A = f
		E = j
		B = a4
		goto b
	}
	C = bj
	goto N
aw:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	dT = *(*float64)(unsafe.Add(a, uint32(ag)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = cB
	ai = cC
	as = dT
	goto ax
aD:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = a3
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*float64)(unsafe.Add(a, uint32(aj)+8)) = as
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
	bj = float64(0)
	goto m
ay:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a1 = cK
	goto az
aA:
	a2 = 1
	a3 = 0
	m.StepsLeft = b - 1
	dU = Fn7578(m, ah, ai, a2, a3)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == a2 {
		goto aD
	}
	bi = dU
	goto aB
aC:
	bj = bi
	goto m
O:
	Q = 0
	cY = m.G1
	if cY == 2 {
		goto aE
	}
	at = C
	a5 = Q
	a6 = Q
	a7 = Q
aF:
	c6 = m.G1
	if c6 == 2 {
		goto aG
	}
	ak = Q
aH:
	dd = m.G1
	if dd == 0 {
		goto aI
	}
	S = a5
	T = a6
	am = a7
aJ:
	dg = m.G1
	a9 = 0
	if base.B2i32(dg == a9)|base.B2i32(ak == a9) != 0 {
		goto aK
	}
	h = S
aL:
	dj = m.G1
	if dj == 0 {
		goto aM
	}
	an = T
aN:
	dk = m.G1
	if dk == 0 {
		goto aO
	}
aP:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(ak == 1) != 0 {
		goto aQ
	}
d:
	do = m.G1
	if do == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dy = m.G1
	if dy == 1 {
		z = x
		A = f
		E = C
		B = 2
		goto b
	}
	ao = be
	goto P
aE:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 20
	c2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c2)))
	dV = *(*float64)(unsafe.Add(a, uint32(R)))
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	at = dV
	a5 = c5
	a6 = c3
	a7 = c4
	goto aF
o:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bd
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*float64)(unsafe.Add(a, uint32(U))) = at
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = am
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	be = 0
	goto n
aG:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ak = dc
	goto aH
aI:
	de = m.G0
	al = de - 16
	m.G0 = al
	m.StepsLeft = b - 1
	a8 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a8
	df = *(*int32)(unsafe.Add(a, _consts[44]))
	S = a8
	T = df
	am = al
	goto aJ
aK:
	m.StepsLeft = b - 1
	dh = Fn5541(m, S, T, 4, 20)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		bb = S
		bc = T
		bd = 0
		goto o
	}
	h = dh
	goto aL
aM:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = at
	an = base.B2i32(h == 0)
	goto aN
aO:
	if an != 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dl&8 != 0 {
		goto d
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn10498(m, h)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dn = m.G1
	if dn == ba {
		bb = h
		bc = an
		bd = ba
		goto o
	}
	goto d
aR:
	m.G0 = am + 16
	be = h
	goto n
R:
	bf = 0
	m.StepsLeft = b - 1
	dB = Fn10772(m, p, 3505, bf, bf)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		z = y
		A = p
		E = D
		B = 3
		goto b
	}
	bg = dB
	goto S
T:
	m.G0 = r + 16
	m.StepsLeft = b
	return ap
U:
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	dF = *(*int32)(unsafe.Add(a, _consts[41]))
	aq = dF
	goto V
W:
	m.StepsLeft = b - 1
	Fn4979(m, aq, 16799032, r)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		z = aq
		A = i
		E = k
		B = 4
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, am, an, ao, ap, aq, h, ar, as, at, au, av, aw, ax, g, d int32
	var b, r, F, G, H, ay, az, aA, aB, aC, aD, aE, I, aF, aG, J int32
	var l, e, w, aH, aI, s, aJ, t, aK, K, u, aL, x, j, L, N int32
	var O, P, y, Q, R, S, z, T, U, aM, n, V, W, X, o, A int32
	var B, C, aN, Y, aO, aP, p, aQ, D, Z, aR, E, aS, aT, aa, f int32
	var aU, aV, ab, aW, aX, ac, v, aY, ad, aZ, a0, ae, a1, k, a2, a3 int32
	var a4, a5, a6, a7, a8, i, a9, ba, bb int32
	var af, ag, ah, ai, aj, ak, al int64
	q = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	g = l0
	d = l1
	b = l2
	r = l3
	F = q
	G = q
	H = q
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	I = q
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
	l = F
	e = G
	w = H
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	A = r
	B = l
	C = w
k:
	aN = m.G1
	Y = 0
	if base.B2i32(aN == Y)|base.B2i32(I == Y) != 0 {
		goto l
	}
	p = B
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	D = A
	Z = p
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	ac = Z
q:
	v = ac
r:
	aY = m.G1
	if aY == 0 {
		goto s
	}
t:
	k = v
a:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 28
	aq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = ar
	d = ax
	b = as
	r = at
	F = au
	G = av
	H = aw
	goto e
v:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 28
	m.StepsLeft = c
	return 0
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	I = aE
	goto g
h:
	aG = m.G0
	J = aG + -64
	m.G0 = J
	l = -1
	e = J
	w = base.B2i32(0 <= r)
	goto i
j:
	if w != 0 {
		D = r
		Z = l
		goto o
	}
	if d == 0 {
		k = l
		goto a
	}
	if d&3 == 0 {
		j = d
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aI == 0 {
		goto w
	}
	s = d + 1
	if s&3 == 0 {
		j = s
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aJ == 0 {
		n = s
		goto c
	}
	t = d + 2
	if t&3 == 0 {
		j = t
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aK == 0 {
		n = t
		goto c
	}
	K = 3
	u = d + K
	if u&K == 0 {
		j = u
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aL == 0 {
		n = u
		goto c
	}
	x = d + 4
	if x&3 != 0 {
		n = x
		goto c
	}
	j = x
b:
	L = j - 5
	N = j - 4
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = 4
	P = L + O
	y = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = y
		goto x
	}
	S = P
	z = y
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = 1
	U = S + T
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aM != 0 {
		S = U
		z = z + T
		goto y
	}
	n = U
c:
	V = n - d
z:
	if 63 < uint32(V) {
		k = l
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	X = W + 1
	if 256 < X {
		goto A
	}
	o = X
B:
	if o < 0 {
		k = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))) = o
	A = g + 4096
	B = o
	C = W
	goto k
w:
	V = 0
	goto z
A:
	o = -2
	goto B
l:
	m.StepsLeft = c - 1
	aO = Fn4513(m, g, C, d, b)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto v
	}
	p = aO
	goto m
n:
	if 0 <= p {
		v = p
		goto r
	}
	k = p
	goto a
p:
	E = D<<4 + g
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aS == 0 {
		goto C
	}
D:
	ac = D
	goto q
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	al = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aa = 8
	f = *(*int32)(unsafe.Add(a, uint32(E+aa)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f+56))) = al
	*(*int64)(unsafe.Add(a, uint32(f+48))) = ak
	*(*int64)(unsafe.Add(a, uint32(f+40))) = aj
	*(*int64)(unsafe.Add(a, uint32(f+32))) = ai
	*(*int64)(unsafe.Add(a, uint32(f+24))) = ah
	*(*int64)(unsafe.Add(a, uint32(f+16))) = ag
	ab = f + aa
	*(*int64)(unsafe.Add(a, uint32(ab))) = af
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(f - -64))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	goto D
s:
	ad = v<<4 + g
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = b
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+71))))
	if aZ&1 == 0 {
		k = v
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	ae = a0 + 68
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1 | 16777216
	goto t
u:
	m.G0 = e - -64
	m.StepsLeft = c
	return k
}
func Fn4675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, aU, aV, aW, aX, aY, r, aZ, a0, a1, a2, a3, a4, al, e, x int32
	var y, am, V, a5, a6, a7, a8, a9, ba, bb, g, bc, bd, an, D, h int32
	var be, bf, bg, ao, W, bh, bi, bj, bk, bl, E, bm, bn, bo, bp, i int32
	var F, ap, X, bq, br, bs, bt, bu, bv, bw, Y, bx, by, G, bz, aq int32
	var bA, bB, f, bC, Z, bD, bE, ar, bF, bG, as, bH, at, au, av, bI int32
	var bJ, bK, bL, bM, bN, H, bO, bP, bQ, aa, bR, aw, c, bS, ax, ay int32
	var I, s, J, bT, az, ab, bU, aA, bV, bW, aB, bX, aC, d, t, bY int32
	var aD, aE, aF, j, ac, bZ, b0, b1, K, b2, b3, L, z, b4, b5, b6 int32
	var b7, b8, b9, N, ca, cb, cc, cd, O, ad, ae, af, ce, cf, cg, ch int32
	var ci, cj, ck, cl, aG, aH, cm, cn, aI, co, cp, cq, cr, cs, ct, cu int32
	var P, cv, cw, cx, aJ, cy, k, cz, aK, ag, cA, cB, cC, A, B, u int32
	var C, cD, aL, Q, R, cE, aM, aN, cF, cG, cH, cI, cJ, S, cK, cL int32
	var cM, cN, T, ah, ai, aO, cO, cP, cQ, cR, cS, cT, cU, aP, cV, cW int32
	var aQ, aj, cX, aR, cY, cZ, aS, c0, c1, c2, c3, c4, c5, c6, U, c7 int32
	var c8, c9, aT, da, v, db, dc, dd, de, l, n, o, p, q, df, dg int32
	var dh, di, dj, dk, w, dl, dm, dn int32
	ak = 0
	aU = m.G1
	if aU == 2 {
		goto j
	}
	al = l0
	e = l1
	x = l2
	y = l3
	am = l4
	V = ak
k:
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	g = ak
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	D = al
	h = am
o:
	be = m.G1
	if be == 0 {
		goto p
	}
q:
	bg = m.G1
	ao = 0
	if base.B2i32(bg == ao)|base.B2i32(g == ao) != 0 {
		goto r
	}
	aw = D
s:
	c = aw
f:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	I = x
	s = y
	J = V
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
	ab = I
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	bW = m.G1
	if bW == 0 {
		goto a
	}
	aB = ab
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	d = aB
	t = J
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	j = s
	ac = t
D:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	K = c
F:
	b2 = m.G1
	if b2 == 0 {
		goto G
	}
	L = d
	z = ac
H:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	k = K
J:
	cz = m.G1
	if cz == 0 {
		goto K
	}
	ag = L
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	cC = m.G1
	if cC == 0 {
		goto a
	}
	A = k
	B = ag
	u = j
	C = z
c:
	cD = m.G1
	if cD == 0 {
		goto O
	}
	Q = A
	R = B
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	v = Q
R:
	db = m.G1
	if db == 0 {
		goto S
	}
T:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
a:
	de = m.G1
	if de == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 24
	aY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	al = aZ
	e = a4
	x = a0
	y = a1
	am = a2
	V = a3
	goto k
b:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = q
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 24
	m.StepsLeft = b
	return 0
l:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	g = bb
	goto m
n:
	bd = m.G0
	an = bd - 16
	m.G0 = an
	D = 2
	h = an
	goto o
p:
	switch x {
	case 0:
		c = D
		goto f
	case 1:
		goto W
	default:
	}
	goto q
W:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	c = bf
	goto f
r:
	W = 0
	bh = m.G1
	if bh == 2 {
		goto X
	}
	i = x
	F = y
	ap = W
	X = W
Y:
	bq = m.G1
	if bq == 2 {
		goto Z
	}
	Y = W
aa:
	bx = m.G1
	if bx == 0 {
		goto ab
	}
	G = ap
ac:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)|base.B2i32(Y == aq) != 0 {
		goto ad
	}
	f = G
ae:
	bC = m.G1
	if bC != 0 {
		goto af
	}
	Z = base.B2i32(i <= 0)
ag:
	bD = m.G1
	if bD == 0 {
		goto ah
	}
ai:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(Y == 1) != 0 {
		goto aj
	}
ak:
	bG = m.G1
	if bG == 0 {
		goto al
	}
d:
	bH = m.G1
	if bH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		l = D
		n = x
		o = y
		p = V
		q = 0
		goto b
	}
	aw = aa
	goto s
X:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = bm
	F = bp
	ap = bn
	X = bo
	goto Y
g:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = av
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = au
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	aa = 0
	goto e
Z:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Y = bw
	goto aa
ab:
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	G = by
	goto ac
ad:
	m.StepsLeft = b - 1
	bA = Fn3907(m, G, i)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		at = G
		au = X
		av = 0
		goto g
	}
	f = bA
	goto ae
af:
	Z = X
	goto ag
ah:
	if Z != 0 {
		goto d
	}
	if F == 0 {
		goto d
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3911(m, f, 0, i, F, f)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bF = m.G1
	if bF == ar {
		at = f
		au = Z
		av = ar
		goto g
	}
	goto ak
al:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = as&-4161537 | i<<15
	aa = f
	goto e
am:
	aa = f
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	ax = e + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	I = ax
	s = ay
	J = base.B2i32(ay != 10)
	goto u
v:
	if J != 0 {
		aB = I
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	if c == 0 {
		goto a
	}
	az = c & 3
	if az != 0 {
		goto a
	}
	ab = az
	goto w
x:
	m.StepsLeft = b - 1
	Fn5546(m, e, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bV = m.G1
	if bV == aA {
		l = c
		n = ab
		o = s
		p = J
		q = aA
		goto b
	}
	goto y
A:
	aC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	d = aC
	t = base.B2i32(aC&255 == 14)
	goto B
C:
	if t == 0 {
		goto an
	}
	aF = t
ao:
	j = e + 4
	ac = aF
	goto D
an:
	if d == 0 {
		A = c
		B = d
		u = s
		C = t
		goto c
	}
	if d&3 != 0 {
		A = c
		B = d
		u = s
		C = t
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = base.B2i32(aD&31 != 20)
	if aD&31 != 20 {
		A = c
		B = d
		u = s
		C = aE
		goto c
	}
	aF = aE
	goto ao
E:
	m.StepsLeft = b - 1
	b0 = Fn9874(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = c
		n = d
		o = j
		p = ac
		q = 2
		goto b
	}
	K = b0
	goto F
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	L = b3
	z = h + 12
	goto H
I:
	b5 = m.G1
	if b5 == 2 {
		goto ap
	}
	O = L
	ad = K
	ae = 1
	af = z
aq:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto ar
	}
	aG = 0
as:
	if base.B2i32(ce == 0)|base.B2i32(aG == 0) != 0 {
		goto at
	}
	aI = O
au:
	co = m.G1
	if co == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cy = m.G1
	if cy == 1 {
		l = K
		n = L
		o = j
		p = z
		q = 3
		goto b
	}
	k = aJ
	goto J
ap:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	cb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = ca
	ad = cb
	ae = cc
	af = cd
	goto aq
aw:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aH
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = af
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aJ = 0
	goto h
ar:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aG = cl
	goto as
at:
	aH = 0
	m.StepsLeft = b - 1
	cm = Fn10805(m, O, ad, ae, af, aH)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto aw
	}
	aI = cm
	goto au
av:
	aJ = aI
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k == 0 {
		goto a
	}
	aK = k & 3
	if aK != 0 {
		goto a
	}
	ag = aK
	goto L
M:
	m.StepsLeft = b - 1
	Fn5546(m, e, k)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		l = k
		n = ag
		o = j
		p = z
		q = 4
		goto b
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	aL = 4
	Q = h + aL
	R = e + aL
	goto P
Q:
	aM = 2
	aN = 0
	cF = m.G1
	if cF == aM {
		goto ax
	}
	T = aM
	ah = Q
	ai = u
	aO = aN
ay:
	cO = m.G1
	if cO == 2 {
		goto az
	}
	aP = aN
aA:
	cV = m.G1
	if cV == 0 {
		goto aB
	}
	aj = aO
aC:
	cX = m.G1
	aR = 0
	if base.B2i32(cX == aR)|base.B2i32(aP == aR) != 0 {
		goto aD
	}
	aS = T
aE:
	c0 = m.G1
	if c0 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	da = m.G1
	if da == 1 {
		l = Q
		n = R
		o = u
		p = C
		q = 5
		goto b
	}
	v = aT
	goto R
ax:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 16
	cJ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	cL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = cK
	ah = cL
	ai = cM
	aO = cN
	goto ay
aG:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aj
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	aT = 0
	goto i
az:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aP = cU
	goto aA
aB:
	m.StepsLeft = b - 1
	cW = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	if cW != 0 {
		goto aH
	}
	aQ = 1
aI:
	aj = aQ
	goto aC
aH:
	aQ = 4
	goto aI
aD:
	m.StepsLeft = b - 1
	cY = Fn10969(m, T, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aG
	}
	aS = cY
	goto aE
aF:
	aT = aS
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	if v == 0 {
		goto a
	}
	if v&3 != 0 {
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5546(m, e, v)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		l = v
		n = R
		o = u
		p = C
		q = 6
		goto b
	}
	goto a
V:
	m.G0 = h + 16
	m.StepsLeft = b
	return 2
}
func Fn4923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cg, ch, ci, cj, ck, i, cl, cm, cn, co, cp, cq, cr, c, a4 int32
	var d, a5, a6, y, z, cs, ct, cu, cv, cw, cx, cy, h, cz, cA, a7 int32
	var a8, A, K, cB, a9, ar, cC, ba, bb, s, e, L, cD, cE, bc, bd int32
	var as, f, g, cF, N, at, au, cG, be, cH, cI, bf, cJ, bg, cK, av int32
	var B, aw, cL, bh, bi, C, cM, O, cN, cO, cP, cQ, cR, P, cS, cT int32
	var cU, cV, Q, bj, bk, bl, cW, cX, cY, cZ, c0, c1, c2, ax, c3, c4 int32
	var ay, R, S, az, c5, bm, c6, c7, T, c8, c9, bn, bo, da, db, bp int32
	var dc, bq, br, dd, bs, bt, de, df, dg, dh, di, dj, U, dk, dl, dm int32
	var bu, bv, dn, V, do, dp, W, dq, dr, ds, dt, du, D, dv, dw, dx int32
	var dy, dz, aA, X, bw, aB, bx, dA, dB, dC, dD, dE, dF, dG, aC, dH int32
	var by, aD, aE, aF, dI, bz, dJ, dK, t, dL, bA, dM, dN, bB, aG, dO int32
	var bC, dP, dQ, bD, bE, bF, dR, dS, dT, dU, dV, dW, E, dX, dY, dZ int32
	var bG, d0, aH, d1, Y, aI, d2, Z, d3, d4, d5, d6, d7, aa, d8, d9 int32
	var ea, eb, ab, bH, bI, bJ, ec, ed, ee, ef, eg, eh, ei, aJ, ej, ek int32
	var aK, ac, ad, aL, el, bK, em, en, ae, eo, ep, bL, bM, eq, er, bN int32
	var es, bO, bP, et, bQ, bR, eu, ev, ew, ex, ey, ez, af, eA, eB, eC int32
	var bS, eD, j, eE, u, eF, ag, eG, ah, eH, eI, eJ, eK, eL, F, eM int32
	var eN, eO, eP, eQ, aM, ai, bT, aN, bU, eR, eS, eT, eU, eV, eW, eX int32
	var aO, eY, bV, aP, aQ, aR, eZ, bW, e0, e1, v, e2, bX, e3, e4, bY int32
	var aS, e5, bZ, e6, e7, b0, b1, b2, e8, e9, fa, fb, fc, fd, G, fe int32
	var ff, fg, b3, fh, aT, fi, aU, fj, fk, aj, fl, ak, fm, fn, fo, fp int32
	var fq, H, fr, fs, ft, fu, fv, aV, al, b4, aW, b5, fw, fx, fy, fz int32
	var fA, fB, fC, aX, fD, b6, aY, aZ, a0, fE, b7, fF, fG, w, fH, b8 int32
	var fI, fJ, b9, a1, fK, ca, fL, fM, cb, cc, cd, fN, fO, fP, fQ, fR int32
	var fS, I, fT, fU, fV, ce, fW, cf, am, a2, a3, fX, J, an, ao, ap int32
	var aq, fY, fZ, f0, k, l, n, o, p, q, f1, f2, f3, f4, f5, f6 int32
	var r, f7, f8, f9 int32
	x = 0
	cg = m.G1
	if cg == 2 {
		goto p
	}
	c = l0
	a4 = l1
	d = l2
	a5 = x
	a6 = x
	y = x
	z = x
q:
	cs = m.G1
	if cs == 2 {
		goto r
	}
	h = x
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	s = a4
	e = a5
	L = a6
u:
	cD = m.G1
	if cD == 0 {
		goto v
	}
	as = s
	f = y
	g = z
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	au = as
y:
	cG = m.G1
	be = 0
	if base.B2i32(cG == be)|base.B2i32(h == be) != 0 {
		goto z
	}
A:
	cI = m.G1
	if cI == 0 {
		goto B
	}
	bf = au
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	B = c
	aw = bf
E:
	cL = m.G1
	if cL|aw == 0 {
		goto F
	}
	C = aw
G:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	V = B
I:
	do = m.G1
	if do == 0 {
		goto J
	}
K:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	aH = V
M:
	d1 = m.G1
	if d1 == 0 {
		am = aH
		a2 = C
		a3 = d
		goto d
	}
	Y = aH
	aI = C
N:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	j = aI
P:
	eE = m.G1
	if eE != 0 {
		goto Q
	}
	u = base.B2i32(d == 0)
R:
	eF = m.G1
	if eF == 0 {
		goto S
	}
	ag = Y
T:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	aT = ag
V:
	fi = m.G1
	if fi == 0 {
		am = aT
		a2 = j
		a3 = u
		goto d
	}
	aU = aT
W:
	fj = m.G1
	if fj == 0 {
		goto X
	}
	aj = aU
Y:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	cf = aj
aa:
	am = cf
	a2 = j
	a3 = u
d:
	fX = m.G1
	if fX == 0 {
		goto ab
	}
	J = am
	an = a2
	ao = a3
	ap = f
	aq = g
c:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
ad:
	f0 = m.G1
	if f0 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 28
	ck = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = cl
	a4 = cr
	d = cm
	a5 = cn
	a6 = co
	y = cp
	z = cq
	goto q
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = q
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 28
	m.StepsLeft = b
	return 0
r:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	h = cy
	goto s
t:
	cA = m.G0
	a7 = cA - 48
	m.G0 = a7
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	A = c + 4
b:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K == 0 {
		goto af
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if cB&8220 != 0 {
		goto ag
	}
	ba = K
ah:
	bb = ba
ai:
	s = base.B2i32(c == 0)
	e = a7
	L = bb
	goto u
e:
	switch c {
	case 0:
		A = 20116836
		goto b
	default:
	case 2:
		goto aj
	case 6:
		goto ak
	}
	if c&1 != 0 {
		goto al
	}
	a8 = 20118364
am:
	A = a8
	goto b
ak:
	A = 20116832
	goto b
aj:
	A = 20116828
	goto b
al:
	a8 = 20116764
	goto am
af:
	bb = 0
	goto ai
ag:
	a9 = K
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(a9+20)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if cC&8220 != 0 {
		a9 = ar
		goto an
	}
	ba = ar
	goto ah
v:
	if s != 0 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	if c&3 != 0 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE&31 != 12 {
		J = c
		an = s
		ao = d
		ap = y
		aq = z
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bd = bc & -2
	as = bd
	f = bc
	g = bd
	goto w
x:
	N = as
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 19358548 {
		bf = N
		goto C
	}
	at = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if at != 0 {
		N = at
		goto ao
	}
	au = at
	goto y
z:
	m.StepsLeft = b - 1
	Fn5019(m, g, 19358548)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		k = c
		l = au
		n = d
		o = f
		p = g
		q = 0
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bg = c + 20
	if f&1 == 0 {
		goto ap
	}
	av = bg
aq:
	B = av
	aw = base.B2i32(av == 0)
	goto E
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(bg)))
	av = cK
	goto aq
F:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = base.B2i32(bh != 10)
	if bh != 10 {
		Y = B
		aI = bi
		goto N
	}
	C = bi
	goto G
H:
	O = 0
	cN = m.G1
	if cN == 2 {
		goto ar
	}
	Q = L
	bj = O
	bk = O
	bl = O
as:
	cW = m.G1
	if cW == 2 {
		goto at
	}
	ax = O
au:
	c3 = m.G1
	if c3 == 0 {
		goto av
	}
	R = bj
	S = bk
	az = bl
aw:
	c5 = m.G1
	bm = 0
	if base.B2i32(c5 == bm)|base.B2i32(ax == bm) != 0 {
		goto ax
	}
	T = Q
ay:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto az
	}
	bn = base.B2i32(T == 2)
aA:
	if bn != 0 {
		goto aB
	}
	bo = 1
aC:
	if bo != 0 {
		goto aD
	}
	br = R
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = 1
	dn = m.G1
	if dn == bv {
		k = B
		l = C
		n = d
		o = f
		p = g
		q = bv
		goto a
	}
	V = bu
	goto I
ar:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = cS
	bj = cU
	bk = cV
	bl = cT
	goto as
g:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bt
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = R
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	bu = 0
	goto f
at:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ax = c2
	goto au
av:
	c4 = m.G0
	ay = c4 - 16
	m.G0 = ay
	R = 2
	S = ay + 15
	az = ay
	goto aw
ax:
	m.StepsLeft = b - 1
	c6 = Fn10497(m, Q, S, 4875)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bs = Q
		bt = 0
		goto g
	}
	T = c6
	goto ay
az:
	bn = S
	goto aA
aB:
	bo = c8
	goto aC
aD:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ax == 1) != 0 {
		goto aG
	}
	bq = R
aH:
	br = bq
	goto aE
aG:
	m.StepsLeft = b - 1
	db = Fn9452(m, T)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dc = m.G1
	if dc == bp {
		bs = T
		bt = bp
		goto g
	}
	bq = db
	goto aH
aF:
	m.G0 = az + 16
	bu = br
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	goto K
L:
	W = 0
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	aA = 16942400
	X = e
	bw = W
	aB = W
	bx = W
aJ:
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	aC = W
aL:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
	aE = bw
	aF = bx
aN:
	dI = m.G1
	bz = 0
	if base.B2i32(dI == bz)|base.B2i32(aC == bz) != 0 {
		goto aO
	}
	t = aE
aP:
	dL = m.G1
	if dL == 0 {
		goto aQ
	}
	aG = aB
aR:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aC == 1) != 0 {
		goto aS
	}
aT:
	dQ = m.G1
	if dQ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d0 = m.G1
	if d0 == 1 {
		k = V
		l = C
		n = d
		o = f
		p = g
		q = 2
		goto a
	}
	aH = bG
	goto M
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	dw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aA = dv
	X = dz
	bw = dw
	aB = dx
	bx = dy
	goto aJ
i:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bF
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aF
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	bG = 0
	goto h
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aC = dG
	goto aL
aM:
	by = m.G0
	aD = by - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = X
	aE = by
	aF = aD
	goto aN
aO:
	m.StepsLeft = b - 1
	dJ = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bD = aE
		bE = aB
		bF = 0
		goto i
	}
	t = dJ
	goto aP
aQ:
	bA = t + 16
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if dM&32 != 0 {
		goto aV
	}
	bB = bA
aW:
	aG = bB
	goto aR
aV:
	dN = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dN
	goto aW
aS:
	m.StepsLeft = b - 1
	Fn9301(m, t, aG, aA, X)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dP = m.G1
	if dP == bC {
		bD = t
		bE = aG
		bF = bC
		goto i
	}
	goto aT
aU:
	m.G0 = aF + 16
	bG = t
	goto h
O:
	Z = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	ab = L
	bH = Z
	bI = Z
	bJ = Z
aY:
	ec = m.G1
	if ec == 2 {
		goto aZ
	}
	aJ = Z
a0:
	ej = m.G1
	if ej == 0 {
		goto a1
	}
	ac = bH
	ad = bI
	aL = bJ
a2:
	el = m.G1
	bK = 0
	if base.B2i32(el == bK)|base.B2i32(aJ == bK) != 0 {
		goto a3
	}
	ae = ab
a4:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto a5
	}
	bL = base.B2i32(ae == 2)
a6:
	if bL != 0 {
		goto a7
	}
	bM = 1
a8:
	if bM != 0 {
		goto a9
	}
	bP = ac
ba:
	et = m.G1
	if et == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eD = m.G1
	if eD == 1 {
		k = Y
		l = aI
		n = d
		o = f
		p = g
		q = 3
		goto a
	}
	j = bS
	goto P
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = d8
	bH = ea
	bI = eb
	bJ = d9
	goto aY
k:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bR
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ac
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	bS = 0
	goto j
aZ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aJ = ei
	goto a0
a1:
	ek = m.G0
	aK = ek - 16
	m.G0 = aK
	ac = 2
	ad = aK + 15
	aL = aK
	goto a2
a3:
	m.StepsLeft = b - 1
	em = Fn10497(m, ab, ad, 4875)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bQ = ab
		bR = 0
		goto k
	}
	ae = em
	goto a4
a5:
	bL = ad
	goto a6
a7:
	bM = eo
	goto a8
a9:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aJ == 1) != 0 {
		goto bc
	}
	bO = ac
bd:
	bP = bO
	goto ba
bc:
	m.StepsLeft = b - 1
	er = Fn9452(m, ae)
	a = m.M
	b = m.StepsLeft
	bN = 1
	es = m.G1
	if es == bN {
		bQ = ae
		bR = bN
		goto k
	}
	bO = er
	goto bd
bb:
	m.G0 = aL + 16
	bS = bP
	goto j
Q:
	u = d
	goto R
S:
	if u != 0 {
		aU = Y
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = j
	ag = e + 32
	goto T
U:
	ah = 0
	eH = m.G1
	if eH == 2 {
		goto be
	}
	aM = 16942697
	ai = ag
	bT = ah
	aN = ah
	bU = ah
bf:
	eR = m.G1
	if eR == 2 {
		goto bg
	}
	aO = ah
bh:
	eY = m.G1
	if eY == 0 {
		goto bi
	}
	aQ = bT
	aR = bU
bj:
	eZ = m.G1
	bW = 0
	if base.B2i32(eZ == bW)|base.B2i32(aO == bW) != 0 {
		goto bk
	}
	v = aQ
bl:
	e2 = m.G1
	if e2 == 0 {
		goto bm
	}
	aS = aN
bn:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aO == 1) != 0 {
		goto bo
	}
bp:
	e7 = m.G1
	if e7 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fh = m.G1
	if fh == 1 {
		k = ag
		l = j
		n = u
		o = f
		p = g
		q = 4
		goto a
	}
	aT = b3
	goto V
be:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 20
	eL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(F)))
	eN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aM = eM
	ai = eQ
	bT = eN
	aN = eO
	bU = eP
	goto bf
m:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = b2
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aR
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	b3 = 0
	goto l
bg:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aO = eX
	goto bh
bi:
	bV = m.G0
	aP = bV - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ai
	aQ = bV
	aR = aP
	goto bj
bk:
	m.StepsLeft = b - 1
	e0 = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		b0 = aQ
		b1 = aN
		b2 = 0
		goto m
	}
	v = e0
	goto bl
bm:
	bX = v + 16
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if e3&32 != 0 {
		goto br
	}
	bY = bX
bs:
	aS = bY
	goto bn
br:
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = e4
	goto bs
bo:
	m.StepsLeft = b - 1
	Fn9301(m, v, aS, aM, ai)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	e6 = m.G1
	if e6 == bZ {
		b0 = v
		b1 = aS
		b2 = bZ
		goto m
	}
	goto bp
bq:
	m.G0 = aR + 16
	b3 = v
	goto l
X:
	fk = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fk
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	aj = e + 16
	goto Y
Z:
	ak = 0
	fm = m.G1
	if fm == 2 {
		goto bt
	}
	aV = 16942910
	al = aj
	b4 = ak
	aW = ak
	b5 = ak
bu:
	fw = m.G1
	if fw == 2 {
		goto bv
	}
	aX = ak
bw:
	fD = m.G1
	if fD == 0 {
		goto bx
	}
	aZ = b4
	a0 = b5
by:
	fE = m.G1
	b7 = 0
	if base.B2i32(fE == b7)|base.B2i32(aX == b7) != 0 {
		goto bz
	}
	w = aZ
bA:
	fH = m.G1
	if fH == 0 {
		goto bB
	}
	a1 = aW
bC:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(aX == 1) != 0 {
		goto bD
	}
bE:
	fM = m.G1
	if fM == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fW = m.G1
	if fW == 1 {
		k = aj
		l = j
		n = u
		o = f
		p = g
		q = 5
		goto a
	}
	cf = ce
	goto aa
bt:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	fs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aV = fr
	al = fv
	b4 = fs
	aW = ft
	b5 = fu
	goto bu
o:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = cd
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 20
	ce = 0
	goto n
bv:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aX = fC
	goto bw
bx:
	b6 = m.G0
	aY = b6 - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = al
	aZ = b6
	a0 = aY
	goto by
bz:
	m.StepsLeft = b - 1
	fF = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cb = aZ
		cc = aW
		cd = 0
		goto o
	}
	w = fF
	goto bA
bB:
	b8 = w + 16
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if fI&32 != 0 {
		goto bG
	}
	b9 = b8
bH:
	a1 = b9
	goto bC
bG:
	fJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = fJ
	goto bH
bD:
	m.StepsLeft = b - 1
	Fn9301(m, w, a1, aV, al)
	a = m.M
	b = m.StepsLeft
	ca = 1
	fL = m.G1
	if fL == ca {
		cb = w
		cc = a1
		cd = ca
		goto o
	}
	goto bE
bF:
	m.G0 = a0 + 16
	ce = w
	goto n
ab:
	m.G0 = e + 48
	m.StepsLeft = b
	return am
ac:
	m.StepsLeft = b - 1
	Fn5020(m, J, 16797337)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		k = J
		l = an
		n = ao
		o = ap
		p = aq
		q = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, bq, br, bs, bt, bu, k, bv, bw, bx, by, bz, bA, bB, bC, o int32
	var p, x, P, q, Q, aw, R, bD, bE, bF, bG, bH, bI, bJ, d, bK int32
	var bL, S, j, bM, ax, r, bN, bO, bP, bQ, bR, T, bS, bT, bU, ay int32
	var az, aA, bV, bW, bX, bY, bZ, b0, b1, aB, b2, b3, U, aC, aD, b4 int32
	var V, aE, y, z, n, W, b5, b6, aF, aG, X, b7, A, b8, aH, aI int32
	var b9, ca, cb, aJ, Y, cc, cd, ce, cf, cg, ch, ci, Z, cj, ck, cl int32
	var aK, cm, aa, cn, ab, co, e, cp, cq, aL, cr, c, cs, ct, ac, cu int32
	var aM, cv, cw, cx, cy, cz, ad, cA, cB, cC, s, ae, aN, cD, cE, cF int32
	var cG, cH, cI, cJ, aO, cK, cL, B, cM, aP, aQ, cN, cO, aR, cP, aS int32
	var cQ, cR, cS, cT, cU, cV, af, cW, cX, cY, aT, cZ, aU, c0, C, c1 int32
	var D, c2, aV, c3, c4, c5, c6, c7, E, c8, c9, da, db, ag, ah, t int32
	var aW, dc, dd, de, df, dg, dh, di, aX, dj, dk, ai, aj, dl, aY, dm int32
	var dn, aZ, do, dp, dq, dr, ds, dt, du, F, dv, dw, dx, a0, dy, a1 int32
	var ak, dz, a2, dA, dB, dC, dD, dE, al, dF, dG, dH, u, am, a3, dI int32
	var dJ, dK, dL, dM, dN, dO, a4, dP, dQ, G, dR, a5, a6, dS, dT, a7 int32
	var dU, a8, dV, dW, dX, dY, dZ, d0, an, d1, d2, d3, a9, d4, ba, d5 int32
	var H, d6, bb, bc, ao, d7, bd, d8, d9, ea, eb, ec, ap, ed, ee, ef int32
	var v, aq, be, eg, eh, ei, ej, ek, el, em, bf, en, eo, I, ep, bg int32
	var bh, eq, er, bi, es, bj, et, eu, ev, ew, ex, ey, ar, ez, eA, eB int32
	var bk, eC, bl, eD, eE, J, eF, eG, eH, w, eI, eJ, eK, bm, eL, eM int32
	var eN, eO, eP, K, eQ, eR, eS, eT, as, at, L, bn, eU, eV, eW, eX int32
	var eY, eZ, e0, bo, e1, e2, au, av, e3, bp, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, N, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, f int32
	var g, h, i, fo, fp, fq, fr, fs, ft, l, fu, fv, fw int32
	var fx, fy int64
	_, _, _, _, _, _ = b4, b9, eG, e4, fi, fn
	O = 0
	bq = m.G1
	if bq == 2 {
		goto k
	}
	o = l0
	p = l1
	x = l2
	P = l3
	q = l4
	Q = l5
	aw = O
	R = O
l:
	bD = m.G1
	if bD == 2 {
		goto m
	}
	d = O
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	j = aw
p:
	bM = m.G1
	ax = 0
	if base.B2i32(bM == ax)|base.B2i32(d == ax) != 0 {
		goto q
	}
	aa = R
r:
	cn = m.G1
	if cn != 0 {
		goto s
	}
	ab = base.B2i32(aa == 0)
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	e = ab
v:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	c = p
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	ac = o
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	aU = ac
B:
	c0 = m.G1
	if c0 != 0 {
		goto C
	}
	C = base.B2i32(x == 0)
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	D = C
F:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	a1 = D
H:
	ak = a1
I:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	ba = ak
K:
	d5 = m.G1
	if d5 != 0 {
		goto L
	}
	H = base.B2i32(q == 0)
M:
	d6 = m.G1
	if d6 == 0 {
		goto N
	}
	ao = H
O:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
	bl = ao
Q:
	eD = m.G1
	if eD == 0 {
		goto R
	}
	J = bl
S:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	w = J
c:
	eI = m.G1
	if eI == 0 {
		goto V
	}
W:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
Y:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 8) != 0 {
		goto Z
	}
aa:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 9) != 0 {
		goto ab
	}
b:
	fm = m.G1
	if fm == 0 {
		goto ac
	}
	m.StepsLeft = b
	return
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 32
	bu = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	by = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = bv
	p = bC
	x = bw
	P = bx
	q = by
	Q = bz
	aw = bA
	R = bB
	goto l
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = i
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = h
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 32
	m.StepsLeft = b
	return
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	d = bJ
	goto n
o:
	bL = m.G0
	S = bL - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = -1
	j = S
	goto p
q:
	r = 0
	bN = m.G1
	if bN == 2 {
		goto ad
	}
	ay = r
	az = r
	aA = r
ae:
	bV = m.G1
	if bV == 2 {
		goto af
	}
	aB = r
ag:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
	y = r
	z = ay
	n = az
	W = aA
ai:
	b5 = m.G1
	if b5 == 0 {
		goto aj
	}
	aF = W
ak:
	aG = z
	X = aF
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = m.G1
	if b7 == 0 {
		goto am
	}
	A = aG
an:
	b8 = m.G1
	aH = 0
	if base.B2i32(b8 == aH)|base.B2i32(aB == aH) != 0 {
		goto ao
	}
ap:
	cb = m.G1
	if cb == 0 {
		goto aq
	}
ar:
	Y = A
d:
	cc = m.G1
	if cc == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		f = o
		g = p
		h = R
		i = 0
		goto a
	}
	aa = aK
	goto r
ad:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	bT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ay = bU
	az = bS
	aA = bT
	goto ae
at:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aI
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = n
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = A
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	aK = 0
	goto e
af:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aB = b1
	goto ag
ah:
	b3 = m.G0
	U = b3 - 16
	m.G0 = U
	m.StepsLeft = b - 1
	aC = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	aD = 1
	b4 = 20111964
	V = *(*int32)(unsafe.Add(a, _consts[46]))
	if V != 0 {
		goto au
	}
	aE = aD
av:
	*(*int32)(unsafe.Add(a, _consts[46])) = aE
	*(*int32)(unsafe.Add(a, uint32(U))) = aC
	y = aC
	z = aD
	n = U
	W = V
	goto ai
au:
	aE = V
	goto av
aj:
	if W == 0 {
		goto aw
	}
	if y != 0 {
		goto ax
	}
ay:
	aF = 100
	goto ak
aw:
	*(*int32)(unsafe.Add(a, _consts[47])) = y
	Y = z
	goto d
ax:
	b6 = *(*int32)(unsafe.Add(a, _consts[47]))
	if y == b6 {
		Y = z
		goto d
	}
	goto ay
am:
	fx = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(n))) = fy
	A = 0
	goto an
ao:
	aI = 0
	m.StepsLeft = b - 1
	b9 = Fn12371(m, n, aI)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto at
	}
	goto ap
aq:
	aJ = X - 1
	if aJ != 0 {
		aG = A
		X = aJ
		goto al
	}
	goto ar
as:
	m.G0 = n + 16
	aK = Y
	goto e
s:
	ab = aa
	goto t
u:
	if ab != 0 {
		goto b
	}
	e = j + 28
	goto v
w:
	m.StepsLeft = b - 1
	cq = Fn5008(m, o, p, e)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cr = m.G1
	if cr == aL {
		f = o
		g = p
		h = e
		i = aL
		goto a
	}
	c = cq
	goto x
y:
	ct = base.B2i32(c == 0)
	if c == 0 {
		goto b
	}
	ac = ct
	goto z
A:
	aM = 0
	cv = m.G1
	if cv == 2 {
		goto az
	}
	s = 16994948
	ae = c
	aN = aM
aA:
	cD = m.G1
	if cD == 2 {
		goto aB
	}
	aO = aM
aC:
	cK = m.G1
	if cK == 0 {
		goto aD
	}
	B = aN
aE:
	cM = m.G1
	aP = 0
	if base.B2i32(cM == aP)|base.B2i32(aO == aP) != 0 {
		goto aF
	}
	aR = s
aG:
	cP = m.G1
	if cP == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cZ = m.G1
	if cZ == 1 {
		f = ac
		g = c
		h = e
		i = 2
		goto a
	}
	aU = aT
	goto B
az:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	cB = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	s = cA
	ae = cB
	aN = cC
	goto aA
aI:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(af))) = s
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = B
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	aT = 0
	goto f
aB:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aO = cJ
	goto aC
aD:
	m.StepsLeft = b - 1
	cL = Fn12614(m, s)
	a = m.M
	b = m.StepsLeft
	B = cL
	goto aE
aF:
	aQ = 1
	m.StepsLeft = b - 1
	cN = Fn12575(m, s, aQ, B, ae)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == aQ {
		goto aI
	}
	aR = cN
	goto aG
aH:
	if aR != B {
		goto aJ
	}
	aS = 0
aK:
	aT = aS
	goto f
aJ:
	aS = -1
	goto aK
C:
	C = aU
	goto D
E:
	if C != 0 {
		ak = C
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	D = j + 16
	goto F
G:
	aV = 0
	c3 = m.G1
	if c3 == 2 {
		goto aL
	}
	ag = c
	ah = 16945371
	t = D
	aW = aV
aM:
	dc = m.G1
	if dc == 2 {
		goto aN
	}
	aX = aV
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	aj = aW
aQ:
	dl = m.G1
	aY = 0
	if base.B2i32(dl == aY)|base.B2i32(aX == aY) != 0 {
		goto aR
	}
	aZ = t
aS:
	do = m.G1
	if do == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dy = m.G1
	if dy == 1 {
		f = D
		g = c
		h = e
		i = 3
		goto a
	}
	a1 = a0
	goto H
aL:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	da = *(*int32)(unsafe.Add(a, uint32(E)+8))
	db = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ag = c8
	ah = c9
	t = da
	aW = db
	goto aM
aU:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aj
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	a0 = 0
	goto g
aN:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aX = di
	goto aO
aP:
	dk = m.G0
	ai = dk - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = t
	aj = ai
	goto aQ
aR:
	m.StepsLeft = b - 1
	dm = Fn12335(m, ag, ah, t)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto aU
	}
	aZ = dm
	goto aS
aT:
	m.G0 = aj + 16
	a0 = aZ
	goto g
J:
	a2 = 0
	dA = m.G1
	if dA == 2 {
		goto aV
	}
	u = P
	am = c
	a3 = a2
aW:
	dI = m.G1
	if dI == 2 {
		goto aX
	}
	a4 = a2
aY:
	dP = m.G1
	if dP == 0 {
		goto aZ
	}
	G = a3
a0:
	dR = m.G1
	a5 = 0
	if base.B2i32(dR == a5)|base.B2i32(a4 == a5) != 0 {
		goto a1
	}
	a7 = u
a2:
	dU = m.G1
	if dU == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		f = ak
		g = c
		h = e
		i = 4
		goto a
	}
	ba = a9
	goto K
aV:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	dG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(al)+8))
	u = dF
	am = dG
	a3 = dH
	goto aW
a4:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = G
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 12
	a9 = 0
	goto h
aX:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	a4 = dO
	goto aY
aZ:
	m.StepsLeft = b - 1
	dQ = Fn12614(m, u)
	a = m.M
	b = m.StepsLeft
	G = dQ
	goto a0
a1:
	a6 = 1
	m.StepsLeft = b - 1
	dS = Fn12575(m, u, a6, G, am)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == a6 {
		goto a4
	}
	a7 = dS
	goto a2
a3:
	if a7 != G {
		goto a5
	}
	a8 = 0
a6:
	a9 = a8
	goto h
a5:
	a8 = -1
	goto a6
L:
	H = ba
	goto M
N:
	if H != 0 {
		w = H
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bc = base.B2i32(bb == 0)
	if bb == 0 {
		w = bc
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = Q
	ao = bc
	goto O
P:
	bd = 0
	d8 = m.G1
	if d8 == 2 {
		goto a7
	}
	v = 16995060
	aq = c
	be = bd
a8:
	eg = m.G1
	if eg == 2 {
		goto a9
	}
	bf = bd
ba:
	en = m.G1
	if en == 0 {
		goto bb
	}
	I = be
bc:
	ep = m.G1
	bg = 0
	if base.B2i32(ep == bg)|base.B2i32(bf == bg) != 0 {
		goto bd
	}
	bi = v
be:
	es = m.G1
	if es == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eC = m.G1
	if eC == 1 {
		f = ao
		g = c
		h = e
		i = 5
		goto a
	}
	bl = bk
	goto Q
a7:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(ap)))
	ee = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	v = ed
	aq = ee
	be = ef
	goto a8
bg:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = v
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = I
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	bk = 0
	goto i
a9:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bf = em
	goto ba
bb:
	m.StepsLeft = b - 1
	eo = Fn12614(m, v)
	a = m.M
	b = m.StepsLeft
	I = eo
	goto bc
bd:
	bh = 1
	m.StepsLeft = b - 1
	eq = Fn12575(m, v, bh, I, aq)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == bh {
		goto bg
	}
	bi = eq
	goto be
bf:
	if bi != I {
		goto bh
	}
	bj = 0
bi:
	bk = bj
	goto i
bh:
	bj = -1
	goto bi
R:
	eE = *(*int32)(unsafe.Add(a, uint32(j)+24))
	J = eE
	goto S
T:
	m.StepsLeft = b - 1
	eG = Fn12335(m, c, q, J)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = J
		g = c
		h = e
		i = 6
		goto a
	}
	goto U
V:
	eJ = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(j))) = eJ
	goto W
X:
	bm = 0
	eL = m.G1
	if eL == 2 {
		goto bj
	}
	as = c
	at = 17014622
	L = j
	bn = bm
bk:
	eU = m.G1
	if eU == 2 {
		goto bl
	}
	bo = bm
bm:
	e1 = m.G1
	if e1 == 0 {
		goto bn
	}
	av = bn
bo:
	e3 = m.G1
	bp = 0
	if base.B2i32(e3 == bp)|base.B2i32(bo == bp) != 0 {
		goto bp
	}
bq:
	e6 = m.G1
	if e6 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fg = m.G1
	if fg == 1 {
		f = w
		g = c
		h = e
		i = 7
		goto a
	}
	goto Y
bj:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(K)))
	eR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	as = eQ
	at = eR
	L = eS
	bn = eT
	goto bk
bs:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(N))) = as
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = av
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 16
	goto j
bl:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bo = e0
	goto bm
bn:
	e2 = m.G0
	au = e2 - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = L
	av = au
	goto bo
bp:
	m.StepsLeft = b - 1
	e4 = Fn12335(m, as, at, L)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bs
	}
	goto bq
br:
	m.G0 = av + 16
	goto j
Z:
	m.StepsLeft = b - 1
	fi = Fn11371(m, 0, c)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		f = w
		g = c
		h = e
		i = 8
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5014(m, c)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		f = w
		g = c
		h = e
		i = 9
		goto a
	}
	goto b
ac:
	m.StepsLeft = b - 1
	fn = Fn12324(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bi, bj, bk, bl, bm, e, bn, bo, bp, bq, br, bs, bt, f, g int32
	var S, ao, ap, aq, ar, bu, bv, bw, bx, by, bz, bA, l, bB, bC, d int32
	var h, bD, T, as, at, au, av, bE, bF, aw, bG, U, i, c, V, G int32
	var W, bH, ax, bI, bJ, j, bK, bL, ay, bM, bN, bO, bP, bQ, az, bR int32
	var bS, H, aA, bT, bU, X, bV, bW, bX, bY, bZ, b0, b1, b2, aB, b3 int32
	var b4, aC, b5, b6, b7, b8, b9, ca, cb, aD, cc, cd, ce, aE, aF, cf int32
	var r, cg, aG, Y, ch, ci, cj, Z, ck, cl, cm, aa, I, cn, co, s int32
	var cp, t, cq, cr, cs, ct, cu, J, cv, cw, cx, cy, u, aH, aI, aJ int32
	var cz, cA, cB, cC, cD, cE, cF, aK, cG, cH, aL, aM, aN, aO, cI, aP int32
	var aQ, aR, cJ, cK, cL, ab, aS, ac, ad, ae, aT, aU, af, cM, aV, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, K, cV, cW, cX, aW, cY, ag, cZ, c0 int32
	var c1, ah, ai, c2, v, c3, c4, c5, c6, c7, n, c8, c9, da, db, dc int32
	var dd, o, w, aX, aY, aZ, a0, de, df, dg, dh, di, dj, dk, aj, dl int32
	var a1, a2, ak, a3, L, a4, x, dm, dn, do, N, dp, dq, dr, O, ds int32
	var dt, P, du, a5, a6, dv, dw, a7, dx, a8, a9, dy, ba, dz, dA, dB int32
	var bb, Q, dC, dD, bc, bd, dE, dF, dG, dH, dI, dJ, p, dK, dL, dM int32
	var dN, be, y, bf, dO, dP, al, dQ, bg, am, an, bh, dR, z, dS, dT int32
	var R, dU, dV, dW, dX, dY, A, B, C, D, E, F, dZ, d0, d1, d2 int32
	var d3, d4, k, d5, d6, d7 int32
	_ = dv
	q = 0
	bi = m.G1
	if bi == 2 {
		goto h
	}
	f = l0
	g = l1
	S = l2
	ao = q
	ap = q
	aq = q
	ar = q
i:
	bu = m.G1
	if bu == 2 {
		goto j
	}
	l = q
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	i = S
	c = ao
	V = ap
	G = aq
	W = ar
m:
	bH = m.G1
	ax = 0
	if base.B2i32(bH == ax)|base.B2i32(l == ax) != 0 {
		goto n
	}
	j = V
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
q:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	r = G
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	Y = j
u:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	Z = f
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	aa = Z
	I = Y
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	s = i
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
	ag = aa
C:
	cZ = m.G1
	if cZ == 0 {
		goto D
	}
	ah = ag
	ai = g
E:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
G:
	be = s
	y = I
	bf = W
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 28
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bn
	g = bt
	S = bo
	ao = bp
	ap = bq
	aq = br
	ar = bs
	goto i
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = F
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = W
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 28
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
	l = bA
	goto k
l:
	bC = m.G0
	d = bC - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	as = 12
	at = *(*int32)(unsafe.Add(a, uint32(h+as)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h+28)))
	av = *(*int32)(unsafe.Add(a, uint32(au+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(av+44)))
	bF = *(*int32)(unsafe.Add(a, uint32(au+as)))
	aw = base.B2i32(bE != bF)
	if aw == T {
		goto J
	}
	U = T
K:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	i = h
	c = d
	V = U
	G = aw
	W = at
	goto m
J:
	bG = *(*int32)(unsafe.Add(a, uint32(av+48)))
	U = bG
	goto K
n:
	m.StepsLeft = b - 1
	bI = Fn5715(m, 65560)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		A = f
		B = g
		C = i
		D = V
		E = G
		F = 0
		goto a
	}
	j = bI
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	goto q
r:
	ay = 0
	bM = m.G1
	if bM == 2 {
		goto L
	}
	H = j
	aA = ay
M:
	bT = m.G0
	bU = m.G1
	if bU != 0 {
		goto N
	}
	X = bT
O:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto P
	}
	aB = ay
Q:
	if base.B2i32(bV == 0)|base.B2i32(aB == 0) != 0 {
		goto R
	}
	aC = H
S:
	b5 = m.G1
	if b5 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = 1
	cf = m.G1
	if cf == aF {
		A = f
		B = g
		C = i
		D = j
		E = G
		F = aF
		goto a
	}
	r = aE
	goto s
U:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = H
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = X
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	aE = 0
	goto e
L:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 8
	bQ = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	bS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	H = bR
	aA = bS
	goto M
N:
	X = aA
	goto O
P:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aB = b2
	goto Q
R:
	m.StepsLeft = b - 1
	b3 = Fn12298(m, H)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto U
	}
	aC = b3
	goto S
T:
	m.G0 = X
	aE = aC
	goto e
t:
	if r != 0 {
		aa = f
		I = j
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aG = i + 12
	*(*int32)(unsafe.Add(a, uint32(aG))) = c
	Y = aG
	goto u
v:
	m.StepsLeft = b - 1
	ci = m.T0[f].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		A = f
		B = g
		C = i
		D = Y
		E = r
		F = 2
		goto a
	}
	Z = ci
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = i
	y = cl
	bf = cm
	goto H
z:
	co = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = co
	goto A
B:
	t = 0
	cq = m.G1
	if cq == 2 {
		goto V
	}
	u = s
	aH = t
	aI = t
	aJ = t
W:
	cz = m.G1
	if cz == 2 {
		goto X
	}
	aK = t
Y:
	cG = m.G1
	cH = m.G1
	if cH != 0 {
		goto Z
	}
	aL = 12
	aM = *(*int32)(unsafe.Add(a, uint32(u+aL)))
	aN = 16
	aO = aM + aN
	cI = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(u+28)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+aN)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aR+44)))
	cK = *(*int32)(unsafe.Add(a, uint32(aQ+aL)))
	if cJ == cK {
		goto aa
	}
	ab = aP
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(aM+20)))
	ac = cI
	ad = aS
	ae = ab
	aT = base.B2i32(ab == aS)
ac:
	if aT != 0 {
		goto ad
	}
	aU = 1
ae:
	af = 0
	cM = m.G1
	if base.B2i32(cM == af)|base.B2i32(aK == af) != 0 {
		goto af
	}
	aV = af
ag:
	if aV != 0 {
		goto ah
	}
ai:
	cO = m.G1
	if cO == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cY = m.G1
	if cY == 1 {
		A = aa
		B = g
		C = s
		D = I
		E = r
		F = 3
		goto a
	}
	ag = aW
	goto C
V:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(J)))
	cw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	u = cv
	aH = cy
	aI = cw
	aJ = cx
	goto W
ak:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ac
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	aW = 0
	goto f
X:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aK = cF
	goto Y
Z:
	ac = aH
	ad = aI
	ae = aJ
	aT = t
	goto ac
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(aR+48)))
	ab = cL
	goto ab
ad:
	aU = cG
	goto ae
af:
	aV = aU
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn11382(m, u, ad, ae)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ak
	}
	goto ai
aj:
	aW = ac
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ah = c1
	ai = c0
	goto E
F:
	v = 0
	c3 = m.G1
	if c3 == 2 {
		goto al
	}
	o = ah
	w = ai
	aX = v
	aY = v
	aZ = v
	a0 = v
am:
	de = m.G1
	if de == 2 {
		goto an
	}
	aj = v
ao:
	dl = m.G1
	if dl == 0 {
		goto ap
	}
	ak = aX
	a3 = aZ
	L = a0
aq:
	a4 = aY
	x = a3
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = m.G1
	if dm == 0 {
		goto as
	}
	N = a4
at:
	dp = m.G1
	if dp == 0 {
		goto au
	}
	O = N
av:
	ds = m.G1
	if ds == 0 {
		goto aw
	}
	P = O
ax:
	du = m.G1
	a5 = 0
	if base.B2i32(du == a5)|base.B2i32(aj == a5) != 0 {
		goto ay
	}
az:
	a7 = P
aA:
	dx = m.G1
	if dx == 0 {
		goto aB
	}
	a9 = a7
aC:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aj == 1) != 0 {
		goto aD
	}
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
	bb = x
aG:
	Q = bb
aH:
	dC = m.G1
	if dC == 0 {
		goto aI
	}
c:
	dN = m.G1
	if dN == 1 {
		A = ah
		B = ai
		C = s
		D = I
		E = r
		F = 4
		goto a
	}
	goto G
al:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 24
	c7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	da = *(*int32)(unsafe.Add(a, uint32(n)+8))
	db = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+20))
	o = c8
	w = c9
	aX = dd
	aY = da
	aZ = db
	a0 = dc
	goto am
g:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bd
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ak
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 24
	goto c
an:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aj = dk
	goto ao
ap:
	a1 = o + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == w {
		goto c
	}
	ak = o + 20
	a3 = a2
	L = a1
	goto aq
as:
	dn = *(*int32)(unsafe.Add(a, uint32(x+16)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	N = base.B2i32(do&2147418113 == 1431633921)
	goto at
au:
	if N != 0 {
		a9 = N
		goto aC
	}
	dq = *(*int32)(unsafe.Add(a, uint32(o+16)))
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	O = base.B2i32(dq&(dr^-1) == 0)
	goto av
aw:
	if O != 0 {
		a7 = O
		goto aA
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o+28)))
	P = dt
	goto ax
ay:
	a6 = 0
	m.StepsLeft = b - 1
	dv = Fn9968(m, P, a6)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bc = P
		bd = a6
		goto g
	}
	goto az
aB:
	a8 = x + 28
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	Q = a8
	goto aH
aD:
	m.StepsLeft = b - 1
	Fn10982(m)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dz = m.G1
	if dz == ba {
		bc = a9
		bd = ba
		goto g
	}
	goto aE
aF:
	dB = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = dB
	goto aG
aI:
	dD = base.B2i32(w != Q)
	if w != Q {
		a4 = dD
		x = Q
		goto ar
	}
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(be+12))) = bf
	dP = m.G0
	al = dP - 16
	m.G0 = al
	if y == 0 {
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[52]))
	if dQ != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn12630(m, y)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = al + 16
	dV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dV != 0 {
		goto aK
	}
aL:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.G0 = c + 48
	m.StepsLeft = b
	return dY
aJ:
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	if bg == 0 {
		goto aM
	}
	z = bg
aN:
	if z == 0 {
		R = z
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, _consts[53]))
	if dS != 0 {
		R = z
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn5640(m, dT, y)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	dU = Fn5522(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, dU, y)
	a = m.M
	b = m.StepsLeft
	goto d
aM:
	m.StepsLeft = b - 1
	am = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	an = 0
	if am == an {
		R = an
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if bh == 0 {
		R = an
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	z = dR
	goto aN
aK:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	goto aL
}
func Fn5373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bu, bv, bw, bx, by, d, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var c, n, o, at, t, au, R, av, aw, bI, bJ, bK, bL, bM, bN, bO int32
	var S, bP, bQ, T, bR, bS, x, bT, y, bU, ax, z, bV, U, p, ay int32
	var az, aA, aB, V, aC, aD, aE, W, aF, aG, bW, u, aH, X, Y, A int32
	var B, v, bX, q, aI, bY, bZ, C, aJ, r, b0, aK, D, Z, aL, aa int32
	var aM, b1, b2, aN, E, b3, b4, b5, b6, b7, i, b8, b9, ca, cb, cc int32
	var cd, ce, ab, j, ac, ad, aO, aP, aQ, cf, cg, ch, ci, cj, ck, cl int32
	var aR, cm, ae, af, cn, aS, f, aT, F, aU, co, cp, ag, cq, G, aV int32
	var aW, cr, ah, H, cs, aX, ai, ct, aY, cu, cv, aZ, cw, a0, aj, a1 int32
	var I, cx, cy, ak, cz, cA, cB, cC, cD, cE, cF, k, cG, cH, cI, a2 int32
	var cJ, w, cK, a3, a4, J, al, am, cL, a5, an, a6, cM, a7, a8, s int32
	var K, L, N, cN, a9, ao, ap, cO, ba, bb, bc, bd, aq, l, ar, be int32
	var g, cP, bf, bg, O, P, cQ, bh, cR, cS, bi, cT, bj, bk, cU, bl int32
	var cV, cW, as, bm, Q, bn, bo, bp, bq, br, bs, bt, cX, cY, cZ, c0 int32
	var c1, c2, e, c3, c4, c5 int32
	h = 0
	bu = m.G1
	if bu == 2 {
		goto j
	}
	c = l0
	n = l1
	o = l2
	at = h
	t = h
	au = h
	R = h
	av = h
	aw = h
k:
	bI = m.G1
	if bI == 2 {
		goto l
	}
	S = h
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	Y = at
	A = au
	B = av
	v = aw
o:
	bX = m.G1
	if bX|A == 0 {
		goto p
	}
	b2 = m.G1
	aN = 0
	if base.B2i32(b2 == aN)|base.B2i32(S == aN) != 0 {
		goto q
	}
	w = Y
r:
	cK = m.G1
	if cK == 0 {
		goto s
	}
	a4 = A
t:
	J = w
	al = t
	am = a4
e:
	cL = m.G1
	if cL == 0 {
		goto u
	}
	a7 = c
	a8 = am
v:
	s = a7
	K = J
	L = al
	N = a8
c:
	cN = m.G1
	if cN == 0 {
		goto w
	}
	ba = K
	bb = L
	bc = N
	bd = R
	aq = B
x:
	l = ba
	ar = bb
	be = bc
	g = bd
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto z
	}
	O = ar
	P = be
A:
	cQ = m.G1
	if aq != 0 {
		goto B
	}
	bh = 1
C:
	if bh != 0 {
		goto D
	}
	bk = O
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
f:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 36
	by = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = bz
	n = bH
	o = bA
	at = bB
	t = bC
	au = bD
	R = bE
	av = bF
	aw = bG
	goto k
g:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bt
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bs
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 36
	m.StepsLeft = b
	return 0
l:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	S = bO
	goto m
n:
	if o == 0 {
		goto H
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o+68)))
	T = bQ & 16777215
I:
	if n != 0 {
		goto J
	}
	if c&3 == 0 {
		p = c
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bS == 0 {
		goto K
	}
	x = c + 1
	if x&3 == 0 {
		p = x
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bT == 0 {
		u = x
		goto b
	}
	y = c + 2
	if y&3 == 0 {
		p = y
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bU == 0 {
		u = y
		goto b
	}
	ax = 3
	z = c + ax
	if z&ax == 0 {
		p = z
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bV == 0 {
		u = z
		goto b
	}
	U = c + 4
	if U&3 != 0 {
		u = U
		goto b
	}
	p = U
a:
	ay = p - 5
	az = p - 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 4
	aB = ay + aA
	V = az + aA
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	aD = -2139062144
	if (16843008-aC|aC)&aD == aD {
		ay = aB
		az = V
		goto L
	}
	aE = aB
	W = V
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 1
	aG = aE + aF
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bW != 0 {
		aE = aG
		W = W + aF
		goto M
	}
	u = aG
b:
	aH = u - c
N:
	X = aH
O:
	Y = X
	A = base.B2i32(2 < uint32(T))
	B = T
	v = X + c
	goto o
H:
	T = 0
	goto I
J:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	X = bR
	goto O
K:
	aH = 0
	goto N
p:
	q = v - 1
	aI = t
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = base.B2i32(uint32(q) < uint32(c))
	if uint32(q) < uint32(c) {
		s = c
		K = q
		L = aI
		N = bY
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	C = q - 1
	if bZ == 47 {
		q = C
		aI = C
		goto P
	}
	aJ = C
	r = C
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = base.B2i32(uint32(r) < uint32(c))
	if uint32(r) < uint32(c) {
		s = c
		K = aJ
		L = r
		N = b0
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	D = r - 1
	if aK != 47 {
		aJ = aK
		r = D
		goto Q
	}
	Z = D + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = base.B2i32(uint32(c) < uint32(Z))
	if aL == 0 {
		goto S
	}
	aa = Z - 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	b1 = base.B2i32(aM == 47)
	if aM == 47 {
		Z = aa
		goto R
	}
	J = aa + 1
	al = D
	am = b1
	goto e
S:
	J = c
	al = D
	am = aL
	goto e
q:
	E = 0
	b3 = m.G1
	if b3 == 2 {
		goto T
	}
	ab = c
	j = v
	ac = 1
	ad = o
	aO = E
	aP = E
	aQ = E
U:
	cf = m.G1
	if cf == 2 {
		goto V
	}
	aR = E
W:
	cm = m.G1
	if cm == 0 {
		goto X
	}
	ae = aO
	af = aP
Y:
	cn = m.G1
	if cn == 0 {
		goto Z
	}
	aS = af
aa:
	f = ab
	aT = ae
	F = aS
	aU = aQ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto ac
	}
	ag = aT
ad:
	cq = m.G1
	if cq == 0 {
		goto ae
	}
	ah = ag
	H = aU
af:
	cs = m.G1
	if H != 0 {
		goto ag
	}
	aX = 1
ah:
	ai = 0
	ct = m.G1
	if base.B2i32(ct == ai)|base.B2i32(aR == ai) != 0 {
		goto ai
	}
	aY = ai
aj:
	if aY != 0 {
		goto ak
	}
	aZ = ah
al:
	cw = m.G1
	if cw != 0 {
		goto am
	}
	a0 = aZ + f
an:
	aj = F
	a1 = H
	I = a0
ao:
	cx = m.G1
	if cx == 0 {
		goto ap
	}
aq:
	ak = aj
h:
	cz = m.G1
	if cz == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cJ = m.G1
	if cJ == 1 {
		bn = c
		bo = Y
		bp = t
		bq = A
		br = R
		bs = B
		bt = 0
		goto g
	}
	w = a2
	goto r
T:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 28
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = b8
	j = ce
	ac = b9
	ad = ca
	aO = cb
	aP = cc
	aQ = cd
	goto U
as:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = H
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 28
	a2 = 0
	goto i
V:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aR = cl
	goto W
X:
	ae = base.B2i32(uint32(j) <= uint32(ab))
	af = 0
	goto Y
Z:
	if ae != 0 {
		ak = af
		goto h
	}
	aS = 0
	goto aa
ac:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ag = base.B2i32(cp != 47)
	goto ad
ae:
	if ag != 0 {
		ah = 1
		H = base.B2i32(ac == 0)
		goto af
	}
	G = f + 1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(G) {
		ak = F
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aW = G + 1
	cr = base.B2i32(aV == 47)
	if aV == 47 {
		G = aW
		goto at
	}
	aj = f
	a1 = cr
	I = aW - 1
	goto ao
ag:
	aX = cs
	goto ah
ai:
	aY = aX
	goto aj
ak:
	m.StepsLeft = b - 1
	cu = Fn4547(m, f, j, ad)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto as
	}
	aZ = cu
	goto al
am:
	a0 = f
	goto an
ap:
	cy = base.B2i32(uint32(I) < uint32(j))
	if uint32(I) < uint32(j) {
		f = I
		aT = cy
		F = aj
		aU = a1
		goto ab
	}
	goto aq
ar:
	a2 = ak
	goto i
s:
	a3 = base.B2i32(w == 0)
	if w == 0 {
		s = c
		K = w
		L = t
		N = a3
		goto c
	}
	a4 = a3
	goto t
u:
	a5 = J
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = a5 + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cM = base.B2i32(a6 == 47)
	if a6 == 47 {
		a5 = an
		goto au
	}
	a7 = an
	a8 = cM
	goto v
w:
	a9 = s - 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = a9 + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cO = base.B2i32(ap == 46)
	if ap == 46 {
		a9 = ao
		goto av
	}
	ba = ao
	bb = ap
	bc = cO
	bd = 0
	aq = base.B2i32(uint32(B) < 3)
	goto x
z:
	bf = ar & 255
	switch bf - 46 {
	case 0:
		bg = l
		goto aw
	case 1:
		goto f
	default:
	}
	if bf == 0 {
		goto f
	}
	bg = g
aw:
	O = 1
	P = bg
	goto A
B:
	bh = cQ
	goto C
D:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(S == 1) != 0 {
		goto ax
	}
	bj = O
ay:
	bk = bj
	goto E
ax:
	m.StepsLeft = b - 1
	cS = Fn4547(m, l, v, o)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cT = m.G1
	if cT == bi {
		bn = s
		bo = l
		bp = O
		bq = P
		br = g
		bs = aq
		bt = bi
		goto g
	}
	bj = cS
	goto ay
F:
	bl = l + bk
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	l = bl
	ar = cV
	be = P
	g = P
	goto y
G:
	if n != 0 {
		goto az
	}
aA:
	m.StepsLeft = b
	return g
az:
	as = 0
	if g == as {
		Q = as
		goto d
	}
	if s == g {
		Q = as
		goto d
	}
	bm = 1
	if l == g+bm {
		Q = bm
		goto d
	}
	Q = l - g
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	goto aA
}
func Fn5379(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aN, aO, aP, aQ, aR, i, aS, aT, aU, aV, aW, aX, e, Z, aa int32
	var ab, ac, s, aY, aZ, a0, a1, a2, a3, a4, t, a5, ad, ae, af, a6 int32
	var ag, D, d, E, F, a7, a8, ah, ai, a9, G, aj, ak, H, c, u int32
	var I, ba, al, J, bb, am, bc, bd, l, be, an, ao, bf, bg, n, bh int32
	var ap, v, o, p, bi, q, aq, f, bj, ar, bk, w, bl, as, bm, bn int32
	var at, bo, au, K, bp, x, av, aw, ax, L, y, z, bq, N, br, O int32
	var ay, j, bs, bt, az, bu, aA, A, P, bv, aB, aC, g, bw, aD, bx int32
	var B, by, aE, bz, bA, bB, aF, Q, bC, C, aG, aH, aI, R, r, bD int32
	var aJ, aK, aL, bE, aM, S, bF, T, U, V, W, X, Y, bG, bH, bI int32
	var bJ, bK, bL, k, bM, bN, bO int32
	h = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	e = l0
	Z = h
	aa = h
	ab = h
	ac = h
	s = h
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	t = h
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	D = Z
	d = aa
	E = ab
	F = ac
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	H = D
	c = E
	u = F
	I = s
o:
	ba = m.G1
	if u != 0 {
		goto p
	}
	al = 1
q:
	J = 0
	bb = m.G1
	if base.B2i32(bb == J)|base.B2i32(t == J) != 0 {
		goto r
	}
	am = J
s:
	if am != 0 {
		goto t
	}
	l = H
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	v = e
	o = u
	p = I
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	q = v
y:
	aq = l
	f = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto A
	}
	w = aq
B:
	bl = m.G1
	if q != 0 {
		goto C
	}
	as = 1
D:
	if as != 0 {
		goto E
	}
	K = w
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	aw = K
	ax = f
H:
	L = q
	y = aw
	z = ax
b:
	bq = m.G1
	if bq != 0 {
		goto I
	}
	N = base.B2i32(uint32(c) <= uint32(z))
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	O = N
L:
	ay = y
	j = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto N
	}
	A = ay
	P = j
O:
	bv = m.G1
	if A != 0 {
		goto P
	}
	aB = 1
Q:
	if aB == 0 {
		R = A
		r = P
		goto c
	}
	aC = A
	g = P
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto S
	}
	B = aC
T:
	by = m.G1
	if O != 0 {
		goto U
	}
	aE = 1
V:
	if aE != 0 {
		goto W
	}
	Q = B
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	aH = Q
	aI = g
Z:
	R = aH
	r = aI
c:
	bD = m.G1
	if bD == 0 {
		goto aa
	}
	aK = R
ab:
	aL = aK
ac:
	bE = m.G1
	if bE != 0 {
		goto ad
	}
	aM = 0
ae:
	S = aM
d:
	bF = m.G1
	if bF == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = aS
	Z = aW
	aa = aX
	ab = aT
	ac = aU
	s = aV
	goto i
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = Y
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = X
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 24
	m.StepsLeft = b
	return 0
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	t = a4
	goto k
l:
	ad = e + 16
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af&8192 != 0 {
		goto ag
	}
	ag = ad
ah:
	D = base.B2i32(ae < 2)
	d = ag
	E = ae
	F = af
	goto m
ag:
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ag = a6
	goto ah
n:
	if D != 0 {
		G = s
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a8 != 46 {
		G = s
		goto e
	}
	ah = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+ah))))
	a9 = base.B2i32(ai&254 == 46)
	if ai&254 == 46 {
		S = ah
		goto d
	}
	G = a9
e:
	aj = 127
	ak = int32(uint32(F)>>22) & aj
	H = ak
	c = d + E
	u = base.B2i32(ak != aj)
	I = G
	goto o
p:
	al = ba
	goto q
r:
	am = al
	goto s
t:
	m.StepsLeft = b - 1
	bc = Fn4504(m, e)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		T = e
		U = H
		V = d
		W = u
		X = I
		Y = 0
		goto a
	}
	l = bc
	goto u
v:
	an = 0
	if l < an {
		n = an
		goto f
	}
	ao = l & 16777215
	bf = *(*int32)(unsafe.Add(a, _consts[10]))
	if bf <= ao {
		n = 0
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[11])))
	n = bg
f:
	if n == 0 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n+68)))
	ap = bh & 16777215
aj:
	v = base.B2i32(uint32(c) <= uint32(d))
	o = n
	p = ap
	goto w
ai:
	ap = 0
	goto aj
x:
	if v != 0 {
		L = v
		y = l
		z = d
		goto b
	}
	q = base.B2i32(uint32(p) < 3)
	goto y
A:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bk = base.B2i32(ar == 47)
	if ar == 47 {
		L = q
		y = bk
		z = f
		goto b
	}
	w = 1
	goto B
C:
	as = bl
	goto D
E:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(t == 1) != 0 {
		goto ak
	}
	au = w
al:
	K = au
	goto F
ak:
	m.StepsLeft = b - 1
	bn = Fn4547(m, f, c, o)
	a = m.M
	b = m.StepsLeft
	at = 1
	bo = m.G1
	if bo == at {
		T = q
		U = w
		V = f
		W = o
		X = p
		Y = at
		goto a
	}
	au = bn
	goto al
G:
	x = K + f
	av = base.B2i32(uint32(x) < uint32(c))
	if uint32(x) < uint32(c) {
		aq = av
		f = x
		goto z
	}
	aw = av
	ax = x
	goto H
I:
	N = L
	goto J
K:
	if N != 0 {
		aL = y
		goto ac
	}
	O = base.B2i32(uint32(p) < 3)
	goto L
N:
	if c-j < 2 {
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bt != 46 {
		goto g
	}
	az = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(j+az))))
	if bu&254 == 46 {
		S = az
		goto d
	}
g:
	aA = j + 1
	A = base.B2i32(uint32(c) <= uint32(aA))
	P = aA
	goto O
P:
	aB = bv
	goto Q
S:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bx = base.B2i32(aD == 47)
	if aD == 47 {
		R = bx
		r = g
		goto c
	}
	B = 1
	goto T
U:
	aE = by
	goto V
W:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(t == 2) != 0 {
		goto am
	}
	aF = B
an:
	Q = aF
	goto X
am:
	m.StepsLeft = b - 1
	bA = Fn4547(m, g, c, o)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		T = O
		U = B
		V = g
		W = o
		X = p
		Y = 2
		goto a
	}
	aF = bA
	goto an
Y:
	C = Q + g
	aG = base.B2i32(uint32(C) < uint32(c))
	if uint32(C) < uint32(c) {
		aC = aG
		g = C
		goto R
	}
	aH = aG
	aI = C
	goto Z
aa:
	aJ = base.B2i32(uint32(r) < uint32(c))
	if uint32(r) < uint32(c) {
		ay = aJ
		j = r
		goto M
	}
	aK = aJ
	goto ab
ad:
	aM = aL
	goto ae
af:
	m.StepsLeft = b
	return S
}
func Fn5410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, b2, b3, b4, b5, b6, aq, b7, b8, b9, a7, e, a8, ca, cb, cc int32
	var cd, ce, cf, cg, h, ch, ci, ar, c, N, cj, ck, cl, w, cm, a9 int32
	var cn, ba, co, cp, as, cq, x, cr, at, cs, ct, cu, cv, cw, y, cx int32
	var cy, cz, cA, cB, O, au, av, aw, ax, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, bb, bc, cK, cL, bd, cM, cN, cO, cP, cQ, cR, cS, z, cT, cU int32
	var cV, be, bf, cW, P, cX, cY, ay, cZ, c0, c1, c2, c3, bg, c4, c5 int32
	var Q, bh, c6, c7, c8, c9, da, db, dc, bi, dd, bj, n, bk, de, df int32
	var dg, bl, dh, di, az, dj, bm, dk, dl, dm, dn, do, dp, dq, bn, dr int32
	var ds, dt, bo, du, bp, dv, dw, bq, R, q, dx, S, dy, dz, dA, dB int32
	var dC, T, dD, dE, dF, dG, d, br, bs, A, dH, dI, dJ, dK, dL, dM int32
	var dN, r, dO, dP, bt, bu, U, aA, dQ, bv, aB, dR, bw, dS, dT, f int32
	var dU, V, dV, W, bx, by, B, aC, dW, dX, bz, dY, C, dZ, d0, d1 int32
	var X, Y, d2, d3, d4, bA, o, s, t, u, d5, d6, d7, Z, d8, d9 int32
	var ea, bB, eb, D, E, F, G, H, ec, ed, ee, ef, eg, eh, aa, ei int32
	var ej, ek, bC, el, aD, em, aE, ab, en, ac, eo, ep, eq, er, es, aF int32
	var et, eu, ev, I, bD, bE, ew, ex, ey, ez, eA, eB, eC, J, eD, eE int32
	var bF, bG, p, bH, K, eF, eG, eH, bI, eI, eJ, aG, eK, ad, eL, L int32
	var eM, eN, bJ, eO, ae, eP, bK, eQ, af, eR, eS, eT, aH, eU, aI, eV int32
	var eW, eX, ag, ah, ai, eY, eZ, e0, e1, e2, e3, aJ, e4, e5, e6, bL int32
	var e7, aK, e8, aj, e9, fa, fb, aL, fc, ak, fd, fe, aM, ff, bM, al int32
	var aN, fg, aO, fh, fi, fj, fk, fl, aP, fm, fn, fo, am, bN, bO, fp int32
	var fq, fr, fs, ft, fu, fv, aQ, fw, fx, g, aR, fy, fz, an, v, aS int32
	var fA, bP, fB, fC, aT, fD, ao, aU, fE, fF, bQ, fG, bR, fH, bS, bT int32
	var bU, fI, fJ, fK, fL, fM, fN, aV, fO, fP, fQ, bV, fR, aW, fS, bW int32
	var bX, fT, fU, fV, aX, aY, fW, fX, fY, fZ, f0, f1, aZ, f2, f3, f4 int32
	var ap, a0, a1, f5, f6, f7, f8, f9, ga, gb, a2, gc, bY, gd, ge, a3 int32
	var gf, bZ, gg, gh, b0, b1, gi, gj, gk, gl, gm, gn, a4, gp, gq, gr int32
	var gs, gt, i, j, k, l, gu, gv, gw, gx, gy, gz, a5, gA, gB, gC int32
	a6 = 0
	b2 = m.G1
	if b2 == 2 {
		goto o
	}
	a7 = l0
	e = l1
	a8 = a6
p:
	ca = m.G1
	if ca == 2 {
		goto q
	}
	h = a6
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	c = a7
	N = a8
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	w = N
v:
	cm = m.G1
	if w != 0 {
		goto w
	}
	a9 = 1
x:
	if a9 != 0 {
		goto y
	}
	x = w
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	P = e
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	bp = P
F:
	dv = m.G1
	if dv == 0 {
		goto G
	}
	bq = bp
H:
	R = bq
	q = x
I:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	aD = R
K:
	em = m.G1
	if em == 0 {
		goto L
	}
	ab = aD
M:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 4) != 0 {
		goto N
	}
	aK = ab
O:
	e8 = m.G1
	if e8 == 0 {
		goto P
	}
	aj = aK
Q:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
	aL = aj
S:
	fc = m.G1
	if fc != 0 {
		goto T
	}
	ak = base.B2i32(aL == -1)
U:
	fd = m.G1
	if fd == 0 {
		goto V
	}
	al = ak
	aN = q
W:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
	aW = al
Y:
	fS = m.G1
	if fS == 0 {
		goto Z
	}
	bW = aW
	bX = aN
aa:
	fT = m.G1
	if fT == 0 {
		goto ab
	}
	aX = c
	aY = bW
ac:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
ae:
	gt = m.G1
	if gt == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	a7 = b7
	e = b9
	a8 = b8
	goto p
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = l
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = i
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = k
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	m.StepsLeft = b
	return 0
q:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	h = cg
	goto r
s:
	ci = m.G0
	ar = ci - 160
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+148)) = e
	c = ar
	N = base.B2i32(e == 0)
	goto t
u:
	if N != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if ck&31 == 5 {
		R = e
		q = N
		goto I
	}
e:
	cl = *(*int32)(unsafe.Add(a, _consts[54]))
	w = cl
	goto v
w:
	a9 = cm
	goto x
y:
	cn = m.G1
	ba = 0
	if base.B2i32(cn == ba)|base.B2i32(h == ba) != 0 {
		goto ag
	}
	as = w
ah:
	cq = m.G1
	if cq == 0 {
		goto ai
	}
aj:
	x = as
	goto z
ag:
	m.StepsLeft = b - 1
	co = Fn9884(m, 16857542, 7)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		i = c
		j = e
		k = w
		l = 0
		goto a
	}
	as = co
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[54])) = as
	goto aj
A:
	at = 0
	cs = m.G1
	if cs == 2 {
		goto ak
	}
	O = e
	au = x
	av = at
	aw = at
	ax = e
al:
	cC = m.G1
	cD = m.G1
	if cD == 2 {
		goto am
	}
	bb = at
an:
	if base.B2i32(cC == 0)|base.B2i32(bb == 0) != 0 {
		goto ao
	}
	bd = O
ap:
	cM = m.G1
	if cM == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bf = 1
	cW = m.G1
	if cW == bf {
		i = c
		j = e
		k = x
		l = bf
		goto a
	}
	P = be
	goto B
ak:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(y)))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	O = cx
	au = cy
	av = cz
	aw = cA
	ax = cB
	goto al
ar:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = bc
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(z))) = O
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ax
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	be = 0
	goto f
am:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	bb = cJ
	goto an
ao:
	bc = 0
	m.StepsLeft = b - 1
	cK = Fn10787(m, O, au, av, aw, ax, bc)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto ar
	}
	bd = cK
	goto ap
aq:
	be = bd
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto D
E:
	ay = 0
	cZ = m.G1
	if cZ == 2 {
		goto as
	}
	Q = c
	bh = ay
at:
	c6 = m.G1
	if c6 == 2 {
		goto au
	}
	bi = ay
av:
	dd = m.G1
	if dd == 0 {
		goto aw
	}
	n = bh
	bk = ay
ax:
	de = m.G1
	if de == 0 {
		goto ay
	}
az:
	dg = m.G1
	bl = 0
	if base.B2i32(dg == bl)|base.B2i32(bi == bl) != 0 {
		goto aA
	}
	az = n
aB:
	dj = m.G1
	if dj == 0 {
		goto aC
	}
aD:
	bm = az
aE:
	dk = m.G1
	if dk == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		i = c
		j = P
		k = x
		l = 2
		goto a
	}
	bp = bo
	goto F
as:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Q = c4
	bh = c5
	goto at
aG:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = Q
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = n
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bo = 0
	goto g
au:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bi = dc
	goto av
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = bj
	bk = base.B2i32(bj == 0)
	goto ax
ay:
	if bk != 0 {
		goto h
	}
	if n&3 != 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if df&31 == 5 {
		bm = n
		goto aE
	}
h:
	goto az
aA:
	m.StepsLeft = b - 1
	dh = Fn7561(m, n, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aG
	}
	az = dh
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	goto aD
aF:
	bo = bm
	goto g
G:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = dw
	goto H
J:
	S = 0
	dy = m.G1
	if dy == 2 {
		goto aH
	}
	d = R
	br = S
	bs = S
	A = S
aI:
	dH = m.G1
	if dH == 2 {
		goto aJ
	}
	r = S
aK:
	dO = m.G1
	if dO == 0 {
		goto aL
	}
	U = br
	aA = bs
aM:
	dQ = m.G1
	if U != 0 {
		goto aN
	}
	bv = 1
aO:
	aB = 0
	dR = m.G1
	if base.B2i32(dR == aB)|base.B2i32(r == aB) != 0 {
		goto aP
	}
	bw = aB
aQ:
	if bw != 0 {
		goto aR
	}
	f = aA
aS:
	dU = m.G1
	if dU != 0 {
		goto aT
	}
	V = base.B2i32(f&-3 == 0)
aU:
	dV = m.G1
	if dV == 0 {
		goto aV
	}
	B = V
	aC = A
aW:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(r == 1) != 0 {
		goto aX
	}
	C = aC
aY:
	dZ = m.G1
	if dZ == 0 {
		goto aZ
	}
	X = B
	Y = f
a0:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(r == 2) != 0 {
		goto a1
	}
	bA = d
a2:
	o = bA
	s = X
	t = Y
	u = C
c:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(r == 3) != 0 {
		goto a3
	}
	Z = o
a4:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(r == 4) != 0 {
		goto a5
	}
	bB = Z
a6:
	eb = m.G1
	if eb == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	el = m.G1
	if el == 1 {
		i = c
		j = R
		k = q
		l = 3
		goto a
	}
	aD = bC
	goto K
aH:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	dE = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d = dD
	br = dG
	bs = dF
	A = dE
	goto aI
b:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = H
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = G
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	bC = 0
	goto i
aJ:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	r = dN
	goto aK
aL:
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = 127
	bu = int32(uint32(dP)>>22) & bt
	U = base.B2i32(bu != bt)
	aA = bu
	goto aM
aN:
	bv = dQ
	goto aO
aP:
	bw = bv
	goto aQ
aR:
	m.StepsLeft = b - 1
	dS = Fn4504(m, d)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		D = d
		E = U
		F = aA
		G = A
		H = 0
		goto b
	}
	f = dS
	goto aS
aT:
	V = U
	goto aU
aV:
	if V != 0 {
		o = d
		s = V
		t = f
		u = A
		goto c
	}
	m.StepsLeft = b - 1
	W = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if W == f {
		o = d
		s = W
		t = f
		u = A
		goto c
	}
	m.StepsLeft = b - 1
	bx = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	by = base.B2i32(bx == 0)
	if bx == 0 {
		o = d
		s = W
		t = f
		u = by
		goto c
	}
	B = W
	aC = by
	goto aW
aX:
	m.StepsLeft = b - 1
	dX = Fn9433(m, d)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dY = m.G1
	if dY == bz {
		D = d
		E = B
		F = f
		G = aC
		H = bz
		goto b
	}
	C = dX
	goto aY
aZ:
	if C != 0 {
		o = d
		s = B
		t = f
		u = C
		goto c
	}
	m.StepsLeft = b - 1
	d0 = Fn4511(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d1 = Fn4511(m, B)
	a = m.M
	b = m.StepsLeft
	X = d1
	Y = d0
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn9458(m, d, Y, X)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		D = d
		E = X
		F = Y
		G = C
		H = 2
		goto b
	}
	bA = d3
	goto a2
a3:
	m.StepsLeft = b - 1
	d6 = Fn5338(m, o)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		D = o
		E = s
		F = t
		G = u
		H = 3
		goto b
	}
	Z = d6
	goto a4
a5:
	m.StepsLeft = b - 1
	d9 = Fn9465(m, Z)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		D = Z
		E = s
		F = t
		G = u
		H = 4
		goto b
	}
	bB = d9
	goto a6
a7:
	bC = bB
	goto i
L:
	aE = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	ab = aE
	goto M
N:
	ac = 0
	eo = m.G1
	if eo == 2 {
		goto a8
	}
	I = ab
	bD = ac
	bE = ac
a9:
	ew = m.G1
	if ew == 2 {
		goto ba
	}
	J = ac
bb:
	eD = m.G1
	if eD == 0 {
		goto bc
	}
	p = bD
	bH = ac
	K = bE
bd:
	eF = m.G1
	if eF == 0 {
		goto be
	}
bf:
	eH = m.G1
	bI = 0
	if base.B2i32(eH == bI)|base.B2i32(J == bI) != 0 {
		goto bg
	}
	aG = p
bh:
	eK = m.G1
	if eK == 0 {
		goto bi
	}
bj:
	ad = aG
bk:
	eL = m.G1
	if eL != 0 {
		goto bl
	}
	L = K + 12
bm:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(J == 1) != 0 {
		goto bn
	}
	ae = ad
bo:
	eP = m.G1
	if eP == 0 {
		goto bp
	}
	af = ae
bq:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(J == 2) != 0 {
		goto br
	}
bs:
	eT = m.G1
	if eT == 0 {
		goto bt
	}
	aH = af
bu:
	eU = m.G1
	if eU == 0 {
		goto bv
	}
	aI = aH
bw:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(J == 3) != 0 {
		goto bx
	}
by:
	eX = m.G1
	if eX == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e7 = m.G1
	if e7 == 1 {
		i = c
		j = ab
		k = q
		l = 4
		goto a
	}
	aK = bL
	goto O
a8:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 12
	es = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	eu = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	I = et
	bD = eu
	bE = ev
	goto a9
d:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ai
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ag
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = K
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	bL = 0
	goto j
ba:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	J = eC
	goto bb
bc:
	eE = m.G0
	bF = eE - 16
	m.G0 = bF
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	p = bG
	bH = base.B2i32(bG == 0)
	K = bF
	goto bd
be:
	if bH != 0 {
		goto k
	}
	if p&3 != 0 {
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(p)))
	if eG&31 == 5 {
		ad = p
		goto bk
	}
k:
	goto bf
bg:
	m.StepsLeft = b - 1
	eI = Fn7561(m, p, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		ag = I
		ah = p
		ai = 0
		goto d
	}
	aG = eI
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(I))) = aG
	goto bj
bl:
	L = I
	goto bm
bn:
	m.StepsLeft = b - 1
	eN = Fn9516(m, ad, L)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eO = m.G1
	if eO == bJ {
		ag = L
		ah = ad
		ai = bJ
		goto d
	}
	ae = eN
	goto bo
bp:
	if ae != 0 {
		aH = ae
		goto bu
	}
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	eQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if eQ != 0 {
		aI = bK
		goto bw
	}
	af = bK
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4979(m, af, 16869038, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		ag = L
		ah = af
		ai = 2
		goto d
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.G0 = K + 16
	bL = aH
	goto j
bx:
	m.StepsLeft = b - 1
	Fn4979(m, aI, 16832179, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		ag = L
		ah = aI
		ai = 3
		goto d
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	aj = c + 152
	goto Q
R:
	m.StepsLeft = b - 1
	fa = Fn10089(m, 2730, aj, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		i = c
		j = aj
		k = q
		l = 5
		goto a
	}
	aL = fa
	goto S
T:
	ak = aL
	goto U
V:
	if ak != 0 {
		bW = ak
		bX = q
		goto aa
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aM = fe&61440 - 4096
	if uint32(aM) <= 49151 {
		goto bA
	}
	bM = 16838055
bB:
	al = bM
	aN = aM
	goto W
bA:
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>10))+uint32(_consts[55])))
	bM = ff
	goto bB
X:
	aO = 0
	fh = m.G1
	if fh == 2 {
		goto bC
	}
	am = al
	bN = aO
	bO = aO
bD:
	fp = m.G1
	if fp == 2 {
		goto bE
	}
	aQ = aO
bF:
	fw = m.G1
	if fw == 0 {
		goto bG
	}
	an = am
	v = bN
	aS = bO
bH:
	fA = m.G1
	bP = 0
	if base.B2i32(fA == bP)|base.B2i32(aQ == bP) != 0 {
		goto bI
	}
	aT = an
bJ:
	fD = m.G1
	if fD == 0 {
		goto bK
	}
	ao = aT
	aU = aS
bL:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(aQ == 1) != 0 {
		goto bM
	}
	bR = ao
bN:
	fH = m.G1
	if fH == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fR = m.G1
	if fR == 1 {
		i = c
		j = al
		k = aN
		l = 6
		goto a
	}
	aW = bV
	goto Y
bC:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(aP)))
	fn = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	am = fm
	bN = fo
	bO = fn
	goto bD
m:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bU
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bT
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 12
	bV = 0
	goto l
bE:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	aQ = fv
	goto bF
bG:
	fx = m.G0
	g = fx - 32
	m.G0 = g
	m.StepsLeft = b - 1
	aR = Fn12614(m, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aR
	fy = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fy
	fz = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+30)) = uint16(fz)
	an = g + 4
	v = g
	aS = aR
	goto bH
bI:
	m.StepsLeft = b - 1
	fB = Fn9416(m, an)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		bS = an
		bT = aS
		bU = 0
		goto m
	}
	aT = fB
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aT
	ao = v + 4
	aU = v + 30
	goto bL
bM:
	m.StepsLeft = b - 1
	fF = Fn9390(m, 20118320, ao, aU)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	fG = m.G1
	if fG == bQ {
		bS = ao
		bT = aU
		bU = bQ
		goto m
	}
	bR = fF
	goto bN
bO:
	m.G0 = v + 32
	bV = bR
	goto l
Z:
	m.G0 = c + 160
	m.StepsLeft = b
	return aW
ab:
	fU = *(*int32)(unsafe.Add(a, _consts[35]))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+148))
	aX = fV
	aY = fU
	goto ac
ad:
	fX = m.G1
	if fX == 2 {
		goto bP
	}
	ap = 16876067
	a0 = aY
	a1 = aX
bQ:
	f5 = m.G1
	if f5 == 2 {
		goto bR
	}
	a2 = 0
bS:
	gc = m.G1
	bY = 0
	if base.B2i32(gc == bY)|base.B2i32(a2 == bY) != 0 {
		goto bT
	}
	a3 = ap
bU:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(a2 == 1) != 0 {
		goto bV
	}
bW:
	gh = m.G1
	if gh == 0 {
		goto bX
	}
bY:
	gs = m.G1
	if gs == 1 {
		i = aX
		j = aY
		k = bX
		l = 7
		goto a
	}
	goto ae
bP:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 12
	f1 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ap = f2
	a0 = f3
	a1 = f4
	goto bQ
n:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = b1
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b0
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a1
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 12
	goto bY
bR:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	a2 = gb
	goto bS
bT:
	m.StepsLeft = b - 1
	gd = Fn5113(m, ap, a0, a1)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		b0 = ap
		b1 = 0
		goto n
	}
	a3 = gd
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5150(m, a3)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	gg = m.G1
	if gg == bZ {
		b0 = a3
		b1 = bZ
		goto n
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, bI, bJ, bK, bL, bM, O, bN, bO, bP, aV, e, r, bQ, bR, bS int32
	var bT, bU, bV, bW, g, bX, bY, ap, c, aW, bZ, aX, b0, aY, b1, aZ int32
	var b2, P, b3, b4, b5, w, b6, a0, b7, b8, a1, b9, aq, ca, x, cb int32
	var ar, cc, cd, ce, cf, cg, y, ch, ci, cj, ck, cl, Q, as, at, au int32
	var av, cm, cn, co, cp, cq, cr, cs, ct, a2, a3, cu, cv, a4, cw, cx int32
	var cy, cz, cA, cB, cC, z, cD, cE, cF, a5, cG, aw, cH, R, cI, ax int32
	var cJ, cK, cL, cM, cN, a6, cO, cP, S, a7, cQ, cR, cS, cT, cU, cV int32
	var cW, a8, cX, a9, o, ba, cY, cZ, c0, bb, c1, c2, ay, c3, bc, c4 int32
	var c5, c6, c7, c8, c9, da, bd, db, dc, dd, be, de, bf, df, dg, bg int32
	var T, A, dh, U, di, dj, dk, dl, dm, V, dn, do, dp, dq, d, bh int32
	var bi, B, dr, ds, dt, du, dv, dw, dx, s, dy, dz, bj, bk, W, az int32
	var dA, bl, aA, dB, bm, dC, dD, f, dE, X, dF, Y, bn, bo, C, aB int32
	var dG, dH, bp, dI, D, dJ, dK, dL, Z, aa, dM, dN, dO, bq, p, t int32
	var u, v, dP, dQ, dR, ab, dS, dT, dU, br, dV, E, F, G, H, I int32
	var dW, dX, dY, dZ, d0, d1, ac, d2, d3, d4, bs, d5, aC, d6, aD, ad int32
	var d7, ae, d8, d9, ea, eb, ec, aE, ed, ee, ef, J, bt, bu, eg, eh int32
	var ei, ej, ek, el, em, K, en, eo, bv, bw, q, bx, L, ep, eq, er int32
	var by, es, et, aF, eu, af, ev, N, ew, ex, bz, ey, ag, ez, bA, eA int32
	var ah, eB, eC, eD, aG, eE, aH, eF, eG, eH, ai, aj, ak, eI, eJ, eK int32
	var eL, eM, eN, aI, eO, eP, eQ, bB, eR, aJ, eS, al, eT, eU, eV, aK int32
	var eW, aL, eX, eY, eZ, am, aM, e0, e1, e2, e3, e4, e5, aN, e6, e7 int32
	var e8, an, aO, aP, e9, fa, fb, fc, fd, fe, ff, aQ, fg, bC, fh, fi int32
	var aR, fj, bD, fk, fl, bE, bF, fm, fn, fo, fp, fq, fr, aS, fs, ft int32
	var fu, fv, fw, bG, fx, i, j, k, l, fy, fz, fA, fB, fC, fD, ao int32
	var fE, fF, fG int32
	var fH, aT, fI, bH, h, n int64
	aU = 0
	bI = m.G1
	if bI == 2 {
		goto m
	}
	aV = l0
	e = l1
	r = l2
	aT = 0
n:
	bQ = m.G1
	if bQ == 2 {
		goto o
	}
	g = aU
p:
	bX = m.G1
	if bX != 0 {
		goto q
	}
	bY = m.G0
	ap = bY - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = e
	c = ap
	aW = base.B2i32(r&1 == 0)
r:
	bZ = m.G1
	if aW|bZ == 0 {
		goto s
	}
	b0 = m.G1
	aY = 0
	if base.B2i32(b0 == aY)|base.B2i32(g == aY) != 0 {
		goto t
	}
	bH = aT
u:
	aZ = r
	h = bH
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	P = aZ
x:
	b3 = m.G1
	if b3 == 0 {
		goto y
	}
	w = P
z:
	b6 = m.G1
	if w != 0 {
		goto A
	}
	a0 = 1
B:
	if a0 != 0 {
		goto C
	}
	x = w
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	aw = e
F:
	cH = m.G1
	if cH == 0 {
		goto G
	}
	R = aw
H:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	bf = R
J:
	df = m.G1
	if df == 0 {
		goto K
	}
	bg = bf
L:
	T = bg
	A = x
M:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	aC = T
O:
	d6 = m.G1
	if d6 == 0 {
		goto P
	}
	ad = aC
Q:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	aJ = ad
S:
	eS = m.G1
	if eS == 0 {
		goto T
	}
	al = aJ
U:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	aK = al
W:
	eW = m.G1
	if eW != 0 {
		goto X
	}
	aL = base.B2i32(0 <= aK)
Y:
	eX = m.G1
	if eX == 0 {
		goto Z
	}
	am = c
	aM = aL
aa:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
ac:
	fw = m.G1
	if fw == 0 {
		goto ad
	}
	bG = am
ae:
	fx = m.G1
	if fx == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fH = *(*int64)(unsafe.Add(a, uint32(O)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aV = bN
	e = bP
	r = bO
	aT = fH
	goto n
a:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = l
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = i
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(ao)+12)) = n
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 20
	m.StepsLeft = b
	return 0
o:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	g = bW
	goto p
q:
	c = aV
	aW = aU
	goto r
s:
	aX = r >> 1
	aZ = aX
	h = base.I64_extend_i32_s(aX)
	goto v
t:
	m.StepsLeft = b - 1
	fI = Fn7374(m, r)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		i = c
		j = e
		k = r
		n = aT
		l = 0
		goto a
	}
	bH = fI
	goto u
w:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	P = base.B2i32(e == 0)
	goto x
y:
	if P != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b4&31 == 5 {
		T = e
		A = P
		goto M
	}
e:
	b5 = *(*int32)(unsafe.Add(a, _consts[54]))
	w = b5
	goto z
A:
	a0 = b6
	goto B
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 1) != 0 {
		goto ag
	}
	aq = w
ah:
	ca = m.G1
	if ca == 0 {
		goto ai
	}
aj:
	x = aq
	goto D
ag:
	m.StepsLeft = b - 1
	b8 = Fn9884(m, 16857542, 7)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	b9 = m.G1
	if b9 == a1 {
		i = c
		j = e
		k = w
		n = h
		l = a1
		goto a
	}
	aq = b8
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[54])) = aq
	goto aj
E:
	ar = 0
	cc = m.G1
	if cc == 2 {
		goto ak
	}
	Q = e
	as = x
	at = ar
	au = ar
	av = e
al:
	cm = m.G1
	cn = m.G1
	if cn == 2 {
		goto am
	}
	a2 = ar
an:
	if base.B2i32(cm == 0)|base.B2i32(a2 == 0) != 0 {
		goto ao
	}
	a4 = Q
ap:
	cw = m.G1
	if cw == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cG = m.G1
	if cG == 1 {
		i = c
		j = e
		k = x
		n = h
		l = 2
		goto a
	}
	aw = a5
	goto F
ak:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(y)))
	ci = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Q = ch
	as = ci
	at = cj
	au = ck
	av = cl
	goto al
ar:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a3
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = av
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
	a5 = 0
	goto f
am:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a2 = ct
	goto an
ao:
	a3 = 0
	m.StepsLeft = b - 1
	cu = Fn10787(m, Q, as, at, au, av, a3)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto ar
	}
	a4 = cu
	goto ap
aq:
	a5 = a4
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw
	R = c + 28
	goto H
I:
	ax = 0
	cJ = m.G1
	if cJ == 2 {
		goto as
	}
	S = R
	a7 = ax
at:
	cQ = m.G1
	if cQ == 2 {
		goto au
	}
	a8 = ax
av:
	cX = m.G1
	if cX == 0 {
		goto aw
	}
	o = a7
	ba = ax
ax:
	cY = m.G1
	if cY == 0 {
		goto ay
	}
az:
	c0 = m.G1
	bb = 0
	if base.B2i32(c0 == bb)|base.B2i32(a8 == bb) != 0 {
		goto aA
	}
	ay = o
aB:
	c3 = m.G1
	if c3 == 0 {
		goto aC
	}
aD:
	bc = ay
aE:
	c4 = m.G1
	if c4 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	de = m.G1
	if de == 1 {
		i = c
		j = R
		k = x
		n = h
		l = 3
		goto a
	}
	bf = be
	goto J
as:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	cP = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	S = cO
	a7 = cP
	goto at
aG:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = S
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = o
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	be = 0
	goto g
au:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a8 = cW
	goto av
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	o = a9
	ba = base.B2i32(a9 == 0)
	goto ax
ay:
	if ba != 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if cZ&31 == 5 {
		bc = o
		goto aE
	}
h:
	goto az
aA:
	m.StepsLeft = b - 1
	c1 = Fn7561(m, o, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aG
	}
	ay = c1
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(S))) = ay
	goto aD
aF:
	be = bc
	goto g
K:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = dg
	goto L
N:
	U = 0
	di = m.G1
	if di == 2 {
		goto aH
	}
	d = T
	bh = U
	bi = U
	B = U
aI:
	dr = m.G1
	if dr == 2 {
		goto aJ
	}
	s = U
aK:
	dy = m.G1
	if dy == 0 {
		goto aL
	}
	W = bh
	az = bi
aM:
	dA = m.G1
	if W != 0 {
		goto aN
	}
	bl = 1
aO:
	aA = 0
	dB = m.G1
	if base.B2i32(dB == aA)|base.B2i32(s == aA) != 0 {
		goto aP
	}
	bm = aA
aQ:
	if bm != 0 {
		goto aR
	}
	f = az
aS:
	dE = m.G1
	if dE != 0 {
		goto aT
	}
	X = base.B2i32(f&-3 == 0)
aU:
	dF = m.G1
	if dF == 0 {
		goto aV
	}
	C = X
	aB = B
aW:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(s == 1) != 0 {
		goto aX
	}
	D = aB
aY:
	dJ = m.G1
	if dJ == 0 {
		goto aZ
	}
	Z = C
	aa = f
a0:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(s == 2) != 0 {
		goto a1
	}
	bq = d
a2:
	p = bq
	t = Z
	u = aa
	v = D
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(s == 3) != 0 {
		goto a3
	}
	ab = p
a4:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(s == 4) != 0 {
		goto a5
	}
	br = ab
a6:
	dV = m.G1
	if dV == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d5 = m.G1
	if d5 == 1 {
		i = c
		j = T
		k = A
		n = h
		l = 4
		goto a
	}
	aC = bs
	goto O
aH:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(V)))
	do = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d = dn
	bh = dq
	bi = dp
	B = do
	goto aI
b:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = I
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = H
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	bs = 0
	goto i
aJ:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	s = dx
	goto aK
aL:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = 127
	bk = int32(uint32(dz)>>22) & bj
	W = base.B2i32(bk != bj)
	az = bk
	goto aM
aN:
	bl = dA
	goto aO
aP:
	bm = bl
	goto aQ
aR:
	m.StepsLeft = b - 1
	dC = Fn4504(m, d)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		E = d
		F = W
		G = az
		H = B
		I = 0
		goto b
	}
	f = dC
	goto aS
aT:
	X = W
	goto aU
aV:
	if X != 0 {
		p = d
		t = X
		u = f
		v = B
		goto c
	}
	m.StepsLeft = b - 1
	Y = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	if Y == f {
		p = d
		t = Y
		u = f
		v = B
		goto c
	}
	m.StepsLeft = b - 1
	bn = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	bo = base.B2i32(bn == 0)
	if bn == 0 {
		p = d
		t = Y
		u = f
		v = bo
		goto c
	}
	C = Y
	aB = bo
	goto aW
aX:
	m.StepsLeft = b - 1
	dH = Fn9433(m, d)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dI = m.G1
	if dI == bp {
		E = d
		F = C
		G = f
		H = aB
		I = bp
		goto b
	}
	D = dH
	goto aY
aZ:
	if D != 0 {
		p = d
		t = C
		u = f
		v = D
		goto c
	}
	m.StepsLeft = b - 1
	dK = Fn4511(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dL = Fn4511(m, C)
	a = m.M
	b = m.StepsLeft
	Z = dL
	aa = dK
	goto a0
a1:
	m.StepsLeft = b - 1
	dN = Fn9458(m, d, aa, Z)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		E = d
		F = Z
		G = aa
		H = D
		I = 2
		goto b
	}
	bq = dN
	goto a2
a3:
	m.StepsLeft = b - 1
	dQ = Fn5338(m, p)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		E = p
		F = t
		G = u
		H = v
		I = 3
		goto b
	}
	ab = dQ
	goto a4
a5:
	m.StepsLeft = b - 1
	dT = Fn9465(m, ab)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		E = ab
		F = t
		G = u
		H = v
		I = 4
		goto b
	}
	br = dT
	goto a6
a7:
	bs = br
	goto i
P:
	aD = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	ad = aD
	goto Q
R:
	ae = 0
	d8 = m.G1
	if d8 == 2 {
		goto a8
	}
	J = ad
	bt = ae
	bu = ae
a9:
	eg = m.G1
	if eg == 2 {
		goto ba
	}
	K = ae
bb:
	en = m.G1
	if en == 0 {
		goto bc
	}
	q = bt
	bx = ae
	L = bu
bd:
	ep = m.G1
	if ep == 0 {
		goto be
	}
bf:
	er = m.G1
	by = 0
	if base.B2i32(er == by)|base.B2i32(K == by) != 0 {
		goto bg
	}
	aF = q
bh:
	eu = m.G1
	if eu == 0 {
		goto bi
	}
bj:
	af = aF
bk:
	ev = m.G1
	if ev != 0 {
		goto bl
	}
	N = L + 12
bm:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(K == 1) != 0 {
		goto bn
	}
	ag = af
bo:
	ez = m.G1
	if ez == 0 {
		goto bp
	}
	ah = ag
bq:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(K == 2) != 0 {
		goto br
	}
bs:
	eD = m.G1
	if eD == 0 {
		goto bt
	}
	aG = ah
bu:
	eE = m.G1
	if eE == 0 {
		goto bv
	}
	aH = aG
bw:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(K == 3) != 0 {
		goto bx
	}
by:
	eH = m.G1
	if eH == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eR = m.G1
	if eR == 1 {
		i = c
		j = ad
		k = A
		n = h
		l = 5
		goto a
	}
	aJ = bB
	goto S
a8:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	ee = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	J = ed
	bt = ee
	bu = ef
	goto a9
d:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ak
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = ai
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = L
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	bB = 0
	goto j
ba:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	K = em
	goto bb
bc:
	eo = m.G0
	bv = eo - 16
	m.G0 = bv
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	q = bw
	bx = base.B2i32(bw == 0)
	L = bv
	goto bd
be:
	if bx != 0 {
		goto k
	}
	if q&3 != 0 {
		goto k
	}
	eq = *(*int32)(unsafe.Add(a, uint32(q)))
	if eq&31 == 5 {
		af = q
		goto bk
	}
k:
	goto bf
bg:
	m.StepsLeft = b - 1
	es = Fn7561(m, q, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		ai = J
		aj = q
		ak = 0
		goto d
	}
	aF = es
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(J))) = aF
	goto bj
bl:
	N = J
	goto bm
bn:
	m.StepsLeft = b - 1
	ex = Fn9516(m, af, N)
	a = m.M
	b = m.StepsLeft
	bz = 1
	ey = m.G1
	if ey == bz {
		ai = N
		aj = af
		ak = bz
		goto d
	}
	ag = ex
	goto bo
bp:
	if ag != 0 {
		aG = ag
		goto bu
	}
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	eA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if eA != 0 {
		aH = bA
		goto bw
	}
	ah = bA
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4979(m, ah, 16869038, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		ai = N
		aj = ah
		ak = 2
		goto d
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.G0 = L + 16
	bB = aG
	goto j
bx:
	m.StepsLeft = b - 1
	Fn4979(m, aH, 16832179, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		ai = N
		aj = aH
		ak = 3
		goto d
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	al = c + 8
	goto U
V:
	m.StepsLeft = b - 1
	eU = Fn10089(m, 2737, al, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = c
		j = al
		k = A
		n = h
		l = 6
		goto a
	}
	aK = eU
	goto W
X:
	aL = aK
	goto Y
Z:
	if aL != 0 {
		bG = c
		goto ae
	}
	eY = *(*int32)(unsafe.Add(a, _consts[35]))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = eZ
	aM = eY
	goto aa
ab:
	e1 = m.G1
	if e1 == 2 {
		goto bA
	}
	an = 16872229
	aO = aM
	aP = am
bB:
	e9 = m.G1
	if e9 == 2 {
		goto bC
	}
	aQ = 0
bD:
	fg = m.G1
	bC = 0
	if base.B2i32(fg == bC)|base.B2i32(aQ == bC) != 0 {
		goto bE
	}
	aR = an
bF:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aQ == 1) != 0 {
		goto bG
	}
bH:
	fl = m.G1
	if fl == 0 {
		goto bI
	}
bJ:
	fv = m.G1
	if fv == 1 {
		i = am
		j = aM
		k = A
		n = h
		l = 7
		goto a
	}
	goto ac
bA:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 12
	e5 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	an = e6
	aO = e7
	aP = e8
	goto bB
l:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = bF
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bE
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 12
	goto bJ
bC:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	aQ = ff
	goto bD
bE:
	m.StepsLeft = b - 1
	fh = Fn5113(m, an, aO, aP)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		bE = an
		bF = 0
		goto l
	}
	aR = fh
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn5150(m, aR)
	a = m.M
	b = m.StepsLeft
	bD = 1
	fk = m.G1
	if fk == bD {
		bE = aR
		bF = bD
		goto l
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.G0 = bG + 32
	m.StepsLeft = b
	return 1
}
func Fn5539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, aG, aH, e, l int32
	var k, f, n, X, Y, aI, aJ, aK, aL, aM, aN, aO, o, aP, aQ, Z int32
	var aa, p, y, J, aR, q, aS, ab, aT, g, K, c, ac, aU, aV, L int32
	var ad, aW, N, r, ae, aX, af, z, s, A, aY, O, P, Q, R, aZ int32
	var ag, a0, a1, ah, d, B, a2, ai, t, aj, a3, a4, a5, ak, al, a6 int32
	var am, a7, an, a8, u, i, a9, ba, v, ao, bb, bc, ap, bd, S, be int32
	var T, bf, bg, bh, aq, w, C, bi, U, D, V, bj, bk, bl, bm, bn int32
	var bo, bp, ar, bq, br, W, E, bs, bt, bu, bv, bw, bx, by, as, bz int32
	var bA, at, bB, au, bC, bD, bE, bF, bG, bH, bI, bJ, av, bK, bL, bM int32
	var bN, bO, F, G, H, I, bP, bQ, bR, bS, bT, bU, j, bV, bW, bX int32
	var bY, bZ int64
	x = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	e = l0
	l = l1
	k = l2
	f = l3
	n = l4
	X = x
	Y = x
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	o = x
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	p = X
	y = Y
	J = x
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	g = n
	K = l5
	c = y
	ac = J
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	N = f
	r = K
	ae = ac
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	Q = N
	R = g
q:
	aZ = m.G1
	ag = 0
	if base.B2i32(aZ == ag)|base.B2i32(o == ag) != 0 {
		goto r
	}
	ah = Q
s:
	d = ah
	B = R
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	u = d
	i = B
b:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto v
	}
	v = base.B2i32(u == 0)
w:
	if v != 0 {
		goto x
	}
	ao = 1
y:
	if ao != 0 {
		goto z
	}
	T = v
A:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	aq = T
C:
	w = aq
	C = i
c:
	bi = m.G1
	if bi == 0 {
		goto D
	}
	U = w
	D = C
	V = c
d:
	bj = m.G1
	if bj == 0 {
		goto E
	}
F:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
H:
	bO = m.G1
	if bO == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 28
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	e = aB
	l = aC
	k = aD
	f = aE
	n = aF
	X = aH
	Y = aG
	goto g
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = I
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 28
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
	o = aO
	goto i
j:
	aQ = m.G0
	Z = aQ - 16
	m.G0 = Z
	aa = n + 7
	p = Z
	y = aa
	J = base.B2i32(519 < uint32(aa))
	goto k
l:
	if J != 0 {
		U = f
		D = n
		V = y
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>3))+uint32(_consts[56]))))
	aS = base.B2i32(5 <= uint32(q))
	if 5 <= uint32(q) {
		U = f
		D = n
		V = q
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ab
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	g = ab
	K = aT & 64
	c = q
	ac = aS
	goto m
n:
	if K != 0 {
		u = f
		i = g
		goto b
	}
	if f == 0 {
		u = f
		i = g
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if aV != 0 {
		u = f
		i = g
		goto b
	}
	L = c*88 + e
	ad = *(*int32)(unsafe.Add(a, uint32(L+60)))
	aW = *(*int32)(unsafe.Add(a, uint32(L - -64)))
	N = ad
	r = L + 24
	ae = base.B2i32(uint32(ad) < uint32(aW))
	goto o
p:
	if ae == 0 {
		goto J
	}
	s = N
K:
	*(*int32)(unsafe.Add(a, uint32(r+36))) = s + g
	A = r + 16
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aY + 1
	if s != 0 {
		d = s
		B = A
		goto t
	}
	O = s
	P = A
e:
	Q = O
	R = P
	goto q
J:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+1400))))
	if af != 0 {
		O = af
		P = g
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if z == 0 {
		O = z
		P = g
		goto e
	}
	bY = *(*int64)(unsafe.Add(a, uint32(z+4)))
	*(*int64)(unsafe.Add(a, uint32(r+40))) = bY
	s = z
	goto K
r:
	m.StepsLeft = b - 1
	a0 = Fn5797(m, e, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		F = Q
		G = R
		H = c
		I = 0
		goto a
	}
	ah = a0
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ai
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l
	if k&256 == ai {
		w = d
		C = B
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	aj = t + 28
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a4 = a3 | 16
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(a4)
	bZ = *(*int64)(unsafe.Add(a, uint32(t+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ak = base.I32_wrap_i64(int64(uint64(bZ*base.I64_extend_i32_u(d-a5)) >> 48))
	al = t + int32(uint32(ak)>>3)&8188 + 1340
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(a6) | int64(am<<(uint(ak)%32)))
	a7 = *(*int32)(unsafe.Add(a, uint32(t+36)))
	an = a7 + 512
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + am
	w = d
	C = B
	goto c
v:
	v = u
	goto w
x:
	ao = a9
	goto y
z:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(o == 1) != 0 {
		goto L
	}
	S = v
M:
	be = m.G1
	if be == 0 {
		w = S
		C = i
		goto c
	}
	T = S
	goto A
L:
	m.StepsLeft = b - 1
	bc = Fn5799(m, l, k, e, c)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bd = m.G1
	if bd == ap {
		F = v
		G = i
		H = c
		I = ap
		goto a
	}
	S = bc
	goto M
B:
	m.StepsLeft = b - 1
	bg = Fn5800(m, l, k, e, c)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		F = T
		G = i
		H = c
		I = 2
		goto a
	}
	aq = bg
	goto C
D:
	m.G0 = p + 16
	m.StepsLeft = b
	return w
E:
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	goto F
G:
	bl = m.G1
	if bl == 2 {
		goto N
	}
	W = 16960703
	E = p
O:
	bs = m.G1
	if bs == 2 {
		goto P
	}
	as = 0
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
S:
	bB = m.G1
	au = 0
	if base.B2i32(bB == au)|base.B2i32(as == au) != 0 {
		goto T
	}
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
W:
	bN = m.G1
	if bN == 1 {
		F = U
		G = D
		H = V
		I = 3
		goto a
	}
	goto H
N:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	br = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	W = bq
	E = br
	goto O
X:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = W
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = E
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	goto W
P:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	as = by
	goto Q
R:
	bA = m.G0
	at = bA - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = E
	goto S
T:
	m.StepsLeft = b - 1
	Fn5007(m, W, E)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto X
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5669(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a7, a8, a9, ba, bb, l, bc, bd, be, bf, g, ab, ac, ad, bg int32
	var bh, bi, bj, bk, bl, bm, n, bn, bo, I, ae, af, bp, ag, ah, bq int32
	var ai, br, bs, o, d, i, bt, p, bu, aj, j, bv, bw, bx, by, bz int32
	var q, bA, bB, bC, bD, r, ak, al, am, bE, bF, bG, bH, bI, bJ, bK int32
	var an, bL, bM, J, ao, ap, aq, ar, as, bN, s, bO, at, t, au, u int32
	var bP, av, bQ, aw, ax, ay, az, aA, bR, K, L, bS, aB, N, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, v, b1, b2, b3, b4, aC, b5, b6, b7, b8 int32
	var w, b9, aD, e, h, c, O, x, aE, P, aF, y, aG, z, aH, A int32
	var aI, aJ, aK, B, C, Q, ca, R, D, cb, cc, aL, cd, S, E, ce int32
	var T, aM, U, aN, aO, aP, aQ, V, cf, cg, ch, f, ci, aR, cj, ck int32
	var W, cl, aS, cm, cn, aT, co, cp, cq, cr, cs, aU, ct, cu, X, F int32
	var cv, cw, cx, cy, cz, cA, cB, aV, cC, cD, aW, cE, aX, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, aY, cN, cO, cP, aZ, cQ, cR, a0, cS, a1, cT int32
	var cU, cV, cW, cX, a2, cY, cZ, Y, G, c0, c1, c2, c3, c4, c5, c6 int32
	var a3, c7, c8, a4, c9, a5, da, db, dc, dd, de, df, dg, dh, a6, di int32
	var dj, dk, dl, dm, Z, aa, dn, do, dp, dq, dr, ds, H, dt, du, dv int32
	_ = cf
	k = 0
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	g = l0
	ab = k
	ac = k
	ad = k
l:
	bg = m.G1
	if bg == 2 {
		goto m
	}
	n = k
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	o = ab
	d = ac
	i = ad
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	p = o
r:
	bu = m.G1
	aj = 0
	if base.B2i32(bu == aj)|base.B2i32(n == aj) != 0 {
		goto s
	}
t:
	aC = p
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	w = aC
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	a0 = w
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
E:
	dm = m.G1
	if dm == 0 {
		goto F
	}
	m.StepsLeft = b
	return
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = bc
	ab = bf
	ac = bd
	ad = be
	goto l
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aa
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 16
	m.StepsLeft = b
	return
m:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	n = bm
	goto n
o:
	bo = m.G0
	I = 16
	ae = bo - I
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, _consts[52]))
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = bp + I
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	bq = ah & 65519
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bq)
	if ah&I != 0 {
		goto G
	}
H:
	bs = *(*int32)(unsafe.Add(a, _consts[6]))
	o = bs
	d = af
	i = ae
	goto p
G:
	ai = af + 608
	br = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = br - 1
	goto H
q:
	if o != 0 {
		aC = o
		goto u
	}
	p = i + 12
	goto r
s:
	j = 0
	bv = m.G1
	if bv == 2 {
		goto I
	}
	r = p
	ak = j
	al = j
	am = j
J:
	bE = m.G1
	if bE == 2 {
		goto K
	}
	an = j
L:
	bL = m.G1
	if bL == 0 {
		goto M
	}
	at = j
	t = ak
	au = al
	u = am
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	L = au
P:
	bS = m.G1
	aB = 0
	if base.B2i32(bS == aB)|base.B2i32(an == aB) != 0 {
		goto Q
	}
c:
	bU = m.G1
	if bU == 0 {
		goto R
	}
d:
	b4 = m.G1
	if b4 == 1 {
		Z = p
		aa = 0
		goto b
	}
	goto t
I:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bA
	ak = bD
	al = bB
	am = bC
	goto J
S:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = N
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	goto d
K:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	an = bK
	goto L
M:
	bM = m.G0
	J = bM - 16
	m.G0 = J
	ao = *(*int32)(unsafe.Add(a, _consts[52]))
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	if ap != 0 {
		s = ap
		goto e
	}
	m.StepsLeft = b - 1
	aq = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if as == ar {
		s = ar
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(as+12)))
	s = bN
e:
	bO = *(*int32)(unsafe.Add(a, uint32(ao+44)))
	at = base.B2i32(s != bO)
	t = J
	au = s
	u = ao
	goto N
O:
	if at == 0 {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	if ax != 0 {
		K = ax
		goto f
	}
	m.StepsLeft = b - 1
	ay = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		K = az
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	K = bR
f:
	L = K
	goto P
T:
	av = u + 48
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	goto c
Q:
	N = 0
	m.StepsLeft = b - 1
	Fn11375(m, L, u, N, N, r)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto S
	}
	goto c
R:
	m.G0 = t + 16
	goto d
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b6+1404))) = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[52]))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+612)))
	w = base.B2i32(b8 != -1)
	goto w
x:
	if w == 0 {
		goto U
	}
V:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(d+584)))
	cb = *(*int32)(unsafe.Add(a, uint32(d+588)))
	if D != cb {
		goto W
	}
	aL = d + 580
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if D != 0 {
		goto X
	}
	S = 16
Y:
	m.StepsLeft = b - 1
	E = Fn12633(m, cd, S*12)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		a0 = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d+588))) = S
	*(*int32)(unsafe.Add(a, uint32(aL))) = E
	ce = *(*int32)(unsafe.Add(a, uint32(d+584)))
	T = ce
	aM = E
Z:
	U = aM + T*12
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(d+584))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = g - 328
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = g
	aN = *(*int32)(unsafe.Add(a, uint32(R+524)))
	if aN != 0 {
		goto aa
	}
	V = 5
ab:
	*(*int32)(unsafe.Add(a, uint32(R+472))) = V
	cf = 20112304
	cg = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = V + cg
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	if ch == 0 {
		goto ac
	}
ad:
	m.G0 = i + 16
	m.StepsLeft = b
	return
U:
	aD = 0
	e = 2766
	h = 3
	c = -256
	O = aD
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if x != 0 {
		goto af
	}
	aE = e
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = aE
	P = O << 3
	if e != x {
		goto ah
	}
	aF = 0
ai:
	if aF == 0 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if y != 0 {
		goto ak
	}
	aG = e
al:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = aG
	if y == 0 {
		goto g
	}
	if e == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	if z != 0 {
		goto am
	}
	aH = e
an:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = aH
	if z == 0 {
		goto h
	}
	if e == z {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if A != 0 {
		goto ao
	}
	aI = e
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = aI
	if A == 0 {
		goto i
	}
	if e == A {
		goto i
	}
	aJ = 4
	aK = c + 32
	if aK != 0 {
		h = h + aJ
		c = aK
		O = O + aJ
		goto ae
	}
	Q = -1
aq:
	ca = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(ca+612))) = Q
	if Q == -1 {
		goto y
	}
	goto V
a:
	*(*int32)(unsafe.Add(a, uint32(C+4))) = aD
	Q = B
	goto aq
g:
	B = h - 2
	C = P + 20125004
	goto a
h:
	B = h - 1
	C = P + 20125012
	goto a
i:
	B = h
	C = c + 20125276
	goto a
af:
	aE = x
	goto ag
ah:
	aF = x
	goto ai
aj:
	B = h - 3
	C = P + 20124996
	goto a
ak:
	aG = y
	goto al
am:
	aH = z
	goto an
ao:
	aI = A
	goto ap
W:
	cc = *(*int32)(unsafe.Add(a, uint32(d+580)))
	T = D
	aM = cc
	goto Z
X:
	S = D << 1
	goto Y
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = 5
	if uint32(aP) < uint32(aO) {
		goto ar
	}
	aQ = aP
as:
	V = aQ
	goto ab
ar:
	aQ = aO
	goto as
ac:
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	ci = *(*int32)(unsafe.Add(a, uint32(f+184)))
	aR = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if ci != aR {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+188)))
	ck = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cj != ck {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9990(m, f, aR)
	a = m.M
	b = m.StepsLeft
j:
	W = f + 48
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	aS = cl - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aS
	cm = *(*int32)(unsafe.Add(a, uint32(W)))
	if cm == 0 {
		goto at
	}
au:
	goto ad
at:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto au
z:
	aT = 0
	co = m.G1
	if co == 2 {
		goto av
	}
	X = 16938486
	F = aT
aw:
	cv = m.G1
	if cv == 2 {
		goto ax
	}
	aV = aT
ay:
	cC = m.G1
	if cC == 0 {
		goto az
	}
aA:
	cE = m.G1
	aX = 0
	if base.B2i32(cE == aX)|base.B2i32(aV == aX) != 0 {
		goto aB
	}
aC:
	cG = m.G1
	if cG == 0 {
		goto aD
	}
aE:
	aZ = 1
	cQ = m.G1
	if cQ == aZ {
		Z = w
		aa = aZ
		goto b
	}
	goto A
av:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aU)))
	cu = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	X = ct
	F = cu
	goto aw
aF:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = X
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = F
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	goto aE
ax:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aV = cB
	goto ay
az:
	cD = m.G0
	aW = cD - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = F
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5007(m, X, F)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto aF
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a1 = 0
	cT = m.G1
	if cT == 2 {
		goto aG
	}
	Y = 16778931
	G = a1
aH:
	c0 = m.G1
	if c0 == 2 {
		goto aI
	}
	a3 = a1
aJ:
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
aL:
	c9 = m.G1
	a5 = 0
	if base.B2i32(c9 == a5)|base.B2i32(a3 == a5) != 0 {
		goto aM
	}
aN:
	db = m.G1
	if db == 0 {
		goto aO
	}
aP:
	dl = m.G1
	if dl == 1 {
		Z = a0
		aa = 2
		goto b
	}
	goto E
aG:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(a2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Y = cY
	G = cZ
	goto aH
aQ:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Y
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = G
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	goto aP
aI:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a3 = c6
	goto aJ
aK:
	c8 = m.G0
	a4 = c8 - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = G
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5007(m, Y, G)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aQ
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6047(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cm, cn, co, cp, cq, c, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, a9, l, n, ba, x, y, o, V, p, q, cB, cC, cD, cE, cF int32
	var cG, cH, r, cI, cJ, W, X, s, cK, bb, ay, cL, cM, cN, cO, cP int32
	var bc, cQ, cR, Y, bd, cS, cT, cU, cV, cW, cX, cY, be, cZ, bf, i int32
	var bg, c0, c1, c2, bh, c3, c4, az, c5, bi, c6, c7, c8, c9, da, db int32
	var dc, bj, dd, de, df, bk, dg, aA, dh, aB, di, dj, dk, dl, dm, bl int32
	var dn, do, aC, bm, dp, aD, dq, dr, ds, dt, du, dv, dw, dx, bn, dy int32
	var dz, aE, dA, bo, dB, dC, aF, dD, dE, dF, dG, dH, dI, bp, dJ, dK int32
	var dL, bq, br, dM, z, dN, dO, Z, dP, aa, dQ, A, dR, dS, dT, dU int32
	var dV, ab, dW, dX, dY, dZ, ac, bs, bt, bu, d0, d1, d2, d3, d4, d5 int32
	var d6, bv, d7, d8, aG, bw, bx, by, bz, bA, d9, ad, ea, bB, ae, bC int32
	var af, eb, bD, ec, bE, bF, bG, bH, bI, ed, aH, aI, ee, bJ, aJ, ef int32
	var eg, eh, ei, ej, ek, el, em, ag, en, eo, ep, eq, bK, er, bL, bM int32
	var ah, ai, aK, aL, es, aM, bN, B, t, C, aN, bO, bP, j, u, et int32
	var bQ, bR, eu, aO, f, D, aj, ev, bS, g, ew, ak, ex, al, ey, am int32
	var ez, aP, v, bT, bU, bV, bW, aQ, bX, bY, bZ, aR, b0, b1, eA, E int32
	var F, eB, eC, eD, aS, b2, aT, w, aU, G, b3, aV, b4, b5, an, ao int32
	var b6, b7, eE, ap, b8, H, aq, ar, eF, aW, eG, eH, eI, eJ, eK, as int32
	var eL, eM, eN, eO, at, aX, b9, ca, eP, eQ, eR, eS, eT, eU, eV, cb int32
	var eW, eX, eY, aY, aZ, eZ, cc, e0, e1, cd, e2, e3, e4, e5, e6, e7 int32
	var e8, au, e9, fa, fb, ce, fc, a0, fd, av, k, I, J, fe, cf, a1 int32
	var cg, ch, a2, aw, a3, a4, ax, a5, a6, a7, ff, fg, h, fh, ci, fi int32
	var fj, a8, fk, cj, fl, fm, fn, fo, ck, fp, K, L, N, O, P, Q int32
	var R, S, T, U, fq, fr, fs, ft, fu, fv, d, fw, fx, fy, cl int32
	e = 0
	cm = m.G1
	if cm == 2 {
		goto q
	}
	a9 = l0
	l = l1
	n = e
	ba = e
	x = e
	y = e
	o = e
	V = e
	p = e
	q = e
r:
	cB = m.G1
	if cB == 2 {
		goto s
	}
	r = e
t:
	cI = m.G1
	if cI == 0 {
		goto u
	}
	X = a9
	s = ba
v:
	cK = m.G1
	bb = 0
	if base.B2i32(cK == bb)|base.B2i32(r == bb) != 0 {
		goto w
	}
	aA = X
x:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
	z = V
z:
	dN = m.G1
	if dN == 0 {
		goto A
	}
	Z = aA
B:
	dP = m.G1
	if dP == 0 {
		goto C
	}
	aa = Z
D:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
F:
	bK = aa
G:
	er = m.G1
	if er == 0 {
		goto H
	}
	ah = bK
	ai = l
	aK = x
	aL = y
I:
	es = m.G1
	if es == 0 {
		goto J
	}
	bN = ah
	B = o
	t = p
	C = q
K:
	aN = bN
	bO = ai
	bP = n
	j = aK
	u = aL
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = m.G1
	if et == 0 {
		goto M
	}
	f = aN
	D = bO
	aj = bP
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	H = f
	aq = D
	ar = aj
P:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(r == 3) != 0 {
		goto Q
	}
	a0 = u
R:
	fd = m.G1
	if fd == 0 {
		a2 = H
		aw = aq
		a3 = ar
		a4 = j
		ax = a0
		a5 = B
		a6 = t
		a7 = C
		goto f
	}
	av = H
	k = aq
	I = ar
	J = a0
d:
	fe = m.G1
	if fe == 0 {
		goto S
	}
	cg = av
	ch = j
T:
	a2 = cg
	aw = k
	a3 = I
	a4 = ch
	ax = J
	a5 = B
	a6 = t
	a7 = C
f:
	ff = m.G1
	if ff == 0 {
		goto U
	}
V:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(r == 4) != 0 {
		goto W
	}
	ck = aw
X:
	fp = m.G1
	if fp == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 40
	cq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = cr
	l = cA
	n = cs
	ba = ct
	x = cu
	y = cv
	o = cw
	V = cx
	p = cy
	q = cz
	goto r
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = U
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 40
	m.StepsLeft = b
	return 0
s:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	r = cH
	goto t
u:
	cJ = m.G0
	W = cJ - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l
	X = W + 12
	s = W
	goto v
w:
	ay = 0
	cL = m.G1
	if cL == 2 {
		goto Z
	}
	Y = X
	bd = ay
aa:
	cS = m.G1
	if cS == 2 {
		goto ab
	}
	be = ay
ac:
	cZ = m.G1
	if cZ == 0 {
		goto ad
	}
	i = bd
	bg = ay
ae:
	c0 = m.G1
	if c0 == 0 {
		goto af
	}
ag:
	c2 = m.G1
	bh = 0
	if base.B2i32(c2 == bh)|base.B2i32(be == bh) != 0 {
		goto ah
	}
	az = i
ai:
	c5 = m.G1
	if c5 == 0 {
		goto aj
	}
ak:
	bi = az
al:
	c6 = m.G1
	if c6 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dg = m.G1
	if dg == 1 {
		K = X
		L = l
		N = n
		O = x
		P = y
		Q = o
		R = V
		S = p
		T = q
		U = 0
		goto a
	}
	aA = bk
	goto x
Z:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 8
	cP = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	cR = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Y = cQ
	bd = cR
	goto aa
an:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Y
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = i
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	bk = 0
	goto g
ab:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	be = cY
	goto ac
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = bf
	bg = base.B2i32(bf == 0)
	goto ae
af:
	if bg != 0 {
		goto h
	}
	if i&3 != 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c1&31 == 5 {
		bi = i
		goto al
	}
h:
	goto ag
ah:
	m.StepsLeft = b - 1
	c3 = Fn7561(m, i, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto an
	}
	az = c3
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(Y))) = az
	goto ak
am:
	bk = bi
	goto g
y:
	aB = 0
	di = m.G1
	if di == 2 {
		goto ao
	}
	aC = aB
	bm = aB
ap:
	dp = m.G1
	if dp != 0 {
		goto aq
	}
	aD = 0
ar:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto as
	}
	bn = aB
at:
	if base.B2i32(dq == 0)|base.B2i32(bn == 0) != 0 {
		goto au
	}
	aE = aC
av:
	dA = m.G1
	if dA == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	br = 1
	dM = m.G1
	if dM == br {
		K = aA
		L = l
		N = n
		O = x
		P = y
		Q = o
		R = V
		S = p
		T = q
		U = br
		goto a
	}
	z = bq
	goto z
ao:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(bl)))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	aC = do
	bm = dn
	goto ap
ax:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aD
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aC
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	bq = 0
	goto i
aq:
	aD = bm
	goto ar
as:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bn = dx
	goto at
au:
	m.StepsLeft = b - 1
	dy = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto ax
	}
	aE = dy
	goto av
aw:
	if aE < 0 {
		aF = aD
		goto j
	}
	bo = aE & 16777215
	dB = *(*int32)(unsafe.Add(a, _consts[10]))
	if dB <= bo {
		aF = 0
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bo<<4)+uint32(_consts[11])))
	aF = dC
j:
	bq = aF
	goto i
A:
	dO = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = dO
	goto B
C:
	if Z != 0 {
		bK = Z
		goto G
	}
	aa = s + 8
	goto D
E:
	A = 0
	dR = m.G1
	if dR == 2 {
		goto ay
	}
	ac = aa
	bs = A
	bt = A
	bu = A
az:
	d0 = m.G1
	if d0 == 2 {
		goto aA
	}
	bv = A
aB:
	d7 = m.G1
	if d7 == 0 {
		goto aC
	}
	bB = A
	ae = bs
	bC = bt
	af = bu
aD:
	eb = m.G1
	if eb == 0 {
		goto aE
	}
	aI = bC
aF:
	ee = m.G1
	bJ = 0
	if base.B2i32(ee == bJ)|base.B2i32(bv == bJ) != 0 {
		goto aG
	}
k:
	eg = m.G1
	if eg == 0 {
		goto aH
	}
l:
	eq = m.G1
	if eq == 1 {
		K = aa
		L = l
		N = n
		O = x
		P = y
		Q = o
		R = z
		S = p
		T = q
		U = 2
		goto a
	}
	goto F
ay:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(ab)))
	dX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = dW
	bs = dZ
	bt = dX
	bu = dY
	goto az
aI:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = aJ
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	goto l
aA:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bv = d6
	goto aB
aC:
	d8 = m.G0
	aG = d8 - 16
	m.G0 = aG
	bw = *(*int32)(unsafe.Add(a, _consts[52]))
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	if bx != 0 {
		ad = bx
		goto m
	}
	m.StepsLeft = b - 1
	by = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = by
	bz = 0
	bA = *(*int32)(unsafe.Add(a, uint32(by+28)))
	if bA == bz {
		ad = bz
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	ad = d9
m:
	ea = *(*int32)(unsafe.Add(a, uint32(bw+44)))
	bB = base.B2i32(ad != ea)
	ae = aG
	bC = ad
	af = bw
	goto aD
aE:
	if bB == 0 {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	if bF != 0 {
		aH = bF
		goto n
	}
	m.StepsLeft = b - 1
	bG = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bG
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	if bI == bH {
		aH = bH
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	aH = ed
n:
	aI = aH
	goto aF
aJ:
	bD = af + 48
	ec = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = ec + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	*(*int32)(unsafe.Add(a, uint32(ac))) = bE
	goto k
aG:
	aJ = 0
	m.StepsLeft = b - 1
	Fn11375(m, aI, af, aJ, aJ, ac)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto aI
	}
	goto k
aH:
	m.G0 = ae + 16
	goto l
H:
	bL = *(*int32)(unsafe.Add(a, _consts[64]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ah = base.B2i32(bM == 0)
	ai = bL
	aK = bM
	aL = 2
	goto I
J:
	if ah != 0 {
		a2 = ah
		aw = ai
		a3 = n
		a4 = aK
		ax = aL
		a5 = o
		a6 = p
		a7 = q
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bN = ai + 4
	B = aM
	t = aM + 16
	C = aM + 12
	goto K
M:
	bQ = 61
	m.StepsLeft = b - 1
	bR = Fn12606(m, j, bQ)
	a = m.M
	b = m.StepsLeft
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if eu == bQ {
		goto aK
	}
	aO = 0
aL:
	f = aO
	D = aN
	aj = base.B2i32(aO == 0)
	goto N
aK:
	aO = bR
	goto aL
O:
	if aj != 0 {
		av = f
		k = D
		I = aj
		J = u
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)))
	g = f + 1
	if g&3 == 0 {
		v = g
		goto b
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ew == 0 {
		goto aM
	}
	ak = f + 2
	if ak&3 == 0 {
		v = ak
		goto b
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ex == 0 {
		E = ak
		goto c
	}
	cl = 3
	al = f + cl
	if al&cl == 0 {
		v = al
		goto b
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ey == 0 {
		E = al
		goto c
	}
	am = f + 4
	if am&3 == 0 {
		v = am
		goto b
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if ez == 0 {
		E = am
		goto c
	}
	aP = f + 5
	if aP&3 != 0 {
		E = aP
		goto c
	}
	v = aP
b:
	bT = v - 5
	bU = v - 4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 4
	bW = bT + bV
	aQ = bU + bV
	bX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bY = -2139062144
	if (16843008-bX|bX)&bY == bY {
		bT = bW
		bU = aQ
		goto aN
	}
	bZ = bW
	aR = aQ
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = 1
	b1 = bZ + b0
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if eA != 0 {
		bZ = b1
		aR = aR + b0
		goto aO
	}
	E = b1
c:
	F = E - g
aP:
	eB = base.B2i32(bS != F)
	if bS != F {
		av = g
		k = D
		I = eB
		J = u
		goto d
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if eC&32 != 0 {
		goto aQ
	}
	aS = t
aR:
	if F == 0 {
		goto aS
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b2 == 0 {
		goto aT
	}
	aT = f + 2
	w = aS
	aU = F - 1
	G = b2
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if G != b3 {
		an = w
		ao = G
		goto e
	}
	if b3 == 0 {
		an = w
		ao = G
		goto e
	}
	if aU == 0 {
		an = w
		ao = G
		goto e
	}
	aV = 1
	b4 = w + aV
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if b5 != 0 {
		aT = aT + aV
		w = b4
		aU = aU - aV
		G = b5
		goto aU
	}
	an = b4
	ao = 0
e:
	b6 = an
	b7 = ao
aV:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	ap = b7 - eE
aW:
	if ap != 0 {
		av = g
		k = D
		I = ap
		J = u
		goto d
	}
	b8 = j ^ -1
	H = b8 + g
	aq = b8
	ar = ap
	goto P
aM:
	F = 0
	goto aP
aQ:
	eD = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = eD
	goto aR
aS:
	ap = 0
	goto aW
aT:
	b6 = aS
	b7 = 0
	goto aV
Q:
	aW = 0
	eG = m.G1
	if eG == 2 {
		goto aX
	}
	at = j
	aX = H
	b9 = aW
	ca = aW
aY:
	eP = m.G1
	if eP == 2 {
		goto aZ
	}
	cb = aW
a0:
	eW = m.G1
	if eW == 0 {
		goto a1
	}
	aY = b9
	aZ = ca
a2:
	eZ = m.G1
	cc = 0
	if base.B2i32(eZ == cc)|base.B2i32(cb == cc) != 0 {
		goto a3
	}
	cd = at
a4:
	e2 = m.G1
	if e2 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fc = m.G1
	if fc == 1 {
		K = H
		L = aq
		N = ar
		O = j
		P = u
		Q = B
		R = z
		S = t
		T = C
		U = 3
		goto a
	}
	a0 = ce
	goto R
aX:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 16
	eK = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(as)))
	eM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = eL
	aX = eM
	b9 = eO
	ca = eN
	goto aY
a6:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aY
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	ce = 0
	goto o
aZ:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	cb = eV
	goto a0
a1:
	eX = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	eY = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	aY = eX
	aZ = eY
	goto a2
a3:
	m.StepsLeft = b - 1
	e0 = Fn9412(m, aY, at, aX, aZ)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto a6
	}
	cd = e0
	goto a4
a5:
	ce = cd
	goto o
S:
	cf = k + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 != 0 {
		aN = cf
		bO = k
		bP = I
		j = a1
		u = J
		goto L
	}
	cg = cf
	ch = a1
	goto T
U:
	fg = *(*int32)(unsafe.Add(a, _consts[6]))
	if fg == 0 {
		goto a7
	}
a8:
	goto V
a7:
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	fh = *(*int32)(unsafe.Add(a, uint32(h+184)))
	ci = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if fh != ci {
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h+188)))
	fj = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if fi != fj {
		goto p
	}
	m.StepsLeft = b - 1
	Fn9990(m, h, ci)
	a = m.M
	b = m.StepsLeft
p:
	a8 = h + 48
	fk = *(*int32)(unsafe.Add(a, uint32(a8)))
	cj = fk - 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cj
	*(*int32)(unsafe.Add(a, uint32(s+8))) = cj
	fl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fl == 0 {
		goto a9
	}
ba:
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(h+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, h+40)
	a = m.M
	b = m.StepsLeft
	goto ba
W:
	m.StepsLeft = b - 1
	fn = Fn5965(m, ax, z)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		K = a2
		L = aw
		N = a3
		O = a4
		P = ax
		Q = a5
		R = z
		S = a6
		T = a7
		U = 4
		goto a
	}
	ck = fn
	goto X
Y:
	m.G0 = s + 16
	m.StepsLeft = b
	return ck
}
func Fn6171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a5, a6, a7, a8, a9, e, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, aa, n, B, C, an, ao, D, E, ab, F, bk, bl, bm, bn, bo int32
	var bp, bq, o, br, ap, aq, G, p, bs, ar, as, bt, bu, bv, bw, bx int32
	var at, by, bz, H, au, bA, bB, bC, bD, bE, bF, bG, av, bH, bI, ac int32
	var bJ, aw, bK, bL, ax, bM, bN, bO, bP, bQ, bR, bS, ay, bT, bU, bV int32
	var az, bW, i, bX, I, bY, aA, aB, j, aC, g, aD, k, bZ, ad, aE int32
	var b0, aF, l, c, b1, b2, J, b3, ae, b4, b5, b6, b7, b8, q, b9 int32
	var ca, cb, cc, cd, af, ag, K, aG, aH, ce, cf, cg, ch, ci, cj, ck int32
	var aI, cl, cm, ah, aJ, cn, co, cp, ai, aj, cq, aK, cr, cs, aL, ct int32
	var cu, cv, cw, cx, cy, cz, r, cA, cB, cC, aM, aN, cD, d, cE, cF int32
	var aO, aP, ak, L, N, cG, O, al, am, cH, cI, cJ, aQ, cK, aR, cL int32
	var P, aS, aT, aU, Q, R, S, T, cM, cN, cO, aV, cP, U, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, cQ, s, V, W, X, Y, Z, cR, cS int32
	var cT, t, u, v, w, x, y, z, A, cU, cV, cW, cX, cY, cZ, f int32
	var c0, c1, c2 int32
	h = 0
	a5 = m.G1
	if a5 == 2 {
		goto e
	}
	aa = l0
	n = l1
	B = l2
	C = h
	an = h
	ao = h
	D = h
	E = h
	ab = h
	F = h
f:
	bk = m.G1
	if bk == 2 {
		goto g
	}
	o = h
h:
	br = m.G1
	if br == 0 {
		goto i
	}
	G = an
	p = ao
j:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(o == ar) != 0 {
		goto k
	}
	i = ab
l:
	bX = m.G1
	if bX == 0 {
		goto m
	}
	I = B
n:
	bY = m.G1
	if bY == 0 {
		goto o
	}
	aA = D
p:
	aB = I
	j = C
	aC = G
	g = aA
	aD = E
	k = F
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	aF = aB
	l = aC
	c = aD
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	J = aF
u:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	d = J
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	ak = j
	L = l
	N = k
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	am = ak
A:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	aQ = am
E:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	aT = aQ
	aU = L
G:
	Q = d
	R = aT
	S = aU
	T = N
H:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	aV = Q
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	aX = aV
	aY = g
L:
	aZ = aX
	a0 = R
	a1 = S
	a2 = aY
	a3 = c
	a4 = T
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	s = aZ
	V = a0
	W = a1
	X = a2
	Y = a3
	Z = a4
b:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(o == 4) != 0 {
		goto O
	}
P:
	cT = m.G1
	if cT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 40
	a9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = ba
	n = bj
	B = bb
	C = bc
	an = bd
	ao = be
	D = bf
	E = bg
	ab = bh
	F = bi
	goto f
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = A
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = z
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 40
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
	o = bq
	goto h
i:
	ap = m.G0
	aq = ap - 16
	m.G0 = aq
	G = ap
	p = aq
	goto j
k:
	as = 0
	bt = m.G1
	if bt == 2 {
		goto R
	}
	H = n
	au = as
S:
	bA = m.G1
	if bA == 2 {
		goto T
	}
	av = as
U:
	bH = m.G1
	if bH == 0 {
		goto V
	}
	ac = au
W:
	bJ = m.G1
	aw = 0
	if base.B2i32(bJ == aw)|base.B2i32(av == aw) != 0 {
		goto X
	}
	ax = H
Y:
	bM = m.G1
	if bM == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		t = B
		u = C
		v = G
		w = D
		x = E
		y = ab
		z = F
		A = 0
		goto a
	}
	i = az
	goto l
R:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	bz = *(*int32)(unsafe.Add(a, uint32(at)+4))
	H = by
	au = bz
	goto S
aa:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = H
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ac
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 8
	az = 0
	goto c
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	av = bG
	goto U
V:
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = bI
	goto W
X:
	m.StepsLeft = b - 1
	bK = Fn3907(m, ac, H)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto aa
	}
	ax = bK
	goto Y
Z:
	az = ax
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	I = base.B2i32(n == 0)
	goto n
o:
	if I != 0 {
		aZ = I
		a0 = C
		a1 = G
		a2 = D
		a3 = E
		a4 = F
		goto M
	}
	aA = 0
	goto p
r:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = ad + 4
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aE
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	aF = ad
	l = aE
	c = b0
	goto s
t:
	if c != 0 {
		b2 = *(*int32)(unsafe.Add(a, _consts[65]))
		J = b2
		goto u
	}
	Q = 2
	R = j
	S = l
	T = k
	goto H
v:
	ae = 0
	b4 = m.G1
	if b4 == 2 {
		goto ab
	}
	af = J
	ag = 8
	K = 19360492
	aG = ae
	aH = ae
ac:
	ce = m.G1
	if ce == 2 {
		goto ad
	}
	aI = ae
ae:
	cl = m.G1
	if cl == 0 {
		goto af
	}
	ai = aG
	aj = aH
ag:
	cq = m.G1
	aK = 0
	if base.B2i32(cq == aK)|base.B2i32(aI == aK) != 0 {
		goto ah
	}
	aL = K
ai:
	ct = m.G1
	if ct == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aN = 1
	cD = m.G1
	if cD == aN {
		t = J
		u = j
		v = l
		w = g
		x = c
		y = i
		z = k
		A = aN
		goto a
	}
	d = aM
	goto w
ab:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 20
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	af = b9
	ag = ca
	K = cb
	aG = cd
	aH = cc
	goto ac
ak:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ai
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	aM = 0
	goto d
ad:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aI = ck
	goto ae
af:
	cm = m.G0
	ah = cm - 16
	m.G0 = ah
	m.StepsLeft = b - 1
	aJ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aJ
	cn = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+328)))
	ai = cp
	aj = ah
	goto ag
ah:
	m.StepsLeft = b - 1
	cr = Fn5553(m, ai, af, ag, K)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto ak
	}
	aL = cr
	goto ai
aj:
	m.G0 = aj + 16
	aM = aL
	goto d
x:
	if d == 0 {
		s = d
		V = j
		W = l
		X = g
		Y = c
		Z = k
		goto b
	}
	if d&3 != 0 {
		s = d
		V = j
		W = l
		X = g
		Y = c
		Z = k
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if cF&31 != 12 {
		s = d
		V = j
		W = l
		X = g
		Y = c
		Z = k
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aP = aO & -2
	ak = aP
	L = aP
	N = aO
	goto y
z:
	O = ak
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 19360492 {
		aQ = O
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if al != 0 {
		O = al
		goto al
	}
	am = al
	goto A
B:
	m.StepsLeft = b - 1
	Fn5019(m, L, 19360492)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		t = d
		u = am
		v = L
		w = g
		x = c
		y = i
		z = N
		A = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aR = d + 20
	if N&1 == 0 {
		goto am
	}
	P = aR
an:
	*(*int32)(unsafe.Add(a, uint32(P))) = aa
	aS = P + 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = c
	aT = P
	aU = aS
	goto G
am:
	cL = *(*int32)(unsafe.Add(a, uint32(aR)))
	P = cL
	goto an
I:
	m.StepsLeft = b - 1
	cN = Fn3927(m, i, Q)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		t = Q
		u = R
		v = S
		w = g
		x = c
		y = i
		z = T
		A = 3
		goto a
	}
	aV = cN
	goto J
K:
	U = g + 1
	aW = base.B2i32(U != n)
	if U != n {
		aB = aW
		j = R
		aC = S
		g = U
		aD = c
		k = T
		goto q
	}
	aX = aW
	aY = U
	goto L
N:
	m.G0 = p + 16
	m.StepsLeft = b
	return i
O:
	m.StepsLeft = b - 1
	Fn5020(m, s, 16886275)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		t = s
		u = V
		v = W
		w = X
		x = Y
		y = i
		z = Z
		A = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6210(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, r, s, t, u, v, d int32
	var w, x, e, y, z, f, A, B, C, D, E, F, g, G, H, I int32
	var J, K int32
	h = m.G1
	if h == 2 {
		goto a
	}
	c = l0
b:
	p = m.G1
	if p == 2 {
		goto c
	}
	d = 0
d:
	w = m.G1
	if base.B2i32(w == 0)&(c&1) != 0 {
		goto e
	}
	x = m.G1
	e = 0
	if base.B2i32(x == e)|base.B2i32(d == e) != 0 {
		goto f
	}
	f = c
g:
	A = m.G1
	if A == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = m.G2
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k - 4
	l = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	c = o
	goto b
i:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(D))) = F + g
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + g
	m.StepsLeft = b
	return 0
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = v
	goto d
e:
	m.StepsLeft = b
	return c >> 1
f:
	m.StepsLeft = b - 1
	y = Fn7346(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	f = y
	goto g
h:
	m.StepsLeft = b
	return f
}
func Fn6271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bA, bB, bC, bD, bE, i, bF, bG, bH, bI, bJ, bK, d, H, j int32
	var al, aN, am, bL, bM, bN, bO, bP, bQ, bR, k, bS, bT, aO, c, bU int32
	var bV, l, bW, e, bX, bY, bZ, b0, aP, b1, b2, an, b3, aQ, b4, ao int32
	var b5, b6, aR, n, b7, b8, aS, b9, ca, aT, aU, ap, cb, cc, aq, I int32
	var cd, aV, aW, J, ce, aX, t, cf, cg, ch, ci, cj, o, ck, cl, cm int32
	var cn, co, cp, f, u, K, aY, aZ, ar, cq, cr, cs, ct, cu, cv, cw int32
	var v, cx, cy, a0, cz, cA, as, p, cB, cC, L, cD, a1, cE, cF, w int32
	var cG, cH, x, cI, cJ, a2, cK, N, cL, cM, cN, at, cO, cP, cQ, O int32
	var P, Q, R, S, cR, cS, cT, cU, cV, cW, q, cX, cY, cZ, c0, c1 int32
	var au, c2, c3, a3, g, h, av, c4, c5, c6, T, y, c7, c8, c9, da int32
	var db, dc, U, dd, de, df, dg, V, aw, ax, ay, dh, di, dj, dk, dl int32
	var dm, dn, do, a4, a5, dp, dq, a6, dr, ds, dt, du, dv, dw, dx, W int32
	var dy, dz, dA, a7, a8, dB, a9, dC, X, dD, ba, bb, z, r, bc, bd int32
	var dE, be, Y, Z, dF, dG, aa, ab, dH, dI, dJ, dK, dL, dM, ac, dN int32
	var dO, dP, dQ, ad, az, aA, aB, dR, dS, dT, dU, dV, dW, dX, dY, bf int32
	var bg, dZ, d0, bh, d1, d2, d3, d4, d5, d6, d7, ae, d8, d9, ea, bi int32
	var eb, bj, bk, bl, ec, ed, ee, af, A, ef, eg, eh, ei, ej, ek, ag int32
	var el, em, en, eo, ah, aC, aD, aE, ep, eq, er, es, et, eu, ev, ew int32
	var bm, bn, ex, ey, bo, ez, eA, eB, eC, eD, eE, eF, ai, eG, eH, eI int32
	var bp, eJ, aF, eK, bq, aG, br, bs, bt, bu, bv, bw, eL, bx, eM, aH int32
	var aI, eN, eO, eP, eQ, eR, eS, aj, eT, eU, eV, eW, aJ, aK, aL, aM int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, by, bz, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, ak, fe, ff, fg, fh, fi, B, C, D, E, F, fj, fk int32
	var fl, fm, fn, fo, s, fp, fq, fr int32
	_ = e5
	G = 0
	bA = m.G1
	if bA == 2 {
		goto p
	}
	d = l0
	H = l1
	j = l2
	al = G
	aN = G
	am = G
q:
	bL = m.G1
	if bL == 2 {
		goto r
	}
	k = G
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	c = aN
u:
	bU = m.G1
	if bU == 0 {
		goto v
	}
	I = al
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	J = I
y:
	ce = m.G1
	aX = 0
	if base.B2i32(ce == aX)|base.B2i32(k == aX) != 0 {
		goto z
	}
A:
	c1 = m.G1
	if c1 == 0 {
		g = d
		h = H
		av = J
		goto g
	}
	au = J
h:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	a3 = au
C:
	g = d
	h = H
	av = a3
g:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	T = av
	y = am
E:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(k == 1) != 0 {
		goto F
	}
	a9 = T
G:
	dC = m.G1
	if dC != 0 {
		goto H
	}
	X = base.B2i32(g == 1)
I:
	dD = m.G1
	if dD == 0 {
		goto J
	}
	ba = g
	bb = h
K:
	z = ba
	r = bb
	bc = X
	bd = y
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto M
	}
	Y = bc
	Z = bd
N:
	dF = m.G1
	if dF == 0 {
		goto O
	}
	aa = Y
	ab = Z
P:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(k == 2) != 0 {
		goto Q
	}
	bj = aa
R:
	bk = bj
	bl = ab
S:
	ec = m.G1
	if ec == 0 {
		goto T
	}
	af = bk
	A = bl
U:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(k == 3) != 0 {
		goto V
	}
	aF = af
W:
	eK = m.G1
	if eK == 0 {
		goto X
	}
	br = z
	bs = r
Y:
	bt = br
	bu = bs
	bv = aF
	bw = A
Z:
	eL = m.G1
	if eL == 0 {
		goto aa
	}
	aH = bt
	aI = bu
ab:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(k == 4) != 0 {
		goto ac
	}
c:
	fi = m.G1
	if fi == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bF
	H = bK
	j = bG
	al = bH
	aN = bI
	am = bJ
	goto q
a:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = F
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = E
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 24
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
	k = bR
	goto s
t:
	bT = m.G0
	aO = bT - 16
	m.G0 = aO
	c = aO
	goto u
v:
	if d != 0 {
		I = base.B2i32(d < 2)
		goto w
	}
	bV = m.G0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bV-16)+12)) = l
	bW = *(*int32)(unsafe.Add(a, uint32(l+8)))
	e = bW
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if bX != 0 {
		goto af
	}
ag:
	bZ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if b0&2147418113 == 1717960705 {
		goto ah
	}
	aP = e + 28
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(aP) < uint32(b1+b2<<2) {
		e = aP
		goto ae
	}
d:
	aT = l + 68
ai:
	aU = 2
	ap = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ap == 0 {
		aq = aU
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cb&126976 != 8192 {
		aq = aU
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	aq = cc
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aq
	g = 1
	h = c + 8
	av = al
	goto g
j:
	aT = n - 8
	goto ai
e:
	b7 = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	if b7 == n {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = 5
	if b8&aS != aS {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+1)))
	if ca&1 == 0 {
		goto j
	}
	goto d
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if aR == 0 {
		goto d
	}
	n = aR
	goto e
aj:
	an = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if b3&2 != 0 {
		n = an
		goto e
	}
	aQ = an
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ-4)))
	ao = b4 & -4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if b5&2 == 0 {
		aQ = ao
		goto ak
	}
	n = ao
	goto e
af:
	bY = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bY != 0 {
		goto aj
	}
	goto ag
x:
	if I != 0 {
		au = I
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[66]))
	aW = base.B2i32(aV == 2)
	if aV == 2 {
		au = aW
		goto h
	}
	J = aW
	goto y
z:
	t = 0
	cf = m.G1
	if cf == 2 {
		goto al
	}
	f = 1
	u = 16868529
	K = t
	aY = t
	aZ = t
	ar = t
am:
	cq = m.G1
	if cq == 2 {
		goto an
	}
	v = t
ao:
	cx = m.G1
	if cx == 0 {
		goto ap
	}
	as = aY
	p = aZ
aq:
	cB = m.G1
	if cB == 0 {
		goto ar
	}
	L = as
as:
	cD = m.G1
	a1 = 0
	if base.B2i32(cD == a1)|base.B2i32(v == a1) != 0 {
		goto at
	}
	w = L
au:
	cG = m.G1
	if cG == 0 {
		goto av
	}
	x = ar
aw:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(v == 1) != 0 {
		goto ax
	}
	N = u
ay:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(v == 2) != 0 {
		goto az
	}
	at = f
aA:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(v == 3) != 0 {
		goto aB
	}
f:
	cQ = m.G1
	if cQ == 0 {
		goto aC
	}
k:
	c0 = m.G1
	if c0 == 1 {
		B = d
		C = H
		D = J
		E = am
		F = 0
		goto a
	}
	goto A
al:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+16))
	co = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = ck
	u = cp
	K = cl
	aY = cm
	aZ = cn
	ar = co
	goto am
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = S
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = R
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	goto k
an:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	v = cw
	goto ao
ap:
	cy = m.G0
	a0 = cy - 16
	m.G0 = a0
	m.StepsLeft = b - 1
	cz = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	as = base.B2i32(cA == 2)
	p = a0
	goto aq
ar:
	if as != 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, _consts[67]))
	if int32(uint32(cC)>>(uint(f)%32))&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = K
	L = p + 12
	goto as
at:
	m.StepsLeft = b - 1
	cE = Fn11036(m, L)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		O = f
		P = u
		Q = L
		R = ar
		S = 0
		goto b
	}
	w = cE
	goto au
av:
	cH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	x = cH
	goto aw
ax:
	m.StepsLeft = b - 1
	cJ = Fn4987(m, 0, w, x, u, K)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cK = m.G1
	if cK == a2 {
		O = f
		P = u
		Q = w
		R = x
		S = a2
		goto b
	}
	N = cJ
	goto ay
az:
	m.StepsLeft = b - 1
	cM = Fn4993(m, f)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		O = f
		P = N
		Q = w
		R = x
		S = 2
		goto b
	}
	at = cM
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4992(m, N, at)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		O = at
		P = N
		Q = w
		R = x
		S = 3
		goto b
	}
	goto f
aC:
	m.G0 = p + 16
	goto k
B:
	c3 = base.B2i32(d <= 0)
	if d <= 0 {
		goto c
	}
	a3 = c3
	goto C
D:
	c5 = *(*int32)(unsafe.Add(a, _consts[68]))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c6
	T = c5
	y = c + 12
	goto E
F:
	c8 = m.G1
	if c8 == 2 {
		goto aD
	}
	V = j
	aw = T
	ax = 1
	ay = y
aE:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aF
	}
	a4 = 0
aG:
	if base.B2i32(dh == 0)|base.B2i32(a4 == 0) != 0 {
		goto aH
	}
	a6 = V
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a8 = 1
	dB = m.G1
	if dB == a8 {
		B = g
		C = h
		D = T
		E = y
		F = a8
		goto a
	}
	a9 = a7
	goto G
aD:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	de = *(*int32)(unsafe.Add(a, uint32(U)+4))
	df = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dd
	aw = de
	ax = df
	ay = dg
	goto aE
aK:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ay
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	a7 = 0
	goto l
aF:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	a4 = do
	goto aG
aH:
	a5 = 1
	m.StepsLeft = b - 1
	dp = Fn10805(m, V, aw, ax, ay, a5)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == a5 {
		goto aK
	}
	a6 = dp
	goto aI
aJ:
	a7 = a6
	goto l
H:
	X = a9
	goto I
J:
	if X != 0 {
		bt = g
		bu = h
		bv = X
		bw = y
		goto Z
	}
	ba = g - 1
	bb = h + 4
	goto K
M:
	be = *(*int32)(unsafe.Add(a, _consts[66]))
	Y = be
	Z = base.B2i32(be == 2)
	goto N
O:
	if Z != 0 {
		bk = Y
		bl = Z
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	dG = *(*int32)(unsafe.Add(a, _consts[68]))
	aa = dG
	ab = c + 12
	goto P
Q:
	dI = m.G1
	if dI == 2 {
		goto aL
	}
	ad = j
	az = aa
	aA = 1
	aB = ab
aM:
	dR = m.G1
	dS = m.G1
	if dS == 2 {
		goto aN
	}
	bf = 0
aO:
	if base.B2i32(dR == 0)|base.B2i32(bf == 0) != 0 {
		goto aP
	}
	bh = ad
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eb = m.G1
	if eb == 1 {
		B = z
		C = r
		D = aa
		E = ab
		F = 2
		goto a
	}
	bj = bi
	goto R
aL:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 16
	dM = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(ac)))
	dO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = dN
	az = dO
	aA = dP
	aB = dQ
	goto aM
aS:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aB
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	bi = 0
	goto m
aN:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bf = dY
	goto aO
aP:
	bg = 1
	m.StepsLeft = b - 1
	dZ = Fn10805(m, ad, az, aA, aB, bg)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == bg {
		goto aS
	}
	bh = dZ
	goto aQ
aR:
	bi = bh
	goto m
T:
	ed = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ed
	ee = *(*int32)(unsafe.Add(a, _consts[68]))
	af = ee
	A = c + 12
	goto U
V:
	eg = m.G1
	if eg == 2 {
		goto aT
	}
	ah = j
	aC = af
	aD = 1
	aE = A
aU:
	ep = m.G1
	eq = m.G1
	if eq == 2 {
		goto aV
	}
	bm = 0
aW:
	if base.B2i32(ep == 0)|base.B2i32(bm == 0) != 0 {
		goto aX
	}
	bo = ah
aY:
	ez = m.G1
	if ez == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eJ = m.G1
	if eJ == 1 {
		B = z
		C = r
		D = af
		E = A
		F = 3
		goto a
	}
	aF = bp
	goto W
aT:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ag)))
	em = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = el
	aC = em
	aD = en
	aE = eo
	goto aU
a0:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aE
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 16
	bp = 0
	goto n
aV:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bm = ew
	goto aW
aX:
	bn = 1
	m.StepsLeft = b - 1
	ex = Fn10805(m, ah, aC, aD, aE, bn)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bn {
		goto a0
	}
	bo = ex
	goto aY
aZ:
	bp = bo
	goto n
X:
	bq = r + 4
	aG = z - 1
	if aG != 0 {
		z = aG
		r = bq
		bc = aF
		bd = A
		goto L
	}
	br = aG
	bs = bq
	goto Y
aa:
	bx = *(*int32)(unsafe.Add(a, _consts[69]))
	if bx == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	eM = *(*int32)(unsafe.Add(a, _consts[68]))
	aH = eM
	aI = c + 12
	goto ab
ac:
	eO = m.G1
	if eO == 2 {
		goto a1
	}
	aJ = j
	aK = aH
	aL = 1
	aM = aI
a2:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto a3
	}
	by = 0
a4:
	if base.B2i32(eX == 0)|base.B2i32(by == 0) != 0 {
		goto a5
	}
a6:
	e7 = m.G1
	if e7 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fh = m.G1
	if fh == 1 {
		B = aH
		C = aI
		D = bv
		E = bw
		F = 4
		goto a
	}
	goto c
a1:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aj)))
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aJ = eT
	aK = eU
	aL = eV
	aM = eW
	goto a2
a7:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aM
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 16
	goto o
a3:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	by = e4
	goto a4
a5:
	bz = 1
	m.StepsLeft = b - 1
	e5 = Fn10805(m, aJ, aK, aL, aM, bz)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == bz {
		goto a7
	}
	goto a6
ad:
	m.G0 = c + 16
	m.StepsLeft = b
	return 2
}
func Fn6291(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6, a7, a8, a9, d, al int32
	var T, U, V, am, W, ba, bb, bc, bd, be, bf, bg, l, bh, bi, an int32
	var bj, A, n, bk, B, ao, ap, bl, o, aq, f, X, j, g, ar, bm int32
	var Y, C, as, bn, D, Z, bo, at, bp, bq, E, aa, br, au, av, aw int32
	var bs, ax, e, c, bt, bu, ay, bv, F, bw, G, H, az, I, p, bx int32
	var ab, by, bz, bA, bB, bC, aA, bD, bE, aB, aC, bF, bG, bH, bI, bJ int32
	var bK, bL, aD, bM, bN, aE, bO, ac, J, bP, aF, ad, ae, aG, bQ, q int32
	var bR, bS, K, bT, aH, af, bU, aI, r, aJ, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, aK, b3, b4, b5, b6, b7, b8, b9, L, ca, ag, aL, cb, aM int32
	var ah, aN, aO, aP, aQ, cc, N, O, P, Q, s, R, cd, ce, aR, cf int32
	var cg, ch, ci, cj, aS, ck, cl, S, ai, cm, cn, co, cp, cq, cr, cs int32
	var aj, ct, aT, cu, cv, ak, cw, aU, cx, cy, aV, aW, cz, cA, cB, cC int32
	var cD, cE, aX, cF, cG, cH, cI, cJ, t, u, v, w, x, y, z, cK int32
	var cL, cM, cN, cO, cP, k, cQ, cR, cS int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	d = l0
	al = h
	T = h
	U = h
	V = h
	am = h
	W = h
k:
	ba = m.G1
	if ba == 2 {
		goto l
	}
	l = h
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	A = al
	n = am
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	o = A
	aq = h
	f = T
	X = U
	j = V
	g = W
	ar = h
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	D = d
	Z = X
s:
	bo = m.G1
	at = 0
	if base.B2i32(bo == at)|base.B2i32(l == at) != 0 {
		goto t
	}
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	E = D
	aa = Z
e:
	br = m.G1
	if br == 0 {
		goto w
	}
	au = E
	av = aa
x:
	if g != 0 {
		goto y
	}
	aw = 16959822
z:
	bs = m.G1
	if bs != 0 {
		goto A
	}
	ax = aw
B:
	e = au
	c = ax
b:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	F = o
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	I = F
	p = j
F:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
H:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	L = I
J:
	ca = m.G1
	if ca|L == 0 {
		N = e
		O = L
		P = f
		Q = c
		s = p
		R = g
		goto d
	}
	ag = L
	aL = p
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
M:
	aM = e
	ah = ag
	aN = f
	aO = c
	aP = aL
	aQ = g
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	N = aM
	O = ah
	P = aN
	Q = aO
	s = aP
	R = aQ
d:
	cd = m.G1
	if cd != 0 {
	}
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(l == 4) != 0 {
		goto P
	}
Q:
	cJ = m.G1
	if cJ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	d = a3
	al = a4
	T = a9
	U = a5
	V = a6
	am = a7
	W = a8
	goto k
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = z
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = v
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 28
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
	l = bg
	goto m
n:
	bi = m.G0
	an = bi - 16
	m.G0 = an
	bj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	A = bj
	n = an
	goto o
p:
	if A != 0 {
		aM = d
		ah = A
		aN = T
		aO = U
		aP = V
		aQ = W
		goto N
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(B&3<<2)+uint32(_consts[70])))
	ap = int32(uint32(B)>>6) & 1
	bl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	o = B
	aq = ap
	f = bl
	X = base.B2i32(ap == 0)
	j = int32(uint32(ao) >> 26)
	g = B << 4 & 32768
	ar = ao
	goto q
r:
	if X == 0 {
		goto S
	}
	C = 16783951
	switch j - 1 {
	case 0:
		E = d
		aa = C
		goto e
	case 1, 2:
		goto f
	case 3:
		e = d
		c = C
		goto b
	case 4:
		au = d
		av = C
		goto x
	default:
		as = C
	}
T:
	*(*int32)(unsafe.Add(a, uint32(n))) = ar | (aq | (g | o<<5&4096))
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	D = bn
	Z = as
	goto s
f:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Y = 16911905
	switch j - 1 {
	case 0:
		E = d
		aa = Y
		goto e
	case 1, 2:
		goto f
	case 3:
		e = d
		c = Y
		goto b
	case 4:
	default:
		as = Y
		goto T
	}
	e = d
	c = 16959837
	goto b
t:
	m.StepsLeft = b - 1
	Fn4979(m, D, 16783156, n)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		t = D
		u = o
		v = f
		w = Z
		x = j
		y = g
		z = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	e = E
	c = 16832323
	goto b
y:
	aw = 16959807
	goto z
A:
	ax = av
	goto B
C:
	m.StepsLeft = b - 1
	bu = Fn12553(m, f, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bv = m.G1
	if bv == ay {
		t = e
		u = o
		v = f
		w = c
		x = j
		y = g
		z = ay
		goto a
	}
	F = bu
	goto D
E:
	if F != 0 {
		ag = F
		aL = j
		goto K
	}
	G = *(*int32)(unsafe.Add(a, _consts[35]))
	H = G - 33
	if 15 < uint32(H) {
		N = e
		O = H
		P = f
		Q = c
		s = G
		R = g
		goto d
	}
	az = base.B2i32(int32(1)<<(uint(H)%32)&33025 == 0)
	if int32(1)<<(uint(H)%32)&33025 == 0 {
		N = e
		O = az
		P = f
		Q = c
		s = G
		R = g
		goto d
	}
	I = az
	p = G
	goto F
G:
	ab = 0
	by = m.G1
	if by == 2 {
		goto U
	}
	aB = ab
	aC = ab
V:
	bF = m.G1
	if bF == 2 {
		goto W
	}
	aD = ab
X:
	bM = m.G1
	if bM == 0 {
		goto Y
	}
	ac = aB
	J = aC
Z:
	bP = m.G1
	if bP == 0 {
		goto aa
	}
	af = ac
ab:
	bU = m.G1
	aI = 0
	if base.B2i32(bU == aI)|base.B2i32(aD == aI) != 0 {
		goto ac
	}
g:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
h:
	b6 = m.G1
	if b6 == 1 {
		t = e
		u = I
		v = f
		w = c
		x = p
		y = g
		z = 2
		goto a
	}
	goto H
U:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	bE = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = bD
	aC = bE
	goto V
ae:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aJ
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = af
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = J
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	goto h
W:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aD = bL
	goto X
Y:
	bN = m.G0
	aE = bN - 16
	m.G0 = aE
	bO = *(*int32)(unsafe.Add(a, _consts[52]))
	ac = base.B2i32(bO == 0)
	J = aE
	goto Z
aa:
	if ac != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	if aF == 0 {
		goto af
	}
	q = aF
ag:
	if q == 0 {
		K = q
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, _consts[53]))
	if bR != 0 {
		K = q
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q+328)))
	aH = bS
ah:
	af = aH
	goto ab
c:
	m.StepsLeft = b - 1
	bT = Fn5522(m, K)
	a = m.M
	b = m.StepsLeft
	aH = bT
	goto ah
af:
	m.StepsLeft = b - 1
	ad = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ad
	ae = 0
	if ad == ae {
		K = ae
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if aG == 0 {
		K = ae
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	q = bQ
	goto ag
ac:
	r = 1
	aJ = 0
	m.StepsLeft = b - 1
	Fn5693(m, af, r, r, r, aJ, r)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == r {
		goto ae
	}
	goto g
ad:
	m.G0 = J + 16
	goto h
I:
	m.StepsLeft = b - 1
	b8 = Fn12553(m, f, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		t = e
		u = I
		v = f
		w = c
		x = p
		y = g
		z = 3
		goto a
	}
	L = b8
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ag
	goto M
O:
	m.G0 = n + 16
	m.StepsLeft = b
	return ah
P:
	aR = 0
	cf = m.G1
	if cf == 2 {
		goto ai
	}
	S = s
	ai = aR
aj:
	cm = m.G1
	if cm == 2 {
		goto ak
	}
	aj = aR
al:
	ct = m.G1
	aT = 0
	if base.B2i32(ct == aT)|base.B2i32(aj == aT) != 0 {
		goto am
	}
	ak = S
an:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(aj == 1) != 0 {
		goto ao
	}
ap:
	cy = m.G1
	if cy == 0 {
		goto aq
	}
ar:
	cI = m.G1
	if cI == 1 {
		t = N
		u = O
		v = P
		w = Q
		x = s
		y = R
		z = 4
		goto a
	}
	goto Q
ai:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aS)))
	cl = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	S = ck
	ai = cl
	goto aj
i:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aW
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ai
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	goto ar
ak:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aj = cs
	goto al
am:
	m.StepsLeft = b - 1
	cu = Fn5105(m, S, ai)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aV = S
		aW = 0
		goto i
	}
	ak = cu
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5150(m, ak)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cx = m.G1
	if cx == aU {
		aV = ak
		aW = aU
		goto i
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6347(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aP, aQ, aR, aS, aT, ak, aU, aV, l, al, aW, aX, aY, aZ, a0 int32
	var a1, a2, c, a3, am, r, an, a4, ao, g, a5, ap, G, n, s, a6 int32
	var aq, H, a7, ar, a8, a9, j, ba, as, at, h, I, bb, bc, au, bd int32
	var t, be, av, J, bf, bg, bh, u, bi, aw, K, bj, bk, v, bl, bm int32
	var bn, k, o, bo, bp, bq, ax, L, br, bs, w, bt, bu, bv, N, x int32
	var bw, O, bx, by, bz, bA, bB, ay, bC, bD, az, aA, bE, bF, bG, bH int32
	var bI, bJ, bK, aB, bL, bM, P, aC, Q, R, bN, aD, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, aE, bW, bX, bY, bZ, b0, b1, y, b2, b3, b4, z int32
	var S, b5, T, b6, b7, b8, b9, ca, U, cb, cc, cd, i, aF, aG, ce int32
	var cf, cg, ch, ci, cj, ck, A, cl, cm, cn, co, B, p, cp, aH, cq int32
	var cr, q, cs, C, ct, cu, cv, D, cw, cx, aI, cy, V, cz, cA, cB int32
	var W, X, Y, Z, cC, cD, cE, cF, cG, cH, aa, cI, cJ, cK, cL, cM int32
	var ab, aJ, cN, cO, cP, ac, ad, cQ, cR, cS, cT, cU, cV, ae, cW, cX int32
	var cY, E, af, ag, cZ, c0, c1, c2, c3, c4, c5, ah, c6, aK, c7, c8 int32
	var ai, c9, aL, da, db, aM, aN, dc, dd, de, df, dg, dh, aj, di, dj int32
	var dk, dl, dm, d, e, f, dn, do, dp, dq, dr, ds, aO, dt, du, dv int32
	_ = cx
	F = 0
	aP = m.G1
	if aP == 2 {
		goto g
	}
	l = l0
	al = F
h:
	aW = m.G1
	if aW == 2 {
		goto i
	}
	c = F
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	r = al
	an = F
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	n = l
	s = r
n:
	a6 = m.G1
	if s != 0 {
		goto o
	}
	aq = 1
p:
	H = 0
	a7 = m.G1
	if base.B2i32(a7 == H)|base.B2i32(c == H) != 0 {
		goto q
	}
	ar = H
r:
	if ar != 0 {
		goto s
	}
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	h = n
	I = s
v:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(c == 1) != 0 {
		goto w
	}
	t = I
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	J = t
z:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(c == 2) != 0 {
		goto A
	}
	u = J
B:
	bi = m.G1
	if bi == 0 {
		goto C
	}
	aw = h
	K = u
D:
	bj = m.G1
	if bj == 0 {
		goto E
	}
	v = aw
F:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(c == 3) != 0 {
		goto G
	}
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	k = v
	o = K
b:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
K:
	bq = m.G1
	if bq == 0 {
		goto L
	}
	ax = k
	L = o
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	w = ax
O:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(c == 5) != 0 {
		goto P
	}
Q:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	N = w
	x = L
S:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(c == 6) != 0 {
		goto T
	}
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	y = N
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(c == 7) != 0 {
		goto X
	}
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	z = y
	S = x
aa:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(c == 8) != 0 {
		goto ab
	}
ac:
	cM = m.G1
	if cM == 0 {
		goto ad
	}
	ab = z
	aJ = S
ae:
	cN = m.G1
	if cN == 0 {
		goto af
	}
	ac = ab
	ad = aJ
ag:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 9) != 0 {
		goto ah
	}
ai:
	dm = m.G1
	if dm == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	l = aU
	al = aV
	goto h
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = f
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = d
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = e
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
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
	c = a2
	goto j
k:
	am = *(*int32)(unsafe.Add(a, uint32(l+12)))
	r = am
	an = base.B2i32(am == 0)
	goto l
m:
	if an != 0 {
		aw = l
		K = r
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r - -64)))
	if ao != 0 {
		goto ak
	}
	g = l
al:
	a5 = base.B2i32(g == 0)
	if g == 0 {
		k = g
		o = a5
		goto b
	}
	ap = g & 3
	if ap != 0 {
		k = g
		o = ap
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G&2048 != 0 {
		k = g
		o = G
		goto b
	}
	n = g
	s = base.B2i32(G&16415 != 16389)
	goto n
ak:
	g = ao
	goto al
o:
	aq = a6
	goto p
q:
	ar = aq
	goto r
s:
	m.StepsLeft = b - 1
	Fn9456(m, n)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		d = n
		e = s
		f = 0
		goto a
	}
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ba = base.B2i32(j == 0)
	if j == 0 {
		ax = j
		L = ba
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(j+8)))
	at = base.B2i32(as < 0)
	if as < 0 {
		N = j
		x = at
		goto S
	}
	h = j
	I = at
	goto v
w:
	m.StepsLeft = b - 1
	bc = Fn6202(m, h)
	a = m.M
	b = m.StepsLeft
	au = 1
	bd = m.G1
	if bd == au {
		d = h
		e = I
		f = au
		goto a
	}
	t = bc
	goto x
y:
	av = base.B2i32(t < 0)
	if t < 0 {
		z = h
		S = av
		goto aa
	}
	J = av
	goto z
A:
	m.StepsLeft = b - 1
	bg = Fn10099(m, h, 3231, h, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		d = h
		e = J
		f = 2
		goto a
	}
	u = bg
	goto B
C:
	if u != 0 {
		ab = h
		aJ = u
		goto ae
	}
	m.StepsLeft = b
	return 1
E:
	bk = *(*int32)(unsafe.Add(a, _consts[71]))
	v = bk
	goto F
G:
	m.StepsLeft = b - 1
	Fn4979(m, v, 16849409, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		d = v
		e = K
		f = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn5120(m, k)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		d = k
		e = o
		f = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bs = *(*int32)(unsafe.Add(a, _consts[71]))
	w = bs
	goto O
P:
	m.StepsLeft = b - 1
	Fn4979(m, w, 16849409, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		d = w
		e = L
		f = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	O = 0
	bx = m.G1
	if bx == 2 {
		goto am
	}
	az = O
	aA = O
an:
	bE = m.G1
	if bE == 2 {
		goto ao
	}
	aB = O
ap:
	bL = m.G1
	if bL == 0 {
		goto aq
	}
	Q = az
	R = aA
ar:
	bN = m.G1
	aD = 0
	if base.B2i32(bN == aD)|base.B2i32(aB == aD) != 0 {
		goto as
	}
at:
	bP = m.G1
	if bP == 0 {
		goto au
	}
d:
	bZ = m.G1
	if bZ == 1 {
		d = N
		e = x
		f = 6
		goto a
	}
	goto U
am:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	bD = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = bD
	aA = bC
	goto an
av:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = R
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	goto d
ao:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aB = bK
	goto ap
aq:
	bM = m.G0
	P = bM - 16
	m.G0 = P
	m.StepsLeft = b - 1
	aC = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aC
	Q = aC
	R = P
	goto ar
as:
	m.StepsLeft = b - 1
	Fn10083(m, Q)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto av
	}
	goto at
au:
	m.G0 = R + 16
	goto d
V:
	b1 = *(*int32)(unsafe.Add(a, _consts[71]))
	y = b1
	goto W
X:
	m.StepsLeft = b - 1
	Fn4979(m, y, 19361040, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		d = y
		e = x
		f = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	T = 0
	b6 = m.G1
	if b6 == 2 {
		goto aw
	}
	i = z
	aF = T
	aG = T
ax:
	ce = m.G1
	if ce == 2 {
		goto ay
	}
	A = T
az:
	cl = m.G1
	if cl == 0 {
		goto aA
	}
	B = aF
	p = aG
aB:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)|base.B2i32(A == aH) != 0 {
		goto aC
	}
	q = B
aD:
	cs = m.G1
	if cs != 0 {
		goto aE
	}
	C = base.B2i32(p != 64)
aF:
	ct = m.G1
	if ct == 0 {
		goto aG
	}
	D = i
aH:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(A == 1) != 0 {
		goto aI
	}
aJ:
	V = D
e:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(A == 2) != 0 {
		goto aK
	}
aL:
	cB = m.G1
	if cB == 0 {
		goto aM
	}
aN:
	cL = m.G1
	if cL == 1 {
		d = z
		e = S
		f = 8
		goto a
	}
	goto ac
aw:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	i = cb
	aF = cd
	aG = cc
	goto ax
c:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = Z
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = X
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	goto aN
ay:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	A = ck
	goto az
aA:
	m.StepsLeft = b - 1
	cm = Fn5242(m)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(i+24)))
	B = co
	p = cn
	goto aB
aC:
	m.StepsLeft = b - 1
	cq = Fn5113(m, 16869289, p, B)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		W = i
		X = B
		Y = p
		Z = 0
		goto c
	}
	q = cq
	goto aD
aE:
	C = p
	goto aF
aG:
	if C != 0 {
		V = i
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if cu&131072 == 0 {
		V = i
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, _consts[72]))
	D = cv
	goto aH
aI:
	m.StepsLeft = b - 1
	cx = Fn10599(m, q, D, 27)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cy = m.G1
	if cy == aI {
		W = D
		X = q
		Y = C
		Z = aI
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5150(m, q)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		W = V
		X = q
		Y = C
		Z = 2
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cO = *(*int32)(unsafe.Add(a, _consts[35]))
	cP = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	ac = cP
	ad = cO
	goto ag
ah:
	cR = m.G1
	if cR == 2 {
		goto aO
	}
	E = 16908966
	af = ad
	ag = ac
aP:
	cZ = m.G1
	if cZ == 2 {
		goto aQ
	}
	ah = 0
aR:
	c6 = m.G1
	aK = 0
	if base.B2i32(c6 == aK)|base.B2i32(ah == aK) != 0 {
		goto aS
	}
	ai = E
aT:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(ah == 1) != 0 {
		goto aU
	}
aV:
	db = m.G1
	if db == 0 {
		goto aW
	}
aX:
	dl = m.G1
	if dl == 1 {
		d = ac
		e = ad
		f = 9
		goto a
	}
	goto ai
aO:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ae)))
	cX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	E = cW
	af = cX
	ag = cY
	goto aP
f:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aN
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	goto aX
aQ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ah = c5
	goto aR
aS:
	m.StepsLeft = b - 1
	c7 = Fn5113(m, E, af, ag)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		aM = E
		aN = 0
		goto f
	}
	ai = c7
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5150(m, ai)
	a = m.M
	b = m.StepsLeft
	aL = 1
	da = m.G1
	if da == aL {
		aM = ai
		aN = aL
		goto f
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6348(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aM, aN, aO, aP, aQ, J, aR, aS, aT, p, aj, ak, aU, aV, aW int32
	var aX, aY, aZ, a0, d, a1, al, w, l, a2, am, i, a3, an, K, L int32
	var x, c, y, a4, ao, N, a5, ap, a6, a7, q, aq, ar, j, O, a8 int32
	var a9, as, ba, n, bb, at, bc, bd, be, P, bf, bg, r, au, bh, bi int32
	var bj, av, aw, bk, ax, Q, R, bl, bm, z, bn, bo, bp, s, o, t int32
	var bq, br, bs, ay, S, T, bt, bu, A, bv, bw, bx, U, B, C, by int32
	var V, bz, bA, bB, bC, bD, az, bE, bF, aA, aB, bG, bH, bI, bJ, bK int32
	var bL, bM, aC, bN, bO, W, aD, X, Y, bP, aE, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, aF, bY, bZ, b0, b1, b2, b3, D, b4, b5, b6, Z, aG int32
	var aH, b7, aa, b8, b9, ca, cb, cc, ab, cd, ce, cf, k, aI, aJ, cg int32
	var ch, ci, cj, ck, cl, cm, E, cn, co, cp, cq, F, u, cr, aK, cs int32
	var ct, v, cu, G, cv, cw, cx, H, cy, cz, aL, cA, ac, cB, cC, cD int32
	var ad, ae, af, ag, cE, cF, cG, cH, cI, cJ, ah, cK, cL, cM, cN, cO int32
	var e, f, g, h, cP, cQ, cR, cS, cT, cU, ai, cV, cW, cX int32
	_ = cz
	I = 0
	aM = m.G1
	if aM == 2 {
		goto f
	}
	p = l0
	aj = I
	ak = I
g:
	aU = m.G1
	if aU == 2 {
		goto h
	}
	d = I
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	w = aj
	l = ak
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	x = p
	c = w
	y = l
m:
	a4 = m.G1
	if x != 0 {
		goto n
	}
	ao = 1
o:
	N = 0
	a5 = m.G1
	if base.B2i32(a5 == N)|base.B2i32(d == N) != 0 {
		goto p
	}
	ap = N
q:
	if ap != 0 {
		goto r
	}
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	j = x
	O = y
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	n = O
w:
	bb = m.G1
	at = 0
	if base.B2i32(bb == at)&base.B2i32(n < at) != 0 {
		Z = j
		aG = c
		aH = n
		goto x
	}
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	P = j
z:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto A
	}
	r = base.B2i32(P == 0)
B:
	if r != 0 {
		goto C
	}
	au = 1
D:
	if au != 0 {
		goto E
	}
	aw = r
F:
	bk = m.G1
	if bk == 0 {
		goto G
	}
	ax = aw
	Q = c
	R = n
H:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	z = ax
J:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	s = z
	o = Q
	t = R
b:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	ay = s
	S = o
	T = t
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	A = ay
S:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	bx = m.G1
	if bx == 0 {
		goto V
	}
	U = A
	B = S
	C = T
W:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 7) != 0 {
		goto X
	}
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	D = U
aa:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 8) != 0 {
		goto ab
	}
ac:
	b6 = m.G1
	if b6 == 0 {
		goto ad
	}
	Z = D
	aG = B
	aH = C
x:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 9) != 0 {
		goto ae
	}
af:
	cO = m.G1
	if cO == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	aS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = aR
	aj = aT
	ak = aS
	goto g
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = h
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = g
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	m.StepsLeft = b
	return 0
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d = a0
	goto i
j:
	al = *(*int32)(unsafe.Add(a, uint32(p+12)))
	w = al
	l = base.B2i32(al == 0)
	goto k
l:
	if l != 0 {
		ax = p
		Q = w
		R = l
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(w - -64)))
	if am != 0 {
		goto ah
	}
	i = p
ai:
	a3 = base.B2i32(i == 0)
	if i == 0 {
		s = a3
		o = i
		t = l
		goto b
	}
	an = i & 3
	if an != 0 {
		s = an
		o = i
		t = l
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = K & 2048
	if L != 0 {
		s = K
		o = i
		t = L
		goto b
	}
	x = base.B2i32(K&16415 != 16389)
	c = i
	y = L
	goto m
ah:
	i = am
	goto ai
n:
	ao = a4
	goto o
p:
	ap = ao
	goto q
r:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		e = x
		f = c
		g = y
		h = 0
		goto a
	}
	goto s
t:
	q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if q == 0 {
		ay = q
		S = c
		T = y
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ar = base.B2i32(aq < 0)
	if aq < 0 {
		U = q
		B = c
		C = ar
		goto W
	}
	j = q
	O = ar
	goto u
v:
	m.StepsLeft = b - 1
	a9 = Fn6202(m, j)
	a = m.M
	b = m.StepsLeft
	as = 1
	ba = m.G1
	if ba == as {
		e = j
		f = c
		g = O
		h = as
		goto a
	}
	n = a9
	goto w
y:
	m.StepsLeft = b - 1
	bd = Fn10099(m, j, 3232, j, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = j
		f = c
		g = n
		h = 2
		goto a
	}
	P = bd
	goto z
A:
	r = P
	goto B
C:
	au = bf
	goto D
E:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 3) != 0 {
		goto aj
	}
	av = r
ak:
	aw = av
	goto F
aj:
	m.StepsLeft = b - 1
	bi = Fn6347(m, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		e = r
		f = c
		g = n
		h = 3
		goto a
	}
	av = bi
	goto ak
G:
	m.StepsLeft = b
	return 1
I:
	bm = *(*int32)(unsafe.Add(a, _consts[71]))
	z = bm
	goto J
K:
	m.StepsLeft = b - 1
	Fn4979(m, z, 16849409, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		e = z
		f = Q
		g = R
		h = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn5120(m, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		e = s
		f = o
		g = t
		h = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bu = *(*int32)(unsafe.Add(a, _consts[71]))
	A = bu
	goto S
T:
	m.StepsLeft = b - 1
	Fn4979(m, A, 16849409, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		e = A
		f = S
		g = T
		h = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	V = 0
	bz = m.G1
	if bz == 2 {
		goto al
	}
	aA = V
	aB = V
am:
	bG = m.G1
	if bG == 2 {
		goto an
	}
	aC = V
ao:
	bN = m.G1
	if bN == 0 {
		goto ap
	}
	X = aA
	Y = aB
aq:
	bP = m.G1
	aE = 0
	if base.B2i32(bP == aE)|base.B2i32(aC == aE) != 0 {
		goto ar
	}
as:
	bR = m.G1
	if bR == 0 {
		goto at
	}
d:
	b1 = m.G1
	if b1 == 1 {
		e = U
		f = B
		g = C
		h = 7
		goto a
	}
	goto Y
al:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	bF = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bF
	aB = bE
	goto am
au:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Y
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = X
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	goto d
an:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aC = bM
	goto ao
ap:
	bO = m.G0
	W = bO - 16
	m.G0 = W
	m.StepsLeft = b - 1
	aD = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aD
	X = aD
	Y = W
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn10083(m, X)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto au
	}
	goto as
at:
	m.G0 = Y + 16
	goto d
Z:
	b3 = *(*int32)(unsafe.Add(a, _consts[71]))
	D = b3
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4979(m, D, 19361040, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		e = D
		f = B
		g = C
		h = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aa = 0
	b8 = m.G1
	if b8 == 2 {
		goto av
	}
	k = Z
	aI = aa
	aJ = aa
aw:
	cg = m.G1
	if cg == 2 {
		goto ax
	}
	E = aa
ay:
	cn = m.G1
	if cn == 0 {
		goto az
	}
	F = aI
	u = aJ
aA:
	cr = m.G1
	aK = 0
	if base.B2i32(cr == aK)|base.B2i32(E == aK) != 0 {
		goto aB
	}
	v = F
aC:
	cu = m.G1
	if cu != 0 {
		goto aD
	}
	G = base.B2i32(u != 64)
aE:
	cv = m.G1
	if cv == 0 {
		goto aF
	}
	H = k
aG:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(E == 1) != 0 {
		goto aH
	}
aI:
	ac = H
e:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(E == 2) != 0 {
		goto aJ
	}
aK:
	cD = m.G1
	if cD == 0 {
		goto aL
	}
aM:
	cN = m.G1
	if cN == 1 {
		e = Z
		f = aG
		g = aH
		h = 9
		goto a
	}
	goto af
av:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	ce = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	k = cd
	aI = cf
	aJ = ce
	goto aw
c:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ag
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto aM
ax:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = cm
	goto ay
az:
	m.StepsLeft = b - 1
	co = Fn5242(m)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(k+24)))
	F = cq
	u = cp
	goto aA
aB:
	m.StepsLeft = b - 1
	cs = Fn5113(m, 16869289, u, F)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ad = k
		ae = F
		af = u
		ag = 0
		goto c
	}
	v = cs
	goto aC
aD:
	G = u
	goto aE
aF:
	if G != 0 {
		ac = k
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if cw&131072 == 0 {
		ac = k
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, _consts[72]))
	H = cx
	goto aG
aH:
	m.StepsLeft = b - 1
	cz = Fn10599(m, v, H, 27)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cA = m.G1
	if cA == aL {
		ad = H
		ae = v
		af = G
		ag = aL
		goto c
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5150(m, v)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ad = ac
		ae = v
		af = G
		ag = 2
		goto c
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6417(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aY, aZ, a0, a1, a2, u, a3, a4, a5, a6, n, H, v, o, a7 int32
	var a8, a9, ba, bb, bc, bd, c, be, at, bf, bg, I, bh, w, bi, bj int32
	var au, d, J, bk, K, av, L, bl, N, aw, bm, ax, bn, bo, ay, bp int32
	var az, O, aA, bq, br, x, y, P, bs, p, bt, bu, bv, bw, bx, e int32
	var by, bz, bA, bB, bC, bD, bE, bF, Q, R, S, T, U, aB, aC, aD int32
	var bG, bH, bI, bJ, bK, bL, bM, aE, bN, bO, V, W, bP, bQ, aF, z int32
	var X, Y, Z, bR, aG, bS, bT, aH, bU, bV, bW, bX, bY, bZ, b0, f int32
	var b1, b2, b3, aI, aJ, b4, aa, b5, g, q, r, b6, s, b7, aK, aL int32
	var b8, b9, ca, A, B, C, cb, cc, cd, ce, cf, aM, aN, cg, aO, aP int32
	var ab, ac, ad, ch, ci, D, cj, ck, cl, ae, E, af, ag, cm, cn, co int32
	var aQ, ah, ai, aj, cp, cq, F, cr, cs, ct, ak, al, am, an, cu, ao int32
	var cv, cw, cx, cy, cz, aR, cA, cB, aS, aT, cC, cD, cE, cF, cG, cH int32
	var cI, aU, cJ, cK, ap, aV, aq, ar, cL, aW, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, aX, cU, cV, cW, cX, cY, cZ, as, c0, c1, c2, h, i, j int32
	var k, l, c3, c4, c5, c6, c7, c8, G, c9, da, db int32
	_ = cc
	t = 0
	aY = m.G1
	if aY == 2 {
		goto e
	}
	n = l0
	H = t
	v = t
	o = t
f:
	a7 = m.G1
	if a7 == 2 {
		goto g
	}
	c = t
h:
	be = m.G1
	at = 0
	if base.B2i32(be == at)|base.B2i32(c == at) != 0 {
		goto i
	}
	I = H
j:
	bh = m.G1
	if bh != 0 {
		goto k
	}
	w = base.B2i32(I == 0)
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	d = w
	J = v
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	x = n
	y = J
	P = o
p:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(c == 1) != 0 {
		goto q
	}
	aa = x
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	g = aa
	q = y
	r = P
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	A = d
	B = q
	C = r
v:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(c == 2) != 0 {
		goto w
	}
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	aP = g
	ab = A
	ac = B
	ad = C
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	D = aP
B:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(c == 3) != 0 {
		goto C
	}
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	ae = D
	E = ab
	af = ac
	ag = ad
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(c == 4) != 0 {
		goto G
	}
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	aQ = ae
	ah = E
	ai = af
	aj = ag
J:
	cp = m.G1
	if cp == 0 {
		goto K
	}
	F = aQ
L:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(c == 5) != 0 {
		goto M
	}
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	ak = F
	al = ah
	am = ai
	an = aj
P:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(c == 6) != 0 {
		goto Q
	}
R:
	cY = m.G1
	if cY == 0 {
		goto S
	}
	as = ak
T:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(c == 7) != 0 {
		goto U
	}
V:
	c2 = m.G1
	if c2 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = a3
	H = a6
	v = a4
	o = a5
	goto f
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = l
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	m.StepsLeft = b
	return 0
g:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	c = bd
	goto h
i:
	m.StepsLeft = b - 1
	bf = Fn6293(m, n)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		h = n
		i = H
		j = v
		k = o
		l = 0
		goto a
	}
	I = bf
	goto j
k:
	w = I
	goto l
m:
	if w != 0 {
		aP = n
		ab = w
		ac = v
		ad = o
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n+20)))
	au = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	d = au
	J = base.B2i32(au == 0)
	goto n
o:
	if J != 0 {
		L = o
		goto b
	}
	if d&3 != 0 {
		L = o
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	av = base.B2i32(K&31 == 11)
	if K&31 == 11 {
		g = n
		q = K
		r = av
		goto t
	}
	L = av
b:
	bl = m.G0
	N = bl - 16
	m.G0 = N
	m.StepsLeft = b - 1
	aw = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aw
	bm = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn10743(m, bm)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto X
	}
	ay = 0
Y:
	m.G0 = N + 16
	bp = m.G0
	az = 16
	O = bp - az
	m.G0 = O
	m.StepsLeft = b - 1
	aA = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aA
	bq = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	br = Fn10718(m, bq)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + az
	x = ay
	y = base.B2i32(br != 0)
	P = L
	goto p
X:
	bn = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	ay = bo
	goto Y
q:
	p = 0
	bt = m.G1
	if bt == 2 {
		goto Z
	}
	Q = d
	R = x
	S = p
	T = p
	U = y
	aB = p
	aC = p
	aD = p
aa:
	bG = m.G1
	if bG == 2 {
		goto ab
	}
	aE = p
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
	z = U
	X = aB
	Y = aC
	Z = aD
ae:
	bR = m.G1
	aG = 0
	if base.B2i32(bR == aG)|base.B2i32(aE == aG) != 0 {
		goto af
	}
	aH = z
ag:
	bU = m.G1
	if bU == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = 1
	b4 = m.G1
	if b4 == aJ {
		h = x
		i = d
		j = y
		k = P
		l = aJ
		goto a
	}
	aa = aI
	goto r
Z:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Q = by
	R = bz
	S = bA
	T = bB
	U = bC
	aB = bF
	aC = bD
	aD = bE
	goto aa
ai:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = X
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 32
	aI = 0
	goto c
ab:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aE = bM
	goto ac
ad:
	bO = m.G0
	V = bO - 16
	m.G0 = V
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = W
	bP = *(*int32)(unsafe.Add(a, uint32(W+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	if U != 0 {
		goto aj
	}
	aF = 0
ak:
	z = aF
	X = bQ
	Y = V
	Z = W
	goto ae
aj:
	aF = 3
	goto ak
af:
	m.StepsLeft = b - 1
	bS = Fn10959(m, Z, Q, R, S, T, z, X)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ai
	}
	aH = bS
	goto ag
ah:
	m.G0 = Y + 16
	aI = aH
	goto c
s:
	m.StepsLeft = b
	return aa
u:
	if q&2048 != 0 {
		ae = g
		E = d
		af = q
		ag = r
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if s == 0 {
		aQ = g
		ah = s
		ai = q
		aj = r
		goto J
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if b7 < 0 {
		ak = g
		al = s
		am = q
		an = r
		goto P
	}
	aK = 20
	aL = g + aK
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(s+aK)))
	A = ca
	B = aL
	C = b9
	goto v
w:
	m.StepsLeft = b - 1
	cc = Fn6363(m, C)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = g
		i = A
		j = B
		k = C
		l = 2
		goto a
	}
	goto x
y:
	cf = *(*int32)(unsafe.Add(a, _consts[73]))
	if g != cf {
		goto al
	}
am:
	m.StepsLeft = b
	return 1
al:
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	aN = aM + 12
	cg = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cg - A
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = aO
	goto am
A:
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	D = ci
	goto B
C:
	m.StepsLeft = b - 1
	Fn4979(m, D, 16893590, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		h = D
		i = ab
		j = ac
		k = ad
		l = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn5120(m, E)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = ae
		i = E
		j = af
		k = ag
		l = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cq = *(*int32)(unsafe.Add(a, _consts[71]))
	F = cq
	goto L
M:
	m.StepsLeft = b - 1
	Fn4979(m, F, 16849409, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = F
		i = ah
		j = ai
		k = aj
		l = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ao = 0
	cv = m.G1
	if cv == 2 {
		goto an
	}
	aS = ao
	aT = ao
ao:
	cC = m.G1
	if cC == 2 {
		goto ap
	}
	aU = ao
aq:
	cJ = m.G1
	if cJ == 0 {
		goto ar
	}
	aq = aS
	ar = aT
as:
	cL = m.G1
	aW = 0
	if base.B2i32(cL == aW)|base.B2i32(aU == aW) != 0 {
		goto at
	}
au:
	cN = m.G1
	if cN == 0 {
		goto av
	}
d:
	cX = m.G1
	if cX == 1 {
		h = ak
		i = al
		j = am
		k = an
		l = 6
		goto a
	}
	goto R
an:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aR)))
	cB = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = cB
	aT = cA
	goto ao
aw:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ar
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aq
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	goto d
ap:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aU = cI
	goto aq
ar:
	cK = m.G0
	ap = cK - 16
	m.G0 = ap
	m.StepsLeft = b - 1
	aV = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aV
	aq = aV
	ar = ap
	goto as
at:
	m.StepsLeft = b - 1
	Fn10083(m, aq)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aw
	}
	goto au
av:
	m.G0 = ar + 16
	goto d
S:
	cZ = *(*int32)(unsafe.Add(a, _consts[71]))
	as = cZ
	goto T
U:
	m.StepsLeft = b - 1
	Fn4979(m, as, 19361040, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		h = as
		i = al
		j = am
		k = an
		l = 7
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aw, ax, ay, az, aA, u, aB, aC, aD, aE, aF, o, p, l, F int32
	var x, aG, aH, aI, aJ, aK, aL, aM, d, aN, ae, aO, aP, G, aQ, y int32
	var aR, af, aS, aT, c, f, aU, aV, ag, aW, ah, aX, aY, ai, z, e int32
	var aZ, aj, H, ak, n, a0, al, a1, am, v, a2, q, a3, I, J, A int32
	var K, a4, a5, r, s, t, a6, an, L, N, O, a7, a8, B, a9, ba int32
	var bb, P, C, Q, R, bc, bd, be, ao, S, T, U, bf, bg, D, bh int32
	var bi, bj, V, W, X, Y, bk, Z, bl, bm, bn, bo, bp, ap, bq, br int32
	var aq, ar, bs, bt, bu, bv, bw, bx, by, as, bz, bA, aa, at, ab, ac int32
	var bB, au, bC, bD, bE, bF, bG, bH, bI, bJ, av, bK, bL, bM, bN, bO int32
	var bP, ad, bQ, bR, bS, g, h, i, j, k, bT, bU, bV, bW, bX, bY int32
	var w, bZ, b0, b1 int32
	var b2, b3 int64
	E = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	o = l0
	p = l1
	l = l2
	F = E
	x = E
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	d = E
g:
	aN = m.G1
	ae = 0
	if base.B2i32(aN == ae)|base.B2i32(d == ae) != 0 {
		goto h
	}
	G = F
i:
	aQ = m.G1
	if aQ != 0 {
		goto j
	}
	y = base.B2i32(G == 0)
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	c = y
	f = x
m:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
	ah = o
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	z = ah
	e = p
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	J = z
	A = e
	K = c
s:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
u:
	r = J
	s = A
	t = K
b:
	a6 = m.G1
	if a6 == 0 {
		goto v
	}
	an = r
	L = s
	N = t
	O = f
w:
	a7 = m.G1
	if a7 == 0 {
		goto x
	}
	B = an
y:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	P = B
	C = L
	Q = N
	R = O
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
	ao = P
	S = C
	T = Q
	U = R
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	D = ao
I:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	V = D
	W = S
	X = T
	Y = U
M:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
O:
	bO = m.G1
	if bO == 0 {
		goto P
	}
	ad = V
Q:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
S:
	bS = m.G1
	if bS == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	o = aB
	p = aF
	l = aC
	F = aD
	x = aE
	goto e
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = k
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	m.StepsLeft = b
	return 0
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	d = aM
	goto g
h:
	m.StepsLeft = b - 1
	aO = Fn6293(m, l)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		g = o
		h = p
		i = F
		j = x
		k = 0
		goto a
	}
	G = aO
	goto i
j:
	y = G
	goto k
l:
	if y != 0 {
		an = o
		L = p
		N = y
		O = x
		goto w
	}
	af = l + 20
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	c = af
	f = aT
	goto m
n:
	m.StepsLeft = b - 1
	aV = Fn6299(m, o, p, f)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aW = m.G1
	if aW == ag {
		g = o
		h = p
		i = c
		j = f
		k = ag
		goto a
	}
	ah = aV
	goto o
p:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	z = base.B2i32(ai == 0)
	e = ai
	goto q
r:
	if z != 0 {
		r = z
		s = e
		t = c
		goto b
	}
	aj = e & 3
	if aj != 0 {
		r = aj
		s = e
		t = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H&31 != 11 {
		r = H
		s = e
		t = c
		goto b
	}
	ak = H & 2048
	if ak != 0 {
		P = ak
		C = e
		Q = c
		R = f
		goto C
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a0 = base.B2i32(n == 0)
	if n == 0 {
		ao = a0
		S = n
		T = c
		U = f
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a1 = base.B2i32(al < 0)
	if al < 0 {
		V = a1
		W = n
		X = c
		Y = f
		goto M
	}
	am = l + 20
	v = *(*int32)(unsafe.Add(a, uint32(am)))
	b2 = *(*int64)(unsafe.Add(a, uint32(n+76)))
	*(*int64)(unsafe.Add(a, uint32(v+32))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(n+68)))
	*(*int64)(unsafe.Add(a, uint32(v+24))) = b3
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	q = *(*int32)(unsafe.Add(a, uint32(a2+36)))
	a3 = base.B2i32(q == 0)
	if q == 0 {
		r = a3
		s = q
		t = v
		goto b
	}
	I = q & 3
	if I != 0 {
		r = I
		s = q
		t = v
		goto b
	}
	J = I
	A = q
	K = v
	goto s
t:
	m.StepsLeft = b - 1
	Fn5546(m, l, A)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		g = J
		h = A
		i = K
		j = f
		k = 2
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return l
x:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	B = a8
	goto y
z:
	m.StepsLeft = b - 1
	Fn4979(m, B, 16862876, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		g = B
		h = L
		i = N
		j = O
		k = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn5120(m, C)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = P
		h = C
		i = Q
		j = R
		k = 4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bg = *(*int32)(unsafe.Add(a, _consts[71]))
	D = bg
	goto I
J:
	m.StepsLeft = b - 1
	Fn4979(m, D, 16849409, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = D
		h = S
		i = T
		j = U
		k = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Z = 0
	bl = m.G1
	if bl == 2 {
		goto U
	}
	aq = Z
	ar = Z
V:
	bs = m.G1
	if bs == 2 {
		goto W
	}
	as = Z
X:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	ab = aq
	ac = ar
Z:
	bB = m.G1
	au = 0
	if base.B2i32(bB == au)|base.B2i32(as == au) != 0 {
		goto aa
	}
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
c:
	bN = m.G1
	if bN == 1 {
		g = V
		h = W
		i = X
		j = Y
		k = 6
		goto a
	}
	goto O
U:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	br = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = br
	ar = bq
	goto V
ad:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ac
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ab
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	goto c
W:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	as = by
	goto X
Y:
	bA = m.G0
	aa = bA - 16
	m.G0 = aa
	m.StepsLeft = b - 1
	at = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = at
	ab = at
	ac = aa
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn10083(m, ab)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto ad
	}
	goto ab
ac:
	m.G0 = ac + 16
	goto c
P:
	bP = *(*int32)(unsafe.Add(a, _consts[71]))
	ad = bP
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, ad, 19361040, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = ad
		h = W
		i = X
		j = Y
		k = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, D, d int32
	var E, N, O, P, g, aL, aM, aN, aO, aP, aQ, aR, h, aS, ag, Q int32
	var aT, aU, aV, aW, aX, x, aY, aZ, a0, a1, a2, R, S, F, ah, ai int32
	var a3, a4, a5, a6, a7, a8, a9, aj, ba, bb, T, ak, bc, bd, be, U int32
	var V, bf, al, bg, bh, am, bi, bj, bk, bl, bm, bn, bo, y, bp, bq int32
	var br, an, bs, c, bt, W, bu, bv, G, X, ao, bw, Y, bx, ap, Z int32
	var aa, aq, i, H, e, k, by, ar, bz, as, bA, bB, l, bC, bD, at int32
	var au, ab, n, o, bE, I, ac, ad, bF, bG, bH, ae, bI, bJ, J, bK int32
	var bL, K, L, bM, bN, bO, z, A, B, C, bP, bQ, bR, av, aw, ax int32
	var ay, bS, bT, af, bU, bV, bW, p, q, r, s, t, u, v, bX, bY int32
	var bZ, b0, b1, b2, j, b3, b4, b5 int32
	w = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	D = l0
	d = l1
	E = l2
	N = w
	O = w
	P = w
	g = w
f:
	aL = m.G1
	if aL == 2 {
		goto g
	}
	h = w
h:
	aS = m.G1
	ag = 0
	if base.B2i32(aS == ag)|base.B2i32(h == ag) != 0 {
		goto i
	}
	c = D
j:
	bt = m.G1
	if bt == 0 {
		goto k
	}
	i = E
	H = N
	e = O
	k = P
l:
	by = m.G1
	if H != 0 {
		goto m
	}
	ar = 1
n:
	if ar != 0 {
		goto o
	}
p:
	bB = m.G1
	if bB != 0 {
		goto q
	}
	l = base.B2i32(c == 0)
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	ab = l
	n = k
	o = g
t:
	bE = m.G1
	if bE == 0 {
		goto u
	}
	ad = ab
v:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	ae = ad
z:
	bI = m.G1
	if bI == 0 {
		goto A
	}
	K = ae
	L = e
B:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	bO = m.G1
	if bO == 0 {
		goto E
	}
	z = K
	A = L
	B = n
	C = o
b:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	av = z
	aw = A
	ax = B
	ay = C
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	af = c
K:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
M:
	bW = m.G1
	if bW == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 28
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = aE
	d = aK
	E = aF
	N = aG
	O = aH
	P = aI
	g = aJ
	goto f
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = v
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 28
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
	h = aR
	goto h
i:
	Q = 0
	aT = m.G1
	if aT == 2 {
		goto O
	}
	R = D
	S = 20
	F = 19361264
	ah = Q
	ai = Q
P:
	a3 = m.G1
	if a3 == 2 {
		goto Q
	}
	aj = Q
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	U = ah
	V = ai
T:
	bf = m.G1
	al = 0
	if base.B2i32(bf == al)|base.B2i32(aj == al) != 0 {
		goto U
	}
	am = F
V:
	bi = m.G1
	if bi == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bs = m.G1
	if bs == 1 {
		p = D
		q = E
		r = N
		s = O
		t = P
		u = g
		v = 0
		goto a
	}
	c = an
	goto j
O:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	R = aY
	S = aZ
	F = a0
	ah = a2
	ai = a1
	goto P
X:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = U
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
	an = 0
	goto c
Q:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	aj = a9
	goto R
S:
	bb = m.G0
	T = bb - 16
	m.G0 = T
	m.StepsLeft = b - 1
	ak = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ak
	bc = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+328)))
	U = be
	V = T
	goto T
U:
	m.StepsLeft = b - 1
	bg = Fn5553(m, U, R, S, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto X
	}
	am = bg
	goto V
W:
	m.G0 = V + 16
	an = am
	goto c
k:
	W = c + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bu&1 == 0 {
		goto Y
	}
	G = W
Z:
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	X = 0
	*(*int32)(unsafe.Add(a, uint32(G+16))) = X
	*(*int64)(unsafe.Add(a, uint32(G+8))) = 8589934592
	ao = 129
	bw = base.B2i32(d == X)
	if d == X {
		Z = ao
		aa = bw
		goto d
	}
	Y = d & 3
	if Y != 0 {
		Z = ao
		aa = Y
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&2048 != 0 {
		goto aa
	}
	ap = 1
ab:
	Z = ap
	aa = Y
d:
	aq = E | Z
	i = aq
	H = aq & 128
	e = W
	k = aa
	goto l
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	G = bv
	goto Z
aa:
	ap = 129
	goto ab
m:
	ar = by
	goto n
o:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto ac
	}
ad:
	goto p
ac:
	m.StepsLeft = b - 1
	Fn9456(m, d)
	a = m.M
	b = m.StepsLeft
	as = 1
	bA = m.G1
	if bA == as {
		p = c
		q = i
		r = H
		s = e
		t = k
		u = g
		v = as
		goto a
	}
	goto ad
q:
	l = H
	goto r
s:
	if l != 0 {
		z = l
		A = e
		B = k
		C = g
		goto b
	}
	if c&3 != 0 {
		z = l
		A = e
		B = k
		C = g
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&31 != 12 {
		z = l
		A = e
		B = k
		C = g
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = at & -2
	ab = au
	n = au
	o = at
	goto t
u:
	I = ab
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 19361264 {
		ae = I
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if ac != 0 {
		I = ac
		goto ae
	}
	ad = ac
	goto v
w:
	m.StepsLeft = b - 1
	Fn5019(m, n, 19361264)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		p = c
		q = i
		r = ad
		s = e
		t = n
		u = o
		v = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if o&1 == 0 {
		goto af
	}
	J = e
ag:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(J+9))))
	if bK&2 != 0 {
		av = ae
		aw = J
		ax = n
		ay = o
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	K = bL
	L = J
	goto B
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	J = bJ
	goto ag
C:
	m.StepsLeft = b - 1
	Fn6528(m, c, L, 0, K, i, d)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		p = c
		q = i
		r = K
		s = L
		t = n
		u = o
		v = 3
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return c
F:
	m.StepsLeft = b - 1
	Fn5020(m, c, 16830111)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		p = c
		q = i
		r = z
		s = A
		t = B
		u = C
		v = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bT = *(*int32)(unsafe.Add(a, _consts[74]))
	af = bT
	goto K
L:
	m.StepsLeft = b - 1
	Fn4979(m, af, 16986462, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		p = af
		q = i
		r = av
		s = aw
		t = ax
		u = ay
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6683(m *base.Module, l0 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, J, K, L, N, O, r, P, Q, j, s, R, S, T, U, V int32
	var W, X, t, Y, Z, k, b, u, v, g, aa, ab, w, x, l, ac int32
	var y, z, ad, ae, af, ag, ah, ai, A, B, aj, ak, al, am, e, n int32
	var an, C, o, p, D, h, q, E, F, ao, G, ap, aq, H, ar, as int32
	var at, au, av, aw, ax, I, ay, az, aA int32
	var c, d int64
	i = 0
	J = m.G1
	if J == 2 {
		goto e
	}
	j = l0
	s = i
f:
	R = m.G1
	if R == 2 {
		goto g
	}
	t = i
h:
	Y = m.G1
	Z = m.G1
	if Z != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+4)))
	c = *(*int64)(unsafe.Add(a, uint32(k+16)))
	b = base.I32_wrap_i64(c)
	u = k + 17
	d = c & 1
	if d == 0 {
		goto j
	}
	v = u
k:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if g&126 != 0 {
		goto l
	}
	if d == 0 {
		goto m
	}
	o = int32(uint32(b) >> 24)
c:
	p = o
	D = base.I32_wrap_i64(int64(uint64(c)>>40)) & 255
n:
	h = k
	q = p
	E = base.B2i32(D == p)
o:
	if E != 0 {
		goto p
	}
	F = 1
q:
	if F != 0 {
		goto r
	}
s:
	m.StepsLeft = f
	return
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = P
	s = Q
	goto f
t:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 8
	m.StepsLeft = f
	return
g:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	t = X
	goto h
i:
	h = j
	q = s
	E = i
	goto o
u:
	if c&16384 == 0 {
		goto v
	}
	C = base.I32_wrap_i64(int64(uint64(c)>>40)) & 255
w:
	o = C
	goto c
b:
	an = *(*int32)(unsafe.Add(a, uint32(b+4)))
	p = n
	D = an
	goto n
a:
	if base.I32_wrap_i64(d) != 0 {
		o = e
		goto c
	}
	n = e
	goto b
x:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	e = base.I32_wrap_i64(int64(uint64(c)>>56)) + int32(uint32(b)>>24) + int32(uint32(am)>>2)&1 + base.I32_wrap_i64(int64(uint64(c)>>32))&255
	goto a
j:
	v = b
	goto k
l:
	if g&64 != 0 {
		goto y
	}
	if g&32 != 0 {
		goto z
	}
	if g&16 != 0 {
		goto A
	}
	if g&8 != 0 {
		goto B
	}
	if g&4 != 0 {
		goto C
	}
	if d == 0 {
		goto D
	}
	e = base.I32_wrap_i64(int64(uint64(c)>>56)) + int32(uint32(b)>>24)
	goto a
y:
	if base.I32_wrap_i64(d) != 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+20)))
	n = aa + 1
	goto b
z:
	if d == 0 {
		goto E
	}
	w = base.I32_wrap_i64(int64(uint64(c) >> 8))
	x = base.I32_wrap_i64(int64(uint64(c)>>56)) + int32(uint32(b)>>24) + base.I32_wrap_i64(int64(uint64(c)>>32))&255 + int32(uint32(w)>>2)&1
	if w&16 == 0 {
		l = x
		goto d
	}
	l = base.I32_wrap_i64(int64(uint64(c)>>48))&255 + x + 1
d:
	e = l + 1
	goto a
E:
	ab = *(*int32)(unsafe.Add(a, uint32(b+36)))
	l = ab
	goto d
A:
	if d == 0 {
		goto F
	}
	y = 255
	z = base.I32_wrap_i64(int64(uint64(c)>>56)) + int32(uint32(b)>>24) + base.I32_wrap_i64(int64(uint64(c)>>32))&y + int32(uint32(b)>>10)&1 + base.I32_wrap_i64(int64(uint64(c)>>48))&y
G:
	e = z + 1
	goto a
F:
	ac = *(*int32)(unsafe.Add(a, uint32(b+32)))
	z = ac
	goto G
B:
	if base.I32_wrap_i64(d) != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+12)))
	af = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	e = ad + (ae + af + int32(uint32(ag)>>2)&1)
	goto a
C:
	if d == 0 {
		goto H
	}
	A = int32(uint32(b) >> 24)
	B = base.I32_wrap_i64(int64(uint64(c) >> 56))
I:
	e = B + A + 1
	goto a
H:
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(b+12)))
	A = ah
	B = ai
	goto I
D:
	aj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	e = aj + ak
	goto a
m:
	al = *(*int32)(unsafe.Add(a, uint32(b+8)))
	n = al
	goto b
v:
	C = 1
	goto w
p:
	F = Y
	goto q
r:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(t == G) != 0 {
		goto J
	}
	H = h
K:
	ar = m.G1
	if ar == 0 {
		goto L
	}
M:
	goto s
J:
	m.StepsLeft = f - 1
	ap = Fn7015(m, h)
	a = m.M
	f = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto t
	}
	H = ap
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(H+4))) = q
	goto M
}
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aj, ak, al, am, an, e, ao, ap, aq, ar, as, at, au, av, c int32
	var h, d, Q, R, S, T, U, aw, ax, ay, az, aA, aB, aC, i, aD int32
	var aE, V, aF, W, H, I, X, aG, aH, Y, A, k, t, u, v, aI int32
	var Z, aJ, aK, B, aL, aM, aa, aN, C, aO, ab, aP, aQ, f, aR, aS int32
	var ac, ad, aT, D, E, w, aU, ae, aV, aW, x, aX, J, K, aY, aZ int32
	var y, F, G, L, a0, af, a1, a2, z, a3, N, O, ag, a4, a5, a6 int32
	var a7, ah, a8, P, a9, ba, ai, bb, bc, bd, l, n, o, p, q, r int32
	var s, be, bf, bg, bh, bi, bj, g, bk, bl, bm int32
	j = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	c = l0
	h = l1
	d = l2
	Q = j
	R = j
	S = j
	T = j
	U = j
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	i = j
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	A = Q
	k = R
	t = S
	u = T
	v = U
j:
	aI = m.G1
	Z = 0
	if base.B2i32(aI == Z)|base.B2i32(i == Z) != 0 {
		goto k
	}
	B = A
l:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
	C = B
n:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 2) != 0 {
		goto o
	}
	f = C
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	D = k
	E = t
	w = v
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 3) != 0 {
		goto s
	}
	x = D
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	y = h
	F = d
	G = x
	L = E
v:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 4) != 0 {
		goto w
	}
	z = F
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	O = y
	ag = G
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 5) != 0 {
		goto C
	}
b:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 32
	an = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+20))
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	au = *(*int32)(unsafe.Add(a, uint32(e)+28))
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ao
	h = av
	d = ap
	Q = aq
	R = ar
	S = as
	T = at
	U = au
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = s
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 32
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
	i = aC
	goto h
i:
	aE = m.G0
	V = aE - 16
	m.G0 = V
	if d != 0 {
		goto F
	}
	W = -1
G:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(I+86))))
	aG = base.B2i32(X&32 == H)
	if X&32 == H {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I+104)))
	Y = aH
I:
	A = Y
	k = W
	t = aG
	u = V
	v = I
	goto j
F:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aF >> 15
	goto G
H:
	Y = H
	goto I
k:
	m.StepsLeft = b - 1
	aJ = Fn6753(m, A)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		l = h
		n = d
		o = A
		p = k
		q = t
		r = v
		s = 0
		goto a
	}
	B = aJ
	goto l
m:
	m.StepsLeft = b - 1
	aM = Fn9411(m, B)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aN = m.G1
	if aN == aa {
		l = h
		n = d
		o = B
		p = k
		q = t
		r = v
		s = aa
		goto a
	}
	C = aM
	goto n
o:
	ab = 2
	m.StepsLeft = b - 1
	aP = Fn6858(m, c, d, C, c, ab, k)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		l = h
		n = d
		o = C
		p = k
		q = t
		r = v
		s = ab
		goto a
	}
	f = aP
	goto p
q:
	if d != 0 {
		goto J
	}
	ac = -1
K:
	ad = d + 20
	aT = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 3
	D = ac
	E = aT
	w = ad
	goto r
J:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = aS >> 15
	goto K
s:
	ae = 1
	m.StepsLeft = b - 1
	aV = Fn6675(m, c, D, E, 16, ae, u)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == ae {
		l = h
		n = d
		o = f
		p = D
		q = E
		r = w
		s = 3
		goto a
	}
	x = aV
	goto t
u:
	J = h + 12
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = K
	*(*int32)(unsafe.Add(a, uint32(J))) = x
	*(*int32)(unsafe.Add(a, uint32(K+4))) = x
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	y = J
	F = aZ >> 15
	G = aY
	L = K
	goto v
w:
	af = 1
	m.StepsLeft = b - 1
	a1 = Fn6739(m, c, F, G, 167, af, f, 9, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == af {
		l = y
		n = F
		o = f
		p = G
		q = L
		r = w
		s = 4
		goto a
	}
	z = a1
	goto x
y:
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = N
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(N+4))) = z
	O = base.B2i32(f == 0)
	ag = N
	goto z
A:
	if O != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn5546(m, c, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = O
		n = z
		o = f
		p = ag
		q = L
		r = w
		s = 5
		goto a
	}
	goto b
D:
	ah = c + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(ah)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(P+84))))
	switch a9 & 31 {
	case 0, 3:
		goto L
	default:
	}
c:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd & -33554433
M:
	m.G0 = u + 16
	goto E
L:
	ba = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if ba != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(P+80)))
	if ai != 0 {
		goto N
	}
d:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bc | 33554432
	goto M
N:
	bb = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if bb != 2 {
		goto c
	}
	goto d
	goto d
}
func Fn6889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, g, l, f, t, n, h, K, L, u, N, as, at, au, av, aw int32
	var ax, ay, o, az, aA, O, v, k, aB, aC, aD, w, x, p, aE, P int32
	var aF, aG, b, aH, aI, Q, R, S, aJ, T, aK, U, aL, q, y, r int32
	var aM, z, aN, aO, i, aP, V, A, W, B, X, aQ, Y, aR, C, D int32
	var Z, s, aS, aa, aT, aU, ab, aV, E, F, G, H, I, J, aW, aX int32
	var aY, aZ, a0, a1, e, a2, a3, a4 int32
	var ac int64
	j = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	g = l0
	l = l1
	f = l2
	t = l3
	n = l4
	h = l5
	K = j
	L = j
	u = j
	N = j
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	o = j
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	v = L
	k = N
h:
	aB = m.G1
	if aB == 0 {
		goto i
	}
	x = K
	p = v
j:
	aE = m.G1
	P = 0
	if base.B2i32(aE == P)|base.B2i32(o == P) != 0 {
		goto k
	}
	b = x
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	q = h
	y = p
	r = u
n:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
	i = q
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	C = f
	D = i
	Z = y
	s = r
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 2) != 0 {
		goto s
	}
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
b:
	aV = m.G1
	if aV == 0 {
		goto v
	}
w:
	m.StepsLeft = c
	return
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 40
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ai
	l = ar
	f = aj
	t = ak
	n = al
	h = am
	K = an
	L = ao
	u = ap
	N = aq
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = J
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = k
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 40
	m.StepsLeft = c
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	o = ay
	goto f
g:
	aA = m.G0
	O = aA - 16
	m.G0 = O
	v = base.B2i32(f == 0)
	k = O
	goto h
i:
	if v != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if aC&16 != 0 {
		goto x
	}
	w = 0
y:
	x = w
	p = w + 44
	goto j
x:
	aD = *(*int32)(unsafe.Add(a, uint32(g+8)))
	w = aD
	goto y
k:
	m.StepsLeft = c - 1
	aF = Fn6676(m, p, 36)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		E = f
		F = h
		G = x
		H = p
		I = u
		J = 0
		goto a
	}
	b = aF
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	Q = aI + 68
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	ac = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b+24))) = ac
	*(*int64)(unsafe.Add(a, uint32(b+16))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+12))) = R
	S = b + 32
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = aJ & 192
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	if h != 0 {
		goto z
	}
	U = -1
A:
	aL = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	q = aL
	y = T
	r = U
	goto n
z:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	U = aK >> 15
	goto A
o:
	z = 1
	m.StepsLeft = c - 1
	aN = Fn6675(m, g, r, q, 23, z, k)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == z {
		E = f
		F = q
		G = b
		H = y
		I = r
		J = z
		goto a
	}
	i = aN
	goto p
q:
	V = 8
	A = l + 12
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(i+V))) = W
	B = 4
	*(*int32)(unsafe.Add(a, uint32(W+B))) = i
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(f+V))) = i
	X = b + 28
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	*(*int32)(unsafe.Add(a, uint32(i+B))) = f
	aR = *(*int32)(unsafe.Add(a, uint32(n+20)))
	C = aR
	D = n + B
	Z = Y
	s = A
	goto r
s:
	aa = 1
	m.StepsLeft = c - 1
	Fn6873(m, g, l, D, C, aa, 16873712, t)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == aa {
		E = C
		F = D
		G = b
		H = Z
		I = s
		J = 2
		goto a
	}
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = b
	goto b
v:
	m.G0 = k + 16
	goto w
}
func Fn7236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bd, be, bf, bg, bh, h, bi, bj, bk, bl, bm, bn, d, F, p int32
	var aA, aB, aC, bo, bp, bq, br, bs, bt, bu, i, bv, bw, aD, bx, by int32
	var G, e, j, bz, bA, Y, Z, bB, aE, aF, bC, bD, bE, bF, bG, bH int32
	var bI, aG, bJ, bK, bL, bM, bN, bO, bP, aH, bQ, bR, q, bS, aI, bT int32
	var aJ, bU, bV, aa, bW, aK, bX, bY, bZ, b0, b1, b2, aL, b3, b4, b5 int32
	var b6, b7, aM, b8, H, b9, aN, aO, aP, r, k, ca, s, aQ, l, aR int32
	var I, J, cb, K, cc, cd, ce, cf, cg, t, ch, ci, cj, ck, cl, u int32
	var n, aS, aT, ab, cm, cn, co, cp, cq, cr, cs, L, ct, cu, aU, cv int32
	var cw, ac, f, cx, N, cy, aV, cz, cA, O, cB, cC, P, cD, cE, aW int32
	var cF, ad, cG, cH, cI, ae, af, ag, cJ, aX, cK, cL, cM, ah, ai, aj int32
	var ak, al, cN, cO, cP, cQ, cR, cS, v, cT, cU, cV, aY, cW, cX, c int32
	var g, Q, am, cY, R, cZ, an, w, c0, ao, aZ, c1, c2, ap, a0, c3 int32
	var c4, aq, a1, c5, c6, a2, S, c7, ar, a3, as, at, a4, c8, a5, a6 int32
	var c9, T, U, x, da, db, dc, dd, de, V, W, df, dg, au, av, aw int32
	var ax, dh, a7, a8, a9, ba, di, dj, y, dk, dl, dm, bb, bc, dn, X int32
	var ay, az, do, dp, dq, z, A, B, C, D, dr, ds, dt, du, dv, dw int32
	var o, dx, dy, dz int32
	_ = cK
	E = 0
	bd = m.G1
	if bd == 2 {
		goto n
	}
	d = l0
	F = l1
	p = l2
	aA = E
	aB = E
	aC = E
o:
	bo = m.G1
	if bo == 2 {
		goto p
	}
	i = E
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	G = aA
	e = aB
	j = aC
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	Z = G
u:
	bB = m.G1
	aE = 0
	if base.B2i32(bB == aE)|base.B2i32(i == aE) != 0 {
		goto v
	}
	H = Z
w:
	b9 = m.G1
	if b9 != 0 {
		goto x
	}
	aN = base.B2i32(d != H)
	if d != H {
		c = d
		g = F
		Q = p
		am = aN
		goto y
	}
	aO = aN
	aP = 16863147
z:
	r = aO
	k = aP
e:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	I = d
	J = p
B:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
D:
	cX = m.G1
	if cX == 0 {
		au = I
		av = k
		aw = J
		ax = r
		goto f
	}
	c = I
	g = k
	Q = J
	am = r
y:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	T = c
	U = Q
	x = am
F:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
H:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	V = T
	W = U
J:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	au = V
	av = g
	aw = W
	ax = x
f:
	dh = m.G1
	if dh == 0 {
		goto M
	}
	a7 = au
	a8 = av
	a9 = aw
	ba = ax
N:
	di = m.G1
	if di == 0 {
		goto O
	}
	ay = a7
	az = a8
P:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
R:
	dq = m.G1
	if dq == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 24
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bi
	F = bn
	p = bj
	aA = bk
	aB = bl
	aC = bm
	goto o
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = D
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = j
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
	m.StepsLeft = b
	return 0
p:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	i = bu
	goto q
r:
	bw = m.G0
	aD = bw - 32
	m.G0 = aD
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	by = *(*int32)(unsafe.Add(a, _consts[75]))
	G = base.B2i32(by != d)
	e = aD
	j = bx
	goto s
t:
	if G == 0 {
		r = G
		k = 16936476
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, _consts[76]))
	Y = base.B2i32(bA != d)
	if Y == 0 {
		r = Y
		k = 16928252
		goto e
	}
	Z = Y
	goto u
v:
	aF = 0
	bC = m.G1
	if bC == 2 {
		goto T
	}
	aG = aF
U:
	bJ = m.G1
	if bJ == 2 {
		goto V
	}
	aH = aF
W:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
	q = aG
Y:
	bS = m.G1
	if q != 0 {
		goto Z
	}
	aI = 1
aa:
	if aI != 0 {
		goto ab
	}
	aK = q
ac:
	bX = m.G1
	if bX == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b8 = m.G1
	if b8 == 1 {
		z = d
		A = F
		B = p
		C = Z
		D = 0
		goto a
	}
	H = aM
	goto w
T:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aG = bI
	goto U
ae:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + aL
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = q
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + aL
	aM = 0
	goto g
V:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aH = bP
	goto W
X:
	bR = *(*int32)(unsafe.Add(a, _consts[77]))
	q = bR
	goto Y
Z:
	aI = bS
	goto aa
ab:
	bT = m.G1
	aJ = 0
	if base.B2i32(bT == aJ)|base.B2i32(aH == aJ) != 0 {
		goto af
	}
	aa = q
ag:
	bW = m.G1
	if bW == 0 {
		goto ah
	}
ai:
	aK = aa
	goto ac
af:
	m.StepsLeft = b - 1
	bU = Fn9884(m, 16863147, 8)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ae
	}
	aa = bU
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[77])) = aa
	goto ai
ad:
	aM = aK
	goto g
x:
	aO = H
	aP = F
	goto z
A:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto h
	}
	if s&3 != 0 {
		goto h
	}
	l = s + 4
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	I = aR
	J = l
	goto B
h:
	switch s {
	case 0:
		l = 20116836
		goto b
	default:
	case 2:
		goto aj
	case 6:
		goto ak
	}
	if s&1 != 0 {
		goto al
	}
	aQ = 20118364
am:
	l = aQ
	goto b
ak:
	l = 20116832
	goto b
aj:
	l = 20116828
	goto b
al:
	aQ = 20116764
	goto am
C:
	K = 0
	cc = m.G1
	if cc == 2 {
		goto an
	}
	u = 16901402
	n = e
	aS = K
	aT = K
	ab = K
ao:
	cm = m.G1
	if cm == 2 {
		goto ap
	}
	L = K
aq:
	ct = m.G1
	if ct == 0 {
		goto ar
	}
	ac = aS
	f = aT
as:
	cx = m.G1
	if cx == 0 {
		goto at
	}
	N = ac
au:
	cy = m.G1
	aV = 0
	if base.B2i32(cy == aV)|base.B2i32(L == aV) != 0 {
		goto av
	}
	O = N
aw:
	cB = m.G1
	if cB == 0 {
		goto ax
	}
	P = ab
ay:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(L == 1) != 0 {
		goto az
	}
	ad = n
aA:
	cG = m.G1
	if cG == 0 {
		goto aB
	}
	ae = u
	af = ad
	ag = O
aC:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(L == 2) != 0 {
		goto aD
	}
i:
	cM = m.G1
	if cM == 0 {
		goto aE
	}
j:
	aY = 1
	cW = m.G1
	if cW == aY {
		z = I
		A = k
		B = J
		C = r
		D = aY
		goto a
	}
	goto D
an:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = ch
	n = cl
	aS = ci
	aT = cj
	ab = ck
	goto ao
c:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = al
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ak
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	goto j
ap:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	L = cs
	goto aq
ar:
	cu = m.G0
	aU = cu - 16
	m.G0 = aU
	m.StepsLeft = b - 1
	cv = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ac = base.B2i32(cw == 2)
	f = aU
	goto as
at:
	if ac != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	N = f + 8
	goto au
av:
	m.StepsLeft = b - 1
	cz = Fn11036(m, N)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		ah = u
		ai = n
		aj = N
		ak = ab
		al = 0
		goto c
	}
	O = cz
	goto aw
ax:
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = cC
	goto ay
az:
	m.StepsLeft = b - 1
	cE = Fn4987(m, 0, O, P, u, n)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cF = m.G1
	if cF == aW {
		ah = u
		ai = n
		aj = O
		ak = P
		al = aW
		goto c
	}
	ad = cE
	goto aA
aB:
	cH = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	cI = *(*int32)(unsafe.Add(a, _consts[79]))
	ae = cH
	af = cI
	ag = f + 12
	goto aC
aD:
	aX = 1
	m.StepsLeft = b - 1
	cK = Fn10891(m, ae, af, aX, ag)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == aX {
		ah = ae
		ai = af
		aj = ag
		ak = P
		al = 2
		goto c
	}
	goto i
aE:
	m.G0 = f + 16
	goto j
E:
	R = 0
	cZ = m.G0
	an = cZ - 16
	if 174 < uint32(c) {
		goto aF
	}
	w = c
aG:
	if w == 0 {
		ar = R
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(c0) <= uint32(w) {
		ar = R
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	aZ = ao + 20
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if c1&1 == 0 {
		goto aH
	}
	ap = aZ
aI:
	a0 = int32(uint32(w) >> 9)
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(c3) <= uint32(a0) {
		S = R
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(c4+a0<<2)))
	if aq == 0 {
		S = R
		goto l
	}
	a1 = aq + 20
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if c5&1 == 0 {
		goto aJ
	}
	a2 = a1
aK:
	S = a2 + w&511<<3 + 8
l:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = an + 12
	if S == 0 {
		goto aL
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	ar = c7
k:
	a3 = ar
aM:
	if a3 == 0 {
		au = c
		av = g
		aw = Q
		ax = am
		goto f
	}
	as = Q + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		a7 = c
		a8 = g
		a9 = as
		ba = at
		goto N
	}
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at - a4
	if c&a4 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	c8 = Fn9892(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = c8
aO:
	a6 = j + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	T = a5
	U = a6
	x = c9
	goto F
aF:
	w = int32(uint32(c) >> 4)
	goto aG
aH:
	c2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ap = c2
	goto aI
aJ:
	c6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = c6
	goto aK
aL:
	a3 = 0
	goto aM
aN:
	a5 = c<<8 | 14
	goto aO
G:
	m.StepsLeft = b - 1
	Fn7213(m, T, x)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		z = T
		A = g
		B = U
		C = x
		D = 2
		goto a
	}
	goto H
I:
	dd = *(*int32)(unsafe.Add(a, uint32(U)))
	de = *(*int32)(unsafe.Add(a, uint32(j+8)))
	V = dd
	W = de
	goto J
K:
	m.StepsLeft = b - 1
	Fn7200(m, g, V, W)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		z = V
		A = g
		B = W
		C = x
		D = 3
		goto a
	}
	goto L
M:
	m.G0 = e + 32
	m.StepsLeft = b
	return 0
O:
	dj = *(*int32)(unsafe.Add(a, _consts[80]))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y == 0 {
		goto m
	}
	if y&3 != 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(y+4)))
	X = dk
d:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	ay = dj
	az = e + 16
	goto P
m:
	switch y {
	case 0:
		bc = 20116836
		goto aP
	default:
	case 2:
		goto aQ
	case 6:
		goto aR
	}
	if y&1 != 0 {
		goto aS
	}
	bb = 20118364
aT:
	bc = bb
aP:
	dn = *(*int32)(unsafe.Add(a, uint32(bc)))
	X = dn
	goto d
aR:
	dm = *(*int32)(unsafe.Add(a, _consts[81]))
	X = dm
	goto d
aQ:
	dl = *(*int32)(unsafe.Add(a, _consts[82]))
	X = dl
	goto d
aS:
	bb = 20116764
	goto aT
Q:
	m.StepsLeft = b - 1
	Fn4979(m, ay, 16833811, az)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = ay
		A = az
		B = a9
		C = ba
		D = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, d, e int32
	var S, T, av, aw, U, bi, bj, bk, bl, bm, bn, bo, h, bp, ax, x int32
	var y, z, i, bq, ay, A, br, bs, bt, bu, bv, s, bw, bx, by, bz int32
	var bA, V, B, az, W, aA, bB, bC, bD, bE, bF, bG, bH, X, bI, aB int32
	var Y, Z, aa, bJ, aC, bK, bL, k, bM, aD, bN, bO, aE, ab, bP, aF int32
	var bQ, bR, aG, aH, aI, bS, bT, bU, bV, bW, bX, t, bY, bZ, b0, aJ int32
	var b1, c, b2, C, b3, f, aK, aL, aM, u, aN, aO, b4, D, b5, ac int32
	var b6, b7, E, b8, ad, ae, b9, af, ag, ca, aP, cb, cc, aQ, F, G int32
	var H, cd, ce, aR, cf, cg, ch, ci, cj, I, ck, cl, cm, cn, ah, ai int32
	var v, aS, co, cp, cq, cr, cs, ct, cu, aT, cv, cw, aj, ak, cx, aU int32
	var cy, cz, aV, cA, cB, cC, cD, cE, cF, cG, J, cH, cI, cJ, aW, cK int32
	var aX, cL, cM, al, K, L, N, cN, aY, cO, O, cP, aZ, cQ, cR, a0 int32
	var am, cS, an, cT, cU, cV, ao, cW, ap, cX, cY, cZ, c0, c1, P, c2 int32
	var c3, c4, c5, aq, ar, a1, a2, c6, c7, c8, c9, da, db, dc, a3, dd int32
	var de, Q, df, as, at, au, dg, a4, a5, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, R, dq, dr, ds, dt, du, l, n, o, p, q, r, dv, dw int32
	var dx, dy, dz, dA, j, dB, dC, dD int32
	_ = dh
	w = 0
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	d = l0
	e = l1
	S = l2
	T = l3
	av = w
	aw = w
	U = w
j:
	bi = m.G1
	if bi == 2 {
		goto k
	}
	h = w
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	y = S
	z = av
	i = aw
n:
	bq = m.G1
	ay = 0
	if base.B2i32(bq == ay)|base.B2i32(h == ay) != 0 {
		goto o
	}
	c = U
p:
	b2 = m.G1
	if b2 != 0 {
		goto q
	}
	C = base.B2i32(e == 0)
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	aL = C
	aM = z
t:
	u = aL
	aN = aM
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e&u != 0 {
		goto v
	}
	aO = 16953771
w:
	b4 = m.G1
	if b4 != 0 {
		goto x
	}
	D = aO
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	E = D
A:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	ae = u
C:
	b9 = m.G1
	if b9 == 0 {
		F = e
		G = ae
		H = E
		goto c
	}
	af = ae
	ag = E
D:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	aQ = e
F:
	F = aQ
	G = af
	H = ag
c:
	cd = m.G1
	if cd == 0 {
		goto G
	}
H:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	aX = F
J:
	cL = m.G1
	if cL == 0 {
		goto K
	}
	K = aX
	L = G
	N = H
L:
	cN = m.G1
	if cN == 0 {
		goto M
	}
	O = K
N:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
	a0 = O
P:
	am = a0
d:
	cS = m.G1
	if cS != 0 {
		goto Q
	}
	an = base.B2i32(c == 2)
R:
	cT = m.G1
	if cT == 0 {
		goto S
	}
	ao = d
T:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
b:
	du = m.G1
	if du == 0 {
		goto V
	}
W:
	m.StepsLeft = b
	return
i:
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
	S = bc
	T = bd
	av = be
	aw = bf
	U = bg
	goto j
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = r
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = q
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 28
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
	h = bo
	goto l
m:
	ax = m.G0
	x = ax - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = S
	y = x + 16
	z = ax
	i = x
	goto n
o:
	A = 0
	br = m.G1
	if br == 2 {
		goto X
	}
	V = 16989938
	B = y
	az = A
	W = A
	aA = A
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	X = A
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	Z = az
	aa = aA
ac:
	bJ = m.G1
	aC = 0
	if base.B2i32(bJ == aC)|base.B2i32(X == aC) != 0 {
		goto ad
	}
	k = Z
ae:
	bM = m.G1
	if bM == 0 {
		goto af
	}
	ab = W
ag:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(X == 1) != 0 {
		goto ah
	}
ai:
	bR = m.G1
	if bR == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b1 = m.G1
	if b1 == 1 {
		l = d
		n = e
		o = y
		p = z
		q = U
		r = 0
		goto a
	}
	c = aJ
	goto p
X:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	by = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	V = bw
	B = bA
	az = bx
	W = by
	aA = bz
	goto Y
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aI
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aa
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	aJ = 0
	goto e
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	X = bH
	goto aa
ab:
	aB = m.G0
	Y = aB - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = B
	Z = aB
	aa = Y
	goto ac
ad:
	m.StepsLeft = b - 1
	bK = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aG = Z
		aH = W
		aI = 0
		goto f
	}
	k = bK
	goto ae
af:
	aD = k + 16
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bN&32 != 0 {
		goto ak
	}
	aE = aD
al:
	ab = aE
	goto ag
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bO
	goto al
ah:
	m.StepsLeft = b - 1
	Fn9301(m, k, ab, V, B)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bQ = m.G1
	if bQ == aF {
		aG = k
		aH = ab
		aI = aF
		goto f
	}
	goto ai
aj:
	m.G0 = aa + 16
	aJ = k
	goto e
q:
	C = y
	goto r
s:
	if C != 0 {
		af = C
		ag = z
		goto D
	}
	f = -2147483648
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto an
	}
ao:
	aK = base.B2i32(f == 0)
	if f == 0 {
		F = e
		G = f
		H = aK
		goto c
	}
	aL = f
	aM = aK
	goto t
an:
	if e&f == 0 {
		f = int32(uint32(f) >> 1)
		goto am
	}
	goto ao
v:
	aO = 16951453
	goto w
x:
	D = aN
	goto y
z:
	ac = 1
	m.StepsLeft = b - 1
	b6 = Fn9457(m, c, D, ac)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == ac {
		l = d
		n = e
		o = u
		p = D
		q = c
		r = ac
		goto a
	}
	E = b6
	goto A
B:
	ad = int32(uint32(u) >> 1)
	if ad != 0 {
		u = ad
		aN = E
		goto u
	}
	ae = ad
	goto C
E:
	aP = 1
	m.StepsLeft = b - 1
	cb = Fn9457(m, c, 16953771, aP)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aP {
		l = d
		n = e
		o = af
		p = ag
		q = c
		r = 2
		goto a
	}
	aQ = cb
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	goto H
I:
	aR = 0
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	ah = c
	ai = 17007397
	v = i
	aS = aR
aq:
	co = m.G1
	if co == 2 {
		goto ar
	}
	aT = aR
as:
	cv = m.G1
	if cv == 0 {
		goto at
	}
	ak = aS
au:
	cx = m.G1
	aU = 0
	if base.B2i32(cx == aU)|base.B2i32(aT == aU) != 0 {
		goto av
	}
	aV = v
aw:
	cA = m.G1
	if cA == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cK = m.G1
	if cK == 1 {
		l = d
		n = F
		o = G
		p = H
		q = c
		r = 3
		goto a
	}
	aX = aW
	goto J
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ah = ck
	ai = cl
	v = cm
	aS = cn
	goto aq
ay:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ak
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	aW = 0
	goto g
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aT = cu
	goto as
at:
	cw = m.G0
	aj = cw - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = v
	ak = aj
	goto au
av:
	m.StepsLeft = b - 1
	cy = Fn9296(m, ah, ai, v)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto ay
	}
	aV = cy
	goto aw
ax:
	m.G0 = ak + 16
	aW = aV
	goto g
K:
	cM = *(*int32)(unsafe.Add(a, uint32(d+180)))
	al = *(*int32)(unsafe.Add(a, uint32(d+176)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = al
	K = base.B2i32(al == 2)
	L = al
	N = cM
	goto L
M:
	if K != 0 {
		am = K
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(L+12)))
	cO = base.B2i32(aY == 0)
	if aY == 0 {
		am = cO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+176))) = 2
	O = i + 28
	goto N
O:
	aZ = 1
	m.StepsLeft = b - 1
	cQ = Fn6273(m, aZ, O, N)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == aZ {
		l = d
		n = O
		o = L
		p = N
		q = c
		r = 4
		goto a
	}
	a0 = cQ
	goto P
Q:
	an = am
	goto R
S:
	if an != 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if cU == 0 {
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d+180)))
	ao = cV
	goto T
U:
	ap = 0
	cX = m.G1
	if cX == 2 {
		goto az
	}
	aq = ao
	ar = c
	a1 = ap
	a2 = ap
aA:
	c6 = m.G1
	if c6 == 2 {
		goto aB
	}
	a3 = ap
aC:
	dd = m.G1
	if dd == 0 {
		goto aD
	}
	as = ar
	at = a1
	au = a2
aE:
	dg = m.G1
	a4 = 0
	if base.B2i32(dg == a4)|base.B2i32(a3 == a4) != 0 {
		goto aF
	}
aG:
	dj = m.G1
	if dj == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dt = m.G1
	if dt == 1 {
		l = ao
		n = an
		o = L
		p = N
		q = c
		r = 5
		goto a
	}
	goto b
az:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aq = c2
	ar = c3
	a1 = c5
	a2 = c4
	goto aA
aI:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = at
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	goto h
aB:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a3 = dc
	goto aC
aD:
	de = m.G0
	Q = de - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ar
	df = *(*int32)(unsafe.Add(a, _consts[68]))
	as = df
	at = Q + 12
	au = Q
	goto aE
aF:
	a5 = 1
	m.StepsLeft = b - 1
	dh = Fn10891(m, aq, as, a5, at)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == a5 {
		goto aI
	}
	goto aG
aH:
	m.G0 = au + 16
	goto h
V:
	m.G0 = i + 32
	goto W
}
func Fn7827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cm, cn, co, cp, cq, z, cr, cs, ct, cu, cv, cw, cx, h, t int32
	var i, g, aY, aZ, a0, cy, cz, cA, cB, cC, cD, cE, A, cF, cG, a1 int32
	var cH, u, j, D, cI, cJ, a2, v, cK, cL, cM, cN, cO, k, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, c, I, ah, O, ai, a3, a4, a5, aj int32
	var cY, cZ, c0, c1, c2, c3, c4, ak, c5, c6, a6, c7, c8, c9, a7, a8 int32
	var da, db, P, Q, al, am, dc, a9, dd, de, ba, df, bb, dg, dh, bc int32
	var di, dj, dk, R, an, ao, ap, dl, dm, bd, dn, be, do, bf, bg, bh int32
	var bi, bj, dp, dq, dr, ds, dt, du, l, dv, dw, dx, dy, dz, dA, w int32
	var dB, dC, dD, dE, dF, n, dG, dH, dI, dJ, dK, dL, dM, dN, dO, d int32
	var J, aq, S, ar, bk, bl, bm, as, dP, dQ, dR, dS, dT, dU, dV, at int32
	var dW, dX, bn, dY, dZ, d0, bo, bp, d1, d2, T, U, au, av, d3, bq int32
	var d4, d5, br, d6, bs, d7, d8, bt, d9, ea, eb, V, aw, ax, ay, ec int32
	var ed, bu, ee, bv, ef, bw, bx, by, bz, bA, eg, eh, ei, ej, ek, el int32
	var o, em, en, eo, bB, ep, eq, er, x, es, et, eu, ev, ew, p, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, e, K, az, W, aA, bC, bD, bE int32
	var aB, eG, eH, eI, eJ, eK, eL, eM, aC, eN, eO, bF, eP, eQ, eR, bG int32
	var bH, eS, eT, X, Y, aD, aE, eU, bI, eV, eW, bJ, eX, bK, eY, eZ int32
	var bL, e0, e1, e2, Z, aF, aG, aH, e3, e4, bM, e5, bN, e6, bO, bP int32
	var bQ, bR, bS, e7, e8, e9, fa, fb, fc, q, fd, fe, ff, fg, fh, fi int32
	var fj, fk, B, fl, aa, fm, aI, bT, bU, aJ, aK, fn, y, fo, fp, fq int32
	var fr, fs, r, ft, fu, fv, fw, fx, fy, fz, fA, fB, f, L, aL, ab int32
	var aM, bV, bW, bX, aN, fC, fD, fE, fF, fG, fH, fI, aO, fJ, fK, bY int32
	var fL, fM, fN, bZ, b0, fO, fP, ac, ad, aP, aQ, fQ, b1, fR, fS, b2 int32
	var fT, b3, fU, fV, b4, fW, fX, fY, ae, aR, aS, aT, fZ, f0, b5, f1 int32
	var b6, f2, b7, b8, b9, ca, cb, f3, f4, f5, f6, f7, f8, s, f9, ga int32
	var gb, gc, af, ag, gd, cc, cd, ge, ce, aU, cf, gf, cg, ch, ci, aV int32
	var aW, aX, gg, gh, gi, cj, gj, gk, ck, cl, gl, E, F, G, H, gm int32
	var gn, gp, gq, gr, gs, C, gt, gu, gv int32
	var gw, gx, gy, gz, gA int64
	N = 0
	cm = m.G1
	if cm == 2 {
		goto l
	}
	h = l0
	t = l1
	i = l2
	g = l3
	aY = N
	aZ = N
	a0 = N
m:
	cy = m.G1
	if cy == 2 {
		goto n
	}
	A = N
o:
	cF = m.G1
	if cF == 0 {
		goto p
	}
	u = aY
	j = aZ
	D = a0
q:
	cI = m.G1
	if cI == 0 {
		goto r
	}
s:
	cJ = m.G1
	a2 = 0
	if base.B2i32(cJ == a2)|base.B2i32(A == a2) != 0 {
		goto t
	}
u:
	dz = m.G1
	if dz == 0 {
		goto b
	}
v:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(A == 1) != 0 {
		goto w
	}
x:
	eq = m.G1
	if eq == 0 {
		goto b
	}
y:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(A == 2) != 0 {
		goto z
	}
A:
	fh = m.G1
	if fh == 0 {
		goto b
	}
B:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(A == 3) != 0 {
		goto C
	}
	B = u
D:
	fl = m.G1
	if fl != 0 {
		goto E
	}
	aa = base.B2i32(i == 0)
F:
	fm = m.G1
	if fm == 0 {
		goto G
	}
	aJ = B
	aK = aa
H:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(A == 4) != 0 {
		goto I
	}
J:
	af = aJ
	ag = aK
c:
	gd = m.G1
	if gd == 0 {
		goto K
	}
	cc = af
	cd = ag
L:
	ge = m.G1
	if ge != 0 {
		goto M
	}
	ce = 28
N:
	aU = ce
	cf = cd
O:
	gf = m.G1
	if gf == 0 {
		goto P
	}
	aV = g
	aW = aU
	aX = cf
Q:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(A == 5) != 0 {
		goto R
	}
	cj = h
S:
	gj = m.G1
	if gj == 0 {
		goto T
	}
b:
	gk = m.G1
	if gk != 0 {
		goto U
	}
	ck = t
V:
	cl = ck
W:
	gl = m.G1
	if gl == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 28
	cq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	cs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = cr
	t = cx
	i = cs
	g = ct
	aY = cu
	aZ = cv
	a0 = cw
	goto m
a:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = H
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = D
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 28
	m.StepsLeft = b
	return 0
n:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	A = cE
	goto o
p:
	cG = m.G0
	a1 = cG - 16
	m.G0 = a1
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 24
	j = int32(uint32(cH)>>8)&127 - 14
	D = a1
	goto q
r:
	switch j {
	case 0, 1:
		cc = u
		cd = j
		goto L
	case 2:
		goto v
	case 3:
		goto y
	default:
		goto B
	case 32:
		aU = u
		cf = j
		goto O
	case 33:
	}
	goto s
t:
	v = 0
	cK = m.G1
	if cK == 2 {
		goto Y
	}
	c = h
	I = v
	ah = 16894701
	O = v
	ai = v
	a3 = v
	a4 = v
	a5 = v
	aj = v
Z:
	cY = m.G1
	if cY == 2 {
		goto aa
	}
	ak = v
ab:
	c5 = m.G1
	if c5 == 0 {
		goto ac
	}
	P = I
	Q = a3
	al = a4
	am = a5
ad:
	dc = m.G1
	a9 = 0
	if base.B2i32(dc == a9)|base.B2i32(ak == a9) != 0 {
		goto ae
	}
	ba = P
af:
	df = m.G1
	if df == 0 {
		goto ag
	}
	R = c
	an = ba
	ao = ai
	ap = aj
ah:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ak == 1) != 0 {
		goto ai
	}
	be = R
aj:
	do = m.G1
	if do == 0 {
		goto ak
	}
d:
	dy = m.G1
	if dy == 1 {
		E = g
		F = u
		G = j
		H = 0
		goto a
	}
	goto u
Y:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 36
	cO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(k)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = cP
	I = cX
	ah = cQ
	O = cR
	ai = cS
	a3 = cT
	a4 = cU
	a5 = cV
	aj = cW
	goto Z
e:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bj
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = bi
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 36
	goto d
aa:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ak = c4
	goto ab
ac:
	c6 = m.G0
	a6 = c6 - 16
	m.G0 = a6
	if I != 0 {
		goto al
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a7 = c8 - c9
	a8 = c + 144
am:
	da = *(*int32)(unsafe.Add(a, uint32(a8)))
	db = *(*int32)(unsafe.Add(a, uint32(c+180)))
	P = db
	Q = a6
	al = a7
	am = da
	goto ad
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	a7 = c7
	a8 = I + 8
	goto am
ae:
	m.StepsLeft = b - 1
	dd = Fn6218(m, P)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bf = c
		bg = P
		bh = ai
		bi = aj
		bj = 0
		goto e
	}
	ba = dd
	goto af
ag:
	bb = c + 240
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	dh = dg | 4096
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	bc = c + 260
	di = *(*int32)(unsafe.Add(a, uint32(bc)))
	dj = *(*int32)(unsafe.Add(a, uint32(c+152)))
	dk = *(*int32)(unsafe.Add(a, uint32(c+156)))
	R = dk
	an = bc
	ao = di
	ap = dj
	goto ah
ai:
	m.StepsLeft = b - 1
	dm = Fn4978(m, ao, ap, am, al, R, ah, O)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dn = m.G1
	if dn == bd {
		bf = R
		bg = an
		bh = ao
		bi = ap
		bj = bd
		goto e
	}
	be = dm
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(an))) = be
	m.G0 = Q + 16
	goto d
w:
	w = 0
	dB = m.G1
	if dB == 2 {
		goto an
	}
	d = h
	J = w
	aq = 16924584
	S = w
	ar = w
	bk = w
	bl = w
	bm = w
	as = w
ao:
	dP = m.G1
	if dP == 2 {
		goto ap
	}
	at = w
aq:
	dW = m.G1
	if dW == 0 {
		goto ar
	}
	T = J
	U = bk
	au = bl
	av = bm
as:
	d3 = m.G1
	bq = 0
	if base.B2i32(d3 == bq)|base.B2i32(at == bq) != 0 {
		goto at
	}
	br = T
au:
	d6 = m.G1
	if d6 == 0 {
		goto av
	}
	V = d
	aw = br
	ax = ar
	ay = as
aw:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(at == 1) != 0 {
		goto ax
	}
	bv = V
ay:
	ef = m.G1
	if ef == 0 {
		goto az
	}
f:
	bB = 1
	ep = m.G1
	if ep == bB {
		E = g
		F = u
		G = j
		H = bB
		goto a
	}
	goto x
an:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 36
	dF = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	dH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(n)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(n)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = dG
	J = dO
	aq = dH
	S = dI
	ar = dJ
	bk = dK
	bl = dL
	bm = dM
	as = dN
	goto ao
g:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bA
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bz
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 36
	goto f
ap:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	at = dV
	goto aq
ar:
	dX = m.G0
	bn = dX - 16
	m.G0 = bn
	if J != 0 {
		goto aA
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d+40)))
	d0 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	bo = dZ - d0
	bp = d + 144
aB:
	d1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d+180)))
	T = d2
	U = bn
	au = bo
	av = d1
	goto as
aA:
	dY = *(*int32)(unsafe.Add(a, uint32(J+12)))
	bo = dY
	bp = J + 8
	goto aB
at:
	m.StepsLeft = b - 1
	d4 = Fn6218(m, T)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bw = d
		bx = T
		by = ar
		bz = as
		bA = 0
		goto g
	}
	br = d4
	goto au
av:
	bs = d + 240
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	d8 = d7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(d8)
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	bt = d + 260
	d9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	ea = *(*int32)(unsafe.Add(a, uint32(d+152)))
	eb = *(*int32)(unsafe.Add(a, uint32(d+156)))
	V = eb
	aw = bt
	ax = d9
	ay = ea
	goto aw
ax:
	m.StepsLeft = b - 1
	ed = Fn4978(m, ax, ay, av, au, V, aq, S)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ee = m.G1
	if ee == bu {
		bw = V
		bx = aw
		by = ax
		bz = ay
		bA = bu
		goto g
	}
	bv = ed
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv
	m.G0 = U + 16
	goto f
z:
	x = 0
	es = m.G1
	if es == 2 {
		goto aC
	}
	e = h
	K = x
	az = 16914531
	W = x
	aA = x
	bC = x
	bD = x
	bE = x
	aB = x
aD:
	eG = m.G1
	if eG == 2 {
		goto aE
	}
	aC = x
aF:
	eN = m.G1
	if eN == 0 {
		goto aG
	}
	X = K
	Y = bC
	aD = bD
	aE = bE
aH:
	eU = m.G1
	bI = 0
	if base.B2i32(eU == bI)|base.B2i32(aC == bI) != 0 {
		goto aI
	}
	bJ = X
aJ:
	eX = m.G1
	if eX == 0 {
		goto aK
	}
	Z = e
	aF = bJ
	aG = aA
	aH = aB
aL:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(aC == 1) != 0 {
		goto aM
	}
	bN = Z
aN:
	e6 = m.G1
	if e6 == 0 {
		goto aO
	}
h:
	fg = m.G1
	if fg == 1 {
		E = g
		F = u
		G = j
		H = 2
		goto a
	}
	goto A
aC:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 36
	ew = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	ey = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(p)+24))
	eD = *(*int32)(unsafe.Add(a, uint32(p)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(p)+32))
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = ex
	K = eF
	az = ey
	W = ez
	aA = eA
	bC = eB
	bD = eC
	bE = eD
	aB = eE
	goto aD
i:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bS
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bR
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 36
	goto h
aE:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aC = eM
	goto aF
aG:
	eO = m.G0
	bF = eO - 16
	m.G0 = bF
	if K != 0 {
		goto aP
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e+40)))
	eR = *(*int32)(unsafe.Add(a, uint32(e+36)))
	bG = eQ - eR
	bH = e + 144
aQ:
	eS = *(*int32)(unsafe.Add(a, uint32(bH)))
	eT = *(*int32)(unsafe.Add(a, uint32(e+180)))
	X = eT
	Y = bF
	aD = bG
	aE = eS
	goto aH
aP:
	eP = *(*int32)(unsafe.Add(a, uint32(K+12)))
	bG = eP
	bH = K + 8
	goto aQ
aI:
	m.StepsLeft = b - 1
	eV = Fn6218(m, X)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bO = e
		bP = X
		bQ = aA
		bR = aB
		bS = 0
		goto i
	}
	bJ = eV
	goto aJ
aK:
	bK = e + 240
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	eZ = eY | 4096
	*(*uint16)(unsafe.Add(a, uint32(bK))) = uint16(eZ)
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	bL = e + 260
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e+152)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e+156)))
	Z = e2
	aF = bL
	aG = e0
	aH = e1
	goto aL
aM:
	m.StepsLeft = b - 1
	e4 = Fn4978(m, aG, aH, aE, aD, Z, az, W)
	a = m.M
	b = m.StepsLeft
	bM = 1
	e5 = m.G1
	if e5 == bM {
		bO = Z
		bP = aF
		bQ = aG
		bR = aH
		bS = bM
		goto i
	}
	bN = e4
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bN
	m.G0 = Y + 16
	goto h
C:
	m.StepsLeft = b - 1
	fj = Fn7793(m, h, t)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		E = g
		F = u
		G = j
		H = 3
		goto a
	}
	B = fj
	goto D
E:
	aa = j
	goto F
G:
	if aa != 0 {
		af = B
		ag = aa
		goto c
	}
	aI = base.B2i32(B == 0)
	if B == 0 {
		af = B
		ag = aI
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	bU = base.B2i32(bT&32512 != 20224)
	if bT&32512 != 20224 {
		af = bU
		ag = aI
		goto c
	}
	aJ = bU
	aK = aI
	goto H
I:
	y = 0
	fo = m.G1
	if fo == 2 {
		goto aR
	}
	f = h
	L = y
	aL = 16846423
	ab = y
	aM = y
	bV = y
	bW = y
	bX = y
	aN = y
aS:
	fC = m.G1
	if fC == 2 {
		goto aT
	}
	aO = y
aU:
	fJ = m.G1
	if fJ == 0 {
		goto aV
	}
	ac = L
	ad = bV
	aP = bW
	aQ = bX
aW:
	fQ = m.G1
	b1 = 0
	if base.B2i32(fQ == b1)|base.B2i32(aO == b1) != 0 {
		goto aX
	}
	b2 = ac
aY:
	fT = m.G1
	if fT == 0 {
		goto aZ
	}
	ae = f
	aR = b2
	aS = aM
	aT = aN
a0:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(aO == 1) != 0 {
		goto a1
	}
	b6 = ae
a2:
	f2 = m.G1
	if f2 == 0 {
		goto a3
	}
j:
	gc = m.G1
	if gc == 1 {
		E = g
		F = aJ
		G = aK
		H = 4
		goto a
	}
	goto J
aR:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 36
	fs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(r)))
	fu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(r)+24))
	fz = *(*int32)(unsafe.Add(a, uint32(r)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(r)+32))
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = ft
	L = fB
	aL = fu
	ab = fv
	aM = fw
	bV = fx
	bW = fy
	bX = fz
	aN = fA
	goto aS
k:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cb
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = ca
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 36
	goto j
aT:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	aO = fI
	goto aU
aV:
	fK = m.G0
	bY = fK - 16
	m.G0 = bY
	if L != 0 {
		goto a4
	}
	fM = *(*int32)(unsafe.Add(a, uint32(f+40)))
	fN = *(*int32)(unsafe.Add(a, uint32(f+36)))
	bZ = fM - fN
	b0 = f + 144
a5:
	fO = *(*int32)(unsafe.Add(a, uint32(b0)))
	fP = *(*int32)(unsafe.Add(a, uint32(f+180)))
	ac = fP
	ad = bY
	aP = bZ
	aQ = fO
	goto aW
a4:
	fL = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bZ = fL
	b0 = L + 8
	goto a5
aX:
	m.StepsLeft = b - 1
	fR = Fn6218(m, ac)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		b7 = f
		b8 = ac
		b9 = aM
		ca = aN
		cb = 0
		goto k
	}
	b2 = fR
	goto aY
aZ:
	b3 = f + 240
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	fV = fU | 4096
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(fV)
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	b4 = f + 260
	fW = *(*int32)(unsafe.Add(a, uint32(b4)))
	fX = *(*int32)(unsafe.Add(a, uint32(f+152)))
	fY = *(*int32)(unsafe.Add(a, uint32(f+156)))
	ae = fY
	aR = b4
	aS = fW
	aT = fX
	goto a0
a1:
	m.StepsLeft = b - 1
	f0 = Fn4978(m, aS, aT, aQ, aP, ae, aL, ab)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	f1 = m.G1
	if f1 == b5 {
		b7 = ae
		b8 = aR
		b9 = aS
		ca = aT
		cb = b5
		goto k
	}
	b6 = f0
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(aR))) = b6
	m.G0 = ad + 16
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = t
	gw = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(i+4))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(i+12))) = gx
	cl = i
	goto W
M:
	ce = cc
	goto N
P:
	cg = g + 8
	gy = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = gy
	ch = t + aU
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	gz = *(*int64)(unsafe.Add(a, uint32(ci+4)))
	*(*int64)(unsafe.Add(a, uint32(D))) = gz
	aV = cg
	aW = ch
	aX = ci
	goto Q
R:
	m.StepsLeft = b - 1
	gh = Fn7827(m, h, aX, i, D)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		E = aV
		F = aW
		G = aX
		H = 5
		goto a
	}
	cj = gh
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cj
	gA = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(t+12))) = gA
	goto b
U:
	ck = i
	goto V
X:
	m.G0 = D + 16
	m.StepsLeft = b
	return cl
}
func Fn8257(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aj, ak, al, am, an, h, ao, ap, aq, ar, as, at, E, c, q int32
	var Q, r, R, au, av, aw, ax, ay, az, aA, f, aB, aC, S, u, v int32
	var aD, T, U, aE, F, s, V, G, w, x, y, aF, z, H, I, J int32
	var aG, W, X, aH, aI, d, Y, Z, K, aJ, aa, ab, aK, L, aL, aM int32
	var ac, ad, ae, af, aN, N, A, g, e, aO, aP, B, aQ, aR, ag, aS int32
	var C, aT, aU, t, aV, aW, aX, aY, aZ, a0, O, a1, a2, D, a3, a4 int32
	var a5, ah, ai, a6, a7, P, a8, a9, ba, i, j, k, l, n, bb, bc int32
	var bd, be, bf, bg, o, bh, bi, bj int32
	_ = aW
	p = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	E = l0
	c = l1
	q = p
	Q = p
	r = p
	R = p
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	f = p
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	u = Q
	v = R
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	z = E
	H = q
	I = u
	J = r
k:
	aG = m.G1
	W = 0
	if base.B2i32(aG == W)|base.B2i32(f == W) != 0 {
		goto l
	}
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	d = z
	Y = H
	Z = I
	K = J
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	A = Y
	g = Z
	e = K
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	B = A
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	C = B
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	t = C
w:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
y:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	O = t
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	D = d
E:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	ah = D
	ai = O
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
	P = ah
K:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 24
	an = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	as = *(*int32)(unsafe.Add(a, uint32(h)+20))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = ao
	c = at
	q = ap
	Q = aq
	r = ar
	R = as
	goto e
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = v
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 24
	m.StepsLeft = b
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	f = aA
	goto g
h:
	aC = m.G0
	S = aC - 16
	m.G0 = S
	u = base.B2i32(c == 0)
	v = S
	goto i
j:
	if u != 0 {
		w = q
		x = u
		y = r
		goto b
	}
	T = c & 3
	if T != 0 {
		w = q
		x = T
		y = r
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = base.B2i32(U&31 != 12)
	if U&31 != 12 {
		w = q
		x = aE
		y = r
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = F & -2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = base.B2i32(s == 19467584)
	if s == 19467584 {
		d = E
		Y = V
		Z = s
		K = F
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if G != 0 {
		s = G
		goto O
	}
	w = V
	x = G
	y = F
b:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	z = aF
	H = w
	I = x
	J = y
	goto k
l:
	X = 0
	m.StepsLeft = b - 1
	Fn4979(m, z, 16797824, X)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		i = z
		j = H
		k = I
		l = J
		n = X
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aa = 20
	ab = c + aa
	if K&1 == 0 {
		goto P
	}
	L = ab
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(d+aa)))
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	if ac != 0 {
		N = ac
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ad
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if af == ae {
		N = ae
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(af+12)))
	N = aN
c:
	A = base.B2i32(N != aM)
	g = L
	e = aL
	goto q
P:
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	L = aK
	goto Q
r:
	if A != 0 {
		O = A
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	B = aP
	goto s
t:
	m.StepsLeft = b - 1
	aR = Fn9322(m, B, c, 0)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aS = m.G1
	if aS == ag {
		i = d
		j = B
		k = g
		l = e
		n = ag
		goto a
	}
	C = aR
	goto u
v:
	if C != 0 {
		ah = d
		ai = C
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	t = aU
	goto w
x:
	m.StepsLeft = b - 1
	aW = Fn9325(m, t, c, g)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		i = d
		j = t
		k = g
		l = e
		n = 2
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn5546(m, d, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		i = d
		j = t
		k = g
		l = e
		n = 3
		goto a
	}
	goto A
B:
	m.G0 = v + 16
	m.StepsLeft = b
	return d
D:
	a2 = *(*int32)(unsafe.Add(a, _consts[83]))
	D = a2
	goto E
F:
	m.StepsLeft = b - 1
	Fn4979(m, D, 16821014, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		i = D
		j = O
		k = g
		l = e
		n = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	P = a7
	goto K
L:
	m.StepsLeft = b - 1
	Fn4979(m, P, 16904019, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		i = P
		j = ai
		k = g
		l = e
		n = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, aX, aY, y, e, U int32
	var al, t, p, aZ, a0, a1, a2, a3, a4, a5, c, a6, a7, V, q, a8 int32
	var am, W, a9, ba, bb, bc, bd, X, be, bf, bg, f, an, ao, bh, bi int32
	var bj, bk, bl, bm, bn, z, bo, bp, ap, J, u, bq, br, bs, A, bt int32
	var aq, bu, ar, bv, bw, Y, bx, B, by, as, bz, at, bA, Z, bB, K int32
	var bC, bD, bE, au, bF, bG, av, L, aw, bH, bI, bJ, ax, bK, N, O int32
	var P, bL, bM, bN, bO, bP, bQ, aa, bR, bS, bT, ay, bU, C, bV, ab int32
	var D, bW, bX, az, bY, E, bZ, b0, b1, b2, Q, b3, aA, b4, R, b5 int32
	var b6, b7, b8, b9, F, ca, cb, cc, cd, ce, ac, ad, S, aB, aC, cf int32
	var cg, ch, ci, cj, ck, cl, aD, cm, cn, ae, aE, co, cp, cq, af, ag int32
	var cr, aF, cs, ct, aG, cu, cv, cw, cx, cy, cz, cA, G, cB, cC, cD int32
	var aH, cE, d, cF, aI, cG, aJ, cH, aK, n, ah, cI, cJ, cK, ai, o int32
	var r, cL, cM, cN, cO, aL, cP, H, cQ, cR, cS, v, cT, cU, cV, T int32
	var cW, cX, cY, I, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aj, c8, c9 int32
	var da, db, dc, dd, de, df, aM, dg, dh, di, dj, dk, dl, dm, aN, dn int32
	var do, dp, dq, dr, ds, dt, ak, du, g, h, i, j, k, l, dv, dw int32
	var dx, dy, dz, dA, w, dB, dC, dD int32
	x = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	y = l0
	e = l1
	U = x
	al = x
	t = x
	p = x
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	c = x
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	q = al
m:
	a8 = m.G1
	am = 0
	if base.B2i32(a8 == am)|base.B2i32(c == am) != 0 {
		goto n
	}
	C = y
o:
	bV = m.G1
	if bV == 0 {
		goto p
	}
	D = U
q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(c == 1) != 0 {
		goto r
	}
	E = C
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
u:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(c == 2) != 0 {
		goto v
	}
	Q = E
w:
	b3 = m.G1
	if Q != 0 {
		goto x
	}
	aA = 1
y:
	if aA == 0 {
		ak = e
		goto d
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(c == 3) != 0 {
		goto z
	}
	d = D
A:
	cF = m.G1
	if cF == 0 {
		goto B
	}
	n = Q
	ah = t
C:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(c == 4) != 0 {
		goto D
	}
E:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	o = ah
	r = p
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(c == 5) != 0 {
		goto J
	}
c:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	H = e
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(c == 6) != 0 {
		goto M
	}
	v = n
N:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(c == 7) != 0 {
		goto O
	}
	T = d
P:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(c == 8) != 0 {
		goto Q
	}
	I = H
R:
	cZ = m.G1
	if cZ|T&-3 == 0 {
		ak = I
		goto d
	}
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(c == 9) != 0 {
		goto S
	}
T:
	dt = m.G1
	if dt == 0 {
		goto U
	}
	ak = I
d:
	du = m.G1
	if du == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	y = aT
	e = aY
	U = aU
	al = aV
	t = aW
	p = aX
	goto i
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = l
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 24
	m.StepsLeft = b
	return 0
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	c = a5
	goto k
l:
	a7 = m.G0
	V = a7 - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = y
	q = V
	goto m
n:
	W = 0
	a9 = m.G1
	if a9 == 2 {
		goto W
	}
	f = y
	an = W
	ao = W
X:
	bh = m.G1
	if bh == 2 {
		goto Y
	}
	z = W
Z:
	bo = m.G1
	if bo == 0 {
		goto aa
	}
	J = an
	u = ao
ab:
	bq = m.G1
	if bq == 0 {
		goto ac
	}
	A = J
ad:
	bt = m.G1
	if A != 0 {
		goto ae
	}
	aq = 1
af:
	if aq != 0 {
		goto ag
	}
	B = A
ah:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(z == 1) != 0 {
		goto ai
	}
	Z = f
aj:
	bB = m.G1
	if bB == 0 {
		goto ak
	}
	K = Z
al:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(z == 2) != 0 {
		goto am
	}
	au = K
an:
	bF = m.G1
	if bF == 0 {
		goto ao
	}
	av = au
ap:
	L = av
	aw = B
aq:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(z == 3) != 0 {
		goto ar
	}
	ax = L
as:
	bK = m.G1
	if bK == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bU = m.G1
	if bU == 1 {
		g = y
		h = e
		i = U
		j = t
		k = p
		l = 0
		goto a
	}
	C = ay
	goto o
W:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f = be
	an = bg
	ao = bf
	goto X
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = N
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = u
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	ay = 0
	goto e
Y:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	z = bn
	goto Z
aa:
	bp = m.G0
	ap = bp - 16
	m.G0 = ap
	J = base.B2i32(f == 0)
	u = ap
	goto ab
ac:
	if J != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br&31 == 5 {
		L = f
		aw = J
		goto aq
	}
f:
	bs = *(*int32)(unsafe.Add(a, _consts[54]))
	A = bs
	goto ad
ae:
	aq = bt
	goto af
ag:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(z == ar) != 0 {
		goto au
	}
	Y = A
av:
	bx = m.G1
	if bx == 0 {
		goto aw
	}
ax:
	B = Y
	goto ah
au:
	m.StepsLeft = b - 1
	bv = Fn9884(m, 16857542, 7)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		N = f
		O = A
		P = 0
		goto b
	}
	Y = bv
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[54])) = Y
	goto ax
ai:
	as = 0
	m.StepsLeft = b - 1
	bz = Fn10953(m, f, B, as, as, f)
	a = m.M
	b = m.StepsLeft
	at = 1
	bA = m.G1
	if bA == at {
		N = f
		O = B
		P = at
		goto b
	}
	Z = bz
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Z
	K = u + 12
	goto al
am:
	m.StepsLeft = b - 1
	bD = Fn9506(m, K)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		N = K
		O = B
		P = 2
		goto b
	}
	au = bD
	goto an
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	av = bG
	goto ap
ar:
	m.StepsLeft = b - 1
	bI = Fn5337(m, L)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		N = L
		O = aw
		P = 3
		goto b
	}
	ax = bI
	goto as
at:
	m.G0 = u + 16
	ay = ax
	goto e
p:
	ab = q + 12
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ab))) = C
	D = ab
	goto q
r:
	m.StepsLeft = b - 1
	bX = Fn9411(m, C)
	a = m.M
	b = m.StepsLeft
	az = 1
	bY = m.G1
	if bY == az {
		g = C
		h = e
		i = D
		j = t
		k = p
		l = az
		goto a
	}
	E = bX
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	goto u
v:
	m.StepsLeft = b - 1
	b1 = Fn7134(m, E)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = E
		h = e
		i = D
		j = t
		k = p
		l = 2
		goto a
	}
	Q = b1
	goto w
x:
	aA = b3
	goto y
z:
	R = 0
	b5 = m.G1
	if b5 == 2 {
		goto ay
	}
	ac = R
	ad = 28
	S = 19467008
	aB = R
	aC = R
az:
	cf = m.G1
	if cf == 2 {
		goto aA
	}
	aD = R
aB:
	cm = m.G1
	if cm == 0 {
		goto aC
	}
	af = aB
	ag = aC
aD:
	cr = m.G1
	aF = 0
	if base.B2i32(cr == aF)|base.B2i32(aD == aF) != 0 {
		goto aE
	}
	aG = S
aF:
	cu = m.G1
	if cu == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cE = m.G1
	if cE == 1 {
		g = Q
		h = e
		i = D
		j = t
		k = p
		l = 3
		goto a
	}
	d = aH
	goto A
ay:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ac = ca
	ad = cb
	S = cc
	aB = ce
	aC = cd
	goto az
aH:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = af
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	aH = 0
	goto g
aA:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aD = cl
	goto aB
aC:
	cn = m.G0
	ae = cn - 16
	m.G0 = ae
	m.StepsLeft = b - 1
	aE = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aE
	co = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+328)))
	af = cq
	ag = ae
	goto aD
aE:
	m.StepsLeft = b - 1
	cs = Fn5553(m, af, ac, ad, S)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto aH
	}
	aG = cs
	goto aF
aG:
	m.G0 = ag + 16
	aH = aG
	goto g
B:
	aI = d + 20
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	aJ = cG & 1
	if aJ != 0 {
		goto aI
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = cH
aJ:
	n = aK
	ah = aJ
	goto C
aI:
	aK = aI
	goto aJ
D:
	m.StepsLeft = b - 1
	Fn8255(m, d)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = n
		h = e
		i = d
		j = ah
		k = p
		l = 4
		goto a
	}
	goto E
F:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = ai
	o = ai
	r = base.B2i32(ai == 0)
	goto G
H:
	if r != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5546(m, d, o)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = n
		h = e
		i = d
		j = o
		k = r
		l = 5
		goto a
	}
	goto c
K:
	*(*uint8)(unsafe.Add(a, uint32(n+24))) = uint8(e)
	aL = n + 8
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(cP)
	H = aL
	goto L
M:
	m.StepsLeft = b - 1
	cR = Fn8345(m, d, n, 3957)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		g = n
		h = H
		i = d
		j = o
		k = r
		l = 6
		goto a
	}
	v = cR
	goto N
O:
	m.StepsLeft = b - 1
	cU = Fn3930(m, v)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = v
		h = H
		i = d
		j = o
		k = r
		l = 7
		goto a
	}
	T = cU
	goto P
Q:
	m.StepsLeft = b - 1
	cX = Fn3930(m, v)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = v
		h = H
		i = T
		j = o
		k = r
		l = 8
		goto a
	}
	I = cX
	goto R
S:
	c1 = m.G1
	if c1 == 2 {
		goto aK
	}
	aj = I
aL:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aM
	}
	aM = 0
aN:
	if base.B2i32(c8 == 0)|base.B2i32(aM == 0) != 0 {
		goto aO
	}
aP:
	dh = m.G1
	if dh == 0 {
		goto aQ
	}
aR:
	ds = m.G1
	if ds == 1 {
		g = v
		h = I
		i = T
		j = o
		k = r
		l = 9
		goto a
	}
	goto T
aK:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aj = c7
	goto aL
aS:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + aN
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aj
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + aN
	goto aR
aM:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aM = df
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5174(m, aj, 6, 10)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aS
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = q + 16
	m.StepsLeft = b
	return ak
}
func Fn8467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, a2, a3, a4, a5, a6, l, a7, a8, a9, ba, bb, bc, d, c, aw int32
	var ax, ay, n, bd, be, bf, bg, bh, bi, bj, o, bk, az, w, T, bl int32
	var aA, ag, bm, aB, ah, aC, x, U, bn, aD, ai, bo, aE, aF, p, e int32
	var h, bp, bq, aG, aH, aj, i, j, br, V, ak, al, bs, aI, bt, bu int32
	var y, bv, aJ, bw, z, bx, aK, aL, f, am, k, W, by, X, an, ao int32
	var bz, aM, bA, bB, aN, bC, aO, bD, g, aP, q, r, ap, aq, aQ, bE int32
	var bF, aR, ar, aS, aT, aU, bG, bH, aV, bI, bJ, bK, bL, Y, as, at int32
	var Z, au, bM, bN, bO, bP, bQ, bR, aW, bS, bT, aa, av, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, aX, b2, b3, aY, b4, b5, b6, b7, b8, b9, ca int32
	var aZ, cb, cc, cd, a0, ce, a1, A, B, C, s, D, E, cf, t, F int32
	var G, H, I, J, cg, ch, ci, ab, K, ac, ad, ae, af, cj, ck, cl int32
	var L, N, O, P, Q, R, S, cm, cn, co, cp, cq, cr, u, cs, ct int32
	var cu int32
	v = 0
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	d = l0
	c = l1
	aw = v
	ax = v
	ay = v
	n = v
k:
	bd = m.G1
	if bd == 2 {
		goto l
	}
	o = v
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	p = aw
	e = ax
	h = ay
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	aj = p
	i = h
	j = n
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	al = aj
s:
	bs = m.G1
	aI = 0
	if base.B2i32(bs == aI)|base.B2i32(o == aI) != 0 {
		goto t
	}
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	y = al
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	f = d
	am = y
	k = i
	W = j
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	ao = am
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	aN = ao
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	Y = f
	as = c
	at = aN
	Z = k
	au = W
G:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 2) != 0 {
		goto H
	}
	a1 = e
I:
	A = Y
	B = as
	C = at
	s = a1
	D = Z
	E = au
b:
	cf = m.G1
	if cf == 0 {
		goto J
	}
	t = A
	F = B
	G = C
	H = s
	I = D
	J = E
e:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 3) != 0 {
		goto K
	}
L:
	ci = m.G1
	if ci == 0 {
		goto M
	}
	ab = t
	K = F
	ac = G
	ad = H
	ae = I
	af = J
f:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(o == 4) != 0 {
		goto N
	}
O:
	cl = m.G1
	if cl == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	d = a7
	c = a8
	aw = a9
	ax = bc
	ay = ba
	n = bb
	goto k
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = S
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = P
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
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
	o = bj
	goto m
n:
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	w = d + 4
c:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if T == 0 {
		goto Q
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if bl&8220 != 0 {
		goto R
	}
	aB = T
S:
	ah = aB
T:
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	x = c + 4
d:
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U == 0 {
		goto U
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bn&8220 != 0 {
		goto V
	}
	aE = U
W:
	aF = aE
X:
	p = ah
	e = 0
	h = base.B2i32(aF != ah)
	goto o
g:
	switch d {
	case 0:
		w = 20116836
		goto c
	default:
	case 2:
		goto Y
	case 6:
		goto Z
	}
	if d&1 != 0 {
		goto aa
	}
	az = 20118364
ab:
	w = az
	goto c
Z:
	w = 20116832
	goto c
Y:
	w = 20116828
	goto c
aa:
	az = 20116764
	goto ab
Q:
	ah = 0
	goto T
R:
	aA = T
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if bm&8220 != 0 {
		aA = ag
		goto ac
	}
	aB = ag
	goto S
h:
	switch c {
	case 0:
		x = 20116836
		goto d
	default:
	case 2:
		goto ad
	case 6:
		goto ae
	}
	if c&1 != 0 {
		goto af
	}
	aC = 20118364
ag:
	x = aC
	goto d
ae:
	x = 20116832
	goto d
ad:
	x = 20116828
	goto d
af:
	aC = 20116764
	goto ag
U:
	aF = 0
	goto X
V:
	aD = U
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bo&8220 != 0 {
		aD = ai
		goto ah
	}
	aE = ai
	goto W
p:
	if h != 0 {
		A = d
		B = c
		C = p
		s = e
		D = h
		E = n
		goto b
	}
	if d == 0 {
		t = d
		F = c
		G = p
		H = e
		I = h
		J = n
		goto e
	}
	if d&3 != 0 {
		t = d
		F = c
		G = p
		H = e
		I = h
		J = n
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq&31 != 12 {
		t = d
		F = c
		G = p
		H = e
		I = h
		J = n
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	aj = aH
	i = aH
	j = aG
	goto q
r:
	V = aj
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 19467848 {
		y = V
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ak != 0 {
		V = ak
		goto ai
	}
	al = ak
	goto s
t:
	m.StepsLeft = b - 1
	Fn5019(m, i, 19467848)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		L = d
		N = c
		O = al
		P = e
		Q = i
		R = j
		S = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aJ = d + 20
	if j&1 == 0 {
		goto aj
	}
	z = aJ
ak:
	if c == 0 {
		ab = z
		K = c
		ac = y
		ad = e
		ae = i
		af = j
		goto f
	}
	if c&3 != 0 {
		ab = z
		K = c
		ac = y
		ad = e
		ae = i
		af = j
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&31 != 12 {
		ab = z
		K = c
		ac = y
		ad = e
		ae = i
		af = j
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	f = z
	am = aL
	k = aL
	W = aK
	goto y
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	z = bw
	goto ak
z:
	X = am
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 19467848 {
		aN = X
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if an != 0 {
		X = an
		goto al
	}
	ao = an
	goto A
B:
	m.StepsLeft = b - 1
	Fn5019(m, k, 19467848)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bA = m.G1
	if bA == aM {
		L = f
		N = c
		O = ao
		P = e
		Q = k
		R = W
		S = aM
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aO = c + 20
	if W&1 == 0 {
		goto am
	}
	g = aO
an:
	aP = 4
	q = f + aP
	r = g + aP
	ap = q
	aq = r
	aQ = 2496
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	aR = bE - bF
	if aR != 0 {
		aT = aR
		goto ap
	}
	ar = 1
	aS = aQ - ar
	if aS != 0 {
		ap = ap + ar
		aq = aq + ar
		aQ = aS
		goto ao
	}
	aT = 0
ap:
	if aT != 0 {
		A = f
		B = g
		C = q
		s = e
		D = k
		E = r
		goto b
	}
	aU = 2500
	bG = *(*int32)(unsafe.Add(a, uint32(g+aU)))
	bH = *(*int32)(unsafe.Add(a, uint32(f+aU)))
	if bG-r != bH-q {
		A = f
		B = g
		C = q
		s = e
		D = k
		E = r
		goto b
	}
	aV = 2504
	bI = *(*int32)(unsafe.Add(a, uint32(g+aV)))
	bJ = *(*int32)(unsafe.Add(a, uint32(f+aV)))
	if bI != bJ {
		A = f
		B = g
		C = q
		s = e
		D = k
		E = r
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = bL
	as = g
	at = q
	Z = bK
	au = r
	goto G
am:
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = bD
	goto an
H:
	bN = m.G1
	if bN == 2 {
		goto aq
	}
	aa = Z
	av = Y
ar:
	bU = m.G1
	bV = m.G1
	if bV == 2 {
		goto as
	}
	aX = 0
at:
	if base.B2i32(bU == 0)|base.B2i32(aX == 0) != 0 {
		goto au
	}
	aY = aa
av:
	b4 = m.G1
	if b4 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ce = m.G1
	if ce == 1 {
		L = Y
		N = as
		O = at
		P = e
		Q = Z
		R = au
		S = 2
		goto a
	}
	a1 = a0
	goto I
aq:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(aW)))
	bT = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aa = bS
	av = bT
	goto ar
ax:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = av
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	a0 = 0
	goto i
as:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aX = b1
	goto at
au:
	m.StepsLeft = b - 1
	b2 = Fn7512(m, aa, av)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ax
	}
	aY = b2
	goto av
aw:
	a0 = aY
	goto i
J:
	m.StepsLeft = b
	return s
K:
	m.StepsLeft = b - 1
	Fn5020(m, t, 16918019)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		L = t
		N = F
		O = G
		P = H
		Q = I
		R = J
		S = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn5020(m, K, 16918019)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		L = ab
		N = K
		O = ac
		P = ad
		Q = ae
		R = af
		S = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8754(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a9, ba, bb, bc, bd, v, be, bf, bg, bh, c, w, P, aj, bi int32
	var bj, bk, bl, bm, bn, bo, e, bp, bq, ak, p, br, al, bs, bt, d int32
	var bu, bv, n, bw, bx, by, bz, am, bA, o, bB, an, bC, Q, ao, bD int32
	var bE, bF, bG, bH, ap, bI, bJ, x, aq, bK, bL, bM, bN, bO, bP, bQ int32
	var ar, bR, bS, y, z, bT, as, bU, bV, at, bW, bX, bY, bZ, b0, b1 int32
	var b2, au, b3, b4, b5, av, aw, b6, R, b7, A, b8, b9, ca, S, cb int32
	var ax, ay, B, q, j, az, cc, cd, T, ce, cf, cg, ch, ci, U, cj int32
	var ck, cl, r, aA, aB, cm, cn, co, cp, cq, cr, cs, aC, ct, aD, cu int32
	var C, D, cv, aE, V, cw, cx, k, cy, W, aF, cz, aG, aH, cA, cB int32
	var cC, cD, cE, cF, X, cG, cH, cI, aI, cJ, aJ, s, cK, aK, t, aL int32
	var cL, aM, cM, Y, cN, cO, cP, cQ, cR, Z, cS, cT, cU, u, aN, aO int32
	var cV, cW, cX, cY, cZ, c0, c1, aP, c2, aQ, c3, E, F, c4, aR, aa int32
	var c5, c6, l, c7, ab, aS, c8, aT, aU, c9, da, db, dc, dd, de, ac int32
	var df, dg, dh, aV, di, aW, G, dj, aX, dk, dl, dm, dn, do, aY, dp int32
	var dq, H, aZ, dr, ds, dt, du, dv, dw, dx, a0, dy, dz, I, J, dA int32
	var a1, dB, dC, a2, dD, dE, dF, dG, dH, dI, dJ, a3, dK, dL, dM, a4 int32
	var dN, a5, ad, a6, a7, dO, a8, ae, af, dP, dQ, K, dR, dS, dT, ag int32
	var L, ah, dU, dV, ai, dW, dX, dY, f, g, h, i, dZ, d0, d1, d2 int32
	var d3, d4, N, d5, d6, d7 int32
	O = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	c = l0
	w = l1
	P = O
	aj = O
h:
	bi = m.G1
	if bi == 2 {
		goto i
	}
	e = O
j:
	bp = m.G1
	if bp == 0 {
		goto k
	}
	p = aj
l:
	br = m.G1
	al = 0
	if base.B2i32(br == al)|base.B2i32(e == al) != 0 {
		goto m
	}
	d = w
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	n = P
p:
	bw = m.G1
	if bw == 0 {
		goto q
	}
	o = n
r:
	bB = m.G1
	an = 0
	if o&base.B2i32(bB == an) == an {
		goto s
	}
	A = c
t:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	S = A
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	B = S
	q = d
	j = o
x:
	az = 1
	cc = m.G1
	if cc|j == 0 {
		s = q<<(uint(az)%32) | az
		goto y
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	aJ = q
A:
	s = aJ
y:
	cK = m.G1
	if cK != 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B+4)))
	t = aK
	aL = base.B2i32(aK+1073741824 < 0)
C:
	cL = m.G1
	if aL|cL == 0 {
		goto D
	}
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
	aW = t
F:
	G = aW
G:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 5) != 0 {
		goto H
	}
	a5 = G
I:
	ad = a5
	a6 = s
	a7 = j
J:
	dO = m.G1
	if dO == 0 {
		goto K
	}
	a8 = ad
	ae = a6
	af = a7
L:
	dP = m.G1
	if dP == 0 {
		goto M
	}
	K = a8
N:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	dT = m.G1
	if dT == 0 {
		goto Q
	}
	ag = K
	L = ae
	ah = af
b:
	dU = m.G1
	if dU == 0 {
		goto R
	}
	ai = ag
S:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 7) != 0 {
		goto T
	}
U:
	dY = m.G1
	if dY == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = be
	w = bh
	P = bf
	aj = bg
	goto h
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = i
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = p
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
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
	e = bo
	goto j
k:
	bq = m.G0
	ak = bq - 16
	m.G0 = ak
	p = ak
	goto l
m:
	m.StepsLeft = b - 1
	bs = Fn8661(m, c, w)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = c
		g = w
		h = P
		i = 0
		goto a
	}
	d = bs
	goto n
o:
	bv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	n = base.B2i32(bv == 0)
	goto p
q:
	if n != 0 {
		a8 = c
		ae = d
		af = n
		goto L
	}
	if d < 0 {
		ag = c
		L = d
		ah = n
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bx <= d {
		ag = c
		L = d
		ah = n
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if by&32 != 0 {
		goto W
	}
	am = c + 36
X:
	bA = *(*int32)(unsafe.Add(a, uint32(am+d<<2)))
	o = base.B2i32(0 <= bA)
	goto r
W:
	bz = *(*int32)(unsafe.Add(a, uint32(c+44)))
	am = bz
	goto X
s:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 1) != 0 {
		goto Y
	}
	R = c
Z:
	b7 = m.G1
	if b7 == 0 {
		ad = R
		a6 = d
		a7 = o
		goto J
	}
	A = R
	goto t
Y:
	Q = 2
	ao = 0
	bD = m.G1
	if bD == Q {
		goto aa
	}
	x = Q
	aq = ao
ab:
	bK = m.G1
	if bK == 2 {
		goto ac
	}
	ar = ao
ad:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
	z = aq
af:
	bT = m.G1
	as = 0
	if base.B2i32(bT == as)|base.B2i32(ar == as) != 0 {
		goto ag
	}
	at = x
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = 1
	b6 = m.G1
	if b6 == aw {
		f = c
		g = d
		h = o
		i = aw
		goto a
	}
	R = av
	goto Z
aa:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	x = bI
	aq = bJ
	goto ab
aj:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(au))) = x
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = z
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	av = 0
	goto c
ac:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ar = bQ
	goto ad
ae:
	bS = m.G0
	y = bS - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	z = y
	goto af
ag:
	m.StepsLeft = b - 1
	bU = Fn3909(m, 2, z)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto aj
	}
	at = bU
	goto ah
ai:
	m.G0 = z + 16
	av = at
	goto c
u:
	m.StepsLeft = b - 1
	b9 = Fn8780(m, A)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		f = A
		g = d
		h = o
		i = 2
		goto a
	}
	S = b9
	goto v
w:
	ax = d<<3 + S
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	B = ax
	q = ay
	j = base.B2i32(ay+1073741824 < 0)
	goto x
z:
	T = 0
	ce = m.G1
	if ce == 2 {
		goto ak
	}
	r = q
	aA = T
	aB = T
al:
	cm = m.G1
	if cm == 2 {
		goto am
	}
	aC = T
an:
	ct = m.G1
	if ct == 0 {
		goto ao
	}
	C = aA
	D = aB
ap:
	cv = m.G1
	aE = 0
	if base.B2i32(cv == aE)|base.B2i32(aC == aE) != 0 {
		goto aq
	}
	k = C
ar:
	cy = m.G1
	if cy == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = m.G1
	if cJ == 1 {
		f = B
		g = q
		h = j
		i = 3
		goto a
	}
	aJ = aI
	goto A
ak:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	r = cj
	aA = ck
	aB = cl
	goto al
at:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(X))) = r
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = D
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aI = 0
	goto d
am:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aC = cs
	goto an
ao:
	aD = r >> 31
	cu = *(*int32)(unsafe.Add(a, _consts[2]))
	C = cu
	D = aD ^ r - aD
	goto ap
aq:
	V = 1
	m.StepsLeft = b - 1
	cw = Fn4117(m, C, V, V)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == V {
		goto at
	}
	k = cw
	goto ar
as:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if W&16384 != 0 {
		goto au
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = D
	aG = W
	aH = 1
av:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aH
	if r < 0 {
		goto aw
	}
ax:
	aI = k
	goto d
au:
	aF = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	aG = aF
	aH = D
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(k))) = aG & -8193
	goto ax
B:
	t = B
	aL = j
	goto C
D:
	aM = 1
	G = t<<(uint(aM)%32) | aM
	goto G
E:
	Y = 0
	cN = m.G1
	if cN == 2 {
		goto ay
	}
	u = t
	aN = Y
	aO = Y
az:
	cV = m.G1
	if cV == 2 {
		goto aA
	}
	aP = Y
aB:
	c2 = m.G1
	if c2 == 0 {
		goto aC
	}
	E = aN
	F = aO
aD:
	c4 = m.G1
	aR = 0
	if base.B2i32(c4 == aR)|base.B2i32(aP == aR) != 0 {
		goto aE
	}
	l = E
aF:
	c7 = m.G1
	if c7 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	di = m.G1
	if di == 1 {
		f = t
		g = s
		h = j
		i = 4
		goto a
	}
	aW = aV
	goto F
ay:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	cT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	u = cS
	aN = cT
	aO = cU
	goto az
aH:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = u
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = F
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	aV = 0
	goto e
aA:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aP = c1
	goto aB
aC:
	aQ = u >> 31
	c3 = *(*int32)(unsafe.Add(a, _consts[2]))
	E = c3
	F = aQ ^ u - aQ
	goto aD
aE:
	aa = 1
	m.StepsLeft = b - 1
	c5 = Fn4117(m, E, aa, aa)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == aa {
		goto aH
	}
	l = c5
	goto aF
aG:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if ab&16384 != 0 {
		goto aI
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = F
	aT = ab
	aU = 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aU
	if u < 0 {
		goto aK
	}
aL:
	aV = l
	goto e
aI:
	aS = ab&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	aT = aS
	aU = F
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(l))) = aT & -8193
	goto aL
H:
	aX = 0
	dk = m.G1
	if dk == 2 {
		goto aM
	}
	H = G
	aZ = aX
aN:
	dr = m.G1
	if dr == 2 {
		goto aO
	}
	a0 = aX
aP:
	dy = m.G1
	if dy == 0 {
		goto aQ
	}
	J = aZ
aR:
	dA = m.G1
	a1 = 0
	if base.B2i32(dA == a1)|base.B2i32(a0 == a1) != 0 {
		goto aS
	}
	a2 = H
aT:
	dD = m.G1
	if dD == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dN = m.G1
	if dN == 1 {
		f = G
		g = s
		h = j
		i = 5
		goto a
	}
	a5 = a4
	goto I
aM:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 8
	do = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(aY)))
	dq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	H = dp
	aZ = dq
	goto aN
aV:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = H
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = J
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	a4 = 0
	goto f
aO:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a0 = dx
	goto aP
aQ:
	dz = m.G0
	I = dz - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	J = I
	goto aR
aS:
	m.StepsLeft = b - 1
	dB = Fn3909(m, 2, J)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aV
	}
	a2 = dB
	goto aT
aU:
	m.G0 = J + 16
	a4 = a2
	goto f
K:
	m.G0 = p + 16
	m.StepsLeft = b
	return ad
M:
	dQ = *(*int32)(unsafe.Add(a, _consts[18]))
	K = dQ
	goto N
O:
	m.StepsLeft = b - 1
	Fn4979(m, K, 16911137, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		f = K
		g = ae
		h = af
		i = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	dV = *(*int32)(unsafe.Add(a, _consts[39]))
	ai = dV
	goto S
T:
	m.StepsLeft = b - 1
	Fn4979(m, ai, 16810217, p)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		f = ai
		g = L
		h = ah
		i = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, g, i, k, e, u, L, N, O, P, v, Q, aL, aM, aN int32
	var aO, aP, aQ, aR, w, aS, aT, x, y, R, S, aU, aV, T, aW, aX int32
	var z, U, aY, aZ, l, n, o, h, p, A, a0, V, a1, a2, j, a3 int32
	var B, a4, W, C, q, D, X, r, E, Y, Z, a5, a6, a7, F, s int32
	var G, a8, a9, aa, ba, bb, t, H, ab, bc, ac, ad, ae, bd, be, I int32
	var af, ag, ah, J, ai, aj, ak, bf, al, K, bg, am, an, ao, ap, aq int32
	var ar, as, at, au, bh, bi, bj, bk, bl, bm, d, bn, bo, bp int32
	_ = a9
	f = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	g = l0
	i = l1
	k = l2
	e = l3
	u = l4
	L = f
	N = f
	O = f
	P = f
	v = f
	Q = f
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	w = f
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	l = u
	n = L
	o = N
	h = O
	p = P
	A = Q
l:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(w == V) != 0 {
		goto m
	}
	j = l
n:
	a3 = m.G1
	if a3 != 0 {
		goto o
	}
	B = base.B2i32(0 <= j)
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	W = B
	C = k
	q = o
	D = p
r:
	X = g
	r = W
	E = j
	Y = n
	Z = v
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	F = X
	s = Y
	G = Z
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(w == 1) != 0 {
		goto v
	}
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	ak = s
y:
	bf = m.G1
	if bf != 0 {
		goto z
	}
	al = 0
A:
	K = al
a:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 44
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aA
	i = aK
	k = aB
	e = aC
	u = aD
	L = aE
	N = aF
	O = aG
	P = aH
	v = aI
	Q = aJ
	goto h
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = au
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 44
	m.StepsLeft = b
	return 0
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	w = aR
	goto j
k:
	aT = m.G0
	x = aT - 288
	m.G0 = x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	R = g + 24
	S = y + R
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aU == 0 {
		goto C
	}
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(e+40)))
	l = u & -1073741825
	n = 0
	o = x + 16
	h = x
	p = aZ
	A = R
	goto l
C:
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aV)
	T = base.I32_extend8_s(y)
	if T < 0 {
		z = 4
		goto c
	}
	if T != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aW <= 1 {
		goto d
	}
	z = 20
c:
	U = g + 20
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = z + aY
	goto D
d:
	aX = int32(*(*int16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[84]))))
	z = aX
	goto c
m:
	m.StepsLeft = b - 1
	a1 = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, i, k, o, e)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		am = g
		an = i
		ao = k
		ap = l
		aq = n
		ar = o
		as = p
		at = v
		au = 0
		goto b
	}
	j = a1
	goto n
o:
	B = i
	goto p
q:
	if B == 0 {
		goto E
	}
	if j == 0 {
		K = n
		goto a
	}
	W = h + 16 | 8
	C = e + 28
	q = g + 20
	D = e + 12
	goto r
E:
	K = j
	goto a
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	F = a7
	s = h + 9
	G = a6
	goto u
v:
	m.StepsLeft = b - 1
	a9 = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, F, s, e)
	a = m.M
	b = m.StepsLeft
	aa = 1
	ba = m.G1
	if ba == aa {
		am = F
		an = r
		ao = C
		ap = E
		aq = s
		ar = q
		as = D
		at = G
		au = aa
		goto b
	}
	goto w
x:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	H = A + t
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ab == 0 {
		goto F
	}
	ah = t
	J = H
	ai = ab
G:
	aj = E - 1
	if aj != 0 {
		X = ah
		r = r + 20
		E = aj
		Y = J
		Z = ai
		goto s
	}
	ak = J
	goto y
F:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bc)
	ac = base.I32_extend8_s(t)
	ad = 0
	ae = base.B2i32(ad <= ac)
	if ae == ad {
		I = 4
		goto e
	}
	if ac != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if bd <= 1 {
		goto f
	}
	I = 20
e:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = I + af
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	ah = ag
	J = af
	ai = ae
	goto G
f:
	be = int32(*(*int16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[84]))))
	I = be
	goto e
z:
	al = ak
	goto A
B:
	m.G0 = h + 288
	m.StepsLeft = b
	return K
}
func Fn8858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, av, aw, ax, ay, az, d, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, k, q, K, S, g, h, T, U, V, W, aK, aL, aM, aN, aO int32
	var aP, aQ, l, aR, aS, X, c, Y, Z, i, aa, ab, aT, ac, aU, C int32
	var j, r, aV, ad, ae, aW, aX, D, aY, E, aZ, L, a0, a1, s, a2 int32
	var N, O, a3, a4, F, af, t, f, ag, ah, ai, a5, aj, ak, a6, a7 int32
	var G, H, n, a8, al, a9, ba, I, bb, bc, bd, J, u, be, am, bf int32
	var bg, v, bh, an, P, ao, ap, aq, ar, Q, as, at, bi, R, bj, bk int32
	var bl, au, o, bm, w, x, y, z, A, B, bn, bo, bp, bq, br, bs int32
	var e, bt, bu, bv int32
	p = 0
	av = m.G1
	if av == 2 {
		goto c
	}
	k = l0
	q = l1
	K = l2
	S = l3
	g = l4
	h = l5
	T = p
	U = p
	V = p
	W = p
d:
	aK = m.G1
	if aK == 2 {
		goto e
	}
	l = p
f:
	aR = m.G1
	if aR == 0 {
		goto g
	}
	c = S
	Y = U
h:
	Z = T
	i = Y
	aa = V
	ab = W
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto j
	}
	C = Z
	j = aa
	r = ab
k:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(l == ad) != 0 {
		goto l
	}
	D = C
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	E = D
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	s = E
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	O = i
s:
	a3 = m.G1
	a4 = m.G1
	if a4 != 0 {
		goto t
	}
	F = base.B2i32(k <= 0)
u:
	if F != 0 {
		goto v
	}
	af = 1
w:
	if af != 0 {
		goto x
	}
	aq = k
	ar = q
	Q = F
	as = O
	at = j
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	R = aq
A:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(l == 4) != 0 {
		goto B
	}
	au = Q
C:
	o = au
a:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 40
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aA
	q = aJ
	K = aB
	S = aC
	g = aD
	h = aE
	T = aF
	U = aG
	V = aH
	W = aI
	goto d
b:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = B
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = r
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 40
	m.StepsLeft = b
	return 0
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	l = aQ
	goto f
g:
	aS = m.G0
	X = aS - 16
	m.G0 = X
	c = X
	Y = -208
	goto h
j:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	C = c + 8
	j = ac
	r = aU
	goto k
l:
	ae = 1
	m.StepsLeft = b - 1
	aW = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, C, ae, h)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == ae {
		w = k
		x = q
		y = C
		z = i
		A = j
		B = 0
		goto b
	}
	D = aW
	goto m
n:
	if D != 0 {
		o = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	E = c + 8
	goto o
p:
	L = 1
	m.StepsLeft = b - 1
	a0 = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, E, L, h)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == L {
		w = k
		x = q
		y = E
		z = i
		A = j
		B = L
		goto b
	}
	s = a0
	goto q
r:
	if s != 0 {
		o = s
		goto a
	}
	N = i + 8
	if N != 0 {
		Z = s
		i = N
		aa = j
		ab = r
		goto i
	}
	O = N
	goto s
t:
	F = s
	goto u
v:
	af = a3
	goto w
x:
	t = k
	f = q
	ag = F
	ah = O
	ai = j
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto F
	}
	G = ag
	H = ah
	n = ai
G:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	I = G
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	J = I
	u = H
K:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
	v = J
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	ao = t
	ap = f
O:
	aq = ao
	ar = ap
	Q = v
	as = u
	at = n
	goto y
F:
	aj = 4
	ak = f + aj
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	G = a7
	H = ak
	n = c + aj
	goto G
H:
	al = 1
	m.StepsLeft = b - 1
	a9 = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, n, al, h)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == al {
		w = t
		x = f
		y = G
		z = H
		A = n
		B = 2
		goto b
	}
	I = a9
	goto I
J:
	if I != 0 {
		o = I
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	J = bd
	u = c + 4
	goto K
L:
	am = 1
	m.StepsLeft = b - 1
	bf = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, u, am, h)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == am {
		w = t
		x = f
		y = J
		z = u
		A = n
		B = 3
		goto b
	}
	v = bf
	goto M
N:
	if v != 0 {
		o = v
		goto a
	}
	an = f + 8
	P = t - 1
	if P != 0 {
		t = P
		f = an
		ag = v
		ah = u
		ai = n
		goto E
	}
	ao = P
	ap = an
	goto O
z:
	if K != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 493921239155
		R = c + 8
		goto A
	}
	o = 0
	goto a
B:
	m.StepsLeft = b - 1
	bk = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, 223, R, 2, h)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		w = R
		x = ar
		y = Q
		z = as
		A = at
		B = 4
		goto b
	}
	au = bk
	goto C
D:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
}
func Fn9238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bl, bm, bn, bo, bp, f, bq, br, bs, bt, bu, bv, bw, G, j int32
	var g, ag, ah, ai, aj, bx, by, bz, bA, bB, bC, bD, q, bE, bF, ak int32
	var bG, al, bH, am, H, k, an, bI, l, bJ, I, ao, ap, bK, d, aq int32
	var ar, as, at, r, c, J, s, bL, K, bM, au, av, bN, bO, bP, bQ int32
	var bR, aw, bS, bT, L, t, bU, bV, bW, bX, bY, bZ, b0, ax, b1, b2 int32
	var ay, b3, az, b4, b5, b6, b7, b8, b9, ca, cb, aA, cc, cd, ce, cf int32
	var cg, aB, ch, aC, aD, n, u, v, ci, w, cj, aE, ck, cl, cm, cn int32
	var co, cp, cq, N, cr, cs, ct, cu, cv, cw, cx, aF, cy, aG, cz, x int32
	var aH, cA, cB, cC, aI, cD, cE, O, cF, aJ, aK, aL, aM, aN, cG, cH int32
	var cI, cJ, cK, cL, aO, cM, cN, cO, cP, cQ, aP, aQ, cR, P, cS, aR int32
	var cT, aS, aT, aU, aV, y, cU, Q, R, aW, cV, cW, S, cX, T, cY int32
	var o, cZ, c0, c1, c2, c3, z, c4, c5, c6, c7, A, aX, aY, aZ, c8 int32
	var c9, da, db, dc, dd, de, a0, df, dg, U, a1, a2, a3, a4, a5, dh int32
	var B, di, a6, C, a7, D, dj, a8, dk, a9, ba, bb, bc, bd, dl, V int32
	var W, dm, be, X, dn, do, dp, dq, dr, ds, dt, du, E, dv, dw, dx int32
	var dy, dz, dA, bf, dB, Y, dC, dD, dE, dF, p, bg, dG, dH, dI, Z int32
	var bh, dJ, e, dK, bi, dL, dM, aa, dN, bj, dO, dP, bk, F, dQ, ab int32
	var ac, ad, ae, af, dR, dS, dT, dU, dV, dW, h, dX, dY, dZ int32
	_ = bJ
	i = 0
	bl = m.G1
	if bl == 2 {
		goto p
	}
	G = l0
	j = l1
	g = l2
	ag = i
	ah = i
	ai = i
	aj = i
q:
	bx = m.G1
	if bx == 2 {
		goto r
	}
	q = i
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	am = ag
	H = ah
	k = aj
	an = i
u:
	bI = m.G1
	if bI == 0 {
		goto e
	}
	r = G
	c = am
	J = H
	s = ai
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	K = J
x:
	bM = m.G1
	au = 0
	if base.B2i32(bM == au)|base.B2i32(q == au) != 0 {
		goto y
	}
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	aB = K
B:
	ch = m.G1
	if ch == 0 {
		goto C
	}
	n = r
	u = aB
	v = s
D:
	ci = m.G1
	if ci == 0 {
		goto E
	}
	w = g
F:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(q == 1) != 0 {
		goto G
	}
	P = n
H:
	cS = m.G1
	if cS == 0 {
		goto I
	}
	aS = P
	aT = u
J:
	aU = aS
	aV = w
	y = aT
K:
	cU = m.G1
	if cU == 0 {
		goto L
	}
	R = aU
	aW = v
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	S = R
O:
	cX = m.G1
	if cX == 0 {
		goto P
	}
	T = S
Q:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(q == 2) != 0 {
		goto R
	}
f:
	dz = m.G1
	if dz == 0 {
		goto S
	}
a:
	dP = m.G1
	if dP != 0 {
		goto T
	}
	bk = c
U:
	F = bk
b:
	dQ = m.G1
	if dQ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 28
	bp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = bq
	j = bw
	g = br
	ag = bs
	ah = bt
	ai = bu
	aj = bv
	goto q
c:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = af
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 28
	m.StepsLeft = b
	return 0
r:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	q = bD
	goto s
t:
	bF = m.G0
	ak = bF - 16
	m.G0 = ak
	bG = *(*int32)(unsafe.Add(a, _consts[87]))
	al = j - bG
	bH = base.I32_div_s(al, int32(20))
	am = al
	H = 0
	k = ak
	an = bH
	goto u
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, _consts[88]))
	if 524286 < uint32(l) {
		F = H
		goto b
	}
	bJ = 20118016
	I = *(*int32)(unsafe.Add(a, _consts[88]))
	if I == l {
		goto W
	}
	ao = I
X:
	*(*int32)(unsafe.Add(a, _consts[88])) = ao
	if l != I {
		goto e
	}
	ap = 0
	bK = *(*int32)(unsafe.Add(a, _consts[87]))
	d = bK + l*20
	if d == ap {
		F = ap
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d+18))) = uint8(g)
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(d+4))) = G
	*(*int32)(unsafe.Add(a, uint32(d+12))) = an
	ar = 17
	as = d + ar
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j+ar))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	r = base.B2i32(uint32(g-1) < 2)
	c = d
	J = as
	s = at
	goto v
W:
	ao = l + 1
	goto X
w:
	if r != 0 {
		aB = J
		goto B
	}
	if g != 0 {
		F = c
		goto b
	}
	K = c
	goto x
y:
	av = 0
	bN = m.G1
	if bN == 2 {
		goto Y
	}
	L = 16883741
	t = av
Z:
	bU = m.G1
	if bU == 2 {
		goto aa
	}
	ax = av
ab:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
ad:
	b3 = m.G1
	az = 0
	if base.B2i32(b3 == az)|base.B2i32(ax == az) != 0 {
		goto ae
	}
af:
	b5 = m.G1
	if b5 == 0 {
		goto ag
	}
ah:
	cf = m.G1
	if cf == 1 {
		ab = r
		ac = g
		ad = K
		ae = s
		af = 0
		goto c
	}
	goto z
Y:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	bT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	L = bS
	t = bT
	goto Z
ai:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = L
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = t
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	goto ah
aa:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ax = b0
	goto ab
ac:
	b2 = m.G0
	ay = b2 - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = t
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5007(m, L, t)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	aD = s & 255
	n = base.B2i32(uint32(aC) < uint32(aD))
	u = aC
	v = aD
	goto D
E:
	if n != 0 {
		aU = n
		aV = g
		y = u
		goto K
	}
	w = c + 17
	goto F
G:
	aE = 0
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	N = v
ak:
	cr = m.G1
	if cr == 2 {
		goto al
	}
	aF = aE
am:
	cy = m.G1
	if cy != 0 {
		goto an
	}
	aG = N<<2 + 16
	m.StepsLeft = b - 1
	cz = Fn5695(m, aG)
	a = m.M
	b = m.StepsLeft
	x = aG
	aH = cz
ao:
	cA = m.G1
	if aH|cA == 0 {
		goto ap
	}
	cC = m.G1
	aI = 0
	if base.B2i32(cC == aI)|base.B2i32(aF == aI) != 0 {
		goto aq
	}
	O = x
ar:
	cF = m.G1
	if cF != 0 {
		goto as
	}
	aJ = int32(uint32(O-12) >> 2)
	aK = 127
	if uint32(aJ) < uint32(aK) {
		goto at
	}
	aL = aK
au:
	aM = aL
av:
	aN = aM
aw:
	cG = m.G1
	if cG == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = 1
	cR = m.G1
	if cR == aQ {
		ab = n
		ac = w
		ad = u
		ae = v
		af = aQ
		goto c
	}
	P = aP
	goto H
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	N = cq
	goto ak
ay:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aO
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = x
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + aO
	aP = 0
	goto g
al:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aF = cx
	goto am
an:
	x = N
	aH = aE
	goto ao
ap:
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	aN = cB
	goto aw
aq:
	m.StepsLeft = b - 1
	cD = Fn5694(m, x)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ay
	}
	O = cD
	goto ar
as:
	aM = O
	goto av
at:
	aL = aJ
	goto au
ax:
	aP = aN & 255
	goto g
I:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(P)
	aR = j + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = aR
	aT = cT
	goto J
L:
	Q = y + 1
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(Q)
	R = base.B2i32(uint32(Q&255) < 11)
	aW = Q
	goto M
N:
	if R != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[6]))
	S = cW
	goto O
P:
	if S != 0 {
		goto f
	}
	T = k + 12
	goto Q
R:
	o = 0
	cZ = m.G1
	if cZ == 2 {
		goto az
	}
	A = T
	aX = o
	aY = o
	aZ = o
aA:
	c8 = m.G1
	if c8 == 2 {
		goto aB
	}
	a0 = o
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
	a6 = o
	C = aX
	a7 = aY
	D = aZ
aE:
	dj = m.G1
	if dj == 0 {
		goto aF
	}
	W = a7
aG:
	dm = m.G1
	be = 0
	if base.B2i32(dm == be)|base.B2i32(a0 == be) != 0 {
		goto aH
	}
h:
	do = m.G1
	if do == 0 {
		goto aI
	}
i:
	dy = m.G1
	if dy == 1 {
		ab = T
		ac = aV
		ad = y
		ae = aW
		af = 2
		goto c
	}
	goto f
az:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = c4
	aX = c7
	aY = c5
	aZ = c6
	goto aA
aJ:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = X
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(E))) = A
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	goto i
aB:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a0 = de
	goto aC
aD:
	dg = m.G0
	U = dg - 16
	m.G0 = U
	a1 = *(*int32)(unsafe.Add(a, _consts[52]))
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a2 != 0 {
		B = a2
		goto j
	}
	m.StepsLeft = b - 1
	a3 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a3
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	if a5 == a4 {
		B = a4
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	B = dh
j:
	di = *(*int32)(unsafe.Add(a, uint32(a1+44)))
	a6 = base.B2i32(B != di)
	C = U
	a7 = B
	D = a1
	goto aE
aF:
	if a6 == 0 {
		goto aK
	}
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	if ba != 0 {
		V = ba
		goto k
	}
	m.StepsLeft = b - 1
	bb = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bb
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(bb+28)))
	if bd == bc {
		V = bc
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	V = dl
k:
	W = V
	goto aG
aK:
	a8 = D + 48
	dk = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = dk + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	goto h
aH:
	X = 0
	m.StepsLeft = b - 1
	Fn11375(m, W, D, X, X, A)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto aJ
	}
	goto h
aI:
	m.G0 = C + 16
	goto i
S:
	dA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dA != 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bf == 524287 {
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	Y = Fn9255(m, dB+bf&524287*20)
	a = m.M
	b = m.StepsLeft
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	if dC == 1 {
		goto aL
	}
	if Y == 0 {
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, _consts[90]))
	Z = Y - dH
n:
	bh = Z>>4 + 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bh
	if bh == 0 {
		goto d
	}
l:
	dJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if dJ != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	dK = *(*int32)(unsafe.Add(a, uint32(e+184)))
	bi = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if dK != bi {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e+188)))
	dM = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if dL != dM {
		goto o
	}
	m.StepsLeft = b - 1
	Fn9990(m, e, bi)
	a = m.M
	b = m.StepsLeft
o:
	aa = e + 48
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	bj = dN - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bj
	dO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dO == 0 {
		goto aM
	}
aN:
	goto a
d:
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	goto d
aO:
	dI = *(*int32)(unsafe.Add(a, _consts[90]))
	Z = p - dI
	goto n
aL:
	dD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dE = *(*int32)(unsafe.Add(a, _consts[87]))
	dF = base.I32_div_s(c-dE, int32(20))
	m.StepsLeft = b - 1
	p = Fn9256(m, Y, dD, dF)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bg&67108864 == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = bg & -67108865
	dG = *(*int32)(unsafe.Add(a, _consts[90]))
	Z = p - dG
	goto n
aM:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto aN
T:
	bk = y
	goto U
V:
	m.G0 = k + 16
	m.StepsLeft = b
	return F
}
func Fn9493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a9, ba, bb, bc, bd, j, be, bf, bg, bh, bi, bj, bk, z, e int32
	var c, as, at, A, E, bl, bm, bn, bo, bp, bq, br, k, bs, bt, au int32
	var bu, B, h, bv, av, bw, aw, bx, by, Q, bz, d, bA, F, n, bB int32
	var R, ax, bC, ay, S, az, bD, bE, C, T, bF, U, bG, bH, bI, bJ int32
	var bK, aA, bL, bM, o, aB, bN, bO, bP, bQ, bR, bS, bT, V, bU, aC int32
	var G, aD, bV, H, bW, aE, bX, bY, W, bZ, D, aF, b0, b1, X, b2 int32
	var b3, aG, b4, aH, b5, aI, aJ, aK, b6, b7, b8, b9, ca, cb, aL, cc int32
	var cd, ce, Y, aM, cf, I, cg, aN, Z, aa, ch, aO, J, ab, ac, ci int32
	var cj, aP, aQ, K, ad, f, g, i, ck, aR, ae, af, cl, L, cm, aS int32
	var cn, co, aT, cp, aU, aV, cq, aW, aX, p, q, cr, cs, ct, N, cu int32
	var cv, cw, aY, ag, aZ, a0, a1, a2, a3, cx, O, ah, ai, aj, ak, al int32
	var cy, a4, cz, cA, cB, cC, cD, am, cE, cF, cG, P, an, ao, cH, cI int32
	var cJ, cK, cL, cM, cN, ap, cO, a5, cP, cQ, aq, cR, a6, cS, cT, a7 int32
	var a8, cU, cV, cW, cX, cY, cZ, ar, c0, c1, c2, c3, c4, r, s, t int32
	var u, v, w, x, c5, c6, c7, c8, c9, da, l, db, dc, dd int32
	y = 0
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	z = l0
	e = l1
	c = l2
	as = y
	at = y
	A = y
	E = y
i:
	bl = m.G1
	if bl == 2 {
		goto j
	}
	k = y
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	B = as
	h = at
m:
	bv = m.G1
	if B != 0 {
		goto n
	}
	av = 1
o:
	if av != 0 {
		goto p
	}
	d = z
q:
	bA = m.G1
	if bA == 0 {
		goto r
	}
	F = B
	n = E
s:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	C = F
	T = A
u:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	I = T
w:
	cg = m.G1
	if cg == 0 {
		goto x
	}
	Z = C
	aa = I
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	J = d
	ab = Z
	ac = aa
c:
	ci = m.G1
	if ci != 0 {
		goto A
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = base.B2i32(J == 1)
	aQ = cj
B:
	K = J
	ad = e
	f = ac
	g = aP
	i = aQ
d:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	ae = K
	af = ad
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	L = ae
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	aT = L
H:
	cp = m.G1
	if cp != 0 {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aU == 10 {
		goto J
	}
	aV = aU
K:
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = aV
	aX = cq
L:
	p = aW
	q = aX
M:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(k == 3) != 0 {
		goto N
	}
	N = c
O:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(k == 4) != 0 {
		goto P
	}
	aY = q
Q:
	ag = aY
	aZ = p
	a0 = N
	a1 = i
	a2 = f
	a3 = g
R:
	cx = m.G1
	if cx == 0 {
		goto S
	}
	O = ag
	ah = aZ
	ai = a0
	aj = a1
	ak = a2
	al = a3
e:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(k == 5) != 0 {
		goto T
	}
U:
	c4 = m.G1
	if c4 == 0 {
		goto V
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
	z = be
	e = bk
	c = bf
	as = bg
	at = bh
	A = bi
	E = bj
	goto i
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = x
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 28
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
	k = br
	goto k
l:
	bt = m.G0
	au = bt - 16
	m.G0 = au
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	B = base.B2i32(bu == c)
	h = au
	goto m
n:
	av = bv
	goto o
p:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(k == aw) != 0 {
		goto W
	}
	Q = z
X:
	bz = m.G1
	if bz == 0 {
		ag = Q
		aZ = e
		a0 = c
		a1 = B
		a2 = A
		a3 = E
		goto R
	}
	d = Q
	goto q
W:
	m.StepsLeft = b - 1
	bx = Fn7550(m, z, e, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		r = z
		s = e
		t = c
		u = B
		v = A
		w = E
		x = 0
		goto a
	}
	Q = bx
	goto X
r:
	F = base.B2i32(d <= 0)
	n = 1
	goto s
t:
	if F != 0 {
		Z = F
		aa = A
		goto y
	}
	R = 2
	ax = *(*int32)(unsafe.Add(a, uint32(d<<(uint(R)%32)+e-4)))
	bC = m.G0
	ay = 16
	S = bC - ay
	m.G0 = S
	m.StepsLeft = b - 1
	az = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = az
	bD = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	bE = Fn10718(m, bD)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + ay
	if bE == 0 {
		J = d
		ab = ax
		ac = R
		goto c
	}
	C = ax
	T = R
	goto u
v:
	U = 0
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	o = C
	aB = U
Z:
	bN = m.G1
	if bN == 2 {
		goto aa
	}
	V = U
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	G = aB
	aD = U
ad:
	bV = m.G1
	if bV == 0 {
		goto ae
	}
	H = G
af:
	bW = m.G1
	aE = 0
	if base.B2i32(bW == aE)|base.B2i32(V == aE) != 0 {
		goto ag
	}
	W = o
ah:
	bZ = m.G1
	if bZ == 0 {
		goto ai
	}
	D = W
	aF = H
aj:
	b0 = m.G1
	if b0 == 0 {
		goto ak
	}
	X = aF
al:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(V == 1) != 0 {
		goto am
	}
	aH = D
an:
	b5 = m.G1
	if b5 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = 1
	cf = m.G1
	if cf == aM {
		r = d
		s = e
		t = c
		u = C
		v = T
		w = n
		x = aM
		goto a
	}
	I = Y
	goto w
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 8
	bK = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aA)))
	bM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	o = bL
	aB = bM
	goto Z
f:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aK
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	Y = 0
	goto b
aa:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	V = bT
	goto ab
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	G = aC
	aD = aC & 32768
	goto ad
ae:
	if aD != 0 {
		D = o
		aF = G
		goto aj
	}
	H = int32(uint32(G)>>16) & 15
	goto af
ag:
	m.StepsLeft = b - 1
	bX = Fn5896(m, o, H)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aI = o
		aJ = H
		aK = 0
		goto f
	}
	W = bX
	goto ah
ai:
	Y = W
	goto b
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(D+28)))
	X = b1
	goto al
am:
	m.StepsLeft = b - 1
	b3 = Fn5896(m, D, X)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b4 = m.G1
	if b4 == aG {
		aI = D
		aJ = X
		aK = aG
		goto f
	}
	aH = b3
	goto an
ao:
	Y = aH
	goto b
x:
	aN = d - 1
	if aN != 0 {
		J = aN
		ab = C
		ac = I
		goto c
	}
	K = 0
	ad = e
	f = I
	g = n
	i = 10
	goto d
z:
	aO = base.B2i32(d < 0)
	if d < 0 {
		O = d
		ah = aO
		ai = c
		aj = Z
		ak = aa
		al = n
		goto e
	}
	K = 0
	ad = aO
	f = 2
	g = n
	i = 10
	goto d
A:
	aP = n
	aQ = ab
	goto B
C:
	aR = base.B2i32(g == 0)
	if g == 0 {
		O = K
		ah = aR
		ai = c
		aj = i
		ak = f
		al = g
		goto e
	}
	ae = base.B2i32(f != 2)
	af = aR
	goto D
E:
	if ae != 0 {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 13335873457953
		L = h + 8
		goto F
	}
	p = 1
	q = 10
	goto M
G:
	aS = 2
	m.StepsLeft = b - 1
	cn = Fn4395(m, f, L, 0, aS, h)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = L
		s = af
		t = c
		u = i
		v = f
		w = g
		x = aS
		goto a
	}
	aT = cn
	goto H
I:
	aW = af
	aX = aT
	goto L
J:
	aV = 1
	goto K
N:
	m.StepsLeft = b - 1
	cs = Fn9492(m, c, q, p)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = q
		s = p
		t = c
		u = i
		v = f
		w = g
		x = 3
		goto a
	}
	N = cs
	goto O
P:
	m.StepsLeft = b - 1
	cv = Fn9494(m, N, i, q, p)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		r = q
		s = p
		t = N
		u = i
		v = f
		w = g
		x = 4
		goto a
	}
	aY = cv
	goto Q
S:
	m.G0 = h + 16
	m.StepsLeft = b
	return ag
T:
	a4 = 0
	cz = m.G1
	if cz == 2 {
		goto ap
	}
	P = O
	an = a4
	ao = 1
aq:
	cH = m.G1
	if cH == 2 {
		goto ar
	}
	ap = a4
as:
	cO = m.G1
	a5 = 0
	if base.B2i32(cO == a5)|base.B2i32(ap == a5) != 0 {
		goto at
	}
	aq = P
au:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(ap == 1) != 0 {
		goto av
	}
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
ay:
	c3 = m.G1
	if c3 == 1 {
		r = O
		s = ah
		t = ai
		u = aj
		v = ak
		w = al
		x = 5
		goto a
	}
	goto U
ap:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	cF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(am)+8))
	P = cE
	an = cF
	ao = cG
	goto aq
g:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = a8
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ao
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	goto ay
ar:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ap = cN
	goto as
at:
	m.StepsLeft = b - 1
	cP = Fn10738(m, P, an, ao)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		a7 = P
		a8 = 0
		goto g
	}
	aq = cP
	goto au
av:
	m.StepsLeft = b - 1
	Fn5150(m, aq)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cS = m.G1
	if cS == a6 {
		a7 = aq
		a8 = a6
		goto g
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9637(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a8, a9, ba, bb, bc, v, bd, be, bf, bg, h, am, an, w, bh int32
	var bi, bj, bk, bl, bm, bn, x, bo, ao, bp, S, c, bq, ap, i, br int32
	var bs, bt, bu, bv, j, bw, bx, by, bz, bA, y, aq, ar, as, at, bB int32
	var bC, bD, bE, bF, bG, bH, z, bI, bJ, au, av, aw, T, bK, bL, k int32
	var l, n, A, bM, ax, B, bN, ay, bO, bP, o, bQ, az, e, aA, bR int32
	var aB, C, bS, bT, aC, bU, f, bV, U, bW, D, bX, bY, V, bZ, b0 int32
	var aD, b1, W, X, Y, Z, b2, b3, b4, b5, b6, b7, p, b8, b9, ca int32
	var aE, cb, E, cc, cd, aF, ce, d, cf, cg, aa, ch, ci, cj, ck, cl int32
	var cm, aG, cn, co, q, r, cp, cq, cr, cs, ct, cu, cv, ab, cw, aH int32
	var cx, aI, aJ, cy, cz, aK, cA, ac, cB, cC, ad, cD, cE, aL, cF, cG int32
	var aM, aN, aO, cH, cI, cJ, cK, cL, cM, aP, cN, cO, cP, cQ, cR, aQ int32
	var aR, cS, s, aS, cT, cU, t, aT, aU, F, G, aV, aW, aX, H, ae int32
	var I, J, af, g, aY, K, aZ, cV, cW, a0, a1, a2, L, a3, ag, ah int32
	var N, O, cX, P, cY, a4, cZ, c0, a5, c1, c2, a6, c3, c4, ai, a7 int32
	var aj, ak, al, c5, c6, c7, c8, c9, da, Q, db, dc, dd int32
	var de, df, dg, dh, R, di int64
	_ = cE
	u = 0
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	h = l0
	am = u
	an = u
	w = u
h:
	bh = m.G1
	if bh == 2 {
		goto i
	}
	x = u
j:
	bo = m.G1
	if bo == 0 {
		goto k
	}
	S = am
	c = an
l:
	bq = m.G1
	ap = 0
	if base.B2i32(bq == ap)|base.B2i32(x == ap) != 0 {
		goto m
	}
	E = S
n:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(x == 1) != 0 {
		goto o
	}
	d = w
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	aa = E
r:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(x == 2) != 0 {
		goto s
	}
t:
	cR = m.G1
	if cR == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	be = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = bd
	am = bg
	an = be
	w = bf
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = al
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ak
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	m.StepsLeft = b
	return 0
i:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	x = bn
	goto j
k:
	ao = h + 12
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	S = ao
	c = bp
	goto l
m:
	i = 0
	br = m.G1
	if br == 2 {
		goto v
	}
	y = c
	aq = i
	ar = i
	as = i
	at = i
w:
	bB = m.G1
	if bB == 2 {
		goto x
	}
	z = i
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	k = aq
	l = ar
	n = as
	A = at
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	B = y
C:
	bN = m.G1
	ay = 0
	if base.B2i32(bN == ay)|base.B2i32(z == ay) != 0 {
		goto D
	}
	o = k
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	e = B
	aA = o
G:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	C = aA
I:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(z == 1) != 0 {
		goto J
	}
	f = C
K:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	U = l
M:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(z == 2) != 0 {
		goto N
	}
	V = e
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
Q:
	aD = f
R:
	b1 = m.G1
	if b1 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		aj = S
		ak = w
		al = 0
		goto a
	}
	E = aE
	goto n
v:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	by = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = bw
	aq = bA
	ar = bx
	as = by
	at = bz
	goto w
b:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = Z
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = A
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 20
	aE = 0
	goto d
x:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	z = bH
	goto y
z:
	bJ = m.G0
	au = bJ - 16
	m.G0 = au
	av = y + 17
	aw = 24
	if uint32(aw) < uint32(av) {
		goto T
	}
	T = aw
U:
	m.StepsLeft = b - 1
	bK = Fn5695(m, T)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	k = base.B2i32(bK == 0)
	l = T
	n = au
	A = bL
	goto A
T:
	T = av
	goto U
B:
	if k != 0 {
		e = y
		aA = k
		goto G
	}
	m.StepsLeft = b - 1
	ax = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ax
	B = ax
	goto C
D:
	m.StepsLeft = b - 1
	bO = Fn5541(m, B, A, 5, l)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		W = B
		X = k
		Y = l
		Z = 0
		goto b
	}
	o = bO
	goto E
F:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(o+16))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(o+12))) = az
	aD = o
	goto R
H:
	m.StepsLeft = b - 1
	aB = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aB
	C = aB
	goto I
J:
	m.StepsLeft = b - 1
	bT = Fn5541(m, C, A, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bU = m.G1
	if bU == aC {
		W = e
		X = C
		Y = l
		Z = aC
		goto b
	}
	f = bT
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = e
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	U = f + 16
	goto M
N:
	D = 1
	m.StepsLeft = b - 1
	bX = Fn5743(m, D, e, D, D)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == D {
		W = e
		X = f
		Y = U
		Z = 2
		goto b
	}
	V = bX
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(b0)
	goto Q
S:
	m.G0 = n + 16
	aE = aD
	goto d
o:
	m.StepsLeft = b - 1
	cd = Fn9415(m, E, c)
	a = m.M
	b = m.StepsLeft
	aF = 1
	ce = m.G1
	if ce == aF {
		aj = E
		ak = w
		al = aF
		goto a
	}
	d = cd
	goto p
q:
	cg = *(*int32)(unsafe.Add(a, _consts[91]))
	aa = cg
	goto r
s:
	ci = m.G1
	if ci == 2 {
		goto V
	}
	q = d
	r = aa
W:
	cp = m.G1
	if cp == 2 {
		goto X
	}
	ab = 0
Y:
	cw = m.G1
	if r != 0 {
		goto Z
	}
	aH = 1
aa:
	if aH != 0 {
		goto ab
	}
	ac = q
ac:
	cB = m.G1
	if cB == 0 {
		goto ad
	}
	ad = r
ae:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(ab == 1) != 0 {
		goto af
	}
ag:
	cG = m.G1
	if cG == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cQ = m.G1
	if cQ == 1 {
		aj = aa
		ak = d
		al = 2
		goto a
	}
	goto t
V:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(aG)))
	co = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	q = cn
	r = co
	goto W
e:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aO
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aM
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	goto c
X:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ab = cv
	goto Y
Z:
	aH = cw
	goto aa
ab:
	cx = m.G1
	aI = 0
	if base.B2i32(cx == aI)|base.B2i32(ab == aI) != 0 {
		goto ah
	}
	aK = q
ai:
	cA = m.G1
	if cA == 0 {
		goto c
	}
	ac = aK
	goto ac
ah:
	aJ = 0
	m.StepsLeft = b - 1
	cy = Fn4536(m, q, aJ)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aM = q
		aN = r
		aO = aJ
		goto e
	}
	aK = cy
	goto ai
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(r+68)))
	ad = cC & 16777215
	goto ae
af:
	m.StepsLeft = b - 1
	cE = Fn4536(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cF = m.G1
	if cF == aL {
		aM = ac
		aN = ad
		aO = aL
		goto e
	}
	goto ag
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ & -3145729
	aR = d + 16
	if aQ&8192 != 0 {
		goto aj
	}
	s = aR
ak:
	aS = h + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cT&32 != 0 {
		goto al
	}
	t = aS
am:
	aT = c & -8
	aU = 0
	if 32 <= c {
		goto an
	}
	I = aU
ao:
	if I < aT {
		goto ap
	}
	g = I
aq:
	if c <= g {
		goto f
	}
	aY = (c - g) & 3
	if aY != 0 {
		goto ar
	}
	L = g
as:
	if 4294967292 < uint32(g-c) {
		goto f
	}
	a3 = c
	ag = t
	ah = s
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = L + ah
	O = L + ag
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = -1
	cY = cX ^ P
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cY)
	a4 = 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(O+a4))))
	c0 = cZ ^ P
	*(*uint8)(unsafe.Add(a, uint32(N+a4))) = uint8(c0)
	a5 = 2
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(O+a5))))
	c2 = c1 ^ P
	*(*uint8)(unsafe.Add(a, uint32(N+a5))) = uint8(c2)
	a6 = 3
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(O+a6))))
	c4 = c3 ^ P
	*(*uint8)(unsafe.Add(a, uint32(N+a6))) = uint8(c4)
	ai = 4
	a7 = a3 - ai
	if a7 != L {
		a3 = a7
		ag = ag + ai
		ah = ah + ai
		goto at
	}
f:
	m.StepsLeft = b
	return d
aj:
	cS = *(*int32)(unsafe.Add(a, uint32(aR)))
	s = cS
	goto ak
al:
	cU = *(*int32)(unsafe.Add(a, uint32(aS)))
	t = cU
	goto am
an:
	F = aU
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + t
	aV = 8
	de = *(*int64)(unsafe.Add(a, uint32(G+aV)))
	aW = 16
	df = *(*int64)(unsafe.Add(a, uint32(G+aW)))
	aX = 24
	dg = *(*int64)(unsafe.Add(a, uint32(G+aX)))
	H = F + s
	dh = *(*int64)(unsafe.Add(a, uint32(G)))
	R = -1
	*(*int64)(unsafe.Add(a, uint32(H))) = dh ^ R
	*(*int64)(unsafe.Add(a, uint32(H+aX))) = dg ^ R
	*(*int64)(unsafe.Add(a, uint32(H+aW))) = df ^ R
	*(*int64)(unsafe.Add(a, uint32(H+aV))) = de ^ R
	ae = F + 32
	if ae < c&-32 {
		F = ae
		goto au
	}
	I = ae
	goto ao
ap:
	J = I
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int64)(unsafe.Add(a, uint32(J+t)))
	*(*int64)(unsafe.Add(a, uint32(J+s))) = di ^ -1
	af = J + 8
	if af < aT {
		J = af
		goto av
	}
	g = af
	goto aq
ar:
	K = g
	aZ = aY
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(K+t))))
	cW = cV ^ -1
	*(*uint8)(unsafe.Add(a, uint32(K+s))) = uint8(cW)
	a0 = 1
	a1 = K + a0
	a2 = aZ - a0
	if a2 != 0 {
		K = a1
		aZ = a2
		goto aw
	}
	L = a1
	goto as
}
func Fn9645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, az, aA, aB, aC, aD, n, aE, aF, aG, aH, aI, aJ, s, j, o int32
	var Z, aa, k, aK, aL, aM, aN, aO, aP, aQ, c, aR, aS, ab, t, d int32
	var aT, ac, u, A, aU, aV, ad, aW, aX, ae, v, aY, af, w, x, aZ int32
	var a0, a1, ag, a2, ah, B, a3, ai, a4, a5, K, a6, C, L, N, a7 int32
	var aj, a8, a9, ba, bb, bc, O, bd, be, bf, D, P, Q, bg, bh, bi int32
	var bj, bk, bl, bm, R, bn, ak, bo, bp, S, bq, al, br, bs, am, an int32
	var bt, bu, bv, bw, bx, by, T, bz, bA, bB, bC, bD, ao, U, V, bE int32
	var ap, l, W, bF, aq, ar, E, p, q, bG, bH, bI, y, bJ, bK, bL int32
	var F, G, bM, as, bN, bO, X, bP, H, Y, bQ, bR, bS, at, au, av int32
	var aw, I, bT, ax, bU, bV, ay, J, bW, e, f, g, h, i, bX, bY int32
	var bZ, b0, b1, b2, r, b3, b4, b5 int32
	z = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	s = l0
	j = l1
	o = l2
	Z = z
	aa = z
	k = z
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	c = z
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	t = Z
	d = aa
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	u = s
	A = t
k:
	aU = m.G1
	if aU|A == 0 {
		v = u >> 1
		goto l
	}
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(c == ad) != 0 {
		goto m
	}
	ae = u
n:
	v = ae
l:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	w = j
	x = A
p:
	aZ = m.G1
	if aZ|x == 0 {
		B = w >> 1
		goto q
	}
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(c == 1) != 0 {
		goto r
	}
	ah = w
s:
	B = ah
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(c == 2) != 0 {
		goto t
	}
	K = B
u:
	a6 = m.G1
	if a6 == 0 {
		J = K
		goto b
	}
	C = v
	L = K
	N = x
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(c == 3) != 0 {
		goto w
	}
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	ao = C
	U = L
	V = N
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	l = ao
	W = U
B:
	bF = m.G1
	if bF == 0 {
		goto C
	}
	E = W
	p = V
	q = k
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(c == 4) != 0 {
		goto E
	}
	y = E
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	F = l
	G = y
H:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(c == 5) != 0 {
		goto I
	}
	X = G
J:
	bP = m.G1
	if bP == 0 {
		J = X
		goto b
	}
	H = F
	Y = X
K:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(c == 6) != 0 {
		goto L
	}
	at = Y
M:
	au = H
	av = p
	aw = q
	I = at
N:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(c == 7) != 0 {
		goto O
	}
	ay = I
P:
	J = ay
b:
	bW = m.G1
	if bW == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s = aE
	j = aJ
	o = aF
	Z = aG
	aa = aH
	k = aI
	goto e
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = i
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = h
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	m.StepsLeft = b
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	c = aQ
	goto g
h:
	aS = m.G0
	ab = aS - 16
	m.G0 = ab
	t = s - 1
	d = ab
	goto i
j:
	switch t {
	case 0:
		ao = s
		U = j
		V = t
		goto z
	case 1:
	default:
		C = s
		L = j
		N = t
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	u = ac
	A = base.B2i32(ac&1 == 0)
	goto k
m:
	m.StepsLeft = b - 1
	aW = Fn7346(m, u)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		e = u
		f = j
		g = A
		h = k
		i = 0
		goto a
	}
	ae = aW
	goto n
o:
	af = *(*int32)(unsafe.Add(a, uint32(j+4)))
	w = af
	x = base.B2i32(af&1 == 0)
	goto p
r:
	m.StepsLeft = b - 1
	a1 = Fn7346(m, w)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a2 = m.G1
	if a2 == ag {
		e = v
		f = w
		g = x
		h = k
		i = ag
		goto a
	}
	ah = a1
	goto s
t:
	ai = 1
	m.StepsLeft = b - 1
	a4 = Fn9573(m, o, v, B, ai)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == ai {
		e = v
		f = B
		g = x
		h = k
		i = 2
		goto a
	}
	K = a4
	goto u
w:
	aj = 2
	a8 = m.G1
	if a8 == aj {
		goto R
	}
	D = C
	P = 1
	Q = aj
S:
	bg = m.G1
	if bg == 2 {
		goto T
	}
	R = 0
U:
	bn = m.G1
	ak = 0
	if base.B2i32(bn == ak)|base.B2i32(R == ak) != 0 {
		goto V
	}
	S = D
W:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(R == 1) != 0 {
		goto X
	}
Y:
	bs = m.G1
	if bs == 0 {
		goto Z
	}
aa:
	bC = m.G1
	if bC == 1 {
		e = C
		f = L
		g = N
		h = k
		i = 3
		goto a
	}
	goto x
R:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	be = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+8))
	D = bd
	P = be
	Q = bf
	goto S
c:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = an
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(T))) = am
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = Q
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	goto aa
T:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	R = bm
	goto U
V:
	m.StepsLeft = b - 1
	bo = Fn10738(m, D, P, Q)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		am = D
		an = 0
		goto c
	}
	S = bo
	goto W
X:
	m.StepsLeft = b - 1
	Fn5150(m, S)
	a = m.M
	b = m.StepsLeft
	al = 1
	br = m.G1
	if br == al {
		am = S
		an = al
		goto c
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	l = ap
	W = base.B2i32(ap&1 == 0)
	goto B
C:
	if W == 0 {
		au = l
		av = V
		aw = k
		I = l >> 1
		goto N
	}
	aq = 12
	ar = *(*int32)(unsafe.Add(a, uint32(o+aq)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	E = ar
	p = d + aq
	q = d + 8
	goto D
E:
	m.StepsLeft = b - 1
	bH = Fn8495(m, l, p, q, E, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		e = l
		f = E
		g = p
		h = q
		i = 4
		goto a
	}
	y = bH
	goto F
G:
	switch y {
	case 0:
		H = l
		Y = y
		goto K
	default:
	case 2:
		J = y
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = bL
	G = bK
	goto H
I:
	as = 1
	m.StepsLeft = b - 1
	bN = Fn9573(m, o, F, G, as)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == as {
		e = F
		f = G
		g = p
		h = q
		i = 5
		goto a
	}
	X = bN
	goto J
L:
	m.StepsLeft = b - 1
	bR = Fn7346(m, H)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		e = H
		f = Y
		g = p
		h = q
		i = 6
		goto a
	}
	at = bR
	goto M
O:
	ax = 1
	m.StepsLeft = b - 1
	bU = Fn9573(m, o, I, ax, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == ax {
		e = au
		f = I
		g = av
		h = aw
		i = 7
		goto a
	}
	ay = bU
	goto P
Q:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
}
func Fn9658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, am, an, ao, ap, aq, o, ar, as, at, au, av, aw, v, w, c int32
	var K, T, q, ax, ay, az, aA, aB, aC, aD, e, aE, aF, U, f, aG int32
	var V, aH, aI, d, aJ, aK, W, X, x, y, aL, Y, aM, aN, Z, aO int32
	var aa, z, aP, ab, ac, aQ, aR, A, aS, B, C, aT, ad, D, h, aU int32
	var ae, aV, aW, E, af, aX, r, L, aY, aZ, a0, N, a1, g, ag, a2 int32
	var F, a3, a4, a5, G, H, a6, a7, a8, s, a9, t, ba, bb, bc, ah int32
	var O, bd, I, be, bf, bg, ai, P, J, Q, bh, R, aj, ak, al, bi int32
	var bj, bk, S, bl, bm, bn, i, j, k, l, n, bo, bp, bq, br, bs int32
	var bt, p, bu, bv, bw int32
	u = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	v = l0
	w = l1
	c = l2
	K = u
	T = u
	q = u
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	e = u
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	f = T
i:
	aG = m.G1
	V = 0
	if base.B2i32(aG == V)|base.B2i32(e == V) != 0 {
		goto j
	}
	d = K
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	x = v
	y = w
m:
	aL = m.G1
	if x != 0 {
		goto n
	}
	Y = 1
o:
	if Y != 0 {
		goto p
	}
	z = y
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	B = x
	C = z
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	D = C
	h = q
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	r = B
	L = D
w:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	N = L
y:
	a1 = m.G1
	if a1 == 0 {
		P = r
		J = N
		Q = d
		goto b
	}
	g = r
	ag = N
z:
	a2 = m.G1
	if a2 != 0 {
		goto A
	}
	F = base.B2i32(uint32(d) < 4194304)
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
	G = F
	H = d
D:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	s = G
F:
	a9 = m.G1
	if a9 != 0 {
		goto G
	}
	t = f + 12
H:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	bc = m.G1
	if bc == 0 {
		P = g
		J = s
		Q = t
		goto b
	}
	ah = s
	O = t
K:
	bd = m.G1
	if bd != 0 {
		goto L
	}
	I = f + 12
M:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	ai = I
O:
	P = g
	J = ai
	Q = O
b:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	R = P
	aj = J
	ak = Q
	al = h
Q:
	bi = m.G1
	if bi == 0 {
		goto R
	}
	S = R
S:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bn = m.G1
	if bn == 0 {
		goto V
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
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	av = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = ar
	w = aw
	c = as
	K = at
	T = au
	q = av
	goto e
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = n
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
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
	e = aD
	goto g
h:
	aF = m.G0
	U = aF - 16
	m.G0 = U
	f = U
	goto i
j:
	m.StepsLeft = b - 1
	aH = Fn9755(m, v, w, 24576)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = v
		j = w
		k = K
		l = q
		n = 0
		goto a
	}
	d = aH
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	W = 127
	X = int32(uint32(aK)>>22) & W
	x = base.B2i32(X != W)
	y = X
	goto m
n:
	Y = aL
	goto o
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
	aa = y
X:
	z = aa
	goto q
W:
	m.StepsLeft = b - 1
	aN = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aO = m.G1
	if aO == Z {
		i = x
		j = y
		k = d
		l = q
		n = Z
		goto a
	}
	aa = aN
	goto X
r:
	ab = 0
	if z < ab {
		A = ab
		goto c
	}
	ac = z & 16777215
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	if aQ <= ac {
		A = 0
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[11])))
	A = aR
c:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A+71))))
	B = A
	C = aS & 1
	goto s
t:
	if C != 0 {
		R = B
		aj = C
		ak = d
		al = q
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
	D = base.B2i32(ad == 0)
	h = ad
	goto u
v:
	if D == 0 {
		goto Y
	}
	af = D
Z:
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	r = aX
	L = af
	goto w
Y:
	ae = c + 16
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aV&32 != 0 {
		goto aa
	}
	E = ae
ab:
	if E != 0 {
		g = B
		ag = E
		goto z
	}
	af = E
	goto Z
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = aW
	goto ab
x:
	m.StepsLeft = b - 1
	aZ = Fn9449(m, r, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		i = r
		j = L
		k = d
		l = h
		n = 2
		goto a
	}
	N = aZ
	goto y
A:
	F = ag
	goto B
C:
	if F != 0 {
		ah = F
		O = d
		goto K
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	a5 = *(*int32)(unsafe.Add(a, _consts[91]))
	G = a4
	H = a5
	goto D
E:
	m.StepsLeft = b - 1
	a7 = Fn9412(m, G, 0, h, H)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		i = g
		j = G
		k = H
		l = h
		n = 3
		goto a
	}
	s = a7
	goto F
G:
	t = H
	goto H
I:
	m.StepsLeft = b - 1
	Fn9756(m, c, s, t, g)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		i = g
		j = s
		k = t
		l = h
		n = 4
		goto a
	}
	goto J
L:
	I = ah
	goto M
N:
	m.StepsLeft = b - 1
	bf = Fn9757(m, c, I, g)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		i = g
		j = I
		k = O
		l = h
		n = 5
		goto a
	}
	ai = bf
	goto O
P:
	m.G0 = f + 16
	m.StepsLeft = b
	return J
R:
	bj = *(*int32)(unsafe.Add(a, uint32(R+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	bk = *(*int32)(unsafe.Add(a, _consts[92]))
	S = bk
	goto S
T:
	m.StepsLeft = b - 1
	Fn4979(m, S, 16816546, f)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		i = S
		j = aj
		k = ak
		l = al
		n = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aS, aT, aU, aV, aW, p, aX, aY, aZ, a0, a1, a2, a3, d, e int32
	var c, ad, ae, af, h, a4, a5, a6, a7, a8, a9, ba, f, bb, bc, ag int32
	var ah, g, C, x, bd, D, be, ai, aj, ak, K, L, bf, al, bg, u int32
	var v, bh, bi, bj, bk, bl, bm, bn, bo, y, bp, bq, br, bs, bt, bu int32
	var bv, am, bw, bx, by, N, bz, an, ao, bA, bB, bC, bD, bE, bF, bG int32
	var ap, bH, bI, bJ, bK, bL, aq, bM, bN, ar, bO, bP, bQ, bR, bS, bT int32
	var bU, q, bV, bW, bX, bY, bZ, b0, b1, O, b2, P, b3, b4, as, at int32
	var au, Q, b5, av, b6, b7, b8, aw, b9, ca, ax, cb, cc, cd, ce, cf int32
	var ay, cg, ch, ci, cj, ck, cl, az, E, cm, R, cn, co, cp, z, cq int32
	var S, cr, cs, r, ct, cu, cv, cw, cx, cy, aA, cz, cA, T, F, cB int32
	var cC, cD, cE, cF, cG, cH, U, cI, aB, cJ, cK, V, cL, cM, aC, cN int32
	var aD, aE, cO, cP, cQ, cR, cS, cT, aF, cU, cV, cW, cX, A, B, aG int32
	var aH, cY, W, s, G, cZ, aI, aJ, aK, X, Y, c0, aL, c1, c2, Z int32
	var c3, H, I, c4, J, c5, c6, c7, aa, c8, ab, aM, aN, aO, ac, aP int32
	var aQ, c9, aR, da, db, i, j, k, l, n, o, dc, dd, de, df, dg int32
	var dh, t, di, dj, dk int32
	_ = cM
	w = 0
	aS = m.G1
	if aS == 2 {
		goto k
	}
	d = l0
	e = l1
	c = l2
	ad = w
	ae = w
	af = w
	h = w
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	f = w
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	g = ad
	C = ae
	x = af
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	D = C
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	K = g
	L = D
t:
	bf = m.G1
	al = 0
	if base.B2i32(bf == al)|base.B2i32(f == al) != 0 {
		goto u
	}
v:
	u = K
	v = L
c:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	az = u
	E = v
A:
	cm = m.G1
	if cm != 0 {
		goto B
	}
	R = base.B2i32(d != 1)
C:
	cn = m.G1
	if cn == 0 {
		goto D
	}
	z = R
E:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	r = E
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	A = d
	B = e
	aG = z
	aH = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto K
	}
	s = aG
	G = aH
L:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
	Y = G
N:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	Z = s
P:
	c3 = m.G1
	if c3 == 0 {
		goto Q
	}
R:
	H = Z
	I = Y
S:
	c4 = m.G1
	if c4 != 0 {
		goto T
	}
	J = B + 4
U:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	aa = H
W:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
	aM = A
Y:
	aN = aM
	aO = J
	ac = aa
	aP = r
	aQ = I
Z:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
e:
	db = m.G1
	if db == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 28
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aX
	e = a3
	c = aY
	ad = aZ
	ae = a0
	af = a1
	h = a2
	goto l
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = o
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 28
	m.StepsLeft = b
	return 0
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto n
o:
	bc = m.G0
	ag = bc - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	g = ah
	C = base.B2i32(ah&542720 == 0)
	x = ag
	goto p
q:
	if C != 0 {
		az = g
		E = C
		goto A
	}
	D = base.B2i32(c == 0)
	goto r
s:
	if D != 0 {
		u = g
		v = D
		goto c
	}
	ai = c & 3
	if ai != 0 {
		u = g
		v = ai
		goto c
	}
	aj = base.B2i32(g&16415 != 16389)
	if g&16415 != 16389 {
		u = g
		v = aj
		goto c
	}
	ak = g & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	K = ak
	L = aj
	goto t
u:
	m.StepsLeft = b - 1
	Fn5122(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		i = d
		j = e
		k = K
		l = L
		n = h
		o = 0
		goto a
	}
	goto v
w:
	bi = m.G1
	if bi == 2 {
		goto ac
	}
	y = c
ad:
	bp = m.G1
	if bp == 2 {
		goto ae
	}
	am = 0
af:
	bw = m.G1
	if bw == 0 {
		goto ag
	}
	N = y
ah:
	bz = m.G1
	an = 0
	if base.B2i32(bz == an)|base.B2i32(am == an) != 0 {
		goto ai
	}
aj:
	bB = m.G1
	if bB == 0 {
		goto ak
	}
b:
	aq = 1
	bM = m.G1
	if bM == aq {
		i = d
		j = e
		k = u
		l = v
		n = h
		o = aq
		goto a
	}
	goto x
ac:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	y = bo
	goto ad
al:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ap
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = N
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ap
	goto b
ae:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	am = bv
	goto af
ag:
	if y == 0 {
		goto b
	}
	if y&3 != 0 {
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if bx&8 == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, _consts[80]))
	N = by
	goto ah
ai:
	ao = 0
	m.StepsLeft = b - 1
	Fn4979(m, N, 16902450, ao)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto al
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ar = 0
	bO = m.G1
	if bO == 2 {
		goto am
	}
	q = c
an:
	bV = m.G1
	if bV == 2 {
		goto ao
	}
	O = ar
ap:
	b2 = m.G1
	if b2 != 0 {
		goto aq
	}
	P = base.B2i32(q == 0)
ar:
	b3 = m.G1
	b4 = m.G1
	if b4 != 0 {
		goto as
	}
	if P != 0 {
		goto d
	}
	if q&3 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if as&2048 != 0 {
		goto d
	}
	at = base.B2i32(as&16415 != 16389)
at:
	if at != 0 {
		goto au
	}
	au = 1
av:
	Q = 0
	b5 = m.G1
	if base.B2i32(b5 == Q)|base.B2i32(O == Q) != 0 {
		goto aw
	}
	av = Q
ax:
	if av != 0 {
		goto ay
	}
az:
	b7 = m.G1
	if b7 == 0 {
		goto f
	}
d:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(O == 1) != 0 {
		goto aA
	}
aB:
	ca = m.G1
	if ca == 0 {
		goto aC
	}
f:
	cl = m.G1
	if cl == 1 {
		i = d
		j = e
		k = u
		l = v
		n = h
		o = 2
		goto a
	}
	goto z
am:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	q = bU
	goto an
g:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ax
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + ay
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = q
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + ay
	goto f
ao:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	O = b1
	goto ap
aq:
	P = ar
	goto ar
as:
	at = P
	goto at
au:
	au = b3
	goto av
aw:
	av = au
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn9456(m, q)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ax = 0
		goto g
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5120(m, q)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b9 = m.G1
	if b9 == aw {
		ax = aw
		goto g
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	R = az
	goto C
D:
	if R == 0 {
		goto aD
	}
	if d < 2 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, _consts[91]))
	z = cp
	goto E
aD:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = d
	aO = e
	ac = co
	aP = E
	aQ = h
	goto Z
F:
	S = 0
	m.StepsLeft = b - 1
	cr = Fn9412(m, S, S, S, z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		i = d
		j = e
		k = z
		l = E
		n = h
		o = 3
		goto a
	}
	r = cr
	goto G
H:
	cu = m.G1
	if cu == 2 {
		goto aE
	}
	T = r
	F = c
aF:
	cB = m.G1
	if cB == 2 {
		goto aG
	}
	U = 0
aH:
	cI = m.G1
	aB = 0
	if base.B2i32(cI == aB)|base.B2i32(U == aB) != 0 {
		goto aI
	}
	V = F
aJ:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(U == 1) != 0 {
		goto aK
	}
h:
	cX = m.G1
	if cX == 1 {
		i = d
		j = e
		k = z
		l = r
		n = h
		o = 4
		goto a
	}
	goto I
aE:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aA)))
	cA = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	T = cz
	F = cA
	goto aF
i:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aE
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = T
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 8
	goto h
aG:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	U = cH
	goto aH
aI:
	m.StepsLeft = b - 1
	cJ = Fn4504(m, F)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aD = F
		aE = 0
		goto i
	}
	V = cJ
	goto aJ
aK:
	m.StepsLeft = b - 1
	cM = Fn4536(m, T, V)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cN = m.G1
	if cN == aC {
		aD = V
		aE = aC
		goto i
	}
	goto h
K:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = W
	s = W
	G = base.B2i32(W == 0)
	goto L
M:
	if G != 0 {
		X = G
		goto j
	}
	aI = s & 3
	if aI != 0 {
		X = aI
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = base.B2i32(aJ&31 == 5)
	if aJ&31 == 5 {
		H = s
		I = aK
		goto S
	}
	X = aK
j:
	Y = X
	goto N
O:
	aL = 5
	m.StepsLeft = b - 1
	c1 = Fn7561(m, s, aL, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = A
		j = B
		k = s
		l = r
		n = Y
		o = aL
		goto a
	}
	Z = c1
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	goto R
T:
	J = B
	goto U
V:
	m.StepsLeft = b - 1
	c6 = Fn9545(m, r, H)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = A
		j = J
		k = H
		l = r
		n = I
		o = 6
		goto a
	}
	aa = c6
	goto W
X:
	ab = A - 1
	if ab != 0 {
		A = ab
		B = J
		aG = aa
		aH = I
		goto J
	}
	aM = ab
	goto Y
aa:
	aR = 0
	m.StepsLeft = b - 1
	Fn9569(m, c, aR, aR, ac)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = aN
		j = aO
		k = ac
		l = aP
		n = aQ
		o = 7
		goto a
	}
	goto e
ab:
	m.G0 = x + 16
	m.StepsLeft = b
	return c
}
func Fn9762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, bJ, bK, bL, bM, bN, B, bO, bP, bQ, bR, c, g, aM, C, bS int32
	var bT, bU, bV, bW, bX, bY, h, bZ, D, b0, aN, b1, E, af, ag, b2 int32
	var aO, ah, b3, b4, b5, b6, b7, p, b8, b9, ca, cb, cc, cd, F, G int32
	var ai, H, aj, aP, ce, t, cf, cg, ch, ci, cj, ck, cl, ak, cm, aQ int32
	var al, cn, co, e, cp, cq, aR, u, cr, am, an, aS, cs, ao, aT, ct int32
	var aU, cu, cv, aV, aW, aX, aY, cw, cx, cy, cz, cA, cB, q, cC, cD int32
	var cE, aZ, cF, v, cG, cH, a0, a1, a2, I, J, cI, ap, cJ, cK, cL int32
	var cM, cN, r, cO, cP, cQ, cR, cS, cT, K, L, aq, N, ar, a3, cU int32
	var w, cV, cW, cX, cY, cZ, c0, c1, as, c2, a4, at, c3, c4, f, c5 int32
	var c6, a5, x, c7, au, av, a6, c8, aw, a7, c9, a8, da, db, a9, ba int32
	var bb, bc, dc, dd, de, df, dg, dh, s, di, dj, dk, bd, be, dl, y int32
	var dm, bf, bg, d, i, dn, O, do, bh, P, Q, dp, bi, bj, R, S int32
	var dq, bk, dr, ds, dt, bl, T, du, bm, bn, bo, dv, dw, ax, dx, dy int32
	var dz, bp, U, V, W, dA, dB, dC, ay, dD, dE, X, az, aA, dF, bq int32
	var br, bs, bt, bu, dG, bv, aB, bw, bx, by, dH, aC, Y, z, Z, dI int32
	var dJ, dK, aa, dL, dM, dN, dO, dP, dQ, dR, dS, aD, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, bz, d1, d2, d3, d4, d5, d6, d7, bA, d8, d9, ea int32
	var eb, ec, ed, ee, ab, aE, aF, aG, ef, bB, eg, eh, ei, ej, ek, aH int32
	var el, em, en, A, aI, bC, eo, ep, eq, er, es, et, eu, aJ, ev, ew int32
	var ac, bD, ex, bE, bF, ey, ez, eA, eB, aK, eC, bG, eD, eE, bH, bI int32
	var eF, eG, eH, eI, eJ, eK, aL, eL, eM, eN, eO, eP, j, k, l, n int32
	var o, eQ, eR, eS, eT, eU, eV, ad, eW, eX, eY int32
	ae = 0
	bJ = m.G1
	if bJ == 2 {
		goto o
	}
	c = l0
	g = l1
	aM = ae
	C = ae
p:
	bS = m.G1
	if bS == 2 {
		goto q
	}
	h = ae
r:
	bZ = m.G1
	if bZ != 0 {
		goto s
	}
	D = base.B2i32(c == 0)
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	af = D
	ag = C
v:
	b2 = m.G1
	aO = 0
	if base.B2i32(b2 == aO)|base.B2i32(h == aO) != 0 {
		goto w
	}
	v = af
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
	I = v
	J = ag
c:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	y = I
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	bg = J
C:
	d = y
	i = bg
b:
	dn = m.G1
	if dn != 0 {
		goto D
	}
	O = base.B2i32(g == 0)
E:
	do = m.G1
	if do == 0 {
		goto F
	}
	P = O
	Q = g
G:
	dp = m.G1
	if dp == 0 {
		goto H
	}
	R = P
	S = Q
I:
	dq = m.G1
	if R != 0 {
		goto J
	}
	bk = 1
K:
	if bk != 0 {
		goto L
	}
	T = S
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	U = R
	V = T
	W = i
O:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
	ay = U
Q:
	dD = m.G1
	if dD == 0 {
		goto R
	}
S:
	X = ay
	az = V
	aA = W
T:
	dF = m.G1
	if dF == 0 {
		goto U
	}
	br = X
V:
	bs = br
	bt = az
	bu = aA
W:
	dG = m.G1
	if dG != 0 {
		goto X
	}
	bv = d
Y:
	aB = bv
	bw = bt
	bx = d
	by = bu
Z:
	dH = m.G1
	if dH == 0 {
		goto aa
	}
	aC = aB
	Y = bw
	z = bx
	Z = by
ab:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 4) != 0 {
		goto ac
	}
	aa = aC
ad:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 5) != 0 {
		goto ae
	}
af:
	ee = m.G1
	if ee == 0 {
		goto ag
	}
	ab = aa
	aE = Y
	aF = z
	aG = Z
d:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
ai:
	eP = m.G1
	if eP == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = bO
	g = bR
	aM = bP
	C = bQ
	goto p
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = o
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = n
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	m.StepsLeft = b
	return 0
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	h = bY
	goto r
s:
	D = aM
	goto t
u:
	if D != 0 {
		I = D
		J = C
		goto c
	}
	aN = c & 3
	if aN != 0 {
		I = aN
		J = C
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	E = b1&31 - 5
	switch E {
	case 0:
		d = c
		i = E
		goto b
	case 1:
		aB = c
		bw = g
		bx = c
		by = E
		goto Z
	default:
	}
	af = c
	ag = E
	goto v
w:
	ah = 0
	b3 = m.G1
	if b3 == 2 {
		goto ak
	}
	F = c
	G = 5
	ai = 16861676
	H = 3377
	aj = ah
	aP = ah
al:
	ce = m.G1
	if ce != 0 {
		goto am
	}
	t = 2
an:
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	ak = ah
ap:
	cm = m.G1
	aQ = 0
	if base.B2i32(cm == aQ)|base.B2i32(ak == aQ) != 0 {
		goto aq
	}
	e = aj
ar:
	cp = m.G1
	if cp == 0 {
		goto as
	}
	ao = G
	aT = t
at:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ak == 1) != 0 {
		goto au
	}
av:
	cv = m.G1
	if cv == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		j = c
		k = g
		l = af
		n = ag
		o = 0
		goto a
	}
	v = aZ
	goto x
f:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aY
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aW
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 24
	aZ = 0
	goto e
ak:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+20))
	F = b8
	G = b9
	ai = ca
	H = cb
	aj = cc
	aP = cd
	goto al
am:
	t = aP
	goto an
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ak = cl
	goto ap
aq:
	al = 0
	m.StepsLeft = b - 1
	cn = Fn10952(m, F, H, al, al)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aV = G
		aW = t
		aX = aj
		aY = al
		goto f
	}
	e = cn
	goto ar
as:
	switch e - 2 {
	case 0, 8:
		aS = t
		goto ax
	default:
	}
	if e == 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	am = t
	an = cq & 31
h:
	if an != G {
		goto ay
	}
	aS = e
ax:
	aZ = aS
	goto e
ay:
	m.StepsLeft = b - 1
	cs = Fn9894(m, H)
	a = m.M
	b = m.StepsLeft
	ao = cs
	aT = am
	goto at
g:
	aR = 1
	u = base.I32_rotl(e, int32(31))
	if base.B2i32(uint32(u) <= 5)&(int32(base.Ui32(int32(43))>>(uint(u)%32))&aR) == 0 {
		am = u
		an = e&aR | 20
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[93])))
	am = u
	an = cr
	goto h
au:
	m.StepsLeft = b - 1
	Fn5045(m, F, ai, ao, e)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cu = m.G1
	if cu == aU {
		aV = ao
		aW = aT
		aX = e
		aY = aU
		goto f
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cH = base.B2i32(v != 2)
	if v != 2 {
		d = v
		i = cH
		goto b
	}
	a0 = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = base.B2i32(a1&31 == 6)
	if a1&31 == 6 {
		d = a0
		i = a2
		goto b
	}
	ab = c
	aE = g
	aF = a0
	aG = a2
	goto d
z:
	ap = 0
	cJ = m.G1
	if cJ == 2 {
		goto az
	}
	K = c
	L = 5
	aq = 16861676
	N = 3377
	ar = ap
	a3 = ap
aA:
	cU = m.G1
	if cU != 0 {
		goto aB
	}
	w = 2
aC:
	cV = m.G1
	if cV == 2 {
		goto aD
	}
	as = ap
aE:
	c2 = m.G1
	a4 = 0
	if base.B2i32(c2 == a4)|base.B2i32(as == a4) != 0 {
		goto aF
	}
	f = ar
aG:
	c5 = m.G1
	if c5 == 0 {
		goto aH
	}
	aw = L
	a7 = w
aI:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(as == 1) != 0 {
		goto aJ
	}
aK:
	db = m.G1
	if db == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	be = 1
	dl = m.G1
	if dl == be {
		j = c
		k = g
		l = I
		n = J
		o = be
		goto a
	}
	y = bd
	goto A
j:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bc
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ba
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 24
	bd = 0
	goto i
az:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 24
	cN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	cP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(r)+20))
	K = cO
	L = cP
	aq = cQ
	N = cR
	ar = cS
	a3 = cT
	goto aA
aB:
	w = a3
	goto aC
aD:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	as = c1
	goto aE
aF:
	at = 0
	m.StepsLeft = b - 1
	c3 = Fn10952(m, K, N, at, at)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		a9 = L
		ba = w
		bb = ar
		bc = at
		goto j
	}
	f = c3
	goto aG
aH:
	switch f - 2 {
	case 0, 8:
		a6 = w
		goto aM
	default:
	}
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	au = w
	av = c6 & 31
l:
	if av != L {
		goto aN
	}
	a6 = f
aM:
	bd = a6
	goto i
aN:
	m.StepsLeft = b - 1
	c8 = Fn9894(m, N)
	a = m.M
	b = m.StepsLeft
	aw = c8
	a7 = au
	goto aI
k:
	a5 = 1
	x = base.I32_rotl(f, int32(31))
	if base.B2i32(uint32(x) <= 5)&(int32(base.Ui32(int32(43))>>(uint(x)%32))&a5) == 0 {
		au = x
		av = f&a5 | 20
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[93])))
	au = x
	av = c7
	goto l
aJ:
	m.StepsLeft = b - 1
	Fn5045(m, K, aq, aw, f)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	da = m.G1
	if da == a8 {
		a9 = aw
		ba = a7
		bb = f
		bc = a8
		goto j
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bf = base.B2i32(y == 2)
	if y == 2 {
		ab = c
		aE = g
		aF = y
		aG = bf
		goto d
	}
	bg = bf
	goto C
D:
	O = c
	goto E
F:
	if O != 0 {
		bs = O
		bt = g
		bu = i
		goto W
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bh & 3145728
	Q = bh
	goto G
H:
	if P != 0 {
		X = P
		az = Q
		aA = i
		goto T
	}
	bi = 127
	bj = int32(uint32(Q)>>22) & bi
	R = base.B2i32(bj != bi)
	S = bj
	goto I
J:
	bk = dq
	goto K
L:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 2) != 0 {
		goto aO
	}
	bl = S
aP:
	T = bl
	goto M
aO:
	m.StepsLeft = b - 1
	ds = Fn4504(m, d)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = R
		k = S
		l = d
		n = i
		o = 2
		goto a
	}
	bl = ds
	goto aP
N:
	bm = d + 16
	bn = 0
	if T < bn {
		ax = bn
		goto m
	}
	bo = T & 16777215
	dv = *(*int32)(unsafe.Add(a, _consts[10]))
	if dv <= bo {
		ax = 0
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bo<<4)+uint32(_consts[11])))
	ax = dw
m:
	dx = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dy&32 != 0 {
		goto aQ
	}
	bp = bm
aR:
	U = bp
	V = ax
	W = dx
	goto O
aQ:
	dz = *(*int32)(unsafe.Add(a, uint32(bm)))
	bp = dz
	goto aR
P:
	m.StepsLeft = b - 1
	dB = Fn9431(m, U, W, V)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = U
		k = V
		l = d
		n = W
		o = 3
		goto a
	}
	ay = dB
	goto Q
R:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dE&-3145729 | ay
	goto S
U:
	bq = base.B2i32(X == 3145728)
	if X == 3145728 {
		aC = bq
		Y = az
		z = d
		Z = aA
		goto ab
	}
	br = bq
	goto V
X:
	bv = bs
	goto Y
aa:
	m.StepsLeft = b
	return aB
ac:
	m.StepsLeft = b - 1
	dJ = Fn8692(m, z)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = aC
		k = Y
		l = z
		n = Z
		o = 4
		goto a
	}
	aa = dJ
	goto ad
ae:
	dM = m.G1
	if dM == 2 {
		goto aS
	}
	aD = aa
aT:
	dT = m.G1
	dU = m.G1
	if dU == 2 {
		goto aU
	}
	bz = 0
aV:
	if base.B2i32(dT == 0)|base.B2i32(bz == 0) != 0 {
		goto aW
	}
aX:
	d2 = m.G1
	if d2 == 0 {
		goto aY
	}
aZ:
	ed = m.G1
	if ed == 1 {
		j = aa
		k = Y
		l = z
		n = Z
		o = 5
		goto a
	}
	goto af
aS:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aD = dS
	goto aT
a0:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bA = 4
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bA
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = aD
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bA
	goto aZ
aU:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bz = d0
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5174(m, aD, 6, 10)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto a0
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bB = 0
	eg = m.G1
	if eg == 2 {
		goto a1
	}
	A = ab
	aI = 6
	bC = bB
a2:
	eo = m.G1
	if eo == 2 {
		goto a3
	}
	aJ = bB
a4:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto a5
	}
	ac = base.B2i32(A != 10)
a6:
	if ac != 0 {
		goto a7
	}
	bD = 1
a8:
	if bD != 0 {
		goto a9
	}
ba:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
	aK = ac
bc:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aJ == 1) != 0 {
		goto bd
	}
be:
	eE = m.G1
	if eE == 0 {
		goto bf
	}
bg:
	eO = m.G1
	if eO == 1 {
		j = ab
		k = aE
		l = aF
		n = aG
		o = 6
		goto a
	}
	goto ai
a1:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	em = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	A = el
	aI = em
	bC = en
	goto a2
n:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bI
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = A
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bH
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 12
	goto bg
a3:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aJ = eu
	goto a4
a5:
	ac = bC
	goto a6
a7:
	bD = ev
	goto a8
a9:
	ex = m.G1
	bE = 0
	if base.B2i32(ex == bE)|base.B2i32(aJ == bE) != 0 {
		goto bh
	}
bi:
	ez = m.G1
	if ez == 0 {
		goto bj
	}
	goto ba
bh:
	bF = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16891836, bF)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		bH = ac
		bI = bF
		goto n
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	eB = Fn5023(m, A)
	a = m.M
	b = m.StepsLeft
	aK = eB
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5022(m, A, aK, aI)
	a = m.M
	b = m.StepsLeft
	bG = 1
	eD = m.G1
	if eD == bG {
		bH = aK
		bI = bG
		goto n
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aj, ak, al, am, an, f, ao, ap, aq, ar, as, at, au, av, e int32
	var c, I, J, o, p, S, T, aw, ax, ay, az, aA, aB, aC, j, aD int32
	var aE, U, k, q, aF, aG, V, W, K, B, i, aH, C, L, N, aI int32
	var X, aJ, aK, Y, aL, Z, aM, d, aN, O, D, aa, P, aO, g, E int32
	var aP, aQ, ab, aR, F, aS, aT, aU, G, aV, H, aW, ac, aX, ad, aY int32
	var r, l, s, t, u, aZ, a0, a1, ae, Q, af, ag, ah, a2, a3, R int32
	var a4, a5, a6, v, w, x, y, z, A, a7, a8, a9, ba, bb, bc, h int32
	var bd, be, bf int32
	var ai, bg int64
	n = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	e = l0
	c = l1
	I = l2
	J = l3
	o = n
	p = n
	S = n
	T = n
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	j = n
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	k = S
	q = T
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	K = o
	B = p
	i = k
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	N = K
l:
	aI = m.G1
	X = 0
	if base.B2i32(aI == X)|base.B2i32(j == X) != 0 {
		goto m
	}
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	Y = N
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	g = Y
	E = B
r:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	F = c
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	G = e
v:
	aV = m.G1
	if aV == 0 {
		goto w
	}
	H = G
x:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	ad = H
A:
	aY = m.G1
	if aY == 0 {
		goto B
	}
	r = ad
	l = F
	s = g
	t = E
	u = i
b:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	ae = r
	Q = l
	af = s
	ag = t
	ah = u
F:
	a2 = m.G1
	if a2 == 0 {
		goto G
	}
	R = ae
H:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
J:
	a6 = m.G1
	if a6 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 32
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	as = *(*int32)(unsafe.Add(a, uint32(f)+20))
	at = *(*int32)(unsafe.Add(a, uint32(f)+24))
	au = *(*int32)(unsafe.Add(a, uint32(f)+28))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = ao
	c = av
	I = ap
	J = aq
	o = ar
	p = as
	S = at
	T = au
	goto d
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = A
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = q
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 32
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
	j = aC
	goto f
g:
	aE = m.G0
	U = aE - 16
	m.G0 = U
	k = base.B2i32(c == 0)
	q = U
	goto h
i:
	if k != 0 {
		r = e
		l = c
		s = o
		t = p
		u = k
		goto b
	}
	if c&3 != 0 {
		r = e
		l = c
		s = o
		t = p
		u = k
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		r = e
		l = c
		s = o
		t = p
		u = k
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = V & -2
	K = W
	B = V
	i = W
	goto j
k:
	C = K
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 19476992 {
		Y = C
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if L != 0 {
		C = L
		goto L
	}
	N = L
	goto l
m:
	m.StepsLeft = b - 1
	Fn5019(m, i, 19476992)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		v = e
		w = c
		x = N
		y = B
		z = i
		A = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Z = c + 20
	if B&1 == 0 {
		goto M
	}
	d = Z
N:
	aN = *(*int32)(unsafe.Add(a, _consts[52]))
	ai = *(*int64)(unsafe.Add(a, uint32(aN+192)))
	O = d + 8
	bg = *(*int64)(unsafe.Add(a, uint32(O)))
	if ai != bg {
		goto O
	}
	P = O
P:
	aO = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aO == 0 {
		ae = e
		Q = c
		af = d
		ag = P
		ah = i
		goto F
	}
	g = d
	E = P
	goto r
M:
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	d = aM
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(O))) = ai
	D = d + 44
	*(*int32)(unsafe.Add(a, uint32(d+48))) = D
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = aa
	*(*int32)(unsafe.Add(a, uint32(d+40))) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	*(*int32)(unsafe.Add(a, uint32(D))) = D
	P = D
	goto P
s:
	m.StepsLeft = b - 1
	aQ = Fn10025(m, e, c, g, I, J)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aR = m.G1
	if aR == ab {
		v = e
		w = c
		x = g
		y = E
		z = i
		A = ab
		goto a
	}
	F = aQ
	goto t
u:
	aT = *(*int32)(unsafe.Add(a, uint32(g+52)))
	aU = *(*int32)(unsafe.Add(a, uint32(g+20)))
	G = base.B2i32(aT <= aU)
	goto v
w:
	if G != 0 {
		ad = G
		goto A
	}
	H = g + 44
	goto x
y:
	ac = 1
	m.StepsLeft = b - 1
	Fn10029(m, H, ac)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == ac {
		v = H
		w = F
		x = g
		y = E
		z = i
		A = 2
		goto a
	}
	goto z
B:
	m.G0 = q + 16
	m.StepsLeft = b
	return F
C:
	m.StepsLeft = b - 1
	Fn5020(m, l, 16868755)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		v = r
		w = l
		x = s
		y = t
		z = u
		A = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	a3 = *(*int32)(unsafe.Add(a, _consts[18]))
	R = a3
	goto H
I:
	m.StepsLeft = b - 1
	Fn4979(m, R, 16897002, q)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		v = R
		w = Q
		x = af
		y = ag
		z = ah
		A = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, am, an, ao, ap, aq, o, ar, as, at, au, av, f, g, b, W int32
	var X, aw, ax, ay, az, aA, aB, aC, h, aD, aE, Y, p, e, aF, O int32
	var v, aG, Z, P, aH, aa, aI, aJ, q, aK, aL, ab, aM, d, aN, w int32
	var aO, ac, x, i, aP, ad, aQ, aR, aS, Q, aT, r, aU, aV, aW, aX int32
	var aY, aZ, ae, a0, a1, y, z, a2, R, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, af, bb, bc, bd, be, bf, bg, bh, ag, bi, bj, bk, bl, bm, bn int32
	var bo, bp, S, bq, br, ah, ai, bs, bt, A, bu, B, s, t, bv, bw int32
	var aj, bx, by, T, bz, C, D, E, bA, bB, bC, ak, bD, bE, al, F int32
	var U, V, bF, bG, G, H, I, bH, J, K, L, bI, bJ, bK, j, k int32
	var l, n, bL, bM, bN, bO, bP, bQ, u, bR, bS, bT int32
	N = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	f = l0
	g = l1
	b = l2
	W = N
	X = N
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	h = N
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	p = W
	e = X
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	v = p
n:
	aG = m.G1
	if v != 0 {
		goto o
	}
	Z = 1
p:
	P = 0
	aH = m.G1
	if base.B2i32(aH == P)|base.B2i32(h == P) != 0 {
		goto q
	}
	aa = P
r:
	if aa != 0 {
		goto s
	}
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	q = v
v:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	d = g
x:
	aN = m.G1
	if aN != 0 {
		goto y
	}
	w = base.B2i32(d < 0)
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	x = w
	i = q
B:
	aP = m.G1
	if i != 0 {
		goto C
	}
	ad = 1
D:
	if ad != 0 {
		goto E
	}
	r = x
F:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
J:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	S = r
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	B = S
	s = d
	t = i
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
	C = B
	D = s
	E = t
P:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
	ak = C
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	al = ak
T:
	F = al
	U = D
	V = E
d:
	bF = m.G1
	if bF == 0 {
		goto U
	}
V:
	G = F
	H = U
	I = V
b:
	bH = m.G1
	if bH == 0 {
		goto W
	}
	J = G
	K = H
	L = I
c:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = ar
	g = av
	b = as
	W = at
	X = au
	goto h
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	m.StepsLeft = c
	return 0
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	h = aC
	goto j
k:
	aE = m.G0
	Y = aE - 16
	m.G0 = Y
	p = base.B2i32(b == 0)
	e = Y
	goto l
m:
	if p != 0 {
		J = f
		K = g
		L = p
		goto c
	}
	if b&3 != 0 {
		J = f
		K = g
		L = p
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O&2048 != 0 {
		J = f
		K = g
		L = O
		goto c
	}
	v = base.B2i32(O&16415 != 16389)
	goto n
o:
	Z = aG
	goto p
q:
	aa = Z
	goto r
s:
	m.StepsLeft = c - 1
	Fn9456(m, b)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		j = f
		k = g
		l = v
		n = 0
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	q = e + 8
	goto v
w:
	m.StepsLeft = c - 1
	aL = Fn10460(m, f, g, q)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aM = m.G1
	if aM == ab {
		j = f
		k = g
		l = q
		n = ab
		goto a
	}
	d = aL
	goto x
y:
	w = f
	goto z
A:
	if w != 0 {
		G = w
		H = d
		I = q
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = ac
	i = base.B2i32(b != ac)
	goto B
C:
	ad = aP
	goto D
E:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 2) != 0 {
		goto aa
	}
	Q = x
ab:
	aT = m.G1
	if aT == 0 {
		G = Q
		H = d
		I = i
		goto b
	}
	r = Q
	goto F
aa:
	m.StepsLeft = c - 1
	aR = Fn4536(m, b, d)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		j = x
		k = d
		l = i
		n = 2
		goto a
	}
	Q = aR
	goto ab
G:
	aV = m.G1
	if aV == 2 {
		goto ac
	}
	y = b
	z = r
ad:
	a2 = m.G1
	R = 0
	a3 = m.G1
	a4 = m.G1
	if a4 == 2 {
		goto ae
	}
	af = 0
af:
	if base.B2i32(base.B2i32(a2 == R)&base.B2i32(y == z) == R)&(base.B2i32(a3 == R)|base.B2i32(af == 0)) != 0 {
		goto ag
	}
e:
	bl = m.G1
	if bl == 1 {
		j = r
		k = d
		l = i
		n = 3
		goto a
	}
	goto H
ac:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = a0
	z = a1
	goto ad
ah:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	goto e
ae:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	af = ba
	goto af
ag:
	m.StepsLeft = c - 1
	Fn9482(m, y, z)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto ah
	}
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto J
K:
	m.StepsLeft = c - 1
	bo = Fn4536(m, b, d)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		j = r
		k = d
		l = i
		n = 4
		goto a
	}
	S = bo
	goto L
M:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if br&48 != 0 {
		G = S
		H = d
		I = i
		goto b
	}
	ah = 0
	if d < ah {
		A = ah
		goto f
	}
	ai = d & 16777215
	bs = *(*int32)(unsafe.Add(a, _consts[10]))
	if bs <= ai {
		A = 0
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[11])))
	A = bt
f:
	bu = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = 2097152
	s = A
	t = base.B2i32(bu != 1)
	goto N
O:
	if t != 0 {
		F = B
		U = s
		V = t
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(s+71))))
	if bw&1 != 0 {
		F = B
		U = s
		V = t
		goto d
	}
	aj = b + 16
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bx&32 != 0 {
		goto ai
	}
	T = aj
aj:
	bz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	C = T + bz
	D = T
	E = e + 12
	goto P
ai:
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	T = by
	goto aj
Q:
	m.StepsLeft = c - 1
	bB = Fn9429(m, D, C, 0, E)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = C
		k = D
		l = E
		n = 5
		goto a
	}
	ak = bB
	goto R
S:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = bE
	goto T
U:
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG&-3145729 | F
	goto V
W:
	m.G0 = e + 16
	m.StepsLeft = c
	return b
X:
	m.StepsLeft = c - 1
	Fn5120(m, b)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		j = J
		k = K
		l = L
		n = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aH, aI, aJ, aK, aL, n, aM, aN, aO, aP, aQ, aR, c, D, ab int32
	var t, u, ac, aS, aT, aU, aV, aW, aX, aY, d, aZ, a0, ad, o, e int32
	var a1, a2, ae, af, v, N, f, a3, E, O, P, a4, ag, a5, a6, w int32
	var a7, ah, a8, F, p, G, a9, Q, ba, bb, bc, bd, be, ai, bf, bg int32
	var H, aj, bh, bi, bj, bk, bl, bm, bn, ak, bo, al, g, am, bp, bq int32
	var br, an, bs, bt, R, bu, ao, bv, bw, bx, by, bz, bA, bB, ap, bC int32
	var bD, bE, aq, ar, bF, as, bG, bH, I, bI, at, bJ, bK, bL, bM, bN int32
	var au, bO, bP, J, av, bQ, S, bR, bS, bT, bU, bV, bW, bX, bY, aw int32
	var bZ, b0, T, b1, ax, b2, b3, U, b4, b5, b6, b7, b8, b9, ay, ca int32
	var cb, cc, az, cd, V, ce, W, aA, cf, cg, aB, ch, ci, x, y, z int32
	var cj, ck, cl, K, cm, cn, q, A, B, C, co, cp, cq, aC, X, Y int32
	var Z, cr, cs, L, ct, cu, cv, aD, aE, aF, aG, cw, cx, aa, cy, cz int32
	var cA, h, i, j, k, l, cB, cC, cD, cE, cF, cG, r, cH, cI, cJ int32
	s = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	c = l0
	D = l1
	ab = s
	t = s
	u = s
	ac = s
h:
	aS = m.G1
	if aS == 2 {
		goto i
	}
	d = s
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	o = ab
	e = ac
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	v = o
	N = t
	f = u
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	P = N
p:
	a4 = m.G1
	ag = 0
	if base.B2i32(a4 == ag)|base.B2i32(d == ag) != 0 {
		goto q
	}
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	w = P
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	p = c
	G = v
v:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	as = G
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	I = as
z:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	V = I
B:
	ce = m.G1
	if ce == 0 {
		goto C
	}
	x = V
	y = w
	z = f
D:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	K = p
F:
	cm = m.G1
	if cm == 0 {
		goto G
	}
	q = K
	A = x
	B = y
	C = z
b:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	cq = m.G1
	if cq == 0 {
		goto J
	}
	aC = q
	X = A
	Y = B
	Z = C
K:
	cr = m.G1
	if cr == 0 {
		goto L
	}
	L = aC
M:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	cv = m.G1
	if cv == 0 {
		goto P
	}
	aD = L
	aE = X
	aF = Y
	aG = Z
Q:
	cw = m.G1
	if cw == 0 {
		goto R
	}
	aa = aD
S:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	cA = m.G1
	if cA == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 24
	aL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aM
	D = aR
	ab = aN
	t = aO
	u = aP
	ac = aQ
	goto h
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = l
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = e
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	m.StepsLeft = b
	return 0
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	d = aY
	goto j
k:
	a0 = m.G0
	ad = a0 - 16
	m.G0 = ad
	o = base.B2i32(c == 0)
	e = ad
	goto l
m:
	if o != 0 {
		q = c
		A = o
		B = t
		C = u
		goto b
	}
	if c&3 != 0 {
		q = c
		A = o
		B = t
		C = u
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2&31 != 12 {
		q = c
		A = o
		B = t
		C = u
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+16)))
	af = ae & -2
	v = af
	N = af
	f = ae
	goto n
o:
	E = N
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 19479664 {
		w = E
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if O != 0 {
		E = O
		goto W
	}
	P = O
	goto p
q:
	m.StepsLeft = b - 1
	Fn5019(m, v, 19479664)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		h = c
		i = v
		j = P
		k = f
		l = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ah = c + 20
	if f&1 == 0 {
		goto X
	}
	F = ah
Y:
	if F == 0 {
		aC = F
		X = v
		Y = w
		Z = f
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	p = F
	G = e + 12
	goto v
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = a8
	goto Y
w:
	Q = 0
	ba = m.G1
	if ba == 2 {
		goto Z
	}
	H = G
	aj = Q
aa:
	bh = m.G1
	if bh == 2 {
		goto ab
	}
	ak = Q
ac:
	bo = m.G1
	if bo == 0 {
		goto ad
	}
	g = aj
	am = Q
ae:
	bp = m.G1
	if bp == 0 {
		goto af
	}
ag:
	br = m.G1
	an = 0
	if base.B2i32(br == an)|base.B2i32(ak == an) != 0 {
		goto ah
	}
	R = g
ai:
	bu = m.G1
	if bu == 0 {
		goto aj
	}
ak:
	ao = R
al:
	bv = m.G1
	if bv == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	bF = m.G1
	if bF == ar {
		h = p
		i = G
		j = w
		k = f
		l = ar
		goto a
	}
	as = aq
	goto x
Z:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	H = bf
	aj = bg
	goto aa
an:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = H
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = g
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	aq = 0
	goto c
ab:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ak = bn
	goto ac
ad:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	g = al
	am = base.B2i32(al == 0)
	goto ae
af:
	if am != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if bq&31 == 5 {
		ao = g
		goto al
	}
d:
	goto ag
ah:
	m.StepsLeft = b - 1
	bs = Fn7561(m, g, 5, 16861676, 3377)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto an
	}
	R = bs
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(H))) = R
	goto ak
am:
	aq = ao
	goto c
y:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = bH
	goto z
A:
	at = 0
	bJ = m.G1
	if bJ == 2 {
		goto ao
	}
	J = I
	av = at
ap:
	bQ = m.G1
	if bQ != 0 {
		goto aq
	}
	S = 0
ar:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto as
	}
	aw = at
at:
	if base.B2i32(bR == 0)|base.B2i32(aw == 0) != 0 {
		goto au
	}
	T = J
av:
	b1 = m.G1
	if b1 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		h = p
		i = I
		j = w
		k = f
		l = 2
		goto a
	}
	V = az
	goto B
ax:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = S
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	az = 0
	goto e
ao:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	bP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	J = bO
	av = bP
	goto ap
aq:
	S = av
	goto ar
as:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aw = bY
	goto at
au:
	m.StepsLeft = b - 1
	bZ = Fn4504(m, J)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ax
	}
	T = bZ
	goto av
aw:
	if T < 0 {
		U = S
		goto f
	}
	ax = T & 16777215
	b2 = *(*int32)(unsafe.Add(a, _consts[10]))
	if b2 <= ax {
		U = 0
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[11])))
	U = b3
f:
	az = U
	goto e
C:
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = W + 16
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if cf&32 != 0 {
		goto ay
	}
	aB = aA
az:
	ch = *(*int32)(unsafe.Add(a, uint32(W+12)))
	ci = *(*int32)(unsafe.Add(a, uint32(V+4)))
	x = ci
	y = ch
	z = aB
	goto D
ay:
	cg = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cg
	goto az
E:
	m.StepsLeft = b - 1
	ck = Fn10415(m, p, z, y, x)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		h = p
		i = x
		j = y
		k = z
		l = 3
		goto a
	}
	K = ck
	goto F
G:
	cn = base.B2i32(K == -1)
	if K == -1 {
		aD = cn
		aE = x
		aF = y
		aG = z
		goto Q
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return D
H:
	m.StepsLeft = b - 1
	Fn5020(m, q, 16783957)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		h = q
		i = A
		j = B
		k = C
		l = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cs = *(*int32)(unsafe.Add(a, _consts[18]))
	L = cs
	goto M
N:
	m.StepsLeft = b - 1
	Fn4979(m, L, 16826487, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		h = L
		i = X
		j = Y
		k = Z
		l = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cx = *(*int32)(unsafe.Add(a, _consts[94]))
	aa = cx
	goto S
T:
	m.StepsLeft = b - 1
	Fn4979(m, aa, 16902149, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		h = aa
		i = aE
		j = aF
		k = aG
		l = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cq, cr, cs, ct, cu, g, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var w, c, h, ap, V, bj, bk, bl, aq, cE, cF, cG, cH, cI, cJ, cK int32
	var f, cL, cM, ar, bm, x, G, W, cN, bn, cO, cP, e, cQ, X, cR int32
	var bo, as, cS, cT, cU, cV, cW, cX, cY, cZ, bp, c0, at, au, bq, br int32
	var av, bs, bt, aw, bu, ax, ay, c1, c2, az, c3, bv, u, Y, bw, aA int32
	var c4, aB, bx, c5, by, bz, c6, q, c7, bA, bB, c8, c9, da, db, dc int32
	var dd, de, bC, bD, df, H, dg, y, dh, z, di, dj, dk, dl, dm, dn int32
	var do, dp, bE, dq, aC, aD, bF, bG, aE, bH, bI, aF, bJ, aG, aH, dr int32
	var ds, aI, dt, bK, r, Z, bL, aJ, du, aK, bM, dv, bN, bO, dw, s int32
	var dx, bP, bQ, dy, dz, dA, dB, dC, dD, dE, bR, dF, aa, dG, bS, ab int32
	var dH, I, dI, dJ, dK, dL, dM, J, dN, dO, dP, dQ, dR, K, A, bT int32
	var bU, aL, dS, dT, dU, dV, dW, dX, dY, ac, dZ, d0, bV, d1, d2, aM int32
	var t, d3, ad, d4, bW, d5, d6, ae, d7, d8, af, d9, ea, bX, eb, aN int32
	var ec, ed, ee, aO, aP, aQ, ef, bY, eg, eh, ei, aR, aS, aT, aU, aV int32
	var ej, ek, el, em, en, eo, L, ep, eq, er, es, et, bZ, b0, eu, b1 int32
	var B, d, ev, ag, ew, aW, N, ex, aX, b2, ey, ez, aY, b3, eA, eB int32
	var aZ, b4, eC, eD, b5, ah, eE, a0, a1, a2, eF, ai, eG, eH, eI, eJ int32
	var eK, O, eL, eM, eN, eO, eP, a3, aj, b6, a4, b7, eQ, eR, eS, eT int32
	var eU, eV, eW, a5, eX, b8, a6, a7, a8, eY, b9, eZ, e0, C, e1, ca int32
	var e2, e3, cb, a9, e4, cc, e5, e6, cd, ce, cf, e7, e8, e9, fa, fb int32
	var fc, P, fd, fe, ff, cg, fg, ak, fh, ba, fi, fj, fk, fl, fm, bb int32
	var fn, fo, fp, bc, ch, bd, fq, fr, fs, ft, fu, fv, fw, Q, fx, fy int32
	var R, al, be, fz, ci, cj, fA, fB, S, fC, T, fD, bf, bg, fE, ck int32
	var fF, fG, v, fH, fI, fJ, fK, fL, U, fM, fN, fO, cl, fP, am, an int32
	var ao, fQ, fR, fS, fT, fU, fV, bh, fW, fX, fY, cm, fZ, D, f0, f1 int32
	var E, cn, f2, f3, f4, f5, co, cp, f6, f7, f8, bi, f9, ga, gb, i int32
	var j, k, l, n, o, gc, gd, ge, gf, gg, gh, p, gi, gj, gk int32
	_ = eg
	F = 0
	cq = m.G1
	if cq == 2 {
		goto v
	}
	w = l0
	c = l1
	h = l2
	ap = l3
	V = l4
	bj = F
	bk = F
	bl = F
	aq = F
w:
	cE = m.G1
	if cE == 2 {
		goto x
	}
	f = F
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
	x = bj
	G = bk
	W = bl
A:
	cN = m.G1
	bn = 0
	if base.B2i32(cN == bn)|base.B2i32(f == bn) != 0 {
		goto B
	}
	e = aq
C:
	cQ = m.G1
	if cQ != 0 {
		goto D
	}
	X = base.B2i32(V == 0)
E:
	cR = m.G1
	if cR == 0 {
		goto F
	}
	as = X
G:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	H = x
I:
	dg = m.G1
	if dg != 0 {
		goto J
	}
	y = H - 2
K:
	dh = m.G1
	if dh == 0 {
		goto L
	}
	z = H
M:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
	aa = y
O:
	dG = m.G1
	if dG == 0 {
		goto P
	}
	ab = aa
Q:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
S:
	et = m.G1
	if et == 0 {
		B = ab
		d = z
		goto d
	}
	bZ = ab
	b0 = z
T:
	eu = m.G1
	if eu != 0 {
		goto U
	}
	b1 = 1
V:
	B = bZ
	d = b1
d:
	ev = m.G1
	if ev == 0 {
		goto W
	}
	a2 = B
X:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	ak = a2
Z:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
	D = ak
ab:
	f0 = m.G1
	f1 = m.G1
	if f1 != 0 {
		goto ac
	}
	E = base.B2i32(h == 0)
ad:
	if E != 0 {
		goto ae
	}
	cn = 1
af:
	if cn != 0 {
		goto ag
	}
ah:
	f4 = m.G1
	f5 = m.G1
	if f5 != 0 {
		goto ai
	}
	co = base.B2i32(ap == 0)
aj:
	if co != 0 {
		goto ak
	}
	cp = 1
al:
	if cp != 0 {
		goto am
	}
an:
	gb = m.G1
	if gb == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b
	return
v:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 36
	cu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = cv
	c = cD
	h = cw
	ap = cx
	V = cy
	bj = cz
	bk = cA
	bl = cB
	aq = cC
	goto w
a:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = o
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = n
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 36
	m.StepsLeft = b
	return
x:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	f = cK
	goto y
z:
	cM = m.G0
	ar = cM - 16
	m.G0 = ar
	bm = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bm
	x = 1
	G = ar
	W = bm
	goto A
B:
	m.StepsLeft = b - 1
	cO = Fn10907(m, w, w)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = c
		j = h
		k = V
		l = x
		n = aq
		o = 0
		goto a
	}
	e = cO
	goto C
D:
	X = V
	goto E
F:
	if X != 0 {
		B = X
		d = x
		goto d
	}
	bo = base.B2i32(e == 0)
	if e == 0 {
		B = bo
		d = x
		goto d
	}
	as = bo
	goto G
H:
	cT = m.G1
	if cT == 2 {
		goto aq
	}
	bp = 0
ar:
	c0 = m.G1
	if c0 == 0 {
		goto as
	}
at:
	c7 = m.G1
	bA = 0
	if base.B2i32(c7 == bA)|base.B2i32(bp == bA) != 0 {
		goto au
	}
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bD = 1
	df = m.G1
	if df == bD {
		i = c
		j = h
		k = as
		l = x
		n = e
		o = bD
		goto a
	}
	H = bC
	goto I
ax:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bB
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	bC = 0
	goto i
aq:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bp = cZ
	goto ar
as:
	at = *(*int32)(unsafe.Add(a, uint32(W+8)))
	au = *(*int32)(unsafe.Add(a, uint32(at+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	br = bq & 128
	if br != 0 {
		goto ay
	}
	aw = au
	bu = bq
az:
	if bu&2 == 0 {
		goto aA
	}
	bv = aw
aB:
	u = 1
	Y = *(*int32)(unsafe.Add(a, uint32(bv-8)))
	if Y == 0 {
		q = u
		goto b
	}
	if Y&3 != 0 {
		q = u
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bw&31 != 26 {
		q = u
		goto b
	}
	switch int32(uint32(bw)>>12)&31 - 1 {
	case 0:
		goto f
	case 1:
		goto aC
	default:
		q = u
	}
b:
	bC = q
	goto i
ay:
	av = at + 44
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt&128 != 0 {
		av = av + 28
		goto aD
	}
	aw = bs
	bu = bt
	goto az
f:
	if br != 0 {
		goto aE
	}
	by = au
aF:
	m.StepsLeft = b - 1
	bz = Fn10746(m, by)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto at
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+16))))
	q = c6 & 7
	goto b
aA:
	ax = aw
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax-8)))
	if ay == 0 {
		goto j
	}
	if ay&3 != 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if c1&127007 == 4122 {
		goto f
	}
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	az = c2 & -4
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if c3&2 == 0 {
		ax = az
		goto aG
	}
	bv = az
	goto aB
aC:
	aA = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if aA == 0 {
		q = u
		goto b
	}
	if aA&3 != 0 {
		q = u
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if c4&127007 != 4122 {
		q = u
		goto b
	}
	goto f
aE:
	aB = at + 44
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if c5&128 != 0 {
		aB = aB + 28
		goto aH
	}
	by = bx
	goto aF
au:
	bB = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16883574, bB)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto ax
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	y = as
	goto K
L:
	switch y {
	case 0:
	case 1:
		B = y
		d = H
		goto d
	default:
		bZ = y
		b0 = H
		goto T
	}
	z = 2
	goto M
N:
	dj = m.G1
	if dj == 2 {
		goto aI
	}
	bE = 0
aJ:
	dq = m.G1
	if dq == 0 {
		goto aK
	}
aL:
	dx = m.G1
	bP = 0
	if base.B2i32(dx == bP)|base.B2i32(bE == bP) != 0 {
		goto aM
	}
aN:
	dz = m.G1
	if dz == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dF = m.G1
	if dF == 1 {
		i = c
		j = h
		k = y
		l = z
		n = e
		o = 2
		goto a
	}
	aa = bR
	goto O
aP:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bQ
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	bR = 0
	goto k
aI:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bE = dp
	goto aJ
aK:
	aC = *(*int32)(unsafe.Add(a, uint32(W+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	bG = bF & 128
	if bG != 0 {
		goto aQ
	}
	aF = aD
	bJ = bF
aR:
	if bJ&2 == 0 {
		goto aS
	}
	bK = aF
aT:
	r = 0
	Z = *(*int32)(unsafe.Add(a, uint32(bK-8)))
	if Z == r {
		s = r
		goto c
	}
	if Z&3 != 0 {
		s = r
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bL&31 != 26 {
		s = r
		goto c
	}
	switch int32(uint32(bL)>>12)&31 - 1 {
	case 0:
		goto g
	case 1:
		goto aU
	default:
		s = r
	}
c:
	bR = s
	goto k
aQ:
	aE = aC + 44
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aE)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if bI&128 != 0 {
		aE = aE + 28
		goto aV
	}
	aF = bH
	bJ = bI
	goto aR
g:
	if bG != 0 {
		goto aW
	}
	bN = aD
aX:
	m.StepsLeft = b - 1
	bO = Fn10746(m, bN)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		goto aL
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bO+16))))
	s = int32(uint32(dw)>>3) & 1
	goto c
aS:
	aG = aF
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG-8)))
	if aH == 0 {
		goto l
	}
	if aH&3 != 0 {
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dr&127007 == 4122 {
		goto g
	}
l:
	ds = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	aI = ds & -4
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if dt&2 == 0 {
		aG = aI
		goto aY
	}
	bK = aI
	goto aT
aU:
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aJ == 0 {
		s = r
		goto c
	}
	if aJ&3 != 0 {
		s = r
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if du&127007 != 4122 {
		s = r
		goto c
	}
	goto g
aW:
	aK = aC + 44
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aK)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if dv&128 != 0 {
		aK = aK + 28
		goto aZ
	}
	bN = bM
	goto aX
aM:
	bQ = 0
	m.StepsLeft = b - 1
	Fn5009(m, 16883574, bQ)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aP
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bS = base.B2i32(aa == 0)
	if aa == 0 {
		B = bS
		d = z
		goto d
	}
	ab = bS
	goto Q
R:
	I = 0
	dI = m.G1
	if dI == 2 {
		goto a0
	}
	K = 16841233
	A = I
	bT = I
	bU = I
	aL = I
a1:
	dS = m.G1
	if dS == 2 {
		goto a2
	}
	ac = I
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
	aM = bT
	t = bU
a5:
	d3 = m.G1
	if d3 == 0 {
		goto a6
	}
	ad = aM
a7:
	d4 = m.G1
	bW = 0
	if base.B2i32(d4 == bW)|base.B2i32(ac == bW) != 0 {
		goto a8
	}
	ae = ad
a9:
	d7 = m.G1
	if d7 == 0 {
		goto ba
	}
	af = aL
bb:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(ac == 1) != 0 {
		goto bc
	}
	aN = A
bd:
	ec = m.G1
	if ec == 0 {
		goto be
	}
	aO = K
	aP = aN
	aQ = ae
bf:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(ac == 2) != 0 {
		goto bg
	}
m:
	ei = m.G1
	if ei == 0 {
		goto bh
	}
n:
	es = m.G1
	if es == 1 {
		i = c
		j = h
		k = ab
		l = z
		n = e
		o = 3
		goto a
	}
	goto S
a0:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 20
	dM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(J)))
	dO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = dN
	A = dR
	bT = dO
	bU = dP
	aL = dQ
	goto a1
h:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aV
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aU
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 20
	goto n
a2:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	ac = dY
	goto a3
a4:
	d0 = m.G0
	bV = d0 - 16
	m.G0 = bV
	m.StepsLeft = b - 1
	d1 = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	aM = base.B2i32(d2&-3 == 0)
	t = bV
	goto a5
a6:
	if aM != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	ad = t + 8
	goto a7
a8:
	m.StepsLeft = b - 1
	d5 = Fn11036(m, ad)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		aR = K
		aS = A
		aT = ad
		aU = aL
		aV = 0
		goto h
	}
	ae = d5
	goto a9
ba:
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	af = d8
	goto bb
bc:
	m.StepsLeft = b - 1
	ea = Fn4987(m, 0, ae, af, K, A)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eb = m.G1
	if eb == bX {
		aR = K
		aS = A
		aT = ae
		aU = af
		aV = bX
		goto h
	}
	aN = ea
	goto bd
be:
	ed = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aN
	ee = *(*int32)(unsafe.Add(a, _consts[79]))
	aO = ed
	aP = ee
	aQ = t + 12
	goto bf
bg:
	bY = 1
	m.StepsLeft = b - 1
	eg = Fn10891(m, aO, aP, bY, aQ)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == bY {
		aR = aO
		aS = aP
		aT = aQ
		aU = af
		aV = 2
		goto h
	}
	goto m
bh:
	m.G0 = t + 16
	goto n
U:
	b1 = b0
	goto V
W:
	ag = 0
	ew = m.G0
	aW = ew - 16
	if 174 < uint32(c) {
		goto bi
	}
	N = c
bj:
	if N == 0 {
		a0 = ag
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(ex) <= uint32(N) {
		a0 = ag
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aX
	b2 = aX + 20
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if ey&1 == 0 {
		goto bk
	}
	aY = b2
bl:
	b3 = int32(uint32(N) >> 9)
	eA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(eA) <= uint32(b3) {
		ah = ag
		goto p
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(eB+b3<<2)))
	if aZ == 0 {
		ah = ag
		goto p
	}
	b4 = aZ + 20
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+16))))
	if eC&1 == 0 {
		goto bm
	}
	b5 = b4
bn:
	ah = b5 + N&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aW + 12
	if ah == 0 {
		goto bo
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	a0 = eE
o:
	a1 = a0
bp:
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	a2 = a1
	goto X
bi:
	N = int32(uint32(c) >> 4)
	goto bj
bk:
	ez = *(*int32)(unsafe.Add(a, uint32(b2)))
	aY = ez
	goto bl
bm:
	eD = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = eD
	goto bn
bo:
	a1 = 0
	goto bp
Y:
	ai = 0
	eG = m.G1
	if eG == 2 {
		goto bq
	}
	a3 = 16995889
	aj = G
	b6 = ai
	a4 = ai
	b7 = ai
br:
	eQ = m.G1
	if eQ == 2 {
		goto bs
	}
	a5 = ai
bt:
	eX = m.G1
	if eX == 0 {
		goto bu
	}
	a7 = b6
	a8 = b7
bv:
	eY = m.G1
	b9 = 0
	if base.B2i32(eY == b9)|base.B2i32(a5 == b9) != 0 {
		goto bw
	}
	C = a7
bx:
	e1 = m.G1
	if e1 == 0 {
		goto by
	}
	a9 = a4
bz:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(a5 == 1) != 0 {
		goto bA
	}
bB:
	e6 = m.G1
	if e6 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fg = m.G1
	if fg == 1 {
		i = c
		j = h
		k = a2
		l = d
		n = e
		o = 4
		goto a
	}
	ak = cg
	goto Z
bq:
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
	a3 = eL
	aj = eP
	b6 = eM
	a4 = eN
	b7 = eO
	goto br
r:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = cf
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(P))) = a3
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = a8
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 20
	cg = 0
	goto q
bs:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	a5 = eW
	goto bt
bu:
	b8 = m.G0
	a6 = b8 - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = aj
	a7 = b8
	a8 = a6
	goto bv
bw:
	m.StepsLeft = b - 1
	eZ = Fn9450(m, 120)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		cd = a7
		ce = a4
		cf = 0
		goto r
	}
	C = eZ
	goto bx
by:
	ca = C + 16
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if e2&32 != 0 {
		goto bD
	}
	cb = ca
bE:
	a9 = cb
	goto bz
bD:
	e3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = e3
	goto bE
bA:
	m.StepsLeft = b - 1
	Fn9301(m, C, a9, a3, aj)
	a = m.M
	b = m.StepsLeft
	cc = 1
	e5 = m.G1
	if e5 == cc {
		cd = C
		ce = a9
		cf = cc
		goto r
	}
	goto bB
bC:
	m.G0 = a8 + 16
	cg = C
	goto q
aa:
	ba = 0
	fi = m.G1
	if fi == 2 {
		goto bF
	}
	bc = ak
	ch = ba
	bd = ba
bG:
	fq = m.G1
	if fq == 2 {
		goto bH
	}
	Q = ba
bI:
	fx = m.G1
	if fx == 0 {
		goto bJ
	}
	al = bc
	be = ch
bK:
	fz = m.G1
	ci = 0
	if base.B2i32(fz == ci)|base.B2i32(Q == ci) != 0 {
		goto bL
	}
	S = al
bM:
	fC = m.G1
	if fC != 0 {
		goto bN
	}
	T = base.B2i32(S&1 == 0)
bO:
	fD = m.G1
	if fD == 0 {
		goto bP
	}
	bg = S
bQ:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(Q == 1) != 0 {
		goto bR
	}
bS:
	fG = m.G1
	if fG == 0 {
		goto bT
	}
	v = bg
bU:
	fH = m.G1
	if fH == 0 {
		goto bV
	}
bW:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(Q == 2) != 0 {
		goto bX
	}
bY:
	fL = m.G1
	if fL == 0 {
		goto bZ
	}
	U = v
s:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(Q == 3) != 0 {
		goto b0
	}
	cl = U
b1:
	fP = m.G1
	if fP == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fZ = m.G1
	if fZ == 1 {
		i = c
		j = h
		k = ak
		l = d
		n = e
		o = 5
		goto a
	}
	D = cm
	goto ab
bF:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 12
	fm = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(bb)))
	fo = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = fn
	ch = fp
	bd = fo
	goto bG
e:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = ao
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = am
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = an
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	cm = 0
	goto t
bH:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	Q = fw
	goto bI
bJ:
	fy = m.G0
	R = fy - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	al = R + 8 | 1
	be = R
	goto bK
bL:
	cj = 0
	m.StepsLeft = b - 1
	fA = Fn9390(m, 20083416, al, cj)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		am = al
		an = bd
		ao = cj
		goto e
	}
	S = fA
	goto bM
bN:
	T = bd
	goto bO
bP:
	if T != 0 {
		v = S
		goto bU
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S&-2)))
	if bf&255 == 14 {
		U = bf
		goto s
	}
	bg = bf
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	ck = 1
	fF = m.G1
	if fF == ck {
		am = bg
		an = T
		ao = ck
		goto e
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	if v == 0 {
		goto u
	}
	if v&2 != 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(v)))
	if fI&31 == 20 {
		U = v
		goto s
	}
u:
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5009(m, 16848024, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		am = v
		an = T
		ao = 2
		goto e
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	m.StepsLeft = b - 1
	fN = Fn9874(m, U)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		am = U
		an = T
		ao = 3
		goto e
	}
	cl = fN
	goto b1
b2:
	m.G0 = be + 16
	cm = cl
	goto t
ac:
	E = h
	goto ad
ae:
	cn = f0
	goto af
ag:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(f == 6) != 0 {
		goto b3
	}
b4:
	goto ah
b3:
	m.StepsLeft = b - 1
	Fn10853(m, w, c, 3, D, d)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		i = c
		j = E
		k = D
		l = d
		n = e
		o = 6
		goto a
	}
	goto b4
ai:
	co = E
	goto aj
ak:
	cp = f4
	goto al
am:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 7) != 0 {
		goto b5
	}
	bi = c
b6:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(f == 8) != 0 {
		goto b7
	}
b8:
	goto an
b5:
	m.StepsLeft = b - 1
	f7 = Fn9870(m, c)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		i = c
		j = E
		k = D
		l = d
		n = e
		o = 7
		goto a
	}
	bi = f7
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn10853(m, w, bi, 2, D, d)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		i = bi
		j = E
		k = D
		l = d
		n = e
		o = 8
		goto a
	}
	goto b8
ao:
	m.G0 = G + 16
	goto ap
}
func Fn10971(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aO, aP, aQ, aR, aS, x, aT, aU, aV, aW, y, al, am, Q, aX int32
	var aY, aZ, a0, a1, a2, a3, o, a4, an, R, z, S, i, a5, c, a6 int32
	var p, ao, q, ap, a7, T, aq, A, r, B, ar, C, D, s, a8, as int32
	var d, a9, ba, U, bb, at, au, av, bc, e, bd, t, aw, u, ax, be int32
	var V, ay, E, j, W, F, G, H, bf, X, v, bg, bh, az, Y, aA int32
	var aB, bi, f, g, h, bj, aC, aD, bk, bl, bm, bn, bo, Z, bp, bq int32
	var br, I, aa, ab, bs, bt, bu, bv, bw, bx, by, ac, bz, aE, bA, bB int32
	var ad, bC, aF, bD, bE, aG, aH, bF, bG, bH, bI, bJ, bK, ae, bL, bM int32
	var bN, bO, bP, k, l, n, bQ, aI, aJ, bR, bS, bT, bU, bV, af, bW int32
	var bX, bY, J, ag, ah, bZ, b0, b1, b2, b3, b4, b5, ai, b6, aK, b7 int32
	var b8, aj, b9, aL, ca, cb, aM, aN, cc, cd, ce, cf, cg, ch, ak, ci int32
	var cj, ck, cl, cm, K, L, N, O, cn, co, cp, cq, cr, cs, P, ct int32
	var cu, cv int32
	w = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	y = l0
	al = w
	am = w
	Q = w
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	o = w
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	z = y
	S = al
	i = am
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	C = z
	D = S
	s = Q
m:
	a8 = m.G1
	as = 0
	if base.B2i32(a8 == as)|base.B2i32(o == as) != 0 {
		goto n
	}
	U = C
o:
	bb = m.G1
	if bb == 0 {
		Y = U
		aA = D
		aB = s
		goto p
	}
	at = U
	au = D
	av = s
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	F = at
	G = au
	H = av
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	az = F
u:
	Y = az
	aA = G
	aB = H
p:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	f = Y
	g = aA
	h = aB
a:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	k = f
	l = g
	n = h
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 3) != 0 {
		goto z
	}
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = aT
	al = aW
	am = aU
	Q = aV
	goto g
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = O
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(P))) = K
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	m.StepsLeft = b
	return 0
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	o = a3
	goto i
j:
	an = m.G0
	R = an - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = y
	z = base.B2i32(y != 10)
	S = an
	i = R
	goto k
l:
	if z != 0 {
		at = z
		au = S
		av = Q
		goto q
	}
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	a6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ao & 2147418113
	if q == 858980353 {
		f = p
		g = q
		h = c
		goto a
	}
	if q == 1145307137 {
		f = p
		g = q
		h = c
		goto a
	}
	if ao&2 == 0 {
		goto C
	}
	A = p
	r = q
D:
	if r == 858980353 {
		f = A
		g = r
		h = c
		goto a
	}
	if r == 1145307137 {
		f = A
		g = r
		h = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A-4)))
	ar = base.B2i32(B == 0)
	if B == 0 {
		f = B
		g = ar
		h = c
		goto a
	}
	C = B
	D = ar
	s = c
	goto m
C:
	ap = p
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	T = a7 & -4
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if aq&2 == 0 {
		ap = T
		goto E
	}
	A = T
	r = aq & 2147418113
	goto D
n:
	d = 0
	m.StepsLeft = b - 1
	a9 = Fn10970(m, s, C, d, d, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		K = C
		L = D
		N = s
		O = d
		goto c
	}
	U = a9
	goto o
r:
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	t = *(*int32)(unsafe.Add(a, uint32(bd+16)))
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aw & 2147418113
	if u == 858980353 {
		k = t
		l = u
		n = e
		goto b
	}
	if u == 1145307137 {
		k = t
		l = u
		n = e
		goto b
	}
	if aw&2 == 0 {
		goto F
	}
	E = t
	j = u
G:
	if j == 858980353 {
		k = E
		l = j
		n = e
		goto b
	}
	if j == 1145307137 {
		k = E
		l = j
		n = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(E-4)))
	if W == 0 {
		k = W
		l = j
		n = e
		goto b
	}
	F = W
	G = i + 4
	H = e
	goto s
F:
	ax = t
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	V = be & -4
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if ay&2 == 0 {
		ax = V
		goto H
	}
	E = V
	j = ay & 2147418113
	goto G
t:
	X = 1
	v = 0
	m.StepsLeft = b - 1
	bg = Fn10970(m, H, F, X, G, v, v, v, v, v)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == X {
		K = F
		L = G
		N = H
		O = X
		goto c
	}
	az = bg
	goto u
v:
	m.G0 = i + 16
	m.StepsLeft = b
	return Y
w:
	aC = 2
	aD = 0
	bk = m.G1
	if bk == aC {
		goto I
	}
	I = 16846408
	aa = aC
	ab = aD
J:
	bs = m.G1
	if bs == 2 {
		goto K
	}
	ac = aD
L:
	bz = m.G1
	aE = 0
	if base.B2i32(bz == aE)|base.B2i32(ac == aE) != 0 {
		goto M
	}
	ad = I
N:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(ac == 1) != 0 {
		goto O
	}
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
R:
	bO = m.G1
	if bO == 1 {
		K = f
		L = g
		N = h
		O = 2
		goto c
	}
	goto x
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	br = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	I = bp
	aa = bq
	ab = br
	goto J
d:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	goto R
K:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ac = by
	goto L
M:
	m.StepsLeft = b - 1
	bA = Fn11070(m, I, aa, ab)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aG = I
		aH = 0
		goto d
	}
	ad = bA
	goto N
O:
	m.StepsLeft = b - 1
	Fn5150(m, ad)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bD = m.G1
	if bD == aF {
		aG = ad
		aH = aF
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aI = 2
	aJ = 0
	bR = m.G1
	if bR == aI {
		goto S
	}
	J = 16846408
	ag = aI
	ah = aJ
T:
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	ai = aJ
V:
	b6 = m.G1
	aK = 0
	if base.B2i32(b6 == aK)|base.B2i32(ai == aK) != 0 {
		goto W
	}
	aj = J
X:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(ai == 1) != 0 {
		goto Y
	}
Z:
	cb = m.G1
	if cb == 0 {
		goto aa
	}
ab:
	cl = m.G1
	if cl == 1 {
		K = k
		L = l
		N = n
		O = 3
		goto c
	}
	goto A
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(af)))
	bX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(af)+8))
	J = bW
	ag = bX
	ah = bY
	goto T
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aN
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ah
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	goto ab
U:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ai = b5
	goto V
W:
	m.StepsLeft = b - 1
	b7 = Fn11070(m, J, ag, ah)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aM = J
		aN = 0
		goto e
	}
	aj = b7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5150(m, aj)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ca = m.G1
	if ca == aL {
		aM = aj
		aN = aL
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11067(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aW, aX, aY, aZ, a0, n, a1, a2, a3, a4, a5, af, ag, ah, ai int32
	var aj, a6, a7, a8, a9, ba, bb, bc, s, bd, be, ak, F, al, am, an int32
	var ao, ap, aq, G, ar, as, at, H, au, I, t, c, J, K, L, d int32
	var bf, u, o, av, aw, N, bg, O, bh, ax, P, e, Q, v, p, w int32
	var ay, az, R, S, T, U, bi, aA, aB, k, aC, q, bj, bk, aD, x int32
	var l, bl, aE, aF, bm, bn, y, bo, bp, V, z, aG, aH, aI, aJ, aK int32
	var A, W, B, bq, br, aL, C, D, bs, X, bt, bu, aM, Y, aN, aO int32
	var aP, bv, f, g, h, i, bw, aQ, bx, by, bz, bA, bB, aR, bC, bD int32
	var Z, E, bE, bF, bG, bH, bI, bJ, bK, aS, bL, bM, aT, bN, aU, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, aV, bW, bX, bY, bZ, b0, aa, ab, ac int32
	var ad, ae, b1, b2, b3, b4, b5, b6, r, b7, b8, b9 int32
	j = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	af = j
	ag = j
	ah = j
	ai = j
	aj = j
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	s = j
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	t = af
	c = ag
	J = ah
	K = j
	L = ai
	d = aj
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	T = t
	U = J
l:
	bi = m.G1
	if K != 0 {
		goto m
	}
	aA = 1
n:
	if aA != 0 {
		goto o
	}
	aK = T
	A = c
	W = U
	B = d
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	C = aK
	D = A
r:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	aM = C
t:
	Y = aM
	aN = D
	aO = W
	aP = B
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	f = Y
	g = aN
	h = aO
	i = aP
a:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
x:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	af = a1
	ag = a2
	ah = a3
	ai = a5
	aj = a4
	goto f
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ae
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = L
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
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
	s = bc
	goto h
i:
	be = m.G0
	ak = 16
	F = be - ak
	m.G0 = F
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al+8)))
	an = *(*int32)(unsafe.Add(a, uint32(am+ak)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = 0
	aq = base.B2i32(ao&128 == ap)
	if aq == ap {
		goto z
	}
	H = an
	au = aq
	I = ao
A:
	t = H
	c = H
	J = au
	K = I & 2
	L = F
	d = I
	goto j
z:
	G = am + 44
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = as & 128
	if at != 0 {
		G = G + 28
		goto B
	}
	H = ar
	au = at
	I = as
	goto A
k:
	if K == 0 {
		goto C
	}
	ax = t
	P = J
D:
	e = *(*int32)(unsafe.Add(a, uint32(ax-8)))
	if e == 0 {
		f = e
		g = c
		h = P
		i = d
		goto a
	}
	if e&3 != 0 {
		f = e
		g = c
		h = P
		i = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&31 != 26 {
		f = e
		g = c
		h = Q
		i = d
		goto a
	}
	v = int32(uint32(Q)>>12)&31 - 1
	switch v {
	case 0:
		R = e
		S = v
	case 1:
		goto E
	default:
		f = e
		g = c
		h = v
		i = d
		goto a
	}
c:
	T = R
	U = S
	goto l
C:
	u = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if o == 0 {
		N = o
		goto d
	}
	if o&3 != 0 {
		N = o
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = base.B2i32(av&127007 == 4122)
	if av&127007 == 4122 {
		R = u
		S = aw
		goto c
	}
	N = aw
d:
	bg = *(*int32)(unsafe.Add(a, uint32(u-4)))
	O = bg & -4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bh&2 == 0 {
		u = O
		goto F
	}
	ax = O
	P = N
	goto D
E:
	p = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if p == 0 {
		f = p
		g = c
		h = v
		i = d
		goto a
	}
	w = p & 3
	if w != 0 {
		f = p
		g = c
		h = w
		i = d
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	az = base.B2i32(ay&127007 != 4122)
	if ay&127007 != 4122 {
		f = az
		g = c
		h = w
		i = d
		goto a
	}
	R = az
	S = w
	goto c
m:
	aA = bi
	goto n
o:
	aB = T
	k = c
	aC = U
	q = d
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto H
	}
	x = aB
	l = aC
I:
	bl = m.G1
	aE = 0
	if base.B2i32(bl == aE)|base.B2i32(s == aE) != 0 {
		goto J
	}
	y = x
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	aH = y
	aI = k
	aJ = q
M:
	aK = aH
	A = aI
	W = l
	B = aJ
	goto p
H:
	if q&4 != 0 {
		goto N
	}
	aD = 0
O:
	x = aD
	l = k - 8
	goto I
N:
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aD = bk
	goto O
J:
	aF = 0
	m.StepsLeft = b - 1
	bm = Fn11068(m, l, aF, x)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		aa = x
		ab = k
		ac = l
		ad = q
		ae = aF
		goto b
	}
	y = bm
	goto K
L:
	if y != 0 {
		Y = y
		aN = k
		aO = l
		aP = q
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k-4)))
	V = bp & -4
	z = *(*int32)(unsafe.Add(a, uint32(V)))
	aG = base.B2i32(z&2 == 0)
	if z&2 == 0 {
		aB = aG
		k = V
		aC = l
		q = z
		goto G
	}
	aH = aG
	aI = V
	aJ = z
	goto M
q:
	if B&4 != 0 {
		goto P
	}
	aL = 0
Q:
	C = aL
	D = A - 8
	goto r
P:
	br = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aL = br
	goto Q
s:
	X = 1
	m.StepsLeft = b - 1
	bt = Fn11068(m, D, X, C)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == X {
		aa = C
		ab = D
		ac = W
		ad = B
		ae = X
		goto b
	}
	aM = bt
	goto t
v:
	m.G0 = L + 16
	m.StepsLeft = b
	return Y
w:
	aQ = 0
	bx = m.G1
	if bx == 2 {
		goto R
	}
	Z = 16883448
	E = aQ
S:
	bE = m.G1
	if bE == 2 {
		goto T
	}
	aS = aQ
U:
	bL = m.G1
	if bL == 0 {
		goto V
	}
W:
	bN = m.G1
	aU = 0
	if base.B2i32(bN == aU)|base.B2i32(aS == aU) != 0 {
		goto X
	}
Y:
	bP = m.G1
	if bP == 0 {
		goto Z
	}
aa:
	bZ = m.G1
	if bZ == 1 {
		aa = f
		ab = g
		ac = h
		ad = i
		ae = 2
		goto b
	}
	goto x
R:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 8
	bB = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aR)))
	bD = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Z = bC
	E = bD
	goto S
ab:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = Z
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = E
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	goto aa
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aS = bK
	goto U
V:
	bM = m.G0
	aT = bM - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = E
	goto W
X:
	m.StepsLeft = b - 1
	Fn5007(m, Z, E)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, au, av, aw, ax, ay, j, az, aA, aB, aC, aD, aE, c, k, l int32
	var V, r, s, aF, aG, aH, aI, aJ, aK, aL, t, aM, u, aN, W, X int32
	var Y, Z, aa, ab, ac, C, D, ad, d, e, v, f, aO, aP, E, ae int32
	var af, g, F, G, aQ, ag, aR, aS, ah, H, p, aT, I, ai, h, w int32
	var n, aU, aV, J, aj, ak, i, K, L, aW, aX, al, aY, am, an, N int32
	var aZ, x, y, z, A, B, a0, ao, a1, a2, a3, a4, a5, a6, a7, ap int32
	var a8, a9, ba, bb, bc, bd, be, aq, bf, bg, O, bh, ar, as, bi, bj int32
	var bk, bl, bm, bn, bo, bp, at, bq, br, bs, bt, bu, bv, bw, P, Q int32
	var R, S, T, U, bx, by, bz, bA, bB, bC, o, bD, bE, bF int32
	_ = bi
	q = 0
	au = m.G1
	if au == 2 {
		goto e
	}
	c = l0
	k = l1
	l = l2
	V = q
	r = q
	s = q
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	t = q
h:
	aM = m.G1
	if aM != 0 {
		goto i
	}
	u = base.B2i32(1073741825 <= uint32(l))
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	d = l
	e = u
	v = r
	f = s
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	G = v
n:
	aQ = m.G1
	ag = 0
	if base.B2i32(aQ == ag)|base.B2i32(t == ag) != 0 {
		goto o
	}
	ah = f
p:
	H = G
	p = ah
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	h = e
	w = H
	n = p
s:
	aU = m.G1
	if aU == 0 {
		goto t
	}
	L = w
u:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(t == 1) != 0 {
		goto v
	}
	am = c
w:
	an = L
	N = am
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	x = N
	y = d
	z = h
	A = an
	B = n
a:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
A:
	bw = m.G1
	if bw == 0 {
		goto B
	}
	m.StepsLeft = b
	return
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = az
	k = aE
	l = aA
	V = aB
	r = aC
	s = aD
	goto f
b:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = U
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = T
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
	m.StepsLeft = b
	return
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	t = aL
	goto h
i:
	u = V
	goto j
k:
	if u != 0 {
		x = c
		y = l
		z = u
		A = r
		B = s
		goto a
	}
	if l != 0 {
		goto C
	}
	D = 1
D:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	d = D
	e = D << 3
	v = base.B2i32(ad == 0)
	f = ad
	goto l
C:
	W = 1
	X = l - W
	Y = X | int32(uint32(X)>>(uint(W)%32))
	Z = Y | int32(uint32(Y)>>2)
	aa = Z | int32(uint32(Z)>>4)
	ab = aa | int32(uint32(aa)>>8)
	ac = int32(uint32(ab) >> 16)
	C = ab | ac
	if 536870911 <= uint32(C) {
		x = c
		y = C
		z = ac
		A = r
		B = s
		goto a
	}
	D = C + 1
	goto D
m:
	if v != 0 {
		F = v
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ae = aP - E
	af = E + f
	g = (-12 - af) & 3
	if uint32(ae) < uint32(g) {
		F = g
		goto c
	}
	if uint32(ae-g) < uint32(e) {
		F = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e + E + g
	H = g
	p = af + 12 + g
	goto q
c:
	G = F
	goto n
o:
	m.StepsLeft = b - 1
	aR = Fn11503(m, c, e, 4)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		P = c
		Q = d
		R = e
		S = G
		T = f
		U = 0
		goto b
	}
	ah = aR
	goto p
r:
	if e != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	I = d - int32(uint32(d)>>2)
	if 536870912 <= uint32(I) {
		x = c
		y = d
		z = I
		A = H
		B = p
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	h = ai
	w = base.B2i32(ai == 0)
	n = I << 3
	goto s
E:
	base.MemoryFill(m, p, int32(0), e)
	goto F
t:
	if w != 0 {
		K = w
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+4)))
	J = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aj = aV - J
	ak = h + J
	i = (-12 - ak) & 3
	if uint32(aj) < uint32(i) {
		K = i
		goto d
	}
	if uint32(aj-i) < uint32(n) {
		K = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = i + (J + n)
	an = i
	N = i + (ak + 12)
	goto x
d:
	L = K
	goto u
v:
	m.StepsLeft = b - 1
	aX = Fn11503(m, c, n, 4)
	a = m.M
	b = m.StepsLeft
	al = 1
	aY = m.G1
	if aY == al {
		P = c
		Q = d
		R = h
		S = L
		T = n
		U = al
		goto b
	}
	am = aX
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = d
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+4))) = N
	m.StepsLeft = b
	return
z:
	ao = 0
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	ap = ao
H:
	a8 = m.G1
	if a8 == 2 {
		goto I
	}
	aq = ao
J:
	bf = m.G1
	if bf == 0 {
		goto K
	}
	O = ap
L:
	bh = m.G1
	ar = 0
	if base.B2i32(bh == ar)|base.B2i32(aq == ar) != 0 {
		goto M
	}
N:
	bk = m.G1
	if bk == 0 {
		goto O
	}
P:
	bv = m.G1
	if bv == 1 {
		P = x
		Q = y
		R = z
		S = A
		T = B
		U = 2
		goto b
	}
	goto A
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ap = a7
	goto H
Q:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + at
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = O
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + at
	goto P
I:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	aq = be
	goto J
K:
	bg = *(*int32)(unsafe.Add(a, _consts[95]))
	O = bg
	goto L
M:
	as = 1
	m.StepsLeft = b - 1
	bi = Fn12575(m, 17004160, 33, as, O)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == as {
		goto Q
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var f, i, G, H, p, q, r, Y, Z, aP, aQ, aR, aS, aT, aU, aV int32
	var k, aW, aX, aa, A, g, aY, I, aZ, B, C, s, a0, ab, a1, a2 int32
	var ac, D, h, a3, a4, l, ad, ae, j, J, K, L, N, a5, a6, af int32
	var a7, ag, O, P, c, a8, a9, ba, bb, bc, bd, be, bf, bg, ah, bh int32
	var ai, aj, bi, bj, bk, ak, bl, bm, bn, bo, bp, bq, br, bs, bt, Q int32
	var R, S, T, bu, al, bv, bw, bx, by, bz, bA, bB, am, bC, bD, bE int32
	var bF, bG, bH, bI, an, bJ, bK, n, U, bL, ao, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, ap, bU, bV, bW, bX, bY, bZ, b0, aq, ar, as, at, b1 int32
	var au, b2, b3, b4, b5, b6, b7, b8, av, b9, ca, cb, cc, cd, ce, cf int32
	var aw, cg, ch, o, V, ci, ax, cj, ck, cl, cm, cn, co, cp, cq, ay int32
	var cr, cs, ct, cu, cv, cw, cx, t, u, v, w, x, cy, cz, cA, cB int32
	var cC, cD, e, cE, cF, cG int32
	var cH, E, cI, az, W, cJ, y, X, aA, z int64
	_, _ = bM, cj
	F = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	f = l0
	i = l1
	G = l2
	H = l3
	p = l4
	q = l5
	r = l6
	Y = F
	Z = F
	E = 0
e:
	aP = m.G1
	if aP == 2 {
		goto f
	}
	k = F
g:
	aW = m.G1
	if aW == 0 {
		goto h
	}
	A = Y
	g = Z
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	B = q
	C = r
	s = A
	W = E
k:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(k == ab) != 0 {
		goto l
	}
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	D = B
	h = C
	y = W
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	L = D
	N = s
q:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ag = f
s:
	O = L
	P = N
	c = ag
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
v:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bt = m.G1
	if bt == 0 {
		goto y
	}
	Q = c
	R = O
	S = h
	T = P
	X = y
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	aq = Q
	ar = R
	as = S
	at = T
	aA = X
D:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	cx = m.G1
	if cx == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 44
	aF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cH = *(*int64)(unsafe.Add(a, uint32(d)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = aG
	i = aO
	G = aH
	H = aI
	p = aJ
	q = aK
	r = aL
	Y = aM
	Z = aN
	E = cH
	goto e
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = x
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = z
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 44
	m.StepsLeft = b
	return
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	k = aV
	goto g
h:
	aX = m.G0
	aa = aX - 32
	m.G0 = aa
	A = base.B2i32(331 <= uint32(p))
	g = aa
	goto i
j:
	if A != 0 {
		Q = f
		R = q
		S = r
		T = A
		X = E
		goto z
	}
	I = p * 12
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[96]))))
	if aZ != 7 {
		aq = f
		ar = q
		as = r
		at = I
		aA = E
		goto D
	}
	cI = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cI
	az = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = az
	B = g + 8
	C = I + 19484016
	s = g + 16
	W = az
	goto k
l:
	m.StepsLeft = b - 1
	Fn11571(m, B, f, C, s, 2)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		t = f
		u = B
		v = C
		w = s
		z = W
		x = 0
		goto a
	}
	goto m
n:
	cJ = *(*int64)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	D = base.B2i32(ac == 0)
	h = ac
	y = cJ
	goto o
p:
	if D != 0 {
		J = D
		K = s
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	l = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ad = a4 - l
	ae = h + l
	j = (-12 - ae) & 3
	if uint32(ad) < uint32(j) {
		J = j
		K = l
		goto b
	}
	if uint32(ad-j) < 24 {
		J = j
		K = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = j + l + 24
	O = j
	P = l
	c = j + (ae + 12)
	goto t
b:
	L = J
	N = K
	goto q
r:
	m.StepsLeft = b - 1
	a6 = Fn11503(m, f, 24, 4)
	a = m.M
	b = m.StepsLeft
	af = 1
	a7 = m.G1
	if a7 == af {
		t = f
		u = L
		v = h
		w = N
		z = y
		x = af
		goto a
	}
	ag = a6
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
w:
	ba = m.G1
	if ba == 2 {
		goto H
	}
	ah = 0
I:
	bh = m.G1
	if bh == 0 {
		goto J
	}
K:
	bk = m.G1
	ak = 0
	if base.B2i32(bk == ak)|base.B2i32(ah == ak) != 0 {
		goto L
	}
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
c:
	bs = m.G1
	if bs == 1 {
		t = c
		u = O
		v = h
		w = P
		z = y
		x = 2
		goto a
	}
	goto x
O:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	goto c
H:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = bg
	goto I
J:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai == -1 {
		goto K
	}
	aj = i + 4
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bi == 0 {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = c
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(aj))) = c
	goto Q
L:
	m.StepsLeft = b - 1
	Fn11603(m)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = g + 32
	m.StepsLeft = b
	return
A:
	al = 0
	bv = m.G1
	if bv == 2 {
		goto R
	}
	am = al
S:
	bC = m.G1
	if bC == 2 {
		goto T
	}
	an = al
U:
	bJ = m.G1
	if bJ == 0 {
		goto V
	}
	U = am
W:
	bL = m.G1
	ao = 0
	if base.B2i32(bL == ao)|base.B2i32(an == ao) != 0 {
		goto X
	}
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
aa:
	bZ = m.G1
	if bZ == 1 {
		t = Q
		u = R
		v = S
		w = T
		z = X
		x = 3
		goto a
	}
	goto B
R:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	am = bB
	goto S
ab:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + ap
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = U
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + ap
	goto aa
T:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	an = bI
	goto U
V:
	bK = m.G0
	n = bK - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16840462
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16910034
	*(*int32)(unsafe.Add(a, uint32(n))) = 16950896
	U = n
	goto W
X:
	m.StepsLeft = b - 1
	bM = Fn12569(m, 20085776, 17012994, U)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	au = 0
	b2 = m.G1
	if b2 == 2 {
		goto ac
	}
	av = au
ad:
	b9 = m.G1
	if b9 == 2 {
		goto ae
	}
	aw = au
af:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
	V = av
ah:
	ci = m.G1
	ax = 0
	if base.B2i32(ci == ax)|base.B2i32(aw == ax) != 0 {
		goto ai
	}
aj:
	cl = m.G1
	if cl == 0 {
		goto ak
	}
al:
	cw = m.G1
	if cw == 1 {
		t = aq
		u = ar
		v = as
		w = at
		z = aA
		x = 4
		goto a
	}
	goto F
ac:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	av = b8
	goto ad
am:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + ay
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = V
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + ay
	goto al
ae:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aw = cf
	goto af
ag:
	ch = m.G0
	o = ch - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16840462
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16910034
	*(*int32)(unsafe.Add(a, uint32(o))) = 16875006
	V = o
	goto ah
ai:
	m.StepsLeft = b - 1
	cj = Fn12569(m, 20085776, 17012994, V)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12422(m)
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
func Fn11891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var s, L, N, O, P, Q, k, R, S, T, U, i, l, b, x, V int32
	var W, X, Y, Z, aa, ab, y, ac, ad, c, f, d, ae, af, ag, n int32
	var z, ah, A, B, C, D, t, o, g, E, ai, aj, F, j, ak, u int32
	var G, H, p, v, w, al, I, am, an, J, e, ao, K, ap, aq, ar int32
	var as, at, au, av, q, aw, ax, ay int32
	var r, az, aA, aB, aC int64
	s = 0
	L = m.G1
	if L == 2 {
		goto e
	}
	i = l0
	l = l1
	b = l2
	x = s
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	y = s
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	t = l
	o = b
	g = x
	E = s
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	v = t
	w = o
l:
	al = m.G1
	I = 0
	if base.B2i32(al == I)|base.B2i32(y == I) != 0 {
		goto m
	}
	J = w
n:
	e = J
d:
	ao = m.G1
	if ao == 0 {
		goto o
	}
p:
	m.StepsLeft = h
	return
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	i = R
	l = S
	b = T
	x = U
	goto f
q:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = g
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	m.StepsLeft = h
	return
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto h
i:
	ad = m.G0
	c = ad - 48
	m.G0 = c
	if b <= 90 {
		goto r
	}
	if b == 91 {
		f = b
		goto b
	}
	if b == 123 {
		f = b
		goto b
	}
s:
	f = 0
b:
	if b <= 90 {
		goto t
	}
	if b != 123 {
		goto u
	}
	d = 125
a:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(l)
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(c)+25)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ag
	if d != 0 {
		goto v
	}
	n = 7
w:
	z = c + 25
	if l != 0 {
		goto x
	}
	A = n
y:
	if f != 0 {
		goto z
	}
A:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(i+456))) = B
	C = i + 152
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	t = base.B2i32(D == B)
	o = D
	g = c
	E = C
	goto j
r:
	if b == 40 {
		f = b
		goto b
	}
	if b != 60 {
		goto s
	}
	f = b
	goto b
B:
	if b != 60 {
		d = b
		goto a
	}
	d = 62
	goto a
t:
	if b != 40 {
		goto B
	}
	d = 41
	goto a
u:
	if b != 91 {
		d = b
		goto a
	}
	d = 93
	goto a
v:
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(d)
	n = 8
	goto w
x:
	ah = 35
	*(*uint8)(unsafe.Add(a, uint32(n+z))) = uint8(ah)
	A = n + 1
	goto y
z:
	*(*uint8)(unsafe.Add(a, uint32(A+z))) = uint8(f)
	goto A
k:
	if t == 0 {
		goto C
	}
	F = i + 16
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	if j == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	u = *(*int32)(unsafe.Add(a, uint32(j+8)))
	G = ak - u
	H = j + u
	p = (-12 - H) & 3
	if uint32(G) < uint32(p) {
		goto c
	}
	if uint32(G-p) < 36 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+8))) = p + u + 36
	e = p + (H + 12)
	goto d
C:
	aj = *(*int32)(unsafe.Add(a, uint32(o+32)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	e = o
	goto d
c:
	v = F
	w = j
	goto l
m:
	m.StepsLeft = h - 1
	am = Fn11503(m, v, 36, 4)
	a = m.M
	h = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto q
	}
	J = am
	goto n
o:
	K = i + 112
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	az = *(*int64)(unsafe.Add(a, uint32(g)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(e))) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	m.G0 = g + 48
	goto p
}
func Fn12116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bD, bE, bF, bG, bH, e, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var c, g, k, h, a2, a3, w, a4, a5, bR, bS, bT, bU, bV, bW, bX int32
	var s, bY, bZ, x, b0, a6, b1, d, O, P, t, b2, a7, b3, b4, Q int32
	var R, b5, a8, b6, b7, b8, b9, S, T, U, ca, cb, cc, am, an, a9 int32
	var V, y, ba, ao, bb, cd, bc, bd, ce, ap, be, bf, aq, cf, cg, l int32
	var ar, as, at, au, W, av, bg, aw, ax, ch, u, ay, bh, ci, cj, X int32
	var z, bi, bj, i, ck, A, az, Y, aA, bk, aB, aC, cl, j, aD, bl int32
	var Z, cm, aE, bm, cn, aF, aa, bn, bo, aG, aH, co, cp, cq, n, aI int32
	var aJ, aK, aL, ab, aM, bp, aN, aO, cr, v, aP, bq, cs, ct, ac, B int32
	var br, bs, o, cu, ad, aQ, ae, aR, bt, aS, aT, cv, p, aU, cw, cx int32
	var aV, af, bu, bv, bw, bx, by, bz, ag, aW, q, C, ah, D, ai, cy int32
	var bA, aj, ak, al, cz, cA, cB, aX, aY, aZ, cC, cD, cE, a0, a1, cF int32
	var cG, cH, cI, cJ, E, F, G, H, I, J, K, L, N, cK, cL, cM int32
	var cN, cO, cP, f, cQ, cR, cS int32
	var cT, bB, bC, cU int64
	_, _, _, _ = ch, cl, cr, cv
	r = 0
	bD = m.G1
	if bD == 2 {
		goto j
	}
	c = l0
	g = l1
	k = l2
	h = l3
	a2 = r
	a3 = r
	w = r
	a4 = r
	a5 = r
k:
	bR = m.G1
	if bR == 2 {
		goto l
	}
	s = r
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	d = a2
	O = a3
	P = a4
	t = a5
o:
	b2 = m.G1
	a7 = 0
	if base.B2i32(b2 == a7)|base.B2i32(s == a7) != 0 {
		goto p
	}
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	Q = O
	R = P
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	S = h
	T = Q
	U = R
w:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(s == 2) != 0 {
		goto x
	}
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	ag = g
	aW = k
	q = S
	C = T
	ah = w
	D = U
	ai = t
A:
	cy = m.G1
	if cy == 0 {
		goto B
	}
	aj = c
	ak = ag
	al = aW
C:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(s == 3) != 0 {
		goto D
	}
E:
	cB = m.G1
	if cB == 0 {
		goto b
	}
	aX = aj
	aY = ak
	aZ = al
F:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	a0 = aX
	a1 = aY
H:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(s == 4) != 0 {
		goto I
	}
b:
	cH = m.G1
	if cH == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 36
	bH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = bI
	g = bJ
	k = bK
	h = bL
	a2 = bM
	a3 = bN
	w = bQ
	a4 = bO
	a5 = bP
	goto k
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = N
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 36
	m.StepsLeft = b
	return
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	s = bX
	goto m
n:
	bZ = m.G0
	x = bZ - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a6 = 8
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+a6))))
	d = x
	O = x + a6
	P = b0
	t = b1
	goto o
p:
	m.StepsLeft = b - 1
	Fn11515(m, O, P, t)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		E = c
		F = g
		G = k
		H = h
		I = O
		J = w
		K = P
		L = t
		N = 0
		goto a
	}
	goto q
r:
	Q = d + 8
	R = k - g
	goto s
t:
	m.StepsLeft = b - 1
	Fn11522(m, Q, g, R)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	b6 = m.G1
	if b6 == a8 {
		E = c
		F = g
		G = k
		H = h
		I = Q
		J = w
		K = R
		L = t
		N = a8
		goto a
	}
	goto u
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	S = b9
	T = d + 8
	U = b8
	goto w
x:
	m.StepsLeft = b - 1
	Fn11515(m, T, U, S)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		E = c
		F = g
		G = k
		H = S
		I = T
		J = w
		K = U
		L = t
		N = 2
		goto a
	}
	goto y
z:
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an != 0 {
		goto L
	}
	ap = 0
	be = am
M:
	if ap != 0 {
		goto N
	}
	bf = an
O:
	aq = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aq == 0 {
		goto P
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = g - cg
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ar == 0 {
		i = l
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if au == at {
		X = at
		z = l
		goto d
	}
	W = at
	av = au
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	aw = int32(uint32(av-W)>>(uint(bg)%32)) + W
	ax = *(*int32)(unsafe.Add(a, uint32(as+aw<<3)))
	ch = base.B2i32(uint32(l) < uint32(ax))
	if uint32(l) < uint32(ax) {
		goto R
	}
	u = aw + bg
S:
	if uint32(l) < uint32(ax) {
		goto T
	}
	ay = av
U:
	if uint32(u) < uint32(ay) {
		W = u
		av = ay
		goto Q
	}
	if u == 0 {
		goto V
	}
	bh = as + u<<3
	ci = *(*int32)(unsafe.Add(a, uint32(bh-8)))
	cj = *(*int32)(unsafe.Add(a, uint32(bh-4)))
	X = u
	z = l - ci + cj
d:
	if uint32(au) <= uint32(X) {
		i = z
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(as+X<<3+4)))
	if uint32(z) < uint32(bi) {
		goto W
	}
	bj = bi
X:
	i = bj
c:
	ck = *(*int32)(unsafe.Add(a, uint32(c+28)))
	A = *(*int32)(unsafe.Add(a, uint32(aq)))
	az = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if az == 0 {
		goto e
	}
	Y = 0
	aA = az
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	aB = int32(uint32(aA-Y)>>(uint(bk)%32)) + Y
	aC = *(*int32)(unsafe.Add(a, uint32(A+aB<<3)))
	cl = base.B2i32(uint32(i) < uint32(aC))
	if uint32(i) < uint32(aC) {
		goto Z
	}
	j = aB + bk
aa:
	if uint32(i) < uint32(aC) {
		goto ab
	}
	aD = aA
ac:
	if uint32(j) < uint32(aD) {
		Y = j
		aA = aD
		goto Y
	}
	if j == 0 {
		Z = j
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A+j<<3-8)))
	if bl != i {
		aE = j
		bm = bl
		goto ae
	}
	Z = j - 1
ad:
	if Z == 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(A+Z<<3-8)))
	aE = Z
	bm = cm
ae:
	cn = *(*int32)(unsafe.Add(a, uint32(A+aE<<3-4)))
	aF = aE
	aa = cn + (i - bm)
af:
	if uint32(az) <= uint32(aF) {
		aG = aa
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A+aF<<3+4)))
	if uint32(aa) < uint32(bn) {
		goto ag
	}
	bo = bn
ah:
	aG = bo
f:
	aH = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aH == 0 {
		goto ai
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = k - cq
	aI = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aI == 0 {
		o = n
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if aL == aK {
		ac = aK
		B = n
		goto h
	}
	ab = aK
	aM = aL
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 1
	aN = int32(uint32(aM-ab)>>(uint(bp)%32)) + ab
	aO = *(*int32)(unsafe.Add(a, uint32(aJ+aN<<3)))
	cr = base.B2i32(uint32(n) < uint32(aO))
	if uint32(n) < uint32(aO) {
		goto ak
	}
	v = aN + bp
al:
	if uint32(n) < uint32(aO) {
		goto am
	}
	aP = aM
an:
	if uint32(v) < uint32(aP) {
		ab = v
		aM = aP
		goto aj
	}
	if v == 0 {
		goto ao
	}
	bq = aJ + v<<3
	cs = *(*int32)(unsafe.Add(a, uint32(bq-8)))
	ct = *(*int32)(unsafe.Add(a, uint32(bq-4)))
	ac = v
	B = n - cs + ct
h:
	if uint32(aL) <= uint32(ac) {
		o = B
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(aJ+ac<<3+4)))
	if uint32(B) < uint32(br) {
		goto ap
	}
	bs = br
aq:
	o = bs
g:
	cu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(aH)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if aQ == 0 {
		goto i
	}
	ae = 0
	aR = aQ
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	aS = int32(uint32(aR-ae)>>(uint(bt)%32)) + ae
	aT = *(*int32)(unsafe.Add(a, uint32(ad+aS<<3)))
	cv = base.B2i32(uint32(o) < uint32(aT))
	if uint32(o) < uint32(aT) {
		goto as
	}
	p = aS + bt
at:
	if uint32(o) < uint32(aT) {
		goto au
	}
	aU = aR
av:
	if uint32(p) < uint32(aU) {
		ae = p
		aR = aU
		goto ar
	}
	if p == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad+p<<3-8)))
	cx = *(*int32)(unsafe.Add(a, uint32(ad+p<<3-4)))
	aV = p
	af = cx + (o - cw)
aw:
	if uint32(aQ) <= uint32(aV) {
		bw = af
		goto ax
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ad+aV<<3+4)))
	if uint32(af) < uint32(bu) {
		goto ay
	}
	bv = bu
az:
	bw = bv
ax:
	bx = bw
aA:
	by = c + 62
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	ag = bx
	aW = by
	q = aG
	C = bf
	ah = base.B2i32(bz != 8)
	D = be
	ai = bz
	goto A
L:
	a9 = 0
	V = am
	y = an
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < 8 {
		goto aC
	}
	ba = 8
	cT = *(*int64)(unsafe.Add(a, uint32(V)))
	bB = cT ^ base.I64_extend_i32_u(a9)*72340172838076673
	bC = -9187201950435737472
	if (72340172838076672-bB|bB)&bC == bC {
		V = V + ba
		y = y - ba
		goto aB
	}
aD:
	ao = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = ao + V
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cd == a9 {
		bd = bb
		goto aF
	}
	bc = ao + 1
	if y != bc {
		ao = bc
		goto aE
	}
aG:
	bd = 0
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = bd
	be = ce
	goto M
aC:
	if y == 0 {
		goto aG
	}
	goto aD
N:
	bf = ap - am
	goto O
P:
	cf = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aG = cf
	goto f
R:
	u = W
	goto S
T:
	ay = aw
	goto U
V:
	X = 0
	z = l
	goto d
W:
	bj = z
	goto X
e:
	aF = 0
	aa = i + ck
	goto af
Z:
	j = Y
	goto aa
ab:
	aD = aB
	goto ac
ag:
	bo = aa
	goto ah
ai:
	co = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cp = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bx = cp + co
	goto aA
ak:
	v = ab
	goto al
am:
	aP = aN
	goto an
ao:
	ac = 0
	B = n
	goto h
ap:
	bs = B
	goto aq
i:
	aV = 0
	af = o + cu
	goto aw
as:
	p = ae
	goto at
au:
	aU = aS
	goto av
ay:
	bv = af
	goto az
B:
	if ah != 0 {
		aX = c
		aY = ag
		aZ = aW
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = cU
	aj = bA + 276
	ak = ag - q
	al = bA + 4
	goto C
D:
	m.StepsLeft = b - 1
	Fn11575(m, al, aj, q, ak, 253, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		E = aj
		F = ak
		G = al
		H = q
		I = C
		J = ah
		K = D
		L = ai
		N = 3
		goto a
	}
	goto E
G:
	cD = ai + 1
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	a0 = cE
	a1 = aY - q
	goto H
I:
	m.StepsLeft = b - 1
	Fn12115(m, a0, q, a1, D, C)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		E = a0
		F = a1
		G = aZ
		H = q
		I = C
		J = ah
		K = D
		L = ai
		N = 4
		goto a
	}
	goto b
J:
	cI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn5740(m, cI, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 32
	goto K
}
func Fn12335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, az, b int32
	var i, l, P, Q, R, n, o, aA, aB, aC, aD, aE, aF, aG, p, aH int32
	var aI, c, q, g, r, s, aJ, S, T, aK, aL, y, aM, z, aN, U int32
	var aO, A, t, aP, aQ, V, aR, B, W, X, C, aS, Y, Z, u, D int32
	var v, w, aT, aU, aa, aV, ab, x, ac, ad, j, aW, E, F, aX, aY int32
	var G, aZ, ae, a0, a1, a2, af, a3, ag, ah, ai, a4, aj, ak, al, am int32
	var a5, H, I, J, K, L, N, O, a6, a7, a8, a9, ba, bb, f, bc int32
	var bd, be int32
	var k int64
	_ = a0
	h = 0
	an = m.G1
	if an == 2 {
		goto b
	}
	b = l0
	i = l1
	l = l2
	P = h
	Q = h
	R = h
	n = h
	o = h
c:
	aA = m.G1
	if aA == 2 {
		goto d
	}
	p = h
e:
	aH = m.G1
	if aH == 0 {
		goto f
	}
	q = l
	g = P
	r = Q
	s = R
g:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(p == S) != 0 {
		goto h
	}
	y = q
i:
	aM = m.G1
	if aM != 0 {
		goto j
	}
	z = base.B2i32(0 <= y)
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	A = z
	t = s
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	u = A
	D = r
	v = n
	w = o
o:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	ab = u
q:
	x = D
	ac = v
	ad = w
	j = ab
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	E = i
	F = t
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	G = F
v:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	ah = j
z:
	ai = ah
A:
	a4 = m.G1
	if a4 != 0 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj | E
	if aj&32 != 0 {
		goto C
	}
	ak = ai
D:
	al = ak
E:
	am = al
F:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 32
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+28))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = as
	i = az
	l = at
	P = au
	Q = av
	R = aw
	n = ax
	o = ay
	goto c
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = O
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 32
	m.StepsLeft = d
	return 0
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	p = aG
	goto e
f:
	aI = m.G0
	c = aI - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = l
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = l
	q = c + 280
	g = c
	r = c + 80
	s = c + 240
	goto g
h:
	T = 0
	m.StepsLeft = d - 1
	aK = Fn12336(m, T, i, q, r, s)
	a = m.M
	d = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		H = i
		I = q
		J = r
		K = s
		L = n
		N = o
		O = T
		goto a
	}
	y = aK
	goto i
j:
	z = y
	goto k
l:
	if z == 0 {
		am = -1
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U & -33
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = aO
	t = U
	goto m
n:
	if A == 0 {
		goto H
	}
	V = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aR != 0 {
		Z = V
		goto I
	}
	B = V
J:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W - 1 | W
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X&8 != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + aS
	Y = 0
L:
	if Y != 0 {
		x = B
		ac = n
		ad = o
		j = -1
		goto r
	}
	Z = B
I:
	u = g + 280
	D = Z
	v = g + 80
	w = g + 240
	goto o
H:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	B = aQ
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = X | 32
	Y = -1
	goto L
p:
	m.StepsLeft = d - 1
	aU = Fn12336(m, b, i, u, v, w)
	a = m.M
	d = m.StepsLeft
	aa = 1
	aV = m.G1
	if aV == aa {
		H = i
		I = u
		J = D
		K = t
		L = v
		N = w
		O = aa
		goto a
	}
	ab = aU
	goto q
s:
	E = t & 32
	F = base.B2i32(x == 0)
	goto t
u:
	if F != 0 {
		ai = j
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = aY
	goto v
w:
	ae = 0
	m.StepsLeft = d - 1
	a0 = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, b, ae, ae)
	a = m.M
	d = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		H = E
		I = j
		J = x
		K = G
		L = ac
		N = ad
		O = 2
		goto a
	}
	goto x
y:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if a3 != 0 {
		goto M
	}
	ag = -1
N:
	ah = ag
	goto z
M:
	ag = j
	goto N
B:
	al = b
	goto E
C:
	ak = -1
	goto D
G:
	m.G0 = g + 288
	m.StepsLeft = d
	return am
}
func Fn12553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aG, aH, aI, aJ, aK, i, aL, aM, aN, aO, aP, aQ, d, e, R int32
	var S, T, U, aR, aS, aT, aU, aV, aW, aX, k, aY, aZ, V, a0, q int32
	var a1, a2, a3, W, X, r, Y, a4, Z, aa, ab, B, s, f, a5, t int32
	var C, ac, ad, a6, ae, D, af, ag, ah, a7, ai, c, aj, g, a8, u int32
	var a9, ak, ba, bb, al, bc, bd, am, l, be, bf, n, an, bg, bh, ao int32
	var bi, o, bj, v, bk, ap, E, bl, bm, bn, aq, ar, bo, as, at, F int32
	var au, G, bp, bq, av, aw, br, H, bs, bt, bu, bv, bw, I, bx, by int32
	var bz, w, ax, ay, bA, bB, bC, bD, bE, bF, bG, az, bH, bI, J, K int32
	var p, bJ, aA, bK, bL, L, bM, aB, bN, bO, N, aC, bP, bQ, bR, bS int32
	var bT, bU, O, bV, bW, bX, aD, bY, aE, bZ, b0, aF, P, Q, b1, x int32
	var y, z, A, b2, b3, b4, b5, b6, b7, j, b8, b9, ca int32
	h = 0
	aG = m.G1
	if aG == 2 {
		goto f
	}
	d = l0
	e = l1
	R = h
	S = h
	T = h
	U = h
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	k = h
i:
	aY = m.G1
	if aY == 0 {
		goto j
	}
	B = R
	s = S
	f = U
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	c = B
	aj = h
	g = T
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	u = s
o:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(k == ak) != 0 {
		goto p
	}
	al = u
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	am = al
s:
	l = am
t:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto u
	}
	n = base.B2i32(l&255 != 97)
v:
	if n != 0 {
		goto w
	}
	an = 1
x:
	if an != 0 {
		goto y
	}
	F = n
	au = l
	G = g
z:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	av = G & 8
B:
	if av != 0 {
		goto C
	}
	aw = 1
D:
	if aw == 0 {
		goto b
	}
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	aE = d
F:
	bZ = m.G1
	if bZ == 0 {
		goto G
	}
b:
	b0 = m.G1
	if b0 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 5288
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 5289
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5290
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5291
	m.StepsLeft = b - 1
	aF = Fn12576(m)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	if P != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	m.StepsLeft = b - 1
	Fn12577(m)
	a = m.M
	b = m.StepsLeft
H:
	Q = c
d:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 24
	aK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	d = aL
	e = aM
	R = aN
	S = aO
	T = aQ
	U = aP
	goto g
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = A
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = z
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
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
	k = aX
	goto i
j:
	aZ = m.G0
	V = aZ - 32
	m.G0 = V
	a0 = 16910927
	q = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if a1 == q&255 {
		goto L
	}
	a2 = 16910928
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if a3 != q&255 {
	}
	W = a2
	X = 3
M:
	r = W
	Y = X
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if q&255 == a4 {
		goto O
	}
	Z = 1
	aa = Y - Z
	if aa != 0 {
		r = r + Z
		Y = aa
		goto N
	}
	ab = 0
P:
	B = ab
	s = q
	f = V
	goto k
L:
	W = a0
	X = 4
	goto M
O:
	ab = r
	goto P
l:
	if B == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	t = Fn12628(m, 1144)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		Q = 0
		goto d
	}
	C = 0
	base.MemoryFill(m, t, C, int32(112))
	ac = 43
	m.StepsLeft = b - 1
	ad = Fn12606(m, e, ac)
	a = m.M
	b = m.StepsLeft
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a6 == ac {
		goto R
	}
	ae = C
S:
	if ae == 0 {
		goto T
	}
	af = C
U:
	ag = 101
	m.StepsLeft = b - 1
	ah = Fn12606(m, e, ag)
	a = m.M
	b = m.StepsLeft
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a7 == ag {
		goto V
	}
	ai = 0
W:
	c = t
	aj = base.B2i32(ai == 0)
	g = af
	goto m
Q:
	*(*int32)(unsafe.Add(a, _consts[35])) = 28
	Q = 0
	goto d
R:
	ae = ad
	goto S
T:
	if s == 114 {
		goto X
	}
	D = 4
Y:
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	af = D
	goto U
X:
	D = 8
	goto Y
V:
	ai = ah
	goto W
n:
	if aj != 0 {
		l = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	u = f + 16
	goto o
p:
	m.StepsLeft = b - 1
	ba = Fn12356(m, d, 2, u)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		x = e
		y = u
		z = g
		A = 0
		goto a
	}
	al = ba
	goto q
r:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = bd
	goto s
u:
	n = e
	goto v
w:
	an = be
	goto x
y:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 1) != 0 {
		goto Z
	}
	o = n
aa:
	bj = m.G1
	if bj != 0 {
		goto ab
	}
	v = o & 1
ac:
	bk = m.G1
	if bk == 0 {
		goto ad
	}
	E = o
ae:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 2) != 0 {
		goto af
	}
	aq = E
ag:
	ar = aq
ah:
	bo = m.G1
	if bo == 0 {
		goto ai
	}
	at = g
aj:
	F = ar
	au = v
	G = at
	goto z
Z:
	m.StepsLeft = b - 1
	bh = Fn12356(m, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bi = m.G1
	if bi == ao {
		x = n
		y = l
		z = g
		A = ao
		goto a
	}
	o = bh
	goto aa
ab:
	v = l
	goto ac
ad:
	if v != 0 {
		ar = o
		goto ah
	}
	ap = o | 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	E = ap
	goto ae
af:
	m.StepsLeft = b - 1
	bm = Fn12356(m, d, 4, f)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		x = E
		y = v
		z = g
		A = 2
		goto a
	}
	aq = bm
	goto ag
ai:
	as = g | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	at = as
	goto aj
A:
	av = F
	goto B
C:
	aw = bp
	goto D
E:
	H = 0
	bs = m.G1
	if bs == 2 {
		goto ak
	}
	w = d
	ax = H
	ay = H
al:
	bA = m.G1
	if bA == 2 {
		goto am
	}
	az = H
an:
	bH = m.G1
	if bH == 0 {
		goto ao
	}
	K = ax
	p = ay
ap:
	bJ = m.G1
	aA = 0
	if base.B2i32(bJ == aA)|base.B2i32(az == aA) != 0 {
		goto aq
	}
	L = w
ar:
	bM = m.G1
	if bM == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = m.G1
	if bY == 1 {
		x = F
		y = au
		z = G
		A = 3
		goto a
	}
	aE = aD
	goto F
ak:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	by = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+8))
	w = bx
	ax = bz
	ay = by
	goto al
at:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(O))) = w
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = K
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	aD = 0
	goto e
am:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	az = bG
	goto an
ao:
	bI = m.G0
	J = bI - 32
	m.G0 = J
	K = J + 8
	p = J
	goto ap
aq:
	m.StepsLeft = b - 1
	bK = Fn12393(m, w, K)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto at
	}
	L = bK
	goto ar
as:
	if L != 0 {
		N = L
		goto c
	}
	aB = 59
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bN != 2 {
		N = aB
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if bO&36 != 0 {
		N = aB
		goto c
	}
	aC = 1
au:
	m.G0 = p + 32
	aD = aC
	goto e
c:
	*(*int32)(unsafe.Add(a, _consts[35])) = N
	aC = 0
	goto au
G:
	if aE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = c
	goto J
K:
	m.G0 = f + 32
	m.StepsLeft = b
	return Q
}
