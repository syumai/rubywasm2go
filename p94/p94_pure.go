package p94

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p84"
	"math"
	"unsafe"
)

func Fn92(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, bY, bZ, b0, b1, b2, k, b3, b4, b5, b6, b7, b8, b9, f, B int32
	var aS, C, aT, l, D, ca, cb, cc, cd, ce, cf, cg, h, ch, ci, aU int32
	var T, d, cj, aV, aW, ck, aX, aY, U, am, w, cl, E, aZ, an, ao int32
	var ap, cm, a0, cn, co, a1, F, cp, a2, cq, e, a3, cr, a4, aq, cs int32
	var ct, ar, a5, cu, b, as, G, x, cv, cw, at, V, cx, cy, W, X int32
	var cz, cA, a6, cB, au, cC, cD, a7, Y, Z, a8, cE, a9, ba, cF, cG int32
	var bb, bc, bd, av, aa, aw, be, cH, cI, bf, cJ, bg, cK, bh, bi, cL int32
	var ax, bj, ab, H, ac, y, cM, cN, cO, ay, cP, bk, az, aA, ad, aB int32
	var cQ, cR, bl, z, I, J, K, L, N, cS, cT, cU, bm, aC, aD, aE int32
	var aF, aG, cV, cW, ae, cX, cY, cZ, bn, A, aH, bo, bp, bq, c0, c1 int32
	var br, c2, bs, bt, bu, af, g, i, O, ag, aI, c3, aJ, c4, P, c5 int32
	var aK, ah, ai, c6, bv, c7, Q, aj, c8, c9, ak, da, db, dc, bw, dd int32
	var de, bx, by, bz, bA, df, bB, aL, aM, al, dg, dh, di, bC, bD, bE int32
	var bF, bG, bH, bI, aN, dj, bJ, bK, bL, bM, bN, aO, bO, dk, aP, dl int32
	var dm, dn, do, dp, bP, dq, dr, R, bQ, ds, dt, du, dv, dw, dx, dy int32
	var aQ, dz, dA, bR, S, bS, dB, dC, bT, dD, dE, dF, dG, aR, dH, bU int32
	var dI, dJ, bV, bW, dK, dL, dM, dN, dO, dP, bX, dQ, dR, dS, dT, dU int32
	var n, o, p, q, r, s, t, u, dV, dW, dX, dY, dZ, d0, v, d1 int32
	var d2, d3 int32
	j = 0
	bY = m.G1
	if bY == 2 {
		goto e
	}
	f = l0
	B = j
	aS = j
	C = j
	aT = j
	l = j
	D = j
f:
	ca = m.G1
	if ca == 2 {
		goto g
	}
	h = j
h:
	ch = m.G1
	if ch == 0 {
		goto i
	}
	T = aS
	d = aT
j:
	cj = m.G1
	if cj == 0 {
		goto k
	}
	U = B
	am = T
	w = C
l:
	cl = m.G1
	if cl == 0 {
		goto m
	}
	ao = am
	ap = D
n:
	cm = m.G1
	a0 = 0
	if base.B2i32(cm == a0)|base.B2i32(h == a0) != 0 {
		goto o
	}
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	a1 = ao
	F = ap
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	b = U
	as = a1
	G = w
	x = l
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	at = as
	V = F
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	W = at
	X = V
x:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	au = x
z:
	cC = m.G1
	if cC == 0 {
		goto A
	}
	a7 = W
B:
	Y = a7
	Z = au
	a8 = X
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	bb = Y
	bc = G
	bd = a8
E:
	av = bb
	aa = bc
	aw = Z
	be = bd
F:
	cH = m.G1
	if cH == 0 {
		goto G
	}
	ab = f
	H = av
	ac = aa
	y = be
H:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	ay = ab
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	z = ay
	I = b
	J = H
	K = ac
	L = aw
	N = y
b:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
M:
	cU = m.G1
	if cU == 0 {
		goto N
	}
	bm = z
	aC = I
	aD = J
	aE = K
	aF = L
	aG = N
O:
	cV = m.G1
	if cV == 0 {
		goto P
	}
	ae = bm
Q:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
S:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	bn = ae
	A = aC
	aH = aD
	bo = aE
	bp = aF
	bq = aG
U:
	c0 = m.G1
	if c0 != 0 {
		goto V
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+364))
	br = *(*int32)(unsafe.Add(a, uint32(A)+36))
	*(*int32)(unsafe.Add(a, uint32(A)+364)) = c1 + (br - aH)
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+40))
	bs = br
	bt = c2
	bu = 0
W:
	af = bs
	g = A
	i = bt
	O = bp
	ag = bq
	aI = bu
X:
	c3 = m.G1
	if c3 == 0 {
		goto Y
	}
	aJ = aI
Z:
	c4 = m.G1
	if c4 == 0 {
		goto aa
	}
	Q = af
	aj = aJ
ab:
	c8 = m.G1
	if c8 == 0 {
		goto ac
	}
	ak = aj
ad:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(h == 5) != 0 {
		goto ae
	}
	bw = Q
af:
	dd = m.G1
	if dd == 0 {
		goto ag
	}
	bx = O
ah:
	by = bw
	bz = ak
	bA = bx
ai:
	df = m.G1
	if df == 0 {
		goto aj
	}
ak:
	aL = by
	aM = bz
	al = bA
al:
	dg = m.G1
	if dg != 0 {
		goto am
	}
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+381)) = uint8(dh)
	if al != 0 {
		bJ = aL
		bK = g
		bL = aM
		bM = i
		bN = d
		aO = al
		bO = ag
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 28
	di = int32(*(*uint8)(unsafe.Add(a, uint32(g)+380)))
	if di != 0 {
		goto ao
	}
	bC = 0
ap:
	bD = bC
aq:
	bE = g
	bF = aM
	bG = i
	bH = al
	bI = ag
	aN = bD
ar:
	dj = m.G1
	if dj == 0 {
		goto as
	}
	bJ = aN
	bK = bE
	bL = bF
	bM = bG
	bN = d
	aO = bH
	bO = bI
an:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 6) != 0 {
		goto at
	}
au:
	dU = m.G1
	if dU == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 28
	b2 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = b3
	B = b9
	aS = b4
	C = b5
	aT = b6
	l = b8
	D = b7
	goto f
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = u
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = t
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 28
	m.StepsLeft = c
	return 0
g:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	h = cg
	goto h
i:
	ci = m.G0
	aU = ci - 32
	m.G0 = aU
	T = base.B2i32(f == 0)
	d = aU
	goto j
k:
	if T != 0 {
		z = f
		I = B
		J = T
		K = C
		L = l
		N = D
		goto b
	}
	aV = f & 3
	if aV != 0 {
		z = f
		I = B
		J = aV
		K = C
		L = l
		N = D
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = base.B2i32(aW&31 != 12)
	if aW&31 != 12 {
		z = f
		I = B
		J = ck
		K = C
		L = l
		N = D
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = aX & -2
	U = aY
	am = aY
	w = aX
	goto l
m:
	E = am
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = base.B2i32(E == 25588176)
	if E == 25588176 {
		a1 = E
		F = aZ
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if an != 0 {
		E = an
		goto aw
	}
	ao = an
	ap = aZ
	goto n
o:
	m.StepsLeft = c - 1
	Fn5019(m, U, 25588176)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = f
		o = U
		p = ao
		q = w
		r = d
		s = l
		t = ap
		u = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a2 = f + 20
	if w&1 == 0 {
		goto ax
	}
	e = a2
ay:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+381)))
	cr = base.B2i32(a3 == 1)
	if a3 == 1 {
		bm = f
		aC = e
		aD = cr
		aE = w
		aF = l
		aG = F
		goto O
	}
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+381)) = uint8(a4)
	aq = e + 344
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = e + 328
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+380)))
	if cs == a4 {
		goto az
	}
aA:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if ar == 0 {
		goto aB
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+352))
	b = e
	as = ar
	G = cu
	x = aq
	goto t
ax:
	cq = *(*int32)(unsafe.Add(a, uint32(a2)))
	e = cq
	goto ay
az:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+380)) = uint8(ct)
	*(*int64)(unsafe.Add(a, uint32(e)+364)) = 0
	goto aA
aB:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+381)) = uint8(a5)
	bE = e
	bF = ar
	bG = w
	bH = aq
	bI = F
	aN = a5
	goto ar
u:
	if G != 0 {
		av = as
		aa = G
		aw = x
		be = F
		goto F
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+348))
	at = 0
	V = cw
	goto v
w:
	if V != 0 {
		Y = at
		Z = x
		a8 = V
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = b + 48
	X = cy
	goto x
y:
	m.StepsLeft = c - 1
	cA = Fn104(m, x, X, W)
	a = m.M
	c = m.StepsLeft
	a6 = 1
	cB = m.G1
	if cB == a6 {
		n = f
		o = b
		p = W
		q = G
		r = d
		s = x
		t = X
		u = a6
		goto a
	}
	au = cA
	goto z
A:
	cD = *(*int32)(unsafe.Add(a, uint32(au)+8))
	a7 = cD
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ba = a9 + Y<<4
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ba))) = 12884901888
	cF = *(*int32)(unsafe.Add(a, uint32(b)+352))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+360))
	bb = cG
	bc = cF
	bd = a9
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = av
	cI = *(*int32)(unsafe.Add(a, uint32(b)+356))
	bf = cI + aa<<4 - 12
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cJ == 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if bi != 0 {
		goto aE
	}
	bj = aa
aF:
	ab = d + 12
	H = bh
	ac = bj
	y = d + 16
	goto H
aC:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 3
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = cK - 1
	goto aD
aE:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+372))
	ax = cL + bh
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bi + ax
	bj = ax
	goto aF
I:
	m.StepsLeft = c - 1
	cN = Fn5192(m, 115, y, ab)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		n = ab
		o = b
		p = H
		q = ac
		r = d
		s = aw
		t = y
		u = 2
		goto a
	}
	ay = cN
	goto J
K:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bk
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = az | ay
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(base.B2i32(aA != bk))
	if aA != 0 {
		bn = aA
		A = b
		aH = H
		bo = ac
		bp = az
		bq = y
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if aB != 0 {
		goto aG
	}
aH:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = cR + (ad - H)
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	af = ad
	g = b
	i = bl
	O = az
	ag = y
	aI = bl - ad
	goto X
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aB - ad
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cQ - aB
	goto aH
L:
	m.StepsLeft = c - 1
	Fn5020(m, z, 25217096)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		n = z
		o = I
		p = J
		q = K
		r = d
		s = L
		t = N
		u = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = cW
	goto Q
R:
	m.StepsLeft = c - 1
	Fn4979(m, ae, 25168854, 0)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		n = ae
		o = aC
		p = aD
		q = aE
		r = d
		s = aF
		t = aG
		u = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bs = bn
	bt = bo
	bu = aH
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = aI
	aJ = base.B2i32(uint32(i) <= uint32(af))
	goto Z
aa:
	if aJ == 0 {
		goto aI
	}
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+360))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	Q = bv
	aj = c7 & 8
	goto ab
aI:
	P = af
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aK = c5 - 9
	if 23 < uint32(aK) {
		ai = P
		goto c
	}
	if int32(1)<<(uint(aK)%32)&8388627 == 0 {
		ai = P
		goto c
	}
	ah = P + 1
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ah
	if uint32(ah) < uint32(i) {
		P = ah
		goto aK
	}
	ai = ah
c:
	c6 = base.B2i32(uint32(ai) < uint32(i))
	if uint32(ai) < uint32(i) {
		aL = c6
		aM = aK
		al = O
		goto al
	}
	goto aJ
ac:
	if aj != 0 {
		by = Q
		bz = aj
		bA = O
		goto ai
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = c9
	goto ad
ae:
	m.StepsLeft = c - 1
	db = Fn9497(m, Q, ak)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		n = Q
		o = g
		p = ak
		q = i
		r = d
		s = O
		t = ag
		u = 5
		goto a
	}
	bw = db
	goto af
ag:
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = de
	goto ah
aj:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bB
	*(*int32)(unsafe.Add(a, uint32(g)+360)) = bB
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	goto ak
am:
	bD = aL
	goto aq
ao:
	bC = 6
	goto ap
as:
	m.G0 = d + 32
	m.StepsLeft = c
	return aN
at:
	aP = 0
	dl = m.G1
	if dl == 2 {
		goto aL
	}
	R = aO
	bQ = aP
aM:
	ds = m.G1
	if ds == 2 {
		goto aN
	}
	aQ = aP
aO:
	dz = m.G1
	if dz == 0 {
		goto aP
	}
	S = bQ
	bS = aP
aQ:
	dB = m.G1
	if dB == 0 {
		goto aR
	}
aS:
	dC = m.G1
	bT = 0
	if base.B2i32(dC == bT)|base.B2i32(aQ == bT) != 0 {
		goto aT
	}
aU:
	dE = m.G1
	if dE == 0 {
		goto aV
	}
aW:
	dF = m.G1
	if dF == 0 {
		goto aX
	}
	aR = S
aY:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aQ == 1) != 0 {
		goto aZ
	}
a0:
	dJ = m.G1
	if dJ == 0 {
		goto a1
	}
a2:
	dT = m.G1
	if dT == 1 {
		n = bJ
		o = bK
		p = bL
		q = bM
		r = bN
		s = aO
		t = bO
		u = 6
		goto a
	}
	goto au
aL:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(bP)))
	dr = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	R = dq
	bQ = dr
	goto aM
d:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bW
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = R
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	goto a2
aN:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aQ = dy
	goto aO
aP:
	dA = m.G0
	bR = dA - 16
	m.G0 = bR
	S = bR
	bS = base.B2i32(4294967287 < uint32(R-9))
	goto aQ
aR:
	if bS != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	goto aS
aT:
	m.StepsLeft = c - 1
	Fn5009(m, 25295044, S)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bV = S
		bW = 0
		goto d
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = c - 1
	dG = Fn5160(m)
	a = m.M
	c = m.StepsLeft
	aR = dG
	goto aY
aZ:
	m.StepsLeft = c - 1
	Fn5185(m, aR, R)
	a = m.M
	c = m.StepsLeft
	bU = 1
	dI = m.G1
	if dI == bU {
		bV = aR
		bW = bU
		goto d
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, b4, b5, b6, b7, b8, x, b9, ca, cb, cc, cd, b, s, f, a1 int32
	var F, ce, cf, cg, ch, ci, cj, ck, g, cl, G, cm, H, cn, a2, ac int32
	var a3, co, cp, ad, cq, a4, cr, I, ae, af, a5, cs, ag, a6, ah, a7 int32
	var ai, ct, cu, y, cv, cw, a8, cx, cy, aj, cz, ak, al, am, cA, a9 int32
	var ba, an, cB, bb, ao, cC, bc, cD, bd, cE, be, bf, bg, bh, ap, v int32
	var cF, aq, bi, ar, J, cG, bj, bk, as, w, cH, at, cI, bl, cJ, K int32
	var cK, cL, au, cM, cN, cO, L, cP, cQ, bm, N, av, cR, O, cS, aw int32
	var cT, cU, ax, cV, cW, bn, cX, ay, bo, az, cY, P, cZ, aA, c0, c1 int32
	var Q, c2, c3, bp, t, bq, br, e, c4, c5, aB, c6, R, bs, bt, aC int32
	var S, c7, c8, c9, aD, da, aE, bu, bv, bw, db, h, dc, T, dd, bx int32
	var by, de, df, dg, bz, bA, bB, dh, bC, di, dj, bD, bE, bF, dk, bG int32
	var dl, dm, U, z, dn, bH, do, aF, V, dp, W, X, A, bI, dq, aG int32
	var bJ, aH, bK, aI, dr, ds, B, dt, du, bL, dv, dw, Y, bM, dx, aJ int32
	var bN, bO, bP, aK, aL, aM, dy, bQ, aN, dz, dA, aO, dB, aP, bR, bS int32
	var bT, dC, d, i, k, j, dD, C, dE, bU, bV, dF, dG, aQ, dH, bW int32
	var dI, aR, aS, dJ, Z, aT, aU, bX, dK, aV, bY, aW, bZ, aX, dL, dM int32
	var D, dN, dO, b0, dP, dQ, aY, dR, aa, b1, dS, aZ, b2, dT, dU, a0 int32
	var dV, b3, dW, u, dX, l, n, o, p, q, r, dY, dZ, d0, d1, d2 int32
	var d3, E, d4, d5, d6 int32
	ab = 0
	b4 = m.G1
	if b4 == 2 {
		goto i
	}
	b = l0
	s = l1
	f = l2
	a1 = ab
	F = ab
j:
	ce = m.G1
	if ce == 2 {
		goto k
	}
	g = ab
l:
	cl = m.G1
	if cl != 0 {
		goto m
	}
	G = base.B2i32(f == 0)
n:
	cm = m.G1
	if cm == 0 {
		goto o
	}
	H = G
p:
	cn = m.G1
	a2 = 0
	if base.B2i32(cn == a2)|base.B2i32(g == a2) != 0 {
		goto q
	}
	ad = F
r:
	cq = m.G1
	if cq == 0 {
		goto s
	}
	bb = H
	ao = ad
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	be = s
	bf = bb
	bg = ao
v:
	bh = be
	ap = bf
	v = bg
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	ar = bh
	J = ap
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	as = ar
	w = J
A:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	K = as
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	au = K
E:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	L = au
G:
	cP = m.G1
	if cP == 0 {
		goto H
	}
	bm = L
I:
	N = bm
	av = w
e:
	cR = m.G1
	if cR != 0 {
		goto J
	}
	O = 0
K:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	ax = N
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
	ay = ax
	bo = O
	az = v
O:
	cY = m.G1
	if cY != 0 {
		goto P
	}
	P = 0
Q:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	Q = f
S:
	c2 = m.G1
	if c2 == 0 {
		goto T
	}
	bp = Q
U:
	t = ay
	bq = bp
	br = P
	e = az
V:
	c4 = m.G1
	if c4 == 0 {
		goto W
	}
	aB = bq
X:
	c6 = m.G1
	if c6|aB == 0 {
		goto Y
	}
	aC = aB
	S = br
Z:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	aD = aC
ab:
	da = m.G1
	if da == 0 {
		goto ac
	}
	bu = aD
ad:
	bv = bu
	bw = S
ae:
	db = m.G1
	if db == 0 {
		goto af
	}
	aF = bv
	V = bw
ag:
	dp = m.G1
	if dp == 0 {
		goto ah
	}
	aK = aF
	aL = V
	aM = e
ai:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
	aO = b
ak:
	dB = m.G1
	if dB == 0 {
		goto al
	}
	aP = aO
	bR = aK
	bS = aL
	bT = aM
am:
	dC = m.G1
	if dC == 0 {
		goto an
	}
	d = aP
	i = bR
	k = bS
	j = bT
b:
	dD = m.G1
	if dD != 0 {
		goto ao
	}
	C = 0
ap:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
	aQ = i
ar:
	dH = m.G1
	if dH == 0 {
		goto as
	}
	aR = aQ
	aS = j
at:
	dJ = m.G1
	if dJ == 0 {
		goto au
	}
	b1 = aR
av:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 8) != 0 {
		goto aw
	}
	a0 = d
ax:
	dV = m.G1
	if dV == 0 {
		goto ay
	}
	b3 = a0
az:
	dW = m.G1
	if dW == 0 {
		goto aA
	}
aB:
	u = C
c:
	dX = m.G1
	if dX == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 20
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = b9
	s = cd
	f = ca
	a1 = cb
	F = cc
	goto j
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = r
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = q
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	m.StepsLeft = c
	return 0
k:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	g = ck
	goto l
m:
	G = a1
	goto n
o:
	if G != 0 {
		bb = G
		ao = F
		goto t
	}
	H = 0
	goto p
q:
	ac = 1
	a3 = 0
	m.StepsLeft = c - 1
	co = Fn749(m, b, 25165998, ac, ac, a3)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == ac {
		l = b
		n = s
		o = f
		p = H
		q = F
		r = a3
		goto a
	}
	ad = co
	goto r
s:
	if ad == 0 {
		u = H
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 == cr {
		goto aD
	}
	ak = a4
aE:
	al = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = ak + 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	cA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a9 = 0
	if a9 < al {
		goto aF
	}
	ba = a9
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA + ba
	an = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = an + 1
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if cB == 10 {
		bh = s
		ap = am
		v = an
		goto w
	}
	t = s
	bq = f
	br = am
	e = an
	goto V
aH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	m.StepsLeft = c
	return 0
aD:
	I = b + 116
	ae = b + 124
	af = b + 120
	a5 = 0
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = cs - ag
	if 1073741822 < a6 {
		aj = a5
		goto f
	}
	ah = 1
	a7 = a6 << (uint(ah) % 32)
	if uint32(a7) <= uint32(ah) {
		goto aI
	}
	ai = a7
aJ:
	if ag != 0 {
		goto aK
	}
	m.StepsLeft = c - 1
	cu = Fn12627(m, ai)
	a = m.M
	c = m.StepsLeft
	y = cu
aL:
	if y == 0 {
		aj = a5
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y + (cv - cw)
	a8 = 1
	cx = *(*int32)(unsafe.Add(a, uint32(af)))
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y + (cx-cy)<<(uint(a8)%32)
	*(*int32)(unsafe.Add(a, uint32(I))) = y
	aj = a8
f:
	if aj == 0 {
		goto aH
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	ak = cz
	goto aE
aI:
	ai = ah
	goto aJ
aK:
	m.StepsLeft = c - 1
	ct = Fn12633(m, ag, ai)
	a = m.M
	c = m.StepsLeft
	y = ct
	goto aL
aF:
	ba = al
	goto aG
u:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	cD = base.B2i32(bc != 10)
	if bc != 10 {
		ay = s
		bo = cD
		az = ao
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	be = bd
	bf = cE
	bg = bd - 1
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	aq = ap - 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi
	ar = bi
	J = aq
	goto y
z:
	if f != 0 {
		N = ar
		av = J
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = base.B2i32(bj == 0)
	if bj == 0 {
		N = bk
		av = J
		goto e
	}
	as = bk
	w = 0
	goto A
B:
	at = 0
	m.StepsLeft = c - 1
	cI = Fn749(m, b, 25348413, at, at, at)
	a = m.M
	c = m.StepsLeft
	bl = 1
	cJ = m.G1
	if cJ == bl {
		l = b
		n = as
		o = f
		p = w
		q = v
		r = bl
		goto a
	}
	K = cI
	goto C
D:
	cL = base.B2i32(K == 0)
	if K == 0 {
		u = w
		goto c
	}
	au = cL
	goto E
F:
	m.StepsLeft = c - 1
	cN = Fn748(m, b)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		l = b
		n = au
		o = f
		p = w
		q = v
		r = 2
		goto a
	}
	L = cN
	goto G
H:
	cQ = base.B2i32(L == 0)
	if L == 0 {
		u = w
		goto c
	}
	bm = cQ
	goto I
J:
	O = av
	goto K
L:
	aw = 0
	m.StepsLeft = c - 1
	cT = Fn749(m, b, 25165942, aw, aw, aw)
	a = m.M
	c = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		l = b
		n = N
		o = f
		p = O
		q = v
		r = 3
		goto a
	}
	ax = cT
	goto M
N:
	if ax == 0 {
		u = O
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bn = cW - 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	cX = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	m.StepsLeft = c
	return 1
P:
	P = bo
	goto Q
R:
	aA = 0
	m.StepsLeft = c - 1
	c0 = Fn749(m, b, 25348413, aA, aA, aA)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		l = b
		n = ay
		o = f
		p = P
		q = az
		r = 4
		goto a
	}
	Q = c0
	goto S
T:
	c3 = base.B2i32(Q == 0)
	if Q == 0 {
		u = P
		goto c
	}
	bp = c3
	goto U
W:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = c5
	goto X
Y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bt = base.B2i32(bs <= R)
	if bs <= R {
		bv = bt
		bw = R
		goto ae
	}
	aC = bt
	S = R
	goto Z
aa:
	m.StepsLeft = c - 1
	c8 = Fn748(m, b)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		l = b
		n = t
		o = aC
		p = S
		q = e
		r = 5
		goto a
	}
	aD = c8
	goto ab
ac:
	if aD == 0 {
		goto aM
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE != 0 {
		d = b
		i = aE
		k = S
		j = e
		goto b
	}
	bu = aE
	goto ad
aM:
	m.StepsLeft = c
	return 0
af:
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	T = dc - 5
	switch T {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	default:
		d = b
		i = h
		k = T
		j = e
		goto b
	case 4:
		goto aQ
	}
d:
	dn = base.B2i32(128 < uint32(z))
	if 128 < uint32(z) {
		d = b
		i = dn
		k = U
		j = e
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	do = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aF = bH
	V = base.B2i32(bH != do)
	goto ag
aQ:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bE = base.B2i32(bD-h < 112)
	if bD-h < 112 {
		d = b
		i = h
		k = bE
		j = e
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dk = base.B2i32(bF != 10)
	if bF != 10 {
		d = b
		i = dk
		k = bE
		j = e
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = bG
	z = bG + (dl + dm)
	goto d
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bA = base.B2i32(bz-h < 112)
	if bz-h < 112 {
		d = b
		i = h
		k = bA
		j = e
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dh = base.B2i32(bB != 8)
	if bB != 8 {
		d = b
		i = dh
		k = bA
		j = e
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	di = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = bC
	z = bC + (di + dj)
	goto d
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bx != 0 {
		d = b
		i = bx
		k = T
		j = e
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+216))
	de = *(*int32)(unsafe.Add(a, uint32(b)+208))
	df = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = by
	z = by + (de + (df + dg))
	goto d
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	U = T
	z = dd
	goto d
ah:
	if V == 0 {
		goto aR
	}
	aJ = aF
	bN = V
	bO = e
aS:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 9
	bP = aJ + 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	aK = bP
	aL = bN
	aM = bO
	goto ai
aR:
	W = b + 84
	X = b + 92
	A = b + 88
	bI = 0
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	bJ = dq - aG
	if 1073741822 < bJ {
		Y = bI
		goto g
	}
	aH = 1
	bK = bJ << (uint(aH) % 32)
	if uint32(bK) <= uint32(aH) {
		goto aT
	}
	aI = bK
aU:
	if aG != 0 {
		goto aV
	}
	m.StepsLeft = c - 1
	ds = Fn12627(m, aI)
	a = m.M
	c = m.StepsLeft
	B = ds
aW:
	if B == 0 {
		Y = bI
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	du = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = B + (dt - du)
	bL = 1
	dv = *(*int32)(unsafe.Add(a, uint32(A)))
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + (dv-dw)<<(uint(bL)%32)
	*(*int32)(unsafe.Add(a, uint32(W))) = B
	Y = bL
g:
	bM = base.B2i32(Y == 0)
	if Y == 0 {
		aP = b
		bR = X
		bS = bM
		bT = A
		goto am
	}
	dx = *(*int32)(unsafe.Add(a, uint32(X)))
	aJ = dx
	bN = bM
	bO = A
	goto aS
aT:
	aI = aH
	goto aU
aV:
	m.StepsLeft = c - 1
	dr = Fn12633(m, aG, aI)
	a = m.M
	c = m.StepsLeft
	B = dr
	goto aW
aj:
	bQ = 0
	aN = 1
	m.StepsLeft = c - 1
	dz = Fn747(m, b, t, bQ, bQ, aN, aN)
	a = m.M
	c = m.StepsLeft
	dA = m.G1
	if dA == aN {
		l = b
		n = t
		o = aK
		p = aL
		q = aM
		r = 6
		goto a
	}
	aO = dz
	goto ak
al:
	m.StepsLeft = c
	return aO
an:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 1
	m.StepsLeft = c
	return 0
ao:
	C = k
	goto ap
aq:
	bU = 1
	bV = 0
	m.StepsLeft = c - 1
	dF = Fn749(m, d, 25330544, bU, bV, bV)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == bU {
		l = d
		n = t
		o = i
		p = C
		q = j
		r = 7
		goto a
	}
	aQ = dF
	goto ar
as:
	if aQ == 0 {
		u = C
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+92))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+88))
	aR = bW
	aS = base.B2i32(bW != dI)
	goto at
au:
	if aS == 0 {
		goto aX
	}
	aa = aR
aY:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aa + 4
	b1 = aa
	goto av
aX:
	Z = d + 84
	aT = d + 92
	aU = d + 88
	bX = 0
	dK = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	bY = dK - aV
	if 1073741822 < bY {
		aY = bX
		goto h
	}
	aW = 1
	bZ = bY << (uint(aW) % 32)
	if uint32(bZ) <= uint32(aW) {
		goto aZ
	}
	aX = bZ
a0:
	if aV != 0 {
		goto a1
	}
	m.StepsLeft = c - 1
	dM = Fn12627(m, aX)
	a = m.M
	c = m.StepsLeft
	D = dM
a2:
	if D == 0 {
		aY = bX
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aT)))
	dO = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = D + (dN - dO)
	b0 = 1
	dP = *(*int32)(unsafe.Add(a, uint32(aU)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = D + (dP-dQ)<<(uint(b0)%32)
	*(*int32)(unsafe.Add(a, uint32(Z))) = D
	aY = b0
h:
	if aY == 0 {
		b3 = d
		goto az
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aT)))
	aa = dR
	goto aY
aZ:
	aX = aW
	goto a0
a1:
	m.StepsLeft = c - 1
	dL = Fn12633(m, aV, aX)
	a = m.M
	c = m.StepsLeft
	D = dL
	goto a2
aw:
	aZ = 0
	b2 = 1
	m.StepsLeft = c - 1
	dT = Fn747(m, d, t, aZ, aZ, b2, aZ)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == b2 {
		l = d
		n = t
		o = b1
		p = C
		q = aS
		r = 8
		goto a
	}
	a0 = dT
	goto ax
ay:
	m.StepsLeft = c
	return a0
aA:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 1
	goto aB
aC:
	m.StepsLeft = c
	return u
}
func Fn1011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, bg, bh, bi, bj, bk, f, bl, bm, bn, bo, bp, bq, br, b, c int32
	var g, au, av, aw, A, bs, bt, bu, bv, bw, bx, by, r, bz, bA, ax int32
	var bB, n, s, B, bC, ay, bD, az, bE, aA, bF, bG, t, bH, T, bI int32
	var bJ, aB, aC, C, bK, aD, bL, D, U, V, aE, bM, W, aF, X, aG int32
	var Y, bN, bO, u, bP, bQ, aH, bR, bS, Z, bT, E, aI, bU, aJ, aK int32
	var bV, aL, F, aa, bW, aM, ab, G, H, bX, bY, aN, bZ, I, b0, ac int32
	var ad, v, b1, b2, aO, ae, aP, h, o, aQ, aR, b3, af, b4, aS, ag int32
	var w, b5, b6, b7, ah, b8, J, b9, ca, aT, aU, aV, aW, i, x, cb int32
	var aX, cc, cd, aY, ce, aZ, cf, a0, cg, ai, aj, ch, K, L, y, a1 int32
	var ci, ak, a2, al, a3, am, cj, ck, z, cl, cm, a4, cn, co, an, cp int32
	var N, a5, ao, ap, cq, a6, cr, cs, aq, ct, a7, a8, cu, j, ar, cv int32
	var cw, a9, cx, cy, ba, cz, cA, bb, bc, cB, cC, as, bd, cD, cE, at int32
	var cF, be, bf, e, cG, O, P, Q, R, S, cH, cI, cJ, cK, cL, cM int32
	var k, cN, cO, cP int32
	var cQ, l, cR, cS, p, cT, cU, cV, cW int64
	q = 0
	bg = m.G1
	if bg == 2 {
		goto h
	}
	b = l0
	c = l1
	g = l2
	au = q
	av = q
	aw = q
	A = q
i:
	bs = m.G1
	if bs == 2 {
		goto j
	}
	r = q
k:
	bz = m.G1
	if bz == 0 {
		goto l
	}
	n = au
	s = av
	B = aw
m:
	bC = m.G1
	if s != 0 {
		goto n
	}
	ay = 1
o:
	if ay != 0 {
		goto p
	}
	F = n
	aa = s
q:
	bW = m.G1
	if F != 0 {
		goto r
	}
	aM = 1
s:
	if aM == 0 {
		ac = F
		ad = aa
		v = A
		goto c
	}
	ab = F
	G = aa
	H = A
t:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	I = ab
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	ac = I
	ad = G
	v = H
c:
	b1 = m.G1
	b2 = m.G1
	if b2 != 0 {
		goto x
	}
	aO = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ae == aO {
		e = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	h = ae
	o = aP
	aQ = base.B2i32(aP == 11)
y:
	if aQ != 0 {
		goto z
	}
	aR = 1
A:
	if aR == 0 {
		j = h
		ar = o
		goto d
	}
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	ag = g
	w = o
C:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(r == 2) != 0 {
		goto D
	}
	ah = ag
E:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	aT = ah
	aU = h
	aV = w
G:
	aW = aT
	i = aU
	x = aV
H:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	ai = aW
	aj = i
J:
	ch = m.G1
	if ch == 0 {
		goto K
	}
	ao = aj
	ap = x
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(r == 3) != 0 {
		goto M
	}
	aq = ap
N:
	ct = m.G1
	if ct == 0 {
		e = aq
		goto a
	}
	a7 = ao
	a8 = aq
O:
	cu = m.G1
	if cu == 0 {
		goto P
	}
	j = a7
	ar = a8
d:
	cv = m.G1
	if cv == 0 {
		goto Q
	}
	as = j
	bd = ar
R:
	cD = m.G1
	if cD == 0 {
		goto S
	}
	bf = bd
T:
	e = bf
a:
	cG = m.G1
	if cG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 28
	bk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bl
	c = br
	g = bm
	au = bn
	av = bo
	aw = bp
	A = bq
	goto i
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = S
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = R
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 28
	m.StepsLeft = d
	return 0
j:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	r = by
	goto k
l:
	bA = m.G0
	ax = bA - 32
	m.G0 = ax
	bB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	n = bB
	s = base.B2i32(g == 0)
	B = ax
	goto m
n:
	ay = bC
	goto o
p:
	bD = m.G1
	if n != 0 {
		goto V
	}
	az = 1
W:
	if az == 0 {
		T = n
		goto e
	}
	bE = m.G1
	aA = 0
	if base.B2i32(bE == aA)|base.B2i32(r == aA) != 0 {
		goto X
	}
	t = n
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	T = t
e:
	bI = m.G1
	if bI != 0 {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aB = bJ
ab:
	aC = T
	C = aB
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	F = aC
	aa = C
	goto q
V:
	az = bD
	goto W
X:
	m.StepsLeft = d - 1
	bF = Fn1368(m, b)
	a = m.M
	d = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		O = g
		P = n
		Q = s
		R = A
		S = 0
		goto b
	}
	t = bF
	goto Y
Z:
	if t != 0 {
		T = t
		goto e
	}
	aC = t
	C = 0
	goto ac
aa:
	aB = s
	goto ab
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aD == bL {
		goto ae
	}
	E = aD
af:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = E + 12
	aI = *(*int32)(unsafe.Add(a, uint32(C)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aI
	cQ = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(E))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aK = aJ + 40
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aK
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = base.B2i32(bV == 2)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	ab = aL
	G = aK
	H = aI
	goto t
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
ae:
	D = b + 208
	U = b + 216
	V = b + 212
	aE = 0
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = bM - W
	if 1073741822 < aF {
		Z = aE
		goto f
	}
	X = 1
	aG = aF << (uint(X) % 32)
	if uint32(aG) <= uint32(X) {
		goto ah
	}
	Y = aG
ai:
	if W != 0 {
		goto aj
	}
	m.StepsLeft = d - 1
	bO = Fn12627(m, Y)
	a = m.M
	d = m.StepsLeft
	u = bO
ak:
	if u == 0 {
		Z = aE
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(U))) = u + (bP - bQ)
	aH = 1
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(V))) = u + (bR-bS)<<(uint(aH)%32)
	*(*int32)(unsafe.Add(a, uint32(D))) = u
	Z = aH
f:
	if Z == 0 {
		goto ag
	}
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	E = bT
	goto af
ah:
	Y = X
	goto ai
aj:
	m.StepsLeft = d - 1
	bN = Fn12633(m, W, Y)
	a = m.M
	d = m.StepsLeft
	u = bN
	goto ak
r:
	aM = bW
	goto s
u:
	m.StepsLeft = d - 1
	bY = Fn1368(m, b)
	a = m.M
	d = m.StepsLeft
	aN = 1
	bZ = m.G1
	if bZ == aN {
		O = g
		P = ab
		Q = G
		R = H
		S = aN
		goto b
	}
	I = bY
	goto v
w:
	if I != 0 {
		ac = I
		ad = G
		v = H
		goto c
	}
	e = 0
	goto a
x:
	h = ac
	o = ad
	aQ = v
	goto y
z:
	aR = b1
	goto A
B:
	if g != 0 {
		aW = g
		i = h
		x = o
		goto H
	}
	if o != 15 {
		as = h
		bd = o
		goto R
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h + 40
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aS = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	ag = aS
	w = af
	goto C
D:
	m.StepsLeft = d - 1
	b6 = Fn1368(m, b)
	a = m.M
	d = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		O = ag
		P = h
		Q = w
		R = v
		S = 2
		goto b
	}
	ah = b6
	goto E
F:
	if ah == 0 {
		e = w
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	b9 = base.B2i32(J == 0)
	if J == 0 {
		e = w
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	aT = b9
	aU = J
	aV = ca
	goto G
I:
	switch x - 11 {
	case 0:
		j = i
		ar = x
		goto d
	default:
	case 5:
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ai = base.B2i32(a0 != cg)
	aj = a0
	goto J
al:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = l
	cR = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cR
	cc = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cc
	cS = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cS
	cd = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cd
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 8589934593
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	aY = 1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ + 40
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(cf == 2)
	e = aY
	goto a
K:
	if ai == 0 {
		goto am
	}
	N = aj
	a5 = x
an:
	*(*int32)(unsafe.Add(a, uint32(N))) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = N + 4
	ao = N
	ap = a5
	goto L
am:
	K = b + 192
	L = b + 200
	y = b + 196
	a1 = 0
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	a2 = ci - ak
	if 1073741822 < a2 {
		an = a1
		goto g
	}
	al = 1
	a3 = a2 << (uint(al) % 32)
	if uint32(a3) <= uint32(al) {
		goto ao
	}
	am = a3
ap:
	if ak != 0 {
		goto aq
	}
	m.StepsLeft = d - 1
	ck = Fn12627(m, am)
	a = m.M
	d = m.StepsLeft
	z = ck
ar:
	if z == 0 {
		an = a1
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	cm = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = z + (cl - cm)
	a4 = 1
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + (cn-co)<<(uint(a4)%32)
	*(*int32)(unsafe.Add(a, uint32(K))) = z
	an = a4
g:
	if an == 0 {
		a7 = L
		a8 = y
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	N = cp
	a5 = y
	goto an
ao:
	am = al
	goto ap
aq:
	m.StepsLeft = d - 1
	cj = Fn12633(m, ak, am)
	a = m.M
	d = m.StepsLeft
	z = cj
	goto ar
M:
	a6 = 0
	m.StepsLeft = d - 1
	cr = Fn1008(m, b, c, a6, a6)
	a = m.M
	d = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		O = ai
		P = ao
		Q = ap
		R = v
		S = 3
		goto b
	}
	aq = cr
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
Q:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a9 = cw - 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a9
	cx = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cx - 12
	cy = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cy
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ba
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = p
	cz = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cz
	cT = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cT
	cA = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cA
	cU = *(*int64)(unsafe.Add(a, uint32(j)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb + 40
	bc = 1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cB + bc
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(cC == 2)
	e = bc
	goto a
S:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	at = cE - 12
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = at
	cF = *(*int32)(unsafe.Add(a, uint32(at)+8))
	be = *(*int32)(unsafe.Add(a, uint32(as)+24))
	cV = *(*int64)(unsafe.Add(a, uint32(as)+16))
	cW = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25278845
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25368817
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = be
	bf = 0
	goto T
U:
	m.G0 = B + 32
	m.StepsLeft = d
	return e
}
func Fn1025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, eS, eT, eU, eV, eW, C, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e, B, i, f, g, h, d, cW, cX, ae, af, ag, e9 int32
	var fa, fb, fc, fd, fe, ff, l, fg, fh, a7, a8, c, fi, cY, cZ, fj int32
	var c0, c1, bF, N, I, fk, ah, c2, bG, bH, bI, fl, c3, fm, fn, c4 int32
	var U, fo, c5, fp, ai, fq, fr, j, A, fs, c6, ft, fu, fv, fw, fx int32
	var bJ, fy, fz, fA, V, bK, bL, fB, fC, fD, fE, fF, fG, fH, bM, fI int32
	var fJ, fK, c7, c8, bN, c9, da, bO, fL, db, fM, fN, bP, fO, fP, bQ int32
	var fQ, fR, dc, fS, dd, fT, de, df, fU, fV, fW, fX, fY, fZ, bR, f0 int32
	var f1, f2, dg, dh, f3, bS, f4, di, aj, E, k, f5, dj, dk, bT, f6 int32
	var dl, f7, f8, f9, ga, gb, bU, gc, gd, ge, W, bV, bW, gf, gg, gh int32
	var gi, gj, gk, gl, bX, gm, gn, gp, dm, dn, bY, do, dp, bZ, gq, dq int32
	var gr, gs, b0, gt, gu, b1, gv, gw, dr, gx, ds, gy, dt, du, gz, gA int32
	var gB, gC, gD, gE, b2, gF, gG, gH, dv, gI, a9, gJ, dw, G, gK, X int32
	var gL, dx, dy, b3, gM, dz, gN, gO, gP, gQ, gR, b4, gS, gT, gU, Y int32
	var b5, b6, gV, gW, gX, gY, gZ, g0, g1, b7, g2, g3, g4, dA, dB, b8 int32
	var dC, dD, b9, g5, dE, g6, g7, ca, g8, g9, cb, ha, hb, dF, hc, dG int32
	var hd, dH, dI, he, hf, hg, hh, hi, hj, cc, hk, hl, hm, dJ, hn, ba int32
	var ho, dK, dL, Z, hp, aa, bb, hq, cd, hr, hs, ht, hu, hv, ce, hw int32
	var hx, hy, bc, dM, dN, hz, hA, hB, hC, hD, hE, hF, dO, hG, dP, bd int32
	var O, hH, dQ, cf, cg, ch, hI, dR, hJ, hK, be, hL, hM, dS, dT, dU int32
	var hN, dV, hO, dW, hP, hQ, hR, hS, hT, hU, ci, hV, hW, hX, dX, hY int32
	var F, hZ, bf, h0, bg, h1, bh, h2, h3, h4, h5, h6, cj, h7, h8, h9 int32
	var ak, dY, dZ, ia, ib, ic, id, ie, ig, ih, al, ii, ij, d0, d1, P int32
	var d2, am, ik, il, im, d3, in, io, ck, ip, bi, iq, an, ir, is, d4 int32
	var it, bj, iu, d5, iv, bk, iw, ix, iy, cl, iz, cm, iA, iB, iC, bl int32
	var bm, bn, iD, iE, iF, iG, iH, iI, cn, iJ, iK, iL, d6, iM, d7, co int32
	var H, iN, bo, iO, bp, iP, iQ, iR, iS, iT, cp, iU, iV, iW, ao, d8 int32
	var d9, iX, iY, iZ, i0, i1, i2, i3, ap, i4, i5, ea, eb, Q, ec, aq int32
	var i6, i7, i8, ed, i9, ja, cq, jb, bq, jc, ar, jd, je, ee, jf, br int32
	var jg, ef, jh, bs, ji, jj, jk, cr, jl, cs, jm, jn, jo, bt, bu, bv int32
	var jp, jq, jr, js, jt, ju, ct, jv, jw, jx, eg, jy, eh, ei, J, jz int32
	var cu, jA, jB, as, bw, K, L, jC, jD, jE, jF, ej, R, jG, S, jH int32
	var jI, jJ, bx, jK, by, jL, jM, jN, bz, jO, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, jP, jQ, jR, ab, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, jS, ek, jT, jU, jV, jW, jX, cv, jY, jZ, j0, aM, cw, el, j1 int32
	var j2, j3, j4, j5, j6, j7, cx, j8, j9, bA, em, ka, en, eo, kb, kc int32
	var kd, ke, cy, kf, ep, kg, kh, eq, er, ki, kj, kk, kl, km, kn, cz int32
	var ko, kp, kq, kr, ks, aN, ac, aO, aP, aQ, aR, aS, aT, aU, aV, kt int32
	var es, ku, kv, kw, kx, ky, cA, kz, kA, kB, aW, cB, et, kC, kD, kE int32
	var kF, kG, kH, kI, cC, kJ, kK, bB, eu, kL, ev, ew, kM, kN, kO, kP int32
	var cD, kQ, ex, kR, kS, ey, ez, kT, kU, kV, kW, kX, kY, cE, kZ, k0 int32
	var k1, k2, k3, aX, aY, ad, aZ, a0, a1, a2, a3, a4, a5, k4, eA, k5 int32
	var k6, k7, k8, k9, cF, la, lb, lc, a6, cG, eB, ld, le, lf, lg, lh int32
	var li, lj, cH, lk, ll, bC, eC, lm, eD, eE, ln, lo, lp, lq, cI, lr int32
	var eF, ls, lt, eG, eH, lu, lv, lw, lx, ly, lz, cJ, lA, lB, lC, lD int32
	var lE, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, lF, lG, bD, lH, lI int32
	var lJ, eI, eJ, eK, eL, eM, eN, eO, cU, bE, eP, eQ, eR, lK, lL, lM int32
	var cV, lN, lO, lP, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, lQ, lR, lS, lT, lU, lV, D, lW, lX, lY int32
	T = 0
	eS = m.G1
	if eS == 2 {
		goto w
	}
	e = l0
	B = l1
	i = l2
	f = l3
	g = l4
	h = l5
	d = l6
	cW = T
	cX = T
	ae = T
	af = T
	ag = T
x:
	e9 = m.G1
	if e9 == 2 {
		goto y
	}
	l = T
z:
	fg = m.G1
	if fg == 0 {
		goto A
	}
	a8 = cW
	c = cX
B:
	fi = m.G1
	if fi == 0 {
		goto C
	}
	bF = a8
	N = ae
	I = af
D:
	fk = m.G1
	if fk == 0 {
		goto E
	}
	bH = bF
	bI = ag
F:
	fl = m.G1
	c3 = 0
	if base.B2i32(fl == c3)|base.B2i32(l == c3) != 0 {
		goto G
	}
H:
	fn = m.G1
	if fn == 0 {
		goto I
	}
	c4 = bH
	U = bI
J:
	fo = m.G1
	if fo == 0 {
		goto K
	}
	j = c4
	A = N
L:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(l == 1) != 0 {
		goto M
	}
	bS = B
N:
	f4 = m.G1
	if f4 == 0 {
		goto O
	}
	aj = bS
	E = I
	k = U
P:
	f5 = m.G1
	if f5 == 0 {
		goto Q
	}
	bT = aj
R:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(l == 2) != 0 {
		goto S
	}
	a9 = bT
T:
	gJ = m.G1
	if gJ == 0 {
		goto U
	}
	dw = a9
V:
	G = dw
W:
	gK = m.G1
	if gK != 0 {
		goto X
	}
	X = base.B2i32(f == 2)
Y:
	gL = m.G1
	if gL == 0 {
		goto Z
	}
	b3 = X
aa:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(l == 3) != 0 {
		goto ab
	}
	ba = b3
ac:
	ho = m.G1
	if ho == 0 {
		goto ad
	}
	dK = E
ae:
	dL = ba
	Z = dK
af:
	hp = m.G1
	if hp == 0 {
		goto ag
	}
	aa = dL
	bb = f
ah:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(l == 4) != 0 {
		goto ai
	}
	F = A
aj:
	hZ = m.G1
	if hZ != 0 {
		goto ak
	}
	bf = 0
al:
	h0 = m.G1
	if h0 == 0 {
		goto am
	}
	bg = G
an:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(l == 5) != 0 {
		goto ao
	}
	d7 = bf
ap:
	co = bg
	H = d7
aq:
	iN = m.G1
	if iN == 0 {
		goto ar
	}
	bo = co
as:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(l == 6) != 0 {
		goto at
	}
	eh = aa
au:
	ei = bo
	J = eh
av:
	jz = m.G1
	if jz == 0 {
		goto aw
	}
	as = ei
	bw = g
	K = h
	L = Z
ax:
	jC = m.G1
	if jC|bw != 0 {
		goto ay
	}
	R = d >> 1
az:
	jG = m.G1
	if jG != 0 {
		goto aA
	}
	S = c + 12
aB:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(l == 8) != 0 {
		goto aC
	}
	bx = as
aD:
	jK = m.G1
	if jK == 0 {
		goto aE
	}
	by = bx
aF:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(l == 9) != 0 {
		goto aG
	}
	bz = by
aH:
	jO = m.G1
	if jO == 0 {
		goto aI
	}
	at = bz
	au = J
	av = H
	aw = S
	ax = K
	ay = R
	az = j
	aA = F
	aB = L
	aC = k
d:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(l == 10) != 0 {
		goto aJ
	}
aK:
	jR = m.G1
	if jR == 0 {
		goto aL
	}
	ab = at
	aD = au
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
	aJ = aA
	aK = aB
	aL = aC
e:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(l == 11) != 0 {
		goto aM
	}
aN:
	ks = m.G1
	if ks == 0 {
		goto aO
	}
	aN = ab
	ac = aD
	aO = aE
	aP = aF
	aQ = aG
	aR = aH
	aS = aI
	aT = aJ
	aU = aK
	aV = aL
f:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(l == 12) != 0 {
		goto aP
	}
aQ:
	k3 = m.G1
	if k3 == 0 {
		goto aR
	}
	aX = aN
	aY = ac
	ad = aO
	aZ = aP
	a0 = aQ
	a1 = aR
	a2 = aS
	a3 = aT
	a4 = aU
	a5 = aV
g:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(l == 13) != 0 {
		goto aS
	}
aT:
	lE = m.G1
	if lE == 0 {
		goto aU
	}
	cK = aX
	cL = aY
	cM = ad
	cN = aZ
	cO = a0
	cP = a1
	cQ = a2
	cR = a3
	cS = a4
	cT = a5
aV:
	lF = m.G1
	if lF == 0 {
		goto aW
	}
	bD = e
aX:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(l == 14) != 0 {
		goto aY
	}
aZ:
	lJ = m.G1
	if lJ == 0 {
		goto a0
	}
	eI = bD
	eJ = cK
	eK = cL
	eL = cM
	eM = cN
	eN = cO
	eO = cP
	cU = cQ
	bE = c
	eP = cR
	eQ = cS
	eR = cT
a1:
	lK = m.G1
	if lK == 0 {
		goto a2
	}
	cV = eI
a3:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(l == 15) != 0 {
		goto a4
	}
a5:
	lP = m.G1
	if lP == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 48
	eW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(C)))
	eY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(C)+24))
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	e5 = *(*int32)(unsafe.Add(a, uint32(C)+36))
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+40))
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+44))
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e = eX
	B = e8
	i = eY
	f = eZ
	g = e0
	h = e1
	d = e2
	cW = e3
	cX = e4
	ae = e5
	af = e6
	ag = e7
	goto x
a:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = z
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 4
	lV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = y
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 48
	m.StepsLeft = b
	return 0
y:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	l = ff
	goto z
A:
	fh = m.G0
	a7 = fh - 80
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(a7)+72)) = i
	a8 = base.B2i32(e == 0)
	c = a7
	goto B
C:
	if a8 != 0 {
		at = B
		au = i
		av = f
		aw = g
		ax = h
		ay = d
		az = a8
		aA = ae
		aB = af
		aC = ag
		goto d
	}
	cY = e & 3
	if cY != 0 {
		at = B
		au = i
		av = f
		aw = g
		ax = h
		ay = d
		az = cY
		aA = ae
		aB = af
		aC = ag
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	fj = base.B2i32(cZ&31 != 12)
	if cZ&31 != 12 {
		at = B
		au = i
		av = f
		aw = g
		ax = h
		ay = d
		az = fj
		aA = ae
		aB = af
		aC = ag
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c1 = c0 & -2
	bF = c1
	N = c1
	I = c0
	goto D
E:
	ah = bF
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = base.B2i32(ah == 25643800)
	if ah == 25643800 {
		c4 = ah
		U = c2
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	if bG != 0 {
		ah = bG
		goto a7
	}
	bH = bG
	bI = c2
	goto F
G:
	m.StepsLeft = b - 1
	Fn5019(m, N, 25643800)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		n = e
		o = B
		p = i
		q = f
		r = g
		s = h
		t = d
		u = bH
		v = c
		w = N
		x = I
		y = bI
		z = 0
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c5 = e + 20
	if I&1 == 0 {
		goto a8
	}
	ai = c5
a9:
	if B == 0 {
		ab = B
		aD = i
		aE = f
		aF = g
		aG = h
		aH = d
		aI = ai
		aJ = N
		aK = I
		aL = U
		goto e
	}
	if B&3 != 0 {
		ab = B
		aD = i
		aE = f
		aF = g
		aG = h
		aH = d
		aI = ai
		aJ = N
		aK = I
		aL = U
		goto e
	}
	fq = *(*int32)(unsafe.Add(a, uint32(B)))
	if fq&31 != 5 {
		ab = B
		aD = i
		aE = f
		aF = g
		aG = h
		aH = d
		aI = ai
		aJ = N
		aK = I
		aL = U
		goto e
	}
	fr = *(*int32)(unsafe.Add(a, _consts[2]))
	j = ai
	A = fr
	goto L
a8:
	fp = *(*int32)(unsafe.Add(a, uint32(c5)))
	ai = fp
	goto a9
M:
	c6 = 0
	ft = m.G1
	if ft == 2 {
		goto ba
	}
	V = B
	bK = A
	bL = c6
bb:
	fB = m.G1
	if fB == 2 {
		goto bc
	}
	bM = c6
bd:
	fI = m.G1
	fJ = m.G1
	if fJ != 0 {
		goto be
	}
	fK = *(*int32)(unsafe.Add(a, uint32(V)))
	c7 = 127
	c8 = int32(uint32(fK)>>22) & c7
	bN = c8
	c9 = base.B2i32(c8 != c7)
bf:
	if c9 != 0 {
		goto bg
	}
	da = 1
bh:
	bO = 0
	fL = m.G1
	if base.B2i32(fL == bO)|base.B2i32(bM == bO) != 0 {
		goto bi
	}
	db = bO
bj:
	if db != 0 {
		goto bk
	}
	bP = bN
bl:
	fO = m.G1
	if fO == 0 {
		goto bm
	}
	bQ = bP
bn:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(bM == 1) != 0 {
		goto bo
	}
	dd = V
bp:
	fT = m.G1
	if fT == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dh = 1
	f3 = m.G1
	if f3 == dh {
		n = e
		o = B
		p = i
		q = f
		r = g
		s = h
		t = d
		u = j
		v = c
		w = A
		x = I
		y = U
		z = dh
		goto a
	}
	bS = dg
	goto N
ba:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 12
	fx = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fz = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	V = fy
	bK = fA
	bL = fz
	goto bb
i:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = df
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = V
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = de
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	dg = 0
	goto h
bc:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	bM = fH
	goto bd
be:
	bN = bL
	c9 = bL
	goto bf
bg:
	da = fI
	goto bh
bi:
	db = da
	goto bj
bk:
	m.StepsLeft = b - 1
	fM = Fn4504(m, V)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		de = bN
		df = 0
		goto i
	}
	bP = fM
	goto bl
bm:
	m.StepsLeft = b - 1
	fP = Fn4511(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = fP
	goto bn
bo:
	m.StepsLeft = b - 1
	fR = Fn9448(m, V, bQ, bK, 0, 2)
	a = m.M
	b = m.StepsLeft
	dc = 1
	fS = m.G1
	if fS == dc {
		de = bQ
		df = dc
		goto i
	}
	dd = fR
	goto bp
bq:
	dg = dd
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bS
	di = 1
	aj = di
	E = di
	k = base.B2i32(i == 2)
	goto P
Q:
	if k != 0 {
		G = aj
		goto W
	}
	if i == 0 {
		aN = aj
		ac = i
		aO = f
		aP = g
		aQ = h
		aR = d
		aS = j
		aT = A
		aU = E
		aV = k
		goto f
	}
	if i&3 != 0 {
		aN = aj
		ac = i
		aO = f
		aP = g
		aQ = h
		aR = d
		aS = j
		aT = A
		aU = E
		aV = k
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	dk = base.B2i32(dj&31 != 5)
	if dj&31 != 5 {
		aN = dk
		ac = i
		aO = f
		aP = g
		aQ = h
		aR = d
		aS = j
		aT = A
		aU = E
		aV = k
		goto f
	}
	bT = dk
	goto R
S:
	dl = 0
	f7 = m.G1
	if f7 == 2 {
		goto br
	}
	W = i
	bV = A
	bW = dl
bs:
	gf = m.G1
	if gf == 2 {
		goto bt
	}
	bX = dl
bu:
	gm = m.G1
	gn = m.G1
	if gn != 0 {
		goto bv
	}
	gp = *(*int32)(unsafe.Add(a, uint32(W)))
	dm = 127
	dn = int32(uint32(gp)>>22) & dm
	bY = dn
	do = base.B2i32(dn != dm)
bw:
	if do != 0 {
		goto bx
	}
	dp = 1
by:
	bZ = 0
	gq = m.G1
	if base.B2i32(gq == bZ)|base.B2i32(bX == bZ) != 0 {
		goto bz
	}
	dq = bZ
bA:
	if dq != 0 {
		goto bB
	}
	b0 = bY
bC:
	gt = m.G1
	if gt == 0 {
		goto bD
	}
	b1 = b0
bE:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(bX == 1) != 0 {
		goto bF
	}
	ds = W
bG:
	gy = m.G1
	if gy == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gI = m.G1
	if gI == 1 {
		n = e
		o = bT
		p = i
		q = f
		r = g
		s = h
		t = d
		u = j
		v = c
		w = A
		x = E
		y = k
		z = 2
		goto a
	}
	a9 = dv
	goto T
br:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 12
	gb = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(bU)))
	gd = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	W = gc
	bV = ge
	bW = gd
	goto bs
k:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = du
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = W
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = dt
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 12
	dv = 0
	goto j
bt:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	bX = gl
	goto bu
bv:
	bY = bW
	do = bW
	goto bw
bx:
	dp = gm
	goto by
bz:
	dq = dp
	goto bA
bB:
	m.StepsLeft = b - 1
	gr = Fn4504(m, W)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		dt = bY
		du = 0
		goto k
	}
	b0 = gr
	goto bC
bD:
	m.StepsLeft = b - 1
	gu = Fn4511(m, b0)
	a = m.M
	b = m.StepsLeft
	b1 = gu
	goto bE
bF:
	m.StepsLeft = b - 1
	gw = Fn9448(m, W, b1, bV, 0, 2)
	a = m.M
	b = m.StepsLeft
	dr = 1
	gx = m.G1
	if gx == dr {
		dt = b1
		du = dr
		goto k
	}
	ds = gw
	goto bG
bH:
	dv = ds
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a9
	dw = base.B2i32(a9 == 2)
	goto V
X:
	X = i
	goto Y
Z:
	if X != 0 {
		dL = X
		Z = E
		goto af
	}
	if f == 0 {
		aX = G
		aY = X
		ad = f
		aZ = g
		a0 = h
		a1 = d
		a2 = j
		a3 = A
		a4 = E
		a5 = k
		goto g
	}
	if f&3 != 0 {
		aX = G
		aY = X
		ad = f
		aZ = g
		a0 = h
		a1 = d
		a2 = j
		a3 = A
		a4 = E
		a5 = k
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	dy = base.B2i32(dx&31 != 5)
	if dx&31 != 5 {
		aX = G
		aY = dy
		ad = f
		aZ = g
		a0 = h
		a1 = d
		a2 = j
		a3 = A
		a4 = E
		a5 = k
		goto g
	}
	b3 = dy
	goto aa
ab:
	dz = 0
	gN = m.G1
	if gN == 2 {
		goto bI
	}
	Y = f
	b5 = A
	b6 = dz
bJ:
	gV = m.G1
	if gV == 2 {
		goto bK
	}
	b7 = dz
bL:
	g2 = m.G1
	g3 = m.G1
	if g3 != 0 {
		goto bM
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dA = 127
	dB = int32(uint32(g4)>>22) & dA
	b8 = dB
	dC = base.B2i32(dB != dA)
bN:
	if dC != 0 {
		goto bO
	}
	dD = 1
bP:
	b9 = 0
	g5 = m.G1
	if base.B2i32(g5 == b9)|base.B2i32(b7 == b9) != 0 {
		goto bQ
	}
	dE = b9
bR:
	if dE != 0 {
		goto bS
	}
	ca = b8
bT:
	g8 = m.G1
	if g8 == 0 {
		goto bU
	}
	cb = ca
bV:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(b7 == 1) != 0 {
		goto bW
	}
	dG = Y
bX:
	hd = m.G1
	if hd == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hn = m.G1
	if hn == 1 {
		n = e
		o = G
		p = b3
		q = f
		r = g
		s = h
		t = d
		u = j
		v = c
		w = A
		x = E
		y = k
		z = 3
		goto a
	}
	ba = dJ
	goto ac
bI:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 12
	gR = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(b4)))
	gT = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	Y = gS
	b5 = gU
	b6 = gT
	goto bJ
m:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = dI
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = Y
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = dH
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 12
	dJ = 0
	goto l
bK:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	b7 = g1
	goto bL
bM:
	b8 = b6
	dC = b6
	goto bN
bO:
	dD = g2
	goto bP
bQ:
	dE = dD
	goto bR
bS:
	m.StepsLeft = b - 1
	g6 = Fn4504(m, Y)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		dH = b8
		dI = 0
		goto m
	}
	ca = g6
	goto bT
bU:
	m.StepsLeft = b - 1
	g9 = Fn4511(m, ca)
	a = m.M
	b = m.StepsLeft
	cb = g9
	goto bV
bW:
	m.StepsLeft = b - 1
	hb = Fn9448(m, Y, cb, b5, 0, 2)
	a = m.M
	b = m.StepsLeft
	dF = 1
	hc = m.G1
	if hc == dF {
		dH = cb
		dI = dF
		goto m
	}
	dG = hb
	goto bX
bY:
	dJ = dG
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ba
	dK = base.B2i32(ba == 2)
	goto ae
ag:
	aa = 0
	bb = c + 76
	goto ah
ai:
	cd = 0
	hr = m.G1
	if hr == 2 {
		goto bZ
	}
	bc = bb
	dM = cd
	dN = cd
b0:
	hz = m.G1
	if hz == 2 {
		goto b1
	}
	dO = cd
b2:
	hG = m.G1
	if hG == 0 {
		goto b3
	}
	bd = dM
	O = dN
b4:
	hH = m.G1
	if hH == 0 {
		goto b5
	}
	ch = bd
b6:
	hI = m.G1
	dR = 0
	if base.B2i32(hI == dR)|base.B2i32(dO == dR) != 0 {
		goto b7
	}
	be = O
b8:
	hL = m.G1
	if hL == 0 {
		goto b9
	}
	dS = ch
ca:
	dT = dS
	dU = be
cb:
	hN = m.G1
	if hN == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hY = m.G1
	if hY == 1 {
		n = e
		o = G
		p = aa
		q = bb
		r = g
		s = h
		t = d
		u = j
		v = c
		w = A
		x = Z
		y = k
		z = 4
		goto a
	}
	F = dX
	goto aj
bZ:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 12
	hv = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = *(*int32)(unsafe.Add(a, uint32(ce)))
	hx = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	bc = hw
	dM = hy
	dN = hx
	goto b0
cd:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 0
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bc
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ch
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 12
	dX = 0
	goto n
b1:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	dO = hF
	goto b2
b3:
	dP = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = base.B2i32(dP == 0)
	O = dP
	goto b4
b5:
	if bd != 0 {
		cg = bd
		goto o
	}
	dQ = O & 3
	if dQ != 0 {
		cg = dQ
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(O)))
	if cf&31 == 5 {
		dT = cf
		dU = O
		goto cb
	}
	cg = cf
o:
	ch = cg
	goto b6
b7:
	m.StepsLeft = b - 1
	hJ = Fn7561(m, O, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto cd
	}
	be = hJ
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(bc))) = be
	hM = *(*int32)(unsafe.Add(a, uint32(be)))
	dS = hM
	goto ca
cc:
	dV = dU + 16
	if dT&8192 != 0 {
		goto ce
	}
	dW = dV
cf:
	dX = dW
	goto n
ce:
	hO = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = hO
	goto cf
ak:
	bf = bb
	goto al
am:
	if G != 0 {
		co = G
		H = bf
		goto aq
	}
	bg = c + 72
	goto an
ao:
	bh = 0
	h2 = m.G1
	if h2 == 2 {
		goto cg
	}
	ak = bg
	dY = bh
	dZ = bh
ch:
	ia = m.G1
	if ia == 2 {
		goto ci
	}
	al = bh
cj:
	ii = m.G1
	if ii == 0 {
		goto ck
	}
	P = dY
	d2 = bh
	am = dZ
cl:
	ik = m.G1
	if ik == 0 {
		goto cm
	}
cn:
	im = m.G1
	d3 = 0
	if base.B2i32(im == d3)|base.B2i32(al == d3) != 0 {
		goto co
	}
	ck = P
cp:
	ip = m.G1
	if ip == 0 {
		goto cq
	}
cr:
	bi = ck
cs:
	iq = m.G1
	if iq != 0 {
		goto ct
	}
	an = am + 12
cu:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(al == 1) != 0 {
		goto cv
	}
	bj = bi
cw:
	iu = m.G1
	if iu == 0 {
		goto cx
	}
	bk = bj
cy:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(al == 2) != 0 {
		goto cz
	}
cA:
	iy = m.G1
	if iy == 0 {
		goto cB
	}
	cl = bk
cC:
	iz = m.G1
	if iz == 0 {
		goto cD
	}
	cm = cl
cE:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(al == 3) != 0 {
		goto cF
	}
cG:
	iC = m.G1
	if iC == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iM = m.G1
	if iM == 1 {
		n = e
		o = bg
		p = aa
		q = bf
		r = g
		s = h
		t = d
		u = j
		v = c
		w = F
		x = Z
		y = k
		z = 5
		goto a
	}
	d7 = d6
	goto ap
cg:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 12
	h6 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	h8 = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	ak = h7
	dY = h8
	dZ = h9
	goto ch
b:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = bn
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = bl
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = am
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 12
	d6 = 0
	goto p
ci:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	al = ih
	goto cj
ck:
	ij = m.G0
	d0 = ij - 16
	m.G0 = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	P = d1
	d2 = base.B2i32(d1 == 0)
	am = d0
	goto cl
cm:
	if d2 != 0 {
		goto q
	}
	if P&3 != 0 {
		goto q
	}
	il = *(*int32)(unsafe.Add(a, uint32(P)))
	if il&31 == 5 {
		bi = P
		goto cs
	}
q:
	goto cn
co:
	m.StepsLeft = b - 1
	in = Fn7561(m, P, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		bl = ak
		bm = P
		bn = 0
		goto b
	}
	ck = in
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ck
	goto cr
ct:
	an = ak
	goto cu
cv:
	m.StepsLeft = b - 1
	is = Fn9516(m, bi, an)
	a = m.M
	b = m.StepsLeft
	d4 = 1
	it = m.G1
	if it == d4 {
		bl = an
		bm = bi
		bn = d4
		goto b
	}
	bj = is
	goto cw
cx:
	if bj != 0 {
		cl = bj
		goto cC
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[0]))
	iv = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if iv != 0 {
		cm = d5
		goto cE
	}
	bk = d5
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn4979(m, bk, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		bl = an
		bm = bk
		bn = 2
		goto b
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	m.G0 = am + 16
	d6 = cl
	goto p
cF:
	m.StepsLeft = b - 1
	Fn4979(m, cm, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		bl = an
		bm = cm
		bn = 3
		goto b
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if Z != 0 {
		ei = co
		J = aa
		goto av
	}
	bo = c + 68
	goto as
at:
	bp = 0
	iP = m.G1
	if iP == 2 {
		goto cI
	}
	ao = bo
	d8 = bp
	d9 = bp
cJ:
	iX = m.G1
	if iX == 2 {
		goto cK
	}
	ap = bp
cL:
	i4 = m.G1
	if i4 == 0 {
		goto cM
	}
	Q = d8
	ec = bp
	aq = d9
cN:
	i6 = m.G1
	if i6 == 0 {
		goto cO
	}
cP:
	i8 = m.G1
	ed = 0
	if base.B2i32(i8 == ed)|base.B2i32(ap == ed) != 0 {
		goto cQ
	}
	cq = Q
cR:
	jb = m.G1
	if jb == 0 {
		goto cS
	}
cT:
	bq = cq
cU:
	jc = m.G1
	if jc != 0 {
		goto cV
	}
	ar = aq + 12
cW:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(ap == 1) != 0 {
		goto cX
	}
	br = bq
cY:
	jg = m.G1
	if jg == 0 {
		goto cZ
	}
	bs = br
c0:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(ap == 2) != 0 {
		goto c1
	}
c2:
	jk = m.G1
	if jk == 0 {
		goto c3
	}
	cr = bs
c4:
	jl = m.G1
	if jl == 0 {
		goto c5
	}
	cs = cr
c6:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(ap == 3) != 0 {
		goto c7
	}
c8:
	jo = m.G1
	if jo == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jy = m.G1
	if jy == 1 {
		n = e
		o = bo
		p = aa
		q = H
		r = g
		s = h
		t = d
		u = j
		v = c
		w = F
		x = Z
		y = k
		z = 6
		goto a
	}
	eh = eg
	goto au
cI:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 12
	iT = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(cp)))
	iV = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	ao = iU
	d8 = iV
	d9 = iW
	goto cJ
c:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = bv
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = bt
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = aq
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 12
	eg = 0
	goto r
cK:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	ap = i3
	goto cL
cM:
	i5 = m.G0
	ea = i5 - 16
	m.G0 = ea
	eb = *(*int32)(unsafe.Add(a, uint32(ao)))
	Q = eb
	ec = base.B2i32(eb == 0)
	aq = ea
	goto cN
cO:
	if ec != 0 {
		goto s
	}
	if Q&3 != 0 {
		goto s
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if i7&31 == 5 {
		bq = Q
		goto cU
	}
s:
	goto cP
cQ:
	m.StepsLeft = b - 1
	i9 = Fn7561(m, Q, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		bt = ao
		bu = Q
		bv = 0
		goto c
	}
	cq = i9
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(ao))) = cq
	goto cT
cV:
	ar = ao
	goto cW
cX:
	m.StepsLeft = b - 1
	je = Fn9516(m, bq, ar)
	a = m.M
	b = m.StepsLeft
	ee = 1
	jf = m.G1
	if jf == ee {
		bt = ar
		bu = bq
		bv = ee
		goto c
	}
	br = je
	goto cY
cZ:
	if br != 0 {
		cr = br
		goto c4
	}
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	jh = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if jh != 0 {
		cs = ef
		goto c6
	}
	bs = ef
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn4979(m, bs, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		bt = ar
		bu = bs
		bv = 2
		goto c
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	m.G0 = aq + 16
	eg = cr
	goto r
c7:
	m.StepsLeft = b - 1
	Fn4979(m, cs, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		bt = ar
		bu = cs
		bv = 3
		goto c
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	cu = 0
	jA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+12))
	as = base.B2i32(h != cu)
	bw = base.B2i32(d&1 == cu)
	K = jB
	L = base.B2i32(g != cu)
	goto ax
ay:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(l == 7) != 0 {
		goto da
	}
	ej = d
db:
	R = ej
	goto az
da:
	m.StepsLeft = b - 1
	jE = Fn7346(m, d)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		n = e
		o = as
		p = J
		q = H
		r = bw
		s = K
		t = d
		u = j
		v = c
		w = F
		x = L
		y = k
		z = 7
		goto a
	}
	ej = jE
	goto db
aA:
	S = bw
	goto aB
aC:
	m.StepsLeft = b - 1
	jI = Fn269(m, S, H, J, F, K, L, as, R)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		n = e
		o = as
		p = J
		q = H
		r = S
		s = K
		t = R
		u = j
		v = c
		w = F
		x = L
		y = k
		z = 8
		goto a
	}
	bx = jI
	goto aD
aE:
	if bx == 0 {
		cK = bx
		cL = J
		cM = H
		cN = S
		cO = K
		cP = R
		cQ = j
		cR = F
		cS = L
		cT = k
		goto aV
	}
	by = c + 12
	goto aF
aG:
	m.StepsLeft = b - 1
	jM = Fn744(m, j, by)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		n = e
		o = by
		p = J
		q = H
		r = S
		s = K
		t = R
		u = j
		v = c
		w = F
		x = L
		y = k
		z = 9
		goto a
	}
	bz = jM
	goto aH
aI:
	if bz == 0 {
		eI = e
		eJ = bz
		eK = J
		eL = H
		eM = S
		eN = K
		eO = R
		cU = j
		bE = c
		eP = F
		eQ = L
		eR = k
		goto a1
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return e
aJ:
	m.StepsLeft = b - 1
	Fn5020(m, e, 25214924)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		n = e
		o = at
		p = au
		q = av
		r = aw
		s = ax
		t = ay
		u = az
		v = c
		w = aA
		x = aB
		y = aC
		z = 10
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ek = 0
	jT = m.G1
	if jT == 2 {
		goto dc
	}
	aM = ab
	cw = 5
	el = ek
dd:
	j1 = m.G1
	if j1 == 2 {
		goto de
	}
	cx = ek
df:
	j8 = m.G1
	j9 = m.G1
	if j9 != 0 {
		goto dg
	}
	bA = base.B2i32(aM != 10)
dh:
	if bA != 0 {
		goto di
	}
	em = 1
dj:
	if em != 0 {
		goto dk
	}
dl:
	kd = m.G1
	if kd == 0 {
		goto dm
	}
	cy = bA
dn:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(cx == 1) != 0 {
		goto do
	}
dp:
	kh = m.G1
	if kh == 0 {
		goto dq
	}
dr:
	kr = m.G1
	if kr == 1 {
		n = e
		o = ab
		p = aD
		q = aE
		r = aF
		s = aG
		t = aH
		u = aI
		v = c
		w = aJ
		x = aK
		y = aL
		z = 11
		goto a
	}
	goto aN
dc:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 12
	jX = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(cv)))
	jZ = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	aM = jY
	cw = jZ
	el = j0
	goto dd
t:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = er
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aM
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = eq
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 12
	goto dr
de:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	cx = j7
	goto df
dg:
	bA = el
	goto dh
di:
	em = j8
	goto dj
dk:
	ka = m.G1
	en = 0
	if base.B2i32(ka == en)|base.B2i32(cx == en) != 0 {
		goto ds
	}
dt:
	kc = m.G1
	if kc == 0 {
		goto du
	}
	goto dl
ds:
	eo = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, eo)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		eq = bA
		er = eo
		goto t
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	m.StepsLeft = b - 1
	ke = Fn5023(m, aM)
	a = m.M
	b = m.StepsLeft
	cy = ke
	goto dn
do:
	m.StepsLeft = b - 1
	Fn5022(m, aM, cy, cw)
	a = m.M
	b = m.StepsLeft
	ep = 1
	kg = m.G1
	if kg == ep {
		eq = cy
		er = ep
		goto t
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	es = 0
	ku = m.G1
	if ku == 2 {
		goto dv
	}
	aW = ac
	cB = 5
	et = es
dw:
	kC = m.G1
	if kC == 2 {
		goto dx
	}
	cC = es
dy:
	kJ = m.G1
	kK = m.G1
	if kK != 0 {
		goto dz
	}
	bB = base.B2i32(aW != 10)
dA:
	if bB != 0 {
		goto dB
	}
	eu = 1
dC:
	if eu != 0 {
		goto dD
	}
dE:
	kO = m.G1
	if kO == 0 {
		goto dF
	}
	cD = bB
dG:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(cC == 1) != 0 {
		goto dH
	}
dI:
	kS = m.G1
	if kS == 0 {
		goto dJ
	}
dK:
	k2 = m.G1
	if k2 == 1 {
		n = e
		o = aN
		p = ac
		q = aO
		r = aP
		s = aQ
		t = aR
		u = aS
		v = c
		w = aT
		x = aU
		y = aV
		z = 12
		goto a
	}
	goto aQ
dv:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 12
	ky = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(cA)))
	kA = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	aW = kz
	cB = kA
	et = kB
	goto dw
u:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = ez
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aW
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = ey
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 12
	goto dK
dx:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	cC = kI
	goto dy
dz:
	bB = et
	goto dA
dB:
	eu = kJ
	goto dC
dD:
	kL = m.G1
	ev = 0
	if base.B2i32(kL == ev)|base.B2i32(cC == ev) != 0 {
		goto dL
	}
dM:
	kN = m.G1
	if kN == 0 {
		goto dN
	}
	goto dE
dL:
	ew = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, ew)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		ey = bB
		ez = ew
		goto u
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.StepsLeft = b - 1
	kP = Fn5023(m, aW)
	a = m.M
	b = m.StepsLeft
	cD = kP
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn5022(m, aW, cD, cB)
	a = m.M
	b = m.StepsLeft
	ex = 1
	kR = m.G1
	if kR == ex {
		ey = cD
		ez = ex
		goto u
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	eA = 0
	k5 = m.G1
	if k5 == 2 {
		goto dO
	}
	a6 = ad
	cG = 5
	eB = eA
dP:
	ld = m.G1
	if ld == 2 {
		goto dQ
	}
	cH = eA
dR:
	lk = m.G1
	ll = m.G1
	if ll != 0 {
		goto dS
	}
	bC = base.B2i32(a6 != 10)
dT:
	if bC != 0 {
		goto dU
	}
	eC = 1
dV:
	if eC != 0 {
		goto dW
	}
dX:
	lp = m.G1
	if lp == 0 {
		goto dY
	}
	cI = bC
dZ:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(cH == 1) != 0 {
		goto d0
	}
d1:
	lt = m.G1
	if lt == 0 {
		goto d2
	}
d3:
	lD = m.G1
	if lD == 1 {
		n = e
		o = aX
		p = aY
		q = ad
		r = aZ
		s = a0
		t = a1
		u = a2
		v = c
		w = a3
		x = a4
		y = a5
		z = 13
		goto a
	}
	goto aT
dO:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 12
	k9 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = *(*int32)(unsafe.Add(a, uint32(cF)))
	lb = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	a6 = la
	cG = lb
	eB = lc
	goto dP
v:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = eH
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a6
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = eG
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 12
	goto d3
dQ:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 4
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	cH = lj
	goto dR
dS:
	bC = eB
	goto dT
dU:
	eC = lk
	goto dV
dW:
	lm = m.G1
	eD = 0
	if base.B2i32(lm == eD)|base.B2i32(cH == eD) != 0 {
		goto d4
	}
d5:
	lo = m.G1
	if lo == 0 {
		goto d6
	}
	goto dX
d4:
	eE = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, eE)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		eG = bC
		eH = eE
		goto v
	}
	goto d5
d6:
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	m.StepsLeft = b - 1
	lq = Fn5023(m, a6)
	a = m.M
	b = m.StepsLeft
	cI = lq
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn5022(m, a6, cI, cG)
	a = m.M
	b = m.StepsLeft
	eF = 1
	ls = m.G1
	if ls == eF {
		eG = cI
		eH = eF
		goto v
	}
	goto d1
d2:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	lG = *(*int32)(unsafe.Add(a, _consts[3]))
	bD = lG
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4979(m, bD, 25178353, 0)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		n = bD
		o = cK
		p = cL
		q = cM
		r = cN
		s = cO
		t = cP
		u = cQ
		v = c
		w = cR
		x = cS
		y = cT
		z = 14
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	lL = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	*(*int32)(unsafe.Add(a, uint32(bE))) = lL
	lM = *(*int32)(unsafe.Add(a, _consts[3]))
	cV = lM
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4979(m, cV, 25208518, bE)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		n = cV
		o = eJ
		p = eK
		q = eL
		r = eM
		s = eN
		t = eO
		u = cU
		v = bE
		w = eP
		x = eQ
		y = eR
		z = 15
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1083(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, cg, ch, ci, cj, ck, f, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var b, aq, a9, ba, bb, bc, bd, be, bf, cu, cv, cw, cx, cy, cz, cA int32
	var g, cB, cC, bg, bh, ar, e, j, cD, as, cE, at, bi, bj, cF, cG int32
	var v, bk, bl, c, bm, w, cH, cI, cJ, cK, x, s, y, cL, bn, bo int32
	var cM, bp, cN, cO, bq, au, av, aw, cP, k, P, z, ax, cQ, br, bs int32
	var cR, cS, cT, cU, cV, Q, cW, cX, cY, cZ, R, ay, az, bt, c0, c1 int32
	var c2, c3, c4, c5, c6, bu, c7, c8, aA, c9, bv, da, db, bw, dc, dd int32
	var de, df, dg, dh, di, S, dj, dk, dl, bx, dm, aB, dn, do, T, A int32
	var dp, aC, dq, dr, by, ds, dt, du, bz, bA, U, aD, aE, dv, bB, bC int32
	var dw, bD, dx, dy, bE, aF, aG, aH, dz, t, V, B, aI, dA, bF, dB int32
	var dC, dD, dE, dF, W, dG, dH, dI, dJ, X, aJ, aK, bG, dK, dL, dM int32
	var dN, dO, dP, dQ, bH, dR, dS, aL, dT, bI, dU, dV, bJ, dW, dX, dY int32
	var dZ, d0, d1, d2, Y, d3, d4, d5, bK, d6, aM, d7, d8, Z, C, d9 int32
	var bL, ea, eb, bM, ec, ed, aN, bN, aa, aO, aP, ee, bO, bP, ef, bQ int32
	var eg, eh, bR, aQ, aR, aS, ei, u, ab, E, aT, ej, bS, ek, el, em int32
	var en, eo, ac, ep, eq, er, es, ad, aU, aV, bT, et, eu, ev, ew, ex int32
	var ey, ez, bU, eA, eB, aW, eC, bV, eD, eE, bW, eF, eG, eH, eI, eJ int32
	var eK, eL, ae, eM, eN, eO, bX, eP, aX, eQ, eR, af, F, eS, bY, eT int32
	var eU, bZ, eV, eW, eX, b0, b1, G, ag, H, ah, eY, b2, ai, aY, aZ int32
	var eZ, b3, a0, e0, b4, e1, e2, b5, a1, a2, a3, a4, e3, D, aj, a5 int32
	var I, ak, e4, b6, e5, e6, e7, e8, e9, al, fa, fb, fc, fd, am, a6 int32
	var a7, b7, fe, ff, fg, fh, fi, fj, fk, b8, fl, fm, a8, fn, b9, fo int32
	var fp, ca, fq, fr, fs, ft, fu, fv, fw, an, fx, fy, fz, cb, fA, ao int32
	var fB, fC, ap, fD, cc, fE, fF, cd, fG, fH, fI, J, K, L, N, O int32
	var fJ, ce, fK, fL, fM, fN, cf, fO, fP, l, n, o, p, q, r, fQ int32
	var fR, fS, fT, fU, fV, h, fW, fX, fY int32
	i = 0
	cg = m.G1
	if cg == 2 {
		goto n
	}
	b = l0
	aq = l1
	a9 = i
	ba = i
	bb = i
	bc = i
	bd = i
	be = i
	bf = i
o:
	cu = m.G1
	if cu == 2 {
		goto p
	}
	g = i
q:
	cB = m.G1
	if cB == 0 {
		goto r
	}
	ar = a9
	e = bd
	j = be
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	at = aq
	bi = ar
	bj = ba
u:
	cF = m.G1
	if cF == 0 {
		goto v
	}
	v = bf
w:
	bk = at
	bl = bi
	c = bj
	bm = bb
	w = bc
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cH = m.G1
	if cH == 0 {
		goto y
	}
	x = bk
	s = bl
	y = bm
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
	k = x
	P = s
	z = y
	ax = w
B:
	cQ = m.G1
	br = 0
	if base.B2i32(cQ == br)|base.B2i32(g == br) != 0 {
		goto C
	}
	aB = P
D:
	dn = m.G1
	if dn == 0 {
		goto E
	}
	T = aB
	A = ax
F:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	by = T
H:
	ds = m.G1
	if ds == 0 {
		goto I
	}
	bA = k
	U = by
	aD = z
	aE = A
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	t = bA
	V = U
	B = aD
	aI = aE
L:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	aM = V
N:
	d7 = m.G1
	if d7 == 0 {
		goto O
	}
	Z = aM
	C = aI
P:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	bM = Z
R:
	ec = m.G1
	if ec == 0 {
		goto S
	}
	bN = t
	aa = bM
	aO = B
	aP = C
T:
	ee = m.G1
	if ee == 0 {
		goto U
	}
	u = bN
	ab = aa
	E = aO
	aT = aP
V:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	aX = ab
X:
	eQ = m.G1
	if eQ == 0 {
		goto Y
	}
	af = aX
	F = aT
Z:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	bZ = af
ab:
	eV = m.G1
	if eV == 0 {
		goto ac
	}
	b1 = bZ
ad:
	G = u
	ag = b1
	H = E
	ah = F
e:
	eY = m.G1
	if eY == 0 {
		goto ae
	}
	b2 = G
	ai = ag
	aY = H
	aZ = ah
af:
	eZ = m.G1
	if eZ == 0 {
		goto ag
	}
	D = b2
	aj = ai
	a5 = c
	I = aY
	ak = aZ
ah:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	ao = a5
aj:
	fB = m.G1
	if fB == 0 {
		goto ak
	}
	ap = aj
al:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
	cd = ap
an:
	fG = m.G1
	if fG == 0 {
		goto ao
	}
	J = D
	K = cd
	L = ao
	N = I
	O = ak
c:
	fJ = m.G1
	if fJ == 0 {
		goto ap
	}
aq:
	fK = m.G1
	if fK == 0 {
		goto d
	}
ar:
	fL = m.G1
	if fL == 0 {
		goto as
	}
d:
	fO = m.G1
	if fO == 0 {
		goto at
	}
b:
	fP = m.G1
	if fP == 0 {
		goto au
	}
av:
	m.StepsLeft = d
	return
n:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 36
	ck = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = cl
	aq = ct
	a9 = cm
	ba = cn
	bb = co
	bc = cp
	bd = cq
	be = cr
	bf = cs
	goto o
a:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = r
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = v
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 36
	m.StepsLeft = d
	return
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
	bg = cC + -64
	m.G0 = bg
	bh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ar = base.B2i32(bh == 0)
	e = bg
	j = bh
	goto s
t:
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cE = base.B2i32(as == 0)
	if as == 0 {
		goto b
	}
	at = base.B2i32(aq == 0)
	bi = cE
	bj = as
	goto u
v:
	if at != 0 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, _consts[4]))
	v = cG
	goto w
y:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(uint32(cK)>>8)&127 - 14
	s = cJ
	y = cI
	goto z
A:
	switch x {
	case 0:
	case 1:
		bA = x
		U = s
		aD = y
		aE = w
		goto J
	case 2:
		bN = x
		aa = s
		aO = y
		aP = w
		goto T
	default:
		b2 = x
		ai = s
		aY = y
		aZ = w
		goto af
	}
	bn = 0
	if s != y {
		goto aw
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bo != s {
		au = bn
		av = 0
		aw = bo
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp + cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq + bp
	au = cO
	av = cM
	aw = bq
f:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	k = au
	P = cP
	z = av
	ax = aw
	goto B
aw:
	au = bn
	av = 0
	aw = w
	goto f
C:
	bs = 0
	cR = m.G1
	if cR == 2 {
		goto ax
	}
	R = 25245089
	ay = 13
	az = P
	bt = bs
ay:
	c0 = m.G1
	if c0 == 2 {
		goto az
	}
	bu = bs
aA:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	aA = bt
aC:
	c9 = m.G1
	bv = 0
	if base.B2i32(c9 == bv)|base.B2i32(bu == bv) != 0 {
		goto aD
	}
	bw = R
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		l = k
		n = P
		o = c
		p = z
		q = ax
		r = 0
		goto a
	}
	aB = bx
	goto D
ax:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cW
	ay = cX
	az = cY
	bt = cZ
	goto ay
aG:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	bx = 0
	goto g
az:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bu = c6
	goto aA
aB:
	c8 = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = c8
	goto aC
aD:
	m.StepsLeft = d - 1
	da = Fn9412(m, aA, R, ay, az)
	a = m.M
	d = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aG
	}
	bw = da
	goto aE
aF:
	bx = bw
	goto g
E:
	do = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	T = e + 16
	A = do
	goto F
G:
	aC = 1
	m.StepsLeft = d - 1
	dq = Fn10772(m, A, v, aC, T)
	a = m.M
	d = m.StepsLeft
	dr = m.G1
	if dr == aC {
		l = k
		n = T
		o = c
		p = z
		q = A
		r = aC
		goto a
	}
	by = dq
	goto H
I:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	du = dt | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(du)
	bz = base.B2i32(k == 0)
	if k == 0 {
		J = k
		K = bz
		L = c
		N = z
		O = A
		goto c
	}
	G = k
	ag = bz
	H = z
	ah = A
	goto e
K:
	bB = 0
	if U != aD {
		goto aH
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bC != U {
		aF = bB
		aG = 0
		aH = bC
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD + dx
	dy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE + bD
	aF = dy
	aG = dw
	aH = bE
h:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	t = aF
	V = dz
	B = aG
	aI = aH
	goto L
aH:
	aF = bB
	aG = 0
	aH = aE
	goto h
M:
	bF = 0
	dB = m.G1
	if dB == 2 {
		goto aI
	}
	X = 25174254
	aJ = 12
	aK = V
	bG = bF
aJ:
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	bH = bF
aL:
	dR = m.G1
	if dR == 0 {
		goto aM
	}
	aL = bG
aN:
	dT = m.G1
	bI = 0
	if base.B2i32(dT == bI)|base.B2i32(bH == bI) != 0 {
		goto aO
	}
	bJ = X
aP:
	dW = m.G1
	if dW == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d6 = m.G1
	if d6 == 1 {
		l = t
		n = V
		o = c
		p = B
		q = aI
		r = 2
		goto a
	}
	aM = bK
	goto N
aI:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 16
	dF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	dH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = dG
	aJ = dH
	aK = dI
	bG = dJ
	goto aJ
aR:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aL
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bK = 0
	goto i
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bH = dQ
	goto aL
aM:
	dS = *(*int32)(unsafe.Add(a, _consts[5]))
	aL = dS
	goto aN
aO:
	m.StepsLeft = d - 1
	dU = Fn9412(m, aL, X, aJ, aK)
	a = m.M
	d = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aR
	}
	bJ = dU
	goto aP
aQ:
	bK = bJ
	goto i
O:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aM
	Z = e + 32
	C = d8
	goto P
Q:
	bL = 1
	m.StepsLeft = d - 1
	ea = Fn10772(m, C, v, bL, Z)
	a = m.M
	d = m.StepsLeft
	eb = m.G1
	if eb == bL {
		l = t
		n = Z
		o = c
		p = B
		q = C
		r = 3
		goto a
	}
	bM = ea
	goto R
S:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	aN = ed | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(aN)
	if t != 0 {
		G = t
		ag = aN
		H = B
		ah = C
		goto e
	}
	J = t
	K = aN
	L = c
	N = B
	O = C
	goto c
U:
	bO = 0
	if aa != aO {
		goto aS
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bP != aa {
		aQ = bO
		aR = 0
		aS = bP
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bQ + eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bR + bQ
	aQ = eh
	aR = ef
	aS = bR
j:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+156))
	u = aQ
	ab = ei
	E = aR
	aT = aS
	goto V
aS:
	aQ = bO
	aR = 0
	aS = aP
	goto j
W:
	bS = 0
	ek = m.G1
	if ek == 2 {
		goto aT
	}
	ad = 25226571
	aU = 12
	aV = ab
	bT = bS
aU:
	et = m.G1
	if et == 2 {
		goto aV
	}
	bU = bS
aW:
	eA = m.G1
	if eA == 0 {
		goto aX
	}
	aW = bT
aY:
	eC = m.G1
	bV = 0
	if base.B2i32(eC == bV)|base.B2i32(bU == bV) != 0 {
		goto aZ
	}
	bW = ad
a0:
	eF = m.G1
	if eF == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eP = m.G1
	if eP == 1 {
		l = u
		n = ab
		o = c
		p = E
		q = aT
		r = 4
		goto a
	}
	aX = bX
	goto X
aT:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ac)))
	eq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ep
	aU = eq
	aV = er
	bT = es
	goto aU
a2:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aW
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 16
	bX = 0
	goto k
aV:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bU = ez
	goto aW
aX:
	eB = *(*int32)(unsafe.Add(a, _consts[5]))
	aW = eB
	goto aY
aZ:
	m.StepsLeft = d - 1
	eD = Fn9412(m, aW, ad, aU, aV)
	a = m.M
	d = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto a2
	}
	bW = eD
	goto a0
a1:
	bX = bW
	goto k
Y:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aX
	af = e + 48
	F = eR
	goto Z
aa:
	bY = 1
	m.StepsLeft = d - 1
	eT = Fn10772(m, F, v, bY, af)
	a = m.M
	d = m.StepsLeft
	eU = m.G1
	if eU == bY {
		l = u
		n = af
		o = c
		p = E
		q = F
		r = 5
		goto a
	}
	bZ = eT
	goto ab
ac:
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	eX = eW | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(eX)
	b0 = base.B2i32(u == 0)
	if u == 0 {
		J = u
		K = b0
		L = c
		N = E
		O = F
		goto c
	}
	b1 = b0
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	J = G
	K = ag
	L = c
	N = H
	O = ah
	goto c
ag:
	b3 = 0
	if ai != aY {
		goto a3
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a0 != ai {
		a1 = b3
		a2 = c
		a3 = 0
		a4 = a0
		goto l
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4 + e1
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5 + b4
	a1 = e2
	a2 = b5
	a3 = e0
	a4 = a0
l:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	D = a1
	aj = e3
	a5 = a2
	I = a3
	ak = a4
	goto ah
a3:
	a1 = b3
	a2 = c
	a3 = 0
	a4 = aZ
	goto l
ai:
	b6 = 0
	e5 = m.G1
	if e5 == 2 {
		goto a4
	}
	am = 25275051
	a6 = 15
	a7 = aj
	b7 = b6
a5:
	fe = m.G1
	if fe == 2 {
		goto a6
	}
	b8 = b6
a7:
	fl = m.G1
	if fl == 0 {
		goto a8
	}
	a8 = b7
a9:
	fn = m.G1
	b9 = 0
	if base.B2i32(fn == b9)|base.B2i32(b8 == b9) != 0 {
		goto ba
	}
	ca = am
bb:
	fq = m.G1
	if fq == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fA = m.G1
	if fA == 1 {
		l = D
		n = aj
		o = a5
		p = I
		q = ak
		r = 6
		goto a
	}
	ao = cb
	goto aj
a4:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 16
	e9 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(al)))
	fb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = fa
	a6 = fb
	a7 = fc
	b7 = fd
	goto a5
bd:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a8
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	cb = 0
	goto m
a6:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	b8 = fk
	goto a7
a8:
	fm = *(*int32)(unsafe.Add(a, _consts[5]))
	a8 = fm
	goto a9
ba:
	m.StepsLeft = d - 1
	fo = Fn9412(m, a8, am, a6, a7)
	a = m.M
	d = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bd
	}
	ca = fo
	goto bb
bc:
	cb = ca
	goto m
ak:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = fC
	goto al
am:
	cc = 1
	m.StepsLeft = d - 1
	fE = Fn10772(m, ap, v, cc, e)
	a = m.M
	d = m.StepsLeft
	fF = m.G1
	if fF == cc {
		l = D
		n = ap
		o = ao
		p = I
		q = ak
		r = 7
		goto a
	}
	cd = fE
	goto an
ao:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	fI = fH | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(fI)
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	goto d
ap:
	ce = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if ce != 0 {
		bk = J
		bl = K
		c = ce
		bm = N
		w = O
		goto x
	}
	goto aq
as:
	fM = *(*int32)(unsafe.Add(a, uint32(j)+52))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fM < fN {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if cf == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cf
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = j
	goto b
au:
	m.G0 = e - -64
	goto av
}
func Fn1343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dz, dA, dB, dC, dD, z, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, g, x, y, T, b1, b2, L, U, V, W, dO, dP, dQ, dR, dS int32
	var dT, dU, h, dV, dW, b3, N, i, dX, dY, b4, a0, a1, ap, G, aq int32
	var dZ, X, b5, a2, a3, a4, d0, b6, d1, d2, b7, ar, d3, a5, b8, d4 int32
	var a6, d5, b9, Y, Z, c, d6, aa, ca, a7, a8, a9, d7, cb, d8, d9 int32
	var ba, bb, ea, eb, as, at, cc, cd, ce, bc, O, cf, ec, bd, be, ab int32
	var cg, bf, ac, v, e, A, f, B, w, ed, ch, ee, ef, au, eg, bg int32
	var eh, ei, ej, ek, el, av, em, en, eo, ep, bh, aw, ci, cj, eq, er int32
	var es, et, eu, ev, ew, ck, ex, ey, bi, cl, bj, bk, ez, cm, cn, eA int32
	var eB, co, eC, eD, eE, eF, eG, eH, eI, ax, eJ, eK, eL, cp, eM, bl int32
	var eN, cq, cr, ay, eO, bm, eP, eQ, eR, eS, eT, cs, eU, eV, az, ct int32
	var eW, eX, eY, eZ, e0, e1, e2, cu, e3, cv, H, cw, e4, e5, e6, cx int32
	var e7, e8, bn, e9, cy, fa, fb, fc, fd, fe, ff, fg, cz, fh, fi, fj int32
	var cA, fk, cB, fl, fm, aA, fn, cC, fo, fp, fq, fr, fs, cD, ft, fu int32
	var I, cE, fv, fw, fx, fy, fz, fA, fB, cF, fC, fD, bo, fE, fF, bp int32
	var fG, cG, cH, fH, fI, cI, cJ, fJ, fK, fL, fM, fN, fO, fP, cK, fQ int32
	var fR, fS, cL, fT, aB, fU, cM, cN, cO, bq, C, D, fV, aC, fW, fX int32
	var aD, fY, cP, fZ, f0, f1, f2, f3, aE, f4, f5, f6, f7, aF, br, bs int32
	var cQ, f8, f9, ga, gb, gc, gd, ge, cR, gf, gg, gh, bt, bu, gi, cS int32
	var gj, gk, cT, gl, gm, gn, gp, gq, gr, gs, aG, gt, gu, gv, cU, gw int32
	var j, gx, gy, cV, gz, bv, aH, gA, gB, gC, cW, aI, gD, aJ, gE, aK int32
	var gF, gG, gH, gI, gJ, bw, gK, gL, gM, ad, cX, cY, gN, gO, gP, gQ int32
	var gR, gS, gT, ae, gU, gV, cZ, c0, J, c1, af, gW, gX, gY, c2, gZ int32
	var g0, bx, g1, aL, g2, ag, g3, g4, c3, g5, aM, g6, c4, g7, aN, g8 int32
	var g9, ha, by, hb, bz, hc, hd, he, aO, aP, aQ, hf, hg, hh, hi, hj int32
	var hk, bA, hl, hm, hn, c5, ho, c6, hp, hq, aR, hr, c7, hs, ht, hu int32
	var hv, hw, c8, hx, hy, K, c9, hz, hA, hB, hC, hD, hE, hF, da, hG int32
	var hH, bB, hI, hJ, bC, hK, db, dc, hL, hM, dd, de, hN, hO, hP, hQ int32
	var hR, hS, hT, df, hU, hV, hW, dg, hX, bD, hY, P, Q, hZ, dh, h0 int32
	var h1, h2, h3, h4, di, h5, h6, d, dj, h7, h8, h9, ia, ib, ic, id int32
	var aS, ie, ig, dk, bE, ih, dl, ii, ij, R, ik, bF, il, im, dm, bG int32
	var in, io, dn, ip, aT, iq, ir, is, it, do, iu, iv, bH, bI, iw, ix int32
	var iy, iz, iA, iB, dp, iC, iD, iE, iF, iG, bJ, dq, iH, iI, dr, aU int32
	var aV, bK, aW, iJ, aX, iK, iL, iM, iN, ds, bL, iO, dt, bM, iP, iQ int32
	var iR, ah, ai, S, aj, ak, al, am, an, ao, iS, iT, iU, aY, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, iV, iW, iX, iY, iZ, i0, bV, i1, i2, i3 int32
	var aZ, bW, bX, i4, i5, i6, i7, i8, i9, ja, bY, jb, du, jc, jd, bZ int32
	var je, dv, jf, jg, dw, dx, jh, ji, jj, jk, jl, jm, b0, jn, jo, jp int32
	var jq, jr, k, l, n, o, p, q, r, s, t, u, js, jt, ju, jv int32
	var jw, jx, E, jy, jz, jA int32
	var dy int64
	F = 0
	dz = m.G1
	if dz == 2 {
		goto s
	}
	g = l0
	x = l1
	y = l2
	T = F
	b1 = F
	b2 = F
	L = F
	U = F
	V = F
	W = F
t:
	dO = m.G1
	if dO == 2 {
		goto u
	}
	h = F
v:
	dV = m.G1
	if dV == 0 {
		goto w
	}
	N = b1
	i = b2
x:
	dX = m.G1
	if dX == 0 {
		goto y
	}
	a1 = T
	ap = N
	G = U
	aq = V
z:
	dZ = m.G1
	if dZ == 0 {
		goto A
	}
	a3 = a1
	a4 = W
B:
	d0 = m.G1
	b6 = 0
	if base.B2i32(d0 == b6)|base.B2i32(h == b6) != 0 {
		goto C
	}
D:
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	b7 = a3
	ar = a4
F:
	d3 = m.G1
	if d3 == 0 {
		goto G
	}
	b9 = y
	Y = b7
	Z = L
	c = aq
H:
	d6 = m.G1
	if d6 == 0 {
		goto I
	}
	a8 = b9
	a9 = ap
J:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
L:
	d9 = m.G1
	if d9 == 0 {
		goto M
	}
	ba = a8
	bb = a9
N:
	ea = m.G1
	if ea == 0 {
		goto O
	}
	bf = g
	ac = x
	v = ba
	e = Y
	A = bb
	f = Z
	B = G
	w = ar
P:
	ed = m.G1
	if ed == 0 {
		goto Q
	}
	au = bf
R:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 2) != 0 {
		goto S
	}
	bl = au
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	ay = bl
V:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(h == 3) != 0 {
		goto W
	}
	cB = ay
X:
	fl = m.G1
	if fl == 0 {
		goto Y
	}
	aA = cB
Z:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
	aB = v
ab:
	fU = m.G1
	if fU != 0 {
		goto ac
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	cN = e + 8
	cO = 788
ad:
	bq = aA
	C = cN
	D = cO
f:
	fV = m.G1
	if fV != 0 {
		goto ae
	}
	aC = base.B2i32(w == 0)
af:
	fW = m.G1
	if fW == 0 {
		goto ag
	}
	aD = aC
ah:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	j = e
aj:
	gx = m.G1
	if gx == 0 {
		goto ak
	}
	aH = aD
al:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
an:
	gC = m.G1
	if gC == 0 {
		P = aH
		Q = j
		goto b
	}
	cW = aH
	aI = j
ao:
	gD = m.G1
	if gD != 0 {
		goto ap
	}
	aJ = i + 8
aq:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(h == 7) != 0 {
		goto ar
	}
	c6 = aJ
as:
	hp = m.G1
	if hp == 0 {
		goto at
	}
	aR = c6
au:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(h == 8) != 0 {
		goto av
	}
	bD = aR
aw:
	hY = m.G1
	if hY == 0 {
		goto ax
	}
ay:
	P = bD
	Q = aI
b:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(h == 9) != 0 {
		goto az
	}
aA:
	iG = m.G1
	if iG == 0 {
		goto aB
	}
	aU = P
	aV = Q
	bK = A
	aW = B
aC:
	iJ = m.G1
	if iJ == 0 {
		goto aD
	}
	aX = bK
aE:
	iK = m.G1
	if iK|aX != 0 {
		goto aF
	}
	bL = f >> 1
aG:
	iO = m.G1
	if iO != 0 {
		goto aH
	}
	dt = bL - 1
aI:
	bM = dt
aJ:
	iP = m.G1
	if iP == 0 {
		goto aK
	}
	ah = aU
	ai = D
	S = C
	aj = aV
	ak = bM
	al = f
	am = aW
	an = c
	ao = w
d:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(h == 11) != 0 {
		goto aL
	}
aM:
	iU = m.G1
	if iU == 0 {
		goto aN
	}
	aY = ah
	bN = ai
	bO = S
	bP = aj
	bQ = ak
	bR = al
	bS = am
	bT = an
	bU = ao
g:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(h == 12) != 0 {
		goto aO
	}
aP:
	jr = m.G1
	if jr == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 40
	dD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	dF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dM = *(*int32)(unsafe.Add(a, uint32(z)+36))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = dE
	x = dN
	y = dF
	T = dG
	b1 = dH
	b2 = dI
	L = dJ
	U = dK
	V = dL
	W = dM
	goto t
a:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = u
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = t
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 40
	m.StepsLeft = b
	return 0
u:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	h = dU
	goto v
w:
	dW = m.G0
	b3 = dW - 16
	m.G0 = b3
	N = base.B2i32(y == 0)
	i = b3
	goto x
y:
	if N != 0 {
		ah = g
		ai = x
		S = y
		aj = T
		ak = N
		al = L
		am = U
		an = V
		ao = W
		goto d
	}
	if y&3 != 0 {
		ah = g
		ai = x
		S = y
		aj = T
		ak = N
		al = L
		am = U
		an = V
		ao = W
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(y)))
	if dY&31 != 12 {
		ah = g
		ai = x
		S = y
		aj = T
		ak = N
		al = L
		am = U
		an = V
		ao = W
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a0 = b4 & -2
	a1 = a0
	ap = a0
	G = a0
	aq = b4
	goto z
A:
	X = a1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = base.B2i32(X == 25738536)
	if X == 25738536 {
		b7 = X
		ar = b5
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if a2 != 0 {
		X = a2
		goto aR
	}
	a3 = a2
	a4 = b5
	goto B
C:
	m.StepsLeft = b - 1
	Fn5019(m, G, 25738536)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		k = g
		l = x
		n = y
		o = a3
		p = ap
		q = L
		r = G
		s = aq
		t = a4
		u = 0
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a5 = y + 20
	b8 = aq & 1
	if b8 == 0 {
		goto aS
	}
	a6 = a5
aT:
	d5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	b9 = a6
	Y = a5
	Z = b8
	c = d5
	goto H
aS:
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = d4
	goto aT
I:
	aa = ap
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = base.B2i32(aa == 25738536)
	if aa == 25738536 {
		ba = ca
		bb = aa
		goto N
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if a7 != 0 {
		aa = a7
		goto aU
	}
	a8 = ca
	a9 = a7
	goto J
K:
	m.StepsLeft = b - 1
	Fn5019(m, G, 25738536)
	a = m.M
	b = m.StepsLeft
	cb = 1
	d8 = m.G1
	if d8 == cb {
		k = g
		l = x
		n = a8
		o = Y
		p = a9
		q = Z
		r = G
		s = c
		t = ar
		u = cb
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if Z == 0 {
		goto aV
	}
	as = Y
aW:
	if g <= 0 {
		aY = g
		bN = x
		bO = ba
		bP = as
		bQ = bb
		bR = Z
		bS = G
		bT = c
		bU = ar
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = at
	if g != 1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 2
	ce = 1
	bc = ce
	O = ce
aY:
	if uint32(g) <= uint32(O) {
		goto aZ
	}
	cf = O << 2
	ec = *(*int32)(unsafe.Add(a, uint32(cf+x)))
	bd = cf
	be = ec
	ab = O + 1
a0:
	cg = base.B2i32(g != ab)
	if g != ab {
		aY = g
		bN = cg
		bO = at
		bP = as
		bQ = bd
		bR = be
		bS = ab
		bT = c
		bU = bc
		goto g
	}
	bf = base.B2i32(at == 0)
	ac = cg
	v = at
	e = as
	A = bd
	f = be
	B = ab
	w = bc
	goto P
aV:
	eb = *(*int32)(unsafe.Add(a, uint32(Y)))
	as = eb
	goto aW
aX:
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cc
	cd = 2
	bc = base.B2i32(cc == cd)
	O = cd
	goto aY
aZ:
	bd = O
	be = 2
	ab = O
	goto a0
Q:
	if bf != 0 {
		goto h
	}
	if v&3 != 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	ee = base.B2i32(ch&31 != 11)
	if ch&31 == 11 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
		bq = ee
		C = v
		D = 786
		goto f
	}
h:
	ef = *(*int32)(unsafe.Add(a, _consts[6]))
	au = ef
	goto R
S:
	bg = 0
	eh = m.G1
	if eh == 2 {
		goto a1
	}
	bh = v
	aw = au
	ci = bg
	cj = bg
a2:
	eq = m.G1
	if eq == 2 {
		goto a3
	}
	ck = bg
a4:
	ex = m.G1
	if ex == 0 {
		goto a5
	}
	bj = ci
	bk = cj
a6:
	ez = m.G1
	cm = 0
	if base.B2i32(ez == cm)|base.B2i32(ck == cm) != 0 {
		goto a7
	}
	co = aw
a8:
	eC = m.G1
	if eC == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eM = m.G1
	if eM == 1 {
		k = au
		l = ac
		n = v
		o = e
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 2
		goto a
	}
	bl = cp
	goto T
a1:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(av)))
	en = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bh = em
	aw = en
	ci = ep
	cj = eo
	goto a2
ba:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = cn
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bh
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bj
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 16
	cp = 0
	goto i
a3:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ck = ew
	goto a4
a5:
	ey = m.G0
	bi = ey - 16
	m.G0 = bi
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cl
	bj = cl
	bk = bi
	goto a6
a7:
	cn = 0
	m.StepsLeft = b - 1
	eA = Fn10785(m, bj, bh, aw, cn)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto ba
	}
	co = eA
	goto a8
a9:
	m.G0 = bk + 16
	cp = co
	goto i
U:
	cq = 0
	cr = base.B2i32(bl == cq)
	if cr != cq {
		ay = i + 12
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	bq = cr
	C = v
	D = 787
	goto f
W:
	bm = 0
	eP = m.G1
	if eP == 2 {
		goto bb
	}
	az = ay
	ct = bm
bc:
	eW = m.G1
	if eW == 2 {
		goto bd
	}
	cu = bm
be:
	e3 = m.G1
	if e3 == 0 {
		goto bf
	}
	H = ct
	cw = bm
bg:
	e4 = m.G1
	if e4 == 0 {
		goto bh
	}
bi:
	e6 = m.G1
	cx = 0
	if base.B2i32(e6 == cx)|base.B2i32(cu == cx) != 0 {
		goto bj
	}
	bn = H
bk:
	e9 = m.G1
	if e9 == 0 {
		goto bl
	}
bm:
	cy = bn
bn:
	fa = m.G1
	if fa == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fk = m.G1
	if fk == 1 {
		k = ay
		l = ac
		n = v
		o = e
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 3
		goto a
	}
	cB = cA
	goto X
bb:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(cs)))
	eV = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	az = eU
	ct = eV
	goto bc
bp:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = az
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = H
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 8
	cA = 0
	goto j
bd:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cu = e2
	goto be
bf:
	cv = *(*int32)(unsafe.Add(a, uint32(az)))
	H = cv
	cw = base.B2i32(cv == 0)
	goto bg
bh:
	if cw != 0 {
		goto k
	}
	if H&3 != 0 {
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if e5&31 == 5 {
		cy = H
		goto bn
	}
k:
	goto bi
bj:
	m.StepsLeft = b - 1
	e7 = Fn7561(m, H, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bp
	}
	bn = e7
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(az))) = bn
	goto bm
bo:
	cA = cy
	goto j
Y:
	fm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = fm
	goto Z
aa:
	cC = 0
	fo = m.G1
	if fo == 2 {
		goto bq
	}
	I = aA
	cE = cC
br:
	fv = m.G1
	if fv == 2 {
		goto bs
	}
	cF = cC
bt:
	fC = m.G1
	if fC == 0 {
		goto bu
	}
	bo = cE
bv:
	fE = m.G1
	if fE == 0 {
		goto bw
	}
	bp = bo
bx:
	fG = m.G1
	cG = 0
	if base.B2i32(fG == cG)|base.B2i32(cF == cG) != 0 {
		goto by
	}
	cI = I
bz:
	cJ = cI
bA:
	fJ = m.G1
	if fJ == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fT = m.G1
	if fT == 1 {
		k = aA
		l = ac
		n = v
		o = e
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 4
		goto a
	}
	aB = cL
	goto ab
bq:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(cD)))
	fu = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	I = ft
	cE = fu
	goto br
bC:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = I
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = bp
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 8
	cL = 0
	goto l
bs:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cF = fB
	goto bt
bu:
	fD = *(*int32)(unsafe.Add(a, uint32(I)))
	bo = base.B2i32(fD&18432 == 2048)
	goto bv
bw:
	if bo != 0 {
		cJ = I
		goto bA
	}
	m.StepsLeft = b - 1
	fF = Fn7518(m, I)
	a = m.M
	b = m.StepsLeft
	bp = fF
	goto bx
by:
	cH = 1
	m.StepsLeft = b - 1
	fH = Fn9419(m, bp, I, cH)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == cH {
		goto bC
	}
	cI = fH
	goto bz
bB:
	cL = cJ
	goto l
ac:
	cN = aB
	cO = ac
	goto ad
ae:
	aC = bq
	goto af
ag:
	if aC != 0 {
		cW = aC
		aI = e
		goto ao
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aD = fX
	goto ah
ai:
	cP = 0
	fZ = m.G1
	if fZ == 2 {
		goto bD
	}
	aF = 25353296
	br = 8
	bs = aD
	cQ = cP
bE:
	f8 = m.G1
	if f8 == 2 {
		goto bF
	}
	cR = cP
bG:
	gf = m.G1
	if gf == 0 {
		goto bH
	}
	bt = bs
	bu = cQ
bI:
	gi = m.G1
	cS = 0
	if base.B2i32(gi == cS)|base.B2i32(cR == cS) != 0 {
		goto bJ
	}
	cT = aF
bK:
	gl = m.G1
	if gl == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gw = m.G1
	if gw == 1 {
		k = aD
		l = D
		n = C
		o = e
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 5
		goto a
	}
	j = cU
	goto aj
bD:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 16
	f3 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = f4
	br = f5
	bs = f6
	cQ = f7
	goto bE
bM:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bu
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 16
	cU = 0
	goto m
bF:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	cR = ge
	goto bG
bH:
	gg = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	gh = Fn4500(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = gh
	bu = gg
	goto bI
bJ:
	m.StepsLeft = b - 1
	gj = Fn9443(m, bu, aF, br, bt)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		goto bM
	}
	cT = gj
	goto bK
bL:
	cU = cT
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	gy = base.B2i32(j == 0)
	if j == 0 {
		P = gy
		Q = j
		goto b
	}
	cV = j & 3
	if cV != 0 {
		P = cV
		Q = j
		goto b
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bv = gz & 8
	if bv != 0 {
		P = bv
		Q = j
		goto b
	}
	aH = bv
	goto al
am:
	m.StepsLeft = b - 1
	Fn10498(m, j)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		k = aH
		l = D
		n = C
		o = j
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 6
		goto a
	}
	goto an
ap:
	aJ = cW
	goto aq
ar:
	aK = 0
	gF = m.G1
	if gF == 2 {
		goto bN
	}
	ad = aJ
	cX = aK
	cY = aK
bO:
	gN = m.G1
	if gN == 2 {
		goto bP
	}
	ae = aK
bQ:
	gU = m.G1
	if gU == 0 {
		goto bR
	}
	J = cX
	c1 = aK
	af = cY
bS:
	gW = m.G1
	if gW == 0 {
		goto bT
	}
bU:
	gY = m.G1
	c2 = 0
	if base.B2i32(gY == c2)|base.B2i32(ae == c2) != 0 {
		goto bV
	}
	bx = J
bW:
	g1 = m.G1
	if g1 == 0 {
		goto bX
	}
bY:
	aL = bx
bZ:
	g2 = m.G1
	if g2 != 0 {
		goto b0
	}
	ag = af + 12
b1:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(ae == 1) != 0 {
		goto b2
	}
	aM = aL
b3:
	g6 = m.G1
	if g6 == 0 {
		goto b4
	}
	aN = aM
b5:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(ae == 2) != 0 {
		goto b6
	}
b7:
	ha = m.G1
	if ha == 0 {
		goto b8
	}
	by = aN
b9:
	hb = m.G1
	if hb == 0 {
		goto ca
	}
	bz = by
cb:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(ae == 3) != 0 {
		goto cc
	}
cd:
	he = m.G1
	if he == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ho = m.G1
	if ho == 1 {
		k = aJ
		l = D
		n = C
		o = aI
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 7
		goto a
	}
	c6 = c5
	goto as
bN:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 12
	gJ = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(bw)))
	gL = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	ad = gK
	cX = gL
	cY = gM
	goto bO
c:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = aQ
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aO
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = af
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 12
	c5 = 0
	goto n
bP:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	ae = gT
	goto bQ
bR:
	gV = m.G0
	cZ = gV - 16
	m.G0 = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	J = c0
	c1 = base.B2i32(c0 == 0)
	af = cZ
	goto bS
bT:
	if c1 != 0 {
		goto o
	}
	if J&3 != 0 {
		goto o
	}
	gX = *(*int32)(unsafe.Add(a, uint32(J)))
	if gX&31 == 5 {
		aL = J
		goto bZ
	}
o:
	goto bU
bV:
	m.StepsLeft = b - 1
	gZ = Fn7561(m, J, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		aO = ad
		aP = J
		aQ = 0
		goto c
	}
	bx = gZ
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx
	goto bY
b0:
	ag = ad
	goto b1
b2:
	m.StepsLeft = b - 1
	g4 = Fn9516(m, aL, ag)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	g5 = m.G1
	if g5 == c3 {
		aO = ag
		aP = aL
		aQ = c3
		goto c
	}
	aM = g4
	goto b3
b4:
	if aM != 0 {
		by = aM
		goto b9
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	g7 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if g7 != 0 {
		bz = c4
		goto cb
	}
	aN = c4
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn4979(m, aN, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		aO = ag
		aP = aN
		aQ = 2
		goto c
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.G0 = af + 16
	c5 = by
	goto n
cc:
	m.StepsLeft = b - 1
	Fn4979(m, bz, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		aO = ag
		aP = bz
		aQ = 3
		goto c
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	hq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = hq
	goto au
av:
	c7 = 0
	hs = m.G1
	if hs == 2 {
		goto cf
	}
	K = aR
	c9 = c7
cg:
	hz = m.G1
	if hz == 2 {
		goto ch
	}
	da = c7
ci:
	hG = m.G1
	if hG == 0 {
		goto cj
	}
	bB = c9
ck:
	hI = m.G1
	if hI == 0 {
		goto cl
	}
	bC = bB
cm:
	hK = m.G1
	db = 0
	if base.B2i32(hK == db)|base.B2i32(da == db) != 0 {
		goto cn
	}
	dd = K
co:
	de = dd
cp:
	hN = m.G1
	if hN == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hX = m.G1
	if hX == 1 {
		k = aR
		l = D
		n = C
		o = aI
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 8
		goto a
	}
	bD = dg
	goto aw
cf:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 8
	hw = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(c8)))
	hy = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	K = hx
	c9 = hy
	goto cg
cr:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(df))) = K
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = bC
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 8
	dg = 0
	goto p
ch:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	da = hF
	goto ci
cj:
	hH = *(*int32)(unsafe.Add(a, uint32(K)))
	bB = base.B2i32(hH&18432 == 2048)
	goto ck
cl:
	if bB != 0 {
		de = K
		goto cp
	}
	m.StepsLeft = b - 1
	hJ = Fn7518(m, K)
	a = m.M
	b = m.StepsLeft
	bC = hJ
	goto cm
cn:
	dc = 1
	m.StepsLeft = b - 1
	hL = Fn9419(m, bC, K, dc)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == dc {
		goto cr
	}
	dd = hL
	goto co
cq:
	dg = de
	goto p
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bD
	goto ay
az:
	dh = 0
	h0 = m.G1
	if h0 == 2 {
		goto cs
	}
	d = c
	dj = dh
ct:
	h7 = m.G1
	if h7 == 2 {
		goto cu
	}
	aS = dh
cv:
	ie = m.G1
	if ie == 0 {
		goto cw
	}
	bE = dj
cx:
	ih = m.G1
	dl = 0
	if base.B2i32(ih == dl)|base.B2i32(aS == dl) != 0 {
		goto cy
	}
	R = bE
cz:
	ik = m.G1
	if ik == 0 {
		goto cA
	}
	bG = R
cB:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(aS == 1) != 0 {
		goto cC
	}
	aT = bG
cD:
	iq = m.G1
	if iq == 0 {
		goto cE
	}
cF:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(aS == 2) != 0 {
		goto cG
	}
	do = aT
cH:
	iu = m.G1
	if iu == 0 {
		goto cI
	}
q:
	iF = m.G1
	if iF == 1 {
		k = P
		l = D
		n = C
		o = Q
		p = A
		q = f
		r = B
		s = c
		t = w
		u = 9
		goto a
	}
	goto aA
cs:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 8
	h4 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(di)))
	h6 = *(*int32)(unsafe.Add(a, uint32(di)+4))
	d = h5
	dj = h6
	goto ct
e:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = bI
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = d
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = bH
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 8
	goto q
cu:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aS = id
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = -1
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	dk = ig | 32
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(dk)
	bE = dk
	goto cx
cy:
	m.StepsLeft = b - 1
	ii = Fn5715(m, 76)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		bH = bE
		bI = 0
		goto e
	}
	R = ii
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(R))) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = bF
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = bF
	il = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	im = il | 31
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(im)
	dm = d + 248
	m.StepsLeft = b - 1
	Fn9062(m, dm)
	a = m.M
	b = m.StepsLeft
	dy = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d)+268)) = dy
	*(*int64)(unsafe.Add(a, uint32(d)+260)) = dy
	bG = dm
	goto cB
cC:
	m.StepsLeft = b - 1
	io = Fn3908(m)
	a = m.M
	b = m.StepsLeft
	dn = 1
	ip = m.G1
	if ip == dn {
		bH = bG
		bI = dn
		goto e
	}
	aT = io
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = aT
	goto cF
cG:
	m.StepsLeft = b - 1
	is = Fn8284(m)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		bH = aT
		bI = 2
		goto e
	}
	do = is
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = do
	m.StepsLeft = b - 1
	iv = Fn4554(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = iv
	goto q
aB:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dq = bJ + 16
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+1)))
	if iH&32 != 0 {
		goto cJ
	}
	dr = dq
cK:
	aU = dr
	aV = bJ
	bK = 0
	aW = base.B2i32(f == 2)
	goto aC
cJ:
	iI = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = iI
	goto cK
aD:
	if aW != 0 {
		bM = bK
		goto aJ
	}
	aX = base.B2i32(f&1 == 0)
	goto aE
aF:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(h == 10) != 0 {
		goto cL
	}
	ds = aX
cM:
	bL = ds
	goto aG
cL:
	m.StepsLeft = b - 1
	iM = Fn7346(m, f)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		k = aU
		l = D
		n = C
		o = aV
		p = aX
		q = f
		r = aW
		s = c
		t = w
		u = 10
		goto a
	}
	ds = iM
	goto cM
aH:
	dt = bL
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bM
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	iR = iQ & 65471
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(iR)
	m.G0 = i + 16
	m.StepsLeft = b
	return 2
aL:
	m.StepsLeft = b - 1
	Fn5020(m, S, 25217162)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		k = ah
		l = ai
		n = S
		o = aj
		p = ak
		q = al
		r = am
		s = an
		t = ao
		u = 11
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	iW = m.G1
	if iW == 2 {
		goto cN
	}
	aZ = aY
	bW = 1
	bX = 3
cO:
	i4 = m.G1
	if i4 == 2 {
		goto cP
	}
	bY = 0
cQ:
	jb = m.G1
	du = 0
	if base.B2i32(jb == du)|base.B2i32(bY == du) != 0 {
		goto cR
	}
	bZ = aZ
cS:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(bY == 1) != 0 {
		goto cT
	}
cU:
	jg = m.G1
	if jg == 0 {
		goto cV
	}
cW:
	jq = m.G1
	if jq == 1 {
		k = aY
		l = bN
		n = bO
		o = bP
		p = bQ
		q = bR
		r = bS
		s = bT
		t = bU
		u = 12
		goto a
	}
	goto aP
cN:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 12
	i0 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(bV)))
	i2 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	aZ = i1
	bW = i2
	bX = i3
	goto cO
r:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = dx
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = dw
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bX
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 12
	goto cW
cP:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	bY = ja
	goto cQ
cR:
	m.StepsLeft = b - 1
	jc = Fn10738(m, aZ, bW, bX)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		dw = aZ
		dx = 0
		goto r
	}
	bZ = jc
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn5150(m, bZ)
	a = m.M
	b = m.StepsLeft
	dv = 1
	jf = m.G1
	if jf == dv {
		dw = bZ
		dx = dv
		goto r
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var o, p, K, L, N, q, e, r, s, b, t, O, P, f, k, Q int32
	var a0, R, l, a1, S, T, u, U, V, a2, W, a3, a4, X, Y, a5 int32
	var v, Z, c, a6, aa, ab, ac, w, ad, ae, a7, af, a8, a9, ag, ah int32
	var ba, x, n, ai, bb, aj, y, z, ak, al, bc, am, bd, be, an, ao int32
	var g, A, B, ap, aq, ar, bf, as, bg, bh, at, bi, bj, au, av, C int32
	var D, aw, ax, bk, ay, bl, bm, az, aA, h, E, F, aB, aC, aD, bn int32
	var aE, bo, bp, aF, bq, br, aG, G, H, aH, aI, bs, aJ, bt, bu, aK int32
	var aL, i, I, J, aM, aN, aO, bv, aP, bw, bx, aQ, by, bz, j, aR int32
	var bA, aS, aT, aU, aV, aW, aX, aY, aZ int32
	_ = bA
	o = 0
	if o <= l2 {
		goto c
	}
d:
	m.StepsLeft = d
	return
c:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if p != 0 {
		goto e
	}
	K = 3
f:
	if p != 0 {
		goto g
	}
	L = 138
h:
	N = l0 + 2684
	q = L
	e = o
	r = K
	s = -1
	b = p
	t = o
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	O = 1
	P = t + O
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1+P<<2)+2)))
	k = e + O
	if q <= k {
		goto b
	}
	if b != f {
		goto b
	}
	aW = q
	aX = k
	aY = r
	aZ = s
j:
	if l2 != t {
		q = aW
		e = aX
		r = aY
		s = aZ
		b = f
		t = P
		goto i
	}
	goto d
e:
	K = 4
	goto f
g:
	L = 7
	goto h
b:
	if k < r {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	if b != 0 {
		goto l
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))))
	if e <= 9 {
		goto m
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	G = int32(int64(au) | int64(aG<<(uint(c)%32)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-H < c {
		goto n
	}
	i = H + c
	I = G
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = i
	J = e + 65526
	if 10 <= i {
		goto p
	}
	bz = int32(int64(I) | int64(J<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(bz)
	j = i + 7
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = j
q:
	aR = 0
	if f == aR {
		goto r
	}
	bA = base.B2i32(b == f)
	if b == f {
		goto s
	}
	aS = 7
t:
	if b == f {
		goto u
	}
	aT = 4
v:
	aU = aS
	aV = aT
w:
	aW = aU
	aX = aR
	aY = aV
	aZ = b
	goto j
k:
	Q = N + b<<2
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	R = k
	l = a0
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	T = int32(int64(a1) | int64(S<<(uint(l)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(T)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
	if 16-u < l {
		goto y
	}
	v = l + u
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = v
	Z = R - 1
	if Z != 0 {
		R = Z
		l = v
		goto x
	}
	goto q
y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U + V
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(U+a2))) = uint8(T)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W + V
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(W+a3))) = uint8(a4)
	X = 16
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	a5 = int32(uint32(S) >> (uint(X-Y) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(a5)
	v = Y + u - X
	goto z
l:
	if s == b {
		goto A
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))))
	aa = N + b<<2
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ac = int32(int64(a6) | int64(ab<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(ac)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	if 16-w < c {
		goto B
	}
	x = w + c
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = x
	n = x
	ai = e
D:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	y = int32(int64(bb) | int64(aj<<(uint(n)%32)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-z < n {
		goto E
	}
	g = z + n
	A = y
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = g
	B = ai + 65533
	if 15 <= g {
		goto G
	}
	bj = int32(int64(A) | int64(B<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(bj)
	j = g + 2
	goto a
A:
	n = c
	ai = k
	goto D
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad + ae
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ad+a7))) = uint8(ac)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + ae
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(af+a8))) = uint8(a9)
	ag = 16
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	ba = int32(uint32(ab) >> (uint(ag-ah) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(ba)
	x = w + ah - ag
	goto C
E:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(y)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak + al
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ak+bc))) = uint8(y)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + al
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(am+bd))) = uint8(be)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	ao = 16
	g = z + an - ao
	A = int32(uint32(aj) >> (uint(ao-an) % 32))
	goto F
G:
	ap = int32(int64(A) | int64(B<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + ar
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aq+bf))) = uint8(ap)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(as+bg))) = uint8(bh)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	bi = int32(uint32(B&65535) >> (uint(16-at) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(bi)
	j = at - 14
	goto a
m:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	C = int32(int64(au) | int64(av<<(uint(c)%32)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-D < c {
		goto H
	}
	h = D + c
	E = C
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = h
	F = e + 65534
	if 14 <= h {
		goto J
	}
	br = int32(int64(E) | int64(F<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(br)
	j = h + 3
	goto a
H:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(C)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ax
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw+bk))) = uint8(C)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay + ax
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+bl))) = uint8(bm)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	aA = 16
	h = D + az - aA
	E = int32(uint32(av) >> (uint(aA-az) % 32))
	goto I
J:
	aB = int32(int64(E) | int64(F<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + aD
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aC+bn))) = uint8(aB)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE + aD
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(aE+bo))) = uint8(bp)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	bq = int32(uint32(F&65535) >> (uint(16-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(bq)
	j = aF - 13
	goto a
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(G)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + aI
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aH+bs))) = uint8(G)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + aI
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+bt))) = uint8(bu)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	aL = 16
	i = H + aK - aL
	I = int32(uint32(aG) >> (uint(aL-aK) % 32))
	goto o
p:
	aM = int32(int64(I) | int64(J<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + aO
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aN+bv))) = uint8(aM)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP + aO
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(aP+bw))) = uint8(bx)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	by = int32(uint32(J&65535) >> (uint(16-aQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[9]))) = uint16(by)
	j = aQ - 9
	goto a
r:
	aU = 138
	aV = 3
	goto w
s:
	aS = 6
	goto t
u:
	aT = 3
	goto v
}
func Fn2069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eG, eH, eI, eJ, eK, w, eL, eM, eN, eO, eP, eQ, eR, eS, c int32
	var o, ai, x, r, cJ, bs, p, eT, eU, eV, eW, eX, eY, eZ, e, e0 int32
	var e1, bt, B, e2, cK, aj, e3, e4, e5, e6, e7, bu, e8, e9, fa, y int32
	var L, cL, fb, fc, fd, fe, ff, fg, fh, bv, fi, F, fj, fk, cM, cN int32
	var cO, ak, al, fl, bw, cP, fm, cQ, fn, fo, fp, cR, fq, cS, am, an int32
	var fr, cT, fs, ft, cU, cV, cW, fu, fv, fw, fx, fy, fz, bx, fA, fB int32
	var fC, cX, fD, d, fE, fF, ao, fG, fH, N, fI, cY, fJ, fK, cZ, fL int32
	var by, fM, ap, fN, bz, fO, fP, fQ, fR, fS, aq, fT, fU, fV, fW, bA int32
	var ar, c0, c1, fX, fY, fZ, f0, f1, f2, f3, c2, f4, f5, bB, c3, bC int32
	var bD, f6, c4, c5, f7, f8, c6, f9, ga, gb, gc, gd, ge, gf, as, gg int32
	var gh, gi, c7, gj, at, gk, gl, O, gm, c8, gn, gp, gq, bE, gr, au int32
	var gs, c9, gt, gu, G, da, gv, av, gw, gx, gy, gz, db, P, gA, dc int32
	var dd, de, s, gB, gC, Q, gD, df, gE, gF, gG, bF, gH, aw, gI, bG int32
	var gJ, gK, gL, gM, gN, bH, gO, gP, gQ, z, bI, dg, gR, gS, gT, gU int32
	var gV, gW, gX, bJ, gY, dh, bK, H, gZ, g0, g1, di, dj, g2, dk, g3 int32
	var g4, bL, g5, bM, g6, g7, dl, g8, dm, ax, g9, dn, do, ha, hb, hc int32
	var hd, he, hf, bN, hg, hh, hi, dp, hj, R, hk, dq, hl, I, hm, hn int32
	var ho, hp, hq, S, hr, hs, ht, hu, hv, dr, ds, dt, bO, ay, hw, hx int32
	var hy, hz, hA, hB, hC, az, hD, hE, du, hF, hG, T, aA, aB, hH, dv int32
	var hI, dw, hJ, hK, bP, hL, aC, hM, dx, aD, hN, hO, dy, hP, U, hQ int32
	var dz, dA, bQ, bR, hR, hS, hT, dB, hU, dC, hV, bS, bT, bU, bV, hW int32
	var hX, hY, hZ, h0, h1, V, h2, h3, h4, dD, h5, aE, h6, h7, h8, h9 int32
	var ia, ib, bW, ic, id, ie, aF, aG, aH, ig, ih, ii, ij, ik, il, im int32
	var aI, in, dE, io, ip, aJ, iq, dF, ir, is, it, iu, iv, bX, bY, iw int32
	var ix, iy, iz, iA, iB, bZ, iC, iD, iE, dG, iF, dH, b0, iG, b1, iH int32
	var iI, iJ, iK, iL, aK, iM, iN, iO, iP, aL, W, dI, dJ, iQ, iR, iS int32
	var iT, iU, iV, iW, b2, iX, iY, iZ, b3, b4, i0, dK, i1, i2, aM, i3 int32
	var i4, i5, dL, i6, dM, i7, dN, dO, i8, i9, ja, jb, jc, jd, aN, je int32
	var jf, jg, b5, jh, q, ji, jj, aO, jk, b6, jl, jm, jn, jo, jp, b7 int32
	var jq, jr, js, aP, b8, b9, jt, ju, jv, jw, jx, jy, jz, jA, dP, dQ int32
	var jB, jC, dR, jD, jE, jF, jG, jH, jI, jJ, ca, jK, jL, jM, dS, jN int32
	var t, jO, jP, jQ, jR, jS, jT, cb, jU, jV, jW, aQ, aR, aS, jX, jY int32
	var jZ, j0, j1, j2, j3, aT, j4, dT, j5, j6, aU, j7, dU, j8, j9, ka int32
	var kb, kc, cc, cd, kd, ke, kf, kg, kh, ki, ce, kj, kk, kl, dV, km int32
	var cf, kn, J, ko, kp, kq, kr, ks, X, kt, ku, kv, kw, kx, dW, dX int32
	var dY, cg, aV, ky, kz, kA, kB, kC, kD, kE, aW, kF, kG, dZ, kH, kI int32
	var Y, aX, aY, kJ, d0, kK, d1, kL, kM, ch, kN, aZ, kO, d2, a0, kP int32
	var kQ, d3, kR, Z, kS, d4, d5, ci, cj, kT, kU, kV, d6, kW, d7, kX int32
	var ck, cl, cm, cn, kY, kZ, k0, k1, k2, k3, aa, k4, k5, k6, d8, k7 int32
	var a1, k8, k9, la, lb, lc, ld, co, le, lf, lg, a2, a3, a4, lh, li int32
	var lj, lk, ll, lm, ln, a5, lo, d9, lp, lq, a6, lr, ea, ls, lt, lu int32
	var lv, lw, cp, cq, lx, ly, lz, lA, lB, lC, cr, lD, lE, lF, eb, lG int32
	var ec, lH, lI, ab, a7, lJ, a8, lK, lL, lM, lN, lO, cs, lP, lQ, lR int32
	var ac, ed, ee, lS, lT, lU, lV, lW, lX, lY, ad, lZ, l3, ef, eg, C int32
	var eh, ae, l4, l5, l6, ei, l7, l8, ct, l9, a9, ma, af, mb, mc, ej int32
	var md, ba, me, ek, mf, bb, mg, mh, mi, cu, mj, cv, mk, ml, mm, bc int32
	var bd, be, mn, mo, mp, mq, mr, ms, cw, mt, mu, mv, el, mw, D, mx int32
	var cx, my, mz, mA, mB, mC, u, mD, mE, mF, mG, mH, mI, mJ, mK, mL int32
	var ag, cy, cz, cA, cB, cC, cD, bf, em, mM, bg, mN, mO, mP, mQ, mR int32
	var mS, mT, cE, mU, en, bh, mV, mW, bi, mX, mY, mZ, m0, eo, m1, ep int32
	var eq, m2, er, es, m3, m4, m5, m6, m7, m8, v, m9, na, nb, et, nc int32
	var ah, nd, ne, K, nf, ng, nh, ni, nj, eu, nk, bj, nl, nm, nn, no int32
	var bk, bl, bm, bn, bo, np, nq, nr, ns, nt, nu, nv, nw, bp, nx, ny int32
	var nz, nA, nB, nC, nD, cF, nE, ev, nF, nG, bq, nH, nI, ew, nJ, ex int32
	var nK, ey, ez, nL, nM, nN, nO, nP, eA, nQ, nR, nS, nT, nU, eB, nV int32
	var br, nW, nX, nY, cG, eC, eD, cH, eE, eF, nZ, n0, cI, n1, n2, n3 int32
	var f, g, h, i, j, k, l, n, n4, n5, n6, n7, n8, n9, A, oa int32
	var ob, oc int32
	_, _, _ = it, ka, lu
	E = 0
	eG = m.G1
	if eG == 2 {
		goto D
	}
	c = l0
	o = l1
	ai = l2
	x = E
	r = E
	cJ = E
	bs = E
	p = E
E:
	eT = m.G1
	if eT == 2 {
		goto F
	}
	e = E
G:
	e0 = m.G1
	if e0 == 0 {
		goto H
	}
	B = cJ
I:
	e2 = m.G1
	cK = 0
	if base.B2i32(e2 == cK)|base.B2i32(e == cK) != 0 {
		goto J
	}
	d = bs
K:
	fE = m.G1
	if fE == 0 {
		goto L
	}
	ao = ai
M:
	fG = m.G1
	if fG == 0 {
		goto N
	}
	N = ao
O:
	fI = m.G1
	if N != 0 {
		goto P
	}
	cY = 1
Q:
	if cY != 0 {
		goto R
	}
	ap = N
S:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 2) != 0 {
		goto T
	}
	at = ap
U:
	gk = m.G1
	if gk == 0 {
		goto V
	}
	O = at
W:
	gm = m.G1
	if O != 0 {
		goto X
	}
	c8 = 1
Y:
	if c8 != 0 {
		goto Z
	}
	au = O
aa:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 4) != 0 {
		goto ab
	}
	G = au
ac:
	da = 1
	gv = m.G1
	if gv != 0 {
		goto ad
	}
	av = base.B2i32(G&da == 0)
ae:
	gw = m.G1
	if av|gw == 0 {
		P = G >> (uint(da) % 32)
		goto af
	}
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 5) != 0 {
		goto ag
	}
	db = av
ah:
	P = db
af:
	gA = m.G1
	if gA == 0 {
		goto ai
	}
	dd = G
aj:
	de = dd
	s = P
ak:
	gB = m.G1
	if gB == 0 {
		goto al
	}
	Q = de
am:
	gD = m.G1
	if Q != 0 {
		goto an
	}
	df = 1
ao:
	if df != 0 {
		goto ap
	}
	aw = Q
aq:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 7) != 0 {
		goto ar
	}
	R = aw
as:
	hk = m.G1
	if R != 0 {
		goto at
	}
	dq = 1
au:
	if dq != 0 {
		goto av
	}
	b0 = R
aw:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	q = b0
ay:
	ji = m.G1
	if ji == 0 {
		goto az
	}
	aO = r
aA:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
	t = aO
aC:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(e == 12) != 0 {
		goto aD
	}
	cf = o
aE:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(e == 13) != 0 {
		goto aF
	}
	a1 = cf
aG:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(e == 14) != 0 {
		goto aH
	}
	ec = a1
aI:
	lH = m.G1
	if lH == 0 {
		goto aJ
	}
	ab = ec
	a7 = p
aK:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(e == 15) != 0 {
		goto aL
	}
	D = a7
aM:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(e == 16) != 0 {
		goto aN
	}
	ah = ab
aO:
	nd = m.G1
	if nd == 0 {
		goto aP
	}
	K = s
aQ:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(e == 17) != 0 {
		goto aR
	}
aS:
	nh = m.G1
	if base.B2i32(nh == 0)|base.B2i32(e == 18) != 0 {
		goto aT
	}
	eu = ah
aU:
	nk = m.G1
	if nk == 0 {
		goto aV
	}
	bj = eu
aW:
	nl = m.G1
	if nl == 0 {
		goto aX
	}
aY:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(e == 19) != 0 {
		goto aZ
	}
c:
	no = m.G1
	if no == 0 {
		goto a0
	}
	bk = bj
	bl = q
	bm = K
	bn = t
	bo = D
a1:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(e == 20) != 0 {
		goto a2
	}
	br = c
a3:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(e == 21) != 0 {
		goto a4
	}
a5:
	nY = m.G1
	if nY == 0 {
		goto a6
	}
	cG = br
	eC = bk
	eD = bl
	cH = bm
	eE = bn
	eF = bo
a7:
	nZ = m.G1
	if nZ == 0 {
		goto a8
	}
	cI = cG
a9:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(e == 22) != 0 {
		goto ba
	}
bb:
	n3 = m.G1
	if n3 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 32
	eK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	eM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(w)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = eL
	o = eS
	ai = eM
	x = eN
	r = eO
	cJ = eP
	bs = eQ
	p = eR
	goto E
a:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	n9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 32
	m.StepsLeft = b
	return 0
F:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e = eZ
	goto G
H:
	e1 = m.G0
	bt = e1 - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ai
	B = bt
	goto I
J:
	aj = 0
	e3 = m.G1
	if e3 == 2 {
		goto bd
	}
	y = c
	L = aj
	cL = aj
be:
	fb = m.G1
	if fb == 2 {
		goto bf
	}
	bv = aj
bg:
	fi = m.G1
	if fi != 0 {
		goto bh
	}
	F = base.B2i32(y == 0)
bi:
	fj = m.G1
	if fj == 0 {
		goto bj
	}
	cO = aj
	ak = L
	al = F
bk:
	fl = m.G1
	if fl == 0 {
		goto bl
	}
bm:
	fm = m.G1
	cQ = 0
	if base.B2i32(fm == cQ)|base.B2i32(bv == cQ) != 0 {
		goto bn
	}
bo:
	fo = m.G1
	if fo == 0 {
		goto bp
	}
bq:
	fp = m.G1
	if fp == 0 {
		goto br
	}
	am = ak
	an = al
d:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(bv == 1) != 0 {
		goto bs
	}
bt:
	ft = m.G1
	if ft == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fD = m.G1
	if fD == 1 {
		f = c
		g = o
		h = ai
		i = x
		j = r
		k = bs
		l = p
		n = 0
		goto a
	}
	d = cX
	goto K
bd:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 12
	e7 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	y = e8
	L = fa
	cL = e9
	goto be
m:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cW
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = y
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cU
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	cX = 0
	goto l
bf:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bv = fh
	goto bg
bh:
	F = cL
	goto bi
bj:
	if F != 0 {
		am = L
		an = F
		goto d
	}
	if y&3 != 0 {
		am = L
		an = F
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(y)))
	if fk&31 != 12 {
		am = L
		an = F
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cN = cM & -2
	cO = cN
	ak = cM
	al = cN
	goto bk
bl:
	bw = cO
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw == 27705492 {
		goto bq
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	if cP != 0 {
		bw = cP
		goto bv
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5019(m, al, 27705492)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		cU = ak
		cV = al
		cW = 0
		goto m
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	cR = y + 20
	if ak&1 != 0 {
		goto bw
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = fq
bx:
	cX = cS
	goto l
bw:
	cS = cR
	goto bx
bs:
	m.StepsLeft = b - 1
	Fn5020(m, y, 25263425)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fs = m.G1
	if fs == cT {
		cU = am
		cV = an
		cW = cT
		goto m
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fF = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = base.B2i32(fF == 0)
	goto M
N:
	if ao != 0 {
		bk = o
		bl = ao
		bm = x
		bn = r
		bo = p
		goto a1
	}
	fH = *(*int32)(unsafe.Add(a, _consts[11]))
	N = fH
	goto O
P:
	cY = fI
	goto Q
R:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(e == 1) != 0 {
		goto by
	}
	by = N
bz:
	fM = m.G1
	if fM == 0 {
		goto bA
	}
bB:
	ap = by
	goto S
by:
	m.StepsLeft = b - 1
	fK = Fn9884(m, 25166488, 5)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	fL = m.G1
	if fL == cZ {
		f = c
		g = o
		h = N
		i = x
		j = r
		k = d
		l = p
		n = cZ
		goto a
	}
	by = fK
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[11])) = by
	goto bB
T:
	bz = 0
	fO = m.G1
	if fO == 2 {
		goto bC
	}
	bA = o
	ar = ap
	c0 = bz
	c1 = bz
bD:
	fX = m.G1
	if fX == 2 {
		goto bE
	}
	c2 = bz
bF:
	f4 = m.G1
	if f4 == 0 {
		goto bG
	}
	bC = c0
	bD = c1
bH:
	f6 = m.G1
	c4 = 0
	if base.B2i32(f6 == c4)|base.B2i32(c2 == c4) != 0 {
		goto bI
	}
	c6 = ar
bJ:
	f9 = m.G1
	if f9 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gj = m.G1
	if gj == 1 {
		f = c
		g = o
		h = ap
		i = x
		j = r
		k = d
		l = p
		n = 2
		goto a
	}
	at = c7
	goto U
bC:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 16
	fS = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(aq)))
	fU = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	bA = fT
	ar = fU
	c0 = fW
	c1 = fV
	goto bD
bL:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = c5
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bA
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bC
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 16
	c7 = 0
	goto n
bE:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	c2 = f3
	goto bF
bG:
	f5 = m.G0
	bB = f5 - 16
	m.G0 = bB
	c3 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c3
	bC = c3
	bD = bB
	goto bH
bI:
	c5 = 0
	m.StepsLeft = b - 1
	f7 = Fn10785(m, bC, bA, ar, c5)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bL
	}
	c6 = f7
	goto bJ
bK:
	m.G0 = bD + 16
	c7 = c6
	goto n
V:
	if at != 0 {
		gl = *(*int32)(unsafe.Add(a, _consts[12]))
		O = gl
		goto W
	}
	de = at
	s = -1
	goto ak
X:
	c8 = gm
	goto Y
Z:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 3) != 0 {
		goto bM
	}
	bE = O
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
bP:
	au = bE
	goto aa
bM:
	m.StepsLeft = b - 1
	gp = Fn9884(m, 25166488, 5)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		f = c
		g = o
		h = O
		i = x
		j = r
		k = d
		l = p
		n = 3
		goto a
	}
	bE = gp
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[12])) = bE
	goto bP
ab:
	c9 = 0
	m.StepsLeft = b - 1
	gt = Fn10772(m, o, au, c9, c9)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		f = c
		g = o
		h = au
		i = x
		j = r
		k = d
		l = p
		n = 4
		goto a
	}
	G = gt
	goto ac
ad:
	av = x
	goto ae
ag:
	m.StepsLeft = b - 1
	gy = Fn7346(m, G)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		f = c
		g = o
		h = G
		i = av
		j = r
		k = d
		l = p
		n = 5
		goto a
	}
	db = gy
	goto ah
ai:
	dc = base.B2i32(uint32(P-128) <= 4294967166)
	if uint32(P-128) <= 4294967166 {
		cG = c
		eC = o
		eD = dc
		cH = P
		eE = r
		eF = p
		goto a7
	}
	dd = dc
	goto aj
al:
	gC = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = gC
	goto am
an:
	df = gD
	goto ao
ap:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 6) != 0 {
		goto bQ
	}
	bF = Q
bR:
	gH = m.G1
	if gH == 0 {
		goto bS
	}
bT:
	aw = bF
	goto aq
bQ:
	m.StepsLeft = b - 1
	gF = Fn9884(m, 25193061, 12)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		f = c
		g = o
		h = Q
		i = s
		j = r
		k = d
		l = p
		n = 6
		goto a
	}
	bF = gF
	goto bR
bS:
	*(*int32)(unsafe.Add(a, _consts[13])) = bF
	goto bT
ar:
	bG = 0
	gJ = m.G1
	if gJ == 2 {
		goto bU
	}
	z = c
	bI = aw
	dg = bG
bV:
	gR = m.G1
	if gR == 2 {
		goto bW
	}
	bJ = bG
bX:
	gY = m.G1
	if gY == 0 {
		goto bY
	}
	bK = bG
	H = dg
bZ:
	gZ = m.G1
	g0 = m.G1
	if g0 != 0 {
		goto b0
	}
	if bK != 0 {
		ax = H
		goto e
	}
	if z&3 != 0 {
		ax = H
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(z)))
	di = base.B2i32(g1&30 != 2)
b1:
	if di != 0 {
		goto b2
	}
	dj = 1
b3:
	if dj != 0 {
		goto b4
	}
	bM = z
b5:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(bJ == 1) != 0 {
		goto b6
	}
	dm = H
b7:
	ax = dm
e:
	g9 = m.G1
	if g9 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hj = m.G1
	if hj == 1 {
		f = c
		g = o
		h = aw
		i = s
		j = r
		k = d
		l = p
		n = 7
		goto a
	}
	R = dp
	goto as
bU:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bH)))
	gP = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	z = gO
	bI = gP
	dg = gQ
	goto bV
p:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = do
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dn
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = H
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 12
	dp = 0
	goto o
bW:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bJ = gX
	goto bX
bY:
	dh = 0
	bK = base.B2i32(z == dh)
	H = dh
	goto bZ
b0:
	di = bK
	goto b1
b2:
	dj = gZ
	goto b3
b4:
	g2 = m.G1
	dk = 0
	if base.B2i32(g2 == dk)|base.B2i32(bJ == dk) != 0 {
		goto b9
	}
	bL = z
ca:
	g5 = m.G1
	if g5|bL == 0 {
		ax = H
		goto e
	}
	bM = bL
	goto b5
b9:
	m.StepsLeft = b - 1
	g3 = Fn10567(m, z)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		dn = z
		do = 0
		goto p
	}
	bL = g3
	goto ca
b6:
	m.StepsLeft = b - 1
	g7 = Fn10612(m, bM, bI)
	a = m.M
	b = m.StepsLeft
	dl = 1
	g8 = m.G1
	if g8 == dl {
		dn = bM
		do = dl
		goto p
	}
	dm = g7
	goto b7
b8:
	dp = ax
	goto o
at:
	dq = hk
	goto au
av:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(e == 8) != 0 {
		goto cb
	}
	aE = R
cc:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(e == 9) != 0 {
		goto cd
	}
	dH = aE
ce:
	b0 = dH
	goto aw
cb:
	I = 0
	hm = m.G1
	if hm == 2 {
		goto cf
	}
	dr = I
	ds = I
	dt = I
	bO = I
	ay = I
cg:
	hw = m.G1
	if hw == 2 {
		goto ch
	}
	az = I
ci:
	hD = m.G1
	if hD == 0 {
		goto cj
	}
	T = dr
	aA = ds
	aB = dt
ck:
	hH = m.G1
	if aA != 0 {
		goto cl
	}
	dv = 1
cm:
	if dv != 0 {
		goto cn
	}
	aC = T
co:
	hM = m.G1
	if hM == 0 {
		goto cp
	}
	aD = aA
cq:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(az == 1) != 0 {
		goto cr
	}
	U = aC
cs:
	hQ = m.G1
	if hQ == 0 {
		goto ct
	}
	bQ = aD
	bR = ay
cu:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(az == 2) != 0 {
		goto cv
	}
	dB = bO
cw:
	hU = m.G1
	if hU == 0 {
		goto cx
	}
cy:
	dC = U
cz:
	hV = m.G1
	if hV == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h5 = m.G1
	if h5 == 1 {
		f = c
		g = o
		h = R
		i = s
		j = r
		k = d
		l = p
		n = 8
		goto a
	}
	aE = dD
	goto cc
cf:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 20
	hq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(S)))
	hs = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(S)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dr = hr
	ds = hv
	dt = hs
	bO = hu
	ay = ht
	goto cg
f:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = bV
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bS
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bO
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 20
	dD = 0
	goto q
ch:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	az = hC
	goto ci
cj:
	hE = m.G0
	du = hE - 16
	m.G0 = du
	hF = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	hG = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	T = hF
	aA = base.B2i32(hG == 0)
	aB = du
	goto ck
cl:
	dv = hH
	goto cm
cn:
	hI = m.G1
	dw = 0
	if base.B2i32(hI == dw)|base.B2i32(az == dw) != 0 {
		goto cB
	}
	bP = T
cC:
	hL = m.G1
	if hL == 0 {
		dC = bP
		goto cz
	}
	aC = bP
	goto co
cB:
	m.StepsLeft = b - 1
	hJ = Fn5542(m, T, 8199, 24)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		bS = T
		bT = aA
		bU = ay
		bV = 0
		goto f
	}
	bP = hJ
	goto cC
cp:
	m.StepsLeft = b - 1
	dx = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dx
	aD = dx
	goto cq
cr:
	m.StepsLeft = b - 1
	hO = Fn5541(m, aD, aC, 7, 24)
	a = m.M
	b = m.StepsLeft
	dy = 1
	hP = m.G1
	if hP == dy {
		bS = aC
		bT = aD
		bU = ay
		bV = dy
		goto f
	}
	U = hO
	goto cs
ct:
	dz = U + 20
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = U + 12
	*(*int64)(unsafe.Add(a, uint32(dA))) = 0
	bQ = dz
	bR = dA
	goto cu
cv:
	m.StepsLeft = b - 1
	hS = Fn5639(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		bS = U
		bT = bQ
		bU = bR
		bV = 2
		goto f
	}
	dB = hS
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dB
	goto cy
cA:
	m.G0 = aB + 16
	dD = dC
	goto q
cd:
	h7 = m.G1
	if h7 == 2 {
		goto cD
	}
	aF = c
	aG = 25193061
	aH = aE
cE:
	ig = m.G1
	if ig == 2 {
		goto cF
	}
	aI = 0
cG:
	in = m.G1
	dE = 0
	if base.B2i32(in == dE)|base.B2i32(aI == dE) != 0 {
		goto cH
	}
	aJ = aG
cI:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(aI == 1) != 0 {
		goto cJ
	}
cK:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(aI == 2) != 0 {
		goto cL
	}
cM:
	iv = m.G1
	if iv == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iF = m.G1
	if iF == 1 {
		f = c
		g = o
		h = aE
		i = s
		j = r
		k = d
		l = p
		n = 9
		goto a
	}
	dH = dG
	goto ce
cD:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 12
	ib = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(bW)))
	id = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	aF = ic
	aG = id
	aH = ie
	goto cE
g:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = bY
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aF
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = aH
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 12
	dG = 0
	goto r
cF:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	aI = im
	goto cG
cH:
	m.StepsLeft = b - 1
	io = Fn9885(m, aG)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		bX = aG
		bY = 0
		goto g
	}
	aJ = io
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn10596(m, aF)
	a = m.M
	b = m.StepsLeft
	dF = 1
	ir = m.G1
	if ir == dF {
		bX = aJ
		bY = dF
		goto g
	}
	goto cK
cL:
	m.StepsLeft = b - 1
	it = Fn10600(m, aF, aJ, aH)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		bX = aJ
		bY = 2
		goto g
	}
	goto cM
cN:
	dG = aH
	goto r
ax:
	b1 = 0
	iH = m.G1
	if iH == 2 {
		goto cO
	}
	aL = c
	W = 25193061
	dI = b1
	dJ = b1
cP:
	iQ = m.G1
	if iQ == 2 {
		goto cQ
	}
	b2 = b1
cR:
	iX = m.G1
	if iX == 0 {
		goto cS
	}
	b3 = dI
	b4 = dJ
cT:
	i0 = m.G1
	dK = 0
	if base.B2i32(i0 == dK)|base.B2i32(b2 == dK) != 0 {
		goto cU
	}
	aM = W
cV:
	i3 = m.G1
	if i3|aM == 0 {
		goto cW
	}
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(b2 == 1) != 0 {
		goto cX
	}
	dM = aL
cY:
	i7 = m.G1
	if i7 == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jh = m.G1
	if jh == 1 {
		f = c
		g = o
		h = b0
		i = s
		j = r
		k = d
		l = p
		n = 10
		goto a
	}
	q = b5
	goto ay
cO:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 16
	iL = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(aK)))
	iN = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = iM
	W = iP
	dI = iN
	dJ = iO
	goto cP
s:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = dO
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = b4
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 16
	b5 = 0
	goto h
cQ:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	b2 = iW
	goto cR
cS:
	m.StepsLeft = b - 1
	iY = Fn12614(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iZ = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	b3 = iZ
	b4 = iY
	goto cT
cU:
	m.StepsLeft = b - 1
	i1 = Fn9910(m, W, b4, b3)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		dN = W
		dO = 0
		goto s
	}
	aM = i1
	goto cV
cW:
	b5 = 2
	goto h
cX:
	m.StepsLeft = b - 1
	i5 = Fn10580(m, aL, aM, 2)
	a = m.M
	b = m.StepsLeft
	dL = 1
	i6 = m.G1
	if i6 == dL {
		dN = aM
		dO = dL
		goto s
	}
	dM = i5
	goto cY
cZ:
	b5 = dM
	goto h
az:
	jj = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = jj
	goto aA
aB:
	b6 = 0
	jl = m.G1
	if jl == 2 {
		goto c0
	}
	aP = b6
	b8 = b6
	b9 = aO
c1:
	jt = m.G1
	ju = m.G1
	if ju == 2 {
		goto c2
	}
	dP = b6
c3:
	if base.B2i32(jt == 0)|base.B2i32(dP == 0) != 0 {
		goto c4
	}
	dR = aP
c5:
	jD = m.G1
	if jD == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jN = m.G1
	if jN == 1 {
		f = c
		g = o
		h = q
		i = s
		j = aO
		k = d
		l = p
		n = 11
		goto a
	}
	t = dS
	goto aC
c0:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 12
	jp = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(b7)))
	jr = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	js = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	aP = jq
	b8 = jr
	b9 = js
	goto c1
c7:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = dQ
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aP
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 12
	dS = 0
	goto t
c2:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	dP = jA
	goto c3
c4:
	dQ = 0
	m.StepsLeft = b - 1
	jB = Fn7551(m, aP, b8, b9, dQ)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		goto c7
	}
	dR = jB
	goto c5
c6:
	dS = dR
	goto t
aD:
	jP = m.G1
	if jP == 2 {
		goto c8
	}
	aQ = t
	aR = 25191878
	aS = o
c9:
	jX = m.G1
	if jX == 2 {
		goto da
	}
	aT = 0
db:
	j4 = m.G1
	dT = 0
	if base.B2i32(j4 == dT)|base.B2i32(aT == dT) != 0 {
		goto dc
	}
	aU = aR
dd:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(aT == 1) != 0 {
		goto de
	}
df:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(aT == 2) != 0 {
		goto dg
	}
dh:
	kc = m.G1
	if kc == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	km = m.G1
	if km == 1 {
		f = c
		g = o
		h = q
		i = s
		j = t
		k = d
		l = p
		n = 12
		goto a
	}
	cf = dV
	goto aE
c8:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 12
	jT = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(jT)))
	jU = *(*int32)(unsafe.Add(a, uint32(cb)))
	jV = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	aQ = jU
	aR = jV
	aS = jW
	goto c9
i:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = cd
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = aS
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 12
	dV = 0
	goto u
da:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	aT = j3
	goto db
dc:
	m.StepsLeft = b - 1
	j5 = Fn9885(m, aR)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		cc = aR
		cd = 0
		goto i
	}
	aU = j5
	goto dd
de:
	m.StepsLeft = b - 1
	Fn10596(m, aQ)
	a = m.M
	b = m.StepsLeft
	dU = 1
	j8 = m.G1
	if j8 == dU {
		cc = aU
		cd = dU
		goto i
	}
	goto df
dg:
	m.StepsLeft = b - 1
	ka = Fn10600(m, aQ, aU, aS)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		cc = aU
		cd = 2
		goto i
	}
	goto dh
di:
	dV = aS
	goto u
aF:
	J = 0
	ko = m.G1
	if ko == 2 {
		goto dj
	}
	dW = J
	dX = J
	dY = J
	cg = J
	aV = J
dk:
	ky = m.G1
	if ky == 2 {
		goto dl
	}
	aW = J
dm:
	kF = m.G1
	if kF == 0 {
		goto dn
	}
	Y = dW
	aX = dX
	aY = dY
do:
	kJ = m.G1
	if aX != 0 {
		goto dp
	}
	d0 = 1
dq:
	if d0 != 0 {
		goto dr
	}
	aZ = Y
ds:
	kO = m.G1
	if kO == 0 {
		goto dt
	}
	a0 = aX
du:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(aW == 1) != 0 {
		goto dv
	}
	Z = aZ
dw:
	kS = m.G1
	if kS == 0 {
		goto dx
	}
	ci = a0
	cj = aV
dy:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(aW == 2) != 0 {
		goto dz
	}
	d6 = cg
dA:
	kW = m.G1
	if kW == 0 {
		goto dB
	}
dC:
	d7 = Z
dD:
	kX = m.G1
	if kX == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	k7 = m.G1
	if k7 == 1 {
		f = c
		g = cf
		h = q
		i = s
		j = t
		k = d
		l = p
		n = 13
		goto a
	}
	a1 = d8
	goto aG
dj:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 20
	ks = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(X)))
	ku = *(*int32)(unsafe.Add(a, uint32(X)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(X)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(X)+16))
	kx = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dW = kt
	dX = kx
	dY = ku
	cg = kw
	aV = kv
	goto dk
j:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = cn
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cg
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 20
	d8 = 0
	goto v
dl:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	aW = kE
	goto dm
dn:
	kG = m.G0
	dZ = kG - 16
	m.G0 = dZ
	kH = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	kI = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	Y = kH
	aX = base.B2i32(kI == 0)
	aY = dZ
	goto do
dp:
	d0 = kJ
	goto dq
dr:
	kK = m.G1
	d1 = 0
	if base.B2i32(kK == d1)|base.B2i32(aW == d1) != 0 {
		goto dF
	}
	ch = Y
dG:
	kN = m.G1
	if kN == 0 {
		d7 = ch
		goto dD
	}
	aZ = ch
	goto ds
dF:
	m.StepsLeft = b - 1
	kL = Fn5542(m, Y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		ck = Y
		cl = aX
		cm = aV
		cn = 0
		goto j
	}
	ch = kL
	goto dG
dt:
	m.StepsLeft = b - 1
	d2 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = d2
	a0 = d2
	goto du
dv:
	m.StepsLeft = b - 1
	kQ = Fn5541(m, a0, aZ, 7, 24)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	kR = m.G1
	if kR == d3 {
		ck = aZ
		cl = a0
		cm = aV
		cn = d3
		goto j
	}
	Z = kQ
	goto dw
dx:
	d4 = Z + 20
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = Z + 12
	*(*int64)(unsafe.Add(a, uint32(d5))) = 0
	ci = d4
	cj = d5
	goto dy
dz:
	m.StepsLeft = b - 1
	kU = Fn5639(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		ck = Z
		cl = ci
		cm = cj
		cn = 2
		goto j
	}
	d6 = kU
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	*(*int32)(unsafe.Add(a, uint32(ci))) = d6
	goto dC
dE:
	m.G0 = aY + 16
	d8 = d7
	goto v
aH:
	k9 = m.G1
	if k9 == 2 {
		goto dH
	}
	a2 = t
	a3 = 25199237
	a4 = a1
dI:
	lh = m.G1
	if lh == 2 {
		goto dJ
	}
	a5 = 0
dK:
	lo = m.G1
	d9 = 0
	if base.B2i32(lo == d9)|base.B2i32(a5 == d9) != 0 {
		goto dL
	}
	a6 = a3
dM:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(a5 == 1) != 0 {
		goto dN
	}
dO:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(a5 == 2) != 0 {
		goto dP
	}
dQ:
	lw = m.G1
	if lw == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lG = m.G1
	if lG == 1 {
		f = c
		g = a1
		h = q
		i = s
		j = t
		k = d
		l = p
		n = 14
		goto a
	}
	ec = eb
	goto aI
dH:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 12
	ld = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(ld)))
	le = *(*int32)(unsafe.Add(a, uint32(co)))
	lf = *(*int32)(unsafe.Add(a, uint32(co)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(co)+8))
	a2 = le
	a3 = lf
	a4 = lg
	goto dI
k:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = cq
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = a2
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = a4
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 12
	eb = 0
	goto w
dJ:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 4
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	a5 = ln
	goto dK
dL:
	m.StepsLeft = b - 1
	lp = Fn9885(m, a3)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		cp = a3
		cq = 0
		goto k
	}
	a6 = lp
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn10596(m, a2)
	a = m.M
	b = m.StepsLeft
	ea = 1
	ls = m.G1
	if ls == ea {
		cp = a6
		cq = ea
		goto k
	}
	goto dO
dP:
	m.StepsLeft = b - 1
	lu = Fn10600(m, a2, a6, a4)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		cp = a6
		cq = 2
		goto k
	}
	goto dQ
dR:
	eb = a4
	goto w
aJ:
	lI = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = lI
	a7 = B + 12
	goto aK
aL:
	a8 = 0
	lK = m.G1
	if lK == 2 {
		goto dS
	}
	ac = a7
	ed = a8
	ee = a8
dT:
	lS = m.G1
	if lS == 2 {
		goto dU
	}
	ad = a8
dV:
	lZ = m.G1
	if lZ == 0 {
		goto dW
	}
	C = ed
	eh = a8
	ae = ee
dX:
	l4 = m.G1
	if l4 == 0 {
		goto dY
	}
dZ:
	l6 = m.G1
	ei = 0
	if base.B2i32(l6 == ei)|base.B2i32(ad == ei) != 0 {
		goto d0
	}
	ct = C
d1:
	l9 = m.G1
	if l9 == 0 {
		goto d2
	}
d3:
	a9 = ct
d4:
	ma = m.G1
	if ma != 0 {
		goto d5
	}
	af = ae + 12
d6:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(ad == 1) != 0 {
		goto d7
	}
	ba = a9
d8:
	me = m.G1
	if me == 0 {
		goto d9
	}
	bb = ba
ea:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(ad == 2) != 0 {
		goto eb
	}
ec:
	mi = m.G1
	if mi == 0 {
		goto ed
	}
	cu = bb
ee:
	mj = m.G1
	if mj == 0 {
		goto ef
	}
	cv = cu
eg:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(ad == 3) != 0 {
		goto eh
	}
ei:
	mm = m.G1
	if mm == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mw = m.G1
	if mw == 1 {
		f = c
		g = ab
		h = q
		i = s
		j = t
		k = d
		l = a7
		n = 15
		goto a
	}
	D = el
	goto aM
dS:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 12
	lO = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(lO)))
	lP = *(*int32)(unsafe.Add(a, uint32(cs)))
	lQ = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	ac = lP
	ed = lQ
	ee = lR
	goto dT
b:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = be
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bc
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = ae
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 12
	el = 0
	goto x
dU:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	ad = lY
	goto dV
dW:
	l3 = m.G0
	ef = l3 - 16
	m.G0 = ef
	eg = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = eg
	eh = base.B2i32(eg == 0)
	ae = ef
	goto dX
dY:
	if eh != 0 {
		goto y
	}
	if C&3 != 0 {
		goto y
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if l5&31 == 5 {
		a9 = C
		goto d4
	}
y:
	goto dZ
d0:
	m.StepsLeft = b - 1
	l7 = Fn7561(m, C, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		bc = ac
		bd = C
		be = 0
		goto b
	}
	ct = l7
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	goto d3
d5:
	af = ac
	goto d6
d7:
	m.StepsLeft = b - 1
	mc = Fn9516(m, a9, af)
	a = m.M
	b = m.StepsLeft
	ej = 1
	md = m.G1
	if md == ej {
		bc = af
		bd = a9
		be = ej
		goto b
	}
	ba = mc
	goto d8
d9:
	if ba != 0 {
		cu = ba
		goto ee
	}
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	mf = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if mf != 0 {
		cv = ek
		goto eg
	}
	bb = ek
	goto ea
eb:
	m.StepsLeft = b - 1
	Fn4979(m, bb, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		bc = af
		bd = bb
		be = 2
		goto b
	}
	goto ec
ed:
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	m.G0 = ae + 16
	el = cu
	goto x
eh:
	m.StepsLeft = b - 1
	Fn4979(m, cv, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		bc = af
		bd = cv
		be = 3
		goto b
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	cx = 0
	my = m.G1
	if my == 2 {
		goto ek
	}
	ag = ab
	cy = D
	cz = s
	cA = 1
	cB = t
	cC = cx
	cD = 1283
	bf = 1284
	em = cx
el:
	mM = m.G1
	if mM != 0 {
		goto em
	}
	bg = 0
en:
	mN = m.G1
	if mN == 2 {
		goto eo
	}
	cE = cx
ep:
	mU = m.G1
	en = 0
	if base.B2i32(mU == en)|base.B2i32(cE == en) != 0 {
		goto eq
	}
	bi = bf
er:
	mX = m.G1
	if mX|bi == 0 {
		goto es
	}
et:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(cE == 1) != 0 {
		goto eu
	}
	ep = bg
ev:
	eq = ep
ew:
	m2 = m.G1
	if m2 == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	nc = m.G1
	if nc == 1 {
		f = c
		g = ab
		h = q
		i = s
		j = t
		k = d
		l = D
		n = 16
		goto a
	}
	ah = et
	goto aO
ek:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 36
	mC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(u)))
	mE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(u)+24))
	mJ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	mK = *(*int32)(unsafe.Add(a, uint32(u)+32))
	mL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ag = mD
	cy = mL
	cz = mE
	cA = mF
	cB = mG
	cC = mH
	cD = mI
	bf = mJ
	em = mK
	goto el
A:
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = es
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 4
	m8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = cD
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = er
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = bg
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb + 36
	et = 0
	goto z
em:
	bg = em
	goto en
eo:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	cE = mT
	goto ep
eq:
	bh = 0
	m.StepsLeft = b - 1
	mV = Fn2483(m, ag, cy, cz, cA, cB, cC, cD, bf, bh, bh, bh)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		er = bf
		es = bh
		goto A
	}
	bi = mV
	goto er
es:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+83)))
	if mY == 0 {
		eq = bg
		goto ew
	}
	goto et
eu:
	m.StepsLeft = b - 1
	m0 = Fn2253(m, ag, bi)
	a = m.M
	b = m.StepsLeft
	eo = 1
	m1 = m.G1
	if m1 == eo {
		er = bi
		es = eo
		goto A
	}
	ep = m0
	goto ev
ex:
	et = eq
	goto z
aP:
	ne = *(*int32)(unsafe.Add(a, uint32(d)))
	K = ne
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2061(m, K, ah)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		f = c
		g = ah
		h = q
		i = K
		j = t
		k = d
		l = D
		n = 17
		goto a
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	ni = Fn3927(m, q, t)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == 1 {
		f = c
		g = ah
		h = q
		i = K
		j = t
		k = d
		l = D
		n = 18
		goto a
	}
	eu = ni
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	bj = base.B2i32(q == 0)
	goto aW
aX:
	if bj != 0 {
		goto c
	}
	if q&3 != 0 {
		goto c
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5546(m, c, q)
	a = m.M
	b = m.StepsLeft
	nn = m.G1
	if nn == 1 {
		f = c
		g = bj
		h = q
		i = K
		j = t
		k = d
		l = D
		n = 19
		goto a
	}
	goto c
a0:
	m.G0 = B + 16
	m.StepsLeft = b
	return c
a2:
	nq = m.G1
	if nq == 2 {
		goto ey
	}
	bp = 25228797
ez:
	nx = m.G1
	if nx == 2 {
		goto eA
	}
	cF = 0
eB:
	nE = m.G1
	ev = 0
	if base.B2i32(nE == ev)|base.B2i32(cF == ev) != 0 {
		goto eC
	}
	bq = bp
eD:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(cF == 1) != 0 {
		goto eE
	}
	ex = bq
eF:
	nK = m.G1
	if nK == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	nV = m.G1
	if nV == 1 {
		f = c
		g = bk
		h = bl
		i = bm
		j = bn
		k = d
		l = bo
		n = 20
		goto a
	}
	br = eB
	goto a3
ey:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 4
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	bp = nw
	goto ez
C:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = ez
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	eA = 4
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + eA
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = ey
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + eA
	eB = 0
	goto B
eA:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 4
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	cF = nD
	goto eB
eC:
	m.StepsLeft = b - 1
	nF = Fn9438(m, bp)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == 1 {
		ey = bp
		ez = 0
		goto C
	}
	bq = nF
	goto eD
eE:
	m.StepsLeft = b - 1
	nI = Fn10504(m, bq)
	a = m.M
	b = m.StepsLeft
	ew = 1
	nJ = m.G1
	if nJ == ew {
		ey = bq
		ez = ew
		goto C
	}
	ex = nI
	goto eF
eG:
	eB = ex
	goto B
a4:
	m.StepsLeft = b - 1
	Fn4979(m, br, 25263313, 0)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		f = br
		g = bk
		h = bl
		i = bm
		j = bn
		k = d
		l = bo
		n = 21
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cH
	n0 = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = n0
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn4979(m, cI, 25336549, B)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		f = cI
		g = eC
		h = eD
		i = cH
		j = eE
		k = d
		l = eF
		n = 22
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2230(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aZ, a0, a1, a2, a3, i, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, d, B, al, am, an, ao, ap, aq, ar, as, be, bf, bg, bh, bi int32
	var bj, bk, l, bl, bm, C, at, au, c, T, av, v, aw, D, ax, ay int32
	var bn, az, w, aA, U, h, V, n, E, F, bo, bp, bq, G, aB, aC int32
	var br, H, aD, bs, x, bt, aE, aF, bu, aG, bv, aH, W, bw, bx, by int32
	var bz, bA, I, e, t, bB, aI, bC, bD, X, bE, y, bF, bG, J, bH int32
	var aJ, bI, bJ, Y, aK, aL, aM, aN, bK, bL, aO, Z, K, aa, L, bM int32
	var bN, bO, z, aP, ab, bP, bQ, aQ, aR, N, O, bR, bS, bT, bU, bV int32
	var bW, P, Q, bX, bY, bZ, A, b0, u, b1, R, b2, b3, b4, ac, aS int32
	var aT, aU, aV, b5, b6, b7, ad, S, ae, b8, b9, ca, af, ag, cb, aW int32
	var aX, cc, cd, ah, ai, aj, ak, ce, cf, f, g, cg, aY, ch, o, p int32
	var q, r, s, ci, cj, ck, cl, cm, cn, j, co, cp, cq int32
	k = 0
	aZ = m.G1
	if aZ == 2 {
		goto e
	}
	d = l0
	B = l1
	al = k
	am = k
	an = k
	ao = k
	ap = k
	aq = k
	ar = k
	as = k
f:
	be = m.G1
	if be == 2 {
		goto g
	}
	l = k
h:
	bl = m.G1
	if bl == 0 {
		goto i
	}
	at = al
	au = am
	c = an
	T = ar
j:
	av = at
	v = au
	aw = ao
	D = ap
	ax = aq
	ay = as
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = m.G1
	if bn == 0 {
		goto l
	}
	h = av
	V = v
	n = aw
	E = ax
	F = ay
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	I = V
	e = n
	t = D
o:
	bB = m.G1
	aI = 0
	if base.B2i32(bB == aI)|base.B2i32(l == aI) != 0 {
		goto p
	}
	X = I
q:
	bE = m.G1
	if bE != 0 {
		goto r
	}
	y = base.B2i32(X == 0)
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	J = h
u:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	K = J
	aa = y
	L = t
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
A:
	bO = m.G1
	if bO == 0 {
		goto B
	}
	z = K
	aP = aa
	ab = L
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
	N = aP
	O = ab
E:
	bR = m.G1
	if bR == 0 {
		goto F
	}
G:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	bU = m.G1
	if bU == 0 {
		goto J
	}
K:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	P = N
	Q = O
M:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
	A = P
O:
	b0 = m.G1
	if b0 != 0 {
		goto P
	}
	u = base.B2i32(4294963200 < uint32(A-4096))
Q:
	b1 = m.G1
	if b1 == 0 {
		goto R
	}
	R = z
S:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
U:
	b4 = m.G1
	if b4 == 0 {
		goto V
	}
	S = R
	ae = A
W:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
Y:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
	af = S
	ag = ae
aa:
	cb = m.G1
	if cb == 0 {
		goto ab
	}
	ai = af
	aj = e
	ak = u
ac:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(l == 7) != 0 {
		goto ad
	}
ae:
	f = aj
	g = ak
a:
	cg = m.G1
	if cg == 0 {
		goto af
	}
ag:
	ch = m.G1
	if ch == 0 {
		goto ah
	}
ai:
	m.StepsLeft = b
	return
e:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 40
	a3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = a4
	B = bd
	al = a5
	am = a6
	an = a7
	ao = a8
	ap = a9
	aq = ba
	ar = bb
	as = bc
	goto f
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = s
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = F
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 40
	m.StepsLeft = b
	return
g:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	l = bk
	goto h
i:
	bm = m.G0
	C = bm - 4368
	m.G0 = C
	at = C + 16
	au = 0
	c = C
	T = C + 32
	goto j
l:
	az = B + v
	w = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w+az))))
	if aA == 0 {
		goto d
	}
	if aA == 47 {
		goto d
	}
	w = w + 1
	goto aj
ak:
	U = w + v
	h = w
	V = base.B2i32(U <= v)
	n = az
	E = U
	F = U + B
	goto m
d:
	goto ak
n:
	if V != 0 {
		f = n
		g = D
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bp != 46 {
		goto al
	}
	if h == 1 {
		f = n
		g = D
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h != 2 {
		x = G
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	aC = base.B2i32(aB != 46)
	if aB != 46 {
		x = G
		goto c
	}
	if G < 2 {
		f = n
		g = aC
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = G - 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(H+br))))
	bs = base.B2i32(aD != 47)
	if aD != 47 {
		H = H - 1
		goto am
	}
	f = bs
	g = aC
	goto a
c:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = base.B2i32(h+x+2 < bt)
	if aE == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x + 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = 47
	*(*uint8)(unsafe.Add(a, uint32(aF+x))) = uint8(bu)
	if h != 0 {
		goto ao
	}
	aH = aF
ap:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W + h
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw != 0 {
		f = W
		g = aH
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(h+(W+bx)))) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, _consts[16]))
	I = c + 4224
	e = bz
	t = bA
	goto o
al:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = bq
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	f = n
	g = aE
	goto a
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	base.MemoryCopy(m, aG+bv, n, h)
	aH = aG
	goto ap
p:
	m.StepsLeft = b - 1
	bC = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		o = h
		p = I
		q = e
		r = t
		s = 0
		goto b
	}
	X = bC
	goto q
r:
	y = X
	goto s
t:
	if y != 0 {
		z = h
		aP = y
		ab = t
		goto C
	}
	bG = *(*int32)(unsafe.Add(a, _consts[17]))
	if bG == 44 {
		f = e
		g = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 48890
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25269080
	J = c + 96
	goto u
v:
	m.StepsLeft = b - 1
	Fn2179(m, 14, 25302729, J)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bI = m.G1
	if bI == aJ {
		o = J
		p = y
		q = e
		r = t
		s = aJ
		goto b
	}
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	aK = *(*int32)(unsafe.Add(a, _consts[18]))
	if aK == 0 {
		goto aq
	}
	aM = aK
ar:
	if uint32(Y) <= 76 {
		goto as
	}
	aN = 0
at:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[19]))))
	bL = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	m.StepsLeft = b - 1
	aO = Fn12498(m, bK+28445200, bL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+80))) = aO
	if e != 0 {
		goto au
	}
	Z = 25403579
av:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25187459
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 48890
	K = c - -64
	aa = Z
	L = aO
	goto y
aq:
	aL = 28744644
	*(*int32)(unsafe.Add(a, _consts[18])) = aL
	aM = aL
	goto ar
as:
	aN = Y
	goto at
au:
	Z = e
	goto av
z:
	m.StepsLeft = b - 1
	Fn2179(m, 14, 25208322, K)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		o = K
		p = aa
		q = e
		r = L
		s = 2
		goto b
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 14
	f = e
	g = L
	goto a
D:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if bQ&61440 != 40960 {
		f = e
		g = ab
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	N = base.B2i32(aQ < 201)
	O = aR
	goto E
F:
	if N != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 48896
	*(*int32)(unsafe.Add(a, uint32(c))) = 25269080
	goto G
H:
	m.StepsLeft = b - 1
	Fn2179(m, 14, 25302729, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = z
		p = N
		q = e
		r = O
		s = 3
		goto b
	}
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 14
	f = e
	g = O
	goto a
L:
	bW = *(*int32)(unsafe.Add(a, _consts[21]))
	P = c + 112
	Q = bW
	goto M
N:
	m.StepsLeft = b - 1
	bY = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, e, P, 4096)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		o = z
		p = P
		q = e
		r = Q
		s = 4
		goto b
	}
	A = bY
	goto O
P:
	u = Q
	goto Q
R:
	if u != 0 {
		af = z
		ag = A
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 48901
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25269080
	R = c + 48
	goto S
T:
	m.StepsLeft = b - 1
	Fn2179(m, 14, 25302729, R)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		o = R
		p = A
		q = e
		r = u
		s = 5
		goto b
	}
	goto U
V:
	ac = *(*int32)(unsafe.Add(a, _consts[17]))
	aS = *(*int32)(unsafe.Add(a, _consts[18]))
	if aS == 0 {
		goto aw
	}
	aU = aS
ax:
	if uint32(ac) <= 76 {
		goto ay
	}
	aV = 0
az:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[19]))))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	m.StepsLeft = b - 1
	b7 = Fn12498(m, b5+28445200, b6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if e != 0 {
		goto aA
	}
	ad = 25403579
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25242277
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 48901
	S = c + 16
	ae = ad
	goto W
aw:
	aT = 28744644
	*(*int32)(unsafe.Add(a, _consts[18])) = aT
	aU = aT
	goto ax
ay:
	aV = ac
	goto az
aA:
	ad = e
	goto aB
X:
	m.StepsLeft = b - 1
	Fn2179(m, 14, 25208322, S)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		o = S
		p = ae
		q = e
		r = u
		s = 6
		goto b
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 14
	f = e
	g = u
	goto a
ab:
	aW = 0
	aX = c + 112
	*(*uint8)(unsafe.Add(a, uint32(aX+ag))) = uint8(aW)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if cc != 47 {
		goto aC
	}
	ah = aW
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	ai = c + 112
	aj = ah
	ak = aX
	goto ac
aC:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = cd + (af ^ -1)
	goto aD
ad:
	m.StepsLeft = b - 1
	Fn2230(m, d, ai)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		o = ai
		p = ag
		q = aj
		r = ak
		s = 7
		goto b
	}
	goto ae
af:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aY != 0 {
		av = aY
		v = E + 1
		aw = f
		D = g
		ax = E
		ay = F
		goto k
	}
	goto ag
ah:
	m.G0 = c + 4368
	goto ai
}
func Fn2517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bM, bN, bO, bP, bQ, r, bR, bS, bT, bU, bV, bW, s, T, aJ int32
	var U, V, W, bX, bY, bZ, b0, b1, b2, b3, e, b4, X, b5, b6, aq int32
	var Y, b7, aK, A, t, aL, aM, ar, b8, B, b9, aN, aO, ca, C, D int32
	var Z, E, cb, F, cc, aP, cd, ce, G, cf, H, aa, cg, aQ, aR, aS int32
	var aT, aU, as, ab, aV, aW, aX, ch, aY, ci, cj, p, ac, aZ, a0, a1 int32
	var ck, I, u, ad, a2, a3, a4, a5, J, a6, ae, a7, af, a8, at, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, cl int32
	var c, au, K, f, g, v, cm, cn, ag, co, cp, ah, cq, cr, bp, cs int32
	var L, ct, cu, cv, N, cw, cx, cy, q, cz, cA, ai, cB, cC, cD, av int32
	var cE, cF, cG, aw, cH, cI, cJ, w, bq, br, bs, aj, ax, cK, cL, O int32
	var cM, cN, cO, ak, cP, al, am, d, cQ, bt, bu, bv, bw, ay, az, cR int32
	var aA, aB, aC, aD, cS, cT, cU, bx, P, by, bz, Q, cV, bA, R, x int32
	var cW, bB, cX, cY, cZ, aE, c0, bC, bD, S, c1, an, bE, aF, aG, c2 int32
	var c3, ao, c4, c5, ap, c6, c7, c8, aH, c9, da, db, dc, dd, bF, bG int32
	var bH, de, df, aI, dg, dh, di, h, i, j, k, l, n, o, dj, dk int32
	var dl, dm, dn, do, y, dp, dq, dr int32
	var bI, bJ, bK, bL int64
	_, _, _, _ = cF, cI, da, dc
	z = 0
	bM = m.G1
	if bM == 2 {
		goto f
	}
	s = l0
	T = l1
	aJ = z
	U = z
	V = z
	W = z
g:
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = z
i:
	b4 = m.G1
	if b4 != 0 {
		goto j
	}
	X = base.B2i32(s == 0)
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	aq = T
	Y = X
m:
	b7 = m.G1
	if Y != 0 {
		goto n
	}
	aK = 1
o:
	if aK != 0 {
		goto p
	}
	as = s
	ab = aq
	aV = Y
	aW = U
	aX = V
q:
	ch = m.G1
	if ch == 0 {
		goto r
	}
	p = as
	ac = ab
	aZ = aV
	a0 = aW
	a1 = aX
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	bd = p
	be = ac
	bf = aZ
	bg = a0
	bh = a1
	bi = W
u:
	bj = bd
	bk = be
	bl = bf
	bm = bg
	bn = bh
	bo = bi
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	c = bj
	au = bk
	K = bl
	f = bm
	g = bn
	v = bo
d:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	ag = au
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	ah = ag
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	L = ah
C:
	ct = m.G1
	if ct == 0 {
		goto D
	}
	N = K
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	q = v
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	ai = L
I:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	av = ai
K:
	cE = m.G1
	if cE == 0 {
		goto L
	}
	bs = av
	aj = N
	ax = q
M:
	cK = m.G1
	if cK == 0 {
		goto N
	}
	O = bs
O:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	ak = ax
Q:
	cP = m.G1
	if cP == 0 {
		goto R
	}
	al = O
	am = aj
	d = ak
b:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	aB = al
	aC = am
	aD = f
T:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	bx = g
V:
	P = aB
	by = aC
	bz = aD
	Q = bx
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto X
	}
	R = by
	x = bz
Y:
	cW = m.G1
	if x != 0 {
		goto Z
	}
	bB = 1
aa:
	if bB != 0 {
		goto ab
	}
	bD = R
	S = Q
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	aF = P
	aG = bD
ae:
	c2 = m.G1
	if c2 == 0 {
		goto af
	}
	ao = c
ag:
	c4 = m.G1
	if c4 == 0 {
		goto ah
	}
	ap = ao
ai:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
	aH = ap
ak:
	c9 = m.G1
	if c9 == 0 {
		goto al
	}
	bG = aH
am:
	bH = bG
an:
	de = m.G1
	if de == 0 {
		goto ao
	}
	aI = bH
ap:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
ar:
	di = m.G1
	if di == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = bR
	T = bW
	aJ = bS
	U = bT
	V = bU
	W = bV
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = o
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 24
	m.StepsLeft = b
	return 0
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	e = b3
	goto i
j:
	X = aJ
	goto k
l:
	if X != 0 {
		bj = s
		bk = T
		bl = X
		bm = U
		bn = V
		bo = W
		goto v
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = T - 1
	Y = base.B2i32(uint32(b6) < 4001)
	goto m
n:
	aK = b7
	goto o
p:
	A = s
	t = aq
	aL = Y
	aM = U
	ar = V
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if b8 == 0 {
		goto au
	}
	C = A
	D = aL
	Z = aM
	E = ar
av:
	cb = m.G1
	if cb == 0 {
		goto aw
	}
	F = Z
ax:
	cc = m.G1
	aP = 0
	if base.B2i32(cc == aP)|base.B2i32(e == aP) != 0 {
		goto ay
	}
	G = C
az:
	cf = m.G1
	if cf == 0 {
		goto aA
	}
	H = G
	aa = F
e:
	cg = m.G1
	if cg == 0 {
		goto aB
	}
	aT = t
	aU = D
aC:
	as = H
	ab = aT
	aV = aU
	aW = aa
	aX = E
	goto q
au:
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b9 = base.B2i32(B == 0)
	if B == 0 {
		p = A
		ac = t
		aZ = B
		a0 = b9
		a1 = ar
		goto s
	}
	aN = base.I32_div_u_s(t, B)
	aO = aN<<2 + A
	ca = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	C = ca
	D = B
	Z = aO
	E = aN
	goto av
aw:
	if C != 0 {
		H = C
		aa = Z
		goto e
	}
	F = Z + 12
	goto ax
ay:
	m.StepsLeft = b - 1
	cd = Fn2516(m, D)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		h = C
		i = t
		j = D
		k = F
		l = E
		n = W
		o = 0
		goto a
	}
	G = cd
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		H = G
		aa = F
		goto e
	}
	m.StepsLeft = b
	return 7
aB:
	aQ = t - D*E
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	aS = base.B2i32(4000 < uint32(aR))
	if 4000 < uint32(aR) {
		A = H
		t = aQ
		aL = aS
		aM = aa
		ar = E
		goto at
	}
	aT = aQ
	aU = aS
	goto aC
r:
	aY = int32(uint32(ab)>>3) + as
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+12)))
	cj = int32(int64(ci) | int64(int32(1)<<(uint(ab&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aY)+12)) = uint8(cj)
	m.StepsLeft = b
	return 0
t:
	I = ac + 1
	u = p + 12
	ad = base.I32_rem_u_s(ac, int32(125))
	a2 = *(*int32)(unsafe.Add(a, uint32(u+ad<<2)))
	if a2 != 0 {
		goto aD
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a8 = base.B2i32(124 <= uint32(af))
	if 124 <= uint32(af) {
		c = p
		au = ad
		K = af
		f = u
		g = I
		v = a8
		goto d
	}
	at = ad
	a9 = af
	ba = a8
aE:
	bb = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bb
	bc = u + at<<2
	*(*int32)(unsafe.Add(a, uint32(bc))) = I
	bd = bc
	be = at
	bf = bb
	bg = u
	bh = I
	bi = ba
	goto u
aD:
	a3 = ad
	a4 = a2
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == I {
		goto aG
	}
	a5 = a3 + 1
	if 124 < uint32(a5) {
		goto aH
	}
	J = a5
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(u+J<<2)))
	if a6 != 0 {
		a3 = J
		a4 = a6
		goto aF
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = base.B2i32(uint32(ae) < 62)
	if uint32(ae) < 62 {
		at = J
		a9 = ae
		ba = a7
		goto aE
	}
	c = p
	au = J
	K = ae
	f = u
	g = I
	v = a7
	goto d
aG:
	m.StepsLeft = b
	return 0
aH:
	J = 0
	goto aI
w:
	m.StepsLeft = b
	return 0
x:
	cn = *(*int32)(unsafe.Add(a, _consts[22]))
	ag = base.B2i32(cn == 0)
	goto y
z:
	if ag != 0 {
		bs = ag
		aj = K
		ax = v
		goto M
	}
	cp = *(*int32)(unsafe.Add(a, _consts[23]))
	ah = cp
	goto A
B:
	m.StepsLeft = b - 1
	cr = m.T0[ah].(func(*base.Module, int32) int32)(m, 500)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cs = m.G1
	if cs == bp {
		h = c
		i = ah
		j = K
		k = f
		l = g
		n = v
		o = bp
		goto a
	}
	L = cr
	goto C
D:
	cu = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(cu) <= 499 {
		goto aJ
	}
aK:
	bI = *(*int64)(unsafe.Add(a, _consts[25]))
	if bI <= 0 {
		goto c
	}
	bJ = base.I64_extend_i32_s(L)
	bK = int64(*(*uint32)(unsafe.Add(a, _consts[26])))
	if bI-bJ <= bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
c:
	cv = *(*int32)(unsafe.Add(a, _consts[28]))
	N = cv
	goto E
aJ:
	*(*int32)(unsafe.Add(a, _consts[24])) = 500
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	bL = *(*int64)(unsafe.Add(a, _consts[29]))
	if bL == 0 {
		goto c
	}
	if bK < bL-bJ {
		goto c
	}
	m.StepsLeft = b
	return 7
F:
	m.StepsLeft = b - 1
	cx = m.T0[N].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = c
		i = L
		j = N
		k = f
		l = g
		n = v
		o = 2
		goto a
	}
	q = cx
	goto G
H:
	if q != 0 {
		cA = *(*int32)(unsafe.Add(a, _consts[30]))
		ai = cA
		goto I
	}
	m.StepsLeft = b
	return 7
J:
	m.StepsLeft = b - 1
	cC = m.T0[ai].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = c
		i = ai
		j = N
		k = f
		l = g
		n = q
		o = 3
		goto a
	}
	av = cC
	goto K
L:
	cF = 28479688
	cG = *(*int32)(unsafe.Add(a, _consts[26]))
	aw = cG + av
	*(*int32)(unsafe.Add(a, _consts[26])) = aw
	cH = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(cH) < uint32(aw) {
		goto aM
	}
aN:
	cI = 28479724
	cJ = *(*int32)(unsafe.Add(a, _consts[32]))
	w = cJ + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = w
	bq = *(*int32)(unsafe.Add(a, _consts[33]))
	br = base.B2i32(uint32(w) <= uint32(bq))
	if uint32(w) <= uint32(bq) {
		al = w
		am = br
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = w
	al = w
	am = br
	d = q
	goto b
aM:
	*(*int32)(unsafe.Add(a, _consts[31])) = aw
	goto aN
N:
	cL = *(*int32)(unsafe.Add(a, _consts[28]))
	O = cL
	goto O
P:
	m.StepsLeft = b - 1
	cN = m.T0[O].(func(*base.Module, int32) int32)(m, 500)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		h = c
		i = O
		j = aj
		k = f
		l = g
		n = ax
		o = 4
		goto a
	}
	ak = cN
	goto Q
R:
	if ak != 0 {
		al = O
		am = aj
		d = ak
		goto b
	}
	m.StepsLeft = b
	return 7
S:
	bt = 500
	base.MemoryCopy(m, d, f, bt)
	base.MemoryFill(m, f, int32(0), bt)
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = 125
	bw = base.I32_div_u_s(bu, bv)
	ay = bw + base.B2i32(bw*bv != bu)
	az = 4000
	cR = base.B2i32(uint32(az) < uint32(ay))
	if uint32(az) < uint32(ay) {
		goto aO
	}
	aA = az
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	aB = 0
	aC = aA
	aD = cR
	goto T
aO:
	aA = ay
	goto aP
U:
	m.StepsLeft = b - 1
	cT = Fn2517(m, c, g)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		h = c
		i = aB
		j = aC
		k = aD
		l = g
		n = d
		o = 5
		goto a
	}
	bx = cT
	goto V
X:
	bA = *(*int32)(unsafe.Add(a, uint32(P+d)))
	R = bA
	x = base.B2i32(bA == 0)
	goto Y
Z:
	bB = cW
	goto aa
ab:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 6) != 0 {
		goto aQ
	}
	aE = R
aR:
	c0 = m.G1
	if c0 != 0 {
		goto aS
	}
	bC = aE | Q
aT:
	bD = aE
	S = bC
	goto ac
aQ:
	m.StepsLeft = b - 1
	cY = Fn2517(m, c, R)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = c
		i = P
		j = R
		k = x
		l = Q
		n = d
		o = 6
		goto a
	}
	aE = cY
	goto aR
aS:
	bC = Q
	goto aT
ad:
	an = P + 4
	bE = base.B2i32(an != 500)
	if an != 500 {
		P = an
		by = bE
		bz = x
		Q = S
		goto W
	}
	aF = an
	aG = bE
	goto ae
af:
	c3 = *(*int32)(unsafe.Add(a, _consts[22]))
	ao = base.B2i32(c3 == 0)
	goto ag
ah:
	if ao != 0 {
		bH = ao
		goto an
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[30]))
	ap = c5
	goto ai
aj:
	m.StepsLeft = b - 1
	c7 = m.T0[ap].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		h = ap
		i = aF
		j = aG
		k = x
		l = S
		n = d
		o = 7
		goto a
	}
	aH = c7
	goto ak
al:
	da = 28479688
	db = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = db - aH
	dc = 28479724
	dd = *(*int32)(unsafe.Add(a, _consts[32]))
	bF = dd - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bF
	bG = bF
	goto am
ao:
	df = *(*int32)(unsafe.Add(a, _consts[34]))
	aI = df
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = aI
		i = aF
		j = aG
		k = x
		l = S
		n = d
		o = 8
		goto a
	}
	goto ar
as:
	m.StepsLeft = b
	return S
}
func Fn2639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, bW, bX, bY, bZ, b0, d, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, Q, i, g, R, a8, a9, L, S, aB, N, T, U int32
	var O, ce, cf, cg, ch, ci, cj, ck, n, cl, cm, ba, b, V, cn, bb int32
	var bc, bd, be, W, aC, X, co, Y, cp, bf, cq, cr, aD, cs, bg, o int32
	var j, Z, aa, ct, cu, ab, cv, bh, cw, cx, bi, cy, ac, cz, bj, bk int32
	var cA, aE, bl, ad, aF, aG, k, cB, bm, bn, l, e, bo, bp, u, p int32
	var bq, q, cC, cD, cE, br, cF, cG, bs, bt, r, aH, aI, cH, cI, ae int32
	var af, cJ, cK, cL, aJ, bu, cM, cN, bv, cO, bw, cP, v, ag, aK, cQ int32
	var ah, ai, cR, cS, cT, aj, ak, cU, aL, al, am, bx, an, s, aM, aN int32
	var by, cV, cW, bz, ao, aO, cX, ap, aq, cY, cZ, c0, ar, as, c1, aP int32
	var aQ, at, bA, bB, bC, bD, P, bE, aR, aS, c2, c3, c4, c5, w, au int32
	var x, y, z, c6, bF, av, bG, aT, aU, aV, c7, aW, aX, aY, aw, aZ int32
	var a0, ax, a1, c8, ay, bH, bI, a2, a3, bJ, bK, bL, c9, az, da, db int32
	var dc, a4, bM, bN, bO, bP, bQ, a5, bR, aA, a6, dd, de, df, bS, bT int32
	var dg, bU, a7, dh, bV, t, di, A, B, C, D, E, F, G, H, I int32
	var J, K, dj, dk, dl, dm, dn, do, f, dp, dq, dr int32
	h = 0
	bW = m.G1
	if bW == 2 {
		goto f
	}
	Q = l0
	i = l1
	g = l2
	R = l3
	a8 = h
	a9 = h
	L = h
	S = h
	aB = h
	N = h
	T = h
	U = h
	O = h
g:
	ce = m.G1
	if ce == 2 {
		goto h
	}
	n = h
i:
	cl = m.G1
	if cl == 0 {
		goto j
	}
	b = a8
	V = a9
k:
	cn = m.G1
	if cn == 0 {
		goto l
	}
	W = Q
	aC = R
	X = aB
m:
	co = m.G1
	if co == 0 {
		goto n
	}
	Y = S
o:
	cp = m.G1
	bf = 0
	if base.B2i32(cp == bf)|base.B2i32(n == bf) != 0 {
		goto p
	}
q:
	cr = m.G1
	if cr == 0 {
		t = Y
		goto a
	}
	aD = Y
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	o = W
	j = aC
	Z = aD
	aa = X
t:
	ct = m.G1
	if ct == 0 {
		goto u
	}
	ab = V
v:
	cv = m.G1
	if ab != 0 {
		goto w
	}
	bh = 1
x:
	if bh != 0 {
		goto y
	}
	bk = Z
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	ad = ab
	aF = bk
	aG = T
	k = U
B:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	bm = aa
	bn = aG
	l = O
D:
	e = o
	bo = ad
	bp = L
	u = aF
	p = bm
	bq = N
	q = bn
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cC = m.G1
	if cC == 0 {
		goto F
	}
	r = bo
	aH = bp
	aI = bq
G:
	cH = m.G1
	if cH == 0 {
		goto H
	}
	ae = aH
	af = aI
I:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 2) != 0 {
		goto J
	}
K:
	cL = m.G1
	if cL == 0 {
		goto L
	}
	v = r
	ag = ae
	aK = af
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	ah = e
	ai = u
O:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
Q:
	cT = m.G1
	if cT == 0 {
		t = ai
		goto a
	}
	aj = ah
	ak = ai
R:
	cU = m.G1
	if cU == 0 {
		goto S
	}
	an = aj
	s = v
	aM = ag
	aN = ak
	by = aK
T:
	cV = m.G1
	if cV == 0 {
		goto U
	}
	ao = aM
	aO = by
V:
	cX = m.G1
	if cX == 0 {
		goto W
	}
	ap = an
	aq = aN
X:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(n == 4) != 0 {
		goto Y
	}
Z:
	c0 = m.G1
	if c0 == 0 {
		t = aq
		goto a
	}
	ar = ap
	as = aq
aa:
	c1 = m.G1
	if c1 == 0 {
		goto ab
	}
	bD = ar
	P = s
	bE = ao
	aR = as
	aS = aO
ac:
	c2 = m.G1
	if c2 == 0 {
		goto ad
	}
	w = bD
	au = P
	x = bE
	y = aR
	z = aS
c:
	c6 = m.G1
	if c6 == 0 {
		goto ae
	}
	aT = au
	aU = p
	aV = q
af:
	c7 = m.G1
	if c7 == 0 {
		ay = w
		bH = aT
		bI = x
		a2 = y
		a3 = aU
		bJ = z
		bK = aV
		bL = l
		goto ag
	}
	aW = w
	aX = aT
	aY = x
	aw = y
	aZ = aU
	a0 = z
	ax = aV
	a1 = l
d:
	c8 = m.G1
	if base.B2i32(c8 == 0)&base.B2i32(ax != k) != 0 {
		t = aw
		goto a
	}
	ay = aW
	bH = aX
	bI = aY
	a2 = aw
	a3 = aZ
	bJ = a0
	bK = ax
	bL = a1
ag:
	c9 = m.G1
	if c9 != 0 {
		goto ah
	}
	az = base.B2i32(j != 5)
ai:
	da = m.G1
	if da == 0 {
		goto aj
	}
	a5 = ay
	bR = az
	aA = a2
	a6 = a3
ak:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(n == 5) != 0 {
		goto al
	}
am:
	df = m.G1
	if df == 0 {
		t = aA
		goto a
	}
	bS = aA
	bT = a6
an:
	dg = m.G1
	if dg == 0 {
		goto ao
	}
ap:
	a7 = bS
e:
	dh = m.G1
	if dh != 0 {
		goto aq
	}
	bV = 0
ar:
	t = bV
a:
	di = m.G1
	if di == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 52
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
	cc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = b1
	i = cd
	g = b2
	R = b3
	a8 = b4
	a9 = b5
	L = b6
	S = b7
	aB = b8
	N = b9
	T = ca
	U = cb
	O = cc
	goto g
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = K
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = J
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 52
	m.StepsLeft = c
	return 0
h:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	n = ck
	goto i
j:
	cm = m.G0
	ba = cm - 96
	m.G0 = ba
	b = ba
	V = base.B2i32(R != 4)
	goto k
l:
	if V != 0 {
		o = Q
		j = R
		Z = S
		aa = aB
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = 16711935
	be = base.I32_rotr(bc&bd, int32(8))
	W = base.B2i32(i == be|base.I32_rotr(bc, int32(24))&bd)
	aC = be
	X = bb
	goto m
n:
	if W != 0 {
		aD = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 78049
	*(*int32)(unsafe.Add(a, uint32(b))) = 25227700
	Y = 11
	goto o
p:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, b)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		A = W
		B = aC
		C = V
		D = L
		E = Y
		F = X
		G = N
		H = T
		I = U
		J = O
		K = 0
		goto b
	}
	goto q
s:
	bg = 16711935
	*(*int32)(unsafe.Add(a, uint32(X))) = base.I32_rotr(g, int32(24))&bg | base.I32_rotr(g&bg, int32(8))
	a7 = aD
	goto e
u:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ab = cu
	goto v
w:
	bh = cv
	goto x
y:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(n == 1) != 0 {
		goto at
	}
	ac = Z
au:
	cz = m.G1
	if ac != 0 {
		goto av
	}
	bj = 1
aw:
	if bj == 0 {
		t = ac
		goto a
	}
	bk = ac
	goto z
at:
	m.StepsLeft = c - 1
	cx = Fn2640(m, o)
	a = m.M
	c = m.StepsLeft
	bi = 1
	cy = m.G1
	if cy == bi {
		A = o
		B = j
		C = ab
		D = L
		E = Z
		F = aa
		G = N
		H = T
		I = U
		J = O
		K = bi
		goto b
	}
	ac = cx
	goto au
av:
	bj = cz
	goto aw
A:
	aE = 0
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(o)+24)))
	ad = base.B2i32(bl == aE)
	aF = aE
	aG = aE
	k = bl
	goto B
C:
	if ad != 0 {
		aW = o
		aX = ad
		aY = L
		aw = aF
		aZ = aa
		a0 = N
		ax = aG
		a1 = O
		goto d
	}
	bm = 1
	bn = 0
	l = base.B2i32(j != 3)
	goto D
F:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+64))
	br = p + cE
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(br-1))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = cD & (cF<<8 | cG)
	bt = *(*int32)(unsafe.Add(a, uint32(e)+56))
	r = bs + bt
	aH = bs
	aI = bt
	goto G
H:
	if l != 0 {
		an = e
		s = r
		aM = aH
		aN = u
		by = aI
		goto T
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+80))
	ae = b + 72
	af = cI
	goto I
J:
	m.StepsLeft = c - 1
	m.T0[af].(func(*base.Module, int32, int32, int32))(m, e, r, ae)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		A = e
		B = j
		C = r
		D = ae
		E = u
		F = p
		G = af
		H = q
		I = k
		J = l
		K = 2
		goto b
	}
	goto K
L:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cM = base.B2i32(uint32(bu) <= uint32(aJ))
	if uint32(bu) <= uint32(aJ) {
		w = e
		au = r
		x = cM
		y = u
		z = aJ
		goto c
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+90)))
	bv = r + cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bw = *(*int32)(unsafe.Add(a, uint32(cO)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+56))
	v = bv
	ag = base.B2i32(uint32(bv) <= uint32(bw+cP))
	aK = bw
	goto M
N:
	if ag != 0 {
		aj = e
		ak = u
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 78068
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25227700
	ah = b + 32
	ai = 11
	goto O
P:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, ah)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		A = ah
		B = j
		C = v
		D = ag
		E = ai
		F = p
		G = aK
		H = q
		I = k
		J = l
		K = 3
		goto b
	}
	goto Q
S:
	aL = v - 4
	al = *(*int32)(unsafe.Add(a, uint32(aL)))
	am = 16711935
	bx = base.B2i32(base.I32_rotr(al&am, int32(8))|base.I32_rotr(al, int32(24))&am == i)
	if base.I32_rotr(al&am, int32(8))|base.I32_rotr(al, int32(24))&am == i {
		bD = aj
		P = v
		bE = bx
		aR = ak
		aS = aL
		goto ac
	}
	w = aj
	au = v
	x = bx
	y = ak
	z = aL
	goto c
U:
	cW = *(*int32)(unsafe.Add(a, uint32(an)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(cW)+40))
	ao = base.B2i32(uint32(aM+4) <= uint32(bz))
	aO = bz
	goto V
W:
	if ao != 0 {
		ar = an
		as = aN
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 78077
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25227700
	ap = b + 48
	aq = 11
	goto X
Y:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, ap)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		A = ap
		B = j
		C = s
		D = ao
		E = aq
		F = p
		G = aO
		H = q
		I = k
		J = l
		K = 4
		goto b
	}
	goto Z
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = 16711935
	at = base.I32_rotr(aP&aQ, int32(8))
	bA = base.B2i32(at|base.I32_rotr(aP, int32(24))&aQ != i)
	if at|base.I32_rotr(aP, int32(24))&aQ != i {
		w = ar
		au = s
		x = bA
		y = as
		z = at
		goto c
	}
	bB = 16711935
	bC = base.I32_rotr(g, int32(24))&bB | base.I32_rotr(g&bB, int32(8))
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	aW = ar
	aX = s
	aY = bA
	aw = as
	aZ = bC
	a0 = at
	ax = q
	a1 = l
	goto d
ad:
	*(*uint8)(unsafe.Add(a, uint32(P-1))) = uint8(g)
	c3 = int32(uint32(g) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(P-3))) = uint8(c3)
	c4 = int32(uint32(g) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(c4)
	c5 = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(P-2))) = uint8(c5)
	a7 = aR
	goto e
ae:
	bF = p + 2
	av = q + 1
	bG = base.B2i32(k != av)
	if k != av {
		e = w
		bo = bG
		bp = x
		u = y
		p = bF
		bq = z
		q = av
		goto E
	}
	aT = bG
	aU = bF
	aV = av
	goto af
ah:
	az = j
	goto ai
aj:
	if az == 0 {
		goto ax
	}
	bP = az
	bQ = a3
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78089
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25227700
	a5 = b + 16
	bR = bP
	aA = 11
	a6 = bQ
	goto ak
ax:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+9)))
	dc = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	a4 = db + dc
	bM = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	bN = 16711935
	bO = base.I32_rotr(bM&bN, int32(8))
	if i == bO|base.I32_rotr(bM, int32(24))&bN {
		bS = a2
		bT = a4
		goto an
	}
	bP = bO
	bQ = a4
	goto ay
al:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, a5)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		A = a5
		B = bR
		C = bH
		D = bI
		E = aA
		F = a6
		G = bJ
		H = bK
		I = k
		J = bL
		K = 5
		goto b
	}
	goto am
ao:
	bU = 16711935
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = base.I32_rotr(g, int32(24))&bU | base.I32_rotr(g&bU, int32(8))
	goto ap
aq:
	bV = a7
	goto ar
as:
	m.G0 = b + 96
	m.StepsLeft = c
	return t
}
func Fn2797(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var p, aO, aP, aQ, aR, aS, l, aT, aU, aV, aW, aX, e, n, A, B int32
	var C, aY, aZ, a0, a1, a2, a3, a4, D, a5, a6, E, F, t, u, d int32
	var a7, b, G, H, I, J, K, L, N, O, g, P, a8, v, a9, c int32
	var Q, R, S, T, U, V, W, X, h, Y, Z, aa, q, ab, ba, r int32
	var bb, ac, ad, bc, bd, s, be, bf, w, ae, af, bg, ag, ah, ai, aj int32
	var ak, al, am, an, x, bh, ao, ap, bi, bj, bk, bl, bm, bn, bo, o int32
	var bp, bq, br int32
	var bs, y, aq, ar, as, at, au, av, aw, ax, bt, i, bu, z, ay, az int64
	var aA, aB, aC, aD, aE, aF, bv, j, bw, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, bx, k int64
	p = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	e = l0
	n = l1
	A = p
	B = p
	C = p
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	D = p
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	y = 0
	t = A
	u = B
	d = C
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	Z = t
	aa = u
m:
	q = Z
	ab = aa
n:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ba = m.G1
	if ba != 0 {
		goto o
	}
	r = d + 12
p:
	bb = m.G1
	ac = 0
	if base.B2i32(bb == ac)|base.B2i32(D == ac) != 0 {
		goto q
	}
	s = r
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	af = s
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
v:
	x = af
d:
	bh = m.G1
	if bh != 0 {
		goto w
	}
	ao = 0
x:
	ap = ao
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aT
	n = aX
	A = aU
	B = aV
	C = aW
	goto g
A:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = d
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 20
	m.StepsLeft = f
	return 0
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	D = a4
	goto i
j:
	a6 = m.G0
	E = a6 - 32
	m.G0 = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bs = *(*int64)(unsafe.Add(a, uint32(e)))
	y = bs
	t = F
	u = base.B2i32(F == 0)
	d = E
	goto k
l:
	if u == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+40))
	z = base.I64_rem_s(y, base.I64_extend_i32_s(P))
	a8 = base.B2i32(z == 0)
	if z == 0 {
		Y = a8
		goto e
	}
	v = base.I32_wrap_i64(z)
	if P-v < 9 {
		Y = v
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c = a9 + v
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ay = base.I64_extend_i32_u(Q) & 255
	if 0 <= Q {
		j = ay
		h = c
		goto a
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	az = base.I64_extend_i32_u(R)&255 ^ ay<<7
	if R < 0 {
		goto C
	}
	j = az & 16383
	h = c + 1
a:
	*(*int64)(unsafe.Add(a, uint32(n))) = j
	bw = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bw + base.I64_extend_i32_u((h-c+1)&255)
	x = h
	goto d
B:
	b = t + base.I32_wrap_i64(y)
	G = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	aq = base.I64_extend_i32_u(G) & 255
	if 0 <= G {
		i = aq
		g = b
		goto b
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	ar = base.I64_extend_i32_u(H)&255 ^ aq<<7
	if H < 0 {
		goto D
	}
	i = ar & 16383
	g = b + 1
b:
	*(*int64)(unsafe.Add(a, uint32(n))) = i
	bu = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bu + base.I64_extend_i32_u((g-b+1)&255)
	x = g
	goto d
D:
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	as = base.I64_extend_i32_u(I)&255 ^ ar<<7
	if !(I < 0) {
		i = as ^ 2113536
		g = b + 2
		goto b
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	at = base.I64_extend_i32_u(J)&255 ^ as<<7 ^ 270548992
	if 0 <= J {
		i = at
		g = b + 3
		goto b
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	au = base.I64_extend_i32_u(K)&255 ^ at<<7 ^ 16384
	if 0 <= K {
		i = au
		g = b + 4
		goto b
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	av = base.I64_extend_i32_u(L)&255 ^ au<<7 ^ 16384
	if 0 <= L {
		i = av
		g = b + 5
		goto b
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	aw = base.I64_extend_i32_u(N)&255 ^ av<<7 ^ 16384
	if 0 <= N {
		i = aw
		g = b + 6
		goto b
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	ax = base.I64_extend_i32_u(O)&255 ^ aw<<7 ^ 16384
	if 0 <= O {
		i = ax
		g = b + 7
		goto b
	}
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	i = bt | ax<<8 ^ 32768
	g = b + 8
	goto b
e:
	Z = 0
	aa = Y
	goto m
C:
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	aA = base.I64_extend_i32_u(S)&255 ^ az<<7
	if !(S < 0) {
		j = aA ^ 2113536
		h = c + 2
		goto a
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	aB = base.I64_extend_i32_u(T)&255 ^ aA<<7 ^ 270548992
	if 0 <= T {
		j = aB
		h = c + 3
		goto a
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	aC = base.I64_extend_i32_u(U)&255 ^ aB<<7 ^ 16384
	if 0 <= U {
		j = aC
		h = c + 4
		goto a
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	aD = base.I64_extend_i32_u(V)&255 ^ aC<<7 ^ 16384
	if 0 <= V {
		j = aD
		h = c + 5
		goto a
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	aE = base.I64_extend_i32_u(W)&255 ^ aD<<7 ^ 16384
	if 0 <= W {
		j = aE
		h = c + 6
		goto a
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aF = base.I64_extend_i32_u(X)&255 ^ aE<<7 ^ 16384
	if 0 <= X {
		j = aF
		h = c + 7
		goto a
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	j = bv | aF<<8 ^ 32768
	h = c + 8
	goto a
o:
	r = ab
	goto p
q:
	ad = 1
	m.StepsLeft = f - 1
	bc = Fn2798(m, e, ad, r)
	a = m.M
	f = m.StepsLeft
	bd = m.G1
	if bd == ad {
		goto A
	}
	s = bc
	goto r
s:
	if s != 0 {
		ap = s
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	*(*uint8)(unsafe.Add(a, uint32(d+16|q&15))) = uint8(w)
	ae = base.B2i32(w < 0)
	if w < 0 {
		q = q + 1
		ab = ae
		goto n
	}
	af = ae
	goto t
u:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	aG = base.I64_extend_i32_u(ag) & 255
	if 0 <= ag {
		k = aG
		goto c
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+17)))
	aH = base.I64_extend_i32_u(ah)&255 ^ aG<<7
	if ah < 0 {
		goto E
	}
	k = aH & 16383
c:
	*(*int64)(unsafe.Add(a, uint32(n))) = k
	goto v
E:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d)+18)))
	aI = base.I64_extend_i32_u(ai)&255 ^ aH<<7
	if !(ai < 0) {
		k = aI ^ 2113536
		goto c
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(d)+19)))
	aJ = base.I64_extend_i32_u(aj)&255 ^ aI<<7 ^ 270548992
	if 0 <= aj {
		k = aJ
		goto c
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d)+20)))
	aK = base.I64_extend_i32_u(ak)&255 ^ aJ<<7 ^ 16384
	if 0 <= ak {
		k = aK
		goto c
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(d)+21)))
	aL = base.I64_extend_i32_u(al)&255 ^ aK<<7 ^ 16384
	if 0 <= al {
		k = aL
		goto c
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(d)+22)))
	aM = base.I64_extend_i32_u(am)&255 ^ aL<<7 ^ 16384
	if 0 <= am {
		k = aM
		goto c
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(d)+23)))
	aN = base.I64_extend_i32_u(an)&255 ^ aM<<7 ^ 16384
	if 0 <= an {
		k = aN
		goto c
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	k = bx | aN<<8 ^ 32768
	goto c
w:
	ao = x
	goto x
z:
	m.G0 = d + 32
	m.StepsLeft = f
	return ap
}
func Fn2803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, bh, bi, bj, bk, bl, g, bm, bn, bo, bp, bq, br, bs, aE, d int32
	var v, aj, G, H, ak, bt, bu, bv, bw, bx, by, bz, f, bA, aF, I int32
	var bB, bC, J, bD, K, bE, aG, L, bF, al, w, aH, aI, aJ, aK, am int32
	var aL, aM, aN, an, aO, aP, bG, D, aQ, x, bH, ao, aR, bI, aS, bJ int32
	var aT, ap, N, aU, aq, O, aV, ar, as, at, P, aW, Q, R, aX, bK int32
	var aY, au, S, r, bL, aZ, bM, bN, c, bO, bP, T, bQ, bR, a0, bS int32
	var y, bT, bU, U, bV, bW, V, bX, bY, bZ, av, b0, b1, b2, b3, b4 int32
	var a1, a2, a3, aw, b5, b6, W, b7, b8, b9, ax, X, ca, cb, a4, a5 int32
	var a6, a7, Y, z, h, s, cc, cd, Z, ce, cf, aa, cg, ch, ci, A int32
	var cj, ck, cl, ab, cm, cn, co, i, cp, cq, ac, cr, cs, ct, ay, cu int32
	var cv, cw, az, cx, cy, cz, aA, cA, a8, a9, cB, cC, ad, cD, cE, cF int32
	var ae, cG, ba, aB, cH, bb, bc, bd, cI, e, cJ, aC, cK, j, k, l int32
	var n, o, cL, cM, cN, cO, cP, cQ, p, cR, cS, cT int32
	var cU, E, af, cV, B, t, cW, C, aD, be, F, bf, ag, ah, bg, u int64
	var cX, q int64
	_, _, _, _, _ = b1, b3, cb, cv, cy
	ai = 0
	bh = m.G1
	if bh == 2 {
		goto k
	}
	aE = l0
	d = l1
	v = l2
	aj = l3
	G = l4
	H = ai
	E = 0
	ak = ai
l:
	bt = m.G1
	if bt == 2 {
		goto m
	}
	f = ai
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	I = aE
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	au = I
	S = H
	af = E
	r = ak
r:
	bL = m.G1
	aZ = 0
	if base.B2i32(bL == aZ)|base.B2i32(f == aZ) != 0 {
		goto s
	}
	c = au
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	T = S
	B = af
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	y = T
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	U = d
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	V = U
B:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	av = y
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	a2 = V
F:
	a3 = a2
	aw = av
G:
	b5 = m.G1
	if b5 == 0 {
		goto H
	}
	W = a3
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	ax = W
	X = aw
M:
	ca = m.G1
	if ca == 0 {
		goto N
	}
	Y = c
	z = ax
	h = X
	C = B
	s = r
d:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	Z = Y
P:
	ce = m.G1
	if ce == 0 {
		goto Q
	}
	aa = Z
R:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	A = aa
T:
	cj = m.G1
	if cj == 0 {
		goto U
	}
	ab = z
	ah = C
V:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	i = A
X:
	cp = m.G1
	if cp == 0 {
		goto Y
	}
	ac = ab
Z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	ay = ac
ab:
	cu = m.G1
	if cu == 0 {
		goto ac
	}
	a8 = i
	a9 = ay
	bg = ah
ad:
	cB = m.G1
	if cB == 0 {
		goto ae
	}
	ad = a8
af:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	ae = ad
ah:
	cG = m.G1
	if ae != 0 {
		goto ai
	}
	ba = 1
aj:
	if ba == 0 {
		e = ae
		goto e
	}
	aB = ae
h:
	cH = m.G1
	if cH != 0 {
		goto ak
	}
	bb = 7
al:
	bc = aB
	bd = bb
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	e = bc
e:
	cJ = m.G1
	if cJ == 0 {
		goto ao
	}
ap:
	aC = e
i:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 36
	bl = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cU = *(*int64)(unsafe.Add(a, uint32(g)+24))
	br = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = bm
	d = bs
	v = bn
	aj = bo
	G = bp
	H = bq
	E = cU
	ak = br
	goto l
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = o
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = n
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 36
	m.StepsLeft = b
	return 0
m:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto n
o:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	I = base.B2i32(d == aF)
	goto p
q:
	if I != 0 {
		Y = I
		z = d
		h = H
		C = E
		s = ak
		goto d
	}
	if d&3 == 0 {
		w = d
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bC == 0 {
		goto ar
	}
	J = d + 1
	if J&3 == 0 {
		w = J
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bD == 0 {
		D = J
		goto c
	}
	K = d + 2
	if K&3 == 0 {
		w = K
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bE == 0 {
		D = K
		goto c
	}
	aG = 3
	L = d + aG
	if L&aG == 0 {
		w = L
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bF == 0 {
		D = L
		goto c
	}
	al = d + 4
	if al&3 != 0 {
		D = al
		goto c
	}
	w = al
b:
	aH = w - 5
	aI = w - 4
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 4
	aK = aH + aJ
	am = aI + aJ
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	aM = -2139062144
	if (16843008-aL|aL)&aM == aM {
		aH = aK
		aI = am
		goto as
	}
	aN = aK
	an = am
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 1
	aP = aN + aO
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bG != 0 {
		aN = aP
		an = an + aO
		goto at
	}
	D = aP
c:
	aQ = D - d
au:
	x = aQ & 1073741823
	bH = base.B2i32(uint32(x) < 2)
	if uint32(x) < 2 {
		Y = bH
		z = d
		h = H
		C = E
		s = x
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aR = base.B2i32(ao == 92)
	if aR == 0 {
		goto av
	}
aw:
	aS = *(*int32)(unsafe.Add(a, _consts[35]))
	if aS <= 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[36]))
	aT = aS
	ap = bJ
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(ap)))
	aU = *(*int32)(unsafe.Add(a, uint32(N)+52))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if O == 0 {
		Q = aq
		R = O
		goto f
	}
	if aq != O {
		Q = aq
		R = O
		goto f
	}
	aV = 1
	ar = aU + aV
	as = d + aV
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if P == 0 {
		Q = at
		R = P
		goto f
	}
	aW = 1
	if at == P {
		ar = ar + aW
		as = as + aW
		goto ay
	}
	Q = at
	R = P
f:
	if R-Q != 0 {
		goto az
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)+48))
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = bK + 1
	aC = N
	goto i
ar:
	aQ = 0
	goto au
av:
	bI = base.B2i32(ao != 47)
	if ao != 47 {
		Y = bI
		z = d
		h = aR
		C = E
		s = x
		goto d
	}
	goto aw
j:
	aY = x + 59
	au = aY
	S = 7
	af = base.I64_extend_i32_u(aY)
	r = x
	goto r
az:
	aX = aT - 1
	if aX != 0 {
		aT = aX
		ap = ap + 4
		goto ax
	}
	goto j
s:
	m.StepsLeft = b - 1
	bM = Fn2194(m, af)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		j = au
		k = d
		l = S
		q = af
		n = r
		o = 0
		goto a
	}
	c = bM
	goto t
u:
	if c == 0 {
		bc = c
		bd = S
		goto am
	}
	cV = int64(*(*int32)(unsafe.Add(a, _consts[35])))
	bP = *(*int32)(unsafe.Add(a, _consts[36]))
	T = bP
	B = cV<<2 + 4
	goto v
w:
	m.StepsLeft = b - 1
	bR = Fn2197(m, T, B)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bS = m.G1
	if bS == a0 {
		j = c
		k = d
		l = T
		q = B
		n = r
		o = a0
		goto a
	}
	y = bR
	goto x
y:
	if y != 0 {
		ax = d
		X = y
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, _consts[22]))
	U = base.B2i32(bU == 0)
	goto z
A:
	if U != 0 {
		a3 = U
		aw = y
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, _consts[30]))
	V = bW
	goto B
C:
	m.StepsLeft = b - 1
	bY = m.T0[V].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		j = c
		k = V
		l = y
		q = B
		n = r
		o = 2
		goto a
	}
	av = bY
	goto D
E:
	b1 = 28479688
	b2 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = b2 - av
	b3 = 28479724
	b4 = *(*int32)(unsafe.Add(a, _consts[32]))
	a1 = b4 - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = a1
	a2 = a1
	goto F
H:
	b6 = *(*int32)(unsafe.Add(a, _consts[34]))
	W = b6
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		j = c
		k = W
		l = aw
		q = B
		n = r
		o = 3
		goto a
	}
	goto K
L:
	m.StepsLeft = b
	return 7
N:
	cb = 28479960
	a4 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(a4<<2+X))) = c
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, _consts[36])) = X
	a5 = 1
	*(*int32)(unsafe.Add(a, _consts[35])) = a4 + a5
	a6 = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3
	cW = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cW
	a7 = r + a5
	if a7 != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	aC = c
	goto i
aA:
	base.MemoryCopy(m, a6, ax, a7)
	goto aB
O:
	cd = *(*int32)(unsafe.Add(a, _consts[22]))
	Z = base.B2i32(cd == 0)
	goto P
Q:
	if Z != 0 {
		a8 = Z
		a9 = z
		bg = C
		goto ad
	}
	cf = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = cf
	goto R
S:
	m.StepsLeft = b - 1
	ch = m.T0[aa].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = aa
		k = z
		l = h
		q = C
		n = s
		o = 4
		goto a
	}
	A = ch
	goto T
U:
	ck = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(ck) <= 55 {
		goto aC
	}
aD:
	aD = *(*int64)(unsafe.Add(a, _consts[25]))
	if aD <= 0 {
		ag = aD
		goto g
	}
	be = base.I64_extend_i32_s(A)
	F = int64(*(*uint32)(unsafe.Add(a, _consts[26])))
	if aD-be <= F {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
	ag = F
g:
	cl = *(*int32)(unsafe.Add(a, _consts[28]))
	ab = cl
	ah = ag
	goto V
aC:
	*(*int32)(unsafe.Add(a, _consts[24])) = 56
	goto aD
aE:
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	bf = *(*int64)(unsafe.Add(a, _consts[29]))
	if bf == 0 {
		ag = F
		goto g
	}
	if F < bf-be {
		ag = F
		goto g
	}
	aB = A
	goto h
W:
	m.StepsLeft = b - 1
	cn = m.T0[ab].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = A
		k = ab
		l = h
		q = ah
		n = s
		o = 5
		goto a
	}
	i = cn
	goto X
Y:
	if i == 0 {
		aB = i
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, _consts[30]))
	ac = cq
	goto Z
aa:
	m.StepsLeft = b - 1
	cs = m.T0[ac].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		j = i
		k = ac
		l = h
		q = ah
		n = s
		o = 6
		goto a
	}
	ay = cs
	goto ab
ac:
	cv = 28479688
	cw = *(*int32)(unsafe.Add(a, _consts[26]))
	az = cw + ay
	*(*int32)(unsafe.Add(a, _consts[26])) = az
	cx = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(cx) < uint32(az) {
		goto aF
	}
aG:
	cy = 28479724
	cz = *(*int32)(unsafe.Add(a, _consts[32]))
	aA = cz + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aA
	cA = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(aA) <= uint32(cA) {
		e = i
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = aA
	e = i
	goto e
aF:
	*(*int32)(unsafe.Add(a, _consts[31])) = az
	goto aG
ae:
	cC = *(*int32)(unsafe.Add(a, _consts[28]))
	ad = cC
	goto af
ag:
	m.StepsLeft = b - 1
	cE = m.T0[ad].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = ad
		k = a9
		l = h
		q = bg
		n = s
		o = 7
		goto a
	}
	ae = cE
	goto ah
ai:
	ba = cG
	goto aj
ak:
	bb = h
	goto al
an:
	m.StepsLeft = b
	return bd
ao:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 3
	cX = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cX
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aC
	if G != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(v))) = 27709128
	m.StepsLeft = b
	return 0
aH:
	*(*int32)(unsafe.Add(a, uint32(G))) = aj | 128
	goto aI
}
func Fn2957(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var G, bj, bk, bl, bm, bn, v, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var c, f, g, ax, ay, i, Q, az, h, bx, by, bz, bA, bB, bC, bD int32
	var j, bE, aA, aB, bF, b, al, R, bG, aC, bH, aD, aE, am, bI, aF int32
	var bJ, bK, S, bL, aG, aH, aI, d, bM, an, aJ, bN, x, bO, bP, Z int32
	var y, bQ, bR, L, bS, aK, bT, aL, bU, bV, bW, bX, bY, H, bZ, aM int32
	var T, aa, b0, b1, b2, aN, aO, ao, b3, b4, aP, aQ, ab, z, b5, U int32
	var b6, aR, b7, b8, b9, ac, ca, aS, aT, cb, ap, cc, aU, aV, aW, aX int32
	var N, I, cd, aY, ce, cf, aZ, cg, a0, a1, V, W, X, ch, ci, cj int32
	var ck, cl, ad, cm, cn, co, a2, cp, ae, cq, cr, cs, aq, ct, cu, a3 int32
	var cv, a4, a5, a6, ar, af, as, cw, cx, at, ag, ah, cy, a7, a8, a9 int32
	var ba, bb, cz, bc, J, au, O, k, K, cA, cB, bd, cC, ai, be, bf int32
	var cD, cE, cF, av, cG, aj, cH, cI, P, bg, bh, ak, cJ, Y, cK, cL int32
	var cM, cN, cO, cP, bi, A, B, C, D, E, F, cQ, cR, aw, cS, cT int32
	var cU, l, n, o, p, q, r, s, t, cV, cW, cX, cY, cZ, c0, w int32
	var c1, c2, c3 int32
	var u int64
	G = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	c = l0
	f = l1
	g = l2
	ax = G
	ay = G
	i = G
	Q = G
	az = G
	h = G
g:
	bx = m.G1
	if bx == 2 {
		goto h
	}
	j = G
i:
	bE = m.G1
	if bE == 0 {
		goto j
	}
	b = ax
	al = ay
	R = az
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	am = al
m:
	bI = m.G1
	aF = 0
	if base.B2i32(bI == aF)|base.B2i32(j == aF) != 0 {
		goto n
	}
	S = R
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	aH = am
q:
	aI = aH
	d = S
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	aJ = aI
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	Z = aJ
	y = Q
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	L = Z
x:
	bS = m.G1
	if L != 0 {
		goto y
	}
	aK = 1
z:
	if aK != 0 {
		goto A
	}
B:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	H = y
D:
	bZ = m.G1
	if bZ == 0 {
		goto E
	}
	T = f
	aa = L
F:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(j == 3) != 0 {
		goto G
	}
H:
	b2 = m.G1
	if b2 == 0 {
		A = T
		B = aa
		C = i
		D = H
		E = d
		F = h
		goto b
	}
	aN = T
	aO = aa
	ao = H
I:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	aP = ao
K:
	aQ = aN
	ab = aO
	z = aP
L:
	b5 = m.G1
	if b5 == 0 {
		goto M
	}
	U = aQ
N:
	b6 = m.G1
	if U != 0 {
		goto O
	}
	aR = 1
P:
	if aR != 0 {
		goto Q
	}
	aT = U
R:
	cb = m.G1
	if cb != 0 {
		goto S
	}
	ap = base.B2i32(z == 1)
	cc = base.B2i32(g == 0)
	if g == 0 {
		a7 = ap
		a8 = cc
		a9 = i
		ba = z
		bb = h
		goto T
	}
	aU = ap
	aV = ap
U:
	aW = aU
	aX = i
	N = z
	I = aV
V:
	cd = m.G1
	if cd == 0 {
		goto W
	}
	V = aW
	W = aX
	X = h
X:
	ch = m.G1
	if ch == 0 {
		goto Y
	}
Z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 5) != 0 {
		goto aa
	}
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
ad:
	cl = m.G1
	if cl != 0 {
		goto ae
	}
	ad = b + 116
af:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 6) != 0 {
		goto ag
	}
	a2 = ad
ah:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	ar = a2
	af = W
	as = X
aj:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(j == 7) != 0 {
		goto ak
	}
al:
	at = ar
	ag = af
	ah = as
d:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	a7 = at
	a8 = I
	a9 = ag
	ba = N
	bb = ah
T:
	cz = m.G1
	if cz != 0 {
		goto an
	}
	bc = 0
ao:
	J = a7
	au = a8
	O = bc
	k = ba
	K = bb
e:
	cA = m.G1
	cB = m.G1
	if cB != 0 {
		goto ap
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+108))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ai = bd
	be = base.B2i32(bd < cC)
aq:
	if be != 0 {
		goto ar
	}
	bf = 1
as:
	if bf != 0 {
		goto at
	}
	aj = ai
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	bh = aj
aw:
	ak = bh
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
	bi = O
az:
	A = J
	B = ak
	C = bi
	D = k
	E = d
	F = K
b:
	cQ = m.G1
	if cQ == 0 {
		goto aA
	}
	aw = c
aB:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 9) != 0 {
		goto aC
	}
c:
	cU = m.G1
	if cU == 0 {
		goto aD
	}
aE:
	m.StepsLeft = e
	return
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 36
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	br = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bo
	f = bw
	g = bp
	ax = bq
	ay = br
	i = bs
	Q = bt
	az = bu
	h = bv
	goto g
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = t
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = s
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 36
	m.StepsLeft = e
	return
h:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	j = bD
	goto i
j:
	aA = m.G0
	aB = aA - 144
	m.G0 = aB
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = aB
	al = aA
	R = bF
	goto k
l:
	if R != 0 {
		aI = al
		d = R
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aC == 0 {
		goto aF
	}
	aE = aC
aG:
	am = aE
	goto m
aF:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	aD = bH | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(aD)
	aE = aD
	goto aG
n:
	m.StepsLeft = e - 1
	bJ = Fn2410(m, c)
	a = m.M
	e = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		l = c
		n = f
		o = am
		p = i
		q = Q
		r = R
		s = h
		t = 0
		goto a
	}
	S = bJ
	goto o
p:
	aG = base.B2i32(S == 0)
	if S == 0 {
		A = f
		B = aG
		C = i
		D = Q
		E = S
		F = h
		goto b
	}
	aH = aG
	goto q
s:
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if an != 0 {
		A = f
		B = an
		C = i
		D = Q
		E = d
		F = h
		goto b
	}
	aJ = an
	goto t
u:
	if f != 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(c)))
		bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
		Z = base.B2i32(bP == 0)
		y = bO
		goto v
	}
	x = 0
	if g != 0 {
		aW = x
		aX = x
		N = x
		I = x
		goto V
	}
	J = x
	au = x
	O = x
	k = x
	K = h
	goto e
w:
	if Z != 0 {
		aN = f
		aO = Z
		ao = y
		goto I
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(y)+201)))
	L = base.B2i32(bR == 0)
	goto x
y:
	aK = bS
	goto z
A:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 1) != 0 {
		goto aH
	}
aI:
	bV = m.G1
	if bV == 0 {
		A = f
		B = L
		C = i
		D = y
		E = d
		F = h
		goto b
	}
	goto B
aH:
	m.StepsLeft = e - 1
	Fn2254(m, c, 25263156, 0)
	a = m.M
	e = m.StepsLeft
	aL = 1
	bU = m.G1
	if bU == aL {
		l = c
		n = f
		o = L
		p = i
		q = y
		r = d
		s = h
		t = aL
		goto a
	}
	goto aI
C:
	m.StepsLeft = e - 1
	bX = Fn2992(m, y, f)
	a = m.M
	e = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		l = c
		n = f
		o = L
		p = i
		q = y
		r = d
		s = h
		t = 2
		goto a
	}
	H = bX
	goto D
E:
	aM = base.B2i32(0 <= H)
	if 0 <= H {
		aQ = f
		ab = aM
		z = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	T = b + 16
	aa = aM
	goto F
G:
	m.StepsLeft = e - 1
	Fn2254(m, c, 25307462, T)
	a = m.M
	e = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		l = c
		n = T
		o = aa
		p = i
		q = H
		r = d
		s = h
		t = 3
		goto a
	}
	goto H
J:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+200)))
	aP = b4
	goto K
M:
	if base.B2i32(g == 0)&base.B2i32(z == 1) != 0 {
		goto c
	}
	U = base.B2i32(z != 1)
	goto N
O:
	aR = b6
	goto P
Q:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(j == 4) != 0 {
		goto aJ
	}
	ac = U
aK:
	ca = m.G1
	if ac != 0 {
		goto aL
	}
	aS = 1
aM:
	if aS == 0 {
		A = ac
		B = ab
		C = i
		D = z
		E = d
		F = h
		goto b
	}
	aT = ac
	goto R
aJ:
	m.StepsLeft = e - 1
	b8 = Fn2274(m, c)
	a = m.M
	e = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		l = c
		n = U
		o = ab
		p = i
		q = z
		r = d
		s = h
		t = 4
		goto a
	}
	ac = b8
	goto aK
aL:
	aS = ca
	goto aM
S:
	aU = aT
	aV = ab
	goto U
W:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 24
	ce = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aZ = ce + cf
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1438
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1439
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cg)+140))
	a1 = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	V = a0
	W = base.B2i32(aZ <= a0)
	X = a1
	goto X
Y:
	if W != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	goto Z
aa:
	m.StepsLeft = e - 1
	Fn2254(m, c, 25359757, b)
	a = m.M
	e = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		l = c
		n = V
		o = I
		p = W
		q = N
		r = d
		s = X
		t = 5
		goto a
	}
	goto ab
ac:
	at = V
	ag = 0
	ah = X
	goto d
ae:
	ad = V
	goto af
ag:
	m.StepsLeft = e - 1
	cn = Fn2409(m, ad, g)
	a = m.M
	e = m.StepsLeft
	co = m.G1
	if co == 1 {
		l = c
		n = ad
		o = I
		p = W
		q = N
		r = d
		s = X
		t = 6
		goto a
	}
	a2 = cn
	goto ah
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cq = *(*int32)(unsafe.Add(a, uint32(ae)+248))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(ae)+248)) = cq - cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = cs & 32784
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq | ct
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cu <= 0 {
		goto aN
	}
	a4 = ae
aO:
	at = a4
	ag = 0
	ah = aq
	goto d
aP:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a6
	ar = a5
	af = a6
	as = aq
	goto aj
aN:
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	cv = base.B2i32(a3 <= 0)
	if a3 <= 0 {
		goto aP
	}
	a4 = cv
	goto aO
ak:
	m.StepsLeft = e - 1
	Fn2990(m, c, g, af)
	a = m.M
	e = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		l = c
		n = ar
		o = I
		p = af
		q = N
		r = d
		s = as
		t = 7
		goto a
	}
	goto al
am:
	J = I
	au = I
	O = ag
	k = N
	K = ah
	goto e
an:
	bc = a9
	goto ao
ap:
	ai = au
	be = K
	goto aq
ar:
	bf = cA
	goto as
at:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(j == 8) != 0 {
		goto aQ
	}
	av = ai
aR:
	cG = m.G1
	if cG == 0 {
		ak = av
		goto ax
	}
	aj = av
	goto au
aQ:
	m.StepsLeft = e - 1
	cE = Fn2425(m, d, 5, k, O, 0)
	a = m.M
	e = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = c
		n = J
		o = ai
		p = O
		q = k
		r = d
		s = K
		t = 8
		goto a
	}
	av = cE
	goto aR
av:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aj + 1
	cI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	P = cI + aj*20
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(P))) = 5
	bh = P
	goto aw
ay:
	Y = int32(1) << (uint(k) % 32)
	cK = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = int32(int64(Y) | int64(cK))
	if J != 0 {
		A = J
		B = ak
		C = Y
		D = k
		E = d
		F = K
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+k<<4)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+9)))
	if cO == 0 {
		A = J
		B = ak
		C = Y
		D = k
		E = d
		F = K
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = int32(int64(Y) | int64(cP))
	bi = Y
	goto az
aA:
	if g == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = cR
	goto aB
aC:
	m.StepsLeft = e - 1
	Fn2186(m, aw, g)
	a = m.M
	e = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		l = aw
		n = A
		o = B
		p = C
		q = D
		r = E
		s = F
		t = 9
		goto a
	}
	goto c
aD:
	m.G0 = b + 144
	goto aE
}
func Fn2971(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, co, cp, cq, cr, cs, i, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, e, S, bf, aF, X, ai, Y, bg, aj, bh, f, cE, cF, cG int32
	var cH, cI, cJ, cK, k, cL, cM, bi, bj, cN, ak, l, Z, cO, bk, cP int32
	var aG, al, aH, bl, bm, aI, cQ, bn, bo, bp, bq, br, bs, bt, bu, cR int32
	var cS, aa, n, o, aJ, r, s, cT, bv, bw, cU, cV, c, cW, cX, O int32
	var cY, cZ, bx, c0, c1, c2, c3, c4, c5, c6, c7, am, c8, by, an, c9 int32
	var bz, ao, da, aK, bA, bB, bC, bD, db, bE, bF, bG, ap, aq, D, p int32
	var dc, dd, de, d, df, bH, aL, dg, bI, bJ, bK, aM, aN, T, dh, di int32
	var dj, U, dk, bL, ab, dl, bM, dm, dn, do, dp, dq, ar, dr, ds, dt int32
	var du, aO, aP, ac, bN, dv, dw, dx, dy, dz, dA, dB, bO, dC, dD, aQ int32
	var aR, dE, bP, dF, dG, bQ, dH, dI, dJ, dK, dL, dM, dN, as, dO, dP int32
	var dQ, bR, dR, V, dS, ad, dT, aS, dU, dV, at, aT, aU, dW, bS, ae int32
	var bT, bU, aV, bV, dX, dY, bW, bX, g, au, Q, dZ, d0, av, d1, aw int32
	var d2, bY, ax, d3, aW, W, bZ, b0, b1, b2, aX, b3, b4, b5, aY, b6 int32
	var b7, d4, af, aZ, b8, a0, ay, d5, d6, d7, az, d8, b9, a1, ca, d9 int32
	var cb, R, aA, ea, a2, cc, a3, cd, eb, ce, a4, cf, cg, ch, ci, a5 int32
	var aB, ag, ec, aC, cj, ck, cl, cm, cn, a6, a7, a8, a9, ed, ee, aD int32
	var ef, eg, eh, ba, ei, ej, ek, el, E, F, G, H, I, J, K, L int32
	var em, en, eo, t, u, v, w, x, y, z, A, B, ep, eq, er, es int32
	var et, eu, j, ev, ew, ex int32
	var ey, h, P, bb, ah, bc, bd, aE, be, N, C int64
	q = 0
	co = m.G1
	if co == 2 {
		goto h
	}
	e = l0
	S = l1
	bf = q
	aF = q
	X = q
	ai = q
	Y = q
	bg = q
	aj = q
	h = 0
	bh = q
	f = q
i:
	cE = m.G1
	if cE == 2 {
		goto j
	}
	k = q
k:
	cL = m.G1
	if cL == 0 {
		goto l
	}
	ak = bf
	l = bg
	Z = bh
m:
	cO = m.G1
	if cO == 0 {
		goto n
	}
	aa = ak
	n = aF
	o = X
	aJ = ai
	r = Y
	s = aj
o:
	cT = m.G1
	bv = 0
	if base.B2i32(cT == bv)|base.B2i32(k == bv) != 0 {
		goto p
	}
	c = aJ
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	O = aa
s:
	cY = m.G1
	if cY == 0 {
		goto t
	}
u:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
w:
	c1 = m.G1
	if c1 == 0 {
		E = e
		F = O
		G = n
		H = o
		I = c
		J = r
		K = s
		N = h
		L = f
		goto b
	}
x:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	c4 = m.G1
	if c4 == 0 {
		E = e
		F = O
		G = n
		H = o
		I = c
		J = r
		K = s
		N = h
		L = f
		goto b
	}
A:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
	am = O
C:
	c8 = m.G1
	if c8 == 0 {
		goto D
	}
	ap = am
	aq = n
	D = r
	p = s
E:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(k == 4) != 0 {
		goto F
	}
	d = o
G:
	df = m.G1
	if df == 0 {
		goto H
	}
	aM = e
	aN = ap
	T = aq
	P = h
I:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 5) != 0 {
		goto J
	}
	U = aN
K:
	dk = m.G1
	if dk == 0 {
		goto L
	}
	ab = aM
M:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(k == 6) != 0 {
		goto N
	}
	V = U
O:
	dS = m.G1
	if dS == 0 {
		goto P
	}
	at = ab
	aT = V
	aU = T
Q:
	dW = m.G1
	if dW == 0 {
		goto R
	}
	bS = at
S:
	ae = bS
	bT = aT
	bU = aU
	aV = D
	bb = P
	bV = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = m.G1
	if dX == 0 {
		goto U
	}
	g = bT
	au = bU
	Q = bV
V:
	dZ = m.G1
	if dZ == 0 {
		goto W
	}
	a0 = au
	ay = aV
	ah = bb
X:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(k == 7) != 0 {
		goto Y
	}
	az = a0
Z:
	d8 = m.G1
	if az != 0 {
		goto aa
	}
	b9 = 1
ab:
	if b9 == 0 {
		R = az
		aA = ay
		bd = ah
		goto ac
	}
	a1 = az
	ca = ay
	bc = ah
ad:
	d9 = m.G1
	if d9 == 0 {
		goto ae
	}
	R = a1
	aA = ca
	bd = bc
ac:
	ea = m.G1
	if ea == 0 {
		goto af
	}
	cg = g
	ch = R
	ci = aA
ag:
	a5 = cg
	aB = ch
	ag = ci
	aE = bd
e:
	ec = m.G1
	if ec == 0 {
		goto ah
	}
	cl = ae
	cm = a5
ai:
	cn = cl
	a6 = cm
	a7 = aB
	a8 = ag
	be = aE
	a9 = Q
aj:
	ed = m.G1
	if ed == 0 {
		goto ak
	}
	aD = cn
al:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(k == 8) != 0 {
		goto am
	}
	ba = aD
an:
	ei = m.G1
	if ei == 0 {
		goto ao
	}
ap:
	E = ba
	F = a6
	G = a7
	H = d
	I = c
	J = a8
	K = p
	N = be
	L = a9
b:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(k == 9) != 0 {
		goto aq
	}
ar:
	eo = m.G1
	if eo == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
h:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 52
	cs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ey = *(*int64)(unsafe.Add(a, uint32(i)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+48))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = ct
	S = cD
	bf = cu
	aF = cv
	X = cw
	ai = cx
	Y = cy
	bg = cz
	aj = cA
	h = ey
	bh = cB
	f = cC
	goto i
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = B
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = A
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 52
	m.StepsLeft = b
	return
j:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	k = cK
	goto k
l:
	cM = m.G0
	bi = cM - 16
	m.G0 = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+83)))
	ak = cN
	l = bj
	Z = bi
	goto m
n:
	if ak != 0 {
		E = e
		F = ak
		G = aF
		H = X
		I = ai
		J = Y
		K = aj
		N = h
		L = f
		goto b
	}
	bk = S + 52
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(S)+23)))
	if cP&1 != 0 {
		goto au
	}
	bq = bk
	br = X
	bs = ai
	bt = Y
	bu = aj
av:
	cR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(bq)))
	aa = cS
	n = cR
	o = br
	aJ = bs
	r = bt
	s = bu
	goto o
au:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	al = *(*int32)(unsafe.Add(a, uint32(bk)))
	if al == 0 {
		goto aw
	}
	aH = aG + 12
	bl = -1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = bl + 1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	cQ = base.B2i32(aI != al)
	if aI != al {
		aH = aH + 16
		bl = bm
		goto ax
	}
	bn = bm
	bo = cQ
	bp = aI
ay:
	bq = aG + bn<<4
	br = bo
	bs = aG
	bt = bp
	bu = al
	goto av
aw:
	bn = -32768
	bo = X
	bp = Y
	goto ay
p:
	bw = 0
	m.StepsLeft = b - 1
	cU = Fn2405(m, e, bw, n, aa)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		t = e
		u = aa
		v = n
		w = o
		x = aJ
		y = r
		z = s
		C = h
		A = f
		B = bw
		goto a
	}
	c = cU
	goto q
r:
	if c == 0 {
		E = e
		F = aa
		G = n
		H = o
		I = c
		J = r
		K = s
		N = h
		L = f
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	O = cX - 1
	goto s
t:
	switch O {
	case 0:
	case 1:
		goto x
	default:
		goto A
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn2254(m, e, 25289618, 0)
	a = m.M
	b = m.StepsLeft
	bx = 1
	c0 = m.G1
	if c0 == bx {
		t = e
		u = O
		v = n
		w = o
		x = c
		y = r
		z = s
		C = h
		A = f
		B = bx
		goto a
	}
	goto w
y:
	m.StepsLeft = b - 1
	Fn2254(m, e, 25172506, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		t = e
		u = O
		v = n
		w = o
		x = c
		y = r
		z = s
		C = h
		A = f
		B = 2
		goto a
	}
	goto z
B:
	m.StepsLeft = b - 1
	c6 = Fn3192(m, e, c)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		t = e
		u = O
		v = n
		w = o
		x = c
		y = r
		z = s
		C = h
		A = f
		B = 3
		goto a
	}
	am = c6
	goto C
D:
	if am != 0 {
		E = e
		F = am
		G = n
		H = o
		I = c
		J = r
		K = s
		N = h
		L = f
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if by != 0 {
		goto az
	}
	an = e
aA:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(an)+27)))
	bz = c9 | 2
	*(*uint16)(unsafe.Add(a, uint32(an)+27)) = uint16(bz)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ao == 0 {
		goto aB
	}
	da = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aK = da + 12
	bA = -1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = bA + 1
	bC = *(*int32)(unsafe.Add(a, uint32(aK)))
	bD = aK + 16
	db = base.B2i32(bC != ao)
	if bC != ao {
		aK = bD
		bA = bB
		goto aC
	}
	bE = bD
	bF = db
	bG = bB
aD:
	ap = bE
	aq = bF
	D = ao
	p = bG
	goto E
az:
	an = by
	goto aA
aB:
	bE = an
	bF = bz
	bG = -32768
	goto aD
F:
	m.StepsLeft = b - 1
	dd = Fn2210(m, l, 80)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		t = e
		u = ap
		v = aq
		w = o
		x = c
		y = D
		z = p
		C = h
		A = f
		B = 4
		goto a
	}
	d = dd
	goto G
H:
	if d == 0 {
		E = e
		F = ap
		G = aq
		H = d
		I = c
		J = D
		K = p
		N = h
		L = f
		goto b
	}
	base.MemoryFill(m, d, int32(0), int32(80))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bH
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = d
	aL = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(aL)
	dg = base.I32_div_s(aL-bH, int32(8))
	bI = 96
	bJ = dg * bI
	bK = bJ + bI
	aM = bJ
	aN = aL
	T = bK
	P = base.I64_extend_i32_u(bK)
	goto I
J:
	m.StepsLeft = b - 1
	di = Fn2210(m, l, P)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		t = aM
		u = aN
		v = T
		w = d
		x = c
		y = D
		z = p
		C = P
		A = f
		B = 5
		goto a
	}
	U = di
	goto K
L:
	if U == 0 {
		goto f
	}
	if T == 0 {
		goto f
	}
	base.MemoryFill(m, U, int32(0), T)
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	ab = bL
	goto M
N:
	bM = 0
	dm = m.G1
	if dm == 2 {
		goto aE
	}
	aO = l
	aP = 25200627
	ac = Z
	bN = bM
aF:
	dv = m.G1
	if dv == 2 {
		goto aG
	}
	bO = bM
aH:
	dC = m.G1
	if dC == 0 {
		goto aI
	}
	aR = bN
aJ:
	dE = m.G1
	bP = 0
	if base.B2i32(dE == bP)|base.B2i32(bO == bP) != 0 {
		goto aK
	}
	bQ = ac
aL:
	dH = m.G1
	if dH == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dR = m.G1
	if dR == 1 {
		t = ab
		u = U
		v = T
		w = d
		x = c
		y = D
		z = p
		C = P
		A = f
		B = 6
		goto a
	}
	V = bR
	goto O
aE:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	ds = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	du = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	aO = dr
	aP = ds
	ac = dt
	bN = du
	goto aF
aN:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aO
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aR
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bR = 0
	goto g
aG:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bO = dB
	goto aH
aI:
	dD = m.G0
	aQ = dD - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = ac
	aR = aQ
	goto aJ
aK:
	m.StepsLeft = b - 1
	dF = Fn2272(m, aO, aP, ac)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aN
	}
	bQ = dF
	goto aL
aM:
	m.G0 = aR + 16
	bR = bQ
	goto g
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad == 0 {
		E = ab
		F = V
		G = ad
		H = d
		I = c
		J = D
		K = p
		N = P
		L = f
		goto b
	}
	if V == 0 {
		E = ab
		F = V
		G = ad
		H = d
		I = c
		J = D
		K = p
		N = P
		L = f
		goto b
	}
	dT = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	aS = dT * 12
	if aS != 0 {
		goto aO
	}
aP:
	dV = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	at = base.B2i32(dV <= 0)
	aT = aS
	aU = ad
	goto Q
aO:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, ad, dU, aS)
	goto aP
R:
	if at != 0 {
		cn = at
		a6 = aT
		a7 = aU
		a8 = D
		be = P
		a9 = f
		goto aj
	}
	bS = 0
	goto S
U:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = dY + ae*12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	g = bX
	au = base.B2i32(bX == 0)
	Q = bW
	goto V
W:
	if au != 0 {
		a1 = au
		ca = aV
		bc = bb
		goto ad
	}
	if g&3 == 0 {
		W = g
		goto c
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d0 == 0 {
		goto aQ
	}
	av = g + 1
	if av&3 == 0 {
		W = av
		goto c
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if d1 == 0 {
		af = av
		goto d
	}
	aw = g + 2
	if aw&3 == 0 {
		W = aw
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if d2 == 0 {
		af = aw
		goto d
	}
	bY = 3
	ax = g + bY
	if ax&bY == 0 {
		W = ax
		goto c
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if d3 == 0 {
		af = ax
		goto d
	}
	aW = g + 4
	if aW&3 != 0 {
		af = aW
		goto d
	}
	W = aW
c:
	bZ = W - 5
	b0 = W - 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 4
	b2 = bZ + b1
	aX = b0 + b1
	b3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	b4 = -2139062144
	if (16843008-b3|b3)&b4 == b4 {
		bZ = b2
		b0 = aX
		goto aR
	}
	b5 = b2
	aY = aX
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = 1
	b7 = b5 + b6
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if d4 != 0 {
		b5 = b7
		aY = aY + b6
		goto aS
	}
	af = b7
d:
	aZ = af - g
aT:
	b8 = aZ + 1
	a0 = aZ
	ay = b8
	ah = base.I64_extend_i32_u(b8)
	goto X
aQ:
	aZ = 0
	goto aT
Y:
	m.StepsLeft = b - 1
	d6 = Fn2210(m, l, ah)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		t = ae
		u = g
		v = a0
		w = d
		x = c
		y = ay
		z = p
		C = ah
		A = Q
		B = 7
		goto a
	}
	az = d6
	goto Z
aa:
	b9 = d8
	goto ab
ae:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	a5 = g
	aB = a1
	ag = cb
	aE = bc
	goto e
af:
	if aA != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a2 == 0 {
		goto aW
	}
	cc = a2
	a3 = R + 1
	cd = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(cc&255)+uint32(_consts[38]))))
	ce = cd + eb
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	cf = a3 + 1
	if a4 != 0 {
		cc = a4
		a3 = cf
		cd = ce
		goto aX
	}
	cg = a4
	ch = cf
	ci = ce
	goto ag
aU:
	base.MemoryCopy(m, R, g, aA)
	goto aV
aW:
	a5 = a2
	aB = R
	ag = 0
	aE = bd
	goto e
ah:
	*(*uint8)(unsafe.Add(a, uint32(Q)+7)) = uint8(ag)
	aC = ae + 1
	cj = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	ck = base.B2i32(aC < cj)
	if aC < cj {
		ae = aC
		bT = ck
		bU = aB
		aV = ag
		bb = aE
		bV = Q
		goto T
	}
	cl = aC
	cm = ck
	goto ai
ak:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aD = ee
	goto al
am:
	m.StepsLeft = b - 1
	eg = Fn3039(m, l, aD, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		t = aD
		u = a6
		v = a7
		w = d
		x = c
		y = a8
		z = p
		C = be
		A = a9
		B = 8
		goto a
	}
	ba = eg
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ba
	ej = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+p<<4)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = el
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2774(m, l, S)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		C = N
		A = L
		B = 9
		goto a
	}
	goto ar
as:
	m.G0 = Z + 16
	goto at
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bW, bX, bY, bZ, b0, k, b1, b2, b3, b4, b5, b6, b7, c, z int32
	var G, aW, as, aa, ab, b8, b9, ca, cb, cc, cd, ce, l, cf, cg, ac int32
	var ch, aX, aY, ad, ci, aZ, at, au, cj, ck, cl, cm, cn, a0, co, cp int32
	var cq, cr, cs, a1, a2, av, o, ct, cu, cv, cw, cx, H, ae, aw, I int32
	var J, K, cy, a3, cz, a4, cA, cB, a5, cC, af, cD, cE, L, e, N int32
	var O, a6, a7, a8, ax, cF, a9, cG, cH, A, P, Q, cI, ba, cJ, cK int32
	var bb, cL, ay, cM, az, cN, bc, B, bd, be, bf, bg, bh, bi, cO, cP int32
	var cQ, cR, cS, bj, cT, h, f, i, ag, R, bk, C, cU, cV, S, cW int32
	var cX, cY, cZ, j, c0, c1, aA, bl, ah, bm, aB, bn, c2, bo, c3, c4 int32
	var c5, aC, aD, aE, bp, bq, D, aF, c6, aG, br, c7, bs, bt, bu, bv int32
	var bw, bx, ai, d, aj, c8, c9, ak, da, al, db, by, am, dc, aH, E int32
	var bz, bA, bB, bC, aI, bD, bE, bF, aJ, bG, bH, dd, T, bI, aK, bJ int32
	var aL, U, de, df, dg, bK, dh, bL, di, dj, aM, bM, bN, aN, aO, dk int32
	var g, dl, dm, dn, do, aP, dp, aQ, dq, aR, an, ao, dr, ds, dt, bO int32
	var bP, V, du, bQ, p, bR, W, bS, X, aS, dv, bT, dw, ap, aq, dx int32
	var bU, dy, dz, dA, dB, dC, dD, bV, aT, dE, dF, q, r, s, t, u int32
	var v, w, x, dG, dH, dI, dJ, dK, dL, n, dM, dN, dO int32
	var dP, Y, dQ, Z, ar, aU, aV, y int64
	F = 0
	bW = m.G1
	if bW == 2 {
		goto e
	}
	c = l0
	z = l1
	G = l2
	aW = F
	as = F
	aa = F
	ab = F
	Y = 0
f:
	b8 = m.G1
	if b8 == 2 {
		goto g
	}
	l = F
h:
	cf = m.G1
	if cf == 0 {
		goto i
	}
	ac = aW
j:
	ch = m.G1
	if ch == 0 {
		goto k
	}
	at = ac
	au = as
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	H = z
	ae = G
	aw = at
	I = au
	J = aa
	K = ab
n:
	cy = m.G1
	if ae != 0 {
		goto o
	}
	a3 = 1
p:
	if a3 != 0 {
		goto q
	}
	af = c
r:
	cD = m.G1
	if cD == 0 {
		goto s
	}
	e = af
	N = H
	O = ae
	a6 = aw
	a7 = I
	a8 = J
	ax = K
t:
	cF = m.G1
	if cF == 0 {
		goto u
	}
	A = a6
	P = a7
	Q = a8
v:
	cI = m.G1
	if Q != 0 {
		goto w
	}
	ba = 1
x:
	if ba != 0 {
		goto y
	}
	az = O
z:
	cN = m.G1
	if cN == 0 {
		goto A
	}
	be = A
	bf = Q
B:
	bg = az
	bh = be
	bi = bf
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	h = e
	f = N
	i = bg
	ag = bh
	R = P
	bk = bi
	C = ax
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	S = bk
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	Z = Y
I:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 2) != 0 {
		goto J
	}
	j = S
K:
	c0 = m.G1
	if c0 == 0 {
		goto L
	}
	bu = ag
	bv = R
	bw = C
M:
	bx = bu
	ai = bv
	d = j
	aj = bw
	ar = Z
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	aL = f
	U = bx
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	bK = aL
R:
	dh = m.G1
	if dh == 0 {
		goto S
	}
	aM = bK
	bM = U
	bN = ai
	aN = d
	aO = aj
	aU = ar
T:
	dk = m.G1
	if dk == 0 {
		goto U
	}
	aR = h
	an = bM
	ao = bN
V:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 4) != 0 {
		goto W
	}
X:
	dt = m.G1
	if dt == 0 {
		goto Y
	}
	p = aR
	bR = aM
	W = an
	bS = ao
	X = aN
	aS = aO
	aV = aU
Z:
	dv = m.G1
	if dv == 0 {
		goto aa
	}
	ap = bR
	aq = bS
ab:
	dx = m.G1
	if ap != 0 {
		goto ac
	}
	bU = 1
ad:
	if bU != 0 {
		goto ae
	}
af:
	dB = m.G1
	if dB == 0 {
		goto ag
	}
	aT = ap
ah:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 6) != 0 {
		goto ai
	}
a:
	m.StepsLeft = b
	return
e:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 36
	b0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dP = *(*int64)(unsafe.Add(a, uint32(k)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = b1
	z = b7
	G = b2
	aW = b3
	as = b4
	aa = b5
	ab = b6
	Y = dP
	goto f
b:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = x
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = y
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 36
	m.StepsLeft = b
	return
g:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	l = ce
	goto h
i:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+30)))
	ac = base.B2i32(cg&1 == 0)
	goto j
k:
	if ac != 0 {
		h = c
		f = z
		i = G
		ag = ac
		R = as
		bk = aa
		C = ab
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+112))
	if aY != 0 {
		goto aj
	}
	ad = aX
ak:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+27)))
	aZ = ci | 2
	*(*uint16)(unsafe.Add(a, uint32(ad)+27)) = uint16(aZ)
	at = ad
	au = aZ
	goto l
aj:
	ad = aY
	goto ak
m:
	if G != 0 {
		e = c
		N = z
		O = G
		a6 = at
		a7 = au
		a8 = aa
		ax = ab
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+83)))
	if cl == 0 {
		goto al
	}
am:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+108))
	av = cr
	o = 28480104
an:
	ct = 96
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+112))
	H = cu
	ae = base.B2i32(av < cx)
	aw = o
	I = av
	J = cv
	K = cw
	goto n
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+104))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a2 = 20
	av = a1
	o = cs + a1*a2 - a2
	goto an
al:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a0 = cm + cn*20
	*(*int32)(unsafe.Add(a, uint32(a0-4))) = z
	co = 251
	*(*uint8)(unsafe.Add(a, uint32(a0-19))) = uint8(co)
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+83)))
	if cq == 0 {
		goto ao
	}
	goto am
o:
	a3 = cy
	goto p
q:
	cz = m.G1
	a4 = 0
	if base.B2i32(cz == a4)|base.B2i32(l == a4) != 0 {
		goto ap
	}
	a5 = c
aq:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
	af = a5
	goto r
ap:
	m.StepsLeft = b - 1
	cA = Fn2425(m, c, 98, K, J, H)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		q = c
		r = H
		s = ae
		t = aw
		u = I
		v = J
		w = K
		y = Y
		x = 0
		goto b
	}
	a5 = cA
	goto aq
ar:
	m.StepsLeft = b
	return
s:
	*(*int32)(unsafe.Add(a, uint32(af)+108)) = I + 1
	cE = *(*int32)(unsafe.Add(a, uint32(af)+104))
	L = cE + I*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = 98
	m.StepsLeft = b
	return
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+112))
	cH = int32(*(*int16)(unsafe.Add(a, uint32(N)+36)))
	A = a9
	P = cH
	Q = base.B2i32(a9 < cG)
	goto v
w:
	ba = cI
	goto x
y:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(l == 1) != 0 {
		goto as
	}
	ay = O
at:
	cM = m.G1
	if cM == 0 {
		bg = ay
		bh = A
		bi = Q
		goto C
	}
	az = ay
	goto z
as:
	m.StepsLeft = b - 1
	cK = Fn2425(m, e, 96, O, P, 0)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cL = m.G1
	if cL == bb {
		q = e
		r = N
		s = O
		t = A
		u = P
		v = Q
		w = ax
		y = Y
		x = bb
		goto b
	}
	ay = cK
	goto at
A:
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = A + 1
	bc = *(*int32)(unsafe.Add(a, uint32(e)+104))
	B = bc + A*20
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(B))) = 96
	be = B
	bf = bc
	goto B
D:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+83)))
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+108))
	bj = cR + cS*20
	*(*int32)(unsafe.Add(a, uint32(bj-4))) = N
	cT = 251
	*(*uint8)(unsafe.Add(a, uint32(bj-19))) = uint8(cT)
	m.StepsLeft = b
	return
F:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = cV
	goto G
H:
	if S != 0 {
		bx = ag
		ai = R
		d = S
		aj = C
		ar = Y
		goto N
	}
	dQ = int64(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	Z = dQ + 1
	goto I
J:
	m.StepsLeft = b - 1
	cY = Fn2194(m, Z)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = h
		r = f
		s = i
		t = ag
		u = R
		v = S
		w = C
		y = Z
		x = 2
		goto b
	}
	j = cY
	goto K
L:
	c1 = base.B2i32(j == 0)
	if j == 0 {
		aM = f
		bM = c1
		bN = R
		aN = j
		aO = C
		aU = Z
		goto T
	}
	aA = 0
	bl = int32(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	if aA < bl {
		goto au
	}
	bp = aA
	bq = C
av:
	D = bp
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(D+j))) = uint8(aF)
	c6 = base.B2i32(D <= aF)
	if D <= aF {
		bs = D
		bt = c6
		goto ax
	}
	aG = D - 1
	br = int32(*(*int8)(unsafe.Add(a, uint32(j+aG))))
	c7 = base.B2i32(br < 66)
	if br < 66 {
		D = aG
		goto aw
	}
	bs = aG
	bt = c7
ax:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	bu = bs
	bv = bt
	bw = bq
	goto M
au:
	ah = aA
	bm = bl
	aB = 5
	bn = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = c2 + aB
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bo+5))))
	if c3&32 == 0 {
		goto az
	}
	aC = ah
	aD = bm
aA:
	aE = bn + 1
	if aE < base.I32_extend16_s(aD) {
		ah = aC
		bm = aD
		aB = aB + 12
		bn = aE
		goto ay
	}
	bp = aC
	bq = aE
	goto av
az:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint8)(unsafe.Add(a, uint32(ah+j))) = uint8(c4)
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+34)))
	aC = ah + 1
	aD = c5
	goto aA
O:
	if d&3 == 0 {
		E = d
		goto c
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if c9 == 0 {
		goto aB
	}
	ak = d + 1
	if ak&3 == 0 {
		E = ak
		goto c
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if da == 0 {
		T = ak
		goto d
	}
	al = d + 2
	if al&3 == 0 {
		E = al
		goto c
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if db == 0 {
		T = al
		goto d
	}
	by = 3
	am = d + by
	if am&by == 0 {
		E = am
		goto c
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if dc == 0 {
		T = am
		goto d
	}
	aH = d + 4
	if aH&3 != 0 {
		T = aH
		goto d
	}
	E = aH
c:
	bz = E - 5
	bA = E - 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 4
	bC = bz + bB
	aI = bA + bB
	bD = *(*int32)(unsafe.Add(a, uint32(aI)))
	bE = -2139062144
	if (16843008-bD|bD)&bE == bE {
		bz = bC
		bA = aI
		goto aC
	}
	bF = bC
	aJ = aI
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 1
	bH = bF + bG
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if dd != 0 {
		bF = bH
		aJ = aJ + bG
		goto aD
	}
	T = bH
d:
	bI = T - d
aE:
	aK = bI & 1073741823
	if aK == 0 {
		goto a
	}
	bJ = base.B2i32(i == 0)
	if i == 0 {
		p = h
		bR = bJ
		W = aK
		bS = ai
		X = d
		aS = aj
		aV = ar
		goto Z
	}
	aL = bJ
	U = aK
	goto P
aB:
	bI = 0
	goto aE
Q:
	m.StepsLeft = b - 1
	df = Fn2988(m, h, 97, i, U, 0, d, U)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		q = h
		r = aL
		s = i
		t = U
		u = ai
		v = d
		w = aj
		y = ar
		x = 3
		goto b
	}
	bK = df
	goto R
S:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if bL <= 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)+104))
	dj = 1
	*(*uint16)(unsafe.Add(a, uint32(di+bL*20-18))) = uint16(dj)
	m.StepsLeft = b
	return
U:
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if dl != 0 {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+84)))
	if dm != 0 {
		goto a
	}
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if 0 < do {
		goto aF
	}
aG:
	aP = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(aP)
	dp = *(*int32)(unsafe.Add(a, uint32(g)+328))
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = dp + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+288))
	dq = base.B2i32(aQ == aP)
	if aQ == aP {
		goto a
	}
	aR = dq
	an = g
	ao = aQ
	goto V
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = 1
	goto aG
W:
	m.StepsLeft = b - 1
	Fn2254(m, ao, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		q = aR
		r = aM
		s = i
		t = an
		u = ao
		v = aN
		w = aO
		y = aU
		x = 4
		goto b
	}
	goto X
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(an)+288))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = 7
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+164))
	if bP == 0 {
		goto a
	}
	V = bP
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 7
	du = *(*int32)(unsafe.Add(a, uint32(V)+40))
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = du + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(V)+164))
	if bQ != 0 {
		V = bQ
		goto aH
	}
	goto a
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+83)))
	ap = base.B2i32(dw == 0)
	aq = bT
	goto ab
ac:
	bU = dx
	goto ad
ae:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(l == 5) != 0 {
		goto aI
	}
aJ:
	dA = m.G1
	if dA == 0 {
		goto aK
	}
	goto af
aI:
	m.StepsLeft = b - 1
	Fn2429(m, aq, W, X)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		q = p
		r = ap
		s = i
		t = W
		u = aq
		v = X
		w = aS
		y = aV
		x = 5
		goto b
	}
	goto aJ
aK:
	m.StepsLeft = b
	return
ag:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+104))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+108))
	bV = 20
	aT = dC + dD*bV - bV
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2413(m, p, aT, X, W)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		q = p
		r = aT
		s = i
		t = W
		u = aq
		v = X
		w = aS
		y = aV
		x = 6
		goto b
	}
	goto a
	goto a
}
func Fn3036(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bM, bN, bO, bP, bQ, f, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, c, k, aI, aJ, aK, aL, R, aM, aN, aO, aP, b2, b3, b4 int32
	var b5, b6, b7, b8, l, b9, ca, aQ, aR, aS, cb, aj, aT, aU, cc, aV int32
	var B, S, aW, ak, aX, aY, aZ, a0, al, a1, cd, ce, a2, a3, am, a4 int32
	var a5, a6, a7, a8, a9, C, cf, cg, an, ao, T, ap, aq, ba, ch, bb int32
	var ar, as, bc, at, au, av, aw, bd, U, H, V, h, W, X, p, D int32
	var I, ci, be, cj, ck, cl, cm, ax, n, o, Y, cn, co, cp, bf, Z int32
	var J, K, cq, bg, cr, cs, ay, ct, az, cu, bh, aA, aa, ab, cv, bi int32
	var bj, ac, cw, cx, bk, cy, aB, cz, bl, E, F, q, i, j, cA, cB int32
	var L, cC, bm, cD, bn, bo, aC, cE, cF, cG, ad, cH, cI, bp, bq, d int32
	var cJ, br, cK, bs, cL, ae, aD, cM, cN, cO, cP, cQ, cR, cS, aE, cT int32
	var bt, N, r, s, O, cU, bu, cV, bv, cW, cX, aF, cY, bw, cZ, bx int32
	var by, G, bz, bA, bB, bC, c0, c1, bD, c2, P, af, ag, c3, bE, c4 int32
	var bF, c5, c6, aG, c7, ah, c8, bG, Q, bH, bI, bJ, ai, bK, c9, da int32
	var db, dc, dd, bL, aH, de, df, dg, t, u, v, w, x, y, z, A int32
	var dh, di, dj, dk, dl, dm, g, dn, do, dp int32
	e = 0
	bM = m.G1
	if bM == 2 {
		goto f
	}
	c = l0
	k = l1
	aI = e
	aJ = e
	aK = e
	aL = e
	R = e
	aM = e
	aN = e
	aO = e
	aP = e
g:
	b2 = m.G1
	if b2 == 2 {
		goto h
	}
	l = e
i:
	b9 = m.G1
	if b9 == 0 {
		goto j
	}
	U = aI
	H = aJ
	V = aK
	h = aL
	W = R
	X = aM
	p = aN
	D = aO
	I = aP
k:
	ci = m.G1
	if ci == 0 {
		goto l
	}
	ax = U
	n = V
	o = W
	Y = X
m:
	cn = m.G1
	if cn == 0 {
		goto n
	}
	Z = ax
	J = Y
	K = I
o:
	cq = m.G1
	bg = 0
	if base.B2i32(cq == bg)|base.B2i32(l == bg) != 0 {
		goto p
	}
	ay = Z
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	bh = ay
s:
	aA = bh
	aa = J
	ab = K
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	ac = aA
v:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	aB = ac
x:
	cz = m.G1
	if aB != 0 {
		goto y
	}
	bl = 1
z:
	if bl == 0 {
		goto b
	}
	E = aB
	F = n
	q = o
	i = aa
	j = ab
c:
	cA = m.G1
	if cA == 0 {
		goto A
	}
	L = H
B:
	cC = m.G1
	if cC == 0 {
		goto C
	}
	aC = E
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
	ad = L
F:
	cH = m.G1
	if cH == 0 {
		goto G
	}
	bp = aC
H:
	bq = bp
	d = ad
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	ae = bq
	aD = F
K:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
M:
	cO = m.G1
	if cO == 0 {
		goto N
	}
	N = c
	r = ae
	s = aD
	O = q
O:
	cU = m.G1
	if N != 0 {
		goto P
	}
	bu = 1
Q:
	if bu != 0 {
		goto R
	}
	bw = N
S:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	bz = bw
	bA = r
U:
	bB = bz
	bC = bA
V:
	c0 = m.G1
	if c0 == 0 {
		goto W
	}
	P = bB
	af = bC
	ag = O
X:
	c3 = m.G1
	if P != 0 {
		goto Y
	}
	bE = 1
Z:
	if bE != 0 {
		goto aa
	}
	ah = af
ab:
	c8 = m.G1
	if c8 == 0 {
		goto ac
	}
	bH = P
	bI = s
ad:
	bJ = bH
	ai = ah
	bK = bI
ae:
	c9 = m.G1
	if c9 == 0 {
		goto af
	}
	aH = bJ
ag:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(l == 6) != 0 {
		goto ah
	}
b:
	dg = m.G1
	if dg == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 44
	bQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bR
	k = b1
	aI = bS
	aJ = bT
	aK = bU
	aL = bV
	R = bW
	aM = bX
	aN = bY
	aO = bZ
	aP = b0
	goto g
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = A
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = z
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 44
	m.StepsLeft = b
	return
h:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	l = b8
	goto i
j:
	ca = m.G0
	aQ = ca - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aS == 0 {
		goto ak
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aj = cb + 12
	aT = -1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aT + 1
	cc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cc != aS {
		aj = aj + 16
		aT = aU
		goto al
	}
	aV = aU
am:
	B = *(*int32)(unsafe.Add(a, uint32(k)+28))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aW == 0 {
		goto an
	}
	ak = S + 1
	aX = aW
	aY = e
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = (aY + aX&223) * -1640531535
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a0 != 0 {
		ak = ak + 1
		aX = a0
		aY = aZ
		goto ao
	}
	al = aZ
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a1 != 0 {
		goto aq
	}
	a3 = B + 12
	am = B + 16
ar:
	a4 = 28480084
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a5 == 0 {
		at = a4
		au = B
		av = R
		aw = am
		goto d
	}
	a6 = B
	a7 = R
	a8 = am
	a9 = a5
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(a8)))
	cf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if al != cf {
		ar = a6
		as = a7
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	an = S
	ao = cg
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if T == ap {
		goto au
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[38]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[38]))))
	ch = base.B2i32(aq != ba)
	if aq != ba {
		ar = ch
		as = aq
		goto e
	}
av:
	bb = 1
	an = an + bb
	ao = ao + bb
	goto at
ak:
	aV = -32768
	goto am
an:
	al = e
	goto ap
aq:
	cd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ce = base.I32_rem_u_s(al, cd)
	a2 = a1 + ce<<3
	a3 = a2
	am = a2 + 4
	goto ar
d:
	bd = *(*int32)(unsafe.Add(a, uint32(at)+8))
	U = base.B2i32(bd == 0)
	H = bd
	V = au
	h = aV
	W = av
	X = aw
	p = aR
	D = aQ
	I = S
	goto k
aw:
	at = a4
	au = ar
	av = as
	aw = C
	goto d
e:
	bc = a9 - 1
	if bc != 0 {
		a6 = ar
		a7 = as
		a8 = C
		a9 = bc
		goto as
	}
	goto aw
au:
	if T != 0 {
		goto av
	}
	at = C
	au = T
	av = ap
	aw = C
	goto d
l:
	if U != 0 {
		E = U
		F = V
		q = W
		i = X
		j = I
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)+388))
	cj = base.B2i32(be == 0)
	if be == 0 {
		E = cj
		F = V
		q = W
		i = X
		j = I
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+h<<4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+201)))
	ax = p
	n = base.B2i32(h == 1)
	o = cl
	Y = cm
	goto m
n:
	if Y != 0 {
		aA = ax
		aa = Y
		ab = I
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if n != 0 {
		goto ax
	}
	bf = 16
ay:
	Z = bf
	J = co
	K = cp
	goto o
ax:
	bf = 14
	goto ay
p:
	m.StepsLeft = b - 1
	cr = Fn2991(m, c, Z, J, K, o)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		t = c
		u = Z
		v = H
		w = n
		x = o
		y = J
		z = K
		A = 0
		goto a
	}
	ay = cr
	goto q
r:
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(az)+388))
	if cu == 0 {
		E = az
		F = n
		q = o
		i = J
		j = K
		goto c
	}
	bh = az
	goto s
u:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+201)))
	if bi != 0 {
		E = bi
		F = n
		q = o
		i = aa
		j = ab
		goto c
	}
	if n != 0 {
		goto az
	}
	bj = 25215036
aA:
	ac = bj
	goto v
az:
	bj = 25215017
	goto aA
w:
	m.StepsLeft = b - 1
	cx = Fn2991(m, c, 9, ac, 0, o)
	a = m.M
	b = m.StepsLeft
	bk = 1
	cy = m.G1
	if cy == bk {
		t = c
		u = ac
		v = H
		w = n
		x = o
		y = aa
		z = ab
		A = bk
		goto a
	}
	aB = cx
	goto x
y:
	bl = cz
	goto z
A:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = cB
	goto B
C:
	if L != 0 {
		bq = E
		d = L
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bm == 0 {
		goto aB
	}
	bo = bm
aC:
	aC = bo
	goto D
aB:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	bn = cD | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(bn)
	bo = bn
	goto aC
E:
	m.StepsLeft = b - 1
	cF = Fn2410(m, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		t = c
		u = aC
		v = L
		w = F
		x = q
		y = i
		z = j
		A = 2
		goto a
	}
	ad = cF
	goto F
G:
	cI = base.B2i32(ad == 0)
	if ad == 0 {
		goto b
	}
	bp = cI
	goto H
J:
	br = h << 4
	cK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(br+cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	ae = br
	aD = bs
	goto K
L:
	m.StepsLeft = b - 1
	Fn3010(m, c, 25367770, D)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		t = c
		u = ae
		v = d
		w = aD
		x = q
		y = i
		z = j
		A = 3
		goto a
	}
	goto M
N:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+ae)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+108))
	N = base.B2i32(bt < cT)
	r = aE
	s = cS + 1
	O = bt
	goto O
P:
	bu = cU
	goto Q
R:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 4) != 0 {
		goto aD
	}
	aF = N
aE:
	cY = m.G1
	if cY == 0 {
		bB = aF
		bC = r
		goto V
	}
	bw = aF
	goto S
aD:
	bv = 1
	m.StepsLeft = b - 1
	cW = Fn2425(m, r, 101, h, bv, s)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == bv {
		t = N
		u = r
		v = d
		w = s
		x = O
		y = i
		z = j
		A = 4
		goto a
	}
	aF = cW
	goto aE
T:
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(r)+108)) = O + bx
	by = *(*int32)(unsafe.Add(a, uint32(r)+104))
	G = by + O*20
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G))) = 101
	bz = by
	bA = G
	goto U
W:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+108))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	P = base.B2i32(bD < c2)
	af = bD
	ag = c1
	goto X
Y:
	bE = c3
	goto Z
aa:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(l == 5) != 0 {
		goto aF
	}
	aG = af
aG:
	c7 = m.G1
	if c7 == 0 {
		bJ = P
		ai = aG
		bK = s
		goto ae
	}
	ah = aG
	goto ab
aF:
	bF = 0
	m.StepsLeft = b - 1
	c5 = Fn2425(m, d, 158, h, bF, bF)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		t = P
		u = af
		v = d
		w = s
		x = ag
		y = i
		z = j
		A = 5
		goto a
	}
	aG = c5
	goto aG
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ah + 1
	bG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	Q = bG + ah*20
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q))) = 158
	bH = bG
	bI = Q
	goto ad
af:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da)+83)))
	if db != 0 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ai < 0 {
		goto aH
	}
	bL = ai
aI:
	aH = dc + bL*20
	goto ag
aH:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bL = dd - 1
	goto aI
ah:
	m.StepsLeft = b - 1
	Fn2413(m, d, aH, ag, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		t = aH
		u = ai
		v = d
		w = bK
		x = ag
		y = i
		z = j
		A = 6
		goto a
	}
	goto b
ai:
	m.G0 = D + 16
	goto aj
}
func Fn3839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bz, bA, bB, bC, bD, d, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, k, al, aJ, G, g, am, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, bS, bT, bU, bV, bW, bX, bY, o, bZ, b0, aS, an, C int32
	var b1, aT, aU, aV, aW, ao, aX, N, aY, h, ap, aZ, l, b2, a0, O int32
	var H, aq, a1, a2, b3, a3, a4, ar, b4, P, as, e, Q, a5, at, b5 int32
	var au, I, a6, b6, a7, R, av, a8, S, n, c, i, b7, T, b8, b9 int32
	var U, ca, cb, V, cc, a9, cd, ce, aw, cf, cg, ch, ci, cj, ba, bb int32
	var bc, ck, cl, W, cm, bd, cn, be, co, cp, J, cq, bf, cr, cs, ct int32
	var X, cu, cv, Y, cw, cx, cy, cz, ax, cA, bg, bh, p, K, cB, cC int32
	var bi, bj, Z, bk, bl, ay, bm, bn, az, bo, aa, aA, aB, aC, aD, aE int32
	var cD, cE, cF, D, cG, ab, bp, bq, br, ac, E, F, q, ad, ae, af int32
	var cH, aF, cI, cJ, ag, cK, cL, ah, cM, cN, cO, aG, cP, cQ, cR, cS int32
	var cT, bs, bt, bu, aH, cU, cV, aI, cW, cX, bv, bw, cY, bx, ai, cZ int32
	var r, s, t, u, v, w, x, y, z, c0, c1, c2, c3, c4, c5, f int32
	var c6, c7, c8 int32
	var c9, by, A, aj, L, ak, B int64
	_, _, _, _ = cg, ci, cQ, cS
	j = 0
	bz = m.G1
	if bz == 2 {
		goto h
	}
	k = l0
	al = l1
	aJ = l2
	G = l3
	g = l4
	am = l5
	aK = j
	aL = j
	aM = j
	aN = j
	aO = j
	aP = j
	aQ = j
	by = 0
	aR = j
i:
	bS = m.G1
	if bS == 2 {
		goto j
	}
	o = j
k:
	bZ = m.G1
	if bZ == 0 {
		goto l
	}
	an = aJ
	C = aO
m:
	b1 = m.G1
	if b1 == 0 {
		goto n
	}
	aU = aK
	aV = aM
	aW = aQ
	ao = aR
o:
	aX = an
	N = aU
	aY = aL
	h = aV
	ap = aN
	aZ = aP
	l = aW
	A = by
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	e = aX
	Q = N
	a5 = aY
	at = aZ
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	S = Q
	n = a5
	c = ap
	i = at
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	T = S
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	U = T
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	V = U
z:
	cc = m.G1
	a9 = 0
	if base.B2i32(cc == a9)|base.B2i32(o == a9) != 0 {
		goto A
	}
	aw = V
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	bb = aw
D:
	bc = bb
E:
	ck = m.G1
	if ck == 0 {
		goto F
	}
	W = bc
G:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(o == 1) != 0 {
		goto H
	}
I:
	be = W
J:
	co = m.G1
	if co == 0 {
		goto K
	}
	J = be
L:
	cq = m.G1
	if J != 0 {
		goto M
	}
	bf = 1
N:
	if bf == 0 {
		Y = J
		goto c
	}
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(o == 2) != 0 {
		goto O
	}
	X = J
P:
	cu = m.G1
	if cu == 0 {
		goto Q
	}
	Y = X
c:
	cw = m.G1
	if cw != 0 {
		goto R
	}
	aj = base.I64_extend_i32_u(c) << 1
S:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(o == 3) != 0 {
		goto T
	}
	ax = h
U:
	cA = m.G1
	if cA == 0 {
		goto V
	}
	bg = l
W:
	bh = Y
	p = ax
	K = bg
	L = aj
X:
	cB = m.G1
	if cB == 0 {
		goto Y
	}
	aE = bh
Z:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(o == 4) != 0 {
		goto aa
	}
	D = n
ab:
	cG = m.G1
	if cG == 0 {
		goto ac
	}
	bq = e
	br = aE
ad:
	ac = bq
	E = br
	F = D
	q = p
	ad = c
	ae = i
	af = K
	ak = L
d:
	cH = m.G1
	if cH != 0 {
		goto ae
	}
	aF = base.B2i32(q == C)
af:
	cI = m.G1
	if cI == 0 {
		goto ag
	}
	ag = aF
ah:
	cK = m.G1
	if cK == 0 {
		goto ai
	}
	ah = ag
aj:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(o == 5) != 0 {
		goto ak
	}
	aG = E
al:
	cP = m.G1
	if cP == 0 {
		goto am
	}
	bt = ah
an:
	bu = bt
	aH = aG
ao:
	cU = m.G1
	if cU == 0 {
		goto ap
	}
	aI = bu
aq:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(o == 6) != 0 {
		goto ar
	}
as:
	bv = aH
at:
	if F != 101 {
		goto au
	}
	bw = 0
av:
	cY = m.G1
	if cY != 0 {
		goto aw
	}
	bx = bw
ax:
	ai = bx
b:
	cZ = m.G1
	if cZ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + -64
	bD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bE
	al = bR
	aJ = bF
	G = bG
	g = bH
	am = bI
	aK = bJ
	aL = bK
	aM = bL
	aN = bM
	aO = bN
	aP = bO
	aQ = bP
	by = c9
	aR = bQ
	goto i
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = z
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ao
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - -64
	m.StepsLeft = b
	return 0
j:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	o = bY
	goto k
l:
	b0 = m.G0
	aS = b0 + -64
	m.G0 = aS
	an = base.B2i32(0 < g)
	C = aS
	goto m
n:
	aT = 0
	if an == aT {
		ai = aT
		goto b
	}
	aU = 0
	aV = C
	aW = 64
	ao = g - 1
	goto o
q:
	a0 = N + 1
	if a0 < g {
		goto az
	}
	O = a0
aA:
	H = N
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(G+H))))
	a1 = 0
	a2 = base.B2i32(a1 <= aq)
	if a2 == a1 {
		goto aC
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+aq))))
	a3 = 0
	a4 = base.B2i32(b3 == a3)
	if a4 == a3 {
		goto aD
	}
	ar = H + 1
	b4 = base.B2i32(ar != O)
	if ar != O {
		H = ar
		goto aB
	}
	P = O
	as = b4
e:
	e = P
	Q = base.B2i32(P != g)
	a5 = aq
	at = as
	goto r
az:
	O = g
	goto aA
aC:
	P = H
	as = a2
	goto e
aD:
	P = H
	as = a4
	goto e
s:
	if Q == 0 {
		goto aE
	}
	au = e + 1
	if g <= au {
		R = au
		av = e
		goto f
	}
	I = au
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(G+I))))
	if 0 <= a6 {
		goto aG
	}
aH:
	a7 = I + 1
	if a7 != g {
		I = a7
		goto aF
	}
	R = g
	av = ao
f:
	a8 = R - e
	S = base.B2i32(a8 <= l)
	n = R
	c = a8
	i = av
	goto t
aE:
	ac = e
	E = Q
	F = 0
	q = h
	ad = ap
	ae = at
	af = l
	ak = A
	goto d
aI:
	R = I
	av = I - 1
	goto f
aG:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+a6))))
	if b6 == 0 {
		goto aI
	}
	goto aH
u:
	if S != 0 {
		bh = S
		p = h
		K = l
		L = A
		goto X
	}
	T = base.B2i32(h == C)
	goto v
w:
	if T != 0 {
		be = T
		goto J
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[22]))
	U = base.B2i32(b9 == 0)
	goto x
y:
	if U != 0 {
		bc = U
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, _consts[30]))
	V = cb
	goto z
A:
	m.StepsLeft = b - 1
	cd = m.T0[V].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		r = k
		s = e
		t = V
		u = n
		v = h
		w = c
		x = i
		y = l
		B = A
		z = 0
		goto a
	}
	aw = cd
	goto B
C:
	cg = 28479688
	ch = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ch - aw
	ci = 28479724
	cj = *(*int32)(unsafe.Add(a, _consts[32]))
	ba = cj - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = ba
	bb = ba
	goto D
F:
	cl = *(*int32)(unsafe.Add(a, _consts[34]))
	W = cl
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cn = m.G1
	if cn == bd {
		r = k
		s = e
		t = W
		u = n
		v = h
		w = c
		x = i
		y = l
		B = A
		z = bd
		goto a
	}
	goto I
K:
	cp = *(*int32)(unsafe.Add(a, _consts[39]))
	J = cp
	goto L
M:
	bf = cq
	goto N
O:
	m.StepsLeft = b - 1
	cs = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = k
		s = e
		t = J
		u = n
		v = h
		w = c
		x = i
		y = l
		B = A
		z = 2
		goto a
	}
	X = cs
	goto P
Q:
	cv = base.B2i32(X == 0)
	if X == 0 {
		Y = cv
		goto c
	}
	ai = 7
	goto b
R:
	aj = A
	goto S
T:
	m.StepsLeft = b - 1
	cy = Fn2194(m, aj)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		r = k
		s = e
		t = Y
		u = n
		v = h
		w = c
		x = i
		y = l
		B = aj
		z = 3
		goto a
	}
	ax = cy
	goto U
V:
	if ax == 0 {
		ai = 7
		goto b
	}
	bg = c << 1
	goto W
Y:
	cC = base.B2i32(c <= 0)
	if c <= 0 {
		aD = cC
		goto g
	}
	bi = e + G
	bj = 0
	if e+1 != n {
		goto aJ
	}
	aA = bj
aK:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+bi))))
	if uint32((aB-65)&255) < 26 {
		goto aL
	}
	aC = aB
aM:
	*(*uint8)(unsafe.Add(a, uint32(aA+p))) = uint8(aC)
	aD = aC
g:
	aE = aD
	goto Z
aJ:
	Z = bj
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = Z + p
	bl = Z + bi
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if uint32((ay-65)&255) < 26 {
		goto aO
	}
	bm = ay
aP:
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bm)
	bn = 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bl+bn))))
	if uint32((az-65)&255) < 26 {
		goto aQ
	}
	bo = az
aR:
	*(*uint8)(unsafe.Add(a, uint32(bk+bn))) = uint8(bo)
	aa = Z + 2
	if c&2147483646 != aa {
		Z = aa
		goto aN
	}
	if c&1 == 0 {
		aD = aa
		goto g
	}
	aA = aa
	goto aK
aO:
	bm = ay | 32
	goto aP
aQ:
	bo = az | 32
	goto aR
aL:
	aC = aB | 32
	goto aM
aa:
	m.StepsLeft = b - 1
	cE = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, al, 0, p, c, e, n)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		r = k
		s = e
		t = aE
		u = n
		v = p
		w = c
		x = i
		y = K
		B = L
		z = 4
		goto a
	}
	D = cE
	goto ab
ac:
	ab = i + 2
	if g <= ab {
		ac = e
		E = ab
		F = D
		q = p
		ad = c
		ae = i
		af = K
		ak = L
		goto d
	}
	bp = base.B2i32(D == 0)
	if D == 0 {
		aX = bp
		N = ab
		aY = D
		h = p
		ap = c
		aZ = i
		l = K
		A = L
		goto p
	}
	bq = bp
	br = ab
	goto ad
ae:
	aF = k
	goto af
ag:
	if aF != 0 {
		bv = E
		goto at
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[22]))
	ag = base.B2i32(cJ == 0)
	goto ah
ai:
	if ag != 0 {
		bu = ag
		aH = E
		goto ao
	}
	cL = *(*int32)(unsafe.Add(a, _consts[30]))
	ah = cL
	goto aj
ak:
	m.StepsLeft = b - 1
	cN = m.T0[ah].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		r = ah
		s = ac
		t = E
		u = F
		v = q
		w = ad
		x = ae
		y = af
		B = ak
		z = 5
		goto a
	}
	aG = cN
	goto al
am:
	cQ = 28479688
	cR = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = cR - aG
	cS = 28479724
	cT = *(*int32)(unsafe.Add(a, _consts[32]))
	bs = cT - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bs
	bt = bs
	goto an
ap:
	cV = *(*int32)(unsafe.Add(a, _consts[34]))
	aI = cV
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		r = aI
		s = ac
		t = aH
		u = F
		v = q
		w = ad
		x = ae
		y = af
		B = ak
		z = 6
		goto a
	}
	goto as
au:
	bw = F
	goto av
aw:
	bx = bv
	goto ax
ay:
	m.G0 = C - -64
	m.StepsLeft = b
	return ai
}
func Fn4600(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, cc, cd, ce, cf, cg, d, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, f, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, cB int32
	var cC, cD, cE, cF, cG, cH, F, cI, cJ, a1, a2, a3, a4, cK, V, a5 int32
	var k, r, cL, cM, w, a6, a7, W, cN, X, a8, Y, a9, cO, G, cP int32
	var Z, cQ, cR, ba, cS, bb, cT, bc, bd, cU, aa, be, bf, bg, bh, bi int32
	var bj, g, l, n, bk, bl, ab, ac, ad, ae, bm, bn, af, bo, ag, o int32
	var p, bp, bq, br, cV, bs, cW, bt, bu, H, bv, ah, bw, bx, I, h int32
	var by, s, ai, aj, cX, bz, bA, bB, t, bC, q, bD, v, x, cY, cZ int32
	var J, j, c0, bE, c1, c2, y, c3, c4, c5, ak, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, z, al, am, K, L, bN, c6, bO, c7, c8, c9, da, db int32
	var bP, dc, dd, an, bQ, de, df, dg, dh, di, dj, dk, bR, dl, dm, N int32
	var bS, bT, bU, dn, ao, ap, do, bV, dp, dq, dr, ds, dt, du, dv, dw int32
	var bW, dx, dy, dz, bX, dA, dB, aq, O, i, P, A, u, dC, dD, ar int32
	var Q, bY, R, B, dE, S, dF, T, C, D, E, as, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, dG, U, dH, dI, b9, dJ, at, au, dK, av int32
	var ca, aw, cb, dL, dM, dN, dO, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, dP, dQ, dR, dS, dT, dU, e, dV, dW, dX int32
	_ = dM
	c = 0
	cc = m.G1
	if cc == 2 {
		goto f
	}
	f = l0
	aI = c
	aJ = c
	aK = c
	aL = c
	aM = c
	aN = c
	aO = c
	aP = c
	aQ = c
	aR = c
	aS = c
	aT = c
	aU = c
	aV = c
	aW = c
	aX = c
	aY = c
	aZ = c
	a0 = c
g:
	cB = m.G1
	if cB == 2 {
		goto h
	}
	F = c
i:
	cI = m.G1
	if cI == 0 {
		goto j
	}
	V = aI
	a5 = aL
	k = aP
	r = aW
k:
	cL = m.G1
	if cL == 0 {
		goto l
	}
	bh = V
	bi = aJ
	bj = a5
	g = aM
	l = aO
	n = aQ
	bk = aR
	bl = aS
	ab = aX
	ac = aY
	ad = aZ
	ae = a0
m:
	bm = bh
	bn = bi
	af = aK
	bo = bj
	ag = aN
	o = bk
	p = bl
	bp = aT
	bq = aU
	br = aV
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto o
	}
	I = bm
	h = bn
	by = bo
	s = bp
	ai = bq
	aj = br
p:
	cX = m.G1
	if cX == 0 {
		goto q
	}
	bz = I
	bA = by
	bB = ai
r:
	t = bz
	bC = af
	q = bA
	bD = ag
	v = bB
	x = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto t
	}
	J = bC
	j = bD
u:
	c0 = m.G1
	bE = 0
	if base.B2i32(c0 == bE)|base.B2i32(F == bE) != 0 {
		goto v
	}
	y = J
w:
	c3 = m.G1
	if c3 == 0 {
		goto x
	}
y:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(F == 1) != 0 {
		goto z
	}
A:
	dB = m.G1
	if dB == 0 {
		goto B
	}
	aq = t
	O = y
	i = q
	P = j
	A = v
	u = x
c:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	b4 = aq
	b5 = h
	b6 = O
	b7 = P
	b8 = s
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	av = f
	ca = b4
	aw = b5
	cb = n
F:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(F == 2) != 0 {
		goto G
	}
d:
	dO = m.G1
	if dO == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
f:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 80
	cg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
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
	ct = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = ch
	aI = cz
	aJ = cA
	aK = ci
	aL = cj
	aM = ck
	aN = cl
	aO = co
	aP = cm
	aQ = cn
	aR = cp
	aS = cq
	aT = cr
	aU = cs
	aV = ct
	aW = cu
	aX = cv
	aY = cw
	aZ = cx
	a0 = cy
	goto g
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aH
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ae
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 80
	m.StepsLeft = b
	return
h:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	F = cH
	goto i
j:
	cJ = m.G0
	a1 = 16
	a2 = cJ - a1
	m.G0 = a2
	a3 = f + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	cK = *(*int32)(unsafe.Add(a, uint32(f+a1)))
	V = base.B2i32(cK <= a4)
	a5 = a3
	k = a2
	r = a4
	goto k
l:
	if V != 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f+20)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	a7 = a6 & 2048
	if a7 != 0 {
		goto J
	}
	W = 0
	cN = m.G0
	X = cN - 16
	m.G0 = X
	a8 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a8 == W {
		goto K
	}
	G = a8
L:
	if G != 0 {
		goto M
	}
N:
	Z = G
e:
	m.StepsLeft = b - 1
	cQ = Fn5522(m, Z)
	a = m.M
	b = m.StepsLeft
	ba = cQ
O:
	m.StepsLeft = b - 1
	Fn5647(m, ba, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + 16
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	bb = cS
P:
	if bb&8192 != 0 {
		goto Q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w+20)))
	bc = cT
R:
	bd = f + 28
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	aa = cU & 2
	if aa != 0 {
		goto S
	}
	be = 4
T:
	bf = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bg = 1
	bh = bf
	bi = aa
	bj = a7
	g = be
	l = int32(uint32(aa) >> (uint(bg) % 32))
	n = bc
	bk = bf - bg
	bl = 0
	ab = cM
	ac = bd
	ad = f + 20
	ae = f + 24
	goto m
J:
	bb = a6
	goto P
U:
	cR = *(*int32)(unsafe.Add(a, uint32(G+328)))
	ba = cR
	goto O
K:
	m.StepsLeft = b - 1
	Y = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	if Y == 0 {
		Z = W
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	if a9 == 0 {
		Z = W
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	G = cO
	goto L
M:
	cP = *(*int32)(unsafe.Add(a, _consts[41]))
	if cP == 0 {
		goto U
	}
	goto N
Q:
	bc = w + 12
	goto R
S:
	be = 8
	goto T
o:
	bs = 2
	cW = base.I32_div_s(o-p, bs)
	bt = n + (p+cW)<<(uint(l)%32)<<(uint(bs)%32)
	bu = 0
	H = base.B2i32(g == bu)
	if H == bu {
		goto V
	}
W:
	bv = o << (uint(l) % 32) << 2
	ah = n + bv
	if H == 0 {
		goto X
	}
Y:
	if H == 0 {
		goto Z
	}
aa:
	bw = 1
	bx = o - bw
	I = base.B2i32(p <= bx)
	h = H
	by = bv
	s = ah
	ai = bw
	aj = bx
	goto p
V:
	base.MemoryCopy(m, k+8, bt, g)
	goto W
X:
	base.MemoryCopy(m, bt, ah, g)
	goto Y
Z:
	base.MemoryCopy(m, ah, k+8, g)
	goto aa
q:
	if I != 0 {
		bz = p
		bA = p
		bB = 1
		goto r
	}
	aq = I
	O = af
	i = p
	P = ag
	A = ai
	u = aj
	goto c
t:
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = cZ
	j = n + t<<(uint(l)%32)<<2
	goto u
v:
	m.StepsLeft = b - 1
	c1 = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, j, s, f)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ax = f
		ay = t
		az = h
		aA = J
		aB = q
		aC = j
		aD = n
		aE = s
		aF = v
		aG = x
		aH = 0
		goto a
	}
	y = c1
	goto w
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ab != c4 {
		goto y
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c5&1 != 0 {
		goto ab
	}
	ak = y
ac:
	if ak == 0 {
		goto ad
	}
	if ak < 0 {
		goto ae
	}
	bL = q
	bM = j
af:
	z = t + 1
	al = bL
	am = bM
	K = v
ag:
	L = o - K
	bN = base.B2i32(L < z)
	if L < z {
		aq = z
		O = bN
		i = al
		P = am
		A = K
		u = L
		goto c
	}
	t = z
	bC = bN
	q = al
	bD = am
	v = K
	x = L
	goto s
ab:
	ak = 0 - y
	goto ac
ad:
	if h == 0 {
		goto ah
	}
ai:
	bF = n + x<<(uint(l)%32)<<2
	if h == 0 {
		goto aj
	}
ak:
	if h == 0 {
		goto al
	}
	bH = j
am:
	z = t
	al = q
	am = bH
	K = v + 1
	goto ag
ah:
	base.MemoryCopy(m, k+8, j, g)
	goto ai
aj:
	base.MemoryCopy(m, j, bF, g)
	goto ak
al:
	bG = k + 8
	base.MemoryCopy(m, bF, bG, g)
	bH = bG
	goto am
ae:
	if h == 0 {
		goto an
	}
ao:
	bI = n + q<<(uint(l)%32)<<2
	if h == 0 {
		goto ap
	}
aq:
	if h == 0 {
		goto ar
	}
	bK = j
as:
	bL = q + 1
	bM = bK
	goto af
an:
	base.MemoryCopy(m, k+8, j, g)
	goto ao
ap:
	base.MemoryCopy(m, j, bI, g)
	goto aq
ar:
	bJ = k + 8
	base.MemoryCopy(m, bI, bJ, g)
	bK = bJ
	goto as
z:
	bO = 0
	c7 = m.G1
	if c7 == 2 {
		goto at
	}
	an = f
	bQ = bO
au:
	de = m.G1
	if de == 2 {
		goto av
	}
	bR = bO
aw:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	ao = an
	ap = bQ
ay:
	do = m.G1
	bV = 0
	if base.B2i32(do == bV)|base.B2i32(bR == bV) != 0 {
		goto az
	}
aA:
	dq = m.G1
	if dq == 0 {
		goto aB
	}
aC:
	bX = 1
	dA = m.G1
	if dA == bX {
		ax = f
		ay = t
		az = h
		aA = y
		aB = q
		aC = j
		aD = n
		aE = s
		aF = v
		aG = x
		aH = bX
		goto a
	}
	goto A
at:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bP)))
	dd = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	an = dc
	bQ = dd
	goto au
aD:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = ap
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 8
	goto aC
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bR = dk
	goto aw
ax:
	dm = m.G0
	N = dm - 16
	m.G0 = N
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(an+28))))
	if bS&1 != 0 {
		goto aE
	}
	bT = 25234169
aF:
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	if bS&2 != 0 {
		goto aG
	}
	bU = 25403579
aH:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bU
	dn = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = dn
	ap = N
	goto ay
aE:
	bT = 25171626
	goto aF
aG:
	bU = 25169744
	goto aH
az:
	m.StepsLeft = b - 1
	Fn4979(m, ao, 25289485, ap)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if o <= u {
		T = O
		C = P
		D = s
		goto b
	}
	dD = base.B2i32(o <= i)
	if o <= i {
		T = i
		C = dD
		D = s
		goto b
	}
	ar = o
	Q = i
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = n + Q<<(uint(l)%32)<<2
	if h == 0 {
		goto aJ
	}
aK:
	R = ar<<(uint(l)%32)<<2 + n
	if h == 0 {
		goto aL
	}
aM:
	if h == 0 {
		goto aN
	}
aO:
	B = ar - 1
	dE = base.B2i32(B <= u)
	if B <= u {
		T = Q
		C = dE
		D = R
		goto b
	}
	S = Q + 1
	dF = base.B2i32(S < B)
	if S < B {
		ar = B
		Q = S
		goto aI
	}
	T = S
	C = dF
	D = R
b:
	E = i + A
	as = base.B2i32(r < i)
	if as == 0 {
		goto aP
	}
	b0 = T
aQ:
	b1 = i - 1
	if r < i {
		goto aR
	}
	b2 = o
aS:
	if r < i {
		goto aT
	}
	b3 = E
aU:
	bm = E
	bn = as
	af = b0
	bo = b1
	ag = C
	o = b2
	p = b3
	bp = D
	bq = A
	br = u
	goto n
aJ:
	base.MemoryCopy(m, k+8, bY, g)
	goto aK
aL:
	base.MemoryCopy(m, bY, R, g)
	goto aM
aN:
	base.MemoryCopy(m, R, k+8, g)
	goto aO
aV:
	b4 = E
	b5 = as
	b6 = bZ
	b7 = C
	b8 = D
	goto D
aP:
	bZ = base.B2i32(r <= E)
	if r <= E {
		goto aV
	}
	b0 = bZ
	goto aQ
aR:
	b2 = b1
	goto aS
aT:
	b3 = p
	goto aU
E:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if dH&32 != 0 {
		goto aW
	}
	dI = *(*int32)(unsafe.Add(a, uint32(U+20)))
	b9 = dI
aX:
	dJ = *(*int32)(unsafe.Add(a, uint32(b9+i<<(uint(l)%32)<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = dJ
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = at
	au = f + 20
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = dK + 1
	av = at << (uint(l) % 32)
	ca = at
	aw = U
	cb = au
	goto F
aW:
	b9 = U + 12
	goto aX
G:
	m.StepsLeft = b - 1
	dM = Fn3947(m, aw, av)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ax = av
		ay = ca
		az = aw
		aA = b6
		aB = i
		aC = b7
		aD = cb
		aE = b8
		aF = A
		aG = u
		aH = 2
		goto a
	}
	goto d
H:
	m.G0 = k + 16
	goto I
}
func Fn4838(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cq, cr, cs, ct, cu, A, cv, cw, cx, cy, cz, cA, cB, e, Q int32
	var R, S, bE, g, d, cC, cD, cE, cF, cG, cH, cI, c, cJ, K, cK int32
	var cL, bF, bG, bH, T, bc, s, bI, cM, U, cN, bJ, bd, be, bf, cO int32
	var bK, cP, cQ, bL, au, cR, bM, cS, B, bg, cT, f, r, C, cU, cV int32
	var bN, bO, cW, bP, bQ, bh, D, E, cX, V, bR, bi, bj, bk, cY, bS int32
	var cZ, c0, bT, av, c1, bU, c2, x, c3, bV, c4, c5, bl, bm, aw, c6 int32
	var bn, c7, c8, c9, da, db, ax, dc, dd, de, df, ay, bo, bp, bq, dg int32
	var dh, di, dj, dk, dl, dm, dn, bW, bX, do, dp, bY, dq, dr, ds, dt int32
	var du, dv, dw, az, dx, dy, dz, bZ, dA, b0, dB, t, h, b1, b2, u int32
	var F, G, dC, L, H, dD, dE, b3, y, dF, b4, b5, br, I, aA, N int32
	var dG, aB, bs, bt, dH, dI, dJ, b6, dK, b7, dL, b8, dM, b9, ca, aC int32
	var W, aD, dN, dO, dP, bu, dQ, X, aE, v, cb, cc, cd, Y, dR, ce int32
	var dS, w, aF, aG, dT, cf, dU, dV, dW, bv, dX, cg, dY, ch, ci, dZ int32
	var d0, bw, bx, d1, cj, d2, aH, Z, aI, aa, ab, d3, d4, d5, d6, d7 int32
	var d8, ac, d9, ea, eb, ec, ed, aJ, by, bz, bA, bB, ee, ef, eg, eh int32
	var ei, ej, ek, el, ck, em, en, cl, eo, ep, eq, er, es, et, eu, ad int32
	var ev, ew, ex, cm, ey, ae, ez, cn, eA, co, cp, aK, aL, aM, af, aN int32
	var aO, aP, eB, O, ag, ah, ai, aj, ak, al, eC, eD, eE, bC, aQ, aR int32
	var aS, aT, aU, aV, eF, eG, aW, eH, eI, eJ, am, P, an, ao, ap, aq int32
	var ar, as, eK, eL, eM, bD, aX, aY, aZ, a0, a1, a2, a3, eN, eO, a4 int32
	var eP, eQ, eR, a5, a6, at, a7, a8, a9, ba, bb, eS, eT, eU, i, j int32
	var k, l, n, o, p, q, eV, eW, eX, eY, eZ, e0, J, e1, e2, e3 int32
	z = 0
	cq = m.G1
	if cq == 2 {
		goto k
	}
	e = l0
	Q = z
	R = z
	S = z
	bE = z
	g = z
	d = z
l:
	cC = m.G1
	if cC == 2 {
		goto m
	}
	c = z
n:
	cJ = m.G1
	if cJ != 0 {
		goto o
	}
	K = base.B2i32(e == 0)
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	T = Q
	bc = R
	s = S
	bI = K
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	be = bc
	bf = bI
t:
	cO = m.G1
	bK = 0
	if base.B2i32(cO == bK)|base.B2i32(c == bK) != 0 {
		goto u
	}
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	bL = be
	au = bf
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	f = T
	r = bL
	C = au
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	bh = e
	D = s
	E = g
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	bj = bh
	bk = C
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 1) != 0 {
		goto E
	}
F:
	c0 = m.G1
	if c0 == 0 {
		goto G
	}
	bT = bj
	av = bk
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	bl = bT
	bm = f
	aw = av
J:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(c == 2) != 0 {
		goto K
	}
	b0 = D
L:
	dB = m.G1
	if dB != 0 {
		goto M
	}
	t = r + 36
N:
	h = bl
	b1 = bm
	b2 = r
	u = b0
	F = aw
	G = E
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = m.G1
	if dC == 0 {
		goto P
	}
	br = b1
	I = b2
	aA = F
	N = G
Q:
	dG = m.G1
	if dG == 0 {
		goto R
	}
	bt = br
S:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(c == 3) != 0 {
		goto T
	}
U:
	dJ = m.G1
	if dJ == 0 {
		goto V
	}
	b6 = bt
W:
	dK = m.G1
	if dK == 0 {
		goto X
	}
	aC = h
	W = b6
	aD = aA
Y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(c == 4) != 0 {
		goto Z
	}
	bu = u
aa:
	dQ = m.G1
	if dQ == 0 {
		h = aC
		b1 = W
		b2 = I
		u = bu
		F = aD
		G = N
		goto O
	}
	X = aC
	aE = W
	v = I
	cb = bu
	cc = aD
	cd = N
	Y = t
ab:
	dR = m.G1
	if dR == 0 {
		goto ac
	}
	w = cb
	aF = cc
	aG = cd
ad:
	dT = m.G1
	if aF != 0 {
		goto ae
	}
	cf = 1
af:
	if cf != 0 {
		goto ag
	}
	cg = X
ah:
	dY = m.G1
	if dY == 0 {
		goto ai
	}
	aH = cg
	Z = aE
	aI = w
	aa = aF
	ab = aG
aj:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(c == 6) != 0 {
		goto ak
	}
	ae = aI
al:
	ez = m.G1
	if ez == 0 {
		goto am
	}
	co = aH
	cp = ae
an:
	aK = co
	aL = Z
	aM = v
	af = cp
	aN = aa
	aO = ab
	aP = Y
b:
	eB = m.G1
	if eB == 0 {
		goto ao
	}
	O = aK
	ag = aL
	ah = aM
	ai = af
	aj = aN
	ak = aO
	al = aP
c:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(c == 7) != 0 {
		goto ap
	}
aq:
	eE = m.G1
	if eE == 0 {
		goto ar
	}
	bC = O
	aQ = ag
	aR = ah
	aS = ai
	aT = aj
	aU = ak
	aV = al
f:
	eF = m.G1
	if eF == 0 {
		goto as
	}
	aW = bC
at:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 8) != 0 {
		goto au
	}
av:
	eJ = m.G1
	if eJ == 0 {
		goto aw
	}
	am = aW
	P = aQ
	an = aR
	ao = aS
	ap = aT
	aq = c
	ar = aU
	as = aV
d:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aq == 9) != 0 {
		goto ax
	}
ay:
	eM = m.G1
	if eM == 0 {
		goto az
	}
	bD = am
	aX = P
	aY = an
	aZ = ao
	a0 = ap
	a1 = aq
	a2 = ar
	a3 = as
g:
	eN = m.G1
	if eN == 0 {
		goto aA
	}
	a4 = bD
aB:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(a1 == 10) != 0 {
		goto aC
	}
aD:
	eR = m.G1
	if eR == 0 {
		goto aE
	}
	a5 = a4
	a6 = aX
	at = aY
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	bb = a3
e:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(a9 == 11) != 0 {
		goto aF
	}
aG:
	eU = m.G1
	if eU == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 28
	cu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	cw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = cv
	Q = cB
	R = cw
	S = cA
	bE = cx
	g = cy
	d = cz
	goto l
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = q
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = p
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 28
	m.StepsLeft = b
	return 0
m:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	c = cI
	goto n
o:
	K = bE
	goto p
q:
	if K != 0 {
		O = e
		ag = Q
		ah = R
		ai = S
		aj = K
		ak = g
		al = d
		goto c
	}
	if e&3 != 0 {
		O = e
		ag = Q
		ah = R
		ai = S
		aj = K
		ak = g
		al = d
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if cL&31 != 12 {
		O = e
		ag = Q
		ah = R
		ai = S
		aj = K
		ak = g
		al = d
		goto c
	}
	bF = e + 16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = bG & -2
	T = bG
	bc = bH
	s = bH
	bI = bF
	goto r
s:
	U = bc
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = base.B2i32(U == 27746352)
	if U == 27746352 {
		bL = U
		au = cN
		goto x
	}
	bJ = U + 52
	bd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bd != 0 {
		U = bd
		goto aI
	}
	be = bd
	bf = bJ
	goto t
u:
	m.StepsLeft = b - 1
	Fn5019(m, s, 27746352)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = e
		j = T
		k = be
		l = s
		n = bf
		o = g
		p = d
		q = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bM = e + 20
	if T&1 == 0 {
		goto aJ
	}
	B = bM
aK:
	if B == 0 {
		bC = e
		aQ = T
		aR = B
		aS = s
		aT = au
		aU = g
		aV = d
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if bg == 10 {
		bC = e
		aQ = bg
		aR = B
		aS = s
		aT = au
		aU = g
		aV = d
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(B+36)))
	f = bg
	r = B
	C = base.B2i32(cT == 0)
	goto z
aJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bM)))
	B = cS
	goto aK
A:
	if C != 0 {
		X = e
		aE = f
		v = r
		cb = s
		cc = C
		cd = g
		Y = d
		goto ab
	}
	cV = base.B2i32(f == 0)
	if f == 0 {
		am = cV
		P = f
		an = r
		ao = s
		ap = C
		aq = c
		ar = g
		as = d
		goto d
	}
	bN = f & 3
	if bN != 0 {
		am = bN
		P = f
		an = r
		ao = s
		ap = C
		aq = c
		ar = g
		as = d
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = base.B2i32(bO&31 != 12)
	if bO&31 != 12 {
		am = cW
		P = f
		an = r
		ao = s
		ap = C
		aq = c
		ar = g
		as = d
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bQ = bP & -2
	bh = bQ
	D = bP
	E = bQ
	goto B
C:
	V = bh
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = base.B2i32(V == 27746584)
	if V == 27746584 {
		bT = V
		av = bR
		goto H
	}
	bi = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if bi != 0 {
		V = bi
		goto aL
	}
	bj = bi
	bk = bR
	goto D
E:
	m.StepsLeft = b - 1
	Fn5019(m, E, 27746584)
	a = m.M
	b = m.StepsLeft
	bS = 1
	cZ = m.G1
	if cZ == bS {
		i = bj
		j = f
		k = r
		l = D
		n = bk
		o = E
		p = d
		q = bS
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bU = f + 20
	if D&1 == 0 {
		goto aM
	}
	x = bU
aN:
	c3 = base.B2i32(x == 0)
	if x == 0 {
		bD = c3
		aX = x
		aY = r
		aZ = D
		a0 = av
		a1 = c
		a2 = E
		a3 = d
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)))
	c4 = base.B2i32(bV == 10)
	if bV == 10 {
		bD = c4
		aX = x
		aY = r
		aZ = D
		a0 = av
		a1 = c
		a2 = E
		a3 = d
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bl = 0
	bm = x
	aw = c5
	goto J
aM:
	c2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	x = c2
	goto aN
K:
	bn = 0
	c7 = m.G1
	if c7 == 2 {
		goto aO
	}
	ay = aw
	bo = 3121
	bp = bn
	bq = bn
aP:
	dg = m.G1
	dh = m.G1
	if dh == 2 {
		goto aQ
	}
	bW = bn
aR:
	if base.B2i32(dg == 0)|base.B2i32(bW == 0) != 0 {
		goto aS
	}
	bY = ay
aT:
	dq = m.G1
	if dq == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dA = m.G1
	if dA == 1 {
		i = bl
		j = bm
		k = r
		l = D
		n = aw
		o = E
		p = d
		q = 2
		goto a
	}
	b0 = bZ
	goto L
aO:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)))
	dd = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	df = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = dc
	bo = dd
	bp = de
	bq = df
	goto aP
aV:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bX
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bq
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bZ = 0
	goto h
aQ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bW = dn
	goto aR
aS:
	bX = 0
	m.StepsLeft = b - 1
	do = Fn10787(m, ay, bo, bp, bq, 10, bX)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aV
	}
	bY = do
	goto aT
aU:
	bZ = bY
	goto h
M:
	t = d
	goto N
P:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	H = *(*int32)(unsafe.Add(a, uint32(L)))
	if H&8192 == 0 {
		goto aW
	}
	if int32(uint32(H)>>15)&127 <= h {
		aK = h
		aL = H
		aM = L
		af = u
		aN = F
		aO = G
		aP = t
		goto b
	}
	b3 = L + 12
aX:
	y = *(*int32)(unsafe.Add(a, uint32(b3+h<<2)))
	if y == 0 {
		a5 = h
		a6 = H
		at = y
		a7 = u
		a8 = F
		a9 = c
		ba = G
		bb = t
		goto e
	}
	if y&3 != 0 {
		a5 = h
		a6 = H
		at = y
		a7 = u
		a8 = F
		a9 = c
		ba = G
		bb = t
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if dF&31 != 12 {
		a5 = h
		a6 = H
		at = y
		a7 = u
		a8 = F
		a9 = c
		ba = G
		bb = t
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	b5 = b4 & -2
	br = b5
	I = y
	aA = b5
	N = b4
	goto Q
aW:
	dD = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if dD <= h {
		aK = h
		aL = H
		aM = L
		af = u
		aN = F
		aO = G
		aP = t
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(L+20)))
	b3 = dE
	goto aX
R:
	aB = br
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 27746648 {
		b6 = aB
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aB+52)))
	if bs != 0 {
		aB = bs
		goto aY
	}
	bt = bs
	goto S
T:
	m.StepsLeft = b - 1
	Fn5019(m, aA, 27746648)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = h
		j = bt
		k = I
		l = u
		n = aA
		o = N
		p = t
		q = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	b7 = I + 20
	if N&1 != 0 {
		goto aZ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = dL
a0:
	dM = *(*int32)(unsafe.Add(a, uint32(b8+16)))
	b9 = dM + 4
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca == 0 {
		goto a1
	}
	aC = h + 1
	W = ca
	aD = b9
	goto Y
aZ:
	b8 = b7
	goto a0
a1:
	m.StepsLeft = b
	return 2
Z:
	m.StepsLeft = b - 1
	dO = m.T0[W].(func(*base.Module, int32, int32) int32)(m, I, u)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = aC
		j = W
		k = I
		l = u
		n = aD
		o = N
		p = t
		q = 4
		goto a
	}
	bu = dO
	goto aa
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(v+40)))
	dS = *(*int32)(unsafe.Add(a, uint32(v+8)))
	w = dS
	aF = base.B2i32(ce == 0)
	aG = ce
	goto ad
ae:
	cf = dT
	goto af
ag:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(c == 5) != 0 {
		goto a2
	}
	bv = X
a3:
	dX = m.G1
	if dX == 0 {
		goto a4
	}
	cg = bv
	goto ah
a2:
	m.StepsLeft = b - 1
	dV = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aE, w, X)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = X
		j = aE
		k = v
		l = w
		n = aF
		o = aG
		p = Y
		q = 5
		goto a
	}
	bv = dV
	goto a3
a4:
	m.StepsLeft = b
	return bv
ai:
	if w == 0 {
		goto a5
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if ci&8192 != 0 {
		goto a6
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(w+12)))
	d0 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	bw = dZ
	bx = d0
i:
	d1 = *(*int32)(unsafe.Add(a, uint32(v+44)))
	cj = v + 32
	d2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	aH = bx
	Z = bw
	aI = d2
	aa = d1
	ab = cj
	goto aj
a5:
	ch = 0
	bw = ch
	bx = ch
	goto i
a6:
	bw = int32(uint32(ci)>>15) & 127
	bx = w + 12
	goto i
ak:
	d4 = m.G1
	if d4 == 2 {
		goto a7
	}
	aJ = aI
	by = 3569
	bz = Z
	bA = aH
	bB = aa
a8:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto a9
	}
	ck = 0
ba:
	if base.B2i32(ee == 0)|base.B2i32(ck == 0) != 0 {
		goto bb
	}
	cl = aJ
bc:
	eo = m.G1
	if eo == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		i = aH
		j = Z
		k = v
		l = aI
		n = aa
		o = ab
		p = Y
		q = 6
		goto a
	}
	ae = cm
	goto al
a7:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	aJ = d9
	by = ea
	bz = eb
	bA = ec
	bB = ed
	goto a8
be:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bB
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	cm = 0
	goto j
a9:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	ck = el
	goto ba
bb:
	m.StepsLeft = b - 1
	em = Fn10787(m, aJ, by, bz, bA, 10, bB)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto be
	}
	cl = em
	goto bc
bd:
	cm = cl
	goto j
am:
	cn = base.B2i32(ae != 10)
	if ae != 10 {
		aK = cn
		aL = Z
		aM = v
		af = ae
		aN = aa
		aO = ab
		aP = Y
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ab)))
	co = cn
	cp = eA
	goto an
ao:
	m.StepsLeft = b
	return af
ap:
	m.StepsLeft = b - 1
	Fn5020(m, O, 25212457)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		i = O
		j = ag
		k = ah
		l = ai
		n = aj
		o = ak
		p = al
		q = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = eG
	goto at
au:
	m.StepsLeft = b - 1
	Fn4979(m, aW, 25212420, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		i = aW
		j = aQ
		k = aR
		l = aS
		n = aT
		o = aU
		p = aV
		q = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn5020(m, P, 25212400)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		i = am
		j = P
		k = an
		l = ao
		n = ap
		o = ar
		p = as
		q = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	eO = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = eO
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4979(m, a4, 25212364, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = a4
		j = aX
		k = aY
		l = aZ
		n = a0
		o = a2
		p = a3
		q = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn5020(m, at, 25166915)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		i = a5
		j = a6
		k = at
		l = a7
		n = a8
		o = ba
		p = bb
		q = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dB, dC, dD, dE, dF, z, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var c, A, i, ca, cb, cc, ab, ac, ad, dP, dQ, dR, dS, dT, dU, dV int32
	var f, dW, dX, cd, ce, P, ae, dY, cf, bf, dZ, cg, bg, d0, bh, F int32
	var g, d1, ch, d2, G, ci, d3, K, Q, cj, d4, af, H, R, ag, d5 int32
	var ck, cl, d6, d7, L, ah, cm, d8, bi, bj, S, cn, d9, T, ai, aj int32
	var ak, al, am, ea, co, eb, ec, ed, ee, ef, cp, eg, eh, an, bk, ei int32
	var ej, ek, el, em, en, eo, ep, cq, bl, cr, eq, er, cs, es, et, eu int32
	var ev, ew, ex, ey, ct, ez, eA, eB, cu, eC, bm, eD, U, ao, ap, aq int32
	var ar, as, at, eE, eF, eG, eH, eI, eJ, bn, eK, eL, eM, au, bo, bp int32
	var eN, eO, eP, eQ, eR, eS, eT, bq, eU, cv, eV, eW, br, eX, cw, eY int32
	var eZ, cx, cy, e0, e1, e2, e3, e4, e5, bs, e6, e7, e8, cz, e9, fa int32
	var V, av, aw, ax, ay, az, aA, fb, cA, cB, fc, fd, fe, ff, fg, bt int32
	var fh, fi, fj, aB, bu, bv, fk, fl, fm, fn, fo, fp, fq, bw, fr, cC int32
	var fs, ft, bx, fu, cD, fv, fw, cE, cF, fx, fy, fz, fA, fB, fC, by int32
	var fD, fE, fF, fG, fH, bz, bA, bB, aC, bC, bD, aD, fI, cG, cH, cI int32
	var bE, u, e, aE, v, w, fJ, fK, fL, W, aF, fM, fN, fO, fP, cJ int32
	var C, fQ, y, fR, fS, fT, aG, fU, fV, fW, cK, cL, fX, I, fY, bF int32
	var aH, bG, fZ, f0, N, O, x, d, s, h, t, f1, bH, X, f2, aI int32
	var f3, f4, f5, f6, cM, aJ, f7, cN, cO, cP, cQ, f8, f9, ga, cR, Y int32
	var gb, bI, gc, gd, ge, gf, gg, cS, gh, gi, bJ, cT, gj, bK, gk, gl int32
	var gm, gn, gp, gq, gr, gs, cU, gt, gu, bL, gv, cV, gw, gx, bM, gy int32
	var gz, gA, gB, gC, gD, cW, gE, gF, gG, cX, gH, aK, gI, bN, gJ, gK int32
	var gL, gM, gN, aL, gO, gP, gQ, gR, bO, aM, bP, cY, gS, gT, gU, gV int32
	var gW, gX, gY, bQ, gZ, g0, aN, g1, g2, aO, g3, cZ, c0, g4, g5, Z int32
	var g6, g7, g8, bR, bS, g9, ha, c1, hb, c2, hc, c3, c4, c5, c6, hd int32
	var he, hf, hg, hh, hi, aP, hj, hk, hl, c7, hm, D, hn, aQ, ho, aR int32
	var hp, bT, hq, hr, hs, ht, hu, c8, hv, hw, aS, c9, hx, hy, hz, hA int32
	var hB, hC, hD, da, hE, db, J, dc, hF, hG, hH, dd, hI, hJ, bU, hK int32
	var de, hL, hM, hN, hO, hP, hQ, hR, df, hS, hT, hU, dg, hV, aa, hW int32
	var aT, hX, aU, hY, dh, hZ, h0, h1, h2, h3, aV, h4, h5, h6, h7, bV int32
	var bW, aW, di, h8, h9, ia, ib, ic, id, ie, dj, ig, ih, bX, bY, ii int32
	var dk, ij, ik, il, im, in, io, ip, iq, ir, aX, is, it, iu, iv, bZ int32
	var iw, ix, dl, iy, iz, iA, iB, iC, aY, iD, iE, iF, iG, b0, b1, aZ int32
	var dm, iH, iI, iJ, iK, iL, iM, iN, dn, iO, iP, b2, b3, iQ, do, iR int32
	var iS, iT, iU, iV, iW, iX, iY, iZ, a0, i0, i1, i2, i3, a1, a2, i4 int32
	var a3, i5, i6, i7, i8, i9, ja, dp, jb, jc, a4, b4, jd, je, jf, jg int32
	var jh, ji, jj, jk, dq, dr, jl, jm, ds, jn, jo, jp, jq, jr, js, jt int32
	var dt, ju, jv, jw, du, jx, dv, jy, jz, a5, jA, jB, jC, jD, jE, jF int32
	var b5, jG, jH, jI, a6, b6, a7, jJ, jK, jL, jM, jN, jO, jP, b7, jQ int32
	var dw, jR, jS, jT, dx, jU, jV, dy, jW, jX, jY, jZ, j0, j1, b8, j2 int32
	var j3, j4, dz, j5, dA, j6, a8, a9, ba, bb, bc, bd, be, j7, j8, b9 int32
	var j9, ka, kb, j, k, l, n, o, p, q, r, kc, kd, ke, kf, kg int32
	var kh, B, ki, kj, kk int32
	_, _, _ = ij, iR, jT
	E = 0
	dB = m.G1
	if dB == 2 {
		goto w
	}
	c = l0
	A = l1
	i = l2
	ca = E
	cb = E
	cc = E
	ab = E
	ac = E
	ad = E
x:
	dP = m.G1
	if dP == 2 {
		goto y
	}
	f = E
z:
	dW = m.G1
	if dW == 0 {
		goto A
	}
	bh = ca
	F = cb
	g = cc
B:
	d1 = m.G1
	if d1 == 0 {
		goto C
	}
	T = c
	ai = A
	aj = bh
	ak = ab
	al = ac
	am = ad
D:
	ea = m.G1
	co = 0
	if base.B2i32(ea == co)|base.B2i32(f == co) != 0 {
		goto E
	}
	bm = F
F:
	eD = m.G1
	if eD == 0 {
		N = T
		O = ai
		x = aj
		d = bm
		s = ak
		h = al
		t = am
		goto b
	}
	U = T
	ao = ai
	ap = aj
	aq = bm
	ar = ak
	as = al
	at = am
e:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
H:
	fa = m.G1
	if fa == 0 {
		goto I
	}
	V = U
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
	aA = at
f:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
K:
	fH = m.G1
	if fH == 0 {
		goto L
	}
	bz = V
	bA = av
	bB = aw
	aC = ax
	bC = ay
	bD = az
	aD = aA
g:
	fI = m.G1
	if fI == 0 {
		goto M
	}
	cG = bB
	cH = aC
N:
	cI = bz
	bE = bA
	u = cG
	e = cH
	aE = bC
	v = bD
	w = aD
O:
	fJ = m.G1
	if fJ == 0 {
		goto P
	}
	W = cI
	aF = bE
Q:
	fM = m.G1
	if fM|aF != 0 {
		goto R
	}
	C = e >> 1
S:
	fQ = m.G1
	if fQ != 0 {
		goto T
	}
	y = g + 24
U:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
	aG = W
W:
	fU = m.G1
	if fU == 0 {
		goto X
	}
	aH = aG
	bG = C
Y:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
aa:
	N = aH
	O = bG
	x = u
	d = e
	s = y
	h = v
	t = w
b:
	f1 = m.G1
	if f1 == 0 {
		goto ab
	}
	bH = N
	X = O
ac:
	f2 = m.G1
	if f2 == 0 {
		goto ad
	}
	aI = bH
ae:
	f3 = m.G1
	if f3|aI != 0 {
		goto af
	}
	aJ = d >> 1
ag:
	f7 = m.G1
	if f7 == 0 {
		goto ah
	}
	cR = aJ
ai:
	Y = cR
aj:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	aK = X
al:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(f == 8) != 0 {
		goto am
	}
	D = Y
an:
	hn = m.G1
	if hn != 0 {
		goto ao
	}
	aQ = base.B2i32(x == 2)
ap:
	ho = m.G1
	if ho == 0 {
		goto aq
	}
	aR = aQ
ar:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(f == 9) != 0 {
		goto as
	}
	aa = aR
at:
	hW = m.G1
	if hW != 0 {
		goto au
	}
	aT = base.B2i32(h == 2)
av:
	hX = m.G1
	if hX == 0 {
		goto aw
	}
	aU = aT
ax:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
az:
	bZ = aU
aA:
	iw = m.G1
	if iw == 0 {
		goto aB
	}
aC:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
aE:
	a1 = aa
	a2 = bZ
aF:
	i4 = m.G1
	if i4 == 0 {
		goto aG
	}
	a3 = D
aH:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
	dv = a3
aJ:
	jy = m.G1
	if jy == 0 {
		goto aK
	}
	a5 = dv
aL:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(f == 13) != 0 {
		goto aM
	}
	dA = a5
aN:
	j6 = m.G1
	if j6 == 0 {
		goto aO
	}
	a8 = dA
	a9 = a1
	ba = a2
	bb = d
	bc = s
	bd = h
	be = t
d:
	j7 = m.G1
	if j7 == 0 {
		goto aP
	}
	b9 = a8
aQ:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(f == 14) != 0 {
		goto aR
	}
aS:
	kb = m.G1
	if kb == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 36
	dF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = dG
	A = dO
	i = dH
	ca = dI
	cb = dJ
	cc = dK
	ab = dL
	ac = dM
	ad = dN
	goto x
a:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = r
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = q
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 36
	m.StepsLeft = b
	return 0
y:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	f = dV
	goto z
A:
	dX = m.G0
	cd = dX - 32
	m.G0 = cd
	if i == 0 {
		goto h
	}
	if i&3 != 0 {
		goto h
	}
	P = i + 4
c:
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if ae == 0 {
		goto aU
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if dY&8220 != 0 {
		goto aV
	}
	cg = ae
aW:
	bg = cg
aX:
	d0 = *(*int32)(unsafe.Add(a, _consts[42]))
	bh = base.B2i32(bg != d0)
	F = bg
	g = cd
	goto B
h:
	switch i {
	case 0:
		P = 28505444
		goto c
	default:
	case 2:
		goto aY
	case 6:
		goto aZ
	}
	if i&1 != 0 {
		goto a0
	}
	ce = 28506972
a1:
	P = ce
	goto c
aZ:
	P = 28505440
	goto c
aY:
	P = 28505436
	goto c
a0:
	ce = 28505372
	goto a1
aU:
	bg = 0
	goto aX
aV:
	cf = ae
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(cf+20)))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if dZ&8220 != 0 {
		cf = bf
		goto a2
	}
	cg = bf
	goto aW
C:
	if bh == 0 {
		goto a3
	}
	d6 = base.B2i32(c < 0)
	if c < 0 {
		V = c
		av = A
		aw = d6
		ax = F
		ay = ab
		az = ac
		aA = ad
		goto f
	}
	if c == 0 {
		goto a4
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	L = 1
	ah = d7
a5:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ah
	if uint32(c) <= uint32(L) {
		goto a6
	}
	cm = L << 2
	d8 = *(*int32)(unsafe.Add(a, uint32(cm+A)))
	bi = cm
	bj = d8
	S = L + 1
a7:
	cn = base.B2i32(c != S)
	if c != S {
		V = c
		av = cn
		aw = ah
		ax = F
		ay = bi
		az = bj
		aA = S
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[43]))
	T = d9
	ai = cn
	aj = ah
	ak = bi
	al = bj
	am = S
	goto D
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	ch = 1
	d2 = base.B2i32(c <= 0)
	if c <= 0 {
		U = c
		ao = A
		ap = ch
		aq = d2
		ar = ab
		as = ac
		at = ad
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = G
	ci = 2
	if c != 1 {
		goto a8
	}
	K = ch
	Q = ci
a9:
	if uint32(c) <= uint32(K) {
		goto ba
	}
	cj = K << 2
	d4 = *(*int32)(unsafe.Add(a, uint32(cj+A)))
	af = cj
	H = K + 1
	R = d4
bb:
	ag = base.B2i32(c != H)
	if c != H {
		U = c
		ao = ag
		ap = af
		aq = G
		ar = H
		as = R
		at = Q
		goto e
	}
	d5 = base.B2i32(c != 1)
	if c != 1 {
		bz = d5
		bA = ag
		bB = af
		aC = G
		bC = H
		bD = R
		aD = Q
		goto g
	}
	ck = base.B2i32(G&1 == 0)
	if G&1 == 0 {
		bz = ck
		bA = ag
		bB = af
		aC = G
		bC = H
		bD = R
		aD = Q
		goto g
	}
	cl = 2
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cl
	cI = ck
	bE = ag
	u = cl
	e = G
	aE = H
	v = R
	w = Q
	goto O
a8:
	d3 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	K = 2
	Q = d3
	goto a9
ba:
	af = K
	H = K
	R = ci
	goto bb
a4:
	L = 0
	ah = 2
	goto a5
a6:
	bi = L
	bj = 2
	S = L
	goto a7
E:
	eb = m.G1
	if eb == 2 {
		goto bc
	}
	an = F
	bk = T
bd:
	ei = m.G1
	ej = m.G1
	if ej == 2 {
		goto be
	}
	cq = 0
bf:
	if base.B2i32(ei == 0)|base.B2i32(cq == 0) != 0 {
		goto bg
	}
	cs = an
bh:
	es = m.G1
	if es == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eC = m.G1
	if eC == 1 {
		j = T
		k = ai
		l = aj
		n = F
		o = ak
		p = al
		q = am
		r = 0
		goto a
	}
	bm = cu
	goto F
bc:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(cp)))
	eh = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	an = eg
	bk = eh
	goto bd
bj:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bl
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = an
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = bk
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	cu = 0
	goto i
be:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	cq = ep
	goto bf
bg:
	bl = 0
	cr = 1
	m.StepsLeft = b - 1
	eq = Fn10649(m, an, bk, bl, cr, bl)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cr {
		goto bj
	}
	cs = eq
	goto bh
bi:
	cu = cs
	goto i
G:
	eF = m.G1
	if eF == 2 {
		goto bk
	}
	au = U
	bo = 1
	bp = 3
bl:
	eN = m.G1
	if eN == 2 {
		goto bm
	}
	bq = 0
bn:
	eU = m.G1
	cv = 0
	if base.B2i32(eU == cv)|base.B2i32(bq == cv) != 0 {
		goto bo
	}
	br = au
bp:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(bq == 1) != 0 {
		goto bq
	}
br:
	eZ = m.G1
	if eZ == 0 {
		goto bs
	}
bt:
	cz = 1
	e9 = m.G1
	if e9 == cz {
		j = U
		k = ao
		l = ap
		n = aq
		o = ar
		p = as
		q = at
		r = cz
		goto a
	}
	goto H
bk:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bn)))
	eL = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	au = eK
	bo = eL
	bp = eM
	goto bl
j:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = cy
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cx
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = bp
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto bt
bm:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bq = eT
	goto bn
bo:
	m.StepsLeft = b - 1
	eV = Fn10738(m, au, bo, bp)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		cx = au
		cy = 0
		goto j
	}
	br = eV
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5150(m, br)
	a = m.M
	b = m.StepsLeft
	cw = 1
	eY = m.G1
	if eY == cw {
		cx = br
		cy = cw
		goto j
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cA = 0
	cB = 2
	fc = m.G1
	if fc == cB {
		goto bu
	}
	aB = V
	bu = cA
	bv = cB
bv:
	fk = m.G1
	if fk == 2 {
		goto bw
	}
	bw = cA
bx:
	fr = m.G1
	cC = 0
	if base.B2i32(fr == cC)|base.B2i32(bw == cC) != 0 {
		goto by
	}
	bx = aB
bz:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(bw == 1) != 0 {
		goto bA
	}
bB:
	fw = m.G1
	if fw == 0 {
		goto bC
	}
bD:
	fG = m.G1
	if fG == 1 {
		j = V
		k = av
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = 2
		goto a
	}
	goto K
bu:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(bt)))
	fi = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	aB = fh
	bu = fi
	bv = fj
	goto bv
k:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = cF
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(by))) = cE
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bv
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	goto bD
bw:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bw = fq
	goto bx
by:
	m.StepsLeft = b - 1
	fs = Fn10738(m, aB, bu, bv)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		cE = aB
		cF = 0
		goto k
	}
	bx = fs
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5150(m, bx)
	a = m.M
	b = m.StepsLeft
	cD = 1
	fv = m.G1
	if fv == cD {
		cE = bx
		cF = cD
		goto k
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cG = aC
	cH = aD
	goto N
P:
	fK = base.B2i32(e == 2)
	if e == 2 {
		N = fK
		O = bE
		x = u
		d = e
		s = aE
		h = v
		t = w
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, _consts[44]))
	W = fL
	aF = base.B2i32(e&1 == 0)
	goto Q
R:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 3) != 0 {
		goto bE
	}
	cJ = aF
bF:
	C = cJ
	goto S
bE:
	m.StepsLeft = b - 1
	fO = Fn7346(m, e)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		j = W
		k = aF
		l = u
		n = e
		o = aE
		p = v
		q = w
		r = 3
		goto a
	}
	cJ = fO
	goto bF
T:
	y = aE
	goto U
V:
	m.StepsLeft = b - 1
	fS = Fn9322(m, W, C, y)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		j = W
		k = C
		l = u
		n = e
		o = y
		p = v
		q = w
		r = 4
		goto a
	}
	aG = fS
	goto W
X:
	fV = base.B2i32(aG == 0)
	if aG == 0 {
		N = fV
		O = C
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	fW = base.B2i32(i == 0)
	if i == 0 {
		a8 = fW
		a9 = C
		ba = u
		bb = e
		bc = y
		bd = v
		be = w
		goto d
	}
	cK = i & 3
	if cK != 0 {
		a8 = cK
		a9 = C
		ba = u
		bb = e
		bc = y
		bd = v
		be = w
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	fX = base.B2i32(cL&31 != 1)
	if cL&31 != 1 {
		a8 = fX
		a9 = C
		ba = u
		bb = e
		bc = y
		bd = v
		be = w
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(i+4))) = I
	fY = base.B2i32(I == 0)
	if I == 0 {
		N = I
		O = fY
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	bF = I & 3
	if bF != 0 {
		N = I
		O = bF
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	aH = I
	bG = bF
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5546(m, i, aH)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		j = aH
		k = bG
		l = u
		n = e
		o = y
		p = v
		q = w
		r = 5
		goto a
	}
	goto aa
ab:
	bH = 25213099
	X = base.B2i32(d == 2)
	goto ac
ad:
	if X != 0 {
		Y = bH
		goto aj
	}
	aI = base.B2i32(d&1 == 0)
	goto ae
af:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 6) != 0 {
		goto bG
	}
	cM = aI
bH:
	aJ = cM
	goto ag
bG:
	m.StepsLeft = b - 1
	f5 = Fn7346(m, d)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		j = aI
		k = X
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 6
		goto a
	}
	cM = f5
	goto bH
ah:
	cN = *(*int32)(unsafe.Add(a, _consts[18]))
	if cN == 0 {
		goto bI
	}
	cP = cN
bJ:
	if uint32(aJ) <= 76 {
		goto bK
	}
	cQ = 0
bL:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[19]))))
	f9 = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	m.StepsLeft = b - 1
	ga = Fn12498(m, f8+28445200, f9)
	a = m.M
	b = m.StepsLeft
	cR = ga
	goto ai
bI:
	cO = 28744644
	*(*int32)(unsafe.Add(a, _consts[18])) = cO
	cP = cO
	goto bJ
bK:
	cQ = aJ
	goto bL
ak:
	bI = 0
	gc = m.G1
	if gc == 2 {
		goto bM
	}
	bJ = bI
	cT = bI
bN:
	gj = m.G1
	if gj != 0 {
		goto bO
	}
	bK = 0
bP:
	gk = m.G1
	gl = m.G1
	if gl == 2 {
		goto bQ
	}
	cU = bI
bR:
	if base.B2i32(gk == 0)|base.B2i32(cU == 0) != 0 {
		goto bS
	}
	bL = bJ
bT:
	gv = m.G1
	if gv == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gH = m.G1
	if gH == 1 {
		j = Y
		k = X
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 7
		goto a
	}
	aK = cX
	goto al
bM:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(cS)))
	gi = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	bJ = gi
	cT = gh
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
	cW = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bK
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = bJ
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	cX = 0
	goto l
bO:
	bK = cT
	goto bP
bQ:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cU = gs
	goto bR
bS:
	m.StepsLeft = b - 1
	gt = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bV
	}
	bL = gt
	goto bT
bU:
	if bL < 0 {
		bM = bK
		goto m
	}
	cV = bL & 16777215
	gw = *(*int32)(unsafe.Add(a, _consts[45]))
	if gw <= cV {
		bM = 0
		goto m
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cV<<4)+uint32(_consts[46])))
	bM = gx
m:
	cX = bM
	goto l
am:
	bN = 0
	gJ = m.G1
	if gJ == 2 {
		goto bW
	}
	bO = Y
	aM = aK
	bP = bN
	cY = bN
bX:
	gS = m.G1
	if gS == 2 {
		goto bY
	}
	bQ = bN
bZ:
	gZ = m.G1
	if gZ == 0 {
		goto b0
	}
	aN = cY
b1:
	g1 = m.G1
	if g1 == 0 {
		goto b2
	}
	aO = bO
b3:
	g3 = m.G1
	cZ = 0
	if base.B2i32(g3 == cZ)|base.B2i32(bQ == cZ) != 0 {
		goto b4
	}
b5:
	g5 = m.G1
	if g5 == 0 {
		goto b6
	}
	Z = aO
b7:
	g6 = m.G1
	if g6 == 0 {
		goto b8
	}
	bR = bP
	bS = aN
b9:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(bQ == 1) != 0 {
		goto ca
	}
	c2 = Z
cb:
	hc = m.G1
	if hc == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hm = m.G1
	if hm == 1 {
		j = Y
		k = aK
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 8
		goto a
	}
	D = c7
	goto an
bW:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 16
	gN = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(aL)))
	gP = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bO = gO
	aM = gP
	bP = gR
	cY = gQ
	goto bX
o:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = c6
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = c3
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = c4
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	c7 = 0
	goto n
bY:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	bQ = gY
	goto bZ
b0:
	g0 = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aN = base.B2i32(g0 == 1)
	goto b1
b2:
	if aN != 0 {
		Z = bO
		goto b7
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = g2
	goto b3
b4:
	c0 = 0
	m.StepsLeft = b - 1
	Fn4979(m, aO, 25235132, c0)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		c3 = aO
		c4 = bP
		c5 = aN
		c6 = c0
		goto o
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	g7 = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	g8 = Fn12614(m, Z)
	a = m.M
	b = m.StepsLeft
	bR = g8
	bS = g7
	goto b9
ca:
	m.StepsLeft = b - 1
	ha = Fn9412(m, bS, Z, bR, aM)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	hb = m.G1
	if hb == c1 {
		c3 = Z
		c4 = bR
		c5 = bS
		c6 = c1
		goto o
	}
	c2 = ha
	goto cb
cc:
	c7 = c2
	goto n
ao:
	aQ = aK
	goto ap
aq:
	if aQ != 0 {
		a1 = aQ
		a2 = x
		goto aF
	}
	aR = g + 28
	goto ar
as:
	bT = 0
	hq = m.G1
	if hq == 2 {
		goto cd
	}
	aS = aR
	c9 = bT
ce:
	hx = m.G1
	if hx == 2 {
		goto cf
	}
	da = bT
cg:
	hE = m.G1
	if hE == 0 {
		goto ch
	}
	J = c9
	dc = bT
ci:
	hF = m.G1
	if hF == 0 {
		goto cj
	}
ck:
	hH = m.G1
	dd = 0
	if base.B2i32(hH == dd)|base.B2i32(da == dd) != 0 {
		goto cl
	}
	bU = J
cm:
	hK = m.G1
	if hK == 0 {
		goto cn
	}
co:
	de = bU
cp:
	hL = m.G1
	if hL == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hV = m.G1
	if hV == 1 {
		j = D
		k = aR
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 9
		goto a
	}
	aa = dg
	goto at
cd:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 8
	hu = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(c8)))
	hw = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aS = hv
	c9 = hw
	goto ce
cr:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = 0
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aS
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = J
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 8
	dg = 0
	goto p
cf:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	da = hD
	goto cg
ch:
	db = *(*int32)(unsafe.Add(a, uint32(aS)))
	J = db
	dc = base.B2i32(db == 0)
	goto ci
cj:
	if dc != 0 {
		goto q
	}
	if J&3 != 0 {
		goto q
	}
	hG = *(*int32)(unsafe.Add(a, uint32(J)))
	if hG&31 == 5 {
		de = J
		goto cp
	}
q:
	goto ck
cl:
	m.StepsLeft = b - 1
	hI = Fn7561(m, J, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto cr
	}
	bU = hI
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bU
	goto co
cq:
	dg = de
	goto p
au:
	aT = x
	goto av
aw:
	if aT != 0 {
		bZ = aT
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	aU = g + 16
	goto ax
ay:
	dh = 0
	hZ = m.G1
	if hZ == 2 {
		goto cs
	}
	bV = D
	bW = 25386011
	aW = aU
	di = dh
ct:
	h8 = m.G1
	if h8 == 2 {
		goto cu
	}
	dj = dh
cv:
	ig = m.G1
	if ig == 0 {
		goto cw
	}
	bY = di
cx:
	ii = m.G1
	dk = 0
	if base.B2i32(ii == dk)|base.B2i32(dj == dk) != 0 {
		goto cy
	}
cz:
	il = m.G1
	if il == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iv = m.G1
	if iv == 1 {
		j = D
		k = aa
		l = aU
		n = d
		o = s
		p = h
		q = t
		r = 10
		goto a
	}
	goto az
cs:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 16
	h3 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bV = h4
	bW = h5
	aW = h6
	di = h7
	goto ct
cB:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bV
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bY
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 16
	goto r
cu:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	dj = ie
	goto cv
cw:
	ih = m.G0
	bX = ih - 16
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = aW
	bY = bX
	goto cx
cy:
	m.StepsLeft = b - 1
	ij = Fn9296(m, bV, bW, aW)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cB
	}
	goto cz
cA:
	m.G0 = bY + 16
	goto r
aB:
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	goto aC
aD:
	dl = 0
	iy = m.G1
	if iy == 2 {
		goto cC
	}
	b0 = D
	b1 = 25387348
	aZ = g
	dm = dl
cD:
	iH = m.G1
	if iH == 2 {
		goto cE
	}
	dn = dl
cF:
	iO = m.G1
	if iO == 0 {
		goto cG
	}
	b3 = dm
cH:
	iQ = m.G1
	do = 0
	if base.B2i32(iQ == do)|base.B2i32(dn == do) != 0 {
		goto cI
	}
cJ:
	iT = m.G1
	if iT == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i3 = m.G1
	if i3 == 1 {
		j = D
		k = aa
		l = bZ
		n = d
		o = s
		p = h
		q = t
		r = 11
		goto a
	}
	goto aE
cC:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 16
	iC = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(aY)))
	iE = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	b0 = iD
	b1 = iE
	aZ = iF
	dm = iG
	goto cD
cL:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = b0
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b3
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 16
	goto s
cE:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dn = iN
	goto cF
cG:
	iP = m.G0
	b2 = iP - 16
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = aZ
	b3 = b2
	goto cH
cI:
	m.StepsLeft = b - 1
	iR = Fn9296(m, b0, b1, aZ)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		goto cL
	}
	goto cJ
cK:
	m.G0 = b3 + 16
	goto s
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	a3 = g + 28
	goto aH
aI:
	i6 = m.G1
	if i6 == 2 {
		goto cM
	}
	a4 = 1
	b4 = a3
cN:
	jd = m.G1
	je = m.G1
	if je == 2 {
		goto cO
	}
	dq = 0
cP:
	if base.B2i32(jd == 0)|base.B2i32(dq == 0) != 0 {
		goto cQ
	}
	ds = a4
cR:
	jn = m.G1
	if jn == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jx = m.G1
	if jx == 1 {
		j = a3
		k = a1
		l = a2
		n = d
		o = s
		p = h
		q = t
		r = 12
		goto a
	}
	dv = du
	goto aJ
cM:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 8
	ja = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(dp)))
	jc = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	a4 = jb
	b4 = jc
	goto cN
cT:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = dr
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = a4
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = b4
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 8
	du = 0
	goto t
cO:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	dq = jk
	goto cP
cQ:
	dr = 0
	m.StepsLeft = b - 1
	jl = Fn10874(m, a4, b4, dr)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		goto cT
	}
	ds = jl
	goto cR
cS:
	du = ds
	goto t
aK:
	jz = *(*int32)(unsafe.Add(a, _consts[47]))
	a5 = jz
	goto aL
aM:
	jB = m.G1
	if jB == 2 {
		goto cU
	}
	a6 = i
	b6 = a5
	a7 = d
cV:
	jJ = m.G1
	if jJ == 2 {
		goto cW
	}
	b7 = 0
cX:
	jQ = m.G1
	dw = 0
	if base.B2i32(jQ == dw)|base.B2i32(b7 == dw) != 0 {
		goto cY
	}
cZ:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(b7 == 1) != 0 {
		goto c0
	}
c1:
	jV = m.G1
	if jV == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j5 = m.G1
	if j5 == 1 {
		j = a5
		k = a1
		l = a2
		n = d
		o = s
		p = h
		q = t
		r = 13
		goto a
	}
	dA = dz
	goto aN
cU:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 12
	jF = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(b5)))
	jH = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	a6 = jG
	b6 = jH
	a7 = jI
	goto cV
v:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = dy
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = a6
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = a7
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 12
	dz = 0
	goto u
cW:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	b7 = jP
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn10596(m, a6)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		dy = 0
		goto v
	}
	goto cZ
c0:
	m.StepsLeft = b - 1
	jT = Fn10600(m, a6, b6, a7)
	a = m.M
	b = m.StepsLeft
	dx = 1
	jU = m.G1
	if jU == dx {
		dy = dx
		goto v
	}
	goto c1
c2:
	dz = a7
	goto u
aO:
	m.G0 = g + 32
	m.StepsLeft = b
	return i
aP:
	j8 = *(*int32)(unsafe.Add(a, _consts[48]))
	b9 = j8
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4979(m, b9, 25264991, 0)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		j = b9
		k = a9
		l = ba
		n = bb
		o = bc
		p = bd
		q = be
		r = 14
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, eT, eU, eV, eW, eX, u, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, cF, D, al, cG, E, am, F, G, L, an, N, H int32
	var I, fb, fc, fd, fe, ff, fg, fh, c, fi, fj, cH, Z, v, fk, fl int32
	var cI, cJ, bu, O, P, fm, ao, cK, bv, bw, bx, fn, cL, fo, fp, cM int32
	var aa, fq, cN, fr, by, fs, aF, bz, ft, aG, fu, fv, fw, fx, fy, aH int32
	var fz, fA, fB, fC, w, cO, ab, cP, fD, fE, fF, fG, fH, fI, fJ, bA int32
	var fK, ac, S, fL, fM, cQ, cR, bB, ap, aq, fN, aI, bC, bD, fO, cS int32
	var fP, fQ, cT, fR, cU, bE, fS, cV, cW, bF, aJ, bG, bH, fT, ar, aK int32
	var aL, aM, fU, cX, fV, fW, cY, cZ, c0, c1, c2, fX, fY, fZ, f0, f1 int32
	var f2, aN, f3, f4, f5, c3, c4, f6, bI, f7, f8, c5, f9, bJ, Q, ga int32
	var c6, gb, aO, d, gc, c7, gd, ge, gf, gg, gh, c8, gi, gj, aP, c9 int32
	var gk, gl, gm, gn, gp, gq, gr, da, gs, gt, bK, gu, db, gv, gw, dc int32
	var gx, gy, gz, gA, gB, gC, gD, dd, gE, gF, gG, de, gH, e, gI, gJ int32
	var aQ, gK, df, dg, dh, A, x, di, dj, bL, dk, aR, as, B, ad, gL int32
	var gM, dl, dm, dn, gN, gO, f, aS, aT, gP, bM, gQ, gR, gS, gT, gU int32
	var aU, gV, gW, gX, gY, aV, bN, do, dp, gZ, g0, g1, g2, g3, g4, g5 int32
	var dq, g6, g7, g8, bO, bP, g9, dr, ha, hb, ds, hc, hd, he, hf, hg int32
	var hh, hi, aW, hj, hk, hl, dt, hm, C, hn, du, at, aX, dv, ho, hp int32
	var bQ, hq, hr, hs, ht, hu, bR, hv, hw, hx, au, dw, dx, hy, hz, hA int32
	var hB, hC, hD, hE, dy, hF, dz, hG, aY, aZ, hH, dA, bS, hI, hJ, T int32
	var hK, bT, dB, hL, dC, dD, hM, hN, hO, hP, hQ, hR, bU, hS, hT, hU int32
	var dE, hV, dF, ae, hW, dG, av, a0, dH, hX, hY, bV, hZ, h0, h1, h2 int32
	var h3, bW, h4, h5, h6, aw, dI, dJ, h7, h8, h9, ia, ib, ic, id, dK int32
	var ie, dL, ig, a1, a2, ih, dM, bX, ii, ij, U, ik, bY, dN, il, dO int32
	var dP, im, in, io, ip, iq, ir, bZ, is, it, iu, dQ, iv, dR, af, iw int32
	var dS, ax, a3, dT, ix, iy, b0, iz, iA, iB, iC, iD, b1, iE, iF, iG int32
	var ay, dU, dV, iH, iI, iJ, iK, iL, iM, iN, dW, iO, dX, iP, a4, a5 int32
	var iQ, dY, b2, iR, iS, V, iT, b3, dZ, iU, d0, d1, iV, iW, iX, iY int32
	var iZ, i0, b4, i1, i2, i3, d2, i4, d3, ag, i5, d4, az, J, d5, i6 int32
	var i7, b5, i8, i9, ja, jb, jc, b6, jd, je, jf, aA, d6, d7, jg, jh int32
	var ji, jj, jk, jl, jm, d8, jn, d9, jo, a6, a7, jp, ea, b7, jq, jr int32
	var W, js, b8, eb, jt, ec, ed, ju, jv, jw, jx, jy, jz, b9, jA, jB int32
	var jC, ee, jD, ef, R, jE, a8, jF, jG, jH, X, jI, jJ, eg, jK, a9 int32
	var Y, jL, ca, jM, jN, jO, jP, jQ, cb, jR, jS, jT, aB, eh, ei, jU int32
	var jV, jW, jX, jY, jZ, j0, ej, j1, j2, j3, cc, cd, j4, ek, el, j5 int32
	var j6, em, j7, j8, j9, ka, kb, kc, kd, ce, ke, kf, kg, en, kh, ah int32
	var ki, kj, kk, cf, cg, aC, kl, km, kn, ba, ko, kp, kq, eo, kr, ep int32
	var bb, eq, er, es, et, eu, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var ks, ai, kt, ku, kv, kw, kx, aj, ky, kz, kA, kB, kC, kD, K, ev int32
	var ew, bc, cr, bd, kE, kF, kG, kH, kI, kJ, kK, cs, kL, ct, kM, ex int32
	var ey, be, cu, kN, cv, cw, cx, ez, kO, aD, bf, bg, bh, bi, kP, eA int32
	var kQ, kR, cy, kS, cz, cA, cB, cC, cD, kT, kU, eB, kV, kW, eC, eD int32
	var eE, eF, eG, eH, kX, kY, kZ, k0, k1, k2, ak, k3, k4, k5, k6, eI int32
	var eJ, eK, eL, eM, eN, eO, cE, eP, eQ, eR, eS, k7, bj, aE, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, k8, k9, la, g, h, i, j, k int32
	var l, n, o, p, q, r, s, t, lb, lc, ld, le, lf, lg, y, lh int32
	var li, lj int32
	_ = kU
	z = 0
	eT = m.G1
	if eT == 2 {
		goto r
	}
	cF = l0
	D = l1
	al = z
	cG = z
	E = z
	am = z
	F = z
	G = z
	L = z
	an = z
	N = z
	H = z
	I = z
s:
	fb = m.G1
	if fb == 2 {
		goto t
	}
	c = z
u:
	fi = m.G1
	if fi == 0 {
		goto v
	}
	Z = cF
	v = cG
w:
	fk = m.G1
	if fk == 0 {
		goto x
	}
	bu = Z
	O = am
	P = an
y:
	fm = m.G1
	if fm == 0 {
		goto z
	}
	bw = bu
	bx = al
A:
	fn = m.G1
	cL = 0
	if base.B2i32(fn == cL)|base.B2i32(c == cL) != 0 {
		goto B
	}
C:
	fp = m.G1
	if fp == 0 {
		goto D
	}
	cM = bw
	aa = bx
E:
	fq = m.G1
	if fq == 0 {
		goto F
	}
	aF = cM
	bz = D
G:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(c == 1) != 0 {
		goto H
	}
	bI = aF
I:
	f7 = m.G1
	if f7 == 0 {
		goto J
	}
	bJ = bI
	Q = bz
K:
	ga = m.G1
	if ga == 0 {
		goto L
	}
	aO = bJ
	d = N
M:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(c == 2) != 0 {
		goto N
	}
	e = L
O:
	gI = m.G1
	if gI == 0 {
		goto P
	}
	aQ = aO
Q:
	gK = m.G1
	if gK == 0 {
		goto R
	}
	dg = aQ
	dh = P
	A = I
S:
	x = dg
	di = Q
	dj = aa
	bL = E
	dk = O
	aR = F
	as = G
	B = dh
	ad = H
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = m.G1
	if gL == 0 {
		goto U
	}
	f = di
	aS = dj
	aT = dk
V:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(c == 3) != 0 {
		goto W
	}
	C = aT
X:
	hn = m.G1
	if hn == 0 {
		goto Y
	}
	at = aS
	aX = bL
Z:
	dv = 1
	ho = m.G1
	if ho|aX == 0 {
		ae = at<<(uint(dv)%32) | dv
		goto aa
	}
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(c == 4) != 0 {
		goto ab
	}
	dF = at
ac:
	ae = dF
aa:
	hW = m.G1
	if hW == 0 {
		goto ad
	}
	av = aX
	a0 = aR
ae:
	dH = 1
	hX = m.G1
	if hX|a0 == 0 {
		af = av<<(uint(dH)%32) | dH
		goto af
	}
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(c == 5) != 0 {
		goto ag
	}
	dR = av
ah:
	af = dR
af:
	iw = m.G1
	if iw == 0 {
		goto ai
	}
	ax = a0
	a3 = as
aj:
	dT = 1
	ix = m.G1
	if ix|a3 == 0 {
		ag = ax<<(uint(dT)%32) | dT
		goto ak
	}
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	d3 = ax
am:
	ag = d3
ak:
	i5 = m.G1
	if i5 == 0 {
		goto an
	}
	az = a3
	J = ad
ao:
	d5 = 1
	i6 = m.G1
	if i6|J == 0 {
		R = az<<(uint(d5)%32) | d5
		goto ap
	}
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(c == 7) != 0 {
		goto aq
	}
	ef = az
ar:
	R = ef
ap:
	jE = m.G1
	if jE == 0 {
		goto as
	}
	a8 = ae
at:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(c == 8) != 0 {
		goto au
	}
	X = a8
av:
	jI = m.G1
	if jI == 0 {
		goto aw
	}
	a9 = f
	Y = af
ax:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(c == 9) != 0 {
		goto ay
	}
	ah = a9
az:
	ki = m.G1
	if ki == 0 {
		goto aA
	}
	cg = ah
	aC = ag
aB:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(c == 10) != 0 {
		goto aC
	}
	ba = cg
aD:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(c == 11) != 0 {
		goto aE
	}
	eo = ba
aF:
	kr = m.G1
	if kr == 0 {
		goto aG
	}
	es = x
	et = eo
	eu = B
aH:
	ch = es
	ci = et
	cj = X
	ck = Y
	cl = C
	cm = aC
	cn = R
	co = eu
	cp = J
	cq = A
aI:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(c == 12) != 0 {
		goto aJ
	}
aK:
	eI = ch
	eJ = ci
	eK = cj
	eL = ck
	eM = cl
	eN = cm
	eO = cn
	cE = e
	eP = co
	eQ = d
	eR = cp
	eS = cq
aL:
	k7 = m.G1
	if k7 == 0 {
		goto aM
	}
	bj = eI
	aE = eJ
	bk = eK
	bl = eL
	bm = eM
	bn = eN
	bo = eO
	bp = cE
	bq = eP
	br = eQ
	bs = eR
	bt = eS
c:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(c == 13) != 0 {
		goto aN
	}
aO:
	la = m.G1
	if la == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 52
	eX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(u)))
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(u)+36))
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+40))
	e8 = *(*int32)(unsafe.Add(a, uint32(u)+44))
	e9 = *(*int32)(unsafe.Add(a, uint32(u)+48))
	fa = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cF = eY
	D = fa
	al = eZ
	cG = e0
	E = e1
	am = e2
	F = e3
	G = e4
	L = e6
	an = e5
	N = e7
	H = e9
	I = e8
	goto s
a:
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = t
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 4
	lg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = r
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 52
	m.StepsLeft = b
	return 0
t:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	c = fh
	goto u
v:
	fj = m.G0
	cH = fj - 32
	m.G0 = cH
	Z = base.B2i32(D == 0)
	v = cH
	goto w
x:
	if Z != 0 {
		bj = Z
		aE = D
		bk = al
		bl = E
		bm = am
		bn = F
		bo = G
		bp = L
		bq = an
		br = N
		bs = H
		bt = I
		goto c
	}
	if D&3 != 0 {
		bj = Z
		aE = D
		bk = al
		bl = E
		bm = am
		bn = F
		bo = G
		bp = L
		bq = an
		br = N
		bs = H
		bt = I
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(D)))
	if fl&31 != 12 {
		bj = Z
		aE = D
		bk = al
		bl = E
		bm = am
		bn = F
		bo = G
		bp = L
		bq = an
		br = N
		bs = H
		bt = I
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(D+16)))
	cJ = cI & -2
	bu = cJ
	O = cJ
	P = cI
	goto y
z:
	ao = bu
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = base.B2i32(ao == 27749100)
	if ao == 27749100 {
		cM = ao
		aa = cK
		goto E
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	if bv != 0 {
		ao = bv
		goto aQ
	}
	bw = bv
	bx = cK
	goto A
B:
	m.StepsLeft = b - 1
	Fn5019(m, O, 27749100)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = bw
		h = D
		i = bx
		j = E
		k = O
		l = F
		n = G
		o = L
		p = P
		q = N
		r = H
		s = I
		t = 0
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cN = D + 20
	if P&1 == 0 {
		goto aR
	}
	by = cN
aS:
	fs = *(*int32)(unsafe.Add(a, uint32(by)))
	aF = fs
	bz = by
	goto G
aR:
	fr = *(*int32)(unsafe.Add(a, uint32(cN)))
	by = fr
	goto aS
H:
	aG = 0
	fu = m.G1
	if fu == 2 {
		goto aT
	}
	w = aF
	cO = aG
	ab = aG
	cP = aG
aU:
	fD = m.G1
	if fD == 2 {
		goto aV
	}
	bA = aG
aW:
	fK = m.G1
	if fK == 0 {
		goto aX
	}
	ac = cO
	S = cP
aY:
	fL = m.G1
	if fL == 0 {
		goto aZ
	}
	bB = ac
	ap = ab
	aq = S
a0:
	fN = m.G1
	if fN == 0 {
		goto a1
	}
	bD = bB
a2:
	fO = m.G1
	cS = 0
	if base.B2i32(fO == cS)|base.B2i32(bA == cS) != 0 {
		goto a3
	}
a4:
	fQ = m.G1
	if fQ == 0 {
		goto a5
	}
	cT = bD
a6:
	fR = m.G1
	if fR == 0 {
		goto a7
	}
	cV = w
	cW = cT
a8:
	bF = cV
	aJ = cW
	bG = ap
	bH = aq
e:
	fT = m.G1
	if fT == 0 {
		goto a9
	}
	ar = bF
	aK = aJ
	aL = bG
	aM = bH
d:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(bA == 1) != 0 {
		goto ba
	}
bb:
	fW = m.G1
	if fW == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c4 = 1
	f6 = m.G1
	if f6 == c4 {
		g = aF
		h = bz
		i = aa
		j = E
		k = O
		l = F
		n = G
		o = L
		p = P
		q = N
		r = H
		s = I
		t = c4
		goto a
	}
	bI = c3
	goto I
aT:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 16
	fy = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(aH)))
	fA = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	w = fz
	cO = fA
	ab = fC
	cP = fB
	goto aU
g:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = c2
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cY
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = c0
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 16
	c3 = 0
	goto f
aV:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	bA = fJ
	goto aW
aX:
	ac = 0
	S = base.B2i32(w == 2)
	goto aY
aZ:
	if S != 0 {
		bF = w
		aJ = ac
		bG = ab
		bH = S
		goto e
	}
	if w == 0 {
		ar = w
		aK = ac
		aL = ab
		aM = S
		goto d
	}
	if w&3 != 0 {
		ar = w
		aK = ac
		aL = ab
		aM = S
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(w)))
	if fM&31 != 12 {
		ar = w
		aK = ac
		aL = ab
		aM = S
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w+16)))
	cR = cQ & -2
	bB = cR
	ap = cQ
	aq = cR
	goto a0
a1:
	aI = bB
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 27861308 {
		cT = aI
		goto a6
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aI+52)))
	if bC != 0 {
		aI = bC
		goto bd
	}
	bD = bC
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5019(m, aq, 27861308)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		cY = w
		cZ = bD
		c0 = ap
		c1 = aq
		c2 = 0
		goto g
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	cU = w + 20
	bE = ap & 1
	if bE != 0 {
		bF = bE
		aJ = cU
		bG = ap
		bH = aq
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = bE
	cW = fS
	goto a8
a9:
	c3 = aJ
	goto f
ba:
	m.StepsLeft = b - 1
	Fn5020(m, ar, 25305936)
	a = m.M
	b = m.StepsLeft
	cX = 1
	fV = m.G1
	if fV == cX {
		cY = ar
		cZ = aK
		c0 = aL
		c1 = aM
		c2 = cX
		goto g
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	f8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	c5 = f8 + 12
	f9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bJ = c5
	Q = f9
	goto K
L:
	if Q != 0 {
		c6 = Q + 8
		gb = *(*int32)(unsafe.Add(a, uint32(c6)))
		aO = gb
		d = c6
		goto M
	}
	eI = bJ
	eJ = Q
	eK = aa
	eL = E
	eM = O
	eN = F
	eO = G
	cE = 2
	eP = P
	eQ = N
	eR = H
	eS = I
	goto aL
N:
	c7 = 0
	gd = m.G1
	if gd == 2 {
		goto be
	}
	aP = aO
	c9 = c7
bf:
	gk = m.G1
	if gk == 2 {
		goto bg
	}
	da = c7
bh:
	gs = m.G1
	if gs == 0 {
		goto bi
	}
	bK = c9
bj:
	gu = m.G1
	db = 0
	if base.B2i32(gu == db)|base.B2i32(da == db) != 0 {
		goto bk
	}
	dc = aP
bl:
	gx = m.G1
	if gx == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gH = m.G1
	if gH == 1 {
		g = aO
		h = Q
		i = aa
		j = E
		k = O
		l = F
		n = G
		o = L
		p = P
		q = d
		r = H
		s = I
		t = 2
		goto a
	}
	e = de
	goto O
be:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 8
	gh = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(c8)))
	gj = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aP = gi
	c9 = gj
	goto bf
bn:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aP
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = bK
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	de = 0
	goto h
bg:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	da = gr
	goto bh
bi:
	gt = *(*int32)(unsafe.Add(a, _consts[14]))
	bK = gt
	goto bj
bk:
	m.StepsLeft = b - 1
	gv = Fn3907(m, bK, aP)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bn
	}
	dc = gv
	goto bl
bm:
	de = dc
	goto h
P:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = base.B2i32(gJ <= 0)
	goto Q
R:
	if aQ != 0 {
		ch = aQ
		ci = Q
		cj = aa
		ck = E
		cl = O
		cm = F
		cn = G
		co = P
		cp = H
		cq = I
		goto aI
	}
	df = 0
	dg = df
	dh = df
	A = Q + 4
	goto S
U:
	gM = *(*int32)(unsafe.Add(a, uint32(A)))
	dl = *(*int32)(unsafe.Add(a, uint32(gM+x)))
	dm = 8
	dn = *(*int32)(unsafe.Add(a, uint32(dl+dm)))
	gN = *(*int32)(unsafe.Add(a, uint32(dn+12)))
	gO = *(*int32)(unsafe.Add(a, uint32(dn+dm)))
	f = dl
	aS = gN
	aT = gO
	goto V
W:
	bM = 0
	gQ = m.G1
	if gQ == 2 {
		goto bo
	}
	aV = aS
	bN = aT
	do = bM
	dp = bM
bp:
	gZ = m.G1
	if gZ == 2 {
		goto bq
	}
	dq = bM
br:
	g6 = m.G1
	if g6 == 0 {
		goto bs
	}
	bO = do
	bP = dp
bt:
	g9 = m.G1
	dr = 0
	if base.B2i32(g9 == dr)|base.B2i32(dq == dr) != 0 {
		goto bu
	}
	ds = aV
bv:
	hc = m.G1
	if hc == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hm = m.G1
	if hm == 1 {
		g = x
		h = f
		i = aS
		j = bL
		k = aT
		l = aR
		n = as
		o = e
		p = B
		q = d
		r = ad
		s = A
		t = 3
		goto a
	}
	C = dt
	goto X
bo:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 16
	gU = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(aU)))
	gW = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = gV
	bN = gW
	do = gY
	dp = gX
	goto bp
bx:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bO
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	dt = 0
	goto i
bq:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dq = g5
	goto br
bs:
	g7 = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	g8 = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	bO = g7
	bP = g8
	goto bt
bu:
	m.StepsLeft = b - 1
	ha = Fn9412(m, bO, aV, bN, bP)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto bx
	}
	ds = ha
	goto bv
bw:
	dt = ds
	goto i
Y:
	du = *(*int32)(unsafe.Add(a, uint32(f+12)))
	at = du
	aX = base.B2i32(du+1073741824 < 0)
	goto Z
ab:
	bQ = 0
	hq = m.G1
	if hq == 2 {
		goto by
	}
	au = at
	dw = bQ
	dx = bQ
bz:
	hy = m.G1
	if hy == 2 {
		goto bA
	}
	dy = bQ
bB:
	hF = m.G1
	if hF == 0 {
		goto bC
	}
	aY = dw
	aZ = dx
bD:
	hH = m.G1
	dA = 0
	if base.B2i32(hH == dA)|base.B2i32(dy == dA) != 0 {
		goto bE
	}
	T = aY
bF:
	hK = m.G1
	if hK == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hV = m.G1
	if hV == 1 {
		g = x
		h = f
		i = at
		j = aX
		k = C
		l = aR
		n = as
		o = e
		p = B
		q = d
		r = ad
		s = A
		t = 4
		goto a
	}
	dF = dE
	goto ac
by:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(bR)))
	hw = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	au = hv
	dw = hw
	dx = hx
	goto bz
bH:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = 0
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = au
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = aZ
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 12
	dE = 0
	goto j
bA:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	dy = hE
	goto bB
bC:
	dz = au >> 31
	hG = *(*int32)(unsafe.Add(a, _consts[49]))
	aY = hG
	aZ = dz ^ au - dz
	goto bD
bE:
	bS = 1
	m.StepsLeft = b - 1
	hI = Fn4117(m, aY, bS, bS)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == bS {
		goto bH
	}
	T = hI
	goto bF
bG:
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if bT&16384 != 0 {
		goto bI
	}
	hL = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = aZ
	dC = bT
	dD = 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = dD
	if au < 0 {
		goto bK
	}
bL:
	dE = T
	goto j
bI:
	dB = bT&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(T))) = dB
	dC = dB
	dD = aZ
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(T))) = dC & -8193
	goto bL
ad:
	dG = *(*int32)(unsafe.Add(a, uint32(f+16)))
	av = dG
	a0 = base.B2i32(dG+1073741824 < 0)
	goto ae
ag:
	bV = 0
	hZ = m.G1
	if hZ == 2 {
		goto bM
	}
	aw = av
	dI = bV
	dJ = bV
bN:
	h7 = m.G1
	if h7 == 2 {
		goto bO
	}
	dK = bV
bP:
	ie = m.G1
	if ie == 0 {
		goto bQ
	}
	a1 = dI
	a2 = dJ
bR:
	ih = m.G1
	dM = 0
	if base.B2i32(ih == dM)|base.B2i32(dK == dM) != 0 {
		goto bS
	}
	U = a1
bT:
	ik = m.G1
	if ik == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iv = m.G1
	if iv == 1 {
		g = x
		h = f
		i = ae
		j = av
		k = C
		l = a0
		n = as
		o = e
		p = B
		q = d
		r = ad
		s = A
		t = 5
		goto a
	}
	dR = dQ
	goto ah
bM:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 12
	h3 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	aw = h4
	dI = h5
	dJ = h6
	goto bN
bV:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aw
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = a2
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 12
	dQ = 0
	goto k
bO:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	dK = id
	goto bP
bQ:
	dL = aw >> 31
	ig = *(*int32)(unsafe.Add(a, _consts[49]))
	a1 = ig
	a2 = dL ^ aw - dL
	goto bR
bS:
	bX = 1
	m.StepsLeft = b - 1
	ii = Fn4117(m, a1, bX, bX)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == bX {
		goto bV
	}
	U = ii
	goto bT
bU:
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if bY&16384 != 0 {
		goto bW
	}
	il = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int32)(unsafe.Add(a, uint32(il))) = a2
	dO = bY
	dP = 1
bX:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = dP
	if aw < 0 {
		goto bY
	}
bZ:
	dQ = U
	goto k
bW:
	dN = bY&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(U))) = dN
	dO = dN
	dP = a2
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(U))) = dO & -8193
	goto bZ
ai:
	dS = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ax = dS
	a3 = base.B2i32(dS+1073741824 < 0)
	goto aj
al:
	b0 = 0
	iz = m.G1
	if iz == 2 {
		goto b0
	}
	ay = ax
	dU = b0
	dV = b0
b1:
	iH = m.G1
	if iH == 2 {
		goto b2
	}
	dW = b0
b3:
	iO = m.G1
	if iO == 0 {
		goto b4
	}
	a4 = dU
	a5 = dV
b5:
	iQ = m.G1
	dY = 0
	if base.B2i32(iQ == dY)|base.B2i32(dW == dY) != 0 {
		goto b6
	}
	V = a4
b7:
	iT = m.G1
	if iT == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i4 = m.G1
	if i4 == 1 {
		g = x
		h = f
		i = ae
		j = af
		k = C
		l = ax
		n = a3
		o = e
		p = B
		q = d
		r = ad
		s = A
		t = 6
		goto a
	}
	d3 = d2
	goto am
b0:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(b1)))
	iF = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	ay = iE
	dU = iF
	dV = iG
	goto b1
b9:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ay
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = a5
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 12
	d2 = 0
	goto l
b2:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dW = iN
	goto b3
b4:
	dX = ay >> 31
	iP = *(*int32)(unsafe.Add(a, _consts[49]))
	a4 = iP
	a5 = dX ^ ay - dX
	goto b5
b6:
	b2 = 1
	m.StepsLeft = b - 1
	iR = Fn4117(m, a4, b2, b2)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == b2 {
		goto b9
	}
	V = iR
	goto b7
b8:
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if b3&16384 != 0 {
		goto ca
	}
	iU = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = a5
	d0 = b3
	d1 = 1
cb:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = d1
	if ay < 0 {
		goto cc
	}
cd:
	d2 = V
	goto l
ca:
	dZ = b3&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	d0 = dZ
	d1 = a5
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(V))) = d0 & -8193
	goto cd
an:
	d4 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	az = d4
	J = base.B2i32(d4+1073741824 < 0)
	goto ao
aq:
	b5 = 0
	i8 = m.G1
	if i8 == 2 {
		goto ce
	}
	aA = az
	d6 = b5
	d7 = b5
cf:
	jg = m.G1
	if jg == 2 {
		goto cg
	}
	d8 = b5
ch:
	jn = m.G1
	if jn == 0 {
		goto ci
	}
	a6 = d6
	a7 = d7
cj:
	jp = m.G1
	ea = 0
	if base.B2i32(jp == ea)|base.B2i32(d8 == ea) != 0 {
		goto ck
	}
	W = a6
cl:
	js = m.G1
	if js == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jD = m.G1
	if jD == 1 {
		g = x
		h = f
		i = ae
		j = af
		k = C
		l = ag
		n = az
		o = e
		p = B
		q = d
		r = J
		s = A
		t = 7
		goto a
	}
	ef = ee
	goto ar
ce:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 12
	jc = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(b6)))
	je = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	aA = jd
	d6 = je
	d7 = jf
	goto cf
cn:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = 0
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aA
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = a7
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 12
	ee = 0
	goto m
cg:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	d8 = jm
	goto ch
ci:
	d9 = aA >> 31
	jo = *(*int32)(unsafe.Add(a, _consts[49]))
	a6 = jo
	a7 = d9 ^ aA - d9
	goto cj
ck:
	b7 = 1
	m.StepsLeft = b - 1
	jq = Fn4117(m, a6, b7, b7)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == b7 {
		goto cn
	}
	W = jq
	goto cl
cm:
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b8&16384 != 0 {
		goto co
	}
	jt = *(*int32)(unsafe.Add(a, uint32(W+16)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = a7
	ec = b8
	ed = 1
cp:
	*(*int32)(unsafe.Add(a, uint32(W+12))) = ed
	if aA < 0 {
		goto cq
	}
cr:
	ee = W
	goto m
co:
	eb = b8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	ec = eb
	ed = a7
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(W))) = ec & -8193
	goto cr
as:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ae
	a8 = v + 16
	goto at
au:
	m.StepsLeft = b - 1
	jG = Fn3909(m, 4, a8)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		g = x
		h = f
		i = a8
		j = af
		k = C
		l = ag
		n = R
		o = e
		p = B
		q = d
		r = J
		s = A
		t = 8
		goto a
	}
	X = jG
	goto av
aw:
	jJ = *(*int32)(unsafe.Add(a, uint32(f)))
	eg = 1
	jK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a9 = jK
	Y = jJ<<(uint(eg)%32) | eg
	goto ax
ay:
	ca = 0
	jM = m.G1
	if jM == 2 {
		goto cs
	}
	aB = a9
	eh = ca
	ei = ca
ct:
	jU = m.G1
	if jU == 2 {
		goto cu
	}
	ej = ca
cv:
	j1 = m.G1
	if j1 == 0 {
		goto cw
	}
	cc = eh
	cd = ei
cx:
	j4 = m.G1
	ek = 0
	if base.B2i32(j4 == ek)|base.B2i32(ej == ek) != 0 {
		goto cy
	}
	em = aB
cz:
	j7 = m.G1
	if j7 == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	kh = m.G1
	if kh == 1 {
		g = x
		h = a9
		i = X
		j = Y
		k = C
		l = ag
		n = R
		o = e
		p = B
		q = d
		r = J
		s = A
		t = 9
		goto a
	}
	ah = en
	goto az
cs:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 12
	jQ = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(cb)))
	jS = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	aB = jR
	eh = jT
	ei = jS
	goto ct
cB:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = el
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aB
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = cc
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 12
	en = 0
	goto n
cu:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	ej = j0
	goto cv
cw:
	m.StepsLeft = b - 1
	j2 = Fn12614(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j3 = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	cc = j2
	cd = j3
	goto cx
cy:
	el = 0
	m.StepsLeft = b - 1
	j5 = Fn9883(m, aB, cc, cd, el)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		goto cB
	}
	em = j5
	goto cz
cA:
	en = em
	goto n
aA:
	kj = base.B2i32(ah&1 == 0)
	if ah&1 == 0 {
		goto cC
	}
	cf = ah<<8 | 14
cD:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	cg = cf
	aC = kj
	goto aB
cC:
	m.StepsLeft = b - 1
	kk = Fn9892(m, ah)
	a = m.M
	b = m.StepsLeft
	cf = kk
	goto cD
aC:
	m.StepsLeft = b - 1
	km = Fn3909(m, 4, v)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		g = x
		h = cg
		i = X
		j = Y
		k = C
		l = aC
		n = R
		o = e
		p = B
		q = d
		r = J
		s = A
		t = 10
		goto a
	}
	ba = km
	goto aD
aE:
	m.StepsLeft = b - 1
	kp = Fn3927(m, e, ba)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		g = x
		h = ba
		i = X
		j = Y
		k = C
		l = aC
		n = R
		o = e
		p = B
		q = d
		r = J
		s = A
		t = 11
		goto a
	}
	eo = kp
	goto aF
aG:
	ep = x + 4
	bb = B + 1
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	er = base.B2i32(bb < eq)
	if bb < eq {
		x = ep
		di = er
		dj = X
		bL = Y
		dk = C
		aR = aC
		as = R
		B = bb
		ad = J
		goto T
	}
	es = ep
	et = er
	eu = bb
	goto aH
aJ:
	ai = 0
	kt = m.G1
	if kt == 2 {
		goto cE
	}
	K = e
	ev = ai
	ew = ai
	bc = ai
	cr = ai
	bd = ai
cF:
	kE = m.G1
	if kE == 2 {
		goto cG
	}
	cs = ai
cH:
	kL = m.G1
	if kL != 0 {
		goto cI
	}
	ct = base.B2i32(K == 0)
cJ:
	kM = m.G1
	if kM == 0 {
		goto cK
	}
	be = ct
	cu = ew
cL:
	kN = m.G1
	if kN == 0 {
		goto cM
	}
	aD = be
	bf = cu
	bg = bc
	bh = cr
	bi = bd
cN:
	kP = m.G1
	eA = 0
	if base.B2i32(kP == eA)|base.B2i32(cs == eA) != 0 {
		goto cO
	}
	cy = bf
cP:
	kS = m.G1
	if kS == 0 {
		goto cQ
	}
cR:
	cz = aD
	cA = cy
	cB = bg
	cC = bh
	cD = bi
o:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(cs == 1) != 0 {
		goto cS
	}
b:
	kW = m.G1
	if kW == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	k6 = m.G1
	if k6 == 1 {
		g = ch
		h = ci
		i = cj
		j = ck
		k = cl
		l = cm
		n = cn
		o = e
		p = co
		q = d
		r = cp
		s = cq
		t = 12
		goto a
	}
	goto aK
cE:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 24
	kx = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(aj)))
	kz = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	kC = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	K = ky
	ev = kD
	ew = kC
	bc = kz
	cr = kA
	bd = kB
	goto cF
q:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = eH
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = K
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = eC
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = eF
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = eG
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 24
	goto p
cG:
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH - 4
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	cs = kK
	goto cH
cI:
	ct = ev
	goto cJ
cK:
	if ct != 0 {
		goto b
	}
	if K&3 != 0 {
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	ey = ex & 2048
	if ey != 0 {
		goto b
	}
	be = ex & 16789504
	cu = ey
	goto cL
cM:
	if be != 0 {
		cz = be
		cA = cu
		cB = bc
		cC = cr
		cD = bd
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cw = K + 16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx <= cv {
		cz = cv
		cA = cx
		cB = bc
		cC = cw
		cD = bd
		goto o
	}
	ez = K + 20
	kO = *(*int32)(unsafe.Add(a, uint32(ez)))
	aD = cv
	bf = cx
	bg = kO
	bh = cw
	bi = ez
	goto cN
cO:
	m.StepsLeft = b - 1
	kQ = Fn5738(m, bg, aD, 4, bf)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		eC = aD
		eD = bf
		eE = bg
		eF = bh
		eG = bi
		eH = 0
		goto q
	}
	cy = kQ
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, uint32(bh))) = aD
	*(*int32)(unsafe.Add(a, uint32(bi))) = cy
	goto cR
cS:
	m.StepsLeft = b - 1
	kU = Fn7541(m, K)
	a = m.M
	b = m.StepsLeft
	eB = 1
	kV = m.G1
	if kV == eB {
		eC = cz
		eD = cA
		eE = cB
		eF = cC
		eG = cD
		eH = eB
		goto q
	}
	goto b
aM:
	m.G0 = v + 32
	m.StepsLeft = b
	return cE
aN:
	m.StepsLeft = b - 1
	Fn5020(m, aE, 25274883)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		g = bj
		h = aE
		i = bk
		j = bl
		k = bm
		l = bn
		n = bo
		o = bp
		p = bq
		q = br
		r = bs
		s = bt
		t = 13
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dB, dC, dD, dE, dF, c, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, R, bN, a2, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, dX, dY, dZ, d0, d1, d2, d3 int32
	var p, d4, b2, a3, a4, b3, b4, b5, t, I, S, b6, av, a5, k, q int32
	var b7, ag, b8, a6, a7, g, a8, l, a9, d5, b9, j, aw, d6, ax, ca int32
	var d7, r, d8, cb, ah, cc, cd, ai, d9, ce, aj, cf, cg, ak, ea, ba int32
	var al, ch, ci, am, eb, cj, ck, n, o, J, ec, ay, bb, ed, cl, cm int32
	var cn, co, bc, bd, az, T, U, aA, cp, ee, cq, cr, an, aB, cs, ef int32
	var ct, aC, aD, h, aE, ao, e, V, u, eg, aF, eh, cu, be, ei, ej int32
	var ek, el, em, aG, en, eo, ep, eq, aH, bf, cv, cw, er, es, et, eu int32
	var ev, ew, ex, cx, ey, ez, eA, bg, bh, eB, cy, eC, eD, cz, eE, eF int32
	var eG, eH, eI, eJ, eK, aI, eL, eM, eN, cA, eO, bi, eP, eQ, eR, cB int32
	var i, eS, aJ, eT, eU, cC, eV, cD, eW, L, eX, eY, cE, cF, aK, cG int32
	var ap, eZ, e0, e1, N, cH, e2, e3, e4, cI, cJ, e5, cK, cL, cM, aL int32
	var aM, aN, aO, e6, e7, e8, bj, e9, v, s, O, P, K, fa, fb, aP int32
	var aq, fc, cN, fd, fe, bk, aQ, aR, aS, ff, fg, fh, bl, fi, cO, bm int32
	var bn, bo, bp, fj, fk, cP, W, aT, X, Y, Z, aa, ab, ac, ad, ae int32
	var fl, cQ, cR, aU, fm, bq, fn, fo, fp, fq, fr, cS, fs, ft, cT, cU int32
	var fu, fv, fw, fx, fy, fz, fA, cV, fB, fC, br, cW, bs, bt, fD, cX int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, cY, fM, fN, fO, fP, fQ, fR, aV int32
	var fS, fT, fU, af, aW, fV, fW, fX, aX, fY, cZ, c0, c1, c2, c3, bu int32
	var c4, c5, c6, c7, c8, c9, da, fZ, bv, db, ar, bw, dc, Q, bx, by int32
	var bz, bA, bB, bC, bD, f0, f1, as, f2, dd, f3, bE, f4, f5, f6, f7 int32
	var f8, de, f9, ga, df, dg, gb, gc, gd, ge, gf, gg, gh, dh, gi, gj int32
	var aY, gk, bF, di, gl, gm, bG, bH, aZ, gn, dj, gp, gq, bI, gr, dk int32
	var gs, gt, dl, a0, gu, gv, gw, gx, gy, gz, gA, dm, gB, gC, gD, bJ int32
	var gE, dn, a1, gF, gG, gH, gI, gJ, gK, do, gL, gM, at, au, gN, gO int32
	var gP, gQ, gR, gS, gT, bK, gU, dp, gV, dq, dr, gW, gX, ds, gY, bL int32
	var gZ, g0, bM, g1, g2, dt, g3, g4, du, dv, dw, g5, g6, g7, g8, g9 int32
	var ha, dx, hb, hc, hd, he, hf, dy, hg, hh, hi, dz, dA, hj, w, x int32
	var y, z, A, B, C, D, E, F, G, H, hk, hl, hm, hn, ho, hp int32
	var d, hq, hr, hs int32
	_ = g2
	f = 0
	dB = m.G1
	if dB == 2 {
		goto p
	}
	R = l0
	bN = l1
	a2 = l2
	bO = f
	bP = f
	bQ = f
	bR = f
	bS = f
	bT = f
	bU = f
	bV = f
	bW = f
	bX = f
	bY = f
	bZ = f
	b0 = f
	b1 = f
q:
	dX = m.G1
	if dX == 2 {
		goto r
	}
	p = f
s:
	d4 = m.G1
	if d4 == 0 {
		goto t
	}
	b3 = bO
	b4 = bP
	b5 = bT
	t = bU
	I = bW
	S = bX
	b6 = bY
	av = b0
	a5 = b1
u:
	k = R
	q = bN
	b7 = b3
	ag = b4
	b8 = bQ
	a6 = bR
	a7 = bS
	g = b5
	a8 = bV
	l = b6
	a9 = bZ
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = m.G1
	if d5 == 0 {
		goto w
	}
	j = b7
	aw = b8
x:
	d6 = m.G1
	if d6 == 0 {
		goto y
	}
	h = j
	aE = aw
	ao = a6
	e = a7
	V = a8
	u = a9
z:
	eg = m.G1
	if eg == 0 {
		goto A
	}
	aF = ag
B:
	eh = m.G1
	cu = 0
	if base.B2i32(eh == cu)|base.B2i32(p == cu) != 0 {
		goto C
	}
	bi = aF
D:
	eP = m.G1
	if eP == 0 {
		goto E
	}
	i = bi
F:
	eS = m.G1
	if eS != 0 {
		goto G
	}
	aJ = h + g - e
H:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(p == 1) != 0 {
		goto I
	}
	cD = aJ
J:
	eW = m.G1
	if eW == 0 {
		goto K
	}
	aL = q
	aM = cD
	aN = ao
	aO = V
L:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(p == 2) != 0 {
		goto M
	}
	bj = aL
N:
	e9 = m.G1
	if e9 == 0 {
		ar = k
		bw = bj
		dc = h
		Q = i
		bx = aM
		by = aN
		bz = e
		bA = g
		bB = aO
		bC = l
		bD = u
		goto O
	}
	v = bj
	s = i
	O = aM
	P = aN
	K = aO
c:
	fa = m.G1
	if fa == 0 {
		goto P
	}
	aP = h
	aq = g
Q:
	fc = m.G1
	if fc == 0 {
		goto R
	}
	aQ = aP
	aR = O
	aS = P
S:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	bl = aQ
U:
	fi = m.G1
	if fi != 0 {
		goto V
	}
	cO = bl + l
W:
	bm = bl
	bn = aR
	bo = aS
	bp = cO
X:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	cP = bm
Z:
	W = v
	aT = cP
	X = s
	Y = bn
	Z = bo
	aa = e
	ab = aq
	ac = K
	ad = bp
	ae = u
aa:
	fl = m.G1
	if fl == 0 {
		goto ab
	}
	aU = aT
ac:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(p == 4) != 0 {
		goto ad
	}
ae:
	fQ = m.G1
	if fQ == 0 {
		goto af
	}
	aV = k
ag:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(p == 5) != 0 {
		goto ah
	}
ai:
	fU = m.G1
	if fU == 0 {
		goto aj
	}
	af = aV
	aW = aU
i:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(p == 6) != 0 {
		goto ak
	}
	aX = aW
al:
	fY = m.G1
	if fY == 0 {
		goto am
	}
	c0 = aX
an:
	c1 = af
	c2 = W
	c3 = c0
	bu = X
	c4 = Y
	c5 = Z
	c6 = aa
	c7 = ab
	c8 = ac
	c9 = ad
	da = ae
ao:
	fZ = m.G1
	if fZ == 0 {
		goto ap
	}
	db = c3
aq:
	ar = c1
	bw = c2
	dc = db
	Q = bu
	bx = c4
	by = c5
	bz = c6
	bA = c7
	bB = c8
	bC = c9
	bD = da
O:
	f0 = m.G1
	if f0 == 0 {
		goto ar
	}
	as = dc
as:
	f2 = m.G1
	if as != 0 {
		goto at
	}
	dd = 1
au:
	if dd != 0 {
		goto av
	}
	a1 = as
aw:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(p == 8) != 0 {
		goto ax
	}
ay:
	hf = m.G1
	if hf != 0 {
		goto az
	}
	dy = ar + 20
	hg = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = hg + 1
	hh = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = hh | hi&-3145729
	dz = Q
aA:
	dA = dz
aB:
	hj = m.G1
	if hj == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 68
	dF = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = dG
	bN = dW
	a2 = dH
	bO = dI
	bP = dJ
	bQ = dK
	bR = dL
	bS = dM
	bT = dN
	bU = dO
	bV = dP
	bW = dQ
	bX = dR
	bY = dS
	bZ = dT
	b0 = dU
	b1 = dV
	goto q
a:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = H
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a5
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 68
	m.StepsLeft = b
	return 0
r:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	p = d3
	goto s
t:
	b2 = m.G0
	a3 = b2 - 16
	m.G0 = a3
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a4
	b3 = b2
	b4 = 2
	b5 = a4
	t = R + 56
	I = R + 52
	S = a3
	b6 = a4
	av = R + 48
	a5 = R + 8
	goto u
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	j = b9
	aw = base.B2i32(b9 <= 0)
	goto x
y:
	if aw != 0 {
		W = q
		aT = j
		X = ag
		Y = aw
		Z = a6
		aa = a7
		ab = g
		ac = a8
		ad = l
		ae = a9
		goto aa
	}
	ax = 0
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	d7 = *(*int32)(unsafe.Add(a, uint32(av)))
	r = ca + d7
	if r&3 == ax {
		goto j
	}
	if j == 0 {
		goto j
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if d8 == 10 {
		goto aD
	}
	cb = 1
	ah = j - cb
	cc = 0
	cd = base.B2i32(ah != cc)
	ai = r + cb
	if ai&3 == cc {
		n = ai
		o = ah
		J = cd
		goto b
	}
	if ah == 0 {
		n = ai
		o = ah
		J = cd
		goto b
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if d9 == 10 {
		T = ai
		U = ah
		goto d
	}
	ce = 2
	aj = j - ce
	cf = 0
	cg = base.B2i32(aj != cf)
	ak = r + ce
	if ak&3 == cf {
		n = ak
		o = aj
		J = cg
		goto b
	}
	if aj == 0 {
		n = ak
		o = aj
		J = cg
		goto b
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ea == 10 {
		T = ak
		U = aj
		goto d
	}
	ba = 3
	al = j - ba
	ch = 0
	ci = base.B2i32(al != ch)
	am = r + ba
	if am&ba == ch {
		n = am
		o = al
		J = ci
		goto b
	}
	if al == 0 {
		n = am
		o = al
		J = ci
		goto b
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if eb == 10 {
		T = am
		U = al
		goto d
	}
	cj = 4
	ck = j - cj
	n = r + cj
	o = ck
	J = base.B2i32(ck != 0)
b:
	if J == 0 {
		goto k
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ec == 10 {
		bd = n
		az = o
		goto l
	}
	if uint32(o) < 4 {
		bd = n
		az = o
		goto l
	}
	ay = n
	bb = o
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	cl = ed ^ 168430090
	cm = -2139062144
	if (16843008-cl|cl)&cm != cm {
		T = ay
		U = bb
		goto d
	}
	cn = 4
	co = ay + cn
	bc = bb - cn
	if 3 < uint32(bc) {
		ay = co
		bb = bc
		goto aE
	}
	bd = co
	az = bc
l:
	if az == 0 {
		goto k
	}
	T = bd
	U = az
d:
	aA = T
	cp = U
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if 10 == ee {
		goto aG
	}
	cq = 1
	cr = cp - cq
	if cr != 0 {
		aA = aA + cq
		cp = cr
		goto aF
	}
k:
	an = 0
aH:
	if an == 0 {
		aC = j
		aD = ax
		goto e
	}
	aB = an - r + 1
	if a2 == 0 {
		aC = aB
		aD = ax
		goto e
	}
	if aB < 2 {
		aC = aB
		aD = 1
		goto e
	}
	cs = 1
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(an-cs))))
	if ef == 13 {
		goto aI
	}
	ct = cs
aJ:
	aC = aB
	aD = ct
e:
	h = aC
	aE = base.B2i32(ag != 2)
	ao = ca
	e = aD
	V = r
	u = an
	goto z
j:
	n = r
	o = j
	J = base.B2i32(j != ax)
	goto b
aD:
	T = r
	U = j
	goto d
aG:
	an = aA
	goto aH
aI:
	ct = 2
	goto aJ
A:
	if aE != 0 {
		i = ag
		goto F
	}
	aF = h - e
	goto B
C:
	be = 0
	ei = m.G1
	if ei == 2 {
		goto aK
	}
	aH = V
	bf = aF
	cv = be
	cw = be
aL:
	er = m.G1
	if er == 2 {
		goto aM
	}
	cx = be
aN:
	ey = m.G1
	if ey == 0 {
		goto aO
	}
	bg = cv
	bh = cw
aP:
	eB = m.G1
	cy = 0
	if base.B2i32(eB == cy)|base.B2i32(cx == cy) != 0 {
		goto aQ
	}
	cz = aH
aR:
	eE = m.G1
	if eE == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eO = m.G1
	if eO == 1 {
		w = k
		x = q
		y = h
		z = aF
		A = aE
		B = ao
		C = e
		D = g
		E = V
		F = l
		G = u
		H = 0
		goto a
	}
	bi = cA
	goto D
aK:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	eo = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = en
	bf = eo
	cv = eq
	cw = ep
	goto aL
aT:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bg
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 16
	cA = 0
	goto m
aM:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cx = ex
	goto aN
aO:
	ez = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	eA = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	bg = ez
	bh = eA
	goto aP
aQ:
	m.StepsLeft = b - 1
	eC = Fn9412(m, bg, aH, bf, bh)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto aT
	}
	cz = eC
	goto aR
aS:
	cA = cz
	goto m
E:
	eQ = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h + eQ
	eR = *(*int32)(unsafe.Add(a, uint32(t)))
	cB = eR - h
	*(*int32)(unsafe.Add(a, uint32(t))) = cB
	v = q
	s = bi
	O = cB
	P = ao
	K = V
	goto c
G:
	aJ = aE
	goto H
I:
	m.StepsLeft = b - 1
	eU = Fn9415(m, i, aJ)
	a = m.M
	b = m.StepsLeft
	cC = 1
	eV = m.G1
	if eV == cC {
		w = k
		x = q
		y = h
		z = i
		A = aJ
		B = ao
		C = e
		D = g
		E = V
		F = l
		G = u
		H = cC
		goto a
	}
	cD = eU
	goto J
K:
	L = i + 16
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if eX&32 != 0 {
		goto aU
	}
	cE = L
aV:
	cF = *(*int32)(unsafe.Add(a, uint32(I)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < aK {
		goto aW
	}
	N = aK
	cH = cF
aX:
	*(*int32)(unsafe.Add(a, uint32(t))) = N - e
	*(*int32)(unsafe.Add(a, uint32(I))) = e + cH
	e2 = base.B2i32(h != 1)
	if h != 1 {
		v = q
		s = i
		O = L
		P = e2
		K = N
		goto c
	}
	e3 = base.B2i32(e != 1)
	if e != 1 {
		v = q
		s = i
		O = L
		P = e3
		K = N
		goto c
	}
	e4 = base.B2i32(g <= 0)
	if g <= 0 {
		v = q
		s = i
		O = L
		P = e4
		K = N
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	cJ = base.B2i32(cI&32 == 0)
	if cI&32 == 0 {
		goto aY
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(L)))
	cK = e5
aZ:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+g-1))))
	cM = base.B2i32(cL != 13)
	if cL != 13 {
		v = q
		s = i
		O = cM
		P = cJ
		K = N
		goto c
	}
	aL = g - 1
	aM = cM
	aN = cJ
	aO = N
	goto L
aU:
	eY = *(*int32)(unsafe.Add(a, uint32(L)))
	cE = eY
	goto aV
aW:
	cG = h - e
	if aK < cG {
		goto a0
	}
	ap = cG
a1:
	if ap != 0 {
		goto a2
	}
a3:
	e0 = *(*int32)(unsafe.Add(a, uint32(I)))
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	N = e1 - ap
	cH = ap + e0
	goto aX
a0:
	ap = aK
	goto a1
a2:
	eZ = *(*int32)(unsafe.Add(a, uint32(av)))
	base.MemoryCopy(m, cE+g, cF+eZ, ap)
	goto a3
aY:
	cK = L
	goto aZ
M:
	m.StepsLeft = b - 1
	e7 = Fn9415(m, i, aL)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		w = k
		x = aL
		y = h
		z = i
		A = aM
		B = aN
		C = e
		D = g
		E = aO
		F = l
		G = u
		H = 2
		goto a
	}
	bj = e7
	goto N
P:
	fb = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aP = base.B2i32(fb == 3145728)
	aq = g + (h - e)
	goto Q
R:
	if aP != 0 {
		bm = aP
		bn = O
		bo = P
		bp = l
		goto X
	}
	cN = s + 16
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if fd&32 != 0 {
		goto a4
	}
	bk = cN
a5:
	aQ = bk + aq
	aR = bk + l
	aS = S + 12
	goto S
a4:
	fe = *(*int32)(unsafe.Add(a, uint32(cN)))
	bk = fe
	goto a5
T:
	m.StepsLeft = b - 1
	fg = Fn9429(m, aR, aQ, v, aS)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		w = k
		x = v
		y = aQ
		z = s
		A = aR
		B = aS
		C = e
		D = aq
		E = K
		F = l
		G = u
		H = 3
		goto a
	}
	bl = fg
	goto U
V:
	cO = l
	goto W
Y:
	if u != 0 {
		c1 = k
		c2 = v
		c3 = bm
		bu = s
		c4 = bn
		c5 = bo
		c6 = e
		c7 = aq
		c8 = K
		c9 = bp
		da = u
		goto ao
	}
	fk = *(*int32)(unsafe.Add(a, uint32(t)))
	cP = fk
	goto Z
ab:
	if aT != 0 {
		af = k
		aW = aT
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	cR = base.B2i32(0 <= cQ)
	if 0 <= cQ {
		af = k
		aW = cR
		goto i
	}
	aU = cR
	goto ac
ad:
	bq = 0
	fn = m.G1
	if fn == 2 {
		goto a6
	}
	cT = bq
	cU = bq
a7:
	fu = m.G1
	if fu == 2 {
		goto a8
	}
	cV = bq
a9:
	fB = m.G1
	if fB == 0 {
		goto ba
	}
	bs = cT
	bt = cU
bb:
	fD = m.G1
	cX = 0
	if base.B2i32(fD == cX)|base.B2i32(cV == cX) != 0 {
		goto bc
	}
bd:
	fF = m.G1
	if fF == 0 {
		goto be
	}
n:
	fP = m.G1
	if fP == 1 {
		w = k
		x = W
		y = aU
		z = X
		A = Y
		B = Z
		C = aa
		D = ab
		E = ac
		F = ad
		G = ae
		H = 4
		goto a
	}
	goto ae
a6:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(cS)))
	ft = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = ft
	cU = fs
	goto a7
bf:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = bt
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = bs
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 8
	goto n
a8:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cV = fA
	goto a9
ba:
	fC = m.G0
	br = fC - 16
	m.G0 = br
	m.StepsLeft = b - 1
	cW = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cW
	bs = cW
	bt = br
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn10083(m, bs)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bf
	}
	goto bd
be:
	m.G0 = bt + 16
	goto n
af:
	fR = *(*int32)(unsafe.Add(a, _consts[50]))
	aV = fR
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4979(m, aV, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		w = aV
		x = W
		y = aU
		z = X
		A = Y
		B = Z
		C = aa
		D = ab
		E = ac
		F = ad
		G = ae
		H = 5
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	fW = Fn6220(m, af)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		w = af
		x = W
		y = aW
		z = X
		A = Y
		B = Z
		C = aa
		D = ab
		E = ac
		F = ad
		G = ae
		H = 6
		goto a
	}
	aX = fW
	goto al
am:
	cZ = base.B2i32(0 <= aX)
	if 0 <= aX {
		k = af
		q = W
		b7 = cZ
		ag = X
		b8 = Y
		a6 = Z
		a7 = aa
		g = ab
		a8 = ac
		l = ad
		a9 = ae
		goto v
	}
	c0 = cZ
	goto an
ap:
	bv = 2
	if bu == bv {
		dA = bv
		goto aB
	}
	db = bv
	goto aq
ar:
	f1 = *(*int32)(unsafe.Add(a, uint32(ar+68)))
	as = f1
	goto as
at:
	dd = f2
	goto au
av:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(p == 7) != 0 {
		goto bg
	}
	dn = as
bh:
	a1 = dn
	goto aw
bg:
	bE = 0
	f4 = m.G1
	if f4 == 2 {
		goto bi
	}
	df = bE
	dg = bE
bj:
	gb = m.G1
	if gb == 2 {
		goto bk
	}
	dh = bE
bl:
	gi = m.G1
	if gi == 0 {
		goto bm
	}
	aY = dg
bn:
	gk = m.G1
	if gk == 0 {
		goto bo
	}
	bH = df
	aZ = aY
bp:
	gn = m.G1
	dj = 0
	if base.B2i32(gn == dj)|base.B2i32(dh == dj) != 0 {
		goto bq
	}
	bI = bH
br:
	gr = m.G1
	if gr == 0 {
		goto bs
	}
	dl = aZ
bt:
	a0 = dl
f:
	gu = m.G1
	if gu == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gE = m.G1
	if gE == 1 {
		w = ar
		x = bw
		y = as
		z = Q
		A = bx
		B = by
		C = bz
		D = bA
		E = bB
		F = bC
		G = bD
		H = 7
		goto a
	}
	dn = bJ
	goto bh
bi:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 8
	f8 = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(de)))
	ga = *(*int32)(unsafe.Add(a, uint32(de)+4))
	df = ga
	dg = f9
	goto bj
bv:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aZ
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bH
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 8
	bJ = 0
	goto g
bk:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	dh = gh
	goto bl
bm:
	gj = *(*int32)(unsafe.Add(a, _consts[51]))
	aY = gj
	goto bn
bo:
	if aY != 0 {
		a0 = aY
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, _consts[52]))
	if !(0 <= bF) {
		bH = bF
		aZ = 0
		goto bp
	}
	di = bF & 16777215
	gl = *(*int32)(unsafe.Add(a, _consts[45]))
	if di < gl {
		goto bw
	}
	bG = 0
bx:
	*(*int32)(unsafe.Add(a, _consts[51])) = bG
	bJ = bG
	goto g
bw:
	gm = *(*int32)(unsafe.Add(a, uint32(di<<4)+uint32(_consts[46])))
	bG = gm
	goto bx
bq:
	m.StepsLeft = b - 1
	gp = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bv
	}
	bI = gp
	goto br
bs:
	if bI < 0 {
		a0 = aZ
		goto f
	}
	dk = bI & 16777215
	gs = *(*int32)(unsafe.Add(a, _consts[45]))
	if gs <= dk {
		a0 = 0
		goto f
	}
	gt = *(*int32)(unsafe.Add(a, uint32(dk<<4)+uint32(_consts[46])))
	dl = gt
	goto bt
bu:
	bJ = a0
	goto g
ax:
	gG = m.G1
	if gG == 2 {
		goto by
	}
	at = Q
	au = a1
bz:
	gN = m.G1
	if gN == 2 {
		goto bA
	}
	bK = 0
bB:
	gU = m.G1
	if au != 0 {
		goto bC
	}
	dp = 1
bD:
	if dp != 0 {
		goto bE
	}
	bL = at
bF:
	gZ = m.G1
	if gZ == 0 {
		goto bG
	}
	bM = au
bH:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(bK == 1) != 0 {
		goto bI
	}
bJ:
	g4 = m.G1
	if g4 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	he = m.G1
	if he == 1 {
		w = ar
		x = bw
		y = a1
		z = Q
		A = bx
		B = by
		C = bz
		D = bA
		E = bB
		F = bC
		G = bD
		H = 8
		goto a
	}
	goto ay
by:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 8
	gK = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(do)))
	gM = *(*int32)(unsafe.Add(a, uint32(do)+4))
	at = gL
	au = gM
	goto bz
o:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = dw
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = du
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = dv
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	goto h
bA:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bK = gT
	goto bB
bC:
	dp = gU
	goto bD
bE:
	gV = m.G1
	dq = 0
	if base.B2i32(gV == dq)|base.B2i32(bK == dq) != 0 {
		goto bK
	}
	ds = at
bL:
	gY = m.G1
	if gY == 0 {
		goto h
	}
	bL = ds
	goto bF
bK:
	dr = 0
	m.StepsLeft = b - 1
	gW = Fn4536(m, at, dr)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		du = at
		dv = au
		dw = dr
		goto o
	}
	ds = gW
	goto bL
bG:
	g0 = *(*int32)(unsafe.Add(a, uint32(au+68)))
	bM = g0 & 16777215
	goto bH
bI:
	m.StepsLeft = b - 1
	g2 = Fn4536(m, bL, bM)
	a = m.M
	b = m.StepsLeft
	dt = 1
	g3 = m.G1
	if g3 == dt {
		du = bL
		dv = bM
		dw = dt
		goto o
	}
	goto bJ
az:
	dz = a1
	goto aA
aC:
	m.G0 = S + 16
	m.StepsLeft = b
	return dA
}
func Fn6344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, dq, dr, ds, dt, du, A, dv, dw, dx, dy, dz, dA, dB, C, v int32
	var D, bP, bQ, p, r, dC, dD, dE, dF, dG, dH, dI, d, dJ, dK, aI int32
	var ae, e, dL, bR, bS, bT, aJ, aK, dM, bU, aL, dN, dO, dP, dQ, dR int32
	var aM, dS, dT, dU, w, bV, aN, dV, dW, dX, dY, dZ, d0, d1, aO, d2 int32
	var d3, bW, bX, d4, aP, aQ, d5, bY, aR, d6, d7, E, d8, aS, d9, ea int32
	var eb, ec, bZ, ed, b0, b1, ee, b2, b3, b4, ef, eg, eh, ei, ej, ek int32
	var aT, el, em, en, aU, eo, aV, ep, c, b5, eq, af, er, b6, es, b7 int32
	var et, b8, eu, b9, ag, H, ev, ca, x, ew, cb, aW, aX, ah, Q, ai int32
	var ex, cc, ey, ez, eA, I, eB, aY, cd, ce, aj, q, aZ, eC, cf, eD int32
	var eE, eF, eG, eH, eI, eJ, u, eK, eL, eM, eN, eO, eP, eQ, J, eR int32
	var a0, eS, eT, eU, eV, eW, cg, ch, a1, eX, ci, cj, eY, eZ, e0, e1 int32
	var ak, e2, ck, e3, e4, a2, e5, e6, e7, e8, al, e9, fa, fb, cl, fc int32
	var fd, a3, fe, ff, fg, R, S, fh, fi, fj, fk, fl, cm, fm, fn, fo int32
	var fp, fq, fr, fs, ft, am, an, ao, fu, fv, fw, K, fx, cn, fy, a4 int32
	var co, cp, fz, fA, a5, T, ap, y, fB, fC, z, fD, cq, fE, fF, fG int32
	var fH, fI, L, fJ, fK, fL, fM, fN, a6, a7, aq, U, cr, fO, fP, fQ int32
	var fR, fS, fT, fU, a8, fV, fW, cs, t, fX, ct, fY, fZ, ar, f0, cu int32
	var f1, f2, cv, f3, cw, f4, cx, cy, f5, f6, f7, f8, f9, ga, N, gb int32
	var gc, gd, cz, ge, s, gf, gg, cA, cB, cC, gh, cD, as, gi, gj, gk int32
	var gl, gm, gn, gp, gq, at, gr, gs, gt, gu, gv, gw, gx, gy, cE, cF int32
	var gz, gA, cG, gB, gC, gD, gE, gF, gG, cH, gH, gI, gJ, gK, gL, cI int32
	var gM, a9, gN, ba, au, av, gO, aw, gP, gQ, gR, cJ, V, cK, bb, gS int32
	var cL, cM, cN, cO, bc, bd, gT, gU, gV, ax, ay, gW, gX, gY, gZ, g0 int32
	var g1, be, g2, g3, g4, az, bf, bg, g5, g6, g7, g8, g9, ha, hb, bh int32
	var hc, cP, hd, he, bi, hf, cQ, hg, hh, cR, cS, hi, hj, hk, hl, hm int32
	var hn, bj, ho, hp, hq, hr, hs, bk, cT, cU, cV, ht, cW, F, aA, W int32
	var aB, hu, hv, cX, X, cY, cZ, hw, hx, hy, hz, hA, hB, c0, hC, hD int32
	var bl, bm, hE, hF, hG, hH, hI, hJ, hK, hL, c1, hM, hN, hO, hP, hQ int32
	var hR, hS, c2, hT, hU, hV, hW, hX, aC, hY, c3, c4, hZ, bn, h0, h1 int32
	var h2, h3, h4, bo, h5, h6, h7, Y, c5, c6, h8, h9, ia, ib, ic, id int32
	var ie, c7, ig, c8, ih, aD, aE, ii, c9, bp, ij, ik, G, il, bq, da int32
	var im, db, dc, in, io, ip, iq, ir, is, br, it, iu, iv, dd, iw, de int32
	var df, bs, ix, dg, bt, bu, bv, bw, bx, iy, iz, aF, iA, iB, iC, Z int32
	var aa, O, ab, ac, ad, iD, iE, iF, dh, by, bz, bA, bB, bC, iG, iH int32
	var aG, iI, iJ, iK, bD, bE, bF, bG, bH, bI, iL, bJ, iM, iN, iO, iP int32
	var iQ, di, iR, iS, dj, dk, iT, iU, iV, iW, iX, iY, iZ, dl, i0, i1 int32
	var bK, dm, bL, bM, i2, dn, i3, i4, i5, i6, i7, i8, i9, ja, do, jb int32
	var jc, jd, je, jf, jg, bN, jh, ji, jj, g, h, i, j, k, l, n int32
	var jk, jl, jm, jn, jo, jp, B, jq, jr, js int32
	var jt, aH, ju, dp, f, jv, bO, o int64
	P = 0
	dq = m.G1
	if dq == 2 {
		goto r
	}
	C = l0
	v = l1
	D = l2
	bP = P
	bQ = P
	p = P
	aH = 0
	r = P
s:
	dC = m.G1
	if dC == 2 {
		goto t
	}
	d = P
u:
	dJ = m.G1
	if dJ == 0 {
		goto v
	}
	ae = bP
	e = bQ
w:
	dL = m.G1
	if dL == 0 {
		goto x
	}
	aK = ae
y:
	dM = m.G1
	bU = 0
	if base.B2i32(dM == bU)|base.B2i32(d == bU) != 0 {
		goto z
	}
	aV = v
A:
	ep = m.G1
	if ep == 0 {
		goto B
	}
C:
	c = aV
	b5 = aK
D:
	eq = m.G1
	if eq != 0 {
		goto E
	}
	af = base.B2i32(D&1 == 0)
F:
	er = m.G1
	if af|er == 0 {
		goto G
	}
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	dp = aH
I:
	b8 = D
	f = dp
J:
	eu = m.G1
	if eu == 0 {
		goto K
	}
	ag = b8
	H = af
L:
	ev = m.G1
	if ev == 0 {
		goto M
	}
	ah = C
	Q = ag
	ai = H
N:
	ex = m.G1
	if ah != 0 {
		goto O
	}
	cc = 1
P:
	if cc != 0 {
		goto Q
	}
R:
	eA = m.G1
	if eA == 0 {
		goto S
	}
	aj = ah
	q = Q
	aZ = ai
T:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(d == 3) != 0 {
		goto U
	}
V:
	fs = m.G1
	if fs == 0 {
		goto W
	}
	am = aj
	an = aZ
	ao = r
X:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 4) != 0 {
		goto Y
	}
	K = am
Z:
	fx = m.G1
	if fx == 0 {
		goto aa
	}
	T = an
	ap = p
	y = ao
ab:
	fB = m.G1
	if fB == 0 {
		goto ac
	}
	z = ap
ad:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 5) != 0 {
		goto ae
	}
	s = K
af:
	gf = m.G1
	if gf == 0 {
		goto ag
	}
	as = T
ah:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 6) != 0 {
		goto ai
	}
	a9 = s
aj:
	gN = m.G1
	if gN == 0 {
		V = a9
		cK = as
		bb = z
		goto ak
	}
	ba = a9
	au = as
	av = z
f:
	gO = m.G1
	if gO != 0 {
		goto al
	}
	aw = e + 288
am:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(d == 7) != 0 {
		goto an
	}
	cJ = aw
ao:
	V = cJ
	cK = au
	bb = av
ak:
	gS = m.G1
	if gS == 0 {
		goto ap
	}
	cM = cK
aq:
	cN = V
	cO = c
	bc = cM
	bd = bb
ar:
	gT = m.G1
	if gT == 0 {
		goto as
	}
	ax = cN
	ay = cO
at:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
av:
	hs = m.G1
	if hs == 0 {
		goto aw
	}
	bk = ax
	cT = ay
	cU = bc
	cV = bd
ax:
	ht = m.G1
	if ht != 0 {
		goto ay
	}
	cW = int32(uint32(bk) >> 1)
az:
	F = cW
	aA = cT
	W = cU
	aB = cV
aA:
	hu = m.G1
	hv = m.G1
	if hv != 0 {
		goto aB
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+284))
	X = cX
	cY = base.B2i32(cX == 0)
aC:
	if cY != 0 {
		goto aD
	}
	cZ = 1
aE:
	if cZ != 0 {
		goto aF
	}
aG:
	hX = m.G1
	if hX == 0 {
		goto aH
	}
	aC = aA
aI:
	hY = m.G1
	if hY|aC == 0 {
		goto aJ
	}
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(d == 10) != 0 {
		goto aK
	}
	de = aC
aL:
	df = F
	bs = de
aM:
	ix = m.G1
	if ix == 0 {
		goto aN
	}
	dg = df
	bt = bs
	bu = X
	bv = W
	bw = aB
	bx = y
aO:
	iy = m.G1
	if iy == 0 {
		goto aP
	}
	aF = dg
aQ:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(d == 11) != 0 {
		goto aR
	}
aS:
	iC = m.G1
	if iC == 0 {
		goto aT
	}
	Z = aF
	aa = bt
	O = bu
	ab = bv
	ac = bw
	ad = bx
c:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 12) != 0 {
		goto aU
	}
aV:
	iF = m.G1
	if iF == 0 {
		goto aW
	}
	dh = Z
	by = aa
	bz = O
	bA = ab
	bB = ac
	bC = ad
aX:
	iG = m.G1
	if iG == 0 {
		goto aY
	}
	aG = dh
aZ:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 13) != 0 {
		goto a0
	}
a1:
	iK = m.G1
	if iK == 0 {
		goto a2
	}
	bD = aG
	bE = by
	bF = bz
	bG = bA
	bH = bB
	bI = bC
a3:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 14) != 0 {
		goto a4
	}
a5:
	jf = m.G1
	if jf == 0 {
		goto a6
	}
	bN = bD
a7:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 15) != 0 {
		goto a8
	}
a9:
	jj = m.G1
	if jj == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 36
	du = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(A)))
	dw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+20))
	jt = *(*int64)(unsafe.Add(a, uint32(A)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = dv
	v = dB
	D = dw
	bP = dx
	bQ = dy
	p = dz
	aH = jt
	r = dA
	goto s
a:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = n
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = l
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 36
	m.StepsLeft = b
	return 0
t:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	d = dI
	goto u
v:
	dK = m.G0
	aI = dK - 320
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+316)) = v
	ae = base.B2i32(v == 0)
	e = aI
	goto w
x:
	if ae != 0 {
		aJ = ae
		goto g
	}
	bR = v & 3
	if bR != 0 {
		aJ = bR
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	bT = base.B2i32(bS&31 == 5)
	if bS&31 == 5 {
		c = v
		b5 = bT
		goto D
	}
	aJ = bT
g:
	aK = aJ
	goto y
z:
	aL = 0
	dN = m.G1
	if dN == 2 {
		goto bb
	}
	w = v
	bV = aL
	aN = aL
bc:
	dV = m.G1
	if dV == 2 {
		goto bd
	}
	aO = aL
be:
	d2 = m.G1
	if d2 == 0 {
		goto bf
	}
	aQ = bV
bg:
	d5 = m.G1
	bY = 0
	if base.B2i32(d5 == bY)|base.B2i32(aO == bY) != 0 {
		goto bh
	}
	E = aQ
bi:
	d8 = m.G1
	if d8 != 0 {
		goto bj
	}
	aS = base.B2i32(E == 0)
bk:
	d9 = m.G1
	if d9 == 0 {
		goto bl
	}
bm:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aO == 1) != 0 {
		goto bn
	}
	b0 = E
bo:
	b1 = b0
bp:
	ee = m.G1
	if ee == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eo = m.G1
	if eo == 1 {
		g = C
		h = v
		i = D
		j = aK
		k = p
		o = aH
		l = r
		n = 0
		goto a
	}
	aV = aU
	goto A
bb:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aM)))
	dT = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	w = dS
	bV = dU
	aN = dT
	goto bc
h:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = b4
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = w
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = b3
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	aU = 0
	goto d
bd:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aO = d1
	goto be
bf:
	d3 = base.B2i32(w == 0)
	if w == 0 {
		aP = d3
		goto e
	}
	bW = w & 3
	if bW != 0 {
		aP = bW
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	d4 = base.B2i32(bX&31 != 5)
	if bX&31 != 5 {
		aP = d4
		goto e
	}
	aU = w
	goto d
e:
	aQ = aP
	goto bg
bh:
	aR = 0
	m.StepsLeft = b - 1
	d6 = Fn10772(m, w, 3473, aR, aR)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		b2 = aQ
		b3 = aN
		b4 = aR
		goto h
	}
	E = d6
	goto bi
bj:
	aS = aN
	goto bk
bl:
	if aS != 0 {
		goto i
	}
	if E&3 != 0 {
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if ea&31 == 5 {
		b1 = E
		goto bp
	}
i:
	goto bm
bn:
	m.StepsLeft = b - 1
	ec = Fn7534(m, w)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	ed = m.G1
	if ed == bZ {
		b2 = E
		b3 = aS
		b4 = bZ
		goto h
	}
	b0 = ec
	goto bo
bq:
	aU = b1
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(e)+316)) = aV
	goto C
E:
	af = b5
	goto F
G:
	b6 = D >> 1
	b8 = b6
	f = base.I64_extend_i32_s(b6)
	goto J
H:
	m.StepsLeft = b - 1
	ju = Fn7374(m, D)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	et = m.G1
	if et == b7 {
		g = C
		h = c
		i = D
		j = af
		k = p
		o = aH
		l = r
		n = b7
		goto a
	}
	dp = ju
	goto I
K:
	*(*int64)(unsafe.Add(a, uint32(e)+304)) = f
	b9 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	ag = b9
	H = base.B2i32(b9 == 0)
	goto L
M:
	if H != 0 {
		dg = C
		bt = c
		bu = ag
		bv = H
		bw = p
		bx = r
		goto aO
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag - -64)))
	if ca != 0 {
		goto br
	}
	x = C
bs:
	ew = base.B2i32(x == 0)
	if x == 0 {
		Z = ew
		aa = c
		O = x
		ab = H
		ac = p
		ad = r
		goto c
	}
	cb = x & 3
	if cb != 0 {
		Z = cb
		aa = c
		O = x
		ab = H
		ac = p
		ad = r
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = aW & 2048
	if aX != 0 {
		Z = aW
		aa = c
		O = x
		ab = aX
		ac = p
		ad = r
		goto c
	}
	ah = base.B2i32(aW&16415 != 16389)
	Q = x
	ai = aX
	goto N
br:
	x = ca
	goto bs
O:
	cc = ex
	goto P
Q:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 2) != 0 {
		goto bt
	}
bu:
	goto R
bt:
	m.StepsLeft = b - 1
	Fn9456(m, Q)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		g = ah
		h = c
		i = Q
		j = ai
		k = p
		o = f
		l = r
		n = 2
		goto a
	}
	goto bu
S:
	I = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	eB = base.B2i32(I == 0)
	if I == 0 {
		dh = eB
		by = c
		bz = I
		bA = ai
		bB = p
		bC = r
		goto aX
	}
	aY = I + 8
	cd = *(*int32)(unsafe.Add(a, uint32(aY)))
	ce = base.B2i32(cd < 0)
	if cd < 0 {
		bD = aY
		bE = c
		bF = I
		bG = ce
		bH = p
		bI = r
		goto a3
	}
	aj = aY
	q = I
	aZ = ce
	goto T
U:
	cf = 0
	eD = m.G1
	if eD == 2 {
		goto bv
	}
	u = q
bw:
	eK = m.G1
	if eK == 2 {
		goto bx
	}
	J = cf
by:
	eR = m.G1
	if eR != 0 {
		goto bz
	}
	a0 = base.B2i32(u == 0)
bA:
	eS = m.G1
	eT = m.G1
	if eT != 0 {
		goto bB
	}
	if a0 != 0 {
		goto bC
	}
	eU = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if eU < 0 {
		a2 = u
		goto bD
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(u+12))))
	if eV&2 == 0 {
		cl = u
		goto bE
	}
	eW = *(*int32)(unsafe.Add(a, uint32(u+56)))
	cg = base.B2i32(eW == 0)
bF:
	if cg != 0 {
		goto bG
	}
	ch = 1
bH:
	a1 = 0
	eX = m.G1
	if base.B2i32(eX == a1)|base.B2i32(J == a1) != 0 {
		goto bI
	}
	ci = a1
bJ:
	if ci != 0 {
		goto bK
	}
bL:
	eZ = m.G1
	if eZ == 0 {
		goto j
	}
bC:
	e0 = m.G1
	if e0 == 0 {
		goto bM
	}
	ak = u
bN:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(J == 1) != 0 {
		goto bO
	}
bP:
	e4 = m.G1
	if e4 == 0 {
		goto bQ
	}
	a2 = ak
bD:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(J == 2) != 0 {
		goto bR
	}
bS:
	e7 = m.G1
	if e7 == 0 {
		goto bT
	}
	al = a2
bU:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(J == 3) != 0 {
		goto bV
	}
bW:
	fb = m.G1
	if fb == 0 {
		goto bX
	}
	cl = al
bE:
	fc = m.G1
	if fc == 0 {
		goto bY
	}
	a3 = cl
bZ:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(J == 4) != 0 {
		goto b0
	}
b1:
	fg = m.G1
	if fg == 0 {
		goto b2
	}
j:
	fr = m.G1
	if fr == 1 {
		g = aj
		h = c
		i = q
		j = aZ
		k = p
		o = f
		l = r
		n = 3
		goto a
	}
	goto V
bv:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	u = eJ
	goto bw
b:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = S
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cm = 4
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + cm
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = R
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + cm
	goto j
bx:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	J = eQ
	goto by
bz:
	a0 = cf
	goto bA
bB:
	cg = a0
	goto bF
bG:
	ch = eS
	goto bH
bI:
	ci = ch
	goto bJ
bK:
	cj = 1
	m.StepsLeft = b - 1
	Fn6207(m, u, cj)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == cj {
		R = u
		S = 0
		goto b
	}
	goto bL
bM:
	e1 = *(*int32)(unsafe.Add(a, _consts[50]))
	ak = e1
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn4979(m, ak, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	ck = 1
	e3 = m.G1
	if e3 == ck {
		R = ak
		S = ck
		goto b
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.StepsLeft = b - 1
	Fn10084(m)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		R = a2
		S = 2
		goto b
	}
	goto bS
bT:
	e8 = *(*int32)(unsafe.Add(a, _consts[50]))
	al = e8
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn4979(m, al, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		R = al
		S = 3
		goto b
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	fd = *(*int32)(unsafe.Add(a, _consts[50]))
	a3 = fd
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn4979(m, a3, 25248724, 0)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		R = a3
		S = 4
		goto b
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = q
	ft = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = ft
	am = e + 16
	an = e + 280
	ao = e + 284
	goto X
Y:
	m.StepsLeft = b - 1
	fv = Fn9472(m, c, am, 256, an, ao)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		g = am
		h = c
		i = q
		j = an
		k = p
		o = f
		l = ao
		n = 4
		goto a
	}
	K = fv
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = K
	cn = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = cn
	fy = m.G0
	a4 = fy - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	co = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(co+28)))
	fz = *(*int32)(unsafe.Add(a, uint32(cp+248)))
	if fz == 0 {
		goto b3
	}
	a5 = 2
b4:
	m.G0 = a4 + 16
	T = cn
	ap = base.B2i32(a5 == 2)
	y = a5
	goto ab
b3:
	fA = *(*int32)(unsafe.Add(a, uint32(cp+244)))
	a5 = fA
	goto b4
ac:
	if ap != 0 {
		ba = K
		au = T
		av = ap
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(q)))
	z = fC
	goto ad
ae:
	cq = 0
	fE = m.G1
	if fE == 2 {
		goto b5
	}
	a6 = y
	a7 = z
	bO = f
	aq = K
	U = T
	cr = cq
b6:
	fO = m.G1
	if fO == 2 {
		goto b7
	}
	a8 = cq
b8:
	fV = m.G1
	if fV == 0 {
		goto b9
	}
	t = cr
ca:
	fX = m.G1
	ct = 0
	if base.B2i32(fX == ct)|base.B2i32(a8 == ct) != 0 {
		goto cb
	}
	ar = aq
cc:
	f0 = m.G1
	if f0 == 0 {
		goto cd
	}
ce:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(a8 == 1) != 0 {
		goto cf
	}
	cw = U
cg:
	f4 = m.G1
	if f4 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ge = m.G1
	if ge == 1 {
		g = K
		h = c
		i = q
		j = T
		k = z
		o = f
		l = y
		n = 5
		goto a
	}
	s = cz
	goto af
b5:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 28
	fI = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(L)))
	jv = *(*int64)(unsafe.Add(a, uint32(L)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(L)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(L)+24))
	fN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a6 = fJ
	a7 = fN
	bO = jv
	aq = fK
	U = fL
	cr = fM
	goto b6
l:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = cy
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a6
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a7
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = t
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 28
	cz = 0
	goto k
b7:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	a8 = fU
	goto b8
b9:
	fW = m.G0
	cs = fW - 32
	m.G0 = cs
	t = cs
	goto ca
cb:
	m.StepsLeft = b - 1
	fY = Fn6531(m, aq, U, 128)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		cx = aq
		cy = 0
		goto l
	}
	ar = fY
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = U
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cu
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	goto ce
cf:
	m.StepsLeft = b - 1
	f2 = Fn5194(m, 4274, t, 4271, ar)
	a = m.M
	b = m.StepsLeft
	cv = 1
	f3 = m.G1
	if f3 == cv {
		cx = ar
		cy = cv
		goto l
	}
	cw = f2
	goto cg
ch:
	m.G0 = t + 32
	cz = cw
	goto k
ag:
	gg = base.B2i32(s == 10)
	if s == 10 {
		ba = s
		au = gg
		av = z
		goto f
	}
	cA = 0
	cB = base.B2i32(s&1 == cA)
	if cB != cA {
		as = cB
		goto ah
	}
	cC = base.B2i32(0 <= s)
	if 0 <= s {
		bk = s
		cT = c
		cU = cC
		cV = z
		goto ax
	}
	gh = 28744564
	cD = 0 - s>>1
	*(*int32)(unsafe.Add(a, _consts[17])) = cD
	cN = cD
	cO = gh
	bc = cC
	bd = z
	goto ar
ai:
	gj = m.G1
	if gj == 2 {
		goto ci
	}
	at = s
cj:
	gr = m.G1
	gs = m.G1
	if gs == 2 {
		goto ck
	}
	cE = 0
cl:
	if base.B2i32(gr == 0)|base.B2i32(cE == 0) != 0 {
		goto cm
	}
	cG = at
cn:
	gB = m.G1
	if gB == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gM = m.G1
	if gM == 1 {
		g = s
		h = c
		i = q
		j = as
		k = z
		o = f
		l = y
		n = 6
		goto a
	}
	a9 = cI
	goto aj
ci:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	at = gq
	goto cj
cp:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = cF
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	cH = 4
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + cH
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = at
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + cH
	cI = 0
	goto m
ck:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cE = gy
	goto cl
cm:
	cF = 0
	m.StepsLeft = b - 1
	gz = Fn7372(m, at, cF)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto cp
	}
	cG = gz
	goto cn
co:
	cI = cG
	goto m
al:
	aw = ba
	goto am
an:
	m.StepsLeft = b - 1
	gQ = Fn10099(m, q, 3230, aw, 2)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		g = aw
		h = c
		i = q
		j = au
		k = av
		o = f
		l = y
		n = 7
		goto a
	}
	cJ = gQ
	goto ao
ap:
	cL = base.B2i32(0 <= V)
	if 0 <= V {
		F = V
		aA = c
		W = cL
		aB = bb
		goto aA
	}
	cM = cL
	goto aq
as:
	gU = *(*int32)(unsafe.Add(a, _consts[17]))
	gV = *(*int32)(unsafe.Add(a, uint32(q+24)))
	ax = gU
	ay = gV
	goto at
au:
	gX = m.G1
	if gX == 2 {
		goto cq
	}
	az = 25257850
	bf = ax
	bg = ay
cr:
	g5 = m.G1
	if g5 == 2 {
		goto cs
	}
	bh = 0
ct:
	hc = m.G1
	cP = 0
	if base.B2i32(hc == cP)|base.B2i32(bh == cP) != 0 {
		goto cu
	}
	bi = az
cv:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(bh == 1) != 0 {
		goto cw
	}
cx:
	hh = m.G1
	if hh == 0 {
		goto cy
	}
cz:
	hr = m.G1
	if hr == 1 {
		g = ax
		h = ay
		i = q
		j = bc
		k = bd
		o = f
		l = y
		n = 8
		goto a
	}
	goto av
cq:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 12
	g1 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(be)))
	g3 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	az = g2
	bf = g3
	bg = g4
	goto cr
n:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = cS
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cR
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bg
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 12
	goto cz
cs:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	bh = hb
	goto ct
cu:
	m.StepsLeft = b - 1
	hd = Fn5113(m, az, bf, bg)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		cR = az
		cS = 0
		goto n
	}
	bi = hd
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn5150(m, bi)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	hg = m.G1
	if hg == cQ {
		cR = bi
		cS = cQ
		goto n
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cW = bk
	goto az
aB:
	X = q
	cY = W
	goto aC
aD:
	cZ = hu
	goto aE
aF:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(d == 9) != 0 {
		goto cA
	}
cB:
	goto aG
cA:
	hx = m.G1
	if hx == 2 {
		goto cC
	}
	bl = aA
	bm = X
cD:
	hE = m.G1
	hF = m.G1
	if hF == 2 {
		goto cE
	}
	c1 = 0
cF:
	if base.B2i32(hE == 0)|base.B2i32(c1 == 0) != 0 {
		goto cG
	}
o:
	hW = m.G1
	if hW == 1 {
		g = F
		h = aA
		i = X
		j = W
		k = aB
		o = f
		l = y
		n = 9
		goto a
	}
	goto cB
cC:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 8
	hB = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(c0)))
	hD = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	bl = hC
	bm = hD
	goto cD
cH:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bl
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = bm
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 8
	goto o
cE:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	c1 = hL
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn9471(m, bl, bm)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		goto cH
	}
	goto o
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 316
	aC = base.B2i32(1073741823 < uint32(F))
	goto aI
aJ:
	c3 = 1
	c4 = F << (uint(c3) % 32)
	df = c4
	bs = c4 | c3
	goto aM
aK:
	bn = 0
	h0 = m.G1
	if h0 == 2 {
		goto cI
	}
	Y = F
	c5 = bn
	c6 = bn
cJ:
	h8 = m.G1
	if h8 == 2 {
		goto cK
	}
	c7 = bn
cL:
	ig = m.G1
	if ig == 0 {
		goto cM
	}
	aD = c5
	aE = c6
cN:
	ii = m.G1
	c9 = 0
	if base.B2i32(ii == c9)|base.B2i32(c7 == c9) != 0 {
		goto cO
	}
	G = aD
cP:
	il = m.G1
	if il == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iw = m.G1
	if iw == 1 {
		g = F
		h = aC
		i = X
		j = W
		k = aB
		o = f
		l = y
		n = 10
		goto a
	}
	de = dd
	goto aL
cI:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 12
	h4 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	Y = h5
	c5 = h6
	c6 = h7
	goto cJ
cR:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = 0
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Y
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = aE
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 12
	dd = 0
	goto p
cK:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	c7 = ie
	goto cL
cM:
	c8 = Y >> 31
	ih = *(*int32)(unsafe.Add(a, _consts[49]))
	aD = ih
	aE = c8 ^ Y - c8
	goto cN
cO:
	bp = 1
	m.StepsLeft = b - 1
	ij = Fn4117(m, aD, bp, bp)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == bp {
		goto cR
	}
	G = ij
	goto cP
cQ:
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if bq&16384 != 0 {
		goto cS
	}
	im = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(im))) = aE
	db = bq
	dc = 1
cT:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = dc
	if Y < 0 {
		goto cU
	}
cV:
	dd = G
	goto p
cS:
	da = bq&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = da
	db = da
	dc = aE
	goto cT
cU:
	*(*int32)(unsafe.Add(a, uint32(G))) = db & -8193
	goto cV
aN:
	m.G0 = e + 320
	m.StepsLeft = b
	return bs
aP:
	iz = *(*int32)(unsafe.Add(a, _consts[50]))
	aF = iz
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4979(m, aF, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		g = aF
		h = bt
		i = bu
		j = bv
		k = bw
		o = f
		l = bx
		n = 11
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn5120(m, O)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		g = Z
		h = aa
		i = O
		j = ab
		k = ac
		o = f
		l = ad
		n = 12
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	iH = *(*int32)(unsafe.Add(a, _consts[50]))
	aG = iH
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4979(m, aG, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		g = aG
		h = by
		i = bz
		j = bA
		k = bB
		o = f
		l = bC
		n = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bJ = 0
	iM = m.G1
	if iM == 2 {
		goto cW
	}
	dj = bJ
	dk = bJ
cX:
	iT = m.G1
	if iT == 2 {
		goto cY
	}
	dl = bJ
cZ:
	i0 = m.G1
	if i0 == 0 {
		goto c0
	}
	bL = dj
	bM = dk
c1:
	i2 = m.G1
	dn = 0
	if base.B2i32(i2 == dn)|base.B2i32(dl == dn) != 0 {
		goto c2
	}
c3:
	i4 = m.G1
	if i4 == 0 {
		goto c4
	}
q:
	je = m.G1
	if je == 1 {
		g = bD
		h = bE
		i = bF
		j = bG
		k = bH
		o = f
		l = bI
		n = 14
		goto a
	}
	goto a5
cW:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 8
	iQ = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(di)))
	iS = *(*int32)(unsafe.Add(a, uint32(di)+4))
	dj = iS
	dk = iR
	goto cX
c5:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bM
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = bL
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 8
	goto q
cY:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	dl = iZ
	goto cZ
c0:
	i1 = m.G0
	bK = i1 - 16
	m.G0 = bK
	m.StepsLeft = b - 1
	dm = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = dm
	bL = dm
	bM = bK
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn10083(m, bL)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		goto c5
	}
	goto c3
c4:
	m.G0 = bM + 16
	goto q
a6:
	jg = *(*int32)(unsafe.Add(a, _consts[50]))
	bN = jg
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4979(m, bN, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		g = bN
		h = bE
		i = bF
		j = bG
		k = bH
		o = f
		l = bI
		n = 15
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6369(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c6, c7, c8, c9, da, E, db, dc, dd, de, df, dg, n, bT, bU int32
	var R, t, bV, dh, di, dj, dk, dl, dm, dn, d, do, dp, bW, bX, aj int32
	var ak, z, dq, bY, s, dr, bZ, aY, aZ, al, l, am, ds, b0, a0, dt int32
	var b1, du, dv, an, b2, p, S, ao, dw, dx, ap, dy, dz, b3, dA, aq int32
	var dB, dC, dD, A, c, dE, T, dF, b4, dG, dH, dI, ar, dJ, dK, b5 int32
	var dL, b6, b7, b8, r, dM, a1, a2, a3, B, dN, dO, dP, F, dQ, dR int32
	var as, b9, dS, dT, ca, a4, cb, dU, dV, at, U, dW, V, dX, dY, dZ int32
	var d0, d1, G, d2, d3, d4, d5, d6, d7, au, av, aw, cc, a5, cd, d8 int32
	var d9, ea, eb, ec, ed, ee, a6, ef, eg, ce, ax, ay, eh, cf, ei, ej int32
	var W, ek, el, cg, ch, em, en, ci, eo, az, ep, cj, eq, ck, er, es int32
	var cl, et, cm, a7, eu, cn, co, ev, ew, ex, ey, ez, eA, H, eB, eC int32
	var eD, cp, eE, a8, eF, e, a9, q, o, eG, I, eH, ba, aA, eI, cq int32
	var eJ, eK, eL, bb, eM, aB, eN, cr, eO, eP, eQ, eR, eS, bc, eT, eU int32
	var eV, aC, bd, aD, eW, eX, eY, eZ, e0, e1, e2, be, e3, cs, e4, e5 int32
	var e6, ct, e7, e8, cu, e9, fa, fb, fc, fd, fe, bf, ff, fg, fh, cv int32
	var fi, cw, bg, J, fj, fk, fl, K, fm, fn, aE, cx, fo, fp, cy, bh int32
	var cz, fq, fr, aF, aG, fs, X, ft, fu, fv, fw, fx, L, fy, fz, fA int32
	var fB, fC, fD, aH, aI, aJ, cA, bi, cB, fE, fF, fG, fH, fI, fJ, fK int32
	var bj, fL, fM, cC, aK, aL, fN, cD, fO, fP, Y, fQ, fR, cE, cF, fS int32
	var fT, cG, fU, aM, fV, cH, fW, cI, fX, fY, cJ, fZ, cK, bk, f0, cL int32
	var cM, f1, f2, f3, f4, f5, f6, N, f7, f8, f9, cN, ga, cO, gb, u int32
	var v, w, x, y, gc, cP, bl, bm, bn, bo, gd, ge, aN, gf, gg, gh int32
	var Z, aa, O, ab, ac, gi, gj, gk, cQ, bp, bq, br, bs, gl, gm, aO int32
	var gn, gp, gq, cR, bt, bu, bv, aP, gr, gs, aQ, gt, gu, gv, gw, gx int32
	var gy, bw, gz, gA, gB, aR, bx, by, gC, gD, gE, gF, gG, gH, gI, bz int32
	var gJ, cS, gK, gL, bA, gM, cT, gN, gO, cU, cV, gP, gQ, gR, gS, gT int32
	var gU, bB, gV, gW, gX, gY, gZ, bC, aS, bD, bE, bF, g0, bG, g1, g2 int32
	var g3, g4, g5, bH, g6, g7, g8, C, cW, cX, g9, ha, hb, hc, hd, he int32
	var hf, aT, hg, hh, hi, hj, aU, ad, hk, cY, hl, hm, ae, hn, aV, ho int32
	var hp, hq, aW, hr, hs, cZ, ht, bI, hu, hv, hw, bJ, bK, bL, bM, hx int32
	var hy, hz, hA, hB, hC, bN, hD, hE, hF, hG, hH, c0, bO, bP, bQ, bR int32
	var hI, hJ, aX, hK, hL, hM, P, af, ag, ah, ai, hN, hO, hP, c1, c2 int32
	var c3, c4, c5, hQ, hR, bS, hS, hT, hU, f, g, h, i, j, k, hV int32
	var hW, hX, hY, hZ, h0, Q, h1, h2, h3 int32
	_, _ = e6, hs
	D = 0
	c6 = m.G1
	if c6 == 2 {
		goto p
	}
	n = l0
	bT = D
	bU = D
	R = D
	t = D
	bV = D
q:
	dh = m.G1
	if dh == 2 {
		goto r
	}
	d = D
s:
	do = m.G1
	if do == 0 {
		goto t
	}
	aj = bT
	ak = bU
	z = bV
u:
	dq = m.G1
	if dq == 0 {
		goto v
	}
	al = aj
	l = ak
	am = R
w:
	ds = m.G1
	if al != 0 {
		goto x
	}
	b0 = 1
y:
	a0 = 0
	dt = m.G1
	if base.B2i32(dt == a0)|base.B2i32(d == a0) != 0 {
		goto z
	}
	b1 = a0
A:
	if b1 != 0 {
		goto B
	}
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	p = al
	S = am
	ao = t
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	ap = ao
G:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	aq = S
I:
	dB = m.G1
	if dB == 0 {
		goto J
	}
	A = aq
	c = ap
K:
	dE = m.G1
	if dE == 0 {
		goto L
	}
	T = n
M:
	dF = m.G1
	if T != 0 {
		goto N
	}
	b4 = 1
O:
	if b4 != 0 {
		goto P
	}
	b8 = T
	r = A
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
	a3 = b8
	B = p
S:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 3) != 0 {
		goto T
	}
	F = l
U:
	dQ = m.G1
	if dQ == 0 {
		goto V
	}
	at = a3
	U = F
W:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 4) != 0 {
		goto X
	}
	a8 = at
Y:
	eF = m.G1
	if eF == 0 {
		goto Z
	}
	e = a8
	a9 = B
	q = U
	o = r
aa:
	eG = m.G1
	if eG == 0 {
		goto ab
	}
	I = a9
ac:
	eH = m.G1
	if eH == 0 {
		goto ad
	}
	aA = I
ae:
	eI = m.G1
	if aA != 0 {
		goto af
	}
	cq = 1
ag:
	if cq != 0 {
		goto ah
	}
ai:
	eL = m.G1
	if eL == 0 {
		goto aj
	}
	aB = aA
ak:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 6) != 0 {
		goto al
	}
	cw = e
am:
	bg = cw
	J = aB
an:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 7) != 0 {
		goto ao
	}
	K = q
ap:
	fm = m.G1
	if fm == 0 {
		goto aq
	}
	aF = bg
	aG = K
ar:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 8) != 0 {
		goto as
	}
	cO = aF
at:
	gb = m.G1
	if gb == 0 {
		goto au
	}
av:
	u = cO
	v = J
	w = aG
	x = o
	y = c
b:
	gc = m.G1
	if gc == 0 {
		goto aw
	}
	cP = u
	bl = v
	bm = w
	bn = x
	bo = y
ax:
	gd = m.G1
	if gd == 0 {
		goto ay
	}
	aN = cP
az:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(d == 9) != 0 {
		goto aA
	}
aB:
	gh = m.G1
	if gh == 0 {
		goto aC
	}
	Z = aN
	aa = bl
	O = bm
	ab = bn
	ac = bo
c:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
aE:
	gk = m.G1
	if gk == 0 {
		goto aF
	}
	cQ = Z
	bp = aa
	bq = O
	br = ab
	bs = ac
aG:
	gl = m.G1
	if gl == 0 {
		goto aH
	}
	aO = cQ
aI:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
aK:
	gq = m.G1
	if gq == 0 {
		goto aL
	}
	cR = aO
	bt = bp
	bu = bq
	bv = br
	aP = bs
aM:
	gr = m.G1
	if gr == 0 {
		goto aN
	}
	aQ = cR
aO:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 12) != 0 {
		goto aP
	}
aQ:
	gZ = m.G1
	if gZ == 0 {
		goto aR
	}
	bC = aQ
	aS = bt
	bD = bu
	bE = bv
	bF = aP
aS:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 13) != 0 {
		goto aT
	}
aU:
	hH = m.G1
	if hH == 0 {
		goto aV
	}
	c0 = bC
	bO = aS
	bP = bD
	bQ = bE
	bR = bF
aW:
	hI = m.G1
	if hI == 0 {
		goto aX
	}
	aX = c0
aY:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(d == 14) != 0 {
		goto aZ
	}
a0:
	hM = m.G1
	if hM == 0 {
		goto a1
	}
	P = aX
	af = bO
	ag = bP
	ah = bQ
	ai = bR
d:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
a3:
	hP = m.G1
	if hP == 0 {
		goto a4
	}
	c1 = P
	c2 = af
	c3 = ag
	c4 = ah
	c5 = ai
a5:
	hQ = m.G1
	if hQ == 0 {
		goto a6
	}
	bS = c1
a7:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(d == 16) != 0 {
		goto a8
	}
a9:
	hU = m.G1
	if hU == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 24
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+16))
	de = *(*int32)(unsafe.Add(a, uint32(E)+20))
	df = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = db
	bT = dg
	bU = df
	R = dc
	t = dd
	bV = de
	goto q
a:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = k
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = z
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 24
	m.StepsLeft = b
	return 0
r:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	d = dn
	goto s
t:
	dp = m.G0
	bW = dp - 144
	m.G0 = bW
	bX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	aj = base.B2i32(bX == 0)
	ak = bX
	z = bW
	goto u
v:
	if aj != 0 {
		cP = n
		bl = aj
		bm = ak
		bn = R
		bo = t
		goto ax
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ak - -64)))
	if bY != 0 {
		goto bb
	}
	s = n
bc:
	dr = base.B2i32(s == 0)
	if s == 0 {
		Z = n
		aa = dr
		O = s
		ab = R
		ac = t
		goto c
	}
	bZ = s & 3
	if bZ != 0 {
		Z = n
		aa = bZ
		O = s
		ab = R
		ac = t
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = aY & 2048
	if aZ != 0 {
		Z = n
		aa = aY
		O = s
		ab = aZ
		ac = t
		goto c
	}
	al = base.B2i32(aY&16415 != 16389)
	l = s
	am = aZ
	goto w
bb:
	s = bY
	goto bc
x:
	b0 = ds
	goto y
z:
	b1 = b0
	goto A
B:
	m.StepsLeft = b - 1
	Fn9456(m, l)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		f = n
		g = al
		h = l
		i = am
		j = t
		k = 0
		goto a
	}
	goto C
D:
	an = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if an == 0 {
		cQ = n
		bp = an
		bq = l
		br = am
		bs = t
		goto aG
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	p = an
	S = b2
	ao = base.B2i32(b2 < 0)
	goto E
F:
	if ao != 0 {
		u = n
		v = p
		w = l
		x = S
		y = ao
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(p+24)))
	ap = dx
	goto G
H:
	m.StepsLeft = b - 1
	dz = Fn12365(m, S, z)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	dA = m.G1
	if dA == b3 {
		f = n
		g = p
		h = l
		i = S
		j = ap
		k = b3
		goto a
	}
	aq = dz
	goto I
J:
	if aq < 0 {
		cR = n
		bt = p
		bu = l
		bv = aq
		aP = ap
		goto aM
	}
	dC = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(p+12)))
	A = dD
	c = base.B2i32(dC&61440 != 49152)
	goto K
L:
	if c != 0 {
		e = n
		a9 = p
		q = l
		o = A
		goto aa
	}
	T = base.B2i32(A&2 == 0)
	goto M
N:
	b4 = dF
	goto O
P:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 2) != 0 {
		goto bd
	}
	ar = T
be:
	dJ = m.G1
	if dJ != 0 {
		goto bf
	}
	dK = base.B2i32(ar < 0)
	if ar < 0 {
		bC = dK
		aS = p
		bD = l
		bE = A
		bF = c
		goto aS
	}
	b5 = p + 12
	dL = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = b5
	b7 = dL
bg:
	b8 = b6
	r = b7
	goto Q
bd:
	m.StepsLeft = b - 1
	dH = Fn6202(m, p)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		f = T
		g = p
		h = l
		i = A
		j = c
		k = 2
		goto a
	}
	ar = dH
	goto be
bf:
	b6 = ar
	b7 = A
	goto bg
R:
	a1 = r & -3
	*(*int32)(unsafe.Add(a, uint32(p+12))) = a1
	a2 = r & 1
	if a2 != 0 {
		u = a2
		v = a1
		w = l
		x = r
		y = c
		goto b
	}
	a3 = a2
	B = a1
	goto S
T:
	m.StepsLeft = b - 1
	dO = Fn6247(m, l)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		f = a3
		g = B
		h = l
		i = r
		j = c
		k = 3
		goto a
	}
	F = dO
	goto U
V:
	dR = base.B2i32(F == 0)
	if F == 0 {
		u = dR
		v = B
		w = F
		x = r
		y = c
		goto b
	}
	as = F + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(as)))
	dS = base.B2i32(b9 == 0)
	if b9 == 0 {
		u = dS
		v = B
		w = as
		x = r
		y = c
		goto b
	}
	dT = m.G0
	ca = 16
	a4 = dT - ca
	m.G0 = a4
	m.StepsLeft = b - 1
	cb = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cb
	dU = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	*(*int32)(unsafe.Add(a, uint32(dU+144))) = 2
	m.G0 = a4 + ca
	dV = *(*int32)(unsafe.Add(a, uint32(as)))
	at = dV
	U = as
	goto W
X:
	V = 0
	dX = m.G1
	if dX == 2 {
		goto bh
	}
	au = at
	av = z
	aw = V
	cc = V
	a5 = V
	cd = V
bi:
	d8 = m.G1
	if d8 == 2 {
		goto bj
	}
	a6 = V
bk:
	ef = m.G1
	if ef == 0 {
		goto bl
	}
	ax = cc
	ay = cd
bm:
	eh = m.G1
	cf = 0
	if base.B2i32(eh == cf)|base.B2i32(a6 == cf) != 0 {
		goto bn
	}
	W = aw
bo:
	ek = m.G1
	el = m.G1
	if el != 0 {
		goto bp
	}
	cg = base.B2i32(W == 2)
bq:
	if cg != 0 {
		goto br
	}
	ch = 1
bs:
	if ch == 0 {
		a7 = ax
		goto f
	}
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(a6 == 1) != 0 {
		goto bt
	}
	az = a5
bu:
	ep = m.G1
	if ep == 0 {
		goto bv
	}
	cm = ax
bw:
	a7 = cm
f:
	eu = m.G1
	if eu == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eE = m.G1
	if eE == 1 {
		f = at
		g = B
		h = U
		i = r
		j = c
		k = 4
		goto a
	}
	a8 = cp
	goto Y
bh:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	d3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	au = d2
	av = d7
	aw = d3
	cc = d4
	a5 = d6
	cd = d5
	goto bi
h:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = co
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a5
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 24
	cp = 0
	goto g
bj:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	a6 = ee
	goto bk
bl:
	eg = m.G0
	ce = eg - 16
	m.G0 = ce
	ax = 0
	ay = ce
	goto bm
bn:
	m.StepsLeft = b - 1
	ei = Fn8128(m, au, aw)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		cn = aw
		co = 0
		goto h
	}
	W = ei
	goto bo
bp:
	cg = au
	goto bq
br:
	ch = ek
	goto bs
bt:
	m.StepsLeft = b - 1
	en = Fn5024(m, W, 27855148)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eo = m.G1
	if eo == ci {
		cn = W
		co = ci
		goto h
	}
	az = en
	goto bu
bv:
	cj = *(*int32)(unsafe.Add(a, uint32(az)))
	if av != 0 {
		goto by
	}
bz:
	ck = -1
	if cj == ck {
		goto bA
	}
	m.StepsLeft = b - 1
	cl = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cl
	et = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	*(*int32)(unsafe.Add(a, uint32(et+144))) = W
	cm = cj
	goto bw
by:
	eq = *(*int32)(unsafe.Add(a, uint32(az+4)))
	*(*int32)(unsafe.Add(a, uint32(av))) = eq
	goto bz
bA:
	er = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	es = Fn5242(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(es))) = er
	a7 = ck
	goto f
bx:
	m.G0 = ay + 16
	cp = a7
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	u = a8
	v = B
	w = U
	x = r
	y = c
	goto b
ab:
	if o&33 == 1 {
		c0 = e
		bO = a9
		bP = q
		bQ = o
		bR = c
		goto aW
	}
	I = base.B2i32(e == q)
	goto ac
ad:
	if I != 0 {
		bg = e
		J = I
		goto an
	}
	if e == 0 {
		P = e
		af = I
		ag = q
		ah = o
		ai = c
		goto d
	}
	if e&3 != 0 {
		P = e
		af = I
		ag = q
		ah = o
		ai = c
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba&2048 != 0 {
		P = e
		af = ba
		ag = q
		ah = o
		ai = c
		goto d
	}
	aA = base.B2i32(ba&16415 != 16389)
	goto ae
af:
	cq = eI
	goto ag
ah:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 5) != 0 {
		goto bB
	}
bC:
	goto ai
bB:
	m.StepsLeft = b - 1
	Fn9456(m, e)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		f = e
		g = aA
		h = q
		i = o
		j = c
		k = 5
		goto a
	}
	goto bC
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bb == 0 {
		c1 = e
		c2 = bb
		c3 = q
		c4 = o
		c5 = c
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bb - -64))) = 0
	eM = *(*int32)(unsafe.Add(a, _consts[53]))
	aB = eM
	goto ak
al:
	cr = 2
	eO = m.G1
	if eO == cr {
		goto bD
	}
	aC = e
	bd = aB
	aD = cr
bE:
	eW = m.G1
	if eW == 2 {
		goto bF
	}
	be = 0
bG:
	e3 = m.G1
	cs = 0
	if base.B2i32(e3 == cs)|base.B2i32(be == cs) != 0 {
		goto bH
	}
bI:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(be == 1) != 0 {
		goto bJ
	}
bK:
	e8 = m.G1
	if e8 == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fi = m.G1
	if fi == 1 {
		f = e
		g = aB
		h = q
		i = o
		j = c
		k = 6
		goto a
	}
	cw = cv
	goto am
bD:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(bc)))
	eU = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	aC = eT
	bd = eU
	aD = eV
	goto bE
j:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = cu
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aC
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = aD
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 12
	cv = 0
	goto i
bF:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	be = e2
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn10596(m, aC)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		cu = 0
		goto j
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	e6 = Fn10600(m, aC, bd, aD)
	a = m.M
	b = m.StepsLeft
	ct = 1
	e7 = m.G1
	if e7 == ct {
		cu = ct
		goto j
	}
	goto bK
bL:
	cv = aD
	goto i
ao:
	m.StepsLeft = b - 1
	fk = Fn6247(m, q)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		f = bg
		g = J
		h = q
		i = o
		j = c
		k = 7
		goto a
	}
	K = fk
	goto ap
aq:
	fn = base.B2i32(K == 0)
	if K == 0 {
		u = fn
		v = J
		w = K
		x = o
		y = c
		goto b
	}
	aE = K + 16
	cx = *(*int32)(unsafe.Add(a, uint32(aE)))
	fo = base.B2i32(cx == 0)
	if cx == 0 {
		u = fo
		v = J
		w = aE
		x = o
		y = c
		goto b
	}
	fp = m.G0
	cy = 16
	bh = fp - cy
	m.G0 = bh
	m.StepsLeft = b - 1
	cz = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cz
	fq = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	*(*int32)(unsafe.Add(a, uint32(fq+144))) = 2
	m.G0 = bh + cy
	fr = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = fr
	aG = aE
	goto ar
as:
	X = 0
	ft = m.G1
	if ft == 2 {
		goto bM
	}
	aH = aF
	aI = z
	aJ = X
	cA = X
	bi = X
	cB = X
bN:
	fE = m.G1
	if fE == 2 {
		goto bO
	}
	bj = X
bP:
	fL = m.G1
	if fL == 0 {
		goto bQ
	}
	aK = cA
	aL = cB
bR:
	fN = m.G1
	cD = 0
	if base.B2i32(fN == cD)|base.B2i32(bj == cD) != 0 {
		goto bS
	}
	Y = aJ
bT:
	fQ = m.G1
	fR = m.G1
	if fR != 0 {
		goto bU
	}
	cE = base.B2i32(Y == 2)
bV:
	if cE != 0 {
		goto bW
	}
	cF = 1
bX:
	if cF == 0 {
		bk = aK
		goto k
	}
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(bj == 1) != 0 {
		goto bY
	}
	aM = bi
bZ:
	fV = m.G1
	if fV == 0 {
		goto b0
	}
	cK = aK
b1:
	bk = cK
k:
	f0 = m.G1
	if f0 == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ga = m.G1
	if ga == 1 {
		f = aF
		g = J
		h = aG
		i = o
		j = c
		k = 8
		goto a
	}
	cO = cN
	goto at
bM:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 24
	fx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(L)))
	fz = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(L)+20))
	fD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aH = fy
	aI = fD
	aJ = fz
	cA = fA
	bi = fC
	cB = fB
	goto bN
m:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = cM
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = bi
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 24
	cN = 0
	goto l
bO:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bj = fK
	goto bP
bQ:
	fM = m.G0
	cC = fM - 16
	m.G0 = cC
	aK = 0
	aL = cC
	goto bR
bS:
	m.StepsLeft = b - 1
	fO = Fn8128(m, aH, aJ)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		cL = aJ
		cM = 0
		goto m
	}
	Y = fO
	goto bT
bU:
	cE = aH
	goto bV
bW:
	cF = fQ
	goto bX
bY:
	m.StepsLeft = b - 1
	fT = Fn5024(m, Y, 27855148)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fU = m.G1
	if fU == cG {
		cL = Y
		cM = cG
		goto m
	}
	aM = fT
	goto bZ
b0:
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aI != 0 {
		goto b3
	}
b4:
	cI = -1
	if cH == cI {
		goto b5
	}
	m.StepsLeft = b - 1
	cJ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cJ
	fZ = *(*int32)(unsafe.Add(a, uint32(cJ+28)))
	*(*int32)(unsafe.Add(a, uint32(fZ+144))) = Y
	cK = cH
	goto b1
b3:
	fW = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fW
	goto b4
b5:
	fX = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	fY = Fn5242(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fY))) = fX
	bk = cI
	goto k
b2:
	m.G0 = aL + 16
	cN = bk
	goto l
au:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	goto av
aw:
	m.G0 = z + 144
	m.StepsLeft = b
	return 2
ay:
	ge = *(*int32)(unsafe.Add(a, _consts[50]))
	aN = ge
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4979(m, aN, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		f = aN
		g = bl
		h = bm
		i = bn
		j = bo
		k = 9
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn5120(m, O)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		f = Z
		g = aa
		h = O
		i = ab
		j = ac
		k = 10
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gm = *(*int32)(unsafe.Add(a, _consts[50]))
	aO = gm
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4979(m, aO, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		f = aO
		g = bp
		h = bq
		i = br
		j = bs
		k = 11
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gs = *(*int32)(unsafe.Add(a, _consts[17]))
	aQ = gs
	goto aO
aP:
	gu = m.G1
	if gu == 2 {
		goto b6
	}
	aR = 25185185
	bx = aQ
	by = aP
b7:
	gC = m.G1
	if gC == 2 {
		goto b8
	}
	bz = 0
b9:
	gJ = m.G1
	cS = 0
	if base.B2i32(gJ == cS)|base.B2i32(bz == cS) != 0 {
		goto ca
	}
	bA = aR
cb:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(bz == 1) != 0 {
		goto cc
	}
cd:
	gO = m.G1
	if gO == 0 {
		goto ce
	}
cf:
	gY = m.G1
	if gY == 1 {
		f = aQ
		g = bt
		h = bu
		i = bv
		j = aP
		k = 12
		goto a
	}
	goto aQ
b6:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 12
	gy = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(bw)))
	gA = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	aR = gz
	bx = gA
	by = gB
	goto b7
n:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cV
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = cU
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = by
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 12
	goto cf
b8:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bz = gI
	goto b9
ca:
	m.StepsLeft = b - 1
	gK = Fn5113(m, aR, bx, by)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		cU = aR
		cV = 0
		goto n
	}
	bA = gK
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn5150(m, bA)
	a = m.M
	b = m.StepsLeft
	cT = 1
	gN = m.G1
	if gN == cT {
		cU = bA
		cV = cT
		goto n
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bG = 0
	g1 = m.G1
	if g1 == 2 {
		goto cg
	}
	C = aS
	cW = bG
	cX = bG
ch:
	g9 = m.G1
	if g9 == 2 {
		goto ci
	}
	aT = bG
cj:
	hg = m.G1
	if hg == 0 {
		goto ck
	}
	aU = cW
	ad = cX
cl:
	hk = m.G1
	cY = 0
	if base.B2i32(hk == cY)|base.B2i32(aT == cY) != 0 {
		goto cm
	}
	ae = aU
cn:
	hn = m.G1
	if hn != 0 {
		goto co
	}
	aV = base.B2i32(ad != 64)
cp:
	ho = m.G1
	if ho == 0 {
		goto cq
	}
	aW = C
cr:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(aT == 1) != 0 {
		goto cs
	}
ct:
	bI = aW
o:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(aT == 2) != 0 {
		goto cu
	}
cv:
	hw = m.G1
	if hw == 0 {
		goto cw
	}
cx:
	hG = m.G1
	if hG == 1 {
		f = bC
		g = aS
		h = bD
		i = bE
		j = bF
		k = 13
		goto a
	}
	goto aU
cg:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 12
	g5 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	C = g6
	cW = g8
	cX = g7
	goto ch
e:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = bM
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bK
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 12
	goto cx
ci:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	aT = hf
	goto cj
ck:
	m.StepsLeft = b - 1
	hh = Fn5242(m)
	a = m.M
	b = m.StepsLeft
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(C+24)))
	aU = hj
	ad = hi
	goto cl
cm:
	m.StepsLeft = b - 1
	hl = Fn5113(m, 25257897, ad, aU)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		bJ = C
		bK = aU
		bL = ad
		bM = 0
		goto e
	}
	ae = hl
	goto cn
co:
	aV = ad
	goto cp
cq:
	if aV != 0 {
		bI = C
		goto o
	}
	hp = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if hp&131072 == 0 {
		bI = C
		goto o
	}
	hq = *(*int32)(unsafe.Add(a, _consts[54]))
	aW = hq
	goto cr
cs:
	m.StepsLeft = b - 1
	hs = Fn10599(m, ae, aW, 27)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	ht = m.G1
	if ht == cZ {
		bJ = aW
		bK = ae
		bL = aV
		bM = cZ
		goto e
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn5150(m, ae)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		bJ = bI
		bK = ae
		bL = aV
		bM = 2
		goto e
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	hJ = *(*int32)(unsafe.Add(a, _consts[50]))
	aX = hJ
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4979(m, aX, 25248747, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		f = aX
		g = bO
		h = bP
		i = bQ
		j = bR
		k = 14
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	Fn5120(m, P)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		f = P
		g = af
		h = ag
		i = ah
		j = ai
		k = 15
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	hR = *(*int32)(unsafe.Add(a, _consts[50]))
	bS = hR
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4979(m, bS, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		f = bS
		g = c2
		h = c3
		i = c4
		j = c5
		k = 16
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cW, cX, cY, cZ, c0, h, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, A, j, P, Q, bs, bt, bu, bv, bw, bx, db, dc, dd, de, df int32
	var dg, dh, c, di, by, bz, bA, k, r, Z, B, C, n, dj, dk, D int32
	var aa, dl, s, dm, bB, dn, bC, do, dp, aK, dq, aL, dr, ds, ab, dt int32
	var bD, du, dv, dw, dx, dy, ac, dz, dA, dB, dC, aM, aN, aO, bE, dD int32
	var dE, dF, dG, dH, dI, dJ, bF, dK, dL, E, aP, ad, ae, dM, bG, bH int32
	var dN, dO, af, dP, bI, dQ, bJ, dR, dS, dT, dU, dV, dW, ag, dX, dY int32
	var dZ, bK, bL, d0, aQ, d1, aR, aS, d2, d3, ah, d4, aT, d5, d6, d7 int32
	var d8, d9, R, ea, eb, ec, ed, t, aU, aV, bM, ee, ef, eg, eh, ei int32
	var ej, ek, aW, el, em, bN, l, bO, en, ai, aj, eo, bP, bQ, ep, eq int32
	var S, er, aX, es, aY, et, aZ, ak, eu, ev, bR, ew, al, ex, ey, bS int32
	var bT, bU, bV, a0, a1, ez, bW, eA, eB, bX, a2, eC, bY, bZ, b0, eD int32
	var eE, eF, eG, eH, eI, T, eJ, eK, eL, b1, eM, b2, u, a3, eN, eO int32
	var F, eP, eQ, am, eR, eS, eT, eU, eV, eW, eX, eY, an, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, b3, e7, e8, b4, e9, b5, fa, fb, fc, fd, fe int32
	var ff, fg, b6, fh, fi, fj, fk, fl, b7, fm, ao, fn, fo, fp, v, w int32
	var fq, b8, fr, fs, ft, fu, fv, fw, fx, fy, ap, fz, fA, fB, fC, fD int32
	var fE, fF, a4, fG, b9, fH, fI, a5, fJ, a6, fK, fL, ca, cb, fM, fN int32
	var fO, fP, fQ, cc, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, a7, f1 int32
	var aq, cd, f2, a8, ce, cf, cg, ar, G, o, f3, as, f4, f5, at, f6 int32
	var f7, f8, H, f9, ch, a9, au, ga, gb, gc, ba, gd, ci, cj, ge, gf int32
	var gg, U, av, gh, ck, gi, gj, gk, gl, gm, cl, gn, gp, aw, cm, gq int32
	var bb, gr, gs, gt, gu, gv, gw, gx, gy, cn, gz, gA, bc, gB, gC, gD int32
	var co, gE, gF, gG, gH, gI, gJ, cp, gK, gL, gM, cq, gN, I, gO, x int32
	var gP, ax, gQ, gR, gS, bd, gT, be, gU, bf, cr, cs, ay, az, gV, J int32
	var gW, gX, gY, gZ, g0, K, g1, g2, g3, g4, g5, g6, aA, aB, aC, aD int32
	var L, ct, g7, g8, g9, ha, hb, hc, hd, bg, he, hf, cu, y, cv, hg int32
	var cw, bh, hh, cx, cy, hi, hj, bi, hk, bj, hl, cz, hm, cA, hn, cB int32
	var bk, ho, cC, cD, hp, hq, hr, hs, ht, hu, N, hv, hw, hx, cE, hy int32
	var cF, O, bl, aE, hz, cG, cH, bm, cI, z, hA, hB, p, hC, hD, aF int32
	var hE, hF, hG, hH, hI, hJ, hK, hL, aG, hM, hN, hO, hP, hQ, hR, hS int32
	var hT, cJ, hU, hV, cK, hW, cL, hX, hY, hZ, h0, h1, h2, h3, cM, h4 int32
	var h5, h6, h7, h8, cN, h9, aH, ia, ib, ic, V, id, cO, ie, ig, ih int32
	var bn, ii, W, ij, ik, il, im, in, io, ip, iq, aI, ir, is, it, iu int32
	var iv, iw, ix, bo, iy, cP, iz, iA, bp, iB, bq, iC, iD, cQ, cR, iE int32
	var iF, iG, iH, iI, cS, iJ, iK, iL, iM, iN, iO, iP, br, iQ, iR, cT int32
	var iS, cU, iT, X, iU, d, e, f, g, iV, iW, iX, iY, iZ, i0, i int32
	var i1, i2, i3 int32
	var i4, Y, i5, aJ, cV, i6 int64
	_, _ = fK, iC
	q = 0
	cW = m.G1
	if cW == 2 {
		goto v
	}
	A = l0
	j = l1
	P = l2
	Q = l3
	Y = l4
	bs = q
	bt = q
	bu = q
	bv = q
	bw = q
	bx = q
w:
	db = m.G1
	if db == 2 {
		goto x
	}
	c = q
y:
	di = m.G1
	if di == 0 {
		goto z
	}
	bA = bs
	k = bu
	r = bv
	Z = bx
A:
	B = bA
	C = bt
	n = bw
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto B
	}
	D = B
	aa = C
C:
	dl = m.G1
	if dl == 0 {
		goto D
	}
	s = aa
E:
	dm = m.G1
	if s != 0 {
		goto F
	}
	bB = 1
G:
	if bB != 0 {
		goto H
	}
	aL = D
I:
	dr = m.G1
	if dr == 0 {
		goto J
	}
	ab = aL
K:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
	aQ = ab
M:
	d1 = m.G1
	if d1 == 0 {
		u = aQ
		a3 = s
		goto e
	}
	aR = aQ
	aS = s
N:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	ah = aR
P:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(c == 2) != 0 {
		goto Q
	}
	b2 = ah
R:
	u = b2
	a3 = aS
e:
	eN = m.G1
	if eN == 0 {
		goto S
	}
	F = a3
T:
	eP = m.G1
	if eP == 0 {
		goto U
	}
	am = u
V:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(c == 3) != 0 {
		goto W
	}
	ao = am
X:
	fn = m.G1
	if fn == 0 {
		goto Y
	}
	v = ao
	w = F
Z:
	fq = m.G1
	if w != 0 {
		goto aa
	}
	b8 = 1
ab:
	if b8 != 0 {
		goto ac
	}
ad:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(c == 5) != 0 {
		goto ae
	}
	a7 = v
af:
	f1 = m.G1
	if f1 == 0 {
		B = a7
		C = w
		goto b
	}
	aq = a7
	cd = w
ag:
	f2 = m.G1
	if f2 == 0 {
		goto ah
	}
	cf = cd
	cg = n
ai:
	ar = aq
	G = cf
	o = cg
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = m.G1
	if f3 != 0 {
		goto aj
	}
	as = base.B2i32(A == 0)
ak:
	f4 = m.G1
	if f4 == 0 {
		goto al
	}
	at = as
am:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(c == 6) != 0 {
		goto an
	}
	H = at
ao:
	f9 = m.G1
	if f9 == 0 {
		goto ap
	}
	au = G
aq:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(c == 7) != 0 {
		goto ar
	}
	ba = H
as:
	gd = m.G1
	if gd == 0 {
		O = ba
		bl = au
		aE = o
		goto f
	}
	ci = ba
	cj = au
at:
	ge = m.G1
	if ge == 0 {
		goto au
	}
	U = ci
	av = cj
av:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(c == 8) != 0 {
		goto aw
	}
	I = av
ax:
	gO = m.G1
	if gO != 0 {
		goto ay
	}
	x = base.B2i32(I == 2)
az:
	gP = m.G1
	if gP == 0 {
		goto aA
	}
	ax = U
aB:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(c == 9) != 0 {
		goto aC
	}
	bd = ax
aD:
	gT = m.G1
	if gT == 0 {
		B = bd
		C = I
		n = x
		goto b
	}
	be = bd
aE:
	gU = m.G1
	if gU == 0 {
		goto aF
	}
	ay = be
	az = I
aG:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(c == 10) != 0 {
		goto aH
	}
	cF = ay
aI:
	O = cF
	bl = az
	aE = x
f:
	hz = m.G1
	if hz == 0 {
		goto aJ
	}
	cH = bl
aK:
	bm = O
	cI = cH
	z = aE
aL:
	hA = m.G1
	if hA == 0 {
		goto aM
	}
	p = cI
aN:
	hC = m.G1
	if hC == 0 {
		goto aO
	}
	aF = bm
aP:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(c == 11) != 0 {
		goto aQ
	}
	aH = aF
aR:
	ia = m.G1
	if ia == 0 {
		goto aS
	}
	V = aH
aT:
	id = m.G1
	if A != 0 {
		goto aU
	}
	cO = 1
aV:
	if cO != 0 {
		goto aW
	}
	W = V
aX:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(c == 13) != 0 {
		goto aY
	}
aZ:
	iP = m.G1
	if iP == 0 {
		ar = W
		G = p
		o = z
		goto d
	}
	br = W
a0:
	iQ = m.G1
	if iQ == 0 {
		goto a1
	}
	cT = br
a2:
	iS = m.G1
	if iS == 0 {
		goto a3
	}
a4:
	X = cT
c:
	iU = m.G1
	if iU == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 48
	c0 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i4 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	da = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = c1
	j = da
	P = c2
	Q = c3
	Y = i4
	bs = c4
	bt = c5
	bu = c6
	bv = c7
	bw = c8
	bx = c9
	goto w
a:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = g
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = Z
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 48
	m.StepsLeft = b
	return 0
x:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	c = dh
	goto y
z:
	by = m.G0
	bz = by - 4112
	m.G0 = bz
	bA = by
	k = bz
	r = j - -64
	Z = j + 32
	goto A
B:
	dk = *(*int32)(unsafe.Add(a, uint32(Z)))
	D = dk
	aa = base.B2i32(0 <= Y)
	goto C
D:
	if aa != 0 {
		aR = D
		aS = aa
		goto N
	}
	s = base.B2i32(A == 0)
	goto E
F:
	bB = dm
	goto G
H:
	dn = m.G1
	bC = 0
	if base.B2i32(dn == bC)|base.B2i32(c == bC) != 0 {
		goto a6
	}
	aK = D
a7:
	dq = m.G1
	if dq == 0 {
		u = aK
		a3 = s
		goto e
	}
	aL = aK
	goto I
a6:
	m.StepsLeft = b - 1
	do = Fn6222(m, D, P, Q)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		d = D
		e = s
		f = n
		g = 0
		goto a
	}
	aK = do
	goto a7
J:
	ds = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	ab = ds
	goto K
L:
	bD = 0
	du = m.G1
	if du == 2 {
		goto a8
	}
	aM = ab
	aN = P
	aO = Q
	bE = bD
a9:
	dD = m.G1
	if dD == 2 {
		goto ba
	}
	bF = bD
bb:
	dK = m.G1
	if dK == 0 {
		goto bc
	}
	aP = aN
	ad = aO
	ae = bE
bd:
	dM = m.G1
	bG = 0
	if base.B2i32(dM == bG)|base.B2i32(bF == bG) != 0 {
		goto be
	}
	af = ad
bf:
	dP = m.G1
	if dP == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bL = 1
	d0 = m.G1
	if d0 == bL {
		d = ab
		e = s
		f = n
		g = bL
		goto a
	}
	aQ = bK
	goto M
a8:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	dA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aM = dz
	aN = dA
	aO = dB
	bE = dC
	goto a9
bh:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bK = 0
	goto g
ba:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bF = dJ
	goto bb
bc:
	dL = m.G0
	E = dL - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aN
	aP = E + 8
	ad = E + 4
	ae = E
	goto bd
be:
	bH = 1
	m.StepsLeft = b - 1
	dN = Fn12401(m, aM, aP, bH, ad)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bH {
		goto bh
	}
	af = dN
	goto bf
bg:
	if af != 0 {
		goto bi
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bJ = dQ
bj:
	m.G0 = ae + 16
	bK = bJ
	goto g
bi:
	if af == 76 {
		goto bk
	}
	bI = af
bl:
	*(*int32)(unsafe.Add(a, _consts[17])) = bI
	bJ = -1
	goto bj
bk:
	bI = 8
	goto bl
O:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	ah = d3
	goto P
Q:
	aT = 0
	d5 = m.G1
	if d5 == 2 {
		goto bm
	}
	t = ah
	aU = P
	aV = Q
	aJ = Y
	bM = aT
bn:
	ee = m.G1
	if ee == 2 {
		goto bo
	}
	aW = aT
bp:
	el = m.G1
	if el == 0 {
		goto bq
	}
	l = bM
	bO = aT
br:
	en = m.G1
	if en == 0 {
		goto bs
	}
	ai = aU
	aj = aV
bt:
	eo = m.G1
	bP = 0
	if base.B2i32(eo == bP)|base.B2i32(aW == bP) != 0 {
		goto bu
	}
	S = aj
bv:
	er = m.G1
	if er != 0 {
		goto bw
	}
	aX = base.B2i32(S == 0)
bx:
	es = m.G1
	if es == 0 {
		goto by
	}
	aY = aX
bz:
	et = m.G1
	if et == 0 {
		goto bA
	}
	aZ = aY
	ak = S
bB:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(aW == 1) != 0 {
		goto bC
	}
	al = t
bD:
	ex = m.G1
	if ex == 0 {
		goto bE
	}
	bU = al
	bV = ak
bF:
	a0 = bU
	a1 = bV
h:
	ez = m.G1
	if ez == 0 {
		goto bG
	}
	bW = a0
bH:
	eA = m.G1
	if eA != 0 {
		goto bI
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)+36))
	bX = eB
bJ:
	a2 = bX
i:
	eC = m.G1
	if eC == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eM = m.G1
	if eM == 1 {
		d = ah
		e = aS
		f = n
		g = 2
		goto a
	}
	b2 = b1
	goto R
bm:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 24
	d9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(R)))
	eb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(R)+8))
	i5 = *(*int64)(unsafe.Add(a, uint32(R)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(R)+20))
	t = ea
	aU = eb
	aV = ec
	aJ = i5
	bM = ed
	goto bn
k:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = b0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(T))) = t
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = l
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
	b1 = 0
	goto j
bo:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aW = ek
	goto bp
bq:
	em = m.G0
	bN = em - 48
	m.G0 = bN
	l = bN
	bO = base.B2i32(0 <= aJ)
	goto br
bs:
	if bO != 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+44)) = aV
		*(*int32)(unsafe.Add(a, uint32(l)+40)) = aU
		ai = l + 40
		aj = l + 36
		goto bt
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	a2 = -1
	goto i
bu:
	bQ = 1
	m.StepsLeft = b - 1
	ep = Fn12397(m, t, ai, bQ, aJ, aj)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == bQ {
		bY = ai
		bZ = aj
		b0 = 0
		goto k
	}
	S = ep
	goto bv
bw:
	aX = ai
	goto bx
by:
	if aX != 0 {
		bW = t
		goto bH
	}
	aY = base.B2i32(S != 76)
	goto bz
bA:
	if aY != 0 {
		a0 = t
		a1 = S
		goto h
	}
	aZ = l + 8
	ak = 76
	goto bB
bC:
	m.StepsLeft = b - 1
	ev = Fn12393(m, t, aZ)
	a = m.M
	b = m.StepsLeft
	bR = 1
	ew = m.G1
	if ew == bR {
		bY = aZ
		bZ = ak
		b0 = bR
		goto k
	}
	al = ev
	goto bD
bE:
	if al != 0 {
		a0 = al
		a1 = ak
		goto h
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	bS = ey & 2
	if bS != 0 {
		goto bL
	}
	bT = 8
bM:
	bU = bS
	bV = bT
	goto bF
bL:
	bT = 70
	goto bM
bG:
	*(*int32)(unsafe.Add(a, _consts[17])) = a1
	a2 = -1
	goto i
bI:
	bX = bW
	goto bJ
bK:
	m.G0 = l + 48
	b1 = a2
	goto j
S:
	if u == 0 {
		goto bN
	}
	if 0 <= u {
		X = u
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, _consts[17]))
	F = base.B2i32(eO != 27)
	goto T
bN:
	X = 0
	goto c
U:
	if F != 0 {
		aq = u
		cd = F
		goto ag
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	am = eQ
	goto V
W:
	eS = m.G1
	if eS == 2 {
		goto bO
	}
	an = am
bP:
	eZ = m.G1
	e0 = m.G1
	if e0 == 2 {
		goto bQ
	}
	b3 = 0
bR:
	if base.B2i32(eZ == 0)|base.B2i32(b3 == 0) != 0 {
		goto bS
	}
	b4 = an
bT:
	e9 = m.G1
	if e9 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fm = m.G1
	if fm == 1 {
		d = am
		e = F
		f = n
		g = 3
		goto a
	}
	ao = b7
	goto X
bO:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	an = eY
	goto bP
bV:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	b6 = 4
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + b6
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = an
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + b6
	b7 = 0
	goto l
bQ:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	b3 = e6
	goto bR
bS:
	m.StepsLeft = b - 1
	e7 = Fn5024(m, an, 27869648)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bV
	}
	b4 = e7
	goto bT
bU:
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+24)))
	fa = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	fb = *(*int32)(unsafe.Add(a, uint32(b5+20)))
	b7 = base.B2i32(fa&(fb^-1)&10 != 0)
	goto l
Y:
	fo = base.B2i32(ao == 0)
	if ao == 0 {
		B = fo
		C = F
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(r)))
	v = fp
	w = base.B2i32(A == 0)
	goto Z
aa:
	b8 = fq
	goto ab
ac:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 4) != 0 {
		goto bW
	}
bX:
	fX = m.G1
	if fX == 0 {
		B = v
		C = w
		goto b
	}
	goto ad
bW:
	fs = m.G1
	if fs == 2 {
		goto bY
	}
	ap = v
bZ:
	fz = m.G1
	if fz == 2 {
		goto b0
	}
	a4 = 0
b1:
	fG = m.G1
	b9 = 0
	if base.B2i32(fG == b9)|base.B2i32(a4 == b9) != 0 {
		goto b2
	}
	a5 = ap
b3:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(a4 == 1) != 0 {
		goto b4
	}
m:
	fW = m.G1
	if fW == 1 {
		d = v
		e = w
		f = n
		g = 4
		goto a
	}
	goto bX
bY:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	ap = fy
	goto bZ
n:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = cb
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + cc
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = ca
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + cc
	goto m
b0:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	a4 = fF
	goto b1
b2:
	m.StepsLeft = b - 1
	fH = Fn5024(m, ap, 27869648)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		ca = ap
		cb = 0
		goto n
	}
	a5 = fH
	goto b3
b4:
	a6 = 1
	m.StepsLeft = b - 1
	fK = Fn9968(m, a5, a6)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == a6 {
		ca = a5
		cb = a6
		goto n
	}
	goto m
ae:
	m.StepsLeft = b - 1
	fZ = Fn10103(m, 3251, v)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		d = v
		e = w
		f = n
		g = 5
		goto a
	}
	a7 = fZ
	goto af
ah:
	a8 = *(*int32)(unsafe.Add(a, _consts[17]))
	ce = base.B2i32(a8 == 6)
	if ce != 0 {
		cf = a8
		cg = ce
		goto ai
	}
	if a8 != 52 {
		cT = aq
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(j+60))) = 25293172
	X = aq
	goto c
aj:
	as = ar
	goto ak
al:
	if as != 0 {
		ci = as
		cj = G
		goto at
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(j)))
	at = f5
	goto am
an:
	m.StepsLeft = b - 1
	f7 = Fn6208(m, at, 3, 2)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		d = at
		e = G
		f = o
		g = 6
		goto a
	}
	H = f7
	goto ao
ap:
	ch = 0
	a9 = base.B2i32(H&1 == ch)
	if a9 != ch {
		au = a9
		goto aq
	}
	O = H >> 1
	bl = a9
	aE = o
	goto f
ar:
	m.StepsLeft = b - 1
	gb = Fn7346(m, H)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		d = H
		e = au
		f = o
		g = 7
		goto a
	}
	ba = gb
	goto as
au:
	gf = *(*int32)(unsafe.Add(a, uint32(r)))
	gg = *(*int32)(unsafe.Add(a, uint32(Z)))
	U = gg
	av = gf
	goto av
aw:
	ck = 0
	gi = m.G1
	if gi == 2 {
		goto b5
	}
	aw = av
	cm = ck
b6:
	gq = m.G1
	if gq != 0 {
		goto b7
	}
	bb = 2
b8:
	gr = m.G1
	gs = m.G1
	if gs == 2 {
		goto b9
	}
	cn = ck
ca:
	if base.B2i32(gr == 0)|base.B2i32(cn == 0) != 0 {
		goto cb
	}
	bc = aw
cc:
	gB = m.G1
	if gB == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gN = m.G1
	if gN == 1 {
		d = U
		e = av
		f = o
		g = 8
		goto a
	}
	I = cq
	goto ax
ce:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = 0
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aw
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = bb
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 8
	cq = 0
	goto o
b5:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 8
	gm = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(cl)))
	gp = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aw = gn
	cm = gp
	goto b6
b7:
	bb = cm
	goto b8
b9:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cn = gy
	goto ca
cb:
	m.StepsLeft = b - 1
	gz = Fn5024(m, aw, 27869648)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto ce
	}
	bc = gz
	goto cc
cd:
	gC = *(*int32)(unsafe.Add(a, uint32(bc+248)))
	if gC != 0 {
		goto cf
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bc+244)))
	co = gD
cg:
	cq = co
	goto o
cf:
	co = bb
	goto cg
ay:
	x = o
	goto az
aA:
	if x != 0 {
		be = U
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	ax = k + 12
	goto aB
aC:
	m.StepsLeft = b - 1
	gR = Fn10103(m, 3248, ax)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		d = ax
		e = I
		f = x
		g = 9
		goto a
	}
	bd = gR
	goto aD
aF:
	bf = *(*int32)(unsafe.Add(a, uint32(be+8)))
	cr = base.B2i32(bf != -1)
	if cr != 0 {
		cs = 1
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = cs
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = bf
		ay = bf + cs
		az = k + 12
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 8
	bm = -1
	cI = cr
	z = x
	goto aL
aH:
	J = 0
	gW = m.G1
	if gW == 2 {
		goto ch
	}
	aA = ay
	aB = az
	aC = J
	aD = J
	L = J
	ct = J
ci:
	g7 = m.G1
	if g7 == 2 {
		goto cj
	}
	bg = J
ck:
	he = m.G1
	if he == 0 {
		goto cl
	}
	y = ct
	cv = J
cm:
	hg = m.G1
	if hg == 0 {
		goto cn
	}
	bh = L
co:
	hh = m.G1
	cx = 0
	if base.B2i32(hh == cx)|base.B2i32(bg == cx) != 0 {
		goto cp
	}
	bi = bh
cq:
	hk = m.G1
	if hk == 0 {
		bk = bi
		goto p
	}
	bj = bi
cr:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(bg == 1) != 0 {
		goto cs
	}
	cB = bj
ct:
	bk = cB
p:
	ho = m.G1
	if ho == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hy = m.G1
	if hy == 1 {
		d = ay
		e = az
		f = x
		g = 10
		goto a
	}
	cF = cE
	goto aI
ch:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 24
	g0 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(K)))
	g2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	aA = g1
	aB = g2
	aC = g3
	aD = g4
	L = g5
	ct = g6
	goto ci
r:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = cD
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aA
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cC
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = y
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 24
	cE = 0
	goto q
cj:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	bg = hd
	goto ck
cl:
	hf = m.G0
	cu = hf - 16
	m.G0 = cu
	y = cu
	cv = base.B2i32(L == 0)
	goto cm
cn:
	if cv != 0 {
		bj = L
		goto cr
	}
	cV = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if !(1000000 <= uint64(cV)) {
		*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
		i6 = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(y))) = i6
		cw = base.I32_wrap_i64(cV) * 1000
		*(*int32)(unsafe.Add(a, uint32(y)+8)) = cw
		bh = cw
		goto co
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	bk = -1
	goto p
cp:
	cy = 0
	m.StepsLeft = b - 1
	hi = Fn12363(m, aA, aB, aC, aD, y, cy)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		cC = bh
		cD = cy
		goto r
	}
	bi = hi
	goto cq
cs:
	cz = 0
	m.StepsLeft = b - 1
	hm = Fn12363(m, aA, aB, aC, aD, cz, cz)
	a = m.M
	b = m.StepsLeft
	cA = 1
	hn = m.G1
	if hn == cA {
		cC = bj
		cD = cA
		goto r
	}
	cB = hm
	goto ct
cu:
	m.G0 = y + 16
	cE = bk
	goto q
aJ:
	cG = base.B2i32(0 <= O)
	if 0 <= O {
		B = O
		C = cG
		n = aE
		goto b
	}
	cH = cG
	goto aK
aM:
	hB = *(*int32)(unsafe.Add(a, _consts[17]))
	p = base.B2i32(hB != 27)
	goto aN
aO:
	if p != 0 {
		br = bm
		goto a0
	}
	hD = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = hD
	goto aP
aQ:
	hF = m.G1
	if hF == 2 {
		goto cv
	}
	aG = aF
cw:
	hM = m.G1
	hN = m.G1
	if hN == 2 {
		goto cx
	}
	cJ = 0
cy:
	if base.B2i32(hM == 0)|base.B2i32(cJ == 0) != 0 {
		goto cz
	}
	cK = aG
cA:
	hW = m.G1
	if hW == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h9 = m.G1
	if h9 == 1 {
		d = aF
		e = p
		f = z
		g = 11
		goto a
	}
	aH = cN
	goto aR
cv:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	aG = hL
	goto cw
cC:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = 0
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + cM
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = aG
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + cM
	cN = 0
	goto s
cx:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	cJ = hT
	goto cy
cz:
	m.StepsLeft = b - 1
	hU = Fn5024(m, aG, 27869648)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		goto cC
	}
	cK = hU
	goto cA
cB:
	cL = *(*int32)(unsafe.Add(a, uint32(cK+24)))
	hX = *(*int32)(unsafe.Add(a, uint32(cL+16)))
	hY = *(*int32)(unsafe.Add(a, uint32(cL+20)))
	cN = base.B2i32(hX&(hY^-1)&10 != 0)
	goto s
aS:
	ib = base.B2i32(aH == 0)
	if aH == 0 {
		ar = ib
		G = p
		o = z
		goto d
	}
	ic = *(*int32)(unsafe.Add(a, uint32(r)))
	V = ic
	goto aT
aU:
	cO = id
	goto aV
aW:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(c == 12) != 0 {
		goto cD
	}
	bn = V
cE:
	ii = m.G1
	if ii == 0 {
		ar = bn
		G = p
		o = z
		goto d
	}
	W = bn
	goto aX
cD:
	m.StepsLeft = b - 1
	ig = Fn10103(m, 3251, V)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		d = V
		e = p
		f = z
		g = 12
		goto a
	}
	bn = ig
	goto cE
aY:
	ik = m.G1
	if ik == 2 {
		goto cF
	}
	aI = W
cG:
	ir = m.G1
	if ir == 2 {
		goto cH
	}
	bo = 0
cI:
	iy = m.G1
	cP = 0
	if base.B2i32(iy == cP)|base.B2i32(bo == cP) != 0 {
		goto cJ
	}
	bp = aI
cK:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(bo == 1) != 0 {
		goto cL
	}
t:
	iO = m.G1
	if iO == 1 {
		d = W
		e = p
		f = z
		g = 13
		goto a
	}
	goto aZ
cF:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	aI = iq
	goto cG
u:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = cR
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	cS = 4
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + cS
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = cQ
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + cS
	goto t
cH:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	bo = ix
	goto cI
cJ:
	m.StepsLeft = b - 1
	iz = Fn5024(m, aI, 27869648)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		cQ = aI
		cR = 0
		goto u
	}
	bp = iz
	goto cK
cL:
	bq = 1
	m.StepsLeft = b - 1
	iC = Fn9968(m, bp, bq)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == bq {
		cQ = bp
		cR = bq
		goto u
	}
	goto t
a1:
	*(*int32)(unsafe.Add(a, uint32(j+56))) = 25186220
	iR = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = iR
	X = br
	goto c
a3:
	if Y < 0 {
		goto cM
	}
	cU = 25293172
cN:
	*(*int32)(unsafe.Add(a, uint32(j+56))) = cU
	iT = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = iT
	goto a4
cM:
	cU = 25293690
	goto cN
a5:
	m.G0 = k + 4112
	m.StepsLeft = b
	return X
}
func Fn6708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cg, ch, ci, cj, ck, v, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var c, u, d, i, bl, ar, bm, as, at, cu, cv, cw, cx, cy, cz, cA int32
	var g, cB, cC, bn, O, e, cD, bo, bp, bq, cE, br, cF, bs, bt, bu int32
	var P, au, C, f, cG, bv, Q, cH, cI, cJ, cK, cL, D, cM, cN, cO int32
	var cP, cQ, av, aw, R, bw, bx, cR, cS, cT, cU, cV, cW, cX, by, cY int32
	var cZ, ax, bz, c0, c1, c2, ay, az, c3, bA, c4, c5, bB, c6, c7, c8 int32
	var c9, da, db, dc, E, dd, de, df, bC, dg, w, dh, bD, di, dj, bE int32
	var S, dk, aA, aB, dl, bF, dm, T, dn, bG, U, h, do, V, dp, dq int32
	var dr, ds, dt, F, du, dv, dw, dx, dy, aC, aD, W, bH, bI, dz, dA int32
	var dB, dC, dD, dE, dF, bJ, dG, dH, aE, bK, dI, dJ, dK, aF, aG, dL int32
	var bL, dM, dN, bM, dO, dP, dQ, dR, dS, dT, dU, G, dV, dW, dX, bN int32
	var dY, t, dZ, bO, d0, d1, bP, X, d2, aH, aI, d3, d4, H, d5, bQ int32
	var d6, bR, bS, aJ, B, aK, I, bT, aL, bU, bV, Y, Z, bW, bX, d7 int32
	var bY, aM, y, aN, z, aO, d8, J, d9, bZ, aP, aQ, b0, ea, aR, aS int32
	var aT, aU, eb, ec, aa, ed, ee, ef, b1, aV, aW, aX, aY, aZ, eg, eh int32
	var ab, ei, ej, ek, b2, a0, a1, a2, a3, a4, el, em, ac, en, eo, ep int32
	var a5, ad, K, L, N, ae, af, eq, er, ag, ah, es, et, eu, b3, b4 int32
	var a6, ai, a7, a8, a9, ev, ew, aj, ak, ex, ey, ez, b5, b6, ba, al int32
	var bb, bc, bd, eA, eB, am, an, eC, eD, eE, b7, b8, ao, be, bf, bg int32
	var bh, bi, eF, eG, ap, aq, eH, eI, eJ, b9, ca, bj, cb, cc, cd, ce int32
	var cf, eK, eL, bk, eM, eN, eO, j, k, l, n, o, p, q, r, s int32
	var eP, eQ, eR, eS, eT, eU, x, eV, eW, eX int32
	A = 0
	cg = m.G1
	if cg == 2 {
		goto h
	}
	c = l0
	u = l1
	d = l2
	i = l3
	bl = A
	ar = A
	bm = A
	as = A
	at = A
i:
	cu = m.G1
	if cu == 2 {
		goto j
	}
	g = A
k:
	cB = m.G1
	if cB == 0 {
		goto l
	}
	O = bl
	e = bm
m:
	cD = m.G1
	if cD == 0 {
		goto n
	}
	P = O
	au = ar
	C = as
	f = at
o:
	cG = m.G1
	bv = 0
	if base.B2i32(cG == bv)|base.B2i32(g == bv) != 0 {
		goto p
	}
	w = P
q:
	dh = m.G1
	if dh == 0 {
		goto r
	}
	S = au
s:
	dk = m.G1
	if dk == 0 {
		goto t
	}
	aB = S
u:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	T = aB
c:
	dn = m.G1
	if dn == 0 {
		goto x
	}
	U = w
	h = C
y:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	t = U
A:
	dZ = m.G1
	if dZ == 0 {
		goto B
	}
	X = T
C:
	d2 = m.G1
	if d2 == 0 {
		goto D
	}
	aI = X
E:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	H = aI
d:
	d5 = m.G1
	if d5 == 0 {
		goto H
	}
	aR = t
	aS = H
	aT = h
	aU = f
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	aa = c
K:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	ef = m.G1
	if ef == 0 {
		goto N
	}
	b1 = aa
	aV = u
	aW = aR
	aX = aS
	aY = aT
	aZ = aU
O:
	eg = m.G1
	if eg == 0 {
		goto P
	}
	ab = b1
Q:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	ek = m.G1
	if ek == 0 {
		goto T
	}
	b2 = ab
	a0 = aV
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = aZ
U:
	el = m.G1
	if el == 0 {
		goto V
	}
	ac = b2
W:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	ep = m.G1
	if ep == 0 {
		goto Z
	}
	a5 = ac
	ad = a0
	K = i
	L = a1
	N = a2
	ae = a3
	af = a4
e:
	eq = m.G1
	if eq == 0 {
		goto aa
	}
	ag = a5
	ah = ad
ab:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
ad:
	eu = m.G1
	if eu == 0 {
		goto ae
	}
	b3 = ag
	b4 = ah
	a6 = K
	ai = L
	a7 = N
	a8 = ae
	a9 = af
af:
	ev = m.G1
	if ev == 0 {
		goto ag
	}
	aj = b3
	ak = b4
ah:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(g == 8) != 0 {
		goto ai
	}
aj:
	ez = m.G1
	if ez == 0 {
		goto ak
	}
	b5 = aj
	b6 = ak
	ba = a6
	al = ai
	bb = a7
	bc = a8
	bd = a9
al:
	eA = m.G1
	if eA == 0 {
		goto am
	}
	am = b5
	an = b6
an:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
ap:
	eE = m.G1
	if eE == 0 {
		goto aq
	}
	b7 = am
	b8 = an
	ao = d
	be = ba
	bf = al
	bg = bb
	bh = bc
	bi = bd
ar:
	eF = m.G1
	if eF == 0 {
		goto as
	}
	ap = b7
	aq = b8
at:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(g == 10) != 0 {
		goto au
	}
av:
	eJ = m.G1
	if eJ == 0 {
		goto aw
	}
	b9 = ap
	ca = aq
	bj = ao
	cb = be
	cc = bf
	cd = bg
	ce = bh
	cf = bi
ax:
	eK = m.G1
	if eK == 0 {
		goto ay
	}
	bk = b9
az:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 11) != 0 {
		goto aA
	}
aB:
	eO = m.G1
	if eO == 0 {
		goto aC
	}
	m.StepsLeft = b
	return
h:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 36
	ck = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	cm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	co = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = cl
	u = ct
	d = cm
	i = cn
	bl = co
	ar = cp
	bm = cq
	as = cr
	at = cs
	goto i
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = s
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = r
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 36
	m.StepsLeft = b
	return
j:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	g = cA
	goto k
l:
	cC = m.G0
	bn = cC - 80
	m.G0 = bn
	O = base.B2i32(uint32(i) <= 47)
	e = bn
	goto m
n:
	if O != 0 {
		aR = O
		aS = ar
		aT = as
		aU = at
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	bo = c + 8
	*(*int32)(unsafe.Add(a, uint32(bo))) = d
	bp = 32
	*(*int32)(unsafe.Add(a, uint32(c+bp))) = u
	bq = 12
	cE = *(*int32)(unsafe.Add(a, uint32(d+bq)))
	*(*int32)(unsafe.Add(a, uint32(c+bq))) = cE
	br = 24
	cF = *(*int32)(unsafe.Add(a, uint32(d+bp)))
	*(*int32)(unsafe.Add(a, uint32(c+br))) = cF
	bs = 20
	bt = *(*int32)(unsafe.Add(a, uint32(d+br)))
	*(*int32)(unsafe.Add(a, uint32(c+bs))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d+bs)))
	P = bu<<2 + 4
	au = bt
	C = bu
	f = bo
	goto o
p:
	Q = 0
	cH = m.G1
	if cH == 2 {
		goto aD
	}
	av = Q
	aw = P
	R = 27750592
	bw = Q
	bx = Q
aE:
	cR = m.G1
	if cR == 2 {
		goto aF
	}
	by = Q
aG:
	cY = m.G1
	if cY == 0 {
		goto aH
	}
	ay = bw
	az = bx
aI:
	c3 = m.G1
	bA = 0
	if base.B2i32(c3 == bA)|base.B2i32(by == bA) != 0 {
		goto aJ
	}
	bB = R
aK:
	c6 = m.G1
	if c6 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dg = m.G1
	if dg == 1 {
		j = c
		k = u
		l = d
		n = i
		o = P
		p = au
		q = C
		r = f
		s = 0
		goto a
	}
	w = bC
	goto q
aD:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 20
	cL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(D)))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	av = cM
	aw = cN
	R = cO
	bw = cQ
	bx = cP
	goto aE
aM:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ay
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	bC = 0
	goto f
aF:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	by = cX
	goto aG
aH:
	cZ = m.G0
	ax = cZ - 16
	m.G0 = ax
	m.StepsLeft = b - 1
	bz = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bz
	c0 = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+12)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+328)))
	ay = c2
	az = ax
	goto aI
aJ:
	m.StepsLeft = b - 1
	c4 = Fn5553(m, ay, av, aw, R)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aM
	}
	bB = c4
	goto aK
aL:
	m.G0 = az + 16
	bC = bB
	goto f
r:
	bD = w + 20
	di = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if di&1 != 0 {
		goto aN
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = dj
aO:
	*(*int32)(unsafe.Add(a, uint32(bE))) = C
	*(*int32)(unsafe.Add(a, uint32(c+4))) = w
	S = base.B2i32(w == 0)
	goto s
aN:
	bE = bD
	goto aO
t:
	if S != 0 {
		T = S
		goto c
	}
	aA = w & 3
	if aA != 0 {
		T = aA
		goto c
	}
	aB = aA
	goto u
v:
	m.StepsLeft = b - 1
	Fn5546(m, u, w)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dm = m.G1
	if dm == bF {
		j = c
		k = u
		l = d
		n = i
		o = w
		p = aB
		q = C
		r = f
		s = bF
		goto a
	}
	goto w
x:
	bG = *(*int32)(unsafe.Add(a, uint32(c+20)))
	U = bG<<2 + 4
	h = bG
	goto y
z:
	V = 0
	dp = m.G1
	if dp == 2 {
		goto aP
	}
	aC = V
	aD = U
	W = 27750592
	bH = V
	bI = V
aQ:
	dz = m.G1
	if dz == 2 {
		goto aR
	}
	bJ = V
aS:
	dG = m.G1
	if dG == 0 {
		goto aT
	}
	aF = bH
	aG = bI
aU:
	dL = m.G1
	bL = 0
	if base.B2i32(dL == bL)|base.B2i32(bJ == bL) != 0 {
		goto aV
	}
	bM = W
aW:
	dO = m.G1
	if dO == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dY = m.G1
	if dY == 1 {
		j = c
		k = u
		l = d
		n = i
		o = U
		p = T
		q = h
		r = f
		s = 2
		goto a
	}
	t = bN
	goto A
aP:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aC = du
	aD = dv
	W = dw
	bH = dy
	bI = dx
	goto aQ
aY:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aF
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	bN = 0
	goto g
aR:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bJ = dF
	goto aS
aT:
	dH = m.G0
	aE = dH - 16
	m.G0 = aE
	m.StepsLeft = b - 1
	bK = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bK
	dI = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+328)))
	aF = dK
	aG = aE
	goto aU
aV:
	m.StepsLeft = b - 1
	dM = Fn5553(m, aF, aC, aD, W)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aY
	}
	bM = dM
	goto aW
aX:
	m.G0 = aG + 16
	bN = bM
	goto g
B:
	bO = t + 20
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if d0&1 != 0 {
		goto aZ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = d1
a0:
	*(*int32)(unsafe.Add(a, uint32(bP))) = h
	*(*int32)(unsafe.Add(a, uint32(c+16))) = t
	X = base.B2i32(t == 0)
	goto C
aZ:
	bP = bO
	goto a0
D:
	if X != 0 {
		H = X
		goto d
	}
	aH = t & 3
	if aH != 0 {
		H = aH
		goto d
	}
	aI = aH
	goto E
F:
	m.StepsLeft = b - 1
	Fn5546(m, u, t)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = c
		k = u
		l = d
		n = i
		o = t
		p = aI
		q = h
		r = f
		s = 3
		goto a
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = f
	*(*int32)(unsafe.Add(a, uint32(c+36))) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	d6 = base.B2i32(uint32(i) < uint32(bQ))
	if uint32(i) < uint32(bQ) {
		b1 = c
		aV = d6
		aW = t
		aX = H
		aY = h
		aZ = f
		goto O
	}
	bR = 25327482
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bS == 0 {
		goto a1
	}
	aJ = d + 1
	B = bR
	aK = 3
	I = bS
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if I != bT {
		Y = B
		Z = I
		goto b
	}
	if bT == 0 {
		Y = B
		Z = I
		goto b
	}
	if aK == 0 {
		Y = B
		Z = I
		goto b
	}
	aL = 1
	bU = B + aL
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bV != 0 {
		aJ = aJ + aL
		B = bU
		aK = aK - aL
		I = bV
		goto a2
	}
	Y = bU
	Z = 0
b:
	bW = Y
	bX = Z
a3:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bY = bX - d7
	if bY != 0 {
		b2 = c
		a0 = bY
		a1 = t
		a2 = H
		a3 = h
		a4 = f
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[56]))
	if aN != z {
		a5 = c
		ad = aN
		K = y
		L = aM
		N = z
		ae = h
		af = f
		goto e
	}
	if y != aM {
		a5 = c
		ad = aN
		K = y
		L = aM
		N = z
		ae = h
		af = f
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+44))))
	d8 = base.B2i32(aO != 108)
	if aO != 108 {
		b3 = c
		b4 = d8
		a6 = y
		ai = aO
		a7 = z
		a8 = h
		a9 = f
		goto af
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+45))))
	d9 = base.B2i32(J != 4)
	if J != 4 {
		b5 = c
		b6 = d9
		ba = y
		al = J
		bb = z
		bc = h
		bd = f
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aP = bZ & 3
	if aP != 0 {
		b7 = c
		b8 = aP
		ao = bZ
		be = y
		bf = J
		bg = z
		bh = h
		bi = f
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ea = base.B2i32(uint32(b0) <= uint32(aQ))
	if uint32(b0) <= uint32(aQ) {
		b9 = ea
		ca = aP
		bj = aQ
		cb = y
		cc = J
		cd = z
		ce = h
		cf = f
		goto ax
	}
	m.G0 = e + 80
	m.StepsLeft = b
	return
a1:
	bW = bR
	bX = 0
	goto a3
J:
	ec = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = ec
	goto K
L:
	m.StepsLeft = b - 1
	Fn4979(m, aa, 25187709, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = aa
		k = u
		l = d
		n = i
		o = aR
		p = aS
		q = aT
		r = aU
		s = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eh = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = eh
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, ab, 25187709, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		j = ab
		k = aV
		l = d
		n = i
		o = aW
		p = aX
		q = aY
		r = aZ
		s = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	em = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = em
	goto W
X:
	m.StepsLeft = b - 1
	Fn4979(m, ac, 25187687, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		j = ac
		k = a0
		l = d
		n = i
		o = a1
		p = a2
		q = a3
		r = a4
		s = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = K
	er = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = er
	ah = e - -64
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4979(m, ag, 25349647, ah)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		j = ag
		k = ah
		l = d
		n = K
		o = L
		p = N
		q = ae
		r = af
		s = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ai
	ew = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = ew
	ak = e + 48
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4979(m, aj, 25299028, ak)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		j = aj
		k = ak
		l = d
		n = a6
		o = ai
		p = a7
		q = a8
		r = a9
		s = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al
	eB = *(*int32)(unsafe.Add(a, _consts[3]))
	am = eB
	an = e + 32
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4979(m, am, 25296241, an)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		j = am
		k = an
		l = d
		n = ba
		o = al
		p = bb
		q = bc
		r = bd
		s = 9
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ao
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = eG
	aq = e + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn4979(m, ap, 25173506, aq)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = ap
		k = aq
		l = ao
		n = be
		o = bf
		p = bg
		q = bh
		r = bi
		s = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = eL
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4979(m, bk, 25173565, e)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		j = bk
		k = ca
		l = bj
		n = cb
		o = cc
		p = cd
		q = ce
		r = cf
		s = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dk, dl, dm, dn, do, d, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, c, X, L, bM, bd, av, aw int32
	var ax, C, bN, G, H, I, J, V, z, A, B, dH, dI, dJ, dK, dL int32
	var dM, dN, g, dO, bO, bP, be, ay, dP, bQ, bR, dQ, dR, dS, dT, dU int32
	var bS, dV, dW, az, bT, dX, bf, dY, dZ, d0, d1, d2, d3, d4, d5, bU int32
	var d6, d7, bg, d8, bV, d9, ea, bh, eb, ec, ed, ee, ef, eg, bW, eh int32
	var ei, ej, bX, ek, aA, el, aB, em, bY, en, eo, ep, eq, er, es, et int32
	var ag, eu, ev, ew, ex, ey, ez, eA, bZ, eB, eC, eD, b0, b1, bi, eE int32
	var b2, bj, eF, eG, b3, eH, eI, eJ, eK, eL, eM, b4, eN, eO, eP, eQ int32
	var eR, b5, b6, eS, Y, eT, b7, aC, eU, eV, eW, b8, eX, eY, eZ, e0 int32
	var ah, e1, b9, Z, aa, e2, ca, cb, bk, cc, cd, aD, e3, ce, e4, e5 int32
	var e6, e7, e8, aE, N, D, O, P, e9, cf, fa, fb, fc, fd, fe, ai int32
	var ff, fg, fh, fi, fj, bl, bm, bn, bo, bp, fk, fl, fm, fn, fo, fp int32
	var fq, bq, fr, cg, fs, ft, aF, fu, ch, fv, fw, ci, cj, fx, fy, fz int32
	var fA, fB, fC, aj, fD, fE, fF, ck, fG, ak, fH, fI, fJ, fK, aG, fL int32
	var fM, fN, E, fO, fP, al, fQ, cl, fR, fS, fT, br, fU, ab, fV, fW int32
	var aH, fX, aI, fY, fZ, f0, f1, f2, am, f3, f4, f5, f6, f7, W, an int32
	var cm, cn, co, f8, f9, ga, gb, gc, gd, ge, aJ, gf, gg, cp, cq, ao int32
	var aK, ap, gh, cr, gi, cs, gj, gk, aL, gl, gm, gn, aM, bs, gp, ac int32
	var gq, gr, ct, gs, bt, gt, cu, gu, gv, gw, cv, gx, bu, gy, cw, aN int32
	var gz, bv, bw, bx, gA, gB, gC, gD, gE, gF, aq, gG, gH, gI, cx, gJ int32
	var by, gK, bz, gL, gM, aO, gN, gO, gP, gQ, gR, gS, cy, gT, gU, aP int32
	var bA, gV, gW, gX, gY, gZ, g0, g1, g2, cz, cA, bB, g3, g4, cB, g5 int32
	var g6, g7, g8, g9, ha, hb, cC, hc, hd, he, cD, hf, F, hg, hh, aQ int32
	var cE, cF, cG, bC, cH, hi, hj, cI, cJ, aR, aS, aT, K, S, T, Q int32
	var U, hk, cK, hl, hm, hn, ho, hp, cL, hq, hr, aU, cM, hs, ht, hu int32
	var hv, hw, hx, hy, cN, hz, hA, bD, hB, cO, hC, hD, cP, hE, hF, hG int32
	var hH, hI, hJ, hK, cQ, hL, hM, hN, cR, hO, R, hP, hQ, aV, hR, cS int32
	var cT, ar, as, cU, ad, at, cV, cW, hS, hT, cX, cY, hU, hV, aW, ae int32
	var af, hW, cZ, hX, hY, hZ, h0, h1, aX, h2, h3, h4, h5, aY, bE, bF int32
	var c0, h6, h7, h8, h9, ia, ib, ic, c1, id, ie, bG, ig, c2, ih, ii int32
	var c3, ij, ik, il, im, in, io, ip, aZ, iq, ir, is, c4, it, a0, iu int32
	var iv, iw, c5, ix, c6, bH, a1, c7, c8, c9, da, db, bI, a2, a3, a4 int32
	var a5, a6, a7, iy, iz, a8, au, iA, dc, iB, iC, iD, iE, iF, a9, iG int32
	var iH, iI, iJ, ba, bJ, bK, dd, iK, iL, iM, iN, iO, iP, iQ, de, iR int32
	var iS, bL, iT, df, iU, iV, dg, iW, iX, iY, iZ, i0, i1, i2, bb, i3 int32
	var i4, i5, dh, i6, bc, i7, i8, i9, di, dj, ja, jb, jc, jd, h, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v, w, x, y, je int32
	var jf, jg, jh, ji, jj, e, jk, jl, jm int32
	_, _, _ = eZ, i8, jb
	f = 0
	dk = m.G1
	if dk == 2 {
		goto q
	}
	c = l0
	X = l1
	L = l2
	bM = f
	bd = f
	av = f
	aw = f
	ax = f
	C = f
	bN = f
	G = f
	H = f
	I = f
	J = f
	V = f
	z = f
	A = f
	B = f
r:
	dH = m.G1
	if dH == 2 {
		goto s
	}
	g = f
t:
	dO = m.G1
	if dO == 0 {
		goto u
	}
	be = bM
	ay = bN
v:
	dP = m.G1
	bQ = 0
	if base.B2i32(dP == bQ)|base.B2i32(g == bQ) != 0 {
		goto w
	}
	aA = be
x:
	el = m.G1
	if el == 0 {
		goto y
	}
	aB = bd
z:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	Y = aA
B:
	eT = m.G1
	if eT == 0 {
		goto C
	}
	aE = Y
	N = aB
	D = av
	O = aw
	P = ax
D:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	ak = aE
F:
	fH = m.G1
	if fH == 0 {
		goto G
	}
H:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	aG = ak
J:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	E = V
L:
	fO = m.G1
	if fO == 0 {
		goto M
	}
	al = aG
N:
	fQ = m.G1
	if al != 0 {
		goto O
	}
	cl = 1
P:
	if cl != 0 {
		goto Q
	}
	ab = al
R:
	fV = m.G1
	if fV == 0 {
		goto S
	}
	aH = L
T:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
	by = aH
V:
	gK = m.G1
	if gK != 0 {
		goto W
	}
	bz = base.B2i32(by == 0)
X:
	gL = m.G1
	if gL == 0 {
		goto Y
	}
	aO = bz
Z:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	F = P
ab:
	hg = m.G1
	if hg == 0 {
		goto ac
	}
	aR = aO
	aS = ab
	aT = N
	K = O
	S = G
	T = H
	Q = I
	U = J
ad:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(g == 8) != 0 {
		goto ae
	}
	R = C
af:
	hP = m.G1
	if hP == 0 {
		goto ag
	}
	aV = aR
ah:
	hR = m.G1
	if hR == 0 {
		goto ai
	}
	cS = aS
	cT = aT
	ar = z
	as = A
aj:
	cU = aV
	ad = cS
	at = cT
	cV = D
	cW = B
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = m.G1
	if hS == 0 {
		goto al
	}
	aW = cU
	ae = cV
	af = cW
am:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
	a0 = aW
ao:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(g == 10) != 0 {
		goto ap
	}
	c5 = a0
aq:
	ix = m.G1
	if ix == 0 {
		goto ar
	}
	c9 = c5
	da = ad
	db = at
as:
	bI = c9
	a2 = da
	a3 = db
	a4 = ae
	a5 = ar
	a6 = as
	a7 = af
at:
	iy = m.G1
	if iy == 0 {
		goto au
	}
	a8 = c
	au = bI
av:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(g == 11) != 0 {
		goto aw
	}
	bc = a8
ax:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(g == 12) != 0 {
		goto ay
	}
az:
	di = bc
	dj = au
aA:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(g == 13) != 0 {
		goto aB
	}
b:
	jd = m.G1
	if jd == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 72
	do = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	du = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = dp
	X = dG
	L = dq
	bM = dr
	bd = ds
	av = dt
	aw = du
	ax = dv
	C = dx
	bN = dw
	G = dy
	H = dz
	I = dA
	J = dB
	V = dC
	z = dD
	A = dE
	B = dF
	goto r
a:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = y
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = x
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 72
	m.StepsLeft = b
	return 0
s:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	g = dN
	goto t
u:
	bO = m.G0
	bP = bO - 16
	m.G0 = bP
	be = bO
	ay = bP
	goto v
w:
	bR = 0
	dQ = m.G1
	if dQ == 2 {
		goto aD
	}
	az = X
	bT = bR
aE:
	dX = m.G1
	if dX != 0 {
		goto aF
	}
	bf = 0
aG:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto aH
	}
	bU = bR
aI:
	if base.B2i32(dY == 0)|base.B2i32(bU == 0) != 0 {
		goto aJ
	}
	bg = az
aK:
	d8 = m.G1
	if d8 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ek = m.G1
	if ek == 1 {
		h = c
		i = L
		j = be
		k = bd
		l = av
		n = aw
		o = ax
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 0
		goto a
	}
	aA = bX
	goto x
aM:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = az
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bf
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	bX = 0
	goto f
aD:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(bS)))
	dW = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	az = dV
	bT = dW
	goto aE
aF:
	bf = bT
	goto aG
aH:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bU = d5
	goto aI
aJ:
	m.StepsLeft = b - 1
	d6 = Fn4504(m, az)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aM
	}
	bg = d6
	goto aK
aL:
	if bg < 0 {
		bh = bf
		goto g
	}
	bV = bg & 16777215
	d9 = *(*int32)(unsafe.Add(a, _consts[45]))
	if d9 <= bV {
		bh = 0
		goto g
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bV<<4)+uint32(_consts[46])))
	bh = ea
g:
	bX = bh
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = X
	*(*int32)(unsafe.Add(a, uint32(c+108))) = aA
	aB = c + 28
	goto z
A:
	bY = 0
	en = m.G1
	if en == 2 {
		goto aN
	}
	ag = X
aO:
	eu = m.G1
	if eu == 2 {
		goto aP
	}
	bZ = bY
aQ:
	eB = m.G1
	eC = m.G1
	if eC != 0 {
		goto aR
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	b0 = eD & 8
aS:
	if b0 != 0 {
		goto aT
	}
	b1 = 1
aU:
	bi = 0
	eE = m.G1
	if base.B2i32(eE == bi)|base.B2i32(bZ == bi) != 0 {
		goto aV
	}
	b2 = bi
aW:
	if b2 != 0 {
		goto aX
	}
	b3 = ag
aY:
	eH = m.G1
	if eH == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b6 = 1
	eS = m.G1
	if eS == b6 {
		h = c
		i = L
		j = aA
		k = aB
		l = av
		n = aw
		o = ax
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = b6
		goto a
	}
	Y = b5
	goto B
aN:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	ag = et
	goto aO
a0:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bj
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + b4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = ag
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + b4
	b5 = 0
	goto h
aP:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bZ = eA
	goto aQ
aR:
	b0 = bY
	goto aS
aT:
	b1 = eB
	goto aU
aV:
	b2 = b1
	goto aW
aX:
	bj = 0
	m.StepsLeft = b - 1
	eF = Fn9419(m, bj, ag, bj)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto a0
	}
	b3 = eF
	goto aY
aZ:
	b5 = b3
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(aB))) = Y
	b7 = Y + 16
	aC = c + 8
	eU = *(*int32)(unsafe.Add(a, uint32(aC)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if eV&32 != 0 {
		goto a1
	}
	b8 = b7
a2:
	eX = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	m.StepsLeft = b - 1
	Fn12176(m, eU+8, b8, eX)
	a = m.M
	b = m.StepsLeft
	eY = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	eZ = Fn11771(m, 25339631, 3, eY+40)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ah
	e1 = *(*int32)(unsafe.Add(a, uint32(ah+108)))
	if uint32(e1) < 4 {
		aD = -1
		goto c
	}
	b9 = ah + 104
	m.StepsLeft = b - 1
	Fn10088(m, b9)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(b9)))
	aa = *(*int32)(unsafe.Add(a, uint32(ah+100)))
	e2 = base.B2i32(uint32(aa) <= uint32(Z))
	if e2 == 0 {
		goto a3
	}
	ca = (Z-aa)>>2 + 1
a4:
	cb = *(*int32)(unsafe.Add(a, uint32(ah+108)))
	bk = int32(uint32(cb) >> 2)
	if bk != 0 {
		goto a5
	}
a6:
	if uint32(aa) <= uint32(Z) {
		goto a7
	}
	cd = (aa - Z) >> 2
a8:
	aD = (bk + 1073739776 - cd) << 2
c:
	*(*int32)(unsafe.Add(a, uint32(e0+28))) = aD
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = c + 12
	e4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+4)))
	e8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = e7
	N = e8
	D = e3
	O = c + 4
	P = e5
	goto D
a1:
	eW = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = eW
	goto a2
a3:
	ca = (aa - Z) >> 2
	goto a4
a5:
	cc = 0
	if uint32(cb) < 8196 {
		aD = cc
		goto c
	}
	if uint32(bk-2048) < uint32(ca) {
		aD = cc
		goto c
	}
	goto a6
a7:
	cd = (Z-aa)>>2 + 1
	goto a8
E:
	cf = 0
	fa = m.G1
	if fa == 2 {
		goto a9
	}
	bl = D
	bm = P
	bn = aE
	bo = N
	bp = cf
ba:
	fk = m.G1
	if fk == 2 {
		goto bb
	}
	bq = cf
bc:
	fr = m.G1
	cg = 0
	if base.B2i32(fr == cg)|base.B2i32(bq == cg) != 0 {
		goto bd
	}
	aF = bp
be:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(bq == 1) != 0 {
		goto bf
	}
bg:
	fw = m.G1
	if fw == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fG = m.G1
	if fG == 1 {
		h = c
		i = L
		j = aE
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 2
		goto a
	}
	ak = ck
	goto F
a9:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 20
	fe = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(ai)))
	fg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bl = ff
	bm = fg
	bn = fh
	bo = fi
	bp = fj
	goto ba
j:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = cj
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = ci
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 20
	ck = 0
	goto i
bb:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bq = fq
	goto bc
bd:
	m.StepsLeft = b - 1
	fs = Fn5715(m, 576)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		ci = bp
		cj = 0
		goto j
	}
	aF = fs
	goto be
bf:
	m.StepsLeft = b - 1
	Fn11865(m, bl, aF, bm, bn, bo)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fv = m.G1
	if fv == ch {
		ci = aF
		cj = ch
		goto j
	}
	goto bg
bh:
	ck = aF
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(O))) = ak
	goto H
I:
	m.StepsLeft = b - 1
	fJ = Fn11873(m, ak)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = c
		i = L
		j = ak
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 3
		goto a
	}
	aG = fJ
	goto J
K:
	m.StepsLeft = b - 1
	fM = Fn6792(m, c, aG, L)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		h = c
		i = L
		j = aG
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = V
		v = z
		w = A
		x = B
		y = 4
		goto a
	}
	E = fM
	goto L
M:
	fP = *(*int32)(unsafe.Add(a, _consts[57]))
	al = fP
	goto N
O:
	cl = fQ
	goto P
Q:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(g == 5) != 0 {
		goto bi
	}
	br = al
bj:
	fU = m.G1
	if fU == 0 {
		goto bk
	}
bl:
	ab = br
	goto R
bi:
	m.StepsLeft = b - 1
	fS = Fn9884(m, 25302373, 14)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = c
		i = L
		j = al
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = E
		v = z
		w = A
		x = B
		y = 5
		goto a
	}
	br = fS
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[57])) = br
	goto bl
S:
	fW = *(*int32)(unsafe.Add(a, _consts[58]))
	aH = fW
	goto T
U:
	aI = 0
	fY = m.G1
	if fY == 2 {
		goto bm
	}
	W = aH
	an = ab
	cm = aI
	cn = aI
	co = aI
bn:
	f8 = m.G1
	if f8 == 2 {
		goto bo
	}
	aJ = aI
bp:
	gf = m.G1
	if gf == 0 {
		goto bq
	}
	ao = cm
	aK = cn
	ap = co
br:
	gh = m.G1
	if aK != 0 {
		goto bs
	}
	cr = 1
bt:
	if cr == 0 {
		aN = ao
		goto d
	}
	gi = m.G1
	cs = 0
	if base.B2i32(gi == cs)|base.B2i32(aJ == cs) != 0 {
		goto bu
	}
	aL = aK
bv:
	gl = m.G1
	if gl == 0 {
		goto bw
	}
	aM = ao
	bs = aL
bx:
	gp = m.G1
	if gp == 0 {
		goto by
	}
	ac = aM
bz:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(aJ == 1) != 0 {
		goto bA
	}
	bt = bs
bB:
	gt = m.G1
	if bt != 0 {
		goto bC
	}
	cu = 1
bD:
	if cu == 0 {
		bu = ac
		goto k
	}
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(aJ == 2) != 0 {
		goto bE
	}
	cv = W
bF:
	gx = m.G1
	if cv|gx == 0 {
		aN = ac
		goto d
	}
	bu = ac
k:
	gy = m.G1
	if gy != 0 {
		goto bG
	}
	cw = 6
bH:
	aN = cw
d:
	gz = m.G1
	if gz == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gJ = m.G1
	if gJ == 1 {
		h = c
		i = aH
		j = ab
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = E
		v = z
		w = A
		x = B
		y = 6
		goto a
	}
	by = cx
	goto V
bm:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 20
	f2 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(am)))
	f4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	W = f3
	an = f7
	cm = f4
	cn = f5
	co = f6
	goto bn
e:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = bx
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = W
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = ap
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 20
	cx = 0
	goto l
bo:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	aJ = ge
	goto bp
bq:
	gg = m.G0
	cp = gg - 16
	m.G0 = cp
	cq = 0
	ao = cq
	aK = base.B2i32(W == cq)
	ap = cp
	goto br
bs:
	cr = gh
	goto bt
bu:
	m.StepsLeft = b - 1
	gj = Fn10660(m, W, an, ap)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		bv = ao
		bw = aK
		bx = 0
		goto e
	}
	aL = gj
	goto bv
bw:
	gm = base.B2i32(aL == 0)
	if aL == 0 {
		aN = ao
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aM = base.B2i32(gn != 10)
	bs = gm
	goto bx
by:
	if aM != 0 {
		bu = aM
		goto k
	}
	ac = 0
	goto bz
bA:
	m.StepsLeft = b - 1
	gr = Fn10640(m, W, an, 0)
	a = m.M
	b = m.StepsLeft
	ct = 1
	gs = m.G1
	if gs == ct {
		bv = ac
		bw = bs
		bx = ct
		goto e
	}
	bt = gr
	goto bB
bC:
	cu = gt
	goto bD
bE:
	m.StepsLeft = b - 1
	gv = Fn10638(m, W, an)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		bv = ac
		bw = bt
		bx = 2
		goto e
	}
	cv = gv
	goto bF
bG:
	cw = bu
	goto bH
bI:
	m.G0 = ap + 16
	cx = aN
	goto l
W:
	bz = by
	goto X
Y:
	if bz != 0 {
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, _consts[58]))
	aO = gM
	goto Z
aa:
	gO = m.G1
	if gO == 2 {
		goto bJ
	}
	aP = aO
	bA = ab
bK:
	gV = m.G1
	gW = m.G1
	if gW == 2 {
		goto bL
	}
	cz = 0
bM:
	if base.B2i32(gV == 0)|base.B2i32(cz == 0) != 0 {
		goto bN
	}
	cB = aP
bO:
	g5 = m.G1
	if g5 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hf = m.G1
	if hf == 1 {
		h = c
		i = aO
		j = ab
		k = N
		l = D
		n = O
		o = P
		p = C
		q = G
		r = H
		s = I
		t = J
		u = E
		v = z
		w = A
		x = B
		y = 7
		goto a
	}
	F = cD
	goto ab
bJ:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 8
	gS = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(cy)))
	gU = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aP = gT
	bA = gU
	goto bK
bQ:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bB
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aP
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = bA
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 8
	cD = 0
	goto m
bL:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cz = g2
	goto bM
bN:
	cA = 1
	bB = 0
	m.StepsLeft = b - 1
	g3 = Fn10649(m, aP, bA, cA, bB, bB)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == cA {
		goto bQ
	}
	cB = g3
	goto bO
bP:
	cD = cB
	goto m
ac:
	if F == 0 {
		goto b
	}
	if F&3 != 0 {
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if hh&31 != 8 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cE = aQ + 380
	cF = *(*int32)(unsafe.Add(a, uint32(aQ+172)))
	cG = *(*int32)(unsafe.Add(a, uint32(aQ+176)))
	bC = *(*int32)(unsafe.Add(a, uint32(cE)))
	cH = bC << 2
	hi = *(*int32)(unsafe.Add(a, uint32(aQ+388)))
	hj = *(*int32)(unsafe.Add(a, uint32(cH+hi-4)))
	cI = cF + hj
	cJ = base.B2i32(cG == cI)
	aR = bC - cJ
	aS = bC
	aT = cH
	K = cE
	S = cF
	T = cG
	Q = cI
	U = cJ
	goto ad
ae:
	cK = 0
	hl = m.G1
	if hl == 2 {
		goto bR
	}
	aU = aR
	cM = cK
bS:
	hs = m.G1
	if hs == 2 {
		goto bT
	}
	cN = cK
bU:
	hz = m.G1
	if hz == 0 {
		goto bV
	}
	bD = cM
bW:
	hB = m.G1
	cO = 0
	if base.B2i32(hB == cO)|base.B2i32(cN == cO) != 0 {
		goto bX
	}
	cP = aU
bY:
	hE = m.G1
	if hE == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hO = m.G1
	if hO == 1 {
		h = c
		i = aR
		j = aS
		k = aT
		l = D
		n = K
		o = F
		p = C
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = z
		w = A
		x = B
		y = 8
		goto a
	}
	R = cR
	goto af
bR:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 8
	hp = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(cL)))
	hr = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aU = hq
	cM = hr
	goto bS
b0:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = 0
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aU
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = bD
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 8
	cR = 0
	goto n
bT:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	cN = hy
	goto bU
bV:
	hA = *(*int32)(unsafe.Add(a, _consts[14]))
	bD = hA
	goto bW
bX:
	m.StepsLeft = b - 1
	hC = Fn3907(m, bD, aU)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		goto b0
	}
	cP = hC
	goto bY
bZ:
	cR = cP
	goto n
ag:
	hQ = *(*int32)(unsafe.Add(a, uint32(K)))
	aV = base.B2i32(hQ == 1)
	goto ah
ai:
	if aV != 0 {
		bI = aV
		a2 = aS
		a3 = aT
		a4 = D
		a5 = z
		a6 = A
		a7 = B
		goto at
	}
	cS = 4
	cT = 0
	ar = K + 8
	as = c + 100
	goto aj
al:
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	cX = ad + hT
	cY = *(*int32)(unsafe.Add(a, uint32(cX-4)))
	hU = *(*int32)(unsafe.Add(a, uint32(cX)))
	hV = *(*int32)(unsafe.Add(a, uint32(as)))
	aW = hU - cY
	ae = hV
	af = S + cY
	goto am
an:
	cZ = 0
	hX = m.G1
	if hX == 2 {
		goto b1
	}
	aY = af
	bE = aW
	bF = ae
	c0 = cZ
b2:
	h6 = m.G1
	if h6 == 2 {
		goto b3
	}
	c1 = cZ
b4:
	id = m.G1
	if id == 0 {
		goto b5
	}
	bG = c0
b6:
	ig = m.G1
	c2 = 0
	if base.B2i32(ig == c2)|base.B2i32(c1 == c2) != 0 {
		goto b7
	}
	c3 = aY
b8:
	ij = m.G1
	if ij == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	it = m.G1
	if it == 1 {
		h = c
		i = aW
		j = ad
		k = at
		l = ae
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = ar
		w = as
		x = af
		y = 9
		goto a
	}
	a0 = c4
	goto ao
b1:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 16
	h1 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	h3 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = h2
	bE = h3
	bF = h4
	c0 = h5
	goto b2
ca:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bG
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 16
	c4 = 0
	goto o
b3:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	c1 = ic
	goto b4
b5:
	ie = *(*int32)(unsafe.Add(a, _consts[5]))
	bG = ie
	goto b6
b7:
	m.StepsLeft = b - 1
	ih = Fn9412(m, bG, aY, bE, bF)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		goto ca
	}
	c3 = ih
	goto b8
b9:
	c4 = c3
	goto o
ap:
	m.StepsLeft = b - 1
	iv = Fn3927(m, R, a0)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		h = c
		i = a0
		j = ad
		k = at
		l = ae
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = ar
		w = as
		x = af
		y = 10
		goto a
	}
	c5 = iv
	goto aq
ar:
	c6 = ad + 4
	bH = 1
	a1 = at + bH
	c7 = *(*int32)(unsafe.Add(a, uint32(K)))
	c8 = base.B2i32(uint32(a1) < uint32(c7-bH))
	if uint32(a1) < uint32(c7-bH) {
		cU = c8
		ad = c6
		at = a1
		cV = ae
		cW = af
		goto ak
	}
	c9 = c8
	da = c6
	db = a1
	goto as
au:
	if U != 0 {
		di = c
		dj = bI
		goto aA
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c+100)))
	a8 = iz
	au = T - Q
	goto av
aw:
	dc = 0
	iB = m.G1
	if iB == 2 {
		goto cb
	}
	ba = Q
	bJ = au
	bK = a8
	dd = dc
cc:
	iK = m.G1
	if iK == 2 {
		goto cd
	}
	de = dc
ce:
	iR = m.G1
	if iR == 0 {
		goto cf
	}
	bL = dd
cg:
	iT = m.G1
	df = 0
	if base.B2i32(iT == df)|base.B2i32(de == df) != 0 {
		goto ch
	}
	dg = ba
ci:
	iW = m.G1
	if iW == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i6 = m.G1
	if i6 == 1 {
		h = a8
		i = au
		j = a2
		k = a3
		l = a4
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = a5
		w = a6
		x = a7
		y = 11
		goto a
	}
	bc = dh
	goto ax
cb:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 16
	iF = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(a9)))
	iH = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = iG
	bJ = iH
	bK = iI
	dd = iJ
	goto cc
ck:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = 0
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = bL
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 16
	dh = 0
	goto p
cd:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	de = iQ
	goto ce
cf:
	iS = *(*int32)(unsafe.Add(a, _consts[5]))
	bL = iS
	goto cg
ch:
	m.StepsLeft = b - 1
	iU = Fn9412(m, bL, ba, bJ, bK)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		goto ck
	}
	dg = iU
	goto ci
cj:
	dh = dg
	goto p
ay:
	m.StepsLeft = b - 1
	i8 = Fn3927(m, R, bc)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		h = bc
		i = au
		j = a2
		k = a3
		l = a4
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = a5
		w = a6
		x = a7
		y = 12
		goto a
	}
	goto az
aB:
	m.StepsLeft = b - 1
	jb = Fn5930(m, F, X, R)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		h = di
		i = dj
		j = a2
		k = a3
		l = a4
		n = K
		o = F
		p = R
		q = S
		r = T
		s = Q
		t = U
		u = E
		v = a5
		w = a6
		x = a7
		y = 13
		goto a
	}
	goto b
aC:
	m.G0 = ay + 16
	m.StepsLeft = b
	return E
}
func Fn7082(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bF, bG, bH, bI, bJ, c, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, h, i, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, b5, b6, b7, b8, b9, ca, cb, j, cc, cd, aR, aS, aT, ce, cf int32
	var aU, cg, aV, I, ch, aW, aX, g, aY, B, W, J, K, X, Y, Z int32
	var aa, ab, ac, ad, aZ, f, ae, af, ag, ah, C, ci, cj, ck, cl, cm int32
	var a0, L, cn, co, D, a1, cp, a2, a3, a4, ai, a5, a6, aj, a7, a8 int32
	var cq, a9, ak, cr, ba, cs, ct, N, E, F, y, G, cu, bb, cv, cw int32
	var O, cx, bc, P, bd, al, be, am, cy, bf, bg, bh, bi, an, k, l int32
	var n, o, cz, Q, cA, z, R, cB, cC, bj, cD, ao, cE, S, cF, cG int32
	var cH, bk, cI, cJ, H, cK, T, cL, cM, cN, ap, U, cO, cP, cQ, aq int32
	var cR, bl, bm, bn, bo, bp, cS, ar, cT, bq, as, at, cU, cV, cW, br int32
	var bs, au, bt, bu, bv, cX, cY, cZ, c0, c1, c2, c3, c4, bw, c5, c6 int32
	var av, V, c7, c8, c9, da, db, dc, dd, bx, de, df, by, dg, bz, dh int32
	var di, dj, dk, dl, dm, dn, do, bA, dp, dq, dr, ds, dt, p, q, r int32
	var s, t, u, v, du, dv, dw, dx, dy, dz, d, dA, dB, dC int32
	var dD, bB, aw, bC, dE, dF, dG, dH, ax, A, bD, w, bE, x int64
	_ = cM
	e = 0
	bF = m.G1
	if bF == 2 {
		goto c
	}
	h = l0
	i = l1
	ay = e
	az = e
	aA = e
	aB = e
	aC = e
	aD = e
	aE = e
	aF = e
	bB = 0
	aG = e
	aH = e
	aI = e
	aJ = e
	aK = e
	aL = e
	aM = e
	aN = e
	aO = e
	aP = e
	aQ = e
d:
	b5 = m.G1
	if b5 == 2 {
		goto e
	}
	j = e
f:
	cc = m.G1
	if cc == 0 {
		goto g
	}
	aX = az
	g = aD
	aY = aF
	B = aG
	W = aH
	J = aI
	K = aJ
	X = aK
	Y = aL
	Z = aM
	aa = aN
	ab = aO
	ac = aP
	ad = aQ
h:
	aZ = ay
	f = aX
	ae = aA
	af = aB
	ag = aC
	ah = aE
	C = aY
	aw = bB
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = m.G1
	if ci == 0 {
		goto j
	}
	L = aZ
k:
	cn = m.G1
	if cn == 0 {
		goto l
	}
	N = L
	E = ae
	F = af
	y = ag
	G = ah
	A = aw
m:
	cu = m.G1
	bb = 0
	if base.B2i32(cu == bb)|base.B2i32(j == bb) != 0 {
		goto n
	}
	O = N
o:
	cx = m.G1
	if cx == 0 {
		goto p
	}
	an = O
	k = E
	l = F
	n = y
	o = G
	w = A
q:
	cz = m.G1
	if cz != 0 {
		goto r
	}
	Q = base.B2i32(C <= 0)
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	z = an
	R = Q
u:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	ao = R
w:
	cE = m.G1
	if cE != 0 {
		goto x
	}
	S = base.B2i32(ao == 0)
y:
	cF = m.G1
	if S|cF == 0 {
		goto z
	}
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	H = S
B:
	cK = m.G1
	if cK == 0 {
		goto C
	}
	T = z
D:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	ap = T
	U = H
G:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	cQ = m.G1
	if cQ == 0 {
		goto J
	}
	bm = ap
	bn = U
K:
	bo = bm
	bp = bn
L:
	cS = m.G1
	if cS == 0 {
		goto M
	}
	as = bo
	at = bp
N:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
P:
	cW = m.G1
	if cW == 0 {
		goto Q
	}
	br = as
	bs = at
	au = k
	bt = l
	bu = n
	bv = o
	bE = w
R:
	cX = m.G1
	if cX == 0 {
		goto S
	}
T:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	dt = m.G1
	if dt == 0 {
		goto W
	}
	m.StepsLeft = b
	return
c:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 92
	bJ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dD = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bK
	i = b4
	ay = bL
	az = bM
	aA = bN
	aB = bO
	aC = bP
	aD = bQ
	aE = bR
	aF = bS
	bB = dD
	aG = bT
	aH = bU
	aI = bV
	aJ = bW
	aK = bX
	aL = bY
	aM = bZ
	aN = b0
	aO = b1
	aP = b2
	aQ = b3
	goto d
a:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = v
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ad
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 92
	m.StepsLeft = b
	return
e:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	j = cb
	goto f
g:
	cd = m.G0
	aR = 16
	aS = cd - aR
	m.G0 = aS
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	ce = *(*int32)(unsafe.Add(a, uint32(i+aR)))
	cf = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aU = 4
	cg = *(*int32)(unsafe.Add(a, uint32(i+aU)))
	aV = h + aU
	I = *(*int32)(unsafe.Add(a, uint32(aV)))
	ch = *(*int32)(unsafe.Add(a, uint32(I)))
	aW = 0
	aX = aW
	g = aS
	aY = aW
	B = cf
	W = I
	J = aT
	K = ce
	X = aT & -2
	Y = cg
	Z = aV
	aa = ch
	ab = I + 86
	ac = I + 88
	ad = h + 12
	goto h
j:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cj&128 == 0 {
		goto X
	}
	cl = *(*int32)(unsafe.Add(a, uint32(W+80)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+24)))
	a0 = cm
Y:
	L = base.B2i32(uint32(a0) <= uint32(f))
	goto k
X:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = ck & 8191
	goto Y
l:
	if L != 0 {
		an = L
		k = ae
		l = af
		n = ag
		o = ah
		w = aw
		goto q
	}
	bC = 0
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	D = *(*int32)(unsafe.Add(a, uint32(co+60)))
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	switch a1 {
	case 0:
		ax = bC
		goto b
	case 1:
		goto Z
	default:
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D+4)))
	a2 = (cp+a1<<3+15)&-8 + D
	if f <= 53 {
		goto aa
	}
	ai = f - 54
	a5 = int32(uint32(ai)>>9)*80 + a2
	a6 = a5 + 48
	aj = int32(uint32(ai)>>6) & 7
	if aj != 0 {
		goto ab
	}
	a8 = 0
ac:
	dG = *(*int64)(unsafe.Add(a, uint32(aj<<3+a6+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(a6)))
	a9 = base.I32_wrap_i64(base.I64_popcnt(dG<<(uint(base.I64_extend_i32_u(ai^-1))%64))) + (cq + a8)
ad:
	ak = a9<<3 + D
ae:
	if ak == 0 {
		ax = bC
		goto b
	}
	dH = *(*int64)(unsafe.Add(a, uint32(ak)))
	ax = dH
b:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	ba = aa + f<<2
	cs = *(*int32)(unsafe.Add(a, uint32(ba)))
	ct = *(*int32)(unsafe.Add(a, _consts[59]))
	N = ct
	E = ba
	F = cr
	y = cs
	G = g + 8
	A = ax
	goto m
Z:
	ak = D + 8
	goto ae
aa:
	a3 = 9
	a4 = base.I32_div_s(f, a3)
	dE = *(*int64)(unsafe.Add(a, uint32(a4<<3+a2)))
	a9 = base.I32_wrap_i64(int64(uint64(dE)>>(uint(base.I64_extend_i32_u((f-a4*a3)*7))%64))) & 127
	goto ad
ab:
	dF = *(*int64)(unsafe.Add(a, uint32(a5+56)))
	a7 = 9
	a8 = base.I32_wrap_i64(int64(uint64(dF)>>(uint(base.I64_extend_i32_u(aj*a7-a7))%64))) & 511
	goto ac
n:
	m.StepsLeft = b - 1
	cv = Fn9322(m, N, y, G)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		p = N
		q = f
		r = E
		s = F
		t = y
		u = G
		x = A
		v = 0
		goto a
	}
	O = cv
	goto o
p:
	if O == 0 {
		br = O
		bs = f
		au = E
		bt = F
		bu = y
		bv = G
		bE = A
		goto R
	}
	if B == base.I32_wrap_i64(A) {
		goto af
	}
	bc = X
ag:
	if B != 0 {
		goto ah
	}
	P = J
ai:
	bd = 12
	bD = int64(uint64(A) >> 32)
	al = base.I32_wrap_i64(bD)
	if (F|P)&al&65535 != 0 {
		goto aj
	}
	be = 8
ak:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if cy == y {
		goto al
	}
	bf = be
am:
	bg = *(*int32)(unsafe.Add(a, uint32(am+bf)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	bh = base.B2i32(al&P&65535 != 0)
	bi = *(*int32)(unsafe.Add(a, uint32(am+4)))
	aZ = bi
	f = f + bi
	ae = bh
	af = al
	ag = bg
	ah = P
	C = C + bh
	aw = bD
	goto i
af:
	bc = J
	goto ag
ah:
	P = bc
	goto ai
aj:
	be = bd
	goto ak
al:
	bf = bd
	goto am
r:
	Q = f
	goto s
t:
	if Q != 0 {
		bo = an
		bp = Q
		goto L
	}
	z = g + 12
	R = K + 36
	goto u
v:
	m.StepsLeft = b - 1
	cC = Fn9322(m, R, h, z)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cD = m.G1
	if cD == bj {
		p = z
		q = R
		r = k
		s = l
		t = n
		u = o
		x = w
		v = bj
		goto a
	}
	ao = cC
	goto w
x:
	S = ao
	goto y
z:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = z
	U = cG
	goto G
A:
	bk = 1
	m.StepsLeft = b - 1
	cI = Fn5554(m, bk, 20)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == bk {
		p = z
		q = S
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 2
		goto a
	}
	H = cI
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 1
	T = K + 36
	goto D
E:
	m.StepsLeft = b - 1
	cM = Fn9325(m, T, h, H)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		p = T
		q = H
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 3
		goto a
	}
	goto F
H:
	m.StepsLeft = b - 1
	Fn11415(m, U, Y, B)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		p = ap
		q = U
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 4
		goto a
	}
	goto I
J:
	aq = h + 8
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	bl = cR + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bl
	bm = bl
	bn = aq
	goto K
M:
	ar = i + 12
	cT = *(*int32)(unsafe.Add(a, uint32(ar)))
	bq = C + cT
	*(*int32)(unsafe.Add(a, uint32(ar))) = bq
	as = bq
	at = ar
	goto N
O:
	m.StepsLeft = b - 1
	Fn7083(m, h, 3393, i)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		p = as
		q = at
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 5
		goto a
	}
	goto P
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return
S:
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	goto T
U:
	c0 = m.G1
	if c0 == 2 {
		goto an
	}
	av = 25224072
	V = g
ao:
	c7 = m.G1
	if c7 == 2 {
		goto ap
	}
	bx = 0
aq:
	de = m.G1
	if de == 0 {
		goto ar
	}
as:
	dg = m.G1
	bz = 0
	if base.B2i32(dg == bz)|base.B2i32(bx == bz) != 0 {
		goto at
	}
au:
	di = m.G1
	if di == 0 {
		goto av
	}
aw:
	ds = m.G1
	if ds == 1 {
		p = br
		q = bs
		r = au
		s = bt
		t = bu
		u = bv
		x = bE
		v = 6
		goto a
	}
	goto V
an:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	av = c5
	V = c6
	goto ao
ax:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = av
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = V
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	goto aw
ap:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bx = dd
	goto aq
ar:
	df = m.G0
	by = df - 16
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = V
	goto as
at:
	m.StepsLeft = b - 1
	Fn5007(m, av, V)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto ax
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7148(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, gI, gJ, gK, gL, gM, D, gN, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, gY, d, I, d4, aP, T, ap, E, x, bZ, A, y, t, gZ int32
	var g0, g1, g2, g3, g4, g5, f, g6, g7, d5, c, g8, d6, b0, g9, ha int32
	var hb, hc, hd, d7, he, hf, d8, d9, hg, hh, hi, hj, hk, hl, hm, ea int32
	var hn, ho, eb, hp, aQ, aR, hq, hr, ec, aS, hs, ed, ht, hu, ee, b1 int32
	var hv, hw, hx, hy, hz, hA, hB, ef, hC, hD, hE, eg, hF, e, hG, aq int32
	var hH, hI, hJ, hK, hL, ar, hM, hN, hO, hP, hQ, b2, eh, ei, ej, b3 int32
	var hR, hS, hT, hU, hV, hW, hX, aT, hY, hZ, b4, h0, h1, U, as, at int32
	var aU, h2, ek, h3, el, h4, h5, b5, h6, aV, h7, aW, h8, b6, h9, ia int32
	var V, ib, b7, ic, em, id, ie, b8, ig, ih, ii, en, aX, ij, b9, ca int32
	var cb, cc, cd, ik, il, im, in, io, ip, au, iq, ir, is, eo, ep, it int32
	var aY, iu, ce, cf, u, iv, av, iw, ix, iy, iz, iA, W, iB, iC, iD int32
	var iE, iF, iG, aZ, a0, cg, ch, ci, cj, iH, iI, iJ, iK, iL, iM, iN int32
	var ck, iO, eq, iP, iQ, a1, iR, iS, er, cl, es, et, eu, O, aw, a2 int32
	var cm, ev, ew, iT, ex, iU, iV, iW, ey, cn, iX, ez, eA, eB, eC, eD int32
	var eE, eF, iY, iZ, i0, i1, i2, i3, X, i4, i5, i6, eG, i7, co, i8 int32
	var i9, ja, ax, a3, jb, cp, a4, Y, jc, Z, jd, je, jf, jg, jh, aa int32
	var ji, jj, jk, jl, jm, jn, ab, cq, eH, eI, a5, a6, jo, jp, jq, jr int32
	var js, jt, ju, a7, jv, jw, eJ, eK, a8, ay, jx, eL, jy, jz, a9, jA int32
	var az, jB, jC, eM, jD, ba, jE, eN, cr, cs, jF, jG, jH, jI, jJ, eO int32
	var eP, jK, jL, jM, ct, cu, cv, cw, cx, jN, jO, jP, jQ, jR, jS, ac int32
	var jT, jU, jV, jW, jX, eQ, bb, aA, jY, cy, jZ, j0, j1, j2, j3, ad int32
	var j4, j5, j6, j7, j8, j9, cz, cA, cB, bc, eR, eS, ka, kb, kc, kd int32
	var ke, kf, kg, eT, kh, ki, cC, eU, cD, cE, kj, eV, kk, kl, eW, km int32
	var kn, ko, kp, kq, kr, ks, ae, kt, ku, kv, eX, kw, eY, kx, eZ, e0 int32
	var ky, v, z, cF, kz, cG, kA, kB, kC, kD, kE, e1, kF, kG, cH, cI int32
	var kH, kI, kJ, kK, kL, kM, kN, cJ, kO, e2, kP, kQ, cK, kR, kS, e3 int32
	var kT, bd, kU, e4, kV, kW, e5, e6, e7, kX, kY, kZ, k0, k1, k2, e8 int32
	var k3, k4, k5, e9, k6, K, k7, af, k8, k9, la, lb, lc, aB, ld, le int32
	var lf, lg, lh, L, cL, cM, aC, fa, li, lj, lk, ll, lm, ln, lo, cN int32
	var lp, ag, lq, lr, fb, fc, fd, be, bf, ls, cO, fe, lt, ff, lu, lv int32
	var lw, fg, lx, fh, ly, lz, bg, bh, lA, fi, lB, lC, fj, fk, fl, lD int32
	var lE, lF, lG, lH, lI, aD, lJ, lK, lL, fm, lM, cP, lN, cQ, lO, lP int32
	var lQ, lR, lS, bi, lT, lU, lV, lW, bj, aE, fn, cR, lX, lY, lZ, l2 int32
	var l3, l4, l5, cS, l6, l7, fo, w, l8, fp, l9, ma, cT, mb, fq, mc int32
	var md, me, mf, fr, mg, mh, cU, fs, ft, cV, bk, mi, mj, fu, mk, fv int32
	var ml, fw, fx, fy, fz, mm, mn, mo, mp, mq, mr, bl, ms, mt, mu, fA int32
	var mv, F, mw, bm, mx, my, mz, mA, mB, bn, mC, mD, mE, mF, B, fB int32
	var ah, fC, mG, mH, mI, mJ, mK, mL, mM, cW, mN, ai, R, mO, mP, fD int32
	var fE, cX, aF, aG, mQ, bo, cY, cZ, mR, fF, mS, mT, fG, mU, fH, c0 int32
	var mV, fI, fJ, c1, bp, c2, c3, mW, aH, bq, br, bs, mX, fK, mY, mZ int32
	var fL, fM, fN, fO, fP, m0, m1, m2, m3, m4, m5, bt, m6, m7, m8, fQ int32
	var m9, J, na, fR, nb, nc, nd, ne, nf, c4, ng, nh, ni, bu, S, fS int32
	var nj, nk, nl, nm, nn, no, np, bv, nq, nr, c5, C, ns, fT, c6, nt int32
	var fU, nu, nv, bw, nw, nx, ny, bx, nz, nA, fV, nB, c7, nC, by, c8 int32
	var nD, nE, nF, fW, nG, c9, da, db, nH, nI, nJ, nK, nL, nM, dc, nN int32
	var nO, nP, fX, nQ, N, nR, nS, nT, aI, nU, nV, aj, fY, nW, fZ, f0 int32
	var nX, nY, nZ, n0, n1, bz, n2, n3, n4, n5, bA, bB, bC, dd, n6, n7 int32
	var n8, n9, oa, ob, oc, de, od, f1, oe, of, df, f2, og, dg, oh, oi int32
	var f3, oj, f4, ok, f5, f6, f7, ol, om, on, oo, op, oq, bD, or, os int32
	var ot, f8, ou, ak, ov, ow, ox, aJ, oy, oz, oA, bE, oB, oC, oD, f9 int32
	var dh, bF, di, dj, oE, aK, oF, oG, oH, oI, oJ, P, oK, oL, oM, oN int32
	var oO, oP, oQ, oR, aL, dk, bG, dl, dm, dn, do, dp, oS, oT, oU, oV int32
	var oW, oX, oY, aM, oZ, ga, o0, o1, dq, o2, gb, o3, aN, al, aO, o4 int32
	var o5, gc, bH, o6, o7, gd, o8, bI, o9, pa, pb, dr, pc, ds, pd, pe int32
	var ge, pf, bJ, bK, bL, bM, pg, ph, pi, pj, pk, pl, Q, pm, pn, po int32
	var gf, pp, gg, pq, dt, du, dv, dw, dx, dy, dz, dA, pr, bN, ps, pt int32
	var pu, pv, pw, dB, px, py, pz, am, gh, gi, pA, pB, pC, pD, pE, pF int32
	var pG, gj, pH, pI, pJ, gk, pK, dC, dD, gl, pL, pM, dE, pN, gm, gn int32
	var pO, pP, pQ, pR, pS, pT, pU, pV, pW, dF, pX, pY, pZ, p0, p1, gp int32
	var p2, gq, gr, an, gs, dG, bO, bP, bQ, bR, bS, p3, p4, gt, p5, bT int32
	var bU, p6, gu, dH, gv, gw, bV, bW, dI, dJ, p7, p8, dK, dL, dM, dN int32
	var p9, qa, qb, gx, qc, dO, dP, dQ, dR, bX, dS, dT, dU, dV, dW, qd int32
	var bY, qe, qf, qg, qh, qi, dX, qj, qk, ql, ao, gy, gz, qm, qn, qo int32
	var qp, qq, qr, qs, gA, qt, qu, qv, gB, qw, dY, dZ, gC, qx, qy, d0 int32
	var qz, gD, gE, qA, qB, qC, qD, qE, qF, qG, qH, qI, d1, qJ, qK, qL int32
	var qM, qN, qO, d2, qP, qQ, qR, qS, qT, qU, qV, qW, d3, qX, qY, qZ int32
	var q0, q1, q2, q3, q4, gF, q5, q6, q7, q8, q9, ra, rb, gG, rc, rd int32
	var re, rf, rg, rh, ri, g, h, i, j, k, l, n, o, p, q, r int32
	var s, rj, rk, rl, rm, rn, ro, G, rp, rq, rr int32
	var gH int64
	_, _, _, _ = lz, pa, pO, qA
	H = 0
	gI = m.G1
	if gI == 2 {
		goto J
	}
	d = l0
	I = l1
	d4 = H
	aP = H
	T = H
	ap = H
	E = H
	x = H
	bZ = H
	A = H
	y = H
	t = H
K:
	gZ = m.G1
	if gZ == 2 {
		goto L
	}
	f = H
M:
	g6 = m.G1
	if g6 == 0 {
		goto N
	}
	c = d4
O:
	g8 = m.G1
	d6 = 0
	if base.B2i32(g8 == d6)|base.B2i32(f == d6) != 0 {
		goto P
	}
	e = bZ
Q:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 1) != 0 {
		goto R
	}
	aY = aP
S:
	iu = m.G1
	if iu == 0 {
		goto T
	}
	cf = aY
	u = ap
U:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(f == 2) != 0 {
		goto V
	}
	co = cf
W:
	i8 = m.G1
	if i8 == 0 {
		goto X
	}
	ax = co
	a3 = T
Y:
	jb = m.G1
	if jb == 0 {
		goto Z
	}
	a4 = I
	Y = a3
aa:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	jX = m.G1
	if jX == 0 {
		goto ad
	}
	bb = a4
	aA = ax
ae:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
	eY = bb
ag:
	kx = m.G1
	if kx == 0 {
		goto ah
	}
	v = eY
	z = aA
	cF = Y
ai:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(f == 5) != 0 {
		goto aj
	}
	K = cF
ak:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(f == 6) != 0 {
		goto al
	}
	cP = E
am:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	F = cP
ao:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
	J = A
aq:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(f == 9) != 0 {
		goto ar
	}
	N = y
as:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(f == 10) != 0 {
		goto at
	}
	aI = K
au:
	nU = m.G1
	nV = m.G1
	if nV != 0 {
		goto av
	}
	aj = aI & -3
aw:
	if aj != 0 {
		goto ax
	}
	fY = 1
ay:
	if fY != 0 {
		goto az
	}
	dh = z
	bF = aI
	di = aj
	dj = t
aA:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(f == 15) != 0 {
		goto aB
	}
	gg = dh
aC:
	pq = m.G1
	if pq == 0 {
		goto aD
	}
aE:
	dt = v
	du = gg
	dv = bF
	dw = F
	dx = di
	dy = J
	dz = N
	dA = dj
aF:
	pr = m.G1
	if base.B2i32(pr == 0)|base.B2i32(f == 16) != 0 {
		goto aG
	}
aH:
	p1 = m.G1
	if p1 == 0 {
		goto aI
	}
	gq = dt
aJ:
	gr = gq
	an = du
	gs = dv
	dG = u
	bO = dw
	bP = dx
	bQ = dy
	bR = dz
	bS = dA
aK:
	p3 = m.G1
	if p3 == 0 {
		goto aL
	}
	bT = gr
	bU = gs
aM:
	p6 = m.G1
	if p6 == 0 {
		goto aN
	}
	bV = d
	bW = bT
	dI = bU
	dJ = dG
aO:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(f == 17) != 0 {
		goto aP
	}
aQ:
	dK = bV
	dL = bW
	dM = dI
	dN = dJ
aR:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(f == 18) != 0 {
		goto aS
	}
	gx = dK
aT:
	qc = m.G1
	if qc == 0 {
		goto aU
	}
	dO = gx
	dP = dL
	dQ = an
	dR = dM
	bX = dN
	dS = bO
	dT = bP
	dU = bQ
	dV = bR
	dW = bS
aV:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(f == 19) != 0 {
		goto aW
	}
aX:
	qN = m.G1
	if qN == 0 {
		goto aY
	}
	d2 = dO
aZ:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(f == 20) != 0 {
		goto a0
	}
a1:
	ri = m.G1
	if ri == 0 {
		goto a2
	}
	m.StepsLeft = b
	return
J:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 48
	gM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(D)))
	gO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gR = *(*int32)(unsafe.Add(a, uint32(D)+20))
	gS = *(*int32)(unsafe.Add(a, uint32(D)+24))
	gT = *(*int32)(unsafe.Add(a, uint32(D)+28))
	gU = *(*int32)(unsafe.Add(a, uint32(D)+32))
	gV = *(*int32)(unsafe.Add(a, uint32(D)+36))
	gW = *(*int32)(unsafe.Add(a, uint32(D)+40))
	gX = *(*int32)(unsafe.Add(a, uint32(D)+44))
	gY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = gN
	I = gY
	d4 = gO
	aP = gQ
	T = gP
	ap = gR
	E = gS
	x = gT
	bZ = gU
	A = gV
	y = gW
	t = gX
	goto K
a:
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = s
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn + 4
	ro = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = r
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 48
	m.StepsLeft = b
	return
L:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	f = g5
	goto M
N:
	g7 = m.G0
	d5 = g7 - 192
	m.G0 = d5
	c = d5
	goto O
P:
	b0 = 0
	g9 = m.G1
	if g9 == 2 {
		goto a3
	}
	d8 = b0
	d9 = b0
a4:
	hg = m.G1
	if hg == 2 {
		goto a5
	}
	ea = b0
a6:
	hn = m.G1
	if hn == 0 {
		goto a7
	}
	aQ = d8
	aR = d9
a8:
	hq = m.G1
	if hq == 0 {
		goto a9
	}
	aS = aQ
ba:
	hs = m.G1
	ed = 0
	if base.B2i32(hs == ed)|base.B2i32(ea == ed) != 0 {
		goto bb
	}
	ee = aS
bc:
	b1 = ee
i:
	hv = m.G1
	if hv == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hF = m.G1
	if hF == 1 {
		g = d
		h = I
		i = aP
		j = T
		k = ap
		l = E
		n = x
		o = bZ
		p = A
		q = y
		r = t
		s = 0
		goto a
	}
	e = eg
	goto Q
a3:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 8
	hd = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(d7)))
	hf = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	d8 = he
	d9 = hf
	goto a4
be:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = aS
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = aR
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	eg = 0
	goto j
a5:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	ea = hm
	goto a6
a7:
	ho = m.G0
	eb = ho - 16
	m.G0 = eb
	hp = *(*int32)(unsafe.Add(a, _consts[60]))
	aQ = hp
	aR = eb
	goto a8
a9:
	if aQ == 0 {
		goto bf
	}
	hr = *(*int32)(unsafe.Add(a, _consts[61]))
	if hr == 0 {
		b1 = aQ
		goto i
	}
	m.StepsLeft = b - 1
	ec = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ec
	aS = ec
	goto ba
bf:
	b1 = 28489568
	goto i
bb:
	m.StepsLeft = b - 1
	ht = Fn11087(m, aS)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto be
	}
	ee = ht
	goto bc
bd:
	m.G0 = aR + 16
	eg = b1
	goto j
R:
	aq = 0
	hH = m.G1
	if hH == 2 {
		goto bg
	}
	b2 = I
	eh = aq
	ei = aq
	ej = aq
	b3 = aq
bh:
	hR = m.G1
	if hR == 2 {
		goto bi
	}
	aT = aq
bj:
	hY = m.G1
	if hY == 0 {
		goto bk
	}
	U = b2
	as = eh
	at = ei
	aU = ej
bl:
	h2 = m.G1
	if as != 0 {
		goto bm
	}
	ek = 1
bn:
	if ek != 0 {
		goto bo
	}
	aV = as
bp:
	h7 = m.G1
	if h7 != 0 {
		goto bq
	}
	aW = aU + 12
br:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(aT == 1) != 0 {
		goto bs
	}
	V = aV
bt:
	ib = m.G1
	if ib != 0 {
		goto bu
	}
	b7 = base.B2i32(V == 0)
bv:
	ic = m.G1
	if ic == 0 {
		goto bw
	}
	b8 = U
bx:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(aT == 2) != 0 {
		goto by
	}
	en = b8
bz:
	aX = en
c:
	ij = m.G1
	if ij == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ep = 1
	it = m.G1
	if it == ep {
		g = d
		h = I
		i = aP
		j = T
		k = ap
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = ep
		goto a
	}
	aY = eo
	goto S
bg:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 20
	hL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(ar)))
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	hQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b2 = hM
	eh = hQ
	ei = hN
	ej = hO
	b3 = hP
	goto bh
d:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = cd
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b9
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = cc
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 20
	eo = 0
	goto k
bi:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	aT = hX
	goto bj
bk:
	hZ = m.G0
	b4 = hZ - 16
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = b2
	h0 = *(*int32)(unsafe.Add(a, _consts[62]))
	h1 = *(*int32)(unsafe.Add(a, _consts[63]))
	U = 0
	as = h1
	at = h0
	aU = b4
	goto bl
bm:
	ek = h2
	goto bn
bo:
	h3 = m.G1
	el = 0
	if base.B2i32(h3 == el)|base.B2i32(aT == el) != 0 {
		goto bB
	}
	b5 = as
bC:
	h6 = m.G1
	if h6 == 0 {
		goto bD
	}
bE:
	aV = b5
	goto bp
bB:
	m.StepsLeft = b - 1
	h4 = Fn9884(m, 25220961, 9)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		b9 = U
		ca = as
		cb = at
		cc = b3
		cd = 0
		goto d
	}
	b5 = h4
	goto bC
bD:
	*(*int32)(unsafe.Add(a, _consts[63])) = b5
	goto bE
bq:
	aW = b3
	goto br
bs:
	b6 = 1
	m.StepsLeft = b - 1
	h9 = Fn10952(m, at, aV, b6, aW)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == b6 {
		b9 = U
		ca = aV
		cb = at
		cc = aW
		cd = b6
		goto d
	}
	V = h9
	goto bt
bu:
	b7 = at
	goto bv
bw:
	if b7 != 0 {
		aX = U
		goto c
	}
	if V&3 != 0 {
		aX = U
		goto c
	}
	em = 0
	id = *(*int32)(unsafe.Add(a, uint32(V+4)))
	ie = *(*int32)(unsafe.Add(a, _consts[62]))
	if id != ie {
		aX = em
		goto c
	}
	b8 = em
	goto bx
by:
	m.StepsLeft = b - 1
	ih = Fn7042(m, V)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		b9 = b8
		ca = V
		cb = b7
		cc = aW
		cd = 2
		goto d
	}
	en = ih
	goto bz
bA:
	m.G0 = aU + 16
	eo = aX
	goto k
T:
	if aY != 0 {
		gr = I
		an = aY
		gs = T
		dG = ap
		bO = E
		bP = x
		bQ = A
		bR = y
		bS = t
		goto aK
	}
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ce
	cf = ce
	u = ce
	goto U
V:
	av = 0
	iw = m.G1
	if iw == 2 {
		goto bF
	}
	aZ = u
	a0 = I
	cg = av
	ch = av
	ci = av
	cj = av
bG:
	iH = m.G1
	if iH == 2 {
		goto bH
	}
	ck = av
bI:
	iO = m.G1
	eq = 0
	if base.B2i32(iO == eq)|base.B2i32(ck == eq) != 0 {
		goto bJ
	}
	a1 = ch
bK:
	iR = m.G1
	iS = m.G1
	if iS != 0 {
		goto bL
	}
	er = aZ + 8
	cl = *(*int32)(unsafe.Add(a, uint32(er)))
	es = 28
	et = cl - es
	eu = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	O = cl
	aw = eu
	a2 = et
	cm = er
	ev = base.B2i32(uint32(eu+es) < uint32(et))
bM:
	if ev != 0 {
		goto bN
	}
	ew = 1
bO:
	if ew != 0 {
		goto bP
	}
bQ:
	iW = m.G1
	if iW == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i7 = m.G1
	if i7 == 1 {
		g = d
		h = I
		i = cf
		j = T
		k = u
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 2
		goto a
	}
	co = eG
	goto W
bF:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 24
	iA = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(W)))
	iC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(W)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(W)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aZ = iB
	a0 = iG
	cg = iC
	ch = iD
	ci = iE
	cj = iF
	goto bG
m:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = eF
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(X))) = eA
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = eE
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 24
	eG = 0
	goto l
bH:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	ck = iN
	goto bI
bJ:
	m.StepsLeft = b - 1
	iP = Fn7021(m, a0)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		eA = aZ
		eB = a0
		eC = cg
		eD = ch
		eE = cj
		eF = 0
		goto m
	}
	a1 = iP
	goto bK
bL:
	O = aZ
	aw = a0
	a2 = cg
	cm = cj
	ev = ci
	goto bM
bN:
	ew = iR
	goto bO
bP:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(ck == 1) != 0 {
		goto bS
	}
bT:
	iV = m.G1
	if iV == 0 {
		goto bU
	}
	goto bQ
bS:
	m.StepsLeft = b - 1
	Fn10735(m)
	a = m.M
	b = m.StepsLeft
	ex = 1
	iU = m.G1
	if iU == ex {
		eA = O
		eB = aw
		eC = a2
		eD = a1
		eE = cm
		eF = ex
		goto m
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	ey = 8
	gH = 0
	*(*int64)(unsafe.Add(a, uint32(O-ey))) = gH
	cn = 12
	iX = *(*int32)(unsafe.Add(a, uint32(O+cn)))
	ez = aw + ey
	*(*int32)(unsafe.Add(a, uint32(ez))) = 2040070179
	*(*int64)(unsafe.Add(a, uint32(aw))) = gH
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	*(*int32)(unsafe.Add(a, uint32(O-cn))) = ez
	*(*int32)(unsafe.Add(a, uint32(O-20))) = a1
	*(*int32)(unsafe.Add(a, uint32(O-24))) = aw + cn
	*(*int32)(unsafe.Add(a, uint32(cm))) = a2
	*(*int32)(unsafe.Add(a, uint32(O-16))) = iX
	eG = a1
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = co
	i9 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	ja = *(*int32)(unsafe.Add(a, _consts[64]))
	ax = i9
	a3 = base.B2i32(ja != 1)
	goto Y
Z:
	if a3 != 0 {
		v = I
		z = ax
		cF = a3
		goto ai
	}
	cp = c + 8
	base.MemoryFill(m, cp, int32(0), int32(176))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 2
	a4 = cp
	Y = cp
	goto aa
ab:
	Z = 0
	jd = m.G1
	if jd == 2 {
		goto bV
	}
	ab = a4
	cq = Z
	eH = Z
	eI = Z
	a5 = Z
	a6 = Z
bW:
	jo = m.G1
	if jo == 2 {
		goto bX
	}
	a7 = Z
bY:
	jv = m.G1
	if jv == 0 {
		goto bZ
	}
	a8 = eH
	ay = eI
b0:
	jx = m.G1
	eL = 0
	if base.B2i32(jx == eL)|base.B2i32(a7 == eL) != 0 {
		goto b1
	}
	a9 = cq
b2:
	jA = m.G1
	if jA == 0 {
		goto b3
	}
	az = ab
b4:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(a7 == 1) != 0 {
		goto b5
	}
	ba = a9
b6:
	jE = m.G1
	if jE == 0 {
		goto b7
	}
	cr = a5
	cs = a6
b8:
	jF = m.G1
	if jF == 0 {
		goto b9
	}
ca:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(a7 == 2) != 0 {
		goto cb
	}
cc:
	jI = m.G1
	if jI == 0 {
		goto cd
	}
ce:
	jJ = m.G1
	if jJ != 0 {
		goto cf
	}
	eO = 1
cg:
	eP = eO
ch:
	jK = m.G1
	if jK == 0 {
		goto ci
	}
n:
	jL = m.G1
	if jL == 0 {
		goto cj
	}
o:
	jW = m.G1
	if jW == 1 {
		g = d
		h = a4
		i = ax
		j = Y
		k = u
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 3
		goto a
	}
	goto ac
bV:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 24
	jh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(aa)))
	jj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	jm = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	jn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = ji
	cq = jn
	eH = jj
	eI = jk
	a5 = jl
	a6 = jm
	goto bW
e:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = cx
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = cw
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 24
	goto o
bX:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	a7 = ju
	goto bY
bZ:
	jw = m.G0
	eJ = jw - 16
	m.G0 = eJ
	eK = 0
	base.MemoryFill(m, ab, eK, int32(160))
	a8 = eK
	ay = eJ
	goto b0
b1:
	m.StepsLeft = b - 1
	jy = Fn11504(m)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		ct = ab
		cu = cq
		cv = a5
		cw = a6
		cx = 0
		goto e
	}
	a9 = jy
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9
	az = ab + 8
	goto b4
b5:
	m.StepsLeft = b - 1
	jC = Fn11761(m)
	a = m.M
	b = m.StepsLeft
	eM = 1
	jD = m.G1
	if jD == eM {
		ct = az
		cu = a9
		cv = a5
		cw = a6
		cx = eM
		goto e
	}
	ba = jC
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(az))) = ba
	m.StepsLeft = b - 1
	eN = Fn7026(m)
	a = m.M
	b = m.StepsLeft
	cr = eN + 1
	cs = eN
	goto b8
b9:
	switch cr {
	case 0:
		goto n
	case 1:
		eP = a8
		goto ch
	case 2:
		goto ce
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cs
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5009(m, 25294097, ay)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		ct = az
		cu = ba
		cv = cr
		cw = cs
		cx = 2
		goto e
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	eO = a8
	goto cg
ci:
	m.StepsLeft = b - 1
	Fn11769(m, ba, eP)
	a = m.M
	b = m.StepsLeft
	goto n
cj:
	jM = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	Fn11768(m, jM, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + 16
	goto o
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 1
	eQ = c + 8
	bb = eQ
	aA = eQ
	goto ae
af:
	cy = 0
	jZ = m.G1
	if jZ == 2 {
		goto ck
	}
	cz = 3440
	cA = bb
	cB = 3441
	bc = aA
	eR = cy
	eS = cy
cl:
	ka = m.G1
	if ka == 2 {
		goto cm
	}
	eT = cy
cn:
	kh = m.G1
	if kh == 0 {
		goto co
	}
	cD = eR
	cE = eS
cp:
	kj = m.G1
	eV = 0
	if base.B2i32(kj == eV)|base.B2i32(eT == eV) != 0 {
		goto cq
	}
	eW = bc
cr:
	km = m.G1
	if km == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kw = m.G1
	if kw == 1 {
		g = d
		h = bb
		i = aA
		j = Y
		k = u
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 4
		goto a
	}
	eY = eX
	goto ag
ck:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 24
	j3 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(j3)))
	j4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	j5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	j7 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	j9 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	cz = j4
	cA = j5
	cB = j6
	bc = j7
	eR = j9
	eS = j8
	goto cl
ct:
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = 0
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 4
	ks = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = cD
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 24
	eX = 0
	goto p
cm:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	eT = kg
	goto cn
co:
	ki = m.G0
	cC = ki - 16
	m.G0 = cC
	m.StepsLeft = b - 1
	eU = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = eU
	cD = eU
	cE = cC
	goto cp
cq:
	m.StepsLeft = b - 1
	kk = Fn5193(m, cD, cz, cA, cB, bc)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		goto ct
	}
	eW = kk
	goto cr
cs:
	m.G0 = cE + 16
	eX = eW
	goto p
ah:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	e0 = base.B2i32(eZ != 2)
	if eZ != 2 {
		dO = d
		dP = e0
		dQ = aA
		dR = Y
		bX = u
		dS = E
		dT = x
		dU = A
		dV = y
		dW = t
		goto aV
	}
	ky = *(*int32)(unsafe.Add(a, uint32(c)+176))
	dt = e0
	du = ky
	dv = Y
	dw = E
	dx = x
	dy = A
	dz = y
	dA = t
	goto aF
aj:
	cG = 0
	kA = m.G1
	if kA == 2 {
		goto cu
	}
	cH = cG
	cI = cG
cv:
	kH = m.G1
	if kH == 2 {
		goto cw
	}
	cJ = cG
cx:
	kO = m.G1
	e2 = 0
	if base.B2i32(kO == e2)|base.B2i32(cJ == e2) != 0 {
		goto cy
	}
	cK = cI
cz:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(cJ == 1) != 0 {
		goto cA
	}
	bd = cH
cB:
	kU = m.G1
	if kU == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k6 = m.G1
	if k6 == 1 {
		g = d
		h = v
		i = z
		j = cF
		k = u
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 5
		goto a
	}
	K = e9
	goto ak
cu:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 8
	kE = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(e1)))
	kG = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	cH = kF
	cI = kG
	goto cv
r:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = e7
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = cH
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = e6
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 8
	e9 = 0
	goto q
cw:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	cJ = kN
	goto cx
cy:
	m.StepsLeft = b - 1
	kP = Fn7914(m)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		e6 = cI
		e7 = 0
		goto r
	}
	cK = kP
	goto cz
cA:
	m.StepsLeft = b - 1
	kS = Fn5552(m, 0, 16, 27861244)
	a = m.M
	b = m.StepsLeft
	e3 = 1
	kT = m.G1
	if kT == e3 {
		e6 = cK
		e7 = e3
		goto r
	}
	bd = kS
	goto cB
cC:
	e4 = bd + 20
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(bd+16))))
	if kV&1 != 0 {
		goto cD
	}
	kW = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = kW
cE:
	*(*int32)(unsafe.Add(a, uint32(e5))) = cK
	e9 = bd
	goto q
cD:
	e5 = e4
	goto cE
al:
	af = 0
	k8 = m.G1
	if k8 == 2 {
		goto cF
	}
	L = K
	cL = af
	cM = af
	aC = af
	fa = af
cG:
	li = m.G1
	if li == 2 {
		goto cH
	}
	cN = af
cI:
	lp = m.G1
	if lp != 0 {
		goto cJ
	}
	ag = base.B2i32(L == 0)
cK:
	lq = m.G1
	if lq == 0 {
		goto cL
	}
	fd = af
	be = aC
	bf = ag
cM:
	ls = m.G1
	if ls == 0 {
		goto cN
	}
cO:
	lt = m.G1
	ff = 0
	if base.B2i32(lt == ff)|base.B2i32(cN == ff) != 0 {
		goto cP
	}
cQ:
	lv = m.G1
	if lv == 0 {
		goto cR
	}
cS:
	lw = m.G1
	if lw == 0 {
		goto cT
	}
	bg = be
	bh = bf
f:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(cN == 1) != 0 {
		goto cU
	}
cV:
	lC = m.G1
	if lC == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	lM = m.G1
	if lM == 1 {
		g = d
		h = v
		i = z
		j = K
		k = u
		l = E
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 6
		goto a
	}
	cP = fm
	goto am
cF:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 20
	lc = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(aB)))
	le = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	L = ld
	cL = le
	cM = lf
	aC = lh
	fa = lg
	goto cG
t:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = fl
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 4
	lI = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = L
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fk
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = fj
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 20
	fm = 0
	goto s
cH:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 4
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	cN = lo
	goto cI
cJ:
	ag = fa
	goto cK
cL:
	if ag != 0 {
		bg = aC
		bh = ag
		goto f
	}
	if L&3 != 0 {
		bg = aC
		bh = ag
		goto f
	}
	lr = *(*int32)(unsafe.Add(a, uint32(L)))
	if lr&31 != 12 {
		bg = aC
		bh = ag
		goto f
	}
	fb = *(*int32)(unsafe.Add(a, uint32(L+16)))
	fc = fb & -2
	fd = fc
	be = fb
	bf = fc
	goto cM
cN:
	cO = fd
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == 27861244 {
		goto cS
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cO+52)))
	if fe != 0 {
		cO = fe
		goto cX
	}
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn5019(m, bf, 27861244)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		fj = be
		fk = bf
		fl = 0
		goto t
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	fg = L + 20
	if be&1 != 0 {
		goto cY
	}
	lx = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = lx
cZ:
	ly = *(*int32)(unsafe.Add(a, uint32(fh)))
	m.StepsLeft = b - 1
	lz = Fn7915(m, ly, cL, cM)
	a = m.M
	b = m.StepsLeft
	fm = L
	goto s
cY:
	fh = fg
	goto cZ
cU:
	m.StepsLeft = b - 1
	Fn5020(m, L, 25217089)
	a = m.M
	b = m.StepsLeft
	fi = 1
	lB = m.G1
	if lB == fi {
		fj = bg
		fk = bh
		fl = fi
		goto t
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cQ = 0
	lO = m.G1
	if lO == 2 {
		goto c0
	}
	bj = K
	aE = v
	fn = cQ
	cR = cQ
c1:
	lX = m.G1
	if lX == 2 {
		goto c2
	}
	cS = cQ
c3:
	l6 = m.G1
	if l6 == 0 {
		goto c4
	}
	w = fn
c5:
	l8 = m.G1
	fp = 0
	if base.B2i32(l8 == fp)|base.B2i32(cS == fp) != 0 {
		goto c6
	}
	cT = cR
c7:
	mb = m.G1
	if mb == 0 {
		goto c8
	}
	cV = bj
	bk = aE
c9:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(cS == 1) != 0 {
		goto da
	}
	fv = bk
db:
	ml = m.G1
	if ml == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mv = m.G1
	if mv == 1 {
		g = d
		h = v
		i = z
		j = K
		k = u
		l = cP
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 7
		goto a
	}
	F = fA
	goto ao
c0:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 16
	lS = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(bi)))
	lU = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = lT
	aE = lW
	fn = lU
	cR = lV
	goto c1
v:
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = fz
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 4
	mr = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = fw
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = fy
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 16
	fA = 0
	goto u
c2:
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	cS = l5
	goto c3
c4:
	l7 = m.G0
	fo = l7 - 96
	m.G0 = fo
	w = fo
	goto c5
c6:
	m.StepsLeft = b - 1
	l9 = Fn8982(m, aE)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		fw = bj
		fx = aE
		fy = cR
		fz = 0
		goto v
	}
	cT = l9
	goto c7
c8:
	fq = 0
	base.MemoryFill(m, w+4, fq, int32(72))
	m.StepsLeft = b - 1
	mc = Fn12277(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	md = Fn12276(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	me = Fn12280(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mf = Fn12279(m)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(w)+60)) = -9223372036854775800
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 30
	fr = -1
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = fr
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = fr
	mg = *(*int32)(unsafe.Add(a, _consts[65]))
	mh = *(*int32)(unsafe.Add(a, uint32(mg+540)))
	if mc != md {
		goto dd
	}
	cU = fq
de:
	if me == mf {
		goto df
	}
	fs = cU | 2048
dg:
	*(*uint16)(unsafe.Add(a, uint32(w)+72)) = uint16(fs)
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = mh
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = cT
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = aE
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = w + 4
	ft = w + 76
	cV = ft
	bk = ft
	goto c9
dd:
	cU = 1024
	goto de
df:
	fs = cU
	goto dg
da:
	m.StepsLeft = b - 1
	mj = Fn5194(m, 4230, cV, 4231, bk)
	a = m.M
	b = m.StepsLeft
	fu = 1
	mk = m.G1
	if mk == fu {
		fw = cV
		fx = bk
		fy = cT
		fz = fu
		goto v
	}
	fv = mj
	goto db
dc:
	m.G0 = w + 96
	fA = fv
	goto u
ap:
	bm = 0
	mx = m.G1
	if mx == 2 {
		goto dh
	}
	B = F
	fB = bm
	ah = bm
	fC = bm
di:
	mG = m.G1
	if mG == 2 {
		goto dj
	}
	cW = bm
dk:
	mN = m.G1
	if mN == 0 {
		goto dl
	}
	ai = fB
	R = fC
dm:
	mO = m.G1
	if mO == 0 {
		goto dn
	}
	cX = ai
	aF = ah
	aG = R
do:
	mQ = m.G1
	if mQ == 0 {
		goto dp
	}
	cZ = cX
dq:
	mR = m.G1
	fF = 0
	if base.B2i32(mR == fF)|base.B2i32(cW == fF) != 0 {
		goto dr
	}
ds:
	mT = m.G1
	if mT == 0 {
		goto dt
	}
	fG = cZ
du:
	mU = m.G1
	if mU == 0 {
		goto dv
	}
	fI = B
	fJ = fG
dw:
	c1 = fI
	bp = fJ
	c2 = aF
	c3 = aG
w:
	mW = m.G1
	if mW == 0 {
		goto dx
	}
	aH = c1
	bq = bp
	br = c2
	bs = c3
g:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(cW == 1) != 0 {
		goto dy
	}
dz:
	mZ = m.G1
	if mZ == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m9 = m.G1
	if m9 == 1 {
		g = d
		h = v
		i = z
		j = K
		k = u
		l = F
		n = x
		o = e
		p = A
		q = y
		r = t
		s = 8
		goto a
	}
	J = fQ
	goto aq
dh:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 16
	mB = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(bn)))
	mD = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	B = mC
	fB = mD
	ah = mF
	fC = mE
	goto di
y:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = fP
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 4
	m5 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = fL
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = fN
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 16
	fQ = 0
	goto x
dj:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	cW = mM
	goto dk
dl:
	ai = 0
	R = base.B2i32(B == 2)
	goto dm
dn:
	if R != 0 {
		c1 = B
		bp = ai
		c2 = ah
		c3 = R
		goto w
	}
	if B == 0 {
		aH = B
		bq = ai
		br = ah
		bs = R
		goto g
	}
	if B&3 != 0 {
		aH = B
		bq = ai
		br = ah
		bs = R
		goto g
	}
	mP = *(*int32)(unsafe.Add(a, uint32(B)))
	if mP&31 != 12 {
		aH = B
		bq = ai
		br = ah
		bs = R
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B+16)))
	fE = fD & -2
	cX = fE
	aF = fD
	aG = fE
	goto do
dp:
	bo = cX
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo == 27861308 {
		fG = bo
		goto du
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bo+52)))
	if cY != 0 {
		bo = cY
		goto dB
	}
	cZ = cY
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn5019(m, aG, 27861308)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		fL = B
		fM = cZ
		fN = aF
		fO = aG
		fP = 0
		goto y
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	fH = B + 20
	c0 = aF & 1
	if c0 != 0 {
		c1 = c0
		bp = fH
		c2 = aF
		c3 = aG
		goto w
	}
	mV = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = c0
	fJ = mV
	goto dw
dx:
	fQ = bp
	goto x
dy:
	m.StepsLeft = b - 1
	Fn5020(m, aH, 25305936)
	a = m.M
	b = m.StepsLeft
	fK = 1
	mY = m.G1
	if mY == fK {
		fL = aH
		fM = bq
		fN = br
		fO = bs
		fP = fK
		goto y
	}
	goto dz
dA:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fR = 0
	nb = m.G1
	if nb == 2 {
		goto dC
	}
	bu = 25331392
	S = 16
	fS = fR
dD:
	nj = m.G1
	if nj == 2 {
		goto dE
	}
	bv = fR
dF:
	nq = m.G1
	if nq == 0 {
		goto dG
	}
	C = fS
dH:
	ns = m.G1
	if ns == 0 {
		goto dI
	}
	c6 = bu
dJ:
	nt = m.G1
	fU = 0
	if base.B2i32(nt == fU)|base.B2i32(bv == fU) != 0 {
		goto dK
	}
dL:
	nv = m.G1
	if nv == 0 {
		goto dM
	}
	bw = c6
z:
	nw = m.G1
	if nw == 0 {
		goto dN
	}
	bx = bw
dO:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(bv == 1) != 0 {
		goto dP
	}
	c7 = bx
dQ:
	nC = m.G1
	if nC == 0 {
		goto dR
	}
	by = c7
	c8 = S
dS:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(bv == 2) != 0 {
		goto dT
	}
	fW = by
dU:
	nG = m.G1
	if nG == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nQ = m.G1
	if nQ == 1 {
		g = d
		h = v
		i = z
		j = K
		k = u
		l = F
		n = x
		o = e
		p = J
		q = y
		r = t
		s = 9
		goto a
	}
	N = fX
	goto as
dC:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 12
	nf = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(c4)))
	nh = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	bu = ng
	S = ni
	fS = nh
	goto dD
h:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = db
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = c9
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = C
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 12
	fX = 0
	goto A
dE:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	bv = np
	goto dF
dG:
	nr = m.G0
	c5 = nr - 32
	m.G0 = c5
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = 1610612736
	C = c5
	goto dH
dI:
	if bu != 0 {
		bw = bu
		goto z
	}
	fT = 25403579
	if S == 0 {
		bw = fT
		goto z
	}
	c6 = fT
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn5015(m, 25298578, 755, 25209196, 25341829)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		c9 = c6
		da = S
		db = 0
		goto h
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = S
	nx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = nx
	ny = 0
	*(*uint16)(unsafe.Add(a, uint32(C)+30)) = uint16(ny)
	bx = C + 4
	goto dO
dP:
	m.StepsLeft = b - 1
	nA = Fn9416(m, bx)
	a = m.M
	b = m.StepsLeft
	fV = 1
	nB = m.G1
	if nB == fV {
		c9 = bx
		da = S
		db = fV
		goto h
	}
	c7 = nA
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = c7
	by = C + 4
	c8 = C + 30
	goto dS
dT:
	m.StepsLeft = b - 1
	nE = Fn9390(m, 28506928, by, c8)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		c9 = by
		da = c8
		db = 2
		goto h
	}
	fW = nE
	goto dU
dV:
	m.G0 = C + 32
	fX = fW
	goto A
at:
	m.StepsLeft = b - 1
	nS = Fn5914(m, z, v)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		g = d
		h = v
		i = z
		j = K
		k = u
		l = F
		n = x
		o = e
		p = J
		q = N
		r = t
		s = 10
		goto a
	}
	aI = nS
	goto au
av:
	aj = x
	goto aw
ax:
	fY = nU
	goto ay
az:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(f == 11) != 0 {
		goto dW
	}
	ak = aI
dX:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(f == 12) != 0 {
		goto dY
	}
	aJ = aj
dZ:
	oy = m.G1
	if base.B2i32(oy == 0)|base.B2i32(f == 13) != 0 {
		goto d0
	}
	bE = t
d1:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(f == 14) != 0 {
		goto d2
	}
	f9 = z
d3:
	dh = f9
	bF = ak
	di = aJ
	dj = bE
	goto aA
dW:
	fZ = 2
	f0 = 0
	nX = m.G1
	if nX == fZ {
		goto d4
	}
	bA = fZ
	bB = v
	bC = 1
	dd = f0
d5:
	n6 = m.G1
	if n6 == 2 {
		goto d6
	}
	de = f0
d7:
	od = m.G1
	f1 = 0
	if base.B2i32(od == f1)|base.B2i32(de == f1) != 0 {
		goto d8
	}
	df = dd
d9:
	if bC != 0 {
		goto ea
	}
	f2 = 1
eb:
	og = m.G1
	if og != 0 {
		goto ec
	}
	dg = f2
ed:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(de == 1) != 0 {
		goto ee
	}
	f4 = bA
ef:
	ok = m.G1
	if ok == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ou = m.G1
	if ou == 1 {
		g = d
		h = v
		i = z
		j = aI
		k = u
		l = F
		n = aj
		o = e
		p = J
		q = N
		r = t
		s = 11
		goto a
	}
	ak = f8
	goto dX
d4:
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 - 16
	n1 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(n1)))
	n2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	n3 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	n4 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	n5 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = n2
	bB = n5
	bC = n3
	dd = n4
	goto d5
C:
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(om))) = f7
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 4
	oq = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = f6
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 16
	f8 = 0
	goto B
d6:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 4
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	de = oc
	goto d7
d8:
	m.StepsLeft = b - 1
	oe = Fn4506(m, bB)
	a = m.M
	b = m.StepsLeft
	of = m.G1
	if of == 1 {
		f5 = bC
		f6 = dd
		f7 = 0
		goto C
	}
	df = oe
	goto d9
ea:
	f2 = 2
	goto eb
ec:
	dg = bC
	goto ed
ee:
	m.StepsLeft = b - 1
	oi = Fn5365(m, bA, bB, df, dg)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	oj = m.G1
	if oj == f3 {
		f5 = dg
		f6 = df
		f7 = f3
		goto C
	}
	f4 = oi
	goto ef
eg:
	f8 = f4
	goto B
dY:
	m.StepsLeft = b - 1
	ow = Fn9411(m, v)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		g = d
		h = v
		i = z
		j = ak
		k = u
		l = F
		n = aj
		o = e
		p = J
		q = N
		r = t
		s = 12
		goto a
	}
	aJ = ow
	goto dZ
d0:
	m.StepsLeft = b - 1
	oz = Fn9411(m, ak)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		g = d
		h = v
		i = z
		j = ak
		k = u
		l = F
		n = aJ
		o = e
		p = J
		q = N
		r = t
		s = 13
		goto a
	}
	bE = oz
	goto d1
d2:
	m.StepsLeft = b - 1
	oC = Fn5930(m, z, aJ, bE)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		g = d
		h = v
		i = z
		j = ak
		k = u
		l = F
		n = aJ
		o = e
		p = J
		q = N
		r = bE
		s = 14
		goto a
	}
	f9 = oC
	goto d3
aB:
	aK = 0
	oF = m.G1
	if oF == 2 {
		goto eh
	}
	aL = F
	dk = N
	bG = v
	dl = bF
	dm = aK
	dn = aK
	do = aK
	dp = aK
ei:
	oS = m.G1
	if oS == 2 {
		goto ej
	}
	aM = aK
ek:
	oZ = m.G1
	ga = 0
	if base.B2i32(oZ == ga)|base.B2i32(aM == ga) != 0 {
		goto el
	}
	dq = dn
em:
	o2 = m.G1
	if o2 == 0 {
		goto en
	}
	aN = dq
	al = do
	aO = dp
eo:
	o4 = m.G1
	if o4 == 0 {
		goto ep
	}
	bH = aN
eq:
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(aM == 1) != 0 {
		goto er
	}
	bI = bH
es:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(aM == 2) != 0 {
		goto et
	}
eu:
	dr = bI
D:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(aM == 3) != 0 {
		goto ev
	}
	ge = aL
ew:
	pf = m.G1
	if pf == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	pp = m.G1
	if pp == 1 {
		g = d
		h = v
		i = dh
		j = bF
		k = u
		l = F
		n = di
		o = e
		p = J
		q = N
		r = dj
		s = 15
		goto a
	}
	gg = gf
	goto aC
eh:
	oG = m.G2
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI - 32
	oJ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oK = *(*int32)(unsafe.Add(a, uint32(P)))
	oL = *(*int32)(unsafe.Add(a, uint32(P)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(P)+12))
	oN = *(*int32)(unsafe.Add(a, uint32(P)+16))
	oO = *(*int32)(unsafe.Add(a, uint32(P)+20))
	oP = *(*int32)(unsafe.Add(a, uint32(P)+24))
	oQ = *(*int32)(unsafe.Add(a, uint32(P)+28))
	oR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aL = oK
	dk = oR
	bG = oL
	dl = oM
	dm = oN
	dn = oO
	do = oP
	dp = oQ
	goto ei
b:
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = bM
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk + 4
	pl = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = dm
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bJ
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = bL
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po + 32
	gf = 0
	goto E
ej:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 4
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	aM = oY
	goto ek
el:
	m.StepsLeft = b - 1
	o0 = Fn9066(m, aL)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		bJ = dn
		bK = do
		bL = dp
		bM = 0
		goto b
	}
	dq = o0
	goto em
en:
	gb = *(*int32)(unsafe.Add(a, uint32(dq+16)))
	m.StepsLeft = b - 1
	o3 = Fn10137(m)
	a = m.M
	b = m.StepsLeft
	aN = gb
	al = o3
	aO = base.B2i32(gb < 0)
	goto eo
ep:
	if aO != 0 {
		dr = aN
		goto D
	}
	if al&-3 == 0 {
		dr = aN
		goto D
	}
	m.StepsLeft = b - 1
	o5 = Fn10216(m)
	a = m.M
	b = m.StepsLeft
	if o5&8 != 0 {
		goto ey
	}
	gc = aN
ez:
	bH = gc
	goto eq
ey:
	gc = 0
	goto ez
er:
	m.StepsLeft = b - 1
	o7 = Fn10225(m, bH)
	a = m.M
	b = m.StepsLeft
	gd = 1
	o8 = m.G1
	if o8 == gd {
		bJ = bH
		bK = al
		bL = aO
		bM = gd
		goto b
	}
	bI = o7
	goto es
et:
	m.StepsLeft = b - 1
	pa = Fn5930(m, al, bG, bI)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		bJ = bI
		bK = al
		bL = aO
		bM = 2
		goto b
	}
	goto eu
ev:
	ds = 0
	m.StepsLeft = b - 1
	pd = Fn7028(m, aL, dk, bG, dl, ds, dm, ds, ds, 28471632, 2)
	a = m.M
	b = m.StepsLeft
	pe = m.G1
	if pe == 1 {
		bJ = dr
		bK = al
		bL = aO
		bM = 3
		goto b
	}
	ge = pd
	goto ew
ex:
	gf = ge
	goto E
aD:
	m.StepsLeft = b - 1
	Fn7311(m, J)
	a = m.M
	b = m.StepsLeft
	goto aE
aG:
	bN = 0
	ps = m.G1
	if ps == 2 {
		goto eA
	}
	am = u
	gh = bN
	gi = bN
eB:
	pA = m.G1
	if pA == 2 {
		goto eC
	}
	gj = bN
eD:
	pH = m.G1
	if pH == 0 {
		goto eE
	}
	dC = gh
	dD = gi
	gl = bN
eF:
	pL = m.G1
	if pL == 0 {
		goto eG
	}
	dE = am
eH:
	pN = m.G1
	gm = 0
	if base.B2i32(pN == gm)|base.B2i32(gj == gm) != 0 {
		goto eI
	}
F:
	pQ = m.G1
	if pQ == 0 {
		goto eJ
	}
G:
	p0 = m.G1
	if p0 == 1 {
		g = d
		h = dt
		i = du
		j = dv
		k = u
		l = dw
		n = dx
		o = e
		p = dy
		q = dz
		r = dA
		s = 16
		goto a
	}
	goto aH
eA:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 12
	pw = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(pw)))
	px = *(*int32)(unsafe.Add(a, uint32(dB)))
	py = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	am = px
	gh = pz
	gi = py
	goto eB
eK:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = gn
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 4
	pW = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dE
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = dC
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 12
	goto G
eC:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 4
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	gj = pG
	goto eD
eE:
	pI = *(*int32)(unsafe.Add(a, uint32(am+16)))
	pJ = *(*int32)(unsafe.Add(a, uint32(am+20)))
	gk = am + 8
	pK = *(*int32)(unsafe.Add(a, uint32(gk)))
	dC = pK
	dD = gk
	gl = base.B2i32(pI&(pJ^-1) == 0)
	goto eF
eG:
	if gl != 0 {
		goto F
	}
	pM = *(*int32)(unsafe.Add(a, uint32(am+28)))
	dE = pM
	goto eH
eI:
	gn = 0
	m.StepsLeft = b - 1
	pO = Fn9968(m, dE, gn)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		goto eK
	}
	goto F
eJ:
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 28
	goto G
aI:
	gp = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gp
	p2 = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = p2
	goto aJ
aL:
	p4 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	gt = *(*int32)(unsafe.Add(a, uint32(p4+12)))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(gt+22))))
	bT = gt
	bU = base.B2i32(p5&16 == 0)
	goto aM
aN:
	if bU != 0 {
		dK = d
		dL = bT
		dM = bU
		dN = dG
		goto aR
	}
	gu = 8
	dH = *(*int32)(unsafe.Add(a, uint32(d+gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(dH+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gw
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gv
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dH
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gw
	bV = c + gu
	bW = bT + 16
	dI = gv
	dJ = dH
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn11396(m, bV, bW, 0)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		g = bV
		h = bW
		i = an
		j = dI
		k = dJ
		l = bO
		n = bP
		o = e
		p = bQ
		q = bR
		r = bS
		s = 17
		goto a
	}
	goto aQ
aS:
	m.StepsLeft = b - 1
	qa = Fn11080(m, an, e)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		g = dK
		h = dL
		i = an
		j = dM
		k = dN
		l = bO
		n = bP
		o = e
		p = bQ
		q = bR
		r = bS
		s = 18
		goto a
	}
	gx = qa
	goto aT
aU:
	m.G0 = c + 192
	m.StepsLeft = b
	return
aW:
	bY = 0
	qe = m.G1
	if qe == 2 {
		goto eL
	}
	ao = bX
	gy = bY
	gz = bY
eM:
	qm = m.G1
	if qm == 2 {
		goto eN
	}
	gA = bY
eO:
	qt = m.G1
	if qt == 0 {
		goto eP
	}
	dY = gy
	dZ = gz
	gC = bY
eQ:
	qx = m.G1
	if qx == 0 {
		goto eR
	}
	d0 = ao
eS:
	qz = m.G1
	gD = 0
	if base.B2i32(qz == gD)|base.B2i32(gA == gD) != 0 {
		goto eT
	}
H:
	qC = m.G1
	if qC == 0 {
		goto eU
	}
I:
	qM = m.G1
	if qM == 1 {
		g = dO
		h = dP
		i = dQ
		j = dR
		k = bX
		l = dS
		n = dT
		o = e
		p = dU
		q = dV
		r = dW
		s = 19
		goto a
	}
	goto aX
eL:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 12
	qi = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(dX)))
	qk = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	ql = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	ao = qj
	gy = ql
	gz = qk
	goto eM
eV:
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = gE
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 4
	qI = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = dY
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 12
	goto I
eN:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 4
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	gA = qs
	goto eO
eP:
	qu = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	qv = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	gB = ao + 8
	qw = *(*int32)(unsafe.Add(a, uint32(gB)))
	dY = qw
	dZ = gB
	gC = base.B2i32(qu&(qv^-1) == 0)
	goto eQ
eR:
	if gC != 0 {
		goto H
	}
	qy = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	d0 = qy
	goto eS
eT:
	gE = 0
	m.StepsLeft = b - 1
	qA = Fn9968(m, d0, gE)
	a = m.M
	b = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		goto eV
	}
	goto H
eU:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dY + 28
	goto I
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 188
	qO = *(*int32)(unsafe.Add(a, uint32(c)+180))
	d2 = qO
	goto aZ
a0:
	qQ = m.G1
	if qQ == 2 {
		goto eW
	}
	d3 = d2
eX:
	qX = m.G1
	qY = m.G1
	if qY == 2 {
		goto eY
	}
	gF = 0
eZ:
	if base.B2i32(qX == 0)|base.B2i32(gF == 0) != 0 {
		goto e0
	}
e1:
	q6 = m.G1
	if q6 == 0 {
		goto e2
	}
e3:
	rh = m.G1
	if rh == 1 {
		g = d2
		h = dP
		i = dQ
		j = dR
		k = bX
		l = dS
		n = dT
		o = e
		p = dU
		q = dV
		r = dW
		s = 20
		goto a
	}
	goto a1
eW:
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT - 4
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	d3 = qW
	goto eX
e4:
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = 0
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	gG = 4
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + gG
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = d3
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg + gG
	goto e3
eY:
	qZ = m.G2
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = q1 - 4
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	gF = q4
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn5174(m, d3, 6, 10)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		goto e4
	}
	goto e1
e2:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7192(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, c1, c2, c3, c4, c5, z, c6, c7, c8, c9, da, db, dc, dd, de int32
	var b, bv, bw, bx, by, bz, f, d, e, df, dg, dh, di, dj, dk, dl int32
	var l, dm, dn, bA, bB, n, aO, g, do, an, P, bC, dp, bD, dq, aP int32
	var bE, dr, ds, bF, ao, h, i, dt, du, dv, C, dw, bG, aQ, dx, dy int32
	var dz, dA, dB, ap, dC, dD, dE, dF, aq, aR, aS, aT, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, bH, bI, dO, dP, bJ, dQ, dR, dS, dT, dU, dV, dW int32
	var ar, dX, dY, dZ, bK, d0, j, d1, bL, bM, d2, bN, R, d3, bO, bP int32
	var aU, d4, bQ, d5, S, aV, d6, bR, aW, as, k, d7, bS, bT, d8, aX int32
	var d9, ea, eb, ec, ed, aY, ee, ef, eg, T, bU, bV, eh, ei, ej, ek int32
	var el, em, en, bW, eo, bX, ep, at, au, eq, bY, aZ, er, es, F, et int32
	var a0, bZ, eu, b0, b1, ev, ew, ex, ey, ez, eA, a1, eB, eC, eD, b2 int32
	var b3, eE, b4, eF, eG, b5, av, b6, G, eH, eI, aw, D, eJ, eK, eL int32
	var eM, eN, eO, ax, eP, eQ, eR, eS, ay, a2, a3, a4, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, b7, b8, e1, e2, b9, e3, e4, e5, e6, e7, e8, e9 int32
	var az, fa, fb, fc, ca, fd, E, fe, cb, ff, fg, aA, fh, a5, fi, fj int32
	var fk, fl, fm, cc, fn, fo, aB, cd, fp, fq, fr, fs, ft, fu, fv, ce int32
	var fw, cf, H, cg, fx, fy, fz, ch, fA, fB, a6, fC, ci, fD, fE, fF int32
	var fG, fH, fI, fJ, cj, fK, fL, fM, ck, fN, cl, fO, a7, U, fP, cm int32
	var fQ, cn, co, A, aC, aD, aE, aF, V, aG, fR, cp, fS, cq, fT, fU int32
	var a8, fV, fW, cr, aH, a9, fX, cs, fY, fZ, ct, cu, cv, f0, f1, cw int32
	var cx, ba, bb, W, aI, bc, aJ, aK, f2, cy, bd, be, cz, f3, f4, X int32
	var o, I, J, K, L, N, O, f5, cA, cB, cC, bf, f6, f7, f8, cD int32
	var Y, Z, aa, ab, ac, ad, ae, Q, f9, cE, bg, bh, bi, bj, bk, bl int32
	var bm, ga, gb, aL, gc, gd, ge, af, ag, ah, ai, aj, ak, al, am, gf int32
	var cF, gg, gh, gi, gj, gk, gl, gm, cG, gn, gp, gq, gr, gs, gt, gu int32
	var cH, gv, gw, bn, gx, cI, cJ, gy, gz, gA, gB, gC, gD, gE, cK, gF int32
	var gG, gH, gI, gJ, gK, gL, cL, bo, cM, bp, bq, br, bs, bt, gM, gN int32
	var aM, aN, gO, gP, gQ, cN, cO, cP, cQ, cR, cS, cT, cU, gR, cV, gS int32
	var gT, gU, gV, gW, gX, gY, cW, gZ, g0, g1, g2, g3, g4, g5, cX, g6 int32
	var g7, bu, g8, cY, cZ, g9, ha, hb, hc, hd, he, hf, c0, hg, hh, hi int32
	var hj, hk, hl, hm, p, q, r, s, t, u, v, w, x, hn, ho, hp int32
	var hq, hr, hs, B, ht, hu, hv int32
	y = 0
	c1 = m.G1
	if c1 == 2 {
		goto m
	}
	b = l0
	bv = y
	bw = y
	bx = y
	by = y
	bz = y
	f = y
	d = y
	e = y
n:
	df = m.G1
	if df == 2 {
		goto o
	}
	l = y
p:
	dm = m.G1
	if dm == 0 {
		goto q
	}
	n = bv
	aO = bw
	g = bz
r:
	do = m.G1
	if do == 0 {
		goto s
	}
	ao = aO
	h = bx
	i = by
t:
	dt = m.G1
	if dt == 0 {
		goto u
	}
	C = ao
v:
	dw = m.G1
	bG = 0
	if base.B2i32(dw == bG)|base.B2i32(l == bG) != 0 {
		goto w
	}
	j = n
x:
	d1 = m.G1
	if d1 == 0 {
		goto y
	}
	S = j
	aV = C
z:
	d6 = m.G1
	if d6 == 0 {
		goto A
	}
	as = aV
	k = h
B:
	d7 = m.G1
	if d7|as == 0 {
		goto C
	}
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	b4 = i
E:
	eF = m.G1
	if eF == 0 {
		goto F
	}
	b5 = S
G:
	av = b5
	b6 = as
	G = b4
H:
	eH = m.G1
	if eH == 0 {
		goto I
	}
	aw = b6
	D = f
J:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(l == 2) != 0 {
		goto K
	}
	E = av
L:
	fe = m.G1
	if fe == 0 {
		goto M
	}
	aA = aw
N:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(l == 3) != 0 {
		goto O
	}
	cl = aA
P:
	fO = m.G1
	if fO == 0 {
		goto Q
	}
	A = E
	aC = cl
	aD = k
	aE = G
	aF = D
	V = d
	aG = e
R:
	fR = m.G1
	if aC != 0 {
		goto S
	}
	cp = 1
T:
	if cp != 0 {
		goto U
	}
	aH = aE
	a9 = V
V:
	fX = m.G1
	if fX == 0 {
		goto W
	}
	cw = aC
	cx = aD
X:
	ba = A
	bb = cw
	W = cx
	aI = aH
	bc = aF
	aJ = a9
	aK = aG
f:
	f2 = m.G1
	if f2 == 0 {
		goto Y
	}
	X = b
	o = ba
	I = bb
	J = W
	K = aI
	L = bc
	N = aJ
	O = aK
b:
	f5 = m.G1
	if f5 == 0 {
		goto Z
	}
	bf = X
aa:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(l == 5) != 0 {
		goto ab
	}
	cD = bf
ac:
	Y = o
	Z = I
	aa = J
	ab = K
	ac = L
	ad = N
	ae = O
	Q = cD
c:
	f9 = m.G1
	if f9 == 0 {
		goto ad
	}
	cE = Q
	bg = Y
	bh = Z
	bi = aa
	bj = ab
	bk = ac
	bl = ad
	bm = ae
ae:
	ga = m.G1
	if ga == 0 {
		goto af
	}
	aL = cE
ag:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(l == 6) != 0 {
		goto ah
	}
ai:
	ge = m.G1
	if ge == 0 {
		goto aj
	}
	af = aL
	ag = bg
	ah = bh
	ai = bi
	aj = bj
	ak = bk
	al = bl
	am = bm
d:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(l == 7) != 0 {
		goto ak
	}
al:
	gL = m.G1
	if gL == 0 {
		goto am
	}
	cL = af
	bo = ag
	cM = ah
	bp = ai
	bq = aj
	br = ak
	bs = al
	bt = am
an:
	gM = m.G1
	if gM == 0 {
		goto ao
	}
	aM = cL
	aN = cM
ap:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(l == 8) != 0 {
		goto aq
	}
ar:
	gQ = m.G1
	if gQ == 0 {
		goto as
	}
	cN = aM
	cO = bo
	cP = aN
	cQ = bp
	cR = bq
	cS = br
	cT = bs
	cU = bt
at:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(l == 9) != 0 {
		goto au
	}
av:
	hm = m.G1
	if hm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 36
	c5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	da = *(*int32)(unsafe.Add(a, uint32(z)+20))
	db = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+32))
	de = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b = c6
	bv = de
	bw = c7
	bx = c8
	by = da
	bz = c9
	f = db
	d = dc
	e = dd
	goto n
a:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = x
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = w
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 36
	m.StepsLeft = c
	return 0
o:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	l = dl
	goto p
q:
	dn = m.G0
	bA = dn - 32
	m.G0 = bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	n = bB
	aO = base.B2i32(bB == 0)
	g = bA
	goto r
s:
	if aO != 0 {
		goto e
	}
	if n&3 != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if an&31 != 5 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bC = *(*int32)(unsafe.Add(a, uint32(n+12)))
	dp = base.B2i32(bC <= P)
	if bC <= P {
		af = b
		ag = n
		ah = dp
		ai = an
		aj = P
		ak = f
		al = d
		am = e
		goto d
	}
	bD = n + 16
	if an&8192 != 0 {
		goto ax
	}
	aP = bD
ay:
	bE = b + 20
	*(*int32)(unsafe.Add(a, uint32(bE))) = P + 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aP+P))))
	Y = aP
	Z = bE
	aa = an
	ab = P
	ac = f
	ad = d
	ae = e
	Q = dr
	goto c
e:
	ds = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ao = base.B2i32(0 < bF)
	h = ds
	i = bF
	goto t
ax:
	dq = *(*int32)(unsafe.Add(a, uint32(bD)))
	aP = dq
	goto ay
u:
	if ao != 0 {
		S = n
		aV = ao
		goto z
	}
	du = base.B2i32(0 < h)
	if 0 < h {
		ba = n
		bb = du
		W = h
		aI = i
		bc = f
		aJ = d
		aK = e
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, _consts[66]))
	C = dv
	goto v
w:
	aQ = 0
	dx = m.G1
	if dx == 2 {
		goto az
	}
	aq = n
	aR = C
	aS = aQ
	aT = aQ
aA:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto aB
	}
	bH = aQ
aC:
	if base.B2i32(dG == 0)|base.B2i32(bH == 0) != 0 {
		goto aD
	}
	bJ = aq
aE:
	dQ = m.G1
	if dQ == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d0 = m.G1
	if d0 == 1 {
		p = b
		q = n
		r = C
		s = h
		t = i
		u = f
		v = d
		w = e
		x = 0
		goto a
	}
	j = bK
	goto x
az:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 16
	dB = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = dC
	aR = dD
	aS = dE
	aT = dF
	goto aA
aG:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aT
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bK = 0
	goto g
aB:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bH = dN
	goto aC
aD:
	bI = 1
	m.StepsLeft = c - 1
	dO = Fn10805(m, aq, aR, aS, aT, bI)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == bI {
		goto aG
	}
	bJ = dO
	goto aE
aF:
	bK = bJ
	goto g
y:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b+124))))
	bM = base.B2i32(bL == 0)
	if bL == 0 {
		cL = bM
		bo = j
		cM = C
		bp = h
		bq = i
		br = f
		bs = d
		bt = e
		goto an
	}
	if j == 2 {
		cN = bM
		cO = j
		cP = C
		cQ = h
		cR = i
		cS = f
		cT = d
		cU = e
		goto at
	}
	d2 = base.B2i32(j == 0)
	if j == 0 {
		X = d2
		o = j
		I = C
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	bN = j & 3
	if bN != 0 {
		X = bN
		o = j
		I = C
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	d3 = base.B2i32(R&31 != 5)
	if R&31 != 5 {
		X = R
		o = j
		I = d3
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bP = base.B2i32(bO <= 0)
	if bO <= 0 {
		X = R
		o = j
		I = bP
		J = h
		K = i
		L = f
		N = d
		O = e
		goto b
	}
	aU = j + 16
	if R&8192 != 0 {
		goto aH
	}
	bQ = aU
aI:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	Y = aU
	Z = bP
	aa = h
	ab = i
	ac = f
	ad = d
	ae = e
	Q = d5
	goto c
aH:
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	bQ = d4
	goto aI
A:
	if h != 0 {
		ba = S
		bb = aV
		W = h
		aI = i
		bc = f
		aJ = d
		aK = e
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i < bR {
		goto aJ
	}
	aW = bR
aK:
	as = base.B2i32(aW+1073741824 < 0)
	k = aW
	goto B
aJ:
	aW = i
	goto aK
C:
	bS = 1
	bT = k << (uint(bS) % 32)
	av = S
	b6 = bT
	G = bT | bS
	goto H
D:
	aX = 0
	d9 = m.G1
	if d9 == 2 {
		goto aL
	}
	T = k
	bU = aX
	bV = aX
aM:
	eh = m.G1
	if eh == 2 {
		goto aN
	}
	bW = aX
aO:
	eo = m.G1
	if eo == 0 {
		goto aP
	}
	at = bU
	au = bV
aQ:
	eq = m.G1
	bY = 0
	if base.B2i32(eq == bY)|base.B2i32(bW == bY) != 0 {
		goto aR
	}
	F = at
aS:
	et = m.G1
	if et == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b3 = 1
	eE = m.G1
	if eE == b3 {
		p = b
		q = S
		r = as
		s = k
		t = i
		u = f
		v = d
		w = e
		x = b3
		goto a
	}
	b4 = b2
	goto E
aL:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aY)))
	ef = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	T = ee
	bU = ef
	bV = eg
	goto aM
aU:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = au
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	b2 = 0
	goto h
aN:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bW = en
	goto aO
aP:
	bX = T >> 31
	ep = *(*int32)(unsafe.Add(a, _consts[49]))
	at = ep
	au = bX ^ T - bX
	goto aQ
aR:
	aZ = 1
	m.StepsLeft = c - 1
	er = Fn4117(m, at, aZ, aZ)
	a = m.M
	c = m.StepsLeft
	es = m.G1
	if es == aZ {
		goto aU
	}
	F = er
	goto aS
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a0&16384 != 0 {
		goto aV
	}
	eu = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = au
	b0 = a0
	b1 = 1
aW:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = b1
	if T < 0 {
		goto aX
	}
aY:
	b2 = F
	goto h
aV:
	bZ = a0&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	b0 = bZ
	b1 = au
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(F))) = b0 & -8193
	goto aY
F:
	eG = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = eG
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	eI = *(*int32)(unsafe.Add(a, _consts[67]))
	aw = g + 24
	D = eI
	goto J
K:
	eK = m.G1
	if eK == 2 {
		goto aZ
	}
	ay = av
	a2 = D
	a3 = 1
	a4 = aw
a0:
	eT = m.G1
	eU = m.G1
	if eU == 2 {
		goto a1
	}
	b7 = 0
a2:
	if base.B2i32(eT == 0)|base.B2i32(b7 == 0) != 0 {
		goto a3
	}
	b9 = ay
a4:
	e3 = m.G1
	if e3 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fd = m.G1
	if fd == 1 {
		p = b
		q = av
		r = aw
		s = k
		t = G
		u = D
		v = d
		w = e
		x = 2
		goto a
	}
	E = ca
	goto L
aZ:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 16
	eO = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(ax)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = eP
	a2 = eQ
	a3 = eR
	a4 = eS
	goto a0
a6:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a4
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	ca = 0
	goto i
a1:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	b7 = e0
	goto a2
a3:
	b8 = 1
	m.StepsLeft = c - 1
	e1 = Fn10805(m, ay, a2, a3, a4, b8)
	a = m.M
	c = m.StepsLeft
	e2 = m.G1
	if e2 == b8 {
		goto a6
	}
	b9 = e1
	goto a4
a5:
	ca = b9
	goto i
M:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b+124))))
	ff = base.B2i32(cb == 0)
	if cb == 0 {
		cE = b
		bg = E
		bh = ff
		bi = k
		bj = G
		bk = D
		bl = d
		bm = e
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = E
	fg = base.B2i32(E == 2)
	if E == 2 {
		af = b
		ag = E
		ah = fg
		ai = k
		aj = G
		ak = D
		al = d
		am = e
		goto d
	}
	aA = g + 28
	goto N
O:
	a5 = 0
	fi = m.G1
	if fi == 2 {
		goto a7
	}
	aB = aA
	cd = a5
a8:
	fp = m.G1
	if fp == 2 {
		goto a9
	}
	ce = a5
ba:
	fw = m.G1
	if fw == 0 {
		goto bb
	}
	H = cd
	cg = a5
bc:
	fx = m.G1
	if fx == 0 {
		goto bd
	}
be:
	fz = m.G1
	ch = 0
	if base.B2i32(fz == ch)|base.B2i32(ce == ch) != 0 {
		goto bf
	}
	a6 = H
bg:
	fC = m.G1
	if fC == 0 {
		goto bh
	}
bi:
	ci = a6
bj:
	fD = m.G1
	if fD == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fN = m.G1
	if fN == 1 {
		p = b
		q = E
		r = aA
		s = k
		t = G
		u = D
		v = d
		w = e
		x = 3
		goto a
	}
	cl = ck
	goto P
a7:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(cc)))
	fo = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aB = fn
	cd = fo
	goto a8
bl:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aB
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = H
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 8
	ck = 0
	goto j
a9:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	ce = fv
	goto ba
bb:
	cf = *(*int32)(unsafe.Add(a, uint32(aB)))
	H = cf
	cg = base.B2i32(cf == 0)
	goto bc
bd:
	if cg != 0 {
		goto k
	}
	if H&3 != 0 {
		goto k
	}
	fy = *(*int32)(unsafe.Add(a, uint32(H)))
	if fy&31 == 5 {
		ci = H
		goto bj
	}
k:
	goto be
bf:
	m.StepsLeft = c - 1
	fA = Fn7561(m, H, 5, 25250284, 3377)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bl
	}
	a6 = fA
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6
	goto bi
bk:
	ck = ci
	goto j
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	U = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	fP = base.B2i32(U < k)
	if U < k {
		af = b
		ag = U
		ah = fP
		ai = k
		aj = a7
		ak = D
		al = d
		am = e
		goto d
	}
	cm = b + 4
	fQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = b + 8
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	A = U
	aC = base.B2i32(U <= co)
	aD = cm
	aE = a7
	aF = co
	V = fQ
	aG = cn
	goto R
S:
	cp = fR
	goto T
U:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(l == 4) != 0 {
		goto bm
	}
	a8 = V
bn:
	fV = m.G1
	if fV != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = A
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8
	fW = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cr = fW
bp:
	aH = cr
	a9 = a8
	goto V
bm:
	cq = 1
	m.StepsLeft = c - 1
	fT = Fn5738(m, V, A, cq, aF)
	a = m.M
	c = m.StepsLeft
	fU = m.G1
	if fU == cq {
		p = b
		q = A
		r = aC
		s = aD
		t = aE
		u = aF
		v = V
		w = aG
		x = 4
		goto a
	}
	a8 = fT
	goto bn
bo:
	cr = aE
	goto bp
W:
	cs = aH + 16
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if fY&32 != 0 {
		goto bq
	}
	ct = cs
br:
	if A == 0 {
		goto l
	}
	if A == 0 {
		goto l
	}
	base.MemoryCopy(m, a9, ct, A)
l:
	cu = b + 12
	*(*int32)(unsafe.Add(a, uint32(cu))) = A
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	cv = g + 28
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cv
	f0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = f1
	cx = f0
	goto X
bq:
	fZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = fZ
	goto br
Y:
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = W - cy
	bd = b + 20
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	cz = be + cy
	*(*int32)(unsafe.Add(a, uint32(bd))) = cz
	f3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(be+f3))))
	Y = be
	Z = bd
	aa = W
	ab = aI
	ac = cz
	ad = aJ
	ae = aK
	Q = f4
	goto c
Z:
	cA = 1
	cB = 0
	cC = base.B2i32(o&cA == cB)
	if cC == cB {
		Y = o
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		Q = o >> (uint(cA) % 32)
		goto c
	}
	bf = cC
	goto aa
ab:
	m.StepsLeft = c - 1
	f7 = Fn7346(m, o)
	a = m.M
	c = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		p = bf
		q = o
		r = I
		s = J
		t = K
		u = L
		v = N
		w = O
		x = 5
		goto a
	}
	cD = f7
	goto ac
ad:
	m.G0 = g + 32
	m.StepsLeft = c
	return Q & 255
af:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25293690
	gb = *(*int32)(unsafe.Add(a, _consts[3]))
	aL = gb
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn4979(m, aL, 25201753, g)
	a = m.M
	c = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		p = aL
		q = bg
		r = bh
		s = bi
		t = bj
		u = bk
		v = bl
		w = bm
		x = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cF = 0
	gg = m.G1
	if gg == 2 {
		goto bs
	}
	cG = cF
bt:
	gn = m.G1
	if gn == 2 {
		goto bu
	}
	cH = cF
bv:
	gv = m.G1
	if gv == 0 {
		goto bw
	}
	bn = cG
bx:
	gx = m.G1
	cI = 0
	if base.B2i32(gx == cI)|base.B2i32(cH == cI) != 0 {
		goto by
	}
bz:
	gz = m.G1
	if gz == 0 {
		goto bA
	}
bB:
	gK = m.G1
	if gK == 1 {
		p = af
		q = ag
		r = ah
		s = ai
		t = aj
		u = ak
		v = al
		w = am
		x = 7
		goto a
	}
	goto al
bs:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cG = gm
	goto bt
bC:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = cJ
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cK = 4
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + cK
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = bn
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + cK
	goto bB
bu:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cH = gu
	goto bv
bw:
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = gw
	goto bx
by:
	cJ = 0
	m.StepsLeft = c - 1
	Fn4979(m, bn, 25176337, cJ)
	a = m.M
	c = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		goto bC
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 25257542
	gN = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = g + 16
	aN = gN
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn4979(m, aN, 25201753, aM)
	a = m.M
	c = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		p = aM
		q = bo
		r = aN
		s = bp
		t = bq
		u = br
		v = bs
		w = bt
		x = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cV = 0
	gS = m.G1
	if gS == 2 {
		goto bD
	}
	cW = cV
bE:
	gZ = m.G1
	if gZ == 2 {
		goto bF
	}
	cX = cV
bG:
	g6 = m.G1
	if g6 == 0 {
		goto bH
	}
	bu = cW
bI:
	g8 = m.G1
	cY = 0
	if base.B2i32(g8 == cY)|base.B2i32(cX == cY) != 0 {
		goto bJ
	}
bK:
	ha = m.G1
	if ha == 0 {
		goto bL
	}
bM:
	hl = m.G1
	if hl == 1 {
		p = cN
		q = cO
		r = cP
		s = cQ
		t = cR
		u = cS
		v = cT
		w = cU
		x = 9
		goto a
	}
	goto av
bD:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cW = gY
	goto bE
bN:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = cZ
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	c0 = 4
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + c0
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = bu
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + c0
	goto bM
bF:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cX = g5
	goto bG
bH:
	g7 = *(*int32)(unsafe.Add(a, _consts[68]))
	bu = g7
	goto bI
bJ:
	cZ = 0
	m.StepsLeft = c - 1
	Fn4979(m, bu, 25292253, cZ)
	a = m.M
	c = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto bN
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, dY, dZ, d0, d1, d2, y, d3, d4, d5, d6, d7, d8, af, z, be int32
	var b9, ca, U, d9, ea, eb, ec, ed, ee, ef, d, eg, eh, cb, e, ag int32
	var ei, ej, cc, cd, aw, A, ah, ek, ce, bf, el, cf, bg, em, en, eo int32
	var ep, eq, bh, er, es, et, ai, cg, ch, eu, ev, ew, ex, ey, ez, eA int32
	var ci, eB, cj, eC, ax, ay, eD, ck, bi, eE, eF, J, eG, bj, cl, eH int32
	var cm, cn, eI, eJ, eK, eL, eM, eN, bk, eO, eP, eQ, co, eR, bl, eS int32
	var bm, aj, eT, az, cp, bn, cq, u, f, K, eU, ak, eV, eW, cr, al int32
	var c, eX, aA, eY, cs, eZ, aB, aC, e0, bo, e1, e2, e3, e4, e5, V int32
	var e6, e7, e8, e9, fa, fb, bp, aD, aE, aF, ct, cu, fc, fd, fe, ff int32
	var fg, fh, fi, bq, fj, fk, br, cv, fl, fm, fn, aG, aH, bs, fo, cw int32
	var cx, fp, fq, B, fr, fs, cy, aI, aJ, bt, ft, cz, cA, cB, fu, cC int32
	var cD, cE, cF, fv, cG, fw, fx, cH, cI, cJ, cK, fy, fz, fA, fB, fC int32
	var fD, W, fE, fF, fG, cL, cM, fH, s, fI, cN, aK, am, fJ, cO, fK int32
	var bu, bv, fL, fM, fN, cP, cQ, aL, fO, cR, fP, aM, an, fQ, bw, fR int32
	var fS, fT, fU, fV, X, fW, fX, fY, fZ, f0, f1, bx, aN, aO, aP, cS int32
	var cT, f2, f3, f4, f5, f6, f7, f8, by, f9, ga, bz, cU, gb, gc, gd int32
	var aQ, aR, bA, ge, cV, cW, gf, gg, C, gh, gi, cX, aS, aT, bB, gj int32
	var cY, cZ, c0, gk, c1, c2, c3, c4, gl, c5, gm, gn, c6, c7, c8, c9 int32
	var gp, gq, gr, gs, gt, gu, Y, gv, gw, gx, da, gy, q, gz, gA, db int32
	var bC, gB, gC, gD, ao, D, dc, Z, gE, dd, aa, gF, gG, gH, bD, gI int32
	var gJ, gK, de, bE, ap, aU, aV, gL, aW, gM, bF, gN, gO, gP, gQ, gR int32
	var bG, gS, gT, gU, aq, df, dg, gV, gW, gX, gY, gZ, g0, g1, dh, g2 int32
	var di, g3, aX, aY, g4, dj, bH, g5, g6, L, g7, bI, dk, g8, dl, dm int32
	var g9, ha, hb, hc, hd, he, bJ, hf, hg, hh, dn, hi, aZ, hj, hk, hl int32
	var hm, hn, ho, do, hp, hq, a0, bK, hr, hs, ht, hu, hv, hw, hx, hy int32
	var dp, hz, hA, dq, hB, hC, hD, hE, hF, hG, hH, dr, hI, hJ, hK, ds int32
	var hL, bL, hM, a1, a2, a3, a4, hN, dt, hO, hP, hQ, hR, hS, du, hT int32
	var bM, hU, hV, hW, hX, hY, hZ, h0, bN, h1, dv, h2, h3, a5, h4, h5 int32
	var dw, h6, dx, h7, dy, dz, h8, h9, ia, ib, ic, id, dA, ie, ig, ih int32
	var dB, ii, bO, ij, N, O, P, Q, ik, il, bP, im, in, io, ip, iq int32
	var bQ, ir, is, it, v, dC, dD, iu, iv, iw, ix, iy, iz, iA, dE, iB int32
	var dF, ar, iC, iD, iE, a6, bR, bS, iF, dG, dH, iG, iH, dI, iI, iJ int32
	var iK, iL, iM, iN, iO, bT, iP, iQ, iR, dJ, iS, bU, iT, R, S, w int32
	var E, F, iU, a7, as, iV, dK, iW, iX, iY, iZ, a8, i0, dL, i1, i2 int32
	var bV, i3, bW, bX, a9, bY, bZ, i4, dM, i5, i6, i7, i8, i9, ja, jb int32
	var dN, jc, jd, je, jf, jg, jh, ji, dO, jj, jk, b0, jl, dP, dQ, jm int32
	var jn, jo, jp, jq, jr, js, dR, jt, ju, jv, jw, jx, jy, jz, g, jA int32
	var h, i, j, k, l, n, jB, jC, jD, jE, jF, jG, G, jH, jI, jJ int32
	var dS, jK, jL, t, r, dT, ab, jM, dU, x, b1, dV, b2, b3, ba, at float64
	var dW, ac, b4, b5, dX, T, bb, bc, au, bd, jN, b6, ad, ae, H, I float64
	var b7, b8, o, p float64
	av = 0
	dS = float64(0)
	dY = m.G1
	if dY == 2 {
		goto x
	}
	af = l0
	z = l1
	be = l2
	b9 = av
	t = dS
	ca = av
	r = dS
	U = av
y:
	d9 = m.G1
	if d9 == 2 {
		goto z
	}
	d = av
A:
	eg = m.G1
	if eg == 0 {
		goto B
	}
	e = b9
	ag = ca
C:
	ei = m.G1
	if ei == 0 {
		goto D
	}
	aw = af
	A = z
	ah = be
E:
	ek = m.G1
	if ek == 0 {
		goto F
	}
	bf = aw
G:
	el = m.G1
	cf = 0
	if base.B2i32(el == cf)|base.B2i32(d == cf) != 0 {
		goto H
	}
	bl = ah
I:
	eS = m.G1
	if eS == 0 {
		g = bl
		goto b
	}
	bm = bf
	aj = bl
h:
	eT = m.G1
	if eT == 0 {
		goto J
	}
	u = bm
	f = A
	K = aj
K:
	eU = m.G1
	if eU != 0 {
		goto L
	}
	ak = base.B2i32(f == 0)
M:
	eV = m.G1
	if eV == 0 {
		goto N
	}
	al = ak
	c = U
O:
	eX = m.G1
	if eX == 0 {
		goto P
	}
	aA = K
Q:
	eY = m.G1
	if eY == 0 {
		goto R
	}
	aB = aA
	aC = al
S:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(d == 1) != 0 {
		goto T
	}
	s = aB
U:
	fI = m.G1
	if fI == 0 {
		goto V
	}
	aK = u
	ab = t
	am = aC
W:
	fJ = m.G1
	if fJ == 0 {
		goto X
	}
	bv = aK
Y:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 2) != 0 {
		goto Z
	}
aa:
	fN = m.G1
	if fN == 0 {
		goto ab
	}
	cQ = bv
	dU = ab
ac:
	aL = cQ
	x = dU
e:
	fO = m.G1
	if fO == 0 {
		goto ad
	}
	aM = aL
	an = f
	ba = x
	at = r
ae:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(d == 3) != 0 {
		goto af
	}
	q = s
ag:
	gz = m.G1
	if gz == 0 {
		goto ah
	}
	bC = aM
ai:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(d == 4) != 0 {
		goto aj
	}
ak:
	gD = m.G1
	if gD == 0 {
		g = q
		goto b
	}
	ao = bC
	D = an
	dc = q
	dW = ba
	Z = am
	ac = at
al:
	gE = m.G1
	if gE == 0 {
		goto am
	}
	aa = dc
	b5 = dW
an:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 5) != 0 {
		goto ao
	}
	bD = ao
ap:
	gI = m.G1
	if gI == 0 {
		goto aq
	}
	bE = bD
	ap = D
	aU = aa
	bb = b5
	aV = Z
	bc = ac
ar:
	gL = m.G1
	if gL != 0 {
		goto as
	}
	aW = bE >> 1
at:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(d == 6) != 0 {
		goto au
	}
	aZ = aW
av:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(d == 7) != 0 {
		goto aw
	}
	bL = aU
ax:
	hM = m.G1
	if hM == 0 {
		g = bL
		goto b
	}
	a1 = aZ
	a2 = ap
	a3 = bL
	au = bb
	a4 = aV
	bd = bc
i:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 8) != 0 {
		goto ay
	}
	bO = a3
az:
	ij = m.G1
	if ij == 0 {
		g = bO
		goto b
	}
	N = a1
	O = a2
	P = bO
	ad = au
	Q = a4
	ae = bd
aA:
	ik = m.G1
	if ik == 0 {
		goto aB
	}
aC:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
	bU = P
aE:
	iT = m.G1
	if iT == 0 {
		g = bU
		goto b
	}
	R = N
	S = O
	w = bU
	H = ad
	E = Q
	I = ae
	F = c
c:
	iU = m.G1
	if iU == 0 {
		goto aF
	}
	a7 = R
	as = S
aG:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
aI:
	iX = m.G1
	if iX == 0 {
		goto aJ
	}
	a8 = a7
aK:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
	bV = w
aM:
	i3 = m.G1
	if i3 == 0 {
		g = bV
		goto b
	}
	bW = a8
	bX = as
	a9 = bV
	b7 = H
	bY = E
	b8 = I
	bZ = F
j:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(d == 12) != 0 {
		goto aN
	}
aO:
	jz = m.G1
	if jz == 0 {
		goto aP
	}
	g = a9
b:
	jA = m.G1
	if jA == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 40
	d2 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)))
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jK = *(*float64)(unsafe.Add(a, uint32(y)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	jL = *(*float64)(unsafe.Add(a, uint32(y)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	af = d3
	z = d8
	be = d4
	b9 = d5
	t = jK
	ca = d6
	r = jL
	U = d7
	goto y
a:
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = n
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 4
	jG = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = e
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(G)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = l
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 40
	m.StepsLeft = b
	return 0
z:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	d = ef
	goto A
B:
	eh = m.G0
	cb = eh - 16
	m.G0 = cb
	e = cb
	ag = base.B2i32(z&1 == 0)
	goto C
D:
	if ag != 0 {
		u = af
		f = z
		K = be
		goto K
	}
	ej = base.B2i32(z == 1)
	if z == 1 {
		bW = af
		bX = z
		a9 = ej
		b7 = t
		bY = ag
		b8 = r
		bZ = U
		goto j
	}
	cc = 1
	cd = af >> (uint(cc) % 32)
	aw = base.B2i32(cd != -1073741824)
	A = z >> (uint(cc) % 32)
	ah = cd
	goto E
F:
	if aw != 0 {
		bm = aw
		aj = ah
		goto h
	}
	ce = base.B2i32(A != -1)
	if A != -1 {
		bm = ce
		aj = ah
		goto h
	}
	bf = ce
	goto G
H:
	bg = 0
	em = m.G1
	if em == 2 {
		goto aR
	}
	ai = 1073741824
	cg = bg
	ch = bg
aS:
	eu = m.G1
	if eu == 2 {
		goto aT
	}
	ci = bg
aU:
	eB = m.G1
	if eB == 0 {
		goto aV
	}
	ax = cg
	ay = ch
aW:
	eD = m.G1
	ck = 0
	if base.B2i32(eD == ck)|base.B2i32(ci == ck) != 0 {
		goto aX
	}
	J = ax
aY:
	eG = m.G1
	if eG == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eR = m.G1
	if eR == 1 {
		h = bf
		i = A
		j = ah
		o = t
		k = ag
		p = r
		l = U
		n = 0
		goto a
	}
	bl = co
	goto I
aR:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 12
	eq = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bh)))
	es = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	ai = er
	cg = es
	ch = et
	goto aS
a0:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ai
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = ay
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	co = 0
	goto k
aT:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	ci = eA
	goto aU
aV:
	cj = ai >> 31
	eC = *(*int32)(unsafe.Add(a, _consts[49]))
	ax = eC
	ay = cj ^ ai - cj
	goto aW
aX:
	bi = 1
	m.StepsLeft = b - 1
	eE = Fn4117(m, ax, bi, bi)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == bi {
		goto a0
	}
	J = eE
	goto aY
aZ:
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if bj&16384 != 0 {
		goto a1
	}
	eH = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = ay
	cm = bj
	cn = 1
a2:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = cn
	if ai < 0 {
		goto a3
	}
a4:
	co = J
	goto k
a1:
	cl = bj&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(J))) = cl
	cm = cl
	cn = ay
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(J))) = cm & -8193
	goto a4
J:
	az = base.I32_div_s(aj, A)
	cp = aj - A*az
	if 0 < A {
		goto a5
	}
	if cp <= 0 {
		bn = az
		goto l
	}
a6:
	bn = az - 1
l:
	cq = 1
	g = bn<<(uint(cq)%32) | cq
	goto b
a5:
	if cp < 0 {
		goto a6
	}
	bn = az
	goto l
L:
	ak = ag
	goto M
N:
	if ak != 0 {
		R = u
		S = f
		w = K
		H = t
		E = ak
		I = r
		F = U
		goto c
	}
	if f&2 != 0 {
		R = u
		S = f
		w = K
		H = t
		E = ak
		I = r
		F = U
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	cr = eW & 31
	al = cr
	c = cr - 4
	goto O
P:
	switch c {
	case 0:
	default:
		N = u
		O = f
		P = K
		ad = t
		Q = al
		ae = r
		goto aA
	case 6:
		bE = u
		ap = f
		aU = K
		bb = t
		aV = al
		bc = r
		goto ar
	}
	aA = base.B2i32(K != 47)
	goto Q
R:
	if aA != 0 {
		ao = u
		D = f
		dc = aA
		dW = t
		Z = al
		ac = r
		goto al
	}
	cs = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cs
	eZ = *(*int32)(unsafe.Add(a, _consts[69]))
	aB = cs
	aC = eZ
	goto S
T:
	bo = 0
	e1 = m.G1
	if e1 == 2 {
		goto a7
	}
	bp = aB
	aD = aC
	aE = 4
	aF = 20
	ct = bo
	cu = bo
a8:
	fc = m.G1
	if fc == 2 {
		goto a9
	}
	bq = bo
ba:
	fj = m.G1
	if fj == 0 {
		goto bb
	}
	aG = bp
	aH = ct
	bs = cu
bc:
	fo = m.G1
	cw = 0
	if base.B2i32(fo == cw)|base.B2i32(bq == cw) != 0 {
		goto bd
	}
	B = aG
be:
	fr = m.G1
	fs = m.G1
	if fs != 0 {
		goto bf
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if B&3 != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if aI&31 != 26 {
		goto f
	}
	if aI&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aI & -131078
	cA = aI
	cB = cy
bg:
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	cC = cA
	cD = cB
	cE = base.B2i32(fu&64 == 0)
bh:
	if cE != 0 {
		goto bi
	}
	cF = 1
bj:
	if cF != 0 {
		goto bk
	}
bl:
	fx = m.G1
	if fx == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cM = 1
	fH = m.G1
	if fH == cM {
		h = u
		i = f
		j = aB
		o = t
		k = aC
		p = r
		l = c
		n = cM
		goto a
	}
	s = cL
	goto U
a7:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 24
	e5 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(V)))
	e7 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(V)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bp = e6
	aD = fb
	aE = e7
	aF = e8
	ct = e9
	cu = fa
	goto a8
n:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = cK
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cH
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = bs
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 24
	cL = 0
	goto m
a9:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bq = fi
	goto ba
bb:
	fk = m.G0
	br = fk - 16
	m.G0 = br
	cv = 12
	fl = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl+cv)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+328)))
	aG = fn
	aH = br
	bs = br + cv
	goto bc
bd:
	cx = 1
	m.StepsLeft = b - 1
	fp = Fn5539(m, aG, aD, aE, cx, aF, bs)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == cx {
		cH = aG
		cI = aE
		cJ = aF
		cK = 0
		goto n
	}
	B = fp
	goto be
bf:
	cC = aE
	cD = aF
	cE = aD
	goto bh
f:
	aJ = int32(uint32(cy-12) >> 2)
	bt = 127
	ft = base.B2i32(uint32(aJ) < uint32(bt))
	if uint32(aJ) < uint32(bt) {
		goto bn
	}
	cz = bt
bo:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = cz<<19 | 1610612736
	cA = ft
	cB = aJ
	goto bg
bn:
	cz = aJ
	goto bo
bi:
	cF = fr
	goto bj
bk:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(bq == 1) != 0 {
		goto bp
	}
bq:
	goto bl
bp:
	m.StepsLeft = b - 1
	Fn5540(m, B)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fw = m.G1
	if fw == cG {
		cH = B
		cI = cC
		cJ = cD
		cK = cG
		goto n
	}
	goto bq
bm:
	m.G0 = aH + 16
	cL = B
	goto m
V:
	cN = s + 12
	dT = base.F64_convert_i32_s(u >> 1)
	*(*float64)(unsafe.Add(a, uint32(cN))) = dT
	aK = base.B2i32(s == 0)
	ab = dT
	am = cN
	goto W
X:
	if aK != 0 {
		aL = aK
		x = ab
		goto e
	}
	cO = s & 3
	if cO != 0 {
		aL = cO
		x = ab
		goto e
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bu = fK & 8
	if bu != 0 {
		aL = bu
		x = ab
		goto e
	}
	bv = bu
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10498(m, s)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = bv
		i = f
		j = s
		o = ab
		k = am
		p = r
		l = c
		n = 2
		goto a
	}
	goto aa
ab:
	cP = s + 12
	jM = *(*float64)(unsafe.Add(a, uint32(cP)))
	cQ = cP
	dU = jM
	goto ac
ad:
	b1 = *(*float64)(unsafe.Add(a, uint32(f+12)))
	if base.F64_ne(b1, float64(0)) != 0 {
		goto br
	}
	if base.F64_eq(x, float64(0)) != 0 {
		b2 = x
		b3 = math.Float64frombits(uint64(0x7ff8000000000000))
		goto o
	}
	dV = base.F64_mul(x, base.F64_copysign(float64(1), b1))
	b2 = dV
	b3 = base.F64_mul(dV, math.Float64frombits(uint64(0x7ff0000000000000)))
o:
	cR = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cR
	fP = *(*int32)(unsafe.Add(a, _consts[69]))
	aM = cR
	an = fP
	ba = b2
	at = b3
	goto ae
br:
	b2 = x
	b3 = base.F64_div(x, b1)
	goto o
af:
	bw = 0
	fR = m.G1
	if fR == 2 {
		goto bs
	}
	bx = aM
	aN = an
	aO = 4
	aP = 20
	cS = bw
	cT = bw
bt:
	f2 = m.G1
	if f2 == 2 {
		goto bu
	}
	by = bw
bv:
	f9 = m.G1
	if f9 == 0 {
		goto bw
	}
	aQ = bx
	aR = cS
	bA = cT
bx:
	ge = m.G1
	cV = 0
	if base.B2i32(ge == cV)|base.B2i32(by == cV) != 0 {
		goto by
	}
	C = aQ
bz:
	gh = m.G1
	gi = m.G1
	if gi != 0 {
		goto bA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if C&3 != 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if aS&31 != 26 {
		goto g
	}
	if aS&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aS & -131078
	cZ = aS
	c0 = cX
bB:
	gk = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	c1 = cZ
	c2 = c0
	c3 = base.B2i32(gk&64 == 0)
bC:
	if c3 != 0 {
		goto bD
	}
	c4 = 1
bE:
	if c4 != 0 {
		goto bF
	}
bG:
	gn = m.G1
	if gn == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G1
	if gy == 1 {
		h = aM
		i = an
		j = s
		o = ba
		k = am
		p = at
		l = c
		n = 3
		goto a
	}
	q = da
	goto ag
bs:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 24
	fV = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(X)))
	fX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bx = fW
	aN = f1
	aO = fX
	aP = fY
	cS = fZ
	cT = f0
	goto bt
q:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = c9
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c6
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = bA
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 24
	da = 0
	goto p
bu:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	by = f8
	goto bv
bw:
	ga = m.G0
	bz = ga - 16
	m.G0 = bz
	cU = 12
	gb = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb+cU)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+328)))
	aQ = gd
	aR = bz
	bA = bz + cU
	goto bx
by:
	cW = 1
	m.StepsLeft = b - 1
	gf = Fn5539(m, aQ, aN, aO, cW, aP, bA)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == cW {
		c6 = aQ
		c7 = aO
		c8 = aP
		c9 = 0
		goto q
	}
	C = gf
	goto bz
bA:
	c1 = aO
	c2 = aP
	c3 = aN
	goto bC
g:
	aT = int32(uint32(cX-12) >> 2)
	bB = 127
	gj = base.B2i32(uint32(aT) < uint32(bB))
	if uint32(aT) < uint32(bB) {
		goto bI
	}
	cY = bB
bJ:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = cY<<19 | 1610612736
	cZ = gj
	c0 = aT
	goto bB
bI:
	cY = aT
	goto bJ
bD:
	c4 = gh
	goto bE
bF:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(by == 1) != 0 {
		goto bK
	}
bL:
	goto bG
bK:
	m.StepsLeft = b - 1
	Fn5540(m, C)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	gm = m.G1
	if gm == c5 {
		c6 = C
		c7 = c1
		c8 = c2
		c9 = c5
		goto q
	}
	goto bL
bH:
	m.G0 = aR + 16
	da = C
	goto p
ah:
	*(*float64)(unsafe.Add(a, uint32(q+12))) = at
	if q == 0 {
		g = q
		goto b
	}
	if q&3 != 0 {
		g = q
		goto b
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	db = gA & 8
	if db != 0 {
		g = q
		goto b
	}
	bC = db
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn10498(m, q)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		h = bC
		i = an
		j = q
		o = ba
		k = am
		p = at
		l = c
		n = 4
		goto a
	}
	goto ak
am:
	b4 = *(*float64)(unsafe.Add(a, uint32(D+12)))
	dd = base.F64_eq(b4, float64(0))
	if dd != 0 {
		bW = ao
		bX = D
		a9 = dd
		b7 = b4
		bY = Z
		b8 = ac
		bZ = c
		goto j
	}
	aa = 1
	b5 = b4
	goto an
ao:
	m.StepsLeft = b - 1
	gG = Fn7357(m, ao, D, 47)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		h = ao
		i = D
		j = aa
		o = b5
		k = Z
		p = ac
		l = c
		n = 5
		goto a
	}
	bD = gG
	goto ap
aq:
	dX = *(*float64)(unsafe.Add(a, uint32(bD+12)))
	if base.F64_eq(dX, float64(0)) != 0 {
		g = aa
		goto b
	}
	T = base.F64_floor(dX)
	gJ = base.B2i32(base.F64_lt(T, float64(1.073741824e+09)) == 0)
	if base.F64_lt(T, float64(1.073741824e+09)) == 0 {
		a1 = gJ
		a2 = D
		a3 = aa
		au = T
		a4 = Z
		bd = ac
		goto i
	}
	gK = base.B2i32(base.F64_ge(T, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(T, float64(-1.073741824e+09)) == 0 {
		a1 = gK
		a2 = D
		a3 = aa
		au = T
		a4 = Z
		bd = ac
		goto i
	}
	de = 1
	g = base.I32_trunc_sat_f64_s(T)<<(uint(de)%32) | de
	goto b
as:
	aW = bE
	goto at
au:
	bF = 0
	gN = m.G1
	if gN == 2 {
		goto bM
	}
	aq = aW
	df = bF
	dg = bF
bN:
	gV = m.G1
	if gV == 2 {
		goto bO
	}
	dh = bF
bP:
	g2 = m.G1
	if g2 == 0 {
		goto bQ
	}
	aX = df
	aY = dg
bR:
	g4 = m.G1
	dj = 0
	if base.B2i32(g4 == dj)|base.B2i32(dh == dj) != 0 {
		goto bS
	}
	L = aX
bT:
	g7 = m.G1
	if g7 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hi = m.G1
	if hi == 1 {
		h = aW
		i = ap
		j = aU
		o = bb
		k = aV
		p = bc
		l = c
		n = 6
		goto a
	}
	aZ = dn
	goto av
bM:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 12
	gR = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bG)))
	gT = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aq = gS
	df = gT
	dg = gU
	goto bN
bV:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aq
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = aY
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	dn = 0
	goto r
bO:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dh = g1
	goto bP
bQ:
	di = aq >> 31
	g3 = *(*int32)(unsafe.Add(a, _consts[49]))
	aX = g3
	aY = di ^ aq - di
	goto bR
bS:
	bH = 1
	m.StepsLeft = b - 1
	g5 = Fn4117(m, aX, bH, bH)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == bH {
		goto bV
	}
	L = g5
	goto bT
bU:
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if bI&16384 != 0 {
		goto bW
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = aY
	dl = bI
	dm = 1
bX:
	*(*int32)(unsafe.Add(a, uint32(L+12))) = dm
	if aq < 0 {
		goto bY
	}
bZ:
	dn = L
	goto r
bW:
	dk = bI&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	dl = dk
	dm = aY
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(L))) = dl & -8193
	goto bZ
aw:
	hk = m.G1
	if hk == 2 {
		goto b0
	}
	a0 = aZ
	bK = ap
b1:
	hr = m.G1
	hs = m.G1
	if hs == 2 {
		goto b2
	}
	dp = 0
b3:
	if base.B2i32(hr == 0)|base.B2i32(dp == 0) != 0 {
		goto b4
	}
	dq = a0
b5:
	hB = m.G1
	if hB == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hL = m.G1
	if hL == 1 {
		h = aZ
		i = ap
		j = aU
		o = bb
		k = aV
		p = bc
		l = c
		n = 7
		goto a
	}
	bL = ds
	goto ax
b0:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(do)))
	hq = *(*int32)(unsafe.Add(a, uint32(do)+4))
	a0 = hp
	bK = hq
	goto b1
b7:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = 0
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = a0
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = bK
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 8
	ds = 0
	goto s
b2:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	dp = hy
	goto b3
b4:
	m.StepsLeft = b - 1
	hz = Fn4201(m, a0, bK, 47)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		goto b7
	}
	dq = hz
	goto b5
b6:
	ds = dq
	goto s
ay:
	dt = 0
	hO = m.G1
	if hO == 2 {
		goto b8
	}
	b6 = au
	bM = dt
b9:
	hU = m.G1
	if hU == 2 {
		goto ca
	}
	bN = dt
cb:
	h1 = m.G1
	dv = 0
	if base.B2i32(h1 == dv)|base.B2i32(bN == dv) != 0 {
		goto cc
	}
	a5 = bM
cd:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(bN == 1) != 0 {
		goto ce
	}
	dx = a5
cf:
	h7 = m.G1
	if h7 == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ii = m.G1
	if ii == 1 {
		h = a1
		i = a2
		j = a3
		o = au
		k = a4
		p = bd
		l = c
		n = 8
		goto a
	}
	bO = dB
	goto az
b8:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 12
	hS = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(hS)))
	jN = *(*float64)(unsafe.Add(a, uint32(du)))
	hT = *(*int32)(unsafe.Add(a, uint32(du)+8))
	b6 = jN
	bM = hT
	goto b9
u:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = dz
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 4
	id = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*float64)(unsafe.Add(a, uint32(dA))) = b6
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = dy
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 12
	dB = 0
	goto t
ca:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	bN = h0
	goto cb
cc:
	m.StepsLeft = b - 1
	h2 = Fn4175(m, b6)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		dy = bM
		dz = 0
		goto u
	}
	a5 = h2
	goto cd
ce:
	m.StepsLeft = b - 1
	h5 = Fn4136(m, a5)
	a = m.M
	b = m.StepsLeft
	dw = 1
	h6 = m.G1
	if h6 == dw {
		dy = a5
		dz = dw
		goto u
	}
	dx = h5
	goto cf
cg:
	dB = dx
	goto t
aB:
	if N&-2 != 2 {
		R = N
		S = O
		w = P
		H = ad
		E = Q
		I = ae
		F = c
		goto c
	}
	if P != 47 {
		R = N
		S = O
		w = P
		H = ad
		E = Q
		I = ae
		F = c
		goto c
	}
	if Q != 15 {
		R = N
		S = O
		w = P
		H = ad
		E = Q
		I = ae
		F = c
		goto c
	}
	goto aC
aD:
	bP = 0
	im = m.G1
	if im == 2 {
		goto ch
	}
	v = O
	dC = bP
	dD = bP
ci:
	iu = m.G1
	if iu == 2 {
		goto cj
	}
	dE = bP
ck:
	iB = m.G1
	if iB == 0 {
		goto cl
	}
	a6 = v
	bR = dC
	bS = dD
cm:
	iF = m.G1
	dG = 0
	if base.B2i32(iF == dG)|base.B2i32(dE == dG) != 0 {
		goto cn
	}
	dI = a6
co:
	iI = m.G1
	if iI == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iS = m.G1
	if iS == 1 {
		h = N
		i = O
		j = P
		o = ad
		k = Q
		p = ae
		l = c
		n = 9
		goto a
	}
	bU = dJ
	goto aE
ch:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(bQ)))
	is = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	it = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	v = ir
	dC = is
	dD = it
	goto ci
cq:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = dH
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = a6
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = bS
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 12
	dJ = 0
	goto v
cj:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dE = iA
	goto ck
cl:
	if v == 0 {
		goto w
	}
	if v&3 != 0 {
		goto w
	}
	ar = v + 4
d:
	iC = *(*int32)(unsafe.Add(a, uint32(ar)))
	iD = *(*int32)(unsafe.Add(a, uint32(v+16)))
	iE = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a6 = iE
	bR = iC
	bS = iD
	goto cm
w:
	switch v {
	case 0:
		ar = 28505444
		goto d
	default:
	case 2:
		goto cr
	case 6:
		goto cs
	}
	if v&1 != 0 {
		goto ct
	}
	dF = 28506972
cu:
	ar = dF
	goto d
cs:
	ar = 28505440
	goto d
cr:
	ar = 28505436
	goto d
ct:
	dF = 28505372
	goto cu
cn:
	dH = 0
	m.StepsLeft = b - 1
	iG = Fn8586(m, bR, bS, a6, dH)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		goto cq
	}
	dI = iG
	goto co
cp:
	dJ = dI
	goto v
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	a7 = e + 12
	as = e + 8
	goto aG
aH:
	dK = 1
	m.StepsLeft = b - 1
	Fn7325(m, a7, as, dK)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == dK {
		h = a7
		i = as
		j = w
		o = H
		k = E
		p = I
		l = F
		n = 10
		goto a
	}
	goto aI
aJ:
	iY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = iZ
	goto aK
aL:
	dL = 1
	m.StepsLeft = b - 1
	i1 = Fn10772(m, a8, w, dL, e)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == dL {
		h = a8
		i = as
		j = w
		o = H
		k = E
		p = I
		l = F
		n = 11
		goto a
	}
	bV = i1
	goto aM
aN:
	dM = 0
	i5 = m.G1
	if i5 == 2 {
		goto cv
	}
	dN = dM
cw:
	jc = m.G1
	if jc == 2 {
		goto cx
	}
	dO = dM
cy:
	jj = m.G1
	if jj == 0 {
		goto cz
	}
	b0 = dN
cA:
	jl = m.G1
	dP = 0
	if base.B2i32(jl == dP)|base.B2i32(dO == dP) != 0 {
		goto cB
	}
cC:
	jn = m.G1
	if jn == 0 {
		goto cD
	}
cE:
	jy = m.G1
	if jy == 1 {
		h = bW
		i = bX
		j = a9
		o = b7
		k = bY
		p = b8
		l = bZ
		n = 12
		goto a
	}
	goto aO
cv:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	dN = jb
	goto cw
cF:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = dQ
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	dR = 4
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + dR
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = b0
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + dR
	goto cE
cx:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	dO = ji
	goto cy
cz:
	jk = *(*int32)(unsafe.Add(a, _consts[71]))
	b0 = jk
	goto cA
cB:
	dQ = 0
	m.StepsLeft = b - 1
	Fn4979(m, b0, 25341383, dQ)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		goto cF
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn8479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, dD, dE, dF, dG, dH, t, dI, dJ, dK, dL, dM, dN, dO, E, Q int32
	var K, v, k, bR, bS, dP, dQ, dR, dS, dT, dU, dV, c, dW, dX, bT int32
	var q, l, dY, bU, dZ, bV, d0, Z, d1, bW, d2, d3, bX, d4, d5, d6 int32
	var bY, d7, bZ, L, N, d8, b0, d9, aT, ea, eb, aa, ec, ed, ee, ef int32
	var eg, ab, eh, ei, ej, b1, b2, b3, ek, el, em, en, eo, ep, eq, aU int32
	var er, es, aV, b4, et, ac, ad, aW, eu, b5, ev, ew, w, ex, aX, ey int32
	var ez, eA, b6, eB, eC, b7, b8, b9, eD, eE, eF, eG, eH, eI, ae, eJ int32
	var eK, eL, ca, eM, aY, eN, cb, eO, cc, eP, af, ag, eQ, eR, eS, aZ int32
	var eT, eU, ah, eV, eW, eX, cd, a0, a1, eY, ce, cf, a2, ai, eZ, aj int32
	var e0, e1, e2, e3, e4, ak, e5, e6, e7, cg, ch, ci, e8, e9, fa, fb int32
	var fc, fd, fe, a3, ff, fg, a4, cj, fh, al, am, a5, fi, ck, fj, fk int32
	var x, fl, a6, fm, fn, fo, cl, fp, fq, cm, cn, co, fr, fs, ft, fu int32
	var fv, fw, an, fx, fy, fz, cp, fA, a7, fB, cq, a8, fC, a9, R, cr int32
	var ao, n, ap, fD, cs, ct, cu, ba, bb, fE, cv, fF, fG, fH, fI, fJ int32
	var cw, fK, fL, r, cx, fM, fN, fO, fP, fQ, fR, fS, cy, fT, fU, bc int32
	var fV, cz, bd, fW, fX, y, fY, cA, fZ, cB, aq, f0, f1, f2, f3, f4 int32
	var f5, cC, f6, f7, f8, S, f9, F, ga, cD, ar, gb, cE, gc, gd, be int32
	var ge, as, at, gf, cF, gg, gh, gi, gj, gk, cG, gl, gm, o, cH, gn int32
	var gp, gq, gr, gs, gt, gu, au, gv, av, gw, cI, gx, gy, aw, gz, cJ int32
	var gA, gB, ax, gC, bf, gD, gE, ay, gF, gG, cK, gH, az, gI, cL, gJ int32
	var gK, cM, gL, gM, gN, cN, bg, gO, bh, bi, gP, gQ, gR, gS, gT, gU int32
	var cO, gV, gW, gX, aA, gY, O, gZ, p, g0, cP, bj, bk, bl, g1, aB int32
	var g2, g3, g4, cQ, g5, g6, g7, cR, g8, cS, T, U, g9, cT, ha, cU int32
	var hb, hc, hd, cV, he, aC, aD, hf, hg, hh, bm, hi, hj, aE, hk, hl int32
	var hm, cW, bn, bo, hn, cX, cY, cZ, c0, c1, aF, ho, c2, bp, hp, aG int32
	var hq, hr, hs, ht, hu, aH, hv, hw, hx, c3, c4, c5, hy, hz, hA, hB int32
	var hC, hD, hE, bq, hF, hG, br, c6, hH, aI, aJ, bs, hI, c7, hJ, hK int32
	var z, hL, bt, hM, hN, hO, c8, hP, hQ, c9, da, db, hR, hS, hT, hU int32
	var hV, hW, aK, hX, hY, hZ, dc, h0, bu, h1, bv, aL, h2, h3, h4, dd int32
	var A, G, H, h5, aM, bw, bx, h6, de, h7, h8, h9, ia, ib, by, ic int32
	var id, ie, aN, bz, bA, ig, ih, ii, ij, ik, il, im, bB, in, df, io int32
	var ip, bC, iq, dg, ir, is, dh, di, it, iu, iv, iw, ix, iy, bD, iz int32
	var iA, iB, iC, iD, dj, dk, dl, iE, bE, iF, iG, iH, iI, iJ, dm, iK int32
	var iL, dn, do, iM, iN, iO, iP, iQ, iR, iS, bF, iT, iU, bG, iV, aO int32
	var bH, iW, dp, dq, iX, iY, bI, iZ, dr, i0, i1, ds, dt, i2, i3, i4 int32
	var i5, i6, i7, du, i8, i9, ja, jb, jc, d, e, f, g, jd, je, jf int32
	var jg, jh, ji, u, jj, jk, jl int32
	var dv, jm, jn, B, s, jo, V, jp, bJ, aP, dw, dx, W, aQ, jq, bK float64
	var C, j, X, D, jr, bL, aR, dy, dz, P, dA, Y, js, bM, bN, bO float64
	var I, J, bP, bQ, dB, dC, h, i float64
	aS = 0
	dv = float64(0)
	dD = m.G1
	if dD == 2 {
		goto w
	}
	E = l0
	Q = l1
	K = l2
	v = l3
	k = l4
	B = dv
	bR = aS
	bS = aS
	s = dv
x:
	dP = m.G1
	if dP == 2 {
		goto y
	}
	c = aS
z:
	dW = m.G1
	if dW == 0 {
		goto A
	}
	q = bR
	l = bS
B:
	dY = m.G1
	if l != 0 {
		goto C
	}
	bU = 1
D:
	if bU != 0 {
		goto E
	}
	aM = E
	bw = Q
	bP = B
	bx = l
	bQ = s
F:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(c == 15) != 0 {
		goto G
	}
H:
	iD = m.G1
	if iD == 0 {
		goto I
	}
	dj = aM
	dk = bw
	dB = bP
	dl = bx
	dC = bQ
J:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(c == 16) != 0 {
		goto K
	}
L:
	jc = m.G1
	if jc == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 44
	dH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+16))
	jm = *(*float64)(unsafe.Add(a, uint32(t)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(t)+32))
	jn = *(*float64)(unsafe.Add(a, uint32(t)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	E = dI
	Q = dO
	K = dJ
	v = dK
	k = dL
	B = jm
	bR = dM
	bS = dN
	s = jn
	goto x
a:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = g
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(u)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(u)+36)) = i
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 44
	m.StepsLeft = b
	return 0
y:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	c = dV
	goto z
A:
	dX = m.G0
	bT = dX - 16
	m.G0 = bT
	q = bT
	l = base.B2i32(2 <= uint32(E))
	goto B
C:
	bU = dY
	goto D
E:
	dZ = m.G1
	if E != 0 {
		goto N
	}
	bV = 1
O:
	if bV != 0 {
		goto P
	}
	cq = E
	a8 = Q
	C = B
	j = s
Q:
	fC = m.G1
	if fC == 0 {
		goto R
	}
	ao = cq
	n = a8
	ap = l
S:
	fD = m.G1
	if fD == 0 {
		goto T
	}
	bb = ao
U:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(c == 6) != 0 {
		goto V
	}
	F = bb
W:
	ga = m.G1
	if ga == 0 {
		goto X
	}
	ar = ap
Y:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(c == 7) != 0 {
		goto Z
	}
	be = F
aa:
	ge = m.G1
	if ge == 0 {
		A = be
		G = n
		I = C
		H = ar
		J = j
		goto b
	}
	as = be
	at = ar
k:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(c == 8) != 0 {
		goto ab
	}
	O = as
ac:
	gZ = m.G1
	if gZ != 0 {
		goto ad
	}
	p = base.B2i32(O == 2)
ae:
	g0 = m.G1
	if g0 == 0 {
		goto af
	}
	bk = O
	bl = n
	D = C
ag:
	g1 = m.G1
	if g1 == 0 {
		goto ah
	}
	aB = bk
ai:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 9) != 0 {
		goto aj
	}
	cQ = aB
ak:
	g5 = m.G1
	if g5 == 0 {
		goto al
	}
	cR = cQ
am:
	g8 = m.G1
	if g8 == 0 {
		goto an
	}
	T = cR
	U = bl
ao:
	g9 = m.G1
	if U != 0 {
		goto ap
	}
	cT = 1
aq:
	if cT != 0 {
		goto ar
	}
	aR = j
as:
	hd = m.G1
	if hd == 0 {
		goto at
	}
	aC = T
	aD = U
au:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(c == 11) != 0 {
		goto av
	}
	bm = aD
aw:
	hi = m.G1
	if hi == 0 {
		goto ax
	}
	aE = aC
ay:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(c == 12) != 0 {
		goto az
	}
	cW = aE
aA:
	bn = bm
	dy = aR
	bo = cW
aB:
	hn = m.G1
	if hn == 0 {
		goto aC
	}
	cZ = bo
	c0 = bn
	dz = dy
aD:
	c1 = cZ
	aF = c0
	P = dz
aE:
	ho = m.G1
	if ho == 0 {
		goto aF
	}
	bp = c1
	Y = D
aG:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(c == 13) != 0 {
		goto aH
	}
	bu = bp
aI:
	h1 = m.G1
	if h1 == 0 {
		A = bu
		G = aF
		I = Y
		H = p
		J = P
		goto b
	}
	bv = bu
	aL = aF
	bN = Y
	bO = P
aJ:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(c == 14) != 0 {
		goto aK
	}
	dd = bv
aL:
	A = dd
	G = aL
	I = bN
	H = p
	J = bO
b:
	h5 = m.G1
	if h5 == 0 {
		goto aM
	}
	aM = A
	bw = G
	bP = I
	bx = H
	bQ = J
	goto F
N:
	bV = dZ
	goto O
P:
	d0 = m.G1
	if d0 == 0 {
		goto aN
	}
	Z = E
aO:
	d1 = m.G1
	bW = 0
	if base.B2i32(d1 == bW)|base.B2i32(c == bW) != 0 {
		goto aP
	}
	bX = Z
aQ:
	d4 = m.G1
	if d4 == 0 {
		goto aR
	}
	bY = bX
aS:
	d7 = m.G1
	if d7 == 0 {
		goto aT
	}
	L = bY
	N = Q
aU:
	d8 = m.G1
	if N != 0 {
		goto aV
	}
	b0 = 1
aW:
	if b0 != 0 {
		goto aX
	}
	cb = L
	aP = B
aY:
	eO = m.G1
	if eO == 0 {
		goto aZ
	}
	af = cb
	ag = N
a0:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(c == 3) != 0 {
		goto a1
	}
	aZ = ag
a2:
	eT = m.G1
	if eT == 0 {
		goto a3
	}
	ah = af
a4:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 4) != 0 {
		goto a5
	}
	cd = ah
a6:
	a0 = aZ
	dw = aP
	a1 = cd
a7:
	eY = m.G1
	if eY == 0 {
		goto a8
	}
	a2 = a1
	ai = a0
	W = dw
	aQ = s
a9:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(c == 5) != 0 {
		goto ba
	}
	a7 = a2
bb:
	fB = m.G1
	if fB == 0 {
		A = a7
		G = ai
		I = W
		H = l
		J = aQ
		goto b
	}
	cq = a7
	a8 = ai
	C = W
	j = aQ
	goto Q
aN:
	if k != 0 {
		bY = E
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	Z = q + 8
	goto aO
aP:
	m.StepsLeft = b - 1
	d2 = Fn8446(m, K, Z, 8)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		d = Z
		e = Q
		h = B
		f = l
		i = s
		g = 0
		goto a
	}
	bX = d2
	goto aQ
aR:
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a0 = d5
	dw = B
	a1 = d6
	goto a7
aT:
	bZ = *(*int32)(unsafe.Add(a, uint32(v+24)))
	L = bZ
	N = base.B2i32(bZ == 0)
	goto aU
aV:
	b0 = d8
	goto aW
aX:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(c == 1) != 0 {
		goto bc
	}
	V = B
bd:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(c == 2) != 0 {
		goto be
	}
	aY = L
bf:
	eN = m.G1
	if eN == 0 {
		A = aY
		G = N
		I = V
		H = l
		J = s
		goto b
	}
	cb = aY
	aP = V
	goto aY
bc:
	aT = 1
	m.StepsLeft = b - 1
	jo = m.T0[L].(func(*base.Module, int32, int32) float64)(m, k, aT)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == aT {
		d = L
		e = N
		h = B
		f = l
		i = s
		g = aT
		goto a
	}
	V = jo
	goto bd
be:
	aa = 0
	ec = m.G1
	if ec == 2 {
		goto bg
	}
	bJ = V
	b1 = aa
	b2 = aa
	b3 = aa
bh:
	ek = m.G1
	if ek == 2 {
		goto bi
	}
	aU = aa
bj:
	er = m.G1
	if er == 0 {
		goto bk
	}
	ac = b1
	ad = b2
	aW = b3
bl:
	eu = m.G1
	b5 = 0
	if base.B2i32(eu == b5)|base.B2i32(aU == b5) != 0 {
		goto bm
	}
	w = ac
bn:
	ex = m.G1
	if ex == 0 {
		goto bo
	}
	aX = ad
bp:
	ey = m.G1
	if ey == 0 {
		goto bq
	}
br:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aU == 1) != 0 {
		goto bs
	}
d:
	eC = m.G1
	if eC == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eM = m.G1
	if eM == 1 {
		d = L
		e = N
		h = V
		f = l
		i = s
		g = 2
		goto a
	}
	aY = ca
	goto bf
bg:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 20
	eg = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eg)))
	jp = *(*float64)(unsafe.Add(a, uint32(ab)))
	eh = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bJ = jp
	b1 = ej
	b2 = eh
	b3 = ei
	goto bh
m:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = b9
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aW
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	ca = 0
	goto l
bi:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aU = eq
	goto bj
bk:
	es = m.G0
	aV = es - 16
	m.G0 = aV
	m.StepsLeft = b - 1
	b4 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = b4
	et = *(*int32)(unsafe.Add(a, _consts[69]))
	ac = b4
	ad = et
	aW = aV
	goto bl
bm:
	m.StepsLeft = b - 1
	ev = Fn5541(m, ac, ad, 4, 20)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		b7 = ac
		b8 = ad
		b9 = 0
		goto m
	}
	w = ev
	goto bn
bo:
	*(*float64)(unsafe.Add(a, uint32(w+12))) = bJ
	aX = base.B2i32(w == 0)
	goto bp
bq:
	if aX != 0 {
		goto d
	}
	if w&3 != 0 {
		goto d
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if ez&8 != 0 {
		goto d
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn10498(m, w)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eB = m.G1
	if eB == b6 {
		b7 = w
		b8 = aX
		b9 = b6
		goto m
	}
	goto d
bt:
	m.G0 = aW + 16
	ca = w
	goto l
aZ:
	cc = v + 16
	eP = *(*int32)(unsafe.Add(a, uint32(cc)))
	af = cc
	ag = eP
	goto a0
a1:
	m.StepsLeft = b - 1
	eR = m.T0[ag].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		d = af
		e = ag
		h = aP
		f = l
		i = s
		g = 3
		goto a
	}
	aZ = eR
	goto a2
a3:
	eU = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = eU
	goto a4
a5:
	m.StepsLeft = b - 1
	eW = m.T0[ah].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		d = ah
		e = aZ
		h = aP
		f = l
		i = s
		g = 4
		goto a
	}
	cd = eW
	goto a6
a8:
	ce = int32(uint32(a0) >> 5)
	cf = int32(uint32(a1) >> 6)
	dx = base.F64_convert_i32_u(cf)
	a2 = cf
	ai = ce
	W = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(ce), float64(6.7108864e+07)), dx), float64(1.1102230246251565e-16))
	aQ = dx
	goto a9
ba:
	aj = 0
	e0 = m.G1
	if e0 == 2 {
		goto bu
	}
	bK = W
	cg = aj
	ch = aj
	ci = aj
bv:
	e8 = m.G1
	if e8 == 2 {
		goto bw
	}
	a3 = aj
bx:
	ff = m.G1
	if ff == 0 {
		goto by
	}
	al = cg
	am = ch
	a5 = ci
bz:
	fi = m.G1
	ck = 0
	if base.B2i32(fi == ck)|base.B2i32(a3 == ck) != 0 {
		goto bA
	}
	x = al
bB:
	fl = m.G1
	if fl == 0 {
		goto bC
	}
	a6 = am
bD:
	fm = m.G1
	if fm == 0 {
		goto bE
	}
bF:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(a3 == 1) != 0 {
		goto bG
	}
e:
	fq = m.G1
	if fq == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fA = m.G1
	if fA == 1 {
		d = a2
		e = ai
		h = W
		f = l
		i = aQ
		g = 5
		goto a
	}
	a7 = cp
	goto bb
bu:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 20
	e4 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e4)))
	jq = *(*float64)(unsafe.Add(a, uint32(ak)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bK = jq
	cg = e7
	ch = e5
	ci = e6
	goto bv
o:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = co
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*float64)(unsafe.Add(a, uint32(an))) = bK
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = a5
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 20
	cp = 0
	goto n
bw:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	a3 = fe
	goto bx
by:
	fg = m.G0
	a4 = fg - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	cj = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cj
	fh = *(*int32)(unsafe.Add(a, _consts[69]))
	al = cj
	am = fh
	a5 = a4
	goto bz
bA:
	m.StepsLeft = b - 1
	fj = Fn5541(m, al, am, 4, 20)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		cm = al
		cn = am
		co = 0
		goto o
	}
	x = fj
	goto bB
bC:
	*(*float64)(unsafe.Add(a, uint32(x+12))) = bK
	a6 = base.B2i32(x == 0)
	goto bD
bE:
	if a6 != 0 {
		goto e
	}
	if x&3 != 0 {
		goto e
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if fn&8 != 0 {
		goto e
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn10498(m, x)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fp = m.G1
	if fp == cl {
		cm = x
		cn = a6
		co = cl
		goto o
	}
	goto e
bH:
	m.G0 = a5 + 16
	cp = x
	goto n
R:
	a9 = 2
	R = *(*int32)(unsafe.Add(a, uint32(a8)))
	cr = base.B2i32(R == a9)
	if R == a9 {
		A = a9
		G = R
		I = C
		H = cr
		J = j
		goto b
	}
	ao = base.B2i32(R == 0)
	n = R
	ap = cr
	goto S
T:
	if ao != 0 {
		ba = ao
		goto p
	}
	cs = n & 3
	if cs != 0 {
		ba = cs
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	cu = base.B2i32(ct&31 == 4)
	if ct&31 == 4 {
		as = cu
		at = ap
		goto k
	}
	ba = cu
p:
	bb = ba
	goto U
V:
	cv = 0
	fF = m.G1
	if fF == 2 {
		goto bI
	}
	r = n
	cx = cv
bJ:
	fM = m.G1
	if fM == 2 {
		goto bK
	}
	cy = cv
bL:
	fT = m.G1
	if fT == 0 {
		goto bM
	}
	bc = cx
bN:
	fV = m.G1
	cz = 0
	if base.B2i32(fV == cz)|base.B2i32(cy == cz) != 0 {
		goto bO
	}
	y = r
bP:
	fY = m.G1
	if fY == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f9 = m.G1
	if f9 == 1 {
		d = bb
		e = n
		h = C
		f = ap
		i = j
		g = 6
		goto a
	}
	F = S
	goto W
bI:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 8
	fJ = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(cw)))
	fL = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	r = fK
	cx = fL
	goto bJ
bR:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = bd
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = r
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = bc
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	S = 0
	goto c
bK:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cy = fS
	goto bL
bM:
	if r&1 != 0 {
		goto bS
	}
	if r == 0 {
		goto h
	}
	if r&2 != 0 {
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(r)))
	if fU&31 != 10 {
		goto h
	}
	S = r
	goto c
bS:
	S = r
	goto c
h:
	bc = 2
	goto bN
bO:
	bd = 0
	m.StepsLeft = b - 1
	fW = Fn10952(m, r, 3345, bd, bd)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		goto bR
	}
	y = fW
	goto bP
bQ:
	if y == 10 {
		aq = bc
		goto i
	}
	if y&1 != 0 {
		goto bT
	}
	cA = 2
	if y == 0 {
		aq = cA
		goto i
	}
	if y&2 != 0 {
		aq = cA
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if fZ&31 != 10 {
		goto bU
	}
	cB = y
bV:
	aq = cB
i:
	S = aq
	goto c
bT:
	S = y
	goto c
bU:
	cB = 2
	goto bV
X:
	cD = base.B2i32(F == 2)
	if F == 2 {
		as = F
		at = cD
		goto k
	}
	ar = cD
	goto Y
Z:
	cE = 1
	m.StepsLeft = b - 1
	gc = Fn8477(m, K, v, k, F, cE)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == cE {
		d = F
		e = n
		h = C
		f = ar
		i = j
		g = 7
		goto a
	}
	be = gc
	goto aa
ab:
	cF = 0
	gg = m.G1
	if gg == 2 {
		goto bW
	}
	o = n
	cH = cF
bX:
	gn = m.G1
	if gn == 2 {
		goto bY
	}
	au = cF
bZ:
	gv = m.G1
	if gv != 0 {
		goto b0
	}
	av = base.B2i32(o == 0)
b1:
	gw = m.G1
	if gw == 0 {
		goto b2
	}
	aw = av
b3:
	gz = m.G1
	cJ = 0
	if base.B2i32(gz == cJ)|base.B2i32(au == cJ) != 0 {
		goto b4
	}
	ax = aw
b5:
	gC = m.G1
	if gC == 0 {
		goto b6
	}
	bf = ax
q:
	gD = m.G1
	if gD == 0 {
		goto b7
	}
	ay = bf
b8:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(au == 1) != 0 {
		goto b9
	}
	az = ay
ca:
	gI = m.G1
	if gI == 0 {
		goto cb
	}
	cL = az
cc:
	gJ = m.G1
	if gJ == 0 {
		goto cd
	}
ce:
	cM = cL
cf:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(au == 2) != 0 {
		goto cg
	}
	cN = o
ch:
	bg = cN
r:
	gO = m.G1
	if gO == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gY = m.G1
	if gY == 1 {
		d = as
		e = n
		h = C
		f = at
		i = j
		g = 8
		goto a
	}
	O = aA
	goto ac
bW:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 8
	gk = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(cG)))
	gm = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	o = gl
	cH = gm
	goto bX
j:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = bi
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = o
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bh
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 8
	aA = 0
	goto f
bY:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	au = gu
	goto bZ
b0:
	av = cH
	goto b1
b2:
	if av != 0 {
		bf = av
		goto q
	}
	cI = o & 3
	if cI != 0 {
		bf = cI
		goto q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(o)))
	if gx&31 == 4 {
		bg = o
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, _consts[72]))
	aw = gy
	goto b3
b4:
	m.StepsLeft = b - 1
	gA = Fn7537(m, o, aw)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		bh = aw
		bi = 0
		goto j
	}
	ax = gA
	goto b5
b6:
	if ax != 0 {
		cL = ax
		goto cc
	}
	aA = 2
	goto f
b7:
	gE = *(*int32)(unsafe.Add(a, _consts[72]))
	ay = gE
	goto b8
b9:
	m.StepsLeft = b - 1
	gG = Fn7537(m, o, ay)
	a = m.M
	b = m.StepsLeft
	cK = 1
	gH = m.G1
	if gH == cK {
		bh = ay
		bi = cK
		goto j
	}
	az = gG
	goto ca
cb:
	if az != 0 {
		cM = az
		goto cf
	}
	aA = 2
	goto f
cd:
	gK = *(*int32)(unsafe.Add(a, uint32(o)))
	if gK&31 == 4 {
		bg = o
		goto r
	}
	goto ce
cg:
	m.StepsLeft = b - 1
	gM = Fn7564(m, o, 4, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		bh = cM
		bi = 2
		goto j
	}
	cN = gM
	goto ch
ci:
	aA = bg
	goto f
ad:
	p = at
	goto ae
af:
	if p != 0 {
		bv = O
		aL = n
		bN = C
		bO = j
		goto aJ
	}
	X = *(*float64)(unsafe.Add(a, uint32(O+12)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(X)&9223372036854775807) {
		dj = O
		dk = n
		dB = X
		dl = p
		dC = j
		goto J
	}
	cP = 2
	bj = base.F64_lt(X, float64(0))
	if bj != 0 {
		A = cP
		G = bj
		I = X
		H = p
		J = j
		goto b
	}
	bk = cP
	bl = bj
	D = X
	goto ag
ah:
	if k != 0 {
		cR = bk
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	aB = q + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	g3 = Fn8446(m, K, aB, 8)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		d = aB
		e = bl
		h = D
		f = p
		i = j
		g = 9
		goto a
	}
	cQ = g3
	goto ak
al:
	g6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = g6
	dy = j
	bo = g7
	goto aB
an:
	cS = *(*int32)(unsafe.Add(a, uint32(v+24)))
	T = cS
	U = base.B2i32(cS == 0)
	goto ao
ap:
	cT = g9
	goto aq
ar:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(c == 10) != 0 {
		goto cj
	}
	bL = j
ck:
	hc = m.G1
	if hc == 0 {
		c1 = T
		aF = U
		P = bL
		goto aE
	}
	aR = bL
	goto as
cj:
	cU = 1
	m.StepsLeft = b - 1
	jr = m.T0[T].(func(*base.Module, int32, int32) float64)(m, k, cU)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == cU {
		d = T
		e = U
		h = D
		f = p
		i = j
		g = 10
		goto a
	}
	bL = jr
	goto ck
at:
	cV = v + 16
	he = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cV
	aD = he
	goto au
av:
	m.StepsLeft = b - 1
	hg = m.T0[aD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		d = aC
		e = aD
		h = D
		f = p
		i = aR
		g = 11
		goto a
	}
	bm = hg
	goto aw
ax:
	hj = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = hj
	goto ay
az:
	m.StepsLeft = b - 1
	hl = m.T0[aE].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		d = aE
		e = bm
		h = D
		f = p
		i = aR
		g = 12
		goto a
	}
	cW = hl
	goto aA
aC:
	cX = int32(uint32(bn) >> 5)
	cY = int32(uint32(bo) >> 6)
	cZ = cY
	c0 = cX
	dz = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(cX), float64(6.7108864e+07)), base.F64_convert_i32_u(cY)), float64(1.1102230246251565e-16))
	goto aD
aF:
	c2 = base.F64_gt(D, float64(0))
	if c2 != 0 {
		goto cl
	}
	dA = P
cm:
	bp = c2
	Y = dA
	goto aG
cl:
	dA = base.F64_mul(D, P)
	goto cm
aH:
	aG = 0
	hq = m.G1
	if hq == 2 {
		goto cn
	}
	bM = Y
	c3 = aG
	c4 = aG
	c5 = aG
co:
	hy = m.G1
	if hy == 2 {
		goto cp
	}
	bq = aG
cq:
	hF = m.G1
	if hF == 0 {
		goto cr
	}
	aI = c3
	aJ = c4
	bs = c5
cs:
	hI = m.G1
	c7 = 0
	if base.B2i32(hI == c7)|base.B2i32(bq == c7) != 0 {
		goto ct
	}
	z = aI
cu:
	hL = m.G1
	if hL == 0 {
		goto cv
	}
	bt = aJ
cw:
	hM = m.G1
	if hM == 0 {
		goto cx
	}
cy:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(bq == 1) != 0 {
		goto cz
	}
g:
	hQ = m.G1
	if hQ == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h0 = m.G1
	if h0 == 1 {
		d = bp
		e = aF
		h = Y
		f = p
		i = P
		g = 13
		goto a
	}
	bu = dc
	goto aI
cn:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 20
	hu = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hu)))
	js = *(*float64)(unsafe.Add(a, uint32(aH)))
	hv = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	hx = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	bM = js
	c3 = hx
	c4 = hv
	c5 = hw
	goto co
t:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = db
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*float64)(unsafe.Add(a, uint32(aK))) = bM
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = bs
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 20
	dc = 0
	goto s
cp:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	bq = hE
	goto cq
cr:
	hG = m.G0
	br = hG - 16
	m.G0 = br
	m.StepsLeft = b - 1
	c6 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = c6
	hH = *(*int32)(unsafe.Add(a, _consts[69]))
	aI = c6
	aJ = hH
	bs = br
	goto cs
ct:
	m.StepsLeft = b - 1
	hJ = Fn5541(m, aI, aJ, 4, 20)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		c9 = aI
		da = aJ
		db = 0
		goto t
	}
	z = hJ
	goto cu
cv:
	*(*float64)(unsafe.Add(a, uint32(z+12))) = bM
	bt = base.B2i32(z == 0)
	goto cw
cx:
	if bt != 0 {
		goto g
	}
	if z&3 != 0 {
		goto g
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if hN&8 != 0 {
		goto g
	}
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn10498(m, z)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	hP = m.G1
	if hP == c8 {
		c9 = z
		da = bt
		db = c8
		goto t
	}
	goto g
cA:
	m.G0 = bs + 16
	dc = z
	goto s
aK:
	m.StepsLeft = b - 1
	h3 = Fn8476(m, K, v, k, aL)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		d = bv
		e = aL
		h = bN
		f = p
		i = bO
		g = 14
		goto a
	}
	dd = h3
	goto aL
aM:
	m.G0 = q + 16
	m.StepsLeft = b
	return A
G:
	de = 0
	h7 = m.G1
	if h7 == 2 {
		goto cB
	}
	aN = aM
	bz = de
	bA = 1
cC:
	ig = m.G1
	if ig == 2 {
		goto cD
	}
	bB = de
cE:
	in = m.G1
	df = 0
	if base.B2i32(in == df)|base.B2i32(bB == df) != 0 {
		goto cF
	}
	bC = aN
cG:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(bB == 1) != 0 {
		goto cH
	}
cI:
	is = m.G1
	if is == 0 {
		goto cJ
	}
cK:
	iC = m.G1
	if iC == 1 {
		d = aM
		e = bw
		h = bP
		f = bx
		i = bQ
		g = 15
		goto a
	}
	goto H
cB:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 12
	ib = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(by)))
	id = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aN = ic
	bz = id
	bA = ie
	goto cC
u:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = di
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = dh
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bA
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	goto cK
cD:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	bB = im
	goto cE
cF:
	m.StepsLeft = b - 1
	io = Fn10738(m, aN, bz, bA)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		dh = aN
		di = 0
		goto u
	}
	bC = io
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn5150(m, bC)
	a = m.M
	b = m.StepsLeft
	dg = 1
	ir = m.G1
	if ir == dg {
		dh = bC
		di = dg
		goto u
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bE = 0
	iF = m.G1
	if iF == 2 {
		goto cL
	}
	dn = bE
	do = bE
cM:
	iM = m.G1
	if iM == 2 {
		goto cN
	}
	bF = bE
cO:
	iT = m.G1
	if iT == 0 {
		goto cP
	}
	aO = dn
	bH = do
cQ:
	iW = m.G1
	dp = 0
	if base.B2i32(iW == dp)|base.B2i32(bF == dp) != 0 {
		goto cR
	}
	bI = aO
cS:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(bF == 1) != 0 {
		goto cT
	}
cU:
	i1 = m.G1
	if i1 == 0 {
		goto cV
	}
cW:
	jb = m.G1
	if jb == 1 {
		d = dj
		e = dk
		h = dB
		f = dl
		i = dC
		g = 16
		goto a
	}
	goto L
cL:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 8
	iJ = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(dm)))
	iL = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	dn = iK
	do = iL
	goto cM
v:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = dt
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ds
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = bH
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 8
	goto cW
cN:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	bF = iS
	goto cO
cP:
	iU = m.G0
	bG = iU - 16
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = 37
	iV = *(*int32)(unsafe.Add(a, _consts[42]))
	aO = bG + 12
	bH = iV
	goto cQ
cR:
	dq = 1
	m.StepsLeft = b - 1
	iX = Fn7552(m, dq, aO, bH)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == dq {
		ds = aO
		dt = 0
		goto v
	}
	bI = iX
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn5150(m, bI)
	a = m.M
	b = m.StepsLeft
	dr = 1
	i0 = m.G1
	if i0 == dr {
		ds = bI
		dt = dr
		goto v
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bz, bA, bB, bC, bD, t, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var d, c, aT, aU, aV, U, V, aW, z, bN, bO, bP, bQ, bR, bS, bT int32
	var i, bU, bV, aX, bW, bX, an, bY, bZ, b0, W, j, f, w, b1, aY int32
	var b2, b3, ao, b4, X, b5, b6, b7, ap, aZ, b8, aq, g, e, b9, ca int32
	var Y, cb, Z, cc, cd, a0, ce, ar, cf, a1, cg, as, a2, J, ch, aa int32
	var ci, ab, cj, ck, cl, ac, cm, cn, a3, a4, at, co, cp, au, cq, av int32
	var ad, K, cr, cs, ct, ae, cu, cv, a5, a6, L, A, B, cw, cx, cy int32
	var af, cz, a7, cA, cB, D, cC, a8, aw, cD, cE, cF, ax, cG, N, O int32
	var P, Q, cH, cI, cJ, a9, ba, x, ag, ah, cK, cL, bb, ai, bc, bd int32
	var cM, be, bf, cN, bg, bh, ay, bi, bj, bk, az, C, cO, aA, bl, cP int32
	var cQ, cR, cS, cT, E, cU, cV, cW, cX, cY, cZ, aB, aC, aD, aE, R int32
	var bm, c0, c1, c2, c3, c4, c5, c6, bn, c7, c8, aF, aG, c9, bo, da int32
	var db, bp, dc, dd, de, df, dg, dh, di, F, dj, dk, dl, bq, dm, G int32
	var dn, do, aH, dp, dq, dr, aI, ds, y, S, br, H, aJ, aK, aL, dt int32
	var aj, du, ak, dv, dw, dx, al, dy, dz, bs, bt, bu, dA, dB, aM, bv int32
	var aN, aO, aP, T, am, dC, dD, dE, bw, dF, aQ, aR, dG, aS, bx, I int32
	var dH, by, h, dI, k, l, n, o, p, q, r, s, dJ, dK, dL, dM int32
	var dN, dO, u, dP, dQ, dR int32
	v = 0
	bz = m.G1
	if bz == 2 {
		goto n
	}
	d = l0
	c = l1
	aT = v
	aU = v
	aV = v
	U = v
	V = v
	aW = v
	z = v
o:
	bN = m.G1
	if bN == 2 {
		goto p
	}
	i = v
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	W = aT
	j = aU
	f = aV
	w = aW
s:
	b1 = m.G1
	aY = 0
	if base.B2i32(b1 == aY)|base.B2i32(i == aY) != 0 {
		goto t
	}
	ao = W
u:
	b4 = m.G1
	if b4 != 0 {
		goto v
	}
	X = base.B2i32(ao == 0)
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	aq = X
	g = U
	e = V
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	Y = aq
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	Z = Y
C:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	ar = z
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
G:
	a2 = Z
	J = ar
H:
	ch = m.G1
	if ch != 0 {
		goto I
	}
	aa = base.B2i32(j == 2)
J:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	ab = aa
L:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
	ac = j
N:
	cm = m.G1
	if cm == 0 {
		goto O
	}
	a3 = ac
P:
	a4 = ab
	at = a3
Q:
	co = m.G1
	if co == 0 {
		goto R
	}
	ad = a4
	K = at
S:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 3) != 0 {
		goto T
	}
	ae = g
U:
	cu = m.G1
	if cu == 0 {
		goto V
	}
	a5 = K
W:
	a6 = ad
	L = a5
	A = ae
	B = J
X:
	cw = m.G1
	if cw == 0 {
		goto Y
	}
	af = a6
Z:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	D = af
ab:
	cC = m.G1
	if cC == 0 {
		goto ac
	}
	aw = L
ad:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
	ax = aw
af:
	cG = m.G1
	if cG == 0 {
		ba = D
		x = ax
		ag = A
		ah = B
		goto ag
	}
	N = D
	O = ax
	P = A
	Q = B
e:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 6) != 0 {
		goto ah
	}
	a9 = O
ai:
	ba = N
	x = a9
	ag = P
	ah = Q
ag:
	cK = m.G1
	if cK == 0 {
		goto aj
	}
	az = d
	C = ba
ak:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 7) != 0 {
		goto al
	}
	G = c
am:
	dn = m.G1
	if dn == 0 {
		goto an
	}
	aH = az
ao:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 8) != 0 {
		goto ap
	}
	aI = aH
aq:
	ds = m.G1
	if ds == 0 {
		goto ar
	}
	y = aI
	S = G
	br = C
	H = x
	aJ = ag
	aK = e
	aL = ah
as:
	dt = m.G1
	if dt != 0 {
		goto at
	}
	aj = base.B2i32(H == 2)
au:
	du = m.G1
	if du == 0 {
		goto av
	}
	ak = aj
aw:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 9) != 0 {
		goto ax
	}
	al = H
ay:
	dy = m.G1
	if dy == 0 {
		goto az
	}
	bs = al
aA:
	bt = ak
	bu = bs
aB:
	dA = m.G1
	if dA == 0 {
		goto aC
	}
	aP = y
	T = bt
	am = bu
aD:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(i == 10) != 0 {
		goto aE
	}
	bw = aP
aF:
	dF = m.G1
	if dF == 0 {
		goto aG
	}
	aQ = T
	aR = am
f:
	dG = m.G1
	if dG == 0 {
		goto aH
	}
	bx = aQ
aI:
	I = bx
c:
	dH = m.G1
	if dH != 0 {
		goto aJ
	}
	by = 6
aK:
	h = by
a:
	dI = m.G1
	if dI == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 36
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bE
	c = bM
	aT = bF
	aU = bG
	aV = bH
	U = bJ
	V = bI
	aW = bK
	z = bL
	goto o
b:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = s
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = r
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 36
	m.StepsLeft = b
	return 0
p:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	i = bT
	goto q
r:
	bV = m.G0
	aX = bV - 32
	m.G0 = aX
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	if bW&4064 != 0 {
		goto aM
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+20)))
	an = bX
aN:
	bY = *(*int32)(unsafe.Add(a, uint32(an+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(an)))
	b0 = *(*int32)(unsafe.Add(a, _consts[73]))
	W = b0
	j = bZ
	f = bY
	w = aX
	goto s
aM:
	an = d + 16
	goto aN
t:
	m.StepsLeft = b - 1
	b2 = Fn7537(m, c, W)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = d
		l = c
		n = W
		o = j
		p = U
		q = V
		r = z
		s = 0
		goto b
	}
	ao = b2
	goto u
v:
	X = ao
	goto w
x:
	if X != 0 {
		y = d
		S = c
		br = X
		H = j
		aJ = U
		aK = V
		aL = z
		goto as
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if b6&4064 != 0 {
		goto aO
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ap = b7
aP:
	aZ = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if f == 2 {
		goto g
	}
	if aZ != 2 {
		goto g
	}
	h = 0
	goto a
aO:
	ap = c + 16
	goto aP
g:
	aq = base.B2i32(j == 2)
	g = b8
	e = aZ
	goto y
z:
	if aq == 0 {
		goto aQ
	}
	ca = base.B2i32(g == 2)
	if g == 2 {
		a6 = ca
		L = j
		A = g
		B = z
		goto X
	}
aR:
	Y = base.B2i32(e == 2)
	goto A
aQ:
	if g != 2 {
		goto aR
	}
	h = 0
	goto a
B:
	if Y != 0 {
		a2 = Y
		J = z
		goto H
	}
	Z = 0
	goto C
D:
	m.StepsLeft = b - 1
	cd = Fn8529(m, g, e)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ce = m.G1
	if ce == a0 {
		k = d
		l = c
		n = Z
		o = j
		p = g
		q = e
		r = z
		s = a0
		goto b
	}
	ar = cd
	goto E
F:
	a1 = 0
	if c == a1 {
		as = a1
		goto h
	}
	if c&3 != 0 {
		as = 0
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	as = cg >> 31
h:
	if as < ar {
		h = Z
		goto a
	}
	goto G
I:
	aa = a2
	goto J
K:
	if aa != 0 {
		a4 = aa
		at = j
		goto Q
	}
	ab = 0
	goto L
M:
	m.StepsLeft = b - 1
	ck = Fn8529(m, j, g)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		k = d
		l = c
		n = ab
		o = j
		p = g
		q = e
		r = J
		s = 2
		goto b
	}
	ac = ck
	goto N
O:
	cn = base.B2i32(0 < ac)
	if 0 < ac {
		h = ab
		goto a
	}
	a3 = cn
	goto P
R:
	cp = base.B2i32(f == 2)
	if f == 2 {
		N = cp
		O = at
		P = g
		Q = J
		goto e
	}
	au = 0
	if d == au {
		av = au
		goto i
	}
	if d&3 != 0 {
		av = 0
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	av = cq >> 31
i:
	ad = au
	K = av
	goto S
T:
	m.StepsLeft = b - 1
	cs = Fn8529(m, g, f)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		k = d
		l = c
		n = ad
		o = K
		p = g
		q = e
		r = J
		s = 3
		goto b
	}
	ae = cs
	goto U
V:
	cv = base.B2i32(K < ae)
	if K < ae {
		h = ad
		goto a
	}
	a5 = cv
	goto W
Y:
	cx = base.B2i32(f == 2)
	if f == 2 {
		N = cx
		O = L
		P = A
		Q = B
		goto e
	}
	cy = base.B2i32(e == 2)
	if e == 2 {
		N = cy
		O = L
		P = A
		Q = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = e
	af = w + 16
	goto Z
aa:
	a7 = 1
	m.StepsLeft = b - 1
	cA = Fn10772(m, f, 135, a7, af)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == a7 {
		k = d
		l = c
		n = af
		o = L
		p = A
		q = e
		r = B
		s = 4
		goto b
	}
	D = cA
	goto ab
ac:
	a8 = base.B2i32(D != 2)
	if a8 != 0 {
		aw = a8
		goto ad
	}
	h = 0
	goto a
ae:
	m.StepsLeft = b - 1
	cE = Fn4132(m, D, f, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		k = d
		l = c
		n = D
		o = aw
		p = A
		q = e
		r = B
		s = 5
		goto b
	}
	ax = cE
	goto af
ah:
	m.StepsLeft = b - 1
	cI = Fn8529(m, f, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = d
		l = c
		n = N
		o = O
		p = P
		q = e
		r = Q
		s = 6
		goto b
	}
	a9 = cI
	goto ai
aj:
	cL = base.B2i32(d == 0)
	if d == 0 {
		bf = cL
		goto j
	}
	bb = d & 3
	if bb != 0 {
		bf = bb
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = 0
	bd = base.B2i32(c == bc)
	if bd == bc {
		goto aS
	}
	be = bd
aT:
	if 0 <= ai {
		goto d
	}
	aQ = be
	aR = x
	goto f
k:
	if 0 <= x {
		I = bi
		goto c
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bj
	bk = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(w))) = bk
	az = bk
	C = bj
	goto ak
aU:
	if ai < 0 {
		aQ = bh
		aR = x
		goto f
	}
	bi = bh
	goto k
d:
	ay = 0
	if ay <= x {
		I = ay
		goto c
	}
	h = ay
	goto a
aV:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = base.B2i32(bg^ai < 0)
	if bg^ai < 0 {
		goto aU
	}
	goto d
j:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= cN {
		goto d
	}
	bi = bf
	goto k
aS:
	cM = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		goto aV
	}
	be = cM
	goto aT
al:
	aA = 0
	bl = 2
	cP = m.G1
	if cP == bl {
		goto aW
	}
	aB = 4093
	aC = c
	aD = aA
	aE = bl
	R = w
	bm = aA
aX:
	c0 = m.G1
	if c0 == 2 {
		goto aY
	}
	bn = aA
aZ:
	c7 = m.G1
	if c7 == 0 {
		goto a0
	}
	aG = bm
a1:
	c9 = m.G1
	bo = 0
	if base.B2i32(c9 == bo)|base.B2i32(bn == bo) != 0 {
		goto a2
	}
	bp = R
a3:
	dc = m.G1
	if dc == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dm = m.G1
	if dm == 1 {
		k = az
		l = c
		n = C
		o = x
		p = ag
		q = e
		r = ah
		s = 7
		goto b
	}
	G = bq
	goto am
aW:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	cV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aB = cU
	aC = cV
	aD = cW
	aE = cX
	R = cY
	bm = cZ
	goto aX
a5:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aB
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bq = 0
	goto l
aY:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bn = c6
	goto aZ
a0:
	c8 = m.G0
	aF = c8 - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = R
	aG = aF
	goto a1
a2:
	m.StepsLeft = b - 1
	da = Fn5190(m, aB, aC, aD, aE, R)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto a5
	}
	bp = da
	goto a3
a4:
	m.G0 = aG + 16
	bq = bp
	goto l
an:
	do = base.B2i32(G == 2)
	if G == 2 {
		h = C
		goto a
	}
	aH = do
	goto ao
ap:
	m.StepsLeft = b - 1
	dq = Fn8529(m, f, G)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		k = aH
		l = G
		n = C
		o = x
		p = ag
		q = e
		r = ah
		s = 8
		goto b
	}
	aI = dq
	goto aq
ar:
	if 0 <= aI {
		I = C
		goto c
	}
	h = C
	goto a
at:
	aj = br
	goto au
av:
	if aj != 0 {
		bt = aj
		bu = H
		goto aB
	}
	ak = 0
	goto aw
ax:
	m.StepsLeft = b - 1
	dw = Fn8529(m, H, S)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		k = y
		l = S
		n = ak
		o = H
		p = aJ
		q = aK
		r = aL
		s = 9
		goto b
	}
	al = dw
	goto ay
az:
	dz = base.B2i32(0 < al)
	if 0 < al {
		h = ak
		goto a
	}
	bs = dz
	goto aA
aC:
	dB = base.B2i32(f == 2)
	if f == 2 {
		I = dB
		goto c
	}
	aM = 0
	if y == aM {
		aN = y
		aO = aM
		goto m
	}
	if y&3 != 0 {
		aN = y
		aO = 0
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = bv
	aO = bv >> 31
m:
	aP = aN
	T = aM
	am = aO
	goto aD
aE:
	m.StepsLeft = b - 1
	dD = Fn8529(m, S, f)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		k = aP
		l = S
		n = T
		o = am
		p = aJ
		q = aK
		r = aL
		s = 10
		goto b
	}
	bw = dD
	goto aF
aG:
	if am < bw {
		h = T
		goto a
	}
	I = T
	goto c
aH:
	aS = 0
	if aR <= aS {
		h = aS
		goto a
	}
	bx = aS
	goto aI
aJ:
	by = I
	goto aK
aL:
	m.G0 = w + 32
	m.StepsLeft = b
	return h
}
func Fn8575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dt, du, dv, dw, dx, y, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, c, d, F, bJ, ae, bK, af, ag, ah, aY, dI, dJ, dK, dL, dM int32
	var dN, dO, f, dP, bL, bM, ai, W, dQ, bN, dR, dS, e, dT, dU, bO int32
	var dV, z, dW, bP, bQ, bR, aZ, a0, g, dX, dY, bS, dZ, bT, bU, bV int32
	var bW, X, d0, bX, aj, L, Y, d1, a1, d2, d3, d4, d5, d6, N, d7 int32
	var d8, d9, ea, eb, ec, a2, ak, al, am, bY, bZ, ed, ee, ef, eg, eh int32
	var ei, ej, a3, ek, el, a4, b0, em, en, eo, an, ao, a5, ep, b1, b2 int32
	var eq, er, I, es, et, b3, ap, aq, a6, eu, b4, b5, b6, ev, b7, b8 int32
	var b9, ca, ew, cb, ex, ey, cc, cd, ce, cf, ez, eA, eB, eC, eD, eE int32
	var O, eF, eG, eH, cg, eI, u, eJ, eK, ch, eL, eM, eN, ar, eO, ci int32
	var eP, a7, a8, eQ, eR, as, eS, cj, at, a9, w, v, eT, eU, eV, x int32
	var eW, ck, P, eX, cl, au, av, A, eY, ba, eZ, e0, e1, e2, e3, Q int32
	var e4, e5, e6, e7, e8, e9, bb, aw, ax, ay, cm, cn, fa, fb, fc, fd int32
	var fe, ff, fg, bc, fh, fi, bd, co, fj, fk, fl, az, aA, be, fm, cp int32
	var cq, fn, fo, J, fp, fq, cr, aB, aC, bf, fr, cs, ct, cu, fs, cv int32
	var cw, cx, cy, ft, cz, fu, fv, cA, cB, cC, cD, fw, fx, fy, fz, fA int32
	var fB, R, fC, fD, fE, cE, fF, t, fG, aD, fH, bg, bh, fI, fJ, bi int32
	var fK, G, fL, fM, fN, fO, fP, fQ, fR, h, fS, fT, fU, fV, fW, bj int32
	var fX, cF, bk, B, fY, cG, fZ, bl, cH, bm, f0, cI, f1, f2, f3, f4 int32
	var f5, cJ, f6, f7, Z, cK, f8, f9, ga, gb, gc, gd, ge, bn, gf, aE int32
	var gg, cL, cM, cN, cO, cP, bo, aF, gh, cQ, gi, gj, bp, gk, aG, cR int32
	var gl, gm, cS, gn, cT, gp, cU, cV, cW, gq, gr, gs, gt, gu, gv, cX int32
	var gw, gx, gy, aH, gz, aa, gA, gB, aI, gC, cY, gD, gE, gF, gG, gH int32
	var bq, gI, gJ, gK, S, ab, cZ, gL, gM, gN, gO, gP, gQ, gR, aJ, gS int32
	var c0, gT, aK, c1, gU, c2, gV, gW, br, gX, C, gY, aL, gZ, g0, g1 int32
	var g2, c3, g3, bs, g4, T, g5, g6, g7, c4, g8, bt, bu, bv, g9, ha int32
	var hb, hc, hd, he, bw, hf, hg, hh, aM, hi, aN, hj, c5, hk, hl, hm int32
	var hn, ho, c6, hp, hq, ac, c7, hr, hs, ht, hu, hv, hw, hx, bx, hy int32
	var aO, hz, c8, c9, da, db, dc, by, aP, hA, dd, hB, hC, bz, hD, aQ int32
	var de, hE, hF, df, hG, dg, hH, dh, di, dj, hI, hJ, hK, hL, hM, hN int32
	var dk, hO, hP, hQ, aR, hR, bA, hS, aS, bB, hT, hU, aT, hV, dl, hW int32
	var hX, hY, hZ, h0, bC, h1, h2, h3, U, ad, dm, h4, h5, h6, h7, h8 int32
	var h9, ia, aU, ib, dn, ic, aV, do, id, dp, ie, ig, bD, ih, D, ii int32
	var aW, ij, ik, il, im, dq, in, bE, io, V, ip, iq, ir, dr, is, bF int32
	var bG, bH, it, iu, iv, iw, ix, iy, bI, iz, iA, iB, aX, iC, ds, K int32
	var iD, i, j, k, l, n, o, p, q, r, s, iE, iF, iG, iH, iI int32
	var iJ, E, iK, iL, iM int32
	H = 0
	dt = m.G1
	if dt == 2 {
		goto A
	}
	c = l0
	d = l1
	F = l2
	bJ = H
	ae = H
	bK = H
	af = H
	ag = H
	ah = H
	aY = H
B:
	dI = m.G1
	if dI == 2 {
		goto C
	}
	f = H
D:
	dP = m.G1
	if dP == 0 {
		goto E
	}
	ai = bJ
	W = bK
F:
	dQ = m.G1
	bN = 0
	if base.B2i32(dQ == bN)|base.B2i32(f == bN) != 0 {
		goto G
	}
	e = aY
H:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	z = ai
J:
	dW = m.G1
	if dW == 0 {
		goto K
	}
	aZ = ae
	a0 = af
	g = ag
L:
	dX = m.G1
	if dX == 0 {
		goto M
	}
	aj = aZ
	L = a0
	Y = ah
N:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
	u = aj
P:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
R:
	eK = m.G1
	ch = 0
	if g&base.B2i32(eK == ch) == ch {
		goto S
	}
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	ar = z
V:
	eO = m.G1
	if eO == 0 {
		goto W
	}
	a8 = ar
X:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
Z:
	as = a8
j:
	eS = m.G1
	if eS != 0 {
		goto aa
	}
	cj = u
ab:
	at = cj
	a9 = u
	w = L
	v = Y
ac:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	x = at
ae:
	eW = m.G1
	if eW == 0 {
		goto af
	}
	au = c
	av = F
	A = a9
ag:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
	t = au
ai:
	fG = m.G1
	if fG == 0 {
		goto aj
	}
	aD = av
ak:
	fH = m.G1
	if fH == 0 {
		goto al
	}
	bh = aD
am:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
ao:
	bi = bh
q:
	fK = m.G1
	if fK == 0 {
		goto ap
	}
	G = bi
aq:
	fL = m.G1
	if fL == 0 {
		goto ar
	}
as:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
c:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
	h = t
av:
	fS = m.G1
	if fS == 0 {
		goto aw
	}
ax:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
	bj = d
az:
	fX = m.G1
	if fX == 0 {
		goto aA
	}
	bk = bj
	B = x
aB:
	fY = m.G1
	if fY == 0 {
		goto aC
	}
	bm = bk
aD:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(f == 11) != 0 {
		goto aE
	}
	aa = bm
aF:
	gA = m.G1
	if gA == 0 {
		goto aG
	}
	aI = h
aH:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
	aN = aI
aJ:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(f == 13) != 0 {
		goto aK
	}
	bA = aN
aL:
	hS = m.G1
	if hS == 0 {
		K = bA
		goto b
	}
	aS = bA
	bB = aa
r:
	hT = m.G1
	if hT == 0 {
		goto aM
	}
	aT = aS
aN:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 14) != 0 {
		goto aO
	}
	ds = aT
aP:
	K = ds
b:
	iD = m.G1
	if iD == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 40
	dx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dF = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dG = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = dy
	d = dH
	F = dz
	bJ = dA
	ae = dB
	bK = dC
	af = dD
	ag = dE
	ah = dF
	aY = dG
	goto B
a:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = s
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 40
	m.StepsLeft = b
	return 0
C:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	f = dO
	goto D
E:
	bL = m.G0
	bM = bL - 16
	m.G0 = bM
	ai = bL
	W = bM
	goto F
G:
	m.StepsLeft = b - 1
	dR = Fn7397(m, 21, d)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		i = c
		j = d
		k = F
		l = ai
		n = ae
		o = af
		p = ag
		q = ah
		r = aY
		s = 0
		goto a
	}
	e = dR
	goto H
I:
	m.StepsLeft = b - 1
	dU = Fn8562(m, c, e)
	a = m.M
	b = m.StepsLeft
	bO = 1
	dV = m.G1
	if dV == bO {
		i = c
		j = d
		k = F
		l = ai
		n = ae
		o = af
		p = ag
		q = ah
		r = e
		s = bO
		goto a
	}
	z = dU
	goto J
K:
	bP = 0
	bQ = base.B2i32(z&3 != bP)
	bR = base.B2i32(z == bP)
	aZ = bQ
	a0 = bR
	g = bQ | bR
	goto L
M:
	if g != 0 {
		goto aR
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	switch dY&31 - 4 {
	case 0:
		goto aS
	default:
	case 11:
		goto aT
	}
aR:
	bV = c & 3
	if c == 0 {
		goto s
	}
	if bV != 0 {
		goto s
	}
	X = c + 4
d:
	d0 = *(*int32)(unsafe.Add(a, uint32(X)))
	bX = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bX
	aj = d0
	L = bX
	Y = bV
	goto N
aT:
	at = z
	a9 = aZ
	w = a0
	v = c & 3
	goto ac
aS:
	bS = 1
	if d&bS != 0 {
		goto aU
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bT = base.B2i32(dZ&32 == 0)
aV:
	if bT != 0 {
		goto aW
	}
	bU = c
aX:
	K = bU
	goto b
aU:
	bT = int32(uint32(d) >> 31)
	goto aV
aW:
	bU = bS
	goto aX
s:
	switch c {
	case 0:
		X = 28505444
		goto d
	default:
	case 2:
		goto aY
	case 6:
		goto aZ
	}
	if c&1 != 0 {
		goto a0
	}
	bW = 28506972
a1:
	X = bW
	goto d
aZ:
	X = 28505440
	goto d
aY:
	X = 28505436
	goto d
a0:
	bW = 28505372
	goto a1
O:
	a1 = 0
	d2 = m.G1
	if d2 == 2 {
		goto a2
	}
	a2 = L
	ak = aj
	al = 15
	am = 20
	bY = a1
	bZ = a1
a3:
	ed = m.G1
	if ed == 2 {
		goto a4
	}
	a3 = a1
a5:
	ek = m.G1
	if ek == 0 {
		goto a6
	}
	an = a2
	ao = bY
	a5 = bZ
a7:
	ep = m.G1
	b1 = 0
	if base.B2i32(ep == b1)|base.B2i32(a3 == b1) != 0 {
		goto a8
	}
	I = an
a9:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto ba
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if I&3 != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if ap&31 != 26 {
		goto k
	}
	if ap&127002 == 53274 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ap & -131078
	b5 = ap
	b6 = b3
bb:
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	b7 = b5
	b8 = b6
	b9 = base.B2i32(ev&64 == 0)
bc:
	if b9 != 0 {
		goto bd
	}
	ca = 1
be:
	if ca != 0 {
		goto bf
	}
bg:
	ey = m.G1
	if ey == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eI = m.G1
	if eI == 1 {
		i = c
		j = d
		k = F
		l = z
		n = aj
		o = L
		p = g
		q = Y
		r = e
		s = 2
		goto a
	}
	u = cg
	goto P
a2:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 24
	d6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(N)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a2 = d7
	ak = ec
	al = d8
	am = d9
	bY = ea
	bZ = eb
	goto a3
u:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = cf
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = a5
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	cg = 0
	goto t
a4:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	a3 = ej
	goto a5
a6:
	el = m.G0
	a4 = el - 16
	m.G0 = a4
	b0 = 12
	em = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	en = *(*int32)(unsafe.Add(a, uint32(em+b0)))
	eo = *(*int32)(unsafe.Add(a, uint32(en+328)))
	an = eo
	ao = a4
	a5 = a4 + b0
	goto a7
a8:
	b2 = 1
	m.StepsLeft = b - 1
	eq = Fn5539(m, an, ak, al, b2, am, a5)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == b2 {
		cc = an
		cd = al
		ce = am
		cf = 0
		goto u
	}
	I = eq
	goto a9
ba:
	b7 = al
	b8 = am
	b9 = ak
	goto bc
k:
	aq = int32(uint32(b3-12) >> 2)
	a6 = 127
	eu = base.B2i32(uint32(aq) < uint32(a6))
	if uint32(aq) < uint32(a6) {
		goto bi
	}
	b4 = a6
bj:
	*(*int32)(unsafe.Add(a, uint32(I+8))) = b4<<19 | 1610612736
	b5 = eu
	b6 = aq
	goto bb
bi:
	b4 = aq
	goto bj
bd:
	ca = es
	goto be
bf:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(a3 == 1) != 0 {
		goto bk
	}
bl:
	goto bg
bk:
	m.StepsLeft = b - 1
	Fn5540(m, I)
	a = m.M
	b = m.StepsLeft
	cb = 1
	ex = m.G1
	if ex == cb {
		cc = I
		cd = b7
		ce = b8
		cf = cb
		goto u
	}
	goto bl
bh:
	m.G0 = ao + 16
	cg = I
	goto t
Q:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = z
	goto R
S:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 3) != 0 {
		goto bm
	}
bn:
	goto T
bm:
	m.StepsLeft = b - 1
	Fn5546(m, u, z)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		i = c
		j = d
		k = F
		l = z
		n = u
		o = L
		p = g
		q = Y
		r = e
		s = 3
		goto a
	}
	goto bn
U:
	*(*int32)(unsafe.Add(a, uint32(u+16))) = 3
	ar = base.B2i32(u == 0)
	goto V
W:
	if ar != 0 {
		as = ar
		goto j
	}
	ci = u & 3
	if ci != 0 {
		as = ci
		goto j
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	a7 = eP & 8
	if a7 != 0 {
		as = a7
		goto j
	}
	a8 = a7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn10498(m, u)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		i = c
		j = d
		k = F
		l = a8
		n = u
		o = L
		p = g
		q = Y
		r = e
		s = 4
		goto a
	}
	goto Z
aa:
	cj = as
	goto ab
ad:
	m.StepsLeft = b - 1
	eU = m.T0[F].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = c
		j = d
		k = F
		l = at
		n = a9
		o = w
		p = g
		q = v
		r = e
		s = 5
		goto a
	}
	x = eU
	goto ae
af:
	if c == 0 {
		goto v
	}
	if v != 0 {
		goto v
	}
	P = c + 4
e:
	eX = *(*int32)(unsafe.Add(a, uint32(P)))
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cl
	au = eX
	av = cl
	A = P
	goto ag
v:
	switch c {
	case 0:
		P = 28505444
		goto e
	default:
	case 2:
		goto bo
	case 6:
		goto bp
	}
	if c&1 != 0 {
		goto bq
	}
	ck = 28506972
br:
	P = ck
	goto e
bp:
	P = 28505440
	goto e
bo:
	P = 28505436
	goto e
bq:
	ck = 28505372
	goto br
ah:
	ba = 0
	eZ = m.G1
	if eZ == 2 {
		goto bs
	}
	bb = av
	aw = au
	ax = 15
	ay = 20
	cm = ba
	cn = ba
bt:
	fa = m.G1
	if fa == 2 {
		goto bu
	}
	bc = ba
bv:
	fh = m.G1
	if fh == 0 {
		goto bw
	}
	az = bb
	aA = cm
	be = cn
bx:
	fm = m.G1
	cp = 0
	if base.B2i32(fm == cp)|base.B2i32(bc == cp) != 0 {
		goto by
	}
	J = az
bz:
	fp = m.G1
	fq = m.G1
	if fq != 0 {
		goto bA
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if J&3 != 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if aB&31 != 26 {
		goto l
	}
	if aB&127002 == 53274 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aB & -131078
	ct = aB
	cu = cr
bB:
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	cv = ct
	cw = cu
	cx = base.B2i32(fs&64 == 0)
bC:
	if cx != 0 {
		goto bD
	}
	cy = 1
bE:
	if cy != 0 {
		goto bF
	}
bG:
	fv = m.G1
	if fv == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fF = m.G1
	if fF == 1 {
		i = au
		j = d
		k = av
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 6
		goto a
	}
	t = cE
	goto ai
bs:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 24
	e3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bb = e4
	aw = e9
	ax = e5
	ay = e6
	cm = e7
	cn = e8
	goto bt
x:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cD
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cA
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = be
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	cE = 0
	goto w
bu:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bc = fg
	goto bv
bw:
	fi = m.G0
	bd = fi - 16
	m.G0 = bd
	co = 12
	fj = *(*int32)(unsafe.Add(a, uint32(bb+28)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+co)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+328)))
	az = fl
	aA = bd
	be = bd + co
	goto bx
by:
	cq = 1
	m.StepsLeft = b - 1
	fn = Fn5539(m, az, aw, ax, cq, ay, be)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cq {
		cA = az
		cB = ax
		cC = ay
		cD = 0
		goto x
	}
	J = fn
	goto bz
bA:
	cv = ax
	cw = ay
	cx = aw
	goto bC
l:
	aC = int32(uint32(cr-12) >> 2)
	bf = 127
	fr = base.B2i32(uint32(aC) < uint32(bf))
	if uint32(aC) < uint32(bf) {
		goto bI
	}
	cs = bf
bJ:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = cs<<19 | 1610612736
	ct = fr
	cu = aC
	goto bB
bI:
	cs = aC
	goto bJ
bD:
	cy = fp
	goto bE
bF:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(bc == 1) != 0 {
		goto bK
	}
bL:
	goto bG
bK:
	m.StepsLeft = b - 1
	Fn5540(m, J)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fu = m.G1
	if fu == cz {
		cA = J
		cB = cv
		cC = cw
		cD = cz
		goto x
	}
	goto bL
bH:
	m.G0 = aA + 16
	cE = J
	goto w
aj:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = x
	aD = base.B2i32(x == 0)
	goto ak
al:
	if aD != 0 {
		bi = aD
		goto q
	}
	bg = x & 3
	if bg != 0 {
		bi = bg
		goto q
	}
	bh = bg
	goto am
an:
	m.StepsLeft = b - 1
	Fn5546(m, t, x)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = t
		j = d
		k = bh
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 7
		goto a
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(t+16))) = 3
	G = base.B2i32(t == 0)
	goto aq
ar:
	if G != 0 {
		goto c
	}
	if t&3 != 0 {
		goto c
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if fM&8 != 0 {
		goto c
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn10498(m, t)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		i = t
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 8
		goto a
	}
	goto c
au:
	m.StepsLeft = b - 1
	fQ = Fn8566(m, t, e)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		i = t
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 9
		goto a
	}
	h = fQ
	goto av
aw:
	if h == 0 {
		K = h
		goto b
	}
	if h&3 != 0 {
		K = h
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if fT&31 != 15 {
		K = h
		goto b
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	fV = Fn7401(m, d, 3)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		i = h
		j = d
		k = G
		l = x
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 10
		goto a
	}
	bj = fV
	goto az
aA:
	if 0 <= bj {
		K = h
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bk = base.B2i32(cF&1 == 0)
	B = cF
	goto aB
aC:
	if bk == 0 {
		goto bM
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	bl = fZ & 32
	if bl != 0 {
		aS = h
		bB = bl
		goto r
	}
	cH = bl
bN:
	bm = cH
	goto aD
bM:
	cG = base.B2i32(B < 0)
	if B < 0 {
		cH = cG
		goto bN
	}
	aS = h
	bB = cG
	goto r
aE:
	cI = 0
	f1 = m.G1
	if f1 == 2 {
		goto bO
	}
	Z = B
	cK = cI
bP:
	f8 = m.G1
	if f8 == 2 {
		goto bQ
	}
	bn = cI
bR:
	gf = m.G1
	if gf != 0 {
		goto bS
	}
	aE = base.B2i32(Z&1 == 0)
bT:
	gg = m.G1
	if gg == 0 {
		goto bU
	}
	bo = Z
	aF = aE
bV:
	gh = m.G1
	cQ = 0
	if base.B2i32(gh == cQ)|base.B2i32(bn == cQ) != 0 {
		goto bW
	}
	bp = bo
bX:
	gk = m.G1
	if gk == 0 {
		goto bY
	}
	aG = bp
	cR = aF
bZ:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bn == 1) != 0 {
		goto b0
	}
	cT = aG
b1:
	gp = m.G1
	if gp == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gz = m.G1
	if gz == 1 {
		i = h
		j = bm
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 11
		goto a
	}
	aa = aH
	goto aF
bO:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	Z = f6
	cK = f7
	goto bP
y:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = cW
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cU
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = cV
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 8
	aH = 0
	goto f
bQ:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	bn = ge
	goto bR
bS:
	aE = cK
	goto bT
bU:
	if aE != 0 {
		aG = Z
		cR = aE
		goto bZ
	}
	cL = 0
	cM = Z >> 1
	cN = cL - cM
	cO = base.B2i32(cM == -1073741824)
	if cO != cL {
		bo = cO
		aF = cN
		goto bV
	}
	cP = 1
	aH = cN<<(uint(cP)%32) | cP
	goto f
bW:
	m.StepsLeft = b - 1
	gi = Fn4138(m, aF)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cU = bo
		cV = aF
		cW = 0
		goto y
	}
	bp = gi
	goto bX
bY:
	aH = bp
	goto f
b0:
	m.StepsLeft = b - 1
	gm = Fn4189(m, aG)
	a = m.M
	b = m.StepsLeft
	cS = 1
	gn = m.G1
	if gn == cS {
		cU = aG
		cV = cR
		cW = cS
		goto y
	}
	cT = gm
	goto b1
b2:
	aH = cT
	goto f
aG:
	gB = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aI = gB
	goto aH
aI:
	cY = 0
	gD = m.G1
	if gD == 2 {
		goto b3
	}
	S = aa
	ab = aI
	cZ = cY
b4:
	gL = m.G1
	if gL == 2 {
		goto b5
	}
	aJ = cY
b6:
	gS = m.G1
	c0 = 1
	gT = m.G1
	if gT != 0 {
		goto b7
	}
	aK = base.B2i32(S&c0 == 0)
b8:
	if aK != 0 {
		goto b9
	}
	c1 = c0
ca:
	if c1 != 0 {
		goto cb
	}
	C = S
cc:
	gY = m.G1
	if gY != 0 {
		goto cd
	}
	aL = base.B2i32(C == 0)
ce:
	gZ = m.G1
	if gZ == 0 {
		goto cf
	}
cg:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(aJ == 1) != 0 {
		goto ch
	}
	bs = C
ci:
	g4 = m.G1
	if g4 == 0 {
		goto cj
	}
	T = bs
m:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aJ == 2) != 0 {
		goto ck
	}
	c4 = T
cl:
	g8 = m.G1
	if g8 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hi = m.G1
	if hi == 1 {
		i = aI
		j = aa
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 12
		goto a
	}
	aN = aM
	goto aJ
b3:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 12
	gH = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(bq)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	S = gI
	ab = gK
	cZ = gJ
	goto b4
n:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bv
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bu
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	aM = 0
	goto g
b5:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	aJ = gR
	goto b6
b7:
	aK = cZ
	goto b8
b9:
	c1 = gS
	goto ca
cb:
	gU = m.G1
	c2 = 0
	if base.B2i32(gU == c2)|base.B2i32(aJ == c2) != 0 {
		goto cn
	}
	br = S
co:
	gX = m.G1
	if gX == 0 {
		goto cp
	}
	C = br
	goto cc
cn:
	m.StepsLeft = b - 1
	gV = Fn7357(m, S, ab, 3697)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		bt = S
		bu = aK
		bv = 0
		goto n
	}
	br = gV
	goto co
cp:
	aM = br
	goto g
cd:
	aL = aK
	goto ce
cf:
	if aL != 0 {
		T = C
		goto m
	}
	if C&2 != 0 {
		T = C
		goto m
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if g0&31 != 10 {
		T = C
		goto m
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	g2 = Fn4203(m, C, ab)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	g3 = m.G1
	if g3 == c3 {
		bt = C
		bu = aL
		bv = c3
		goto n
	}
	bs = g2
	goto ci
cj:
	aM = bs
	goto g
ck:
	m.StepsLeft = b - 1
	g6 = Fn7390(m, T, ab)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		bt = T
		bu = aL
		bv = 2
		goto n
	}
	c4 = g6
	goto cl
cm:
	aM = c4
	goto g
aK:
	c5 = 0
	hk = m.G1
	if hk == 2 {
		goto cq
	}
	ac = aN
	c7 = c5
cr:
	hr = m.G1
	if hr == 2 {
		goto cs
	}
	bx = c5
ct:
	hy = m.G1
	if hy != 0 {
		goto cu
	}
	aO = base.B2i32(ac&1 == 0)
cv:
	hz = m.G1
	if hz == 0 {
		goto cw
	}
	by = ac
	aP = aO
cx:
	hA = m.G1
	dd = 0
	if base.B2i32(hA == dd)|base.B2i32(bx == dd) != 0 {
		goto cy
	}
	bz = by
cz:
	hD = m.G1
	if hD == 0 {
		goto cA
	}
	aQ = bz
	de = aP
cB:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(bx == 1) != 0 {
		goto cC
	}
	dg = aQ
cD:
	hH = m.G1
	if hH == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hR = m.G1
	if hR == 1 {
		i = aN
		j = aa
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 13
		goto a
	}
	bA = aR
	goto aL
cq:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(c6)))
	hq = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	ac = hp
	c7 = hq
	goto cr
z:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dj
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dh
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = di
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 8
	aR = 0
	goto h
cs:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	bx = hx
	goto ct
cu:
	aO = c7
	goto cv
cw:
	if aO != 0 {
		aQ = ac
		de = aO
		goto cB
	}
	c8 = 0
	c9 = ac >> 1
	da = c8 - c9
	db = base.B2i32(c9 == -1073741824)
	if db != c8 {
		by = db
		aP = da
		goto cx
	}
	dc = 1
	aR = da<<(uint(dc)%32) | dc
	goto h
cy:
	m.StepsLeft = b - 1
	hB = Fn4138(m, aP)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		dh = by
		di = aP
		dj = 0
		goto z
	}
	bz = hB
	goto cz
cA:
	aR = bz
	goto h
cC:
	m.StepsLeft = b - 1
	hF = Fn4189(m, aQ)
	a = m.M
	b = m.StepsLeft
	df = 1
	hG = m.G1
	if hG == df {
		dh = aQ
		di = de
		dj = df
		goto z
	}
	dg = hF
	goto cD
cE:
	aR = dg
	goto h
aM:
	hU = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	aT = hU
	goto aN
aO:
	dl = 0
	hW = m.G1
	if hW == 2 {
		goto cF
	}
	U = B
	ad = aT
	dm = dl
cG:
	h4 = m.G1
	if h4 == 2 {
		goto cH
	}
	aU = dl
cI:
	ib = m.G1
	dn = 1
	ic = m.G1
	if ic != 0 {
		goto cJ
	}
	aV = base.B2i32(U&dn == 0)
cK:
	if aV != 0 {
		goto cL
	}
	do = dn
cM:
	if do != 0 {
		goto cN
	}
	D = U
cO:
	ii = m.G1
	if ii != 0 {
		goto cP
	}
	aW = base.B2i32(D == 0)
cQ:
	ij = m.G1
	if ij == 0 {
		goto cR
	}
cS:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(aU == 1) != 0 {
		goto cT
	}
	bE = D
cU:
	io = m.G1
	if io == 0 {
		goto cV
	}
	V = bE
o:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(aU == 2) != 0 {
		goto cW
	}
	dr = V
cX:
	is = m.G1
	if is == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iC = m.G1
	if iC == 1 {
		i = aT
		j = bB
		k = G
		l = B
		n = A
		o = w
		p = g
		q = v
		r = e
		s = 14
		goto a
	}
	ds = aX
	goto aP
cF:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 12
	h0 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	h2 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	U = h1
	ad = h3
	dm = h2
	goto cG
p:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = bH
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	aX = 0
	goto i
cH:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	aU = ia
	goto cI
cJ:
	aV = dm
	goto cK
cL:
	do = ib
	goto cM
cN:
	id = m.G1
	dp = 0
	if base.B2i32(id == dp)|base.B2i32(aU == dp) != 0 {
		goto cZ
	}
	bD = U
c0:
	ih = m.G1
	if ih == 0 {
		goto c1
	}
	D = bD
	goto cO
cZ:
	m.StepsLeft = b - 1
	ie = Fn7357(m, U, ad, 3697)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		bF = U
		bG = aV
		bH = 0
		goto p
	}
	bD = ie
	goto c0
c1:
	aX = bD
	goto i
cP:
	aW = aV
	goto cQ
cR:
	if aW != 0 {
		V = D
		goto o
	}
	if D&2 != 0 {
		V = D
		goto o
	}
	ik = *(*int32)(unsafe.Add(a, uint32(D)))
	if ik&31 != 10 {
		V = D
		goto o
	}
	goto cS
cT:
	m.StepsLeft = b - 1
	im = Fn4203(m, D, ad)
	a = m.M
	b = m.StepsLeft
	dq = 1
	in = m.G1
	if in == dq {
		bF = D
		bG = aW
		bH = dq
		goto p
	}
	bE = im
	goto cU
cV:
	aX = bE
	goto i
cW:
	m.StepsLeft = b - 1
	iq = Fn7390(m, V, ad)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		bF = V
		bG = aW
		bH = 2
		goto p
	}
	dr = iq
	goto cX
cY:
	aX = dr
	goto i
aQ:
	m.G0 = W + 16
	m.StepsLeft = b
	return K
}
func Fn8835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cp, cq, cr, cs, ct, h, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, l, e, d, n, a6, a7, a8, a9, q, r, cE, cF, cG, cH, cI int32
	var cJ, cK, o, cL, cM, ba, bb, cN, i, p, f, g, cO, G, bc, bd int32
	var aB, aC, aD, cP, cQ, S, T, cR, be, cS, cT, U, cU, C, aE, V int32
	var bf, bg, W, E, bh, aF, bi, bj, bk, bl, bm, bn, cV, X, H, bo int32
	var bp, aG, aH, cW, cX, Y, Z, cY, cZ, bq, c0, aa, c1, br, aI, bs int32
	var I, aJ, ab, c2, J, c3, c4, ac, ad, ae, c5, c6, c7, F, c8, aK int32
	var c9, aL, bt, bu, bv, bw, da, bx, by, aM, bz, bA, db, bB, dc, af int32
	var bC, bD, bE, bF, bG, dd, bH, bI, bJ, bK, bL, ag, bM, bN, bO, ah int32
	var ai, K, bP, bQ, L, bR, de, aN, bS, df, aj, ak, N, dg, bT, dh int32
	var di, dj, bU, dk, dl, dm, bV, bW, aO, al, O, dn, aP, am, bX, bY int32
	var bZ, b0, do, D, an, b1, b2, aQ, ao, aR, aS, dp, b3, dq, dr, ap int32
	var aq, ds, dt, du, ar, dv, aT, aU, b4, dw, b5, b6, as, at, b7, au int32
	var aV, av, aW, aX, dx, dy, b8, dz, aw, aY, dA, dB, dC, aZ, dD, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, dE, j, P, ch, ci, a0, Q, a1, a2 int32
	var dF, cj, ax, R, dG, ck, dH, dI, dJ, ay, dK, dL, dM, az, dN, dO int32
	var cl, cm, dP, cn, a3, dQ, dR, a4, dS, dT, dU, a5, dV, aA, dW, co int32
	var c, dX, s, t, u, v, w, x, y, z, A, dY, dZ, d0, d1, d2 int32
	var d3, k, d4, d5, d6 int32
	B = 0
	cp = m.G1
	if cp == 2 {
		goto d
	}
	l = l0
	e = l1
	d = l2
	n = l3
	a6 = B
	a7 = B
	a8 = B
	a9 = B
	q = B
	r = B
e:
	cE = m.G1
	if cE == 2 {
		goto f
	}
	o = B
g:
	cL = m.G1
	if cL == 0 {
		goto h
	}
	i = a6
	p = a7
	f = a8
	g = a9
i:
	cO = m.G1
	if cO == 0 {
		goto j
	}
k:
	G = l
	bc = n
	bd = i
	aB = p
	aC = q
	aD = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto m
	}
	S = bc
	T = bd
n:
	cR = m.G1
	be = 0
	if base.B2i32(cR == be)|base.B2i32(o == be) != 0 {
		goto o
	}
	U = T
p:
	cU = m.G1
	if cU == 0 {
		goto q
	}
	bi = G
	bj = S
	bk = U
	bl = aB
	bm = aC
	bn = aD
r:
	cV = m.G1
	if cV == 0 {
		goto s
	}
	X = bi
	H = bj
	bo = bk
	bp = bl
	aG = bm
	aH = bn
t:
	cW = m.G1
	if cW == 0 {
		goto u
	}
	Y = bo
	Z = bp
v:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	aa = Y
x:
	c1 = m.G1
	if c1 == 0 {
		goto y
	}
	br = Z
z:
	aI = X
	bs = aa
	I = br
	aJ = aG
	ab = aH
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	ac = aI
	ad = bs
	ae = aJ
C:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	F = ad
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	bu = I
	bv = ae
	bw = ab
G:
	da = m.G1
	if da == 0 {
		c = F
		goto a
	}
	bx = ac
	by = F
	aM = bu
	bz = bv
	bA = bw
H:
	db = m.G1
	if db == 0 {
		goto I
	}
	af = bx
	bC = H
	bD = by
	bE = aM
	bF = bz
	bG = bA
J:
	dd = m.G1
	if dd == 0 {
		goto K
	}
	bL = af
	ag = e
	bM = bC
	bN = bD
	bO = f
	ah = bF
L:
	ai = bL
	K = bM
	bP = bN
	bQ = bE
	L = bO
	bR = bG
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto N
	}
	aj = bP
	ak = bQ
	N = bR
O:
	dg = m.G1
	if N != 0 {
		goto P
	}
	bT = 1
Q:
	if bT != 0 {
		goto R
	}
	aO = ai
	al = ak
	O = L
S:
	dn = m.G1
	if dn == 0 {
		goto T
	}
	bY = aO
	bZ = K
	b0 = aj
U:
	do = m.G1
	if do == 0 {
		goto V
	}
	D = bY
	an = ag
	b1 = bZ
	b2 = b0
	aQ = al
	ao = O
	aR = ah
	aS = N
W:
	dp = m.G1
	if dp == 0 {
		goto X
	}
	ap = b1
	aq = b2
Y:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
	ar = aq
aa:
	dv = m.G1
	if dv == 0 {
		goto ab
	}
	as = D
	at = an
	b7 = ap
	au = ar
	aV = aQ
	av = ao
	aW = aR
	aX = aS
ac:
	dx = m.G1
	if dx == 0 {
		goto ad
	}
	aw = as
	aY = b7
ae:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(o == 5) != 0 {
		goto af
	}
	aZ = au
ag:
	dD = m.G1
	if dD == 0 {
		c = aZ
		goto a
	}
	b9 = aw
	ca = at
	cb = aY
	cc = aZ
	cd = aV
	ce = av
	cf = aW
	cg = aX
ah:
	dE = m.G1
	if dE == 0 {
		goto ai
	}
	j = b9
	P = ca
	ch = cb
	ci = cc
	a0 = cd
	Q = ce
	a1 = cf
	a2 = cg
aj:
	dF = m.G1
	if dF == 0 {
		goto ak
	}
	ax = ch
	R = ci
al:
	dG = m.G1
	if dG == 0 {
		goto am
	}
	ay = ax
an:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(o == 6) != 0 {
		goto ao
	}
	az = R
ap:
	dN = m.G1
	if dN == 0 {
		goto aq
	}
	cn = ay
	a3 = az
ar:
	dQ = m.G1
	if dQ == 0 {
		goto as
	}
	a4 = j
at:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(o == 7) != 0 {
		goto au
	}
	a5 = a3
av:
	dV = m.G1
	if dV == 0 {
		c = a5
		goto a
	}
	aA = a5
c:
	dW = m.G1
	if dW != 0 {
		goto aw
	}
	co = -1
ax:
	c = co
a:
	dX = m.G1
	if dX == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 40
	ct = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = cu
	e = cD
	d = cv
	n = cw
	a6 = cx
	a7 = cy
	a8 = cz
	a9 = cA
	q = cB
	r = cC
	goto e
b:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = A
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = z
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 40
	m.StepsLeft = b
	return 0
f:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	o = cK
	goto g
h:
	cM = m.G0
	ba = cM - 16
	m.G0 = ba
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	i = bb
	p = cN
	f = n + 1
	g = ba
	goto i
j:
	switch p {
	case 0:
		af = l
		bC = n
		bD = i
		bE = p
		bF = q
		bG = r
		goto J
	case 1, 2, 3:
		b9 = l
		ca = e
		cb = n
		cc = i
		cd = p
		ce = f
		cf = q
		cg = r
		goto ah
	default:
		aA = i
		goto c
	case 5:
		D = l
		an = e
		b1 = n
		b2 = i
		aQ = p
		ao = f
		aR = q
		aS = r
		goto W
	case 6:
		j = l
		P = e
		ch = n
		ci = i
		a0 = p
		Q = f
		a1 = q
		a2 = r
		goto aj
	case 7:
		c = i
		goto a
	case 8:
	case 9:
		X = l
		H = n
		bo = i
		bp = p
		aG = q
		aH = r
		goto t
	case 10:
		as = l
		at = e
		b7 = n
		au = i
		aV = p
		av = f
		aW = q
		aX = r
		goto ac
	}
	goto k
m:
	cQ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	S = cQ
	T = g + 12
	goto n
o:
	m.StepsLeft = b - 1
	cS = Fn8835(m, S, e, T, f)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		s = G
		t = e
		u = S
		v = T
		w = aB
		x = f
		y = aC
		z = aD
		A = 0
		goto b
	}
	U = cS
	goto p
q:
	if U != 0 {
		c = U
		goto a
	}
	C = -1
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == C {
		goto az
	}
	bf = aE + V
aA:
	bg = base.B2i32(V == -1)
	if V == -1 {
		goto aB
	}
	W = bf
aC:
	if uint32(aE^-1) < uint32(V) {
		goto aD
	}
	E = W
aE:
	bh = base.B2i32(E < 0)
	if E < 0 {
		c = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	aF = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aF != 0 {
		G = aF
		bc = E
		bd = C
		aB = bh
		aC = W
		aD = bg
		goto l
	}
	bi = aF
	bj = E
	bk = C
	bl = bh
	bm = W
	bn = bg
	goto r
az:
	bf = C
	goto aA
aB:
	W = C
	goto aC
aD:
	E = C
	goto aE
s:
	c = 0
	goto a
u:
	cX = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = cX
	Z = g + 12
	goto v
w:
	m.StepsLeft = b - 1
	cZ = Fn8835(m, Y, e, Z, f)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c0 = m.G1
	if c0 == bq {
		s = X
		t = e
		u = H
		v = Y
		w = Z
		x = f
		y = aG
		z = aH
		A = bq
		goto b
	}
	aa = cZ
	goto x
y:
	if aa != 0 {
		c = aa
		goto a
	}
	br = 0
	goto z
B:
	J = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	c3 = base.B2i32(J == 0)
	if J == 0 {
		bx = J
		by = c3
		aM = I
		bz = aJ
		bA = ab
		goto H
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ac = J
	ad = c4
	ae = g + 8
	goto C
D:
	m.StepsLeft = b - 1
	c6 = Fn8835(m, ad, e, ae, f)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		s = ac
		t = e
		u = H
		v = ad
		w = I
		x = f
		y = ae
		z = ab
		A = 2
		goto b
	}
	F = c6
	goto E
F:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aK != c9 {
		goto aF
	}
	aL = I
aG:
	bt = base.B2i32(F == 0)
	if F == 0 {
		aI = ac
		bs = F
		I = aL
		aJ = bt
		ab = aK
		goto A
	}
	bu = aL
	bv = bt
	bw = aK
	goto G
aF:
	aL = 1
	goto aG
I:
	if aM == 0 {
		dc = *(*int32)(unsafe.Add(a, uint32(g)+12))
		*(*int32)(unsafe.Add(a, uint32(d))) = dc
		c = 0
		goto a
	}
	if H != 0 {
		goto aH
	}
	bB = -2
aI:
	c = bB
	goto a
aH:
	bB = -1
	goto aI
K:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(af+4)))
	bJ = af + 8
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(bK) <= uint32(bI) {
		c = bH
		goto a
	}
	bL = 0
	ag = e + 60
	bM = bI
	bN = bH
	bO = bK
	ah = bJ
	goto L
N:
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	bS = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	df = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	aj = aN
	ak = bS
	N = base.B2i32(bS == df)
	goto O
P:
	bT = dg
	goto Q
R:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(o == 3) != 0 {
		goto aJ
	}
	bU = ak
aK:
	dk = m.G1
	if dk != 0 {
		goto aL
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ah)))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = dl
	bW = dm
aM:
	aO = bW
	al = bU
	O = bV
	goto S
aJ:
	m.StepsLeft = b - 1
	di = Fn8846(m, K, L, aj)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		s = ai
		t = ag
		u = K
		v = aj
		w = ak
		x = L
		y = ah
		z = N
		A = 3
		goto b
	}
	bU = di
	goto aK
aL:
	bV = L
	bW = ai
	goto aM
T:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	am = K + al
	bX = base.B2i32(uint32(am) < uint32(O))
	if uint32(am) < uint32(O) {
		ai = aP
		K = am
		bP = bX
		bQ = al
		L = O
		bR = N
		goto M
	}
	bY = aP
	bZ = am
	b0 = bX
	goto U
V:
	c = 0
	goto a
X:
	b3 = *(*int32)(unsafe.Add(a, uint32(D+16)))
	dq = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if b3 != dq {
		aA = b3
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ap = dr
	aq = g + 12
	goto Y
Z:
	m.StepsLeft = b - 1
	dt = Fn8835(m, ap, an, aq, ao)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		s = D
		t = an
		u = ap
		v = aq
		w = aQ
		x = ao
		y = aR
		z = aS
		A = 4
		goto b
	}
	ar = dt
	goto aa
ab:
	if ar != 0 {
		c = ar
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if aT != 0 {
		goto aN
	}
	b6 = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	c = 0
	goto a
aN:
	aU = -1
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dw = base.I32_div_u_s(aU, aT)
	if uint32(dw) <= uint32(b4) {
		c = aU
		goto a
	}
	b5 = aT * b4
	if b5 < 0 {
		c = aU
		goto a
	}
	b6 = b5
	goto aO
ad:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(as+4))))
	b8 = dy & 128
	if b8 != 0 {
		aA = au
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(as+20)))
	aw = dz
	aY = b8
	goto ae
af:
	m.StepsLeft = b - 1
	dB = Fn8835(m, aw, at, d, av)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		s = aw
		t = at
		u = aY
		v = au
		w = aV
		x = av
		y = aW
		z = aX
		A = 5
		goto b
	}
	aZ = dB
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = 0
	goto a
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if base.I32_popcnt(cj) == 1 {
		ax = base.I32_ctz(cj)
		R = 0
		goto al
	}
	c = 0
	goto a
am:
	switch ax {
	case 0:
	case 1, 2, 3:
		cn = ax
		a3 = R
		goto ar
	default:
		c = R
		goto a
	}
	ck = 4
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(j+ck))))
	if dH&ck == 0 {
		dJ = *(*int32)(unsafe.Add(a, uint32(j+24)))
		ay = dJ
		goto an
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j+36)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dI
	c = 0
	goto a
ao:
	m.StepsLeft = b - 1
	dL = Fn8835(m, ay, P, d, Q)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		s = j
		t = P
		u = ay
		v = R
		w = a0
		x = Q
		y = a1
		z = a2
		A = 6
		goto b
	}
	az = dL
	goto ap
aq:
	if az != 0 {
		c = az
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j+36))) = dO
	cl = 4
	cm = j + cl
	dP = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = dP | cl
	c = 0
	goto a
as:
	dR = *(*int32)(unsafe.Add(a, uint32(j+24)))
	a4 = dR
	goto at
au:
	m.StepsLeft = b - 1
	dT = Fn8835(m, a4, P, d, Q)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		s = a4
		t = P
		u = cn
		v = a3
		w = a0
		x = Q
		y = a1
		z = a2
		A = 7
		goto b
	}
	a5 = dT
	goto av
aw:
	co = aA
	goto ax
ay:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
}
func Fn9453(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b2, b3, b4, b5, b6, t, b7, b8, b9, ca, cb, cc, cd, ce, b int32
	var e, aW, aX, d, aY, f, I, cf, cg, ch, ci, cj, ck, cl, g, cm int32
	var cn, aZ, a0, i, ad, j, co, ae, cp, a1, a2, a3, av, aw, cq, a4 int32
	var cr, y, z, cs, ct, cu, cv, cw, cx, cy, cz, J, cA, cB, cC, cD int32
	var cE, cF, cG, a5, cH, cI, cJ, ax, cK, a6, a7, cL, cM, cN, cO, cP int32
	var cQ, cR, a8, cS, cT, cU, cV, cW, a9, cX, cY, ba, cZ, c0, c1, c2 int32
	var c3, c4, c5, x, c6, c7, c8, c9, da, db, dc, ay, dd, az, de, df int32
	var bb, bc, bd, aA, dg, be, dh, di, dj, bf, dk, dl, bg, dm, dn, do int32
	var dp, dq, bh, dr, ds, dt, du, dv, dw, dx, dy, bi, K, bj, dz, af int32
	var ag, dA, bk, bl, ah, ai, dB, bm, dC, dD, dE, bn, aj, dF, bo, bp int32
	var dG, dH, aB, dI, dJ, bq, br, k, bs, h, bt, dK, A, dL, bu, dM int32
	var aC, bv, dN, dO, bw, dP, dQ, L, bx, by, B, aD, dR, bz, N, C int32
	var dS, bA, dT, dU, dV, dW, dX, dY, dZ, d0, ak, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, bB, d9, ea, bC, eb, ec, ed, ee, ef, eg, bD, eh, ei int32
	var ej, ek, el, bE, em, O, en, bF, aE, eo, bG, ep, bH, bI, aF, aG int32
	var eq, aH, al, er, es, u, D, aI, et, bJ, am, E, eu, P, ev, bK int32
	var ew, aJ, Q, F, ex, bL, ey, ez, eA, eB, eC, bM, eD, eE, an, bN int32
	var eF, aK, eG, eH, eI, eJ, eK, eL, eM, eN, bO, eO, eP, aL, eQ, bP int32
	var eR, eS, aM, eT, eU, eV, eW, eX, eY, bQ, eZ, e0, e1, bR, e2, R int32
	var e3, S, e4, e5, e6, bS, e7, e8, e9, ao, T, ap, aq, fa, U, V int32
	var ar, W, fb, bT, X, Y, Z, G, fc, H, aa, ab, ac, fd, bU, fe int32
	var bV, bW, ff, aN, aO, aP, aQ, fg, fh, as, fi, fj, fk, aR, at, aS int32
	var aT, aU, fl, fm, fn, fo, fp, fq, fr, bX, fs, ft, aV, au, fu, fv int32
	var fw, fx, fy, fz, fA, bY, fB, fC, bZ, fD, b0, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, b1, fM, fN, fO, fP, fQ, l, n, o, p, q, r, s int32
	var fR, fS, fT, fU, fV, fW, v, fX, fY, fZ int32
	w = 0
	b2 = m.G1
	if b2 == 2 {
		goto r
	}
	b = l0
	e = l1
	aW = w
	aX = w
	d = w
	aY = w
	f = w
	I = w
s:
	cf = m.G1
	if cf == 2 {
		goto t
	}
	g = w
u:
	cm = m.G1
	if cm == 0 {
		goto v
	}
	i = aW
	ad = aX
	j = aY
w:
	co = m.G1
	if co == 0 {
		goto x
	}
	ae = ad
y:
	cp = m.G1
	if cp == 0 {
		goto z
	}
	av = i
	aw = ae
A:
	cq = m.G1
	a4 = 0
	if base.B2i32(cq == a4)|base.B2i32(g == a4) != 0 {
		goto B
	}
C:
	y = av
	z = aw
f:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	bi = y
I:
	K = bi
	bj = z
J:
	dz = m.G1
	if dz == 0 {
		goto K
	}
	af = bj
	ag = I
L:
	dA = m.G1
	if dA == 0 {
		goto M
	}
	ah = K
	ai = af
N:
	dB = m.G1
	if ai != 0 {
		goto O
	}
	bm = 1
P:
	if bm != 0 {
		goto Q
	}
	aj = ah
R:
	dF = m.G1
	if dF == 0 {
		goto S
	}
	bq = aj
	br = ag
T:
	k = bq
	bs = ai
	h = br
U:
	bt = 12288
	dK = m.G1
	if dK != 0 {
		goto V
	}
	A = base.B2i32(k&bt == bt)
W:
	dL = m.G1
	if dL == 0 {
		goto X
	}
	B = k
	aD = A
Y:
	dR = m.G1
	if dR == 0 {
		goto Z
	}
	N = aD
	C = f
aa:
	dS = m.G1
	if C != 0 {
		goto ab
	}
	bA = 1
ac:
	if bA != 0 {
		goto ad
	}
	aF = B
	aG = N
ae:
	eq = m.G1
	if eq == 0 {
		X = aG
		Y = d
		Z = C
		G = aF&-3145729 | 1048576
		goto b
	}
	aH = aF
	al = aG
h:
	er = m.G1
	if er == 0 {
		goto af
	}
	u = aH
	D = al
	aI = C
ag:
	et = m.G1
	if et == 0 {
		goto ah
	}
	am = d
	E = aI
ai:
	eu = m.G1
	if eu == 0 {
		goto aj
	}
	P = am
ak:
	ev = m.G1
	if ev == 0 {
		goto al
	}
	Q = u
	F = D
am:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(g == 5) != 0 {
		goto an
	}
	R = E
ao:
	e3 = m.G1
	if e3 != 0 {
		goto ap
	}
	S = j + 12
aq:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(g == 6) != 0 {
		goto ar
	}
	bS = Q
as:
	e7 = m.G1
	if e7 == 0 {
		goto at
	}
	ao = bS
	T = F
	ap = S
	aq = R
au:
	fa = m.G1
	if fa == 0 {
		goto av
	}
	U = ao
	V = T
	ar = ap
	W = aq
aw:
	fb = m.G1
	if fb != 0 {
		goto ax
	}
	if uint32(W) <= uint32(e) {
		H = U
		aa = V
		ab = ar
		ac = W
		goto c
	}
	if V == 1048576 {
		H = U
		aa = V
		ab = ar
		ac = W
		goto c
	}
	bT = U & -3145729
ay:
	X = V
	Y = ar
	Z = W
	G = bT
b:
	fc = m.G1
	if fc == 0 {
		goto az
	}
aA:
	H = G
	aa = X
	ab = Y
	ac = Z
c:
	fd = m.G1
	if fd == 0 {
		goto aB
	}
	aN = H
	aO = aa
	aP = ab
	aQ = ac
aC:
	fg = m.G1
	if fg == 0 {
		goto aD
	}
	as = b
aE:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(g == 7) != 0 {
		goto aF
	}
aG:
	fk = m.G1
	if fk == 0 {
		goto aH
	}
	aR = as
	at = aN
	aS = aO
	aT = aP
	aU = aQ
i:
	fl = m.G1
	if fl == 0 {
		goto aI
	}
aJ:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(g == 8) != 0 {
		goto aK
	}
aL:
	fQ = m.G1
	if fQ == 0 {
		goto aM
	}
	m.StepsLeft = c
	return
r:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 32
	b6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = b7
	e = ce
	aW = b8
	aX = b9
	d = ca
	aY = cb
	f = cc
	I = cd
	goto s
a:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = s
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 32
	m.StepsLeft = c
	return
t:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	g = cl
	goto u
v:
	cn = m.G0
	aZ = cn - 16
	m.G0 = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	i = a0
	ad = base.B2i32(a0&542720 == 0)
	j = aZ
	goto w
x:
	if ad != 0 {
		K = i
		bj = ad
		goto J
	}
	ae = base.B2i32(b == 0)
	goto y
z:
	if ae != 0 {
		y = i
		z = ae
		goto f
	}
	a1 = b & 3
	if a1 != 0 {
		y = i
		z = a1
		goto f
	}
	a2 = base.B2i32(i&16415 != 16389)
	if i&16415 != 16389 {
		y = i
		z = a2
		goto f
	}
	a3 = i & -16411
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	av = a3
	aw = a2
	goto A
B:
	m.StepsLeft = c - 1
	Fn5122(m, b)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		l = b
		n = av
		o = aw
		p = d
		q = f
		r = I
		s = 0
		goto a
	}
	goto C
D:
	ct = m.G1
	if ct == 2 {
		goto aN
	}
	J = b
aO:
	cA = m.G1
	if cA == 2 {
		goto aP
	}
	a5 = 0
aQ:
	cH = m.G1
	if cH == 0 {
		goto aR
	}
	ax = J
aS:
	cK = m.G1
	a6 = 0
	if base.B2i32(cK == a6)|base.B2i32(a5 == a6) != 0 {
		goto aT
	}
aU:
	cM = m.G1
	if cM == 0 {
		goto aV
	}
d:
	a9 = 1
	cX = m.G1
	if cX == a9 {
		l = b
		n = y
		o = z
		p = d
		q = f
		r = I
		s = a9
		goto a
	}
	goto E
aN:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	J = cz
	goto aO
aW:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = a7
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + a8
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ax
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + a8
	goto d
aP:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	a5 = cG
	goto aQ
aR:
	if J == 0 {
		goto d
	}
	if J&3 != 0 {
		goto d
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if cI&8 == 0 {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = cJ
	goto aS
aT:
	a7 = 0
	m.StepsLeft = c - 1
	Fn4979(m, ax, 25291058, a7)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aW
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ba = 0
	cZ = m.G1
	if cZ == 2 {
		goto aX
	}
	x = b
aY:
	c6 = m.G1
	if c6 == 2 {
		goto aZ
	}
	ay = ba
a0:
	dd = m.G1
	if dd != 0 {
		goto a1
	}
	az = base.B2i32(x == 0)
a2:
	de = m.G1
	df = m.G1
	if df != 0 {
		goto a3
	}
	if az != 0 {
		goto g
	}
	if x&3 != 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if bb&2048 != 0 {
		goto g
	}
	bc = base.B2i32(bb&16415 != 16389)
a4:
	if bc != 0 {
		goto a5
	}
	bd = 1
a6:
	aA = 0
	dg = m.G1
	if base.B2i32(dg == aA)|base.B2i32(ay == aA) != 0 {
		goto a7
	}
	be = aA
a8:
	if be != 0 {
		goto a9
	}
ba:
	di = m.G1
	if di == 0 {
		goto j
	}
g:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(ay == 1) != 0 {
		goto bb
	}
bc:
	dl = m.G1
	if dl == 0 {
		goto bd
	}
j:
	dw = m.G1
	if dw == 1 {
		l = b
		n = y
		o = z
		p = d
		q = f
		r = I
		s = 2
		goto a
	}
	goto G
aX:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	x = c5
	goto aY
k:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = bg
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bh = 4
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bh
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = x
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + bh
	goto j
aZ:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ay = dc
	goto a0
a1:
	az = ba
	goto a2
a3:
	bc = az
	goto a4
a5:
	bd = de
	goto a6
a7:
	be = bd
	goto a8
a9:
	m.StepsLeft = c - 1
	Fn9456(m, x)
	a = m.M
	c = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bg = 0
		goto k
	}
	goto ba
bb:
	m.StepsLeft = c - 1
	Fn5120(m, x)
	a = m.M
	c = m.StepsLeft
	bf = 1
	dk = m.G1
	if dk == bf {
		bg = bf
		goto k
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dy = *(*int32)(unsafe.Add(a, uint32(b)))
	bi = dy
	goto I
K:
	af = base.B2i32(uint32(K&532676608) < 12582912)
	ag = 1
	goto L
M:
	if af != 0 {
		k = K
		bs = af
		h = ag
		goto U
	}
	bk = 127
	bl = int32(uint32(K)>>22) & bk
	ah = bl
	ai = base.B2i32(bl != bk)
	goto N
O:
	bm = dB
	goto P
Q:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(g == 3) != 0 {
		goto be
	}
	bn = ah
bf:
	aj = bn
	goto R
be:
	m.StepsLeft = c - 1
	dD = Fn4504(m, b)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		l = b
		n = ah
		o = ai
		p = d
		q = f
		r = ag
		s = 3
		goto a
	}
	bn = dD
	goto bf
S:
	bo = 0
	if aj < bo {
		aB = bo
		goto l
	}
	bp = aj & 16777215
	dG = *(*int32)(unsafe.Add(a, _consts[45]))
	if dG <= bp {
		aB = 0
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bp<<4)+uint32(_consts[46])))
	aB = dH
l:
	dI = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)))
	bq = dJ
	br = dI
	goto T
V:
	A = bs
	goto W
X:
	if A != 0 {
		aN = k
		aO = A
		aP = d
		aQ = f
		goto aC
	}
	if k&8192 == 0 {
		goto bg
	}
	if k&1073745920 != 0 {
		goto bh
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b+20)))
	L = dQ
m:
	if e < 0 {
		aR = b
		at = L
		aS = A
		aT = d
		aU = f
		goto i
	}
	if L < e {
		aR = b
		at = L
		aS = A
		aT = d
		aU = f
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	by = bx & 3145728
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = by
	B = bx
	aD = by
	goto Y
bg:
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	if k&31 != 26 {
		goto e
	}
	if k&118810 == 53274 {
		goto e
	}
	if k&131072 != 0 {
		goto bi
	}
	bu = 1610612736
bj:
	aC = bu
bk:
	bv = 66584576
	if aC&bv != bv {
		goto bl
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dN+16))))
	bw = dO
bm:
	L = bw - h - 16
	goto m
e:
	dM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aC = dM
	goto bk
bi:
	bu = 1879048193
	goto bj
bl:
	bw = int32(uint32(aC)>>17)&508 + 12
	goto bm
bh:
	dP = *(*int32)(unsafe.Add(a, uint32(b+12)))
	L = dP
	goto m
Z:
	if e != 0 {
		u = B
		D = aD
		aI = f
		goto ag
	}
	bz = int32(uint32(B)>>22) & 127
	N = bz
	C = base.B2i32(uint32(bz) < 3)
	goto aa
ab:
	bA = dS
	goto ac
ad:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 4) != 0 {
		goto bn
	}
	O = B
bo:
	en = m.G1
	if en != 0 {
		goto bp
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aE = base.B2i32(bF != 1)
	if bF != 1 {
		aH = O
		al = aE
		goto h
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(O+71))))
	bG = eo & 1
	if bG != 0 {
		aH = bG
		al = aE
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)))
	bH = aE
	bI = ep
bq:
	aF = bI
	aG = bH
	goto ae
bn:
	dU = m.G1
	if dU == 2 {
		goto br
	}
	ak = N
bs:
	d1 = m.G1
	d2 = m.G1
	if d2 == 2 {
		goto bt
	}
	bB = 0
bu:
	if base.B2i32(d1 == 0)|base.B2i32(bB == 0) != 0 {
		goto bv
	}
	bC = ak
bw:
	eb = m.G1
	if eb == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	em = m.G1
	if em == 1 {
		l = b
		n = B
		o = N
		p = d
		q = C
		r = h
		s = 4
		goto a
	}
	O = bE
	goto bo
br:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ak = d0
	goto bs
by:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + bD
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ak
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bD
	bE = 0
	goto n
bt:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bB = d8
	goto bu
bv:
	m.StepsLeft = c - 1
	d9 = Fn4528(m, ak)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto by
	}
	bC = d9
	goto bw
bx:
	bE = bC
	goto n
bp:
	bH = N
	bI = O
	goto bq
af:
	es = *(*int32)(unsafe.Add(a, uint32(b)))
	X = al
	Y = d
	Z = C
	G = es&-3145729 | 2097152
	goto b
ah:
	if D == 0 {
		H = u
		aa = D
		ab = d
		ac = aI
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	am = base.B2i32(e <= bJ)
	E = bJ
	goto ai
aj:
	if am != 0 {
		U = u
		V = D
		ar = am
		W = E
		goto aw
	}
	P = base.B2i32((int32(uint32(u)>>1)^u)&1048576 == 0)
	goto ak
al:
	if P != 0 {
		ao = u
		T = D
		ap = P
		aq = E
		goto au
	}
	bK = b + 16
	if u&8192 != 0 {
		goto bz
	}
	aJ = bK
bA:
	Q = aJ + E
	F = e + aJ
	goto am
bz:
	ew = *(*int32)(unsafe.Add(a, uint32(bK)))
	aJ = ew
	goto bA
an:
	bL = 0
	ey = m.G1
	if ey == 2 {
		goto bB
	}
	an = b
	bN = bL
bC:
	eF = m.G1
	if eF != 0 {
		goto bD
	}
	aK = 0
bE:
	eG = m.G1
	eH = m.G1
	if eH == 2 {
		goto bF
	}
	bO = bL
bG:
	if base.B2i32(eG == 0)|base.B2i32(bO == 0) != 0 {
		goto bH
	}
	aL = an
bI:
	eQ = m.G1
	if eQ == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e2 = m.G1
	if e2 == 1 {
		l = b
		n = Q
		o = F
		p = P
		q = E
		r = h
		s = 5
		goto a
	}
	R = bR
	goto ao
bK:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = an
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aK
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 8
	bR = 0
	goto o
bB:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 8
	eC = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(bM)))
	eE = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	an = eD
	bN = eE
	goto bC
bD:
	aK = bN
	goto bE
bF:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bO = eN
	goto bG
bH:
	m.StepsLeft = c - 1
	eO = Fn4504(m, an)
	a = m.M
	c = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto bK
	}
	aL = eO
	goto bI
bJ:
	if aL < 0 {
		aM = aK
		goto p
	}
	bP = aL & 16777215
	eR = *(*int32)(unsafe.Add(a, _consts[45]))
	if eR <= bP {
		aM = 0
		goto p
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bP<<4)+uint32(_consts[46])))
	aM = eS
p:
	bR = aM
	goto o
ap:
	S = P
	goto aq
ar:
	m.StepsLeft = c - 1
	e5 = Fn9429(m, Q, F, R, S)
	a = m.M
	c = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		l = b
		n = Q
		o = F
		p = S
		q = R
		r = h
		s = 6
		goto a
	}
	bS = e5
	goto as
at:
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)))
	X = F
	Y = S
	Z = R
	G = e8 | e9&-3145729
	goto b
av:
	if T != 3145728 {
		H = ao
		aa = T
		ab = ap
		ac = aq
		goto c
	}
	X = T
	Y = ap
	Z = aq
	G = ao & -3145729
	goto b
ax:
	bT = U
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	bU = b + 16
	if H&8192 != 0 {
		goto bL
	}
	bV = bU
bM:
	bW = bV + e
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(ff)
	if h < 2 {
		goto q
	}
	if h == 0 {
		goto q
	}
	base.MemoryFill(m, bW, int32(0), h)
q:
	m.G0 = j + 16
	m.StepsLeft = c
	return
bL:
	fe = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = fe
	goto bM
aD:
	fh = *(*int32)(unsafe.Add(a, _consts[3]))
	as = fh
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn4979(m, as, 25250029, 0)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		l = as
		n = aN
		o = aO
		p = aP
		q = aQ
		r = h
		s = 7
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	goto aJ
aK:
	fn = m.G1
	if fn == 2 {
		goto bN
	}
	aV = 25283941
	au = j
bO:
	fu = m.G1
	if fu == 2 {
		goto bP
	}
	bY = 0
bQ:
	fB = m.G1
	if fB == 0 {
		goto bR
	}
bS:
	fD = m.G1
	b0 = 0
	if base.B2i32(fD == b0)|base.B2i32(bY == b0) != 0 {
		goto bT
	}
bU:
	fF = m.G1
	if fF == 0 {
		goto bV
	}
bW:
	fP = m.G1
	if fP == 1 {
		l = aR
		n = at
		o = aS
		p = aT
		q = aU
		r = h
		s = 8
		goto a
	}
	goto aL
bN:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(bX)))
	ft = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	aV = fs
	au = ft
	goto bO
bX:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aV
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = au
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 8
	goto bW
bP:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bY = fA
	goto bQ
bR:
	fC = m.G0
	bZ = fC - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = au
	goto bS
bT:
	m.StepsLeft = c - 1
	Fn5007(m, aV, au)
	a = m.M
	c = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bX
	}
	goto bU
bV:
	m.StepsLeft = c - 1
	Fn5010(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, b1, b2, b3, b4, b5, v, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, b, d, e, av, be, C, bf, w, x, E, y, L, ci int32
	var cj, ck, cl, cm, cn, co, f, cp, cq, aw, bg, F, ag, g, cr, ah int32
	var cs, bh, bi, bj, ax, ay, ct, bk, cu, N, O, cv, cw, cx, cy, cz int32
	var cA, cB, cC, U, cD, cE, cF, cG, cH, cI, cJ, bl, cK, cL, cM, az int32
	var cN, bm, bn, cO, cP, cQ, cR, cS, cT, cU, bo, cV, cW, cX, cY, cZ int32
	var bp, c0, c1, bq, c2, c3, c4, c5, c6, c7, c8, H, c9, da, db, dc int32
	var dd, de, df, aA, dg, aB, dh, di, br, bs, bt, aC, dj, bu, dk, dl int32
	var dm, bv, dn, do, bw, dp, dq, dr, ds, dt, bx, du, dv, dw, dx, dy int32
	var dz, aD, ai, dA, dB, dC, z, dD, aj, dE, by, I, ak, dF, bz, bA int32
	var bB, aE, aF, dG, dH, dI, aG, dJ, P, Q, dK, dL, dM, h, dN, dO int32
	var dP, J, dQ, aH, al, aI, bC, dR, aJ, dS, A, aK, V, R, am, G int32
	var an, dT, ao, dU, dV, dW, bD, dX, dY, bE, W, X, dZ, d0, bF, aL int32
	var d1, bG, d2, bH, aM, d3, bI, d4, aN, K, S, T, Y, d5, ap, d6 int32
	var d7, d8, bJ, d9, ea, bK, Z, aO, eb, aP, aQ, ec, bL, ed, bM, ee int32
	var bN, bO, ef, aa, ab, ac, ad, aq, eg, eh, ei, ej, ek, el, em, en int32
	var bP, eo, ep, ae, af, eq, er, es, et, eu, ev, ew, aR, ex, bQ, ey int32
	var bR, bS, ez, eA, aS, eB, ar, eC, eD, aT, eE, eF, bT, eG, bU, eH int32
	var bV, bW, bX, eI, eJ, eK, eL, eM, eN, bY, eO, eP, eQ, aU, eR, bZ int32
	var eS, b0, aV, as, aW, aX, aY, aZ, a0, a1, a2, eT, eU, at, eV, eW int32
	var eX, a3, au, a4, a5, a6, a7, a8, a9, ba, bb, eY, eZ, bc, bd, e0 int32
	var e1, e2, i, j, k, l, n, o, p, q, r, s, t, u, e3, e4 int32
	var e5, e6, e7, e8, B, e9, fa, fb int32
	D = 0
	b1 = m.G1
	if b1 == 2 {
		goto k
	}
	b = l0
	d = l1
	e = l2
	av = l3
	be = D
	C = D
	bf = D
	w = D
	x = D
	E = D
	y = D
	L = D
l:
	ci = m.G1
	if ci == 2 {
		goto m
	}
	f = D
n:
	cp = m.G1
	if cp == 0 {
		goto o
	}
	F = av
	ag = be
	g = bf
p:
	cr = m.G1
	if cr == 0 {
		goto q
	}
	ah = ag
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	ax = F
	ay = ah
t:
	ct = m.G1
	bk = 0
	if base.B2i32(ct == bk)|base.B2i32(f == bk) != 0 {
		goto u
	}
v:
	N = ax
	O = ay
c:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	aD = N
	ai = O
A:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	z = L
C:
	dD = m.G1
	if dD != 0 {
		goto D
	}
	aj = base.B2i32(e < 0)
E:
	dE = m.G1
	if dE == 0 {
		goto F
	}
	I = aj
	ak = ai
G:
	dF = m.G1
	if dF == 0 {
		goto H
	}
	aF = ak
I:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	aG = I
K:
	dJ = m.G1
	if dJ == 0 {
		goto L
	}
M:
	P = aG
	Q = aF
N:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	h = E
P:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 6) != 0 {
		goto Q
	}
	J = C
R:
	dQ = m.G1
	if dQ == 0 {
		goto S
	}
	A = d
	aK = P
	V = Q
	R = J
	am = w
	G = x
	an = y
T:
	dT = m.G1
	if dT == 0 {
		goto U
	}
	ao = aK
V:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
	bD = ao
X:
	dX = m.G1
	if dX == 0 {
		goto Y
	}
	bE = am
Z:
	W = bD
	X = bE
aa:
	dZ = m.G1
	if dZ == 0 {
		goto ab
	}
	aN = e
	K = W
	S = V
	T = R
	Y = an
ac:
	d5 = m.G1
	if d5 == 0 {
		goto ad
	}
	ap = aN
ae:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
	bJ = ap
ag:
	d9 = m.G1
	if d9 == 0 {
		goto ah
	}
	bK = X
ai:
	Z = bJ
	aO = bK
aj:
	eb = m.G1
	if eb == 0 {
		goto ak
	}
	aa = A
	ab = Z
	ac = K
	ad = S
	aq = aO
al:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
an:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
	bZ = b
ap:
	eS = m.G1
	if eS == 0 {
		goto aq
	}
	b0 = bZ
	aV = aa
	as = ab
	aW = ac
	aX = ad
	aY = T
	aZ = aq
	a0 = G
	a1 = h
	a2 = Y
ar:
	eT = m.G1
	if eT == 0 {
		goto as
	}
	at = b0
at:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	eX = m.G1
	if eX == 0 {
		goto aw
	}
	a3 = at
	au = aV
	a4 = as
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
f:
	eY = m.G1
	if eY == 0 {
		goto ax
	}
	bc = a3
	bd = au
ay:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 12) != 0 {
		goto az
	}
aA:
	e2 = m.G1
	if e2 == 0 {
		goto aB
	}
	m.StepsLeft = c
	return
k:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 48
	b5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+40))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = b6
	d = ch
	e = b7
	av = b8
	be = b9
	C = ca
	bf = cb
	w = cc
	x = cd
	E = ce
	y = cf
	L = cg
	goto l
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = u
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = t
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 48
	m.StepsLeft = c
	return
m:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	f = co
	goto n
o:
	cq = m.G0
	aw = cq - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = av
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	F = bg
	ag = base.B2i32(bg&542720 == 0)
	g = aw
	goto p
q:
	if ag != 0 {
		aD = F
		ai = ag
		goto A
	}
	ah = base.B2i32(b == 0)
	goto r
s:
	if ah != 0 {
		N = F
		O = ah
		goto c
	}
	bh = b & 3
	if bh != 0 {
		N = F
		O = bh
		goto c
	}
	bi = base.B2i32(F&16415 != 16389)
	if F&16415 != 16389 {
		N = F
		O = bi
		goto c
	}
	bj = F & -16411
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	ax = bj
	ay = bi
	goto t
u:
	m.StepsLeft = c - 1
	Fn5122(m, b)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		i = b
		j = d
		k = e
		l = ax
		n = ay
		o = C
		p = w
		q = x
		r = E
		s = y
		t = L
		u = 0
		goto a
	}
	goto v
w:
	cw = m.G1
	if cw == 2 {
		goto aC
	}
	U = b
aD:
	cD = m.G1
	if cD == 2 {
		goto aE
	}
	bl = 0
aF:
	cK = m.G1
	if cK == 0 {
		goto aG
	}
	az = U
aH:
	cN = m.G1
	bm = 0
	if base.B2i32(cN == bm)|base.B2i32(bl == bm) != 0 {
		goto aI
	}
aJ:
	cP = m.G1
	if cP == 0 {
		goto aK
	}
b:
	bp = 1
	c0 = m.G1
	if c0 == bp {
		i = b
		j = d
		k = e
		l = N
		n = O
		o = C
		p = w
		q = x
		r = E
		s = y
		t = L
		u = bp
		goto a
	}
	goto x
aC:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	U = cC
	goto aD
aL:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = bn
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + bo
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = az
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + bo
	goto b
aE:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	bl = cJ
	goto aF
aG:
	if U == 0 {
		goto b
	}
	if U&3 != 0 {
		goto b
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if cL&8 == 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, _consts[3]))
	az = cM
	goto aH
aI:
	bn = 0
	m.StepsLeft = c - 1
	Fn4979(m, az, 25291058, bn)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aL
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bq = 0
	c2 = m.G1
	if c2 == 2 {
		goto aM
	}
	H = b
aN:
	c9 = m.G1
	if c9 == 2 {
		goto aO
	}
	aA = bq
aP:
	dg = m.G1
	if dg != 0 {
		goto aQ
	}
	aB = base.B2i32(H == 0)
aR:
	dh = m.G1
	di = m.G1
	if di != 0 {
		goto aS
	}
	if aB != 0 {
		goto d
	}
	if H&3 != 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if br&2048 != 0 {
		goto d
	}
	bs = base.B2i32(br&16415 != 16389)
aT:
	if bs != 0 {
		goto aU
	}
	bt = 1
aV:
	aC = 0
	dj = m.G1
	if base.B2i32(dj == aC)|base.B2i32(aA == aC) != 0 {
		goto aW
	}
	bu = aC
aX:
	if bu != 0 {
		goto aY
	}
aZ:
	dl = m.G1
	if dl == 0 {
		goto g
	}
d:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(aA == 1) != 0 {
		goto a0
	}
a1:
	do = m.G1
	if do == 0 {
		goto a2
	}
g:
	dz = m.G1
	if dz == 1 {
		i = b
		j = d
		k = e
		l = N
		n = O
		o = C
		p = w
		q = x
		r = E
		s = y
		t = L
		u = 2
		goto a
	}
	goto z
aM:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	H = c8
	goto aN
h:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bw
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + bx
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = H
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + bx
	goto g
aO:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aA = df
	goto aP
aQ:
	aB = bq
	goto aR
aS:
	bs = aB
	goto aT
aU:
	bt = dh
	goto aV
aW:
	bu = bt
	goto aX
aY:
	m.StepsLeft = c - 1
	Fn9456(m, H)
	a = m.M
	c = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bw = 0
		goto h
	}
	goto aZ
a0:
	m.StepsLeft = c - 1
	Fn5120(m, H)
	a = m.M
	c = m.StepsLeft
	bv = 1
	dn = m.G1
	if dn == bv {
		bw = bv
		goto h
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = c - 1
	dB = Fn9502(m, b)
	a = m.M
	c = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = b
		j = d
		k = e
		l = aD
		n = ai
		o = C
		p = w
		q = x
		r = E
		s = y
		t = L
		u = 3
		goto a
	}
	z = dB
	goto C
D:
	aj = aD
	goto E
F:
	if aj != 0 {
		b0 = b
		aV = d
		as = e
		aW = aj
		aX = ai
		aY = C
		aZ = w
		a0 = x
		a1 = E
		a2 = y
		goto ar
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+24))
	I = by
	ak = base.B2i32(by == 0)
	goto G
H:
	if ak != 0 {
		aE = ak
		goto i
	}
	bz = I & 3
	if bz != 0 {
		aE = bz
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	bB = base.B2i32(bA&31 == 5)
	if bA&31 == 5 {
		P = I
		Q = bB
		goto N
	}
	aE = bB
i:
	aF = aE
	goto I
J:
	m.StepsLeft = c - 1
	dH = Fn7561(m, I, 5, 25250284, 3377)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = b
		j = d
		k = e
		l = I
		n = aF
		o = C
		p = w
		q = x
		r = E
		s = y
		t = z
		u = 4
		goto a
	}
	aG = dH
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aG
	goto M
O:
	m.StepsLeft = c - 1
	dL = Fn4541(m, b, P)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		i = b
		j = d
		k = e
		l = P
		n = Q
		o = C
		p = w
		q = x
		r = E
		s = y
		t = z
		u = 5
		goto a
	}
	h = dL
	goto P
Q:
	m.StepsLeft = c - 1
	dO = Fn9501(m, b, h)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = b
		j = d
		k = e
		l = P
		n = Q
		o = C
		p = w
		q = x
		r = h
		s = y
		t = z
		u = 6
		goto a
	}
	J = dO
	goto R
S:
	if J < d {
		a3 = b
		au = d
		a4 = e
		a5 = P
		a6 = Q
		a7 = J
		a8 = w
		a9 = x
		ba = h
		bb = y
		goto f
	}
	aH = d + J
	if aH&d < 0 {
		a3 = b
		au = d
		a4 = e
		a5 = aH
		a6 = Q
		a7 = J
		a8 = w
		a9 = x
		ba = h
		bb = y
		goto f
	}
	if d < 0 {
		goto a3
	}
	al = d
a4:
	aI = b + 16
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	if bC&8192 != 0 {
		goto a5
	}
	aJ = aI
a6:
	dS = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = al
	A = aI
	aK = al
	V = aJ
	R = J - al
	am = bC
	G = aJ + dS
	an = base.B2i32(z == 0)
	goto T
a3:
	al = aH
	goto a4
a5:
	dR = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = dR
	goto a6
U:
	if an != 0 {
		ao = g + 28
		goto V
	}
	W = aK + V
	X = am
	goto aa
W:
	m.StepsLeft = c - 1
	dV = Fn9525(m, V, G, ao, h)
	a = m.M
	c = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = b
		j = A
		k = e
		l = ao
		n = V
		o = R
		p = am
		q = G
		r = h
		s = an
		t = z
		u = 7
		goto a
	}
	bD = dV
	goto X
Y:
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = dY
	goto Z
ab:
	d0 = base.B2i32(e < R)
	bF = X & 8192
	if W != 0 {
		goto a7
	}
a8:
	if bF != 0 {
		goto a9
	}
	bG = A
ba:
	d2 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bH = bG + d2
bb:
	if e < R {
		goto bc
	}
	aM = R
bd:
	if bF != 0 {
		goto be
	}
	bI = A
bf:
	d4 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aM
	aN = aM
	K = bH
	S = d4 + bI
	T = base.B2i32(z == 0)
	Y = d0
	goto ac
a7:
	if uint32(G) < uint32(W) {
		goto bg
	}
	aL = W
bh:
	if aL != 0 {
		bH = aL
		goto bb
	}
	goto a8
bg:
	aL = G
	goto bh
a9:
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	bG = d1
	goto ba
bc:
	aM = e
	goto bd
be:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	bI = d3
	goto bf
ad:
	if T != 0 {
		ap = g + 28
		goto ae
	}
	Z = aN + K
	aO = X
	goto aj
af:
	m.StepsLeft = c - 1
	d7 = Fn9525(m, K, S, ap, h)
	a = m.M
	c = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		i = b
		j = A
		k = ap
		l = K
		n = S
		o = T
		p = X
		q = G
		r = h
		s = Y
		t = z
		u = 8
		goto a
	}
	bJ = d7
	goto ag
ah:
	ea = *(*int32)(unsafe.Add(a, uint32(b)))
	bK = ea
	goto ai
ak:
	aP = aO & 8192
	if Z != 0 {
		goto bi
	}
bj:
	if aP != 0 {
		goto bk
	}
	bL = A
bl:
	ed = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bM = bL + ed
bm:
	if aP != 0 {
		goto bn
	}
	bN = A
bo:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	aa = bO
	ab = bM - K
	ac = ef
	ad = K - bN
	aq = aP
	goto al
bi:
	if uint32(S) < uint32(Z) {
		goto bp
	}
	aQ = Z
bq:
	if aQ != 0 {
		bM = aQ
		goto bm
	}
	goto bj
bp:
	aQ = S
	goto bq
bk:
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	bL = ec
	goto bl
bn:
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	bN = ee
	goto bo
am:
	m.StepsLeft = c - 1
	Fn9570(m, b, ad, ab, aa, 0, ac)
	a = m.M
	c = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		i = b
		j = aa
		k = ab
		l = ac
		n = ad
		o = T
		p = aq
		q = G
		r = h
		s = Y
		t = z
		u = 9
		goto a
	}
	goto an
ao:
	ej = m.G1
	if ej == 2 {
		goto br
	}
	ae = b
	af = h
bs:
	eq = m.G1
	if eq == 2 {
		goto bt
	}
	aR = 0
bu:
	ex = m.G1
	if af != 0 {
		goto bv
	}
	bQ = 1
bw:
	if bQ != 0 {
		goto bx
	}
	ar = ae
by:
	eC = m.G1
	if eC == 0 {
		goto bz
	}
	aT = af
bA:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aR == 1) != 0 {
		goto bB
	}
	bU = ar
bC:
	eH = m.G1
	if eH == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eR = m.G1
	if eR == 1 {
		i = b
		j = aa
		k = ab
		l = ac
		n = ad
		o = T
		p = aq
		q = G
		r = h
		s = Y
		t = z
		u = 10
		goto a
	}
	bZ = aU
	goto ap
br:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bP)))
	ep = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ae = eo
	af = ep
	goto bs
j:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bX
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bV
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bW
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	aU = 0
	goto e
bt:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	aR = ew
	goto bu
bv:
	bQ = ex
	goto bw
bx:
	ey = m.G1
	bR = 0
	if base.B2i32(ey == bR)|base.B2i32(aR == bR) != 0 {
		goto bE
	}
	aS = ae
bF:
	eB = m.G1
	if eB == 0 {
		goto bG
	}
	ar = aS
	goto by
bE:
	bS = 0
	m.StepsLeft = c - 1
	ez = Fn4536(m, ae, bS)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		bV = ae
		bW = af
		bX = bS
		goto j
	}
	aS = ez
	goto bF
bG:
	aU = aS
	goto e
bz:
	eD = *(*int32)(unsafe.Add(a, uint32(af+68)))
	aT = eD & 16777215
	goto bA
bB:
	m.StepsLeft = c - 1
	eF = Fn4536(m, ar, aT)
	a = m.M
	c = m.StepsLeft
	bT = 1
	eG = m.G1
	if eG == bT {
		bV = ar
		bW = aT
		bX = bT
		goto j
	}
	bU = eF
	goto bC
bD:
	aU = bU
	goto e
aq:
	m.G0 = g + 32
	m.StepsLeft = c
	return
as:
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	eU = *(*int32)(unsafe.Add(a, _consts[74]))
	at = eU
	goto at
au:
	m.StepsLeft = c - 1
	Fn4979(m, at, 25284055, g)
	a = m.M
	c = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		i = at
		j = aV
		k = as
		l = aW
		n = aX
		o = aY
		p = aZ
		q = a0
		r = a1
		s = a2
		t = z
		u = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = au
	eZ = *(*int32)(unsafe.Add(a, _consts[74]))
	bc = eZ
	bd = g + 16
	goto ay
az:
	m.StepsLeft = c - 1
	Fn4979(m, bc, 25249615, bd)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		i = bc
		j = bd
		k = a4
		l = a5
		n = a6
		o = a7
		p = a8
		q = a9
		r = ba
		s = bb
		t = z
		u = 12
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bA, bB, bC, bD, bE, s, bF, bG, bH, bI, bJ, bK, bL, bM, I int32
	var p, q, aR, y, n, aS, o, bN, bO, bP, bQ, bR, bS, bT, e, bU int32
	var bV, aT, J, z, bW, aU, r, ah, bX, aV, aW, bY, bZ, b0, K, L int32
	var b1, aX, b2, b3, ai, N, b4, aj, b5, b6, b7, aY, b8, aZ, O, b9 int32
	var a0, P, ak, ca, cb, cc, cd, a1, al, ce, cf, am, cg, ch, a2, ay int32
	var az, ci, cj, an, aA, aB, ck, a3, cl, cm, cn, co, cp, aC, cq, cr int32
	var cs, ao, aD, aE, ct, cu, cv, cw, cx, cy, cz, aF, cA, a4, cB, cC int32
	var aG, cD, a5, cE, cF, a6, a7, cG, cH, cI, cJ, cK, cL, aH, cM, cN int32
	var cO, cP, cQ, a8, a9, aI, cR, cS, ba, c, d, aJ, cT, cU, bb, aK int32
	var bc, bd, be, t, A, cV, cW, bf, cX, cY, cZ, bg, c0, c1, u, c2 int32
	var bh, aL, c3, c4, c5, ap, c6, bi, bj, c7, aM, bk, bl, aq, Q, ar int32
	var R, c8, bm, c9, da, db, bn, as, dc, bo, bp, dd, de, aN, df, at int32
	var au, dg, dh, di, bq, F, S, T, U, dj, dk, dl, V, dm, dn, do int32
	var B, aO, aP, av, v, dp, W, w, dq, dr, ds, C, dt, du, dv, aw int32
	var dw, dx, dy, dz, X, Y, dA, dB, dC, D, G, Z, aa, ab, dD, dE int32
	var br, dF, dG, dH, bs, ax, dI, bt, dJ, H, ac, ad, ae, af, ag, dK int32
	var bu, bv, bw, bx, by, bz, dL, dM, aQ, dN, dO, dP, f, g, h, i int32
	var j, k, l, dQ, dR, dS, dT, dU, dV, x, dW, dX, dY int32
	E = 0
	bA = m.G1
	if bA == 2 {
		goto i
	}
	I = l0
	p = l1
	q = l2
	aR = E
	y = E
	n = E
	aS = E
	o = E
j:
	bN = m.G1
	if bN == 2 {
		goto k
	}
	e = E
l:
	bU = m.G1
	if bU == 0 {
		goto m
	}
	J = aR
	z = aS
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	r = I
	ah = J
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	K = ah
	L = y
r:
	b1 = m.G1
	aX = 0
	if base.B2i32(b1 == aX)|base.B2i32(e == aX) != 0 {
		goto s
	}
t:
	b3 = m.G1
	if b3 == 0 {
		a2 = r
		ay = K
		az = L
		goto u
	}
	ai = K
	N = L
c:
	b4 = m.G1
	if b4 != 0 {
		goto v
	}
	aj = base.B2i32(r&1 == 0)
w:
	b5 = m.G1
	if aj|b5 != 0 {
		goto x
	}
	O = r >> 1
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	P = aj
	ak = N
A:
	ca = m.G1
	if ca|ak == 0 {
		al = P >> 1
		goto B
	}
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	a1 = P
D:
	al = a1
B:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	am = ak
F:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
H:
	a2 = O
	ay = al
	az = am
u:
	ci = m.G1
	if ci == 0 {
		goto I
	}
	an = a2
	aA = ay
	aB = az
J:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	cQ = m.G1
	if cQ == 0 {
		goto M
	}
	a8 = an
	a9 = aA
	aI = aB
N:
	cR = m.G1
	if cR == 0 {
		goto O
	}
	c = a8
	d = p
	aJ = a9
P:
	cT = m.G1
	if cT == 0 {
		goto Q
	}
	t = aJ
	A = aI
R:
	cV = m.G1
	if cV == 0 {
		goto S
	}
T:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	cY = m.G1
	if cY == 0 {
		H = c
		ac = d
		ad = t
		ae = A
		af = n
		ag = o
		goto b
	}
W:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
	u = t
Y:
	c2 = m.G1
	if c2 == 0 {
		goto Z
	}
	aL = A
aa:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	ap = aL
ac:
	c6 = m.G1
	if c6 == 0 {
		goto ad
	}
	aq = u
	Q = ap
	ar = n
	R = o
ae:
	c8 = m.G1
	if ar != 0 {
		goto af
	}
	bm = 1
ag:
	if bm != 0 {
		goto ah
	}
	as = aq
ai:
	dc = m.G1
	if dc == 0 {
		goto aj
	}
	at = as
	au = ar
ak:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
	bq = at
am:
	F = bq
	S = Q
	T = au
	U = R
an:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 10) != 0 {
		goto ao
	}
	V = d
ap:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 11) != 0 {
		goto aq
	}
ar:
	do = m.G1
	if do == 0 {
		H = c
		ac = V
		ad = F
		ae = S
		af = T
		ag = U
		goto b
	}
	B = V
	aO = F
	aP = S
	av = T
	v = U
d:
	dp = m.G1
	if dp == 0 {
		goto as
	}
	W = aO
	w = aP
at:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 12) != 0 {
		goto au
	}
	C = av
av:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 13) != 0 {
		goto aw
	}
	aw = W
ax:
	dw = m.G1
	if dw == 0 {
		goto ay
	}
	X = B
	Y = aw
az:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 14) != 0 {
		goto aA
	}
aB:
	dC = m.G1
	if dC == 0 {
		H = c
		ac = X
		ad = Y
		ae = w
		af = C
		ag = v
		goto b
	}
	D = X
	G = Y
	Z = w
	aa = C
	ab = v
e:
	dD = m.G1
	dE = m.G1
	if dE != 0 {
		goto aC
	}
	br = base.B2i32(D&1 == 0)
aD:
	if dD|br != 0 {
		goto aE
	}
	ax = D >> 1
aF:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 16) != 0 {
		goto aG
	}
aH:
	H = c
	ac = ax
	ad = G
	ae = Z
	af = aa
	ag = ab
b:
	dK = m.G1
	if dK == 0 {
		goto aI
	}
	bu = H
	bv = ac
	bw = ad
	bx = ae
	by = af
	bz = ag
aJ:
	dL = m.G1
	if dL == 0 {
		goto aK
	}
	aQ = bu
aL:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 17) != 0 {
		goto aM
	}
aN:
	dP = m.G1
	if dP == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 32
	bE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	I = bF
	p = bM
	q = bG
	aR = bH
	y = bI
	n = bJ
	aS = bK
	o = bL
	goto j
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = l
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 32
	m.StepsLeft = b
	return 0
k:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	e = bT
	goto l
m:
	bV = m.G0
	aT = bV - 16
	m.G0 = aT
	J = I - 2
	z = aT
	goto n
o:
	switch J {
	case 0:
		a8 = I
		a9 = J
		aI = y
		goto N
	case 1:
	default:
		an = I
		aA = J
		aB = y
		goto J
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	r = aU
	ah = base.B2i32(aU == 0)
	goto p
q:
	if ah != 0 {
		ai = ah
		N = y
		goto c
	}
	aV = r & 3
	if aV != 0 {
		ai = aV
		N = y
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	bY = base.B2i32(aW&31 != 6)
	if aW&31 != 6 {
		ai = bY
		N = y
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	K = b0
	L = bZ
	goto r
s:
	m.StepsLeft = b - 1
	Fn9743(m, q, r, K, L)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = r
		g = p
		h = K
		i = L
		j = n
		k = o
		l = 0
		goto a
	}
	goto t
v:
	aj = ai
	goto w
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 1) != 0 {
		goto aP
	}
	aZ = r
aQ:
	O = aZ
	goto y
aP:
	m.StepsLeft = b - 1
	b7 = Fn7346(m, r)
	a = m.M
	b = m.StepsLeft
	aY = 1
	b8 = m.G1
	if b8 == aY {
		f = r
		g = p
		h = aj
		i = N
		j = n
		k = o
		l = aY
		goto a
	}
	aZ = b7
	goto aQ
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	P = a0
	ak = base.B2i32(a0&1 == 0)
	goto A
C:
	m.StepsLeft = b - 1
	cc = Fn7346(m, P)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		f = O
		g = p
		h = P
		i = ak
		j = n
		k = o
		l = 2
		goto a
	}
	a1 = cc
	goto D
E:
	cf = *(*int32)(unsafe.Add(a, uint32(p+8)))
	am = cf
	goto F
G:
	m.StepsLeft = b - 1
	Fn9569(m, q, O, al, am)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = O
		g = p
		h = al
		i = am
		j = n
		k = o
		l = 3
		goto a
	}
	goto H
I:
	cj = *(*int32)(unsafe.Add(a, uint32(p+8)))
	H = cj
	ac = p
	ad = ay
	ae = az
	af = n
	ag = o
	goto b
K:
	a3 = 2
	cl = m.G1
	if cl == a3 {
		goto aR
	}
	ao = an
	aD = a3
	aE = 3
aS:
	ct = m.G1
	if ct == 2 {
		goto aT
	}
	aF = 0
aU:
	cA = m.G1
	a4 = 0
	if base.B2i32(cA == a4)|base.B2i32(aF == a4) != 0 {
		goto aV
	}
	aG = ao
aW:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(aF == 1) != 0 {
		goto aX
	}
aY:
	cF = m.G1
	if cF == 0 {
		goto aZ
	}
a0:
	cP = m.G1
	if cP == 1 {
		f = an
		g = p
		h = aA
		i = aB
		j = n
		k = o
		l = 4
		goto a
	}
	goto L
aR:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aC)))
	cr = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ao = cq
	aD = cr
	aE = cs
	goto aS
f:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a7
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = a6
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	goto a0
aT:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aF = cz
	goto aU
aV:
	m.StepsLeft = b - 1
	cB = Fn10738(m, ao, aD, aE)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		a6 = ao
		a7 = 0
		goto f
	}
	aG = cB
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5150(m, aG)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cE = m.G1
	if cE == a5 {
		a6 = aG
		a7 = a5
		goto f
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cS = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	c = cS
	d = ba
	aJ = base.B2i32(ba == 0)
	goto P
Q:
	if aJ != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = aI
	be = cU & 31
a1:
	t = be - 5
	A = bd
	goto R
g:
	bb = base.I32_rotl(d, int32(31))
	aK = base.B2i32(5 < uint32(bb))
	if aK == 0 {
		goto a2
	}
a3:
	bd = aK
	be = d&1 | 20
	goto a1
a2:
	bc = int32(1) << (uint(bb) % 32) & 43
	if bc != 0 {
		B = d
		aO = bc
		aP = aK
		av = n
		v = o
		goto d
	}
	goto a3
S:
	switch t {
	case 0:
		goto W
	case 1:
	default:
		B = d
		aO = t
		aP = A
		av = n
		v = o
		goto d
	case 16:
		D = d
		G = t
		Z = A
		aa = n
		ab = o
		goto e
	}
	goto T
U:
	bf = 1
	m.StepsLeft = b - 1
	Fn9743(m, q, d, bf, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == bf {
		f = c
		g = d
		h = t
		i = A
		j = n
		k = o
		l = 5
		goto a
	}
	goto V
X:
	bg = 0
	m.StepsLeft = b - 1
	c0 = Fn9575(m, q, d, bg, bg)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		f = c
		g = d
		h = t
		i = A
		j = n
		k = o
		l = 6
		goto a
	}
	u = c0
	goto Y
Z:
	bh = base.B2i32(u < 0)
	if u < 0 {
		bu = c
		bv = d
		bw = u
		bx = bh
		by = n
		bz = o
		goto aJ
	}
	aL = bh
	goto aa
ab:
	m.StepsLeft = b - 1
	c4 = Fn9502(m, q)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		f = c
		g = d
		h = u
		i = aL
		j = n
		k = o
		l = 7
		goto a
	}
	ap = c4
	goto ac
ad:
	if ap != 0 {
		F = u
		S = ap
		T = n
		U = o
		goto an
	}
	bi = q + 16
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if bj&8192 != 0 {
		goto a4
	}
	aM = bi
a5:
	bk = 127
	bl = int32(uint32(bj)>>22) & bk
	aq = bl
	Q = aM
	ar = base.B2i32(bl != bk)
	R = u + aM
	goto ae
a4:
	c7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	aM = c7
	goto a5
af:
	bm = c8
	goto ag
ah:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 8) != 0 {
		goto a6
	}
	bn = aq
a7:
	as = bn
	goto ai
a6:
	m.StepsLeft = b - 1
	da = Fn4504(m, q)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = c
		g = d
		h = aq
		i = Q
		j = ar
		k = R
		l = 8
		goto a
	}
	bn = da
	goto a7
aj:
	bo = 0
	if as < bo {
		aN = bo
		goto h
	}
	bp = as & 16777215
	dd = *(*int32)(unsafe.Add(a, _consts[45]))
	if dd <= bp {
		aN = 0
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(bp<<4)+uint32(_consts[46])))
	aN = de
h:
	df = *(*int32)(unsafe.Add(a, uint32(q)))
	at = aN
	au = df & 3145728
	goto ak
al:
	m.StepsLeft = b - 1
	dh = Fn9499(m, Q, R, at, au)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		f = c
		g = d
		h = at
		i = Q
		j = au
		k = R
		l = 9
		goto a
	}
	bq = dh
	goto am
ao:
	m.StepsLeft = b - 1
	dk = Fn9501(m, d, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		f = c
		g = d
		h = F
		i = S
		j = T
		k = U
		l = 10
		goto a
	}
	V = dk
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn9569(m, q, F, V, c)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		f = c
		g = V
		h = F
		i = S
		j = T
		k = U
		l = 11
		goto a
	}
	goto ar
as:
	W = z + 12
	w = z + 8
	goto at
au:
	m.StepsLeft = b - 1
	dr = Fn9501(m, q, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		f = c
		g = B
		h = W
		i = w
		j = av
		k = v
		l = 12
		goto a
	}
	C = dr
	goto av
aw:
	m.StepsLeft = b - 1
	du = Fn8495(m, B, W, w, C, 2)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		f = c
		g = B
		h = W
		i = w
		j = C
		k = v
		l = 13
		goto a
	}
	aw = du
	goto ax
ay:
	dx = base.B2i32(aw == 0)
	if aw == 0 {
		D = B
		G = dx
		Z = w
		aa = C
		ab = v
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	X = dz
	Y = dy
	goto az
aA:
	m.StepsLeft = b - 1
	Fn9569(m, q, X, Y, c)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		f = c
		g = X
		h = Y
		i = w
		j = C
		k = v
		l = 14
		goto a
	}
	goto aB
aC:
	br = G
	goto aD
aE:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 15) != 0 {
		goto a8
	}
	bs = D
a9:
	ax = bs
	goto aF
a8:
	m.StepsLeft = b - 1
	dG = Fn7346(m, D)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		f = c
		g = D
		h = G
		i = Z
		j = aa
		k = ab
		l = 15
		goto a
	}
	bs = dG
	goto a9
aG:
	bt = 1
	m.StepsLeft = b - 1
	Fn9569(m, q, ax, bt, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == bt {
		f = c
		g = ax
		h = G
		i = Z
		j = aa
		k = ab
		l = 16
		goto a
	}
	goto aH
aI:
	m.G0 = z + 16
	m.StepsLeft = b
	return H
aK:
	dM = *(*int32)(unsafe.Add(a, _consts[74]))
	aQ = dM
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4979(m, aQ, 25292133, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		f = aQ
		g = bv
		h = bw
		i = bx
		j = by
		k = bz
		l = 17
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ck, cl, cm, cn, co, v, cp, cq, cr, cs, ct, E, F, aE, bm int32
	var ad, cu, cv, cw, cx, cy, cz, cA, f, cB, cC, bn, c, cD, bo, G int32
	var cE, cF, cG, cH, cI, H, cJ, cK, cL, cM, cN, q, I, J, bp, bq int32
	var cO, cP, cQ, cR, cS, cT, cU, ae, cV, cW, br, w, K, cX, cY, bs int32
	var bt, aF, L, N, cZ, af, aG, aH, c0, bu, c1, c2, bv, c3, bw, c4 int32
	var ag, c5, O, P, Q, c6, bx, c7, c8, by, bz, bA, c9, da, db, aI int32
	var dc, dd, de, aJ, aK, aL, aM, df, dg, dh, di, dj, dk, R, dl, dm int32
	var dn, bB, do, ah, dp, aN, dq, dr, ds, dt, du, S, dv, dw, dx, dy int32
	var dz, aO, aP, ai, bC, bD, dA, dB, dC, dD, dE, dF, dG, bE, dH, dI int32
	var aQ, bF, dJ, dK, dL, aR, aS, dM, bG, dN, dO, bH, dP, dQ, dR, dS int32
	var dT, dU, dV, T, dW, dX, dY, bI, bJ, dZ, d, d0, aj, bK, d1, d2 int32
	var ak, bL, d3, d4, d5, d6, bM, e, al, U, d7, d8, d9, aT, ea, am int32
	var eb, bN, o, aU, ec, ed, ee, bO, ef, r, bP, bQ, g, an, eg, bR int32
	var bS, bT, aV, eh, aW, ei, ej, ek, el, em, aX, en, eo, ep, ao, x int32
	var bU, eq, er, es, et, eu, ev, ew, bV, ex, ey, bW, y, ez, bX, eA int32
	var eB, s, eC, bY, bZ, eD, eE, aY, b0, ap, aZ, V, a0, b1, b2, eF int32
	var a1, eG, b3, a2, eH, eI, eJ, eK, eL, eM, a3, eN, eO, eP, b4, eQ int32
	var aq, eR, eS, ar, eT, b5, eU, eV, z, eW, b6, eX, b7, a4, b8, W int32
	var eY, A, B, eZ, as, at, e0, e1, e2, b9, t, au, e3, e4, a5, a6 int32
	var e5, e6, av, e7, ca, X, aw, e8, a7, a8, e9, fa, a9, fb, cb, Y int32
	var ax, fc, ba, bb, fd, fe, bc, ff, cc, Z, ay, fg, bd, be, fh, fi int32
	var bf, fj, cd, aa, az, fk, fl, fm, fn, ce, fo, fp, cf, cg, fq, fr int32
	var bg, fs, ft, fu, h, i, j, k, l, fv, fw, fx, fy, fz, fA, C int32
	var fB, fC, fD int32
	var fE, aA, bh, p, aB, aC, ch, aD, ci, bi, ab, u, fF, fG, bj, bk int64
	var fH, bl, fI, D, cj, n int64
	ac = 0
	ck = m.G1
	if ck == 2 {
		goto r
	}
	E = l0
	F = l1
	aE = ac
	bm = ac
	aA = 0
	ad = ac
s:
	cu = m.G1
	if cu == 2 {
		goto t
	}
	f = ac
u:
	cB = m.G1
	if cB == 0 {
		goto v
	}
	c = bm
w:
	cD = m.G1
	bo = 0
	if base.B2i32(cD == bo)|base.B2i32(f == bo) != 0 {
		goto x
	}
	ah = aE
y:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	d = ad
A:
	d0 = m.G1
	if d0 == 0 {
		goto B
	}
	e = E
	al = F
	U = ah
	p = aA
C:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	aT = al
E:
	ea = m.G1
	if ea != 0 {
		goto F
	}
	am = base.B2i32(aT == 0)
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	o = am
	aU = U
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	g = o
	an = aU
K:
	eg = m.G1
	if eg == 0 {
		goto L
	}
	aV = an
M:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	aq = aV
O:
	eR = m.G1
	if eR == 0 {
		goto P
	}
	ar = aq
	aB = p
Q:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	z = ar
S:
	eW = m.G1
	if eW == 0 {
		goto T
	}
	W = z
	ab = aB
c:
	eY = m.G1
	if eY == 0 {
		goto U
	}
V:
	A = g
	B = W
	u = ab
b:
	eZ = m.G1
	if eZ == 0 {
		goto W
	}
	as = A
	at = B
X:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	e2 = m.G1
	if e2 == 0 {
		goto aa
	}
	t = as
	au = at
	bk = u
ab:
	e3 = m.G1
	if e3 == 0 {
		goto ac
	}
	a6 = au
ad:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	av = a6
d:
	e7 = m.G1
	if e7 == 0 {
		goto ag
	}
	X = t
	aw = av
	D = bk
ah:
	e8 = m.G1
	if e8 == 0 {
		goto ai
	}
	a8 = aw
aj:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	a9 = a8
j:
	fb = m.G1
	if fb == 0 {
		goto am
	}
	Y = X
	ax = a9
an:
	fc = m.G1
	if fc == 0 {
		goto ao
	}
	bb = ax
ap:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	bc = bb
k:
	ff = m.G1
	if ff == 0 {
		goto as
	}
	Z = Y
	ay = bc
at:
	fg = m.G1
	if fg == 0 {
		goto au
	}
	be = ay
av:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
ax:
	bf = be
l:
	fj = m.G1
	if fj == 0 {
		goto ay
	}
	aa = Z
	az = bf
az:
	fk = m.G1
	if fk == 0 {
		goto aA
	}
aB:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 10) != 0 {
		goto aC
	}
e:
	fn = m.G1
	if fn == 0 {
		goto aD
	}
	cf = aa
	cg = az
	cj = D
aE:
	fq = m.G1
	if fq == 0 {
		goto aF
	}
	bg = e
aG:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 11) != 0 {
		goto aH
	}
aI:
	fu = m.G1
	if fu == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 28
	co = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	cq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fE = *(*int64)(unsafe.Add(a, uint32(v)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+4))
	E = cp
	F = ct
	aE = cq
	bm = cr
	aA = fE
	ad = cs
	goto s
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = l
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = k
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 28
	m.StepsLeft = b
	return 0
t:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	f = cA
	goto u
v:
	cC = m.G0
	bn = cC - 80
	m.G0 = bn
	c = bn
	goto w
x:
	G = 0
	cE = m.G1
	if cE == 2 {
		goto aK
	}
	q = F
	I = G
	J = G
	bp = G
	bq = G
aL:
	cO = m.G1
	if cO == 2 {
		goto aM
	}
	ae = G
aN:
	cV = m.G1
	if cV == 0 {
		goto aO
	}
	w = bp
	K = bq
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aF = I
	L = J
	N = w
aR:
	cZ = m.G1
	if cZ == 0 {
		goto aS
	}
	aH = aF
aT:
	c0 = m.G1
	bu = 0
	if base.B2i32(c0 == bu)|base.B2i32(ae == bu) != 0 {
		goto aU
	}
aV:
	c2 = m.G1
	if c2 == 0 {
		goto aW
	}
	bv = aH
aX:
	c3 = m.G1
	if c3 == 0 {
		goto aY
	}
	O = bv
	P = L
	Q = N
f:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(ae == 1) != 0 {
		goto aZ
	}
a0:
	c8 = m.G1
	if c8 == 0 {
		goto a1
	}
	by = O
	bz = P
	bA = Q
a2:
	c9 = m.G1
	if c9 == 0 {
		goto a3
	}
	aI = by
a4:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(ae == 2) != 0 {
		goto a5
	}
a6:
	de = m.G1
	if de == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	do = m.G1
	if do == 1 {
		h = E
		i = F
		j = aE
		n = aA
		k = ad
		l = 0
		goto a
	}
	ah = bB
	goto y
aK:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 20
	cI = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	cK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(H)+16))
	q = cJ
	I = cK
	J = cN
	bp = cL
	bq = cM
	goto aL
g:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aM
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aK
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	bB = 0
	goto m
aM:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ae = cU
	goto aN
aO:
	cW = m.G0
	br = cW - 16
	m.G0 = br
	w = base.B2i32(q == 0)
	K = br
	goto aP
aQ:
	if w != 0 {
		O = I
		P = J
		Q = w
		goto f
	}
	if q&3 != 0 {
		O = I
		P = J
		Q = w
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if cY&31 != 12 {
		O = I
		P = J
		Q = w
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q+16)))
	bt = bs & -2
	aF = bt
	L = bs
	N = bt
	goto aR
aS:
	af = aF
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 27866096 {
		bv = af
		goto aX
	}
	aG = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if aG != 0 {
		af = aG
		goto a8
	}
	aH = aG
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5019(m, N, 27866096)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		aJ = aH
		aK = L
		aL = N
		aM = 0
		goto g
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bw = q + 20
	if L&1 == 0 {
		goto a9
	}
	ag = bw
ba:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(ag+28))))
	if c5&14336 == 6144 {
		by = ag
		bz = L
		bA = N
		goto a2
	}
	m.G0 = K + 16
	bB = ag
	goto m
a9:
	c4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	ag = c4
	goto ba
aZ:
	m.StepsLeft = b - 1
	Fn5020(m, q, 25266916)
	a = m.M
	b = m.StepsLeft
	bx = 1
	c7 = m.G1
	if c7 == bx {
		aJ = O
		aK = P
		aL = Q
		aM = bx
		goto g
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	da = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	db = Fn7518(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K))) = db
	aI = da
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4979(m, aI, 25385879, K)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aJ = aI
		aK = bz
		aL = bA
		aM = 2
		goto g
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aN = 0
	dq = m.G1
	if dq == 2 {
		goto bb
	}
	aO = E
	aP = 32
	ai = 27866096
	bC = aN
	bD = aN
bc:
	dA = m.G1
	if dA == 2 {
		goto bd
	}
	bE = aN
be:
	dH = m.G1
	if dH == 0 {
		goto bf
	}
	aR = bC
	aS = bD
bg:
	dM = m.G1
	bG = 0
	if base.B2i32(dM == bG)|base.B2i32(bE == bG) != 0 {
		goto bh
	}
	bH = ai
bi:
	dP = m.G1
	if dP == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bJ = 1
	dZ = m.G1
	if dZ == bJ {
		h = E
		i = F
		j = ah
		n = aA
		k = ad
		l = bJ
		goto a
	}
	d = bI
	goto A
bb:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aO = dv
	aP = dw
	ai = dx
	bC = dz
	bD = dy
	goto bc
bk:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aR
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	bI = 0
	goto n
bd:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bE = dG
	goto be
bf:
	dI = m.G0
	aQ = dI - 16
	m.G0 = aQ
	m.StepsLeft = b - 1
	bF = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bF
	dJ = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+12)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+328)))
	aR = dL
	aS = aQ
	goto bg
bh:
	m.StepsLeft = b - 1
	dN = Fn5553(m, aR, aO, aP, ai)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto bk
	}
	bH = dN
	goto bi
bj:
	m.G0 = aS + 16
	bI = bH
	goto n
B:
	aj = d + 20
	bK = d + 16
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if d1&1 == 0 {
		goto bl
	}
	ak = aj
bm:
	*(*int64)(unsafe.Add(a, uint32(ak))) = 1
	*(*int32)(unsafe.Add(a, uint32(ak+20))) = 2
	bL = ak + 28
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	d4 = d3&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(bL))) = uint16(d4)
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if d5&1 == 0 {
		goto bn
	}
	bM = aj
bo:
	bh = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh
	e = bM
	al = c + 16
	U = c + 48
	p = bh
	goto C
bl:
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = d2
	goto bm
bn:
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bM = d6
	goto bo
D:
	m.StepsLeft = b - 1
	d8 = Fn10267(m, al, U)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		h = e
		i = al
		j = U
		n = p
		k = d
		l = 2
		goto a
	}
	aT = d8
	goto E
F:
	am = aT
	goto G
H:
	if am != 0 {
		cf = am
		cg = U
		cj = p
		goto aE
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	o = bN
	aU = base.B2i32(bN == 0)
	goto I
J:
	if aU != 0 {
		r = o
		goto h
	}
	if o&3 != 0 {
		r = o
		goto h
	}
	ed = *(*int32)(unsafe.Add(a, uint32(o)))
	if ed&31 != 15 {
		r = o
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bO = base.B2i32(ee == 3)
	if bO == 0 {
		goto bp
	}
	ef = *(*int32)(unsafe.Add(a, uint32(o+12)))
	r = ef
h:
	bP = 0
	bQ = base.B2i32(r&1 == bP)
	if bQ == bP {
		goto bq
	}
	g = r
	an = base.B2i32(r == 0)
	goto K
bp:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o)
	A = o
	B = bO
	u = p
	goto b
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_s(r)
	A = r
	B = bQ
	u = p
	goto b
L:
	if an != 0 {
		W = an
		ab = p
		goto c
	}
	bR = g & 2
	if bR != 0 {
		W = bR
		ab = p
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	bT = base.B2i32(bS&31 != 10)
	if bS&31 != 10 {
		W = bT
		ab = p
		goto c
	}
	aV = bT
	goto M
N:
	aW = 0
	ei = m.G1
	if ei == 2 {
		goto br
	}
	ao = g
	x = aW
	bU = aW
bs:
	eq = m.G1
	if eq == 2 {
		goto bt
	}
	bV = aW
bu:
	ex = m.G1
	if ex == 0 {
		goto bv
	}
	y = bU
bw:
	ez = m.G1
	bX = 0
	if base.B2i32(ez == bX)|base.B2i32(bV == bX) != 0 {
		goto bx
	}
	s = ao
by:
	eC = m.G1
	if eC == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eQ = m.G1
	if eQ == 1 {
		h = e
		i = g
		j = aV
		n = p
		k = d
		l = 3
		goto a
	}
	aq = b4
	goto O
br:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aX)))
	eo = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ao = en
	x = ep
	bU = eo
	goto bs
bA:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ao
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = y
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 12
	b4 = 0
	goto o
bt:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bV = ew
	goto bu
bv:
	ey = m.G0
	bW = ey - 16
	m.G0 = bW
	y = bW
	goto bw
bx:
	m.StepsLeft = b - 1
	eA = Fn7566(m, ao)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto bA
	}
	s = eA
	goto by
bz:
	if s&1 != 0 {
		goto bB
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if bZ&16384 == 0 {
		goto bC
	}
	aY = s + 12
	b0 = int32(uint32(bZ)>>15) & 511
bD:
	ap = aY
	aZ = b0<<2 + aY
bE:
	V = aZ
	a0 = ap - aZ
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) <= uint32(ap) {
		goto bG
	}
	b1 = 4
	b2 = V - b1
	eF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if eF == 0 {
		V = b2
		a0 = a0 + b1
		goto bF
	}
bG:
	if V == ap {
		goto bH
	}
	eG = *(*int32)(unsafe.Add(a, uint32(V-4)))
	b3 = base.I32_clz(eG)
	if x != 0 {
		goto bI
	}
bJ:
	a2 = 0 - (a0 + int32(uint32(b3)>>3))
p:
	m.G0 = y + 16
	b4 = a2
	goto o
bB:
	bY = s >> 31
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = s>>1 ^ bY - bY
	ap = y + 12
	aZ = y + 16
	goto bE
bC:
	eD = *(*int32)(unsafe.Add(a, uint32(s+16)))
	eE = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aY = eD
	b0 = eE
	goto bD
bH:
	a1 = 0
	if x == a1 {
		a2 = a1
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	a2 = a1
	goto p
bI:
	*(*int32)(unsafe.Add(a, uint32(x))) = b3 & 7
	goto bJ
P:
	eS = base.B2i32(8 < uint32(aq))
	if 8 < uint32(aq) {
		W = eS
		ab = p
		goto c
	}
	ar = c + 72
	aB = 1
	goto Q
R:
	b5 = 1
	m.StepsLeft = b - 1
	eU = Fn4142(m, g, ar, b5, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == b5 {
		h = e
		i = g
		j = ar
		n = aB
		k = d
		l = 4
		goto a
	}
	z = eU
	goto S
T:
	switch z + 1 {
	case 0:
		goto bK
	case 1:
		b8 = z
		bi = aB
		goto q
	default:
	}
	eX = base.B2i32(z != 1)
	if z != 1 {
		a4 = eX
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+72))
	b7 = base.B2i32(4611686018427387903 < uint64(aD))
	if 4611686018427387903 < uint64(aD) {
		a4 = b7
		goto i
	}
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aD<<(uint(ci)%64) | ci
	A = g
	B = b7
	u = aD
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bi
	A = g
	B = b8
	u = bi
	goto b
i:
	b8 = a4
	bi = base.I64_extend_i32_u(g)
	goto q
bK:
	aC = *(*int64)(unsafe.Add(a, uint32(c)+72))
	b6 = base.B2i32(4611686018427387904 < uint64(aC))
	if 4611686018427387904 < uint64(aC) {
		a4 = b6
		goto i
	}
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ch - aC<<(uint(ch)%64)
	A = g
	B = b6
	u = aC
	goto b
U:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g)
	goto V
W:
	fF = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = fG
	as = c + 32
	at = c + 8
	goto X
Y:
	m.StepsLeft = b - 1
	Fn10281(m, as, at, c)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		h = e
		i = as
		j = at
		n = u
		k = d
		l = 5
		goto a
	}
	goto Z
aa:
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bj
	b9 = base.I32_wrap_i64(bj)
	t = b9
	au = b9 & 1
	bk = bj
	goto ab
ac:
	if au != 0 {
		av = au
		goto d
	}
	e4 = base.B2i32(t == 0)
	if t == 0 {
		av = e4
		goto d
	}
	a5 = t & 2
	if a5 != 0 {
		av = a5
		goto d
	}
	a6 = a5
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5546(m, d, t)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		h = e
		i = t
		j = a6
		n = bk
		k = d
		l = 6
		goto a
	}
	goto af
ag:
	fH = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = fH
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	bl = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 2
	fI = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = fI
	ca = base.I32_wrap_i64(bl)
	X = ca
	aw = base.B2i32(ca == 0)
	D = bl
	goto ah
ai:
	if aw != 0 {
		a9 = aw
		goto j
	}
	a7 = X & 3
	if a7 != 0 {
		a9 = a7
		goto j
	}
	a8 = a7
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5546(m, d, X)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		h = e
		i = X
		j = a8
		n = D
		k = d
		l = 7
		goto a
	}
	goto al
am:
	cb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Y = cb
	ax = base.B2i32(cb == 0)
	goto an
ao:
	if ax != 0 {
		bc = ax
		goto k
	}
	ba = Y & 3
	if ba != 0 {
		bc = ba
		goto k
	}
	bb = ba
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5546(m, d, Y)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		h = e
		i = Y
		j = bb
		n = D
		k = d
		l = 8
		goto a
	}
	goto ar
as:
	cc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	Z = cc
	ay = base.B2i32(cc == 0)
	goto at
au:
	if ay != 0 {
		bf = ay
		goto l
	}
	bd = Z & 3
	if bd != 0 {
		bf = bd
		goto l
	}
	be = bd
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5546(m, d, Z)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		h = e
		i = Z
		j = be
		n = D
		k = d
		l = 9
		goto a
	}
	goto ax
ay:
	cd = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aa = cd
	az = base.B2i32(cd == 0)
	goto az
aA:
	if az != 0 {
		goto e
	}
	if aa&3 != 0 {
		goto e
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5546(m, d, aa)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		h = e
		i = aa
		j = az
		n = D
		k = d
		l = 10
		goto a
	}
	goto e
aD:
	ce = e + 28
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	fp = fo&34815 | 18432
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(fp)
	m.G0 = c + 80
	m.StepsLeft = b
	return d
aF:
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = fr
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4979(m, bg, 25213191, 0)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		h = bg
		i = cf
		j = cg
		n = cj
		k = d
		l = 11
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, db, dc, dd, de, df, P, dg, dh, di, dj, dk, i, Q, aT, ao int32
	var bH, dl, dm, dn, do, dp, dq, dr, j, ds, dt, bI, du, bJ, ap, aq int32
	var dv, bK, bL, dw, bM, R, S, dx, bN, T, A, U, bO, dy, aU, bP int32
	var V, W, bQ, dz, aV, c, X, dA, dB, bR, bS, dC, bT, Y, Z, dD int32
	var bU, dE, bV, bW, dF, dG, v, dH, dI, aW, bX, aX, bY, bZ, b0, b1 int32
	var b2, I, dJ, aY, dK, aZ, ar, dL, b3, dM, b4, dN, a0, dO, b5, B int32
	var aa, dP, b6, dQ, dR, as, dS, b7, dT, dU, w, ab, at, a1, dV, a2 int32
	var b8, a3, b9, dW, au, dX, a4, dY, dZ, ca, d0, d1, d2, cb, h, ac int32
	var d3, cc, d4, a5, d5, d6, d7, d8, d9, av, ea, eb, ec, ed, a6, aw int32
	var cd, ce, ee, ef, eg, eh, ei, ej, ek, cf, el, em, a7, a8, ax, en int32
	var cg, eo, ep, ch, eq, er, ci, es, et, eu, ev, ew, ex, ay, ey, ez int32
	var eA, cj, ck, eB, ad, eC, cl, cm, a9, az, eD, cn, eE, eF, eG, eH int32
	var eI, eJ, eK, aA, eL, eM, eN, eO, eP, eQ, eR, eS, co, cp, eT, eU int32
	var cq, eV, eW, eX, eY, eZ, e0, cr, e1, e2, e3, e4, e5, cs, e6, r int32
	var e7, e8, e9, ba, fa, fb, fc, C, fd, fe, ff, fg, fh, fi, fj, fk int32
	var J, fl, fm, fn, fo, fp, fq, fr, ct, fs, ft, fu, cu, fv, fw, fx int32
	var fy, fz, fA, cv, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var aB, fN, fO, fP, fQ, aC, ae, aD, af, fR, fS, fT, fU, fV, fW, fX int32
	var aE, fY, cw, fZ, f0, D, f1, f2, aF, f3, f4, cx, f5, K, f6, cy int32
	var f7, f8, E, f9, cz, bb, aG, ga, gb, gc, gd, ge, gf, bc, bd, be int32
	var bf, bg, gg, gh, gi, gj, gk, gl, aH, gm, gn, gp, cA, gq, x, gr int32
	var gs, bh, gt, bi, cB, bj, cC, gu, aI, gv, bk, gw, gx, cD, gy, gz int32
	var gA, aJ, aK, gB, gC, gD, bl, gE, y, z, q, gF, gG, gH, bm, cE int32
	var cF, gI, gJ, gK, cG, cH, gL, aL, aM, gM, cI, gN, gO, s, gP, aN int32
	var gQ, cJ, aO, gR, bn, gS, gT, bo, gU, bp, gV, bq, gW, gX, gY, gZ int32
	var g0, L, g1, g2, g3, g4, g5, g6, aP, aQ, br, aR, bs, cK, g7, ag int32
	var g8, g9, ha, hb, hc, hd, he, bt, hf, cL, bu, hg, hh, t, hi, hj int32
	var cM, ah, hk, bv, bw, cN, hl, bx, cO, hm, cP, hn, ho, cQ, cR, cS int32
	var cT, hp, hq, hr, hs, ht, hu, N, hv, hw, hx, cU, hy, cV, u, hz int32
	var cW, hA, hB, by, cX, aS, bz, bA, hC, hD, hE, hF, hG, hH, cY, hI int32
	var hJ, bB, bC, hK, hL, hM, hN, hO, hP, hQ, hR, cZ, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, c0, h0, h1, h2, h3, h4, F, c1, ai, O, h5, G int32
	var h6, aj, H, ak, c2, h7, bD, c3, al, am, c4, h8, c5, c6, c7, c8 int32
	var e, d, f, g, h9, c9, bE, bF, da, ia, ib, ic, k, l, n, o int32
	var p, id, ie, ig, ih, ii, ij, an, ik, il, im int32
	bG = 0
	db = m.G1
	if db == 2 {
		goto w
	}
	i = l0
	Q = l1
	aT = l2
	ao = l3
	bH = bG
x:
	dl = m.G1
	if dl == 2 {
		goto y
	}
	j = bG
z:
	ds = m.G1
	if ds == 0 {
		goto A
	}
	ap = Q
	aq = bH
B:
	dv = m.G1
	if dv == 0 {
		goto C
	}
	aV = ap
	c = aT
	X = ao
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	Y = aV
	Z = X
F:
	dD = m.G1
	if Z != 0 {
		goto G
	}
	bU = 1
H:
	if bU != 0 {
		goto I
	}
	b2 = Y
	I = Z
J:
	dJ = m.G1
	if dJ == 0 {
		goto K
	}
	h = i
	ac = b2
L:
	d3 = m.G1
	if ac != 0 {
		goto M
	}
	cc = 1
N:
	if cc != 0 {
		goto O
	}
	a9 = ac
	az = I
P:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(j == 2) != 0 {
		goto Q
	}
	r = a9
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(j == 3) != 0 {
		goto S
	}
	ba = az
T:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(j == 4) != 0 {
		goto U
	}
	C = ba
V:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
	x = r
Z:
	gr = m.G1
	if gr == 0 {
		goto aa
	}
	aK = C
ab:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(j == 7) != 0 {
		goto ac
	}
	bl = h
ad:
	gE = m.G1
	if gE == 0 {
		e = bl
		d = x
		f = c
		g = aK
		goto a
	}
	y = bl
	z = x
	q = aK
d:
	gF = m.G1
	if gF == 0 {
		goto ae
	}
	aM = y
af:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(j == 8) != 0 {
		goto ag
	}
	s = aM
ah:
	gP = m.G1
	if gP != 0 {
		goto ai
	}
	aN = base.B2i32(s == 0)
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	aO = aN
al:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(j == 9) != 0 {
		goto am
	}
	bo = aO
an:
	gU = m.G1
	if gU == 0 {
		u = bo
		goto ao
	}
	bp = bo
ap:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(j == 10) != 0 {
		goto aq
	}
	cV = bp
ar:
	u = cV
ao:
	hz = m.G1
	if hz == 0 {
		goto as
	}
	bA = q
at:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(j == 11) != 0 {
		goto au
	}
av:
	h4 = m.G1
	if h4 == 0 {
		goto aw
	}
	F = s
	c1 = u
	ai = c
	O = bA
ax:
	h5 = m.G1
	if h5 == 0 {
		goto ay
	}
	c5 = F
	c6 = c1
	c7 = ai
	c8 = O
az:
	e = c5
	d = c6
	f = c7
	g = c8
a:
	h9 = m.G1
	if h9 == 0 {
		goto aA
	}
	c9 = e
	bE = d
	bF = f
	da = g
aB:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(j == 12) != 0 {
		goto aC
	}
aD:
	ic = m.G1
	if ic == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 20
	df = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	dh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	di = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i = dg
	Q = dk
	aT = dh
	ao = di
	bH = dj
	goto x
b:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = p
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = aq
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 20
	m.StepsLeft = b
	return 0
y:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	j = dr
	goto z
A:
	dt = m.G0
	bI = dt - 16
	m.G0 = bI
	if Q&1 != 0 {
		goto aF
	}
	du = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	bJ = du
aG:
	ap = base.B2i32(bJ&2 == 0)
	aq = bI
	goto B
aF:
	bJ = int32(uint32(Q) >> 4)
	goto aG
C:
	if ap != 0 {
		F = i
		c1 = ap
		ai = aT
		O = ao
		goto ax
	}
	bK = 4
	bL = i + bK
	dw = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = dw - bK
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(bM)))
	if S == 2 {
		e = i
		d = R
		f = S
		g = ao
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, _consts[75]))
	bN = base.B2i32(dx != S)
	if bN != 0 {
		aV = base.B2i32(S&255 == 14)
		c = S
		X = bN
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(i+16)))
	A = *(*int32)(unsafe.Add(a, uint32(T)))
	U = A & 2147418113
	if U == 858980353 {
		e = T
		d = R
		f = U
		g = A
		goto a
	}
	if U == 1145307137 {
		e = T
		d = R
		f = U
		g = A
		goto a
	}
	if A&2 == 0 {
		goto aH
	}
	V = T
	W = U
aI:
	if W == 858980353 {
		e = V
		d = R
		f = W
		g = A
		goto a
	}
	bQ = base.B2i32(W == 1145307137)
	if W == 1145307137 {
		e = V
		d = R
		f = bQ
		g = A
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V-4)))
	e = V
	d = dz
	f = bQ
	g = A
	goto a
aH:
	bO = T
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bO-4)))
	aU = dy & -4
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bP&2 == 0 {
		bO = aU
		goto aJ
	}
	V = aU
	W = bP & 2147418113
	goto aI
E:
	if aV == 0 {
		goto aK
	}
aL:
	bT = *(*int32)(unsafe.Add(a, _consts[76]))
	Y = bT
	Z = base.B2i32(bT == 0)
	goto F
aK:
	dB = base.B2i32(c == 0)
	if c == 0 {
		y = i
		z = dB
		q = X
		goto d
	}
	bR = c & 3
	if bR != 0 {
		y = i
		z = bR
		q = X
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = base.B2i32(bS&31 != 20)
	if bS&31 != 20 {
		y = i
		z = dC
		q = X
		goto d
	}
	goto aL
G:
	bU = dD
	goto H
I:
	dE = m.G1
	bV = 0
	if base.B2i32(dE == bV)|base.B2i32(j == bV) != 0 {
		goto aM
	}
	v = Y
aN:
	dH = m.G1
	if dH == 0 {
		goto aO
	}
	b0 = v
	b1 = Z
aP:
	b2 = b0
	I = b1
	goto J
aM:
	bW = 0
	m.StepsLeft = b - 1
	dF = Fn10763(m, Y, 3425, bW)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		k = i
		l = Y
		n = c
		o = Z
		p = bW
		goto b
	}
	v = dF
	goto aN
aO:
	dI = base.B2i32(v == 0)
	if v == 0 {
		y = i
		z = v
		q = dI
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aW == 0 {
		y = i
		z = v
		q = aW
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = base.B2i32(bX&15 == 7)
	if bX&15 == 7 {
		y = i
		z = v
		q = aX
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	bZ = base.B2i32(bY&16 == 0)
	if bY&16 == 0 {
		y = i
		z = bZ
		q = aX
		goto d
	}
	b0 = bZ
	b1 = aX
	goto aP
K:
	aY = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if dK&2 == 0 {
		goto aQ
	}
	b5 = aY
aR:
	B = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b5-8)))
	if aa == B {
		w = B
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch int32(uint32(dP)>>12)&31 - 1 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
		w = B
	case 5:
		goto aU
	}
c:
	ab = w
f:
	if ab == 0 {
		goto aV
	}
	at = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if at == 2 {
		goto aW
	}
	a1 = 0
	dV = m.G0
	a2 = dV - 16
	m.G0 = a2
	b8 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b8 == a1 {
		goto aX
	}
	au = b8
aY:
	if au != 0 {
		goto aZ
	}
a0:
	a4 = au
m:
	m.StepsLeft = b - 1
	dY = Fn5522(m, a4)
	a = m.M
	b = m.StepsLeft
	ca = dY
a1:
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if d0 != 0 {
		goto a2
	}
	cb = 0
a3:
	m.G0 = a2 + 16
	h = at
	ac = cb
	goto L
aQ:
	aZ = aY
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aZ-8)))
	if ar == 0 {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	switch int32(uint32(dL)>>12)&31 - 1 {
	case 0:
		w = ar
		goto c
	default:
	case 5:
		goto a5
	}
g:
	dN = *(*int32)(unsafe.Add(a, uint32(aZ-4)))
	a0 = dN & -4
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if dO&2 == 0 {
		aZ = a0
		goto a4
	}
	b5 = a0
	goto aR
a5:
	b3 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if dM&15 != 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	if b4 != 0 {
		w = b4
		goto c
	}
	goto g
aT:
	as = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if as == 0 {
		w = B
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(as)))
	switch int32(uint32(dS)>>12)&31 - 1 {
	case 0:
		goto a6
	default:
		w = B
		goto c
	case 5:
		goto a7
	}
aS:
	ab = aa
	goto f
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if dQ&15 != 0 {
		w = B
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b6+12)))
	ab = dR
	goto f
a6:
	w = as
	goto c
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(as+8)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if dT&15 != 0 {
		w = B
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	ab = dU
	goto f
aV:
	e = i
	d = c
	f = c
	g = I
	goto a
aW:
	e = at
	d = c
	f = c
	g = I
	goto a
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(au+328)))
	ca = dZ
	goto a1
aX:
	m.StepsLeft = b - 1
	a3 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a3
	if a3 == 0 {
		a4 = a1
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a3+28)))
	if b9 == 0 {
		a4 = a1
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	au = dW
	goto aY
aZ:
	dX = *(*int32)(unsafe.Add(a, _consts[41]))
	if dX == 0 {
		goto a8
	}
	goto a0
a2:
	d1 = *(*int32)(unsafe.Add(a, uint32(at&-65536)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+36)))
	cb = base.B2i32(ca != d2)
	goto a3
M:
	cc = d3
	goto N
O:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(j == 1) != 0 {
		goto a9
	}
	ad = ac
ba:
	eC = m.G1
	if eC == 0 {
		goto bb
	}
	cm = I
bc:
	a9 = ad
	az = cm
	goto P
a9:
	a5 = 0
	d5 = m.G1
	if d5 == 2 {
		goto bd
	}
	a6 = h
	aw = c
	cd = a5
	ce = a5
be:
	ee = m.G1
	if ee == 2 {
		goto bf
	}
	cf = a5
bg:
	el = m.G1
	if el == 0 {
		goto bh
	}
	a8 = cd
	ax = ce
bi:
	en = m.G1
	cg = 0
	if base.B2i32(en == cg)|base.B2i32(cf == cg) != 0 {
		goto bj
	}
	ch = aw
bk:
	eq = m.G1
	if eq == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ck = 1
	eB = m.G1
	if eB == ck {
		k = h
		l = ac
		n = c
		o = I
		p = ck
		goto b
	}
	ad = cj
	goto ba
bd:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	eb = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(av)+12))
	a6 = ea
	aw = eb
	cd = ed
	ce = ec
	goto be
bm:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a6
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = a8
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 16
	cj = 0
	goto n
bf:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	cf = ek
	goto bg
bh:
	em = m.G0
	a7 = em - 16
	m.G0 = a7
	a8 = a7 + 12
	ax = a7
	goto bi
bj:
	m.StepsLeft = b - 1
	eo = Fn5913(m, a6, aw, a8)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bm
	}
	ch = eo
	goto bk
bl:
	er = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	m.G0 = ax + 16
	if ch != 0 {
		goto bn
	}
	ci = 2
bo:
	cj = ci
	goto n
bn:
	ci = er
	goto bo
bb:
	cl = base.B2i32(ad != 2)
	if ad != 2 {
		e = h
		d = ad
		f = c
		g = cl
		goto a
	}
	cm = cl
	goto bc
Q:
	cn = 2
	eE = m.G1
	if eE == cn {
		goto bp
	}
	aA = cn
bq:
	eL = m.G1
	eM = m.G1
	if eM == 2 {
		goto br
	}
	co = 0
bs:
	if base.B2i32(eL == 0)|base.B2i32(co == 0) != 0 {
		goto bt
	}
	cq = aA
bu:
	eV = m.G1
	if eV == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e6 = m.G1
	if e6 == 1 {
		k = h
		l = a9
		n = c
		o = az
		p = 2
		goto b
	}
	r = cs
	goto R
bp:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aA = eK
	goto bq
bw:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cp
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + cr
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aA
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + cr
	cs = 0
	goto o
br:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	co = eS
	goto bs
bt:
	cp = 0
	m.StepsLeft = b - 1
	eT = Fn3907(m, cp, aA)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bw
	}
	cq = eT
	goto bu
bv:
	cs = cq
	goto o
S:
	m.StepsLeft = b - 1
	e8 = Fn3927(m, r, c)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		k = h
		l = r
		n = c
		o = az
		p = 3
		goto b
	}
	ba = e8
	goto T
U:
	m.StepsLeft = b - 1
	fb = Fn3927(m, r, h)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		k = h
		l = r
		n = c
		o = ba
		p = 4
		goto b
	}
	C = fb
	goto V
W:
	fe = m.G1
	if fe == 2 {
		goto bx
	}
	J = r
by:
	fl = m.G1
	if fl == 2 {
		goto bz
	}
	ct = 0
bA:
	fs = m.G1
	if fs == 0 {
		goto bB
	}
bC:
	fu = m.G1
	cu = 0
	if base.B2i32(fu == cu)|base.B2i32(ct == cu) != 0 {
		goto bD
	}
e:
	fG = m.G1
	if fG == 1 {
		k = h
		l = r
		n = c
		o = C
		p = 5
		goto b
	}
	goto X
bx:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	J = fk
	goto by
bE:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = 0
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cv = 4
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + cv
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = J
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + cv
	goto e
bz:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	ct = fr
	goto bA
bB:
	if J == 0 {
		goto e
	}
	if J&3 != 0 {
		goto e
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if ft&8 != 0 {
		goto e
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn10498(m, J)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bE
	}
	goto e
Y:
	fI = m.G1
	if fI == 2 {
		goto bF
	}
	aC = 4932
	ae = r
	aD = 1
	af = -1
bG:
	fR = m.G1
	if fR == 2 {
		goto bH
	}
	aE = 0
bI:
	fY = m.G1
	cw = 0
	if base.B2i32(fY == cw)|base.B2i32(aE == cw) != 0 {
		goto bJ
	}
	D = aD
bK:
	f1 = m.G1
	if f1 == 0 {
		goto bL
	}
	aF = aC
bM:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(aE == 1) != 0 {
		goto bN
	}
	K = ae
bO:
	f6 = m.G1
	if f6 == 0 {
		goto bP
	}
	bb = aF
	aG = af
bQ:
	ga = m.G1
	if ga == 0 {
		goto bR
	}
bS:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(aE == 2) != 0 {
		goto bT
	}
h:
	gd = m.G1
	if gd == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gq = m.G1
	if gq == 1 {
		k = h
		l = r
		n = c
		o = C
		p = 6
		goto b
	}
	x = cA
	goto Z
bF:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 16
	fM = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aB)))
	fO = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = fN
	ae = fO
	aD = fP
	af = fQ
	goto bG
i:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bg
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bc
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bf
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	cA = 0
	goto p
bH:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	aE = fX
	goto bI
bJ:
	m.StepsLeft = b - 1
	fZ = Fn7989(m, aC, ae, aD, af)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		bc = aC
		bd = ae
		be = aD
		bf = af
		bg = 0
		goto i
	}
	D = fZ
	goto bK
bL:
	f2 = *(*int32)(unsafe.Add(a, _consts[78]))
	aF = f2
	goto bM
bN:
	m.StepsLeft = b - 1
	f4 = Fn5552(m, aF, 32, 27854816)
	a = m.M
	b = m.StepsLeft
	cx = 1
	f5 = m.G1
	if f5 == cx {
		bc = aF
		bd = ae
		be = D
		bf = af
		bg = cx
		goto i
	}
	K = f4
	goto bO
bP:
	cy = K + 20
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if f7&1 == 0 {
		goto bV
	}
	E = cy
bW:
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(f9)
	cz = E + 24
	*(*int32)(unsafe.Add(a, uint32(E+8))) = cz
	*(*int64)(unsafe.Add(a, uint32(cz))) = 44667633799
	*(*int64)(unsafe.Add(a, uint32(E+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(E+12))) = D
	bb = base.B2i32(D == 0)
	aG = E
	goto bQ
bV:
	f8 = *(*int32)(unsafe.Add(a, uint32(cy)))
	E = f8
	goto bW
bR:
	if bb != 0 {
		goto h
	}
	if D&3 != 0 {
		goto h
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5546(m, K, D)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		bc = bb
		bd = K
		be = D
		bf = aG
		bg = 2
		goto i
	}
	goto h
bU:
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	gf = ge | 512
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(gf)
	cA = K
	goto p
aa:
	if h == 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	if h&3 != 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gs&8 != 0 {
		e = h
		d = x
		f = c
		g = C
		goto a
	}
	bh = 0
	gt = m.G0
	bi = gt - 16
	m.G0 = bi
	cB = *(*int32)(unsafe.Add(a, _consts[40]))
	if cB == bh {
		goto bX
	}
	aI = cB
bY:
	if aI != 0 {
		goto bZ
	}
b0:
	bk = aI
q:
	m.StepsLeft = b - 1
	gw = Fn5522(m, bk)
	a = m.M
	b = m.StepsLeft
	cD = gw
b1:
	gy = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if gy != 0 {
		goto b2
	}
	aJ = 0
b3:
	m.G0 = bi + 16
	if aJ != 0 {
		e = h
		d = x
		f = c
		g = aJ
		goto a
	}
	aK = aJ
	goto ab
b4:
	gx = *(*int32)(unsafe.Add(a, uint32(aI+328)))
	cD = gx
	goto b1
bX:
	m.StepsLeft = b - 1
	bj = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bj
	if bj == 0 {
		bk = bh
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	if cC == 0 {
		bk = bh
		goto q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	aI = gu
	goto bY
bZ:
	gv = *(*int32)(unsafe.Add(a, _consts[41]))
	if gv == 0 {
		goto b4
	}
	goto b0
b2:
	gz = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+36)))
	aJ = base.B2i32(cD != gA)
	goto b3
ac:
	m.StepsLeft = b - 1
	gC = Fn5930(m, h, c, x)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		k = h
		l = x
		n = c
		o = aK
		p = 7
		goto b
	}
	bl = gC
	goto ad
ae:
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	if gG&31 != 12 {
		goto j
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bm = gH & -2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 27854816 {
		cF = 6
		goto b6
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bm+52)))
	if cE != 0 {
		bm = cE
		goto b5
	}
j:
	cF = 0
b6:
	if cF != 0 {
		goto b7
	}
	if c == 0 {
		goto r
	}
	if c&3 != 0 {
		goto r
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aL = gI
k:
	aM = aL
	goto af
b7:
	e = y
	d = c
	f = c
	g = q
	goto a
r:
	switch c {
	case 0:
		cH = 28505444
		goto b8
	default:
	case 2:
		goto b9
	case 6:
		goto ca
	}
	if c&1 != 0 {
		goto cb
	}
	cG = 28506972
cc:
	cH = cG
b8:
	gL = *(*int32)(unsafe.Add(a, uint32(cH)))
	aL = gL
	goto k
ca:
	gK = *(*int32)(unsafe.Add(a, _consts[79]))
	aL = gK
	goto k
b9:
	gJ = *(*int32)(unsafe.Add(a, _consts[80]))
	aL = gJ
	goto k
cb:
	cG = 28505372
	goto cc
ag:
	cI = 1
	m.StepsLeft = b - 1
	gN = Fn10786(m, aM, 3425, 0, cI)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == cI {
		k = aM
		l = z
		n = c
		o = q
		p = 8
		goto b
	}
	s = gN
	goto ah
ai:
	aN = z
	goto aj
ak:
	if aN != 0 {
		bp = aN
		goto ap
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cJ
	aO = cJ
	goto al
am:
	bn = 0
	m.StepsLeft = b - 1
	gS = Fn10796(m, aO, c, 3425, bn, bn, s, bn)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		k = s
		l = aO
		n = c
		o = q
		p = 9
		goto b
	}
	bo = gS
	goto an
aq:
	bq = 0
	gW = m.G1
	if gW == 2 {
		goto cd
	}
	aP = c
	aQ = 12
	br = 25297457
	aR = 3425
	bs = bq
	cK = bq
ce:
	g7 = m.G1
	if g7 != 0 {
		goto cf
	}
	ag = 2
cg:
	g8 = m.G1
	if g8 == 2 {
		goto ch
	}
	bt = bq
ci:
	hf = m.G1
	cL = 0
	if base.B2i32(hf == cL)|base.B2i32(bt == cL) != 0 {
		goto cj
	}
	t = bs
ck:
	hi = m.G1
	if hi == 0 {
		goto cl
	}
	bx = aQ
	cO = ag
cm:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(bt == 1) != 0 {
		goto cn
	}
co:
	ho = m.G1
	if ho == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hy = m.G1
	if hy == 1 {
		k = s
		l = bp
		n = c
		o = q
		p = 10
		goto b
	}
	cV = cU
	goto ar
t:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = cT
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aP
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cR
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 24
	cU = 0
	goto s
cd:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 24
	g0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(L)))
	g2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aP = g1
	aQ = g2
	br = g3
	aR = g4
	bs = g5
	cK = g6
	goto ce
cf:
	ag = cK
	goto cg
ch:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	bt = he
	goto ci
cj:
	bu = 0
	m.StepsLeft = b - 1
	hg = Fn10952(m, aP, aR, bu, bu)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		cQ = aQ
		cR = ag
		cS = bs
		cT = bu
		goto t
	}
	t = hg
	goto ck
cl:
	switch t - 2 {
	case 0, 8:
		cN = ag
		goto cq
	default:
	}
	if t == 0 {
		goto u
	}
	if t&3 != 0 {
		goto u
	}
	hj = *(*int32)(unsafe.Add(a, uint32(t)))
	bv = ag
	bw = hj & 31
v:
	if bw != aQ {
		goto cr
	}
	cN = t
cq:
	cU = cN
	goto s
cr:
	m.StepsLeft = b - 1
	hl = Fn9894(m, aR)
	a = m.M
	b = m.StepsLeft
	bx = hl
	cO = bv
	goto cm
u:
	cM = 1
	ah = base.I32_rotl(t, int32(31))
	if base.B2i32(uint32(ah) <= 5)&(int32(base.Ui32(int32(43))>>(uint(ah)%32))&cM) == 0 {
		bv = ah
		bw = t&cM | 20
		goto v
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[81])))
	bv = ah
	bw = hk
	goto v
cn:
	m.StepsLeft = b - 1
	Fn5045(m, aP, br, bx, t)
	a = m.M
	b = m.StepsLeft
	cP = 1
	hn = m.G1
	if hn == cP {
		cQ = bx
		cR = cO
		cS = t
		cT = cP
		goto t
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	cW = base.B2i32(u == 2)
	if cW == 0 {
		goto cs
	}
	bz = cW
ct:
	if s != 0 {
		c9 = s
		bE = u
		bF = c
		da = bz
		goto aB
	}
	bA = bz
	goto at
cs:
	if u == 0 {
		goto l
	}
	if u&3 != 0 {
		goto l
	}
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if hA&31 != 12 {
		goto l
	}
	hB = *(*int32)(unsafe.Add(a, uint32(u+16)))
	by = hB & -2
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by == 27854816 {
		aS = 6
		goto cv
	}
	cX = *(*int32)(unsafe.Add(a, uint32(by+52)))
	if cX != 0 {
		by = cX
		goto cu
	}
l:
	aS = 0
cv:
	if aS != 0 {
		e = s
		d = u
		f = c
		g = aS
		goto a
	}
	bz = aS
	goto ct
au:
	hD = m.G1
	if hD == 2 {
		goto cw
	}
	bB = c
	bC = 25297457
cx:
	hK = m.G1
	hL = m.G1
	if hL == 2 {
		goto cy
	}
	cZ = 0
cz:
	if base.B2i32(hK == 0)|base.B2i32(cZ == 0) != 0 {
		goto cA
	}
cB:
	hT = m.G1
	if hT == 0 {
		goto cC
	}
cD:
	h3 = m.G1
	if h3 == 1 {
		k = s
		l = u
		n = c
		o = bA
		p = 11
		goto b
	}
	goto av
cw:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 8
	hH = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(cY)))
	hJ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	bB = hI
	bC = hJ
	goto cx
cE:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = 0
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bB
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bC
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 8
	goto cD
cy:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	cZ = hR
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn5042(m, bB, bC, 25252863)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto cE
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if ai != 0 {
		goto cF
	}
	G = 0
	h6 = base.B2i32(O == G)
	if O == G {
		e = F
		d = G
		f = h6
		g = O
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F+16)))
	H = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = H & 2147418113
	if ak == 858980353 {
		e = aj
		d = G
		f = ak
		g = H
		goto a
	}
	if ak == 1145307137 {
		e = aj
		d = G
		f = ak
		g = H
		goto a
	}
	if H&2 == 0 {
		goto cG
	}
	al = aj
	am = ak
cH:
	if am == 858980353 {
		e = al
		d = G
		f = am
		g = H
		goto a
	}
	c4 = base.B2i32(am == 1145307137)
	if am == 1145307137 {
		e = al
		d = G
		f = c4
		g = H
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(al-4)))
	c5 = al
	c6 = h8
	c7 = c4
	c8 = H
	goto az
cF:
	*(*int32)(unsafe.Add(a, uint32(F+20))) = ai
	e = F
	d = F + 12 | 1
	f = ai
	g = O
	goto a
cG:
	c2 = aj
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c2-4)))
	bD = h7 & -4
	c3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if c3&2 == 0 {
		c2 = bD
		goto cI
	}
	al = bD
	am = c3 & 2147418113
	goto cH
aA:
	m.G0 = aq + 16
	m.StepsLeft = b
	return d
aC:
	m.StepsLeft = b - 1
	Fn5045(m, bF, 25297457, 25296960, bE)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		k = c9
		l = bE
		n = bF
		o = da
		p = 12
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bY, bZ, b0, b1, b2, c, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, aK, e, G, t, p, u, i int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, X, cl, cm, cn, co, cp int32
	var cq, cr, v, cs, aV, aW, k, j, ct, cu, cv, Y, aX, Z, cw, cx int32
	var cy, aY, aZ, a0, aa, a1, ab, a2, a3, a4, cz, a5, a6, a7, a8, H int32
	var w, g, ac, h, x, ad, ae, af, ag, ah, cA, a9, ai, cB, ba, bb int32
	var cC, cD, aj, cE, bc, cF, ak, al, cG, q, y, bd, cH, am, be, bf int32
	var z, bg, I, cI, bh, cJ, bi, bj, bk, bl, bm, l, r, J, K, n int32
	var cK, bn, cL, an, bo, bp, A, bq, cM, ao, br, cN, bs, ap, bt, cO int32
	var cP, cQ, cR, aq, bu, L, B, C, cS, o, s, D, cT, ar, as, bv int32
	var bw, cU, at, cV, bx, E, F, by, bz, au, cW, av, aw, ax, ay, az int32
	var aA, cX, bA, cY, cZ, c0, c1, c2, c3, c4, bB, c5, c6, c7, c8, c9 int32
	var da, db, bC, dc, dd, bD, bE, aB, de, bF, bG, df, dg, dh, di, dj int32
	var dk, dl, bH, dm, dn, do, dp, dq, bI, dr, ds, N, aC, aD, dt, bJ int32
	var du, dv, dw, dx, dy, bK, dz, dA, aE, bL, dB, dC, dD, dE, dF, dG int32
	var dH, bM, dI, dJ, O, dK, aF, aG, dL, bN, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, bO, dU, dV, dW, dX, dY, bP, bQ, bR, dZ, bS, d0, d1, d2 int32
	var d3, d4, bT, d5, d6, aH, bU, d7, d8, d9, ea, eb, ec, ed, bV, ee int32
	var ef, P, eg, aI, aJ, eh, bW, ei, ej, ek, el, em, en, eo, ep, bX int32
	var eq, er, es, et, eu, Q, R, S, T, U, V, W, ev, ew, ex, ey int32
	var ez, eA, d, eB, eC, eD int32
	f = 0
	bY = m.G1
	if bY == 2 {
		goto f
	}
	aK = l0
	e = l1
	G = l2
	t = l3
	p = l4
	u = l5
	i = l6
	aL = f
	aM = f
	aN = f
	aO = f
	aP = f
	aQ = f
	aR = f
	aS = f
	aT = f
	aU = f
	X = f
g:
	cl = m.G1
	if cl == 2 {
		goto h
	}
	v = f
i:
	cs = m.G1
	if cs == 0 {
		goto j
	}
	H = aK
	w = aL
	g = aM
	ac = aN
	h = aO
	x = aP
	ad = aQ
	ae = aR
	af = aS
	ag = aT
	ah = aU
k:
	cA = m.G1
	if cA == 0 {
		goto l
	}
	ai = H
m:
	cB = m.G1
	ba = 0
	if base.B2i32(cB == ba)|base.B2i32(v == ba) != 0 {
		goto n
	}
	aj = x
o:
	cE = m.G1
	if cE == 0 {
		goto p
	}
	ak = ai
	al = aj
d:
	cG = m.G1
	if cG == 0 {
		goto q
	}
	bi = ak
	bj = t
	bk = p
	bl = w
	bm = al
r:
	l = bi
	r = bj
	J = bk
	K = bl
	n = bm
b:
	cK = m.G1
	if cK == 0 {
		goto s
	}
	aq = l
	bu = r
	L = J
	B = K
	C = X
t:
	cS = m.G1
	if cS == 0 {
		goto u
	}
	ay = aq
	az = bu
	aA = L
v:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(v == 1) != 0 {
		goto w
	}
x:
	ds = m.G1
	if ds == 0 {
		goto y
	}
	N = ay
	aC = az
	aD = aA
z:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(v == 2) != 0 {
		goto A
	}
B:
	dY = m.G1
	if dY == 0 {
		goto C
	}
	bP = N
	bQ = aC
	bR = aD
D:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(v == 3) != 0 {
		goto E
	}
F:
	eu = m.G1
	if eu == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 72
	b2 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = b3
	e = ck
	G = b4
	t = b5
	p = b6
	u = b7
	i = b8
	aL = b9
	aM = ca
	aN = cb
	aO = cc
	aP = cd
	aQ = ce
	aR = cf
	aS = cg
	aT = ch
	aU = ci
	X = cj
	goto g
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = W
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = V
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 72
	m.StepsLeft = b
	return 0
h:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	v = cr
	goto i
j:
	aV = 4
	aW = *(*int32)(unsafe.Add(a, uint32(e+aV)))
	k = *(*int32)(unsafe.Add(a, uint32(aW-aV)))
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if j&1 != 0 {
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cv = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Y = cu
	aX = ct
	Z = cv
I:
	if k&1 != 0 {
		goto J
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cy = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aY = cx
	aZ = cw
	a0 = cy
K:
	aa = 0
	a1 = base.B2i32(Y&1 == aa)
	if a1 == aa {
		goto L
	}
	a6 = aa
	a7 = a1
	a8 = Z
M:
	H = base.B2i32(t == 0)
	w = j
	g = a6
	ac = k
	h = a0
	x = a7
	ad = a8
	ae = Y
	af = aX
	ag = aY
	ah = aZ
	goto k
H:
	Y = int32(uint32(j)>>4) & 8191
	aX = int32(uint32(j) >> 17)
	Z = int32(uint32(j)>>1) & 7
	goto I
J:
	aY = int32(uint32(k)>>4) & 8191
	aZ = 0
	a0 = int32(uint32(k)>>1) & 7
	goto K
L:
	ab = *(*int32)(unsafe.Add(a, uint32(aW-8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a3 = 0
	a4 = base.B2i32(a2&8192 == a3)
	if a4 == a3 {
		goto N
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	a5 = cz
O:
	a6 = ab
	a7 = a4
	a8 = a5 + Z - 1
	goto M
N:
	a5 = int32(uint32(a2)>>15) & 127
	goto O
l:
	if H != 0 {
		ak = H
		al = x
		goto d
	}
	a9 = base.B2i32(p == 0)
	if p == 0 {
		ak = a9
		al = x
		goto d
	}
	ai = a9
	goto m
n:
	bb = 1
	m.StepsLeft = b - 1
	cC = Fn10792(m, e, w, t, bb)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == bb {
		Q = ai
		R = t
		S = p
		T = w
		U = x
		V = X
		W = 0
		goto a
	}
	aj = cC
	goto o
p:
	bc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cF = *(*int32)(unsafe.Add(a, uint32(bc)))
	l = bc
	r = cF
	J = p
	K = w
	n = aj
	goto b
q:
	q = *(*int32)(unsafe.Add(a, uint32(e+16)))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if y&2 == 0 {
		goto P
	}
	bf = y
	z = q
Q:
	bg = 0
	I = bf & 2147418113
	if I == 858980353 {
		l = q
		r = y
		J = I
		K = z
		n = bg
		goto b
	}
	cI = base.B2i32(I == 1145307137)
	if I == 1145307137 {
		l = q
		r = y
		J = cI
		K = z
		n = bg
		goto b
	}
	bh = z - 4
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = q
	bj = y
	bk = bh
	bl = z
	bm = cJ
	goto r
P:
	bd = q
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bd-4)))
	am = cH & -4
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if be&2 == 0 {
		bd = am
		goto R
	}
	bf = be
	z = am
	goto Q
s:
	if r&2 == 0 {
		goto S
	}
	bp = r
	A = l
T:
	if bp&4 != 0 {
		goto U
	}
	if l != A {
		goto V
	}
	bs = e
W:
	ap = bs + 8
X:
	bt = 4
	cO = *(*int32)(unsafe.Add(a, uint32(e+bt)))
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+bt)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	aq = g & -3
	bu = ap
	L = cO
	B = A
	C = cR
	goto t
S:
	bn = l
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bn-4)))
	an = cL & -4
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	if bo&2 == 0 {
		bn = an
		goto Y
	}
	bp = bo
	A = an
	goto T
U:
	bq = 4
	cM = *(*int32)(unsafe.Add(a, uint32(A+bq)))
	ap = cM + bq
	goto X
V:
	ao = e
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = ao + 28
	cN = *(*int32)(unsafe.Add(a, uint32(ao+44)))
	if A != cN {
		ao = br
		goto Z
	}
	bs = br
	goto W
u:
	if aq != 0 {
		goto aa
	}
	E = L - 4
ab:
	F = E + h<<2
	by = base.B2i32(uint32(e) <= uint32(F+28))
	if uint32(e) <= uint32(F+28) {
		av = by
		aw = E
		ax = F
		goto c
	}
	if 1073741824 <= uint32(h) {
		bP = by
		bQ = E
		bR = F
		goto D
	}
	if h == 0 {
		goto e
	}
	bz = h << 2
	if bz == 0 {
		goto e
	}
	base.MemoryCopy(m, E, B+(-2-(h+C))<<2, bz)
e:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(i))) = 303130
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h + ad
	au = 4
	*(*int32)(unsafe.Add(a, uint32(e+au))) = F
	*(*int32)(unsafe.Add(a, uint32(u+8))) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ag&-405 | ae&8452
	cW = *(*int32)(unsafe.Add(a, uint32(G+au)))
	*(*int32)(unsafe.Add(a, uint32(u+au))) = cW
	m.StepsLeft = b
	return n
c:
	ay = av
	az = aw
	aA = ax
	goto v
aa:
	o = L - 8
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s&8192 == 0 {
		goto ac
	}
	ar = int32(uint32(s)>>15) & 127
	if uint32(e) <= uint32(ar<<2+o+28) {
		av = ar
		aw = s
		ax = o
		goto c
	}
	as = ar
	bv = g + 12
ad:
	if as != 0 {
		goto ae
	}
	at = s
af:
	if at&8192 != 0 {
		bx = int32(uint32(at)>>15) & 127
		goto ag
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bx = cV
ag:
	E = o + bx<<2
	goto ab
ac:
	D = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if uint32(e) <= uint32(D<<2+o+28) {
		av = D
		aw = s
		ax = o
		goto c
	}
	if 1073741824 <= uint32(D) {
		N = D
		aC = s
		aD = o
		goto z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g+20)))
	as = D
	bv = cT
	goto ad
ae:
	bw = as << 2
	if bw != 0 {
		goto ah
	}
ai:
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	at = cU
	goto af
ah:
	base.MemoryCopy(m, o, bv, bw)
	goto ai
w:
	bA = 0
	cY = m.G1
	if cY == 2 {
		goto aj
	}
	bB = bA
ak:
	c5 = m.G1
	if c5 == 2 {
		goto al
	}
	bC = bA
am:
	dc = m.G1
	if dc == 0 {
		goto an
	}
	aB = bB
ao:
	de = m.G1
	bF = 0
	if base.B2i32(de == bF)|base.B2i32(bC == bF) != 0 {
		goto ap
	}
aq:
	dg = m.G1
	if dg == 0 {
		goto ar
	}
as:
	bI = 1
	dr = m.G1
	if dr == bI {
		Q = ay
		R = az
		S = aA
		T = B
		U = n
		V = C
		W = bI
		goto a
	}
	goto x
aj:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bB = c4
	goto ak
at:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bH
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aB
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bH
	goto as
al:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bC = db
	goto am
an:
	dd = m.G0
	bD = dd - 16
	m.G0 = bD
	bE = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = bE
	aB = bE
	goto ao
ap:
	bG = 1
	m.StepsLeft = b - 1
	Fn10730(m, aB, bG)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == bG {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bJ = 0
	du = m.G1
	if du == 2 {
		goto au
	}
	aE = 4
	bL = bJ
av:
	dB = m.G1
	if dB == 2 {
		goto aw
	}
	bM = bJ
ax:
	dI = m.G1
	if dI == 0 {
		goto ay
	}
	aF = aE
	aG = bL
az:
	dL = m.G1
	bN = 0
	if base.B2i32(dL == bN)|base.B2i32(bM == bN) != 0 {
		goto aA
	}
aB:
	dN = m.G1
	if dN == 0 {
		goto aC
	}
aD:
	dX = m.G1
	if dX == 1 {
		Q = N
		R = aC
		S = aD
		T = B
		U = n
		V = C
		W = 2
		goto a
	}
	goto B
au:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bK)))
	dA = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	aE = dz
	bL = dA
	goto av
aE:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aF
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aG
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	goto aD
aw:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bM = dH
	goto ax
ay:
	dJ = m.G0
	O = dJ - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O))) = aE
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = dK
	aG = O
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4979(m, aF, 25349411, aG)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bS = 0
	d0 = m.G1
	if d0 == 2 {
		goto aF
	}
	aH = 4
	bU = bS
aG:
	d7 = m.G1
	if d7 == 2 {
		goto aH
	}
	bV = bS
aI:
	ee = m.G1
	if ee == 0 {
		goto aJ
	}
	aI = aH
	aJ = bU
aK:
	eh = m.G1
	bW = 0
	if base.B2i32(eh == bW)|base.B2i32(bV == bW) != 0 {
		goto aL
	}
aM:
	ej = m.G1
	if ej == 0 {
		goto aN
	}
aO:
	et = m.G1
	if et == 1 {
		Q = bP
		R = bQ
		S = bR
		T = B
		U = n
		V = C
		W = 3
		goto a
	}
	goto F
aF:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	aH = d5
	bU = d6
	goto aG
aP:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aI
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = aJ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	goto aO
aH:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bV = ed
	goto aI
aJ:
	ef = m.G0
	P = ef - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = h
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = eg
	aJ = P
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4979(m, aI, 25349411, aJ)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, dp, dq, dr, ds, dt, h, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, d, c, k, l, bU, bV, bW, bX, bY, bZ, aW, b0, dG int32
	var dH, dI, dJ, dK, dL, dM, i, dN, dO, ai, y, Q, aX, b1, aj, dP int32
	var b2, aY, dQ, aZ, dR, b3, dS, dT, b4, ak, al, am, b5, b6, a0, a1 int32
	var a2, a3, e, A, R, a4, a5, dU, an, b7, dV, dW, dX, b8, b9, ca int32
	var S, cb, n, f, dY, cc, ao, dZ, cd, T, d0, d1, d2, d3, d4, E int32
	var d5, d6, d7, d8, d9, ea, eb, a6, U, a7, ce, cf, ap, aq, ec, ed int32
	var ee, ef, eg, eh, ei, ar, ej, ek, cg, as, at, el, em, au, en, ch int32
	var ci, eo, ep, V, eq, cj, av, er, ck, es, cl, et, F, eu, cm, ev int32
	var cn, a8, a9, ew, ex, ey, ba, ez, bb, bc, bd, be, bf, eA, eB, eC int32
	var eD, eE, eF, G, eG, eH, eI, co, eJ, cp, H, cq, eK, cr, aw, z int32
	var eL, cs, eM, eN, eO, eP, eQ, ct, eR, eS, bg, bh, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, cu, cv, e1, e2, ax, e3, cw, e4, e5, K, e6, e7 int32
	var e8, e9, fa, fb, fc, cx, fd, fe, ff, cy, cz, fg, W, fh, ay, fi int32
	var fj, fk, X, fl, fm, fn, fo, fp, fq, L, fr, fs, ft, fu, fv, fw int32
	var az, bi, bj, bk, bl, bm, fx, fy, fz, fA, fB, fC, fD, fE, cA, bn int32
	var fF, fG, cB, fH, fI, fJ, fK, fL, fM, fN, N, fO, fP, fQ, cC, fR int32
	var bo, fS, aA, Y, fT, cD, fU, fV, fW, fX, fY, bp, fZ, f0, f1, aB int32
	var I, cE, f2, f3, f4, f5, f6, f7, f8, aC, f9, ga, bq, g, gb, cF int32
	var br, gc, cG, gd, ge, aD, gf, gg, gh, aE, gi, gj, cH, gk, bs, gl int32
	var aF, bt, gm, gn, gp, cI, gq, bu, bv, bw, gr, gs, gt, gu, gv, gw int32
	var bx, gx, gy, gz, cJ, gA, O, gB, Z, gC, gD, gE, gF, gG, B, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, aa, by, aG, bz, bA, bB, bC, bD, gP int32
	var gQ, gR, gS, gT, gU, gV, ab, gW, cK, gX, gY, bE, gZ, cL, g0, ac int32
	var P, ad, g1, g2, cM, aH, g3, g4, cN, g5, aI, g6, g7, g8, bF, g9 int32
	var bG, ha, hb, cO, hc, aJ, aK, aL, aM, hd, he, hf, hg, hh, hi, C int32
	var hj, hk, hl, cP, hm, cQ, cR, ae, aN, hn, cS, aO, ho, bH, cT, hp int32
	var cU, hq, bI, hr, hs, ht, hu, aP, J, hv, hw, hx, D, hy, bJ, aQ int32
	var af, hz, bK, bL, hA, hB, bM, hC, cV, cW, cX, cY, ag, bN, ah, hD int32
	var hE, hF, hG, cZ, hH, hI, c0, aR, aS, bO, aT, hJ, hK, aU, hL, hM int32
	var hN, c1, hO, hP, c2, c3, c4, c5, c6, bP, c7, c8, c9, hQ, da, db int32
	var bQ, dc, dd, de, df, dg, hR, dh, hS, hT, hU, hV, hW, di, hX, hY int32
	var bR, dj, hZ, h0, h1, h2, h3, h4, h5, dk, h6, h7, aV, h8, bS, bT int32
	var h9, dl, ia, ib, ic, id, ie, ig, ih, ii, dm, ij, ik, il, im, in int32
	var o, p, q, r, s, t, u, v, w, io, ip, iq, ir, is, it, j int32
	var iu, iv, iw int32
	var dn, do int64
	_, _ = g7, hM
	x = 0
	dp = m.G1
	if dp == 2 {
		goto r
	}
	d = l0
	c = l1
	k = l2
	l = l3
	bU = x
	bV = x
	bW = x
	bX = x
	bY = x
	bZ = x
	aW = x
	b0 = x
s:
	dG = m.G1
	if dG == 2 {
		goto t
	}
	i = x
u:
	dN = m.G1
	if dN == 0 {
		goto v
	}
	a0 = bU
	a1 = x
	a2 = bV
	a3 = bW
	e = bX
	A = bY
	R = bZ
	a4 = aW
	a5 = b0
w:
	dU = m.G1
	if dU == 0 {
		goto x
	}
	S = a0
	cb = a1
	n = a2
	f = a4
y:
	dY = m.G1
	if dY == 0 {
		goto z
	}
	ao = R
A:
	dZ = m.G1
	cd = 0
	if base.B2i32(dZ == cd)|base.B2i32(i == cd) != 0 {
		goto B
	}
	cp = S
C:
	H = cp
	cq = ao
D:
	eK = m.G1
	if eK == 0 {
		goto E
	}
	aw = k
	z = cq
F:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	W = H
H:
	fh = m.G1
	if fh != 0 {
		goto I
	}
	ay = base.B2i32(n == 0)
J:
	fi = m.G1
	if fi == 0 {
		goto K
	}
	X = ay
L:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
	bo = W
N:
	fS = m.G1
	if fS == 0 {
		cR = X
		ae = bo
		aN = n
		goto O
	}
	aA = X
	Y = bo
P:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(i == 3) != 0 {
		goto Q
	}
	O = n
R:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
	cQ = Y
T:
	cR = aA
	ae = cQ
	aN = O
O:
	hn = m.G1
	if hn == 0 {
		goto U
	}
	bI = cR
V:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
X:
	ht = m.G1
	if ht == 0 {
		goto Y
	}
	aP = bI
	J = l
Z:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
	D = aN
ab:
	hy = m.G1
	if hy == 0 {
		goto ac
	}
	aQ = aP
	af = ae
ad:
	hz = m.G1
	if hz == 0 {
		goto ae
	}
	bL = aQ
af:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(i == 7) != 0 {
		goto ag
	}
ah:
	bM = bL
g:
	hC = m.G1
	if hC == 0 {
		goto ai
	}
	ag = c
	bN = bM
	ah = af
aj:
	hD = m.G1
	if hD == 0 {
		goto ak
	}
al:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(i == 8) != 0 {
		goto am
	}
c:
	hG = m.G1
	if hG == 0 {
		goto an
	}
	aR = d
	aS = bN
	bO = ah
	aT = z
ao:
	hJ = m.G1
	if hJ == 0 {
		goto ap
	}
	aU = aR
aq:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(i == 9) != 0 {
		goto ar
	}
as:
	c1 = aU
at:
	hO = m.G1
	if hO == 0 {
		goto au
	}
	c2 = bO
av:
	c3 = c1
	c4 = ag
	c5 = aS
	c6 = J
	bP = c2
	c7 = D
	c8 = aT
	c9 = f
aw:
	hQ = m.G1
	if hQ == 0 {
		goto ax
	}
	da = c3
	db = c4
	bQ = c5
	dc = c6
	dd = bP
	de = c7
	df = c8
	dg = c9
ay:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(i == 10) != 0 {
		goto az
	}
aA:
	in = m.G1
	if in == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 48
	dt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	dv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+40))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+44))
	d = du
	c = dv
	k = dw
	l = dx
	bU = dy
	bV = dz
	bW = dF
	bX = dA
	bY = dB
	bZ = dC
	aW = dD
	b0 = dE
	goto s
a:
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = w
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 4
	it = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = a5
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = a3
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 48
	m.StepsLeft = b
	return 0
t:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	i = dM
	goto u
v:
	dO = m.G0
	ai = dO - 48
	m.G0 = ai
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	aX = 0
	b1 = base.B2i32(y&3 == aX) & base.B2i32(y != aX)
	if b1&base.B2i32(Q&31 == 5) == aX {
		goto aC
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if dT != 0 {
		goto aD
	}
	b4 = y
aE:
	ak = aW
	al = y
	am = b4
d:
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = b5
	b6 = 0
	a0 = b6
	a1 = base.B2i32(k < b6)
	a2 = Q
	a3 = am
	e = ai
	A = b5
	R = ai
	a4 = ak
	a5 = al
	goto w
aC:
	aj = Q & 8192
	if aj != 0 {
		goto aF
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y+20)))
	b2 = dP
aG:
	aY = *(*int32)(unsafe.Add(a, uint32(b2)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if dQ != 0 {
		ak = aj
		al = aY
		am = 2
		goto d
	}
	if b1 != 0 {
		goto aH
	}
	aZ = aj
aI:
	if aZ != 0 {
		goto aJ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(y+20)))
	b3 = dR
aK:
	dS = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	ak = aZ
	al = aY
	am = dS
	goto d
aF:
	b2 = y + 12
	goto aG
aH:
	if Q&31 == 5 {
		ak = aj
		al = aY
		am = y
		goto d
	}
	aZ = Q & 8192
	goto aI
aJ:
	b3 = y + 12
	goto aK
aD:
	b4 = 2
	goto aE
x:
	if a1 != 0 {
		c3 = d
		c4 = c
		c5 = k
		c6 = l
		bP = a0
		c7 = a2
		c8 = R
		c9 = a4
		goto aw
	}
	an = c
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if b7 != 3 {
		goto aM
	}
	dW = *(*int32)(unsafe.Add(a, uint32(an+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+20)))
	an = dX
	goto aL
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	b9 = k << 2
	ca = b9 + 4
	S = ca
	cb = base.B2i32(1023 < uint32(ca))
	n = b8
	f = b9
	goto y
aN:
	b8 = 0
	goto h
aM:
	switch b7 - 1 {
	case 0, 1:
		goto aN
	default:
	}
	dV = *(*int32)(unsafe.Add(a, uint32(an+12)))
	b8 = dV
	goto h
z:
	if cb != 0 {
		ao = e + 4
		goto A
	}
	cc = R - (S+15)&-16
	m.G0 = cc
	H = cc
	cq = R
	goto D
B:
	T = 0
	d0 = m.G1
	if d0 == 2 {
		goto aO
	}
	a6 = ao
	U = S
	a7 = 1
	ce = T
	cf = T
	ap = T
	aq = T
aP:
	ec = m.G1
	if ec == 2 {
		goto aQ
	}
	ar = T
aR:
	ej = m.G1
	if ej == 0 {
		goto aS
	}
	as = ce
	at = cf
aT:
	el = m.G1
	if el == 0 {
		goto aU
	}
	au = a6
aV:
	en = m.G1
	ch = 0
	if base.B2i32(en == ch)|base.B2i32(ar == ch) != 0 {
		goto aW
	}
aX:
	ep = m.G1
	if ep == 0 {
		goto aY
	}
	V = au
aZ:
	eq = m.G1
	if eq == 0 {
		goto a0
	}
	av = as
a1:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(ar == 1) != 0 {
		goto a2
	}
	F = av
a3:
	eu = m.G1
	if eu == 0 {
		goto a4
	}
	a8 = ap
	a9 = aq
a5:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(ar == 2) != 0 {
		goto a6
	}
	ba = V
a7:
	ez = m.G1
	if ez == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eJ = m.G1
	if eJ == 1 {
		o = d
		p = c
		q = k
		r = l
		s = S
		t = n
		u = ao
		v = f
		w = 0
		goto a
	}
	cp = co
	goto C
aO:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 28
	d4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(E)))
	d6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(E)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a6 = d5
	U = eb
	a7 = d6
	ce = d7
	cf = d8
	ap = d9
	aq = ea
	goto aP
e:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bf
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = be
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 28
	co = 0
	goto i
aQ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ar = ei
	goto aR
aS:
	ek = m.G0
	cg = ek - 16
	m.G0 = cg
	as = base.B2i32(0 <= U)
	at = cg
	goto aT
aU:
	if as != 0 {
		V = a6
		goto aZ
	}
	em = *(*int32)(unsafe.Add(a, _consts[0]))
	au = em
	goto aV
aW:
	ci = 0
	m.StepsLeft = b - 1
	Fn4979(m, au, 25356223, ci)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bb = au
		bc = as
		bd = ap
		be = aq
		bf = ci
		goto e
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	cj = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cj
	av = cj
	goto a1
a2:
	ck = 0
	m.StepsLeft = b - 1
	es = Fn5538(m, av, ck, 32794, 1610612736, ck, 16)
	a = m.M
	b = m.StepsLeft
	cl = 1
	et = m.G1
	if et == cl {
		bb = V
		bc = av
		bd = ap
		be = aq
		bf = cl
		goto e
	}
	F = es
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5548(m, F)
	a = m.M
	b = m.StepsLeft
	cm = F + 12
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(ev)
	cn = F + 4
	*(*int64)(unsafe.Add(a, uint32(cn))) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = F
	a8 = cm
	a9 = cn
	goto a5
a6:
	m.StepsLeft = b - 1
	ex = Fn5715(m, U)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		bb = V
		bc = F
		bd = a8
		be = a9
		bf = 2
		goto e
	}
	ba = ex
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(F+8))) = U
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(a7)
	m.G0 = at + 16
	co = ba
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	cr = base.B2i32(1073741824 <= uint32(k))
	if 1073741824 <= uint32(k) {
		da = d
		db = c
		bQ = k
		dc = l
		dd = H
		de = n
		df = cr
		dg = f
		goto ay
	}
	if k == 0 {
		goto j
	}
	if f == 0 {
		goto j
	}
	base.MemoryCopy(m, H+4, l, f)
j:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(e+12))) = dn
	*(*int64)(unsafe.Add(a, uint32(e+20))) = dn
	*(*int32)(unsafe.Add(a, uint32(e+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	aw = e + 8
	z = cr
	goto F
G:
	cs = 0
	eM = m.G1
	if eM == 2 {
		goto a9
	}
	bg = aw
	bh = cs
ba:
	eT = m.G1
	eU = m.G1
	if eU == 2 {
		goto bb
	}
	cu = cs
bc:
	if base.B2i32(eT == 0)|base.B2i32(cu == 0) != 0 {
		goto bd
	}
	ax = bh
be:
	e3 = m.G1
	if e3 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cz = 1
	fg = m.G1
	if fg == cz {
		o = d
		p = c
		q = aw
		r = l
		s = H
		t = n
		u = z
		v = f
		w = cz
		goto a
	}
	W = cy
	goto H
a9:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 8
	eQ = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(ct)))
	eS = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	bg = eR
	bh = eS
	goto ba
bg:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = cv
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = bg
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bh
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 8
	cy = 0
	goto k
bb:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cu = e0
	goto bc
bd:
	cv = 0
	m.StepsLeft = b - 1
	e1 = Fn5552(m, cv, 32, 27861308)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto bg
	}
	ax = e1
	goto be
bf:
	cw = ax + 20
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+16))))
	if e4&1 == 0 {
		goto bh
	}
	K = cw
bi:
	do = 0
	*(*int64)(unsafe.Add(a, uint32(K+21))) = do
	e6 = 15
	*(*uint8)(unsafe.Add(a, uint32(K+20))) = uint8(e6)
	*(*int64)(unsafe.Add(a, uint32(K+12))) = do
	*(*int32)(unsafe.Add(a, uint32(K+8))) = bg
	*(*int32)(unsafe.Add(a, uint32(K+28))) = 0
	cy = ax
	goto k
bh:
	e5 = *(*int32)(unsafe.Add(a, uint32(cw)))
	K = e5
	goto bi
I:
	ay = aw
	goto J
K:
	if ay != 0 {
		aA = ay
		Y = W
		goto P
	}
	fj = *(*int32)(unsafe.Add(a, uint32(n+4)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+32)))
	X = fk
	goto L
M:
	fm = m.G1
	if fm == 2 {
		goto bj
	}
	az = W
	bi = X
	bj = a5
	bk = a3
	bl = n
	bm = 6
bk:
	fx = m.G1
	fy = m.G1
	if fy == 2 {
		goto bl
	}
	cA = 0
bm:
	if base.B2i32(fx == 0)|base.B2i32(cA == 0) != 0 {
		goto bn
	}
	cB = az
bo:
	fH = m.G1
	if fH == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fR = m.G1
	if fR == 1 {
		o = d
		p = c
		q = X
		r = l
		s = W
		t = n
		u = z
		v = f
		w = 2
		goto a
	}
	bo = cC
	goto N
bj:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 24
	fq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	fs = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(L)+20))
	az = fr
	bi = fs
	bj = ft
	bk = fu
	bl = fv
	bm = fw
	goto bk
bq:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bn
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(N))) = az
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = bm
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 24
	cC = 0
	goto l
bl:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	cA = fE
	goto bm
bn:
	bn = 0
	m.StepsLeft = b - 1
	fF = Fn7028(m, az, bi, bj, bk, bn, bl, bn, bm, 28471632, 2)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto bq
	}
	cB = fF
	goto bo
bp:
	cC = cB
	goto l
Q:
	cD = 0
	fU = m.G1
	if fU == 2 {
		goto br
	}
	aB = 25330758
	I = 6
	cE = cD
bs:
	f2 = m.G1
	if f2 == 2 {
		goto bt
	}
	aC = cD
bu:
	f9 = m.G1
	if f9 == 0 {
		goto bv
	}
	g = cE
bw:
	gb = m.G1
	if gb == 0 {
		goto bx
	}
	br = aB
by:
	gc = m.G1
	cG = 0
	if base.B2i32(gc == cG)|base.B2i32(aC == cG) != 0 {
		goto bz
	}
bA:
	ge = m.G1
	if ge == 0 {
		goto bB
	}
	aD = br
m:
	gf = m.G1
	if gf == 0 {
		goto bC
	}
	aE = aD
bD:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(aC == 1) != 0 {
		goto bE
	}
	bs = aE
bF:
	gl = m.G1
	if gl == 0 {
		goto bG
	}
	aF = bs
	bt = I
bH:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(aC == 2) != 0 {
		goto bI
	}
	cI = aF
bJ:
	gq = m.G1
	if gq == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gA = m.G1
	if gA == 1 {
		o = d
		p = c
		q = aA
		r = l
		s = Y
		t = n
		u = z
		v = f
		w = 3
		goto a
	}
	O = cJ
	goto R
br:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 12
	fY = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	f0 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aB = fZ
	I = f1
	cE = f0
	goto bs
f:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = bw
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bu
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = g
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	cJ = 0
	goto n
bt:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	aC = f8
	goto bu
bv:
	ga = m.G0
	bq = ga - 32
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = 1610612736
	g = bq
	goto bw
bx:
	if aB != 0 {
		aD = aB
		goto m
	}
	cF = 25403579
	if I == 0 {
		aD = cF
		goto m
	}
	br = cF
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5015(m, 25298578, 755, 25209196, 25341829)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		bu = br
		bv = I
		bw = 0
		goto f
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	gg = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gg
	gh = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+30)) = uint16(gh)
	aE = g + 4
	goto bD
bE:
	m.StepsLeft = b - 1
	gj = Fn9416(m, aE)
	a = m.M
	b = m.StepsLeft
	cH = 1
	gk = m.G1
	if gk == cH {
		bu = aE
		bv = I
		bw = cH
		goto f
	}
	bs = gj
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bs
	aF = g + 4
	bt = g + 30
	goto bH
bI:
	m.StepsLeft = b - 1
	gn = Fn9390(m, 28506928, aF, bt)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		bu = aF
		bv = bt
		bw = 2
		goto f
	}
	cI = gn
	goto bJ
bK:
	m.G0 = g + 32
	cJ = cI
	goto n
S:
	Z = 0
	gC = m.G1
	if gC == 2 {
		goto bL
	}
	aa = Y
	by = O
	aG = O
	bz = O
	bA = Z
	bB = Z
	bC = Z
	bD = Z
bM:
	gP = m.G1
	if gP == 2 {
		goto bN
	}
	ab = Z
bO:
	gW = m.G1
	cK = 0
	if base.B2i32(gW == cK)|base.B2i32(ab == cK) != 0 {
		goto bP
	}
	bE = bB
bQ:
	gZ = m.G1
	if gZ == 0 {
		goto bR
	}
	ac = bE
	P = bC
	ad = bD
bS:
	g1 = m.G1
	if g1 == 0 {
		goto bT
	}
	aH = ac
bU:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(ab == 1) != 0 {
		goto bV
	}
	aI = aH
bW:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(ab == 2) != 0 {
		goto bX
	}
bY:
	bF = aI
o:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(ab == 3) != 0 {
		goto bZ
	}
	cO = aa
b0:
	hc = m.G1
	if hc == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hm = m.G1
	if hm == 1 {
		o = d
		p = c
		q = aA
		r = l
		s = Y
		t = O
		u = z
		v = f
		w = 4
		goto a
	}
	cQ = cP
	goto T
bL:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 32
	gG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(B)))
	gI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gN = *(*int32)(unsafe.Add(a, uint32(B)+28))
	gO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = gH
	by = gO
	aG = gI
	bz = gJ
	bA = gK
	bB = gL
	bC = gM
	bD = gN
	goto bM
b:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = aM
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = aL
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 32
	cP = 0
	goto p
bN:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	ab = gV
	goto bO
bP:
	m.StepsLeft = b - 1
	gX = Fn9066(m, aa)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		aJ = bB
		aK = bC
		aL = bD
		aM = 0
		goto b
	}
	bE = gX
	goto bQ
bR:
	cL = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	m.StepsLeft = b - 1
	g0 = Fn10137(m)
	a = m.M
	b = m.StepsLeft
	ac = cL
	P = g0
	ad = base.B2i32(cL < 0)
	goto bS
bT:
	if ad != 0 {
		bF = ac
		goto o
	}
	if P&-3 == 0 {
		bF = ac
		goto o
	}
	m.StepsLeft = b - 1
	g2 = Fn10216(m)
	a = m.M
	b = m.StepsLeft
	if g2&8 != 0 {
		goto b2
	}
	cM = ac
b3:
	aH = cM
	goto bU
b2:
	cM = 0
	goto b3
bV:
	m.StepsLeft = b - 1
	g4 = Fn10225(m, aH)
	a = m.M
	b = m.StepsLeft
	cN = 1
	g5 = m.G1
	if g5 == cN {
		aJ = aH
		aK = P
		aL = ad
		aM = cN
		goto b
	}
	aI = g4
	goto bW
bX:
	m.StepsLeft = b - 1
	g7 = Fn5930(m, P, aG, aI)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		aJ = aI
		aK = P
		aL = ad
		aM = 2
		goto b
	}
	goto bY
bZ:
	bG = 0
	m.StepsLeft = b - 1
	ha = Fn7028(m, aa, by, aG, bz, bG, bA, bG, bG, 28471632, 2)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		aJ = bF
		aK = P
		aL = ad
		aM = 3
		goto b
	}
	cO = ha
	goto b0
b1:
	cP = cO
	goto p
U:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cS
	aO = e + 4
	ho = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ho == cS {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aO)))
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = cT
	if bH == cT {
		goto q
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	cU = bH + 4
	hq = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int64)(unsafe.Add(a, uint32(cU))) = 0
	m.StepsLeft = b - 1
	Fn5740(m, hq, hp)
	a = m.M
	b = m.StepsLeft
q:
	bI = aO
	goto V
W:
	m.StepsLeft = b - 1
	Fn10989(m, A, ae, 0, c)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		o = d
		p = c
		q = bI
		r = l
		s = ae
		t = aN
		u = z
		v = f
		w = 5
		goto a
	}
	goto X
Y:
	hu = *(*int32)(unsafe.Add(a, uint32(A+8)))
	aP = hu
	J = c + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	hw = Fn10990(m, A, aP, 0)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		o = d
		p = c
		q = aP
		r = J
		s = ae
		t = aN
		u = z
		v = f
		w = 6
		goto a
	}
	D = hw
	goto ab
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(D+4)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	aQ = base.B2i32(bJ == 0)
	af = bJ
	goto ad
ae:
	if aQ != 0 {
		bM = aQ
		goto g
	}
	bK = af & 3
	if bK != 0 {
		bM = bK
		goto g
	}
	bL = bK
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5546(m, d, af)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		o = d
		p = c
		q = bL
		r = J
		s = af
		t = D
		u = z
		v = f
		w = 7
		goto a
	}
	goto ah
ai:
	cV = 8
	cW = c + cV
	cX = *(*int32)(unsafe.Add(a, uint32(D+cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(cX+4)))
	ag = base.B2i32(cY == 0)
	bN = cW
	ah = cY
	goto aj
ak:
	if ag != 0 {
		goto c
	}
	if ah&3 != 0 {
		goto c
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn5546(m, d, ah)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		o = d
		p = ag
		q = bN
		r = J
		s = ah
		t = D
		u = z
		v = f
		w = 8
		goto a
	}
	goto c
an:
	cZ = A + 8
	hH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	hI = *(*int32)(unsafe.Add(a, uint32(A+16)))
	c0 = *(*int32)(unsafe.Add(a, uint32(A+20)))
	aR = base.B2i32(hI&(c0^-1) == 0)
	aS = cZ
	bO = c0
	aT = hH
	goto ao
ap:
	if aR != 0 {
		c1 = aR
		goto at
	}
	hK = *(*int32)(unsafe.Add(a, uint32(A+28)))
	aU = hK
	goto aq
ar:
	m.StepsLeft = b - 1
	hM = Fn9968(m, aU, 0)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		o = aU
		p = ag
		q = aS
		r = J
		s = bO
		t = D
		u = aT
		v = f
		w = 9
		goto a
	}
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + 28
	hP = *(*int32)(unsafe.Add(a, uint32(D+12)))
	c2 = hP
	goto av
ax:
	m.G0 = e + 48
	m.StepsLeft = b
	return bP
az:
	dh = 0
	hS = m.G1
	if hS == 2 {
		goto b4
	}
	bR = 4
	dj = dh
b5:
	hZ = m.G1
	if hZ == 2 {
		goto b6
	}
	dk = dh
b7:
	h6 = m.G1
	if h6 == 0 {
		goto b8
	}
	bS = bR
	bT = dj
b9:
	h9 = m.G1
	dl = 0
	if base.B2i32(h9 == dl)|base.B2i32(dk == dl) != 0 {
		goto ca
	}
cb:
	ib = m.G1
	if ib == 0 {
		goto cc
	}
cd:
	im = m.G1
	if im == 1 {
		o = da
		p = db
		q = bQ
		r = dc
		s = dd
		t = de
		u = df
		v = dg
		w = 10
		goto a
	}
	goto aA
b4:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 8
	hW = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(hW)))
	hX = *(*int32)(unsafe.Add(a, uint32(di)))
	hY = *(*int32)(unsafe.Add(a, uint32(di)+4))
	bR = hX
	dj = hY
	goto b5
ce:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bS
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = bT
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 8
	goto cd
b6:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	dk = h5
	goto b7
b8:
	h7 = m.G0
	aV = h7 - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV))) = bR
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bQ
	h8 = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = h8
	bT = aV
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn4979(m, bS, 25349411, bT)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		goto ce
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11976(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, n, o, p, q, c, k, r, s, d, h, e, f, t, g, i int32
	var l int32
	_ = t
	j = l0 + 380
	n = *(*int32)(unsafe.Add(a, uint32(l0+212)))
	if n == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+200)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	c = p - q
	k = 0
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+388)))
	d = k
	h = r - 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(uint32(h-d)>>1) + d
	f = *(*int32)(unsafe.Add(a, uint32(s+e<<2)))
	if f == c {
		l = e
		goto c
	}
	t = base.B2i32(uint32(f) < uint32(c))
	if uint32(f) < uint32(c) {
		goto d
	}
	g = d
e:
	if uint32(f) < uint32(c) {
		goto f
	}
	i = e - 1
g:
	if uint32(g) <= uint32(i) {
		d = g
		h = i
		goto b
	}
	l = g - 1
c:
	m.StepsLeft = b
	return k + l
a:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b
	return o - 1
d:
	g = e + 1
	goto e
f:
	i = h
	goto g
}
func Fn12000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bj, bk, bl, bm, bn, f, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, c, F, R, S, aA, aB, aC, aD, am, an, ao, bz, bA, bB int32
	var bC, bD, bE, bF, h, bG, bH, T, aE, bI, bJ, bK, aF, ap, aG, aH int32
	var d, n, aq, o, bL, aI, bM, bN, aJ, bO, bP, aK, i, U, p, C int32
	var j, k, bQ, aL, bR, bS, bT, V, l, bU, aM, aN, ar, bV, bW, bX int32
	var bY, W, bZ, b0, aO, b1, X, Y, Z, aa, ab, b2, b3, aP, aQ, aR int32
	var J, K, b4, b5, b6, ac, ad, G, b7, b8, b9, ca, L, ae, N, cb int32
	var cc, cd, af, ce, cf, cg, as, ch, at, au, D, av, ag, ah, ai, ci int32
	var aS, aT, O, P, aj, cj, aU, aV, ak, ck, cl, cm, aw, cn, al, E int32
	var co, e, aW, aX, Q, ax, aY, cp, aZ, cq, a0, cr, a1, a2, cs, a3 int32
	var ay, a4, ct, a5, cu, a6, cv, a7, a8, cw, a9, ba, cx, bb, bc, bd int32
	var cy, be, cz, cA, cB, cC, cD, cE, cF, bf, cG, cH, cI, cJ, cK, cL int32
	var cM, bg, cN, cO, H, az, cP, bh, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var bi, cY, cZ, c0, c1, c2, c3, c4, I, c5, q, r, s, t, u, v int32
	var w, x, y, z, A, c6, c7, c8, c9, da, db, g, dc, dd, de int32
	var df, dg, dh int64
	var di float64
	_ = cQ
	B = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	c = l0
	F = l1
	R = l2
	S = l3
	aA = B
	aB = B
	aC = B
	aD = B
	am = B
	an = B
	ao = B
g:
	bz = m.G1
	if bz == 2 {
		goto h
	}
	h = B
i:
	bG = m.G1
	if bG == 0 {
		goto j
	}
	d = aA
	n = aB
	aq = aC
	o = aD
k:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(h == aI) != 0 {
		goto l
	}
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	i = R
	U = S
	p = aq
	C = am
	j = an
	k = ao
o:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	V = F
	l = U
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	ar = V
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	W = ar
y:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
	X = W
	Y = n
	Z = p
	aa = o
	ab = C
A:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	aP = X
	aQ = Y
	aR = Z
	J = aa
	K = ab
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	ac = aP
	ad = aQ
	G = aR
F:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	b9 = m.G1
	if b9 == 0 {
		goto I
	}
	L = ac
	ae = i
	N = ad
J:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 5) != 0 {
		goto K
	}
	af = ae
L:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 6) != 0 {
		goto M
	}
	as = l
N:
	ch = m.G1
	if ch == 0 {
		I = as
		goto b
	}
	at = L
	au = af
	D = as
	av = N
	ag = G
	ah = J
	ai = K
c:
	ci = m.G1
	if ci == 0 {
		goto O
	}
	O = at
	P = au
	aj = av
P:
	cj = m.G1
	if cj == 0 {
		goto Q
	}
	ak = O
R:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 7) != 0 {
		goto S
	}
	aw = D
T:
	cn = m.G1
	if cn == 0 {
		I = aw
		goto b
	}
	al = ak
	E = aw
d:
	co = m.G1
	if co == 0 {
		goto U
	}
	bb = c
	bc = al
	bd = P
V:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 8) != 0 {
		goto W
	}
X:
	c4 = m.G1
	if c4 == 0 {
		goto Y
	}
	I = E
b:
	c5 = m.G1
	if c5 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 44
	bn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	br = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+40))
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bo
	F = by
	R = bp
	S = bq
	aA = br
	aB = bs
	aC = bt
	aD = bu
	am = bv
	an = bw
	ao = bx
	goto g
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = A
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = z
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 44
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
	h = bF
	goto i
j:
	bH = m.G0
	T = bH + -64
	m.G0 = T
	aE = 0
	if F != 48 {
		ap = aE
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+316)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c+320)))
	bK = *(*int32)(unsafe.Add(a, uint32(bI+bJ<<3)))
	if bK != 11 {
		ap = aE
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+184)))
	ap = base.B2i32(aF == 54) | base.B2i32(aF == 116)
e:
	aG = *(*int32)(unsafe.Add(a, uint32(c+204)))
	*(*int32)(unsafe.Add(a, uint32(T)+56)) = aG
	aH = c + 196
	df = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(T)+48)) = df
	d = T
	n = ap
	aq = aG
	o = aH
	goto k
l:
	m.StepsLeft = b - 1
	Fn11874(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		q = c
		r = F
		s = R
		t = S
		u = n
		v = aq
		w = o
		x = am
		y = an
		z = ao
		A = 0
		goto a
	}
	goto m
n:
	aJ = c + 184
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO*12)+uint32(_consts[82])))
	aK = S + 1
	i = R & 4
	U = aK & 65535
	p = aJ
	C = d + 32
	j = bP
	k = aK
	goto o
p:
	m.StepsLeft = b - 1
	Fn11914(m, C, c, j, i, 282, U)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bR = m.G1
	if bR == aL {
		q = c
		r = F
		s = i
		t = U
		u = n
		v = p
		w = o
		x = C
		y = j
		z = k
		A = aL
		goto a
	}
	goto q
r:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	V = base.B2i32(F == 52)
	l = bT
	goto s
t:
	if V != 0 {
		at = V
		au = i
		D = l
		av = n
		ag = p
		ah = o
		ai = C
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = base.B2i32(aM != 151)
	if aM != 151 {
		at = aN
		au = i
		D = l
		av = n
		ag = p
		ah = o
		ai = C
		goto c
	}
	ar = aN
	goto u
v:
	m.StepsLeft = b - 1
	Fn11874(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		q = c
		r = ar
		s = i
		t = l
		u = n
		v = p
		w = o
		x = C
		y = j
		z = k
		A = 2
		goto a
	}
	goto w
x:
	bY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bY
	dg = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dg
	W = base.B2i32(n == 0)
	goto y
z:
	if W != 0 {
		aP = W
		aQ = n
		aR = p
		J = o
		K = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 14
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25231744
	b0 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	dh = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dh
	aO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	X = aO - b0
	Y = b1 - aO
	Z = c + 4
	aa = c + 276
	ab = d + 8
	goto A
B:
	m.StepsLeft = b - 1
	Fn11575(m, Z, aa, X, Y, 289, ab)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		q = c
		r = X
		s = i
		t = l
		u = Y
		v = Z
		w = aa
		x = ab
		y = j
		z = k
		A = 3
		goto a
	}
	goto C
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5*12)+uint32(_consts[82])))
	ac = d + 16
	ad = b6
	G = k & 65535
	goto F
G:
	m.StepsLeft = b - 1
	Fn11914(m, ac, c, ad, i, 90, G)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		q = c
		r = ac
		s = i
		t = l
		u = ad
		v = G
		w = J
		x = K
		y = j
		z = k
		A = 4
		goto a
	}
	goto H
I:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = d + 48
	ae = d + 32
	N = ca
	goto J
K:
	m.StepsLeft = b - 1
	cc = Fn12024(m, c, l, ae, N, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		q = c
		r = L
		s = ae
		t = l
		u = N
		v = G
		w = J
		x = K
		y = j
		z = k
		A = 5
		goto a
	}
	af = cc
	goto L
M:
	m.StepsLeft = b - 1
	cf = Fn12068(m, c, L, af, 25327809, 2)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		q = c
		r = L
		s = af
		t = l
		u = N
		v = G
		w = J
		x = K
		y = j
		z = k
		A = 6
		goto a
	}
	as = cf
	goto N
O:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	aT = aS - 55
	O = aS
	P = aT
	aj = base.B2i32(28 < uint32(aT))
	goto P
Q:
	aU = 1
	if aU<<(uint(P)%32)&268451841 != 0 {
		goto aa
	}
	aV = aU
ab:
	if aV == 0 {
		al = O
		E = D
		goto d
	}
	if O == 124 {
		al = O
		E = D
		goto d
	}
	ak = d + 48
	goto R
aa:
	aV = aj
	goto ab
S:
	m.StepsLeft = b - 1
	cl = Fn12068(m, c, ak, D, 25327809, 2)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		q = c
		r = ak
		s = P
		t = D
		u = aj
		v = ag
		w = ah
		x = ai
		y = j
		z = k
		A = 7
		goto a
	}
	aw = cl
	goto T
U:
	e = E
	aW = al
	aX = P
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = aW & 65535
	if Q != 69 {
		goto ad
	}
	a6 = e + 8
	cv = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cv - a7
	a8 = e + 12
	cw = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cw + a7
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	e = ba
	aW = cx
	aX = a9
	goto ac
ae:
	bb = e
	bc = Q
	bd = aX
	goto V
ad:
	if Q != 55 {
		goto af
	}
	a0 = e + 8
	cr = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cr - a1
	a2 = e + 12
	cs = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = cs + a1
	a3 = e + 16
	di = *(*float64)(unsafe.Add(a, uint32(a3)))
	*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_neg(di)
	I = E
	goto b
ag:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(e+20))) = uint8(ay)
	a4 = e + 8
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ct - ay
	a5 = e + 12
	cu = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cu + ay
	I = E
	goto b
af:
	if Q == 124 {
		goto ag
	}
	if Q != 83 {
		goto ae
	}
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(e+20))) = uint8(ax)
	aY = e + 8
	cp = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cp - ax
	aZ = e + 12
	cq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cq + ax
	I = E
	goto b
W:
	be = 0
	cz = m.G1
	if cz == 2 {
		goto ah
	}
	bf = be
ai:
	cG = m.G1
	if cG == 2 {
		goto aj
	}
	bg = be
ak:
	cN = m.G1
	if cN == 0 {
		goto al
	}
	az = bf
am:
	cP = m.G1
	bh = 0
	if base.B2i32(cP == bh)|base.B2i32(bg == bh) != 0 {
		goto an
	}
ao:
	cS = m.G1
	if cS == 0 {
		goto ap
	}
aq:
	c3 = m.G1
	if c3 == 1 {
		q = bb
		r = bc
		s = bd
		t = E
		u = aj
		v = ag
		w = ah
		x = ai
		y = j
		z = k
		A = 8
		goto a
	}
	goto X
ah:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	bf = cF
	goto ai
ar:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bi = 4
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + bi
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = az
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + bi
	goto aq
aj:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	bg = cM
	goto ak
al:
	cO = m.G0
	H = cO - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 18425
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 25297743
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 25298506
	*(*int32)(unsafe.Add(a, uint32(H))) = 25372750
	az = H
	goto am
an:
	m.StepsLeft = b - 1
	cQ = Fn12569(m, 28474384, 25401602, az)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ar
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.G0 = d - -64
	m.StepsLeft = b
	return I
}
func Fn12139(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, fj, fk, fl, fm, fn, h, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, d, dR, dS, dT, dU, dV, aC, dW, ak, al, I, fz, fA, fB int32
	var fC, fD, fE, fF, k, fG, fH, am, dX, dY, fI, aD, aE, c, aF, aG int32
	var an, fJ, dZ, fK, fL, aH, fM, fN, aI, fO, bT, fP, fQ, J, bU, bV int32
	var bW, bX, aJ, bY, d0, bZ, b0, fR, aa, b1, d1, fS, fT, aK, ao, d2 int32
	var d3, o, fU, ap, b2, aL, b3, d4, b4, b5, fV, p, b6, d5, aM, fW int32
	var b7, d6, fX, b8, aN, d7, d8, b9, ca, fY, fZ, f0, K, cb, cc, cd int32
	var ce, aO, cf, d9, cg, ch, f1, ab, ci, ea, f2, f3, aP, aq, eb, ec int32
	var L, f4, aQ, cj, aR, ck, ed, cl, cm, f5, N, cn, f6, f7, co, aS int32
	var ee, ef, eg, eh, ei, ej, aT, cp, ac, q, ar, cq, f8, ek, aU, aV int32
	var aW, aX, f9, el, ga, gb, cr, cs, ct, aY, gc, em, gd, aZ, a0, cu int32
	var ge, gf, gg, e, l, cv, a1, O, a2, P, gh, gi, en, a3, r, Q int32
	var gj, eo, gk, ep, eq, a4, a5, a6, n, gl, gm, gn, as, gp, gq, a7 int32
	var gr, cw, gs, gt, R, cx, cy, cz, cA, a8, cB, er, cC, cD, gu, ad int32
	var cE, es, gv, gw, a9, at, et, eu, s, gx, au, cF, ba, cG, ev, cH int32
	var cI, gy, t, cJ, ew, bb, gz, cK, ex, gA, cL, bc, ey, ez, cM, cN int32
	var gB, gC, gD, S, cO, cP, cQ, cR, bd, cS, eA, cT, cU, gE, ae, cV int32
	var eB, gF, gG, be, av, eC, eD, T, gH, bf, cW, bg, cX, eE, cY, cZ int32
	var gI, U, c0, gJ, gK, c1, bh, eF, eG, eH, eI, eJ, eK, u, bi, bj int32
	var c2, aw, gL, eL, bk, bl, bm, bn, gM, gN, gO, c3, eM, bo, bp, gP int32
	var gQ, gR, bq, br, gS, gT, gU, bs, c4, af, ax, bt, bu, gV, eN, bv int32
	var gW, c5, ay, c6, c7, c8, c9, da, db, gX, eO, eP, eQ, eR, f, bw int32
	var ag, dc, bx, dd, by, bz, gY, de, gZ, g0, eS, df, eT, dg, bA, g1 int32
	var dh, g2, g3, V, di, dj, dk, dl, bB, dm, eU, dn, do, g4, ah, dp int32
	var eV, g5, g6, bC, az, eW, eX, v, g7, aA, dq, bD, dr, eY, ds, dt int32
	var g8, w, du, eZ, bE, g9, dv, e0, ha, dw, bF, e1, e2, dx, dy, hb int32
	var hc, hd, W, dz, dA, dB, dC, bG, dD, e3, dE, dF, he, ai, dG, e4 int32
	var hf, hg, bH, aB, e5, e6, X, hh, bI, dH, bJ, dI, e7, dJ, dK, hi int32
	var Y, dL, hj, hk, dM, bK, e8, e9, fa, fb, fc, fd, Z, dN, aj, bL int32
	var bM, bN, hl, fe, bO, bP, bQ, hm, hn, ho, dO, dP, bR, hp, hq, hr int32
	var bS, dQ, hs, ht, hu, ff, fg, fh, hv, fi, i, hw, x, y, z, A int32
	var B, C, D, E, F, G, H, hx, hy, hz, hA, hB, hC, j, hD, hE int32
	var hF int32
	var hG, hH, hI int64
	_, _, _, _, _, _, _, _, _, _, _, _ = fR, fV, f1, f5, gu, gy, gE, gI, g4, g8, he, hi
	g = 0
	fj = m.G1
	if fj == 2 {
		goto z
	}
	d = l0
	dR = g
	dS = g
	dT = g
	dU = g
	dV = g
	aC = g
	dW = g
	ak = g
	al = g
	I = g
A:
	fz = m.G1
	if fz == 2 {
		goto B
	}
	k = g
C:
	fG = m.G1
	if fG == 0 {
		goto D
	}
	aD = dR
	aE = dS
	c = dT
	aF = dU
	aG = dV
	an = dW
E:
	fJ = m.G1
	dZ = 0
	if base.B2i32(fJ == dZ)|base.B2i32(k == dZ) != 0 {
		goto F
	}
	aH = aF
G:
	fM = m.G1
	if fM == 0 {
		goto H
	}
	aI = aD
I:
	fO = m.G1
	if fO == 0 {
		goto J
	}
	aT = aI
	cp = aE
	ac = aH
	q = aG
	ar = aC
	cq = an
K:
	f8 = m.G1
	if f8 == 0 {
		goto L
	}
	aU = d
	aV = aT
	aW = cp
	aX = cq
M:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(k == 1) != 0 {
		goto N
	}
O:
	gb = m.G1
	if gb == 0 {
		i = ac
		goto a
	}
	cr = aU
	cs = aV
	ct = aW
	aY = aX
P:
	gc = m.G1
	if gc == 0 {
		goto Q
	}
	aZ = cr
	a0 = cs
	cu = ct
R:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(k == 2) != 0 {
		goto S
	}
T:
	gg = m.G1
	if gg == 0 {
		i = ac
		goto a
	}
	e = aZ
	l = a0
	cv = cu
	a1 = ac
	O = q
	a2 = ar
	P = aY
U:
	gh = m.G1
	if gh == 0 {
		goto V
	}
	a3 = cv
	r = ak
	Q = al
W:
	gj = m.G1
	if gj == 0 {
		goto X
	}
	a4 = a3
	a5 = a1
	a6 = a2
	n = I
Y:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(k == 3) != 0 {
		goto Z
	}
	as = a6
aa:
	gp = m.G1
	if gp == 0 {
		goto ab
	}
	a7 = a4
ac:
	gr = m.G1
	if gr == 0 {
		goto ad
	}
	u = l
	bi = a7
	bj = a5
	c2 = O
	aw = P
ae:
	gL = m.G1
	if gL == 0 {
		goto af
	}
	bk = e
	bl = bi
	bm = bj
	bn = c2
ag:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(k == 4) != 0 {
		goto ah
	}
ai:
	gO = m.G1
	if gO == 0 {
		goto aj
	}
	c3 = bk
	eM = bl
	bo = bm
	bp = bn
ak:
	gP = m.G1
	if gP == 0 {
		goto al
	}
	bq = c3
	br = eM
am:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(k == 5) != 0 {
		goto an
	}
ao:
	gU = m.G1
	if gU == 0 {
		goto ap
	}
	bs = bq
	c4 = u
	af = br
	ax = bo
	bt = bp
	bu = aw
aq:
	gV = m.G1
	if gV == 0 {
		goto ar
	}
	c5 = bs
	ay = c4
	c6 = af
	c7 = ax
	c8 = bt
	c9 = as
	da = bu
	db = n
c:
	gX = m.G1
	if gX == 0 {
		goto as
	}
	eP = ay
	eQ = c6
	eR = c7
at:
	f = c5
	bw = eP
	ag = eQ
	dc = eR
	bx = c8
	dd = c9
	by = da
	bz = db
d:
	gY = m.G1
	if gY == 0 {
		goto au
	}
	df = bw
	eT = ag
	dg = dc
	bA = bx
av:
	g1 = m.G1
	if g1 == 0 {
		goto aw
	}
	Z = df
	dN = eT
	aj = dg
	bL = bA
	bM = dd
	bN = by
ax:
	hl = m.G1
	if hl == 0 {
		goto ay
	}
	bO = f
	bP = dN
	bQ = bL
az:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(k == 6) != 0 {
		goto aA
	}
aB:
	ho = m.G1
	if ho == 0 {
		i = aj
		goto a
	}
	dO = bO
	dP = bP
	bR = bQ
aC:
	hp = m.G1
	if hp == 0 {
		goto aD
	}
	bS = dO
	dQ = dP
aE:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(k == 7) != 0 {
		goto aF
	}
aG:
	hu = m.G1
	if hu == 0 {
		i = aj
		goto a
	}
	ff = bS
	fg = aj
	fh = bR
aH:
	hv = m.G1
	if hv == 0 {
		goto aI
	}
	fi = fg
aJ:
	i = fi
a:
	hw = m.G1
	if hw == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 44
	fn = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	fp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(h)+32))
	fw = *(*int32)(unsafe.Add(a, uint32(h)+36))
	fx = *(*int32)(unsafe.Add(a, uint32(h)+40))
	fy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = fo
	dR = fy
	dS = fp
	dT = fq
	dU = fs
	dV = fr
	aC = ft
	dW = fu
	ak = fv
	al = fw
	I = fx
	goto A
b:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = H
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = G
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 44
	m.StepsLeft = b
	return 0
B:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	k = fF
	goto C
D:
	fH = m.G0
	am = fH - 48
	m.G0 = am
	dX = d + 12
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(am)+36)) = dY
	fI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aD = am + 36
	aE = dX
	c = am
	aF = am + 32
	aG = fI
	an = dY - 1
	goto E
F:
	m.StepsLeft = b - 1
	fK = Fn12144(m, d, aD, aF)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		x = d
		y = aD
		z = aE
		A = aF
		B = aG
		C = aC
		D = an
		E = ak
		F = al
		G = I
		H = 0
		goto b
	}
	aH = fK
	goto G
H:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = fN
	goto I
J:
	if aH != 0 {
		e = d
		l = aI
		cv = aE
		a1 = aH
		O = aG
		a2 = aC
		P = an
		goto U
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bT == 0 {
		goto aL
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	J = an - fQ
	bU = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if bU == 0 {
		o = J
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	if bX == bW {
		aK = bW
		ao = J
		goto f
	}
	aJ = bW
	bY = bX
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = 1
	bZ = int32(uint32(bY-aJ)>>(uint(d0)%32)) + aJ
	b0 = *(*int32)(unsafe.Add(a, uint32(bV+bZ<<3)))
	fR = base.B2i32(uint32(J) < uint32(b0))
	if uint32(J) < uint32(b0) {
		goto aN
	}
	aa = bZ + d0
aO:
	if uint32(J) < uint32(b0) {
		goto aP
	}
	b1 = bY
aQ:
	if uint32(aa) < uint32(b1) {
		aJ = aa
		bY = b1
		goto aM
	}
	if aa == 0 {
		goto aR
	}
	d1 = bV + aa<<3
	fS = *(*int32)(unsafe.Add(a, uint32(d1-8)))
	fT = *(*int32)(unsafe.Add(a, uint32(d1-4)))
	aK = aa
	ao = J - fS + fT
f:
	if uint32(bX) <= uint32(aK) {
		o = ao
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bV+aK<<3+4)))
	if uint32(ao) < uint32(d2) {
		goto aS
	}
	d3 = d2
aT:
	o = d3
e:
	fU = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ap = *(*int32)(unsafe.Add(a, uint32(bT)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	if b2 == 0 {
		goto g
	}
	aL = 0
	b3 = b2
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 1
	b4 = int32(uint32(b3-aL)>>(uint(d4)%32)) + aL
	b5 = *(*int32)(unsafe.Add(a, uint32(ap+b4<<3)))
	fV = base.B2i32(uint32(o) < uint32(b5))
	if uint32(o) < uint32(b5) {
		goto aV
	}
	p = b4 + d4
aW:
	if uint32(o) < uint32(b5) {
		goto aX
	}
	b6 = b3
aY:
	if uint32(p) < uint32(b6) {
		aL = p
		b3 = b6
		goto aU
	}
	if p == 0 {
		aM = p
		goto aZ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ap+p<<3-8)))
	if d5 != o {
		b7 = p
		d6 = d5
		goto a0
	}
	aM = p - 1
aZ:
	if aM == 0 {
		goto g
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ap+aM<<3-8)))
	b7 = aM
	d6 = fW
a0:
	fX = *(*int32)(unsafe.Add(a, uint32(ap+b7<<3-4)))
	b8 = b7
	aN = fX + (o - d6)
a1:
	if uint32(b2) <= uint32(b8) {
		b9 = aN
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ap+b8<<3+4)))
	if uint32(aN) < uint32(d7) {
		goto a2
	}
	d8 = d7
a3:
	b9 = d8
h:
	ca = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ca == 0 {
		goto a4
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	K = aI - f0
	cb = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if cb == 0 {
		L = K
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = 0
	ce = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	if ce == cd {
		aP = cd
		aq = K
		goto j
	}
	aO = cd
	cf = ce
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = 1
	cg = int32(uint32(cf-aO)>>(uint(d9)%32)) + aO
	ch = *(*int32)(unsafe.Add(a, uint32(cc+cg<<3)))
	f1 = base.B2i32(uint32(K) < uint32(ch))
	if uint32(K) < uint32(ch) {
		goto a6
	}
	ab = cg + d9
a7:
	if uint32(K) < uint32(ch) {
		goto a8
	}
	ci = cf
a9:
	if uint32(ab) < uint32(ci) {
		aO = ab
		cf = ci
		goto a5
	}
	if ab == 0 {
		goto ba
	}
	ea = cc + ab<<3
	f2 = *(*int32)(unsafe.Add(a, uint32(ea-8)))
	f3 = *(*int32)(unsafe.Add(a, uint32(ea-4)))
	aP = ab
	aq = K - f2 + f3
j:
	if uint32(ce) <= uint32(aP) {
		L = aq
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cc+aP<<3+4)))
	if uint32(aq) < uint32(eb) {
		goto bb
	}
	ec = eb
bc:
	L = ec
i:
	f4 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	cj = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	if cj == 0 {
		goto k
	}
	aR = 0
	ck = cj
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = 1
	cl = int32(uint32(ck-aR)>>(uint(ed)%32)) + aR
	cm = *(*int32)(unsafe.Add(a, uint32(aQ+cl<<3)))
	f5 = base.B2i32(uint32(L) < uint32(cm))
	if uint32(L) < uint32(cm) {
		goto be
	}
	N = cl + ed
bf:
	if uint32(L) < uint32(cm) {
		goto bg
	}
	cn = ck
bh:
	if uint32(N) < uint32(cn) {
		aR = N
		ck = cn
		goto bd
	}
	if N == 0 {
		goto k
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aQ+N<<3-8)))
	f7 = *(*int32)(unsafe.Add(a, uint32(aQ+N<<3-4)))
	co = N
	aS = f7 + (L - f6)
bi:
	if uint32(cj) <= uint32(co) {
		eg = aS
		goto bj
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aQ+co<<3+4)))
	if uint32(aS) < uint32(ee) {
		goto bk
	}
	ef = ee
bl:
	eg = ef
bj:
	eh = eg
bm:
	ei = d + 62
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	aT = eh
	cp = ej
	ac = 0
	q = b9
	ar = base.B2i32(ej != 8)
	cq = ei
	goto K
aL:
	fP = *(*int32)(unsafe.Add(a, uint32(d+32)))
	b9 = fP
	goto h
aN:
	aa = aJ
	goto aO
aP:
	b1 = bZ
	goto aQ
aR:
	aK = 0
	ao = J
	goto f
aS:
	d3 = ao
	goto aT
g:
	b8 = 0
	aN = o + fU
	goto a1
aV:
	p = aL
	goto aW
aX:
	b6 = b4
	goto aY
a2:
	d8 = aN
	goto a3
a4:
	fY = *(*int32)(unsafe.Add(a, uint32(d+32)))
	fZ = *(*int32)(unsafe.Add(a, uint32(d+36)))
	eh = fZ + fY
	goto bm
a6:
	ab = aO
	goto a7
a8:
	ci = cg
	goto a9
ba:
	aP = 0
	aq = K
	goto j
bb:
	ec = aq
	goto bc
k:
	co = 0
	aS = L + f4
	goto bi
be:
	N = aR
	goto bf
bg:
	cn = cl
	goto bh
bk:
	ef = aS
	goto bl
L:
	if ar != 0 {
		cr = d
		cs = aT
		ct = cp
		aY = cq
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 31
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25273224
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	hG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hG
	aU = ek + 276
	aV = aT - q
	aW = ek + 4
	aX = c + 16
	goto M
N:
	m.StepsLeft = b - 1
	Fn11575(m, aW, aU, q, aV, 253, aX)
	a = m.M
	b = m.StepsLeft
	el = 1
	ga = m.G1
	if ga == el {
		x = aU
		y = aV
		z = aW
		A = ac
		B = q
		C = ar
		D = aX
		E = ak
		F = al
		G = I
		H = el
		goto b
	}
	goto O
Q:
	em = ct + 1
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(em)
	gd = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	aZ = gd
	a0 = cs - q
	cu = em
	goto R
S:
	m.StepsLeft = b - 1
	Fn12115(m, aZ, q, a0, 25273224, 31)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		x = aZ
		y = a0
		z = cu
		A = ac
		B = q
		C = ar
		D = aY
		E = ak
		F = al
		G = I
		H = 2
		goto b
	}
	goto T
V:
	gi = *(*int32)(unsafe.Add(a, uint32(cv)))
	en = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = en
	a3 = base.B2i32(uint32(O) <= uint32(l))
	r = gi
	Q = en
	goto W
X:
	if a3 != 0 {
		c5 = e
		ay = l
		c6 = a3
		c7 = a1
		c8 = O
		c9 = a2
		da = P
		db = I
		goto c
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	gk = base.B2i32(eo != 44)
	if eo != 44 {
		c5 = e
		ay = l
		c6 = gk
		c7 = a1
		c8 = O
		c9 = a2
		da = P
		db = I
		goto c
	}
	ep = 1
	eq = l + ep
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eq
	a4 = c + 36
	a5 = ep
	a6 = c + 28
	n = eq
	goto Y
Z:
	m.StepsLeft = b - 1
	gm = Fn12144(m, e, a4, a6)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		x = e
		y = l
		z = a4
		A = a5
		B = O
		C = a6
		D = P
		E = r
		F = Q
		G = n
		H = 3
		goto b
	}
	as = gm
	goto aa
ab:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a7 = gq
	goto ac
ad:
	if as != 0 {
		bs = e
		c4 = l
		af = a7
		ax = a5
		bt = O
		bu = P
		goto aq
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if cw == 0 {
		goto bn
	}
	gt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	R = P - gt
	cx = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if cx == 0 {
		s = R
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	if cA == cz {
		a9 = cz
		at = R
		goto m
	}
	a8 = cz
	cB = cA
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = 1
	cC = int32(uint32(cB-a8)>>(uint(er)%32)) + a8
	cD = *(*int32)(unsafe.Add(a, uint32(cy+cC<<3)))
	gu = base.B2i32(uint32(R) < uint32(cD))
	if uint32(R) < uint32(cD) {
		goto bp
	}
	ad = cC + er
bq:
	if uint32(R) < uint32(cD) {
		goto br
	}
	cE = cB
bs:
	if uint32(ad) < uint32(cE) {
		a8 = ad
		cB = cE
		goto bo
	}
	if ad == 0 {
		goto bt
	}
	es = cy + ad<<3
	gv = *(*int32)(unsafe.Add(a, uint32(es-8)))
	gw = *(*int32)(unsafe.Add(a, uint32(es-4)))
	a9 = ad
	at = R - gv + gw
m:
	if uint32(cA) <= uint32(a9) {
		s = at
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(cy+a9<<3+4)))
	if uint32(at) < uint32(et) {
		goto bu
	}
	eu = et
bv:
	s = eu
l:
	gx = *(*int32)(unsafe.Add(a, uint32(e+28)))
	au = *(*int32)(unsafe.Add(a, uint32(cw)))
	cF = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	if cF == 0 {
		goto n
	}
	ba = 0
	cG = cF
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = 1
	cH = int32(uint32(cG-ba)>>(uint(ev)%32)) + ba
	cI = *(*int32)(unsafe.Add(a, uint32(au+cH<<3)))
	gy = base.B2i32(uint32(s) < uint32(cI))
	if uint32(s) < uint32(cI) {
		goto bx
	}
	t = cH + ev
by:
	if uint32(s) < uint32(cI) {
		goto bz
	}
	cJ = cG
bA:
	if uint32(t) < uint32(cJ) {
		ba = t
		cG = cJ
		goto bw
	}
	if t == 0 {
		bb = t
		goto bB
	}
	ew = *(*int32)(unsafe.Add(a, uint32(au+t<<3-8)))
	if ew != s {
		cK = t
		ex = ew
		goto bC
	}
	bb = t - 1
bB:
	if bb == 0 {
		goto n
	}
	gz = *(*int32)(unsafe.Add(a, uint32(au+bb<<3-8)))
	cK = bb
	ex = gz
bC:
	gA = *(*int32)(unsafe.Add(a, uint32(au+cK<<3-4)))
	cL = cK
	bc = gA + (s - ex)
bD:
	if uint32(cF) <= uint32(cL) {
		cM = bc
		goto o
	}
	ey = *(*int32)(unsafe.Add(a, uint32(au+cL<<3+4)))
	if uint32(bc) < uint32(ey) {
		goto bE
	}
	ez = ey
bF:
	cM = ez
o:
	cN = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if cN == 0 {
		goto bG
	}
	gD = *(*int32)(unsafe.Add(a, uint32(e+8)))
	S = a7 - gD
	cO = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if cO == 0 {
		T = S
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	if cR == cQ {
		be = cQ
		av = S
		goto q
	}
	bd = cQ
	cS = cR
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = 1
	cT = int32(uint32(cS-bd)>>(uint(eA)%32)) + bd
	cU = *(*int32)(unsafe.Add(a, uint32(cP+cT<<3)))
	gE = base.B2i32(uint32(S) < uint32(cU))
	if uint32(S) < uint32(cU) {
		goto bI
	}
	ae = cT + eA
bJ:
	if uint32(S) < uint32(cU) {
		goto bK
	}
	cV = cS
bL:
	if uint32(ae) < uint32(cV) {
		bd = ae
		cS = cV
		goto bH
	}
	if ae == 0 {
		goto bM
	}
	eB = cP + ae<<3
	gF = *(*int32)(unsafe.Add(a, uint32(eB-8)))
	gG = *(*int32)(unsafe.Add(a, uint32(eB-4)))
	be = ae
	av = S - gF + gG
q:
	if uint32(cR) <= uint32(be) {
		T = av
		goto p
	}
	eC = *(*int32)(unsafe.Add(a, uint32(cP+be<<3+4)))
	if uint32(av) < uint32(eC) {
		goto bN
	}
	eD = eC
bO:
	T = eD
p:
	gH = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(cN)))
	cW = *(*int32)(unsafe.Add(a, uint32(cN+4)))
	if cW == 0 {
		goto r
	}
	bg = 0
	cX = cW
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = 1
	cY = int32(uint32(cX-bg)>>(uint(eE)%32)) + bg
	cZ = *(*int32)(unsafe.Add(a, uint32(bf+cY<<3)))
	gI = base.B2i32(uint32(T) < uint32(cZ))
	if uint32(T) < uint32(cZ) {
		goto bQ
	}
	U = cY + eE
bR:
	if uint32(T) < uint32(cZ) {
		goto bS
	}
	c0 = cX
bT:
	if uint32(U) < uint32(c0) {
		bg = U
		cX = c0
		goto bP
	}
	if U == 0 {
		goto r
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bf+U<<3-8)))
	gK = *(*int32)(unsafe.Add(a, uint32(bf+U<<3-4)))
	c1 = U
	bh = gK + (T - gJ)
bU:
	if uint32(cW) <= uint32(c1) {
		eH = bh
		goto bV
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bf+c1<<3+4)))
	if uint32(bh) < uint32(eF) {
		goto bW
	}
	eG = eF
bX:
	eH = eG
bV:
	eI = eH
bY:
	eJ = e + 62
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	u = cM
	bi = base.B2i32(eK != 8)
	bj = eI
	c2 = eJ
	aw = eK
	goto ae
bn:
	gs = *(*int32)(unsafe.Add(a, uint32(e+32)))
	cM = gs
	goto o
bp:
	ad = a8
	goto bq
br:
	cE = cC
	goto bs
bt:
	a9 = 0
	at = R
	goto m
bu:
	eu = at
	goto bv
n:
	cL = 0
	bc = s + gx
	goto bD
bx:
	t = ba
	goto by
bz:
	cJ = cH
	goto bA
bE:
	ez = bc
	goto bF
bG:
	gB = *(*int32)(unsafe.Add(a, uint32(e+32)))
	gC = *(*int32)(unsafe.Add(a, uint32(e+36)))
	eI = gC + gB
	goto bY
bI:
	ae = bd
	goto bJ
bK:
	cV = cT
	goto bL
bM:
	be = 0
	av = S
	goto q
bN:
	eD = av
	goto bO
r:
	c1 = 0
	bh = T + gH
	goto bU
bQ:
	U = bg
	goto bR
bS:
	c0 = cY
	goto bT
bW:
	eG = bh
	goto bX
af:
	if bi != 0 {
		c3 = e
		eM = bi
		bo = bj
		bp = c2
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 31
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25273224
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	hH = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hH
	bk = eL + 276
	bl = eL + 4
	bm = c + 8
	bn = bj - u
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn11575(m, bl, bk, u, bn, 253, bm)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		x = bk
		y = u
		z = bl
		A = bm
		B = bn
		C = as
		D = aw
		E = r
		F = Q
		G = n
		H = 4
		goto b
	}
	goto ai
aj:
	i = 0
	goto a
al:
	gQ = aw + 1
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(gQ)
	gR = *(*int32)(unsafe.Add(a, uint32(c3+4)))
	bq = gR
	br = bo - u
	goto am
an:
	m.StepsLeft = b - 1
	Fn12115(m, bq, u, br, 25273224, 31)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		x = bq
		y = u
		z = br
		A = bo
		B = bp
		C = as
		D = aw
		E = r
		F = Q
		G = n
		H = 5
		goto b
	}
	goto ao
ap:
	i = 0
	goto a
ar:
	eN = base.B2i32(af != n)
	bv = eN | base.B2i32(c4 == r)
	if af != n {
		f = bs
		bw = bv
		ag = af
		dc = ax
		bx = bt
		dd = eN
		by = bu
		bz = n
		goto d
	}
	gW = base.B2i32(bv == 0)
	if bv == 0 {
		f = bs
		bw = bv
		ag = af
		dc = ax
		bx = bt
		dd = gW
		by = bu
		bz = n
		goto d
	}
	i = ax
	goto a
as:
	eO = 1
	if ay == r {
		i = eO
		goto a
	}
	eP = 1
	eQ = ay
	eR = eO
	goto at
au:
	de = 1
	if ag == bx {
		i = de
		goto a
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if gZ != 125 {
		i = de
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eS = base.B2i32(uint32(g0) < uint32(Q))
	df = base.B2i32(bw&eS == 0)
	eT = eS
	dg = de
	bA = ag + 1
	goto av
aw:
	if df != 0 {
		ff = f
		fg = dg
		fh = bA
		goto aH
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if dh == 0 {
		goto bZ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	V = by - g3
	di = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if di == 0 {
		v = V
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = 0
	dl = *(*int32)(unsafe.Add(a, uint32(di+4)))
	if dl == dk {
		bC = dk
		az = V
		goto t
	}
	bB = dk
	dm = dl
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = 1
	dn = int32(uint32(dm-bB)>>(uint(eU)%32)) + bB
	do = *(*int32)(unsafe.Add(a, uint32(dj+dn<<3)))
	g4 = base.B2i32(uint32(V) < uint32(do))
	if uint32(V) < uint32(do) {
		goto b1
	}
	ah = dn + eU
b2:
	if uint32(V) < uint32(do) {
		goto b3
	}
	dp = dm
b4:
	if uint32(ah) < uint32(dp) {
		bB = ah
		dm = dp
		goto b0
	}
	if ah == 0 {
		goto b5
	}
	eV = dj + ah<<3
	g5 = *(*int32)(unsafe.Add(a, uint32(eV-8)))
	g6 = *(*int32)(unsafe.Add(a, uint32(eV-4)))
	bC = ah
	az = V - g5 + g6
t:
	if uint32(dl) <= uint32(bC) {
		v = az
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(dj+bC<<3+4)))
	if uint32(az) < uint32(eW) {
		goto b6
	}
	eX = eW
b7:
	v = eX
s:
	g7 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(dh)))
	dq = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	if dq == 0 {
		goto u
	}
	bD = 0
	dr = dq
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 1
	ds = int32(uint32(dr-bD)>>(uint(eY)%32)) + bD
	dt = *(*int32)(unsafe.Add(a, uint32(aA+ds<<3)))
	g8 = base.B2i32(uint32(v) < uint32(dt))
	if uint32(v) < uint32(dt) {
		goto b9
	}
	w = ds + eY
ca:
	if uint32(v) < uint32(dt) {
		goto cb
	}
	du = dr
cc:
	if uint32(w) < uint32(du) {
		bD = w
		dr = du
		goto b8
	}
	if w == 0 {
		bE = w
		goto cd
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aA+w<<3-8)))
	if eZ != v {
		dv = w
		e0 = eZ
		goto ce
	}
	bE = w - 1
cd:
	if bE == 0 {
		goto u
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aA+bE<<3-8)))
	dv = bE
	e0 = g9
ce:
	ha = *(*int32)(unsafe.Add(a, uint32(aA+dv<<3-4)))
	dw = dv
	bF = ha + (v - e0)
cf:
	if uint32(dq) <= uint32(dw) {
		dx = bF
		goto v
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aA+dw<<3+4)))
	if uint32(bF) < uint32(e1) {
		goto cg
	}
	e2 = e1
ch:
	dx = e2
v:
	dy = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if dy == 0 {
		goto ci
	}
	hd = *(*int32)(unsafe.Add(a, uint32(f+8)))
	W = bA - hd
	dz = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if dz == 0 {
		X = W
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = 0
	dC = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	if dC == dB {
		bH = dB
		aB = W
		goto x
	}
	bG = dB
	dD = dC
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 1
	dE = int32(uint32(dD-bG)>>(uint(e3)%32)) + bG
	dF = *(*int32)(unsafe.Add(a, uint32(dA+dE<<3)))
	he = base.B2i32(uint32(W) < uint32(dF))
	if uint32(W) < uint32(dF) {
		goto ck
	}
	ai = dE + e3
cl:
	if uint32(W) < uint32(dF) {
		goto cm
	}
	dG = dD
cn:
	if uint32(ai) < uint32(dG) {
		bG = ai
		dD = dG
		goto cj
	}
	if ai == 0 {
		goto co
	}
	e4 = dA + ai<<3
	hf = *(*int32)(unsafe.Add(a, uint32(e4-8)))
	hg = *(*int32)(unsafe.Add(a, uint32(e4-4)))
	bH = ai
	aB = W - hf + hg
x:
	if uint32(dC) <= uint32(bH) {
		X = aB
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(dA+bH<<3+4)))
	if uint32(aB) < uint32(e5) {
		goto cp
	}
	e6 = e5
cq:
	X = e6
w:
	hh = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bI = *(*int32)(unsafe.Add(a, uint32(dy)))
	dH = *(*int32)(unsafe.Add(a, uint32(dy+4)))
	if dH == 0 {
		goto y
	}
	bJ = 0
	dI = dH
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = 1
	dJ = int32(uint32(dI-bJ)>>(uint(e7)%32)) + bJ
	dK = *(*int32)(unsafe.Add(a, uint32(bI+dJ<<3)))
	hi = base.B2i32(uint32(X) < uint32(dK))
	if uint32(X) < uint32(dK) {
		goto cs
	}
	Y = dJ + e7
ct:
	if uint32(X) < uint32(dK) {
		goto cu
	}
	dL = dI
cv:
	if uint32(Y) < uint32(dL) {
		bJ = Y
		dI = dL
		goto cr
	}
	if Y == 0 {
		goto y
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bI+Y<<3-8)))
	hk = *(*int32)(unsafe.Add(a, uint32(bI+Y<<3-4)))
	dM = Y
	bK = hk + (X - hj)
cw:
	if uint32(dH) <= uint32(dM) {
		fa = bK
		goto cx
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bI+dM<<3+4)))
	if uint32(bK) < uint32(e8) {
		goto cy
	}
	e9 = e8
cz:
	fa = e9
cx:
	fb = fa
cA:
	fc = f + 62
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	Z = dx
	dN = fd
	aj = 0
	bL = fb
	bM = base.B2i32(fd != 8)
	bN = fc
	goto ax
bZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	dx = g2
	goto v
b1:
	ah = bB
	goto b2
b3:
	dp = dn
	goto b4
b5:
	bC = 0
	az = V
	goto t
b6:
	eX = az
	goto b7
u:
	dw = 0
	bF = v + g7
	goto cf
b9:
	w = bD
	goto ca
cb:
	du = ds
	goto cc
cg:
	e2 = bF
	goto ch
ci:
	hb = *(*int32)(unsafe.Add(a, uint32(f+32)))
	hc = *(*int32)(unsafe.Add(a, uint32(f+36)))
	fb = hc + hb
	goto cA
ck:
	ai = bG
	goto cl
cm:
	dG = dE
	goto cn
co:
	bH = 0
	aB = W
	goto x
cp:
	e6 = aB
	goto cq
y:
	dM = 0
	bK = X + hh
	goto cw
cs:
	Y = bJ
	goto ct
cu:
	dL = dJ
	goto cv
cy:
	e9 = bK
	goto cz
ay:
	if bM != 0 {
		dO = f
		dP = dN
		bR = bL
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 43
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25273256
	fe = *(*int32)(unsafe.Add(a, uint32(f)))
	hI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = hI
	bO = fe + 276
	bP = fe + 4
	bQ = bL - Z
	goto az
aA:
	m.StepsLeft = b - 1
	Fn11575(m, bP, bO, Z, bQ, 253, c)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		x = bO
		y = Z
		z = bP
		A = aj
		B = bQ
		C = bM
		D = bN
		E = r
		F = Q
		G = bz
		H = 6
		goto b
	}
	goto aB
aD:
	hq = dP + 1
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(hq)
	hr = *(*int32)(unsafe.Add(a, uint32(dO+4)))
	bS = hr
	dQ = bR - Z
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn12115(m, bS, Z, dQ, 25273256, 43)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		x = bS
		y = Z
		z = dQ
		A = aj
		B = bR
		C = bM
		D = bN
		E = r
		F = Q
		G = bz
		H = 7
		goto b
	}
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(ff+12))) = fh
	fi = 2
	goto aJ
aK:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
}
