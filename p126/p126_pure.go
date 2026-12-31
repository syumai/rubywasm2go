package p126

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p116"
	"unsafe"
)

func Fn68(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5113(m, 25281064, aV)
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
	cg = Fn5127(m, z)
	a = m.M
	b = m.StepsLeft
	ao = cg
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5126(m, z, ao, am)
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
	Fn9568(m, d)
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
	Fn5991(m, d, 2931, 0)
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
		Fn9429(m, a6)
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
	Fn9472(m, X)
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
	Fn5227(m, d)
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
	dp = Fn6037(m, c, D, ag)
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
	dt = Fn4080(m, c, e)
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
	Fn5113(m, 25281064, bm)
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
	dS = Fn5127(m, K)
	a = m.M
	b = m.StepsLeft
	aK = dS
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn5126(m, K, aK, aI)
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
	Fn5083(m, aM, 25189482, 0)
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
func Fn146(m *base.Module, l0 int32, l1 int32) int32 {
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
	bK = Fn4011(m, S, y)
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
	cn = Fn4221(m, G, W, W)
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
	cJ = Fn4031(m, o, l)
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
func Fn560(m *base.Module, l0 int32) int32 {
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
	aA = Fn559(m, f)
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
	aH = Fn10885(m, g, 42, H, x)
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
	aS = Fn10885(m, c, y, ab, z)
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
	aX = Fn10885(m, c, 47, ad, B)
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
	a1 = Fn10885(m, e, 43, ae, d)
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
func Fn636(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bc, bd, be, bf, bg, r, bh, bi, bj, bk, bl, bm, c, s, at int32
	var J, au, t, bn, bo, bp, bq, br, bs, bt, f, bu, bv, av, h, e int32
	var bw, K, aw, ax, L, X, g, bx, x, ay, Y, Z, aa, by, az, bz int32
	var bA, aA, aB, bB, aC, bC, y, N, aD, aE, u, i, aF, bD, z, bE int32
	var ab, bF, bG, bH, bI, bJ, A, bK, bL, bM, bN, B, d, aG, aH, bO int32
	var bP, bQ, bR, bS, bT, bU, O, bV, bW, aI, bX, P, v, bY, aJ, aK int32
	var bZ, b0, Q, b1, b2, C, b3, b4, aL, b5, R, b6, aM, aN, aO, b7 int32
	var b8, aP, aQ, b9, ac, ca, cb, ad, ae, af, cc, cd, ce, cf, cg, ch int32
	var D, ci, cj, ck, aR, cl, cm, S, cn, co, cp, T, cq, aS, ag, cr int32
	var cs, U, ct, cu, cv, ah, aT, cw, E, F, G, H, I, cx, aU, cy int32
	var cz, cA, cB, cC, aV, cD, cE, ai, aW, cF, cG, cH, cI, cJ, cK, cL int32
	var aX, cM, cN, aj, cO, ak, al, cP, aY, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, aZ, cY, cZ, c0, c1, c2, V, am, an, ao, ap, c3, c4, c5, a0 int32
	var a1, a2, a3, a4, c6, a5, c7, c8, c9, da, db, dc, dd, a6, de, df int32
	var dg, dh, di, dj, dk, a7, dl, dm, aq, dn, a8, a9, do, dp, dq, dr int32
	var ds, dt, du, ba, dv, dw, dx, dy, dz, dA, dB, j, k, l, n, o int32
	var p, dC, dD, dE, dF, dG, dH, w, dI, dJ, dK int32
	var dL, ar, dM, dN, W, dO, as, bb, dP int64
	q = 0
	bc = m.G1
	if bc == 2 {
		goto e
	}
	c = l0
	s = q
	at = q
	J = q
	au = q
	t = q
f:
	bn = m.G1
	if bn == 2 {
		goto g
	}
	f = q
h:
	bu = m.G1
	if bu == 0 {
		goto i
	}
	h = at
	e = au
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	L = h
	X = J
	g = t
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	Z = s
	aa = X
n:
	by = m.G1
	az = 0
	if base.B2i32(by == az)|base.B2i32(f == az) != 0 {
		goto o
	}
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	aA = Z
	aB = aa
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	aE = aA
	u = L
	i = aB
t:
	aF = aE
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = m.G1
	if bD != 0 {
		goto v
	}
	z = e + 16
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	S = z
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	T = S
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	ag = T
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	U = c
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	cv = m.G1
	if cv == 0 {
		goto J
	}
	ah = U
	aT = ag
K:
	cw = m.G1
	if cw == 0 {
		goto L
	}
	E = ah
	F = aT
	G = u
	H = i
	I = g
c:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	V = E
	am = F
	an = G
	ao = H
	ap = I
P:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	c5 = m.G1
	if c5 == 0 {
		goto S
	}
	a0 = V
	a1 = am
	a2 = an
	a3 = ao
	a4 = ap
T:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	dB = m.G1
	if dB == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bh
	s = bl
	at = bm
	J = bi
	au = bj
	t = bk
	goto f
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = p
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 24
	m.StepsLeft = b
	return 0
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	f = bt
	goto h
i:
	bv = m.G0
	av = bv - 32
	m.G0 = av
	h = base.B2i32(c == 0)
	e = av
	goto j
k:
	if h != 0 {
		E = c
		F = s
		G = h
		H = J
		I = t
		goto c
	}
	if c&3 != 0 {
		E = c
		F = s
		G = h
		H = J
		I = t
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&2048 != 0 {
		E = c
		F = s
		G = h
		H = K
		I = t
		goto c
	}
	if K&31 != 12 {
		V = c
		am = s
		an = h
		ao = K
		ap = t
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = aw & -2
	L = ax
	X = ax
	g = aw
	goto l
m:
	x = X
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(x == 25615092)
	if x == 25615092 {
		aA = ay
		aB = x
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if Y != 0 {
		x = Y
		goto X
	}
	Z = ay
	aa = Y
	goto n
o:
	m.StepsLeft = b - 1
	Fn5123(m, L, 25615092)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = c
		k = Z
		l = L
		n = aa
		o = g
		p = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = c + 20
	if g&1 == 0 {
		goto Y
	}
	y = aC
Z:
	N = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aD = base.B2i32(N == 0)
	if N == 0 {
		a0 = c
		a1 = aD
		a2 = y
		a3 = N
		a4 = g
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = -1
	aE = aD
	u = y
	i = N
	goto t
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	y = bC
	goto Z
v:
	z = aF
	goto w
x:
	ab = 0
	bF = m.G1
	if bF == 2 {
		goto aa
	}
	B = z
	d = i
	aG = ab
	aH = ab
	ar = 0
ab:
	bO = m.G1
	if bO == 2 {
		goto ac
	}
	O = ab
ad:
	bV = m.G1
	if bV == 0 {
		goto ae
	}
	P = aG
	v = aH
af:
	bY = m.G1
	aJ = 0
	if base.B2i32(bY == aJ)|base.B2i32(O == aJ) != 0 {
		goto ag
	}
	W = ar
ah:
	b0 = m.G1
	if b0 != 0 {
		goto ai
	}
	Q = base.B2i32(W < 0)
aj:
	b1 = m.G1
	if b1 == 0 {
		goto ak
	}
	C = Q
al:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(O == 1) != 0 {
		goto am
	}
	R = v
an:
	b6 = m.G1
	aM = 0
	if base.B2i32(b6 == aM)&base.B2i32(aM <= R) != 0 {
		aP = C
		aQ = R
		goto ao
	}
	aN = C
	aO = R
ap:
	b7 = m.G1
	if b7 == 0 {
		goto aq
	}
	aP = aN
	aQ = aO
ao:
	b9 = m.G1
	if b9 == 0 {
		goto ar
	}
as:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(O == 2) != 0 {
		goto at
	}
b:
	aR = 1
	cl = m.G1
	if cl == aR {
		j = c
		k = z
		l = u
		n = i
		o = g
		p = aR
		goto a
	}
	goto y
aa:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dL = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = bK
	d = bN
	aG = bL
	aH = bM
	ar = dL
	goto ab
d:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = af
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = as
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	goto b
ac:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	O = bU
	goto ad
ae:
	if d != 0 {
		aI = d + 44
		base.MemoryFill(m, aI, int32(0), int32(1024))
		bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
		P = bX
		v = aI
		goto af
	}
	m.StepsLeft = b - 1
	bW = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW))) = 28
	dM = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(B))) = dM
	goto b
ag:
	aK = 0
	m.StepsLeft = b - 1
	dN = Fn12487(m, P, 0, aK)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		ad = P
		ae = v
		as = ar
		af = aK
		goto d
	}
	W = dN
	goto ah
ai:
	Q = P
	goto aj
ak:
	if Q != 0 {
		aN = Q
		aO = v
		goto ap
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = b2
	goto al
am:
	m.StepsLeft = b - 1
	b4 = Fn12490(m, C, v, 1024)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b5 = m.G1
	if b5 == aL {
		ad = C
		ae = v
		as = W
		af = aL
		goto d
	}
	R = b4
	goto an
aq:
	dO = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(B))) = dO
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b8 | 2
	goto b
ar:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	goto as
at:
	m.StepsLeft = b - 1
	Fn261(m, B, d)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		ad = aP
		ae = aQ
		as = W
		af = 2
		goto d
	}
	goto b
z:
	bb = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bb
	if base.I32_wrap_i64(bb) == 0 {
		ah = c
		aT = z
		goto K
	}
	dP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dP
	S = e + 8
	goto A
B:
	m.StepsLeft = b - 1
	co = Fn258(m, i, S)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		j = c
		k = S
		l = u
		n = i
		o = g
		p = 2
		goto a
	}
	T = co
	goto C
D:
	aS = base.B2i32(T == 0)
	if T == 0 {
		aF = aS
		goto u
	}
	ag = aS
	goto E
F:
	cs = *(*int32)(unsafe.Add(a, _consts[5]))
	U = cs
	goto G
H:
	m.StepsLeft = b - 1
	Fn5083(m, U, 25291561, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = U
		k = ag
		l = u
		n = i
		o = g
		p = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	m.G0 = e + 32
	m.StepsLeft = b
	return ah
M:
	aU = 0
	cy = m.G1
	if cy == 2 {
		goto au
	}
	ai = 25316264
	aW = aU
av:
	cF = m.G1
	if cF == 2 {
		goto aw
	}
	aX = aU
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
	ak = ai
	al = aW
az:
	cP = m.G1
	aY = 0
	if base.B2i32(cP == aY)|base.B2i32(aX == aY) != 0 {
		goto aA
	}
aB:
	cR = m.G1
	if cR == 0 {
		goto aC
	}
aD:
	c1 = m.G1
	if c1 == 1 {
		j = E
		k = F
		l = G
		n = H
		o = I
		p = 4
		goto a
	}
	goto N
au:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aV)))
	cE = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ai = cD
	aW = cE
	goto av
aE:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ak
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = al
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	goto aD
aw:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aX = cL
	goto ax
ay:
	cN = m.G0
	aj = cN - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = cO
	al = aj
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5083(m, ak, 25203121, al)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn5124(m, V, 25238146)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		j = V
		k = am
		l = an
		n = ao
		o = ap
		p = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	a5 = 0
	c7 = m.G1
	if c7 == 2 {
		goto aF
	}
	a6 = a5
aG:
	de = m.G1
	if de == 2 {
		goto aH
	}
	a7 = a5
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
	aq = a6
aK:
	dn = m.G1
	a8 = 0
	if base.B2i32(dn == a8)|base.B2i32(a7 == a8) != 0 {
		goto aL
	}
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
aO:
	dA = m.G1
	if dA == 1 {
		j = a0
		k = a1
		l = a2
		n = a3
		o = a4
		p = 6
		goto a
	}
	goto V
aF:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a6 = dd
	goto aG
aP:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = a9
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ba = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + ba
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aq
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + ba
	goto aO
aH:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a7 = dk
	goto aI
aJ:
	dm = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = dm
	goto aK
aL:
	a9 = 0
	m.StepsLeft = b - 1
	Fn5083(m, aq, 25270122, a9)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn810(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aM, aN, aO, aP, aQ, v, aR, aS, aT, aU, aV, j, L, ad, ae int32
	var w, aW, aX, aY, aZ, a0, a1, a2, g, a3, a4, af, A, c, a5, ag int32
	var ah, d, a6, a7, B, a8, ai, N, a9, ba, bb, bc, bd, O, be, bf int32
	var bg, e, P, aj, bh, bi, bj, bk, bl, bm, bn, Q, bo, ak, R, k int32
	var bp, bq, br, al, am, bs, an, bt, bu, S, bv, T, bw, bx, ao, by int32
	var ap, C, bz, aq, ar, bA, bB, bC, bD, bE, bF, U, bG, bH, bI, as int32
	var bJ, D, bK, at, bL, au, bM, bN, l, av, aw, ax, V, W, bO, bP int32
	var E, bQ, ay, bR, bS, h, az, f, bT, bU, F, bV, bW, bX, bY, bZ int32
	var b0, aA, b1, b2, G, X, b3, b4, b5, b6, b7, b8, b9, ca, aB, cb int32
	var cc, aC, cd, ce, cf, cg, ch, ci, cj, aD, ck, cl, cm, aE, cn, i int32
	var co, n, cp, cq, cr, x, Y, aF, o, aG, H, I, Z, cs, ct, cu int32
	var aH, y, aa, cv, aI, cw, J, K, ab, cx, cy, cz, cA, aJ, aK, aL int32
	var cB, cC, ac, cD, cE, cF, p, q, r, s, t, cG, cH, cI, cJ, cK int32
	var cL, z, cM, cN, cO int32
	u = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	j = l0
	L = u
	ad = u
	ae = u
	w = u
i:
	aW = m.G1
	if aW == 2 {
		goto j
	}
	g = u
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	A = ad
	c = ae
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	ag = A
o:
	ah = L
	d = ag
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	B = ah
r:
	a8 = m.G1
	ai = 0
	if base.B2i32(a8 == ai)|base.B2i32(g == ai) != 0 {
		goto s
	}
	D = B
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	aw = D
	ax = d
v:
	V = aw
	W = ax
w:
	bO = m.G1
	if bO == 0 {
		goto x
	}
	E = j
y:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	h = E
	az = V
	f = W
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	F = az
E:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	i = F
G:
	co = m.G1
	if co != 0 {
		goto H
	}
	n = base.B2i32(i == 0)
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	H = h
	I = i
	Z = n
K:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	cu = m.G1
	if cu == 0 {
		goto N
	}
	aH = H
	y = I
	aa = Z
O:
	cv = m.G1
	if cv == 0 {
		goto P
	}
	J = aH
	K = y
	ab = aa
Q:
	cx = m.G1
	if cx == 0 {
		goto R
	}
S:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
U:
	cA = m.G1
	if cA == 0 {
		goto V
	}
	aJ = J
	aK = K
	aL = ab
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	ac = aJ
Y:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
aa:
	cF = m.G1
	if cF == 0 {
		goto ab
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
	v = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = aR
	L = aV
	ad = aS
	ae = aT
	w = aU
	goto i
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = t
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = s
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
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
	g = a2
	goto k
l:
	a4 = m.G0
	af = a4 - 32
	m.G0 = af
	A = base.B2i32(j == 2)
	c = af
	goto m
n:
	if A != 0 {
		V = L
		W = A
		goto w
	}
	ag = j
	goto o
q:
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	B = a7
	goto r
s:
	N = 0
	a9 = m.G1
	if a9 == 2 {
		goto ac
	}
	e = d
	P = B
	aj = N
ad:
	bh = m.G1
	if bh == 2 {
		goto ae
	}
	Q = N
af:
	bo = m.G1
	if bo == 0 {
		goto ag
	}
	R = N
	k = aj
ah:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto ai
	}
	if R != 0 {
		C = k
		goto c
	}
	if e&3 != 0 {
		C = k
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	al = base.B2i32(br&30 != 2)
aj:
	if al != 0 {
		goto ak
	}
	am = 1
al:
	if am != 0 {
		goto am
	}
	T = e
an:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(Q == 1) != 0 {
		goto ao
	}
	ap = k
ap:
	C = ap
c:
	bz = m.G1
	if bz == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		p = j
		q = B
		r = d
		s = w
		t = 0
		goto a
	}
	D = as
	goto t
ac:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	bf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e = be
	P = bf
	aj = bg
	goto ad
e:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ar
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = k
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	as = 0
	goto d
ae:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	Q = bn
	goto af
ag:
	ak = 0
	R = base.B2i32(e == ak)
	k = ak
	goto ah
ai:
	al = R
	goto aj
ak:
	am = bp
	goto al
am:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(Q == an) != 0 {
		goto ar
	}
	S = e
as:
	bv = m.G1
	if bv|S == 0 {
		C = k
		goto c
	}
	T = S
	goto an
ar:
	m.StepsLeft = b - 1
	bt = Fn10680(m, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aq = e
		ar = 0
		goto e
	}
	S = bt
	goto as
ao:
	m.StepsLeft = b - 1
	bx = Fn10725(m, T, P)
	a = m.M
	b = m.StepsLeft
	ao = 1
	by = m.G1
	if by == ao {
		aq = T
		ar = ao
		goto e
	}
	ap = bx
	goto ap
aq:
	as = C
	goto d
u:
	if D != 0 {
		h = j
		az = D
		f = d
		goto C
	}
	at = 2
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == bL {
		l = at
		goto f
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	if au == 0 {
		l = at
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d+52)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+au<<2-4)))
	l = bN
f:
	av = base.B2i32(l != 2)
	if l != 2 {
		ah = av
		d = l
		goto p
	}
	aw = av
	ax = l
	goto v
x:
	bP = *(*int32)(unsafe.Add(a, _consts[9]))
	E = bP
	goto y
z:
	m.StepsLeft = b - 1
	Fn5083(m, E, 25169681, 0)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bR = m.G1
	if bR == ay {
		p = E
		q = V
		r = W
		s = w
		t = ay
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bU = *(*int32)(unsafe.Add(a, _consts[7]))
	F = bU
	goto E
F:
	bW = m.G1
	if bW == 2 {
		goto at
	}
	G = f
	X = F
au:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto av
	}
	aB = 0
aw:
	if base.B2i32(b3 == 0)|base.B2i32(aB == 0) != 0 {
		goto ax
	}
	aC = G
ay:
	cd = m.G1
	if cd == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cn = m.G1
	if cn == 1 {
		p = h
		q = F
		r = f
		s = w
		t = 2
		goto a
	}
	i = aE
	goto G
at:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	G = b1
	X = b2
	goto au
aA:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = G
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = X
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aE = 0
	goto g
av:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aB = ca
	goto aw
ax:
	m.StepsLeft = b - 1
	cb = Fn10693(m, G, X, 2)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto aA
	}
	aC = cb
	goto ay
az:
	aE = aC
	goto g
H:
	n = w
	goto I
J:
	if n != 0 {
		o = n
		goto b
	}
	if i&3 != 0 {
		o = n
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq&31 != 12 {
		o = n
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = cr & -2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 25615576 {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if Y != 0 {
		x = Y
		goto aB
	}
	o = Y
b:
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	if h == f {
		J = h
		K = aG
		ab = o
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	H = c + 16
	I = aG
	Z = o
	goto K
aC:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aF != 0 {
		aH = h
		y = aF
		aa = x
		goto O
	}
	o = x
	goto b
L:
	m.StepsLeft = b - 1
	Fn5083(m, I, 25168535, H)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		p = H
		q = I
		r = f
		s = Z
		t = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	cw = base.B2i32(aI != 3)
	if aI != 3 {
		aJ = cw
		aK = y
		aL = aa
		goto W
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return y
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	goto S
T:
	m.StepsLeft = b - 1
	Fn5083(m, K, 25168584, c)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		p = J
		q = K
		r = f
		s = ab
		t = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cC = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = cC
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5083(m, ac, 25233871, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		p = ac
		q = aK
		r = f
		s = aL
		t = 5
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	u = 25179066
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
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	L = bk
	goto I
J:
	m.StepsLeft = f - 1
	bm = Fn9524(m, L, u, J, K)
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
	bB = *(*int32)(unsafe.Add(a, _consts[12]))
	x = bA
	y = bB
	goto p
q:
	N = 1
	m.StepsLeft = f - 1
	bD = Fn10885(m, x, y, N, h)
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
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bs = Fn4608(m, l)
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
	aD = *(*int32)(unsafe.Add(a, _consts[13]))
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
	bS = Fn4608(m, A)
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
	bV = *(*int32)(unsafe.Add(a, _consts[14]))
	if bV <= aK {
		W = 0
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[15])))
	W = bW
d:
	aM = W
	goto c
w:
	C = z
	goto x
y:
	m.StepsLeft = c - 1
	b9 = Fn8967(m, B, e, h, C)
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
	cF = Fn9016(m, G, aj, ak, H, H, al, am, an)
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
func Fn1842(m *base.Module, l0 int32) int32 {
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
	if z == 27709880 {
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
	Fn5123(m, o, 27709880)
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
	aR = Fn9527(m, t, 0)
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
	Fn5124(m, p, 25238374)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[16]))
	F = aZ
	goto I
J:
	m.StepsLeft = b - 1
	Fn5083(m, F, 25169620, 0)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[17]))
	G = a4
	goto O
P:
	m.StepsLeft = b - 1
	Fn5083(m, G, 25191789, 0)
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
	Fn1916(m, T, U)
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
func Fn1843(m *base.Module, l0 int32) int32 {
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
	if E == 27709880 {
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
	Fn5123(m, e, 27709880)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25404709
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
	av = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = av
	bi = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bj = Fn10832(m, bi)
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
	S = 1214
	T = c
	U = 1215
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
	az = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = az
	X = az
	Y = W
	goto ae
af:
	m.StepsLeft = b - 1
	bH = Fn5300(m, X, S, T, U, V)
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
	bW = Fn1919(m, o)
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
	Fn5124(m, r, 25238374)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[16]))
	I = b3
	goto G
H:
	m.StepsLeft = b - 1
	Fn5083(m, I, 25169620, 0)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[17]))
	J = b8
	goto M
