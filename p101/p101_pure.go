package p101

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p91"
	"unsafe"
)

func Fn1741(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, bC, bD, bE, bF, bG, h, bH, bI, bJ, bK, bL, bM, b, aw, A int32
	var r, V, i, bN, bO, bP, bQ, bR, bS, bT, g, bU, B, bV, ax, C int32
	var j, bW, ay, D, e, bX, W, X, k, az, E, bY, bZ, F, G, b0 int32
	var aA, b1, b2, Y, b3, aB, Z, aC, aD, b4, H, aE, aF, aG, aH, l int32
	var aI, d, I, b5, aJ, aK, b6, J, K, aL, aM, L, s, aN, aO, aP int32
	var aQ, aR, N, aS, O, b7, P, aT, b8, b9, aU, aV, ca, aa, aW, aX int32
	var aY, aZ, ab, a0, a1, cb, a2, a3, a4, Q, ac, ad, cc, a5, cd, ce int32
	var cf, a6, a7, a8, ae, a9, cg, ch, ci, ba, bb, cj, ck, bc, cl, R int32
	var S, T, af, U, cm, cn, bd, co, ag, cp, be, bf, ah, ai, aj, ak int32
	var al, cq, bg, cr, cs, ct, cu, cv, cw, cx, bh, cy, cz, cA, cB, cC int32
	var cD, cE, bi, cF, cG, n, am, cH, bj, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, bk, cQ, cR, cS, cT, cU, cV, cW, an, ao, ap, aq, ar, as, at int32
	var cX, bl, cY, cZ, c0, c1, c2, c3, c4, bm, c5, c6, c7, c8, c9, da int32
	var db, bn, dc, dd, o, au, de, bo, df, dg, dh, di, dj, dk, dl, dm int32
	var bp, dn, do, dp, dq, dr, ds, dt, bq, br, bs, bt, bu, bv, bw, du int32
	var bx, dv, dw, dx, dy, dz, dA, dB, by, dC, dD, dE, dF, dG, dH, dI int32
	var bz, dJ, dK, p, av, dL, bA, dM, dN, dO, dP, dQ, dR, dS, dT, bB int32
	var dU, dV, dW, dX, dY, dZ, d0, t, u, v, w, x, y, z, d1, d2 int32
	var d3, d4, d5, d6, q, d7, d8, d9 int32
	_, _, _, _, _ = b5, b6, cI, df, dM
	f = 0
	bC = m.G1
	if bC == 2 {
		goto d
	}
	b = l0
	aw = f
	A = f
	r = f
	V = f
	i = f
e:
	bN = m.G1
	if bN == 2 {
		goto f
	}
	g = f
g:
	bU = m.G1
	if bU != 0 {
		goto h
	}
	B = base.B2i32(b == 0)
i:
	bV = m.G1
	if bV == 0 {
		goto j
	}
	C = B
	j = V
k:
	bW = m.G1
	if bW == 0 {
		goto l
	}
	D = C
	e = A
m:
	bX = m.G1
	if bX == 0 {
		goto n
	}
	k = D
	az = f
	E = r
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	F = E
	G = i
q:
	b0 = m.G1
	aA = 0
	if base.B2i32(b0 == aA)|base.B2i32(g == aA) != 0 {
		goto r
	}
	Y = k
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	Z = Y
	aC = F
	aD = G
u:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	R = Z
	S = e
	T = aC
	af = j
	U = aD
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	ag = R
y:
	cp = m.G1
	if cp == 0 {
		goto z
	}
	ah = ag
	ai = S
	aj = T
	ak = af
	al = U
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	an = b
	ao = ah
	ap = ai
	aq = aj
	ar = ak
	as = al
	at = g
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(at == 3) != 0 {
		goto F
	}
G:
	dt = m.G1
	if dt == 0 {
		goto H
	}
	bq = an
	br = ao
	bs = ap
	bt = aq
	bu = ar
	bv = as
	bw = at
I:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(bw == 4) != 0 {
		goto J
	}
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b = bH
	aw = bL
	A = bM
	r = bI
	V = bJ
	i = bK
	goto e
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = z
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = y
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	m.StepsLeft = c
	return 0
f:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	g = bT
	goto g
h:
	B = aw
	goto i
j:
	if B != 0 {
		bq = b
		br = B
		bs = A
		bt = r
		bu = V
		bv = i
		bw = g
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = base.B2i32(ax == 0)
	j = ax
	goto k
l:
	if C != 0 {
		an = b
		ao = C
		ap = A
		aq = r
		ar = j
		as = i
		at = g
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = base.B2i32(ay == 0)
	e = ay
	goto m
n:
	if D != 0 {
		ah = D
		ai = e
		aj = r
		ak = j
		al = i
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	if X != W {
		k = X
		az = W
		E = base.B2i32(e != 1)
		goto o
	}
	m.StepsLeft = c
	return 1
p:
	if E != 0 {
		Z = k
		aC = E
		aD = i
		goto u
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = bZ
	G = az - k
	goto q
r:
	m.StepsLeft = c - 1
	b1 = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, F, k, G)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		t = b
		u = k
		v = e
		w = F
		x = j
		y = G
		z = 0
		goto a
	}
	Y = b1
	goto s
t:
	if Y == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25213239
		*(*int32)(unsafe.Add(a, uint32(b))) = 6
		m.StepsLeft = c
		return 0
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	m.StepsLeft = c
	return 1
v:
	H = 2
	aE = base.B2i32(e != H)
	if e != H {
		goto M
	}
	aF = H
N:
	if e != H {
		goto O
	}
	aG = 3
P:
	aH = base.B2i32(e == 2)
	l = Z
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	d = aI & 255
	if 0 <= aI {
		aL = d
		aM = 1
		goto b
	}
	if d&224 != 192 {
		goto R
	}
	L = d & 31
	s = 2
c:
	aN = 1
	aO = s - aN
	aP = 3
	aQ = aO & aP
	if uint32(aP) <= uint32(s-2) {
		goto S
	}
	aX = L
	aY = aN
T:
	aZ = aX
	ab = aY + l
	a0 = aQ
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a1 = aZ << 6
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a2 = a1 | cb&63
	a3 = 1
	a4 = a0 - a3
	if a4 != 0 {
		aZ = a2
		ab = ab + a3
		a0 = a4
		goto U
	}
	Q = a2
	ac = a1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + s
	if 65535 < uint32(ac) {
		goto W
	}
	ad = Q
X:
	a6 = aE
	a7 = ad
	a8 = int32(uint32(ad) >> 8)
	ae = 2
	a9 = aH
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(a9+cg))) = uint8(a8)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(ch+a6))) = uint8(a7)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = ae + ci
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bb != cj {
		l = bb
		goto Q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = cl
	S = bc
	T = ba - bc
	af = ae
	U = ck
	goto w
M:
	aF = 3
	goto N
O:
	aG = 2
	goto P
W:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = Q - 65536
	cd = int32(uint32(a5)>>18) - 40
	*(*uint8)(unsafe.Add(a, uint32(aH+cc))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cf = int32(uint32(a5) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(aE+ce))) = uint8(cf)
	a6 = aF
	a7 = Q
	a8 = int32(uint32(ac)>>8) - 36
	ae = 4
	a9 = aG
	goto Y
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + aM
	ad = aL
	goto X
R:
	I = d & 248
	b5 = base.B2i32(I == 240)
	if I == 240 {
		goto Z
	}
	aJ = 0
aa:
	if I == 240 {
		goto ab
	}
	aK = 0
ac:
	b6 = base.B2i32(d&240 == 224)
	if d&240 == 224 {
		goto ad
	}
	J = aK
ae:
	if d&240 == 224 {
		goto af
	}
	K = aJ
ag:
	if d&240 == 224 {
		L = J
		s = K
		goto c
	}
	if I != 240 {
		aL = J
		aM = K
		goto b
	}
	L = J
	s = K
	goto c
Z:
	aJ = 4
	goto aa
ab:
	aK = d & 7
	goto ac
ad:
	J = d & 15
	goto ae
af:
	K = 3
	goto ag
S:
	aR = L
	N = 0
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = 12
	O = l + N
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	P = 63
	aT = 6
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	aU = (aR<<(uint(aS)%32)|b7&P<<(uint(aT)%32)|b8&P)<<(uint(aS)%32) | b9&P<<(uint(aT)%32)
	aV = 4
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(O+aV))))
	aa = aU | ca&P
	aW = N + aV
	if aO&-4 != aW {
		aR = aa
		N = aW
		goto ah
	}
	if aQ == 0 {
		Q = aa
		ac = aU
		goto V
	}
	aX = aa
	aY = N + 5
	goto T
x:
	m.StepsLeft = c - 1
	cn = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, R, S, T)
	a = m.M
	c = m.StepsLeft
	bd = 1
	co = m.G1
	if co == bd {
		t = b
		u = R
		v = S
		w = T
		x = af
		y = U
		z = bd
		goto a
	}
	ag = cn
	goto y
z:
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25213239
		*(*int32)(unsafe.Add(a, uint32(b))) = 6
		m.StepsLeft = c
		return 0
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	m.StepsLeft = c
	return 1
B:
	bg = 0
	cr = m.G1
	if cr == 2 {
		goto ai
	}
	bh = bg
aj:
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	bi = bg
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	am = bh
an:
	cH = m.G1
	bj = 0
	if base.B2i32(cH == bj)|base.B2i32(bi == bj) != 0 {
		goto ao
	}
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
ar:
	cV = m.G1
	if cV == 1 {
		t = b
		u = ah
		v = ai
		w = aj
		x = ak
		y = al
		z = 2
		goto a
	}
	goto C
ai:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	bh = cx
	goto aj
as:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + bk
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = am
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + bk
	goto ar
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bi = cE
	goto al
am:
	cG = m.G0
	n = cG - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 38
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25246601
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25298578
	*(*int32)(unsafe.Add(a, uint32(n))) = 25251453
	am = n
	goto an
ao:
	m.StepsLeft = c - 1
	cI = Fn12631(m, 28475104, 25402088, am)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto as
	}
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bl = 0
	cY = m.G1
	if cY == 2 {
		goto at
	}
	bm = bl
au:
	c5 = m.G1
	if c5 == 2 {
		goto av
	}
	bn = bl
aw:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
	au = bm
ay:
	de = m.G1
	bo = 0
	if base.B2i32(de == bo)|base.B2i32(bn == bo) != 0 {
		goto az
	}
aA:
	dh = m.G1
	if dh == 0 {
		goto aB
	}
aC:
	ds = m.G1
	if ds == 1 {
		t = an
		u = ao
		v = ap
		w = aq
		x = ar
		y = as
		z = 3
		goto a
	}
	goto G
at:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bm = c4
	goto au
aD:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bp
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = au
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bp
	goto aC
av:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bn = db
	goto aw
ax:
	dd = m.G0
	o = dd - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 37
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25246601
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25298578
	*(*int32)(unsafe.Add(a, uint32(o))) = 25217567
	au = o
	goto ay
az:
	m.StepsLeft = c - 1
	df = Fn12631(m, 28475104, 25402088, au)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aD
	}
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bx = 0
	dv = m.G1
	if dv == 2 {
		goto aE
	}
	by = bx
aF:
	dC = m.G1
	if dC == 2 {
		goto aG
	}
	bz = bx
aH:
	dJ = m.G1
	if dJ == 0 {
		goto aI
	}
	av = by
aJ:
	dL = m.G1
	bA = 0
	if base.B2i32(dL == bA)|base.B2i32(bz == bA) != 0 {
		goto aK
	}
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
aN:
	dZ = m.G1
	if dZ == 1 {
		t = bq
		u = br
		v = bs
		w = bt
		x = bu
		y = bv
		z = 4
		goto a
	}
	goto K
aE:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	by = dB
	goto aF
aO:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bB
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = av
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bB
	goto aN
aG:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bz = dI
	goto aH
aI:
	dK = m.G0
	p = dK - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25246601
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25298578
	*(*int32)(unsafe.Add(a, uint32(p))) = 25215004
	av = p
	goto aJ
aK:
	m.StepsLeft = c - 1
	dM = Fn12631(m, 28475104, 25402088, av)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aO
	}
	goto aL
aM:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs, bt, bu, B, n int32
	var r, aB, aC, aD, s, bv, bw, bx, by, bz, bA, bB, f, bC, bD, aE int32
	var aF, N, C, u, bE, D, o, ag, aG, ah, y, aH, aI, bF, bG, E int32
	var F, O, bH, aJ, P, bI, bJ, bK, bL, bM, Q, bN, bO, bP, bQ, v int32
	var aK, aL, aM, bR, bS, bT, bU, bV, bW, bX, aN, bY, bZ, ai, aO, G int32
	var b0, b1, aj, R, ak, al, b2, aP, b3, b4, S, b5, aQ, b6, b7, am int32
	var b8, b9, ca, cb, cc, cd, T, ce, cf, cg, aR, ch, an, ci, U, cj int32
	var aS, ck, cl, ao, ap, aq, ar, cm, cn, V, co, cp, cq, H, aT, aU int32
	var aV, cr, cs, W, ct, aW, aX, aY, aZ, a0, w, p, c, d, cu, X int32
	var cv, a1, a2, cw, a3, a4, as, Y, q, cx, Z, at, au, cy, cz, cA int32
	var a5, cB, a6, a7, aa, a8, av, a9, e, aw, cC, cD, cE, ab, cF, cG int32
	var ac, cH, cI, cJ, z, cK, cL, cM, cN, ad, cO, cP, cQ, ax, cR, cS int32
	var ba, cT, cU, ae, cV, cW, cX, ay, cY, cZ, bb, c0, c1, af, c2, c3 int32
	var c4, az, c5, c6, bc, c7, bd, be, c8, I, J, K, L, c9, da, db int32
	var bf, bg, bh, bi, dc, dd, aA, de, df, dg, g, h, i, j, k, l int32
	var dh, di, dj, dk, dl, dm, x, dn, do, dp int32
	_ = ct
	A = 0
	bj = m.G1
	if bj == 2 {
		goto i
	}
	B = l0
	n = l1
	r = l2
	aB = A
	aC = A
	aD = A
	s = A
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	f = A
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	N = aB
	C = aC
	u = aD
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	E = B
	F = N
	O = C
p:
	bH = m.G1
	aJ = 0
	if base.B2i32(bH == aJ)|base.B2i32(f == aJ) != 0 {
		goto q
	}
	an = n
r:
	ci = m.G1
	if ci == 0 {
		goto s
	}
	U = an
t:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	ao = E
	ap = U
	aq = F
	ar = O
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	V = ao
z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	cq = m.G1
	if cq == 0 {
		goto C
	}
	H = V
	aT = ap
	aU = aq
	aV = ar
D:
	cr = m.G1
	if cr == 0 {
		goto E
	}
	aY = aT
	aZ = aU
	a0 = aV
F:
	w = H
	p = aY
	c = aZ
	d = a0
b:
	cu = m.G1
	if cu != 0 {
		goto G
	}
	X = base.B2i32(r == 0)
H:
	cv = m.G1
	if cv == 0 {
		goto I
	}
	as = X
	Y = p
	q = s
J:
	cx = m.G1
	if cx == 0 {
		goto K
	}
	au = as
L:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	a5 = au
P:
	cB = m.G1
	if cB == 0 {
		goto Q
	}
	e = a5
	aw = Y
R:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	cE = m.G1
	if cE != 0 {
		goto U
	}
	ab = base.B2i32(c == 2)
V:
	cF = m.G1
	if cF == 0 {
		goto W
	}
	ac = ab
X:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	z = d
Z:
	cK = m.G1
	if cK == 0 {
		goto aa
	}
	ad = ac
ab:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	ax = ad
ad:
	cR = m.G1
	if cR == 0 {
		goto ae
	}
	ae = ax
af:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	ay = ae
ah:
	cY = m.G1
	if cY == 0 {
		goto ai
	}
	af = ay
aj:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	az = af
al:
	c5 = m.G1
	if c5 == 0 {
		goto am
	}
an:
	bd = az
	be = z
ao:
	c8 = m.G1
	if c8 == 0 {
		goto ap
	}
	I = e
	J = bd
	K = be
	L = q
d:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
ar:
	db = m.G1
	if db == 0 {
		goto as
	}
	bf = I
	bg = J
	bh = K
	bi = L
at:
	dc = m.G1
	if dc == 0 {
		goto au
	}
	aA = bf
av:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	dg = m.G1
	if dg == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	br = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B = bo
	n = bu
	r = bp
	aB = bq
	aC = br
	aD = bs
	s = bt
	goto j
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 28
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	f = bB
	goto l
m:
	bD = m.G0
	aE = bD - 32
	m.G0 = aE
	aF = 2
	N = aF
	C = aF
	u = aE
	goto n
o:
	switch B {
	case 0:
		w = B
		p = n
		c = N
		d = C
		goto b
	case 1:
		goto az
	case 2:
	default:
		ao = B
		ap = n
		aq = N
		ar = C
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = base.B2i32(y != 2)
	if aH == 0 {
		goto aA
	}
	if y == 0 {
		goto e
	}
	if y&3 != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	bF = base.B2i32(aI&31 == 8)
	if aI&31 == 8 {
		w = bF
		p = n
		c = y
		d = ah
		goto b
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	E = bG
	F = y
	O = ah
	goto p
az:
	D = 2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = base.B2i32(o != D)
	if ag == 0 {
		goto aB
	}
	if o == 0 {
		goto aC
	}
	aG = base.B2i32(o&3 == 0)
	if o&3 == 0 {
		H = o
		aT = aG
		aU = D
		aV = C
		goto D
	}
	w = o
	p = aG
	c = D
	d = o
	goto b
aB:
	w = o
	p = ag
	c = D
	d = 2
	goto b
aC:
	w = o
	p = ag
	c = D
	d = o
	goto b
aA:
	w = aH
	p = n
	c = 2
	d = ah
	goto b
q:
	P = 0
	bI = m.G1
	if bI == 2 {
		goto aD
	}
	v = F
	aK = P
	aL = P
	aM = P
aE:
	bR = m.G1
	if bR == 2 {
		goto aF
	}
	aN = P
aG:
	bY = m.G1
	if bY == 0 {
		goto aH
	}
	aj = v
	R = aK
	ak = aL
	al = aM
aI:
	b2 = m.G1
	aP = 0
	if base.B2i32(b2 == aP)|base.B2i32(aN == aP) != 0 {
		goto aJ
	}
	S = R
aK:
	b5 = m.G1
	if b5 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ch = m.G1
	if ch == 1 {
		g = E
		h = n
		i = F
		j = O
		k = s
		l = 0
		goto a
	}
	an = aR
	goto r
aD:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = bN
	aK = bO
	aL = bQ
	aM = bP
	goto aE
aM:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aj
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ak
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	aR = 0
	goto f
aF:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aN = bX
	goto aG
aH:
	bZ = m.G0
	ai = bZ - 16
	m.G0 = ai
	if v == 0 {
		goto g
	}
	if v&3 != 0 {
		goto g
	}
	G = v + 4
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	b1 = Fn7578(m, b0)
	a = m.M
	b = m.StepsLeft
	aj = 0
	R = b1
	ak = ai + 15
	al = ai
	goto aI
g:
	switch v {
	case 0:
		G = 28506244
		goto c
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if v&1 != 0 {
		goto aP
	}
	aO = 28507740
aQ:
	G = aO
	goto c
aO:
	G = 28506240
	goto c
aN:
	G = 28506236
	goto c
aP:
	aO = 28506172
	goto aQ
aJ:
	m.StepsLeft = b - 1
	b3 = Fn10559(m, R, ak, 4920)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aM
	}
	S = b3
	goto aK
aL:
	if S == 2 {
		am = aj
		goto h
	}
	aQ = S + 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if b6&32 == 0 {
		am = aQ
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	am = b7
h:
	m.G0 = al + 16
	aR = am
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = an
	U = u + 16
	goto t
u:
	m.StepsLeft = b - 1
	Fn5036(m, E, 25344570, U)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ck = m.G1
	if ck == aS {
		g = E
		h = U
		i = F
		j = O
		k = s
		l = aS
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	V = cn
	goto z
A:
	m.StepsLeft = b - 1
	Fn5036(m, V, 25362035, u)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		g = V
		h = ap
		i = aq
		j = ar
		k = s
		l = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	W = cs & 31
	ct = base.B2i32(W == 8)
	if W == 8 {
		goto aR
	}
	aW = H
aS:
	if W == 8 {
		goto aT
	}
	aX = 2
aU:
	aY = W
	aZ = aX
	a0 = aW
	goto F
aR:
	aW = 2
	goto aS
aT:
	aX = H
	goto aU
G:
	X = w
	goto H
I:
	if X != 0 {
		I = X
		J = p
		K = d
		L = s
		goto d
	}
	a1 = r & 3
	if a1 != 0 {
		I = a1
		J = p
		K = d
		L = s
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	cw = base.B2i32(a2&31 != 12)
	if a2&31 != 12 {
		I = cw
		J = p
		K = d
		L = s
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a4 = a3 & -2
	as = a4
	Y = a3
	q = a4
	goto J
K:
	Z = as
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 27706020 {
		a5 = Z
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if at != 0 {
		Z = at
		goto aV
	}
	au = at
	goto L
M:
	m.StepsLeft = b - 1
	Fn5076(m, q, 27706020)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = au
		h = Y
		i = c
		j = d
		k = q
		l = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a6 = r + 20
	a7 = Y & 1
	if a7 == 0 {
		goto aW
	}
	av = a6
	a9 = a7
aX:
	*(*int32)(unsafe.Add(a, uint32(av)+368)) = 2
	e = av
	aw = a9
	goto R
aW:
	aa = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = base.B2i32(aa == 0)
	if aa == 0 {
		bf = aa
		bg = a8
		bh = d
		bi = q
		goto at
	}
	av = aa
	a9 = a8
	goto aX
S:
	m.StepsLeft = b - 1
	Fn1968(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = e
		h = aw
		i = c
		j = d
		k = q
		l = 4
		goto a
	}
	goto T
U:
	ab = aw
	goto V
W:
	if ab != 0 {
		bd = ab
		be = d
		goto ao
	}
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = cG
	goto X
Y:
	m.StepsLeft = b - 1
	cI = Fn5974(m, c, ac)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = e
		h = ac
		i = c
		j = d
		k = q
		l = 5
		goto a
	}
	z = cI
	goto Z
aa:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	cM = cL&254 | base.B2i32(z&-3 != 0)
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = cN
	goto ab
ac:
	m.StepsLeft = b - 1
	cP = Fn5974(m, c, ad)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = e
		h = ad
		i = c
		j = z
		k = q
		l = 6
		goto a
	}
	ax = cP
	goto ad
ae:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if ax&-3 != 0 {
		goto aY
	}
	ba = 0
aZ:
	cT = cS&253 | ba
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = cU
	goto af
aY:
	ba = 2
	goto aZ
ag:
	m.StepsLeft = b - 1
	cW = Fn5974(m, c, ae)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = e
		h = ae
		i = c
		j = z
		k = q
		l = 7
		goto a
	}
	ay = cW
	goto ah
ai:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if ay&-3 != 0 {
		goto a0
	}
	bb = 0
a1:
	c0 = cZ&251 | bb
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(c0)
	c1 = *(*int32)(unsafe.Add(a, _consts[4]))
	af = c1
	goto aj
a0:
	bb = 4
	goto a1
ak:
	m.StepsLeft = b - 1
	c3 = Fn5974(m, c, af)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		g = e
		h = af
		i = c
		j = z
		k = q
		l = 8
		goto a
	}
	az = c3
	goto al
am:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if az&-3 != 0 {
		goto a2
	}
	bc = 0
a3:
	c7 = c6&247 | bc
	*(*uint8)(unsafe.Add(a, uint32(e)+392)) = uint8(c7)
	goto an
a2:
	bc = 8
	goto a3
ap:
	m.G0 = u + 32
	m.StepsLeft = b
	return r
aq:
	m.StepsLeft = b - 1
	Fn5077(m, r, 25217657)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = I
		h = J
		i = c
		j = K
		k = L
		l = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = dd
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5036(m, aA, 25186623, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		g = aA
		h = bg
		i = c
		j = bh
		k = bi
		l = 10
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cO, cP, cQ, cR, cS, u, cT, cU, cV, cW, cX, cY, cZ, c, q int32
	var v, K, bs, bt, L, c0, c1, c2, c3, c4, c5, c6, e, c7, c8, bu int32
	var Z, o, c9, bv, bw, da, bx, by, aQ, aa, p, db, ab, aR, aS, dc int32
	var bz, dd, de, bA, df, bB, dg, A, bC, dh, di, dj, dk, aT, bD, ac int32
	var x, H, aU, dl, aV, dm, dn, do, dp, dq, bE, dr, ds, ad, bF, dt int32
	var du, dv, dw, dx, dy, dz, bG, dA, bH, B, bI, dB, dC, dD, bJ, dE int32
	var dF, aW, dG, bK, dH, dI, dJ, dK, dL, dM, dN, bL, dO, dP, dQ, bM int32
	var bN, dR, bO, dS, bP, dT, N, aX, dU, ae, dV, dW, dX, dY, dZ, aY int32
	var d0, d1, d2, O, bQ, bR, d3, d4, d5, d6, d7, d8, d9, P, ea, eb int32
	var bS, bT, C, bU, Q, ec, ed, ee, bV, ef, eg, aZ, eh, af, ei, R int32
	var ej, ek, bW, el, ag, em, bX, en, ah, eo, ep, eq, a0, er, a1, es int32
	var et, eu, ai, aj, ak, ev, ew, ex, ey, ez, eA, a2, eB, eC, eD, bY int32
	var eE, a3, eF, S, T, U, V, W, eG, eH, eI, a4, al, am, an, ao int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, ap, eR, eS, eT, eU, eV, eW, eX int32
	var a5, eY, bZ, eZ, e0, aq, e1, e2, b0, e3, b1, e4, b2, b3, e5, e6 int32
	var e7, e8, e9, b4, fa, fb, fc, fd, fe, b5, ff, ar, fg, fh, fi, b6 int32
	var as, at, a6, au, fj, av, fk, a7, fl, fm, fn, fo, fp, b7, fq, fr int32
	var aw, b8, fs, ft, fu, fv, fw, fx, fy, b9, fz, ca, D, cb, fA, fB int32
	var fC, cc, fD, fE, a8, fF, cd, fG, fH, fI, fJ, fK, fL, fM, ce, fN int32
	var fO, fP, cf, fQ, a9, fR, X, ax, ay, az, aA, fS, cg, fT, fU, fV int32
	var fW, fX, ba, fY, fZ, f0, aB, bb, bc, f1, f2, f3, f4, f5, f6, f7 int32
	var bd, f8, ch, f9, ga, be, gb, ci, gc, gd, cj, ck, ge, gf, gg, gh int32
	var gi, gj, bf, gk, gl, gm, gn, gp, aC, I, d, t, E, gq, gr, aD int32
	var gs, gt, cl, F, gu, bg, gv, gw, gx, gy, gz, bh, gA, gB, cm, cn int32
	var gC, gD, gE, gF, gG, gH, gI, bi, gJ, gK, Y, aE, gL, co, gM, cp int32
	var gN, gO, bj, gP, cq, cr, gQ, gR, cs, gS, ct, cu, gT, cv, cw, gU int32
	var gV, gW, gX, gY, gZ, bk, g0, g1, g2, cx, g3, y, g4, cy, cz, g5 int32
	var g6, bl, bm, g7, g8, aF, aG, g9, ha, hb, aH, hc, hd, he, aI, hf int32
	var hg, hh, bn, aJ, aK, hi, hj, hk, hl, hm, hn, ho, hp, aL, hq, hr int32
	var hs, ht, hu, hv, hw, bo, hx, cA, hy, hz, aM, hA, hB, cB, hC, cC int32
	var hD, cD, cE, hE, hF, hG, hH, hI, cF, hJ, hK, hL, hM, hN, cG, hO int32
	var aN, hP, hQ, hR, cH, cI, cJ, hS, hT, bp, hU, hV, hW, f, g, h int32
	var i, j, k, hX, hY, hZ, h0, h1, h2, w, h3, h4, h5 int32
	var cK, h6, h7, r, s, cL, G, z, h8, bq, cM, aO, aP, br, cN, l int64
	var n int64
	J = 0
	cK = 0
	cO = m.G1
	if cO == 2 {
		goto s
	}
	c = l0
	q = l1
	v = l2
	K = J
	bs = J
	bt = J
	L = J
	r = cK
	s = cK
t:
	c0 = m.G1
	if c0 == 2 {
		goto u
	}
	e = J
v:
	c7 = m.G1
	if c7 == 0 {
		goto w
	}
	Z = bs
	o = bt
x:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	aQ = K
	aa = Z
	p = L
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	aS = aQ
B:
	dc = m.G1
	bz = 0
	if base.B2i32(dc == bz)|base.B2i32(e == bz) != 0 {
		goto C
	}
D:
	de = m.G1
	if de == 0 {
		goto E
	}
	bA = aS
F:
	df = m.G1
	if df == 0 {
		goto G
	}
	ac = c
	x = q
	H = bA
	aU = aa
H:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 1) != 0 {
		goto I
	}
	bO = ac
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	N = bO
	aX = aU
L:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	a3 = aX
N:
	eF = m.G1
	if eF == 0 {
		aC = N
		I = x
		d = H
		t = a3
		E = p
		goto c
	}
	S = N
	T = x
	U = H
	V = a3
	W = p
d:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	eI = m.G1
	if eI == 0 {
		goto Q
	}
	a4 = S
	al = T
	am = U
	an = V
	ao = W
R:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	ar = a4
T:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	fi = m.G1
	if fi == 0 {
		goto W
	}
	b6 = ar
	as = al
	at = am
	a6 = an
	au = ao
X:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	av = b6
Z:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	a9 = av
ab:
	fR = m.G1
	if fR == 0 {
		goto ac
	}
	X = a9
	ax = as
	ay = at
	az = a6
	aA = au
e:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	gp = m.G1
	if gp == 0 {
		goto af
	}
	aC = X
	I = ax
	d = ay
	t = az
	E = aA
c:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	aD = aC
ah:
	gs = m.G1
	if gs == 0 {
		goto ai
	}
	F = aD
	G = r
	z = s
aj:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
	y = I
al:
	g4 = m.G1
	if g4 == 0 {
		goto am
	}
	aF = F
	aG = E
an:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
	aH = aF
ap:
	hc = m.G1
	if hc == 0 {
		goto aq
	}
	aI = y
ar:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	hh = m.G1
	if hh == 0 {
		goto au
	}
	bn = aH
	aJ = aI
	aK = aG
	aO = G
	aP = z
av:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(e == 11) != 0 {
		goto aw
	}
	aN = bn
ax:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(e == 12) != 0 {
		goto ay
	}
az:
	hR = m.G1
	if hR == 0 {
		goto aA
	}
	cH = aN
	cI = aJ
	cJ = aK
	br = aO
	cN = aP
aB:
	hS = m.G1
	if hS == 0 {
		goto aC
	}
	bp = cH
aD:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 13) != 0 {
		goto aE
	}
aF:
	hW = m.G1
	if hW == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 44
	cS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	cU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(u)+24))
	h6 = *(*int64)(unsafe.Add(a, uint32(u)+28))
	h7 = *(*int64)(unsafe.Add(a, uint32(u)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = cT
	q = cZ
	v = cU
	K = cV
	bs = cW
	bt = cX
	L = cY
	r = h6
	s = h7
	goto t
a:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = k
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(w)+36)) = n
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 44
	m.StepsLeft = b
	return 0
u:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	e = c6
	goto v
w:
	c8 = m.G0
	bu = c8 - 16
	m.G0 = bu
	Z = base.B2i32(v == 0)
	o = bu
	goto x
y:
	if Z != 0 {
		S = c
		T = q
		U = K
		V = Z
		W = L
		goto d
	}
	bv = v & 3
	if bv != 0 {
		S = c
		T = q
		U = K
		V = bv
		W = L
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	da = base.B2i32(bw&31 != 12)
	if bw&31 != 12 {
		S = c
		T = q
		U = K
		V = da
		W = L
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	by = bx & -2
	aQ = by
	aa = by
	p = bx
	goto z
A:
	ab = aQ
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 27706212 {
		bA = ab
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if aR != 0 {
		ab = aR
		goto aH
	}
	aS = aR
	goto B
C:
	m.StepsLeft = b - 1
	Fn5076(m, aa, 27706212)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		f = c
		g = q
		h = aS
		i = aa
		j = p
		l = r
		n = s
		k = 0
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bB = v + 20
	if p&1 == 0 {
		goto aI
	}
	A = bB
aJ:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	dh = base.B2i32(bC == 0)
	if bC == 0 {
		a4 = c
		al = q
		am = A
		an = dh
		ao = p
		goto R
	}
	di = base.B2i32(c <= 0)
	if c <= 0 {
		X = c
		ax = q
		ay = A
		az = di
		aA = p
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dj
	dk = base.B2i32(c == 1)
	if c == 1 {
		b6 = c
		as = q
		at = A
		a6 = dk
		au = p
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aT
	bD = base.B2i32(c != 2)
	if c != 2 {
		X = c
		ax = aT
		ay = A
		az = bD
		aA = p
		goto e
	}
	ac = o + 12
	x = aT
	H = A
	aU = bD
	goto H
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(bB)))
	A = dg
	goto aJ
I:
	aV = 0
	dm = m.G1
	if dm == 2 {
		goto aK
	}
	ad = ac
	bF = aV
aL:
	dt = m.G1
	if dt == 2 {
		goto aM
	}
	bG = aV
aN:
	dA = m.G1
	if dA == 0 {
		goto aO
	}
	B = bF
	bI = aV
aP:
	dB = m.G1
	if dB == 0 {
		goto aQ
	}
aR:
	dD = m.G1
	bJ = 0
	if base.B2i32(dD == bJ)|base.B2i32(bG == bJ) != 0 {
		goto aS
	}
	aW = B
aT:
	dG = m.G1
	if dG == 0 {
		goto aU
	}
aV:
	bK = aW
aW:
	dH = m.G1
	if dH == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = 1
	dR = m.G1
	if dR == bN {
		f = ac
		g = x
		h = H
		i = aU
		j = p
		l = r
		n = s
		k = bN
		goto a
	}
	bO = bM
	goto J
aK:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bE)))
	ds = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ad = dr
	bF = ds
	goto aL
aY:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ad
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = B
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bM = 0
	goto f
aM:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bG = dz
	goto aN
aO:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = bH
	bI = base.B2i32(bH == 0)
	goto aP
aQ:
	if bI != 0 {
		goto g
	}
	if B&3 != 0 {
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	if dC&31 == 5 {
		bK = B
		goto aW
	}
g:
	goto aR
aS:
	m.StepsLeft = b - 1
	dE = Fn7622(m, B, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aY
	}
	aW = dE
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW
	goto aV
aX:
	bM = bK
	goto f
K:
	bP = 0
	dT = base.B2i32(x == 2)
	if x == 2 {
		aC = dT
		I = x
		d = H
		t = bP
		E = p
		goto c
	}
	N = o + 8
	aX = bP
	goto L
M:
	ae = 0
	dV = m.G1
	if dV == 2 {
		goto aZ
	}
	O = N
	bQ = ae
	bR = ae
a0:
	d3 = m.G1
	if d3 == 2 {
		goto a1
	}
	P = ae
a2:
	ea = m.G1
	if ea == 0 {
		goto a3
	}
	C = bQ
	bU = ae
	Q = bR
a4:
	ec = m.G1
	if ec == 0 {
		goto a5
	}
a6:
	ee = m.G1
	bV = 0
	if base.B2i32(ee == bV)|base.B2i32(P == bV) != 0 {
		goto a7
	}
	aZ = C
a8:
	eh = m.G1
	if eh == 0 {
		goto a9
	}
ba:
	af = aZ
bb:
	ei = m.G1
	if ei != 0 {
		goto bc
	}
	R = Q + 12
bd:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(P == 1) != 0 {
		goto be
	}
	ag = af
bf:
	em = m.G1
	if em == 0 {
		goto bg
	}
	ah = ag
bh:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(P == 2) != 0 {
		goto bi
	}
bj:
	eq = m.G1
	if eq == 0 {
		goto bk
	}
	a0 = ah
bl:
	er = m.G1
	if er == 0 {
		goto bm
	}
	a1 = a0
bn:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(P == 3) != 0 {
		goto bo
	}
bp:
	eu = m.G1
	if eu == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eE = m.G1
	if eE == 1 {
		f = N
		g = x
		h = H
		i = aX
		j = p
		l = r
		n = s
		k = 2
		goto a
	}
	a3 = bY
	goto N
aZ:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	O = d0
	bQ = d1
	bR = d2
	goto a0
b:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ak
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ai
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = Q
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	bY = 0
	goto h
a1:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	P = d9
	goto a2
a3:
	eb = m.G0
	bS = eb - 16
	m.G0 = bS
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	C = bT
	bU = base.B2i32(bT == 0)
	Q = bS
	goto a4
a5:
	if bU != 0 {
		goto i
	}
	if C&3 != 0 {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if ed&31 == 5 {
		af = C
		goto bb
	}
i:
	goto a6
a7:
	m.StepsLeft = b - 1
	ef = Fn7622(m, C, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ai = O
		aj = C
		ak = 0
		goto b
	}
	aZ = ef
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	goto ba
bc:
	R = O
	goto bd
be:
	m.StepsLeft = b - 1
	ek = Fn9578(m, af, R)
	a = m.M
	b = m.StepsLeft
	bW = 1
	el = m.G1
	if el == bW {
		ai = R
		aj = af
		ak = bW
		goto b
	}
	ag = ek
	goto bf
bg:
	if ag != 0 {
		a0 = ag
		goto bl
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	en = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if en != 0 {
		a1 = bX
		goto bn
	}
	ah = bX
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5036(m, ah, 25257808, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		ai = R
		aj = ah
		ak = 2
		goto b
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	m.G0 = Q + 16
	bY = a0
	goto h
bo:
	m.StepsLeft = b - 1
	Fn5036(m, a1, 25220861, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		ai = R
		aj = a1
		ak = 3
		goto b
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5077(m, v, 25263587)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = S
		g = T
		h = U
		i = V
		j = W
		l = r
		n = s
		k = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	eK = m.G1
	if eK == 2 {
		goto br
	}
	ap = 25228925
bs:
	eR = m.G1
	if eR == 2 {
		goto bt
	}
	a5 = 0
bu:
	eY = m.G1
	bZ = 0
	if base.B2i32(eY == bZ)|base.B2i32(a5 == bZ) != 0 {
		goto bv
	}
	aq = ap
bw:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(a5 == 1) != 0 {
		goto bx
	}
	b1 = aq
by:
	e4 = m.G1
	if e4 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ff = m.G1
	if ff == 1 {
		f = a4
		g = al
		h = am
		i = an
		j = ao
		l = r
		n = s
		k = 4
		goto a
	}
	ar = b5
	goto T
br:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	ap = eQ
	goto bs
k:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = b3
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + b4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = b2
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + b4
	b5 = 0
	goto j
bt:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	a5 = eX
	goto bu
bv:
	m.StepsLeft = b - 1
	eZ = Fn9499(m, ap)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		b2 = ap
		b3 = 0
		goto k
	}
	aq = eZ
	goto bw
bx:
	m.StepsLeft = b - 1
	e2 = Fn10566(m, aq)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	e3 = m.G1
	if e3 == b0 {
		b2 = aq
		b3 = b0
		goto k
	}
	b1 = e2
	goto by
bz:
	b5 = b1
	goto j
U:
	m.StepsLeft = b - 1
	Fn5036(m, ar, 25263475, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = ar
		g = al
		h = am
		i = an
		j = ao
		l = r
		n = s
		k = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	av = o + 12
	goto Z
aa:
	a7 = 0
	fl = m.G1
	if fl == 2 {
		goto bA
	}
	aw = av
	b8 = a7
bB:
	fs = m.G1
	if fs == 2 {
		goto bC
	}
	b9 = a7
bD:
	fz = m.G1
	if fz == 0 {
		goto bE
	}
	D = b8
	cb = a7
bF:
	fA = m.G1
	if fA == 0 {
		goto bG
	}
bH:
	fC = m.G1
	cc = 0
	if base.B2i32(fC == cc)|base.B2i32(b9 == cc) != 0 {
		goto bI
	}
	a8 = D
bJ:
	fF = m.G1
	if fF == 0 {
		goto bK
	}
bL:
	cd = a8
bM:
	fG = m.G1
	if fG == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fQ = m.G1
	if fQ == 1 {
		f = av
		g = as
		h = at
		i = a6
		j = au
		l = r
		n = s
		k = 6
		goto a
	}
	a9 = cf
	goto ab
bA:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 8
	fp = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(b7)))
	fr = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	aw = fq
	b8 = fr
	goto bB
bO:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aw
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = D
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 8
	cf = 0
	goto l
bC:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	b9 = fy
	goto bD
bE:
	ca = *(*int32)(unsafe.Add(a, uint32(aw)))
	D = ca
	cb = base.B2i32(ca == 0)
	goto bF
bG:
	if cb != 0 {
		goto m
	}
	if D&3 != 0 {
		goto m
	}
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if fB&31 == 5 {
		cd = D
		goto bM
	}
m:
	goto bH
bI:
	m.StepsLeft = b - 1
	fD = Fn7622(m, D, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bO
	}
	a8 = fD
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(aw))) = a8
	goto bL
bN:
	cf = cd
	goto l
ac:
	aC = a9
	I = as
	d = at
	t = 0
	E = au
	goto c
ad:
	cg = 2
	fT = m.G1
	if fT == cg {
		goto bP
	}
	aB = X
	bb = 1
	bc = cg
bQ:
	f1 = m.G1
	if f1 == 2 {
		goto bR
	}
	bd = 0
bS:
	f8 = m.G1
	ch = 0
	if base.B2i32(f8 == ch)|base.B2i32(bd == ch) != 0 {
		goto bT
	}
	be = aB
bU:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(bd == 1) != 0 {
		goto bV
	}
bW:
	gd = m.G1
	if gd == 0 {
		goto bX
	}
bY:
	gn = m.G1
	if gn == 1 {
		f = X
		g = ax
		h = ay
		i = az
		j = aA
		l = r
		n = s
		k = 7
		goto a
	}
	goto ae
bP:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ba)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	aB = fY
	bb = fZ
	bc = f0
	goto bQ
n:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = ck
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cj
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	goto bY
bR:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	bd = f7
	goto bS
bT:
	m.StepsLeft = b - 1
	f9 = Fn10800(m, aB, bb, bc)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		cj = aB
		ck = 0
		goto n
	}
	be = f9
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5210(m, be)
	a = m.M
	b = m.StepsLeft
	ci = 1
	gc = m.G1
	if gc == ci {
		cj = be
		ck = ci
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
ag:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aD = gr
	goto ah
ai:
	if aD != 0 {
		bn = aD
		aJ = I
		aK = E
		aO = r
		aP = s
		goto av
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	cL = base.I64_extend_i32_s(cl)
	F = cl
	G = cL + 20
	z = cL
	goto aj
ak:
	bg = 0
	gv = m.G1
	if gv == 2 {
		goto bZ
	}
	bq = G
	cm = bg
	cn = bg
b0:
	gC = m.G1
	if gC == 2 {
		goto b1
	}
	bi = bg
b2:
	gJ = m.G1
	if gJ == 0 {
		goto b3
	}
	Y = cm
	aE = cn
b4:
	gL = m.G1
	if Y != 0 {
		goto b5
	}
	co = 1
b6:
	if co != 0 {
		goto b7
	}
	cr = Y
b8:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(bi == 1) != 0 {
		goto b9
	}
	ct = aE
ca:
	cu = ct
cb:
	gT = m.G1
	if gT == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g3 = m.G1
	if g3 == 1 {
		f = F
		g = I
		h = d
		i = t
		j = E
		l = G
		n = z
		k = 8
		goto a
	}
	y = cx
	goto al
bZ:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 16
	gz = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(gz)))
	h8 = *(*int64)(unsafe.Add(a, uint32(bh)))
	gA = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bq = h8
	cm = gB
	cn = gA
	goto b0
p:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = cw
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(bk))) = bq
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = aE
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 16
	cx = 0
	goto o
b1:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bi = gI
	goto b2
b3:
	gK = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = gK
	aE = 0
	goto b4
b5:
	co = gL
	goto b6
b7:
	gM = m.G1
	cp = 0
	if base.B2i32(gM == cp)|base.B2i32(bi == cp) != 0 {
		goto cd
	}
	bj = Y
ce:
	gP = m.G1
	if bj != 0 {
		goto cf
	}
	cq = 1
cg:
	if cq == 0 {
		cu = aE
		goto cb
	}
	cr = bj
	goto b8
cd:
	m.StepsLeft = b - 1
	gN = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		cv = Y
		cw = 0
		goto p
	}
	bj = gN
	goto ce
cf:
	cq = gP
	goto cg
b9:
	m.StepsLeft = b - 1
	gR = Fn2251(m, bq)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gS = m.G1
	if gS == cs {
		cv = cr
		cw = cs
		goto p
	}
	ct = gR
	goto ca
cc:
	cx = cu
	goto o
am:
	if y == 0 {
		cH = F
		cI = y
		cJ = E
		br = G
		cN = z
		goto aB
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cz = cy + 16
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+1)))
	if g5&32 != 0 {
		goto ch
	}
	bl = cz
ci:
	if F != 0 {
		goto cj
	}
ck:
	bm = F + y
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = 0
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(bm))) = cM
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = g7 + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = g8
	aG = bl
	goto an
ch:
	g6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	bl = g6
	goto ci
cj:
	base.MemoryCopy(m, y, bl, F)
	goto ck
ao:
	m.StepsLeft = b - 1
	ha = Fn2324(m, aF, t, y, z, z, 3)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = aF
		g = y
		h = d
		i = t
		j = aG
		l = G
		n = z
		k = 9
		goto a
	}
	aH = ha
	goto ap
aq:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hd - 1
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = he
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2118(m, aI, aH)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		f = aH
		g = aI
		h = d
		i = t
		j = aG
		l = G
		n = z
		k = 10
		goto a
	}
	goto at
au:
	m.G0 = o + 16
	m.StepsLeft = b
	return v
aw:
	hj = m.G1
	if hj == 2 {
		goto cl
	}
	aL = 25228248
cm:
	hq = m.G1
	if hq == 2 {
		goto cn
	}
	bo = 0
co:
	hx = m.G1
	cA = 0
	if base.B2i32(hx == cA)|base.B2i32(bo == cA) != 0 {
		goto cp
	}
	aM = aL
cq:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(bo == 1) != 0 {
		goto cr
	}
	cC = aM
cs:
	hD = m.G1
	if hD == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hO = m.G1
	if hO == 1 {
		f = bn
		g = aJ
		h = d
		i = t
		j = aK
		l = aO
		n = aP
		k = 11
		goto a
	}
	aN = cG
	goto ax
cl:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	aL = hp
	goto cm
r:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = cE
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	cF = 4
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + cF
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = cD
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + cF
	cG = 0
	goto q
cn:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	bo = hw
	goto co
cp:
	m.StepsLeft = b - 1
	hy = Fn9499(m, aL)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		cD = aL
		cE = 0
		goto r
	}
	aM = hy
	goto cq
cr:
	m.StepsLeft = b - 1
	hB = Fn10566(m, aM)
	a = m.M
	b = m.StepsLeft
	cB = 1
	hC = m.G1
	if hC == cB {
		cD = aM
		cE = cB
		goto r
	}
	cC = hB
	goto cs
ct:
	cG = cC
	goto q
ay:
	m.StepsLeft = b - 1
	Fn5036(m, aN, 25292205, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		f = aN
		g = aJ
		h = d
		i = t
		j = aK
		l = aO
		n = aP
		k = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(o))) = br
	hT = *(*int32)(unsafe.Add(a, _consts[6]))
	bp = hT
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5036(m, bp, 25230813, o)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		f = bp
		g = cI
		h = d
		i = t
		j = cJ
		l = br
		n = cN
		k = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2768(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bf, bg, bh, bi, bj, f, bk, bl, bm, bn, bo, bp, bq, c, ai int32
	var aj, ak, al, am, an, br, bs, bt, bu, bv, bw, bx, g, by, ao, ap int32
	var aq, h, l, i, ar, as, R, bz, at, G, n, bA, u, bB, au, bC int32
	var av, bD, bE, H, bF, bG, aw, ax, S, bH, ay, az, v, aA, bI, aB int32
	var aC, T, U, bJ, aD, bK, o, w, x, bL, aE, bM, bN, aF, bO, I int32
	var bP, aG, bQ, V, bR, W, aH, X, bS, J, bT, bU, bV, y, aI, bW int32
	var bX, bY, z, A, bZ, aJ, b0, aK, aL, aM, aN, b1, Y, b2, aO, aP int32
	var aQ, b3, b4, aR, b5, b6, aS, b7, j, K, L, b8, B, b9, ca, aT int32
	var cb, cc, cd, ce, aU, aV, C, Z, cf, aW, aX, aY, aa, aZ, cg, ch int32
	var N, a0, a1, ci, a2, cj, ck, a3, D, ab, ac, cl, cm, a4, cn, a5 int32
	var a6, co, cp, cq, a7, a8, a9, O, ad, ae, cr, cs, ct, P, cu, ba int32
	var bb, bc, cv, E, cw, cx, cy, af, cz, bd, Q, ag, cA, cB, cC, F int32
	var cD, cE, ah, cF, cG, cH, be, d, cI, p, q, r, s, t, cJ, cK int32
	var cL, cM, cN, cO, k, cP, cQ, cR int32
	e = 0
	bf = m.G1
	if bf == 2 {
		goto e
	}
	c = l0
	ai = e
	aj = e
	ak = e
	al = e
	am = e
	an = e
f:
	br = m.G1
	if br == 2 {
		goto g
	}
	g = e
h:
	by = m.G1
	if by == 0 {
		goto i
	}
	aq = ai
	h = al
	l = am
	i = an
j:
	ar = aq
	as = aj
	R = ak
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = m.G1
	if bz == 0 {
		goto l
	}
	G = ar
	n = as
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	u = G
o:
	bB = m.G1
	if u != 0 {
		goto p
	}
	au = 1
q:
	if au != 0 {
		goto r
	}
	ax = u
	S = n
s:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	aB = ax
	aC = S
u:
	T = aB
	U = aC
c:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	o = T
	w = U
	x = R
w:
	bL = m.G1
	if x != 0 {
		goto x
	}
	aE = 1
y:
	if aE == 0 {
		V = w
		goto d
	}
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	I = w
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	V = I
d:
	bR = m.G1
	if bR == 0 {
		goto C
	}
	aH = V
D:
	X = aH
E:
	bS = m.G1
	if bS == 0 {
		goto F
	}
	J = o
G:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
I:
	bV = m.G1
	if bV == 0 {
		d = J
		goto a
	}
	y = J
	aI = X
J:
	bW = m.G1
	if bW == 0 {
		goto K
	}
	z = aI
	A = x
L:
	bZ = m.G1
	if A != 0 {
		goto M
	}
	aJ = 1
N:
	if aJ != 0 {
		goto O
	}
	D = y
	ab = z
	ac = A
P:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	O = D
	ad = ab
	ae = i
R:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	P = O
T:
	cu = m.G1
	if P != 0 {
		goto U
	}
	ba = 1
V:
	if ba == 0 {
		d = P
		goto a
	}
	bb = P
	bc = ad
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto X
	}
	Q = bb
	ag = bc
Y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	F = Q
aa:
	cD = m.G1
	if cD|F == 0 {
		bb = F
		bc = ag
		goto W
	}
	cE = m.G1
	if cE == 0 {
		d = F
		goto a
	}
	ah = F
ab:
	cF = m.G1
	if cF == 0 {
		goto ac
	}
	be = ah
ad:
	d = be
a:
	cI = m.G1
	if cI == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 28
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bk
	ai = bq
	aj = bl
	ak = bm
	al = bn
	am = bo
	an = bp
	goto f
b:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = t
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = s
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
	m.StepsLeft = b
	return 0
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto h
i:
	ao = m.G0
	ap = ao - 16
	m.G0 = ap
	aq = ao
	h = ap
	l = c + 70
	i = c + 120
	goto j
l:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = base.B2i32(at == 0)
	n = at
	goto m
n:
	if G != 0 {
		T = G
		U = n
		goto c
	}
	u = base.B2i32(uint32(n) < 3)
	goto o
p:
	au = bB
	goto q
r:
	bC = m.G1
	av = 0
	if base.B2i32(bC == av)|base.B2i32(g == av) != 0 {
		goto af
	}
	H = u
ag:
	bF = m.G1
	if bF != 0 {
		goto ah
	}
	if H != 0 {
		d = H
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aw = bG
ai:
	ax = H
	S = aw
	goto s
af:
	m.StepsLeft = b - 1
	bD = Fn2496(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		p = u
		q = n
		r = R
		s = i
		t = 0
		goto b
	}
	H = bD
	goto ag
ah:
	aw = n
	goto ai
t:
	ay = 101
	az = S&255 - 1
	switch az {
	case 0:
		d = ay
		goto a
	case 1:
	default:
		T = ay
		U = az
		goto c
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = base.B2i32(aA < v)
	if aA < v {
		d = v
		goto a
	}
	aB = v
	aC = bI
	goto u
v:
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+116))
	o = bK
	w = aD
	x = base.B2i32(aD == 0)
	goto w
x:
	aE = bL
	goto y
z:
	m.StepsLeft = b - 1
	bN = m.T0[w].(func(*base.Module, int32) int32)(m, 412)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bO = m.G1
	if bO == aF {
		p = o
		q = w
		r = x
		s = i
		t = aF
		goto b
	}
	I = bN
	goto A
B:
	aG = base.B2i32(I == 0)
	if I == 0 {
		V = aG
		goto d
	}
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bQ)
	X = aG
	goto E
C:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if W != 0 {
		y = o
		aI = W
		goto J
	}
	aH = W
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 80619
	*(*int32)(unsafe.Add(a, uint32(h))) = 25227828
	J = 11
	goto G
H:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, h)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		p = J
		q = X
		r = x
		s = i
		t = 2
		goto b
	}
	goto I
K:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	z = bY
	A = base.B2i32(bX == 0)
	goto L
M:
	aJ = bZ
	goto N
O:
	b0 = m.G1
	if z != 0 {
		goto aj
	}
	aK = 1
ak:
	if aK != 0 {
		goto al
	}
	aY = y
	aa = z
	aZ = A
am:
	cg = m.G1
	if cg == 0 {
		goto an
	}
	D = aY
	ab = aa
	ac = aZ
	goto P
aj:
	aK = b0
	goto ak
al:
	aL = y
	aM = z
	aN = A
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto ap
	}
	j = aL
	K = aM
	L = aN
aq:
	b8 = m.G1
	if b8|L == 0 {
		goto ar
	}
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto as
	}
at:
	cd = m.G1
	if cd == 0 {
		goto au
	}
	aU = K
av:
	aV = j
	C = aU
	Z = L
aw:
	cf = m.G1
	if cf == 0 {
		goto ax
	}
	aX = aV
ay:
	aY = aX
	aa = C
	aZ = Z
	goto am
ap:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if Y != 0 {
		aO = 0
		*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(aO)
		aP = 1
		aQ = Y - aP
		*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aQ)
		b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		b4 = b3 & 249
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b4)
		aR = int32(*(*uint16)(unsafe.Add(a, uint32(l+base.I32_extend8_s(Y)<<(uint(aP)%32)))))
		*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(aR)
		b5 = *(*int32)(unsafe.Add(a, uint32(c)+116))
		b6 = *(*int32)(unsafe.Add(a, uint32(i+base.I32_extend8_s(aQ)<<2)))
		*(*int32)(unsafe.Add(a, uint32(c)+116)) = b6
		aS = *(*int32)(unsafe.Add(a, uint32(b5)+72))
		b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+28)))
		j = aS
		K = aR
		L = base.B2i32(b7&32 == aO)
		goto aq
	}
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b2)
	d = 101
	goto a
ar:
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+144))
	*(*int32)(unsafe.Add(a, uint32(B)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(B)+128))
	aT = ca - 1
	*(*int32)(unsafe.Add(a, uint32(B)+128)) = aT
	aV = aT
	C = K
	Z = B
	goto aw
as:
	m.StepsLeft = b - 1
	Fn2304(m, j)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = j
		q = K
		r = L
		s = i
		t = 3
		goto b
	}
	goto at
au:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	aU = ce
	goto av
ax:
	aW = base.B2i32(C&65535 == 0)
	if C&65535 == 0 {
		aL = aW
		aM = C
		aN = Z
		goto ao
	}
	aX = aW
	goto ay
an:
	ch = aa - 1
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(ch)
	N = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	ci = base.B2i32(a1 == N)
	if a1 == N {
		d = N
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	if a2 != 0 {
		d = N
		goto a
	}
	cj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(cj)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a3 = ck & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(a3)
	ar = a3
	as = a2
	R = ci
	goto k
Q:
	cm = *(*int32)(unsafe.Add(a, uint32(D)+64))
	a4 = cm + ab<<1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = 8
	a6 = cn << (uint(a5) % 32)
	co = *(*int32)(unsafe.Add(a, uint32(D)+56))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(D)+26)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(co+cp&(a6|cq))))
	a8 = 16711935
	a9 = base.I32_rotr(a7&a8, a5)
	O = a9 | base.I32_rotr(a7, int32(24))&a8
	ad = a9
	ae = a6
	goto R
S:
	m.StepsLeft = b - 1
	cs = Fn2796(m, c, O)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		p = O
		q = ad
		r = ac
		s = ae
		t = 4
		goto b
	}
	P = cs
	goto T
U:
	ba = cu
	goto V
X:
	E = *(*int32)(unsafe.Add(a, uint32(c)+116))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if cw != 0 {
		ah = E
		goto ab
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)+56))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	af = *(*int32)(unsafe.Add(a, uint32(cx+cy)+8))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(E)+24)))
	*(*uint16)(unsafe.Add(a, uint32(c)+70)) = uint16(cz)
	bd = 16711935
	Q = base.I32_rotr(af, int32(24))&bd | base.I32_rotr(af&bd, int32(8))
	ag = af
	goto Y
Z:
	m.StepsLeft = b - 1
	cB = Fn2796(m, c, Q)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		p = Q
		q = ag
		r = ac
		s = ae
		t = 5
		goto b
	}
	F = cB
	goto aa
ac:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+24)))
	cH = cG - 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cH)
	be = 0
	goto ad
ae:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
}
func Fn2809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bd, be, bf, bg, bh, t, bi, bj, bk, bl, bm, bn, bo, D, ak int32
	var z, au, av, al, am, bp, bq, br, bs, bt, bu, bv, h, bw, bx, aw int32
	var by, ax, bz, an, c, N, bA, O, bB, ay, bC, bD, P, bE, az, bF int32
	var bG, aA, aB, ao, aC, e, aD, bH, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var ap, d, E, Q, bI, aM, aq, bJ, aN, bK, R, S, bL, aO, bM, bN int32
	var aP, ar, bO, aQ, T, i, bP, U, V, bQ, bR, bS, F, bT, as, aR int32
	var aS, aT, bU, bV, aU, bW, bX, W, G, X, bY, bZ, b0, g, b1, b2 int32
	var A, Y, b3, b4, f, b5, b6, j, b7, b8, H, k, b9, aV, ca, aW int32
	var aX, aY, aZ, a0, u, a1, v, cb, cc, cd, Z, ce, aa, I, cf, cg int32
	var ch, at, ab, ci, cj, ck, a2, B, a3, cl, w, cm, cn, a4, a5, J int32
	var a6, co, ac, ad, cp, cq, cr, ae, af, ag, ah, cs, ct, cu, a7, ai int32
	var x, aj, cv, cw, a8, cx, a9, K, cy, l, n, o, p, q, r, s int32
	var cz, cA, cB, cC, cD, cE, y, cF, cG, cH int32
	var ba, cI, cJ, bb, cK, L, cL, bc, cM int64
	C = 0
	bd = m.G1
	if bd == 2 {
		goto e
	}
	D = l0
	ak = l1
	z = l2
	au = C
	av = C
	al = C
	am = C
f:
	bp = m.G1
	if bp == 2 {
		goto g
	}
	h = C
h:
	bw = m.G1
	if bw == 0 {
		goto i
	}
	an = ak
	c = au
	N = av
j:
	bA = m.G1
	if bA == 0 {
		goto k
	}
	O = an
l:
	bB = m.G1
	ay = 0
	if base.B2i32(bB == ay)|base.B2i32(h == ay) != 0 {
		goto m
	}
n:
	bD = m.G1
	if bD == 0 {
		K = O
		goto b
	}
	P = O
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	ao = D
	aC = z
	e = N
	aD = am
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	aI = ao
	aJ = P
	aK = aC
s:
	aL = aI
	ap = aJ
	d = aK
	E = al
	Q = aD
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto u
	}
	aq = aL
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	R = aq
	S = ap
x:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	bN = m.G1
	if bN == 0 {
		K = S
		goto b
	}
	aP = R
	ar = S
A:
	bO = m.G1
	if bO == 0 {
		goto B
	}
	T = aP
	i = Q
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
	U = T
	V = ar
E:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	F = V
G:
	bT = m.G1
	if bT == 0 {
		goto H
	}
	aR = U
I:
	aS = aR
	aT = F
J:
	bU = m.G1
	if bU == 0 {
		goto K
	}
	W = aS
	G = aT
	X = E
L:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 3) != 0 {
		goto M
	}
	g = W
N:
	b1 = m.G1
	if b1 == 0 {
		goto O
	}
	aY = g
	aZ = G
	a0 = X
P:
	u = aY
	a1 = aZ
	v = a0
Q:
	cb = m.G1
	if cb == 0 {
		goto R
	}
	Z = a1
S:
	ce = m.G1
	if ce == 0 {
		goto T
	}
	aa = Z
	I = d
U:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
W:
	ch = m.G1
	if ch == 0 {
		B = aa
		a3 = I
		goto X
	}
	at = aa
	ab = I
Y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	a2 = at
aa:
	B = a2
	a3 = ab
X:
	cl = m.G1
	if cl == 0 {
		goto ab
	}
	ac = u
	ad = a3
ac:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 6) != 0 {
		goto ad
	}
ae:
	cr = m.G1
	if cr == 0 {
		ai = ac
		x = B
		aj = v
		goto c
	}
	ae = ac
	af = B
	ag = ad
	ah = v
d:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
	a7 = af
ag:
	ai = ae
	x = a7
	aj = ah
c:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
ai:
	a8 = x
aj:
	cx = m.G1
	if cx != 0 {
		goto ak
	}
	a9 = 0
al:
	K = a9
b:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D = bi
	ak = bo
	z = bj
	au = bk
	av = bl
	al = bm
	am = bn
	goto f
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = s
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = r
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 28
	m.StepsLeft = b
	return 0
g:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	h = bv
	goto h
i:
	bx = m.G0
	aw = bx + -64
	m.G0 = aw
	by = int32(*(*uint16)(unsafe.Add(a, uint32(z)+18)))
	ax = by + ak
	bz = *(*int32)(unsafe.Add(a, uint32(D)+60))
	an = ax
	c = aw
	N = base.B2i32(uint32(ax) <= uint32(bz))
	goto j
k:
	if N != 0 {
		P = an
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 81171
	*(*int32)(unsafe.Add(a, uint32(c))) = 25227828
	O = 11
	goto l
m:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		l = D
		n = O
		o = z
		p = N
		q = al
		r = am
		s = 0
		goto a
	}
	goto n
p:
	az = *(*int32)(unsafe.Add(a, uint32(D)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(az)+40))
	ba = base.I64_extend_i32_u(bF - 4)
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	cI = base.I64_div_u_s(ba+base.I64_extend_i32_u(bG-aA)-1, ba)
	aB = base.I32_wrap_i64(cI)
	ao = base.B2i32(aB == 0)
	aC = aA
	e = az
	aD = aB
	goto q
r:
	if ao != 0 {
		a8 = P
		goto aj
	}
	aE = *(*int32)(unsafe.Add(a, uint32(P-4)))
	aF = 16711935
	aG = base.I32_rotr(aE&aF, int32(8))
	aH = base.I32_rotr(aE, int32(24)) & aF
	aI = aG
	aJ = aH
	aK = aG | aH
	goto s
u:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aM
	aq = base.B2i32(uint32(d) < 2)
	goto v
w:
	if aq == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 81186
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25227828
	R = c + 16
	S = 11
	goto x
an:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bK = base.B2i32(uint32(d) <= uint32(aN))
	if uint32(d) <= uint32(aN) {
		aP = bK
		ar = ap
		goto A
	}
	goto ao
y:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, R)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bM = m.G1
	if bM == aO {
		l = R
		n = S
		o = d
		p = e
		q = E
		r = Q
		s = aO
		goto a
	}
	goto z
B:
	aQ = Q - 1
	T = base.B2i32(aQ == 0)
	i = aQ
	goto C
D:
	if T != 0 {
		aS = T
		aT = ar
		goto J
	}
	U = c + 56
	V = c + 60
	goto E
F:
	m.StepsLeft = b - 1
	bR = Fn2690(m, e, d, U, V)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		l = U
		n = V
		o = d
		p = e
		q = E
		r = i
		s = 2
		goto a
	}
	F = bR
	goto G
H:
	if F != 0 {
		K = F
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if as != 0 {
		u = as
		a1 = F
		v = E
		goto Q
	}
	aR = as
	goto I
K:
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(aU)+228))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+52))
	W = bX
	G = aU
	X = bV
	goto L
M:
	m.StepsLeft = b - 1
	bZ = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, d, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		l = W
		n = G
		o = d
		p = e
		q = X
		r = i
		s = 3
		goto a
	}
	g = bZ
	goto N
O:
	b2 = base.B2i32(g == 0)
	if g == 0 {
		ae = g
		af = G
		ag = d
		ah = b2
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(G)+228))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b3 != 0 {
		goto ap
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = b4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 48
	b6 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b5
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7 == 0 {
		f = j
		goto aq
	}
	cL = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cL + bc
	cM = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cM + bc
	b8 = base.B2i32(j == 0)
	if j == 0 {
		ae = b8
		af = j
		ag = d
		ah = A
		goto d
	}
	H = j
ar:
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = base.B2i32(b9 == d)
	if aV == 0 {
		goto as
	}
	aX = H
at:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	aY = k
	aZ = aX
	a0 = aV
	goto P
ap:
	cJ = *(*int64)(unsafe.Add(a, uint32(A)+16))
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cJ + bb
	cK = *(*int64)(unsafe.Add(a, uint32(Y)+32))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = cK + bb
	H = Y
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = e
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	aW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = aW
	aX = aW
	goto at
R:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+32))
	Z = base.B2i32(cd == 1)
	goto S
T:
	if Z != 0 {
		at = Z
		ab = d
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 81206
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25227828
	aa = 11
	I = c + 32
	goto U
V:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, I)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		l = u
		n = aa
		o = I
		p = e
		q = v
		r = i
		s = 4
		goto a
	}
	goto W
Z:
	m.StepsLeft = b - 1
	cj = Fn2817(m, e, u, ab)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		l = u
		n = at
		o = ab
		p = e
		q = v
		r = i
		s = 5
		goto a
	}
	a2 = cj
	goto aa
ab:
	w = *(*int32)(unsafe.Add(a, uint32(u)+72))
	cm = base.B2i32(w == 0)
	if w == 0 {
		ai = cm
		x = B
		aj = v
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+28)))
	a4 = 0
	a5 = base.B2i32(cn&32 == a4)
	if a5 != a4 {
		ac = a5
		ad = w
		goto ac
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+144))
	*(*int32)(unsafe.Add(a, uint32(J)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = a6
	co = *(*int32)(unsafe.Add(a, uint32(J)+128))
	*(*int32)(unsafe.Add(a, uint32(J)+128)) = co - 1
	ai = J
	x = B
	aj = a6
	goto c
ad:
	m.StepsLeft = b - 1
	Fn2304(m, ad)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = ac
		n = B
		o = ad
		p = e
		q = v
		r = i
		s = 6
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	ct = Fn2817(m, e, 0, ag)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		l = ae
		n = af
		o = ag
		p = e
		q = ah
		r = i
		s = 7
		goto a
	}
	a7 = ct
	goto ag
ah:
	if x != 0 {
		K = x
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if i != 0 {
		aL = ai
		ap = x
		d = cw
		E = aj
		Q = i
		goto t
	}
	goto ai
ak:
	a9 = a8
	goto al
am:
	m.G0 = c - -64
	m.StepsLeft = b
	return K
}
func Fn3032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cc, cd, ce, cf, cg, i, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, g, f, R, w, a8, a9, ba, aE, aF, ad, bb, ae, ct int32
	var cu, cv, cw, cx, cy, cz, h, cA, cB, aG, bc, bd, cC, be, af, aH int32
	var bf, bg, bh, cD, aI, bi, bj, bk, bl, bm, cE, cF, ag, c, ah, ai int32
	var aj, S, e, cG, bn, bo, cH, cI, d, cJ, ak, cK, bp, aJ, aK, bq int32
	var br, bs, cL, bt, bu, bv, bw, aL, T, K, G, L, H, cM, cN, U int32
	var cO, bx, cP, cQ, cR, cS, al, cT, cU, am, cV, cW, cX, an, cY, by int32
	var bz, aM, aN, aO, aP, aQ, aR, cZ, c0, c1, x, y, V, A, ao, C int32
	var c2, c3, c4, ap, c5, c6, c7, aS, c8, c9, bA, da, W, I, D, db int32
	var dc, dd, N, de, aq, df, dg, dh, di, dj, X, dk, dl, dm, dn, do int32
	var B, Y, bB, aT, ar, dp, dq, dr, ds, dt, du, dv, aU, dw, dx, as int32
	var dy, bC, dz, bD, bE, aV, dA, bF, dB, dC, bG, E, dD, aW, dE, dF int32
	var aX, bH, bI, bJ, dG, bK, bL, aY, at, bM, dH, dI, dJ, bN, dK, au int32
	var av, bO, bP, dL, dM, bQ, dN, bR, dO, aZ, dP, dQ, Z, bS, bT, bU int32
	var bV, bW, bX, dR, dS, dT, dU, dV, dW, aa, dX, dY, dZ, d0, d1, d2 int32
	var aw, d3, d4, d5, bY, a0, a1, a2, d6, d7, d8, ab, d9, ea, eb, ec int32
	var ed, O, ee, ef, eg, eh, ei, ej, F, J, ax, bZ, b0, b1, ek, el int32
	var em, en, eo, ep, eq, ay, er, az, es, et, eu, ev, b2, ew, ac, aA int32
	var aB, b3, ex, b4, ey, b5, b6, ez, eA, a3, eB, aC, eC, b7, eD, P int32
	var b8, b9, eE, eF, aD, eG, ca, eH, eI, eJ, a4, eK, cb, eL, a5, a6 int32
	var a7, eM, eN, eO, eP, eQ, eR, Q, eS, eT, eU, eV, eW, j, k, l int32
	var n, o, p, q, r, s, t, u, eX, eY, eZ, e0, e1, e2, v, e3 int32
	var e4, e5 int32
	var e6 int64
	z = 0
	cc = m.G1
	if cc == 2 {
		goto g
	}
	g = l0
	f = l1
	R = l2
	w = l3
	a8 = z
	a9 = z
	ba = z
	aE = z
	aF = z
	ad = z
	bb = z
	ae = z
h:
	ct = m.G1
	if ct == 2 {
		goto i
	}
	h = z
j:
	cA = m.G1
	if cA == 0 {
		goto k
	}
	ag = a8
	c = a9
	ah = ba
	ai = aE
	aj = aF
	S = ad
	e = bb
l:
	cG = m.G1
	bn = 0
	if base.B2i32(cG == bn)|base.B2i32(h == bn) != 0 {
		goto m
	}
	d = ah
n:
	cJ = m.G1
	if cJ != 0 {
		goto o
	}
	ak = base.B2i32(d == 0)
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	T = ak
	K = ai
	G = aj
	L = S
	H = ae
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	U = R
t:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	cS = m.G1
	if cS == 0 {
		goto b
	}
	al = U
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	am = T
A:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
	an = K
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	bz = an
E:
	aM = al
	aN = am
	aO = bz
	aP = G
	aQ = L
	aR = H
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	c1 = m.G1
	if c1 == 0 {
		goto b
	}
	x = aM
	y = aN
	V = aO
	A = aP
	ao = aQ
	C = aR
I:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 5) != 0 {
		goto J
	}
K:
	c4 = m.G1
	if c4 != 0 {
		goto L
	}
	ap = c + 76
M:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 6) != 0 {
		goto N
	}
	aS = ap
O:
	c8 = m.G1
	if c8 == 0 {
		goto P
	}
	W = aS
	I = w
	D = ao
Q:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 7) != 0 {
		goto R
	}
	N = V
S:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 8) != 0 {
		goto T
	}
U:
	d1 = m.G1
	if d1 == 0 {
		goto V
	}
	aw = W
W:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 9) != 0 {
		goto X
	}
Y:
	d5 = m.G1
	if d5 == 0 {
		goto Z
	}
	a1 = aw
	a2 = e
aa:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(h == 10) != 0 {
		goto ab
	}
ac:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 11) != 0 {
		goto ad
	}
b:
	eW = m.G1
	if eW == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
g:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 48
	cg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	co = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = ch
	f = cs
	R = ci
	w = cj
	a8 = ck
	a9 = cl
	ba = cm
	aE = cn
	aF = co
	ad = cp
	bb = cq
	ae = cr
	goto h
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = u
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = t
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 48
	m.StepsLeft = b
	return
i:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	h = cz
	goto j
k:
	cB = m.G0
	aG = cB - 80
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = 0
	bc = f + 52
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	if cC&1 != 0 {
		goto ag
	}
	bj = aE
	bk = aF
	bl = ad
	bm = bc
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(bm)))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = cE
	c = aG
	ah = cF
	ai = bj
	aj = bk
	S = bl
	e = bd
	goto l
ag:
	be = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	af = *(*int32)(unsafe.Add(a, uint32(bc)))
	if af == 0 {
		goto ai
	}
	aH = be + 12
	bf = -1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = bf + 1
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	cD = base.B2i32(af != bh)
	if af != bh {
		aH = aH + 16
		bf = bg
		goto aj
	}
	aI = bg
	bi = cD
ak:
	bj = af
	bk = aI
	bl = bi
	bm = be + aI<<4
	goto ah
ai:
	aI = -32768
	bi = ad
	goto ak
m:
	bo = 0
	m.StepsLeft = b - 1
	cH = Fn2462(m, g, bo, ah, ag)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		j = f
		k = R
		l = w
		n = ag
		o = ah
		p = ai
		q = aj
		r = S
		s = e
		t = ae
		u = bo
		goto a
	}
	d = cH
	goto n
o:
	ak = ag
	goto p
q:
	if ak != 0 {
		aM = R
		aN = ak
		aO = ai
		aP = aj
		aQ = S
		aR = ae
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if aJ == 0 {
		goto al
	}
	aK = bp + 12
	bq = -1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = bq + 1
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	cL = base.B2i32(aJ != bs)
	if aJ != bs {
		aK = aK + 16
		bq = br
		goto am
	}
	bt = br
	bu = cL
an:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if bv == 2 {
		goto ao
	}
	bw = 0
ap:
	if bv == 1 {
		goto aq
	}
	aL = bw
ar:
	T = aL
	K = base.B2i32(aL == 0)
	G = bt
	L = bu
	H = bp
	goto r
al:
	bt = -32768
	bu = S
	goto an
ao:
	bw = 25172589
	goto ap
aq:
	aL = 25270635
	goto ar
s:
	if K != 0 {
		al = R
		goto y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25252987
	U = c - -64
	goto t
u:
	m.StepsLeft = b - 1
	Fn2311(m, g, 25371777, U)
	a = m.M
	b = m.StepsLeft
	bx = 1
	cP = m.G1
	if cP == bx {
		j = f
		k = U
		l = w
		n = T
		o = d
		p = K
		q = G
		r = L
		s = e
		t = H
		u = bx
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn2831(m, e, f)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		j = f
		k = U
		l = w
		n = T
		o = d
		p = K
		q = G
		r = L
		s = e
		t = H
		u = 2
		goto a
	}
	goto x
z:
	cU = *(*int32)(unsafe.Add(a, uint32(H+G<<4)))
	am = cU
	goto A
B:
	m.StepsLeft = b - 1
	cW = Fn3249(m, g, d)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = f
		k = al
		l = w
		n = am
		o = d
		p = K
		q = G
		r = L
		s = e
		t = H
		u = 3
		goto a
	}
	an = cW
	goto C
D:
	by = base.B2i32(an == 0)
	if an == 0 {
		x = al
		y = am
		V = by
		A = G
		ao = L
		C = H
		goto I
	}
	bz = by
	goto E
G:
	m.StepsLeft = b - 1
	Fn2831(m, e, f)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		j = f
		k = aM
		l = w
		n = aN
		o = d
		p = aO
		q = aP
		r = aQ
		s = e
		t = aR
		u = 4
		goto a
	}
	goto H
J:
	m.StepsLeft = b - 1
	Fn2831(m, e, f)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		j = f
		k = x
		l = w
		n = y
		o = d
		p = V
		q = A
		r = ao
		s = e
		t = C
		u = 5
		goto a
	}
	goto K
L:
	ap = f
	goto M
N:
	m.StepsLeft = b - 1
	c6 = Fn3257(m, g, d, x, ap)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		j = ap
		k = x
		l = w
		n = y
		o = d
		p = V
		q = A
		r = ao
		s = e
		t = C
		u = 6
		goto a
	}
	aS = c6
	goto O
P:
	if aS != 0 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+204))
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	W = da
	I = c9 - bA
	D = bA
	goto Q
R:
	m.StepsLeft = b - 1
	dc = Fn3252(m, W, D, I)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		j = W
		k = x
		l = I
		n = y
		o = d
		p = V
		q = A
		r = D
		s = e
		t = C
		u = 7
		goto a
	}
	N = dc
	goto S
T:
	aq = 0
	df = m.G1
	if df == 2 {
		goto as
	}
	B = g
	Y = d
	bB = aq
	aT = aq
	ar = aq
at:
	dp = m.G1
	if dp == 2 {
		goto au
	}
	aU = aq
av:
	dw = m.G1
	if dw == 0 {
		goto aw
	}
	as = bB
ax:
	dy = m.G1
	if dy == 0 {
		goto ay
	}
	aV = as
az:
	dA = m.G1
	bF = 0
	if base.B2i32(dA == bF)|base.B2i32(aU == bF) != 0 {
		goto aA
	}
	bG = aV
aB:
	E = bG
aC:
	dD = m.G1
	if dD == 0 {
		goto aD
	}
	aY = B
	at = aT
	bM = ar
aE:
	dH = m.G1
	dI = m.G1
	if dI != 0 {
		goto aF
	}
	if aY != 0 {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(E)+108))
	dK = *(*int32)(unsafe.Add(a, uint32(E)+112))
	au = bN
	av = dJ
	bO = base.B2i32(bN < dK)
aG:
	if bO != 0 {
		goto aH
	}
	bP = 1
aI:
	if bP != 0 {
		goto aJ
	}
	aZ = au
aK:
	dP = m.G1
	if dP == 0 {
		goto aL
	}
c:
	d0 = m.G1
	if d0 == 1 {
		j = W
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = e
		t = C
		u = 8
		goto a
	}
	goto U
as:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(X)))
	dl = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(X)+16))
	do = *(*int32)(unsafe.Add(a, uint32(X)+4))
	B = dk
	Y = do
	bB = dl
	aT = dm
	ar = dn
	goto at
f:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bX
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bT
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bW
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	goto c
au:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	aU = dv
	goto av
aw:
	dx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	as = dx
	goto ax
ay:
	if as != 0 {
		E = as
		goto aC
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)+112))
	if bC == 0 {
		goto aM
	}
	bE = bC
aN:
	aV = bE
	goto az
aM:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(B)+27)))
	bD = dz | 128
	*(*uint16)(unsafe.Add(a, uint32(B)+27)) = uint16(bD)
	bE = bD
	goto aN
aA:
	m.StepsLeft = b - 1
	dB = Fn2467(m, B)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bT = B
		bU = aV
		bV = aT
		bW = ar
		bX = 0
		goto f
	}
	bG = dB
	goto aB
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	if aW == 0 {
		goto aO
	}
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	aX = dF + 12
	bH = -1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = bH + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	dG = base.B2i32(aW != bJ)
	if aW != bJ {
		aX = aX + 16
		bH = bI
		goto aP
	}
	bK = bI
	bL = dG
aQ:
	aY = base.B2i32(E == 0)
	at = bK
	bM = bL
	goto aE
aO:
	bK = -32768
	bL = ar
	goto aQ
aF:
	au = aY
	av = bM
	bO = Y
	goto aG
aH:
	bP = dH
	goto aI
aJ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aU == 1) != 0 {
		goto aR
	}
	bR = au
aS:
	dO = m.G1
	if dO == 0 {
		goto c
	}
	aZ = bR
	goto aK
aR:
	m.StepsLeft = b - 1
	dM = Fn2482(m, E, 148, av, at, 0)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	dN = m.G1
	if dN == bQ {
		bT = au
		bU = E
		bV = at
		bW = av
		bX = bQ
		goto f
	}
	bR = dM
	goto aS
aL:
	*(*int32)(unsafe.Add(a, uint32(E)+108)) = aZ + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+104))
	Z = dQ + aZ*20
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(Z))) = 148
	goto c
V:
	e6 = *(*int64)(unsafe.Add(a, uint32(x)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = base.I64_rotl(e6, int64(32))
	aw = c + 32
	goto W
X:
	m.StepsLeft = b - 1
	Fn3067(m, g, 25315769, aw)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = aw
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = e
		t = C
		u = 9
		goto a
	}
	goto Y
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = a0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bY
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	a1 = bY
	a2 = a0
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3067(m, g, 25262919, c)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		j = a1
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = a2
		t = C
		u = 10
		goto a
	}
	goto ac
ad:
	ab = 0
	d9 = m.G1
	if d9 == 2 {
		goto aT
	}
	F = g
	J = A
	ax = 4
	bZ = ab
	b0 = ab
	b1 = ab
aU:
	ek = m.G1
	if ek == 2 {
		goto aV
	}
	ay = ab
aW:
	er = m.G1
	if er != 0 {
		goto aX
	}
	az = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if az == 0 {
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(F)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(et+J<<4)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	b2 = *(*int32)(unsafe.Add(a, uint32(az)+108))
	ew = *(*int32)(unsafe.Add(a, uint32(az)+112))
	ac = az
	aA = b2
	aB = ev + 1
	b3 = base.B2i32(b2 < ew)
aY:
	ex = m.G1
	b4 = 0
	if b3&base.B2i32(ex == b4) == b4 {
		goto aZ
	}
	aC = ac
a0:
	eC = m.G1
	if eC == 0 {
		goto a1
	}
	b8 = aC
a2:
	b9 = b8
a3:
	eE = m.G1
	if eE == 0 {
		goto a4
	}
	aD = b9
a5:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ay == 1) != 0 {
		goto a6
	}
a7:
	eI = m.G1
	if eI == 0 {
		goto a8
	}
	a4 = F
a9:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ay == 2) != 0 {
		goto ba
	}
d:
	eV = m.G1
	if eV == 1 {
		j = a1
		k = x
		l = I
		n = y
		o = d
		p = N
		q = A
		r = D
		s = a2
		t = C
		u = 11
		goto a
	}
	goto b
aT:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 24
	ed = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(O)))
	ef = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(O)+20))
	F = ee
	J = ef
	ax = eg
	bZ = eh
	b0 = ej
	b1 = ei
	goto aU
e:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = a7
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aA
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 24
	goto d
aV:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	ay = eq
	goto aW
aX:
	ac = bZ
	aA = b0
	aB = b1
	b3 = ab
	goto aY
aZ:
	ey = m.G1
	b5 = 0
	if base.B2i32(ey == b5)|base.B2i32(ay == b5) != 0 {
		goto bb
	}
	a3 = ac
bc:
	eB = m.G1
	if eB == 0 {
		b9 = a3
		goto a3
	}
	aC = a3
	goto a0
bb:
	b6 = 1
	m.StepsLeft = b - 1
	ez = Fn2482(m, ac, 101, J, b6, aB)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b6 {
		a5 = F
		a6 = ac
		a7 = 0
		goto e
	}
	a3 = ez
	goto bc
a1:
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(aC)+108)) = aA + b7
	eD = *(*int32)(unsafe.Add(a, uint32(aC)+104))
	P = eD + aA*20
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(P))) = 101
	b8 = P
	goto a2
a4:
	eF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aD = eF
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3069(m, aD, J, 0, ax)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eH = m.G1
	if eH == ca {
		a5 = F
		a6 = aD
		a7 = ca
		goto e
	}
	goto a7
a8:
	if J == 1 {
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a4 = eJ
	goto a9
ba:
	cb = 1
	m.StepsLeft = b - 1
	Fn3069(m, a4, cb, 0, ax)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == cb {
		a5 = a4
		a6 = aD
		a7 = 2
		goto e
	}
	goto d
ae:
	m.G0 = c + 80
	goto af
}
func Fn3111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bV, bW, bX, bY, bZ, g, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var y, c, aW, aX, aY, aZ, a0, S, ap, b9, ca, cb, cc, cd, ce, cf int32
	var p, cg, ch, ci, a1, cj, aq, q, e, l, ck, z, T, a2, U, cl int32
	var a3, ar, as, cm, a4, a5, a6, V, at, cn, a7, co, au, a8, cp, cq int32
	var W, a9, ba, cr, bb, X, Y, A, r, Z, cs, bc, ct, bd, be, s int32
	var B, av, aa, cu, cv, ab, cw, bf, bg, cx, cy, ac, cz, cA, bh, ad int32
	var aw, bi, bj, bk, bl, bm, bn, cB, cC, bo, C, ae, t, u, cD, bp int32
	var cE, bq, cF, f, cG, cH, cI, cJ, af, cK, cL, ag, cM, br, cN, cO int32
	var cP, cQ, cR, ax, cS, cT, cU, ah, D, ay, cV, cW, cX, cY, cZ, c0 int32
	var c1, az, c2, bs, c3, c4, h, c5, c6, bt, c7, c8, c9, da, bu, bv int32
	var db, dc, dd, de, df, dg, aA, dh, di, dj, aB, dk, aC, dl, o, dm int32
	var bw, dn, aD, E, do, dp, F, dq, aE, dr, ds, dt, du, dv, G, dw int32
	var dx, dy, dz, i, d, H, bx, dA, dB, dC, dD, dE, dF, dG, ai, dH int32
	var by, dI, n, bz, dJ, dK, dL, dM, dN, bA, dO, dP, v, dQ, bB, dR int32
	var bC, dS, dT, dU, aj, bD, dV, dW, dX, aF, aG, dY, bE, I, dZ, bF int32
	var aH, aI, aJ, aK, d0, d1, d2, d3, d4, d5, J, d6, d7, d8, aL, d9 int32
	var aM, ea, ak, al, eb, aN, bG, bH, bI, bJ, K, aO, am, ec, bK, bL int32
	var bM, bN, ed, ee, bO, bP, aP, aQ, aR, bQ, ef, aS, eg, bR, eh, ei int32
	var an, aT, aU, ej, ek, el, em, en, eo, bS, ep, eq, er, es, et, eu int32
	var ao, ev, bT, w, ew, L, N, O, P, Q, R, ex, ey, ez, eA, eB int32
	var eC, j, eD, eE, eF int32
	var eG, bU, aV, x int64
	k = 0
	bV = m.G1
	if bV == 2 {
		goto q
	}
	y = l0
	c = l1
	aW = k
	aX = k
	aY = k
	aZ = k
	a0 = k
	S = k
	ap = k
r:
	b9 = m.G1
	if b9 == 2 {
		goto s
	}
	p = k
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	aq = aW
	q = aY
	e = aZ
	l = a0
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	X = y
	Y = aq
	A = aX
	r = S
	Z = ap
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	bd = X
	be = Y
z:
	s = bd
	B = be
	av = A
	aa = q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = m.G1
	if cu == 0 {
		goto B
	}
	ab = av
C:
	cw = m.G1
	bf = 0
	if base.B2i32(cw == bf)|base.B2i32(p == bf) != 0 {
		goto D
	}
	ac = ab
E:
	cz = m.G1
	if cz == 0 {
		goto F
	}
	bk = s
	bl = B
	bm = ac
	bn = aa
G:
	cB = m.G1
	if cB == 0 {
		goto H
	}
	bo = bk
I:
	C = bo
	ae = bl
	t = bm
	u = bn
j:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(p == 1) != 0 {
		goto J
	}
	f = ae
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	af = C
M:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	ag = af
O:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
	aC = ag
Q:
	dl = m.G1
	if dl == 0 {
		K = aC
		aO = t
		am = u
		goto k
	}
	o = aC
R:
	dm = m.G1
	if dm == 0 {
		goto S
	}
	aD = t
	E = u
T:
	do = m.G1
	if do == 0 {
		goto U
	}
	F = aD
V:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(p == 3) != 0 {
		goto W
	}
	aM = o
X:
	ea = m.G1
	if ea == 0 {
		K = aM
		aO = F
		am = E
		goto k
	}
	ak = aM
	al = F
Y:
	eb = m.G1
	if eb == 0 {
		goto Z
	}
	bI = al
	bJ = E
aa:
	K = ak
	aO = bI
	am = bJ
k:
	ec = m.G1
	if ec == 0 {
		goto ab
	}
	bK = K
	bL = f
	bM = aO
	bN = am
ac:
	ed = m.G1
	if ed == 0 {
		goto ad
	}
	bO = bK
	bP = bM
ae:
	aP = bO
	aQ = bL
	aR = bP
	bQ = bN
af:
	ef = m.G1
	if ef != 0 {
		goto ag
	}
	aS = base.B2i32(aP == 0)
ah:
	eg = m.G1
	if eg == 0 {
		goto ai
	}
	an = aS
	aT = bQ
	aU = r
aj:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(p == 4) != 0 {
		goto ak
	}
al:
	el = m.G1
	if el == 0 {
		goto am
	}
c:
	es = m.G1
	if es == 0 {
		goto an
	}
ao:
	ao = Z
d:
	ev = m.G1
	if ev != 0 {
		goto ap
	}
	bT = 0
aq:
	w = bT
a:
	ew = m.G1
	if ew == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 36
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = b0
	c = b8
	aW = b1
	aX = b2
	aY = b3
	aZ = b4
	a0 = b5
	S = b6
	ap = b7
	goto r
b:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = R
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Z
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 36
	m.StepsLeft = b
	return 0
s:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	p = cf
	goto t
u:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	aq = base.B2i32(cj == 0)
	q = ch
	e = a1
	l = ci
	goto v
w:
	if aq == 0 {
		goto as
	}
	V = S
	at = ap
at:
	switch q - 168 {
	case 0, 1, 11:
		W = V
	default:
		ao = at
		goto d
	case 4:
		goto au
	}
e:
	a9 = 2
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+83)))
	if cr != 0 {
		w = a9
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = ba
	Y = base.B2i32(bb == 0)
	A = bb
	r = W
	Z = a9
	goto x
av:
	cp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cp != cq {
		w = z
		goto a
	}
	W = S
	goto e
as:
	z = 0
	switch q - 168 {
	case 0:
	case 1:
		goto av
	default:
		w = z
		goto a
	}
	T = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	cl = base.B2i32(U <= T)
	if U <= T {
		a5 = T
		a6 = cl
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = a2 + 24
	as = T
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cm == a3 {
		a5 = as
		a6 = a3
		goto l
	}
	a4 = as + 1
	if U != a4 {
		ar = ar + 48
		as = a4
		goto aw
	}
	ao = z
	goto d
l:
	if a5 == U {
		w = z
		goto a
	}
	V = a6
	at = z
	goto at
au:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if cn&1 == 0 {
		ao = at
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7 == 0 {
		W = V
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+44))
	au = a7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == co {
		m.StepsLeft = b
		return 1
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(au)+36))
	if a8 != 0 {
		au = a8
		goto ax
	}
	W = V
	goto e
y:
	if Y != 0 {
		C = X
		ae = Y
		t = A
		u = q
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	ct = base.B2i32(bc <= 0)
	if bc <= 0 {
		C = X
		ae = ct
		t = A
		u = q
		goto j
	}
	bd = 8
	be = 0
	goto z
B:
	cv = *(*int32)(unsafe.Add(a, uint32(s+av)))
	ab = cv
	goto C
D:
	bg = 0
	m.StepsLeft = b - 1
	cx = Fn3283(m, bg, ab, c, -1)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		L = s
		N = B
		O = ab
		P = aa
		Q = r
		R = bg
		goto b
	}
	ac = cx
	goto E
F:
	cA = base.B2i32(ac == 0)
	if ac == 0 {
		bK = s
		bL = B
		bM = cA
		bN = aa
		goto ac
	}
	bh = s + 16
	ad = B + 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	bj = base.B2i32(ad < bi)
	if ad < bi {
		s = bh
		B = ad
		av = aw
		aa = bj
		goto A
	}
	bk = bh
	bl = ad
	bm = aw
	bn = bj
	goto G
H:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = cC
	goto I
J:
	bp = 0
	m.StepsLeft = b - 1
	cE = Fn3070(m, C, c, bp, bp)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cF = m.G1
	if cF == bq {
		L = C
		N = ae
		O = t
		P = u
		Q = r
		R = bq
		goto b
	}
	f = cE
	goto K
L:
	if f == 0 {
		goto m
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cH != 169 {
		goto m
	}
	cI = 172
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cI)
m:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = cJ
	goto M
N:
	if af != 0 {
		o = af
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = cL
	goto O
P:
	br = 0
	cN = m.G1
	if cN == 2 {
		goto ay
	}
	ah = ag
	D = f
	ay = br
az:
	cV = m.G1
	if cV == 2 {
		goto aA
	}
	az = br
aB:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(az == bs) != 0 {
		goto aC
	}
	h = ay
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
aF:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(az == 1) != 0 {
		goto aG
	}
aH:
	c8 = m.G1
	if c8 == 0 {
		goto aI
	}
aJ:
	c9 = m.G1
	if c9 == 0 {
		goto aK
	}
n:
	da = m.G1
	if da == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dk = m.G1
	if dk == 1 {
		L = ag
		N = f
		O = t
		P = u
		Q = r
		R = 2
		goto b
	}
	aC = aB
	goto Q
ay:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ax)))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ah = cS
	D = cU
	ay = cT
	goto az
o:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bv
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ah
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bu
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	aB = 0
	goto f
aA:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	az = c1
	goto aB
aC:
	m.StepsLeft = b - 1
	c3 = Fn2267(m, ah, 72)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bu = ay
		bv = 0
		goto o
	}
	h = c3
	goto aD
aE:
	if h != 0 {
		goto aJ
	}
	if D == 0 {
		goto n
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2243(m, ah, D)
	a = m.M
	b = m.StepsLeft
	bt = 1
	c7 = m.G1
	if c7 == bt {
		bu = h
		bv = bt
		goto o
	}
	goto aH
aI:
	aB = h
	goto f
aK:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	goto n
aL:
	aB = h
	goto f
S:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = bw
	E = base.B2i32(bw < dn)
	goto T
U:
	if E != 0 {
		ak = o
		al = aD
		goto Y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	F = dp
	goto V
W:
	aE = 0
	dr = m.G1
	if dr == 2 {
		goto aM
	}
	i = F
	d = o
	H = f
	bx = aE
	bU = 0
aN:
	dA = m.G1
	if dA == 2 {
		goto aO
	}
	ai = aE
aP:
	dH = m.G1
	if dH == 0 {
		goto aQ
	}
	n = bx
	bz = aE
aR:
	dJ = m.G1
	if dJ == 0 {
		goto aS
	}
	aV = bU
aT:
	dN = m.G1
	bA = 0
	if base.B2i32(dN == bA)|base.B2i32(ai == bA) != 0 {
		goto aU
	}
	v = n
aV:
	dQ = m.G1
	if v != 0 {
		goto aW
	}
	bB = 1
aX:
	if bB == 0 {
		I = v
		goto aY
	}
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(ai == 1) != 0 {
		goto aZ
	}
a0:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto a1
	}
	aj = base.B2i32(H == 0)
a2:
	if aj != 0 {
		goto a3
	}
	bD = 1
a4:
	if bD != 0 {
		goto a5
	}
a6:
	dX = m.G1
	if dX == 0 {
		goto a7
	}
	aF = aj
	aG = v
p:
	dY = m.G1
	if dY != 0 {
		goto a8
	}
	bE = aF
a9:
	I = bE
aY:
	dZ = m.G1
	if dZ == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d9 = m.G1
	if d9 == 1 {
		L = o
		N = f
		O = F
		P = E
		Q = r
		R = 3
		goto b
	}
	aM = aL
	goto X
aM:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eG = *(*int64)(unsafe.Add(a, uint32(G)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = dw
	d = dz
	H = dx
	bx = dy
	bU = eG
	goto aN
h:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = aK
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = aV
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	aL = 0
	goto g
aO:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	ai = dG
	goto aP
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = by << 1
	dI = *(*int32)(unsafe.Add(a, uint32(i)+380))
	n = by<<5 | 8
	bz = base.B2i32(uint32(dI) <= uint32(d))
	goto aR
aS:
	if bz != 0 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)+372))
	if uint32(dK) <= uint32(d) {
		goto bb
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)+376))
	if uint32(d) < uint32(dL) {
		goto i
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+334)))
	if uint32(n) <= uint32(dM) {
		aF = d
		aG = n
		goto p
	}
i:
	aV = base.I64_extend_i32_u(n)
	goto aT
bb:
	if 129 <= uint32(n) {
		goto i
	}
	aF = d
	aG = n
	goto p
aU:
	m.StepsLeft = b - 1
	dO = Fn2268(m, i, d, aV)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		aI = d
		aJ = n
		aK = 0
		goto h
	}
	v = dO
	goto aV
aW:
	bB = dQ
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn2488(m, i, d)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dS = m.G1
	if dS == bC {
		aI = d
		aJ = v
		aK = bC
		goto h
	}
	goto a0
a1:
	aj = d
	goto a2
a3:
	bD = dT
	goto a4
a5:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(ai == 2) != 0 {
		goto bc
	}
bd:
	goto a6
bc:
	m.StepsLeft = b - 1
	Fn2243(m, i, H)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		aI = aj
		aJ = v
		aK = 2
		goto h
	}
	goto bd
a7:
	aL = 0
	goto g
a8:
	bE = aG
	goto a9
ba:
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bF + 1
	aH = I + bF<<4
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aH+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = H
	aL = I
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	aN = al<<4 + ak
	*(*int32)(unsafe.Add(a, uint32(aN+20))) = 0
	bG = aN + 12
	*(*int64)(unsafe.Add(a, uint32(bG))) = 0
	bH = aN + 8
	*(*int32)(unsafe.Add(a, uint32(bH))) = f
	bI = bH
	bJ = bG
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	aP = K
	aQ = -1
	aR = 1
	bQ = am
	goto af
ad:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = ee
	bP = 0
	goto ae
ag:
	aS = aP
	goto ah
ai:
	if aS != 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR | 134217728
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = bR
	aT = ei
	aU = eh
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2243(m, aU, c)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		L = an
		N = aQ
		O = aR
		P = aT
		Q = aU
		R = 4
		goto b
	}
	goto al
am:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	em = 168
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(em)
	if aR != 0 {
		goto be
	}
	bS = aQ
bf:
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an & 515
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+48))
	er = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = er
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eq
	if an&3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aT
	goto c
be:
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bS = eo - 1
	goto bf
an:
	et = *(*int32)(unsafe.Add(a, uint32(l)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et)+83)))
	if eu != 0 {
		w = Z
		goto a
	}
	goto ao
ap:
	bT = ao
	goto aq
ar:
	m.StepsLeft = b
	return w
}
func Fn3168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, aP, aQ, r, e int32
	var f, g, J, K, L, aR, aS, aT, aU, aV, aW, aX, y, aY, aZ, N int32
	var O, P, a0, Q, z, n, s, a1, u, a2, a3, R, a4, a5, a6, S int32
	var a7, o, A, a8, a9, ba, bb, bc, T, bd, v, be, bf, U, w, B int32
	var bg, i, l, bh, C, V, j, W, p, X, D, Y, b, Z, c, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, bi, at, au, E, av, aw, x, bj, ax, ay, az, bk, bl, bm int32
	var bn, bo, bp, k, bq, br, bs int32
	var aA, bt, bu, F, G, aB, aC, H, t, I, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, aD, aE int64
	q = 0
	aA = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	r = l0
	e = l1
	f = l2
	g = l3
	J = q
	K = q
	F = aA
	L = q
	G = aA
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	y = q
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	Q = q
	z = J
	n = K
	s = L
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	u = z
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
n:
	a3 = m.G1
	R = 0
	if base.B2i32(a3 == R)|base.B2i32(y == R) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
r:
	a6 = m.G1
	if a6 == 0 {
		goto s
	}
	o = r
	A = u
	t = F
	I = G
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
v:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(y == 1) != 0 {
		goto w
	}
	v = e
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	U = n
z:
	w = v
	B = U
c:
	bg = m.G1
	if bg == 0 {
		goto A
	}
B:
	i = w
	l = B
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
E:
	x = i
a:
	bj = m.G1
	if bj == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 44
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bt = *(*int64)(unsafe.Add(a, uint32(h)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bu = *(*int64)(unsafe.Add(a, uint32(h)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = aK
	e = aQ
	f = aL
	g = aM
	J = aN
	K = aO
	F = bt
	L = aP
	G = bu
	goto f
d:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = az
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = aE
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 44
	m.StepsLeft = d
	return 0
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	y = aX
	goto h
i:
	aZ = m.G0
	N = aZ - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = O + f
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = P
	z = base.B2i32(uint32(P) <= uint32(a0))
	n = O
	s = N
	goto j
k:
	if z != 0 {
		i = e
		l = n
		goto C
	}
	u = base.B2i32(Q < 200)
	goto l
m:
	if u != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 200
	goto n
o:
	m.StepsLeft = d - 1
	Fn2311(m, r, 25296312, s)
	a = m.M
	d = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		ax = r
		ay = u
		aD = F
		aE = G
		az = 0
		goto d
	}
	goto p
q:
	x = 0
	goto a
s:
	aB = base.I64_extend_i32_s(f) + base.I64_extend_i32_s(n)<<1
	aC = 200
	if aB < aC {
		goto G
	}
	H = aC
H:
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+380))
	o = S
	A = base.B2i32(uint32(a7) <= uint32(e))
	t = H*48 | 8
	I = H
	goto t
G:
	H = aB
	goto H
u:
	if A != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if uint32(a9) <= uint32(e) {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)+376))
	if uint32(e) < uint32(ba) {
		goto b
	}
	bv = int64(*(*uint16)(unsafe.Add(a, uint32(o)+334)))
	if uint64(t) <= uint64(bv) {
		w = e
		B = n
		goto c
	}
b:
	goto v
I:
	if 129 <= uint64(t) {
		goto b
	}
	w = e
	B = n
	goto c
w:
	m.StepsLeft = d - 1
	bc = Fn2268(m, o, e, t)
	a = m.M
	d = m.StepsLeft
	T = 1
	bd = m.G1
	if bd == T {
		ax = o
		ay = A
		aD = t
		aE = I
		az = T
		goto d
	}
	v = bc
	goto x
y:
	if v != 0 {
		bf = *(*int32)(unsafe.Add(a, uint32(v)))
		U = bf
		goto z
	}
	x = 0
	goto a
A:
	*(*uint32)(unsafe.Add(a, uint32(w)+4)) = uint32(I)
	goto B
D:
	if g < l {
		goto J
	}
	at = l
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = at + f
	au = f * 48
	if au != 0 {
		goto L
	}
M:
	if f <= 0 {
		x = i
		goto a
	}
	E = i + g*48 + 24
	av = g
N:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = -1
	aw = av + 1
	if aw < f+g {
		E = E + 48
		av = aw
		goto N
	}
	goto E
J:
	C = (l - g) & 3
	if C != 0 {
		goto O
	}
	D = l
P:
	if uint32(g-l) <= 4294967292 {
		goto Q
	}
R:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	at = bi
	goto K
O:
	V = 48
	j = i + l*V - 40
	W = C
S:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = j + f*V
	bw = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(p))) = bB
	X = W - 1
	if X != 0 {
		j = j - 48
		W = X
		goto S
	}
	D = l - C
	goto P
Q:
	Y = 48
	b = i + D*Y - 184
	Z = D
T:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = b + f*Y
	aa = 184
	bC = *(*int64)(unsafe.Add(a, uint32(b+aa)))
	*(*int64)(unsafe.Add(a, uint32(c+aa))) = bC
	ab = 176
	bD = *(*int64)(unsafe.Add(a, uint32(b+ab)))
	*(*int64)(unsafe.Add(a, uint32(c+ab))) = bD
	ac = 168
	bE = *(*int64)(unsafe.Add(a, uint32(b+ac)))
	*(*int64)(unsafe.Add(a, uint32(c+ac))) = bE
	ad = 160
	bF = *(*int64)(unsafe.Add(a, uint32(b+ad)))
	*(*int64)(unsafe.Add(a, uint32(c+ad))) = bF
	ae = 152
	bG = *(*int64)(unsafe.Add(a, uint32(b+ae)))
	*(*int64)(unsafe.Add(a, uint32(c+ae))) = bG
	af = 144
	bH = *(*int64)(unsafe.Add(a, uint32(b+af)))
	*(*int64)(unsafe.Add(a, uint32(c+af))) = bH
	ag = 96
	bI = *(*int64)(unsafe.Add(a, uint32(b+ag)))
	*(*int64)(unsafe.Add(a, uint32(c+ag))) = bI
	ah = 104
	bJ = *(*int64)(unsafe.Add(a, uint32(b+ah)))
	*(*int64)(unsafe.Add(a, uint32(c+ah))) = bJ
	ai = 112
	bK = *(*int64)(unsafe.Add(a, uint32(b+ai)))
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = bK
	aj = 120
	bL = *(*int64)(unsafe.Add(a, uint32(b+aj)))
	*(*int64)(unsafe.Add(a, uint32(c+aj))) = bL
	ak = 128
	bM = *(*int64)(unsafe.Add(a, uint32(b+ak)))
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = bM
	al = 136
	bN = *(*int64)(unsafe.Add(a, uint32(b+al)))
	*(*int64)(unsafe.Add(a, uint32(c+al))) = bN
	am = 88
	bO = *(*int64)(unsafe.Add(a, uint32(b+am)))
	*(*int64)(unsafe.Add(a, uint32(c+am))) = bO
	an = 80
	bP = *(*int64)(unsafe.Add(a, uint32(b+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = bP
	ao = 72
	bQ = *(*int64)(unsafe.Add(a, uint32(b+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = bQ
	ap = -64
	bR = *(*int64)(unsafe.Add(a, uint32(b-ap)))
	*(*int64)(unsafe.Add(a, uint32(c-ap))) = bR
	aq = 56
	bS = *(*int64)(unsafe.Add(a, uint32(b+aq)))
	*(*int64)(unsafe.Add(a, uint32(c+aq))) = bS
	ar = 48
	bT = *(*int64)(unsafe.Add(a, uint32(b+ar)))
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	as = Z - 4
	if g < as {
		b = b - 192
		Z = as
		goto T
	}
	goto R
L:
	base.MemoryFill(m, g*48+i+8, int32(0), au)
	goto M
F:
	m.G0 = s + 16
	m.StepsLeft = d
	return x
}
func Fn3263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, d, e, f, n, as, ac, J, at, B, ad, bl, bm, bn, bo, bp int32
	var bq, br, j, bs, au, bt, bu, K, L, bv, av, bw, aw, ax, bx, by int32
	var bz, bA, bB, bC, ay, N, b, ae, k, bD, az, bE, G, C, O, bF int32
	var aA, bG, bH, aB, bI, af, bJ, P, bK, aC, aD, bL, D, aE, aF, aG int32
	var ag, ah, h, H, bM, aH, Q, ai, bN, bO, A, bP, R, bQ, aI, aJ int32
	var aK, S, T, aj, bR, aL, bS, bT, aM, l, ak, o, bU, bV, p, bW int32
	var aN, bX, bY, bZ, b0, aO, aP, b1, b2, b3, b4, U, b5, aQ, b6, aR int32
	var aS, V, b7, aT, aU, b8, W, al, am, an, b9, aV, ca, cb, aW, cc int32
	var ao, E, F, X, Y, cd, ce, cf, aX, cg, Z, aY, aZ, ch, a0, ci int32
	var cj, ap, ck, aa, cl, cm, I, a1, ab, a2, cn, co, cp, cq, cr, a3 int32
	var aq, ar, cs, a4, ct, cu, cv, cw, cx, cy, a5, cz, cA, cB, q, r int32
	var s, t, u, v, w, x, y, cC, cD, cE, cF, cG, cH, i, cI, cJ int32
	var cK int32
	z = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	d = l0
	e = l1
	f = l2
	n = l3
	as = z
	ac = z
	J = z
	at = z
	B = z
	ad = z
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	j = z
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	K = as
	L = at
l:
	bv = m.G1
	if K != 0 {
		goto m
	}
	av = 1
n:
	if av != 0 {
		goto o
	}
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	N = K
	b = ac
	ae = L
	k = ad
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	G = N
	C = J
	O = ae
t:
	bF = m.G1
	if G != 0 {
		goto u
	}
	aA = 1
v:
	if aA != 0 {
		goto w
	}
	P = O
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	aF = G
	aG = B
z:
	ag = aF
	ah = C
	h = P
	H = aG
d:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	Q = ag
	ai = ah
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	S = Q
	T = ai
	aj = H
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	aM = S
F:
	l = T
	ak = aj
	o = aM
e:
	bU = m.G1
	if bU == 0 {
		goto G
	}
	p = ak
H:
	bW = m.G1
	if p != 0 {
		goto I
	}
	aN = 1
J:
	if aN != 0 {
		goto K
	}
L:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto M
	}
	aO = base.B2i32(o == 0)
N:
	if aO != 0 {
		goto O
	}
	aP = 1
P:
	if aP != 0 {
		goto Q
	}
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	U = o
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	W = f
	al = U
	am = l
	an = p
V:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
	aW = e
X:
	cc = m.G1
	if cc == 0 {
		goto b
	}
	ao = aW
	E = W
	F = al
	X = am
	Y = an
f:
	cd = m.G1
	ce = m.G1
	if ce != 0 {
		goto Y
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(E)+5)))
	if cf < 66 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Z = aX
	aY = base.B2i32(aX < cg)
Z:
	if aY != 0 {
		goto aa
	}
	aZ = 1
ab:
	if aZ != 0 {
		goto ac
	}
	aa = Z
ad:
	cl = m.G1
	if cl == 0 {
		goto ae
	}
	a1 = F
af:
	ab = aa
	a2 = a1
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	aq = ab
	ar = E
ai:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 7) != 0 {
		goto aj
	}
b:
	cu = m.G1
	if cu == 0 {
		goto ak
	}
al:
	m.StepsLeft = c
	return
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 40
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bb
	e = bk
	f = bc
	n = bd
	as = be
	ac = bf
	J = bg
	at = bh
	B = bi
	ad = bj
	goto h
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 40
	m.StepsLeft = c
	return
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	j = br
	goto j
k:
	au = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+140))
	K = base.B2i32(au < bu)
	L = au
	goto l
m:
	av = bv
	goto n
o:
	bw = m.G1
	aw = 0
	if base.B2i32(bw == aw)|base.B2i32(j == aw) != 0 {
		goto am
	}
an:
	by = m.G1
	if by == 0 {
		goto ao
	}
	goto p
am:
	ax = 0
	m.StepsLeft = c - 1
	Fn2311(m, d, 25223099, ax)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = e
		r = f
		s = K
		t = ac
		u = J
		v = L
		w = B
		x = ad
		y = ax
		goto a
	}
	goto an
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bz)+68)) = -1
	m.StepsLeft = c
	return
q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = L + 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+56))
	N = base.B2i32(0 < ay)
	b = bC
	ae = ay
	k = bB
	goto r
s:
	if N != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(b)+108))
		bE = *(*int32)(unsafe.Add(a, uint32(b)+112))
		G = base.B2i32(az < bE)
		C = ae - 1
		O = az
		goto t
	}
	ag = N
	ah = J
	h = 0
	H = B
	goto d
u:
	aA = bF
	goto v
w:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 1) != 0 {
		goto ap
	}
	af = O
aq:
	bJ = m.G1
	if bJ == 0 {
		ag = G
		ah = C
		h = af
		H = B
		goto d
	}
	P = af
	goto x
ap:
	m.StepsLeft = c - 1
	bH = Fn2482(m, b, 20, C, 0, n)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bI = m.G1
	if bI == aB {
		q = e
		r = f
		s = G
		t = b
		u = C
		v = O
		w = B
		x = k
		y = aB
		goto a
	}
	af = bH
	goto aq
y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P + 1
	aC = 20
	aD = P * aC
	bL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = aD + bL
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	aF = D
	aG = aD
	goto z
A:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	Q = aH
	ai = base.B2i32(aH == 0)
	goto B
C:
	if ai != 0 {
		R = H
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if bO != 0 {
		R = H
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if A == 0 {
		R = A
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if Q <= bP {
		goto ar
	}
	R = A
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	l = bQ
	ak = R
	o = 0
	goto e
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(A+Q<<4-8)))
	if aK == aJ {
		l = aI
		ak = A
		o = aJ
		goto e
	}
	S = aK
	T = aI
	aj = A
	goto D
E:
	aL = 0
	m.StepsLeft = c - 1
	bS = Fn3070(m, T, S, aL, aL)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = e
		r = f
		s = S
		t = b
		u = T
		v = h
		w = aj
		x = k
		y = 2
		goto a
	}
	aM = bS
	goto F
G:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	p = bV
	goto H
I:
	aN = bW
	goto J
K:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 3) != 0 {
		goto as
	}
at:
	goto L
as:
	m.StepsLeft = c - 1
	Fn3047(m, d, o, n)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		q = e
		r = f
		s = o
		t = b
		u = l
		v = h
		w = p
		x = k
		y = 3
		goto a
	}
	goto at
M:
	aO = p
	goto N
O:
	aP = bZ
	goto P
Q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(j == 4) != 0 {
		goto au
	}
av:
	goto R
au:
	m.StepsLeft = c - 1
	Fn2243(m, l, o)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		q = e
		r = f
		s = o
		t = b
		u = l
		v = h
		w = p
		x = k
		y = 4
		goto a
	}
	goto av
S:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	U = base.B2i32(b4&32 == 0)
	goto T
U:
	if U != 0 {
		ao = e
		E = f
		F = U
		X = l
		Y = p
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+30)))
	b6 = base.B2i32(aQ&1 == 0)
	if aQ&1 == 0 {
		ao = e
		E = f
		F = b6
		X = l
		Y = p
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aS != 0 {
		goto aw
	}
	V = d
ax:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+27)))
	aT = 2
	aU = b7 | aT
	*(*uint16)(unsafe.Add(a, uint32(V)+27)) = uint16(aU)
	b8 = base.I32_div_s(f-aR, int32(12))
	W = b8 + aT
	al = aR
	am = V
	an = aU
	goto V
aw:
	V = aS
	goto ax
W:
	aV = 1
	m.StepsLeft = c - 1
	ca = Fn3045(m, b, 96, n, aV, W, e, -5)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == aV {
		q = e
		r = W
		s = al
		t = b
		u = am
		v = h
		w = an
		x = k
		y = 5
		goto a
	}
	aW = ca
	goto X
Y:
	Z = ao
	aY = F
	goto Z
aa:
	aZ = cd
	goto ab
ac:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 6) != 0 {
		goto ay
	}
	ap = Z
az:
	ck = m.G1
	if ck == 0 {
		ab = ap
		a2 = F
		goto ag
	}
	aa = ap
	goto ad
ay:
	a0 = 1
	m.StepsLeft = c - 1
	ci = Fn2482(m, b, 97, n, a0, 0)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == a0 {
		q = Z
		r = E
		s = F
		t = b
		u = X
		v = h
		w = Y
		x = k
		y = 6
		goto a
	}
	ap = ci
	goto az
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa + 1
	cm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = cm + aa*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I))) = 97
	a1 = I
	goto af
ah:
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+83)))
	if cp != 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab < 0 {
		goto aA
	}
	a3 = ab
aB:
	aq = cq + a3*20
	ar = E + 5
	goto ai
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a3 = cr - 1
	goto aB
aj:
	a4 = 1
	m.StepsLeft = c - 1
	Fn2470(m, b, aq, ar, a4)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == a4 {
		q = aq
		r = ar
		s = a2
		t = b
		u = X
		v = h
		w = Y
		x = k
		y = 7
		goto a
	}
	goto b
ak:
	if h != 0 {
		goto aC
	}
aD:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if k < cz {
		goto aE
	}
aF:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cB - 1
	goto al
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	if cx != 0 {
		goto aG
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a5 = cy + h*20
aH:
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cv
	goto aD
aG:
	a5 = 28480904
	goto aH
aE:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(cA)+68)) = -1
	goto aF
}
func Fn3264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bs, bt, bu, bv, bw, h, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, f, ah, aA, aB, aC, aD, aE, aF, aG, aH, bH, bI, bJ, bK, bL int32
	var bM, bN, n, bO, bP, aI, aJ, aK, ai, aL, aj, i, bQ, bR, aM, z int32
	var o, A, c, B, ak, aN, N, bS, bT, O, bU, P, aO, aP, bV, bW int32
	var bX, g, Q, C, aQ, R, bY, aR, bZ, b0, D, E, S, b1, aS, b2 int32
	var aT, al, b3, b4, am, b5, T, b6, aU, aV, b7, F, aW, aX, aY, aZ int32
	var a0, b8, b9, a1, a2, a3, an, ao, k, ca, cb, U, cc, cd, a4, ce int32
	var d, cf, ap, cg, a5, V, e, G, ch, a6, ci, a7, cj, ck, aq, cl int32
	var W, cm, cn, H, a8, I, a9, co, cp, cq, X, cr, cs, ct, ba, Y int32
	var Z, cu, bb, cv, bc, aa, cw, bd, be, ab, q, cx, ac, cy, cz, cA int32
	var bf, cB, bg, cC, ar, cD, bh, J, r, p, cE, bi, cF, bj, cG, cH int32
	var as, cI, bk, cJ, bl, K, bm, bn, ad, ae, af, cK, cL, cM, bo, cN int32
	var cO, cP, bp, at, au, av, aw, ag, ax, ay, az, cQ, bq, L, cR, s int32
	var t, u, v, w, x, y, cS, cT, cU, cV, cW, cX, j, cY, cZ, c0 int32
	var br int64
	l = 0
	bs = m.G1
	if bs == 2 {
		goto e
	}
	f = l0
	ah = l1
	aA = l2
	aB = l
	aC = l
	aD = l
	aE = l
	aF = l
	aG = l
	aH = l
f:
	bH = m.G1
	if bH == 2 {
		goto g
	}
	n = l
h:
	bO = m.G1
	if bO == 0 {
		goto i
	}
	ai = aB
	aL = aC
	aj = aD
	i = aG
j:
	bQ = m.G1
	if bQ == 0 {
		goto k
	}
	aM = ai
l:
	z = ah
	o = aA
	A = aM
	c = aL
	B = aj
	ak = aE
	aN = aF
	N = aH
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS == 0 {
		goto n
	}
	O = aN
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	g = z
	Q = A
	C = ak
	aQ = O
	R = N
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	D = Q
	E = B
	S = aQ
s:
	b1 = m.G1
	if E != 0 {
		goto t
	}
	aS = 1
u:
	if aS != 0 {
		goto v
	}
	T = S
w:
	b6 = m.G1
	if b6 == 0 {
		goto x
	}
	aW = E
	aX = C
y:
	aY = aW
	aZ = aX
	a0 = T
z:
	b8 = m.G1
	if b8 == 0 {
		goto A
	}
	a2 = D
B:
	a3 = a2
	an = aY
	ao = aZ
	k = a0
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	U = a3
E:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	d = an
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	V = o
	e = U
	G = ao
I:
	ch = m.G1
	if G != 0 {
		goto J
	}
	a6 = 1
K:
	if a6 != 0 {
		goto L
	}
	W = V
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	a8 = G
O:
	I = W
	a9 = a8
P:
	co = m.G1
	if co == 0 {
		goto Q
	}
	X = a9
R:
	cr = m.G1
	if cr == 0 {
		goto S
	}
	Y = I
	Z = X
T:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
V:
	bc = Y
	aa = Z
W:
	cw = m.G1
	if cw == 0 {
		goto X
	}
	ab = bc
	q = c
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	ac = ab
aa:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(n == 4) != 0 {
		goto ab
	}
	bf = ac
ac:
	cB = m.G1
	if cB == 0 {
		goto ad
	}
	J = bf
	r = e
	p = q
ae:
	cE = m.G1
	if J != 0 {
		goto af
	}
	bi = 1
ag:
	if bi != 0 {
		goto ah
	}
	bk = J
ai:
	cJ = m.G1
	if cJ == 0 {
		goto aj
	}
	bm = bk
	bn = p
ak:
	ad = bm
	ae = r
	af = bn
c:
	cK = m.G1
	if cK == 0 {
		goto al
	}
	at = g
	au = ad
	av = ae
	aw = af
	ag = d
	ax = aa
	ay = k
	az = R
d:
	cQ = m.G1
	if cQ == 0 {
		goto am
	}
an:
	L = ag
b:
	cR = m.G1
	if cR == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 40
	bw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	by = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = bx
	ah = bG
	aA = by
	aB = bz
	aC = bA
	aD = bB
	aE = bC
	aF = bD
	aG = bE
	aH = bF
	goto f
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = y
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = R
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 40
	m.StepsLeft = b
	return 0
g:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	n = bN
	goto h
i:
	bP = m.G0
	aI = bP - 32
	m.G0 = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(f)+84))
	ai = base.B2i32(aK == aJ)
	aL = aK
	aj = aJ
	i = aI
	goto j
k:
	if ai != 0 {
		L = aj
		goto b
	}
	bR = int32(*(*int16)(unsafe.Add(a, uint32(ah)+32)))
	aM = bR
	goto l
n:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = base.B2i32(bT != A)
	goto o
p:
	if O != 0 {
		at = z
		au = o
		av = A
		aw = c
		ag = B
		ax = ak
		ay = O
		az = N
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+28))
	aP = base.B2i32(P != aO)
	if P != aO {
		at = z
		au = o
		av = A
		aw = c
		ag = B
		ax = P
		ay = aP
		az = N
		goto d
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = bX
	Q = bW
	C = P
	aQ = aP
	R = bV
	goto q
r:
	if Q != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(g)+108))
		bZ = *(*int32)(unsafe.Add(a, uint32(g)+112))
		b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		D = b0
		E = base.B2i32(aR < bZ)
		S = aR
		goto s
	}
	a3 = Q
	an = B
	ao = C
	k = 0
	goto C
t:
	aS = b1
	goto u
v:
	b2 = m.G1
	aT = 0
	if base.B2i32(b2 == aT)|base.B2i32(n == aT) != 0 {
		goto ap
	}
	am = S
aq:
	b5 = m.G1
	if b5 == 0 {
		aY = E
		aZ = C
		a0 = am
		goto z
	}
	T = am
	goto w
ap:
	al = 0
	m.StepsLeft = b - 1
	b3 = Fn2482(m, g, 20, D, al, al)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		s = o
		t = D
		u = c
		v = E
		w = C
		x = S
		y = al
		goto a
	}
	am = b3
	goto aq
x:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = T + 1
	aU = 20
	aV = T * aU
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	F = aV + b7
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	aW = F
	aX = aV
	goto y
A:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	a1 = b9 & 65407
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(a1)
	a2 = a1
	goto B
D:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	U = cb
	goto E
F:
	m.StepsLeft = b - 1
	cd = Fn3216(m, f, U, o)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	ce = m.G1
	if ce == a4 {
		s = o
		t = U
		u = c
		v = an
		w = ao
		x = k
		y = a4
		goto a
	}
	d = cd
	goto G
H:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(ap)+112))
	a5 = *(*int32)(unsafe.Add(a, uint32(ap)+108))
	V = a5
	e = ap
	G = base.B2i32(a5 < cg)
	goto I
J:
	a6 = ch
	goto K
L:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 2) != 0 {
		goto ar
	}
	aq = V
as:
	cl = m.G1
	if cl == 0 {
		I = aq
		a9 = G
		goto P
	}
	W = aq
	goto M
ar:
	a7 = 1
	m.StepsLeft = b - 1
	cj = Fn2482(m, e, 97, d, a7, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == a7 {
		s = V
		t = e
		u = c
		v = d
		w = G
		x = k
		y = 2
		goto a
	}
	aq = cj
	goto as
N:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = W + 1
	cn = *(*int32)(unsafe.Add(a, uint32(e)+104))
	H = cn + W*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H))) = 97
	a8 = H
	goto O
Q:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+83)))
	X = cq
	goto R
S:
	if X != 0 {
		bc = I
		aa = X
		goto W
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if I < 0 {
		goto at
	}
	ba = I
au:
	Y = cs + ba*20
	Z = c + 17
	goto T
at:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ba = ct - 1
	goto au
U:
	bb = 1
	m.StepsLeft = b - 1
	Fn2470(m, e, Y, Z, bb)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == bb {
		s = Y
		t = e
		u = c
		v = d
		w = Z
		x = k
		y = 3
		goto a
	}
	goto V
X:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = be
	br = 0
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = br
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1496
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	ab = base.B2i32(bd == be)
	q = bd
	goto Y
Z:
	if ab != 0 {
		ad = ab
		ae = e
		af = q
		goto c
	}
	ac = i + 4
	goto aa
ab:
	m.StepsLeft = b - 1
	cz = Fn2466(m, ac, q)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		s = ac
		t = e
		u = q
		v = d
		w = aa
		x = k
		y = 4
		goto a
	}
	bf = cz
	goto ac
ad:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	cC = base.B2i32(bg == 0)
	if bg == 0 {
		ad = cC
		ae = e
		af = q
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(ar)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(ar)+108))
	J = base.B2i32(bh < cD)
	r = bh
	p = ar
	goto ae
af:
	bi = cE
	goto ag
ah:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 5) != 0 {
		goto av
	}
	as = J
aw:
	cI = m.G1
	if cI == 0 {
		ad = as
		ae = r
		af = p
		goto c
	}
	bk = as
	goto ai
av:
	bj = 0
	m.StepsLeft = b - 1
	cG = Fn2482(m, p, 184, d, bj, bj)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		s = J
		t = r
		u = p
		v = d
		w = aa
		x = k
		y = 5
		goto a
	}
	as = cG
	goto aw
aj:
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = r + 1
	bl = *(*int32)(unsafe.Add(a, uint32(p)+104))
	K = bl + r*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(K))) = 184
	bm = bl
	bn = K
	goto ak
al:
	if k == 0 {
		L = d
		goto b
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	cM = cL&65407 | R&128
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(cM)
	bo = *(*int32)(unsafe.Add(a, uint32(g)+108))
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+83)))
	if cO == 0 {
		cP = *(*int32)(unsafe.Add(a, uint32(g)+104))
		bp = cP + k*20
		*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bo
		*(*int32)(unsafe.Add(a, uint32(bp)+12)) = d
		L = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = bo
	*(*int32)(unsafe.Add(a, _consts[10])) = d
	L = d
	goto b
am:
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if bq != 0 {
		z = at
		o = au
		A = av
		c = bq
		B = ag
		ak = ax
		aN = ay
		N = az
		goto m
	}
	goto an
ao:
	m.G0 = i + 32
	m.StepsLeft = b
	return L
}
func Fn3272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bq, br, bs, bt, bu, e, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, E, f, aw, ax, s, aj, ay, ak, aQ, aR, aS, aT, bH int32
	var bI, bJ, bK, bL, bM, bN, F, bO, bP, aU, bQ, al, v, g, w, bR int32
	var c, bS, aV, i, az, bT, aW, x, bU, t, K, aX, bV, bW, aA, aY int32
	var bX, y, z, A, am, an, ao, bY, aZ, bZ, b0, aB, b1, l, G, H int32
	var B, b2, b3, a0, b4, I, b5, a1, b6, ap, X, b7, a2, b8, a3, b9 int32
	var ca, aC, cb, aq, cc, a4, cd, Y, a5, a6, Z, a7, aD, ce, cf, ar int32
	var cg, ch, ci, aE, cj, a8, L, aF, a9, ba, aG, ck, cl, cm, bb, aH int32
	var as, cn, bc, bd, aa, be, aI, n, co, bf, bg, ab, o, d, cp, cq int32
	var bh, J, cr, u, ac, C, N, cs, ct, ad, ae, af, bi, cu, at, au int32
	var O, av, ag, cv, bj, cw, bk, cx, cy, aJ, cz, ah, cA, bl, ai, aK int32
	var aL, aM, aN, aO, cB, j, k, p, q, r, cC, cD, aP, cE, cF, cG int32
	var bm, bn, bo, bp, cH, P, Q, R, S, T, U, V, W, cI, cJ, cK int32
	var cL, cM, cN, h, cO, cP, cQ int32
	D = 0
	bq = m.G1
	if bq == 2 {
		goto f
	}
	E = l0
	f = l1
	aw = l2
	ax = l3
	s = l4
	aj = l5
	ay = D
	ak = D
	aQ = D
	aR = D
	aS = D
	aT = D
g:
	bH = m.G1
	if bH == 2 {
		goto h
	}
	F = D
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	al = aQ
	v = aR
	g = aS
	w = aT
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	am = ay
	an = ak
	ao = al
m:
	bY = m.G1
	aZ = 0
	if base.B2i32(bY == aZ)|base.B2i32(F == aZ) != 0 {
		goto n
	}
	aB = s
o:
	b1 = m.G1
	if b1 == 0 {
		L = aB
		aF = am
		a9 = an
		ba = ao
		aG = w
		goto p
	}
	l = aB
	G = am
	H = an
	B = ao
d:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(F == 1) != 0 {
		goto q
	}
	I = G
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	ap = H
	X = B
t:
	b7 = m.G1
	if X != 0 {
		goto u
	}
	a2 = 1
v:
	if a2 != 0 {
		goto w
	}
	aq = ap
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	a5 = X
	a6 = w
z:
	Z = aq
	a7 = a5
	aD = a6
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	ar = a7
C:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(F == 3) != 0 {
		goto D
	}
	aE = l
E:
	cj = m.G1
	if Z != 0 {
		goto F
	}
	a8 = 1
G:
	if a8 == 0 {
		bn = aE
		bo = I
		bp = Z
		goto H
	}
	L = aE
	aF = I
	a9 = Z
	ba = ar
	aG = aD
p:
	ck = m.G1
	if ck == 0 {
		goto I
	}
	aH = a9
	as = ba
J:
	cn = m.G1
	if as != 0 {
		goto K
	}
	bc = 1
L:
	if bc == 0 {
		j = aF
		k = aH
		p = as
		q = v
		r = aG
		goto a
	}
	bd = aF
	aa = aH
	be = as
	aI = v
	n = aG
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto N
	}
	ab = bd
	o = be
	d = aI
O:
	cp = m.G1
	if cp == 0 {
		goto P
	}
	at = ab
	au = aa
	O = o
	av = d
	ag = n
Q:
	cv = m.G1
	if O != 0 {
		goto R
	}
	bj = 1
S:
	if bj != 0 {
		goto T
	}
	ah = au
U:
	cA = m.G1
	if cA == 0 {
		goto V
	}
	aK = at
	aL = ah
	aM = O
	aN = av
	aO = ag
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	j = aK
	k = aL
	p = aM
	q = aN
	r = aO
a:
	cC = m.G1
	if cC == 0 {
		goto Y
	}
	aP = f
Z:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(F == 5) != 0 {
		goto aa
	}
	bm = j
ab:
	bn = L
	bo = bm
	bp = k
H:
	cH = m.G1
	if cH == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 48
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = bv
	f = bG
	aw = bw
	ax = bx
	s = by
	aj = bz
	ay = bA
	ak = bB
	aQ = bC
	aR = bD
	aS = bE
	aT = bF
	goto g
c:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = W
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = V
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 48
	m.StepsLeft = b
	return 0
h:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	F = bN
	goto i
j:
	bP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+6)))
	al = base.B2i32(bQ&64 == 0)
	v = f + 12
	g = bP
	w = aU
	goto k
l:
	if al != 0 {
		y = ay
		z = ak
		A = al
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aV = bS & 64
	if aV != 0 {
		y = aV
		z = ak
		A = c
		goto b
	}
	i = c
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 2 <= uint32(az-173) {
		goto ae
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	i = bX
	goto ad
b:
	am = y
	an = z
	ao = A
	goto m
af:
	y = aY
	z = x
	A = c
	goto b
ae:
	if az == 176 {
		goto ag
	}
	aW = az
ah:
	x = aW & 255
	switch x - 154 {
	case 0, 1, 2:
		y = i
		z = x
		A = c
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		l = s
		G = i
		H = x
		B = c
		goto d
	case 14:
		goto ai
	default:
	}
	aY = base.B2i32(x != 118)
	if x != 118 {
		l = s
		G = aY
		H = x
		B = c
		goto d
	}
	goto af
ai:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if bU&32 != 0 {
		l = s
		G = i
		H = x
		B = c
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if t == 0 {
		l = s
		G = i
		H = t
		B = c
		goto d
	}
	K = int32(*(*int16)(unsafe.Add(a, uint32(i)+32)))
	if K < 0 {
		y = K
		z = t
		A = c
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aX == 0 {
		y = K
		z = t
		A = c
		goto b
	}
	bV = int32(*(*int16)(unsafe.Add(a, uint32(t)+34)))
	if bV <= K {
		y = K
		z = t
		A = c
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aX+K*12)+4)))
	aA = bW & 15
	if aA != 0 {
		y = aA
		z = t
		A = c
		goto b
	}
	l = s
	G = aA
	H = t
	B = c
	goto d
ag:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	aW = bT
	goto ah
n:
	m.StepsLeft = b - 1
	bZ = Fn3270(m, E, w, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		P = f
		Q = s
		R = am
		S = an
		T = ao
		U = v
		V = w
		W = 0
		goto c
	}
	aB = bZ
	goto o
q:
	m.StepsLeft = b - 1
	b3 = Fn3270(m, E, B, aj)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	b4 = m.G1
	if b4 == a0 {
		P = f
		Q = l
		R = G
		S = H
		T = B
		U = v
		V = w
		W = a0
		goto c
	}
	I = b3
	goto r
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	ap = a1
	X = base.B2i32(a1 < b6)
	goto t
u:
	a2 = b7
	goto v
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(F == 2) != 0 {
		goto aj
	}
	aC = ap
ak:
	cb = m.G1
	if cb == 0 {
		Z = aC
		a7 = X
		aD = w
		goto A
	}
	aq = aC
	goto x
aj:
	a3 = 0
	m.StepsLeft = b - 1
	b9 = Fn2482(m, g, 51, I, a3, a3)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		P = f
		Q = l
		R = I
		S = ap
		T = X
		U = v
		V = w
		W = 2
		goto c
	}
	aC = b9
	goto ak
y:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = aq + 1
	a4 = aq * 20
	cd = *(*int32)(unsafe.Add(a, uint32(g)+104))
	Y = a4 + cd
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(Y))) = 51
	a5 = a4
	a6 = Y
	goto z
B:
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = cf
	goto C
D:
	m.StepsLeft = b - 1
	ch = Fn3270(m, E, ar, l)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		P = f
		Q = l
		R = I
		S = Z
		T = ar
		U = v
		V = aD
		W = 3
		goto c
	}
	aE = ch
	goto E
F:
	a8 = cj
	goto G
I:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+6)))
	bb = 0
	aH = bb
	as = base.B2i32(cm&64 == bb)
	goto J
K:
	bc = cn
	goto L
N:
	bf = *(*int32)(unsafe.Add(a, uint32(aI)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	ab = bg
	o = base.B2i32(uint32(bg-173) < 2)
	d = bf
	goto O
P:
	if o != 0 {
		aK = ab
		aL = aa
		aM = o
		aN = d
		aO = n
		goto W
	}
	if ab == 176 {
		goto al
	}
	bh = ab
am:
	J = bh & 255
	switch J - 154 {
	case 0, 1, 2:
		j = J
		k = aa
		p = o
		q = d
		r = n
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		ad = J
		ae = d
		af = n
		goto e
	case 14:
		goto an
	default:
	}
	if J != 118 {
		ad = J
		ae = d
		af = n
		goto e
	}
	j = J
	k = aa
	p = o
	q = d
	r = n
	goto a
e:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+108))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+112))
	at = ad
	au = bi
	O = base.B2i32(bi < cu)
	av = ae
	ag = af
	goto Q
an:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if cr&32 != 0 {
		ad = J
		ae = d
		af = n
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if u == 0 {
		ad = u
		ae = d
		af = n
		goto e
	}
	ac = 0
	C = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if C < ac {
		j = u
		k = ac
		p = o
		q = C
		r = n
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if N == 0 {
		j = u
		k = ac
		p = o
		q = C
		r = N
		goto a
	}
	cs = int32(*(*int16)(unsafe.Add(a, uint32(u)+34)))
	if cs <= C {
		j = u
		k = ac
		p = o
		q = C
		r = N
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(N+C*12)+4)))
	if ct&15 != 0 {
		j = u
		k = ac
		p = o
		q = C
		r = N
		goto a
	}
	ad = u
	ae = C
	af = N
	goto e
al:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bh = cq
	goto am
R:
	bj = cv
	goto S
T:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(F == 4) != 0 {
		goto ao
	}
	aJ = au
ap:
	cz = m.G1
	if cz == 0 {
		j = at
		k = aJ
		p = O
		q = av
		r = ag
		goto a
	}
	ah = aJ
	goto U
ao:
	bk = 0
	m.StepsLeft = b - 1
	cx = Fn2482(m, g, 51, L, bk, bk)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		P = f
		Q = L
		R = at
		S = au
		T = O
		U = av
		V = ag
		W = 4
		goto c
	}
	aJ = cx
	goto ap
V:
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = ah + 1
	bl = *(*int32)(unsafe.Add(a, uint32(g)+104))
	ai = bl + ah*20
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ai))) = 51
	j = bl
	k = ah
	p = O
	q = ai
	r = ag
	goto a
X:
	bd = aK
	aa = aL
	be = aM
	aI = aN + 12
	n = aO
	goto M
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = cD
	goto Z
aa:
	m.StepsLeft = b - 1
	cF = Fn3270(m, E, aP, aj)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		P = aP
		Q = L
		R = j
		S = k
		T = p
		U = q
		V = r
		W = 5
		goto c
	}
	bm = cF
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bn
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo
	m.StepsLeft = b
	return bp
}
func Fn3721(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bH, bI, bJ, bK, bL, i, bM, bN, bO, bP, bQ, bR, bS, G, x int32
	var aC, y, aa, aD, z, bT, bU, bV, bW, bX, bY, bZ, f, b0, aE, aF int32
	var aG, A, B, c, b1, b2, aH, b3, b4, H, b5, ab, aI, ac, I, b6 int32
	var aJ, J, e, b7, aK, K, ad, b8, aL, aM, t, ae, aN, af, b9, ca int32
	var aO, ag, L, cb, aP, j, aQ, aR, N, cc, cd, ce, g, O, cf, cg int32
	var P, ch, ci, aS, cj, ah, ck, cl, aT, cm, cn, aU, aV, aW, aX, Q int32
	var co, cp, C, cq, cr, cs, aY, ct, cu, aZ, a0, D, ai, aj, cv, R int32
	var a1, a2, a3, a4, a5, ak, a6, a7, cw, al, a8, a9, ba, bb, S, bc int32
	var bd, be, bf, bg, am, an, cx, bh, bi, ao, d, cy, bj, bk, bl, ap int32
	var aq, cz, bm, T, ar, cA, bn, bo, u, as, E, bp, bq, cB, br, v int32
	var w, cC, cD, U, cE, cF, V, cG, cH, cI, at, cJ, cK, bs, cL, cM int32
	var bt, bu, bv, bw, au, cN, cO, W, cP, cQ, cR, cS, bx, F, av, cT int32
	var by, X, bz, bA, bB, bC, bD, aw, ax, ay, az, cU, cV, Y, cW, cX int32
	var Z, cY, cZ, c0, aA, c1, c2, c3, c4, c5, bE, bF, bG, c6, c7, aB int32
	var c8, c9, da, db, dc, k, l, n, o, p, q, r, dd, de, df, dg int32
	var dh, di, s, dj, dk, dl int32
	_, _, _, _, _, _ = cl, cm, cK, cL, c2, c4
	h = 0
	bH = m.G1
	if bH == 2 {
		goto e
	}
	G = l0
	x = h
	aC = h
	y = h
	aa = h
	aD = h
	z = h
f:
	bT = m.G1
	if bT == 2 {
		goto g
	}
	f = h
h:
	b0 = m.G1
	if b0 == 0 {
		goto i
	}
	A = G
	B = aC
	c = aD
j:
	b1 = m.G1
	if b1 == 0 {
		goto k
	}
l:
	b2 = m.G1
	aH = 0
	if base.B2i32(b2 == aH)|base.B2i32(f == aH) != 0 {
		goto m
	}
	H = A
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	aI = B
p:
	ac = H
	I = aI
b:
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	J = ac
	e = aa
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	K = J
	ad = I
t:
	b8 = m.G1
	if b8 == 0 {
		goto u
	}
	aL = x
v:
	aM = K
	t = aL
	ae = ad
	aN = y
	af = z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	ag = aM
	L = aN
y:
	cb = m.G1
	if L != 0 {
		goto z
	}
	aP = 1
A:
	if aP != 0 {
		goto B
	}
	a0 = ag
	D = ae
	ai = L
	aj = af
C:
	cv = m.G1
	if cv == 0 {
		goto D
	}
	a2 = a0
	a3 = t
E:
	a4 = a2
	a5 = a3
	ak = D
	a6 = ai
	a7 = aj
F:
	cw = m.G1
	if cw == 0 {
		goto G
	}
	bc = a4
	bd = ak
H:
	be = bc
	bf = a5
	bg = bd
	am = a6
	an = a7
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	ao = be
	d = e
K:
	cy = m.G1
	if cy == 0 {
		goto L
	}
	ap = ao
	aq = bg
M:
	cz = m.G1
	if cz == 0 {
		goto N
	}
	T = ap
	ar = bf
O:
	cA = m.G1
	if cA == 0 {
		goto P
	}
	bn = T
	bo = aq
Q:
	u = bn
	as = ar
	E = bo
	bp = am
	bq = an
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto S
	}
	v = bp
	w = bq
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	U = as
V:
	cE = m.G1
	if cE == 0 {
		goto W
	}
	V = U
X:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	at = V
Z:
	cJ = m.G1
	if cJ == 0 {
		goto aa
	}
	bu = at
	bv = w
ab:
	bw = bu
	au = bv
ac:
	cN = m.G1
	if cN == 0 {
		goto ad
	}
	W = bw
ae:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
ag:
	cR = m.G1
	if cR == 0 {
		goto ah
	}
	bx = W
ai:
	F = bx
	av = au
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	bA = u
	bB = E
	bC = v
al:
	bD = bA
	aw = F
	ax = bB
	ay = bC
	az = av
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	Y = bD
ao:
	cW = m.G1
	if cW == 0 {
		goto ap
	}
	Z = Y
aq:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 5) != 0 {
		goto ar
	}
	aA = Z
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	bF = aA
au:
	bG = bF
av:
	c6 = m.G1
	if c6 == 0 {
		goto aw
	}
	aB = bG
ax:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 6) != 0 {
		goto ay
	}
c:
	da = m.G1
	if da == 0 {
		goto az
	}
d:
	db = m.G1
	if db == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 28
	bL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = bM
	x = bS
	aC = bN
	y = bO
	aa = bP
	aD = bQ
	z = bR
	goto f
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = r
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 28
	m.StepsLeft = b
	return 0
g:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	f = bZ
	goto h
i:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	A = aG
	B = base.B2i32(aG == aE)
	c = aF
	goto j
k:
	if B != 0 {
		ac = A
		I = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	b3 = Fn2489(m, A)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = A
		l = x
		n = B
		o = y
		p = aa
		q = z
		r = 0
		goto a
	}
	H = b3
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ab != 0 {
		ac = H
		I = ab
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	aI = ab
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = base.B2i32(aJ == 0)
	e = aJ
	goto r
s:
	if J != 0 {
		be = J
		bf = x
		bg = I
		am = y
		an = z
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = base.B2i32(aK <= 0)
	ad = aK
	goto t
u:
	if K != 0 {
		a4 = K
		a5 = x
		ak = ad
		a6 = y
		a7 = z
		goto F
	}
	aL = 0
	goto v
x:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(ca+t<<2)))
	ag = aO
	L = base.B2i32(aO == 0)
	goto y
z:
	aP = cb
	goto A
B:
	j = ag
	aQ = ae
	aR = L
	N = af
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = m.G1
	if cc == 0 {
		goto aC
	}
	g = aQ
	O = aR
aD:
	cf = m.G1
	if cf == 0 {
		goto aE
	}
	P = O
aF:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 1) != 0 {
		goto aG
	}
	ah = P
aH:
	ck = m.G1
	if ck == 0 {
		goto aI
	}
	aV = ah
	aW = N
aJ:
	aX = aV
	Q = aW
aK:
	co = m.G1
	if co == 0 {
		goto aL
	}
	C = aX
aM:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 2) != 0 {
		goto aN
	}
aO:
	cs = m.G1
	if cs == 0 {
		goto aP
	}
	aY = j
aQ:
	ct = m.G1
	if ct != 0 {
		goto aR
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = cu
aS:
	a0 = aY
	D = aZ
	ai = C
	aj = Q
	goto C
aC:
	cd = *(*int32)(unsafe.Add(a, _consts[11]))
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	g = ce
	O = base.B2i32(cd == 0)
	goto aD
aE:
	if O != 0 {
		aX = O
		Q = N
		goto aK
	}
	cg = *(*int32)(unsafe.Add(a, _consts[12]))
	P = cg
	goto aF
aG:
	m.StepsLeft = b - 1
	ci = m.T0[P].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cj = m.G1
	if cj == aS {
		k = j
		l = t
		n = g
		o = P
		p = e
		q = N
		r = aS
		goto a
	}
	ah = ci
	goto aH
aI:
	cl = 28480488
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = aT - ah
	cm = 28480524
	cn = *(*int32)(unsafe.Add(a, _consts[14]))
	aU = cn - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = aU
	aV = aU
	aW = aT
	goto aJ
aL:
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
	C = cp
	goto aM
aN:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = j
		l = t
		n = g
		o = C
		p = e
		q = Q
		r = 2
		goto a
	}
	goto aO
aP:
	if g != 0 {
		j = g
		aQ = g
		aR = C
		N = Q
		goto aB
	}
	aY = g
	goto aQ
aR:
	aZ = g
	goto aS
D:
	R = t + 1
	a1 = base.B2i32(R < D)
	if R < D {
		aM = a1
		t = R
		ae = D
		aN = ai
		af = aj
		goto w
	}
	a2 = a1
	a3 = R
	goto E
G:
	al = ak << 2
	a8 = 0
	a9 = base.B2i32(al == a8)
	if a9 == a8 {
		goto aT
	}
	bb = a9
aU:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	bc = al
	bd = bb
	goto H
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+20))
	base.MemoryFill(m, ba, int32(0), al)
	bb = ba
	goto aU
J:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ao = base.B2i32(bi == bh)
	d = bi
	goto K
L:
	if ao != 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = 1
	bl = bj - bk
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	ap = base.B2i32(bk < bj)
	aq = bl
	goto M
N:
	if ap != 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = base.B2i32(bm <= 0)
	ar = bm
	goto O
P:
	if T != 0 {
		bD = T
		aw = ar
		ax = aq
		ay = am
		az = an
		goto am
	}
	bn = d + 40
	bo = 0
	goto Q
S:
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	v = br
	w = base.B2i32(br == 0)
	goto T
U:
	if w != 0 {
		F = as
		av = w
		goto aj
	}
	cD = *(*int32)(unsafe.Add(a, _consts[11]))
	U = base.B2i32(cD == 0)
	goto V
W:
	if U != 0 {
		bw = U
		au = w
		goto ac
	}
	cF = *(*int32)(unsafe.Add(a, _consts[12]))
	V = cF
	goto X
Y:
	m.StepsLeft = b - 1
	cH = m.T0[V].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		k = u
		l = V
		n = E
		o = v
		p = d
		q = w
		r = 3
		goto a
	}
	at = cH
	goto Z
aa:
	cK = 28480488
	bs = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = bs - at
	cL = 28480524
	cM = *(*int32)(unsafe.Add(a, _consts[14]))
	bt = cM - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = bt
	bu = bt
	bv = bs
	goto ab
ad:
	cO = *(*int32)(unsafe.Add(a, _consts[15]))
	W = cO
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		k = u
		l = W
		n = E
		o = v
		p = d
		q = au
		r = 4
		goto a
	}
	goto ag
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bx = cS
	goto ai
ak:
	by = u + 12
	X = E + 1
	bz = base.B2i32(X < F)
	if X < F {
		u = by
		as = F
		E = X
		bp = bz
		bq = av
		goto R
	}
	bA = by
	bB = X
	bC = bz
	goto al
an:
	cV = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = base.B2i32(cV == 0)
	goto ao
ap:
	if Y != 0 {
		bG = Y
		goto av
	}
	cX = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = cX
	goto aq
ar:
	m.StepsLeft = b - 1
	cZ = m.T0[Z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = Z
		l = aw
		n = ax
		o = ay
		p = d
		q = az
		r = 5
		goto a
	}
	aA = cZ
	goto as
at:
	c2 = 28480488
	c3 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = c3 - aA
	c4 = 28480524
	c5 = *(*int32)(unsafe.Add(a, _consts[14]))
	bE = c5 - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = bE
	bF = bE
	goto au
aw:
	c7 = *(*int32)(unsafe.Add(a, _consts[15]))
	aB = c7
	goto ax
ay:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		k = aB
		l = aw
		n = ax
		o = ay
		p = d
		q = az
		r = 6
		goto a
	}
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	goto d
aA:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return dc
}
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bD, bE, bF, bG, bH, d, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, k, q, l, aj, ak, al, am, an, ao, ap, aq, ar, bU int32
	var bV, bW, bX, bY, bZ, b0, J, b1, b2, as, K, at, au, b3, av, b4 int32
	var b5, r, L, N, aw, ax, ay, s, z, az, aA, O, n, aB, b6, b7 int32
	var aC, P, b8, b9, aD, A, Q, R, aE, aF, ca, cb, aG, aH, o, cc int32
	var aI, aJ, t, S, cd, B, aK, ce, T, U, cf, aL, aM, aN, aO, h int32
	var aP, aQ, aR, V, aS, W, aT, aU, X, aV, Y, Z, C, cg, aa, ch int32
	var aW, ab, u, i, ci, aX, aY, aZ, a0, a1, ac, a2, a3, p, a4, cj int32
	var ck, a5, cl, cm, cn, co, cp, cq, v, D, w, cr, a6, cs, a7, ct int32
	var cu, E, cv, a8, F, cw, a9, ba, ad, cx, cy, bb, cz, G, cA, bc int32
	var bd, be, cB, c, bf, cC, cD, bg, bh, bi, bj, ae, cE, cF, g, cG int32
	var x, cH, bk, af, bl, bm, bn, bo, bp, cI, cJ, bq, br, bs, H, bt int32
	var cK, ag, cL, bu, bv, bw, cM, cN, cO, cP, cQ, cR, e, cS, cT, cU int32
	var cV, bx, ah, I, y, by, bz, j, cW, cX, cY, cZ, c0, c1, ai, bA int64
	var bB, bC int64
	_ = cc
	f = 0
	bD = m.G1
	if bD == 2 {
		goto d
	}
	k = l0
	q = l1
	l = l2
	aj = f
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
	aq = f
	bx = 0
	ar = f
e:
	bU = m.G1
	if bU == 2 {
		goto f
	}
	J = f
g:
	b1 = m.G1
	if b1 == 0 {
		goto h
	}
	aM = q
	aN = aj
	aO = ak
	h = al
	aP = am
	aQ = an
	aR = ao
	V = ap
	aS = aq
	W = ar
i:
	aT = aM
	aU = aN
	X = aO
	aV = aP
	Y = aQ
	Z = aR
	C = aS
	ah = bx
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto k
	}
	ab = aT
	u = aU
	i = aV
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	aZ = ab
	a0 = u
	a1 = Y
n:
	ac = aZ
	a2 = a0
	a3 = X
	p = a1
	a4 = Z
	I = ah
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto p
	}
	v = a2
	D = a3
	w = a4
q:
	cr = m.G1
	if w != 0 {
		goto r
	}
	a6 = 1
s:
	if a6 != 0 {
		goto t
	}
	F = w
u:
	cw = m.G1
	if cw == 0 {
		goto v
	}
	ad = v
	y = I
w:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(J == 1) != 0 {
		goto x
	}
	G = ad
y:
	cA = m.G1
	if G != 0 {
		goto z
	}
	bc = 1
A:
	if bc == 0 {
		c = G
		bf = F
		bz = y
		goto B
	}
	bd = G
	be = F
	by = y
C:
	cB = m.G1
	if cB == 0 {
		goto D
	}
	c = bd
	bf = be
	bz = by
B:
	cC = m.G1
	if cC == 0 {
		goto E
	}
	bm = c
	bn = D
	bo = p
	bp = bf
	bA = bz
F:
	cI = m.G1
	if cI == 0 {
		goto G
	}
	bq = bo
H:
	br = bm
	bs = bn
	H = bq
	bt = bp
	bB = bA
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
a:
	m.StepsLeft = b
	return
d:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 56
	bH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cV = *(*int64)(unsafe.Add(a, uint32(d)+44))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bI
	q = bT
	l = bJ
	aj = bK
	ak = bL
	al = bM
	am = bN
	an = bO
	ao = bP
	ap = bQ
	aq = bR
	bx = cV
	ar = bS
	goto e
b:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bw
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = bC
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = W
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 56
	m.StepsLeft = b
	return
f:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	J = b0
	goto g
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if b2 != 0 {
		goto a
	}
	as = q * 12
	K = l + 32
	at = as + K
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	av = b3 + au*56
	b4 = *(*int32)(unsafe.Add(a, uint32(av-48)))
	b5 = *(*int32)(unsafe.Add(a, uint32(av-52)))
	r = b4 - b5 + 1
	L = q
	N = l + as + 40
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 0
	if L <= aw {
		t = -1
		S = aw
		goto L
	}
	ax = L - 1
	ay = N - 12
	s = *(*int32)(unsafe.Add(a, uint32(N-16)))
	if s == 0 {
		L = ax
		N = ay
		goto K
	}
	z = 0
	if s <= z {
		o = z
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 0
	if s != 1 {
		goto M
	}
	R = z
	aE = aA
N:
	aF = az + aE*56
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = ca - cb + 1
	if aG < R {
		goto O
	}
	aH = aG
P:
	o = aH
c:
	cc = base.B2i32(o < r)
	if o < r {
		goto Q
	}
	aI = ax
R:
	if o < r {
		goto S
	}
	aJ = o
T:
	t = aI
	S = aJ
L:
	cd = base.B2i32(t < 0)
	if t < 0 {
		goto U
	}
	B = t
V:
	aK = K + B*12
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ce != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+28))
	U = B + 1
	cf = base.B2i32(T <= U)
	if T <= U {
		goto a
	}
	if t < 0 {
		goto W
	}
	aL = S
X:
	aM = cf
	aN = B
	aO = S
	h = aK
	aP = cd
	aQ = T
	aR = r
	V = aL
	aS = U
	W = K
	goto i
M:
	O = z
	n = az + 60
	aB = aA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(n-52)))
	b7 = *(*int32)(unsafe.Add(a, uint32(n-56)))
	aC = b6 - b7 + 1
	if aC < O {
		goto Z
	}
	P = aC
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = b8 - b9 + 1
	if aD < P {
		goto ab
	}
	A = aD
ac:
	Q = aB + 2
	if s&2147483646 != Q {
		O = A
		n = n + 112
		aB = Q
		goto Y
	}
	if s&1 == 0 {
		o = A
		goto c
	}
	R = A
	aE = Q
	goto N
Z:
	P = O
	goto aa
ab:
	A = P
	goto ac
O:
	aH = R
	goto P
Q:
	aI = -1
	goto R
S:
	aJ = 0
	goto T
U:
	B = q
	goto V
W:
	aL = r
	goto X
k:
	aa = W + C*12
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ch != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = base.B2i32(aW <= 0)
	u = aW
	i = aa
	goto l
m:
	if ab != 0 {
		br = u
		bs = X
		H = Y
		bt = Z
		bB = ah
		goto I
	}
	aX = 56
	aY = u * aX
	aZ = u + 1
	a0 = aY
	a1 = aY - aX
	goto n
p:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = p + ck
	cl = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	cm = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if V < cl-cm+1 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cp = *(*int32)(unsafe.Add(a, _consts[5]))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = cq
	D = co
	w = cp
	goto q
r:
	a6 = cr
	goto s
t:
	cs = m.G1
	a7 = 0
	if base.B2i32(cs == a7)|base.B2i32(J == a7) != 0 {
		goto ad
	}
	E = w
ae:
	cv = m.G1
	if E != 0 {
		goto af
	}
	a8 = 1
ag:
	if a8 == 0 {
		bd = v
		be = E
		by = I
		goto C
	}
	F = E
	goto u
ad:
	m.StepsLeft = b - 1
	ct = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		bu = v
		bv = w
		bC = I
		bw = 0
		goto b
	}
	E = ct
	goto ae
af:
	a8 = cv
	goto ag
v:
	a9 = 56
	ba = v*a9 + a9
	ad = ba
	y = base.I64_extend_i32_u(ba)
	goto w
x:
	m.StepsLeft = b - 1
	cy = Fn2254(m, D, y)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cz = m.G1
	if cz == bb {
		bu = ad
		bv = F
		bC = y
		bw = bb
		goto b
	}
	G = cy
	goto y
z:
	bc = cA
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 7
	goto a
E:
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = cD * 56
	bh = 0
	bi = base.B2i32(bg == bh)
	if bi == bh {
		goto ah
	}
	ae = bi
ai:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	cE = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g = p + cF
	cW = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c1
	ai = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	cG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cG + x
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cH - x
	bk = p - 56
	af = ac - x
	bl = base.B2i32(uint32(x) < uint32(af))
	if uint32(x) < uint32(af) {
		ac = af
		a2 = bl
		a3 = g
		p = bk
		a4 = ae
		I = ai
		goto o
	}
	bm = bl
	bn = g
	bo = bk
	bp = ae
	bA = ai
	goto F
ah:
	bj = c + 56
	base.MemoryCopy(m, bj, c, bg)
	ae = bj
	goto ai
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bq = cJ
	goto H
J:
	ag = C + 1
	cL = base.B2i32(ag < H)
	if ag < H {
		aT = cL
		aU = br
		X = bs
		aV = i
		Y = H
		Z = bt
		C = ag
		ah = bB
		goto j
	}
	goto a
	goto a
}
func Fn3991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b3, b4, b5, b6, b7, i, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, J, aj, b, be, ao, q, K, bf, L, bg, r, s int32
	var t, cl, cm, cn, co, cp, cq, cr, u, cs, ct, bh, bi, g, f, ak int32
	var cu, cv, bj, cw, al, cx, ap, bk, bl, aq, ar, as, cy, bm, cz, cA int32
	var bn, bo, bp, cB, bq, br, bs, d, j, aP, e, cC, bt, am, h, cD int32
	var bu, cE, cF, bv, cG, aQ, cH, at, cI, au, aR, bw, cJ, bx, av, v int32
	var o, l, p, cK, by, bz, bA, aS, aw, cL, cM, cN, aT, cO, ax, w int32
	var cP, cQ, bB, bC, cR, cS, cT, aU, cU, P, cV, cW, ay, cX, az, an int32
	var Q, N, cY, bD, cZ, c0, c1, bE, aV, aW, aX, aA, aY, aZ, a0, c2 int32
	var bF, bG, bH, O, R, S, T, U, V, W, X, c3, c4, c5, bI, bJ int32
	var bK, bL, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, c6, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, c7, c8, c9, bM, a1, a2, a3 int32
	var a4, a5, a6, aM, a7, a8, a9, da, db, aN, dc, dd, de, bN, bO, bP int32
	var bQ, bR, ba, bS, bT, bU, bV, bW, df, bX, dg, dh, di, dj, dk, bY int32
	var dl, dm, bb, bZ, dn, do, dp, dq, dr, ds, dt, b0, du, dv, aO, dw int32
	var bc, bd, dx, b1, dy, dz, dA, dB, dC, dD, dE, dF, b2, dG, dH, dI int32
	var dJ, dK, x, y, z, A, B, C, D, E, F, G, H, I, dL, dM int32
	var dN, dO, dP, dQ, k, dR, dS, dT int32
	n = 0
	b3 = m.G1
	if b3 == 2 {
		goto g
	}
	J = l0
	aj = l1
	b = l2
	be = n
	ao = n
	q = n
	K = n
	bf = n
	L = n
	bg = n
	r = n
	s = n
	t = n
h:
	cl = m.G1
	if cl == 2 {
		goto i
	}
	u = n
j:
	cs = m.G1
	if cs == 0 {
		goto k
	}
	g = be
	f = bf
	ak = bg
l:
	cu = m.G1
	if cu == 0 {
		goto m
	}
	aq = J
	ar = aj
	as = ao
n:
	cy = m.G1
	bm = 0
	if base.B2i32(cy == bm)|base.B2i32(u == bm) != 0 {
		goto o
	}
p:
	cA = m.G1
	if cA == 0 {
		aB = aq
		aC = ar
		aD = g
		aE = as
		aF = q
		aG = K
		aH = f
		aI = L
		aJ = r
		aK = s
		aL = t
		goto c
	}
	bn = aq
	bo = ar
	bp = as
q:
	cB = m.G1
	if cB != 0 {
		goto r
	}
	bq = int32(uint32(g) >> 15)
	br = bq
	bs = bq & 127
s:
	d = bn
	j = bo
	aP = br
	e = bs
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	am = aP
	h = L
v:
	cD = m.G1
	if am != 0 {
		goto w
	}
	bu = 1
x:
	if bu != 0 {
		goto y
	}
	at = g
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	av = am
	v = q
	o = r
	l = s
	p = t
B:
	cK = m.G1
	if cK == 0 {
		goto C
	}
	aw = av
D:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(u == 2) != 0 {
		goto E
	}
	aT = at
F:
	cO = m.G1
	if cO == 0 {
		O = aT
		R = aw
		S = v
		T = e
		U = f
		V = o
		W = l
		X = p
		goto d
	}
	ax = aT
	w = aw
G:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto H
	}
	bB = base.B2i32(h <= l)
I:
	if bB != 0 {
		goto J
	}
	bC = 1
K:
	if bC != 0 {
		goto L
	}
	P = ax
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	an = P
	Q = v
	N = f
O:
	cY = m.G1
	if an != 0 {
		goto P
	}
	bD = 1
Q:
	if bD != 0 {
		goto R
	}
S:
	c1 = m.G1
	if c1 == 0 {
		goto T
	}
	bF = an
	bG = w
	bH = e
U:
	O = bF
	R = bG
	S = Q
	T = bH
	U = N
	V = o
	W = l
	X = p
d:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(u == 5) != 0 {
		goto V
	}
W:
	c5 = m.G1
	if c5 == 0 {
		goto X
	}
	bL = d
Y:
	aB = bL
	aC = j
	aD = O
	aE = R
	aF = S
	aG = T
	aH = U
	aI = h
	aJ = V
	aK = W
	aL = X
c:
	c6 = m.G1
	if c6 == 0 {
		goto Z
	}
	Y = aB
	Z = aC
	aa = aD
	ab = aE
	ac = aF
	ad = aG
	ae = aH
	af = aI
	ag = aJ
	ah = aK
	ai = aL
b:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(u == 6) != 0 {
		goto aa
	}
ab:
	c9 = m.G1
	if c9 == 0 {
		goto ac
	}
	bM = Y
	a1 = Z
	a2 = aa
	a3 = ab
	a4 = ac
	a5 = ad
	a6 = ae
	aM = af
	a7 = ag
	a8 = ah
	a9 = ai
ad:
	da = m.G1
	if da == 0 {
		goto ae
	}
	aN = bM
af:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(u == 7) != 0 {
		goto ag
	}
ah:
	de = m.G1
	if de == 0 {
		goto ai
	}
	bN = aN
	bO = a1
	bP = a2
	bQ = a3
	bR = a4
	ba = a5
	bS = a6
	bT = aM
	bU = a7
	bV = a8
	bW = a9
aj:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(u == 8) != 0 {
		goto ak
	}
al:
	dK = m.G1
	if dK == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 52
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = b8
	aj = ck
	b = b9
	be = ca
	ao = cb
	q = cc
	K = cd
	bf = ce
	L = cf
	bg = cg
	r = ch
	s = ci
	t = cj
	goto h
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = I
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = H
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 52
	m.StepsLeft = c
	return 0
i:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	u = cr
	goto j
k:
	ct = m.G0
	bh = ct - 16
	m.G0 = bh
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	g = bi
	f = bi & 8192
	ak = bh
	goto l
m:
	if f == 0 {
		goto an
	}
	if J != 0 {
		bn = J
		bo = aj
		bp = ao
		goto q
	}
	al = ao
ao:
	cx = base.B2i32(b == 0)
	if b == 0 {
		Y = cx
		Z = aj
		aa = g
		ab = al
		ac = q
		ad = K
		ae = f
		af = L
		ag = r
		ah = s
		ai = t
		goto b
	}
	ap = g & 2048
	bk = ap | b&3
	if bk != 0 {
		Y = bk
		Z = ap
		aa = g
		ab = al
		ac = q
		ad = K
		ae = f
		af = L
		ag = r
		ah = s
		ai = t
		goto b
	}
	bl = base.B2i32(g&16415 != 16389)
	if g&16415 != 16389 {
		aB = bl
		aC = ap
		aD = g
		aE = al
		aF = q
		aG = K
		aH = f
		aI = L
		aJ = r
		aK = s
		aL = t
		goto c
	}
	aq = bl
	ar = ap
	as = al
	goto n
an:
	cv = base.B2i32(J == 0)
	if J == 0 {
		al = cv
		goto ao
	}
	bj = b + 12
	cw = *(*int32)(unsafe.Add(a, uint32(bj)))
	d = J
	j = aj
	aP = bj
	e = cw
	goto t
o:
	m.StepsLeft = c - 1
	Fn9517(m, b)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		x = aq
		y = ar
		z = g
		A = as
		B = q
		C = K
		D = f
		E = L
		F = r
		G = s
		H = t
		I = 0
		goto a
	}
	goto p
r:
	br = bp
	bs = K
	goto s
u:
	bt = d + e
	if 536870911-d < e {
		bM = d
		a1 = j
		a2 = g
		a3 = aP
		a4 = q
		a5 = e
		a6 = f
		aM = bt
		a7 = r
		a8 = s
		a9 = t
		goto ad
	}
	am = g & 4096
	h = bt
	goto v
w:
	bu = cD
	goto x
y:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(u == 1) != 0 {
		goto ap
	}
	aQ = g
aq:
	cH = m.G1
	if cH == 0 {
		O = aQ
		R = am
		S = q
		T = e
		U = f
		V = r
		W = s
		X = t
		goto d
	}
	at = aQ
	goto z
ap:
	m.StepsLeft = c - 1
	cF = Fn3992(m, b, d)
	a = m.M
	c = m.StepsLeft
	bv = 1
	cG = m.G1
	if cG == bv {
		x = d
		y = j
		z = g
		A = am
		B = q
		C = e
		D = f
		E = h
		F = r
		G = s
		H = t
		I = bv
		goto a
	}
	aQ = cF
	goto aq
A:
	au = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(au)))
	bw = aR & 8192
	if bw != 0 {
		goto ar
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(au+12)))
	bx = cJ
as:
	av = base.B2i32(au == 0)
	v = au
	o = aR
	l = bx
	p = bw
	goto B
ar:
	bx = int32(uint32(aR)>>15) & 127
	goto as
C:
	if av != 0 {
		aS = av
		goto e
	}
	by = v&3 | o&2048
	if by != 0 {
		aS = by
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bA = base.B2i32(bz == 1)
	if bz == 1 {
		ax = at
		w = bA
		goto G
	}
	aS = bA
e:
	aw = aS
	goto D
E:
	m.StepsLeft = c - 1
	cM = Fn3992(m, b, d)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		x = d
		y = j
		z = at
		A = aw
		B = v
		C = e
		D = f
		E = h
		F = o
		G = l
		H = p
		I = 2
		goto a
	}
	aT = cM
	goto F
H:
	bB = w
	goto I
J:
	bC = cP
	goto K
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(u == 3) != 0 {
		goto at
	}
	aU = ax
au:
	cU = m.G1
	if cU == 0 {
		O = aU
		R = w
		S = v
		T = e
		U = f
		V = o
		W = l
		X = p
		goto d
	}
	P = aU
	goto M
at:
	m.StepsLeft = c - 1
	cS = Fn3992(m, b, d)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		x = d
		y = j
		z = ax
		A = w
		B = v
		C = e
		D = f
		E = h
		F = o
		G = l
		H = p
		I = 3
		goto a
	}
	aU = cS
	goto au
N:
	if f != 0 {
		goto av
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ay = cW
aw:
	if p != 0 {
		goto ax
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v+20)))
	az = cX
ay:
	if b == 0 {
		Y = d
		Z = j
		aa = P
		ab = w
		ac = az
		ad = e
		ae = ay
		af = h
		ag = o
		ah = l
		ai = p
		goto b
	}
	if b&3|P&2048 != 0 {
		Y = d
		Z = j
		aa = P
		ab = w
		ac = az
		ad = e
		ae = ay
		af = h
		ag = o
		ah = l
		ai = p
		goto b
	}
	an = base.B2i32(P&16415 != 16389)
	Q = az
	N = ay
	goto O
av:
	ay = b + 12
	goto aw
ax:
	az = v + 12
	goto ay
P:
	bD = cY
	goto Q
R:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(u == 4) != 0 {
		goto az
	}
aA:
	goto S
az:
	m.StepsLeft = c - 1
	Fn9517(m, b)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		x = d
		y = j
		z = an
		A = w
		B = Q
		C = e
		D = N
		E = h
		F = o
		G = l
		H = p
		I = 4
		goto a
	}
	goto aA
T:
	if d <= (N-Q)>>2 {
		goto aB
	}
	if 1073741824 <= uint32(e) {
		bN = d
		bO = j
		bP = an
		bQ = w
		bR = Q
		ba = e
		bS = N
		bT = h
		bU = o
		bV = l
		bW = p
		goto aj
	}
	bE = l - h
	aV = bE >> 4
	aW = 2
	aX = Q + d<<(uint(aW)%32) + (bE-aV)<<(uint(aW)%32)
	aA = e << (uint(aW) % 32)
	if aA == 0 {
		aY = aX
		aZ = aV
		a0 = aA
		goto f
	}
	base.MemoryCopy(m, aX, N, aA)
	aY = aX
	aZ = aV
	a0 = aA
f:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aY - d<<2
	c2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bF = c2
	bG = aZ
	bH = a0
	goto U
aB:
	aY = N
	aZ = w
	a0 = e
	goto f
V:
	m.StepsLeft = c - 1
	Fn3968(m, b, 0, d, j, O)
	a = m.M
	c = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		x = d
		y = j
		z = O
		A = R
		B = S
		C = T
		D = U
		E = h
		F = V
		G = W
		H = X
		I = 5
		goto a
	}
	goto W
X:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if bI&8192 == 0 {
		bK = b + 12
		*(*int32)(unsafe.Add(a, uint32(bK))) = h
		bL = bK
		goto Y
	}
	bJ = bI&-4161537 | h<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	aB = bJ
	aC = j
	aD = O
	aE = R
	aF = S
	aG = T
	aH = U
	aI = h
	aJ = V
	aK = W
	aL = X
	goto c
Z:
	m.G0 = ak + 16
	m.StepsLeft = c
	return b
aa:
	m.StepsLeft = c - 1
	Fn5180(m, b)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		x = Y
		y = Z
		z = aa
		A = ab
		B = ac
		C = ad
		D = ae
		E = af
		F = ag
		G = ah
		H = ai
		I = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM
	db = *(*int32)(unsafe.Add(a, _consts[16]))
	aN = db
	goto af
ag:
	m.StepsLeft = c - 1
	Fn5036(m, aN, 25252479, ak)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		x = aN
		y = a1
		z = a2
		A = a3
		B = a4
		C = a5
		D = a6
		E = aM
		F = a7
		G = a8
		H = a9
		I = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bX = 0
	dg = m.G1
	if dg == 2 {
		goto aC
	}
	bb = 4
	bZ = bX
aD:
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	b0 = bX
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
	bc = bb
	bd = bZ
aH:
	dx = m.G1
	b1 = 0
	if base.B2i32(dx == b1)|base.B2i32(b0 == b1) != 0 {
		goto aI
	}
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
aL:
	dJ = m.G1
	if dJ == 1 {
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = ba
		D = bS
		E = bT
		F = bU
		G = bV
		H = bW
		I = 8
		goto a
	}
	goto al
aC:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(bY)))
	dm = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bb = dl
	bZ = dm
	goto aD
aM:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bc
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bd
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	goto aL
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	b0 = dt
	goto aF
aG:
	dv = m.G0
	aO = dv - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO))) = bb
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ba
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = dw
	bd = aO
	goto aH
aI:
	m.StepsLeft = c - 1
	Fn5036(m, bc, 25349837, bd)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto aM
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4033(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, aJ, aK, aL, aM, aN, u, aO, aP, aQ, aR, aS, aT, b, E, ad int32
	var A, h, i, aU, aV, aW, aX, aY, aZ, a0, g, a1, ap, a2, a3, d int32
	var a4, B, a5, ae, af, F, G, a6, aq, a7, ar, a8, a9, H, ba, r int32
	var bb, as, bc, bd, I, be, at, bf, bg, J, K, au, av, bh, ag, aw int32
	var ax, bi, bj, ah, ay, L, ai, s, f, bk, bl, bm, az, aA, N, O int32
	var bn, bo, bp, bq, aB, br, aC, aD, aj, bs, P, bt, j, C, bu, bv int32
	var bw, Q, bx, by, bz, bA, aE, R, bB, bC, bD, v, ak, al, w, bE int32
	var bF, bG, e, bH, bI, S, aF, bJ, aG, bK, D, bL, aH, bM, aI, bN int32
	var t, x, am, an, ao, bO, bP, T, U, V, W, X, bQ, Y, Z, aa int32
	var ab, ac, bR, bS, bT, k, l, n, o, p, q, bU, bV, bW, bX, bY int32
	var bZ, y, b0, b1, b2 int32
	z = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	b = l0
	E = l1
	ad = z
	A = z
	h = z
	i = z
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	g = z
k:
	a1 = m.G1
	ap = 0
	if base.B2i32(a1 == ap)|base.B2i32(g == ap) != 0 {
		goto l
	}
	d = E
m:
	a4 = m.G1
	if a4 != 0 {
		goto n
	}
	B = base.B2i32(b == 0)
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	F = B
	G = A
q:
	a6 = m.G1
	if F != 0 {
		goto r
	}
	aq = 1
s:
	if aq != 0 {
		goto t
	}
u:
	a9 = m.G1
	if a9 != 0 {
		goto v
	}
	H = base.B2i32(b == d)
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	L = H
	ai = G
	s = h
	f = i
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	N = L
	O = ai
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	aD = N
	aj = O
E:
	bs = m.G1
	if bs != 0 {
		goto F
	}
	P = base.B2i32(f == 0)
G:
	bt = m.G1
	if bt == 0 {
		goto H
	}
	j = P
	C = aj
I:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	Q = s
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	R = d
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	v = R
	ak = j
	al = C
	w = Q
Q:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	e = ak
S:
	bH = m.G1
	if bH == 0 {
		goto T
	}
	am = v
	an = al
	ao = w
U:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	T = am
	U = e
	V = an
	W = ao
	X = f
b:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
	Y = T
	Z = U
	aa = V
	ab = W
	ac = X
c:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 7) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b = aO
	E = aT
	ad = aP
	A = aQ
	h = aR
	i = aS
	goto i
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	m.StepsLeft = c
	return 0
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = a0
	goto k
l:
	m.StepsLeft = c - 1
	a2 = Fn7622(m, E, 7, 25170098, 3361)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		k = E
		l = ad
		n = A
		o = h
		p = i
		q = 0
		goto a
	}
	d = a2
	goto m
n:
	B = ad
	goto o
p:
	if B != 0 {
		Y = d
		Z = B
		aa = A
		ab = h
		ac = i
		goto c
	}
	if b&3 != 0 {
		Y = d
		Z = B
		aa = A
		ab = h
		ac = i
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = ae & 2048
	if af != 0 {
		Y = d
		Z = ae
		aa = af
		ab = h
		ac = i
		goto c
	}
	F = base.B2i32(ae&16415 != 16389)
	G = af
	goto q
r:
	aq = a6
	goto s
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
ac:
	goto u
ab:
	m.StepsLeft = c - 1
	Fn9517(m, b)
	a = m.M
	c = m.StepsLeft
	ar = 1
	a8 = m.G1
	if a8 == ar {
		k = d
		l = F
		n = G
		o = h
		p = i
		q = ar
		goto a
	}
	goto ac
v:
	H = F
	goto w
x:
	if H != 0 {
		T = d
		U = H
		V = G
		W = h
		X = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r&12288 == 0 {
		goto ad
	}
	if r&4096 == 0 {
		K = r
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if I == 0 {
		J = r
		goto d
	}
	if I&3 != 0 {
		J = r
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if be&8 != 0 {
		J = r
		goto d
	}
	at = I + 16
	bf = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bf - 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	J = bg
d:
	K = J & -4097
f:
	au = 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = K&-4169729 | au
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av&au != 0 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ag = bh
af:
	if K&31 == 26 {
		ah = 0
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ax = 66584576
	if aw&ax != ax {
		goto ag
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi+16))))
	ah = bj - 12
g:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	L = base.B2i32(int32(uint32(ah)>>2) < ag)
	ai = ag
	s = ay
	f = ay & 8192
	goto y
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if r&16777216 != 0 {
		goto ah
	}
	as = 16
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(as+b)))
	m.StepsLeft = c - 1
	Fn5800(m, bb, bc<<2)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	K = bd
	goto f
ah:
	as = 12
	goto ai
ae:
	ag = int32(uint32(av)>>15) & 127
	goto af
ag:
	ah = int32(uint32(aw)>>17) & 508
	goto g
z:
	if L != 0 {
		aD = L
		aj = ai
		goto E
	}
	if f != 0 {
		goto aj
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(d+20)))
	az = bl
	aA = bm
ak:
	N = aA
	O = az
	goto A
aj:
	az = int32(uint32(s)>>15) & 127
	aA = d + 12
	goto ak
B:
	m.StepsLeft = c - 1
	Fn3968(m, b, 0, O, N, b)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		k = d
		l = N
		n = O
		o = s
		p = f
		q = 2
		goto a
	}
	goto C
D:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB&8192 != 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aC = br
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = bq&-4161537 | aC<<15
	m.StepsLeft = c
	return b
al:
	aC = int32(uint32(aB)>>15) & 127
	goto am
F:
	P = aD
	goto G
H:
	if P != 0 {
		v = d
		ak = P
		al = aj
		w = s
		goto Q
	}
	j = int32(uint32(s)>>15) & 127
	C = b + 20
	goto I
J:
	m.StepsLeft = c - 1
	bv = Fn5699(m, j, 4)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		k = d
		l = j
		n = C
		o = s
		p = f
		q = 3
		goto a
	}
	Q = bv
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = by & -4169729
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bz&32 != 0 {
		goto an
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aE = bA
ao:
	R = aE
	goto M
an:
	aE = d + 12
	goto ao
N:
	m.StepsLeft = c - 1
	Fn3968(m, b, 0, j, R, b)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = R
		l = j
		n = C
		o = Q
		p = f
		q = 4
		goto a
	}
	goto O
P:
	m.StepsLeft = c
	return b
R:
	m.StepsLeft = c - 1
	bF = Fn3990(m, v)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		k = v
		l = ak
		n = al
		o = w
		p = f
		q = 5
		goto a
	}
	e = bF
	goto S
T:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	S = bI & -4169729
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	aF = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(v+aF)))
	*(*int32)(unsafe.Add(a, uint32(b+aF))) = bJ
	aG = 12
	bK = *(*int32)(unsafe.Add(a, uint32(v+aG)))
	*(*int32)(unsafe.Add(a, uint32(b+aG))) = bK
	D = e & 3
	if e == 0 {
		t = S
		x = w
		goto e
	}
	if D != 0 {
		t = S
		x = w
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bL&8 != 0 {
		t = S
		x = w
		goto e
	}
	aH = e + 16
	bM = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bM + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	t = bN
	x = aI
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = t | 4096
	if e == 0 {
		T = D
		U = e
		V = t
		W = x
		X = f
		goto b
	}
	if D != 0 {
		T = D
		U = e
		V = t
		W = x
		X = f
		goto b
	}
	am = D
	an = t
	ao = x
	goto U
V:
	m.StepsLeft = c - 1
	Fn5606(m, b, e)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		k = am
		l = e
		n = an
		o = ao
		p = f
		q = 6
		goto a
	}
	goto W
X:
	m.StepsLeft = c
	return b
Y:
	m.StepsLeft = c - 1
	Fn5180(m, b)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		k = Y
		l = Z
		n = aa
		o = ab
		p = ac
		q = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bl, bm, bn, bo, bp, l, bq, br, bs, bt, bu, bv, bw, e, c int32
	var v, aM, O, w, aN, bx, by, bz, bA, bB, bC, bD, x, bE, bF, aO int32
	var P, d, bG, aP, n, bH, aQ, bI, bJ, aR, ap, Q, y, r, R, aS int32
	var bK, aq, o, bL, bM, z, aT, ar, as, S, bN, aU, bO, bP, bQ, aV int32
	var A, T, f, h, bR, at, au, bS, av, aw, B, U, C, D, bT, V int32
	var bU, bV, bW, aW, bX, aX, E, bY, bZ, aY, aZ, W, ax, b0, ay, az int32
	var a0, a1, aA, aB, aC, aD, b1, b2, b3, g, b4, a2, a3, b5, b6, aE int32
	var a4, s, aF, p, X, a5, a6, a7, b7, aG, b8, Y, Z, aH, aI, b9 int32
	var a8, aa, ab, ac, F, ca, cb, a9, G, t, H, ad, ae, af, I, cc int32
	var cd, ce, ba, J, bb, aJ, u, cf, K, ag, cg, ch, bc, aK, bd, L int32
	var N, be, bf, bg, aL, ci, bh, bi, bj, bk, i, j, cj, ah, ai, aj int32
	var ak, al, am, an, ao, ck, cl, cm, cn, co, cp, q, cq, cr, cs int32
	k = 0
	bl = m.G1
	if bl == 2 {
		goto j
	}
	e = l0
	c = l1
	v = k
	aM = k
	O = k
	w = k
	aN = k
k:
	bx = m.G1
	if bx == 2 {
		goto l
	}
	x = k
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	P = aM
	d = aN
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	Q = v
	y = P
	r = O
	R = w
	aS = k
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	ar = Q
	as = y
	S = R
s:
	bN = m.G1
	aU = 0
	if base.B2i32(bN == aU)|base.B2i32(x == aU) != 0 {
		goto t
	}
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	aV = r
w:
	A = ar
	T = as
	f = aV
	h = S
e:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	B = A
	U = T
	C = f
	D = h
c:
	bT = m.G1
	if bT != 0 {
		goto y
	}
	V = base.B2i32(c&1 == 0)
z:
	bU = m.G1
	if V|bU != 0 {
		goto A
	}
	E = c >> 1
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	aY = E
	aZ = V
	W = C
	ax = D
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	a0 = aY
	a1 = aZ
F:
	aA = a0
	aB = a1
	aC = W
	aD = ax
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(x == 2) != 0 {
		goto H
	}
	g = aA
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	Y = g
	Z = aB
	aH = aC
	aI = aD
f:
	b9 = m.G1
	if b9 != 0 {
		goto K
	}
	a8 = Y - int32(uint32(base.I32_clz(Z))>>3)
L:
	aa = Z
	ab = aH
	ac = aI
	F = a8
g:
	ca = m.G1
	if ca == 0 {
		goto M
	}
	G = e
	t = c
	H = F
	ad = aa
	ae = ab
	af = ac
	I = d
d:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(x == 3) != 0 {
		goto N
	}
	ba = H
O:
	J = G
	bb = t
	aJ = ba
	u = I
P:
	cf = m.G1
	if cf != 0 {
		goto Q
	}
	K = int32(uint32(aJ) >> 5)
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag&16384 == 0 {
		goto R
	}
	if uint32(K) < uint32(int32(uint32(ag)>>15)&511) {
		goto S
	}
T:
	if ag&8192 != 0 {
		goto U
	}
	bc = 3
V:
	i = u
	j = bc
a:
	cj = m.G1
	if cj == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 28
	bp = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bq
	c = bw
	v = br
	aM = bs
	O = bt
	w = bu
	aN = bv
	goto k
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ao
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = an
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 28
	m.StepsLeft = b
	return 0
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	x = bD
	goto m
n:
	bF = m.G0
	aO = bF - 16
	m.G0 = aO
	P = base.B2i32(c == 0)
	d = aO
	goto o
p:
	if P != 0 {
		B = v
		U = P
		C = O
		D = w
		goto c
	}
	aP = c & 3
	if aP != 0 {
		B = v
		U = aP
		C = O
		D = w
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = base.B2i32(n&31 != 10)
	if n&31 != 10 {
		B = v
		U = bH
		C = n
		D = w
		goto c
	}
	if n&8192 == 0 {
		i = d
		j = 1
		goto a
	}
	aQ = n & 16384
	if aQ != 0 {
		goto X
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aR = bI
	ap = bJ
Y:
	Q = aR
	y = ap
	r = n
	R = base.B2i32(ap == 0)
	aS = aQ
	goto q
X:
	aR = c + 12
	ap = int32(uint32(n)>>15) & 511
	goto Y
r:
	if R != 0 {
		A = Q
		T = y
		f = r
		h = R
		goto e
	}
	aq = y<<2 + Q - 4
	o = y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 1 {
		goto aa
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bL == 0 {
		aq = aq - 4
		o = o - 1
		goto Z
	}
aa:
	if aS == 0 {
		goto ab
	}
	z = int32(uint32(r)>>15) & 511
ac:
	aT = base.B2i32(uint32(z) <= uint32(o))
	if uint32(z) <= uint32(o) {
		A = z
		T = aT
		f = r
		h = o
		goto e
	}
	ar = z
	as = aT
	S = o
	goto s
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	z = bM
	goto ac
t:
	m.StepsLeft = b - 1
	Fn4185(m, c, S)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		ah = e
		ai = c
		aj = ar
		ak = as
		al = r
		am = S
		an = d
		ao = 0
		goto b
	}
	goto u
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = bQ
	goto w
x:
	if f&16384 == 0 {
		goto ad
	}
	aw = f & 16744448
	if aw != 0 {
		aY = A
		aZ = aw
		W = f
		ax = h
		goto D
	}
	G = e
	t = c
	H = A
	ad = aw
	ae = f
	af = h
	I = d
	goto d
ad:
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if at == 0 {
		G = e
		t = c
		H = at
		ad = T
		ae = f
		af = h
		I = d
		goto d
	}
	au = at << 2
	bS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = *(*int32)(unsafe.Add(a, uint32(au+bS-4)))
	if av == 0 {
		aA = au
		aB = av
		aC = f
		aD = h
		goto G
	}
	Y = au
	Z = av
	aH = f
	aI = h
	goto f
y:
	V = U
	goto z
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(x == 1) != 0 {
		goto ae
	}
	aX = B
af:
	E = aX
	goto B
ae:
	m.StepsLeft = b - 1
	bW = Fn7407(m, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bX = m.G1
	if bX == aW {
		ah = e
		ai = c
		aj = B
		ak = V
		al = C
		am = D
		an = d
		ao = aW
		goto b
	}
	aX = bW
	goto af
C:
	bZ = base.B2i32(0 <= E)
	if 0 <= E {
		J = e
		bb = bZ
		aJ = E
		u = d
		goto P
	}
	i = d
	j = 1
	goto a
E:
	ay = int32(uint32(W)>>13) & 2044
	az = *(*int32)(unsafe.Add(a, uint32(ay+c+8)))
	if az != 0 {
		Y = ay
		Z = az
		aH = W
		aI = ax
		goto f
	}
	a0 = ay
	a1 = az
	goto F
H:
	m.StepsLeft = b - 1
	b2 = Fn7627(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ah = e
		ai = c
		aj = aA
		ak = aB
		al = aC
		am = aD
		an = d
		ao = 2
		goto b
	}
	g = b2
	goto I
J:
	if g&1 != 0 {
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a3&16384 == 0 {
		goto ah
	}
	aE = g + 12
	a4 = int32(uint32(a3)>>15) & 511
ai:
	s = aE
	aF = a4<<2 + aE
aj:
	p = aF
	X = s - aF
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(s) {
		aG = X
		goto al
	}
	a5 = 4
	a6 = X + a5
	a7 = p - a5
	b7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if b7 == 0 {
		p = a7
		X = a6
		goto ak
	}
	aG = a6
al:
	if p == s {
		aa = p
		ab = s
		ac = aG
		F = 0
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p-4)))
	aa = p
	ab = s
	ac = aG
	F = 0 - (X + int32(uint32(base.I32_clz(b8))>>3))
	goto g
ag:
	a2 = g >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g>>1 ^ a2 - a2
	s = d + 12
	aF = d + 16
	goto aj
ah:
	b5 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aE = b5
	a4 = b6
	goto ai
K:
	a8 = Y
	goto L
M:
	if uint32(F) < 5 {
		G = e
		t = c
		H = F
		ad = aa
		ae = ab
		af = ac
		I = d
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cb&32 != 0 {
		goto am
	}
	a9 = 3
an:
	i = d
	j = a9
	goto a
am:
	a9 = 1
	goto an
N:
	m.StepsLeft = b - 1
	cd = Fn4226(m, t, 25248703)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		ah = G
		ai = t
		aj = H
		ak = ad
		al = ae
		am = af
		an = I
		ao = 3
		goto b
	}
	ba = cd
	goto O
Q:
	bk = bb
ao:
	i = u
	j = bk
	goto a
h:
	bd = 1
	L = bd << (uint(aJ) % 32)
	N = *(*int32)(unsafe.Add(a, uint32(aK+K<<2)))
	if L&N != 0 {
		goto ap
	}
	be = bd
aq:
	if ag&8192 != 0 {
		i = u
		j = be
		goto a
	}
	if N&(L-1) == 0 {
		goto ar
	}
	if L&N != 0 {
		goto as
	}
	bf = 3
at:
	i = u
	j = bf
	goto a
S:
	aK = J + 12
	goto h
R:
	cg = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if uint32(cg) <= uint32(K) {
		goto T
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J+16)))
	aK = ch
	goto h
U:
	bc = 1
	goto V
ap:
	be = 3
	goto aq
i:
	if L&N != 0 {
		goto au
	}
	bj = 1
av:
	bk = bj
	goto ao
aw:
	bg = K
	aL = aK
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ci == 0 {
		goto ay
	}
	if L&N != 0 {
		goto az
	}
	bi = 3
aA:
	i = u
	j = bi
	goto a
ar:
	if K == 0 {
		goto i
	}
	goto aw
as:
	bf = 1
	goto at
ay:
	bh = bg - 1
	if bh != 0 {
		bg = bh
		aL = aL + 4
		goto ax
	}
	goto i
az:
	bi = 1
	goto aA
au:
	bj = 3
	goto av
W:
	m.G0 = i + 16
	m.StepsLeft = b
	return j
}
func Fn4411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cK, cL, cM, cN, cO, j, cP, cQ, cR, cS, cT, cU, cV, cW, d int32
	var k, bs, r, l, n, bt, e, cX, cY, cZ, c0, c1, c2, c3, o, c4 int32
	var c5, bu, B, f, c6, c7, c8, Z, c9, a0, bv, a1, da, bw, a2, db int32
	var dc, dd, de, df, bx, dg, dh, by, bz, di, dj, dk, dl, dm, dn, do int32
	var bA, dp, dq, bB, dr, aa, ab, ds, dt, bC, ac, du, bD, dv, dw, bE int32
	var a3, dx, dy, dz, dA, dB, dC, dD, bF, dE, dF, dG, bG, dH, g, dI int32
	var dJ, bH, dK, bI, C, ad, dL, ae, dM, dN, af, R, S, dO, dP, bJ int32
	var dQ, ag, dR, bK, dS, bL, bM, D, ah, ai, aj, bN, dT, bO, a4, ak int32
	var al, a5, am, dU, bP, bQ, a6, an, s, dV, bR, c, bS, bT, ao, E int32
	var dW, bU, ap, F, dX, a7, dY, a8, bV, bW, a9, G, dZ, ba, d0, d1 int32
	var d2, d3, d4, bX, d5, d6, bY, bZ, d7, d8, d9, ea, eb, ec, ed, b0 int32
	var ee, ef, b1, eg, aq, ar, eh, ei, b2, as, ej, b3, ek, el, b4, bb int32
	var em, en, eo, ep, eq, er, es, b5, et, eu, ev, b6, ew, h, ex, ey int32
	var ez, eA, b7, H, at, eB, au, eC, eD, av, T, U, eE, eF, eG, aw int32
	var eH, b8, eI, b9, ca, I, ax, ay, az, eJ, cb, cc, cd, ce, J, K int32
	var L, aA, eK, eL, cf, cg, ch, aB, N, V, t, eM, eN, aC, eO, bc int32
	var bd, ci, cj, be, O, eP, bf, eQ, eR, eS, eT, eU, ck, eV, eW, cl int32
	var cm, eX, eY, eZ, e0, e1, e2, e3, cn, e4, e5, co, e6, aD, aE, e7 int32
	var e8, cp, aF, e9, cq, fa, fb, cr, bg, fc, fd, fe, ff, fg, fh, fi int32
	var cs, fj, fk, fl, ct, fm, i, fn, fo, cu, fp, cv, P, aG, fq, aH int32
	var fr, fs, aI, W, X, ft, fu, fv, aJ, fw, cw, fx, cx, cy, Q, aK int32
	var aL, aM, cz, fy, cA, aN, aO, aP, aQ, aR, fz, bh, cB, bi, bj, bk int32
	var bl, bm, aS, fA, aT, aU, aV, aW, aX, aY, fB, cC, fC, fD, fE, fF int32
	var fG, bn, fH, fI, fJ, Y, bo, cD, fK, fL, fM, fN, fO, fP, fQ, bp int32
	var fR, fS, aZ, cE, fT, cF, cG, fU, fV, fW, fX, bq, fY, cH, fZ, f0 int32
	var cI, cJ, f1, f2, f3, f4, f5, f6, br, f7, f8, f9, ga, gb, u, v int32
	var w, x, y, z, A, gc, gd, ge, gf, gg, gh, p, gi, gj, gk int32
	q = 0
	cK = m.G1
	if cK == 2 {
		goto u
	}
	d = l0
	k = l1
	bs = q
	r = q
	l = q
	n = q
	bt = q
	e = q
v:
	cX = m.G1
	if cX == 2 {
		goto w
	}
	o = q
x:
	c4 = m.G1
	if c4 == 0 {
		goto y
	}
	B = bs
	f = bt
z:
	c6 = m.G1
	if c6 == 0 {
		goto A
	}
	Z = B
B:
	c9 = m.G1
	if c9 == 0 {
		goto C
	}
	a1 = Z
D:
	da = m.G1
	bw = 0
	if base.B2i32(da == bw)|base.B2i32(o == bw) != 0 {
		goto E
	}
	g = r
F:
	dI = m.G1
	if dI == 0 {
		goto G
	}
	C = a1
	ad = l
H:
	dL = m.G1
	if dL == 0 {
		goto I
	}
	af = g
	R = ad
	S = e
J:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 1) != 0 {
		goto K
	}
	ag = af
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	bL = C
	bM = ag
N:
	D = bL
	ah = bM
	ai = R
	aj = S
b:
	if D != 0 {
		goto O
	}
	bN = d + 16
P:
	dT = m.G1
	if dT != 0 {
		goto Q
	}
	bO = bN
R:
	a4 = D
	ak = ah
	al = ai
	a5 = aj
	am = bO
g:
	dU = m.G1
	if dU == 0 {
		goto S
	}
	a6 = am
	an = a4
	s = a5
T:
	dV = m.G1
	if an != 0 {
		goto U
	}
	bR = 1
V:
	if bR == 0 {
		bi = a6
		bj = an
		bk = ak
		bl = al
		bm = n
		aS = s
		goto h
	}
	c = a6
	bS = an
	bT = ak
	ao = al
	E = n
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto X
	}
	ap = bS
	F = bT
Y:
	dX = m.G1
	if dX == 0 {
		goto Z
	}
	a7 = ap
aa:
	dY = m.G1
	if dY == 0 {
		goto ab
	}
	a9 = a7
	G = ao
ac:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(o == 2) != 0 {
		goto ad
	}
	h = F
ae:
	ex = m.G1
	if ex == 0 {
		goto af
	}
	H = a9
	at = E
ag:
	eB = m.G1
	if eB == 0 {
		goto ah
	}
	av = h
	T = G
	U = at
ai:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(o == 3) != 0 {
		goto aj
	}
	aw = av
ak:
	eH = m.G1
	if eH == 0 {
		goto al
	}
	b9 = H
	ca = aw
am:
	I = b9
	ax = ca
	ay = T
	az = U
c:
	eJ = m.G1
	if eJ != 0 {
		goto an
	}
	cb = c + 16
	if I != 0 {
		goto ao
	}
	cc = cb
ap:
	cd = cb
	ce = cc
aq:
	J = cd
	K = ay
	L = az
	aA = ce
i:
	eK = m.G1
	if eK == 0 {
		goto ar
	}
	aB = aA
	N = J
	V = K
	t = L
d:
	eM = m.G1
	if eM == 0 {
		goto as
	}
	aC = aB
at:
	eO = m.G1
	if eO == 0 {
		goto au
	}
	be = aC
	O = V
av:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(o == 4) != 0 {
		goto aw
	}
	i = N
ax:
	fn = m.G1
	if fn == 0 {
		goto ay
	}
	P = be
	aG = t
az:
	fq = m.G1
	if fq == 0 {
		goto aA
	}
	aI = i
	W = O
	X = aG
aB:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(o == 5) != 0 {
		goto aC
	}
	aJ = aI
aD:
	fw = m.G1
	if fw == 0 {
		goto aE
	}
	cx = P
	cy = aJ
aF:
	Q = cx
	aK = cy
	aL = W
	aM = X
e:
	if Q != 0 {
		goto aG
	}
	cz = c + 16
aH:
	fy = m.G1
	if fy != 0 {
		goto aI
	}
	cA = cz
aJ:
	aN = Q
	aO = aK
	aP = aL
	aQ = aM
	aR = cA
j:
	fz = m.G1
	if fz == 0 {
		goto aK
	}
	cB = aR
aL:
	bi = cB
	bj = aN
	bk = aO
	bl = aP
	bm = aQ
	aS = s
h:
	fA = m.G1
	if fA == 0 {
		goto aM
	}
	aT = bi
	aU = bj
	aV = bk
	aW = bl
	aX = bm
	aY = aS
f:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(o == 6) != 0 {
		goto aN
	}
aO:
	gb = m.G1
	if gb == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 32
	cO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = cP
	k = cW
	bs = cQ
	r = cR
	l = cS
	n = cT
	bt = cU
	e = cV
	goto v
a:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = A
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = z
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 32
	m.StepsLeft = b
	return 0
w:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	o = c3
	goto x
y:
	c5 = m.G0
	bu = c5 - 16
	m.G0 = bu
	B = base.B2i32(k == 0)
	f = bu
	goto z
A:
	if B != 0 {
		aT = d
		aU = B
		aV = r
		aW = l
		aX = n
		aY = e
		goto f
	}
	if k&3 != 0 {
		aT = d
		aU = B
		aV = r
		aW = l
		aX = n
		aY = e
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if c7&31 != 3 {
		aT = d
		aU = B
		aV = r
		aW = l
		aX = n
		aY = e
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Z = base.B2i32(c8&1 == 0)
	goto B
C:
	if Z == 0 {
		goto aQ
	}
	bv = Z
aR:
	a4 = bv
	ak = r
	al = l
	a5 = e
	am = d + 16
	goto g
aS:
	a1 = a0
	goto D
aQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if a0 != 0 {
		goto aS
	}
	bv = a0
	goto aR
E:
	a2 = 0
	db = m.G1
	if db == 2 {
		goto aT
	}
	by = a2
	bz = a2
aU:
	di = m.G1
	if di == 2 {
		goto aV
	}
	bA = a2
aW:
	dp = m.G1
	if dp == 0 {
		goto aX
	}
	aa = by
	ab = bz
aY:
	ds = m.G1
	if ds == 0 {
		goto aZ
	}
	ac = aa
a0:
	du = m.G1
	bD = 0
	if base.B2i32(du == bD)|base.B2i32(bA == bD) != 0 {
		goto a1
	}
	bE = ac
a2:
	a3 = bE
k:
	dx = m.G1
	if dx == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dH = m.G1
	if dH == 1 {
		u = d
		v = a1
		w = r
		x = l
		y = n
		z = e
		A = 0
		goto a
	}
	g = bG
	goto F
aT:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 8
	df = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(bx)))
	dh = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = dg
	bz = dh
	goto aU
a4:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ac
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ab
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 8
	bG = 0
	goto l
aV:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bA = do
	goto aW
aX:
	dq = m.G0
	bB = dq - 16
	m.G0 = bB
	dr = *(*int32)(unsafe.Add(a, _consts[17]))
	aa = dr
	ab = bB
	goto aY
aZ:
	if aa == 0 {
		goto a5
	}
	dt = *(*int32)(unsafe.Add(a, _consts[18]))
	if dt == 0 {
		a3 = aa
		goto k
	}
	m.StepsLeft = b - 1
	bC = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bC
	ac = bC
	goto a0
a5:
	a3 = 28490368
	goto k
a1:
	m.StepsLeft = b - 1
	dv = Fn11147(m, ac)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto a4
	}
	bE = dv
	goto a2
a3:
	m.G0 = ab + 16
	bG = a3
	goto l
G:
	if g == 0 {
		goto m
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if dJ != 0 {
		goto m
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if bH == 0 {
		a4 = bH
		ak = g
		al = l
		a5 = e
		am = d + 16
		goto g
	}
m:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bI = 0
	C = bI
	ad = base.B2i32(dK&1 == bI)
	goto H
I:
	if ad != 0 {
		D = C
		ah = g
		ai = ad
		aj = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+96)))
	dM = base.B2i32(ae == 0)
	if ae == 0 {
		D = C
		ah = g
		ai = ae
		aj = dM
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	af = dN
	R = ae
	S = f + 4
	goto J
K:
	m.StepsLeft = b - 1
	dP = Fn9383(m, R, af, S)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	dQ = m.G1
	if dQ == bJ {
		u = d
		v = C
		w = af
		x = R
		y = n
		z = S
		A = bJ
		goto a
	}
	ag = dP
	goto L
M:
	bK = base.B2i32(ag == 0)
	if ag == 0 {
		D = C
		ah = bK
		ai = R
		aj = S
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = dS
	bM = bK
	goto N
O:
	bN = D
	goto P
Q:
	bO = d
	goto R
S:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(am+4)))
	a6 = bQ
	an = base.B2i32(bQ == bP)
	s = bP
	goto T
U:
	bR = dV
	goto V
X:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = bU
	F = base.B2i32(bU&31 != 28)
	goto Y
Z:
	if F != 0 {
		aB = ap
		N = F
		V = ao
		t = E
		goto d
	}
	a7 = base.B2i32(ap&65536 == 0)
	goto aa
ab:
	if a7 == 0 {
		goto a6
	}
	bW = ao
a7:
	J = F
	K = bW
	L = E
	aA = c + 16
	goto i
a8:
	a9 = bV
	G = a8
	goto ac
a6:
	a8 = c + 96
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bV != 0 {
		goto a8
	}
	bW = a8
	goto a7
ad:
	ba = 0
	d0 = m.G1
	if d0 == 2 {
		goto a9
	}
	bY = ba
	bZ = ba
ba:
	d7 = m.G1
	if d7 == 2 {
		goto bb
	}
	b0 = ba
bc:
	ee = m.G1
	if ee == 0 {
		goto bd
	}
	aq = bY
	ar = bZ
be:
	eh = m.G1
	if eh == 0 {
		goto bf
	}
	as = aq
bg:
	ej = m.G1
	b3 = 0
	if base.B2i32(ej == b3)|base.B2i32(b0 == b3) != 0 {
		goto bh
	}
	b4 = as
bi:
	bb = b4
n:
	em = m.G1
	if em == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ew = m.G1
	if ew == 1 {
		u = c
		v = a9
		w = F
		x = G
		y = E
		z = s
		A = 2
		goto a
	}
	h = b6
	goto ae
a9:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = d5
	bZ = d6
	goto ba
bk:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = as
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = ar
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	b6 = 0
	goto o
bb:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	b0 = ed
	goto bc
bd:
	ef = m.G0
	b1 = ef - 16
	m.G0 = b1
	eg = *(*int32)(unsafe.Add(a, _consts[17]))
	aq = eg
	ar = b1
	goto be
bf:
	if aq == 0 {
		goto bl
	}
	ei = *(*int32)(unsafe.Add(a, _consts[18]))
	if ei == 0 {
		bb = aq
		goto n
	}
	m.StepsLeft = b - 1
	b2 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b2
	as = b2
	goto bg
bl:
	bb = 28490368
	goto n
bh:
	m.StepsLeft = b - 1
	ek = Fn11147(m, as)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bk
	}
	b4 = ek
	goto bi
bj:
	m.G0 = ar + 16
	b6 = bb
	goto o
af:
	if h == 0 {
		goto p
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if ey != 0 {
		goto p
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if ez == 0 {
		J = h
		K = G
		L = E
		aA = c + 16
		goto i
	}
p:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	b7 = 0
	H = b7
	at = base.B2i32(eA&1 == b7)
	goto ag
ah:
	if at != 0 {
		I = H
		ax = h
		ay = G
		az = at
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	eC = base.B2i32(au == 0)
	if au == 0 {
		I = H
		ax = h
		ay = au
		az = eC
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	av = eD
	T = au
	U = f + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	eF = Fn9383(m, T, av, U)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		u = c
		v = H
		w = av
		x = T
		y = U
		z = s
		A = 3
		goto a
	}
	aw = eF
	goto ak
al:
	b8 = base.B2i32(aw == 0)
	if aw == 0 {
		I = H
		ax = b8
		ay = T
		az = U
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b9 = eI
	ca = b8
	goto am
an:
	cd = ax
	ce = I
	goto aq
ao:
	cc = I
	goto ap
ar:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aA+78))))
	cf = eL & 4
	if cf != 0 {
		aB = cf
		N = J
		V = K
		t = L
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ch = base.B2i32(cg != k)
	if cg != k {
		aB = ch
		N = J
		V = K
		t = L
		goto d
	}
	bi = c
	bj = ch
	bk = J
	bl = K
	bm = L
	aS = 6
	goto h
as:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aC = base.B2i32(eN&1 == 0)
	goto at
au:
	if aC == 0 {
		goto bm
	}
	ci = aC
	cj = V
bn:
	aN = ci
	aO = N
	aP = cj
	aQ = t
	aR = c + 16
	goto j
bo:
	be = bd
	O = bc
	goto av
bm:
	bc = c + 96
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd != 0 {
		goto bo
	}
	ci = bd
	cj = bc
	goto bn
aw:
	bf = 0
	eQ = m.G1
	if eQ == 2 {
		goto bp
	}
	cl = bf
	cm = bf
bq:
	eX = m.G1
	if eX == 2 {
		goto br
	}
	cn = bf
bs:
	e4 = m.G1
	if e4 == 0 {
		goto bt
	}
	aD = cl
	aE = cm
bu:
	e7 = m.G1
	if e7 == 0 {
		goto bv
	}
	aF = aD
bw:
	e9 = m.G1
	cq = 0
	if base.B2i32(e9 == cq)|base.B2i32(cn == cq) != 0 {
		goto bx
	}
	cr = aF
by:
	bg = cr
q:
	fc = m.G1
	if fc == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fm = m.G1
	if fm == 1 {
		u = c
		v = be
		w = N
		x = O
		y = t
		z = s
		A = 4
		goto a
	}
	i = ct
	goto ax
bp:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(ck)))
	eW = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = eV
	cm = eW
	goto bq
bA:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 0
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aF
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = aE
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	ct = 0
	goto r
br:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	cn = e3
	goto bs
bt:
	e5 = m.G0
	co = e5 - 16
	m.G0 = co
	e6 = *(*int32)(unsafe.Add(a, _consts[17]))
	aD = e6
	aE = co
	goto bu
bv:
	if aD == 0 {
		goto bB
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[18]))
	if e8 == 0 {
		bg = aD
		goto q
	}
	m.StepsLeft = b - 1
	cp = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cp
	aF = cp
	goto bw
bB:
	bg = 28490368
	goto q
bx:
	m.StepsLeft = b - 1
	fa = Fn11147(m, aF)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bA
	}
	cr = fa
	goto by
bz:
	m.G0 = aE + 16
	ct = bg
	goto r
ay:
	if i == 0 {
		goto s
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if fo != 0 {
		goto s
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if cu == 0 {
		aN = cu
		aO = i
		aP = O
		aQ = t
		aR = c + 16
		goto j
	}
s:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cv = 0
	P = cv
	aG = base.B2i32(fp&1 == cv)
	goto az
aA:
	if aG != 0 {
		Q = P
		aK = i
		aL = O
		aM = aG
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	fr = base.B2i32(aH == 0)
	if aH == 0 {
		Q = P
		aK = i
		aL = aH
		aM = fr
		goto e
	}
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = fs
	W = aH
	X = f + 12
	goto aB
aC:
	m.StepsLeft = b - 1
	fu = Fn9383(m, W, aI, X)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		u = c
		v = P
		w = aI
		x = W
		y = X
		z = s
		A = 5
		goto a
	}
	aJ = fu
	goto aD
aE:
	cw = base.B2i32(aJ == 0)
	if aJ == 0 {
		Q = P
		aK = cw
		aL = W
		aM = X
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cx = fx
	cy = cw
	goto aF
aG:
	cz = Q
	goto aH
aI:
	cA = c
	goto aJ
aK:
	bh = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if bh != 0 {
		c = bh
		bS = aN
		bT = aO
		ao = aP
		E = aQ
		goto W
	}
	cB = bh
	goto aL
aM:
	m.G0 = f + 16
	m.StepsLeft = b
	return aS
aN:
	cC = 0
	fC = m.G1
	if fC == 2 {
		goto bC
	}
	Y = k
	bo = 3
	cD = cC
bD:
	fK = m.G1
	if fK == 2 {
		goto bE
	}
	bp = cC
bF:
	fR = m.G1
	fS = m.G1
	if fS != 0 {
		goto bG
	}
	aZ = base.B2i32(Y != 10)
bH:
	if aZ != 0 {
		goto bI
	}
	cE = 1
bJ:
	if cE != 0 {
		goto bK
	}
bL:
	fW = m.G1
	if fW == 0 {
		goto bM
	}
	bq = aZ
bN:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(bp == 1) != 0 {
		goto bO
	}
bP:
	f0 = m.G1
	if f0 == 0 {
		goto bQ
	}
bR:
	ga = m.G1
	if ga == 1 {
		u = aT
		v = aU
		w = aV
		x = aW
		y = aX
		z = aY
		A = 6
		goto a
	}
	goto aO
bC:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 12
	fG = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(bn)))
	fI = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	Y = fH
	bo = fI
	cD = fJ
	goto bD
t:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = cJ
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Y
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cI
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 12
	goto bR
bE:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	bp = fQ
	goto bF
bG:
	aZ = cD
	goto bH
bI:
	cE = fR
	goto bJ
bK:
	fT = m.G1
	cF = 0
	if base.B2i32(fT == cF)|base.B2i32(bp == cF) != 0 {
		goto bS
	}
bT:
	fV = m.G1
	if fV == 0 {
		goto bU
	}
	goto bL
bS:
	cG = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, cG)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		cI = aZ
		cJ = cG
		goto t
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.StepsLeft = b - 1
	fX = Fn5080(m, Y)
	a = m.M
	b = m.StepsLeft
	bq = fX
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5079(m, Y, bq, bo)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fZ = m.G1
	if fZ == cH {
		cI = bq
		cJ = cH
		goto t
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, bS, bT, bU, bV, bW, w, bX, bY, bZ, b0, b1, b2, b3, d, e int32
	var n, as, f, a9, ba, b4, b5, b6, b7, b8, b9, ca, o, cb, bb, at int32
	var c, cc, F, cd, ce, bc, O, cf, bd, cg, G, ch, x, ci, cj, be int32
	var ck, cl, au, P, cm, bf, cn, co, av, cp, bg, k, cq, cr, bh, bi int32
	var cs, ct, aw, Q, cu, ax, cv, cw, cx, cy, cz, R, cA, cB, cC, cD int32
	var H, S, ay, az, cE, cF, cG, cH, cI, cJ, cK, T, cL, bj, cM, cN int32
	var y, cO, U, cP, bk, bl, aA, cQ, cR, bm, cS, aB, cT, aC, cU, cV int32
	var cW, aD, aE, aF, aG, cX, cY, cZ, c0, c1, c2, V, c3, c4, c5, aH int32
	var bn, c6, aI, c7, g, h, c8, c9, da, db, dc, dd, W, de, df, dg int32
	var dh, X, aJ, aK, aL, di, dj, dk, dl, dm, dn, do, dp, bo, bp, dq int32
	var dr, bq, ds, dt, du, dv, dw, dx, dy, Y, dz, dA, dB, br, dC, Z int32
	var dD, dE, aa, dF, dG, dH, bs, I, B, dI, bt, bu, aM, C, D, dJ int32
	var aN, dK, ab, dL, dM, aO, dN, aP, ac, E, dO, bv, dP, J, dQ, q int32
	var bw, dR, l, dS, bx, dT, dU, aQ, ad, ae, dV, dW, dX, aR, dY, by int32
	var bz, dZ, p, d0, bA, bB, d1, d2, aS, af, ag, d3, aT, d4, d5, d6 int32
	var d7, d8, ah, d9, ea, eb, ec, K, ai, aU, aV, ed, ee, ef, eg, eh int32
	var ei, ej, aj, ek, bC, el, em, z, en, ak, eo, bD, bE, aW, ep, eq int32
	var bF, er, aX, es, aY, et, eu, ev, aZ, a0, a1, a2, ew, ex, ey, ez int32
	var eA, eB, al, eC, eD, eE, a3, eF, a4, eG, j, i, eH, L, eI, eJ int32
	var eK, eL, eM, eN, am, eO, eP, eQ, eR, an, a5, a6, a7, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, bG, bH, e0, e1, bI, e2, e3, e4, e5, e6, e7 int32
	var e8, ao, e9, fa, fb, bJ, fc, ap, fd, fe, aq, ff, fg, fh, bK, N int32
	var a8, fi, fj, bL, bM, bN, fk, bO, bP, bQ, bR, fl, r, s, t, u int32
	var v, fm, fn, fo, fp, fq, fr, A, fs, ft, fu int32
	ar = 0
	bS = m.G1
	if bS == 2 {
		goto p
	}
	d = l0
	e = l1
	n = l2
	as = l3
	f = l4
	a9 = ar
	ba = ar
q:
	b4 = m.G1
	if b4 == 2 {
		goto r
	}
	o = ar
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	at = a9
	c = ba
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	F = at
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	O = F
y:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	G = O
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	P = G
C:
	cm = m.G1
	bf = 0
	if base.B2i32(cm == bf)|base.B2i32(o == bf) != 0 {
		goto D
	}
	av = c
E:
	cp = m.G1
	if cp == 0 {
		I = P
		B = av
		goto d
	}
	bg = P
	k = av
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	Q = bg
H:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	aI = k
J:
	c7 = m.G1
	if c7 == 0 {
		I = Q
		B = aI
		goto d
	}
	g = Q
	h = aI
a:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	Z = h
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	aa = g
N:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
	bs = Z
P:
	I = aa
	B = bs
d:
	dI = m.G1
	if dI == 0 {
		goto Q
	}
	bu = d
R:
	aM = bu
	C = I
	D = B
k:
	dJ = m.G1
	if dJ != 0 {
		goto S
	}
	aN = base.B2i32(e&1 == 0)
T:
	dK = m.G1
	if dK == 0 {
		goto U
	}
	ac = aN
	E = n
V:
	dO = m.G1
	if dO == 0 {
		goto W
	}
	J = ac
X:
	dQ = m.G1
	if dQ == 0 {
		goto Y
	}
	ad = J
	ae = E
Z:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 4) != 0 {
		goto aa
	}
	aR = ad
ab:
	dY = m.G1
	if dY == 0 {
		N = aR
		a8 = ae
		goto l
	}
	by = aR
	bz = ae
ac:
	dZ = m.G1
	if dZ == 0 {
		goto ad
	}
	af = by
	ag = bz
ae:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(o == 5) != 0 {
		goto af
	}
	a4 = af
ag:
	eG = m.G1
	if eG == 0 {
		N = a4
		a8 = ag
		goto l
	}
	j = a4
	i = ag
b:
	eH = m.G1
	if eH != 0 {
		goto ah
	}
	L = f + 4
ai:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(o == 6) != 0 {
		goto aj
	}
	ap = i
ak:
	fd = m.G1
	if fd == 0 {
		goto al
	}
	aq = L
am:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(o == 7) != 0 {
		goto an
	}
	bK = aq
ao:
	N = bK
	a8 = ap
l:
	fi = m.G1
	if fi == 0 {
		goto ap
	}
	bL = N
aq:
	bM = bL
	bN = a8
ar:
	fk = m.G1
	if fk != 0 {
		goto as
	}
	bO = e
	bP = 4
at:
	bQ = bO
	bR = bP
au:
	fl = m.G1
	if fl == 0 {
		goto av
	}
e:
	m.StepsLeft = b
	return
p:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bX
	e = b3
	n = bY
	as = bZ
	f = b0
	a9 = b1
	ba = b2
	goto q
c:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = v
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = u
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 28
	m.StepsLeft = b
	return
r:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	o = ca
	goto s
t:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	at = base.B2i32(bb != 10)
	c = bb
	goto u
v:
	if at != 0 {
		F = base.B2i32(d&c&1 == 0)
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f+4))) = e
	bQ = n
	bR = 8
	goto au
x:
	if F != 0 {
		goto m
	}
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if ce&1 != 0 {
		goto m
	}
	if c < d {
		aM = d
		C = F
		D = c
		goto k
	}
	if d < c {
		goto aw
	}
	bc = 0
ax:
	I = F
	B = bc
	goto d
m:
	O = base.B2i32(d == 0)
	goto y
aw:
	bc = -1
	goto ax
z:
	if O != 0 {
		g = O
		h = c
		goto a
	}
	bd = d & 3
	if bd != 0 {
		g = bd
		h = c
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	G = cg&31 - 4
	goto A
B:
	switch G {
	case 0:
		bg = G
		k = c
		goto F
	case 1:
	default:
		g = G
		h = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[20]))
	if x != ci {
		g = x
		h = c
		goto a
	}
	if c == 0 {
		g = x
		h = c
		goto a
	}
	if c&3 != 0 {
		g = x
		h = c
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj&31 != 5 {
		g = x
		h = c
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ck = base.B2i32(be != x)
	if be != x {
		g = ck
		h = c
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	au = cl & 4
	if au != 0 {
		g = au
		h = c
		goto a
	}
	P = au
	goto C
D:
	m.StepsLeft = b - 1
	cn = Fn9617(m, d, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = d
		s = n
		t = P
		u = c
		v = 0
		goto c
	}
	av = cn
	goto E
G:
	cr = base.B2i32(k == 0)
	if k == 0 {
		g = cr
		h = k
		goto a
	}
	bh = k & 3
	if bh != 0 {
		g = bh
		h = k
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = base.B2i32(bi&31 != 4)
	if bi&31 != 4 {
		g = cs
		h = k
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aw = ct & 2
	if aw != 0 {
		g = aw
		h = k
		goto a
	}
	Q = aw
	goto H
I:
	ax = 0
	cv = m.G1
	if cv == 2 {
		goto ay
	}
	H = d
	S = k
	ay = ax
	az = ax
az:
	cE = m.G1
	if cE == 2 {
		goto aA
	}
	T = ax
aB:
	cL = m.G1
	bj = 0
	if base.B2i32(cL == bj)|base.B2i32(T == bj) != 0 {
		goto aC
	}
	y = ay
aD:
	cO = m.G1
	if cO != 0 {
		goto aE
	}
	U = base.B2i32(y == 2)
aF:
	cP = m.G1
	if cP == 0 {
		goto aG
	}
	aA = H
aH:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(T == 1) != 0 {
		goto aI
	}
	aB = aA
aJ:
	cT = m.G1
	if cT == 0 {
		goto aK
	}
	aC = aB
aL:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(T == 2) != 0 {
		goto aM
	}
aN:
	cW = m.G1
	if cW == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = 1
	c6 = m.G1
	if c6 == bn {
		r = d
		s = n
		t = Q
		u = k
		v = bn
		goto c
	}
	aI = aH
	goto J
ay:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	H = cA
	S = cD
	ay = cB
	az = cC
	goto az
g:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aG
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	aH = 0
	goto f
aA:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	T = cK
	goto aB
aC:
	m.StepsLeft = b - 1
	cM = Fn7406(m, H, S)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aD = H
		aE = ay
		aF = az
		aG = 0
		goto g
	}
	y = cM
	goto aD
aE:
	U = az
	goto aF
aG:
	if U != 0 {
		aC = H
		goto aL
	}
	bk = 0
	bl = base.B2i32(y&1 == bk)
	if bl != bk {
		aA = bl
		goto aH
	}
	aH = y >> 1
	goto f
aI:
	m.StepsLeft = b - 1
	cR = Fn7407(m, y)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cS = m.G1
	if cS == bm {
		aD = aA
		aE = y
		aF = U
		aG = bm
		goto g
	}
	aB = cR
	goto aJ
aK:
	aH = aB
	goto f
aM:
	m.StepsLeft = b - 1
	Fn4456(m, aC, S, 25239892)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		aD = aC
		aE = y
		aF = U
		aG = 2
		goto g
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c9 = m.G1
	if c9 == 2 {
		goto aP
	}
	X = d
	aJ = 135
	aK = 1
	aL = f
aQ:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto aR
	}
	bo = 0
aS:
	if base.B2i32(di == 0)|base.B2i32(bo == 0) != 0 {
		goto aT
	}
	bq = X
aU:
	ds = m.G1
	if ds == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dC = m.G1
	if dC == 1 {
		r = d
		s = n
		t = g
		u = h
		v = 2
		goto c
	}
	Z = br
	goto L
aP:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	df = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = de
	aJ = df
	aK = dg
	aL = dh
	goto aQ
aW:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aL
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	br = 0
	goto n
aR:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bo = dp
	goto aS
aT:
	bp = 1
	m.StepsLeft = b - 1
	dq = Fn10867(m, X, aJ, aK, aL, bp)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == bp {
		goto aW
	}
	bq = dq
	goto aU
aV:
	br = bq
	goto n
M:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = dE
	goto N
O:
	m.StepsLeft = b - 1
	dG = Fn4189(m, Z, d, aa)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		r = d
		s = n
		t = aa
		u = Z
		v = 3
		goto c
	}
	bs = dG
	goto P
Q:
	if 0 <= B {
		aM = d
		C = I
		D = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	bt = f + 8
	*(*int32)(unsafe.Add(a, uint32(bt))) = n
	bu = bt
	goto R
S:
	aN = aM
	goto T
U:
	if aN != 0 {
		aP = n
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dL = base.B2i32(ab&1 == 0)
	if ab&1 == 0 {
		aP = dL
		goto h
	}
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aO = dM & 1
	if aO != 0 {
		aP = aO
		goto h
	}
	dN = base.B2i32(ab < e)
	if ab < e {
		bM = dN
		bN = aO
		goto ar
	}
	goto e
h:
	ac = base.B2i32(e == 0)
	E = aP
	goto V
W:
	if ac != 0 {
		j = ac
		i = E
		goto b
	}
	bv = e & 3
	if bv != 0 {
		j = bv
		i = E
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	J = dP&31 - 4
	goto X
Y:
	switch J {
	case 0:
		by = J
		bz = E
		goto ac
	case 1:
	default:
		j = J
		i = E
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bw = *(*int32)(unsafe.Add(a, _consts[20]))
	dR = base.B2i32(q != bw)
	if q != bw {
		j = dR
		i = q
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l == 0 {
		j = l
		i = q
		goto b
	}
	if l&3 != 0 {
		j = l
		i = q
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if dS&31 != 5 {
		j = l
		i = q
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l+4)))
	dT = base.B2i32(bx != q)
	if bx != q {
		j = l
		i = dT
		goto b
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aQ = dU & 4
	if aQ != 0 {
		j = l
		i = aQ
		goto b
	}
	ad = l
	ae = aQ
	goto Z
aa:
	m.StepsLeft = b - 1
	dW = Fn9617(m, e, ad)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		r = ad
		s = ae
		t = C
		u = D
		v = 4
		goto c
	}
	aR = dW
	goto ab
ad:
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	d0 = base.B2i32(p == 0)
	if p == 0 {
		j = p
		i = d0
		goto b
	}
	bA = p & 3
	if bA != 0 {
		j = p
		i = bA
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	d1 = base.B2i32(bB&31 != 4)
	if bB&31 != 4 {
		j = p
		i = d1
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aS = d2 & 2
	if aS != 0 {
		j = p
		i = aS
		goto b
	}
	af = p
	ag = aS
	goto ae
af:
	aT = 0
	d4 = m.G1
	if d4 == 2 {
		goto aX
	}
	K = e
	ai = af
	aU = aT
	aV = aT
aY:
	ed = m.G1
	if ed == 2 {
		goto aZ
	}
	aj = aT
a0:
	ek = m.G1
	bC = 0
	if base.B2i32(ek == bC)|base.B2i32(aj == bC) != 0 {
		goto a1
	}
	z = aU
a2:
	en = m.G1
	if en != 0 {
		goto a3
	}
	ak = base.B2i32(z == 2)
a4:
	eo = m.G1
	if eo == 0 {
		goto a5
	}
	aW = K
a6:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aj == 1) != 0 {
		goto a7
	}
	aX = aW
a8:
	es = m.G1
	if es == 0 {
		goto a9
	}
	aY = aX
ba:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aj == 2) != 0 {
		goto bb
	}
bc:
	ev = m.G1
	if ev == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eF = m.G1
	if eF == 1 {
		r = af
		s = ag
		t = C
		u = D
		v = 5
		goto c
	}
	a4 = a3
	goto ag
aX:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 16
	d8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ea = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	K = d9
	ai = ec
	aU = ea
	aV = eb
	goto aY
j:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a2
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a1
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	a3 = 0
	goto i
aZ:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aj = ej
	goto a0
a1:
	m.StepsLeft = b - 1
	el = Fn7406(m, K, ai)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		aZ = K
		a0 = aU
		a1 = aV
		a2 = 0
		goto j
	}
	z = el
	goto a2
a3:
	ak = aV
	goto a4
a5:
	if ak != 0 {
		aY = K
		goto ba
	}
	bD = 0
	bE = base.B2i32(z&1 == bD)
	if bE != bD {
		aW = bE
		goto a6
	}
	a3 = z >> 1
	goto i
a7:
	m.StepsLeft = b - 1
	eq = Fn7407(m, z)
	a = m.M
	b = m.StepsLeft
	bF = 1
	er = m.G1
	if er == bF {
		aZ = aW
		a0 = z
		a1 = ak
		a2 = bF
		goto j
	}
	aX = eq
	goto a8
a9:
	a3 = aX
	goto i
bb:
	m.StepsLeft = b - 1
	Fn4456(m, aY, ai, 25239892)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aZ = aY
		a0 = z
		a1 = ak
		a2 = 2
		goto j
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	L = j
	goto ai
aj:
	eJ = m.G1
	if eJ == 2 {
		goto be
	}
	an = e
	a5 = 135
	a6 = 1
	a7 = L
bf:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto bg
	}
	bG = 0
bh:
	if base.B2i32(eS == 0)|base.B2i32(bG == 0) != 0 {
		goto bi
	}
	bI = an
bj:
	e2 = m.G1
	if e2 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fc = m.G1
	if fc == 1 {
		r = L
		s = i
		t = C
		u = D
		v = 6
		goto c
	}
	ap = bJ
	goto ak
be:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(am)))
	eP = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = eO
	a5 = eP
	a6 = eQ
	a7 = eR
	goto bf
bl:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a7
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	bJ = 0
	goto o
bg:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bG = eZ
	goto bh
bi:
	bH = 1
	m.StepsLeft = b - 1
	e0 = Fn10867(m, an, a5, a6, a7, bH)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == bH {
		goto bl
	}
	bI = e0
	goto bj
bk:
	bJ = bI
	goto o
al:
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	aq = fe
	goto am
an:
	m.StepsLeft = b - 1
	fg = Fn4189(m, ap, e, aq)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		r = aq
		s = ap
		t = C
		u = D
		v = 7
		goto c
	}
	bK = fg
	goto ao
ap:
	fj = base.B2i32(N <= 0)
	if N <= 0 {
		goto e
	}
	bL = fj
	goto aq
as:
	bO = bN
	bP = bM
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(bR+f))) = bQ
	*(*int32)(unsafe.Add(a, uint32(f+12))) = as
	goto e
}
func Fn4769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dk, dl, dm, dn, do, g, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, bE, ab, x, y, N, bF, aL, bG, O, bH, dz, dA, dB, dC, dD int32
	var dE, dF, e, dG, dH, aM, dI, ac, bI, dJ, aN, C, aO, d, s, ad int32
	var dK, bJ, bK, dL, dM, dN, dO, dP, bL, dQ, dR, ae, bM, dS, dT, dU int32
	var dV, dW, dX, dY, bN, dZ, d0, aP, d1, bO, d2, d3, bP, d4, d5, d6 int32
	var d7, d8, d9, ea, bQ, eb, ec, ed, bR, ee, c, ef, af, eg, eh, ei int32
	var aQ, ej, ek, el, em, en, ag, eo, ep, eq, er, z, ah, bS, aR, es int32
	var et, eu, ev, ew, ex, ey, aS, ez, eA, ai, eB, bT, eC, eD, t, eE int32
	var aT, eF, eG, bU, eH, eI, bV, eJ, bW, bX, bY, eK, eL, eM, eN, eO int32
	var eP, aj, eQ, eR, eS, aU, bZ, eT, b0, P, eU, eV, eW, b1, b2, b3 int32
	var b4, f, Q, A, h, b5, b6, eX, b7, ak, u, eY, b8, eZ, e0, b9 int32
	var e1, e2, ca, cb, al, D, e3, cc, cd, e4, aV, R, E, v, e5, ce int32
	var e6, F, e7, e8, e9, fa, fb, am, fc, fd, fe, ff, aW, cf, cg, ch int32
	var fg, fh, fi, fj, fk, fl, fm, aX, fn, fo, ci, an, aY, fp, cj, ck int32
	var cl, G, H, cm, aZ, ao, cn, fq, co, fr, a0, cp, ap, S, a1, a2 int32
	var T, U, a3, a4, fs, cq, cr, ft, fu, aq, cs, fv, a5, fw, ar, as int32
	var fx, fy, ct, fz, cu, cv, cw, fA, fB, fC, fD, fE, fF, at, fG, fH int32
	var fI, cx, fJ, a6, fK, cy, fL, au, fM, fN, a7, fO, av, aw, fP, fQ int32
	var fR, a8, fS, a9, ax, fT, w, fU, fV, fW, fX, fY, V, fZ, f0, f1 int32
	var f2, f3, ba, bb, cz, cA, cB, f4, f5, f6, f7, f8, f9, ga, bc, gb int32
	var gc, cC, bd, be, gd, cD, cE, cF, cG, I, bf, bg, bh, cH, ge, cI int32
	var gf, bi, cJ, ay, bj, bk, W, bl, gg, cK, cL, gh, gi, az, gj, X int32
	var gk, cM, gl, cN, gm, cO, cP, gn, gp, gq, gr, gs, gt, Y, gu, gv int32
	var gw, cQ, gx, bm, gy, bn, bo, bp, gz, gA, gB, cR, aA, aB, aC, gC int32
	var bq, aD, br, cS, gD, cT, cU, cV, aE, aF, aG, bs, gE, gF, gG, bt int32
	var gH, bu, cW, cX, cY, gI, cZ, Z, J, aH, bv, gJ, gK, gL, c0, aI int32
	var aJ, gM, c1, gN, gO, gP, gQ, gR, K, gS, gT, gU, gV, gW, gX, bw int32
	var bx, by, bz, aa, c2, gY, gZ, g0, g1, g2, g3, g4, c3, g5, g6, bA int32
	var bB, g7, c4, g8, g9, c5, ha, hb, hc, hd, he, hf, hg, L, hh, hi int32
	var hj, c6, hk, c7, hl, c8, c9, hm, hn, da, bC, db, ho, dc, dd, aK int32
	var bD, hp, hq, hr, de, df, dg, dh, di, dj, hs, i, j, k, l, n int32
	var o, p, q, ht, hu, hv, hw, hx, hy, r, hz, hA, hB int32
	B = 0
	dk = m.G1
	if dk == 2 {
		goto o
	}
	bE = l0
	ab = l1
	x = l2
	y = l3
	N = l4
	bF = B
	aL = B
	bG = B
	O = B
	bH = B
p:
	dz = m.G1
	if dz == 2 {
		goto q
	}
	e = B
r:
	dG = m.G1
	if dG == 0 {
		goto s
	}
	C = bE
	aO = ab
	d = bF
	s = bG
	ad = bH
t:
	dK = m.G1
	bJ = 0
	if base.B2i32(dK == bJ)|base.B2i32(e == bJ) != 0 {
		goto u
	}
	c = aL
v:
	ef = m.G1
	if ef != 0 {
		goto w
	}
	af = 2
x:
	eg = m.G1
	if eg == 0 {
		goto y
	}
z:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	b0 = af
B:
	P = b0
g:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	eW = m.G1
	if eW == 0 {
		goto E
	}
	b2 = C
	b3 = P
	b4 = x
	f = O
F:
	Q = b2
	A = b3
	h = b4
	b5 = y
	b6 = N
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = m.G1
	if eX == 0 {
		goto H
	}
	ak = b5
	u = b6
I:
	eY = m.G1
	if eY == 0 {
		goto J
	}
	al = Q
	D = ak
K:
	e3 = m.G1
	if e3 == 0 {
		goto L
	}
	R = al
	E = A
	v = h
M:
	e5 = m.G1
	if R != 0 {
		goto N
	}
	ce = 1
O:
	if ce != 0 {
		goto P
	}
	cy = R
Q:
	fL = m.G1
	if fL != 0 {
		goto R
	}
	au = base.B2i32(E != 1)
S:
	fM = m.G1
	if fM == 0 {
		goto T
	}
	av = au
	aw = E
U:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	a8 = av
W:
	fS = m.G1
	if fS == 0 {
		aA = a8
		aB = aw
		aC = v
		goto d
	}
	a9 = a8
	ax = aw
X:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
	bm = a9
Z:
	gy = m.G1
	if gy == 0 {
		aA = bm
		aB = ax
		aC = v
		goto d
	}
	bn = bm
	bo = ax
	bp = v
aa:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	cR = bn
ac:
	aA = cR
	aB = bo
	aC = bp
d:
	gC = m.G1
	if gC == 0 {
		goto ad
	}
	bq = aA
	aD = aB
	br = aC
	cS = D
ae:
	gD = m.G1
	if gD == 0 {
		goto af
	}
	cV = cS
ag:
	aE = bq
	aF = aD
	aG = br
	bs = cV
ah:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
	bt = bs
aj:
	gH = m.G1
	if gH == 0 {
		df = aE
		dg = aF
		dh = aG
		di = bt
		dj = u
		goto ak
	}
	bu = aE
	cW = aF
	cX = aG
	cY = bt
al:
	gI = m.G1
	if gI != 0 {
		goto am
	}
	cZ = bu
an:
	Z = bu
	J = cW
	aH = cX
	bv = cZ
ao:
	gJ = m.G1
	if gJ == 0 {
		goto ap
	}
	aI = bv
	aJ = u
aq:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
	c7 = aI
as:
	hl = m.G1
	if hl == 0 {
		goto at
	}
	aK = c7
	bD = aJ
au:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
	de = aK
aw:
	df = Z
	dg = J
	dh = aH
	di = de
	dj = bD
ak:
	hs = m.G1
	if hs == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 40
	do = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+20))
	du = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = dp
	ab = dy
	x = dq
	y = dr
	N = ds
	bF = dt
	aL = dv
	bG = du
	O = dw
	bH = dx
	goto p
a:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = q
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = ad
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 40
	m.StepsLeft = b
	return 0
q:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	e = dF
	goto r
s:
	dH = m.G0
	aM = dH - 32
	m.G0 = aM
	dI = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = ac
	bI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bI&8192 != 0 {
		goto ay
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	aN = dJ
az:
	C = aN + 1
	aO = aN
	d = aM
	s = ac
	ad = dI
	goto t
ay:
	aN = int32(uint32(bI)>>15) & 127
	goto az
u:
	bK = 0
	dL = m.G1
	if dL == 2 {
		goto aA
	}
	ae = C
	bM = bK
aB:
	dS = m.G1
	if dS == 2 {
		goto aC
	}
	bN = bK
aD:
	dZ = m.G1
	if dZ == 0 {
		goto aE
	}
	aP = bM
aF:
	d1 = m.G1
	bO = 0
	if base.B2i32(d1 == bO)|base.B2i32(bN == bO) != 0 {
		goto aG
	}
	bP = ae
aH:
	d4 = m.G1
	if d4 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ee = m.G1
	if ee == 1 {
		i = C
		j = aO
		k = x
		l = y
		n = N
		o = aL
		p = O
		q = 0
		goto a
	}
	c = bR
	goto v
aA:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bL)))
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ae = dQ
	bM = dR
	goto aB
aJ:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ae
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aP
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	bR = 0
	goto h
aC:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bN = dY
	goto aD
aE:
	d0 = *(*int32)(unsafe.Add(a, _consts[21]))
	aP = d0
	goto aF
aG:
	m.StepsLeft = b - 1
	d2 = Fn3964(m, aP, ae)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aJ
	}
	bP = d2
	goto aH
aI:
	bR = bP
	goto h
w:
	af = aO
	goto x
y:
	switch x {
	case 0:
		P = af
		goto g
	case 1:
		goto aK
	default:
	}
	goto z
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	P = eh
	goto g
A:
	aQ = 0
	ej = m.G1
	if ej == 2 {
		goto aL
	}
	z = x
	ah = y
	bS = aQ
	aR = aQ
aM:
	es = m.G1
	if es == 2 {
		goto aN
	}
	aS = aQ
aO:
	ez = m.G1
	if ez == 0 {
		goto aP
	}
	ai = bS
aQ:
	eB = m.G1
	bT = 0
	if base.B2i32(eB == bT)|base.B2i32(aS == bT) != 0 {
		goto aR
	}
	t = ai
aS:
	eE = m.G1
	if eE != 0 {
		goto aT
	}
	aT = base.B2i32(z <= 0)
aU:
	eF = m.G1
	if eF == 0 {
		goto aV
	}
aW:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aS == 1) != 0 {
		goto aX
	}
aY:
	eI = m.G1
	if eI == 0 {
		goto aZ
	}
e:
	eJ = m.G1
	if eJ == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = 1
	eT = m.G1
	if eT == bZ {
		i = C
		j = af
		k = x
		l = y
		n = N
		o = c
		p = O
		q = bZ
		goto a
	}
	b0 = aU
	goto B
aL:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 16
	en = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	ep = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	er = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	z = eo
	ah = er
	bS = ep
	aR = eq
	goto aM
i:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bY
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = z
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bX
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 16
	aU = 0
	goto f
aN:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aS = ey
	goto aO
aP:
	eA = *(*int32)(unsafe.Add(a, _consts[21]))
	ai = eA
	goto aQ
aR:
	m.StepsLeft = b - 1
	eC = Fn3964(m, ai, z)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		bW = ai
		bX = aR
		bY = 0
		goto i
	}
	t = eC
	goto aS
aT:
	aT = aR
	goto aU
aV:
	if aT != 0 {
		goto e
	}
	if ah == 0 {
		goto e
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3968(m, t, 0, z, ah, t)
	a = m.M
	b = m.StepsLeft
	bU = 1
	eH = m.G1
	if eH == bU {
		bW = t
		bX = aT
		bY = bU
		goto i
	}
	goto aY
aZ:
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if bV&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t+12))) = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bV&-4161537 | z<<15
	aU = t
	goto f
a0:
	aU = t
	goto f
C:
	m.StepsLeft = b - 1
	Fn3981(m, c, 0, P)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = C
		j = P
		k = x
		l = y
		n = N
		o = c
		p = O
		q = 2
		goto a
	}
	goto D
E:
	b1 = 0
	b2 = s + 12
	b3 = b1
	b4 = b1
	f = s + 20
	goto F
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = b7
	u = b7 & 8192
	goto I
J:
	if u == 0 {
		goto a1
	}
	ca = base.B2i32(uint32(h) < uint32(int32(uint32(ak)>>15)&127))
	if uint32(h) < uint32(int32(uint32(ak)>>15)&127) {
		bq = Q
		aD = A
		br = h
		cS = ca
		goto ae
	}
	cb = ca
a2:
	al = base.B2i32(ad != 2)
	D = cb
	goto K
a1:
	b8 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	eZ = base.B2i32(b8 <= h)
	if b8 <= h {
		cb = eZ
		goto a2
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b9 = *(*int32)(unsafe.Add(a, uint32(e0+A)))
	e1 = base.B2i32(b9 == 2)
	if b9 == 2 {
		aE = Q
		aF = A
		aG = h
		bs = e1
		goto ah
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = Q
	J = A
	aH = h
	bv = e2
	goto ao
L:
	if al != 0 {
		bn = al
		bo = A
		bp = h
		goto aa
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = cc & 8192
	if cd != 0 {
		goto a3
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aV = e4
a4:
	R = base.B2i32(aV < 2)
	E = aV
	v = cd
	goto M
a3:
	aV = int32(uint32(cc)>>15) & 127
	goto a4
N:
	ce = e5
	goto O
P:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 3) != 0 {
		goto a5
	}
	a6 = R
a6:
	fK = m.G1
	if fK == 0 {
		aA = a6
		aB = E
		aC = v
		goto d
	}
	cy = a6
	goto Q
a5:
	F = 0
	e7 = m.G1
	if e7 == 2 {
		goto a7
	}
	aW = c
	cf = F
	cg = F
	ch = F
a8:
	fg = m.G1
	if fg == 2 {
		goto a9
	}
	aX = F
ba:
	fn = m.G1
	if fn == 0 {
		goto bb
	}
	G = aW
	H = cf
	cm = F
	aZ = cg
	ao = ch
	cn = F
bc:
	fq = m.G1
	if fq == 0 {
		goto bd
	}
	a3 = G
	a4 = H
be:
	fs = m.G1
	cq = 0
	if base.B2i32(fs == cq)|base.B2i32(aX == cq) != 0 {
		goto bf
	}
bg:
	fu = m.G1
	if fu == 0 {
		goto bh
	}
	aq = a3
	cs = a4
bi:
	fv = m.G1
	if fv != 0 {
		goto bj
	}
	a5 = ao + 12
bk:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aX == 1) != 0 {
		goto bl
	}
	ct = aq
bm:
	fz = m.G1
	if fz == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fJ = m.G1
	if fJ == 1 {
		i = R
		j = E
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 3
		goto a
	}
	a6 = cx
	goto a6
a7:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(am)))
	fd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(am)+12))
	aW = fc
	cf = fd
	cg = ff
	ch = fe
	goto a8
k:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cw
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cu
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aZ
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cx = 0
	goto j
a9:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aX = fm
	goto ba
bb:
	fo = m.G0
	ci = 16
	an = fo - ci
	m.G0 = an
	aY = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aW
	fp = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	cj = *(*int32)(unsafe.Add(a, uint32(fp+ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = ck & 2147418113
	G = cj
	H = cl
	cm = base.B2i32(cl == 858980353)
	aZ = aY
	ao = an
	cn = ck
	goto bc
bd:
	if cm != 0 {
		T = G
		U = H
		goto b
	}
	if H == 1145307137 {
		T = G
		U = H
		goto b
	}
	if cn&2 == 0 {
		goto bo
	}
	ap = G
	S = H
bp:
	if S == 858980353 {
		T = ap
		U = S
		goto b
	}
	a1 = base.B2i32(S == 1145307137)
	if S == 1145307137 {
		T = ap
		U = a1
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	if a2 != 0 {
		aq = a2
		cs = a1
		goto bi
	}
	T = a2
	U = a1
b:
	a3 = T
	a4 = U
	goto be
bo:
	co = G
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(co-4)))
	a0 = fr & -4
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cp&2 == 0 {
		co = a0
		goto bq
	}
	ap = a0
	S = cp & 2147418113
	goto bp
bf:
	cr = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, cr)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		cu = a3
		cv = a4
		cw = cr
		goto k
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	a5 = cs
	goto bk
bl:
	ar = 1
	as = 0
	m.StepsLeft = b - 1
	fx = Fn11032(m, aZ, aq, ar, a5, as, as, as, as, ar)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == ar {
		cu = aq
		cv = a5
		cw = ar
		goto k
	}
	ct = fx
	goto bm
bn:
	m.G0 = ao + 16
	cx = ct
	goto j
R:
	au = cy
	goto S
T:
	if au != 0 {
		a9 = au
		ax = E
		goto X
	}
	if v != 0 {
		goto br
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a7 = fN
bs:
	fO = *(*int32)(unsafe.Add(a, uint32(a7)))
	av = fO
	aw = a7
	goto U
br:
	a7 = c + 12
	goto bs
V:
	m.StepsLeft = b - 1
	fQ = Fn11033(m, av)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		i = av
		j = aw
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 4
		goto a
	}
	a8 = fQ
	goto W
Y:
	w = 0
	fU = m.G1
	if fU == 2 {
		goto bt
	}
	ba = w
	bb = w
	cz = w
	cA = w
	cB = w
bu:
	f4 = m.G1
	if f4 == 2 {
		goto bv
	}
	bc = w
bw:
	gb = m.G1
	if gb == 0 {
		goto bx
	}
	cG = w
	I = cz
	bf = cA
	bg = w
	bh = cB
	cH = w
by:
	ge = m.G1
	if ge == 0 {
		goto bz
	}
	bl = I
bA:
	gg = m.G1
	cK = 0
	if base.B2i32(gg == cK)|base.B2i32(bc == cK) != 0 {
		goto bB
	}
bC:
	gi = m.G1
	if gi == 0 {
		goto bD
	}
	az = bl
bE:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bc == 1) != 0 {
		goto bF
	}
	cN = az
bG:
	gm = m.G1
	if gm == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gx = m.G1
	if gx == 1 {
		i = a9
		j = ax
		k = v
		l = D
		n = u
		o = c
		p = f
		q = 5
		goto a
	}
	bm = cQ
	goto Z
bt:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(V)))
	f0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ba = fZ
	bb = f0
	cz = f1
	cA = f3
	cB = f2
	goto bu
m:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = cP
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bf
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 20
	cQ = 0
	goto l
bv:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bc = ga
	goto bw
bx:
	gc = m.G0
	cC = 16
	bd = gc - cC
	m.G0 = bd
	be = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = be
	gd = *(*int32)(unsafe.Add(a, uint32(be+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(gd+cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = cE & 2147418113
	cG = base.B2i32(cF == 858980353)
	I = cD
	bf = be
	bg = cF
	bh = bd
	cH = cE
	goto by
bz:
	if cG != 0 {
		W = I
		goto c
	}
	if bg == 1145307137 {
		W = I
		goto c
	}
	if cH&2 == 0 {
		goto bI
	}
	ay = I
	bj = bg
bJ:
	if bj == 858980353 {
		W = ay
		goto c
	}
	if bj == 1145307137 {
		W = ay
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	if bk != 0 {
		az = bk
		goto bE
	}
	W = bk
c:
	bl = W
	goto bA
bI:
	cI = I
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cI-4)))
	bi = gf & -4
	cJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cJ&2 == 0 {
		cI = bi
		goto bK
	}
	ay = bi
	bj = cJ & 2147418113
	goto bJ
bB:
	cL = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, cL)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		cO = bl
		cP = cL
		goto m
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	X = 0
	m.StepsLeft = b - 1
	gk = Fn11032(m, bf, az, ba, bb, X, X, X, X, X)
	a = m.M
	b = m.StepsLeft
	cM = 1
	gl = m.G1
	if gl == cM {
		cO = az
		cP = cM
		goto m
	}
	cN = gk
	goto bG
bH:
	m.G0 = bh + 16
	cQ = cN
	goto l
ab:
	m.StepsLeft = b - 1
	gA = Fn3984(m, ad, c)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		i = bn
		j = bo
		k = bp
		l = D
		n = u
		o = c
		p = f
		q = 6
		goto a
	}
	cR = gA
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 20
	m.G0 = d + 32
	m.StepsLeft = b
	return 2
af:
	cT = *(*int32)(unsafe.Add(a, uint32(aD+s+12)))
	cU = base.B2i32(cT != 2)
	if cT != 2 {
		bu = bq
		cW = aD
		cX = br
		cY = cU
		goto al
	}
	cV = cU
	goto ag
ai:
	m.StepsLeft = b - 1
	gF = Fn3984(m, c, 2)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		i = aE
		j = aF
		k = aG
		l = bs
		n = u
		o = c
		p = f
		q = 7
		goto a
	}
	bt = gF
	goto aj
am:
	cZ = cY
	goto an
ap:
	gK = *(*int32)(unsafe.Add(a, uint32(J+bv)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gK
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	gL = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(d))) = gL
	c0 = d + 12
	aI = c0
	aJ = c0
	goto aq
ar:
	c1 = 0
	gN = m.G1
	if gN == 2 {
		goto bL
	}
	bw = 2319
	bx = aI
	by = 2320
	bz = aJ
	aa = d
	c2 = c1
bM:
	gY = m.G1
	if gY == 2 {
		goto bN
	}
	c3 = c1
bO:
	g5 = m.G1
	if g5 == 0 {
		goto bP
	}
	bB = c2
bQ:
	g7 = m.G1
	c4 = 0
	if base.B2i32(g7 == c4)|base.B2i32(c3 == c4) != 0 {
		goto bR
	}
	c5 = aa
bS:
	ha = m.G1
	if ha == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hk = m.G1
	if hk == 1 {
		i = Z
		j = J
		k = aH
		l = aI
		n = aJ
		o = c
		p = f
		q = 8
		goto a
	}
	c7 = c6
	goto as
bL:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 24
	gR = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(K)))
	gT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bw = gS
	bx = gT
	by = gU
	bz = gV
	aa = gW
	c2 = gX
	goto bM
bU:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bB
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 24
	c6 = 0
	goto n
bN:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	c3 = g4
	goto bO
bP:
	g6 = m.G0
	bA = g6 - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = aa
	bB = bA
	goto bQ
bR:
	m.StepsLeft = b - 1
	g8 = Fn5250(m, bw, bx, by, bz, aa)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto bU
	}
	c5 = g8
	goto bS
bT:
	m.G0 = bB + 16
	c6 = c5
	goto n
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = base.B2i32(c8 != 10)
	if c9 == 0 {
		goto bV
	}
	dc = c8
	dd = c9
bW:
	aK = dc
	bD = dd
	goto au
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if hm&32 != 0 {
		goto bX
	}
	hn = *(*int32)(unsafe.Add(a, uint32(f)))
	da = hn
bY:
	bC = 2
	*(*int32)(unsafe.Add(a, uint32(da+J))) = bC
	db = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = db
	ho = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bC
	dc = bC
	dd = ho
	goto bW
bX:
	da = Z
	goto bY
av:
	m.StepsLeft = b - 1
	hq = Fn3984(m, c, aK)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		i = Z
		j = J
		k = aH
		l = aK
		n = bD
		o = c
		p = f
		q = 9
		goto a
	}
	de = hq
	goto aw
ax:
	Q = df
	A = dg + 4
	h = dh + 1
	b5 = di
	b6 = dj
	goto G
}
func Fn5432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, dJ, dK, dL, dM, dN, h, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, e, c, ck, aF, cl, E, F, G, H, y, dY, dZ, d0, d1, d2 int32
	var d3, d4, i, d5, d6, bs, aG, f, d7, aH, d8, cm, cn, co, bt, d9 int32
	var ab, ac, ea, cp, eb, cq, ec, ed, bu, ee, ad, ef, bv, eg, eh, ei int32
	var ej, ek, ae, el, em, en, eo, ep, aI, bw, bx, by, bz, eq, er, es int32
	var et, eu, ev, ew, ex, cr, cs, ey, ez, ct, eA, eB, eC, eD, eE, eF int32
	var eG, af, eH, eI, eJ, cu, cv, eK, bA, eL, aJ, eM, bB, eN, eO, eP int32
	var eQ, eR, cw, eS, eT, aK, cx, eU, eV, eW, eX, eY, eZ, e0, cy, e1 int32
	var cz, I, cA, e2, e3, e4, cB, e5, e6, bC, e7, cC, e8, e9, fa, fb int32
	var fc, fd, fe, cD, ff, fg, fh, cE, fi, cF, fj, fk, cG, aL, bD, bE int32
	var fl, aM, fm, fn, fo, fp, fq, aN, fr, fs, ft, fu, d, cH, cI, ag int32
	var fv, fw, fx, fy, fz, fA, fB, R, fC, fD, cJ, cK, aO, bF, fE, cL int32
	var bG, fF, cM, fG, fH, j, fI, aP, fJ, aQ, cN, cO, ah, bH, fK, fL int32
	var cP, fM, ai, fN, fO, fP, aR, aS, fQ, fR, fS, cQ, J, S, T, U int32
	var fT, fU, fV, aT, fW, fX, fY, cR, fZ, aj, ak, al, am, an, f0, f1 int32
	var f2, f3, f4, f5, aU, f6, f7, f8, cS, f9, ao, ga, cT, gb, gc, bI int32
	var cU, bJ, cV, cW, cX, cY, aV, z, ap, k, aW, aX, V, gd, cZ, ge int32
	var gf, gg, c0, W, gh, c1, c2, gi, gj, aq, aY, bK, gk, c3, bL, A int32
	var ar, c4, aZ, gl, g, c5, B, C, K, L, X, bM, bN, a0, gm, as int32
	var at, c6, c7, a1, au, c8, av, c9, a2, da, a3, bO, gn, gp, a4, gq int32
	var gr, gs, gt, gu, N, gv, gw, gx, gy, gz, gA, gB, bP, O, bQ, bR int32
	var db, dc, dd, gC, gD, gE, gF, gG, gH, gI, de, gJ, bS, bT, gK, df int32
	var D, dg, a5, dh, gL, gM, bU, gN, a6, di, dj, gO, bV, a7, gP, dk int32
	var bW, gQ, dl, gR, gS, dm, gT, dn, bX, do, a8, gU, gV, bY, gW, gX int32
	var gY, gZ, g0, g1, g2, P, g3, g4, g5, dp, g6, dq, a9, bZ, b0, b1 int32
	var g7, ba, bb, bc, bd, g8, b2, b3, g9, dr, be, b4, b5, b6, b7, b8 int32
	var b9, ca, ha, hb, bf, hc, hd, he, Y, aw, ax, ay, az, aA, aB, aC int32
	var aD, hf, ds, cb, bg, Z, bh, bi, bj, aa, bk, Q, hg, hh, aE, dt int32
	var hi, du, hj, hk, hl, hm, hn, bl, ho, hp, hq, hr, bm, cc, cd, dv int32
	var hs, ht, hu, hv, hw, hx, hy, dw, hz, hA, hB, ce, cf, hC, dx, hD int32
	var hE, dy, hF, hG, hH, hI, hJ, hK, hL, bn, hM, hN, hO, dz, hP, cg int32
	var hQ, dA, hR, bo, hS, dB, hT, hU, hV, hW, hX, bp, hY, hZ, h0, h1 int32
	var bq, ch, ci, dC, h2, h3, h4, h5, h6, h7, h8, dD, h9, ia, cj, ib int32
	var dE, ic, id, dF, ie, ig, ih, ii, ij, ik, il, br, im, in, io, dG int32
	var ip, dH, dI, iq, o, p, q, r, s, t, u, v, w, x, ir, is int32
	var it, iu, iv, iw, l, ix, iy, iz int32
	n = 0
	dJ = m.G1
	if dJ == 2 {
		goto q
	}
	e = l0
	c = l1
	ck = n
	aF = n
	cl = n
	E = n
	F = n
	G = n
	H = n
	y = n
r:
	dY = m.G1
	if dY == 2 {
		goto s
	}
	i = n
t:
	d5 = m.G1
	if d5 == 0 {
		goto u
	}
	aG = ck
	f = cl
v:
	d7 = m.G1
	if d7 == 0 {
		goto w
	}
	aH = aG
x:
	d8 = m.G1
	if d8 == 0 {
		goto y
	}
	ab = aH
	ac = aF
z:
	ea = m.G1
	if ac != 0 {
		goto A
	}
	cp = 1
B:
	if cp != 0 {
		goto C
	}
	ad = ac
D:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	bA = e
F:
	eL = m.G1
	if eL == 0 {
		goto G
	}
	aJ = bA
H:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	cF = aJ
J:
	fj = m.G1
	if fj == 0 {
		goto K
	}
	cG = cF
L:
	aL = cG
	bD = ab
	bE = ad
M:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	ao = aL
O:
	ga = m.G1
	if ga == 0 {
		goto P
	}
	aV = ao
	z = bD
	ap = bE
	k = E
	aW = F
	aX = G
	V = H
Q:
	gd = m.G1
	if aX != 0 {
		goto R
	}
	cZ = 1
S:
	if cZ != 0 {
		goto T
	}
	W = aW
U:
	gh = m.G1
	if gh == 0 {
		goto V
	}
	g = aV
	c5 = ap
	B = aX
	C = V
	K = y
W:
	L = c
	X = z
	bM = c5
	bN = k
	a0 = W
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = m.G1
	if gm|C == 0 {
		goto Y
	}
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(i == 5) != 0 {
		goto Z
	}
	dq = X
aa:
	a9 = dq
	bZ = bM
	b0 = bN
	b1 = a0
ab:
	g7 = m.G1
	if g7|a9 == 0 {
		Y = g
		aw = L
		ax = a9
		ay = bZ
		az = b0
		aA = b1
		aB = B
		aC = C
		aD = K
		goto c
	}
	ba = a9
	bb = bZ
	bc = b0
	bd = b1
ac:
	g8 = m.G1
	if g8 == 0 {
		goto ad
	}
	b3 = L
ae:
	g9 = m.G1
	if g9 == 0 {
		cb = g
		bg = b3
		Z = ba
		bh = bb
		bi = bc
		bj = bd
		aa = B
		bk = C
		Q = K
		goto e
	}
	dr = g
	be = b3
	b4 = ba
	b5 = bb
	b6 = bc
	b7 = bd
	b8 = B
	b9 = C
	ca = K
af:
	ha = m.G1
	if ha == 0 {
		goto ag
	}
	bf = dr
ah:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(i == 6) != 0 {
		goto ai
	}
aj:
	he = m.G1
	if he == 0 {
		goto ak
	}
	Y = bf
	aw = be
	ax = b4
	ay = b5
	az = b6
	aA = b7
	aB = b8
	aC = b9
	aD = ca
c:
	hf = m.G1
	if hf != 0 {
		goto al
	}
	ds = Y
am:
	cb = Y
	bg = aw
	Z = ds
	bh = ay
	bi = az
	bj = aA
	aa = aB
	bk = aC
	Q = aD
e:
	hg = m.G1
	hh = m.G1
	if hh != 0 {
		goto an
	}
	aE = base.B2i32(Z != Q)
ao:
	if aE != 0 {
		goto ap
	}
	dt = 1
aq:
	if dt != 0 {
		goto ar
	}
	dA = aE
as:
	hR = m.G1
	if hR != 0 {
		goto at
	}
	bo = Z - Q
au:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(i == 8) != 0 {
		goto av
	}
	dH = bo
aw:
	dI = dH
ax:
	iq = m.G1
	if iq == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 40
	dN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	dP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = dO
	c = dX
	ck = dP
	aF = dQ
	cl = dR
	E = dS
	F = dV
	G = dT
	H = dU
	y = dW
	goto r
a:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = x
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = w
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 40
	m.StepsLeft = b
	return 0
s:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	i = d4
	goto t
u:
	d6 = m.G0
	bs = d6 - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = e
	aG = base.B2i32(c < 0)
	f = bs
	goto v
w:
	if aG != 0 {
		dr = e
		be = c
		b4 = aG
		b5 = aF
		b6 = E
		b7 = F
		b8 = G
		b9 = H
		ca = y
		goto af
	}
	aH = base.B2i32(e == 0)
	goto x
y:
	if aH != 0 {
		bt = aH
		goto f
	}
	cm = e & 3
	if cm != 0 {
		bt = cm
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	co = base.B2i32(cn&31 == 5)
	if cn&31 == 5 {
		aL = e
		bD = co
		bE = aF
		goto M
	}
	bt = co
f:
	d9 = *(*int32)(unsafe.Add(a, _consts[24]))
	ab = bt
	ac = d9
	goto z
A:
	cp = ea
	goto B
C:
	eb = m.G1
	cq = 0
	if base.B2i32(eb == cq)|base.B2i32(i == cq) != 0 {
		goto az
	}
	bu = ac
aA:
	ee = m.G1
	if ee == 0 {
		goto aB
	}
aC:
	ad = bu
	goto D
az:
	m.StepsLeft = b - 1
	ec = Fn9946(m, 25246307, 7)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		o = e
		p = c
		q = ab
		r = ac
		s = E
		t = F
		u = G
		v = H
		w = y
		x = 0
		goto a
	}
	bu = ec
	goto aA
aB:
	*(*int32)(unsafe.Add(a, _consts[24])) = bu
	goto aC
E:
	bv = 0
	eg = m.G1
	if eg == 2 {
		goto aD
	}
	aI = e
	bw = ad
	bx = bv
	by = bv
	bz = e
aE:
	eq = m.G1
	er = m.G1
	if er == 2 {
		goto aF
	}
	cr = bv
aG:
	if base.B2i32(eq == 0)|base.B2i32(cr == 0) != 0 {
		goto aH
	}
	ct = aI
aI:
	eA = m.G1
	if eA == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cv = 1
	eK = m.G1
	if eK == cv {
		o = e
		p = c
		q = ab
		r = ad
		s = E
		t = F
		u = G
		v = H
		w = y
		x = cv
		goto a
	}
	bA = cu
	goto F
aD:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 20
	ek = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ae)))
	em = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	aI = el
	bw = em
	bx = en
	by = eo
	bz = ep
	goto aE
aK:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cs
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aI
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bz
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 20
	cu = 0
	goto g
aF:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cr = ex
	goto aG
aH:
	cs = 0
	m.StepsLeft = b - 1
	ey = Fn10849(m, aI, bw, bx, by, bz, cs)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aK
	}
	ct = ey
	goto aI
aJ:
	cu = ct
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bA
	aJ = f + 12
	goto H
I:
	bB = 0
	eN = m.G1
	if eN == 2 {
		goto aL
	}
	aK = aJ
	cx = bB
aM:
	eU = m.G1
	if eU == 2 {
		goto aN
	}
	cy = bB
aO:
	e1 = m.G1
	if e1 == 0 {
		goto aP
	}
	I = cx
	cA = bB
aQ:
	e2 = m.G1
	if e2 == 0 {
		goto aR
	}
aS:
	e4 = m.G1
	cB = 0
	if base.B2i32(e4 == cB)|base.B2i32(cy == cB) != 0 {
		goto aT
	}
	bC = I
aU:
	e7 = m.G1
	if e7 == 0 {
		goto aV
	}
aW:
	cC = bC
aX:
	e8 = m.G1
	if e8 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fi = m.G1
	if fi == 1 {
		o = aJ
		p = c
		q = ab
		r = ad
		s = E
		t = F
		u = G
		v = H
		w = y
		x = 2
		goto a
	}
	cF = cE
	goto J
aL:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cw)))
	eT = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aK = eS
	cx = eT
	goto aM
aZ:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aK
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = I
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	cE = 0
	goto h
aN:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cy = e0
	goto aO
aP:
	cz = *(*int32)(unsafe.Add(a, uint32(aK)))
	I = cz
	cA = base.B2i32(cz == 0)
	goto aQ
aR:
	if cA != 0 {
		goto i
	}
	if I&3 != 0 {
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if e3&31 == 5 {
		cC = I
		goto aX
	}
i:
	goto aS
aT:
	m.StepsLeft = b - 1
	e5 = Fn7622(m, I, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto aZ
	}
	bC = e5
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bC
	goto aW
aY:
	cE = cC
	goto h
K:
	fk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cG = fk
	goto L
N:
	aM = 0
	fm = m.G1
	if fm == 2 {
		goto a0
	}
	d = aL
	cH = aM
	cI = aM
	ag = aM
a1:
	fv = m.G1
	if fv == 2 {
		goto a2
	}
	R = aM
a3:
	fC = m.G1
	if fC == 0 {
		goto a4
	}
	aO = cH
	bF = cI
a5:
	fE = m.G1
	if aO != 0 {
		goto a6
	}
	cL = 1
a7:
	bG = 0
	fF = m.G1
	if base.B2i32(fF == bG)|base.B2i32(R == bG) != 0 {
		goto a8
	}
	cM = bG
a9:
	if cM != 0 {
		goto ba
	}
	j = bF
bb:
	fI = m.G1
	if fI != 0 {
		goto bc
	}
	aP = base.B2i32(j&-3 == 0)
bd:
	fJ = m.G1
	if fJ == 0 {
		goto be
	}
	ah = aP
	bH = ag
bf:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(R == 1) != 0 {
		goto bg
	}
	ai = bH
bh:
	fN = m.G1
	if fN == 0 {
		goto bi
	}
	aR = ah
	aS = j
bj:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(R == 2) != 0 {
		goto bk
	}
	cQ = d
bl:
	J = cQ
	S = aR
	T = aS
	U = ai
d:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(R == 3) != 0 {
		goto bm
	}
	aT = J
bn:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(R == 4) != 0 {
		goto bo
	}
	cR = aT
bp:
	fZ = m.G1
	if fZ == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f9 = m.G1
	if f9 == 1 {
		o = aL
		p = c
		q = bD
		r = bE
		s = E
		t = F
		u = G
		v = H
		w = y
		x = 3
		goto a
	}
	ao = cS
	goto O
a0:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 16
	fq = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(aN)))
	fs = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	d = fr
	cH = fu
	cI = ft
	ag = fs
	goto a1
b:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = an
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aj
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = am
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	cS = 0
	goto j
a2:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	R = fB
	goto a3
a4:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	cJ = 127
	cK = int32(uint32(fD)>>22) & cJ
	aO = base.B2i32(cK != cJ)
	bF = cK
	goto a5
a6:
	cL = fE
	goto a7
a8:
	cM = cL
	goto a9
ba:
	m.StepsLeft = b - 1
	fG = Fn4561(m, d)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		aj = d
		ak = aO
		al = bF
		am = ag
		an = 0
		goto b
	}
	j = fG
	goto bb
bc:
	aP = aO
	goto bd
be:
	if aP != 0 {
		J = d
		S = aP
		T = j
		U = ag
		goto d
	}
	m.StepsLeft = b - 1
	aQ = Fn4617(m)
	a = m.M
	b = m.StepsLeft
	if aQ == j {
		J = d
		S = aQ
		T = j
		U = ag
		goto d
	}
	m.StepsLeft = b - 1
	cN = Fn4623(m)
	a = m.M
	b = m.StepsLeft
	cO = base.B2i32(cN == 0)
	if cN == 0 {
		J = d
		S = aQ
		T = j
		U = cO
		goto d
	}
	ah = aQ
	bH = cO
	goto bf
bg:
	m.StepsLeft = b - 1
	fL = Fn9494(m, d)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fM = m.G1
	if fM == cP {
		aj = d
		ak = ah
		al = j
		am = bH
		an = cP
		goto b
	}
	ai = fL
	goto bh
bi:
	if ai != 0 {
		J = d
		S = ah
		T = j
		U = ai
		goto d
	}
	m.StepsLeft = b - 1
	fO = Fn4568(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fP = Fn4568(m, ah)
	a = m.M
	b = m.StepsLeft
	aR = fP
	aS = fO
	goto bj
bk:
	m.StepsLeft = b - 1
	fR = Fn9519(m, d, aS, aR)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		aj = d
		ak = aR
		al = aS
		am = ai
		an = 2
		goto b
	}
	cQ = fR
	goto bl
bm:
	m.StepsLeft = b - 1
	fU = Fn5398(m, J)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		aj = J
		ak = S
		al = T
		am = U
		an = 3
		goto b
	}
	aT = fU
	goto bn
bo:
	m.StepsLeft = b - 1
	fX = Fn9527(m, aT)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		aj = aT
		ak = S
		al = T
		am = U
		an = 4
		goto b
	}
	cR = fX
	goto bp
bq:
	cS = cR
	goto j
P:
	cT = ao + 16
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if gb&32 != 0 {
		goto br
	}
	bI = cT
bs:
	cU = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(cU))) = ao
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	cW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cX = 127
	cY = int32(uint32(cW)>>22) & cX
	aV = bJ
	z = cV + bI
	ap = cV
	k = bI
	aW = cY
	aX = base.B2i32(cY != cX)
	V = cW
	goto Q
br:
	gc = *(*int32)(unsafe.Add(a, uint32(cT)))
	bI = gc
	goto bs
R:
	cZ = gd
	goto S
T:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(i == 4) != 0 {
		goto bt
	}
	c0 = aW
bu:
	W = c0
	goto U
bt:
	m.StepsLeft = b - 1
	gf = Fn4561(m, aV)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		o = aV
		p = c
		q = z
		r = ap
		s = k
		t = aW
		u = aX
		v = V
		w = y
		x = 4
		goto a
	}
	c0 = gf
	goto bu
V:
	c1 = 0
	if W < c1 {
		aq = c1
		goto k
	}
	c2 = W & 16777215
	gi = *(*int32)(unsafe.Add(a, _consts[25]))
	if gi <= c2 {
		aq = 0
		goto k
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c2<<4)+uint32(_consts[26])))
	aq = gj
k:
	if uint32(z) <= uint32(k) {
		A = k
		ar = ap
		goto l
	}
	aY = k
	bK = ap
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if gk != 47 {
		A = aY
		ar = bK
		goto l
	}
	c3 = 1
	bL = bK - c3
	if bL != 0 {
		aY = aY + c3
		bK = bL
		goto bv
	}
	A = z
	ar = bL
l:
	c4 = 1
	if uint32(k+c4) < uint32(A) {
		goto bw
	}
	aZ = k
bx:
	gl = base.I32_div_s(z-A+1, int32(2))
	if gl < c {
		Y = A
		aw = c
		ax = z
		ay = ar
		az = k
		aA = W
		aB = aq
		aC = V
		aD = aZ
		goto c
	}
	if c == 0 {
		cb = A
		bg = c
		Z = z
		bh = ar
		bi = k
		bj = W
		aa = aq
		bk = V
		Q = aZ
		goto e
	}
	g = A
	c5 = ar
	B = aq
	C = base.B2i32(12582911 < uint32(V&532676608))
	K = aZ
	goto W
bw:
	aZ = A - c4
	goto bx
Y:
	as = X - 1
	at = X - 2
	c6 = a0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(as) < uint32(g) {
		Y = g
		aw = L
		ax = at
		ay = as
		az = at
		aA = c6
		aB = B
		aC = C
		aD = K
		goto c
	}
	c7 = 1
	a1 = at - c7
	au = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	c8 = as - c7
	if au == 47 {
		as = c8
		at = a1
		c6 = au
		goto by
	}
	av = at
	c9 = c8
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(av) < uint32(g) {
		Y = g
		aw = L
		ax = av
		ay = c9
		az = a1
		aA = au
		aB = B
		aC = C
		aD = K
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	da = av - 1
	if a2 != 47 {
		av = da
		c9 = a2
		goto bz
	}
	a3 = da + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a3) <= uint32(g) {
		a9 = a3
		bZ = a2
		b0 = a1
		b1 = au
		goto ab
	}
	bO = a3 - 1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if gn == 47 {
		a3 = bO
		goto bA
	}
	ba = bO + 1
	bb = a2
	bc = a1
	bd = au
	goto ac
Z:
	a4 = 0
	gq = m.G1
	if gq == 2 {
		goto bB
	}
	bP = g
	O = X
	bQ = 1
	bR = B
	db = a4
	dc = a4
	dd = a4
bC:
	gC = m.G1
	if gC == 2 {
		goto bD
	}
	de = a4
bE:
	gJ = m.G1
	if gJ == 0 {
		goto bF
	}
	bS = db
	bT = dc
bG:
	gK = m.G1
	if gK == 0 {
		goto bH
	}
	df = bT
bI:
	D = bP
	dg = bS
	a5 = df
	dh = dd
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = m.G1
	if gL == 0 {
		goto bK
	}
	bU = dg
bL:
	gN = m.G1
	if gN == 0 {
		goto bM
	}
	bV = bU
	a7 = dh
bN:
	gP = m.G1
	if a7 != 0 {
		goto bO
	}
	dk = 1
bP:
	bW = 0
	gQ = m.G1
	if base.B2i32(gQ == bW)|base.B2i32(de == bW) != 0 {
		goto bQ
	}
	dl = bW
bR:
	if dl != 0 {
		goto bS
	}
	dm = bV
bT:
	gT = m.G1
	if gT != 0 {
		goto bU
	}
	dn = dm + D
bV:
	bX = a5
	do = a7
	a8 = dn
bW:
	gU = m.G1
	if gU == 0 {
		goto bX
	}
bY:
	bY = bX
m:
	gW = m.G1
	if gW == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g6 = m.G1
	if g6 == 1 {
		o = g
		p = L
		q = X
		r = bM
		s = bN
		t = a0
		u = B
		v = C
		w = K
		x = 5
		goto a
	}
	dq = dp
	goto aa
bB:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 28
	gu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(N)))
	gw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(N)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(N)+24))
	gB = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bP = gv
	O = gB
	bQ = gw
	bR = gx
	db = gy
	dc = gz
	dd = gA
	goto bC
b0:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(P))) = D
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = a7
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 28
	dp = 0
	goto n
bD:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	de = gI
	goto bE
bF:
	bS = base.B2i32(uint32(O) <= uint32(bP))
	bT = 0
	goto bG
bH:
	if bS != 0 {
		bY = bT
		goto m
	}
	df = 0
	goto bI
bK:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bU = base.B2i32(gM != 47)
	goto bL
bM:
	if bU != 0 {
		bV = 1
		a7 = base.B2i32(bQ == 0)
		goto bN
	}
	a6 = D + 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(O) <= uint32(a6) {
		bY = a5
		goto m
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	dj = a6 + 1
	gO = base.B2i32(di == 47)
	if di == 47 {
		a6 = dj
		goto b1
	}
	bX = D
	do = gO
	a8 = dj - 1
	goto bW
bO:
	dk = gP
	goto bP
bQ:
	dl = dk
	goto bR
bS:
	m.StepsLeft = b - 1
	gR = Fn4604(m, D, O, bR)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto b0
	}
	dm = gR
	goto bT
bU:
	dn = D
	goto bV
bX:
	gV = base.B2i32(uint32(a8) < uint32(O))
	if uint32(a8) < uint32(O) {
		D = a8
		dg = gV
		a5 = bX
		dh = do
		goto bJ
	}
	goto bY
bZ:
	dp = bY
	goto n
ad:
	b2 = L - 1
	if b2 != 0 {
		L = b2
		X = ba
		bM = bb
		bN = bc
		a0 = bd
		goto X
	}
	b3 = b2
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	hb = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = hb
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5036(m, bf, 25296408, f)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		o = bf
		p = be
		q = b4
		r = b5
		s = b6
		t = b7
		u = b8
		v = b9
		w = ca
		x = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ds = ax
	goto am
an:
	aE = cb
	goto ao
ap:
	dt = hg
	goto aq
ar:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(i == 7) != 0 {
		goto b2
	}
	cg = aE
b3:
	hQ = m.G1
	if hQ == 0 {
		dI = cg
		goto ax
	}
	dA = cg
	goto as
b2:
	du = 0
	hj = m.G1
	if hj == 2 {
		goto b4
	}
	bm = 25348690
	cc = 1
	cd = aa
	dv = du
b5:
	hs = m.G1
	if hs == 2 {
		goto b6
	}
	dw = du
b7:
	hz = m.G1
	if hz == 0 {
		goto b8
	}
	ce = cd
	cf = dv
b9:
	hC = m.G1
	dx = 0
	if base.B2i32(hC == dx)|base.B2i32(dw == dx) != 0 {
		goto ca
	}
	dy = bm
cb:
	hF = m.G1
	if hF == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hP = m.G1
	if hP == 1 {
		o = aE
		p = bg
		q = Z
		r = bh
		s = bi
		t = bj
		u = aa
		v = bk
		w = Q
		x = 7
		goto a
	}
	cg = dz
	goto b3
b4:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 16
	hn = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(bl)))
	hp = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = ho
	cc = hp
	cd = hq
	dv = hr
	goto b5
cd:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = 0
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cf
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 16
	dz = 0
	goto o
b6:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	dw = hy
	goto b7
b8:
	hA = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	hB = Fn4557(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = hB
	cf = hA
	goto b9
ca:
	m.StepsLeft = b - 1
	hD = Fn9504(m, cf, bm, cc, ce)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		goto cd
	}
	dy = hD
	goto cb
cc:
	dz = dy
	goto o
at:
	bo = dA
	goto au
av:
	dB = 0
	hT = m.G1
	if hT == 2 {
		goto ce
	}
	bq = Q
	ch = bo
	ci = aa
	dC = dB
cf:
	h2 = m.G1
	if h2 == 2 {
		goto cg
	}
	dD = dB
ch:
	h9 = m.G1
	if h9 == 0 {
		goto ci
	}
	cj = dC
cj:
	ib = m.G1
	dE = 0
	if base.B2i32(ib == dE)|base.B2i32(dD == dE) != 0 {
		goto ck
	}
	dF = bq
cl:
	ie = m.G1
	if ie == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ip = m.G1
	if ip == 1 {
		o = bo
		p = bg
		q = Z
		r = bh
		s = bi
		t = bj
		u = aa
		v = bk
		w = Q
		x = 8
		goto a
	}
	dH = dG
	goto aw
ce:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 16
	hX = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(bp)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = hY
	ch = hZ
	ci = h0
	dC = h1
	goto cf
cn:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bq
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cj
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 16
	dG = 0
	goto p
cg:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dD = h8
	goto ch
ci:
	ia = *(*int32)(unsafe.Add(a, _consts[20]))
	cj = ia
	goto cj
ck:
	m.StepsLeft = b - 1
	ic = Fn9473(m, cj, bq, ch, ci)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		goto cn
	}
	dF = ic
	goto cl
cm:
	dG = dF
	goto p
ay:
	m.G0 = f + 16
	m.StepsLeft = b
	return dI
}
func Fn6382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cL, cM, cN, cO, cP, s, cQ, cR, cS, cT, cU, cV, cW, cX, p int32
	var d, T, bk, bl, az, aA, aB, cY, cZ, c0, c1, c2, c3, c4, f, c5 int32
	var c6, bm, U, c, c7, bn, c8, c9, bo, aC, bp, da, db, V, H, I int32
	var W, dc, bq, dd, br, aD, de, df, dg, dh, di, bs, dj, dk, C, bt int32
	var dl, dm, dn, do, dp, dq, dr, aE, ds, bu, X, bv, dt, Y, du, bw int32
	var dv, dw, aF, dx, J, bx, dy, dz, aG, dA, dB, by, dC, bz, dD, bA int32
	var bB, bC, dE, dF, dG, dH, dI, dJ, bD, dK, dL, dM, aH, dN, Z, dO int32
	var aI, q, aa, dP, bE, ab, ac, bF, bG, bH, bI, K, ad, ae, af, ag int32
	var dQ, dR, dS, dT, dU, dV, aJ, dW, dX, dY, ah, aK, aL, dZ, d0, d1 int32
	var d2, d3, d4, d5, aM, d6, bJ, d7, d8, aN, d9, bK, ea, eb, bL, bM int32
	var ec, ed, ee, ef, eg, eh, aO, ei, ej, ek, bN, el, em, ai, aP, bO int32
	var aQ, e, en, eo, bP, aR, bQ, ep, eq, aj, er, es, aS, bR, et, bS int32
	var eu, ev, ak, bT, bU, ew, bV, al, aT, ex, aU, ey, ez, eA, eB, eC int32
	var D, eD, eE, eF, eG, eH, eI, am, aV, aW, aX, aY, bW, eJ, eK, eL int32
	var eM, eN, eO, eP, bX, eQ, eR, aZ, eS, bY, eT, eU, bZ, eV, eW, eX int32
	var eY, eZ, e0, e1, E, e2, e3, e4, b0, e5, a0, e6, r, b1, e7, b2 int32
	var b3, L, t, an, e8, a1, N, e9, b4, fa, fb, fc, fd, fe, ff, fg int32
	var u, fh, fi, fj, fk, fl, fm, fn, b5, fo, b6, fp, fq, fr, b7, fs int32
	var ft, b8, b9, fu, fv, fw, fx, fy, fz, ca, fA, fB, fC, fD, fE, cb int32
	var fF, ao, fG, cc, fH, cd, a2, fI, a3, ap, ce, fJ, aq, a4, a5, fK int32
	var a6, fL, fM, fN, fO, fP, cf, fQ, fR, ar, cg, fS, fT, fU, fV, fW int32
	var fX, fY, ch, fZ, ci, A, cj, f0, f1, f2, ck, f3, f4, a7, f5, cl int32
	var f6, f7, f8, f9, ga, gb, gc, cm, gd, ge, gf, cn, gg, co, gh, gi int32
	var cp, a8, v, g, gj, cq, cr, a9, gk, gl, gm, ba, gn, O, as, at int32
	var gp, cs, P, w, x, gq, au, gr, gs, gt, ct, cu, y, av, Q, gu int32
	var gv, R, gw, cv, gx, gy, gz, bb, gA, cw, gB, aw, gC, gD, gE, cx int32
	var gF, cy, cz, cA, cB, cC, S, gG, ax, gH, gI, gJ, bc, gK, gL, gM int32
	var gN, gO, F, gP, gQ, gR, gS, gT, gU, bd, be, bf, ay, cD, cE, gV int32
	var gW, gX, gY, gZ, g0, g1, cF, g2, g3, bg, cG, bh, bi, g4, cH, g5 int32
	var g6, cI, g7, g8, g9, ha, hb, hc, hd, G, he, hf, hg, cJ, hh, cK int32
	var bj, hi, h, i, j, k, l, n, o, hj, hk, hl, hm, hn, ho, z int32
	var hp, hq, hr int32
	B = 0
	cL = m.G1
	if cL == 2 {
		goto q
	}
	p = l0
	d = l1
	T = l2
	bk = B
	bl = B
	az = B
	aA = B
	aB = B
r:
	cY = m.G1
	if cY == 2 {
		goto s
	}
	f = B
t:
	c5 = m.G1
	if c5 == 0 {
		goto u
	}
	U = bk
	c = bl
v:
	c7 = m.G1
	if c7 == 0 {
		goto w
	}
	V = U
	H = az
	I = aA
	W = aB
x:
	dc = m.G1
	if I != 0 {
		goto y
	}
	bq = 1
z:
	if bq == 0 {
		q = V
		aa = W
		goto e
	}
	dd = m.G1
	br = 0
	if base.B2i32(dd == br)|base.B2i32(f == br) != 0 {
		goto A
	}
	Z = W
B:
	dO = m.G1
	if dO == 0 {
		goto C
	}
	q = V
	aa = Z
e:
	dP = m.G1
	if dP == 0 {
		goto D
	}
	bG = p
	bH = H
	bI = I
E:
	K = bG
	ad = q
	ae = bH
	af = bI
	ag = aa
f:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	ai = K
	aP = ad
	bO = ae
	aQ = af
	e = ag
I:
	en = m.G1
	if en == 0 {
		goto J
	}
	aj = bO
K:
	er = m.G1
	if er == 0 {
		goto L
	}
	al = aP
	aT = aj
M:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
	a0 = al
O:
	e6 = m.G1
	if e6 == 0 {
		bj = a0
		goto g
	}
	r = a0
	b1 = aT
P:
	e7 = m.G1
	if e7 == 0 {
		goto Q
	}
	L = ai
	t = b1
	an = aQ
R:
	e8 = m.G1
	if e8 == 0 {
		goto S
	}
	N = an
T:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 3) != 0 {
		goto U
	}
	ao = L
V:
	fG = m.G1
	if fG == 0 {
		goto W
	}
	cd = ao
	a2 = N
X:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
	aq = cd
	a4 = t
	a5 = a2
Z:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	co = aq
ab:
	gh = m.G1
	if gh == 0 {
		goto ac
	}
	cp = a4
ad:
	a8 = co
	v = cp
	g = a5
h:
	gj = m.G1
	if gj == 0 {
		goto ae
	}
	a9 = a8
af:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(f == 5) != 0 {
		goto ag
	}
	ba = a9
ah:
	gn = m.G1
	if gn == 0 {
		P = ba
		w = v
		x = g
		goto b
	}
	O = ba
	as = v
	at = g
c:
	gp = m.G1
	if gp == 0 {
		goto ai
	}
	cs = O
aj:
	P = cs
	w = as
	x = at
b:
	gq = m.G1
	if gq == 0 {
		goto ak
	}
	au = P
al:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
an:
	gt = m.G1
	if gt == 0 {
		goto ao
	}
	y = au
	av = d
	Q = r
ap:
	gu = m.G1
	if gu == 0 {
		goto aq
	}
	R = av
ar:
	gw = m.G1
	if R != 0 {
		goto as
	}
	cv = 1
at:
	if cv != 0 {
		goto au
	}
	cw = R
av:
	gB = m.G1
	if gB != 0 {
		goto aw
	}
	aw = c + 28
ax:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
	cx = aw
az:
	gF = m.G1
	if gF == 0 {
		goto aA
	}
	cA = cx
	cB = Q
aB:
	cC = cA
	S = cB
aC:
	gG = m.G1
	if gG == 0 {
		goto aD
	}
	ax = cC
aE:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(f == 9) != 0 {
		goto aF
	}
aG:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 10) != 0 {
		goto aH
	}
	cK = S
aI:
	bj = cK
g:
	hi = m.G1
	if hi == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 32
	cP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	cR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	p = cQ
	d = cX
	T = cR
	bk = cS
	bl = cT
	az = cU
	aA = cV
	aB = cW
	goto r
a:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = o
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 32
	m.StepsLeft = b
	return 0
s:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto t
u:
	c6 = m.G0
	bm = c6 - 32
	m.G0 = bm
	U = base.B2i32(p <= 0)
	c = bm
	goto v
w:
	if U != 0 {
		K = p
		ad = U
		ae = az
		af = aA
		ag = aB
		goto f
	}
	bn = 2
	c8 = *(*int32)(unsafe.Add(a, uint32(p<<(uint(bn)%32)+d-4)))
	c9 = m.G0
	bo = 16
	aC = c9 - bo
	m.G0 = aC
	m.StepsLeft = b - 1
	bp = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bp
	da = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	m.StepsLeft = b - 1
	db = Fn10780(m, da)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + bo
	V = p
	H = c8
	I = base.B2i32(db == 0)
	W = bn
	goto x
y:
	bq = dc
	goto z
A:
	aD = 0
	de = m.G1
	if de == 2 {
		goto aK
	}
	C = H
	bt = aD
aL:
	dl = m.G1
	if dl == 2 {
		goto aM
	}
	aE = aD
aN:
	ds = m.G1
	if ds == 0 {
		goto aO
	}
	X = bt
	bv = aD
aP:
	dt = m.G1
	if dt == 0 {
		goto aQ
	}
	Y = X
aR:
	du = m.G1
	bw = 0
	if base.B2i32(du == bw)|base.B2i32(aE == bw) != 0 {
		goto aS
	}
	aF = C
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
	J = aF
	bx = Y
aV:
	dy = m.G1
	if dy == 0 {
		goto aW
	}
	aG = bx
aX:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(aE == 1) != 0 {
		goto aY
	}
	bz = J
aZ:
	dD = m.G1
	if dD == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dN = m.G1
	if dN == 1 {
		h = p
		i = d
		j = V
		k = H
		l = I
		n = W
		o = 0
		goto a
	}
	Z = aH
	goto B
aK:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	dk = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	C = dj
	bt = dk
	goto aL
i:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bC
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	aH = 0
	goto d
aM:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aE = dr
	goto aN
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	X = bu
	bv = bu & 32768
	goto aP
aQ:
	if bv != 0 {
		J = C
		bx = X
		goto aV
	}
	Y = int32(uint32(X)>>16) & 15
	goto aR
aS:
	m.StepsLeft = b - 1
	dv = Fn5956(m, C, Y)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bA = C
		bB = Y
		bC = 0
		goto i
	}
	aF = dv
	goto aT
aU:
	aH = aF
	goto d
aW:
	dz = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aG = dz
	goto aX
aY:
	m.StepsLeft = b - 1
	dB = Fn5956(m, J, aG)
	a = m.M
	b = m.StepsLeft
	by = 1
	dC = m.G1
	if dC == by {
		bA = J
		bB = aG
		bC = by
		goto i
	}
	bz = dB
	goto aZ
a0:
	aH = bz
	goto d
C:
	aI = p - 1
	if aI != 0 {
		q = aI
		aa = Z
		goto e
	}
	K = 0
	ad = aI
	ae = H
	af = I
	ag = Z
	goto f
D:
	bE = 1
	if uint32(bE) < uint32(q) {
		goto a1
	}
	ab = bE
a2:
	ac = base.B2i32(uint32(ab) < uint32(q))
	bF = base.B2i32(ab+ac == q)
	if ab+ac == q {
		ai = p
		aP = q
		bO = bF
		aQ = ac
		e = aa
		goto I
	}
	bG = q
	bH = bF
	bI = ac
	goto E
a1:
	ab = 2
	goto a2
F:
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	ah = K
	aK = 1
	aL = 3
a4:
	dZ = m.G1
	if dZ == 2 {
		goto a5
	}
	aM = 0
a6:
	d6 = m.G1
	bJ = 0
	if base.B2i32(d6 == bJ)|base.B2i32(aM == bJ) != 0 {
		goto a7
	}
	aN = ah
a8:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aM == 1) != 0 {
		goto a9
	}
ba:
	eb = m.G1
	if eb == 0 {
		goto bb
	}
bc:
	bN = 1
	el = m.G1
	if el == bN {
		h = K
		i = d
		j = ad
		k = ae
		l = af
		n = ag
		o = bN
		goto a
	}
	goto G
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dX = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ah = dW
	aK = dX
	aL = dY
	goto a4
j:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bM
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aL
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	goto bc
a5:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aM = d5
	goto a6
a7:
	m.StepsLeft = b - 1
	d7 = Fn10800(m, ah, aK, aL)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bL = ah
		bM = 0
		goto j
	}
	aN = d7
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5210(m, aN)
	a = m.M
	b = m.StepsLeft
	bK = 1
	ea = m.G1
	if ea == bK {
		bL = aN
		bM = bK
		goto j
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	eo = m.G0
	bP = 16
	aR = eo - bP
	m.G0 = aR
	m.StepsLeft = b - 1
	bQ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bQ
	ep = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	m.StepsLeft = b - 1
	eq = Fn10781(m, ep)
	a = m.M
	b = m.StepsLeft
	m.G0 = aR + bP
	aj = base.B2i32(eq != 0)
	goto K
L:
	if aj != 0 {
		r = aP
		b1 = aj
		goto P
	}
	es = m.G0
	aS = es - 16
	m.G0 = aS
	m.StepsLeft = b - 1
	bR = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bR
	et = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	m.StepsLeft = b - 1
	bS = Fn10805(m, et)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto bd
	}
	ak = 0
be:
	m.G0 = aS + 16
	bT = 0
	bU = base.B2i32(ak&1 == bT)
	if bU == bT {
		goto bf
	}
	m.StepsLeft = b - 1
	ew = Fn9954(m, ak)
	a = m.M
	b = m.StepsLeft
	bV = ew
bg:
	al = bV
	aT = bU
	goto M
bd:
	eu = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+32)))
	ak = ev
	goto be
bf:
	bV = ak<<8 | 14
	goto bg
N:
	aU = 0
	ey = m.G1
	if ey == 2 {
		goto bh
	}
	am = T
	aV = al
	aW = ai
	aX = d
	aY = aU
	bW = aU
bi:
	eJ = m.G1
	if eJ == 2 {
		goto bj
	}
	bX = aU
bk:
	eQ = m.G1
	if eQ == 0 {
		goto bl
	}
	aZ = bW
bm:
	eS = m.G1
	bY = 0
	if base.B2i32(eS == bY)|base.B2i32(bX == bY) != 0 {
		goto bn
	}
	bZ = am
bo:
	eV = m.G1
	if eV == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e5 = m.G1
	if e5 == 1 {
		h = ai
		i = d
		j = al
		k = aT
		l = aQ
		n = e
		o = 2
		goto a
	}
	a0 = b0
	goto O
bh:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 24
	eC = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	eE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(D)+20))
	am = eD
	aV = eE
	aW = eF
	aX = eG
	aY = eH
	bW = eI
	goto bi
bq:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aZ
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 24
	b0 = 0
	goto k
bj:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bX = eP
	goto bk
bl:
	m.StepsLeft = b - 1
	eR = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	aZ = eR
	goto bm
bn:
	m.StepsLeft = b - 1
	eT = Fn4870(m, am, aV, aW, aX, aY, aZ)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bq
	}
	bZ = eT
	goto bo
bp:
	b0 = bZ
	goto k
Q:
	b2 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b2
	b3 = 2
	L = b3
	t = b2
	an = base.B2i32(r != b3)
	goto R
S:
	if an != 0 {
		cd = L
		a2 = an
		goto X
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a1 == 2 {
		O = L
		as = t
		at = a1
		goto c
	}
	N = a1
	goto T
U:
	b4 = 0
	fa = m.G1
	if fa == 2 {
		goto br
	}
	u = N
bs:
	fh = m.G1
	if fh == 2 {
		goto bt
	}
	b5 = b4
bu:
	fo = m.G1
	if fo != 0 {
		goto bv
	}
	b6 = base.B2i32(u == 0)
bw:
	fp = m.G1
	if fp == 0 {
		goto bx
	}
by:
	fr = m.G1
	b7 = 0
	if base.B2i32(fr == b7)|base.B2i32(b5 == b7) != 0 {
		goto bz
	}
	b8 = u
bA:
	b9 = b8
bB:
	fu = m.G1
	if fu == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fF = m.G1
	if fF == 1 {
		h = L
		i = d
		j = r
		k = t
		l = N
		n = e
		o = 3
		goto a
	}
	ao = cb
	goto V
br:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	u = fg
	goto bs
bD:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + ca
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = u
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + ca
	cb = 0
	goto l
bt:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	b5 = fn
	goto bu
bv:
	b6 = b4
	goto bw
bx:
	if b6 != 0 {
		goto m
	}
	if u&3 != 0 {
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if fq&31 == 5 {
		b9 = u
		goto bB
	}
m:
	goto by
bz:
	m.StepsLeft = b - 1
	fs = Fn7625(m, u, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bD
	}
	b8 = fs
	goto bA
bC:
	cb = b9
	goto l
W:
	if ao != 2 {
		O = ao
		as = t
		at = N
		goto c
	}
	cc = d + 4
	fH = *(*int32)(unsafe.Add(a, uint32(cc)))
	a8 = cc
	v = t
	g = fH
	goto h
Y:
	if uint32(r) < 3 {
		O = t
		as = t
		at = a2
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	ap = 2
	ce = *(*int32)(unsafe.Add(a, uint32(d+8)))
	fJ = base.B2i32(a3 == ap)
	if a3 == ap {
		a8 = fJ
		v = ap
		g = ce
		goto h
	}
	aq = c + 16
	a4 = ap
	a5 = ce
	goto Z
aa:
	a6 = 0
	fL = m.G1
	if fL == 2 {
		goto bE
	}
	ar = aq
	cg = a6
bF:
	fS = m.G1
	if fS == 2 {
		goto bG
	}
	ch = a6
bH:
	fZ = m.G1
	if fZ == 0 {
		goto bI
	}
	A = cg
	cj = a6
bJ:
	f0 = m.G1
	if f0 == 0 {
		goto bK
	}
bL:
	f2 = m.G1
	ck = 0
	if base.B2i32(f2 == ck)|base.B2i32(ch == ck) != 0 {
		goto bM
	}
	a7 = A
bN:
	f5 = m.G1
	if f5 == 0 {
		goto bO
	}
bP:
	cl = a7
bQ:
	f6 = m.G1
	if f6 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gg = m.G1
	if gg == 1 {
		h = aq
		i = d
		j = r
		k = a4
		l = a5
		n = e
		o = 4
		goto a
	}
	co = cn
	goto ab
bE:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 8
	fP = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	fR = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	ar = fQ
	cg = fR
	goto bF
bS:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = A
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	cn = 0
	goto n
bG:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	ch = fY
	goto bH
bI:
	ci = *(*int32)(unsafe.Add(a, uint32(ar)))
	A = ci
	cj = base.B2i32(ci == 0)
	goto bJ
bK:
	if cj != 0 {
		goto o
	}
	if A&3 != 0 {
		goto o
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if f1&31 == 5 {
		cl = A
		goto bQ
	}
o:
	goto bL
bM:
	m.StepsLeft = b - 1
	f3 = Fn7622(m, A, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bS
	}
	a7 = f3
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	goto bP
bR:
	cn = cl
	goto n
ac:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = gi
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if g == 2 {
		P = -1
		w = v
		x = g
		goto b
	}
	cq = 0
	cr = base.B2i32(g&1 == cq)
	if cr != cq {
		a9 = cr
		goto af
	}
	P = g >> 1
	w = v
	x = g
	goto b
ag:
	m.StepsLeft = b - 1
	gl = Fn7407(m, g)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		h = a9
		i = d
		j = r
		k = v
		l = g
		n = e
		o = 5
		goto a
	}
	ba = gl
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	cs = -1
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	au = c + 16
	goto al
am:
	m.StepsLeft = b - 1
	Fn6509(m, T, r, d, e, au)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		h = au
		i = d
		j = r
		k = w
		l = x
		n = e
		o = 6
		goto a
	}
	goto an
ao:
	ct = 2
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cu == ct {
		bj = ct
		goto g
	}
	y = cu
	av = base.B2i32(e == 2)
	Q = 0
	goto ap
aq:
	if av != 0 {
		cC = av
		S = Q
		goto aC
	}
	gv = *(*int32)(unsafe.Add(a, _consts[28]))
	R = gv
	goto ar
as:
	cv = gw
	goto at
au:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(f == 7) != 0 {
		goto bT
	}
	bb = R
bU:
	gA = m.G1
	if gA == 0 {
		goto bV
	}
bW:
	cw = bb
	goto av
bT:
	m.StepsLeft = b - 1
	gy = Fn9946(m, 25222608, 5)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		h = y
		i = R
		j = Q
		k = w
		l = x
		n = e
		o = 7
		goto a
	}
	bb = gy
	goto bU
bV:
	*(*int32)(unsafe.Add(a, _consts[28])) = bb
	goto bW
aw:
	aw = cw
	goto ax
ay:
	m.StepsLeft = b - 1
	gD = Fn4452(m, e, 28502928, 0, -2, aw)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		h = y
		i = aw
		j = Q
		k = w
		l = x
		n = e
		o = 8
		goto a
	}
	cx = gD
	goto az
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cz = base.B2i32(cy != 10)
	cA = cz
	cB = cz & base.B2i32(cy&-3 != 0)
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(S)
	ax = c + 4
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn6510(m, ax, y)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		h = y
		i = ax
		j = S
		k = w
		l = x
		n = e
		o = 9
		goto a
	}
	goto aG
aH:
	bc = 0
	gK = m.G1
	if gK == 2 {
		goto bX
	}
	bd = 3262
	be = c
	bf = 3263
	ay = y
	cD = bc
	cE = bc
bY:
	gV = m.G1
	if gV == 2 {
		goto bZ
	}
	cF = bc
b0:
	g2 = m.G1
	if g2 == 0 {
		goto b1
	}
	bh = cD
	bi = cE
b2:
	g4 = m.G1
	cH = 0
	if base.B2i32(g4 == cH)|base.B2i32(cF == cH) != 0 {
		goto b3
	}
	cI = ay
b4:
	g7 = m.G1
	if g7 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hh = m.G1
	if hh == 1 {
		h = y
		i = ax
		j = S
		k = w
		l = x
		n = e
		o = 10
		goto a
	}
	cK = cJ
	goto aI
bX:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 24
	gO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(F)))
	gQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bd = gP
	be = gQ
	bf = gR
	ay = gS
	cD = gU
	cE = gT
	goto bY
b6:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bh
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 24
	cJ = 0
	goto p
bZ:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cF = g1
	goto b0
b1:
	g3 = m.G0
	bg = g3 - 16
	m.G0 = bg
	m.StepsLeft = b - 1
	cG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cG
	bh = cG
	bi = bg
	goto b2
b3:
	m.StepsLeft = b - 1
	g5 = Fn5253(m, bh, bd, be, bf, ay)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		goto b6
	}
	cI = g5
	goto b4
b5:
	m.G0 = bi + 16
	cJ = cI
	goto p
aJ:
	m.G0 = c + 32
	m.StepsLeft = b
	return bj
}
func Fn6918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bN, bO, bP, bQ, bR, d, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, z, F, h, S, a5, a6, G, a7, v, A, w, x, b4 int32
	var b5, b6, b7, b8, b9, ca, f, cb, cc, a8, cd, ce, L, c, N, cf int32
	var cg, a9, aC, ch, ci, cj, ck, cl, aD, cm, cn, co, aE, ba, bb, cp int32
	var cq, cr, cs, ct, cu, cv, aF, cw, aG, cx, cy, cz, af, ag, aH, cA int32
	var bc, cB, cC, T, cD, cE, cF, bd, be, cG, cH, bf, cI, cJ, bg, bh int32
	var cK, cL, cM, cN, cO, cP, aI, cQ, cR, cS, bi, cT, ah, cU, U, cV int32
	var cW, cX, cY, cZ, H, c0, c1, c2, c3, c4, c5, c6, aJ, ai, O, aj int32
	var ak, bj, bk, c7, c8, c9, da, db, dc, dd, P, de, df, bl, dg, V int32
	var aK, dh, bm, di, dj, B, dk, al, dl, dm, Q, dn, do, bn, dp, W int32
	var dq, dr, ds, dt, du, dv, bo, bp, dw, dx, dy, dz, X, Y, Z, aa int32
	var dA, dB, dC, dD, dE, dF, I, dG, dH, dI, bq, br, dJ, C, dK, bs int32
	var dL, dM, am, aL, an, dN, bt, dO, dP, R, dQ, bu, bv, aM, bw, aN int32
	var aO, aP, dR, dS, dT, y, g, D, bx, J, dU, ao, dV, dW, dX, aQ int32
	var dY, by, ap, ab, dZ, d0, d1, K, d2, d3, d4, E, d5, d6, aR, d7 int32
	var bz, d8, aq, ar, as, ac, d9, bA, ea, eb, ad, ec, bB, aS, bC, at int32
	var aT, aU, ed, aV, aW, ee, ef, aX, eg, eh, bD, bE, bF, bG, aY, aZ int32
	var a0, ei, bH, ej, bI, au, av, aw, ax, ay, a1, ek, el, em, ae, en int32
	var a2, a3, eo, ep, az, aA, a4, bJ, eq, bK, bL, er, es, aB, et, bM int32
	var eu, i, j, k, l, n, o, p, q, r, s, t, ev, ew, ex, ey int32
	var ez, eA, e, eB, eC, eD int32
	_, _ = cH, dx
	u = 0
	bN = m.G1
	if bN == 2 {
		goto i
	}
	z = l0
	F = l1
	h = l2
	S = l3
	a5 = u
	a6 = u
	G = u
	a7 = u
	v = u
	A = u
	w = u
	x = u
j:
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	f = u
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	L = a5
	c = a6
	N = a7
n:
	cf = m.G1
	if cf == 0 {
		goto o
	}
p:
	cg = m.G1
	a9 = 0
	if base.B2i32(cg == a9)|base.B2i32(f == a9) != 0 {
		goto q
	}
	ah = S
r:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	C = ah
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	am = h
	aL = L
	an = N
v:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	R = am
x:
	dQ = m.G1
	if dQ == 0 {
		goto y
	}
	aN = F
	aO = aL
	aP = an
z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	dT = m.G1
	if dT == 0 {
		goto b
	}
	y = aN
	g = R
	D = C
	bx = aO
	J = aP
C:
	dU = m.G1
	if dU == 0 {
		goto D
	}
	ao = bx
E:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	aQ = ao
G:
	dY = m.G1
	if dY == 0 {
		goto H
	}
	ap = aQ
	ab = G
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	K = A
K:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
	E = ap
M:
	d5 = m.G1
	if d5 == 0 {
		goto N
	}
	aq = ab
	ar = v
	as = w
	ac = x
O:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 6) != 0 {
		goto P
	}
	ad = aq
Q:
	ec = m.G1
	if ec == 0 {
		goto R
	}
	at = ad
	aT = ar
	aU = as
S:
	ed = m.G1
	if ed == 0 {
		goto T
	}
	aW = at
U:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 7) != 0 {
		goto V
	}
W:
	aX = aW
d:
	eg = m.G1
	if eg != 0 {
		goto X
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bD = eh + 1
Y:
	bE = aX
	bF = aT
	bG = K
	aY = aU
	aZ = ac
	a0 = bD
Z:
	ei = m.G1
	if ei == 0 {
		goto aa
	}
	av = a0
	aw = bE
	ax = J
	ay = bF
	a1 = bG
ab:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 8) != 0 {
		goto ac
	}
	ae = ax
ad:
	en = m.G1
	if en == 0 {
		goto ae
	}
	az = y
	aA = g
	a4 = D
	bJ = av
af:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
	aB = aA
ah:
	et = m.G1
	if et == 0 {
		goto ai
	}
b:
	eu = m.G1
	if eu == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b
	return
i:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 48
	bR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = bS
	F = b3
	h = bT
	S = bU
	a5 = bV
	a6 = bW
	G = bX
	a7 = bY
	v = bZ
	A = b0
	w = b1
	x = b2
	goto j
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = t
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = s
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 48
	m.StepsLeft = b
	return
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	f = ca
	goto l
m:
	cc = m.G0
	a8 = cc + -64
	m.G0 = a8
	cd = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ce = *(*int32)(unsafe.Add(a, uint32(h+32)))
	L = ce
	c = a8
	N = cd
	goto n
o:
	if L != 0 {
		y = F
		g = h
		D = S
		bx = L
		J = N
		goto C
	}
	if S != 0 {
		goto b
	}
	goto p
q:
	aC = 0
	ch = m.G1
	if ch == 2 {
		goto al
	}
	aE = h
	ba = aC
	bb = aC
am:
	cp = m.G1
	if cp == 2 {
		goto an
	}
	aF = aC
ao:
	cw = m.G1
	if cw == 0 {
		goto ap
	}
	af = aE
	ag = ba
	aH = bb
aq:
	cA = m.G1
	bc = 0
	if base.B2i32(cA == bc)|base.B2i32(aF == bc) != 0 {
		goto ar
	}
	T = af
as:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto at
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	bd = cF & 48
au:
	if bd != 0 {
		goto av
	}
	be = 1
aw:
	if be != 0 {
		goto ax
	}
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cT = m.G1
	if cT == 1 {
		i = F
		j = h
		k = S
		l = L
		n = G
		o = N
		p = v
		q = A
		r = w
		s = x
		t = 0
		goto a
	}
	ah = bi
	goto r
al:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aD)))
	cn = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = cm
	ba = co
	bb = cn
	goto am
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bh
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bg
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	bi = 0
	goto e
an:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aF = cv
	goto ao
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(aE+24)))
	cx = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	cy = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	af = cz
	ag = cx
	aH = cy
	goto aq
ar:
	m.StepsLeft = b - 1
	cB = Fn9665(m, ag, aH, af)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		bg = af
		bh = 0
		goto f
	}
	T = cB
	goto as
at:
	bd = ag
	goto au
av:
	be = cD
	goto aw
ax:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(aF == 1) != 0 {
		goto aA
	}
aB:
	goto ay
aA:
	m.StepsLeft = b - 1
	cH = Fn9493(m, T)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cI = m.G1
	if cI == bf {
		bg = T
		bh = bf
		goto f
	}
	goto aB
az:
	bi = T
	goto e
s:
	U = 0
	cV = m.G1
	if cV == 2 {
		goto aC
	}
	aJ = z
	ai = ah
	O = N
	aj = U
	ak = U
	bj = U
	bk = U
aD:
	c7 = m.G1
	if c7 == 2 {
		goto aE
	}
	P = U
aF:
	de = m.G1
	if de == 0 {
		goto aG
	}
	V = bj
	aK = bk
aH:
	dh = m.G1
	bm = 0
	if base.B2i32(dh == bm)|base.B2i32(P == bm) != 0 {
		goto aI
	}
	B = aj
aJ:
	dk = m.G1
	if dk != 0 {
		goto aK
	}
	al = base.B2i32(B != 2)
aL:
	dl = m.G1
	if dl == 0 {
		goto aM
	}
	Q = al
aN:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(P == 1) != 0 {
		goto aO
	}
	W = O
aP:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(P == 2) != 0 {
		goto aQ
	}
aR:
	ds = m.G1
	if ds == 0 {
		goto aS
	}
aT:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(P == 3) != 0 {
		goto aU
	}
aV:
	dv = m.G1
	if dv == 0 {
		goto g
	}
	bo = Q
	bp = W
aW:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(P == 4) != 0 {
		goto aX
	}
g:
	dz = m.G1
	if dz == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	br = 1
	dJ = m.G1
	if dJ == br {
		i = F
		j = h
		k = ah
		l = L
		n = G
		o = N
		p = v
		q = A
		r = w
		s = x
		t = br
		goto a
	}
	C = bq
	goto t
aC:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aJ = c0
	ai = c6
	O = c1
	aj = c2
	ak = c3
	bj = c4
	bk = c5
	goto aD
c:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = aa
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aJ
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aK
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	bq = 0
	goto h
aE:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	P = dd
	goto aF
aG:
	df = m.G0
	bl = df - 16
	m.G0 = bl
	m.StepsLeft = b - 1
	dg = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	V = bl
	aK = dg
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn8766(m, ai, O, aj, ak)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		X = ai
		Y = O
		Z = aj
		aa = 0
		goto c
	}
	B = di
	goto aJ
aK:
	al = ai
	goto aL
aM:
	if al != 0 {
		bo = al
		bp = O
		goto aW
	}
	m.StepsLeft = b - 1
	dm = Fn5267(m)
	a = m.M
	b = m.StepsLeft
	Q = dm
	goto aN
aO:
	m.StepsLeft = b - 1
	do = Fn10646(m, Q, 3601)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dp = m.G1
	if dp == bn {
		X = Q
		Y = O
		Z = B
		aa = bn
		goto c
	}
	W = do
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5268(m, aK)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		X = Q
		Y = W
		Z = B
		aa = 2
		goto c
	}
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn6742(m, aJ, ak, 25387887, V)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		X = Q
		Y = W
		Z = B
		aa = 3
		goto c
	}
	goto aV
aX:
	m.StepsLeft = b - 1
	dx = Fn8317(m, B)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		X = bo
		Y = bp
		Z = B
		aa = 4
		goto c
	}
	goto g
aY:
	m.G0 = V + 16
	bq = B
	goto h
u:
	bs = h + 20
	dL = *(*int32)(unsafe.Add(a, uint32(bs)))
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	am = dM >> 15
	aL = bs
	an = dL
	goto v
w:
	bt = 1
	m.StepsLeft = b - 1
	dO = Fn6736(m, z, am, an, 7, bt, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bt {
		i = F
		j = am
		k = C
		l = aL
		n = G
		o = an
		p = v
		q = A
		r = w
		s = x
		t = 2
		goto a
	}
	R = dO
	goto x
y:
	bu = R + 8
	bv = F + 12
	aM = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aM
	*(*int32)(unsafe.Add(a, uint32(bv))) = R
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = R
	if C == 0 {
		goto b
	}
	bw = C & 3
	if bw != 0 {
		goto b
	}
	aN = bw
	aO = bu
	aP = aM
	goto z
A:
	m.StepsLeft = b - 1
	Fn5606(m, z, C)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		i = aN
		j = R
		k = C
		l = aO
		n = G
		o = aP
		p = v
		q = A
		r = w
		s = x
		t = 3
		goto a
	}
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	ao = c + 40
	goto E
F:
	m.StepsLeft = b - 1
	dW = Fn6953(m, ao, g)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		i = y
		j = g
		k = D
		l = ao
		n = G
		o = J
		p = v
		q = A
		r = w
		s = x
		t = 4
		goto a
	}
	aQ = dW
	goto G
H:
	if aQ == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = by
	ab = base.B2i32(by != 2)
	goto I
J:
	if ab != 0 {
		d1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
		K = d1
		goto K
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bE = ab
	bF = v
	bG = A
	aY = w
	aZ = x
	a0 = d0
	goto Z
L:
	m.StepsLeft = b - 1
	d3 = Fn9472(m, ap)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		i = y
		j = g
		k = D
		l = ap
		n = ab
		o = J
		p = v
		q = K
		r = w
		s = x
		t = 5
		goto a
	}
	E = d3
	goto M
N:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aR != 0 {
		goto aZ
	}
	bz = -1
a0:
	d8 = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	aq = d8
	ar = d6
	as = bz
	ac = c + 32
	goto O
aZ:
	d7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	bz = d7 >> 15
	goto a0
P:
	bA = 1
	m.StepsLeft = b - 1
	ea = Fn6736(m, K, as, aq, 7, bA, ac)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bA {
		i = y
		j = g
		k = D
		l = E
		n = aq
		o = J
		p = ar
		q = K
		r = as
		s = ac
		t = 6
		goto a
	}
	ad = ea
	goto Q
R:
	bB = ar + 12
	aS = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(bB))) = ad
	bC = aS + 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = ad
	at = base.B2i32(E == 0)
	aT = bC
	aU = aS
	goto S
T:
	if at != 0 {
		aX = at
		goto d
	}
	aV = E & 3
	if aV != 0 {
		aX = aV
		goto d
	}
	aW = aV
	goto U
V:
	m.StepsLeft = b - 1
	Fn5606(m, K, E)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = y
		j = g
		k = D
		l = E
		n = aW
		o = J
		p = aT
		q = K
		r = aU
		s = ac
		t = 7
		goto a
	}
	goto W
X:
	bD = E
	goto Y
aa:
	bH = g + 20
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0<<(uint(au)%32) | au
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J<<(uint(au)%32) | au
	av = bI >> 15
	aw = ej
	ax = c + 16
	ay = bH
	a1 = bI
	goto ab
ac:
	m.StepsLeft = b - 1
	el = Fn6736(m, z, av, aw, 43, 2, ax)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		i = y
		j = g
		k = D
		l = av
		n = aw
		o = ax
		p = ay
		q = a1
		r = aY
		s = aZ
		t = 8
		goto a
	}
	ae = el
	goto ad
ae:
	a2 = y + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = a3
	*(*int32)(unsafe.Add(a, uint32(a2))) = ae
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = ae
	if D == 0 {
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ay)))
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	az = a2
	aA = ep >> 15
	a4 = eo
	bJ = a3
	goto af
ag:
	bK = 9
	bL = 0
	m.StepsLeft = b - 1
	er = Fn6733(m, z, aA, a4, bK, bL, bL)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		i = az
		j = aA
		k = a4
		l = bJ
		n = aw
		o = ae
		p = ay
		q = a1
		r = aY
		s = aZ
		t = bK
		goto a
	}
	aB = er
	goto ah
ai:
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = bM
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
	*(*int32)(unsafe.Add(a, uint32(bM+4))) = aB
	goto b
aj:
	m.G0 = c - -64
	goto ak
}
func Fn7016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bb, bc, bd, be, bf, c, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, i, h, J, ac, F, N, O int32
	var av, aw, P, ad, ax, Q, R, ay, ae, S, T, by, bz, bA, bB, bC int32
	var bD, bE, p, bF, bG, az, bH, bI, bJ, bK, af, U, ag, G, r, bL int32
	var aA, bM, bN, d, bO, bP, aB, aC, aD, ah, bQ, bR, V, ai, aj, bS int32
	var bT, aE, aF, f, aG, n, j, aH, aI, ak, k, K, al, q, bU, bV int32
	var W, bW, aJ, bX, bY, bZ, aK, b0, aL, b1, X, o, l, b2, aM, b3 int32
	var aN, b4, b5, H, b6, aO, Y, b7, aP, b8, b9, s, ca, am, cb, Z int32
	var cc, aQ, cd, ce, I, cf, an, ao, aa, ap, cg, ch, aR, ci, cj, L int32
	var ck, aq, cl, aS, aT, ar, as, at, cm, aU, ab, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, cn, co, au, cp, cq, cr, a8, a9 int32
	var t, u, v, w, x, y, z, A, B, C, D, E, cs, ct, cu, cv int32
	var cw, cx, e, cy, cz, cA int32
	var ba int64
	g = 0
	bb = m.G1
	if bb == 2 {
		goto b
	}
	i = l0
	h = l1
	J = l2
	ac = l3
	F = l4
	N = l5
	O = l6
	av = g
	aw = g
	P = g
	ad = g
	ax = g
	Q = g
	R = g
	ay = g
	ae = g
	S = g
	T = g
c:
	by = m.G1
	if by == 2 {
		goto d
	}
	p = g
e:
	bF = m.G1
	if bF == 0 {
		goto f
	}
	U = av
	ag = aw
	G = ax
	r = ay
g:
	bL = m.G1
	aA = 0
	if base.B2i32(bL == aA)|base.B2i32(p == aA) != 0 {
		goto h
	}
	d = ad
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	V = U
	ai = ag
	aj = ae
k:
	bS = m.G1
	if bS == 0 {
		goto l
	}
	aF = V
	f = ai
	aG = G
	n = aj
	j = S
	aH = T
m:
	aI = aF
	ak = P
	k = aG
	K = Q
	al = R
	q = aH
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto o
	}
	W = aI
p:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
r:
	bY = m.G1
	if bY == 0 {
		goto s
	}
	X = W
	o = ak
	l = al
t:
	b2 = m.G1
	if N != 0 {
		goto u
	}
	aM = 1
v:
	if aM != 0 {
		goto w
	}
	ao = X
	aa = o
	ap = K
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 5) != 0 {
		goto A
	}
	L = aa
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	aS = l
D:
	aT = ao
	ar = L
	as = ap
	at = aS
E:
	cm = m.G1
	if cm == 0 {
		goto F
	}
	aW = aT
	aX = k
	aY = q
G:
	aZ = aW
	a0 = f
	a1 = ar
	a2 = aX
	a3 = as
	a4 = at
	a5 = n
	a6 = j
	a7 = aY
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
	au = h
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(p == 6) != 0 {
		goto K
	}
L:
	cr = m.G1
	if cr == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
b:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 72
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = bg
	h = bx
	J = bh
	ac = bi
	F = bj
	N = bk
	O = bl
	av = bm
	aw = bn
	P = bo
	ad = bq
	ax = bp
	Q = bs
	R = br
	ay = bt
	ae = bu
	S = bv
	T = bw
	goto c
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = E
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = D
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 72
	m.StepsLeft = b
	return
d:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	p = bE
	goto e
f:
	bG = m.G0
	az = bG - 32
	m.G0 = az
	bH = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if bJ&16 != 0 {
		goto O
	}
	af = 0
P:
	U = af + 44
	ag = af
	G = bI
	r = az
	goto g
O:
	bK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	af = bK
	goto P
h:
	m.StepsLeft = b - 1
	bM = Fn6737(m, U, 36)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		t = h
		u = U
		v = ag
		w = P
		x = ad
		y = G
		z = Q
		A = R
		B = ae
		C = S
		D = T
		E = 0
		goto a
	}
	d = bM
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	bP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aB = bP + 68
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD
	ba = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = ba
	*(*int64)(unsafe.Add(a, uint32(d+16))) = ba
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aC
	ah = d + 32
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bR = bQ & 192
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bR)
	V = base.B2i32(uint32(h) < 2)
	ai = ah
	aj = aD
	goto k
l:
	if V != 0 {
		aZ = V
		a0 = ai
		a1 = P
		a2 = G
		a3 = Q
		a4 = R
		a5 = aj
		a6 = S
		a7 = T
		goto H
	}
	bT = base.B2i32(G&65535 == 4)
	if G&65535 == 4 {
		goto Q
	}
	aE = 21
R:
	aF = bT
	f = F + 12
	aG = J
	n = aE
	j = d + 28
	aH = 1
	goto m
Q:
	aE = 15
	goto R
o:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	W = bV
	goto p
q:
	m.StepsLeft = b - 1
	Fn6781(m, i, W, F, 0, O)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bX = m.G1
	if bX == aJ {
		t = h
		u = W
		v = f
		w = ak
		x = d
		y = k
		z = K
		A = al
		B = n
		C = j
		D = q
		E = aJ
		goto a
	}
	goto r
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	aK = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(k+aK)))
	aL = b0 + aK
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	X = aL
	o = b1
	l = bZ
	goto t
u:
	aM = b2
	goto v
w:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(p == 2) != 0 {
		goto S
	}
	H = K
T:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	Y = X
V:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(p == 3) != 0 {
		goto W
	}
	s = H
X:
	ca = m.G1
	if ca == 0 {
		goto Y
	}
	Z = Y
Z:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(p == 4) != 0 {
		goto aa
	}
	I = o
ab:
	cf = m.G1
	if cf == 0 {
		goto ac
	}
	ao = Z
	aa = I
	ap = s
	goto x
S:
	aN = 0
	m.StepsLeft = b - 1
	b4 = Fn6733(m, i, l, o, 18, aN, aN)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		t = h
		u = X
		v = f
		w = o
		x = d
		y = k
		z = K
		A = l
		B = n
		C = j
		D = q
		E = 2
		goto a
	}
	H = b4
	goto T
U:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = H
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = d
	Y = r + 16
	goto V
W:
	aP = 1
	m.StepsLeft = b - 1
	b8 = Fn6736(m, i, l, o, n, aP, Y)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aP {
		t = h
		u = Y
		v = f
		w = o
		x = d
		y = k
		z = H
		A = l
		B = n
		C = j
		D = q
		E = 3
		goto a
	}
	s = b8
	goto X
Y:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = am
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(am+4))) = s
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cb + 1
	Z = am
	goto Z
aa:
	aQ = 0
	m.StepsLeft = b - 1
	cd = Fn6733(m, i, l, o, 9, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		t = h
		u = Z
		v = f
		w = o
		x = d
		y = k
		z = s
		A = l
		B = n
		C = j
		D = q
		E = 4
		goto a
	}
	I = cd
	goto ab
ac:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = an
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(an+4))) = I
	aT = Z
	ar = I
	as = s
	at = an
	goto E
y:
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto z
A:
	aR = 1
	m.StepsLeft = b - 1
	ci = Fn6736(m, i, l, aa, n, aR, r)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == aR {
		t = h
		u = ao
		v = f
		w = aa
		x = d
		y = k
		z = ap
		A = l
		B = n
		C = j
		D = q
		E = 5
		goto a
	}
	L = ci
	goto B
C:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = L
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cl + 1
	aS = aq
	goto D
F:
	aU = k + 8
	ab = q + 2
	aV = base.B2i32(uint32(ab) < uint32(h))
	if uint32(ab) < uint32(h) {
		aI = aV
		ak = ar
		k = aU
		K = as
		al = at
		q = ab
		goto n
	}
	aW = aV
	aX = aU
	aY = ab
	goto G
I:
	co = *(*int32)(unsafe.Add(a, uint32(J+h<<2-4)))
	au = co
	goto J
K:
	m.StepsLeft = b - 1
	Fn6781(m, i, au, F, N, O)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		t = au
		u = aZ
		v = a0
		w = a1
		x = d
		y = a2
		z = a3
		A = a4
		B = a5
		C = a6
		D = a7
		E = 6
		goto a
	}
	goto L
M:
	a8 = F + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(a8))) = d
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = d
	m.G0 = r + 32
	goto N
}
func Fn7027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cK, cL, cM, cN, cO, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, ae, c, g, h, q, bC, bD, af, aq, bE, bF, bG, c1 int32
	var c2, c3, c4, c5, c6, c7, r, c8, c9, bH, bI, bJ, da, bK, db, a1 int32
	var a2, d, v, s, dc, bL, dd, de, j, df, dg, ar, dh, di, as, bM int32
	var bN, bO, N, bP, bQ, w, dj, dk, a3, dl, at, dm, dn, bR, do, au int32
	var dp, dq, dr, bS, ds, dt, av, bT, bU, bV, bW, O, P, aw, du, ax int32
	var dv, dw, ag, bX, dx, bY, bZ, b0, a4, a5, a6, b1, Q, R, dy, dz int32
	var b2, b3, dA, a7, ay, dB, dC, dD, dE, dF, dG, b4, dH, dI, ah, ai int32
	var dJ, dK, dL, dM, dN, dO, dP, a8, dQ, b5, dR, b6, b7, dS, dT, a9 int32
	var dU, az, dV, dW, ba, dX, dY, b8, dZ, b9, d0, ca, cb, cc, d1, d2 int32
	var d3, d4, d5, d6, cd, d7, d8, d9, bb, ea, ce, aA, aj, eb, cf, ec int32
	var ed, ee, i, ef, eg, l, cg, k, t, S, u, eh, ak, aB, ei, T int32
	var aC, aD, al, am, an, ch, ci, cj, ck, bc, aE, aF, aG, aH, ej, ao int32
	var U, ap, bd, aI, aJ, ek, be, aK, aL, aM, cl, bf, bg, cm, cn, n int32
	var aN, x, aO, aP, aQ, aR, aS, V, el, co, aT, em, cp, aU, bh, aV int32
	var aW, en, aX, bi, cq, eo, cr, cs, ct, cu, W, X, y, Y, Z, aa int32
	var ab, z, ac, ad, ep, bj, eq, er, es, et, eu, bk, ev, ew, ex, o int32
	var cv, bl, ey, ez, eA, eB, eC, eD, eE, bm, eF, eG, cw, cx, eH, bn int32
	var bo, eI, cy, bp, eJ, eK, A, eL, bq, eM, eN, eO, eP, cz, eQ, cA int32
	var cB, eR, cC, cD, cE, eS, eT, eU, eV, eW, eX, br, eY, eZ, e0, bs int32
	var e1, bt, e2, e3, e4, e5, e6, e7, e8, aY, e9, fa, fb, fc, bu, bv int32
	var bw, bx, fd, fe, ff, fg, fh, fi, fj, by, fk, fl, bz, fm, fn, aZ int32
	var bA, fo, cF, cG, fp, fq, bB, fr, cH, fs, ft, cI, cJ, fu, fv, fw int32
	var fx, fy, fz, a0, fA, fB, fC, fD, fE, B, C, D, E, F, G, H int32
	var I, J, K, L, fF, fG, fH, fI, fJ, fK, f, fL, fM, fN int32
	_ = en
	p = 0
	cK = m.G1
	if cK == 2 {
		goto n
	}
	ae = l0
	c = l1
	g = l2
	h = l3
	q = l4
	bC = p
	bD = p
	af = p
	aq = p
	bE = p
	bF = p
	bG = p
o:
	c1 = m.G1
	if c1 == 2 {
		goto p
	}
	r = p
q:
	c8 = m.G1
	if c8 == 0 {
		goto r
	}
	a1 = bC
	a2 = bD
	d = bE
	v = bF
	s = bG
s:
	dc = m.G1
	bL = 0
	if base.B2i32(dc == bL)|base.B2i32(r == bL) != 0 {
		goto t
	}
	j = a2
u:
	df = m.G1
	if df == 0 {
		goto v
	}
	ar = a1
w:
	dh = m.G1
	if dh == 0 {
		goto x
	}
	bO = ar
	N = af
	bP = aq
y:
	bQ = bO
	w = bP
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto A
	}
	at = bQ
B:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
	au = at
D:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
	bS = au
F:
	ds = m.G1
	if ds == 0 {
		goto G
	}
	bV = bS
	bW = w
H:
	O = bV
	P = N
	aw = bW
c:
	du = m.G1
	if du != 0 {
		goto I
	}
	ax = 0
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	b1 = g
	Q = h
	R = ax
L:
	dy = m.G1
	if dy|q == 0 {
		goto M
	}
	a7 = b1
	ay = q
N:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(r == 3) != 0 {
		goto O
	}
	ce = a7
P:
	aA = ce
	aj = ay
Q:
	eb = m.G1
	if R != 0 {
		goto R
	}
	cf = 1
S:
	if cf == 0 {
		aE = aA
		aF = Q
		aG = aj
		aH = R
		goto d
	}
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(r == 4) != 0 {
		goto T
	}
	i = R
U:
	ef = m.G1
	if ef == 0 {
		goto V
	}
	aE = aA
	aF = Q
	aG = aj
	aH = i
d:
	ej = m.G1
	if ej == 0 {
		goto W
	}
	ao = aE
	U = aF
	ap = aG
	bd = O
	aI = aH
	aJ = s
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
	n = ao
	aN = U
	x = ap
	aO = bd
	aP = j
	aQ = P
	aR = aI
	aS = d
	V = aJ
e:
	el = m.G1
	if el == 0 {
		goto Z
	}
	ct = c
	cu = aN
aa:
	W = ct
	X = n
	y = cu
	Y = x
	Z = aO
	aa = aP
	ab = aQ
	z = aR
	ac = aS
	ad = V
b:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(r == 5) != 0 {
		goto ab
	}
	bt = W
ac:
	e2 = m.G1
	if e2 == 0 {
		goto ad
	}
ae:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(r == 6) != 0 {
		goto af
	}
ag:
	fE = m.G1
	if fE == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 48
	cO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = cP
	c = c0
	g = cQ
	h = cR
	q = cS
	bC = cT
	bD = cU
	af = cV
	aq = cW
	bE = cX
	bF = cY
	bG = cZ
	goto o
a:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = L
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = K
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 48
	m.StepsLeft = b
	return 0
p:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	r = c7
	goto q
r:
	c9 = m.G0
	bH = c9 - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = bI << 2
	da = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bK = bJ + da
	db = *(*int32)(unsafe.Add(a, uint32(bK)))
	a1 = bJ
	a2 = bK
	d = db
	v = bH
	s = bI
	goto s
t:
	m.StepsLeft = b - 1
	dd = Fn7032(m, ae, d, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		B = c
		C = g
		D = h
		E = q
		F = a1
		G = a2
		H = af
		I = aq
		J = d
		K = s
		L = 0
		goto a
	}
	j = dd
	goto u
v:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ar = base.B2i32(dg != 142)
	goto w
x:
	if ar != 0 {
		O = ar
		P = af
		aw = aq
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	as = di + 1
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	bN = base.B2i32(uint32(bM) <= uint32(as))
	if uint32(bM) <= uint32(as) {
		O = bN
		P = af
		aw = as
		goto c
	}
	bO = bN
	N = g + 4
	bP = as
	goto y
A:
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	a3 = *(*int32)(unsafe.Add(a, uint32(dk+w<<2)))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if dl != 142 {
		O = a3
		P = N
		aw = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	at = a3
	goto B
C:
	m.StepsLeft = b - 1
	dn = Fn7032(m, ae, at, c)
	a = m.M
	b = m.StepsLeft
	bR = 1
	do = m.G1
	if do == bR {
		B = c
		C = g
		D = h
		E = q
		F = at
		G = j
		H = N
		I = w
		J = d
		K = s
		L = bR
		goto a
	}
	au = dn
	goto D
E:
	m.StepsLeft = b - 1
	dq = Fn9612(m, j, au)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		B = c
		C = g
		D = h
		E = q
		F = au
		G = j
		H = N
		I = w
		J = d
		K = s
		L = 2
		goto a
	}
	bS = dq
	goto F
G:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	av = dt + 1
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	bU = base.B2i32(uint32(av) < uint32(bT))
	if uint32(av) < uint32(bT) {
		bQ = bU
		w = av
		goto z
	}
	bV = bU
	bW = av
	goto H
I:
	ax = aw
	goto J
K:
	if s != 0 {
		a4 = g
		a5 = h
		a6 = ax
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = dw + 1
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	dx = base.B2i32(ag != bX)
	if ag != bX {
		a4 = dx
		a5 = ag
		a6 = ax
		goto i
	}
	bY = 1
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	b0 = base.B2i32(bZ == 48)
	if bZ == 48 {
		aE = b0
		aF = ag
		aG = q
		aH = bY
		goto d
	}
	a4 = b0
	a5 = ag
	a6 = bY
i:
	b1 = a4
	Q = a5
	R = a6
	goto L
M:
	dz = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b2 = *(*int32)(unsafe.Add(a, uint32(dz+336)))
	b3 = base.B2i32(base.B2i32(b2 == 27879596) == 0)
	if base.B2i32(b2 == 27879596) == 0 {
		aA = b3
		aj = q
		goto Q
	}
	dA = *(*int32)(unsafe.Add(a, _consts[29]))
	a7 = b3
	ay = dA
	goto N
O:
	dC = m.G1
	if dC == 2 {
		goto ai
	}
	ah = j
	ai = ay
aj:
	dJ = m.G1
	if dJ == 2 {
		goto ak
	}
	a8 = 0
al:
	dQ = m.G1
	if ai != 0 {
		goto am
	}
	b5 = 1
an:
	if b5 != 0 {
		goto ao
	}
	az = ah
ap:
	dV = m.G1
	if dV == 0 {
		goto aq
	}
	ba = ai
ar:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(a8 == 1) != 0 {
		goto as
	}
	b9 = az
at:
	d0 = m.G1
	if d0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ea = m.G1
	if ea == 1 {
		B = c
		C = a7
		D = Q
		E = ay
		F = O
		G = j
		H = P
		I = R
		J = d
		K = s
		L = 3
		goto a
	}
	ce = bb
	goto P
ai:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(b4)))
	dI = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ah = dH
	ai = dI
	goto aj
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = cc
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ca
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = cb
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bb = 0
	goto f
ak:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	a8 = dP
	goto al
am:
	b5 = dQ
	goto an
ao:
	dR = m.G1
	b6 = 0
	if base.B2i32(dR == b6)|base.B2i32(a8 == b6) != 0 {
		goto av
	}
	a9 = ah
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	az = a9
	goto ap
av:
	b7 = 0
	m.StepsLeft = b - 1
	dS = Fn4593(m, ah, b7)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		ca = ah
		cb = ai
		cc = b7
		goto j
	}
	a9 = dS
	goto aw
ax:
	bb = a9
	goto f
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(ai+68)))
	ba = dW & 16777215
	goto ar
as:
	m.StepsLeft = b - 1
	dY = Fn4593(m, az, ba)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	dZ = m.G1
	if dZ == b8 {
		ca = az
		cb = ba
		cc = b8
		goto j
	}
	b9 = dY
	goto at
au:
	bb = b9
	goto f
R:
	cf = eb
	goto S
T:
	m.StepsLeft = b - 1
	ed = Fn8753(m, j)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		B = c
		C = aA
		D = Q
		E = aj
		F = O
		G = j
		H = P
		I = R
		J = d
		K = s
		L = 4
		goto a
	}
	i = ed
	goto U
V:
	eg = base.B2i32(i == 2)
	if i == 2 {
		aE = eg
		aF = Q
		aG = aj
		aH = i
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	cg = 8
	k = *(*int32)(unsafe.Add(a, uint32(d+cg)))
	t = *(*int32)(unsafe.Add(a, uint32(c+60)))
	S = *(*int32)(unsafe.Add(a, uint32(t+cg)))
	u = *(*int32)(unsafe.Add(a, uint32(c+112)))
	eh = *(*int32)(unsafe.Add(a, uint32(S+u<<2)))
	if uint32(k) < uint32(eh) {
		ao = k
		U = u
		ap = l
		bd = S
		aI = i
		aJ = t
		goto X
	}
	ak = u + 1
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(ak) < uint32(aB) {
		goto ay
	}
az:
	W = c
	X = k
	y = u + l
	Y = l
	Z = S
	aa = ak
	ab = aB
	z = i
	ac = d
	ad = t
	goto b
aA:
	T = u + 9
	if uint32(T) < uint32(aB) {
		goto aB
	}
	aC = aB
aC:
	if uint32(aC) <= uint32(ak) {
		n = k
		aN = u
		x = l
		aO = S
		aP = ak
		aQ = aC
		aR = i
		aS = T
		V = t
		goto e
	}
	aD = aC - 1
	al = u
	am = S + u<<2 + 4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(k) < uint32(an) {
		goto aE
	}
	if k == an {
		goto aF
	}
	ck = am + 4
	bc = al + 1
	if aD != bc {
		al = bc
		am = ck
		goto aD
	}
	n = k
	aN = bc
	x = l
	aO = ck
	aP = an
	aQ = aD
	aR = i
	aS = T
	V = t
	goto e
ay:
	ei = *(*int32)(unsafe.Add(a, uint32(ak<<2+S)))
	if uint32(ei) <= uint32(k) {
		goto aA
	}
	goto az
aB:
	aC = T
	goto aC
aE:
	ch = c + 112
	*(*int32)(unsafe.Add(a, uint32(ch))) = al
	W = ch
	X = k
	y = al + l
	Y = l
	Z = am
	aa = an
	ab = aD
	z = i
	ac = T
	ad = t
	goto b
aF:
	ci = c + 112
	cj = al + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	W = ci
	X = k
	y = cj + l
	Y = l
	Z = am
	aa = an
	ab = aD
	z = i
	ac = T
	ad = t
	goto b
W:
	m.G0 = v + 16
	m.StepsLeft = b
	return j
Y:
	be = U - 8
	if uint32(U) < uint32(be) {
		goto aG
	}
	aK = be
aH:
	aL = U
	aM = bd + U<<2 - 4
	cl = be
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aL) <= uint32(aK) {
		n = ao
		aN = aL
		x = ap
		aO = aM
		aP = cl
		aQ = aK
		aR = aI
		aS = d
		V = aJ
		goto e
	}
	bf = aL - 1
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	cm = aM - 4
	if uint32(ao) < uint32(bg) {
		aL = bf
		aM = cm
		cl = bg
		goto aI
	}
	cn = c + 112
	*(*int32)(unsafe.Add(a, uint32(cn))) = bf
	W = cn
	X = ao
	y = bf + ap
	Y = ap
	Z = cm
	aa = bg
	ab = aK
	z = aI
	ac = d
	ad = aJ
	goto b
aG:
	aK = 0
	goto aH
Z:
	co = 8
	aT = v + co
	em = *(*int32)(unsafe.Add(a, uint32(V)))
	cp = *(*int32)(unsafe.Add(a, uint32(V+co)))
	aU = 0
	bh = em - 1
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(uint32(bh-aU)>>1) + aU
	aW = *(*int32)(unsafe.Add(a, uint32(cp+aV<<2)))
	if n == aW {
		goto aK
	}
	en = base.B2i32(uint32(aW) < uint32(n))
	if uint32(aW) < uint32(n) {
		goto aL
	}
	aX = aU
aM:
	if uint32(aW) < uint32(n) {
		goto aN
	}
	bi = aV - 1
aO:
	if uint32(aX) <= uint32(bi) {
		aU = aX
		bh = bi
		goto aJ
	}
	cq = aX - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cq + x
	eo = *(*int32)(unsafe.Add(a, uint32(cp+cq<<2)))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = n - eo
aP:
	cr = c + 112
	cs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs - x
	ct = cr
	cu = cs
	goto aa
aK:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = x + aV
	goto aP
aL:
	aX = aV + 1
	goto aM
aN:
	bi = bh
	goto aO
ab:
	bj = 0
	eq = m.G1
	if eq == 2 {
		goto aQ
	}
	o = z
	cv = bj
	bl = bj
aR:
	ey = m.G1
	if ey == 2 {
		goto aS
	}
	bm = bj
aT:
	eF = m.G1
	if eF == 0 {
		goto aU
	}
	bo = cv
aV:
	eI = m.G1
	cy = 0
	if base.B2i32(eI == cy)|base.B2i32(bm == cy) != 0 {
		goto aW
	}
	A = bo
aX:
	eL = m.G1
	if eL != 0 {
		goto aY
	}
	bq = base.B2i32(A == 0)
aZ:
	eM = m.G1
	if eM == 0 {
		goto a0
	}
a1:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(bm == 1) != 0 {
		goto a2
	}
	cA = A
a3:
	cB = cA
a4:
	eR = m.G1
	if eR == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e1 = m.G1
	if e1 == 1 {
		B = W
		C = X
		D = y
		E = Y
		F = Z
		G = aa
		H = ab
		I = z
		J = ac
		K = ad
		L = 5
		goto a
	}
	bt = bs
	goto ac
aQ:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bk)))
	ew = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	o = ev
	cv = ex
	bl = ew
	goto aR
k:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = cE
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(br))) = o
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cD
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	bs = 0
	goto g
aS:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bm = eE
	goto aT
aU:
	eG = base.B2i32(o == 0)
	if o == 0 {
		bn = eG
		goto h
	}
	cw = o & 3
	if cw != 0 {
		bn = cw
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	eH = base.B2i32(cx&31 != 5)
	if cx&31 != 5 {
		bn = eH
		goto h
	}
	bs = o
	goto g
h:
	bo = bn
	goto aV
aW:
	bp = 0
	m.StepsLeft = b - 1
	eJ = Fn10834(m, o, 3473, bp, bp)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cC = bo
		cD = bl
		cE = bp
		goto k
	}
	A = eJ
	goto aX
aY:
	bq = bl
	goto aZ
a0:
	if bq != 0 {
		goto l
	}
	if A&3 != 0 {
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if eN&31 == 5 {
		cB = A
		goto a4
	}
l:
	goto a1
a2:
	m.StepsLeft = b - 1
	eP = Fn7595(m, o)
	a = m.M
	b = m.StepsLeft
	cz = 1
	eQ = m.G1
	if eQ == cz {
		cC = A
		cD = bq
		cE = cz
		goto k
	}
	cA = eP
	goto a3
a5:
	bs = cB
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	goto ae
af:
	e4 = m.G1
	if e4 == 2 {
		goto a6
	}
	bu = ae
	bv = y
	bw = 25387887
	bx = v
a7:
	fd = m.G1
	if fd == 2 {
		goto a8
	}
	by = 0
a9:
	fk = m.G1
	if fk == 0 {
		goto ba
	}
	aZ = bu
	bA = bx
bb:
	fo = m.G1
	cF = 0
	if base.B2i32(fo == cF)|base.B2i32(by == cF) != 0 {
		goto bc
	}
	bB = aZ
bd:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(by == 1) != 0 {
		goto be
	}
bf:
	ft = m.G1
	if ft == 0 {
		goto bg
	}
bh:
	fD = m.G1
	if fD == 1 {
		B = bt
		C = X
		D = y
		E = Y
		F = Z
		G = aa
		H = ab
		I = z
		J = ac
		K = ad
		L = 6
		goto a
	}
	goto ag
a6:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 16
	e8 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	fa = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	bu = e9
	bv = fa
	bw = fb
	bx = fc
	goto a7
m:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cJ
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cI
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bA
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	goto bh
a8:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	by = fj
	goto a9
ba:
	fl = m.G0
	bz = fl - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = bx
	m.StepsLeft = b - 1
	fm = Fn7109(m, bu)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aZ = fm
	bA = fn
	goto bb
bc:
	cG = 0
	m.StepsLeft = b - 1
	fp = Fn5035(m, 2, aZ, bv, -1, cG, bw, bA)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		cI = aZ
		cJ = cG
		goto m
	}
	bB = fp
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5210(m, bB)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fs = m.G1
	if fs == cH {
		cI = bB
		cJ = cH
		goto m
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, aQ, aR, aS, aT, aU, q, aV, aW, aX, aY, aZ, a0, g, b, h int32
	var i, V, o, a1, a2, a3, a4, a5, a6, a7, w, a8, a9, r, ba, bb int32
	var W, x, X, Y, bc, Z, bd, be, P, bf, aa, bg, bh, B, bi, bj int32
	var ab, bk, e, bl, ac, ad, ae, bm, af, bn, ag, ah, ai, aj, ak, Q int32
	var bo, s, j, al, bp, am, bq, br, an, bs, t, C, D, bt, bu, bv int32
	var d, bw, ao, ap, aq, ar, as, at, R, au, av, bx, by, aw, ax, ay int32
	var bz, az, bA, aA, aB, aC, bB, E, k, F, aD, G, bC, aE, bD, l int32
	var bE, aF, bF, aG, S, aH, bG, bH, T, bI, aI, bJ, aJ, U, aK, p int32
	var u, n, y, z, bK, bL, H, bM, bN, bO, f, bP, aL, aM, bQ, bR int32
	var I, J, K, L, N, O, bS, bT, bU, bV, bW, bX, v, bY, bZ, b0 int32
	var aN, b1, b2, aO, b3, b4, b5, b6, b7, b8, aP, b9, ca int64
	A = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	g = l0
	b = l1
	h = l2
	i = l3
	V = A
	o = A
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	w = A
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	r = V
k:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto l
	}
	switch r {
	case 0:
		E = g
		k = h
		F = i
		aD = r
		G = o
		goto c
	case 1:
		s = g
		j = h
		al = r
		goto d
	default:
		p = g
		u = h
		n = i
		y = r
		z = o
	case 3:
		goto m
	}
a:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	H = y
o:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(w == 3) != 0 {
		goto p
	}
	f = H
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = aV
	b = a0
	h = aW
	i = aX
	V = aY
	o = aZ
	goto g
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = O
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = N
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	m.StepsLeft = c
	return 0
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	w = a7
	goto i
j:
	if h != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(b)))
		r = int32(uint32(a9)>>8)&127 - 76
		goto k
	}
	m.StepsLeft = c
	return b
c:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	p = E
	u = k
	n = F
	y = aD
	z = G
	goto a
d:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	t = i
	C = al
	D = o
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(w == 2) != 0 {
		goto v
	}
	d = C
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	E = s
	k = j
	F = t
	aD = d
	G = D
	goto c
e:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	s = aj
	j = ak
	al = Q
	goto d
l:
	x = r
	X = A
z:
	if X != 0 {
		goto A
	}
	Y = 1
B:
	if Y != 0 {
		goto C
	}
	aa = x
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	B = aa
F:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(w == 1) != 0 {
		goto G
	}
	e = B
H:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	ah = g
	ai = h
J:
	aj = ah
	ak = ai
	Q = e
	goto e
m:
	W = *(*int32)(unsafe.Add(a, uint32(b+24)))
	x = W
	X = base.B2i32(W == 0)
	goto z
A:
	Y = ba
	goto B
C:
	bc = m.G1
	Z = 0
	if base.B2i32(bc == Z)|base.B2i32(w == Z) != 0 {
		goto K
	}
	P = x
L:
	bf = m.G1
	if bf == 0 {
		aj = g
		ak = h
		Q = P
		goto e
	}
	aa = P
	goto D
K:
	m.StepsLeft = c - 1
	bd = Fn7941(m, g, x, h, i)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		I = g
		J = h
		K = i
		L = x
		N = o
		O = 0
		goto b
	}
	P = bd
	goto L
E:
	bh = *(*int32)(unsafe.Add(a, uint32(g+204)))
	B = bh
	goto F
G:
	m.StepsLeft = c - 1
	bj = Fn7366(m, B, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	ab = 1
	bk = m.G1
	if bk == ab {
		I = g
		J = h
		K = i
		L = B
		N = o
		O = ab
		goto b
	}
	e = bj
	goto H
I:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = aN
	*(*int64)(unsafe.Add(a, uint32(e+12))) = aN
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	b1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e+12))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e+4))) = b2
	ac = g + 208
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + ae
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = h
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ad
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	af = bm << 15
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af | bn&32767
	ag = e + 28
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	ah = ag
	ai = af
	goto J
y:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Q
	m.StepsLeft = c
	return b
t:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = base.B2i32(am&32512 != 11008)
	if am&32512 != 11008 {
		p = s
		u = j
		n = i
		y = bq
		z = o
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(s+204)))
	an = b + 28
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	t = bs
	C = br
	D = an
	goto u
v:
	m.StepsLeft = c - 1
	bu = Fn7366(m, C, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		I = s
		J = j
		K = t
		L = C
		N = D
		O = 2
		goto b
	}
	d = bu
	goto w
x:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aO
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aO
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	ao = 12
	ap = d + ao
	b3 = *(*int64)(unsafe.Add(a, uint32(t+ao)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = b3
	aq = 4
	ar = t + aq
	b4 = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(d+aq))) = b4
	as = s + 208
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at + R
	au = 32
	av = d + au
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = t
	*(*int32)(unsafe.Add(a, uint32(d+20))) = at
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx&32767 | by<<15
	aw = 28
	ax = d + aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = R
	ay = j + aw
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(av))) = j
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz + R
	az = *(*int32)(unsafe.Add(a, uint32(j+au)))
	if az != 0 {
		goto M
	}
	aA = j
N:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA
	aB = 12
	aC = j + aB
	b5 = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = b5
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	b6 = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(b+aB))) = b6
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB&-32513 | 19456
	m.StepsLeft = c
	return b
M:
	bA = *(*int32)(unsafe.Add(a, uint32(az+28)))
	aA = bA
	goto N
s:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = base.B2i32(aE&32512 != 11008)
	if aE&32512 != 11008 {
		p = E
		u = k
		n = F
		y = bD
		z = G
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if bE&32512 != 11008 {
		p = E
		u = k
		n = F
		y = l
		z = G
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if aF != 0 {
		goto O
	}
	aG = l
P:
	S = 28
	aH = l + S
	bG = *(*int32)(unsafe.Add(a, uint32(aH)))
	bH = *(*int32)(unsafe.Add(a, uint32(k+S)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bG + bH
	T = 32
	*(*int32)(unsafe.Add(a, uint32(aG+T))) = k
	bI = *(*int32)(unsafe.Add(a, uint32(l+T)))
	aI = *(*int32)(unsafe.Add(a, uint32(k+T)))
	if aI != 0 {
		goto Q
	}
	aJ = k
R:
	*(*int32)(unsafe.Add(a, uint32(bI+S))) = aJ
	U = 12
	aK = k + U
	b7 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l+U))) = b7
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	b8 = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(b+U))) = b8
	m.StepsLeft = c
	return b
O:
	bF = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aG = bF
	goto P
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	aJ = bJ
	goto R
n:
	bL = *(*int32)(unsafe.Add(a, uint32(p+204)))
	H = bL
	goto o
p:
	m.StepsLeft = c - 1
	bN = Fn7366(m, H, 76, 32, 4)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		I = p
		J = u
		K = n
		L = H
		N = z
		O = 3
		goto b
	}
	f = bN
	goto q
r:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = aP
	*(*int64)(unsafe.Add(a, uint32(f+12))) = aP
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 19456
	b9 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f+4))) = ca
	*(*int32)(unsafe.Add(a, uint32(f+28))) = u
	*(*int32)(unsafe.Add(a, uint32(f+24))) = b
	aL = p + 208
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aM
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ&32767 | bR<<15
	m.StepsLeft = c
	return f
}
func Fn8007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, dr, ds, dt, du, dv, w, dw, dx, dy, dz, dA, dB, dC, h, c int32
	var d, bC, bD, bE, al, dD, dE, dF, dG, dH, dI, dJ, n, dK, dL, bF int32
	var dM, O, e, B, dN, x, aM, bG, dO, bH, P, bI, bJ, Q, dP, bK int32
	var R, bL, bM, S, dQ, aN, T, bN, bO, U, dR, bP, bQ, i, j, o int32
	var dS, am, aO, dT, bR, bS, bT, bU, aP, aQ, an, C, D, ao, bV, dU int32
	var bW, bX, aR, aS, aT, V, W, bY, bZ, b0, b1, aU, aV, b2, ap, b3 int32
	var dV, b4, X, b5, b6, Y, dW, b7, Z, b8, b9, aa, dX, aW, ab, ca int32
	var cb, ac, dY, cc, cd, k, l, p, dZ, aq, aX, d0, ce, cf, cg, ch int32
	var aY, aZ, ar, E, F, as, ci, d1, cj, ck, at, cl, cm, cn, a0, a1 int32
	var au, d2, co, d3, d4, ad, d5, cp, cq, a2, a3, cr, d6, a4, av, cs int32
	var d7, ct, cu, d8, d9, f, ea, eb, ec, a5, aw, cv, cw, cx, ax, a6 int32
	var cy, ed, ee, cz, a7, cA, ef, eg, a8, cB, ay, eh, ei, G, y, z int32
	var g, ej, az, ek, aA, el, em, en, eo, ep, ae, eq, er, es, et, eu int32
	var a9, aB, cC, ba, cD, ev, ew, ex, ey, ez, eA, eB, bb, eC, cE, bc int32
	var bd, be, eD, cF, eE, eF, H, eG, cG, eH, eI, cH, bf, eJ, cI, eK int32
	var eL, cJ, cK, cL, eM, eN, eO, eP, eQ, eR, af, eS, eT, eU, cM, cN int32
	var eV, bg, eW, cO, bh, eX, bi, eY, eZ, e0, e1, e2, cP, e3, e4, cQ int32
	var cR, e5, e6, e7, e8, e9, fa, fb, bj, fc, fd, bk, cS, aC, bl, fe int32
	var cT, ag, ff, fg, aD, fh, fi, cU, fj, cV, fk, cW, cX, fl, fm, fn int32
	var fo, fp, fq, cY, fr, fs, ft, cZ, fu, I, fv, c0, c1, c2, bm, J int32
	var ah, fw, aE, fx, fy, fz, fA, fB, ai, fC, fD, fE, fF, fG, bn, aF int32
	var c3, bo, c4, fH, fI, fJ, fK, fL, fM, fN, bp, fO, c5, bq, br, bs int32
	var fP, c6, fQ, fR, K, fS, c7, fT, fU, c8, bt, fV, c9, fW, fX, da int32
	var db, dc, fY, fZ, f0, f1, f2, f3, aj, f4, f5, f6, dd, f7, ak, f8 int32
	var de, f9, ga, gb, gc, gd, bu, ge, gf, gg, bv, bw, df, gh, gi, gj int32
	var gk, gl, gm, gn, dg, gp, gq, aG, aH, bx, gr, dh, di, gs, gt, dj int32
	var gu, gv, gw, gx, gy, gz, gA, by, gB, gC, gD, dk, gE, dl, gF, aI int32
	var gG, gH, gI, L, gJ, bz, gK, dm, gL, gM, aJ, aK, aL, gN, gO, gP int32
	var bA, dn, do, gQ, gR, gS, gT, gU, gV, gW, gX, bB, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, dp, g6, g7, g8, g9, ha, hb, hc, dq, hd, he, hf int32
	var hg, hh, hi, hj, q, r, s, t, u, v, hk, hl, hm, hn, ho, hp int32
	var A, hq, hr, hs int32
	N = 0
	dr = m.G1
	if dr == 2 {
		goto w
	}
	h = l0
	c = l1
	d = l2
	bC = N
	bD = N
	bE = N
	al = N
x:
	dD = m.G1
	if dD == 2 {
		goto y
	}
	n = N
z:
	dK = m.G1
	if dK == 0 {
		goto A
	}
	O = bC
	e = bD
	B = bE
B:
	dN = m.G1
	if dN == 0 {
		goto C
	}
	a0 = d
	a1 = O
	au = al
D:
	d2 = m.G1
	co = 0
	if base.B2i32(d2 == co)|base.B2i32(n == co) != 0 {
		goto E
	}
	ad = a1
F:
	d5 = m.G1
	if d5 == 0 {
		goto G
	}
	cq = a0
H:
	a2 = cq
	a3 = ad
	cr = au
I:
	d6 = m.G1
	if d6 == 0 {
		goto J
	}
	a4 = a2
	av = a3
	cs = cr
K:
	d7 = m.G1
	if d7 == 0 {
		goto L
	}
	G = c
	y = a4
	z = av
	g = cs
f:
	ej = m.G1
	if ej == 0 {
		goto M
	}
	az = G
N:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(n == 1) != 0 {
		goto O
	}
	bg = az
P:
	eW = m.G1
	if eW == 0 {
		goto Q
	}
	bh = bg
R:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
	I = bh
T:
	fv = m.G1
	if fv == 0 {
		goto U
	}
	bm = y
	J = z
	ah = B
V:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
	ak = bm
X:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(n == 4) != 0 {
		goto Y
	}
	dl = I
Z:
	gF = m.G1
	if gF != 0 {
		goto aa
	}
	aI = e + 36
ab:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(n == 5) != 0 {
		goto ac
	}
	L = aI
ad:
	gJ = m.G1
	if gJ == 0 {
		goto ae
	}
	aJ = ak
	aK = J
	aL = ah
af:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(n == 6) != 0 {
		goto ag
	}
ah:
	gP = m.G1
	if gP == 0 {
		goto ai
	}
	do = aK
aj:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(n == 7) != 0 {
		goto ak
	}
al:
	hj = m.G1
	if hj == 0 {
		goto am
	}
	m.StepsLeft = b
	return
w:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 28
	dv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = dw
	c = dC
	d = dx
	bC = dy
	bD = dz
	bE = dA
	al = dB
	goto x
a:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = v
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = u
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 28
	m.StepsLeft = b
	return
y:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	n = dJ
	goto z
A:
	dL = m.G0
	bF = dL - 48
	m.G0 = bF
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = 25241247
	e = bF
	B = dM - 69
	goto B
C:
	switch B {
	case 0, 32:
		x = O
		goto g
	case 1, 33:
		goto an
	default:
	case 4, 36:
		goto ao
	case 7, 39:
		goto ap
	}
	b3 = 0
	if c&3 == b3 {
		goto i
	}
	if d == 0 {
		goto i
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dV == 0 {
		goto aq
	}
	b4 = 1
	X = d - b4
	b5 = 0
	b6 = base.B2i32(X != b5)
	Y = c + b4
	if Y&3 == b5 {
		k = Y
		l = X
		p = b6
		goto b
	}
	if X == 0 {
		k = Y
		l = X
		p = b6
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dW == 0 {
		E = Y
		F = X
		goto d
	}
	b7 = 2
	Z = d - b7
	b8 = 0
	b9 = base.B2i32(Z != b8)
	aa = c + b7
	if aa&3 == b8 {
		k = aa
		l = Z
		p = b9
		goto b
	}
	if Z == 0 {
		k = aa
		l = Z
		p = b9
		goto b
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dX == 0 {
		E = aa
		F = Z
		goto d
	}
	aW = 3
	ab = d - aW
	ca = 0
	cb = base.B2i32(ab != ca)
	ac = c + aW
	if ac&aW == ca {
		k = ac
		l = ab
		p = cb
		goto b
	}
	if ab == 0 {
		k = ac
		l = ab
		p = cb
		goto b
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dY == 0 {
		E = ac
		F = ab
		goto d
	}
	cc = 4
	cd = d - cc
	k = c + cc
	l = cd
	p = base.B2i32(cd != 0)
b:
	if p == 0 {
		goto j
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dZ == 0 {
		aZ = k
		ar = l
		goto k
	}
	if uint32(l) < 4 {
		aZ = k
		ar = l
		goto k
	}
	aq = k
	aX = l
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ce = d0 ^ 0
	cf = -2139062144
	if (16843008-ce|ce)&cf != cf {
		E = aq
		F = aX
		goto d
	}
	cg = 4
	ch = aq + cg
	aY = aX - cg
	if 3 < uint32(aY) {
		aq = ch
		aX = aY
		goto ar
	}
	aZ = ch
	ar = aY
k:
	if ar == 0 {
		goto j
	}
	E = aZ
	F = ar
d:
	as = E
	ci = F
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if 0 == d1 {
		goto at
	}
	cj = 1
	ck = ci - cj
	if ck != 0 {
		as = as + cj
		ci = ck
		goto as
	}
j:
	at = 0
au:
	if at != 0 {
		a2 = at
		a3 = O
		cr = al
		goto I
	}
	cl = at
	cm = O
	cn = al
av:
	a0 = cl
	a1 = cm
	au = cn
	goto D
g:
	aM = 25206364
	bG = 0
	if c&3 == bG {
		goto l
	}
	if d == 0 {
		goto l
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dO == 0 {
		goto aw
	}
	bH = 1
	P = d - bH
	bI = 0
	bJ = base.B2i32(P != bI)
	Q = c + bH
	if Q&3 == bI {
		i = Q
		j = P
		o = bJ
		goto c
	}
	if P == 0 {
		i = Q
		j = P
		o = bJ
		goto c
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dP == 0 {
		C = Q
		D = P
		goto e
	}
	bK = 2
	R = d - bK
	bL = 0
	bM = base.B2i32(R != bL)
	S = c + bK
	if S&3 == bL {
		i = S
		j = R
		o = bM
		goto c
	}
	if R == 0 {
		i = S
		j = R
		o = bM
		goto c
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dQ == 0 {
		C = S
		D = R
		goto e
	}
	aN = 3
	T = d - aN
	bN = 0
	bO = base.B2i32(T != bN)
	U = c + aN
	if U&aN == bN {
		i = U
		j = T
		o = bO
		goto c
	}
	if T == 0 {
		i = U
		j = T
		o = bO
		goto c
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dR == 0 {
		C = U
		D = T
		goto e
	}
	bP = 4
	bQ = d - bP
	i = c + bP
	j = bQ
	o = base.B2i32(bQ != 0)
c:
	if o == 0 {
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dS == 0 {
		aQ = i
		an = j
		goto n
	}
	if uint32(j) < 4 {
		aQ = i
		an = j
		goto n
	}
	am = i
	aO = j
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	bR = dT ^ 0
	bS = -2139062144
	if (16843008-bR|bR)&bS != bS {
		C = am
		D = aO
		goto e
	}
	bT = 4
	bU = am + bT
	aP = aO - bT
	if 3 < uint32(aP) {
		am = bU
		aO = aP
		goto ax
	}
	aQ = bU
	an = aP
n:
	if an == 0 {
		goto m
	}
	C = aQ
	D = an
e:
	ao = C
	bV = D
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if 0 == dU {
		goto az
	}
	bW = 1
	bX = bV - bW
	if bX != 0 {
		ao = ao + bW
		bV = bX
		goto ay
	}
m:
	aR = 0
aA:
	if aR != 0 {
		G = c
		y = aR
		z = x
		g = aM
		goto f
	}
	aS = c
	aT = x
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if W != 0 {
		goto aC
	}
	bY = 0
aD:
	if bY == 0 {
		goto aE
	}
	b1 = 1
	if uint32((V-65)&255) < 26 {
		goto aF
	}
	aU = V
aG:
	if uint32((W-65)&255) < 26 {
		goto aH
	}
	aV = W
aI:
	if aU == aV&255 {
		aS = aS + b1
		aT = aT + b1
		goto aB
	}
	if base.I32_extend8_s(aV) < base.I32_extend8_s(aU) {
		goto aJ
	}
	b2 = -1
aK:
	ap = b2
aL:
	if ap != 0 {
		cl = ap
		cm = x
		cn = aM
		goto av
	}
	G = c
	y = ap
	z = x
	g = aM
	goto f
ap:
	x = 25272857
	goto g
an:
	x = 25237711
	goto g
ao:
	x = 25241423
	goto g
l:
	i = c
	j = d
	o = base.B2i32(d != bG)
	goto c
aw:
	C = c
	D = d
	goto e
az:
	aR = ao
	goto aA
aC:
	bY = V
	goto aD
aE:
	if W&255 != 0 {
		goto aM
	}
	bZ = 0
aN:
	if V != 0 {
		goto aO
	}
	b0 = bZ
aP:
	ap = b0
	goto aL
aM:
	bZ = -1
	goto aN
aO:
	b0 = 1
	goto aP
aF:
	aU = V | 32
	goto aG
aH:
	aV = W | 32
	goto aI
aJ:
	b2 = 1
	goto aK
i:
	k = c
	l = d
	p = base.B2i32(d != b3)
	goto b
aq:
	E = c
	F = d
	goto d
at:
	at = as
	goto au
E:
	m.StepsLeft = b - 1
	d3 = Fn4562(m, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		q = c
		r = a0
		s = a1
		t = B
		u = au
		v = 0
		goto a
	}
	ad = d3
	goto F
G:
	cp = base.B2i32(0 <= ad)
	if 0 <= ad {
		a4 = cp
		av = ad
		cs = au
		goto K
	}
	cq = cp
	goto H
J:
	G = c
	y = a2
	z = a3
	g = 25206364
	goto f
L:
	ct = 0
	if av < ct {
		f = ct
		goto o
	}
	cu = av & 16777215
	d8 = *(*int32)(unsafe.Add(a, _consts[25]))
	if d8 <= cu {
		f = 0
		goto o
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(cu<<4)+uint32(_consts[26])))
	f = d9
o:
	ea = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ea == 1 {
		goto aQ
	}
aR:
	ec = *(*int32)(unsafe.Add(a, uint32(f+4)))
	G = ec
	y = a4
	z = f
	g = 25269927
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(h+156))) = f
	a5 = *(*int32)(unsafe.Add(a, uint32(h+264)))
	if a5 == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if aw <= 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	cw = 0
	if aw != 1 {
		goto aT
	}
	cB = cw
aU:
	ay = *(*int32)(unsafe.Add(a, uint32(cv+cB<<2)))
	eh = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if f == eh {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ei != 1 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = f
h:
	m.G0 = e + 48
	m.StepsLeft = b
	return
aQ:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	if eb&1 == 0 {
		goto aS
	}
	goto aR
aT:
	cx = cw
	ax = cv
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	cy = a6 + 4
	ed = *(*int32)(unsafe.Add(a, uint32(cy)))
	if f != ed {
		goto aY
	}
aZ:
	cz = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(ax+cz)))
	cA = a7 + cz
	ef = *(*int32)(unsafe.Add(a, uint32(cA)))
	if f != ef {
		goto a0
	}
a1:
	a8 = cx + 2
	if aw&2147483646 != a8 {
		cx = a8
		ax = ax + 8
		goto aX
	}
	if aw&1 == 0 {
		goto h
	}
	cB = a8
	goto aU
aY:
	ee = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ee != 1 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(cy))) = f
	goto aZ
a2:
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	goto a3
a0:
	eg = *(*int32)(unsafe.Add(a, uint32(a7)))
	if eg != 1 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(cA))) = f
	goto a1
a4:
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	goto a5
aV:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	goto aW
M:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	az = e + 16
	goto N
O:
	aA = 0
	el = m.G1
	if el == 2 {
		goto a6
	}
	a9 = g
	aB = az
	cC = aA
	ba = aA
	cD = aA
a7:
	ev = m.G1
	if ev == 2 {
		goto a8
	}
	bb = aA
a9:
	eC = m.G1
	if eC == 0 {
		goto ba
	}
	bd = cC
	be = cD
bb:
	eD = m.G1
	cF = 0
	if base.B2i32(eD == cF)|base.B2i32(bb == cF) != 0 {
		goto bc
	}
	H = bd
bd:
	eG = m.G1
	if eG == 0 {
		goto be
	}
	bf = ba
bf:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(bb == 1) != 0 {
		goto bg
	}
bh:
	eL = m.G1
	if eL == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cN = 1
	eV = m.G1
	if eV == cN {
		q = az
		r = y
		s = z
		t = B
		u = g
		v = cN
		goto a
	}
	bg = cM
	goto P
a6:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ae)))
	er = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	et = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a9 = eq
	aB = eu
	cC = er
	ba = es
	cD = et
	goto a7
q:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = cL
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a9
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = be
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 20
	cM = 0
	goto p
a8:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bb = eB
	goto a9
ba:
	cE = m.G0
	bc = cE - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = aB
	bd = cE
	be = bc
	goto bb
bc:
	m.StepsLeft = b - 1
	eE = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		cJ = bd
		cK = ba
		cL = 0
		goto q
	}
	H = eE
	goto bd
be:
	cG = H + 16
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if eH&32 != 0 {
		goto bj
	}
	cH = cG
bk:
	bf = cH
	goto bf
bj:
	eI = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = eI
	goto bk
bg:
	m.StepsLeft = b - 1
	Fn9362(m, H, bf, a9, aB)
	a = m.M
	b = m.StepsLeft
	cI = 1
	eK = m.G1
	if eK == cI {
		cJ = H
		cK = bf
		cL = cI
		goto q
	}
	goto bh
bi:
	m.G0 = be + 16
	cM = H
	goto p
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bg
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cO
	bh = cO
	goto R
S:
	bi = 0
	eY = m.G1
	if eY == 2 {
		goto bl
	}
	cQ = bi
	cR = bi
bm:
	e5 = m.G1
	if e5 == 2 {
		goto bn
	}
	bj = bi
bo:
	fc = m.G1
	if fc == 0 {
		goto bp
	}
	aC = cQ
	bl = cR
bq:
	fe = m.G1
	cT = 0
	if base.B2i32(fe == cT)|base.B2i32(bj == cT) != 0 {
		goto br
	}
	aD = aC
bs:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(bj == 1) != 0 {
		goto bt
	}
	cV = aD
bu:
	fk = m.G1
	if fk == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fu = m.G1
	if fu == 1 {
		q = bh
		r = y
		s = z
		t = B
		u = g
		v = 2
		goto a
	}
	I = cZ
	goto T
bl:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cQ = e3
	cR = e4
	goto bm
s:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cX
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cW
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = bl
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	cZ = 0
	goto r
bn:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bj = fb
	goto bo
bp:
	fd = m.G0
	bk = fd - 16
	m.G0 = bk
	m.StepsLeft = b - 1
	cS = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cS
	aC = cS
	bl = bk
	goto bq
br:
	ag = 0
	m.StepsLeft = b - 1
	ff = Fn11387(m, aC, ag, -1, ag, ag, ag)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		cW = aC
		cX = ag
		goto s
	}
	aD = ff
	goto bs
bt:
	m.StepsLeft = b - 1
	fi = Fn11388(m, aD)
	a = m.M
	b = m.StepsLeft
	cU = 1
	fj = m.G1
	if fj == cU {
		cW = aD
		cX = cU
		goto s
	}
	cV = fi
	goto bu
bv:
	m.G0 = bl + 16
	cZ = cV
	goto r
U:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = I
	c0 = h + 144
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h+152)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c1
	bm = c1
	J = c0
	ah = c2
	goto V
W:
	aE = 0
	fx = m.G1
	if fx == 2 {
		goto bw
	}
	bn = 25294685
	aF = e
	c3 = aE
	bo = aE
	c4 = aE
bx:
	fH = m.G1
	if fH == 2 {
		goto by
	}
	bp = aE
bz:
	fO = m.G1
	if fO == 0 {
		goto bA
	}
	br = c3
	bs = c4
bB:
	fP = m.G1
	c6 = 0
	if base.B2i32(fP == c6)|base.B2i32(bp == c6) != 0 {
		goto bC
	}
	K = br
bD:
	fS = m.G1
	if fS == 0 {
		goto bE
	}
	bt = bo
bF:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(bp == 1) != 0 {
		goto bG
	}
bH:
	fX = m.G1
	if fX == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f7 = m.G1
	if f7 == 1 {
		q = I
		r = bm
		s = J
		t = ah
		u = g
		v = 3
		goto a
	}
	ak = dd
	goto X
bw:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 20
	fB = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(ai)))
	fD = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bn = fC
	aF = fG
	c3 = fD
	bo = fE
	c4 = fF
	goto bx
u:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = dc
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bs
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 20
	dd = 0
	goto t
by:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	bp = fN
	goto bz
bA:
	c5 = m.G0
	bq = c5 - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = aF
	br = c5
	bs = bq
	goto bB
bC:
	m.StepsLeft = b - 1
	fQ = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		da = br
		db = bo
		dc = 0
		goto u
	}
	K = fQ
	goto bD
bE:
	c7 = K + 16
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if fT&32 != 0 {
		goto bJ
	}
	c8 = c7
bK:
	bt = c8
	goto bF
bJ:
	fU = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = fU
	goto bK
bG:
	m.StepsLeft = b - 1
	Fn9362(m, K, bt, bn, aF)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fW = m.G1
	if fW == c9 {
		da = K
		db = bt
		dc = c9
		goto u
	}
	goto bH
bI:
	m.G0 = bs + 16
	dd = K
	goto t
Y:
	de = 0
	f9 = m.G1
	if f9 == 2 {
		goto bL
	}
	bv = I
	bw = ak
	df = de
bM:
	gh = m.G1
	if gh == 2 {
		goto bN
	}
	dg = de
bO:
	gp = m.G1
	if gp == 0 {
		goto bP
	}
	aH = bw
	bx = df
bQ:
	gr = m.G1
	dh = 0
	if base.B2i32(gr == dh)|base.B2i32(dg == dh) != 0 {
		goto bR
	}
	dj = aH
bS:
	gu = m.G1
	if gu == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gE = m.G1
	if gE == 1 {
		q = I
		r = ak
		s = J
		t = ah
		u = g
		v = 4
		goto a
	}
	dl = dk
	goto Z
bL:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 12
	gd = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(bu)))
	gf = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = ge
	bw = gf
	df = gg
	goto bM
bU:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bv
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bx
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 12
	dk = 0
	goto v
bN:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	dg = gn
	goto bO
bP:
	gq = m.G0
	aG = gq - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bw
	aH = aG + 12
	bx = aG
	goto bQ
bR:
	di = 1
	m.StepsLeft = b - 1
	gs = Fn3991(m, di, aH, bv)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == di {
		goto bU
	}
	dj = gs
	goto bS
bT:
	m.G0 = bx + 16
	dk = dj
	goto v
aa:
	aI = dl
	goto ab
ac:
	m.StepsLeft = b - 1
	gH = Fn5239(m, 3, aI)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		q = aI
		r = ak
		s = J
		t = ah
		u = g
		v = 5
		goto a
	}
	L = gH
	goto ad
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bz
	gK = *(*int32)(unsafe.Add(a, uint32(h+48)))
	dm = *(*int32)(unsafe.Add(a, uint32(h+36)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gK - dm
	gL = *(*int32)(unsafe.Add(a, uint32(h+40)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = gL - dm
	gM = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aJ = e + 20
	aK = bz
	aL = gM
	goto af
ag:
	m.StepsLeft = b - 1
	Fn7931(m, L, L, aJ, aK, aL)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		q = L
		r = aJ
		s = aK
		t = aL
		u = g
		v = 6
		goto a
	}
	goto ah
ai:
	bA = h + 204
	dn = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	Fn7372(m, dn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5703(m, dn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	do = bA
	goto aj
ak:
	gR = m.G1
	if gR == 2 {
		goto bV
	}
	bB = L
bW:
	gY = m.G1
	gZ = m.G1
	if gZ == 2 {
		goto bX
	}
	dp = 0
bY:
	if base.B2i32(gY == 0)|base.B2i32(dp == 0) != 0 {
		goto bZ
	}
b0:
	g7 = m.G1
	if g7 == 0 {
		goto b1
	}
b2:
	hi = m.G1
	if hi == 1 {
		q = L
		r = aJ
		s = do
		t = aL
		u = g
		v = 7
		goto a
	}
	goto al
bV:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bB = gX
	goto bW
b3:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	dq = 4
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + dq
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = bB
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + dq
	goto b2
bX:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dp = g5
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5234(m, bB, 6, 10)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		goto b3
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bW, bX, bY, bZ, b0, s, b1, b2, b3, b4, b5, b6, d, c, e int32
	var E, aU, aV, b7, b8, b9, ca, cb, cc, cd, g, ce, cf, aW, aj, cg int32
	var aX, F, G, ch, ci, aY, aZ, cj, ck, ak, cl, H, cm, al, cn, a0 int32
	var I, co, cp, am, cq, cr, an, cs, J, ct, ao, cu, a1, K, cv, cw int32
	var a2, cx, cy, ap, cz, L, cA, aq, cB, a3, N, cC, a4, cD, cE, cF int32
	var ar, cG, U, cH, as, cI, a5, O, cJ, a6, a7, at, a8, V, au, cK int32
	var W, cL, cM, cN, cO, cP, X, cQ, cR, cS, a9, ba, bb, cT, cU, cV int32
	var cW, cX, cY, cZ, av, c0, c1, aw, bc, c2, Y, Z, ax, c3, bd, c4 int32
	var c5, h, c6, ay, c7, c8, c9, be, da, db, bf, bg, bh, dc, dd, de int32
	var df, dg, dh, aa, di, dj, dk, bi, dl, az, dm, i, P, dn, aA, do int32
	var bj, t, dp, dq, dr, ds, dt, du, dv, bk, dw, ab, dx, dy, dz, dA int32
	var dB, dC, dD, bl, dE, bm, aB, dF, bn, dG, dH, bo, dI, dJ, dK, dL int32
	var dM, dN, dO, bp, dP, dQ, dR, bq, dS, aC, dT, A, dU, Q, dV, br int32
	var bs, bt, aD, aE, dW, ac, dX, dY, dZ, d0, d1, ad, d2, d3, d4, bu int32
	var bv, bw, d5, d6, d7, d8, d9, ea, eb, aF, ec, ed, aG, bx, ee, ae int32
	var af, aH, ef, by, eg, eh, j, ei, aI, ej, ek, el, bz, em, en, bA int32
	var bB, bC, eo, ep, eq, er, es, et, ag, eu, ev, ew, bD, ex, bE, u int32
	var v, k, w, ey, bF, bG, aJ, bH, ez, eA, aK, eB, eC, eD, l, n int32
	var o, p, q, eE, eF, eG, eH, eI, eJ, x, eK, eL, eM int32
	var eN, f, bI, aL, R, eO, aM, S, eP, bJ, aN, ah, eQ, aO, y, bK float64
	var r float64
	var B, bL, bM, bN, bO, bP, aP, z, aQ, bQ, eR, eS, bR, eT, aR, eU int64
	var C, T, bS, bT, bU, aS, D, aT, bV, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2 int64
	ai = 0
	bW = m.G1
	if bW == 2 {
		goto l
	}
	d = l0
	c = l1
	e = l2
	E = l3
	aU = ai
	f = float64(0)
	aV = ai
m:
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	g = ai
o:
	ce = m.G1
	if ce == 0 {
		goto p
	}
	F = aU
	G = aV
q:
	ch = m.G1
	if ch == 0 {
		goto r
	}
s:
	ci = m.G1
	aY = 0
	if base.B2i32(ci == aY)|base.B2i32(g == aY) != 0 {
		goto t
	}
	ak = E
u:
	cl = m.G1
	if cl == 0 {
		u = d
		v = c
		k = ak
		w = F
		y = f
		goto b
	}
	H = ak
v:
	cm = m.G1
	if cm == 0 {
		goto w
	}
	I = F
x:
	co = m.G1
	if co == 0 {
		goto y
	}
z:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	an = H
B:
	cs = m.G1
	if cs == 0 {
		u = d
		v = c
		k = an
		w = I
		y = f
		goto b
	}
	J = an
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	K = I
E:
	cv = m.G1
	if cv == 0 {
		goto F
	}
G:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	ap = J
I:
	cz = m.G1
	if cz == 0 {
		u = d
		v = c
		k = ap
		w = K
		y = f
		goto b
	}
	L = ap
J:
	cA = m.G1
	if cA == 0 {
		goto K
	}
	N = K
L:
	cC = m.G1
	if N != 0 {
		goto M
	}
	a4 = 1
N:
	if a4 != 0 {
		goto O
	}
	U = L
P:
	cH = m.G1
	if cH == 0 {
		goto Q
	}
	O = N
R:
	cJ = m.G1
	if cJ == 0 {
		goto S
	}
	V = d
	au = U
	R = f
T:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	az = au
V:
	dm = m.G1
	if dm == 0 {
		u = V
		v = c
		k = az
		w = O
		y = R
		goto b
	}
	i = V
	P = az
	S = R
W:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	t = O
Y:
	dp = m.G1
	if dp == 0 {
		goto Z
	}
aa:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
	aC = P
ac:
	dT = m.G1
	if dT == 0 {
		u = i
		v = c
		k = aC
		w = t
		y = S
		goto b
	}
	A = aC
ad:
	dU = m.G1
	if dU == 0 {
		goto ae
	}
	aD = i
	aE = c
	ah = S
af:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	bE = A
ah:
	u = aD
	v = aE
	k = bE
	w = t
	y = ah
b:
	ey = m.G1
	if ey == 0 {
		goto ai
	}
	bF = u
	bG = v
	aJ = k
	bH = w
	bK = y
aj:
	ez = m.G1
	if ez == 0 {
		goto ak
	}
	aK = bF
al:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	eD = m.G1
	if eD == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 32
	b0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eN = *(*float64)(unsafe.Add(a, uint32(s)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = b1
	c = b6
	e = b2
	E = b3
	aU = b4
	f = eN
	aV = b5
	goto m
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = q
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = G
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 32
	m.StepsLeft = b
	return 0
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	g = cd
	goto o
p:
	cf = m.G0
	aW = cf - 16
	m.G0 = aW
	aj = *(*int32)(unsafe.Add(a, _consts[30]))
	if aj&1 != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	cg = Fn9954(m, aj)
	a = m.M
	b = m.StepsLeft
	aX = cg
aq:
	F = base.B2i32(aX != E)
	G = aW
	goto q
ap:
	aX = aj<<8 | 14
	goto aq
r:
	if F != 0 {
		H = E
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000000
	goto s
t:
	aZ = 1
	m.StepsLeft = b - 1
	cj = Fn8298(m, d, c, aZ, e)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aZ {
		l = d
		n = c
		o = E
		p = F
		r = f
		q = 0
		goto a
	}
	ak = cj
	goto u
w:
	al = *(*int32)(unsafe.Add(a, _consts[31]))
	if al&1 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	cn = Fn9954(m, al)
	a = m.M
	b = m.StepsLeft
	a0 = cn
as:
	I = base.B2i32(a0 != H)
	goto x
ar:
	a0 = al<<8 | 14
	goto as
y:
	if I != 0 {
		J = H
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000
	goto z
A:
	am = 1
	m.StepsLeft = b - 1
	cq = Fn8298(m, d, c, am, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == am {
		l = d
		n = c
		o = H
		p = I
		r = f
		q = am
		goto a
	}
	an = cq
	goto B
D:
	ao = *(*int32)(unsafe.Add(a, _consts[32]))
	if ao&1 != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	cu = Fn9954(m, ao)
	a = m.M
	b = m.StepsLeft
	a1 = cu
au:
	K = base.B2i32(a1 != J)
	goto E
at:
	a1 = ao<<8 | 14
	goto au
F:
	if K != 0 {
		L = J
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000
	goto G
H:
	a2 = 1
	m.StepsLeft = b - 1
	cx = Fn8298(m, d, c, a2, e)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == a2 {
		l = d
		n = c
		o = J
		p = K
		r = f
		q = 2
		goto a
	}
	ap = cx
	goto I
K:
	aq = *(*int32)(unsafe.Add(a, _consts[33]))
	if aq&1 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	cB = Fn9954(m, aq)
	a = m.M
	b = m.StepsLeft
	a3 = cB
aw:
	N = base.B2i32(a3 != L)
	goto L
av:
	a3 = aq<<8 | 14
	goto aw
M:
	a4 = cC
	goto N
O:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 3) != 0 {
		goto ax
	}
	ar = L
ay:
	cG = m.G1
	if cG == 0 {
		u = d
		v = c
		k = ar
		w = N
		y = f
		goto b
	}
	U = ar
	goto P
ax:
	m.StepsLeft = b - 1
	cE = Fn8298(m, d, c, 0, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = d
		n = c
		o = L
		p = N
		r = f
		q = 3
		goto a
	}
	ar = cE
	goto ay
Q:
	as = *(*int32)(unsafe.Add(a, _consts[34]))
	if as&1 != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	cI = Fn9954(m, as)
	a = m.M
	b = m.StepsLeft
	a5 = cI
aA:
	O = base.B2i32(a5 != U)
	goto R
az:
	a5 = as<<8 | 14
	goto aA
S:
	if O != 0 {
		i = d
		P = U
		S = f
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000000
	bI = float64(1e+06)
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	a6 = base.B2i32(B != 1)
	if a6 == 0 {
		goto aB
	}
	bL = 1000000
	if bL <= B {
		goto aC
	}
	bM = B
aD:
	bN = 1000000
	if B <= bN {
		goto aE
	}
	bO = B
aF:
	aP = bO
	aQ = bM
	bP = aP
	z = aQ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = base.I64_rem_s(bP, z)
	if bQ != 0 {
		aP = z
		aQ = bQ
		bP = aP
		z = aQ
		goto aG
	}
	a7 = base.B2i32(z == 1)
	if z == 1 {
		at = a7
		aL = bI
		aR = B
		goto f
	}
	eR = base.I64_div_s(int64(1000000), z)
	*(*int64)(unsafe.Add(a, uint32(c))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(e)))
	bR = base.I64_div_s(eS, z)
	*(*int64)(unsafe.Add(a, uint32(e))) = bR
	eT = *(*int64)(unsafe.Add(a, uint32(c)))
	at = a7
	aL = base.F64_convert_i64_s(eT)
	aR = bR
f:
	eU = *(*int64)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = a8
	au = at
	R = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i64_s(eU), float64(1e+09)), base.F64_convert_i32_s(a8)), aL), base.F64_convert_i64_s(aR))
	goto T
aB:
	at = a6
	aL = bI
	aR = 1
	goto f
aC:
	bM = bL
	goto aD
aE:
	bO = bN
	goto aF
U:
	W = 0
	cL = m.G1
	if cL == 2 {
		goto aH
	}
	aM = R
	a9 = W
	ba = W
	bb = W
aI:
	cT = m.G1
	if cT == 2 {
		goto aJ
	}
	av = W
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	Y = a9
	Z = ba
	ax = bb
aM:
	c3 = m.G1
	bd = 0
	if base.B2i32(c3 == bd)|base.B2i32(av == bd) != 0 {
		goto aN
	}
	h = Y
aO:
	c6 = m.G1
	if c6 == 0 {
		goto aP
	}
	ay = Z
aQ:
	c7 = m.G1
	if c7 == 0 {
		goto aR
	}
aS:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(av == 1) != 0 {
		goto aT
	}
c:
	db = m.G1
	if db == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dl = m.G1
	if dl == 1 {
		l = V
		n = c
		o = au
		p = O
		r = R
		q = 4
		goto a
	}
	az = bi
	goto V
aH:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cP)))
	eO = *(*float64)(unsafe.Add(a, uint32(X)))
	cQ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aM = eO
	a9 = cS
	ba = cQ
	bb = cR
	goto aI
h:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bh
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*float64)(unsafe.Add(a, uint32(aa))) = aM
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = ax
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	bi = 0
	goto g
aJ:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	av = cZ
	goto aK
aL:
	c1 = m.G0
	aw = c1 - 16
	m.G0 = aw
	m.StepsLeft = b - 1
	bc = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bc
	c2 = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = bc
	Z = c2
	ax = aw
	goto aM
aN:
	m.StepsLeft = b - 1
	c4 = Fn5601(m, Y, Z, 4, 20)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bf = Y
		bg = Z
		bh = 0
		goto h
	}
	h = c4
	goto aO
aP:
	*(*float64)(unsafe.Add(a, uint32(h+12))) = aM
	ay = base.B2i32(h == 0)
	goto aQ
aR:
	if ay != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if c8&8 != 0 {
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn10560(m, h)
	a = m.M
	b = m.StepsLeft
	be = 1
	da = m.G1
	if da == be {
		bf = h
		bg = ay
		bh = be
		goto h
	}
	goto c
aU:
	m.G0 = ax + 16
	bi = h
	goto g
X:
	aA = *(*int32)(unsafe.Add(a, _consts[36]))
	if aA&1 != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	do = Fn9954(m, aA)
	a = m.M
	b = m.StepsLeft
	bj = do
aW:
	t = base.B2i32(bj != P)
	goto Y
aV:
	bj = aA<<8 | 14
	goto aW
Z:
	if t != 0 {
		A = P
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 1000
	goto aa
ab:
	dr = m.G1
	if dr == 2 {
		goto aX
	}
	ab = i
	bJ = float64(0)
aY:
	dx = m.G1
	if dx == 2 {
		goto aZ
	}
	bl = 0
a0:
	dE = m.G1
	if dE == 0 {
		goto a1
	}
	aB = ab
	aN = bJ
a2:
	dF = m.G1
	bn = 0
	if base.B2i32(dF == bn)|base.B2i32(bl == bn) != 0 {
		goto a3
	}
	bo = aB
a4:
	dI = m.G1
	if dI == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dS = m.G1
	if dS == 1 {
		l = i
		n = c
		o = P
		p = t
		r = S
		q = 5
		goto a
	}
	aC = bq
	goto ac
aX:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(bk)))
	eP = *(*float64)(unsafe.Add(a, uint32(bk)+4))
	ab = dw
	bJ = eP
	goto aY
a6:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aB
	*(*float64)(unsafe.Add(a, uint32(bp)+4)) = aN
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	bq = 0
	goto i
aZ:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bl = dD
	goto a0
a1:
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	if C == 1 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	if T == 1 {
		goto e
	}
	if C < T {
		goto a7
	}
	bS = T
a8:
	if T < C {
		goto a9
	}
	bT = T
ba:
	aS = bT
	aT = bS
	bU = aS
	D = aT
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = base.I64_rem_s(bU, D)
	if bV != 0 {
		aS = D
		aT = bV
		bU = aS
		D = aT
		goto bb
	}
	if D == 1 {
		goto e
	}
	eV = base.I64_div_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(c))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(e)))
	eX = base.I64_div_s(eW, D)
	*(*int64)(unsafe.Add(a, uint32(e))) = eX
e:
	eY = *(*int64)(unsafe.Add(a, uint32(ab)))
	bm = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	eZ = *(*int64)(unsafe.Add(a, uint32(c)))
	e0 = *(*int64)(unsafe.Add(a, uint32(e)))
	aB = bm
	aN = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i64_s(eY), float64(1e+09)), base.F64_convert_i32_s(bm)), base.F64_convert_i64_s(eZ)), base.F64_convert_i64_s(e0))
	goto a2
a7:
	bS = C
	goto a8
a9:
	bT = C
	goto ba
a3:
	m.StepsLeft = b - 1
	dG = Fn7391(m, aN)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto a6
	}
	bo = dG
	goto a4
a5:
	bq = bo
	goto i
ae:
	if A != 2 {
		goto bc
	}
	bs = c
bd:
	e1 = *(*int64)(unsafe.Add(a, uint32(i)))
	bt = *(*int32)(unsafe.Add(a, uint32(i+8)))
	e2 = *(*int64)(unsafe.Add(a, uint32(e)))
	aD = bt
	aE = bs
	ah = base.F64_div(base.F64_add(base.F64_mul(base.F64_convert_i64_s(e1), float64(1e+09)), base.F64_convert_i32_s(bt)), base.F64_convert_i64_s(e2))
	goto af
bc:
	Q = *(*int32)(unsafe.Add(a, _consts[37]))
	if Q&1 != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	dV = Fn9954(m, Q)
	a = m.M
	b = m.StepsLeft
	br = dV
bf:
	if br != A {
		bF = i
		bG = Q
		aJ = A
		bH = t
		bK = S
		goto aj
	}
	bs = Q
	goto bd
be:
	br = Q<<8 | 14
	goto bf
ag:
	ac = 0
	dX = m.G1
	if dX == 2 {
		goto bg
	}
	aO = ah
	bu = ac
	bv = ac
	bw = ac
bh:
	d5 = m.G1
	if d5 == 2 {
		goto bi
	}
	aF = ac
bj:
	ec = m.G1
	if ec == 0 {
		goto bk
	}
	ae = bu
	af = bv
	aH = bw
bl:
	ef = m.G1
	by = 0
	if base.B2i32(ef == by)|base.B2i32(aF == by) != 0 {
		goto bm
	}
	j = ae
bn:
	ei = m.G1
	if ei == 0 {
		goto bo
	}
	aI = af
bp:
	ej = m.G1
	if ej == 0 {
		goto bq
	}
br:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aF == 1) != 0 {
		goto bs
	}
d:
	en = m.G1
	if en == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ex = m.G1
	if ex == 1 {
		l = aD
		n = aE
		o = A
		p = t
		r = ah
		q = 6
		goto a
	}
	bE = bD
	goto ah
bg:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 20
	d1 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d1)))
	eQ = *(*float64)(unsafe.Add(a, uint32(ad)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aO = eQ
	bu = d4
	bv = d2
	bw = d3
	goto bh
k:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bC
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*float64)(unsafe.Add(a, uint32(ag))) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aH
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	bD = 0
	goto j
bi:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aF = eb
	goto bj
bk:
	ed = m.G0
	aG = ed - 16
	m.G0 = aG
	m.StepsLeft = b - 1
	bx = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bx
	ee = *(*int32)(unsafe.Add(a, _consts[35]))
	ae = bx
	af = ee
	aH = aG
	goto bl
bm:
	m.StepsLeft = b - 1
	eg = Fn5601(m, ae, af, 4, 20)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bA = ae
		bB = af
		bC = 0
		goto k
	}
	j = eg
	goto bn
bo:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = aO
	aI = base.B2i32(j == 0)
	goto bp
bq:
	if aI != 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ek&8 != 0 {
		goto d
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn10560(m, j)
	a = m.M
	b = m.StepsLeft
	bz = 1
	em = m.G1
	if em == bz {
		bA = j
		bB = aI
		bC = bz
		goto k
	}
	goto d
bt:
	m.G0 = aH + 16
	bD = j
	goto j
ai:
	m.G0 = G + 16
	m.StepsLeft = b
	return k
ak:
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	eA = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = eA
	goto al
am:
	m.StepsLeft = b - 1
	Fn5036(m, aK, 25386639, G)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		l = aK
		n = bG
		o = aJ
		p = bH
		r = bK
		q = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8472(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cL, cM, cN, cO, cP, t, cQ, cR, cS, cT, cU, cV, cW, c, ao int32
	var bc, ap, aq, v, h, cX, i, cY, cZ, c0, c1, c2, c3, c4, f, c5 int32
	var bd, ar, c6, c7, c8, c9, da, L, db, dc, dd, de, as, at, N, be int32
	var df, dg, dh, di, dj, dk, dl, bf, dm, dn, z, au, av, do, bg, aw int32
	var dp, dq, bh, dr, ds, dt, du, dv, dw, dx, O, dy, dz, dA, bi, dB int32
	var bj, dC, bk, bl, A, B, j, dD, bm, dE, ax, dF, dG, dH, dI, dJ int32
	var P, dK, dL, dM, dN, ay, az, Q, bn, dO, dP, dQ, dR, dS, dT, dU int32
	var bo, dV, dW, C, aA, aB, dX, bp, aC, dY, dZ, bq, d0, d1, d2, d3 int32
	var d4, d5, d6, R, d7, d8, d9, br, bs, ea, bt, eb, S, ec, aD, ed int32
	var bu, bv, bw, bx, ee, aE, by, bz, ef, T, aF, eg, bA, eh, ei, ej int32
	var ek, el, em, en, w, eo, ep, eq, er, es, et, eu, bB, ev, ew, bC int32
	var U, ex, bD, ey, ez, bE, bF, aG, eA, bG, eB, eC, eD, eE, eF, eG int32
	var bH, eH, eI, eJ, eK, eL, eM, eN, eO, aH, eP, bI, bJ, eQ, bK, bL int32
	var eR, aI, eS, eT, bM, V, D, E, eU, aJ, aK, eV, eW, eX, bN, bO int32
	var aL, eY, bP, W, d, eZ, bQ, aM, X, e0, bR, g, bS, bT, bU, bV int32
	var e1, aN, bW, aO, aP, e2, x, F, Y, aQ, aR, e3, aS, Z, bX, aT int32
	var aa, ab, e4, e5, e6, ac, ad, ae, e7, bY, bZ, b0, b1, b2, b3, b4 int32
	var e8, b5, b6, G, af, ag, e9, fa, b7, b8, H, I, b9, ca, fb, aU int32
	var fc, fd, fe, ff, fg, ah, fh, fi, fj, fk, aV, aW, ai, cb, fl, fm int32
	var fn, fo, fp, fq, fr, cc, fs, ft, J, aX, aY, fu, cd, aZ, fv, fw int32
	var ce, fx, fy, fz, fA, fB, fC, fD, aj, fE, fF, fG, cf, fH, cg, fI int32
	var ak, fJ, a0, fK, ch, ci, cj, fL, ck, fM, fN, cl, cm, fO, fP, a1 int32
	var al, fQ, fR, e, fS, a2, fT, fU, fV, fW, fX, fY, fZ, cn, f0, f1 int32
	var f2, f3, f4, f5, f6, a3, f7, co, am, cp, f8, a4, cq, a5, f9, cr int32
	var y, cs, ga, a6, ct, gb, gc, K, cu, cv, cw, gd, cx, a7, ge, cy int32
	var cz, gf, gg, a8, gh, cA, gi, gj, cB, cC, gk, gl, gm, gn, gp, cD int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, a9, gz, gA, gB, gC, ba, gD int32
	var bb, cE, an, cF, gE, cG, cH, gF, gG, gH, cI, gI, cJ, gJ, cK, gK int32
	var k, l, n, o, p, q, r, gL, gM, gN, gO, gP, gQ, u, gR, gS int32
	var gT int32
	s = 0
	cL = m.G1
	if cL == 2 {
		goto m
	}
	c = l0
	ao = s
	bc = s
	ap = s
	aq = s
	v = s
	h = s
n:
	cX = m.G1
	if cX != 0 {
		goto o
	}
	i = c + 36
p:
	cY = m.G1
	if cY == 2 {
		goto q
	}
	f = s
r:
	c5 = m.G1
	bd = 0
	if base.B2i32(c5 == bd)|base.B2i32(f == bd) != 0 {
		goto s
	}
	bj = ao
t:
	dC = m.G1
	if dC == 0 {
		goto u
	}
	A = bj
	B = ap
	j = aq
v:
	dD = m.G1
	if B != 0 {
		goto w
	}
	bm = 1
x:
	if bm != 0 {
		goto y
	}
	bw = A
	bx = B
z:
	ee = m.G1
	if ee == 0 {
		goto A
	}
	T = bw
	aF = bx
B:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	eN = m.G1
	if eN == 0 {
		goto E
	}
	V = T
	D = i
	E = aF
F:
	eU = m.G1
	if eU == 0 {
		goto G
	}
	aK = V
H:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	eX = m.G1
	if eX == 0 {
		goto K
	}
	bO = aK
L:
	aL = bO
b:
	eY = m.G1
	if eY == 0 {
		goto M
	}
	W = aL
	d = v
N:
	eZ = m.G1
	if eZ == 0 {
		goto O
	}
	aM = W
	X = D
P:
	e0 = m.G1
	if X != 0 {
		goto Q
	}
	bR = 1
R:
	if bR != 0 {
		goto S
	}
	b0 = aM
	b1 = X
	b2 = E
	b3 = j
	b4 = h
T:
	e8 = m.G1
	if e8 == 0 {
		goto U
	}
V:
	b5 = b0
	b6 = b1
	G = b2
	af = b3
	ag = b4
W:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto X
	}
	b7 = c + 84
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	H = b8
	I = b7
	b9 = base.B2i32(b8 == 0)
Y:
	if b9 != 0 {
		goto Z
	}
	ca = 1
aa:
	if ca != 0 {
		goto ab
	}
	cj = H
ac:
	fL = m.G1
	if fL == 0 {
		goto ad
	}
	a1 = cj
	al = I
ae:
	fQ = m.G1
	if fQ == 0 {
		goto af
	}
	e = a1
ag:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	gw = m.G1
	if gw == 0 {
		goto aj
	}
	a9 = e
ak:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	gB = m.G1
	if gB == 0 {
		goto c
	}
an:
	gC = m.G1
	if gC == 0 {
		goto ao
	}
c:
	gH = m.G1
	if gH == 0 {
		goto ap
	}
aq:
	m.StepsLeft = b
	return
a:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = r
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 28
	m.StepsLeft = b
	return
m:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 28
	cP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = cQ
	ao = cV
	bc = cW
	ap = cR
	aq = cS
	v = cT
	h = cU
	goto n
o:
	i = bc
	goto p
q:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto r
s:
	ar = 0
	c6 = m.G1
	if c6 == 2 {
		goto ar
	}
	as = i
	at = 4022
	N = ar
	be = ar
as:
	df = m.G1
	if df == 2 {
		goto at
	}
	bf = ar
au:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	au = at
	av = be
aw:
	do = m.G1
	bg = 0
	if base.B2i32(do == bg)|base.B2i32(bf == bg) != 0 {
		goto ax
	}
	bh = N
ay:
	dr = m.G1
	if dr == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dB = m.G1
	if dB == 1 {
		k = ao
		l = i
		n = ap
		o = aq
		p = v
		q = h
		r = 0
		goto a
	}
	bj = bi
	goto t
ar:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	dc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(L)+8))
	de = *(*int32)(unsafe.Add(a, uint32(L)+12))
	as = db
	at = dc
	N = dd
	be = de
	goto as
aA:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = aw
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = av
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bi = 0
	goto d
at:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bf = dl
	goto au
av:
	dn = m.G0
	z = dn - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at
	au = z + 8
	av = z
	goto aw
ax:
	aw = 0
	m.StepsLeft = b - 1
	dp = Fn9403(m, as, 4430, aw, au, aw)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aA
	}
	bh = dp
	goto ay
az:
	m.G0 = av + 16
	bi = bh
	goto d
u:
	bk = c + 288
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	A = bk
	B = base.B2i32(bl == 0)
	j = bl
	goto v
w:
	bm = dD
	goto x
y:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 1) != 0 {
		goto aB
	}
	bt = B
aC:
	eb = m.G1
	if eb == 0 {
		goto aD
	}
	bv = A
aE:
	bw = bv
	bx = bt
	goto z
aB:
	ax = 0
	dF = m.G1
	if dF == 2 {
		goto aF
	}
	ay = j
	az = 4021
	Q = ax
	bn = ax
aG:
	dO = m.G1
	if dO == 2 {
		goto aH
	}
	bo = ax
aI:
	dV = m.G1
	if dV == 0 {
		goto aJ
	}
	aA = az
	aB = bn
aK:
	dX = m.G1
	bp = 0
	if base.B2i32(dX == bp)|base.B2i32(bo == bp) != 0 {
		goto aL
	}
	bq = Q
aM:
	d0 = m.G1
	if d0 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = 1
	ea = m.G1
	if ea == bs {
		k = A
		l = i
		n = B
		o = j
		p = v
		q = h
		r = bs
		goto a
	}
	bt = br
	goto aC
aF:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	dL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ay = dK
	az = dL
	Q = dM
	bn = dN
	goto aG
aO:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aC
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ay
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aB
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	br = 0
	goto e
aH:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bo = dU
	goto aI
aJ:
	dW = m.G0
	C = dW - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = az
	aA = C + 8
	aB = C
	goto aK
aL:
	aC = 0
	m.StepsLeft = b - 1
	dY = Fn9403(m, ay, 4430, aC, aA, aC)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto aO
	}
	bq = dY
	goto aM
aN:
	m.G0 = aB + 16
	br = bq
	goto e
aD:
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	ec = *(*int32)(unsafe.Add(a, uint32(S+20)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 5 <= uint32(aD) {
		goto aP
	}
	bu = 0
aQ:
	m.StepsLeft = b - 1
	Fn5800(m, ec, int32(int64(bu)+int64(int32(12)<<(uint(aD)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, S, 24)
	a = m.M
	b = m.StepsLeft
	bv = S
	goto aE
aP:
	ed = *(*int32)(unsafe.Add(a, uint32(aD<<3)+uint32(_consts[38])))
	bu = ed << 2
	goto aQ
A:
	aE = *(*int32)(unsafe.Add(a, uint32(c+292)))
	by = 0
	bz = base.B2i32(aE == by)
	if bz == by {
		goto aR
	}
aS:
	T = c + 16
	aF = bz
	goto B
aR:
	ef = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	m.StepsLeft = b - 1
	Fn5703(m, ef)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5703(m, aE)
	a = m.M
	b = m.StepsLeft
	goto aS
C:
	bA = 0
	eh = m.G1
	if eh == 2 {
		goto aT
	}
	w = T
aU:
	eo = m.G1
	if eo == 2 {
		goto aV
	}
	bB = bA
aW:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto aX
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if bC != 0 {
		goto aY
	}
aZ:
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(w+16))) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bE = ez
a0:
	if bE != 0 {
		goto a1
	}
	bF = 1
a2:
	aG = 0
	eA = m.G1
	if base.B2i32(eA == aG)|base.B2i32(bB == aG) != 0 {
		goto a3
	}
	bG = aG
a4:
	if bG != 0 {
		goto a5
	}
f:
	eM = m.G1
	if eM == 1 {
		k = T
		l = i
		n = aF
		o = j
		p = v
		q = h
		r = 2
		goto a
	}
	goto D
aT:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	w = en
	goto aU
a6:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + bH
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = w
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + bH
	goto f
aV:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bB = eu
	goto aW
aX:
	bE = bA
	goto a0
aY:
	U = bC
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ex | 2
	bD = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if bD != 0 {
		U = bD
		goto a7
	}
	goto aZ
a1:
	bF = ev
	goto a2
a3:
	bG = bF
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn11448(m, w)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto a6
	}
	goto f
E:
	eO = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 5 <= uint32(aH) {
		goto a8
	}
	bI = 0
a9:
	m.StepsLeft = b - 1
	Fn5800(m, eO, int32(int64(bI)+int64(int32(12)<<(uint(aH)%32))))
	a = m.M
	b = m.StepsLeft
	bJ = c + 324
	eQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 0
	bL = base.B2i32(eQ == bK)
	if bL == bK {
		goto ba
	}
bb:
	bM = *(*int32)(unsafe.Add(a, uint32(c+328)))
	V = base.B2i32(bM == 0)
	D = bM
	E = bL
	goto F
a8:
	eP = *(*int32)(unsafe.Add(a, uint32(aH<<3)+uint32(_consts[38])))
	bI = eP << 2
	goto a9
ba:
	eR = m.G0
	aI = eR - 16
	m.G0 = aI
	eS = *(*int32)(unsafe.Add(a, _consts[39]))
	if eS == 0 {
		goto bc
	}
bd:
	m.G0 = aI + 16
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	goto bb
bc:
	m.StepsLeft = b - 1
	eT = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = eT
	goto bd
G:
	if V != 0 {
		aL = V
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	if aJ != 0 {
		aL = aJ
		goto b
	}
	aK = aJ
	goto H
I:
	m.StepsLeft = b - 1
	Fn5731(m, D)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		k = aK
		l = D
		n = E
		o = j
		p = v
		q = h
		r = 3
		goto a
	}
	goto J
K:
	bN = c + 328
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = bN
	goto L
M:
	bP = *(*int32)(unsafe.Add(a, uint32(c+68)))
	W = base.B2i32(bP == 0)
	d = bP
	goto N
O:
	if W != 0 {
		b5 = W
		b6 = D
		G = E
		af = j
		ag = h
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = bQ
	X = base.B2i32(d == bQ)
	goto P
Q:
	bR = e0
	goto R
S:
	g = aM
	bS = X
	bT = E
	bU = j
	bV = h
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = m.G1
	if e1 == 0 {
		goto bf
	}
	x = g
	F = bS
	Y = bT
	aQ = bU
	aR = bV
bg:
	e3 = m.G1
	if e3 == 0 {
		goto bh
	}
	aT = Y
	aa = aQ
	ab = aR
bi:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(f == 4) != 0 {
		goto bj
	}
bk:
	e6 = m.G1
	if e6 == 0 {
		goto bl
	}
bm:
	ac = aT
	ad = aa
	ae = ab
g:
	e7 = m.G1
	if e7 == 0 {
		goto bn
	}
	bZ = F
bo:
	b0 = x
	b1 = bZ
	b2 = ac
	b3 = ad
	b4 = ae
	goto T
bf:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = 4
	aO = g + bW
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN+bW))) = aP
	*(*int32)(unsafe.Add(a, uint32(aP))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO))) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	x = aN
	F = g
	Y = base.B2i32(e2 != 1)
	aQ = aO
	aR = aP
	goto bg
bh:
	if Y != 0 {
		ac = Y
		ad = aQ
		ae = aR
		goto g
	}
	aS = F - 4
	Z = *(*int32)(unsafe.Add(a, uint32(aS)))
	bX = base.B2i32(Z == 0)
	if Z == 0 {
		ac = bX
		ad = aS
		ae = Z
		goto g
	}
	aT = bX
	aa = aS
	ab = Z
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn8313(m, ab)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		k = x
		l = F
		n = aT
		o = aa
		p = d
		q = ab
		r = 4
		goto a
	}
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5800(m, F-12, 24)
	a = m.M
	b = m.StepsLeft
	bY = base.B2i32(x != d)
	if x != d {
		g = x
		bS = bY
		bT = ac
		bU = ad
		bV = ae
		goto be
	}
	bZ = bY
	goto bo
U:
	m.StepsLeft = b - 1
	Fn5800(m, d, 12)
	a = m.M
	b = m.StepsLeft
	goto V
X:
	H = b5
	I = b6
	b9 = G
	goto Y
Z:
	ca = e9
	goto aa
ab:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 5) != 0 {
		goto bp
	}
	cg = H
bq:
	fI = m.G1
	if fI == 0 {
		goto br
	}
	ci = cg
bs:
	cj = ci
	goto ac
bp:
	aU = 0
	fc = m.G1
	if fc == 2 {
		goto bt
	}
	aV = H
	aW = 4023
	ai = aU
	cb = aU
bu:
	fl = m.G1
	if fl == 2 {
		goto bv
	}
	cc = aU
bw:
	fs = m.G1
	if fs == 0 {
		goto bx
	}
	aX = aW
	aY = cb
by:
	fu = m.G1
	cd = 0
	if base.B2i32(fu == cd)|base.B2i32(cc == cd) != 0 {
		goto bz
	}
	ce = ai
bA:
	fx = m.G1
	if fx == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fH = m.G1
	if fH == 1 {
		k = H
		l = I
		n = G
		o = af
		p = d
		q = ag
		r = 5
		goto a
	}
	cg = cf
	goto bq
bt:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 16
	fg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(ah)))
	fi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aV = fh
	aW = fi
	ai = fj
	cb = fk
	goto bu
bC:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aZ
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aY
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 16
	cf = 0
	goto h
bv:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cc = fr
	goto bw
bx:
	ft = m.G0
	J = ft - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aW
	aX = J + 8
	aY = J
	goto by
bz:
	aZ = 0
	m.StepsLeft = b - 1
	fv = Fn9403(m, aV, 4430, aZ, aX, aZ)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto bC
	}
	ce = fv
	goto bA
bB:
	m.G0 = aY + 16
	cf = ce
	goto h
br:
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 5 <= uint32(a0) {
		goto bD
	}
	ch = 0
bE:
	m.StepsLeft = b - 1
	Fn5800(m, fJ, int32(int64(ch)+int64(int32(12)<<(uint(a0)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, ak, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	ci = ak
	goto bs
bD:
	fK = *(*int32)(unsafe.Add(a, uint32(a0<<3)+uint32(_consts[38])))
	ch = fK << 2
	goto bE
ad:
	ck = c + 276
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if fM == 1 {
		goto bF
	}
bG:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	fP = *(*int32)(unsafe.Add(a, _consts[40]))
	a1 = fO
	al = fP
	goto ae
bF:
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(fN)
	cl = *(*int32)(unsafe.Add(a, uint32(c+272)))
	cm = *(*int32)(unsafe.Add(a, uint32(c+268)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	*(*int32)(unsafe.Add(a, uint32(cm+4))) = cl
	goto bG
af:
	if a1 != 0 {
		goto an
	}
	fR = *(*int32)(unsafe.Add(a, uint32(al+32)))
	e = fR
	goto ag
ah:
	a2 = 0
	fT = m.G1
	if fT == 2 {
		goto bH
	}
	cn = a2
bI:
	f0 = m.G1
	if f0 == 2 {
		goto bJ
	}
	a3 = a2
bK:
	f7 = m.G1
	if f7 == 0 {
		goto bL
	}
	am = cn
	cp = a2
bM:
	f8 = m.G1
	if f8 == 0 {
		goto bN
	}
	a7 = am
bO:
	ge = m.G1
	cy = 0
	if base.B2i32(ge == cy)|base.B2i32(a3 == cy) != 0 {
		goto bP
	}
bQ:
	gg = m.G1
	if gg == 0 {
		goto bR
	}
	a8 = a7
bS:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(a3 == 1) != 0 {
		goto bT
	}
bU:
	gj = m.G1
	if gj == 0 {
		goto bV
	}
i:
	gv = m.G1
	if gv == 1 {
		k = e
		l = al
		n = G
		o = af
		p = d
		q = ag
		r = 6
		goto a
	}
	goto ai
bH:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cn = fZ
	goto bI
j:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cC
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cD = 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + cD
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cB
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + cD
	goto i
bJ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	a3 = f6
	goto bK
bL:
	co = *(*int32)(unsafe.Add(a, uint32(c+132)))
	am = co
	cp = base.B2i32(co == 0)
	goto bM
bN:
	if cp == 0 {
		goto bW
	}
bX:
	goto i
bY:
	a7 = y
	goto bO
bW:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+136)))
	cq = *(*int32)(unsafe.Add(a, uint32(e+132)))
	a5 = cq + am
	if uint32(a5) <= uint32(a4) {
		goto bZ
	}
	if a4 != 0 {
		goto b0
	}
	cr = 64
b1:
	y = cr
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < uint32(a5) {
		y = y << 1
		goto b2
	}
	cs = e + 128
	ga = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.StepsLeft = b - 1
	a6 = Fn12695(m, ga, y<<2)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = y
	*(*int32)(unsafe.Add(a, uint32(cs))) = a6
	ct = 132
	gb = *(*int32)(unsafe.Add(a, uint32(c+ct)))
	gc = *(*int32)(unsafe.Add(a, uint32(e+ct)))
	K = gb
	cu = a6
	cv = gc
b3:
	if 1073741824 <= uint32(K) {
		a8 = K
		goto bS
	}
	if K == 0 {
		goto k
	}
	cw = K << 2
	if cw == 0 {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c+128)))
	base.MemoryCopy(m, cv<<2+cu, gd, cw)
k:
	cx = 132
	*(*int32)(unsafe.Add(a, uint32(e+cx))) = a5
	*(*int32)(unsafe.Add(a, uint32(c+cx))) = 0
	goto bX
bZ:
	f9 = *(*int32)(unsafe.Add(a, uint32(e+128)))
	K = am
	cu = f9
	cv = cq
	goto b3
b0:
	cr = a4
	goto b1
bP:
	cz = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25167490, cz)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cB = a7
		cC = cz
		goto j
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.StepsLeft = b - 1
	Fn5710(m, 4, a8)
	a = m.M
	b = m.StepsLeft
	cA = 1
	gi = m.G1
	if gi == cA {
		cB = a8
		cC = cA
		goto j
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	gx = *(*int32)(unsafe.Add(a, _consts[40]))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+32)))
	a9 = gy
	goto ak
al:
	m.StepsLeft = b - 1
	Fn8309(m, a9, c)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		k = a9
		l = al
		n = G
		o = af
		p = d
		q = ag
		r = 7
		goto a
	}
	goto am
ao:
	ba = *(*int32)(unsafe.Add(a, _consts[40]))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(c+152))))
	if gD == 1 {
		goto b4
	}
b5:
	goto c
b4:
	bb = *(*int32)(unsafe.Add(a, uint32(ba+600)))
	if bb == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ba+596)))
	an = cE
	cF = bb
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(an)))
	if c != gE {
		goto b7
	}
	cH = bb - 1
	*(*int32)(unsafe.Add(a, uint32(ba+600))) = cH
	gF = *(*int32)(unsafe.Add(a, uint32(cE+cH<<2)))
	*(*int32)(unsafe.Add(a, uint32(an))) = gF
l:
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(c+152))) = uint8(gG)
	goto b5
b7:
	cG = cF - 1
	if cG != 0 {
		an = an + 4
		cF = cG
		goto b6
	}
	goto l
ap:
	cI = c + 128
	gI = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.StepsLeft = b - 1
	Fn12693(m, gI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+136))) = 0
	*(*int64)(unsafe.Add(a, uint32(cI))) = 0
	cJ = c + 140
	gJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.StepsLeft = b - 1
	Fn12693(m, gJ)
	a = m.M
	b = m.StepsLeft
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(c+148))) = cK
	*(*int64)(unsafe.Add(a, uint32(cJ))) = 0
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	if gK == cK {
		goto b8
	}
b9:
	goto aq
b8:
	m.StepsLeft = b - 1
	Fn5800(m, c, 336)
	a = m.M
	b = m.StepsLeft
	goto b9
}
func Fn8586(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, bA, bB, bC, bD, bE, t, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, p, u, a2, Z, aa, a3, ab, ac, ad, L, bP, bQ, bR, bS, bT int32
	var bU, bV, s, bW, bX, a4, bY, ae, H, bZ, a5, b0, b1, aA, b2, af int32
	var b3, a6, b4, aB, a7, a8, b5, aC, b6, aD, b7, b8, b, ag, d, f int32
	var g, I, q, b9, ca, T, cb, cc, a9, cd, P, ce, aE, e, cf, aF int32
	var r, ah, cg, ch, U, ci, cj, ck, Q, cl, aG, h, cm, ai, cn, co int32
	var aj, cp, ba, cq, cr, R, cs, ct, cu, cv, ak, cw, V, cx, cy, cz int32
	var bb, al, cA, bc, cB, cC, am, cD, cE, bd, N, aH, cF, cG, W, cH int32
	var cI, cJ, S, cK, aI, be, an, ao, J, cL, aJ, cM, bf, aK, X, cN int32
	var cO, cP, K, cQ, cR, ap, bg, bh, aL, aM, aN, aO, cS, bi, j, k int32
	var i, l, n, o, cT, bj, O, aP, aQ, aR, aS, aT, aU, aV, cU, cV int32
	var bk, Y, aq, cW, bl, aW, cX, bm, bn, ar, as, cY, at, cZ, c0, c1 int32
	var c2, c3, au, c4, c5, c6, c7, aX, bo, bp, bq, c8, c9, da, db, dc int32
	var dd, de, aY, df, dg, aZ, dh, av, aw, a0, ax, di, br, dj, dk, ay int32
	var dl, dm, bs, bt, dn, do, bu, dp, bv, bw, dq, bx, by, dr, ds, dt int32
	var du, dv, dw, az, dx, dy, dz, bz, dA, a1, dB, dC, dD, dE, v, w int32
	var x, y, z, A, B, C, D, E, dF, dG, dH, dI, dJ, dK, F, dL int32
	var dM, dN int32
	G = 0
	bA = m.G1
	if bA == 2 {
		goto l
	}
	p = l0
	u = l1
	a2 = G
	Z = G
	aa = G
	a3 = G
	ab = G
	ac = G
	ad = G
	L = G
m:
	bP = m.G1
	if bP == 2 {
		goto n
	}
	s = G
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	ae = a2
	H = a3
q:
	bZ = m.G1
	a5 = 0
	if base.B2i32(bZ == a5)|base.B2i32(s == a5) != 0 {
		goto r
	}
	aA = ae
s:
	b2 = m.G1
	if b2 != 0 {
		goto t
	}
	af = base.B2i32(aA == 0)
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	b = u
	ag = af
	d = Z
	f = aa
	g = ab
	I = ac
	q = ad
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	T = ag
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(s == 1) != 0 {
		goto z
	}
	P = L
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
C:
	aE = T
	e = P
e:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	r = p
	ah = aE
E:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	U = ah
G:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(s == 2) != 0 {
		goto H
	}
	Q = I
I:
	cl = m.G1
	if cl == 0 {
		goto J
	}
K:
	aG = U
	h = Q
f:
	cm = m.G1
	if cm != 0 {
		goto L
	}
	ai = base.B2i32(d == 2)
M:
	cn = m.G1
	if cn == 0 {
		goto N
	}
	aj = ai
O:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(s == 3) != 0 {
		goto P
	}
	R = aj
Q:
	cs = m.G1
	if base.B2i32(cs == 0)&base.B2i32(R == 2) != 0 {
		aL = r
		aM = b
		aN = R
		aO = d
		goto g
	}
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(s == 4) != 0 {
		goto R
	}
	ak = R
S:
	cw = m.G1
	if cw == 0 {
		goto T
	}
	V = ak
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	al = r
W:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(s == 5) != 0 {
		goto X
	}
	am = al
Y:
	cD = m.G1
	if cD == 0 {
		goto Z
	}
	N = am
	aH = V
h:
	cF = m.G1
	if cF == 0 {
		goto aa
	}
	W = aH
ab:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(s == 6) != 0 {
		goto ac
	}
	S = d
ad:
	cK = m.G1
	if cK == 0 {
		goto ae
	}
	be = N
af:
	an = be
	ao = W
	J = S
d:
	cL = m.G1
	if cL == 0 {
		goto ag
	}
	aK = an
	X = ao
ah:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(s == 7) != 0 {
		goto ai
	}
	K = b
aj:
	cQ = m.G1
	if cQ == 0 {
		goto ak
	}
	bh = aK
al:
	aL = bh
	aM = K
	aN = X
	aO = J
g:
	cS = m.G1
	if cS != 0 {
		goto am
	}
	bi = 0
an:
	j = aL
	k = aM
	i = bi
	l = aO
	n = h
	o = e
a:
	cT = m.G1
	if cT == 0 {
		goto ao
	}
	bj = j
	O = k
	aP = i
	aQ = l
	aR = f
	aS = g
	aT = n
	aU = q
	aV = o
ap:
	cU = m.G1
	if cU == 0 {
		goto aq
	}
	ar = bj
	as = O
ar:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(s == 8) != 0 {
		goto as
	}
	a1 = as
at:
	dB = m.G1
	if dB == 0 {
		goto au
	}
av:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(s == 9) != 0 {
		goto aw
	}
ax:
	dE = m.G1
	if dE == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 40
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	p = bF
	u = bO
	a2 = bG
	Z = bH
	aa = bI
	a3 = bJ
	ab = bK
	ac = bL
	ad = bM
	L = bN
	goto m
b:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = E
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(F))) = v
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = D
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 40
	m.StepsLeft = c
	return 0
n:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	s = bV
	goto o
p:
	bX = m.G0
	a4 = bX - 48
	m.G0 = a4
	bY = *(*int32)(unsafe.Add(a, _consts[41]))
	ae = bY
	H = a4
	goto q
r:
	m.StepsLeft = c - 1
	b0 = Fn7598(m, u, ae)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		v = p
		w = u
		x = ae
		y = Z
		z = aa
		A = ab
		B = ac
		C = ad
		D = L
		E = 0
		goto b
	}
	aA = b0
	goto s
t:
	af = aA
	goto u
v:
	if af != 0 {
		bj = p
		O = u
		aP = af
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = L
		goto ap
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6&1040384 != 0 {
		goto az
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	aB = b4
aA:
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a8&1040384 != 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u+20)))
	aC = b5
aC:
	b6 = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aD = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b = b8
	ag = base.B2i32(a7 == 2)
	d = a7
	f = b7
	g = b6
	I = a6
	q = base.B2i32(u&3 == aD) & base.B2i32(u != aD) & base.B2i32(a8 < aD)
	goto w
az:
	aB = p + 16
	goto aA
aB:
	aC = u + 16
	goto aC
x:
	if ag != 0 {
		aE = ag
		e = L
		goto e
	}
	ca = base.B2i32(f == 2)
	if f == 2 {
		aE = ca
		e = L
		goto e
	}
	T = 0
	goto y
z:
	m.StepsLeft = c - 1
	cc = Fn8590(m, d, f)
	a = m.M
	c = m.StepsLeft
	a9 = 1
	cd = m.G1
	if cd == a9 {
		v = p
		w = b
		x = T
		y = d
		z = f
		A = g
		B = I
		C = q
		D = L
		E = a9
		goto b
	}
	P = cc
	goto A
B:
	if 0 < P {
		j = p
		k = b
		i = T
		l = d
		n = I
		o = P
		goto a
	}
	if q&base.B2i32(P == 0) != 0 {
		j = p
		k = b
		i = T
		l = d
		n = I
		o = P
		goto a
	}
	goto C
D:
	aF = 0
	r = base.B2i32(p&3 == aF) & base.B2i32(p != aF) & base.B2i32(I < aF)
	ah = base.B2i32(g == 2)
	goto E
F:
	if ah != 0 {
		aG = ah
		h = I
		goto f
	}
	ch = base.B2i32(b == 2)
	if b == 2 {
		aG = ch
		h = I
		goto f
	}
	U = 0
	goto G
H:
	m.StepsLeft = c - 1
	cj = Fn8590(m, b, g)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		v = r
		w = b
		x = U
		y = d
		z = f
		A = g
		B = I
		C = q
		D = e
		E = 2
		goto b
	}
	Q = cj
	goto I
J:
	if 0 < Q {
		j = r
		k = b
		i = U
		l = d
		n = Q
		o = e
		goto a
	}
	if base.B2i32(Q == 0)&r != 0 {
		j = r
		k = b
		i = U
		l = d
		n = Q
		o = e
		goto a
	}
	goto K
L:
	ai = aG
	goto M
N:
	if ai != 0 {
		V = ai
		goto U
	}
	co = base.B2i32(b == 2)
	if b == 2 {
		N = r
		aH = co
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = b
	aj = H + 32
	goto O
P:
	ba = 1
	m.StepsLeft = c - 1
	cq = Fn10834(m, d, 135, ba, aj)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == ba {
		v = r
		w = b
		x = aj
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 3
		goto b
	}
	R = cq
	goto Q
R:
	m.StepsLeft = c - 1
	cu = Fn4189(m, R, d, b)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		v = r
		w = b
		x = R
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 4
		goto b
	}
	ak = cu
	goto S
T:
	if ak != 0 {
		N = r
		aH = ak
		goto h
	}
	j = r
	k = b
	i = 6
	l = d
	n = h
	o = e
	goto a
V:
	cy = base.B2i32(g == 2)
	if g == 2 {
		an = cy
		ao = V
		J = d
		goto d
	}
	cz = base.B2i32(b != 2)
	if b != 2 {
		an = cz
		ao = V
		J = d
		goto d
	}
	bb = base.B2i32(f != 2)
	if bb != 0 {
		*(*int32)(unsafe.Add(a, uint32(H)+16)) = f
		al = H + 16
		goto W
	}
	j = bb
	k = b
	i = 6
	l = d
	n = h
	o = e
	goto a
X:
	bc = 1
	m.StepsLeft = c - 1
	cB = Fn10834(m, g, 135, bc, al)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == bc {
		v = al
		w = b
		x = V
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 5
		goto b
	}
	am = cB
	goto Y
Z:
	cE = base.B2i32(am == 2)
	if am == 2 {
		goto aD
	}
	bd = 6
aE:
	j = cE
	k = b
	i = bd
	l = d
	n = h
	o = e
	goto a
aD:
	bd = 0
	goto aE
aa:
	cG = base.B2i32(g == 2)
	if g == 2 {
		an = N
		ao = cG
		J = d
		goto d
	}
	W = 0
	goto ab
ac:
	m.StepsLeft = c - 1
	cI = Fn8590(m, d, g)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		v = N
		w = b
		x = W
		y = d
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 6
		goto b
	}
	S = cI
	goto ad
ae:
	if 0 < S {
		j = N
		k = b
		i = W
		l = S
		n = h
		o = e
		goto a
	}
	aI = base.B2i32(S == 0) & N
	if aI != 0 {
		j = aI
		k = b
		i = W
		l = S
		n = h
		o = e
		goto a
	}
	be = aI
	goto af
ag:
	aJ = 6
	cM = base.B2i32(b == 2)
	if b == 2 {
		j = cM
		k = b
		i = aJ
		l = J
		n = h
		o = e
		goto a
	}
	bf = base.B2i32(f == 2)
	if f == 2 {
		j = bf
		k = b
		i = aJ
		l = J
		n = h
		o = e
		goto a
	}
	aK = bf
	X = aJ
	goto ah
ai:
	m.StepsLeft = c - 1
	cO = Fn8590(m, b, f)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		v = aK
		w = b
		x = X
		y = J
		z = f
		A = g
		B = h
		C = q
		D = e
		E = 7
		goto b
	}
	K = cO
	goto aj
ak:
	cR = base.B2i32(0 < K)
	if 0 < K {
		aL = cR
		aM = K
		aN = X
		aO = J
		goto g
	}
	ap = 0
	bg = base.B2i32(q&base.B2i32(K == ap) == ap)
	if q&base.B2i32(K == ap) == ap {
		j = bg
		k = K
		i = X
		l = J
		n = h
		o = e
		goto a
	}
	bh = bg
	goto al
am:
	bi = aN
	goto an
ao:
	m.G0 = H + 48
	m.StepsLeft = c
	return i
aq:
	cV = *(*int32)(unsafe.Add(a, _consts[42]))
	if O == 0 {
		goto i
	}
	if O&3 != 0 {
		goto i
	}
	Y = O + 4
c:
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aq == 0 {
		goto aF
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if cW&8220 != 0 {
		goto aG
	}
	bm = aq
aH:
	bn = bm
aI:
	ar = cV
	as = bn
	goto ar
i:
	switch O {
	case 0:
		Y = 28506244
		goto c
	default:
	case 2:
		goto aJ
	case 6:
		goto aK
	}
	if O&1 != 0 {
		goto aL
	}
	bk = 28507740
aM:
	Y = bk
	goto c
aK:
	Y = 28506240
	goto c
aJ:
	Y = 28506236
	goto c
aL:
	bk = 28506172
	goto aM
aF:
	bn = 0
	goto aI
aG:
	bl = aq
aN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(bl+20)))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if cX&8220 != 0 {
		bl = aW
		goto aN
	}
	bm = aW
	goto aH
as:
	at = 0
	cZ = m.G1
	if cZ == 2 {
		goto aO
	}
	aX = as
	bo = at
	bp = at
	bq = at
aP:
	c8 = m.G1
	if c8 == 2 {
		goto aQ
	}
	aY = at
aR:
	df = m.G1
	if df == 0 {
		goto aS
	}
	av = aX
	aw = bo
	a0 = bp
	ax = bq
aT:
	di = m.G1
	br = 0
	if base.B2i32(di == br)|base.B2i32(aY == br) != 0 {
		goto aU
	}
	ay = av
aV:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto aW
	}
	bs = base.B2i32(ay == 2)
aX:
	if bs != 0 {
		goto aY
	}
	bt = 1
aZ:
	if bt != 0 {
		goto a0
	}
	bw = aw
a1:
	dq = m.G1
	if dq == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dA = m.G1
	if dA == 1 {
		v = ar
		w = as
		x = aP
		y = aQ
		z = aR
		A = aS
		B = aT
		C = aU
		D = aV
		E = 8
		goto b
	}
	a1 = bz
	goto at
aO:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 16
	c3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(au)))
	c5 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aX = c4
	bo = c6
	bp = c7
	bq = c5
	goto aP
k:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = by
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bx
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ax
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bz = 0
	goto j
aQ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aY = de
	goto aR
aS:
	dg = m.G0
	aZ = dg - 16
	m.G0 = aZ
	m.StepsLeft = c - 1
	dh = Fn7578(m, aX)
	a = m.M
	c = m.StepsLeft
	av = dh
	aw = 2
	a0 = aZ
	ax = aZ + 15
	goto aT
aU:
	m.StepsLeft = c - 1
	dj = Fn10559(m, av, ax, 4920)
	a = m.M
	c = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bx = av
		by = 0
		goto k
	}
	ay = dj
	goto aV
aW:
	bs = ax
	goto aX
aY:
	bt = dl
	goto aZ
a0:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(aY == 1) != 0 {
		goto a3
	}
	bv = aw
a4:
	bw = bv
	goto a1
a3:
	m.StepsLeft = c - 1
	do = Fn9513(m, ay)
	a = m.M
	c = m.StepsLeft
	bu = 1
	dp = m.G1
	if dp == bu {
		bx = ay
		by = bu
		goto k
	}
	bv = do
	goto a4
a2:
	m.G0 = a0 + 16
	bz = bw
	goto j
au:
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	goto av
aw:
	m.StepsLeft = c - 1
	Fn5036(m, ar, 25358198, H)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		v = ar
		w = a1
		x = aP
		y = aQ
		z = aR
		A = aS
		B = aT
		C = aU
		D = aV
		E = 9
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9262(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bt, bu, bv, bw, bx, x, by, bz, bA, bB, bC, bD, bE, bF, c int32
	var i, ab, aG, B, aH, C, y, bG, bH, bI, bJ, bK, bL, bM, g, bN int32
	var bO, aI, E, d, bP, ac, ad, I, bQ, aJ, bR, aK, bS, bT, bU, aL int32
	var ae, bV, aM, aN, aO, aj, aP, F, G, bW, J, bX, aQ, ak, al, am int32
	var bY, aR, bZ, b0, aS, aT, b1, aU, b2, an, aV, f, K, t, b3, aW int32
	var b4, af, b5, b6, b7, b8, b9, L, ca, cb, cc, cd, ce, ao, ap, ag int32
	var aX, aY, cf, cg, ch, ci, cj, ck, cl, aZ, cm, cn, aq, a0, co, cp int32
	var cq, ar, as, cr, a1, cs, ct, a2, cu, cv, cw, cx, cy, cz, cA, N int32
	var cB, cC, cD, a3, cE, e, cF, at, cG, cH, a4, D, u, cI, cJ, cK int32
	var O, cL, cM, a5, a6, au, v, w, cN, ah, av, aw, cO, cP, cQ, a7 int32
	var cR, cS, ax, ai, h, cT, cU, cV, a8, a9, P, cW, cX, cY, cZ, c0 int32
	var ay, ba, bb, bc, bd, c1, be, bf, bg, bh, bi, c2, Q, R, S, T int32
	var U, V, c3, c4, c5, az, aA, aB, aC, aD, aE, c6, c7, c8, W, X int32
	var Y, H, Z, aa, c9, da, db, bj, bk, bl, bm, bn, bo, bp, dc, dd int32
	var aF, de, df, dg, j, k, l, n, o, p, q, r, s, dh, di, dj int32
	var dk, dl, dm, z, dn, do, dp int32
	var bq, dq, br, dr, bs, ds int64
	A = 0
	bt = m.G1
	if bt == 2 {
		goto e
	}
	c = l0
	i = l1
	ab = A
	aG = A
	B = A
	aH = A
	C = A
	y = A
f:
	bG = m.G1
	if bG == 2 {
		goto g
	}
	g = A
h:
	bN = m.G1
	if bN == 0 {
		goto i
	}
	E = aG
	d = aH
j:
	bP = m.G1
	if bP == 0 {
		goto k
	}
	ad = ab
	I = E
l:
	bQ = m.G1
	if I != 0 {
		goto m
	}
	aJ = 1
n:
	if aJ != 0 {
		goto o
	}
	ae = ad
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	aj = ae
	aP = I
	F = B
	G = C
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	al = aj
	am = aP
t:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	aS = al
	aT = am
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	f = aS
	K = aT
	t = y
z:
	b3 = m.G1
	if K != 0 {
		goto A
	}
	aW = 1
B:
	if aW != 0 {
		goto C
	}
	ay = i
	ba = K
	bb = F
	bc = G
	bd = t
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
F:
	be = ay
	bf = ba
	bg = bb
	bh = bc
	bi = bd
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
	Q = be
	R = f
	S = bf
	T = bg
	U = bh
	V = bi
b:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 8) != 0 {
		goto I
	}
J:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	az = Q
	aA = R
	aB = S
	aC = T
	aD = U
	aE = V
L:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 9) != 0 {
		goto M
	}
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	W = az
	X = aA
	Y = aB
	H = aC
	Z = aD
	aa = aE
c:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 10) != 0 {
		goto P
	}
Q:
	db = m.G1
	if db == 0 {
		goto R
	}
	bj = W
	bk = X
	bl = Y
	bm = H
	bn = d
	bo = Z
	bp = aa
S:
	dc = m.G1
	if dc == 0 {
		goto T
	}
	aF = c
U:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 11) != 0 {
		goto V
	}
W:
	dg = m.G1
	if dg == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = by
	i = bF
	ab = bz
	aG = bA
	B = bB
	aH = bC
	C = bD
	y = bE
	goto f
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = s
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = r
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 32
	m.StepsLeft = b
	return 0
g:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	g = bM
	goto h
i:
	bO = m.G0
	aI = bO - 48
	m.G0 = aI
	E = base.B2i32(c == 0)
	d = aI
	goto j
k:
	if E != 0 {
		Q = i
		R = ab
		S = E
		T = B
		U = C
		V = y
		goto b
	}
	if c&3 != 0 {
		Q = i
		R = ab
		S = E
		T = B
		U = C
		V = y
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&2048 != 0 {
		Q = i
		R = ac
		S = E
		T = B
		U = C
		V = y
		goto b
	}
	ad = ac
	I = base.B2i32(ac&16415 != 16389)
	goto l
m:
	aJ = bQ
	goto n
o:
	bR = m.G1
	aK = 0
	if base.B2i32(bR == aK)|base.B2i32(g == aK) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT != 0 {
		goto aa
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = bU
ab:
	ae = aL
	goto p
Y:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		j = c
		k = i
		l = ad
		n = I
		o = B
		p = d
		q = C
		r = y
		s = 0
		goto a
	}
	goto Z
aa:
	aL = ad
	goto ab
q:
	if ae&31 != 12 {
		az = i
		aA = ae
		aB = I
		aC = B
		aD = C
		aE = y
		goto L
	}
	aM = c + 16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = aN & -2
	aj = aO
	aP = aM
	F = aO
	G = aN
	goto r
s:
	J = aj
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = base.B2i32(J == 27862220)
	if J == 27862220 {
		aS = J
		aT = bX
		goto x
	}
	aQ = J + 52
	ak = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ak != 0 {
		J = ak
		goto ac
	}
	al = ak
	am = aQ
	goto t
u:
	m.StepsLeft = b - 1
	Fn5076(m, F, 27862220)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bZ = m.G1
	if bZ == aR {
		j = c
		k = i
		l = al
		n = am
		o = F
		p = d
		q = G
		r = y
		s = aR
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aU = c + 20
	if G&1 == 0 {
		goto ad
	}
	an = aU
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(an+12)))
	f = an
	K = base.B2i32(aV == 0)
	t = aV
	goto z
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	an = b2
	goto ae
A:
	aW = b3
	goto B
C:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
	e = F
ag:
	cF = m.G1
	if cF == 0 {
		goto ah
	}
	D = K
	u = G
ai:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto aj
	}
	O = i
ak:
	cL = m.G1
	if cL == 0 {
		goto al
	}
	au = O
	v = D
	w = t
am:
	cN = m.G1
	if cN == 0 {
		goto an
	}
	aw = au
ao:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 4) != 0 {
		goto ap
	}
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	a7 = aw
as:
	cR = m.G1
	if cR == 0 {
		goto at
	}
	ai = a7
	h = u
au:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 5) != 0 {
		goto av
	}
aw:
	cV = m.G1
	if cV == 0 {
		goto ax
	}
	P = ai
ay:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 6) != 0 {
		goto az
	}
aA:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 7) != 0 {
		goto aB
	}
aC:
	c0 = m.G1
	if c0 == 0 {
		goto aD
	}
	ay = P
	ba = v
	bb = e
	bc = h
	bd = w
	goto D
af:
	af = 0
	b5 = m.G1
	if b5 == 2 {
		goto aE
	}
	ao = af
	ap = 24
	ag = 27862220
	aX = af
	aY = af
aF:
	cf = m.G1
	if cf == 2 {
		goto aG
	}
	aZ = af
aH:
	cm = m.G1
	if cm == 0 {
		goto aI
	}
	ar = aX
	as = aY
aJ:
	cr = m.G1
	a1 = 0
	if base.B2i32(cr == a1)|base.B2i32(aZ == a1) != 0 {
		goto aK
	}
	a2 = ag
aL:
	cu = m.G1
	if cu == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cE = m.G1
	if cE == 1 {
		j = c
		k = i
		l = f
		n = K
		o = F
		p = d
		q = G
		r = t
		s = 2
		goto a
	}
	e = a3
	goto ag
aE:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	cb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ao = ca
	ap = cb
	ag = cc
	aX = ce
	aY = cd
	goto aF
aN:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ar
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	a3 = 0
	goto d
aG:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aZ = cl
	goto aH
aI:
	cn = m.G0
	aq = cn - 16
	m.G0 = aq
	m.StepsLeft = b - 1
	a0 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a0
	co = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+328)))
	ar = cq
	as = aq
	goto aJ
aK:
	m.StepsLeft = b - 1
	cs = Fn5613(m, ar, ao, ap, ag)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto aN
	}
	a2 = cs
	goto aL
aM:
	m.G0 = as + 16
	a3 = a2
	goto d
ah:
	at = e + 20
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if cG&1 != 0 {
		goto aO
	}
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	a4 = cH
aP:
	D = a4
	u = at
	goto ai
aO:
	a4 = at
	goto aP
aj:
	m.StepsLeft = b - 1
	cJ = Fn9422(m, D, i, t)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		j = c
		k = i
		l = f
		n = D
		o = e
		p = d
		q = u
		r = t
		s = 3
		goto a
	}
	O = cJ
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	if e == 0 {
		W = O
		X = f
		Y = D
		H = e
		Z = u
		aa = t
		goto c
	}
	if e&3 != 0 {
		W = O
		X = f
		Y = D
		H = e
		Z = u
		aa = t
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if cM&31 != 12 {
		W = O
		X = f
		Y = D
		H = e
		Z = u
		aa = t
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a6 = a5 & -2
	au = a6
	v = a6
	w = a5
	goto am
an:
	ah = au
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 27862220 {
		a7 = ah
		goto as
	}
	av = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if av != 0 {
		ah = av
		goto aQ
	}
	aw = av
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5076(m, v, 27862220)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = c
		k = aw
		l = f
		n = v
		o = e
		p = d
		q = u
		r = w
		s = 4
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if w&1 == 0 {
		goto aR
	}
	ax = u
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	ai = d + 36
	h = ax
	goto au
aR:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = cS
	goto aS
av:
	m.StepsLeft = b - 1
	Fn9189(m, c, 4398, ai)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		j = c
		k = ai
		l = f
		n = v
		o = e
		p = d
		q = h
		r = w
		s = 5
		goto a
	}
	goto aw
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = base.B2i32(33554432 <= uint32(a8))
	if 33554432 <= uint32(a8) {
		bj = a9
		bk = f
		bl = v
		bm = e
		bn = d
		bo = h
		bp = w
		goto S
	}
	bq = *(*int64)(unsafe.Add(a, uint32(f)+16))
	dq = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dq
	br = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dr
	bs = *(*int64)(unsafe.Add(a, uint32(f)))
	ds = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ds
	*(*int64)(unsafe.Add(a, uint32(h))) = bs
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	P = a9
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5708(m, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = c
		k = P
		l = f
		n = v
		o = e
		p = d
		q = h
		r = w
		s = 6
		goto a
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5708(m, e)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		j = c
		k = P
		l = f
		n = v
		o = e
		p = d
		q = h
		r = w
		s = 7
		goto a
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 44
	be = P
	bf = v
	bg = e
	bh = h
	bi = w
	goto G
E:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = ay
	goto F
H:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
I:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		j = c
		k = Q
		l = R
		n = S
		o = T
		p = d
		q = U
		r = V
		s = 8
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25185210)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		j = c
		k = az
		l = aA
		n = aB
		o = aC
		p = d
		q = aD
		r = aE
		s = 9
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn5077(m, H, 25185210)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = c
		k = W
		l = X
		n = Y
		o = H
		p = d
		q = Z
		r = aa
		s = 10
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dd = *(*int32)(unsafe.Add(a, _consts[43]))
	aF = dd
	goto U
V:
	m.StepsLeft = b - 1
	Fn5036(m, aF, 25231165, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		j = aF
		k = bj
		l = bk
		n = bl
		o = bm
		p = bn
		q = bo
		r = bp
		s = 11
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9567(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bx, by, bz, bA, bB, e, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, c, j, ay, Q, az, ak, F, R, S, I, J, bN, bO, bP int32
	var bQ, bR, bS, bT, o, bU, bV, T, U, k, bW, aA, aB, aC, al, am int32
	var bX, aD, bY, bZ, an, b0, r, ao, b1, K, b2, b3, aE, b4, d, b5 int32
	var b6, b7, aF, aG, aH, b8, b9, aI, aJ, V, i, l, L, s, ca, cb int32
	var cc, W, n, p, cd, ce, cf, f, cg, aK, ch, ci, X, cj, aL, ap int32
	var aq, ck, cl, aM, cm, Y, ar, Z, G, cn, co, aN, aO, aa, ab, cp int32
	var aP, cq, cr, cs, aQ, ac, ct, aR, aS, aT, cu, cv, ad, aU, aV, aW int32
	var aX, aY, cw, aZ, a0, a1, a2, a3, H, cx, a4, cy, ae, t, cz, cA int32
	var a5, a6, af, ag, cB, a7, cC, cD, cE, a8, N, cF, a9, ba, bb, cG int32
	var cH, as, bc, bd, be, cI, cJ, bf, at, O, cK, bg, au, ah, cL, bh int32
	var cM, cN, cO, cP, cQ, bi, cR, cS, q, ai, cT, cU, cV, cW, cX, cY int32
	var cZ, P, c0, av, c1, c2, bj, bk, bl, aw, c3, bm, c4, c5, c6, bn int32
	var c7, c8, c9, da, db, dc, dd, aj, de, df, dg, dh, di, dj, bo, dk int32
	var dl, dm, dn, do, dp, bp, bq, br, bs, bt, bu, bv, bw, dq, dr, ax int32
	var ds, dt, du, u, v, w, x, y, z, A, B, C, D, E, dv, dw int32
	var dx, dy, dz, dA, g, dB, dC, dD int32
	_ = c6
	h = 0
	bx = m.G1
	if bx == 2 {
		goto l
	}
	c = l0
	j = l1
	ay = h
	Q = h
	az = h
	ak = h
	F = h
	R = h
	S = h
	I = h
	J = h
m:
	bN = m.G1
	if bN == 2 {
		goto n
	}
	o = h
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	U = ay
	k = az
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	am = U
s:
	bX = m.G1
	aD = 0
	if base.B2i32(bX == aD)|base.B2i32(o == aD) != 0 {
		goto t
	}
	an = j
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
w:
	r = an
	ao = am
x:
	b1 = m.G1
	if b1 != 0 {
		goto y
	}
	K = c + 16
z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(o == 1) != 0 {
		goto A
	}
	d = R
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	V = r
	i = ao
	l = Q
	L = K
	s = S
D:
	ca = m.G1
	if ca == 0 {
		goto E
	}
	W = V
	n = I
	p = J
F:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
	f = W
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	Y = i
	ar = l
	Z = L
	G = F
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	aa = Y
	ab = ar
L:
	cp = m.G1
	if ab != 0 {
		goto M
	}
	aP = 1
N:
	if aP != 0 {
		goto O
	}
	ac = aa
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	aV = ac
	aW = ab
R:
	aX = aV
	aY = aW
S:
	cw = m.G1
	if cw != 0 {
		goto T
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = aZ
	a1 = aZ & 3145728
U:
	a2 = a0
	a3 = aX
	H = a1
V:
	cx = m.G1
	if cx == 0 {
		goto W
	}
	ae = a2
	t = a3
X:
	cz = m.G1
	if cz == 0 {
		goto Y
	}
	af = ae
	ag = Z
Z:
	cB = m.G1
	if af != 0 {
		goto aa
	}
	a7 = 1
ab:
	if a7 != 0 {
		goto ac
	}
	N = ag
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	bc = af
af:
	bd = bc
	be = N
ag:
	cI = m.G1
	if cI != 0 {
		goto ah
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = cJ & 3145728
ai:
	at = be
	O = bf
aj:
	cK = m.G1
	if cK == 0 {
		goto ak
	}
	ah = O
al:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 5) != 0 {
		goto am
	}
an:
	do = m.G1
	if do == 0 {
		goto ao
	}
	bp = ah
	bq = f
	br = t
	bs = H
	bt = at
	bu = G
	bv = n
	bw = p
ap:
	dq = m.G1
	if dq == 0 {
		goto aq
	}
	ax = bp
ar:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(o == 6) != 0 {
		goto as
	}
at:
	du = m.G1
	if du == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 44
	bB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bC
	j = bM
	ay = bD
	Q = bE
	az = bF
	ak = bG
	F = bH
	R = bI
	S = bJ
	I = bK
	J = bL
	goto m
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = E
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = D
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 44
	m.StepsLeft = b
	return 0
n:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	o = bT
	goto o
p:
	bV = m.G0
	T = bV - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = c
	U = base.B2i32(j == 0)
	k = T
	goto q
r:
	if U != 0 {
		al = U
		goto d
	}
	aA = j & 3
	if aA != 0 {
		al = aA
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = base.B2i32(aB&31 == 5)
	if aB&31 == 5 {
		r = j
		ao = aC
		goto x
	}
	al = aC
d:
	am = al
	goto s
t:
	m.StepsLeft = b - 1
	bY = Fn7622(m, j, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		u = c
		v = j
		w = am
		x = Q
		y = ak
		z = F
		A = R
		B = S
		C = I
		D = J
		E = 0
		goto a
	}
	an = bY
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
	goto w
y:
	K = ak
	goto z
A:
	m.StepsLeft = b - 1
	b3 = Fn4596(m, c, r)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b4 = m.G1
	if b4 == aE {
		u = c
		v = r
		w = ao
		x = Q
		y = K
		z = F
		A = R
		B = S
		C = I
		D = J
		E = aE
		goto a
	}
	d = b3
	goto B
C:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b6&32 != 0 {
		goto av
	}
	aF = K
aw:
	aG = r + 16
	aH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if b8&32 != 0 {
		goto ax
	}
	aI = aG
ay:
	aJ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	V = base.B2i32(aJ^2147483647 < aH)
	i = aJ
	l = aH
	L = aF
	s = aI
	goto D
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	aF = b7
	goto aw
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = b9
	goto ay
E:
	if V != 0 {
		bp = c
		bq = V
		br = i
		bs = l
		bt = L
		bu = F
		bv = I
		bw = J
		goto ap
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cc = *(*int32)(unsafe.Add(a, _consts[20]))
	W = cc
	n = cb
	p = i + l
	goto F
G:
	m.StepsLeft = b - 1
	ce = Fn9473(m, W, 0, p, d)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		u = c
		v = W
		w = i
		x = l
		y = L
		z = F
		A = d
		B = s
		C = n
		D = p
		E = 2
		goto a
	}
	f = ce
	goto H
I:
	aK = f + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ch&32 != 0 {
		goto az
	}
	X = aK
aA:
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, X, L, l)
e:
	cj = base.B2i32(i == 0)
	if i == 0 {
		ap = cj
		goto f
	}
	aL = base.B2i32(i == 0)
	if i == 0 {
		ap = aL
		goto f
	}
	base.MemoryCopy(m, l+X, s, i)
	ap = aL
f:
	aq = X + p
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ck)
	if n < 2 {
		goto g
	}
	if n == 0 {
		goto g
	}
	base.MemoryFill(m, aq, int32(0), n)
g:
	if d == 0 {
		goto aB
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+68)))
	aM = cl & 16777215
aC:
	cm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Y = cm
	ar = aq
	Z = ap
	G = aM
	goto J
az:
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	X = ci
	goto aA
aB:
	aM = 0
	goto aC
K:
	if Y != 0 {
		aX = Y
		aY = ar
		goto S
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = 127
	aO = int32(uint32(co)>>22) & aN
	aa = aO
	ab = base.B2i32(aO != aN)
	goto L
M:
	aP = cp
	goto N
O:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(o == 3) != 0 {
		goto aD
	}
	aQ = aa
aE:
	ac = aQ
	goto P
aD:
	m.StepsLeft = b - 1
	cr = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		u = c
		v = f
		w = aa
		x = ab
		y = Z
		z = G
		A = d
		B = s
		C = n
		D = p
		E = 3
		goto a
	}
	aQ = cr
	goto aE
Q:
	aR = 1048576
	aS = 0
	if ac < aS {
		ad = aS
		goto h
	}
	aT = ac & 16777215
	cu = *(*int32)(unsafe.Add(a, _consts[25]))
	if cu <= aT {
		ad = 0
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aT<<4)+uint32(_consts[26])))
	ad = cv
h:
	aU = base.B2i32(ad != d)
	if ad != d {
		a2 = c
		a3 = aU
		H = aR
		goto V
	}
	aV = aU
	aW = aR
	goto R
T:
	a0 = c
	a1 = aY
	goto U
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	ae = cy
	t = a4
	goto X
Y:
	if ae != 0 {
		bd = ae
		be = Z
		goto ag
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = 127
	a6 = int32(uint32(cA)>>22) & a5
	af = base.B2i32(a6 != a5)
	ag = a6
	goto Z
aa:
	a7 = cB
	goto ab
ac:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 4) != 0 {
		goto aF
	}
	a8 = ag
aG:
	N = a8
	goto ad
aF:
	m.StepsLeft = b - 1
	cD = Fn4561(m, t)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		u = af
		v = f
		w = t
		x = H
		y = ag
		z = G
		A = d
		B = s
		C = n
		D = p
		E = 4
		goto a
	}
	a8 = cD
	goto aG
ae:
	a9 = 1048576
	ba = 0
	if N < ba {
		as = ba
		goto i
	}
	bb = N & 16777215
	cG = *(*int32)(unsafe.Add(a, _consts[25]))
	if cG <= bb {
		as = 0
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[26])))
	as = cH
i:
	if as != d {
		at = N
		O = a9
		goto aj
	}
	bc = a9
	goto af
ah:
	bf = bd
	goto ai
ak:
	if H == 1048576 {
		au = O
		goto j
	}
	if H != 2097152 {
		goto aH
	}
	if O == 1048576 {
		goto aI
	}
	bg = O
aJ:
	au = bg
j:
	ah = au
	goto al
aH:
	au = 0
	goto j
aI:
	bg = 2097152
	goto aJ
am:
	bh = 0
	cM = m.G1
	if cM == 2 {
		goto aK
	}
	q = f
	ai = G
aL:
	cT = m.G1
	if cT == 2 {
		goto aM
	}
	P = bh
aN:
	c0 = m.G1
	if c0 != 0 {
		goto aO
	}
	av = base.B2i32(q == 0)
aP:
	c1 = m.G1
	c2 = m.G1
	if c2 != 0 {
		goto aQ
	}
	if av != 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if bj&2048 != 0 {
		goto c
	}
	bk = base.B2i32(bj&16415 != 16389)
aR:
	if bk != 0 {
		goto aS
	}
	bl = 1
aT:
	aw = 0
	c3 = m.G1
	if base.B2i32(c3 == aw)|base.B2i32(P == aw) != 0 {
		goto aU
	}
	bm = aw
aV:
	if bm != 0 {
		goto aW
	}
aX:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(P == 1) != 0 {
		goto aY
	}
aZ:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(P == 2) != 0 {
		goto a0
	}
a1:
	da = m.G1
	if da == 0 {
		goto k
	}
c:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(P == 3) != 0 {
		goto a2
	}
a3:
	dd = m.G1
	if dd == 0 {
		goto a4
	}
k:
	dn = m.G1
	if dn == 1 {
		u = ah
		v = f
		w = t
		x = H
		y = at
		z = G
		A = d
		B = s
		C = n
		D = p
		E = 5
		goto a
	}
	goto an
aK:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bi)))
	cS = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	q = cR
	ai = cS
	goto aL
b:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aj
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = q
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = ai
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	goto k
aM:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	P = cZ
	goto aN
aO:
	av = bh
	goto aP
aQ:
	bk = av
	goto aR
aS:
	bl = c1
	goto aT
aU:
	bm = bl
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn9517(m, q)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aj = 0
		goto b
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	c6 = Fn4585(m, ai)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c7 = m.G1
	if c7 == bn {
		aj = bn
		goto b
	}
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4592(m, q, ai)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aj = 2
		goto b
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5180(m, q)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aj = 3
		goto b
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dp&-3145729 | ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 8
	m.G0 = k + 16
	m.StepsLeft = b
	return f
aq:
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = dr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5036(m, ax, 25252416, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		u = ax
		v = bq
		w = br
		x = bs
		y = bt
		z = bu
		A = d
		B = s
		C = bv
		D = bw
		E = 6
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, d, c, h, H, aK, am, I, an, J, K, L, aL int32
	var D, bN, bO, bP, bQ, bR, bS, bT, n, bU, aM, aN, ao, N, bV, aO int32
	var bW, bX, e, bY, aP, V, W, bZ, aQ, aR, X, Y, b0, aS, b1, b2 int32
	var aT, b3, aU, Z, b4, aV, aW, aX, b5, b6, ap, b7, b8, b9, aY, aa int32
	var ab, ac, ca, cb, cc, aq, cd, ce, aZ, a0, ar, as, a1, cf, at, cg int32
	var a2, ch, ci, au, a3, av, cj, a4, a5, a6, i, F, o, j, q, k int32
	var ck, cl, cm, cn, E, co, cp, cq, cr, aw, cs, ax, ct, a7, a8, ay int32
	var az, cu, cv, cw, a9, O, P, cx, aA, ba, ad, cy, aB, ae, G, cz int32
	var af, cA, ag, cB, cC, cD, bb, bc, Q, cE, bd, ah, aC, be, bf, bg int32
	var bh, bi, aD, cF, bj, bk, bl, ai, aE, bm, bn, cG, bo, aj, cH, bp int32
	var bq, br, aF, R, ak, S, aG, bs, cI, T, cJ, cK, cL, U, cM, aH int32
	var aI, al, cN, bt, cO, aJ, cP, bu, p, cQ, r, s, t, u, v, w int32
	var x, y, z, A, B, C, cR, cS, cT, cU, cV, cW, g, cX, cY, cZ int32
	l = 0
	bv = m.G1
	if bv == 2 {
		goto e
	}
	d = l0
	c = l1
	h = l2
	H = l3
	aK = l
	am = l
	I = l
	an = l
	J = l
	K = l
	L = l
	aL = l
	D = l
f:
	bN = m.G1
	if bN == 2 {
		goto g
	}
	n = l
h:
	bU = m.G1
	if bU == 0 {
		goto i
	}
	ao = aK
	N = aL
j:
	bV = m.G1
	aO = 0
	if base.B2i32(bV == aO)|base.B2i32(n == aO) != 0 {
		goto k
	}
	e = an
l:
	bY = m.G1
	if bY == 0 {
		goto m
	}
	V = ao
	W = am
n:
	bZ = m.G1
	if bZ == 0 {
		goto o
	}
	X = V
	Y = W
p:
	b0 = m.G1
	if X != 0 {
		goto q
	}
	aS = 1
r:
	if aS != 0 {
		goto s
	}
	Z = Y
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	aa = X
	ab = Z
	ac = I
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	aq = aa
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	a0 = ab
z:
	ar = aq
	as = a0
	a1 = ac
A:
	cf = m.G1
	if cf != 0 {
		goto B
	}
	at = base.B2i32(ar != 3145728)
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	i = at
	F = as
	o = a1
	j = J
	q = K
	k = L
E:
	ck = m.G1
	if ck|h == 0 {
		goto F
	}
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 3) != 0 {
		goto G
	}
	E = D
H:
	co = m.G1
	if co == 0 {
		goto I
	}
J:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 4) != 0 {
		goto K
	}
	aw = d
L:
	cs = m.G1
	if cs == 0 {
		ay = aw
		az = F
		goto M
	}
	ax = aw
c:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	a7 = ax
	a8 = F
O:
	ay = a7
	az = a8
M:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 5) != 0 {
		goto P
	}
	a9 = az
Q:
	O = ay
	P = a9
R:
	cx = m.G1
	if cx == 0 {
		goto S
	}
	aB = O
	ae = c
	G = h
T:
	cz = m.G1
	if cz == 0 {
		goto U
	}
	af = aB
V:
	cA = m.G1
	if cA == 0 {
		goto W
	}
	ag = af
X:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(n == 6) != 0 {
		goto Y
	}
	bb = ae
Z:
	bc = ag
	Q = bb
aa:
	cE = m.G1
	if cE == 0 {
		goto ab
	}
	be = bc
	bf = Q
	bg = G
ac:
	bh = be
	bi = bf
	aD = bg
ad:
	cF = m.G1
	if cF != 0 {
		goto ae
	}
	bj = aD + i
af:
	bk = bh
	bl = bi
	ai = aD
	aE = bj
	bm = P
	bn = E
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	bp = bk
	bq = bl
	br = bm
ai:
	aF = bp
	R = bq
	ak = ai
	S = aE
	aG = br
	bs = o
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = m.G1
	if cI != 0 {
		goto ak
	}
	T = R + S
al:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 7) != 0 {
		goto am
	}
	U = aF
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	bt = R
ap:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
	aJ = bt
ar:
	cP = m.G1
	if cP != 0 {
		goto as
	}
	bu = aJ + ak
at:
	p = bu
a:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 52
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bA
	c = bM
	h = bB
	H = bC
	aK = bD
	am = bE
	I = bF
	an = bG
	J = bH
	K = bI
	L = bJ
	aL = bK
	D = bL
	goto f
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = C
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = B
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 52
	m.StepsLeft = b
	return 0
g:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	n = bT
	goto h
i:
	aM = m.G0
	aN = aM - 16
	m.G0 = aN
	ao = aM
	N = aN
	goto j
k:
	m.StepsLeft = b - 1
	bW = Fn4598(m, d, c)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		r = d
		s = c
		t = h
		u = ao
		v = am
		w = I
		x = an
		y = J
		z = K
		A = L
		B = D
		C = 0
		goto b
	}
	e = bW
	goto l
m:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aP & 3145728
	W = aP
	goto n
o:
	if V != 0 {
		ar = V
		as = W
		a1 = I
		goto A
	}
	aQ = 127
	aR = int32(uint32(W)>>22) & aQ
	X = base.B2i32(aR != aQ)
	Y = aR
	goto p
q:
	aS = b0
	goto r
s:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 1) != 0 {
		goto av
	}
	aU = Y
aw:
	Z = aU
	goto t
av:
	m.StepsLeft = b - 1
	b2 = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	aT = 1
	b3 = m.G1
	if b3 == aT {
		r = d
		s = c
		t = h
		u = X
		v = Y
		w = I
		x = e
		y = J
		z = K
		A = L
		B = D
		C = aT
		goto b
	}
	aU = b2
	goto aw
u:
	aV = c + 16
	aW = 0
	if Z < aW {
		ap = aW
		goto d
	}
	aX = Z & 16777215
	b5 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b5 <= aX {
		ap = 0
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aX<<4)+uint32(_consts[26])))
	ap = b6
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b8&32 != 0 {
		goto ax
	}
	aY = aV
ay:
	aa = aY
	ab = ap
	ac = b7
	goto v
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aY = b9
	goto ay
w:
	m.StepsLeft = b - 1
	cb = Fn9492(m, aa, ac, ab)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = d
		s = c
		t = h
		u = aa
		v = ab
		w = ac
		x = e
		y = J
		z = K
		A = L
		B = D
		C = 2
		goto b
	}
	aq = cb
	goto x
y:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = aq | ce&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	a0 = aZ
	goto z
B:
	at = ar
	goto C
D:
	if at == 0 {
		goto az
	}
	a2 = d + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ch&32 != 0 {
		goto aA
	}
	au = a2
aB:
	a3 = c + 16
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if as&8192 != 0 {
		goto aC
	}
	a4 = a3
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a6 = base.B2i32(a5 <= av)
	if a6 == 0 {
		goto aE
	}
	i = au
	F = a6
	o = av
	j = au + av
	q = a4
	k = a5
	goto E
az:
	p = -1
	goto a
aA:
	ci = *(*int32)(unsafe.Add(a, uint32(a2)))
	au = ci
	goto aB
aC:
	cj = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cj
	goto aD
aE:
	p = -1
	goto a
F:
	bk = d
	bl = c
	ai = 0
	aE = i
	bm = F
	bn = D
	goto ag
G:
	m.StepsLeft = b - 1
	cm = Fn9564(m, d)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		r = d
		s = c
		t = h
		u = i
		v = F
		w = o
		x = e
		y = j
		z = q
		A = k
		B = D
		C = 3
		goto b
	}
	E = cm
	goto H
I:
	if H != 0 {
		ax = d
		goto c
	}
	if E != 0 {
		ax = d
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	cq = Fn9563(m, d, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		r = d
		s = c
		t = h
		u = i
		v = F
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 4
		goto b
	}
	aw = cq
	goto L
N:
	if H != 0 {
		O = o
		P = k
		goto R
	}
	a7 = o
	a8 = k
	goto O
P:
	m.StepsLeft = b - 1
	cv = Fn9563(m, c, e)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		r = ay
		s = c
		t = h
		u = i
		v = az
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 5
		goto b
	}
	a9 = cv
	goto Q
S:
	aA = -1
	if h < 0 {
		goto aF
	}
	ad = h
aG:
	cy = base.B2i32(O-ad < P)
	if O-ad < P {
		p = aA
		goto a
	}
	aB = cy
	ae = aA
	G = ad
	goto T
aF:
	ba = O + h
	if ba < 0 {
		p = aA
		goto a
	}
	ad = ba
	goto aG
U:
	if H != 0 {
		bh = aB
		bi = ae
		aD = G
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = G
	af = base.B2i32(E == 0)
	goto V
W:
	if af == 0 {
		bc = af
		Q = G + i
		goto aa
	}
	ag = N + 12
	goto X
Y:
	m.StepsLeft = b - 1
	cC = Fn9587(m, i, j, ag, e)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		r = ag
		s = ae
		t = G
		u = i
		v = P
		w = o
		x = e
		y = j
		z = q
		A = k
		B = E
		C = 6
		goto b
	}
	bb = cC
	goto Z
ab:
	if uint32(j) < uint32(Q) {
		goto aH
	}
	bd = Q
aI:
	if Q != 0 {
		goto aJ
	}
	ah = 0
aK:
	if ah != 0 {
		goto aL
	}
	aC = j
aM:
	be = aC
	bf = ah
	bg = aC - i
	goto ac
aH:
	bd = j
	goto aI
aJ:
	ah = bd
	goto aK
aL:
	aC = ah
	goto aM
ae:
	bj = i
	goto af
ah:
	if k == 0 {
		goto aN
	}
	bo = o - ai
	m.StepsLeft = b - 1
	aj = Fn8706(m, q, k, aE, bo, e)
	a = m.M
	b = m.StepsLeft
	cH = base.B2i32(aj < 0)
	if aj < 0 {
		p = aj
		goto a
	}
	bp = cH
	bq = aj
	br = bo
	goto ai
aN:
	p = ai
	goto a
ak:
	T = bs
	goto al
am:
	m.StepsLeft = b - 1
	cK = Fn8909(m, e, S, T, j)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		r = aF
		s = R
		t = ak
		u = S
		v = aG
		w = T
		x = e
		y = j
		z = q
		A = k
		B = bn
		C = 7
		goto b
	}
	U = cK
	goto an
ao:
	if U == T {
		aJ = R
		goto ar
	}
	aH = U - S
	aI = aG - aH
	if !(0 < aI) {
		bt = aH
		goto ap
	}
	m.StepsLeft = b - 1
	al = Fn8706(m, q, k, U, aI, e)
	a = m.M
	b = m.StepsLeft
	cN = base.B2i32(al < 0)
	if al < 0 {
		p = al
		goto a
	}
	aF = cN
	R = al
	ak = aH + ak
	S = U
	aG = aI
	bs = T
	goto aj
aq:
	p = -1
	goto a
as:
	bu = aJ
	goto at
au:
	m.G0 = N + 16
	m.StepsLeft = b
	return p
}
func Fn9686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c7, c8, c9, da, db, E, dc, dd, de, df, dg, dh, di, s, B int32
	var z, bB, aQ, bC, aR, dj, dk, dl, dm, dn, do, dp, f, dq, dr, bD int32
	var ag, A, ds, ah, aS, dt, bE, ai, e, X, t, du, dv, bF, dw, dx int32
	var bG, C, dy, aT, bH, F, aj, dz, dA, Y, ak, dB, bI, bJ, bK, al int32
	var am, an, ao, dC, bL, ap, dD, dE, dF, dG, dH, aq, dI, dJ, dK, dL int32
	var aU, bM, bN, bO, dM, dN, dO, dP, dQ, dR, dS, bP, dT, dU, aV, Z int32
	var dV, G, dW, dX, dY, dZ, d0, d1, bQ, d2, d3, aW, d4, bR, d5, aX int32
	var d6, ar, aY, aZ, a0, d7, bS, bT, d8, d9, ea, eb, ec, ed, ee, ef int32
	var as, eg, eh, ei, bU, ej, ek, aa, at, au, av, aw, ax, el, bV, em int32
	var en, eo, ep, eq, a1, er, es, et, ay, a2, a3, eu, ev, ew, ex, ey int32
	var ez, eA, a4, eB, bW, eC, eD, a5, eE, bX, eF, eG, bY, bZ, eH, eI int32
	var eJ, eK, eL, eM, a6, eN, eO, eP, eQ, eR, ab, H, d, T, c, I int32
	var eS, eT, eU, az, eV, b0, eW, eX, b1, eY, aA, D, eZ, b2, e0, e1 int32
	var e2, e3, e4, b3, e5, e6, aB, b4, e7, a7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, b5, fg, fh, a8, fi, b6, fj, fk, a9, fl, fm, fn, fo, fp int32
	var fq, b7, fr, fs, ft, b8, fu, ac, fv, aC, J, fw, fx, fy, aD, fz int32
	var b9, fA, ca, cb, cc, g, q, h, fB, aE, fC, cd, ce, cf, ba, fD int32
	var cg, fE, fF, fG, fH, fI, aF, fJ, fK, fL, fM, aG, bb, bc, bd, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, ch, ci, cj, fV, fW, ck, fX, fY, fZ int32
	var f0, f1, f2, f3, aH, f4, f5, f6, cl, f7, be, f8, cm, cn, f9, U int32
	var ga, K, gb, gc, gd, ge, co, gf, gg, bf, gh, cp, gi, bg, gj, gk int32
	var cq, V, gl, gm, cr, gn, gp, cs, ct, bh, gq, gr, ad, gs, gt, cu int32
	var bi, cv, cw, cx, cy, aI, aJ, gu, bj, gv, gw, gx, gy, gz, bk, gA int32
	var gB, gC, ae, cz, cA, gD, gE, gF, gG, gH, gI, gJ, cB, gK, cC, gL int32
	var aK, aL, gM, cD, bl, gN, gO, L, gP, bm, cE, gQ, cF, cG, gR, gS int32
	var gT, gU, gV, gW, bn, gX, gY, gZ, cH, g0, bo, g1, aM, N, g2, cI int32
	var aN, O, g3, cJ, cK, cL, bp, bq, g4, g5, g6, br, g7, bs, P, g8 int32
	var cM, g9, ha, Q, hb, cN, cO, cP, cQ, cR, bt, hc, bu, hd, he, hf int32
	var hg, hh, bv, hi, hj, hk, af, cS, cT, hl, hm, hn, ho, hp, hq, hr int32
	var cU, hs, cV, ht, aO, aP, hu, cW, bw, hv, hw, R, hx, bx, cX, hy int32
	var cY, cZ, hz, hA, hB, hC, hD, hE, by, hF, hG, hH, c0, hI, c1, u int32
	var v, r, w, x, y, hJ, c2, c3, c4, c5, bz, c6, hK, hL, bA, hM int32
	var hN, hO, i, j, k, l, n, o, p, hP, hQ, hR, hS, hT, hU, S int32
	var hV, hW, hX int32
	W = 0
	c7 = m.G1
	if c7 == 2 {
		goto s
	}
	s = l0
	B = l1
	z = l2
	bB = W
	aQ = W
	bC = W
	aR = W
t:
	dj = m.G1
	if dj == 2 {
		goto u
	}
	f = W
v:
	dq = m.G1
	if dq == 0 {
		goto w
	}
	ag = bB
	A = bC
x:
	ds = m.G1
	if ds == 0 {
		goto y
	}
	ai = s
	e = ag
	X = aQ
	t = aR
z:
	du = m.G1
	if du|ai == 0 {
		C = X >> 1
		goto A
	}
	dv = m.G1
	bF = 0
	if base.B2i32(dv == bF)|base.B2i32(f == bF) != 0 {
		goto B
	}
	bG = X
C:
	C = bG
A:
	dy = m.G1
	if dy == 0 {
		goto D
	}
	al = ai
	am = B
	an = z
	ao = C
E:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
G:
	ek = m.G1
	if ek == 0 {
		u = al
		v = am
		r = an
		w = e
		x = ao
		y = t
		goto b
	}
	aa = al
	at = am
	au = an
	av = e
	aw = ao
	ax = t
h:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	eR = m.G1
	if eR == 0 {
		goto J
	}
	ab = aa
	H = at
	d = au
	T = av
	c = aw
	I = ax
c:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	az = ab
L:
	eV = m.G1
	if eV == 0 {
		goto M
	}
	aA = az
	D = T
N:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	ac = I
P:
	fv = m.G1
	if fv == 0 {
		goto Q
	}
	aC = aA
	J = H
R:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	aD = aC
T:
	fz = m.G1
	if fz == 0 {
		goto U
	}
	ca = aD
	cb = D
V:
	cc = ca
	g = J
	q = cb
	h = ac
W:
	fB = m.G1
	if fB != 0 {
		goto X
	}
	aE = base.B2i32(q == 0)
Y:
	fC = m.G1
	if fC == 0 {
		goto Z
	}
	ba = aE
aa:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	be = ba
ac:
	f8 = m.G1
	if f8 == 0 {
		goto ad
	}
	aI = be
	aJ = d
ae:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	bo = aJ
ag:
	g1 = m.G1
	if g1 == 0 {
		u = aI
		v = g
		r = bo
		w = q
		x = c
		y = h
		goto b
	}
	aM = aI
	N = bo
d:
	g2 = m.G1
	if g2 == 0 {
		goto ah
	}
	aN = aM
	O = q
ai:
	g3 = m.G1
	if g3 == 0 {
		goto aj
	}
	bq = aN
ak:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	br = O
am:
	g7 = m.G1
	if g7 == 0 {
		goto an
	}
ao:
	bs = bq
	P = br
ap:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
	Q = N
ar:
	hb = m.G1
	if hb == 0 {
		goto as
	}
	bt = bs
at:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 10) != 0 {
		goto au
	}
	c1 = Q
av:
	u = bt
	v = g
	r = c1
	w = P
	x = c
	y = h
b:
	hJ = m.G1
	if hJ == 0 {
		goto aw
	}
	c2 = u
	c3 = v
	c4 = r
	c5 = w
	bz = x
	c6 = y
ax:
	hK = m.G1
	if hK == 0 {
		goto ay
	}
	bA = c2
az:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(f == 11) != 0 {
		goto aA
	}
aB:
	hO = m.G1
	if hO == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 28
	db = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	de = *(*int32)(unsafe.Add(a, uint32(E)+12))
	df = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+24))
	di = *(*int32)(unsafe.Add(a, uint32(E)+4))
	s = dc
	B = di
	z = dd
	bB = de
	aQ = df
	bC = dg
	aR = dh
	goto t
a:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = p
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = o
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 28
	m.StepsLeft = b
	return 0
u:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	f = dp
	goto v
w:
	dr = m.G0
	bD = dr - 16
	m.G0 = bD
	ag = base.B2i32(s <= 0)
	A = bD
	goto x
y:
	if ag != 0 {
		aa = s
		at = B
		au = z
		av = ag
		aw = aQ
		ax = aR
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ah
	aS = base.B2i32(s == 1)
	if s == 1 {
		ab = s
		H = B
		d = z
		T = ah
		c = 0
		I = aS
		goto c
	}
	dt = base.B2i32(s != 2)
	if s != 2 {
		aa = s
		at = B
		au = z
		av = ah
		aw = dt
		ax = aS
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ai = base.B2i32(bE&1 == 0)
	e = ah
	X = bE
	t = aS
	goto z
B:
	m.StepsLeft = b - 1
	dw = Fn7407(m, X)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		i = ai
		j = B
		k = z
		l = e
		n = X
		o = t
		p = 0
		goto a
	}
	bG = dw
	goto C
D:
	aT = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bH = 0
	F = base.B2i32(bH <= C)
	if F == bH {
		goto aD
	}
	dA = base.B2i32(C <= aT)
	if C <= aT {
		ab = dA
		H = F
		d = z
		T = e
		c = C
		I = t
		goto c
	}
	Y = C
aE:
	ak = 2
	dB = base.B2i32(e == 0)
	if e == 0 {
		u = dB
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	bI = e & 3
	if bI != 0 {
		u = bI
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = base.B2i32(bJ&31 != 6)
	if bJ&31 != 6 {
		u = bK
		v = F
		r = ak
		w = e
		x = Y
		y = t
		goto b
	}
	al = bK
	am = F
	an = ak
	ao = Y
	goto E
aD:
	aj = aT + C
	dz = base.B2i32(aj < 0)
	if aj < 0 {
		Y = aj
		goto aE
	}
	ab = dz
	H = F
	d = z
	T = e
	c = aj
	I = t
	goto c
F:
	bL = 2
	ap = 0
	dD = m.G1
	if dD == bL {
		goto aF
	}
	aU = bL
	bM = ap
	bN = ap
	bO = ap
aG:
	dM = m.G1
	if dM == 2 {
		goto aH
	}
	bP = ap
aI:
	dT = m.G1
	if dT == 0 {
		goto aJ
	}
	aY = bM
	aZ = bN
	a0 = bO
aK:
	d7 = m.G1
	bS = 0
	if base.B2i32(d7 == bS)|base.B2i32(bP == bS) != 0 {
		goto aL
	}
aM:
	d9 = m.G1
	if d9 == 0 {
		goto aN
	}
i:
	bU = 1
	ej = m.G1
	if ej == bU {
		i = al
		j = am
		k = an
		l = e
		n = ao
		o = t
		p = bU
		goto a
	}
	goto G
aF:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aq)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aU = dI
	bM = dJ
	bN = dL
	bO = dK
	goto aG
aO:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aU
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aZ
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	goto i
aH:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bP = dS
	goto aI
aJ:
	dU = m.G0
	aV = dU - 16
	m.G0 = aV
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = Z
	dV = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	G = dV
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(G)))
	if dW != 0 {
		goto aQ
	}
aR:
	dY = *(*int32)(unsafe.Add(a, uint32(G+16)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if dZ&2147418113 == 1717960705 {
		goto aS
	}
	bQ = G + 28
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	d3 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if uint32(bQ) < uint32(d2+d3<<2) {
		G = bQ
		goto aP
	}
	ar = 0
e:
	aY = ar
	aZ = Z
	a0 = aV
	goto aK
aT:
	aW = *(*int32)(unsafe.Add(a, uint32(G+16)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if d4&2 != 0 {
		ar = aW
		goto e
	}
	bR = aW
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bR-4)))
	aX = d5 & -4
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if d6&2 == 0 {
		bR = aX
		goto aU
	}
	ar = aX
	goto e
aQ:
	dX = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if dX != 0 {
		goto aT
	}
	goto aR
aS:
	d0 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	ar = d1
	goto e
aL:
	bT = 1
	m.StepsLeft = b - 1
	Fn10875(m, aZ, aY, bT, aU)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bT {
		goto aO
	}
	goto aM
aN:
	m.G0 = a0 + 16
	goto i
H:
	bV = 2
	em = m.G1
	if em == bV {
		goto aV
	}
	ay = aa
	a2 = 1
	a3 = bV
aW:
	eu = m.G1
	if eu == 2 {
		goto aX
	}
	a4 = 0
aY:
	eB = m.G1
	bW = 0
	if base.B2i32(eB == bW)|base.B2i32(a4 == bW) != 0 {
		goto aZ
	}
	a5 = ay
a0:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(a4 == 1) != 0 {
		goto a1
	}
a2:
	eG = m.G1
	if eG == 0 {
		goto a3
	}
a4:
	eQ = m.G1
	if eQ == 1 {
		i = aa
		j = at
		k = au
		l = av
		n = aw
		o = ax
		p = 2
		goto a
	}
	goto I
aV:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 12
	eq = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(a1)))
	es = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	ay = er
	a2 = es
	a3 = et
	goto aW
j:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bZ
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a3
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 12
	goto a4
aX:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	a4 = eA
	goto aY
aZ:
	m.StepsLeft = b - 1
	eC = Fn10800(m, ay, a2, a3)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		bY = ay
		bZ = 0
		goto j
	}
	a5 = eC
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5210(m, a5)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eF = m.G1
	if eF == bX {
		bY = a5
		bZ = bX
		goto j
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	eT = Fn9564(m, d)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		i = ab
		j = H
		k = d
		l = T
		n = c
		o = I
		p = 3
		goto a
	}
	az = eT
	goto L
M:
	if az != 0 {
		cc = az
		g = H
		q = T
		h = I
		goto W
	}
	b0 = d + 16
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eW&32 != 0 {
		goto a5
	}
	b1 = b0
a6:
	eY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aA = eY
	D = b1
	goto N
a5:
	eX = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = eX
	goto a6
O:
	b2 = 0
	e0 = m.G1
	if e0 == 2 {
		goto a7
	}
	aB = d
	b4 = b2
a8:
	e7 = m.G1
	if e7 != 0 {
		goto a9
	}
	a7 = 0
ba:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto bb
	}
	b5 = b2
bc:
	if base.B2i32(e8 == 0)|base.B2i32(b5 == 0) != 0 {
		goto bd
	}
	a8 = aB
be:
	fi = m.G1
	if fi == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fu = m.G1
	if fu == 1 {
		i = aA
		j = H
		k = d
		l = D
		n = c
		o = I
		p = 4
		goto a
	}
	ac = b8
	goto P
bg:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aB
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = a7
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	b8 = 0
	goto k
a7:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	e6 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aB = e5
	b4 = e6
	goto a8
a9:
	a7 = b4
	goto ba
bb:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	b5 = ff
	goto bc
bd:
	m.StepsLeft = b - 1
	fg = Fn4561(m, aB)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bg
	}
	a8 = fg
	goto be
bf:
	if a8 < 0 {
		a9 = a7
		goto l
	}
	b6 = a8 & 16777215
	fj = *(*int32)(unsafe.Add(a, _consts[25]))
	if fj <= b6 {
		a9 = 0
		goto l
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b6<<4)+uint32(_consts[26])))
	a9 = fk
l:
	b8 = a9
	goto k
Q:
	aC = aA + D
	J = D + c
	goto R
S:
	m.StepsLeft = b - 1
	fx = Fn8916(m, ac, D, J, aC)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		i = aC
		j = J
		k = d
		l = D
		n = c
		o = ac
		p = 5
		goto a
	}
	aD = fx
	goto T
U:
	b9 = base.B2i32(aD != J)
	if aD != J {
		c2 = b9
		c3 = J
		c4 = d
		c5 = D
		bz = c
		c6 = ac
		goto ax
	}
	fA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ca = b9
	cb = fA
	goto V
X:
	aE = cc
	goto Y
Z:
	if aE != 0 {
		aM = aE
		N = d
		goto d
	}
	cd = q & 3
	if cd != 0 {
		aM = cd
		N = d
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	cf = base.B2i32(ce&31 != 6)
	if ce&31 != 6 {
		aM = cf
		N = d
		goto d
	}
	ba = cf
	goto aa
ab:
	cg = 0
	fE = m.G1
	if fE == 2 {
		goto bh
	}
	aG = q
	bb = d
	bc = c
	bd = cg
bi:
	fN = m.G1
	fO = m.G1
	if fO == 2 {
		goto bj
	}
	ch = cg
bk:
	if base.B2i32(fN == 0)|base.B2i32(ch == 0) != 0 {
		goto bl
	}
	ck = aG
bm:
	fX = m.G1
	if fX == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f7 = m.G1
	if f7 == 1 {
		i = ba
		j = g
		k = d
		l = q
		n = c
		o = h
		p = 6
		goto a
	}
	be = cl
	goto ac
bh:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 16
	fI = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	fK = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aG = fJ
	bb = fK
	bc = fL
	bd = fM
	goto bi
bo:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = cj
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bd
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 16
	cl = 0
	goto m
bj:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ch = fU
	goto bk
bl:
	ci = 1
	cj = 0
	m.StepsLeft = b - 1
	fV = Fn8741(m, aG, bb, bc, bd, ci, cj)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == ci {
		goto bo
	}
	ck = fV
	goto bm
bn:
	cl = ck
	goto m
ad:
	cm = 0
	cn = base.B2i32(cm <= be)
	if cn == cm {
		goto bp
	}
	f9 = m.G0
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(f9-16)+12)) = U
	ga = *(*int32)(unsafe.Add(a, uint32(U+8)))
	K = ga
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = *(*int32)(unsafe.Add(a, uint32(K)))
	if gb != 0 {
		goto br
	}
bs:
	gd = *(*int32)(unsafe.Add(a, uint32(K+16)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	if ge&2147418113 == 1717960705 {
		goto bt
	}
	co = K + 28
	gf = *(*int32)(unsafe.Add(a, uint32(U)))
	gg = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if uint32(co) < uint32(gf+gg<<2) {
		K = co
		goto bq
	}
f:
	cs = U + 68
bu:
	ct = 2
	bh = *(*int32)(unsafe.Add(a, uint32(cs)))
	if bh == 0 {
		ad = ct
		goto n
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if gq&126976 != 8192 {
		ad = ct
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	ad = gr
n:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if gs&32 != 0 {
		goto bv
	}
	cu = ad + 36
bw:
	bi = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = 0
	cw = base.B2i32(bi+1073741824 < cv)
	if cw == cv {
		goto bx
	}
	aI = cw
	aJ = bi
	goto ae
bp:
	u = cn
	v = g
	r = 2
	w = q
	x = c
	y = h
	goto b
o:
	cs = V - 8
	goto bu
g:
	gl = *(*int32)(unsafe.Add(a, uint32(U - -64)))
	if gl == V {
		goto f
	}
	gm = *(*int32)(unsafe.Add(a, uint32(V)))
	cr = 5
	if gm&cr != cr {
		goto o
	}
	gn = *(*int32)(unsafe.Add(a, uint32(V+4)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+1)))
	if gp&1 == 0 {
		goto o
	}
	goto f
bt:
	gk = *(*int32)(unsafe.Add(a, uint32(K+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(gk+4)))
	if cq == 0 {
		goto f
	}
	V = cq
	goto g
by:
	bf = *(*int32)(unsafe.Add(a, uint32(K+16)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if gh&2 != 0 {
		V = bf
		goto g
	}
	cp = bf
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cp-4)))
	bg = gi & -4
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if gj&2 == 0 {
		cp = bg
		goto bz
	}
	V = bg
	goto g
br:
	gc = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if gc != 0 {
		goto by
	}
	goto bs
bv:
	gt = *(*int32)(unsafe.Add(a, uint32(ad+44)))
	cu = gt
	goto bw
bx:
	cx = 1
	cy = bi << (uint(cx) % 32)
	u = cy
	v = g
	r = cy | cx
	w = q
	x = c
	y = h
	goto b
af:
	bj = 0
	gv = m.G1
	if gv == 2 {
		goto bA
	}
	ae = aJ
	cz = bj
	cA = bj
bB:
	gD = m.G1
	if gD == 2 {
		goto bC
	}
	cB = bj
bD:
	gK = m.G1
	if gK == 0 {
		goto bE
	}
	aK = cz
	aL = cA
bF:
	gM = m.G1
	cD = 0
	if base.B2i32(gM == cD)|base.B2i32(cB == cD) != 0 {
		goto bG
	}
	L = aK
bH:
	gP = m.G1
	if gP == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g0 = m.G1
	if g0 == 1 {
		i = aI
		j = g
		k = aJ
		l = q
		n = c
		o = h
		p = 7
		goto a
	}
	bo = cH
	goto ag
bA:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 12
	gz = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(bk)))
	gB = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ae = gA
	cz = gB
	cA = gC
	goto bB
bJ:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ae
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = aL
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 12
	cH = 0
	goto p
bC:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cB = gJ
	goto bD
bE:
	cC = ae >> 31
	gL = *(*int32)(unsafe.Add(a, _consts[44]))
	aK = gL
	aL = cC ^ ae - cC
	goto bF
bG:
	bl = 1
	m.StepsLeft = b - 1
	gN = Fn4174(m, aK, bl, bl)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == bl {
		goto bJ
	}
	L = gN
	goto bH
bI:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if bm&16384 != 0 {
		goto bK
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = aL
	cF = bm
	cG = 1
bL:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = cG
	if ae < 0 {
		goto bM
	}
bN:
	cH = L
	goto p
bK:
	cE = bm&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(L))) = cE
	cF = cE
	cG = aL
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(L))) = cF & -8193
	goto bN
ah:
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aN = base.B2i32(cI == 0)
	O = cI
	goto ai
aj:
	if aN != 0 {
		bp = aN
		goto q
	}
	cJ = O & 3
	if cJ != 0 {
		bp = cJ
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	cL = base.B2i32(cK&31 == 5)
	if cK&31 == 5 {
		bs = cL
		P = O
		goto ap
	}
	bp = cL
q:
	bq = bp
	goto ak
al:
	m.StepsLeft = b - 1
	g5 = Fn7622(m, O, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		i = bq
		j = g
		k = N
		l = O
		n = c
		o = h
		p = 8
		goto a
	}
	br = g5
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = br
	goto ao
aq:
	cM = 1
	m.StepsLeft = b - 1
	g9 = Fn9637(m, N, P, c, cM)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == cM {
		i = bs
		j = g
		k = N
		l = P
		n = c
		o = h
		p = 9
		goto a
	}
	Q = g9
	goto ar
as:
	cN = 0
	cO = base.B2i32(cN <= Q)
	if cO == cN {
		goto bO
	}
	cP = base.B2i32(1073741823 < uint32(Q))
	if cP == 0 {
		goto bP
	}
	bt = cP
	goto at
bO:
	u = cO
	v = g
	r = 2
	w = P
	x = c
	y = h
	goto b
bP:
	cQ = 1
	cR = Q << (uint(cQ) % 32)
	u = cR
	v = g
	r = cR | cQ
	w = P
	x = c
	y = h
	goto b
au:
	bu = 0
	hd = m.G1
	if hd == 2 {
		goto bQ
	}
	af = Q
	cS = bu
	cT = bu
bR:
	hl = m.G1
	if hl == 2 {
		goto bS
	}
	cU = bu
bT:
	hs = m.G1
	if hs == 0 {
		goto bU
	}
	aO = cS
	aP = cT
bV:
	hu = m.G1
	cW = 0
	if base.B2i32(hu == cW)|base.B2i32(cU == cW) != 0 {
		goto bW
	}
	R = aO
bX:
	hx = m.G1
	if hx == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hI = m.G1
	if hI == 1 {
		i = bt
		j = g
		k = Q
		l = P
		n = c
		o = h
		p = 10
		goto a
	}
	c1 = c0
	goto av
bQ:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 12
	hh = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(bv)))
	hj = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	af = hi
	cS = hj
	cT = hk
	goto bR
bZ:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(by))) = af
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = aP
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 12
	c0 = 0
	goto r
bS:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cU = hr
	goto bT
bU:
	cV = af >> 31
	ht = *(*int32)(unsafe.Add(a, _consts[44]))
	aO = ht
	aP = cV ^ af - cV
	goto bV
bW:
	bw = 1
	m.StepsLeft = b - 1
	hv = Fn4174(m, aO, bw, bw)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == bw {
		goto bZ
	}
	R = hv
	goto bX
bY:
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if bx&16384 != 0 {
		goto b0
	}
	hy = *(*int32)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = aP
	cY = bx
	cZ = 1
b1:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = cZ
	if af < 0 {
		goto b2
	}
b3:
	c0 = R
	goto r
b0:
	cX = bx&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	cY = cX
	cZ = aP
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(R))) = cY & -8193
	goto b3
aw:
	m.G0 = A + 16
	m.StepsLeft = b
	return r
ay:
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	hL = *(*int32)(unsafe.Add(a, _consts[16]))
	bA = hL
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5036(m, bA, 25168129, A)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		i = bA
		j = c3
		k = c4
		l = c5
		n = bz
		o = c6
		p = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var au, r, av, bv, bw, bx, by, bz, bA, bB, e, bC, aw, ax, ai, p int32
	var bD, ay, bE, bF, f, bG, bH, az, aA, P, Q, bI, aB, bJ, bK, aC int32
	var bL, aD, R, bM, aE, aF, bN, bO, S, bP, g, T, bQ, aj, bR, bS int32
	var bT, aG, bU, aH, bV, aI, bW, bX, aJ, bY, bZ, b0, U, V, W, w int32
	var b1, b2, b3, d, b4, b5, aK, aL, B, x, b6, aM, b7, b8, b9, C int32
	var ca, aN, cb, cc, cd, ce, cf, aO, cg, ch, q, X, ci, cj, ck, cl int32
	var cm, cn, co, D, cp, ak, cq, cr, aP, aQ, aR, al, cs, aS, ct, cu int32
	var cv, aT, cw, cx, cy, cz, cA, cB, cC, Y, cD, cE, cF, cG, cH, cI int32
	var aU, cJ, cK, cL, cM, cN, aV, cO, aW, cP, aX, aY, aZ, a0, a1, cQ int32
	var a2, cR, cS, s, E, t, cT, am, a3, Z, a4, cU, a5, a6, an, a7 int32
	var ao, cV, u, a8, cW, a9, ba, cX, bb, bc, cY, ap, bd, cZ, aa, c0 int32
	var h, ab, ac, ad, c1, ae, c2, c3, c4, c5, af, ag, y, c6, c7, c8 int32
	var F, c9, G, da, db, dc, be, aq, ar, dd, ah, de, df, dg, bf, H int32
	var I, J, z, K, dh, as, bg, bh, bi, bj, di, dj, dk, at, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, A, du, dv int32
	var dw int32
	_ = cv
	L = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	N = l0
	O = l1
	c = l2
	au = L
	r = L
	av = L
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	e = L
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ai = au
	p = av
n:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(e == ay) != 0 {
		goto o
	}
	f = O
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	P = N
	Q = ai
r:
	bI = m.G1
	if Q != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	R = P
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	g = R
	T = Q
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aj = T
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	U = g
	V = f
	W = aj
	w = r
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = W
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	B = U
	x = V
F:
	b6 = m.G1
	if B != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aV = B
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	aY = aV
	aZ = x
L:
	a0 = aY
	a1 = aZ
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	h = a0
	ab = a1
	ac = d
	ad = w
f:
	c1 = m.G1
	if c1 != 0 {
		goto O
	}
	ae = base.B2i32(uint32(ab) < 4194304)
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
	af = ae
	ag = ac
	y = ad
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	F = ag
T:
	c9 = m.G1
	if c9 != 0 {
		goto U
	}
	G = p + 12
V:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	dc = m.G1
	if dc == 0 {
		H = h
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	aq = F
	ar = y
Y:
	dd = m.G1
	if dd != 0 {
		goto Z
	}
	ah = p + 12
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	bf = aq
ac:
	H = h
	I = ah
	J = c
	z = bf
	K = ar
b:
	dh = m.G1
	if dh == 0 {
		goto ad
	}
	as = H
	bg = I
	bh = J
	bi = z
	bj = K
ae:
	di = m.G1
	if di == 0 {
		goto af
	}
	at = as
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	au = br
	r = bs
	av = bt
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto l
m:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ai = aw
	p = ax
	goto n
o:
	m.StepsLeft = b - 1
	bE = Fn9817(m, N, O, 8192)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = O
		k = c
		l = ai
		n = r
		o = 0
		goto a
	}
	f = bE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bH)>>22) & az
	P = aA
	Q = base.B2i32(aA != az)
	goto r
s:
	aB = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
	aD = P
al:
	R = aD
	goto v
ak:
	m.StepsLeft = b - 1
	bK = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bL = m.G1
	if bL == aC {
		i = P
		j = f
		k = c
		l = Q
		n = r
		o = aC
		goto a
	}
	aD = bK
	goto al
w:
	aE = 0
	if R < aE {
		S = aE
		goto g
	}
	aF = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[25]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[26])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	g = S
	T = bP & 1
	goto x
y:
	if T != 0 {
		as = g
		bg = f
		bh = c
		bi = T
		bj = r
		goto ae
	}
	aj = base.B2i32(uint32(f) < 4194304)
	goto z
A:
	if aj == 0 {
		goto am
	}
an:
	aG = f & 1048576
	if aG != 0 {
		h = g
		ab = f
		ac = aG
		ad = r
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&3145728 == 1048576 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[29]))
	bV = base.B2i32(aH != g)
	if aH != g {
		h = g
		ab = f
		ac = bV
		ad = r
		goto f
	}
d:
	aI = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW&32 != 0 {
		goto ao
	}
	aJ = aI
ap:
	bY = *(*int32)(unsafe.Add(a, _consts[20]))
	bZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b0 = *(*int32)(unsafe.Add(a, _consts[29]))
	U = bY
	V = aJ
	W = bZ
	w = b0
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[45]))
	if bS == g {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bT == 1 {
		goto d
	}
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bX
	goto ap
C:
	m.StepsLeft = b - 1
	b2 = Fn9473(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = U
		j = V
		k = c
		l = W
		n = w
		o = 2
		goto a
	}
	d = b2
	goto D
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 127
	aL = int32(uint32(b5)>>22) & aK
	B = base.B2i32(aL != aK)
	x = aL
	goto F
G:
	aM = b6
	goto H
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	C = B
ar:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	cN = m.G1
	if cN == 0 {
		a0 = C
		a1 = x
		goto M
	}
	aV = C
	goto J
aq:
	m.StepsLeft = b - 1
	b8 = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = B
		j = x
		k = c
		l = d
		n = w
		o = 3
		goto a
	}
	C = b8
	goto ar
as:
	aN = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	q = d
	X = C
av:
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	D = aN
ax:
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ak = base.B2i32(q == 0)
az:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aA
	}
	if ak != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP&2048 != 0 {
		goto e
	}
	aQ = base.B2i32(aP&16415 != 16389)
aB:
	if aQ != 0 {
		goto aC
	}
	aR = 1
aD:
	al = 0
	cs = m.G1
	if base.B2i32(cs == al)|base.B2i32(D == al) != 0 {
		goto aE
	}
	aS = al
aF:
	if aS != 0 {
		goto aG
	}
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(D == 1) != 0 {
		goto aI
	}
aJ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
aL:
	cz = m.G1
	if cz == 0 {
		goto h
	}
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(D == 3) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto aO
	}
h:
	cM = m.G1
	if cM == 1 {
		i = C
		j = x
		k = c
		l = d
		n = w
		o = 4
		goto a
	}
	goto at
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q = cg
	X = ch
	goto av
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ax
ay:
	ak = aN
	goto az
aA:
	aQ = ak
	goto aB
aC:
	aR = cq
	goto aD
aE:
	aS = aR
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn9517(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		Y = 0
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	cv = Fn4585(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cw = m.G1
	if cw == aT {
		Y = aT
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4592(m, q, X)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Y = 2
		goto c
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5180(m, q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		Y = 3
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aW = x << 22
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cP&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto L
N:
	a2 = d + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR&32 != 0 {
		goto aP
	}
	s = a2
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = s + E
	cT = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cT
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	am = E & 3
	if am != 0 {
		goto aR
	}
	a7 = am
	ao = s
aS:
	cV = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cV
		I = a7
		J = ao
		z = d
		K = t
		goto b
	}
	u = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-97)&255) <= 25 {
		goto aU
	}
aV:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-97)&255) <= 25 {
		goto aW
	}
aX:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-97)&255) <= 25 {
		goto aY
	}
aZ:
	ap = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((bd-97)&255) <= 25 {
		goto a0
	}
a1:
	aa = u + 4
	c0 = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aT
	}
	H = c0
	I = ap
	J = aa
	z = d
	K = t
	goto b
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cS
	goto aQ
aR:
	a3 = am
	Z = s
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-97)&255) <= 25 {
		goto a3
	}
a4:
	a5 = 1
	a6 = Z + a5
	an = a3 - a5
	if an != 0 {
		a3 = an
		Z = a6
		goto a2
	}
	a7 = an
	ao = a6
	goto aS
a3:
	cU = a4 - 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cU)
	goto a4
aU:
	cW = a8 - 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cW)
	goto aV
aW:
	cX = ba - 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cX)
	goto aX
aY:
	cY = bc - 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cY)
	goto aZ
a0:
	cZ = bd - 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cZ)
	goto a1
O:
	ae = ab
	goto P
Q:
	if ae != 0 {
		be = ae
		aq = ac
		ar = ad
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[20]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c5 = *(*int32)(unsafe.Add(a, _consts[29]))
	af = c3
	ag = c4
	y = c5
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn9473(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = h
		j = af
		k = c
		l = ag
		n = y
		o = 5
		goto a
	}
	F = c7
	goto T
U:
	G = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn9818(m, c, F, G, h)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = h
		j = G
		k = c
		l = F
		n = y
		o = 6
		goto a
	}
	goto X
Z:
	ah = be
	goto aa
ab:
	m.StepsLeft = b - 1
	df = Fn9819(m, c, ah, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = h
		j = ah
		k = c
		l = aq
		n = ar
		o = 7
		goto a
	}
	bf = df
	goto ac
ad:
	m.G0 = p + 16
	m.StepsLeft = b
	return z
af:
	dj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	dk = *(*int32)(unsafe.Add(a, _consts[46]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5036(m, at, 25205214, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = at
		j = bg
		k = bh
		l = bi
		n = bj
		o = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bk, bl, bm, bn, bo, v, bp, bq, br, bs, bt, bu, N, O, c int32
	var au, r, av, bv, bw, bx, by, bz, bA, bB, e, bC, aw, ax, ai, p int32
	var bD, ay, bE, bF, f, bG, bH, az, aA, P, Q, bI, aB, bJ, bK, aC int32
	var bL, aD, R, bM, aE, aF, bN, bO, S, bP, g, T, bQ, aj, bR, bS int32
	var bT, aG, bU, aH, bV, aI, bW, bX, aJ, bY, bZ, b0, U, V, W, w int32
	var b1, b2, b3, d, b4, b5, aK, aL, B, x, b6, aM, b7, b8, b9, C int32
	var ca, aN, cb, cc, cd, ce, cf, aO, cg, ch, q, X, ci, cj, ck, cl int32
	var cm, cn, co, D, cp, ak, cq, cr, aP, aQ, aR, al, cs, aS, ct, cu int32
	var cv, aT, cw, cx, cy, cz, cA, cB, cC, Y, cD, cE, cF, cG, cH, cI int32
	var aU, cJ, cK, cL, cM, cN, aV, cO, aW, cP, aX, aY, aZ, a0, a1, cQ int32
	var a2, cR, cS, s, E, t, cT, am, a3, Z, a4, cU, a5, a6, an, a7 int32
	var ao, cV, u, a8, cW, a9, ba, cX, bb, bc, cY, ap, bd, cZ, aa, c0 int32
	var h, ab, ac, ad, c1, ae, c2, c3, c4, c5, af, ag, y, c6, c7, c8 int32
	var F, c9, G, da, db, dc, be, aq, ar, dd, ah, de, df, dg, bf, H int32
	var I, J, z, K, dh, as, bg, bh, bi, bj, di, dj, dk, at, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, A, du, dv int32
	var dw int32
	_ = cv
	L = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	N = l0
	O = l1
	c = l2
	au = L
	r = L
	av = L
j:
	bv = m.G1
	if bv == 2 {
		goto k
	}
	e = L
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	ai = au
	p = av
n:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(e == ay) != 0 {
		goto o
	}
	f = O
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	P = N
	Q = ai
r:
	bI = m.G1
	if Q != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	R = P
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	g = R
	T = Q
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	aj = T
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	U = g
	V = f
	W = aj
	w = r
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	d = W
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	B = U
	x = V
F:
	b6 = m.G1
	if B != 0 {
		goto G
	}
	aM = 1
H:
	if aM != 0 {
		goto I
	}
	aV = B
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	aY = aV
	aZ = x
L:
	a0 = aY
	a1 = aZ
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	h = a0
	ab = a1
	ac = d
	ad = w
f:
	c1 = m.G1
	if c1 != 0 {
		goto O
	}
	ae = base.B2i32(uint32(ab) < 4194304)
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
	af = ae
	ag = ac
	y = ad
R:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	F = ag
T:
	c9 = m.G1
	if c9 != 0 {
		goto U
	}
	G = p + 12
V:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	dc = m.G1
	if dc == 0 {
		H = h
		I = G
		J = c
		z = F
		K = y
		goto b
	}
	be = G
	aq = F
	ar = y
Y:
	dd = m.G1
	if dd != 0 {
		goto Z
	}
	ah = p + 12
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	bf = aq
ac:
	H = h
	I = ah
	J = c
	z = bf
	K = ar
b:
	dh = m.G1
	if dh == 0 {
		goto ad
	}
	as = H
	bg = I
	bh = J
	bi = z
	bj = K
ae:
	di = m.G1
	if di == 0 {
		goto af
	}
	at = as
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	N = bp
	O = bu
	c = bq
	au = br
	r = bs
	av = bt
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	m.StepsLeft = b
	return 0
k:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto l
m:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ai = aw
	p = ax
	goto n
o:
	m.StepsLeft = b - 1
	bE = Fn9817(m, N, O, 16384)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = N
		j = O
		k = c
		l = ai
		n = r
		o = 0
		goto a
	}
	f = bE
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 127
	aA = int32(uint32(bH)>>22) & az
	P = aA
	Q = base.B2i32(aA != az)
	goto r
s:
	aB = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
	aD = P
al:
	R = aD
	goto v
ak:
	m.StepsLeft = b - 1
	bK = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bL = m.G1
	if bL == aC {
		i = P
		j = f
		k = c
		l = Q
		n = r
		o = aC
		goto a
	}
	aD = bK
	goto al
w:
	aE = 0
	if R < aE {
		S = aE
		goto g
	}
	aF = R & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[25]))
	if bN <= aF {
		S = 0
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[26])))
	S = bO
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S+71))))
	g = S
	T = bP & 1
	goto x
y:
	if T != 0 {
		as = g
		bg = f
		bh = c
		bi = T
		bj = r
		goto ae
	}
	aj = base.B2i32(uint32(f) < 4194304)
	goto z
A:
	if aj == 0 {
		goto am
	}
an:
	aG = f & 1048576
	if aG != 0 {
		h = g
		ab = f
		ac = aG
		ad = r
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU&3145728 == 1048576 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[29]))
	bV = base.B2i32(aH != g)
	if aH != g {
		h = g
		ab = f
		ac = bV
		ad = r
		goto f
	}
d:
	aI = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW&32 != 0 {
		goto ao
	}
	aJ = aI
ap:
	bY = *(*int32)(unsafe.Add(a, _consts[20]))
	bZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b0 = *(*int32)(unsafe.Add(a, _consts[29]))
	U = bY
	V = aJ
	W = bZ
	w = b0
	goto B
am:
	bS = *(*int32)(unsafe.Add(a, _consts[45]))
	if bS == g {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bT == 1 {
		goto d
	}
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bX
	goto ap
C:
	m.StepsLeft = b - 1
	b2 = Fn9473(m, U, V, W, w)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		i = U
		j = V
		k = c
		l = W
		n = w
		o = 2
		goto a
	}
	d = b2
	goto D
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 127
	aL = int32(uint32(b5)>>22) & aK
	B = base.B2i32(aL != aK)
	x = aL
	goto F
G:
	aM = b6
	goto H
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	C = B
ar:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	cN = m.G1
	if cN == 0 {
		a0 = C
		a1 = x
		goto M
	}
	aV = C
	goto J
aq:
	m.StepsLeft = b - 1
	b8 = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = B
		j = x
		k = c
		l = d
		n = w
		o = 3
		goto a
	}
	C = b8
	goto ar
as:
	aN = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	q = d
	X = C
av:
	ci = m.G1
	if ci == 2 {
		goto aw
	}
	D = aN
ax:
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ak = base.B2i32(q == 0)
az:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aA
	}
	if ak != 0 {
		goto e
	}
	if q&3 != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP&2048 != 0 {
		goto e
	}
	aQ = base.B2i32(aP&16415 != 16389)
aB:
	if aQ != 0 {
		goto aC
	}
	aR = 1
aD:
	al = 0
	cs = m.G1
	if base.B2i32(cs == al)|base.B2i32(D == al) != 0 {
		goto aE
	}
	aS = al
aF:
	if aS != 0 {
		goto aG
	}
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(D == 1) != 0 {
		goto aI
	}
aJ:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
aL:
	cz = m.G1
	if cz == 0 {
		goto h
	}
e:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(D == 3) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto aO
	}
h:
	cM = m.G1
	if cM == 1 {
		i = C
		j = x
		k = c
		l = d
		n = w
		o = 4
		goto a
	}
	goto at
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO)))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q = cg
	X = ch
	goto av
c:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = q
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = X
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	goto h
aw:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ax
ay:
	ak = aN
	goto az
aA:
	aQ = ak
	goto aB
aC:
	aR = cq
	goto aD
aE:
	aS = aR
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn9517(m, q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		Y = 0
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	cv = Fn4585(m, X)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cw = m.G1
	if cw == aT {
		Y = aT
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4592(m, q, X)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		Y = 2
		goto c
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5180(m, q)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		Y = 3
		goto c
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aW = x << 22
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = aW | cP&-532676609
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	aY = aX
	aZ = aW
	goto L
N:
	a2 = d + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cR&32 != 0 {
		goto aP
	}
	s = a2
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = s + E
	cT = base.B2i32(uint32(t) <= uint32(s))
	if uint32(t) <= uint32(s) {
		H = cT
		I = E
		J = s
		z = d
		K = t
		goto b
	}
	am = E & 3
	if am != 0 {
		goto aR
	}
	a7 = am
	ao = s
aS:
	cV = base.B2i32(uint32(E-1) < 3)
	if uint32(E-1) < 3 {
		H = cV
		I = a7
		J = ao
		z = d
		K = t
		goto b
	}
	u = ao
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((a8-65)&255) <= 25 {
		goto aU
	}
aV:
	a9 = u + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if uint32((ba-65)&255) <= 25 {
		goto aW
	}
aX:
	bb = u + 2
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if uint32((bc-65)&255) <= 25 {
		goto aY
	}
aZ:
	ap = u + 3
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32((bd-65)&255) <= 25 {
		goto a0
	}
a1:
	aa = u + 4
	c0 = base.B2i32(t != aa)
	if t != aa {
		u = aa
		goto aT
	}
	H = c0
	I = ap
	J = aa
	z = d
	K = t
	goto b
aP:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = cS
	goto aQ
aR:
	a3 = am
	Z = s
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((a4-65)&255) <= 25 {
		goto a3
	}
a4:
	a5 = 1
	a6 = Z + a5
	an = a3 - a5
	if an != 0 {
		a3 = an
		Z = a6
		goto a2
	}
	a7 = an
	ao = a6
	goto aS
a3:
	cU = a4 | 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cU)
	goto a4
aU:
	cW = a8 | 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cW)
	goto aV
aW:
	cX = ba | 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cX)
	goto aX
aY:
	cY = bc | 32
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cY)
	goto aZ
a0:
	cZ = bd | 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cZ)
	goto a1
O:
	ae = ab
	goto P
Q:
	if ae != 0 {
		be = ae
		aq = ac
		ar = ad
		goto Y
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[20]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c5 = *(*int32)(unsafe.Add(a, _consts[29]))
	af = c3
	ag = c4
	y = c5
	goto R
S:
	m.StepsLeft = b - 1
	c7 = Fn9473(m, af, 0, ag, y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = h
		j = af
		k = c
		l = ag
		n = y
		o = 5
		goto a
	}
	F = c7
	goto T
U:
	G = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn9818(m, c, F, G, h)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = h
		j = G
		k = c
		l = F
		n = y
		o = 6
		goto a
	}
	goto X
Z:
	ah = be
	goto aa
ab:
	m.StepsLeft = b - 1
	df = Fn9819(m, c, ah, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = h
		j = ah
		k = c
		l = aq
		n = ar
		o = 7
		goto a
	}
	bf = df
	goto ac
ad:
	m.G0 = p + 16
	m.StepsLeft = b
	return z
af:
	dj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	dk = *(*int32)(unsafe.Add(a, _consts[46]))
	at = dk
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5036(m, at, 25205214, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = at
		j = bg
		k = bh
		l = bi
		n = bj
		o = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9732(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, s, af, P, J, aE, Q, R, K, S, L, bG, bH, bI, bJ, bK int32
	var bL, bM, r, bN, bO, T, bP, bQ, U, bR, aF, bS, bT, ag, bU, c int32
	var aG, bV, bW, aH, aI, V, W, bX, aJ, bY, bZ, aK, b0, aL, N, b1 int32
	var aM, aN, b2, b3, ah, aO, b4, b5, O, X, Y, Z, g, b6, b7, b8 int32
	var h, b9, aP, ca, aQ, aR, aS, cb, cc, aT, ai, l, aj, t, n, u int32
	var cd, aU, v, ak, d, ce, cf, cg, al, ch, aV, aW, aX, aY, am, aZ int32
	var an, ao, ci, a0, a1, a2, a3, i, j, a4, cj, a5, a6, ck, a7, a8 int32
	var cl, a9, ba, cm, cn, co, cp, cq, bb, bc, bd, ap, aq, aa, cr, be int32
	var ab, ac, w, ar, cs, ct, cu, cv, cw, cx, as, cy, cz, cA, ad, at int32
	var au, cB, cC, cD, cE, cF, cG, cH, cI, bf, cJ, cK, bg, cL, cM, cN int32
	var cO, cP, cQ, cR, av, cS, cT, cU, bh, cV, o, cW, aw, ax, bi, bj int32
	var cX, bk, ay, bl, az, cY, cZ, c0, bm, aA, bn, aB, x, aC, ae, c1 int32
	var c2, c3, p, c4, c5, aD, bo, bp, bq, q, c6, c7, c8, y, z, A int32
	var B, C, D, E, F, G, H, I, c9, da, db, dc, dd, de, k, df int32
	var dg, dh int32
	e = 0
	br = m.G1
	if br == 2 {
		goto g
	}
	s = l0
	af = e
	P = e
	J = e
	aE = e
	Q = e
	R = e
	K = e
	S = e
	L = e
h:
	bG = m.G1
	if bG == 2 {
		goto i
	}
	r = e
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	T = aE
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	U = T
n:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(r == aF) != 0 {
		goto o
	}
	ag = s
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	c = ag
	aG = U
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	V = af
	W = aG
t:
	bX = m.G1
	if W != 0 {
		goto u
	}
	aJ = 1
v:
	if aJ != 0 {
		goto w
	}
	N = V
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	O = P
	X = W
	Y = Q
	Z = R
	g = S
z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(r == 2) != 0 {
		goto A
	}
	h = K
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	ai = N
	l = O
	aj = J
	t = X
	n = Z
	u = L
D:
	cd = m.G1
	if cd == 0 {
		goto E
	}
	v = ai
	ak = aj
	d = Y
F:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(r == 3) != 0 {
		goto G
	}
	al = ak
H:
	ch = m.G1
	if ch == 0 {
		goto I
	}
	ap = al
	aq = t
	aa = n
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	ab = aq
L:
	ac = v
	w = l
	ar = ap
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(r == 4) != 0 {
		goto N
	}
	o = ar
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	bi = ac
	bj = w
Q:
	cX = m.G1
	if cX == 0 {
		q = ab
		goto a
	}
	bk = bi
	ay = bj
	bl = o
	az = ab
R:
	cY = m.G1
	if cY == 0 {
		goto S
	}
	bn = az
T:
	aB = bk
	x = ay
	aC = bl
	ae = bn
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(r == 5) != 0 {
		goto V
	}
	p = aC
W:
	c4 = m.G1
	if c4 == 0 {
		goto X
	}
	bq = ae
Y:
	q = bq
a:
	c6 = m.G1
	if c6 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 40
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = bw
	af = bx
	P = bF
	J = by
	aE = bE
	Q = bz
	R = bA
	K = bB
	S = bC
	L = bD
	goto h
b:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = I
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = H
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 40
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
	r = bM
	goto j
k:
	bO = *(*int32)(unsafe.Add(a, uint32(s+12)))
	T = base.B2i32(1 < bO)
	goto l
m:
	if T != 0 {
		c = s
		aG = T
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[20]))
	U = bQ
	goto n
o:
	m.StepsLeft = b - 1
	bS = Fn9510(m, U, s)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		y = s
		z = af
		A = P
		B = J
		C = U
		D = Q
		E = R
		F = K
		G = S
		H = L
		I = 0
		goto b
	}
	ag = bS
	goto p
q:
	m.StepsLeft = b
	return ag
s:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 127
	aI = int32(uint32(bW)>>22) & aH
	V = aI
	W = base.B2i32(aI != aH)
	goto t
u:
	aJ = bX
	goto v
w:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(r == 1) != 0 {
		goto aa
	}
	aL = V
ab:
	N = aL
	goto x
aa:
	m.StepsLeft = b - 1
	bZ = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b0 = m.G1
	if b0 == aK {
		y = c
		z = V
		A = P
		B = J
		C = W
		D = Q
		E = R
		F = K
		G = S
		H = L
		I = aK
		goto b
	}
	aL = bZ
	goto ab
y:
	aM = 0
	if N < aM {
		ah = aM
		goto c
	}
	aN = N & 16777215
	b2 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b2 <= aN {
		ah = 0
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aN<<4)+uint32(_consts[26])))
	ah = b3
c:
	aO = c + 12
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b5 = *(*int32)(unsafe.Add(a, _consts[20]))
	O = c + 16
	X = b5
	Y = aO
	Z = b4
	g = ah
	goto z
A:
	m.StepsLeft = b - 1
	b7 = Fn9473(m, X, 0, Z, g)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		y = c
		z = N
		A = O
		B = J
		C = X
		D = Y
		E = Z
		F = K
		G = g
		H = L
		I = 2
		goto b
	}
	h = b7
	goto B
C:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP&8192 != 0 {
		goto ac
	}
	aQ = O
ad:
	aR = h + 16
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cb&32 != 0 {
		goto ae
	}
	aT = aR
af:
	ai = aT
	l = aQ
	aj = base.B2i32(2 <= aS)
	t = aS
	n = aP & 3145728
	u = h + 12
	goto D
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	aQ = ca
	goto ad
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = cc
	goto af
E:
	if aj != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(u)))
		v = ai + aU
		ak = aU
		d = l + t
		goto F
	}
	q = n
	goto a
G:
	m.StepsLeft = b - 1
	cf = Fn9564(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		y = c
		z = v
		A = l
		B = ak
		C = t
		D = d
		E = n
		F = h
		G = g
		H = u
		I = 3
		goto b
	}
	al = cf
	goto H
I:
	aV = 0
	aW = base.B2i32(al == aV)
	if aW != aV {
		bd = 2097152
		ap = aW
		aq = bd
		aa = base.B2i32(n != bd)
		goto J
	}
	if uint32(d) <= uint32(l) {
		goto ag
	}
	aX = t & 7
	if aX != 0 {
		goto ah
	}
	a2 = v
	a3 = l
ai:
	if uint32(t) < 8 {
		goto aj
	}
	i = a2 - 8
	j = a3
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 7
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i+a4))) = uint8(cj)
	a5 = 6
	a6 = 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j+a6))))
	*(*uint8)(unsafe.Add(a, uint32(i+a5))) = uint8(ck)
	a7 = 5
	a8 = 2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j+a8))))
	*(*uint8)(unsafe.Add(a, uint32(i+a7))) = uint8(cl)
	a9 = 4
	ba = 3
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j+ba))))
	*(*uint8)(unsafe.Add(a, uint32(i+a9))) = uint8(cm)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j+a9))))
	*(*uint8)(unsafe.Add(a, uint32(i+ba))) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j+a7))))
	*(*uint8)(unsafe.Add(a, uint32(i+a8))) = uint8(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j+a5))))
	*(*uint8)(unsafe.Add(a, uint32(i+a6))) = uint8(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(j+a4))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cq)
	bb = 8
	bc = j + bb
	if d != bc {
		i = i - bb
		j = bc
		goto ak
	}
	q = n
	goto a
ag:
	q = n
	goto a
ah:
	aY = v
	am = l
	aZ = aX
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = aY - an
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ci)
	a0 = am + an
	a1 = aZ - an
	if a1 != 0 {
		aY = ao
		am = a0
		aZ = a1
		goto al
	}
	a2 = ao
	a3 = a0
	goto ai
aj:
	q = n
	goto a
K:
	if aa != 0 {
		bk = v
		ay = l
		bl = ap
		az = aq
		goto R
	}
	be = 2097152
	if uint32(d) <= uint32(l) {
		q = be
		goto a
	}
	ab = be
	goto L
N:
	ct = m.G1
	if ct == 2 {
		goto am
	}
	ad = w
	at = d
	au = g
an:
	cB = m.G1
	cC = m.G1
	if cC == 2 {
		goto ao
	}
	bf = 0
ap:
	if base.B2i32(cB == 0)|base.B2i32(bf == 0) != 0 {
		goto aq
	}
	bg = ad
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cV = m.G1
	if cV == 1 {
		y = c
		z = ac
		A = w
		B = ar
		C = ab
		D = d
		E = aa
		F = h
		G = g
		H = u
		I = 4
		goto b
	}
	o = bh
	goto O
am:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	cz = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ad = cy
	at = cz
	au = cA
	goto an
at:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ad
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	bh = 0
	goto d
ao:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bf = cI
	goto ap
aq:
	m.StepsLeft = b - 1
	cJ = Fn8907(m, ad, at, au)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto at
	}
	bg = cJ
	goto ar
as:
	bh = bg
	goto d
P:
	aw = ac - o
	if o == 0 {
		goto e
	}
	if o == 0 {
		goto e
	}
	base.MemoryCopy(m, aw, w, o)
e:
	ax = w + o
	if uint32(ax) < uint32(d) {
		ac = aw
		w = ax
		ar = o
		goto M
	}
	bi = aw
	bj = ax
	goto Q
S:
	cZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if cZ == 1 {
		goto au
	}
	aA = az
av:
	if uint32(d) <= uint32(ay) {
		q = aA
		goto a
	}
	bn = aA
	goto T
au:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	if c0&1 != 0 {
		goto aw
	}
	bm = 1048576
ax:
	aA = bm
	goto av
aw:
	bm = 2097152
	goto ax
V:
	m.StepsLeft = b - 1
	c2 = Fn4604(m, x, d, g)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		y = c
		z = aB
		A = x
		B = aC
		C = ae
		D = d
		E = aa
		F = h
		G = g
		H = u
		I = 5
		goto b
	}
	p = c2
	goto W
X:
	if p <= 1 {
		goto ay
	}
az:
	aD = 0
aA:
	bo = aB - p
	if p == 0 {
		goto f
	}
	if p == 0 {
		goto f
	}
	base.MemoryCopy(m, bo, x, p)
f:
	bp = x + p
	if uint32(bp) < uint32(d) {
		aB = bo
		x = bp
		aC = p
		ae = aD
		goto U
	}
	bq = aD
	goto Y
ay:
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 0 <= c5 {
		aD = ae
		goto aA
	}
	goto az
Z:
	c7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q | c8&-3145729
	m.StepsLeft = b
	return h
}
func Fn9804(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bD, bE, bF, bG, bH, p, bI, bJ, bK, bL, bM, bN, c, d, aK int32
	var ag, t, aL, bO, bP, bQ, bR, bS, bT, bU, g, bV, bW, ah, aM, ai int32
	var u, bX, aN, aj, bY, bZ, b0, b1, b2, z, b3, b4, b5, b6, v, A int32
	var ak, B, b7, b8, b9, ca, cb, cc, cd, C, ce, aO, cf, cg, D, ch int32
	var ci, aP, cj, al, ck, cl, cm, aQ, cn, am, an, ao, co, cp, cq, cr int32
	var cs, ct, E, cu, cv, cw, aR, cx, ap, cy, aS, F, G, cz, aT, aU int32
	var H, I, cA, aV, cB, cC, aW, cD, aX, J, cE, aY, aZ, a0, cF, cG int32
	var aq, cH, cI, cJ, a1, K, L, N, cK, cL, cM, ar, cN, cO, a2, a3 int32
	var as, O, at, cP, P, cQ, a4, Q, w, cR, a5, a6, R, S, cS, a7 int32
	var cT, cU, cV, a8, T, cW, a9, ba, bb, cX, cY, au, cZ, c0, c1, bc int32
	var U, V, W, c2, c3, c4, av, c5, c6, bd, be, bf, bg, X, aw, Y int32
	var c7, c8, bh, bi, ax, c9, bj, da, db, Z, bk, dc, bl, ay, az, bm int32
	var aa, ab, bn, bo, aA, bp, aB, aC, x, dd, ac, y, de, bq, df, dg int32
	var h, dh, ad, di, br, dj, dk, f, dl, q, dm, bs, aD, bt, dn, ae int32
	var af, aE, do, dp, dq, bu, dr, bv, ds, dt, aF, bw, du, dv, aG, aH int32
	var aI, bx, dw, dx, by, aJ, bz, bA, bB, bC, e, dy, i, j, k, l int32
	var n, o, dz, dA, dB, dC, dD, dE, r, dF, dG, dH int32
	s = 0
	bD = m.G1
	if bD == 2 {
		goto h
	}
	c = l0
	d = l1
	aK = s
	ag = s
	t = s
	aL = s
i:
	bO = m.G1
	if bO == 2 {
		goto j
	}
	g = s
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	ai = aK
	u = aL
m:
	bX = m.G1
	aN = 0
	if base.B2i32(bX == aN)|base.B2i32(g == aN) != 0 {
		goto n
	}
	ap = ai
o:
	cy = m.G1
	if cy == 0 {
		goto p
	}
	F = ap
	G = ag
q:
	cz = m.G1
	if cz == 0 {
		goto r
	}
	H = F
	I = G
s:
	cA = m.G1
	if H != 0 {
		goto t
	}
	aV = 1
u:
	if aV != 0 {
		goto v
	}
	J = I
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	K = H
	L = J
	N = t
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ar = K
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	a3 = L
C:
	as = ar
	O = a3
	at = N
D:
	cP = m.G1
	if cP != 0 {
		goto E
	}
	P = base.B2i32(as != 1048576)
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	Q = P
	w = at
H:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	R = Q
	S = O
J:
	cS = m.G1
	if R != 0 {
		goto K
	}
	a7 = 1
L:
	if a7 != 0 {
		goto M
	}
	T = S
N:
	cW = m.G1
	if cW == 0 {
		goto O
	}
	U = R
	V = T
	W = w
P:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	av = U
R:
	c5 = m.G1
	if c5 == 0 {
		goto S
	}
	bf = V
	bg = W
T:
	X = av
	aw = bf
	Y = bg
U:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	aB = X
	aC = aw
	x = Y
d:
	dd = m.G1
	if dd == 0 {
		goto W
	}
	ac = aB
	y = aC
X:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	h = ac
Z:
	dh = m.G1
	if dh != 0 {
		goto aa
	}
	ad = u + 12
ab:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	f = ad
ad:
	dl = m.G1
	if dl == 0 {
		goto ae
	}
	ae = d
	af = y
	aE = x
af:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	bu = aE
ah:
	dr = m.G1
	if dr == 0 {
		goto ai
	}
	bC = af
aj:
	e = bC
a:
	dy = m.G1
	if dy == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bI
	d = bN
	aK = bJ
	ag = bK
	t = bL
	aL = bM
	goto i
b:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = o
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = u
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	m.StepsLeft = b
	return 0
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	g = bU
	goto k
l:
	bW = m.G0
	ah = bW - 16
	m.G0 = ah
	aM = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aM
	ai = aM
	u = ah
	goto m
n:
	aj = 0
	bY = m.G1
	if bY == 2 {
		goto al
	}
	v = c
	A = d
	ak = aj
	B = aj
am:
	b7 = m.G1
	if b7 == 2 {
		goto an
	}
	C = aj
ao:
	ce = m.G1
	aO = 0
	if base.B2i32(ce == aO)|base.B2i32(C == aO) != 0 {
		goto ap
	}
	D = ak
aq:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(C == 1) != 0 {
		goto ar
	}
	al = B
as:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(C == 2) != 0 {
		goto at
	}
	aQ = v
au:
	cn = m.G1
	if cn == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		i = c
		j = d
		k = ai
		l = ag
		n = t
		o = 0
		goto b
	}
	ap = aR
	goto o
al:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)))
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v = b3
	A = b6
	ak = b4
	B = b5
	goto am
c:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ao
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(E))) = v
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = an
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aR = 0
	goto e
an:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	C = cd
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn4561(m, v)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		am = ak
		an = B
		ao = 0
		goto c
	}
	D = cf
	goto aq
ar:
	m.StepsLeft = b - 1
	ci = Fn4561(m, A)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cj = m.G1
	if cj == aP {
		am = D
		an = B
		ao = aP
		goto c
	}
	al = ci
	goto as
at:
	m.StepsLeft = b - 1
	cl = Fn4597(m, v, A, D, al)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		am = D
		an = al
		ao = 2
		goto c
	}
	aQ = cl
	goto au
av:
	aR = aQ
	goto e
p:
	if ap != 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(c)))
		F = aS & 3145728
		G = aS
		goto q
	}
	e = 2
	goto a
r:
	if F != 0 {
		as = F
		O = G
		at = t
		goto D
	}
	aT = 127
	aU = int32(uint32(G)>>22) & aT
	H = base.B2i32(aU != aT)
	I = aU
	goto s
t:
	aV = cA
	goto u
v:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 1) != 0 {
		goto aw
	}
	aX = I
ax:
	J = aX
	goto w
aw:
	m.StepsLeft = b - 1
	cC = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cD = m.G1
	if cD == aW {
		i = c
		j = d
		k = H
		l = I
		n = t
		o = aW
		goto b
	}
	aX = cC
	goto ax
x:
	aY = c + 16
	aZ = 0
	if J < aZ {
		aq = aZ
		goto f
	}
	a0 = J & 16777215
	cF = *(*int32)(unsafe.Add(a, _consts[25]))
	if cF <= a0 {
		aq = 0
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a0<<4)+uint32(_consts[26])))
	aq = cG
f:
	cH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cI&32 != 0 {
		goto ay
	}
	a1 = aY
az:
	K = a1
	L = aq
	N = cH
	goto y
ay:
	cJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a1 = cJ
	goto az
z:
	m.StepsLeft = b - 1
	cL = Fn9492(m, K, N, L)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = c
		j = d
		k = K
		l = L
		n = N
		o = 2
		goto b
	}
	ar = cL
	goto A
B:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = cO&-3145729 | ar
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	a3 = a2
	goto C
E:
	P = as
	goto F
G:
	if P != 0 {
		aB = P
		aC = O
		x = at
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = a4 & 3145728
	w = a4
	goto H
I:
	if Q != 0 {
		X = Q
		aw = O
		Y = w
		goto U
	}
	a5 = 127
	a6 = int32(uint32(w)>>22) & a5
	R = base.B2i32(a6 != a5)
	S = a6
	goto J
K:
	a7 = cS
	goto L
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 3) != 0 {
		goto aA
	}
	a8 = S
aB:
	T = a8
	goto N
aA:
	m.StepsLeft = b - 1
	cU = Fn4561(m, d)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = c
		j = d
		k = R
		l = S
		n = w
		o = 3
		goto b
	}
	a8 = cU
	goto aB
O:
	a9 = d + 16
	ba = 0
	if T < ba {
		au = ba
		goto g
	}
	bb = T & 16777215
	cX = *(*int32)(unsafe.Add(a, _consts[25]))
	if cX <= bb {
		au = 0
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[26])))
	au = cY
g:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c0&32 != 0 {
		goto aC
	}
	bc = a9
aD:
	U = bc
	V = au
	W = cZ
	goto P
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	bc = c1
	goto aD
Q:
	m.StepsLeft = b - 1
	c3 = Fn9492(m, U, W, V)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = c
		j = d
		k = U
		l = V
		n = W
		o = 4
		goto b
	}
	av = c3
	goto R
S:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = c6 & -3145729
	be = bd | av
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	bf = bd
	bg = be
	goto T
V:
	c8 = base.B2i32(X != 1048576)
	if X != 1048576 {
		aB = c8
		aC = aw
		x = Y
		goto d
	}
	bh = 0
	bi = 12
	ax = *(*int32)(unsafe.Add(a, uint32(c+bi)))
	c9 = *(*int32)(unsafe.Add(a, uint32(d+bi)))
	if ax != c9 {
		e = bh
		goto a
	}
	bj = c + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if da&32 != 0 {
		goto aE
	}
	Z = bj
aF:
	bk = d + 16
	if Y&8192 != 0 {
		goto aG
	}
	bl = bk
aH:
	if uint32(Z+ax) <= uint32(Z) {
		goto aI
	}
	ay = bl
	az = Z
	bm = ax
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if aa != ab {
		goto aK
	}
aL:
	aA = 1
	bp = bm - aA
	if bp != 0 {
		ay = ay + aA
		az = az + aA
		bm = bp
		goto aJ
	}
	e = 6
	goto a
aE:
	db = *(*int32)(unsafe.Add(a, uint32(bj)))
	Z = db
	goto aF
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dc
	goto aH
aI:
	e = 6
	goto a
aK:
	if uint32((aa-91)&255) < 230 {
		goto aM
	}
	bn = aa | 32
aN:
	if uint32((ab-91)&255) < 230 {
		goto aO
	}
	bo = ab | 32
aP:
	if bn != bo {
		e = bh
		goto a
	}
	goto aL
aM:
	bn = aa
	goto aN
aO:
	bo = ab
	goto aP
W:
	ac = u + 12
	y = 6
	goto X
Y:
	bq = 1
	m.StepsLeft = b - 1
	df = Fn9718(m, bq, ac, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bq {
		i = c
		j = d
		k = ac
		l = y
		n = x
		o = 5
		goto b
	}
	h = df
	goto Z
aa:
	ad = c
	goto ab
ac:
	br = 1
	m.StepsLeft = b - 1
	dj = Fn9718(m, br, ad, d)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == br {
		i = ad
		j = d
		k = h
		l = y
		n = x
		o = 6
		goto b
	}
	f = dj
	goto ad
ae:
	if f == h {
		e = y
		goto a
	}
	q = 0
	if f == q {
		e = q
		goto a
	}
	if f&3 != 0 {
		e = q
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if dm&31 != 5 {
		e = q
		goto a
	}
	bs = 12
	aD = *(*int32)(unsafe.Add(a, uint32(h+bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(f+bs)))
	dn = base.B2i32(aD != bt)
	if aD != bt {
		e = q
		goto a
	}
	ae = aD
	af = q
	aE = dn
	goto af
ag:
	m.StepsLeft = b - 1
	dp = Fn9616(m, h, f)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = f
		j = ae
		k = h
		l = af
		n = aE
		o = 7
		goto b
	}
	bu = dp
	goto ah
ai:
	if bu == 0 {
		e = af
		goto a
	}
	bv = h + 16
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ds&32 != 0 {
		goto aQ
	}
	aF = bv
aR:
	bw = f + 16
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if du&32 != 0 {
		goto aS
	}
	aG = bw
aT:
	if aG == aF {
		e = 6
		goto a
	}
	if ae != 0 {
		goto aU
	}
aV:
	bA = 0
aW:
	if bA != 0 {
		goto aX
	}
	bB = 6
aY:
	bC = bB
	goto aj
aQ:
	dt = *(*int32)(unsafe.Add(a, uint32(bv)))
	aF = dt
	goto aR
aS:
	dv = *(*int32)(unsafe.Add(a, uint32(bw)))
	aG = dv
	goto aT
aU:
	aH = aF
	aI = aG
	bx = ae
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	by = dw - dx
	if by != 0 {
		bA = by
		goto aW
	}
	aJ = 1
	bz = bx - aJ
	if bz != 0 {
		aH = aH + aJ
		aI = aI + aJ
		bx = bz
		goto aZ
	}
	goto aV
aX:
	bB = 0
	goto aY
ak:
	m.G0 = u + 16
	m.StepsLeft = b
	return e
}
func Fn9825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bW, bX, bY, bZ, b0, d, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, e, I, z, ac, aZ, aC, aD, a0, T, J, j, k, cd int32
	var ce, cf, cg, ch, ci, cj, h, ck, cl, a1, cm, ad, A, cn, a2, a3 int32
	var co, cp, U, cq, aE, cr, a4, cs, ct, cu, K, cv, B, cw, cx, cy int32
	var cz, a5, cA, cB, aF, cC, a6, cD, aG, cE, cF, a7, L, cG, cH, a8 int32
	var cI, cJ, a9, ba, aH, cK, cL, l, cM, cN, cO, bb, cP, bc, bd, cQ int32
	var cR, ae, aI, be, C, f, aJ, c, af, cS, cT, bf, bg, ag, ah, cU int32
	var bh, cV, cW, bi, cX, bj, ai, cY, bk, bl, cZ, c0, aK, bm, aj, V int32
	var W, c1, bn, c2, c3, aL, ak, X, c4, c5, c6, c7, c8, c9, aM, da int32
	var db, dc, al, aN, aO, dd, de, df, dg, dh, di, dj, dk, bo, dl, dm int32
	var bp, dn, do, dp, dq, dr, ds, dt, aP, du, dv, dw, bq, dx, aQ, dy int32
	var br, bs, dz, bt, Y, D, E, F, dA, am, dB, an, bu, G, aR, dC int32
	var bv, dD, dE, dF, dG, dH, bw, dI, dJ, ao, bx, dK, dL, dM, dN, dO int32
	var dP, dQ, by, dR, dS, aS, dT, bz, dU, dV, bA, dW, dX, dY, dZ, d0 int32
	var d1, d2, bB, d3, d4, d5, bC, d6, H, d7, ap, d8, bD, bE, N, O int32
	var P, Q, bF, R, n, bG, d9, ea, aT, eb, aU, ec, ed, bH, bI, bJ int32
	var ee, ef, aV, bK, eg, aq, Z, eh, ei, ej, ar, ek, el, aa, ab, em int32
	var en, eo, aW, ep, bL, aX, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var eq, as, at, S, au, av, aw, ax, ay, az, er, aA, es, et, eu, aB int32
	var ev, ew, aY, ex, o, p, q, r, s, t, u, v, w, x, y, ey int32
	var ez, eA, eB, eC, eD, g, eE, eF, eG int32
	i = 0
	bW = m.G1
	if bW == 2 {
		goto m
	}
	e = l0
	I = l1
	z = l2
	ac = l3
	aZ = i
	aC = i
	aD = i
	a0 = i
	T = i
	J = i
	j = i
	k = i
n:
	cd = m.G1
	if cd == 2 {
		goto o
	}
	h = i
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	ad = aZ
	A = a0
r:
	cn = m.G1
	a2 = 0
	if base.B2i32(cn == a2)|base.B2i32(h == a2) != 0 {
		goto s
	}
	U = ac
t:
	cq = m.G1
	if cq != 0 {
		goto u
	}
	aE = base.B2i32(0 <= U)
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	C = I
	f = U
	aJ = aE
	c = aC
	af = aD
x:
	cS = m.G1
	if cS == 0 {
		goto y
	}
	ag = aJ
	ah = af
z:
	cU = m.G1
	if ah != 0 {
		goto A
	}
	bh = 1
B:
	if bh != 0 {
		goto C
	}
	ai = ag
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	aj = ai
	V = ah
	W = T
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	ak = aj
	X = J
H:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	aQ = ak
J:
	dy = m.G1
	if dy == 0 {
		goto K
	}
	br = aQ
	bs = X
L:
	dz = m.G1
	if dz != 0 {
		goto M
	}
	bt = f + 1
N:
	Y = bt
	D = V
	E = W
	F = bs
d:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	am = z
P:
	dB = m.G1
	if dB == 0 {
		goto Q
	}
	G = am
	aR = Y
R:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
	H = aR
T:
	d7 = m.G1
	if d7 != 0 {
		goto U
	}
	ap = base.B2i32(G < 2)
V:
	d8 = m.G1
	if d8 == 0 {
		goto W
	}
	bD = G
	bE = f
	N = E
	O = F
	P = j
	Q = k
X:
	bF = ap
	R = bD
	n = bE
	bG = D
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto Z
	}
	aT = bF
aa:
	eb = m.G1
	if eb == 0 {
		goto ab
	}
	aq = aT
	Z = bG
ac:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(h == 4) != 0 {
		goto ad
	}
	ar = aq
ae:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(h == 5) != 0 {
		goto af
	}
ag:
	aa = ar
	ab = Z
e:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	aW = aa
ai:
	ep = m.G1
	if ep == 0 {
		goto aj
	}
	bM = R
	bN = n
ak:
	bO = aW
	bP = bM
	bQ = bN
	bR = ab
	bS = N
	bT = O
	bU = P
	bV = Q
al:
	eq = m.G1
	if eq == 0 {
		goto am
	}
	as = bO
	at = bP
	S = bQ
	au = H
	av = bR
	aw = bS
	ax = bT
	ay = bU
	az = bV
f:
	er = m.G1
	if er != 0 {
		goto an
	}
	aA = as - S
ao:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 7) != 0 {
		goto ap
	}
	aB = au
aq:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 8) != 0 {
		goto ar
	}
as:
	aY = aB
g:
	ex = m.G1
	if ex == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 48
	b0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = b1
	I = cc
	z = b2
	ac = b3
	aZ = b4
	aC = b5
	aD = b6
	a0 = b7
	T = b8
	J = b9
	j = ca
	k = cb
	goto n
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = y
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 48
	m.StepsLeft = b
	return 0
o:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	h = cj
	goto p
q:
	cl = m.G0
	a1 = cl - 16
	m.G0 = a1
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = cm
	A = a1
	goto r
s:
	a3 = 0
	m.StepsLeft = b - 1
	co = Fn9826(m, I, e, ad, ac, a3)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		o = I
		p = z
		q = ac
		r = ad
		s = aC
		t = aD
		u = T
		v = J
		w = j
		x = k
		y = a3
		goto a
	}
	U = co
	goto t
u:
	aE = ad
	goto v
w:
	if aE == 0 {
		goto au
	}
	a4 = 2
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a4
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	if cs&31 == 5 {
		goto av
	}
	cu = m.G0
	K = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(cu-16)+12)) = K
	cv = *(*int32)(unsafe.Add(a, uint32(K+8)))
	B = cv
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if cw != 0 {
		goto ax
	}
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz&2147418113 == 1717960705 {
		goto az
	}
	a5 = B + 28
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	cB = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if uint32(a5) < uint32(cA+cB<<2) {
		B = a5
		goto aw
	}
b:
	a9 = K + 68
aA:
	ba = 2
	aH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if aH == 0 {
		l = ba
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cK&126976 != 8192 {
		l = ba
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	l = cL
h:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cM&32 != 0 {
		goto aB
	}
	bb = l + 36
	cP = *(*int32)(unsafe.Add(a, uint32(l+28)))
	bc = bb
	bd = bb + cP<<2
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	cR = *(*int32)(unsafe.Add(a, uint32(bc)))
	ae = cQ
	aI = cR
	be = l
aD:
	C = ae
	f = aI
	aJ = ae
	c = be
	af = base.B2i32(aI != ae)
	goto x
au:
	aY = 2
	goto g
av:
	ct = *(*int32)(unsafe.Add(a, uint32(I+12)))
	ae = U + ct
	aI = U
	be = a4
	goto aD
i:
	a9 = L - 8
	goto aA
c:
	cG = *(*int32)(unsafe.Add(a, uint32(K - -64)))
	if cG == L {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	a8 = 5
	if cH&a8 != a8 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L+4)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+1)))
	if cJ&1 == 0 {
		goto i
	}
	goto b
az:
	cF = *(*int32)(unsafe.Add(a, uint32(B+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	if a7 == 0 {
		goto b
	}
	L = a7
	goto c
aE:
	aF = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cC&2 != 0 {
		L = aF
		goto c
	}
	a6 = aF
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(a6-4)))
	aG = cD & -4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cE&2 == 0 {
		a6 = aG
		goto aF
	}
	L = aG
	goto c
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if cx != 0 {
		goto aE
	}
	goto ay
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(l+44)))
	cO = *(*int32)(unsafe.Add(a, uint32(l+48)))
	bc = cN
	bd = cO
	goto aC
y:
	if af != 0 {
		Y = aJ
		D = af
		E = T
		F = J
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = 127
	bg = int32(uint32(cT)>>22) & bf
	ag = bg
	ah = base.B2i32(bg != bf)
	goto z
A:
	bh = cU
	goto B
C:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 1) != 0 {
		goto aG
	}
	bj = ag
aH:
	ai = bj
	goto D
aG:
	m.StepsLeft = b - 1
	cW = Fn4561(m, e)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cX = m.G1
	if cX == bi {
		o = C
		p = z
		q = f
		r = ag
		s = c
		t = ah
		u = T
		v = J
		w = j
		x = k
		y = bi
		goto a
	}
	bj = cW
	goto aH
E:
	bk = 0
	if ai < bk {
		aK = bk
		goto j
	}
	bl = ai & 16777215
	cZ = *(*int32)(unsafe.Add(a, _consts[25]))
	if cZ <= bl {
		aK = 0
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bl<<4)+uint32(_consts[26])))
	aK = c0
j:
	bm = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aj = base.B2i32(bm <= f)
	V = aK
	W = bm
	goto F
G:
	if aj != 0 {
		br = aj
		bs = J
		goto L
	}
	bn = e + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if c2&32 != 0 {
		goto aI
	}
	aL = bn
aJ:
	ak = aL + W
	X = f + aL
	goto H
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	aL = c3
	goto aJ
I:
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	al = X
	aN = ak
	aO = V
aL:
	dd = m.G1
	de = m.G1
	if de == 2 {
		goto aM
	}
	bo = 0
aN:
	if base.B2i32(dd == 0)|base.B2i32(bo == 0) != 0 {
		goto aO
	}
	bp = al
aP:
	dn = m.G1
	if dn == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dx = m.G1
	if dx == 1 {
		o = C
		p = z
		q = f
		r = ak
		s = c
		t = V
		u = W
		v = X
		w = j
		x = k
		y = 2
		goto a
	}
	aQ = bq
	goto J
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	db = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	al = da
	aN = db
	aO = dc
	goto aL
aR:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = al
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bq = 0
	goto k
aM:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bo = dk
	goto aN
aO:
	m.StepsLeft = b - 1
	dl = Fn8907(m, al, aN, aO)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aR
	}
	bp = dl
	goto aP
aQ:
	bq = bp
	goto k
K:
	Y = f + aQ
	D = V
	E = W
	F = X
	goto d
M:
	bt = br
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	am = base.B2i32(c == 2)
	goto P
Q:
	if am != 0 {
		as = C
		at = am
		S = f
		au = Y
		av = D
		aw = E
		ax = F
		ay = j
		az = k
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bu = base.B2i32(an == 1)
	if an == 1 {
		as = C
		at = an
		S = f
		au = bu
		av = D
		aw = E
		ax = F
		ay = j
		az = k
		goto f
	}
	G = an
	aR = bu
	goto R
S:
	bv = 0
	dD = m.G1
	if dD == 2 {
		goto aS
	}
	ao = G
	bx = bv
aT:
	dK = m.G1
	if dK == 2 {
		goto aU
	}
	by = bv
aV:
	dR = m.G1
	if dR == 0 {
		goto aW
	}
	aS = bx
aX:
	dT = m.G1
	bz = 0
	if base.B2i32(dT == bz)|base.B2i32(by == bz) != 0 {
		goto aY
	}
	bA = ao
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d6 = m.G1
	if d6 == 1 {
		o = C
		p = G
		q = f
		r = aR
		s = c
		t = D
		u = E
		v = F
		w = j
		x = k
		y = 3
		goto a
	}
	H = bC
	goto T
aS:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 8
	dH = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bw)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ao = dI
	bx = dJ
	goto aT
a1:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ao
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aS
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	bC = 0
	goto l
aU:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	by = dQ
	goto aV
aW:
	dS = *(*int32)(unsafe.Add(a, _consts[21]))
	aS = dS
	goto aX
aY:
	m.StepsLeft = b - 1
	dU = Fn3964(m, aS, ao)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto a1
	}
	bA = dU
	goto aZ
a0:
	bC = bA
	goto l
U:
	ap = C
	goto V
W:
	if ap != 0 {
		bO = ap
		bP = G
		bQ = f
		bR = D
		bS = E
		bT = F
		bU = j
		bV = k
		goto al
	}
	bD = G - 1
	bE = 40
	N = c + 44
	O = c + 36
	P = c + 28
	Q = c + 48
	goto X
Z:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aT = ea & 32
	goto aa
ab:
	if aT == 0 {
		goto a2
	}
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	bH = *(*int32)(unsafe.Add(a, uint32(n+ed-36)))
	bI = 0
	bJ = base.B2i32(bI <= bH)
	if bJ == bI {
		goto a3
	}
	ee = *(*int32)(unsafe.Add(a, uint32(Q)))
	aV = bH
	bK = ee
a4:
	eg = *(*int32)(unsafe.Add(a, uint32(bK+n-36)))
	aq = aV
	Z = eg - aV
	goto ac
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(P)))
	aV = aU
	bK = O + ef<<2
	goto a4
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(n+c)))
	ec = base.B2i32(0 <= aU)
	if 0 <= aU {
		goto a5
	}
	aa = 2
	ab = ec
	goto e
a3:
	aa = 2
	ab = bJ
	goto e
ad:
	m.StepsLeft = b - 1
	ei = Fn9591(m, e, aq, Z)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		o = aq
		p = R
		q = n
		r = H
		s = c
		t = Z
		u = N
		v = O
		w = P
		x = Q
		y = 4
		goto a
	}
	ar = ei
	goto ae
af:
	m.StepsLeft = b - 1
	Fn9571(m, ar, e)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		o = ar
		p = R
		q = n
		r = H
		s = c
		t = Z
		u = N
		v = O
		w = P
		x = Q
		y = 5
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	en = Fn3984(m, H, aa)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		o = aa
		p = R
		q = n
		r = H
		s = c
		t = ab
		u = N
		v = O
		w = P
		x = Q
		y = 6
		goto a
	}
	aW = en
	goto ai
aj:
	bL = n + 4
	aX = R - 1
	if aX != 0 {
		bF = aW
		R = aX
		n = bL
		bG = ab
		goto Y
	}
	bM = aX
	bN = bL
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	aY = H
	goto g
an:
	aA = as
	goto ao
ap:
	m.StepsLeft = b - 1
	et = Fn9591(m, e, S, aA)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		o = aA
		p = at
		q = S
		r = au
		s = c
		t = av
		u = aw
		v = ax
		w = ay
		x = az
		y = 7
		goto a
	}
	aB = et
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn9571(m, aB, e)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		o = aA
		p = at
		q = S
		r = aB
		s = c
		t = av
		u = aw
		v = ax
		w = ay
		x = az
		y = 8
		goto a
	}
	goto as
at:
	m.G0 = A + 16
	m.StepsLeft = b
	return aY
}
func Fn9833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, co, cp, cq, cr, cs, e, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, f, c, y, t, aJ, S, u, aK, be, I, bf, q, cF int32
	var cG, cH, cI, cJ, cK, cL, g, cM, cN, bg, cO, T, z, cP, bh, U int32
	var V, cQ, bi, bj, W, aL, cR, bk, aM, cS, bl, cT, cU, X, cV, bm int32
	var bn, bo, cW, cX, aN, cY, cZ, c0, bp, Y, Z, aa, c1, c2, bq, c3 int32
	var aO, c4, c5, br, bs, v, aP, A, c6, c7, bt, J, K, c8, B, c9 int32
	var da, db, ab, dc, ac, dd, bu, aQ, L, bv, aR, C, de, d, r, df int32
	var dg, dh, w, di, ad, dj, ae, dk, bw, bx, dl, by, dm, dn, do, dp int32
	var dq, bz, dr, ds, af, bA, dt, du, dv, dw, dx, dy, dz, bB, dA, dB int32
	var ag, dC, bC, aS, dD, dE, E, dF, bD, dG, bE, dH, dI, dJ, dK, dL int32
	var dM, bF, dN, dO, dP, bG, dQ, bH, bI, s, dR, ah, dS, x, dT, aT int32
	var dU, dV, dW, dX, dY, ai, dZ, d0, d1, d2, aU, aj, bJ, bK, d3, d4 int32
	var d5, d6, d7, d8, d9, bL, ea, eb, aV, aW, ak, ec, bM, ed, ee, bN int32
	var ef, eg, bO, eh, ei, ej, ek, el, em, al, en, eo, ep, bP, eq, am int32
	var er, es, bQ, N, et, aX, eu, ev, ew, ex, ey, an, ez, eA, eB, eC int32
	var aY, ao, bR, bS, eD, eE, eF, eG, eH, eI, eJ, bT, eK, eL, aZ, a0 int32
	var ap, eM, bU, eN, eO, bV, eP, eQ, bW, eR, eS, eT, eU, eV, eW, aq int32
	var eX, eY, eZ, bX, e0, ar, e1, bY, bZ, O, b0, e2, b1, b2, as, at int32
	var e3, a1, e4, e5, e6, e7, e8, au, e9, fa, fb, fc, a2, av, b3, b4 int32
	var fd, fe, ff, fg, fh, fi, fj, b5, fk, fl, a3, a4, aw, fm, b6, fn int32
	var fo, b7, fp, fq, b8, fr, fs, ft, fu, fv, fw, ax, fx, fy, fz, b9 int32
	var fA, ay, fB, ca, cb, F, G, H, fC, cc, cd, ce, az, P, Q, fD int32
	var aA, fE, fF, fG, aB, fH, cf, aC, aD, R, aE, aF, fI, cg, aG, a5 int32
	var a6, a7, a8, fJ, ch, a9, ba, bb, bc, fK, fL, fM, aH, aI, fN, fO int32
	var fP, ci, cj, ck, cl, cm, cn, fQ, fR, fS, bd, fT, fU, fV, i, j int32
	var k, l, n, o, p, fW, fX, fY, fZ, f0, f1, h, f2, f3, f4 int32
	D = 0
	co = m.G1
	if co == 2 {
		goto k
	}
	f = l0
	c = l1
	y = l2
	t = l3
	aJ = l4
	S = l5
	u = l6
	aK = D
	be = D
	I = D
	bf = D
	q = D
l:
	cF = m.G1
	if cF == 2 {
		goto m
	}
	g = D
n:
	cM = m.G1
	if cM == 0 {
		goto o
	}
	T = be
	z = bf
p:
	cP = m.G1
	if cP == 0 {
		goto q
	}
	U = aK
	V = T
r:
	cQ = m.G1
	if cQ == 0 {
		goto s
	}
	W = U
	aL = V
t:
	cR = m.G1
	if W != 0 {
		goto u
	}
	bk = 1
v:
	aM = 0
	cS = m.G1
	if base.B2i32(cS == aM)|base.B2i32(g == aM) != 0 {
		goto w
	}
	bl = aM
x:
	if bl != 0 {
		goto y
	}
	X = aL
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	Y = W
	Z = X
	aa = I
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	aO = Y
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	bs = Z
F:
	v = aO
	aP = bs
	A = aa
G:
	c6 = m.G1
	if c6 == 0 {
		goto H
	}
	J = f
	K = aP
I:
	c8 = m.G1
	if c8 == 0 {
		goto J
	}
	B = K
K:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	ab = v
M:
	dc = m.G1
	if dc != 0 {
		goto N
	}
	ac = base.B2i32(ab == 0)
O:
	dd = m.G1
	if dd == 0 {
		goto P
	}
	bu = ac
Q:
	aQ = bu
	L = ab
	bv = B
	aR = A
	C = q
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto S
	}
	d = aQ
	r = bv
T:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
	w = L
V:
	di = m.G1
	if di != 0 {
		goto W
	}
	ad = base.B2i32(uint32(w) < 256)
X:
	dj = m.G1
	if dj == 0 {
		goto Y
	}
	ae = ad
Z:
	dk = m.G1
	if dk|ae == 0 {
		goto aa
	}
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	bH = ae
ac:
	bI = w
	s = bH
ad:
	dR = m.G1
	if dR != 0 {
		goto ae
	}
	ah = base.B2i32(S == 0)
af:
	dS = m.G1
	if dS == 0 {
		goto ag
	}
	x = ah
ah:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
	am = C
aj:
	er = m.G1
	if er == 0 {
		goto ak
	}
	N = am
al:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 6) != 0 {
		goto am
	}
	ar = s
an:
	e1 = m.G1
	if e1 == 0 {
		goto ao
	}
	bZ = x
	O = ar
	b0 = N
ap:
	e2 = m.G1
	if e2 == 0 {
		goto aq
	}
	as = bZ
	at = b0
ar:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	ay = O
at:
	fB = m.G1
	if fB == 0 {
		goto au
	}
	cb = ay
av:
	F = as
	G = cb
	H = at
b:
	fC = m.G1
	if fC == 0 {
		goto aw
	}
	ce = F
ax:
	az = ce
	P = G
	Q = H
d:
	fD = m.G1
	if fD != 0 {
		goto ay
	}
	aA = d
az:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 8) != 0 {
		goto aA
	}
	aB = az
aB:
	fH = m.G1
	if aB != 0 {
		goto aC
	}
	cf = 1
aD:
	if cf == 0 {
		aQ = d
		L = aB
		bv = aA
		aR = P
		C = Q
		goto R
	}
	aC = d
	aD = aB
	R = aA
	aE = P
	aF = Q
c:
	fI = m.G1
	if fI != 0 {
		goto aE
	}
	cg = y - R
aF:
	aG = cg
	a5 = aD
	a6 = R
	a7 = aE
	a8 = aF
e:
	fJ = m.G1
	if fJ == 0 {
		goto aG
	}
	ch = aG
	a9 = a5
	ba = a6
	bb = a7
	bc = a8
aH:
	fK = m.G1
	if fK == 0 {
		goto aI
	}
	aH = ch
	aI = c
aJ:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 9) != 0 {
		goto aK
	}
aL:
	fP = m.G1
	if fP == 0 {
		goto aM
	}
	ci = aH
	cj = aI
	ck = a9
	cl = ba
	cm = bb
	cn = bc
aN:
	fQ = m.G1
	if fQ == 0 {
		goto aO
	}
	bd = ci
aP:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 10) != 0 {
		goto aQ
	}
aR:
	fV = m.G1
	if fV == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 48
	cs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ct
	c = cE
	y = cu
	t = cv
	aJ = cw
	S = cx
	u = cy
	aK = cz
	be = cA
	I = cB
	bf = cC
	q = cD
	goto l
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = p
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = o
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 48
	m.StepsLeft = b
	return 0
m:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	g = cL
	goto n
o:
	cN = m.G0
	bg = cN - 32
	m.G0 = bg
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(t+71))))
	T = cO & 1
	z = bg
	goto p
q:
	if T != 0 {
		ch = f
		a9 = aK
		ba = T
		bb = I
		bc = q
		goto aH
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	U = bh & 3145728
	V = bh
	goto r
s:
	if U != 0 {
		v = U
		aP = V
		A = I
		goto G
	}
	bi = 127
	bj = int32(uint32(V)>>22) & bi
	W = base.B2i32(bj != bi)
	aL = bj
	goto t
u:
	bk = cR
	goto v
w:
	bl = bk
	goto x
y:
	m.StepsLeft = b - 1
	cT = Fn4561(m, f)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		i = f
		j = c
		k = W
		l = aL
		n = I
		o = q
		p = 0
		goto a
	}
	X = cT
	goto z
A:
	bm = f + 16
	bn = 0
	if X < bn {
		aN = bn
		goto f
	}
	bo = X & 16777215
	cW = *(*int32)(unsafe.Add(a, _consts[25]))
	if cW <= bo {
		aN = 0
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bo<<4)+uint32(_consts[26])))
	aN = cX
f:
	cY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cZ&32 != 0 {
		goto aT
	}
	bp = bm
aU:
	Y = bp
	Z = aN
	aa = cY
	goto B
aT:
	c0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bp = c0
	goto aU
C:
	m.StepsLeft = b - 1
	c2 = Fn9492(m, Y, aa, Z)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c3 = m.G1
	if c3 == bq {
		i = f
		j = c
		k = Y
		l = Z
		n = aa
		o = q
		p = bq
		goto a
	}
	aO = c2
	goto D
E:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	br = c5&-3145729 | aO
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	bs = br
	goto F
H:
	c7 = base.B2i32(v == 3145728)
	if v == 3145728 {
		ci = c7
		cj = c
		ck = v
		cl = aP
		cm = A
		cn = q
		goto aN
	}
	bt = 0
	J = bt
	K = base.B2i32(c == bt)
	goto I
J:
	if K != 0 {
		aG = J
		a5 = v
		a6 = K
		a7 = A
		a8 = q
		goto e
	}
	if uint32(y) <= uint32(c) {
		aG = J
		a5 = v
		a6 = K
		a7 = A
		a8 = q
		goto e
	}
	B = y
	goto K
L:
	m.StepsLeft = b - 1
	da = Fn8911(m, t, c, B, B)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		i = J
		j = c
		k = v
		l = B
		n = A
		o = q
		p = 2
		goto a
	}
	ab = da
	goto M
N:
	ac = J
	goto O
P:
	if ac != 0 {
		aC = ac
		aD = ab
		R = B
		aE = A
		aF = q
		goto c
	}
	bu = B
	goto Q
S:
	d = L
	r = aQ
	goto T
U:
	m.StepsLeft = b - 1
	dg = Fn4607(m, L, y, 0, t)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = d
		j = c
		k = L
		l = r
		n = aR
		o = C
		p = 3
		goto a
	}
	w = dg
	goto V
W:
	ad = aR
	goto X
Y:
	if ad != 0 {
		F = w
		G = ad
		H = C
		goto b
	}
	ae = base.B2i32(1073741823 < uint32(w))
	goto Z
aa:
	bw = 1
	bx = w << (uint(bw) % 32)
	bI = bx
	s = bx | bw
	goto ad
ab:
	by = 0
	dm = m.G1
	if dm == 2 {
		goto aV
	}
	af = w
	bA = by
aW:
	dt = m.G1
	if dt == 2 {
		goto aX
	}
	bB = by
aY:
	dA = m.G1
	if dA == 0 {
		goto aZ
	}
	ag = bA
a0:
	dC = m.G1
	bC = 0
	if base.B2i32(dC == bC)|base.B2i32(bB == bC) != 0 {
		goto a1
	}
	E = ag
a2:
	dF = m.G1
	if dF == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		i = d
		j = c
		k = w
		l = r
		n = ae
		o = C
		p = 4
		goto a
	}
	bH = bG
	goto ac
aV:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bz)))
	ds = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	af = dr
	bA = ds
	goto aW
a4:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = af
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ag
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bG = 0
	goto g
aX:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bB = dz
	goto aY
aZ:
	dB = *(*int32)(unsafe.Add(a, _consts[44]))
	ag = dB
	goto a0
a1:
	aS = 1
	m.StepsLeft = b - 1
	dD = Fn4174(m, ag, aS, aS)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == aS {
		goto a4
	}
	E = dD
	goto a2
a3:
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if bD&16384 != 0 {
		goto a5
	}
	dG = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = af
	bE = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = bE
	bG = E
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(E))) = bD&-16744449 | 32768
	bE = af
	goto a6
ae:
	ah = bI
	goto af
ag:
	if ah != 0 {
		bZ = ah
		O = s
		b0 = C
		goto ap
	}
	x = 256
	goto ah
ai:
	aT = 0
	dU = m.G1
	if dU == 2 {
		goto a7
	}
	aU = S
	aj = s
	bJ = aT
	bK = aT
a8:
	d3 = m.G1
	if d3 == 2 {
		goto a9
	}
	bL = aT
ba:
	ea = m.G1
	if ea == 0 {
		goto bb
	}
	aW = bJ
	ak = bK
bc:
	ec = m.G1
	bM = 0
	if base.B2i32(ec == bM)|base.B2i32(bL == bM) != 0 {
		goto bd
	}
	bN = aj
be:
	ef = m.G1
	if ef == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eq = m.G1
	if eq == 1 {
		i = d
		j = c
		k = x
		l = r
		n = s
		o = C
		p = 5
		goto a
	}
	am = bP
	goto aj
a7:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aU = dZ
	aj = d0
	bJ = d2
	bK = d1
	goto a8
bg:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aU
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aW
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	bP = 0
	goto h
a9:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bL = d9
	goto ba
bb:
	eb = m.G0
	aV = eb - 16
	m.G0 = aV
	aW = aV + 12
	ak = aV
	goto bc
bd:
	m.StepsLeft = b - 1
	ed = Fn5973(m, aU, aj, aW)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bg
	}
	bN = ed
	goto be
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.G0 = ak + 16
	if bN != 0 {
		goto bh
	}
	bO = 2
bi:
	bP = bO
	goto h
bh:
	bO = eg
	goto bi
ak:
	es = base.B2i32(am == 2)
	if am == 2 {
		F = x
		G = s
		H = es
		goto b
	}
	bQ = base.B2i32(u == 0)
	if u == 0 {
		az = x
		P = s
		Q = bQ
		goto d
	}
	N = bQ
	goto al
am:
	aX = 0
	eu = m.G1
	if eu == 2 {
		goto bj
	}
	aY = u
	ao = s
	bR = aX
	bS = aX
bk:
	eD = m.G1
	if eD == 2 {
		goto bl
	}
	bT = aX
bm:
	eK = m.G1
	if eK == 0 {
		goto bn
	}
	a0 = bR
	ap = bS
bo:
	eM = m.G1
	bU = 0
	if base.B2i32(eM == bU)|base.B2i32(bT == bU) != 0 {
		goto bp
	}
	bV = ao
bq:
	eP = m.G1
	if eP == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		i = d
		j = c
		k = x
		l = r
		n = s
		o = N
		p = 6
		goto a
	}
	ar = bX
	goto an
bj:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(an)))
	eA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(an)+12))
	aY = ez
	ao = eA
	bR = eC
	bS = eB
	goto bk
bs:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 16
	bX = 0
	goto i
bl:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bT = eJ
	goto bm
bn:
	eL = m.G0
	aZ = eL - 16
	m.G0 = aZ
	a0 = aZ + 12
	ap = aZ
	goto bo
bp:
	m.StepsLeft = b - 1
	eN = Fn5973(m, aY, ao, a0)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bs
	}
	bV = eN
	goto bq
br:
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.G0 = ap + 16
	if bV != 0 {
		goto bt
	}
	bW = 2
bu:
	bX = bW
	goto i
bt:
	bW = eQ
	goto bu
ao:
	bY = base.B2i32(ar != 2)
	if ar != 2 {
		F = x
		G = bY
		H = N
		goto b
	}
	az = x
	P = bY
	Q = N
	goto d
aq:
	b1 = 256
	b2 = base.B2i32(u == 0)
	if u == 0 {
		F = b1
		G = O
		H = b2
		goto b
	}
	as = b1
	at = b2
	goto ar
as:
	a1 = 0
	e4 = m.G1
	if e4 == 2 {
		goto bv
	}
	a2 = u
	av = O
	b3 = a1
	b4 = a1
bw:
	fd = m.G1
	if fd == 2 {
		goto bx
	}
	b5 = a1
by:
	fk = m.G1
	if fk == 0 {
		goto bz
	}
	a4 = b3
	aw = b4
bA:
	fm = m.G1
	b6 = 0
	if base.B2i32(fm == b6)|base.B2i32(b5 == b6) != 0 {
		goto bB
	}
	b7 = av
bC:
	fp = m.G1
	if fp == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fA = m.G1
	if fA == 1 {
		i = d
		j = c
		k = as
		l = r
		n = O
		o = at
		p = 7
		goto a
	}
	ay = b9
	goto at
bv:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 16
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	fa = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(au)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(au)+12))
	a2 = e9
	av = fa
	b3 = fc
	b4 = fb
	goto bw
bE:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a4
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	b9 = 0
	goto j
bx:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	b5 = fj
	goto by
bz:
	fl = m.G0
	a3 = fl - 16
	m.G0 = a3
	a4 = a3 + 12
	aw = a3
	goto bA
bB:
	m.StepsLeft = b - 1
	fn = Fn5973(m, a2, av, a4)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto bE
	}
	b7 = fn
	goto bC
bD:
	fq = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	m.G0 = aw + 16
	if b7 != 0 {
		goto bF
	}
	b8 = 2
bG:
	b9 = b8
	goto j
bF:
	b8 = fq
	goto bG
au:
	ca = base.B2i32(ay != 2)
	if ay != 2 {
		aC = d
		aD = as
		R = r
		aE = ca
		aF = at
		goto c
	}
	cb = ca
	goto av
aw:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+F))))
	cd = base.B2i32(cc == 0)
	if cc == 0 {
		aC = d
		aD = cd
		R = r
		aE = G
		aF = H
		goto c
	}
	ce = cd
	goto ax
ay:
	aA = r
	goto az
aA:
	m.StepsLeft = b - 1
	fF = Fn8911(m, t, c, d, y)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = d
		j = c
		k = az
		l = aA
		n = P
		o = Q
		p = 8
		goto a
	}
	aB = fF
	goto aB
aC:
	cf = fH
	goto aD
aE:
	cg = aC
	goto aF
aG:
	m.G0 = z + 32
	m.StepsLeft = b
	return aG
aI:
	fL = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fL
	fM = *(*int32)(unsafe.Add(a, _consts[46]))
	aH = fM
	aI = z + 16
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5036(m, aH, 25205214, aI)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		i = aH
		j = aI
		k = a9
		l = ba
		n = bb
		o = bc
		p = 9
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fR = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = fR
	fS = *(*int32)(unsafe.Add(a, _consts[46]))
	bd = fS
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5036(m, bd, 25202676, z)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		i = bd
		j = cj
		k = ck
		l = cl
		n = cm
		o = cn
		p = 10
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c2, c3, c4, c5, c6, u, c7, c8, c9, da, db, dc, dd, de, df int32
	var c, d, e, bS, v, C, an, f, bT, dg, dh, di, dj, dk, dl, dm int32
	var i, dn, do, a3, bU, dp, a4, bV, dq, dr, av, ao, ds, dt, ap, aw int32
	var bW, bX, a5, ax, du, bY, dv, dw, a6, dx, bZ, a7, dy, dz, Q, dA int32
	var dB, b0, a8, dC, b1, ay, dD, a9, b2, dE, b3, R, b4, dF, dG, ba int32
	var dH, S, D, b5, dI, F, b6, b7, b8, aq, w, x, az, dJ, b9, dK int32
	var ca, dL, dM, dN, dO, dP, bb, dQ, dR, dS, bc, aA, cb, dT, aB, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, cc, cd, d2, d3, aC, d4, ce, d5, cf int32
	var bd, d6, d7, d8, d9, ea, eb, be, ec, ed, ee, cg, ch, ef, T, eg int32
	var eh, bf, ci, bg, cj, ck, bh, aD, ei, ej, ek, g, el, aE, em, cl int32
	var aF, aG, aH, cm, U, cn, en, bi, eo, ep, co, aI, V, eq, bj, bk int32
	var er, es, aJ, et, cp, bl, cq, cr, cs, G, H, I, J, K, eu, ev int32
	var ct, ew, bm, aK, ex, ey, ez, j, y, W, X, z, L, N, eA, aL int32
	var eB, eC, eD, eE, eF, aM, eG, eH, eI, eJ, h, cu, bn, ar, eK, eL int32
	var eM, eN, eO, eP, eQ, aN, eR, aO, eS, eT, cv, aP, aQ, eU, cw, eV int32
	var eW, A, eX, aR, eY, eZ, cx, aS, aT, e0, e1, cy, e2, cz, e3, e4 int32
	var cA, cB, cC, cD, cE, e5, cF, cG, cH, cI, e6, e7, bo, e8, e9, fa int32
	var bp, bq, br, bs, bt, fb, fc, fd, fe, ff, fg, aU, fh, fi, fj, cJ int32
	var fk, Y, fl, aV, fm, cK, as, at, cL, cM, fn, fo, fp, aW, au, fq int32
	var fr, fs, ft, cN, aX, cO, cP, cQ, cR, bu, bv, bw, bx, fu, aY, fv int32
	var by, fw, fx, cS, Z, aa, ab, O, ac, ad, ae, af, fy, P, ag, ah int32
	var ai, aj, ak, al, am, fz, bz, fA, fB, fC, fD, fE, bA, fF, fG, fH int32
	var aZ, bB, bC, fI, fJ, fK, fL, fM, fN, fO, bD, fP, cT, fQ, fR, bE int32
	var fS, cU, fT, fU, cV, cW, fV, fW, fX, fY, fZ, f0, bF, f1, f2, f3 int32
	var f4, f5, a0, bG, bH, a1, bI, bJ, bK, bL, f6, cX, f7, f8, f9, ga int32
	var gb, bM, gc, gd, ge, a2, bN, bO, gf, gg, gh, gi, gj, gk, gl, bP int32
	var gm, cY, gn, gp, bQ, gq, cZ, gr, gs, c0, c1, gt, gu, gv, gw, gx int32
	var gy, bR, gz, gA, gB, gC, gD, k, l, n, o, p, q, r, s, t int32
	var gE, gF, gG, gH, gI, gJ, B, gK, gL, gM int32
	_ = fr
	E = 0
	c2 = m.G1
	if c2 == 2 {
		goto o
	}
	c = l0
	d = l1
	e = l2
	bS = E
	v = E
	C = E
	an = E
	f = E
	bT = E
p:
	dg = m.G1
	if dg == 2 {
		goto q
	}
	i = E
r:
	dn = m.G1
	if dn == 0 {
		goto s
	}
	av = bS
	ao = bT
t:
	ds = m.G1
	if ds == 0 {
		goto u
	}
	a5 = av
	ax = an
v:
	du = m.G1
	bY = 0
	if base.B2i32(du == bY)|base.B2i32(i == bY) != 0 {
		goto w
	}
	a6 = a5
x:
	dx = m.G1
	if dx == 0 {
		Z = c
		aa = d
		ab = e
		O = a6
		ac = v
		ad = C
		ae = ax
		af = f
		goto b
	}
	bZ = a6
	a7 = ax
y:
	dy = m.G1
	if dy == 0 {
		goto z
	}
	aq = bZ
	w = v
	x = C
	az = a7
A:
	dJ = m.G1
	if aq != 0 {
		goto B
	}
	b9 = 1
C:
	if b9 == 0 {
		j = c
		y = e
		W = aq
		X = w
		z = x
		L = az
		N = f
		goto c
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	T = aq
E:
	eg = m.G1
	if eg == 0 {
		goto F
	}
	bh = T
	aD = az
G:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	g = bh
I:
	el = m.G1
	if el != 0 {
		goto J
	}
	aE = base.B2i32(c == 0)
K:
	em = m.G1
	if em == 0 {
		goto L
	}
	cl = w
	aF = aD
	aG = f
M:
	aH = c
	cm = aE
	U = cl
	cn = x
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = m.G1
	if en == 0 {
		goto O
	}
	aI = cm
	V = cn
P:
	eq = m.G1
	if eq == 0 {
		goto Q
	}
	bk = aI
R:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
T:
	aJ = bk
g:
	et = m.G1
	if et == 0 {
		goto U
	}
	cq = aH
	cr = U
V:
	cs = cq
	G = aJ
	H = cr
	I = V
	J = aF
	K = aG
W:
	eu = m.G1
	if eu == 0 {
		goto X
	}
	aK = cs
Y:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
aa:
	ez = m.G1
	if ez == 0 {
		Z = aK
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	j = aK
	y = G
	W = g
	X = H
	z = I
	L = J
	N = K
c:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
	Y = X
ac:
	fl = m.G1
	if fl == 0 {
		goto ad
	}
	aV = W
ae:
	fm = m.G1
	if fm == 0 {
		goto af
	}
	cK = aV
ag:
	as = d
	at = cK
	cL = L
	cM = N
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = m.G1
	if fn == 0 {
		goto ai
	}
	aW = cL
	au = cM
aj:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(i == 6) != 0 {
		goto ak
	}
al:
	ft = m.G1
	if ft == 0 {
		goto am
	}
	cP = as
	cQ = at
	cR = aW
an:
	bu = cP
	bv = cQ
	bw = cR
	bx = au
ao:
	fu = m.G1
	if fu != 0 {
		goto ap
	}
	aY = ao + 12
aq:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(i == 7) != 0 {
		goto ar
	}
	cS = bv
as:
	Z = aY
	aa = bu
	ab = y
	O = cS
	ac = Y
	ad = z
	ae = bw
	af = bx
b:
	fy = m.G1
	if fy == 0 {
		goto at
	}
	P = Z
	ag = aa
	ah = ab
	ai = O
	aj = ac
	ak = ad
	al = ae
	am = af
d:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(i == 8) != 0 {
		goto au
	}
av:
	f5 = m.G1
	if f5 == 0 {
		goto aw
	}
	a0 = P
	bG = ag
	bH = ah
	a1 = ai
	bI = aj
	bJ = ak
	bK = al
	bL = am
h:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(i == 9) != 0 {
		goto ax
	}
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 36
	c6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	da = *(*int32)(unsafe.Add(a, uint32(u)+16))
	db = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+28))
	de = *(*int32)(unsafe.Add(a, uint32(u)+32))
	df = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = c7
	d = df
	e = c8
	bS = c9
	v = dc
	C = db
	an = da
	f = dd
	bT = de
	goto p
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = t
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = ao
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 36
	m.StepsLeft = b
	return 0
q:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	i = dm
	goto r
s:
	do = m.G0
	a3 = 16
	bU = do - a3
	m.G0 = bU
	dp = m.G0
	a4 = dp - a3
	m.G0 = a4
	m.StepsLeft = b - 1
	bV = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = bV
	dq = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	m.StepsLeft = b - 1
	dr = Fn10780(m, dq)
	a = m.M
	b = m.StepsLeft
	m.G0 = a4 + a3
	av = base.B2i32(dr == 0)
	ao = bU
	goto t
u:
	if av != 0 {
		bZ = av
		a7 = an
		goto y
	}
	dt = base.B2i32(1 < c)
	if 1 < c {
		P = c
		ag = d
		ah = e
		ai = dt
		aj = v
		ak = C
		al = an
		am = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap == 0 {
		P = c
		ag = d
		ah = e
		ai = ap
		aj = v
		ak = C
		al = an
		am = f
		goto d
	}
	aw = ap & 3
	if aw != 0 {
		P = c
		ag = d
		ah = e
		ai = ap
		aj = v
		ak = C
		al = aw
		am = f
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ap)))
	bX = base.B2i32(bW&31 != 8)
	if bW&31 != 8 {
		P = c
		ag = d
		ah = e
		ai = bX
		aj = v
		ak = C
		al = aw
		am = f
		goto d
	}
	a5 = bX
	ax = aw
	goto v
w:
	m.StepsLeft = b - 1
	dv = Fn7611(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = c
		l = d
		n = e
		o = a5
		p = v
		q = C
		r = ax
		s = f
		t = 0
		goto a
	}
	a6 = dv
	goto x
z:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	if dz&32 == 0 {
		goto aA
	}
	a9 = e
aB:
	b2 = 2
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+2)))
	if dE&1 != 0 {
		goto aC
	}
	b3 = 96
aD:
	R = *(*int32)(unsafe.Add(a, uint32(b3+a9)))
	if R == 2 {
		S = R
		D = b2
		goto e
	}
	b4 = R + 20
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if dF&1 == 0 {
		goto aE
	}
	ba = b4
aF:
	if ba == 0 {
		S = R
		D = b2
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = R
	D = dH
e:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if b5&8192 != 0 {
		goto aG
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D+12)))
	F = dI
aH:
	if c < 0 {
		a0 = c
		bG = d
		bH = e
		a1 = F
		bI = S
		bJ = D
		bK = a7
		bL = f
		goto h
	}
	b6 = base.B2i32(F == -1)
	if b6 == 0 {
		goto aI
	}
	b8 = b6
aJ:
	aq = base.B2i32(c != F)
	w = S
	x = D
	az = b8
	goto A
aA:
	Q = e
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if dA&8223 != 8194 {
		goto aL
	}
	if Q == 0 {
		goto aM
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if dB&8220 != 0 {
		goto aN
	}
	b1 = Q
aO:
	ay = b1
aP:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ay+94))))
	if dD&32 == 0 {
		Q = ay
		goto aK
	}
	a9 = ay
	goto aB
aL:
	S = v
	D = 2
	goto e
aM:
	ay = 0
	goto aP
aN:
	b0 = Q
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b0+20)))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if dC&8220 != 0 {
		b0 = a8
		goto aQ
	}
	b1 = a8
	goto aO
aC:
	b3 = 104
	goto aD
aE:
	dG = *(*int32)(unsafe.Add(a, uint32(b4)))
	ba = dG
	goto aF
aG:
	F = int32(uint32(b5)>>15) & 127
	goto aH
aI:
	b7 = base.B2i32(F < c)
	if F < c {
		a0 = c
		bG = d
		bH = e
		a1 = F
		bI = S
		bJ = D
		bK = b7
		bL = f
		goto h
	}
	b8 = b7
	goto aJ
B:
	b9 = dJ
	goto C
D:
	ca = 0
	dL = m.G1
	if dL == 2 {
		goto aR
	}
	bc = e
	aA = 3281
	cb = ca
aS:
	dT = m.G1
	if dT != 0 {
		goto aT
	}
	aB = 0
aU:
	dU = m.G1
	dV = m.G1
	if dV == 2 {
		goto aV
	}
	cc = ca
aW:
	if base.B2i32(dU == 0)|base.B2i32(cc == 0) != 0 {
		goto aX
	}
	aC = aA
aY:
	d4 = m.G1
	if d4 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ch = 1
	ef = m.G1
	if ef == ch {
		k = c
		l = d
		n = e
		o = aq
		p = w
		q = x
		r = az
		s = f
		t = ch
		goto a
	}
	T = cg
	goto E
a0:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = cd
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bc
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = aB
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	cg = 0
	goto i
aR:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	dR = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bc = dQ
	aA = dR
	cb = dS
	goto aS
aT:
	aB = cb
	goto aU
aV:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	cc = d1
	goto aW
aX:
	cd = 0
	m.StepsLeft = b - 1
	d2 = Fn10825(m, bc, aA, cd)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto a0
	}
	aC = d2
	goto aY
aZ:
	if aC == 0 {
		bd = aB
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if ce == 0 {
		bd = aB
		goto j
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if d5&15 != 7 {
		goto a1
	}
	cf = 0
a2:
	bd = cf
j:
	cg = bd
	goto i
a1:
	cf = aC
	goto a2
F:
	eh = base.B2i32(T == 0)
	if T == 0 {
		j = c
		y = e
		W = T
		X = w
		z = x
		L = eh
		N = f
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(T+8)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = base.B2i32(ci&15 != 1)
	if ci&15 != 1 {
		j = c
		y = e
		W = bf
		X = w
		z = x
		L = bg
		N = f
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	ck = base.B2i32(cj != 4620)
	if cj != 4620 {
		j = c
		y = e
		W = ck
		X = w
		z = x
		L = bg
		N = f
		goto c
	}
	bh = ck
	aD = bg
	goto G
H:
	m.StepsLeft = b - 1
	ej = Fn7591(m, e)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = c
		l = d
		n = e
		o = bh
		p = w
		q = x
		r = aD
		s = f
		t = 2
		goto a
	}
	g = ej
	goto I
J:
	aE = e
	goto K
L:
	if aE != 0 {
		cs = c
		G = aE
		H = w
		I = x
		J = aD
		K = f
		goto W
	}
	cl = 0
	aF = g + 16
	aG = g + 20
	goto M
O:
	bi = *(*int32)(unsafe.Add(a, uint32(d+U)))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+1)))
	if eo&4064 != 0 {
		goto a3
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aG)))
	co = ep
a4:
	*(*int32)(unsafe.Add(a, uint32(co+U))) = bi
	aI = base.B2i32(bi == 0)
	V = bi
	goto P
a3:
	co = aF
	goto a4
Q:
	if aI != 0 {
		aJ = aI
		goto g
	}
	bj = V & 3
	if bj != 0 {
		aJ = bj
		goto g
	}
	bk = bj
	goto R
S:
	m.StepsLeft = b - 1
	Fn5606(m, g, V)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		k = aH
		l = d
		n = bk
		o = g
		p = U
		q = V
		r = aF
		s = aG
		t = 3
		goto a
	}
	goto T
U:
	cp = U + 4
	bl = aH - 1
	if bl != 0 {
		aH = bl
		cm = aJ
		U = cp
		cn = V
		goto N
	}
	cq = bl
	cr = cp
	goto V
X:
	ev = base.B2i32(g == 0)
	if g == 0 {
		Z = ev
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	ct = g & 3
	if ct != 0 {
		Z = ct
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bm = ew & 8
	if bm != 0 {
		Z = bm
		aa = d
		ab = G
		O = g
		ac = H
		ad = I
		ae = J
		af = K
		goto b
	}
	aK = bm
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10560(m, g)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		k = aK
		l = d
		n = G
		o = g
		p = H
		q = I
		r = J
		s = K
		t = 4
		goto a
	}
	goto aa
ab:
	aL = 0
	eB = m.G1
	if eB == 2 {
		goto a5
	}
	h = j
	cu = aL
	bn = aL
	ar = aL
a6:
	eK = m.G1
	if eK == 2 {
		goto a7
	}
	aN = aL
a8:
	eR = m.G1
	if eR != 0 {
		goto a9
	}
	aO = base.B2i32(h < 0)
ba:
	eS = m.G1
	if eS == 0 {
		goto bb
	}
	aP = aO
	aQ = bn
bc:
	eU = m.G1
	cw = 0
	if base.B2i32(eU == cw)|base.B2i32(aN == cw) != 0 {
		goto bd
	}
	A = aP
be:
	eX = m.G1
	if eX == 0 {
		goto bf
	}
	aR = aQ
bg:
	eY = m.G1
	if eY == 0 {
		goto bh
	}
	aS = aR
	aT = ar
bi:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(aN == 1) != 0 {
		goto bj
	}
	cz = h
bk:
	e3 = m.G1
	if e3 == 0 {
		goto bl
	}
	cB = cz
bm:
	cC = cB
	cD = aS
	cE = aT
bn:
	e5 = m.G1
	if e5 == 0 {
		goto bo
	}
	cF = cC
	cG = A
	cH = cD
	cI = cE
bp:
	e6 = m.G1
	if e6 == 0 {
		goto bq
	}
	bo = cF
br:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aN == 2) != 0 {
		goto bs
	}
bt:
	fa = m.G1
	if fa == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fk = m.G1
	if fk == 1 {
		k = j
		l = d
		n = y
		o = W
		p = X
		q = z
		r = L
		s = N
		t = 5
		goto a
	}
	Y = cJ
	goto ac
a5:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	eH = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	h = eG
	cu = eJ
	bn = eH
	ar = eI
	goto a6
f:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bt
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bs
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	cJ = 0
	goto k
a7:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aN = eQ
	goto a8
a9:
	aO = cu
	goto ba
bb:
	if aO != 0 {
		cF = h
		cG = aO
		cH = bn
		cI = ar
		goto bp
	}
	eT = *(*int32)(unsafe.Add(a, _consts[48]))
	if 4 < uint32(h) {
		goto l
	}
	if uint32(h) <= 2 {
		goto l
	}
	cv = h<<3 + 20
bv:
	aP = eT
	aQ = cv
	goto bc
l:
	cv = 40
	goto bv
bd:
	m.StepsLeft = b - 1
	eV = Fn5602(m, aP, 8, aQ)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bp = h
		bq = aP
		br = aQ
		bs = ar
		bt = 0
		goto f
	}
	A = eV
	goto be
bf:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 2
	aR = base.B2i32(uint32(h) < 5)
	goto bg
bh:
	if aR != 0 {
		cC = h
		cD = aR
		cE = ar
		goto bn
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if eZ&16777216 != 0 {
		goto bw
	}
	cx = 27749744
bx:
	aS = A + 16
	aT = cx
	goto bi
bw:
	cx = 27749632
	goto bx
bj:
	m.StepsLeft = b - 1
	e1 = Fn9367(m, aS, aT, h)
	a = m.M
	b = m.StepsLeft
	cy = 1
	e2 = m.G1
	if e2 == cy {
		bp = h
		bq = A
		br = aS
		bs = aT
		bt = cy
		goto f
	}
	cz = e1
	goto bk
bl:
	e4 = *(*int32)(unsafe.Add(a, uint32(A)))
	cA = e4 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	cB = cA
	goto bm
bo:
	cJ = A
	goto k
bq:
	e7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = e7
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5036(m, bo, 25356703, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		bp = bo
		bq = cG
		br = cH
		bs = cI
		bt = 2
		goto f
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = Y
	aV = base.B2i32(j == 0)
	goto ae
af:
	if aV != 0 {
		bu = d
		bv = aV
		bw = L
		bx = N
		goto ao
	}
	cK = 0
	goto ag
ai:
	m.StepsLeft = b - 1
	fo = Fn3994(m, z, at)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(as)))
	aW = fo
	au = fp
	goto aj
ak:
	m.StepsLeft = b - 1
	fr = Fn5990(m, Y, aW, au)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		k = j
		l = as
		n = y
		o = at
		p = Y
		q = z
		r = aW
		s = au
		t = 6
		goto a
	}
	goto al
am:
	cN = as + 4
	aX = at + 1
	cO = base.B2i32(aX != j)
	if aX != j {
		as = cN
		at = aX
		cL = cO
		cM = au
		goto ah
	}
	cP = cN
	cQ = aX
	cR = cO
	goto an
ap:
	aY = j
	goto aq
ar:
	by = 1
	m.StepsLeft = b - 1
	fw = Fn7612(m, by, aY, y, by)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == by {
		k = aY
		l = bu
		n = y
		o = bv
		p = Y
		q = z
		r = bw
		s = bx
		t = 7
		goto a
	}
	cS = fw
	goto as
at:
	m.G0 = ao + 16
	m.StepsLeft = b
	return O
au:
	bz = 0
	fA = m.G1
	if fA == 2 {
		goto by
	}
	aZ = P
	bB = bz
	bC = bz
bz:
	fI = m.G1
	if fI == 2 {
		goto bA
	}
	bD = bz
bB:
	fP = m.G1
	cT = 0
	if base.B2i32(fP == cT)|base.B2i32(bD == cT) != 0 {
		goto bC
	}
	bE = aZ
bD:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(bD == 1) != 0 {
		goto bE
	}
bF:
	fU = m.G1
	if fU == 0 {
		goto bG
	}
bH:
	f4 = m.G1
	if f4 == 1 {
		k = P
		l = ag
		n = ah
		o = ai
		p = aj
		q = ak
		r = al
		s = am
		t = 8
		goto a
	}
	goto av
by:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 12
	fE = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(bA)))
	fG = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	aZ = fF
	bB = fG
	bC = fH
	goto bz
m:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cW
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cV
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bC
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 12
	goto bH
bA:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bD = fO
	goto bB
bC:
	m.StepsLeft = b - 1
	fQ = Fn10800(m, aZ, bB, bC)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		cV = aZ
		cW = 0
		goto m
	}
	bE = fQ
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5210(m, bE)
	a = m.M
	b = m.StepsLeft
	cU = 1
	fT = m.G1
	if fT == cU {
		cV = bE
		cW = cU
		goto m
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cX = 0
	f7 = m.G1
	if f7 == 2 {
		goto bI
	}
	a2 = a0
	bN = cX
	bO = a1
bJ:
	gf = m.G1
	if gf == 2 {
		goto bK
	}
	bP = cX
bL:
	gm = m.G1
	cY = 0
	if base.B2i32(gm == cY)|base.B2i32(bP == cY) != 0 {
		goto bM
	}
	bQ = a2
bN:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bP == 1) != 0 {
		goto bO
	}
bP:
	gs = m.G1
	if gs == 0 {
		goto bQ
	}
bR:
	gC = m.G1
	if gC == 1 {
		k = a0
		l = bG
		n = bH
		o = a1
		p = bI
		q = bJ
		r = bK
		s = bL
		t = 9
		goto a
	}
	goto ay
bI:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 12
	gb = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(bM)))
	gd = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	a2 = gc
	bN = gd
	bO = ge
	goto bJ
n:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = c1
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = c0
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bO
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 12
	goto bR
bK:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	bP = gl
	goto bL
bM:
	m.StepsLeft = b - 1
	gn = Fn10800(m, a2, bN, bO)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		c0 = a2
		c1 = 0
		goto n
	}
	bQ = gn
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5210(m, bQ)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gr = m.G1
	if gr == cZ {
		c0 = bQ
		c1 = cZ
		goto n
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, dN, dO, dP, dQ, dR, d, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, i, g, j, I, h, bV, bW, aB, w, l, n, o, d4 int32
	var d5, d6, d7, d8, d9, ea, C, eb, ec, bX, ed, c, p, ee, aC, ef int32
	var bY, eg, a1, bZ, a2, aD, eh, b0, aE, ei, ej, ek, el, em, ah, en int32
	var eo, ep, eq, er, J, aF, b1, b2, b3, es, et, eu, ev, ew, ex, ey int32
	var a3, ez, eA, D, b4, ai, aG, aH, eB, b5, eC, eD, aj, eE, a4, eF int32
	var a5, aI, eG, eH, b6, aJ, b7, eI, a6, eJ, eK, a7, eL, b8, b9, ca int32
	var eM, cb, cc, cd, eN, eO, eP, eQ, eR, eS, ak, eT, eU, eV, ce, eW int32
	var a8, eX, a9, cf, aK, E, eY, aL, eZ, aM, e0, aN, cg, ba, e1, ch int32
	var e2, e3, e4, e5, e6, bb, e7, e8, e, ci, e9, fa, fb, fc, fd, fe int32
	var ff, K, fg, bc, fh, fi, cj, ck, bd, fj, cl, fk, fl, cm, fm, fn int32
	var L, fo, fp, cn, fq, fr, fs, ft, fu, fv, fw, fx, fy, co, fz, fA int32
	var cp, fB, al, am, fC, fD, fE, fF, fG, fH, be, fI, fJ, fK, cq, fL int32
	var fM, cr, cs, aO, aP, fN, bf, fO, fP, fQ, fR, fS, ct, fT, fU, cu int32
	var cv, fV, fW, fX, fY, fZ, f0, f1, bg, f2, f3, bh, aQ, q, f4, cw int32
	var f5, f6, bi, f7, bj, f8, bk, f9, cx, ga, gb, cy, cz, gc, gd, ge int32
	var gf, gg, gh, cA, gi, gj, gk, gl, gm, gn, cB, cC, bl, gp, cD, gq int32
	var aR, x, gr, cE, y, r, F, z, A, B, bm, gs, gt, gu, cF, gv int32
	var cG, cH, gw, cI, gx, bn, bo, gy, bp, gz, gA, gB, gC, gD, N, gE int32
	var gF, gG, gH, gI, gJ, bq, br, bs, aS, cJ, cK, gK, gL, gM, gN, gO int32
	var gP, gQ, cL, gR, gS, bt, cM, bu, bv, gT, cN, gU, gV, cO, gW, gX int32
	var gY, gZ, g0, g1, g2, O, g3, g4, g5, cP, g6, aT, g7, cQ, g8, bw int32
	var g9, ha, hb, hc, hd, cR, he, hf, cS, cT, hg, hh, hi, hj, hk, hl int32
	var hm, bx, hn, ho, by, aU, s, hp, cU, hq, hr, bz, hs, bA, ht, bB int32
	var hu, cV, hv, hw, cW, cX, hx, hy, hz, hA, hB, hC, cY, hD, hE, hF int32
	var hG, hH, cZ, c0, c1, hI, bC, c2, hJ, aV, c3, c4, c5, bD, aW, bE int32
	var bF, bG, bH, bI, hK, hL, bJ, bK, c6, hM, bL, c7, hN, hO, c8, c9 int32
	var da, db, dc, dd, de, an, ao, ap, aq, P, ar, as, at, au, hP, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, hQ, hR, bM, hS, hT, hU, Q, R int32
	var S, T, U, V, W, X, Y, Z, hV, hW, hX, hY, hZ, h0, f, h1 int32
	var h2, h3 int32
	var do, h4, h5, aa, t, aX, dp, dq, dr, G, h6, ds, h7, dt, h8, du int64
	var dv, dw, dx, dy, bN, aY, dz, dA, dB, u, bO, ab, h9, dC, ia, dD int64
	var ib, dE, dF, dG, dH, dI, av, aZ, bP, bQ, aw, ax, dJ, dK, ac, ad int64
	var ic, k, id, H, ie, ig, bR, bS, ih, bT, bU, dL, ii, ay, ae, az float64
	var a0, af, aA, dM, ag float64
	v = 0
	do = 0
	dN = m.G1
	if dN == 2 {
		goto r
	}
	i = l0
	g = l1
	j = l2
	I = l3
	h = l4
	bV = v
	bW = v
	aa = do
	t = do
	k = float64(0)
	aB = v
	w = v
	l = v
	n = v
	o = v
s:
	d4 = m.G1
	if d4 == 2 {
		goto t
	}
	C = v
u:
	eb = m.G1
	if eb == 0 {
		goto v
	}
	c = bV
	p = bW
w:
	ee = m.G1
	if ee == 0 {
		goto x
	}
	a2 = I
	aD = aB
y:
	eh = m.G1
	b0 = 0
	if base.B2i32(eh == b0)|base.B2i32(C == b0) != 0 {
		goto z
	}
	a8 = a2
A:
	eX = m.G1
	if eX == 0 {
		goto B
	}
	cf = a8
C:
	aK = cf
	E = aD
f:
	eY = m.G1
	if eY == 0 {
		goto D
	}
	aL = aK
	aX = aa
E:
	eZ = m.G1
	if eZ == 0 {
		goto F
	}
	aM = aL
G:
	e0 = m.G1
	if e0|aM == 0 {
		goto H
	}
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(C == 1) != 0 {
		goto I
	}
	az = k
J:
	fM = m.G1
	if fM != 0 {
		goto K
	}
	if base.F64_le(az, float64(0)) != 0 {
		goto L
	}
	dp = base.I64_trunc_sat_f64_u(base.F64_mul(az, float64(1e+09)))
M:
	cr = base.F64_ge(az, float64(9.223372036854776e+18))
	if cr != 0 {
		goto N
	}
	dq = dp
O:
	cs = cr
	dr = dq
P:
	aO = cs
	aP = p
	a0 = az
	G = dr
g:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(C == 2) != 0 {
		goto Q
	}
	bN = t
R:
	gm = m.G1
	if gm == 0 {
		goto S
	}
	cB = aO
	dA = G
	dB = bN
T:
	cC = cB
	bl = aP
	u = dA
	bO = dB
	af = a0
U:
	gp = m.G1
	if gp == 0 {
		goto V
	}
	aR = cC
	x = w
W:
	gr = m.G1
	if gr == 0 {
		goto X
	}
	y = i
	r = bl
	F = E
	z = l
	A = n
	B = o
Y:
	bm = aR
	ab = bO
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = m.G1
	if gs == 0 {
		goto aa
	}
	bo = bm
ab:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(C == 3) != 0 {
		goto ac
	}
	aT = bo
ad:
	g7 = m.G1
	cQ = 0
	if base.B2i32(g7 == cQ)&B == cQ {
		goto ae
	}
	c1 = aT
	aZ = ab
af:
	hI = m.G1
	if hI == 0 {
		goto ag
	}
	c2 = c1
	bP = aZ
ah:
	hJ = m.G1
	if hJ == 0 {
		goto ai
	}
	c4 = y
	c5 = c2
aj:
	bD = c4
	aW = c5
	bE = r
	bQ = bP
	bF = F
	bG = z
	bH = A
	bI = B
h:
	hK = m.G1
	if hK == 0 {
		goto ak
	}
	da = bD
	db = g
	dc = aW
	dd = bE
	de = bF
al:
	an = da
	ao = db
	ap = dc
	aq = dd
	aw = u
	ax = bQ
	aA = af
	P = de
	ar = x
	as = bG
	at = bH
	au = bI
d:
	hP = m.G1
	if hP == 0 {
		goto am
	}
	df = an
	dg = ao
	dh = ap
	di = aq
	dJ = aw
	dK = ax
	dM = aA
	dj = P
	dk = ar
	dl = as
	dm = at
	dn = au
an:
	hQ = m.G1
	if hQ == 0 {
		goto ao
	}
	bM = df
ap:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(C == 5) != 0 {
		goto aq
	}
ar:
	hU = m.G1
	if hU == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 72
	dR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h4 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	h5 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ic = *(*float64)(unsafe.Add(a, uint32(d)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = dS
	g = d3
	j = dT
	I = dU
	h = dV
	bV = dW
	bW = dX
	aa = h4
	t = h5
	k = ic
	aB = dY
	w = dZ
	l = d0
	n = d1
	o = d2
	goto s
a:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = Z
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = U
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = Y
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 72
	m.StepsLeft = b
	return 0
t:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	C = ea
	goto u
v:
	ec = m.G0
	bX = ec - 48
	m.G0 = bX
	ed = *(*int32)(unsafe.Add(a, uint32(j+20)))
	c = bX
	p = ed
	goto w
x:
	if p != 0 {
		aK = I
		E = aB
		goto f
	}
	if I&-3 != 0 {
		df = i
		dg = g
		dh = I
		di = p
		dJ = aa
		dK = t
		dM = k
		dj = aB
		dk = w
		dl = l
		dm = n
		dn = o
		goto an
	}
	aC = 2
	if h == 1 {
		an = i
		ao = g
		ap = I
		aq = p
		aw = aa
		ax = t
		aA = k
		P = aC
		ar = w
		as = l
		at = n
		au = o
		goto d
	}
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	bY = ef & 32
	if bY == 0 {
		goto at
	}
	bZ = bY
au:
	a2 = bZ
	aD = aC
	goto y
at:
	eg = base.B2i32(h == 0)
	if h == 0 {
		aK = eg
		E = aC
		goto f
	}
	a1 = h & 3
	if a1 != 0 {
		aK = a1
		E = aC
		goto f
	}
	bZ = a1
	goto au
z:
	aE = 0
	ei = m.G1
	if ei == 2 {
		goto av
	}
	J = 1
	aF = h
	b1 = aE
	b2 = aE
	b3 = aE
aw:
	es = m.G1
	if es == 2 {
		goto ax
	}
	a3 = aE
ay:
	ez = m.G1
	if ez == 0 {
		goto az
	}
	ai = b1
	aG = b2
	aH = b3
aA:
	eB = m.G1
	b5 = 0
	if base.B2i32(eB == b5)|base.B2i32(a3 == b5) != 0 {
		goto aB
	}
	aj = aG
aC:
	eE = m.G1
	if eE != 0 {
		goto aD
	}
	a4 = base.B2i32(aj == 0)
aE:
	eF = m.G1
	if eF == 0 {
		goto aF
	}
	b7 = aj
aG:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(a3 == 1) != 0 {
		goto aH
	}
	a7 = J
aI:
	eL = m.G1
	if eL != 0 {
		goto aJ
	}
	if a7&-3 != 0 {
		goto aK
	}
	b8 = 0
aL:
	b9 = b8
aM:
	ca = b9
aN:
	eM = m.G1
	if eM == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eW = m.G1
	if eW == 1 {
		Q = i
		R = g
		S = a2
		T = p
		ac = aa
		ad = t
		ag = k
		U = aD
		V = w
		W = l
		X = n
		Y = o
		Z = 0
		goto a
	}
	a8 = ce
	goto A
av:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 20
	em = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	eo = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	er = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	J = en
	aF = er
	b1 = eo
	b2 = ep
	b3 = eq
	goto aw
j:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = cd
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cc
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	ce = 0
	goto i
ax:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	a3 = ey
	goto ay
az:
	eA = m.G0
	D = eA - 32
	m.G0 = D
	b4 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = b4
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 303130
	ai = D
	aG = b4
	aH = D + 8
	goto aA
aB:
	m.StepsLeft = b - 1
	eC = Fn10833(m, aG, J, 140, aH)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		cb = aG
		cc = aH
		cd = 0
		goto j
	}
	aj = eC
	goto aC
aD:
	a4 = aH
	goto aE
aF:
	if a4 != 0 {
		aJ = aj
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if a5 == 0 {
		aJ = a5
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if eG&15 != 1 {
		aJ = aI
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	if eH != 3678 {
		aJ = aI
		goto e
	}
	if J == aF {
		goto aP
	}
	b6 = 0
aQ:
	ca = b6
	goto aN
e:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aF
	b7 = aJ
	goto aG
aP:
	b6 = 6
	goto aQ
aH:
	a6 = 1
	m.StepsLeft = b - 1
	eJ = Fn10834(m, J, 140, a6, ai)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == a6 {
		cb = b7
		cc = a4
		cd = a6
		goto j
	}
	a7 = eJ
	goto aI
aJ:
	b9 = a7
	goto aM
aK:
	b8 = 6
	goto aL
aO:
	m.G0 = ai + 32
	ce = ca
	goto i
B:
	a9 = a8 & -3
	if a9 != 0 {
		an = i
		ao = g
		ap = a9
		aq = p
		aw = aa
		ax = t
		aA = k
		P = aD
		ar = w
		as = l
		at = n
		au = o
		goto d
	}
	cf = a9
	goto C
D:
	aL = base.B2i32(h == 2)
	aX = 0
	goto E
F:
	if aL != 0 {
		cC = aL
		bl = p
		u = aX
		bO = t
		af = k
		goto U
	}
	aM = base.B2i32(h&1 == 0)
	goto G
H:
	aN = h >> 1
	cg = 0
	ba = base.B2i32(cg < aN)
	if ba == cg {
		aO = aN
		aP = ba
		a0 = k
		G = 0
		goto g
	}
	aO = aN
	aP = ba
	a0 = k
	G = base.I64_extend_i32_u(aN) * 1000000000
	goto g
I:
	ch = 0
	e2 = m.G1
	if e2 == 2 {
		goto aR
	}
	e = h
	ci = ch
	H = float64(0)
aS:
	e9 = m.G1
	if e9 == 2 {
		goto aT
	}
	K = ch
aU:
	fg = m.G1
	if fg != 0 {
		goto aV
	}
	bc = base.B2i32(e == 0)
aW:
	fh = m.G1
	if fh == 0 {
		goto aX
	}
	bd = bc
aY:
	fj = m.G1
	cl = 0
	if base.B2i32(fj == cl)|base.B2i32(K == cl) != 0 {
		goto aZ
	}
a0:
	fl = m.G1
	if fl == 0 {
		goto a1
	}
	cm = bd
a2:
	fm = m.G1
	if fm == 0 {
		goto a3
	}
	L = cm
a4:
	fo = m.G1
	if fo == 0 {
		goto a5
	}
a6:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(K == 1) != 0 {
		goto a7
	}
	bR = H
a8:
	fr = m.G1
	if fr == 0 {
		goto a9
	}
	bS = bR
ba:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(K == 2) != 0 {
		goto bb
	}
	bT = bS
bc:
	fu = m.G1
	if fu == 0 {
		goto bd
	}
	bU = bT
be:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(K == 3) != 0 {
		goto bf
	}
bg:
	fx = m.G1
	if fx == 0 {
		goto bh
	}
	dL = bU
bi:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(K == 4) != 0 {
		goto bj
	}
	cp = e
bk:
	fB = m.G1
	if fB == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cq = 1
	fL = m.G1
	if fL == cq {
		Q = i
		R = g
		S = aM
		T = p
		ac = aX
		ad = t
		ag = k
		U = E
		V = w
		W = l
		X = n
		Y = o
		Z = cq
		goto a
	}
	az = ae
	goto J
aR:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 16
	e6 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	id = *(*float64)(unsafe.Add(a, uint32(bb)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	e = e7
	ci = e8
	H = id
	goto aS
c:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = am
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(be))) = e
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = al
	*(*float64)(unsafe.Add(a, uint32(be)+8)) = ay
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	ae = float64(0)
	goto b
aT:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	K = ff
	goto aU
aV:
	bc = ci
	goto aW
aX:
	if bc == 0 {
		goto bm
	}
bn:
	cj = 0
	ck = base.B2i32(e&1 == cj)
	if ck == cj {
		goto bo
	}
	bd = ck
	goto aY
bm:
	fi = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cm = fi
		goto a2
	}
	goto bn
bo:
	ae = base.F64_convert_i32_s(e >> 1)
	goto b
aZ:
	m.StepsLeft = b - 1
	Fn5098(m, e, 25187701)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		al = bd
		ay = H
		am = 0
		goto c
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	L = fn&31 - 4
	goto a4
a5:
	switch L {
	case 0:
		goto bp
	case 1:
		bU = H
		goto be
	default:
		dL = H
		goto bi
	case 6:
	case 11:
		bS = H
		goto ba
	}
	goto a6
bp:
	ie = *(*float64)(unsafe.Add(a, uint32(e+12)))
	ae = ie
	goto b
a7:
	m.StepsLeft = b - 1
	ig = Fn4233(m, e)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fq = m.G1
	if fq == cn {
		al = L
		ay = H
		am = cn
		goto c
	}
	bR = ig
	goto a8
a9:
	ae = bR
	goto b
bb:
	m.StepsLeft = b - 1
	ih = Fn7645(m, e)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		al = L
		ay = bS
		am = 2
		goto c
	}
	bT = ih
	goto bc
bd:
	ae = bT
	goto b
bf:
	m.StepsLeft = b - 1
	Fn5098(m, e, 25187701)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		al = L
		ay = bU
		am = 3
		goto c
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	co = 4
	m.StepsLeft = b - 1
	fz = Fn7622(m, e, co, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		al = L
		ay = dL
		am = co
		goto c
	}
	cp = fz
	goto bk
bl:
	ii = *(*float64)(unsafe.Add(a, uint32(cp+12)))
	ae = ii
	goto b
K:
	cs = aM
	dr = aX
	goto P
L:
	dp = 0
	goto M
N:
	dq = -1
	goto O
Q:
	bf = 0
	fO = m.G1
	if fO == 2 {
		goto bq
	}
	cu = bf
	cv = bf
br:
	fV = m.G1
	if fV == 2 {
		goto bs
	}
	bg = bf
bt:
	f2 = m.G1
	if f2 == 0 {
		goto bu
	}
	aQ = cu
	q = cv
bv:
	f4 = m.G1
	cw = 0
	if base.B2i32(f4 == cw)|base.B2i32(bg == cw) != 0 {
		goto bw
	}
	bi = aQ
bx:
	f7 = m.G1
	if f7 != 0 {
		goto by
	}
	bj = base.B2i32(bi == 0)
bz:
	f8 = m.G1
	if f8 == 0 {
		goto bA
	}
	bk = bj
bB:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(bg == 1) != 0 {
		goto bC
	}
k:
	gb = m.G1
	if gb == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gl = m.G1
	if gl == 1 {
		Q = i
		R = g
		S = aO
		T = aP
		ac = G
		ad = t
		ag = a0
		U = E
		V = w
		W = l
		X = n
		Y = o
		Z = 2
		goto a
	}
	bN = dy
	goto R
bq:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(ct)))
	fU = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = fU
	cv = fT
	goto br
m:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = cz
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = q
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cy
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 8
	dy = 0
	goto l
bs:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	bg = f1
	goto bt
bu:
	f3 = m.G0
	bh = f3 - 32
	m.G0 = bh
	aQ = bh + 16
	q = bh
	goto bv
bw:
	m.StepsLeft = b - 1
	f5 = Fn12431(m, 28445840, aQ)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		cy = aQ
		cz = 0
		goto m
	}
	bi = f5
	goto bx
by:
	bj = bi
	goto bz
bA:
	if bj != 0 {
		goto k
	}
	bk = q + 16
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn10316(m, bk)
	a = m.M
	b = m.StepsLeft
	cx = 1
	ga = m.G1
	if ga == cx {
		cy = bk
		cz = cx
		goto m
	}
	goto k
bD:
	h6 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	ds = 0
	m.StepsLeft = b - 1
	Fn12714(m, q, h6, ds, 1000000000, ds)
	a = m.M
	b = m.StepsLeft
	h7 = int64(*(*int32)(unsafe.Add(a, uint32(q)+24)))
	dt = *(*int64)(unsafe.Add(a, uint32(q)))
	h8 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + 32
	du = h7 + dt
	dv = -1
	if uint64(du) < uint64(dt) {
		goto bE
	}
	dw = du
bF:
	if h8 != 0 {
		goto bG
	}
	dx = dw
bH:
	dy = dx
	goto l
bE:
	dw = dv
	goto bF
bG:
	dx = dv
	goto bH
S:
	aY = G + bN
	gn = base.B2i32(uint64(aY) < uint64(G))
	if uint64(aY) < uint64(G) {
		goto bI
	}
	dz = aY
bJ:
	cB = gn
	dA = dz
	dB = aY
	goto T
bI:
	dz = -1
	goto bJ
V:
	cD = j + 20
	gq = *(*int32)(unsafe.Add(a, uint32(cD)))
	aR = gq
	x = cD
	goto W
X:
	if aR != 0 {
		bD = i
		aW = aR
		bE = bl
		bQ = bO
		bF = E
		bG = l
		bH = n
		bI = o
		goto h
	}
	cE = 2
	y = j + 4
	r = c + 12
	F = cE
	z = i + 28
	A = i + 24
	B = base.B2i32(h == cE)
	goto Y
aa:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if gt&2 != 0 {
		an = y
		ao = g
		ap = bm
		aq = r
		aw = u
		ax = ab
		aA = af
		P = F
		ar = x
		as = z
		at = A
		au = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	gu = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gu
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[50]))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cH
	*(*int32)(unsafe.Add(a, uint32(cG))) = r
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	gw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cI = gw + 32
	gx = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = gx + 1
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cG
	if int32(uint32(gv)>>3)&1 != 0 {
		goto bK
	}
	bn = cF
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	bo = bn
	goto ab
bK:
	bn = cH
	goto bL
ac:
	bp = 0
	gz = m.G1
	if gz == 2 {
		goto bM
	}
	bq = 4681
	br = c
	bs = 4682
	aS = c
	cJ = bp
	cK = bp
bN:
	gK = m.G1
	if gK == 2 {
		goto bO
	}
	cL = bp
bP:
	gR = m.G1
	if gR == 0 {
		goto bQ
	}
	bu = cJ
	bv = cK
bR:
	gT = m.G1
	cN = 0
	if base.B2i32(gT == cN)|base.B2i32(cL == cN) != 0 {
		goto bS
	}
	cO = aS
bT:
	gW = m.G1
	if gW == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g6 = m.G1
	if g6 == 1 {
		Q = y
		R = g
		S = bo
		T = r
		ac = u
		ad = ab
		ag = af
		U = F
		V = x
		W = z
		X = A
		Y = B
		Z = 3
		goto a
	}
	aT = cP
	goto ad
bM:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 24
	gD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(N)))
	gF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bq = gE
	br = gF
	bs = gG
	aS = gH
	cJ = gJ
	cK = gI
	goto bN
bV:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bu
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	cP = 0
	goto n
bO:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cL = gQ
	goto bP
bQ:
	gS = m.G0
	bt = gS - 16
	m.G0 = bt
	m.StepsLeft = b - 1
	cM = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = cM
	bu = cM
	bv = bt
	goto bR
bS:
	m.StepsLeft = b - 1
	gU = Fn5253(m, bu, bq, br, bs, aS)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto bV
	}
	cO = gU
	goto bT
bU:
	m.G0 = bv + 16
	cP = cO
	goto n
ae:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(C == 4) != 0 {
		goto bW
	}
	av = ab
bX:
	hH = m.G1
	if hH == 0 {
		goto bY
	}
	c0 = aT
bZ:
	c1 = c0
	aZ = av
	goto af
bW:
	bw = 0
	g9 = m.G1
	if g9 == 2 {
		goto b0
	}
	cS = bw
	cT = bw
b1:
	hg = m.G1
	if hg == 2 {
		goto b2
	}
	bx = bw
b3:
	hn = m.G1
	if hn == 0 {
		goto b4
	}
	aU = cS
	s = cT
b5:
	hp = m.G1
	cU = 0
	if base.B2i32(hp == cU)|base.B2i32(bx == cU) != 0 {
		goto b6
	}
	bz = aU
b7:
	hs = m.G1
	if hs != 0 {
		goto b8
	}
	bA = base.B2i32(bz == 0)
b9:
	ht = m.G1
	if ht == 0 {
		goto ca
	}
	bB = bA
cb:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bx == 1) != 0 {
		goto cc
	}
o:
	hw = m.G1
	if hw == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hG = m.G1
	if hG == 1 {
		Q = y
		R = g
		S = aT
		T = r
		ac = u
		ad = ab
		ag = af
		U = F
		V = x
		W = z
		X = A
		Y = B
		Z = 4
		goto a
	}
	av = dI
	goto bX
b0:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 8
	hd = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(cR)))
	hf = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	cS = hf
	cT = he
	goto b1
q:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = cX
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = s
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = cW
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 8
	dI = 0
	goto p
b2:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	bx = hm
	goto b3
b4:
	ho = m.G0
	by = ho - 32
	m.G0 = by
	aU = by + 16
	s = by
	goto b5
b6:
	m.StepsLeft = b - 1
	hq = Fn12431(m, 28445840, aU)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		cW = aU
		cX = 0
		goto q
	}
	bz = hq
	goto b7
b8:
	bA = bz
	goto b9
ca:
	if bA != 0 {
		goto o
	}
	bB = s + 16
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn10316(m, bB)
	a = m.M
	b = m.StepsLeft
	cV = 1
	hv = m.G1
	if hv == cV {
		cW = bB
		cX = cV
		goto q
	}
	goto o
cd:
	h9 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	dC = 0
	m.StepsLeft = b - 1
	Fn12714(m, s, h9, dC, 1000000000, dC)
	a = m.M
	b = m.StepsLeft
	ia = int64(*(*int32)(unsafe.Add(a, uint32(s)+24)))
	dD = *(*int64)(unsafe.Add(a, uint32(s)))
	ib = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + 32
	dE = ia + dD
	dF = -1
	if uint64(dE) < uint64(dD) {
		goto ce
	}
	dG = dE
cf:
	if ib != 0 {
		goto cg
	}
	dH = dG
ch:
	dI = dH
	goto p
ce:
	dG = dF
	goto cf
cg:
	dH = dF
	goto ch
bY:
	cZ = base.B2i32(uint64(u) <= uint64(av))
	if uint64(u) <= uint64(av) {
		c2 = cZ
		bP = av
		goto ah
	}
	c0 = cZ
	goto bZ
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if bC == 0 {
		bm = bC
		ab = aZ
		goto Z
	}
	bD = y
	aW = bC
	bE = r
	bQ = aZ
	bF = F
	bG = z
	bH = A
	bI = B
	goto h
ai:
	aV = *(*int32)(unsafe.Add(a, uint32(j+20)))
	c3 = base.B2i32(aV == 0)
	if aV == 0 {
		an = c3
		ao = g
		ap = aV
		aq = r
		aw = u
		ax = bP
		aA = af
		P = F
		ar = x
		as = z
		at = A
		au = B
		goto d
	}
	c4 = c3
	c5 = aV
	goto aj
ak:
	hL = *(*int32)(unsafe.Add(a, uint32(j+28)))
	bJ = j + 24
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	c6 = hL + bK<<2
	hM = *(*int32)(unsafe.Add(a, uint32(c6)))
	bL = aW - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto ci
	}
	c8 = c6
	c9 = 0
cj:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c9
	da = c8
	db = bJ
	dc = bL
	dd = bK
	de = hM
	goto al
ci:
	c7 = bK + 1
	hN = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hO = base.I32_rem_s(c7, hN)
	c8 = c7
	c9 = hO
	goto cj
am:
	m.G0 = c + 48
	m.StepsLeft = b
	return P
ao:
	hR = *(*int32)(unsafe.Add(a, _consts[51]))
	bM = hR
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5036(m, bM, 25166263, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		Q = bM
		R = dg
		S = dh
		T = di
		ac = dJ
		ad = dK
		ag = dM
		U = dj
		V = dk
		W = dl
		X = dm
		Y = dn
		Z = 5
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10437(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aU, aV, aW, aX, aY, y, aZ, a0, a1, a2, c, aj, ak, al, a3 int32
	var a4, a5, a6, a7, a8, a9, d, ba, bb, am, an, k, q, o, bc, p int32
	var ao, ap, bd, aq, ar, e, R, be, as, z, bf, at, au, av, A, bg int32
	var aw, ax, bh, bi, S, bj, l, B, bk, C, bl, T, bm, bn, D, bo int32
	var ay, bp, bq, az, U, E, br, bs, aA, f, aB, bt, r, bu, aC, F int32
	var bv, aD, aE, aF, G, bw, bx, by, V, bz, n, s, bA, bB, aG, bC int32
	var bD, H, bE, bF, bG, aH, W, I, bH, aI, aJ, aK, X, bI, aL, t int32
	var J, bJ, aM, bK, bL, bM, aN, aO, bN, aP, Y, Z, bO, bP, K, bQ int32
	var bR, bS, aQ, aa, ab, bT, bU, L, bV, bW, bX, aR, ac, ad, bY, bZ int32
	var N, b0, b1, b2, aS, ae, af, b3, b4, O, b5, b6, b7, aT, ag, ah int32
	var b8, b9, P, ca, cb, cc, u, v, w, cd, ce, ai, cf, cg, ch, g int32
	var h, i, j, ci, cj, ck, cl, cm, cn, Q, co, cp, cq int32
	x = 0
	aU = m.G1
	if aU == 2 {
		goto e
	}
	c = l0
	aj = x
	ak = x
	al = x
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	d = x
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	k = aj
	q = ak
	o = al
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	e = k
	R = q
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	z = R
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	A = z
p:
	bg = m.G1
	aw = 0
	if base.B2i32(bg == aw)|base.B2i32(d == aw) != 0 {
		goto q
	}
	S = e
r:
	bj = m.G1
	if bj == 0 {
		U = A
		E = S >> 1
		goto s
	}
	l = S
	B = A
c:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	C = B
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	D = C
w:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	az = l
y:
	U = D
	E = az
s:
	br = m.G1
	if br == 0 {
		goto z
	}
	aA = E
A:
	f = aA
	aB = U
B:
	bt = m.G1
	if bt != 0 {
		goto C
	}
	r = base.B2i32(f&1 == 0)
D:
	bu = m.G1
	if bu == 0 {
		goto E
	}
	F = r
F:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	G = F
H:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
	V = f
J:
	bz = m.G1
	if bz == 0 {
		W = G
		I = V >> 1
		goto K
	}
	n = V
	s = G
d:
	bA = m.G1
	if bA == 0 {
		goto L
	}
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
	H = s
O:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
	aH = n
Q:
	W = H
	I = aH
K:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	aJ = I
S:
	aK = aJ
	X = W
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	t = c
	J = aK
V:
	bJ = m.G1
	if t != 0 {
		goto W
	}
	aM = 1
X:
	if aM != 0 {
		goto Y
	}
	aO = t
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	aP = aO
	Y = J
	Z = X
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	K = aP
ad:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
af:
	bS = m.G1
	if bS == 0 {
		goto ag
	}
	aQ = K
	aa = Y
	ab = Z
ah:
	bT = m.G1
	if bT == 0 {
		goto ai
	}
	L = aQ
aj:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	aR = L
	ac = aa
	ad = ab
an:
	bY = m.G1
	if bY == 0 {
		goto ao
	}
	N = aR
ap:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(d == 9) != 0 {
		goto aq
	}
ar:
	b2 = m.G1
	if b2 == 0 {
		goto as
	}
	aS = N
	ae = ac
	af = ad
at:
	b3 = m.G1
	if b3 == 0 {
		goto au
	}
	O = aS
av:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(d == 10) != 0 {
		goto aw
	}
ax:
	b7 = m.G1
	if b7 == 0 {
		goto ay
	}
	aT = O
	ag = ae
	ah = af
az:
	b8 = m.G1
	if b8 == 0 {
		goto aA
	}
	P = aT
aB:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 11) != 0 {
		goto aC
	}
aD:
	cc = m.G1
	if cc == 0 {
		goto aE
	}
	u = P
	v = ag
	w = ah
b:
	cd = m.G1
	if cd == 0 {
		goto aF
	}
	ai = u
aG:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 12) != 0 {
		goto aH
	}
aI:
	ch = m.G1
	if ch == 0 {
		goto aJ
	}
	m.StepsLeft = b
	return
e:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aZ
	aj = a2
	ak = a0
	al = a1
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = j
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = o
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	m.StepsLeft = b
	return
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	d = a9
	goto h
i:
	bb = m.G0
	am = bb - 32
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = an
	q = base.B2i32(uint32(int32(uint32(an)>>9)&15-13) <= 4294967283)
	o = am
	goto j
k:
	if q != 0 {
		aP = c
		Y = k
		Z = q
		goto ab
	}
	if k&253952 == 0 {
		aQ = c
		aa = k
		ab = q
		goto ah
	}
	p = int32(uint32(k)>>18) & 31
	if 25 <= uint32(p) {
		aR = c
		ac = k
		ad = p
		goto an
	}
	ao = base.B2i32(p == 24)
	if p == 24 {
		goto aK
	}
	ap = 59
aL:
	if uint32(ap) < uint32(int32(uint32(k)>>23)&63) {
		aS = c
		ae = ao
		af = p
		goto at
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	if p == 24 {
		goto aM
	}
	aq = 60
aN:
	if uint32(aq) < uint32(bd&63) {
		aT = c
		ag = ao
		ah = p
		goto az
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e = ar
	R = base.B2i32(ar&1 == 0)
	goto l
aK:
	ap = 0
	goto aL
aM:
	aq = 0
	goto aN
m:
	if R != 0 {
		z = base.B2i32(e == 0)
		goto n
	}
	as = base.B2i32(0 < e)
	if 0 < e {
		f = e
		aB = as
		goto B
	}
	u = c
	v = e
	w = as
	goto b
o:
	if z != 0 {
		l = e
		B = z
		goto c
	}
	at = e & 2
	if at != 0 {
		l = e
		B = at
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = base.B2i32(au&31 != 10)
	if au&31 != 10 {
		l = e
		B = av
		goto c
	}
	A = av
	goto p
q:
	ax = 1
	m.StepsLeft = b - 1
	bh = Fn4236(m, e, ax)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == ax {
		g = c
		h = e
		i = A
		j = 0
		goto a
	}
	S = bh
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	C = o + 16
	goto u
v:
	T = 1
	m.StepsLeft = b - 1
	bm = Fn10834(m, l, 135, T, C)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == T {
		g = c
		h = l
		i = C
		j = T
		goto a
	}
	D = bm
	goto w
x:
	ay = 1
	m.StepsLeft = b - 1
	bp = Fn4189(m, D, l, ay)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == ay {
		g = c
		h = l
		i = D
		j = 2
		goto a
	}
	az = bp
	goto y
z:
	if E < 0 {
		u = c
		v = E
		w = U
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aA = bs
	goto A
C:
	r = aB
	goto D
E:
	if r != 0 {
		F = base.B2i32(f == 0)
		goto F
	}
	aC = base.B2i32(2000000001 <= f)
	if 2000000001 <= f {
		u = c
		v = aC
		w = r
		goto b
	}
	aK = aC
	X = r
	goto T
G:
	if F != 0 {
		n = f
		s = F
		goto d
	}
	aD = f & 2
	if aD != 0 {
		n = f
		s = aD
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = base.B2i32(aE&31 != 10)
	if aE&31 != 10 {
		n = f
		s = aF
		goto d
	}
	G = aF
	goto H
I:
	m.StepsLeft = b - 1
	bx = Fn4236(m, f, 2000000001)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		g = c
		h = f
		i = G
		j = 3
		goto a
	}
	V = bx
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(o))) = 2000000001
	goto M
N:
	aG = 1
	m.StepsLeft = b - 1
	bC = Fn10834(m, n, 135, aG, o)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == aG {
		g = c
		h = n
		i = s
		j = 4
		goto a
	}
	H = bC
	goto O
P:
	m.StepsLeft = b - 1
	bF = Fn4189(m, H, n, 2000000001)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		g = c
		h = n
		i = H
		j = 5
		goto a
	}
	aH = bF
	goto Q
R:
	aI = base.B2i32(0 <= I)
	if 0 <= I {
		u = c
		v = aI
		w = W
		goto b
	}
	aJ = aI
	goto S
U:
	aL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = base.B2i32(aL == 2)
	J = aL
	goto V
W:
	aM = bJ
	goto X
Y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 6) != 0 {
		goto aO
	}
	aN = t
aP:
	aO = aN
	goto Z
aO:
	m.StepsLeft = b - 1
	bL = Fn10326(m, J)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = t
		h = J
		i = X
		j = 6
		goto a
	}
	aN = bL
	goto aP
aa:
	m.G0 = o + 32
	m.StepsLeft = b
	return
ac:
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	K = bP
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5036(m, K, 25274012, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = K
		h = Y
		i = Z
		j = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	L = bU
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5036(m, L, 25273779, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		g = L
		h = aa
		i = ab
		j = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	N = bZ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5036(m, N, 25273994, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = ac
		i = ad
		j = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = b4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5036(m, O, 25274029, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = O
		h = ae
		i = af
		j = 10
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	P = b9
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5036(m, P, 25274092, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		g = P
		h = ag
		i = ah
		j = 11
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = ce
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5036(m, ai, 25273852, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		g = ai
		h = v
		i = w
		j = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bR, bS, bT, bU, bV, t, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var x, d, S, e, aj, ak, T, U, i, b5, b6, b7, b8, b9, ca, cb int32
	var g, cc, a3, cd, ce, V, al, cf, a4, am, cg, ch, ci, cj, ck, an int32
	var cl, cm, cn, h, a5, a6, co, cp, cq, cr, cs, ct, cu, a7, cv, cw int32
	var a8, ao, F, cx, cy, ap, cz, aq, a9, cA, cB, ar, ba, bb, cC, cD int32
	var as, bc, cE, cF, bd, W, be, at, cG, bf, cH, cI, au, cJ, K, cK int32
	var bg, av, cL, cM, cN, cO, cP, cQ, cR, aw, cS, cT, cU, bh, cV, bi int32
	var y, ax, cW, X, cX, cY, bj, cZ, b, c0, bk, c1, c2, bl, ay, bm int32
	var c3, az, Y, G, u, c4, Z, c5, bn, aa, ab, c6, c7, c8, aA, c9 int32
	var aB, aC, da, bo, db, dc, dd, de, df, L, dg, dh, di, dj, dk, C int32
	var D, aD, aE, bp, dl, dm, dn, do, dp, dq, dr, aF, ds, bq, dt, aG int32
	var br, du, bs, dv, bt, bu, bv, ac, aH, aI, dw, bw, dx, dy, ad, dz int32
	var bx, dA, dB, by, bz, dC, dD, dE, dF, dG, dH, N, dI, dJ, dK, bA int32
	var dL, bB, f, aJ, bC, dM, H, dN, dO, dP, bD, dQ, ae, dR, aK, aL int32
	var dS, dT, af, dU, ag, bE, dV, dW, dX, dY, bF, v, ah, dZ, I, d0 int32
	var aM, d1, aN, aO, O, z, A, d2, d3, d4, d5, d6, bG, B, d7, d8 int32
	var J, bH, aP, d9, bI, bJ, P, Q, R, ea, eb, ec, aQ, ed, bK, aR int32
	var bL, bM, bN, ee, aS, aT, aU, aV, aW, aX, ef, bO, aY, ai, aZ, a0 int32
	var a1, a2, eg, eh, ei, ej, ek, bP, bQ, el, j, k, l, n, o, p int32
	var q, r, s, em, en, eo, ep, eq, er, w, es, et, eu int32
	E = 0
	bR = m.G1
	if bR == 2 {
		goto u
	}
	x = l0
	d = l1
	S = l2
	e = l3
	aj = E
	ak = E
	T = E
	U = E
	i = E
v:
	b5 = m.G1
	if b5 == 2 {
		goto w
	}
	g = E
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	V = S
	al = ak
z:
	cf = m.G1
	a4 = 0
	if base.B2i32(cf == a4)|base.B2i32(g == a4) != 0 {
		goto A
	}
	bi = V
B:
	y = bi
	ax = al
C:
	cW = m.G1
	if cW != 0 {
		goto D
	}
	X = 0
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	b = ax
G:
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	Y = X
	G = T
	u = U
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	Z = Y
K:
	c5 = m.G1
	if c5 == 0 {
		goto L
	}
	aa = Z
	ab = G
M:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	aA = aa
O:
	c9 = m.G1
	if c9 == 0 {
		f = aA
		aJ = ab
		goto h
	}
	aB = aA
	aC = ab
P:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	bB = aB
R:
	f = bB
	aJ = aC
h:
	if f != 0 {
		goto S
	}
	bC = 0
T:
	dM = m.G1
	if dM != 0 {
		goto U
	}
	H = bC
V:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	bD = y
X:
	dQ = m.G1
	if dQ != 0 {
		goto Y
	}
	ae = base.B2i32(e == 0)
Z:
	dR = m.G1
	if dR == 0 {
		goto aa
	}
	aL = ae
ab:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
ad:
	af = aL
i:
	dU = m.G1
	if dU == 0 {
		goto ae
	}
af:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
ah:
	dY = m.G1
	if dY == 0 {
		bQ = 255
		goto ai
	}
	bF = af
	v = f
	ah = H
aj:
	dZ = m.G1
	if dZ != 0 {
		goto ak
	}
	I = d & 524287
al:
	d0 = m.G1
	if d0 == 0 {
		goto am
	}
	O = ah
	z = u
	A = i
an:
	d2 = m.G1
	if d2 == 0 {
		goto ao
	}
ap:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
ar:
	d5 = m.G1
	if d5 == 0 {
		goto as
	}
	bG = O
at:
	B = bG
j:
	d7 = m.G1
	if d7 == 0 {
		goto au
	}
	P = B
	Q = z
	R = A
k:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 8) != 0 {
		goto av
	}
	aQ = e
aw:
	ed = m.G1
	if ed == 0 {
		aY = d
		ai = aQ
		aZ = v
		a0 = P
		a1 = Q
		a2 = R
		goto l
	}
	bK = aQ
	aR = v
	bL = P
	bM = Q
	bN = R
ax:
	ee = m.G1
	if ee == 0 {
		goto ay
	}
az:
	aS = d
	aT = bK
	aU = aR
	aV = bL
	aW = bM
	aX = bN
m:
	ef = m.G1
	if ef != 0 {
		goto aA
	}
	bO = b
aB:
	aY = aS
	ai = bO
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
l:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 9) != 0 {
		goto aC
	}
aD:
	ei = m.G1
	if ei != 0 {
		goto aE
	}
	ej = *(*int32)(unsafe.Add(a, _consts[52]))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+I*20+16))))
	bP = ek - 1
aF:
	bQ = bP
ai:
	el = m.G1
	if el == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 36
	bV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	x = bW
	d = b4
	S = bX
	e = bY
	aj = bZ
	ak = b0
	T = b1
	U = b2
	i = b3
	goto v
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = s
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = r
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 36
	m.StepsLeft = c
	return 0
w:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	g = cb
	goto x
y:
	if S != 0 {
		y = S
		ax = ak
		goto C
	}
	a3 = d & 524287 * 20
	cd = *(*int32)(unsafe.Add(a, _consts[52]))
	ce = *(*int32)(unsafe.Add(a, uint32(a3+cd+4)))
	V = ce
	al = a3
	goto z
A:
	am = 0
	cg = m.G1
	if cg == 2 {
		goto aH
	}
	h = V
	a5 = am
	a6 = am
aI:
	co = m.G1
	if co == 2 {
		goto aJ
	}
	a7 = am
aK:
	cv = m.G1
	if cv == 0 {
		goto aL
	}
	ao = a5
	F = a6
aM:
	cx = m.G1
	if cx == 0 {
		goto aN
	}
	ap = ao
aO:
	cz = m.G1
	if cz == 0 {
		goto aP
	}
	at = ap
aQ:
	cG = m.G1
	bf = 0
	if base.B2i32(cG == bf)|base.B2i32(a7 == bf) != 0 {
		goto aR
	}
	au = h
aS:
	cJ = m.G1
	if cJ == 0 {
		av = au
		goto n
	}
	K = au
d:
	cK = m.G1
	if cK != 0 {
		goto aT
	}
	bg = K<<4 | 15
aU:
	av = bg
n:
	cL = m.G1
	if cL == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cV = m.G1
	if cV == 1 {
		j = d
		k = V
		l = e
		n = aj
		o = al
		p = T
		q = U
		r = i
		s = 0
		goto a
	}
	bi = bh
	goto B
aH:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(an)))
	cm = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	h = cl
	a5 = cn
	a6 = cm
	goto aI
aW:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = h
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = F
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	bh = 0
	goto o
aJ:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a7 = cu
	goto aK
aL:
	cw = m.G0
	a8 = cw - 16
	m.G0 = a8
	ao = base.B2i32(uint32(h) < 175)
	F = a8
	goto aM
aN:
	if ao != 0 {
		av = h
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, _consts[53]))
	ap = base.B2i32(uint32(cy) <= uint32(h))
	goto aO
aP:
	if ap != 0 {
		K = h
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aq
	a9 = aq + 20
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if cA&1 == 0 {
		goto aX
	}
	ar = a9
aY:
	ba = 0
	bb = int32(uint32(h) >> 9)
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(cC) <= uint32(bb) {
		W = ba
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = *(*int32)(unsafe.Add(a, uint32(cD+bb<<2)))
	if as == 0 {
		W = ba
		goto p
	}
	bc = as + 20
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if cE&1 != 0 {
		goto aZ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cF
a0:
	W = bd + h&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 12
	if W == 0 {
		K = h
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	if be == 0 {
		K = h
		goto d
	}
	at = be
	goto aQ
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(a9)))
	ar = cB
	goto aY
aZ:
	bd = bc
	goto a0
aR:
	m.StepsLeft = c - 1
	cH = Fn9936(m, at)
	a = m.M
	c = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aW
	}
	au = cH
	goto aS
aT:
	bg = K
	goto aU
aV:
	m.G0 = F + 16
	bh = av
	goto o
D:
	X = aj
	goto E
F:
	m.StepsLeft = c - 1
	cY = Fn10629(m, x)
	a = m.M
	c = m.StepsLeft
	bj = 1
	cZ = m.G1
	if cZ == bj {
		j = d
		k = y
		l = e
		n = X
		o = ax
		p = T
		q = U
		r = i
		s = bj
		goto a
	}
	b = cY
	goto G
H:
	bk = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[39]))
	if c1 == bk {
		goto a1
	}
	bl = bk
a2:
	if b == 0 {
		az = X
		goto q
	}
	if b&3 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if ay&31 != 26 {
		goto e
	}
	if ay&127002 == 53274 {
		goto e
	}
	if ay&131072 != 0 {
		goto a3
	}
	bm = 1610612736
a4:
	az = bm
q:
	Y = az
	G = bl
	u = base.B2i32(d&67108864 == 0)
	goto I
a1:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	bl = c2 & 1
	goto a2
e:
	c3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	az = c3
	goto q
a3:
	bm = 1879048193
	goto a4
J:
	if u != 0 {
		bF = y
		v = Y
		ah = G
		goto aj
	}
	Z = base.B2i32(Y&67108864 == 0)
	goto K
L:
	if Z != 0 {
		aB = Z
		aC = G
		goto P
	}
	bn = base.B2i32(G == 0)
	if G == 0 {
		f = b
		aJ = bn
		goto h
	}
	aa = b
	ab = bn
	goto M
N:
	m.StepsLeft = c - 1
	c7 = Fn6187(m, aa)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		j = d
		k = y
		l = e
		n = aa
		o = b
		p = ab
		q = u
		r = i
		s = 2
		goto a
	}
	aA = c7
	goto O
Q:
	bo = 0
	db = m.G1
	if db == 2 {
		goto a5
	}
	C = x
	D = b
	aD = d
	aE = 1
	bp = bo
a6:
	dl = m.G1
	if dl == 2 {
		goto a7
	}
	aF = bo
a8:
	ds = m.G1
	if ds == 0 {
		goto a9
	}
	aH = aE
	aI = bp
ba:
	dw = m.G1
	bw = 0
	if base.B2i32(dw == bw)|base.B2i32(aF == bw) != 0 {
		goto bb
	}
	ad = C
bc:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(aF == 1) != 0 {
		goto bd
	}
be:
	dB = m.G1
	if dB == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dL = m.G1
	if dL == 1 {
		j = d
		k = y
		l = e
		n = aB
		o = b
		p = aC
		q = u
		r = i
		s = 3
		goto a
	}
	bB = bA
	goto R
a5:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 20
	df = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	dh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	di = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	C = dg
	D = dk
	aD = dh
	aE = di
	bp = dj
	goto a6
s:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bz
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aI
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	bA = 0
	goto r
a7:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aF = dr
	goto a8
a9:
	bq = 0
	if D != 0 {
		goto bg
	}
	bt = bq
bh:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if bu&256 == 0 {
		ac = bq
		goto f
	}
	bv = 1
	if C == 0 {
		ac = bv
		goto f
	}
	if C&3 != 0 {
		ac = bv
		goto f
	}
	ac = base.B2i32(bu&30 != 2)
f:
	aH = aE + bt
	aI = ac
	goto ba
bg:
	dt = *(*int32)(unsafe.Add(a, _consts[52]))
	if D&3 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if aG&31 != 26 {
		goto g
	}
	if aG&127002 == 53274 {
		goto g
	}
	if aG&131072 != 0 {
		goto bi
	}
	br = 1610612736
bj:
	bs = br
bk:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(dt+bs&524287*20+16))))
	bt = dv
	goto bh
g:
	du = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bs = du
	goto bk
bi:
	br = 1879048193
	goto bj
bb:
	m.StepsLeft = c - 1
	dx = Fn6186(m, C, aD, aH, aI)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		by = C
		bz = 0
		goto s
	}
	ad = dx
	goto bc
bd:
	m.StepsLeft = c - 1
	Fn10653(m, D, 4944, ad, 0)
	a = m.M
	c = m.StepsLeft
	bx = 1
	dA = m.G1
	if dA == bx {
		by = ad
		bz = bx
		goto s
	}
	goto be
bf:
	bA = ad
	goto r
S:
	bC = f + 12
	goto T
U:
	H = aJ
	goto V
W:
	m.StepsLeft = c - 1
	dO = Fn9386(m, H, y, e)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = d
		k = y
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 4
		goto a
	}
	bD = dO
	goto X
Y:
	ae = bD
	goto Z
aa:
	if ae != 0 {
		af = ae
		goto i
	}
	aK = e & 3
	if aK != 0 {
		af = aK
		goto i
	}
	aL = aK
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn5606(m, f, e)
	a = m.M
	c = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		j = d
		k = aL
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 5
		goto a
	}
	goto ad
ae:
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag&31 != 26 {
		goto b
	}
	if ag&127002 == 53274 {
		goto b
	}
	if d&268435456 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag & -131078
t:
	goto af
b:
	bE = f + 8
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dV&1677197312 | d&-1677197313
	goto t
bl:
	*(*int32)(unsafe.Add(a, uint32(f))) = ag | 131072
	goto t
ag:
	m.StepsLeft = c - 1
	Fn10639(m, x, f, b)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		j = d
		k = af
		l = e
		n = f
		o = b
		p = H
		q = u
		r = i
		s = 6
		goto a
	}
	goto ah
ak:
	I = bF
	goto al
am:
	if ah != 0 {
		P = ah
		Q = u
		R = i
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, _consts[52]))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+I*20+16))))
	aN = d1 - 1
	aO = aN & 255
	if uint32(int32(uint32(v)>>19)&127) <= uint32(aO) {
		P = aM
		Q = aN
		R = aO
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aO<<2+b+12))) = e
	O = aM
	z = aN
	A = base.B2i32(e == 0)
	goto an
ao:
	if A != 0 {
		B = O
		goto j
	}
	if e&3 != 0 {
		B = O
		goto j
	}
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn5606(m, b, e)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = d
		k = I
		l = e
		n = v
		o = b
		p = O
		q = z
		r = A
		s = 7
		goto a
	}
	goto ar
as:
	d6 = *(*int32)(unsafe.Add(a, _consts[52]))
	bG = d6
	goto at
au:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(B+v&524287*20+16))))
	if uint32(z&255) < uint32(d8) {
		aY = d
		ai = b
		aZ = v
		a0 = B
		a1 = z
		a2 = A
		goto l
	}
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J&31 != 26 {
		goto c
	}
	bH = base.B2i32(J&127002 == 53274)
	if J&127002 == 53274 {
		goto c
	}
	if d&268435456 == 0 {
		bK = bH
		aR = J
		bL = B
		bM = z
		bN = A
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J | 131072
	aS = d
	aT = bH
	aU = J
	aV = B
	aW = z
	aX = A
	goto m
c:
	aP = b + 8
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	bI = d9 & 1677197312
	bJ = bI | d&-1744306177
	*(*int32)(unsafe.Add(a, uint32(aP))) = bJ
	aS = bJ
	aT = bI
	aU = aP
	aV = B
	aW = z
	aX = A
	goto m
av:
	m.StepsLeft = c - 1
	eb = Fn10671(m, x, b, v, d, e)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		j = d
		k = I
		l = e
		n = v
		o = b
		p = P
		q = Q
		r = R
		s = 8
		goto a
	}
	aQ = eb
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = aR & -131078
	goto az
aA:
	bO = aT
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn10639(m, x, ai, b)
	a = m.M
	c = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		j = aY
		k = I
		l = ai
		n = aZ
		o = b
		p = a0
		q = a1
		r = a2
		s = 9
		goto a
	}
	goto aD
aE:
	bP = b
	goto aF
aG:
	m.StepsLeft = c
	return bQ & 255
}
func Fn10675(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, cH, cI, cJ, cK, cL, E, cM, cN, cO, cP, cQ, cR, e, c, bs int32
	var ac, F, d, cS, cT, cU, cV, cW, cX, cY, h, cZ, N, c0, aN, aO int32
	var ad, aP, c1, bt, aQ, c2, bu, c3, c4, bv, bw, bx, by, bz, r, c5 int32
	var c6, bA, bB, bC, bD, O, aR, s, bE, c7, bF, bG, aS, c8, aT, bH int32
	var aU, P, c9, bI, bJ, ae, da, aV, bK, aW, bL, aX, aY, af, ag, db int32
	var dc, bM, dd, f, de, df, dg, g, dh, bN, aZ, di, dj, dk, Q, dl int32
	var dm, dn, bO, a0, do, dp, dq, ah, dr, a1, ds, dt, du, dv, dw, ai int32
	var dx, dy, dz, dA, q, u, bP, bQ, dB, dC, dD, dE, dF, dG, dH, bR int32
	var dI, a2, dJ, bS, a3, dK, bT, bU, bV, aj, a4, dL, bW, dM, dN, a5 int32
	var dO, dP, dQ, bX, dR, bY, bZ, dS, dT, dU, dV, dW, dX, dY, ak, dZ int32
	var d0, d1, R, d2, i, d3, d4, S, b0, d5, a6, d6, d7, d8, d9, ea int32
	var al, eb, ec, ed, ee, v, w, b1, b2, ef, eg, eh, ei, ej, ek, el int32
	var a7, em, b3, en, a8, b4, eo, b5, ep, b6, b7, b8, am, a9, ba, eq int32
	var b9, er, es, an, et, bb, eu, ev, ca, cb, ew, ex, ey, ez, eA, eB int32
	var ao, eC, eD, eE, cc, eF, ap, eG, aq, eH, eI, eJ, eK, eL, ar, eM int32
	var eN, eO, eP, x, as, cd, ce, eQ, eR, eS, eT, eU, eV, eW, G, eX int32
	var eY, cf, eZ, cg, bc, ch, T, e0, ci, e1, at, e2, au, e3, cj, e4 int32
	var bd, e5, e6, ck, e7, av, e8, e9, fa, fb, be, fc, fd, fe, bf, ff int32
	var fg, fh, U, V, fi, fj, fk, fl, fm, fn, aw, fo, fp, fq, fr, fs int32
	var cl, ft, W, fu, cm, cn, fv, ax, bg, fw, ay, fx, fy, fz, fA, fB int32
	var H, fC, fD, fE, fF, fG, fH, bh, az, bi, co, cp, cq, fI, fJ, fK int32
	var fL, fM, fN, fO, cr, fP, fQ, bj, fR, fS, cs, ct, aA, bk, bl, bm int32
	var bn, fT, cu, cv, fU, fV, cw, fW, fX, fY, fZ, f0, f1, f2, I, f3 int32
	var f4, f5, cx, f6, t, f7, cy, X, Y, f8, f9, ga, aB, gb, gc, gd int32
	var ge, gf, aC, gg, gh, gi, gj, y, aD, cz, cA, gk, gl, gm, gn, gp int32
	var gq, gr, J, gs, gt, cB, gu, cC, bo, cD, Z, gv, cE, gw, aE, gx int32
	var aF, gy, cF, gz, bp, gA, gB, cG, gC, aG, gD, gE, gF, gG, bq, gH int32
	var gI, gJ, br, gK, gL, gM, aa, ab, gN, gO, gP, gQ, gR, gS, aH, gT int32
	var gU, gV, gW, z, A, B, C, D, gX, aI, aJ, aK, aL, aM, gY, gZ int32
	var g0, j, k, l, n, o, p, g1, g2, g3, g4, g5, g6, K, g7, g8 int32
	var g9 int32
	L = 0
	cH = m.G1
	if cH == 2 {
		goto t
	}
	e = l0
	c = l1
	bs = L
	ac = L
	F = L
	d = L
u:
	cS = m.G1
	if cS == 2 {
		goto v
	}
	h = L
w:
	cZ = m.G1
	if cZ != 0 {
		goto x
	}
	N = base.B2i32(e == 0)
y:
	c0 = m.G1
	if c0 == 0 {
		goto z
	}
	ad = N
	aP = ac
A:
	c1 = m.G1
	if ad != 0 {
		goto B
	}
	bt = 1
C:
	aQ = 0
	c2 = m.G1
	if base.B2i32(c2 == aQ)|base.B2i32(h == aQ) != 0 {
		goto D
	}
	bu = aQ
E:
	if bu != 0 {
		goto F
	}
G:
	c4 = m.G1
	if c4 == 0 {
		goto H
	}
	by = ad
	bz = aP
	r = F
I:
	c5 = m.G1
	if c5 == 0 {
		goto J
	}
	af = by
	ag = bz
K:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 1) != 0 {
		goto L
	}
	f = r
M:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
	g = af
O:
	dh = m.G1
	if dh == 0 {
		goto P
	}
	aZ = ag
Q:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	Q = aZ
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	dn = m.G1
	if dn == 0 {
		goto V
	}
	a0 = Q
W:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
	ah = a0
Y:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
	i = ah
aa:
	d3 = m.G1
	d4 = m.G1
	if d4 != 0 {
		goto ab
	}
	S = base.B2i32(i&67108864 == 0)
ac:
	if S != 0 {
		goto ad
	}
	b0 = 1
ae:
	if b0 != 0 {
		goto af
	}
	cl = c
ag:
	ft = m.G1
	if ft == 0 {
		goto ah
	}
	ax = cl
	bg = S
ai:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(h == 9) != 0 {
		goto aj
	}
	t = ax
ak:
	f7 = m.G1
	if f7 == 0 {
		goto al
	}
	X = g
	Y = bg
am:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 10) != 0 {
		goto an
	}
ao:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(h == 11) != 0 {
		goto ap
	}
aq:
	z = t
	A = X
	B = i
	C = f
	D = Y
b:
	gX = m.G1
	if gX == 0 {
		goto ar
	}
	aI = z
	aJ = A
	aK = B
	aL = C
	aM = D
g:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(h == 12) != 0 {
		goto as
	}
at:
	g0 = m.G1
	if g0 == 0 {
		goto au
	}
	m.StepsLeft = b
	return
t:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	cN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e = cM
	c = cR
	bs = cN
	ac = cO
	F = cP
	d = cQ
	goto u
a:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = p
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = o
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 24
	m.StepsLeft = b
	return
v:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	h = cY
	goto w
x:
	N = bs
	goto y
z:
	if N != 0 {
		aI = c
		aJ = N
		aK = ac
		aL = F
		aM = d
		goto g
	}
	if e&3 != 0 {
		aI = c
		aJ = N
		aK = ac
		aL = F
		aM = d
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = aN & 2048
	if aO != 0 {
		aI = c
		aJ = aN
		aK = aO
		aL = F
		aM = d
		goto g
	}
	ad = base.B2i32(aN&16415 != 16389)
	aP = aO
	goto A
B:
	bt = c1
	goto C
D:
	bu = bt
	goto E
F:
	m.StepsLeft = b - 1
	Fn9517(m, e)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		j = c
		k = ad
		l = aP
		n = F
		o = d
		p = 0
		goto a
	}
	goto G
H:
	bv = 0
	bw = base.B2i32(c == bv)
	bx = base.B2i32(c&3 != bv)
	by = bw
	bz = bx
	r = bw | bx
	goto I
J:
	if r == 0 {
		goto av
	}
	bA = base.I32_rotl(c, int32(31))
	bB = base.B2i32(5 < uint32(bA))
	bC = 1
	if bC<<(uint(bA)%32)&43 != 0 {
		goto aw
	}
	bD = bC
ax:
	if bD == 0 {
		ae = bB
		goto f
	}
	O = c&1 | 20
ay:
	aR = base.B2i32(uint32(O) < 4)
	if uint32(O) < 4 {
		z = c
		A = O
		B = aR
		C = r
		D = d
		goto b
	}
	if O == 26 {
		goto az
	}
	if r != 0 {
		ae = aR
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = base.B2i32(P&31 != 26)
	if P&31 != 26 {
		ae = c9
		goto f
	}
	bI = base.B2i32(P&127002 == 53274)
	if P&127002 == 53274 {
		ae = bI
		goto f
	}
	if P&131072 != 0 {
		goto aA
	}
	bJ = 1610612736
aB:
	aV = bI
	bK = bJ
aC:
	aW = bK & 67633151
	if aW != 0 {
		aX = aW
		aY = aV
		goto h
	}
	z = c
	A = aW
	B = aV
	C = r
	D = d
	goto b
h:
	af = aX
	ag = aY
	goto K
aD:
	bL = base.B2i32(s&131072 == 0)
	if s&131072 == 0 {
		z = c
		A = bL
		B = bE
		C = r
		D = d
		goto b
	}
	aX = bL
	aY = bE
	goto h
f:
	da = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aV = ae
	bK = da
	goto aC
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	O = c6 & 31
	goto ay
aw:
	bD = bB
	goto ax
az:
	if r != 0 {
		aS = aR
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = base.B2i32(s&127007 == 53274)
	if s&127007 == 53274 {
		goto aD
	}
	c7 = base.B2i32(s&31 != 26)
	if s&31 != 26 {
		aS = c7
		goto i
	}
	bF = base.B2i32(s&127002 == 53274)
	if s&127002 == 53274 {
		aS = bF
		goto i
	}
	if s&131072 != 0 {
		goto aE
	}
	bG = 1610612736
aF:
	aT = bF
	bH = bG
aG:
	aU = bH & 67633151
	if aU != 0 {
		aX = aU
		aY = aT
		goto h
	}
	z = c
	A = aU
	B = aT
	C = r
	D = d
	goto b
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aT = aS
	bH = c8
	goto aG
aE:
	bG = 1879048193
	goto aF
aA:
	bJ = 1879048193
	goto aB
L:
	m.StepsLeft = b - 1
	dc = Fn9293(m, c)
	a = m.M
	b = m.StepsLeft
	bM = 1
	dd = m.G1
	if dd == bM {
		j = c
		k = af
		l = ag
		n = r
		o = d
		p = bM
		goto a
	}
	f = dc
	goto M
N:
	m.StepsLeft = b - 1
	df = Fn10629(m, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		j = c
		k = af
		l = ag
		n = f
		o = d
		p = 2
		goto a
	}
	g = df
	goto O
P:
	bN = base.B2i32(g == 0)
	if g == 0 {
		z = c
		A = g
		B = bN
		C = f
		D = d
		goto b
	}
	aZ = bN
	goto Q
R:
	m.StepsLeft = b - 1
	dj = Fn10676(m, g)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		j = c
		k = g
		l = aZ
		n = f
		o = d
		p = 3
		goto a
	}
	Q = dj
	goto S
T:
	m.StepsLeft = b - 1
	Fn10631(m, e)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		j = c
		k = g
		l = Q
		n = f
		o = d
		p = 4
		goto a
	}
	goto U
V:
	bO = base.B2i32(Q == 0)
	if Q == 0 {
		z = c
		A = g
		B = bO
		C = f
		D = d
		goto b
	}
	a0 = bO
	goto W
X:
	m.StepsLeft = b - 1
	dp = Fn9293(m, e)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = c
		k = g
		l = a0
		n = f
		o = d
		p = 5
		goto a
	}
	ah = dp
	goto Y
Z:
	a1 = 0
	ds = m.G1
	if ds == 2 {
		goto aH
	}
	q = ah
	u = f
	bP = a1
	bQ = a1
aI:
	dB = m.G1
	if dB == 2 {
		goto aJ
	}
	bR = a1
aK:
	dI = m.G1
	if dI != 0 {
		goto aL
	}
	a2 = q & 67108864
aM:
	dJ = m.G1
	if dJ == 0 {
		goto aN
	}
	a3 = a2
aO:
	dK = m.G1
	if dK == 0 {
		goto aP
	}
	aj = a3
	a4 = bQ
aQ:
	dL = m.G1
	bW = 0
	if base.B2i32(dL == bW)|base.B2i32(bR == bW) != 0 {
		goto aR
	}
	a5 = aj
aS:
	dO = m.G1
	if dO == 0 {
		goto aT
	}
aU:
	dR = m.G1
	if dR == 0 {
		goto aV
	}
	bY = q
aW:
	bZ = bY
aX:
	dS = m.G1
	if dS == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d2 = m.G1
	if d2 == 1 {
		j = c
		k = g
		l = ah
		n = f
		o = d
		p = 6
		goto a
	}
	i = R
	goto aa
aH:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(ai)))
	dy = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	q = dx
	u = dy
	bP = dz
	bQ = dA
	goto aI
aZ:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = q
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = a4
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	R = 0
	goto c
aJ:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bR = dH
	goto aK
aL:
	a2 = bP
	goto aM
aN:
	if a2 != 0 {
		bZ = q
		goto aX
	}
	if u&67108864 == 0 {
		a3 = base.B2i32(u&268435456 == 0)
		goto aO
	}
	if q&268435456 != 0 {
		goto a0
	}
	bS = 67108864
a1:
	R = q&1677197312 | bS
	goto c
a0:
	bS = 335544321
	goto a1
aP:
	if a3 != 0 {
		goto aU
	}
	bT = *(*int32)(unsafe.Add(a, _consts[52]))
	bU = 524287
	bV = 20
	aj = u&bU*bV + bT
	a4 = bT + q&bU*bV
	goto aQ
aR:
	m.StepsLeft = b - 1
	dM = Fn9308(m, a4, aj)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aZ
	}
	a5 = dM
	goto aS
aT:
	if a5 != 0 {
		goto a2
	}
	if q&268435456 != 0 {
		goto a3
	}
	bX = 67108864
a4:
	R = (q|u)&1677197312 | bX
	goto c
a2:
	dP = *(*int32)(unsafe.Add(a, _consts[52]))
	dQ = base.I32_div_s(a5-dP, int32(20))
	R = dQ | q&1677197312
	goto c
a3:
	bX = 335544321
	goto a4
aV:
	bY = q&2079850496 | u&524287
	goto aW
aY:
	R = bZ
	goto c
ab:
	S = d
	goto ac
ad:
	b0 = d3
	goto ae
af:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 7) != 0 {
		goto a5
	}
	ap = c
a6:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 8) != 0 {
		goto a7
	}
a8:
	fs = m.G1
	if fs == 0 {
		goto a9
	}
	cl = ap
	goto ag
a5:
	a6 = 0
	d6 = m.G1
	if d6 == 2 {
		goto ba
	}
	v = e
	w = c
	b1 = a6
	b2 = a6
bb:
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	a7 = a6
bd:
	em = m.G1
	if em == 0 {
		goto be
	}
	a9 = b1
	ba = b2
bf:
	eq = m.G1
	b9 = 0
	if base.B2i32(eq == b9)|base.B2i32(a7 == b9) != 0 {
		goto bg
	}
	an = v
bh:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(a7 == 1) != 0 {
		goto bi
	}
bj:
	ev = m.G1
	if ev == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eF = m.G1
	if eF == 1 {
		j = c
		k = g
		l = i
		n = f
		o = S
		p = 7
		goto a
	}
	ap = cc
	goto a6
ba:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(al)))
	ec = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(al)+4))
	v = eb
	w = ee
	b1 = ec
	b2 = ed
	goto bb
o:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cb
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ca
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ba
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	cc = 0
	goto n
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	a7 = el
	goto bd
be:
	b3 = 0
	if w != 0 {
		goto bl
	}
	b6 = b3
bm:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b7&256 == 0 {
		am = b3
		goto j
	}
	b8 = 1
	if v == 0 {
		am = b8
		goto j
	}
	if v&3 != 0 {
		am = b8
		goto j
	}
	am = base.B2i32(b7&30 != 2)
j:
	a9 = b6
	ba = am
	goto bf
bl:
	en = *(*int32)(unsafe.Add(a, _consts[52]))
	if w&3 != 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a8&31 != 26 {
		goto k
	}
	if a8&127002 == 53274 {
		goto k
	}
	if a8&131072 != 0 {
		goto bn
	}
	b4 = 1610612736
bo:
	b5 = b4
bp:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(en+b5&524287*20+16))))
	b6 = ep
	goto bm
k:
	eo = *(*int32)(unsafe.Add(a, uint32(w+8)))
	b5 = eo
	goto bp
bn:
	b4 = 1879048193
	goto bo
bg:
	m.StepsLeft = b - 1
	er = Fn6186(m, v, 67108864, a9, ba)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ca = v
		cb = 0
		goto o
	}
	an = er
	goto bh
bi:
	bb = 1
	m.StepsLeft = b - 1
	Fn10653(m, w, 4944, an, bb)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bb {
		ca = an
		cb = bb
		goto o
	}
	goto bj
bk:
	cc = an
	goto n
a7:
	aq = 0
	eH = m.G1
	if eH == 2 {
		goto bq
	}
	x = e
	as = ap
	cd = aq
	ce = aq
br:
	eQ = m.G1
	if eQ == 2 {
		goto bs
	}
	G = aq
bt:
	eX = m.G1
	if eX == 0 {
		goto bu
	}
	bc = cd
	ch = aq
	T = ce
bv:
	e0 = m.G1
	if e0 == 0 {
		goto bw
	}
	at = bc
bx:
	e2 = m.G1
	if e2 == 0 {
		goto by
	}
	au = at
bz:
	e3 = m.G1
	cj = 0
	if base.B2i32(e3 == cj)|base.B2i32(G == cj) != 0 {
		goto bA
	}
bB:
	bd = au
bC:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(G == 1) != 0 {
		goto bD
	}
	av = bd
bE:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(G == 2) != 0 {
		goto bF
	}
bG:
	fa = m.G1
	if fa == 0 {
		goto bH
	}
	be = av
bI:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(G == 3) != 0 {
		goto bJ
	}
	bf = be
bK:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(G == 4) != 0 {
		goto bL
	}
l:
	fh = m.G1
	if fh == 0 {
		goto bM
	}
p:
	fr = m.G1
	if fr == 1 {
		j = ap
		k = g
		l = i
		n = f
		o = S
		p = 8
		goto a
	}
	goto a8
bq:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	eN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	x = eM
	as = eN
	cd = eO
	ce = eP
	goto br
d:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = V
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = x
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = T
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 16
	goto p
bs:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	G = eW
	goto bt
bu:
	eY = m.G0
	cf = eY - 16
	m.G0 = cf
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	cg = eZ & 31
	bc = cg
	ch = base.B2i32(12 < uint32(cg))
	T = cf
	goto bv
bw:
	if ch == 0 {
		goto bN
	}
bO:
	e1 = *(*int32)(unsafe.Add(a, _consts[39]))
	at = e1
	goto bx
bN:
	ci = int32(1) << (uint(bc) % 32) & 4622
	if ci != 0 {
		be = ci
		goto bI
	}
	goto bO
by:
	if at != 0 {
		bd = at
		goto bC
	}
	au = T + 12
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn11436(m, au)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		U = au
		V = 0
		goto d
	}
	goto bB
bD:
	m.StepsLeft = b - 1
	e6 = Fn10629(m, x)
	a = m.M
	b = m.StepsLeft
	ck = 1
	e7 = m.G1
	if e7 == ck {
		U = bd
		V = ck
		goto d
	}
	av = e6
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn10639(m, x, as, av)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		U = av
		V = 2
		goto d
	}
	goto bG
bH:
	fb = *(*int32)(unsafe.Add(a, _consts[39]))
	if fb != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11440(m, T+12)
	a = m.M
	b = m.StepsLeft
	goto l
bJ:
	m.StepsLeft = b - 1
	fd = Fn10629(m, x)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		U = be
		V = 3
		goto d
	}
	bf = fd
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn10639(m, x, as, bf)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		U = bf
		V = 4
		goto d
	}
	goto l
bM:
	m.G0 = T + 16
	goto p
a9:
	m.StepsLeft = b
	return
ah:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	fu = *(*int32)(unsafe.Add(a, _consts[52]))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(fu+i&524287*20+16))))
	if cm != 0 {
		ax = int32(uint32(W&256) >> 8)
		bg = cm
		goto ai
	}
	if W&31 != 26 {
		goto q
	}
	if W&127002 == 53274 {
		goto q
	}
	if i&268435456 != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W & -131078
	m.StepsLeft = b
	return
q:
	cn = e + 8
	fv = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = fv&1677197312 | i&-1744306177
	m.StepsLeft = b
	return
bP:
	*(*int32)(unsafe.Add(a, uint32(e))) = W | 131072
	m.StepsLeft = b
	return
aj:
	ay = 0
	fx = m.G1
	if fx == 2 {
		goto bQ
	}
	bh = e
	az = i
	bi = ax
	co = ay
	cp = ay
	cq = ay
bR:
	fI = m.G1
	if fI == 2 {
		goto bS
	}
	cr = ay
bT:
	fP = m.G1
	if fP == 0 {
		goto bU
	}
	aA = az
	bk = bi
	bl = co
	bm = cp
	bn = cq
bV:
	fT = m.G1
	cu = 0
	if base.B2i32(fT == cu)|base.B2i32(cr == cu) != 0 {
		goto bW
	}
	cw = aA
bX:
	fW = m.G1
	if fW == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f6 = m.G1
	if f6 == 1 {
		j = ax
		k = g
		l = i
		n = f
		o = bg
		p = 9
		goto a
	}
	t = cx
	goto ak
bQ:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 24
	fB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(H)))
	fD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(H)+20))
	bh = fC
	az = fD
	bi = fE
	co = fH
	cp = fF
	cq = fG
	goto bR
bZ:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bl
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 24
	cx = 0
	goto r
bS:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cr = fO
	goto bT
bU:
	fQ = m.G0
	bj = fQ - 16
	m.G0 = bj
	fR = *(*int32)(unsafe.Add(a, _consts[52]))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+az&524287*20+17))))
	m.StepsLeft = b - 1
	cs = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = cs
	if bi != 0 {
		goto b0
	}
	ct = 53274
b1:
	aA = az & -1610612737
	bk = ct
	bl = cs
	bm = bj
	bn = fS<<2 + 12
	goto bV
b0:
	ct = 53530
	goto b1
bW:
	cv = 1
	m.StepsLeft = b - 1
	fU = Fn5598(m, bl, bh, bk, aA, cv, bn)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == cv {
		goto bZ
	}
	cw = fU
	goto bX
bY:
	m.G0 = bm + 16
	cx = cw
	goto r
al:
	if t != 0 {
		goto b2
	}
	cy = 0
b3:
	X = g + 12
	Y = cy
	goto am
b2:
	cy = t + 12
	goto b3
an:
	m.StepsLeft = b - 1
	Fn9309(m, t, Y, i, X, f)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		j = t
		k = X
		l = i
		n = f
		o = Y
		p = 10
		goto a
	}
	goto ao
ap:
	aB = 0
	gb = m.G1
	if gb == 2 {
		goto b4
	}
	y = e
	aD = t
	cz = aB
	cA = aB
b5:
	gk = m.G1
	if gk == 2 {
		goto b6
	}
	J = aB
b7:
	gs = m.G1
	if gs == 0 {
		goto b8
	}
	bo = cz
	cD = aB
	Z = cA
b9:
	gv = m.G1
	if gv == 0 {
		goto ca
	}
	aE = bo
cb:
	gx = m.G1
	if gx == 0 {
		goto cc
	}
	aF = aE
cd:
	gy = m.G1
	cF = 0
	if base.B2i32(gy == cF)|base.B2i32(J == cF) != 0 {
		goto ce
	}
cf:
	bp = aF
cg:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(J == 1) != 0 {
		goto ch
	}
	aG = bp
ci:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(J == 2) != 0 {
		goto cj
	}
ck:
	gF = m.G1
	if gF == 0 {
		goto cl
	}
	bq = aG
cm:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(J == 3) != 0 {
		goto cn
	}
	br = bq
co:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(J == 4) != 0 {
		goto cp
	}
m:
	gM = m.G1
	if gM == 0 {
		goto cq
	}
s:
	gW = m.G1
	if gW == 1 {
		j = t
		k = X
		l = i
		n = f
		o = Y
		p = 11
		goto a
	}
	goto aq
b4:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(aC)))
	gh = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	y = gg
	aD = gh
	cz = gi
	cA = gj
	goto b5
e:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = ab
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = y
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = Z
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 16
	goto s
b6:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	J = gr
	goto b7
b8:
	gt = m.G0
	cB = gt - 16
	m.G0 = cB
	gu = *(*int32)(unsafe.Add(a, uint32(y)))
	cC = gu & 31
	bo = cC
	cD = base.B2i32(12 < uint32(cC))
	Z = cB
	goto b9
ca:
	if cD == 0 {
		goto cr
	}
cs:
	gw = *(*int32)(unsafe.Add(a, _consts[39]))
	aE = gw
	goto cb
cr:
	cE = int32(1) << (uint(bo) % 32) & 4622
	if cE != 0 {
		bq = cE
		goto cm
	}
	goto cs
cc:
	if aE != 0 {
		bp = aE
		goto cg
	}
	aF = Z + 12
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn11436(m, aF)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		aa = aF
		ab = 0
		goto e
	}
	goto cf
ch:
	m.StepsLeft = b - 1
	gB = Fn10629(m, y)
	a = m.M
	b = m.StepsLeft
	cG = 1
	gC = m.G1
	if gC == cG {
		aa = bp
		ab = cG
		goto e
	}
	aG = gB
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn10639(m, y, aD, aG)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		aa = aG
		ab = 2
		goto e
	}
	goto ck
cl:
	gG = *(*int32)(unsafe.Add(a, _consts[39]))
	if gG != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11440(m, Z+12)
	a = m.M
	b = m.StepsLeft
	goto m
cn:
	m.StepsLeft = b - 1
	gI = Fn10629(m, y)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		aa = bq
		ab = 3
		goto e
	}
	br = gI
	goto co
cp:
	m.StepsLeft = b - 1
	Fn10639(m, y, aD, br)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aa = br
		ab = 4
		goto e
	}
	goto m
cq:
	m.G0 = Z + 16
	goto s
ar:
	m.StepsLeft = b
	return
as:
	m.StepsLeft = b - 1
	Fn5180(m, e)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		j = aI
		k = aJ
		l = aK
		n = aL
		o = aM
		p = 12
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, de, df, dg, dh, di, r, dj, dk, dl, dm, dn, do, dp, I, J int32
	var c, bG, s, t, bH, dq, dr, ds, dt, du, dv, dw, e, dx, dy, bI int32
	var x, K, dz, aL, dA, bJ, dB, dC, ad, u, dD, y, dE, ae, bK, bL int32
	var aM, aN, dF, bM, aO, dG, dH, dI, dJ, dK, bN, dL, dM, aP, aQ, dN int32
	var dO, dP, dQ, dR, dS, dT, aR, dU, bO, dV, dW, aS, dX, dY, bP, dZ int32
	var z, d0, bQ, bR, d1, d2, d3, d4, d5, d6, bS, d7, d8, d9, bT, ea int32
	var L, eb, ec, bU, bV, bW, ed, af, ag, N, ah, ee, aT, ef, eg, eh int32
	var ei, bX, O, P, Q, R, aU, S, d, aV, A, v, ej, bY, ek, aW int32
	var el, em, en, eo, ep, bZ, eq, er, aX, aY, es, et, eu, ev, ew, ex int32
	var ey, aZ, ez, b0, eA, eB, a0, eC, eD, b1, eE, B, eF, b2, b3, eG int32
	var eH, eI, eJ, eK, eL, b4, eM, eN, eO, b5, eP, b6, q, eQ, eR, b7 int32
	var b8, b9, eS, ai, aj, ak, al, eT, ca, eU, eV, eW, am, eX, a1, a2 int32
	var cb, cc, a3, C, eY, a4, eZ, e0, e1, e2, e3, cd, e4, e5, ce, cf int32
	var e6, e7, e8, e9, fa, fb, fc, cg, fd, fe, ch, ff, an, ao, fg, fh int32
	var ci, ap, fi, cj, fj, fk, ck, a5, fl, fm, fn, fo, fp, fq, fr, cl int32
	var fs, ft, fu, cm, fv, p, fw, fx, cn, fy, co, D, aq, fz, ar, fA int32
	var fB, as, T, U, fC, fD, fE, at, fF, cp, fG, cq, cr, E, au, av int32
	var aw, cs, fH, ct, a6, V, W, X, ax, fI, a7, a8, a9, ba, fJ, bb int32
	var bc, n, ay, az, aA, fK, bd, fL, fM, fN, fO, fP, cu, fQ, fR, be int32
	var bf, fS, fT, fU, fV, fW, fX, fY, bg, fZ, cv, f0, f1, bh, f2, f3 int32
	var cw, f4, F, f5, cx, cy, f6, f7, f8, f9, ga, gb, cz, gc, gd, ge int32
	var cA, gf, aB, gg, gh, cB, cC, gi, cD, gj, aC, aD, bi, aE, gk, cE int32
	var gl, aF, o, aG, Y, Z, aa, gm, cF, gn, bj, gp, gq, gr, gs, gt int32
	var cG, gu, gv, aH, cH, gw, gx, gy, gz, gA, gB, gC, cI, gD, gE, bk int32
	var gF, cJ, gG, gH, cK, gI, gJ, gK, gL, gM, gN, gO, cL, gP, gQ, gR int32
	var cM, gS, bl, gT, bm, gU, gV, ab, gW, cN, gX, gY, gZ, g0, g1, cO int32
	var g2, g3, aI, cP, g4, g5, g6, g7, g8, g9, ha, cQ, hb, hc, bn, hd int32
	var cR, he, hf, cS, hg, hh, hi, hj, hk, hl, hm, cT, hn, ho, hp, cU int32
	var hq, aJ, hr, cV, hs, ht, hu, hv, hw, bo, hx, hy, hz, ac, bp, cW int32
	var hA, hB, hC, hD, hE, hF, hG, bq, hH, hI, G, br, bs, hJ, cX, cY int32
	var hK, hL, bt, hM, bu, hN, hO, bv, hP, cZ, hQ, hR, hS, c0, c1, hT int32
	var hU, hV, hW, hX, hY, bw, hZ, h0, h1, h2, h3, h4, bx, h5, c2, c3 int32
	var by, h6, bz, c4, c5, c6, c7, c8, h7, c9, h8, h9, ia, ib, ic, bA int32
	var id, ie, ig, aK, bB, bC, ih, ii, ij, ik, il, im, in, bD, io, da int32
	var ip, iq, bE, ir, db, is, it, dc, dd, iu, iv, iw, ix, iy, iz, bF int32
	var iA, iB, iC, iD, iE, f, g, h, i, j, k, l, iF, iG, iH, iI int32
	var iJ, iK, w, iL, iM, iN int32
	H = 0
	de = m.G1
	if de == 2 {
		goto v
	}
	I = l0
	J = l1
	c = l2
	bG = H
	s = H
	t = H
	bH = H
w:
	dq = m.G1
	if dq == 2 {
		goto x
	}
	e = H
y:
	dx = m.G1
	if dx == 0 {
		goto z
	}
	x = bG
	K = bH
A:
	dz = m.G1
	if dz == 0 {
		goto B
	}
	aL = I
C:
	dA = m.G1
	if dA == 0 {
		goto D
	}
	ad = aL
	u = J
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	aM = ad
	aN = x
G:
	dF = m.G1
	bM = 0
	if base.B2i32(dF == bM)|base.B2i32(e == bM) != 0 {
		goto H
	}
	L = u
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	N = aM
	ah = aN
K:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
M:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	bX = c
O:
	O = N
	P = L
	Q = bX
	R = ah
b:
	aU = O
	S = P
	d = Q
	aV = R
	A = s
	v = t
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = m.G1
	if S != 0 {
		goto Q
	}
	bY = 1
R:
	if bY != 0 {
		goto S
	}
	q = S
T:
	eQ = m.G1
	if eQ == 0 {
		goto U
	}
	ak = aU
	al = aV
V:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
X:
	eV = m.G1
	if eV == 0 {
		goto Y
	}
	am = ak
Z:
	eX = m.G1
	if eX == 0 {
		goto aa
	}
	a3 = am
	C = al
ab:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
	p = A
ad:
	fw = m.G1
	if fw == 0 {
		goto ae
	}
	D = a3
	aq = v
af:
	fz = m.G1
	if fz == 0 {
		goto ag
	}
	as = C
	T = p
	U = aq
ah:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	at = as
aj:
	fF = m.G1
	if fF == 0 {
		goto ak
	}
	cq = D
	cr = at
al:
	E = cq
	au = cr
	av = T
	aw = U
c:
	if E != 0 {
		goto am
	}
	cs = d + 16
an:
	fH = m.G1
	if fH != 0 {
		goto ao
	}
	ct = cs
ap:
	a6 = E
	V = au
	W = av
	X = aw
	ax = ct
g:
	fI = m.G1
	if fI == 0 {
		goto aq
	}
	a9 = a6
	ba = ax
ar:
	fJ = m.G1
	if fJ == 0 {
		aF = a9
		o = q
		aG = ba
		Y = V
		Z = W
		aa = X
		goto as
	}
	bb = a9
	bc = q
	n = ba
	ay = V
	az = W
	aA = X
at:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	aB = bc
av:
	gg = m.G1
	if gg == 0 {
		goto aw
	}
	bi = bb
	aE = n
ax:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 8) != 0 {
		goto ay
	}
az:
	aF = bi
	o = aB
	aG = aE
	Y = ay
	Z = az
	aa = aA
as:
	gm = m.G1
	if o != 0 {
		goto aA
	}
	cF = 1
aB:
	if cF != 0 {
		goto aC
	}
	bm = aG
aD:
	gU = m.G1
	if gU == 0 {
		goto aE
	}
	ab = aF
aF:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
	aJ = bm
aH:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(e == 11) != 0 {
		goto aI
	}
aJ:
	h3 = m.G1
	if h3 == 0 {
		goto aK
	}
aL:
	c3 = ab
	by = aJ
aM:
	h6 = m.G1
	if h6 == 0 {
		goto aN
	}
	bz = c3
	c4 = o
	c5 = by
	c6 = Y
	c7 = Z
	c8 = aa
aO:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(e == 12) != 0 {
		goto aP
	}
aQ:
	iE = m.G1
	if iE == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 28
	di = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	dk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(r)+20))
	do = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = dj
	J = dp
	c = dk
	bG = dl
	s = dm
	t = dn
	bH = do
	goto w
a:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = l
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = K
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 28
	m.StepsLeft = b
	return 0
x:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	e = dw
	goto y
z:
	dy = m.G0
	bI = dy - 16
	m.G0 = bI
	x = base.B2i32(2 <= uint32(I))
	K = bI
	goto A
B:
	if x != 0 {
		bz = I
		c4 = J
		c5 = c
		c6 = x
		c7 = s
		c8 = t
		goto aO
	}
	aL = base.B2i32(I == 0)
	goto C
D:
	if aL == 0 {
		goto aS
	}
aT:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(dC&8223 != 8194)
	u = 0
	goto E
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	dB = base.B2i32(bJ&-3 == 0)
	if bJ&-3 == 0 {
		bb = dB
		bc = J
		n = c
		ay = x
		az = s
		aA = t
		goto at
	}
	goto aT
F:
	if ad != 0 {
		O = ad
		P = u
		Q = c
		R = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+68)))
	dE = base.B2i32(y == 0)
	if y == 0 {
		O = y
		P = u
		Q = c
		R = dE
		goto b
	}
	ae = y & 3
	if ae != 0 {
		O = y
		P = u
		Q = c
		R = ae
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	bL = base.B2i32(bK&30 != 2)
	if bK&30 != 2 {
		O = bL
		P = u
		Q = c
		R = ae
		goto b
	}
	aM = bL
	aN = ae
	goto G
H:
	aO = 0
	dG = m.G1
	if dG == 2 {
		goto aU
	}
	aP = aO
	aQ = aO
aV:
	dN = m.G1
	if dN == 2 {
		goto aW
	}
	aR = aO
aX:
	dU = m.G1
	bO = 0
	if base.B2i32(dU == bO)|base.B2i32(aR == bO) != 0 {
		goto aY
	}
	aS = aQ
aZ:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aR == 1) != 0 {
		goto a0
	}
	z = aP
a1:
	d0 = m.G1
	if d0 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ea = m.G1
	if ea == 1 {
		f = aM
		g = u
		h = c
		i = aN
		j = s
		k = t
		l = 0
		goto a
	}
	L = bT
	goto I
aU:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bN)))
	dM = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aP = dL
	aQ = dM
	goto aV
i:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bR
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aP
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bT = 0
	goto h
aW:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aR = dT
	goto aX
aY:
	m.StepsLeft = b - 1
	dV = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bQ = aQ
		bR = 0
		goto i
	}
	aS = dV
	goto aZ
a0:
	m.StepsLeft = b - 1
	dY = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dZ = m.G1
	if dZ == bP {
		bQ = aS
		bR = bP
		goto i
	}
	z = dY
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aS
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 27863776
	*(*int64)(unsafe.Add(a, uint32(z))) = 770
	bT = z
	goto h
J:
	ec = base.B2i32(c == 0)
	if c == 0 {
		af = c
		ag = ec
		goto d
	}
	bU = c & 3
	if bU != 0 {
		af = c
		ag = bU
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = base.B2i32(bV&31 != 28)
	if bV&31 != 28 {
		af = c
		ag = bW
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c+4)))
	af = ed
	ag = bW
d:
	N = af
	ah = ag
	goto K
L:
	aT = 1
	m.StepsLeft = b - 1
	Fn10653(m, N, 4958, L, aT)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == aT {
		f = N
		g = L
		h = c
		i = ah
		j = s
		k = t
		l = aT
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	eh = Fn10745(m, c)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		f = N
		g = L
		h = c
		i = ah
		j = s
		k = t
		l = 2
		goto a
	}
	bX = eh
	goto O
Q:
	bY = ej
	goto R
S:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 3) != 0 {
		goto a3
	}
	b6 = S
a4:
	q = b6
	goto T
a3:
	aW = 0
	el = m.G1
	if el == 2 {
		goto a5
	}
	aX = aW
	aY = aW
a6:
	es = m.G1
	if es == 2 {
		goto a7
	}
	aZ = aW
a8:
	ez = m.G1
	b0 = 0
	if base.B2i32(ez == b0)|base.B2i32(aZ == b0) != 0 {
		goto a9
	}
	a0 = aY
ba:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aZ == 1) != 0 {
		goto bb
	}
	B = aX
bc:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eP = m.G1
	if eP == 1 {
		f = aU
		g = S
		h = d
		i = aV
		j = A
		k = v
		l = 3
		goto a
	}
	b6 = b5
	goto a4
a5:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 8
	ep = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	er = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	aX = eq
	aY = er
	goto a6
k:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = b3
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aX
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	b5 = 0
	goto j
a7:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	aZ = ey
	goto a8
a9:
	m.StepsLeft = b - 1
	eA = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		b2 = aY
		b3 = 0
		goto k
	}
	a0 = eA
	goto ba
bb:
	m.StepsLeft = b - 1
	eD = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	eE = m.G1
	if eE == b1 {
		b2 = a0
		b3 = b1
		goto k
	}
	B = eD
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = a0
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 27863776
	*(*int64)(unsafe.Add(a, uint32(B))) = 770
	b5 = B
	goto j
U:
	eR = base.B2i32(d == 0)
	if d == 0 {
		ai = d
		aj = eR
		goto e
	}
	b7 = d & 3
	if b7 != 0 {
		ai = d
		aj = b7
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = base.B2i32(b8&31 != 28)
	if b8&31 != 28 {
		ai = d
		aj = b9
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ai = eS
	aj = b9
e:
	ak = ai
	al = aj
	goto V
W:
	ca = 1
	m.StepsLeft = b - 1
	Fn10653(m, ak, 4958, q, ca)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == ca {
		f = ak
		g = q
		h = d
		i = al
		j = A
		k = v
		l = 4
		goto a
	}
	goto X
Y:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	am = base.B2i32(eW&1 == 0)
	goto Z
aa:
	if am == 0 {
		goto be
	}
	cb = am
	cc = al
bf:
	a6 = cb
	V = cc
	W = A
	X = v
	ax = d + 16
	goto g
bg:
	a3 = a2
	C = a1
	goto ab
be:
	a1 = d + 96
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 != 0 {
		goto bg
	}
	cb = a2
	cc = a1
	goto bf
ac:
	a4 = 0
	eZ = m.G1
	if eZ == 2 {
		goto bh
	}
	ce = a4
	cf = a4
bi:
	e6 = m.G1
	if e6 == 2 {
		goto bj
	}
	cg = a4
bk:
	fd = m.G1
	if fd == 0 {
		goto bl
	}
	an = ce
	ao = cf
bm:
	fg = m.G1
	if fg == 0 {
		goto bn
	}
	ap = an
bo:
	fi = m.G1
	cj = 0
	if base.B2i32(fi == cj)|base.B2i32(cg == cj) != 0 {
		goto bp
	}
	ck = ap
bq:
	a5 = ck
l:
	fl = m.G1
	if fl == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fv = m.G1
	if fv == 1 {
		f = a3
		g = q
		h = d
		i = C
		j = A
		k = v
		l = 5
		goto a
	}
	p = cm
	goto ad
bh:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 8
	e3 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = e4
	cf = e5
	goto bi
bs:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ap
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ao
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 8
	cm = 0
	goto m
bj:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cg = fc
	goto bk
bl:
	fe = m.G0
	ch = fe - 16
	m.G0 = ch
	ff = *(*int32)(unsafe.Add(a, _consts[17]))
	an = ff
	ao = ch
	goto bm
bn:
	if an == 0 {
		goto bt
	}
	fh = *(*int32)(unsafe.Add(a, _consts[18]))
	if fh == 0 {
		a5 = an
		goto l
	}
	m.StepsLeft = b - 1
	ci = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ci
	ap = ci
	goto bo
bt:
	a5 = 28490368
	goto l
bp:
	m.StepsLeft = b - 1
	fj = Fn11147(m, ap)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bs
	}
	ck = fj
	goto bq
br:
	m.G0 = ao + 16
	cm = a5
	goto m
ae:
	if p == 0 {
		goto n
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(p+72))))
	if fx != 0 {
		goto n
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(p+73))))
	if cn == 0 {
		a6 = cn
		V = C
		W = p
		X = v
		ax = d + 16
		goto g
	}
n:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	co = 0
	D = co
	aq = base.B2i32(fy&1 == co)
	goto af
ag:
	if aq != 0 {
		E = D
		au = C
		av = p
		aw = aq
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	fA = base.B2i32(ar == 0)
	if ar == 0 {
		E = D
		au = ar
		av = p
		aw = fA
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(p)))
	as = ar
	T = fB
	U = K + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	fD = Fn9383(m, as, T, U)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		f = D
		g = q
		h = d
		i = as
		j = T
		k = U
		l = 6
		goto a
	}
	at = fD
	goto aj
ak:
	cp = base.B2i32(at == 0)
	if at == 0 {
		E = D
		au = cp
		av = T
		aw = U
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cq = fG
	cr = cp
	goto al
am:
	cs = E
	goto an
ao:
	ct = d
	goto ap
aq:
	a7 = ax + 4
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 != 0 {
		aU = a7
		S = q
		d = a8
		aV = V
		A = W
		v = X
		goto P
	}
	a9 = a7
	ba = a8
	goto ar
au:
	bd = 0
	fL = m.G1
	if fL == 2 {
		goto bu
	}
	be = bd
	bf = bd
bv:
	fS = m.G1
	if fS == 2 {
		goto bw
	}
	bg = bd
bx:
	fZ = m.G1
	cv = 0
	if base.B2i32(fZ == cv)|base.B2i32(bg == cv) != 0 {
		goto by
	}
	bh = bf
bz:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(bg == 1) != 0 {
		goto bA
	}
	F = be
bB:
	f5 = m.G1
	if f5 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gf = m.G1
	if gf == 1 {
		f = bb
		g = bc
		h = n
		i = ay
		j = az
		k = aA
		l = 7
		goto a
	}
	aB = cA
	goto av
bu:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 8
	fP = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	fR = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	be = fQ
	bf = fR
	goto bv
p:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = cy
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = be
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cx
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 8
	cA = 0
	goto o
bw:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bg = fY
	goto bx
by:
	m.StepsLeft = b - 1
	f0 = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		cx = bf
		cy = 0
		goto p
	}
	bh = f0
	goto bz
bA:
	m.StepsLeft = b - 1
	f3 = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	cw = 1
	f4 = m.G1
	if f4 == cw {
		cx = bh
		cy = cw
		goto p
	}
	F = f3
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bh
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 27863776
	*(*int64)(unsafe.Add(a, uint32(F))) = 770
	cA = F
	goto o
aw:
	gh = base.B2i32(n == 0)
	if n == 0 {
		aC = gh
		aD = n
		goto f
	}
	cB = n & 3
	if cB != 0 {
		aC = cB
		aD = n
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	gi = base.B2i32(cC&31 != 28)
	if cC&31 != 28 {
		aC = gi
		aD = n
		goto f
	}
	cD = n + 4
	gj = *(*int32)(unsafe.Add(a, uint32(cD)))
	aC = cD
	aD = gj
f:
	bi = aC
	aE = aD
	goto ax
ay:
	cE = 1
	m.StepsLeft = b - 1
	Fn10653(m, aE, 4958, aB, cE)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == cE {
		f = bi
		g = aB
		h = aE
		i = ay
		j = az
		k = aA
		l = 8
		goto a
	}
	goto az
aA:
	cF = gm
	goto aB
aC:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 9) != 0 {
		goto bD
	}
	bl = aG
bE:
	gT = m.G1
	if gT == 0 {
		c3 = aF
		by = bl
		goto aM
	}
	bm = bl
	goto aD
bD:
	bj = 0
	gp = m.G1
	if gp == 2 {
		goto bF
	}
	aH = bj
	cH = bj
bG:
	gw = m.G1
	if gw == 2 {
		goto bH
	}
	cI = bj
bI:
	gD = m.G1
	if gD == 0 {
		goto bJ
	}
	bk = cH
bK:
	gF = m.G1
	cJ = 0
	if base.B2i32(gF == cJ)|base.B2i32(cI == cJ) != 0 {
		goto bL
	}
	cK = aH
bM:
	gI = m.G1
	if gI == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gS = m.G1
	if gS == 1 {
		f = aF
		g = o
		h = aG
		i = Y
		j = Z
		k = aa
		l = 9
		goto a
	}
	bl = cM
	goto bE
bF:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cG)))
	gv = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aH = gu
	cH = gv
	goto bG
bO:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aH
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = bk
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	cM = 0
	goto q
bH:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cI = gC
	goto bI
bJ:
	gE = *(*int32)(unsafe.Add(a, _consts[21]))
	bk = gE
	goto bK
bL:
	m.StepsLeft = b - 1
	gG = Fn3964(m, bk, aH)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto bO
	}
	cK = gG
	goto bM
bN:
	cM = cK
	goto q
aE:
	gV = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ab = gV
	goto aF
aG:
	cN = 0
	gX = m.G1
	if gX == 2 {
		goto bP
	}
	aI = ab
	cP = cN
bQ:
	g4 = m.G1
	if g4 == 2 {
		goto bR
	}
	cQ = cN
bS:
	hb = m.G1
	if hb == 0 {
		goto bT
	}
	bn = cP
bU:
	hd = m.G1
	cR = 0
	if base.B2i32(hd == cR)|base.B2i32(cQ == cR) != 0 {
		goto bV
	}
	cS = aI
bW:
	hg = m.G1
	if hg == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hq = m.G1
	if hq == 1 {
		f = ab
		g = o
		h = bm
		i = Y
		j = Z
		k = aa
		l = 10
		goto a
	}
	aJ = cU
	goto aH
bP:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 8
	g1 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(cO)))
	g3 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	aI = g2
	cP = g3
	goto bQ
bY:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = 0
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aI
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bn
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 8
	cU = 0
	goto r
bR:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	cQ = ha
	goto bS
bT:
	hc = *(*int32)(unsafe.Add(a, _consts[21]))
	bn = hc
	goto bU
bV:
	m.StepsLeft = b - 1
	he = Fn3964(m, bn, aI)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		goto bY
	}
	cS = he
	goto bW
bX:
	cU = cS
	goto r
aI:
	cV = 0
	hs = m.G1
	if hs == 2 {
		goto bZ
	}
	ac = o
	bp = 4959
	cW = cV
b0:
	hA = m.G1
	if hA == 2 {
		goto b1
	}
	bq = cV
b2:
	hH = m.G1
	if hH == 0 {
		goto b3
	}
	br = bp
	bs = cW
b4:
	hJ = m.G1
	cX = 0
	if base.B2i32(hJ == cX)|base.B2i32(bq == cX) != 0 {
		goto b5
	}
	bt = ac
b6:
	hM = m.G1
	if hM != 0 {
		goto b7
	}
	bu = base.B2i32(bt == 0)
b8:
	hN = m.G1
	if hN == 0 {
		goto b9
	}
	bv = bu
ca:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(bq == 1) != 0 {
		goto cb
	}
cc:
	hR = m.G1
	if hR == 0 {
		goto cd
	}
ce:
	hS = m.G1
	if hS == 0 {
		goto cf
	}
s:
	h2 = m.G1
	if h2 == 1 {
		f = ab
		g = o
		h = aJ
		i = Y
		j = Z
		k = aa
		l = 11
		goto a
	}
	goto aJ
bZ:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 12
	hw = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(bo)))
	hy = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	ac = hx
	bp = hy
	cW = hz
	goto b0
t:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = c1
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c0
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bs
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 12
	goto s
b1:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	bq = hG
	goto b2
b3:
	hI = m.G0
	G = hI - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ac
	br = G + 4
	bs = G
	goto b4
b5:
	cY = 0
	m.StepsLeft = b - 1
	hK = Fn9406(m, ac, 2887, br, cY)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		c0 = ac
		c1 = cY
		goto t
	}
	bt = hK
	goto b6
b7:
	bu = bt
	goto b8
b9:
	if bu != 0 {
		goto ce
	}
	hO = *(*int32)(unsafe.Add(a, _consts[43]))
	bv = hO
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5036(m, bv, 25231493, 0)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	hQ = m.G1
	if hQ == cZ {
		c0 = bv
		c1 = cZ
		goto t
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	m.G0 = bs + 16
	goto s
aK:
	h4 = *(*int32)(unsafe.Add(a, uint32(o+20)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 5 <= uint32(bx) {
		goto cg
	}
	c2 = 0
ch:
	m.StepsLeft = b - 1
	Fn5800(m, h4, int32(int64(c2)+int64(int32(12)<<(uint(bx)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, o, 24)
	a = m.M
	b = m.StepsLeft
	goto aL
cg:
	h5 = *(*int32)(unsafe.Add(a, uint32(bx<<3)+uint32(_consts[38])))
	c2 = h5 << 2
	goto ch
aN:
	m.G0 = K + 16
	m.StepsLeft = b
	return by
aP:
	c9 = 0
	h8 = m.G1
	if h8 == 2 {
		goto ci
	}
	aK = bz
	bB = c9
	bC = 1
cj:
	ih = m.G1
	if ih == 2 {
		goto ck
	}
	bD = c9
cl:
	io = m.G1
	da = 0
	if base.B2i32(io == da)|base.B2i32(bD == da) != 0 {
		goto cm
	}
	bE = aK
cn:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(bD == 1) != 0 {
		goto co
	}
cp:
	it = m.G1
	if it == 0 {
		goto cq
	}
cr:
	iD = m.G1
	if iD == 1 {
		f = bz
		g = c4
		h = c5
		i = c6
		j = c7
		k = c8
		l = 12
		goto a
	}
	goto aQ
ci:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 12
	ic = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(bA)))
	ie = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	aK = id
	bB = ie
	bC = ig
	goto cj
u:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = dd
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = dc
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bC
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 12
	goto cr
ck:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	bD = in
	goto cl
cm:
	m.StepsLeft = b - 1
	ip = Fn10800(m, aK, bB, bC)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		dc = aK
		dd = 0
		goto u
	}
	bE = ip
	goto cn
co:
	m.StepsLeft = b - 1
	Fn5210(m, bE)
	a = m.M
	b = m.StepsLeft
	db = 1
	is = m.G1
	if is == db {
		dc = bE
		dd = db
		goto u
	}
	goto cp
cq:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10850(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cm, cn, co, cp, cq, s, cr, cs, ct, cu, cv, cw, d, a6, a7 int32
	var aG, K, a8, cx, cy, cz, cA, cB, cC, cD, o, cE, cF, a9, ba, g int32
	var Y, h, cG, e, cH, bb, p, cI, L, bc, bd, be, bf, bg, i, N int32
	var bh, aH, O, cJ, Z, cK, aI, aJ, bi, bj, aK, t, cL, bk, aL, cM int32
	var cN, cO, cP, cQ, bl, cR, cS, bm, bn, cT, cU, cV, cW, cX, cY, cZ int32
	var bo, c0, c1, bp, c2, aa, ab, c3, c4, bq, ac, c5, br, c6, c7, bs int32
	var aM, c8, c9, da, db, dc, dd, de, bt, df, dg, dh, bu, di, j, dj int32
	var dk, bv, dl, bw, u, ad, dm, ae, dn, do, af, P, Q, dp, dq, bx int32
	var dr, ag, ds, by, dt, bz, bA, ah, v, ai, aj, bB, du, bC, aN, aO int32
	var aP, ak, al, dv, q, aQ, aR, aS, bD, bE, aT, bF, bG, bH, dw, w int32
	var x, R, S, T, dx, bI, bJ, am, y, c, l, n, dy, aU, dz, bK int32
	var aV, dA, aW, dB, dC, dD, dE, dF, bL, dG, dH, bM, bN, dI, dJ, dK int32
	var dL, dM, dN, dO, bO, dP, dQ, bP, dR, an, ao, dS, dT, bQ, ap, dU int32
	var bR, dV, dW, bS, aX, dX, dY, dZ, d0, d1, d2, d3, bT, d4, d5, d6 int32
	var bU, d7, k, d8, d9, ea, eb, bV, z, aq, ec, ar, ed, ee, as, U int32
	var V, ef, eg, eh, at, ei, bW, ej, bX, bY, A, au, av, aw, ek, bZ int32
	var b0, b1, b2, ax, aY, ay, az, aA, el, b3, em, f, aZ, en, b4, a0 int32
	var eo, a1, ep, eq, er, es, et, b5, eu, ev, b6, b7, ew, ex, ey, ez int32
	var eA, eB, eC, b8, eD, eE, b9, eF, aB, aC, eG, eH, ca, aD, eI, cb int32
	var eJ, eK, cc, a2, eL, eM, eN, eO, eP, eQ, eR, cd, eS, eT, eU, ce int32
	var eV, B, eW, eX, eY, eZ, cf, C, a3, e0, cg, e1, aE, a4, a5, e2 int32
	var e3, e4, ch, e5, e6, ci, W, cj, e7, ck, aF, e8, e9, cl, X, fa int32
	var D, E, F, G, H, I, fb, fc, fd, fe, ff, fg, J, fh, fi, fj int32
	r = 0
	cm = m.G1
	if cm == 2 {
		goto t
	}
	d = l0
	a6 = r
	a7 = r
	aG = r
	K = r
	a8 = r
u:
	cx = m.G1
	if cx == 2 {
		goto v
	}
	o = r
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	g = a6
	Y = a7
	h = a8
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	be = Y
	bf = aG
	bg = K
A:
	i = d
	N = g
	bh = be
	aH = bf
	O = bg
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = m.G1
	if cJ != 0 {
		goto C
	}
	Z = base.B2i32(N&65536 == 0)
D:
	cK = m.G1
	if cK == 0 {
		goto E
	}
	aK = Z
	t = aH
F:
	cL = m.G1
	bk = 0
	if base.B2i32(cL == bk)|base.B2i32(o == bk) != 0 {
		goto G
	}
	j = N
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	u = aK
	ad = O
J:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	af = j
	P = t
	Q = ad
L:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(o == 1) != 0 {
		goto M
	}
	ag = af
N:
	ds = m.G1
	if ds == 0 {
		goto O
	}
	bz = ag
	bA = u
P:
	ah = bz
	v = bA
	ai = P
	aj = Q
d:
	if v != 0 {
		goto Q
	}
	bB = i + 16
R:
	du = m.G1
	if du != 0 {
		goto S
	}
	bC = bB
T:
	aN = ah
	aO = v
	aP = ai
	ak = aj
	al = bC
h:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	aT = al
	bF = aN
	bG = aO
	bH = aP
V:
	dw = m.G1
	if dw == 0 {
		X = aT
		goto b
	}
	w = aT
	x = bF
	R = bG
	S = bH
	T = ak
c:
	dx = m.G1
	if dx == 0 {
		goto W
	}
	bI = R
	bJ = S
X:
	am = w
	y = x
	c = bI
	l = bJ
	n = T
e:
	dy = m.G1
	if dy != 0 {
		goto Y
	}
	aU = base.B2i32(l&65536 == 0)
Z:
	dz = m.G1
	if dz == 0 {
		goto aa
	}
	aV = aU
ab:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(o == 2) != 0 {
		goto ac
	}
	k = y
ad:
	d8 = m.G1
	if d8 == 0 {
		goto ae
	}
	z = aV
	aq = l
af:
	ec = m.G1
	if ec == 0 {
		goto ag
	}
	as = k
	U = aq
	V = n
ah:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(o == 3) != 0 {
		goto ai
	}
	at = as
aj:
	ei = m.G1
	if ei == 0 {
		goto ak
	}
	bX = z
	bY = at
al:
	A = bX
	au = bY
	av = U
	aw = V
f:
	ek = m.G1
	if ek != 0 {
		goto am
	}
	bZ = c + 16
	if A != 0 {
		goto an
	}
	b0 = bZ
ao:
	b1 = bZ
	b2 = b0
ap:
	ax = au
	aY = b1
	ay = av
	az = aw
	aA = b2
i:
	el = m.G1
	if el == 0 {
		goto aq
	}
	f = aA
	aZ = aY
ar:
	en = m.G1
	if en == 0 {
		goto as
	}
	a0 = aZ
at:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(o == 4) != 0 {
		goto au
	}
	B = ax
av:
	eW = m.G1
	if eW == 0 {
		goto aw
	}
	C = a0
	a3 = ay
ax:
	e0 = m.G1
	if e0 == 0 {
		goto ay
	}
	aE = B
	a4 = a3
	a5 = az
az:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(o == 5) != 0 {
		goto aA
	}
	ch = aE
aB:
	e5 = m.G1
	if e5 == 0 {
		goto aC
	}
	ci = C
aD:
	W = ci
g:
	if W != 0 {
		goto aE
	}
	cj = f + 16
aF:
	e7 = m.G1
	if e7 != 0 {
		goto aG
	}
	ck = cj
aH:
	aF = ck
j:
	e8 = m.G1
	if e8 == 0 {
		goto aI
	}
	cl = aF
aJ:
	X = cl
b:
	fa = m.G1
	if fa == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 24
	cq = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cr
	a6 = cv
	a7 = cw
	aG = cs
	K = ct
	a8 = cu
	goto u
a:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = I
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(J))) = D
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = h
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 24
	m.StepsLeft = b
	return 0
v:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	o = cD
	goto w
x:
	cF = m.G0
	a9 = cF - 16
	m.G0 = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	g = ba
	Y = base.B2i32(ba&31 != 28)
	h = a9
	goto y
z:
	if Y != 0 {
		w = d
		x = g
		R = Y
		S = aG
		T = K
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cH = base.B2i32(e == 0)
	if e == 0 {
		w = d
		x = g
		R = e
		S = cH
		T = K
		goto c
	}
	bb = e & 3
	if bb != 0 {
		w = d
		x = g
		R = e
		S = bb
		T = K
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = base.B2i32(p&8223 != 8195)
	if p&8223 != 8195 {
		w = d
		x = g
		R = e
		S = p
		T = cI
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if L == 0 {
		am = d
		y = g
		c = e
		l = p
		n = L
		goto e
	}
	if L&3 != 0 {
		am = d
		y = g
		c = e
		l = p
		n = L
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	bd = base.B2i32(bc&31 != 3)
	if bc&31 != 3 {
		am = d
		y = g
		c = e
		l = p
		n = bd
		goto e
	}
	be = e
	bf = p
	bg = bd
	goto A
C:
	Z = bh
	goto D
E:
	if Z == 0 {
		goto aL
	}
	bi = Z
	bj = aH
aM:
	aN = N
	aO = bi
	aP = bj
	ak = O
	al = i + 16
	goto h
aN:
	aK = aJ
	t = aI
	goto F
aL:
	aI = i + 96
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ != 0 {
		goto aN
	}
	bi = aJ
	bj = aI
	goto aM
G:
	aL = 0
	cM = m.G1
	if cM == 2 {
		goto aO
	}
	bm = aL
	bn = aL
aP:
	cT = m.G1
	if cT == 2 {
		goto aQ
	}
	bo = aL
aR:
	c0 = m.G1
	if c0 == 0 {
		goto aS
	}
	aa = bm
	ab = bn
aT:
	c3 = m.G1
	if c3 == 0 {
		goto aU
	}
	ac = aa
aV:
	c5 = m.G1
	br = 0
	if base.B2i32(c5 == br)|base.B2i32(bo == br) != 0 {
		goto aW
	}
	bs = ac
aX:
	aM = bs
k:
	c8 = m.G1
	if c8 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	di = m.G1
	if di == 1 {
		D = i
		E = N
		F = aK
		G = t
		H = O
		I = 0
		goto a
	}
	j = bu
	goto H
aO:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bl)))
	cS = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = cR
	bn = cS
	goto aP
aZ:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ac
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ab
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	bu = 0
	goto l
aQ:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bo = cZ
	goto aR
aS:
	c1 = m.G0
	bp = c1 - 16
	m.G0 = bp
	c2 = *(*int32)(unsafe.Add(a, _consts[17]))
	aa = c2
	ab = bp
	goto aT
aU:
	if aa == 0 {
		goto a0
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[18]))
	if c4 == 0 {
		aM = aa
		goto k
	}
	m.StepsLeft = b - 1
	bq = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bq
	ac = bq
	goto aV
a0:
	aM = 28490368
	goto k
aW:
	m.StepsLeft = b - 1
	c6 = Fn11147(m, ac)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aZ
	}
	bs = c6
	goto aX
aY:
	m.G0 = ab + 16
	bu = aM
	goto l
I:
	if j == 0 {
		goto m
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if dk != 0 {
		goto m
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if bv == 0 {
		aN = j
		aO = bv
		aP = t
		ak = O
		al = i + 16
		goto h
	}
m:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bw = 0
	u = bw
	ad = base.B2i32(dl&1 == bw)
	goto J
K:
	if ad != 0 {
		ah = j
		v = u
		ai = t
		aj = ad
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	dn = base.B2i32(ae == 0)
	if ae == 0 {
		ah = j
		v = u
		ai = ae
		aj = dn
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	af = do
	P = ae
	Q = h + 4
	goto L
M:
	m.StepsLeft = b - 1
	dq = Fn9383(m, P, af, Q)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dr = m.G1
	if dr == bx {
		D = i
		E = af
		F = u
		G = P
		H = Q
		I = bx
		goto a
	}
	ag = dq
	goto N
O:
	by = base.B2i32(ag == 0)
	if ag == 0 {
		ah = by
		v = u
		ai = P
		aj = Q
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bz = by
	bA = dt
	goto P
Q:
	bB = v
	goto R
S:
	bC = i
	goto T
U:
	q = *(*int32)(unsafe.Add(a, uint32(al+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aQ&31 != 28 {
		X = q
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aR == 0 {
		X = q
		goto b
	}
	aS = aR & 3
	if aS != 0 {
		X = q
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aR)))
	bE = base.B2i32(bD&8223 == 8195)
	if bD&8223 == 8195 {
		i = q
		N = aQ
		bh = bE
		aH = aS
		O = ak
		goto B
	}
	aT = q
	bF = aQ
	bG = bE
	bH = aS
	goto V
W:
	bI = w
	bJ = x
	goto X
Y:
	aU = am
	goto Z
aa:
	if aU == 0 {
		goto a1
	}
a2:
	ax = y
	aY = c
	ay = l
	az = n
	aA = c + 16
	goto i
a3:
	aV = bK
	goto ab
a1:
	bK = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bK != 0 {
		goto a3
	}
	goto a2
ac:
	aW = 0
	dB = m.G1
	if dB == 2 {
		goto a4
	}
	bM = aW
	bN = aW
a5:
	dI = m.G1
	if dI == 2 {
		goto a6
	}
	bO = aW
a7:
	dP = m.G1
	if dP == 0 {
		goto a8
	}
	an = bM
	ao = bN
a9:
	dS = m.G1
	if dS == 0 {
		goto ba
	}
	ap = an
bb:
	dU = m.G1
	bR = 0
	if base.B2i32(dU == bR)|base.B2i32(bO == bR) != 0 {
		goto bc
	}
	bS = ap
bd:
	aX = bS
n:
	dX = m.G1
	if dX == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d7 = m.G1
	if d7 == 1 {
		D = aV
		E = y
		F = c
		G = l
		H = n
		I = 2
		goto a
	}
	k = bU
	goto ad
a4:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 8
	dF = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bL)))
	dH = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bM = dG
	bN = dH
	goto a5
bf:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = ao
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	bU = 0
	goto o
a6:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bO = dO
	goto a7
a8:
	dQ = m.G0
	bP = dQ - 16
	m.G0 = bP
	dR = *(*int32)(unsafe.Add(a, _consts[17]))
	an = dR
	ao = bP
	goto a9
ba:
	if an == 0 {
		goto bg
	}
	dT = *(*int32)(unsafe.Add(a, _consts[18]))
	if dT == 0 {
		aX = an
		goto n
	}
	m.StepsLeft = b - 1
	bQ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bQ
	ap = bQ
	goto bb
bg:
	aX = 28490368
	goto n
bc:
	m.StepsLeft = b - 1
	dV = Fn11147(m, ap)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto bf
	}
	bS = dV
	goto bd
be:
	m.G0 = ao + 16
	bU = aX
	goto o
ae:
	if k == 0 {
		goto p
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(k+72))))
	if d9 != 0 {
		goto p
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if ea == 0 {
		ax = k
		aY = c
		ay = l
		az = n
		aA = c + 16
		goto i
	}
p:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bV = 0
	z = bV
	aq = base.B2i32(eb&1 == bV)
	goto af
ag:
	if aq != 0 {
		A = z
		au = k
		av = aq
		aw = n
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+96)))
	ed = base.B2i32(ar == 0)
	if ar == 0 {
		A = z
		au = k
		av = ar
		aw = ed
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	as = ee
	U = ar
	V = h + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	eg = Fn9383(m, U, as, V)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		D = z
		E = as
		F = c
		G = U
		H = V
		I = 3
		goto a
	}
	at = eg
	goto aj
ak:
	bW = base.B2i32(at == 0)
	if at == 0 {
		A = z
		au = bW
		av = U
		aw = V
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bX = ej
	bY = bW
	goto al
am:
	b1 = c
	b2 = A
	goto ap
an:
	b0 = A
	goto ao
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(aA+44)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+2)))
	f = b3
	aZ = base.B2i32(em&1 == 0)
	goto ar
as:
	if aZ == 0 {
		goto bh
	}
bi:
	aF = f + 16
	goto j
bj:
	a0 = b4
	goto at
bh:
	b4 = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if b4 != 0 {
		goto bj
	}
	goto bi
au:
	a1 = 0
	ep = m.G1
	if ep == 2 {
		goto bk
	}
	b6 = a1
	b7 = a1
bl:
	ew = m.G1
	if ew == 2 {
		goto bm
	}
	b8 = a1
bn:
	eD = m.G1
	if eD == 0 {
		goto bo
	}
	aB = b6
	aC = b7
bp:
	eG = m.G1
	if eG == 0 {
		goto bq
	}
	aD = aB
br:
	eI = m.G1
	cb = 0
	if base.B2i32(eI == cb)|base.B2i32(b8 == cb) != 0 {
		goto bs
	}
	cc = aD
bt:
	a2 = cc
q:
	eL = m.G1
	if eL == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eV = m.G1
	if eV == 1 {
		D = f
		E = ax
		F = a0
		G = ay
		H = az
		I = 4
		goto a
	}
	B = ce
	goto av
bk:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 8
	et = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(b5)))
	ev = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	b6 = eu
	b7 = ev
	goto bl
bv:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aD
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = aC
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 8
	ce = 0
	goto r
bm:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	b8 = eC
	goto bn
bo:
	eE = m.G0
	b9 = eE - 16
	m.G0 = b9
	eF = *(*int32)(unsafe.Add(a, _consts[17]))
	aB = eF
	aC = b9
	goto bp
bq:
	if aB == 0 {
		goto bw
	}
	eH = *(*int32)(unsafe.Add(a, _consts[18]))
	if eH == 0 {
		a2 = aB
		goto q
	}
	m.StepsLeft = b - 1
	ca = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = ca
	aD = ca
	goto br
bw:
	a2 = 28490368
	goto q
bs:
	m.StepsLeft = b - 1
	eJ = Fn11147(m, aD)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto bv
	}
	cc = eJ
	goto bt
bu:
	m.G0 = aC + 16
	ce = a2
	goto r
aw:
	if B == 0 {
		goto s
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(B+72))))
	if eX != 0 {
		goto s
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(B+73))))
	if eY == 0 {
		aF = f + 16
		goto j
	}
s:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cf = 0
	C = cf
	a3 = base.B2i32(eZ&1 == cf)
	goto ax
ay:
	if a3 != 0 {
		W = C
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if cg == 0 {
		W = C
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(B)))
	aE = e1
	a4 = cg
	a5 = h + 12
	goto az
aA:
	m.StepsLeft = b - 1
	e3 = Fn9383(m, a4, aE, a5)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		D = f
		E = aE
		F = C
		G = a4
		H = a5
		I = 5
		goto a
	}
	ch = e3
	goto aB
aC:
	if ch == 0 {
		W = C
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ci = e6
	goto aD
aE:
	cj = W
	goto aF
aG:
	ck = f
	goto aH
aI:
	e9 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	cl = e9
	goto aJ
aK:
	m.G0 = h + 16
	m.StepsLeft = b
	return X
}
func Fn10943(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bR, bS, bT, bU, bV, g, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var aA, H, aT, I, B, aU, aV, s, e, b5, b6, b7, b8, b9, ca, cb int32
	var n, cc, aW, aX, aY, h, cd, t, ce, aZ, cf, cg, c, Y, d, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, aB, ct, a0, aC, cu int32
	var a1, aD, cv, cw, cx, cy, cz, a2, cA, cB, a3, a4, cC, cD, cE, cF int32
	var cG, cH, cI, a5, cJ, cK, a6, cL, Z, aa, cM, cN, a7, ab, cO, a8 int32
	var cP, cQ, a9, aE, cR, cS, cT, cU, cV, cW, cX, ba, cY, cZ, c0, bb int32
	var c1, i, c2, c3, c4, c5, bc, C, ac, c6, ad, c7, c8, ae, J, K int32
	var c9, da, bd, db, af, dc, be, dd, bf, bg, D, ag, ah, ai, de, bh int32
	var bi, bj, bk, aF, L, E, aj, df, bl, dg, f, ak, dh, aG, bm, aH int32
	var di, aI, dj, dk, dl, dm, dn, bn, do, dp, bo, bp, dq, dr, ds, dt int32
	var du, dv, dw, bq, dx, dy, br, dz, al, am, dA, dB, bs, an, dC, bt int32
	var dD, dE, bu, aJ, dF, dG, dH, dI, dJ, dK, dL, bv, dM, dN, dO, bw int32
	var dP, j, dQ, dR, bx, dS, by, F, ao, dT, aK, dU, ap, N, O, dV int32
	var dW, dX, aq, dY, dZ, bz, G, ar, as, at, bA, d0, bB, au, o, p int32
	var q, P, d1, bC, aL, aM, av, bD, bE, bF, bG, bH, aN, bI, bJ, aO int32
	var bK, bL, aP, bM, bN, d2, aQ, aw, bO, r, ax, d3, bP, d4, d5, Q int32
	var d6, R, d7, aR, bQ, aS, d8, d9, ay, az, ea, eb, S, T, U, V int32
	var W, X, ec, ed, ee, u, v, w, x, y, z, A, ef, eg, eh, ei int32
	var ej, ek, k, el, em, en int32
	l = 0
	bR = m.G1
	if bR == 2 {
		goto r
	}
	aA = l0
	H = l1
	aT = l
	I = l
	B = l
	aU = l
	aV = l
	s = l
	e = l
s:
	b5 = m.G1
	if b5 == 2 {
		goto t
	}
	n = l
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	aY = aT
	h = aV
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	c = aA
	Y = aY
	d = aU
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	aB = Y
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	aC = aB
C:
	cu = m.G1
	a1 = 0
	if base.B2i32(cu == a1)|base.B2i32(n == a1) != 0 {
		goto D
	}
	i = I
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	C = aC
	ac = B
G:
	c6 = m.G1
	if c6 == 0 {
		goto H
	}
	ae = i
	J = ac
	K = s
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(n == 1) != 0 {
		goto J
	}
	af = ae
K:
	dc = m.G1
	if dc == 0 {
		goto L
	}
	bf = C
	bg = af
M:
	D = bf
	ag = bg
	ah = J
	ai = K
d:
	de = m.G1
	if de != 0 {
		goto N
	}
	bh = c + 16
	if D != 0 {
		goto O
	}
	bi = bh
P:
	bj = bh
	bk = bi
Q:
	aF = bj
	L = ah
	E = ai
	aj = bk
g:
	df = m.G1
	if df == 0 {
		goto R
	}
	f = aj
	ak = aF
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	aH = ak
U:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(n == 2) != 0 {
		goto V
	}
	j = L
W:
	dQ = m.G1
	if dQ == 0 {
		goto X
	}
	F = aH
	ao = E
Y:
	dT = m.G1
	if dT == 0 {
		goto Z
	}
	ap = j
	N = ao
	O = e
aa:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(n == 3) != 0 {
		goto ab
	}
	aq = ap
ac:
	dY = m.G1
	if dY == 0 {
		goto ad
	}
	bz = F
ae:
	G = bz
	ar = aq
	as = N
	at = O
e:
	if G != 0 {
		goto af
	}
	bA = f + 16
ag:
	d0 = m.G1
	if d0 != 0 {
		goto ah
	}
	bB = bA
ai:
	au = G
	o = ar
	p = as
	q = at
	P = bB
h:
	d1 = m.G1
	if d1 == 0 {
		goto aj
	}
	r = P
	ax = au
ak:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(n == 4) != 0 {
		goto al
	}
	Q = d
am:
	d6 = m.G1
	if d6 == 0 {
		goto an
	}
	ay = ax
	az = Q
ao:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(n == 5) != 0 {
		goto ap
	}
aq:
	S = r
	T = ay
	U = o
	V = az
	W = p
	X = q
c:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(n == 6) != 0 {
		goto ar
	}
i:
	ee = m.G1
	if ee == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
r:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 36
	bV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = bW
	H = b4
	aT = bX
	I = bY
	B = bZ
	aU = b0
	aV = b1
	s = b2
	e = b3
	goto s
b:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = A
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = z
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 36
	m.StepsLeft = b
	return
t:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	n = cb
	goto u
v:
	aW = m.G0
	aX = aW - 16
	m.G0 = aX
	aY = aW
	h = aX
	goto w
x:
	t = aA
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto f
	}
	if t&3 != 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if ce&31 != 28 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t+68)))
	switch aZ {
	case 0, 10:
		goto i
	default:
		t = aZ
		goto au
	}
av:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	cg = *(*int32)(unsafe.Add(a, _consts[44]))
	c = t
	Y = base.B2i32(cg == t)
	d = cf
	goto y
f:
	goto av
z:
	if Y != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[35]))
	if ci == c {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, _consts[20]))
	if cj == c {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, _consts[21]))
	if ck == c {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, _consts[48]))
	if cl == c {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[55]))
	if cm == c {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, _consts[56]))
	if cn == c {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[57]))
	if co == c {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[58]))
	if cp == c {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[59]))
	if cq == c {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[60]))
	if cr != c {
		S = Y
		T = I
		U = B
		V = d
		W = s
		X = e
		goto c
	}
a:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = base.B2i32(cs&1 == 0)
	goto A
B:
	if aB == 0 {
		goto aw
	}
ax:
	aF = I
	L = B
	E = s
	aj = c + 16
	goto g
ay:
	aC = a0
	goto C
aw:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if a0 != 0 {
		goto ay
	}
	goto ax
D:
	aD = 0
	cv = m.G1
	if cv == 2 {
		goto az
	}
	a3 = aD
	a4 = aD
aA:
	cC = m.G1
	if cC == 2 {
		goto aB
	}
	a5 = aD
aC:
	cJ = m.G1
	if cJ == 0 {
		goto aD
	}
	Z = a3
	aa = a4
aE:
	cM = m.G1
	if cM == 0 {
		goto aF
	}
	ab = Z
aG:
	cO = m.G1
	a8 = 0
	if base.B2i32(cO == a8)|base.B2i32(a5 == a8) != 0 {
		goto aH
	}
	a9 = ab
aI:
	aE = a9
j:
	cR = m.G1
	if cR == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c1 = m.G1
	if c1 == 1 {
		u = aC
		v = I
		w = B
		x = d
		y = s
		z = e
		A = 0
		goto b
	}
	i = bb
	goto E
az:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(a2)))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = cA
	a4 = cB
	goto aA
aK:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ab
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aa
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	bb = 0
	goto k
aB:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a5 = cI
	goto aC
aD:
	cK = m.G0
	a6 = cK - 16
	m.G0 = a6
	cL = *(*int32)(unsafe.Add(a, _consts[17]))
	Z = cL
	aa = a6
	goto aE
aF:
	if Z == 0 {
		goto aL
	}
	cN = *(*int32)(unsafe.Add(a, _consts[18]))
	if cN == 0 {
		aE = Z
		goto j
	}
	m.StepsLeft = b - 1
	a7 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a7
	ab = a7
	goto aG
aL:
	aE = 28490368
	goto j
aH:
	m.StepsLeft = b - 1
	cP = Fn11147(m, ab)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aK
	}
	a9 = cP
	goto aI
aJ:
	m.G0 = aa + 16
	bb = aE
	goto k
F:
	if i == 0 {
		goto l
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if c3 != 0 {
		goto l
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if c4 == 0 {
		aF = i
		L = B
		E = s
		aj = c + 16
		goto g
	}
l:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bc = 0
	C = bc
	ac = base.B2i32(c5&1 == bc)
	goto G
H:
	if ac != 0 {
		D = C
		ag = i
		ah = ac
		ai = s
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+96)))
	c7 = base.B2i32(ad == 0)
	if ad == 0 {
		D = C
		ag = i
		ah = ad
		ai = c7
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = c8
	J = ad
	K = h + 4
	goto I
J:
	m.StepsLeft = b - 1
	da = Fn9383(m, J, ae, K)
	a = m.M
	b = m.StepsLeft
	bd = 1
	db = m.G1
	if db == bd {
		u = C
		v = ae
		w = J
		x = d
		y = K
		z = e
		A = bd
		goto b
	}
	af = da
	goto K
L:
	be = base.B2i32(af == 0)
	if af == 0 {
		D = C
		ag = be
		ah = J
		ai = K
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bf = dd
	bg = be
	goto M
N:
	bj = ag
	bk = D
	goto Q
O:
	bi = D
	goto P
R:
	bl = *(*int32)(unsafe.Add(a, uint32(aj+44)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+2)))
	f = bl
	ak = base.B2i32(dg&1 == 0)
	goto S
T:
	if ak == 0 {
		goto aM
	}
	bm = ak
aN:
	au = bm
	o = L
	p = E
	q = e
	P = f + 16
	goto h
aO:
	aH = aG
	goto U
aM:
	aG = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if aG != 0 {
		goto aO
	}
	bm = aG
	goto aN
V:
	aI = 0
	dj = m.G1
	if dj == 2 {
		goto aP
	}
	bo = aI
	bp = aI
aQ:
	dq = m.G1
	if dq == 2 {
		goto aR
	}
	bq = aI
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
	al = bo
	am = bp
aU:
	dA = m.G1
	if dA == 0 {
		goto aV
	}
	an = al
aW:
	dC = m.G1
	bt = 0
	if base.B2i32(dC == bt)|base.B2i32(bq == bt) != 0 {
		goto aX
	}
	bu = an
aY:
	aJ = bu
m:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dP = m.G1
	if dP == 1 {
		u = f
		v = aH
		w = L
		x = d
		y = E
		z = e
		A = 2
		goto b
	}
	j = bw
	goto W
aP:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bn)))
	dp = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = do
	bp = dp
	goto aQ
a0:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = an
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = am
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	bw = 0
	goto n
aR:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bq = dw
	goto aS
aT:
	dy = m.G0
	br = dy - 16
	m.G0 = br
	dz = *(*int32)(unsafe.Add(a, _consts[17]))
	al = dz
	am = br
	goto aU
aV:
	if al == 0 {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, _consts[18]))
	if dB == 0 {
		aJ = al
		goto m
	}
	m.StepsLeft = b - 1
	bs = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bs
	an = bs
	goto aW
a1:
	aJ = 28490368
	goto m
aX:
	m.StepsLeft = b - 1
	dD = Fn11147(m, an)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a0
	}
	bu = dD
	goto aY
aZ:
	m.G0 = am + 16
	bw = aJ
	goto n
X:
	if j == 0 {
		goto o
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if dR != 0 {
		goto o
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if bx == 0 {
		au = bx
		o = j
		p = E
		q = e
		P = f + 16
		goto h
	}
o:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	by = 0
	F = by
	ao = base.B2i32(dS&1 == by)
	goto Y
Z:
	if ao != 0 {
		G = F
		ar = j
		as = ao
		at = e
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if aK == 0 {
		G = F
		ar = j
		as = aK
		at = e
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = dU
	N = aK
	O = h + 12
	goto aa
ab:
	m.StepsLeft = b - 1
	dW = Fn9383(m, N, ap, O)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		u = f
		v = F
		w = ap
		x = d
		y = N
		z = O
		A = 3
		goto b
	}
	aq = dW
	goto ac
ad:
	if aq == 0 {
		G = F
		ar = aq
		as = N
		at = O
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = dZ
	goto ae
af:
	bA = G
	goto ag
ah:
	bB = f
	goto ai
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(P+16)))
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if aM <= aL {
		aQ = aL
		goto p
	}
	if 174 < uint32(d) {
		goto a2
	}
	av = d
a3:
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	bE = 2
	bF = bD + aM<<(uint(bE)%32)
	bG = 1
	bH = aM - bG
	aN = av & bH
	bI = *(*int32)(unsafe.Add(a, uint32(bF+aN<<(uint(bE)%32))))
	if av != int32(uint32(bI)>>(uint(bG)%32)) {
		goto a4
	}
	bN = aN
a5:
	d2 = *(*int32)(unsafe.Add(a, uint32(bD+bN<<2)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = d2
	aQ = 1
p:
	if aQ == 0 {
		S = P
		T = au
		U = o
		V = d
		W = p
		X = q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bO = base.B2i32(aw == 0)
	if aw == 0 {
		S = aw
		T = bO
		U = o
		V = d
		W = p
		X = q
		goto c
	}
	r = aw
	ax = bO
	goto ak
a2:
	av = int32(uint32(d) >> 4)
	goto a3
a4:
	bJ = aN
	aO = 1
	bK = bI
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bK&1 == 0 {
		aQ = aL
		goto p
	}
	bL = 1
	aP = (bJ + aO) & bH
	bM = *(*int32)(unsafe.Add(a, uint32(bF+aP<<2)))
	if av != int32(uint32(bM)>>(uint(bL)%32)) {
		bJ = aP
		aO = aO + bL
		bK = bM
		goto a6
	}
	bN = aP
	goto a5
al:
	bP = 0
	m.StepsLeft = b - 1
	d4 = Fn10897(m, c, d, bP, bP)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		u = r
		v = ax
		w = o
		x = d
		y = p
		z = q
		A = 4
		goto b
	}
	Q = d4
	goto am
an:
	if Q == 0 {
		aR = ax
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if R == 0 {
		aR = R
		goto q
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if d7&15 != 7 {
		bQ = R
		aS = Q
		goto a7
	}
	aR = R
q:
	bQ = aR
	aS = 0
a7:
	if r == aS {
		S = r
		T = bQ
		U = o
		V = aS
		W = p
		X = q
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	ay = d9
	az = d8
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn10941(m, r, ay, az)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		u = r
		v = ay
		w = o
		x = az
		y = p
		z = q
		A = 5
		goto b
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4360(m, c, 4996, H)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		u = S
		v = T
		w = U
		x = V
		y = W
		z = X
		A = 6
		goto b
	}
	goto i
as:
	m.G0 = h + 16
	goto at
}
func Fn10955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, dl, dm, dn, do, dp, w, dq, dr, ds, dt, du, dv, dw, dx, c int32
	var p, q, H, bw, bx, ag, by, dy, dz, dA, dB, dC, dD, dE, e, dF int32
	var dG, bz, bA, aG, x, Q, dH, dI, dJ, ah, dK, dL, bB, aH, dM, dN int32
	var dO, dP, dQ, bC, dR, dS, bD, bE, dT, dU, dV, dW, dX, dY, dZ, bF int32
	var d0, d1, bG, d2, ai, aj, d3, d4, bH, ak, d5, bI, d6, d7, bJ, aI int32
	var d8, d9, ea, eb, ec, ed, ee, bK, ef, eg, eh, bL, ei, y, ej, ek int32
	var bM, aJ, aK, aL, el, em, bN, en, bO, aM, al, eo, bP, d, f, ep int32
	var aN, bQ, eq, er, aO, aP, am, bR, bS, bT, bU, bV, aQ, bW, bX, bY int32
	var aR, bZ, aS, b0, b1, es, aT, et, eu, z, ev, ew, ex, s, ey, R int32
	var ez, eA, eB, eC, eD, an, eE, eF, eG, eH, A, aU, aV, aW, eI, eJ int32
	var eK, eL, eM, eN, eO, ao, eP, b2, b3, eQ, eR, D, eS, b4, eT, b5 int32
	var eU, b6, aX, E, eV, eW, b7, eX, b8, eY, aY, eZ, aZ, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ap, ch, a0, e0, ci, e1, e2, cj, e3, e4, a1 int32
	var a2, a3, a4, a5, e5, e6, e7, e8, e9, fa, aq, fb, fc, fd, ck, fe int32
	var t, ff, a6, fg, fh, fi, fj, fk, S, fl, fm, fn, fo, fp, I, T int32
	var J, cl, cm, fq, fr, fs, ft, fu, fv, fw, a7, fx, fy, cn, a8, co int32
	var fz, fA, cp, cq, ar, a9, U, fB, cr, fC, fD, ba, fE, fF, cs, fG int32
	var fH, ct, cu, fI, fJ, fK, fL, fM, fN, V, fO, fP, fQ, cv, fR, cw int32
	var fS, fT, as, fU, fV, bb, fW, fX, fY, fZ, f0, cx, f1, f2, cy, cz int32
	var f3, f4, f5, f6, f7, f8, f9, cA, ga, gb, cB, gc, at, au, gd, ge int32
	var cC, av, gf, cD, gg, gh, cE, bc, gi, gj, gk, gl, gm, gn, gp, cF int32
	var gq, gr, gs, cG, gt, B, gu, gv, cH, bd, be, bf, gw, gx, gy, cI int32
	var aw, ax, gz, cJ, bg, gA, gB, gC, F, W, bh, ay, gD, gE, v, gF int32
	var gG, gH, o, gI, gJ, X, gK, cK, gL, gM, gN, u, gO, bi, gP, gQ int32
	var gR, gS, gT, Y, gU, gV, gW, gX, gY, K, Z, L, cL, cM, gZ, g0 int32
	var g1, g2, g3, g4, g5, bj, g6, g7, cN, bk, cO, g8, g9, cP, cQ, az int32
	var bl, aa, ha, cR, hb, hc, bm, hd, he, cS, hf, hg, cT, cU, hh, hi int32
	var hj, hk, hl, hm, ab, hn, ho, hp, cV, hq, cW, hr, hs, aA, ht, hu int32
	var bn, hv, hw, hx, hy, hz, cX, hA, hB, cY, cZ, hC, hD, hE, hF, hG int32
	var hH, hI, c0, hJ, hK, c1, hL, aB, aC, hM, hN, c2, aD, hO, c3, hP int32
	var hQ, c4, bo, hR, hS, hT, hU, hV, hW, hX, c5, hY, hZ, h0, c6, h1 int32
	var G, h2, h3, h4, h5, h6, h7, c7, aE, h8, c8, bp, h9, ia, ib, bq int32
	var c9, ic, br, id, ie, ig, ih, ii, ac, ij, ik, il, im, in, N, ad int32
	var O, da, db, io, ip, iq, ir, is, it, iu, bs, iv, iw, dc, bt, dd int32
	var ix, iy, de, df, aF, bu, ae, iz, dg, iA, iB, bv, iC, iD, dh, iE int32
	var iF, di, dj, iG, iH, iI, iJ, iK, iL, af, iM, iN, iO, iP, r, iQ int32
	var g, h, i, j, k, l, n, iR, iS, iT, iU, iV, iW, C, iX, iY int32
	var iZ int32
	var dk int64
	P = 0
	dl = m.G1
	if dl == 2 {
		goto B
	}
	c = l0
	p = l1
	q = l2
	H = l3
	bw = P
	bx = P
	ag = P
	by = P
C:
	dy = m.G1
	if dy == 2 {
		goto D
	}
	e = P
E:
	dF = m.G1
	if dF == 0 {
		goto F
	}
	aG = bw
	x = bx
	Q = by
G:
	dH = m.G1
	if dH == 0 {
		goto H
	}
	ah = aG
I:
	dK = m.G1
	if dK|ah == 0 {
		aM = ag
		al = c + 16
		goto i
	}
	dL = m.G1
	bB = 0
	if base.B2i32(dL == bB)|base.B2i32(e == bB) != 0 {
		goto J
	}
	y = ah
K:
	ej = m.G1
	if ej == 0 {
		goto L
	}
	aL = ag
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
	bO = y
O:
	aM = aL
	al = bO
i:
	eo = m.G1
	if eo == 0 {
		goto P
	}
	d = al
	f = aM
Q:
	ep = m.G1
	if ep == 0 {
		goto R
	}
	z = H
S:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 2) != 0 {
		goto T
	}
	s = x
U:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
	t = q
W:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
	cw = p
Y:
	fS = m.G1
	if fS == 0 {
		goto Z
	}
	as = cw
aa:
	fU = m.G1
	if fU|as == 0 {
		aw = z
		ax = c + 16
		goto j
	}
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	B = as
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	bf = z
ae:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
	cI = B
ag:
	aw = bf
	ax = cI
j:
	gz = m.G1
	if gz == 0 {
		goto ah
	}
	bg = ax
ai:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	gC = m.G1
	if gC == 0 {
		r = s
		goto b
	}
	F = bg
	W = t
	bh = aw
	ay = s
al:
	gD = m.G1
	if gD == 0 {
		goto am
	}
	v = bh
an:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 8) != 0 {
		goto ao
	}
	o = ay
ap:
	gI = m.G1
	if gI == 0 {
		goto aq
	}
	X = W
ar:
	gK = m.G1
	if X != 0 {
		goto as
	}
	cK = 1
at:
	if cK != 0 {
		goto au
	}
	bq = F
	c9 = X
av:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(e == 14) != 0 {
		goto aw
	}
ax:
	r = o
b:
	iQ = m.G1
	if iQ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 32
	dp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	dr = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(w)+16))
	du = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = dq
	p = dx
	q = dr
	H = ds
	bw = dt
	bx = du
	ag = dv
	by = dw
	goto C
a:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = n
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = Q
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 32
	m.StepsLeft = b
	return 0
D:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	e = dE
	goto E
F:
	dG = m.G0
	bz = dG - 16
	m.G0 = bz
	bA = 0
	aG = base.B2i32(q == bA)
	x = bA
	Q = bz
	goto G
H:
	if aG != 0 {
		r = x
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dI == 0 {
		dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		ah = base.B2i32(dJ&64 == 0)
		goto I
	}
	r = q
	goto b
J:
	aH = 0
	dM = m.G1
	if dM == 2 {
		goto az
	}
	bD = aH
	bE = aH
aA:
	dT = m.G1
	if dT == 2 {
		goto aB
	}
	bF = aH
aC:
	d0 = m.G1
	if d0 == 0 {
		goto aD
	}
	ai = bD
	aj = bE
aE:
	d3 = m.G1
	if d3 == 0 {
		goto aF
	}
	ak = ai
aG:
	d5 = m.G1
	bI = 0
	if base.B2i32(d5 == bI)|base.B2i32(bF == bI) != 0 {
		goto aH
	}
	bJ = ak
aI:
	aI = bJ
k:
	d8 = m.G1
	if d8 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ei = m.G1
	if ei == 1 {
		g = p
		h = q
		i = H
		j = ah
		k = x
		l = ag
		n = 0
		goto a
	}
	y = bL
	goto K
az:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 8
	dQ = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bC)))
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = dR
	bE = dS
	goto aA
aK:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ak
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = aj
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 8
	bL = 0
	goto l
aB:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bF = dZ
	goto aC
aD:
	d1 = m.G0
	bG = d1 - 16
	m.G0 = bG
	d2 = *(*int32)(unsafe.Add(a, _consts[17]))
	ai = d2
	aj = bG
	goto aE
aF:
	if ai == 0 {
		goto aL
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[18]))
	if d4 == 0 {
		aI = ai
		goto k
	}
	m.StepsLeft = b - 1
	bH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bH
	ak = bH
	goto aG
aL:
	aI = 28490368
	goto k
aH:
	m.StepsLeft = b - 1
	d6 = Fn11147(m, ak)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aK
	}
	bJ = d6
	goto aI
aJ:
	m.G0 = aj + 16
	bL = aI
	goto l
L:
	ek = base.B2i32(y == 0)
	if y == 0 {
		aK = ek
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if bM != 0 {
		aK = bM
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+73))))
	if aJ != 0 {
		aK = aJ
		goto c
	}
	aM = aJ
	al = c + 16
	goto i
c:
	aL = aK
	goto M
N:
	m.StepsLeft = b - 1
	em = Fn10819(m, c, y)
	a = m.M
	b = m.StepsLeft
	bN = 1
	en = m.G1
	if en == bN {
		g = p
		h = q
		i = H
		j = y
		k = x
		l = aL
		n = bN
		goto a
	}
	bO = em
	goto O
P:
	bP = *(*int32)(unsafe.Add(a, uint32(al+24)))
	d = bP
	f = base.B2i32(bP == 0)
	goto Q
R:
	if f == 0 {
		goto aM
	}
	if H == 0 {
		r = x
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(q+12)))
	z = eu
	goto S
aM:
	aN = 0
	bQ = d + 20
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if eq&1 == aN {
		goto aN
	}
	aO = bQ
aO:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP <= 0 {
		aT = aN
		goto m
	}
	if 174 < uint32(p) {
		goto aP
	}
	am = p
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	bS = 2
	bT = bR + aP<<(uint(bS)%32)
	bU = 1
	bV = aP - bU
	aQ = am & bV
	bW = *(*int32)(unsafe.Add(a, uint32(bT+aQ<<(uint(bS)%32))))
	if am != int32(uint32(bW)>>(uint(bU)%32)) {
		goto aR
	}
	b1 = aQ
aS:
	es = *(*int32)(unsafe.Add(a, uint32(bR+b1<<2)))
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = es
	aT = 1
m:
	if aT == 0 {
		F = p
		W = q
		bh = H
		ay = x
		goto al
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = et
	goto b
aN:
	er = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aO = er
	goto aO
aP:
	am = int32(uint32(p) >> 4)
	goto aQ
aR:
	bX = aQ
	bY = bW
	aR = 1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY&1 == 0 {
		aT = aN
		goto m
	}
	bZ = 1
	aS = (bX + aR) & bV
	b0 = *(*int32)(unsafe.Add(a, uint32(bT+aS<<2)))
	if am != int32(uint32(b0)>>(uint(bZ)%32)) {
		bX = aS
		bY = b0
		aR = aR + bZ
		goto aT
	}
	b1 = aS
	goto aS
T:
	m.StepsLeft = b - 1
	ew = Fn10838(m, q, z, c)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = p
		h = q
		i = z
		j = d
		k = x
		l = f
		n = 2
		goto a
	}
	s = ew
	goto U
V:
	R = 0
	ez = m.G1
	if ez == 2 {
		goto aU
	}
	A = R
	aU = R
	aV = R
	aW = R
aV:
	eI = m.G1
	if eI == 2 {
		goto aW
	}
	ao = R
aX:
	eP = m.G1
	b2 = 0
	if base.B2i32(eP == b2)|base.B2i32(ao == b2) != 0 {
		goto aY
	}
	D = aW
aZ:
	eS = m.G1
	if eS == 0 {
		goto a0
	}
	aX = aU
	E = aV
a1:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ao == 1) != 0 {
		goto a2
	}
	b8 = aX
a3:
	eY = m.G1
	if eY == 0 {
		goto a4
	}
	aY = b8
a5:
	eZ = m.G1
	if eZ == 0 {
		goto a6
	}
	ap = A
	ch = aY
	a0 = E
a7:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(ao == 2) != 0 {
		goto a8
	}
	cj = ap
a9:
	e3 = m.G1
	if e3 == 0 {
		goto ba
	}
n:
	e4 = m.G1
	if e4 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fe = m.G1
	if fe == 1 {
		g = p
		h = q
		i = z
		j = d
		k = s
		l = f
		n = 3
		goto a
	}
	t = ck
	goto W
aU:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 16
	eD = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	eF = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(an)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(an)+4))
	A = eE
	aU = eH
	aV = eF
	aW = eG
	goto aV
d:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = a5
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a4
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 16
	ck = 0
	goto o
aW:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	ao = eO
	goto aX
aY:
	b3 = 0
	m.StepsLeft = b - 1
	eQ = Fn5612(m, b3, 16, 27865168)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		a1 = A
		a2 = aU
		a3 = aV
		a4 = aW
		a5 = b3
		goto d
	}
	D = eQ
	goto aZ
a0:
	b4 = D + 20
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	b5 = eT & 1
	if b5 != 0 {
		goto bc
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = eU
bd:
	aX = b5
	E = b6
	goto a1
bc:
	b6 = b4
	goto bd
a2:
	m.StepsLeft = b - 1
	eW = Fn8317(m, D)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eX = m.G1
	if eX == b7 {
		a1 = A
		a2 = aX
		a3 = E
		a4 = D
		a5 = b7
		goto d
	}
	b8 = eW
	goto a3
a4:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(E))) = dk
	aY = base.B2i32(A <= 0)
	goto a5
a6:
	if aY != 0 {
		goto n
	}
	aZ = 2
	b9 = 3
	ca = int32(uint32(A) >> (uint(b9) % 32))
	cb = ca | int32(uint32(int32(uint32(A)>>(uint(aZ)%32))|A|ca)>>(uint(aZ)%32))
	cc = 4
	cd = cb | int32(uint32(cb)>>(uint(cc)%32))
	ce = cd | int32(uint32(cd)>>8)
	cf = int32(uint32(ce) >> 16)
	cg = (ce|cf)<<(uint(aZ)%32) + cc
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	ap = cg << (uint(b9) % 32)
	ch = cf
	a0 = E + 12
	goto a7
a8:
	ci = 1
	m.StepsLeft = b - 1
	e1 = Fn5614(m, ci, ap)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == ci {
		a1 = ap
		a2 = ch
		a3 = a0
		a4 = D
		a5 = 2
		goto d
	}
	cj = e1
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(a0))) = cj
	goto n
bb:
	ck = D
	goto o
X:
	a6 = 0
	fg = m.G1
	if fg == 2 {
		goto be
	}
	I = t
	T = p
	J = s
	cl = a6
	cm = a6
bf:
	fq = m.G1
	if fq == 2 {
		goto bg
	}
	a7 = a6
bh:
	fx = m.G1
	if fx == 0 {
		goto bi
	}
	ar = T
	a9 = cl
	U = cm
bj:
	fB = m.G1
	cr = 0
	if base.B2i32(fB == cr)|base.B2i32(a7 == cr) != 0 {
		goto bk
	}
bl:
	fD = m.G1
	if fD == 0 {
		goto bm
	}
	ba = ar
bn:
	fE = m.G1
	if fE == 0 {
		goto bo
	}
bp:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(a7 == 1) != 0 {
		goto bq
	}
e:
	fH = m.G1
	if fH == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fR = m.G1
	if fR == 1 {
		g = p
		h = t
		i = z
		j = d
		k = s
		l = f
		n = 4
		goto a
	}
	cw = cv
	goto Y
be:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 20
	fk = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(S)))
	fm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(S)+16))
	I = fl
	T = fm
	J = fn
	cl = fp
	cm = fo
	goto bf
q:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cu
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = I
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = a9
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	cv = 0
	goto p
bg:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	a7 = fw
	goto bh
bi:
	fy = m.G0
	cn = 16
	a8 = fy - cn
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = I
	co = I + 20
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(I+cn))))
	if fz&1 == 0 {
		goto bs
	}
	cp = co
bt:
	if 174 < uint32(T) {
		goto bu
	}
	cq = T
bv:
	ar = cq
	a9 = cp
	U = a8
	goto bj
bs:
	fA = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = fA
	goto bt
bu:
	cq = int32(uint32(T) >> 4)
	goto bv
bk:
	m.StepsLeft = b - 1
	Fn9990(m, a9, ar, J)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		ct = ar
		cu = 0
		goto q
	}
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = U + 12
	ba = base.B2i32(J == 0)
	goto bn
bo:
	if ba != 0 {
		goto e
	}
	if J&3 != 0 {
		goto e
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5606(m, I, J)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fG = m.G1
	if fG == cs {
		ct = ba
		cu = cs
		goto q
	}
	goto e
br:
	m.G0 = U + 16
	cv = 1
	goto p
Z:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	as = base.B2i32(fT&64 == 0)
	goto aa
ab:
	bb = 0
	fW = m.G1
	if fW == 2 {
		goto bw
	}
	cy = bb
	cz = bb
bx:
	f3 = m.G1
	if f3 == 2 {
		goto by
	}
	cA = bb
bz:
	ga = m.G1
	if ga == 0 {
		goto bA
	}
	at = cy
	au = cz
bB:
	gd = m.G1
	if gd == 0 {
		goto bC
	}
	av = at
bD:
	gf = m.G1
	cD = 0
	if base.B2i32(gf == cD)|base.B2i32(cA == cD) != 0 {
		goto bE
	}
	cE = av
bF:
	bc = cE
r:
	gi = m.G1
	if gi == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gt = m.G1
	if gt == 1 {
		g = as
		h = t
		i = z
		j = d
		k = s
		l = f
		n = 5
		goto a
	}
	B = cG
	goto ac
bw:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 8
	f0 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	cy = f1
	cz = f2
	goto bx
bH:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = av
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = au
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	cG = 0
	goto s
by:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	cA = f9
	goto bz
bA:
	gb = m.G0
	cB = gb - 16
	m.G0 = cB
	gc = *(*int32)(unsafe.Add(a, _consts[17]))
	at = gc
	au = cB
	goto bB
bC:
	if at == 0 {
		goto bI
	}
	ge = *(*int32)(unsafe.Add(a, _consts[18]))
	if ge == 0 {
		bc = at
		goto r
	}
	m.StepsLeft = b - 1
	cC = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cC
	av = cC
	goto bD
bI:
	bc = 28490368
	goto r
bE:
	m.StepsLeft = b - 1
	gg = Fn11147(m, av)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bH
	}
	cE = gg
	goto bF
bG:
	m.G0 = au + 16
	cG = bc
	goto s
ad:
	gv = base.B2i32(B == 0)
	if B == 0 {
		be = gv
		goto f
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(B+72))))
	if cH != 0 {
		be = cH
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B+73))))
	if bd != 0 {
		be = bd
		goto f
	}
	aw = bd
	ax = c + 16
	goto j
f:
	bf = be
	goto ae
af:
	m.StepsLeft = b - 1
	gx = Fn10819(m, c, B)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		g = B
		h = t
		i = bf
		j = d
		k = s
		l = f
		n = 6
		goto a
	}
	cI = gx
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(ax+24))) = t
	if t == 0 {
		r = s
		goto b
	}
	cJ = t & 3
	if cJ != 0 {
		r = s
		goto b
	}
	bg = cJ
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5606(m, c, t)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		g = bg
		h = t
		i = aw
		j = d
		k = s
		l = f
		n = 7
		goto a
	}
	goto ak
am:
	if bh == 0 {
		r = ay
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W+12)))
	v = gE
	goto an
ao:
	m.StepsLeft = b - 1
	gG = Fn10838(m, W, v, c)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		g = F
		h = W
		i = v
		j = d
		k = ay
		l = f
		n = 8
		goto a
	}
	o = gG
	goto ap
aq:
	gJ = *(*int32)(unsafe.Add(a, _consts[39]))
	X = gJ
	goto ar
as:
	cK = gK
	goto at
au:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 9) != 0 {
		goto bJ
	}
	u = X
bK:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(e == 10) != 0 {
		goto bL
	}
	cW = F
bM:
	hr = m.G1
	if hr == 0 {
		goto bN
	}
	aA = cW
bO:
	ht = m.G1
	if ht|aA == 0 {
		aE = c + 16
		goto t
	}
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 11) != 0 {
		goto bP
	}
	G = aA
bQ:
	h2 = m.G1
	if h2 == 0 {
		goto bR
	}
bS:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 12) != 0 {
		goto bT
	}
	c7 = G
bU:
	aE = c7
t:
	h8 = m.G1
	if h8 == 0 {
		goto bV
	}
	bp = aE
bW:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(e == 13) != 0 {
		goto bX
	}
bY:
	ib = m.G1
	if ib == 0 {
		r = o
		goto b
	}
	bq = bp
	c9 = u
	goto av
bJ:
	m.StepsLeft = b - 1
	gM = Fn10013(m, d)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		g = F
		h = X
		i = v
		j = d
		k = o
		l = f
		n = 9
		goto a
	}
	u = gM
	goto bK
bL:
	bi = 0
	gP = m.G1
	if gP == 2 {
		goto bZ
	}
	K = u
	Z = F
	L = o
	cL = bi
	cM = bi
b0:
	gZ = m.G1
	if gZ == 2 {
		goto b1
	}
	bj = bi
b2:
	g6 = m.G1
	if g6 == 0 {
		goto b3
	}
	az = Z
	bl = cL
	aa = cM
b4:
	ha = m.G1
	cR = 0
	if base.B2i32(ha == cR)|base.B2i32(bj == cR) != 0 {
		goto b5
	}
b6:
	hc = m.G1
	if hc == 0 {
		goto b7
	}
	bm = az
b8:
	hd = m.G1
	if hd == 0 {
		goto b9
	}
ca:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(bj == 1) != 0 {
		goto cb
	}
g:
	hg = m.G1
	if hg == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hq = m.G1
	if hq == 1 {
		g = F
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 10
		goto a
	}
	cW = cV
	goto bM
bZ:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 20
	gT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(Y)))
	gV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	K = gU
	Z = gV
	L = gW
	cL = gY
	cM = gX
	goto b0
v:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = cU
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = K
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bl
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 20
	cV = 0
	goto u
b1:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bj = g5
	goto b2
b3:
	g7 = m.G0
	cN = 16
	bk = g7 - cN
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = K
	cO = K + 20
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(K+cN))))
	if g8&1 == 0 {
		goto cd
	}
	cP = cO
ce:
	if 174 < uint32(Z) {
		goto cf
	}
	cQ = Z
cg:
	az = cQ
	bl = cP
	aa = bk
	goto b4
cd:
	g9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = g9
	goto ce
cf:
	cQ = int32(uint32(Z) >> 4)
	goto cg
b5:
	m.StepsLeft = b - 1
	Fn9990(m, bl, az, L)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		cT = az
		cU = 0
		goto v
	}
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aa + 12
	bm = base.B2i32(L == 0)
	goto b8
b9:
	if bm != 0 {
		goto g
	}
	if L&3 != 0 {
		goto g
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5606(m, K, L)
	a = m.M
	b = m.StepsLeft
	cS = 1
	hf = m.G1
	if hf == cS {
		cT = bm
		cU = cS
		goto v
	}
	goto g
cc:
	m.G0 = aa + 16
	cV = 1
	goto u
bN:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aA = base.B2i32(hs&64 == 0)
	goto bO
bP:
	bn = 0
	hv = m.G1
	if hv == 2 {
		goto ch
	}
	cY = bn
	cZ = bn
ci:
	hC = m.G1
	if hC == 2 {
		goto cj
	}
	c0 = bn
ck:
	hJ = m.G1
	if hJ == 0 {
		goto cl
	}
	aB = cY
	aC = cZ
cm:
	hM = m.G1
	if hM == 0 {
		goto cn
	}
	aD = aB
co:
	hO = m.G1
	c3 = 0
	if base.B2i32(hO == c3)|base.B2i32(c0 == c3) != 0 {
		goto cp
	}
	c4 = aD
cq:
	bo = c4
w:
	hR = m.G1
	if hR == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h1 = m.G1
	if h1 == 1 {
		g = aA
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 11
		goto a
	}
	G = c6
	goto bQ
ch:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 8
	hz = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(cX)))
	hB = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cY = hA
	cZ = hB
	goto ci
cs:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aD
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = aC
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	c6 = 0
	goto x
cj:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	c0 = hI
	goto ck
cl:
	hK = m.G0
	c1 = hK - 16
	m.G0 = c1
	hL = *(*int32)(unsafe.Add(a, _consts[17]))
	aB = hL
	aC = c1
	goto cm
cn:
	if aB == 0 {
		goto ct
	}
	hN = *(*int32)(unsafe.Add(a, _consts[18]))
	if hN == 0 {
		bo = aB
		goto w
	}
	m.StepsLeft = b - 1
	c2 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = c2
	aD = c2
	goto co
ct:
	bo = 28490368
	goto w
cp:
	m.StepsLeft = b - 1
	hP = Fn11147(m, aD)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cs
	}
	c4 = hP
	goto cq
cr:
	m.G0 = aC + 16
	c6 = bo
	goto x
bR:
	if G == 0 {
		goto y
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(G+72))))
	if h3 != 0 {
		goto y
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(G+73))))
	if h4 == 0 {
		aE = c + 16
		goto t
	}
y:
	goto bS
bT:
	m.StepsLeft = b - 1
	h6 = Fn10819(m, c, G)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		g = G
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 12
		goto a
	}
	c7 = h6
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(aE+24))) = u
	if u == 0 {
		r = o
		goto b
	}
	c8 = u & 3
	if c8 != 0 {
		r = o
		goto b
	}
	bp = c8
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5606(m, c, u)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		g = bp
		h = u
		i = v
		j = d
		k = o
		l = f
		n = 13
		goto a
	}
	goto bY
aw:
	br = 0
	id = m.G1
	if id == 2 {
		goto cu
	}
	N = d
	ad = bq
	O = o
	da = br
	db = br
cv:
	io = m.G1
	if io == 2 {
		goto cw
	}
	bs = br
cx:
	iv = m.G1
	if iv == 0 {
		goto cy
	}
	aF = ad
	bu = da
	ae = db
cz:
	iz = m.G1
	dg = 0
	if base.B2i32(iz == dg)|base.B2i32(bs == dg) != 0 {
		goto cA
	}
cB:
	iB = m.G1
	if iB == 0 {
		goto cC
	}
	bv = aF
cD:
	iC = m.G1
	if iC == 0 {
		goto cE
	}
cF:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(bs == 1) != 0 {
		goto cG
	}
h:
	iF = m.G1
	if iF == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	iP = m.G1
	if iP == 1 {
		g = bq
		h = c9
		i = v
		j = d
		k = o
		l = f
		n = 14
		goto a
	}
	goto ax
cu:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 20
	ii = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(ac)))
	ik = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	il = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	im = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	in = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	N = ij
	ad = ik
	O = il
	da = in
	db = im
	goto cv
A:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = dj
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(af))) = N
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bu
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 20
	goto z
cw:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	bs = iu
	goto cx
cy:
	iw = m.G0
	dc = 16
	bt = iw - dc
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = N
	dd = N + 20
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(N+dc))))
	if ix&1 == 0 {
		goto cI
	}
	de = dd
cJ:
	if 174 < uint32(ad) {
		goto cK
	}
	df = ad
cL:
	aF = df
	bu = de
	ae = bt
	goto cz
cI:
	iy = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = iy
	goto cJ
cK:
	df = int32(uint32(ad) >> 4)
	goto cL
cA:
	m.StepsLeft = b - 1
	Fn9990(m, bu, aF, O)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		di = aF
		dj = 0
		goto A
	}
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ae + 12
	bv = base.B2i32(O == 0)
	goto cD
cE:
	if bv != 0 {
		goto h
	}
	if O&3 != 0 {
		goto h
	}
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn5606(m, N, O)
	a = m.M
	b = m.StepsLeft
	dh = 1
	iE = m.G1
	if iE == dh {
		di = bv
		dj = dh
		goto A
	}
	goto h
cH:
	m.G0 = ae + 16
	goto z
ay:
	m.G0 = Q + 16
	m.StepsLeft = b
	return r
}
func Fn11194(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ew, ex, ey, ez, eA, aj, eB, eC, eD, bI, bJ, ak, eE, eF, eG int32
	var eH, eI, eJ, eK, c, eL, bK, bL, eM, eN, eO, bM, O, v, eP, bN int32
	var w, eQ, eR, eS, eT, eU, eV, eW, k, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, bO, e5, e6, bP, al, e7, am, bQ, an, ao, e8, bR, e9, bS, x int32
	var fa, fb, fc, fd, fe, bT, ff, fg, fh, fi, fj, ap, fk, y, fl, P int32
	var z, aq, bU, bV, bW, fm, bX, bY, bZ, b0, b1, ar, b2, b3, b4, b5 int32
	var fn, b6, as, Q, at, fo, b7, fp, au, b8, av, A, fq, B, fr, fs int32
	var ft, fu, fv, fw, fx, l, fy, fz, fA, fB, fC, fD, fE, fF, b9, fG int32
	var fH, ca, aw, fI, ax, cb, ay, az, fJ, cc, fK, cd, C, fL, fM, fN int32
	var fO, fP, ce, fQ, fR, fS, fT, fU, aA, cf, fV, D, fW, R, E, aB int32
	var cg, ch, ci, fX, cj, ck, cl, cm, cn, aC, co, cp, cq, cr, fY, cs int32
	var aD, aE, ct, cu, cv, cw, aF, aG, r, fZ, F, f0, f1, f2, f3, f4 int32
	var f5, f6, n, f7, f8, f9, ga, gb, gc, gd, ge, cx, gf, gg, cy, aH int32
	var gh, aI, cz, aJ, aK, gi, cA, gj, cB, G, gk, gl, gm, gn, gp, cC int32
	var gq, gr, gs, gt, gu, aL, gv, S, gw, T, H, aM, cD, cE, cF, gx int32
	var cG, cH, cI, cJ, cK, aN, cL, cM, cN, cO, gy, cP, aO, U, aP, gz int32
	var cQ, gA, cR, aQ, aR, V, gB, I, gC, gD, gE, gF, gG, gH, gI, o int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, cS, gR, gS, cT, aS, gT, aT, cU int32
	var aU, aV, gU, cV, gV, cW, J, gW, gX, gY, gZ, g0, cX, g1, g2, g3 int32
	var g4, g5, aW, g6, W, g7, X, K, aX, cY, cZ, c0, g8, c1, c2, c3 int32
	var c4, c5, aY, c6, c7, c8, c9, g9, da, aZ, Y, a0, ha, db, hb, dc int32
	var a1, a2, a3, i, hc, a4, hd, he, hf, hg, hh, dd, hi, hj, de, df int32
	var hk, hl, hm, hn, ho, hp, hq, dg, hr, dh, hs, ht, di, dj, dk, hu int32
	var dl, Z, dm, hv, aa, a5, hw, dn, hx, hy, hz, a6, do, dp, dq, dr int32
	var hA, hB, hC, hD, hE, hF, ds, hG, hH, hI, hJ, hK, hL, a7, hM, hN int32
	var dt, hO, du, a8, j, hP, dv, hQ, hR, hS, hT, hU, a9, hV, hW, hX int32
	var p, s, dw, hY, hZ, h0, h1, h2, h3, h4, dx, h5, ba, h6, bb, dy int32
	var dz, dA, dB, dC, dD, dE, ab, bc, h7, dF, dG, h8, h9, dH, ia, ib int32
	var ic, id, ie, ig, ih, ii, bd, ij, ik, il, dI, im, be, in, dJ, io int32
	var ip, iq, ir, is, dK, it, iu, ac, bf, iv, iw, ix, iy, iz, iA, iB int32
	var iC, dL, iD, iE, dM, iF, iG, iH, iI, iJ, iK, iL, dN, iM, iN, iO int32
	var dO, iP, bg, iQ, dP, iR, iS, iT, iU, iV, dQ, iW, iX, ad, bh, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, dR, i6, i7, dS, i8, i9, ja, jb, jc int32
	var jd, je, dT, jf, jg, jh, dU, ji, bi, jj, bj, jk, jl, jm, jn, jo int32
	var bk, jp, jq, jr, h, q, dV, js, jt, ju, jv, jw, jx, jy, bl, jz int32
	var ae, jA, dW, dX, af, dY, jB, dZ, jC, jD, d0, d1, d2, bm, ag, jE int32
	var d3, jF, jG, ah, jH, bn, d4, jI, d5, jJ, d6, d7, jK, jL, bo, jM int32
	var d8, jN, jO, d9, ea, eb, ec, jP, jQ, jR, jS, jT, jU, bp, jV, jW int32
	var jX, ed, jY, bq, jZ, j0, ee, j1, j2, br, j3, ef, bs, j4, bt, j5 int32
	var j6, j7, j8, bu, j9, ka, kb, kc, bv, bw, kd, bx, ke, kf, kg, kh int32
	var ki, eg, kj, kk, by, bz, kl, km, kn, ko, kp, kq, kr, bA, ks, eh int32
	var kt, ku, bB, kv, kw, ei, kx, t, ky, ej, ek, kz, kA, kB, kC, kD int32
	var kE, el, kF, kG, kH, em, kI, ai, kJ, kK, bC, kL, kM, kN, kO, kP int32
	var en, kQ, kR, bD, bE, kS, kT, kU, kV, kW, kX, kY, bF, kZ, eo, k0 int32
	var k1, bG, k2, k3, ep, k4, u, k5, eq, er, k6, k7, k8, k9, la, lb int32
	var es, lc, ld, le, et, lf, eu, lg, d, e, f, g, lh, li, lj, lk int32
	var ll, lm, bH, ln, lo, lp int32
	var L, ev int64
	_, _ = eM, j8
	N = 0
	ew = m.G1
	if ew == 2 {
		goto D
	}
	bI = N
	bJ = N
	ak = N
E:
	eE = m.G1
	if eE == 2 {
		goto F
	}
	c = N
G:
	eL = m.G1
	if eL == 0 {
		goto H
	}
	O = bI
	v = bJ
I:
	eP = m.G1
	bN = 0
	if base.B2i32(eP == bN)|base.B2i32(c == bN) != 0 {
		goto J
	}
	y = ak
K:
	fl = m.G1
	if fl == 0 {
		goto L
	}
	av = O
	A = y
M:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(c == 1) != 0 {
		goto N
	}
	D = av
O:
	fW = m.G1
	if fW == 0 {
		goto P
	}
	aG = D
	r = v
Q:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(c == 2) != 0 {
		goto R
	}
	S = aG
S:
	gw = m.G1
	if gw == 0 {
		goto T
	}
	aR = S
	V = A
U:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(c == 3) != 0 {
		goto V
	}
	W = aR
W:
	g7 = m.G1
	if g7 == 0 {
		goto X
	}
	a3 = W
	i = V
Y:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(c == 4) != 0 {
		goto Z
	}
aa:
	hK = m.G1
	if hK == 0 {
		goto ab
	}
	a8 = a3
	j = r
ac:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(c == 5) != 0 {
		goto ad
	}
	be = a8
ae:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(c == 6) != 0 {
		goto af
	}
	bg = be
ag:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(c == 7) != 0 {
		goto ah
	}
	bi = bg
ai:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(c == 8) != 0 {
		goto aj
	}
	bq = bi
ak:
	jZ = m.G1
	if jZ == 0 {
		goto al
	}
am:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(c == 9) != 0 {
		goto an
	}
	br = bq
ao:
	j3 = m.G1
	if j3 == 0 {
		goto ap
	}
	bt = br
aq:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(c == 10) != 0 {
		goto ar
	}
as:
	j7 = m.G1
	if j7 == 0 {
		goto at
	}
	bv = bt
	bw = j
au:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(c == 11) != 0 {
		goto av
	}
	ai = bv
aw:
	kJ = m.G1
	if kJ == 0 {
		goto ax
	}
ay:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(c == 12) != 0 {
		goto az
	}
	eu = ai
aA:
	lg = m.G1
	if lg == 0 {
		goto aB
	}
aC:
	m.StepsLeft = b
	return
D:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aj)))
	eC = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bI = eB
	bJ = eD
	ak = eC
	goto E
a:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = g
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = d
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = f
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 12
	m.StepsLeft = b
	return
F:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	c = eK
	goto G
H:
	bK = 28509440
	*(*int32)(unsafe.Add(a, _consts[61])) = bK
	bL = 28509432
	*(*int32)(unsafe.Add(a, _consts[62])) = bL
	*(*int32)(unsafe.Add(a, _consts[63])) = bL
	*(*int32)(unsafe.Add(a, _consts[64])) = bK
	*(*int32)(unsafe.Add(a, _consts[65])) = -1
	eM = 28509624
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	eO = eN | 4
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(eO)
	bM = 524288
	O = bM
	v = bM
	goto I
J:
	w = 0
	eQ = m.G1
	if eQ == 2 {
		goto aD
	}
	k = 25319042
aE:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto aF
	}
	bO = w
aG:
	if base.B2i32(eX == 0)|base.B2i32(bO == 0) != 0 {
		goto aH
	}
aI:
	e6 = m.G1
	if e6 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fk = m.G1
	if fk == 1 {
		d = O
		e = v
		f = ak
		g = 0
		goto a
	}
	y = ap
	goto K
aD:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	k = eW
	goto aE
aK:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + bT
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = k
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + bT
	ap = 0
	goto f
aF:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bO = e4
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn12505(m)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto aK
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	bP = Fn12668(m, k, 61)
	a = m.M
	b = m.StepsLeft
	if k == bP {
		goto aL
	}
	al = bP - k
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(al+k))))
	if e7 != 0 {
		x = w
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[67]))
	if am == 0 {
		x = w
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if bQ == 0 {
		x = w
		goto b
	}
	an = bQ
	ao = am + 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e8 = Fn12678(m, k, an, al)
	a = m.M
	b = m.StepsLeft
	if e8 == 0 {
		goto aN
	}
aO:
	bS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bS != 0 {
		an = bS
		ao = ao + 4
		goto aM
	}
	x = w
b:
	ap = x
	goto f
aL:
	ap = 0
	goto f
aP:
	x = bR + 1
	goto b
aN:
	bR = an + al
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if e9 == 61 {
		goto aP
	}
	goto aO
L:
	if y != 0 {
		goto aQ
	}
	au = O
	b8 = y
aR:
	*(*int32)(unsafe.Add(a, _consts[68])) = au
	av = au
	A = b8
	goto M
aQ:
	P = y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = P + 1
	aq = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	bU = aq & 255
	if bU == 32 {
		P = z
		goto k
	}
	if 4294967290 < uint32(aq-14) {
		P = z
		goto k
	}
	bV = 1
	switch bU - 43 {
	case 0:
		bW = bV
		goto l
	default:
	case 2:
		goto aS
	}
	bX = z - 1
	bY = aq
	bZ = bV
aT:
	b0 = 0
	b1 = bY - 48
	if uint32(b1) <= 9 {
		goto aU
	}
	as = b0
aV:
	if bZ != 0 {
		goto aW
	}
	Q = as
aX:
	at = 8192
	fo = base.B2i32(at < Q)
	if at < Q {
		goto aY
	}
	b7 = at
aZ:
	fp = base.I32_div_s(b7+4095, int32(4096))
	au = fp << 12
	b8 = fo
	goto aR
l:
	fm = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	bX = z
	bY = fm
	bZ = bW
	goto aT
aS:
	bW = 0
	goto l
aU:
	ar = bX + 1
	b2 = b1
	b3 = b0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = 10
	b5 = b3*b4 - b2
	fn = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	b6 = fn - 48
	if uint32(b6) < uint32(b4) {
		ar = ar + 1
		b2 = b6
		b3 = b5
		goto a0
	}
	as = b5
	goto aV
aW:
	Q = 0 - as
	goto aX
aY:
	b7 = Q
	goto aZ
N:
	B = 0
	fr = m.G1
	if fr == 2 {
		goto a1
	}
	l = 25319098
a2:
	fy = m.G1
	fz = m.G1
	if fz == 2 {
		goto a3
	}
	b9 = B
a4:
	if base.B2i32(fy == 0)|base.B2i32(b9 == 0) != 0 {
		goto a5
	}
a6:
	fH = m.G1
	if fH == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cf = 1
	fV = m.G1
	if fV == cf {
		d = av
		e = v
		f = A
		g = cf
		goto a
	}
	D = aA
	goto O
a1:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	l = fx
	goto a2
a8:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = 0
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	ce = 4
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + ce
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = l
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + ce
	aA = 0
	goto g
a3:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	b9 = fF
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn12505(m)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto a8
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	ca = Fn12668(m, l, 61)
	a = m.M
	b = m.StepsLeft
	if l == ca {
		goto a9
	}
	aw = ca - l
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aw+l))))
	if fI != 0 {
		C = B
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[67]))
	if ax == 0 {
		C = B
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cb == 0 {
		C = B
		goto c
	}
	ay = cb
	az = ax + 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fJ = Fn12678(m, l, ay, aw)
	a = m.M
	b = m.StepsLeft
	if fJ == 0 {
		goto bb
	}
bc:
	cd = *(*int32)(unsafe.Add(a, uint32(az)))
	if cd != 0 {
		ay = cd
		az = az + 4
		goto ba
	}
	C = B
c:
	aA = C
	goto g
a9:
	aA = 0
	goto g
bd:
	C = cc + 1
	goto c
bb:
	cc = ay + aw
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if fK == 61 {
		goto bd
	}
	goto bc
P:
	if D != 0 {
		goto be
	}
	cw = D
	aF = v
bf:
	*(*int32)(unsafe.Add(a, _consts[69])) = aF
	aG = cw
	r = aF
	goto Q
be:
	R = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = R + 1
	aB = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	cg = aB & 255
	if cg == 32 {
		R = E
		goto m
	}
	if 4294967290 < uint32(aB-14) {
		R = E
		goto m
	}
	ch = 1
	switch cg - 43 {
	case 0:
		ci = ch
		goto n
	default:
	case 2:
		goto bg
	}
	cj = E - 1
	ck = aB
	cl = ch
bh:
	cm = 0
	cn = ck - 48
	if uint32(cn) <= 9 {
		goto bi
	}
	aD = cm
bj:
	if cl != 0 {
		goto bk
	}
	aE = aD
bl:
	ct = 65536
	if ct < aE {
		goto bm
	}
	cu = ct
bn:
	cv = base.I32_div_s(cu+4095, int32(4096))
	cw = cv
	aF = cv << 12
	goto bf
n:
	fX = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	cj = E
	ck = fX
	cl = ci
	goto bh
bg:
	ci = 0
	goto n
bi:
	aC = cj + 1
	co = cn
	cp = cm
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = 10
	cr = cp*cq - co
	fY = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	cs = fY - 48
	if uint32(cs) < uint32(cq) {
		aC = aC + 1
		co = cs
		cp = cr
		goto bo
	}
	aD = cr
	goto bj
bk:
	aE = 0 - aD
	goto bl
bm:
	cu = aE
	goto bn
R:
	F = 0
	f0 = m.G1
	if f0 == 2 {
		goto bp
	}
	n = 25319017
bq:
	f7 = m.G1
	f8 = m.G1
	if f8 == 2 {
		goto br
	}
	cx = F
bs:
	if base.B2i32(f7 == 0)|base.B2i32(cx == 0) != 0 {
		goto bt
	}
bu:
	gg = m.G1
	if gg == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gv = m.G1
	if gv == 1 {
		d = aG
		e = r
		f = A
		g = 2
		goto a
	}
	S = aL
	goto S
bp:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	n = f6
	goto bq
bw:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cC = 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + cC
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = n
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + cC
	aL = 0
	goto h
br:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	cx = ge
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn12505(m)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		goto bw
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	cy = Fn12668(m, n, 61)
	a = m.M
	b = m.StepsLeft
	if n == cy {
		goto bx
	}
	aH = cy - n
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aH+n))))
	if gh != 0 {
		G = F
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[67]))
	if aI == 0 {
		G = F
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cz == 0 {
		G = F
		goto d
	}
	aJ = cz
	aK = aI + 4
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gi = Fn12678(m, n, aJ, aH)
	a = m.M
	b = m.StepsLeft
	if gi == 0 {
		goto bz
	}
bA:
	cB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cB != 0 {
		aJ = cB
		aK = aK + 4
		goto by
	}
	G = F
d:
	aL = G
	goto h
bx:
	aL = 0
	goto h
bB:
	G = cA + 1
	goto d
bz:
	cA = aJ + aH
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if gj == 61 {
		goto bB
	}
	goto bA
T:
	if S != 0 {
		goto bC
	}
	cR = A
	aQ = 65536
bD:
	*(*int32)(unsafe.Add(a, _consts[70])) = aQ
	aR = aQ
	V = cR
	goto U
bC:
	T = S
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = T + 1
	aM = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	cD = aM & 255
	if cD == 32 {
		T = H
		goto o
	}
	if 4294967290 < uint32(aM-14) {
		T = H
		goto o
	}
	cE = 1
	switch cD - 43 {
	case 0:
		cF = cE
		goto p
	default:
	case 2:
		goto bE
	}
	cG = H - 1
	cH = aM
	cI = cE
bF:
	cJ = 0
	cK = cH - 48
	if uint32(cK) <= 9 {
		goto bG
	}
	aO = cJ
bH:
	if cI != 0 {
		goto bI
	}
	U = aO
bJ:
	aP = 8192
	gz = base.B2i32(aP < U)
	if aP < U {
		goto bK
	}
	cQ = aP
bL:
	gA = base.I32_div_s(cQ+4095, int32(4096))
	cR = gz
	aQ = gA << 12
	goto bD
p:
	gx = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	cG = H
	cH = gx
	cI = cF
	goto bF
bE:
	cF = 0
	goto p
bG:
	aN = cG + 1
	cL = cK
	cM = cJ
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 10
	cO = cM*cN - cL
	gy = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	cP = gy - 48
	if uint32(cP) < uint32(cN) {
		aN = aN + 1
		cL = cP
		cM = cO
		goto bM
	}
	aO = cO
	goto bH
bI:
	U = 0 - aO
	goto bJ
bK:
	cQ = U
	goto bL
V:
	I = 0
	gC = m.G1
	if gC == 2 {
		goto bN
	}
	o = 25319068
bO:
	gJ = m.G1
	gK = m.G1
	if gK == 2 {
		goto bP
	}
	cS = I
bQ:
	if base.B2i32(gJ == 0)|base.B2i32(cS == 0) != 0 {
		goto bR
	}
bS:
	gS = m.G1
	if gS == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g6 = m.G1
	if g6 == 1 {
		d = aR
		e = r
		f = V
		g = 3
		goto a
	}
	W = aW
	goto W
bN:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	o = gI
	goto bO
bU:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	cX = 4
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + cX
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = o
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + cX
	aW = 0
	goto i
bP:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cS = gQ
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn12505(m)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto bU
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	cT = Fn12668(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == cT {
		goto bV
	}
	aS = cT - o
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+o))))
	if gT != 0 {
		J = I
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, _consts[67]))
	if aT == 0 {
		J = I
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cU == 0 {
		J = I
		goto e
	}
	aU = cU
	aV = aT + 4
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gU = Fn12678(m, o, aU, aS)
	a = m.M
	b = m.StepsLeft
	if gU == 0 {
		goto bX
	}
bY:
	cW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cW != 0 {
		aU = cW
		aV = aV + 4
		goto bW
	}
	J = I
e:
	aW = J
	goto i
bV:
	aW = 0
	goto i
bZ:
	J = cV + 1
	goto e
bX:
	cV = aU + aS
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if gV == 61 {
		goto bZ
	}
	goto bY
X:
	if W != 0 {
		goto b0
	}
	dc = V
	a1 = 262144
b1:
	*(*int32)(unsafe.Add(a, _consts[71])) = a1
	if r == 0 {
		goto b2
	}
b3:
	if a1 == 0 {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, _consts[40])) = 28509424
	m.StepsLeft = b - 1
	Fn10035(m, 28506872)
	a = m.M
	b = m.StepsLeft
	a2 = 28472376
	*(*int32)(unsafe.Add(a, _consts[39])) = a2
	*(*int32)(unsafe.Add(a, _consts[72])) = a2
	a3 = a2
	i = dc
	goto Y
b0:
	X = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = X + 1
	aX = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	cY = aX & 255
	if cY == 32 {
		X = K
		goto q
	}
	if 4294967290 < uint32(aX-14) {
		X = K
		goto q
	}
	cZ = 1
	switch cY - 43 {
	case 0:
		c0 = cZ
		goto r
	default:
	case 2:
		goto b6
	}
	c1 = K - 1
	c2 = aX
	c3 = cZ
b7:
	c4 = 0
	c5 = c2 - 48
	if uint32(c5) <= 9 {
		goto b8
	}
	aZ = c4
b9:
	if c3 != 0 {
		goto ca
	}
	Y = aZ
cb:
	a0 = 65536
	ha = base.B2i32(a0 < Y)
	if a0 < Y {
		goto cc
	}
	db = a0
cd:
	hb = base.I32_div_s(db+4095, int32(4096))
	dc = ha
	a1 = hb << 12
	goto b1
r:
	g8 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	c1 = K
	c2 = g8
	c3 = c0
	goto b7
b6:
	c0 = 0
	goto r
b8:
	aY = c1 + 1
	c6 = c5
	c7 = c4
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 10
	c9 = c7*c8 - c6
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	da = g9 - 48
	if uint32(da) < uint32(c8) {
		aY = aY + 1
		c6 = da
		c7 = c9
		goto ce
	}
	aZ = c9
	goto b9
ca:
	Y = 0 - aZ
	goto cb
cc:
	db = Y
	goto cd
b2:
	*(*int32)(unsafe.Add(a, _consts[69])) = 4096
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[71])) = 4096
	goto b5
Z:
	a4 = 0
	hd = m.G1
	if hd == 2 {
		goto cf
	}
	de = a4
	df = a4
cg:
	hk = m.G1
	if hk == 2 {
		goto ch
	}
	dg = a4
ci:
	hr = m.G1
	if hr == 0 {
		goto cj
	}
	aa = de
	a5 = df
ck:
	hw = m.G1
	dn = 0
	if base.B2i32(hw == dn)|base.B2i32(dg == dn) != 0 {
		goto cl
	}
cm:
	hy = m.G1
	if hy == 0 {
		goto cn
	}
s:
	hJ = m.G1
	if hJ == 1 {
		d = a3
		e = r
		f = i
		g = 4
		goto a
	}
	goto aa
cf:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 8
	hh = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(dd)))
	hj = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = hi
	df = hj
	goto cg
co:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aa
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = a5
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 8
	goto s
ch:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	dg = hq
	goto ci
cj:
	dh = 0
	hs = *(*int32)(unsafe.Add(a, _consts[40]))
	ht = *(*int32)(unsafe.Add(a, _consts[73]))
	if ht == dh {
		goto cp
	}
cq:
	m.StepsLeft = b - 1
	Z = Fn12694(m, 1, 1408)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto cr
	}
cs:
	dm = hs + 32
	hv = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(hv+328))) = Z
	aa = Z
	a5 = dm
	goto ck
cp:
	m.StepsLeft = b - 1
	Fn10035(m, 28501664)
	a = m.M
	b = m.StepsLeft
	L = 0
	*(*int64)(unsafe.Add(a, _consts[74])) = L
	di = 28501672
	*(*int32)(unsafe.Add(a, _consts[75])) = di
	*(*int32)(unsafe.Add(a, _consts[76])) = di
	*(*int64)(unsafe.Add(a, _consts[77])) = L
	*(*int64)(unsafe.Add(a, _consts[78])) = L
	*(*int64)(unsafe.Add(a, _consts[79])) = L
	*(*int32)(unsafe.Add(a, _consts[80])) = -1
	*(*int64)(unsafe.Add(a, _consts[81])) = L
	dj = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = dj
	m.StepsLeft = b - 1
	dk = Fn12558(m, 30)
	a = m.M
	b = m.StepsLeft
	if dj < dk {
		goto ct
	}
	dl = dh
cu:
	*(*int32)(unsafe.Add(a, _consts[73])) = 28501664
	*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(dl)
	goto cq
ct:
	hu = base.I32_rem_u_s(int32(65536), dk)
	dl = base.B2i32(hu == 0)
	goto cu
cr:
	m.StepsLeft = b - 1
	Fn10035(m, Z+1352)
	a = m.M
	b = m.StepsLeft
	goto cs
cl:
	m.StepsLeft = b - 1
	Fn5590(m, aa)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto co
	}
	goto cm
cn:
	hz = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(aa+1404))) = hz
	a6 = *(*int32)(unsafe.Add(a, _consts[84]))
	do = a6 & -3
	dp = 0
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(base.B2i32(do != dp))
	if do != 0 {
		goto cv
	}
	dq = dp
cw:
	if a6&1 != 0 {
		goto cx
	}
	dr = dq
cy:
	*(*int32)(unsafe.Add(a, _consts[86])) = dr
	goto s
cv:
	dq = 6
	goto cw
cx:
	dr = a6
	goto cy
ab:
	hL = m.G0
	a7 = hL - 16
	m.G0 = a7
	hM = *(*int32)(unsafe.Add(a, _consts[39]))
	if hM == 0 {
		goto cz
	}
cA:
	m.G0 = a7 + 16
	dt = 0
	hO = *(*int32)(unsafe.Add(a, _consts[72]))
	du = hO + 324
	*(*int32)(unsafe.Add(a, uint32(du))) = dt
	a8 = du
	j = dt
	goto ac
cz:
	m.StepsLeft = b - 1
	hN = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = hN
	goto cA
ad:
	dv = 0
	hQ = m.G1
	if hQ == 2 {
		goto cB
	}
	p = 28510076
	s = 16
	dw = dv
cC:
	hY = m.G1
	if hY == 2 {
		goto cD
	}
	dx = dv
cE:
	h5 = m.G1
	if h5 == 0 {
		goto cF
	}
	ba = dw
cG:
	h6 = m.G1
	if h6 == 0 {
		goto cH
	}
	ab = s
	bc = ba
cI:
	h7 = m.G1
	dF = 0
	if base.B2i32(h7 == dF)|base.B2i32(dx == dF) != 0 {
		goto cJ
	}
	dH = ab
cK:
	ia = m.G1
	if ia == 0 {
		goto cL
	}
t:
	ib = m.G1
	if ib == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	im = m.G1
	if im == 1 {
		d = a8
		e = j
		f = i
		g = 5
		goto a
	}
	be = dI
	goto ae
cB:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 12
	hU = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(a9)))
	hW = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	p = hV
	s = hW
	dw = hX
	goto cC
cN:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = p
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = bc
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 12
	dI = 0
	goto u
cD:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	dx = h4
	goto cE
cF:
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ev
	*(*int64)(unsafe.Add(a, uint32(p))) = ev
	ba = base.B2i32(s <= 0)
	goto cG
cH:
	if ba != 0 {
		goto t
	}
	bb = 2
	dy = 3
	dz = int32(uint32(s) >> (uint(dy) % 32))
	dA = dz | int32(uint32(int32(uint32(s)>>(uint(bb)%32))|s|dz)>>(uint(bb)%32))
	dB = 4
	dC = dA | int32(uint32(dA)>>(uint(dB)%32))
	dD = dC | int32(uint32(dC)>>8)
	dE = (dD|int32(uint32(dD)>>16))<<(uint(bb)%32) + dB
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	ab = dE << (uint(dy) % 32)
	bc = p + 12
	goto cI
cJ:
	dG = 1
	m.StepsLeft = b - 1
	h8 = Fn5614(m, dG, ab)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == dG {
		goto cN
	}
	dH = h8
	goto cK
cL:
	*(*int32)(unsafe.Add(a, uint32(bc))) = dH
	goto t
cM:
	dI = p
	goto u
af:
	dJ = 0
	io = m.G1
	if io == 2 {
		goto cO
	}
	ac = 28510092
	bf = dJ
cP:
	iv = m.G1
	iw = m.G1
	if iw == 2 {
		goto cQ
	}
	dL = dJ
cR:
	if base.B2i32(iv == 0)|base.B2i32(dL == 0) != 0 {
		goto cS
	}
	dM = ac
cT:
	iF = m.G1
	if iF == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iP = m.G1
	if iP == 1 {
		d = be
		e = j
		f = i
		g = 6
		goto a
	}
	bg = dO
	goto ag
cO:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 8
	is = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(is)))
	it = *(*int32)(unsafe.Add(a, uint32(dK)))
	iu = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	ac = it
	bf = iu
	goto cP
cV:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ac
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = bf
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 8
	dO = 0
	goto v
cQ:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	dL = iC
	goto cR
cS:
	m.StepsLeft = b - 1
	iD = Fn9367(m, ac, 27863776, bf)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		goto cV
	}
	dM = iD
	goto cT
cU:
	dO = dM
	goto v
ah:
	dP = 0
	iR = m.G1
	if iR == 2 {
		goto cW
	}
	ad = 28509660
	bh = dP
cX:
	iY = m.G1
	iZ = m.G1
	if iZ == 2 {
		goto cY
	}
	dR = dP
cZ:
	if base.B2i32(iY == 0)|base.B2i32(dR == 0) != 0 {
		goto c0
	}
	dS = ad
c1:
	i8 = m.G1
	if i8 == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ji = m.G1
	if ji == 1 {
		d = bg
		e = j
		f = i
		g = 7
		goto a
	}
	bi = dU
	goto ai
cW:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 8
	iV = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	iX = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	ad = iW
	bh = iX
	goto cX
c3:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ad
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = bh
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	dU = 0
	goto w
cY:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	dR = i5
	goto cZ
c0:
	m.StepsLeft = b - 1
	i6 = Fn9367(m, ad, 27863784, bh)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto c3
	}
	dS = i6
	goto c1
c2:
	dU = dS
	goto w
aj:
	bj = 0
	jk = m.G1
	if jk == 2 {
		goto c4
	}
	h = 28510116
	q = bj
	dV = bj
c5:
	js = m.G1
	if js == 2 {
		goto c6
	}
	bl = bj
c7:
	jz = m.G1
	if jz != 0 {
		goto c8
	}
	ae = base.B2i32(134217728 <= uint32(q))
c9:
	jA = m.G1
	if jA == 0 {
		goto da
	}
	bm = q
	ag = ae
db:
	jE = m.G1
	d3 = 0
	if base.B2i32(jE == d3)|base.B2i32(bl == d3) != 0 {
		goto dc
	}
	ah = bm
dd:
	jH = m.G1
	if jH == 0 {
		goto de
	}
	d6 = ah
	d7 = ag
df:
	jK = m.G1
	if jK == 0 {
		goto dg
	}
	bo = h
dh:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(bl == 1) != 0 {
		goto di
	}
dj:
	jO = m.G1
	if jO == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jY = m.G1
	if jY == 1 {
		d = bi
		e = j
		f = i
		g = 8
		goto a
	}
	bq = ed
	goto ak
c4:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 12
	jo = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(bk)))
	jq = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	h = jp
	q = jr
	dV = jq
	goto c5
y:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = ec
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = d9
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = eb
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 12
	ed = 0
	goto x
c6:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	bl = jy
	goto c7
c8:
	ae = dV
	goto c9
da:
	if ae != 0 {
		d6 = q
		d7 = ae
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 27863776
	dW = 32 - base.I32_clz(q)
	dX = 2
	if uint32(dX) < uint32(dW) {
		goto dl
	}
	af = dX
dm:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(af)
	dY = af << 3
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(dY)+uint32(_consts[87]))))
	*(*uint16)(unsafe.Add(a, uint32(h+1))) = uint16(jB)
	dZ = int32(8) << (uint(af) % 32)
	jC = base.B2i32(uint32(q) < 16)
	if uint32(q) < 16 {
		goto dn
	}
	jD = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[38])))
	d0 = jD << 2
	d1 = d0
	d2 = int32(int64(dZ) + int64(d0))
do:
	bm = d1
	ag = d2
	goto db
dl:
	af = dW
	goto dm
dn:
	d1 = jC
	d2 = dZ
	goto do
dc:
	m.StepsLeft = b - 1
	jF = Fn5775(m, ag)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		d9 = h
		ea = bm
		eb = ag
		ec = 0
		goto y
	}
	ah = jF
	goto dd
de:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ah
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(bn) < 5 {
		goto j
	}
	d4 = int32(int64(int32(8)<<(uint(bn)%32)) + int64(ah))
	if d4 == 0 {
		goto j
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bn<<3)+uint32(_consts[38])))
	d5 = jI << 2
	if d5 == 0 {
		goto j
	}
	base.MemoryFill(m, d4, int32(0), d5)
j:
	jJ = 0
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(jJ)
	ed = h
	goto x
dg:
	jL = *(*int32)(unsafe.Add(a, _consts[43]))
	bo = jL
	goto dh
di:
	m.StepsLeft = b - 1
	Fn5036(m, bo, 25252436, 0)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	jN = m.G1
	if jN == d8 {
		d9 = bo
		ea = d6
		eb = d7
		ec = d8
		goto y
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, _consts[88])) = 3
	goto am
an:
	ee = 1
	m.StepsLeft = b - 1
	j1 = Fn5614(m, ee, 64)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == ee {
		d = bq
		e = j
		f = i
		g = 9
		goto a
	}
	br = j1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[89])) = br
	ef = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ef
	bs = *(*int32)(unsafe.Add(a, _consts[91]))
	if bs == 0 {
		goto dp
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	Fn11092(m, bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j4+228))) = bs
dp:
	*(*int32)(unsafe.Add(a, _consts[92])) = 28472776
	m.StepsLeft = b - 1
	Fn10035(m, 28498936)
	a = m.M
	b = m.StepsLeft
	bt = ef
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn11171(m, 28472776, 0, 28509424)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		d = bt
		e = j
		f = i
		g = 10
		goto a
	}
	goto as
at:
	j8 = 28472800
	bu = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[22])) = bu
	j9 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(j9+228))) = bu
	ka = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	kb = Fn12358(m)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(kc+100))) = kb
	*(*int32)(unsafe.Add(a, _consts[94])) = -1
	bv = ka
	bw = bu
	goto au
av:
	bx = 0
	ke = m.G1
	if ke == 2 {
		goto dq
	}
	by = bx
	bz = bx
dr:
	kl = m.G1
	if kl == 2 {
		goto ds
	}
	bA = bx
dt:
	ks = m.G1
	eh = 0
	if base.B2i32(ks == eh)|base.B2i32(bA == eh) != 0 {
		goto du
	}
	bB = bz
dv:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(bA == 1) != 0 {
		goto dw
	}
	t = by
dx:
	ky = m.G1
	if ky == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kI = m.G1
	if kI == 1 {
		d = bv
		e = bw
		f = i
		g = 11
		goto a
	}
	ai = em
	goto aw
dq:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 8
	ki = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(eg)))
	kk = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	by = kj
	bz = kk
	goto dr
A:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = ek
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(el))) = by
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ej
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 8
	em = 0
	goto z
ds:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	bA = kr
	goto dt
du:
	m.StepsLeft = b - 1
	kt = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		ej = bz
		ek = 0
		goto A
	}
	bB = kt
	goto dv
dw:
	m.StepsLeft = b - 1
	kw = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	ei = 1
	kx = m.G1
	if kx == ei {
		ej = bB
		ek = ei
		goto A
	}
	t = kw
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bB
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 27863776
	*(*int64)(unsafe.Add(a, uint32(t))) = 770
	em = t
	goto z
ax:
	*(*int32)(unsafe.Add(a, _consts[95])) = ai
	goto ay
az:
	bC = 0
	kL = m.G1
	if kL == 2 {
		goto dz
	}
	bD = bC
	bE = bC
dA:
	kS = m.G1
	if kS == 2 {
		goto dB
	}
	bF = bC
dC:
	kZ = m.G1
	eo = 0
	if base.B2i32(kZ == eo)|base.B2i32(bF == eo) != 0 {
		goto dD
	}
	bG = bE
dE:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(bF == 1) != 0 {
		goto dF
	}
	u = bD
dG:
	k5 = m.G1
	if k5 == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lf = m.G1
	if lf == 1 {
		d = ai
		e = bw
		f = i
		g = 12
		goto a
	}
	eu = et
	goto aA
dz:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 8
	kP = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(en)))
	kR = *(*int32)(unsafe.Add(a, uint32(en)+4))
	bD = kQ
	bE = kR
	goto dA
C:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = er
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bD
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = eq
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 8
	et = 0
	goto B
dB:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	bF = kY
	goto dC
dD:
	m.StepsLeft = b - 1
	k0 = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		eq = bE
		er = 0
		goto C
	}
	bG = k0
	goto dE
dF:
	m.StepsLeft = b - 1
	k3 = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	ep = 1
	k4 = m.G1
	if k4 == ep {
		eq = bG
		er = ep
		goto C
	}
	u = k3
	goto dG
dH:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bG
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 27863776
	*(*int64)(unsafe.Add(a, uint32(u))) = 770
	et = u
	goto B
aB:
	*(*int32)(unsafe.Add(a, _consts[96])) = eu
	goto aC
}
func Fn11368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, cF, cG, cH, cI, cJ, A, cK, cL, cM, cN, cO, cP, cQ, cR, c int32
	var aT, d, bs, bt, B, aU, G, cS, cT, cU, cV, cW, cX, cY, h, cZ int32
	var bu, Z, aa, J, i, c0, bv, c1, c2, f, c3, ab, c4, c5, aV, c6 int32
	var bw, aW, c7, aX, c8, c9, da, db, dc, bx, dd, de, by, bz, df, dg int32
	var dh, di, dj, dk, dl, bA, dm, dn, bB, do, ac, ad, dp, dq, bC, ae int32
	var dr, bD, ds, dt, bE, aY, du, dv, dw, dx, dy, dz, dA, bF, dB, dC int32
	var dD, bG, bH, dE, z, dF, dG, dH, dI, bI, K, af, dJ, ag, dK, dL int32
	var ah, P, Q, dM, dN, dO, ai, dP, bJ, dQ, bK, bL, L, aj, ak, al int32
	var dR, bM, bN, bO, bP, C, t, aZ, am, dS, dT, an, e, dU, bQ, dV int32
	var dW, H, dX, dY, dZ, ao, ap, d0, d1, d2, R, d3, bR, bS, g, bT int32
	var d4, S, d5, aq, a0, T, a1, d6, bU, d7, U, ar, d8, bV, d9, ea int32
	var eb, bW, as, D, ec, ed, at, ee, au, ef, V, eg, eh, ei, ej, ek int32
	var av, el, em, en, eo, aw, bX, bY, bZ, ep, eq, er, es, et, eu, ev int32
	var b0, ew, ex, a2, b1, b2, b3, b4, b5, ey, ax, ez, b6, ay, b7, az int32
	var eA, b8, eB, b9, ca, cb, cc, cd, eC, a3, a4, eD, ce, a5, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, aA, eM, eN, eO, eP, cf, eQ, eR, a6, eS int32
	var cg, a7, eT, a8, aB, eU, ch, ci, cj, W, X, Y, eV, eW, eX, ck int32
	var cl, E, eY, cm, eZ, e0, a9, e1, cn, e2, ba, aC, bb, e3, e4, aD int32
	var aE, aF, aG, aH, e5, aI, co, bc, bd, be, bf, e6, e7, aJ, e8, bg int32
	var e9, fa, fb, fc, fd, aK, fe, ff, fg, fh, N, bh, cp, cq, fi, fj int32
	var fk, fl, fm, fn, fo, bi, fp, fq, cr, cs, aL, bj, fr, ct, fs, ft int32
	var bk, fu, cu, fv, fw, cv, cw, fx, fy, fz, fA, fB, fC, aM, fD, fE int32
	var fF, fG, fH, j, u, v, w, x, y, fI, bl, fJ, fK, fL, fM, fN int32
	var aN, fO, fP, fQ, fR, O, aO, bm, cx, fS, fT, fU, fV, fW, fX, fY int32
	var bn, fZ, bo, f0, aP, aQ, cy, f1, cz, f2, aR, bp, f3, cA, f4, f5 int32
	var bq, f6, f7, br, f8, cB, f9, ga, cC, cD, cE, gb, gc, gd, ge, gf int32
	var gg, aS, gh, gi, gj, gk, gl, k, l, n, o, p, q, r, s, gm int32
	var gn, gp, gq, gr, gs, F, gt, gu, gv int32
	I = 0
	cF = m.G1
	if cF == 2 {
		goto s
	}
	c = l0
	aT = l1
	d = l2
	bs = I
	bt = I
	B = I
	aU = I
	G = I
t:
	cS = m.G1
	if cS == 2 {
		goto u
	}
	h = I
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	aa = aT
	J = bs
	i = bt
x:
	c0 = m.G1
	bv = 0
	if base.B2i32(c0 == bv)|base.B2i32(h == bv) != 0 {
		goto y
	}
	f = aU
z:
	c3 = m.G1
	if c3 != 0 {
		goto A
	}
	ab = base.B2i32(f == 0)
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	aV = ab
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	aW = aV
F:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	z = J
H:
	dF = m.G1
	if dF == 0 {
		goto I
	}
	K = aW
	af = G
J:
	dJ = m.G1
	if dJ == 0 {
		goto K
	}
	ah = z
	P = B
	Q = af
L:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	ai = ah
N:
	dP = m.G1
	if dP == 0 {
		goto O
	}
	bK = K
	bL = ai
P:
	L = bK
	aj = bL
	ak = P
	al = Q
c:
	dR = m.G1
	if dR != 0 {
		goto Q
	}
	bM = c + 16
	if L != 0 {
		goto R
	}
	bN = bM
S:
	bO = bM
	bP = bN
T:
	C = bO
	t = ak
	aZ = al
	am = bP
f:
	dS = m.G1
	if dS == 0 {
		goto U
	}
	an = am
	e = aZ
V:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
	H = an
X:
	dX = m.G1
	if dX == 0 {
		goto Y
	}
	ao = H
	ap = C
Z:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
	R = ao
ab:
	d3 = m.G1
	if d3 == 0 {
		goto ac
	}
	bS = ap
ad:
	g = R
	bT = bS
ae:
	d4 = m.G1
	if d4 == 0 {
		goto af
	}
	U = bT
	ar = t
ag:
	d8 = m.G1
	if U != 0 {
		goto ah
	}
	bV = 1
ai:
	if bV == 0 {
		aD = c
		aE = g
		aF = d
		aG = U
		aH = ar
		goto d
	}
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
ak:
	eb = m.G1
	if eb == 0 {
		goto al
	}
	as = U
	D = ar
am:
	ec = m.G1
	if ec == 0 {
		goto an
	}
	at = as
ao:
	ee = m.G1
	if ee == 0 {
		goto ap
	}
	au = at
aq:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 6) != 0 {
		goto ar
	}
as:
	cf = au
at:
	eQ = m.G1
	if eQ == 0 {
		goto au
	}
	W = g
	X = d
	Y = cf
av:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(h == 7) != 0 {
		goto aw
	}
ax:
	eX = m.G1
	if eX == 0 {
		goto ay
	}
	ba = W
	aC = X
	bb = Y
az:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(h == 8) != 0 {
		goto aA
	}
aB:
	aD = c
	aE = ba
	aF = aC
	aG = bb
	aH = D
d:
	e5 = m.G1
	if e5 == 0 {
		goto aC
	}
	aI = aD
	co = aE
	bc = aF
	bd = aG
	be = aH
	bf = e
aD:
	e6 = m.G1
	if e6 == 0 {
		goto aE
	}
	aJ = co
aF:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(h == 9) != 0 {
		goto aG
	}
aH:
	fH = m.G1
	if fH == 0 {
		goto aI
	}
	j = aI
	u = aJ
	v = bc
	w = bd
	x = be
	y = bf
b:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(h == 10) != 0 {
		goto aJ
	}
aK:
	gl = m.G1
	if gl == 0 {
		goto aL
	}
	m.StepsLeft = b
	return
s:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 32
	cJ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = cK
	aT = cR
	d = cL
	bs = cM
	bt = cN
	B = cO
	aU = cP
	G = cQ
	goto t
a:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = s
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = r
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 32
	m.StepsLeft = b
	return
u:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	h = cY
	goto v
w:
	bu = m.G0
	Z = bu - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aT
	aa = Z + 4
	J = bu
	i = Z
	goto x
y:
	m.StepsLeft = b - 1
	c1 = Fn9969(m, aa)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		k = c
		l = aa
		n = d
		o = J
		p = B
		q = aU
		r = G
		s = 0
		goto a
	}
	f = c1
	goto z
A:
	ab = aa
	goto B
C:
	if ab != 0 {
		aI = c
		co = ab
		bc = d
		bd = J
		be = B
		bf = G
		goto aD
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aV = base.B2i32(c5&1 == 0)
	goto D
E:
	if aV == 0 {
		goto aM
	}
aN:
	C = J
	t = B
	aZ = G
	am = c + 16
	goto f
aO:
	aW = bw
	goto F
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bw != 0 {
		goto aO
	}
	goto aN
G:
	aX = 0
	c8 = m.G1
	if c8 == 2 {
		goto aP
	}
	by = aX
	bz = aX
aQ:
	df = m.G1
	if df == 2 {
		goto aR
	}
	bA = aX
aS:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
	ac = by
	ad = bz
aU:
	dp = m.G1
	if dp == 0 {
		goto aV
	}
	ae = ac
aW:
	dr = m.G1
	bD = 0
	if base.B2i32(dr == bD)|base.B2i32(bA == bD) != 0 {
		goto aX
	}
	bE = ae
aY:
	aY = bE
g:
	du = m.G1
	if du == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bH = 1
	dE = m.G1
	if dE == bH {
		k = c
		l = aW
		n = d
		o = J
		p = B
		q = f
		r = G
		s = bH
		goto a
	}
	z = bG
	goto H
aP:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 8
	dc = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(bx)))
	de = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = dd
	bz = de
	goto aQ
a0:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ae
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ad
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	bG = 0
	goto h
aR:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bA = dl
	goto aS
aT:
	dn = m.G0
	bB = dn - 16
	m.G0 = bB
	do = *(*int32)(unsafe.Add(a, _consts[17]))
	ac = do
	ad = bB
	goto aU
aV:
	if ac == 0 {
		goto a1
	}
	dq = *(*int32)(unsafe.Add(a, _consts[18]))
	if dq == 0 {
		aY = ac
		goto g
	}
	m.StepsLeft = b - 1
	bC = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bC
	ae = bC
	goto aW
a1:
	aY = 28490368
	goto g
aX:
	m.StepsLeft = b - 1
	ds = Fn11147(m, ae)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto a0
	}
	bE = ds
	goto aY
aZ:
	m.G0 = ad + 16
	bG = aY
	goto h
I:
	if z == 0 {
		goto i
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if dG != 0 {
		goto i
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if dH == 0 {
		C = z
		t = B
		aZ = G
		am = c + 16
		goto f
	}
i:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bI = 0
	K = bI
	af = base.B2i32(dI&1 == bI)
	goto J
K:
	if af != 0 {
		L = K
		aj = z
		ak = B
		al = af
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+96)))
	dK = base.B2i32(ag == 0)
	if ag == 0 {
		L = K
		aj = z
		ak = dK
		al = ag
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = dL
	P = i + 12
	Q = ag
	goto L
M:
	m.StepsLeft = b - 1
	dN = Fn9383(m, Q, ah, P)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		k = c
		l = K
		n = d
		o = ah
		p = P
		q = f
		r = Q
		s = 2
		goto a
	}
	ai = dN
	goto N
O:
	bJ = base.B2i32(ai == 0)
	if ai == 0 {
		L = K
		aj = bJ
		ak = P
		al = Q
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bK = dQ
	bL = bJ
	goto P
Q:
	bO = aj
	bP = L
	goto T
R:
	bN = L
	goto S
U:
	dT = *(*int32)(unsafe.Add(a, uint32(am+44)))
	an = i + 12
	e = dT
	goto V
W:
	bQ = 1
	m.StepsLeft = b - 1
	dV = Fn10897(m, e, f, an, bQ)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == bQ {
		k = c
		l = an
		n = d
		o = C
		p = t
		q = f
		r = e
		s = 3
		goto a
	}
	H = dV
	goto X
Y:
	if H != 0 {
		g = H
		bT = C
		goto ae
	}
	if c == 0 {
		j = c
		u = H
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	if c&3 != 0 {
		j = c
		u = H
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if dY&31 != 3 {
		j = c
		u = H
		v = d
		w = C
		x = t
		y = e
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[97]))
	ao = dZ
	ap = i + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	d1 = Fn10897(m, ao, f, ap, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = c
		l = ao
		n = d
		o = ap
		p = t
		q = f
		r = e
		s = 4
		goto a
	}
	R = d1
	goto ab
ac:
	bR = base.B2i32(R == 0)
	if R == 0 {
		j = c
		u = R
		v = d
		w = bR
		x = t
		y = e
		goto b
	}
	bS = bR
	goto ad
af:
	S = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if S == 0 {
		j = c
		u = g
		v = d
		w = S
		x = t
		y = e
		goto b
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aq = d5&15 - 7
	switch aq {
	case 0:
		j = c
		u = g
		v = d
		w = S
		x = aq
		y = e
		goto b
	default:
		bU = aq
	case 4:
		goto a2
	}
a3:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	U = base.B2i32(int32(uint32(d7)>>18)&3 == d)
	ar = bU
	goto ag
a2:
	a0 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if a0 == 0 {
		j = c
		u = g
		v = d
		w = a0
		x = aq
		y = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	a1 = base.B2i32(T == 0)
	if T == 0 {
		j = c
		u = g
		v = d
		w = T
		x = a1
		y = e
		goto b
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if d6&15 == 7 {
		j = c
		u = g
		v = d
		w = T
		x = a1
		y = e
		goto b
	}
	bU = a1
	goto a3
ah:
	bV = d8
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn10941(m, g, c, 0)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		k = c
		l = g
		n = d
		o = U
		p = ar
		q = f
		r = e
		s = 5
		goto a
	}
	goto ak
al:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = bW
	D = base.B2i32(bW == c)
	goto am
an:
	if base.B2i32(D == 0)&base.B2i32(as != e) != 0 {
		ba = g
		aC = d
		bb = as
		goto az
	}
	ed = *(*int32)(unsafe.Add(a, _consts[39]))
	at = ed
	goto ao
ap:
	if at != 0 {
		cf = at
		goto at
	}
	au = i + 8
	goto aq
ar:
	V = 0
	eg = m.G1
	if eg == 2 {
		goto a4
	}
	aw = au
	bX = V
	bY = V
	bZ = V
a5:
	ep = m.G1
	if ep == 2 {
		goto a6
	}
	b0 = V
a7:
	ew = m.G1
	if ew == 0 {
		goto a8
	}
	b6 = V
	ay = bX
	b7 = bY
	az = bZ
a9:
	eA = m.G1
	if eA == 0 {
		goto ba
	}
	a4 = b7
bb:
	eD = m.G1
	ce = 0
	if base.B2i32(eD == ce)|base.B2i32(b0 == ce) != 0 {
		goto bc
	}
j:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
k:
	eP = m.G1
	if eP == 1 {
		k = c
		l = g
		n = d
		o = au
		p = D
		q = f
		r = e
		s = 6
		goto a
	}
	goto as
a4:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	em = *(*int32)(unsafe.Add(a, uint32(av)+4))
	en = *(*int32)(unsafe.Add(a, uint32(av)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = el
	bX = eo
	bY = em
	bZ = en
	goto a5
be:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = a5
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ay
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 16
	goto k
a6:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	b0 = ev
	goto a7
a8:
	ex = m.G0
	a2 = ex - 16
	m.G0 = a2
	b1 = *(*int32)(unsafe.Add(a, _consts[40]))
	b2 = *(*int32)(unsafe.Add(a, _consts[39]))
	if b2 != 0 {
		ax = b2
		goto l
	}
	m.StepsLeft = b - 1
	b3 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = b3
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(b3+28)))
	if b5 == b4 {
		ax = b4
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	ax = ey
l:
	ez = *(*int32)(unsafe.Add(a, uint32(b1+44)))
	b6 = base.B2i32(ax != ez)
	ay = a2
	b7 = ax
	az = b1
	goto a9
ba:
	if b6 == 0 {
		goto bf
	}
	ca = *(*int32)(unsafe.Add(a, _consts[39]))
	if ca != 0 {
		a3 = ca
		goto m
	}
	m.StepsLeft = b - 1
	cb = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cb
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	if cd == cc {
		a3 = cc
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(cd+12)))
	a3 = eC
m:
	a4 = a3
	goto bb
bf:
	b8 = az + 48
	eB = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = eB + 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	*(*int32)(unsafe.Add(a, uint32(aw))) = b9
	goto j
bc:
	a5 = 0
	m.StepsLeft = b - 1
	Fn11437(m, a4, az, a5, a5, aw)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto be
	}
	goto j
bd:
	m.G0 = ay + 16
	goto k
au:
	eR = *(*int32)(unsafe.Add(a, _consts[39]))
	if eR != 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[40]))
	eS = *(*int32)(unsafe.Add(a, uint32(a6+184)))
	cg = *(*int32)(unsafe.Add(a, uint32(a6+44)))
	if eS == cg {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10050(m, a6, cg)
	a = m.M
	b = m.StepsLeft
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if eT&15 == 11 {
		goto bg
	}
	aB = g
bh:
	eU = *(*int32)(unsafe.Add(a, uint32(aB)))
	ch = eU&-786433 | d<<18
	*(*int32)(unsafe.Add(a, uint32(aB))) = ch
	ci = aB
	cj = ch
bi:
	W = ci
	X = cj
	Y = a7
	goto av
bg:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	if a8 == 0 {
		ci = a8
		cj = d
		goto bi
	}
	aB = a8
	goto bh
aw:
	m.StepsLeft = b - 1
	Fn10890(m, c, f)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		k = c
		l = W
		n = X
		o = Y
		p = D
		q = f
		r = e
		s = 7
		goto a
	}
	goto ax
ay:
	ck = *(*int32)(unsafe.Add(a, _consts[39]))
	if ck != 0 {
		aD = ck
		aE = W
		aF = X
		aG = Y
		aH = D
		goto d
	}
	cl = i + 8
	E = *(*int32)(unsafe.Add(a, _consts[40]))
	eY = *(*int32)(unsafe.Add(a, uint32(E+184)))
	cm = *(*int32)(unsafe.Add(a, uint32(E+44)))
	if eY != cm {
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(E+188)))
	e0 = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if eZ != e0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn10052(m, E, cm)
	a = m.M
	b = m.StepsLeft
o:
	a9 = E + 48
	e1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	cn = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cn
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if e2 == 0 {
		goto bj
	}
bk:
	aD = cl
	aE = W
	aF = X
	aG = Y
	aH = D
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(E+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, E+40)
	a = m.M
	b = m.StepsLeft
	goto bk
aA:
	m.StepsLeft = b - 1
	Fn10915(m, c, f, 5, 0, aC)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		k = c
		l = ba
		n = aC
		o = bb
		p = D
		q = f
		r = e
		s = 8
		goto a
	}
	goto aB
aC:
	m.G0 = i + 16
	m.StepsLeft = b
	return
aE:
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = e7
	goto aF
aG:
	bg = 0
	e9 = m.G1
	if e9 == 2 {
		goto bl
	}
	N = aI
	bh = aJ
	cp = bg
	cq = bg
bm:
	fi = m.G1
	if fi == 2 {
		goto bn
	}
	bi = bg
bo:
	fp = m.G1
	if fp == 0 {
		goto bp
	}
	aL = cp
	bj = cq
bq:
	fr = m.G1
	ct = 0
	if base.B2i32(fr == ct)|base.B2i32(bi == ct) != 0 {
		goto br
	}
	bk = aL
bs:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(bi == 1) != 0 {
		goto bt
	}
bu:
	fw = m.G1
	if fw == 0 {
		goto bv
	}
bw:
	fG = m.G1
	if fG == 1 {
		k = aI
		l = aJ
		n = bc
		o = bd
		p = be
		q = f
		r = bf
		s = 9
		goto a
	}
	goto aH
bl:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(aK)))
	ff = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	N = fe
	bh = fh
	cp = ff
	cq = fg
	goto bm
p:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = cw
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = N
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bj
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 16
	goto bw
bn:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	bi = fo
	goto bo
bp:
	if N == 0 {
		goto e
	}
	if N&3 != 0 {
		goto e
	}
	fq = *(*int32)(unsafe.Add(a, uint32(N)))
	if fq&31 != 3 {
		goto e
	}
	cr = 41
	cs = 25368147
bx:
	aL = cs
	bj = cr
	goto bq
e:
	cr = 40
	cs = 25367959
	goto bx
br:
	m.StepsLeft = b - 1
	fs = Fn9487(m, aL, bj)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		cv = aL
		cw = 0
		goto p
	}
	bk = fs
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5209(m, bk, N, bh)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fv = m.G1
	if fv == cu {
		cv = bk
		cw = cu
		goto p
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bl = 0
	fJ = m.G1
	if fJ == 2 {
		goto by
	}
	O = j
	aO = f
	bm = bl
	cx = bl
bz:
	fS = m.G1
	if fS == 2 {
		goto bA
	}
	bn = bl
bB:
	fZ = m.G1
	if fZ == 0 {
		goto bC
	}
	aR = bm
	bp = cx
bD:
	f3 = m.G1
	cA = 0
	if base.B2i32(f3 == cA)|base.B2i32(bn == cA) != 0 {
		goto bE
	}
	bq = aR
bF:
	f6 = m.G1
	if f6 == 0 {
		goto bG
	}
	br = aO
bH:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(bn == 1) != 0 {
		goto bI
	}
bJ:
	ga = m.G1
	if ga == 0 {
		goto bK
	}
bL:
	gk = m.G1
	if gk == 1 {
		k = j
		l = u
		n = v
		o = w
		p = x
		q = f
		r = y
		s = 10
		goto a
	}
	goto aK
by:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 16
	fN = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(aN)))
	fP = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	O = fO
	aO = fR
	bm = fP
	cx = fQ
	goto bz
q:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = cE
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = O
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bp
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 16
	goto bL
bA:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bn = fY
	goto bB
bC:
	bo = 0
	if O == bo {
		aP = bo
		goto r
	}
	if O&3 != 0 {
		aP = bo
		goto r
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	aP = base.B2i32(f0&31 == 3)
r:
	aQ = bm << 2 & 12
	if aP != 0 {
		goto bM
	}
	cy = aQ + 27748660
bN:
	f1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if aP != 0 {
		goto bO
	}
	cz = aQ + 27748628
bP:
	f2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	aR = f2
	bp = f1
	goto bD
bM:
	cy = aQ + 27748676
	goto bN
bO:
	cz = aQ + 27748644
	goto bP
bE:
	m.StepsLeft = b - 1
	f4 = Fn9487(m, bp, aR)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		cC = aO
		cD = aR
		cE = 0
		goto q
	}
	bq = f4
	goto bF
bG:
	m.StepsLeft = b - 1
	f7 = Fn5208(m, aO)
	a = m.M
	b = m.StepsLeft
	br = f7
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5209(m, bq, O, br)
	a = m.M
	b = m.StepsLeft
	cB = 1
	f9 = m.G1
	if f9 == cB {
		cC = br
		cD = bq
		cE = cB
		goto q
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, cb, cc, cd, ce, cf, d, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, b, j, aw, ax, ay, W, a4, v, A, l, n int32
	var a5, X, o, cu, cv, cw, cx, cy, cz, cA, B, cB, cC, cD, C, f int32
	var cE, az, Y, a6, a7, cF, Z, a8, a9, aa, p, i, q, ab, cG, cH int32
	var D, ac, E, k, ba, bb, aA, aB, aC, aD, aE, aF, aG, aH, cI, bc int32
	var cJ, cK, bd, be, bf, aI, aJ, w, cL, ad, aK, cM, aL, cN, bg, ae int32
	var bh, bi, bj, bk, bl, bm, bn, F, bo, bp, af, G, x, H, cO, bq int32
	var br, I, h, r, cP, cQ, J, bs, bt, y, s, ag, ah, ai, cR, cS int32
	var aM, bu, bv, t, bw, aN, aO, cT, cU, bx, cV, by, cW, cX, bz, cY int32
	var bA, bB, bC, aj, bD, aP, ak, bE, cZ, bF, c0, c1, bG, c2, bH, bI int32
	var aQ, aR, bJ, K, bK, bL, bM, c3, bN, u, bO, bP, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, c4, L, N, O, P, Q, R, S, T, U int32
	var V, c5, bQ, c6, c7, c8, c9, da, db, dc, bR, dd, de, df, dg, dh int32
	var di, dj, bS, dk, dl, a2, dm, bT, bU, dn, do, dp, dq, dr, ds, dt int32
	var du, bV, dv, dw, dx, dy, dz, dA, dB, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, dC, b6, dD, dE, dF, dG, dH, dI, dJ, b7, dK, dL, dM int32
	var dN, dO, dP, dQ, b8, dR, dS, z, a3, dT, b9, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, ca, d2, d3, d4, d5, d6, d7, d8, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, d9, ea, eb, ec, ed, ee, e, ef, eg, eh int32
	_, _ = dn, dU
	g = 0
	cb = m.G1
	if cb == 2 {
		goto g
	}
	b = l0
	j = l1
	aw = l2
	ax = l3
	ay = l4
	W = g
	a4 = g
	v = g
	A = g
	l = g
	n = g
	a5 = g
	X = g
	o = g
h:
	cu = m.G1
	if cu == 2 {
		goto i
	}
	B = g
j:
	cB = m.G1
	if cB == 0 {
		goto k
	}
	C = a4
	f = a5
l:
	cE = m.G1
	if cE == 0 {
		goto m
	}
	aa = W
	p = C
	i = v
	q = A
	ab = X
n:
	cG = m.G1
	if cG == 0 {
		goto o
	}
	aE = aa
	aF = l
	aG = n
	aH = o
p:
	cI = m.G1
	bc = 0
	if base.B2i32(cI == bc)|base.B2i32(B == bc) != 0 {
		goto q
	}
	bd = p
r:
	be = aE
	bf = aF
	aI = aG
	aJ = aH
	w = bd
s:
	cL = m.G1
	if cL == 0 {
		goto t
	}
	bj = be
	bk = i
	bl = bf
	bm = ab
u:
	bn = bj
	F = w
	bo = bk
	bp = q
	af = bl
	G = aI
	x = bm
	H = aJ
v:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	I = bn
	h = bo
	r = bp
x:
	cP = m.G1
	if cP == 0 {
		goto y
	}
	y = I
	s = F
	ag = af
	ah = G
	ai = H
z:
	cR = m.G1
	if cR == 0 {
		goto A
	}
	aO = ah
B:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(B == 1) != 0 {
		goto C
	}
	by = y
D:
	cW = m.G1
	if cW == 0 {
		goto E
	}
	bA = s
	bB = h
	bC = r
F:
	aj = by
	bD = bA
	aP = bB
	ak = bC
	bE = aO
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	bH = bD
	bI = ak
I:
	aQ = aj
	aR = bH
	bJ = aP
	K = bI
	bK = ag
	bL = bE
	bM = ai
J:
	c3 = m.G1
	if c3 == 0 {
		goto K
	}
	bO = b
	bP = f
L:
	aS = bO
	aT = aQ
	aU = aR
	aV = bJ
	aW = K
	aX = bK
	aY = bL
	aZ = bP
	a0 = x
	a1 = bM
e:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	L = aS
	N = aT
	O = aU
	P = aV
	Q = aW
	R = aX
	S = aY
	T = aZ
	U = a0
	V = a1
b:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(B == 2) != 0 {
		goto N
	}
O:
	dB = m.G1
	if dB == 0 {
		goto P
	}
	bW = L
	bX = N
	bY = O
	bZ = P
	b0 = Q
	b1 = R
	b2 = S
	b3 = T
	b4 = U
	b5 = V
Q:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(B == 3) != 0 {
		goto R
	}
S:
	d8 = m.G1
	if d8 == 0 {
		goto T
	}
	m.StepsLeft = c
	return
g:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 56
	cf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	co = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = cg
	j = ct
	aw = ch
	ax = ci
	ay = cj
	W = ck
	a4 = cl
	v = cm
	A = cn
	l = co
	n = cp
	a5 = cq
	X = cr
	o = cs
	goto h
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = av
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = au
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 56
	m.StepsLeft = c
	return
i:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	B = cA
	goto j
k:
	cC = *(*int32)(unsafe.Add(a, uint32(b+288)))
	cD = *(*int32)(unsafe.Add(a, uint32(b+308)))
	C = base.B2i32(uint32(cD) <= uint32(j))
	f = cC
	goto l
m:
	if C == 0 {
		goto U
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cF == 0 {
		aS = b
		aT = W
		aU = C
		aV = v
		aW = A
		aX = l
		aY = n
		aZ = f
		a0 = X
		a1 = o
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+376)))
	if 1073741824 <= uint32(Z) {
		L = b
		N = W
		O = C
		P = v
		Q = Z
		R = l
		S = n
		T = f
		U = X
		V = o
		goto b
	}
	a8 = b + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	aa = base.B2i32(a9 == 0)
	p = a9
	i = Z << 2
	q = Z
	ab = a8
	goto n
U:
	az = *(*int32)(unsafe.Add(a, uint32(b+304)))
	Y = *(*int32)(unsafe.Add(a, uint32(az+j<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a7 = base.B2i32(uint32(Y) < uint32(a6))
	if uint32(Y) < uint32(a6) {
		bn = a7
		F = az
		bo = v
		bp = A
		af = l
		G = n
		x = Y
		H = o
		goto v
	}
	aS = b
	aT = a7
	aU = az
	aV = v
	aW = A
	aX = l
	aY = n
	aZ = f
	a0 = Y
	a1 = o
	goto e
o:
	if aa != 0 {
		aA = aa
		aB = l
		aC = n
		aD = o
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p+4)))
	D = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ac = cH - D
	E = p + D
	k = (-12 - E) & 3
	if uint32(ac) < uint32(k) {
		aA = k
		aB = D
		aC = ac
		aD = E
		goto c
	}
	ba = base.B2i32(uint32(ac-k) < uint32(i))
	if uint32(ac-k) < uint32(i) {
		aA = k
		aB = D
		aC = ba
		aD = E
		goto c
	}
	bb = i + D + k
	*(*int32)(unsafe.Add(a, uint32(p+8))) = bb
	be = k
	bf = bb
	aI = ba
	aJ = E
	w = k + (E + 12)
	goto s
c:
	aE = aA
	aF = aB
	aG = aC
	aH = aD
	goto p
q:
	m.StepsLeft = c - 1
	cJ = Fn11565(m, ab, i, 4)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		al = b
		am = aE
		an = p
		ao = i
		ap = q
		aq = aF
		ar = aG
		as = f
		at = ab
		au = aH
		av = 0
		goto a
	}
	bd = cJ
	goto r
t:
	if i != 0 {
		goto V
	}
W:
	ad = b + 308
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	cM = base.B2i32(aK == 0)
	if aK == 0 {
		ae = cM
		goto f
	}
	aL = aK << 2
	cN = base.B2i32(aL == 0)
	if aL == 0 {
		ae = cN
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+304)))
	base.MemoryCopy(m, w, bg, aL)
	ae = bg
f:
	*(*int32)(unsafe.Add(a, uint32(ad))) = q
	*(*int32)(unsafe.Add(a, uint32(b+304))) = w
	bh = 0
	bi = base.B2i32(uint32(q) <= uint32(j))
	if uint32(q) <= uint32(j) {
		bW = b
		bX = bi
		bY = w
		bZ = ad
		b0 = q
		b1 = ae
		b2 = aI
		b3 = f
		b4 = bh
		b5 = aJ
		goto Q
	}
	bj = bi
	bk = ad
	bl = ae
	bm = bh
	goto u
V:
	base.MemoryFill(m, w, int32(0), i)
	goto W
w:
	bq = *(*int32)(unsafe.Add(a, uint32(b+300)))
	br = *(*int32)(unsafe.Add(a, uint32(b+296)))
	I = base.B2i32(uint32(bq) <= uint32(br))
	h = bq
	r = br
	goto x
y:
	if I == 0 {
		goto X
	}
	if h < 0 {
		L = b
		N = I
		O = F
		P = h
		Q = r
		R = af
		S = G
		T = f
		U = x
		V = H
		goto b
	}
	if h != 0 {
		goto Y
	}
	J = 16
Z:
	if 178956971 <= uint32(J) {
		L = b
		N = I
		O = F
		P = h
		Q = r
		R = J
		S = G
		T = f
		U = x
		V = H
		goto b
	}
	bs = b + 16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	y = J * 24
	s = bt
	ag = J
	ah = base.B2i32(bt == 0)
	ai = bs
	goto z
X:
	cQ = *(*int32)(unsafe.Add(a, uint32(b+292)))
	aQ = cQ
	aR = F
	bJ = h
	K = r
	bK = af
	bL = G
	bM = H
	goto J
Y:
	J = h << 1
	goto Z
A:
	if ah != 0 {
		aN = ah
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bu = cS - aM
	bv = aM + s
	t = (-12 - bv) & 3
	if uint32(bu) < uint32(t) {
		aN = t
		goto d
	}
	if uint32(bu-t) < uint32(y) {
		aN = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s+8))) = t + (aM + y)
	bw = bv + 12
	aj = t + bw
	bD = bw
	aP = h
	ak = r
	bE = t
	goto G
d:
	aO = aN
	goto B
C:
	m.StepsLeft = c - 1
	cU = Fn11565(m, ai, y, 4)
	a = m.M
	c = m.StepsLeft
	bx = 1
	cV = m.G1
	if cV == bx {
		al = b
		am = y
		an = s
		ao = h
		ap = r
		aq = ag
		ar = aO
		as = f
		at = x
		au = ai
		av = bx
		goto a
	}
	by = cU
	goto D
E:
	cX = *(*int32)(unsafe.Add(a, uint32(b+296)))
	bz = b + 300
	cY = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = bz
	bB = cY
	bC = cX
	goto F
H:
	if aP != 0 {
		goto aa
	}
	bG = ak
ab:
	*(*int32)(unsafe.Add(a, uint32(b+300))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+292))) = aj
	c2 = *(*int32)(unsafe.Add(a, uint32(b+304)))
	bH = c2
	bI = bG
	goto I
aa:
	bF = ak * 24
	if bF != 0 {
		goto ac
	}
ad:
	c1 = *(*int32)(unsafe.Add(a, uint32(b+296)))
	bG = c1
	goto ab
ac:
	c0 = *(*int32)(unsafe.Add(a, uint32(b+292)))
	base.MemoryCopy(m, aj, c0, bF)
	goto ad
K:
	*(*int32)(unsafe.Add(a, uint32(b+296))) = K + 1
	bN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	u = aQ + K*24
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(aR+j<<2))) = K
	bO = u
	bP = bN
	goto L
M:
	m.StepsLeft = c
	return
N:
	bQ = 0
	c6 = m.G1
	if c6 == 2 {
		goto ae
	}
	bR = bQ
af:
	dd = m.G1
	if dd == 2 {
		goto ag
	}
	bS = bQ
ah:
	dk = m.G1
	if dk == 0 {
		goto ai
	}
	a2 = bR
aj:
	dm = m.G1
	bT = 0
	if base.B2i32(dm == bT)|base.B2i32(bS == bT) != 0 {
		goto ak
	}
al:
	dp = m.G1
	if dp == 0 {
		goto am
	}
an:
	dA = m.G1
	if dA == 1 {
		al = L
		am = N
		an = O
		ao = P
		ap = Q
		aq = R
		ar = S
		as = T
		at = U
		au = V
		av = 2
		goto a
	}
	goto O
ae:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bR = dc
	goto af
ao:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bV
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a2
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bV
	goto an
ag:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bS = dj
	goto ah
ai:
	dl = *(*int32)(unsafe.Add(a, _consts[98]))
	a2 = dl
	goto aj
ak:
	bU = 1
	m.StepsLeft = c - 1
	dn = Fn12637(m, 25393209, 33, bU, a2)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == bU {
		goto ao
	}
	goto al
am:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b6 = 0
	dD = m.G1
	if dD == 2 {
		goto ap
	}
	b7 = b6
aq:
	dK = m.G1
	if dK == 2 {
		goto ar
	}
	b8 = b6
as:
	dR = m.G1
	if dR == 0 {
		goto at
	}
	a3 = b7
au:
	dT = m.G1
	b9 = 0
	if base.B2i32(dT == b9)|base.B2i32(b8 == b9) != 0 {
		goto av
	}
aw:
	dW = m.G1
	if dW == 0 {
		goto ax
	}
ay:
	d7 = m.G1
	if d7 == 1 {
		al = bW
		am = bX
		an = bY
		ao = bZ
		ap = b0
		aq = b1
		ar = b2
		as = b3
		at = b4
		au = b5
		av = 3
		goto a
	}
	goto S
ap:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	b7 = dJ
	goto aq
az:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + ca
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = a3
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + ca
	goto ay
ar:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	b8 = dQ
	goto as
at:
	dS = m.G0
	z = dS - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 921
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 25258034
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(z))) = 25166647
	a3 = z
	goto au
av:
	m.StepsLeft = c - 1
	dU = Fn12631(m, 28475104, 25402088, a3)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto az
	}
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11955(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, p, K, L, N, O, P, k, Q, R, S, T, f, h, u, v int32
	var U, V, W, X, Y, Z, aa, w, ab, ac, b, x, y, z, A, B int32
	var C, D, l, d, q, ad, ae, E, g, af, r, F, G, n, s, t int32
	var ag, H, ah, ai, I, c, aj, J, ak, al, am, an, ao, ap, aq, o int32
	var ar, as, at int32
	var i, au, av, aw, ax int64
	j = l1
	p = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	f = l0
	h = l2
	u = p
	v = p
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	w = p
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	D = j
	l = h
	d = u
	q = v
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	s = l
	t = q
j:
	ag = m.G1
	H = 0
	if base.B2i32(ag == H)|base.B2i32(w == H) != 0 {
		goto k
	}
	I = s
l:
	c = I
b:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	m.StepsLeft = e
	return
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = Q
	h = R
	u = S
	v = T
	goto d
o:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = e
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = aa
	goto f
g:
	ac = m.G0
	b = ac - 48
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	x = 5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(j)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+34)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+22)) = 593234445
	if h == y {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(h)
	z = x
q:
	if j != 0 {
		goto r
	}
s:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f+456))) = A
	B = f + 152
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = B
	l = C
	d = b
	q = base.B2i32(C == A)
	goto h
p:
	z = 4
	goto q
r:
	*(*uint8)(unsafe.Add(a, uint32(z+(b+22)))) = uint8(j)
	goto s
i:
	if q == 0 {
		goto t
	}
	E = f + 16
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	if g == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(g+4)))
	r = *(*int32)(unsafe.Add(a, uint32(g+8)))
	F = af - r
	G = g + r
	n = (-12 - G) & 3
	if uint32(F) < uint32(n) {
		goto a
	}
	if uint32(F-n) < 36 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = n + r + 36
	c = G + 12 + n
	goto b
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l+32)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	c = l
	goto b
a:
	s = g
	t = E
	goto j
k:
	m.StepsLeft = e - 1
	ah = Fn11565(m, t, 36, 4)
	a = m.M
	e = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto o
	}
	I = ah
	goto l
m:
	J = f + 112
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	au = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	m.G0 = d + 48
	goto n
}
func Fn11982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cj, ck, cl, cm, cn, e, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, c, aB, a9, ba, bb, bc, K, q, bd, L, r, cz, cA, cB int32
	var cC, cD, cE, cF, s, cG, cH, be, bf, bg, o, t, N, O, d, cI int32
	var bh, cJ, bi, cK, bj, bk, aC, cL, u, P, bl, cM, aD, bm, v, bn int32
	var bo, bp, cN, bq, br, Q, bs, cO, bt, bu, bv, R, w, x, y, S int32
	var T, cP, cQ, bw, U, V, W, X, cR, bx, by, cS, bz, bA, bB, bC int32
	var cT, cU, bD, cV, bE, bF, bG, h, i, aE, k, aF, z, aG, A, cW int32
	var cX, bH, aH, Y, l, cY, bI, aI, bJ, aJ, bK, bL, cZ, aK, bM, Z int32
	var aL, aM, aN, aO, c0, aP, c1, B, aa, c2, aQ, bN, C, bO, bP, bQ int32
	var c3, bR, bS, ab, bT, c4, bU, bV, bW, D, ac, E, p, ad, c5, bX int32
	var c6, ae, af, ag, ah, c7, aR, c8, bY, bZ, b0, b1, c9, da, n, b2 int32
	var b3, b4, b5, aS, aT, db, aU, dc, dd, ai, aV, aj, ak, F, de, df int32
	var dg, j, aW, aX, al, am, aY, aZ, dh, a0, di, G, an, dj, a1, b6 int32
	var H, b7, b8, b9, dk, ca, cb, ao, cc, dl, cd, ce, cf, ap, a2, aq int32
	var I, a3, dm, cg, dn, a4, a5, a6, a7, do, ch, dp, dq, dr, a8, ds int32
	var dt, ci, J, du, ar, as, at, au, av, aw, ax, ay, az, aA, dv, dw int32
	var dx, dy, dz, dA, f, dB, dC, dD int32
	g = 0
	cj = m.G1
	if cj == 2 {
		goto j
	}
	c = l0
	aB = l1
	a9 = g
	ba = g
	bb = g
	bc = g
	K = g
	q = g
	bd = g
	L = g
	r = g
k:
	cz = m.G1
	if cz == 2 {
		goto l
	}
	s = g
m:
	cG = m.G1
	if cG == 0 {
		goto n
	}
	o = a9
	t = ba
	N = bb
	O = bc
	d = bd
o:
	cI = m.G1
	if cI == 0 {
		goto p
	}
	R = o
	w = t
	x = N
	y = O
	S = K
	T = L
q:
	cP = m.G1
	if cP == 0 {
		goto r
	}
	U = R
	V = q
	W = T
	X = r
s:
	cR = m.G1
	bx = 0
	if base.B2i32(cR == bx)|base.B2i32(s == bx) != 0 {
		goto t
	}
u:
	bz = U
	bA = V
	bB = W
	bC = X
v:
	cT = m.G1
	if cT == 0 {
		goto w
	}
	bE = bz
	bF = w
	bG = y
x:
	h = bE
	i = bF
	aE = x
	k = bG
	aF = S
	z = bA
	aG = bB
	A = bC
c:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	aH = aE
	Y = aF
	l = aG
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	Z = h
	aL = i
	aM = aH
	aN = k
	aO = Y
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	D = Z
	ac = aL
	E = aM
	p = aN
	ad = aO
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	ae = c
	af = ac
	ag = ad
	ah = l
F:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(s == 1) != 0 {
		goto G
	}
H:
	bY = ae
	bZ = af
	b0 = ag
	b1 = ah
I:
	c9 = m.G1
	if c9 == 0 {
		goto J
	}
	n = bY
	b2 = D
	b3 = bZ
	b4 = E
	b5 = p
	aS = b0
	aT = b1
K:
	db = m.G1
	if db == 0 {
		goto L
	}
	ai = n
	aV = b2
	aj = b3
	ak = b4
	F = b5
M:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(s == 2) != 0 {
		goto N
	}
O:
	dg = m.G1
	if dg == 0 {
		a8 = F
		goto d
	}
	j = ai
	aW = aV
	aX = aj
	al = ak
	am = F
	aY = aS
	aZ = aT
e:
	dh = m.G1
	if dh == 0 {
		goto P
	}
	ap = aW
	a2 = aX
	aq = al
	I = am
	a3 = aY
Q:
	dm = m.G1
	if dm == 0 {
		goto R
	}
	a4 = j
	a5 = a2
	a6 = a3
	a7 = aZ
S:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(s == 3) != 0 {
		goto T
	}
f:
	dq = m.G1
	if dq == 0 {
		goto U
	}
V:
	a8 = I
d:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	ci = a8
X:
	J = ci
a:
	du = m.G1
	if du == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 44
	cn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c = co
	aB = cp
	a9 = cq
	ba = cr
	bb = cs
	bc = ct
	K = cu
	q = cy
	bd = cv
	L = cw
	r = cx
	goto k
b:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aA
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ax
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 44
	m.StepsLeft = b
	return 0
l:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	s = cF
	goto m
n:
	cH = m.G0
	be = cH - 16
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bg = *(*int32)(unsafe.Add(a, uint32(c+176)))
	o = bf
	t = bg
	N = base.B2i32(uint32(bg) <= uint32(bf))
	O = 72
	d = be
	goto o
p:
	if N != 0 {
		h = o
		i = t
		aE = N
		k = O
		aF = K
		z = q
		aG = L
		A = r
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cJ = base.B2i32(bh != 46)
	if bh != 46 {
		h = o
		i = t
		aE = cJ
		k = O
		aF = K
		z = q
		aG = L
		A = r
		goto c
	}
	bi = o + 1
	if uint32(bi) < uint32(t) {
		goto Z
	}
	bj = 0
aa:
	bk = 255
	if base.B2i32(uint32((bj&bk-48)&bk) < 10) == 0 {
		J = 72
		goto a
	}
	aC = c + 204
	cL = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = cL + 2
	*(*int32)(unsafe.Add(a, uint32(aC))) = u
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	bl = c + 176
	cM = *(*int32)(unsafe.Add(a, uint32(bl)))
	aD = cM - u
	bm = d + 4
	if P < aD {
		goto ab
	}
ac:
	bt = 0
ad:
	bu = bt
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = u
	w = aC
	x = bv
	y = bu
	S = bl
	T = base.B2i32(bv == 0)
	goto q
Z:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	bj = cK
	goto aa
g:
	bs = u + Q - 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if cO != 95 {
		bt = Q
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bs
	bu = Q
	goto ae
ab:
	v = P
	bn = P
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = u + v
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[99]))))
	if cN&32 == 0 {
		goto ag
	}
	bq = base.B2i32(bp == 95)
	if bq&bn != 0 {
		goto ah
	}
ai:
	br = v + 1
	if aD != br {
		v = br
		bn = bq
		goto af
	}
	Q = aD
	goto g
ag:
	if v != 0 {
		Q = v
		goto g
	}
	goto ac
ah:
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo
	goto ai
r:
	if T != 0 {
		bz = R
		bA = q
		bB = T
		bC = r
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if x == R+y-1 {
		goto aj
	}
	bw = 161
ak:
	U = bw
	V = x - cQ
	W = c + 4
	X = c + 276
	goto s
aj:
	bw = 162
	goto ak
t:
	by = 1
	m.StepsLeft = b - 1
	Fn11631(m, W, X, V, by, U)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == by {
		ar = c
		as = U
		at = w
		au = x
		av = y
		aw = S
		ax = V
		ay = W
		az = X
		aA = 0
		goto b
	}
	goto u
w:
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	bD = y + cU
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	cV = *(*int32)(unsafe.Add(a, uint32(S)))
	bE = bD
	bF = cV
	bG = 59
	goto x
y:
	if uint32(i) <= uint32(h) {
		J = k
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cX|32 != 101 {
		J = k
		goto a
	}
	bH = h + 1
	aH = 0
	Y = bH
	l = base.B2i32(uint32(i) <= uint32(bH))
	goto z
A:
	if l != 0 {
		j = c
		aW = h
		aX = i
		al = aH
		am = k
		aY = Y
		aZ = l
		goto e
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aI = bI - 43
	switch aI {
	case 0, 2:
	default:
		j = c
		aW = h
		aX = i
		al = bI
		am = k
		aY = aI
		aZ = l
		goto e
	}
	bJ = c + 204
	aJ = h + 2
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aJ
	bK = 0
	bL = base.B2i32(uint32(i) <= uint32(aJ))
	if bL == bK {
		goto al
	}
	aK = bK
am:
	bM = 255
	Z = base.B2i32(base.B2i32(uint32((aK&bM-48)&bM) < 10) == 0)
	aL = bL
	aM = bJ
	aN = aK
	aO = aI
	goto B
al:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aK = cZ
	goto am
C:
	if Z != 0 {
		n = c
		b2 = Z
		b3 = aL
		b4 = aM
		b5 = aN
		aS = aO
		aT = l
		goto K
	}
	aP = c + 204
	c1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = B
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	c2 = *(*int32)(unsafe.Add(a, uint32(c+176)))
	aQ = c2 - B
	bN = d + 8
	if aa < aQ {
		goto an
	}
ao:
	bU = 0
ap:
	bV = bU
aq:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aP
	ac = B
	E = bW
	p = bV
	ad = base.B2i32(bW == 0)
	goto D
h:
	bT = B + ab - 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if c4 != 95 {
		bU = ab
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = bT
	bV = ab
	goto aq
an:
	C = aa
	bO = aa
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = B + C
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[99]))))
	if c3&32 == 0 {
		goto as
	}
	bR = base.B2i32(bQ == 95)
	if bR&bO != 0 {
		goto at
	}
au:
	bS = C + 1
	if aQ != bS {
		C = bS
		bO = bR
		goto ar
	}
	ab = aQ
	goto h
as:
	if C != 0 {
		ab = C
		goto h
	}
	goto ao
at:
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP
	goto au
E:
	if ad != 0 {
		bY = c
		bZ = ac
		b0 = ad
		b1 = l
		goto I
	}
	if ac+p-1 == E {
		goto av
	}
	bX = 161
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ae = E - c6
	af = bX
	ag = c + 4
	ah = c + 276
	goto F
av:
	bX = 162
	goto aw
G:
	aR = 1
	m.StepsLeft = b - 1
	Fn11631(m, ag, ah, ae, aR, af)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == aR {
		ar = ae
		as = D
		at = af
		au = E
		av = p
		aw = ag
		ax = z
		ay = ah
		az = A
		aA = aR
		goto b
	}
	goto H
J:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = p + da
	a8 = p
	goto d
L:
	aU = *(*int32)(unsafe.Add(a, uint32(n+200)))
	dc = *(*int32)(unsafe.Add(a, uint32(n+172)))
	dd = *(*int32)(unsafe.Add(a, uint32(n+204)))
	ai = dd - aU
	aV = aU
	aj = n + 4
	ak = n + 276
	F = aU - dc
	goto M
N:
	m.StepsLeft = b - 1
	Fn11631(m, aj, ak, F, ai, 149)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		ar = ai
		as = aV
		at = aj
		au = ak
		av = F
		aw = aS
		ax = z
		ay = aT
		az = A
		aA = 2
		goto b
	}
	goto O
P:
	if base.B2i32(uint32((al-48)&255) < 10) == 0 {
		J = am
		goto a
	}
	a0 = j + 204
	di = *(*int32)(unsafe.Add(a, uint32(a0)))
	G = di + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = G
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	dj = *(*int32)(unsafe.Add(a, uint32(j+176)))
	a1 = dj - G
	b6 = d + 12
	if an < a1 {
		goto ax
	}
ay:
	cd = 0
az:
	ce = cd
aA:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = a0
	a2 = G
	aq = cf
	I = ce
	a3 = base.B2i32(cf == 0)
	goto Q
i:
	cc = G + ao - 1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if dl != 95 {
		cd = ao
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = cc
	ce = ao
	goto aA
ax:
	H = an
	b7 = an
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = G + H
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[99]))))
	if dk&32 == 0 {
		goto aC
	}
	ca = base.B2i32(b9 == 95)
	if ca&b7 != 0 {
		goto aD
	}
aE:
	cb = H + 1
	if a1 != cb {
		H = cb
		b7 = ca
		goto aB
	}
	ao = a1
	goto i
aC:
	if H != 0 {
		ao = H
		goto i
	}
	goto ay
aD:
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8
	goto aE
R:
	if a3 != 0 {
		goto f
	}
	if a2+I-1 == aq {
		goto aF
	}
	cg = 161
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(j+172)))
	a4 = aq - dn
	a5 = cg
	a6 = j + 4
	a7 = j + 276
	goto S
aF:
	cg = 162
	goto aG
T:
	ch = 1
	m.StepsLeft = b - 1
	Fn11631(m, a6, a7, a4, ch, a5)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == ch {
		ar = a4
		as = ap
		at = a5
		au = aq
		av = I
		aw = a6
		ax = z
		ay = a7
		az = A
		aA = 3
		goto b
	}
	goto f
U:
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = I + dr
	goto V
W:
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(dt)
	ci = 59
	goto X
Y:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
}
