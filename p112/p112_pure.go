package p112

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p102"
	"math"
	"unsafe"
)

func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bN, bO, bP, bQ, bR, j, bS, bT, bU, bV, bW, bX, bY, bZ, c int32
	var L, f, ak, a1, g, z, al, b0, b1, b2, b3, b4, b5, b6, k, b7 int32
	var h, d, b8, b9, N, e, ca, a2, cb, a3, cc, C, i, cd, a4, ce int32
	var a5, cf, cg, am, ch, a6, ci, an, a7, O, ao, P, Q, a8, cj, ck int32
	var a9, ba, bb, ap, aq, bc, cl, cm, bd, ar, be, as, R, cn, S, bf int32
	var at, bg, bh, co, n, T, au, cp, cq, bi, cr, D, cs, U, ct, av int32
	var bj, aw, ax, bk, bl, bm, E, A, F, cu, bn, o, G, p, q, cv int32
	var cw, V, cx, cy, cz, H, cA, bo, ay, cB, az, cC, cD, cE, cF, cG int32
	var aA, cH, cI, cJ, aB, bp, aC, cK, cL, cM, cN, cO, cP, cQ, W, cR int32
	var cS, I, X, aD, cT, bq, br, cU, cV, J, cW, Y, cX, aE, aF, cY int32
	var bs, cZ, c0, r, c1, c2, c3, c4, c5, aG, c6, aH, aI, aJ, c7, c8 int32
	var c9, da, db, dc, aK, dd, de, df, bt, dg, aL, dh, bu, K, Z, aa int32
	var ab, ac, di, dj, ad, dk, dl, ae, dm, dn, do, aM, dp, aN, dq, aO int32
	var dr, ds, dt, du, dv, af, dw, dx, dy, dz, ag, aP, bv, bw, dA, dB int32
	var dC, dD, dE, dF, dG, bx, dH, dI, dJ, aQ, aR, dK, by, dL, dM, bz int32
	var dN, dO, dP, dQ, dR, dS, dT, ah, dU, dV, dW, bA, dX, bB, aS, aT int32
	var ai, aU, aV, aW, dY, bC, bD, bE, aX, bF, bG, dZ, bH, d0, d1, d2 int32
	var d3, d4, bI, d5, d6, aY, bJ, d7, d8, d9, ea, eb, ec, ed, bK, ee int32
	var ef, aj, eg, aZ, a0, eh, bL, ei, ej, ek, el, em, en, eo, ep, bM int32
	var eq, er, es, et, eu, s, t, u, v, w, x, y, ev, ew, ex, ey int32
	var ez, eA, l, eB, eC, eD int32
	_ = cn
	B = 0
	bN = m.G1
	if bN == 2 {
		goto j
	}
	c = l0
	L = l1
	f = l2
	ak = l3
	a1 = B
	g = B
	z = B
	al = B
k:
	b0 = m.G1
	if b0 == 2 {
		goto l
	}
	k = B
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	h = ak
	d = a1
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	N = L
	e = al
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	C = N
	i = z
s:
	cd = m.G1
	if C != 0 {
		goto t
	}
	a4 = 1
u:
	if a4 != 0 {
		goto v
	}
	a6 = h
w:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	n = C
	T = a6
	au = g
y:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	D = T
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	bl = n
	bm = au
C:
	E = bl
	A = D
	F = bm
b:
	cu = m.G1
	if A != 0 {
		goto D
	}
	bn = 1
E:
	if bn == 0 {
		aS = c
		aT = E
		ai = A
		aU = F
		aV = i
		aW = e
		goto e
	}
	o = E
	G = A
	p = F
	q = i
c:
	cv = m.G1
	if cv == 0 {
		goto F
	}
	V = c
G:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
	H = G
I:
	cA = m.G1
	if cA == 0 {
		goto J
	}
	ay = V
K:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	aL = ay
M:
	dh = m.G1
	if dh == 0 {
		goto N
	}
	bu = aL
	K = o
	Z = H
	aa = p
	ab = q
	ac = e
O:
	di = m.G1
	if di == 0 {
		goto P
	}
	ad = bu
Q:
	dk = m.G1
	if dk == 0 {
		goto R
	}
	ae = ad
S:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 4) != 0 {
		goto T
	}
	aM = ae
U:
	dp = m.G1
	if dp == 0 {
		goto V
	}
	aN = aM
W:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
	bB = Z
Y:
	aS = aN
	aT = K
	ai = bB
	aU = aa
	aV = ab
	aW = ac
e:
	dY = m.G1
	if dY == 0 {
		goto Z
	}
	bC = aS
	bD = aT
	bE = ai
	aX = aU
	bF = aV
	bG = aW
aa:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(k == 6) != 0 {
		goto ab
	}
ac:
	eu = m.G1
	if eu == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 32
	bR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = bS
	L = bZ
	f = bT
	ak = bU
	a1 = bV
	g = bW
	z = bX
	al = bY
	goto k
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = y
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = x
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 32
	m.StepsLeft = b
	return 0
l:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	k = b6
	goto m
n:
	h = base.B2i32(l4 == 0)
	d = ak - f
	goto o
p:
	if h != 0 {
		bu = c
		K = L
		Z = h
		aa = g
		ab = z
		ac = al
		goto O
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+22)))
	N = base.B2i32(55 < uint32(d))
	e = b9
	goto q
r:
	if N != 0 {
		o = N
		G = h
		p = g
		q = z
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	cb = base.B2i32(a2 == 0)
	if a2 == 0 {
		o = cb
		G = h
		p = g
		q = z
		goto c
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	cc = base.B2i32(25 < uint32(a3&-33-65))
	if 25 < uint32(a3&-33-65) {
		o = cc
		G = h
		p = g
		q = z
		goto c
	}
	C = base.B2i32(e&1 == 0)
	i = c + 28
	goto s
t:
	a4 = cd
	goto u
v:
	ce = m.G1
	a5 = 0
	if base.B2i32(ce == a5)|base.B2i32(k == a5) != 0 {
		goto ae
	}
	am = h
af:
	ch = m.G1
	if ch == 0 {
		E = C
		A = am
		F = g
		goto b
	}
	a6 = am
	goto w
ae:
	m.StepsLeft = b - 1
	cf = Fn154(m, i, f, d)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		s = c
		t = C
		u = h
		v = g
		w = i
		x = e
		y = 0
		goto a
	}
	am = cf
	goto af
x:
	an = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if an < a7 {
		goto ag
	}
	bg = an
	bh = g
ah:
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	n = bg
	T = co
	au = bh
	goto y
ag:
	O = an
	ao = a7 - 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(uint32(O+ao) >> 1)
	Q = *(*int32)(unsafe.Add(a, uint32(c+32+P<<2)))
	a8 = Q + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if cj&32 != 0 {
		goto aj
	}
	a9 = a8
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ba != d {
		goto al
	}
	if d != 0 {
		goto am
	}
an:
	as = 0
ao:
	if as == 0 {
		E = O
		A = Q
		F = P
		goto b
	}
	R = as
ap:
	cn = base.B2i32(0 < R)
	if 0 < R {
		goto aq
	}
	S = O
ar:
	bf = P - 1
	if 0 < R {
		goto as
	}
	at = bf
at:
	if S <= at {
		O = S
		ao = at
		goto ai
	}
	bg = S
	bh = bf
	goto ah
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = ck
	goto ak
al:
	if uint32(d) < uint32(ba) {
		goto au
	}
	bb = 1
av:
	R = bb
	goto ap
au:
	bb = -1
	goto av
am:
	ap = f
	aq = a9
	bc = d
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bd = cl - cm
	if bd != 0 {
		as = bd
		goto ao
	}
	ar = 1
	be = bc - ar
	if be != 0 {
		ap = ap + ar
		aq = aq + ar
		bc = be
		goto aw
	}
	goto an
aq:
	S = P + 1
	goto ar
as:
	at = ao
	goto at
z:
	m.StepsLeft = b - 1
	cq = Fn9745(m, f, d, T)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cr = m.G1
	if cr == bi {
		s = c
		t = n
		u = T
		v = au
		w = i
		x = e
		y = bi
		goto a
	}
	D = cq
	goto A
B:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	ct = base.B2i32(62 < U)
	if 62 < U {
		E = n
		A = D
		F = ct
		goto b
	}
	av = U - n
	if 1073741824 <= uint32(av) {
		bC = c
		bD = n
		bE = D
		aX = av
		bF = i
		bG = e
		goto aa
	}
	bj = 2
	aw = n<<(uint(bj)%32) + c
	ax = av << (uint(bj) % 32)
	if ax != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(aw)+32)) = D
	bk = U + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bk
	bl = bk
	bm = ax
	goto C
ax:
	base.MemoryCopy(m, aw+36, aw+32, ax)
	goto ay
D:
	bn = cu
	goto E
F:
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	V = cw
	goto G
H:
	m.StepsLeft = b - 1
	cy = Fn9745(m, f, d, V)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		s = V
		t = o
		u = G
		v = p
		w = q
		x = e
		y = 2
		goto a
	}
	H = cy
	goto I
J:
	bo = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		aS = bo
		aT = o
		ai = H
		aU = p
		aV = q
		aW = e
		goto e
	}
	ay = bo
	goto K
L:
	az = 0
	cC = m.G1
	if cC == 2 {
		goto az
	}
	aB = H
	bp = az
	aC = az
aA:
	cK = m.G1
	if cK == 2 {
		goto aB
	}
	W = az
aC:
	cR = m.G1
	if cR == 0 {
		goto aD
	}
	X = aB
	aD = bp
aE:
	cT = m.G1
	bq = 0
	if base.B2i32(cT == bq)|base.B2i32(W == bq) != 0 {
		goto aF
	}
	J = X
aG:
	cW = m.G1
	if cW != 0 {
		goto aH
	}
	Y = base.B2i32(J&1 == 0)
aI:
	cX = m.G1
	if cX == 0 {
		goto aJ
	}
	aF = J
aK:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(W == 1) != 0 {
		goto aL
	}
aM:
	c0 = m.G1
	if c0 == 0 {
		goto aN
	}
	r = aF
aO:
	c1 = m.G1
	if c1 == 0 {
		goto aP
	}
aQ:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(W == 2) != 0 {
		goto aR
	}
aS:
	c5 = m.G1
	if c5 == 0 {
		goto aT
	}
	aG = r
f:
	c6 = m.G1
	if c6 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dg = m.G1
	if dg == 1 {
		s = ay
		t = o
		u = H
		v = p
		w = q
		x = e
		y = 3
		goto a
	}
	aL = bt
	goto M
az:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aA)))
	cI = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aB = cH
	bp = cJ
	aC = cI
	goto aA
d:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aJ
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aH
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aI
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	bt = 0
	goto g
aB:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	W = cQ
	goto aC
aD:
	cS = m.G0
	I = cS - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	X = I + 8 | 1
	aD = I
	goto aE
aF:
	br = 1
	m.StepsLeft = b - 1
	cU = Fn9532(m, 28484744, X, br)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == br {
		aH = X
		aI = aC
		aJ = 0
		goto d
	}
	J = cU
	goto aG
aH:
	Y = aC
	goto aI
aJ:
	if Y != 0 {
		r = J
		goto aO
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J&-2)))
	if aE&255 == 14 {
		aG = aE
		goto f
	}
	aF = aE
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5129(m, 25237308, 0)
	a = m.M
	b = m.StepsLeft
	bs = 1
	cZ = m.G1
	if cZ == bs {
		aH = aF
		aI = Y
		aJ = bs
		goto d
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	if r == 0 {
		goto h
	}
	if r&2 != 0 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c2&31 == 20 {
		aG = r
		goto f
	}
h:
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5129(m, 25237308, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aH = r
		aI = Y
		aJ = 2
		goto d
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.G0 = aD + 16
	bt = aG
	goto g
N:
	m.StepsLeft = b
	return aL
P:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+23)))
	ad = base.B2i32(dj != 1)
	goto Q
R:
	if ad != 0 {
		aN = ad
		goto W
	}
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = dl
	goto S
T:
	m.StepsLeft = b - 1
	dn = Fn9745(m, f, d, ae)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		s = ae
		t = K
		u = Z
		v = aa
		w = ab
		x = ac
		y = 4
		goto a
	}
	aM = dn
	goto U
V:
	m.StepsLeft = b
	return aM
X:
	aO = 0
	dr = m.G1
	if dr == 2 {
		goto aV
	}
	ag = f
	aP = d
	bv = aO
	bw = aO
aW:
	dA = m.G1
	if dA == 2 {
		goto aX
	}
	bx = aO
aY:
	dH = m.G1
	if dH == 0 {
		goto aZ
	}
	aQ = bv
	aR = bw
a0:
	dK = m.G1
	by = 0
	if base.B2i32(dK == by)|base.B2i32(bx == by) != 0 {
		goto a1
	}
	bz = ag
a2:
	dN = m.G1
	if dN == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dX = m.G1
	if dX == 1 {
		s = aN
		t = K
		u = Z
		v = aa
		w = ab
		x = ac
		y = 5
		goto a
	}
	bB = bA
	goto Y
aV:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	dx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = dw
	aP = dx
	bv = dz
	bw = dy
	goto aW
a4:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aQ
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 16
	bA = 0
	goto i
aX:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bx = dG
	goto aY
aZ:
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	dJ = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	aQ = dI
	aR = dJ
	goto a0
a1:
	m.StepsLeft = b - 1
	dL = Fn9554(m, aQ, ag, aP, aR)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto a4
	}
	bz = dL
	goto a2
a3:
	bA = bz
	goto i
Z:
	m.StepsLeft = b
	return ai
ab:
	bH = 0
	d0 = m.G1
	if d0 == 2 {
		goto a5
	}
	aY = 4
	bJ = bH
a6:
	d7 = m.G1
	if d7 == 2 {
		goto a7
	}
	bK = bH
a8:
	ee = m.G1
	if ee == 0 {
		goto a9
	}
	aZ = aY
	a0 = bJ
ba:
	eh = m.G1
	bL = 0
	if base.B2i32(eh == bL)|base.B2i32(bK == bL) != 0 {
		goto bb
	}
bc:
	ej = m.G1
	if ej == 0 {
		goto bd
	}
be:
	et = m.G1
	if et == 1 {
		s = bC
		t = bD
		u = bE
		v = aX
		w = bF
		x = bG
		y = 6
		goto a
	}
	goto ac
a5:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aY = d5
	bJ = d6
	goto a6
bf:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aZ
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = a0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	goto be
a7:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bK = ed
	goto a8
a9:
	ef = m.G0
	aj = ef - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aX
	eg = *(*int32)(unsafe.Add(a, _consts[2]))
	aZ = eg
	a0 = aj
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5099(m, aZ, 25350671, a0)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bf
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var D, ag, ah, ai, aj, ak, l, al, am, an, ao, b, t, f, u, ap int32
	var aq, ar, as, at, au, av, v, aw, ax, ay, n, az, E, aA, F, aB int32
	var aC, aD, aE, aF, G, g, o, H, I, aG, J, aH, aI, aJ, K, w int32
	var aK, aL, aM, aN, L, c, N, aO, d, O, aP, P, Q, R, aQ, S int32
	var aR, x, aS, y, aT, aU, p, aV, q, aW, aX, aY, h, aZ, i, a0 int32
	var a1, a2, a3, j, a4, T, U, V, a5, a6, a7, a8, a9, ba, r, bb int32
	var bc, bd int32
	var z, W, A, X, Y, Z, B, aa, C, ab, ac, k, s, ad, ae, af int64
	D = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	b = l0
	t = l1
	f = l2
	u = D
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	v = D
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	n = t
h:
	az = m.G1
	if n != 0 {
		goto i
	}
	E = 1
j:
	if E != 0 {
		goto k
	}
l:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = f >> 1
	o = G
	H = base.B2i32(19 < uint32(aF-G))
n:
	if H != 0 {
		goto o
	}
	I = 1
p:
	if I != 0 {
		goto q
	}
	w = o
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
t:
	m.StepsLeft = e
	return
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = al
	t = am
	f = an
	u = ao
	goto d
b:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = V
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = u
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	m.StepsLeft = e
	return
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	v = av
	goto f
g:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+41)))
	n = base.B2i32(ay != 1)
	goto h
i:
	E = az
	goto j
k:
	aA = m.G1
	F = 0
	if base.B2i32(aA == F)|base.B2i32(v == F) != 0 {
		goto u
	}
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	goto l
u:
	m.StepsLeft = e - 1
	Fn250(m, b, f)
	a = m.M
	e = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		T = n
		U = f
		V = 0
		goto b
	}
	goto v
w:
	m.StepsLeft = e
	return
m:
	g = n
	o = f
	H = u
	goto n
o:
	I = aD
	goto p
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(v == 1) != 0 {
		goto x
	}
y:
	aI = m.G1
	if aI != 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = aJ
A:
	w = K
	goto r
x:
	m.StepsLeft = e - 1
	Fn237(m, b, 20)
	a = m.M
	e = m.StepsLeft
	J = 1
	aH = m.G1
	if aH == J {
		T = g
		U = o
		V = J
		goto b
	}
	goto y
z:
	K = o
	goto A
s:
	if g < 0 {
		goto B
	}
	c = g
	N = w
C:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = aO + N
	if uint32(c) <= 99 {
		goto D
	}
	z = base.I64_extend_i32_u(c)
	if uint32(c) <= 999999 {
		goto E
	}
	if uint32(c) <= 99999999 {
		goto F
	}
	ac = z * 1441151881
	k = 57
	h = 1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ac)>>(uint(k)%64)))<<(uint(h)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aZ)
	i = d - base.B2i32(uint32(c) < 1000000000)
	s = 100
	ad = ac & 144115188075855871 * s
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(k)%64)))<<(uint(h)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(a0)
	ae = ad & 144115188075855868 * s
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(k)%64)))<<(uint(h)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(a1)
	af = ae & 144115188075855856 * s
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(k)%64)))<<(uint(h)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(a2)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af&144115188075855808*s)>>(uint(k)%64)))<<(uint(h)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(a3)
	j = i + 10
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j - a4
	goto t
B:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = 45
	*(*uint8)(unsafe.Add(a, uint32(aL+w))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	c = 0 - g
	N = L
	goto C
D:
	O = 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c<<(uint(O)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aP)
	if uint32(c) < 10 {
		goto G
	}
	P = 2
H:
	j = d + P
	goto a
G:
	P = O
	goto H
E:
	if !(uint32(c) <= 9999) {
		W = z * 429497
		A = 32
		x = 1
		aS = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>(uint(A)%64)))<<(uint(x)%32))+uint32(_consts[3]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aS)
		y = d - base.B2i32(uint32(c) < 100000)
		X = 100
		Y = W & 4294967295 * X
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y)>>(uint(A)%64)))<<(uint(x)%32))+uint32(_consts[4]))))
		*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(aT)
		aU = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Y&4294967292*X)>>(uint(A)%64)))<<(uint(x)%32))+uint32(_consts[4]))))
		*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(aU)
		j = y + 6
		goto a
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(c), float64(167773.16)))
	R = 23
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&510)+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aQ)
	S = d - base.B2i32(uint32(c) < 1000)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(Q&16777215*100)>>(uint(R)%32))&254)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(aR)
	j = S + 4
	goto a
F:
	Z = z * 281474977
	p = 1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(Z)>>48))<<(uint(p)%32))+uint32(_consts[3]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aV)
	q = d - base.B2i32(uint32(c) < 10000000)
	B = 100
	aa = int64(uint64(Z)>>16) & 4294967295 * B
	C = 32
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aa)>>(uint(C)%64)))<<(uint(p)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aW)
	ab = aa & 4294967292 * B
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ab)>>(uint(C)%64)))<<(uint(p)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aX)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ab&4294967280*B)>>(uint(C)%64)))<<(uint(p)%32))+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(aY)
	j = q + 8
	goto a
}
func Fn776(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bJ, bK, bL, bM, bN, g, bO, bP, bQ, bR, bS, bT, c, h, d int32
	var a2, a3, r, bU, bV, bW, bX, bY, bZ, b0, n, b1, b2, a4, aw, a5 int32
	var b3, b4, b5, T, U, b6, a6, a7, b7, b8, b9, ca, cb, ax, cc, cd int32
	var ce, V, W, a8, cf, cg, ch, ci, cj, ck, cl, a9, cm, cn, ba, F int32
	var co, bb, cp, cq, ay, cr, cs, ct, cu, bc, cv, cw, bd, az, cx, cy int32
	var cz, cA, cB, cC, aA, cD, cE, cF, be, cG, X, cH, Y, cI, cJ, bf int32
	var aB, bg, cK, cL, cM, Z, aa, cN, aC, cO, cP, cQ, cR, cS, G, cT int32
	var cU, cV, cW, cX, e, H, i, bh, s, cY, cZ, c0, c1, c2, c3, c4 int32
	var I, c5, J, c6, c7, aD, aE, c8, bi, c9, da, t, db, bj, dc, j int32
	var K, dd, de, df, bk, dg, dh, bl, di, aF, dj, dk, ab, dl, dm, dn int32
	var bm, bn, do, L, ac, ad, dp, dq, dr, ae, af, ag, ah, ds, dt, du int32
	var dv, dw, dx, N, dy, dz, dA, ai, bo, dB, aG, dC, aj, aH, dD, aI int32
	var dE, dF, dG, dH, dI, aJ, dJ, dK, dL, ak, bp, bq, dM, dN, dO, dP int32
	var dQ, dR, dS, al, dT, dU, aK, k, am, dV, br, dW, dX, u, dY, dZ int32
	var an, d0, d1, ao, ap, d2, bs, d3, d4, O, v, d5, d6, aq, d7, d8 int32
	var d9, aL, aM, ea, aN, aO, aP, aQ, eb, ec, ed, ee, ef, eg, aR, eh int32
	var ei, ej, bt, ek, bu, aS, P, el, em, en, aT, eo, ar, ep, w, eq int32
	var er, es, bv, et, bw, eu, bx, ev, o, p, aU, aV, ew, ex, ey, by int32
	var aW, Q, ez, bz, bA, aX, as, eA, eB, bB, aY, eC, eD, aZ, at, eE int32
	var eF, eG, bC, eH, eI, bD, bE, eJ, bF, bG, eK, x, y, z, A, B int32
	var C, eL, eM, eN, eO, eP, eQ, l, eR, eS, eT int32
	var eU, eV, f, q, eW, a0, au, av, bH, R, bI, a1, D, E int64
	_ = de
	S = 0
	bJ = m.G1
	if bJ == 2 {
		goto m
	}
	c = l0
	f = l1
	h = l2
	d = l3
	a2 = S
	a3 = S
	q = 0
	r = S
n:
	bU = m.G1
	if bU == 2 {
		goto o
	}
	n = S
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	T = a2
	U = a3
r:
	b6 = m.G1
	a6 = 0
	if base.B2i32(b6 == a6)|base.B2i32(n == a6) != 0 {
		goto s
	}
	X = T
t:
	cH = m.G1
	if cH != 0 {
		goto u
	}
	Y = base.B2i32(X != 2)
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	Z = X
	aa = Y
x:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	aG = Z
z:
	dC = m.G1
	if dC == 0 {
		aS = aG
		P = 3
		goto A
	}
	aj = aG
	aH = aa
B:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
	bu = aH
D:
	aS = aj
	P = bu
A:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(n == 3) != 0 {
		goto E
	}
	aT = aS
F:
	eo = m.G1
	if eo != 0 {
		goto G
	}
	ar = base.B2i32(d == 0)
H:
	ep = m.G1
	if ep == 0 {
		goto I
	}
	aU = h
	aV = aT
J:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(n == 4) != 0 {
		goto K
	}
L:
	ey = m.G1
	if ey == 0 {
		goto M
	}
	aW = aU
	Q = d
N:
	ez = m.G1
	if ez == 0 {
		goto O
	}
	a0 = f
	bA = aW
	aX = Q
	as = aV
P:
	eA = m.G1
	if eA == 0 {
		goto Q
	}
	bI = a0
	aZ = bA
	at = aX
	a1 = q
R:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(n == 5) != 0 {
		goto S
	}
	bC = aZ
T:
	eH = m.G1
	if eH == 0 {
		goto U
	}
	bE = at
V:
	eJ = m.G1
	if eJ == 0 {
		goto W
	}
h:
	eK = m.G1
	if eK == 0 {
		goto X
	}
a:
	m.StepsLeft = b
	return
m:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 40
	bN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eU = *(*int64)(unsafe.Add(a, uint32(g)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+36))
	eV = *(*int64)(unsafe.Add(a, uint32(g)+4))
	c = bO
	f = eV
	h = bP
	d = bQ
	a2 = bR
	a3 = bS
	q = eU
	r = bT
	goto n
c:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = C
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = B
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 40
	m.StepsLeft = b
	return
o:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	n = b0
	goto p
q:
	b2 = m.G0
	a4 = 16
	aw = b2 - a4
	m.G0 = aw
	m.StepsLeft = b - 1
	a5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a5
	b3 = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	m.G0 = aw + a4
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	T = b4
	U = b5
	goto r
s:
	a7 = 0
	b7 = m.G1
	if b7 == 2 {
		goto Y
	}
	V = T
	W = U
	a8 = a7
Z:
	cf = m.G1
	if cf == 2 {
		goto aa
	}
	a9 = a7
ab:
	cm = m.G1
	if cm == 0 {
		goto ac
	}
	F = a8
ad:
	co = m.G1
	bb = 0
	if base.B2i32(co == bb)|base.B2i32(a9 == bb) != 0 {
		goto ae
	}
	ay = V
af:
	cr = m.G1
	if cr == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cG = m.G1
	if cG == 1 {
		D = f
		x = h
		y = d
		z = T
		A = U
		E = q
		B = r
		C = 0
		goto c
	}
	X = be
	goto t
Y:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ax)))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	V = cc
	W = cd
	a8 = ce
	goto Z
ah:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = V
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = F
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	be = 0
	goto i
aa:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	a9 = cl
	goto ab
ac:
	cn = m.G0
	ba = cn - 16
	m.G0 = ba
	F = ba
	goto ad
ae:
	m.StepsLeft = b - 1
	cp = Fn5144(m, V, 27882368)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ah
	}
	ay = cp
	goto af
ag:
	if W == 3249 {
		goto ai
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ay+24)))
	bc = *(*int32)(unsafe.Add(a, uint32(cu+48)))
	if bc == 0 {
		az = 2
		goto j
	}
	m.StepsLeft = b - 1
	cv = Fn10069(m, bc, W, F+12)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cv != 0 {
		goto aj
	}
	bd = 2
ak:
	az = bd
j:
	m.G0 = F + 16
	be = az
	goto i
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(ay+24)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+52)))
	az = ct
	goto j
aj:
	bd = cw
	goto ak
u:
	Y = U
	goto v
w:
	if Y != 0 {
		aj = X
		aH = Y
		goto B
	}
	cJ = m.G0
	bf = 16
	aB = cJ - bf
	m.G0 = aB
	m.StepsLeft = b - 1
	bg = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bg
	cK = *(*int32)(unsafe.Add(a, uint32(bg+28)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+8)))
	m.G0 = aB + bf
	cM = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = cL
	aa = cM
	goto x
y:
	aC = 0
	cO = m.G1
	if cO == 2 {
		goto al
	}
	e = Z
	H = aa
	i = 7
	bh = aC
	s = aC
am:
	cY = m.G1
	if cY == 2 {
		goto an
	}
	I = aC
ao:
	c5 = m.G1
	if c5 != 0 {
		goto ap
	}
	J = base.B2i32(e == 0)
aq:
	c6 = m.G1
	if c6 == 0 {
		goto ar
	}
	aE = J
as:
	c8 = m.G1
	bi = 0
	if base.B2i32(c8 == bi)|base.B2i32(I == bi) != 0 {
		goto at
	}
	t = aE
au:
	db = m.G1
	if db == 0 {
		goto av
	}
	j = e
	K = s
aw:
	dd = m.G1
	if dd|K == 0 {
		goto ax
	}
	df = m.G1
	if j != 0 {
		goto ay
	}
	bk = 1
az:
	if bk != 0 {
		goto aA
	}
	ab = j
aB:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(I == 2) != 0 {
		goto aC
	}
	bm = ab
aD:
	bn = bm
aE:
	do = m.G1
	if do == 0 {
		goto aF
	}
	L = bn
	ac = t
	ad = K
f:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(I == 3) != 0 {
		goto aG
	}
aH:
	dr = m.G1
	if dr == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bo = 1
	dB = m.G1
	if dB == bo {
		D = f
		x = h
		y = d
		z = Z
		A = aa
		E = q
		B = r
		C = bo
		goto c
	}
	aG = ai
	goto z
al:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 20
	cS = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(G)))
	cU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e = cT
	H = cX
	i = cU
	bh = cV
	s = cW
	goto am
e:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = ah
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ag
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 20
	ai = 0
	goto d
an:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	I = c4
	goto ao
ap:
	J = bh
	goto aq
ar:
	if J != 0 {
		L = e
		ac = J
		ad = s
		goto f
	}
	if e&3 != 0 {
		L = e
		ac = J
		ad = s
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aD = c7 & 8
	if aD != 0 {
		L = e
		ac = aD
		ad = s
		goto f
	}
	aE = aD
	goto as
at:
	m.StepsLeft = b - 1
	c9 = Fn5144(m, e, 27882368)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		ae = e
		af = aE
		ag = s
		ah = 0
		goto e
	}
	t = c9
	goto au
av:
	bj = *(*int32)(unsafe.Add(a, uint32(t+24)))
	if H != 3249 {
		dc = *(*int32)(unsafe.Add(a, uint32(bj+48)))
		j = dc
		K = base.B2i32(i != 2)
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bj+52))) = i
	ai = i
	goto d
ax:
	if j == 0 {
		bn = j
		goto aE
	}
	m.StepsLeft = b - 1
	de = Fn10072(m, j, H)
	a = m.M
	b = m.StepsLeft
	ai = i
	goto d
ay:
	bk = df
	goto az
aA:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(I == 1) != 0 {
		goto aJ
	}
	aF = j
aK:
	dj = m.G1
	if dj == 0 {
		goto aL
	}
aM:
	ab = aF
	goto aB
aJ:
	m.StepsLeft = b - 1
	dh = Fn10064(m, 0)
	a = m.M
	b = m.StepsLeft
	bl = 1
	di = m.G1
	if di == bl {
		ae = j
		af = t
		ag = K
		ah = bl
		goto e
	}
	aF = dh
	goto aK
aL:
	dk = *(*int32)(unsafe.Add(a, uint32(t+24)))
	*(*int32)(unsafe.Add(a, uint32(dk+48))) = aF
	goto aM
aC:
	m.StepsLeft = b - 1
	dm = Fn10070(m, ab, H, i)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		ae = ab
		af = t
		ag = K
		ah = 2
		goto e
	}
	bm = dm
	goto aD
aF:
	ai = i
	goto d
aG:
	m.StepsLeft = b - 1
	Fn5242(m, L, 25196699, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		ae = L
		af = ac
		ag = ad
		ah = 3
		goto e
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aI = 0
	dE = m.G1
	if dE == 2 {
		goto aN
	}
	ak = aj
	bp = aI
	bq = aI
aO:
	dM = m.G1
	if dM == 2 {
		goto aP
	}
	al = aI
aQ:
	dT = m.G1
	if dT == 0 {
		goto aR
	}
	k = bp
	am = bq
aS:
	dV = m.G1
	br = 0
	if base.B2i32(dV == br)|base.B2i32(al == br) != 0 {
		goto aT
	}
	u = ak
aU:
	dY = m.G1
	if dY == 0 {
		goto aV
	}
	an = am
aW:
	d0 = m.G1
	if d0 == 0 {
		goto aX
	}
	ao = u
	ap = k
aY:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(al == 1) != 0 {
		goto aZ
	}
a0:
	d4 = m.G1
	if d4 == 0 {
		goto a1
	}
	O = ao
	v = ap
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
	aq = O
a4:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(al == 2) != 0 {
		goto a5
	}
a6:
	d9 = m.G1
	if d9 == 0 {
		goto a7
	}
	aL = aq
	aM = v
k:
	ea = m.G1
	if ea == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ek = m.G1
	if ek == 1 {
		D = f
		x = h
		y = d
		z = aj
		A = aH
		E = q
		B = r
		C = 2
		goto c
	}
	bu = bt
	goto D
aN:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ak = dJ
	bp = dL
	bq = dK
	goto aO
g:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aQ
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aP
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	bt = 0
	goto l
aP:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	al = dS
	goto aQ
aR:
	dU = m.G0
	aK = dU - 32
	m.G0 = aK
	k = aK
	am = aK + 28
	goto aS
aT:
	m.StepsLeft = b - 1
	dW = Fn7510(m, ak, am)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		aN = ak
		aO = k
		aP = am
		aQ = 0
		goto g
	}
	u = dW
	goto aU
aV:
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	an = base.B2i32(dZ == 0)
	goto aW
aX:
	if an != 0 {
		O = u
		v = k
		goto a2
	}
	if 4294934527 < uint32(u) {
		aL = u
		aM = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	d1 = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = d1
	ap = k + 16
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5099(m, ao, 25368259, ap)
	a = m.M
	b = m.StepsLeft
	bs = 1
	d3 = m.G1
	if d3 == bs {
		aN = ao
		aO = ap
		aP = an
		aQ = bs
		goto g
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if uint32(O) < 65536 {
		aL = O
		aM = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	d6 = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = d6
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5099(m, aq, 25368312, v)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		aN = aq
		aO = v
		aP = an
		aQ = 2
		goto g
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.G0 = aM + 32
	bt = aL & 65535
	goto l
E:
	m.StepsLeft = b - 1
	em = Fn777(m, c, f)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		D = f
		x = h
		y = d
		z = aS
		A = P
		E = q
		B = r
		C = 3
		goto c
	}
	aT = em
	goto F
G:
	ar = r
	goto H
I:
	if ar != 0 {
		goto a
	}
	if aT != 0 {
		goto a
	}
	w = P - 1
	switch w {
	case 0:
		goto a9
	default:
		goto a
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 5:
		goto bd
	case 6:
		goto be
	}
b:
	aU = o
	aV = p
	goto J
bc:
	if uint32(d) < 100000000 {
		goto a
	}
	bx = int32(*(*int16)(unsafe.Add(a, uint32(c)+24)))
	ev = base.B2i32(bx <= 0)
	if bx <= 0 {
		goto a
	}
	o = ev
	p = w
	goto b
be:
	bw = base.B2i32(599999999 < uint32(d))
	if 599999999 < uint32(d) {
		o = h
		p = bw
		goto b
	}
	if h&1 == 0 {
		goto a
	}
	eu = base.B2i32(500000000 <= uint32(d))
	if 500000000 <= uint32(d) {
		o = eu
		p = bw
		goto b
	}
	goto a
bd:
	if uint32(d) < 100000000 {
		goto a
	}
	bv = int32(*(*int16)(unsafe.Add(a, uint32(c)+24)))
	et = base.B2i32(bv < 0)
	if bv < 0 {
		o = et
		p = w
		goto b
	}
	goto a
bb:
	es = base.B2i32(600000000 <= uint32(d))
	if 600000000 <= uint32(d) {
		o = es
		p = w
		goto b
	}
	goto a
ba:
	er = base.B2i32(500000000 <= uint32(d))
	if 500000000 <= uint32(d) {
		o = er
		p = w
		goto b
	}
	goto a
a9:
	eq = base.B2i32(100000000 <= uint32(d))
	if 100000000 <= uint32(d) {
		o = eq
		p = w
		goto b
	}
	goto a
K:
	m.StepsLeft = b - 1
	Fn774(m, c, f)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		D = f
		x = aU
		y = d
		z = aV
		A = P
		E = q
		B = ar
		C = 4
		goto c
	}
	goto L
M:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	aW = base.B2i32(3 < uint32(by))
	Q = by
	goto N
O:
	if base.B2i32(aW == 0)&base.B2i32(Q != 2) != 0 {
		goto h
	}
	bz = Q - 65533
	switch bz {
	case 0, 2:
		goto h
	default:
	}
	eW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a0 = eW
	bA = bz
	aX = base.I32_extend16_s(Q)
	as = c + 28
	goto P
Q:
	au = a0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 0 {
		bE = aX
		goto V
	}
	av = au - 1
	eB = *(*int32)(unsafe.Add(a, uint32(as+base.I32_wrap_i64(av)<<2)))
	if eB == 0 {
		au = av
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au
	bB = c + 24
	bH = 1
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = bH - 1
	aY = bB + 4
	eC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eC == 0 {
		bB = aY
		bH = R
		goto bg
	}
	eD = base.B2i32(R == 0)
	if R == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = av + R + 1
	bI = av
	aZ = eD
	at = aY
	a1 = R
	goto R
S:
	m.StepsLeft = b - 1
	eF = Fn666(m, c, a1)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		D = bI
		x = aZ
		y = at
		z = as
		A = P
		E = a1
		B = ar
		C = 5
		goto c
	}
	bC = eF
	goto T
U:
	if bC == 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = eI << 2
	if bD == 0 {
		goto a
	}
	base.MemoryCopy(m, as, at, bD)
	m.StepsLeft = b
	return
W:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bF
	if bE <= bF {
		goto bh
	}
	bG = 1
bi:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bG)
	m.StepsLeft = b
	return
bh:
	bG = -1
	goto bi
X:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto a
}
func Fn1330(m *base.Module, l0 int32, l1 int32) {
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
	J = 25180137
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
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = b5
	goto Y
Z:
	m.StepsLeft = d - 1
	b7 = Fn9554(m, ap, J, an, ao)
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
	cm = *(*int32)(unsafe.Add(a, _consts[7]))
	L = cm
	y = cl
	z = p + 16
	goto u
v:
	ar = 1
	m.StepsLeft = d - 1
	co = Fn10915(m, y, L, ar, z)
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
	Q = 25180101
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
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = cS
	goto aj
ak:
	m.StepsLeft = d - 1
	cU = Fn9554(m, ay, Q, aw, ax)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = c8
	aB = c9
	goto E
F:
	a9 = 1
	m.StepsLeft = d - 1
	db = Fn10915(m, aA, aB, a9, p)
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
func Fn1538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, bC, bD, bE, bF, bG, x, bH, bI, bJ, bK, bL, s, t, c, aR int32
	var aS, bM, bN, bO, bP, bQ, bR, bS, i, bT, I, J, bU, bV, am, an int32
	var aT, aU, y, K, g, ao, bW, bX, aV, bY, bZ, aW, f, b0, L, N int32
	var b1, aX, z, b2, b3, aY, aZ, ap, aq, b4, b5, a0, b6, a1, e, d int32
	var b7, b8, O, P, a2, a3, b9, ca, cb, Q, cc, cd, ce, cf, cg, R int32
	var ch, ci, cj, ck, q, u, A, a4, cl, cm, cn, co, cp, cq, cr, ar int32
	var cs, v, ct, cu, a5, a6, a7, S, T, cv, as, a8, cw, a9, cx, cy int32
	var cz, ba, cA, bb, U, V, cB, cC, at, cD, bc, cE, cF, bd, be, bf int32
	var bg, cG, cH, cI, cJ, cK, cL, W, cM, cN, cO, bh, cP, h, cQ, cR int32
	var cS, cT, cU, X, cV, cW, cX, cY, cZ, c0, c1, bi, c2, c3, Y, au int32
	var c4, c5, c6, c7, c8, c9, da, av, db, bj, dc, dd, aw, de, bk, df int32
	var dg, bl, bm, dh, di, dj, dk, dl, dm, bn, dn, do, dp, dq, dr, ds int32
	var dt, bo, r, B, du, ax, C, Z, aa, ab, ac, dv, bp, dw, dx, dy int32
	var dz, dA, ay, dB, dC, dD, ad, az, aA, dE, dF, dG, dH, dI, dJ, dK int32
	var aB, dL, bq, dM, dN, aC, dO, br, dP, dQ, bs, bt, dR, dS, dT, dU int32
	var dV, dW, aD, dX, dY, dZ, d0, d1, D, E, w, F, G, d2, d3, d4 int32
	var bu, aE, aF, aG, aH, d5, d6, ae, d7, d8, d9, aI, af, ag, ah, ai int32
	var ea, eb, aj, ec, ed, ee, aJ, aK, aL, aM, aN, ef, bv, eg, eh, ei int32
	var ej, ek, bw, el, em, ak, aO, en, eo, ep, eq, er, es, et, aP, eu int32
	var bx, ev, ew, aQ, ex, by, ey, ez, bz, bA, eA, eB, eC, eD, eE, eF int32
	var bB, eG, eH, eI, eJ, eK, j, k, l, n, o, p, eL, eM, eN, eO int32
	var eP, eQ, H, eR, eS, eT int32
	al = 0
	bC = m.G1
	if bC == 2 {
		goto n
	}
	s = l0
	t = l1
	c = l2
	aR = al
	aS = al
o:
	bM = m.G1
	if bM == 2 {
		goto p
	}
	i = al
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
	I = aR
	J = aS
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	y = s
	K = t
	g = I
	ao = J
u:
	bW = m.G1
	if bW|K == 0 {
		f = y >> 1
		goto v
	}
	bX = m.G1
	aV = 0
	if base.B2i32(bX == aV)|base.B2i32(i == aV) != 0 {
		goto w
	}
	aW = ao
x:
	f = aW
v:
	b0 = m.G1
	if b0 == 0 {
		goto y
	}
	L = y
	N = K
z:
	b1 = m.G1
	if b1 == 0 {
		goto A
	}
	ap = L
	aq = N
B:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
	a1 = ap
D:
	e = a1
	d = aq
b:
	b7 = m.G1
	b8 = m.G1
	if b8 != 0 {
		goto E
	}
	if c == 0 {
		D = e
		E = d
		w = c
		F = g
		G = f
		goto c
	}
	if c&3 != 0 {
		D = e
		E = d
		w = c
		F = g
		G = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&2048 != 0 {
		D = e
		E = d
		w = c
		F = O
		G = f
		goto c
	}
	P = O
	a2 = base.B2i32(O&16415 != 16389)
F:
	if a2 != 0 {
		goto G
	}
	a3 = 1
H:
	if a3 != 0 {
		goto I
	}
J:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	h = P
L:
	cQ = m.G1
	if cQ == 0 {
		goto M
	}
N:
	cU = m.G1
	if cU == 0 {
		goto O
	}
P:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
R:
	dr = m.G1
	if dr == 0 {
		goto S
	}
T:
	ds = m.G1
	if ds == 0 {
		goto U
	}
	bo = e
V:
	r = bo
	B = c
d:
	du = m.G1
	if du == 0 {
		goto W
	}
	C = r
	Z = d
	aa = B
	ab = h
	ac = f
f:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
Y:
	d1 = m.G1
	if d1 == 0 {
		goto Z
	}
	D = C
	E = Z
	w = aa
	F = ab
	G = ac
c:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
ab:
	d4 = m.G1
	if d4 == 0 {
		goto ac
	}
	bu = D
	aE = E
	aF = w
	aG = F
	aH = G
ad:
	d5 = m.G1
	if d5 == 0 {
		goto ae
	}
	ae = bu
af:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 7) != 0 {
		goto ag
	}
ah:
	d9 = m.G1
	if d9 == 0 {
		goto ai
	}
	aI = ae
	af = aE
	ag = aF
	ah = aG
	ai = aH
g:
	ea = m.G1
	if ea == 0 {
		goto aj
	}
	aj = aI
ak:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 8) != 0 {
		goto al
	}
am:
	ee = m.G1
	if ee == 0 {
		goto an
	}
	aJ = aj
	aK = af
	aL = ag
	aM = ah
	aN = ai
h:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 9) != 0 {
		goto ao
	}
ap:
	eK = m.G1
	if eK == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	s = bH
	t = bL
	c = bI
	aR = bJ
	aS = bK
	goto o
a:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = p
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 20
	m.StepsLeft = b
	return 0
p:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	i = bS
	goto q
r:
	I = base.B2i32(s <= 0)
	J = 1
	goto s
t:
	if I != 0 {
		C = s
		Z = t
		aa = c
		ab = I
		ac = J
		goto f
	}
	if s != 1 {
		goto ar
	}
	am = 2
	an = J
as:
	aT = base.B2i32(an == 0)
	if an == 0 {
		C = s
		Z = t
		aa = c
		ab = am
		ac = aT
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	y = aU
	K = base.B2i32(aU&1 == 0)
	g = am
	ao = aT
	goto u
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	am = bV
	an = base.B2i32(s == 2)
	goto as
w:
	m.StepsLeft = b - 1
	bY = Fn7484(m, y)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		j = y
		k = K
		l = c
		n = g
		o = ao
		p = 0
		goto a
	}
	aW = bY
	goto x
y:
	L = 0
	N = base.B2i32(g == 2)
	goto z
A:
	if N != 0 {
		e = L
		d = N
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	z = base.B2i32(g == aX)
	if g == aX {
		e = L
		d = z
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[9]))
	if b2 == g {
		goto at
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[10]))
	if b3 == g {
		goto au
	}
	aY = 0
	aZ = base.B2i32(g&1 == aY)
	if aZ == aY {
		goto av
	}
	ap = aZ
	aq = z
	goto B
at:
	e = 1
	d = z
	goto b
au:
	e = 2
	d = z
	goto b
av:
	e = g >> 1
	d = z
	goto b
C:
	m.StepsLeft = b - 1
	b5 = Fn7484(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	b6 = m.G1
	if b6 == a0 {
		j = ap
		k = aq
		l = c
		n = g
		o = f
		p = a0
		goto a
	}
	a1 = b5
	goto D
E:
	P = g
	a2 = d
	goto F
G:
	a3 = b7
	goto H
I:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto aw
	}
ax:
	goto J
aw:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = e
		k = d
		l = c
		n = P
		o = f
		p = 2
		goto a
	}
	goto ax
K:
	Q = 0
	cc = m.G1
	if cc == 2 {
		goto ay
	}
	q = c
	u = 25746492
	A = Q
	a4 = Q
az:
	cl = m.G1
	if cl == 2 {
		goto aA
	}
	ar = Q
aB:
	cs = m.G1
	if cs != 0 {
		goto aC
	}
	v = base.B2i32(q == 0)
aD:
	ct = m.G1
	if ct == 0 {
		goto aE
	}
	a7 = Q
	S = A
	T = v
aF:
	cv = m.G1
	if cv == 0 {
		goto aG
	}
aH:
	cw = m.G1
	a9 = 0
	if base.B2i32(cw == a9)|base.B2i32(ar == a9) != 0 {
		goto aI
	}
aJ:
	cy = m.G1
	if cy == 0 {
		goto aK
	}
aL:
	cz = m.G1
	if cz == 0 {
		goto aM
	}
	U = S
	V = T
e:
	cB = m.G1
	if cB == 0 {
		goto aN
	}
	at = u
aO:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(ar == 1) != 0 {
		goto aP
	}
aQ:
	cF = m.G1
	if cF == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cP = m.G1
	if cP == 1 {
		j = e
		k = d
		l = c
		n = P
		o = f
		p = 3
		goto a
	}
	h = bh
	goto L
ay:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	ci = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(R)+12))
	q = ch
	u = ci
	A = ck
	a4 = cj
	goto az
j:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bg
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = be
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	bh = 0
	goto i
aA:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ar = cr
	goto aB
aC:
	v = a4
	goto aD
aE:
	if v != 0 {
		U = A
		V = v
		goto e
	}
	if q&3 != 0 {
		U = A
		V = v
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if cu&31 != 12 {
		U = A
		V = v
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	a6 = a5 & -2
	a7 = a6
	S = a5
	T = a6
	goto aF
aG:
	as = a7
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == as {
		goto aL
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(as+52)))
	if a8 != 0 {
		as = a8
		goto aS
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5139(m, T, u)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		bd = u
		be = S
		bf = T
		bg = 0
		goto j
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ba = q + 20
	if S&1 != 0 {
		goto aT
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cA
aU:
	bh = bb
	goto i
aT:
	bb = ba
	goto aU
aN:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	at = cC
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5140(m, q, at)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cE = m.G1
	if cE == bc {
		bd = at
		be = U
		bf = V
		bg = bc
		goto j
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if h == 0 {
		bu = e
		aE = d
		aF = c
		aG = h
		aH = f
		goto ad
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cR&3 == 0 {
		aI = e
		af = d
		ag = c
		ah = h
		ai = f
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+16)))
	if cT&3 == 0 {
		aI = e
		af = d
		ag = c
		ah = h
		ai = f
		goto g
	}
	goto N
O:
	switch e {
	case 0:
		r = e
		B = c
		goto d
	case 1:
		goto T
	case 2:
		goto aV
	default:
	}
	goto P
aV:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X == 2 {
		r = 0
		B = X
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	r = cV
	B = X
	goto d
Q:
	cX = m.G1
	if cX == 2 {
		goto aW
	}
	Y = 28
	au = 25280318
aX:
	c4 = m.G1
	if c4 == 2 {
		goto aY
	}
	av = 0
aZ:
	db = m.G1
	bj = 0
	if base.B2i32(db == bj)|base.B2i32(av == bj) != 0 {
		goto a0
	}
	aw = Y
a1:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(av == 1) != 0 {
		goto a2
	}
a3:
	dg = m.G1
	if dg == 0 {
		goto a4
	}
a5:
	dq = m.G1
	if dq == 1 {
		j = e
		k = d
		l = c
		n = h
		o = f
		p = 4
		goto a
	}
	goto R
aW:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Y = c2
	au = c3
	goto aX
k:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bm
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bl
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = au
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	goto a5
aY:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	av = da
	goto aZ
a0:
	m.StepsLeft = b - 1
	dc = Fn5225(m, Y, au)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bl = Y
		bm = 0
		goto k
	}
	aw = dc
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5273(m, aw)
	a = m.M
	b = m.StepsLeft
	bk = 1
	df = m.G1
	if df == bk {
		bl = aw
		bm = bk
		goto k
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bo = dt
	goto V
W:
	if r^2147483647 < f {
		aJ = r
		aK = d
		aL = B
		aM = h
		aN = f
		goto h
	}
	ax = r + f
	if ax < 0 {
		aJ = r
		aK = d
		aL = ax
		aM = h
		aN = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ax
	m.StepsLeft = b
	return 1
X:
	bp = 2
	dw = m.G1
	if dw == bp {
		goto a6
	}
	ad = C
	az = 1
	aA = bp
a7:
	dE = m.G1
	if dE == 2 {
		goto a8
	}
	aB = 0
a9:
	dL = m.G1
	bq = 0
	if base.B2i32(dL == bq)|base.B2i32(aB == bq) != 0 {
		goto ba
	}
	aC = ad
bb:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aB == 1) != 0 {
		goto bc
	}
bd:
	dQ = m.G1
	if dQ == 0 {
		goto be
	}
bf:
	d0 = m.G1
	if d0 == 1 {
		j = C
		k = Z
		l = aa
		n = ab
		o = ac
		p = 5
		goto a
	}
	goto Y
a6:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(ay)))
	dC = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	ad = dB
	az = dC
	aA = dD
	goto a7
l:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bt
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bs
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	goto bf
a8:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aB = dK
	goto a9
ba:
	m.StepsLeft = b - 1
	dM = Fn10881(m, ad, az, aA)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bs = ad
		bt = 0
		goto l
	}
	aC = dM
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5273(m, aC)
	a = m.M
	b = m.StepsLeft
	br = 1
	dP = m.G1
	if dP == br {
		bs = aC
		bt = br
		goto l
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn5243(m, w)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		j = D
		k = E
		l = w
		n = F
		o = G
		p = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	d6 = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = d6
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5099(m, ae, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		j = ae
		k = aE
		l = aF
		n = aG
		o = aH
		p = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	eb = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = eb
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25238718, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = aj
		k = af
		l = ag
		n = ah
		o = ai
		p = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bv = 0
	eg = m.G1
	if eg == 2 {
		goto bg
	}
	ak = 28
	aO = bv
bh:
	en = m.G1
	if en == 2 {
		goto bi
	}
	aP = bv
bj:
	eu = m.G1
	bx = 0
	if base.B2i32(eu == bx)|base.B2i32(aP == bx) != 0 {
		goto bk
	}
	aQ = ak
bl:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aP == 1) != 0 {
		goto bm
	}
bn:
	ez = m.G1
	if ez == 0 {
		goto bo
	}
bp:
	eJ = m.G1
	if eJ == 1 {
		j = aJ
		k = aK
		l = aL
		n = aM
		o = aN
		p = 9
		goto a
	}
	goto ap
bg:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bw)))
	em = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ak = el
	aO = em
	goto bh
m:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bA
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bz
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aO
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 8
	goto bp
bi:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aP = et
	goto bj
bk:
	m.StepsLeft = b - 1
	ev = Fn5225(m, ak, aO)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		bz = ak
		bA = 0
		goto m
	}
	aQ = ev
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5273(m, aQ)
	a = m.M
	b = m.StepsLeft
	by = 1
	ey = m.G1
	if ey == by {
		bz = aQ
		bA = by
		goto m
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2007(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bg, bh, bi, bj, bk, o, bl, bm, bn, bo, bp, bq, br, bs, c int32
	var al, am, an, ao, ap, aq, ar, bt, bu, bv, bw, bx, by, bz, f, bA int32
	var bB, as, bC, bD, at, bE, t, d, e, p, T, C, D, bF, q, bG int32
	var bH, au, av, bI, bJ, bK, bL, bM, aw, bN, bO, E, ax, bP, bQ, bR int32
	var bS, bT, bU, bV, ay, bW, bX, F, bY, az, U, bZ, b0, v, b1, aA int32
	var b2, aB, b3, b4, b5, b6, b7, b8, aC, b9, ca, cb, aD, cc, aE, aF int32
	var G, cd, ce, V, cf, cg, y, ch, aG, W, ci, X, cj, ck, cl, cm int32
	var cn, aH, co, cp, H, aI, cq, cr, cs, ct, cu, cv, cw, aJ, cx, aK int32
	var u, aL, cy, cz, cA, aM, cB, cC, Y, cD, aN, cE, cF, cG, cH, cI int32
	var cJ, cK, aO, cL, cM, cN, aP, cO, Z, cP, w, I, cQ, cR, aQ, aR int32
	var cS, aS, cT, cU, cV, cW, cX, aT, cY, cZ, J, aU, c0, c1, c2, c3 int32
	var c4, c5, c6, aV, c7, c8, K, c9, aW, aa, da, db, x, dc, aX, dd int32
	var aY, de, df, dg, dh, di, dj, aZ, dk, dl, dm, a0, dn, a1, do, dp int32
	var a2, ab, z, dq, L, dr, ds, dt, N, du, a3, a4, a5, A, dv, O int32
	var P, a6, dw, dx, a7, dy, a8, Q, r, B, a9, dz, dA, dB, dC, dD int32
	var ac, ad, ae, af, dE, dF, R, dG, dH, dI, ba, ag, ah, ai, aj, dJ int32
	var dK, S, dL, dM, dN, bb, bc, bd, be, bf, dO, dP, ak, dQ, dR, dS int32
	var g, h, i, j, k, l, dT, dU, dV, dW, dX, dY, s, dZ, d0, d1 int32
	n = 0
	bg = m.G1
	if bg == 2 {
		goto g
	}
	c = l0
	al = n
	am = n
	an = n
	ao = n
	ap = n
	aq = n
	ar = n
h:
	bt = m.G1
	if bt == 2 {
		goto i
	}
	f = n
j:
	bA = m.G1
	if bA == 0 {
		goto k
	}
	t = al
	d = am
	e = an
	p = ao
	T = ap
	C = aq
	D = ar
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	q = T
n:
	bG = m.G1
	if bG|q != 0 {
		goto o
	}
	aF = 1
	G = t<<(uint(aF)%32) | aF
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	y = G
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	W = y
v:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	Z = W
x:
	cP = m.G1
	if cP == 0 {
		a5 = Z
		A = q
		goto y
	}
	w = Z
	I = q
z:
	cQ = m.G1
	cR = m.G1
	if cR != 0 {
		goto A
	}
	aQ = base.B2i32(1073741823 < uint32(w))
B:
	if cQ|aQ == 0 {
		goto C
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	a1 = w
E:
	do = m.G1
	if do == 0 {
		goto F
	}
	a2 = I
G:
	ab = a1
	z = a2
H:
	dq = m.G1
	if dq == 0 {
		goto I
	}
	L = ab
J:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
	N = L
L:
	du = m.G1
	if du == 0 {
		goto M
	}
	a4 = N
N:
	a5 = a4
	A = z
y:
	dv = m.G1
	if dv != 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		bb = c
		bc = O
		bd = P
		be = e
		bf = A
		goto P
	}
	a6 = O + 16
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if dw&32 != 0 {
		goto Q
	}
	a7 = a6
R:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = a8
	r = P
	B = a7
	a9 = base.B2i32(uint32(dy-a8) < uint32(P))
S:
	dz = m.G1
	if a9|dz == 0 {
		goto T
	}
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
b:
	dD = m.G1
	if dD == 0 {
		goto V
	}
	ac = Q
	ad = r
	ae = B
	af = A
W:
	dE = m.G1
	if dE == 0 {
		goto X
	}
	R = c
Y:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	dI = m.G1
	if dI == 0 {
		goto ab
	}
	ba = R
	ag = ac
	ah = ad
	ai = ae
	aj = af
ac:
	dJ = m.G1
	if dJ == 0 {
		goto ad
	}
	S = ba
ae:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
ag:
	dN = m.G1
	if dN == 0 {
		goto ah
	}
	bb = S
	bc = ag
	bd = ah
	be = ai
	bf = aj
P:
	dO = m.G1
	if dO == 0 {
		goto ai
	}
	ak = bb
aj:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
al:
	dS = m.G1
	if dS == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 32
	bk = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+24))
	br = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bl
	al = bs
	am = bm
	an = bn
	ao = bo
	ap = bp
	aq = bq
	ar = br
	goto h
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = l
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = D
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 32
	m.StepsLeft = b
	return 0
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto j
k:
	bB = m.G0
	as = bB - 32
	m.G0 = as
	bC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	t = bE
	d = c + 56
	e = bC
	p = as
	T = at
	C = bD
	D = base.B2i32(at != 2)
	goto l
m:
	if D != 0 {
		w = t
		I = T
		goto z
	}
	q = base.B2i32(1073741823 < uint32(t))
	goto n
o:
	bH = m.G1
	au = 0
	if base.B2i32(bH == au)|base.B2i32(f == au) != 0 {
		goto an
	}
	aE = t
ao:
	G = aE
	goto p
an:
	av = 0
	bI = m.G1
	if bI == 2 {
		goto ap
	}
	E = t
	ax = av
aq:
	bP = m.G1
	if bP == 2 {
		goto ar
	}
	ay = av
as:
	bW = m.G1
	if bW == 0 {
		goto at
	}
	F = ax
au:
	bY = m.G1
	az = 0
	if base.B2i32(bY == az)|base.B2i32(ay == az) != 0 {
		goto av
	}
	v = F
aw:
	b1 = m.G1
	if b1 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		g = c
		h = t
		i = d
		j = e
		k = q
		l = 0
		goto a
	}
	aE = aD
	goto ao
ap:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	E = bN
	ax = bO
	goto aq
ay:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = E
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = F
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	aD = 0
	goto c
ar:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ay = bV
	goto as
at:
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	F = bX
	goto au
av:
	U = 1
	m.StepsLeft = b - 1
	bZ = Fn4236(m, F, U, U)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == U {
		goto ay
	}
	v = bZ
	goto aw
ax:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if aA&16384 != 0 {
		goto az
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = E
	aB = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aB
	aD = v
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(v))) = aA&-16744449 | 32768
	aB = E
	goto aA
q:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	goto r
s:
	V = 1
	m.StepsLeft = b - 1
	cf = Fn10915(m, C, e, V, p)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == V {
		g = c
		h = G
		i = d
		j = e
		k = q
		l = V
		goto a
	}
	y = cf
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	aG = base.B2i32(y == 2)
	if y == 2 {
		ac = aG
		ad = d
		ae = e
		af = q
		goto W
	}
	W = aG
	goto v
w:
	X = 0
	cj = m.G1
	if cj == 2 {
		goto aB
	}
	H = d
	aI = X
aC:
	cq = m.G1
	if cq == 2 {
		goto aD
	}
	aJ = X
aE:
	cx = m.G1
	if cx == 0 {
		goto aF
	}
	u = aI
	aL = X
aG:
	cy = m.G1
	if cy == 0 {
		goto aH
	}
aI:
	cA = m.G1
	aM = 0
	if base.B2i32(cA == aM)|base.B2i32(aJ == aM) != 0 {
		goto aJ
	}
	Y = u
aK:
	cD = m.G1
	if cD == 0 {
		goto aL
	}
aM:
	aN = Y
aN:
	cE = m.G1
	if cE == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		g = c
		h = W
		i = d
		j = e
		k = q
		l = 2
		goto a
	}
	Z = aP
	goto x
aB:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aH)))
	cp = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	H = co
	aI = cp
	goto aC
aP:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = H
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = u
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aP = 0
	goto d
aD:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aJ = cw
	goto aE
aF:
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	u = aK
	aL = base.B2i32(aK == 0)
	goto aG
aH:
	if aL != 0 {
		goto e
	}
	if u&3 != 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if cz&31 == 5 {
		aN = u
		goto aN
	}
e:
	goto aI
aJ:
	m.StepsLeft = b - 1
	cB = Fn7699(m, u, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto aP
	}
	Y = cB
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(H))) = Y
	goto aM
aO:
	aP = aN
	goto d
A:
	aQ = D
	goto B
C:
	aR = 1
	ab = w<<(uint(aR)%32) | aR
	z = I
	goto H
D:
	aS = 0
	cT = m.G1
	if cT == 2 {
		goto aQ
	}
	J = w
	aU = aS
aR:
	c0 = m.G1
	if c0 == 2 {
		goto aS
	}
	aV = aS
aT:
	c7 = m.G1
	if c7 == 0 {
		goto aU
	}
	K = aU
aV:
	c9 = m.G1
	aW = 0
	if base.B2i32(c9 == aW)|base.B2i32(aV == aW) != 0 {
		goto aW
	}
	x = K
aX:
	dc = m.G1
	if dc == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dn = m.G1
	if dn == 1 {
		g = c
		h = w
		i = d
		j = e
		k = I
		l = 3
		goto a
	}
	a1 = a0
	goto E
aQ:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	J = cY
	aU = cZ
	goto aR
aZ:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = J
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = K
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	a0 = 0
	goto f
aS:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aV = c6
	goto aT
aU:
	c8 = *(*int32)(unsafe.Add(a, _consts[13]))
	K = c8
	goto aV
aW:
	aa = 1
	m.StepsLeft = b - 1
	da = Fn4236(m, K, aa, aa)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == aa {
		goto aZ
	}
	x = da
	goto aX
aY:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if aX&16384 != 0 {
		goto a0
	}
	dd = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = J
	aY = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = aY
	a0 = x
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(x))) = aX&-16744449 | 32768
	aY = J
	goto a1
F:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = dp
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ab
	L = p + 16
	goto J
K:
	m.StepsLeft = b - 1
	ds = Fn10915(m, C, e, 2, L)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = L
		i = d
		j = e
		k = z
		l = 4
		goto a
	}
	N = ds
	goto L
M:
	a3 = base.B2i32(N == 2)
	if N == 2 {
		ba = c
		ag = a3
		ah = d
		ai = e
		aj = z
		goto ac
	}
	a4 = a3
	goto N
O:
	Q = a5
	r = d
	B = e
	a9 = A
	goto S
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = dx
	goto R
T:
	if r != 0 {
		goto a2
	}
a3:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + dA
	goto b
a2:
	base.MemoryCopy(m, Q, B, r)
	goto a3
U:
	m.StepsLeft = b - 1
	Fn2010(m, c, B, r, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		g = c
		h = Q
		i = r
		j = B
		k = A
		l = 5
		goto a
	}
	goto b
V:
	m.G0 = p + 32
	m.StepsLeft = b
	return r
X:
	dF = *(*int32)(unsafe.Add(a, _consts[12]))
	R = dF
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25270276, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		g = R
		h = ac
		i = ad
		j = ae
		k = af
		l = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dK = *(*int32)(unsafe.Add(a, _consts[12]))
	S = dK
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5099(m, S, 25270276, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = S
		h = ag
		i = ah
		j = ai
		k = aj
		l = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dP = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = dP
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5099(m, ak, 25270276, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = ak
		h = bc
		i = bd
		j = be
		k = bf
		l = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bu, bv, bw, bx, by, u, bz, bA, bB, bC, bD, bE, bF, e, f int32
	var Y, y, aw, ax, z, bG, bH, bI, bJ, bK, bL, bM, j, bN, bO, ay int32
	var bP, K, k, bQ, az, bR, bS, bT, bU, bV, aA, bW, bX, L, Z, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, aB, b6, b7, aC, b8, b9, ca, cb, cc int32
	var cd, ce, aD, cf, cg, ch, aE, ci, aa, cj, aF, l, A, ck, cl, aG int32
	var aH, ab, g, h, cm, N, ac, ad, cn, aI, co, cp, O, cq, aJ, P int32
	var cr, aK, Q, d, cs, ae, ct, cu, cv, cw, cx, aL, cy, cz, R, aM int32
	var cA, cB, cC, cD, cE, cF, cG, aN, cH, aO, v, aP, cI, cJ, cK, aQ int32
	var cL, cM, af, cN, aR, cO, cP, cQ, cR, cS, cT, cU, aS, cV, cW, cX int32
	var aT, cY, aU, cZ, ag, aV, c0, c, F, i, c1, aW, c2, c3, c4, c5 int32
	var c6, c7, c8, S, c9, aX, da, aY, db, dc, aZ, dd, de, a0, G, df int32
	var B, dg, T, dh, ah, di, a1, dj, a2, a3, a4, a5, a6, ai, aj, ak int32
	var dk, a7, a8, al, am, an, ao, a9, dl, ap, aq, ar, as, dm, ba, dn int32
	var do, dp, dq, dr, bb, ds, dt, U, bc, du, dv, dw, dx, dy, dz, dA int32
	var bd, dB, dC, V, dD, be, at, dE, dF, C, dG, bf, dH, bg, dI, dJ int32
	var dK, dL, dM, dN, bh, dO, dP, dQ, bi, dR, bj, bk, bl, bm, bn, au int32
	var dS, D, W, E, H, I, J, dT, dU, X, dV, dW, dX, bo, bp, bq int32
	var br, bs, bt, dY, dZ, av, d0, d1, d2, n, o, p, q, r, s, t int32
	var d3, d4, d5, d6, d7, d8, w, d9, ea, eb int32
	x = 0
	bu = m.G1
	if bu == 2 {
		goto h
	}
	e = l0
	f = l1
	Y = x
	y = x
	aw = x
	ax = x
	z = x
i:
	bG = m.G1
	if bG == 2 {
		goto j
	}
	j = x
k:
	bN = m.G1
	if bN == 0 {
		goto l
	}
	K = aw
	k = ax
m:
	bQ = m.G1
	az = 0
	if base.B2i32(bQ == az)|base.B2i32(j == az) != 0 {
		goto n
	}
	aa = K
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	l = Y
	A = aa
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	ab = y
	g = A
	h = z
s:
	cm = m.G1
	if cm == 0 {
		goto t
	}
	ad = ab
u:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	O = ad
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	Q = e
	d = l
A:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	aU = Q
C:
	cZ = m.G1
	if cZ == 0 {
		goto D
	}
	c = aU
	F = f
	i = O
E:
	c1 = m.G1
	if F != 0 {
		goto F
	}
	aW = 1
G:
	if aW != 0 {
		goto H
	}
I:
	c5 = m.G1
	if c5 == 0 {
		goto J
	}
	S = F
K:
	c9 = m.G1
	if S != 0 {
		goto L
	}
	aX = 1
M:
	if aX != 0 {
		goto N
	}
O:
	dc = m.G1
	if dc == 0 {
		goto P
	}
	a2 = S
	a3 = i
	a4 = g
	a5 = h
Q:
	a6 = a2
	ai = a3
	aj = a4
	ak = a5
R:
	dk = m.G1
	if dk == 0 {
		goto S
	}
	a8 = a6
T:
	al = a8
	am = ai
	an = aj
	ao = ak
U:
	a9 = 1
	dl = m.G1
	if dl == 0 {
		bk = al
		bl = am
		bm = an
		bn = ao
		au = c<<(uint(a9)%32) | a9
		goto V
	}
	ap = al
	aq = am
	ar = an
	as = ao
W:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(j == 5) != 0 {
		goto X
	}
	bj = c
Y:
	bk = ap
	bl = aq
	bm = ar
	bn = as
	au = bj
V:
	dS = m.G1
	if dS == 0 {
		goto Z
	}
	D = au
	W = bk
	E = d
	H = bl
	I = bm
	J = bn
b:
	dT = m.G1
	if dT == 0 {
		goto aa
	}
	X = W
ab:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
ad:
	dX = m.G1
	if dX == 0 {
		goto ae
	}
	bo = D
	bp = X
	bq = E
	br = H
	bs = I
	bt = J
af:
	dY = m.G1
	if dY == 0 {
		goto ag
	}
	av = bo
ah:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(j == 7) != 0 {
		goto ai
	}
aj:
	d2 = m.G1
	if d2 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bz
	f = bF
	Y = bA
	y = bB
	aw = bC
	ax = bD
	z = bE
	goto i
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = t
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = s
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 28
	m.StepsLeft = b
	return 0
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	j = bM
	goto k
l:
	bO = m.G0
	ay = bO - 16
	m.G0 = ay
	bP = *(*int32)(unsafe.Add(a, _consts[14]))
	K = bP
	k = ay
	goto m
n:
	bR = m.G1
	if bR == 2 {
		goto al
	}
	L = e
	Z = K
am:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto an
	}
	aB = 0
ao:
	if base.B2i32(bY == 0)|base.B2i32(aB == 0) != 0 {
		goto ap
	}
	aC = L
aq:
	b8 = m.G1
	if b8 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ci = m.G1
	if ci == 1 {
		n = e
		o = f
		p = Y
		q = y
		r = K
		s = z
		t = 0
		goto a
	}
	aa = aE
	goto o
al:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	L = bW
	Z = bX
	goto am
as:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = L
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = Z
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	aE = 0
	goto c
an:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aB = b5
	goto ao
ap:
	m.StepsLeft = b - 1
	b6 = Fn10723(m, L, Z, 2)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto as
	}
	aC = b6
	goto aq
ar:
	aE = aC
	goto c
p:
	if aa&-3 != 0 {
		goto at
	}
	aF = 27717828
au:
	l = aF
	A = base.B2i32(e == 0)
	goto q
at:
	aF = 27717764
	goto au
r:
	if A != 0 {
		D = e
		W = f
		E = l
		H = y
		I = A
		J = z
		goto b
	}
	if e&3 != 0 {
		D = e
		W = f
		E = l
		H = y
		I = A
		J = z
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if cl&31 != 12 {
		D = e
		W = f
		E = l
		H = y
		I = A
		J = z
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aH = aG & -2
	ab = aH
	g = aH
	h = aG
	goto s
t:
	N = ab
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == N {
		O = N
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if ac != 0 {
		N = ac
		goto av
	}
	ad = ac
	goto u
v:
	m.StepsLeft = b - 1
	Fn5139(m, g, l)
	a = m.M
	b = m.StepsLeft
	aI = 1
	co = m.G1
	if co == aI {
		n = e
		o = f
		p = l
		q = ad
		r = g
		s = h
		t = aI
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aJ = e + 20
	if h&1 == 0 {
		goto aw
	}
	aK = aJ
ax:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	Q = k + 4
	d = aK
	goto A
aw:
	P = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cr = base.B2i32(P == 0)
	if P == 0 {
		bo = cr
		bp = f
		bq = P
		br = O
		bs = g
		bt = h
		goto af
	}
	aK = P
	goto ax
B:
	ae = 0
	ct = m.G1
	if ct == 2 {
		goto ay
	}
	R = Q
	aM = ae
az:
	cA = m.G1
	if cA == 2 {
		goto aA
	}
	aN = ae
aB:
	cH = m.G1
	if cH == 0 {
		goto aC
	}
	v = aM
	aP = ae
aD:
	cI = m.G1
	if cI == 0 {
		goto aE
	}
aF:
	cK = m.G1
	aQ = 0
	if base.B2i32(cK == aQ)|base.B2i32(aN == aQ) != 0 {
		goto aG
	}
	af = v
aH:
	cN = m.G1
	if cN == 0 {
		goto aI
	}
aJ:
	aR = af
aK:
	cO = m.G1
	if cO == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cY = m.G1
	if cY == 1 {
		n = Q
		o = f
		p = d
		q = O
		r = g
		s = h
		t = 2
		goto a
	}
	aU = aT
	goto C
ay:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aL)))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	R = cy
	aM = cz
	goto az
aM:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = R
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = v
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	aT = 0
	goto d
aA:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aN = cG
	goto aB
aC:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	v = aO
	aP = base.B2i32(aO == 0)
	goto aD
aE:
	if aP != 0 {
		goto e
	}
	if v&3 != 0 {
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if cJ&31 == 5 {
		aR = v
		goto aK
	}
e:
	goto aF
aG:
	m.StepsLeft = b - 1
	cL = Fn7699(m, v, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aM
	}
	af = cL
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(R))) = af
	goto aJ
aL:
	aT = aR
	goto d
D:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	aV = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	c = aV
	F = base.B2i32(uint32(aV) <= uint32(c0))
	i = ag
	goto E
F:
	aW = c1
	goto G
H:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(j == 3) != 0 {
		goto aN
	}
aO:
	c4 = m.G1
	if c4 == 0 {
		a6 = F
		ai = i
		aj = g
		ak = h
		goto R
	}
	goto I
aN:
	m.StepsLeft = b - 1
	Fn2008(m, d, i)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		n = c
		o = F
		p = d
		q = i
		r = g
		s = h
		t = 3
		goto a
	}
	goto aO
J:
	c6 = base.B2i32(c == 0)
	if c == 0 {
		al = c6
		am = i
		an = g
		ao = h
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = base.B2i32(uint32(c) <= uint32(c7-c8))
	goto K
L:
	aX = c9
	goto M
N:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(j == 4) != 0 {
		goto aP
	}
aQ:
	goto O
aP:
	aY = 1
	m.StepsLeft = b - 1
	Fn2010(m, d, 0, c, aY)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == aY {
		n = c
		o = S
		p = d
		q = i
		r = g
		s = h
		t = 4
		goto a
	}
	goto aQ
P:
	aZ = i + 16
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if dd&32 != 0 {
		goto aR
	}
	a0 = aZ
aS:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	df = base.B2i32(uint32(G) < uint32(c))
	if uint32(G) < uint32(c) {
		goto aT
	}
	B = c
aU:
	if B != 0 {
		goto aV
	}
aW:
	if uint32(c) <= uint32(G) {
		ah = G
		goto f
	}
	T = c - B
	if T == 0 {
		ah = T
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, B+dh, int32(0), T)
	ah = T
f:
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = di + c
	a1 = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a1
	dj = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = dj
	a3 = ah
	a4 = df
	a5 = B
	goto Q
aR:
	de = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = de
	goto aS
aT:
	B = G
	goto aU
aV:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, dg, a0, B)
	goto aW
S:
	a7 = base.B2i32(1073741823 < uint32(c))
	if 1073741823 < uint32(c) {
		ap = a7
		aq = ai
		ar = aj
		as = ak
		goto W
	}
	a8 = a7
	goto T
X:
	ba = 0
	dn = m.G1
	if dn == 2 {
		goto aX
	}
	U = c
	bc = ba
aY:
	du = m.G1
	if du == 2 {
		goto aZ
	}
	bd = ba
a0:
	dB = m.G1
	if dB == 0 {
		goto a1
	}
	V = bc
a2:
	dD = m.G1
	be = 0
	if base.B2i32(dD == be)|base.B2i32(bd == be) != 0 {
		goto a3
	}
	C = V
a4:
	dG = m.G1
	if dG == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dR = m.G1
	if dR == 1 {
		n = c
		o = ap
		p = d
		q = aq
		r = ar
		s = as
		t = 5
		goto a
	}
	bj = bi
	goto Y
aX:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bb)))
	dt = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	U = ds
	bc = dt
	goto aY
a6:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = U
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = V
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bi = 0
	goto g
aZ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bd = dA
	goto a0
a1:
	dC = *(*int32)(unsafe.Add(a, _consts[13]))
	V = dC
	goto a2
a3:
	at = 1
	m.StepsLeft = b - 1
	dE = Fn4236(m, V, at, at)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == at {
		goto a6
	}
	C = dE
	goto a4
a5:
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if bf&16384 != 0 {
		goto a7
	}
	dH = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = U
	bg = 1
a8:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = bg
	bi = C
	goto g
a7:
	*(*int32)(unsafe.Add(a, uint32(C))) = bf&-16744449 | 32768
	bg = U
	goto a8
Z:
	m.G0 = k + 16
	m.StepsLeft = b
	return au
aa:
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	X = dU
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5140(m, D, X)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		n = D
		o = X
		p = E
		q = H
		r = I
		s = J
		t = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	av = dZ
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5099(m, av, 25186900, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		n = av
		o = bp
		p = bq
		q = br
		r = bs
		s = bt
		t = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c7, c8, c9, da, db, n, dc, dd, de, df, dg, dh, c, v, a8 int32
	var a9, av, ba, di, dj, dk, dl, dm, dn, do, k, dp, dq, bb, bc, aw int32
	var P, l, dr, bd, ds, be, Q, R, S, dt, bf, bg, ax, du, bh, dv int32
	var dw, bi, dx, bj, dy, dz, bk, bl, bm, bn, T, w, dA, dB, bo, x int32
	var y, dC, bp, dD, bq, dE, dF, dG, dH, dI, br, dJ, dK, d, bs, dL int32
	var dM, dN, dO, dP, dQ, dR, bt, dS, dT, bu, ay, dU, bv, dV, dW, U int32
	var az, aA, bw, dX, dY, dZ, d0, d1, d2, d3, d4, bx, d5, d6, d7, aB int32
	var by, d8, bz, aC, d9, z, bA, bB, ea, eb, bC, A, bD, aD, ec, aE int32
	var ed, bE, V, W, ee, ef, bF, bG, B, o, X, eg, bH, aF, bI, aG int32
	var Y, eh, bJ, ei, ej, ek, el, em, bK, en, eo, e, bL, ep, eq, er int32
	var es, et, eu, ev, bM, ew, ex, bN, aH, ey, bO, ez, eA, Z, aI, aJ int32
	var bP, eB, eC, eD, eE, eF, eG, eH, eI, bQ, eJ, eK, eL, aK, eM, aL int32
	var eN, bR, aM, eO, aa, eP, bS, ab, eQ, eR, eS, eT, eU, C, eV, eW int32
	var eX, eY, eZ, g, aN, h, bT, bU, e0, e1, e2, e3, e4, e5, e6, aO int32
	var e7, bV, e8, e9, bW, D, E, bX, fa, bY, bZ, b0, ac, fb, fc, b1 int32
	var F, fd, b2, fe, b3, b4, aP, ad, ff, b5, fg, fh, aQ, fi, ae, b6 int32
	var b7, b8, af, aR, fj, fk, b9, fl, fm, ca, cb, fn, cc, cd, ce, fo int32
	var fp, fq, fr, fs, ft, G, fu, fv, fw, cf, fx, ag, fy, cg, fz, ch int32
	var ci, aS, ah, fA, cj, ck, cl, cm, cn, co, cp, fB, fC, cq, cr, H int32
	var I, ai, fD, cs, aT, ct, aU, aj, fE, cu, fF, fG, fH, fI, fJ, cv int32
	var fK, fL, f, cw, fM, fN, fO, fP, fQ, fR, fS, cx, fT, fU, cy, aV int32
	var fV, cz, fW, fX, ak, aW, aX, cA, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var cB, f6, f7, f8, aY, f9, aZ, ga, cC, a0, gb, al, gc, am, gd, ge int32
	var gf, gg, gh, J, gi, gj, gk, gl, gm, i, a1, j, cD, cE, gn, gp int32
	var gq, gr, gs, gt, gu, a2, gv, cF, gw, gx, cG, K, L, cH, gy, cI int32
	var cJ, cK, an, gz, gA, cL, N, gB, cM, gC, cN, cO, a3, ao, gD, cP int32
	var gE, gF, a4, gG, ap, cQ, cR, cS, aq, a5, gH, gI, cT, gJ, gK, cU int32
	var cV, gL, cW, cX, cY, gM, gN, gO, gP, gQ, gR, O, gS, gT, gU, cZ int32
	var gV, ar, gW, c0, gX, c1, c2, a6, as, gY, c3, c4, c5, a7, gZ, at int32
	var g0, c6, au, g1, p, q, r, s, g2, g3, g4, g5, g6, g7, t, g8 int32
	var g9, ha int32
	_, _ = fk, gI
	u = 0
	c7 = m.G1
	if c7 == 2 {
		goto p
	}
	c = l0
	v = l1
	a8 = u
	a9 = u
	av = u
	ba = u
q:
	di = m.G1
	if di == 2 {
		goto r
	}
	k = u
s:
	dp = m.G1
	if dp == 0 {
		goto t
	}
	aw = a8
	P = a9
	l = ba
u:
	dr = m.G1
	if dr == 0 {
		goto v
	}
	Q = aw
	R = P
	S = av
w:
	dt = m.G1
	if dt == 0 {
		goto x
	}
	ax = Q
y:
	du = m.G1
	bh = 0
	if base.B2i32(du == bh)|base.B2i32(k == bh) != 0 {
		goto z
	}
	bi = ax
A:
	dx = m.G1
	if dx == 0 {
		goto B
	}
	bk = bi
	bl = R
	bm = S
C:
	bn = bk
	T = bl
	w = bm
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	x = bn
	y = T
F:
	dC = m.G1
	if y != 0 {
		goto G
	}
	bp = 1
H:
	if bp != 0 {
		goto I
	}
	aC = y
J:
	d9 = m.G1
	if d9 == 0 {
		goto K
	}
	z = x
	bA = aC
	bB = w
L:
	ea = m.G1
	if ea == 0 {
		goto M
	}
	bC = bA
N:
	A = z
	bD = bC
	aD = bB
O:
	ec = m.G1
	if ec != 0 {
		goto P
	}
	aE = base.B2i32(A&2147483632 != 144)
Q:
	ed = m.G1
	if ed == 0 {
		goto R
	}
	V = A
	W = aE
S:
	ee = m.G1
	if ee == 0 {
		goto T
	}
	B = V
	o = W
	X = aD
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	aG = B
	Y = X
W:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
	aL = aG
Y:
	eN = m.G1
	if eN == 0 {
		aS = aL
		ah = Y
		goto g
	}
	bR = aL
	aM = Y
Z:
	eO = m.G1
	if eO != 0 {
		goto aa
	}
	aa = l + 8
ab:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(k == 3) != 0 {
		goto ac
	}
	ag = aa
ad:
	fy = m.G1
	if fy == 0 {
		goto ae
	}
	ch = ag
	ci = aM
af:
	aS = ch
	ah = ci
g:
	fA = m.G1
	if fA == 0 {
		goto ag
	}
	cn = aS
	co = o
	cp = ah
ah:
	fB = m.G1
	if fB == 0 {
		goto ai
	}
	H = cn
	I = co
	ai = cp
aj:
	fD = m.G1
	if fD == 0 {
		goto ak
	}
	aU = H
	aj = ai
al:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(k == 4) != 0 {
		goto am
	}
	aZ = aU
an:
	ga = m.G1
	if ga == 0 {
		a6 = aZ
		as = aj
		goto h
	}
	cC = aZ
	a0 = aj
ao:
	gb = m.G1
	if gb != 0 {
		goto ap
	}
	al = l + 8
aq:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(k == 5) != 0 {
		goto ar
	}
	ar = al
as:
	gW = m.G1
	if gW == 0 {
		goto at
	}
	c1 = ar
	c2 = a0
au:
	a6 = c1
	as = c2
h:
	gY = m.G1
	if gY == 0 {
		goto av
	}
	c5 = a6
aw:
	a7 = c5
i:
	gZ = m.G1
	if gZ == 0 {
		goto ax
	}
	at = a7
b:
	g0 = m.G1
	if g0 != 0 {
		goto ay
	}
	c6 = -1
az:
	au = c6
c:
	g1 = m.G1
	if g1 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 24
	db = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	de = *(*int32)(unsafe.Add(a, uint32(n)+12))
	df = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = dc
	v = dh
	a8 = dd
	a9 = de
	av = df
	ba = dg
	goto q
a:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = s
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 24
	m.StepsLeft = b
	return 0
r:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	k = do
	goto s
t:
	dq = m.G0
	bb = dq - 16
	m.G0 = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+380))
	aw = bc
	P = base.B2i32(bc != 256)
	l = bb
	goto u
v:
	if P != 0 {
		z = aw
		bA = P
		bB = av
		goto L
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+32))
	be = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	Q = base.B2i32(bd != be)
	R = bd
	S = be
	goto w
x:
	if Q != 0 {
		bn = Q
		T = R
		w = S
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bg = base.B2i32(bf == 2)
	if bf == 2 {
		at = bg
		goto b
	}
	ax = bg
	goto y
z:
	m.StepsLeft = b - 1
	dv = Fn2007(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		p = ax
		q = R
		r = S
		s = 0
		goto a
	}
	bi = dv
	goto A
B:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = bj
	bl = dz
	bm = dy
	goto C
E:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bo = T + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	x = dB
	y = base.B2i32(uint32(bo) < uint32(w))
	goto F
G:
	bp = dC
	goto H
I:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(k == 1) != 0 {
		goto aB
	}
	bz = y
aC:
	aC = bz
	goto J
aB:
	bq = 0
	dE = m.G1
	if dE == 2 {
		goto aD
	}
	d = c
	bs = bq
aE:
	dL = m.G1
	if dL == 2 {
		goto aF
	}
	bt = bq
aG:
	dS = m.G1
	if dS == 0 {
		goto aH
	}
	ay = bs
aI:
	dU = m.G1
	bv = 0
	if base.B2i32(dU == bv)|base.B2i32(bt == bv) != 0 {
		goto aJ
	}
aK:
	dW = m.G1
	if dW == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = 1
	d8 = m.G1
	if d8 == by {
		p = x
		q = y
		r = w
		s = by
		goto a
	}
	bz = aB
	goto aC
aD:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 8
	dI = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(br)))
	dK = *(*int32)(unsafe.Add(a, uint32(br)+4))
	d = dJ
	bs = dK
	goto aE
aM:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = d
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = ay
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	aB = 0
	goto d
aF:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bt = dR
	goto aG
aH:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dT == bu+8 {
		goto aN
	}
aO:
	ay = bu
	goto aI
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	goto aO
aJ:
	m.StepsLeft = b - 1
	Fn1998(m, ay)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aM
	}
	goto aK
aL:
	U = *(*int32)(unsafe.Add(a, uint32(d)+32))
	az = base.B2i32(U != d+8)
	if az != 0 {
		bw = *(*int32)(unsafe.Add(a, uint32(U)+12))
		dX = *(*int32)(unsafe.Add(a, uint32(d)+36))
		*(*int32)(unsafe.Add(a, uint32(U)+12)) = dX
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = bw
		dY = *(*int32)(unsafe.Add(a, uint32(bw)))
		*(*int32)(unsafe.Add(a, uint32(d))) = dY
		aB = az
		goto d
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	aB = az
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = x
	A = x
	bD = aC
	aD = w
	goto O
M:
	eb = base.B2i32(z < 0)
	if z < 0 {
		au = z
		goto c
	}
	bC = eb
	goto N
P:
	aE = bD
	goto Q
R:
	if aE != 0 {
		V = -4
		W = A - 220
		goto S
	}
	bE = A & 15
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	a7 = bE
	goto i
T:
	switch W {
	case 0:
	case 1:
		cn = V
		co = W
		cp = aD
		goto ah
	default:
		au = V
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bG
	o = bF
	X = base.B2i32(uint32(bF-bG) < 2)
	goto U
V:
	if X != 0 {
		bR = B
		aM = X
		goto Z
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aF = B + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	bI = base.B2i32(uint32(aF) < uint32(o))
	if uint32(aF) < uint32(o) {
		aS = bI
		ah = bH
		goto g
	}
	aG = bI
	Y = bH
	goto W
X:
	bJ = 0
	ei = m.G1
	if ei == 2 {
		goto aP
	}
	e = c
	bL = bJ
aQ:
	ep = m.G1
	if ep == 2 {
		goto aR
	}
	bM = bJ
aS:
	ew = m.G1
	if ew == 0 {
		goto aT
	}
	aH = bL
aU:
	ey = m.G1
	bO = 0
	if base.B2i32(ey == bO)|base.B2i32(bM == bO) != 0 {
		goto aV
	}
aW:
	eA = m.G1
	if eA == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eM = m.G1
	if eM == 1 {
		p = aG
		q = o
		r = Y
		s = 2
		goto a
	}
	aL = aK
	goto Y
aP:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 8
	em = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(bK)))
	eo = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	e = en
	bL = eo
	goto aQ
aY:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aH
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 8
	aK = 0
	goto e
aR:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bM = ev
	goto aS
aT:
	ex = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ex == bN+8 {
		goto aZ
	}
a0:
	aH = bN
	goto aU
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	goto a0
aV:
	m.StepsLeft = b - 1
	Fn1998(m, aH)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aY
	}
	goto aW
aX:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aI = base.B2i32(Z != e+8)
	if aI != 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
		eB = *(*int32)(unsafe.Add(a, uint32(e)+36))
		*(*int32)(unsafe.Add(a, uint32(Z)+12)) = eB
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = Z
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = bP
		eC = *(*int32)(unsafe.Add(a, uint32(bP)))
		*(*int32)(unsafe.Add(a, uint32(e))) = eC
		aK = aI
		goto e
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	aK = aI
	goto e
aa:
	aa = bR
	goto ab
ac:
	bS = 2
	ab = 0
	eQ = m.G1
	if eQ == bS {
		goto a1
	}
	g = c
	aN = aa
	h = bS
	bT = ab
	bU = ab
a2:
	e0 = m.G1
	if e0 == 2 {
		goto a3
	}
	aO = ab
a4:
	e7 = m.G1
	if e7 == 0 {
		goto a5
	}
	D = bT
	E = bU
	bX = ab
a6:
	fa = m.G1
	if fa == 0 {
		goto a7
	}
	b3 = D
	b4 = E
a8:
	aP = b3
	ad = b4
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = m.G1
	b5 = 0
	if base.B2i32(ff == b5)|base.B2i32(aO == b5) != 0 {
		goto ba
	}
	aQ = aP
bb:
	fi = m.G1
	if fi == 0 {
		goto bc
	}
	b7 = aQ
	b8 = ad
bd:
	af = b7
	aR = b8
j:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aO == 1) != 0 {
		goto be
	}
bf:
	fm = m.G1
	if fm != 0 {
		goto bg
	}
	ca = 1
bh:
	cb = ca
bi:
	fn = m.G1
	if fn == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fx = m.G1
	if fx == 1 {
		p = aa
		q = o
		r = aM
		s = 3
		goto a
	}
	ag = cf
	goto ad
a1:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(C)))
	eW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	g = eV
	aN = eW
	h = eX
	bT = eY
	bU = eZ
	goto a2
l:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = ce
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = cd
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	cf = 0
	goto k
a3:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aO = e6
	goto a4
a5:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+32))
	e8 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = e8 - e9
	D = bV
	E = bW
	bX = base.B2i32(uint32(h) <= uint32(bW))
	goto a6
a7:
	if bX != 0 {
		af = D
		aR = E
		goto j
	}
	bY = g + 8
	if D != bY {
		goto bk
	}
	F = E
bl:
	fd = base.B2i32(uint32(h) <= uint32(F))
	if uint32(h) <= uint32(F) {
		af = fd
		aR = F
		goto j
	}
	b2 = 0
	fe = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if fe == 2 {
		cb = b2
		goto bi
	}
	b3 = b2
	b4 = F
	goto a8
bk:
	bZ = D
	b0 = E
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	b1 = fb - fc + b0
	if ac != bY {
		bZ = ac
		b0 = b1
		goto bm
	}
	F = b1
	goto bl
ba:
	m.StepsLeft = b - 1
	fg = Fn2007(m, g)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		cc = aP
		cd = ad
		ce = 0
		goto l
	}
	aQ = fg
	goto bb
bc:
	ae = aQ + ad
	b6 = base.B2i32(uint32(ae) < uint32(h))
	if uint32(ae) < uint32(h) {
		aP = b6
		ad = ae
		goto a9
	}
	b7 = b6
	b8 = ae
	goto bd
be:
	m.StepsLeft = b - 1
	fk = Fn2004(m, g, aN, h)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	fl = m.G1
	if fl == b9 {
		cc = af
		cd = aR
		ce = b9
		goto l
	}
	goto bf
bg:
	ca = af
	goto bh
bj:
	cf = cb
	goto k
ae:
	cg = base.B2i32(ag == 0)
	if ag == 0 {
		at = cg
		goto b
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	ch = cg
	ci = fz
	goto af
ag:
	cj = 65535
	ck = ah & cj
	cl = 8
	cm = (ck<<(uint(cl)%32) | int32(uint32(ck)>>(uint(cl)%32))) & cj
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	a7 = cm
	goto i
ai:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	H = cr
	I = cq
	ai = base.B2i32(uint32(cq-cr) < 4)
	goto aj
ak:
	if ai != 0 {
		cC = H
		a0 = ai
		goto ao
	}
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	aT = H + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	ct = base.B2i32(uint32(aT) < uint32(I))
	if uint32(aT) < uint32(I) {
		a6 = ct
		as = cs
		goto h
	}
	aU = ct
	aj = cs
	goto al
am:
	cu = 0
	fF = m.G1
	if fF == 2 {
		goto bn
	}
	f = c
	cw = cu
bo:
	fM = m.G1
	if fM == 2 {
		goto bp
	}
	cx = cu
bq:
	fT = m.G1
	if fT == 0 {
		goto br
	}
	aV = cw
bs:
	fV = m.G1
	cz = 0
	if base.B2i32(fV == cz)|base.B2i32(cx == cz) != 0 {
		goto bt
	}
bu:
	fX = m.G1
	if fX == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f9 = m.G1
	if f9 == 1 {
		p = aU
		q = I
		r = aj
		s = 4
		goto a
	}
	aZ = aY
	goto an
bn:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 8
	fJ = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(cv)))
	fL = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	f = fK
	cw = fL
	goto bo
bw:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = f
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = aV
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	aY = 0
	goto f
bp:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cx = fS
	goto bq
br:
	fU = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if fU == cy+8 {
		goto bx
	}
by:
	aV = cy
	goto bs
bx:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	goto by
bt:
	m.StepsLeft = b - 1
	Fn1998(m, aV)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		goto bw
	}
	goto bu
bv:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aW = base.B2i32(ak != f+8)
	if aW != 0 {
		cA = *(*int32)(unsafe.Add(a, uint32(ak)+12))
		fY = *(*int32)(unsafe.Add(a, uint32(f)+36))
		*(*int32)(unsafe.Add(a, uint32(ak)+12)) = fY
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = ak
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = cA
		fZ = *(*int32)(unsafe.Add(a, uint32(cA)))
		*(*int32)(unsafe.Add(a, uint32(f))) = fZ
		aY = aW
		goto f
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aX
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	aY = aW
	goto f
ap:
	al = cC
	goto aq
ar:
	am = 0
	gd = m.G1
	if gd == 2 {
		goto bz
	}
	i = c
	a1 = al
	j = 4
	cD = am
	cE = am
bA:
	gn = m.G1
	if gn == 2 {
		goto bB
	}
	a2 = am
bC:
	gv = m.G1
	if gv == 0 {
		goto bD
	}
	K = cD
	L = cE
	cH = am
bE:
	gy = m.G1
	if gy == 0 {
		goto bF
	}
	cN = K
	cO = L
bG:
	a3 = cN
	ao = cO
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	cP = 0
	if base.B2i32(gD == cP)|base.B2i32(a2 == cP) != 0 {
		goto bI
	}
	a4 = a3
bJ:
	gG = m.G1
	if gG == 0 {
		goto bK
	}
	cR = a4
	cS = ao
bL:
	aq = cR
	a5 = cS
m:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(a2 == 1) != 0 {
		goto bM
	}
bN:
	gK = m.G1
	if gK != 0 {
		goto bO
	}
	cU = 1
bP:
	cV = cU
bQ:
	gL = m.G1
	if gL == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gV = m.G1
	if gV == 1 {
		p = al
		q = I
		r = a0
		s = 5
		goto a
	}
	ar = cZ
	goto as
bz:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 20
	gh = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(J)))
	gj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(J)+16))
	i = gi
	a1 = gj
	j = gk
	cD = gl
	cE = gm
	goto bA
o:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = cY
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cX
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 20
	cZ = 0
	goto n
bB:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	a2 = gu
	goto bC
bD:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+32))
	gw = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	cG = gw - gx
	K = cF
	L = cG
	cH = base.B2i32(uint32(j) <= uint32(cG))
	goto bE
bF:
	if cH != 0 {
		aq = K
		a5 = L
		goto m
	}
	cI = i + 8
	if K != cI {
		goto bS
	}
	N = L
bT:
	gB = base.B2i32(uint32(j) <= uint32(N))
	if uint32(j) <= uint32(N) {
		aq = gB
		a5 = N
		goto m
	}
	cM = 0
	gC = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if gC == 2 {
		cV = cM
		goto bQ
	}
	cN = cM
	cO = N
	goto bG
bS:
	cJ = K
	cK = L
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(an)))
	cL = gz - gA + cK
	if an != cI {
		cJ = an
		cK = cL
		goto bU
	}
	N = cL
	goto bT
bI:
	m.StepsLeft = b - 1
	gE = Fn2007(m, i)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		cW = a3
		cX = ao
		cY = 0
		goto o
	}
	a4 = gE
	goto bJ
bK:
	ap = a4 + ao
	cQ = base.B2i32(uint32(ap) < uint32(j))
	if uint32(ap) < uint32(j) {
		a3 = cQ
		ao = ap
		goto bH
	}
	cR = cQ
	cS = ap
	goto bL
bM:
	m.StepsLeft = b - 1
	gI = Fn2004(m, i, a1, j)
	a = m.M
	b = m.StepsLeft
	cT = 1
	gJ = m.G1
	if gJ == cT {
		cW = aq
		cX = a5
		cY = cT
		goto o
	}
	goto bN
bO:
	cU = aq
	goto bP
bR:
	cZ = cV
	goto n
at:
	c0 = base.B2i32(ar == 0)
	if ar == 0 {
		at = c0
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c1 = c0
	c2 = gX
	goto au
av:
	c3 = 16711935
	c4 = base.I32_rotr(as, int32(24))&c3 | base.I32_rotr(as&c3, int32(8))
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	c5 = c4
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	au = 0
	goto c
ay:
	c6 = at
	goto az
aA:
	m.G0 = l + 16
	m.StepsLeft = b
	return au
}
func Fn2128(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c7, c8, c9, da, db, n, dc, dd, de, df, dg, dh, c, v, a8 int32
	var a9, av, ba, di, dj, dk, dl, dm, dn, do, k, dp, dq, bb, bc, aw int32
	var P, l, dr, bd, ds, be, Q, R, S, dt, bf, bg, ax, du, bh, dv int32
	var dw, bi, dx, bj, dy, dz, bk, bl, bm, bn, T, w, dA, dB, bo, x int32
	var y, dC, bp, dD, bq, dE, dF, dG, dH, dI, br, dJ, dK, d, bs, dL int32
	var dM, dN, dO, dP, dQ, dR, bt, dS, dT, bu, ay, dU, bv, dV, dW, U int32
	var az, aA, bw, dX, dY, dZ, d0, d1, d2, d3, d4, bx, d5, d6, d7, aB int32
	var by, d8, bz, aC, d9, z, bA, bB, ea, eb, bC, A, bD, aD, ec, aE int32
	var ed, bE, V, W, ee, ef, bF, bG, B, o, X, eg, bH, aF, bI, aG int32
	var Y, eh, bJ, ei, ej, ek, el, em, bK, en, eo, e, bL, ep, eq, er int32
	var es, et, eu, ev, bM, ew, ex, bN, aH, ey, bO, ez, eA, Z, aI, aJ int32
	var bP, eB, eC, eD, eE, eF, eG, eH, eI, bQ, eJ, eK, eL, aK, eM, aL int32
	var eN, bR, aM, eO, aa, eP, bS, ab, eQ, eR, eS, eT, eU, C, eV, eW int32
	var eX, eY, eZ, g, aN, h, bT, bU, e0, e1, e2, e3, e4, e5, e6, aO int32
	var e7, bV, e8, e9, bW, D, E, bX, fa, bY, bZ, b0, ac, fb, fc, b1 int32
	var F, fd, b2, fe, b3, b4, aP, ad, ff, b5, fg, fh, aQ, fi, ae, b6 int32
	var b7, b8, af, aR, fj, fk, b9, fl, fm, ca, cb, fn, cc, cd, ce, fo int32
	var fp, fq, fr, fs, ft, G, fu, fv, fw, cf, fx, ag, fy, cg, fz, ch int32
	var ci, aS, ah, fA, cj, ck, cl, cm, cn, co, cp, fB, fC, cq, cr, H int32
	var I, ai, fD, cs, aT, ct, aU, aj, fE, cu, fF, fG, fH, fI, fJ, cv int32
	var fK, fL, f, cw, fM, fN, fO, fP, fQ, fR, fS, cx, fT, fU, cy, aV int32
	var fV, cz, fW, fX, ak, aW, aX, cA, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var cB, f6, f7, f8, aY, f9, aZ, ga, cC, a0, gb, al, gc, am, gd, ge int32
	var gf, gg, gh, J, gi, gj, gk, gl, gm, i, a1, j, cD, cE, gn, gp int32
	var gq, gr, gs, gt, gu, a2, gv, cF, gw, gx, cG, K, L, cH, gy, cI int32
	var cJ, cK, an, gz, gA, cL, N, gB, cM, gC, cN, cO, a3, ao, gD, cP int32
	var gE, gF, a4, gG, ap, cQ, cR, cS, aq, a5, gH, gI, cT, gJ, gK, cU int32
	var cV, gL, cW, cX, cY, gM, gN, gO, gP, gQ, gR, O, gS, gT, gU, cZ int32
	var gV, ar, gW, c0, gX, c1, c2, a6, as, gY, c3, c4, c5, a7, gZ, at int32
	var g0, c6, au, g1, p, q, r, s, g2, g3, g4, g5, g6, g7, t, g8 int32
	var g9, ha int32
	_, _ = fk, gI
	u = 0
	c7 = m.G1
	if c7 == 2 {
		goto p
	}
	c = l0
	v = l1
	a8 = u
	a9 = u
	av = u
	ba = u
q:
	di = m.G1
	if di == 2 {
		goto r
	}
	k = u
s:
	dp = m.G1
	if dp == 0 {
		goto t
	}
	aw = a8
	P = a9
	l = ba
u:
	dr = m.G1
	if dr == 0 {
		goto v
	}
	Q = aw
	R = P
	S = av
w:
	dt = m.G1
	if dt == 0 {
		goto x
	}
	ax = Q
y:
	du = m.G1
	bh = 0
	if base.B2i32(du == bh)|base.B2i32(k == bh) != 0 {
		goto z
	}
	bi = ax
A:
	dx = m.G1
	if dx == 0 {
		goto B
	}
	bk = bi
	bl = R
	bm = S
C:
	bn = bk
	T = bl
	w = bm
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	x = bn
	y = T
F:
	dC = m.G1
	if y != 0 {
		goto G
	}
	bp = 1
H:
	if bp != 0 {
		goto I
	}
	aC = y
J:
	d9 = m.G1
	if d9 == 0 {
		goto K
	}
	z = x
	bA = aC
	bB = w
L:
	ea = m.G1
	if ea == 0 {
		goto M
	}
	bC = bA
N:
	A = z
	bD = bC
	aD = bB
O:
	ec = m.G1
	if ec != 0 {
		goto P
	}
	aE = base.B2i32(A&2147483632 != 128)
Q:
	ed = m.G1
	if ed == 0 {
		goto R
	}
	V = A
	W = aE
S:
	ee = m.G1
	if ee == 0 {
		goto T
	}
	B = V
	o = W
	X = aD
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	aG = B
	Y = X
W:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
	aL = aG
Y:
	eN = m.G1
	if eN == 0 {
		aS = aL
		ah = Y
		goto g
	}
	bR = aL
	aM = Y
Z:
	eO = m.G1
	if eO != 0 {
		goto aa
	}
	aa = l + 8
ab:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(k == 3) != 0 {
		goto ac
	}
	ag = aa
ad:
	fy = m.G1
	if fy == 0 {
		goto ae
	}
	ch = ag
	ci = aM
af:
	aS = ch
	ah = ci
g:
	fA = m.G1
	if fA == 0 {
		goto ag
	}
	cn = aS
	co = o
	cp = ah
ah:
	fB = m.G1
	if fB == 0 {
		goto ai
	}
	H = cn
	I = co
	ai = cp
aj:
	fD = m.G1
	if fD == 0 {
		goto ak
	}
	aU = H
	aj = ai
al:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(k == 4) != 0 {
		goto am
	}
	aZ = aU
an:
	ga = m.G1
	if ga == 0 {
		a6 = aZ
		as = aj
		goto h
	}
	cC = aZ
	a0 = aj
ao:
	gb = m.G1
	if gb != 0 {
		goto ap
	}
	al = l + 8
aq:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(k == 5) != 0 {
		goto ar
	}
	ar = al
as:
	gW = m.G1
	if gW == 0 {
		goto at
	}
	c1 = ar
	c2 = a0
au:
	a6 = c1
	as = c2
h:
	gY = m.G1
	if gY == 0 {
		goto av
	}
	c5 = a6
aw:
	a7 = c5
i:
	gZ = m.G1
	if gZ == 0 {
		goto ax
	}
	at = a7
b:
	g0 = m.G1
	if g0 != 0 {
		goto ay
	}
	c6 = -1
az:
	au = c6
c:
	g1 = m.G1
	if g1 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 24
	db = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	de = *(*int32)(unsafe.Add(a, uint32(n)+12))
	df = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = dc
	v = dh
	a8 = dd
	a9 = de
	av = df
	ba = dg
	goto q
a:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = s
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 24
	m.StepsLeft = b
	return 0
r:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	k = do
	goto s
t:
	dq = m.G0
	bb = dq - 16
	m.G0 = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+380))
	aw = bc
	P = base.B2i32(bc != 256)
	l = bb
	goto u
v:
	if P != 0 {
		z = aw
		bA = P
		bB = av
		goto L
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+32))
	be = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	Q = base.B2i32(bd != be)
	R = bd
	S = be
	goto w
x:
	if Q != 0 {
		bn = Q
		T = R
		w = S
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bg = base.B2i32(bf == 2)
	if bf == 2 {
		at = bg
		goto b
	}
	ax = bg
	goto y
z:
	m.StepsLeft = b - 1
	dv = Fn2007(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		p = ax
		q = R
		r = S
		s = 0
		goto a
	}
	bi = dv
	goto A
B:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = bj
	bl = dz
	bm = dy
	goto C
E:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bo = T + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	x = dB
	y = base.B2i32(uint32(bo) < uint32(w))
	goto F
G:
	bp = dC
	goto H
I:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(k == 1) != 0 {
		goto aB
	}
	bz = y
aC:
	aC = bz
	goto J
aB:
	bq = 0
	dE = m.G1
	if dE == 2 {
		goto aD
	}
	d = c
	bs = bq
aE:
	dL = m.G1
	if dL == 2 {
		goto aF
	}
	bt = bq
aG:
	dS = m.G1
	if dS == 0 {
		goto aH
	}
	ay = bs
aI:
	dU = m.G1
	bv = 0
	if base.B2i32(dU == bv)|base.B2i32(bt == bv) != 0 {
		goto aJ
	}
aK:
	dW = m.G1
	if dW == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = 1
	d8 = m.G1
	if d8 == by {
		p = x
		q = y
		r = w
		s = by
		goto a
	}
	bz = aB
	goto aC
aD:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 8
	dI = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(br)))
	dK = *(*int32)(unsafe.Add(a, uint32(br)+4))
	d = dJ
	bs = dK
	goto aE
aM:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = d
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = ay
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	aB = 0
	goto d
aF:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bt = dR
	goto aG
aH:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dT == bu+8 {
		goto aN
	}
aO:
	ay = bu
	goto aI
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	goto aO
aJ:
	m.StepsLeft = b - 1
	Fn1998(m, ay)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aM
	}
	goto aK
aL:
	U = *(*int32)(unsafe.Add(a, uint32(d)+32))
	az = base.B2i32(U != d+8)
	if az != 0 {
		bw = *(*int32)(unsafe.Add(a, uint32(U)+12))
		dX = *(*int32)(unsafe.Add(a, uint32(d)+36))
		*(*int32)(unsafe.Add(a, uint32(U)+12)) = dX
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = bw
		dY = *(*int32)(unsafe.Add(a, uint32(bw)))
		*(*int32)(unsafe.Add(a, uint32(d))) = dY
		aB = az
		goto d
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	aB = az
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = x
	A = x
	bD = aC
	aD = w
	goto O
M:
	eb = base.B2i32(z < 0)
	if z < 0 {
		au = z
		goto c
	}
	bC = eb
	goto N
P:
	aE = bD
	goto Q
R:
	if aE != 0 {
		V = -4
		W = A - 222
		goto S
	}
	bE = A & 15
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	a7 = bE
	goto i
T:
	switch W {
	case 0:
	case 1:
		cn = V
		co = W
		cp = aD
		goto ah
	default:
		au = V
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bG
	o = bF
	X = base.B2i32(uint32(bF-bG) < 2)
	goto U
V:
	if X != 0 {
		bR = B
		aM = X
		goto Z
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aF = B + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	bI = base.B2i32(uint32(aF) < uint32(o))
	if uint32(aF) < uint32(o) {
		aS = bI
		ah = bH
		goto g
	}
	aG = bI
	Y = bH
	goto W
X:
	bJ = 0
	ei = m.G1
	if ei == 2 {
		goto aP
	}
	e = c
	bL = bJ
aQ:
	ep = m.G1
	if ep == 2 {
		goto aR
	}
	bM = bJ
aS:
	ew = m.G1
	if ew == 0 {
		goto aT
	}
	aH = bL
aU:
	ey = m.G1
	bO = 0
	if base.B2i32(ey == bO)|base.B2i32(bM == bO) != 0 {
		goto aV
	}
aW:
	eA = m.G1
	if eA == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eM = m.G1
	if eM == 1 {
		p = aG
		q = o
		r = Y
		s = 2
		goto a
	}
	aL = aK
	goto Y
aP:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 8
	em = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(bK)))
	eo = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	e = en
	bL = eo
	goto aQ
aY:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aH
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 8
	aK = 0
	goto e
aR:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bM = ev
	goto aS
aT:
	ex = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ex == bN+8 {
		goto aZ
	}
a0:
	aH = bN
	goto aU
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	goto a0
aV:
	m.StepsLeft = b - 1
	Fn1998(m, aH)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aY
	}
	goto aW
aX:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aI = base.B2i32(Z != e+8)
	if aI != 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
		eB = *(*int32)(unsafe.Add(a, uint32(e)+36))
		*(*int32)(unsafe.Add(a, uint32(Z)+12)) = eB
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = Z
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = bP
		eC = *(*int32)(unsafe.Add(a, uint32(bP)))
		*(*int32)(unsafe.Add(a, uint32(e))) = eC
		aK = aI
		goto e
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aJ
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	aK = aI
	goto e
aa:
	aa = bR
	goto ab
ac:
	bS = 2
	ab = 0
	eQ = m.G1
	if eQ == bS {
		goto a1
	}
	g = c
	aN = aa
	h = bS
	bT = ab
	bU = ab
a2:
	e0 = m.G1
	if e0 == 2 {
		goto a3
	}
	aO = ab
a4:
	e7 = m.G1
	if e7 == 0 {
		goto a5
	}
	D = bT
	E = bU
	bX = ab
a6:
	fa = m.G1
	if fa == 0 {
		goto a7
	}
	b3 = D
	b4 = E
a8:
	aP = b3
	ad = b4
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = m.G1
	b5 = 0
	if base.B2i32(ff == b5)|base.B2i32(aO == b5) != 0 {
		goto ba
	}
	aQ = aP
bb:
	fi = m.G1
	if fi == 0 {
		goto bc
	}
	b7 = aQ
	b8 = ad
bd:
	af = b7
	aR = b8
j:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aO == 1) != 0 {
		goto be
	}
bf:
	fm = m.G1
	if fm != 0 {
		goto bg
	}
	ca = 1
bh:
	cb = ca
bi:
	fn = m.G1
	if fn == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fx = m.G1
	if fx == 1 {
		p = aa
		q = o
		r = aM
		s = 3
		goto a
	}
	ag = cf
	goto ad
a1:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(C)))
	eW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	g = eV
	aN = eW
	h = eX
	bT = eY
	bU = eZ
	goto a2
l:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = ce
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = cd
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	cf = 0
	goto k
a3:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aO = e6
	goto a4
a5:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+32))
	e8 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = e8 - e9
	D = bV
	E = bW
	bX = base.B2i32(uint32(h) <= uint32(bW))
	goto a6
a7:
	if bX != 0 {
		af = D
		aR = E
		goto j
	}
	bY = g + 8
	if D != bY {
		goto bk
	}
	F = E
bl:
	fd = base.B2i32(uint32(h) <= uint32(F))
	if uint32(h) <= uint32(F) {
		af = fd
		aR = F
		goto j
	}
	b2 = 0
	fe = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if fe == 2 {
		cb = b2
		goto bi
	}
	b3 = b2
	b4 = F
	goto a8
bk:
	bZ = D
	b0 = E
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	b1 = fb - fc + b0
	if ac != bY {
		bZ = ac
		b0 = b1
		goto bm
	}
	F = b1
	goto bl
ba:
	m.StepsLeft = b - 1
	fg = Fn2007(m, g)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		cc = aP
		cd = ad
		ce = 0
		goto l
	}
	aQ = fg
	goto bb
bc:
	ae = aQ + ad
	b6 = base.B2i32(uint32(ae) < uint32(h))
	if uint32(ae) < uint32(h) {
		aP = b6
		ad = ae
		goto a9
	}
	b7 = b6
	b8 = ae
	goto bd
be:
	m.StepsLeft = b - 1
	fk = Fn2004(m, g, aN, h)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	fl = m.G1
	if fl == b9 {
		cc = af
		cd = aR
		ce = b9
		goto l
	}
	goto bf
bg:
	ca = af
	goto bh
bj:
	cf = cb
	goto k
ae:
	cg = base.B2i32(ag == 0)
	if ag == 0 {
		at = cg
		goto b
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	ch = cg
	ci = fz
	goto af
ag:
	cj = 65535
	ck = ah & cj
	cl = 8
	cm = (ck<<(uint(cl)%32) | int32(uint32(ck)>>(uint(cl)%32))) & cj
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	a7 = cm
	goto i
ai:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	H = cr
	I = cq
	ai = base.B2i32(uint32(cq-cr) < 4)
	goto aj
ak:
	if ai != 0 {
		cC = H
		a0 = ai
		goto ao
	}
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	aT = H + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	ct = base.B2i32(uint32(aT) < uint32(I))
	if uint32(aT) < uint32(I) {
		a6 = ct
		as = cs
		goto h
	}
	aU = ct
	aj = cs
	goto al
am:
	cu = 0
	fF = m.G1
	if fF == 2 {
		goto bn
	}
	f = c
	cw = cu
bo:
	fM = m.G1
	if fM == 2 {
		goto bp
	}
	cx = cu
bq:
	fT = m.G1
	if fT == 0 {
		goto br
	}
	aV = cw
bs:
	fV = m.G1
	cz = 0
	if base.B2i32(fV == cz)|base.B2i32(cx == cz) != 0 {
		goto bt
	}
bu:
	fX = m.G1
	if fX == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f9 = m.G1
	if f9 == 1 {
		p = aU
		q = I
		r = aj
		s = 4
		goto a
	}
	aZ = aY
	goto an
bn:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 8
	fJ = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(cv)))
	fL = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	f = fK
	cw = fL
	goto bo
bw:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = f
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = aV
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	aY = 0
	goto f
bp:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cx = fS
	goto bq
br:
	fU = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if fU == cy+8 {
		goto bx
	}
by:
	aV = cy
	goto bs
bx:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	goto by
bt:
	m.StepsLeft = b - 1
	Fn1998(m, aV)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		goto bw
	}
	goto bu
bv:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aW = base.B2i32(ak != f+8)
	if aW != 0 {
		cA = *(*int32)(unsafe.Add(a, uint32(ak)+12))
		fY = *(*int32)(unsafe.Add(a, uint32(f)+36))
		*(*int32)(unsafe.Add(a, uint32(ak)+12)) = fY
		*(*int32)(unsafe.Add(a, uint32(f)+36)) = ak
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = cA
		fZ = *(*int32)(unsafe.Add(a, uint32(cA)))
		*(*int32)(unsafe.Add(a, uint32(f))) = fZ
		aY = aW
		goto f
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aX
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	aY = aW
	goto f
ap:
	al = cC
	goto aq
ar:
	am = 0
	gd = m.G1
	if gd == 2 {
		goto bz
	}
	i = c
	a1 = al
	j = 4
	cD = am
	cE = am
bA:
	gn = m.G1
	if gn == 2 {
		goto bB
	}
	a2 = am
bC:
	gv = m.G1
	if gv == 0 {
		goto bD
	}
	K = cD
	L = cE
	cH = am
bE:
	gy = m.G1
	if gy == 0 {
		goto bF
	}
	cN = K
	cO = L
bG:
	a3 = cN
	ao = cO
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = m.G1
	cP = 0
	if base.B2i32(gD == cP)|base.B2i32(a2 == cP) != 0 {
		goto bI
	}
	a4 = a3
bJ:
	gG = m.G1
	if gG == 0 {
		goto bK
	}
	cR = a4
	cS = ao
bL:
	aq = cR
	a5 = cS
m:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(a2 == 1) != 0 {
		goto bM
	}
bN:
	gK = m.G1
	if gK != 0 {
		goto bO
	}
	cU = 1
bP:
	cV = cU
bQ:
	gL = m.G1
	if gL == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gV = m.G1
	if gV == 1 {
		p = al
		q = I
		r = a0
		s = 5
		goto a
	}
	ar = cZ
	goto as
bz:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 20
	gh = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(J)))
	gj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(J)+16))
	i = gi
	a1 = gj
	j = gk
	cD = gl
	cE = gm
	goto bA
o:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = cY
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cX
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 20
	cZ = 0
	goto n
bB:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	a2 = gu
	goto bC
bD:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+32))
	gw = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	cG = gw - gx
	K = cF
	L = cG
	cH = base.B2i32(uint32(j) <= uint32(cG))
	goto bE
bF:
	if cH != 0 {
		aq = K
		a5 = L
		goto m
	}
	cI = i + 8
	if K != cI {
		goto bS
	}
	N = L
bT:
	gB = base.B2i32(uint32(j) <= uint32(N))
	if uint32(j) <= uint32(N) {
		aq = gB
		a5 = N
		goto m
	}
	cM = 0
	gC = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if gC == 2 {
		cV = cM
		goto bQ
	}
	cN = cM
	cO = N
	goto bG
bS:
	cJ = K
	cK = L
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(an)))
	cL = gz - gA + cK
	if an != cI {
		cJ = an
		cK = cL
		goto bU
	}
	N = cL
	goto bT
bI:
	m.StepsLeft = b - 1
	gE = Fn2007(m, i)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		cW = a3
		cX = ao
		cY = 0
		goto o
	}
	a4 = gE
	goto bJ
bK:
	ap = a4 + ao
	cQ = base.B2i32(uint32(ap) < uint32(j))
	if uint32(ap) < uint32(j) {
		a3 = cQ
		ao = ap
		goto bH
	}
	cR = cQ
	cS = ap
	goto bL
bM:
	m.StepsLeft = b - 1
	gI = Fn2004(m, i, a1, j)
	a = m.M
	b = m.StepsLeft
	cT = 1
	gJ = m.G1
	if gJ == cT {
		cW = aq
		cX = a5
		cY = cT
		goto o
	}
	goto bN
bO:
	cU = aq
	goto bP
bR:
	cZ = cV
	goto n
at:
	c0 = base.B2i32(ar == 0)
	if ar == 0 {
		at = c0
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c1 = c0
	c2 = gX
	goto au
av:
	c3 = 16711935
	c4 = base.I32_rotr(as, int32(24))&c3 | base.I32_rotr(as&c3, int32(8))
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	c5 = c4
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 256
	au = 0
	goto c
ay:
	c6 = at
	goto az
aA:
	m.G0 = l + 16
	m.StepsLeft = b
	return au
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cr, cs, ct, cu, cv, q, cw, cx, cy, cz, cA, cB, cC, f, X int32
	var Y, bl, w, bm, x, cD, cE, cF, cG, cH, cI, cJ, e, cK, bn, aI int32
	var c, y, cL, bo, z, cM, cN, cO, cP, cQ, H, cR, cS, cT, cU, cV int32
	var bp, bq, br, aJ, Z, cW, cX, cY, cZ, c0, c1, c2, aa, c3, c4, bs int32
	var c5, c6, I, ab, ac, c7, bt, c8, bu, c9, da, aK, db, ad, dc, bv int32
	var ae, dd, de, bw, df, J, dg, bx, by, aL, aM, dh, di, dj, bz, dk int32
	var bA, dl, aN, aO, aP, aQ, dm, dn, do, dp, dq, dr, K, ds, dt, du int32
	var bB, dv, d, dw, bC, A, dx, dy, bD, bE, aR, r, p, dz, L, bF int32
	var aS, aT, aU, dA, bG, dB, dC, aV, B, dD, bH, dE, af, dF, o, ag int32
	var dG, aW, dH, dI, dJ, dK, dL, bI, dM, dN, ah, bJ, dO, dP, dQ, dR int32
	var dS, dT, dU, bK, dV, bL, s, bM, dW, dX, dY, bN, dZ, d0, aX, d1 int32
	var bO, d2, d3, d4, d5, d6, d7, d8, bP, d9, ea, eb, bQ, ec, ai, ed int32
	var bR, ee, ef, eg, eh, ei, bS, ej, ek, t, bT, el, em, en, eo, ep int32
	var eq, er, bU, es, et, aY, eu, ev, aZ, ew, bV, bW, ex, ey, bX, bY int32
	var ez, eA, eB, eC, eD, eE, eF, bZ, eG, eH, eI, b0, eJ, N, eK, b1 int32
	var eL, eM, b2, aj, O, eN, ak, eO, eP, eQ, eR, eS, al, eT, eU, eV int32
	var eW, C, b3, b4, D, eX, eY, eZ, e0, e1, e2, e3, am, e4, e5, e6 int32
	var an, ao, e7, b5, e8, e9, u, fa, ap, fb, b6, b7, fc, fd, aq, fe int32
	var a0, ar, as, ff, at, a1, a2, fg, fh, b8, fi, au, fj, fk, fl, a3 int32
	var a4, fm, fn, fo, a5, fp, b9, fq, a6, a7, a8, a9, fr, fs, ft, fu int32
	var fv, fw, av, fx, fy, fz, fA, fB, fC, aw, P, E, fD, fE, fF, Q int32
	var fG, ba, fH, fI, fJ, bb, fK, fL, ax, bc, ay, fM, fN, fO, F, R int32
	var S, T, U, fP, fQ, fR, bd, az, aA, aB, aC, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, aD, f0, f1, f2, f3, f4, f5, f6, be, f7, ca, f8, f9 int32
	var aE, ga, gb, cb, gc, cc, gd, cd, ce, ge, gf, gg, gh, gi, cf, gj int32
	var gk, gl, gm, gn, cg, gp, aF, gq, gr, gs, ch, bf, aG, bg, bh, gt int32
	var gu, aH, gv, gw, gx, bi, gy, gz, gA, gB, gC, ci, gD, gE, V, cj int32
	var gF, gG, gH, gI, gJ, gK, gL, bj, gM, gN, ck, W, cl, gO, gP, cm int32
	var gQ, gR, gS, gT, bk, gU, cn, gV, gW, co, cp, gX, gY, gZ, g0, g1 int32
	var g2, cq, g3, g4, g5, g6, g7, g, h, i, j, k, l, n, g8, g9 int32
	var ha, hb, hc, hd, v, he, hf, hg int32
	_ = fn
	G = 0
	cr = m.G1
	if cr == 2 {
		goto n
	}
	f = l0
	X = l1
	Y = l2
	bl = G
	w = G
	bm = G
	x = G
o:
	cD = m.G1
	if cD == 2 {
		goto p
	}
	e = G
q:
	cK = m.G1
	if cK == 0 {
		goto r
	}
	c = bl
	y = bm
s:
	cL = m.G1
	bo = 0
	if base.B2i32(cL == bo)|base.B2i32(e == bo) != 0 {
		goto t
	}
	d = X
u:
	dw = m.G1
	if dw == 0 {
		goto v
	}
	A = Y
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	aR = A
	r = w
	p = y
y:
	dz = m.G1
	if dz == 0 {
		goto z
	}
	aT = aR
	aU = x
A:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	dC = m.G1
	if dC == 0 {
		goto D
	}
	aV = aT
	B = aU
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	o = f
	ag = aV
G:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	ai = ag
I:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	N = ai
K:
	eK = m.G1
	if eK == 0 {
		goto L
	}
	aj = N
	O = r
M:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
O:
	fB = m.G1
	if fB == 0 {
		goto P
	}
	aw = aj
	P = p
	E = B
Q:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	Q = aw
S:
	fG = m.G1
	if fG == 0 {
		goto T
	}
	ax = o
	bc = O
	ay = P
U:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	fO = m.G1
	if fO == 0 {
		goto X
	}
	F = ax
	R = Q
	S = bc
	T = ay
	U = E
b:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	fR = m.G1
	if fR == 0 {
		goto aa
	}
	bd = F
	az = R
	aA = S
	aB = T
	aC = U
ab:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
	aF = bd
ad:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
af:
	gs = m.G1
	if gs == 0 {
		goto ag
	}
	ch = aF
	bf = az
	aG = aA
	bg = aB
	bh = aC
ah:
	gt = m.G1
	if gt == 0 {
		goto ai
	}
	aH = ch
aj:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
al:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 11) != 0 {
		goto am
	}
an:
	g7 = m.G1
	if g7 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 28
	cv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	cx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = cw
	X = cC
	Y = cx
	bl = cy
	w = cz
	bm = cA
	x = cB
	goto o
a:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = n
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = l
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 28
	m.StepsLeft = b
	return 0
p:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	e = cJ
	goto q
r:
	bn = m.G0
	aI = bn - 32
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+28)) = X
	c = aI
	y = bn
	goto s
t:
	z = 0
	cM = m.G1
	if cM == 2 {
		goto ap
	}
	bp = z
	bq = z
	br = z
	aJ = z
	Z = z
aq:
	cW = m.G1
	if cW == 2 {
		goto ar
	}
	aa = z
as:
	c3 = m.G1
	if c3 == 0 {
		goto at
	}
	I = bp
	ab = bq
	ac = br
au:
	c7 = m.G1
	if ab != 0 {
		goto av
	}
	bt = 1
aw:
	if bt != 0 {
		goto ax
	}
	ad = I
ay:
	dc = m.G1
	if dc == 0 {
		goto az
	}
	ae = ab
aA:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(aa == 1) != 0 {
		goto aB
	}
	J = ad
aC:
	dg = m.G1
	if dg == 0 {
		goto aD
	}
	aL = ae
	aM = Z
aE:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(aa == 2) != 0 {
		goto aF
	}
	bz = aJ
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
aI:
	bA = J
aJ:
	dl = m.G1
	if dl == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dv = m.G1
	if dv == 1 {
		g = f
		h = X
		i = Y
		j = w
		k = y
		l = x
		n = 0
		goto a
	}
	d = bB
	goto u
ap:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(H)))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bp = cR
	bq = cV
	br = cS
	aJ = cU
	Z = cT
	goto aq
c:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aQ
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aJ
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 20
	bB = 0
	goto f
ar:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aa = c2
	goto as
at:
	c4 = m.G0
	bs = c4 - 16
	m.G0 = bs
	c5 = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	c6 = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	I = c5
	ab = base.B2i32(c6 == 0)
	ac = bs
	goto au
av:
	bt = c7
	goto aw
ax:
	c8 = m.G1
	bu = 0
	if base.B2i32(c8 == bu)|base.B2i32(aa == bu) != 0 {
		goto aL
	}
	aK = I
aM:
	db = m.G1
	if db == 0 {
		bA = aK
		goto aJ
	}
	ad = aK
	goto ay
aL:
	m.StepsLeft = b - 1
	c9 = Fn5665(m, I, 8199, 24)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		aN = I
		aO = ab
		aP = Z
		aQ = 0
		goto c
	}
	aK = c9
	goto aM
az:
	m.StepsLeft = b - 1
	bv = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bv
	ae = bv
	goto aA
aB:
	m.StepsLeft = b - 1
	de = Fn5664(m, ae, ad, 7, 24)
	a = m.M
	b = m.StepsLeft
	bw = 1
	df = m.G1
	if df == bw {
		aN = ad
		aO = ae
		aP = Z
		aQ = bw
		goto c
	}
	J = de
	goto aC
aD:
	bx = J + 20
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = J + 12
	*(*int64)(unsafe.Add(a, uint32(by))) = 0
	aL = bx
	aM = by
	goto aE
aF:
	m.StepsLeft = b - 1
	di = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aN = J
		aO = aL
		aP = aM
		aQ = 2
		goto c
	}
	bz = di
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = bz
	goto aI
aK:
	m.G0 = ac + 16
	bB = bA
	goto f
v:
	if Y == 6 {
		goto aN
	}
	bC = 1409
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	A = base.B2i32(f == 0)
	goto w
aN:
	bC = 1408
	goto aO
x:
	if A != 0 {
		F = f
		R = A
		S = w
		T = y
		U = x
		goto b
	}
	if f&3 != 0 {
		F = f
		R = A
		S = w
		T = y
		U = x
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	if dy&31 != 12 {
		F = f
		R = A
		S = w
		T = y
		U = x
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = bD & -2
	aR = bE
	r = bD
	p = bE
	goto y
z:
	L = aR
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = base.B2i32(L == 27718212)
	if L == 27718212 {
		aV = L
		B = bF
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if aS != 0 {
		L = aS
		goto aP
	}
	aT = aS
	aU = bF
	goto A
B:
	m.StepsLeft = b - 1
	Fn5139(m, p, 27718212)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dB = m.G1
	if dB == bG {
		g = f
		h = d
		i = aT
		j = r
		k = p
		l = aU
		n = bG
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bH = f + 20
	if r&1 == 0 {
		goto aQ
	}
	af = bH
aR:
	dF = *(*int32)(unsafe.Add(a, uint32(af)))
	if dF == 0 {
		bd = af
		az = aV
		aA = r
		aB = p
		aC = B
		goto ab
	}
	o = af
	ag = c + 28
	goto G
aQ:
	dE = *(*int32)(unsafe.Add(a, uint32(bH)))
	af = dE
	goto aR
H:
	aW = 0
	dH = m.G1
	if dH == 2 {
		goto aS
	}
	ah = ag
	bJ = aW
aT:
	dO = m.G1
	if dO == 2 {
		goto aU
	}
	bK = aW
aV:
	dV = m.G1
	if dV == 0 {
		goto aW
	}
	s = bJ
	bM = aW
aX:
	dW = m.G1
	if dW == 0 {
		goto aY
	}
aZ:
	dY = m.G1
	bN = 0
	if base.B2i32(dY == bN)|base.B2i32(bK == bN) != 0 {
		goto a0
	}
	aX = s
a1:
	d1 = m.G1
	if d1 == 0 {
		goto a2
	}
a3:
	bO = aX
a4:
	d2 = m.G1
	if d2 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ec = m.G1
	if ec == 1 {
		g = o
		h = d
		i = ag
		j = r
		k = p
		l = B
		n = 2
		goto a
	}
	ai = bQ
	goto I
aS:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	dN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	ah = dM
	bJ = dN
	goto aT
a6:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ah
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = s
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	bQ = 0
	goto g
aU:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bK = dU
	goto aV
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	s = bL
	bM = base.B2i32(bL == 0)
	goto aX
aY:
	if bM != 0 {
		goto h
	}
	if s&3 != 0 {
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s)))
	if dX&31 == 5 {
		bO = s
		goto a4
	}
h:
	goto aZ
a0:
	m.StepsLeft = b - 1
	dZ = Fn7699(m, s, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto a6
	}
	aX = dZ
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX
	goto a3
a5:
	bQ = bO
	goto g
J:
	bR = 0
	ee = m.G1
	if ee == 2 {
		goto a7
	}
	t = ai
	bT = bR
a8:
	el = m.G1
	if el == 2 {
		goto a9
	}
	bU = bR
ba:
	es = m.G1
	if es == 0 {
		goto bb
	}
	aY = bT
bc:
	eu = m.G1
	if eu == 0 {
		goto bd
	}
	aZ = aY
be:
	ew = m.G1
	bV = 0
	if base.B2i32(ew == bV)|base.B2i32(bU == bV) != 0 {
		goto bf
	}
	bX = t
bg:
	bY = bX
bh:
	ez = m.G1
	if ez == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eJ = m.G1
	if eJ == 1 {
		g = o
		h = d
		i = ai
		j = r
		k = p
		l = B
		n = 3
		goto a
	}
	N = b0
	goto K
a7:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 8
	ei = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(bS)))
	ek = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	t = ej
	bT = ek
	goto a8
bj:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = t
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = aZ
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 8
	b0 = 0
	goto i
a9:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bU = er
	goto ba
bb:
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = base.B2i32(et&18432 == 2048)
	goto bc
bd:
	if aY != 0 {
		bY = t
		goto bh
	}
	m.StepsLeft = b - 1
	ev = Fn7656(m, t)
	a = m.M
	b = m.StepsLeft
	aZ = ev
	goto be
bf:
	bW = 1
	m.StepsLeft = b - 1
	ex = Fn9561(m, aZ, t, bW)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bW {
		goto bj
	}
	bX = ex
	goto bg
bi:
	b0 = bY
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	b1 = N + 16
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if eL&32 != 0 {
		goto bk
	}
	b2 = b1
bl:
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 0
	aj = c + 8
	O = b2
	goto M
bk:
	eM = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = eM
	goto bl
N:
	ak = 0
	eO = m.G1
	if eO == 2 {
		goto bm
	}
	C = aj
	b3 = ak
	b4 = ak
	D = ak
bn:
	eX = m.G1
	if eX == 2 {
		goto bo
	}
	am = ak
bp:
	e4 = m.G1
	if e4 == 0 {
		goto bq
	}
	an = b3
	ao = b4
br:
	e7 = m.G1
	b5 = 0
	if base.B2i32(e7 == b5)|base.B2i32(am == b5) != 0 {
		goto bs
	}
	u = an
bt:
	fa = m.G1
	if fa != 0 {
		goto bu
	}
	ap = base.B2i32(u == 0)
bv:
	fb = m.G1
	if fb == 0 {
		goto bw
	}
	at = u
	a1 = ap
	a2 = D
bx:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(am == 1) != 0 {
		goto by
	}
	au = at
bz:
	fj = m.G1
	if fj == 0 {
		goto bA
	}
	a3 = a1
	a4 = a2
bB:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(am == 2) != 0 {
		goto bC
	}
bD:
	a5 = au
bE:
	fp = m.G1
	if fp == 0 {
		goto bF
	}
j:
	fA = m.G1
	if fA == 1 {
		g = o
		h = d
		i = aj
		j = O
		k = p
		l = B
		n = 4
		goto a
	}
	goto O
bm:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(al)))
	eU = *(*int32)(unsafe.Add(a, uint32(al)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(al)+8))
	C = eT
	b3 = eV
	b4 = eW
	D = eU
	goto bn
d:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = a9
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = C
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a8
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	goto j
bo:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	am = e3
	goto bp
bq:
	m.StepsLeft = b - 1
	e5 = Fn10266(m)
	a = m.M
	b = m.StepsLeft
	e6 = *(*int32)(unsafe.Add(a, _consts[16]))
	an = e5
	ao = e6
	goto br
bs:
	m.StepsLeft = b - 1
	e8 = Fn10268(m, an, ao)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		a6 = an
		a7 = ao
		a8 = D
		a9 = 0
		goto d
	}
	u = e8
	goto bt
bu:
	ap = ao
	goto bv
bw:
	if ap != 0 {
		ar = ap
		as = D
		goto e
	}
	b6 = u & 3
	if b6 != 0 {
		ar = b6
		as = D
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	fc = base.B2i32(b7&31 != 12)
	if b7&31 != 12 {
		ar = fc
		as = D
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aq = fd & -2
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = base.B2i32(aq == 27718084)
	if aq == 27718084 {
		a5 = u
		goto bE
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	if a0 != 0 {
		aq = a0
		goto bG
	}
	ar = a0
	as = fe
e:
	ff = *(*int32)(unsafe.Add(a, _consts[17]))
	at = ff
	a1 = ar
	a2 = as
	goto bx
by:
	m.StepsLeft = b - 1
	fh = Fn5675(m, at, 4, 27718084)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	fi = m.G1
	if fi == b8 {
		a6 = at
		a7 = a1
		a8 = a2
		a9 = b8
		goto d
	}
	au = fh
	goto bz
bA:
	m.StepsLeft = b - 1
	fk = Fn10266(m)
	a = m.M
	b = m.StepsLeft
	fl = *(*int32)(unsafe.Add(a, _consts[16]))
	a3 = fk
	a4 = fl
	goto bB
bC:
	m.StepsLeft = b - 1
	fn = Fn10269(m, a3, a4, au)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		a6 = au
		a7 = a3
		a8 = a4
		a9 = 2
		goto d
	}
	goto bD
bF:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = a5
	b9 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = fq
	goto j
P:
	fC = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = fC
	P = c + 20
	E = c + 4
	goto Q
R:
	m.StepsLeft = b - 1
	fE = Fn2353(m, aw, O, 1410, P, E)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		g = o
		h = d
		i = aw
		j = O
		k = P
		l = E
		n = 5
		goto a
	}
	Q = fE
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ba = c + 8
	fH = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb != 0 {
		ch = o
		bf = Q
		aG = bb
		bg = P
		bh = E
		goto ah
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = fL
	bc = bb
	ay = fK
	goto U
V:
	m.StepsLeft = b - 1
	Fn2167(m, ax, Q, ay)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		g = ax
		h = d
		i = Q
		j = bc
		k = ay
		l = E
		n = 6
		goto a
	}
	goto W
X:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
Y:
	m.StepsLeft = b - 1
	Fn5140(m, F, 25264167)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		g = F
		h = d
		i = R
		j = S
		k = T
		l = U
		n = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	fT = m.G1
	if fT == 2 {
		goto bH
	}
	aD = 25229473
bI:
	f0 = m.G1
	if f0 == 2 {
		goto bJ
	}
	be = 0
bK:
	f7 = m.G1
	ca = 0
	if base.B2i32(f7 == ca)|base.B2i32(be == ca) != 0 {
		goto bL
	}
	aE = aD
bM:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(be == 1) != 0 {
		goto bN
	}
	cc = aE
bO:
	gd = m.G1
	if gd == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gp = m.G1
	if gp == 1 {
		g = bd
		h = d
		i = az
		j = aA
		k = aB
		l = aC
		n = 8
		goto a
	}
	aF = cg
	goto ad
bH:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	aD = fZ
	goto bI
l:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = ce
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + cf
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cd
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + cf
	cg = 0
	goto k
bJ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	be = f6
	goto bK
bL:
	m.StepsLeft = b - 1
	f8 = Fn9580(m, aD)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		cd = aD
		ce = 0
		goto l
	}
	aE = f8
	goto bM
bN:
	m.StepsLeft = b - 1
	gb = Fn10647(m, aE)
	a = m.M
	b = m.StepsLeft
	cb = 1
	gc = m.G1
	if gc == cb {
		cd = aE
		ce = cb
		goto l
	}
	cc = gb
	goto bO
bP:
	cg = cc
	goto k
ae:
	m.StepsLeft = b - 1
	Fn5099(m, aF, 25264055, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		g = aF
		h = d
		i = az
		j = aA
		k = aB
		l = aC
		n = 9
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = gu
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2304(m, aH)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		g = aH
		h = d
		i = bf
		j = aG
		k = bg
		l = bh
		n = 10
		goto a
	}
	goto al
am:
	bi = 0
	gy = m.G1
	if gy == 2 {
		goto bQ
	}
	V = aG
	cj = bi
bR:
	gF = m.G1
	if gF == 2 {
		goto bS
	}
	bj = bi
bT:
	gM = m.G1
	if gM == 0 {
		goto bU
	}
	W = cj
	cl = bi
bV:
	gO = m.G1
	if gO == 0 {
		goto bW
	}
bX:
	gP = m.G1
	cm = 0
	if base.B2i32(gP == cm)|base.B2i32(bj == cm) != 0 {
		goto bY
	}
bZ:
	gR = m.G1
	if gR == 0 {
		goto b0
	}
b1:
	gS = m.G1
	if gS == 0 {
		goto b2
	}
	bk = W
b3:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(bj == 1) != 0 {
		goto b4
	}
b5:
	gW = m.G1
	if gW == 0 {
		goto b6
	}
b7:
	g6 = m.G1
	if g6 == 1 {
		g = aH
		h = d
		i = bf
		j = aG
		k = bg
		l = bh
		n = 11
		goto a
	}
	goto an
bQ:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 8
	gC = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(ci)))
	gE = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	V = gD
	cj = gE
	goto bR
m:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = cp
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = V
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = co
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 8
	goto b7
bS:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bj = gL
	goto bT
bU:
	gN = m.G0
	ck = gN - 16
	m.G0 = ck
	W = ck
	cl = base.B2i32(4294967287 < uint32(V-9))
	goto bV
bW:
	if cl != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn5129(m, 25296024, W)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		co = W
		cp = 0
		goto m
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	m.StepsLeft = b - 1
	gT = Fn5283(m)
	a = m.M
	b = m.StepsLeft
	bk = gT
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn5308(m, bk, V)
	a = m.M
	b = m.StepsLeft
	cn = 1
	gV = m.G1
	if gV == cn {
		co = bk
		cp = cn
		goto m
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2492(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ay, az, aA, aB, aC, q, aD, aE, aF, aG, aH, u, Q, E, Z int32
	var R, aI, aJ, aK, aL, aM, aN, aO, e, aP, aQ, aa, c, aR, S, ab int32
	var ac, v, w, F, aS, ad, ae, aT, aU, aV, af, aW, aX, n, T, d int32
	var aY, aZ, G, a0, o, p, a1, a2, a3, a4, a5, a6, a7, H, a8, a9 int32
	var ba, I, bb, bc, bd, f, x, ag, be, J, bf, bg, ah, K, bh, bi int32
	var bj, y, bk, bl, bm, L, z, ai, N, bn, r, bo, U, O, aj, bp int32
	var ak, V, bq, A, B, br, W, al, C, am, an, bs, ao, bt, bu, bv int32
	var bw, bx, ap, by, s, bz, bA, bB, bC, bD, bE, bF, aq, bG, bH, bI int32
	var ar, as, X, bJ, at, bK, bL, bM, bN, bO, bP, bQ, bR, bS, au, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, av, P, b1, g, h, i, j, k, b2 int32
	var b3, b4, b5, b6, b7, t, b8, b9, ca int32
	var cb, l, aw, ax, cc, Y int64
	D = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	u = l0
	Q = l1
	l = l2
	E = D
	Z = D
	R = D
i:
	aI = m.G1
	if aI == 2 {
		goto j
	}
	e = D
k:
	aP = m.G1
	if aP == 0 {
		goto l
	}
	c = Z
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	v = u
	w = Q
	F = R
o:
	aS = m.G1
	ad = 0
	if base.B2i32(aS == ad)|base.B2i32(e == ad) != 0 {
		goto p
	}
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
s:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	aX = m.G1
	if aX == 0 {
		P = w
		goto c
	}
	n = v
	T = w
	d = F
v:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	G = E
x:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
	o = T
	p = G
z:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
D:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	H = n
H:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	I = H
L:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	bd = m.G1
	if bd == 0 {
		P = o
		goto c
	}
	f = I
	x = o
	ag = p
O:
	be = m.G1
	if be != 0 {
		goto P
	}
	J = base.B2i32(x <= 0)
Q:
	bf = m.G1
	if bf == 0 {
		goto R
	}
	K = x
S:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bj = m.G1
	if bj == 0 {
		P = K
		goto c
	}
	y = K
V:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+100))
	L = y - 1
	z = bm + L*40
	ai = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if ai == 0 {
		A = y
		B = L
		goto b
	}
	if 32 < uint32(y) {
		goto X
	}
	N = int32(1) << (uint(L) % 32)
Y:
	if ai&N == 0 {
		A = N
		B = L
		goto b
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	r = bn & 4
	bo = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if bo&N != 0 {
		goto Z
	}
	bp = base.B2i32(r == 0)
	if r == 0 {
		V = bp
		goto d
	}
	ax = *(*int64)(unsafe.Add(a, uint32(z)))
	ak = base.B2i32(ax == l)
	if ax == l {
		A = ak
		B = r
		goto b
	}
	V = ak
d:
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(bq)
	A = V
	B = r
b:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	W = A
	al = B
	C = z
	am = base.B2i32(br&144 == 0)
aa:
	if am != 0 {
		goto ab
	}
	an = 1
ac:
	if an != 0 {
		goto ad
	}
ae:
	bY = m.G1
	if bY == 0 {
		goto af
	}
e:
	b0 = m.G1
	if b0 != 0 {
		goto ag
	}
	av = 0
ah:
	P = av
c:
	b1 = m.G1
	if b1 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cb = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+24))
	u = aD
	Q = aE
	l = cb
	E = aH
	Z = aF
	R = aG
	goto i
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = k
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = i
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 28
	m.StepsLeft = b
	return 0
j:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	e = aO
	goto k
l:
	aQ = m.G0
	aa = aQ + -64
	m.G0 = aa
	c = aa
	goto m
n:
	if u != 0 {
		goto aj
	}
	ab = R
	ac = 25181011
ak:
	v = ac
	w = 21
	F = ab
	goto o
aj:
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if S != 0 {
		n = u
		T = Q
		d = S
		goto v
	}
	ab = S
	ac = 25180966
	goto ak
p:
	ae = 0
	m.StepsLeft = b - 1
	Fn2284(m, 21, v, ae)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		g = v
		h = w
		i = E
		j = F
		k = ae
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 96745
	*(*int32)(unsafe.Add(a, uint32(c))) = 25261882
	goto s
t:
	m.StepsLeft = b - 1
	Fn2284(m, 21, 25303715, c)
	a = m.M
	b = m.StepsLeft
	af = 1
	aW = m.G1
	if aW == af {
		g = v
		h = w
		i = E
		j = F
		k = af
		goto a
	}
	goto u
w:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+151)))
	G = base.B2i32(aZ == 1)
	goto x
y:
	if G != 0 {
		f = n
		x = T
		ag = G
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 96749
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25261882
	o = 21
	p = c + 48
	goto z
A:
	m.StepsLeft = b - 1
	Fn2284(m, 21, 25303715, p)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		g = n
		h = o
		i = p
		j = d
		k = 2
		goto a
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 21
	goto D
E:
	m.StepsLeft = b - 1
	Fn2370(m, d, 21)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		g = n
		h = o
		i = p
		j = d
		k = 3
		goto a
	}
	goto F
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	H = c + 32
	goto H
I:
	m.StepsLeft = b - 1
	Fn2284(m, 21, 25303802, H)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		g = H
		h = o
		i = p
		j = d
		k = 4
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 96753
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25261882
	I = c + 16
	goto L
M:
	m.StepsLeft = b - 1
	Fn2284(m, 21, 25303715, I)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = I
		h = o
		i = p
		j = d
		k = 5
		goto a
	}
	goto N
P:
	J = ag
	goto Q
R:
	if J == 0 {
		goto al
	}
am:
	ah = 25
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ah
	K = ah
	goto S
al:
	bg = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if x <= bg {
		y = x
		goto V
	}
	goto am
T:
	m.StepsLeft = b - 1
	Fn2370(m, d, 25)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = f
		h = K
		i = J
		j = d
		k = 6
		goto a
	}
	goto U
W:
	W = y
	al = J
	C = d
	am = f
	goto aa
X:
	N = -2147483648
	goto Y
Z:
	U = 0
	if r == U {
		O = U
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(z)))
	if aw < 0 {
		O = U
		goto f
	}
	O = base.B2i32(uint64(aw) < 2)
f:
	aj = base.B2i32(base.B2i32(uint64(l) < 2) != O)
	if base.B2i32(uint64(l) < 2) != O {
		V = aj
		goto d
	}
	A = aj
	B = r
	goto b
ab:
	an = bk
	goto ac
ad:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
ao:
	bX = m.G1
	if bX == 0 {
		goto e
	}
	goto ae
an:
	ao = 0
	bt = m.G1
	if bt == 2 {
		goto ap
	}
	s = C
	Y = l
aq:
	bz = m.G1
	if bz == 2 {
		goto ar
	}
	aq = ao
as:
	bG = m.G1
	bH = m.G1
	if bH != 0 {
		goto at
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	ar = base.B2i32(bI&144 == 0)
au:
	if ar != 0 {
		goto av
	}
	as = 1
aw:
	X = 0
	bJ = m.G1
	if base.B2i32(bJ == X)|base.B2i32(aq == X) != 0 {
		goto ax
	}
	at = X
ay:
	if at != 0 {
		goto az
	}
aA:
	bL = m.G1
	if bL == 0 {
		goto aB
	}
g:
	bW = m.G1
	if bW == 1 {
		g = f
		h = W
		i = al
		j = C
		k = 7
		goto a
	}
	goto ao
ap:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ap)))
	cc = *(*int64)(unsafe.Add(a, uint32(ap)+4))
	s = by
	Y = cc
	goto aq
aC:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	*(*int64)(unsafe.Add(a, uint32(au)+4)) = Y
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	goto g
ar:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aq = bF
	goto as
at:
	ar = ao
	goto au
av:
	as = bG
	goto aw
ax:
	at = as
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2367(m, s)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto aC
	}
	goto aA
aB:
	bM = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(bM)
	*(*int64)(unsafe.Add(a, uint32(s))) = Y
	goto g
af:
	bZ = 4
	*(*uint16)(unsafe.Add(a, uint32(C)+16)) = uint16(bZ)
	*(*int64)(unsafe.Add(a, uint32(C))) = l
	goto e
ag:
	av = W
	goto ah
ai:
	m.G0 = c - -64
	m.StepsLeft = b
	return P
}
func Fn2560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, aG, aH, aI, aJ, N, aK, aL, aM, O, P, c, aN, aO, aP, aQ int32
	var aR, aS, aT, f, aU, aV, d, e, aW, Q, aX, aY, n, o, R, aZ int32
	var an, ao, a0, a1, S, ap, T, a2, U, a3, a4, p, q, V, a5, aq int32
	var a6, a7, W, ar, X, a8, Y, a9, ba, r, s, Z, bb, bc, bd, aa int32
	var as, t, be, bf, bg, u, v, bh, bi, bj, ab, at, w, bk, bl, bm int32
	var x, y, bn, bo, bp, ac, au, ad, bq, av, br, aw, z, ax, l, bs int32
	var bt, k, bu, bv, bw, ay, bx, ae, az, A, by, bz, bA, B, C, bB int32
	var bC, bD, af, aA, D, bE, bF, bG, E, F, bH, bI, bJ, ag, aB, G int32
	var bK, bL, bM, H, I, bN, bO, bP, ah, aC, J, bQ, bR, bS, K, L int32
	var bT, bU, bV, ai, aD, aj, bW, aE, bX, ak, al, bY, bZ, g, h, i int32
	var j, b0, b1, b2, b3, b4, b5, am, b6, b7, b8 int32
	aF = m.G1
	if aF == 2 {
		goto c
	}
	O = l0
	P = l1
	c = l2
d:
	aN = m.G1
	if aN == 2 {
		goto e
	}
	f = 0
f:
	aU = m.G1
	if aU == 0 {
		goto g
	}
	d = O
	e = P
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	n = d
	o = e
	R = c
j:
	aZ = m.G1
	an = 0
	if base.B2i32(aZ == an)|base.B2i32(f == an) != 0 {
		goto k
	}
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	S = n
	ap = o
	T = R
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	p = S
	q = ap
	V = T
p:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	W = p
	ar = q
	X = V
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	r = W
	s = ar
	Z = X
v:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
x:
	bd = m.G1
	if bd == 0 {
		goto y
	}
	aa = r
	as = s
	t = Z
z:
	be = m.G1
	if be == 0 {
		goto A
	}
	u = aa
	v = as
B:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	bj = m.G1
	if bj == 0 {
		goto E
	}
	ab = u
	at = v
	w = t
F:
	bk = m.G1
	if bk == 0 {
		goto G
	}
	x = ab
	y = at
H:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	ac = x
	au = y
	ad = w
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	aw = au
	z = ad
N:
	ax = ac
	l = aw
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto P
	}
	k = ax
Q:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	bw = m.G1
	if bw == 0 {
		goto T
	}
	ay = l
U:
	bx = m.G1
	if bx == 0 {
		goto b
	}
	ae = k
	az = ay
	A = z
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	B = ae
	C = az
X:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
Z:
	bD = m.G1
	if bD == 0 {
		goto aa
	}
	af = B
	aA = C
	D = A
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	E = af
	F = aA
ad:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 7) != 0 {
		goto ae
	}
af:
	bJ = m.G1
	if bJ == 0 {
		goto ag
	}
	ag = E
	aB = F
	G = D
ah:
	bK = m.G1
	if bK == 0 {
		goto ai
	}
	H = ag
	I = aB
aj:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
al:
	bP = m.G1
	if bP == 0 {
		goto am
	}
	ah = H
	aC = I
	J = G
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
	K = ah
	L = aC
ap:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
ar:
	bV = m.G1
	if bV == 0 {
		goto as
	}
	ai = K
	aD = L
	aj = J
at:
	bW = m.G1
	if bW == 0 {
		goto au
	}
	ak = ai
	al = aD
av:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
b:
	m.StepsLeft = b
	return
c:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	aL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = aK
	P = aL
	c = aM
	goto d
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = j
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = i
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	m.StepsLeft = b
	return
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	f = aT
	goto f
g:
	aV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = aV
	e = P - 206
	goto h
i:
	switch e {
	case 0, 35, 36, 48, 50:
	default:
		goto b
	case 12, 13, 42, 44, 64, 75, 77, 80, 87, 91, 108:
		S = d
		ap = e
		T = c
		goto n
	case 17, 27, 28, 40, 43, 45, 49, 51, 58, 65, 74, 76, 107:
		W = d
		ar = e
		X = c
		goto t
	case 34, 41, 53, 54, 59:
		aa = d
		as = e
		t = c
		goto z
	case 37:
		ab = d
		at = e
		w = c
		goto F
	case 47, 103:
		ac = d
		au = e
		ad = c
		goto L
	case 60, 67:
		ae = d
		az = e
		A = c
		goto V
	case 70, 104, 105, 106, 109:
		af = d
		aA = e
		D = c
		goto ab
	case 83, 88:
		ag = d
		aB = e
		G = c
		goto ah
	case 85:
		ah = d
		aC = e
		J = c
		goto an
	case 111, 112, 113:
		ai = d
		aD = e
		aj = c
		goto at
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = base.B2i32(Q == 0)
	if Q == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	n = aY
	o = Q
	R = aX
	goto j
k:
	ao = 1
	m.StepsLeft = b - 1
	Fn2883(m, n, o, ao)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == ao {
		g = n
		h = o
		i = R
		j = 0
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return
o:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	a3 = base.B2i32(U == 0)
	if U == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	p = a4
	q = U
	V = a3
	goto p
q:
	m.StepsLeft = b - 1
	Fn2291(m, p, q)
	a = m.M
	b = m.StepsLeft
	aq = 1
	a6 = m.G1
	if a6 == aq {
		g = p
		h = q
		i = V
		j = aq
		goto a
	}
	goto r
s:
	m.StepsLeft = b
	return
u:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	a9 = base.B2i32(Y == 0)
	if Y == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	r = ba
	s = Y
	Z = a9
	goto v
w:
	m.StepsLeft = b - 1
	Fn2539(m, r, s)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = r
		h = s
		i = Z
		j = 2
		goto a
	}
	goto x
y:
	m.StepsLeft = b
	return
A:
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = bg
	v = bf
	goto B
C:
	m.StepsLeft = b - 1
	Fn2882(m, u, v)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = u
		h = v
		i = t
		j = 3
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return
G:
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	x = bm
	y = bl
	goto H
I:
	m.StepsLeft = b - 1
	Fn2886(m, x, y)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		g = x
		h = y
		i = w
		j = 4
		goto a
	}
	goto J
K:
	m.StepsLeft = b
	return
M:
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if av == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	aw = av
	z = br
	goto N
P:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+36))
	k = bt
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2884(m, z, l)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = k
		h = l
		i = z
		j = 5
		goto a
	}
	goto S
T:
	if k != 0 {
		ax = k
		l = k
		goto O
	}
	ay = k
	goto U
W:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = bA
	C = bz
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2292(m, B, C)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		g = B
		h = C
		i = A
		j = 6
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	bG = *(*int32)(unsafe.Add(a, uint32(af)))
	E = bG
	F = bF
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2884(m, E, F)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = E
		h = F
		i = D
		j = 7
		goto a
	}
	goto af
ag:
	m.StepsLeft = b
	return
ai:
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	bM = *(*int32)(unsafe.Add(a, uint32(ag)))
	H = bM
	I = bL
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2289(m, H, I)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = H
		h = I
		i = G
		j = 8
		goto a
	}
	goto al
am:
	m.StepsLeft = b
	return
ao:
	bR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	K = bS
	L = bR
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2292(m, K, L)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = K
		h = L
		i = J
		j = 9
		goto a
	}
	goto ar
as:
	m.StepsLeft = b
	return
au:
	aE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aE == 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = bX
	al = aE
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2291(m, ak, al)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		g = ak
		h = al
		i = aj
		j = 10
		goto a
	}
	goto b
	goto b
}
func Fn2823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bj, bk, bl, bm, bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, Q, J, R, K, aJ, aK, L, S, aL, aM, o, p int32
	var q, bB, bC, bD, bE, bF, bG, bH, l, bI, bJ, aN, T, aO, N, j int32
	var r, s, bK, aP, bL, aQ, bM, bN, U, bO, aR, aS, bP, aT, aU, V int32
	var W, bQ, bR, aV, bS, X, bT, aW, aX, aY, aj, bU, aZ, a0, e, Y int32
	var bV, ak, a1, al, am, an, n, bW, a2, a3, k, ao, a4, h, i, O int32
	var bX, bY, f, bZ, b0, b1, Z, b2, aa, b3, b4, b5, ab, b6, ap, a5 int32
	var aq, ar, b7, as, t, b8, b9, ca, u, cb, at, a6, a7, a8, a9, ba int32
	var ac, ad, au, av, aw, ax, cc, bb, ae, ay, af, az, aA, aB, aC, aD int32
	var cd, ce, cf, bc, cg, v, w, x, y, z, A, B, C, D, ch, ci int32
	var cj, ck, cl, cm, d, cn, co, cp int32
	var bd, cq, cr, be, ag, cs, E, P, aE, F, G, aF, ct, bf, bg, cu int64
	var aG, aH, bh, ah, ai, aI, bi, H, I int64
	g = 0
	bd = 0
	bj = m.G1
	if bj == 2 {
		goto d
	}
	Q = l0
	J = l1
	R = l2
	K = l3
	aJ = g
	aK = g
	L = g
	S = g
	be = bd
	aL = g
	aM = g
	o = g
	ag = bd
	p = g
	q = g
e:
	bB = m.G1
	if bB == 2 {
		goto f
	}
	l = g
g:
	bI = m.G1
	if bI == 0 {
		goto h
	}
	N = aJ
	j = aK
	E = be
	r = aL
	s = aM
i:
	bK = m.G1
	aP = 0
	if s&base.B2i32(bK == aP) == aP {
		goto j
	}
	aS = N
k:
	bP = m.G1
	if bP == 0 {
		goto l
	}
	V = aS
	W = S
	P = ag
m:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	X = L
o:
	bT = m.G1
	if X != 0 {
		goto p
	}
	aW = 1
q:
	if aW == 0 {
		a0 = V
		e = X
		Y = W
		F = P
		goto r
	}
	aX = V
	aY = X
	aj = W
	aE = P
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	a0 = aX
	e = aY
	Y = aj
	F = aE
r:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	al = a0
	am = j
	an = Y
	n = s
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	a2 = an
	a3 = o
	k = p
x:
	ao = al
	a4 = am
	h = a2
	G = E
	i = a3
	O = q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = m.G1
	if bX == 0 {
		goto z
	}
	f = a4
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	Z = ao
C:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	aa = Z
E:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
	ab = aa
G:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	bf = G
	a5 = O
I:
	aq = ab
	bg = bf
	ar = a5
J:
	b7 = m.G1
	if b7 == 0 {
		goto K
	}
	as = aq
	aG = bg
	t = ar
L:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 4) != 0 {
		goto M
	}
	u = as
N:
	cb = m.G1
	if cb == 0 {
		goto O
	}
	a8 = f
	a9 = h
	bh = aG
	ba = i
P:
	ac = u
	ad = a8
	au = a9
	ah = bh
	av = ba
	aw = k
	ax = t
b:
	cc = m.G1
	if ad != 0 {
		goto Q
	}
	bb = 1
R:
	if bb == 0 {
		bc = ac
		bi = ah
		goto S
	}
	ae = ac
	ay = ad
	af = e
	az = au
	ai = ah
	aA = n
	aB = av
	aI = F
	aC = aw
	aD = ax
c:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
U:
	cf = m.G1
	if cf == 0 {
		goto V
	}
W:
	bc = ae
	bi = ai
S:
	cg = m.G1
	if cg == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 68
	bn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = *(*int64)(unsafe.Add(a, uint32(c)+52))
	by = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = bo
	J = bA
	R = bp
	K = bq
	aJ = br
	aK = bs
	L = bt
	S = bu
	be = cq
	aL = bv
	aM = bw
	o = bx
	ag = cr
	p = by
	q = bz
	goto e
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = D
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = C
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 68
	m.StepsLeft = b
	return 0
f:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	l = bH
	goto g
h:
	bJ = m.G0
	aN = bJ - 16
	m.G0 = aN
	cs = *(*int64)(unsafe.Add(a, uint32(R)))
	T = 2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T < J {
		T = T << 1
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, _consts[18]))
	N = aO
	j = T
	E = cs
	r = aN
	s = base.B2i32(aO == 0)
	goto i
j:
	bL = m.G1
	aQ = 0
	if base.B2i32(bL == aQ)|base.B2i32(l == aQ) != 0 {
		goto Z
	}
	U = N
aa:
	bO = m.G1
	if U != 0 {
		goto ab
	}
	aR = 1
ac:
	if aR == 0 {
		aX = U
		aY = L
		aj = S
		aE = ag
		goto s
	}
	aS = U
	goto k
Z:
	m.StepsLeft = b - 1
	bM = m.T0[N].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		v = N
		w = j
		x = L
		y = S
		H = E
		z = s
		A = o
		I = ag
		B = p
		C = q
		D = 0
		goto a
	}
	U = bM
	goto aa
ab:
	aR = bO
	goto ac
l:
	aT = j * 60
	aU = aT + 16
	V = aT
	W = aU
	P = base.I64_extend_i32_u(aU)
	goto m
n:
	m.StepsLeft = b - 1
	bR = Fn2302(m, P)
	a = m.M
	b = m.StepsLeft
	aV = 1
	bS = m.G1
	if bS == aV {
		v = V
		w = j
		x = L
		y = W
		H = E
		z = s
		A = o
		I = P
		B = p
		C = q
		D = aV
		goto a
	}
	X = bR
	goto o
p:
	aW = bT
	goto q
t:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	ae = 7
	ay = j
	af = aZ
	az = aj
	ai = E
	aA = s
	aB = o
	aI = aE
	aC = p
	aD = q
	goto c
u:
	if Y != 0 {
		goto ad
	}
ae:
	ak = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak + j*56
	al = 0
	am = 1
	an = ak
	n = base.B2i32(J <= a1)
	goto v
ad:
	base.MemoryFill(m, e, int32(0), Y)
	goto ae
w:
	if n != 0 {
		ac = al
		ad = am
		au = an
		ah = E
		av = o
		aw = p
		ax = q
		goto b
	}
	a2 = 0
	a3 = 1
	k = Q + 48
	goto x
z:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = h + bY
	goto A
B:
	m.StepsLeft = b - 1
	b0 = Fn2904(m, Q, f, k, G)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		v = ao
		w = f
		x = e
		y = h
		H = G
		z = n
		A = i
		I = F
		B = k
		C = O
		D = 2
		goto a
	}
	Z = b0
	goto C
D:
	if Z != 0 {
		aq = Z
		bg = G
		ar = O
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	aa = r + 8
	goto E
F:
	m.StepsLeft = b - 1
	b4 = Fn2905(m, f, aa)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		v = aa
		w = f
		x = e
		y = h
		H = G
		z = n
		A = i
		I = F
		B = k
		C = O
		D = 3
		goto a
	}
	ab = b4
	goto G
H:
	ap = f + 8
	aF = *(*int64)(unsafe.Add(a, uint32(r)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = aF + ct
	if ab == 0 {
		as = ab
		aG = aF
		t = ap
		goto L
	}
	bf = aF
	a5 = ap
	goto I
K:
	cu = *(*int64)(unsafe.Add(a, uint32(f+8)))
	ae = aq
	ay = f
	af = e
	az = h
	ai = cu
	aA = n
	aB = i
	aI = F
	aC = k
	aD = ar
	goto c
M:
	m.StepsLeft = b - 1
	b9 = Fn2903(m, f)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		v = as
		w = f
		x = e
		y = h
		H = aG
		z = n
		A = i
		I = F
		B = k
		C = t
		D = 4
		goto a
	}
	u = b9
	goto N
O:
	aH = *(*int64)(unsafe.Add(a, uint32(t)))
	at = base.B2i32(u == 0)
	if J <= i {
		ac = u
		ad = at
		au = h
		ah = aH
		av = i
		aw = k
		ax = t
		goto b
	}
	a6 = h + 56
	a7 = i + 1
	if u == 0 {
		ao = u
		a4 = at
		h = a6
		G = aH
		i = a7
		O = t
		goto y
	}
	a8 = at
	a9 = a6
	bh = aH
	ba = a7
	goto P
Q:
	bb = cc
	goto R
T:
	m.StepsLeft = b - 1
	Fn2766(m, af)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		v = ae
		w = ay
		x = af
		y = az
		H = ai
		z = aA
		A = aB
		I = aI
		B = aC
		C = aD
		D = 5
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto W
X:
	*(*int64)(unsafe.Add(a, uint32(R))) = bi
	m.G0 = r + 16
	m.StepsLeft = b
	return bc
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, v, w, x, y, z, g, A, B, C, D, d, f, h, k, E int32
	var F, G, H, I, J, K, q, L, N, r, l, s, t, O, u, P int32
	var Q, R, S, c, T, U, V, W, j, X, n, o, Y, Z, aa, ab int32
	var ac, ad, ae, i, af, ag, ah int32
	var ai, b, aj, ak, al, am, an int64
	p = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	d = l0
	f = l1
	b = l2
	h = l3
	k = p
d:
	E = m.G1
	if E == 2 {
		goto e
	}
	q = p
f:
	L = m.G1
	N = m.G1
	if N != 0 {
		goto g
	}
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = r
	s = base.B2i32(uint64(base.I64_extend_i32_u(r)+b+9) <= uint64(aj))
h:
	if s != 0 {
		goto i
	}
	t = 1
j:
	if t != 0 {
		goto k
	}
l:
	R = m.G1
	if R == 0 {
		goto m
	}
n:
	m.StepsLeft = e
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 24
	z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = A
	f = B
	b = ai
	h = C
	k = D
	goto d
o:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 24
	m.StepsLeft = e
	return
e:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = K
	goto f
g:
	l = k
	s = k
	goto h
i:
	t = L
	goto j
k:
	O = m.G1
	u = 0
	if base.B2i32(O == u)|base.B2i32(q == u) != 0 {
		goto p
	}
q:
	Q = m.G1
	if Q == 0 {
		goto r
	}
	goto l
p:
	m.StepsLeft = e - 1
	Fn2978(m, d, f, b, h)
	a = m.M
	e = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto o
	}
	goto q
r:
	m.StepsLeft = e
	return
m:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	c = S + l
	if uint64(b) <= 11 {
		goto s
	}
	if uint64(b) <= 255 {
		goto t
	}
	if uint64(b) <= 65535 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b)
	al = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(al)
	am = int64(uint64(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(am)
	an = int64(uint64(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(an)
	W = f | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(W)
	j = 5
a:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = j + X
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if h == 0 {
		goto b
	}
	o = base.I32_wrap_i64(b)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o + n
	if o == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, n+Y, h, o)
b:
	goto n
s:
	T = base.I32_wrap_i64(b)<<4 | f
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	j = 1
	goto a
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b)
	U = f | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(U)
	j = 2
	goto a
u:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(b)
	ak = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ak)
	V = f | 208
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V)
	j = 3
	goto a
}
func Fn2978(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, Z, aa, ab, ac, ad, i, ae, af, ag, ah, ai, e, x, y, G int32
	var H, aj, ak, al, am, an, ao, ap, s, aq, I, J, ar, as, n, h int32
	var at, K, au, L, av, aw, z, ax, g, ay, az, aA, aB, aC, aD, N int32
	var aE, O, t, aF, aG, o, aH, aI, P, aJ, aK, aL, aM, aN, p, aO int32
	var aP, aQ, aR, f, j, q, A, aS, aT, aU, aV, aW, aX, aY, Q, aZ int32
	var a0, R, B, S, T, a1, U, a2, a3, a4, a5, d, a6, a7, a8, a9 int32
	var u, ba, C, D, bb, bc, bd, be, bf, bg, bh, r, bi, bj, bk, bl int32
	var E, F, bm, bn, bo, bp, bq, br, k, bs, bt, bu int32
	var bv, bw, v, V, bx, W, X, Y, l, by, bz, b, bA, bB, bC, bD int64
	var bE int64
	w = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	e = l0
	x = l1
	v = l2
	y = l3
	G = w
	V = 0
	H = w
h:
	aj = m.G1
	if aj == 2 {
		goto i
	}
	s = w
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	n = G
	l = V
	h = H
l:
	at = m.G1
	if n != 0 {
		goto m
	}
	K = 1
n:
	if K != 0 {
		goto o
	}
	g = n
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
r:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	O = g
t:
	t = O
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	o = t
a:
	aH = m.G1
	if aH == 0 {
		goto w
	}
x:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
z:
	m.StepsLeft = c
	return
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 36
	ad = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int64)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bw = *(*int64)(unsafe.Add(a, uint32(i)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = ae
	x = ai
	v = bv
	y = af
	G = ag
	V = bw
	H = ah
	goto h
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = F
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = h
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 36
	m.StepsLeft = c
	return
i:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	s = ap
	goto j
k:
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	W = bx + v
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I != 0 {
		goto A
	}
	J = 100
B:
	X = base.I64_extend_i32_u(J)
	if uint64(X) < uint64(W+9) {
		goto C
	}
	Y = X
D:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	n = as
	l = Y
	h = ar
	goto l
A:
	J = I << 1
	goto B
C:
	Y = W + 109
	goto D
m:
	K = at
	goto n
o:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(s == L) != 0 {
		goto E
	}
	z = n
F:
	ax = m.G1
	if ax == 0 {
		t = z
		goto u
	}
	g = z
	goto p
E:
	m.StepsLeft = c - 1
	av = Fn2318(m, h, l)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		E = n
		F = 0
		goto b
	}
	z = av
	goto F
q:
	az = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(az) <= uint32(g) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(aA) <= uint32(g) {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if uint32(g) < uint32(aB) {
		goto c
	}
	by = int64(*(*uint16)(unsafe.Add(a, uint32(h)+334)))
	if uint64(l) <= uint64(by) {
		o = g
		goto a
	}
c:
	goto r
G:
	if 129 <= uint64(l) {
		goto c
	}
	o = g
	goto a
s:
	m.StepsLeft = c - 1
	aD = Fn2319(m, h, g, l)
	a = m.M
	c = m.StepsLeft
	N = 1
	aE = m.G1
	if aE == N {
		E = g
		F = N
		goto b
	}
	O = aD
	goto t
v:
	if t != 0 {
		o = t
		goto a
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+35)) = uint8(aG)
	m.StepsLeft = c
	return
w:
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	goto x
y:
	P = 0
	aJ = m.G1
	if aJ == 2 {
		goto H
	}
	f = e
	j = x
	b = v
	q = y
	A = P
I:
	aS = m.G1
	if aS == 2 {
		goto J
	}
	Q = P
K:
	aZ = m.G1
	a0 = m.G1
	if a0 != 0 {
		goto L
	}
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(f)+8)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = R
	S = base.B2i32(uint64(base.I64_extend_i32_u(R)+b+9) <= uint64(bA))
M:
	if S != 0 {
		goto N
	}
	T = 1
O:
	if T != 0 {
		goto P
	}
Q:
	a4 = m.G1
	if a4 == 0 {
		goto R
	}
d:
	bl = m.G1
	if bl == 1 {
		E = o
		F = 2
		goto b
	}
	goto z
H:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = *(*int64)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+20))
	f = aO
	j = aP
	b = bz
	q = aQ
	A = aR
	goto I
S:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = B
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	goto d
J:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	Q = aY
	goto K
L:
	B = A
	S = A
	goto M
N:
	T = aZ
	goto O
P:
	a1 = m.G1
	U = 0
	if base.B2i32(a1 == U)|base.B2i32(Q == U) != 0 {
		goto T
	}
U:
	a3 = m.G1
	if a3 == 0 {
		goto d
	}
	goto Q
T:
	m.StepsLeft = c - 1
	Fn2978(m, f, j, b, q)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto S
	}
	goto U
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	d = a5 + B
	if uint64(b) <= 11 {
		goto V
	}
	if uint64(b) <= 255 {
		goto W
	}
	if uint64(b) <= 65535 {
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(b)
	bC = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bC)
	bD = int64(uint64(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bD)
	bE = int64(uint64(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bE)
	a9 = j | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a9)
	u = 5
e:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = u + ba
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	if q == 0 {
		goto f
	}
	D = base.I32_wrap_i64(b)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D + C
	if D == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, C+bb, q, D)
f:
	goto d
V:
	a6 = base.I32_wrap_i64(b)<<4 | j
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a6)
	u = 1
	goto e
W:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(b)
	a7 = j | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a7)
	u = 2
	goto e
X:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(b)
	bB = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bB)
	a8 = j | 208
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a8)
	u = 3
	goto e
}
func Fn2980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var k, aH, aI, aJ, aK, aL, e, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var c, n, b, P, Q, R, S, T, U, aV, aW, aX, aY, aZ, a0, a1 int32
	var V, a2, a3, x, y, a4, z, W, X, Y, Z, a5, A, B, a6, aa int32
	var a7, ab, C, D, E, ac, s, F, G, f, i, ad, H, a8, ae, l int32
	var I, a9, af, q, J, ba, ag, ah, bb, j, ai, bc, bd, be, bf, aj int32
	var bg, bh, t, bi, bj, bk, ak, al, K, L, u, bl, am, N, an, bm int32
	var O, ao, ap, r, aq, bn, ar, as, v, bo, d, bp, bq, w, br, bs int32
	var bt, bu, bv, bw, bx, at, au, av, aw, by, ax, bz, bA, bB, bC, bD int32
	var bE, bF, bG, g, bH, bI, bJ int32
	var ay, bK, bL, az, aA, aB, aC, o, aD, aE, aF, aG, p, bM int64
	k = 0
	ay = 0
	aH = m.G1
	if aH == 2 {
		goto f
	}
	c = l0
	n = l1
	b = l2
	P = k
	Q = k
	R = k
	S = k
	T = k
	az = ay
	aA = ay
	U = k
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	V = k
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	x = P
	y = S
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	s = x
	F = Q
	G = R
	f = y
	i = T
	ad = k
	H = U
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	l = G
	aC = az
	I = ad
	o = aA
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	q = s
	aE = aC
	J = I
q:
	ba = m.G1
	if ba == 0 {
		goto r
	}
	j = q
	p = aE
	ai = J
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
u:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(V == aj) != 0 {
		goto v
	}
	t = i
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	ak = j
	al = l
y:
	K = ak
	L = al
	u = t
c:
	bl = m.G1
	if bl == 0 {
		goto z
	}
A:
	am = K
	N = L
	an = u
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	r = am
	aq = N
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
F:
	v = r
a:
	bo = m.G1
	if bo == 0 {
		goto G
	}
H:
	d = v
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	au = c
K:
	av = au
	aw = f
L:
	by = m.G1
	if by == 0 {
		goto M
	}
	ax = av
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 52
	aL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bK = *(*int64)(unsafe.Add(a, uint32(e)+28))
	bL = *(*int64)(unsafe.Add(a, uint32(e)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c = aM
	n = aN
	b = aO
	P = aP
	Q = aU
	R = aQ
	S = aR
	T = aS
	az = bK
	aA = bL
	U = aT
	goto g
P:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 52
	m.StepsLeft = h
	return 0
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	V = a1
	goto i
j:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	x = a3
	y = 0
	goto k
l:
	if x != 0 {
		av = c
		aw = y
		goto L
	}
	z = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = W + n
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if uint32(Y) < 192 {
		A = z
		goto d
	}
	Z = int32(uint32(Y)>>4) - 12
	if 2 < uint32(Z) {
		A = -8
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[19])))
	A = a5
d:
	B = 0
	a6 = base.B2i32(uint32(b) < 12)
	if uint32(b) < 12 {
		C = B
		D = z
		E = B
		goto e
	}
	if uint32(b) < 256 {
		goto Q
	}
	a7 = base.B2i32(uint32(b) < 65536)
	if uint32(b) < 65536 {
		goto R
	}
	ab = 4
S:
	C = a7
	D = z
	E = ab
e:
	ac = E + A
	s = X
	F = C
	G = base.B2i32(ac == 0)
	f = ac
	i = W
	ad = a6
	H = D
	goto m
Q:
	aa = 1
	C = B
	D = aa
	E = aa
	goto e
R:
	ab = 2
	goto S
n:
	if G != 0 {
		d = s
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = base.I64_extend_i32_u(ae)
	l = ae
	aC = aB
	I = base.B2i32(f <= 0)
	o = aB + base.I64_extend_i32_s(f)
	goto o
p:
	if I != 0 {
		r = s
		aq = l
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = base.I64_extend_i32_u(af)
	q = af
	aE = aD
	J = base.B2i32(uint64(o) <= uint64(aD))
	goto q
r:
	if J != 0 {
		am = q
		N = l
		an = i
		goto B
	}
	if q != 0 {
		goto T
	}
	ag = 100
U:
	aF = base.I64_extend_i32_u(ag)
	if uint64(aF) < uint64(o) {
		goto V
	}
	aG = aF
W:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)+380))
	j = ah
	p = aG
	ai = base.B2i32(uint32(bb) <= uint32(i))
	goto s
T:
	ag = q << 1
	goto U
V:
	aG = o + 100
	goto W
t:
	if ai != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+372))
	if uint32(bd) <= uint32(i) {
		goto X
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)+376))
	if uint32(i) < uint32(be) {
		goto b
	}
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(j)+334)))
	if uint64(p) <= uint64(bM) {
		K = j
		L = l
		u = i
		goto c
	}
b:
	goto u
X:
	if 129 <= uint64(p) {
		goto b
	}
	K = j
	L = l
	u = i
	goto c
v:
	m.StepsLeft = h - 1
	bg = Fn2319(m, j, i, p)
	a = m.M
	h = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto P
	}
	t = bg
	goto w
x:
	bj = base.B2i32(t == 0)
	if t == 0 {
		ax = c
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = bj
	al = bk
	goto y
z:
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(p)
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto A
C:
	O = n + an
	ao = N + (n ^ -1)
	if ao == 0 {
		v = O
		goto a
	}
	ap = O + 1
	base.MemoryCopy(m, f+ap, ap, ao)
	v = O
	goto a
E:
	ar = aq + (f + (n ^ -1))
	if ar == 0 {
		v = r
		goto a
	}
	as = 1
	base.MemoryCopy(m, r+as, r-f+as, ar)
	goto F
G:
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(o)
	goto H
J:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = bq & 15
	if uint32(b) <= 11 {
		goto Y
	}
	if H != 0 {
		goto Z
	}
	if F != 0 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(b)
	bv = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bv)
	bw = int32(uint32(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bw)
	bx = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bx)
	at = w | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(at)
	au = at
	goto K
Y:
	br = b<<4 | w
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(br)
	m.StepsLeft = h
	return f
Z:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(b)
	bs = w | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bs)
	m.StepsLeft = h
	return f
aa:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(b)
	bt = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bt)
	bu = w | 208
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bu)
	m.StepsLeft = h
	return f
M:
	m.StepsLeft = h
	return aw
O:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+35)) = uint8(bA)
	m.StepsLeft = h
	return 0
}
func Fn3003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ax, ay, az, aA, aB, l, aC, aD, aE, aF, aG, d, v, q, W int32
	var X, aH, aI, aJ, aK, aL, aM, aN, f, aO, Y, Z, aP, n, w, x int32
	var aQ, aa, aR, aS, c, aT, N, O, aU, ab, y, z, r, ac, ad, aV int32
	var ae, af, ag, aW, ah, aX, A, B, aY, ai, aZ, aj, ak, P, a0, a1 int32
	var al, a2, s, a3, am, an, o, ao, a4, C, a5, a6, a7, D, a8, a9 int32
	var ba, E, bb, ap, t, bc, aq, F, e, bd, be, bf, bg, bh, bi, ar int32
	var as, Q, bj, bk, bl, R, bm, bn, G, bo, bp, H, bq, br, bs, S int32
	var bt, bu, bv, bw, bx, at, au, av, T, by, bz, I, bA, bB, bC, J int32
	var u, K, bD, U, bE, bF, g, h, i, j, k, bG, bH, bI, bJ, bK int32
	var bL, p, bM, bN, bO int32
	var bP, aw, V int64
	_, _, _ = bu, bw, bE
	L = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	d = l0
	v = l1
	q = l2
	W = L
	X = L
	aw = 0
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	f = L
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	n = q
	w = W
	x = X
	V = aw
j:
	aQ = m.G1
	aa = 0
	if base.B2i32(aQ == aa)|base.B2i32(f == aa) != 0 {
		goto k
	}
	c = w
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	A = n
	B = x
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	P = A
p:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	s = P
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	an = B
t:
	o = s
	ao = an
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	D = ao
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	E = D
y:
	bb = m.G1
	if bb|E == 0 {
		J = d
		u = o
		K = E
		goto c
	}
	ap = o
	t = E
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	F = d
	e = ap
B:
	bd = m.G1
	if bd == 0 {
		goto C
	}
	Q = F
D:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	R = Q
d:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	G = R
I:
	bo = m.G1
	if bo == 0 {
		goto J
	}
	H = G
K:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	S = e
M:
	bt = m.G1
	if bt == 0 {
		goto N
	}
	au = H
O:
	av = au
	T = S
P:
	by = m.G1
	if by == 0 {
		goto Q
	}
	I = av
R:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	J = I
	u = T
	K = t
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
b:
	m.StepsLeft = b
	return
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bP = *(*int64)(unsafe.Add(a, uint32(l)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aC
	v = aG
	q = aD
	W = aE
	X = aF
	aw = bP
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = k
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = V
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 28
	m.StepsLeft = b
	return
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	f = aN
	goto h
i:
	if q == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if Y == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Z
	w = aP
	x = Y
	V = base.I64_extend_i32_u(Z) + 1
	goto j
k:
	m.StepsLeft = b - 1
	aR = Fn2318(m, w, V)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		g = d
		h = n
		i = w
		j = x
		k = 0
		goto a
	}
	c = aR
	goto l
m:
	if c == 0 {
		goto b
	}
	if n != 0 {
		goto W
	}
X:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[20]))))
	ab = base.B2i32(N <= aU)
	if ab == N {
		goto Y
	}
	ah = ab
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = aX
	B = ah
	goto n
W:
	base.MemoryCopy(m, c, x, n)
	goto X
Y:
	if O == 91 {
		goto aa
	}
	y = O
ab:
	z = 1
	r = c
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z+c))))
	if y == ac {
		goto ad
	}
	ae = z
	af = ac
ae:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(af)
	ag = 1
	z = ae + ag
	r = r + ag
	goto ac
aa:
	y = 93
	goto ab
af:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aW)
	ah = r
	goto Z
ad:
	ad = z + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+ad))))
	if aV != y {
		goto af
	}
	ae = ad
	af = y
	goto ae
o:
	if A != 0 {
		o = A
		ao = B
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ai == 0 {
		goto ag
	}
	ak = ai
ah:
	P = ak
	goto p
ag:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	aj = aZ | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(aj)
	ak = aj
	goto ah
q:
	m.StepsLeft = b - 1
	a1 = Fn2518(m, d)
	a = m.M
	b = m.StepsLeft
	al = 1
	a2 = m.G1
	if a2 == al {
		g = d
		h = P
		i = c
		j = B
		k = al
		goto a
	}
	s = a1
	goto r
s:
	am = base.B2i32(s == 0)
	if s == 0 {
		ap = s
		t = am
		goto z
	}
	an = am
	goto t
v:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+388))
	if a5 == 0 {
		J = d
		u = o
		K = C
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+201)))
	if a6 != 0 {
		J = d
		u = o
		K = C
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[21])))
	D = a7
	goto w
x:
	m.StepsLeft = b - 1
	a9 = Fn3099(m, d, 32, D, c, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		g = d
		h = o
		i = c
		j = D
		k = 2
		goto a
	}
	E = a9
	goto y
A:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	F = base.B2i32(aq == 0)
	e = aq
	goto B
C:
	if F != 0 {
		R = F
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(be) <= uint32(c) {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(bf) <= uint32(c) {
		goto aj
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if !(uint32(c) < uint32(bh)) {
		bi = *(*int32)(unsafe.Add(a, uint32(e)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = bi
		*(*int32)(unsafe.Add(a, uint32(e)+360)) = c
		m.StepsLeft = b
		return
	}
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+552))
	as = base.B2i32(ar == 0)
	if ar == 0 {
		R = as
		goto d
	}
	Q = as
	goto D
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	*(*int32)(unsafe.Add(a, uint32(e)+368)) = c
	m.StepsLeft = b
	return
E:
	m.StepsLeft = b - 1
	Fn2290(m, e, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		g = Q
		h = e
		i = c
		j = t
		k = 3
		goto a
	}
	goto F
G:
	m.StepsLeft = b
	return
H:
	bn = *(*int32)(unsafe.Add(a, _consts[22]))
	G = base.B2i32(bn == 0)
	goto I
J:
	if G != 0 {
		av = G
		T = e
		goto P
	}
	bp = *(*int32)(unsafe.Add(a, _consts[23]))
	H = bp
	goto K
L:
	m.StepsLeft = b - 1
	br = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		g = H
		h = e
		i = c
		j = t
		k = 4
		goto a
	}
	S = br
	goto M
N:
	bu = 28492568
	bv = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = bv - S
	bw = 28492604
	bx = *(*int32)(unsafe.Add(a, _consts[25]))
	at = bx - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = at
	au = at
	goto O
Q:
	bz = *(*int32)(unsafe.Add(a, _consts[26]))
	I = bz
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = I
		h = T
		i = c
		j = t
		k = 5
		goto a
	}
	goto T
U:
	m.StepsLeft = b
	return
V:
	U = 0
	m.StepsLeft = b - 1
	bE = Fn3096(m, u, U, v, U, U, c, -7)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		g = J
		h = u
		i = c
		j = K
		k = 6
		goto a
	}
	goto b
	goto b
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a7, a8, a9, ba, bb, n, bc, bd, be, bf, bg, bh, bi, S, f int32
	var T, ao, ap, aq, ar, bj, bk, bl, bm, bn, bo, bp, k, bq, as, at int32
	var d, c, au, av, U, V, br, bs, aw, bt, ax, bu, ay, G, H, bv int32
	var z, az, bw, bx, by, bz, bA, bB, bC, aA, bD, e, W, g, h, bE int32
	var aB, aC, bF, bG, bH, bI, bJ, aD, bK, A, bL, bM, bN, bO, bP, bQ int32
	var bR, X, bS, bT, aE, aF, bU, aG, bV, bW, Y, bX, Z, bY, bZ, aH int32
	var b0, aI, I, b1, aJ, aK, aL, b2, b3, b4, b5, b6, b7, aM, b8, b9 int32
	var ca, aN, cb, l, cc, cd, ce, aO, cf, cg, ch, ci, cj, aP, ck, cl int32
	var J, aQ, cm, cn, co, cp, cq, cr, cs, aR, ct, cu, o, cv, K, cw int32
	var aS, cx, cy, cz, cA, cB, cC, cD, cE, cF, aT, cG, cH, cI, aU, cJ int32
	var cK, cL, cM, cN, aV, cO, cP, cQ, cR, L, y, cS, cT, cU, aa, cV int32
	var N, cW, cX, O, cY, cZ, c0, ab, c1, ac, c2, c3, c4, c5, aW, c6 int32
	var ad, c7, B, ae, c8, af, c9, da, db, dc, dd, aX, de, df, ag, aY int32
	var dg, dh, di, dj, dk, dl, dm, aZ, dn, do, a0, dp, i, a1, dq, dr int32
	var a2, ds, dt, du, dv, dw, dx, dy, dz, dA, a3, dB, dC, dD, dE, dF int32
	var E, P, a4, ah, ai, aj, dG, dH, dI, ak, Q, dJ, dK, dL, a5, dM int32
	var p, q, r, s, t, u, v, dN, dO, dP, dQ, dR, dS, w, dT, dU int32
	var dV int32
	var dW, a6, al, j, dX, F, am, C, R, an, x int64
	_, _ = cx, ds
	D = 0
	a7 = m.G1
	if a7 == 2 {
		goto i
	}
	S = l0
	f = l1
	T = l2
	ao = D
	ap = D
	aq = D
	ar = D
	a6 = 0
j:
	bj = m.G1
	if bj == 2 {
		goto k
	}
	k = D
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	at = ao
n:
	d = S
	c = T
	au = at
	av = ap
	U = aq
	V = ar
	al = a6
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = m.G1
	if br == 0 {
		goto p
	}
	G = au
	H = av
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	e = G
	W = H
	g = U
	h = V
	j = al
s:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(k == aB) != 0 {
		goto t
	}
	l = W
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
w:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	L = c
	y = l
C:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	aa = L
E:
	cV = m.G1
	if cV == 0 {
		goto F
	}
	N = aa
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	O = N
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
	ab = O
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
M:
	ac = ab
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
P:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
	aW = d
R:
	c6 = m.G1
	if c6 == 0 {
		goto S
	}
	B = aW
	ae = ac
T:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(k == 6) != 0 {
		goto U
	}
V:
	dF = m.G1
	if dF == 0 {
		goto W
	}
	E = B
	P = ae
	a4 = e
	ah = y
	ai = g
	aj = h
	an = j
X:
	dG = m.G1
	if dG == 0 {
		goto Y
	}
	ak = P
	Q = a4
Z:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 7) != 0 {
		goto aa
	}
ab:
	dL = m.G1
	if dL == 0 {
		goto ac
	}
a:
	m.StepsLeft = b
	return
i:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 36
	bb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dW = *(*int64)(unsafe.Add(a, uint32(n)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = bc
	f = bi
	T = bd
	ao = be
	ap = bf
	aq = bg
	ar = bh
	a6 = dW
	goto j
b:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = v
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = x
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 36
	m.StepsLeft = b
	return
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	k = bp
	goto l
m:
	if T == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if as != 0 {
		goto a
	}
	at = as
	goto n
p:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bs&3 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aw == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 63 < bt {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if ax != 0 {
		goto ad
	}
ae:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = ay
	H = base.B2i32(ay == 44)
	goto q
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if bu != 0 {
		goto a
	}
	goto ae
r:
	if H != 0 {
		E = d
		P = c
		a4 = G
		ah = H
		ai = U
		aj = V
		an = al
		goto X
	}
	if G != 20 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(z)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(az)))
	if bw != 1 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bx&8 != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(az)+21)))
	if by&4 != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aA = bC<<2 + 8
	bD = *(*int32)(unsafe.Add(a, uint32(z)+28))
	e = z
	W = aA
	g = bD
	h = bB
	j = base.I64_extend_i32_u(aA)
	goto s
t:
	aC = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	A = h
	F = j
ag:
	bL = m.G1
	if bL == 2 {
		goto ah
	}
	X = aC
ai:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto aj
	}
	aE = base.B2i32(A == 0)
ak:
	if aE != 0 {
		goto al
	}
	aF = 1
am:
	if aF != 0 {
		goto an
	}
	Z = A
ao:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(X == 1) != 0 {
		goto ap
	}
	aI = Z
aq:
	I = aI
ar:
	b1 = m.G1
	if b1 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = m.G1
	if cb == 1 {
		p = d
		q = c
		r = e
		s = W
		t = g
		u = h
		x = j
		v = 0
		goto b
	}
	l = aN
	goto u
af:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(aD)))
	dX = *(*int64)(unsafe.Add(a, uint32(aD)+4))
	A = bK
	F = dX
	goto ag
d:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aL
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aK
	*(*int64)(unsafe.Add(a, uint32(aM)+4)) = F
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	aN = 0
	goto c
ah:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	X = bR
	goto ai
aj:
	aE = aC
	goto ak
al:
	aF = bS
	goto am
an:
	bU = m.G1
	aG = 0
	if base.B2i32(bU == aG)|base.B2i32(X == aG) != 0 {
		goto at
	}
	Y = A
au:
	bX = m.G1
	if bX == 0 {
		I = Y
		goto ar
	}
	Z = Y
	goto ao
at:
	m.StepsLeft = b - 1
	bV = Fn2318(m, A, F)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aK = A
		aL = 0
		goto d
	}
	Y = bV
	goto au
ap:
	m.StepsLeft = b - 1
	bZ = Fn2302(m, F)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b0 = m.G1
	if b0 == aH {
		aK = Z
		aL = aH
		goto d
	}
	aI = bZ
	goto aq
as:
	if I == 0 {
		goto e
	}
	aJ = base.I32_wrap_i64(F)
	if aJ == 0 {
		goto e
	}
	base.MemoryFill(m, I, int32(0), aJ)
e:
	aN = I
	goto c
v:
	if l == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(l))) = cd + 1
	goto w
x:
	aO = 0
	cf = m.G1
	if cf == 2 {
		goto av
	}
	J = e
	aQ = aO
aw:
	cm = m.G1
	if cm == 2 {
		goto ax
	}
	aR = aO
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	K = aQ
aA:
	cw = m.G1
	aS = 0
	if base.B2i32(cw == aS)|base.B2i32(aR == aS) != 0 {
		goto aB
	}
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
f:
	aU = 1
	cJ = m.G1
	if cJ == aU {
		p = d
		q = c
		r = e
		s = l
		t = g
		u = h
		x = j
		v = aU
		goto b
	}
	goto y
av:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	cl = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	J = ck
	aQ = cl
	goto aw
aE:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = K
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	goto f
ax:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aR = cs
	goto ay
az:
	cu = m.G0
	o = cu - 32
	m.G0 = o
	cv = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.StepsLeft = b - 1
	Fn3435(m, d, l, cv, -1)
	a = m.M
	b = m.StepsLeft
	am = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(o))) = am
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1495
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1529
	K = o
	goto aA
aB:
	m.StepsLeft = b - 1
	cx = Fn2928(m, K, J)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aE
	}
	goto aC
aD:
	m.G0 = K + 32
	goto f
z:
	m.StepsLeft = b - 1
	Fn2320(m, h, l)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		p = d
		q = c
		r = e
		s = l
		t = g
		u = h
		x = j
		v = 2
		goto b
	}
	goto A
B:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2048
	cN = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cN)
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+23)))
	cP = cO | 4
	*(*uint8)(unsafe.Add(a, uint32(aV)+23)) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	L = cR
	y = cQ
	goto C
D:
	m.StepsLeft = b - 1
	cT = Fn3040(m, d, L, y)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		p = d
		q = L
		r = e
		s = y
		t = g
		u = h
		x = j
		v = 3
		goto b
	}
	aa = cT
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	N = base.B2i32(g == 0)
	goto G
H:
	if N != 0 {
		ac = N
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	O = cX
	goto I
J:
	m.StepsLeft = b - 1
	cZ = Fn3008(m, d, 44, O, g)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		p = d
		q = O
		r = e
		s = y
		t = g
		u = h
		x = j
		v = 4
		goto b
	}
	ab = cZ
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	goto P
Q:
	m.StepsLeft = b - 1
	c4 = Fn3150(m, d, 1509, e)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		p = d
		q = ac
		r = e
		s = y
		t = g
		u = h
		x = j
		v = 5
		goto b
	}
	aW = c4
	goto R
S:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = c7*48 + ad - 40
	ae = ad
	goto T
U:
	af = 0
	c9 = m.G1
	if c9 == 2 {
		goto aF
	}
	ag = f
	aY = af
aG:
	dg = m.G1
	if dg == 2 {
		goto aH
	}
	aZ = af
aI:
	dn = m.G1
	if dn == 0 {
		goto aJ
	}
	i = aY
	a1 = af
aK:
	dq = m.G1
	if dq == 0 {
		goto aL
	}
aM:
	dr = m.G1
	a2 = 0
	if base.B2i32(dr == a2)|base.B2i32(aZ == a2) != 0 {
		goto aN
	}
g:
	du = m.G1
	if du == 0 {
		goto aO
	}
h:
	dE = m.G1
	if dE == 1 {
		p = B
		q = ae
		r = e
		s = y
		t = g
		u = h
		x = j
		v = 6
		goto b
	}
	goto V
aF:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aX)))
	df = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ag = de
	aY = df
	goto aG
aP:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ag
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = i
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	goto h
aH:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aZ = dm
	goto aI
aJ:
	do = m.G0
	a0 = do - 32
	m.G0 = a0
	dp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	i = a0
	a1 = base.B2i32(dp == 0)
	goto aK
aL:
	if a1 != 0 {
		goto g
	}
	R = 0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1495
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1530
	goto aM
aN:
	m.StepsLeft = b - 1
	ds = Fn2928(m, i, ag)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aP
	}
	goto g
aO:
	m.G0 = i + 32
	goto h
W:
	m.StepsLeft = b
	return
Y:
	dH = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ak = dI
	Q = dH
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3171(m, E, f, ak)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		p = E
		q = ak
		r = Q
		s = ah
		t = ai
		u = aj
		x = an
		v = 7
		goto b
	}
	goto ab
ac:
	if Q == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+40))
	dM = base.B2i32(a5 == 0)
	if a5 == 0 {
		d = E
		c = Q
		au = dM
		av = ah
		U = ai
		V = aj
		al = an
		goto o
	}
	goto a
	goto a
}
func Fn3193(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, bj, bk, bl, bm, bn, d, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, o, g, at, au, av, aw, ax, ay, az, aA, aB, bz, bA, bB int32
	var bC, bD, bE, bF, B, bG, bH, aC, bI, aD, bJ, ab, b, ac, bK, aE int32
	var aF, aG, ad, C, D, E, F, aH, bL, bM, aI, aJ, G, i, j, bN int32
	var H, bO, aK, aL, aM, p, ae, aN, I, aO, bP, aP, af, J, q, bQ int32
	var K, bR, aQ, bS, bT, aR, bU, bV, aS, r, bW, aT, L, aU, aV, aW int32
	var aX, ag, s, k, l, n, bX, aY, N, O, bY, h, bZ, P, b0, aZ int32
	var Q, a0, a1, t, ah, a2, R, a3, b1, a4, ai, S, u, b2, T, b3 int32
	var b4, a5, b5, a6, b6, b7, a7, v, b8, a8, U, a9, ba, bb, bc, V int32
	var w, x, y, z, A, b9, ca, W, cb, cc, X, Y, cd, Z, aa, ce int32
	var cf, cg, bd, aj, ak, ch, al, be, bf, bg, ci, cj, bh, bi, ck, am int32
	var an, ao, ap, aq, ar, as, cl, cm, cn, co, cp, cq, e, cr, cs, ct int32
	f = 0
	bj = m.G1
	if bj == 2 {
		goto e
	}
	o = l0
	g = l1
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
f:
	bz = m.G1
	if bz == 2 {
		goto g
	}
	B = f
h:
	bG = m.G1
	if bG == 0 {
		goto i
	}
	ab = at
	b = au
	ac = av
j:
	bK = m.G1
	if bK == 0 {
		goto k
	}
	aE = aA
l:
	aF = ab
	aG = ac
	ad = aw
	C = ax
	D = ay
	E = az
	F = aE
	aH = aB
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bL = m.G1
	if bL == 0 {
		goto n
	}
	G = aF
	i = aG
	j = aH
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	aK = G
	aL = ad
	aM = D
q:
	p = aK
	ae = aL
	aN = C
	I = aM
	aO = E
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bP = m.G1
	if bP == 0 {
		goto s
	}
	J = aN
	q = aO
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	K = ae
v:
	bR = m.G1
	aQ = 0
	if base.B2i32(bR == aQ)|base.B2i32(B == aQ) != 0 {
		goto w
	}
	aR = K
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	aS = aR
z:
	r = aS
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	aV = p
	aW = J
	aX = I
C:
	ag = aV
	s = r
	k = aW
	l = aX
	n = q
c:
	bX = m.G1
	if bX == 0 {
		goto D
	}
	N = ag
	O = i
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	aZ = N
	Q = O
	a0 = s
	a1 = l
G:
	t = aZ
	ah = a0
	a2 = k
	R = a1
	a3 = n
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	S = a2
	u = a3
J:
	b2 = m.G1
	if b2 == 0 {
		goto K
	}
	T = ah
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(B == 1) != 0 {
		goto M
	}
	a6 = T
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	a7 = a6
P:
	v = a7
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	ba = t
	bb = S
	bc = R
S:
	V = ba
	w = Q
	x = v
	y = bb
	z = bc
	A = u
a:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	W = V
U:
	cb = m.G1
	if cb == 0 {
		goto V
	}
	Z = W
	aa = w
W:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(B == 2) != 0 {
		goto X
	}
	bd = Z
Y:
	aj = bd
	ak = aa
d:
	ch = m.G1
	if ch == 0 {
		goto Z
	}
	bg = aj
aa:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
	bh = bg
ac:
	bi = bh
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
af:
	m.StepsLeft = c
	return
e:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 44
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
	bw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+40))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = bo
	g = by
	at = bp
	au = bq
	av = br
	aw = bs
	ax = bt
	ay = bu
	az = bv
	aA = bw
	aB = bx
	goto f
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = as
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = j
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 44
	m.StepsLeft = c
	return
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	B = bF
	goto h
i:
	bH = m.G0
	aC = bH - 32
	m.G0 = aC
	bI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aD = bI | 131072
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aD
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+40))
	ab = aD
	b = aC
	ac = base.B2i32(bJ <= 0)
	goto j
k:
	if ac != 0 {
		bi = ab
		goto ad
	}
	aE = 0
	goto l
n:
	bM = *(*int32)(unsafe.Add(a, uint32(o)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(bM+F*24)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	G = base.B2i32(aJ == 0)
	i = aJ
	j = aI
	goto o
p:
	if G != 0 {
		ag = G
		s = ad
		k = C
		l = D
		n = E
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = base.B2i32(H <= 0)
	if H <= 0 {
		ag = bO
		s = H
		k = C
		l = D
		n = E
		goto c
	}
	aK = i + 8
	aL = H
	aM = 0
	goto q
s:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1497
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1498
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	J = aP
	q = base.B2i32(aP == af)
	goto t
u:
	if q != 0 {
		r = ae
		goto A
	}
	K = b + 4
	goto v
w:
	m.StepsLeft = c - 1
	bS = Fn2517(m, K, J)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		am = p
		an = i
		ao = K
		ap = J
		aq = I
		ar = q
		as = 0
		goto b
	}
	aR = bS
	goto x
y:
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = bV
	goto z
B:
	aT = p + 16
	L = I + 1
	aU = base.B2i32(L < r)
	if L < r {
		p = aT
		ae = r
		aN = aU
		I = L
		aO = q
		goto r
	}
	aV = aT
	aW = aU
	aX = L
	goto C
D:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = aY
	O = base.B2i32(aY == 0)
	goto E
F:
	if O != 0 {
		V = N
		w = O
		x = s
		y = k
		z = l
		A = n
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bZ = base.B2i32(h == 0)
	if h == 0 {
		V = bZ
		w = h
		x = s
		y = k
		z = l
		A = n
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	b0 = base.B2i32(P <= 0)
	if P <= 0 {
		V = b0
		w = h
		x = P
		y = k
		z = l
		A = n
		goto a
	}
	aZ = h + 8
	Q = h
	a0 = P
	a1 = 0
	goto G
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1497
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1498
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	S = a4
	u = base.B2i32(a4 == ai)
	goto J
K:
	if u != 0 {
		v = ah
		goto Q
	}
	T = b + 4
	goto L
M:
	m.StepsLeft = c - 1
	b4 = Fn2517(m, T, S)
	a = m.M
	c = m.StepsLeft
	a5 = 1
	b5 = m.G1
	if b5 == a5 {
		am = t
		an = Q
		ao = T
		ap = S
		aq = R
		ar = u
		as = a5
		goto b
	}
	a6 = b4
	goto N
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a7 = b7
	goto P
R:
	a8 = t + 16
	U = R + 1
	a9 = base.B2i32(U < v)
	if U < v {
		t = a8
		ah = v
		a2 = a9
		R = U
		a3 = u
		goto H
	}
	ba = a8
	bb = a9
	bc = U
	goto S
T:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	W = base.B2i32(ca&1 == 0)
	goto U
V:
	if W != 0 {
		aj = W
		ak = w
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+44))
	X = *(*int32)(unsafe.Add(a, uint32(cc)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1497
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1498
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	cd = base.B2i32(X == Y)
	if X == Y {
		aj = X
		ak = cd
		goto d
	}
	Z = X
	aa = b + 4
	goto W
X:
	m.StepsLeft = c - 1
	cf = Fn2517(m, aa, Z)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		am = Z
		an = aa
		ao = x
		ap = y
		aq = z
		ar = A
		as = 2
		goto b
	}
	bd = cf
	goto Y
Z:
	al = F + 1
	be = *(*int32)(unsafe.Add(a, uint32(o)+40))
	bf = base.B2i32(al < be)
	if al < be {
		aF = bf
		aG = ak
		ad = x
		C = y
		D = z
		E = A
		F = al
		aH = j
		goto m
	}
	bg = bf
	goto aa
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = cj
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bi & -131073
	m.G0 = b + 32
	goto af
}
func Fn3281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aW, aX, aY, aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, b, n, C, U, ag, ah, ai, aj, ak, al, bb, bc, bd, be, bf int32
	var bg, bh, u, bi, am, V, an, ao, k, d, D, E, o, p, q, bj int32
	var ap, F, v, bk, aq, ar, as, at, bl, w, G, g, l, h, bm, au int32
	var bn, av, W, bo, bp, X, bq, H, br, bs, i, x, aw, ax, y, bt int32
	var bu, ay, bv, az, aA, bw, z, I, bx, aB, by, bz, aC, aD, aE, aF int32
	var J, bA, aG, bB, aH, bC, K, r, s, A, bD, aI, bE, bF, bG, Y int32
	var bH, L, bI, aJ, t, aK, aL, aM, Z, aa, ab, ac, ad, bJ, ae, aN int32
	var aO, aP, aQ, bK, bL, aR, bM, N, aS, aT, bN, bO, bP, aU, bQ, af int32
	var bR, bS, B, aV, bT, O, P, Q, R, S, T, bU, bV, bW, bX, bY int32
	var bZ, f, b0, b1, b2 int32
	j = 0
	aW = m.G1
	if aW == 2 {
		goto d
	}
	b = l0
	n = l1
	C = l2
	U = l3
	ag = j
	ah = j
	ai = j
	aj = j
	ak = j
	al = j
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	u = j
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	an = U
	ao = ag
	k = ai
i:
	d = an
	D = ao
	E = ah
	o = aj
	p = ak
	q = al
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bj = m.G1
	if bj == 0 {
		goto j
	}
	F = D
	v = E
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	w = F
	G = v
	g = o
	l = p
	h = q
m:
	bm = m.G1
	if w != 0 {
		goto n
	}
	au = 1
o:
	if au != 0 {
		goto p
	}
	H = G
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	aw = w
s:
	ax = aw
	y = H
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	z = ax
	I = y
v:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	aC = z
	aD = I
	aE = g
	aF = l
	J = h
z:
	bA = m.G1
	if bA == 0 {
		goto A
	}
	K = aC
	r = aD
	s = aE
	A = aF
B:
	bD = m.G1
	if A != 0 {
		goto C
	}
	aI = 1
D:
	if aI != 0 {
		goto E
	}
	L = K
F:
	bI = m.G1
	if bI == 0 {
		goto G
	}
	aL = L
	aM = A
H:
	Z = aL
	aa = r
	ab = s
	ac = aM
	ad = J
I:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	ae = Z
	aN = aa
	aO = ab
	aP = ac
	aQ = ad
K:
	bK = m.G1
	bL = m.G1
	if bL != 0 {
		goto L
	}
	if ae != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	N = aR
	aS = base.B2i32(aR < bM)
M:
	if aS != 0 {
		goto N
	}
	aT = 1
O:
	if aT != 0 {
		goto P
	}
	af = b
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
a:
	bT = m.G1
	if bT == 0 {
		goto S
	}
T:
	m.StepsLeft = c
	return
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 40
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = a1
	n = ba
	C = a2
	U = a3
	ag = a4
	ah = a5
	ai = a6
	aj = a7
	ak = a8
	al = a9
	goto e
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = T
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = S
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 40
	m.StepsLeft = c
	return
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	u = bh
	goto g
h:
	am = m.G0
	V = am - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = U
	an = 0
	ao = am
	k = V
	goto i
j:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(C+d))))
	F = ap
	v = ap - 105
	goto k
l:
	switch v {
	case 0:
		aC = F
		aD = v
		aE = o
		aF = p
		J = q
		goto z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto a
	case 10:
	default:
		ae = F
		aN = v
		aO = o
		aP = p
		aQ = q
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aq + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		goto U
	}
	as = 76
V:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	w = base.B2i32(at < bl)
	G = at
	g = as
	l = ar
	h = n + d
	goto m
U:
	as = 118
	goto V
n:
	au = bm
	goto o
p:
	bn = m.G1
	av = 0
	if base.B2i32(bn == av)|base.B2i32(u == av) != 0 {
		goto W
	}
	X = G
X:
	bq = m.G1
	if bq == 0 {
		ax = w
		y = X
		goto t
	}
	H = X
	goto q
W:
	W = 0
	m.StepsLeft = c - 1
	bo = Fn2533(m, b, g, W, h, W)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		O = w
		P = G
		Q = g
		R = l
		S = h
		T = W
		goto b
	}
	X = bo
	goto X
r:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 1
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = bs + H*20
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(x)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(x)
	aw = i
	goto s
u:
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+83)))
	if ay != 0 {
		Z = ay
		aa = y
		ab = g
		ac = l
		ad = h
		goto I
	}
	if y < 0 {
		goto Y
	}
	az = y
Z:
	aA = az * 20
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = aA + bw
	I = aA
	goto v
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	az = bv - 1
	goto Z
w:
	m.StepsLeft = c - 1
	Fn2521(m, b, z, l, 0)
	a = m.M
	c = m.StepsLeft
	aB = 1
	by = m.G1
	if by == aB {
		O = z
		P = I
		Q = g
		R = l
		S = h
		T = aB
		goto b
	}
	goto x
y:
	d = d + 1
	D = z
	E = I
	o = g
	p = l
	q = h
	goto c
A:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aG + 4
	bB = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	K = aH
	r = n + d
	s = bB
	A = base.B2i32(aH < bC)
	goto B
C:
	aI = bD
	goto D
E:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(u == 2) != 0 {
		goto aa
	}
	Y = K
ab:
	bH = m.G1
	if bH == 0 {
		goto ac
	}
	L = Y
	goto F
aa:
	m.StepsLeft = c - 1
	bF = Fn2533(m, b, 72, s, r, 0)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		O = K
		P = r
		Q = s
		R = A
		S = J
		T = 2
		goto b
	}
	Y = bF
	goto ab
ac:
	d = d + 1
	D = Y
	E = r
	o = s
	p = A
	q = J
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = aJ + L*20
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = 72
	aL = t
	aM = aJ
	goto H
J:
	d = d + 1
	D = Z
	E = aa
	o = ab
	p = ac
	q = ad
	goto c
L:
	N = ae
	aS = C
	goto M
N:
	aT = bK
	goto O
P:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(u == 3) != 0 {
		goto ad
	}
	aU = b
ae:
	bQ = m.G1
	if bQ == 0 {
		goto a
	}
	af = aU
	goto Q
ad:
	m.StepsLeft = c - 1
	bO = Fn2533(m, b, 85, n, d, 0)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		O = N
		P = aN
		Q = aO
		R = aP
		S = aQ
		T = 3
		goto b
	}
	aU = bO
	goto ae
R:
	*(*int32)(unsafe.Add(a, uint32(af)+108)) = N + 1
	bS = *(*int32)(unsafe.Add(a, uint32(af)+104))
	B = bS + N*20
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B))) = 85
	goto a
S:
	m.G0 = k + 16
	goto T
}
func Fn3581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aE, aF, aG, aH, aI, j, aJ, aK, aL, aM, aN, aO, aP, aQ, o int32
	var B, k, f, g, aa, ab, ac, aR, aS, aT, aU, aV, aW, aX, l, aY int32
	var aZ, ad, L, ae, w, h, N, a0, af, ag, a1, a2, ah, O, a3, ai int32
	var aj, a4, a5, ak, e, a6, C, a7, z, al, a8, a9, P, ba, Q, bb int32
	var bc, am, D, i, bd, be, an, bf, ao, x, E, bg, ap, bh, bi, bj int32
	var bk, bl, F, bm, bn, bo, bp, R, S, A, aq, bq, br, bs, bt, bu int32
	var bv, bw, ar, bx, by, T, U, bz, as, bA, bB, at, bC, bD, bE, bF int32
	var bG, bH, bI, G, bJ, bK, bL, au, bM, c, bN, bO, H, bP, av, bQ int32
	var bR, aw, bS, V, bT, ax, I, d, bU, bV, bW, bX, bY, bZ, ay, az int32
	var W, b0, b1, b2, X, b3, b4, J, b5, b6, K, b7, b8, b9, Y, ca int32
	var cb, cc, cd, ce, aA, aB, aC, aD, cf, cg, Z, ch, ci, cj, p, q int32
	var r, s, t, u, v, ck, cl, cm, cn, co, cp, n, cq, cr, cs int32
	_, _ = cb, cd
	y = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	o = l0
	B = l1
	k = l2
	f = l3
	g = l4
	aa = y
	ab = y
	ac = y
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	l = y
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	ae = y
	w = aa
	h = ab
	N = ac
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	O = N
n:
	a3 = m.G1
	ai = 0
	if base.B2i32(a3 == ai)|base.B2i32(l == ai) != 0 {
		goto o
	}
	ak = O
p:
	e = ak
c:
	a6 = m.G1
	if a6 != 0 {
		goto q
	}
	C = base.B2i32(f == 0)
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	P = C
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	am = w
v:
	D = P
	i = am
d:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	x = D
	E = f
x:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	c = E
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	H = o
B:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	aw = H
D:
	bS = m.G1
	if bS != 0 {
		goto E
	}
	V = base.B2i32(c == 0)
F:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	I = V
	d = g
H:
	bU = m.G1
	if bU == 0 {
		goto I
	}
	W = I
J:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
L:
	b2 = m.G1
	if b2 == 0 {
		goto b
	}
	X = W
e:
	b3 = m.G1
	if b3 == 0 {
		goto M
	}
	J = X
N:
	b5 = m.G1
	if b5 == 0 {
		goto O
	}
	K = J
P:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 5) != 0 {
		goto Q
	}
	Y = d
R:
	ca = m.G1
	if ca == 0 {
		goto S
	}
	aB = K
T:
	aC = aB
	aD = Y
U:
	cf = m.G1
	if cf == 0 {
		goto V
	}
	Z = aC
W:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
b:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 32
	aI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	o = aJ
	B = aK
	k = aL
	f = aM
	g = aN
	aa = aQ
	ab = aO
	ac = aP
	goto h
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = v
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = t
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
	m.StepsLeft = b
	return
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	l = aX
	goto j
k:
	aZ = m.G0
	ad = aZ - 32
	m.G0 = ad
	L = 0
	ae = base.B2i32(k == L)
	w = L
	h = ad
	N = L
	goto l
m:
	if ae != 0 {
		e = N
		goto c
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	ag = 514
	if af&ag != ag {
		goto aa
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if a1 == 1 {
		a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
		e = a2
		goto c
	}
aa:
	ah = 0
	if af&1 != 0 {
		e = ah
		goto c
	}
	O = ah
	goto n
o:
	aj = 1
	m.StepsLeft = b - 1
	a4 = Fn2311(m, k, aj)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == aj {
		p = o
		q = k
		r = f
		s = g
		t = w
		u = O
		v = 0
		goto a
	}
	ak = a4
	goto p
q:
	C = k
	goto r
s:
	if C != 0 {
		D = C
		i = w
		goto d
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	al = 514
	if z&al != al {
		goto ab
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if a8 == 1 {
		a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
		D = z
		i = a9
		goto d
	}
ab:
	if z&1 != 0 {
		D = z
		i = w
		goto d
	}
	P = z
	goto t
u:
	Q = 1
	m.StepsLeft = b - 1
	bb = Fn2311(m, f, Q)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == Q {
		p = o
		q = P
		r = f
		s = g
		t = w
		u = e
		v = Q
		goto a
	}
	am = bb
	goto v
w:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	if an != 0 {
		goto ac
	}
	ao = 25404899
ad:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ao
	x = an
	E = be
	goto x
ac:
	ao = 25385208
	goto ad
y:
	ap = 0
	bh = m.G1
	if bh == 2 {
		goto ae
	}
	R = E
	S = 25205146
	A = h
	aq = ap
af:
	bq = m.G1
	if bq == 2 {
		goto ag
	}
	ar = ap
ah:
	bx = m.G1
	if bx == 0 {
		goto ai
	}
	U = aq
aj:
	bz = m.G1
	as = 0
	if base.B2i32(bz == as)|base.B2i32(ar == as) != 0 {
		goto ak
	}
	at = A
al:
	bC = m.G1
	if bC == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = m.G1
	if bM == 1 {
		p = o
		q = x
		r = E
		s = g
		t = i
		u = e
		v = 2
		goto a
	}
	c = au
	goto z
ae:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	bn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	R = bm
	S = bn
	A = bo
	aq = bp
	goto af
an:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(G))) = R
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = U
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	au = 0
	goto f
ag:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ar = bw
	goto ah
ai:
	by = m.G0
	T = by - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = A
	U = T
	goto aj
ak:
	m.StepsLeft = b - 1
	bA = Fn2380(m, R, S, A)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto an
	}
	at = bA
	goto al
am:
	m.G0 = U + 16
	au = at
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 1
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	H = bO
	goto B
C:
	av = 1
	m.StepsLeft = b - 1
	bQ = Fn2366(m, H, c, -1, av, -1)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == av {
		p = H
		q = x
		r = c
		s = g
		t = i
		u = e
		v = 3
		goto a
	}
	aw = bQ
	goto D
E:
	V = aw
	goto F
G:
	if V != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	I = base.B2i32(ax == 0)
	d = ax
	goto H
I:
	if I != 0 {
		X = I
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(bV) <= uint32(c) {
		goto ao
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(bW) <= uint32(c) {
		goto ap
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(bY)) {
		bZ = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = bZ
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		goto b
	}
ao:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+552))
	az = base.B2i32(ay == 0)
	if ay == 0 {
		X = az
		goto e
	}
	W = az
	goto J
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	goto b
K:
	m.StepsLeft = b - 1
	Fn2290(m, d, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		p = W
		q = x
		r = c
		s = d
		t = i
		u = e
		v = 4
		goto a
	}
	goto L
M:
	b4 = *(*int32)(unsafe.Add(a, _consts[22]))
	J = base.B2i32(b4 == 0)
	goto N
O:
	if J != 0 {
		aC = J
		aD = d
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[23]))
	K = b6
	goto P
Q:
	m.StepsLeft = b - 1
	b8 = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		p = K
		q = x
		r = c
		s = d
		t = i
		u = e
		v = 5
		goto a
	}
	Y = b8
	goto R
S:
	cb = 28492568
	cc = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = cc - Y
	cd = 28492604
	ce = *(*int32)(unsafe.Add(a, _consts[25]))
	aA = ce - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = aA
	aB = aA
	goto T
V:
	cg = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = cg
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		p = Z
		q = x
		r = c
		s = aD
		t = i
		u = e
		v = 6
		goto a
	}
	goto b
Y:
	m.G0 = h + 32
	goto Z
}
func Fn3970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, a6, a7, a8, a9, ba, h, bb, bc, bd, be, bf, bg, B, c, L int32
	var ab, ac, ad, bh, bi, bj, bk, bl, bm, bn, i, bo, bp, bq, N, O int32
	var br, as, at, bs, bt, e, C, bu, bv, au, bw, bx, by, j, f, g int32
	var bz, D, bA, av, bB, bC, P, ae, bD, af, bE, bF, Q, ag, bG, bH int32
	var bI, R, E, bJ, bK, bL, F, ah, bM, l, bN, bO, aw, bP, n, S int32
	var bQ, ax, bR, ay, bS, bT, bU, bV, bW, az, bX, o, bY, bZ, b0, b1 int32
	var b2, b3, b4, aA, b5, b6, b7, aB, aC, ai, b8, aD, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, aE, ci, cj, ck, cl, cm, cn, co, T, U, cp int32
	var cq, aF, aj, cr, cs, ct, V, cu, aG, cv, cw, ak, al, cx, aH, cy int32
	var p, W, cz, aI, cA, aJ, cB, cC, cD, cE, cF, aK, cG, q, cH, cI int32
	var cJ, cK, cL, cM, cN, aL, cO, cP, cQ, aM, aN, am, cR, aO, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, aP, c1, c2, c3, c4, c5, c6, c7, X int32
	var aQ, aR, c8, c9, da, aS, r, Y, G, db, dc, aT, dd, H, aU, aV int32
	var de, aW, df, dg, dh, di, dj, aX, dk, s, dl, dm, dn, do, dp, dq int32
	var dr, aY, ds, dt, du, aZ, a0, an, dv, a1, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, a2, dF, dG, dH, dI, dJ, dK, dL, dM, t, u, v, w int32
	var x, y, z, dN, dO, dP, dQ, dR, dS, k, dT, dU, dV int32
	var dW, d, dX, I, dY, ao, ap, a3, dZ, J, d0, aq, a4, Z, a5, aa int64
	var d1, ar, A int64
	K = 0
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	B = l0
	c = l1
	L = l2
	ab = K
	d = 0
	ac = K
	ad = K
i:
	bh = m.G1
	if bh == 2 {
		goto j
	}
	i = K
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	N = B
	O = L
m:
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(i == as) != 0 {
		goto n
	}
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	e = N
	C = O
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	j = ab
	f = ac
	g = ad
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	D = C
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	P = e
	ae = D
w:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	bF = m.G1
	if bF == 0 {
		goto z
	}
	Q = P
	ag = ae
A:
	bG = m.G1
	if bG == 0 {
		goto B
	}
	R = Q
	E = ag
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	F = R
	ah = E
E:
	bM = m.G1
	if bM != 0 {
		goto F
	}
	l = ah - 1
G:
	bN = m.G1
	if bN == 0 {
		goto H
	}
	n = F
	S = c
	I = d
I:
	bQ = m.G1
	if S != 0 {
		goto J
	}
	ax = 1
K:
	if ax != 0 {
		goto L
	}
M:
	cn = m.G1
	if cn == 0 {
		goto N
	}
	T = n
	U = S
	ap = I
O:
	cp = m.G1
	if cp == 0 {
		goto P
	}
	V = T
Q:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
S:
	cw = m.G1
	if cw == 0 {
		goto T
	}
	ak = V
	al = U
	a3 = ap
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	p = ak
	W = al
	J = a3
W:
	cz = m.G1
	if W != 0 {
		goto X
	}
	aI = 1
Y:
	if aI != 0 {
		goto Z
	}
aa:
	c6 = m.G1
	if c6 == 0 {
		goto ab
	}
	X = p
	aQ = W
	aR = l
	a4 = J
ac:
	c8 = m.G1
	if c8 != 0 {
		goto ad
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(X)+44))
	da = *(*int32)(unsafe.Add(a, uint32(X)+36))
	aS = c9 + da<<3
ae:
	r = aQ
	Y = aR
	Z = a4
	G = aS
c:
	db = m.G1
	dc = m.G1
	if dc != 0 {
		goto af
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(G)))
	if a5 <= 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+17)))
	H = aT
	aa = a5
	aU = base.B2i32(dd&144 == 0)
ag:
	if aU != 0 {
		goto ah
	}
	aV = 1
ai:
	if aV != 0 {
		goto aj
	}
ak:
	dK = m.G1
	if dK == 0 {
		goto al
	}
a:
	dM = m.G1
	if dM == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 32
	ba = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dW = *(*int64)(unsafe.Add(a, uint32(h)+12))
	be = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	B = bb
	c = bc
	L = bd
	ab = bg
	d = dW
	ac = be
	ad = bf
	goto i
b:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = z
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = w
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 32
	m.StepsLeft = b
	return 0
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	i = bn
	goto k
l:
	if L != 0 {
		e = B
		C = L
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+60))
	N = bq
	O = bp
	goto m
n:
	at = 1
	m.StepsLeft = b - 1
	Fn2451(m, c, O, N, at, -1)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == at {
		t = N
		u = c
		v = O
		w = ab
		A = d
		x = ac
		y = ad
		z = 0
		goto b
	}
	goto o
p:
	m.StepsLeft = b
	return 0
r:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(au)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	j = by
	f = bw
	g = au
	goto s
t:
	switch j {
	case 0:
	case 1:
		R = e
		E = C
		goto C
	default:
		F = e
		ah = C
		goto E
	}
	D = C - 1
	goto u
v:
	switch D {
	case 0:
	case 1:
		X = e
		aQ = c
		aR = D
		a4 = d
		goto ac
	default:
		Q = e
		ag = D
		goto A
	}
	if f == 1 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(av+bB<<2)))
	P = bC
	ae = av
	goto w
x:
	af = 1
	m.StepsLeft = b - 1
	Fn2451(m, c, P, -1, af, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == af {
		t = P
		u = c
		v = ae
		w = j
		A = d
		x = f
		y = g
		z = af
		goto b
	}
	goto y
z:
	m.StepsLeft = b
	return 0
B:
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	r = c
	Y = ag
	Z = d
	G = bH + bI<<3
	goto c
D:
	if E != 1 {
		bL = *(*int32)(unsafe.Add(a, uint32(R)+40))
		r = c
		Y = E
		Z = d
		G = bL
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)+44))
	r = c
	Y = E
	Z = d
	G = bK
	goto c
F:
	l = ah
	goto G
H:
	switch l {
	case 0:
	case 1:
		T = F
		U = c
		ap = d
		goto O
	default:
		ak = F
		al = c
		a3 = d
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dX = *(*int64)(unsafe.Add(a, uint32(bO)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+17)))
	n = aw
	S = base.B2i32(bP&144 == 0)
	I = dX
	goto I
J:
	ax = bQ
	goto K
L:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 2) != 0 {
		goto an
	}
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	goto M
an:
	ay = 0
	bS = m.G1
	if bS == 2 {
		goto aq
	}
	o = n
	ao = I
ar:
	bY = m.G1
	if bY == 2 {
		goto as
	}
	aA = ay
at:
	b5 = m.G1
	b6 = m.G1
	if b6 != 0 {
		goto au
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	aB = base.B2i32(b7&144 == 0)
av:
	if aB != 0 {
		goto aw
	}
	aC = 1
ax:
	ai = 0
	b8 = m.G1
	if base.B2i32(b8 == ai)|base.B2i32(aA == ai) != 0 {
		goto ay
	}
	aD = ai
az:
	if aD != 0 {
		goto aA
	}
aB:
	ca = m.G1
	if ca == 0 {
		goto aC
	}
d:
	cl = m.G1
	if cl == 1 {
		t = n
		u = S
		v = l
		w = j
		A = I
		x = f
		y = g
		z = 2
		goto b
	}
	goto ao
aq:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	dY = *(*int64)(unsafe.Add(a, uint32(az)+4))
	o = bX
	ao = dY
	goto ar
aD:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = o
	*(*int64)(unsafe.Add(a, uint32(aE)+4)) = ao
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	goto d
as:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aA = b4
	goto at
au:
	aB = ay
	goto av
aw:
	aC = b5
	goto ax
ay:
	aD = aC
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2367(m, o)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aD
	}
	goto aB
aC:
	cb = 4
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(cb)
	*(*int64)(unsafe.Add(a, uint32(o))) = ao
	goto d
ap:
	m.StepsLeft = b
	return 0
N:
	co = 4
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(co)
	*(*int64)(unsafe.Add(a, uint32(n))) = I
	m.StepsLeft = b
	return 0
P:
	switch f {
	case 0:
		goto aE
	default:
		goto a
	case 2:
		goto aF
	}
e:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cr <= aj {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+aj<<2)))
	V = ct
	goto Q
aF:
	aF = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if aF < 0 {
		goto a
	}
	aj = aF
	goto e
aE:
	cq = *(*int32)(unsafe.Add(a, uint32(T)+76))
	aj = cq & 2147483647
	goto e
R:
	aG = 1
	m.StepsLeft = b - 1
	Fn2451(m, U, V, -1, aG, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == aG {
		t = V
		u = U
		v = l
		w = j
		A = ap
		x = f
		y = g
		z = 3
		goto b
	}
	goto S
T:
	m.StepsLeft = b
	return 0
V:
	if f != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(ak)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+17)))
	p = aH
	W = base.B2i32(cy&144 == 0)
	J = dZ & 2147483647
	goto W
X:
	aI = cz
	goto Y
Z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(i == 4) != 0 {
		goto aG
	}
aH:
	c5 = m.G1
	if c5 == 0 {
		goto aI
	}
	goto aa
aG:
	aJ = 0
	cB = m.G1
	if cB == 2 {
		goto aJ
	}
	q = p
	aq = J
aK:
	cH = m.G1
	if cH == 2 {
		goto aL
	}
	aL = aJ
aM:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto aN
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	aM = base.B2i32(cQ&144 == 0)
aO:
	if aM != 0 {
		goto aP
	}
	aN = 1
aQ:
	am = 0
	cR = m.G1
	if base.B2i32(cR == am)|base.B2i32(aL == am) != 0 {
		goto aR
	}
	aO = am
aS:
	if aO != 0 {
		goto aT
	}
aU:
	cT = m.G1
	if cT == 0 {
		goto aV
	}
f:
	c4 = m.G1
	if c4 == 1 {
		t = p
		u = W
		v = l
		w = j
		A = J
		x = f
		y = g
		z = 4
		goto b
	}
	goto aH
aJ:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aK)))
	d0 = *(*int64)(unsafe.Add(a, uint32(aK)+4))
	q = cG
	aq = d0
	goto aK
aW:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = q
	*(*int64)(unsafe.Add(a, uint32(aP)+4)) = aq
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 12
	goto f
aL:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aL = cN
	goto aM
aN:
	aM = aJ
	goto aO
aP:
	aN = cO
	goto aQ
aR:
	aO = aN
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2367(m, q)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aW
	}
	goto aU
aV:
	cU = 4
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(cU)
	*(*int64)(unsafe.Add(a, uint32(q))) = aq
	goto f
aI:
	m.StepsLeft = b
	return 0
ab:
	c7 = 4
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(c7)
	*(*int64)(unsafe.Add(a, uint32(p))) = J
	m.StepsLeft = b
	return 0
ad:
	aS = X
	goto ae
af:
	H = G
	aa = Z
	aU = r
	goto ag
ah:
	aV = db
	goto ai
aj:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 5) != 0 {
		goto aX
	}
aY:
	dJ = m.G1
	if dJ == 0 {
		goto aZ
	}
	goto ak
aX:
	aW = 0
	df = m.G1
	if df == 2 {
		goto a0
	}
	s = H
	ar = aa
a1:
	dl = m.G1
	if dl == 2 {
		goto a2
	}
	aY = aW
a3:
	ds = m.G1
	dt = m.G1
	if dt != 0 {
		goto a4
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	aZ = base.B2i32(du&144 == 0)
a5:
	if aZ != 0 {
		goto a6
	}
	a0 = 1
a7:
	an = 0
	dv = m.G1
	if base.B2i32(dv == an)|base.B2i32(aY == an) != 0 {
		goto a8
	}
	a1 = an
a9:
	if a1 != 0 {
		goto ba
	}
bb:
	dx = m.G1
	if dx == 0 {
		goto bc
	}
g:
	dI = m.G1
	if dI == 1 {
		t = H
		u = r
		v = Y
		w = j
		A = aa
		x = f
		y = g
		z = 5
		goto b
	}
	goto aY
a0:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 12
	dj = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aX)))
	d1 = *(*int64)(unsafe.Add(a, uint32(aX)+4))
	s = dk
	ar = d1
	goto a1
bd:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = s
	*(*int64)(unsafe.Add(a, uint32(a2)+4)) = ar
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	goto g
a2:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aY = dr
	goto a3
a4:
	aZ = aW
	goto a5
a6:
	a0 = ds
	goto a7
a8:
	a1 = a0
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn2367(m, s)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto bd
	}
	goto bb
bc:
	dy = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(dy)
	*(*int64)(unsafe.Add(a, uint32(s))) = ar
	goto g
aZ:
	m.StepsLeft = b
	return 0
al:
	dL = 4
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(dL)
	*(*int64)(unsafe.Add(a, uint32(H))) = aa
	goto a
am:
	m.StepsLeft = b
	return 0
}
func Fn4117(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cI, cJ, cK, cL, cM, g, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, d, bm, bn, bo, ax, ay, bp, az, bq, aA, cX, cY, cZ, c0, c1 int32
	var c2, c3, q, c4, c5, br, aB, bs, bt, c6, bu, S, aC, l, aD, T int32
	var c7, bv, U, c8, c9, da, db, dc, V, dd, de, df, dg, e, bw, aE int32
	var H, dh, di, dj, dk, dl, dm, dn, W, do, X, dp, dq, bx, Y, Z int32
	var dr, by, ds, dt, n, du, aa, dv, dw, bz, ab, ac, dx, dy, bA, dz int32
	var bB, dA, dB, bC, bD, bE, bF, bG, dC, bH, bI, bJ, bK, dD, dE, aF int32
	var dF, dG, dH, aG, aH, aI, aJ, aK, dI, dJ, dK, dL, dM, dN, ad, dO int32
	var dP, dQ, bL, dR, o, dS, dT, bM, aL, bN, dU, dV, bO, r, bP, bQ int32
	var c, bR, p, dW, bS, bT, aM, dX, aN, dY, bU, bV, dZ, bW, d0, bX int32
	var I, ae, J, d1, bY, d2, t, d3, d4, d5, d6, d7, af, d8, d9, ea int32
	var eb, aO, bZ, b0, b1, ec, ed, ee, ef, eg, eh, ei, aP, ej, ek, b2 int32
	var ag, aQ, el, b3, b4, b5, u, v, b6, aR, ah, b7, em, b8, en, aS int32
	var b9, ai, K, aT, aU, L, N, aV, aW, eo, ca, cb, ep, eq, aj, cc int32
	var er, aX, es, ak, al, et, eu, cd, ev, ce, cf, cg, ew, ex, ey, ez int32
	var eA, eB, am, eC, eD, eE, ch, ci, eF, cj, h, eG, an, eH, ck, cl int32
	var cm, aY, aZ, a0, a1, eI, a2, eJ, eK, eL, eM, eN, w, eO, eP, eQ int32
	var eR, eS, eT, ao, ap, a3, aq, a4, cn, eU, O, eV, eW, eX, eY, eZ int32
	var e0, e1, a5, e2, co, a6, e3, e4, i, e5, e6, cp, P, e7, a7, a8 int32
	var cq, e8, a9, cr, e9, cs, fa, fb, ct, cu, cv, cw, fc, fd, fe, ff int32
	var fg, fh, x, fi, fj, fk, cx, fl, cy, cz, j, fm, ar, fn, cA, ba int32
	var cB, fo, bb, cC, cD, bc, fp, fq, as, Q, at, fr, fs, ft, bd, fu int32
	var s, cE, be, fv, fw, cF, R, au, fx, cG, bf, fy, cH, bg, bh, av int32
	var fz, fA, fB, aw, bi, bj, fC, fD, bk, bl, fE, fF, fG, fH, y, z int32
	var A, B, C, D, E, F, G, fI, fJ, fK, fL, fM, fN, k, fO, fP int32
	var fQ int32
	f = 0
	cI = m.G1
	if cI == 2 {
		goto q
	}
	d = l0
	bm = f
	bn = f
	bo = f
	ax = f
	ay = f
	bp = f
	az = f
	bq = f
	aA = f
r:
	cX = m.G1
	if cX == 2 {
		goto s
	}
	q = f
t:
	c4 = m.G1
	if c4 == 0 {
		goto u
	}
	S = bm
	aC = bn
	l = bo
	aD = bp
	T = bq
v:
	c7 = m.G1
	bv = 0
	if base.B2i32(c7 == bv)|base.B2i32(q == bv) != 0 {
		goto w
	}
	o = az
x:
	dS = m.G1
	if dS == 0 {
		goto y
	}
	bO = ax
	r = aA
z:
	bP = S
	bQ = aC
	c = bO
	bR = ay
	p = aD
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto B
	}
	I = bP
	ae = bQ
	J = bR
C:
	d1 = m.G1
	if ae != 0 {
		goto D
	}
	bY = 1
E:
	if bY != 0 {
		goto F
	}
	h = I
G:
	eG = m.G1
	if eG != 0 {
		goto H
	}
	an = base.B2i32(h == 0)
I:
	eH = m.G1
	if eH == 0 {
		goto J
	}
	a0 = an
	a1 = J
K:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(q == 2) != 0 {
		goto L
	}
	cy = a0
M:
	cz = a1
	j = cy
N:
	fm = m.G1
	if fm != 0 {
		goto O
	}
	ar = base.B2i32(j == 2)
P:
	fn = m.G1
	if fn == 0 {
		goto Q
	}
	as = h
	Q = j
	at = ar
R:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(q == 3) != 0 {
		goto S
	}
	bd = as
T:
	fu = m.G1
	if fu == 0 {
		goto U
	}
	s = bd
	cE = Q
	be = at
V:
	fv = m.G1
	if fv == 0 {
		goto W
	}
	bh = s
	av = cE
X:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(q == 4) != 0 {
		goto Y
	}
Z:
	fB = m.G1
	if fB == 0 {
		goto aa
	}
	aw = bh
	bi = av
	bj = be
e:
	fC = m.G1
	if fC == 0 {
		goto ab
	}
	bk = d
	bl = aw
ac:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(q == 5) != 0 {
		goto ad
	}
ae:
	fG = m.G1
	if fG == 0 {
		goto af
	}
f:
	fH = m.G1
	if fH == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 40
	cM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = cN
	bm = cW
	bn = cO
	bo = cP
	ax = cQ
	ay = cR
	bp = cS
	az = cU
	bq = cT
	aA = cV
	goto r
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = G
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = F
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 40
	m.StepsLeft = b
	return 0
s:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	q = c3
	goto t
u:
	c5 = m.G0
	br = c5 - 32
	m.G0 = br
	aB = 0
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = base.B2i32(bs&8192 == aB)
	if bt == aB {
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bu = c6
ai:
	S = bu
	aC = bt
	l = br
	aD = aB
	T = d + 12
	goto v
ah:
	bu = int32(uint32(bs)>>15) & 127
	goto ai
w:
	U = 0
	c8 = m.G1
	if c8 == 2 {
		goto aj
	}
	e = S
	bw = U
	aE = U
	H = U
ak:
	dh = m.G1
	if dh == 2 {
		goto al
	}
	W = U
am:
	do = m.G1
	if do != 0 {
		goto an
	}
	X = base.B2i32(e < 0)
ao:
	dp = m.G1
	if dp == 0 {
		goto ap
	}
	Y = X
	Z = aE
aq:
	dr = m.G1
	by = 0
	if base.B2i32(dr == by)|base.B2i32(W == by) != 0 {
		goto ar
	}
	n = Y
as:
	du = m.G1
	if du == 0 {
		goto at
	}
	aa = Z
au:
	dv = m.G1
	if dv == 0 {
		goto av
	}
	ab = aa
	ac = H
aw:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(W == 1) != 0 {
		goto ax
	}
	bB = e
ay:
	dA = m.G1
	if dA == 0 {
		goto az
	}
	bD = bB
aA:
	bE = bD
	bF = ab
	bG = ac
aB:
	dC = m.G1
	if dC == 0 {
		goto aC
	}
	bH = bE
	bI = n
	bJ = bF
	bK = bG
aD:
	dD = m.G1
	if dD == 0 {
		goto aE
	}
	aF = bH
aF:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(W == 2) != 0 {
		goto aG
	}
aH:
	dH = m.G1
	if dH == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dR = m.G1
	if dR == 1 {
		y = d
		z = S
		A = aC
		B = ax
		C = ay
		D = aD
		E = az
		F = aA
		G = 0
		goto a
	}
	o = bL
	goto x
aj:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 16
	dc = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	de = *(*int32)(unsafe.Add(a, uint32(V)+8))
	df = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e = dd
	bw = dg
	aE = de
	H = df
	goto ak
d:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = aK
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aG
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aJ
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bL = 0
	goto g
al:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	W = dn
	goto am
an:
	X = bw
	goto ao
ap:
	if X != 0 {
		bH = e
		bI = X
		bJ = aE
		bK = H
		goto aD
	}
	dq = *(*int32)(unsafe.Add(a, _consts[27]))
	if 4 < uint32(e) {
		goto h
	}
	if uint32(e) <= 2 {
		goto h
	}
	bx = e<<3 + 20
aJ:
	Y = dq
	Z = bx
	goto aq
h:
	bx = 40
	goto aJ
ar:
	m.StepsLeft = b - 1
	ds = Fn5665(m, Y, 8, Z)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aG = e
		aH = Y
		aI = Z
		aJ = H
		aK = 0
		goto d
	}
	n = ds
	goto as
at:
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 2
	aa = base.B2i32(uint32(e) < 5)
	goto au
av:
	if aa != 0 {
		bE = e
		bF = aa
		bG = H
		goto aB
	}
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if dw&16777216 != 0 {
		goto aK
	}
	bz = 27761744
aL:
	ab = n + 16
	ac = bz
	goto aw
aK:
	bz = 27761632
	goto aL
ax:
	m.StepsLeft = b - 1
	dy = Fn9448(m, ab, ac, e)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dz = m.G1
	if dz == bA {
		aG = e
		aH = n
		aI = ab
		aJ = ac
		aK = bA
		goto d
	}
	bB = dy
	goto ay
az:
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	bC = dB | 32768
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	bD = bC
	goto aA
aC:
	bL = n
	goto g
aE:
	dE = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = dE
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5099(m, aF, 25357537, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		aG = aF
		aH = bI
		aI = bJ
		aJ = bK
		aK = 2
		goto d
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dT = m.G0
	bM = 16
	aL = dT - bM
	m.G0 = aL
	m.StepsLeft = b - 1
	bN = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bN
	dU = *(*int32)(unsafe.Add(a, uint32(bN+8)))
	m.StepsLeft = b - 1
	dV = Fn10862(m, dU)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + bM
	bO = 0
	r = base.B2i32(dV != 0)
	goto z
B:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = bS & 8192
	if bT == 0 {
		goto aM
	}
	aN = int32(uint32(bS)>>15) & 127
	dY = base.B2i32(uint32(aN) <= uint32(c))
	if uint32(aN) <= uint32(c) {
		goto f
	}
	bU = aN
	bV = dY
aN:
	if bU != 0 {
		goto aO
	}
	bX = 2
aP:
	I = bX
	ae = base.B2i32(r == 0)
	J = bV
	goto C
aM:
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	dX = base.B2i32(c < aM)
	if c < aM {
		bU = aM
		bV = dX
		goto aN
	}
	goto f
aO:
	if bT != 0 {
		goto aQ
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bW = dZ
aR:
	d0 = *(*int32)(unsafe.Add(a, uint32(bW+p)))
	bX = d0
	goto aP
aQ:
	bW = T
	goto aR
D:
	bY = d1
	goto E
F:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(q == 1) != 0 {
		goto aS
	}
	cj = I
aT:
	h = cj
	goto G
aS:
	t = 0
	d3 = m.G1
	if d3 == 2 {
		goto aU
	}
	aO = I
	bZ = t
	b0 = t
	b1 = t
aV:
	ec = m.G1
	if ec == 2 {
		goto aW
	}
	aP = t
aX:
	ej = m.G1
	if ej == 0 {
		goto aY
	}
	u = aO
	v = bZ
	b6 = t
	aR = b0
	ah = b1
	b7 = t
aZ:
	em = m.G1
	if em == 0 {
		goto a0
	}
	aV = u
	aW = v
a1:
	eo = m.G1
	ca = 0
	if base.B2i32(eo == ca)|base.B2i32(aP == ca) != 0 {
		goto a2
	}
a3:
	eq = m.G1
	if eq == 0 {
		goto a4
	}
	aj = aV
	cc = aW
a5:
	er = m.G1
	if er != 0 {
		goto a6
	}
	aX = ah + 12
a7:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(aP == 1) != 0 {
		goto a8
	}
	cd = aj
a9:
	ev = m.G1
	if ev == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ci = 1
	eF = m.G1
	if eF == ci {
		y = d
		z = I
		A = ae
		B = c
		C = J
		D = p
		E = o
		F = r
		G = ci
		goto a
	}
	cj = ch
	goto aT
aU:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(af)))
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aO = d8
	bZ = d9
	b0 = eb
	b1 = ea
	goto aV
j:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cg
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ce
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aR
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	ch = 0
	goto i
aW:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aP = ei
	goto aX
aY:
	ek = m.G0
	b2 = 16
	ag = ek - b2
	m.G0 = ag
	aQ = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aO
	el = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	b3 = *(*int32)(unsafe.Add(a, uint32(el+b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = b4 & 2147418113
	u = b3
	v = b5
	b6 = base.B2i32(b5 == 858980353)
	aR = aQ
	ah = ag
	b7 = b4
	goto aZ
a0:
	if b6 != 0 {
		L = u
		N = v
		goto b
	}
	if v == 1145307137 {
		L = u
		N = v
		goto b
	}
	if b7&2 == 0 {
		goto bb
	}
	ai = u
	K = v
bc:
	if K == 858980353 {
		L = ai
		N = K
		goto b
	}
	aT = base.B2i32(K == 1145307137)
	if K == 1145307137 {
		L = ai
		N = aT
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	if aU != 0 {
		aj = aU
		cc = aT
		goto a5
	}
	L = aU
	N = aT
b:
	aV = L
	aW = N
	goto a1
bb:
	b8 = u
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(b8-4)))
	aS = en & -4
	b9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if b9&2 == 0 {
		b8 = aS
		goto bd
	}
	ai = aS
	K = b9 & 2147418113
	goto bc
a2:
	cb = 0
	m.StepsLeft = b - 1
	Fn10902(m, 25235692, 2, cb)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		ce = aV
		cf = aW
		cg = cb
		goto j
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	aX = cc
	goto a7
a8:
	ak = 1
	al = 0
	m.StepsLeft = b - 1
	et = Fn11113(m, aR, aj, ak, aX, al, al, al, al, ak)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == ak {
		ce = aj
		cf = aX
		cg = ak
		goto j
	}
	cd = et
	goto a9
ba:
	m.G0 = ah + 16
	ch = cd
	goto i
H:
	an = ae
	goto I
J:
	if an != 0 {
		aY = an
		aZ = J
		goto k
	}
	ck = h & 3
	if ck != 0 {
		aY = ck
		aZ = J
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	cm = base.B2i32(cl&31 == 7)
	if cl&31 == 7 {
		cz = cm
		j = h
		goto N
	}
	aY = h
	aZ = cm
k:
	a0 = aY
	a1 = aZ
	goto K
L:
	a2 = 0
	eJ = m.G1
	if eJ == 2 {
		goto be
	}
	ao = h
	ap = 7
	a3 = 25170190
	aq = 3361
	a4 = a2
	cn = a2
bf:
	eU = m.G1
	if eU != 0 {
		goto bg
	}
	O = 2
bh:
	eV = m.G1
	if eV == 2 {
		goto bi
	}
	a5 = a2
bj:
	e2 = m.G1
	co = 0
	if base.B2i32(e2 == co)|base.B2i32(a5 == co) != 0 {
		goto bk
	}
	i = a4
bl:
	e5 = m.G1
	if e5 == 0 {
		goto bm
	}
	a9 = ap
	cr = O
bn:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(a5 == 1) != 0 {
		goto bo
	}
bp:
	fb = m.G1
	if fb == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fl = m.G1
	if fl == 1 {
		y = d
		z = h
		A = a0
		B = c
		C = a1
		D = p
		E = o
		F = r
		G = 2
		goto a
	}
	cy = cx
	goto M
m:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = cw
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cu
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 24
	cx = 0
	goto l
be:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 24
	eN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	eP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ao = eO
	ap = eP
	a3 = eQ
	aq = eR
	a4 = eS
	cn = eT
	goto bf
bg:
	O = cn
	goto bh
bi:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	a5 = e1
	goto bj
bk:
	a6 = 0
	m.StepsLeft = b - 1
	e3 = Fn11095(m, ao, aq, a6, a6)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		ct = ap
		cu = O
		cv = a4
		cw = a6
		goto m
	}
	i = e3
	goto bl
bm:
	switch i - 2 {
	case 0, 8:
		cq = O
		goto br
	default:
	}
	if i == 0 {
		goto n
	}
	if i&3 != 0 {
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = O
	a8 = e6 & 31
o:
	if a8 != ap {
		goto bs
	}
	cq = i
br:
	cx = cq
	goto l
bs:
	m.StepsLeft = b - 1
	e8 = Fn10037(m, aq)
	a = m.M
	b = m.StepsLeft
	a9 = e8
	cr = a7
	goto bn
n:
	cp = 1
	P = base.I32_rotl(i, int32(31))
	if base.B2i32(uint32(P) <= 5)&(int32(base.Ui32(int32(43))>>(uint(P)%32))&cp) == 0 {
		a7 = P
		a8 = i&cp | 20
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[29])))
	a7 = P
	a8 = e7
	goto o
bo:
	m.StepsLeft = b - 1
	Fn5165(m, ao, a3, a9, i)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fa = m.G1
	if fa == cs {
		ct = a9
		cu = cr
		cv = i
		cw = cs
		goto m
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ar = cz
	goto P
Q:
	if ar != 0 {
		s = h
		cE = j
		be = ar
		goto V
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if cA&8192 == 0 {
		goto bt
	}
	bb = int32(uint32(cA)>>15) & 127
	cC = base.B2i32(bb != 2)
	if bb != 2 {
		aw = bb
		bi = j
		bj = cC
		goto e
	}
	cD = cC
	bc = j + 12
bu:
	fp = *(*int32)(unsafe.Add(a, uint32(bc)))
	fq = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	as = fq
	Q = fp
	at = cD
	goto R
bt:
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cB = base.B2i32(ba != 2)
	if ba != 2 {
		aw = ba
		bi = j
		bj = cB
		goto e
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j+20)))
	cD = cB
	bc = fo
	goto bu
S:
	m.StepsLeft = b - 1
	fs = Fn6067(m, o, Q, as)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		y = d
		z = as
		A = Q
		B = c
		C = at
		D = p
		E = o
		F = r
		G = 3
		goto a
	}
	bd = fs
	goto T
U:
	bP = bd
	bQ = Q
	c = c + 1
	bR = at
	p = p + 4
	goto A
W:
	fw = *(*int32)(unsafe.Add(a, _consts[30]))
	if s == 0 {
		goto p
	}
	if s&3 != 0 {
		goto p
	}
	R = s + 4
c:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if au == 0 {
		goto bv
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if fx&8220 != 0 {
		goto bw
	}
	cH = au
bx:
	bg = cH
by:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	bh = bg
	av = fw
	goto X
p:
	switch s {
	case 0:
		R = 28518452
		goto c
	default:
	case 2:
		goto bz
	case 6:
		goto bA
	}
	if s&1 != 0 {
		goto bB
	}
	cF = 28520028
bC:
	R = cF
	goto c
bA:
	R = 28518448
	goto c
bz:
	R = 28518444
	goto c
bB:
	cF = 28518380
	goto bC
bv:
	bg = 0
	goto by
bw:
	cG = au
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(cG+20)))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if fy&8220 != 0 {
		cG = bf
		goto bD
	}
	cH = bf
	goto bx
Y:
	m.StepsLeft = b - 1
	Fn5099(m, av, 25350191, l)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		y = d
		z = bh
		A = av
		B = c
		C = be
		D = p
		E = o
		F = r
		G = 4
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aw
	fD = *(*int32)(unsafe.Add(a, _consts[2]))
	bk = fD
	bl = l + 16
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5099(m, bk, 25359694, bl)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		y = bk
		z = bl
		A = bi
		B = c
		C = bj
		D = p
		E = o
		F = r
		G = 5
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.G0 = l + 32
	m.StepsLeft = b
	return o
}
func Fn4333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, aT, u, n, T int32
	var U, o, V, aU, aV, aW, aX, aY, aZ, a0, C, a1, p, D, a2, a3 int32
	var E, W, F, j, e, G, f, a4, H, q, a5, X, Y, Z, aa, ab int32
	var r, a6, v, c, a7, ac, ad, a8, a9, d, ba, bb, bc, I, ae, bd int32
	var be, k, s, J, t, af, ag, ah, ai, aj, w, ak, bf, K, L, h int32
	var al, bg, x, am, an, bh, ao, bi, ap, bj, aq, ar, y, as, at, z int32
	var A, N, O, bk, au, P, av, aw, bl, ax, bm, bn, bo, bp, bq, ay int32
	var br, bs, Q, az, bt, bu, bv, bw, bx, by, bz, aA, bA, bB, B, bC int32
	var R, S, bD, aB, bE, bF, bG, bH, bI, bJ, bK, bL, aC, bM, bN, bO int32
	var aD, bP, bQ, aE, aF, aG, aH, aI, bR, bS, bT, bU, bV, bW, l, bX int32
	var bY, bZ int32
	g = 0
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	u = l0
	n = l1
	T = g
	U = g
	o = g
	V = g
g:
	aU = m.G1
	if aU == 2 {
		goto h
	}
	C = g
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	F = T
	j = g
	e = U
	G = g
	f = V
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	v = F
	c = e
m:
	a7 = m.G1
	ac = 0
	if base.B2i32(a7 == ac)|base.B2i32(C == ac) != 0 {
		goto n
	}
	d = o
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	as = v
	at = f
q:
	z = as
	A = c
	N = d
	O = at
c:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	au = z
	P = A
	av = N
	aw = O
s:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(C == 1) != 0 {
		goto t
	}
u:
	bQ = m.G1
	if bQ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	u = aO
	n = aP
	T = aQ
	U = aR
	o = aT
	V = aS
	goto g
d:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aI
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aG
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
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
	C = a0
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(u)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D&16384 != 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a3 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	E = a2
	W = a3
x:
	F = base.B2i32(E <= 0)
	j = p
	e = E
	G = D
	f = W
	goto k
w:
	E = int32(uint32(D)>>15) & 511
	W = p + 12
	goto x
l:
	if F == 0 {
		goto y
	}
	Z = 0
	if G&8192 != 0 {
		z = Z
		A = e
		N = o
		O = f
		goto c
	}
	if e == 0 {
		z = Z
		A = e
		N = o
		O = f
		goto c
	}
	aa = e
z:
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	r = j + 4
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	v = a6
	c = aa
	goto m
A:
	if G&8192 == 0 {
		aa = q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	m.StepsLeft = b
	return 0
y:
	H = f + e<<2 - 4
	q = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a5 != 0 {
		goto A
	}
	X = 1
	if X < q {
		H = H - 4
		q = q - X
		goto B
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	m.StepsLeft = b
	return Y
e:
	switch j {
	case 0:
		r = 28518452
		goto a
	default:
	case 2:
		goto C
	case 6:
		goto D
	}
	if j&1 != 0 {
		goto E
	}
	ab = 28520028
F:
	r = ab
	goto a
D:
	r = 28518448
	goto a
C:
	r = 28518444
	goto a
E:
	ab = 28518380
	goto F
n:
	ad = 0
	m.StepsLeft = b - 1
	a8 = Fn4236(m, v, c, ad)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		aE = v
		aF = c
		aG = o
		aH = f
		aI = ad
		goto d
	}
	d = a8
	goto o
p:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bb&64 != 0 {
		goto G
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	I = bc
H:
	if 1073741824 <= uint32(c) {
		au = I
		P = c
		av = d
		aw = f
		goto s
	}
	ae = c << 2
	if ae != 0 {
		goto I
	}
J:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bd&64 != 0 {
		goto K
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+16)))
	k = be
L:
	s = k
	J = c + 3
	t = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if af != 0 {
		goto N
	}
	ag = t + 1
	if ag != c {
		s = s + 4
		J = J + 3
		t = ag
		goto M
	}
	y = k
b:
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	as = -1
	at = y
	goto q
G:
	I = d + 12
	goto H
I:
	base.MemoryCopy(m, I, f, ae)
	goto J
K:
	k = d + 12
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - af
	ah = t + 1
	if uint32(c) <= uint32(ah) {
		y = k
		goto b
	}
	ai = c - t
	if (ai-1)&3 != 0 {
		goto O
	}
	L = ah
P:
	if uint32(ai-2) < 3 {
		y = k
		goto b
	}
	h = k + L<<2
	al = c - L
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	x = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg ^ x
	am = 4
	an = h + am
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bh ^ x
	ao = h + 8
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bi ^ x
	ap = h + 12
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bj ^ x
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	ar = al - am
	if ar != 0 {
		h = h + 16
		al = ar
		goto Q
	}
	y = aq
	goto b
O:
	aj = 0
	w = s + 4
	ak = aj
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bf ^ -1
	K = ak - 1
	if K != aj-J&3 {
		w = w + 4
		ak = K
		goto R
	}
	L = t - K + 1
	goto P
r:
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	m.StepsLeft = b
	return z
t:
	ax = 0
	bm = m.G1
	if bm == 2 {
		goto S
	}
	Q = 4
	az = ax
T:
	bt = m.G1
	if bt == 2 {
		goto U
	}
	aA = ax
V:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	R = Q
	S = az
X:
	bD = m.G1
	aB = 0
	if base.B2i32(bD == aB)|base.B2i32(aA == aB) != 0 {
		goto Y
	}
Z:
	bF = m.G1
	if bF == 0 {
		goto aa
	}
ab:
	aD = 1
	bP = m.G1
	if bP == aD {
		aE = au
		aF = P
		aG = av
		aH = aw
		aI = aD
		goto d
	}
	goto u
S:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 8
	bq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	bs = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Q = br
	az = bs
	goto T
ac:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = R
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = S
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	goto ab
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aA = bz
	goto V
W:
	bB = m.G0
	B = bB - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = P
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	R = bC
	S = B
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5099(m, R, 25350671, S)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto ac
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4915(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bR, bS, bT, bU, bV, u, bW, bX, bY, bZ, b0, b1, b2, c, a8 int32
	var G, v, H, I, w, b3, b4, b5, b6, b7, b8, b9, h, ca, y, cb int32
	var cc, a9, ba, aw, J, K, cd, L, bb, ax, ay, az, ce, bc, cf, cg int32
	var bd, be, ch, X, ci, z, bf, d, aA, i, e, f, Y, cj, ck, aB int32
	var g, cl, bg, cm, cn, Z, co, bh, cp, bi, cq, bj, bk, aa, aC, aD int32
	var cr, cs, ct, cu, cv, cw, cx, cy, aE, cz, cA, cB, cC, cD, cE, cF int32
	var bl, cG, bm, bn, cH, aF, cI, bo, bp, cJ, cK, cL, cM, cN, cO, cP int32
	var bq, cQ, cR, cS, cT, cU, br, cV, cW, j, aG, aH, cX, cY, bs, bt int32
	var aI, A, B, cZ, ab, aJ, aK, c0, c1, c2, ac, c3, c4, ad, ae, c5 int32
	var bu, aL, c6, c7, c8, c9, da, af, db, dc, dd, de, N, O, bv, bw int32
	var df, dg, dh, di, dj, dk, dl, ag, dm, dn, bx, do, dp, ah, C, dq int32
	var ai, D, dr, ds, dt, E, aj, ak, du, P, dv, by, al, dw, dx, aM int32
	var dy, bz, aN, dz, am, dA, dB, bA, dC, bB, bC, bD, dD, aO, an, aP int32
	var dE, dF, dG, aQ, aR, aS, aT, dH, dI, dJ, dK, dL, dM, ao, dN, dO int32
	var dP, dQ, aU, bE, bF, bG, bH, dR, bI, ap, aq, Q, ar, as, at, dS int32
	var F, R, S, T, U, V, W, dT, dU, dV, bJ, aV, aW, aX, aY, aZ int32
	var a0, dW, dX, au, dY, dZ, d0, av, a1, a2, a3, a4, a5, a6, d1, d2 int32
	var d3, bK, bL, bM, bN, bO, bP, bQ, d4, d5, a7, d6, d7, d8, k, l int32
	var n, o, p, q, r, s, d9, ea, eb, ec, ed, ee, x, ef, eg, eh int32
	t = 0
	bR = m.G1
	if bR == 2 {
		goto g
	}
	c = l0
	a8 = t
	G = t
	v = t
	H = t
	I = t
	w = t
h:
	b3 = m.G1
	if b3 == 2 {
		goto i
	}
	h = t
j:
	ca = m.G1
	if ca != 0 {
		goto k
	}
	y = base.B2i32(c == 0)
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	aw = y
	J = G
	K = H
n:
	cd = m.G1
	if cd == 0 {
		goto o
	}
	ay = aw
	az = I
p:
	ce = m.G1
	bc = 0
	if base.B2i32(ce == bc)|base.B2i32(h == bc) != 0 {
		goto q
	}
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	bd = ay
	be = az
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	d = bd
	aA = J
	i = v
	e = K
	f = be
	Y = w
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	aB = aA
	g = Y
x:
	cl = m.G1
	if cl == 0 {
		goto y
	}
	Z = aB
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	aa = c
	aC = d
	aD = Z
B:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
D:
	cW = m.G1
	if cW == 0 {
		goto E
	}
	j = aa
	aG = aC
	aH = aD
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	aI = aG
	A = aH
	B = e
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	aK = aI
J:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	c2 = m.G1
	if c2 == 0 {
		goto M
	}
	ac = aK
N:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	ae = f
P:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
R:
	aU = j
	bE = ac
	bF = A
	bG = B
	bH = ae
S:
	dR = m.G1
	if dR != 0 {
		goto T
	}
	bI = aU
U:
	ap = aU
	aq = bE
	Q = bI
	ar = bG
	as = bH
	at = g
b:
	dS = m.G1
	if dS == 0 {
		goto V
	}
	F = ap
	R = aq
	S = Q
	T = i
	U = ar
	V = as
	W = at
c:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
X:
	dV = m.G1
	if dV == 0 {
		goto Y
	}
	bJ = F
	aV = R
	aW = S
	aX = T
	aY = U
	aZ = V
	a0 = W
Z:
	dW = m.G1
	if dW == 0 {
		goto aa
	}
	au = bJ
ab:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
ad:
	d0 = m.G1
	if d0 == 0 {
		goto ae
	}
	av = au
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
af:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 6) != 0 {
		goto ag
	}
ah:
	d3 = m.G1
	if d3 == 0 {
		goto ai
	}
	bK = av
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
aj:
	d4 = m.G1
	if d4 == 0 {
		goto ak
	}
	a7 = bK
al:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(h == 7) != 0 {
		goto am
	}
an:
	d8 = m.G1
	if d8 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 28
	bV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	c = bW
	a8 = bX
	G = bY
	v = b2
	H = bZ
	I = b0
	w = b1
	goto h
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = s
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 28
	m.StepsLeft = b
	return 0
i:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	h = b9
	goto j
k:
	y = a8
	goto l
m:
	if y != 0 {
		F = c
		R = y
		S = G
		T = v
		U = H
		V = I
		W = w
		goto c
	}
	if c&3 != 0 {
		F = c
		R = y
		S = G
		T = v
		U = H
		V = I
		W = w
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if cc&31 != 12 {
		F = c
		R = y
		S = G
		T = v
		U = H
		V = I
		W = w
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ba = a9 & -2
	aw = ba
	J = a9
	K = ba
	goto n
o:
	L = aw
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = base.B2i32(L == 27758980)
	if L == 27758980 {
		bd = L
		be = bb
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ax != 0 {
		L = ax
		goto ap
	}
	ay = ax
	az = bb
	goto p
q:
	m.StepsLeft = b - 1
	Fn5139(m, K, 27758980)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		k = c
		l = ay
		n = J
		o = v
		p = K
		q = az
		r = w
		s = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	X = c + 20
	if J&1 == 0 {
		goto aq
	}
	z = X
ar:
	if z == 0 {
		bJ = c
		aV = z
		aW = J
		aX = v
		aY = K
		aZ = X
		a0 = w
		goto Z
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[31]))))
	d = z
	aA = 0
	i = bf & 16
	e = bf
	f = X
	Y = z + 196836
	goto v
aq:
	ci = *(*int32)(unsafe.Add(a, uint32(X)))
	z = ci
	goto ar
w:
	if i != 0 {
		ap = c
		aq = d
		Q = aA
		ar = e
		as = f
		at = Y
		goto b
	}
	ck = e | 16
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ck)
	aB = c
	g = e & 3
	goto x
y:
	switch g {
	case 0:
		goto as
	default:
	case 3:
		ap = c
		aq = d
		Q = aB
		ar = e
		as = f
		at = g
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, _consts[28]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+24)))
	Z = base.B2i32(cn != d)
	goto z
as:
	bg = e | 19
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = uint8(bg)
	aU = c
	bE = d
	bF = bg
	bG = e
	bH = f
	goto S
A:
	if Z != 0 {
		j = c
		aG = d
		aH = Z
		goto F
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	cp = base.B2i32(bh&16 == 0)
	if bh&16 == 0 {
		ap = cp
		aq = d
		Q = c
		ar = e
		as = f
		at = g
		goto b
	}
	bi = 76
	cq = *(*int32)(unsafe.Add(a, uint32(d+bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(cq+24)))
	bk = bj + bi
	*(*int32)(unsafe.Add(a, uint32(bk))) = 5
	aa = bj
	aC = bk
	aD = c
	goto B
C:
	cs = m.G1
	if cs == 2 {
		goto at
	}
	aE = aa
au:
	cz = m.G1
	if cz == 2 {
		goto av
	}
	bl = 0
aw:
	cG = m.G1
	if cG == 0 {
		goto ax
	}
	aF = aE
ay:
	cI = m.G1
	bo = 0
	if base.B2i32(cI == bo)|base.B2i32(bl == bo) != 0 {
		goto az
	}
aA:
	cK = m.G1
	if cK == 0 {
		goto aB
	}
aC:
	br = 1
	cV = m.G1
	if cV == br {
		k = aa
		l = aC
		n = aD
		o = i
		p = e
		q = f
		r = g
		s = br
		goto a
	}
	goto D
at:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aE = cy
	goto au
aD:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + bq
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aF
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + bq
	goto aC
av:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	bl = cF
	goto aw
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	bn = 8
	*(*int32)(unsafe.Add(a, uint32(bm+16))) = bn
	cH = *(*int32)(unsafe.Add(a, uint32(bm+bn)))
	aF = cH
	goto ay
az:
	bp = 1
	m.StepsLeft = b - 1
	Fn12436(m, aF, bp)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == bp {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if cY&31 != 12 {
		av = j
		a1 = aG
		a2 = aH
		a3 = i
		a4 = e
		a5 = f
		a6 = g
		goto af
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bt = bs & -2
	aI = bt
	A = bs
	B = bt
	goto H
I:
	ab = aI
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 27758980 {
		ac = ab
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if aJ != 0 {
		ab = aJ
		goto aE
	}
	aK = aJ
	goto J
K:
	m.StepsLeft = b - 1
	Fn5139(m, B, 27758980)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = j
		l = aK
		n = A
		o = i
		p = B
		q = f
		r = g
		s = 2
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if A&1 == 0 {
		goto aF
	}
	ad = f
aG:
	if ad == 0 {
		bK = j
		bL = ac
		bM = A
		bN = i
		bO = B
		bP = ad
		bQ = g
		goto aj
	}
	ae = ad
	goto P
aF:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = c4
	goto aG
Q:
	bu = 2
	aL = 0
	c6 = m.G1
	if c6 == bu {
		goto aH
	}
	N = ae
	O = bu
	bv = aL
	bw = aL
aI:
	df = m.G1
	if df == 2 {
		goto aJ
	}
	ag = aL
aK:
	dm = m.G1
	if dm == 0 {
		goto aL
	}
	ah = bv
	C = bw
aM:
	dq = m.G1
	if dq == 0 {
		goto aN
	}
	E = N
	aj = O
	ak = ah
aO:
	du = m.G1
	if du == 0 {
		goto aP
	}
	P = aj
aQ:
	dv = m.G1
	by = 0
	if base.B2i32(dv == by)|base.B2i32(ag == by) != 0 {
		goto aR
	}
	aM = ak
aS:
	dy = m.G1
	if dy == 0 {
		bC = P
		bD = aM
		goto aT
	}
	bz = P
	aN = aM
aU:
	dz = m.G1
	if dz != 0 {
		goto aV
	}
	am = C + 12
aW:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ag == 1) != 0 {
		goto aX
	}
	bB = aN
aY:
	bC = am
	bD = bB
aT:
	dD = m.G1
	if dD == 0 {
		goto aZ
	}
	aO = E
	an = bC
	aP = bD
e:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(ag == 2) != 0 {
		goto a0
	}
a1:
	dG = m.G1
	if dG == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dQ = m.G1
	if dQ == 1 {
		k = j
		l = ac
		n = A
		o = i
		p = B
		q = ae
		r = g
		s = 3
		goto a
	}
	goto R
aH:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(af)))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(af)+12))
	de = *(*int32)(unsafe.Add(a, uint32(af)+4))
	N = db
	O = de
	bv = dc
	bw = dd
	goto aI
d:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = aT
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = C
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
	goto f
aJ:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ag = dl
	goto aK
aL:
	dn = m.G0
	bx = dn - 16
	m.G0 = bx
	m.StepsLeft = b - 1
	do = Fn11172(m)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(do+24)))
	ah = base.B2i32(dp == N)
	C = bx
	goto aM
aN:
	if ah != 0 {
		aO = N
		an = O
		aP = ah
		goto e
	}
	ai = N
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[32])))
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(C)+12)) = O
		dt = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[31]))))
		E = ai
		aj = base.B2i32(dt&7 != 2)
		ak = D
		goto aO
	}
	m.StepsLeft = b - 1
	dr = Fn11172(m)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(dr+24)))
	if D != ds {
		ai = D
		goto a3
	}
	aO = D
	an = O
	aP = D
	goto e
aP:
	if aj != 0 {
		bz = aj
		aN = ak
		goto aU
	}
	P = C + 12
	goto aQ
aR:
	al = 0
	m.StepsLeft = b - 1
	dw = Fn4883(m, E, -1, P, al, al, al)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aQ = E
		aR = P
		aS = ak
		aT = al
		goto d
	}
	aM = dw
	goto aS
aV:
	am = bz
	goto aW
aX:
	m.StepsLeft = b - 1
	dB = Fn4897(m, E, -1, am, 0)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dC = m.G1
	if dC == bA {
		aQ = E
		aR = am
		aS = aN
		aT = bA
		goto d
	}
	bB = dB
	goto aY
aZ:
	m.G0 = C + 16
	goto f
a0:
	m.StepsLeft = b - 1
	Fn5273(m, an)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aQ = aO
		aR = an
		aS = aP
		aT = 2
		goto d
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bI = bF
	goto U
V:
	m.StepsLeft = b
	return Q
W:
	m.StepsLeft = b - 1
	Fn5140(m, F, 25220606)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		k = F
		l = R
		n = S
		o = T
		p = U
		q = V
		r = W
		s = 4
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dX = *(*int32)(unsafe.Add(a, _consts[33]))
	au = dX
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5099(m, au, 25220515, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = au
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 5
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn5140(m, av, 25220606)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = av
		l = a1
		n = a2
		o = a3
		p = a4
		q = a5
		r = a6
		s = 6
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	d5 = *(*int32)(unsafe.Add(a, _consts[33]))
	a7 = d5
	goto al
am:
	m.StepsLeft = b - 1
	Fn5099(m, a7, 25220515, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		k = a7
		l = bL
		n = bM
		o = bN
		p = bO
		q = bP
		r = bQ
		s = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5001(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bH, bI, bJ, bK, bL, f, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var e, P, a2, Q, R, a3, l, i, j, bV, bW, bX, bY, bZ, b0, b1 int32
	var n, b2, b3, a4, v, S, b4, b5, a5, a6, ab, aH, w, b6, T, b7 int32
	var a7, aI, aJ, aK, b8, a8, b9, ca, ac, ad, cb, a9, cc, aL, ae, U int32
	var cd, x, ba, bb, bc, bd, be, bf, y, o, z, bg, bh, p, q, A int32
	var ce, bi, cf, cg, bj, ch, af, ag, ci, aM, cj, ck, cl, cm, cn, ah int32
	var co, cp, cq, cr, ai, aN, aO, aP, cs, ct, cu, cv, cw, cx, cy, cz int32
	var bk, bl, cA, cB, bm, cC, cD, cE, cF, cG, cH, cI, aj, cJ, cK, cL int32
	var bn, bo, cM, ak, cN, al, d, am, cO, bp, bq, br, aQ, cP, bs, cQ int32
	var cR, cS, cT, cU, aR, cV, cW, c, bt, cX, cY, cZ, c0, c1, c2, c3 int32
	var B, c4, aS, c5, c6, bu, bv, aT, c7, bw, c8, c9, bx, da, db, C int32
	var dc, dd, by, de, df, dg, dh, di, dj, dk, dl, dm, bz, dn, do, bA int32
	var dp, V, W, dq, dr, ds, dt, du, dv, aU, dw, dx, dy, dz, dA, bB int32
	var X, dB, bC, an, dC, bD, ao, ap, aq, dD, bE, dE, dF, aV, dG, aW int32
	var ar, as, at, au, av, aw, ax, dH, dI, ay, dJ, dK, dL, Y, Z, az int32
	var aA, aB, aC, aD, aE, dM, dN, dO, r, dP, D, E, F, G, H, I int32
	var J, K, L, dQ, dR, dS, dT, dU, dV, g, dW, dX, dY int32
	var dZ, k, s, d0, t, d1, d2, aX, aY, d3, aZ, a0, bF, d4, aa, N float64
	var a1, bG, u, aF, aG, O float64
	h = 0
	bH = m.G1
	if bH == 2 {
		goto j
	}
	e = l0
	P = h
	a2 = h
	Q = h
	R = h
	a3 = h
	l = h
	k = float64(0)
	i = h
	j = h
k:
	bV = m.G1
	if bV == 2 {
		goto l
	}
	n = h
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	v = a2
	S = a3
o:
	b4 = m.G1
	if b4 == 0 {
		goto p
	}
	ab = v
	aH = Q
	w = R
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	aJ = P
	aK = aH
s:
	b8 = m.G1
	a8 = 0
	if base.B2i32(b8 == a8)|base.B2i32(n == a8) != 0 {
		goto t
	}
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	ac = aJ
	ad = aK
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	ae = e
	U = ab
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	bc = ae
	bd = U
	be = ad
	bf = w
	y = l
	o = i
	z = j
A:
	bg = bc
	bh = ac
	p = bd
	q = be
	A = bf
	s = k
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = m.G1
	if ce == 0 {
		goto C
	}
	af = bg
	ag = bh
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 1) != 0 {
		goto E
	}
	ak = af
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	d = ak
	am = ag
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	aQ = am
J:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 2) != 0 {
		goto K
	}
	a1 = s
L:
	dA = m.G1
	if dA == 0 {
		goto M
	}
	X = aQ
	u = a1
e:
	dB = m.G1
	if dB == 0 {
		goto N
	}
	ao = X
	ap = q
	aq = A
O:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
	aV = p
Q:
	dG = m.G1
	if dG == 0 {
		bg = d
		bh = ao
		p = aV
		q = ap
		A = aq
		s = u
		goto B
	}
	aW = d
	ar = ao
	as = aV
	at = ap
	au = aq
	av = y
	aF = u
	aw = o
	ax = z
g:
	dH = m.G1
	if dH == 0 {
		goto R
	}
	ay = aW
S:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(n == 4) != 0 {
		goto T
	}
U:
	dL = m.G1
	if dL == 0 {
		goto V
	}
	Y = ay
	Z = ar
	az = as
	aA = at
	aB = au
	aC = av
	aG = aF
	aD = aw
	aE = ax
f:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(n == 5) != 0 {
		goto W
	}
X:
	dO = m.G1
	if dO == 0 {
		goto Y
	}
	r = Z
a:
	dP = m.G1
	if dP == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 44
	bL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dZ = *(*float64)(unsafe.Add(a, uint32(f)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = bM
	P = bU
	a2 = bN
	Q = bO
	R = bP
	a3 = bQ
	l = bR
	k = dZ
	i = bS
	j = bT
	goto k
b:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = L
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = J
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = K
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 44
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
	n = b1
	goto m
n:
	b3 = m.G0
	a4 = b3 - 16
	m.G0 = a4
	v = base.B2i32(e == 0)
	S = a4
	goto o
p:
	if v != 0 {
		Y = e
		Z = P
		az = v
		aA = Q
		aB = R
		aC = l
		aG = k
		aD = i
		aE = j
		goto f
	}
	if e&3 != 0 {
		Y = e
		Z = P
		az = v
		aA = Q
		aB = R
		aC = l
		aG = k
		aD = i
		aE = j
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b5&31 != 12 {
		Y = e
		Z = P
		az = v
		aA = Q
		aB = R
		aC = l
		aG = k
		aD = i
		aE = j
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a6 = a5 & -2
	ab = a6
	aH = a6
	w = a5
	goto q
r:
	T = aH
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = base.B2i32(T == 27759812)
	if T == 27759812 {
		ac = b7
		ad = T
		goto w
	}
	a7 = T + 52
	aI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if aI != 0 {
		T = aI
		goto aa
	}
	aJ = a7
	aK = aI
	goto s
t:
	m.StepsLeft = b - 1
	Fn5139(m, ab, 27759812)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		D = e
		E = aJ
		F = ab
		G = aK
		H = w
		I = l
		O = k
		J = i
		K = j
		L = 0
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a9 = e + 20
	if w&1 == 0 {
		goto ab
	}
	aL = a9
ac:
	ae = aL
	U = base.B2i32(aL == 0)
	goto y
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(a9)))
	aL = cc
	goto ac
z:
	if U != 0 {
		aW = ae
		ar = ac
		as = U
		at = ad
		au = w
		av = l
		aF = k
		aw = i
		ax = j
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(ae)))
	ba = base.B2i32(x == 10)
	if x == 10 {
		aW = ba
		ar = ac
		as = U
		at = ad
		au = w
		av = x
		aF = k
		aw = i
		ax = j
		goto g
	}
	bb = 0
	bc = ba
	bd = 1
	be = bb
	bf = bb
	y = x
	o = x + 12
	z = x + 20
	goto A
C:
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if bi&8192 == 0 {
		goto ad
	}
	if uint32(q) < uint32(int32(uint32(bi)>>15)&127) {
		bj = o
		goto h
	}
ae:
	r = p
	goto a
h:
	ch = *(*int32)(unsafe.Add(a, uint32(bj+A)))
	af = ch
	ag = 2
	goto D
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if cf <= q {
		goto ae
	}
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = cg
	goto h
E:
	aM = 0
	cj = m.G1
	if cj == 2 {
		goto af
	}
	ai = af
	aN = 3121
	aO = aM
	aP = aM
ag:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto ah
	}
	bk = aM
ai:
	if base.B2i32(cs == 0)|base.B2i32(bk == 0) != 0 {
		goto aj
	}
	bm = ai
ak:
	cC = m.G1
	if cC == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = 1
	cM = m.G1
	if cM == bo {
		D = af
		E = ag
		F = p
		G = q
		H = A
		I = y
		O = s
		J = o
		K = z
		L = bo
		goto b
	}
	ak = bn
	goto F
af:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	cp = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = co
	aN = cp
	aO = cq
	aP = cr
	goto ag
am:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = bl
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aP
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	bn = 0
	goto i
ah:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	bk = cz
	goto ai
aj:
	bl = 0
	m.StepsLeft = b - 1
	cA = Fn10930(m, ai, aN, aO, aP, 10, bl)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto am
	}
	bm = cA
	goto ak
al:
	bn = bm
	goto i
G:
	if ak == 10 {
		goto an
	}
	al = ak
ao:
	if al == 2 {
		r = ag
		goto a
	}
	d = al
	am = base.B2i32(al == 0)
	goto H
an:
	al = 2
	goto ao
I:
	if am != 0 {
		X = am
		u = s
		goto e
	}
	bp = d & 3
	if bp != 0 {
		X = bp
		u = s
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = base.B2i32(bq&31 != 4)
	if bq&31 != 4 {
		X = br
		u = s
		goto e
	}
	aQ = br
	goto J
K:
	bs = 0
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	c = d
	bt = bs
	t = float64(0)
aq:
	cX = m.G1
	if cX == 2 {
		goto ar
	}
	B = bs
as:
	c4 = m.G1
	if c4 != 0 {
		goto at
	}
	aS = base.B2i32(c == 0)
au:
	c5 = m.G1
	if c5 == 0 {
		goto av
	}
	aT = aS
aw:
	c7 = m.G1
	bw = 0
	if base.B2i32(c7 == bw)|base.B2i32(B == bw) != 0 {
		goto ax
	}
ay:
	c9 = m.G1
	if c9 == 0 {
		goto az
	}
	bx = aT
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	C = bx
aC:
	dc = m.G1
	if dc == 0 {
		goto aD
	}
aE:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(B == 1) != 0 {
		goto aF
	}
	aX = t
aG:
	df = m.G1
	if df == 0 {
		goto aH
	}
	aY = aX
aI:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(B == 2) != 0 {
		goto aJ
	}
	aZ = aY
aK:
	di = m.G1
	if di == 0 {
		goto aL
	}
	a0 = aZ
aM:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(B == 3) != 0 {
		goto aN
	}
aO:
	dl = m.G1
	if dl == 0 {
		goto aP
	}
	bF = a0
aQ:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(B == 4) != 0 {
		goto aR
	}
	bA = c
aS:
	dp = m.G1
	if dp == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dz = m.G1
	if dz == 1 {
		D = d
		E = aQ
		F = p
		G = q
		H = A
		I = y
		O = s
		J = o
		K = z
		L = 2
		goto b
	}
	a1 = N
	goto L
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aR)))
	d0 = *(*float64)(unsafe.Add(a, uint32(aR)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	c = cV
	bt = cW
	t = d0
	goto aq
d:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = W
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = c
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = V
	*(*float64)(unsafe.Add(a, uint32(aU)+8)) = aa
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	N = float64(0)
	goto c
ar:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	B = c3
	goto as
at:
	aS = bt
	goto au
av:
	if aS == 0 {
		goto aU
	}
aV:
	bu = 0
	bv = base.B2i32(c&1 == bu)
	if bv == bu {
		goto aW
	}
	aT = bv
	goto aw
aU:
	c6 = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		bx = c6
		goto aA
	}
	goto aV
aW:
	N = base.F64_convert_i32_s(c >> 1)
	goto c
ax:
	m.StepsLeft = b - 1
	Fn5161(m, c, 25187920)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		V = aT
		aa = t
		W = 0
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	C = db&31 - 4
	goto aC
aD:
	switch C {
	case 0:
		goto aX
	case 1:
		a0 = t
		goto aM
	default:
		bF = t
		goto aQ
	case 6:
	case 11:
		aY = t
		goto aI
	}
	goto aE
aX:
	d1 = *(*float64)(unsafe.Add(a, uint32(c+12)))
	N = d1
	goto c
aF:
	m.StepsLeft = b - 1
	d2 = Fn4295(m, c)
	a = m.M
	b = m.StepsLeft
	by = 1
	de = m.G1
	if de == by {
		V = C
		aa = t
		W = by
		goto d
	}
	aX = d2
	goto aG
aH:
	N = aX
	goto c
aJ:
	m.StepsLeft = b - 1
	d3 = Fn7722(m, c)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		V = C
		aa = aY
		W = 2
		goto d
	}
	aZ = d3
	goto aK
aL:
	N = aZ
	goto c
aN:
	m.StepsLeft = b - 1
	Fn5161(m, c, 25187920)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		V = C
		aa = a0
		W = 3
		goto d
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bz = 4
	m.StepsLeft = b - 1
	dn = Fn7699(m, c, bz, 25187920, 3505)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		V = C
		aa = bF
		W = bz
		goto d
	}
	bA = dn
	goto aS
aT:
	d4 = *(*float64)(unsafe.Add(a, uint32(bA+12)))
	N = d4
	goto c
M:
	bG = base.F64_abs(a1)
	bB = base.F64_ne(bG, math.Float64frombits(uint64(0x7ff0000000000000)))
	if bB != 0 {
		X = bB
		u = bG
		goto e
	}
	r = d
	goto a
N:
	bC = d & 1
	if bC == 0 {
		goto aY
	}
	bD = bC
aZ:
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	ao = bD
	ap = q + 1
	aq = A + 4
	goto O
aY:
	an = 2
	if d == 0 {
		r = an
		goto a
	}
	if d&2 != 0 {
		r = an
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if dC&31 != 10 {
		r = an
		goto a
	}
	bD = an
	goto aZ
P:
	bE = 1
	m.StepsLeft = b - 1
	dE = Fn10915(m, p, 43, bE, S)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == bE {
		D = d
		E = ao
		F = p
		G = ap
		H = aq
		I = y
		O = u
		J = o
		K = z
		L = 3
		goto b
	}
	aV = dE
	goto Q
R:
	dI = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = dI
	goto S
T:
	m.StepsLeft = b - 1
	Fn5099(m, ay, 25235149, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		D = ay
		E = ar
		F = as
		G = at
		H = au
		I = av
		O = aF
		J = aw
		K = ax
		L = 4
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn5140(m, Y, 25235181)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		D = Y
		E = Z
		F = az
		G = aA
		H = aB
		I = aC
		O = aG
		J = aD
		K = aE
		L = 5
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.G0 = S + 16
	m.StepsLeft = b
	return r
}
func Fn5196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aU, aV, aW, aX, aY, p, aZ, a0, a1, a2, a3, a4, a5, c, d int32
	var at, q, r, au, s, a6, a7, a8, a9, ba, bb, bc, f, bd, be, av int32
	var B, C, bf, aw, bg, ax, bh, bi, D, bj, bk, ay, az, aA, aB, t int32
	var ae, u, bl, E, bm, aC, af, ag, ah, bn, aD, bo, bp, F, aE, bq int32
	var aF, br, G, bs, aG, aH, H, ai, e, g, bt, U, aj, ak, bu, bv int32
	var bw, al, bx, aI, by, V, bz, am, y, W, I, bA, an, ao, bB, bC int32
	var ap, bD, aJ, aq, v, o, bE, bF, bG, bH, aK, z, X, bI, bJ, Y int32
	var Z, aa, ab, ac, bK, J, K, L, N, O, bL, bM, bN, A, P, Q int32
	var R, S, bO, bP, bQ, aL, aM, aN, aO, aP, bR, bS, aQ, T, ad, bT int32
	var aR, ar, bU, aS, aT, as, bV, bW, bX, h, i, j, k, l, n, bY int32
	var bZ, b0, b1, b2, b3, w, b4, b5, b6 int32
	x = 0
	aU = m.G1
	if aU == 2 {
		goto i
	}
	c = l0
	d = l1
	at = x
	q = x
	r = x
	au = x
	s = x
j:
	a6 = m.G1
	if a6 == 2 {
		goto k
	}
	f = x
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	B = at
	C = au
n:
	bf = m.G1
	if B != 0 {
		goto o
	}
	aw = 1
p:
	if aw == 0 {
		Y = d
		Z = B
		aa = q
		ab = r
		ac = s
		goto c
	}
	bg = m.G1
	ax = 0
	if base.B2i32(bg == ax)|base.B2i32(f == ax) != 0 {
		goto q
	}
	D = B
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	aB = D
	t = q
	ae = r
	u = s
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	ag = aB
	ah = ae
v:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	F = ag
	aE = ah
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	H = F
	ai = t
	e = aE
	g = u
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	ak = ai
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	bw = m.G1
	if bw == 0 {
		goto G
	}
	al = ak
H:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	y = d
	W = H
	I = al
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	ao = W
L:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	ap = ao
g:
	bD = m.G1
	if bD == 0 {
		goto O
	}
	v = ap
	o = I
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
d:
	bH = m.G1
	if bH == 0 {
		goto T
	}
	X = y
U:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	Y = X
	Z = v
	aa = o
	ab = e
	ac = g
c:
	bK = m.G1
	if bK == 0 {
		goto X
	}
	J = Y
	K = Z
	L = aa
	N = ab
	O = ac
e:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	A = J
	P = K
	Q = L
	R = N
	S = O
f:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
ac:
	bQ = m.G1
	if bQ == 0 {
		goto ad
	}
	aL = A
	aM = P
	aN = Q
	aO = R
	aP = S
ae:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	as = aL
ag:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 28
	aY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aZ
	d = a5
	at = a0
	q = a1
	r = a2
	au = a3
	s = a4
	goto j
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = n
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 28
	m.StepsLeft = b
	return 0
k:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	f = bc
	goto l
m:
	be = m.G0
	av = be - 16
	m.G0 = av
	B = base.B2i32(c == d)
	C = av
	goto n
o:
	aw = bf
	goto p
q:
	m.StepsLeft = b - 1
	bh = Fn7670(m, c, d)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		h = d
		i = B
		j = q
		k = r
		l = s
		n = 0
		goto a
	}
	D = bh
	goto r
s:
	if c == 0 {
		J = d
		K = D
		L = q
		N = r
		O = s
		goto e
	}
	if c&3 != 0 {
		J = d
		K = D
		L = q
		N = r
		O = s
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&31 != 12 {
		J = d
		K = D
		L = q
		N = r
		O = s
		goto e
	}
	ay = c + 16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = az & -2
	aB = ay
	t = az
	ae = aA
	u = aA
	goto t
u:
	E = ae
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = base.B2i32(E == 27760416)
	if E == 27760416 {
		F = bm
		aE = E
		goto z
	}
	aC = E + 52
	af = *(*int32)(unsafe.Add(a, uint32(aC)))
	if af != 0 {
		E = af
		goto ak
	}
	ag = aC
	ah = af
	goto v
w:
	m.StepsLeft = b - 1
	Fn5139(m, u, 27760416)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bo = m.G1
	if bo == aD {
		h = d
		i = ag
		j = t
		k = ah
		l = u
		n = aD
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aF = c + 20
	if t&1 == 0 {
		goto al
	}
	G = aF
am:
	if d == 0 {
		A = d
		P = F
		Q = t
		R = G
		S = u
		goto f
	}
	if d&3 != 0 {
		A = d
		P = F
		Q = t
		R = G
		S = u
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 != 12 {
		A = d
		P = F
		Q = t
		R = G
		S = u
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	H = aH
	ai = aH
	e = G
	g = aG
	goto B
al:
	br = *(*int32)(unsafe.Add(a, uint32(aF)))
	G = br
	goto am
C:
	U = ai
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27760416 {
		al = U
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aj != 0 {
		U = aj
		goto an
	}
	ak = aj
	goto D
E:
	m.StepsLeft = b - 1
	Fn5139(m, H, 27760416)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		h = d
		i = H
		j = ak
		k = e
		l = g
		n = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aI = d + 20
	if g&1 == 0 {
		goto ao
	}
	V = aI
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if bz != 2 {
		aL = V
		aM = H
		aN = al
		aO = e
		aP = g
		goto ae
	}
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	y = V
	W = base.B2i32(am == 0)
	I = am
	goto J
ao:
	by = *(*int32)(unsafe.Add(a, uint32(aI)))
	V = by
	goto ap
K:
	if W != 0 {
		ap = W
		goto g
	}
	an = I & 3
	if an != 0 {
		ap = an
		goto g
	}
	ao = an
	goto L
M:
	m.StepsLeft = b - 1
	Fn5669(m, c, I)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = y
		i = ao
		j = I
		k = e
		l = g
		n = 3
		goto a
	}
	goto N
O:
	aJ = 4
	aq = *(*int32)(unsafe.Add(a, uint32(y+aJ)))
	*(*int32)(unsafe.Add(a, uint32(e+aJ))) = aq
	v = base.B2i32(aq == 0)
	o = aq
	goto P
Q:
	if v != 0 {
		goto d
	}
	if o&3 != 0 {
		goto d
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5669(m, c, o)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = y
		i = v
		j = o
		k = e
		l = g
		n = 4
		goto a
	}
	goto d
T:
	aK = 8
	z = *(*int32)(unsafe.Add(a, uint32(y+aK)))
	*(*int32)(unsafe.Add(a, uint32(e+aK))) = z
	if z == 0 {
		Y = z
		Z = v
		aa = o
		ab = e
		ac = g
		goto c
	}
	if z&3 != 0 {
		Y = z
		Z = v
		aa = o
		ab = e
		ac = g
		goto c
	}
	X = z
	goto U
V:
	m.StepsLeft = b - 1
	Fn5669(m, c, X)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		h = X
		i = v
		j = o
		k = e
		l = g
		n = 5
		goto a
	}
	goto W
X:
	m.G0 = C + 16
	m.StepsLeft = b
	return c
Y:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25248635)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		h = J
		i = K
		j = L
		k = N
		l = O
		n = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn5140(m, A, 25248635)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = A
		i = P
		j = Q
		k = R
		l = S
		n = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bS = *(*int32)(unsafe.Add(a, _consts[30]))
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	T = c + 4
b:
	ad = *(*int32)(unsafe.Add(a, uint32(T)))
	if ad == 0 {
		goto aq
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if bT&8220 != 0 {
		goto ar
	}
	aS = ad
as:
	aT = aS
at:
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	as = bS
	goto ag
h:
	switch c {
	case 0:
		T = 28518452
		goto b
	default:
	case 2:
		goto au
	case 6:
		goto av
	}
	if c&1 != 0 {
		goto aw
	}
	aQ = 28520028
ax:
	T = aQ
	goto b
av:
	T = 28518448
	goto b
au:
	T = 28518444
	goto b
aw:
	aQ = 28518380
	goto ax
aq:
	aT = 0
	goto at
ar:
	aR = ad
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if bU&8220 != 0 {
		aR = ar
		goto ay
	}
	aS = ar
	goto as
ah:
	m.StepsLeft = b - 1
	Fn5099(m, as, 25387173, C)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = as
		i = aM
		j = aN
		k = aO
		l = aP
		n = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bj, bk, bl, bm, bn, e, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var i, c, d, ay, K, az, y, aA, X, bx, by, bz, bA, bB, bC, bD int32
	var f, bE, aB, Y, bF, L, z, C, bG, aC, bH, aD, bI, bJ, Z, bK int32
	var g, bL, bM, D, bN, aE, bO, bP, aF, bQ, aa, bR, j, bS, aG, E int32
	var F, bT, aH, aI, N, A, G, aJ, aK, bU, aL, B, O, bV, aM, ab int32
	var ac, ad, bW, aN, bX, bY, bZ, b0, b1, ae, b2, b3, b4, H, af, aO int32
	var b5, b6, b7, b8, b9, ca, cb, ag, cc, cd, P, aP, ce, aQ, aR, cf int32
	var cg, ch, ci, ah, cj, aS, ck, cl, aT, aU, cm, cn, co, cp, cq, cr int32
	var ai, cs, ct, cu, cv, cw, v, cx, w, cy, cz, Q, cA, cB, cC, R int32
	var cD, aV, aj, aW, aX, cE, aY, aZ, a0, I, a1, x, a2, cF, cG, S int32
	var T, cH, a3, cI, cJ, a4, cK, cL, U, J, cM, a5, cN, cO, ak, cP int32
	var a6, al, a7, a8, cQ, cR, a9, am, an, ao, ap, aq, cS, cT, V, cU int32
	var cV, cW, ar, ba, bb, bc, bd, be, cX, cY, cZ, c0, c1, c2, as, c3 int32
	var c4, c5, W, at, au, c6, c7, c8, c9, da, db, dc, av, dd, bf, de int32
	var df, aw, dg, bg, dh, di, bh, bi, dj, dk, dl, dm, dn, do, ax, dp int32
	var dq, dr, ds, dt, k, l, n, o, p, q, r, s, t, du, dv, dw int32
	var dx, dy, dz, h, dA, dB, dC int32
	u = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	i = l0
	c = l1
	d = l2
	ay = u
	K = u
	az = u
	y = u
	aA = u
	X = u
g:
	bx = m.G1
	if bx == 2 {
		goto h
	}
	f = u
i:
	bE = m.G1
	if bE == 0 {
		goto j
	}
	L = ay
	z = az
	C = aA
k:
	bG = m.G1
	if C != 0 {
		goto l
	}
	aC = 1
m:
	if aC != 0 {
		goto n
	}
	g = C
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	D = X
q:
	bN = m.G1
	if D != 0 {
		goto r
	}
	aE = 1
s:
	if aE != 0 {
		goto t
	}
	j = D
u:
	bS = m.G1
	if bS == 0 {
		goto v
	}
	E = L
	F = K
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	aH = d
	aI = E
y:
	N = i
	A = aH
	G = aI
	aJ = F
	aK = y
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto A
	}
	B = aJ
	O = aK
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	ad = O
D:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	cw = m.G1
	if cw == 0 {
		goto G
	}
	v = ad
H:
	cx = m.G1
	if cx != 0 {
		goto I
	}
	w = base.B2i32(v&8192 == 0)
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	Q = N
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	R = Q
P:
	cD = m.G1
	if cD == 0 {
		goto Q
	}
	aW = A
	aX = G
R:
	cE = m.G1
	if cE == 0 {
		goto S
	}
	aZ = c
	a0 = aW
T:
	I = R
	a1 = aZ
	x = a0
	a2 = aX
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto V
	}
	S = a1
	T = a2
W:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	a4 = S
Y:
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	U = a4
	J = T
aa:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	ak = U
ac:
	cP = m.G1
	if cP == 0 {
		goto ad
	}
	a7 = I
	a8 = x
ae:
	cQ = m.G1
	if cQ == 0 {
		goto af
	}
	a9 = a7
	am = ak
	an = a8
	ao = J
	ap = w
	aq = v
ag:
	cS = m.G1
	if cS == 0 {
		goto ah
	}
	V = a9
ai:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
ak:
	cW = m.G1
	if cW == 0 {
		goto al
	}
	ar = V
	ba = am
	bb = an
	bc = ao
	bd = ap
	be = aq
am:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
ao:
	dt = m.G1
	if dt == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 36
	bn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = bo
	c = bw
	d = bp
	ay = bq
	K = br
	az = bs
	y = bt
	aA = bu
	X = bv
	goto g
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = t
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 36
	m.StepsLeft = b
	return 0
h:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	f = bD
	goto i
j:
	aB = m.G0
	Y = aB - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = d
	bF = *(*int32)(unsafe.Add(a, _consts[34]))
	L = aB
	z = Y
	C = bF
	goto k
l:
	aC = bG
	goto m
n:
	bH = m.G1
	aD = 0
	if base.B2i32(bH == aD)|base.B2i32(f == aD) != 0 {
		goto aq
	}
	Z = C
ar:
	bK = m.G1
	if bK == 0 {
		goto as
	}
at:
	g = Z
	goto o
aq:
	m.StepsLeft = b - 1
	bI = Fn10027(m, 25198151, 15)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		k = i
		l = c
		n = d
		o = L
		p = K
		q = y
		r = C
		s = X
		t = 0
		goto a
	}
	Z = bI
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[34])) = Z
	goto at
p:
	bM = *(*int32)(unsafe.Add(a, _consts[35]))
	D = bM
	goto q
r:
	aE = bN
	goto s
t:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 1) != 0 {
		goto au
	}
	aa = D
av:
	bR = m.G1
	if bR == 0 {
		goto aw
	}
ax:
	j = aa
	goto u
au:
	m.StepsLeft = b - 1
	bP = Fn10027(m, 25293427, 8)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bQ = m.G1
	if bQ == aF {
		k = i
		l = c
		n = d
		o = L
		p = K
		q = y
		r = g
		s = D
		t = aF
		goto a
	}
	aa = bP
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[35])) = aa
	goto ax
v:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	E = base.B2i32(aG&31 != 3)
	F = aG
	goto w
x:
	if E != 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	if F&8192 != 0 {
		a9 = i
		am = c
		an = d
		ao = E
		ap = F
		aq = y
		goto ag
	}
b:
	if i <= 0 {
		ar = i
		ba = c
		bb = d
		bc = E
		bd = F
		be = y
		goto am
	}
	aH = c
	aI = i
	goto y
A:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aL
	O = base.B2i32(aL == 0)
	goto B
C:
	if O != 0 {
		ac = O
		goto c
	}
	aM = B & 3
	if aM != 0 {
		ac = aM
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab&31 == 3 {
		v = ab
		goto H
	}
	ac = ab
c:
	ad = ac
	goto D
E:
	aN = 0
	bX = m.G1
	if bX == 2 {
		goto ay
	}
	H = B
	af = 3
	aO = aN
az:
	b5 = m.G1
	if b5 == 2 {
		goto aA
	}
	ag = aN
aB:
	cc = m.G1
	cd = m.G1
	if cd != 0 {
		goto aC
	}
	P = base.B2i32(H != 10)
aD:
	if P != 0 {
		goto aE
	}
	aP = 1
aF:
	if aP != 0 {
		goto aG
	}
aH:
	ch = m.G1
	if ch == 0 {
		goto aI
	}
	ah = P
aJ:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(ag == 1) != 0 {
		goto aK
	}
aL:
	cl = m.G1
	if cl == 0 {
		goto aM
	}
aN:
	cv = m.G1
	if cv == 1 {
		k = N
		l = c
		n = A
		o = G
		p = B
		q = ad
		r = g
		s = j
		t = 2
		goto a
	}
	goto F
ay:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 12
	b1 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	H = b2
	af = b3
	aO = b4
	goto az
d:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aU
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = H
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aT
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	goto aN
aA:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ag = cb
	goto aB
aC:
	P = aO
	goto aD
aE:
	aP = cc
	goto aF
aG:
	ce = m.G1
	aQ = 0
	if base.B2i32(ce == aQ)|base.B2i32(ag == aQ) != 0 {
		goto aO
	}
aP:
	cg = m.G1
	if cg == 0 {
		goto aQ
	}
	goto aH
aO:
	aR = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, aR)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aT = P
		aU = aR
		goto d
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	ci = Fn5143(m, H)
	a = m.M
	b = m.StepsLeft
	ah = ci
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5142(m, H, ah, af)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ck = m.G1
	if ck == aS {
		aT = ah
		aU = aS
		goto d
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	w = B
	goto J
K:
	if w != 0 {
		R = N
		goto P
	}
	cz = *(*int32)(unsafe.Add(a, _consts[30]))
	Q = cz
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, Q, 25182001, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		k = Q
		l = c
		n = A
		o = G
		p = w
		q = v
		r = g
		s = j
		t = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aV = A + 4
	aj = G - 1
	if aj != 0 {
		N = R
		A = aV
		G = aj
		aJ = w
		aK = v
		goto z
	}
	aW = aV
	aX = aj
	goto R
S:
	aY = R<<2 + c
	aZ = aY
	a0 = aY - 4
	goto T
V:
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	S = cG
	T = z + 12
	goto W
X:
	a3 = 1
	m.StepsLeft = b - 1
	cI = Fn10999(m, S, g, a3, T)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == a3 {
		k = I
		l = S
		n = x
		o = T
		p = w
		q = v
		r = g
		s = j
		t = 4
		goto a
	}
	a4 = cI
	goto Y
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	U = cL
	J = z + 12
	goto aa
ab:
	a5 = 1
	m.StepsLeft = b - 1
	cN = Fn10999(m, U, j, a5, J)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == a5 {
		k = I
		l = U
		n = x
		o = J
		p = w
		q = v
		r = g
		s = j
		t = 5
		goto a
	}
	ak = cN
	goto ac
ad:
	a6 = x - 4
	al = I - 1
	if al != 0 {
		I = al
		a1 = ak
		x = a6
		a2 = J
		goto U
	}
	a7 = al
	a8 = a6
	goto ae
af:
	cR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.G0 = z + 16
	m.StepsLeft = b
	return cR
ah:
	cT = *(*int32)(unsafe.Add(a, _consts[30]))
	V = cT
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5099(m, V, 25287278, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		k = V
		l = am
		n = an
		o = ao
		p = ap
		q = aq
		r = g
		s = j
		t = 6
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cY = m.G1
	if cY == 2 {
		goto aR
	}
	W = ar
	at = 1
	au = -1
aS:
	c6 = m.G1
	if c6 == 2 {
		goto aT
	}
	av = 0
aU:
	dd = m.G1
	bf = 0
	if base.B2i32(dd == bf)|base.B2i32(av == bf) != 0 {
		goto aV
	}
	aw = W
aW:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(av == 1) != 0 {
		goto aX
	}
aY:
	di = m.G1
	if di == 0 {
		goto aZ
	}
a0:
	ds = m.G1
	if ds == 1 {
		k = ar
		l = ba
		n = bb
		o = bc
		p = bd
		q = be
		r = g
		s = j
		t = 7
		goto a
	}
	goto ao
aR:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	c4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	W = c3
	at = c4
	au = c5
	goto aS
e:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bi
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bh
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = au
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	goto a0
aT:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	av = dc
	goto aU
aV:
	m.StepsLeft = b - 1
	de = Fn10881(m, W, at, au)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bh = W
		bi = 0
		goto e
	}
	aw = de
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5273(m, aw)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dh = m.G1
	if dh == bg {
		bh = aw
		bi = bg
		goto e
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bs, bt, bu, bv, bw, d, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var i, c, e, aF, aG, aH, z, ab, L, bG, bH, bI, bJ, bK, bL, bM int32
	var f, bN, bO, ac, aI, N, v, A, bP, O, aJ, ad, P, Q, bQ, D int32
	var E, F, bR, aK, bS, aL, bT, bU, ae, bV, g, bW, bX, G, bY, aM int32
	var bZ, b0, aN, b1, af, b2, j, b3, aO, aP, R, B, H, aQ, aR, b4 int32
	var aS, C, S, b5, aT, ag, ah, ai, b6, aU, b7, b8, b9, ca, cb, aj int32
	var cc, cd, ce, I, ak, aV, cf, cg, ch, ci, cj, ck, cl, al, cm, cn int32
	var T, aW, co, aX, aY, cp, cq, cr, cs, am, ct, aZ, cu, cv, a0, a1 int32
	var cw, cx, cy, cz, cA, cB, an, cC, cD, cE, cF, cG, w, cH, x, cI int32
	var cJ, U, cK, cL, cM, V, cN, a2, ao, a3, a4, cO, a5, a6, a7, J int32
	var a8, y, a9, cP, cQ, W, X, cR, ba, cS, cT, bb, cU, cV, Y, K int32
	var cW, bc, cX, cY, ap, cZ, bd, aq, be, bf, c0, c1, bg, ar, as, at int32
	var au, av, aw, ax, c2, c3, Z, c4, c5, c6, ay, bh, bi, bj, bk, bl int32
	var bm, bn, c7, c8, c9, da, db, dc, az, dd, de, df, aa, aA, aB, dg int32
	var dh, di, dj, dk, dl, dm, aC, dn, bo, do, dp, aD, dq, bp, dr, ds int32
	var bq, br, dt, du, dv, dw, dx, dy, aE, dz, dA, dB, dC, dD, k, l int32
	var n, o, p, q, r, s, t, dE, dF, dG, dH, dI, dJ, h, dK, dL int32
	var dM int32
	u = 0
	bs = m.G1
	if bs == 2 {
		goto f
	}
	i = l0
	c = l1
	e = l2
	aF = u
	aG = u
	aH = u
	z = u
	ab = u
	L = u
g:
	bG = m.G1
	if bG == 2 {
		goto h
	}
	f = u
i:
	bN = m.G1
	if bN == 0 {
		goto j
	}
	N = aF
	v = aG
	A = aH
k:
	bP = m.G1
	if bP == 0 {
		goto l
	}
	D = e
	E = N
	F = ab
m:
	bR = m.G1
	if F != 0 {
		goto n
	}
	aK = 1
o:
	if aK != 0 {
		goto p
	}
	g = F
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	G = L
s:
	bY = m.G1
	if G != 0 {
		goto t
	}
	aM = 1
u:
	if aM != 0 {
		goto v
	}
	j = G
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	aO = D
	aP = E
y:
	R = i
	B = aO
	H = aP
	aQ = v
	aR = z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if b4 == 0 {
		goto A
	}
	C = aQ
	S = aR
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	ai = S
D:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	cG = m.G1
	if cG == 0 {
		goto G
	}
	w = ai
H:
	cH = m.G1
	if cH != 0 {
		goto I
	}
	x = base.B2i32(w&8192 == 0)
J:
	cI = m.G1
	if cI == 0 {
		goto K
	}
	U = R
L:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	cM = m.G1
	if cM == 0 {
		goto O
	}
	V = U
P:
	cN = m.G1
	if cN == 0 {
		goto Q
	}
	a3 = B
	a4 = H
R:
	cO = m.G1
	if cO == 0 {
		goto S
	}
	a6 = c
	a7 = a3
T:
	J = V
	a8 = a6
	y = a7
	a9 = a4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto V
	}
	W = a8
	X = a9
W:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	bb = W
Y:
	cU = m.G1
	if cU == 0 {
		goto Z
	}
	Y = bb
	K = X
aa:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	ap = Y
ac:
	cZ = m.G1
	if cZ == 0 {
		goto ad
	}
	be = J
	bf = y
ae:
	c0 = m.G1
	if c0 == 0 {
		goto af
	}
	bg = be
	ar = ap
	as = bf
	at = K
	au = x
	av = w
	aw = g
	ax = j
ag:
	c2 = m.G1
	if c2 == 0 {
		goto ah
	}
	Z = bg
ai:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
ak:
	c6 = m.G1
	if c6 == 0 {
		goto al
	}
	ay = Z
	bh = ar
	bi = as
	bj = at
	bk = au
	bl = av
	bm = aw
	bn = ax
am:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
ao:
	dD = m.G1
	if dD == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 36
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
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = bx
	c = bF
	e = by
	aF = bz
	aG = bA
	aH = bB
	z = bC
	ab = bD
	L = bE
	goto g
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = t
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 36
	m.StepsLeft = b
	return 0
h:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	f = bM
	goto i
j:
	bO = m.G0
	ac = bO - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = e
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	N = base.B2i32(aI&31 != 3)
	v = aI
	A = ac
	goto k
l:
	if N != 0 {
		P = e
		Q = N
		goto b
	}
	O = base.B2i32(e == 0)
	if e == 0 {
		P = e
		Q = O
		goto b
	}
	aJ = e & 3
	if aJ != 0 {
		P = aJ
		Q = O
		goto b
	}
	ad = v & 8192
	if ad != 0 {
		bg = i
		ar = c
		as = ad
		at = O
		au = v
		av = z
		aw = ab
		ax = L
		goto ag
	}
	P = ad
	Q = O
b:
	bQ = *(*int32)(unsafe.Add(a, _consts[36]))
	D = P
	E = Q
	F = bQ
	goto m
n:
	aK = bR
	goto o
p:
	bS = m.G1
	aL = 0
	if base.B2i32(bS == aL)|base.B2i32(f == aL) != 0 {
		goto aq
	}
	ae = F
ar:
	bV = m.G1
	if bV == 0 {
		goto as
	}
at:
	g = ae
	goto q
aq:
	m.StepsLeft = b - 1
	bT = Fn10027(m, 25198167, 16)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		k = i
		l = c
		n = D
		o = E
		p = v
		q = z
		r = F
		s = L
		t = 0
		goto a
	}
	ae = bT
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[36])) = ae
	goto at
r:
	bX = *(*int32)(unsafe.Add(a, _consts[37]))
	G = bX
	goto s
t:
	aM = bY
	goto u
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 1) != 0 {
		goto au
	}
	af = G
av:
	b2 = m.G1
	if b2 == 0 {
		goto aw
	}
ax:
	j = af
	goto w
au:
	m.StepsLeft = b - 1
	b0 = Fn10027(m, 25293456, 9)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b1 = m.G1
	if b1 == aN {
		k = i
		l = c
		n = D
		o = E
		p = v
		q = z
		r = g
		s = G
		t = aN
		goto a
	}
	af = b0
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[37])) = af
	goto ax
x:
	if i <= 0 {
		ay = i
		bh = c
		bi = D
		bj = E
		bk = v
		bl = z
		bm = g
		bn = j
		goto am
	}
	aO = c
	aP = i
	goto y
A:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aS
	S = base.B2i32(aS == 0)
	goto B
C:
	if S != 0 {
		ah = S
		goto c
	}
	aT = C & 3
	if aT != 0 {
		ah = aT
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if ag&31 == 3 {
		w = ag
		goto H
	}
	ah = ag
c:
	ai = ah
	goto D
E:
	aU = 0
	b7 = m.G1
	if b7 == 2 {
		goto ay
	}
	I = C
	ak = 3
	aV = aU
az:
	cf = m.G1
	if cf == 2 {
		goto aA
	}
	al = aU
aB:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto aC
	}
	T = base.B2i32(I != 10)
aD:
	if T != 0 {
		goto aE
	}
	aW = 1
aF:
	if aW != 0 {
		goto aG
	}
aH:
	cr = m.G1
	if cr == 0 {
		goto aI
	}
	am = T
aJ:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(al == 1) != 0 {
		goto aK
	}
aL:
	cv = m.G1
	if cv == 0 {
		goto aM
	}
aN:
	cF = m.G1
	if cF == 1 {
		k = R
		l = c
		n = B
		o = H
		p = C
		q = ai
		r = g
		s = j
		t = 2
		goto a
	}
	goto F
ay:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(aj)))
	cd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	I = cc
	ak = cd
	aV = ce
	goto az
d:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a1
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	goto aN
aA:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	al = cl
	goto aB
aC:
	T = aV
	goto aD
aE:
	aW = cm
	goto aF
aG:
	co = m.G1
	aX = 0
	if base.B2i32(co == aX)|base.B2i32(al == aX) != 0 {
		goto aO
	}
aP:
	cq = m.G1
	if cq == 0 {
		goto aQ
	}
	goto aH
aO:
	aY = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, aY)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		a0 = T
		a1 = aY
		goto d
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	cs = Fn5143(m, I)
	a = m.M
	b = m.StepsLeft
	am = cs
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5142(m, I, am, ak)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cu = m.G1
	if cu == aZ {
		a0 = am
		a1 = aZ
		goto d
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	x = C
	goto J
K:
	if x != 0 {
		V = R
		goto P
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[30]))
	U = cJ
	goto L
M:
	m.StepsLeft = b - 1
	Fn5099(m, U, 25182027, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		k = U
		l = c
		n = B
		o = H
		p = x
		q = w
		r = g
		s = j
		t = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a2 = B + 4
	ao = H - 1
	if ao != 0 {
		R = V
		B = a2
		H = ao
		aQ = x
		aR = w
		goto z
	}
	a3 = a2
	a4 = ao
	goto R
S:
	a5 = V<<2 + c
	a6 = a5
	a7 = a5 - 4
	goto T
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	W = cQ
	X = A + 12
	goto W
X:
	ba = 1
	m.StepsLeft = b - 1
	cS = Fn10999(m, W, g, ba, X)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == ba {
		k = J
		l = W
		n = y
		o = X
		p = x
		q = w
		r = g
		s = j
		t = 4
		goto a
	}
	bb = cS
	goto Y
Z:
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = cV
	K = A + 12
	goto aa
ab:
	bc = 1
	m.StepsLeft = b - 1
	cX = Fn10999(m, Y, j, bc, K)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bc {
		k = J
		l = Y
		n = y
		o = K
		p = x
		q = w
		r = g
		s = j
		t = 5
		goto a
	}
	ap = cX
	goto ac
ad:
	bd = y - 4
	aq = J - 1
	if aq != 0 {
		J = aq
		a8 = ap
		y = bd
		a9 = K
		goto U
	}
	be = aq
	bf = bd
	goto ae
af:
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.G0 = A + 16
	m.StepsLeft = b
	return c1
ah:
	c3 = *(*int32)(unsafe.Add(a, _consts[30]))
	Z = c3
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5099(m, Z, 25287314, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		k = Z
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = aw
		s = ax
		t = 6
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	c8 = m.G1
	if c8 == 2 {
		goto aR
	}
	aa = ay
	aA = 1
	aB = -1
aS:
	dg = m.G1
	if dg == 2 {
		goto aT
	}
	aC = 0
aU:
	dn = m.G1
	bo = 0
	if base.B2i32(dn == bo)|base.B2i32(aC == bo) != 0 {
		goto aV
	}
	aD = aa
aW:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(aC == 1) != 0 {
		goto aX
	}
aY:
	ds = m.G1
	if ds == 0 {
		goto aZ
	}
a0:
	dC = m.G1
	if dC == 1 {
		k = ay
		l = bh
		n = bi
		o = bj
		p = bk
		q = bl
		r = bm
		s = bn
		t = 7
		goto a
	}
	goto ao
aR:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(az)))
	de = *(*int32)(unsafe.Add(a, uint32(az)+4))
	df = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aa = dd
	aA = de
	aB = df
	goto aS
e:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = br
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bq
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aB
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	goto a0
aT:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aC = dm
	goto aU
aV:
	m.StepsLeft = b - 1
	do = Fn10881(m, aa, aA, aB)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		bq = aa
		br = 0
		goto e
	}
	aD = do
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5273(m, aD)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dr = m.G1
	if dr == bp {
		bq = aD
		br = bp
		goto e
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bN, c9, da, db, dc, dd, a6, de, df, dg, bO, l, ak, dh, di, dj int32
	var dk, dl, dm, dn, d, do, dp, al, c, bP, dq, dr, ds, D, dt, bQ int32
	var du, bR, dv, dw, a7, dx, E, dy, a8, dz, dA, dB, dC, dD, F, dE int32
	var dF, dG, dH, dI, am, a9, ba, bb, bc, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, bS, bT, dR, dS, bU, dT, dU, dV, dW, dX, dY, dZ, G, d0, d1 int32
	var d2, bV, bW, d3, bd, d4, an, d5, be, d6, d7, d8, d9, ea, bX, eb int32
	var ec, ao, bY, ed, ee, ef, eg, eh, ei, ej, bZ, ek, b0, p, b1, el int32
	var em, en, b2, eo, ep, bf, eq, b3, er, es, et, eu, ev, ew, ex, b4 int32
	var ey, ez, eA, b5, eB, b6, eC, eD, eE, b7, b8, ap, g, eF, aq, eG int32
	var eH, eI, eJ, eK, ar, eL, eM, eN, eO, e, b9, ca, H, eP, eQ, eR int32
	var eS, eT, eU, eV, v, eW, eX, cb, cc, as, bg, eY, cd, bh, eZ, ce int32
	var e0, e1, n, e2, at, e3, au, cf, cg, I, bi, e4, e5, ch, e6, J int32
	var e7, e8, e9, av, aw, fa, fb, fc, ci, q, w, x, y, fd, fe, ff int32
	var ax, fg, fh, fi, cj, fj, K, L, N, O, P, fk, fl, fm, fn, fo int32
	var fp, ay, fq, fr, fs, ck, ft, bj, fu, cl, bk, fv, cm, fw, fx, Q int32
	var fy, cn, fz, fA, fB, bl, fC, az, fD, bm, fE, fF, fG, fH, fI, R int32
	var fJ, fK, fL, fM, fN, aA, bn, bo, bp, bq, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, co, cp, fW, fX, cq, fY, fZ, f0, f1, f2, f3, f4, S, f5 int32
	var f6, f7, cr, f8, br, f9, aB, ga, bs, gb, gc, gd, ge, gf, cs, gg int32
	var gh, aC, ct, gi, gj, gk, gl, gm, gn, gp, cu, gq, cv, r, cw, gr int32
	var gs, gt, cx, gu, gv, bt, gw, cy, gx, gy, gz, gA, gB, gC, gD, cz int32
	var gE, gF, gG, cA, gH, cB, gI, gJ, cC, bu, aD, gK, aE, gL, gM, gN int32
	var gO, gP, aF, gQ, gR, gS, gT, f, cD, cE, T, gU, gV, gW, gX, gY int32
	var gZ, g0, z, g1, g2, cF, cG, aG, bv, g3, cH, bw, g4, cI, g5, g6 int32
	var o, g7, aH, g8, aI, cJ, cK, U, bx, g9, ha, cL, hb, V, hc, hd int32
	var he, aJ, aK, hf, hg, hh, cM, s, A, B, C, hi, hj, hk, aL, hl int32
	var hm, hn, cN, ho, W, X, Y, Z, aa, hp, hq, hr, hs, ht, hu, aM int32
	var hv, hw, hx, cO, hy, aN, hz, cP, aO, hA, aP, hB, hC, hD, hE, hF int32
	var by, hG, hH, hI, ab, cQ, cR, hJ, hK, hL, hM, hN, hO, hP, ac, hQ int32
	var hR, cS, cT, t, cU, ad, hS, hT, hU, cV, hV, hW, bz, hX, aQ, hY int32
	var ae, hZ, h0, cW, h1, aR, h2, cX, h3, aS, h4, h5, h6, bA, h7, bB int32
	var h8, h9, ia, aT, aU, aV, ib, ic, id, ie, ig, ih, bC, ii, ij, ik int32
	var cY, il, af, im, aW, in, aX, io, ip, iq, ir, is, bD, it, iu, iv int32
	var ag, cZ, c0, iw, ix, iy, iz, iA, iB, iC, ah, iD, iE, c1, c2, u int32
	var c3, ai, iF, iG, iH, c4, iI, iJ, bE, iK, aY, iL, aj, iM, iN, c5 int32
	var iO, aZ, iP, c6, iQ, a0, iR, iS, iT, bF, iU, bG, iV, iW, iX, a1 int32
	var a2, a3, iY, iZ, i0, i1, i2, i3, bH, i4, i5, i6, c7, i7, a4, i8 int32
	var i9, ja, bI, jb, bJ, jc, jd, je, jf, a5, bK, bL, jg, jh, ji, c8 int32
	var jj, h, i, j, k, jk, jl, jm, jn, jo, jp, bM, jq, jr, js int32
	bN = 0
	c9 = m.G1
	if c9 == 2 {
		goto v
	}
	bO = l0
	l = l1
	ak = l2
w:
	dh = m.G1
	if dh == 2 {
		goto x
	}
	d = bN
y:
	do = m.G1
	if do == 0 {
		goto z
	}
	c = bO
	bP = bN
A:
	dq = m.G1
	if dq == 0 {
		goto B
	}
	D = ak
C:
	dt = m.G1
	if D != 0 {
		goto D
	}
	bQ = 1
E:
	if bQ != 0 {
		goto F
	}
	E = D
G:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	bd = l
I:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	an = bd
K:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	b6 = an
M:
	eC = m.G1
	if eC == 0 {
		goto N
	}
	b7 = b6
	b8 = E
O:
	ap = b7
	g = b8
P:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	bj = ap
R:
	fu = m.G1
	if fu == 0 {
		goto S
	}
	bk = bj
T:
	fv = m.G1
	if fv == 0 {
		goto U
	}
	Q = bk
V:
	fy = m.G1
	if Q != 0 {
		goto W
	}
	cn = 1
X:
	if cn != 0 {
		goto Y
	}
	az = Q
Z:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	br = az
ab:
	f9 = m.G1
	if f9 == 0 {
		goto ac
	}
	aB = br
ad:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	cB = aB
af:
	gI = m.G1
	if gI == 0 {
		goto ag
	}
	cC = g
ah:
	bu = cB
	aD = cC
ai:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	aN = aD
ak:
	hz = m.G1
	if hz == 0 {
		goto al
	}
	aO = bu
am:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	af = aO
ao:
	im = m.G1
	if im != 0 {
		goto ap
	}
	aW = c + 4
aq:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(d == 9) != 0 {
		goto ar
	}
	a4 = aW
as:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(d == 10) != 0 {
		goto at
	}
	bI = af
au:
	jb = m.G1
	if jb != 0 {
		goto av
	}
	bJ = base.B2i32(0 <= bI)
aw:
	jc = m.G1
	if jc == 0 {
		goto ax
	}
	a5 = c
	bK = bJ
	bL = a4
ay:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 11) != 0 {
		goto az
	}
aA:
	ji = m.G1
	if ji == 0 {
		goto aB
	}
	c8 = a5
aC:
	jj = m.G1
	if jj == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(a6)))
	df = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	bO = de
	l = df
	ak = dg
	goto w
a:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = k
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = h
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = j
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 12
	m.StepsLeft = b
	return 0
x:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	d = dn
	goto y
z:
	dp = m.G0
	al = dp - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = l
	c = al
	bP = base.B2i32(l == 0)
	goto A
B:
	if bP != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l)))
	if dr&31 == 5 {
		ap = l
		g = ak
		goto P
	}
h:
	ds = *(*int32)(unsafe.Add(a, _consts[38]))
	D = ds
	goto C
D:
	bQ = dt
	goto E
F:
	du = m.G1
	bR = 0
	if base.B2i32(du == bR)|base.B2i32(d == bR) != 0 {
		goto aE
	}
	a7 = D
aF:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
aH:
	E = a7
	goto G
aE:
	m.StepsLeft = b - 1
	dv = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		h = c
		i = l
		j = D
		k = 0
		goto a
	}
	a7 = dv
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[38])) = a7
	goto aH
H:
	a8 = 0
	dz = m.G1
	if dz == 2 {
		goto aI
	}
	am = l
	a9 = E
	ba = a8
	bb = a8
	bc = l
aJ:
	dJ = m.G1
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	bS = a8
aL:
	if base.B2i32(dJ == 0)|base.B2i32(bS == 0) != 0 {
		goto aM
	}
	bU = am
aN:
	dT = m.G1
	if dT == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bW = 1
	d3 = m.G1
	if d3 == bW {
		h = c
		i = l
		j = E
		k = bW
		goto a
	}
	bd = bV
	goto I
aI:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 20
	dD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	dF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+16))
	am = dE
	a9 = dF
	ba = dG
	bb = dH
	bc = dI
	goto aJ
aP:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bT
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bc
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	bV = 0
	goto i
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bS = dQ
	goto aL
aM:
	bT = 0
	m.StepsLeft = b - 1
	dR = Fn10930(m, am, a9, ba, bb, bc, bT)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aP
	}
	bU = dR
	goto aN
aO:
	bV = bU
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	an = c + 12
	goto K
L:
	be = 0
	d6 = m.G1
	if d6 == 2 {
		goto aQ
	}
	ao = an
	bY = be
aR:
	ed = m.G1
	if ed == 2 {
		goto aS
	}
	bZ = be
aT:
	ek = m.G1
	if ek == 0 {
		goto aU
	}
	p = bY
	b1 = be
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
aX:
	en = m.G1
	b2 = 0
	if base.B2i32(en == b2)|base.B2i32(bZ == b2) != 0 {
		goto aY
	}
	bf = p
aZ:
	eq = m.G1
	if eq == 0 {
		goto a0
	}
a1:
	b3 = bf
a2:
	er = m.G1
	if er == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eB = m.G1
	if eB == 1 {
		h = c
		i = an
		j = E
		k = 2
		goto a
	}
	b6 = b5
	goto M
aQ:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 8
	ea = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(bX)))
	ec = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ao = eb
	bY = ec
	goto aR
a4:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ao
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = p
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	b5 = 0
	goto j
aS:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bZ = ej
	goto aT
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	p = b0
	b1 = base.B2i32(b0 == 0)
	goto aV
aW:
	if b1 != 0 {
		goto k
	}
	if p&3 != 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(p)))
	if em&31 == 5 {
		b3 = p
		goto a2
	}
k:
	goto aX
aY:
	m.StepsLeft = b - 1
	eo = Fn7699(m, p, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto a4
	}
	bf = eo
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf
	goto a1
a3:
	b5 = b3
	goto j
N:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = eE
	b8 = eD
	goto O
Q:
	aq = 0
	eG = m.G1
	if eG == 2 {
		goto a5
	}
	e = ap
	b9 = aq
	ca = aq
	H = aq
a6:
	eP = m.G1
	if eP == 2 {
		goto a7
	}
	v = aq
a8:
	eW = m.G1
	if eW == 0 {
		goto a9
	}
	as = b9
	bg = ca
ba:
	eY = m.G1
	if as != 0 {
		goto bb
	}
	cd = 1
bc:
	bh = 0
	eZ = m.G1
	if base.B2i32(eZ == bh)|base.B2i32(v == bh) != 0 {
		goto bd
	}
	ce = bh
be:
	if ce != 0 {
		goto bf
	}
	n = bg
bg:
	e2 = m.G1
	if e2 != 0 {
		goto bh
	}
	at = base.B2i32(n&-3 == 0)
bi:
	e3 = m.G1
	if e3 == 0 {
		goto bj
	}
	I = at
	bi = H
bk:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(v == 1) != 0 {
		goto bl
	}
	J = bi
bm:
	e7 = m.G1
	if e7 == 0 {
		goto bn
	}
	av = I
	aw = n
bo:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(v == 2) != 0 {
		goto bp
	}
	ci = e
bq:
	q = ci
	w = av
	x = aw
	y = J
d:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(v == 3) != 0 {
		goto br
	}
	ax = q
bs:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(v == 4) != 0 {
		goto bt
	}
	cj = ax
bu:
	fj = m.G1
	if fj == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ft = m.G1
	if ft == 1 {
		h = c
		i = ap
		j = g
		k = 3
		goto a
	}
	bj = ck
	goto R
a5:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 16
	eK = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(ar)))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e = eL
	b9 = eO
	ca = eN
	H = eM
	goto a6
b:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = P
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = K
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = O
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	ck = 0
	goto l
a7:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	v = eV
	goto a8
a9:
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = 127
	cc = int32(uint32(eX)>>22) & cb
	as = base.B2i32(cc != cb)
	bg = cc
	goto ba
bb:
	cd = eY
	goto bc
bd:
	ce = cd
	goto be
bf:
	m.StepsLeft = b - 1
	e0 = Fn4623(m, e)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		K = e
		L = as
		N = bg
		O = H
		P = 0
		goto b
	}
	n = e0
	goto bg
bh:
	at = as
	goto bi
bj:
	if at != 0 {
		q = e
		w = at
		x = n
		y = H
		goto d
	}
	m.StepsLeft = b - 1
	au = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if au == n {
		q = e
		w = au
		x = n
		y = H
		goto d
	}
	m.StepsLeft = b - 1
	cf = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	cg = base.B2i32(cf == 0)
	if cf == 0 {
		q = e
		w = au
		x = n
		y = cg
		goto d
	}
	I = au
	bi = cg
	goto bk
bl:
	m.StepsLeft = b - 1
	e5 = Fn9575(m, e)
	a = m.M
	b = m.StepsLeft
	ch = 1
	e6 = m.G1
	if e6 == ch {
		K = e
		L = I
		N = n
		O = bi
		P = ch
		goto b
	}
	J = e5
	goto bm
bn:
	if J != 0 {
		q = e
		w = I
		x = n
		y = J
		goto d
	}
	m.StepsLeft = b - 1
	e8 = Fn4630(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e9 = Fn4630(m, I)
	a = m.M
	b = m.StepsLeft
	av = e9
	aw = e8
	goto bo
bp:
	m.StepsLeft = b - 1
	fb = Fn9600(m, e, aw, av)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		K = e
		L = av
		N = aw
		O = J
		P = 2
		goto b
	}
	ci = fb
	goto bq
br:
	m.StepsLeft = b - 1
	fe = Fn5461(m, q)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		K = q
		L = w
		N = x
		O = y
		P = 3
		goto b
	}
	ax = fe
	goto bs
bt:
	m.StepsLeft = b - 1
	fh = Fn9608(m, ax)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		K = ax
		L = w
		N = x
		O = y
		P = 4
		goto b
	}
	cj = fh
	goto bu
bv:
	ck = cj
	goto l
S:
	cl = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(cl))) = bj
	bk = base.B2i32(g == 0)
	goto T
U:
	if bk != 0 {
		goto m
	}
	if g&3 != 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	fw = base.B2i32(cm&31 == 5)
	if cm&31 == 5 {
		bu = fw
		aD = g
		goto ai
	}
m:
	fx = *(*int32)(unsafe.Add(a, _consts[38]))
	Q = fx
	goto V
W:
	cn = fy
	goto X
Y:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 4) != 0 {
		goto bw
	}
	bl = Q
bx:
	fC = m.G1
	if fC == 0 {
		goto by
	}
bz:
	az = bl
	goto Z
bw:
	m.StepsLeft = b - 1
	fA = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		h = c
		i = Q
		j = g
		k = 4
		goto a
	}
	bl = fA
	goto bx
by:
	*(*int32)(unsafe.Add(a, _consts[38])) = bl
	goto bz
aa:
	bm = 0
	fE = m.G1
	if fE == 2 {
		goto bA
	}
	aA = g
	bn = az
	bo = bm
	bp = bm
	bq = g
bB:
	fO = m.G1
	fP = m.G1
	if fP == 2 {
		goto bC
	}
	co = bm
bD:
	if base.B2i32(fO == 0)|base.B2i32(co == 0) != 0 {
		goto bE
	}
	cq = aA
bF:
	fY = m.G1
	if fY == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f8 = m.G1
	if f8 == 1 {
		h = c
		i = az
		j = g
		k = 5
		goto a
	}
	br = cr
	goto ab
bA:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 20
	fI = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(R)))
	fK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aA = fJ
	bn = fK
	bo = fL
	bp = fM
	bq = fN
	goto bB
bH:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = cp
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aA
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = bq
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 20
	cr = 0
	goto n
bC:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	co = fV
	goto bD
bE:
	cp = 0
	m.StepsLeft = b - 1
	fW = Fn10930(m, aA, bn, bo, bp, bq, cp)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		goto bH
	}
	cq = fW
	goto bF
bG:
	cr = cq
	goto n
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	aB = c + 12
	goto ad
ae:
	bs = 0
	gb = m.G1
	if gb == 2 {
		goto bI
	}
	aC = aB
	ct = bs
bJ:
	gi = m.G1
	if gi == 2 {
		goto bK
	}
	cu = bs
bL:
	gq = m.G1
	if gq == 0 {
		goto bM
	}
	r = ct
	cw = bs
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
bP:
	gt = m.G1
	cx = 0
	if base.B2i32(gt == cx)|base.B2i32(cu == cx) != 0 {
		goto bQ
	}
	bt = r
bR:
	gw = m.G1
	if gw == 0 {
		goto bS
	}
bT:
	cy = bt
bU:
	gx = m.G1
	if gx == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gH = m.G1
	if gH == 1 {
		h = c
		i = aB
		j = g
		k = 6
		goto a
	}
	cB = cA
	goto af
bI:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 8
	gf = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(cs)))
	gh = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aC = gg
	ct = gh
	goto bJ
bW:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aC
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = r
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	cA = 0
	goto o
bK:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cu = gp
	goto bL
bM:
	cv = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = cv
	cw = base.B2i32(cv == 0)
	goto bN
bO:
	if cw != 0 {
		goto p
	}
	if r&3 != 0 {
		goto p
	}
	gs = *(*int32)(unsafe.Add(a, uint32(r)))
	if gs&31 == 5 {
		cy = r
		goto bU
	}
p:
	goto bP
bQ:
	m.StepsLeft = b - 1
	gu = Fn7699(m, r, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto bW
	}
	bt = gu
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bt
	goto bT
bV:
	cA = cy
	goto o
ag:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = gJ
	goto ah
aj:
	aE = 0
	gL = m.G1
	if gL == 2 {
		goto bX
	}
	f = aD
	cD = aE
	cE = aE
	T = aE
bY:
	gU = m.G1
	if gU == 2 {
		goto bZ
	}
	z = aE
b0:
	g1 = m.G1
	if g1 == 0 {
		goto b1
	}
	aG = cD
	bv = cE
b2:
	g3 = m.G1
	if aG != 0 {
		goto b3
	}
	cH = 1
b4:
	bw = 0
	g4 = m.G1
	if base.B2i32(g4 == bw)|base.B2i32(z == bw) != 0 {
		goto b5
	}
	cI = bw
b6:
	if cI != 0 {
		goto b7
	}
	o = bv
b8:
	g7 = m.G1
	if g7 != 0 {
		goto b9
	}
	aH = base.B2i32(o&-3 == 0)
ca:
	g8 = m.G1
	if g8 == 0 {
		goto cb
	}
	U = aH
	bx = T
cc:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(z == 1) != 0 {
		goto cd
	}
	V = bx
ce:
	hc = m.G1
	if hc == 0 {
		goto cf
	}
	aJ = U
	aK = o
cg:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(z == 2) != 0 {
		goto ch
	}
	cM = f
ci:
	s = cM
	A = aJ
	B = aK
	C = V
e:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(z == 3) != 0 {
		goto cj
	}
	aL = s
ck:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(z == 4) != 0 {
		goto cl
	}
	cN = aL
cm:
	ho = m.G1
	if ho == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hy = m.G1
	if hy == 1 {
		h = c
		i = bu
		j = aD
		k = 7
		goto a
	}
	aN = cO
	goto ak
bX:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 16
	gP = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	gR = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	f = gQ
	cD = gT
	cE = gS
	T = gR
	goto bY
c:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = aa
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = W
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = Z
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 16
	cO = 0
	goto q
bZ:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	z = g0
	goto b0
b1:
	g2 = *(*int32)(unsafe.Add(a, uint32(f)))
	cF = 127
	cG = int32(uint32(g2)>>22) & cF
	aG = base.B2i32(cG != cF)
	bv = cG
	goto b2
b3:
	cH = g3
	goto b4
b5:
	cI = cH
	goto b6
b7:
	m.StepsLeft = b - 1
	g5 = Fn4623(m, f)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		W = f
		X = aG
		Y = bv
		Z = T
		aa = 0
		goto c
	}
	o = g5
	goto b8
b9:
	aH = aG
	goto ca
cb:
	if aH != 0 {
		s = f
		A = aH
		B = o
		C = T
		goto e
	}
	m.StepsLeft = b - 1
	aI = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if aI == o {
		s = f
		A = aI
		B = o
		C = T
		goto e
	}
	m.StepsLeft = b - 1
	cJ = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	cK = base.B2i32(cJ == 0)
	if cJ == 0 {
		s = f
		A = aI
		B = o
		C = cK
		goto e
	}
	U = aI
	bx = cK
	goto cc
cd:
	m.StepsLeft = b - 1
	ha = Fn9575(m, f)
	a = m.M
	b = m.StepsLeft
	cL = 1
	hb = m.G1
	if hb == cL {
		W = f
		X = U
		Y = o
		Z = bx
		aa = cL
		goto c
	}
	V = ha
	goto ce
cf:
	if V != 0 {
		s = f
		A = U
		B = o
		C = V
		goto e
	}
	m.StepsLeft = b - 1
	hd = Fn4630(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	he = Fn4630(m, U)
	a = m.M
	b = m.StepsLeft
	aJ = he
	aK = hd
	goto cg
ch:
	m.StepsLeft = b - 1
	hg = Fn9600(m, f, aK, aJ)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		W = f
		X = aJ
		Y = aK
		Z = V
		aa = 2
		goto c
	}
	cM = hg
	goto ci
cj:
	m.StepsLeft = b - 1
	hj = Fn5461(m, s)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		W = s
		X = A
		Y = B
		Z = C
		aa = 3
		goto c
	}
	aL = hj
	goto ck
cl:
	m.StepsLeft = b - 1
	hm = Fn9608(m, aL)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		W = aL
		X = A
		Y = B
		Z = C
		aa = 4
		goto c
	}
	cN = hm
	goto cm
cn:
	cO = cN
	goto q
al:
	cP = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(cP))) = aN
	aO = c + 8
	goto am
an:
	aP = 0
	hB = m.G1
	if hB == 2 {
		goto co
	}
	ab = aO
	cQ = aP
	cR = aP
cp:
	hJ = m.G1
	if hJ == 2 {
		goto cq
	}
	ac = aP
cr:
	hQ = m.G1
	if hQ == 0 {
		goto cs
	}
	t = cQ
	cU = aP
	ad = cR
ct:
	hS = m.G1
	if hS == 0 {
		goto cu
	}
cv:
	hU = m.G1
	cV = 0
	if base.B2i32(hU == cV)|base.B2i32(ac == cV) != 0 {
		goto cw
	}
	bz = t
cx:
	hX = m.G1
	if hX == 0 {
		goto cy
	}
cz:
	aQ = bz
cA:
	hY = m.G1
	if hY != 0 {
		goto cB
	}
	ae = ad + 12
cC:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(ac == 1) != 0 {
		goto cD
	}
	aR = aQ
cE:
	h2 = m.G1
	if h2 == 0 {
		goto cF
	}
	aS = aR
cG:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(ac == 2) != 0 {
		goto cH
	}
cI:
	h6 = m.G1
	if h6 == 0 {
		goto cJ
	}
	bA = aS
cK:
	h7 = m.G1
	if h7 == 0 {
		goto cL
	}
	bB = bA
cM:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(ac == 3) != 0 {
		goto cN
	}
cO:
	ia = m.G1
	if ia == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	il = m.G1
	if il == 1 {
		h = c
		i = aO
		j = aN
		k = 8
		goto a
	}
	af = cY
	goto ao
co:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 12
	hF = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(by)))
	hH = *(*int32)(unsafe.Add(a, uint32(by)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(by)+8))
	ab = hG
	cQ = hH
	cR = hI
	goto cp
f:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = aV
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aT
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = ad
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 12
	cY = 0
	goto r
cq:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	ac = hP
	goto cr
cs:
	hR = m.G0
	cS = hR - 16
	m.G0 = cS
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	t = cT
	cU = base.B2i32(cT == 0)
	ad = cS
	goto ct
cu:
	if cU != 0 {
		goto s
	}
	if t&3 != 0 {
		goto s
	}
	hT = *(*int32)(unsafe.Add(a, uint32(t)))
	if hT&31 == 5 {
		aQ = t
		goto cA
	}
s:
	goto cv
cw:
	m.StepsLeft = b - 1
	hV = Fn7699(m, t, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		aT = ab
		aU = t
		aV = 0
		goto f
	}
	bz = hV
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	goto cz
cB:
	ae = ab
	goto cC
cD:
	m.StepsLeft = b - 1
	h0 = Fn9659(m, aQ, ae)
	a = m.M
	b = m.StepsLeft
	cW = 1
	h1 = m.G1
	if h1 == cW {
		aT = ae
		aU = aQ
		aV = cW
		goto f
	}
	aR = h0
	goto cE
cF:
	if aR != 0 {
		bA = aR
		goto cK
	}
	cX = *(*int32)(unsafe.Add(a, _consts[2]))
	h3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if h3 != 0 {
		bB = cX
		goto cM
	}
	aS = cX
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn5099(m, aS, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		aT = ae
		aU = aS
		aV = 2
		goto f
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	m.G0 = ad + 16
	cY = bA
	goto r
cN:
	m.StepsLeft = b - 1
	Fn5099(m, bB, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		aT = ae
		aU = bB
		aV = 3
		goto f
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	aW = aN
	goto aq
ar:
	aX = 0
	io = m.G1
	if io == 2 {
		goto cQ
	}
	ag = aW
	cZ = aX
	c0 = aX
cR:
	iw = m.G1
	if iw == 2 {
		goto cS
	}
	ah = aX
cT:
	iD = m.G1
	if iD == 0 {
		goto cU
	}
	u = cZ
	c3 = aX
	ai = c0
cV:
	iF = m.G1
	if iF == 0 {
		goto cW
	}
cX:
	iH = m.G1
	c4 = 0
	if base.B2i32(iH == c4)|base.B2i32(ah == c4) != 0 {
		goto cY
	}
	bE = u
cZ:
	iK = m.G1
	if iK == 0 {
		goto c0
	}
c1:
	aY = bE
c2:
	iL = m.G1
	if iL != 0 {
		goto c3
	}
	aj = ai + 12
c4:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(ah == 1) != 0 {
		goto c5
	}
	aZ = aY
c6:
	iP = m.G1
	if iP == 0 {
		goto c7
	}
	a0 = aZ
c8:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(ah == 2) != 0 {
		goto c9
	}
da:
	iT = m.G1
	if iT == 0 {
		goto db
	}
	bF = a0
dc:
	iU = m.G1
	if iU == 0 {
		goto dd
	}
	bG = bF
de:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(ah == 3) != 0 {
		goto df
	}
dg:
	iX = m.G1
	if iX == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i7 = m.G1
	if i7 == 1 {
		h = c
		i = af
		j = aW
		k = 9
		goto a
	}
	a4 = c7
	goto as
cQ:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 12
	is = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(bD)))
	iu = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ag = it
	cZ = iu
	c0 = iv
	goto cR
g:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = a3
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = a1
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ai
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	c7 = 0
	goto t
cS:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	ah = iC
	goto cT
cU:
	iE = m.G0
	c1 = iE - 16
	m.G0 = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = c2
	c3 = base.B2i32(c2 == 0)
	ai = c1
	goto cV
cW:
	if c3 != 0 {
		goto u
	}
	if u&3 != 0 {
		goto u
	}
	iG = *(*int32)(unsafe.Add(a, uint32(u)))
	if iG&31 == 5 {
		aY = u
		goto c2
	}
u:
	goto cX
cY:
	m.StepsLeft = b - 1
	iI = Fn7699(m, u, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		a1 = ag
		a2 = u
		a3 = 0
		goto g
	}
	bE = iI
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	goto c1
c3:
	aj = ag
	goto c4
c5:
	m.StepsLeft = b - 1
	iN = Fn9659(m, aY, aj)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	iO = m.G1
	if iO == c5 {
		a1 = aj
		a2 = aY
		a3 = c5
		goto g
	}
	aZ = iN
	goto c6
c7:
	if aZ != 0 {
		bF = aZ
		goto dc
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[2]))
	iQ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if iQ != 0 {
		bG = c6
		goto de
	}
	a0 = c6
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn5099(m, a0, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		a1 = aj
		a2 = a0
		a3 = 2
		goto g
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.G0 = ai + 16
	c7 = bF
	goto t
df:
	m.StepsLeft = b - 1
	Fn5099(m, bG, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		a1 = aj
		a2 = bG
		a3 = 3
		goto g
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	i9 = Fn12598(m, af, a4)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		h = c
		i = af
		j = a4
		k = 10
		goto a
	}
	bI = i9
	goto au
av:
	bJ = bI
	goto aw
ax:
	if bJ != 0 {
		c8 = c
		goto aC
	}
	jd = *(*int32)(unsafe.Add(a, _consts[39]))
	je = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = jf
	bK = jd
	bL = je
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5622(m, 25243004, bK, bL, a5)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		h = a5
		i = bK
		j = bL
		k = 11
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.G0 = c8 + 16
	m.StepsLeft = b
	return 1
}
func Fn5542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b9, dJ, dK, dL, dM, dN, bk, dO, dP, dQ, ca, l, ap, dR, dS, dT int32
	var dU, dV, dW, dX, d, dY, dZ, aq, c, cb, d0, d1, d2, D, d3, cc int32
	var d4, cd, d5, d6, bl, d7, E, d8, bm, d9, ea, eb, ec, ed, F, ee int32
	var ef, eg, eh, ei, ar, bn, bo, bp, bq, ej, ek, el, em, en, eo, ep int32
	var eq, ce, cf, er, es, cg, et, eu, ev, ew, ex, ey, ez, G, eA, eB int32
	var eC, ch, ci, eD, br, eE, as, eF, bs, eG, eH, eI, eJ, eK, cj, eL int32
	var eM, at, ck, eN, eO, eP, eQ, eR, eS, eT, cl, eU, cm, p, cn, eV int32
	var eW, eX, co, eY, eZ, bt, e0, cp, e1, e2, e3, e4, e5, e6, e7, cq int32
	var e8, e9, fa, cr, fb, cs, fc, fd, fe, ct, cu, au, g, ff, av, fg int32
	var fh, fi, fj, fk, aw, fl, fm, fn, fo, e, cv, cw, H, fp, fq, fr int32
	var fs, ft, fu, fv, v, fw, fx, cx, cy, ax, bu, fy, cz, bv, fz, cA int32
	var fA, fB, n, fC, ay, fD, az, cB, cC, I, bw, fE, fF, cD, fG, J int32
	var fH, fI, fJ, aA, aB, fK, fL, fM, cE, q, w, x, y, fN, fO, fP int32
	var aC, fQ, fR, fS, cF, fT, K, L, N, O, P, fU, fV, fW, fX, fY int32
	var fZ, aD, f0, f1, f2, cG, f3, bx, f4, cH, by, f5, cI, f6, f7, Q int32
	var f8, cJ, f9, ga, gb, bz, gc, aE, gd, bA, ge, gf, gg, gh, gi, R int32
	var gj, gk, gl, gm, gn, aF, bB, bC, bD, bE, gp, gq, gr, gs, gt, gu int32
	var gv, gw, cK, cL, gx, gy, cM, gz, gA, gB, gC, gD, gE, gF, S, gG int32
	var gH, gI, cN, gJ, bF, gK, aG, gL, bG, gM, gN, gO, gP, gQ, cO, gR int32
	var gS, aH, cP, gT, gU, gV, gW, gX, gY, gZ, cQ, g0, cR, r, cS, g1 int32
	var g2, g3, cT, g4, g5, bH, g6, cU, g7, g8, g9, ha, hb, hc, hd, cV int32
	var he, hf, hg, cW, hh, cX, hi, hj, cY, bI, aI, hk, aJ, hl, hm, hn int32
	var ho, hp, aK, hq, hr, hs, ht, f, cZ, c0, T, hu, hv, hw, hx, hy int32
	var hz, hA, z, hB, hC, c1, c2, aL, bJ, hD, c3, bK, hE, c4, hF, hG int32
	var o, hH, aM, hI, aN, c5, c6, U, bL, hJ, hK, c7, hL, V, hM, hN int32
	var hO, aO, aP, hP, hQ, hR, c8, s, A, B, C, hS, hT, hU, aQ, hV int32
	var hW, hX, c9, hY, W, X, Y, Z, aa, hZ, h0, h1, h2, h3, h4, aR int32
	var h5, h6, h7, da, h8, aS, h9, db, aT, ia, aU, ib, ic, id, ie, ig int32
	var bM, ih, ii, ij, ab, dc, dd, ik, il, im, in, io, ip, iq, ac, ir int32
	var is, de, df, t, dg, ad, it, iu, iv, dh, iw, ix, bN, iy, aV, iz int32
	var ae, iA, iB, di, iC, aW, iD, dj, iE, aX, iF, iG, iH, bO, iI, bP int32
	var iJ, iK, iL, aY, aZ, a0, iM, iN, iO, iP, iQ, iR, bQ, iS, iT, iU int32
	var dk, iV, af, iW, a1, iX, a2, iY, iZ, i0, i1, i2, bR, i3, i4, i5 int32
	var ag, dl, dm, i6, i7, i8, i9, ja, jb, jc, ah, jd, je, dn, do, u int32
	var dp, ai, jf, jg, jh, dq, ji, jj, bS, jk, a3, jl, aj, jm, jn, dr int32
	var jo, a4, jp, ds, jq, a5, jr, js, jt, bT, ju, bU, jv, jw, jx, a6 int32
	var a7, a8, jy, jz, jA, jB, jC, jD, bV, jE, jF, jG, dt, jH, a9, jI int32
	var ba, jJ, jK, jL, jM, jN, ak, jO, jP, jQ, jR, jS, bW, al, du, dv int32
	var bb, jT, jU, jV, jW, jX, jY, jZ, bc, j0, j1, dw, bd, am, j2, an int32
	var j3, dx, dy, j4, j5, bX, j6, be, dz, j7, j8, bf, bg, j9, ka, dA int32
	var kb, dB, bh, dC, dD, kc, dE, bY, bZ, kd, ke, bi, kf, kg, kh, dF int32
	var dG, ki, b0, b1, b2, b3, kj, kk, kl, km, kn, ko, ao, kp, kq, kr int32
	var dH, ks, b4, kt, b5, ku, kv, kw, kx, bj, b6, b7, ky, kz, kA, dI int32
	var kB, h, i, j, k, kC, kD, kE, kF, kG, kH, b8, kI, kJ, kK int32
	b9 = 0
	dJ = m.G1
	if dJ == 2 {
		goto x
	}
	ca = l0
	l = l1
	ap = l2
y:
	dR = m.G1
	if dR == 2 {
		goto z
	}
	d = b9
A:
	dY = m.G1
	if dY == 0 {
		goto B
	}
	c = ca
	cb = b9
C:
	d0 = m.G1
	if d0 == 0 {
		goto D
	}
	D = ap
E:
	d3 = m.G1
	if D != 0 {
		goto F
	}
	cc = 1
G:
	if cc != 0 {
		goto H
	}
	E = D
I:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	br = l
K:
	eE = m.G1
	if eE == 0 {
		goto L
	}
	as = br
M:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
	cs = as
O:
	fc = m.G1
	if fc == 0 {
		goto P
	}
	ct = cs
	cu = E
Q:
	au = ct
	g = cu
R:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
	bx = au
T:
	f4 = m.G1
	if f4 == 0 {
		goto U
	}
	by = bx
V:
	f5 = m.G1
	if f5 == 0 {
		goto W
	}
	Q = by
X:
	f8 = m.G1
	if Q != 0 {
		goto Y
	}
	cJ = 1
Z:
	if cJ != 0 {
		goto aa
	}
	aE = Q
ab:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
	bF = aE
ad:
	gK = m.G1
	if gK == 0 {
		goto ae
	}
	aG = bF
af:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
	cX = aG
ah:
	hi = m.G1
	if hi == 0 {
		goto ai
	}
	cY = g
aj:
	bI = cX
	aI = cY
ak:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(d == 7) != 0 {
		goto al
	}
	aS = aI
am:
	h9 = m.G1
	if h9 == 0 {
		goto an
	}
	aT = bI
ao:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(d == 8) != 0 {
		goto ap
	}
	af = aT
aq:
	iW = m.G1
	if iW != 0 {
		goto ar
	}
	a1 = c + 4
as:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 9) != 0 {
		goto at
	}
	a9 = a1
au:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
	b4 = af
aw:
	kt = m.G1
	if kt != 0 {
		goto ax
	}
	b5 = base.B2i32(0 <= b4)
ay:
	ku = m.G1
	if ku == 0 {
		goto az
	}
	bj = c
	b6 = b5
	b7 = a9
aA:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
aC:
	kA = m.G1
	if kA == 0 {
		goto aD
	}
	dI = bj
aE:
	kB = m.G1
	if kB == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bk)))
	dP = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ca = dO
	l = dP
	ap = dQ
	goto y
a:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = k
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = h
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = j
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 12
	m.StepsLeft = b
	return 0
z:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	d = dX
	goto A
B:
	dZ = m.G0
	aq = dZ - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = l
	c = aq
	cb = base.B2i32(l == 0)
	goto C
D:
	if cb != 0 {
		goto i
	}
	if l&3 != 0 {
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if d1&31 == 5 {
		au = l
		g = ap
		goto R
	}
i:
	d2 = *(*int32)(unsafe.Add(a, _consts[38]))
	D = d2
	goto E
F:
	cc = d3
	goto G
H:
	d4 = m.G1
	cd = 0
	if base.B2i32(d4 == cd)|base.B2i32(d == cd) != 0 {
		goto aG
	}
	bl = D
aH:
	d7 = m.G1
	if d7 == 0 {
		goto aI
	}
aJ:
	E = bl
	goto I
aG:
	m.StepsLeft = b - 1
	d5 = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		h = c
		i = l
		j = D
		k = 0
		goto a
	}
	bl = d5
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[38])) = bl
	goto aJ
J:
	bm = 0
	d9 = m.G1
	if d9 == 2 {
		goto aK
	}
	ar = l
	bn = E
	bo = bm
	bp = bm
	bq = l
aL:
	ej = m.G1
	ek = m.G1
	if ek == 2 {
		goto aM
	}
	ce = bm
aN:
	if base.B2i32(ej == 0)|base.B2i32(ce == 0) != 0 {
		goto aO
	}
	cg = ar
aP:
	et = m.G1
	if et == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ci = 1
	eD = m.G1
	if eD == ci {
		h = c
		i = l
		j = E
		k = ci
		goto a
	}
	br = ch
	goto K
aK:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 20
	ed = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(F)))
	ef = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ar = ee
	bn = ef
	bo = eg
	bp = eh
	bq = ei
	goto aL
aR:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = cf
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ar
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bq
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	ch = 0
	goto j
aM:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	ce = eq
	goto aN
aO:
	cf = 0
	m.StepsLeft = b - 1
	er = Fn10930(m, ar, bn, bo, bp, bq, cf)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto aR
	}
	cg = er
	goto aP
aQ:
	ch = cg
	goto j
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	as = c + 12
	goto M
N:
	bs = 0
	eG = m.G1
	if eG == 2 {
		goto aS
	}
	at = as
	ck = bs
aT:
	eN = m.G1
	if eN == 2 {
		goto aU
	}
	cl = bs
aV:
	eU = m.G1
	if eU == 0 {
		goto aW
	}
	p = ck
	cn = bs
aX:
	eV = m.G1
	if eV == 0 {
		goto aY
	}
aZ:
	eX = m.G1
	co = 0
	if base.B2i32(eX == co)|base.B2i32(cl == co) != 0 {
		goto a0
	}
	bt = p
a1:
	e0 = m.G1
	if e0 == 0 {
		goto a2
	}
a3:
	cp = bt
a4:
	e1 = m.G1
	if e1 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fb = m.G1
	if fb == 1 {
		h = c
		i = as
		j = E
		k = 2
		goto a
	}
	cs = cr
	goto O
aS:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 8
	eK = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(cj)))
	eM = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	at = eL
	ck = eM
	goto aT
a6:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = at
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = p
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 8
	cr = 0
	goto k
aU:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cl = eT
	goto aV
aW:
	cm = *(*int32)(unsafe.Add(a, uint32(at)))
	p = cm
	cn = base.B2i32(cm == 0)
	goto aX
aY:
	if cn != 0 {
		goto l
	}
	if p&3 != 0 {
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(p)))
	if eW&31 == 5 {
		cp = p
		goto a4
	}
l:
	goto aZ
a0:
	m.StepsLeft = b - 1
	eY = Fn7699(m, p, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto a6
	}
	bt = eY
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(at))) = bt
	goto a3
a5:
	cr = cp
	goto k
P:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ct = fe
	cu = fd
	goto Q
S:
	av = 0
	fg = m.G1
	if fg == 2 {
		goto a7
	}
	e = au
	cv = av
	cw = av
	H = av
a8:
	fp = m.G1
	if fp == 2 {
		goto a9
	}
	v = av
ba:
	fw = m.G1
	if fw == 0 {
		goto bb
	}
	ax = cv
	bu = cw
bc:
	fy = m.G1
	if ax != 0 {
		goto bd
	}
	cz = 1
be:
	bv = 0
	fz = m.G1
	if base.B2i32(fz == bv)|base.B2i32(v == bv) != 0 {
		goto bf
	}
	cA = bv
bg:
	if cA != 0 {
		goto bh
	}
	n = bu
bi:
	fC = m.G1
	if fC != 0 {
		goto bj
	}
	ay = base.B2i32(n&-3 == 0)
bk:
	fD = m.G1
	if fD == 0 {
		goto bl
	}
	I = ay
	bw = H
bm:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(v == 1) != 0 {
		goto bn
	}
	J = bw
bo:
	fH = m.G1
	if fH == 0 {
		goto bp
	}
	aA = I
	aB = n
bq:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(v == 2) != 0 {
		goto br
	}
	cE = e
bs:
	q = cE
	w = aA
	x = aB
	y = J
d:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(v == 3) != 0 {
		goto bt
	}
	aC = q
bu:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(v == 4) != 0 {
		goto bv
	}
	cF = aC
bw:
	fT = m.G1
	if fT == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f3 = m.G1
	if f3 == 1 {
		h = c
		i = au
		j = g
		k = 3
		goto a
	}
	bx = cG
	goto T
a7:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 16
	fk = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(aw)))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	e = fl
	cv = fo
	cw = fn
	H = fm
	goto a8
b:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = P
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = O
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 16
	cG = 0
	goto m
a9:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	v = fv
	goto ba
bb:
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = 127
	cy = int32(uint32(fx)>>22) & cx
	ax = base.B2i32(cy != cx)
	bu = cy
	goto bc
bd:
	cz = fy
	goto be
bf:
	cA = cz
	goto bg
bh:
	m.StepsLeft = b - 1
	fA = Fn4623(m, e)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		K = e
		L = ax
		N = bu
		O = H
		P = 0
		goto b
	}
	n = fA
	goto bi
bj:
	ay = ax
	goto bk
bl:
	if ay != 0 {
		q = e
		w = ay
		x = n
		y = H
		goto d
	}
	m.StepsLeft = b - 1
	az = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if az == n {
		q = e
		w = az
		x = n
		y = H
		goto d
	}
	m.StepsLeft = b - 1
	cB = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	cC = base.B2i32(cB == 0)
	if cB == 0 {
		q = e
		w = az
		x = n
		y = cC
		goto d
	}
	I = az
	bw = cC
	goto bm
bn:
	m.StepsLeft = b - 1
	fF = Fn9575(m, e)
	a = m.M
	b = m.StepsLeft
	cD = 1
	fG = m.G1
	if fG == cD {
		K = e
		L = I
		N = n
		O = bw
		P = cD
		goto b
	}
	J = fF
	goto bo
bp:
	if J != 0 {
		q = e
		w = I
		x = n
		y = J
		goto d
	}
	m.StepsLeft = b - 1
	fI = Fn4630(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fJ = Fn4630(m, I)
	a = m.M
	b = m.StepsLeft
	aA = fJ
	aB = fI
	goto bq
br:
	m.StepsLeft = b - 1
	fL = Fn9600(m, e, aB, aA)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		K = e
		L = aA
		N = aB
		O = J
		P = 2
		goto b
	}
	cE = fL
	goto bs
bt:
	m.StepsLeft = b - 1
	fO = Fn5461(m, q)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		K = q
		L = w
		N = x
		O = y
		P = 3
		goto b
	}
	aC = fO
	goto bu
bv:
	m.StepsLeft = b - 1
	fR = Fn9608(m, aC)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		K = aC
		L = w
		N = x
		O = y
		P = 4
		goto b
	}
	cF = fR
	goto bw
bx:
	cG = cF
	goto m
U:
	cH = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(cH))) = bx
	by = base.B2i32(g == 0)
	goto V
W:
	if by != 0 {
		goto n
	}
	if g&3 != 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	f6 = base.B2i32(cI&31 == 5)
	if cI&31 == 5 {
		bI = f6
		aI = g
		goto ak
	}
n:
	f7 = *(*int32)(unsafe.Add(a, _consts[38]))
	Q = f7
	goto X
Y:
	cJ = f8
	goto Z
aa:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 4) != 0 {
		goto by
	}
	bz = Q
bz:
	gc = m.G1
	if gc == 0 {
		goto bA
	}
bB:
	aE = bz
	goto ab
by:
	m.StepsLeft = b - 1
	ga = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		h = c
		i = Q
		j = g
		k = 4
		goto a
	}
	bz = ga
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[38])) = bz
	goto bB
ac:
	bA = 0
	ge = m.G1
	if ge == 2 {
		goto bC
	}
	aF = g
	bB = aE
	bC = bA
	bD = bA
	bE = g
bD:
	gp = m.G1
	gq = m.G1
	if gq == 2 {
		goto bE
	}
	cK = bA
bF:
	if base.B2i32(gp == 0)|base.B2i32(cK == 0) != 0 {
		goto bG
	}
	cM = aF
bH:
	gz = m.G1
	if gz == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gJ = m.G1
	if gJ == 1 {
		h = c
		i = aE
		j = g
		k = 5
		goto a
	}
	bF = cN
	goto ad
bC:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 20
	gi = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(R)))
	gk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aF = gj
	bB = gk
	bC = gl
	bD = gm
	bE = gn
	goto bD
bJ:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = cL
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aF
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = bE
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 20
	cN = 0
	goto o
bE:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	cK = gw
	goto bF
bG:
	cL = 0
	m.StepsLeft = b - 1
	gx = Fn10930(m, aF, bB, bC, bD, bE, cL)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		goto bJ
	}
	cM = gx
	goto bH
bI:
	cN = cM
	goto o
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bF
	aG = c + 12
	goto af
ag:
	bG = 0
	gM = m.G1
	if gM == 2 {
		goto bK
	}
	aH = aG
	cP = bG
bL:
	gT = m.G1
	if gT == 2 {
		goto bM
	}
	cQ = bG
bN:
	g0 = m.G1
	if g0 == 0 {
		goto bO
	}
	r = cP
	cS = bG
bP:
	g1 = m.G1
	if g1 == 0 {
		goto bQ
	}
bR:
	g3 = m.G1
	cT = 0
	if base.B2i32(g3 == cT)|base.B2i32(cQ == cT) != 0 {
		goto bS
	}
	bH = r
bT:
	g6 = m.G1
	if g6 == 0 {
		goto bU
	}
bV:
	cU = bH
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hh = m.G1
	if hh == 1 {
		h = c
		i = aG
		j = g
		k = 6
		goto a
	}
	cX = cW
	goto ah
bK:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 8
	gQ = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(cO)))
	gS = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	aH = gR
	cP = gS
	goto bL
bY:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aH
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = r
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 8
	cW = 0
	goto p
bM:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	cQ = gZ
	goto bN
bO:
	cR = *(*int32)(unsafe.Add(a, uint32(aH)))
	r = cR
	cS = base.B2i32(cR == 0)
	goto bP
bQ:
	if cS != 0 {
		goto q
	}
	if r&3 != 0 {
		goto q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if g2&31 == 5 {
		cU = r
		goto bW
	}
q:
	goto bR
bS:
	m.StepsLeft = b - 1
	g4 = Fn7699(m, r, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		goto bY
	}
	bH = g4
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bH
	goto bV
bX:
	cW = cU
	goto p
ai:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = hj
	goto aj
al:
	aJ = 0
	hl = m.G1
	if hl == 2 {
		goto bZ
	}
	f = aI
	cZ = aJ
	c0 = aJ
	T = aJ
b0:
	hu = m.G1
	if hu == 2 {
		goto b1
	}
	z = aJ
b2:
	hB = m.G1
	if hB == 0 {
		goto b3
	}
	aL = cZ
	bJ = c0
b4:
	hD = m.G1
	if aL != 0 {
		goto b5
	}
	c3 = 1
b6:
	bK = 0
	hE = m.G1
	if base.B2i32(hE == bK)|base.B2i32(z == bK) != 0 {
		goto b7
	}
	c4 = bK
b8:
	if c4 != 0 {
		goto b9
	}
	o = bJ
ca:
	hH = m.G1
	if hH != 0 {
		goto cb
	}
	aM = base.B2i32(o&-3 == 0)
cc:
	hI = m.G1
	if hI == 0 {
		goto cd
	}
	U = aM
	bL = T
ce:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(z == 1) != 0 {
		goto cf
	}
	V = bL
cg:
	hM = m.G1
	if hM == 0 {
		goto ch
	}
	aO = U
	aP = o
ci:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(z == 2) != 0 {
		goto cj
	}
	c8 = f
ck:
	s = c8
	A = aO
	B = aP
	C = V
e:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(z == 3) != 0 {
		goto cl
	}
	aQ = s
cm:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(z == 4) != 0 {
		goto cn
	}
	c9 = aQ
co:
	hY = m.G1
	if hY == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h8 = m.G1
	if h8 == 1 {
		h = c
		i = bI
		j = aI
		k = 7
		goto a
	}
	aS = da
	goto am
bZ:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 16
	hp = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(aK)))
	hr = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	f = hq
	cZ = ht
	c0 = hs
	T = hr
	goto b0
c:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = aa
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = W
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = Z
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 16
	da = 0
	goto r
b1:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	z = hA
	goto b2
b3:
	hC = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = 127
	c2 = int32(uint32(hC)>>22) & c1
	aL = base.B2i32(c2 != c1)
	bJ = c2
	goto b4
b5:
	c3 = hD
	goto b6
b7:
	c4 = c3
	goto b8
b9:
	m.StepsLeft = b - 1
	hF = Fn4623(m, f)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		W = f
		X = aL
		Y = bJ
		Z = T
		aa = 0
		goto c
	}
	o = hF
	goto ca
cb:
	aM = aL
	goto cc
cd:
	if aM != 0 {
		s = f
		A = aM
		B = o
		C = T
		goto e
	}
	m.StepsLeft = b - 1
	aN = Fn4680(m)
	a = m.M
	b = m.StepsLeft
	if aN == o {
		s = f
		A = aN
		B = o
		C = T
		goto e
	}
	m.StepsLeft = b - 1
	c5 = Fn4686(m)
	a = m.M
	b = m.StepsLeft
	c6 = base.B2i32(c5 == 0)
	if c5 == 0 {
		s = f
		A = aN
		B = o
		C = c6
		goto e
	}
	U = aN
	bL = c6
	goto ce
cf:
	m.StepsLeft = b - 1
	hK = Fn9575(m, f)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hL = m.G1
	if hL == c7 {
		W = f
		X = U
		Y = o
		Z = bL
		aa = c7
		goto c
	}
	V = hK
	goto cg
ch:
	if V != 0 {
		s = f
		A = U
		B = o
		C = V
		goto e
	}
	m.StepsLeft = b - 1
	hN = Fn4630(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hO = Fn4630(m, U)
	a = m.M
	b = m.StepsLeft
	aO = hO
	aP = hN
	goto ci
cj:
	m.StepsLeft = b - 1
	hQ = Fn9600(m, f, aP, aO)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		W = f
		X = aO
		Y = aP
		Z = V
		aa = 2
		goto c
	}
	c8 = hQ
	goto ck
cl:
	m.StepsLeft = b - 1
	hT = Fn5461(m, s)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		W = s
		X = A
		Y = B
		Z = C
		aa = 3
		goto c
	}
	aQ = hT
	goto cm
cn:
	m.StepsLeft = b - 1
	hW = Fn9608(m, aQ)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		W = aQ
		X = A
		Y = B
		Z = C
		aa = 4
		goto c
	}
	c9 = hW
	goto co
cp:
	da = c9
	goto r
an:
	db = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(db))) = aS
	aT = c + 8
	goto ao
ap:
	aU = 0
	ib = m.G1
	if ib == 2 {
		goto cq
	}
	ab = aT
	dc = aU
	dd = aU
cr:
	ik = m.G1
	if ik == 2 {
		goto cs
	}
	ac = aU
ct:
	ir = m.G1
	if ir == 0 {
		goto cu
	}
	t = dc
	dg = aU
	ad = dd
cv:
	it = m.G1
	if it == 0 {
		goto cw
	}
cx:
	iv = m.G1
	dh = 0
	if base.B2i32(iv == dh)|base.B2i32(ac == dh) != 0 {
		goto cy
	}
	bN = t
cz:
	iy = m.G1
	if iy == 0 {
		goto cA
	}
cB:
	aV = bN
cC:
	iz = m.G1
	if iz != 0 {
		goto cD
	}
	ae = ad + 12
cE:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(ac == 1) != 0 {
		goto cF
	}
	aW = aV
cG:
	iD = m.G1
	if iD == 0 {
		goto cH
	}
	aX = aW
cI:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(ac == 2) != 0 {
		goto cJ
	}
cK:
	iH = m.G1
	if iH == 0 {
		goto cL
	}
	bO = aX
cM:
	iI = m.G1
	if iI == 0 {
		goto cN
	}
	bP = bO
cO:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(ac == 3) != 0 {
		goto cP
	}
cQ:
	iL = m.G1
	if iL == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iV = m.G1
	if iV == 1 {
		h = c
		i = aT
		j = aS
		k = 8
		goto a
	}
	af = dk
	goto aq
cq:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 12
	ig = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(bM)))
	ii = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	ab = ih
	dc = ii
	dd = ij
	goto cr
f:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = a0
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aY
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = ad
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 12
	dk = 0
	goto s
cs:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ac = iq
	goto ct
cu:
	is = m.G0
	de = is - 16
	m.G0 = de
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	t = df
	dg = base.B2i32(df == 0)
	ad = de
	goto cv
cw:
	if dg != 0 {
		goto t
	}
	if t&3 != 0 {
		goto t
	}
	iu = *(*int32)(unsafe.Add(a, uint32(t)))
	if iu&31 == 5 {
		aV = t
		goto cC
	}
t:
	goto cx
cy:
	m.StepsLeft = b - 1
	iw = Fn7699(m, t, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		aY = ab
		aZ = t
		a0 = 0
		goto f
	}
	bN = iw
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN
	goto cB
cD:
	ae = ab
	goto cE
cF:
	m.StepsLeft = b - 1
	iB = Fn9659(m, aV, ae)
	a = m.M
	b = m.StepsLeft
	di = 1
	iC = m.G1
	if iC == di {
		aY = ae
		aZ = aV
		a0 = di
		goto f
	}
	aW = iB
	goto cG
cH:
	if aW != 0 {
		bO = aW
		goto cM
	}
	dj = *(*int32)(unsafe.Add(a, _consts[2]))
	iE = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if iE != 0 {
		bP = dj
		goto cO
	}
	aX = dj
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn5099(m, aX, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		aY = ae
		aZ = aX
		a0 = 2
		goto f
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.G0 = ad + 16
	dk = bO
	goto s
cP:
	m.StepsLeft = b - 1
	Fn5099(m, bP, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		aY = ae
		aZ = bP
		a0 = 3
		goto f
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	a1 = aS
	goto as
at:
	a2 = 0
	iY = m.G1
	if iY == 2 {
		goto cS
	}
	ag = a1
	dl = a2
	dm = a2
cT:
	i6 = m.G1
	if i6 == 2 {
		goto cU
	}
	ah = a2
cV:
	jd = m.G1
	if jd == 0 {
		goto cW
	}
	u = dl
	dp = a2
	ai = dm
cX:
	jf = m.G1
	if jf == 0 {
		goto cY
	}
cZ:
	jh = m.G1
	dq = 0
	if base.B2i32(jh == dq)|base.B2i32(ah == dq) != 0 {
		goto c0
	}
	bS = u
c1:
	jk = m.G1
	if jk == 0 {
		goto c2
	}
c3:
	a3 = bS
c4:
	jl = m.G1
	if jl != 0 {
		goto c5
	}
	aj = ai + 12
c6:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(ah == 1) != 0 {
		goto c7
	}
	a4 = a3
c8:
	jp = m.G1
	if jp == 0 {
		goto c9
	}
	a5 = a4
da:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(ah == 2) != 0 {
		goto db
	}
dc:
	jt = m.G1
	if jt == 0 {
		goto dd
	}
	bT = a5
de:
	ju = m.G1
	if ju == 0 {
		goto df
	}
	bU = bT
dg:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(ah == 3) != 0 {
		goto dh
	}
di:
	jx = m.G1
	if jx == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jH = m.G1
	if jH == 1 {
		h = c
		i = af
		j = a1
		k = 9
		goto a
	}
	a9 = dt
	goto au
cS:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 12
	i2 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	ag = i3
	dl = i4
	dm = i5
	goto cT
g:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = a8
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = a6
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = ai
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 12
	dt = 0
	goto u
cU:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	ah = jc
	goto cV
cW:
	je = m.G0
	dn = je - 16
	m.G0 = dn
	do = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = do
	dp = base.B2i32(do == 0)
	ai = dn
	goto cX
cY:
	if dp != 0 {
		goto v
	}
	if u&3 != 0 {
		goto v
	}
	jg = *(*int32)(unsafe.Add(a, uint32(u)))
	if jg&31 == 5 {
		a3 = u
		goto c4
	}
v:
	goto cZ
c0:
	m.StepsLeft = b - 1
	ji = Fn7699(m, u, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		a6 = ag
		a7 = u
		a8 = 0
		goto g
	}
	bS = ji
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bS
	goto c3
c5:
	aj = ag
	goto c6
c7:
	m.StepsLeft = b - 1
	jn = Fn9659(m, a3, aj)
	a = m.M
	b = m.StepsLeft
	dr = 1
	jo = m.G1
	if jo == dr {
		a6 = aj
		a7 = a3
		a8 = dr
		goto g
	}
	a4 = jn
	goto c8
c9:
	if a4 != 0 {
		bT = a4
		goto de
	}
	ds = *(*int32)(unsafe.Add(a, _consts[2]))
	jq = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if jq != 0 {
		bU = ds
		goto dg
	}
	a5 = ds
	goto da
db:
	m.StepsLeft = b - 1
	Fn5099(m, a5, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		a6 = aj
		a7 = a5
		a8 = 2
		goto g
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	m.G0 = ai + 16
	dt = bT
	goto u
dh:
	m.StepsLeft = b - 1
	Fn5099(m, bU, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		a6 = aj
		a7 = bU
		a8 = 3
		goto g
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ba = 0
	jJ = m.G1
	if jJ == 2 {
		goto dk
	}
	bW = af
	al = a9
	du = ba
	dv = ba
	bb = ba
dl:
	jT = m.G1
	if jT == 2 {
		goto dm
	}
	bc = ba
dn:
	j0 = m.G1
	if j0 == 0 {
		goto do
	}
	bd = du
	am = dv
dp:
	j2 = m.G1
	if j2 == 0 {
		goto dq
	}
	an = bd
dr:
	j3 = m.G1
	dx = 0
	if base.B2i32(j3 == dx)|base.B2i32(bc == dx) != 0 {
		goto ds
	}
	bX = al
dt:
	j6 = m.G1
	if j6 == 0 {
		bh = bX
		dC = an
		dD = bb
		goto du
	}
	be = bX
	dz = an
dv:
	j7 = m.G1
	if j7 == 0 {
		goto dw
	}
	bf = dz
	bg = bb
dx:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(bc == 1) != 0 {
		goto dy
	}
	dB = be
dz:
	bh = dB
	dC = bf
	dD = bg
du:
	kc = m.G1
	if kc == 0 {
		goto dA
	}
	bY = dC
	bZ = dD
dB:
	kd = m.G1
	if kd == 0 {
		goto dC
	}
	bi = bY
dD:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(bc == 2) != 0 {
		goto dE
	}
	dF = bi
dF:
	dG = dF
dG:
	ki = m.G1
	if ki == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ks = m.G1
	if ks == 1 {
		h = c
		i = af
		j = a9
		k = 10
		goto a
	}
	b4 = dH
	goto aw
dk:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 20
	jN = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(ak)))
	jP = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	jS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bW = jO
	al = jS
	du = jP
	dv = jQ
	bb = jR
	goto dl
h:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = b3
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bW
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = b2
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 20
	dH = 0
	goto w
dm:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	bc = jZ
	goto dn
do:
	j1 = m.G0
	dw = j1 - 16
	m.G0 = dw
	bd = 0
	am = dw
	goto dp
dq:
	if bd != 0 {
		be = al
		dz = bd
		goto dv
	}
	an = am + 12
	goto dr
ds:
	dy = 1
	m.StepsLeft = b - 1
	j4 = Fn12579(m, al, an, 28757652, 28757656, dy)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == dy {
		b0 = al
		b1 = an
		b2 = bb
		b3 = 0
		goto h
	}
	bX = j4
	goto dt
dw:
	j8 = *(*int32)(unsafe.Add(a, _consts[40]))
	bf = am + 12
	bg = j8
	goto dx
dy:
	m.StepsLeft = b - 1
	ka = Fn12606(m, be, bf, 28757652, bg)
	a = m.M
	b = m.StepsLeft
	dA = 1
	kb = m.G1
	if kb == dA {
		b0 = be
		b1 = bf
		b2 = bg
		b3 = dA
		goto h
	}
	dB = ka
	goto dz
dA:
	dE = -1
	bY = dE
	bZ = base.B2i32(bh != dE)
	goto dB
dC:
	if bZ != 0 {
		ke = *(*int32)(unsafe.Add(a, _consts[41]))
		bi = ke
		goto dD
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 44
	dG = bY
	goto dG
dE:
	m.StepsLeft = b - 1
	kg = Fn12561(m, bW, bh, bi)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		b0 = bh
		b1 = bi
		b2 = bZ
		b3 = 2
		goto h
	}
	dF = kg
	goto dF
dH:
	m.G0 = am + 16
	dH = dG
	goto w
ax:
	b5 = b4
	goto ay
az:
	if b5 != 0 {
		dI = c
		goto aE
	}
	kv = *(*int32)(unsafe.Add(a, _consts[39]))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = kx
	b6 = kv
	b7 = kw
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5622(m, 25242974, b6, b7, bj)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		h = bj
		i = b6
		j = b7
		k = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = dI + 16
	m.StepsLeft = b
	return 1
}
func Fn5748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aR, aS, aT, aU, aV, j, aW, aX, aY, aZ, a0, a1, a2, c, f int32
	var g, aw, F, y, i, a3, a4, a5, a6, a7, a8, a9, z, ba, G, bb int32
	var ax, ay, bc, ad, H, bd, ae, d, be, bf, az, aA, bg, I, af, bh int32
	var ag, bi, bj, bk, l, bl, aB, ah, ai, aC, aD, aj, bm, aE, n, o int32
	var p, J, A, K, L, bn, aF, bo, bp, B, q, aG, aH, bq, br, bs int32
	var N, O, bt, aI, bu, bv, C, P, h, D, bw, ak, bx, aJ, by, Q int32
	var r, bz, al, e, bA, bB, aK, aL, bC, R, am, bD, an, bE, bF, bG int32
	var s, bH, aM, ao, S, T, ap, bI, aN, t, u, v, w, U, aq, ar int32
	var as, at, bJ, bK, bL, E, aO, aP, V, aQ, bM, bN, bO, au, av, bP int32
	var bQ, bR, bS, W, X, Y, Z, aa, ab, ac, bT, bU, bV, bW, bX, bY int32
	var k, bZ, b0, b1 int32
	var b2, b3 int64
	x = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	c = l0
	f = l1
	g = l2
	aw = x
	F = x
	y = x
	i = x
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	z = x
i:
	ba = m.G1
	if ba != 0 {
		goto j
	}
	G = base.B2i32(c == 0)
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	ad = G
	H = F
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	J = ad
	A = H
	K = y
	L = i
o:
	bn = m.G1
	aF = 0
	if base.B2i32(bn == aF)|base.B2i32(z == aF) != 0 {
		goto p
	}
q:
	bp = m.G1
	if bp == 0 {
		C = J
		P = A
		h = K
		D = L
		goto d
	}
	B = J
	q = A
	aG = K
	aH = L
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	N = aG
	O = aH
t:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(z == 1) != 0 {
		goto u
	}
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
x:
	C = B
	P = q
	h = N
	D = O
d:
	bw = m.G1
	if bw != 0 {
		goto y
	}
	ak = base.B2i32(f == 0)
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	Q = ak
	r = P
B:
	bz = m.G1
	if bz == 0 {
		goto C
	}
	U = Q
	aq = g
	ar = C
	as = r
	at = h
D:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(z == 2) != 0 {
		goto E
	}
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	E = U
	aO = aq
	aP = ar
	V = as
	aQ = at
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	au = aO
	av = aP
J:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(z == 3) != 0 {
		goto K
	}
L:
	bR = m.G1
	if bR == 0 {
		goto M
	}
e:
	bS = m.G1
	if bS == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 28
	aV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c = aW
	f = aX
	g = aY
	aw = aZ
	F = a0
	y = a1
	i = a2
	goto g
c:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ac
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ab
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 28
	m.StepsLeft = b
	return 0
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	z = a9
	goto i
j:
	G = aw
	goto k
l:
	if G != 0 {
		C = G
		P = F
		h = y
		D = i
		goto d
	}
	ax = c & 3
	if ax != 0 {
		C = ax
		P = F
		h = y
		D = i
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(ay)))
	ad = ay
	H = bc
	goto m
n:
	if H != 0 {
		B = ad
		q = H
		aG = y
		aH = i
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(ae+16))))
	be = base.B2i32(d&256 == 0)
	if d&256 == 0 {
		n = d
		o = be
		p = i
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	az = 0
	aA = base.B2i32(bf == az)
	if aA == az {
		goto O
	}
	bj = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		n = bj
		o = aA
		p = i
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	l = bk
P:
	b2 = *(*int64)(unsafe.Add(a, uint32(l+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aB = base.I32_wrap_i64(int64(uint64(b2*base.I64_extend_i32_u(c-bl)) >> 48))
	ah = int32(1) << (uint(aB) % 32)
	ai = int32(uint32(aB)>>3)&8188 + l + 1852
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah&aC != 0 {
		n = l
		o = ai
		p = ah
		goto a
	}
	aD = int32(int64(ah) | int64(aC))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD
	aj = l + 24
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	aE = bm + 1
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(aE)
	n = aj
	o = aE
	p = aD
a:
	J = n
	A = ae
	K = o
	L = p
	goto o
O:
	bg = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		n = d
		o = bg
		p = i
		goto a
	}
	I = 0
	af = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bh = *(*int32)(unsafe.Add(a, uint32(af+36)))
	ag = base.B2i32(bh != ae)
	bi = base.B2i32(base.B2i32(d&128 == I)&ag == I)
	if base.B2i32(d&128 == I)&ag == I {
		l = af
		goto P
	}
	n = af
	o = bi
	p = ag
	goto a
p:
	m.StepsLeft = b - 1
	Fn5729(m, A, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		W = c
		X = g
		Y = J
		Z = A
		aa = K
		ab = L
		ac = 0
		goto c
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	br = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	N = bs
	O = br
	goto t
u:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, c, N)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bu = m.G1
	if bu == aI {
		W = c
		X = g
		Y = B
		Z = q
		aa = N
		ab = O
		ac = aI
		goto c
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	goto x
y:
	ak = c
	goto z
A:
	if ak != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	by = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Q = by
	r = aJ
	goto B
C:
	if Q != 0 {
		E = Q
		aO = g
		aP = C
		V = r
		aQ = h
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(al+16))))
	bA = base.B2i32(e&256 == 0)
	if e&256 == 0 {
		t = e
		u = bA
		v = r
		w = h
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	aK = 0
	aL = base.B2i32(bB == aK)
	if aL == aK {
		goto Q
	}
	bF = base.B2i32(e&64 == 0)
	if e&64 == 0 {
		t = bF
		u = aL
		v = r
		w = h
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	s = bG
R:
	b3 = *(*int64)(unsafe.Add(a, uint32(s+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aM = base.I32_wrap_i64(int64(uint64(b3*base.I64_extend_i32_u(f-bH)) >> 48))
	ao = int32(1) << (uint(aM) % 32)
	S = int32(uint32(aM)>>3)&8188 + s + 1852
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if ao&T != 0 {
		t = s
		u = ao
		v = S
		w = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(int64(ao) | int64(T))
	ap = s + 24
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	aN = bI + 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(aN)
	t = ap
	u = aN
	v = S
	w = T
b:
	U = al
	aq = t
	ar = u
	as = v
	at = w
	goto D
Q:
	bC = base.B2i32(e&64 == 0)
	if e&64 == 0 {
		t = e
		u = bC
		v = r
		w = h
		goto b
	}
	R = 0
	am = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	bD = *(*int32)(unsafe.Add(a, uint32(am+36)))
	an = base.B2i32(bD != al)
	bE = base.B2i32(base.B2i32(e&128 == R)&an == R)
	if base.B2i32(e&128 == R)&an == R {
		s = am
		goto R
	}
	t = am
	u = bE
	v = an
	w = h
	goto b
E:
	m.StepsLeft = b - 1
	Fn5729(m, U, f)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		W = U
		X = aq
		Y = ar
		Z = as
		aa = at
		ab = D
		ac = 2
		goto c
	}
	goto F
G:
	m.StepsLeft = b
	return 0
I:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	au = bO
	av = bN
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32))(m, f, au)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		W = E
		X = au
		Y = av
		Z = V
		aa = aQ
		ab = D
		ac = 3
		goto c
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(V))) = E
	goto e
N:
	m.StepsLeft = b
	return 0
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
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(e) <= 8191 {
		goto g
	}
	if c == 0 {
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = I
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
	*(*int32)(unsafe.Add(a, _consts[43])) = d
	if 4294950912 < uint32(d+-8192) {
		goto c
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = z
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
func Fn6086(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, br, bs, bt, bu, bv, o, bw, bx, by, bz, bA, bB, c, ar, as int32
	var H, d, at, bC, bD, bE, bF, bG, bH, bI, j, bJ, bK, au, av, h int32
	var p, k, bL, Y, C, I, bM, aw, bN, ax, bO, bP, bQ, ay, l, bR int32
	var q, bS, Z, J, aa, az, aA, bT, bU, bV, ab, aB, aC, ac, aD, aE int32
	var aF, ad, aG, ae, af, e, bW, D, bX, bY, bZ, b0, b1, r, b2, b3 int32
	var b4, b5, b6, b7, s, K, L, aH, aI, aJ, b8, b9, ca, cb, cc, cd int32
	var ce, ag, cf, cg, N, aK, aL, ch, ci, cj, O, E, ah, ck, aM, aN int32
	var cl, cm, i, cn, co, aO, t, ai, P, aj, cp, aP, aQ, aR, aS, cq int32
	var aT, aU, aV, aW, aX, cr, aY, cs, ct, aZ, a0, a1, a2, a3, cu, cv int32
	var cw, cx, cy, cz, u, cA, cB, cC, a4, a5, cD, f, cE, cF, a6, cG int32
	var a7, g, F, cH, cI, cJ, cK, cL, cM, cN, cO, ak, cP, al, cQ, a8 int32
	var cR, a9, ba, Q, R, S, T, cS, cT, cU, am, cV, cW, bb, bc, bd int32
	var be, cX, U, V, W, X, cY, cZ, c0, bf, bg, bh, bi, c1, c2, an int32
	var c3, c4, c5, v, w, x, y, z, A, c6, c7, c8, c9, da, db, B int32
	var dc, dd, de int32
	var ao, bj, G, bk, bl, ap, bm, bn, bo, bp, bq, df, dg, dh, di, dj int64
	var aq int64
	_ = cI
	n = 0
	br = m.G1
	if br == 2 {
		goto g
	}
	c = l0
	ar = n
	as = n
	H = n
	d = n
	at = n
h:
	bC = m.G1
	if bC == 2 {
		goto i
	}
	j = n
j:
	bJ = m.G1
	if bJ == 0 {
		goto k
	}
	h = ar
	p = as
	k = at
l:
	bL = m.G1
	if bL == 0 {
		goto m
	}
	C = p
	I = H
n:
	bM = m.G1
	if C != 0 {
		goto o
	}
	aw = 1
p:
	if aw != 0 {
		goto q
	}
	l = h
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	q = C
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	af = l
	e = I
v:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	f = q
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	g = af
	F = d
z:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
B:
	cK = m.G1
	if cK == 0 {
		goto C
	}
D:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	cO = m.G1
	if cO == 0 {
		goto G
	}
	ba = f
H:
	Q = g
	R = ba
	S = e
	T = F
b:
	cS = m.G1
	if cS == 0 {
		goto I
	}
J:
	bb = Q
	bc = R
	bd = S
	be = T
K:
	cX = m.G1
	if cX == 0 {
		goto L
	}
	U = bb
	V = bc
	W = bd
	X = be
d:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
N:
	c0 = m.G1
	if c0 == 0 {
		goto O
	}
	bf = U
	bg = V
	bh = W
	bi = X
P:
	c1 = m.G1
	if c1 == 0 {
		goto Q
	}
	an = c
R:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
T:
	c5 = m.G1
	if c5 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	by = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bw
	ar = bB
	as = bA
	H = bx
	d = by
	at = bz
	goto h
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = A
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	m.StepsLeft = b
	return 0
i:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	j = bI
	goto j
k:
	bK = m.G0
	au = bK - 16
	m.G0 = au
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	h = av
	p = av & 16777216
	k = au
	goto l
m:
	if p != 0 {
		bb = h
		bc = p
		bd = H
		be = d
		goto K
	}
	if c == 0 {
		U = h
		V = p
		W = H
		X = d
		goto d
	}
	Y = c & 3
	if Y|h&2048 != 0 {
		U = h
		V = p
		W = Y
		X = d
		goto d
	}
	C = base.B2i32(h&16415 != 16389)
	I = Y
	goto n
o:
	aw = bM
	goto p
q:
	bN = m.G1
	ax = 0
	if base.B2i32(bN == ax)|base.B2i32(j == ax) != 0 {
		goto V
	}
W:
	bP = m.G1
	if bP != 0 {
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = bQ
Y:
	l = ay
	goto r
V:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		v = c
		w = h
		x = C
		y = I
		z = d
		A = 0
		goto a
	}
	goto W
X:
	ay = h
	goto Y
s:
	if 33554432 <= uint32(l) {
		bf = l
		bg = C
		bh = I
		bi = d
		goto P
	}
	q = l & 32768
	goto t
u:
	if q == 0 {
		goto Z
	}
	aG = c + 16
	ae = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ae == 0 {
		goto aa
	}
	af = ae
	e = aG
	goto v
Z:
	Z = int32(uint32(l)>>20) & 15
	if Z == 0 {
		Q = l
		R = q
		S = Z
		T = d
		goto b
	}
	J = c + 16
	aa = c + 20
	az = Z
	aA = d
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bT != 0 {
		goto ac
	}
	ac = aA
ad:
	aD = 1
	aE = J + aD
	aF = aa + 8
	ad = az - aD
	if ad != 0 {
		J = aE
		aa = aF
		az = ad
		aA = ac
		goto ab
	}
	Q = aE
	R = aF
	S = ad
	T = ac
	goto b
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	bV = *(*int32)(unsafe.Add(a, _consts[45]))
	ao = base.I64_extend_i32_u(bV+bU) + 2198850233
	bj = 0
	G = 32
	bk = 772520036
	bl = int64(uint64(ao) >> (uint(G) % 64))
	ap = 4294967295
	bm = 3924458997
	bn = ao & ap
	bo = bm * bn
	bp = int64(uint64(bo)>>(uint(G)%64)) + bm*bl
	bq = bn*bk + bp&ap
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ao*bj + bj + bk*bl + int64(uint64(bp)>>(uint(G)%64)) + int64(uint64(bq)>>(uint(G)%64))
	*(*int64)(unsafe.Add(a, uint32(k))) = bo&ap | bq<<(uint(G)%64)
	df = *(*int64)(unsafe.Add(a, uint32(k)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(k)))
	ab = base.I32_wrap_i64(df^dg) & 255
	aB = 1
	if uint32(aB) < uint32(ab) {
		goto ae
	}
	aC = aB
af:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aC)
	ac = ab
	goto ad
ae:
	aC = ab
	goto af
aa:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 27761632
	Q = ae
	R = q
	S = aG
	T = d
	goto b
w:
	D = 0
	bX = m.G1
	if bX == 2 {
		goto ag
	}
	s = D
	K = 8
	L = 40
	aH = D
	aI = D
	aJ = D
ah:
	b8 = m.G1
	if b8 == 2 {
		goto ai
	}
	ag = D
aj:
	cf = m.G1
	if cf == 0 {
		goto ak
	}
	O = aH
	E = aI
	ah = aJ
al:
	ck = m.G1
	aM = 0
	if base.B2i32(ck == aM)|base.B2i32(ag == aM) != 0 {
		goto am
	}
	i = L
an:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto ao
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if i&3 != 0 {
		ai = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t&31 != 26 {
		ai = t
		goto c
	}
	if t&127002 == 53274 {
		ai = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t & -131078
	aQ = t
	aR = aO
	aS = E
ap:
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	aT = aQ
	aU = aR
	aV = aS
	aW = base.B2i32(cq&64 == 0)
aq:
	if aW != 0 {
		goto ar
	}
	aX = 1
as:
	if aX != 0 {
		goto at
	}
au:
	ct = m.G1
	if ct == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = 1
	cD = m.G1
	if cD == a5 {
		v = c
		w = af
		x = q
		y = e
		z = d
		A = a5
		goto a
	}
	f = a4
	goto x
ag:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 24
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = b2
	K = b7
	L = b3
	aH = b4
	aI = b5
	aJ = b6
	goto ah
f:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = a3
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ah
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	a4 = 0
	goto e
ai:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ag = ce
	goto aj
ak:
	cg = m.G0
	N = cg - 16
	m.G0 = N
	m.StepsLeft = b - 1
	aK = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aK
	aL = 12
	ch = *(*int32)(unsafe.Add(a, uint32(aK+28)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+aL)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+328)))
	O = N
	E = cj
	ah = N + aL
	goto al
am:
	aN = 1
	m.StepsLeft = b - 1
	cl = Fn5662(m, E, s, K, aN, L, ah)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == aN {
		aZ = s
		a0 = K
		a1 = L
		a2 = E
		a3 = 0
		goto f
	}
	i = cl
	goto an
ao:
	aT = s
	aU = K
	aV = E
	aW = s
	goto aq
c:
	P = int32(uint32(aO-12) >> 2)
	aj = 127
	cp = base.B2i32(uint32(P) < uint32(aj))
	if uint32(P) < uint32(aj) {
		goto aw
	}
	aP = aj
ax:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aP<<19 | 1610612736
	aQ = ai
	aR = P
	aS = cp
	goto ap
aw:
	aP = P
	goto ax
ar:
	aX = cn
	goto as
at:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(ag == 1) != 0 {
		goto ay
	}
az:
	goto au
ay:
	m.StepsLeft = b - 1
	Fn5663(m, i)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cs = m.G1
	if cs == aY {
		aZ = aT
		a0 = aU
		a1 = i
		a2 = aV
		a3 = aY
		goto f
	}
	goto az
av:
	m.G0 = O + 16
	a4 = i
	goto e
y:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 2
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cF | 16777216
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&32768 == 0 {
		goto aA
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a7 = cG
aB:
	g = f + 16
	F = a7
	goto z
aA:
	a7 = int32(uint32(a6)>>16) & 15
	goto aB
A:
	m.StepsLeft = b - 1
	cI = Fn9448(m, g, 27761632, F)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		v = c
		w = g
		x = f
		y = e
		z = F
		A = 2
		goto a
	}
	goto B
C:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cL | 32768
	goto D
E:
	m.StepsLeft = b - 1
	Fn6021(m, c, 2943, f)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		v = c
		w = g
		x = f
		y = e
		z = F
		A = 3
		goto a
	}
	goto F
G:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&32768 != 0 {
		goto aC
	}
	a9 = ak
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 | 32768
	dh = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dj
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = aq
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aq
	ba = ak
	goto H
aC:
	cP = *(*int32)(unsafe.Add(a, uint32(e+20)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 5 <= uint32(al) {
		goto aE
	}
	a8 = 0
aF:
	m.StepsLeft = b - 1
	Fn5863(m, cP, int32(int64(a8)+int64(int32(12)<<(uint(al)%32))))
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = cR
	goto aD
aE:
	cQ = *(*int32)(unsafe.Add(a, uint32(al<<3)+uint32(_consts[47])))
	a8 = cQ << 2
	goto aF
I:
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cT | 16777216
	cU = m.G0
	am = cU - 16
	m.G0 = am
	cV = *(*int32)(unsafe.Add(a, _consts[48]))
	if cV == 0 {
		goto aG
	}
aH:
	m.G0 = am + 16
	goto J
aG:
	m.StepsLeft = b - 1
	cW = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cW
	goto aH
L:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
M:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		v = c
		w = U
		x = V
		y = W
		z = X
		A = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	c2 = *(*int32)(unsafe.Add(a, _consts[44]))
	an = c2
	goto R
S:
	m.StepsLeft = b - 1
	Fn5099(m, an, 25231676, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		v = an
		w = bf
		x = bg
		y = bh
		z = bi
		A = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6264(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ba, bb, bc, bd, be, h, bf, bg, bh, bi, bj, bk, bl, d, at int32
	var au, av, F, aw, r, bm, bn, bo, bp, bq, br, bs, k, bt, bu, ax int32
	var Z, ay, bv, az, G, aA, l, s, bw, H, f, t, u, bx, aB, I int32
	var by, aC, aD, aE, bz, bA, c, bB, aF, aG, aH, J, n, K, bC, aa int32
	var bD, bE, bF, bG, bH, L, bI, bJ, bK, bL, e, i, aI, aJ, bM, bN int32
	var bO, bP, bQ, bR, bS, aK, bT, ab, bU, ac, ad, o, bV, aL, bW, bX int32
	var ae, bY, bZ, b0, b1, b2, b3, b4, b5, b6, N, b7, b8, b9, aM, aN int32
	var ca, af, cb, aO, cc, cd, ce, cf, cg, O, ch, ci, cj, ck, ag, ah int32
	var P, aP, cl, cm, cn, co, cp, cq, cr, aQ, cs, ct, v, ai, aj, cu int32
	var aR, ak, cv, cw, aS, cx, cy, cz, cA, cB, cC, cD, Q, cE, cF, cG int32
	var aT, cH, aU, cI, R, p, aV, S, aW, cJ, aX, cK, cL, aY, T, U int32
	var V, W, cM, aZ, cN, cO, q, cP, cQ, al, a0, am, an, a1, a2, a3 int32
	var a4, a5, a6, X, ao, a7, cR, a8, w, Y, cS, ap, aq, cT, cU, ar int32
	var cV, a9, x, cW, y, z, A, B, C, D, E, cX, cY, cZ, c0, c1 int32
	var c2, j, c3, c4, c5 int32
	var as, c6, c7 int64
	g = 0
	ba = m.G1
	if ba == 2 {
		goto k
	}
	d = l0
	at = g
	au = g
	av = g
	F = g
	aw = g
	r = g
l:
	bm = m.G1
	if bm == 2 {
		goto m
	}
	k = g
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	H = at
	f = au
	t = av
	u = aw
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	I = H
r:
	by = m.G1
	aC = 0
	if base.B2i32(by == aC)|base.B2i32(k == aC) != 0 {
		goto s
	}
	c = I
t:
	bB = m.G1
	if bB == 0 {
		goto u
	}
	J = d
	n = t
	K = F
v:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	af = J
x:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	aU = af
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	p = aU
	aV = c
	S = n
	aW = K
B:
	cJ = m.G1
	if cJ == 0 {
		goto C
	}
	T = aV
	U = f
	V = aW
	W = r
D:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	q = T
F:
	cP = m.G1
	if cP == 0 {
		goto G
	}
	a2 = p
	a3 = U
	a4 = S
	a5 = V
H:
	a6 = a2
	X = a3
	ao = a4
	a7 = a5
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = m.G1
	if cR == 0 {
		goto J
	}
	w = a6
	Y = a7
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	aq = Y
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(k == 4) != 0 {
		goto N
	}
O:
	ar = aq
e:
	cV = m.G1
	if cV == 0 {
		goto P
	}
Q:
	x = q
b:
	cW = m.G1
	if cW == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bf
	at = bl
	au = bg
	av = bh
	F = bi
	aw = bj
	r = bk
	goto l
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = E
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = D
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 28
	m.StepsLeft = b
	return 0
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	k = bs
	goto n
o:
	bu = m.G0
	ax = bu - 16
	m.G0 = ax
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z&31 != 26 {
		goto g
	}
	if Z&127002 == 53274 {
		goto g
	}
	if Z&131072 != 0 {
		goto S
	}
	ay = 1610612736
T:
	az = ay
U:
	l = az
	s = d + 4
c:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	H = base.B2i32(l&67108864 == 0)
	f = l
	t = bw
	u = ax
	goto p
f:
	G = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch d {
	case 0:
		l = G
		s = 28518452
		goto c
	default:
	case 2:
		goto V
	case 6:
		goto W
	}
	if d&1 != 0 {
		goto X
	}
	aA = 28520028
Y:
	l = G
	s = aA
	goto c
g:
	bv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	az = bv
	goto U
S:
	ay = 1879048193
	goto T
W:
	l = G
	s = 28518448
	goto c
V:
	l = G
	s = 28518444
	goto c
X:
	aA = 28518380
	goto Y
q:
	if H != 0 {
		p = d
		aV = H
		S = t
		aW = F
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aB
	I = aB
	goto r
s:
	aD = 0
	aE = 1
	m.StepsLeft = b - 1
	bz = Fn5661(m, I, t, 53274, aD, aE, 36)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == aE {
		y = d
		z = I
		A = f
		B = t
		C = F
		D = r
		E = aD
		goto a
	}
	c = bz
	goto t
u:
	if c != 0 {
		goto Z
	}
	aF = 0
aa:
	aG = d + 12
	if d != 0 {
		goto ab
	}
	aH = 0
ac:
	J = aH
	n = aF
	K = aG
	goto v
Z:
	aF = c + 12
	goto aa
ab:
	aH = aG
	goto ac
w:
	aa = 0
	bD = m.G1
	if bD == 2 {
		goto ad
	}
	e = n
	i = J
	aI = aa
	aJ = aa
ae:
	bM = m.G1
	if bM == 2 {
		goto af
	}
	aK = aa
ag:
	bT = m.G1
	if bT == 0 {
		goto ah
	}
	ad = aI
	o = aJ
ai:
	bV = m.G1
	aL = 0
	if base.B2i32(bV == aL)|base.B2i32(aK == aL) != 0 {
		goto aj
	}
	ae = ad
ak:
	bY = m.G1
	if bY == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = 1
	ca = m.G1
	if ca == aN {
		y = J
		z = c
		A = f
		B = n
		C = K
		D = r
		E = aN
		goto a
	}
	af = aM
	goto x
ad:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	e = bI
	i = bJ
	aI = bL
	aJ = bK
	goto ae
am:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ad
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	aM = 0
	goto h
af:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aK = bS
	goto ag
ah:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 5 <= uint32(ab) {
		goto an
	}
	ac = 0
ao:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(e))) = as
	ad = ac
	o = int32(int64(ac) + int64(int32(12)<<(uint(ab)%32)))
	goto ai
an:
	bU = *(*int32)(unsafe.Add(a, uint32(ab<<3)+uint32(_consts[47])))
	ac = bU << 2
	goto ao
aj:
	m.StepsLeft = b - 1
	bW = Fn5838(m, o)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto am
	}
	ae = bW
	goto ak
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bZ
	c6 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e))) = c7
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ae
	if o == 0 {
		goto i
	}
	if o == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	base.MemoryCopy(m, ae, b0, o)
i:
	aM = e
	goto h
y:
	aO = 0
	cc = m.G1
	if cc == 2 {
		goto ap
	}
	ag = n
	ah = 3111
	P = c
	aP = aO
aq:
	cl = m.G1
	if cl == 2 {
		goto ar
	}
	aQ = aO
as:
	cs = m.G1
	if cs == 0 {
		goto at
	}
	ai = ah
	aj = aP
au:
	cu = m.G1
	aR = 0
	if base.B2i32(cu == aR)|base.B2i32(aQ == aR) != 0 {
		goto av
	}
	aS = P
aw:
	cx = m.G1
	if cx == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cH = m.G1
	if cH == 1 {
		y = af
		z = c
		A = f
		B = n
		C = K
		D = r
		E = 2
		goto a
	}
	aU = aT
	goto z
ap:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ag = ch
	ah = ci
	P = cj
	aP = ck
	goto aq
ay:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ak
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aj
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	aT = 0
	goto j
ar:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aQ = cr
	goto as
at:
	ct = m.G0
	v = ct - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ah
	ai = v + 8
	aj = v
	goto au
av:
	ak = 0
	m.StepsLeft = b - 1
	cv = Fn9484(m, ag, 4482, ak, ai, ak)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ay
	}
	aS = cv
	goto aw
ax:
	m.G0 = aj + 16
	aT = aS
	goto j
A:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&31 != 26 {
		goto d
	}
	if R&127002 == 53274 {
		goto d
	}
	if f&268435456 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R & -131078
	x = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	x = c
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = R | 131072
	x = c
	goto b
C:
	aX = f & 524287 * 20
	cK = *(*int32)(unsafe.Add(a, _consts[49]))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aX+cK+17))))
	aY = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aY
	T = cL<<2 + 12
	U = f & -1677721601
	V = aX
	W = aY
	goto D
E:
	aZ = 1
	m.StepsLeft = b - 1
	cN = Fn5661(m, W, S, 53274, U, aZ, T)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == aZ {
		y = p
		z = T
		A = U
		B = S
		C = V
		D = W
		E = 3
		goto a
	}
	q = cN
	goto F
G:
	cQ = *(*int32)(unsafe.Add(a, _consts[49]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(V+cQ+16))))
	if al == 0 {
		x = q
		goto b
	}
	a0 = q + 12
	am = al << 2
	if am != 0 {
		goto aA
	}
	a1 = p
aB:
	a2 = a1
	a3 = a0
	a4 = al
	a5 = am
	goto H
aA:
	if p != 0 {
		goto aC
	}
	an = 0
aD:
	base.MemoryCopy(m, a0, an, am)
	a1 = an
	goto aB
aC:
	an = p + 12
	goto aD
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	w = a8
	Y = base.B2i32(a8 == 0)
	goto K
L:
	if Y != 0 {
		ar = Y
		goto e
	}
	ap = w & 3
	if ap != 0 {
		ar = ap
		goto e
	}
	aq = ap
	goto M
N:
	m.StepsLeft = b - 1
	Fn5669(m, q, w)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		y = w
		z = q
		A = X
		B = ao
		C = aq
		D = W
		E = 4
		goto a
	}
	goto O
P:
	a9 = ao - 1
	if a9 != 0 {
		a6 = w
		X = X + 4
		ao = a9
		a7 = ar
		goto I
	}
	goto Q
R:
	m.G0 = u + 16
	m.StepsLeft = b
	return x
}
func Fn6349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bX, bY, bZ, b0, b1, r, b2, b3, b4, b5, b6, b7, b8, e, d int32
	var c, g, aT, w, aU, b9, ca, cb, cc, cd, ce, cf, f, cg, ch, aV int32
	var L, h, ci, aW, cj, aX, al, ck, cl, cm, cn, co, aY, cp, cq, aZ int32
	var a0, cr, cs, ct, cu, cv, cw, cx, a1, cy, cz, am, a2, an, ao, cA int32
	var a3, cB, cC, cD, cE, cF, cG, cH, cI, a4, cJ, cK, cL, cM, cN, cO int32
	var N, cP, cQ, a5, O, cR, ap, cS, cT, aq, cU, ar, as, cV, a6, cW int32
	var s, A, cX, a7, cY, at, cZ, c0, c1, c2, c3, a8, c4, c5, a9, au int32
	var c6, c7, c8, c9, da, db, dc, ba, dd, de, av, df, bb, dg, dh, P int32
	var di, bc, dj, dk, aw, ax, dl, dm, dn, do, dp, dq, bd, dr, ds, dt int32
	var be, du, B, dv, dw, dx, dy, dz, dA, dB, bf, dC, dD, C, ay, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, bg, dM, dN, dO, dP, bh, dQ, dR, dS int32
	var dT, dU, dV, bi, dW, dX, dY, dZ, D, d0, d1, d2, bj, bk, d3, d4 int32
	var Q, bl, bm, bn, bo, d5, R, S, az, aA, d6, d7, d8, aB, d9, t int32
	var u, aC, aD, ea, bp, eb, T, U, ec, V, ed, ee, ef, eg, eh, aE int32
	var ei, ej, ek, i, E, bq, el, em, en, eo, ep, eq, er, aF, es, x int32
	var et, eu, br, bs, bt, W, X, ev, aG, bu, ew, bv, ex, ey, ez, bw int32
	var eA, bx, by, Y, Z, eB, bz, eC, eD, bA, bB, bC, eE, eF, eG, eH int32
	var eI, eJ, aH, eK, eL, eM, bD, eN, aI, eO, aa, eP, eQ, ab, eR, F int32
	var eS, eT, eU, eV, eW, G, eX, eY, eZ, e0, j, H, bE, bF, e1, e2 int32
	var e3, e4, e5, e6, e7, aJ, e8, e9, aK, bG, aL, y, aM, fa, fb, bH int32
	var bI, bJ, ac, ad, fc, aN, bK, fd, bL, fe, ff, fg, bM, fh, bN, bO int32
	var ae, af, fi, bP, fj, fk, bQ, bR, bS, fl, fm, fn, fo, fp, fq, I int32
	var fr, fs, ft, bT, fu, aO, fv, fw, ag, ah, fx, fy, fz, aP, fA, aQ int32
	var z, fB, bU, aR, bV, aS, fC, fD, fE, ai, fF, k, l, n, o, p int32
	var q, fG, fH, fI, fJ, fK, fL, v, fM, fN, fO int32
	var fP, fQ, J, fR, aj, fS, ak, bW int64
	_ = dM
	K = 0
	bX = m.G1
	if bX == 2 {
		goto p
	}
	e = l0
	d = l1
	c = l2
	g = l3
	aT = K
	w = K
	aU = K
q:
	b9 = m.G1
	if b9 == 2 {
		goto r
	}
	f = K
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	L = aT
	h = aU
u:
	ci = m.G1
	if L != 0 {
		goto v
	}
	aW = 1
w:
	if aW == 0 {
		ai = d
		goto b
	}
	cj = m.G1
	aX = 0
	if base.B2i32(cj == aX)|base.B2i32(f == aX) != 0 {
		goto x
	}
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	N = L
A:
	cP = m.G1
	if cP == 0 {
		goto B
	}
	O = N
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	aq = w
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
G:
	ar = O
	as = aq
e:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	s = ar
	A = as
I:
	cX = m.G1
	if A != 0 {
		goto J
	}
	a7 = 1
K:
	if a7 != 0 {
		goto L
	}
	D = A
M:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
O:
	d1 = m.G1
	if d1 == 0 {
		goto P
	}
	R = e
	S = d
	az = g
	aA = s
Q:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	aB = S
S:
	d9 = m.G1
	if d9 == 0 {
		ai = aB
		goto b
	}
	t = R
	u = aB
	aC = az
	aD = aA
f:
	ea = m.G1
	if ea == 0 {
		goto T
	}
	T = aC
	U = aD
U:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	aI = U
W:
	eO = m.G1
	if eO != 0 {
		goto X
	}
	aa = base.B2i32(aI == 0)
Y:
	eP = m.G1
	if eP == 0 {
		goto Z
	}
	ab = T
aa:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	aO = ab
ac:
	fv = m.G1
	if fv == 0 {
		goto ad
	}
	ag = t
	ah = u
ae:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	aP = ah
ag:
	fA = m.G1
	if fA == 0 {
		ai = aP
		goto b
	}
	aQ = ag
	z = aP
g:
	fB = m.G1
	if fB == 0 {
		goto ah
	}
ai:
	ai = z
b:
	fF = m.G1
	if fF == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = b2
	d = b8
	c = b3
	g = b4
	aT = b5
	w = b6
	aU = b7
	goto q
a:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = q
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = h
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 28
	m.StepsLeft = b
	return 0
r:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto s
t:
	ch = m.G0
	aV = ch - 16
	m.G0 = aV
	L = base.B2i32(d <= 0)
	h = aV
	goto u
v:
	aW = ci
	goto w
x:
	al = 0
	ck = m.G1
	if ck == 2 {
		goto ak
	}
	aZ = al
	a0 = al
al:
	cr = m.G1
	if cr == 2 {
		goto am
	}
	a1 = al
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	an = aZ
	ao = a0
ap:
	cA = m.G1
	a3 = 0
	if base.B2i32(cA == a3)|base.B2i32(a1 == a3) != 0 {
		goto aq
	}
ar:
	cC = m.G1
	if cC == 0 {
		goto as
	}
h:
	cM = m.G1
	if cM == 1 {
		k = e
		l = d
		n = g
		o = L
		p = w
		q = 0
		goto a
	}
	goto y
ak:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aY)))
	cq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = cq
	a0 = cp
	goto al
at:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ao
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = an
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
am:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	a1 = cx
	goto an
ao:
	cz = m.G0
	am = cz - 16
	m.G0 = am
	m.StepsLeft = b - 1
	a2 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a2
	an = a2
	ao = am
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn10226(m, an)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto at
	}
	goto ar
as:
	m.G0 = ao + 16
	goto h
z:
	cO = *(*int32)(unsafe.Add(a, uint32(c+32)))
	N = cO
	goto A
B:
	if N != 0 {
		ar = N
		as = w
		goto e
	}
	if g == 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = 8192
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 0
	O = c + 32
	goto C
au:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	a5 = cQ & 8
	if a5 != 0 {
		ar = a5
		as = w
		goto e
	}
	goto av
D:
	ap = 1
	m.StepsLeft = b - 1
	cS = Fn5762(m, 8192, ap)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == ap {
		k = e
		l = d
		n = g
		o = O
		p = w
		q = ap
		goto a
	}
	aq = cS
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	goto G
H:
	a6 = c + 124
	cW = *(*int32)(unsafe.Add(a, uint32(a6)))
	s = a6
	A = base.B2i32(cW != 2)
	goto I
J:
	a7 = cX
	goto K
L:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	B = A
ax:
	dv = m.G1
	if dv == 0 {
		goto ay
	}
az:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto aA
	}
aB:
	D = B
	goto M
aw:
	at = 0
	cZ = m.G1
	if cZ == 2 {
		goto aC
	}
	a9 = at
	au = at
aD:
	c6 = m.G1
	if c6 == 2 {
		goto aE
	}
	ba = at
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	av = a9
aH:
	df = m.G1
	bb = 0
	if base.B2i32(df == bb)|base.B2i32(ba == bb) != 0 {
		goto aI
	}
	P = au
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	du = m.G1
	if du == 1 {
		k = e
		l = d
		n = g
		o = s
		p = A
		q = 2
		goto a
	}
	B = be
	goto ax
aC:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	c5 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = c4
	au = c5
	goto aD
aL:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = av
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = au
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	be = 0
	goto i
aE:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ba = dc
	goto aF
aG:
	de = *(*int32)(unsafe.Add(a, _consts[50]))
	av = de
	goto aH
aI:
	m.StepsLeft = b - 1
	dg = Fn5675(m, av, 24, 27877552)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aL
	}
	P = dg
	goto aJ
aK:
	bc = P + 20
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if dj&1 == 0 {
		goto aM
	}
	aw = bc
aN:
	ax = aw + 16
	*(*int32)(unsafe.Add(a, uint32(aw+20))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax))) = ax
	be = P
	goto i
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(bc)))
	aw = dk
	goto aN
ay:
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	goto az
aA:
	dx = m.G1
	if dx == 2 {
		goto aO
	}
	C = B
	ay = 1
aP:
	dE = m.G1
	dF = m.G1
	if dF == 2 {
		goto aQ
	}
	bg = 0
aR:
	if base.B2i32(dE == 0)|base.B2i32(bg == 0) != 0 {
		goto aS
	}
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
j:
	dZ = m.G1
	if dZ == 1 {
		k = e
		l = d
		n = g
		o = s
		p = B
		q = 3
		goto a
	}
	goto aB
aO:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	dD = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	C = dC
	ay = dD
	goto aP
aV:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = C
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ay
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	goto j
aQ:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bg = dL
	goto aR
aS:
	m.StepsLeft = b - 1
	dM = Fn5144(m, C, 27877552)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aV
	}
	goto aT
aU:
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if ay != 0 {
		goto aW
	}
	bh = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(C))) = dP&-8193 | bh
	goto j
aW:
	bh = 8192
	goto aX
N:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	goto O
P:
	if g == 0 {
		goto aY
	}
aZ:
	bk = *(*int32)(unsafe.Add(a, uint32(c+32)))
	d3 = base.B2i32(bk == 0)
	if bk == 0 {
		t = e
		u = d
		aC = d3
		aD = s
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	Q = d4 + d
	bl = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bm = base.B2i32(Q < bl)
	if Q < bl {
		t = e
		u = d
		aC = bm
		aD = Q
		goto f
	}
	bn = bm
	bo = Q
a0:
	d5 = *(*int32)(unsafe.Add(a, uint32(c+124)))
	R = d5
	S = h + 4
	az = bn
	aA = bo
	goto Q
aY:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	bj = d2 & 24
	if bj != 0 {
		bn = bj
		bo = s
		goto a0
	}
	goto aZ
R:
	m.StepsLeft = b - 1
	d7 = Fn10160(m, R, 3143, S)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		k = R
		l = S
		n = az
		o = aA
		p = D
		q = 4
		goto a
	}
	aB = d7
	goto S
T:
	bp = c + 124
	eb = *(*int32)(unsafe.Add(a, uint32(bp)))
	T = bp
	U = eb
	goto U
V:
	V = 0
	ed = m.G1
	if ed == 2 {
		goto a1
	}
	i = U
	E = V
	bq = V
a2:
	el = m.G1
	if el == 2 {
		goto a3
	}
	aF = V
a4:
	es = m.G1
	if es != 0 {
		goto a5
	}
	x = base.B2i32(i == 0)
a6:
	et = m.G1
	if et == 0 {
		goto a7
	}
	bt = V
	W = E
	X = x
a8:
	ev = m.G1
	if ev == 0 {
		goto a9
	}
ba:
	ew = m.G1
	bv = 0
	if base.B2i32(ew == bv)|base.B2i32(aF == bv) != 0 {
		goto bb
	}
bc:
	ey = m.G1
	if ey == 0 {
		goto bd
	}
be:
	ez = m.G1
	if ez == 0 {
		goto bf
	}
	Y = W
	Z = X
c:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aF == 1) != 0 {
		goto bg
	}
bh:
	eD = m.G1
	if eD == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eN = m.G1
	if eN == 1 {
		k = t
		l = u
		n = T
		o = U
		p = D
		q = 5
		goto a
	}
	aI = bD
	goto W
a1:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 12
	eh = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(aE)))
	ej = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	i = ei
	E = ek
	bq = ej
	goto a2
l:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bC
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = i
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bA
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 12
	bD = 0
	goto k
a3:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aF = er
	goto a4
a5:
	x = bq
	goto a6
a7:
	if x != 0 {
		Y = E
		Z = x
		goto c
	}
	if i&3 != 0 {
		Y = E
		Z = x
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if eu&31 != 12 {
		Y = E
		Z = x
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bs = br & -2
	bt = bs
	W = br
	X = bs
	goto a8
a9:
	aG = bt
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 27877552 {
		goto be
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aG+52)))
	if bu != 0 {
		aG = bu
		goto bj
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5139(m, X, 27877552)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bA = W
		bB = X
		bC = 0
		goto l
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bw = i + 20
	if W&1 != 0 {
		goto bk
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = eA
bl:
	fP = *(*int64)(unsafe.Add(a, uint32(bx)))
	if fP == 0 {
		goto bm
	}
	by = 6
bn:
	bD = by
	goto k
bk:
	bx = bw
	goto bl
bm:
	by = 0
	goto bn
bg:
	m.StepsLeft = b - 1
	Fn5140(m, i, 25171316)
	a = m.M
	b = m.StepsLeft
	bz = 1
	eC = m.G1
	if eC == bz {
		bA = Y
		bB = Z
		bC = bz
		goto l
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aa = aI
	goto Y
Z:
	if aa != 0 {
		aQ = t
		z = u
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(T)))
	ab = eQ
	goto aa
ab:
	F = 0
	eS = m.G1
	if eS == 2 {
		goto bo
	}
	j = ab
	H = F
	bE = F
	bF = F
	J = 0
bp:
	e1 = m.G1
	if e1 == 2 {
		goto bq
	}
	aJ = F
br:
	e8 = m.G1
	if e8 == 0 {
		goto bs
	}
	aL = F
	y = bE
	aM = bF
bt:
	fa = m.G1
	if fa == 0 {
		goto bu
	}
	bJ = aL
	ac = H
	ad = y
	aj = J
bv:
	fc = m.G1
	if fc == 0 {
		goto bw
	}
bx:
	fd = m.G1
	bL = 0
	if base.B2i32(fd == bL)|base.B2i32(aJ == bL) != 0 {
		goto by
	}
bz:
	ff = m.G1
	if ff == 0 {
		goto bA
	}
bB:
	fg = m.G1
	if fg == 0 {
		goto bC
	}
	ae = ac
	af = ad
	ak = aj
d:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(aJ == 1) != 0 {
		goto bD
	}
bE:
	fk = m.G1
	if fk == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fu = m.G1
	if fu == 1 {
		k = t
		l = u
		n = ab
		o = aa
		p = D
		q = 6
		goto a
	}
	aO = bT
	goto ac
bo:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 24
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(G)))
	eY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(G)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	j = eX
	H = e0
	bE = eY
	bF = eZ
	J = fQ
	goto bp
n:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bS
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bQ
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 24
	bT = 0
	goto m
bq:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aJ = e7
	goto br
bs:
	e9 = m.G0
	aK = e9 - 16
	m.G0 = aK
	m.StepsLeft = b - 1
	bG = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bG
	aL = bG
	y = base.B2i32(j == 0)
	aM = aK
	goto bt
bu:
	if y != 0 {
		ae = H
		af = y
		ak = J
		goto d
	}
	if j&3 != 0 {
		ae = H
		af = y
		ak = J
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	if fb&31 != 12 {
		ae = H
		af = y
		ak = J
		goto d
	}
	fR = *(*int64)(unsafe.Add(a, uint32(aL+32)))
	bH = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bI = bH & -2
	bJ = bI
	ac = bH
	ad = bI
	aj = fR
	goto bv
bw:
	aN = bJ
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 27877552 {
		goto bB
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	if bK != 0 {
		aN = bK
		goto bG
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5139(m, ad, 27877552)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bQ = ac
		bR = ad
		bW = aj
		bS = 0
		goto n
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	bM = j + 20
	if ac&1 != 0 {
		goto bH
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = fh
bI:
	fS = *(*int64)(unsafe.Add(a, uint32(bN)))
	m.G0 = aM + 16
	if aj == fS {
		goto bJ
	}
	bO = 0
bK:
	bT = bO
	goto m
bH:
	bN = bM
	goto bI
bJ:
	bO = 6
	goto bK
bD:
	m.StepsLeft = b - 1
	Fn5140(m, j, 25171316)
	a = m.M
	b = m.StepsLeft
	bP = 1
	fj = m.G1
	if fj == bP {
		bQ = ae
		bR = af
		bW = ak
		bS = bP
		goto n
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if aO != 0 {
		aQ = t
		z = u
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c+124)))
	ag = fw
	ah = h + 4
	goto ae
af:
	m.StepsLeft = b - 1
	fy = Fn10160(m, ag, 3144, ah)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		k = ag
		l = ah
		n = aO
		o = aa
		p = D
		q = 7
		goto a
	}
	aP = fy
	goto ag
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bU != 0 {
		goto bL
	}
bM:
	aS = c + 40
	if z != 0 {
		goto bN
	}
bO:
	fE = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = z + fE
	goto ai
bL:
	aR = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if aR == 0 {
		goto o
	}
	if aR == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+32)))
	base.MemoryCopy(m, bV, bV+bU, aR)
o:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 0
	goto bM
bN:
	fC = *(*int32)(unsafe.Add(a, uint32(c+32)))
	fD = *(*int32)(unsafe.Add(a, uint32(aS)))
	base.MemoryCopy(m, fC+fD, aQ, z)
	goto bO
aj:
	m.G0 = h + 16
	m.StepsLeft = b
	return ai
}
func Fn6435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bF, bG, bH, bI, bJ, q, bK, bL, bM, bN, bO, n, E, F, aJ int32
	var aK, bP, bQ, bR, bS, bT, bU, bV, f, bW, bX, G, e, ai, bY, aL int32
	var H, bZ, b0, b1, b2, b3, aj, b4, b5, b6, r, aM, aN, b7, b8, b9 int32
	var ca, cb, cc, cd, s, ce, cf, aO, aP, k, aQ, t, cg, ch, ci, aR int32
	var cj, ck, ak, cl, I, cm, u, cn, co, aS, cp, J, cq, aT, cr, K int32
	var cs, ct, cu, aU, cv, al, cw, cx, cy, L, N, O, cz, cA, cB, cC int32
	var cD, cE, am, cF, cG, cH, cI, cJ, aV, an, cK, P, cL, cM, aW, cN int32
	var c, cO, cP, aX, aY, aZ, a0, cQ, Q, cR, R, a1, ao, v, cS, cT int32
	var cU, ap, cV, a2, cW, a3, cX, o, a4, cY, l, a5, cZ, S, T, a6 int32
	var w, aq, c0, ar, c1, c2, c3, c4, c5, a7, c6, c7, a8, a9, c8, c9 int32
	var da, db, dc, dd, de, ba, df, dg, bb, dh, as, U, di, bc, at, au int32
	var bd, dj, x, dk, dl, V, dm, be, av, dn, bf, y, bg, do, dp, dq int32
	var dr, ds, dt, du, dv, bh, dw, dx, dy, dz, bi, dA, W, dB, bj, dC int32
	var dD, d, dE, dF, dG, X, bk, aw, z, dH, dI, dJ, ax, dK, bl, dL int32
	var bm, dM, p, bn, dN, bo, bp, Y, Z, A, dO, ay, az, aa, dP, dQ int32
	var dR, dS, dT, dU, dV, bq, dW, dX, aA, ab, dY, dZ, d0, d1, d2, d3 int32
	var d4, br, d5, d6, bs, d7, bt, d8, d9, ea, eb, ec, ed, ee, ef, bu int32
	var eg, eh, ei, ej, ek, bv, aB, ac, el, ad, em, en, eo, ep, eq, er int32
	var bw, es, et, aC, ae, eu, ev, ew, ex, ey, ez, eA, bx, eB, eC, by int32
	var eD, bz, eE, eF, eG, eH, eI, eJ, eK, eL, bA, eM, eN, eO, eP, eQ int32
	var B, C, af, eR, eS, eT, eU, eV, eW, eX, aD, eY, eZ, e0, ag, aE int32
	var aF, e1, e2, e3, e4, e5, e6, e7, aG, e8, bB, e9, fa, aH, fb, bC int32
	var fc, fd, bD, bE, fe, ff, fg, fh, fi, fj, aI, fk, fl, fm, fn, fo int32
	var g, h, i, j, fp, fq, fr, fs, ft, fu, D, fv, fw, fx int32
	_, _ = cX, dM
	ah = 0
	bF = m.G1
	if bF == 2 {
		goto l
	}
	n = l0
	E = l1
	F = l2
	aJ = ah
	aK = ah
m:
	bP = m.G1
	if bP == 2 {
		goto n
	}
	f = ah
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	e = aJ
	ai = aK
q:
	bY = m.G1
	aL = 0
	if base.B2i32(bY == aL)|base.B2i32(f == aL) != 0 {
		goto r
	}
s:
	cJ = m.G1
	if cJ == 0 {
		goto t
	}
u:
	aV = E
	an = F
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = m.G1
	if cK != 0 {
		goto w
	}
	P = e + 20
x:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	c = an
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	aZ = P
B:
	a0 = aZ
C:
	cQ = m.G1
	if cQ != 0 {
		goto D
	}
	Q = base.B2i32(c < 0)
E:
	cR = m.G1
	if cR == 0 {
		goto F
	}
	ao = n
	v = Q
G:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	ap = ao
I:
	cV = m.G1
	if cV == 0 {
		goto J
	}
	l = ap
	a5 = v
K:
	cZ = m.G1
	if cZ == 0 {
		goto L
	}
	w = a5
	aq = c
M:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	bi = aq
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = m.G1
	if dA != 0 {
		goto Q
	}
	W = e + 20
R:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	d = W
T:
	dE = m.G1
	if dE == 0 {
		goto U
	}
f:
	dG = m.G1
	if dG == 0 {
		goto V
	}
	aw = l
	z = w
W:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	ax = aw
Y:
	dK = m.G1
	if dK == 0 {
		goto Z
	}
	bo = ax
	bp = z
aa:
	Y = bo
	Z = bp
	A = d
d:
	dO = m.G1
	if dO == 0 {
		goto ab
	}
	ay = Y
	az = Z
	aa = A
ac:
	dP = m.G1
	if dP == 0 {
		goto ad
	}
ae:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
ag:
	ek = m.G1
	if ek == 0 {
		goto ah
	}
	bv = ay
	aB = az
	ac = aa
ai:
	el = m.G1
	if el == 0 {
		goto aj
	}
	ad = bv
ak:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	eQ = m.G1
	if eQ == 0 {
		goto an
	}
	B = ad
	C = aB
	af = ac
e:
	eR = m.G1
	if eR == 0 {
		goto ao
	}
ap:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	fo = m.G1
	if fo == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = bK
	E = bO
	F = bL
	aJ = bM
	aK = bN
	goto m
a:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = j
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ai
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 20
	m.StepsLeft = b
	return 0
n:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	f = bV
	goto o
p:
	bX = m.G0
	G = bX - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = n
	e = G
	ai = G + 20
	goto q
r:
	H = 0
	bZ = m.G1
	if bZ == 2 {
		goto at
	}
	r = ai
	aM = H
	aN = H
au:
	b7 = m.G1
	if b7 == 2 {
		goto av
	}
	s = H
aw:
	ce = m.G1
	if ce == 0 {
		goto ax
	}
	k = aM
	aQ = H
	t = aN
ay:
	cg = m.G1
	if cg == 0 {
		goto az
	}
aA:
	ci = m.G1
	aR = 0
	if base.B2i32(ci == aR)|base.B2i32(s == aR) != 0 {
		goto aB
	}
	ak = k
aC:
	cl = m.G1
	if cl == 0 {
		goto aD
	}
aE:
	I = ak
aF:
	cm = m.G1
	if cm != 0 {
		goto aG
	}
	u = t + 12
aH:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(s == 1) != 0 {
		goto aI
	}
	J = I
aJ:
	cq = m.G1
	if cq == 0 {
		goto aK
	}
	K = J
aL:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(s == 2) != 0 {
		goto aM
	}
aN:
	cu = m.G1
	if cu == 0 {
		goto aO
	}
	aU = K
aP:
	cv = m.G1
	if cv == 0 {
		goto aQ
	}
	al = aU
aR:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(s == 3) != 0 {
		goto aS
	}
aT:
	cy = m.G1
	if cy == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cI = m.G1
	if cI == 1 {
		g = n
		h = E
		i = F
		j = 0
		goto a
	}
	goto s
at:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	r = b4
	aM = b5
	aN = b6
	goto au
b:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = O
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(am))) = L
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = t
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 12
	goto g
av:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	s = cd
	goto aw
ax:
	cf = m.G0
	aO = cf - 16
	m.G0 = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	k = aP
	aQ = base.B2i32(aP == 0)
	t = aO
	goto ay
az:
	if aQ != 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if ch&31 == 5 {
		I = k
		goto aF
	}
h:
	goto aA
aB:
	m.StepsLeft = b - 1
	cj = Fn7699(m, k, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		L = r
		N = k
		O = 0
		goto b
	}
	ak = cj
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	goto aE
aG:
	u = r
	goto aH
aI:
	m.StepsLeft = b - 1
	co = Fn9659(m, I, u)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cp = m.G1
	if cp == aS {
		L = u
		N = I
		O = aS
		goto b
	}
	J = co
	goto aJ
aK:
	if J != 0 {
		aU = J
		goto aP
	}
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cr != 0 {
		al = aT
		goto aR
	}
	K = aT
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5099(m, K, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		L = u
		N = K
		O = 2
		goto b
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = t + 16
	goto g
aS:
	m.StepsLeft = b - 1
	Fn5099(m, al, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		L = u
		N = al
		O = 3
		goto b
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	goto u
w:
	P = aV
	goto x
y:
	m.StepsLeft = b - 1
	cM = Fn10232(m, 3155, P, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cN = m.G1
	if cN == aW {
		g = n
		h = P
		i = an
		j = aW
		goto a
	}
	c = cM
	goto z
A:
	cP = base.B2i32(0 <= c)
	if 0 <= c {
		a0 = cP
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, _consts[39]))
	aY = base.B2i32(aX == 27)
	if aX == 27 {
		aV = aY
		an = c
		goto v
	}
	aZ = aY
	goto B
D:
	Q = a0
	goto E
F:
	if Q != 0 {
		l = n
		a5 = Q
		goto K
	}
	R = *(*int32)(unsafe.Add(a, _consts[51]))
	a1 = base.B2i32(uint32(c) <= uint32(R))
	if uint32(c) <= uint32(R) {
		Y = a1
		Z = R
		A = c
		goto d
	}
	ao = a1
	v = R
	goto G
H:
	m.StepsLeft = b - 1
	cT = Fn12493(m, c, 3, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		g = ao
		h = v
		i = c
		j = 2
		goto a
	}
	ap = cT
	goto I
J:
	if ap == -1 {
		goto aV
	}
aW:
	a3 = v
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = 28484344
	o = *(*int32)(unsafe.Add(a, _consts[51]))
	if a3 == o {
		goto aY
	}
	a4 = o
aZ:
	*(*int32)(unsafe.Add(a, _consts[51])) = a4
	cY = base.B2i32(uint32(o) < uint32(c))
	if uint32(o) < uint32(c) {
		a3 = o
		goto aX
	}
	Y = cY
	Z = o
	A = c
	goto d
aV:
	a2 = *(*int32)(unsafe.Add(a, _consts[39]))
	cW = base.B2i32(a2 == 8)
	if a2 == 8 {
		ay = cW
		az = v
		aa = c
		goto ac
	}
	goto aW
aY:
	a4 = c
	goto aZ
L:
	S = *(*int32)(unsafe.Add(a, _consts[39]))
	T = S - 33
	if 15 < uint32(T) {
		B = l
		C = S
		af = T
		goto e
	}
	a6 = base.B2i32(int32(1)<<(uint(T)%32)&33025 == 0)
	if int32(1)<<(uint(T)%32)&33025 == 0 {
		B = l
		C = S
		af = a6
		goto e
	}
	w = S
	aq = a6
	goto M
N:
	ar = 0
	c1 = m.G1
	if c1 == 2 {
		goto a0
	}
	a8 = ar
	a9 = ar
a1:
	c8 = m.G1
	if c8 == 2 {
		goto a2
	}
	ba = ar
a3:
	df = m.G1
	if df == 0 {
		goto a4
	}
	as = a8
	U = a9
a5:
	di = m.G1
	if di == 0 {
		goto a6
	}
	av = as
a7:
	dn = m.G1
	bf = 0
	if base.B2i32(dn == bf)|base.B2i32(ba == bf) != 0 {
		goto a8
	}
i:
	dp = m.G1
	if dp == 0 {
		goto a9
	}
j:
	dz = m.G1
	if dz == 1 {
		g = l
		h = w
		i = aq
		j = 3
		goto a
	}
	goto O
a0:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = c6
	a9 = c7
	goto a1
ba:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bg
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = av
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = U
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 8
	goto j
a2:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ba = de
	goto a3
a4:
	dg = m.G0
	bb = dg - 16
	m.G0 = bb
	dh = *(*int32)(unsafe.Add(a, _consts[52]))
	as = base.B2i32(dh == 0)
	U = bb
	goto a5
a6:
	if as != 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, _consts[48]))
	if bc == 0 {
		goto bb
	}
	x = bc
bc:
	if x == 0 {
		V = x
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, _consts[53]))
	if dk != 0 {
		V = x
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(x+328)))
	be = dl
bd:
	av = be
	goto a7
c:
	m.StepsLeft = b - 1
	dm = Fn5645(m, V)
	a = m.M
	b = m.StepsLeft
	be = dm
	goto bd
bb:
	m.StepsLeft = b - 1
	at = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = at
	au = 0
	if at == au {
		V = au
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if bd == 0 {
		V = au
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	x = dj
	goto bc
a8:
	y = 1
	bg = 0
	m.StepsLeft = b - 1
	Fn5816(m, av, y, y, y, bg, y)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == y {
		goto ba
	}
	goto i
a9:
	m.G0 = U + 16
	goto j
Q:
	W = bi
	goto R
S:
	bj = 4
	m.StepsLeft = b - 1
	dC = Fn10232(m, 3155, W, -1, 0, bj)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		g = l
		h = w
		i = W
		j = bj
		goto a
	}
	d = dC
	goto T
U:
	if 0 <= d {
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, _consts[39]))
	if dF == 27 {
		bi = d
		goto P
	}
	goto f
V:
	if d < 0 {
		B = l
		C = w
		af = d
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[51]))
	bk = base.B2i32(uint32(d) <= uint32(X))
	if uint32(d) <= uint32(X) {
		Y = bk
		Z = X
		A = d
		goto d
	}
	aw = bk
	z = X
	goto W
X:
	m.StepsLeft = b - 1
	dI = Fn12493(m, d, 3, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		g = aw
		h = z
		i = d
		j = 5
		goto a
	}
	ax = dI
	goto Y
Z:
	if ax == -1 {
		goto be
	}
bf:
	bm = z
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = 28484344
	p = *(*int32)(unsafe.Add(a, _consts[51]))
	if bm == p {
		goto bh
	}
	bn = p
bi:
	*(*int32)(unsafe.Add(a, _consts[51])) = bn
	dN = base.B2i32(uint32(p) < uint32(d))
	if uint32(p) < uint32(d) {
		bm = p
		goto bg
	}
	bo = dN
	bp = p
	goto aa
be:
	bl = *(*int32)(unsafe.Add(a, _consts[39]))
	dL = base.B2i32(bl == 8)
	if bl == 8 {
		bv = dL
		aB = z
		ac = d
		goto ai
	}
	goto bf
bh:
	bn = d
	goto bi
ab:
	m.G0 = e + 32
	m.StepsLeft = b
	return A
ad:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	goto ae
af:
	dR = m.G1
	if dR == 2 {
		goto bj
	}
	aA = 25345960
	ab = e
bk:
	dY = m.G1
	if dY == 2 {
		goto bl
	}
	br = 0
bm:
	d5 = m.G1
	if d5 == 0 {
		goto bn
	}
bo:
	d7 = m.G1
	bt = 0
	if base.B2i32(d7 == bt)|base.B2i32(br == bt) != 0 {
		goto bp
	}
bq:
	d9 = m.G1
	if d9 == 0 {
		goto br
	}
bs:
	ej = m.G1
	if ej == 1 {
		g = ay
		h = az
		i = aa
		j = 6
		goto a
	}
	goto ag
bj:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bq)))
	dX = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aA = dW
	ab = dX
	goto bk
bt:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aA
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ab
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	goto bs
bl:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	br = d4
	goto bm
bn:
	d6 = m.G0
	bs = d6 - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = ab
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5127(m, aA, ab)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto bt
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ac
	ad = e + 16
	goto ak
al:
	en = m.G1
	if en == 2 {
		goto bu
	}
	aC = 25345960
	ae = ad
bv:
	eu = m.G1
	if eu == 2 {
		goto bw
	}
	bx = 0
bx:
	eB = m.G1
	if eB == 0 {
		goto by
	}
bz:
	eD = m.G1
	bz = 0
	if base.B2i32(eD == bz)|base.B2i32(bx == bz) != 0 {
		goto bA
	}
bB:
	eF = m.G1
	if eF == 0 {
		goto bC
	}
bD:
	eP = m.G1
	if eP == 1 {
		g = ad
		h = aB
		i = ac
		j = 7
		goto a
	}
	goto am
bu:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bw)))
	et = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	aC = es
	ae = et
	goto bv
bE:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aC
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = ae
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	goto bD
bw:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bx = eA
	goto bx
by:
	eC = m.G0
	by = eC - 16
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = ae
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5127(m, aC, ae)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bE
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	goto ap
aq:
	eT = m.G1
	if eT == 2 {
		goto bF
	}
	ag = 25236633
	aE = C
	aF = B
bG:
	e1 = m.G1
	if e1 == 2 {
		goto bH
	}
	aG = 0
bI:
	e8 = m.G1
	bB = 0
	if base.B2i32(e8 == bB)|base.B2i32(aG == bB) != 0 {
		goto bJ
	}
	aH = ag
bK:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(aG == 1) != 0 {
		goto bL
	}
bM:
	fd = m.G1
	if fd == 0 {
		goto bN
	}
bO:
	fn = m.G1
	if fn == 1 {
		g = B
		h = C
		i = af
		j = 8
		goto a
	}
	goto ar
bF:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(aD)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ag = eY
	aE = eZ
	aF = e0
	goto bG
k:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bE
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bD
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	goto bO
bH:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aG = e7
	goto bI
bJ:
	m.StepsLeft = b - 1
	e9 = Fn5235(m, ag, aE, aF)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		bD = ag
		bE = 0
		goto k
	}
	aH = e9
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5273(m, aH)
	a = m.M
	b = m.StepsLeft
	bC = 1
	fc = m.G1
	if fc == bC {
		bD = aH
		bE = bC
		goto k
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6689(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a5, a6, a7, a8, a9, s, ba, bb, bc, bd, be, bf, c, aE, A int32
	var B, C, f, bg, bh, bi, bj, bk, bl, bm, g, bn, t, bo, bp, aF int32
	var aG, D, ad, p, bq, E, aH, ae, af, ag, br, aI, bs, bt, aJ, F int32
	var bu, aK, bv, u, bw, ah, bx, Y, ai, e, by, aj, bz, bA, bB, bC int32
	var bD, G, bE, bF, bG, bH, bI, ak, al, Z, aL, aM, bJ, bK, bL, bM int32
	var bN, bO, bP, aN, bQ, bR, am, aO, bS, bT, bU, an, ao, bV, aP, bW int32
	var bX, aQ, bY, bZ, b0, b1, b2, b3, b4, H, b5, b6, b7, aR, aS, b8 int32
	var d, b9, v, I, J, ca, q, aT, cb, aU, K, ap, L, N, cc, aa int32
	var aq, ar, cd, ce, cf, as, cg, ch, w, ci, aV, cj, aW, x, O, P int32
	var Q, R, S, ck, cl, cm, aX, at, au, av, aw, ax, cn, co, ab, cp int32
	var cq, cr, aY, ay, az, aA, aB, aC, cs, ct, ac, cu, cv, cw, T, U int32
	var V, y, W, X, cx, cy, cz, aZ, a0, a1, a2, a3, a4, cA, cB, aD int32
	var cC, cD, cE, h, i, j, k, l, n, o, cF, cG, cH, cI, cJ, cK int32
	var z, cL, cM, cN int32
	var cO, cP int64
	r = 0
	a5 = m.G1
	if a5 == 2 {
		goto e
	}
	c = l0
	aE = r
	A = r
	B = r
	C = r
	f = r
f:
	bg = m.G1
	if bg == 2 {
		goto g
	}
	g = r
h:
	bn = m.G1
	if bn != 0 {
		goto i
	}
	t = base.B2i32(c == 0)
j:
	bo = m.G1
	if bo == 0 {
		goto k
	}
	D = t
	ad = A
	p = B
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	af = ad
	ag = C
n:
	br = m.G1
	aI = 0
	if base.B2i32(br == aI)|base.B2i32(g == aI) != 0 {
		goto o
	}
p:
	bt = m.G1
	if bt == 0 {
		goto q
	}
	aJ = af
	F = ag
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	Y = c
	ai = D
	e = aJ
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	d = p
v:
	b9 = m.G1
	if b9 == 0 {
		goto w
	}
	K = Y
	ap = ai
	L = F
	N = f
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	ar = ap
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	as = ar
D:
	cg = m.G1
	if cg == 0 {
		goto E
	}
	x = K
	O = as
	P = e
	Q = d
	R = L
	S = N
b:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	cm = m.G1
	if cm == 0 {
		goto H
	}
	aX = x
	at = O
	au = P
	av = Q
	aw = R
	ax = S
I:
	cn = m.G1
	if cn == 0 {
		goto J
	}
	ab = aX
K:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	cr = m.G1
	if cr == 0 {
		goto N
	}
	aY = ab
	ay = at
	az = au
	aA = av
	aB = aw
	aC = ax
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	ac = aY
Q:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	cw = m.G1
	if cw == 0 {
		goto T
	}
	T = ac
	U = ay
	V = az
	y = aA
	W = aB
	X = aC
c:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
V:
	cz = m.G1
	if cz == 0 {
		goto W
	}
	aZ = T
	a0 = U
	a1 = V
	a2 = y
	a3 = W
	a4 = X
X:
	cA = m.G1
	if cA == 0 {
		goto Y
	}
	aD = aZ
Z:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
ab:
	cE = m.G1
	if cE == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+20))
	be = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = ba
	aE = bf
	A = bb
	B = be
	C = bc
	f = bd
	goto f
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
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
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
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	g = bm
	goto h
i:
	t = aE
	goto j
k:
	if t != 0 {
		x = c
		O = t
		P = A
		Q = B
		R = C
		S = f
		goto b
	}
	if c&3 != 0 {
		x = c
		O = t
		P = A
		Q = B
		R = C
		S = f
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp&31 != 12 {
		x = c
		O = t
		P = A
		Q = B
		R = C
		S = f
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = aF & -2
	D = aG
	ad = aG
	p = aF
	goto l
m:
	E = ad
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = base.B2i32(E == 27762592)
	if E == 27762592 {
		aJ = E
		F = aH
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if ae != 0 {
		E = ae
		goto ad
	}
	af = ae
	ag = aH
	goto n
o:
	m.StepsLeft = b - 1
	Fn5139(m, D, 27762592)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		h = c
		i = D
		j = af
		k = p
		l = ag
		n = f
		o = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aK = c + 20
	if p&1 == 0 {
		goto ae
	}
	u = aK
af:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(u+9))))
	if bw&2 != 0 {
		aX = c
		at = D
		au = u
		av = p
		aw = F
		ax = f
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if ah != 0 {
		aY = c
		ay = ah
		az = u
		aA = p
		aB = F
		aC = f
		goto O
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Y = bx
	ai = ah
	e = u
	goto t
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(aK)))
	u = bv
	goto af
u:
	aj = 0
	bz = m.G1
	if bz == 2 {
		goto ag
	}
	ak = Y
	al = 20
	Z = 27762592
	aL = aj
	aM = aj
ah:
	bJ = m.G1
	if bJ == 2 {
		goto ai
	}
	aN = aj
aj:
	bQ = m.G1
	if bQ == 0 {
		goto ak
	}
	an = aL
	ao = aM
al:
	bV = m.G1
	aP = 0
	if base.B2i32(bV == aP)|base.B2i32(aN == aP) != 0 {
		goto am
	}
	aQ = Z
an:
	bY = m.G1
	if bY == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aS = 1
	b8 = m.G1
	if b8 == aS {
		h = Y
		i = ai
		j = e
		k = p
		l = F
		n = f
		o = aS
		goto a
	}
	d = aR
	goto v
ag:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ak = bE
	al = bF
	Z = bG
	aL = bI
	aM = bH
	goto ah
ap:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ak
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = an
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	aR = 0
	goto d
ai:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aN = bP
	goto aj
ak:
	bR = m.G0
	am = bR - 16
	m.G0 = am
	m.StepsLeft = b - 1
	aO = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aO
	bS = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+328)))
	an = bU
	ao = am
	goto al
am:
	m.StepsLeft = b - 1
	bW = Fn5676(m, an, ak, al, Z)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ap
	}
	aQ = bW
	goto an
ao:
	m.G0 = ao + 16
	aR = aQ
	goto d
w:
	v = d + 20
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	J = I & 1
	if J == 0 {
		goto aq
	}
	q = v
ar:
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(q+16))) = aT
	*(*int64)(unsafe.Add(a, uint32(q+8))) = 8589934592
	if d == aT {
		T = v
		U = q
		V = e
		y = d
		W = I
		X = J
		goto c
	}
	if d&3 != 0 {
		T = v
		U = q
		V = e
		y = d
		W = I
		X = J
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb&31 != 12 {
		T = v
		U = q
		V = e
		y = d
		W = I
		X = J
		goto c
	}
	aU = I & -2
	K = v
	ap = aU
	L = aU
	N = J
	goto x
aq:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	q = ca
	goto ar
y:
	aa = ap
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 27762592 {
		as = aa
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aq != 0 {
		aa = aq
		goto as
	}
	ar = aq
	goto z
A:
	m.StepsLeft = b - 1
	Fn5139(m, L, 27762592)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		h = K
		i = ar
		j = e
		k = d
		l = L
		n = N
		o = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if N == 0 {
		goto at
	}
	w = K
au:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(w+9))))
	if ci&2 != 0 {
		aZ = w
		a0 = as
		a1 = e
		a2 = d
		a3 = L
		a4 = N
		goto X
	}
	cO = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(w))) = cO
	aV = e + 16
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = cj
	aW = e + 8
	cP = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b
	return d
at:
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	w = ch
	goto au
F:
	m.StepsLeft = b - 1
	Fn5140(m, x, 25219230)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		h = x
		i = O
		j = P
		k = Q
		l = R
		n = S
		o = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	co = *(*int32)(unsafe.Add(a, _consts[54]))
	ab = co
	goto K
L:
	m.StepsLeft = b - 1
	Fn5099(m, ab, 25376345, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		h = ab
		i = at
		j = au
		k = av
		l = aw
		n = ax
		o = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ct = *(*int32)(unsafe.Add(a, _consts[55]))
	ac = ct
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5099(m, ac, 25376043, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		h = ac
		i = ay
		j = az
		k = aA
		l = aB
		n = aC
		o = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn5140(m, y, 25219230)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = T
		i = U
		j = V
		k = y
		l = W
		n = X
		o = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cB = *(*int32)(unsafe.Add(a, _consts[54]))
	aD = cB
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5099(m, aD, 25376345, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = aD
		i = a0
		j = a1
		k = a2
		l = a3
		n = a4
		o = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, be, bf, bg, bh, bi, s, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var A, d, t, ab, e, ax, f, g, h, bs, bt, bu, bv, bw, bx, by int32
	var c, bz, bA, ay, u, bB, az, bC, bD, bE, bF, bG, bH, bI, B, bJ int32
	var bK, bL, bM, bN, bO, bP, aA, bQ, aB, bR, ac, bS, aC, aD, bT, bU int32
	var bV, bW, bX, bY, bZ, aE, b0, b1, b2, b3, b4, ad, b5, K, b6, L int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, N, cg, ch, ci, cj, ck, cl int32
	var cm, cn, aF, aG, co, cp, aH, cq, cr, cs, ct, cu, cv, aI, cw, cx int32
	var cy, cz, cA, aJ, aK, cB, aL, ae, cC, F, x, cD, cE, cF, cG, aM int32
	var H, cH, cI, aN, O, af, cJ, aO, cK, cL, cM, cN, cO, aP, cP, cQ int32
	var P, aQ, cR, cS, cT, cU, cV, cW, cX, aR, cY, cZ, ag, c0, aS, c1 int32
	var c2, aT, c3, c4, c5, c6, c7, c8, c9, aU, da, db, dc, aV, dd, y int32
	var de, df, dg, C, D, E, aW, v, aX, dh, aY, di, aZ, a0, i, Q int32
	var dj, dk, a1, a2, dl, ah, ai, dm, a3, dn, do, dp, dq, dr, aj, ds int32
	var dt, du, I, ak, a4, dv, dw, dx, dy, dz, dA, dB, al, dC, dD, R int32
	var a5, dE, a6, a7, dF, dG, dH, dI, am, dJ, a8, dK, dL, a9, ba, dM int32
	var dN, dO, dP, dQ, dR, an, dS, dT, dU, dV, dW, ao, dX, dY, dZ, bb int32
	var G, d0, S, d1, d2, d3, T, d4, d5, d6, ap, d7, bc, aq, ar, as int32
	var at, au, av, d8, d9, U, ea, eb, ec, V, W, J, X, Y, Z, aa int32
	var ed, ee, aw, ef, eg, eh, bd, ei, j, k, l, n, o, p, q, r int32
	var ej, ek, el, em, en, eo, w, ep, eq, er int32
	z = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	A = l0
	d = l1
	t = l2
	ab = z
	e = z
	ax = z
	f = z
	g = z
	h = z
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	c = z
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	u = ax
n:
	bB = m.G1
	az = 0
	if base.B2i32(bB == az)|base.B2i32(c == az) != 0 {
		goto o
	}
	K = ab
p:
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	L = K
r:
	b7 = m.G1
	if b7|L != 0 {
		goto s
	}
	ae = t >> 1
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	F = ae
	x = L
v:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(c == 2) != 0 {
		goto w
	}
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	O = A
	af = F
z:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(c == 3) != 0 {
		goto A
	}
	y = x
B:
	de = m.G1
	if de == 0 {
		goto C
	}
	C = f
	D = g
	E = h
D:
	aW = O
	v = af
	aX = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = m.G1
	if dh == 0 {
		goto F
	}
	i = aW
	Q = aX
G:
	dj = m.G1
	if dj == 0 {
		goto H
	}
	ai = Q
I:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
K:
	dW = m.G1
	if dW == 0 {
		goto L
	}
	ao = ai
M:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(c == 5) != 0 {
		goto N
	}
	bb = ao
O:
	G = bb
P:
	d0 = m.G1
	if d0 != 0 {
		goto Q
	}
	S = u + 12
R:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(c == 6) != 0 {
		goto S
	}
	T = S
T:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(c == 7) != 0 {
		goto U
	}
	ap = T
V:
	d7 = m.G1
	if d7 == 0 {
		goto W
	}
	bc = ap
	aq = v
	ar = y
	as = G
	at = C
	au = D
	av = E
X:
	d8 = m.G1
	if d8 == 0 {
		goto Y
	}
	U = bc
Z:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(c == 8) != 0 {
		goto aa
	}
ab:
	ec = m.G1
	if ec == 0 {
		goto ac
	}
	V = U
	W = aq
	J = ar
	X = as
	Y = at
	Z = au
	aa = av
b:
	ed = m.G1
	if ed == 0 {
		goto ad
	}
	aw = V
ae:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(c == 9) != 0 {
		goto af
	}
ag:
	eh = m.G1
	if eh == 0 {
		goto ah
	}
	bd = J
ai:
	ei = m.G1
	if ei == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 36
	bi = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+32))
	br = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A = bj
	d = br
	t = bk
	ab = bl
	e = bn
	ax = bm
	f = bo
	g = bp
	h = bq
	goto j
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = r
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = q
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 36
	m.StepsLeft = b
	return 0
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	c = by
	goto l
m:
	bA = m.G0
	ay = bA - 16
	m.G0 = ay
	u = ay
	goto n
o:
	bC = m.G1
	if bC == 2 {
		goto ak
	}
	B = t
al:
	bJ = m.G1
	if bJ == 2 {
		goto am
	}
	aA = 0
an:
	bQ = m.G1
	if bQ == 0 {
		goto ao
	}
	ac = B
ap:
	bS = m.G1
	aC = 0
	if base.B2i32(bS == aC)|base.B2i32(aA == aC) != 0 {
		goto aq
	}
ar:
	bU = m.G1
	if bU == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b5 = m.G1
	if b5 == 1 {
		j = A
		k = t
		l = ab
		n = e
		o = f
		p = g
		q = h
		r = 0
		goto a
	}
	K = ad
	goto p
ak:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	B = bI
	goto al
at:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aD
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + aE
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ac
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + aE
	ad = 0
	goto c
am:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aA = bP
	goto an
ao:
	if B&1 != 0 {
		goto au
	}
	if B == 0 {
		goto d
	}
	if B&2 != 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB&31 != 10 {
		goto d
	}
	ad = base.B2i32(aB&8192 == 0)
	goto c
au:
	ad = int32(uint32(B) >> 31)
	goto c
d:
	bR = *(*int32)(unsafe.Add(a, _consts[30]))
	ac = bR
	goto ap
aq:
	aD = 0
	m.StepsLeft = b - 1
	Fn5099(m, ac, 25219037, aD)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto at
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if K != 0 {
		bc = A
		aq = t
		ar = K
		as = e
		at = f
		au = g
		av = h
		goto X
	}
	L = base.B2i32(t&1 == 0)
	goto r
s:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(c == 1) != 0 {
		goto av
	}
	aL = t
aw:
	ae = aL
	goto t
av:
	b9 = m.G1
	if b9 == 2 {
		goto ax
	}
	N = t
ay:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto az
	}
	aF = 0
aA:
	if base.B2i32(cg == 0)|base.B2i32(aF == 0) != 0 {
		goto aB
	}
	aH = N
aC:
	cq = m.G1
	if cq == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = 1
	cB = m.G1
	if cB == aK {
		j = A
		k = t
		l = L
		n = e
		o = f
		p = g
		q = h
		r = aK
		goto a
	}
	aL = aJ
	goto aw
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
aE:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aG
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aI
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = N
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + aI
	aJ = 0
	goto e
az:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aF = cn
	goto aA
aB:
	aG = 0
	m.StepsLeft = b - 1
	co = Fn7510(m, N, aG)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aE
	}
	aH = co
	goto aC
aD:
	aJ = aH
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ae
	F = u + 8
	x = u + 4
	goto v
w:
	m.StepsLeft = b - 1
	Fn6676(m, A, F, x)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		j = A
		k = F
		l = x
		n = e
		o = f
		p = g
		q = h
		r = 2
		goto a
	}
	goto x
y:
	cG = base.B2i32(d == 0)
	if d == 0 {
		V = cG
		W = F
		J = x
		X = e
		Y = f
		Z = g
		aa = h
		goto b
	}
	aM = d & 3
	if aM != 0 {
		V = aM
		W = F
		J = x
		X = e
		Y = f
		Z = g
		aa = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = base.B2i32(H&31 != 7)
	if H&31 != 7 {
		V = cH
		W = H
		J = x
		X = e
		Y = f
		Z = g
		aa = h
		goto b
	}
	if H&8192 != 0 {
		goto aF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aN = cI
aG:
	O = aN
	af = 0
	goto z
aF:
	aN = int32(uint32(H)>>15) & 127
	goto aG
A:
	aO = 0
	cK = m.G1
	if cK == 2 {
		goto aH
	}
	P = O
	aQ = aO
aI:
	cR = m.G1
	if cR == 2 {
		goto aJ
	}
	aR = aO
aK:
	cY = m.G1
	if cY == 0 {
		goto aL
	}
	ag = aQ
aM:
	c0 = m.G1
	aS = 0
	if base.B2i32(c0 == aS)|base.B2i32(aR == aS) != 0 {
		goto aN
	}
	aT = P
aO:
	c3 = m.G1
	if c3 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dd = m.G1
	if dd == 1 {
		j = O
		k = af
		l = x
		n = e
		o = f
		p = g
		q = h
		r = 3
		goto a
	}
	y = aV
	goto B
aH:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	P = cP
	aQ = cQ
	goto aI
aQ:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = P
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ag
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	aV = 0
	goto f
aJ:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aR = cX
	goto aK
aL:
	cZ = *(*int32)(unsafe.Add(a, _consts[15]))
	ag = cZ
	goto aM
aN:
	m.StepsLeft = b - 1
	c1 = Fn4026(m, ag, P)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aQ
	}
	aT = c1
	goto aO
aP:
	aV = aT
	goto f
C:
	df = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	C = dg
	D = df
	E = d + 12
	goto D
F:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if aY&8192 != 0 {
		goto aR
	}
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	aZ = di
aS:
	if aZ <= v {
		bd = y
		goto ai
	}
	m.StepsLeft = b - 1
	a0 = Fn4056(m, d, v)
	a = m.M
	b = m.StepsLeft
	i = a0
	Q = base.B2i32(a0&255 == 14)
	goto G
aR:
	aZ = int32(uint32(aY)>>15) & 127
	goto aS
H:
	if Q != 0 {
		ao = Q
		goto M
	}
	dk = base.B2i32(i == 0)
	if i == 0 {
		ah = dk
		goto g
	}
	a1 = i & 3
	if a1 != 0 {
		ah = a1
		goto g
	}
	a2 = 0
	dl = *(*int32)(unsafe.Add(a, uint32(i)))
	if dl&31 == 20 {
		G = a2
		goto P
	}
	ah = a2
g:
	ai = ah
	goto I
J:
	a3 = 0
	dn = m.G1
	if dn == 2 {
		goto aT
	}
	I = i
	ak = 20
	a4 = a3
aU:
	dv = m.G1
	if dv == 2 {
		goto aV
	}
	al = a3
aW:
	dC = m.G1
	dD = m.G1
	if dD != 0 {
		goto aX
	}
	R = base.B2i32(I != 10)
aY:
	if R != 0 {
		goto aZ
	}
	a5 = 1
a0:
	if a5 != 0 {
		goto a1
	}
a2:
	dH = m.G1
	if dH == 0 {
		goto a3
	}
	am = R
a4:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(al == 1) != 0 {
		goto a5
	}
a6:
	dL = m.G1
	if dL == 0 {
		goto a7
	}
a8:
	dV = m.G1
	if dV == 1 {
		j = i
		k = v
		l = y
		n = ai
		o = C
		p = D
		q = E
		r = 4
		goto a
	}
	goto K
aT:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 12
	dr = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(aj)))
	dt = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	du = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	I = ds
	ak = dt
	a4 = du
	goto aU
h:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ba
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a9
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	goto a8
aV:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	al = dB
	goto aW
aX:
	R = a4
	goto aY
aZ:
	a5 = dC
	goto a0
a1:
	dE = m.G1
	a6 = 0
	if base.B2i32(dE == a6)|base.B2i32(al == a6) != 0 {
		goto a9
	}
ba:
	dG = m.G1
	if dG == 0 {
		goto bb
	}
	goto a2
a9:
	a7 = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, a7)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		a9 = R
		ba = a7
		goto h
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	dI = Fn5143(m, I)
	a = m.M
	b = m.StepsLeft
	am = dI
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5142(m, I, am, ak)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dK = m.G1
	if dK == a8 {
		a9 = am
		ba = a8
		goto h
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	dY = Fn10017(m, i)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		j = i
		k = v
		l = y
		n = ao
		o = C
		p = D
		q = E
		r = 5
		goto a
	}
	bb = dY
	goto O
Q:
	S = i
	goto R
S:
	m.StepsLeft = b - 1
	d2 = Fn6757(m, D, C, G, S)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		j = S
		k = v
		l = y
		n = G
		o = C
		p = D
		q = E
		r = 6
		goto a
	}
	T = d2
	goto T
U:
	m.StepsLeft = b - 1
	d5 = Fn4046(m, y, T)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		j = T
		k = v
		l = y
		n = G
		o = C
		p = D
		q = E
		r = 7
		goto a
	}
	ap = d5
	goto V
W:
	aW = ap
	v = v + 1
	aX = G
	goto E
Y:
	d9 = *(*int32)(unsafe.Add(a, _consts[2]))
	U = d9
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5099(m, U, 25376863, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		j = U
		k = aq
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ee = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = ee
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5099(m, aw, 25375293, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		j = aw
		k = W
		l = J
		n = X
		o = Y
		p = Z
		q = aa
		r = 9
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.G0 = u + 16
	m.StepsLeft = b
	return bd
}
func Fn6754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, be, bf, bg, bh, bi, q, bj, bk, bl, bm, bn, bo, bp, bq, e int32
	var f, H, I, x, y, au, z, br, bs, bt, bu, bv, bw, bx, g, by int32
	var v, bz, bA, av, aw, V, J, A, bB, K, W, X, bC, ax, bD, bE int32
	var ay, bF, az, bG, aA, aB, Y, c, L, bH, bI, aC, N, h, d, bJ int32
	var aD, bK, bL, bM, bN, bO, bP, bQ, bR, s, bS, bT, bU, bV, bW, bX int32
	var bY, aE, bZ, aF, b0, Z, b1, aG, aH, b2, b3, b4, b5, b6, b7, b8 int32
	var aI, b9, ca, cb, cc, cd, aa, aJ, ce, O, cf, aK, aL, ab, cg, ch int32
	var ci, cj, ck, cl, cm, cn, P, co, cp, cq, cr, cs, ct, cu, cv, aM int32
	var aN, cw, cx, aO, cy, cz, cA, cB, cC, cD, aP, cE, cF, cG, cH, cI int32
	var aQ, cJ, aR, t, cK, Q, cL, ac, i, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, u, cU, cV, cW, cX, cY, cZ, c0, aS, c1, aT, c2, ad, c3, aU int32
	var aV, c4, c5, c6, c7, c8, c9, da, aW, db, dc, dd, de, df, ae, dg int32
	var R, dh, aX, aY, af, di, dj, dk, dl, dm, dn, do, dp, S, dq, dr int32
	var ds, dt, du, dv, dw, dx, aZ, a0, dy, dz, a1, dA, dB, dC, dD, dE int32
	var dF, a2, dG, dH, dI, dJ, dK, a3, dL, ag, dM, B, ah, dN, ai, a4 int32
	var aj, ak, a5, a6, dO, w, C, D, E, F, dP, dQ, dR, a7, al, am int32
	var an, ao, dS, dT, T, dU, dV, dW, a8, ap, aq, ar, as, dX, dY, U int32
	var dZ, d0, d1, a9, ba, bb, bc, bd, d2, d3, at, d4, d5, d6, j, k int32
	var l, n, o, p, d7, d8, d9, ea, eb, ec, r, ed, ee, ef int32
	G = 0
	be = m.G1
	if be == 2 {
		goto k
	}
	e = l0
	f = l1
	H = l2
	I = l3
	x = l4
	y = G
	au = G
	z = G
l:
	br = m.G1
	if br == 2 {
		goto m
	}
	g = G
n:
	by = m.G1
	if by != 0 {
		goto o
	}
	v = base.B2i32(e == 0)
p:
	bz = m.G1
	if bz == 0 {
		goto q
	}
	V = y
	J = v
	A = z
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	X = V
t:
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(g == ax) != 0 {
		goto u
	}
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	ay = X
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	Y = e
	c = ay
	L = J
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	N = Y
	h = L
	d = A
B:
	bJ = m.G1
	if h != 0 {
		goto C
	}
	aD = 1
D:
	if aD == 0 {
		t = N
		goto g
	}
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	O = N
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	ab = O
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	aR = ab
J:
	t = aR
g:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	Q = f
L:
	cL = m.G1
	if cL == 0 {
		goto M
	}
	i = Q
N:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	R = t
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	af = R
R:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	ag = af
T:
	dM = m.G1
	if dM == 0 {
		goto U
	}
	B = ag
	ah = i
h:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	a4 = ah
W:
	aj = B
	ak = a4
	a5 = h
	a6 = d
X:
	dO = m.G1
	if dO == 0 {
		goto Y
	}
	w = aj
	C = ak
	D = c
	E = a5
	F = a6
b:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
aa:
	dR = m.G1
	if dR == 0 {
		goto ab
	}
	a7 = w
	al = C
	am = D
	an = E
	ao = F
ac:
	dS = m.G1
	if dS == 0 {
		goto ad
	}
	T = a7
ae:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
ag:
	dW = m.G1
	if dW == 0 {
		goto ah
	}
	a8 = T
	ap = al
	aq = am
	ar = an
	as = ao
ai:
	dX = m.G1
	if dX == 0 {
		goto aj
	}
	U = a8
ak:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	d1 = m.G1
	if d1 == 0 {
		goto an
	}
	a9 = U
	ba = ap
	bb = aq
	bc = ar
	bd = as
ao:
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	at = a9
aq:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 8) != 0 {
		goto ar
	}
as:
	d6 = m.G1
	if d6 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 32
	bi = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bj
	f = bq
	H = bk
	I = bl
	x = bm
	y = bn
	au = bo
	z = bp
	goto l
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = p
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 32
	m.StepsLeft = b
	return 0
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto n
o:
	v = au
	goto p
q:
	if v != 0 {
		w = e
		C = f
		D = y
		E = v
		F = z
		goto b
	}
	if e&3 != 0 {
		w = e
		C = f
		D = y
		E = v
		F = z
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA&31 != 12 {
		w = e
		C = f
		D = y
		E = v
		F = z
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aw = av & -2
	V = aw
	J = aw
	A = av
	goto r
s:
	K = V
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27762592 {
		ay = K
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if W != 0 {
		K = W
		goto au
	}
	X = W
	goto t
u:
	m.StepsLeft = b - 1
	Fn5139(m, J, 27762592)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = e
		k = f
		l = X
		n = J
		o = A
		p = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	az = e + 20
	if A&1 == 0 {
		goto av
	}
	aA = az
aw:
	aB = 0
	Y = aB
	c = aA
	L = base.B2i32(aB < f)
	goto z
av:
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bG
	goto aw
A:
	if L != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(H)))
		N = 0
		h = base.B2i32(aC == 2)
		d = aC
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aj = Y
	ak = bI
	a5 = L
	a6 = A
	goto X
C:
	aD = bJ
	goto D
E:
	bL = m.G1
	if bL == 2 {
		goto ax
	}
	s = d
ay:
	bS = m.G1
	if bS == 2 {
		goto az
	}
	aE = 0
aA:
	bZ = m.G1
	if bZ == 0 {
		goto aB
	}
	Z = s
aC:
	b1 = m.G1
	aG = 0
	if base.B2i32(b1 == aG)|base.B2i32(aE == aG) != 0 {
		goto aD
	}
aE:
	b3 = m.G1
	if b3 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = 1
	ce = m.G1
	if ce == aJ {
		j = N
		k = f
		l = c
		n = h
		o = d
		p = aJ
		goto a
	}
	O = aa
	goto F
ax:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	s = bR
	goto ay
aG:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aH
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + aI
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = Z
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aI
	aa = 0
	goto c
az:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aE = bY
	goto aA
aB:
	if s&1 != 0 {
		goto aH
	}
	if s == 0 {
		goto d
	}
	if s&2 != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if aF&31 != 10 {
		goto d
	}
	aa = base.B2i32(aF&8192 == 0)
	goto c
aH:
	aa = int32(uint32(s) >> 31)
	goto c
d:
	b0 = *(*int32)(unsafe.Add(a, _consts[30]))
	Z = b0
	goto aC
aD:
	aH = 0
	m.StepsLeft = b - 1
	Fn5099(m, Z, 25219037, aH)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aG
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if O != 0 {
		a7 = O
		al = f
		am = c
		an = h
		ao = d
		goto ac
	}
	aK = 0
	aL = base.B2i32(d&1 == aK)
	if aL != aK {
		ab = aL
		goto H
	}
	t = d >> 1
	goto g
I:
	ch = m.G1
	if ch == 2 {
		goto aI
	}
	P = d
aJ:
	co = m.G1
	cp = m.G1
	if cp == 2 {
		goto aK
	}
	aM = 0
aL:
	if base.B2i32(co == 0)|base.B2i32(aM == 0) != 0 {
		goto aM
	}
	aO = P
aN:
	cy = m.G1
	if cy == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cJ = m.G1
	if cJ == 1 {
		j = ab
		k = f
		l = c
		n = h
		o = d
		p = 2
		goto a
	}
	aR = aQ
	goto J
aI:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	P = cn
	goto aJ
aP:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aN
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aP
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = P
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + aP
	aQ = 0
	goto i
aK:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aM = cv
	goto aL
aM:
	aN = 0
	m.StepsLeft = b - 1
	cw = Fn7510(m, P, aN)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto aP
	}
	aO = cw
	goto aN
aO:
	aQ = aO
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	Q = base.B2i32(f == 1)
	goto L
M:
	if Q != 0 {
		B = t
		ah = Q
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ac == 2 {
		B = t
		ah = ac
		goto h
	}
	i = ac
	goto N
O:
	cN = m.G1
	if cN == 2 {
		goto aQ
	}
	u = i
aR:
	cU = m.G1
	if cU == 2 {
		goto aS
	}
	aS = 0
aT:
	c1 = m.G1
	if c1 == 0 {
		goto aU
	}
	ad = u
aV:
	c3 = m.G1
	aU = 0
	if base.B2i32(c3 == aU)|base.B2i32(aS == aU) != 0 {
		goto aW
	}
aX:
	c5 = m.G1
	if c5 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dg = m.G1
	if dg == 1 {
		j = t
		k = i
		l = c
		n = h
		o = d
		p = 3
		goto a
	}
	R = ae
	goto P
aQ:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	u = cT
	goto aR
aZ:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aV
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aW
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + aW
	ae = 0
	goto e
aS:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aS = c0
	goto aT
aU:
	if u&1 != 0 {
		goto a0
	}
	if u == 0 {
		goto f
	}
	if u&2 != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if aT&31 != 10 {
		goto f
	}
	ae = base.B2i32(aT&8192 == 0)
	goto e
a0:
	ae = int32(uint32(u) >> 31)
	goto e
f:
	c2 = *(*int32)(unsafe.Add(a, _consts[30]))
	ad = c2
	goto aV
aW:
	aV = 0
	m.StepsLeft = b - 1
	Fn5099(m, ad, 25219037, aV)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aZ
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if R != 0 {
		a8 = R
		ap = i
		aq = c
		ar = h
		as = d
		goto ai
	}
	aX = 0
	aY = base.B2i32(i&1 == aX)
	if aY != aX {
		af = aY
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = i >> 1
	m.StepsLeft = b
	return c
S:
	dj = m.G1
	if dj == 2 {
		goto a1
	}
	S = i
a2:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto a3
	}
	aZ = 0
a4:
	if base.B2i32(dq == 0)|base.B2i32(aZ == 0) != 0 {
		goto a5
	}
	a1 = S
a6:
	dA = m.G1
	if dA == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dL = m.G1
	if dL == 1 {
		j = af
		k = i
		l = c
		n = h
		o = d
		p = 4
		goto a
	}
	ag = a3
	goto T
a1:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	S = dp
	goto a2
a8:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = a0
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + a2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = S
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + a2
	a3 = 0
	goto j
a3:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aZ = dx
	goto a4
a5:
	a0 = 0
	m.StepsLeft = b - 1
	dy = Fn7510(m, S, a0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto a8
	}
	a1 = dy
	goto a6
a7:
	a3 = a1
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	m.StepsLeft = b
	return c
V:
	ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(ai) < uint32(B) {
		a9 = B
		ba = ai
		bb = c
		bc = h
		bd = d
		goto ao
	}
	a4 = ai
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(x))) = ak - aj
	m.StepsLeft = b
	return c
Z:
	m.StepsLeft = b - 1
	Fn5140(m, w, 25219230)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		j = w
		k = C
		l = D
		n = E
		o = F
		p = 5
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dT = *(*int32)(unsafe.Add(a, _consts[2]))
	T = dT
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5099(m, T, 25376863, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		j = T
		k = al
		l = am
		n = an
		o = ao
		p = 6
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dY = *(*int32)(unsafe.Add(a, _consts[2]))
	U = dY
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5099(m, U, 25376914, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = U
		k = ap
		l = aq
		n = ar
		o = as
		p = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	d3 = *(*int32)(unsafe.Add(a, _consts[2]))
	at = d3
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5099(m, at, 25376631, 0)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		j = at
		k = ba
		l = bb
		n = bc
		o = bd
		p = 8
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6840(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, br, bs, bt, bu, bv, g, bw, bx, by, bz, bA, bB, bC, bD, l int32
	var n, aL, aM, O, aN, ag, ah, bE, bF, bG, bH, bI, bJ, bK, j, bL int32
	var aO, aP, aQ, k, bM, aR, bN, bO, P, Q, bP, aS, C, bQ, bR, bS int32
	var bT, bU, D, bV, bW, bX, bY, bZ, c, o, E, aT, F, b0, b1, b2 int32
	var b3, b4, b5, b6, R, b7, b8, aU, ai, G, b9, ca, aV, aW, aX, p int32
	var q, cb, aj, aY, cc, aZ, cd, ce, cf, a0, cg, H, ch, ci, I, J int32
	var cj, a1, ck, cl, ak, al, am, cm, cn, an, co, cp, cq, ao, ap, aq int32
	var ar, cr, cs, ct, cu, cv, cw, K, cx, cy, cz, a2, cA, S, cB, as int32
	var cC, a3, a4, T, e, d, f, cD, at, a5, U, r, s, a6, t, au int32
	var cE, av, a7, aw, ax, V, a8, a9, ay, ba, bb, bc, bd, az, be, bf int32
	var cF, bg, bh, bi, aA, cG, W, cH, bj, cI, cJ, bk, aB, X, cK, cL int32
	var Y, cM, cN, cO, aC, aD, aE, cP, bl, aF, aG, aH, cQ, cR, Z, cS int32
	var cT, cU, L, aI, bm, aa, cV, cW, ab, ac, cX, cY, cZ, bn, c0, bo int32
	var c1, bp, bq, ad, u, ae, af, N, c2, c3, aJ, c4, c5, aK, c6, v int32
	var w, x, y, z, A, B, c7, c8, c9, da, db, dc, h, dd, de, df int32
	i = 0
	br = m.G1
	if br == 2 {
		goto h
	}
	l = l0
	n = l1
	aL = i
	aM = i
	O = i
	aN = i
	ag = i
	ah = i
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	j = i
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	aQ = aL
	k = aN
m:
	bM = m.G1
	if bM == 0 {
		goto n
	}
	P = aQ
	Q = aM
o:
	bP = m.G1
	aS = 0
	if base.B2i32(bP == aS)|base.B2i32(j == aS) != 0 {
		goto p
	}
	S = P
q:
	cB = m.G1
	if cB == 0 {
		goto r
	}
	T = S
	e = Q
	d = ag
	f = ah
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	W = l
u:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	bk = W
	aB = T
	X = O
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	Y = bk
A:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	aC = Y
	aD = aB
	aE = X
E:
	cP = m.G1
	if cP == 0 {
		goto F
	}
	bl = aC
	aF = aD
	aG = e
	aH = aE
G:
	cQ = m.G1
	if cQ == 0 {
		goto H
	}
	Z = bl
I:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
K:
	cU = m.G1
	if cU == 0 {
		goto L
	}
	L = Z
	aI = aF
	bm = aG
	aa = aH
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	ab = aI
	ac = bm
O:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
	bn = ab
Q:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	bp = L
	bq = d
S:
	ad = bp
	u = bn
	ae = ac
	af = aa
	N = bq
b:
	c2 = m.G1
	if c2 == 0 {
		goto T
	}
	aJ = ad
U:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
W:
	aK = u
e:
	c6 = m.G1
	if c6 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = bw
	n = bD
	aL = bx
	aM = by
	O = bz
	aN = bA
	ag = bB
	ah = bC
	goto i
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = B
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = A
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 32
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
	j = bK
	goto k
l:
	aO = m.G0
	aP = aO - 16
	m.G0 = aP
	aQ = aO
	k = aP
	goto m
n:
	if n != 0 {
		aR = l - -64
		bN = *(*int32)(unsafe.Add(a, uint32(aR)))
		bO = *(*int32)(unsafe.Add(a, uint32(bN+8)))
		P = bO
		Q = aR
		goto o
	}
	aK = 2
	goto e
p:
	C = 0
	bQ = m.G1
	if bQ == 2 {
		goto Y
	}
	c = P
	o = n
	E = C
	aT = C
	F = C
Z:
	b0 = m.G1
	if b0 == 2 {
		goto aa
	}
	R = C
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
	ai = C
	G = aT
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	aX = ai
	p = E
	q = F
af:
	cb = m.G1
	if cb == 0 {
		goto ag
	}
ah:
	cc = m.G1
	aZ = 0
	if base.B2i32(cc == aZ)|base.B2i32(R == aZ) != 0 {
		goto ai
	}
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
al:
	cf = m.G1
	if cf == 0 {
		goto am
	}
	I = p
	J = q
c:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(R == 1) != 0 {
		goto an
	}
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	ak = c
	al = I
	am = J
f:
	cm = m.G1
	if cm == 0 {
		goto aq
	}
	an = ak
ar:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(R == 2) != 0 {
		goto as
	}
at:
	cq = m.G1
	if cq == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cA = m.G1
	if cA == 1 {
		v = l
		w = P
		x = Q
		y = O
		z = ag
		A = ah
		B = 0
		goto a
	}
	S = a2
	goto q
Y:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 20
	bU = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c = bV
	o = bW
	E = bZ
	aT = bX
	F = bY
	goto Z
d:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ar
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ap
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 20
	a2 = 0
	goto g
aa:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	R = b6
	goto ab
ac:
	b8 = m.G0
	aU = b8 - 16
	m.G0 = aU
	ai = base.B2i32(c == 0)
	G = aU
	goto ad
ae:
	if ai != 0 {
		I = E
		J = F
		goto c
	}
	if c&3 != 0 {
		I = E
		J = F
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca&31 != 12 {
		I = E
		J = F
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = aV & -2
	aX = aW
	p = aW
	q = aV
	goto af
ag:
	aj = aX
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 27763312 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aY != 0 {
		aj = aY
		goto av
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5139(m, p, 27763312)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ao = c
		ap = p
		aq = q
		ar = 0
		goto d
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	a0 = c + 20
	if q&1 == 0 {
		goto aw
	}
	H = a0
ax:
	if o < 0 {
		ak = H
		al = p
		am = q
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)))
	if ch <= o {
		ak = H
		al = p
		am = q
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o<<2+H+4)))
	m.G0 = G + 16
	a2 = ci
	goto g
aw:
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	H = cg
	goto ax
an:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25175556)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	ck = m.G1
	if ck == a1 {
		ao = c
		ap = I
		aq = J
		ar = a1
		goto d
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	cn = *(*int32)(unsafe.Add(a, _consts[56]))
	an = cn
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5099(m, an, 25285212, G)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ao = an
		ap = al
		aq = am
		ar = 2
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if S != 0 {
		aK = S
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	cC = *(*int32)(unsafe.Add(a, uint32(as+20)))
	a3 = *(*int32)(unsafe.Add(a, uint32(cC+n<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(as+4)))
	T = base.B2i32(uint32(a4) <= uint32(a3))
	e = a4
	d = as
	f = a3
	goto s
t:
	if T != 0 {
		cG = *(*int32)(unsafe.Add(a, _consts[44]))
		W = cG
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = at + f
	U = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(U)
	r = f + 1
	if uint32(e) <= uint32(r) {
		bk = l
		aB = U
		X = r
		goto y
	}
	if U&32 == 0 {
		L = l
		aI = U
		bm = e
		aa = r
		goto M
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+at))))
	a6 = s & 1
	if a6 != 0 {
		aC = a6
		aD = s
		aE = r
		goto E
	}
	if s != 0 {
		goto ay
	}
	t = 9
az:
	au = r + t
	cE = base.B2i32(uint32(e) < uint32(au))
	if uint32(e) < uint32(au) {
		bl = t
		aF = s
		aG = cE
		aH = au
		goto G
	}
	av = t - 1
	a7 = 3
	aw = av & a7
	if uint32(t-2) < uint32(a7) {
		goto aA
	}
	ax = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = ax + 4
	if av&-4 != V {
		ax = V
		goto aB
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V+a5-2)))
	a9 = 16711935
	ay = base.I32_rotr(a8&a9, int32(8))
	ba = ay | base.I32_rotr(a8, int32(24))&a9
	if aw == 0 {
		ad = V
		u = ba
		ae = aw
		af = ay
		N = d
		goto b
	}
	bb = ba
	bc = ay
	bd = ax + 5
aC:
	az = at + (bd + f) + 1
	be = bb
	bf = aw
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bg = cF | be<<8
	bh = 1
	bi = az + bh
	aA = bf - bh
	if aA != 0 {
		az = bi
		be = bg
		bf = aA
		goto aD
	}
	ad = bi
	u = bg
	ae = aA
	af = bc
	N = d
	goto b
ay:
	t = base.I32_ctz(s) + 1
	goto az
aA:
	bb = int32(uint32(s) >> (uint(t) % 32))
	bc = av
	bd = 1
	goto aC
v:
	m.StepsLeft = b - 1
	Fn5099(m, W, 25276337, 0)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cI = m.G1
	if cI == bj {
		v = W
		w = T
		x = e
		y = O
		z = d
		A = f
		B = bj
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	cL = *(*int32)(unsafe.Add(a, _consts[56]))
	Y = cL
	goto A
B:
	m.StepsLeft = b - 1
	Fn5099(m, Y, 25173730, k)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		v = Y
		w = aB
		x = e
		y = X
		z = d
		A = f
		B = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ad = aC
	u = int32(uint32(aD) >> 1)
	ae = e
	af = aE
	N = d
	goto b
H:
	cR = *(*int32)(unsafe.Add(a, _consts[44]))
	Z = cR
	goto I
J:
	m.StepsLeft = b - 1
	Fn5099(m, Z, 25279759, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		v = Z
		w = aF
		x = aG
		y = aH
		z = d
		A = f
		B = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cW = *(*int32)(unsafe.Add(a, uint32(aI&31<<2)+uint32(_consts[57])))
	ab = cW
	ac = k + 12
	goto O
P:
	m.StepsLeft = b - 1
	cY = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, L, ac, aa)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		v = L
		w = ab
		x = ac
		y = aa
		z = d
		A = f
		B = 4
		goto a
	}
	bn = cY
	goto Q
R:
	bo = L - -64
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = bo
	bq = c1
	goto S
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aJ = c3
	goto U
V:
	m.StepsLeft = b - 1
	Fn6852(m, aJ, n, u)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		v = aJ
		w = u
		x = ae
		y = af
		z = N
		A = f
		B = 5
		goto a
	}
	goto W
X:
	m.G0 = k + 16
	m.StepsLeft = b
	return aK
}
func Fn6903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, h, e, c, aB, z, A, B, aC, V, C, bj, bk, bl, bm, bn int32
	var bo, bp, q, bq, br, aD, bs, W, D, bt, X, bu, aE, bv, bw, ao int32
	var bx, aF, by, Y, bz, bA, aG, bB, r, bC, bD, bE, bF, ap, bG, bH int32
	var aH, aI, aJ, aK, bI, aq, aL, bJ, i, aM, f, l, ar, n, aN, bK int32
	var E, Z, bL, aO, aa, F, G, H, aP, aQ, as, at, bM, bN, bO, au int32
	var bP, I, ab, J, K, ac, bQ, aR, aS, ad, ae, aT, av, aw, aU, af int32
	var ag, ah, p, j, s, bR, aV, ai, bS, aW, aj, ax, ak, al, bT, am int32
	var ay, aX, bU, aY, aZ, t, o, u, v, w, x, bV, bW, y, a0, bX int32
	var a1, bY, a2, an, bZ, b0, b1, az, b2, b3, b4, a3, aA, b5, L, N int32
	var O, P, Q, R, S, T, U, b6, b7, b8, b9, ca, cb, g, cc, cd int32
	var ce int32
	_ = bT
	k = 0
	a4 = m.G1
	if a4 == 2 {
		goto g
	}
	h = l0
	e = l1
	c = l2
	aB = k
	z = k
	A = k
	B = k
	aC = k
	V = k
	C = k
h:
	bj = m.G1
	if bj == 2 {
		goto i
	}
	q = k
j:
	bq = m.G1
	if bq == 0 {
		goto k
	}
	W = aB
	D = aC
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	X = W
n:
	bu = m.G1
	aE = 0
	if base.B2i32(bu == aE)|base.B2i32(q == aE) != 0 {
		goto o
	}
	ao = X
p:
	bx = m.G1
	if bx == 0 {
		aA = ao
		goto d
	}
	aF = ao
q:
	by = m.G1
	if by != 0 {
		goto r
	}
	Y = e + 24
s:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	r = V
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	ap = Y
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	at = ap
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	au = at
A:
	bP = m.G1
	if bP == 0 {
		aA = au
		goto d
	}
	I = au
	ab = z
	J = A
	K = B
	ac = C
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	af = e
	ag = I
	ah = ab
	p = J
	j = K
	s = ac
c:
	bR = m.G1
	if bR == 0 {
		goto D
	}
	aZ = ag
E:
	t = af
	o = aZ
	u = ah
	v = p
	w = j
	x = s
b:
	bV = m.G1
	if bV == 0 {
		goto F
	}
	an = h
G:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(q == 3) != 0 {
		goto H
	}
	az = an
I:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(q == 4) != 0 {
		goto J
	}
	a3 = o
K:
	aA = a3
d:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 40
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = a9
	e = bi
	c = ba
	aB = bb
	z = bc
	A = bd
	B = be
	aC = bf
	V = bg
	C = bh
	goto h
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = U
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = T
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 40
	m.StepsLeft = b
	return 0
i:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	q = bp
	goto j
k:
	br = m.G0
	aD = br - 16
	m.G0 = aD
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	W = base.B2i32(bs != 142)
	D = aD
	goto l
m:
	if W != 0 {
		aF = W
		goto q
	}
	X = e + 40
	goto n
o:
	m.StepsLeft = b - 1
	bv = Fn6921(m, h, c, e, X)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		L = h
		N = e
		O = X
		P = z
		Q = A
		R = B
		S = V
		T = C
		U = 0
		goto a
	}
	ao = bv
	goto p
r:
	Y = aF
	goto s
t:
	m.StepsLeft = b - 1
	bA = Fn6905(m, h, Y, c)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bB = m.G1
	if bB == aG {
		L = h
		N = e
		O = Y
		P = z
		Q = A
		R = B
		S = V
		T = C
		U = aG
		goto a
	}
	r = bA
	goto u
v:
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+100)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	ap = bF & 1
	goto w
x:
	if ap == 0 {
		goto M
	}
N:
	i = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	aM = 8
	f = *(*int32)(unsafe.Add(a, uint32(e+aM)))
	l = *(*int32)(unsafe.Add(a, uint32(c+60)))
	ar = *(*int32)(unsafe.Add(a, uint32(l+aM)))
	n = *(*int32)(unsafe.Add(a, uint32(c+112)))
	aN = ar + n<<2
	bK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(f) < uint32(bK) {
		I = n
		ab = aN
		J = i
		K = f
		ac = l
		goto B
	}
	E = n + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(E) < uint32(Z) {
		goto O
	}
P:
	t = E
	o = n + i
	u = Z
	v = i
	w = f
	x = l
	goto b
Q:
	at = bJ
	goto y
M:
	bH = m.G0
	aH = *(*int32)(unsafe.Add(a, _consts[48]))
	if aH != 0 {
		aq = aH
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(bH-16)+12)) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	if aK == aJ {
		aq = aJ
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	aq = bI
e:
	aL = *(*int32)(unsafe.Add(a, uint32(aq+316)))
	bJ = base.B2i32(aL&-3 == 0)
	if aL&-3 == 0 {
		goto Q
	}
	goto N
R:
	aO = n + 9
	if uint32(aO) < uint32(Z) {
		goto S
	}
	aa = Z
T:
	if uint32(aa) <= uint32(E) {
		af = E
		ag = n
		ah = aa
		p = i
		j = f
		s = l
		goto c
	}
	F = ar + n<<2 + 4
	G = n
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(f) < uint32(H) {
		goto V
	}
	if H == f {
		goto W
	}
	aQ = F + 4
	as = G + 1
	if aa-1 != as {
		F = aQ
		G = as
		goto U
	}
	af = aQ
	ag = as
	ah = H
	p = i
	j = f
	s = l
	goto c
O:
	bL = *(*int32)(unsafe.Add(a, uint32(ar+E<<2)))
	if uint32(bL) <= uint32(f) {
		goto R
	}
	goto P
S:
	aa = aO
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = G
	t = F
	o = G + i
	u = H
	v = i
	w = f
	x = l
	goto b
W:
	aP = G + 1
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aP
	t = F
	o = aP + i
	u = H
	v = i
	w = f
	x = l
	goto b
z:
	m.StepsLeft = b - 1
	bN = Fn9553(m, r)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		L = h
		N = e
		O = at
		P = z
		Q = A
		R = B
		S = r
		T = C
		U = 2
		goto a
	}
	au = bN
	goto A
C:
	aR = I - 8
	if uint32(I) < uint32(aR) {
		goto X
	}
	aS = aR
Y:
	ad = ab - 4
	ae = I
	aT = ab
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ae) <= uint32(aS) {
		af = ad
		ag = ae
		ah = aT
		p = J
		j = K
		s = ac
		goto c
	}
	av = ae - 1
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	aU = ad - 4
	if uint32(K) < uint32(aw) {
		ad = aU
		ae = av
		aT = aw
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = av
	t = aU
	o = av + J
	u = aw
	v = J
	w = K
	x = ac
	goto b
X:
	aS = 0
	goto Y
D:
	aV = 8
	ai = D + aV
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s+aV)))
	aj = 0
	ax = bS - 1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(uint32(ax-aj)>>1) + aj
	al = *(*int32)(unsafe.Add(a, uint32(aW+ak<<2)))
	if j == al {
		goto ab
	}
	bT = base.B2i32(uint32(al) < uint32(j))
	if uint32(al) < uint32(j) {
		goto ac
	}
	am = aj
ad:
	if uint32(al) < uint32(j) {
		goto ae
	}
	ay = ak - 1
af:
	if uint32(am) <= uint32(ay) {
		aj = am
		ax = ay
		goto aa
	}
	aX = am - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aX + p
	bU = *(*int32)(unsafe.Add(a, uint32(aW+aX<<2)))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = j - bU
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aY - p
	aZ = aY
	goto E
ab:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = p + ak
	goto ag
ac:
	am = ak + 1
	goto ad
ae:
	ay = ax
	goto af
F:
	bW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	y = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if y == 0 {
		goto f
	}
	if y&3 != 0 {
		goto f
	}
	if a0&31 == 5 {
		a2 = y
		goto ah
	}
f:
	if a0&8192 != 0 {
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y+20)))
	a1 = bX
aj:
	bY = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = bY
ah:
	an = a2
	goto G
ai:
	a1 = y + 12
	goto aj
H:
	m.StepsLeft = b - 1
	b0 = Fn9633(m, r, an, o)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		L = an
		N = t
		O = o
		P = u
		Q = v
		R = w
		S = r
		T = x
		U = 3
		goto a
	}
	az = b0
	goto I
J:
	m.StepsLeft = b - 1
	b3 = Fn8440(m, az)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		L = az
		N = t
		O = o
		P = u
		Q = v
		R = w
		S = r
		T = x
		U = 4
		goto a
	}
	a3 = b3
	goto K
L:
	m.G0 = D + 16
	m.StepsLeft = b
	return aA
}
func Fn7067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ay, az, aA, aB, aC, k, aD, aE, aF, aG, aH, aI, aJ, l, g int32
	var f, aa, ab, ac, A, aK, aL, aM, aN, aO, aP, aQ, n, aR, aS, L int32
	var aT, aU, B, o, b, aV, ad, aW, aX, N, aY, O, aZ, P, ae, af int32
	var a0, C, Q, a1, a2, ag, a3, ah, ai, d, D, a4, a5, a6, h, E int32
	var a7, a8, a9, R, ba, S, bb, T, aj, ak, bc, F, U, bd, be, bf int32
	var al, am, e, an, bg, ao, ap, aq, z, i, ar, V, bh, as, bi, bj int32
	var G, H, I, J, K, bk, bl, bm, at, bn, au, av, aw, j, q, W int32
	var bo, bp, bq, X, Y, Z, ax, br, bs, bt, bu, r, s, t, u, v int32
	var w, x, bv, bw, bx, by, bz, bA, p, bB, bC, bD int32
	_ = bs
	y = 0
	ay = m.G1
	if ay == 2 {
		goto d
	}
	l = l0
	g = l1
	f = l2
	aa = y
	ab = y
	ac = y
	A = y
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	n = y
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	B = aa
	o = ab
	b = ac
i:
	aV = m.G1
	ad = 0
	if base.B2i32(aV == ad)|base.B2i32(n == ad) != 0 {
		goto j
	}
	N = B
k:
	aY = m.G1
	if aY != 0 {
		goto l
	}
	O = base.B2i32(N == 0)
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	C = O
	Q = A
o:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	ah = l
q:
	ai = ah
	d = C
	D = Q
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	h = ai
	E = o
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	R = E
v:
	ba = m.G1
	if ba != 0 {
		goto w
	}
	S = base.B2i32(R == 0)
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	F = S
	U = D
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
	al = h
B:
	am = al
	e = F
	an = U
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	G = am
	H = g
	I = f
	J = d
	K = an
E:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 4) != 0 {
		goto F
	}
	at = H
G:
	bn = m.G1
	if bn == 0 {
		goto H
	}
	X = G
	Y = at
	Z = I
	ax = J
I:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 5) != 0 {
		goto J
	}
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aD
	g = aJ
	f = aE
	aa = aF
	ab = aG
	ac = aH
	A = aI
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = x
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = w
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
	m.StepsLeft = c
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	n = aQ
	goto g
h:
	aS = m.G0
	L = aS - 16
	m.G0 = L
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	B = L + 8
	o = aU
	b = L
	goto i
j:
	m.StepsLeft = c - 1
	aW = Fn9464(m, o, l, B)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		r = l
		s = g
		t = f
		u = B
		v = o
		w = A
		x = 0
		goto a
	}
	N = aW
	goto k
l:
	O = N
	goto m
n:
	if O == 0 {
		goto M
	}
	af = A
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	C = a0
	Q = af
	goto o
M:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = base.B2i32(0 <= P)
	if 0 <= P {
		ai = l
		d = P
		D = ae
		goto r
	}
	af = ae
	goto N
p:
	m.StepsLeft = c - 1
	a2 = Fn9467(m, o, l, C)
	a = m.M
	c = m.StepsLeft
	ag = 1
	a3 = m.G1
	if a3 == ag {
		r = l
		s = g
		t = f
		u = C
		v = o
		w = Q
		x = ag
		goto a
	}
	ah = a2
	goto q
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	h = a6
	E = b + 8
	goto t
u:
	m.StepsLeft = c - 1
	a8 = Fn9464(m, h, g, E)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		r = h
		s = g
		t = f
		u = d
		v = E
		w = D
		x = 2
		goto a
	}
	R = a8
	goto v
w:
	S = R
	goto x
y:
	if S == 0 {
		goto O
	}
	ak = D
P:
	bc = *(*int32)(unsafe.Add(a, uint32(h+12)))
	F = bc
	U = ak
	goto z
O:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = base.B2i32(0 <= T)
	if 0 <= T {
		am = h
		e = T
		an = aj
		goto C
	}
	ak = aj
	goto P
A:
	m.StepsLeft = c - 1
	be = Fn9467(m, h, g, F)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		r = h
		s = g
		t = f
		u = d
		v = F
		w = U
		x = 3
		goto a
	}
	al = be
	goto B
D:
	if uint32(d) < 128 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	ao = int32(uint32(d) >> 8)
	if uint32(d) < 16384 {
		z = ao
		i = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ao)
	ap = int32(uint32(d) >> 16)
	if uint32(d) < 2097152 {
		z = ap
		i = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(ap)
	aq = int32(uint32(d) >> 24)
	if uint32(d) < 268435456 {
		z = aq
		i = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aq)
	z = 0
	i = 4
b:
	ar = 12
	V = 1
	bh = (z<<(uint(V)%32) | V) << (uint(i) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-i+ar))) = uint8(bh)
	as = f + ar
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	G = 0
	H = bj
	I = as
	J = i + V
	K = b + (i ^ -1) + 13
	goto E
Q:
	z = d
	i = 0
	goto b
F:
	m.StepsLeft = c - 1
	bl = Fn9599(m, H, K, J)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		r = G
		s = H
		t = I
		u = J
		v = e
		w = K
		x = 4
		goto a
	}
	at = bl
	goto G
H:
	if uint32(e) < 128 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	au = int32(uint32(e) >> 8)
	if uint32(e) < 16384 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(au)
	av = int32(uint32(e) >> 16)
	if uint32(e) < 2097152 {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(av)
	aw = int32(uint32(e) >> 24)
	if uint32(e) < 268435456 {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aw)
	j = 4
	q = 0
c:
	W = 1
	bo = (q<<(uint(W)%32) | W) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(b-j+12))) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	X = j + W
	Y = bq
	Z = b + (j ^ -1) + 13
	ax = q
	goto I
R:
	j = G
	q = e
	goto c
S:
	j = 1
	q = au
	goto c
T:
	j = 2
	q = av
	goto c
U:
	j = 3
	q = aw
	goto c
J:
	m.StepsLeft = c - 1
	bs = Fn9599(m, Y, Z, X)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		r = X
		s = Y
		t = Z
		u = ax
		v = e
		w = K
		x = 5
		goto a
	}
	goto K
L:
	m.G0 = b + 16
	m.StepsLeft = c
	return 0
}
func Fn7068(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aW, aX, aY, aZ, a0, r, a1, a2, a3, a4, a5, a6, d, p, ao int32
	var ap, y, z, a7, a8, a9, ba, bb, bc, bd, e, be, bf, aq, bg, A int32
	var c, bh, ar, bi, bj, Y, bk, B, bl, C, D, f, bm, bn, as, bo int32
	var at, bp, bq, br, bs, E, n, s, bt, bu, bv, Z, bw, aa, bx, au int32
	var by, F, bz, bA, bB, av, ab, aw, bC, bD, bE, bF, G, o, t, bG int32
	var bH, bI, ac, bJ, ad, bK, ax, bL, H, bM, bN, bO, ay, ae, az, bP int32
	var aA, aB, bQ, aC, bR, aD, w, I, J, x, bS, K, bT, bU, bV, aE int32
	var bW, bX, bY, aF, L, af, bZ, N, b0, b1, b2, aG, b3, aH, q, ag int32
	var ah, ai, b4, b5, b6, b7, b8, aI, aJ, b9, O, P, Q, ca, R, cb int32
	var cc, cd, ce, cf, S, cg, ch, ci, cj, aj, aK, aL, aM, ck, cl, cm int32
	var cn, co, cp, cq, ak, cr, cs, al, ct, T, U, am, V, cu, aN, cv int32
	var cw, W, cx, cy, aO, aP, cz, cA, aQ, cB, aR, aS, cC, aT, aU, cD int32
	var cE, cF, cG, cH, cI, X, cJ, cK, cL, aV, cM, an, cN, cO, cP, cQ int32
	var g, h, i, j, k, l, cR, cS, cT, cU, cV, cW, u, cX, cY, cZ int32
	v = 0
	aW = m.G1
	if aW == 2 {
		goto f
	}
	d = l0
	p = l1
	ao = v
	ap = v
	y = v
	z = v
g:
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	e = v
i:
	be = m.G1
	if be == 0 {
		goto j
	}
	A = ao
	c = ap
k:
	bh = m.G1
	ar = 0
	if base.B2i32(bh == ar)|base.B2i32(e == ar) != 0 {
		goto l
	}
	Y = A
m:
	bk = m.G1
	if bk != 0 {
		goto n
	}
	B = base.B2i32(Y == 0)
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	C = B
	D = y
	f = z
q:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	at = p
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	E = at
	n = C
	s = D
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	Z = E
w:
	bw = m.G1
	if bw != 0 {
		goto x
	}
	aa = base.B2i32(Z == 0)
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	F = aa
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	av = n
C:
	ab = F
	aw = av
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
	G = ab
	o = aw
	t = s
F:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	ac = G
H:
	bJ = m.G1
	if bJ != 0 {
		goto I
	}
	ad = base.B2i32(ac == 0)
J:
	bK = m.G1
	if bK == 0 {
		goto K
	}
	H = ad
L:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	ay = o
N:
	ae = H
	az = ay
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	w = d
	I = ae
	J = az
	x = t
Q:
	bS = m.G1
	if bS == 0 {
		goto R
	}
	K = J
S:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	aE = w
U:
	bW = m.G1
	if bW == 0 {
		goto V
	}
	aF = aE
W:
	L = aF
	af = K
X:
	bZ = m.G1
	if bZ != 0 {
		goto Y
	}
	N = c + 24
Z:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	aG = L
ab:
	b3 = m.G1
	if b3 == 0 {
		goto ac
	}
	aH = aG
	q = N
	ag = af
	ah = x
	ai = f
ad:
	b4 = m.G1
	if b4 == 0 {
		goto ae
	}
	P = aH
	Q = q
af:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
	an = Q
ah:
	cN = m.G1
	if cN == 0 {
		goto ai
	}
aj:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
al:
	cQ = m.G1
	if cQ == 0 {
		goto am
	}
	m.StepsLeft = b
	return
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = a1
	p = a6
	ao = a2
	ap = a3
	y = a4
	z = a5
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = l
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	m.StepsLeft = b
	return
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	e = bd
	goto i
j:
	bf = m.G0
	aq = bf - 48
	m.G0 = aq
	bg = *(*int32)(unsafe.Add(a, _consts[58]))
	A = bg
	c = aq
	goto k
l:
	m.StepsLeft = b - 1
	bi = Fn7675(m, p, A)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		g = d
		h = p
		i = A
		j = y
		k = z
		l = 0
		goto a
	}
	Y = bi
	goto m
n:
	B = Y
	goto o
p:
	if B != 0 {
		aH = d
		q = p
		ag = B
		ah = y
		ai = z
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 12884901888
	C = c + 20
	D = c + 16
	f = c + 40
	goto q
r:
	m.StepsLeft = b - 1
	bn = Fn8635(m, p, C, D, f)
	a = m.M
	b = m.StepsLeft
	as = 1
	bo = m.G1
	if bo == as {
		g = d
		h = p
		i = C
		j = D
		k = f
		l = as
		goto a
	}
	at = bn
	goto s
t:
	bq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = c + 44
	n = br
	s = bs
	goto u
v:
	m.StepsLeft = b - 1
	bu = Fn9464(m, n, s, E)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = d
		h = E
		i = n
		j = s
		k = f
		l = 2
		goto a
	}
	Z = bu
	goto w
x:
	aa = Z
	goto y
z:
	if aa == 0 {
		goto an
	}
ao:
	by = *(*int32)(unsafe.Add(a, uint32(n+12)))
	F = by
	goto A
an:
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= au {
		ab = au
		aw = n
		goto D
	}
	goto ao
B:
	m.StepsLeft = b - 1
	bA = Fn9467(m, n, s, F)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = d
		h = F
		i = n
		j = s
		k = f
		l = 3
		goto a
	}
	av = bA
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab
	bD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = c + 44
	o = bE
	t = bF
	goto F
G:
	m.StepsLeft = b - 1
	bH = Fn9464(m, o, t, G)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = d
		h = G
		i = o
		j = t
		k = f
		l = 4
		goto a
	}
	ac = bH
	goto H
I:
	ad = ac
	goto J
K:
	if ad == 0 {
		goto ap
	}
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(o+12)))
	H = bL
	goto L
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= ax {
		ae = ax
		az = o
		goto O
	}
	goto aq
M:
	m.StepsLeft = b - 1
	bN = Fn9467(m, o, t, H)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = d
		h = H
		i = o
		j = t
		k = f
		l = 5
		goto a
	}
	ay = bN
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	aA = 12
	aB = d + aA
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(aC+aA)))
	aD = bR & 3
	w = aC
	I = aB
	J = aD
	x = base.B2i32(aD == 0)
	goto Q
R:
	if x != 0 {
		L = w
		af = J
		goto X
	}
	K = 4 - J
	goto S
T:
	m.StepsLeft = b - 1
	bU = Fn9599(m, w, 27763047, K)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = w
		h = I
		i = K
		j = x
		k = f
		l = 6
		goto a
	}
	aE = bU
	goto U
V:
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aF = bY
	goto W
Y:
	N = I
	goto Z
aa:
	m.StepsLeft = b - 1
	b1 = Fn9599(m, L, N, 20)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = L
		h = N
		i = af
		j = x
		k = f
		l = 7
		goto a
	}
	aG = b1
	goto ab
ac:
	m.G0 = c + 48
	m.StepsLeft = b
	return
ae:
	b5 = *(*int32)(unsafe.Add(a, _consts[59]))
	if q == 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	O = b6
b:
	P = b5
	Q = O
	goto af
c:
	switch q {
	case 0:
		aJ = 28518452
		goto ar
	default:
	case 2:
		goto as
	case 6:
		goto at
	}
	if q&1 != 0 {
		goto au
	}
	aI = 28520028
av:
	aJ = aI
ar:
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = b9
	goto b
at:
	b8 = *(*int32)(unsafe.Add(a, _consts[60]))
	O = b8
	goto b
as:
	b7 = *(*int32)(unsafe.Add(a, _consts[61]))
	O = b7
	goto b
au:
	aI = 28518380
	goto av
ag:
	R = 0
	cb = m.G1
	if cb == 2 {
		goto aw
	}
	aj = Q
	aK = R
	aL = R
	aM = R
ax:
	ck = m.G1
	if ck == 2 {
		goto ay
	}
	ak = R
az:
	cr = m.G1
	if cr == 0 {
		goto aA
	}
	T = aj
	U = aK
	am = aL
	V = aM
aB:
	cu = m.G1
	aN = 0
	if base.B2i32(cu == aN)|base.B2i32(ak == aN) != 0 {
		goto aC
	}
	W = T
aD:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto aE
	}
	aO = base.B2i32(W == 2)
aF:
	if aO != 0 {
		goto aG
	}
	aP = 1
aH:
	if aP != 0 {
		goto aI
	}
	aS = U
aJ:
	cC = m.G1
	if cC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cM = m.G1
	if cM == 1 {
		g = P
		h = Q
		i = ag
		j = ah
		k = ai
		l = 8
		goto a
	}
	an = aV
	goto ah
aw:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 16
	cf = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aj = cg
	aK = ci
	aL = cj
	aM = ch
	goto ax
e:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aU
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aV = 0
	goto d
ay:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ak = cq
	goto az
aA:
	cs = m.G0
	al = cs - 16
	m.G0 = al
	m.StepsLeft = b - 1
	ct = Fn7655(m, aj)
	a = m.M
	b = m.StepsLeft
	T = ct
	U = 2
	am = al
	V = al + 15
	goto aB
aC:
	m.StepsLeft = b - 1
	cv = Fn10640(m, T, V, 4972)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aT = T
		aU = 0
		goto e
	}
	W = cv
	goto aD
aE:
	aO = V
	goto aF
aG:
	aP = cx
	goto aH
aI:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ak == 1) != 0 {
		goto aL
	}
	aR = U
aM:
	aS = aR
	goto aJ
aL:
	m.StepsLeft = b - 1
	cA = Fn9594(m, W)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cB = m.G1
	if cB == aQ {
		aT = W
		aU = aQ
		goto e
	}
	aR = cA
	goto aM
aK:
	m.G0 = am + 16
	aV = aS
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5099(m, P, 25386442, c)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		g = P
		h = an
		i = ag
		j = ah
		k = ai
		l = 9
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB, bC, bD, g int32
	var c, y, T, aE, aF, aG, aH, bE, bF, bG, bH, bI, bJ, bK, i, bL int32
	var bM, U, z, bN, V, aI, bO, j, aJ, d, A, W, e, aK, bP, X int32
	var Y, bQ, aL, Z, s, aa, aM, aN, aO, aP, aQ, ab, ac, ad, bR, aR int32
	var B, bS, aS, C, ae, D, E, bT, F, af, aT, bU, aU, t, aV, G int32
	var aW, aX, ag, ah, aY, aZ, bV, bW, H, ai, aj, I, u, ak, bX, a0 int32
	var bY, bZ, v, b0, J, b1, b2, a1, al, a2, b3, l, b4, b5, b6, b7 int32
	var b8, b9, a3, ca, cb, K, am, cc, cd, ce, cf, cg, ch, ci, cj, a4 int32
	var ck, cl, a5, cm, cn, co, cp, cq, cr, cs, a6, ct, cu, cv, a7, a8 int32
	var cw, w, cx, an, cy, cz, cA, cB, cC, ao, cD, cE, cF, k, a9, ba int32
	var cG, cH, cI, cJ, cK, cL, cM, ap, cN, cO, bb, aq, L, cP, cQ, N int32
	var cR, bc, cS, cT, ar, cU, cV, O, cW, bd, cX, cY, as, cZ, be, bf int32
	var bg, bh, c0, c1, c2, c3, c4, c5, at, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, P, dh, di, dj, dk, au, av, aw, ax, dl, dm, dn int32
	var do, dp, dq, dr, ay, ds, dt, az, du, dv, Q, aA, dw, bi, bj, dx int32
	var dy, aB, dz, bk, dA, dB, bl, bm, dC, dD, dE, dF, dG, dH, R, dI int32
	var dJ, dK, dL, dM, aC, x, dN, dO, dP, aD, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, S, dY, dZ, d0, d1, d2, d3, d4, d5, bn, d6, d7, d8, d9 int32
	var ea, eb, ec, bo, ed, ee, ef, eg, eh, bp, ei, bq, ej, n, o, p int32
	var q, ek, el, em, en, eo, ep, h, eq, er, es int32
	_ = bT
	r = 0
	br = m.G1
	if br == 2 {
		goto j
	}
	g = l0
	c = l1
	y = l2
	T = l3
	aE = r
	aF = r
	aG = r
	aH = r
k:
	bE = m.G1
	if bE == 2 {
		goto l
	}
	i = r
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	H = c
	ai = y
	aj = aE
	I = aF
	u = aG
	ak = aH
o:
	bX = m.G1
	a0 = 0
	if base.B2i32(bX == a0)|base.B2i32(i == a0) != 0 {
		goto p
	}
	v = aj
q:
	b0 = m.G1
	if b0 != 0 {
		goto r
	}
	J = base.B2i32(v != 2)
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	l = J
u:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	w = v
w:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	da = m.G1
	if da == 0 {
		goto z
	}
A:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	dM = m.G1
	if dM == 0 {
		goto D
	}
	aC = l
	x = w
E:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
	aD = g
G:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 5) != 0 {
		goto H
	}
	bq = x
I:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 32
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = bw
	c = bD
	y = bx
	T = by
	aE = bz
	aF = bA
	aG = bB
	aH = bC
	goto k
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = q
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ak
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 32
	m.StepsLeft = b
	return 0
l:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	i = bK
	goto m
n:
	bM = m.G0
	U = 16
	z = bM - U
	m.G0 = z
	bN = m.G0
	V = bN - U
	m.G0 = V
	m.StepsLeft = b - 1
	aI = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aI
	bO = *(*int32)(unsafe.Add(a, uint32(aI+76)))
	m.G0 = V + U
	j = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	aJ = 8
	d = *(*int32)(unsafe.Add(a, uint32(y+aJ)))
	A = *(*int32)(unsafe.Add(a, uint32(c+60)))
	W = *(*int32)(unsafe.Add(a, uint32(A+aJ)))
	e = *(*int32)(unsafe.Add(a, uint32(c+112)))
	aK = W + e<<2
	bP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(bP) <= uint32(d) {
		goto K
	}
	aP = e - 8
	if uint32(e) < uint32(aP) {
		goto L
	}
	aQ = aP
M:
	ab = e
	ac = aK - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) <= uint32(aQ) {
		goto c
	}
	ad = ab - 1
	bR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(d) < uint32(bR) {
		ab = ad
		ac = ac - 4
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = ad
	t = ad + j
b:
	aV = 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(y+aV))))
	aW = int32(uint32(G) >> (uint(aV) % 32))
	aX = aW & 32
	if G&64 != 0 {
		goto O
	}
	ag = aX
P:
	if G&256 != 0 {
		goto Q
	}
	ah = ag
R:
	if G&512 != 0 {
		goto S
	}
	aY = ah
T:
	aZ = aW & 7
	bV = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+356)))
	H = bW
	ai = aY | aZ
	aj = aZ
	I = t
	u = z
	ak = bO
	goto o
c:
	aR = 8
	B = z + aR
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	aS = *(*int32)(unsafe.Add(a, uint32(A+aR)))
	C = 0
	ae = bS - 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(uint32(ae-C)>>1) + C
	E = *(*int32)(unsafe.Add(a, uint32(aS+D<<2)))
	if d == E {
		goto V
	}
	bT = base.B2i32(uint32(E) < uint32(d))
	if uint32(E) < uint32(d) {
		goto W
	}
	F = C
X:
	if uint32(E) < uint32(d) {
		goto Y
	}
	af = D - 1
Z:
	if uint32(F) <= uint32(af) {
		C = F
		ae = af
		goto U
	}
	aT = F - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT + j
	bU = *(*int32)(unsafe.Add(a, uint32(aS+aT<<2)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d - bU
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aU - j
	t = aU
	goto b
K:
	X = e + 1
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(X) < uint32(Y) {
		goto ab
	}
ac:
	t = e + j
	goto b
ad:
	aL = e + 9
	if uint32(aL) < uint32(Y) {
		goto ae
	}
	Z = Y
af:
	if uint32(Z) <= uint32(X) {
		goto c
	}
	s = e
	aa = W + e<<2 + 4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(d) < uint32(aM) {
		goto ah
	}
	if d == aM {
		goto ai
	}
	aO = s + 1
	if Z-1 != aO {
		s = aO
		aa = aa + 4
		goto ag
	}
	goto c
ab:
	bQ = *(*int32)(unsafe.Add(a, uint32(X<<2+W)))
	if uint32(bQ) <= uint32(d) {
		goto ad
	}
	goto ac
ae:
	Z = aL
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(c+112))) = s
	t = s + j
	goto b
ai:
	aN = s + 1
	*(*int32)(unsafe.Add(a, uint32(c+112))) = aN
	t = aN + j
	goto b
L:
	aQ = 0
	goto M
V:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = j + D
	goto aa
W:
	F = D + 1
	goto X
Y:
	af = ae
	goto Z
O:
	ag = aX | 528
	goto P
Q:
	ah = ag | 784
	goto R
S:
	aY = ah | 1040
	goto T
p:
	m.StepsLeft = b - 1
	bY = Fn8847(m, T, ai, H, I)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		n = g
		o = H
		p = aj
		q = 0
		goto a
	}
	v = bY
	goto q
r:
	J = H
	goto s
t:
	if J != 0 {
		aC = J
		x = v
		goto E
	}
	b2 = m.G0
	a1 = 16
	al = b2 - a1
	m.G0 = al
	m.StepsLeft = b - 1
	a2 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a2
	b3 = *(*int32)(unsafe.Add(a, uint32(a2+76)))
	m.G0 = al + a1
	l = b3
	goto u
v:
	b5 = m.G1
	if b5 == 2 {
		goto aj
	}
	K = l
	am = 3601
ak:
	cc = m.G1
	cd = m.G1
	if cd == 2 {
		goto al
	}
	a4 = 0
am:
	if base.B2i32(cc == 0)|base.B2i32(a4 == 0) != 0 {
		goto an
	}
	a5 = K
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = 1
	cw = m.G1
	if cw == a8 {
		n = g
		o = l
		p = v
		q = a8
		goto a
	}
	w = a7
	goto w
aj:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(a3)))
	cb = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	K = ca
	am = cb
	goto ak
aq:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = K
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = am
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	a7 = 0
	goto d
al:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	a4 = cj
	goto am
an:
	m.StepsLeft = b - 1
	ck = Fn10723(m, K, am, 2)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aq
	}
	a5 = ck
	goto ao
ap:
	a7 = a5
	goto d
x:
	an = 0
	cy = m.G1
	if cy == 2 {
		goto ar
	}
	k = ak
	a9 = an
	ba = an
as:
	cG = m.G1
	if cG == 2 {
		goto at
	}
	ap = an
au:
	cN = m.G1
	if cN == 0 {
		goto av
	}
	aq = a9
	L = ba
aw:
	cP = m.G1
	if cP == 0 {
		goto ax
	}
	N = aq
ay:
	cR = m.G1
	bc = 0
	if base.B2i32(cR == bc)|base.B2i32(ap == bc) != 0 {
		goto az
	}
	ar = N
aA:
	cU = m.G1
	if cU == 0 {
		goto aB
	}
	O = k
aC:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(ap == 1) != 0 {
		goto aD
	}
aE:
	cY = m.G1
	if cY == 0 {
		goto aF
	}
	as = O
e:
	cZ = m.G1
	if cZ == 0 {
		goto aG
	}
f:
	c9 = m.G1
	if c9 == 1 {
		n = g
		o = l
		p = w
		q = 2
		goto a
	}
	goto y
ar:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	cE = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	k = cD
	a9 = cF
	ba = cE
	goto as
g:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bh
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bf
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = L
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	goto f
at:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ap = cM
	goto au
av:
	cO = m.G0
	bb = cO - 16
	m.G0 = bb
	aq = base.B2i32(k == 2)
	L = bb
	goto aw
ax:
	if aq != 0 {
		as = k
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[62]))
	N = cQ
	goto ay
az:
	m.StepsLeft = b - 1
	cS = Fn7675(m, k, N)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		bf = k
		bg = N
		bh = 0
		goto g
	}
	ar = cS
	goto aA
aB:
	if ar != 0 {
		as = k
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, _consts[30]))
	O = cV
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5099(m, O, 25377961, 0)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cX = m.G1
	if cX == bd {
		bf = O
		bg = ar
		bh = bd
		goto g
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	be = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(be+76))) = as
	m.G0 = L + 16
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	goto A
B:
	dc = m.G1
	if dc == 2 {
		goto aH
	}
	au = g
	av = I
	aw = 25388721
	ax = u
aI:
	dl = m.G1
	if dl == 2 {
		goto aJ
	}
	ay = 0
aK:
	ds = m.G1
	if ds == 0 {
		goto aL
	}
	Q = au
	aA = ax
aM:
	dw = m.G1
	bi = 0
	if base.B2i32(dw == bi)|base.B2i32(ay == bi) != 0 {
		goto aN
	}
	aB = Q
aO:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(ay == 1) != 0 {
		goto aP
	}
aQ:
	dB = m.G1
	if dB == 0 {
		goto aR
	}
aS:
	dL = m.G1
	if dL == 1 {
		n = g
		o = l
		p = w
		q = 3
		goto a
	}
	goto C
aH:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(P)))
	di = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(P)+12))
	au = dh
	av = di
	aw = dj
	ax = dk
	goto aI
h:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bm
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aA
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	goto aS
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ay = dr
	goto aK
aL:
	dt = m.G0
	az = dt - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ax
	m.StepsLeft = b - 1
	du = Fn7186(m, au)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Q = du
	aA = dv
	goto aM
aN:
	bj = 0
	m.StepsLeft = b - 1
	dx = Fn5098(m, 2, Q, av, -1, bj, aw, aA)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bl = Q
		bm = bj
		goto h
	}
	aB = dx
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5273(m, aB)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dA = m.G1
	if dA == bk {
		bl = aB
		bm = bk
		goto h
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	dO = Fn7679(m, x)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		n = g
		o = aC
		p = x
		q = 4
		goto a
	}
	aD = dO
	goto G
H:
	dR = m.G1
	if dR == 2 {
		goto aT
	}
	S = aD
aU:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto aV
	}
	bn = 0
aW:
	if base.B2i32(dY == 0)|base.B2i32(bn == 0) != 0 {
		goto aX
	}
aY:
	d7 = m.G1
	if d7 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ei = m.G1
	if ei == 1 {
		n = aD
		o = aC
		p = x
		q = 5
		goto a
	}
	bq = bp
	goto I
aT:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	S = dX
	goto aU
a0:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bo
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = S
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + bo
	bp = 0
	goto i
aV:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bn = d5
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn8395(m, S)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto a0
	}
	goto aY
aZ:
	bp = S
	goto i
J:
	m.G0 = u + 16
	m.StepsLeft = b
	return bq
}
func Fn7272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cG, cH, cI, cJ, cK, n, cL, cM, cN, cO, cP, cQ, k, bc, bd int32
	var be, ao, ap, cR, cS, cT, cU, cV, cW, cX, B, cY, bf, bg, aq, c int32
	var C, cZ, bh, ar, c0, c1, c2, c3, c4, bi, c5, c6, bj, bk, c7, c8 int32
	var c9, da, db, dc, dd, bl, de, df, bm, dg, D, E, dh, di, bn, F int32
	var dj, bo, dk, dl, bp, as, dm, dn, do, dp, dq, dr, ds, bq, dt, du int32
	var dv, br, dw, f, dx, dy, at, dz, dA, bs, dB, dC, e, s, bt, dD int32
	var G, dE, H, dF, bu, I, dG, au, o, bv, bw, bx, by, av, bz, bA int32
	var bB, aw, bC, bD, dH, t, bE, dI, dJ, dK, bF, dL, g, dM, bG, bH int32
	var dN, u, ax, J, ay, az, aA, K, bI, L, N, aB, O, aC, aD, aE int32
	var P, bJ, Q, R, S, dO, dP, dQ, v, w, dR, d, T, aF, h, dS int32
	var U, dT, x, dU, dV, dW, dX, dY, V, dZ, d0, d1, d2, W, bK, bL int32
	var bM, d3, d4, d5, d6, d7, d8, d9, bN, ea, eb, aG, bO, bP, bQ, bR int32
	var bS, ec, X, ed, bT, Y, bU, Z, ee, bV, ef, bW, bX, bY, bZ, b0 int32
	var eg, aH, aI, eh, b1, aJ, ei, ej, ek, el, em, en, eo, ep, aa, eq int32
	var er, es, b2, et, b3, eu, ev, aK, aL, ew, ab, aM, ex, ey, b4, ez int32
	var eA, b5, eB, eC, b6, b7, aN, aO, eD, eE, b8, eF, eG, b9, eH, eI int32
	var ca, eJ, eK, aP, aQ, ac, aR, aS, aT, ad, cb, ae, af, aU, aV, eL int32
	var cc, eM, eN, ag, eO, ah, eP, cd, ai, eQ, aW, p, ce, cf, cg, ch int32
	var aX, ci, cj, ck, aY, cl, cm, eR, y, aZ, eS, aj, eT, ak, eU, cn int32
	var al, eV, a0, q, co, cp, cq, cr, a1, cs, ct, cu, a2, cv, cw, eW int32
	var z, cx, a3, a4, cy, cz, cA, am, an, cB, eX, eY, eZ, cC, e0, cD int32
	var A, e1, e2, j, e3, cE, e4, e5, a5, e6, cF, e7, i, e8, a6, a7 int32
	var a8, a9, ba, bb, e9, fa, fb, fc, fd, fe, r, ff, fg, fh int32
	l = 0
	cG = m.G1
	if cG == 2 {
		goto y
	}
	k = l0
	bc = l
	bd = l
	be = l
	ao = l
	ap = l
z:
	cR = m.G1
	if cR == 2 {
		goto A
	}
	B = l
B:
	cY = m.G1
	if cY == 0 {
		goto C
	}
	aq = bc
	c = bd
	C = be
D:
	cZ = m.G1
	bh = 0
	if base.B2i32(cZ == bh)|base.B2i32(B == bh) != 0 {
		goto E
	}
	f = ap
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	at = aq
H:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	d = k
	T = at
	aF = C
	h = ao
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	U = T
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(B == 1) != 0 {
		goto M
	}
N:
	b3 = U
O:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	aK = b3
	aL = aF
Q:
	ew = m.G1
	if ew == 0 {
		goto R
	}
	am = aK
	an = aL
	cB = h
S:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(B == 2) != 0 {
		goto T
	}
	cC = am
U:
	e0 = m.G1
	if e0 == 0 {
		goto V
	}
	cD = an
W:
	A = cD
b:
	e1 = m.G1
	if e1 == 0 {
		goto X
	}
Y:
	i = A
a:
	e8 = m.G1
	if e8 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k = cL
	bc = cQ
	bd = cM
	be = cN
	ao = cO
	ap = cP
	goto z
j:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bb
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ba
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 24
	m.StepsLeft = b
	return 0
A:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	B = cX
	goto B
C:
	bf = m.G0
	bg = bf + -64
	m.G0 = bg
	aq = bf
	c = bg
	C = 0
	goto D
E:
	ar = 0
	c0 = m.G1
	if c0 == 2 {
		goto aa
	}
	bj = ar
	bk = ar
ab:
	c7 = m.G1
	if c7 == 2 {
		goto ac
	}
	bl = ar
ad:
	de = m.G1
	if de == 0 {
		goto ae
	}
	D = bj
	E = bk
af:
	dh = m.G1
	if dh == 0 {
		goto ag
	}
	F = D
ah:
	dj = m.G1
	bo = 0
	if base.B2i32(dj == bo)|base.B2i32(bl == bo) != 0 {
		goto ai
	}
	bp = F
aj:
	as = bp
p:
	dm = m.G1
	if dm == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dw = m.G1
	if dw == 1 {
		a6 = k
		a7 = aq
		a8 = C
		a9 = ao
		ba = ap
		bb = 0
		goto j
	}
	f = br
	goto F
aa:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = c5
	bk = c6
	goto ab
al:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = F
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = E
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	br = 0
	goto q
ac:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bl = dd
	goto ad
ae:
	df = m.G0
	bm = df - 16
	m.G0 = bm
	dg = *(*int32)(unsafe.Add(a, _consts[63]))
	D = dg
	E = bm
	goto af
ag:
	if D == 0 {
		goto am
	}
	di = *(*int32)(unsafe.Add(a, _consts[64]))
	if di == 0 {
		as = D
		goto p
	}
	m.StepsLeft = b - 1
	bn = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bn
	F = bn
	goto ah
am:
	as = 28502544
	goto p
ai:
	m.StepsLeft = b - 1
	dk = Fn11228(m, F)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto al
	}
	bp = dk
	goto aj
ak:
	m.G0 = E + 16
	br = as
	goto q
G:
	dy = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	at = base.B2i32(dy != 1)
	goto H
I:
	if at == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	bs = k + 16
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if dB&32 != 0 {
		goto ap
	}
	e = bs
aq:
	s = 0
	bt = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bt == s {
		i = s
		goto a
	}
	if e&3 == 0 {
		o = e
		goto c
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dD == 0 {
		goto ar
	}
	G = e + 1
	if G&3 == 0 {
		o = G
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dE == 0 {
		t = G
		goto d
	}
	H = e + 2
	if H&3 == 0 {
		o = H
		goto c
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dF == 0 {
		t = H
		goto d
	}
	bu = 3
	I = e + bu
	if I&bu == 0 {
		o = I
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dG == 0 {
		t = I
		goto d
	}
	au = e + 4
	if au&3 != 0 {
		t = au
		goto d
	}
	o = au
c:
	bv = o - 5
	bw = o - 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 4
	by = bv + bx
	av = bw + bx
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	bA = -2139062144
	if (16843008-bz|bz)&bA == bA {
		bv = by
		bw = av
		goto as
	}
	bB = by
	aw = av
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 1
	bD = bB + bC
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dH != 0 {
		bB = bD
		aw = aw + bC
		goto at
	}
	t = bD
d:
	bE = t - e
au:
	if bE != bt {
		i = s
		goto a
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dI != 46 {
		goto r
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	switch dJ - 46 {
	case 0:
		goto av
	case 1:
		i = s
		goto a
	default:
	}
r:
	bF = 0
	m.StepsLeft = b - 1
	dL = Fn12754(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn12742(m, e, 46, dL+1)
	a = m.M
	b = m.StepsLeft
	dM = base.B2i32(g == 0)
	if g == 0 {
		v = bF
		w = dM
		goto e
	}
	bG = 47
	m.StepsLeft = b - 1
	bH = Fn12746(m, g, bG)
	a = m.M
	b = m.StepsLeft
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dN == bG {
		goto aw
	}
	u = 0
ax:
	if u != 0 {
		v = bF
		w = u
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J == 0 {
		L = ax
		N = J
		goto k
	}
	if ax != J {
		L = ax
		N = J
		goto k
	}
	ay = g + 1
	az = 25300381
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if K == 0 {
		L = aA
		N = K
		goto k
	}
	bI = 1
	if aA == K {
		ay = ay + bI
		az = az + bI
		goto ay
	}
	L = aA
	N = K
k:
	if N-L == 0 {
		goto az
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if O == 0 {
		Q = aB
		R = O
		goto l
	}
	if aB != O {
		Q = aB
		R = O
		goto l
	}
	aC = g + 1
	aD = 25226590
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if P == 0 {
		Q = aE
		R = P
		goto l
	}
	bJ = 1
	if aE == P {
		aC = aC + bJ
		aD = aD + bJ
		goto aA
	}
	Q = aE
	R = P
l:
	if R-Q == 0 {
		goto aB
	}
	S = 0
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dO != 46 {
		i = S
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dP != 111 {
		i = S
		goto a
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if dQ != 0 {
		i = S
		goto a
	}
	v = g
	w = S
e:
	dR = *(*int32)(unsafe.Add(a, _consts[48]))
	d = v
	T = dR
	aF = w
	h = e
	goto J
an:
	dA = *(*int32)(unsafe.Add(a, _consts[64]))
	if dA != f {
		i = C
		goto a
	}
	goto ao
ap:
	dC = *(*int32)(unsafe.Add(a, uint32(bs)))
	e = dC
	goto aq
ar:
	bE = 0
	goto au
av:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if dK == 47 {
		i = s
		goto a
	}
	goto r
aw:
	u = bH
	goto ax
az:
	v = g
	w = u
	goto e
aB:
	v = g
	w = u
	goto e
K:
	if T != 0 {
		b3 = T
		goto O
	}
	U = c + 12
	goto L
M:
	x = 0
	dU = m.G1
	if dU == 2 {
		goto aC
	}
	W = U
	bK = x
	bL = x
	bM = x
aD:
	d3 = m.G1
	if d3 == 2 {
		goto aE
	}
	bN = x
aF:
	ea = m.G1
	if ea == 0 {
		goto aG
	}
	bT = x
	Y = bK
	bU = bL
	Z = bM
aH:
	ee = m.G1
	if ee == 0 {
		goto aI
	}
	aI = bU
aJ:
	eh = m.G1
	b1 = 0
	if base.B2i32(eh == b1)|base.B2i32(bN == b1) != 0 {
		goto aK
	}
s:
	ej = m.G1
	if ej == 0 {
		goto aL
	}
t:
	b2 = 1
	et = m.G1
	if et == b2 {
		a6 = d
		a7 = U
		a8 = aF
		a9 = h
		ba = f
		bb = b2
		goto j
	}
	goto N
aC:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(V)))
	d0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = dZ
	bK = d2
	bL = d0
	bM = d1
	goto aD
aM:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = aJ
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	goto t
aE:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bN = d9
	goto aF
aG:
	eb = m.G0
	aG = eb - 16
	m.G0 = aG
	bO = *(*int32)(unsafe.Add(a, _consts[52]))
	bP = *(*int32)(unsafe.Add(a, _consts[48]))
	if bP != 0 {
		X = bP
		goto u
	}
	m.StepsLeft = b - 1
	bQ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bQ
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(bQ+28)))
	if bS == bR {
		X = bR
		goto u
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	X = ec
u:
	ed = *(*int32)(unsafe.Add(a, uint32(bO+44)))
	bT = base.B2i32(X != ed)
	Y = aG
	bU = X
	Z = bO
	goto aH
aI:
	if bT == 0 {
		goto aN
	}
	bX = *(*int32)(unsafe.Add(a, _consts[48]))
	if bX != 0 {
		aH = bX
		goto v
	}
	m.StepsLeft = b - 1
	bY = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bY
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	if b0 == bZ {
		aH = bZ
		goto v
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	aH = eg
v:
	aI = aH
	goto aJ
aN:
	bV = Z + 48
	ef = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = ef + 1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	goto s
aK:
	aJ = 0
	m.StepsLeft = b - 1
	Fn11518(m, aI, Z, aJ, aJ, W)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aM
	}
	goto s
aL:
	m.G0 = Y + 16
	goto t
P:
	ev = *(*int32)(unsafe.Add(a, uint32(f+56)))
	aK = ev
	aL = 0
	goto Q
R:
	if aK != 0 {
		A = aL
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+36)))
	aM = *(*int32)(unsafe.Add(a, uint32(f+32)))
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ex&12288 != 4096 {
		goto m
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ey&12288 != 4096 {
		goto m
	}
	b4 = 16
	ez = *(*int32)(unsafe.Add(a, uint32(ab+b4)))
	eA = *(*int32)(unsafe.Add(a, uint32(aM+b4)))
	if ez != eA {
		goto m
	}
	b5 = 12
	eB = *(*int32)(unsafe.Add(a, uint32(ab+b5)))
	eC = *(*int32)(unsafe.Add(a, uint32(aM+b5)))
	if eB == eC {
		b6 = 6
		goto aO
	}
m:
	b6 = 0
aO:
	if b6&-3 == 0 {
		A = 0
		goto b
	}
	b7 = 0
	aN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	eD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eD&12288 != 4096 {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if eE&12288 != 4096 {
		goto n
	}
	b8 = 16
	eF = *(*int32)(unsafe.Add(a, uint32(aN+b8)))
	eG = *(*int32)(unsafe.Add(a, uint32(aO+b8)))
	if eF != eG {
		goto n
	}
	b9 = 12
	eH = *(*int32)(unsafe.Add(a, uint32(aN+b9)))
	eI = *(*int32)(unsafe.Add(a, uint32(aO+b9)))
	if eH == eI {
		ca = 6
		goto aP
	}
n:
	ca = 0
aP:
	if ca&-3 == 0 {
		aP = b7
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if eJ != 0 {
		aP = b7
		goto w
	}
	eK = *(*int32)(unsafe.Add(a, uint32(f+24)))
	aP = eK
w:
	if d != 0 {
		goto aQ
	}
	aU = 0
aR:
	aV = 0
	eL = base.B2i32(aU == aV)
	cc = c + 61
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	eM = *(*int32)(unsafe.Add(a, uint32(f+48)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eM
	if h&3 == aV {
		p = h
		goto f
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if eN == 0 {
		goto aS
	}
	ag = h + 1
	if ag&3 == 0 {
		p = ag
		goto f
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if eO == 0 {
		y = ag
		goto g
	}
	ah = h + 2
	if ah&3 == 0 {
		p = ah
		goto f
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if eP == 0 {
		y = ah
		goto g
	}
	cd = 3
	ai = h + cd
	if ai&cd == 0 {
		p = ai
		goto f
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if eQ == 0 {
		y = ai
		goto g
	}
	aW = h + 4
	if aW&3 != 0 {
		y = aW
		goto g
	}
	p = aW
f:
	ce = p - 5
	cf = p - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = 4
	ch = ce + cg
	aX = cf + cg
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	cj = -2139062144
	if (16843008-ci|ci)&cj == cj {
		ce = ch
		cf = aX
		goto aT
	}
	ck = ch
	aY = aX
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = 1
	cm = ck + cl
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if eR != 0 {
		ck = cm
		aY = aY + cl
		goto aU
	}
	y = cm
g:
	aZ = y - h
aV:
	if d != 0 {
		goto aW
	}
	a3 = aZ
aX:
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(cc))) = uint16(a4)
	*(*uint8)(unsafe.Add(a, uint32(cc)+2)) = uint8(a4)
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eL
	if aU == aV {
		goto aY
	}
	cz = 115
aZ:
	if d != 0 {
		goto a0
	}
	cA = 0
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cA
	am = c + 20
	an = cy
	cB = a3
	goto S
aQ:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ac == 0 {
		ae = aQ
		af = ac
		goto o
	}
	if aQ != ac {
		ae = aQ
		af = ac
		goto o
	}
	aR = d + 1
	aS = 25300381
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if ad == 0 {
		ae = aT
		af = ad
		goto o
	}
	cb = 1
	if aT == ad {
		aR = aR + cb
		aS = aS + cb
		goto a2
	}
	ae = aT
	af = ad
o:
	aU = af - ae
	goto aR
aS:
	aZ = 0
	goto aV
aW:
	if d&3 == 0 {
		q = d
		goto h
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if eS == 0 {
		goto a3
	}
	aj = d + 1
	if aj&3 == 0 {
		q = aj
		goto h
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if eT == 0 {
		z = aj
		goto i
	}
	ak = d + 2
	if ak&3 == 0 {
		q = ak
		goto h
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if eU == 0 {
		z = ak
		goto i
	}
	cn = 3
	al = d + cn
	if al&cn == 0 {
		q = al
		goto h
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if eV == 0 {
		z = al
		goto i
	}
	a0 = d + 4
	if a0&3 != 0 {
		z = a0
		goto i
	}
	q = a0
h:
	co = q - 5
	cp = q - 4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = 4
	cr = co + cq
	a1 = cp + cq
	cs = *(*int32)(unsafe.Add(a, uint32(a1)))
	ct = -2139062144
	if (16843008-cs|cs)&ct == ct {
		co = cr
		cp = a1
		goto a4
	}
	cu = cr
	a2 = a1
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = 1
	cw = cu + cv
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if eW != 0 {
		cu = cw
		a2 = a2 + cv
		goto a5
	}
	z = cw
i:
	cx = z - d
a6:
	a3 = aZ - cx
	goto aX
a3:
	cx = 0
	goto a6
aY:
	cz = 114
	goto aZ
a0:
	cA = cz
	goto a1
T:
	m.StepsLeft = b - 1
	eY = Fn7275(m, am)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		a6 = d
		a7 = am
		a8 = an
		a9 = cB
		ba = f
		bb = 2
		goto j
	}
	cC = eY
	goto U
V:
	switch cC - 114 {
	case 0:
		A = an
		goto b
	case 1:
		goto a7
	default:
	}
	cD = 0
	goto W
a7:
	A = base.B2i32(d != 0)
	goto b
X:
	e2 = *(*int32)(unsafe.Add(a, _consts[48]))
	if e2 == 0 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	goto Y
a8:
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	e3 = *(*int32)(unsafe.Add(a, uint32(j+184)))
	cE = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if e3 != cE {
		goto x
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j+188)))
	e5 = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if e4 != e5 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn10133(m, j, cE)
	a = m.M
	b = m.StepsLeft
x:
	a5 = j + 48
	e6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	cF = e6 - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cF
	*(*int32)(unsafe.Add(a, uint32(c+12))) = cF
	e7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if e7 == 0 {
		goto ba
	}
bb:
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(j+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, j+40)
	a = m.M
	b = m.StepsLeft
	goto bb
Z:
	m.G0 = c - -64
	m.StepsLeft = b
	return i
}
func Fn7308(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bw, dr, ds, dt, du, dv, ci, dw, dx, B, bx, dy, dz, dA, dB, dC int32
	var dD, dE, c, dF, cj, dG, dH, g, dI, U, dJ, dK, dL, dM, dN, p int32
	var dO, dP, dQ, dR, dS, dT, dU, aQ, V, aR, aS, ck, cl, by, dV, dW int32
	var dX, dY, dZ, d0, d1, aT, d2, d3, bz, d4, bA, q, bB, d5, cm, d6 int32
	var d7, W, d8, aU, d9, bC, ea, eb, bD, ec, ed, ee, cn, co, ef, eg int32
	var eh, ei, aV, cp, cq, cr, bE, bF, bG, ej, ek, el, em, en, eo, r int32
	var ep, eq, er, cs, es, et, eu, ev, ew, ex, ey, ez, eA, aW, eB, eC int32
	var eD, eE, eF, eG, eH, bH, eI, ct, eJ, eK, aX, eL, eM, cu, eN, cv int32
	var eO, eP, eQ, cw, cx, eR, eS, eT, eU, eV, cy, eW, eX, eY, eZ, e0 int32
	var e1, e2, cz, e3, e4, X, e5, e6, e7, e8, e9, h, fa, fb, fc, Y int32
	var fd, fe, ff, fg, fh, C, fi, fj, fk, fl, fm, fn, aY, aZ, a0, cA int32
	var bI, bJ, fo, fp, fq, fr, fs, ft, fu, a1, fv, fw, bK, s, fx, cB int32
	var fy, fz, Z, fA, a2, fB, bL, fC, fD, bM, fE, fF, fG, cC, cD, fH int32
	var fI, fJ, fK, a3, cE, cF, cG, bN, bO, bP, fL, fM, fN, fO, fP, fQ int32
	var D, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, a4, f3, f4 int32
	var f5, f6, f7, f8, f9, bQ, ga, cH, gb, gc, a5, gd, ge, cI, gf, cJ int32
	var gg, gh, gi, cK, cL, gj, gk, gl, gm, gn, cM, gp, gq, gr, gs, gt int32
	var gu, gv, aa, gw, gx, gy, gz, gA, E, gB, gC, gD, gE, gF, gG, a6 int32
	var a7, a8, cN, bR, bS, gH, gI, gJ, gK, gL, gM, gN, a9, gO, gP, bT int32
	var t, gQ, cO, gR, gS, ab, gT, ba, gU, bU, gV, gW, bV, gX, gY, gZ int32
	var cP, cQ, g0, g1, g2, g3, bb, cR, cS, cT, bW, bX, bY, g4, g5, g6 int32
	var g7, g8, g9, F, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl int32
	var bc, hm, hn, ho, hp, hq, hr, hs, bZ, ht, cU, hu, hv, bd, hw, hx int32
	var cV, hy, cW, hz, hA, hB, cX, cY, hC, hD, hE, hF, hG, cZ, hH, hI int32
	var hJ, hK, hL, hM, hN, b0, hO, hP, hQ, hR, hS, ac, hT, hU, hV, hW int32
	var hX, i, be, bf, c0, b1, hY, hZ, h0, h1, h2, h3, h4, G, h5, h6 int32
	var u, h7, c1, h8, h9, H, ia, c2, ib, ic, id, ie, bg, ig, ih, ii int32
	var b2, ij, c3, ik, ad, ae, af, ag, il, im, in, io, ip, iq, ah, ir int32
	var is, it, iu, iv, b3, iw, ix, iy, iz, iA, ai, iB, iC, iD, iE, iF int32
	var j, bh, bi, c4, b4, iG, iH, iI, iJ, iK, iL, iM, I, iN, iO, v int32
	var iP, c5, iQ, iR, J, iS, c6, iT, iU, iV, iW, bj, iX, iY, iZ, b5 int32
	var i0, c7, i1, aj, ak, al, am, i2, i3, i4, i5, i6, i7, an, i8, i9 int32
	var ja, jb, jc, b6, jd, je, jf, jg, jh, ao, ji, jj, jk, jl, jm, k int32
	var bk, bl, c8, b7, jn, jo, jp, jq, jr, js, jt, K, ju, jv, w, jw int32
	var c9, jx, jy, L, jz, da, jA, jB, jC, jD, bm, jE, jF, jG, b8, jH int32
	var db, jI, ap, aq, ar, as, jJ, jK, jL, jM, jN, jO, at, jP, jQ, jR int32
	var jS, jT, jU, au, jV, jW, jX, av, jY, jZ, j0, j1, aw, j2, j3, j4 int32
	var ax, j5, j6, j7, j8, x, j9, ka, kb, N, kc, kd, ke, dc, b9, kf int32
	var kg, kh, ki, kj, ay, kk, kl, km, kn, ko, l, bn, bo, dd, ca, kp int32
	var kq, kr, ks, kt, ku, kv, O, kw, kx, y, ky, de, kz, kA, P, kB int32
	var df, kC, kD, kE, kF, bp, kG, kH, kI, cb, kJ, dg, kK, az, aA, aB int32
	var aC, kL, kM, kN, kO, kP, kQ, aD, kR, kS, kT, kU, kV, dh, cc, kW int32
	var kX, kY, kZ, k0, aE, k1, k2, k3, k4, k5, n, bq, br, di, cd, k6 int32
	var k7, k8, k9, la, lb, lc, Q, ld, le, z, lf, dj, lg, lh, R, li int32
	var dk, lj, lk, ll, lm, bs, ln, lo, lp, ce, lq, dl, lr, aF, aG, aH int32
	var aI, ls, lt, lu, lv, lw, lx, aJ, ly, lz, lA, lB, lC, cf, lD, lE int32
	var lF, lG, lH, aK, lI, lJ, lK, lL, lM, o, bt, bu, dm, cg, lN, lO int32
	var lP, lQ, lR, lS, lT, S, lU, lV, A, lW, dn, lX, lY, T, lZ, do int32
	var l0, l1, l2, l3, bv, l4, l5, l6, ch, l7, dp, l8, aL, aM, aN, aO int32
	var l9, ma, mb, mc, md, me, aP, mf, mg, mh, mi, d, e, f, mj, mk int32
	var ml, mm, mn, mo, dq, mp, mq, mr int32
	bw = 0
	dr = m.G1
	if dr == 2 {
		goto z
	}
	B = bw
	bx = bw
A:
	dy = m.G1
	if dy == 2 {
		goto B
	}
	c = bw
C:
	dF = m.G1
	cj = 0
	if base.B2i32(dF == cj)|base.B2i32(c == cj) != 0 {
		goto D
	}
	g = bx
E:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(c == 1) != 0 {
		goto F
	}
G:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(c == 2) != 0 {
		goto H
	}
I:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(c == 3) != 0 {
		goto J
	}
	X = B
K:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(c == 4) != 0 {
		goto L
	}
M:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(c == 5) != 0 {
		goto N
	}
	h = X
O:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(c == 6) != 0 {
		goto P
	}
Q:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(c == 7) != 0 {
		goto R
	}
S:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(c == 8) != 0 {
		goto T
	}
U:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(c == 9) != 0 {
		goto V
	}
W:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(c == 10) != 0 {
		goto X
	}
Y:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 11) != 0 {
		goto Z
	}
aa:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(c == 12) != 0 {
		goto ab
	}
ac:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(c == 13) != 0 {
		goto ad
	}
ae:
	jT = m.G1
	if jT == 0 {
		goto af
	}
	au = g
ag:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(c == 14) != 0 {
		goto ah
	}
	av = h
ai:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(c == 15) != 0 {
		goto aj
	}
ak:
	j0 = m.G1
	if j0 == 0 {
		goto al
	}
	aw = au
am:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(c == 16) != 0 {
		goto an
	}
	ax = av
ao:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(c == 17) != 0 {
		goto ap
	}
aq:
	j7 = m.G1
	if j7 == 0 {
		goto ar
	}
	x = aw
as:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(c == 18) != 0 {
		goto at
	}
	N = ax
au:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(c == 19) != 0 {
		goto av
	}
aw:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(c == 20) != 0 {
		goto ax
	}
ay:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(c == 21) != 0 {
		goto az
	}
aA:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(c == 22) != 0 {
		goto aB
	}
aC:
	m.StepsLeft = b
	return
z:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 8
	dv = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(ci)))
	dx = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	B = dx
	bx = dw
	goto A
a:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = f
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = e
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = d
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 8
	m.StepsLeft = b
	return
B:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	c = dE
	goto C
D:
	m.StepsLeft = b - 1
	dG = Fn10027(m, 27769069, 2)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		d = B
		e = bx
		f = 0
		goto a
	}
	g = dG
	goto E
F:
	U = 0
	dJ = m.G1
	if dJ == 2 {
		goto aD
	}
	aQ = 27769069
	V = U
	aR = 3545
	aS = 3303
	ck = U
	cl = U
	by = U
aE:
	dV = m.G1
	if dV == 2 {
		goto aF
	}
	aT = U
aG:
	d2 = m.G1
	if d2 == 0 {
		goto aH
	}
	q = ck
	bB = cl
aI:
	d5 = m.G1
	cm = 0
	if base.B2i32(d5 == cm)|base.B2i32(aT == cm) != 0 {
		goto aJ
	}
	W = bB
aK:
	d8 = m.G1
	if d8 != 0 {
		goto aL
	}
	aU = q + 15
aM:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aT == 1) != 0 {
		goto aN
	}
	bD = aU
aO:
	ec = m.G1
	ed = m.G1
	if ed != 0 {
		goto aP
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	cn = base.B2i32(ee != 1)
aQ:
	if cn != 0 {
		goto aR
	}
	co = 1
aS:
	if co != 0 {
		goto aT
	}
aU:
	ei = m.G1
	if ei == 0 {
		goto aV
	}
l:
	cs = 1
	es = m.G1
	if es == cs {
		d = B
		e = g
		f = cs
		goto a
	}
	goto G
aD:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 28
	dN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(p)))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = dO
	V = dU
	aR = dP
	aS = dQ
	ck = dR
	cl = dS
	by = dT
	goto aE
h:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bG
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = by
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 28
	goto l
aF:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aT = d1
	goto aG
aH:
	d3 = m.G0
	bz = d3 - 16
	m.G0 = bz
	if V != 0 {
		goto aW
	}
	bA = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bA
	q = bz
	bB = bA
	goto aI
aW:
	d4 = *(*int32)(unsafe.Add(a, uint32(V)))
	bA = d4
	goto aX
aJ:
	m.StepsLeft = b - 1
	d6 = Fn10680(m, aQ)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bE = aQ
		bF = bB
		bG = 0
		goto h
	}
	W = d6
	goto aK
aL:
	aU = aQ
	goto aM
aN:
	bC = 1
	m.StepsLeft = b - 1
	ea = Fn10665(m, W, bC, aU)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bC {
		bE = aU
		bF = W
		bG = bC
		goto h
	}
	bD = ea
	goto aO
aP:
	cn = by
	goto aQ
aR:
	co = ec
	goto aS
aT:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aT == 2) != 0 {
		goto aY
	}
aZ:
	eh = m.G1
	if eh == 0 {
		goto a0
	}
	goto aU
aY:
	m.StepsLeft = b - 1
	Fn10659(m, W)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bE = bD
		bF = W
		bG = 2
		goto h
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	aV = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(aV+20))) = 4985
	if aS != 0 {
		goto a1
	}
	cp = 4986
a2:
	*(*int32)(unsafe.Add(a, uint32(aV+16))) = cp
	if aR != 0 {
		goto a3
	}
	cq = 4987
a4:
	*(*int32)(unsafe.Add(a, uint32(aV+12))) = cq
	cr = 8
	*(*int32)(unsafe.Add(a, uint32(aV+cr))) = V
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + cr
	m.G0 = q + 16
	goto l
a1:
	cp = aS
	goto a2
a3:
	cq = aR
	goto a4
H:
	eu = m.G1
	if eu == 2 {
		goto a5
	}
	aW = 27769069
a6:
	eB = m.G1
	if eB == 2 {
		goto a7
	}
	bH = 0
a8:
	eI = m.G1
	ct = 0
	if base.B2i32(eI == ct)|base.B2i32(bH == ct) != 0 {
		goto a9
	}
	aX = aW
ba:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(bH == 1) != 0 {
		goto bb
	}
	cv = aX
bc:
	eO = m.G1
	if eO == 0 {
		goto bd
	}
m:
	e1 = m.G1
	if e1 == 1 {
		d = B
		e = g
		f = 2
		goto a
	}
	goto I
a5:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aW = eA
	goto a6
n:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cx
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + cy
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cw
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + cy
	goto m
a7:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bH = eH
	goto a8
a9:
	m.StepsLeft = b - 1
	eJ = Fn10028(m, aW)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cw = aW
		cx = 0
		goto n
	}
	aX = eJ
	goto ba
bb:
	m.StepsLeft = b - 1
	eM = Fn10658(m, aX)
	a = m.M
	b = m.StepsLeft
	cu = 1
	eN = m.G1
	if eN == cu {
		cw = aX
		cx = cu
		goto n
	}
	cv = eM
	goto bc
bd:
	eP = *(*int32)(unsafe.Add(a, uint32(cv)))
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(eP+36))) = uint8(eQ)
	goto m
J:
	cz = 3
	m.StepsLeft = b - 1
	e3 = Fn10027(m, 25318122, cz)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		d = B
		e = g
		f = cz
		goto a
	}
	X = e3
	goto K
L:
	m.StepsLeft = b - 1
	Fn10696(m, X, g)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		d = X
		e = g
		f = 4
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	e8 = Fn10027(m, 25318161, 10)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		d = X
		e = g
		f = 5
		goto a
	}
	h = e8
	goto O
P:
	m.StepsLeft = b - 1
	Fn10696(m, h, g)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		d = h
		e = g
		f = 6
		goto a
	}
	goto Q
R:
	Y = 0
	fd = m.G1
	if fd == 2 {
		goto be
	}
	aY = 25375127
	aZ = 3546
	a0 = Y
	cA = Y
	bI = Y
	bJ = Y
bf:
	fo = m.G1
	if fo == 2 {
		goto bg
	}
	a1 = Y
bh:
	fv = m.G1
	if fv == 0 {
		goto bi
	}
	s = cA
bj:
	fx = m.G1
	cB = 0
	if base.B2i32(fx == cB)|base.B2i32(a1 == cB) != 0 {
		goto bk
	}
	Z = bI
bl:
	fA = m.G1
	if fA != 0 {
		goto bm
	}
	a2 = s + 15
bn:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(a1 == 1) != 0 {
		goto bo
	}
	bM = a2
bp:
	fE = m.G1
	fF = m.G1
	if fF != 0 {
		goto bq
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+15)))
	cC = base.B2i32(fG != 1)
br:
	if cC != 0 {
		goto bs
	}
	cD = 1
bt:
	if cD != 0 {
		goto bu
	}
bv:
	fK = m.G1
	if fK == 0 {
		goto bw
	}
o:
	fU = m.G1
	if fU == 1 {
		d = h
		e = g
		f = 7
		goto a
	}
	goto S
be:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 24
	fh = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(C)))
	fj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aY = fi
	aZ = fn
	a0 = fj
	cA = fk
	bI = fl
	bJ = fm
	goto bf
i:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bP
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bN
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bJ
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 24
	goto o
bg:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	a1 = fu
	goto bh
bi:
	fw = m.G0
	bK = fw - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = 2
	s = bK
	goto bj
bk:
	m.StepsLeft = b - 1
	fy = Fn10680(m, aY)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bN = aY
		bO = bI
		bP = 0
		goto i
	}
	Z = fy
	goto bl
bm:
	a2 = aY
	goto bn
bo:
	bL = 1
	m.StepsLeft = b - 1
	fC = Fn10665(m, Z, bL, a2)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == bL {
		bN = a2
		bO = Z
		bP = bL
		goto i
	}
	bM = fC
	goto bp
bq:
	cC = bJ
	goto br
bs:
	cD = fE
	goto bt
bu:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(a1 == 2) != 0 {
		goto bx
	}
by:
	fJ = m.G1
	if fJ == 0 {
		goto bz
	}
	goto bv
bx:
	m.StepsLeft = b - 1
	Fn10659(m, Z)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		bN = bM
		bO = Z
		bP = 2
		goto i
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	a3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(a3+20))) = 4985
	if a0 != 0 {
		goto bA
	}
	cE = 3303
bB:
	*(*int32)(unsafe.Add(a, uint32(a3+16))) = cE
	if aZ != 0 {
		goto bC
	}
	cF = 4978
bD:
	*(*int32)(unsafe.Add(a, uint32(a3+12))) = cF
	cG = 8
	*(*int32)(unsafe.Add(a, uint32(a3+cG))) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = s + cG
	m.G0 = s + 16
	goto o
bA:
	cE = a0
	goto bB
bC:
	cF = aZ
	goto bD
T:
	fW = m.G1
	if fW == 2 {
		goto bE
	}
	a4 = 25375127
bF:
	f3 = m.G1
	if f3 == 2 {
		goto bG
	}
	bQ = 0
bH:
	ga = m.G1
	cH = 0
	if base.B2i32(ga == cH)|base.B2i32(bQ == cH) != 0 {
		goto bI
	}
	a5 = a4
bJ:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(bQ == 1) != 0 {
		goto bK
	}
	cJ = a5
bL:
	gg = m.G1
	if gg == 0 {
		goto bM
	}
p:
	gu = m.G1
	if gu == 1 {
		d = h
		e = g
		f = 8
		goto a
	}
	goto U
bE:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	a4 = f2
	goto bF
q:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cL
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + cM
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cK
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + cM
	goto p
bG:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bQ = f9
	goto bH
bI:
	m.StepsLeft = b - 1
	gb = Fn10028(m, a4)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		cK = a4
		cL = 0
		goto q
	}
	a5 = gb
	goto bJ
bK:
	m.StepsLeft = b - 1
	ge = Fn10658(m, a5)
	a = m.M
	b = m.StepsLeft
	cI = 1
	gf = m.G1
	if gf == cI {
		cK = a5
		cL = cI
		goto q
	}
	cJ = ge
	goto bL
bM:
	gh = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(gh+36))) = uint8(gi)
	goto p
V:
	aa = 0
	gw = m.G1
	if gw == 2 {
		goto bN
	}
	a6 = 25310328
	a7 = 3546
	a8 = aa
	cN = aa
	bR = aa
	bS = aa
bO:
	gH = m.G1
	if gH == 2 {
		goto bP
	}
	a9 = aa
bQ:
	gO = m.G1
	if gO == 0 {
		goto bR
	}
	t = cN
bS:
	gQ = m.G1
	cO = 0
	if base.B2i32(gQ == cO)|base.B2i32(a9 == cO) != 0 {
		goto bT
	}
	ab = bR
bU:
	gT = m.G1
	if gT != 0 {
		goto bV
	}
	ba = t + 15
bW:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(a9 == 1) != 0 {
		goto bX
	}
	bV = ba
bY:
	gX = m.G1
	gY = m.G1
	if gY != 0 {
		goto bZ
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	cP = base.B2i32(gZ != 1)
b0:
	if cP != 0 {
		goto b1
	}
	cQ = 1
b2:
	if cQ != 0 {
		goto b3
	}
b4:
	g3 = m.G1
	if g3 == 0 {
		goto b5
	}
r:
	hd = m.G1
	if hd == 1 {
		d = h
		e = g
		f = 9
		goto a
	}
	goto W
bN:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 24
	gA = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(E)))
	gC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(E)+20))
	gG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a6 = gB
	a7 = gG
	a8 = gC
	cN = gD
	bR = gE
	bS = gF
	goto bO
j:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = bY
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bS
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 24
	goto r
bP:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	a9 = gN
	goto bQ
bR:
	gP = m.G0
	bT = gP - 16
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = 2
	t = bT
	goto bS
bT:
	m.StepsLeft = b - 1
	gR = Fn10680(m, a6)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		bW = a6
		bX = bR
		bY = 0
		goto j
	}
	ab = gR
	goto bU
bV:
	ba = a6
	goto bW
bX:
	bU = 1
	m.StepsLeft = b - 1
	gV = Fn10665(m, ab, bU, ba)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == bU {
		bW = ba
		bX = ab
		bY = bU
		goto j
	}
	bV = gV
	goto bY
bZ:
	cP = bS
	goto b0
b1:
	cQ = gX
	goto b2
b3:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(a9 == 2) != 0 {
		goto b6
	}
b7:
	g2 = m.G1
	if g2 == 0 {
		goto b8
	}
	goto b4
b6:
	m.StepsLeft = b - 1
	Fn10659(m, ab)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		bW = bV
		bX = ab
		bY = 2
		goto j
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	bb = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bb+20))) = 4985
	if a8 != 0 {
		goto b9
	}
	cR = 3303
ca:
	*(*int32)(unsafe.Add(a, uint32(bb+16))) = cR
	if a7 != 0 {
		goto cb
	}
	cS = 4978
cc:
	*(*int32)(unsafe.Add(a, uint32(bb+12))) = cS
	cT = 8
	*(*int32)(unsafe.Add(a, uint32(bb+cT))) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = t + cT
	m.G0 = t + 16
	goto r
b9:
	cR = a8
	goto ca
cb:
	cS = a7
	goto cc
X:
	hf = m.G1
	if hf == 2 {
		goto cd
	}
	bc = 25310328
ce:
	hm = m.G1
	if hm == 2 {
		goto cf
	}
	bZ = 0
cg:
	ht = m.G1
	cU = 0
	if base.B2i32(ht == cU)|base.B2i32(bZ == cU) != 0 {
		goto ch
	}
	bd = bc
ci:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bZ == 1) != 0 {
		goto cj
	}
	cW = bd
ck:
	hz = m.G1
	if hz == 0 {
		goto cl
	}
s:
	hM = m.G1
	if hM == 1 {
		d = h
		e = g
		f = 10
		goto a
	}
	goto Y
cd:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	bc = hl
	goto ce
t:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = cY
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	cZ = 4
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + cZ
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = cX
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + cZ
	goto s
cf:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	bZ = hs
	goto cg
ch:
	m.StepsLeft = b - 1
	hu = Fn10028(m, bc)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		cX = bc
		cY = 0
		goto t
	}
	bd = hu
	goto ci
cj:
	m.StepsLeft = b - 1
	hx = Fn10658(m, bd)
	a = m.M
	b = m.StepsLeft
	cV = 1
	hy = m.G1
	if hy == cV {
		cX = bd
		cY = cV
		goto t
	}
	cW = hx
	goto ck
cl:
	hA = *(*int32)(unsafe.Add(a, uint32(cW)))
	hB = 1
	*(*uint8)(unsafe.Add(a, uint32(hA+36))) = uint8(hB)
	goto s
Z:
	b0 = 0
	hO = m.G1
	if hO == 2 {
		goto cm
	}
	i = 25293930
	be = 3547
	bf = -1
	c0 = b0
	b1 = b0
cn:
	hY = m.G1
	if hY == 2 {
		goto co
	}
	G = b0
cp:
	h5 = m.G1
	if h5 == 0 {
		goto cq
	}
	u = c0
cr:
	h7 = m.G1
	c1 = 0
	if base.B2i32(h7 == c1)|base.B2i32(G == c1) != 0 {
		goto cs
	}
	H = b1
ct:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(G == 1) != 0 {
		goto cu
	}
cv:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(G == 2) != 0 {
		goto cw
	}
	bg = u
cx:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(G == 3) != 0 {
		goto cy
	}
	b2 = i
cz:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(G == 4) != 0 {
		goto cA
	}
u:
	iu = m.G1
	if iu == 1 {
		d = h
		e = g
		f = 11
		goto a
	}
	goto aa
cm:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 20
	hS = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(ac)))
	hU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	i = hT
	be = hX
	bf = hU
	c0 = hV
	b1 = hW
	goto cn
b:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = ag
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = af
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 20
	goto u
co:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	G = h4
	goto cp
cq:
	h6 = *(*int32)(unsafe.Add(a, _consts[68]))
	u = h6
	goto cr
cs:
	m.StepsLeft = b - 1
	h8 = Fn10028(m, i)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		ad = i
		ae = u
		af = b1
		ag = 0
		goto b
	}
	H = h8
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn10995(m, u, H, be, bf, 2)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	ib = m.G1
	if ib == c2 {
		ad = i
		ae = u
		af = H
		ag = c2
		goto b
	}
	goto cv
cw:
	m.StepsLeft = b - 1
	id = Fn4464(m, u, 0, 10)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		ad = i
		ae = u
		af = H
		ag = 2
		goto b
	}
	bg = id
	goto cx
cy:
	m.StepsLeft = b - 1
	ih = Fn10028(m, i)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		ad = i
		ae = bg
		af = H
		ag = 3
		goto b
	}
	b2 = ih
	goto cz
cA:
	c3 = 1
	m.StepsLeft = b - 1
	Fn10995(m, bg, b2, be, bf, c3)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == c3 {
		ad = b2
		ae = bg
		af = H
		ag = 4
		goto b
	}
	goto u
ab:
	b3 = 0
	iw = m.G1
	if iw == 2 {
		goto cB
	}
	j = 25264735
	bh = 3548
	bi = 1
	c4 = b3
	b4 = b3
cC:
	iG = m.G1
	if iG == 2 {
		goto cD
	}
	I = b3
cE:
	iN = m.G1
	if iN == 0 {
		goto cF
	}
	v = c4
cG:
	iP = m.G1
	c5 = 0
	if base.B2i32(iP == c5)|base.B2i32(I == c5) != 0 {
		goto cH
	}
	J = b4
cI:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(I == 1) != 0 {
		goto cJ
	}
cK:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(I == 2) != 0 {
		goto cL
	}
	bj = v
cM:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(I == 3) != 0 {
		goto cN
	}
	b5 = j
cO:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(I == 4) != 0 {
		goto cP
	}
v:
	jb = m.G1
	if jb == 1 {
		d = h
		e = g
		f = 12
		goto a
	}
	goto ac
cB:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 20
	iA = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(ai)))
	iC = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	j = iB
	bh = iF
	bi = iC
	c4 = iD
	b4 = iE
	goto cC
c:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = am
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = al
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 20
	goto v
cD:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	I = iM
	goto cE
cF:
	iO = *(*int32)(unsafe.Add(a, _consts[68]))
	v = iO
	goto cG
cH:
	m.StepsLeft = b - 1
	iQ = Fn10028(m, j)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		aj = j
		ak = v
		al = b4
		am = 0
		goto c
	}
	J = iQ
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn10995(m, v, J, bh, bi, 2)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	iT = m.G1
	if iT == c6 {
		aj = j
		ak = v
		al = J
		am = c6
		goto c
	}
	goto cK
cL:
	m.StepsLeft = b - 1
	iV = Fn4464(m, v, 0, 10)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		aj = j
		ak = v
		al = J
		am = 2
		goto c
	}
	bj = iV
	goto cM
cN:
	m.StepsLeft = b - 1
	iY = Fn10028(m, j)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		aj = j
		ak = bj
		al = J
		am = 3
		goto c
	}
	b5 = iY
	goto cO
cP:
	c7 = 1
	m.StepsLeft = b - 1
	Fn10995(m, bj, b5, bh, bi, c7)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == c7 {
		aj = b5
		ak = bj
		al = J
		am = 4
		goto c
	}
	goto v
ad:
	b6 = 0
	jd = m.G1
	if jd == 2 {
		goto cQ
	}
	k = 25256492
	bk = 3549
	bl = 1
	c8 = b6
	b7 = b6
cR:
	jn = m.G1
	if jn == 2 {
		goto cS
	}
	K = b6
cT:
	ju = m.G1
	if ju == 0 {
		goto cU
	}
	w = c8
cV:
	jw = m.G1
	c9 = 0
	if base.B2i32(jw == c9)|base.B2i32(K == c9) != 0 {
		goto cW
	}
	L = b7
cX:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(K == 1) != 0 {
		goto cY
	}
cZ:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(K == 2) != 0 {
		goto c0
	}
	bm = w
c1:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(K == 3) != 0 {
		goto c2
	}
	b8 = k
c3:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(K == 4) != 0 {
		goto c4
	}
w:
	jS = m.G1
	if jS == 1 {
		d = h
		e = g
		f = 13
		goto a
	}
	goto ae
cQ:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 20
	jh = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(ao)))
	jj = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	k = ji
	bk = jm
	bl = jj
	c8 = jk
	b7 = jl
	goto cR
d:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = as
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = ar
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 20
	goto w
cS:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 4
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	K = jt
	goto cT
cU:
	jv = *(*int32)(unsafe.Add(a, _consts[68]))
	w = jv
	goto cV
cW:
	m.StepsLeft = b - 1
	jx = Fn10028(m, k)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		ap = k
		aq = w
		ar = b7
		as = 0
		goto d
	}
	L = jx
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn10995(m, w, L, bk, bl, 2)
	a = m.M
	b = m.StepsLeft
	da = 1
	jA = m.G1
	if jA == da {
		ap = k
		aq = w
		ar = L
		as = da
		goto d
	}
	goto cZ
c0:
	m.StepsLeft = b - 1
	jC = Fn4464(m, w, 0, 10)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		ap = k
		aq = w
		ar = L
		as = 2
		goto d
	}
	bm = jC
	goto c1
c2:
	m.StepsLeft = b - 1
	jF = Fn10028(m, k)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		ap = k
		aq = bm
		ar = L
		as = 3
		goto d
	}
	b8 = jF
	goto c3
c4:
	db = 1
	m.StepsLeft = b - 1
	Fn10995(m, bm, b8, bk, bl, db)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == db {
		ap = b8
		aq = bm
		ar = L
		as = 4
		goto d
	}
	goto w
af:
	jU = *(*int32)(unsafe.Add(a, _consts[69]))
	au = jU
	goto ag
ah:
	m.StepsLeft = b - 1
	jW = Fn10027(m, 25293905, 8)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		d = h
		e = au
		f = 14
		goto a
	}
	av = jW
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4500(m, au, av, 3550, 2)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		d = av
		e = au
		f = 15
		goto a
	}
	goto ak
al:
	j1 = *(*int32)(unsafe.Add(a, _consts[69]))
	aw = j1
	goto am
an:
	m.StepsLeft = b - 1
	j3 = Fn10027(m, 25256509, 17)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		d = av
		e = aw
		f = 16
		goto a
	}
	ax = j3
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4500(m, aw, ax, 3551, 2)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		d = ax
		e = aw
		f = 17
		goto a
	}
	goto aq
ar:
	j8 = *(*int32)(unsafe.Add(a, _consts[69]))
	x = j8
	goto as
at:
	m.StepsLeft = b - 1
	ka = Fn10027(m, 25331363, 9)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		d = ax
		e = x
		f = 18
		goto a
	}
	N = ka
	goto au
av:
	m.StepsLeft = b - 1
	Fn4500(m, x, N, 3552, -1)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		d = N
		e = x
		f = 19
		goto a
	}
	goto aw
ax:
	dc = 2
	b9 = 0
	kf = m.G1
	if kf == dc {
		goto c5
	}
	l = 25293905
	bn = 3553
	bo = dc
	dd = b9
	ca = b9
c6:
	kp = m.G1
	if kp == 2 {
		goto c7
	}
	O = b9
c8:
	kw = m.G1
	if kw == 0 {
		goto c9
	}
	y = dd
da:
	ky = m.G1
	de = 0
	if base.B2i32(ky == de)|base.B2i32(O == de) != 0 {
		goto db
	}
	P = ca
dc:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(O == 1) != 0 {
		goto dd
	}
de:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(O == 2) != 0 {
		goto df
	}
	bp = y
dg:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(O == 3) != 0 {
		goto dh
	}
	cb = l
di:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(O == 4) != 0 {
		goto dj
	}
x:
	kU = m.G1
	if kU == 1 {
		d = N
		e = x
		f = 20
		goto a
	}
	goto ay
c5:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 20
	kj = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(ay)))
	kl = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	km = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	ko = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	l = kk
	bn = ko
	bo = kl
	dd = km
	ca = kn
	goto c6
e:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = aC
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = aB
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 20
	goto x
c7:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	O = kv
	goto c8
c9:
	kx = *(*int32)(unsafe.Add(a, _consts[68]))
	y = kx
	goto da
db:
	m.StepsLeft = b - 1
	kz = Fn10028(m, l)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		az = l
		aA = y
		aB = ca
		aC = 0
		goto e
	}
	P = kz
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn10995(m, y, P, bn, bo, 2)
	a = m.M
	b = m.StepsLeft
	df = 1
	kC = m.G1
	if kC == df {
		az = l
		aA = y
		aB = P
		aC = df
		goto e
	}
	goto de
df:
	m.StepsLeft = b - 1
	kE = Fn4464(m, y, 0, 10)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		az = l
		aA = y
		aB = P
		aC = 2
		goto e
	}
	bp = kE
	goto dg
dh:
	m.StepsLeft = b - 1
	kH = Fn10028(m, l)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		az = l
		aA = bp
		aB = P
		aC = 3
		goto e
	}
	cb = kH
	goto di
dj:
	dg = 1
	m.StepsLeft = b - 1
	Fn10995(m, bp, cb, bn, bo, dg)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == dg {
		az = cb
		aA = bp
		aB = P
		aC = 4
		goto e
	}
	goto x
az:
	dh = 2
	cc = 0
	kW = m.G1
	if kW == dh {
		goto dk
	}
	n = 25256509
	bq = 3554
	br = dh
	di = cc
	cd = cc
dl:
	k6 = m.G1
	if k6 == 2 {
		goto dm
	}
	Q = cc
dn:
	ld = m.G1
	if ld == 0 {
		goto do
	}
	z = di
dp:
	lf = m.G1
	dj = 0
	if base.B2i32(lf == dj)|base.B2i32(Q == dj) != 0 {
		goto dq
	}
	R = cd
dr:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(Q == 1) != 0 {
		goto ds
	}
dt:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(Q == 2) != 0 {
		goto du
	}
	bs = z
dv:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(Q == 3) != 0 {
		goto dw
	}
	ce = n
dx:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(Q == 4) != 0 {
		goto dy
	}
y:
	lB = m.G1
	if lB == 1 {
		d = N
		e = x
		f = 21
		goto a
	}
	goto aA
dk:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 20
	k0 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	k2 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	k5 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	n = k1
	bq = k5
	br = k2
	di = k3
	cd = k4
	goto dl
f:
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = aI
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 4
	lx = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aF
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = aH
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 20
	goto y
dm:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	Q = lc
	goto dn
do:
	le = *(*int32)(unsafe.Add(a, _consts[68]))
	z = le
	goto dp
dq:
	m.StepsLeft = b - 1
	lg = Fn10028(m, n)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		aF = n
		aG = z
		aH = cd
		aI = 0
		goto f
	}
	R = lg
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn10995(m, z, R, bq, br, 2)
	a = m.M
	b = m.StepsLeft
	dk = 1
	lj = m.G1
	if lj == dk {
		aF = n
		aG = z
		aH = R
		aI = dk
		goto f
	}
	goto dt
du:
	m.StepsLeft = b - 1
	ll = Fn4464(m, z, 0, 10)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		aF = n
		aG = z
		aH = R
		aI = 2
		goto f
	}
	bs = ll
	goto dv
dw:
	m.StepsLeft = b - 1
	lo = Fn10028(m, n)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == 1 {
		aF = n
		aG = bs
		aH = R
		aI = 3
		goto f
	}
	ce = lo
	goto dx
dy:
	dl = 1
	m.StepsLeft = b - 1
	Fn10995(m, bs, ce, bq, br, dl)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == dl {
		aF = ce
		aG = bs
		aH = R
		aI = 4
		goto f
	}
	goto y
aB:
	cf = 0
	lD = m.G1
	if lD == 2 {
		goto dz
	}
	o = 25331363
	bt = 3555
	bu = -1
	dm = cf
	cg = cf
dA:
	lN = m.G1
	if lN == 2 {
		goto dB
	}
	S = cf
dC:
	lU = m.G1
	if lU == 0 {
		goto dD
	}
	A = dm
dE:
	lW = m.G1
	dn = 0
	if base.B2i32(lW == dn)|base.B2i32(S == dn) != 0 {
		goto dF
	}
	T = cg
dG:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(S == 1) != 0 {
		goto dH
	}
dI:
	l1 = m.G1
	if base.B2i32(l1 == 0)|base.B2i32(S == 2) != 0 {
		goto dJ
	}
	bv = A
dK:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(S == 3) != 0 {
		goto dL
	}
	ch = o
dM:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(S == 4) != 0 {
		goto dN
	}
k:
	mi = m.G1
	if mi == 1 {
		d = N
		e = x
		f = 22
		goto a
	}
	goto aC
dz:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 20
	lH = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(aK)))
	lJ = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	lK = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	lL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	lM = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	o = lI
	bt = lM
	bu = lJ
	dm = lK
	cg = lL
	goto dA
g:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = aO
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aL
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = aN
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 20
	goto k
dB:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	S = lT
	goto dC
dD:
	lV = *(*int32)(unsafe.Add(a, _consts[68]))
	A = lV
	goto dE
dF:
	m.StepsLeft = b - 1
	lX = Fn10028(m, o)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		aL = o
		aM = A
		aN = cg
		aO = 0
		goto g
	}
	T = lX
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn10995(m, A, T, bt, bu, 2)
	a = m.M
	b = m.StepsLeft
	do = 1
	l0 = m.G1
	if l0 == do {
		aL = o
		aM = A
		aN = T
		aO = do
		goto g
	}
	goto dI
dJ:
	m.StepsLeft = b - 1
	l2 = Fn4464(m, A, 0, 10)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		aL = o
		aM = A
		aN = T
		aO = 2
		goto g
	}
	bv = l2
	goto dK
dL:
	m.StepsLeft = b - 1
	l5 = Fn10028(m, o)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		aL = o
		aM = bv
		aN = T
		aO = 3
		goto g
	}
	ch = l5
	goto dM
dN:
	dp = 1
	m.StepsLeft = b - 1
	Fn10995(m, bv, ch, bt, bu, dp)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == dp {
		aL = ch
		aM = bv
		aN = T
		aO = 4
		goto g
	}
	goto k
	goto k
}
func Fn7492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cw, cx, cy, cz, cA, C, cB, cC, cD, cE, cF, cG, o, X, a6 int32
	var aw, ax, ay, cH, cI, cJ, cK, cL, cM, cN, k, cO, Y, cP, a7, a8 int32
	var a9, az, cQ, ba, aA, cR, cS, cT, cU, cV, aB, cW, cX, cY, L, bb int32
	var bc, cZ, c0, c1, c2, c3, c4, c5, bd, c6, be, c7, Z, aa, c8, bf int32
	var aC, c9, da, p, db, aD, bg, dc, bh, bi, dd, de, df, dg, dh, di int32
	var aE, dj, dk, dl, bj, dm, aF, dn, N, ab, do, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, h, bx, D, ac, c, by, dp, aG int32
	var dq, O, P, bz, bA, aH, l, d, e, bB, bC, bD, bE, bF, E, bG int32
	var bH, bI, bJ, bK, bL, F, G, H, I, aI, ad, ae, f, dr, aJ, ds int32
	var dt, du, dv, dw, aK, dx, dy, dz, Q, bM, bN, dA, dB, dC, dD, dE int32
	var dF, dG, bO, dH, bP, dI, af, ag, dJ, bQ, aL, dK, dL, q, dM, aM int32
	var bR, dN, bS, bT, dO, dP, dQ, dR, dS, dT, aN, dU, dV, dW, bU, bV int32
	var dX, R, dY, ah, dZ, d0, aO, d1, d2, d3, d4, d5, aP, d6, d7, d8 int32
	var S, bW, bX, d9, ea, eb, ec, ed, ee, ef, bY, eg, bZ, eh, ai, aj int32
	var ei, b0, aQ, ej, ek, r, el, aR, b1, em, b2, b3, en, eo, ep, eq int32
	var er, es, aS, et, eu, ev, b4, ew, b5, b6, ak, ex, T, ey, ez, eA int32
	var g, eB, eC, al, b7, am, an, eD, aT, eE, eF, eG, eH, eI, aU, eJ int32
	var eK, eL, U, b8, b9, eM, eN, eO, eP, eQ, eR, eS, ca, eT, cb, eU int32
	var ao, ap, eV, cc, aV, eW, eX, s, eY, aW, cd, eZ, ce, cf, e0, e1 int32
	var e2, e3, e4, e5, aX, e6, e7, e8, cg, e9, aq, fa, fb, fc, aY, fd int32
	var n, t, i, j, fe, ch, aZ, ci, ar, ff, as, cj, ck, cl, a0, at int32
	var fg, a1, fh, fi, fj, fk, fl, a2, fm, fn, fo, V, cm, cn, fp, fq int32
	var fr, fs, ft, fu, fv, co, fw, cp, fx, au, av, fy, cq, a3, fz, fA int32
	var u, fB, a4, cr, fC, cs, ct, fD, fE, fF, fG, fH, fI, a5, fJ, fK int32
	var fL, cu, fM, cv, fN, W, fO, v, w, x, y, z, A, B, fP, fQ int32
	var fR, fS, fT, fU, J, fV, fW, fX int32
	K = 0
	cw = m.G1
	if cw == 2 {
		goto k
	}
	o = l0
	X = l1
	a6 = K
	aw = K
	ax = K
	ay = K
l:
	cH = m.G1
	if cH == 2 {
		goto m
	}
	k = K
n:
	cO = m.G1
	if cO != 0 {
		goto o
	}
	Y = 3
p:
	cP = m.G1
	if cP == 0 {
		goto q
	}
	az = X
r:
	cQ = m.G1
	ba = 0
	if base.B2i32(cQ == ba)|base.B2i32(k == ba) != 0 {
		goto s
	}
	aF = o
t:
	dn = m.G1
	if dn == 0 {
		goto u
	}
	N = aF
	ab = az
v:
	do = m.G1
	if do == 0 {
		goto w
	}
	bs = N
	bt = ab
	bu = Y
	bv = aw
	bw = ax
	h = ay
x:
	bx = bs
	D = bt
	ac = bu
	c = bv
	by = bw
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = m.G1
	if dp != 0 {
		goto z
	}
	aG = base.B2i32(D&1 == 0)
A:
	dq = m.G1
	if dq == 0 {
		goto B
	}
	aI = aG
	ad = D
	ae = ac
	f = by
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	R = ae
E:
	dY = m.G1
	if dY != 0 {
		goto F
	}
	ah = base.B2i32(f+1073741824 < 0)
G:
	dZ = m.G1
	if ah|dZ != 0 {
		goto H
	}
	b6 = 1
	ak = f<<(uint(b6)%32) | b6
I:
	ex = m.G1
	if ex != 0 {
		goto J
	}
	T = 0
K:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	g = R
M:
	eB = m.G1
	if eB == 0 {
		goto N
	}
	am = ak
	an = T
O:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(k == 4) != 0 {
		goto P
	}
	aq = am
Q:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
	aY = g
S:
	fd = m.G1
	if fd == 0 {
		W = aY
		goto d
	}
	n = aq
	t = an
	i = aY
	j = f
b:
	fe = m.G1
	if fe == 0 {
		goto T
	}
	ci = t
	ar = c
U:
	ff = m.G1
	if ff == 0 {
		goto V
	}
	a0 = n
	at = i
W:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(k == 6) != 0 {
		goto X
	}
	cv = a0
Y:
	fN = m.G1
	if fN == 0 {
		goto Z
	}
	W = at
d:
	fO = m.G1
	if fO == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	cC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(C)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o = cB
	X = cG
	a6 = cC
	aw = cD
	ax = cE
	ay = cF
	goto l
a:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = B
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(J))) = v
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = A
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	m.StepsLeft = b
	return 0
m:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	k = cN
	goto n
o:
	Y = a6
	goto p
q:
	switch X {
	case 0:
		W = Y
		goto d
	case 1:
	default:
		N = o
		ab = X
		goto v
	}
	a7 = 0
	a8 = base.B2i32(o+1073741824 < a7)
	if a8 != a7 {
		az = a8
		goto r
	}
	a9 = 1
	m.StepsLeft = b
	return o<<(uint(a9)%32) | a9
s:
	aA = 0
	cR = m.G1
	if cR == 2 {
		goto ab
	}
	L = o
	bb = aA
	bc = aA
ac:
	cZ = m.G1
	if cZ == 2 {
		goto ad
	}
	bd = aA
ae:
	c6 = m.G1
	if c6 == 0 {
		goto af
	}
	Z = bb
	aa = bc
ag:
	c8 = m.G1
	bf = 0
	if base.B2i32(c8 == bf)|base.B2i32(bd == bf) != 0 {
		goto ah
	}
	p = Z
ai:
	db = m.G1
	if db == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dm = m.G1
	if dm == 1 {
		v = o
		w = az
		x = Y
		y = aw
		z = ax
		A = ay
		B = 0
		goto a
	}
	aF = bj
	goto t
ab:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aB)))
	cX = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	L = cW
	bb = cX
	bc = cY
	goto ac
ak:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = L
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aa
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	bj = 0
	goto e
ad:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bd = c5
	goto ae
af:
	be = L >> 31
	c7 = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = c7
	aa = be ^ L - be
	goto ag
ah:
	aC = 1
	m.StepsLeft = b - 1
	c9 = Fn4236(m, Z, aC, aC)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == aC {
		goto ak
	}
	p = c9
	goto ai
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD&16384 != 0 {
		goto al
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aa
	bh = aD
	bi = 1
am:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = bi
	if L < 0 {
		goto an
	}
ao:
	bj = p
	goto e
al:
	bg = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	bh = bg
	bi = aa
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(p))) = bh & -8193
	goto ao
u:
	m.StepsLeft = b
	return aF
w:
	bk = N >> 31
	bl = bk ^ N - bk
	bm = 1
	bn = ab & bm
	if bn != 0 {
		goto ap
	}
	bo = bm
aq:
	bp = 0
	bq = base.B2i32(bp <= N)
	br = base.B2i32(bn == bp)
	bs = bq
	bt = ab & -2
	bu = bl
	bv = bo
	bw = br
	h = bq | br
	goto x
ap:
	bo = bl
	goto aq
z:
	aG = bx
	goto A
B:
	if aG == 0 {
		goto ar
	}
	O = D
	P = ac
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(uint32(P+32768) <= 65535)
	if bz == 0 {
		goto at
	}
	bA = P * P
	aH = int32(uint32(O) >> 1)
	if O&2 == 0 {
		O = aH
		P = bA
		goto as
	}
	l = aH
	d = bA
	e = aH
au:
	bB = d + 1
	switch bB {
	case 0:
		goto av
	case 1:
		n = bB
		t = l
		i = d
		j = e
		goto b
	default:
	}
	if 0 < d {
		goto aw
	}
	bF = 0
	E = bF - d
	if bF < c {
		goto ax
	}
	bI = base.I32_div_u_s(int32(1073741823), E)
	bJ = base.B2i32(c < 0-bI)
	if c < 0-bI {
		F = bJ
		G = E
		H = d
		I = e
		goto c
	}
	n = bJ
	t = E
	i = d
	j = e
	goto b
c:
	aI = F
	ad = G
	ae = H
	f = I
	goto C
ar:
	l = D
	d = ac
	e = D
	goto au
at:
	F = bz
	G = O
	H = P
	I = O
	goto c
av:
	bC = base.B2i32(-1073741823 <= c)
	if -1073741823 <= c {
		n = bC
		t = l
		i = d
		j = e
		goto b
	}
	F = bC
	G = l
	H = -1
	I = e
	goto c
ay:
	bK = base.I32_div_u_s(int32(1073741824), d)
	bL = base.B2i32(0-bK <= c)
	if 0-bK <= c {
		n = bL
		t = l
		i = d
		j = e
		goto b
	}
	F = bL
	G = l
	H = d
	I = e
	goto c
aw:
	if c <= 0 {
		goto ay
	}
	bD = base.I32_div_u_s(int32(1073741823), d)
	bE = base.B2i32(uint32(c) <= uint32(bD))
	if uint32(c) <= uint32(bD) {
		n = bE
		t = l
		i = d
		j = e
		goto b
	}
	F = bE
	G = l
	H = d
	I = e
	goto c
ax:
	bG = base.I32_div_u_s(int32(1073741824), E)
	bH = base.B2i32(uint32(c) <= uint32(bG))
	if uint32(c) <= uint32(bG) {
		n = bH
		t = E
		i = d
		j = e
		goto b
	}
	F = bH
	G = E
	H = d
	I = e
	goto c
D:
	aJ = 0
	ds = m.G1
	if ds == 2 {
		goto az
	}
	Q = ae
	bM = aJ
	bN = aJ
aA:
	dA = m.G1
	if dA == 2 {
		goto aB
	}
	bO = aJ
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	af = bM
	ag = bN
aE:
	dJ = m.G1
	bQ = 0
	if base.B2i32(dJ == bQ)|base.B2i32(bO == bQ) != 0 {
		goto aF
	}
	q = af
aG:
	dM = m.G1
	if dM == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = 1
	dX = m.G1
	if dX == bV {
		v = aI
		w = ad
		x = ae
		y = c
		z = f
		A = h
		B = bV
		goto a
	}
	R = bU
	goto E
az:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aK)))
	dy = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	Q = dx
	bM = dy
	bN = dz
	goto aA
aI:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = Q
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = ag
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 12
	bU = 0
	goto f
aB:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bO = dG
	goto aC
aD:
	bP = Q >> 31
	dI = *(*int32)(unsafe.Add(a, _consts[13]))
	af = dI
	ag = bP ^ Q - bP
	goto aE
aF:
	aL = 1
	m.StepsLeft = b - 1
	dK = Fn4236(m, af, aL, aL)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == aL {
		goto aI
	}
	q = dK
	goto aG
aH:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if aM&16384 != 0 {
		goto aJ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ag
	bS = aM
	bT = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bT
	if Q < 0 {
		goto aL
	}
aM:
	bU = q
	goto f
aJ:
	bR = aM&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	bS = bR
	bT = ag
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(q))) = bS & -8193
	goto aM
F:
	ah = aI
	goto G
H:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(k == 2) != 0 {
		goto aN
	}
	b5 = ah
aO:
	ak = b5
	goto I
aN:
	aO = 0
	d1 = m.G1
	if d1 == 2 {
		goto aP
	}
	S = f
	bW = aO
	bX = aO
aQ:
	d9 = m.G1
	if d9 == 2 {
		goto aR
	}
	bY = aO
aS:
	eg = m.G1
	if eg == 0 {
		goto aT
	}
	ai = bW
	aj = bX
aU:
	ei = m.G1
	b0 = 0
	if base.B2i32(ei == b0)|base.B2i32(bY == b0) != 0 {
		goto aV
	}
	r = ai
aW:
	el = m.G1
	if el == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ew = m.G1
	if ew == 1 {
		v = ah
		w = ad
		x = R
		y = c
		z = f
		A = h
		B = 2
		goto a
	}
	b5 = b4
	goto aO
aP:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 12
	d5 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	S = d6
	bW = d7
	bX = d8
	goto aQ
aY:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = S
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aj
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	b4 = 0
	goto g
aR:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bY = ef
	goto aS
aT:
	bZ = S >> 31
	eh = *(*int32)(unsafe.Add(a, _consts[13]))
	ai = eh
	aj = bZ ^ S - bZ
	goto aU
aV:
	aQ = 1
	m.StepsLeft = b - 1
	ej = Fn4236(m, ai, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == aQ {
		goto aY
	}
	r = ej
	goto aW
aX:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if aR&16384 != 0 {
		goto aZ
	}
	em = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aj
	b2 = aR
	b3 = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = b3
	if S < 0 {
		goto a1
	}
a2:
	b4 = r
	goto g
aZ:
	b1 = aR&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	b2 = b1
	b3 = aj
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(r))) = b2 & -8193
	goto a2
J:
	T = ad
	goto K
L:
	m.StepsLeft = b - 1
	ez = Fn4331(m, R, ak)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		v = ak
		w = T
		x = R
		y = c
		z = f
		A = h
		B = 3
		goto a
	}
	g = ez
	goto M
N:
	if g == 0 {
		al = T
		goto h
	}
	if g&3 != 0 {
		al = T
		goto h
	}
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	al = base.B2i32(eC&31 == 4)
h:
	if al != 0 {
		W = g
		goto d
	}
	if c == 1 {
		W = g
		goto d
	}
	if h != 0 {
		goto a3
	}
	b7 = 0 - c
a4:
	am = b7
	an = al
	goto O
a3:
	b7 = c
	goto a4
P:
	aT = 0
	eE = m.G1
	if eE == 2 {
		goto a5
	}
	U = am
	b8 = aT
	b9 = aT
a6:
	eM = m.G1
	if eM == 2 {
		goto a7
	}
	ca = aT
a8:
	eT = m.G1
	if eT == 0 {
		goto a9
	}
	ao = b8
	ap = b9
ba:
	eV = m.G1
	cc = 0
	if base.B2i32(eV == cc)|base.B2i32(ca == cc) != 0 {
		goto bb
	}
	s = ao
bc:
	eY = m.G1
	if eY == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e9 = m.G1
	if e9 == 1 {
		v = am
		w = an
		x = g
		y = c
		z = f
		A = h
		B = 4
		goto a
	}
	aq = cg
	goto Q
a5:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 12
	eI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	eK = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	U = eJ
	b8 = eK
	b9 = eL
	goto a6
be:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = U
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ap
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	cg = 0
	goto i
a7:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	ca = eS
	goto a8
a9:
	cb = U >> 31
	eU = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = eU
	ap = cb ^ U - cb
	goto ba
bb:
	aV = 1
	m.StepsLeft = b - 1
	eW = Fn4236(m, ao, aV, aV)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == aV {
		goto be
	}
	s = eW
	goto bc
bd:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if aW&16384 != 0 {
		goto bf
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ap
	ce = aW
	cf = 1
bg:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = cf
	if U < 0 {
		goto bh
	}
bi:
	cg = s
	goto i
bf:
	cd = aW&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	ce = cd
	cf = ap
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(s))) = ce & -8193
	goto bi
R:
	m.StepsLeft = b - 1
	fb = Fn4316(m, aq, g)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		v = aq
		w = an
		x = g
		y = c
		z = f
		A = h
		B = 5
		goto a
	}
	aY = fb
	goto S
T:
	ch = i * c
	aZ = j - 1
	if aZ != 0 {
		bx = n
		D = aZ
		ac = i
		c = ch
		by = j
		goto y
	}
	ci = aZ
	ar = ch
	goto U
V:
	if h != 0 {
		goto bj
	}
	as = 0 - ar
bk:
	cj = 0
	ck = base.B2i32(as+1073741824 < cj)
	if ck == cj {
		goto bl
	}
	a0 = ck
	at = as
	goto W
bj:
	as = ar
	goto bk
bl:
	cl = 1
	m.StepsLeft = b
	return as<<(uint(cl)%32) | cl
X:
	a1 = 0
	fh = m.G1
	if fh == 2 {
		goto bm
	}
	V = at
	cm = a1
	cn = a1
bn:
	fp = m.G1
	if fp == 2 {
		goto bo
	}
	co = a1
bp:
	fw = m.G1
	if fw == 0 {
		goto bq
	}
	au = cm
	av = cn
br:
	fy = m.G1
	cq = 0
	if base.B2i32(fy == cq)|base.B2i32(co == cq) != 0 {
		goto bs
	}
	u = au
bt:
	fB = m.G1
	if fB == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fM = m.G1
	if fM == 1 {
		v = a0
		w = ci
		x = at
		y = ar
		z = j
		A = h
		B = 6
		goto a
	}
	cv = cu
	goto Y
bm:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	fn = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	V = fm
	cm = fn
	cn = fo
	goto bn
bv:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = av
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 12
	cu = 0
	goto j
bo:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	co = fv
	goto bp
bq:
	cp = V >> 31
	fx = *(*int32)(unsafe.Add(a, _consts[13]))
	au = fx
	av = cp ^ V - cp
	goto br
bs:
	a3 = 1
	m.StepsLeft = b - 1
	fz = Fn4236(m, au, a3, a3)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == a3 {
		goto bv
	}
	u = fz
	goto bt
bu:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a4&16384 != 0 {
		goto bw
	}
	fC = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = av
	cs = a4
	ct = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = ct
	if V < 0 {
		goto by
	}
bz:
	cu = u
	goto j
bw:
	cr = a4&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	cs = cr
	ct = av
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(u))) = cs & -8193
	goto bz
Z:
	m.StepsLeft = b
	return cv
aa:
	m.StepsLeft = b
	return W
}
func Fn7989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, Y, Z, aa, ab, ac, l, ad, ae, af, ag, ah, h, t, d, u int32
	var E, ai, aj, ak, al, am, an, ao, j, ap, H, aq, v, k, ar, I int32
	var J, as, at, i, au, w, av, aw, x, ax, F, ay, y, az, aA, aB int32
	var g, aC, K, L, aD, aE, b, N, O, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, P, aN, z, A, aO, aP, aQ, e, aR, G, Q, R, aS, aT, aU int32
	var B, C, aV, S, aW, aX, f, aY, T, U, aZ, a0, n, o, p, q int32
	var r, a1, a2, a3, a4, a5, a6, s, a7, a8, a9 int32
	var V, ba, bb, bc, bd, be, bf, W, bg, bh, X, bi, bj int64
	D = 0
	Y = m.G1
	if Y == 2 {
		goto b
	}
	h = l0
	t = l1
	d = l2
	u = D
	E = D
c:
	ai = m.G1
	if ai == 2 {
		goto d
	}
	j = D
e:
	ap = m.G1
	if ap == 0 {
		goto f
	}
	v = t
	k = E
g:
	ar = m.G1
	I = 0
	if base.B2i32(ar == I)|base.B2i32(j == I) != 0 {
		goto h
	}
	i = u
i:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(j == 1) != 0 {
		goto j
	}
	x = v
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	y = x
m:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(j == 2) != 0 {
		goto n
	}
	g = y
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	b = g
	N = i
	O = k
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	z = N
	A = O
s:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 3) != 0 {
		goto t
	}
	e = z
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	B = h
	C = b
w:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(j == 4) != 0 {
		goto x
	}
	f = C
y:
	aY = m.G1
	if aY == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = ad
	t = ah
	d = ae
	u = af
	E = ag
	goto c
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = r
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = c
	return 0
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	j = ao
	goto e
f:
	if t != 0 {
		b = t
		N = u
		O = E
		goto q
	}
	H = h + 156
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	v = H
	k = aq
	goto g
h:
	J = 1
	m.StepsLeft = c - 1
	as = Fn5677(m, J, 16)
	a = m.M
	c = m.StepsLeft
	at = m.G1
	if at == J {
		n = h
		o = v
		p = u
		q = k
		r = 0
		goto a
	}
	i = as
	goto i
j:
	w = 1
	m.StepsLeft = c - 1
	av = Fn5677(m, w, w)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == w {
		n = h
		o = v
		p = i
		q = k
		r = w
		goto a
	}
	x = av
	goto k
l:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	ay = *(*int32)(unsafe.Add(a, uint32(h+204)))
	y = ay
	goto m
n:
	m.StepsLeft = c - 1
	aA = Fn7443(m, y, 65, 28, 4)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		n = h
		o = y
		p = i
		q = k
		r = 2
		goto a
	}
	g = aA
	goto o
p:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = V
	*(*int64)(unsafe.Add(a, uint32(g+12))) = V
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 16640
	ba = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = bb
	*(*int32)(unsafe.Add(a, uint32(g+24))) = i
	K = h + 208
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = L
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aD&32767 | aE<<15
	m.StepsLeft = c
	return g
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	switch int32(uint32(aG)>>8)&127 - 63 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	P = h + 204
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	z = aN
	A = P
	goto s
B:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK&-32513 | 16896
	be = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bf
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL&32767 | aM<<15
	m.StepsLeft = c
	return b
A:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH&-32513 | 16640
	bc = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bd
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI&32767 | aJ<<15
	m.StepsLeft = c
	return b
t:
	m.StepsLeft = c - 1
	aP = Fn7443(m, z, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		n = h
		o = b
		p = z
		q = A
		r = 3
		goto a
	}
	e = aP
	goto u
v:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = W
	*(*int64)(unsafe.Add(a, uint32(e+12))) = W
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	bg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = bh
	G = h + 208
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + R
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e+28))) = R
	*(*int32)(unsafe.Add(a, uint32(e+24))) = b
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+20))) = Q
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aT&32767 | aS<<15
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	B = G
	C = aU
	goto w
x:
	S = 4
	m.StepsLeft = c - 1
	aW = Fn7443(m, C, 66, 36, S)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		n = B
		o = C
		p = e
		q = A
		r = S
		goto a
	}
	f = aW
	goto y
z:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = X
	*(*int64)(unsafe.Add(a, uint32(f+12))) = X
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 16896
	bi = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = bj
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = T + U
	*(*int32)(unsafe.Add(a, uint32(f+32))) = e
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+20))) = T
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ&32767 | a0<<15
	*(*int32)(unsafe.Add(a, uint32(f+28))) = U
	m.StepsLeft = c
	return f
}
func Fn8010(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bj, bk, bl, bm, bn, u, bo, bp, bq, br, bs, bt, h, S, aL int32
	var aM, au, av, bu, bv, bw, bx, by, bz, bA, F, bB, aN, aw, T, bC int32
	var aO, d, e, aP, aQ, aR, bD, aS, aT, g, b, f, bE, aU, p, bF int32
	var bG, bH, aV, U, v, w, G, V, H, W, X, bI, aW, bJ, bK, ax int32
	var Y, aX, ay, bL, q, Z, aY, aZ, bM, az, x, aa, bN, bO, I, ab int32
	var ac, bP, a0, bQ, bR, aA, ad, a1, aB, bS, ae, r, a2, aC, bT, bU int32
	var aD, bV, aE, y, af, ag, bW, ah, aF, aG, aH, bX, bY, ai, s, J int32
	var K, bZ, b0, a3, aI, a4, a5, a6, b1, a7, a8, a9, l, n, i, k int32
	var o, b2, aj, b3, ba, bb, z, t, A, B, C, b4, bc, L, N, O int32
	var P, Q, R, b5, ak, al, aJ, bd, be, bf, b6, b7, aK, b8, b9, ca int32
	var j, cb, cc, bg, bh, am, cd, an, ao, ap, aq, ar, as, at, ce, cf int32
	var cg, ch, ci, cj, D, ck, cl, cm int32
	var bi, cn, co int64
	E = 0
	bj = m.G1
	if bj == 2 {
		goto h
	}
	h = l0
	S = l1
	aL = E
	aM = E
	au = E
	av = E
i:
	bu = m.G1
	if bu == 2 {
		goto j
	}
	F = E
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	aw = aL
	T = aM
m:
	bC = m.G1
	if T != 0 {
		goto n
	}
	aO = 1
o:
	if aO != 0 {
		goto p
	}
	ak = h
	al = S
	aJ = aw
	bd = T
	be = au
	bf = av
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	aK = bd
s:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(F == 3) != 0 {
		goto t
	}
	j = aJ
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	am = al
e:
	cd = m.G1
	if cd == 0 {
		goto w
	}
x:
	m.StepsLeft = c
	return
h:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	br = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+20))
	h = bo
	S = bp
	aL = bq
	aM = br
	au = bt
	av = bs
	goto i
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = at
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(D))) = an
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ar
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	m.StepsLeft = c
	return
j:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	F = bA
	goto k
l:
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	aw = aN
	T = base.B2i32(aN == 0)
	goto m
n:
	aO = bC
	goto o
p:
	d = S
	e = aw
	aP = T
	aQ = au
	aR = av
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bD = m.G1
	if bD == 0 {
		goto z
	}
	g = aP
	b = aQ
	f = aR
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	V = d
	H = e
	W = g
	X = f
C:
	bI = m.G1
	aW = 0
	if base.B2i32(bI == aW)|base.B2i32(F == aW) != 0 {
		goto D
	}
E:
	bK = m.G1
	if bK == 0 {
		l = V
		n = H
		i = W
		k = b
		o = X
		goto a
	}
	ax = V
	Y = H
	aX = W
	ay = X
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	q = ax
	Z = Y
	aY = aX
	aZ = ay
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	I = Z
	ab = aY
	ac = aZ
J:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(F == 1) != 0 {
		goto K
	}
L:
	bR = m.G1
	if bR == 0 {
		l = q
		n = I
		i = ab
		k = b
		o = ac
		goto a
	}
	aA = q
	ad = I
	a1 = ab
	aB = ac
M:
	bS = m.G1
	if bS == 0 {
		goto N
	}
	ae = aA
	r = ad
	a2 = a1
	aC = aB
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	aD = a2
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	ah = r
	aF = aD
	aG = b
	aH = aC
S:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(F == 2) != 0 {
		goto T
	}
U:
	ai = ah
	s = aF
	J = aG
	K = aH
f:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	a3 = ae
	aI = ai
	a4 = s
	a5 = J
	a6 = K
W:
	b1 = m.G1
	if b1 == 0 {
		goto X
	}
	a8 = a3
	a9 = a4
Y:
	l = a8
	n = aI
	i = a9
	k = a5
	o = a6
a:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	ba = l
	bb = n
aa:
	z = ba
	t = bb
	A = i
	B = k
	C = o
c:
	b4 = m.G1
	if t != 0 {
		goto ab
	}
	bc = 1
ac:
	if bc == 0 {
		d = z
		e = t
		aP = A
		aQ = B
		aR = C
		goto y
	}
	L = h
	N = z
	O = t
	P = A
	Q = B
	R = C
d:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
	ak = L
	al = N
	aJ = O
	bd = P
	be = Q
	bf = R
	goto q
z:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = int32(uint32(aS)>>8) & 127
	g = aT
	b = aS & 128
	f = aT - 1
	goto A
B:
	switch f {
	case 0:
		a3 = d
		aI = e
		a4 = g
		a5 = b
		a6 = f
		goto W
	case 1, 2:
		goto ae
	case 3:
		ax = d
		Y = e
		aX = g
		ay = f
		goto F
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 19:
		L = h
		N = d
		O = e
		P = g
		Q = b
		R = f
		goto d
	case 6:
		q = d
		Z = e
		aY = g
		aZ = f
		goto H
	case 17:
		goto af
	case 18:
		ae = d
		r = e
		a2 = g
		aC = f
		goto O
	case 20:
		aA = d
		ad = e
		a1 = g
		aB = f
		goto M
	default:
	}
	aU = base.B2i32(g != 95)
	if g != 95 {
		L = aU
		N = d
		O = e
		P = g
		Q = b
		R = f
		goto d
	}
	if b != 0 {
		L = aU
		N = d
		O = e
		P = g
		Q = b
		R = f
		goto d
	}
	am = d
	goto e
ae:
	U = e + 32
	v = *(*int32)(unsafe.Add(a, uint32(U)))
	w = e + 28
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if G == 0 {
		goto ag
	}
	if v == 0 {
		goto ah
	}
	V = v
	H = w
	W = U
	X = G
	goto C
af:
	p = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	bF = base.B2i32(b == 0)
	if b == 0 {
		z = d
		t = p
		A = bF
		B = b
		C = f
		goto c
	}
	bG = base.B2i32(p == 0)
	if p == 0 {
		z = d
		t = p
		A = bG
		B = b
		C = f
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = bH | 128
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	z = d
	t = p
	A = aV
	B = b
	C = f
	goto c
ag:
	if v != 0 {
		l = v
		n = w
		i = U
		k = b
		o = G
		goto a
	}
	L = h
	N = v
	O = w
	P = U
	Q = b
	R = G
	goto d
ah:
	l = v
	n = w
	i = w
	k = b
	o = G
	goto a
D:
	m.StepsLeft = c - 1
	Fn8010(m, h, H)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		an = h
		ao = V
		ap = H
		aq = W
		ar = b
		as = X
		at = 0
		goto b
	}
	goto E
G:
	l = ax
	n = Y
	i = Y + 28
	k = b
	o = ay
	goto a
I:
	az = Z + 32
	x = *(*int32)(unsafe.Add(a, uint32(az)))
	aa = Z + 28
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bN == 0 {
		goto ai
	}
	if x == 0 {
		goto aj
	}
	I = aa
	ab = az
	ac = x
	goto J
ai:
	bO = base.B2i32(x == 0)
	if x == 0 {
		am = q
		goto e
	}
	l = q
	n = bO
	i = az
	k = b
	o = x
	goto a
aj:
	l = q
	n = aa
	i = aa
	k = b
	o = x
	goto a
K:
	m.StepsLeft = c - 1
	Fn8010(m, h, I)
	a = m.M
	c = m.StepsLeft
	a0 = 1
	bQ = m.G1
	if bQ == a0 {
		an = h
		ao = q
		ap = I
		aq = ab
		ar = b
		as = ac
		at = a0
		goto b
	}
	goto L
N:
	l = aA
	n = ad
	i = ad + 24
	k = b
	o = aB
	goto a
P:
	bU = *(*int32)(unsafe.Add(a, uint32(r+32)))
	aD = base.B2i32(bU == 0)
	goto Q
R:
	if aD == 0 {
		goto ak
	}
	aE = r + 28
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	af = r + 24
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		goto al
	}
	if y == 0 {
		goto am
	}
	ah = af
	aF = aE
	aG = y
	aH = ag
	goto S
ak:
	ai = r
	s = r + 28
	J = b
	K = aC
	goto f
al:
	bW = base.B2i32(y == 0)
	if y == 0 {
		am = ae
		goto e
	}
	ai = bW
	s = aE
	J = y
	K = ag
	goto f
am:
	ai = af
	s = af
	J = y
	K = ag
	goto f
T:
	m.StepsLeft = c - 1
	Fn8010(m, h, ah)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		an = h
		ao = ae
		ap = ah
		aq = aF
		ar = aG
		as = aH
		at = 2
		goto b
	}
	goto U
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	z = s
	t = b0
	A = s
	B = J
	C = K
	goto c
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	a8 = a7
	a9 = a7 + 24
	goto Y
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto g
	}
	if aj == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = b3 | 128
g:
	ba = i
	bb = aj
	goto aa
ab:
	bc = b4
	goto ac
ad:
	m.StepsLeft = c
	return
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(ak+204)))
	aK = b7
	goto s
t:
	m.StepsLeft = c - 1
	b9 = Fn7443(m, aK, 95, 24, 4)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		an = ak
		ao = al
		ap = aJ
		aq = aK
		ar = be
		as = bf
		at = 3
		goto b
	}
	j = b9
	goto u
v:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = bi
	*(*int64)(unsafe.Add(a, uint32(j+12))) = bi
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 24320
	cn = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = cn
	co = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = co
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cc & 32767
	*(*int32)(unsafe.Add(a, uint32(al))) = j
	bg = ak + 208
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = bh
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh + 1
	m.StepsLeft = c
	return
w:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	goto x
}
func Fn8286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cP, cQ, cR, cS, cT, o, cU, cV, cW, cX, cY, cZ, c0, c1, al int32
	var k, E, a3, am, an, r, a4, c2, c3, c4, c5, c6, c7, c8, d, c9 int32
	var da, F, db, G, c, ao, dc, a5, ap, dd, de, df, dg, dh, a6, di int32
	var dj, H, a7, dk, dl, dm, dn, do, dp, dq, a8, dr, a9, s, ba, ds int32
	var dt, du, bb, dv, dw, aq, dx, bc, dy, dz, dA, dB, dC, dD, dE, bd int32
	var dF, dG, dH, be, dI, bf, dJ, bg, dK, bh, bi, I, t, w, dL, bj int32
	var dM, dN, bk, dO, bl, J, dP, bm, bn, dQ, dR, ar, dS, K, dT, dU int32
	var L, dV, as, dW, dX, dY, dZ, d0, bo, d1, d2, x, bp, d3, d4, d5 int32
	var d6, d7, d8, d9, at, ea, bq, br, eb, bs, A, bt, ec, bu, ed, ee int32
	var ef, N, eg, bv, bw, eh, ei, au, ej, bx, ek, el, by, bz, em, en int32
	var eo, ep, eq, er, bA, es, et, eu, bB, ev, bC, ew, O, bD, ex, ey int32
	var P, bE, bF, ez, bG, bH, p, Q, n, l, eA, R, eB, av, eC, eD int32
	var eE, eF, eG, bI, eH, eI, S, bJ, eJ, eK, eL, eM, eN, eO, eP, bK int32
	var eQ, bL, u, bM, eR, eS, eT, bN, eU, eV, aw, eW, bO, eX, eY, eZ int32
	var e0, e1, e2, e3, bP, e4, e5, e6, bQ, e7, bR, e8, e9, bS, fa, bT int32
	var bU, B, T, bV, bW, fb, fc, fd, bX, U, fe, bY, bZ, ff, fg, ax int32
	var b0, b1, fh, V, ay, fi, az, fj, fk, fl, fm, fn, b2, fo, fp, y int32
	var b3, fq, fr, fs, ft, fu, fv, fw, aA, fx, b4, b5, fy, b6, C, b7 int32
	var fz, b8, fA, fB, fC, W, fD, b9, ca, fE, fF, aB, fG, cb, fH, fI int32
	var cc, cd, fJ, fK, fL, fM, fN, fO, ce, fP, fQ, fR, cf, fS, cg, fT int32
	var fU, ch, aC, z, fV, aD, X, aE, aF, aG, Y, ci, Z, aa, cj, ck int32
	var cl, aH, fW, cm, fX, fY, fZ, f0, f1, cn, f2, f3, ab, co, f4, f5 int32
	var f6, f7, f8, f9, ga, cp, gb, gc, ac, ad, gd, cq, ge, gf, cr, gg int32
	var gh, gi, gj, gk, gl, gm, cs, gn, gp, gq, ct, gr, D, gs, cu, aI int32
	var gt, gu, gv, cv, gw, aJ, aK, aL, ae, aM, gx, aN, gy, gz, gA, gB int32
	var gC, aO, gD, gE, gF, af, cw, cx, gG, gH, gI, gJ, gK, gL, gM, aP int32
	var gN, gO, cy, gP, ag, aQ, gQ, cz, gR, gS, aR, gT, gU, gV, cA, gW int32
	var gX, cB, cC, gY, gZ, g0, g1, g2, g3, aS, g4, g5, g6, g7, g8, cD int32
	var aT, aU, ah, aV, g9, ha, ai, hb, hc, hd, cE, aW, cF, cG, cH, he int32
	var aX, hf, hg, hh, hi, hj, aY, hk, hl, hm, aj, cI, cJ, hn, ho, hp int32
	var hq, hr, hs, ht, aZ, hu, hv, cK, hw, ak, a0, hx, cL, hy, hz, a1 int32
	var hA, hB, hC, cM, hD, hE, cN, cO, hF, hG, hH, hI, hJ, hK, a2, hL int32
	var hM, hN, hO, hP, e, f, g, h, i, j, hQ, hR, hS, hT, hU, hV int32
	var q, hW, hX, hY int32
	v = 0
	cP = m.G1
	if cP == 2 {
		goto r
	}
	al = l0
	k = l1
	E = l2
	a3 = v
	am = v
	an = v
	r = v
	a4 = v
s:
	c2 = m.G1
	if c2 == 2 {
		goto t
	}
	d = v
u:
	c9 = m.G1
	if c9 == 0 {
		goto v
	}
	G = al
	c = a3
	ao = a4
w:
	dc = m.G1
	a5 = 0
	if base.B2i32(dc == a5)|base.B2i32(d == a5) != 0 {
		goto x
	}
	bf = G
y:
	dJ = m.G1
	if dJ == 0 {
		goto z
	}
	I = bf
	t = am
	w = an
A:
	dL = m.G1
	if t != 0 {
		goto B
	}
	bj = 1
C:
	if bj != 0 {
		goto D
	}
	J = I
E:
	dP = m.G1
	if dP == 0 {
		goto F
	}
	K = J
G:
	dT = m.G1
	if dT == 0 {
		goto H
	}
	L = K
I:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	bC = L
K:
	ew = m.G1
	if ew == 0 {
		goto L
	}
	p = bC
	Q = t
	n = w
	l = r
M:
	eA = m.G1
	if eA == 0 {
		goto N
	}
	R = k
O:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 3) != 0 {
		goto P
	}
	bR = R
Q:
	e8 = m.G1
	e9 = m.G1
	if e9 != 0 {
		goto R
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = 127
	bU = int32(uint32(fa)>>22) & bT
	B = bS
	T = bU
	bV = base.B2i32(bU != bT)
S:
	if bV != 0 {
		goto T
	}
	bW = 1
U:
	if bW != 0 {
		goto V
	}
	U = T
W:
	fe = m.G1
	if fe == 0 {
		goto X
	}
	V = B
	ay = U
Y:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 5) != 0 {
		goto Z
	}
	cg = V
aa:
	fT = m.G1
	if fT == 0 {
		goto ab
	}
	ch = ay
ac:
	aC = cg
	z = ch
ad:
	fV = m.G1
	if fV == 0 {
		goto ae
	}
	aH = p
af:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
	D = aH
ah:
	gs = m.G1
	if gs == 0 {
		goto ai
	}
	aI = aC
aj:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 7) != 0 {
		goto ak
	}
	cv = D
al:
	gw = m.G1
	if gw == 0 {
		goto am
	}
	aJ = cv
	aK = aI
	aL = z
	ae = n
	aM = l
an:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(d == 8) != 0 {
		goto ao
	}
ap:
	g8 = m.G1
	if g8 == 0 {
		goto aq
	}
	cD = aJ
	aT = aK
	aU = aL
	ah = ae
	aV = aM
ar:
	g9 = m.G1
	if g9 == 0 {
		goto as
	}
	ai = cD
at:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(d == 9) != 0 {
		goto au
	}
av:
	hd = m.G1
	if hd == 0 {
		goto aw
	}
	cE = ai
	aW = aT
	cF = aU
	cG = ah
	cH = aV
ax:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(d == 10) != 0 {
		goto ay
	}
az:
	hP = m.G1
	if hP == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 32
	cT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	cV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	al = cU
	k = c1
	E = cV
	a3 = cW
	am = cX
	an = cY
	r = cZ
	a4 = c0
	goto s
a:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = j
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = ao
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 32
	m.StepsLeft = b
	return 0
t:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	d = c8
	goto u
v:
	da = m.G0
	F = da - 16
	m.G0 = F
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = al
	G = F + 8
	c = F
	ao = db
	goto w
x:
	ap = 0
	dd = m.G1
	if dd == 2 {
		goto aB
	}
	H = G
	a7 = ap
aC:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	a8 = ap
aE:
	dr = m.G1
	if dr == 0 {
		goto aF
	}
	s = a7
	ba = ap
aG:
	ds = m.G1
	if ds == 0 {
		goto aH
	}
aI:
	du = m.G1
	bb = 0
	if base.B2i32(du == bb)|base.B2i32(a8 == bb) != 0 {
		goto aJ
	}
	aq = s
aK:
	dx = m.G1
	if dx == 0 {
		goto aL
	}
aM:
	bc = aq
aN:
	dy = m.G1
	if dy == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dI = m.G1
	if dI == 1 {
		e = G
		f = k
		g = am
		h = an
		i = r
		j = 0
		goto a
	}
	bf = be
	goto y
aB:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 8
	dh = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(a6)))
	dj = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	H = di
	a7 = dj
	goto aC
aP:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = H
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = s
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	be = 0
	goto c
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a8 = dq
	goto aE
aF:
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	s = a9
	ba = base.B2i32(a9 == 0)
	goto aG
aH:
	if ba != 0 {
		goto d
	}
	if s&3 != 0 {
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if dt&31 == 5 {
		bc = s
		goto aN
	}
d:
	goto aI
aJ:
	m.StepsLeft = b - 1
	dv = Fn7699(m, s, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aP
	}
	aq = dv
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(H))) = aq
	goto aM
aO:
	be = bc
	goto c
z:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = 127
	bi = int32(uint32(dK)>>22) & bh
	I = bi
	t = base.B2i32(bi != bh)
	w = bg
	goto A
B:
	bj = dL
	goto C
D:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 1) != 0 {
		goto aQ
	}
	bl = I
aR:
	J = bl
	goto E
aQ:
	m.StepsLeft = b - 1
	dN = Fn4623(m, w)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dO = m.G1
	if dO == bk {
		e = I
		f = k
		g = t
		h = w
		i = r
		j = bk
		goto a
	}
	bl = dN
	goto aR
F:
	bm = 0
	if J < bm {
		ar = bm
		goto e
	}
	bn = J & 16777215
	dQ = *(*int32)(unsafe.Add(a, _consts[72]))
	if dQ <= bn {
		ar = 0
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bn<<4)+uint32(_consts[73])))
	ar = dR
e:
	dS = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	K = base.B2i32(2 <= dS)
	goto G
H:
	if K != 0 {
		aJ = K
		aK = k
		aL = t
		ae = w
		aM = r
		goto an
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = dU
	goto I
J:
	as = 0
	dW = m.G1
	if dW == 2 {
		goto aS
	}
	x = L
	bp = as
aT:
	d3 = m.G1
	if d3 == 2 {
		goto aU
	}
	at = as
aV:
	ea = m.G1
	if ea == 0 {
		goto aW
	}
	A = bp
	bt = as
aX:
	ec = m.G1
	if ec == 0 {
		goto aY
	}
	N = x
aZ:
	eg = m.G1
	bv = 0
	if base.B2i32(eg == bv)|base.B2i32(at == bv) != 0 {
		goto a0
	}
a1:
	ei = m.G1
	if ei == 0 {
		goto a2
	}
	au = N
a3:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(at == 1) != 0 {
		goto a4
	}
f:
	el = m.G1
	if el == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ev = m.G1
	if ev == 1 {
		e = L
		f = k
		g = t
		h = w
		i = r
		j = 2
		goto a
	}
	bC = bB
	goto K
aS:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	x = d1
	bp = d2
	goto aT
h:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bz
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = by
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = A
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	bB = 0
	goto g
aU:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	at = d9
	goto aV
aW:
	bq = x + 16
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if br&8192 != 0 {
		goto a6
	}
	bs = bq
a7:
	A = bs
	bt = base.B2i32(12582911 < uint32(br&532676608))
	goto aX
a6:
	eb = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = eb
	goto a7
aY:
	if bt != 0 {
		au = x
		goto a3
	}
	if A != 0 {
		goto a8
	}
a9:
	ef = *(*int32)(unsafe.Add(a, _consts[2]))
	N = ef
	goto aZ
a8:
	bu = 0
	ed = *(*int32)(unsafe.Add(a, uint32(x+12)))
	m.StepsLeft = b - 1
	ee = Fn12736(m, A, bu, ed)
	a = m.M
	b = m.StepsLeft
	if ee == bu {
		goto f
	}
	goto a9
a0:
	bw = 0
	m.StepsLeft = b - 1
	Fn5099(m, N, 25258388, bw)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		by = N
		bz = bw
		goto h
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	Fn9658(m, au)
	a = m.M
	b = m.StepsLeft
	bx = 1
	ek = m.G1
	if ek == bx {
		by = au
		bz = bx
		goto h
	}
	goto f
a5:
	bB = A
	goto g
L:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = O + 16
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if ex&32 != 0 {
		goto ba
	}
	P = bD
bb:
	bE = 61
	m.StepsLeft = b - 1
	bF = Fn12746(m, P, bE)
	a = m.M
	b = m.StepsLeft
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if ez == bE {
		goto bc
	}
	bG = 0
bd:
	if bG != 0 {
		cD = P
		aT = k
		aU = t
		ah = O
		aV = r
		goto ar
	}
	bH = 2
	p = P
	Q = bH
	n = O
	l = base.B2i32(k == bH)
	goto M
ba:
	ey = *(*int32)(unsafe.Add(a, uint32(bD)))
	P = ey
	goto bb
bc:
	bG = bF
	goto bd
N:
	if l != 0 {
		aC = k
		z = Q
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	R = c + 12
	goto O
P:
	av = 0
	eC = m.G1
	if eC == 2 {
		goto be
	}
	S = R
	bJ = av
bf:
	eJ = m.G1
	if eJ == 2 {
		goto bg
	}
	bK = av
bh:
	eQ = m.G1
	if eQ == 0 {
		goto bi
	}
	u = bJ
	bM = av
bj:
	eR = m.G1
	if eR == 0 {
		goto bk
	}
bl:
	eT = m.G1
	bN = 0
	if base.B2i32(eT == bN)|base.B2i32(bK == bN) != 0 {
		goto bm
	}
	aw = u
bn:
	eW = m.G1
	if eW == 0 {
		goto bo
	}
bp:
	bO = aw
bq:
	eX = m.G1
	if eX == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e7 = m.G1
	if e7 == 1 {
		e = p
		f = R
		g = Q
		h = n
		i = l
		j = 3
		goto a
	}
	bR = bQ
	goto Q
be:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 8
	eG = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(bI)))
	eI = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	S = eH
	bJ = eI
	goto bf
bs:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = S
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = u
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	bQ = 0
	goto i
bg:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bK = eP
	goto bh
bi:
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	u = bL
	bM = base.B2i32(bL == 0)
	goto bj
bk:
	if bM != 0 {
		goto j
	}
	if u&3 != 0 {
		goto j
	}
	eS = *(*int32)(unsafe.Add(a, uint32(u)))
	if eS&31 == 5 {
		bO = u
		goto bq
	}
j:
	goto bl
bm:
	m.StepsLeft = b - 1
	eU = Fn7699(m, u, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto bs
	}
	aw = eU
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(S))) = aw
	goto bp
br:
	bQ = bO
	goto i
R:
	B = bR
	T = Q
	bV = l
	goto S
T:
	bW = e8
	goto U
V:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 4) != 0 {
		goto bt
	}
	bX = T
bu:
	U = bX
	goto W
bt:
	m.StepsLeft = b - 1
	fc = Fn4623(m, B)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		e = p
		f = B
		g = T
		h = n
		i = l
		j = 4
		goto a
	}
	bX = fc
	goto bu
X:
	bY = 0
	if U < bY {
		ax = bY
		goto k
	}
	bZ = U & 16777215
	ff = *(*int32)(unsafe.Add(a, _consts[72]))
	if ff <= bZ {
		ax = 0
		goto k
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bZ<<4)+uint32(_consts[73])))
	ax = fg
k:
	b0 = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	b1 = base.B2i32(2 <= b0)
	if 2 <= b0 {
		cE = p
		aW = B
		cF = b1
		cG = n
		cH = l
		goto ax
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = fh
	ay = b1
	goto Y
Z:
	az = 0
	fj = m.G1
	if fj == 2 {
		goto bv
	}
	y = V
	b3 = az
bw:
	fq = m.G1
	if fq == 2 {
		goto bx
	}
	aA = az
by:
	fx = m.G1
	if fx == 0 {
		goto bz
	}
	C = b3
	b7 = az
bA:
	fz = m.G1
	if fz == 0 {
		goto bB
	}
	W = y
bC:
	fD = m.G1
	b9 = 0
	if base.B2i32(fD == b9)|base.B2i32(aA == b9) != 0 {
		goto bD
	}
bE:
	fF = m.G1
	if fF == 0 {
		goto bF
	}
	aB = W
bG:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(aA == 1) != 0 {
		goto bH
	}
l:
	fI = m.G1
	if fI == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fS = m.G1
	if fS == 1 {
		e = p
		f = V
		g = ay
		h = n
		i = l
		j = 5
		goto a
	}
	cg = cf
	goto aa
bv:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 8
	fn = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(b2)))
	fp = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	y = fo
	b3 = fp
	goto bw
n:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = cd
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cc
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = C
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 8
	cf = 0
	goto m
bx:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	aA = fw
	goto by
bz:
	b4 = y + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b5&8192 != 0 {
		goto bJ
	}
	b6 = b4
bK:
	C = b6
	b7 = base.B2i32(12582911 < uint32(b5&532676608))
	goto bA
bJ:
	fy = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = fy
	goto bK
bB:
	if b7 != 0 {
		aB = y
		goto bG
	}
	if C != 0 {
		goto bL
	}
bM:
	fC = *(*int32)(unsafe.Add(a, _consts[2]))
	W = fC
	goto bC
bL:
	b8 = 0
	fA = *(*int32)(unsafe.Add(a, uint32(y+12)))
	m.StepsLeft = b - 1
	fB = Fn12736(m, C, b8, fA)
	a = m.M
	b = m.StepsLeft
	if fB == b8 {
		goto l
	}
	goto bM
bD:
	ca = 0
	m.StepsLeft = b - 1
	Fn5099(m, W, 25258388, ca)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		cc = W
		cd = ca
		goto n
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn9658(m, aB)
	a = m.M
	b = m.StepsLeft
	cb = 1
	fH = m.G1
	if fH == cb {
		cc = aB
		cd = cb
		goto n
	}
	goto l
bI:
	cf = C
	goto m
ab:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = fU
	goto ac
ae:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if X == 0 {
		Z = aD
		aa = X
		goto b
	}
	if aD != X {
		Z = aD
		aa = X
		goto b
	}
	aE = p + 1
	aF = 25318177
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if Y == 0 {
		Z = aG
		aa = Y
		goto b
	}
	ci = 1
	if aG == Y {
		aE = aE + ci
		aF = aF + ci
		goto bN
	}
	Z = aG
	aa = Y
b:
	cj = aa - Z
	if cj == 0 {
		goto bO
	}
	cl = cj
bP:
	aH = cl
	goto af
bO:
	ck = E + 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = z
	cl = ck
	goto bP
ag:
	cm = 0
	fX = m.G1
	if fX == 2 {
		goto bQ
	}
	ab = z
	co = cm
bR:
	f4 = m.G1
	if f4 == 2 {
		goto bS
	}
	cp = cm
bT:
	gb = m.G1
	if gb == 0 {
		goto bU
	}
	ad = co
bV:
	gd = m.G1
	cq = 0
	if base.B2i32(gd == cq)|base.B2i32(cp == cq) != 0 {
		goto bW
	}
	cr = ab
bX:
	gg = m.G1
	if gg == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gr = m.G1
	if gr == 1 {
		e = aH
		f = aC
		g = z
		h = n
		i = l
		j = 6
		goto a
	}
	D = ct
	goto ah
bQ:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 8
	f1 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ab = f2
	co = f3
	goto bR
bZ:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = 0
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ab
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = ad
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 8
	ct = 0
	goto o
bS:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cp = ga
	goto bT
bU:
	gc = m.G0
	ac = gc - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = n
	ad = ac
	goto bV
bW:
	m.StepsLeft = b - 1
	ge = Fn4028(m, 2, ad)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		goto bZ
	}
	cr = ge
	goto bX
bY:
	m.G0 = ad + 16
	ct = cr
	goto o
ai:
	cu = D + 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	aI = cu
	goto aj
ak:
	m.StepsLeft = b - 1
	gu = Fn4046(m, ao, D)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		e = D
		f = aI
		g = z
		h = n
		i = l
		j = 7
		goto a
	}
	cv = gu
	goto al
am:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
ao:
	aN = 0
	gy = m.G1
	if gy == 2 {
		goto b0
	}
	af = ae
	cw = aN
	cx = aN
b1:
	gG = m.G1
	if gG == 2 {
		goto b2
	}
	aP = aN
b3:
	gN = m.G1
	if gN == 0 {
		goto b4
	}
	ag = cw
	aQ = cx
b5:
	gQ = m.G1
	cz = 0
	if base.B2i32(gQ == cz)|base.B2i32(aP == cz) != 0 {
		goto b6
	}
	aR = af
b7:
	gT = m.G1
	if gT == 0 {
		goto b8
	}
b9:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(aP == 1) != 0 {
		goto ca
	}
cb:
	gX = m.G1
	if gX == 0 {
		goto cc
	}
cd:
	g7 = m.G1
	if g7 == 1 {
		e = aJ
		f = aK
		g = aL
		h = ae
		i = aM
		j = 8
		goto a
	}
	goto ap
b0:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 12
	gC = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(aO)))
	gE = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	af = gD
	cw = gF
	cx = gE
	goto b1
p:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cC
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cB
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aQ
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	goto cd
b2:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	aP = gM
	goto b3
b4:
	gO = m.G0
	cy = gO - 16
	m.G0 = cy
	gP = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = cy
	aQ = gP
	goto b5
b6:
	m.StepsLeft = b - 1
	gR = Fn9551(m, af)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		cB = af
		cC = 0
		goto p
	}
	aR = gR
	goto b7
b8:
	gU = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = gU
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn5099(m, aQ, 25206237, ag)
	a = m.M
	b = m.StepsLeft
	cA = 1
	gW = m.G1
	if gW == cA {
		cB = aR
		cC = cA
		goto p
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	ha = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = ha
	goto at
au:
	m.StepsLeft = b - 1
	Fn5099(m, ai, 25388458, c)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		e = ai
		f = aT
		g = aU
		h = ah
		i = aV
		j = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aX = 0
	hf = m.G1
	if hf == 2 {
		goto ce
	}
	aj = aW
	cI = aX
	cJ = aX
cf:
	hn = m.G1
	if hn == 2 {
		goto cg
	}
	aZ = aX
ch:
	hu = m.G1
	if hu == 0 {
		goto ci
	}
	ak = cI
	a0 = cJ
cj:
	hx = m.G1
	cL = 0
	if base.B2i32(hx == cL)|base.B2i32(aZ == cL) != 0 {
		goto ck
	}
	a1 = aj
cl:
	hA = m.G1
	if hA == 0 {
		goto cm
	}
cn:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(aZ == 1) != 0 {
		goto co
	}
cp:
	hE = m.G1
	if hE == 0 {
		goto cq
	}
cr:
	hO = m.G1
	if hO == 1 {
		e = cE
		f = aW
		g = cF
		h = cG
		i = cH
		j = 10
		goto a
	}
	goto az
ce:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 12
	hj = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(aY)))
	hl = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aj = hk
	cI = hm
	cJ = hl
	goto cf
q:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = cO
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cN
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 12
	goto cr
cg:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	aZ = ht
	goto ch
ci:
	hv = m.G0
	cK = hv - 16
	m.G0 = cK
	hw = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = cK
	a0 = hw
	goto cj
ck:
	m.StepsLeft = b - 1
	hy = Fn9551(m, aj)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		cN = aj
		cO = 0
		goto q
	}
	a1 = hy
	goto cl
cm:
	hB = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = hB
	goto cn
co:
	m.StepsLeft = b - 1
	Fn5099(m, a0, 25206237, ak)
	a = m.M
	b = m.StepsLeft
	cM = 1
	hD = m.G1
	if hD == cM {
		cN = a1
		cO = cM
		goto q
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8403(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ay, az, aA, aB, aC, d, aD, aE, aF, aG, aH, aI, aJ, e, c int32
	var C, W, X, Y, Z, aK, aL, aM, aN, aO, aP, aQ, o, aR, aS, aa int32
	var ab, aT, aU, aV, ac, ad, D, p, i, j, aW, aX, q, g, aY, ae int32
	var aZ, a0, k, a1, l, a2, a3, n, af, r, E, ag, ah, ai, aj, a4 int32
	var s, t, ak, al, am, an, ao, ap, u, aq, ar, as, at, au, av, a5 int32
	var a6, a7, v, w, x, a8, aw, a9, ba, bb, y, F, G, H, bc, z int32
	var I, J, K, bd, L, N, A, B, be, ax, bf, bg, O, P, bh, bi int32
	var Q, bj, bk, bl, bm, R, S, T, U, V, bn, bo, bp, bq, br, bs int32
	var f, bt, bu, bv int32
	h = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	e = l0
	c = l1
	C = l2
	W = h
	X = h
	Y = h
	Z = h
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	o = h
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	D = W
	p = X
	i = Y
	j = Z
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	q = D
	g = p
m:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(o == ae) != 0 {
		goto n
	}
	k = i
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	v = q
	w = g
	x = k
b:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	z = e
	I = v
	J = w
	K = x
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	A = z
	B = I
t:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
x:
	O = A
	P = B
d:
	bh = m.G1
	if bh == 0 {
		goto y
	}
	Q = O
z:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
B:
	bl = m.G1
	if bl == 0 {
		goto C
	}
e:
	bm = m.G1
	if bm == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aD
	c = aJ
	C = aE
	W = aF
	X = aG
	Y = aH
	Z = aI
	goto g
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = V
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = j
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
	m.StepsLeft = b
	return
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	o = aQ
	goto i
j:
	aS = m.G0
	aa = aS - 16
	m.G0 = aa
	ab = *(*int32)(unsafe.Add(a, _consts[28]))
	if ab != 0 {
		goto F
	}
G:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	D = ac
	p = base.B2i32(ad == 0)
	i = ad
	j = aa
	goto k
F:
	aT = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+320))) = uint8(aV)
	goto G
l:
	if p != 0 {
		v = D
		w = p
		x = i
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e+4)))
	q = aX
	g = j + 12
	goto m
n:
	m.StepsLeft = b - 1
	aZ = Fn9464(m, i, q, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		R = e
		S = q
		T = g
		U = i
		V = 0
		goto c
	}
	k = aZ
	goto o
p:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		v = l
		w = g
		x = k
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+8))))
	if a3 != 0 {
		v = l
		w = g
		x = k
		goto b
	}
	n = c + 12
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	r = 4
	E = c + 16
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(af+r))) = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	ah = *(*int32)(unsafe.Add(a, uint32(l+68)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	ai = ah + r
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	*(*int32)(unsafe.Add(a, uint32(aj))) = n
	a4 = *(*int32)(unsafe.Add(a, uint32(e+r)))
	*(*int32)(unsafe.Add(a, uint32(c+r))) = a4
	*(*int32)(unsafe.Add(a, uint32(ai))) = n
	s = l + 72
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == s {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	al = 4
	am = *(*int32)(unsafe.Add(a, uint32(t+al)))
	*(*int32)(unsafe.Add(a, uint32(ak+al))) = am
	*(*int32)(unsafe.Add(a, uint32(am))) = ak
	an = t - 8
	if an == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	ao = l + 72
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if s == ap {
		goto a
	}
	u = ap
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = 4
	as = *(*int32)(unsafe.Add(a, uint32(u+ar)))
	*(*int32)(unsafe.Add(a, uint32(aq+ar))) = as
	*(*int32)(unsafe.Add(a, uint32(as))) = aq
	at = u - 8
	if at == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	au = *(*int32)(unsafe.Add(a, uint32(ao)))
	if s != au {
		u = au
		goto H
	}
a:
	av = *(*int32)(unsafe.Add(a, _consts[28]))
	if av != 0 {
		goto I
	}
J:
	goto e
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(av+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+320))) = uint8(a7)
	goto J
q:
	aw = *(*int32)(unsafe.Add(a, _consts[28]))
	if aw != 0 {
		goto K
	}
L:
	y = c + 12
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	G = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F+4))) = H
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = y
	*(*int32)(unsafe.Add(a, uint32(y))) = y
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	z = base.B2i32(bc != 1)
	I = F
	J = H
	K = G
	goto r
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+320))) = uint8(bb)
	goto L
s:
	if z != 0 {
		O = z
		P = I
		goto d
	}
	L = c + 8
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		O = L
		P = N
		goto d
	}
	A = L
	B = N
	goto t
u:
	m.StepsLeft = b - 1
	Fn8392(m, B)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bf = m.G1
	if bf == ax {
		R = A
		S = B
		T = J
		U = K
		V = ax
		goto c
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto x
y:
	m.StepsLeft = b - 1
	Fn5863(m, c, 24)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, _consts[75]))
	Q = bi
	goto z
A:
	m.StepsLeft = b - 1
	Fn5099(m, Q, 25289420, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		R = Q
		S = P
		T = J
		U = K
		V = 2
		goto c
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = j + 16
	goto E
}
func Fn8405(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bA, bB, bC, bD, bE, r, bF, bG, bH, bI, bJ, bK, bL, d, h int32
	var ai, H, aU, aV, I, bM, bN, bO, bP, bQ, bR, bS, f, bT, bU, y int32
	var J, bV, aW, aX, bW, bX, e, bY, K, bZ, g, aY, aZ, aj, a0, a1 int32
	var a2, a3, ak, al, b0, L, c, s, t, b1, b2, b3, am, b4, b5, b6 int32
	var an, N, ao, b7, a4, b8, b9, ap, a5, a6, ca, cb, a7, cc, a8, a9 int32
	var ba, C, z, aq, A, cd, O, ce, bb, cf, cg, ch, P, ci, bc, cj int32
	var D, bd, ar, as, ck, Q, at, au, av, cl, aw, ax, R, S, cm, cn int32
	var co, ay, az, cp, be, bf, aA, bg, bh, cq, bi, aB, aC, aD, aE, aF int32
	var aG, cr, cs, T, ct, cu, cv, bj, U, V, W, B, X, Y, cw, cx int32
	var E, cy, aH, cz, cA, cB, cC, cD, Z, cE, cF, cG, cH, aI, aJ, bk int32
	var aK, cI, cJ, cK, cL, cM, cN, cO, F, cP, cQ, aa, cR, bl, cS, cT int32
	var u, cU, cV, G, cW, bm, cX, cY, bn, cZ, aL, c0, ab, c1, c2, c3 int32
	var c4, c5, c6, ac, ad, ae, c7, c8, c9, da, db, dc, af, dd, de, df int32
	var bo, dg, ag, dh, aM, di, dj, dk, dl, dm, aN, dn, do, dp, v, bp int32
	var bq, dq, dr, ds, dt, du, dv, dw, br, dx, ah, aO, bs, bt, dy, aP int32
	var bu, dz, bv, bw, aQ, aR, dA, bx, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, aS, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, aT, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, by, d4, d5, d6, d7, d8, d9, ea, bz int32
	var eb, ec, ed, ee, ef, eg, eh, i, j, k, l, n, o, p, q, ei int32
	var ej, ek, el, em, en, w, eo, ep, eq int32
	_ = c2
	x = 0
	bA = m.G1
	if bA == 2 {
		goto i
	}
	d = l0
	h = l1
	ai = x
	H = x
	aU = x
	aV = x
	I = x
j:
	bM = m.G1
	if bM == 2 {
		goto k
	}
	f = x
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	y = aU
	J = aV
n:
	bV = m.G1
	aW = 0
	if base.B2i32(bV == aW)|base.B2i32(f == aW) != 0 {
		goto o
	}
	e = ai
p:
	bY = m.G1
	if bY != 0 {
		goto q
	}
	K = base.B2i32(e == 0)
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	L = H
	c = y
	s = K
	t = I
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	an = h
	N = e
	ao = L
v:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	a9 = d
	ba = N
z:
	C = a9
	z = an
	aq = ba
	A = ao
d:
	cd = m.G1
	if cd != 0 {
		goto A
	}
	O = 10
B:
	ce = m.G1
	if t != 0 {
		goto C
	}
	bb = 1
D:
	if bb != 0 {
		goto E
	}
	be = C
	bf = z
	aA = O
	bg = A
	bh = t
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	bi = be
	aB = bf
	aC = aA
	aD = bg
	aE = c
	aF = s
	aG = bh
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	T = bi
J:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	bj = T
	U = aB
	V = aC
	W = aD
	B = aE
	X = aF
	Y = aG
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	E = bj
P:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	ag = V
R:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 7) != 0 {
		goto U
	}
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 28
	bE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = bF
	h = bL
	ai = bG
	H = bH
	aU = bI
	aV = bJ
	I = bK
	goto j
a:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = q
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 28
	m.StepsLeft = b
	return 0
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	f = bS
	goto l
m:
	bU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	y = 0
	J = bU
	goto n
o:
	aX = 0
	m.StepsLeft = b - 1
	bW = Fn8566(m, d, J, aX)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		i = d
		j = h
		k = ai
		l = H
		n = y
		o = J
		p = I
		q = aX
		goto a
	}
	e = bW
	goto p
q:
	K = J
	goto r
s:
	if K != 0 {
		bi = d
		aB = h
		aC = e
		aD = H
		aE = y
		aF = K
		aG = I
		goto H
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == e {
		ak = y
		al = 1
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = 4
	aj = g + aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aY+aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = aY
	a1 = g - 12
	if a1 == 0 {
		ak = y
		al = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = d + 100
	a2 = d + 104
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3
	*(*int32)(unsafe.Add(a, uint32(a3))) = g
	*(*int32)(unsafe.Add(a, uint32(a2))) = g
	ak = a1
	al = 0
e:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	L = g
	c = ak
	s = base.B2i32(b0 != 1)
	t = al
	goto t
u:
	if s != 0 {
		C = d
		z = h
		aq = e
		A = L
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if e != b2 {
		C = d
		z = h
		aq = e
		A = L
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, _consts[28]))
	if am != 0 {
		goto X
	}
Y:
	an = am
	N = b3
	ao = d - -64
	goto v
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(am+28)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b5+320))) = uint8(b6)
	goto Y
w:
	m.StepsLeft = b - 1
	Fn8567(m, d, N)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	b8 = m.G1
	if b8 == a4 {
		i = d
		j = an
		k = N
		l = ao
		n = c
		o = s
		p = t
		q = a4
		goto a
	}
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, _consts[28]))
	a5 = 0
	a6 = base.B2i32(ap == a5)
	if a6 == a5 {
		goto Z
	}
	a8 = a6
aa:
	a9 = a8
	ba = ap
	goto z
Z:
	ca = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	a7 = cb + 320
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(cc)
	a8 = a7
	goto aa
A:
	O = aq
	goto B
C:
	bb = ce
	goto D
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
	P = O
ac:
	ci = m.G1
	if ci == 0 {
		goto ad
	}
	Q = C
	at = z
	au = A
	av = t
ae:
	cl = m.G1
	if cl == 0 {
		goto af
	}
	R = Q
	S = au
ag:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 3) != 0 {
		goto ah
	}
ai:
	co = m.G1
	if co == 0 {
		goto aj
	}
ak:
	ay = R
	az = S
f:
	cp = m.G1
	if cp == 0 {
		goto al
	}
am:
	be = ay
	bf = at
	aA = P
	bg = az
	bh = av
	goto F
ab:
	m.StepsLeft = b - 1
	cg = Fn8455(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		i = C
		j = z
		k = O
		l = A
		n = c
		o = s
		p = t
		q = 2
		goto a
	}
	P = cg
	goto ac
ad:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	cj = base.B2i32(bc == 1)
	if bc == 1 {
		bj = cj
		U = z
		V = P
		W = A
		B = c
		X = s
		Y = t
		goto N
	}
	D = c + 12
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = c + 16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = as
	*(*int32)(unsafe.Add(a, uint32(as))) = bd
	*(*int32)(unsafe.Add(a, uint32(ar))) = D
	*(*int32)(unsafe.Add(a, uint32(D))) = D
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	Q = base.B2i32(ck != 1)
	at = as
	au = D
	av = ar
	goto ae
af:
	if Q != 0 {
		ay = Q
		az = au
		goto f
	}
	aw = c + 8
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		ay = ax
		az = aw
		goto f
	}
	R = ax
	S = aw
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn8392(m, R)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		i = R
		j = at
		k = P
		l = S
		n = c
		o = s
		p = av
		q = 3
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5863(m, c, 24)
	a = m.M
	b = m.StepsLeft
	goto am
G:
	m.StepsLeft = b
	return aA
I:
	cs = *(*int32)(unsafe.Add(a, _consts[75]))
	T = cs
	goto J
K:
	m.StepsLeft = b - 1
	Fn5099(m, T, 25289420, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		i = T
		j = aB
		k = aC
		l = aD
		n = aE
		o = aF
		p = aG
		q = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	E = cx
	goto P
Q:
	aH = 0
	cz = m.G1
	if cz == 2 {
		goto an
	}
	aI = V
	aJ = E
	bk = aH
	aK = aH
ao:
	cI = m.G1
	if cI == 2 {
		goto ap
	}
	F = aH
aq:
	cP = m.G1
	if cP == 0 {
		goto ar
	}
	aa = bk
as:
	cR = m.G1
	bl = 0
	if base.B2i32(cR == bl)|base.B2i32(F == bl) != 0 {
		goto at
	}
	u = aK
au:
	cU = m.G1
	if cU == 0 {
		goto av
	}
	G = aa
aw:
	cW = m.G1
	if G != 0 {
		goto ax
	}
	bm = 1
ay:
	if bm != 0 {
		goto az
	}
	ab = G
aA:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(F == 2) != 0 {
		goto aB
	}
aC:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(F == 3) != 0 {
		goto aD
	}
aE:
	c6 = m.G1
	if c6 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dg = m.G1
	if dg == 1 {
		i = E
		j = U
		k = V
		l = W
		n = B
		o = X
		p = Y
		q = 5
		goto a
	}
	ag = bo
	goto R
an:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	cF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aI = cE
	aJ = cH
	bk = cF
	aK = cG
	goto ao
b:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ae
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aI
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	bo = 0
	goto g
ap:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	F = cO
	goto aq
ar:
	cQ = *(*int32)(unsafe.Add(a, _consts[76]))
	aa = cQ
	goto as
at:
	m.StepsLeft = b - 1
	cS = Fn5145(m, aa, 25345548, 24)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		ac = aa
		ad = aK
		ae = 0
		goto b
	}
	u = cS
	goto au
av:
	cV = *(*int32)(unsafe.Add(a, _consts[77]))
	G = cV
	goto aw
ax:
	bm = cW
	goto ay
az:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(F == 1) != 0 {
		goto aG
	}
	aL = G
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
aJ:
	ab = aL
	goto aA
aG:
	m.StepsLeft = b - 1
	cY = Fn10027(m, 25210062, 7)
	a = m.M
	b = m.StepsLeft
	bn = 1
	cZ = m.G1
	if cZ == bn {
		ac = G
		ad = u
		ae = bn
		goto b
	}
	aL = cY
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[77])) = aL
	goto aJ
aB:
	m.StepsLeft = b - 1
	c2 = Fn10742(m, u, ab, aJ)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		ac = ab
		ad = u
		ae = 2
		goto b
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5295(m, 0, u, aI)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		ac = ab
		ad = u
		ae = 3
		goto b
	}
	goto aE
aF:
	bo = u
	goto g
S:
	aM = 0
	di = m.G1
	if di == 2 {
		goto aK
	}
	v = B
	bp = aM
	bq = aM
aL:
	dq = m.G1
	if dq == 2 {
		goto aM
	}
	br = aM
aN:
	dx = m.G1
	if dx == 0 {
		goto aO
	}
	aP = bp
	bu = bq
aP:
	dz = m.G1
	if dz == 0 {
		goto aQ
	}
	aQ = aP
	aR = bu
aR:
	dA = m.G1
	bx = 0
	if base.B2i32(dA == bx)|base.B2i32(br == bx) != 0 {
		goto aS
	}
aT:
	dC = m.G1
	if dC == 0 {
		goto aU
	}
c:
	dD = m.G1
	if dD == 0 {
		goto aV
	}
h:
	dN = m.G1
	if dN == 1 {
		i = E
		j = U
		k = ag
		l = W
		n = B
		o = X
		p = Y
		q = 6
		goto a
	}
	goto T
aK:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aN)))
	do = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	v = dn
	bp = do
	bq = dp
	goto aL
aW:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = v
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	goto h
aM:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	br = dw
	goto aN
aO:
	ah = v + 12
	aO = *(*int32)(unsafe.Add(a, uint32(ah)))
	bs = v + 16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = aO
	*(*int32)(unsafe.Add(a, uint32(bs))) = ah
	*(*int32)(unsafe.Add(a, uint32(ah))) = ah
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v+21))))
	aP = base.B2i32(dy != 1)
	bu = aO
	goto aP
aQ:
	if aP != 0 {
		goto c
	}
	bv = v + 8
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == 0 {
		goto c
	}
	aQ = bv
	aR = bw
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn8392(m, aR)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aW
	}
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	goto c
aV:
	m.StepsLeft = b - 1
	Fn5863(m, v, 24)
	a = m.M
	b = m.StepsLeft
	goto h
U:
	dP = m.G1
	if dP == 2 {
		goto aX
	}
	aT = ag
aY:
	dW = m.G1
	dX = m.G1
	if dX == 2 {
		goto aZ
	}
	by = 0
a0:
	if base.B2i32(dW == 0)|base.B2i32(by == 0) != 0 {
		goto a1
	}
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
a4:
	eg = m.G1
	if eg == 1 {
		i = E
		j = U
		k = ag
		l = W
		n = B
		o = X
		p = Y
		q = 7
		goto a
	}
	goto V
aX:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	aT = dV
	goto aY
a5:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bz
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aT
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + bz
	goto a4
aZ:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	by = d3
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5297(m, aT, 6, 10)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto a5
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aX, aY, aZ, a0, a1, d, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, Y, E, e, g, Z, at, au, av, aw, ax, ay, az int32
	var aA, bf, bg, bh, bi, bj, bk, bl, l, bm, aa, bn, aB, u, v, A int32
	var ab, ac, h, c, aC, F, B, k, bo, G, bp, aD, bq, H, ad, br int32
	var aE, ae, bs, aF, bt, bu, af, bv, aG, ag, bw, bx, I, by, bz, aH int32
	var bA, w, bB, aI, bC, J, K, bD, aJ, bE, bF, bG, aK, ah, bH, bI int32
	var i, L, bJ, bK, bL, bM, N, bN, bO, bP, O, bQ, P, Q, aL, aM int32
	var aN, bR, ai, aj, ak, al, am, bS, bT, bU, aO, bV, R, S, aP, T int32
	var U, bW, bX, V, bY, bZ, b0, C, b1, b2, W, x, y, D, X, b3 int32
	var b4, aQ, aR, b5, b6, b7, aS, an, b8, aT, aU, ao, z, ap, aq, ar int32
	var b9, ca, as, cb, aV, aW, cc, n, o, p, q, r, s, t, cd, ce int32
	var cf, cg, ch, ci, f, cj, ck, cl int32
	j = 0
	aX = m.G1
	if aX == 2 {
		goto e
	}
	Y = l0
	E = l1
	e = l2
	g = l3
	Z = l4
	at = j
	au = j
	av = j
	aw = j
	ax = j
	ay = j
	az = j
	aA = j
f:
	bf = m.G1
	if bf == 2 {
		goto g
	}
	l = j
h:
	bm = m.G1
	if bm != 0 {
		goto i
	}
	aa = base.B2i32(uint32(e) <= uint32(E))
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	aB = aa
	u = av
	v = aw
	A = ax
	ab = az
	ac = aA
l:
	h = Y
	c = E
	aC = Z
	F = aB
	B = au
	k = ay
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo != 0 {
		goto n
	}
	G = base.B2i32(F == 0)
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	H = G
	ad = F
q:
	br = m.G1
	if H != 0 {
		goto r
	}
	aE = 1
s:
	ae = 0
	bs = m.G1
	if base.B2i32(bs == ae)|base.B2i32(l == ae) != 0 {
		goto t
	}
	aF = ae
u:
	if aF != 0 {
		goto v
	}
	af = ad
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	aG = H
	ag = af
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	I = aG
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	w = B
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	J = I
	K = ag
E:
	bD = m.G1
	if J != 0 {
		goto F
	}
	aJ = 1
G:
	if aJ != 0 {
		goto H
	}
	ah = K
I:
	bH = m.G1
	if bH == 0 {
		goto J
	}
	i = J
	L = ah
K:
	bJ = m.G1
	if bJ == 0 {
		goto L
	}
	N = L
M:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	O = k
O:
	bQ = m.G1
	if bQ == 0 {
		goto P
	}
	ai = h
	aj = c
	ak = N
	al = w
	am = O
Q:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 4) != 0 {
		goto R
	}
	aO = ai
S:
	bV = m.G1
	if bV == 0 {
		goto T
	}
	R = aO
	S = aj
	aP = ak
	T = al
	U = am
U:
	bW = m.G1
	if bW == 0 {
		goto V
	}
	V = aP
W:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(l == 5) != 0 {
		goto X
	}
	C = S
Y:
	b1 = m.G1
	if b1 == 0 {
		goto Z
	}
	W = R
	x = C
	y = V
	D = T
	X = U
b:
	b3 = m.G1
	b4 = m.G1
	if b4 != 0 {
		goto aa
	}
	aQ = base.B2i32(y == D)
ab:
	if aQ != 0 {
		goto ac
	}
	aR = 1
ad:
	if aR != 0 {
		goto ae
	}
	an = y
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	aT = x
	aU = an
ah:
	ao = W
	z = aT
	ap = aU
	aq = D
	ar = X
c:
	b9 = m.G1
	if b9 == 0 {
		goto ai
	}
aj:
	as = z
d:
	cb = m.G1
	if cb != 0 {
		goto ak
	}
	aV = 0
al:
	aW = aV
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 52
	a1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = a2
	E = be
	e = a3
	g = a4
	Z = a5
	at = a6
	au = a7
	av = a8
	aw = a9
	ax = ba
	ay = bb
	az = bc
	aA = bd
	goto f
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = t
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ac
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 52
	m.StepsLeft = b
	return 0
g:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	l = bl
	goto h
i:
	aa = at
	goto j
k:
	if aa != 0 {
		as = E
		goto d
	}
	aB = 0
	u = g + 12
	v = g + 8
	A = g + 20
	ab = Y + 4
	ac = Z + 16
	goto l
n:
	G = aC
	goto o
p:
	if G != 0 {
		aG = G
		ag = F
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	H = base.B2i32(aD == bq)
	ad = aD
	goto q
r:
	aE = br
	goto s
t:
	aF = aE
	goto u
v:
	m.StepsLeft = b - 1
	bt = Fn8988(m, c, e, g)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		n = h
		o = c
		p = H
		q = ad
		r = B
		s = k
		t = 0
		goto a
	}
	af = bt
	goto w
x:
	ao = h
	z = c + af
	ap = 0
	aq = B
	ar = k
	goto c
z:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	I = bx
	goto A
B:
	m.StepsLeft = b - 1
	bz = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, e, g)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bA = m.G1
	if bA == aH {
		n = h
		o = c
		p = I
		q = ag
		r = B
		s = k
		t = aH
		goto a
	}
	w = bz
	goto C
D:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	J = base.B2i32(aI == bC)
	K = aI
	goto E
F:
	aJ = bD
	goto G
H:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 2) != 0 {
		goto ao
	}
	aK = K
ap:
	ah = aK
	goto I
ao:
	m.StepsLeft = b - 1
	bF = Fn8988(m, c, e, g)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		n = h
		o = c
		p = J
		q = K
		r = w
		s = k
		t = 2
		goto a
	}
	aK = bF
	goto ap
J:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	i = c + ah
	L = base.B2i32(w != bI)
	goto K
L:
	if L != 0 {
		R = h
		S = c
		aP = L
		T = w
		U = k
		goto U
	}
	if !(uint32(e) <= uint32(i)) {
		bM = *(*int32)(unsafe.Add(a, uint32(A)))
		N = bM
		goto M
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	W = h
	x = c
	y = bK
	D = bL
	X = k
	goto b
N:
	m.StepsLeft = b - 1
	bO = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, i, e, g)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		n = h
		o = c
		p = i
		q = N
		r = w
		s = k
		t = 3
		goto a
	}
	O = bO
	goto O
P:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	aM = base.B2i32(aL != O)
	if aL != O {
		W = h
		x = c
		y = P
		D = Q
		X = aM
		goto b
	}
	aN = 1
	bR = base.B2i32(P == Q)
	if P == Q {
		aW = aN
		goto am
	}
	ai = bR
	aj = aN
	ak = P
	al = Q
	am = aM
	goto Q
R:
	m.StepsLeft = b - 1
	bT = Fn8988(m, i, e, g)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = ai
		o = aj
		p = i
		q = ak
		r = al
		s = am
		t = 4
		goto a
	}
	aO = bT
	goto S
T:
	m.StepsLeft = b
	return 1
V:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	V = bX
	goto W
X:
	m.StepsLeft = b - 1
	bZ = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, S, e, g)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		n = R
		o = S
		p = i
		q = V
		r = T
		s = U
		t = 5
		goto a
	}
	C = bZ
	goto Y
Z:
	if C == 93 {
		as = C
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ao = R
	z = i
	ap = base.B2i32(b2 == C)
	aq = T
	ar = U
	goto c
aa:
	aQ = i
	goto ab
ac:
	aR = b3
	goto ad
ae:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(l == 6) != 0 {
		goto aq
	}
	aS = y
ar:
	an = aS
	goto af
aq:
	m.StepsLeft = b - 1
	b6 = Fn8988(m, x, e, g)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		n = W
		o = x
		p = i
		q = y
		r = D
		s = X
		t = 6
		goto a
	}
	aS = b6
	goto ar
ag:
	aT = x + an
	aU = 0
	goto ah
ai:
	ca = base.B2i32(uint32(z) < uint32(e))
	if uint32(z) < uint32(e) {
		h = ao
		c = z
		aC = ca
		F = ap
		B = aq
		k = ar
		goto m
	}
	goto aj
ak:
	aV = as
	goto al
an:
	m.StepsLeft = b
	return aW
}
func Fn9281(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, c, aq, t, k int32
	var l, a0, a1, a2, a3, a4, a5, a6, e, a7, u, a8, G, H, v, a9 int32
	var ar, ba, as, bb, bc, bd, at, I, be, au, av, Q, J, n, bf, w int32
	var aw, R, S, T, bg, ax, bh, bi, ay, az, bj, U, aA, bk, aB, bl int32
	var K, d, V, bm, aC, x, y, bn, aD, bo, bp, bq, br, aE, aF, W int32
	var o, p, bs, L, X, Y, bt, bu, bv, aG, bw, bx, q, Z, by, aH int32
	var bz, aI, aJ, bA, bB, N, aK, aL, aa, z, A, bC, O, ab, ac, bD int32
	var bE, bF, ad, bG, bH, P, bI, bJ, ae, af, ag, ah, bK, B, C, D int32
	var E, bL, bM, bN, ai, aj, ak, al, bO, bP, bQ, am, an, ao, ap, bR int32
	var bS, bT, aM, aN, aO, aP, bU, bV, bW, f, g, h, i, j, bX, bY int32
	var bZ, b0, b1, b2, F, b3, b4, b5 int32
	r = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	c = l0
	aq = r
	t = r
	k = r
	l = r
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	e = r
h:
	a7 = m.G1
	if a7 != 0 {
		goto i
	}
	u = base.B2i32(c == 0)
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	H = u
	v = t
l:
	a9 = m.G1
	if v != 0 {
		goto m
	}
	ar = 1
n:
	if ar != 0 {
		goto o
	}
	I = H
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	Q = I
	J = v
	n = l
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	S = Q
	T = k
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	ay = S
	az = T
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	K = ay
	d = J
	V = az
z:
	bm = m.G1
	if bm == 0 {
		goto A
	}
	x = K
	y = V
B:
	bn = m.G1
	if y != 0 {
		goto C
	}
	aD = 1
D:
	if aD != 0 {
		goto E
	}
F:
	br = m.G1
	if br == 0 {
		goto G
	}
	W = x
	o = y
	p = n
H:
	bs = m.G1
	if bs == 0 {
		goto I
	}
	Y = W
J:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	bv = m.G1
	if bv == 0 {
		goto M
	}
	aG = Y
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	aa = aG
	z = o
	A = p
P:
	bC = m.G1
	if bC == 0 {
		goto Q
	}
	ac = aa
R:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	ad = ac
V:
	bG = m.G1
	if bG|A&1 == 0 {
		goto W
	}
	P = d
X:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	ae = ad
	af = P
	ag = z
	ah = A
d:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	B = ae
	C = af
	D = ag
	E = ah
b:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
	ai = B
	aj = C
	ak = D
	al = E
ae:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	bQ = m.G1
	if bQ == 0 {
		goto ah
	}
	am = ai
	an = aj
	ao = ak
	ap = al
ai:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
ak:
	bT = m.G1
	if bT == 0 {
		goto al
	}
	aM = am
	aN = an
	aO = ao
	aP = ap
am:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
ao:
	bW = m.G1
	if bW == 0 {
		goto ap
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
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aV
	aq = aZ
	t = aY
	k = aW
	l = aX
	goto f
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = j
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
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
	e = a6
	goto h
i:
	u = aq
	goto j
k:
	if u != 0 {
		B = u
		C = t
		D = k
		E = l
		goto b
	}
	if c&3 != 0 {
		B = u
		C = t
		D = k
		E = l
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		B = G
		C = t
		D = k
		E = l
		goto b
	}
	H = G
	v = base.B2i32(G&16415 != 16389)
	goto l
m:
	ar = a9
	goto n
o:
	ba = m.G1
	as = 0
	if base.B2i32(ba == as)|base.B2i32(e == as) != 0 {
		goto aq
	}
ar:
	bc = m.G1
	if bc != 0 {
		goto as
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	at = bd
at:
	I = at
	goto p
aq:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = H
		g = v
		h = k
		i = l
		j = 0
		goto a
	}
	goto ar
as:
	at = H
	goto at
q:
	if I&31 != 12 {
		ai = I
		aj = v
		ak = k
		al = l
		goto ae
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	Q = av
	J = av
	n = au
	goto r
s:
	w = Q
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(w == 27874220)
	if w == 27874220 {
		ay = w
		az = aw
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if R != 0 {
		w = R
		goto au
	}
	S = R
	T = aw
	goto t
u:
	m.StepsLeft = b - 1
	Fn5139(m, J, 27874220)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bh = m.G1
	if bh == ax {
		f = S
		g = J
		h = T
		i = n
		j = ax
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	U = c + 20
	aA = n & 1
	if aA != 0 {
		goto av
	}
	bk = *(*int32)(unsafe.Add(a, uint32(U)))
	aB = bk
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	K = base.B2i32(bl == 0)
	d = U
	V = aA
	goto z
av:
	aB = U
	goto aw
A:
	if K != 0 {
		ae = K
		af = d
		ag = V
		ah = n
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aC
	y = base.B2i32(uint32(aC) < 33554432)
	goto B
C:
	aD = bn
	goto D
E:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 2) != 0 {
		goto ax
	}
ay:
	bq = m.G1
	if bq == 0 {
		goto az
	}
	goto F
ax:
	m.StepsLeft = b - 1
	Fn9270(m, c, 4378, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		f = x
		g = d
		h = y
		i = n
		j = 2
		goto a
	}
	goto ay
az:
	m.StepsLeft = b
	return c
G:
	if x&31 != 12 {
		am = x
		an = d
		ao = y
		ap = n
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aF = aE & -2
	W = aF
	o = aF
	p = aE
	goto H
I:
	L = W
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 27874220 {
		aG = L
		goto N
	}
	X = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if X != 0 {
		L = X
		goto aA
	}
	Y = X
	goto J
K:
	m.StepsLeft = b - 1
	Fn5139(m, o, 27874220)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		f = Y
		g = d
		h = o
		i = p
		j = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if p&1 != 0 {
		goto aB
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bx
aC:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(q+12))) = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(Z) < 5 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(q+20)))
	aH = int32(int64(by) + int64(int32(8)<<(uint(Z)%32)))
	if aH == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z<<3)+uint32(_consts[47])))
	aI = bz << 2
	if aI == 0 {
		goto c
	}
	base.MemoryFill(m, aH, int32(0), aI)
c:
	aJ = q + 3
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bB = bA + 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bB)
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554431 < uint32(N) {
		ae = N
		af = d
		ag = o
		ah = p
		goto d
	}
	if N&31 != 12 {
		aM = N
		aN = d
		aO = o
		aP = p
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	aa = aL
	z = aL
	A = aK
	goto P
aB:
	q = d
	goto aC
Q:
	O = aa
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 27874220 {
		ad = O
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if ab != 0 {
		O = ab
		goto aD
	}
	ac = ab
	goto R
S:
	m.StepsLeft = b - 1
	Fn5139(m, z, 27874220)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		f = ac
		g = d
		h = z
		i = A
		j = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bH
	goto X
Y:
	m.StepsLeft = b - 1
	Fn9524(m, P)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = ad
		g = P
		h = z
		i = A
		j = 5
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b
	return c
ab:
	m.StepsLeft = b - 1
	Fn5243(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		f = B
		g = C
		h = D
		i = E
		j = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25185429)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		f = ai
		g = aj
		h = ak
		i = al
		j = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25185429)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = am
		g = an
		h = ao
		i = ap
		j = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn5140(m, c, 25185429)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = aM
		g = aN
		h = aO
		i = aP
		j = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cA, cB, cC, cD, cE, w, cF, cG, cH, cI, cJ, cK, l, d, H int32
	var bb, bc, I, cL, cM, cN, cO, cP, cQ, cR, f, cS, cT, bd, J, e int32
	var cU, cV, K, cW, be, am, cX, cY, cZ, c0, c1, bf, c2, c3, n, A int32
	var c4, c5, c6, c7, c8, c9, da, an, db, ao, dc, dd, bg, bh, bi, de int32
	var df, dg, bj, dh, di, bk, L, dj, bl, dk, bm, dl, r, dm, ap, dn int32
	var bn, bo, x, do, bp, bq, dp, dq, dr, ds, dt, du, br, dv, dw, dx int32
	var aq, dy, o, dz, c, dA, bs, dB, dC, dD, bt, dE, bu, s, dF, bv int32
	var bw, ar, dG, as, dH, dI, dJ, dK, dL, bx, dM, dN, t, by, dO, dP int32
	var dQ, dR, dS, dT, dU, at, dV, dW, bz, u, bA, dX, bB, au, dY, bC int32
	var dZ, d0, av, d1, N, d2, O, d3, d4, bD, d5, bE, bF, d6, bG, bH int32
	var d7, d8, d9, ea, eb, ec, bI, ed, ee, ef, bJ, eg, P, eh, Q, R int32
	var ei, ej, S, y, ek, bK, el, em, B, en, bL, bM, aw, eo, bN, ep int32
	var eq, er, es, et, ax, eu, ev, ew, T, ay, bO, ex, ey, ez, eA, eB int32
	var eC, eD, bP, eE, eF, az, eG, bQ, bR, eH, eI, bS, eJ, eK, eL, eM int32
	var eN, eO, eP, aA, eQ, eR, eS, bT, eT, U, eU, eV, V, eW, aB, eX int32
	var eY, eZ, e0, e1, aC, e2, e3, e4, aD, p, bU, e5, e6, e7, e8, e9 int32
	var fa, fb, aE, fc, fd, aF, bV, W, fe, ff, fg, bW, fh, fi, aG, fj int32
	var X, fk, fl, bX, fm, bY, fn, bZ, b0, fo, fp, fq, fr, fs, ft, aH int32
	var fu, fv, fw, b1, fx, aI, fy, Y, C, q, fz, Z, fA, fB, fC, fD int32
	var fE, fF, b2, fG, fH, aa, aJ, fI, fJ, fK, fL, fM, fN, fO, fP, b3 int32
	var b4, fQ, fR, b5, fS, fT, fU, fV, fW, fX, fY, b6, fZ, f0, f1, b7 int32
	var f2, b8, f3, f4, D, E, f5, f6, aK, f7, f8, f9, ga, gb, aL, gc int32
	var gd, ge, F, b9, ca, gf, gg, gh, gi, gj, gk, gl, cb, gm, cc, gn int32
	var ab, ac, gp, cd, aM, gq, gr, v, gs, aN, ce, gt, cf, cg, gu, gv int32
	var gw, gx, gy, gz, aO, gA, gB, gC, ch, gD, ci, cj, ad, gE, gF, gG int32
	var gH, gI, gJ, aP, gK, gL, gM, ae, aQ, af, gN, gO, gP, gQ, gR, gS int32
	var gT, aR, gU, ck, gV, gW, gX, cl, gY, gZ, cm, g0, g1, g2, g3, g4 int32
	var g5, aS, g6, g7, g8, cn, g9, co, ha, ag, aT, aU, hb, cp, hc, hd int32
	var he, hf, hg, aV, hh, hi, hj, ah, aW, aX, hk, hl, hm, hn, ho, hp int32
	var hq, aY, hr, cq, hs, ht, aZ, hu, cr, hv, hw, cs, ct, hx, hy, hz int32
	var hA, hB, hC, a0, hD, hE, hF, hG, hH, cu, a1, ai, hI, hJ, aj, hK int32
	var hL, hM, ak, a2, a3, a4, hN, cv, hO, hP, hQ, hR, hS, a5, hT, hU int32
	var hV, al, a6, a7, hW, hX, hY, hZ, h0, h1, h2, a8, h3, cw, h4, h5 int32
	var a9, h6, cx, h7, h8, cy, cz, h9, ia, ib, ic, id, ie, ba, ig, ih int32
	var ii, ij, ik, g, h, i, j, k, il, im, in, io, ip, iq, z, ir int32
	var is, it int32
	_ = gX
	G = 0
	cA = m.G1
	if cA == 2 {
		goto u
	}
	l = l0
	d = l1
	H = l2
	bb = G
	bc = G
	I = G
v:
	cL = m.G1
	if cL == 2 {
		goto w
	}
	f = G
x:
	cS = m.G1
	if cS == 0 {
		goto y
	}
	J = bb
	e = bc
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	K = J
B:
	cW = m.G1
	be = 0
	if base.B2i32(cW == be)|base.B2i32(f == be) != 0 {
		goto C
	}
	o = K
D:
	dz = m.G1
	if dz != 0 {
		goto E
	}
	c = base.B2i32(o == 2)
F:
	dA = m.G1
	if dA != 0 {
		goto G
	}
	if c != 0 {
		Q = l
		R = o
		goto H
	}
	if 3 <= uint32(l) {
		ag = l
		aT = d
		aU = o
		goto I
	}
	bs = base.B2i32(o&1 == 0)
J:
	dB = m.G1
	if bs|dB != 0 {
		goto K
	}
	s = o >> 1
L:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	ar = l
N:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
	P = ar
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	Q = P
	R = s
H:
	ei = m.G1
	if ei == 0 {
		goto R
	}
	S = Q
	y = d
S:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
	B = R
U:
	en = m.G1
	if en == 0 {
		goto V
	}
	aw = S
W:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	U = aw
Y:
	eU = m.G1
	if eU == 0 {
		goto Z
	}
	V = y
aa:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	aI = U
ac:
	fy = m.G1
	if fy == 0 {
		goto ad
	}
ae:
	Y = aI
	C = V
	q = B
c:
	fz = m.G1
	if fz != 0 {
		goto af
	}
	Z = e + 12
ag:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	b8 = Z
ai:
	f3 = m.G1
	if f3 == 0 {
		goto aj
	}
	D = b8
	E = C
ak:
	f5 = m.G1
	if f5|E != 0 {
		goto al
	}
	cj = 1
	ad = q<<(uint(cj)%32) | cj
am:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
	co = D
ao:
	ha = m.G1
	if ha == 0 {
		goto ap
	}
	ag = co
	aT = E
	aU = ad
I:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
ar:
	hH = m.G1
	if hH == 0 {
		goto as
	}
	cu = ag
	a1 = aT
	ai = aU
at:
	hI = m.G1
	if hI == 0 {
		goto au
	}
	aj = cu
av:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	hM = m.G1
	if hM == 0 {
		goto ay
	}
	ak = aj
	a2 = a1
	a3 = ai
	a4 = c
e:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(f == 11) != 0 {
		goto az
	}
aA:
	ik = m.G1
	if ik == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l = cF
	d = cK
	H = cG
	bb = cH
	bc = cI
	I = cJ
	goto v
a:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = k
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = j
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 24
	m.StepsLeft = b
	return 0
w:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	f = cR
	goto x
y:
	cT = m.G0
	bd = cT - 16
	m.G0 = bd
	J = base.B2i32(l <= 0)
	e = bd
	goto z
A:
	if J != 0 {
		ak = l
		a2 = d
		a3 = J
		a4 = I
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	K = cV
	goto B
C:
	am = 0
	cX = m.G1
	if cX == 2 {
		goto aC
	}
	n = K
	A = 25178195
aD:
	c4 = m.G1
	if c4 == 2 {
		goto aE
	}
	an = am
aF:
	db = m.G1
	if db != 0 {
		goto aG
	}
	ao = n & 1
aH:
	dc = m.G1
	if dc != 0 {
		goto aI
	}
	if ao != 0 {
		x = n
		goto b
	}
	if n == 0 {
		goto f
	}
	if n&2 != 0 {
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if dd&31 == 10 {
		x = n
		goto b
	}
f:
	m.StepsLeft = b - 1
	bg = Fn7698(m, A)
	a = m.M
	b = m.StepsLeft
	bh = bg
	bi = base.B2i32(11 < uint32(bg))
aJ:
	de = m.G1
	if bi|de == 0 {
		goto aK
	}
	dg = m.G1
	bj = 0
	if base.B2i32(dg == bj)|base.B2i32(an == bj) != 0 {
		goto aL
	}
	bk = A
aM:
	L = bk
aN:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(an == 1) != 0 {
		goto aO
	}
	r = L
aP:
	dm = m.G1
	if dm == 0 {
		goto aQ
	}
	bo = n
aR:
	x = bo
b:
	do = m.G1
	if do == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dy = m.G1
	if dy == 1 {
		g = l
		h = d
		i = K
		j = I
		k = 0
		goto a
	}
	o = aq
	goto D
aC:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	n = c2
	A = c3
	goto aD
g:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bq
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(br))) = n
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bp
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 8
	aq = 0
	goto d
aE:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	an = da
	goto aF
aG:
	ao = am
	goto aH
aI:
	bh = ao
	bi = am
	goto aJ
aK:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<3)+uint32(_consts[78]))))
	L = df
	goto aN
aL:
	m.StepsLeft = b - 1
	dh = Fn10028(m, A)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		bp = A
		bq = 0
		goto g
	}
	bk = dh
	goto aM
aO:
	bl = 0
	m.StepsLeft = b - 1
	dk = Fn11095(m, n, L, bl, bl)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dl = m.G1
	if dl == bm {
		bp = L
		bq = bm
		goto g
	}
	r = dk
	goto aP
aQ:
	ap = 2
	if r == 10 {
		x = ap
		goto b
	}
	if r&1 != 0 {
		goto aT
	}
	if r == 0 {
		x = ap
		goto b
	}
	if r&2 != 0 {
		x = ap
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if dn&31 != 10 {
		goto aU
	}
	bn = r
aV:
	bo = bn
	goto aR
aT:
	aq = r
	goto d
aU:
	bn = 2
	goto aV
aS:
	aq = x
	goto d
E:
	c = I
	goto F
G:
	bs = c
	goto J
K:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 1) != 0 {
		goto aW
	}
	bu = o
aX:
	s = bu
	goto L
aW:
	m.StepsLeft = b - 1
	dD = Fn7484(m, o)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dE = m.G1
	if dE == bt {
		g = l
		h = d
		i = o
		j = c
		k = bt
		goto a
	}
	bu = dD
	goto aX
M:
	if 66 <= uint32(s) {
		cu = l
		a1 = d
		ai = s
		goto at
	}
	bv = base.B2i32(l == 1)
	if bv != 0 {
		ar = bv
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bw
	Y = bw
	C = d
	q = s
	goto c
O:
	as = 0
	dH = m.G1
	if dH == 2 {
		goto aY
	}
	t = s
	by = as
aZ:
	dO = m.G1
	if dO == 2 {
		goto a0
	}
	at = as
a1:
	dV = m.G1
	if dV == 0 {
		goto a2
	}
	u = by
	bA = as
a3:
	dX = m.G1
	if dX == 0 {
		goto a4
	}
	au = t
a5:
	dY = m.G1
	bC = 0
	if base.B2i32(dY == bC)|base.B2i32(at == bC) != 0 {
		goto a6
	}
	av = au
a7:
	d1 = m.G1
	if d1 == 0 {
		bF = av
		goto a8
	}
	N = av
h:
	d2 = m.G1
	if d2 == 0 {
		goto a9
	}
	O = N
ba:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(at == 1) != 0 {
		goto bb
	}
	bE = O
bc:
	bF = bE
a8:
	d6 = m.G1
	if d6 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eg = m.G1
	if eg == 1 {
		g = ar
		h = d
		i = s
		j = c
		k = 2
		goto a
	}
	P = bJ
	goto P
aY:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bx)))
	dN = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	t = dM
	by = dN
	goto aZ
j:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bH
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = u
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 8
	bJ = 0
	goto i
a0:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	at = dU
	goto a1
a2:
	dW = m.G0
	bz = dW - 32
	m.G0 = bz
	u = bz
	bA = base.B2i32(31 < uint32(t))
	goto a3
a4:
	if bA != 0 {
		N = t
		goto h
	}
	if int32(base.Ui32(int32(-65537))>>(uint(t)%32))&1 == 0 {
		N = t
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	au = bB
	goto a5
a6:
	m.StepsLeft = b - 1
	dZ = Fn9447(m, 25201114, u)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bG = au
		bH = 0
		goto j
	}
	av = dZ
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = N
	O = u + 16
	goto ba
bb:
	m.StepsLeft = b - 1
	d4 = Fn9447(m, 25173250, O)
	a = m.M
	b = m.StepsLeft
	bD = 1
	d5 = m.G1
	if d5 == bD {
		bG = O
		bH = bD
		goto j
	}
	bE = d4
	goto bc
bd:
	m.G0 = u + 32
	bJ = bF
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	Y = P
	C = d
	q = s
	goto c
R:
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ej
	if Q != 1 {
		ak = Q
		a2 = d
		a3 = R
		a4 = c
		goto e
	}
	S = e + 12
	y = e + 8
	goto S
T:
	bK = 0
	m.StepsLeft = b - 1
	el = Fn9405(m, S, bK, bK, y)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		g = S
		h = y
		i = R
		j = c
		k = 3
		goto a
	}
	B = el
	goto U
V:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bM = base.B2i32(bL == 3)
	if bL == 3 {
		Y = bM
		C = y
		q = B
		goto c
	}
	aw = bM
	goto W
X:
	bN = 0
	ep = m.G1
	if ep == 2 {
		goto be
	}
	T = 27875448
	ay = 3
	bO = bN
bf:
	ex = m.G1
	if ex == 2 {
		goto bg
	}
	bP = bN
bh:
	eE = m.G1
	if eE == 0 {
		goto bi
	}
	az = bO
bj:
	eG = m.G1
	bQ = 0
	if base.B2i32(eG == bQ)|base.B2i32(bP == bQ) != 0 {
		goto bk
	}
	bS = T
bl:
	eJ = m.G1
	if eJ == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eT = m.G1
	if eT == 1 {
		g = aw
		h = y
		i = B
		j = c
		k = 4
		goto a
	}
	U = bT
	goto Y
be:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 12
	et = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(ax)))
	ev = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	T = eu
	ay = ev
	bO = ew
	goto bf
bn:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bR
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = T
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	bT = 0
	goto k
bg:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bP = eD
	goto bh
bi:
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	az = eF
	goto bj
bk:
	bR = 0
	m.StepsLeft = b - 1
	eH = Fn9585(m, az, T, ay, bR)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto bn
	}
	bS = eH
	goto bl
bm:
	bT = bS
	goto k
Z:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = eV
	goto aa
ab:
	aB = 0
	eX = m.G1
	if eX == 2 {
		goto bo
	}
	aD = U
	p = V
	bU = aB
bp:
	e5 = m.G1
	if e5 == 2 {
		goto bq
	}
	aE = aB
br:
	fc = m.G1
	if fc == 0 {
		goto bs
	}
	bV = aB
	W = bU
bt:
	fe = m.G1
	if fe == 0 {
		goto bu
	}
bv:
	fg = m.G1
	bW = 0
	if base.B2i32(fg == bW)|base.B2i32(aE == bW) != 0 {
		goto bw
	}
	aG = p
bx:
	fj = m.G1
	if fj == 0 {
		goto by
	}
bz:
	X = aG
bA:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(aE == 1) != 0 {
		goto bB
	}
	bY = X
bC:
	fn = m.G1
	if fn == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fx = m.G1
	if fx == 1 {
		g = U
		h = V
		i = B
		j = c
		k = 5
		goto a
	}
	aI = b1
	goto ac
bo:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 12
	e1 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = e2
	p = e3
	bU = e4
	goto bp
m:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = b0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = W
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 12
	b1 = 0
	goto l
bq:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	aE = fb
	goto br
bs:
	fd = m.G0
	aF = fd - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = p
	bV = base.B2i32(p == 0)
	W = aF
	goto bt
bu:
	if bV != 0 {
		goto n
	}
	if p&3 != 0 {
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(p)))
	if ff&31 == 5 {
		X = p
		goto bA
	}
n:
	goto bv
bw:
	m.StepsLeft = b - 1
	fh = Fn7699(m, p, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		bZ = p
		b0 = 0
		goto m
	}
	aG = fh
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aG
	goto bz
bB:
	m.StepsLeft = b - 1
	fl = Fn9688(m, aD, X)
	a = m.M
	b = m.StepsLeft
	bX = 1
	fm = m.G1
	if fm == bX {
		bZ = X
		b0 = bX
		goto m
	}
	bY = fl
	goto bC
bD:
	m.G0 = W + 16
	b1 = bY
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aI
	goto ae
af:
	Z = Y
	goto ag
ah:
	fB = m.G1
	if fB == 2 {
		goto bE
	}
	aa = 1
	aJ = Z
bF:
	fI = m.G1
	fJ = m.G1
	if fJ == 2 {
		goto bG
	}
	b3 = 0
bH:
	if base.B2i32(fI == 0)|base.B2i32(b3 == 0) != 0 {
		goto bI
	}
	b5 = aa
bJ:
	fS = m.G1
	if fS == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f2 = m.G1
	if f2 == 1 {
		g = Z
		h = C
		i = q
		j = c
		k = 6
		goto a
	}
	b8 = b7
	goto ai
bE:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(b2)))
	fH = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	aa = fG
	aJ = fH
	goto bF
bL:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = b4
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aa
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = aJ
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	b7 = 0
	goto o
bG:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	b3 = fP
	goto bH
bI:
	b4 = 0
	m.StepsLeft = b - 1
	fQ = Fn11017(m, aa, aJ, b4)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bL
	}
	b5 = fQ
	goto bJ
bK:
	b7 = b5
	goto o
aj:
	f4 = *(*int32)(unsafe.Add(a, _consts[80]))
	D = f4
	E = base.B2i32(q+1073741824 < 0)
	goto ak
al:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 7) != 0 {
		goto bM
	}
	ci = q
bN:
	ad = ci
	goto am
bM:
	aK = 0
	f7 = m.G1
	if f7 == 2 {
		goto bO
	}
	F = q
	b9 = aK
	ca = aK
bP:
	gf = m.G1
	if gf == 2 {
		goto bQ
	}
	cb = aK
bR:
	gm = m.G1
	if gm == 0 {
		goto bS
	}
	ab = b9
	ac = ca
bT:
	gp = m.G1
	cd = 0
	if base.B2i32(gp == cd)|base.B2i32(cb == cd) != 0 {
		goto bU
	}
	v = ab
bV:
	gs = m.G1
	if gs == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gD = m.G1
	if gD == 1 {
		g = D
		h = E
		i = q
		j = c
		k = 7
		goto a
	}
	ci = ch
	goto bN
bO:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 12
	gb = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(aL)))
	gd = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	F = gc
	b9 = gd
	ca = ge
	goto bP
bX:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = F
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = ac
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	ch = 0
	goto p
bQ:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	cb = gl
	goto bR
bS:
	cc = F >> 31
	gn = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = gn
	ac = cc ^ F - cc
	goto bT
bU:
	aM = 1
	m.StepsLeft = b - 1
	gq = Fn4236(m, ab, aM, aM)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == aM {
		goto bX
	}
	v = gq
	goto bV
bW:
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if aN&16384 != 0 {
		goto bY
	}
	gt = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = ac
	cf = aN
	cg = 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = cg
	if F < 0 {
		goto b0
	}
b1:
	ch = v
	goto p
bY:
	ce = aN&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(v))) = ce
	cf = ce
	cg = ac
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(v))) = cf & -8193
	goto b1
an:
	gF = m.G1
	if gF == 2 {
		goto b2
	}
	ae = H
	aQ = D
	af = ad
b3:
	gN = m.G1
	if gN == 2 {
		goto b4
	}
	aR = 0
b5:
	gU = m.G1
	ck = 0
	if base.B2i32(gU == ck)|base.B2i32(aR == ck) != 0 {
		goto b6
	}
b7:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(aR == 1) != 0 {
		goto b8
	}
b9:
	gZ = m.G1
	if gZ == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g9 = m.G1
	if g9 == 1 {
		g = D
		h = E
		i = ad
		j = c
		k = 8
		goto a
	}
	co = cn
	goto ao
b2:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 12
	gJ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(aP)))
	gL = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ae = gK
	aQ = gL
	af = gM
	goto b3
r:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = cm
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ae
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = af
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	cn = 0
	goto q
b4:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aR = gT
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn10739(m, ae)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		cm = 0
		goto r
	}
	goto b7
b8:
	m.StepsLeft = b - 1
	gX = Fn10743(m, ae, aQ, af)
	a = m.M
	b = m.StepsLeft
	cl = 1
	gY = m.G1
	if gY == cl {
		cm = cl
		goto r
	}
	goto b9
ca:
	cn = af
	goto q
ap:
	m.G0 = e + 16
	m.StepsLeft = b
	return H
aq:
	cp = 2
	hc = m.G1
	if hc == cp {
		goto cb
	}
	ah = ag
	aW = 1
	aX = cp
cc:
	hk = m.G1
	if hk == 2 {
		goto cd
	}
	aY = 0
ce:
	hr = m.G1
	cq = 0
	if base.B2i32(hr == cq)|base.B2i32(aY == cq) != 0 {
		goto cf
	}
	aZ = ah
cg:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(aY == 1) != 0 {
		goto ch
	}
ci:
	hw = m.G1
	if hw == 0 {
		goto cj
	}
ck:
	hG = m.G1
	if hG == 1 {
		g = ag
		h = aT
		i = aU
		j = c
		k = 9
		goto a
	}
	goto ar
cb:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 12
	hg = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aV)))
	hi = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ah = hh
	aW = hi
	aX = hj
	goto cc
s:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = ct
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cs
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aX
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 12
	goto ck
cd:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	aY = hq
	goto ce
cf:
	m.StepsLeft = b - 1
	hs = Fn10881(m, ah, aW, aX)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		cs = ah
		ct = 0
		goto s
	}
	aZ = hs
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn5273(m, aZ)
	a = m.M
	b = m.StepsLeft
	cr = 1
	hv = m.G1
	if hv == cr {
		cs = aZ
		ct = cr
		goto s
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	hJ = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = hJ
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25360215, e)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		g = aj
		h = a1
		i = ai
		j = c
		k = 10
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cv = 1
	hO = m.G1
	if hO == 2 {
		goto cl
	}
	al = ak
	a6 = cv
	a7 = cv
cm:
	hW = m.G1
	if hW == 2 {
		goto cn
	}
	a8 = 0
co:
	h3 = m.G1
	cw = 0
	if base.B2i32(h3 == cw)|base.B2i32(a8 == cw) != 0 {
		goto cp
	}
	a9 = al
cq:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(a8 == 1) != 0 {
		goto cr
	}
cs:
	h8 = m.G1
	if h8 == 0 {
		goto ct
	}
cu:
	ij = m.G1
	if ij == 1 {
		g = ak
		h = a2
		i = a3
		j = a4
		k = 11
		goto a
	}
	goto aA
cl:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 12
	hS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(a5)))
	hU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	al = hT
	a6 = hU
	a7 = hV
	goto cm
t:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = cz
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cy
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a7
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 12
	goto cu
cn:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	a8 = h2
	goto co
cp:
	m.StepsLeft = b - 1
	h4 = Fn10881(m, al, a6, a7)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		cy = al
		cz = 0
		goto t
	}
	a9 = h4
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn5273(m, a9)
	a = m.M
	b = m.StepsLeft
	cx = 1
	h7 = m.G1
	if h7 == cx {
		cy = a9
		cz = cx
		goto t
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9533(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bE, bF, bG, bH, bI, c, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, i, z, ac, aH, aI, ad, ae, A, af, ag, bT, bU, bV, bW, bX int32
	var bY, bZ, p, b0, b1, aJ, b2, B, f, b3, C, b4, aK, q, b5, b6 int32
	var b7, b8, b9, D, ca, cb, cc, cd, E, aL, aM, aN, ce, cf, cg, ch int32
	var ci, cj, ck, aO, cl, cm, ah, aP, aQ, aR, aS, aT, cn, F, co, aU int32
	var G, aV, H, cp, aW, cq, aX, aY, aZ, a0, a1, cr, ai, aj, cs, a2 int32
	var ak, ct, cu, cv, cw, cx, cy, cz, cA, I, cB, cC, cD, cE, a3, cF int32
	var cG, al, cH, a4, cI, cJ, k, cK, J, K, cL, cM, a5, a6, cN, a7 int32
	var a8, a9, cO, am, r, an, ao, l, n, s, cP, L, cQ, cR, cS, cT int32
	var cU, t, cV, cW, cX, cY, cZ, ap, aq, N, ba, bb, c0, c1, c2, c3 int32
	var c4, c5, c6, bc, c7, c8, ar, bd, c9, da, db, as, at, dc, be, dd int32
	var de, bf, df, dg, dh, di, dj, dk, dl, u, dm, dn, do, bg, bh, dp int32
	var j, dq, au, bi, dr, ds, av, v, w, O, dt, du, dv, aw, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, ax, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var bj, dN, dO, dP, dQ, dR, dS, dT, bk, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, x, ay, bl, bm, bn, g, y, d3, az, bo, aA, bp, d4, P int32
	var d5, aB, d6, d7, Q, R, d8, d9, ea, eb, ec, S, ed, ee, bq, ef int32
	var o, br, eg, bs, eh, bt, bu, aC, bv, aD, bw, bx, by, bz, aE, bA int32
	var aF, ei, bB, ej, ek, h, el, bC, em, en, aG, eo, bD, ep, T, U int32
	var V, W, X, Y, Z, aa, ab, eq, er, es, et, eu, ev, d, ew, ex int32
	var ey int32
	var ez int64
	e = 0
	bE = m.G1
	if bE == 2 {
		goto n
	}
	i = l0
	z = l1
	ac = e
	aH = e
	aI = e
	ad = e
	ae = e
	A = e
	af = e
	ag = e
o:
	bT = m.G1
	if bT == 2 {
		goto p
	}
	p = e
q:
	b0 = m.G1
	if b0 == 0 {
		goto r
	}
	B = aH
	f = aI
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	C = B
u:
	b4 = m.G1
	aK = 0
	if base.B2i32(b4 == aK)|base.B2i32(p == aK) != 0 {
		goto v
	}
w:
	a3 = C
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	al = a3
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	am = i
	r = ac
	an = al
	ao = ad
	l = ae
	n = af
	s = ag
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
	j = A
D:
	dq = m.G1
	if dq == 0 {
		goto E
	}
	v = am
	w = an
	O = ao
F:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	aw = r
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
J:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(p == 3) != 0 {
		goto K
	}
L:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
c:
	ej = m.G1
	if ej == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
n:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 40
	bI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = bJ
	z = bS
	ac = bK
	aH = bL
	aI = bM
	ad = bN
	ae = bO
	A = bQ
	af = bP
	ag = bR
	goto o
b:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ab
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aa
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 40
	m.StepsLeft = b
	return
p:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	p = bZ
	goto q
r:
	b1 = m.G0
	aJ = b1 - 16
	m.G0 = aJ
	b2 = *(*int32)(unsafe.Add(a, _consts[48]))
	B = b2
	f = aJ
	goto s
t:
	if B != 0 {
		a3 = B
		goto x
	}
	C = f + 4
	goto u
v:
	q = 0
	b5 = m.G1
	if b5 == 2 {
		goto P
	}
	E = C
	aL = q
	aM = q
	aN = q
Q:
	ce = m.G1
	if ce == 2 {
		goto R
	}
	aO = q
S:
	cl = m.G1
	if cl == 0 {
		goto T
	}
	aU = q
	G = aL
	aV = aM
	H = aN
U:
	cp = m.G1
	if cp == 0 {
		goto V
	}
	aj = aV
W:
	cs = m.G1
	a2 = 0
	if base.B2i32(cs == a2)|base.B2i32(aO == a2) != 0 {
		goto X
	}
d:
	cu = m.G1
	if cu == 0 {
		goto Y
	}
e:
	cE = m.G1
	if cE == 1 {
		T = i
		U = ac
		V = C
		W = ad
		X = ae
		Y = A
		Z = af
		aa = ag
		ab = 0
		goto b
	}
	goto w
P:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	cb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = ca
	aL = cd
	aM = cb
	aN = cc
	goto Q
Z:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ak
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = G
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	goto e
R:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aO = ck
	goto S
T:
	cm = m.G0
	ah = cm - 16
	m.G0 = ah
	aP = *(*int32)(unsafe.Add(a, _consts[52]))
	aQ = *(*int32)(unsafe.Add(a, _consts[48]))
	if aQ != 0 {
		F = aQ
		goto f
	}
	m.StepsLeft = b - 1
	aR = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aR
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	if aT == aS {
		F = aS
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	F = cn
f:
	co = *(*int32)(unsafe.Add(a, uint32(aP+44)))
	aU = base.B2i32(F != co)
	G = ah
	aV = F
	H = aP
	goto U
V:
	if aU == 0 {
		goto aa
	}
	aY = *(*int32)(unsafe.Add(a, _consts[48]))
	if aY != 0 {
		ai = aY
		goto g
	}
	m.StepsLeft = b - 1
	aZ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aZ
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	if a1 == a0 {
		ai = a0
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	ai = cr
g:
	aj = ai
	goto W
aa:
	aW = H + 48
	cq = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cq + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	goto d
X:
	ak = 0
	m.StepsLeft = b - 1
	Fn11518(m, aj, H, ak, ak, E)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto Z
	}
	goto d
Y:
	m.G0 = G + 16
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	al = base.B2i32(cG != i)
	goto z
A:
	if al != 0 {
		goto c
	}
	a4 = i + 20
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if cI&1 == 0 {
		goto ab
	}
	k = a4
ac:
	cK = *(*int32)(unsafe.Add(a, uint32(k+16)))
	J = *(*int32)(unsafe.Add(a, uint32(k+4)))
	K = J << 1
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	cM = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a5 = cL - cM
	a6 = base.B2i32(K <= a5<<3)
	if a6 == 0 {
		goto ad
	}
	if a5<<2 < K {
		goto ae
	}
	a7 = K
af:
	a8 = a7
ag:
	a9 = k + 12
	cO = *(*int32)(unsafe.Add(a, uint32(a9)))
	am = a9
	r = cO
	an = a6
	ao = K
	l = a8
	n = J
	s = cK
	goto B
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = cJ
	goto ac
ad:
	cN = base.I32_div_s(J, int32(2))
	a8 = cN
	goto ag
ae:
	a7 = J
	goto af
C:
	L = 0
	cQ = m.G1
	if cQ == 2 {
		goto ah
	}
	ap = L
	aq = 20
	N = 27876032
	ba = L
	bb = L
ai:
	c0 = m.G1
	if c0 == 2 {
		goto aj
	}
	bc = L
ak:
	c7 = m.G1
	if c7 == 0 {
		goto al
	}
	as = ba
	at = bb
am:
	dc = m.G1
	be = 0
	if base.B2i32(dc == be)|base.B2i32(bc == be) != 0 {
		goto an
	}
	bf = N
ao:
	df = m.G1
	if df == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = 1
	dp = m.G1
	if dp == bh {
		T = am
		U = r
		V = an
		W = ao
		X = l
		Y = A
		Z = n
		aa = s
		ab = bh
		goto b
	}
	j = bg
	goto D
ah:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 20
	cU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ap = cV
	aq = cW
	N = cX
	ba = cZ
	bb = cY
	goto ai
aq:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = as
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 20
	bg = 0
	goto h
aj:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bc = c6
	goto ak
al:
	c8 = m.G0
	ar = c8 - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	bd = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bd
	c9 = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+12)))
	db = *(*int32)(unsafe.Add(a, uint32(da+328)))
	as = db
	at = ar
	goto am
an:
	m.StepsLeft = b - 1
	dd = Fn5676(m, as, ap, aq, N)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aq
	}
	bf = dd
	goto ao
ap:
	m.G0 = at + 16
	bg = bf
	goto h
E:
	au = j + 20
	bi = j + 16
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if dr&1 == 0 {
		goto ar
	}
	av = au
as:
	*(*int32)(unsafe.Add(a, uint32(av+12))) = r
	v = av
	w = au
	O = bi
	goto F
ar:
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	av = ds
	goto as
G:
	m.StepsLeft = b - 1
	du = Fn5677(m, l, 8)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		T = v
		U = r
		V = w
		W = O
		X = l
		Y = j
		Z = n
		aa = s
		ab = 2
		goto b
	}
	aw = du
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(v+4))) = l
	*(*int32)(unsafe.Add(a, uint32(v+16))) = aw
	goto J
K:
	dy = m.G1
	if dy == 2 {
		goto at
	}
	ax = j
au:
	dF = m.G1
	dG = m.G1
	if dG == 2 {
		goto av
	}
	bj = 0
aw:
	if base.B2i32(dF == 0)|base.B2i32(bj == 0) != 0 {
		goto ax
	}
ay:
	dO = m.G1
	if dO == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dZ = m.G1
	if dZ == 1 {
		T = v
		U = aw
		V = w
		W = O
		X = l
		Y = j
		Z = n
		aa = s
		ab = 3
		goto b
	}
	goto L
at:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ax = dE
	goto au
az:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bk
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = ax
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bk
	goto i
av:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bj = dM
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn8395(m, ax)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto az
	}
	goto ay
M:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if d1&1 == 0 {
		goto aA
	}
	x = w
aB:
	if 0 < n {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto c
aA:
	d2 = *(*int32)(unsafe.Add(a, uint32(w)))
	x = d2
	goto aB
aC:
	ay = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 3
	bm = s + ay<<(uint(bl)%32)
	bn = bm + 4
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 2
	if uint32(g) < uint32(bl) {
		goto j
	}
	if g&3 == 0 {
		goto aF
	}
aG:
	br = *(*int32)(unsafe.Add(a, uint32(x+16)))
	eg = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bs = eg - 1
	eh = *(*int32)(unsafe.Add(a, uint32(bm)))
	bt = eh & 2147483647
	bu = bs & bt
	aC = br + bu<<3
	bv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bv != 0 {
		goto aH
	}
	aF = aC
aI:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bt
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = g
	ei = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ei + 1
j:
	bB = ay + 1
	if n != bB {
		ay = bB
		goto aE
	}
	goto aD
aF:
	y = 0
	d3 = m.G0
	az = d3 - 16
	m.G0 = az
	if g == y {
		o = y
		goto a
	}
	if g&3 != 0 {
		o = y
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[48]))
	if bo == 0 {
		goto aJ
	}
	P = bo
aK:
	if P != 0 {
		goto aL
	}
aM:
	aB = P
k:
	m.StepsLeft = b - 1
	d6 = Fn5645(m, aB)
	a = m.M
	b = m.StepsLeft
	Q = d6
aN:
	R = 0
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d8 == R {
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+36)))
	if ea == Q {
		goto l
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(Q+16))))
	if eb&128 == 0 {
		o = R
		goto a
	}
l:
	ec = *(*int32)(unsafe.Add(a, uint32(Q+1340)))
	if ec == 0 {
		o = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(S+28))))
	if ed&1 == 0 {
		o = R
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(S+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(S+4)))
	bq = base.I32_wrap_i64(int64(uint64(ez*base.I64_extend_i32_u(g-ee)) >> 48))
	ef = *(*int32)(unsafe.Add(a, uint32(S+int32(uint32(bq)>>3)&8188+316)))
	o = int32(uint32(ef^-1)>>(uint(bq)%32)) & 1
a:
	m.G0 = az + 16
	if o != 0 {
		goto j
	}
	goto aG
aO:
	d7 = *(*int32)(unsafe.Add(a, uint32(P+328)))
	Q = d7
	goto aN
aJ:
	m.StepsLeft = b - 1
	aA = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	if aA == 0 {
		aB = y
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if bp == 0 {
		aB = y
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	P = d4
	goto aK
aL:
	d5 = *(*int32)(unsafe.Add(a, _consts[53]))
	if d5 == 0 {
		goto aO
	}
	goto aM
aH:
	aD = 1
	bw = aC
	bx = bv
	by = bu
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx | -2147483648
	bz = (aD + by) & bs
	aE = br + bz<<3
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bA != 0 {
		aD = aD + 1
		bw = aE
		bx = bA
		by = bz
		goto aP
	}
	aF = aE
	goto aI
N:
	ek = *(*int32)(unsafe.Add(a, _consts[48]))
	if ek == 0 {
		goto aQ
	}
aR:
	m.G0 = f + 16
	goto O
aQ:
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	el = *(*int32)(unsafe.Add(a, uint32(h+184)))
	bC = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if el != bC {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(h+188)))
	en = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if em != en {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10133(m, h, bC)
	a = m.M
	b = m.StepsLeft
m:
	aG = h + 48
	eo = *(*int32)(unsafe.Add(a, uint32(aG)))
	bD = eo - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bD
	*(*int32)(unsafe.Add(a, uint32(f+4))) = bD
	ep = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ep == 0 {
		goto aS
	}
aT:
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(h+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, h+40)
	a = m.M
	b = m.StepsLeft
	goto aT
}
func Fn9817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cH, cI, cJ, cK, cL, y, cM, cN, cO, cP, cQ, l, L, ay, bo int32
	var N, cR, cS, cT, cU, cV, cW, cX, d, cY, cZ, O, e, c0, bp, z int32
	var c1, c2, c3, c4, c5, q, c6, c7, c8, c9, da, db, dc, az, A, aA int32
	var P, bq, br, aB, dd, de, df, dg, dh, di, dj, Q, dk, dl, bs, dm int32
	var dn, aC, v, do, R, dp, bt, dq, dr, S, ds, dt, T, du, dv, bu int32
	var dw, aD, dx, bv, dy, dz, aE, aF, aG, aH, dA, dB, dC, dD, dE, dF int32
	var r, dG, dH, dI, dJ, dK, bw, s, U, dL, bx, by, bz, aI, aJ, dM int32
	var dN, bA, dO, aK, dP, n, bB, dQ, dR, bC, bD, V, W, dS, bE, dT int32
	var dU, dV, bF, o, dW, bG, bH, dX, dY, aL, dZ, X, d0, d1, bI, bJ int32
	var Y, f, d2, bK, d3, d4, d5, bL, Z, d6, bM, bN, d7, d8, aM, bO int32
	var d9, aa, ea, ab, eb, ec, ed, ee, ef, aN, eg, eh, ei, B, bP, bQ int32
	var ej, ek, el, em, en, eo, ep, C, eq, er, bR, bS, t, bT, D, es int32
	var et, eu, bU, ev, ew, aO, ex, ac, ey, E, ez, eA, bV, eB, ad, eC int32
	var bW, eD, ae, eE, eF, eG, aP, eH, aQ, eI, eJ, eK, af, ag, ah, eL int32
	var eM, eN, eO, eP, eQ, aR, eR, eS, eT, bX, eU, u, eV, aS, bY, eW int32
	var eX, p, bZ, eY, b0, eZ, b1, e0, aT, w, b2, e1, b3, c, e2, e3 int32
	var ai, e4, aj, e5, b4, ak, e6, aU, x, b5, b6, b7, b8, aV, b9, ca int32
	var cb, aW, cc, cd, e7, F, ce, e8, al, am, an, ao, e9, fa, fb, aX int32
	var fc, aY, fd, aZ, cf, fe, cg, ff, ap, a0, a1, a2, fg, a3, fh, fi int32
	var fj, fk, fl, a4, fm, fn, fo, aq, ch, ci, fp, fq, fr, fs, ft, fu int32
	var fv, a5, fw, fx, cj, fy, ar, a6, fz, ck, fA, fB, a7, fC, fD, fE int32
	var cl, fF, fG, cm, cn, fH, fI, fJ, fK, fL, fM, a8, fN, fO, fP, fQ int32
	var fR, a9, as, ba, bb, fS, bc, fT, fU, fV, fW, fX, bd, fY, fZ, f0 int32
	var at, co, cp, f1, f2, f3, f4, f5, f6, f7, be, f8, f9, cq, ga, au int32
	var bf, gb, cr, gc, gd, bg, ge, gf, gg, cs, gh, gi, ct, cu, gj, gk int32
	var gl, gm, gn, gp, bh, gq, gr, gs, gt, gu, av, G, H, I, gv, gw int32
	var aw, gx, gy, gz, cv, cw, cx, cy, gA, gB, bi, gC, bj, cz, gD, cA int32
	var gE, bk, gF, gG, gH, gI, gJ, gK, cB, gL, gM, ax, bl, gN, gO, gP int32
	var gQ, gR, gS, gT, bm, gU, cC, gV, gW, bn, gX, cD, gY, gZ, cE, cF int32
	var g0, g1, g2, g3, g4, g5, cG, g6, g7, g8, g9, ha, g, h, i, j int32
	var k, hb, hc, hd, he, hf, hg, J, hh, hi, hj int32
	K = 0
	cH = m.G1
	if cH == 2 {
		goto s
	}
	l = l0
	L = l1
	ay = K
	bo = K
	N = K
t:
	cR = m.G1
	if cR == 2 {
		goto u
	}
	d = K
v:
	cY = m.G1
	if cY == 0 {
		goto w
	}
	e = bo
x:
	c0 = m.G1
	bp = 0
	if base.B2i32(c0 == bp)|base.B2i32(d == bp) != 0 {
		goto y
	}
z:
	dK = m.G1
	if dK == 0 {
		goto A
	}
	s = L
	U = ay
B:
	dL = m.G1
	if dL == 0 {
		goto C
	}
	aJ = U
D:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	aK = s
F:
	dP = m.G1
	if dP == 0 {
		goto G
	}
H:
	n = aK
	bB = aJ
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	V = bB
	W = N
K:
	dS = m.G1
	if V != 0 {
		goto L
	}
	bE = 1
M:
	if bE != 0 {
		goto N
	}
	o = W
O:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	X = V
Q:
	d0 = m.G1
	if d0 == 0 {
		goto R
	}
	Y = l
	f = X
S:
	d2 = m.G1
	if f != 0 {
		goto T
	}
	bK = 1
U:
	if bK != 0 {
		goto V
	}
	Z = Y
W:
	d6 = m.G1
	if d6 == 0 {
		goto X
	}
	aa = Z
Y:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 4) != 0 {
		goto Z
	}
	u = o
aa:
	eV = m.G1
	if eV == 0 {
		goto ab
	}
	al = aa
	am = n
	an = f
	ao = u
ac:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(d == 5) != 0 {
		goto ad
	}
	aX = am
ae:
	fc = m.G1
	if fc == 0 {
		goto af
	}
	ap = al
	a0 = aX
	a1 = an
	a2 = ao
ag:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 6) != 0 {
		goto ah
	}
ai:
	fR = m.G1
	if fR == 0 {
		goto aj
	}
	a9 = ap
	as = a0
	ba = a1
	bb = a2
ak:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 7) != 0 {
		goto al
	}
am:
	gu = m.G1
	if gu == 0 {
		goto an
	}
	av = a9
	G = as
	H = ba
	I = bb
e:
	gv = m.G1
	if gv == 0 {
		goto ao
	}
	aw = av
ap:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(d == 8) != 0 {
		goto aq
	}
ar:
	gz = m.G1
	if gz == 0 {
		goto as
	}
	cv = aw
	cw = G
	cx = H
	cy = I
at:
	gA = m.G1
	if gA == 0 {
		goto au
	}
	bk = cw
av:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 9) != 0 {
		goto aw
	}
ax:
	ha = m.G1
	if ha == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 20
	cL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	l = cM
	L = cQ
	ay = cN
	bo = cO
	N = cP
	goto t
a:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = k
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = j
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 20
	m.StepsLeft = b
	return 0
u:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	d = cX
	goto v
w:
	cZ = m.G0
	O = cZ - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = l
	e = O
	goto x
y:
	z = 0
	c1 = m.G1
	if c1 == 2 {
		goto az
	}
	az = 25340226
	A = 25177011
	aA = 25238324
	P = z
	bq = z
	br = z
	aB = z
aA:
	dd = m.G1
	if dd == 2 {
		goto aB
	}
	Q = z
aC:
	dk = m.G1
	if dk == 0 {
		goto aD
	}
	aC = bq
	v = br
aE:
	do = m.G1
	if do == 0 {
		goto aF
	}
	R = aC
aG:
	dp = m.G1
	bt = 0
	if base.B2i32(dp == bt)|base.B2i32(Q == bt) != 0 {
		goto aH
	}
	S = R
aI:
	ds = m.G1
	if ds == 0 {
		goto aJ
	}
	T = aB
aK:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(Q == 1) != 0 {
		goto aL
	}
	aD = A
aM:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(Q == 2) != 0 {
		goto aN
	}
g:
	dz = m.G1
	if dz == 0 {
		goto aO
	}
h:
	dJ = m.G1
	if dJ == 1 {
		g = l
		h = L
		i = ay
		j = N
		k = 0
		goto a
	}
	goto z
az:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 28
	c5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	da = *(*int32)(unsafe.Add(a, uint32(q)+20))
	db = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	az = c6
	A = dc
	aA = c7
	P = c8
	bq = c9
	br = da
	aB = db
	goto aA
f:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aH
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aG
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	goto h
aB:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	Q = dj
	goto aC
aD:
	dl = m.G0
	bs = dl - 16
	m.G0 = bs
	m.StepsLeft = b - 1
	dm = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aC = base.B2i32(dn == 2)
	v = bs
	goto aE
aF:
	if aC != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	R = v + 12
	goto aG
aH:
	m.StepsLeft = b - 1
	dq = Fn11179(m, R)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aE = A
		aF = R
		aG = aB
		aH = 0
		goto f
	}
	S = dq
	goto aI
aJ:
	dt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = dt
	goto aK
aL:
	m.StepsLeft = b - 1
	dv = Fn5107(m, 0, S, T, A, P)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dw = m.G1
	if dw == bu {
		aE = A
		aF = S
		aG = T
		aH = bu
		goto f
	}
	aD = dv
	goto aM
aN:
	bv = 2
	m.StepsLeft = b - 1
	Fn5121(m, aD, az, aA, bv)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		aE = aD
		aF = S
		aG = T
		aH = bv
		goto f
	}
	goto g
aO:
	m.G0 = v + 16
	goto h
A:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = bw
	U = base.B2i32(bw == 0)
	goto B
C:
	if U != 0 {
		aI = U
		goto i
	}
	bx = s & 3
	if bx != 0 {
		aI = bx
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	bz = base.B2i32(by&31 == 5)
	if by&31 == 5 {
		n = s
		bB = bz
		goto I
	}
	aI = bz
i:
	aJ = aI
	goto D
E:
	m.StepsLeft = b - 1
	dN = Fn7699(m, s, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dO = m.G1
	if dO == bA {
		g = l
		h = s
		i = aJ
		j = N
		k = bA
		goto a
	}
	aK = dN
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	goto H
J:
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	bC = 127
	bD = int32(uint32(dR)>>22) & bC
	V = base.B2i32(bD != bC)
	W = bD
	goto K
L:
	bE = dS
	goto M
N:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 2) != 0 {
		goto aP
	}
	bF = W
aQ:
	o = bF
	goto O
aP:
	m.StepsLeft = b - 1
	dU = Fn4623(m, l)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		g = l
		h = n
		i = V
		j = W
		k = 2
		goto a
	}
	bF = dU
	goto aQ
P:
	bG = 0
	if o < bG {
		aL = bG
		goto j
	}
	bH = o & 16777215
	dX = *(*int32)(unsafe.Add(a, _consts[72]))
	if dX <= bH {
		aL = 0
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bH<<4)+uint32(_consts[73])))
	aL = dY
j:
	dZ = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	X = base.B2i32(2 <= dZ)
	goto Q
R:
	if X != 0 {
		ap = l
		a0 = n
		a1 = X
		a2 = o
		goto ag
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	bI = 127
	bJ = int32(uint32(d1)>>22) & bI
	Y = bJ
	f = base.B2i32(bJ != bI)
	goto S
T:
	bK = d2
	goto U
V:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 3) != 0 {
		goto aR
	}
	bL = Y
aS:
	Z = bL
	goto W
aR:
	m.StepsLeft = b - 1
	d4 = Fn4623(m, n)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = Y
		h = n
		i = f
		j = o
		k = 3
		goto a
	}
	bL = d4
	goto aS
X:
	bM = 0
	if Z < bM {
		aM = bM
		goto k
	}
	bN = Z & 16777215
	d7 = *(*int32)(unsafe.Add(a, _consts[72]))
	if d7 <= bN {
		aM = 0
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[73])))
	aM = d8
k:
	bO = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	d9 = base.B2i32(2 <= bO)
	if 2 <= bO {
		a9 = d9
		as = n
		ba = f
		bb = o
		goto ak
	}
	aa = e + 12
	goto Y
Z:
	ab = 0
	eb = m.G1
	if eb == 2 {
		goto aT
	}
	B = aa
	bP = ab
	bQ = ab
aU:
	ej = m.G1
	if ej == 2 {
		goto aV
	}
	C = ab
aW:
	eq = m.G1
	if eq == 0 {
		goto aX
	}
	t = bP
	bT = ab
	D = bQ
aY:
	es = m.G1
	if es == 0 {
		goto aZ
	}
a0:
	eu = m.G1
	bU = 0
	if base.B2i32(eu == bU)|base.B2i32(C == bU) != 0 {
		goto a1
	}
	aO = t
a2:
	ex = m.G1
	if ex == 0 {
		goto a3
	}
a4:
	ac = aO
a5:
	ey = m.G1
	if ey != 0 {
		goto a6
	}
	E = D + 12
a7:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(C == 1) != 0 {
		goto a8
	}
	ad = ac
a9:
	eC = m.G1
	if eC == 0 {
		goto ba
	}
	ae = ad
bb:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(C == 2) != 0 {
		goto bc
	}
bd:
	eG = m.G1
	if eG == 0 {
		goto be
	}
	aP = ae
bf:
	eH = m.G1
	if eH == 0 {
		goto bg
	}
	aQ = aP
bh:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(C == 3) != 0 {
		goto bi
	}
bj:
	eK = m.G1
	if eK == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eU = m.G1
	if eU == 1 {
		g = aa
		h = n
		i = f
		j = o
		k = 4
		goto a
	}
	u = bX
	goto aa
aT:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(aN)))
	eh = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	B = eg
	bP = eh
	bQ = ei
	goto aU
b:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = ah
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = af
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = D
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 12
	bX = 0
	goto l
aV:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	C = ep
	goto aW
aX:
	er = m.G0
	bR = er - 16
	m.G0 = bR
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	t = bS
	bT = base.B2i32(bS == 0)
	D = bR
	goto aY
aZ:
	if bT != 0 {
		goto m
	}
	if t&3 != 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if et&31 == 5 {
		ac = t
		goto a5
	}
m:
	goto a0
a1:
	m.StepsLeft = b - 1
	ev = Fn7699(m, t, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		af = B
		ag = t
		ah = 0
		goto b
	}
	aO = ev
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	goto a4
a6:
	E = B
	goto a7
a8:
	m.StepsLeft = b - 1
	eA = Fn9659(m, ac, E)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eB = m.G1
	if eB == bV {
		af = E
		ag = ac
		ah = bV
		goto b
	}
	ad = eA
	goto a9
ba:
	if ad != 0 {
		aP = ad
		goto bf
	}
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	eD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if eD != 0 {
		aQ = bW
		goto bh
	}
	ae = bW
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5099(m, ae, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		af = E
		ag = ae
		ah = 2
		goto b
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = D + 16
	bX = aP
	goto l
bi:
	m.StepsLeft = b - 1
	Fn5099(m, aQ, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		af = E
		ag = aQ
		ah = 3
		goto b
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bY = aS + 16
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	if eW&32 != 0 {
		goto bl
	}
	p = bY
bm:
	bZ = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	eY = base.B2i32(bZ < 2)
	if bZ < 2 {
		av = eY
		G = p
		H = f
		I = u
		goto e
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	eZ = base.B2i32(b0 == 0)
	if b0 == 0 {
		av = eZ
		G = p
		H = f
		I = u
		goto e
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	e0 = base.B2i32(b1 == 0)
	if b1 == 0 {
		av = e0
		G = p
		H = f
		I = u
		goto e
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	w = e - 272
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	m.StepsLeft = b - 1
	b2 = Fn3989(m, u, p, w, 61)
	a = m.M
	b = m.StepsLeft
	if b2 == aT {
		goto bn
	}
	c = b2
bo:
	if c == 0 {
		cv = w
		cw = c
		cx = f
		cy = u
		goto at
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if c&3 == 0 {
		x = c
		goto c
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e3 == 0 {
		goto bp
	}
	ai = c + 1
	if ai&3 == 0 {
		x = ai
		goto c
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if e4 == 0 {
		F = ai
		goto d
	}
	aj = c + 2
	if aj&3 == 0 {
		x = aj
		goto c
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if e5 == 0 {
		F = aj
		goto d
	}
	b4 = 3
	ak = c + b4
	if ak&b4 == 0 {
		x = ak
		goto c
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if e6 == 0 {
		F = ak
		goto d
	}
	aU = c + 4
	if aU&3 != 0 {
		F = aU
		goto d
	}
	x = aU
c:
	b5 = x - 5
	b6 = x - 4
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 4
	b8 = b5 + b7
	aV = b6 + b7
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	ca = -2139062144
	if (16843008-b9|b9)&ca == ca {
		b5 = b8
		b6 = aV
		goto bq
	}
	cb = b8
	aW = aV
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = 1
	cd = cb + cc
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if e7 != 0 {
		cb = cd
		aW = aW + cc
		goto br
	}
	F = cd
d:
	ce = F - c
bs:
	e8 = *(*int32)(unsafe.Add(a, _consts[81]))
	al = e8
	am = c
	an = ce
	ao = e2
	goto ac
bl:
	eX = *(*int32)(unsafe.Add(a, uint32(bY)))
	p = eX
	goto bm
bn:
	m.StepsLeft = b - 1
	e1 = Fn3988(m, p, w, 61)
	a = m.M
	b = m.StepsLeft
	if e1 != 0 {
		goto bt
	}
	b3 = w
bu:
	c = b3
	goto bo
bt:
	b3 = 0
	goto bu
bp:
	ce = 0
	goto bs
ad:
	m.StepsLeft = b - 1
	fa = Fn9554(m, ao, am, an, al)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		g = al
		h = am
		i = an
		j = ao
		k = 5
		goto a
	}
	aX = fa
	goto ae
af:
	aY = e + 4
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if fd == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = cf
	if aZ == cf {
		goto n
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	cg = aZ + 4
	ff = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(cg))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, ff, fe)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = e + 16
	m.StepsLeft = b
	return aX
ah:
	a3 = 0
	fh = m.G1
	if fh == 2 {
		goto bv
	}
	aq = ap
	ch = a3
	ci = a3
bw:
	fp = m.G1
	if fp == 2 {
		goto bx
	}
	a5 = a3
by:
	fw = m.G1
	if fw == 0 {
		goto bz
	}
	ar = ch
	a6 = ci
bA:
	fz = m.G1
	ck = 0
	if base.B2i32(fz == ck)|base.B2i32(a5 == ck) != 0 {
		goto bB
	}
	a7 = aq
bC:
	fC = m.G1
	if fC == 0 {
		goto bD
	}
bE:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a5 == 1) != 0 {
		goto bF
	}
bG:
	fG = m.G1
	if fG == 0 {
		goto bH
	}
bI:
	fQ = m.G1
	if fQ == 1 {
		g = ap
		h = a0
		i = a1
		j = a2
		k = 6
		goto a
	}
	goto ai
bv:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(a4)))
	fn = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aq = fm
	ch = fo
	ci = fn
	goto bw
o:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cn
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cm
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a6
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	goto bI
bx:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	a5 = fv
	goto by
bz:
	fx = m.G0
	cj = fx - 16
	m.G0 = cj
	fy = *(*int32)(unsafe.Add(a, _consts[2]))
	ar = cj
	a6 = fy
	goto bA
bB:
	m.StepsLeft = b - 1
	fA = Fn9551(m, aq)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		cm = aq
		cn = 0
		goto o
	}
	a7 = fA
	goto bC
bD:
	fD = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = fD
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn5099(m, a6, 25206237, ar)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fF = m.G1
	if fF == cl {
		cm = a7
		cn = cl
		goto o
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bc = 0
	fT = m.G1
	if fT == 2 {
		goto bJ
	}
	at = as
	co = bc
	cp = bc
bK:
	f1 = m.G1
	if f1 == 2 {
		goto bL
	}
	be = bc
bM:
	f8 = m.G1
	if f8 == 0 {
		goto bN
	}
	au = co
	bf = cp
bO:
	gb = m.G1
	cr = 0
	if base.B2i32(gb == cr)|base.B2i32(be == cr) != 0 {
		goto bP
	}
	bg = at
bQ:
	ge = m.G1
	if ge == 0 {
		goto bR
	}
bS:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(be == 1) != 0 {
		goto bT
	}
bU:
	gi = m.G1
	if gi == 0 {
		goto bV
	}
bW:
	gt = m.G1
	if gt == 1 {
		g = a9
		h = as
		i = ba
		j = bb
		k = 7
		goto a
	}
	goto am
bJ:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(bd)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	at = fY
	co = f0
	cp = fZ
	goto bK
p:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cu
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ct
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bf
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 12
	goto bW
bL:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	be = f7
	goto bM
bN:
	f9 = m.G0
	cq = f9 - 16
	m.G0 = cq
	ga = *(*int32)(unsafe.Add(a, _consts[2]))
	au = cq
	bf = ga
	goto bO
bP:
	m.StepsLeft = b - 1
	gc = Fn9551(m, at)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		ct = at
		cu = 0
		goto p
	}
	bg = gc
	goto bQ
bR:
	gf = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	*(*int32)(unsafe.Add(a, uint32(au))) = gf
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5099(m, bf, 25206237, au)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gh = m.G1
	if gh == cs {
		ct = bg
		cu = cs
		goto p
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	gw = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = gw
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5099(m, aw, 25353188, 0)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		g = aw
		h = G
		i = H
		j = I
		k = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	gB = *(*int32)(unsafe.Add(a, _consts[39]))
	bi = e + 4
	gC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gC == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = cz
	if bj == cz {
		goto q
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	cA = bj + 4
	gE = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(cA))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, gE, gD)
	a = m.M
	b = m.StepsLeft
q:
	bk = gB
	goto av
aw:
	gG = m.G1
	if gG == 2 {
		goto bX
	}
	ax = bk
	bl = 25177018
bY:
	gN = m.G1
	if gN == 2 {
		goto bZ
	}
	bm = 0
b0:
	gU = m.G1
	cC = 0
	if base.B2i32(gU == cC)|base.B2i32(bm == cC) != 0 {
		goto b1
	}
	bn = ax
b2:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(bm == 1) != 0 {
		goto b3
	}
b4:
	gZ = m.G1
	if gZ == 0 {
		goto b5
	}
b6:
	g9 = m.G1
	if g9 == 1 {
		g = cv
		h = bk
		i = cx
		j = cy
		k = 9
		goto a
	}
	goto ax
bX:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 8
	gK = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(cB)))
	gM = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ax = gL
	bl = gM
	goto bY
r:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = cF
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cE
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = bl
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 8
	goto b6
bZ:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bm = gT
	goto b0
b1:
	m.StepsLeft = b - 1
	gV = Fn5225(m, ax, bl)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		cE = ax
		cF = 0
		goto r
	}
	bn = gV
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5273(m, bn)
	a = m.M
	b = m.StepsLeft
	cD = 1
	gY = m.G1
	if gY == cD {
		cE = bn
		cF = cD
		goto r
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9976(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bp, bq, br, bs, bt, x, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, B, E, C, af, q, r, s, t, u, v, bE, bF, bG, bH, bI int32
	var bJ, bK, d, bL, aB, bM, bN, c, bO, aC, bP, bQ, bR, bS, bT, aD int32
	var bU, bV, w, U, bW, bX, bY, bZ, b0, b1, b2, V, b3, aE, b4, aF int32
	var aG, b5, I, aH, W, aI, b6, aJ, b7, b8, b9, aK, ca, cb, cc, cd int32
	var ag, ce, cf, cg, ah, ai, ch, ci, cj, ck, cl, cm, aL, cn, co, cp int32
	var aM, cq, cr, cs, ct, cu, cv, cw, cx, cy, X, cz, cA, cB, cC, cD int32
	var cE, cF, cG, aN, aO, cH, cI, aP, cJ, cK, cL, cM, cN, cO, aQ, cP int32
	var cQ, cR, cS, cT, aR, cU, e, cV, cW, cX, cY, cZ, c0, aS, c1, c2 int32
	var aj, Y, c3, c4, c5, c6, c7, c8, c9, ak, da, aT, db, dc, al, dd int32
	var aU, aV, de, aW, aX, df, dg, dh, di, dj, dk, aY, dl, dm, dn, do int32
	var dp, dq, dr, J, ds, dt, du, dv, dw, K, dx, dy, dz, dA, dB, L int32
	var dC, dD, dE, dF, dG, Z, dH, dI, dJ, aZ, a0, a1, dK, am, an, a2 int32
	var F, dL, a3, a4, a5, N, O, A, a6, a7, G, a8, dM, dN, dO, a9 int32
	var dP, aa, P, H, dQ, ba, dR, ao, dS, dT, dU, dV, dW, ap, dX, dY int32
	var dZ, Q, bb, bc, d0, d1, d2, d3, d4, d5, d6, bd, d7, be, d8, ab int32
	var ac, d9, bf, aq, ea, eb, D, ec, ar, bg, ed, bh, bi, ee, ef, eg int32
	var eh, ei, ej, as, ek, el, em, bj, en, at, eo, bk, ad, ep, eq, er int32
	var ae, es, bl, et, eu, ev, ew, ex, R, ey, ez, eA, eB, eC, au, av int32
	var aw, ax, bm, eD, eE, eF, eG, eH, eI, eJ, bn, eK, eL, S, ay, az int32
	var eM, bo, eN, eO, eP, eQ, eR, eS, eT, eU, T, eV, eW, eX, eY, eZ int32
	var aA, e0, e1, f, g, h, i, j, k, l, n, o, p, e2, e3, e4 int32
	var e5, e6, e7, y, e8, e9, fa int32
	z = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	B = l0
	E = l1
	C = z
	af = z
	q = z
	r = z
	s = z
	t = z
	u = z
	v = z
l:
	bE = m.G1
	if bE == 2 {
		goto m
	}
	d = z
n:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(d == aB) != 0 {
		goto o
	}
	c = af
p:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	e = E
t:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 4) != 0 {
		goto w
	}
	J = C
x:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 5) != 0 {
		goto y
	}
z:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 6) != 0 {
		goto A
	}
	K = J
B:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 7) != 0 {
		goto C
	}
D:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 8) != 0 {
		goto E
	}
	L = K
F:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 9) != 0 {
		goto G
	}
H:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 10) != 0 {
		goto I
	}
	Z = L
J:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(d == 11) != 0 {
		goto K
	}
L:
	dJ = m.G1
	if dJ == 0 {
		goto M
	}
	an = e
	a2 = Z
	F = s
N:
	dL = m.G1
	if dL == 0 {
		goto O
	}
	a4 = an
	a5 = r
	N = t
	O = u
P:
	A = a4
	a6 = a2
	a7 = q
	G = a5
	a8 = v
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = m.G1
	if dM == 0 {
		goto R
	}
	aa = a6
	P = a7
	H = a8
S:
	dQ = m.G1
	ba = 0
	if H&base.B2i32(dQ == ba) == ba {
		goto T
	}
	ad = aa
U:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(d == 13) != 0 {
		goto V
	}
	ae = P
W:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 14) != 0 {
		goto X
	}
Y:
	eZ = m.G1
	if eZ == 0 {
		goto Z
	}
d:
	e1 = m.G1
	if e1 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 40
	bt = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	by = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	B = bu
	E = bD
	C = bv
	af = bw
	q = by
	r = bx
	s = bz
	t = bA
	u = bB
	v = bC
	goto l
a:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = p
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = B
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = o
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 40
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
	d = bK
	goto n
o:
	m.StepsLeft = b - 1
	bM = Fn9955(m, B, E)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		f = E
		g = C
		h = af
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = 0
		goto a
	}
	c = bM
	goto p
q:
	aC = 0
	bP = m.G1
	if bP == 2 {
		goto ab
	}
	w = B
	U = 4666
ac:
	bW = m.G1
	if bW == 2 {
		goto ad
	}
	V = aC
ae:
	b3 = m.G1
	if b3 != 0 {
		goto af
	}
	aE = base.B2i32(w == 0)
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
ai:
	b6 = m.G1
	aJ = 0
	if base.B2i32(b6 == aJ)|base.B2i32(V == aJ) != 0 {
		goto aj
	}
ak:
	b8 = m.G1
	if b8 == 0 {
		goto e
	}
b:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(V == 1) != 0 {
		goto al
	}
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
ao:
	cc = m.G1
	if cc == 0 {
		goto ap
	}
	ag = w
aq:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(V == 2) != 0 {
		goto ar
	}
as:
	cg = m.G1
	if cg == 0 {
		goto at
	}
e:
	aM = 1
	cq = m.G1
	if cq == aM {
		f = E
		g = C
		h = c
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = aM
		goto a
	}
	goto r
ab:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	bV = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	w = bU
	U = bV
	goto ac
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ai
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ah
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = U
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	goto e
ad:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	V = b2
	goto ae
af:
	aE = aC
	goto ag
ah:
	if aE != 0 {
		goto b
	}
	if w&3 != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if aF&31 != 2 {
		goto b
	}
	aG = 8194
	if aF&aG == aG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w+68))) = U
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	I = b5
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = I | 131072
	if I != aH {
		goto av
	}
aw:
	goto ai
av:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if I == W {
		goto ax
	}
	aI = W
ay:
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if W != I {
		I = W
		goto au
	}
	goto aw
ax:
	aI = aH
	goto ay
aj:
	m.StepsLeft = b - 1
	Fn4422(m, w, 5049, U)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ah = w
		ai = 0
		goto c
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5102(m, w, 2)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ca = m.G1
	if ca == aK {
		ah = w
		ai = aK
		goto c
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cd = *(*int32)(unsafe.Add(a, _consts[30]))
	ag = cd
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5099(m, ag, 25193039, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		ah = ag
		ai = 2
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cs = m.G1
	if cs == 2 {
		goto az
	}
	X = B
aA:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto aB
	}
	aN = 0
aC:
	if base.B2i32(cz == 0)|base.B2i32(aN == 0) != 0 {
		goto aD
	}
	aP = X
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cU = m.G1
	if cU == 1 {
		f = E
		g = C
		h = c
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = 2
		goto a
	}
	e = aR
	goto t
az:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	X = cy
	goto aA
aG:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + aQ
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = X
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aQ
	aR = 0
	goto f
aB:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aN = cG
	goto aC
aD:
	aO = 1
	m.StepsLeft = b - 1
	cH = Fn4464(m, X, aO, 10)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aO {
		goto aG
	}
	aP = cH
	goto aE
aF:
	aR = aP
	goto f
u:
	cW = m.G1
	if cW == 2 {
		goto aH
	}
	aj = e
	Y = 25267339
aI:
	c3 = m.G1
	if c3 == 2 {
		goto aJ
	}
	ak = 0
aK:
	da = m.G1
	aT = 0
	if base.B2i32(da == aT)|base.B2i32(ak == aT) != 0 {
		goto aL
	}
	al = Y
aM:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(ak == 1) != 0 {
		goto aN
	}
g:
	do = m.G1
	if do == 1 {
		f = e
		g = C
		h = c
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = 3
		goto a
	}
	goto v
aH:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aj = c1
	Y = c2
	goto aI
h:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aX
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aj
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 8
	goto g
aJ:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ak = c9
	goto aK
aL:
	m.StepsLeft = b - 1
	db = Fn10028(m, Y)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aW = Y
		aX = 0
		goto h
	}
	al = db
	goto aM
aN:
	aU = 0
	m.StepsLeft = b - 1
	Fn10996(m, aj, al, 7, aU, aU)
	a = m.M
	b = m.StepsLeft
	aV = 1
	de = m.G1
	if de == aV {
		aW = al
		aX = aV
		goto h
	}
	goto g
w:
	m.StepsLeft = b - 1
	dq = Fn10027(m, 25172560, 3)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		f = e
		g = C
		h = c
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = 4
		goto a
	}
	J = dq
	goto x
y:
	m.StepsLeft = b - 1
	Fn4500(m, e, J, 4671, -1)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		f = e
		g = J
		h = c
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = 5
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	dv = Fn10027(m, 25303893, 2)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		f = e
		g = J
		h = c
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = 6
		goto a
	}
	K = dv
	goto B
C:
	m.StepsLeft = b - 1
	Fn4500(m, e, K, 4671, -1)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		f = e
		g = K
		h = c
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = 7
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	dA = Fn10027(m, 25194581, 7)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		f = e
		g = K
		h = c
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = 8
		goto a
	}
	L = dA
	goto F
G:
	m.StepsLeft = b - 1
	Fn4500(m, e, L, 4667, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		f = e
		g = L
		h = c
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = 9
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	dF = Fn10027(m, 25186426, 7)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		f = e
		g = L
		h = c
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = 10
		goto a
	}
	Z = dF
	goto J
K:
	m.StepsLeft = b - 1
	Fn4500(m, e, Z, 4668, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		f = e
		g = Z
		h = c
		i = q
		j = r
		k = s
		l = t
		n = u
		o = v
		p = 11
		goto a
	}
	goto L
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = 0
	a1 = base.B2i32(aZ&8192 == a0)
	if a1 == a0 {
		goto aO
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+12)))
	am = dK
aP:
	an = base.B2i32(am <= 0)
	a2 = a1
	F = am
	goto N
aO:
	am = int32(uint32(aZ)>>15) & 127
	goto aP
O:
	if an != 0 {
		goto d
	}
	a3 = 0
	a4 = a3
	a5 = a3
	N = c + 12
	O = c + 20
	goto P
R:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dN&32 != 0 {
		goto aQ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(O)))
	a9 = dO
aR:
	dP = *(*int32)(unsafe.Add(a, uint32(a9+G)))
	aa = A
	P = dP
	H = base.B2i32(0 <= A+1073741824)
	goto S
aQ:
	a9 = N
	goto aR
T:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 12) != 0 {
		goto aS
	}
	at = aa
aT:
	eo = m.G1
	if eo != 0 {
		goto aU
	}
	bk = at >> 1
aV:
	ad = bk
	goto U
aS:
	ao = 0
	dS = m.G1
	if dS == 2 {
		goto aW
	}
	Q = A
	bb = ao
	bc = ao
aX:
	d0 = m.G1
	if d0 == 2 {
		goto aY
	}
	bd = ao
aZ:
	d7 = m.G1
	if d7 == 0 {
		goto a0
	}
	ab = bb
	ac = bc
a1:
	d9 = m.G1
	bf = 0
	if base.B2i32(d9 == bf)|base.B2i32(bd == bf) != 0 {
		goto a2
	}
	D = ab
a3:
	ec = m.G1
	if ec == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	en = m.G1
	if en == 1 {
		f = A
		g = aa
		h = c
		i = P
		j = G
		k = F
		l = N
		n = O
		o = H
		p = 12
		goto a
	}
	at = bj
	goto aT
aW:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ap)))
	dY = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Q = dX
	bb = dY
	bc = dZ
	goto aX
a5:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ac
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bj = 0
	goto i
aY:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bd = d6
	goto aZ
a0:
	be = Q >> 31
	d8 = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = d8
	ac = be ^ Q - be
	goto a1
a2:
	aq = 1
	m.StepsLeft = b - 1
	ea = Fn4236(m, ab, aq, aq)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == aq {
		goto a5
	}
	D = ea
	goto a3
a4:
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if ar&16384 != 0 {
		goto a6
	}
	ed = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ac
	bh = ar
	bi = 1
a7:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = bi
	if Q < 0 {
		goto a8
	}
a9:
	bj = D
	goto i
a6:
	bg = ar&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	bh = bg
	bi = ac
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(D))) = bh & -8193
	goto a9
aU:
	bk = at
	goto aV
V:
	m.StepsLeft = b - 1
	eq = Fn10017(m, P)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		f = A
		g = ad
		h = c
		i = P
		j = G
		k = F
		l = N
		n = O
		o = H
		p = 13
		goto a
	}
	ae = eq
	goto W
X:
	bl = 0
	et = m.G1
	if et == 2 {
		goto ba
	}
	au = B
	av = ae
	aw = 3
	ax = 1
	bm = bl
bb:
	eD = m.G1
	if eD == 2 {
		goto bc
	}
	bn = bl
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
	ay = aw
	az = bm
bf:
	eM = m.G1
	bo = 0
	if base.B2i32(eM == bo)|base.B2i32(bn == bo) != 0 {
		goto bg
	}
bh:
	eO = m.G1
	if eO == 0 {
		goto bi
	}
j:
	eY = m.G1
	if eY == 1 {
		f = A
		g = ad
		h = c
		i = ae
		j = G
		k = F
		l = N
		n = O
		o = H
		p = 14
		goto a
	}
	goto Y
ba:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 20
	ex = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	ez = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(R)+16))
	au = ey
	av = ez
	aw = eA
	ax = eB
	bm = eC
	goto bb
bj:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(T))) = au
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = az
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 20
	goto j
bc:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bn = eJ
	goto bd
be:
	eL = m.G0
	S = eL - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aw
	ay = S + 8
	az = S
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn10996(m, au, av, 9, ay, ax)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto bj
	}
	goto bh
bi:
	m.G0 = az + 16
	goto j
Z:
	aA = A + 1
	e0 = base.B2i32(F != aA)
	if F != aA {
		A = aA
		a6 = e0
		a7 = ae
		G = G + 4
		a8 = H
		goto Q
	}
	goto d
aa:
	m.StepsLeft = b
	return B
}
func Fn10259(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, a6, a7, a8, a9, ba, d, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, f, U, ao, ap, aq, ar, as, at, au, av, aw, ax, bn int32
	var bo, bp, bq, br, bs, bt, o, bu, bv, ay, az, bw, bx, by, bz, bA int32
	var V, aA, W, aB, aC, aD, aE, g, k, p, u, aF, X, Y, aG, aH int32
	var Z, aa, v, w, bB, aI, q, ab, bC, aJ, ac, i, bD, aK, aL, bE int32
	var ad, j, x, bF, aM, ae, af, l, n, bG, bH, bI, y, bJ, aN, ag int32
	var bK, bL, bM, bN, bO, z, bP, bQ, bR, bS, ah, ai, aj, aO, bT, bU int32
	var bV, bW, bX, bY, bZ, aP, b0, b1, ak, b2, aQ, b3, b4, A, b5, aR int32
	var b6, b7, B, b8, b9, ca, cb, cc, cd, ce, C, cf, cg, ch, aS, ci int32
	var D, cj, ck, aT, E, cl, cm, r, cn, co, aU, cp, aV, cq, h, aW int32
	var s, t, cr, cs, F, ct, cu, cv, aX, cw, aY, cx, cy, cz, aZ, cA int32
	var G, a0, cB, al, H, am, cC, cD, I, J, K, L, cE, cF, a1, cG int32
	var N, O, P, Q, R, S, cH, cI, cJ, cK, cL, cM, e, cN, cO, cP int32
	var a2, T, cQ, a3, a4, a5, an, cR, cS int64
	c = 0
	a2 = 0
	a6 = m.G1
	if a6 == 2 {
		goto d
	}
	f = l0
	U = c
	ao = c
	ap = c
	aq = c
	ar = c
	as = c
	at = c
	au = c
	av = c
	aw = c
	ax = c
e:
	bn = m.G1
	if bn == 2 {
		goto f
	}
	o = c
g:
	bu = m.G1
	if bu == 0 {
		goto h
	}
	aD = f
	aE = U
	g = ap
	k = aq
	p = at
	u = au
	aF = av
	a3 = a2
	X = ax
	a4 = a2
i:
	Y = aD
	aG = aE
	aH = ao
	Z = ar
	aa = as
	v = aF
	w = aw
	a5 = a3
	an = a4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = m.G1
	if bB == 0 {
		goto k
	}
	q = Y
	ab = aG
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ac = ab
	i = aH
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	ad = ac
	j = Z
	x = aa
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	af = ad
	l = x
	n = w
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	y = af
t:
	bJ = m.G1
	aN = 0
	if base.B2i32(bJ == aN)|base.B2i32(o == aN) != 0 {
		goto u
	}
	D = y
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	aT = D
x:
	E = aT
y:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	r = i
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
	aV = E
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	h = aV
	aW = r
	s = l
	t = n
E:
	cr = m.G1
	if cr == 0 {
		goto F
	}
	F = aW
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(o == 2) != 0 {
		goto H
	}
	aX = F
I:
	cw = m.G1
	if cw == 0 {
		goto J
	}
	al = h
	H = aX
	am = j
K:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 3) != 0 {
		goto L
	}
M:
	I = H
	J = am
	K = s
	L = t
b:
	cE = m.G1
	if cE == 0 {
		goto N
	}
O:
	cG = m.G1
	if cG == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 48
	ba = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bb
	U = bm
	ao = bc
	ap = bd
	aq = be
	ar = bf
	as = bg
	at = bh
	au = bi
	av = bj
	aw = bk
	ax = bl
	goto e
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = S
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = X
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 48
	m.StepsLeft = b
	return 0
f:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	o = bt
	goto g
h:
	bv = m.G0
	ay = 16
	az = bv - ay
	m.G0 = az
	bw = *(*int32)(unsafe.Add(a, uint32(f+140)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+28)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+ay)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+220)))
	bA = *(*int32)(unsafe.Add(a, _consts[52]))
	T = *(*int64)(unsafe.Add(a, uint32(bA+192)))
	V = f + 152
	cQ = *(*int64)(unsafe.Add(a, uint32(V)))
	if T != cQ {
		goto Q
	}
	aB = U
R:
	aC = f + 132
	aD = aC
	aE = aB
	g = az
	k = aC
	p = bz
	u = V
	aF = 0
	a3 = T
	X = f + 136
	a4 = T
	goto i
Q:
	*(*int64)(unsafe.Add(a, uint32(V))) = T
	aA = f + 136
	W = f + 132
	*(*int32)(unsafe.Add(a, uint32(aA))) = W
	*(*int32)(unsafe.Add(a, uint32(W))) = W
	aB = aA
	goto R
k:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a5 != an {
		goto S
	}
T:
	q = aI
	ab = base.B2i32(aI == k)
	goto l
S:
	*(*int64)(unsafe.Add(a, uint32(u))) = an
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	*(*int32)(unsafe.Add(a, uint32(k))) = k
	goto T
m:
	if ab != 0 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ac = base.B2i32(aJ == 0)
	i = aJ
	goto n
o:
	if ac != 0 {
		I = i
		J = Z
		K = aa
		L = w
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+28)))
	aL = aK + 244
	bE = *(*int32)(unsafe.Add(a, uint32(aL)))
	ad = aK
	j = aL
	x = base.B2i32(bE == 2)
	goto p
q:
	if x != 0 {
		h = ad
		aW = i
		s = x
		t = w
		goto E
	}
	aM = q + 12
	ae = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	af = ae
	l = aM
	n = base.B2i32(ae != 2)
	goto r
s:
	if n != 0 {
		E = af
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i+24)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	y = bI
	goto t
u:
	ag = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	ah = y
	ai = p
	aj = ag
	aO = ag
V:
	bT = m.G1
	if bT == 2 {
		goto W
	}
	aP = ag
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	ak = aO
Z:
	b2 = m.G1
	aQ = 0
	if base.B2i32(b2 == aQ)|base.B2i32(aP == aQ) != 0 {
		goto aa
	}
	A = aj
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ci = m.G1
	if ci == 1 {
		N = y
		O = i
		P = j
		Q = l
		R = n
		S = 0
		goto a
	}
	D = aS
	goto v
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ah = bP
	ai = bQ
	aj = bS
	aO = bR
	goto V
ad:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aj
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	aS = 0
	goto c
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aP = bZ
	goto X
Y:
	b1 = *(*int32)(unsafe.Add(a, _consts[82]))
	ak = b1
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn5675(m, ak, 12, 27874092)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ad
	}
	A = b3
	goto ab
ac:
	aR = A + 20
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if b6&1 == 0 {
		goto ae
	}
	B = aR
af:
	*(*int32)(unsafe.Add(a, uint32(B))) = ah
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(B+8))) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(B+4))) = ai
	aS = A
	goto c
ae:
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	B = b7
	goto af
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	ck = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = ck
	goto x
z:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	r = cm
	goto A
B:
	m.StepsLeft = b - 1
	co = Fn9259(m, r, E, p)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cp = m.G1
	if cp == aU {
		N = E
		O = r
		P = j
		Q = l
		R = n
		S = aU
		goto a
	}
	aV = co
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	I = r
	J = j
	K = l
	L = n
	goto b
F:
	cs = *(*int32)(unsafe.Add(a, uint32(h+180)))
	F = cs
	goto G
H:
	m.StepsLeft = b - 1
	cu = Fn4046(m, F, p)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		N = h
		O = F
		P = j
		Q = s
		R = t
		S = 2
		goto a
	}
	aX = cu
	goto I
J:
	aY = h + 160
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	cy = cx & 127
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(h+24)))
	aZ = cz + 16
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cA | 2
	G = *(*int32)(unsafe.Add(a, uint32(h+192)))
	a0 = base.B2i32(G == 0)
	if G == 0 {
		I = G
		J = a0
		K = s
		L = t
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h+196)))
	al = cB
	H = G
	am = a0
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		N = al
		O = H
		P = am
		Q = s
		R = t
		S = 3
		goto a
	}
	goto M
N:
	cR = *(*int64)(unsafe.Add(a, uint32(u)))
	cF = *(*int32)(unsafe.Add(a, _consts[52]))
	a1 = cF + 192
	cS = *(*int64)(unsafe.Add(a, uint32(a1)))
	Y = q
	aG = a1
	aH = I
	Z = J
	aa = K
	v = v + 1
	w = L
	a5 = cR
	an = cS
	goto j
P:
	m.G0 = g + 16
	m.StepsLeft = b
	return v
}
func Fn10851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bt, bu, bv, bw, bx, r, by, bz, bA, bB, bC, bD, l, ac, ad int32
	var aA, aB, d, bE, bF, bG, bH, bI, bJ, bK, e, bL, bM, aC, bN, bO int32
	var c, s, ae, q, bP, bQ, D, bR, aD, bS, bT, aE, bU, bV, E, bW int32
	var af, y, bX, ag, aF, bY, bZ, ah, aG, b0, b1, ai, aH, b2, b3, aI int32
	var F, b4, aj, aJ, f, b5, aK, b6, b7, b8, b9, ca, aL, cb, cc, z int32
	var aM, cd, ce, cf, cg, ch, ci, cj, aN, ck, cl, ak, cm, aO, cn, co int32
	var aP, cp, cq, cr, cs, ct, cu, cv, aQ, cw, cx, cy, aR, aS, cz, p int32
	var cA, aT, cB, cC, al, cD, am, cE, cF, cG, cH, cI, an, cJ, cK, cL int32
	var ao, n, aU, cM, cN, cO, cP, cQ, cR, cS, ap, cT, cU, aq, aV, G int32
	var cV, cW, cX, aW, cY, cZ, ar, c0, H, c1, c2, aX, c3, aY, c4, aZ int32
	var a0, c5, c6, c7, c8, c9, da, as, db, dc, dd, a1, de, t, df, dg int32
	var dh, I, di, dj, dk, dl, at, dm, a2, au, dn, av, do, dp, dq, dr int32
	var ds, a3, dt, du, a4, a5, dv, dw, dx, dy, dz, dA, dB, a6, dC, dD int32
	var a7, dE, J, K, dF, dG, a8, L, dH, a9, dI, dJ, ba, aw, dK, dL int32
	var dM, dN, dO, dP, dQ, bb, dR, dS, dT, bc, dU, o, dV, dW, dX, dY int32
	var bd, u, N, dZ, ax, d0, O, A, B, d1, d2, d3, P, d4, d5, be int32
	var v, Q, R, S, bf, d6, bg, T, U, V, W, d7, d8, d9, X, ea int32
	var eb, ay, ec, ed, ee, ef, eg, bh, eh, ei, bi, bj, ej, ek, el, em int32
	var en, eo, ep, bk, eq, er, bl, es, Y, Z, et, eu, bm, aa, ev, bn int32
	var ew, ex, bo, az, ey, ez, eA, eB, eC, eD, eE, bp, eF, eG, eH, bq int32
	var eI, w, eJ, eK, eL, eM, eN, eO, br, ab, eP, bs, eQ, eR, eS, g int32
	var h, i, j, k, eT, eU, eV, eW, eX, eY, x, eZ, e0, e1 int32
	C = 0
	bt = m.G1
	if bt == 2 {
		goto r
	}
	l = l0
	ac = l1
	ad = l2
	aA = C
	aB = C
	d = C
s:
	bE = m.G1
	if bE == 2 {
		goto t
	}
	e = C
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	c = ac
	s = ad
	ae = aA
	q = aB
w:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	D = ae
y:
	bR = m.G1
	aD = 0
	if base.B2i32(bR == aD)|base.B2i32(e == aD) != 0 {
		goto z
	}
	aE = D
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	f = aE
C:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	p = l
E:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	al = s
G:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	t = al
I:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	I = p
K:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
M:
	dk = m.G1
	if dk == 0 {
		goto N
	}
	at = I
O:
	dm = m.G1
	if dm == 0 {
		goto P
	}
	au = at
Q:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	o = t
S:
	dV = m.G1
	if dV == 0 {
		goto T
	}
	u = au
	N = f
U:
	dZ = m.G1
	if dZ == 0 {
		goto V
	}
	O = o
	A = N
	B = d
W:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
	P = O
Y:
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	be = u
aa:
	v = be
	Q = P
	R = A
	S = B
c:
	if v != 0 {
		goto ab
	}
	bf = c + 16
ac:
	d6 = m.G1
	if d6 != 0 {
		goto ad
	}
	bg = bf
ae:
	T = Q
	U = R
	V = S
	W = bg
d:
	d7 = m.G1
	if d7 == 0 {
		goto af
	}
	X = W
ag:
	ea = m.G1
	if ea|X == 0 {
		ab = c + 16
		goto e
	}
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
	w = X
ai:
	eJ = m.G1
	if eJ == 0 {
		goto aj
	}
ak:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
	br = c
am:
	ab = br
e:
	eP = m.G1
	if eP == 0 {
		goto an
	}
b:
	eS = m.G1
	if eS == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l = by
	ac = bD
	ad = bz
	aA = bA
	aB = bB
	d = bC
	goto s
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = k
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 24
	m.StepsLeft = b
	return 0
t:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	e = bK
	goto u
v:
	bM = m.G0
	aC = bM - 16
	m.G0 = aC
	bN = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	c = bN
	s = bO
	ae = base.B2i32(base.B2i32(l&14 == 10)&base.B2i32(174 < uint32(l)) == 0)
	q = aC
	goto w
x:
	if ae != 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bQ&30 != 2 {
		goto b
	}
	D = q + 11
	goto y
z:
	m.StepsLeft = b - 1
	bS = Fn10634(m, c, D)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		g = l
		h = s
		i = D
		j = d
		k = 0
		goto a
	}
	aE = bS
	goto A
B:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	if bV != 0 {
		goto b
	}
	E = 0
	bW = m.G0
	af = bW - 16
	if 174 < uint32(l) {
		goto ap
	}
	y = l
aq:
	if y == 0 {
		aj = E
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(bX) <= uint32(y) {
		aj = E
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ag
	aF = ag + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if bY&1 == 0 {
		goto ar
	}
	ah = aF
as:
	aG = int32(uint32(y) >> 9)
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(b0) <= uint32(aG) {
		F = E
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(b1+aG<<2)))
	if ai == 0 {
		F = E
		goto g
	}
	aH = ai + 20
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if b2&1 == 0 {
		goto at
	}
	aI = aH
au:
	F = aI + y&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = af + 12
	if F == 0 {
		goto av
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aj = b4
f:
	aJ = aj
aw:
	f = aJ
	goto C
ap:
	y = int32(uint32(l) >> 4)
	goto aq
ar:
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	ah = bZ
	goto as
at:
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = b3
	goto au
av:
	aJ = 0
	goto aw
D:
	aK = 0
	b6 = m.G1
	if b6 == 2 {
		goto ax
	}
	z = s
	aM = aK
ay:
	cd = m.G1
	if cd == 2 {
		goto az
	}
	aN = aK
aA:
	ck = m.G1
	if ck == 0 {
		goto aB
	}
	ak = aM
aC:
	cm = m.G1
	aO = 0
	if base.B2i32(cm == aO)|base.B2i32(aN == aO) != 0 {
		goto aD
	}
	aP = z
aE:
	cp = m.G1
	if cp == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = 1
	cz = m.G1
	if cz == aS {
		g = l
		h = s
		i = f
		j = d
		k = aS
		goto a
	}
	p = aR
	goto E
ax:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	cc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	z = cb
	aM = cc
	goto ay
aG:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = z
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ak
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aR = 0
	goto h
az:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aN = cj
	goto aA
aB:
	m.StepsLeft = b - 1
	cl = Fn7656(m, z)
	a = m.M
	b = m.StepsLeft
	ak = cl
	goto aC
aD:
	m.StepsLeft = b - 1
	cn = Fn9591(m, ak, z)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aG
	}
	aP = cn
	goto aE
aF:
	aR = aP
	goto h
F:
	aT = 2
	m.StepsLeft = b - 1
	cB = Fn9599(m, p, 25336298, aT)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		g = p
		h = s
		i = f
		j = d
		k = aT
		goto a
	}
	al = cB
	goto G
H:
	am = 0
	cE = m.G1
	if cE == 2 {
		goto aH
	}
	ao = p
	n = f
	aU = am
aI:
	cM = m.G1
	if cM == 2 {
		goto aJ
	}
	ap = am
aK:
	cT = m.G1
	if cT == 0 {
		goto aL
	}
	aV = am
	G = aU
aM:
	cV = m.G1
	if cV == 0 {
		goto aN
	}
aO:
	cX = m.G1
	aW = 0
	if base.B2i32(cX == aW)|base.B2i32(ap == aW) != 0 {
		goto aP
	}
	ar = n
aQ:
	c0 = m.G1
	if c0 == 0 {
		goto aR
	}
aS:
	H = ar
aT:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(ap == 1) != 0 {
		goto aU
	}
	aY = H
aV:
	c4 = m.G1
	if c4 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = m.G1
	if de == 1 {
		g = p
		h = al
		i = f
		j = d
		k = 3
		goto a
	}
	t = a1
	goto I
aH:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	cK = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = cJ
	n = cK
	aU = cL
	goto aI
j:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = a0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = G
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	a1 = 0
	goto i
aJ:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ap = cS
	goto aK
aL:
	cU = m.G0
	aq = cU - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = n
	aV = base.B2i32(n == 0)
	G = aq
	goto aM
aN:
	if aV != 0 {
		goto k
	}
	if n&3 != 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if cW&31 == 5 {
		H = n
		goto aT
	}
k:
	goto aO
aP:
	m.StepsLeft = b - 1
	cY = Fn7699(m, n, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aZ = n
		a0 = 0
		goto j
	}
	ar = cY
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ar
	goto aS
aU:
	m.StepsLeft = b - 1
	c2 = Fn9688(m, ao, H)
	a = m.M
	b = m.StepsLeft
	aX = 1
	c3 = m.G1
	if c3 == aX {
		aZ = H
		a0 = aX
		goto j
	}
	aY = c2
	goto aV
aW:
	m.G0 = G + 16
	a1 = aY
	goto i
J:
	m.StepsLeft = b - 1
	dg = Fn9553(m, p)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		g = p
		h = t
		i = f
		j = d
		k = 4
		goto a
	}
	I = dg
	goto K
L:
	m.StepsLeft = b - 1
	Fn10778(m, c, I)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		g = I
		h = t
		i = f
		j = d
		k = 5
		goto a
	}
	goto M
N:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	at = base.B2i32(dl&1 == 0)
	goto O
P:
	if at == 0 {
		goto aX
	}
aY:
	T = t
	U = f
	V = d
	W = c + 16
	goto d
aZ:
	au = a2
	goto Q
aX:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if a2 != 0 {
		goto aZ
	}
	goto aY
R:
	av = 0
	do = m.G1
	if do == 2 {
		goto a0
	}
	a4 = av
	a5 = av
a1:
	dv = m.G1
	if dv == 2 {
		goto a2
	}
	a6 = av
a3:
	dC = m.G1
	if dC == 0 {
		goto a4
	}
	J = a4
	K = a5
a5:
	dF = m.G1
	if dF == 0 {
		goto a6
	}
	L = J
a7:
	dH = m.G1
	a9 = 0
	if base.B2i32(dH == a9)|base.B2i32(a6 == a9) != 0 {
		goto a8
	}
	ba = L
a9:
	aw = ba
l:
	dK = m.G1
	if dK == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dU = m.G1
	if dU == 1 {
		g = au
		h = t
		i = f
		j = d
		k = 6
		goto a
	}
	o = bc
	goto S
a0:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(a3)))
	du = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = dt
	a5 = du
	goto a1
bb:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = L
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = K
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	bc = 0
	goto m
a2:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	a6 = dB
	goto a3
a4:
	dD = m.G0
	a7 = dD - 16
	m.G0 = a7
	dE = *(*int32)(unsafe.Add(a, _consts[63]))
	J = dE
	K = a7
	goto a5
a6:
	if J == 0 {
		goto bc
	}
	dG = *(*int32)(unsafe.Add(a, _consts[64]))
	if dG == 0 {
		aw = J
		goto l
	}
	m.StepsLeft = b - 1
	a8 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a8
	L = a8
	goto a7
bc:
	aw = 28502544
	goto l
a8:
	m.StepsLeft = b - 1
	dI = Fn11228(m, L)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto bb
	}
	ba = dI
	goto a9
ba:
	m.G0 = K + 16
	bc = aw
	goto m
T:
	if o == 0 {
		goto n
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(o+72))))
	if dW != 0 {
		goto n
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(o+73))))
	if dX == 0 {
		T = o
		U = f
		V = d
		W = c + 16
		goto d
	}
n:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bd = 0
	u = bd
	N = base.B2i32(dY&1 == bd)
	goto U
V:
	if N != 0 {
		v = u
		Q = o
		R = N
		S = d
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if ax == 0 {
		v = u
		Q = o
		R = ax
		S = d
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(o)))
	O = d0
	A = ax
	B = q + 12
	goto W
X:
	m.StepsLeft = b - 1
	d2 = Fn9464(m, A, O, B)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		g = u
		h = O
		i = A
		j = B
		k = 7
		goto a
	}
	P = d2
	goto Y
Z:
	if P == 0 {
		v = u
		Q = P
		R = A
		S = B
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = d5
	goto aa
ab:
	bf = v
	goto ac
ad:
	bg = v
	goto ae
af:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(W+78))))
	if d8&1 != 0 {
		goto b
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	X = base.B2i32(d9&64 == 0)
	goto ag
ah:
	ay = 0
	ec = m.G1
	if ec == 2 {
		goto bd
	}
	bi = ay
	bj = ay
be:
	ej = m.G1
	if ej == 2 {
		goto bf
	}
	bk = ay
bg:
	eq = m.G1
	if eq == 0 {
		goto bh
	}
	Y = bi
	Z = bj
bi:
	et = m.G1
	if et == 0 {
		goto bj
	}
	aa = Y
bk:
	ev = m.G1
	bn = 0
	if base.B2i32(ev == bn)|base.B2i32(bk == bn) != 0 {
		goto bl
	}
	bo = aa
bm:
	az = bo
o:
	ey = m.G1
	if ey == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eI = m.G1
	if eI == 1 {
		g = X
		h = T
		i = U
		j = V
		k = 8
		goto a
	}
	w = bq
	goto ai
bd:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = eh
	bj = ei
	goto be
bo:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aa
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = Z
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 8
	bq = 0
	goto p
bf:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bk = ep
	goto bg
bh:
	er = m.G0
	bl = er - 16
	m.G0 = bl
	es = *(*int32)(unsafe.Add(a, _consts[63]))
	Y = es
	Z = bl
	goto bi
bj:
	if Y == 0 {
		goto bp
	}
	eu = *(*int32)(unsafe.Add(a, _consts[64]))
	if eu == 0 {
		az = Y
		goto o
	}
	m.StepsLeft = b - 1
	bm = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bm
	aa = bm
	goto bk
bp:
	az = 28502544
	goto o
bl:
	m.StepsLeft = b - 1
	ew = Fn11228(m, aa)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bo
	}
	bo = ew
	goto bm
bn:
	m.G0 = Z + 16
	bq = az
	goto p
aj:
	if w == 0 {
		goto q
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if eK != 0 {
		goto q
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	if eL == 0 {
		ab = c + 16
		goto e
	}
q:
	goto ak
al:
	m.StepsLeft = b - 1
	eN = Fn10707(m, c, w)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		g = w
		h = T
		i = U
		j = V
		k = 9
		goto a
	}
	br = eN
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(ab+56))) = 0
	bs = ab + 78
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	eR = eQ & 254
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(eR)
	goto b
ao:
	m.G0 = q + 16
	m.StepsLeft = b
	return 0
}
func Fn11018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bI, bJ, bK, bL, bM, f, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, c, l, n, i, j, P, ah, aW, aX, aY, ai, aZ, bZ int32
	var b0, b1, b2, b3, b4, b5, o, b6, b7, aj, a0, b8, I, Q, u, ak int32
	var b9, a1, d, J, ca, a2, cb, R, S, cc, a3, K, cd, ce, cf, cg int32
	var ch, p, ci, cj, ck, cl, cm, cn, co, al, L, am, a4, a5, T, U int32
	var cp, cq, cr, cs, ct, cu, cv, V, cw, cx, a6, W, X, cy, cz, Y int32
	var cA, a7, a8, cB, cC, N, cD, a9, Z, cE, ba, cF, bb, cG, q, cH int32
	var bc, cI, bd, an, ao, cJ, cK, cL, ap, cM, aq, ar, as, at, au, cN int32
	var cO, cP, cQ, cR, cS, r, cT, cU, cV, be, cW, bf, e, k, cX, cY int32
	var bg, cZ, bh, bi, O, aa, bj, av, ab, c0, c1, bk, c2, g, c3, c4 int32
	var ac, ad, bl, c5, c6, bm, bn, aw, ax, c7, c8, c9, ay, da, db, az int32
	var dc, aA, bo, dd, bp, de, aB, aC, aD, aE, aF, aG, df, bq, dg, dh int32
	var di, dj, dk, br, dl, dm, aH, bs, dn, do, dp, dq, dr, ds, dt, bt int32
	var du, dv, ae, dw, aI, aJ, dx, bu, dy, dz, dA, dB, dC, dD, dE, dF int32
	var bv, dG, dH, dI, dJ, dK, aK, aL, af, aM, aN, aO, dL, bw, dM, dN int32
	var dO, dP, dQ, bx, dR, dS, aP, by, dT, dU, dV, dW, dX, dY, dZ, bz int32
	var d0, d1, ag, d2, aQ, aR, d3, bA, d4, d5, d6, d7, d8, d9, ea, eb int32
	var bB, ec, ed, ee, ef, eg, v, w, x, y, s, z, eh, bC, bD, aS int32
	var bE, aT, aU, bF, bG, bH, ei, aV, ej, ek, el, A, B, C, D, E int32
	var F, G, H, em, en, eo, ep, eq, er, h, es, et, eu int32
	t = 0
	bI = m.G1
	if bI == 2 {
		goto i
	}
	c = l0
	l = l1
	n = l2
	i = l3
	j = l4
	P = l5
	ah = l6
	aW = t
	aX = t
	aY = t
	ai = t
	aZ = t
j:
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	o = t
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	I = aW
	Q = aX
	u = aY
	ak = aZ
n:
	b9 = m.G1
	if b9 == 0 {
		goto o
	}
	d = Q
	J = ai
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	R = I
	S = J
r:
	cc = m.G1
	a3 = 0
	if base.B2i32(cc == a3)|base.B2i32(o == a3) != 0 {
		goto s
	}
	bf = R
t:
	e = bf
	k = S
u:
	cX = m.G1
	if cX == 0 {
		goto v
	}
	av = n
	ab = i
w:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	g = ab
y:
	c3 = m.G1
	if c3 == 0 {
		goto z
	}
	aw = av
	ax = j
A:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	ay = c
C:
	da = m.G1
	if da == 0 {
		goto D
	}
	aB = ay
	aC = aw
	aD = g
	aE = ax
	aF = e
	aG = k
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	dK = m.G1
	if dK == 0 {
		goto H
	}
	aK = aB
	aL = aC
	af = aD
	aM = aE
	aN = aF
	aO = aG
I:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	eg = m.G1
	if eg == 0 {
		goto L
	}
	v = aK
	w = aL
	x = af
	y = aM
	s = aN
	z = aO
b:
	eh = m.G1
	if eh == 0 {
		goto M
	}
	bC = x
	bD = y
N:
	aS = v
	bE = w
	aT = bC
	aU = bD
	bF = s
	bG = d
	bH = z
O:
	ei = m.G1
	if ei != 0 {
		goto P
	}
	aV = P | 32
Q:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(o == 5) != 0 {
		goto R
	}
S:
	el = m.G1
	if el == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 48
	bM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bN
	l = bY
	n = bO
	i = bP
	j = bQ
	P = bR
	ah = bS
	aW = bT
	aX = bU
	aY = bV
	ai = bW
	aZ = bX
	goto j
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = H
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ak
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 48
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
	o = b5
	goto l
m:
	b7 = m.G0
	aj = b7 - 16
	m.G0 = aj
	*(*uint8)(unsafe.Add(a, uint32(c+85))) = uint8(P)
	a0 = c + 80
	b8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	I = aj
	Q = base.B2i32(n == 2961)
	u = aj
	ak = b8
	goto n
o:
	if Q != 0 {
		aS = c
		bE = n
		aT = i
		aU = j
		bF = I
		bG = Q
		bH = ai
		goto O
	}
	a1 = i + 1
	d = a1
	J = base.B2i32(255 < uint32(a1))
	goto p
q:
	if J == 0 {
		goto U
	}
	cb = base.B2i32(1073741824 <= uint32(d))
	if 1073741824 <= uint32(d) {
		aB = c
		aC = n
		aD = i
		aE = j
		aF = cb
		aG = J
		goto E
	}
	R = u + 12
	S = d << 2
	goto r
U:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	a2 = I - (d<<2+15)&-16
	m.G0 = a2
	e = a2
	k = J
	goto u
s:
	K = 0
	cd = m.G1
	if cd == 2 {
		goto V
	}
	al = R
	L = S
	am = 1
	a4 = K
	a5 = K
	T = K
	U = K
W:
	cp = m.G1
	if cp == 2 {
		goto X
	}
	V = K
Y:
	cw = m.G1
	if cw == 0 {
		goto Z
	}
	W = a4
	X = a5
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	Y = al
ac:
	cA = m.G1
	a7 = 0
	if base.B2i32(cA == a7)|base.B2i32(V == a7) != 0 {
		goto ad
	}
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	N = Y
ag:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
	Z = W
ai:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(V == 1) != 0 {
		goto aj
	}
	q = Z
ak:
	cH = m.G1
	if cH == 0 {
		goto al
	}
	an = T
	ao = U
am:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(V == 2) != 0 {
		goto an
	}
	ap = N
ao:
	cM = m.G1
	if cM == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cW = m.G1
	if cW == 1 {
		A = c
		B = n
		C = i
		D = j
		E = R
		F = d
		G = S
		H = 0
		goto a
	}
	bf = be
	goto t
V:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 28
	ch = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	cj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+24))
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = ci
	L = co
	am = cj
	a4 = ck
	a5 = cl
	T = cm
	U = cn
	goto W
d:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = au
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = at
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 28
	be = 0
	goto e
X:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	V = cv
	goto Y
Z:
	cx = m.G0
	a6 = cx - 16
	m.G0 = a6
	W = base.B2i32(0 <= L)
	X = a6
	goto aa
ab:
	if W != 0 {
		N = al
		goto ag
	}
	cz = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = cz
	goto ac
ad:
	a8 = 0
	m.StepsLeft = b - 1
	Fn5099(m, Y, 25357498, a8)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aq = Y
		ar = W
		as = T
		at = U
		au = a8
		goto d
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	a9 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a9
	Z = a9
	goto ai
aj:
	ba = 0
	m.StepsLeft = b - 1
	cF = Fn5661(m, Z, ba, 32794, 1610612736, ba, 16)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cG = m.G1
	if cG == bb {
		aq = N
		ar = Z
		as = T
		at = U
		au = bb
		goto d
	}
	q = cF
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5671(m, q)
	a = m.M
	b = m.StepsLeft
	bc = q + 12
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(cI)
	bd = q + 4
	*(*int64)(unsafe.Add(a, uint32(bd))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	an = bc
	ao = bd
	goto am
an:
	m.StepsLeft = b - 1
	cK = Fn5838(m, L)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aq = N
		ar = q
		as = an
		at = ao
		au = 2
		goto d
	}
	ap = cK
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = L
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(am)
	m.G0 = X + 16
	be = ap
	goto e
v:
	if n&1 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	cY = Fn10035(m, n)
	a = m.M
	b = m.StepsLeft
	bg = cY
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	cZ = base.B2i32(1073741824 <= uint32(i))
	if 1073741824 <= uint32(i) {
		aK = c
		aL = cZ
		af = i
		aM = j
		aN = e
		aO = k
		goto I
	}
	if i == 0 {
		goto f
	}
	bh = i << 2
	if bh == 0 {
		goto f
	}
	base.MemoryCopy(m, e+4, j, bh)
f:
	if l == 0 {
		goto g
	}
	if l&3 != 0 {
		goto g
	}
	O = l + 4
c:
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	bj = base.B2i32(aa == 0)
	if aa == 0 {
		v = c
		w = bj
		x = aa
		y = j
		s = e
		z = k
		goto b
	}
	av = bj
	ab = aa
	goto w
aq:
	bg = n<<8 | 14
	goto ar
g:
	switch l {
	case 0:
		O = 28518452
		goto c
	default:
	case 2:
		goto as
	case 6:
		goto at
	}
	if l&1 != 0 {
		goto au
	}
	bi = 28520028
av:
	O = bi
	goto c
at:
	O = 28518448
	goto c
as:
	O = 28518444
	goto c
au:
	bi = 28518380
	goto av
x:
	m.StepsLeft = b - 1
	c1 = Fn10906(m, ab, 2961, 0)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c2 = m.G1
	if c2 == bk {
		A = c
		B = av
		C = ab
		D = j
		E = e
		F = d
		G = k
		H = bk
		goto a
	}
	g = c1
	goto y
z:
	c4 = base.B2i32(g == 0)
	if g == 0 {
		v = c
		w = c4
		x = g
		y = j
		s = e
		z = k
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ad = base.B2i32(ac == 0)
	if ac == 0 {
		v = c
		w = ac
		x = g
		y = ad
		s = e
		z = k
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c5 = base.B2i32(bl&15 == 7)
	if bl&15 == 7 {
		v = c
		w = c5
		x = g
		y = ad
		s = e
		z = k
		goto b
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bm = c6 & 16
	if bm != 0 {
		v = c
		w = bm
		x = g
		y = ad
		s = e
		z = k
		goto b
	}
	bn = c + 80
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	aw = bn
	ax = ad
	goto A
B:
	m.StepsLeft = b - 1
	c8 = Fn10939(m, c, l, 2961, d, e, g, ah)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		A = c
		B = aw
		C = g
		D = ax
		E = e
		F = d
		G = k
		H = 2
		goto a
	}
	ay = c8
	goto C
D:
	db = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if db != 0 {
		goto aw
	}
ax:
	m.G0 = u + 16
	m.StepsLeft = b
	return ay
aw:
	az = u + 12
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if dc == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = bo
	if aA == bo {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	bp = aA + 4
	de = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, de, dd)
	a = m.M
	b = m.StepsLeft
h:
	goto ax
F:
	bq = 0
	dg = m.G1
	if dg == 2 {
		goto ay
	}
	aH = d
	bs = bq
az:
	dn = m.G1
	if dn == 2 {
		goto aA
	}
	bt = bq
aB:
	du = m.G1
	if du == 0 {
		goto aC
	}
	aI = aH
	aJ = bs
aD:
	dx = m.G1
	bu = 0
	if base.B2i32(dx == bu)|base.B2i32(bt == bu) != 0 {
		goto aE
	}
aF:
	dz = m.G1
	if dz == 0 {
		goto aG
	}
aH:
	dJ = m.G1
	if dJ == 1 {
		A = aB
		B = aC
		C = aD
		D = aE
		E = aF
		F = d
		G = aG
		H = 3
		goto a
	}
	goto G
ay:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	dm = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aH = dl
	bs = dm
	goto az
aI:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aI
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aJ
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	goto aH
aA:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bt = dt
	goto aB
aC:
	dv = m.G0
	ae = dv - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 4
	dw = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = dw
	aJ = ae
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5099(m, aI, 25350671, aJ)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aI
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bw = 0
	dM = m.G1
	if dM == 2 {
		goto aJ
	}
	aP = 4
	by = bw
aK:
	dT = m.G1
	if dT == 2 {
		goto aL
	}
	bz = bw
aM:
	d0 = m.G1
	if d0 == 0 {
		goto aN
	}
	aQ = aP
	aR = by
aO:
	d3 = m.G1
	bA = 0
	if base.B2i32(d3 == bA)|base.B2i32(bz == bA) != 0 {
		goto aP
	}
aQ:
	d5 = m.G1
	if d5 == 0 {
		goto aR
	}
aS:
	ef = m.G1
	if ef == 1 {
		A = aK
		B = aL
		C = af
		D = aM
		E = aN
		F = d
		G = aO
		H = 4
		goto a
	}
	goto K
aJ:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 8
	dQ = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bx)))
	dS = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aP = dR
	by = dS
	goto aK
aT:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aR
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 8
	goto aS
aL:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bz = dZ
	goto aM
aN:
	d1 = m.G0
	ag = d1 - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	d2 = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = d2
	aR = ag
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5099(m, aQ, 25350671, aR)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bC = d
	bD = s
	goto N
P:
	aV = bE
	goto Q
R:
	m.StepsLeft = b - 1
	Fn11171(m, aS, aT, aU, l, aV)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		A = aS
		B = aV
		C = aT
		D = aU
		E = bF
		F = bG
		G = bH
		H = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, b2, b3, b4, b5, b6, f, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, e, o, Z, l, d, aq, S, k, ar, a4, a5 int32
	var a6, a7, a8, cl, cm, cn, co, cp, cq, cr, p, cs, ct, as, a9, ba int32
	var bb, bc, cu, bd, be, c, aa, i, at, au, cv, bf, cw, cx, q, cy int32
	var r, cz, bg, bh, cA, n, cB, cC, bi, cD, h, cE, y, cF, cG, bj int32
	var T, j, z, cH, bk, ab, ac, cI, U, cJ, cK, cL, cM, cN, s, cO int32
	var cP, cQ, cR, cS, cT, cU, av, V, aw, bl, bm, ad, ae, cV, cW, cX int32
	var cY, cZ, c0, c1, af, c2, c3, bn, ag, ah, c4, c5, ai, c6, bo, bp int32
	var c7, c8, W, c9, bq, aj, da, br, db, bs, dc, t, dd, bt, de, bu int32
	var ax, ay, df, dg, dh, az, di, aA, aB, aC, aD, aE, dj, dk, dl, dm int32
	var dn, do, u, dp, dq, dr, bv, ds, bw, ak, v, dt, du, bx, X, dv int32
	var by, aF, aG, bz, dw, bA, al, am, aH, aI, dx, bB, dy, dz, dA, dB int32
	var dC, A, dD, dE, dF, dG, dH, dI, aJ, aK, aL, aM, Y, bC, dJ, dK int32
	var dL, dM, dN, dO, dP, bD, dQ, dR, aN, aO, dS, bE, dT, dU, bF, dV int32
	var dW, dX, dY, dZ, d0, d1, B, d2, d3, d4, bG, d5, bH, d6, aP, d7 int32
	var aQ, bI, d8, bJ, d9, C, D, E, F, w, G, H, ea, aR, aS, aT int32
	var aU, an, aV, aW, eb, bK, ec, ed, ee, ef, eg, bL, eh, ei, aX, bM int32
	var ej, ek, el, em, en, eo, ep, bN, eq, er, ao, es, aY, aZ, et, bO int32
	var eu, ev, ew, ex, ey, ez, eA, eB, bP, eC, eD, eE, eF, eG, bQ, bR int32
	var a0, bS, bT, bU, bV, eH, bW, eI, eJ, eK, eL, eM, bX, eN, eO, a1 int32
	var bY, eP, eQ, eR, eS, eT, eU, eV, bZ, eW, eX, ap, eY, a2, a3, eZ int32
	var b0, e0, e1, e2, e3, e4, e5, e6, e7, b1, e8, e9, fa, fb, fc, I int32
	var J, K, L, N, O, P, Q, R, fd, fe, ff, fg, fh, fi, g, fj int32
	var fk, fl int32
	x = 0
	b2 = m.G1
	if b2 == 2 {
		goto h
	}
	e = l0
	o = l1
	Z = l2
	l = l3
	d = l4
	aq = l5
	S = l6
	k = l7
	ar = l8
	a4 = x
	a5 = x
	a6 = x
	a7 = x
	a8 = x
i:
	cl = m.G1
	if cl == 2 {
		goto j
	}
	p = x
k:
	cs = m.G1
	if cs == 0 {
		goto l
	}
	c = a4
	aa = a5
	i = a6
	at = a7
	au = a8
m:
	cv = m.G1
	bf = 0
	if base.B2i32(cv == bf)|base.B2i32(p == bf) != 0 {
		goto n
	}
	q = aa
o:
	cy = m.G1
	if cy != 0 {
		goto p
	}
	r = base.B2i32(q&-3 == 0)
q:
	cz = m.G1
	if cz == 0 {
		goto r
	}
	n = S
s:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	h = o
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
	T = n
	j = k
	z = q
w:
	cH = m.G1
	if cH == 0 {
		goto x
	}
	ab = T
	ac = i
y:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(p == 2) != 0 {
		goto z
	}
	bw = ac
A:
	ak = ab
	v = bw
B:
	dt = m.G1
	if dt == 0 {
		goto C
	}
	al = e
	am = h
	aH = d
	aI = z
D:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(p == 3) != 0 {
		goto E
	}
	bH = j
F:
	d6 = m.G1
	if d6 == 0 {
		goto G
	}
H:
	C = al
	D = am
	E = aH
	F = ak
	w = bH
	G = aI
	H = v
b:
	ea = m.G1
	if ea == 0 {
		goto I
	}
	aR = C
	aS = D
	aT = E
	aU = F
	an = w
	aV = G
	aW = H
J:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(p == 4) != 0 {
		goto K
	}
L:
	eG = m.G1
	if eG == 0 {
		goto M
	}
	bQ = aR
	bR = aS
	a0 = aT
	bS = aU
	bT = an
	bU = aV
	bV = aW
N:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(p == 5) != 0 {
		goto O
	}
P:
	fc = m.G1
	if fc == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 56
	b6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = b7
	o = ck
	Z = b8
	l = b9
	d = ca
	aq = cb
	S = cc
	k = cd
	ar = ce
	a4 = cf
	a5 = cg
	a6 = ch
	a7 = ci
	a8 = cj
	goto i
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = R
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = au
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 56
	m.StepsLeft = b
	return 0
j:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	p = cr
	goto k
l:
	ct = m.G0
	as = ct - 48
	m.G0 = as
	a9 = l & 1
	ba = 0
	bb = base.B2i32(a9 == ba)
	if bb == ba {
		goto R
	}
	m.StepsLeft = b - 1
	cu = Fn10035(m, l)
	a = m.M
	b = m.StepsLeft
	bd = bb
	be = cu
S:
	c = as
	aa = be
	i = as
	at = bd
	au = a9
	goto m
R:
	bc = l << 8
	bd = bc
	be = bc | 14
	goto S
n:
	m.StepsLeft = b - 1
	cw = Fn11062(m, e, o, Z, aa, 6)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		I = e
		J = o
		K = d
		L = S
		N = k
		O = aa
		P = i
		Q = at
		R = 0
		goto a
	}
	q = cw
	goto o
p:
	r = at
	goto q
r:
	if r != 0 {
		C = e
		D = o
		E = d
		F = S
		w = k
		G = q
		H = i
		goto b
	}
	bg = 0
	if q != 10 {
		goto T
	}
	bh = bg
U:
	cA = base.B2i32(bg < S) | bh
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cA)
	n = c + 12
	goto s
T:
	bh = 2
	goto U
t:
	m.StepsLeft = b - 1
	cC = Fn10906(m, o, 2961, n)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cD = m.G1
	if cD == bi {
		I = e
		J = o
		K = d
		L = n
		N = k
		O = q
		P = i
		Q = r
		R = bi
		goto a
	}
	h = cC
	goto u
v:
	if h == 0 {
		C = e
		D = h
		E = d
		F = n
		w = k
		G = q
		H = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if y == 0 {
		C = e
		D = h
		E = d
		F = n
		w = k
		G = y
		H = i
		goto b
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cF&15 == 7 {
		C = e
		D = h
		E = d
		F = n
		w = k
		G = y
		H = i
		goto b
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if cG&16 != 0 {
		C = e
		D = h
		E = d
		F = n
		w = k
		G = y
		H = i
		goto b
	}
	bj = d + 1
	T = base.B2i32(255 < uint32(bj))
	j = bj
	z = y
	goto w
x:
	if T == 0 {
		goto V
	}
	if 1073741824 <= uint32(j) {
		aR = e
		aS = h
		aT = d
		aU = T
		an = j
		aV = z
		aW = i
		goto J
	}
	ab = j << 2
	ac = c + 8
	goto y
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bk = i - (j<<2+15)&-16
	m.G0 = bk
	ak = T
	v = bk
	goto B
z:
	U = 0
	cJ = m.G1
	if cJ == 2 {
		goto W
	}
	av = ac
	V = ab
	aw = 1
	bl = U
	bm = U
	ad = U
	ae = U
X:
	cV = m.G1
	if cV == 2 {
		goto Y
	}
	af = U
Z:
	c2 = m.G1
	if c2 == 0 {
		goto aa
	}
	ag = bl
	ah = bm
ab:
	c4 = m.G1
	if c4 == 0 {
		goto ac
	}
	ai = av
ad:
	c6 = m.G1
	bo = 0
	if base.B2i32(c6 == bo)|base.B2i32(af == bo) != 0 {
		goto ae
	}
af:
	c8 = m.G1
	if c8 == 0 {
		goto ag
	}
	W = ai
ah:
	c9 = m.G1
	if c9 == 0 {
		goto ai
	}
	aj = ag
aj:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(af == 1) != 0 {
		goto ak
	}
	t = aj
al:
	dd = m.G1
	if dd == 0 {
		goto am
	}
	ax = ad
	ay = ae
an:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(af == 2) != 0 {
		goto ao
	}
	az = W
ap:
	di = m.G1
	if di == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ds = m.G1
	if ds == 1 {
		I = e
		J = h
		K = d
		L = ab
		N = j
		O = z
		P = ac
		Q = r
		R = 2
		goto a
	}
	bw = bv
	goto A
W:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 28
	cN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = cO
	V = cU
	aw = cP
	bl = cQ
	bm = cR
	ad = cS
	ae = cT
	goto X
c:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aE
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aD
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 28
	bv = 0
	goto d
Y:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	af = c1
	goto Z
aa:
	c3 = m.G0
	bn = c3 - 16
	m.G0 = bn
	ag = base.B2i32(0 <= V)
	ah = bn
	goto ab
ac:
	if ag != 0 {
		W = av
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = c5
	goto ad
ae:
	bp = 0
	m.StepsLeft = b - 1
	Fn5099(m, ai, 25357498, bp)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		aA = ai
		aB = ag
		aC = ad
		aD = ae
		aE = bp
		goto c
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	bq = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bq
	aj = bq
	goto aj
ak:
	br = 0
	m.StepsLeft = b - 1
	db = Fn5661(m, aj, br, 32794, 1610612736, br, 16)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dc = m.G1
	if dc == bs {
		aA = W
		aB = aj
		aC = ad
		aD = ae
		aE = bs
		goto c
	}
	t = db
	goto al
am:
	m.StepsLeft = b - 1
	Fn5671(m, t)
	a = m.M
	b = m.StepsLeft
	bt = t + 12
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(de)
	bu = t + 4
	*(*int64)(unsafe.Add(a, uint32(bu))) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	ax = bt
	ay = bu
	goto an
ao:
	m.StepsLeft = b - 1
	dg = Fn5838(m, V)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		aA = W
		aB = t
		aC = ax
		aD = ay
		aE = 2
		goto c
	}
	az = dg
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = V
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(aw)
	m.G0 = ah + 16
	bv = az
	goto d
C:
	if au != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	du = Fn10035(m, l)
	a = m.M
	b = m.StepsLeft
	bx = du
as:
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if 1073741824 <= uint32(d) {
		bQ = e
		bR = h
		a0 = d
		bS = ak
		bT = j
		bU = z
		bV = v
		goto N
	}
	if d == 0 {
		aF = d
		aG = z
		goto e
	}
	X = d << 2
	dv = base.B2i32(X == 0)
	if X == 0 {
		aF = dv
		aG = X
		goto e
	}
	by = v + 4
	base.MemoryCopy(m, by, aq, X)
	aF = by
	aG = X
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(e+85))) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	dw = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	bA = c + 12
	al = bA
	am = bA
	aH = aF
	aI = aG
	goto D
ar:
	bx = l<<8 | 14
	goto as
E:
	bB = 0
	dy = m.G1
	if dy == 2 {
		goto at
	}
	aJ = 5069
	aK = am
	aL = 5070
	aM = al
	Y = c
	bC = bB
au:
	dJ = m.G1
	if dJ == 2 {
		goto av
	}
	bD = bB
aw:
	dQ = m.G1
	if dQ == 0 {
		goto ax
	}
	aO = bC
ay:
	dS = m.G1
	bE = 0
	if base.B2i32(dS == bE)|base.B2i32(bD == bE) != 0 {
		goto az
	}
	bF = Y
aA:
	dV = m.G1
	if dV == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d5 = m.G1
	if d5 == 1 {
		I = al
		J = am
		K = aH
		L = ak
		N = j
		O = aI
		P = v
		Q = r
		R = 3
		goto a
	}
	bH = bG
	goto F
at:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 24
	dC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aJ = dD
	aK = dE
	aL = dF
	aM = dG
	Y = dH
	bC = dI
	goto au
aC:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aO
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	bG = 0
	goto f
av:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bD = dP
	goto aw
ax:
	dR = m.G0
	aN = dR - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = Y
	aO = aN
	goto ay
az:
	m.StepsLeft = b - 1
	dT = Fn5313(m, aJ, aK, aL, aM, Y)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aC
	}
	bF = dT
	goto aA
aB:
	m.G0 = aO + 16
	bG = bF
	goto f
G:
	aP = c + 8
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if d7 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = bI
	if aQ == bI {
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	bJ = aQ + 4
	d9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, d9, d8)
	a = m.M
	b = m.StepsLeft
g:
	goto H
I:
	m.G0 = c + 48
	m.StepsLeft = b
	return w
K:
	bK = 0
	ec = m.G1
	if ec == 2 {
		goto aD
	}
	aX = an
	bM = bK
aE:
	ej = m.G1
	if ej == 2 {
		goto aF
	}
	bN = bK
aG:
	eq = m.G1
	if eq == 0 {
		goto aH
	}
	aY = aX
	aZ = bM
aI:
	et = m.G1
	bO = 0
	if base.B2i32(et == bO)|base.B2i32(bN == bO) != 0 {
		goto aJ
	}
aK:
	ev = m.G1
	if ev == 0 {
		goto aL
	}
aM:
	eF = m.G1
	if eF == 1 {
		I = aR
		J = aS
		K = aT
		L = aU
		N = an
		O = aV
		P = aW
		Q = r
		R = 4
		goto a
	}
	goto L
aD:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bL)))
	ei = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	aX = eh
	bM = ei
	goto aE
aN:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aY
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = aZ
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 8
	goto aM
aF:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bN = ep
	goto aG
aH:
	er = m.G0
	ao = er - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 4
	es = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = es
	aZ = ao
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5099(m, aY, 25350671, aZ)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto aN
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bW = 0
	eI = m.G1
	if eI == 2 {
		goto aO
	}
	a1 = 4
	bY = bW
aP:
	eP = m.G1
	if eP == 2 {
		goto aQ
	}
	bZ = bW
aR:
	eW = m.G1
	if eW == 0 {
		goto aS
	}
	a2 = a1
	a3 = bY
aT:
	eZ = m.G1
	b0 = 0
	if base.B2i32(eZ == b0)|base.B2i32(bZ == b0) != 0 {
		goto aU
	}
aV:
	e1 = m.G1
	if e1 == 0 {
		goto aW
	}
aX:
	fb = m.G1
	if fb == 1 {
		I = bQ
		J = bR
		K = a0
		L = bS
		N = bT
		O = bU
		P = bV
		Q = r
		R = 5
		goto a
	}
	goto P
aO:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(bX)))
	eO = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	a1 = eN
	bY = eO
	goto aP
aY:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = a2
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = a3
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 8
	goto aX
aQ:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bZ = eV
	goto aR
aS:
	eX = m.G0
	ap = eX - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a0
	eY = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = eY
	a3 = ap
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5099(m, a2, 25350671, a3)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto aY
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11218(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, a7, a8, a9, ba, bb, i, bc, bd, be, bf, bg, bh, bi, b, at int32
	var F, t, l, au, e, bj, bk, bl, bm, bn, bo, bp, n, bq, br, av int32
	var bs, ae, j, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, af int32
	var bF, aw, ag, bG, ax, ah, bH, bI, bJ, bK, bL, ay, bM, bN, az, aA int32
	var bO, bP, bQ, bR, bS, bT, bU, aB, bV, bW, aC, bX, G, H, bY, bZ int32
	var aD, I, b0, aE, b1, b2, aF, ai, b3, b4, b5, b6, b7, b8, b9, aG int32
	var ca, cb, cc, aH, cd, f, ce, cf, cg, ch, aI, o, J, ci, K, cj int32
	var ck, L, u, v, cl, cm, aJ, cn, N, co, aK, cp, aL, aM, p, O int32
	var P, Q, cq, aN, aO, aP, aQ, aj, w, q, R, cr, aR, cs, d, S int32
	var ct, ak, aS, T, cu, al, cv, cw, cx, cy, cz, aT, cA, cB, aU, aV int32
	var cC, cD, cE, cF, cG, cH, cI, aW, cJ, cK, aX, cL, U, V, cM, cN int32
	var aY, W, cO, aZ, cP, cQ, a0, am, cR, cS, cT, cU, cV, cW, cX, a1 int32
	var cY, cZ, c0, a2, c1, g, c2, c3, c4, c5, a3, r, X, c6, an, c7 int32
	var Y, x, y, c8, c9, da, Z, db, dc, a4, s, aa, ab, ac, a5, dd int32
	var a6, ao, ap, aq, ar, ad, de, df, as, dg, dh, di, z, A, B, C int32
	var D, E, dj, dk, dl, dm, dn, do, k, dp, dq, dr int32
	h = 0
	a7 = m.G1
	if a7 == 2 {
		goto n
	}
	b = l0
	at = h
	F = h
	t = h
	l = h
	au = h
	e = h
o:
	bj = m.G1
	if bj == 2 {
		goto p
	}
	n = h
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	ae = at
	j = au
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	af = ae
u:
	bF = m.G1
	if bF == 0 {
		goto v
	}
	ag = af
w:
	bG = m.G1
	ax = 0
	if base.B2i32(bG == ax)|base.B2i32(n == ax) != 0 {
		goto x
	}
	f = F
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	o = ag
	J = t
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	L = f
	u = J
	v = l
C:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 1) != 0 {
		goto D
	}
	N = L
E:
	co = m.G1
	if co == 0 {
		goto F
	}
	aL = o
	aM = N
G:
	p = aL
	O = aM
	P = u
	Q = v
c:
	cq = m.G1
	if cq != 0 {
		goto H
	}
	aN = b + 16
	if p != 0 {
		goto I
	}
	aO = aN
J:
	aP = aN
	aQ = aO
K:
	aj = aP
	w = P
	q = Q
	R = aQ
e:
	cr = m.G1
	if cr == 0 {
		goto L
	}
	d = R
	S = aj
M:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	T = S
O:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 2) != 0 {
		goto P
	}
	g = w
Q:
	c2 = m.G1
	if c2 == 0 {
		goto R
	}
	r = T
	X = q
S:
	c6 = m.G1
	if c6 == 0 {
		goto T
	}
	Y = g
	x = X
	y = e
U:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
	Z = Y
W:
	db = m.G1
	if db == 0 {
		goto X
	}
	a4 = r
Y:
	s = a4
	aa = Z
	ab = x
	ac = y
d:
	if s != 0 {
		goto Z
	}
	a5 = d + 16
aa:
	dd = m.G1
	if dd != 0 {
		goto ab
	}
	a6 = a5
ac:
	ao = s
	ap = aa
	aq = ab
	ar = ac
	ad = a6
f:
	de = m.G1
	if de == 0 {
		goto ad
	}
	as = ad
ae:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(n == 4) != 0 {
		goto af
	}
g:
	di = m.G1
	if di == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
n:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 28
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	be = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = bc
	at = bi
	F = bh
	t = bd
	l = be
	au = bf
	e = bg
	goto o
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = E
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = D
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 28
	m.StepsLeft = c
	return
p:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	n = bp
	goto q
r:
	br = m.G0
	av = br - 16
	m.G0 = av
	bs = *(*int32)(unsafe.Add(a, _consts[13]))
	ae = base.B2i32(bs == b)
	j = av
	goto s
t:
	if ae != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[86]))
	if bu == b {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	if bv == b {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[15]))
	if bw == b {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[27]))
	if bx == b {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[87]))
	if by == b {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[88]))
	if bz == b {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[61]))
	if bA == b {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[60]))
	if bB == b {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[89]))
	if bC == b {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[90]))
	if bD != b {
		goto g
	}
a:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	af = base.B2i32(bE&1 == 0)
	goto u
v:
	if af == 0 {
		goto ai
	}
aj:
	aj = F
	w = t
	q = l
	R = b + 16
	goto e
ak:
	ag = aw
	goto w
ai:
	aw = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if aw != 0 {
		goto ak
	}
	goto aj
x:
	ah = 0
	bH = m.G1
	if bH == 2 {
		goto al
	}
	az = ah
	aA = ah
am:
	bO = m.G1
	if bO == 2 {
		goto an
	}
	aB = ah
ao:
	bV = m.G1
	if bV == 0 {
		goto ap
	}
	G = az
	H = aA
aq:
	bY = m.G1
	if bY == 0 {
		goto ar
	}
	I = G
as:
	b0 = m.G1
	aE = 0
	if base.B2i32(b0 == aE)|base.B2i32(aB == aE) != 0 {
		goto at
	}
	aF = I
au:
	ai = aF
h:
	b3 = m.G1
	if b3 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cd = m.G1
	if cd == 1 {
		z = ag
		A = F
		B = t
		C = l
		D = e
		E = 0
		goto b
	}
	f = aH
	goto y
al:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(ay)))
	bN = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = bM
	aA = bN
	goto am
aw:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = I
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = H
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	aH = 0
	goto i
an:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aB = bU
	goto ao
ap:
	bW = m.G0
	aC = bW - 16
	m.G0 = aC
	bX = *(*int32)(unsafe.Add(a, _consts[63]))
	G = bX
	H = aC
	goto aq
ar:
	if G == 0 {
		goto ax
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[64]))
	if bZ == 0 {
		ai = G
		goto h
	}
	m.StepsLeft = c - 1
	aD = Fn11174(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aD
	I = aD
	goto as
ax:
	ai = 28502544
	goto h
at:
	m.StepsLeft = c - 1
	b1 = Fn11228(m, I)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aw
	}
	aF = b1
	goto au
av:
	m.G0 = H + 16
	aH = ai
	goto i
z:
	if f == 0 {
		goto j
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if cf != 0 {
		goto j
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if cg == 0 {
		aj = f
		w = t
		q = l
		R = b + 16
		goto e
	}
j:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aI = 0
	o = aI
	J = base.B2i32(ch&1 == aI)
	goto A
B:
	if J != 0 {
		p = o
		O = f
		P = J
		Q = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+96)))
	cj = base.B2i32(K == 0)
	if K == 0 {
		p = o
		O = f
		P = K
		Q = cj
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	L = ck
	u = K
	v = j + 8
	goto C
D:
	m.StepsLeft = c - 1
	cm = Fn9464(m, u, L, v)
	a = m.M
	c = m.StepsLeft
	aJ = 1
	cn = m.G1
	if cn == aJ {
		z = o
		A = L
		B = u
		C = v
		D = e
		E = aJ
		goto b
	}
	N = cm
	goto E
F:
	aK = base.B2i32(N == 0)
	if N == 0 {
		p = o
		O = aK
		P = u
		Q = v
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = cp
	aM = aK
	goto G
H:
	aP = O
	aQ = p
	goto K
I:
	aO = p
	goto J
L:
	aR = *(*int32)(unsafe.Add(a, uint32(R+44)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	d = aR
	S = base.B2i32(cs&1 == 0)
	goto M
N:
	if S == 0 {
		goto ay
	}
	aS = S
az:
	ao = aS
	ap = w
	aq = q
	ar = e
	ad = d + 16
	goto f
aA:
	T = ak
	goto O
ay:
	ak = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if ak != 0 {
		goto aA
	}
	aS = ak
	goto az
P:
	al = 0
	cv = m.G1
	if cv == 2 {
		goto aB
	}
	aU = al
	aV = al
aC:
	cC = m.G1
	if cC == 2 {
		goto aD
	}
	aW = al
aE:
	cJ = m.G1
	if cJ == 0 {
		goto aF
	}
	U = aU
	V = aV
aG:
	cM = m.G1
	if cM == 0 {
		goto aH
	}
	W = U
aI:
	cO = m.G1
	aZ = 0
	if base.B2i32(cO == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aJ
	}
	a0 = W
aK:
	am = a0
k:
	cR = m.G1
	if cR == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c1 = m.G1
	if c1 == 1 {
		z = d
		A = T
		B = w
		C = q
		D = e
		E = 2
		goto b
	}
	g = a2
	goto Q
aB:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aT)))
	cB = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = cA
	aV = cB
	goto aC
aM:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = W
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = V
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	a2 = 0
	goto l
aD:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aW = cI
	goto aE
aF:
	cK = m.G0
	aX = cK - 16
	m.G0 = aX
	cL = *(*int32)(unsafe.Add(a, _consts[63]))
	U = cL
	V = aX
	goto aG
aH:
	if U == 0 {
		goto aN
	}
	cN = *(*int32)(unsafe.Add(a, _consts[64]))
	if cN == 0 {
		am = U
		goto k
	}
	m.StepsLeft = c - 1
	aY = Fn11174(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aY
	W = aY
	goto aI
aN:
	am = 28502544
	goto k
aJ:
	m.StepsLeft = c - 1
	cP = Fn11228(m, W)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aM
	}
	a0 = cP
	goto aK
aL:
	m.G0 = V + 16
	a2 = am
	goto l
R:
	if g == 0 {
		goto m
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if c3 != 0 {
		goto m
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if c4 == 0 {
		ao = T
		ap = g
		aq = q
		ar = e
		ad = d + 16
		goto f
	}
m:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	a3 = 0
	r = a3
	X = base.B2i32(c5&1 == a3)
	goto S
T:
	if X != 0 {
		s = r
		aa = g
		ab = X
		ac = e
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if an == 0 {
		s = r
		aa = g
		ab = an
		ac = e
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = c7
	x = an
	y = j + 12
	goto U
V:
	m.StepsLeft = c - 1
	c9 = Fn9464(m, x, Y, y)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		z = d
		A = r
		B = Y
		C = x
		D = y
		E = 3
		goto b
	}
	Z = c9
	goto W
X:
	if Z == 0 {
		s = r
		aa = Z
		ab = x
		ac = y
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a4 = dc
	goto Y
Z:
	a5 = s
	goto aa
ab:
	a6 = d
	goto ac
ad:
	df = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	as = df
	goto ae
af:
	m.StepsLeft = c - 1
	Fn10073(m, as, 5092, b)
	a = m.M
	c = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		z = as
		A = ao
		B = ap
		C = aq
		D = ar
		E = 4
		goto b
	}
	goto g
ag:
	m.G0 = j + 16
	goto ah
}
func Fn11229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a4, a5, a6, a7, a8, g, a9, ba, bb, bc, bd, be, bf, bg, u int32
	var ae, af, ag, ah, ai, aj, ak, bh, bi, bj, bk, bl, bm, bn, Q, bo int32
	var bp, al, am, bq, br, an, bs, D, E, ao, v, bt, R, ap, aq, w int32
	var ar, bu, as, bv, S, bw, n, x, at, au, c, y, o, z, d, e int32
	var h, bx, by, T, bz, av, bA, aw, U, ax, bB, F, G, p, bC, bD int32
	var bE, ay, bF, az, aA, H, aB, I, J, aC, bG, bH, q, j, bI, aD int32
	var aE, K, V, A, bJ, aF, bK, bL, k, bM, bN, W, aG, bO, bP, B int32
	var X, Y, bQ, aH, aI, r, l, s, t, bR, bS, aJ, aK, aL, aM, aN int32
	var bT, aO, aP, aQ, L, N, Z, O, aa, bU, bV, bW, bX, bY, bZ, b0 int32
	var aR, b1, b2, ab, P, b3, b4, b5, b6, b7, b8, b9, aS, ca, cb, aT int32
	var cc, aU, cd, ce, cf, cg, ch, ci, cj, ck, aV, cl, cm, cn, aW, co int32
	var cp, ac, ad, cq, cr, aX, C, cs, aY, aZ, a0, a1, a2, a3, ct, cu int32
	var cv, cw, cx, cy, i, cz, cA, cB int32
	f = 0
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	u = l0
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
	aj = f
	ak = f
i:
	bh = m.G1
	if bh == 2 {
		goto j
	}
	Q = f
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	c = ae
	y = af
	o = ag
	z = ah
	d = ai
	e = aj
	h = ak
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	F = c
	G = y
	p = o
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	aA = F
q:
	H = l1
	aB = aA
	I = p
	J = d
	aC = h
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = m.G1
	if bG == 0 {
		goto s
	}
	q = aB
	j = aC
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	aE = I
	K = J
v:
	V = q
	A = aE
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	aF = 0
	if base.B2i32(bJ == aF)|base.B2i32(Q == aF) != 0 {
		goto x
	}
	k = V
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
	aG = A
A:
	bO = m.G1
	if bO == 0 {
		goto B
	}
	B = k
	X = aG
	Y = K
C:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	aI = B
E:
	r = aI
	l = X
	s = Y
	t = j
a:
	bR = m.G1
	if bR == 0 {
		goto F
	}
	aJ = r
	aK = G
	aL = l
	aM = s
	aN = t
G:
	bT = m.G1
	if bT == 0 {
		goto H
	}
	L = aJ
	N = aK
	Z = aL
	O = aM
	aa = aN
d:
	bU = m.G1
	if bU == 0 {
		goto I
	}
J:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(Q == 1) != 0 {
		goto K
	}
L:
	cp = m.G1
	if cp == 0 {
		goto M
	}
	ac = L
	ad = O
e:
	cq = m.G1
	if cq == 0 {
		goto N
	}
	aX = ac
O:
	C = aX
b:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 32
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	be = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+28))
	u = a9
	ae = ba
	af = bb
	ag = bc
	ah = bg
	ai = bd
	aj = be
	ak = bf
	goto i
f:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = a3
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 32
	m.StepsLeft = b
	return 0
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	Q = bn
	goto k
l:
	bp = m.G0
	al = 16
	am = bp - al
	m.G0 = am
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	br = *(*int32)(unsafe.Add(a, uint32(u+4)))
	an = bq + br<<2
	bs = *(*int32)(unsafe.Add(a, uint32(l1+al)))
	D = l1 + 44
	E = bs
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	v = ao & 2147418113
	bt = base.B2i32(v == 1431633921)
	if v == 1431633921 {
		ap = bt
		goto g
	}
	R = base.B2i32(v == 1717960705)
	if v == 1717960705 {
		ap = R
		goto g
	}
	if ao&2 == 0 {
		goto R
	}
	n = E
	x = R
c:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	au = at & 2147418113
	c = au
	y = at
	o = base.B2i32(1145307136 < uint32(au))
	z = am
	d = n
	e = an
	h = x
	goto m
R:
	as = E
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(as-4)))
	S = bv & -4
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bw&2 == 0 {
		as = S
		goto S
	}
	n = S
	x = R
	goto c
g:
	aq = 0
	if uint32(an) <= uint32(D-16) {
		n = aq
		x = ap
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = base.B2i32(w == 0)
	if w == 0 {
		n = aq
		x = ar
		goto c
	}
	if v != 1717960705 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if bu&2147418113 == 1431633921 {
		n = w
		x = ar
		goto c
	}
T:
	D = D + 28
	E = w
	goto Q
n:
	if o == 0 {
		goto U
	}
	if c == 1145307137 {
		ac = c
		ad = d
		goto e
	}
	if c == 2040070145 {
		aJ = c
		aK = y
		aL = o
		aM = d
		aN = h
		goto G
	}
	by = base.B2i32(c != 1431633921)
	if c != 1431633921 {
		L = by
		N = y
		Z = o
		O = d
		aa = h
		goto d
	}
V:
	T = *(*int32)(unsafe.Add(a, uint32(d-8)))
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if bz&126976 != 24576 {
		goto W
	}
	U = T
X:
	ax = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	F = bB & 15
	G = U
	p = ax
	goto o
U:
	if c == 286326785 {
		goto V
	}
	if c != 858980353 {
		L = c
		N = y
		Z = o
		O = d
		aa = h
		goto d
	}
	ac = c
	ad = d
	goto e
W:
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if bA&126976 == 24576 {
		goto Y
	}
	aw = 0
Z:
	U = aw
	goto X
Y:
	aw = av
	goto Z
p:
	if F != 0 {
		r = F
		l = p
		s = d
		t = h
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bE+85))))
	bF = base.B2i32(ay&32 == 0)
	if ay&32 == 0 {
		r = bF
		l = p
		s = d
		t = h
		goto a
	}
	az = base.B2i32(uint32(e) <= uint32(l1))
	if uint32(e) <= uint32(l1) {
		r = az
		l = p
		s = d
		t = h
		goto a
	}
	aA = az
	goto q
s:
	bH = *(*int32)(unsafe.Add(a, uint32(H+16)))
	q = H + 28
	j = base.B2i32(bH != J)
	goto t
u:
	if j != 0 {
		B = q
		X = I
		Y = J
		goto C
	}
	aD = base.B2i32(uint32(e) <= uint32(q))
	if uint32(e) <= uint32(q) {
		r = q
		l = I
		s = aD
		t = j
		goto a
	}
	aE = H + 28
	K = aD
	goto v
x:
	m.StepsLeft = b - 1
	bK = Fn11229(m, u, A)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aY = V
		aZ = G
		a0 = A
		a1 = K
		a2 = j
		a3 = 0
		goto f
	}
	k = bK
	goto y
z:
	if k != 0 {
		goto aa
	}
ab:
	W = A + 28
	if uint32(W) < uint32(e) {
		V = k
		A = W
		goto w
	}
	aG = W
	goto A
aa:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if bN != 0 {
		C = k
		goto b
	}
	goto ab
B:
	bP = *(*int32)(unsafe.Add(a, uint32(G+8)))
	r = k
	l = bP
	s = K
	t = j
	goto a
D:
	aH = base.B2i32(uint32(B) < uint32(e))
	if uint32(B) < uint32(e) {
		H = B
		aB = aH
		I = X
		J = Y
		aC = j
		goto r
	}
	aI = aH
	goto E
F:
	bS = *(*int32)(unsafe.Add(a, uint32(l+44)))
	C = bS
	goto b
H:
	aO = *(*int32)(unsafe.Add(a, _consts[64]))
	if aO != 0 {
		C = aO
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[63]))
	if aP != 0 {
		goto ac
	}
	aQ = 28502544
ad:
	C = aQ
	goto b
ac:
	aQ = aP
	goto ad
I:
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	goto J
K:
	bW = m.G1
	if bW == 2 {
		goto ae
	}
	ab = 25304985
	P = z
af:
	b3 = m.G1
	if b3 == 2 {
		goto ag
	}
	aS = 0
ah:
	ca = m.G1
	if ca == 0 {
		goto ai
	}
aj:
	cc = m.G1
	aU = 0
	if base.B2i32(cc == aU)|base.B2i32(aS == aU) != 0 {
		goto ak
	}
al:
	ce = m.G1
	if ce == 0 {
		goto am
	}
an:
	aW = 1
	co = m.G1
	if co == aW {
		aY = L
		aZ = N
		a0 = Z
		a1 = O
		a2 = aa
		a3 = aW
		goto f
	}
	goto L
ae:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ab = b1
	P = b2
	goto af
ao:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ab
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = P
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 8
	goto an
ag:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aS = b9
	goto ah
ai:
	cb = m.G0
	aT = cb - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = P
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5127(m, ab, P)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ao
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cr = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	aX = cr & -4
	goto O
P:
	m.G0 = z + 16
	m.StepsLeft = b
	return C
}
func Fn11535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cl, cm, cn, co, cp, c, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, r, g, j, k, aW, ai, aX, aY, aZ, a0, cA, cB, cC, cD, cE int32
	var cF, cG, K, cH, cI, a1, a2, a3, cJ, x, a4, a5, a6, a7, a8, l int32
	var y, a9, cK, ba, cL, bb, cM, bc, cN, bd, L, z, be, bf, bg, bh int32
	var cO, N, aj, n, d, O, bi, ak, cP, al, am, cQ, bj, s, cR, cS int32
	var cT, cU, cV, P, cW, cX, cY, cZ, bk, bl, bm, bn, c0, c1, c2, c3 int32
	var c4, c5, c6, bo, c7, t, A, c8, bp, o, Q, R, an, c9, da, db int32
	var bq, br, bs, bt, dc, dd, ao, ap, aq, bu, bv, bw, de, df, bx, S int32
	var ar, as, at, by, dg, dh, bz, di, dj, dk, dl, dm, dn, do, T, dp int32
	var dq, dr, ds, au, dt, bA, av, B, aw, U, du, bB, dv, dw, V, C int32
	var dx, bC, D, dy, dz, W, dA, E, dB, dC, dD, dE, dF, X, dG, dH int32
	var dI, dJ, Y, bD, bE, bF, dK, dL, dM, dN, dO, dP, dQ, bG, dR, dS int32
	var ax, bH, bI, bJ, bK, bL, dT, Z, dU, bM, aa, bN, ab, dV, bO, dW int32
	var bP, bQ, bR, bS, bT, dX, ay, az, dY, bU, aA, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, ac, d7, d8, d9, bV, ea, aB, eb, bW, F, u, ec, bX int32
	var ed, G, bY, aC, p, H, ee, ef, eg, bZ, eh, I, aD, b0, b1, ei int32
	var h, aE, b2, aF, aG, ej, ek, el, v, em, en, eo, ep, eq, ad, er int32
	var es, et, eu, b3, b4, b5, b6, ev, ew, ex, ey, ez, eA, eB, b7, eC int32
	var w, J, eD, b8, q, ae, af, aH, eE, eF, eG, b9, ca, cb, cc, eH int32
	var eI, aI, aJ, aK, cd, ce, cf, eJ, eK, cg, ag, aL, aM, aN, ch, eL int32
	var eM, ci, eN, eO, eP, eQ, eR, eS, eT, ah, eU, eV, eW, eX, eY, eZ int32
	var i, e0, cj, e1, e2, aO, e3, ck, e4, aP, aQ, aR, aS, aT, aU, aV int32
	var e5, e6, e7, e8, e9, fa, e, fb, fc, fd int32
	f = 0
	cl = m.G1
	if cl == 2 {
		goto o
	}
	r = l0
	g = l1
	j = l2
	k = l3
	aW = f
	ai = f
	aX = f
	aY = f
	aZ = f
	a0 = f
p:
	cA = m.G1
	if cA == 2 {
		goto q
	}
	K = f
r:
	cH = m.G1
	if cH == 0 {
		goto s
	}
	N = aW
	aj = ai
	n = aX
	d = aY
	O = aZ
	bi = f
	ak = a0
t:
	cP = m.G1
	if cP == 0 {
		goto u
	}
	am = N
v:
	cQ = m.G1
	bj = 0
	if base.B2i32(cQ == bj)|base.B2i32(K == bj) != 0 {
		goto w
	}
x:
	au = am
h:
	dt = m.G1
	if dt == 0 {
		goto y
	}
	B = au
	aw = aj
	U = d
z:
	du = m.G1
	if du == 0 {
		goto A
	}
	V = B
	C = aw
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	W = V
D:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(K == 1) != 0 {
		goto E
	}
F:
	aB = W
i:
	eb = m.G1
	if eb != 0 {
		goto G
	}
	bW = 1
H:
	F = aB
	u = bW
a:
	ec = m.G1
	if ec == 0 {
		goto I
	}
	h = r
	aE = g
	b2 = F
	aF = U
	aG = O
J:
	ej = m.G1
	if ej == 0 {
		goto K
	}
L:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(K == 2) != 0 {
		goto M
	}
d:
	eY = m.G1
	if eY == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 40
	cp = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = cq
	g = cz
	j = cr
	k = cs
	aW = ct
	ai = cu
	aX = cv
	aY = cw
	aZ = cx
	a0 = cy
	goto p
e:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = aV
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ak
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 40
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
	K = cG
	goto r
s:
	cI = m.G0
	a1 = cI - 16
	m.G0 = a1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if a3 != 0 {
		goto O
	}
	x = f
P:
	a4 = x + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = 0
	a7 = base.B2i32(a5 == a6)
	if a7 == a6 {
		goto Q
	}
	bf = ai
	bg = a7
	bh = a2
R:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(x+32))))
	N = base.B2i32(cO != 1)
	aj = bf
	n = a1
	d = a4
	O = bg
	bi = x
	ak = bh
	goto t
O:
	cJ = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	x = cJ
	goto P
Q:
	a8 = base.B2i32(k == 10)
	l = a5
	y = a2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto T
	}
U:
	if base.B2i32(g == 1) == 0 {
		goto V
	}
W:
	if a8 == 0 {
		goto X
	}
Y:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(x+32))) = uint8(bc)
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	bd = cN | 2
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	L = bd
	z = y + bc
f:
	be = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if be != 0 {
		l = be
		y = z
		goto S
	}
	bf = L
	bg = a8
	bh = z
	goto R
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	cK = base.B2i32(a9 != j)
	if a9 != j {
		L = cK
		z = y
		goto f
	}
	goto U
V:
	ba = *(*int32)(unsafe.Add(a, uint32(l+20)))
	cL = base.B2i32(ba != g)
	if ba != g {
		L = cL
		z = y
		goto f
	}
	goto W
X:
	bb = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cM = base.B2i32(bb != k)
	if bb != k {
		L = cM
		z = y
		goto f
	}
	goto Y
u:
	if N != 0 {
		au = N
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(bi+24)))
	if al != 0 {
		au = al
		goto h
	}
	am = al
	goto v
w:
	s = 0
	cR = m.G1
	if cR == 2 {
		goto Z
	}
	bk = s
	bl = s
	bm = s
	bn = s
aa:
	c0 = m.G1
	if c0 == 2 {
		goto ab
	}
	bo = s
ac:
	c7 = m.G1
	if c7 != 0 {
		goto ad
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(t)
	A = d + 4
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if bp != 0 {
		goto ae
	}
	bv = t
	bw = t
af:
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	df = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bx = 1
	S = de
	ar = bv
	as = bw
	at = c8
	by = base.B2i32(uint32(bx) < uint32(df-bx))
ag:
	dg = m.G1
	if by|dg == 0 {
		goto ah
	}
	dh = m.G1
	bz = 0
	if base.B2i32(dh == bz)|base.B2i32(bo == bz) != 0 {
		goto ai
	}
b:
	ds = m.G1
	if ds == 1 {
		aP = r
		aQ = g
		aR = am
		aS = aj
		aT = d
		aU = O
		aV = 0
		goto e
	}
	goto x
Z:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(P)))
	cX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bk = cW
	bl = cY
	bm = cZ
	bn = cX
	goto aa
aj:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = at
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	goto b
ab:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bo = c6
	goto ac
ad:
	S = bk
	ar = bl
	as = bm
	at = bn
	by = s
	goto ag
ae:
	o = bp
	Q = t
	R = t
	an = d
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if c9&2 != 0 {
		goto al
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dc | dd
	ao = Q
	ap = R
	aq = o + 16
am:
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bu != 0 {
		o = bu
		Q = ao
		R = ap
		an = aq
		goto ak
	}
	bv = ao
	bw = ap
	goto af
al:
	da = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	db = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if 2 <= uint32(db-1) {
		goto an
	}
	bs = Q
	bt = R
ao:
	m.StepsLeft = b - 1
	Fn5863(m, o, 28)
	a = m.M
	b = m.StepsLeft
	ao = bs
	ap = bt
	aq = an
	goto am
an:
	bq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	br = 0
	bs = Q - base.B2i32(bq&20351 != br)
	bt = R - base.B2i32(bq&96 != br)
	goto ao
ah:
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5863(m, d, 20)
	a = m.M
	b = m.StepsLeft
	goto b
ai:
	m.StepsLeft = b - 1
	Fn11530(m, at, S, ar, as)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aj
	}
	goto b
y:
	bA = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bA
	av = 0
	B = base.B2i32(bA == av)
	aw = av
	U = av
	goto z
A:
	if B != 0 {
		F = B
		u = aw
		goto a
	}
	bB = 0
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if dv&1 != 0 {
		F = B
		u = bB
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, _consts[48]))
	V = dw
	C = bB
	goto B
C:
	if V != 0 {
		aB = V
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bC
	D = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	if D == 0 {
		F = D
		u = C
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dy == 0 {
		F = D
		u = C
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, _consts[48]))
	if dz != 0 {
		aB = D
		goto i
	}
	W = n + 4
	goto D
E:
	E = 0
	dB = m.G1
	if dB == 2 {
		goto ap
	}
	Y = W
	bD = E
	bE = E
	bF = E
aq:
	dK = m.G1
	if dK == 2 {
		goto ar
	}
	bG = E
as:
	dR = m.G1
	if dR == 0 {
		goto at
	}
	bM = E
	aa = bD
	bN = bE
	ab = bF
au:
	dV = m.G1
	if dV == 0 {
		goto av
	}
	az = bN
aw:
	dY = m.G1
	bU = 0
	if base.B2i32(dY == bU)|base.B2i32(bG == bU) != 0 {
		goto ax
	}
j:
	d0 = m.G1
	if d0 == 0 {
		goto ay
	}
k:
	bV = 1
	ea = m.G1
	if ea == bV {
		aP = r
		aQ = g
		aR = W
		aS = C
		aT = U
		aU = O
		aV = bV
		goto e
	}
	goto F
ap:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 16
	dF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(X)))
	dH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = dG
	bD = dJ
	bE = dH
	bF = dI
	goto aq
az:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aA
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	goto k
ar:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bG = dQ
	goto as
at:
	dS = m.G0
	ax = dS - 16
	m.G0 = ax
	bH = *(*int32)(unsafe.Add(a, _consts[52]))
	bI = *(*int32)(unsafe.Add(a, _consts[48]))
	if bI != 0 {
		Z = bI
		goto l
	}
	m.StepsLeft = b - 1
	bJ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bJ
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	if bL == bK {
		Z = bK
		goto l
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	Z = dT
l:
	dU = *(*int32)(unsafe.Add(a, uint32(bH+44)))
	bM = base.B2i32(Z != dU)
	aa = ax
	bN = Z
	ab = bH
	goto au
av:
	if bM == 0 {
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[48]))
	if bQ != 0 {
		ay = bQ
		goto m
	}
	m.StepsLeft = b - 1
	bR = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bR
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(bR+28)))
	if bT == bS {
		ay = bS
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	ay = dX
m:
	az = ay
	goto aw
aA:
	bO = ab + 48
	dW = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = dW + 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	*(*int32)(unsafe.Add(a, uint32(Y))) = bP
	goto j
ax:
	aA = 0
	m.StepsLeft = b - 1
	Fn11518(m, az, ab, aA, aA, Y)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto az
	}
	goto j
ay:
	m.G0 = aa + 16
	goto k
G:
	bW = C
	goto H
I:
	bX = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if bX != 0 {
		goto aB
	}
	G = U
aC:
	bY = G + 520
	aC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if aC == 0 {
		goto aD
	}
	p = aC
	H = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto aF
	}
aG:
	if base.B2i32(g == 1) == 0 {
		goto aH
	}
aI:
	if base.B2i32(k == 10) == 0 {
		goto aJ
	}
aK:
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(G+536))) = uint8(bZ)
	eh = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = eh | 2
	I = H + bZ
g:
	aD = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if aD != 0 {
		p = aD
		H = I
		goto aE
	}
	b0 = aD
	b1 = I
aL:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(G+536))))
	h = bY
	aE = base.B2i32(ei != 1)
	b2 = b0
	aF = G
	aG = b1
	goto J
aB:
	ed = *(*int32)(unsafe.Add(a, uint32(bX+16)))
	G = ed
	goto aC
aD:
	b0 = aC
	b1 = 0
	goto aL
aF:
	ee = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ee != j {
		I = H
		goto g
	}
	goto aG
aH:
	ef = *(*int32)(unsafe.Add(a, uint32(p+20)))
	if ef != g {
		I = H
		goto g
	}
	goto aI
aJ:
	eg = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if eg != k {
		I = H
		goto g
	}
	goto aK
K:
	if aE != 0 {
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aF+528)))
	if ek != 0 {
		goto d
	}
	goto L
M:
	v = 0
	em = m.G1
	if em == 2 {
		goto aM
	}
	b3 = v
	b4 = v
	b5 = v
	b6 = v
aN:
	ev = m.G1
	if ev == 2 {
		goto aO
	}
	b7 = v
aP:
	eC = m.G1
	if eC != 0 {
		goto aQ
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(h+16))) = uint8(w)
	J = h + 4
	eD = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = w
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b8 != 0 {
		goto aR
	}
	ce = w
	cf = w
aS:
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	eK = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cg = 1
	ag = eJ
	aL = ce
	aM = cf
	aN = eD
	ch = base.B2i32(uint32(cg) < uint32(eK-cg))
aT:
	eL = m.G1
	if ch|eL == 0 {
		goto aU
	}
	eM = m.G1
	ci = 0
	if base.B2i32(eM == ci)|base.B2i32(b7 == ci) != 0 {
		goto aV
	}
c:
	eX = m.G1
	if eX == 1 {
		aP = h
		aQ = aE
		aR = b2
		aS = u
		aT = aF
		aU = aG
		aV = 2
		goto e
	}
	goto d
aM:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 16
	eq = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ad)))
	es = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	et = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	b3 = er
	b4 = et
	b5 = eu
	b6 = es
	goto aN
aW:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = 0
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aN
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	goto c
aO:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	b7 = eB
	goto aP
aQ:
	ag = b3
	aL = b4
	aM = b5
	aN = b6
	ch = v
	goto aT
aR:
	q = b8
	ae = w
	af = w
	aH = h
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if eE&2 != 0 {
		goto aY
	}
	eH = *(*int32)(unsafe.Add(a, uint32(q+4)))
	eI = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = eH | eI
	aI = ae
	aJ = af
	aK = q + 16
aZ:
	cd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cd != 0 {
		q = cd
		ae = aI
		af = aJ
		aH = aK
		goto aX
	}
	ce = aI
	cf = aJ
	goto aS
aY:
	eF = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if 2 <= uint32(eG-1) {
		goto a0
	}
	cb = ae
	cc = af
a1:
	m.StepsLeft = b - 1
	Fn5863(m, q, 28)
	a = m.M
	b = m.StepsLeft
	aI = cb
	aJ = cc
	aK = aH
	goto aZ
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ca = 0
	cb = ae - base.B2i32(b9&20351 != ca)
	cc = af - base.B2i32(b9&96 != ca)
	goto a1
aU:
	if ag != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5863(m, h, 20)
	a = m.M
	b = m.StepsLeft
	goto c
aV:
	m.StepsLeft = b - 1
	Fn11530(m, aN, ag, aL, aM)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto aW
	}
	goto c
N:
	eZ = *(*int32)(unsafe.Add(a, _consts[48]))
	if base.B2i32(eZ == 0)&u != 0 {
		goto a2
	}
a3:
	m.G0 = n + 16
	m.StepsLeft = b
	return aG + ak
a2:
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	e0 = *(*int32)(unsafe.Add(a, uint32(i+184)))
	cj = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if e0 != cj {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(i+188)))
	e2 = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if e1 != e2 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10133(m, i, cj)
	a = m.M
	b = m.StepsLeft
n:
	aO = i + 48
	e3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	ck = e3 - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ck
	*(*int32)(unsafe.Add(a, uint32(n+4))) = ck
	e4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if e4 == 0 {
		goto a4
	}
a5:
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(i+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, i+40)
	a = m.M
	b = m.StepsLeft
	goto a5
}
func Fn12478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, k, e, ag, ah, ai, l, aj, ak, f, al, n, o, p, q int32
	var am, an, g, ao, r, s, t, u, ap, aq, h, ar, v, w, x, i int32
	var as, y, z, A, B, at, au, c, av, C, D, E, aw, F, G, H int32
	var I, ax, ay, j, az, J, K, L, d, aA, N, O, P, aB, Q, R int32
	var S, T, aC, aD, b, aE, U, V, W, aF, X, Y, Z, aG, aa, ab int32
	var ac, ad, aH, aI int32
	if uint32(l1) <= 999999 {
		if uint32(l1) <= 9999 {
			if uint32(l1) <= 99 {
				if uint32(l1) <= 9 {
					ae = l1 | 48
					*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
					return l0 + 1
				}
				af = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[92]))))
				*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(af)
				return l0 + 2
			}
			k = l1 & 65535
			e = base.I32_div_u_s(k, int32(100))
			if uint32(l1) <= 999 {
				ag = e | 48
				*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
				ah = base.I32_rem_u_s(k, int32(100))
				ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[92]))))
				*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(ai)
				return l0 + 3
			}
			l = 1
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(e<<(uint(l)%32))+uint32(_consts[92]))))
			*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aj)
			ak = int32(*(*uint16)(unsafe.Add(a, uint32((l1-e*100)&65535<<(uint(l)%32))+uint32(_consts[92]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ak)
			return l0 + 4
		}
		f = base.I32_div_u_s(l1, int32(10000))
		if uint32(l1) <= 99999 {
			al = f | 48
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
			n = base.I32_rem_u_s(l1, int32(10000))
			o = 100
			p = base.I32_div_u_s(n, o)
			q = 1
			am = int32(*(*uint16)(unsafe.Add(a, uint32(p<<(uint(q)%32))+uint32(_consts[92]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(am)
			an = int32(*(*uint16)(unsafe.Add(a, uint32((n-p*o)&65535<<(uint(q)%32))+uint32(_consts[92]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(an)
			return l0 + 5
		}
		g = 1
		ao = int32(*(*uint16)(unsafe.Add(a, uint32(f<<(uint(g)%32))+uint32(_consts[92]))))
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ao)
		r = l1 - f*10000
		s = 65535
		t = 100
		u = base.I32_div_u_s(r&s, t)
		ap = int32(*(*uint16)(unsafe.Add(a, uint32(u<<(uint(g)%32))+uint32(_consts[92]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ap)
		aq = int32(*(*uint16)(unsafe.Add(a, uint32((r-u*t)&s<<(uint(g)%32))+uint32(_consts[92]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aq)
		return l0 + 6
	}
	if uint32(l1) <= 99999999 {
		h = base.I32_div_u_s(l1, int32(1000000))
		if uint32(l1) <= 9999999 {
			ar = h + 48
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ar)
			v = base.I32_rem_u_s(l1, int32(1000000))
			w = 10000
			x = base.I32_div_u_s(v, w)
			i = 1
			as = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(i)%32))+uint32(_consts[92]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(as)
			y = v - x*w
			z = 65535
			A = 100
			B = base.I32_div_u_s(y&z, A)
			at = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(i)%32))+uint32(_consts[92]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(at)
			au = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(i)%32))+uint32(_consts[92]))))
			*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(au)
			return l0 + 7
		}
		c = 1
		av = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(c)%32))+uint32(_consts[92]))))
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(av)
		C = l1 - h*1000000
		D = 10000
		E = base.I32_div_u_s(C, D)
		aw = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(c)%32))+uint32(_consts[92]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aw)
		F = C - E*D
		G = 65535
		H = 100
		I = base.I32_div_u_s(F&G, H)
		ax = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(c)%32))+uint32(_consts[92]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ax)
		ay = int32(*(*uint16)(unsafe.Add(a, uint32((F-I*H)&G<<(uint(c)%32))+uint32(_consts[92]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(ay)
		return l0 + 8
	}
	j = base.I32_div_u_s(l1, int32(100000000))
	if uint32(l1) <= 999999999 {
		az = j | 48
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(az)
		J = base.I32_rem_u_s(l1, int32(100000000))
		K = 1000000
		L = base.I32_div_u_s(J, K)
		d = 1
		aA = int32(*(*uint16)(unsafe.Add(a, uint32(L<<(uint(d)%32))+uint32(_consts[92]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(aA)
		N = J - L*K
		O = 10000
		P = base.I32_div_u_s(N, O)
		aB = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(d)%32))+uint32(_consts[92]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(aB)
		Q = N - P*O
		R = 65535
		S = 100
		T = base.I32_div_u_s(Q&R, S)
		aC = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(d)%32))+uint32(_consts[92]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aC)
		aD = int32(*(*uint16)(unsafe.Add(a, uint32((Q-T*S)&R<<(uint(d)%32))+uint32(_consts[92]))))
		*(*uint16)(unsafe.Add(a, uint32(l0)+7)) = uint16(aD)
		return l0 + 9
	}
	b = 1
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(b)%32))+uint32(_consts[92]))))
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aE)
	U = l1 - j*100000000
	V = 1000000
	W = base.I32_div_u_s(U, V)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(b)%32))+uint32(_consts[92]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aF)
	X = U - W*V
	Y = 10000
	Z = base.I32_div_u_s(X, Y)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(b)%32))+uint32(_consts[92]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aG)
	aa = X - Z*Y
	ab = 65535
	ac = 100
	ad = base.I32_div_u_s(aa&ab, ac)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<(uint(b)%32))+uint32(_consts[92]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(aH)
	aI = int32(*(*uint16)(unsafe.Add(a, uint32((aa-ad*ac)&ab<<(uint(b)%32))+uint32(_consts[92]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aI)
	return l0 + 10
}
func Fn12687(m *base.Module, l0 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var y, z, an, A, B, a, C, j, D, E, F, ao, G, ap, H, I float64
	var J, r, K, n, aq, ar, as, L, N, O, at, au, k, s, av, aw float64
	var ax, ay, az, P, aA, Q, i, R, S, T, U, V, d, g, W, e float64
	var X, Y, Z, o, h, aa, f, ab, ac, ad, p, t, ae, af, ag float64
	var u, v, w, aB, ah int64
	var x, q, ai, l, aj, ak, al, am int32
	y = float64(0)
	u = base.I64_reinterpret_f64(l0)
	x = base.I32_wrap_i64(int64(uint64(u)>>32)) & 2147483647
	if 2146435072 <= uint32(x) {
		goto e
	}
	if uint32(x) <= 1016070143 {
		goto f
	}
	z = base.F64_floor(l0)
	if base.F64_ne(l0, z) != 0 {
		goto c
	}
	if u < 0 {
		goto g
	}
	if base.F64_le(l0, float64(23)) == 0 {
		goto c
	}
	an = *(*float64)(unsafe.Add(c, uint32(base.I32_trunc_sat_f64_s(l0)<<3)+uint32(_consts[105])))
	m.StepsLeft = b
	return an
e:
	m.StepsLeft = b
	return base.F64_add(l0, math.Float64frombits(uint64(0x7ff0000000000000)))
f:
	m.StepsLeft = b
	return base.F64_div(float64(1), l0)
c:
	if 1080492032 <= uint32(x) {
		goto h
	}
	a = base.F64_abs(l0)
	C = float64(5.52468004077673)
	j = base.F64_add(a, C)
	D = float64(-5.52468004077673)
	if base.F64_lt(a, float64(8)) == 0 {
		goto i
	}
	I = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(a, float64(66)), a), float64(1925)), a), float64(32670)), a), float64(357423)), a), float64(2.637558e+06)), a), float64(1.3339535e+07)), a), float64(4.599573e+07)), a), float64(1.05258076e+08)), a), float64(1.50917976e+08)), a), float64(1.2054384e+08)), a), float64(3.99168e+07)), a), float64(0))
	J = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(a, float64(2.5066282746310002)), float64(210.82427775157936)), a), float64(8071.672002365816)), a), float64(186056.26539522348)), a), float64(2.8763706289353725e+06)), a), float64(3.1426415585400194e+07)), a), float64(2.4887455786205417e+08)), a), float64(1.4397204073117216e+09)), a), float64(6.039542586352028e+09)), a), float64(1.792103442603721e+10)), a), float64(3.571195923735567e+10)), a), float64(4.29198036426491e+10)), a), float64(2.353137688041076e+10))
j:
	if base.F64_gt(a, C) != 0 {
		goto k
	}
	r = base.F64_sub(base.F64_add(j, D), a)
l:
	K = base.F64_add(a, float64(-0.5))
	n = base.F64_neg(j)
	v = base.I64_reinterpret_f64(n)
	l = base.I32_wrap_i64(int64(uint64(v)>>52)) & 2047
	if uint32(l-969) < 63 {
		goto m
	}
	if uint32(l) < 969 {
		goto n
	}
	if uint32(l) < 1033 {
		aj = 0
		goto d
	}
	if v == -4503599627370496 {
		goto o
	}
	if l == 2047 {
		goto p
	}
	if v < 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ar = Fn12659(m, 0)
	c = m.M
	b = m.StepsLeft
	i = ar
a:
	R = base.F64_mul(i, base.F64_div(J, I))
	if base.F64_lt(l0, float64(0)) != 0 {
		goto r
	}
	t = R
	ae = r
	af = K
s:
	m.StepsLeft = b - 1
	ag = Fn12677(m, j, base.F64_mul(af, float64(0.5)))
	c = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return base.F64_mul(ag, base.F64_mul(ag, base.F64_add(t, base.F64_div(base.F64_mul(base.F64_mul(ae, float64(6.02468004077673)), t), j))))
g:
	m.StepsLeft = b
	return math.Float64frombits(uint64(0x7ff8000000000000))
h:
	if !(u < 0) {
		m.StepsLeft = b
		return base.F64_mul(l0, float64(8.98846567431158e+307))
	}
	A = float64(0.5)
	if base.F64_eq(base.F64_floor(base.F64_mul(l0, A)), base.F64_mul(z, A)) != 0 {
		goto t
	}
	B = math.Float64frombits(uint64(0x8000000000000000))
u:
	m.StepsLeft = b
	return B
t:
	B = float64(0)
	goto u
i:
	E = y
	q = -104
	F = y
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*float64)(unsafe.Add(c, uint32(q)+uint32(_consts[93])))
	G = base.F64_add(base.F64_div(E, a), ao)
	ap = *(*float64)(unsafe.Add(c, uint32(q)+uint32(_consts[94])))
	H = base.F64_add(base.F64_div(F, a), ap)
	ai = q + 8
	if ai != 0 {
		E = G
		q = ai
		F = H
		goto v
	}
	I = G
	J = H
	goto j
k:
	r = base.F64_add(base.F64_sub(j, a), D)
	goto l
d:
	as = *(*float64)(unsafe.Add(c, _consts[95]))
	L = *(*float64)(unsafe.Add(c, _consts[96]))
	N = base.F64_add(base.F64_mul(n, as), L)
	O = base.F64_sub(N, L)
	at = *(*float64)(unsafe.Add(c, _consts[97]))
	au = *(*float64)(unsafe.Add(c, _consts[98]))
	k = base.F64_add(base.F64_mul(O, at), base.F64_add(base.F64_mul(O, au), n))
	s = base.F64_mul(k, k)
	av = *(*float64)(unsafe.Add(c, _consts[99]))
	aw = *(*float64)(unsafe.Add(c, _consts[100]))
	ax = *(*float64)(unsafe.Add(c, _consts[101]))
	ay = *(*float64)(unsafe.Add(c, _consts[102]))
	w = base.I64_reinterpret_f64(N)
	ak = base.I32_wrap_i64(w) << 4 & 2032
	az = *(*float64)(unsafe.Add(c, uint32(ak)+uint32(_consts[103])))
	P = base.F64_add(base.F64_mul(base.F64_mul(s, s), base.F64_add(base.F64_mul(k, av), aw)), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(k, ax), ay)), base.F64_add(az, k)))
	aB = *(*int64)(unsafe.Add(c, uint32(ak)+uint32(_consts[104])))
	ah = aB + w<<45
	if aj == 0 {
		goto w
	}
	Q = base.F64_reinterpret_i64(ah)
	i = base.F64_add(base.F64_mul(Q, P), Q)
	goto a
m:
	aj = l
	goto d
n:
	i = float64(1)
	goto a
o:
	i = float64(0)
	goto a
p:
	i = base.F64_add(n, float64(1))
	goto a
q:
	m.StepsLeft = b - 1
	aq = Fn12658(m, 0)
	c = m.M
	b = m.StepsLeft
	i = aq
	goto a
w:
	m.StepsLeft = b - 1
	aA = Fn12661(m, P, ah, w)
	c = m.M
	b = m.StepsLeft
	i = aA
	goto a
r:
	S = float64(0.5)
	T = base.F64_mul(a, S)
	U = base.F64_sub(T, base.F64_floor(T))
	V = base.F64_add(U, U)
	al = 1
	am = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_mul(V, float64(4)))+al, int32(2))
	d = base.F64_mul(base.F64_sub(V, base.F64_mul(base.F64_convert_i32_s(am), S)), float64(3.141592653589793))
	switch am - al {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	g = base.F64_mul(d, d)
	p = base.F64_add(base.F64_mul(base.F64_mul(d, g), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(base.F64_mul(g, base.F64_mul(g, g)), base.F64_add(base.F64_mul(g, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), d)
b:
	t = base.F64_div(float64(-3.141592653589793), base.F64_mul(R, base.F64_mul(a, p)))
	ae = base.F64_neg(r)
	af = base.F64_neg(K)
	goto s
z:
	aa = float64(1)
	f = base.F64_mul(d, d)
	ab = base.F64_mul(f, float64(0.5))
	ac = base.F64_sub(aa, ab)
	ad = base.F64_mul(f, f)
	p = base.F64_neg(base.F64_add(ac, base.F64_add(base.F64_sub(base.F64_sub(aa, ac), ab), base.F64_sub(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(ad, ad), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(d, float64(0))))))
	goto b
y:
	o = base.F64_neg(d)
	h = base.F64_mul(o, o)
	p = base.F64_add(base.F64_mul(base.F64_mul(o, h), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(base.F64_mul(h, base.F64_mul(h, h)), base.F64_add(base.F64_mul(h, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), o)
	goto b
x:
	W = float64(1)
	e = base.F64_mul(d, d)
	X = base.F64_mul(e, float64(0.5))
	Y = base.F64_sub(W, X)
	Z = base.F64_mul(e, e)
	p = base.F64_add(Y, base.F64_add(base.F64_sub(base.F64_sub(W, Y), X), base.F64_sub(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(Z, Z), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(d, float64(0)))))
	goto b
}