N:
	m.StepsLeft = b - 1
	Fn5083(m, J, 25191789, 0)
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
	Fn5113(m, 25295800, C)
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
	cy = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	al = cy
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5292(m, al, B)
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
func Fn1915(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, a6, a7, a8, a9, ba, W, bb, bc, bd, c, aI, aJ, be, bf, bg int32
	var bh, bi, bj, bk, d, bl, aK, B, n, bm, aL, bn, aM, q, bo, bp int32
	var bq, br, bs, r, bt, bu, bv, bw, bx, s, o, aN, aO, X, by, bz int32
	var bA, bB, bC, bD, bE, C, bF, bG, aP, bH, bI, Y, e, bJ, D, bK int32
	var aQ, bL, bM, E, bN, bO, F, bP, bQ, aR, bR, Z, bS, bT, bU, aa int32
	var ab, ac, bV, aS, bW, bX, bY, ad, ae, af, ag, ah, bZ, b0, b1, b2 int32
	var b3, b4, t, b5, b6, b7, b8, b9, ca, cb, u, aT, cc, v, cd, ce int32
	var cf, cg, ch, w, ci, cj, ck, cl, cm, x, p, aU, aV, ai, cn, co int32
	var cp, cq, cr, cs, ct, G, cu, cv, aW, cw, cx, aj, f, cy, H, cz int32
	var aX, cA, cB, I, cC, cD, J, cE, cF, aY, cG, ak, cH, cI, cJ, al int32
	var am, an, cK, aZ, cL, cM, cN, ao, ap, aq, ar, as, cO, cP, cQ, cR int32
	var cS, cT, y, cU, cV, cW, a0, cX, cY, cZ, c0, K, z, c1, c2, c3 int32
	var L, c4, a1, k, N, c5, at, O, c6, c7, c8, au, c9, av, aw, da int32
	var ax, ay, db, a2, l, P, dc, az, Q, dd, de, df, aA, dg, aB, aC int32
	var dh, a3, a4, di, dj, dk, R, A, dl, dm, dn, S, do, T, aD, dp int32
	var dq, U, dr, ds, dt, aE, aF, a5, du, dv, aG, dw, dx, dy, g, h int32
	var i, j, dz, dA, dB, dC, dD, dE, aH, dF, dG, dH int32
	_, _ = bW, cL
	V = 0
	a6 = m.G1
	if a6 == 2 {
		goto k
	}
	c = l0
	aI = V
	aJ = V
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	d = V
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	B = aI
	n = aJ
p:
	bm = m.G1
	if n != 0 {
		goto q
	}
	aL = 1
r:
	if aL != 0 {
		goto s
	}
t:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto u
	}
	u = base.B2i32(B&2 == 0)
v:
	if u != 0 {
		goto w
	}
	aT = 1
x:
	if aT == 0 {
		ax = u
		ay = n
		goto d
	}
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	K = u
	z = n
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	L = K
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	k = L
	N = z
F:
	c5 = m.G1
	if c5 == 0 {
		goto G
	}
	O = N
H:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	au = k
J:
	c9 = m.G1
	if c9 == 0 {
		ax = au
		ay = O
		goto d
	}
	av = au
	aw = O
e:
	da = m.G1
	if da == 0 {
		goto K
	}
L:
	ax = av
	ay = aw
d:
	db = m.G1
	if db == 0 {
		goto M
	}
	l = ax
	P = ay
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	Q = P
P:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	aA = l
R:
	dg = m.G1
	if dg == 0 {
		a3 = aA
		a4 = Q
		goto S
	}
	aB = aA
	aC = Q
f:
	dh = m.G1
	if dh == 0 {
		goto T
	}
U:
	a3 = aB
	a4 = aC
S:
	di = m.G1
	if di == 0 {
		goto V
	}
	R = a3
	A = a4
W:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
	S = R
Y:
	do = m.G1
	if do == 0 {
		goto Z
	}
	T = S
	aD = A
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	U = c
ac:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
ae:
	dt = m.G1
	if dt == 0 {
		goto af
	}
	aE = U
	aF = T
	a5 = aD
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	aG = aE
ai:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
ak:
	dy = m.G1
	if dy == 0 {
		goto al
	}
	m.StepsLeft = b
	return
k:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	bc = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(W)+4))
	c = bb
	aI = bd
	aJ = bc
	goto l
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = j
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = g
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = i
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	m.StepsLeft = b
	return
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	d = bk
	goto n
o:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aK
	n = aK & 1
	goto p
q:
	aL = bm
	goto r
s:
	bn = m.G1
	aM = 0
	if base.B2i32(bn == aM)|base.B2i32(d == aM) != 0 {
		goto am
	}
an:
	b9 = m.G1
	if b9 == 0 {
		goto ao
	}
	goto t
am:
	q = 0
	bo = m.G1
	if bo == 2 {
		goto ap
	}
	s = 25347467
	o = q
	aN = q
	aO = q
	X = q
aq:
	by = m.G1
	if by == 2 {
		goto ar
	}
	C = q
as:
	bF = m.G1
	if bF == 0 {
		goto at
	}
	Y = aN
	e = aO
au:
	bJ = m.G1
	if bJ == 0 {
		goto av
	}
	D = Y
aw:
	bK = m.G1
	aQ = 0
	if base.B2i32(bK == aQ)|base.B2i32(C == aQ) != 0 {
		goto ax
	}
	E = D
ay:
	bN = m.G1
	if bN == 0 {
		goto az
	}
	F = X
aA:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(C == 1) != 0 {
		goto aB
	}
	Z = o
aC:
	bS = m.G1
	if bS == 0 {
		goto aD
	}
	aa = s
	ab = Z
	ac = E
aE:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(C == 2) != 0 {
		goto aF
	}
g:
	bY = m.G1
	if bY == 0 {
		goto aG
	}
h:
	b8 = m.G1
	if b8 == 1 {
		g = c
		h = B
		i = n
		j = 0
		goto a
	}
	goto an
ap:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bt
	o = bx
	aN = bu
	aO = bv
	X = bw
	goto aq
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ah
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ag
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	goto h
ar:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	C = bE
	goto as
at:
	bG = m.G0
	aP = bG - 16
	m.G0 = aP
	m.StepsLeft = b - 1
	bH = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Y = base.B2i32(bI&-3 == 0)
	e = aP
	goto au
av:
	if Y != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	D = e + 8
	goto aw
ax:
	m.StepsLeft = b - 1
	bL = Fn11149(m, D)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		ad = s
		ae = o
		af = D
		ag = X
		ah = 0
		goto b
	}
	E = bL
	goto ay
az:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = bO
	goto aA
aB:
	m.StepsLeft = b - 1
	bQ = Fn5091(m, 0, E, F, s, o)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bR = m.G1
	if bR == aR {
		ad = s
		ae = o
		af = E
		ag = F
		ah = aR
		goto b
	}
	Z = bQ
	goto aC
aD:
	bT = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	bU = *(*int32)(unsafe.Add(a, _consts[19]))
	aa = bT
	ab = bU
	ac = e + 12
	goto aE
aF:
	aS = 1
	m.StepsLeft = b - 1
	bW = Fn11004(m, aa, ab, aS, ac)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aS {
		ad = aa
		ae = ab
		af = ac
		ag = F
		ah = 2
		goto b
	}
	goto g
aG:
	m.G0 = e + 16
	goto h
ao:
	m.StepsLeft = b
	return
u:
	u = B
	goto v
w:
	aT = ca
	goto x
y:
	v = 0
	cd = m.G1
	if cd == 2 {
		goto aH
	}
	x = 25347824
	p = v
	aU = v
	aV = v
	ai = v
aI:
	cn = m.G1
	if cn == 2 {
		goto aJ
	}
	G = v
aK:
	cu = m.G1
	if cu == 0 {
		goto aL
	}
	aj = aU
	f = aV
aM:
	cy = m.G1
	if cy == 0 {
		goto aN
	}
	H = aj
aO:
	cz = m.G1
	aX = 0
	if base.B2i32(cz == aX)|base.B2i32(G == aX) != 0 {
		goto aP
	}
	I = H
aQ:
	cC = m.G1
	if cC == 0 {
		goto aR
	}
	J = ai
aS:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(G == 1) != 0 {
		goto aT
	}
	ak = p
aU:
	cH = m.G1
	if cH == 0 {
		goto aV
	}
	al = x
	am = ak
	an = I
aW:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(G == 2) != 0 {
		goto aX
	}
i:
	cN = m.G1
	if cN == 0 {
		goto aY
	}
j:
	a0 = 1
	cX = m.G1
	if cX == a0 {
		g = c
		h = u
		i = n
		j = a0
		goto a
	}
	goto z
aH:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = ci
	p = cm
	aU = cj
	aV = ck
	ai = cl
	goto aI
c:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = as
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ar
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	goto j
aJ:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	G = ct
	goto aK
aL:
	cv = m.G0
	aW = cv - 16
	m.G0 = aW
	m.StepsLeft = b - 1
	cw = Fn11027(m)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aj = base.B2i32(cx&-3 == 0)
	f = aW
	goto aM
aN:
	if aj != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	H = f + 8
	goto aO
aP:
	m.StepsLeft = b - 1
	cA = Fn11149(m, H)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ao = x
		ap = p
		aq = H
		ar = ai
		as = 0
		goto c
	}
	I = cA
	goto aQ
aR:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = cD
	goto aS
aT:
	m.StepsLeft = b - 1
	cF = Fn5091(m, 0, I, J, x, p)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cG = m.G1
	if cG == aY {
		ao = x
		ap = p
		aq = I
		ar = J
		as = aY
		goto c
	}
	ak = cF
	goto aU
aV:
	cI = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	cJ = *(*int32)(unsafe.Add(a, _consts[19]))
	al = cI
	am = cJ
	an = f + 12
	goto aW
aX:
	aZ = 1
	m.StepsLeft = b - 1
	cL = Fn11004(m, al, am, aZ, an)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aZ {
		ao = al
		ap = am
		aq = an
		ar = J
		as = 2
		goto c
	}
	goto i
aY:
	m.G0 = f + 16
	goto j
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	K = c + 20
	z = c0
	goto B
C:
	m.StepsLeft = b - 1
	c2 = m.T0[z].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = c
		h = K
		i = z
		j = 2
		goto a
	}
	L = c2
	goto D
E:
	if L != 0 {
		T = L
		aD = z
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 8589934593
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = a1
	N = base.B2i32(a1 == 2)
	goto F
G:
	if N != 0 {
		av = k
		aw = N
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if at != 0 {
		av = k
		aw = at
		goto e
	}
	O = at
	goto H
I:
	m.StepsLeft = b - 1
	c7 = Fn9527(m, k, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		g = c
		h = k
		i = O
		j = 3
		goto a
	}
	au = c7
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	goto L
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = a2
	P = base.B2i32(a2 == 2)
	goto N
O:
	if P != 0 {
		aB = l
		aC = P
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if az != 0 {
		aB = l
		aC = az
		goto f
	}
	Q = az
	goto P
Q:
	m.StepsLeft = b - 1
	de = Fn9527(m, l, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = c
		h = l
		i = Q
		j = 4
		goto a
	}
	aA = de
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	goto U
V:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	R = c + 20
	A = dk
	goto W
X:
	m.StepsLeft = b - 1
	dm = m.T0[A].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		g = c
		h = R
		i = A
		j = 5
		goto a
	}
	S = dm
	goto Y
Z:
	if S != 0 {
		aE = c
		aF = S
		a5 = A
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return
ab:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = dq
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1916(m, T, U)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		g = U
		h = T
		i = aD
		j = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(aE)+44))
	aG = dv
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1916(m, aF, aG)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = aG
		h = aF
		i = a5
		j = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2073(m *base.Module, l0 int32, l1 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, _consts[20]))
	J = a1
	goto j
k:
	m.StepsLeft = b - 1
	a3 = Fn7645(m, A, J)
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
	if K == 27710228 {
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
	Fn5123(m, k, 27710228)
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
	Fn5145(m, d, 25187828)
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
	cx = Fn4280(m, d)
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
	cy = Fn7692(m, d)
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
	Fn5145(m, d, 25187828)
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
	bL = Fn7669(m, d, av, 25187828, 3505)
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
	Fn1995(m, e, 0, 5, az)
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
	Fn5083(m, L, 25298628, 0)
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
	Fn5124(m, x, 25217991)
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
	Fn5083(m, aa, 25186780, 0)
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
func Fn2151(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, as, at, au, av, aw, D, ax, ay, az, e, n, T, aA, aB, aC int32
	var aD, aE, aF, aG, d, aH, o, U, aI, b, p, aJ, V, aK, aL, aM int32
	var aN, aO, aP, aQ, q, aR, aS, aT, aU, aV, aW, aX, E, aY, W, aZ int32
	var a0, r, a1, a2, X, a3, Y, a4, Z, aa, a5, a6, a7, a8, a9, ab int32
	var ba, bb, bc, bd, be, ac, bf, s, bg, ad, bh, f, bi, bj, ae, bk int32
	var t, bl, F, bm, bn, bo, bp, bq, u, br, bs, bt, bu, G, g, af int32
	var ag, bv, bw, bx, by, bz, bA, bB, H, bC, bD, ah, bE, h, I, bF int32
	var ai, bG, bH, J, bI, v, bJ, K, bK, bL, aj, bM, ak, al, bN, bO int32
	var bP, bQ, bR, bS, w, bT, bU, bV, am, bW, i, an, bX, x, bY, bZ int32
	var b0, b1, b2, b3, L, b4, b5, b6, y, z, N, b7, b8, b9, ca, cb int32
	var cc, cd, A, ce, ao, cf, cg, B, ch, ap, ci, cj, ck, cl, cm, O int32
	var P, cn, co, cp, cq, cr, cs, Q, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, R, cF, cG, cH, cI, cJ, cK, cL, cM, aq, cN, cO int32
	var cP, cQ, cR, cS, cT, ar, cU, cV, cW, cX, cY, cZ, c0, j, k, l int32
	var c1, c2, c3, c4, c5, c6, S, c7, c8, c9 int32
	_ = ck
	C = 0
	as = m.G1
	if as == 2 {
		goto i
	}
	e = l0
	n = l1
	T = C
j:
	aA = m.G1
	if aA == 2 {
		goto k
	}
	d = C
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	o = T
	U = C
n:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	p = o
p:
	aJ = m.G1
	V = 0
	if base.B2i32(aJ == V)|base.B2i32(d == V) != 0 {
		goto q
	}
	s = p
r:
	bg = m.G1
	if base.B2i32(bg == 0)&base.B2i32(s != 2) != 0 {
		f = s
		goto s
	}
	ad = s
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	f = ad
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	t = e
w:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	i = f
y:
	an = 1
	bX = m.G1
	if bX != 0 {
		goto z
	}
	x = n<<(uint(an)%32) | an
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 4) != 0 {
		goto D
	}
E:
	c0 = m.G1
	if c0 == 0 {
		goto F
	}
	m.StepsLeft = c
	return
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	ay = *(*int32)(unsafe.Add(a, uint32(D)+4))
	az = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e = ax
	n = ay
	T = az
	goto j
b:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = l
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	m.StepsLeft = c
	return
k:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	d = aG
	goto l
m:
	o = 25229245
	U = n & 255
	goto n
o:
	switch U {
	case 0:
		ad = o
		goto t
	case 1:
		b = o
		goto a
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8:
		goto M
	case 9:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	case 16:
		goto U
	case 17:
		goto V
	case 18:
		goto W
	case 19:
		goto X
	case 20:
		goto Y
	case 21:
		goto Z
	case 22:
		goto aa
	case 23:
		goto ab
	case 24:
		goto ac
	case 25:
		goto ad
	case 26:
		goto ae
	default:
	}
	b = 25229267
a:
	p = b
	goto p
ae:
	b = 25229055
	goto a
ad:
	b = 25229086
	goto a
ac:
	b = 25228772
	goto a
ab:
	b = 25228797
	goto a
aa:
	b = 25229137
	goto a
Z:
	b = 25229030
	goto a
Y:
	b = 25228978
	goto a
X:
	b = 25228743
	goto a
W:
	b = 25229005
	goto a
V:
	b = 25229192
	goto a
U:
	b = 25228566
	goto a
T:
	b = 25228885
	goto a
S:
	b = 25228858
	goto a
R:
	b = 25228912
	goto a
Q:
	b = 25229110
	goto a
P:
	b = 25228689
	goto a
O:
	b = 25229224
	goto a
N:
	b = 25228715
	goto a
M:
	b = 25228638
	goto a
L:
	b = 25228613
	goto a
K:
	b = 25229167
	goto a
J:
	b = 25228590
	goto a
I:
	b = 25228665
	goto a
H:
	b = 25228829
	goto a
G:
	b = 25228935
	goto a
q:
	aK = m.G1
	if aK == 2 {
		goto af
	}
	q = p
ag:
	aR = m.G1
	if aR == 2 {
		goto ah
	}
	E = 0
ai:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(E == W) != 0 {
		goto aj
	}
	r = q
ak:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(E == 1) != 0 {
		goto al
	}
	Y = r
am:
	a4 = m.G1
	if a4 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bf = m.G1
	if bf == 1 {
		j = e
		k = p
		l = 0
		goto b
	}
	s = ac
	goto r
af:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	q = aQ
	goto ag
e:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + ab
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + ab
	ac = 0
	goto d
ah:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	E = aX
	goto ai
aj:
	m.StepsLeft = c - 1
	aZ = Fn9550(m, q)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		Z = q
		aa = 0
		goto e
	}
	r = aZ
	goto ak
al:
	m.StepsLeft = c - 1
	a2 = Fn10617(m, r)
	a = m.M
	c = m.StepsLeft
	X = 1
	a3 = m.G1
	if a3 == X {
		Z = r
		aa = X
		goto e
	}
	Y = a2
	goto am
an:
	ac = Y
	goto d
u:
	m.StepsLeft = c
	return
v:
	m.StepsLeft = c - 1
	bj = Fn2358(m, e)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bk = m.G1
	if bk == ae {
		j = e
		k = f
		l = ae
		goto b
	}
	t = bj
	goto w
x:
	F = 0
	bm = m.G1
	if bm == 2 {
		goto ao
	}
	G = f
	g = t
	af = F
	ag = F
ap:
	bv = m.G1
	if bv == 2 {
		goto aq
	}
	H = F
ar:
	bC = m.G1
	if bC == 0 {
		goto as
	}
	h = af
	I = ag
at:
	bF = m.G1
	ai = 0
	if base.B2i32(bF == ai)|base.B2i32(H == ai) != 0 {
		goto au
	}
	J = g
av:
	bI = m.G1
	if bI == 0 {
		goto aw
	}
	v = J
ax:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(H == 1) != 0 {
		goto ay
	}
	aj = v
az:
	bM = m.G1
	if bM == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G1
	if bW == 1 {
		j = t
		k = f
		l = 2
		goto b
	}
	i = am
	goto y
ao:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = br
	g = bu
	af = bs
	ag = bt
	goto ap
g:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = al
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	am = 0
	goto f
aq:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	H = bB
	goto ar
as:
	bD = m.G0
	ah = bD - 16
	m.G0 = ah
	m.StepsLeft = c - 1
	bE = Fn12728(m, g)
	a = m.M
	c = m.StepsLeft
	h = ah
	I = bE
	goto at
au:
	m.StepsLeft = c - 1
	bG = Fn9546(m, g, I)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ak = g
		al = 0
		goto g
	}
	J = bG
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	v = h + 12
	goto ax
ay:
	K = 1
	m.StepsLeft = c - 1
	bK = Fn7660(m, K, v, G)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == K {
		ak = v
		al = K
		goto g
	}
	aj = bK
	goto az
aA:
	m.G0 = h + 16
	am = aj
	goto f
z:
	x = t
	goto A
B:
	bZ = m.G1
	if bZ == 2 {
		goto aB
	}
	y = i
	z = 25276163
	N = x
aC:
	b7 = m.G1
	if b7 == 2 {
		goto aD
	}
	A = 0
aE:
	ce = m.G1
	ao = 0
	if base.B2i32(ce == ao)|base.B2i32(A == ao) != 0 {
		goto aF
	}
	B = z
aG:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(A == 1) != 0 {
		goto aH
	}
aI:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(A == 2) != 0 {
		goto aJ
	}
aK:
	cm = m.G1
	if cm == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cw = m.G1
	if cw == 1 {
		j = x
		k = i
		l = 3
		goto b
	}
	goto C
aB:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	y = b4
	z = b5
	N = b6
	goto aC
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	goto h
aD:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	A = cd
	goto aE
aF:
	m.StepsLeft = c - 1
	cf = Fn9998(m, z)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		O = z
		P = 0
		goto c
	}
	B = cf
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn10709(m, y)
	a = m.M
	c = m.StepsLeft
	ap = 1
	ci = m.G1
	if ci == ap {
		O = B
		P = ap
		goto c
	}
	goto aI
aJ:
	m.StepsLeft = c - 1
	ck = Fn10713(m, y, B, N)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		O = B
		P = 2
		goto c
	}
	goto aK
D:
	cy = m.G1
	if cy == 2 {
		goto aL
	}
	R = i
aM:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto aN
	}
	aq = 0
aO:
	if base.B2i32(cF == 0)|base.B2i32(aq == 0) != 0 {
		goto aP
	}
aQ:
	cO = m.G1
	if cO == 0 {
		goto aR
	}
aS:
	cZ = m.G1
	if cZ == 1 {
		j = x
		k = i
		l = 4
		goto b
	}
	goto E
aL:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	R = cE
	goto aM
aT:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + ar
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = R
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + ar
	goto aS
aN:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aq = cM
	goto aO
aP:
	m.StepsLeft = c - 1
	Fn5281(m, R, 6, 10)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2169(m *base.Module) {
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
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	k = aC
	goto m
n:
	m.StepsLeft = b - 1
	aE = Fn9997(m, 25222076, 6)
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
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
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
	aZ = Fn4438(m, H, I, x)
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
	Fn11122(m, y)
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
	*(*int32)(unsafe.Add(a, _consts[23])) = l
	goto u
v:
	Z = 0
	bg = m.G1
	if bg == 2 {
		goto aj
	}
	e = l
	z = 1358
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
	Fn4407(m, e, 5034, z)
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
	Fn5086(m, e, 2)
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
	bE = *(*int32)(unsafe.Add(a, _consts[10]))
	L = bE
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5083(m, L, 25192947, 0)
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
	bT = *(*int32)(unsafe.Add(a, _consts[23]))
	o = bT
	goto y
z:
	m.StepsLeft = b - 1
	bV = Fn9997(m, 25255344, 10)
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
	Fn4485(m, o, p, 1359, aj)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[23]))
	q = b0
	goto E
F:
	m.StepsLeft = b - 1
	b2 = Fn9997(m, 25223144, 4)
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
	Fn4485(m, q, r, 1360, ak)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[23]))
	s = b7
	goto K
L:
	m.StepsLeft = b - 1
	b9 = Fn9997(m, 25247058, 6)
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
	Fn4485(m, s, t, 1361, 0)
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
	ce = *(*int32)(unsafe.Add(a, _consts[23]))
	u = ce
	goto Q
R:
	al = 9
	m.StepsLeft = b - 1
	cg = Fn9997(m, 25251185, al)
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
	Fn4485(m, u, v, 1362, 0)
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
	cl = *(*int32)(unsafe.Add(a, _consts[23]))
	C = cl
	goto W
X:
	m.StepsLeft = b - 1
	cn = Fn9997(m, 25177368, 9)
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
	Fn4485(m, C, P, 1363, 0)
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
func Fn2194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if D == 27710548 {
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
	Fn5123(m, w, 27710548)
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
	bF = Fn10851(m, F, S, T)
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
	Fn5257(m, V)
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
	ay = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ay
	bY = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	bZ = Fn10832(m, bY)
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
	cg = *(*int32)(unsafe.Add(a, _consts[24]))
	I = cg
	goto ay
az:
	aE = 0
	m.StepsLeft = b - 1
	ci = Fn8100(m, I, aE)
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
	Fn5653(m, e, i)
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
	aK = 1399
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
	Fn5124(m, e, 25263961)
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
	L = 25229267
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
	cV = Fn9550(m, L)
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
	cY = Fn10617(m, N)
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
	Fn5083(m, ag, 25263849, 0)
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
func Fn2345(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, V, W, X, Y, Z, k, aa, ab, ac, ad, e, D, l, E, ae int32
	var af, ag, ah, ai, aj, ak, f, al, am, an, n, b, ao, F, t, ap int32
	var G, aq, ar, H, as, at, o, au, av, u, aw, I, J, v, ax, ay int32
	var K, az, w, aA, L, aB, N, O, x, aC, P, d, y, aD, p, aE int32
	var aF, aG, aH, aI, aJ, Q, R, z, aK, aL, aM, A, aN, aO, q, aP int32
	var aQ, r, aR, aS, aT, B, aU, aV, aW, aX, aY, S, T, U, aZ, a0 int32
	var C, a1, a2, a3, a4, a5, a6, g, h, i, a7, a8, a9, ba, bb, bc int32
	var s, bd, be, bf int32
	_, _ = aV, aX
	j = 0
	V = m.G1
	if V == 2 {
		goto f
	}
	e = l0
	D = j
	l = j
	E = j
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	f = j
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	n = D
	b = E
k:
	ao = m.G1
	if n != 0 {
		goto l
	}
	F = 1
m:
	t = 0
	ap = m.G1
	if base.B2i32(ap == t)|base.B2i32(f == t) != 0 {
		goto n
	}
	G = t
o:
	if G != 0 {
		goto p
	}
	H = n
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	o = H
s:
	au = m.G1
	if au == 0 {
		goto t
	}
	u = o
u:
	aw = m.G1
	if aw|u == 0 {
		goto v
	}
	v = u
w:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	w = v
y:
	aA = m.G1
	if aA == 0 {
		x = w
		goto c
	}
	L = w
z:
	aB = m.G1
	if aB == 0 {
		goto A
	}
	O = L
B:
	x = O
c:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	d = x
	y = l
D:
	aD = m.G1
	if aD == 0 {
		goto E
	}
	p = y
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	z = p
H:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	aM = m.G1
	if aM == 0 {
		goto b
	}
	A = z
d:
	aN = m.G1
	if aN == 0 {
		goto K
	}
	q = A
L:
	aP = m.G1
	if aP == 0 {
		goto M
	}
	r = q
N:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	B = r
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	T = B
R:
	U = T
S:
	aZ = m.G1
	if aZ == 0 {
		goto T
	}
	C = U
U:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto W
	}
e:
	a4 = m.G1
	if a4 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = aa
	D = ad
	l = ab
	E = ac
	goto g
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = i
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	m.StepsLeft = c
	return 0
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = ak
	goto i
j:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+151)))
	n = base.B2i32(an != 2)
	b = am
	goto k
l:
	F = ao
	goto m
n:
	G = F
	goto o
p:
	m.StepsLeft = c - 1
	aq = Fn2418(m, e)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		g = n
		h = l
		i = 0
		goto a
	}
	H = aq
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(e)+32))
	o = base.B2i32(at < 0)
	goto s
t:
	if o != 0 {
		x = o
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+312))
	u = av
	goto u
v:
	I = *(*int32)(unsafe.Add(a, uint32(e)+124))
	J = base.B2i32(I == 0)
	if I == 0 {
		L = J
		goto z
	}
	v = J
	goto w
x:
	m.StepsLeft = c - 1
	ay = Fn2343(m, e)
	a = m.M
	c = m.StepsLeft
	K = 1
	az = m.G1
	if az == K {
		g = v
		h = l
		i = K
		goto a
	}
	w = ay
	goto y
A:
	N = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = N
	goto B
C:
	P = *(*int32)(unsafe.Add(a, uint32(e)+124))
	d = P
	y = base.B2i32(P == 0)
	goto D
E:
	if y != 0 {
		goto e
	}
	p = base.B2i32(b == 0)
	goto F
G:
	if p != 0 {
		A = p
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(aF) <= uint32(d) {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(aG) <= uint32(d) {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(aI)) {
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = aJ
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		goto b
	}
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+552))
	R = base.B2i32(Q == 0)
	if Q == 0 {
		A = R
		goto d
	}
	z = R
	goto H
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	goto b
I:
	m.StepsLeft = c - 1
	Fn2275(m, b, d)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		g = d
		h = z
		i = 2
		goto a
	}
	goto J
K:
	aO = *(*int32)(unsafe.Add(a, _consts[25]))
	q = base.B2i32(aO == 0)
	goto L
M:
	if q != 0 {
		U = q
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[27]))
	r = aQ
	goto N
O:
	m.StepsLeft = c - 1
	aS = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		g = d
		h = r
		i = 3
		goto a
	}
	B = aS
	goto P
Q:
	aV = 28484856
	aW = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aW - B
	aX = 28484892
	aY = *(*int32)(unsafe.Add(a, _consts[29]))
	S = aY - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = S
	T = S
	goto R
T:
	a0 = *(*int32)(unsafe.Add(a, _consts[26]))
	C = a0
	goto U
V:
	m.StepsLeft = c - 1
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		g = d
		h = C
		i = 4
		goto a
	}
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 0
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c
	return a5 & a6
}
func Fn2397(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2445(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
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
	aD = Fn2351(m, p, 25252884, -1, B, 0)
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
	Fn2436(m, o, d, r, q, j)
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
	G = base.B2i32(W != 1444)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[27]))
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
	if aa == 1445 {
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
func Fn2665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, o, p, q, r, e, b, s, t, u, v, w, x int32
	var y, z, c, A, B, C, D, h, W, X, Y, Z, E, aa, i, ab int32
	var ac int32
	var F, G, H, I, J, K, L, N, ad, f, g, O, P, Q, R, S int64
	var T, U, V, ae, d, af int64
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	F = base.I64_extend_i32_u(j) & 255
	if 0 <= j {
		b = l1
		g = F
	} else {
		k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		G = base.I64_extend_i32_u(k&127) | F<<7&16256
		if 0 <= k {
			f = G
			e = l1 + 1
		} else {
			l = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			H = base.I64_extend_i32_u(l&127) | G<<7
			if 0 <= l {
				f = H
				e = l1 + 2
			} else {
				n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				I = base.I64_extend_i32_u(n&127) | H<<7
				if 0 <= n {
					f = I
					e = l1 + 3
				} else {
					o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					J = base.I64_extend_i32_u(o&127) | I<<7
					if 0 <= o {
						f = J
						e = l1 + 4
					} else {
						p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						K = base.I64_extend_i32_u(p&127) | J<<7
						if 0 <= p {
							f = K
							e = l1 + 5
						} else {
							q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							L = base.I64_extend_i32_u(q&127) | K<<7
							if 0 <= q {
								f = L
								e = l1 + 6
							} else {
								r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								N = base.I64_extend_i32_u(r&127) | L<<7
								if 0 <= r {
									f = N
									e = l1 + 7
								} else {
									ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
									f = ad&127 | N<<7
									e = l1 + 8
								}
							}
						}
					}
				}
			}
		}
		b = e
		g = f & 4294967295
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	O = base.I64_extend_i32_u(s) & 255
	if 0 <= s {
		d = O
		c = b + 1
	} else {
		t = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
		P = base.I64_extend_i32_u(t)&255 ^ O<<7
		if t < 0 {
			u = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
			Q = base.I64_extend_i32_u(u)&255 ^ P<<7
			if u < 0 {
				v = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
				R = base.I64_extend_i32_u(v)&255 ^ Q<<7 ^ 270548992
				if 0 <= v {
					d = R
					c = b + 4
				} else {
					w = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
					S = base.I64_extend_i32_u(w)&255 ^ R<<7 ^ 16384
					if 0 <= w {
						d = S
						c = b + 5
					} else {
						x = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
						T = base.I64_extend_i32_u(x)&255 ^ S<<7 ^ 16384
						if 0 <= x {
							d = T
							c = b + 6
						} else {
							y = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
							U = base.I64_extend_i32_u(y)&255 ^ T<<7 ^ 16384
							if 0 <= y {
								d = U
								c = b + 7
							} else {
								z = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
								V = base.I64_extend_i32_u(z)&255 ^ U<<7 ^ 16384
								if 0 <= z {
									d = V
									c = b + 8
								} else {
									ae = int64(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
									d = ae | V<<8 ^ 32768
									c = b + 9
								}
							}
						}
					}
				}
			} else {
				d = Q ^ 2113536
				c = b + 3
			}
		} else {
			d = P & 16383
			c = b + 2
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
	A = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = A
	B = c + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B
	af = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint64(g) <= uint64(af) {
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(g)
		C = B - l1 + A
		if C&65532 != 0 {
			D = C
		} else {
			D = 4
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(D)
		return
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	Z = base.I32_rem_u_s(W-h, Y-4)
	E = h + Z
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if aa < E {
		i = h
	} else {
		i = E
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(i)
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = ab + i - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(ac)
	return
}
func Fn2695(m *base.Module, l0 int32) int32 {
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
	a1 = Fn2696(m, j, l, t)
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
func Fn2730(m *base.Module, l0 int32) int32 {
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
	aO = Fn2733(m, b)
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
	Fn2734(m, b, b, j, u)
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
	Fn2731(m, r, w, 5, q, x)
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
	Fn2731(m, r, J, 5, q, A)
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
func Fn2742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2275(m, d, b)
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
	aX = *(*int32)(unsafe.Add(a, _consts[25]))
	w = base.B2i32(aX == 0)
	goto B
C:
	if w != 0 {
		ag = w
		y = g
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[27]))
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
	a4 = 28484856
	ac = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = ac - K
	a5 = 28484892
	a6 = *(*int32)(unsafe.Add(a, _consts[29]))
	ad = a6 - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = ad
	ae = ad
	af = ac
	goto H
J:
	a8 = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn2854(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aU = Fn2303(m, c, k)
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
	aY = Fn2287(m, k)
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
	Fn2275(m, c, e)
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
	be = *(*int32)(unsafe.Add(a, _consts[25]))
	H = base.B2i32(be == 0)
	goto H
I:
	if H != 0 {
		as = H
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, _consts[27]))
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
	bl = 28484856
	bm = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bm - S
	bn = 28484892
	bo = *(*int32)(unsafe.Add(a, _consts[29]))
	aq = bo - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = aq
	ar = aq
	goto N
P:
	bq = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn3210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2347(m, r, 25167726, Q)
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
	aJ = Fn2303(m, b, v)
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
	Fn2347(m, E, 25167726, 0)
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
func Fn3596(m *base.Module, l0 int32) {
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
	Fn2352(m, c)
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
	ci = Fn2348(m, c, g, 0)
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
	Fn2352(m, j)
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
	Fn2352(m, l)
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
	Fn2352(m, n)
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
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bt = Fn3626(m, e, W, az)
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
	bC = Fn2296(m, o, ai)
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
	aF = 25328833
	goto V
C:
	aG = 0
	m.StepsLeft = b - 1
	bH = Fn2939(m, c, aG, Y, aG)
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
	Fn2951(m, e, f, g)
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
	bT = Fn2941(m, c, d, q+12, al)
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
	bX = Fn2941(m, c, w, q+12, ap)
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
	Fn2352(m, x)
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
	Fn2980(m, c)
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
func Fn3676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ar, as, at, au, av, e, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var h, c, J, K, L, N, R, S, i, aF, aG, aH, aI, aJ, aK, aL int32
	var j, aM, aN, T, aO, g, o, aP, U, V, W, aQ, aR, p, aS, aT int32
	var aU, X, aV, q, aW, aX, Y, A, aY, aZ, B, a0, Z, aa, a1, a2 int32
	var C, a3, D, a4, ab, E, a5, O, k, ac, ad, ae, af, P, ag, ah int32
	var ai, Q, aj, ak, a6, r, al, a7, s, t, a8, am, a9, ba, bb, F int32
	var bc, bd, G, be, an, H, bf, bg, bh, d, bi, ao, ap, bj, aq, u int32
	var bk, v, w, x, y, bl, bm, bn, bo, bp, bq, f, br, bs, bt int32
	var bu, l, I, z int64
	n = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	h = l0
	c = l1
	J = l2
	K = l3
	L = l4
	N = n
	R = n
	S = n
	l = 0
	i = n
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	j = n
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	g = R
	o = S
k:
	aP = m.G1
	U = 0
	if base.B2i32(aP == U)|base.B2i32(j == U) != 0 {
		goto l
	}
	p = N
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
o:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	q = p
q:
	aW = m.G1
	if aW|q == 0 {
		goto r
	}
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
	B = q
t:
	a0 = m.G1
	if B != 0 {
		goto u
	}
	Z = 1
v:
	if Z == 0 {
		u = B
		goto b
	}
	aa = B
w:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	s = aa
	t = g
y:
	a8 = m.G1
	if s != 0 {
		goto z
	}
	am = 1
A:
	if am == 0 {
		G = s
		goto e
	}
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	F = s
C:
	bc = m.G1
	if bc == 0 {
		goto D
	}
	G = F
e:
	be = m.G1
	if be == 0 {
		goto E
	}
	I = l
	H = i
F:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	d = t
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	aq = G
J:
	u = aq
b:
	bk = m.G1
	if bk == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 44
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bu = *(*int64)(unsafe.Add(a, uint32(e)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = aw
	c = aE
	J = ax
	K = ay
	L = az
	N = aA
	R = aB
	S = aC
	l = bu
	i = aD
	goto g
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = x
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 44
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
	j = aL
	goto i
j:
	aN = m.G0
	T = aN - 16
	m.G0 = T
	aO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	g = aO
	o = T
	goto k
l:
	V = 1
	W = 0
	m.StepsLeft = b - 1
	aQ = Fn2578(m, g, c, -1, V, W)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == V {
		v = N
		w = g
		z = l
		x = i
		y = W
		goto a
	}
	p = aQ
	goto m
n:
	if p != 0 {
		aa = p
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	goto o
p:
	m.StepsLeft = b - 1
	aU = Fn2308(m, 25208853, o)
	a = m.M
	b = m.StepsLeft
	X = 1
	aV = m.G1
	if aV == X {
		v = p
		w = g
		z = l
		x = i
		y = X
		goto a
	}
	q = aU
	goto q
r:
	u = 7
	goto b
s:
	Y = 1
	A = 0
	m.StepsLeft = b - 1
	aY = Fn2577(m, g, c, -1, Y, q, 1466, A, A, A, A, 1444)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == Y {
		v = q
		w = g
		z = l
		x = i
		y = 2
		goto a
	}
	B = aY
	goto t
u:
	Z = a0
	goto v
x:
	if c&3 == 0 {
		k = c
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a2 == 0 {
		goto L
	}
	C = c + 1
	if C&3 == 0 {
		k = C
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a3 == 0 {
		r = C
		goto d
	}
	D = c + 2
	if D&3 == 0 {
		k = D
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a4 == 0 {
		r = D
		goto d
	}
	ab = 3
	E = c + ab
	if E&ab == 0 {
		k = E
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a5 == 0 {
		r = E
		goto d
	}
	O = c + 4
	if O&3 != 0 {
		r = O
		goto d
	}
	k = O
c:
	ac = k - 5
	ad = k - 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 4
	af = ac + ae
	P = ad + ae
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = P
		goto M
	}
	ai = af
	Q = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a6 != 0 {
		ai = ak
		Q = Q + aj
		goto N
	}
	r = ak
d:
	al = r - c
O:
	a7 = *(*int32)(unsafe.Add(a, _consts[30]))
	s = a7
	t = al
	goto y
L:
	al = 0
	goto O
z:
	am = a8
	goto A
B:
	m.StepsLeft = b - 1
	ba = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		v = s
		w = t
		z = l
		x = i
		y = 3
		goto a
	}
	F = ba
	goto C
D:
	bd = base.B2i32(F == 0)
	if F == 0 {
		G = bd
		goto e
	}
	u = 7
	goto b
E:
	an = t + 1
	I = base.I64_extend_i32_u(an) + 24
	H = an
	goto F
G:
	m.StepsLeft = b - 1
	bg = Fn2287(m, I)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		v = G
		w = t
		z = I
		x = H
		y = 4
		goto a
	}
	d = bg
	goto H
I:
	if d == 0 {
		goto P
	}
	ao = base.I32_wrap_i64(I)
	if ao != 0 {
		goto Q
	}
R:
	ap = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	if H != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	bj = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bj
	aq = 0
	goto J
P:
	u = 7
	goto b
Q:
	base.MemoryFill(m, d, int32(0), ao)
	goto R
S:
	base.MemoryCopy(m, ap, c, H)
	goto T
K:
	m.G0 = o + 16
	m.StepsLeft = b
	return u
}
func Fn3765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aH = Fn3731(m, u, X)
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
	aO = Fn2308(m, 25201329, d)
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
		j = 25317779
		n = b
		goto a
	}
	aa = 25213434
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
	aS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[31])))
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
	j = 25271724
	n = b
	goto a
M:
	j = 25271702
	n = b
	goto a
z:
	m.StepsLeft = c - 1
	aU = Fn2308(m, 25205051, w)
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
	a2 = Fn2525(m, S)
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
func Fn3790(m *base.Module, l0 int32, l1 int32) int32 {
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
	aI = *(*int32)(unsafe.Add(a, _consts[30]))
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
	aL = Fn2281(m)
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
	aQ = Fn2287(m, s)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[25]))
	z = base.B2i32(a1 == 0)
	goto C
D:
	if z != 0 {
		ak = z
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	a8 = 28484856
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = a9 - P
	ba = 28484892
	bb = *(*int32)(unsafe.Add(a, _consts[29]))
	ai = bb - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = ai
	aj = ai
	goto I
K:
	bd = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn3916(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aT = *(*int32)(unsafe.Add(a, _consts[30]))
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
	aW = Fn2281(m)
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
	Fn2292(m, B, 25283851, h)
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
	bq = Fn2303(m, v, L)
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
	bu = Fn2287(m, L)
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
	Fn2299(m, d)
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
	bX = Fn2351(m, I, e, -1, au, -1)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[25]))
	J = base.B2i32(b1 == 0)
	goto J
K:
	if J != 0 {
		ay = J
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	b8 = 28484856
	b9 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b9 - Y
	ca = 28484892
	cb = *(*int32)(unsafe.Add(a, _consts[29]))
	aw = cb - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = aw
	ax = aw
	goto P
R:
	cd = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn3979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(b)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(N)
	c = 4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o<<(uint(c)%32)&d|int32(uint32(p)>>(uint(c)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(O)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	e = 63
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q&e)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(P)
	f = 60
	g = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p<<(uint(b)%32)&f|int32(uint32(q)>>(uint(g)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(Q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(b)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(R)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r<<(uint(c)%32)&d|int32(uint32(s)>>(uint(c)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(S)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t&e)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s<<(uint(b)%32)&f|int32(uint32(t)>>(uint(g)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(U)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(b)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(V)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u<<(uint(c)%32)&d|int32(uint32(v)>>(uint(c)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+16)) = uint8(W)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w&e)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+18)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v<<(uint(b)%32)&f|int32(uint32(w)>>(uint(g)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+17)) = uint8(Y)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(b)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+19)) = uint8(Z)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x<<(uint(c)%32)&d|int32(uint32(y)>>(uint(c)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+20)) = uint8(aa)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z&e)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+22)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y<<(uint(b)%32)&f|int32(uint32(z)>>(uint(g)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+21)) = uint8(ac)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(b)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+23)) = uint8(ad)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A<<(uint(c)%32)&d|int32(uint32(B)>>(uint(c)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(ae)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C&e)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+26)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B<<(uint(b)%32)&f|int32(uint32(C)>>(uint(g)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+25)) = uint8(ag)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+15)))
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+29)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(b)%32)))+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+27)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D<<(uint(c)%32)&d)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+28)) = uint8(aj)
	return l4
c:
	if l5 < 30 {
		goto h
	}
	E = 28
i:
	*(*int32)(unsafe.Add(a, _consts[32])) = E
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
func Fn3994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	s = 25371795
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
	bH = *(*int32)(unsafe.Add(a, _consts[11]))
	E = bH
	goto U
V:
	aD = 0
	m.StepsLeft = b - 1
	bJ = Fn9555(m, E, s, D, aD)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[10]))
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
	b2 = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(b2) <= uint32(l) {
		g = t
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[35]))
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
	aM = 25290860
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
	R = 25236585
	S = 25290860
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
	aM = 25293242
	goto ah
i:
	switch c {
	case 0:
		n = 28510708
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
	aN = 28512220
aq:
	n = aN
	goto c
ao:
	n = 28510704
	goto c
an:
	n = 28510700
	goto c
ap:
	aN = 28510636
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
	Fn5083(m, w, 25361277, d)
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
	cn = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(cn) <= uint32(p) {
		h = y
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[35]))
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
	aX = 25290860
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
	ai = 25236585
	aj = 25290860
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
	aX = 25293242
	goto aC
aE:
	aZ = int32(uint32(aY)>>15) & 127
	goto aF
H:
	m.StepsLeft = b - 1
	Fn5083(m, A, 25362719, ak)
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
	cC = Fn4041(m, c, 0)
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
	cE = Fn4041(m, c, 1)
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
func Fn4117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9568(m, c)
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
	a2 = Fn7454(m, r)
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
	Fn4084(m, c, F, ap, E, D, ap)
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
	bt = Fn10851(m, H, U, V)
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
	Fn5257(m, X)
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
	Fn5227(m, c)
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
	bN = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = bN
	goto O
P:
	m.StepsLeft = b - 1
	Fn5083(m, ab, 25284955, i)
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
func Fn4176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a8 = Fn4078(m, z, k)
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
func Fn4195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bC = Fn7454(m, n)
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
	b2 = Fn4221(m, E, ad, ad)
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
	cC = Fn4221(m, I, al, al)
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
	cS = Fn7466(m, r, ao)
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
func Fn4298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bw = Fn4299(m, c, j)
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
	bA = Fn4299(m, x, c)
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
	bI = Fn4221(m, O, z, J)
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
func Fn4306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4309(m, j, c, g, o)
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
	aH = Fn4221(m, t, u, u)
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
	aM = Fn4298(m, n, d, 0)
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
	aS = Fn4298(m, H, c, Y)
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
func Fn4418(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bg = Fn4415(m, 2, s, ak, A)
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
	bA = Fn5822(m, 16)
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
	bF = Fn5661(m, T, C)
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
	bV = Fn4413(m, d, c, aC)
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
	Fn5653(m, d, E)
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
	Fn5113(m, 25281064, aN)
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
	ct = Fn5127(m, y)
	a = m.M
	b = m.StepsLeft
	Y = ct
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5126(m, y, Y, W)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[10]))
	H = cJ
	goto L
M:
	m.StepsLeft = b - 1
	Fn5083(m, H, 25192768, 0)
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
	cO = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = cO
	goto R
S:
	m.StepsLeft = b - 1
	Fn5083(m, ad, 25193111, 0)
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
func Fn4435(m *base.Module, l0 int32) int32 {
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
	bd = *(*int32)(unsafe.Add(a, _consts[37]))
	y = bd
	g = ag
	z = int32(uint32(bc&65536) >> 16)
	goto p
q:
	ai = 0
	m.StepsLeft = b - 1
	bf = Fn4415(m, 2, y, z, ai)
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
	bA = Fn8412(m, B, 4025, O, O)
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
	b8 = Fn5822(m, 16)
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
	cd = Fn5661(m, Y, F)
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
	ct = Fn4413(m, c, g, aO)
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
	Fn5653(m, c, d)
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
	Fn5653(m, c, H)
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
func Fn4580(m *base.Module, l0 int32) int32 {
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
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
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
	bI = *(*int32)(unsafe.Add(a, _consts[11]))
	if aD == bI {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[40]))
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
	aI = *(*int32)(unsafe.Add(a, _consts[41]))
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
	b5 = Fn10884(m, I, o, 140, J)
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
	if ca != 3714 {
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
	cc = Fn10885(m, o, 140, ac, t)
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
	dU = Fn7686(m, ah, ai, a2, a3)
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
	a8 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a8
	df = *(*int32)(unsafe.Add(a, _consts[42]))
	S = a8
	T = df
	am = al
	goto aJ
aK:
	m.StepsLeft = b - 1
	dh = Fn5648(m, S, T, 4, 20)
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
	Fn10611(m, h)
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
	dB = Fn10885(m, p, 3505, bf, bf)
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
	dF = *(*int32)(unsafe.Add(a, _consts[38]))
	aq = dF
	goto V
W:
	m.StepsLeft = b - 1
	Fn5083(m, aq, 25187804, r)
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
func Fn4624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = o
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
	aO = Fn4617(m, g, C, d, b)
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
func Fn5120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aC = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	aD = 1
	b4 = 28505836
	V = *(*int32)(unsafe.Add(a, _consts[44]))
	if V != 0 {
		goto au
	}
	aE = aD
av:
	*(*int32)(unsafe.Add(a, _consts[44])) = aE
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
	*(*int32)(unsafe.Add(a, _consts[45])) = y
	Y = z
	goto d
ax:
	b6 = *(*int32)(unsafe.Add(a, _consts[45]))
	if y == b6 {
		Y = z
		goto d
	}
	goto ay
am:
	fx = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(n))) = fy
	A = 0
	goto an
ao:
	aI = 0
	m.StepsLeft = b - 1
	b9 = Fn12482(m, n, aI)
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
	cq = Fn5112(m, o, p, e)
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
	s = 25384641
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
	cL = Fn12728(m, s)
	a = m.M
	b = m.StepsLeft
	B = cL
	goto aE
aF:
	aQ = 1
	m.StepsLeft = b - 1
	cN = Fn12686(m, s, aQ, B, ae)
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
	ah = 25335016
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
	dm = Fn12446(m, ag, ah, t)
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
	dQ = Fn12728(m, u)
	a = m.M
	b = m.StepsLeft
	G = dQ
	goto a0
a1:
	a6 = 1
	m.StepsLeft = b - 1
	dS = Fn12686(m, u, a6, G, am)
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
	v = 25384753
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
	eo = Fn12728(m, v)
	a = m.M
	b = m.StepsLeft
	I = eo
	goto bc
bd:
	bh = 1
	m.StepsLeft = b - 1
	eq = Fn12686(m, v, bh, I, aq)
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
	eG = Fn12446(m, c, q, J)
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
	eJ = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(j))) = eJ
	goto W
X:
	bm = 0
	eL = m.G1
	if eL == 2 {
		goto bj
	}
	as = c
	at = 25404360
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
	e4 = Fn12446(m, as, at, L)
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
	fi = Fn11484(m, 0, c)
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
	Fn5118(m, c)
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
	fn = Fn12435(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12533(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[41]))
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
	bI = Fn5822(m, 98328)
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
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))) = 0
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
	b3 = Fn12409(m, H)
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
	Fn11495(m, u, ad, ae)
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
	dv = Fn10081(m, P, a6)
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
	Fn11095(m)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[50]))
	if dQ != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn12744(m, y)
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
	bg = *(*int32)(unsafe.Add(a, _consts[51]))
	if bg == 0 {
		goto aM
	}
	z = bg
aN:
	if z == 0 {
		R = z
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, _consts[52]))
	if dS != 0 {
		R = z
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn5747(m, dT, y)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	dU = Fn5629(m, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, dU, y)
	a = m.M
	b = m.StepsLeft
	goto d
aM:
	m.StepsLeft = b - 1
	am = Fn11144(m)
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
func Fn5480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cu = Fn4651(m, f, j, ad)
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
	cS = Fn4651(m, l, v, o)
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
func Fn5486(m *base.Module, l0 int32) int32 {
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
	bc = Fn4608(m, e)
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
	bf = *(*int32)(unsafe.Add(a, _consts[14]))
	if bf <= ao {
		n = 0
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[15])))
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
	bn = Fn4651(m, f, c, o)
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
	bA = Fn4651(m, g, c, o)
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
func Fn5646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y)>>3))+uint32(_consts[53]))))
	aS = base.B2i32(5 <= uint32(q))
	if 5 <= uint32(q) {
		U = f
		D = n
		V = q
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[54])))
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
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
	a0 = Fn5904(m, e, c)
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
	bc = Fn5906(m, l, k, e, c)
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
	bg = Fn5907(m, l, k, e, c)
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
	W = 25350381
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
	Fn5111(m, W, E)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto X
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn5114(m)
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
func Fn5776(m *base.Module, l0 int32) {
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
	af = *(*int32)(unsafe.Add(a, _consts[50]))
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = bp + I
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	bq = ah & 65519
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bq)
	if ah&I != 0 {
		goto G
	}
H:
	bs = *(*int32)(unsafe.Add(a, _consts[51]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[50]))
	ap = *(*int32)(unsafe.Add(a, _consts[51]))
	if ap != 0 {
		s = ap
		goto e
	}
	m.StepsLeft = b - 1
	aq = Fn11144(m)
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
	ax = *(*int32)(unsafe.Add(a, _consts[51]))
	if ax != 0 {
		K = ax
		goto f
	}
	m.StepsLeft = b - 1
	ay = Fn11144(m)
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
	Fn11488(m, L, u, N, N, r)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	E = Fn12747(m, cd, S*12)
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
	cf = 28506176
	cg = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = V + cg
	ch = *(*int32)(unsafe.Add(a, _consts[51]))
	if ch == 0 {
		goto ac
	}
ad:
	m.G0 = i + 16
	m.StepsLeft = b
	return
U:
	aD = 0
	e = 2847
	h = 3
	c = -256
	O = aD
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	if x != 0 {
		goto af
	}
	aE = e
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = aE
	P = O << 3
	if e != x {
		goto ah
	}
	aF = 0
ai:
	if aF == 0 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if y != 0 {
		goto ak
	}
	aG = e
al:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = aG
	if y == 0 {
		goto g
	}
	if e == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if z != 0 {
		goto am
	}
	aH = e
an:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = aH
	if z == 0 {
		goto h
	}
	if e == z {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if A != 0 {
		goto ao
	}
	aI = e
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = aI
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
	ca = *(*int32)(unsafe.Add(a, _consts[50]))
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
	C = P + 28518860
	goto a
h:
	B = h - 1
	C = P + 28518868
	goto a
i:
	B = h
	C = c + 28519132
	goto a
af:
	aE = x
	goto ag
ah:
	aF = x
	goto ai
aj:
	B = h - 3
	C = P + 28518852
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
	f = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn10103(m, f, aR)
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
	Fn10085(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto au
z:
	aT = 0
	co = m.G1
	if co == 2 {
		goto av
	}
	X = 25328094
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
	Fn5111(m, X, F)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto aF
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5114(m)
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
	Y = 25167539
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
	Fn5111(m, Y, G)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aQ
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5114(m)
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
func Fn6154(m *base.Module, l0 int32, l1 int32) int32 {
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
	c3 = Fn7669(m, i, 5, 25250815, 3377)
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
	dy = Fn4662(m)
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
	dB = *(*int32)(unsafe.Add(a, _consts[14]))
	if dB <= bo {
		aF = 0
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bo<<4)+uint32(_consts[15])))
	aF = dC
j:
	bq = aF
	goto i
A:
	dO = *(*int32)(unsafe.Add(a, _consts[51]))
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
	bw = *(*int32)(unsafe.Add(a, _consts[50]))
	bx = *(*int32)(unsafe.Add(a, _consts[51]))
	if bx != 0 {
		ad = bx
		goto m
	}
	m.StepsLeft = b - 1
	by = Fn11144(m)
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
	bF = *(*int32)(unsafe.Add(a, _consts[51]))
	if bF != 0 {
		aH = bF
		goto n
	}
	m.StepsLeft = b - 1
	bG = Fn11144(m)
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
	Fn11488(m, aI, af, aJ, aJ, ac)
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
	bL = *(*int32)(unsafe.Add(a, _consts[61]))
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
	bR = Fn12720(m, j, bQ)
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
	eX = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	eY = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aY = eX
	aZ = eY
	goto a2
a3:
	m.StepsLeft = b - 1
	e0 = Fn9524(m, aY, at, aX, aZ)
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
	fg = *(*int32)(unsafe.Add(a, _consts[51]))
	if fg == 0 {
		goto a7
	}
a8:
	goto V
a7:
	h = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn10103(m, h, ci)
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
	Fn10085(m, h+40)
	a = m.M
	b = m.StepsLeft
	goto ba
W:
	m.StepsLeft = b - 1
	fn = Fn6072(m, ax, z)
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
func Fn6278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bK = Fn4011(m, ac, H)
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
		b2 = *(*int32)(unsafe.Add(a, _consts[62]))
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
	K = 27754156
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
	aJ = Fn11144(m)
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
	cr = Fn5660(m, ai, af, ag, K)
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
	if O == 27754156 {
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
	Fn5123(m, L, 27754156)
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
	cN = Fn4031(m, i, Q)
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
	Fn5124(m, s, 25275496)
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
func Fn6379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[41]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[63]))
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
	u = 25257673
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
	cz = Fn11027(m)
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
	cC = *(*int32)(unsafe.Add(a, _consts[64]))
	if int32(uint32(cC)>>(uint(f)%32))&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = K
	L = p + 12
	goto as
at:
	m.StepsLeft = b - 1
	cE = Fn11149(m, L)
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
	cJ = Fn5091(m, 0, w, x, u, K)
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
	cM = Fn5097(m, f)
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
	Fn5096(m, N, at)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[65]))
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
	dp = Fn10918(m, V, aw, ax, ay, a5)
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
	be = *(*int32)(unsafe.Add(a, _consts[63]))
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
	dG = *(*int32)(unsafe.Add(a, _consts[65]))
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
	dZ = Fn10918(m, ad, az, aA, aB, bg)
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
	ee = *(*int32)(unsafe.Add(a, _consts[65]))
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
	ex = Fn10918(m, ah, aC, aD, aE, bn)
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
	bx = *(*int32)(unsafe.Add(a, _consts[66]))
	if bx == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	eM = *(*int32)(unsafe.Add(a, _consts[65]))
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
	e5 = Fn10918(m, aJ, aK, aL, aM, bz)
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
func Fn6399(m *base.Module, l0 int32) int32 {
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
	aw = 25349500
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
	ao = *(*int32)(unsafe.Add(a, uint32(B&3<<2)+uint32(_consts[67])))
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
	C = 25172596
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
	Y = 25301386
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
	c = 25349515
	goto b
t:
	m.StepsLeft = b - 1
	Fn5083(m, D, 25171801, n)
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
	c = 25221296
	goto b
y:
	aw = 25349485
	goto z
A:
	ax = av
	goto B
C:
	m.StepsLeft = b - 1
	bu = Fn12664(m, f, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[32]))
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
	bO = *(*int32)(unsafe.Add(a, _consts[50]))
	ac = base.B2i32(bO == 0)
	J = aE
	goto Z
aa:
	if ac != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[51]))
	if aF == 0 {
		goto af
	}
	q = aF
ag:
	if q == 0 {
		K = q
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, _consts[52]))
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
	bT = Fn5629(m, K)
	a = m.M
	b = m.StepsLeft
	aH = bT
	goto ah
af:
	m.StepsLeft = b - 1
	ad = Fn11144(m)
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
	Fn5800(m, af, r, r, r, aJ, r)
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
	b8 = Fn12664(m, f, c)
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
	cu = Fn5209(m, S, ai)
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
	Fn5257(m, ak)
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
func Fn6413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, b6, b7, b8, b9, ca, s, cb, cc, cd, ce, cf, cg, d, c, a3 int32
	var a4, ak, i, ch, ci, cj, ck, cl, cm, cn, f, co, cp, a5, j, B int32
	var cq, cr, C, cs, a6, ct, a7, cu, cv, al, cw, k, cx, cy, N, cz int32
	var am, cA, cB, cC, cD, cE, O, cF, cG, cH, cI, an, P, a8, a9, cJ int32
	var cK, cL, cM, cN, cO, cP, ba, cQ, cR, ao, bb, ap, aq, cS, bc, bd int32
	var cT, cU, be, cV, cW, cX, cY, cZ, c0, c1, Q, c2, c3, c4, bf, bg int32
	var c5, R, c6, bh, S, c7, ar, c8, c9, da, db, dc, as, dd, de, df int32
	var e, bi, bj, dg, dh, di, dj, dk, dl, dm, D, dn, do, bk, T, t int32
	var dp, dq, dr, E, ds, bl, dt, bm, du, dv, at, dw, F, dx, bn, dy int32
	var bo, dz, au, dA, U, dB, dC, dD, bp, dE, dF, bq, V, br, dG, dH int32
	var dI, bs, dJ, W, X, Y, dK, dL, dM, dN, dO, dP, av, dQ, dR, dS int32
	var bt, dT, aw, dU, bu, G, bv, bw, bx, by, bz, Z, dV, dW, dX, bA int32
	var ax, bB, dY, dZ, H, I, d0, d1, d2, u, d3, d4, bC, ay, bD, d5 int32
	var bE, d6, az, d7, aA, d8, d9, ea, eb, ec, v, ed, ee, ef, eg, eh int32
	var ei, aB, aC, aD, aa, bF, bG, ej, ek, el, em, en, eo, ep, bH, eq int32
	var er, aE, bI, aF, aG, es, bJ, et, eu, bK, ev, ew, ex, ey, ez, eA int32
	var eB, w, eC, eD, eE, bL, eF, aH, eG, ab, J, aI, K, aJ, eH, eI int32
	var eJ, bM, aK, bN, eK, eL, ac, ad, ae, af, eM, ag, eN, eO, eP, eQ int32
	var eR, g, eS, eT, eU, eV, eW, eX, eY, eZ, aL, aM, aN, aO, aP, bO int32
	var bP, bQ, e0, e1, e2, e3, e4, e5, e6, bR, e7, e8, aQ, aR, e9, fa int32
	var bS, ah, aS, aT, aU, fb, bT, fc, fd, bU, fe, ff, fg, fh, fi, fj int32
	var fk, h, fl, fm, fn, bV, fo, x, fp, fq, bW, aV, bX, fr, fs, ft int32
	var aW, fu, fv, fw, fx, fy, y, fz, fA, fB, fC, fD, fE, aX, aY, aZ int32
	var ai, bY, bZ, fF, fG, fH, fI, fJ, fK, fL, b0, fM, fN, a0, b1, a1 int32
	var a2, fO, b2, fP, fQ, b3, fR, fS, fT, fU, fV, fW, fX, z, fY, fZ int32
	var f0, b4, f1, b5, aj, f2, l, n, o, p, q, r, f3, f4, f5, f6 int32
	var f7, f8, A, f9, ga, gb int32
	L = 0
	b6 = m.G1
	if b6 == 2 {
		goto k
	}
	d = l0
	c = l1
	a3 = l2
	a4 = L
	ak = L
	i = L
l:
	ch = m.G1
	if ch == 2 {
		goto m
	}
	f = L
n:
	co = m.G1
	if co == 0 {
		goto o
	}
	j = a3
	B = a4
p:
	cq = m.G1
	if cq == 0 {
		goto q
	}
	C = ak
r:
	cs = m.G1
	if C != 0 {
		goto s
	}
	a6 = 1
t:
	if a6 != 0 {
		goto u
	}
	k = C
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	N = B
x:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	R = N
z:
	c6 = m.G1
	if c6 == 0 {
		goto A
	}
	S = R
B:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	aw = S
D:
	dU = m.G1
	if dU == 0 {
		goto E
	}
	bw = aw
	bx = i
F:
	by = bw
	bz = k
	Z = bx
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	H = by
	I = bz
I:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	u = c
K:
	d3 = m.G1
	if d3 == 0 {
		goto L
	}
	az = d
M:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	aH = u
O:
	eG = m.G1
	if eG == 0 {
		aj = aH
		goto c
	}
	ab = az
	J = aH
	aI = H
	K = I
	aJ = Z
d:
	eH = m.G1
	if eH == 0 {
		goto P
	}
	ac = ab
	ad = J
	ae = aI
	af = aJ
Q:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	x = ad
S:
	fp = m.G1
	if fp == 0 {
		goto T
	}
U:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	b5 = x
W:
	aj = b5
c:
	f2 = m.G1
	if f2 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 24
	ca = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cb
	c = cg
	a3 = cc
	a4 = cd
	ak = ce
	i = cf
	goto l
a:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = r
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 24
	m.StepsLeft = b
	return 0
m:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	f = cn
	goto n
o:
	cp = m.G0
	a5 = cp - 16
	m.G0 = a5
	j = a5
	B = base.B2i32(d <= 0)
	goto p
q:
	if B != 0 {
		by = B
		bz = ak
		Z = i
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, _consts[69]))
	C = cr
	goto r
s:
	a6 = cs
	goto t
u:
	ct = m.G1
	a7 = 0
	if base.B2i32(ct == a7)|base.B2i32(f == a7) != 0 {
		goto Y
	}
	al = C
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
ab:
	k = al
	goto v
Y:
	m.StepsLeft = b - 1
	cu = Fn9997(m, 25236468, 7)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		l = d
		n = c
		o = B
		p = C
		q = i
		r = 0
		goto a
	}
	al = cu
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[69])) = al
	goto ab
w:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	N = cy
	goto x
y:
	am = 0
	cA = m.G1
	if cA == 2 {
		goto ac
	}
	an = N
	P = k
	a8 = am
	a9 = am
ad:
	cJ = m.G1
	if cJ == 2 {
		goto ae
	}
	ba = am
af:
	cQ = m.G1
	if cQ == 0 {
		goto ag
	}
	ap = a8
	aq = a9
ah:
	cS = m.G1
	bc = 0
	if base.B2i32(cS == bc)|base.B2i32(ba == bc) != 0 {
		goto ai
	}
	be = P
aj:
	cV = m.G1
	if cV == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = 1
	c5 = m.G1
	if c5 == bg {
		l = d
		n = c
		o = N
		p = k
		q = i
		r = bg
		goto a
	}
	R = bf
	goto z
ac:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	cG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	an = cF
	P = cG
	a8 = cI
	a9 = cH
	goto ad
al:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bd
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = an
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	bf = 0
	goto e
ae:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	ba = cP
	goto af
ag:
	cR = m.G0
	ao = cR - 16
	m.G0 = ao
	bb = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bb
	ap = bb
	aq = ao
	goto ah
ai:
	bd = 0
	m.StepsLeft = b - 1
	cT = Fn10898(m, ap, an, P, bd)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto al
	}
	be = cT
	goto aj
ak:
	m.G0 = aq + 16
	bf = be
	goto e
A:
	if R != 0 {
		ab = d
		J = c
		aI = R
		K = k
		aJ = i
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bh
	S = bh
	goto B
C:
	ar = 0
	c8 = m.G1
	if c8 == 2 {
		goto am
	}
	e = S
	bi = ar
	bj = ar
an:
	dg = m.G1
	if dg == 2 {
		goto ao
	}
	D = ar
ap:
	dn = m.G1
	if dn == 0 {
		goto aq
	}
	T = bi
	t = bj
ar:
	dp = m.G1
	if dp == 0 {
		goto as
	}
	E = T
at:
	ds = m.G1
	if E != 0 {
		goto au
	}
	bl = 1
av:
	if bl != 0 {
		goto aw
	}
	F = E
ax:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(D == 1) != 0 {
		goto ay
	}
	au = e
az:
	dA = m.G1
	if dA == 0 {
		goto aA
	}
	U = au
aB:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(D == 2) != 0 {
		goto aC
	}
	bp = U
aD:
	dE = m.G1
	if dE == 0 {
		goto aE
	}
	bq = bp
aF:
	V = bq
	br = F
aG:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(D == 3) != 0 {
		goto aH
	}
	bs = V
aI:
	dJ = m.G1
	if dJ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dT = m.G1
	if dT == 1 {
		l = d
		n = c
		o = S
		p = k
		q = i
		r = 2
		goto a
	}
	aw = bt
	goto D
am:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	de = *(*int32)(unsafe.Add(a, uint32(as)+8))
	df = *(*int32)(unsafe.Add(a, uint32(as)+4))
	e = dd
	bi = df
	bj = de
	goto an
b:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = Y
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(av))) = W
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = t
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 12
	bt = 0
	goto f
ao:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	D = dm
	goto ap
aq:
	do = m.G0
	bk = do - 16
	m.G0 = bk
	T = base.B2i32(e == 0)
	t = bk
	goto ar
as:
	if T != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if dq&31 == 5 {
		V = e
		br = T
		goto aG
	}
g:
	dr = *(*int32)(unsafe.Add(a, _consts[70]))
	E = dr
	goto at
au:
	bl = ds
	goto av
aw:
	dt = m.G1
	bm = 0
	if base.B2i32(dt == bm)|base.B2i32(D == bm) != 0 {
		goto aK
	}
	at = E
aL:
	dw = m.G1
	if dw == 0 {
		goto aM
	}
aN:
	F = at
	goto ax
aK:
	m.StepsLeft = b - 1
	du = Fn9997(m, 25246681, 7)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		W = e
		X = E
		Y = 0
		goto b
	}
	at = du
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[70])) = at
	goto aN
ay:
	bn = 0
	m.StepsLeft = b - 1
	dy = Fn11066(m, e, F, bn, bn, e)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dz = m.G1
	if dz == bo {
		W = e
		X = F
		Y = bo
		goto b
	}
	au = dy
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = au
	U = t + 12
	goto aB
aC:
	m.StepsLeft = b - 1
	dC = Fn9619(m, U)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		W = U
		X = F
		Y = 2
		goto b
	}
	bp = dC
	goto aD
aE:
	dF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bq = dF
	goto aF
aH:
	m.StepsLeft = b - 1
	dH = Fn5444(m, V)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		W = V
		X = br
		Y = 3
		goto b
	}
	bs = dH
	goto aI
aJ:
	m.G0 = t + 16
	bt = bs
	goto f
E:
	bu = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu))) = aw
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bv = base.B2i32(G == 2)
	if G == 2 {
		ab = d
		J = c
		aI = G
		K = k
		aJ = bv
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	bw = G
	bx = bv
	goto F
H:
	dW = *(*int32)(unsafe.Add(a, _consts[68]))
	dX = m.G0
	bA = 16
	ax = dX - bA
	m.G0 = ax
	m.StepsLeft = b - 1
	bB = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bB
	dY = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	m.StepsLeft = b - 1
	dZ = Fn10831(m, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + bA
	H = dW
	I = base.B2i32(dZ != 0)
	goto I
J:
	m.StepsLeft = b - 1
	d1 = Fn7659(m, d, c, H, I)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		l = d
		n = c
		o = H
		p = I
		q = Z
		r = 3
		goto a
	}
	u = d1
	goto K
L:
	d4 = m.G0
	bC = 16
	ay = d4 - bC
	m.G0 = ay
	m.StepsLeft = b - 1
	bD = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bD
	d5 = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	m.StepsLeft = b - 1
	bE = Fn10832(m, d5)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + bC
	d6 = base.B2i32(base.B2i32(bE != 0) == 0)
	if base.B2i32(bE != 0) == 0 {
		aj = u
		goto c
	}
	az = d6
	goto M
N:
	aA = 0
	d8 = m.G1
	if d8 == 2 {
		goto aO
	}
	aB = 473
	aC = u
	aD = 3293
	aa = u
	bF = aA
	bG = aA
aP:
	ej = m.G1
	if ej == 2 {
		goto aQ
	}
	bH = aA
aR:
	eq = m.G1
	if eq == 0 {
		goto aS
	}
	aF = bF
	aG = bG
aT:
	es = m.G1
	bJ = 0
	if base.B2i32(es == bJ)|base.B2i32(bH == bJ) != 0 {
		goto aU
	}
	bK = aa
aV:
	ev = m.G1
	if ev == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eF = m.G1
	if eF == 1 {
		l = az
		n = u
		o = H
		p = I
		q = Z
		r = 4
		goto a
	}
	aH = bL
	goto O
aO:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 24
	ec = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	ee = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aB = ed
	aC = ee
	aD = ef
	aa = eg
	bF = ei
	bG = eh
	goto aP
aX:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aF
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 24
	bL = 0
	goto h
aQ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bH = ep
	goto aR
aS:
	er = m.G0
	aE = er - 16
	m.G0 = aE
	m.StepsLeft = b - 1
	bI = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bI
	aF = bI
	aG = aE
	goto aT
aU:
	m.StepsLeft = b - 1
	et = Fn5300(m, aF, aB, aC, aD, aa)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto aX
	}
	bK = et
	goto aV
aW:
	m.G0 = aG + 16
	bL = bK
	goto h
P:
	eI = *(*int32)(unsafe.Add(a, uint32(J)))
	eJ = m.G0
	bM = 16
	aK = eJ - bM
	m.G0 = aK
	m.StepsLeft = b - 1
	bN = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bN
	eK = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	m.StepsLeft = b - 1
	eL = Fn10831(m, eK)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + bM
	ac = ab - 1
	ad = J + 4
	ae = eI
	af = base.B2i32(eL != 0)
	goto Q
R:
	ag = 0
	eN = m.G1
	if eN == 2 {
		goto aY
	}
	aL = ae
	aM = K
	aN = ac
	aO = ad
	aP = af
	bO = ag
	bP = ag
	bQ = ag
aZ:
	e0 = m.G1
	if e0 == 2 {
		goto a0
	}
	bR = ag
a1:
	e7 = m.G1
	if e7 == 0 {
		goto a2
	}
	ah = aP
	aS = bO
	aT = bP
	aU = bQ
a3:
	fb = m.G1
	bT = 0
	if base.B2i32(fb == bT)|base.B2i32(bR == bT) != 0 {
		goto a4
	}
	bU = ah
a5:
	fe = m.G1
	if fe == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fo = m.G1
	if fo == 1 {
		l = ac
		n = ad
		o = ae
		p = K
		q = af
		r = 5
		goto a
	}
	x = bV
	goto S
aY:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 32
	eR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aL = eS
	aM = eT
	aN = eU
	aO = eV
	aP = eW
	bO = eZ
	bP = eX
	bQ = eY
	goto aZ
a7:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aS
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 32
	bV = 0
	goto i
a0:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bR = e6
	goto a1
a2:
	e8 = m.G0
	aQ = e8 - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aR
	e9 = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+12)))
	if aP != 0 {
		goto a8
	}
	bS = 1
a9:
	ah = bS
	aS = fa
	aT = aQ
	aU = aR
	goto a3
a8:
	bS = 4
	goto a9
a4:
	m.StepsLeft = b - 1
	fc = Fn11072(m, aU, aL, aM, aN, aO, ah, aS)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto a7
	}
	bU = fc
	goto a5
a6:
	m.G0 = aT + 16
	bV = bU
	goto i
T:
	fq = m.G0
	bW = 16
	aV = fq - bW
	m.G0 = aV
	m.StepsLeft = b - 1
	bX = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bX
	fr = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	m.StepsLeft = b - 1
	fs = Fn10832(m, fr)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + bW
	if base.B2i32(fs != 0) == 0 {
		aj = x
		goto c
	}
	goto U
V:
	aW = 0
	fu = m.G1
	if fu == 2 {
		goto ba
	}
	aX = 473
	aY = x
	aZ = 3293
	ai = x
	bY = aW
	bZ = aW
bb:
	fF = m.G1
	if fF == 2 {
		goto bc
	}
	b0 = aW
bd:
	fM = m.G1
	if fM == 0 {
		goto be
	}
	a1 = bY
	a2 = bZ
bf:
	fO = m.G1
	b2 = 0
	if base.B2i32(fO == b2)|base.B2i32(b0 == b2) != 0 {
		goto bg
	}
	b3 = ai
bh:
	fR = m.G1
	if fR == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f1 = m.G1
	if f1 == 1 {
		l = ac
		n = x
		o = ae
		p = K
		q = af
		r = 6
		goto a
	}
	b5 = b4
	goto W
ba:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 24
	fy = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(y)))
	fA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aX = fz
	aY = fA
	aZ = fB
	ai = fC
	bY = fE
	bZ = fD
	goto bb
bj:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = a1
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	b4 = 0
	goto j
bc:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	b0 = fL
	goto bd
be:
	fN = m.G0
	a0 = fN - 16
	m.G0 = a0
	m.StepsLeft = b - 1
	b1 = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b1
	a1 = b1
	a2 = a0
	goto bf
bg:
	m.StepsLeft = b - 1
	fP = Fn5300(m, a1, aX, aY, aZ, ai)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bj
	}
	b3 = fP
	goto bh
bi:
	m.G0 = a2 + 16
	b4 = b3
	goto j
X:
	m.G0 = j + 16
	m.StepsLeft = b
	return aj
}
func Fn6455(m *base.Module, l0 int32) int32 {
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
	Fn9568(m, n)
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
	bc = Fn6309(m, h)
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
	bg = Fn10212(m, h, 3312, h, 0)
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
	Fn5083(m, v, 25238491, 0)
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
	Fn5227(m, k)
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
	Fn5083(m, w, 25238491, 0)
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
	aC = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aC
	Q = aC
	R = P
	goto ar
as:
	m.StepsLeft = b - 1
	Fn10196(m, Q)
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
	Fn5083(m, y, 27754704, 0)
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
	cm = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(i+24)))
	B = co
	p = cn
	goto aB
aC:
	m.StepsLeft = b - 1
	cq = Fn5219(m, 25258433, p, B)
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
	cx = Fn10712(m, q, D, 27)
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
	Fn5257(m, q)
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
	cO = *(*int32)(unsafe.Add(a, _consts[32]))
	cP = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	ac = cP
	ad = cO
	goto ag
ah:
	cR = m.G1
	if cR == 2 {
		goto aO
	}
	E = 25298330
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
	c7 = Fn5219(m, E, af, ag)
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
	Fn5257(m, ai)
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
func Fn6456(m *base.Module, l0 int32) int32 {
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
	Fn9568(m, c)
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
	a9 = Fn6309(m, j)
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
	bd = Fn10212(m, j, 3313, j, 0)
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
	bi = Fn6455(m, c)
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
	Fn5083(m, z, 25238491, 0)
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
	Fn5227(m, o)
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
	Fn5083(m, A, 25238491, 0)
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
	aD = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aD
	X = aD
	Y = W
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn10196(m, X)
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
	Fn5083(m, D, 27754704, 0)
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
	co = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(k+24)))
	F = cq
	u = cp
	goto aA
aB:
	m.StepsLeft = b - 1
	cs = Fn5219(m, 25258433, u, F)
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
	cz = Fn10712(m, v, H, 27)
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
	Fn5257(m, v)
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
func Fn6525(m *base.Module, l0 int32) int32 {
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
	bf = Fn6401(m, n)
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
	aw = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aw
	bm = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn10856(m, bm)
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
	aA = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aA
	bq = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	br = Fn10831(m, bq)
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
	W = *(*int32)(unsafe.Add(a, _consts[41]))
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
	bS = Fn11072(m, Z, Q, R, S, T, z, X)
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
	cc = Fn6471(m, C)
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
	Fn5083(m, D, 25282845, 0)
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
	Fn5227(m, E)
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
	Fn5083(m, F, 25238491, 0)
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
	aV = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aV
	aq = aV
	ar = ap
	goto as
at:
	m.StepsLeft = b - 1
	Fn10196(m, aq)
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
	Fn5083(m, as, 27754704, 0)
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
func Fn6542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aO = Fn6401(m, l)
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
	aV = Fn6407(m, o, p, f)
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
	Fn5653(m, l, A)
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
	Fn5083(m, B, 25252015, 0)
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
	Fn5227(m, C)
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
	Fn5083(m, D, 25238491, 0)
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
	at = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = at
	ab = at
	ac = aa
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn10196(m, ab)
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
	Fn5083(m, ad, 27754704, 0)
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
func Fn6629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	F = 27754928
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
	ak = Fn11144(m)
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
	bg = Fn5660(m, U, R, S, F)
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
	Fn9568(m, d)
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
	if I == 27754928 {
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
	Fn5123(m, n, 27754928)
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
	Fn6636(m, c, L, 0, K, i, d)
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
	Fn5124(m, c, 25219068)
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
	Fn5083(m, af, 25376155, 0)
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
func Fn6791(m *base.Module, l0 int32) {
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
	ap = Fn7123(m, h)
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
func Fn6971(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aJ = Fn6861(m, A)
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
	aM = Fn9523(m, B)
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
	aP = Fn6966(m, c, d, C, c, ab, k)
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
	aV = Fn6783(m, c, D, E, 16, ae, u)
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
	a1 = Fn6847(m, c, F, G, 167, af, f, 9, 0)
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
	Fn5653(m, c, f)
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
func Fn6997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	aF = Fn6784(m, p, 36)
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
	aN = Fn6783(m, g, r, q, 23, z, k)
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
	Fn6981(m, g, l, D, C, aa, 25262856, t)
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
func Fn7344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aP = 25252286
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
		k = 25326066
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, _consts[76]))
	Y = base.B2i32(bA != d)
	if Y == 0 {
		r = Y
		k = 25317828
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
	bU = Fn9997(m, 25252286, 8)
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
		l = 28510708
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
	aQ = 28512220
am:
	l = aQ
	goto b
ak:
	l = 28510704
	goto b
aj:
	l = 28510700
	goto b
al:
	aQ = 28510636
	goto am
C:
	K = 0
	cc = m.G1
	if cc == 2 {
		goto an
	}
	u = 25290720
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
	cv = Fn11027(m)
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
	cz = Fn11149(m, N)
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
	cE = Fn5091(m, 0, O, P, u, n)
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
	cH = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	cI = *(*int32)(unsafe.Add(a, _consts[19]))
	ae = cH
	af = cI
	ag = f + 12
	goto aC
aD:
	aX = 1
	m.StepsLeft = b - 1
	cK = Fn11004(m, ae, af, aX, ag)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(c0) <= uint32(w) {
		ar = R
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[35]))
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
	c8 = Fn10005(m, c)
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
	Fn7321(m, T, x)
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
	Fn7308(m, g, V, W)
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
	dj = *(*int32)(unsafe.Add(a, _consts[9]))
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
		bc = 28510708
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
	bb = 28512220
aT:
	bc = bb
aP:
	dn = *(*int32)(unsafe.Add(a, uint32(bc)))
	X = dn
	goto d
aR:
	dm = *(*int32)(unsafe.Add(a, _consts[78]))
	X = dm
	goto d
aQ:
	dl = *(*int32)(unsafe.Add(a, _consts[79]))
	X = dl
	goto d
aS:
	bb = 28510636
	goto aT
Q:
	m.StepsLeft = b - 1
	Fn5083(m, ay, 25222784, az)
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
func Fn7804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aO = 25343442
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
	V = 25379631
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
	bK = Fn9562(m, 120)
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
	Fn9413(m, k, ab, V, B)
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
	aO = 25341098
	goto w
x:
	D = aN
	goto y
z:
	ac = 1
	m.StepsLeft = b - 1
	b6 = Fn9569(m, c, D, ac)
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
	cb = Fn9569(m, c, 25343442, aP)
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
	ai = 25397090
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
	cy = Fn9408(m, ah, ai, v)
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
	cQ = Fn6381(m, aZ, O, N)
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
	df = *(*int32)(unsafe.Add(a, _consts[65]))
	as = df
	at = Q + 12
	au = Q
	goto aE
aF:
	a5 = 1
	m.StepsLeft = b - 1
	dh = Fn11004(m, aq, as, a5, at)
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
func Fn7935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ah = 25283956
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
	dd = Fn6325(m, P)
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
	dm = Fn5082(m, ao, ap, am, al, R, ah, O)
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
	aq = 25314123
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
	d4 = Fn6325(m, T)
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
	ed = Fn5082(m, ax, ay, av, au, V, aq, S)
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
	az = 25304040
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
	eV = Fn6325(m, X)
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
	e4 = Fn5082(m, aG, aH, aE, aD, Z, az, W)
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
	fj = Fn7901(m, h, t)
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
	aL = 25235501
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
	fR = Fn6325(m, ac)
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
	f0 = Fn5082(m, aS, aT, aQ, aP, ae, aL, ab)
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
	gh = Fn7935(m, h, aX, i, D)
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
func Fn8367(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = base.B2i32(s == 27861248)
	if s == 27861248 {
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
	Fn5083(m, z, 25186596, X)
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
	ac = *(*int32)(unsafe.Add(a, _consts[51]))
	if ac != 0 {
		N = ac
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[41]))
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
	aR = Fn9434(m, B, c, 0)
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
	aW = Fn9437(m, t, c, g)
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
	Fn5653(m, d, c)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[80]))
	D = a2
	goto E
F:
	m.StepsLeft = b - 1
	Fn5083(m, D, 25209957, 0)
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
	Fn5083(m, P, 25293372, 0)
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
func Fn8579(m *base.Module, l0 int32, l1 int32) int32 {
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
		w = 28510708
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
	az = 28512220
ab:
	w = az
	goto c
Z:
	w = 28510704
	goto c
Y:
	w = 28510700
	goto c
aa:
	az = 28510636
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
		x = 28510708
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
	aC = 28512220
ag:
	x = aC
	goto d
ae:
	x = 28510704
	goto d
ad:
	x = 28510700
	goto d
af:
	aC = 28510636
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
	if V == 27861512 {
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
	Fn5123(m, i, 27861512)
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
	if X == 27861512 {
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
	Fn5123(m, k, 27861512)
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
	b2 = Fn7620(m, aa, av)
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
	Fn5124(m, t, 25307532)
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
	Fn5124(m, K, 25307532)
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
func Fn8866(m *base.Module, l0 int32, l1 int32) int32 {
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
	bs = Fn8773(m, c, w)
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
	bU = Fn4013(m, 2, z)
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
	b9 = Fn8892(m, A)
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
	cw = Fn4221(m, C, V, V)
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
	c5 = Fn4221(m, E, aa, aa)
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
	dB = Fn4013(m, 2, J)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[10]))
	K = dQ
	goto N
O:
	m.StepsLeft = b - 1
	Fn5083(m, K, 25300618, 0)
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
	dV = *(*int32)(unsafe.Add(a, _consts[36]))
	ai = dV
	goto S
T:
	m.StepsLeft = b - 1
	Fn5083(m, ai, 25199121, p)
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
func Fn8894(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bs, bt, bu, bv, bw, g, bx, by, bz, bA, bB, bC, bD, c, d int32
	var aK, w, aL, Y, aM, bE, bF, bG, bH, bI, bJ, bK, J, bL, bM, aN int32
	var Z, p, bN, x, bO, aO, y, bP, aa, bQ, bR, aP, K, bS, ab, aQ int32
	var bT, bU, ac, aR, bV, bW, ad, aS, bX, bY, aT, L, bZ, ae, af, b0 int32
	var aU, aV, aW, h, N, i, q, b1, b2, O, b3, aX, ag, b4, b5, b6 int32
	var b7, b8, P, b9, ca, cb, cc, z, Q, ah, R, cd, ce, cf, cg, ch int32
	var ci, cj, S, ck, aY, cl, cm, T, cn, co, aZ, cp, ai, cq, cr, cs int32
	var a0, ct, aj, ak, al, cu, cv, cw, cx, cy, cz, U, cA, cB, cC, a1 int32
	var cD, A, cE, am, a2, cF, cG, an, cH, j, V, k, r, cI, a3, cJ int32
	var cK, cL, cM, cN, B, cO, cP, cQ, cR, cS, ao, ap, aq, C, a4, cT int32
	var cU, cV, cW, cX, cY, cZ, a5, c0, c1, ar, c2, D, f, c3, as, at int32
	var c4, a6, c5, c6, a7, c7, W, a8, a9, c8, ba, E, c9, da, db, dc int32
	var dd, de, df, F, dg, dh, di, bb, bc, dj, e, dk, G, dl, bd, au int32
	var X, dm, be, bf, dn, bg, av, do, dp, dq, aw, ax, ay, az, H, bh int32
	var bi, bj, bk, bl, s, t, u, v, l, dr, bm, ds, dt, du, dv, dw int32
	var bn, dx, dy, aA, bo, dz, dA, dB, dC, dD, dE, dF, bp, dG, dH, aB int32
	var dI, aC, aD, dJ, bq, dK, dL, dM, dN, dO, dP, dQ, dR, br, dS, dT int32
	var dU, dV, dW, I, dX, aE, aF, aG, aH, aI, aJ, dY, dZ, d0, d1, d2 int32
	var d3, n, d4, d5, d6 int32
	o = 0
	bs = m.G1
	if bs == 2 {
		goto m
	}
	c = l0
	d = l1
	aK = o
	w = o
	aL = o
	Y = o
	aM = o
n:
	bE = m.G1
	if bE == 2 {
		goto o
	}
	J = o
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	Z = aK
	p = aM
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	h = d
	N = Z
	i = aL
	q = Y
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	O = N
v:
	b3 = m.G1
	aX = 0
	if base.B2i32(b3 == aX)|base.B2i32(J == aX) != 0 {
		goto w
	}
	A = O
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	j = A
	V = w
	k = i
	r = q
z:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(J == 1) != 0 {
		goto A
	}
	e = V
B:
	dk = m.G1
	if dk == 0 {
		goto C
	}
	bh = c
	bi = j
	bj = e
	bk = k
	bl = r
D:
	s = bh
	t = bi
	u = bj
	v = bk
	l = bl
a:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(J == 2) != 0 {
		goto E
	}
F:
	dW = m.G1
	if dW == 0 {
		goto G
	}
	I = l
b:
	dX = m.G1
	if dX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 28
	bw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bx
	d = bD
	aK = by
	w = bA
	aL = bz
	Y = bB
	aM = bC
	goto n
d:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aJ
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = p
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 28
	m.StepsLeft = b
	return 0
o:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	J = bK
	goto p
q:
	bM = m.G0
	aN = bM - 16
	m.G0 = aN
	Z = base.B2i32(d&255 == 14)
	p = aN
	goto r
s:
	if Z == 0 {
		goto I
	}
	aO = Y
J:
	y = 0
	bP = m.G0
	aa = bP - 16
	if d == y {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bQ&31 != 20 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	af = bR
g:
	aU = af
	aV = aO
K:
	aW = *(*int32)(unsafe.Add(a, uint32(c+16)))
	h = aU
	N = base.B2i32(aW == 2)
	i = aW
	q = aV
	goto t
L:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b0&31 != 5 {
		I = x
		goto b
	}
	aU = d
	aV = x
	goto K
I:
	x = -1
	if d == 0 {
		I = x
		goto b
	}
	if d&3 != 0 {
		I = x
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO&31 != 20 {
		goto L
	}
	aO = x
	goto J
e:
	if 44799 < uint32(d) {
		goto M
	}
	aP = 8
N:
	K = int32(uint32(d) >> (uint(aP) % 32))
	if K == 0 {
		ae = y
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(bS) <= uint32(K) {
		ae = y
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ab
	aQ = ab + 20
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if bT&1 == 0 {
		goto O
	}
	ac = aQ
P:
	aR = int32(uint32(K) >> 9)
	bV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(bV) <= uint32(aR) {
		L = y
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(bW+aR<<2)))
	if ad == 0 {
		L = y
		goto i
	}
	aS = ad + 20
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if bX&1 == 0 {
		goto Q
	}
	aT = aS
R:
	L = aT + K&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aa + 12
	if L == 0 {
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ae = bZ
h:
	af = ae
	goto g
M:
	aP = 12
	goto N
O:
	bU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ac = bU
	goto P
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = bY
	goto R
S:
	af = 0
	goto g
u:
	if N != 0 {
		s = c
		t = N
		u = w
		v = i
		l = q
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	O = b2
	goto v
w:
	ag = 0
	b4 = m.G1
	if b4 == 2 {
		goto T
	}
	z = O
	Q = h
	ah = ag
	R = ag
U:
	cd = m.G1
	if cd == 2 {
		goto V
	}
	S = ag
W:
	ck = m.G1
	aY = 0
	if base.B2i32(ck == aY)|base.B2i32(S == aY) != 0 {
		goto X
	}
	T = ah
Y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(S == 1) != 0 {
		goto Z
	}
	ai = R
aa:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(S == 2) != 0 {
		goto ab
	}
	a0 = z
ac:
	ct = m.G1
	if ct == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cD = m.G1
	if cD == 1 {
		aE = c
		aF = O
		aG = w
		aH = i
		aI = q
		aJ = 0
		goto d
	}
	A = a1
	goto x
T:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	ca = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	z = b9
	Q = cc
	ah = ca
	R = cb
	goto U
f:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = al
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ak
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	a1 = 0
	goto j
V:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	S = cj
	goto W
X:
	m.StepsLeft = b - 1
	cl = Fn4608(m, z)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aj = ah
		ak = R
		al = 0
		goto f
	}
	T = cl
	goto Y
Z:
	m.StepsLeft = b - 1
	co = Fn4608(m, Q)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cp = m.G1
	if cp == aZ {
		aj = T
		ak = R
		al = aZ
		goto f
	}
	ai = co
	goto aa
ab:
	m.StepsLeft = b - 1
	cr = Fn4644(m, z, Q, T, ai)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aj = T
		ak = ai
		al = 2
		goto f
	}
	a0 = cr
	goto ac
ad:
	a1 = a0
	goto j
y:
	if A == 0 {
		s = c
		t = A
		u = w
		v = i
		l = q
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if am == 2 {
		s = c
		t = A
		u = am
		v = i
		l = q
		goto a
	}
	a2 = h + 16
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cF&32 != 0 {
		goto ae
	}
	an = a2
af:
	cH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	j = an + cH
	V = am + 20
	k = an
	r = p + 12
	goto z
ae:
	cG = *(*int32)(unsafe.Add(a, uint32(a2)))
	an = cG
	goto af
A:
	a3 = 0
	cJ = m.G1
	if cJ == 2 {
		goto ag
	}
	ao = V
	ap = k
	aq = j
	C = r
	a4 = a3
ah:
	cT = m.G1
	if cT == 2 {
		goto ai
	}
	a5 = a3
aj:
	c0 = m.G1
	if c0 == 0 {
		goto ak
	}
	D = ao
	f = a4
al:
	c3 = m.G1
	if c3 == 0 {
		goto am
	}
	as = ap
	at = aq
an:
	c4 = m.G1
	a6 = 0
	if base.B2i32(c4 == a6)|base.B2i32(a5 == a6) != 0 {
		goto ao
	}
	a7 = D
ap:
	c7 = m.G1
	if c7 == 0 {
		goto aq
	}
	ba = a7
ar:
	E = ba
c:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = 1
	dj = m.G1
	if dj == bc {
		aE = c
		aF = j
		aG = V
		aH = k
		aI = r
		aJ = bc
		goto d
	}
	e = bb
	goto B
ag:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 20
	cN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	cP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ao = cO
	ap = cP
	aq = cQ
	C = cR
	a4 = cS
	goto ah
at:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = f
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	bb = 0
	goto k
ai:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a5 = cZ
	goto aj
ak:
	c1 = m.G0
	ar = c1 - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(ao+68)))
	D = c2
	f = ar
	goto al
am:
	if D != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
		as = f + 8
		at = f + 4
		goto an
	}
	E = -217
	goto c
ao:
	m.StepsLeft = b - 1
	c5 = Fn9434(m, D, as, at)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto at
	}
	a7 = c5
	goto ap
aq:
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W == 0 {
		goto au
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	switch a8 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(W+20)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c8
	ba = a8
	goto ar
au:
	E = -217
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 16
	E = 1
	goto c
av:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	E = a9
	goto c
as:
	m.G0 = f + 16
	bb = E
	goto k
C:
	if e < 0 {
		s = c
		t = j
		u = e
		v = k
		l = r
		goto a
	}
	switch e {
	case 0:
		s = c
		t = j
		u = e
		v = k
		l = r
		goto a
	case 1:
		goto ax
	default:
	}
	G = c + 36
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = e
	X = bd + e<<2 - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dl&8192 != 0 {
		goto az
	}
	be = G
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(X)))
	dn = *(*int32)(unsafe.Add(a, uint32(be+bf<<2)))
	if dn != -1 {
		aw = G
		ax = G
		ay = au
		az = X
		H = bf
		goto l
	}
	bg = X - 4
	av = au - 1
	if 0 < av {
		au = av
		X = bg
		goto ay
	}
	do = *(*int32)(unsafe.Add(a, uint32(bd+(e-1)<<2)))
	aw = G
	ax = G
	ay = av
	az = bg
	H = do
l:
	if 0 < H {
		I = H
		goto b
	}
	bh = aw
	bi = ax
	bj = ay
	bk = az
	bl = H
	goto D
ax:
	dp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aw = c
	ax = j
	ay = e
	az = k
	H = dq
	goto l
az:
	dm = *(*int32)(unsafe.Add(a, uint32(c+44)))
	be = dm
	goto aA
E:
	bm = 0
	ds = m.G1
	if ds == 2 {
		goto aB
	}
	aA = h
	bo = bm
aC:
	dz = m.G1
	if dz == 2 {
		goto aD
	}
	bp = bm
aE:
	dG = m.G1
	if dG == 0 {
		goto aF
	}
	aC = aA
	aD = bo
aG:
	dJ = m.G1
	bq = 0
	if base.B2i32(dJ == bq)|base.B2i32(bp == bq) != 0 {
		goto aH
	}
aI:
	dL = m.G1
	if dL == 0 {
		goto aJ
	}
aK:
	dV = m.G1
	if dV == 1 {
		aE = s
		aF = t
		aG = u
		aH = v
		aI = l
		aJ = 2
		goto d
	}
	goto F
aB:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bn)))
	dy = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	aA = dx
	bo = dy
	goto aC
aL:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aC
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = aD
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	goto aK
aD:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bp = dF
	goto aE
aF:
	dH = m.G0
	aB = dH - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	dI = *(*int32)(unsafe.Add(a, _consts[36]))
	aC = dI
	aD = aB
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5083(m, aC, 25388804, aD)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto aL
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = p + 16
	m.StepsLeft = b
	return I
}
func Fn8970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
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
func Fn8994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, an, ao, ap, aq, ar, c, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, s, i, j, k, n, g, S, t, T, U, V, W int32
	var X, aF, aG, aH, aI, aJ, aK, aL, u, aM, aN, Y, Z, F, v, aO int32
	var aa, G, H, w, ab, o, e, I, aP, aQ, x, aR, ac, aS, aT, l int32
	var aU, aV, aW, y, z, aX, aY, ad, aZ, h, a0, a1, ae, J, p, af int32
	var ag, a2, A, B, q, K, a3, a4, a5, ah, a6, r, L, a7, ai, aj int32
	var ak, C, D, E, a8, al, am, a9, N, O, P, Q, R, ba, bb, bc int32
	var bd, be, bf, d, bg, bh, bi int32
	f = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	s = l0
	i = l1
	j = l2
	k = l3
	n = l4
	g = l5
	S = f
	t = f
	T = f
	U = f
	V = f
	W = f
	X = f
f:
	aF = m.G1
	if aF == 2 {
		goto g
	}
	u = f
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	Z = S
	F = T
	v = U
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
	aa = F
	G = W
	H = X
l:
	w = Z
	ab = t
	o = aa
	e = v
	I = V
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = m.G1
	if aP == 0 {
		goto n
	}
	x = ab
o:
	aR = m.G1
	ac = 0
	if base.B2i32(aR == ac)|base.B2i32(u == ac) != 0 {
		goto p
	}
	l = x
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	y = w
	z = I
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
	h = y
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	A = h
	B = l
	q = e
	K = z
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(u == 2) != 0 {
		goto x
	}
	ah = A
y:
	a6 = m.G1
	if a6 == 0 {
		goto z
	}
	aj = B
	ak = o
A:
	C = aj
	D = ak
	E = q
a:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	al = C
C:
	am = al
D:
	a9 = m.G1
	if a9 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 52
	ar = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = as
	i = aE
	j = at
	k = au
	n = av
	g = aw
	S = ax
	t = ay
	T = az
	U = aA
	V = aB
	W = aC
	X = aD
	goto f
b:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = R
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = H
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 52
	m.StepsLeft = b
	return 0
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	u = aL
	goto h
i:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = Y
	F = base.B2i32(uint32(Y) < uint32(j))
	v = aN
	goto j
k:
	if F == 0 {
		goto F
	}
	if uint32(n) <= uint32(k) {
		goto G
	}
	aa = k
	G = g + 20
	H = g + 28
	goto l
F:
	C = t
	D = k
	E = v
	goto a
G:
	C = t
	D = k
	E = v
	goto a
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	x = aQ
	goto o
p:
	m.StepsLeft = b - 1
	aS = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, w, j, g)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		N = w
		O = x
		P = e
		Q = I
		R = 0
		goto b
	}
	l = aS
	goto q
r:
	if l < 0 {
		am = l
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	y = aW
	z = aV
	goto s
t:
	m.StepsLeft = b - 1
	aY = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, y, j, g)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aZ = m.G1
	if aZ == ad {
		N = y
		O = l
		P = e
		Q = z
		R = ad
		goto b
	}
	h = aY
	goto u
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + l
	if uint32(h-123) < 4294967270 {
		goto c
	}
	if e&8192 == 0 {
		goto c
	}
	ae = h - 32
H:
	J = ae
	p = e | 262144
d:
	af = p & 32768
	if af != 0 {
		goto I
	}
	ag = p
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	A = J
	B = a2
	q = ag
	K = af
	goto w
c:
	if uint32(h-91) < 4294967270 {
		J = h
		p = e
		goto d
	}
	if e&540672 == 0 {
		J = h
		p = e
		goto d
	}
	ae = h | 32
	goto H
I:
	ag = p ^ 57344
	goto J
x:
	m.StepsLeft = b - 1
	a4 = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, A, o, g)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		N = A
		O = B
		P = q
		Q = K
		R = 2
		goto b
	}
	ah = a4
	goto y
z:
	r = ah + o
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = base.B2i32(uint32(j) <= uint32(L))
	if uint32(j) <= uint32(L) {
		C = a7
		D = r
		E = q
		goto a
	}
	ai = base.B2i32(uint32(r) < uint32(n))
	if uint32(r) < uint32(n) {
		w = L
		ab = ai
		o = r
		e = q
		I = K
		goto m
	}
	aj = ai
	ak = r
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	al = D - k
	goto C
E:
	m.StepsLeft = b
	return am
}
func Fn9350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bG = *(*int32)(unsafe.Add(a, _consts[83]))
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
	l = *(*int32)(unsafe.Add(a, _consts[84]))
	if 524286 < uint32(l) {
		F = H
		goto b
	}
	bJ = 28511872
	I = *(*int32)(unsafe.Add(a, _consts[84]))
	if I == l {
		goto W
	}
	ao = I
X:
	*(*int32)(unsafe.Add(a, _consts[84])) = ao
	if l != I {
		goto e
	}
	ap = 0
	bK = *(*int32)(unsafe.Add(a, _consts[83]))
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
	L = 25272945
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
	Fn5111(m, L, t)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5114(m)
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
	cz = Fn5802(m, aG)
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
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	aN = cB
	goto aw
aq:
	m.StepsLeft = b - 1
	cD = Fn5801(m, x)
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
	cW = *(*int32)(unsafe.Add(a, _consts[51]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[50]))
	a2 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a2 != 0 {
		B = a2
		goto j
	}
	m.StepsLeft = b - 1
	a3 = Fn11144(m)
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
	ba = *(*int32)(unsafe.Add(a, _consts[51]))
	if ba != 0 {
		V = ba
		goto k
	}
	m.StepsLeft = b - 1
	bb = Fn11144(m)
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
	Fn11488(m, W, D, X, X, A)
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
	dB = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	Y = Fn9367(m, dB+bf&524287*20)
	a = m.M
	b = m.StepsLeft
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	if dC == 1 {
		goto aL
	}
	if Y == 0 {
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, _consts[86]))
	Z = Y - dH
n:
	bh = Z>>4 + 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bh
	if bh == 0 {
		goto d
	}
l:
	dJ = *(*int32)(unsafe.Add(a, _consts[51]))
	if dJ != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn10103(m, e, bi)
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
	dI = *(*int32)(unsafe.Add(a, _consts[86]))
	Z = p - dI
	goto n
aL:
	dD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dE = *(*int32)(unsafe.Add(a, _consts[83]))
	dF = base.I32_div_s(c-dE, int32(20))
	m.StepsLeft = b - 1
	p = Fn9368(m, Y, dD, dF)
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
	dG = *(*int32)(unsafe.Add(a, _consts[86]))
	Z = p - dG
	goto n
aM:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10085(m, e+40)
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
func Fn9606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bu = *(*int32)(unsafe.Add(a, _consts[11]))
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
	bx = Fn7658(m, z, e, c)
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
	az = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = az
	bD = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	bE = Fn10831(m, bD)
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
	bX = Fn6003(m, o, H)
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
	b3 = Fn6003(m, D, X)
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
	cn = Fn4499(m, f, L, 0, aS, h)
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
	cs = Fn9605(m, c, q, p)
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
	cv = Fn9607(m, N, i, q, p)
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
	cP = Fn10851(m, P, an, ao)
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
	Fn5257(m, aq)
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
func Fn9750(m *base.Module, l0 int32) int32 {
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
	bK = Fn5802(m, T)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ax = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ax
	B = ax
	goto C
D:
	m.StepsLeft = b - 1
	bO = Fn5648(m, B, A, 5, l)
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
	aB = Fn11144(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aB
	C = aB
	goto I
J:
	m.StepsLeft = b - 1
	bT = Fn5648(m, C, A, 8197, 24)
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
	bX = Fn5850(m, D, e, D, D)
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
	cd = Fn9527(m, E, c)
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
	cg = *(*int32)(unsafe.Add(a, _consts[87]))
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
	cy = Fn4640(m, q, aJ)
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
	cE = Fn4640(m, ac, ad)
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
func Fn9758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aW = Fn7454(m, u)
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
	a1 = Fn7454(m, w)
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
	a4 = Fn9686(m, o, v, B, ai)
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
	bo = Fn10851(m, D, P, Q)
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
	Fn5257(m, S)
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
	bH = Fn8607(m, l, p, q, E, 0)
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
	bN = Fn9686(m, o, F, G, as)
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
	bR = Fn7454(m, H)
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
	bU = Fn9686(m, o, I, ax, 0)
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
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aH = Fn9868(m, v, w, 24576)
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
	aN = Fn4608(m, c)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[14]))
	if aQ <= ac {
		A = 0
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ac<<4)+uint32(_consts[15])))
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
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aZ = Fn9561(m, r, c)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[11]))
	a5 = *(*int32)(unsafe.Add(a, _consts[87]))
	G = a4
	H = a5
	goto D
E:
	m.StepsLeft = b - 1
	a7 = Fn9524(m, G, 0, h, H)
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
	Fn9869(m, c, s, t, g)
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
	bf = Fn9870(m, c, I, g)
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
	bk = *(*int32)(unsafe.Add(a, _consts[88]))
	S = bk
	goto S
T:
	m.StepsLeft = b - 1
	Fn5083(m, S, 25205489, f)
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
func Fn9790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aK, aL, aM, aN, aO, c, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, G, ab, j, ac, ad, ae, af, ag, ah, ai, aj, ak, a1 int32
	var a2, a3, a4, a5, a6, a7, p, a8, a9, al, am, H, n, q, ba, r int32
	var I, s, an, ao, o, t, u, k, bb, J, v, i, bc, ap, aq, ar int32
	var K, L, bd, as, be, bf, N, bg, O, e, bh, bi, at, bj, w, bk int32
	var au, x, h, bl, y, bm, bn, bo, P, av, z, g, l, bp, bq, br int32
	var A, bs, bt, aw, ax, ay, bu, az, Q, R, aA, bv, bw, aB, S, aC int32
	var B, aD, aE, aF, aG, aH, aI, bx, C, D, E, F, by, aJ, T, bz int32
	var U, V, W, X, Y, Z, aa, bA, bB, bC, bD, bE, bF, d, bG, bH int32
	var bI int32
	f = 0
	aK = m.G1
	if aK == 2 {
		goto e
	}
	G = l0
	ab = l1
	j = l2
	ac = f
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
	aj = f
	ak = f
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	p = f
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	H = ac
	n = af
	q = ah
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	r = ai
l:
	I = G
	s = ab
	an = H
	ao = ad
	o = ae
	t = ag
	u = aj
	k = ak
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto n
	}
	v = an
	i = ao
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	L = v
q:
	bd = m.G1
	as = 0
	if base.B2i32(bd == as)|base.B2i32(p == as) != 0 {
		goto r
	}
	N = i
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
u:
	O = L
	e = N
v:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	w = u
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	x = O
	h = t
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	z = x
	g = o
	l = k
B:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
	A = z
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	aD = A
	aE = e
F:
	aF = aD
	aG = aE
	aH = g
	aI = l
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	C = aF
	D = aG
	E = aH
	F = aI
a:
	by = m.G1
	if by == 0 {
		goto I
	}
J:
	T = q
c:
	bz = m.G1
	if bz == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 48
	aO = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = aP
	ab = a0
	j = aQ
	ac = aR
	ad = aS
	ae = aT
	af = aU
	ag = aV
	ah = aW
	ai = aX
	aj = aY
	ak = aZ
	goto f
b:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aa
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Z
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 48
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
	p = a7
	goto h
i:
	a9 = m.G0
	al = a9 - 16
	m.G0 = al
	am = 0
	H = base.B2i32(G <= am)
	n = al
	q = am
	goto j
k:
	if H != 0 {
		T = q
		goto c
	}
	r = j + 16
	goto l
n:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	v = base.B2i32(J == 0)
	i = J
	goto o
p:
	if v != 0 {
		K = v
		goto d
	}
	ap = i & 3
	if ap != 0 {
		K = ap
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = base.B2i32(aq&31 == 5)
	if aq&31 == 5 {
		O = ar
		e = i
		goto v
	}
	K = ar
d:
	L = K
	goto q
r:
	m.StepsLeft = b - 1
	be = Fn7669(m, i, 5, 25250815, 3377)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		U = L
		V = i
		W = o
		X = t
		Y = u
		Z = k
		aa = 0
		goto b
	}
	N = be
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	goto u
w:
	m.StepsLeft = b - 1
	bi = Fn4645(m, j, e)
	a = m.M
	b = m.StepsLeft
	at = 1
	bj = m.G1
	if bj == at {
		U = O
		V = e
		W = o
		X = t
		Y = u
		Z = k
		aa = at
		goto b
	}
	w = bi
	goto x
y:
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	x = base.B2i32(au == 0)
	h = au
	goto z
A:
	if x != 0 {
		aF = x
		aG = e
		aH = o
		aI = k
		goto G
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bm = base.B2i32(y < h)
	if y < h {
		C = bm
		D = e
		E = y
		F = k
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bn&32 != 0 {
		goto L
	}
	P = r
M:
	av = P + y
	z = P
	g = av - h
	l = av
	goto B
L:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	P = bo
	goto M
C:
	m.StepsLeft = b - 1
	bq = Fn8967(m, w, z, g, l)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		U = z
		V = e
		W = g
		X = h
		Y = w
		Z = l
		aa = 2
		goto b
	}
	A = bq
	goto D
E:
	bt = base.B2i32(A != g)
	if A != g {
		C = bt
		D = e
		E = g
		F = l
		goto a
	}
	aw = e + 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ay = base.B2i32(ax&32 == 0)
	if ax&32 == 0 {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aw)))
	az = bu
O:
	if h != 0 {
		goto P
	}
Q:
	B = 0
R:
	if B != 0 {
		C = B
		D = ay
		E = g
		F = l
		goto a
	}
	aD = B
	aE = ay
	goto F
N:
	az = aw
	goto O
P:
	Q = g
	R = az
	aA = h
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aB = bv - bw
	if aB != 0 {
		B = aB
		goto R
	}
	S = 1
	aC = aA - S
	if aC != 0 {
		Q = Q + S
		R = R + S
		aA = aC
		goto S
	}
	goto Q
H:
	T = 6
	goto c
I:
	aJ = I - 1
	if aJ != 0 {
		I = aJ
		s = s + 4
		an = C
		ao = D
		o = E
		t = h
		u = w
		k = F
		goto m
	}
	goto J
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return T
}
func Fn9875(m *base.Module, l0 int32, l1 int32) int32 {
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
	ai = 25250815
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
	cn = Fn11065(m, F, H, al, al)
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
	cs = Fn10007(m, H)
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
	cr = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[89])))
	am = u
	an = cr
	goto h
au:
	m.StepsLeft = b - 1
	Fn5149(m, F, ai, ao, e)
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
	aq = 25250815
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
	c3 = Fn11065(m, K, N, at, at)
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
	c8 = Fn10007(m, N)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[89])))
	au = x
	av = c7
	goto l
aJ:
	m.StepsLeft = b - 1
	Fn5149(m, K, aq, aw, f)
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
	ds = Fn4608(m, d)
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
	dv = *(*int32)(unsafe.Add(a, _consts[14]))
	if dv <= bo {
		ax = 0
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bo<<4)+uint32(_consts[15])))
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
	dB = Fn9543(m, U, W, V)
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
	dJ = Fn8804(m, z)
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
	Fn5281(m, aD, 6, 10)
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
	Fn5113(m, 25281064, bF)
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
	eB = Fn5127(m, A)
	a = m.M
	b = m.StepsLeft
	aK = eB
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5126(m, A, aK, aI)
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
func Fn10149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if C == 27870656 {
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
	Fn5123(m, i, 27870656)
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
	aN = *(*int32)(unsafe.Add(a, _consts[50]))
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
	aQ = Fn10138(m, e, c, g, I, J)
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
	Fn10142(m, H, ac)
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
	Fn5124(m, l, 25257899)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[10]))
	R = a3
	goto H
I:
	m.StepsLeft = b - 1
	Fn5083(m, R, 25286320, q)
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
func Fn10425(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aI, aJ, aK, aL, aM, w, aN, aO, aP, aQ, aR, c, R, S, T int32
	var U, aS, aT, aU, aV, aW, aX, aY, e, aZ, ak, x, a0, a1, a2, a3 int32
	var a4, y, a5, a6, a7, a8, a9, f, z, A, al, am, ba, bb, bc, bd int32
	var be, bf, bg, K, bh, bi, an, o, B, bj, bk, ao, ap, V, C, D int32
	var bl, L, W, X, bm, aq, bn, bo, ar, bp, as, bq, N, br, E, F int32
	var G, bs, at, bt, bu, au, av, aw, bv, bw, bx, Y, by, bz, bA, Z int32
	var aa, ab, ac, bB, bC, bD, bE, bF, bG, H, bH, bI, bJ, ax, bK, d int32
	var bL, ay, az, O, p, q, bM, r, bN, bO, bP, aA, bQ, ad, bR, ae int32
	var bS, bT, bU, af, bV, ag, bW, bX, bY, aB, P, bZ, aC, aD, ah, s int32
	var b0, aE, g, t, b1, b2, b3, b4, b5, b6, ai, b7, b8, aF, u, b9 int32
	var ca, I, cb, cc, cd, ce, aG, cf, Q, cg, ch, ci, aH, cj, aj, ck int32
	var cl, cm, cn, co, h, i, j, k, l, n, cp, cq, cr, cs, ct, cu int32
	var J, cv, cw, cx int32
	_ = cl
	v = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	c = l0
	R = v
	S = v
	T = v
	U = v
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	e = v
k:
	aZ = m.G1
	ak = 0
	if base.B2i32(aZ == ak)|base.B2i32(e == ak) != 0 {
		goto l
	}
	d = T
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	O = R
	p = S
	q = U
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	r = O
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
s:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	ad = r
u:
	bR = m.G1
	if bR == 0 {
		P = ad
		goto c
	}
	ae = ad
v:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	af = ae
x:
	bV = m.G1
	if bV == 0 {
		P = af
		goto c
	}
	ag = af
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	aB = ag
A:
	P = aB
c:
	bZ = m.G1
	if bZ == 0 {
		goto B
	}
	ah = P
	s = p
C:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	g = ah
	t = q
E:
	b1 = m.G1
	if b1 == 0 {
		goto F
	}
G:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	ai = s
I:
	b7 = m.G1
	if b7 == 0 {
		goto J
	}
	aF = ai
K:
	u = aF
d:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	I = u
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
O:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	aG = c
Q:
	cf = m.G1
	if cf == 0 {
		goto b
	}
	Q = aG
R:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	aH = Q
T:
	cj = m.G1
	if cj == 0 {
		goto b
	}
	aj = aH
U:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
b:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	c = aN
	R = aR
	S = aO
	T = aP
	U = aQ
	goto i
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = n
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 20
	m.StepsLeft = b
	return 0
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	e = aY
	goto k
l:
	x = 0
	a0 = m.G1
	if a0 == 2 {
		goto X
	}
	f = c
	z = x
	A = x
	al = x
	am = x
Y:
	ba = m.G1
	if ba == 2 {
		goto Z
	}
	K = x
aa:
	bh = m.G1
	if bh == 0 {
		goto ab
	}
	o = al
	B = am
ac:
	bj = m.G1
	if bj == 0 {
		goto ad
	}
	V = z
	C = A
	D = o
ae:
	bl = m.G1
	if bl == 0 {
		goto af
	}
	X = V
ag:
	bm = m.G1
	aq = 0
	if base.B2i32(bm == aq)|base.B2i32(K == aq) != 0 {
		goto ah
	}
ai:
	bo = m.G1
	if bo == 0 {
		goto aj
	}
	ar = X
ak:
	bp = m.G1
	if bp == 0 {
		goto al
	}
	E = ar
	F = C
	G = D
e:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(K == 1) != 0 {
		goto am
	}
an:
	bu = m.G1
	if bu == 0 {
		goto ao
	}
	au = E
	av = F
	aw = G
ap:
	bv = m.G1
	if bv == 0 {
		goto aq
	}
	Y = au
ar:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(K == 2) != 0 {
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
g:
	bK = m.G1
	if bK == 1 {
		h = c
		i = R
		j = S
		k = T
		l = U
		n = 0
		goto a
	}
	d = ax
	goto m
X:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	f = a5
	z = a6
	A = a9
	al = a7
	am = a8
	goto Y
f:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ac
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aa
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	ax = 0
	goto g
Z:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	K = bg
	goto aa
ab:
	bi = m.G0
	an = bi - 16
	m.G0 = an
	o = base.B2i32(f == 0)
	B = an
	goto ac
ad:
	if o != 0 {
		E = z
		F = A
		G = o
		goto e
	}
	if f&3 != 0 {
		E = z
		F = A
		G = o
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bk&31 != 12 {
		E = z
		F = A
		G = o
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ap = ao & -2
	V = ap
	C = ao
	D = ap
	goto ae
af:
	L = V
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 27871152 {
		ar = L
		goto ak
	}
	W = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if W != 0 {
		L = W
		goto av
	}
	X = W
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5123(m, D, 27871152)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		Z = X
		aa = C
		ab = D
		ac = 0
		goto f
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	as = f + 20
	if C&1 == 0 {
		goto aw
	}
	N = as
ax:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(N+28))))
	if br&14336 == 6144 {
		au = N
		av = C
		aw = D
		goto ap
	}
	m.G0 = B + 16
	ax = N
	goto g
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	N = bq
	goto ax
am:
	m.StepsLeft = b - 1
	Fn5124(m, f, 25267468)
	a = m.M
	b = m.StepsLeft
	at = 1
	bt = m.G1
	if bt == at {
		Z = E
		aa = F
		ab = G
		ac = at
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	bx = Fn7626(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	Y = bw
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5083(m, Y, 25386964, B)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		Z = Y
		aa = av
		ab = aw
		ac = 2
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ay = d + 28
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	O = az
	p = ay
	q = az & 16384
	goto o
p:
	if q != 0 {
		P = O
		goto c
	}
	r = int32(uint32(O)>>11)&7 - 1
	goto q
r:
	switch r {
	case 0:
	case 1:
		ae = r
		goto v
	default:
		ag = r
		goto y
	}
	goto s
t:
	m.StepsLeft = b - 1
	bP = Fn10373(m, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bQ = m.G1
	if bQ == aA {
		h = c
		i = r
		j = p
		k = d
		l = q
		n = aA
		goto a
	}
	ad = bP
	goto u
w:
	m.StepsLeft = b - 1
	bT = Fn10391(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = c
		i = ae
		j = p
		k = d
		l = q
		n = 2
		goto a
	}
	af = bT
	goto x
z:
	m.StepsLeft = b - 1
	bX = Fn10392(m, c)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		h = c
		i = ag
		j = p
		k = d
		l = q
		n = 3
		goto a
	}
	aB = bX
	goto A
B:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aD = 448
	ah = base.B2i32(aC&aD != aD)
	s = aC
	goto C
D:
	if ah != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+20)))
	g = aE
	t = base.B2i32(aE == 2)
	goto E
F:
	if t != 0 {
		u = s
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[90]))
	if b2 == g {
		u = s
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[91]))
	if b3 == g {
		u = s
		goto d
	}
	goto G
H:
	m.StepsLeft = b - 1
	b5 = Fn10455(m, g, c)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		h = c
		i = g
		j = s
		k = d
		l = t
		n = 4
		goto a
	}
	ai = b5
	goto I
J:
	if ai != 0 {
		goto b
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	aF = b8
	goto K
L:
	ca = u & 49151
	*(*uint16)(unsafe.Add(a, uint32(d+28))) = uint16(ca)
	I = int32(uint32(u)>>11)&7 - 1
	goto M
N:
	switch I {
	case 0:
	case 1:
		Q = c
		goto R
	default:
		aj = c
		goto U
	}
	goto O
P:
	m.StepsLeft = b - 1
	cd = Fn10373(m, c)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		h = c
		i = g
		j = I
		k = d
		l = t
		n = 5
		goto a
	}
	aG = cd
	goto Q
S:
	m.StepsLeft = b - 1
	ch = Fn10391(m, Q)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = Q
		i = g
		j = I
		k = d
		l = t
		n = 6
		goto a
	}
	aH = ch
	goto T
V:
	m.StepsLeft = b - 1
	cl = Fn10392(m, aj)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = aj
		i = g
		j = I
		k = d
		l = t
		n = 7
		goto a
	}
	goto b
W:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	m.StepsLeft = b
	return int32(uint32(co)>>5)&14 | 1
}
func Fn10426(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aP, aQ, aR, aS, aT, u, aU, aV, aW, aX, aY, c, T, U, o int32
	var V, aZ, a0, a1, a2, a3, a4, a5, e, a6, an, v, a7, a8, a9, ba int32
	var bb, w, bc, bd, be, bf, bg, f, x, y, ao, ap, bh, bi, bj, bk int32
	var bl, bm, bn, I, bo, bp, aq, p, z, bq, br, ar, as, W, A, B int32
	var bs, J, X, Y, bt, at, bu, bv, au, bw, av, bx, K, by, C, D int32
	var E, bz, aw, bA, bB, ax, ay, az, bC, bD, bE, Z, bF, bG, bH, aa int32
	var ab, ac, ad, bI, bJ, bK, bL, bM, bN, F, bO, bP, bQ, aA, bR, d int32
	var bS, aB, L, q, bT, r, bU, bV, bW, aC, bX, ae, bY, af, bZ, b0 int32
	var b1, ag, b2, ah, b3, b4, b5, aD, N, b6, aE, b7, ai, s, b8, aF int32
	var O, g, b9, aG, ca, aH, aI, aj, cb, cc, cd, ak, ce, aJ, P, cf int32
	var aK, al, aL, G, Q, R, cg, ch, ci, cj, aM, ck, S, cl, cm, cn int32
	var aN, co, am, cp, cq, cr, cs, ct, aO, h, i, j, k, l, n, cu int32
	var cv, cw, cx, cy, cz, H, cA, cB, cC int32
	_ = cq
	t = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	c = l0
	T = t
	U = t
	o = t
	V = t
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	e = t
k:
	a6 = m.G1
	an = 0
	if base.B2i32(a6 == an)|base.B2i32(e == an) != 0 {
		goto l
	}
	d = U
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	L = T
	q = V
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	r = L
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
s:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	ae = r
u:
	bY = m.G1
	if bY == 0 {
		N = ae
		goto c
	}
	af = ae
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	ag = af
x:
	b2 = m.G1
	if b2 == 0 {
		N = ag
		goto c
	}
	ah = ag
y:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	aD = ah
A:
	N = aD
c:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	ai = N
	s = q
C:
	b8 = m.G1
	if b8 == 0 {
		goto D
	}
	O = ai
	g = o
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	aj = O
G:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	ak = aj
I:
	ce = m.G1
	if ak != 0 {
		goto J
	}
	aJ = 1
K:
	if aJ == 0 {
		goto b
	}
	P = ak
d:
	cf = m.G1
	if cf == 0 {
		goto L
	}
	G = P
	Q = d
	R = g
M:
	cg = m.G1
	if cg == 0 {
		goto N
	}
O:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	aM = c
Q:
	ck = m.G1
	if ck == 0 {
		goto b
	}
	S = aM
R:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	aN = S
T:
	co = m.G1
	if co == 0 {
		goto b
	}
	am = aN
U:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
b:
	cs = m.G1
	if cs == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aU
	T = aY
	U = aV
	o = aW
	V = aX
	goto i
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = n
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = l
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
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
	e = a5
	goto k
l:
	v = 0
	a7 = m.G1
	if a7 == 2 {
		goto X
	}
	f = c
	x = v
	y = v
	ao = v
	ap = v
Y:
	bh = m.G1
	if bh == 2 {
		goto Z
	}
	I = v
aa:
	bo = m.G1
	if bo == 0 {
		goto ab
	}
	p = ao
	z = ap
ac:
	bq = m.G1
	if bq == 0 {
		goto ad
	}
	W = x
	A = y
	B = p
ae:
	bs = m.G1
	if bs == 0 {
		goto af
	}
	Y = W
ag:
	bt = m.G1
	at = 0
	if base.B2i32(bt == at)|base.B2i32(I == at) != 0 {
		goto ah
	}
ai:
	bv = m.G1
	if bv == 0 {
		goto aj
	}
	au = Y
ak:
	bw = m.G1
	if bw == 0 {
		goto al
	}
	C = au
	D = A
	E = B
e:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(I == 1) != 0 {
		goto am
	}
an:
	bB = m.G1
	if bB == 0 {
		goto ao
	}
	ax = C
	ay = D
	az = E
ap:
	bC = m.G1
	if bC == 0 {
		goto aq
	}
	Z = ax
ar:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(I == 2) != 0 {
		goto as
	}
at:
	bH = m.G1
	if bH == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = m.G1
	if bR == 1 {
		h = c
		i = T
		j = U
		k = o
		l = V
		n = 0
		goto a
	}
	d = aA
	goto m
X:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	be = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f = bc
	x = bd
	y = bg
	ao = be
	ap = bf
	goto Y
f:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ad
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ab
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	aA = 0
	goto g
Z:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	I = bn
	goto aa
ab:
	bp = m.G0
	aq = bp - 16
	m.G0 = aq
	p = base.B2i32(f == 0)
	z = aq
	goto ac
ad:
	if p != 0 {
		C = x
		D = y
		E = p
		goto e
	}
	if f&3 != 0 {
		C = x
		D = y
		E = p
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br&31 != 12 {
		C = x
		D = y
		E = p
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f+16)))
	as = ar & -2
	W = as
	A = ar
	B = as
	goto ae
af:
	J = W
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 27871152 {
		au = J
		goto ak
	}
	X = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if X != 0 {
		J = X
		goto av
	}
	Y = X
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5123(m, B, 27871152)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aa = Y
		ab = A
		ac = B
		ad = 0
		goto f
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	av = f + 20
	if A&1 == 0 {
		goto aw
	}
	K = av
ax:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(K+28))))
	if by&14336 == 6144 {
		ax = K
		ay = A
		az = B
		goto ap
	}
	m.G0 = z + 16
	aA = K
	goto g
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	K = bx
	goto ax
am:
	m.StepsLeft = b - 1
	Fn5124(m, f, 25267468)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bA = m.G1
	if bA == aw {
		aa = C
		ab = D
		ac = E
		ad = aw
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bD = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	bE = Fn7626(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	Z = bD
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5083(m, Z, 25386964, z)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aa = Z
		ab = ay
		ac = az
		ad = 2
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	L = aB & 16384
	q = aB
	goto o
p:
	if L != 0 {
		N = L
		goto c
	}
	r = int32(uint32(q)>>11)&7 - 1
	goto q
r:
	switch r {
	case 0:
	case 1:
		af = r
		goto v
	default:
		ah = r
		goto y
	}
	goto s
t:
	m.StepsLeft = b - 1
	bW = Fn10373(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bX = m.G1
	if bX == aC {
		h = c
		i = r
		j = d
		k = o
		l = q
		n = aC
		goto a
	}
	ae = bW
	goto u
w:
	m.StepsLeft = b - 1
	b0 = Fn10391(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = c
		i = af
		j = d
		k = o
		l = q
		n = 2
		goto a
	}
	ag = b0
	goto x
z:
	m.StepsLeft = b - 1
	b4 = Fn10392(m, c)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = c
		i = ah
		j = d
		k = o
		l = q
		n = 3
		goto a
	}
	aD = b4
	goto A
B:
	aE = d + 24
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	ai = b7 & 511
	s = aE
	goto C
D:
	if ai != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+20)))
	O = base.B2i32(aF == 2)
	g = aF
	goto E
F:
	if O != 0 {
		P = O
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[90]))
	ca = base.B2i32(g == aG)
	if g == aG {
		P = ca
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[91]))
	aI = base.B2i32(g == aH)
	if g == aH {
		P = aI
		goto d
	}
	aj = aI
	goto G
H:
	m.StepsLeft = b - 1
	cc = Fn10455(m, g, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = c
		i = aj
		j = d
		k = g
		l = s
		n = 4
		goto a
	}
	ak = cc
	goto I
J:
	aJ = ce
	goto K
L:
	aK = d + 28
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aL = al & 49151
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(aL)
	G = int32(uint32(al)>>11)&7 - 1
	Q = al
	R = aL
	goto M
N:
	switch G {
	case 0:
	case 1:
		S = c
		goto R
	default:
		am = c
		goto U
	}
	goto O
P:
	m.StepsLeft = b - 1
	ci = Fn10373(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = c
		i = G
		j = Q
		k = R
		l = s
		n = 5
		goto a
	}
	aM = ci
	goto Q
S:
	m.StepsLeft = b - 1
	cm = Fn10391(m, S)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = S
		i = G
		j = Q
		k = R
		l = s
		n = 6
		goto a
	}
	aN = cm
	goto T
V:
	m.StepsLeft = b - 1
	cq = Fn10392(m, am)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		h = am
		i = G
		j = Q
		k = R
		l = s
		n = 7
		goto a
	}
	goto b
W:
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = 1
	m.StepsLeft = b
	return ct<<(uint(aO)%32)&1022 | aO
}
func Fn10546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9568(m, b)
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
	aL = Fn10573(m, f, g, q)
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
	aR = Fn4640(m, b, d)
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
	Fn9595(m, y, z)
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
	bo = Fn4640(m, b, d)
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
	bs = *(*int32)(unsafe.Add(a, _consts[14]))
	if bs <= ai {
		A = 0
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[15])))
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
	bB = Fn9541(m, D, C, 0, E)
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
	Fn5227(m, b)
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
func Fn10709(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, U, V, W, X, Y, o, Z, aa, ab, c, y, z, ac, ad, ae int32
	var af, ag, ah, ai, j, aj, ak, A, k, e, al, B, f, am, l, C int32
	var an, D, p, ao, E, ap, F, aq, g, ar, G, as, at, au, av, aw int32
	var ax, ay, d, az, aA, aB, aC, aD, aE, aF, q, aG, r, aH, aI, H int32
	var I, J, s, aJ, K, aK, aL, aM, L, aN, aO, N, aP, aQ, aR, aS int32
	var aT, O, aU, aV, aW, aX, aY, P, aZ, a0, a1, Q, h, n, a2, R int32
	var t, a3, S, T, u, a4, a5, a6, v, w, a7, a8, a9, ba, bb, bc int32
	var x, bd, be, bf int32
	i = 0
	U = m.G1
	if U == 2 {
		goto h
	}
	c = l0
	y = i
	z = i
i:
	ac = m.G1
	if ac == 2 {
		goto j
	}
	j = i
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	k = y
	e = z
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	l = k
	C = i
o:
	an = m.G1
	if an == 0 {
		goto p
	}
	p = l
q:
	ao = m.G1
	E = 0
	if base.B2i32(ao == E)|base.B2i32(j == E) != 0 {
		goto r
	}
s:
	F = p
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	g = F
b:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	u = g
y:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	a6 = m.G1
	if a6 == 0 {
		goto B
	}
	m.StepsLeft = b
	return
h:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = Z
	y = aa
	z = ab
	goto i
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = b
	return
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto k
l:
	ak = m.G0
	A = ak - 16
	m.G0 = A
	k = base.B2i32(c == 0)
	e = A
	goto m
n:
	if k != 0 {
		g = k
		goto b
	}
	B = c & 3
	if B != 0 {
		g = B
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(f&31 == 26)&base.B2i32(f&127002 != 53274) == 0 {
		goto C
	}
D:
	l = f
	C = base.B2i32(f&16415 != 16389)
	goto o
C:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	if am&8 != 0 {
		g = f
		goto b
	}
	goto D
p:
	if C != 0 {
		F = l
		goto t
	}
	D = l & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = D
	goto q
r:
	m.StepsLeft = b - 1
	Fn5229(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = p
		w = 0
		goto c
	}
	goto s
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return
v:
	G = 0
	as = m.G1
	if as == 2 {
		goto E
	}
	d = c
F:
	az = m.G1
	if az == 2 {
		goto G
	}
	q = G
H:
	aG = m.G1
	if aG != 0 {
		goto I
	}
	r = base.B2i32(d == 0)
J:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto K
	}
	if r != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H&2048 != 0 {
		goto d
	}
	I = base.B2i32(H&16415 != 16389)
L:
	if I != 0 {
		goto M
	}
	J = 1
N:
	s = 0
	aJ = m.G1
	if base.B2i32(aJ == s)|base.B2i32(q == s) != 0 {
		goto O
	}
	K = s
P:
	if K != 0 {
		goto Q
	}
R:
	aL = m.G1
	if aL == 0 {
		goto e
	}
d:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(q == 1) != 0 {
		goto S
	}
T:
	aO = m.G1
	if aO == 0 {
		goto U
	}
e:
	P = 1
	aZ = m.G1
	if aZ == P {
		v = g
		w = P
		goto c
	}
	goto w
E:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	d = ay
	goto F
f:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = N
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = d
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + O
	goto e
G:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	q = aF
	goto H
I:
	r = G
	goto J
K:
	I = r
	goto L
M:
	J = aH
	goto N
O:
	K = J
	goto P
Q:
	m.StepsLeft = b - 1
	Fn9568(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		N = 0
		goto f
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5227(m, d)
	a = m.M
	b = m.StepsLeft
	L = 1
	aN = m.G1
	if aN == L {
		N = L
		goto f
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a1 = *(*int32)(unsafe.Add(a, _consts[92]))
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	h = c + 4
a:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto V
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if a2&8220 != 0 {
		goto W
	}
	S = n
X:
	T = S
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	u = a1
	goto y
g:
	switch c {
	case 0:
		h = 28510708
		goto a
	default:
	case 2:
		goto Z
	case 6:
		goto aa
	}
	if c&1 != 0 {
		goto ab
	}
	Q = 28512220
ac:
	h = Q
	goto a
aa:
	h = 28510704
	goto a
Z:
	h = 28510700
	goto a
ab:
	Q = 28510636
	goto ac
V:
	T = 0
	goto Y
W:
	R = n
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(R+20)))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if a3&8220 != 0 {
		R = t
		goto ad
	}
	S = t
	goto X
z:
	m.StepsLeft = b - 1
	Fn5083(m, u, 25386874, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		v = u
		w = 2
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bm = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bm
	x = 1
	G = ar
	W = bm
	goto A
B:
	m.StepsLeft = b - 1
	cO = Fn11020(m, w, w)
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
	bz = Fn10859(m, by)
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
	Fn5113(m, 25272778, bB)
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
	bO = Fn10859(m, bN)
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
	Fn5113(m, 25272778, bQ)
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
	K = 25230311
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
	d1 = Fn11027(m)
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
	d5 = Fn11149(m, ad)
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
	ea = Fn5091(m, 0, ae, af, K, A)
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
	ed = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aN
	ee = *(*int32)(unsafe.Add(a, _consts[19]))
	aO = ed
	aP = ee
	aQ = t + 12
	goto bf
bg:
	bY = 1
	m.StepsLeft = b - 1
	eg = Fn11004(m, aO, aP, bY, aQ)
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
	ex = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(ex) <= uint32(N) {
		a0 = ag
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, _consts[35]))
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
	a3 = 25385582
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
	eZ = Fn9562(m, 120)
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
	Fn9413(m, C, a9, a3, aj)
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
	fA = Fn9502(m, 28477080, al, cj)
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
	Fn5113(m, 25237102, 0)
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
	Fn5113(m, 25237102, 0)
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
	fN = Fn9987(m, U)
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
	Fn10966(m, w, c, 3, D, d)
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
	f7 = Fn9983(m, c)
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
	Fn10966(m, w, bi, 2, D, d)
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
func Fn11084(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[41]))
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
	a9 = Fn11083(m, s, C, d, d, d, d, d, d, d)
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
	e = *(*int32)(unsafe.Add(a, _consts[41]))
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
	bg = Fn11083(m, H, F, X, G, v, v, v, v, v)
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
	I = 25235486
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
	bA = Fn11183(m, I, aa, ab)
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
	Fn5257(m, ad)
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
	J = 25235486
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
	b7 = Fn11183(m, J, ag, ah)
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
	Fn5257(m, aj)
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
func Fn11180(m *base.Module) int32 {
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
	al = *(*int32)(unsafe.Add(a, _consts[41]))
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
	bm = Fn11181(m, l, aF, x)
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
	bt = Fn11181(m, D, X, C)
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
	Z = 25272652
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
	Fn5111(m, Z, E)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5114(m)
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
func Fn11665(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aR = Fn11616(m, c, e, 4)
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
	aX = Fn11616(m, c, n, 4)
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
	bg = *(*int32)(unsafe.Add(a, _consts[93]))
	O = bg
	goto L
M:
	as = 1
	m.StepsLeft = b - 1
	bi = Fn12686(m, 25393853, 33, as, O)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == as {
		goto Q
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn12533(m)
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
func Fn11691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[94]))))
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
	C = I + 27877680
	s = g + 16
	W = az
	goto k
l:
	m.StepsLeft = b - 1
	Fn11684(m, B, f, C, s, 2)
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
	a6 = Fn11616(m, f, 24, 4)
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
	Fn11716(m)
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
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229540
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25299509
	*(*int32)(unsafe.Add(a, uint32(n))) = 25340541
	U = n
	goto W
X:
	m.StepsLeft = b - 1
	bM = Fn12680(m, 28479440, 25402732, U)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12533(m)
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
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25229540
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25299509
	*(*int32)(unsafe.Add(a, uint32(o))) = 25264150
	V = o
	goto ah
ai:
	m.StepsLeft = b - 1
	cj = Fn12680(m, 28479440, 25402732, V)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12533(m)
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
func Fn12004(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	af = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(c)+25)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[96]))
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
	am = Fn11616(m, v, 36, 4)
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
func Fn12229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11628(m, O, P, t)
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
	Fn11635(m, Q, g, R)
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
	Fn11628(m, T, U, S)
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
	Fn11688(m, al, aj, q, ak, 253, d)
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
	Fn12228(m, a0, q, a1, D, C)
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
	Fn5847(m, cI, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 32
	goto K
}
func Fn12446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aK = Fn12447(m, T, i, q, r, s)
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
	aU = Fn12447(m, b, i, u, v, w)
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
func Fn12664(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aG, aH, aI, aJ, aK, i, aL, aM, aN, aO, aP, aQ, d, e, T int32
	var U, V, W, aR, aS, aT, aU, aV, aW, aX, k, aY, aZ, X, a0, l int32
	var a1, a2, a3, a4, a5, B, C, r, Y, a6, Z, aa, ab, D, s, f int32
	var a7, t, E, ac, ad, a8, ae, F, af, ag, ah, a9, ai, c, aj, g int32
	var ba, u, bb, ak, bc, bd, al, be, bf, am, n, bg, bh, o, an, bi int32
	var bj, ao, bk, p, bl, v, bm, ap, G, bn, bo, bp, aq, ar, bq, as int32
	var at, H, au, I, br, bs, av, aw, bt, J, bu, bv, bw, bx, by, K int32
	var bz, bA, bB, w, ax, ay, bC, bD, bE, bF, bG, bH, bI, az, bJ, bK int32
	var L, N, q, bL, aA, bM, bN, O, bO, aB, bP, bQ, P, aC, bR, bS int32
	var bT, bU, bV, bW, Q, bX, bY, bZ, aD, b0, aE, b1, b2, aF, R, S int32
	var b3, x, y, z, A, b4, b5, b6, b7, b8, b9, j, ca, cb, cc int32
	h = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	d = l0
	e = l1
	T = h
	U = h
	V = h
	W = h
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	k = h
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	D = T
	s = U
	f = W
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	c = D
	aj = h
	g = V
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	u = s
p:
	bb = m.G1
	ak = 0
	if base.B2i32(bb == ak)|base.B2i32(k == ak) != 0 {
		goto q
	}
	al = u
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	am = al
t:
	n = am
u:
	bg = m.G1
	bh = m.G1
	if bh != 0 {
		goto v
	}
	o = base.B2i32(n&255 != 97)
w:
	if o != 0 {
		goto x
	}
	an = 1
y:
	if an != 0 {
		goto z
	}
	H = o
	au = n
	I = g
A:
	br = m.G1
	bs = m.G1
	if bs != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	av = I & 8
C:
	if av != 0 {
		goto D
	}
	aw = 1
E:
	if aw == 0 {
		goto b
	}
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	aE = d
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
b:
	b2 = m.G1
	if b2 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 5370
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 5371
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5372
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5373
	m.StepsLeft = b - 1
	aF = Fn12687(m)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	if R != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	m.StepsLeft = b - 1
	Fn12688(m)
	a = m.M
	b = m.StepsLeft
I:
	S = c
d:
	b3 = m.G1
	if b3 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	T = aN
	U = aO
	V = aQ
	W = aP
	goto h
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = A
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = z
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 24
	m.StepsLeft = b
	return 0
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	k = aX
	goto j
k:
	aZ = m.G0
	X = aZ - 32
	m.G0 = X
	a0 = 25300402
	l = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if a1 == l&255 {
		goto M
	}
	a2 = 25300403
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if a3 == l&255 {
		B = a2
		C = 3
		goto e
	}
	a4 = 25300404
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if a5 != l&255 {
	}
	B = a4
	C = 2
e:
	r = B
	Y = C
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if l&255 == a6 {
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
	D = ab
	s = l
	f = X
	goto l
M:
	B = a0
	C = 4
	goto e
O:
	ab = r
	goto P
m:
	if D == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	t = Fn12742(m, 1144)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		S = 0
		goto d
	}
	E = 0
	base.MemoryFill(m, t, E, int32(112))
	ac = 43
	m.StepsLeft = b - 1
	ad = Fn12720(m, e, ac)
	a = m.M
	b = m.StepsLeft
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a8 == ac {
		goto R
	}
	ae = E
S:
	if ae == 0 {
		goto T
	}
	af = E
U:
	ag = 101
	m.StepsLeft = b - 1
	ah = Fn12720(m, e, ag)
	a = m.M
	b = m.StepsLeft
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a9 == ag {
		goto V
	}
	ai = 0
W:
	c = t
	aj = base.B2i32(ai == 0)
	g = af
	goto n
Q:
	*(*int32)(unsafe.Add(a, _consts[32])) = 28
	S = 0
	goto d
R:
	ae = ad
	goto S
T:
	if s == 114 {
		goto X
	}
	F = 4
Y:
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	af = F
	goto U
X:
	F = 8
	goto Y
V:
	ai = ah
	goto W
o:
	if aj != 0 {
		n = s
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	u = f + 16
	goto p
q:
	m.StepsLeft = b - 1
	bc = Fn12467(m, d, 2, u)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		x = e
		y = u
		z = g
		A = 0
		goto a
	}
	al = bc
	goto r
s:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = bf
	goto t
v:
	o = e
	goto w
x:
	an = bg
	goto y
z:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(k == 1) != 0 {
		goto Z
	}
	p = o
aa:
	bl = m.G1
	if bl != 0 {
		goto ab
	}
	v = p & 1
ac:
	bm = m.G1
	if bm == 0 {
		goto ad
	}
	G = p
ae:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 2) != 0 {
		goto af
	}
	aq = G
ag:
	ar = aq
ah:
	bq = m.G1
	if bq == 0 {
		goto ai
	}
	at = g
aj:
	H = ar
	au = v
	I = at
	goto A
Z:
	m.StepsLeft = b - 1
	bj = Fn12467(m, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bk = m.G1
	if bk == ao {
		x = o
		y = n
		z = g
		A = ao
		goto a
	}
	p = bj
	goto aa
ab:
	v = n
	goto ac
ad:
	if v != 0 {
		ar = p
		goto ah
	}
	ap = p | 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	G = ap
	goto ae
af:
	m.StepsLeft = b - 1
	bo = Fn12467(m, d, 4, f)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		x = G
		y = v
		z = g
		A = 2
		goto a
	}
	aq = bo
	goto ag
ai:
	as = g | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	at = as
	goto aj
B:
	av = H
	goto C
D:
	aw = br
	goto E
F:
	J = 0
	bu = m.G1
	if bu == 2 {
		goto ak
	}
	w = d
	ax = J
	ay = J
al:
	bC = m.G1
	if bC == 2 {
		goto am
	}
	az = J
an:
	bJ = m.G1
	if bJ == 0 {
		goto ao
	}
	N = ax
	q = ay
ap:
	bL = m.G1
	aA = 0
	if base.B2i32(bL == aA)|base.B2i32(az == aA) != 0 {
		goto aq
	}
	O = w
ar:
	bO = m.G1
	if bO == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b0 = m.G1
	if b0 == 1 {
		x = H
		y = au
		z = I
		A = 3
		goto a
	}
	aE = aD
	goto G
ak:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	bA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	w = bz
	ax = bB
	ay = bA
	goto al
at:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 12
	aD = 0
	goto f
am:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	az = bI
	goto an
ao:
	bK = m.G0
	L = bK - 32
	m.G0 = L
	N = L + 8
	q = L
	goto ap
aq:
	m.StepsLeft = b - 1
	bM = Fn12504(m, w, N)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto at
	}
	O = bM
	goto ar
as:
	if O != 0 {
		P = O
		goto c
	}
	aB = 59
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bP != 2 {
		P = aB
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if bQ&36 != 0 {
		P = aB
		goto c
	}
	aC = 1
au:
	m.G0 = q + 32
	aD = aC
	goto f
c:
	*(*int32)(unsafe.Add(a, _consts[32])) = P
	aC = 0
	goto au
H:
	if aE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = c
	goto K
L:
	m.G0 = f + 32
	m.StepsLeft = b
	return S
}
